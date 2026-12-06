#!/usr/bin/env python3
"""Compare retained actual Pure outputs; never compile, sign or run a Shortcut."""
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
import verify_trello as gate

HERE = Path(__file__).resolve().parent
PREFIX = "is.workflow.actions."
FIXTURE_NAMES = {
    "full": ["suffix", "due", "attachment", "board", "list", "card", "cards", "description", "url", "cardDate", "cardAttachments", "name"],
    "minimal": ["board", "list", "card", "boards", "lists", "cards", "name"],
    "optional-nil": ["board", "list", "card", "boards", "inactive", "topList", "bottomCard"],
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
    # Authored expectation independent of the production module/guard/metadata.
    def ref(name):
        return {"Type": "ActionOutput", "OutputUUID": ids[name], "OutputName": name}
    def attachment(name):
        return {"Value": ref(name), "WFSerializationType": "WFTextTokenAttachment"}
    def text(value, ranges):
        return {"Value": {"string": value, "attachmentsByRange": {key: ref(name) for key, name in ranges}},
                "WFSerializationType": "WFTextTokenString"}
    def action(identifier, name, **params):
        params = {"CustomOutputName": name, "UUID": ids[name], **params}
        return {"WFWorkflowActionIdentifier": PREFIX + identifier, "WFWorkflowActionParameters": params}
    if case == "full":
        rows = [
            action("gettext", "suffix", WFTextActionText="QA 🧪"),
            action("gettext", "due", WFTextActionText="2026-12-06 10:30"),
            action("gettext", "attachment", WFTextActionText="public synthetic attachment placeholder"),
            action("trello.add.board", "board", WFTrelloName="פרויקט", WFTrelloDescription=""),
            action("trello.add.list", "list", WFTrelloName=text("שחרור \ufffc", [("{6, 1}", "suffix")]),
                   WFTrelloBoard=attachment("board"), WFTrelloPosition="Bottom"),
            action("trello.add.card", "card", WFTrelloName=text("כרטיס \ufffc", [("{6, 1}", "suffix")]),
                   WFTrelloBoard=attachment("board"), WFTrelloList=attachment("list"),
                   WFTrelloDueDate=text("\ufffc", [("{0, 1}", "due")]), WFTrelloCardPosition="Top",
                   WFTrelloAttachments=attachment("attachment"),
                   WFTrelloDescription=text("🧪 \ufffc + \ufffc", [("{3, 1}", "suffix"), ("{7, 1}", "suffix")])),
            action("trello.get", "cards", WFTrelloItemType="Cards", WFTrelloBoard=attachment("board"), WFTrelloList=attachment("list")),
        ]
        for name, prop in [("description", "Description"), ("url", "URL"), ("cardDate", "Card Due Date"),
                           ("cardAttachments", "Card Attachments"), ("name", "Name")]:
            rows.append(action("properties.trello", name, WFInput=attachment("card"), WFContentItemPropertyName=prop))
        return rows
    rows = [
        action("trello.add.board", "board", WFTrelloName="Board"),
        action("trello.add.list", "list", WFTrelloName="List", WFTrelloBoard=attachment("board")),
        action("trello.add.card", "card", WFTrelloName="Card", WFTrelloBoard=attachment("board"), WFTrelloList=attachment("list"),
               **({"WFTrelloDescription": ""} if case == "optional-nil" else {})),
        action("trello.get", "boards"),
    ]
    if case == "minimal":
        rows += [
            action("trello.get", "lists", WFTrelloItemType="Lists", WFTrelloBoard=attachment("board")),
            action("trello.get", "cards", WFTrelloItemType="Cards", WFTrelloBoard=attachment("board"), WFTrelloList=attachment("list")),
            action("properties.trello", "name", WFInput=attachment("card"), WFContentItemPropertyName="Name"),
            {"WFWorkflowActionIdentifier": PREFIX + "trello.get"},
        ]
    else:
        rows += [
            action("trello.get", "inactive", WFTrelloItemType="Boards", WFTrelloBoard=attachment("board"), WFTrelloList=attachment("list")),
            action("trello.add.list", "topList", WFTrelloName="Top list", WFTrelloBoard=attachment("board"), WFTrelloPosition="Top"),
            action("trello.add.card", "bottomCard", WFTrelloName="Bottom card", WFTrelloBoard=attachment("board"),
                   WFTrelloList=attachment("topList"), WFTrelloDueDate="2026-12-06", WFTrelloCardPosition="Bottom"),
        ]
    return rows


class TrelloTests(unittest.TestCase):
    evidence = None
    receipts = None

    @classmethod
    def setUpClass(cls):
        if cls.evidence is None:
            raise ValueError("Supply the retained original evidence directory")
        cls.receipts = {}
        cls.artifacts = {}
        cls.snapshots = {}
        for batch in ["baseline-01", "candidate-02", "boundaries-01", "boundaries-02"]:
            root = cls.evidence / batch
            raw = (root / "originals/result.original.json").read_bytes()
            receipt = json.loads(raw)
            cls.receipts[batch] = receipt
            cls.snapshots[str(root / "originals/result.original.json")] = sha(raw)
            for step in receipt["steps"]:
                path = root / "fixtures" / (step["name"] + "_unsigned.shortcut")
                if "unsignedSHA256" in step:
                    data = path.read_bytes()
                    if sha(data) != step["unsignedSHA256"]:
                        raise ValueError("Retained compiler output changed: " + step["name"])
                    cls.artifacts[step["name"]] = (data, plistlib.loads(data))
                    cls.snapshots[str(path)] = sha(data)
            for name, digest in receipt["inputsSHA256"].items():
                path = root / name
                data = path.read_bytes()
                if sha(data) != digest:
                    raise ValueError("Retained input changed: " + name)
                cls.snapshots[str(path)] = digest

    @classmethod
    def tearDownClass(cls):
        if any(sha(Path(p).read_bytes()) != value for p, value in cls.snapshots.items()):
            raise AssertionError("Original retained inputs/outputs were modified")

    def workflow(self, name):
        return deepcopy(self.artifacts[name][1])

    def ids(self, case, workflow):
        names = FIXTURE_NAMES[case]
        actions = workflow["WFWorkflowActions"]
        self.assertEqual(len(actions), len(names) + (1 if case == "minimal" else 0))
        result = {}
        for name, action in zip(names, actions):
            params = action["WFWorkflowActionParameters"]
            self.assertEqual(params["CustomOutputName"], name)
            self.assertEqual(type(params["UUID"]), str)
            self.assertEqual(str(uuid.UUID(params["UUID"])), params["UUID"])
            result[name] = params["UUID"]
        self.assertEqual(len(set(result.values())), len(names))
        return result

    def assert_exact(self, case):
        workflow = self.workflow(case)
        header = self.workflow("original-header")
        del header["WFWorkflowActions"]
        expected = {**header, "WFWorkflowActions": expected_actions(case, self.ids(case, workflow))}
        self.assertEqual(strict(workflow), strict(expected))
        result = gate.verify_bytes(self.artifacts[case][0])
        self.assertEqual(result["status"], "PASS_SCOPED_TRELLO_WIRE")
        self.assertFalse(result["nativeRuntimeCredit"])

    def test_full_exact_tree_all_seventeen_fields(self):
        self.assert_exact("full")

    def test_minimal_exact_tree_optional_absence(self):
        self.assert_exact("minimal")

    def test_nil_empty_inactive_parameters_exact_tree(self):
        self.assert_exact("optional-nil")

    def test_original_header_control(self):
        workflow = self.workflow("original-header")
        self.assertEqual(len(workflow["WFWorkflowActions"]), 1)
        action = workflow["WFWorkflowActions"][0]
        params = action["WFWorkflowActionParameters"]
        self.assertEqual(action["WFWorkflowActionIdentifier"], PREFIX + "gettext")
        self.assertEqual(set(params), {"UUID", "CustomOutputName", "WFTextActionText"})
        self.assertEqual(params["CustomOutputName"], "header")
        self.assertEqual(params["WFTextActionText"], "header sentinel")
        uuid.UUID(params["UUID"])

    def test_receipts_original_producer_and_no_execution(self):
        for batch, r in self.receipts.items():
            with self.subTest(batch=batch):
                self.assertTrue(r["inputsUnchanged"])
                self.assertEqual(r["producerBefore"], r["producerAfter"])
                self.assertEqual(len(r["producerBefore"]["sourceFiles"]), 112)
                self.assertEqual(r["producerBefore"]["source"]["head"], "bcc0095754e2cc0baaeb4d93dae172b8153b4716")
                self.assertEqual(r["producerBefore"]["binarySHA256"], "cb13cdbb1757783f21d81873fd2d907d6ad14ed0de5fe966ffffe7f2a8336046")
                self.assertEqual([r[k] for k in ["compilerBuildsInBatch", "signingCalls", "nativeExecutions"]], [0, 0, 0])
                self.assertFalse(r["historicalProducerAcceptanceInherited"])
                self.assertFalse(r["wireComparisonPassed"])
                if batch == "boundaries-01":
                    self.assertEqual(r["status"], "FAIL")  # Original expectation mistake is retained.
                    self.assertIn("reject-literal-board", r["error"])
                else:
                    self.assertEqual(r["status"], "EXECUTED_NEW_ORIGINAL_PURE_BATCH")

    def test_five_actual_missing_api_baselines(self):
        r = self.receipts["baseline-01"]
        self.assertEqual(len(r["steps"]), 5)
        for row in r["steps"]:
            self.assertEqual(row["exitCode"], 1)
            self.assertNotIn("unsignedSHA256", row)
            data = (self.evidence / "baseline-01/originals" / (row["name"] + ".stdout.original")).read_bytes()
            self.assertEqual(sha(data), row["stdoutSHA256"])
            self.assertIn(b"Undefined action", data)

    def test_native_contract_exact_ids_keys_states_choices(self):
        raw = (HERE / "native-contract.json").read_bytes()
        self.assertEqual(sha(raw), "d77537cad4009715f1bb624316d85f50f8a7c6f9400f8a14ff722884318c8ace")
        native = json.loads(raw)
        self.assertFalse(native["source"]["runtimeExecuted"])
        self.assertEqual(set(native["actions"]), set(gate.PROFILES))
        total = 0
        for identifier, profile in gate.PROFILES.items():
            definition = native["actions"][identifier]
            self.assertFalse(definition["isMissing"])
            params = {p["key"]: p for p in definition["parameters"]}
            expected = profile["text"] | profile["references"] | set(profile["enums"])
            self.assertEqual(set(params), expected)
            total += len(params)
            for key, choices in profile["enums"].items():
                self.assertEqual(params[key]["stateClass"], "WFStringSubstitutableState")
                self.assertEqual(params[key]["possibleStates"], list(choices))
        self.assertEqual(total, 17)

    def test_actual_original_compile_rejections(self):
        locations = {"reject-enum": "candidate-02", "reject-literal-board": "boundaries-01", "reject-name-type": "boundaries-02"}
        for name, batch in locations.items():
            row = next(x for x in self.receipts[batch]["steps"] if x["name"] == name)
            self.assertEqual(row["exitCode"], 1)
            self.assertNotIn("unsignedSHA256", row)
            data = (self.evidence / batch / "originals" / (name + ".stdout.original")).read_bytes()
            self.assertEqual(sha(data), row["stdoutSHA256"])
            self.assertIn(b"Invalid value", data)

    def test_actual_compiled_unsupported_references_fail_closed(self):
        for name in ["reject-required-nil", "reject-input-board", "reject-mutable-board"]:
            with self.subTest(name=name):
                raw, original = self.artifacts[name]
                before = strict(original)
                with self.assertRaises(gate.WireError):
                    gate.verify_bytes(raw)
                self.assertEqual(strict(original), before)

    def test_actual_dynamic_lookup_enum_fails_closed(self):
        with self.assertRaisesRegex(gate.WireError, "unsupported-enum-wire"):
            gate.verify_bytes(self.artifacts["reject-dynamic-enum"][0])

    def test_each_actual_dynamic_picker_carrier_fails_closed(self):
        original = self.workflow("reject-dynamic-pickers")
        fields = [(3, "WFTrelloPosition", "Bottom"), (4, "WFTrelloCardPosition", "Bottom"), (5, "WFContentItemPropertyName", "Name")]
        corrected = deepcopy(original)
        for index, key, value in fields:
            self.assertEqual(original["WFWorkflowActions"][index]["WFWorkflowActionParameters"][key]["WFSerializationType"], "WFTextTokenString")
            corrected["WFWorkflowActions"][index]["WFWorkflowActionParameters"][key] = value
        self.assertEqual(gate.verify_workflow(corrected)["status"], "PASS_SCOPED_TRELLO_WIRE")
        for index, key, value in fields:
            with self.subTest(key=key):
                single = deepcopy(corrected)
                single["WFWorkflowActions"][index]["WFWorkflowActionParameters"][key] = original["WFWorkflowActions"][index]["WFWorkflowActionParameters"][key]
                with self.assertRaisesRegex(gate.WireError, "unsupported-enum-wire"):
                    gate.verify_workflow(single)

    def test_native_required_and_unknown_fields_fail_closed(self):
        full = self.workflow("full")
        for index in range(3, len(full["WFWorkflowActions"])):
            action = full["WFWorkflowActions"][index]
            profile = gate.PROFILES[action["WFWorkflowActionIdentifier"]]
            for key in profile["required"]:
                with self.subTest(index=index, key=key):
                    changed = deepcopy(full)
                    del changed["WFWorkflowActions"][index]["WFWorkflowActionParameters"][key]
                    with self.assertRaisesRegex(gate.WireError, "missing-required-native-parameter"):
                        gate.verify_workflow(changed)
        for key, value in [("AppIntentDescriptor", {}), ("WFTrelloInvented", "x")]:
            changed = deepcopy(full)
            changed["WFWorkflowActions"][5]["WFWorkflowActionParameters"][key] = value
            with self.assertRaisesRegex(gate.WireError, "unexpected-native-parameter"):
                gate.verify_workflow(changed)

    def test_ref_identity_order_name_and_duplicates_fail_closed(self):
        full = self.workflow("full")
        for label in ["dangling", "forward", "self", "wrong-name", "duplicate", "case-duplicate", "unnamed"]:
            with self.subTest(label=label):
                changed = deepcopy(full)
                actions = changed["WFWorkflowActions"]
                ref = actions[5]["WFWorkflowActionParameters"]["WFTrelloBoard"]["Value"]
                if label == "dangling":
                    ref["OutputUUID"] = "00000000-0000-0000-0000-000000000001"
                elif label in ["forward", "self"]:
                    producer = actions[6 if label == "forward" else 5]["WFWorkflowActionParameters"]
                    ref.update(OutputUUID=producer["UUID"], OutputName=producer["CustomOutputName"])
                elif label == "wrong-name":
                    ref["OutputName"] = "unrelated"
                elif label in ["duplicate", "case-duplicate"]:
                    key = actions[3]["WFWorkflowActionParameters"]["UUID"]
                    actions[0]["WFWorkflowActionParameters"]["UUID"] = key.upper() if label == "case-duplicate" else key
                else:
                    del actions[3]["WFWorkflowActionParameters"]["CustomOutputName"]
                with self.assertRaises(gate.WireError):
                    gate.verify_workflow(changed)

    def test_uuid_case_equivalence_does_not_mutate_wire(self):
        workflow = self.workflow("full")
        for action in workflow["WFWorkflowActions"]:
            action["WFWorkflowActionParameters"]["UUID"] = action["WFWorkflowActionParameters"]["UUID"].upper()
        before = strict(workflow)
        self.assertEqual(gate.verify_workflow(workflow)["status"], "PASS_SCOPED_TRELLO_WIRE")
        self.assertEqual(strict(workflow), before)

    def test_text_utf16_ranges_and_carriers_fail_closed(self):
        for label in ["wrong-range", "missing-range", "extra-range", "wrong-carrier", "wrong-type"]:
            with self.subTest(label=label):
                workflow = self.workflow("full")
                params = workflow["WFWorkflowActions"][5]["WFWorkflowActionParameters"]
                value = params["WFTrelloDescription"]
                if label == "wrong-range":
                    value["Value"]["attachmentsByRange"]["{2, 1}"] = value["Value"]["attachmentsByRange"].pop("{3, 1}")
                elif label == "missing-range":
                    del value["Value"]["attachmentsByRange"]["{7, 1}"]
                elif label == "extra-range":
                    value["Value"]["attachmentsByRange"]["{0, 1}"] = deepcopy(value["Value"]["attachmentsByRange"]["{3, 1}"])
                elif label == "wrong-carrier":
                    value["WFSerializationType"] = "WFDictionaryFieldValue"
                else:
                    params["WFTrelloDescription"] = False
                with self.assertRaises(gate.WireError):
                    gate.verify_workflow(workflow)

    def test_reference_envelope_and_enum_falsey_fail_closed(self):
        full = self.workflow("full")
        for value in [None, False, 0, "", {"Value": {"ID": "invented provider record"}, "WFSerializationType": "WFTextTokenAttachment"}]:
            changed = deepcopy(full)
            changed["WFWorkflowActions"][5]["WFWorkflowActionParameters"]["WFTrelloBoard"] = value
            with self.assertRaises(gate.WireError):
                gate.verify_workflow(changed)
        for value in [None, False, 0, "", "top", "Middle", {"Value": "Bottom"}]:
            changed = deepcopy(full)
            changed["WFWorkflowActions"][5]["WFWorkflowActionParameters"]["WFTrelloCardPosition"] = value
            with self.assertRaisesRegex(gate.WireError, "unsupported-enum-wire"):
                gate.verify_workflow(changed)

    def test_empty_lookup_container_presence_and_xml_binary_reader(self):
        original = self.workflow("minimal")
        self.assertNotIn("WFWorkflowActionParameters", original["WFWorkflowActions"][-1])
        for present in [False, True]:
            workflow = deepcopy(original)
            if present:
                workflow["WFWorkflowActions"][-1]["WFWorkflowActionParameters"] = {}
            for fmt in [plistlib.FMT_XML, plistlib.FMT_BINARY]:
                raw = plistlib.dumps(workflow, fmt=fmt)
                result = gate.verify_bytes(raw)
                self.assertEqual(result["verifiedTrelloActions"][-1]["parameterContainerPresent"], present)
                self.assertEqual(strict(plistlib.loads(raw)), strict(workflow))
        workflow["WFWorkflowActions"][-1]["WFWorkflowActionParameters"] = None
        with self.assertRaisesRegex(gate.WireError, "parameters-shape"):
            gate.verify_workflow(workflow)

    def test_scope_and_corrupt_input_are_honest(self):
        report = gate.verify_bytes(self.artifacts["full"][0])
        self.assertEqual(report["unverifiedOtherActionIndices"], [0, 1, 2])
        self.assertEqual(len(report["verifiedTrelloActions"]), 9)
        self.assertFalse(report["otherActionParametersVerified"])
        self.assertFalse(report["runtimeContentSubtypeProven"])
        self.assertFalse(report["dynamicEnumSupport"])
        with self.assertRaisesRegex(gate.WireError, "no-trello-actions"):
            gate.verify_bytes(self.artifacts["original-header"][0])
        for data in [b"not a plist", b"x" * (16 * 1024 * 1024 + 1), bytearray(b"plist")]:
            with self.assertRaises(gate.WireError):
                gate.verify_bytes(data)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--evidence", type=Path, required=True)
    parser.add_argument("--result", type=Path, required=True)
    args = parser.parse_args()
    if args.result.exists():
        raise ValueError("Result receipt must be fresh")
    TrelloTests.evidence = args.evidence
    inputs = {str(p): sha(p.read_bytes()) for p in [Path(__file__), HERE / "trello.cherri",
               HERE / "verify_trello.py", HERE / "native-contract.json", gate.SHARED_PATH]}
    suite = unittest.defaultTestLoader.loadTestsFromTestCase(TrelloTests)
    names = [test.id() for test in suite]
    result = unittest.TextTestRunner(verbosity=2).run(suite)
    unchanged = all(sha(Path(p).read_bytes()) == h for p, h in inputs.items())
    receipt = {"schema": "pure-trello-wire-qualification/1", "status": "PASS" if result.wasSuccessful() and unchanged else "FAIL",
               "testMethodsRun": result.testsRun, "testMethodNames": names, "failures": len(result.failures),
               "errors": len(result.errors), "skipped": len(result.skipped), "inputsSHA256": inputs,
               "inputsUnchanged": unchanged, "retainedOriginalFilesChecked": len(TrelloTests.snapshots),
               "compilerExecutions": 0, "nativeExecutions": 0, "providerOperations": 0,
               "historicalP10AcceptanceInherited": False}
    args.result.write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
    print(json.dumps({"status": receipt["status"], "testMethodsRun": result.testsRun,
                      "receiptSHA256": sha(args.result.read_bytes()), "inputsUnchanged": unchanged}))
    return 0 if receipt["status"] == "PASS" else 1


if __name__ == "__main__":
    raise SystemExit(main())
