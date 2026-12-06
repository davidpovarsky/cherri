#!/usr/bin/env python3
"""Verify retained original-Pure Evernote artifacts; no compiler/native execution."""
from __future__ import annotations
import argparse
from copy import deepcopy
import hashlib
import json
from pathlib import Path
import plistlib
import sys
import unittest
import uuid

sys.dont_write_bytecode = True
import verify_evernote as gate
HERE = Path(__file__).resolve().parent
PREFIX = "is.workflow.actions."
NAMES = {
    "full": ["content", "title", "amount", "enabled", "note", "updated", "notes", "link", "webLink", "dynamicNotes", "dynamicLink", None],
    "optional": ["content", "note", "updated", "notes", "link", None, "emptyTitle", "explicitAppend", "zero", "one", "nilLink", None],
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def strict(value):
    if type(value) is dict:
        return ("dict", tuple((k, strict(v)) for k, v in sorted(value.items())))
    if type(value) is list:
        return ("list", tuple(strict(v) for v in value))
    return (type(value).__name__, value)


def expected_actions(case, ids):
    # Independently authored native wire graph; no production profile lookup.
    def ref(name):
        return {"Type": "ActionOutput", "OutputUUID": ids[name], "OutputName": name}
    def attachment(name):
        return {"Value": ref(name), "WFSerializationType": "WFTextTokenAttachment"}
    def text(value, ranges):
        return {"Value": {"string": value, "attachmentsByRange": {k: ref(n) for k, n in ranges}},
                "WFSerializationType": "WFTextTokenString"}
    def action(identifier, name=None, **params):
        if name is not None:
            params = {"CustomOutputName": name, "UUID": ids[name], **params}
        row = {"WFWorkflowActionIdentifier": PREFIX + identifier}
        if params:
            row["WFWorkflowActionParameters"] = params
        return row
    if case == "full":
        return [
            action("gettext", "content", WFTextActionText="תוכן 🧪"),
            action("gettext", "title", WFTextActionText="פרויקט"),
            action("number", "amount", WFNumberActionNumber=2.5),
            # This is the unchanged original Pure Boolean constant producer.
            action("number", "enabled", WFNumberActionNumber="1"),
            action("evernote.new", "note", WFInput=attachment("content"),
                   WFEvernoteNoteTitle=text("🧪 \ufffc + \ufffc", [("{3, 1}", "title"), ("{7, 1}", "title")])),
            action("evernote.append", "updated", WFInput=attachment("content"),
                   WFEvernoteNotesTitleSearch=text("\ufffc", [("{0, 1}", "title")]), WFEvernoteWriteMode="Prepend"),
            action("evernote.get", "notes", WFEvernoteNotesTitleSearch=text("חיפוש \ufffc", [("{6, 1}", "title")]), WFEvernoteNotesCount=2.5),
            action("evernote.getlink", "link", WFInput=attachment("note"), WFEvernoteShareInAppLink=True),
            action("evernote.getlink", "webLink", WFInput=attachment("updated"), WFEvernoteShareInAppLink=False),
            action("evernote.get", "dynamicNotes", WFEvernoteNotesTitleSearch=text("\ufffc", [("{0, 1}", "title")]),
                   WFEvernoteNotesCount=attachment("amount")),
            action("evernote.getlink", "dynamicLink", WFInput=attachment("note"), WFEvernoteShareInAppLink=attachment("enabled")),
            action("evernote.delete", WFInput=attachment("notes")),
        ]
    return [
        action("gettext", "content", WFTextActionText="public synthetic content"),
        action("evernote.new", "note", WFInput=attachment("content")),
        action("evernote.append", "updated", WFInput=attachment("content")),
        action("evernote.get", "notes"),
        action("evernote.getlink", "link", WFInput=attachment("note")),
        action("evernote.delete", WFInput=attachment("updated")),
        action("evernote.new", "emptyTitle", WFInput=attachment("content"), WFEvernoteNoteTitle=""),
        action("evernote.append", "explicitAppend", WFInput=attachment("content"), WFEvernoteWriteMode="Append"),
        action("evernote.get", "zero", WFEvernoteNotesTitleSearch="", WFEvernoteNotesCount=0),
        action("evernote.get", "one", WFEvernoteNotesCount=1),
        action("evernote.getlink", "nilLink", WFInput=attachment("notes")),
        action("evernote.get"),
    ]


class EvernoteTests(unittest.TestCase):
    evidence = None

    @classmethod
    def setUpClass(cls):
        if cls.evidence is None:
            raise ValueError("Supply original evidence")
        cls.receipts, cls.artifacts, cls.snapshots = {}, {}, {}
        for batch in ["baseline-01", "candidate-01"]:
            root = cls.evidence / batch
            path = root / "originals/result.original.json"
            raw = path.read_bytes()
            r = json.loads(raw)
            cls.receipts[batch] = r
            cls.snapshots[str(path)] = sha(raw)
            for name, digest in r["inputsSHA256"].items():
                p = root / name
                if sha(p.read_bytes()) != digest:
                    raise ValueError("Retained source changed: " + name)
                cls.snapshots[str(p)] = digest
            for step in r["steps"]:
                if "unsignedSHA256" in step:
                    p = root / "fixtures" / (step["name"] + "_unsigned.shortcut")
                    raw = p.read_bytes()
                    if sha(raw) != step["unsignedSHA256"]:
                        raise ValueError("Retained output changed")
                    cls.artifacts[step["name"]] = (raw, plistlib.loads(raw))
                    cls.snapshots[str(p)] = sha(raw)

    @classmethod
    def tearDownClass(cls):
        if any(sha(Path(p).read_bytes()) != value for p, value in cls.snapshots.items()):
            raise AssertionError("Original evidence changed")

    def workflow(self, name):
        return deepcopy(self.artifacts[name][1])

    def assert_exact(self, case):
        workflow = self.workflow(case)
        actions = workflow["WFWorkflowActions"]
        self.assertEqual(len(actions), len(NAMES[case]))
        ids = {}
        for name, action in zip(NAMES[case], actions):
            params = action.get("WFWorkflowActionParameters", {})
            if name is None:
                self.assertNotIn("UUID", params)
                self.assertNotIn("CustomOutputName", params)
            else:
                self.assertEqual(params["CustomOutputName"], name)
                self.assertEqual(str(uuid.UUID(params["UUID"])), params["UUID"])
                ids[name] = params["UUID"]
        self.assertEqual(len(set(ids.values())), len(ids))
        expected = self.workflow("original-header")
        expected["WFWorkflowActions"] = expected_actions(case, ids)
        self.assertEqual(strict(workflow), strict(expected))
        self.assertEqual(gate.verify_bytes(self.artifacts[case][0])["status"], "PASS_SCOPED_EVERNOTE_WIRE")

    def test_full_exact_tree_and_connected_note_workflow(self):
        self.assert_exact("full")

    def test_optional_nil_empty_zero_false_default_presence(self):
        self.assert_exact("optional")

    def test_original_header_control(self):
        actions = self.workflow("original-header")["WFWorkflowActions"]
        self.assertEqual(len(actions), 1)
        self.assertEqual(actions[0]["WFWorkflowActionIdentifier"], PREFIX + "gettext")
        params = actions[0]["WFWorkflowActionParameters"]
        self.assertEqual(set(params), {"UUID", "CustomOutputName", "WFTextActionText"})
        self.assertEqual(params["CustomOutputName"], "header")
        self.assertEqual(params["WFTextActionText"], "header sentinel")
        uuid.UUID(params["UUID"])

    def test_original_producer_identity_and_no_runtime_credit(self):
        for r in self.receipts.values():
            self.assertEqual(r["status"], "EXECUTED_NEW_ORIGINAL_PURE_BATCH")
            self.assertTrue(r["inputsUnchanged"])
            self.assertEqual(r["producerBefore"], r["producerAfter"])
            self.assertEqual(len(r["producerBefore"]["sourceFiles"]), 112)
            self.assertEqual(r["producerBefore"]["source"]["head"], "bcc0095754e2cc0baaeb4d93dae172b8153b4716")
            self.assertEqual(r["producerBefore"]["binarySHA256"], "cb13cdbb1757783f21d81873fd2d907d6ad14ed0de5fe966ffffe7f2a8336046")
            self.assertEqual([r[k] for k in ["compilerBuildsInBatch", "signingCalls", "nativeExecutions"]], [0, 0, 0])
            self.assertFalse(r["historicalProducerAcceptanceInherited"])
            self.assertFalse(r["wireComparisonPassed"])

    def test_five_missing_apis_in_actual_original_baseline(self):
        r = self.receipts["baseline-01"]
        self.assertEqual(len(r["steps"]), 5)
        for row in r["steps"]:
            self.assertEqual(row["exitCode"], 1)
            self.assertNotIn("unsignedSHA256", row)
            raw = (self.evidence / "baseline-01/originals" / (row["name"] + ".stdout.original")).read_bytes()
            self.assertEqual(sha(raw), row["stdoutSHA256"])
            self.assertIn(b"Undefined action", raw)

    def test_exact_native_contract_ten_instantiated_fields(self):
        raw = (HERE / "native-contract.json").read_bytes()
        self.assertEqual(sha(raw), "ee13e51318204d9180c32b754c23b2e4d95ced0821b361a5e302043c9feda16a")
        native = json.loads(raw)["actions"]
        self.assertEqual(set(native), set(gate.PROFILES))
        total = 0
        for identifier, profile in gate.PROFILES.items():
            self.assertFalse(native[identifier]["isMissing"])
            fields = {p["key"]: p for p in native[identifier]["parameters"]}
            keys = profile["text"] | profile["references"] | set(profile["enums"]) | set(profile["scalars"])
            self.assertEqual(set(fields), keys)
            total += len(fields)
            for key, choices in profile["enums"].items():
                self.assertEqual(fields[key]["stateClass"], "WFStringSubstitutableState")
                self.assertEqual(fields[key]["possibleStates"], list(choices))
            for key, kind in profile["scalars"].items():
                self.assertEqual(fields[key]["stateClass"], "WFNumberSubstitutableState" if kind == "number" else "WFBooleanSubstitutableState")
        self.assertEqual(total, 10)

    def test_actual_dynamic_number_and_boolean_use_native_attachment(self):
        actions = self.workflow("full")["WFWorkflowActions"]
        for index, key, producer in [(9, "WFEvernoteNotesCount", 2), (10, "WFEvernoteShareInAppLink", 3)]:
            value = actions[index]["WFWorkflowActionParameters"][key]
            self.assertEqual(value["WFSerializationType"], "WFTextTokenAttachment")
            self.assertEqual(value["Value"]["OutputUUID"], actions[producer]["WFWorkflowActionParameters"]["UUID"])
        self.assertEqual(type(actions[6]["WFWorkflowActionParameters"]["WFEvernoteNotesCount"]), float)
        self.assertEqual(type(actions[7]["WFWorkflowActionParameters"]["WFEvernoteShareInAppLink"]), bool)
        self.assertIs(actions[8]["WFWorkflowActionParameters"]["WFEvernoteShareInAppLink"], False)

    def test_actual_static_type_and_enum_rejections(self):
        rows = {x["name"]: x for x in self.receipts["candidate-01"]["steps"]}
        for name in ["reject-mode", "reject-literal-note", "reject-count-type", "reject-link-type"]:
            self.assertEqual(rows[name]["exitCode"], 1)
            self.assertNotIn("unsignedSHA256", rows[name])
            raw = (self.evidence / "candidate-01/originals" / (name + ".stdout.original")).read_bytes()
            self.assertEqual(sha(raw), rows[name]["stdoutSHA256"])
            self.assertIn(b"Invalid value", raw)

    def test_actual_dynamic_mode_fails_closed(self):
        with self.assertRaisesRegex(gate.WireError, "unsupported-enum-wire"):
            gate.verify_bytes(self.artifacts["reject-dynamic-mode"][0])

    def test_actual_unsupported_reference_and_required_nil_fail_closed(self):
        for name in ["reject-required-nil", "reject-input-note", "reject-mutable-note"]:
            with self.subTest(name=name):
                with self.assertRaises(gate.WireError):
                    gate.verify_bytes(self.artifacts[name][0])

    def test_required_fields_and_uninstantiated_notebook_tags_rejected(self):
        full = self.workflow("full")
        for index in [4, 5, 7, 8, 10, 11]:
            changed = deepcopy(full)
            del changed["WFWorkflowActions"][index]["WFWorkflowActionParameters"]["WFInput"]
            with self.assertRaisesRegex(gate.WireError, "missing-required-native-parameter"):
                gate.verify_workflow(changed)
        for index, key in [(4, "WFEvernoteNotebook"), (4, "WFEvernoteTags"), (5, "WFEvernoteNotesNotebookName"),
                           (6, "WFEvernoteNotesTags"), (6, "WFEvernoteNotesNotebookName"), (4, "AppIntentDescriptor")]:
            changed = deepcopy(full)
            changed["WFWorkflowActions"][index]["WFWorkflowActionParameters"][key] = {}
            with self.assertRaisesRegex(gate.WireError, "unsupported-native-parameter"):
                gate.verify_workflow(changed)

    def test_numeric_and_boolean_wire_types_are_not_coerced(self):
        for value in [True, False, None, "2.5", float("nan"), float("inf"), 1 << 63, -(1 << 63) - 1]:
            changed = self.workflow("full")
            changed["WFWorkflowActions"][6]["WFWorkflowActionParameters"]["WFEvernoteNotesCount"] = value
            with self.assertRaises(gate.WireError):
                gate.verify_workflow(changed)
        for value in [0, 1, 0.0, "", None, "true"]:
            changed = self.workflow("full")
            changed["WFWorkflowActions"][7]["WFWorkflowActionParameters"]["WFEvernoteShareInAppLink"] = value
            with self.assertRaisesRegex(gate.WireError, "boolean-wire"):
                gate.verify_workflow(changed)

    def test_scalar_reference_carriers_cannot_be_text_tokens(self):
        original = self.workflow("full")
        for index, key in [(9, "WFEvernoteNotesCount"), (10, "WFEvernoteShareInAppLink")]:
            changed = deepcopy(original)
            params = changed["WFWorkflowActions"][index]["WFWorkflowActionParameters"]
            params[key] = {"WFSerializationType": "WFTextTokenString", "Value": {"string": "\ufffc", "attachmentsByRange": {"{0, 1}": params[key]["Value"]}}}
            with self.assertRaisesRegex(gate.WireError, "E_INPUT_ATTACHMENT"):
                gate.verify_workflow(changed)

    def test_reference_identity_order_name_and_case_duplicates(self):
        for label in ["dangling", "forward", "self", "name", "duplicate-case", "unnamed", "provider-record"]:
            with self.subTest(label=label):
                changed = self.workflow("full")
                actions = changed["WFWorkflowActions"]
                ref = actions[7]["WFWorkflowActionParameters"]["WFInput"]["Value"]
                if label == "dangling":
                    ref["OutputUUID"] = "00000000-0000-0000-0000-000000000001"
                elif label in ["forward", "self"]:
                    producer = actions[9 if label == "forward" else 7]["WFWorkflowActionParameters"]
                    ref.update(OutputUUID=producer["UUID"], OutputName=producer["CustomOutputName"])
                elif label == "name":
                    ref["OutputName"] = "unrelated"
                elif label == "duplicate-case":
                    actions[0]["WFWorkflowActionParameters"]["UUID"] = actions[4]["WFWorkflowActionParameters"]["UUID"].upper()
                elif label == "unnamed":
                    del actions[4]["WFWorkflowActionParameters"]["CustomOutputName"]
                else:
                    ref["ProviderRecord"] = {"note": "invented"}
                with self.assertRaises(gate.WireError):
                    gate.verify_workflow(changed)

    def test_exact_utf16_title_references_and_scalar_rejection(self):
        for label in ["wrong-range", "missing-range", "wrong-type"]:
            changed = self.workflow("full")
            params = changed["WFWorkflowActions"][4]["WFWorkflowActionParameters"]
            value = params["WFEvernoteNoteTitle"]
            if label == "wrong-range":
                value["Value"]["attachmentsByRange"]["{2, 1}"] = value["Value"]["attachmentsByRange"].pop("{3, 1}")
            elif label == "missing-range":
                del value["Value"]["attachmentsByRange"]["{7, 1}"]
            else:
                params["WFEvernoteNoteTitle"] = False
            with self.assertRaises(gate.WireError):
                gate.verify_workflow(changed)

    def test_absent_empty_lookup_xml_binary_read_only(self):
        original = self.workflow("optional")
        self.assertNotIn("WFWorkflowActionParameters", original["WFWorkflowActions"][-1])
        for present in [False, True]:
            workflow = deepcopy(original)
            if present:
                workflow["WFWorkflowActions"][-1]["WFWorkflowActionParameters"] = {}
            for fmt in [plistlib.FMT_XML, plistlib.FMT_BINARY]:
                data = plistlib.dumps(workflow, fmt=fmt)
                report = gate.verify_bytes(data)
                self.assertEqual(report["verifiedEvernoteActions"][-1]["parameterContainerPresent"], present)
                self.assertEqual(strict(plistlib.loads(data)), strict(workflow))
        workflow["WFWorkflowActions"][-1]["WFWorkflowActionParameters"] = None
        with self.assertRaisesRegex(gate.WireError, "parameters-shape"):
            gate.verify_workflow(workflow)

    def test_bounded_scope_and_corrupt_input(self):
        report = gate.verify_bytes(self.artifacts["full"][0])
        self.assertEqual(report["unverifiedOtherActionIndices"], [0, 1, 2, 3])
        self.assertEqual(len(report["verifiedEvernoteActions"]), 8)
        for key in ["dynamicWriteModeSupport", "notebookAndTagSupport", "runtimeContentSubtypeProven", "otherActionParametersVerified", "nativeRuntimeCredit"]:
            self.assertFalse(report[key])
        with self.assertRaisesRegex(gate.WireError, "no-evernote-actions"):
            gate.verify_bytes(self.artifacts["original-header"][0])
        for raw in [b"not a plist", bytearray(b"plist"), b"x" * (16 * 1024 * 1024 + 1)]:
            with self.assertRaises(gate.WireError):
                gate.verify_bytes(raw)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--evidence", type=Path, required=True)
    parser.add_argument("--result", type=Path, required=True)
    args = parser.parse_args()
    if args.result.exists():
        raise ValueError("Result must be fresh")
    EvernoteTests.evidence = args.evidence
    paths = [Path(__file__), HERE / "evernote.cherri", HERE / "verify_evernote.py", HERE / "native-contract.json", gate.SHARED_PATH]
    inputs = {str(p): sha(p.read_bytes()) for p in paths}
    suite = unittest.defaultTestLoader.loadTestsFromTestCase(EvernoteTests)
    names = [test.id() for test in suite]
    result = unittest.TextTestRunner(verbosity=2).run(suite)
    unchanged = all(sha(Path(p).read_bytes()) == h for p, h in inputs.items())
    receipt = {"schema": "pure-evernote-wire-qualification/1", "status": "PASS" if result.wasSuccessful() and unchanged else "FAIL",
               "testMethodsRun": result.testsRun, "testMethodNames": names, "failures": len(result.failures), "errors": len(result.errors),
               "skipped": len(result.skipped), "inputsSHA256": inputs, "inputsUnchanged": unchanged,
               "retainedOriginalFilesChecked": len(EvernoteTests.snapshots), "compilerExecutions": 0, "nativeExecutions": 0,
               "providerOperations": 0, "historicalP10AcceptanceInherited": False}
    args.result.write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
    print(json.dumps({"status": receipt["status"], "testMethodsRun": result.testsRun, "receiptSHA256": sha(args.result.read_bytes()), "inputsUnchanged": unchanged}))
    return 0 if receipt["status"] == "PASS" else 1


if __name__ == "__main__":
    raise SystemExit(main())
