"""Native-probe wire controls and an explicit original-Pure artifact comparison.

Default execution uses synthetic component controls. Pass --originals to bind
the same controls to a retained run_original_pure.py output directory and also
compare its entire 17-action graph, every parameter/type and baseline header.
"""
from copy import deepcopy
import argparse
import hashlib
import json
from pathlib import Path
import plistlib
import subprocess
import sys
import tempfile
import unittest
import uuid
import unicodedata

import verify_url_setters as gate
import run_original_pure as runner


HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
NATIVE = ROOT / "docs/apple-runtime/macos-27"
LITERAL_URL = "https://example.test/דוגמה/🌸/e\u0301?keep=%2F&empty=#חלק"
DYNAMIC_URL = "https://example.test/שלום?q=%2F#fragment"
SUFFIXES = ["Literal", "Duplicate", "Empty", "Remove", "Dynamic", "Interpolated", "Chained"]
NAMES = ["event", "reminder", "urlText"] + [item + suffix for item in ("event", "reminder") for suffix in SUFFIXES]


def sha(data):
    return hashlib.sha256(data).hexdigest()


def strict(value):
    return json.dumps(value, sort_keys=True, ensure_ascii=True, allow_nan=False)


def native_reference(name, identities, state="WFVariableParameterState"):
    probes = json.loads((NATIVE / "encoding-table.json").read_text())
    result = deepcopy(probes["stateClasses"][state]["variable:ActionOutput"])
    value = result["Value"]
    if state == "WFURLStringParameterState":
        value = value["attachmentsByRange"]["{0, 1}"]
    value.update(OutputName=name, OutputUUID=identities[name])
    return result


def expected_actions(identities):
    # Authored literal values and ordering are independent of the DSL and gate.
    # URL state envelopes come from the retained actual native URL-state probes.
    actions = []
    for name, value in [("event", "public synthetic event placeholder"),
                        ("reminder", "public synthetic reminder placeholder"), ("urlText", DYNAMIC_URL)]:
        actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                        "WFWorkflowActionParameters": {"UUID": identities[name], "CustomOutputName": name,
                                                       "WFTextActionText": value}})
    for item, identifier, url_key in [
        ("event", "is.workflow.actions.setters.calendarevents", "WFCalendarEventContentItemURL"),
        ("reminder", "is.workflow.actions.setters.reminders", "WFReminderContentItemURL"),
    ]:
        dynamic = native_reference("urlText", identities, "WFURLStringParameterState")
        interpolated = deepcopy(dynamic)
        attachment = interpolated["Value"]["attachmentsByRange"]["{0, 1}"]
        prefix, between = "https://example.test/🌸?first=", "&second="
        first = len(prefix.encode("utf-16-le")) // 2
        second = first + 1 + len(between.encode("utf-16-le")) // 2
        assert (first, second) == (30, 39)
        interpolated["Value"] = {
            "string": prefix + "\ufffc" + between + "\ufffc",
            "attachmentsByRange": {f"{{{first}, 1}}": deepcopy(attachment),
                                   f"{{{second}, 1}}": deepcopy(attachment)},
        }
        variants = [("Literal", LITERAL_URL, item), ("Duplicate", LITERAL_URL, item),
                    ("Empty", "", item), ("Remove", "Remove", item),
                    ("Dynamic", dynamic, item), ("Interpolated", interpolated, item),
                    ("Chained", "https://example.test/after/" + item, item + "Literal")]
        for suffix, value, producer in variants:
            name = item + suffix
            params = {"UUID": identities[name], "CustomOutputName": name,
                      "WFInput": native_reference(producer, identities),
                      "WFContentItemPropertyName": "URL", "Mode": "Set", url_key: value}
            if item == "event":
                params["ValueLabel"] = True
            actions.append({"WFWorkflowActionIdentifier": identifier, "WFWorkflowActionParameters": params})
    return actions


def compare_whole_graph(actual, original_header):
    actions = actual["WFWorkflowActions"]
    assert [action["WFWorkflowActionParameters"].get("CustomOutputName") for action in actions] == NAMES
    identities = {name: actions[index]["WFWorkflowActionParameters"]["UUID"]
                  for index, name in enumerate(NAMES)}
    assert len({str(uuid.UUID(value)) for value in identities.values()}) == 17
    expected = deepcopy(original_header)
    assert "WFWorkflowActions" not in expected
    expected["WFWorkflowActions"] = expected_actions(identities)
    assert strict(actual) == strict(expected), "Complete original-Pure graph/header/type comparison failed"
    return identities


EXPECTED_CASES = {"acceptance": 0, "original-event-url": 0, "reject-extra-mode": 1,
                  "reject-structured-url": 1, "shortcut-input": 0}
INITIAL_FAILED_RECEIPT_SHA256 = "17fceb5119ce2ff129986d4bb568e3209773ef21d8a41da2770855dd4361c90d"
INITIAL_DRIVER_SHA256 = "f5df8be64240bda104b7620a3e05ef0d7591bc72d06be75d8f17fcd35155b60a"
INITIAL_BASELINE_SHA256 = "5b0a7927df8dda5ea5666314a5f368ec7c9e68bda1e22f95f3b6340217f5f042"


def verify_receipt(directory, names, initial_failure=False):
    raw_receipt = (directory / "originals/result.original.json").read_bytes()
    receipt = json.loads(raw_receipt)
    if initial_failure:
        # The first acceptance compile passed. The authored baseline then failed
        # parsing its double-quoted include; preserve that failed attempt exactly.
        assert sha(raw_receipt) == INITIAL_FAILED_RECEIPT_SHA256
        assert receipt["schema"] == "pure-urls-original-compile/1"
        assert receipt["status"] == "FAIL"
        assert receipt["error"] == "ValueError: Unexpected compiler exit for original-event-url"
        assert receipt["driverSHA256"] == INITIAL_DRIVER_SHA256
        assert names == list(EXPECTED_CASES)[:2]
    else:
        assert receipt["schema"] == "pure-urls-original-compile/2"
        assert receipt["status"] == "EXECUTED_ORIGINAL_PURE_BATCH" and receipt["error"] is None
        assert receipt["driverSHA256"] == sha((HERE / "run_original_pure.py").read_bytes())
        assert receipt["selectedCases"] == names
        assert receipt["completeExpectedBatch"] is (names == list(EXPECTED_CASES))
    assert receipt["binarySHA256"] == receipt["binarySHA256After"] == runner.common.BINARY_SHA256
    assert receipt["sourceStateBefore"] == receipt["sourceStateAfter"] == {
        "head": "bcc0095754e2cc0baaeb4d93dae172b8153b4716", "status": ""}
    assert receipt["architecture"] in {"aarch64", "arm64"} and receipt["uid"] == 1002
    assert receipt["protectedFilesCount"] == len(receipt["protectedSHA256"]) == 43
    assert receipt["protectedFilesUnchanged"] is True and receipt["postflightErrors"] == []
    assert receipt["sharedRunnerUnchanged"] is True
    assert receipt["sharedRunnerSHA256"] == sha(runner.SHARED_PATH.read_bytes()) == runner.SHARED_SHA256
    assert sha((directory / "originals/shared-runner.original.py").read_bytes()) == runner.SHARED_SHA256
    assert receipt["compilerBuilds"] == receipt["signingCalls"] == receipt["nativeExecutions"] == 0
    assert [row["name"] for row in receipt["steps"]] == names
    expected_inputs = {"urls_setters.cherri", *[f"fixtures/{name}.cherri" for name in EXPECTED_CASES]}
    assert set(receipt["inputsSHA256"]) == expected_inputs
    for name, expected in receipt["inputsSHA256"].items():
        retained = (directory / name).read_bytes()
        assert sha(retained) == expected
        if initial_failure and name == "fixtures/original-event-url.cherri":
            assert expected == INITIAL_BASELINE_SHA256
            assert retained.count(b'#include "actions/calendar"') == 1
            corrected = retained.replace(b'#include "actions/calendar"', b"#include 'actions/calendar'", 1)
            assert corrected == (HERE / name).read_bytes()
        else:
            assert retained == (HERE / name).read_bytes()
    for row in receipt["steps"]:
        name = row["name"]
        is_bad_include = initial_failure and name == "original-event-url"
        assert row["exitCode"] == (1 if is_bad_include else EXPECTED_CASES[name])
        assert row["expectedExitCode"] == EXPECTED_CASES[name]
        assert row["timedOut"] is False and row["sourceUnchanged"] is True
        assert row["sourceSHA256"] == receipt["inputsSHA256"][f"fixtures/{name}.cherri"]
        assert row["command"][2:] == ["--no-ansi", "--skip-sign"]
        for kind in ("stdout", "stderr"):
            assert sha((directory / "originals" / f"{name}.{kind}.original").read_bytes()) == row[kind + "SHA256"]
        artifact = directory / "fixtures" / f"{name}_unsigned.shortcut"
        if row["exitCode"] == 0:
            assert sha(artifact.read_bytes()) == row["unsignedSHA256"]
            assert artifact.stat().st_size == row["unsignedBytes"]
        else:
            assert not artifact.exists() and "unsignedSHA256" not in row
        if is_bad_include:
            assert (directory / "originals" / f"{name}.stdout.original").read_bytes() == b"Error: Use raw string (') for include file paths (1:10)\n"
    for name in set(EXPECTED_CASES) - set(names):
        assert not (directory / "fixtures" / f"{name}_unsigned.shortcut").exists()
        assert not (directory / "originals" / f"{name}.stdout.original").exists()
        assert not (directory / "originals" / f"{name}.stderr.original").exists()
    return {"status": receipt["status"], "receiptSHA256": sha(raw_receipt),
            "caseNames": names, "exitCodes": [r["exitCode"] for r in receipt["steps"]],
            "protectedSHA256": receipt["protectedSHA256"],
            "initialFailedChronologyRetained": initial_failure}


def verify_originals(directory, continuation=None):
    if continuation is None:
        batches = [verify_receipt(directory, list(EXPECTED_CASES))]
        locations = {name: directory for name in EXPECTED_CASES}
        actual_names = list(EXPECTED_CASES)
    else:
        batches = [verify_receipt(directory, list(EXPECTED_CASES)[:2], initial_failure=True),
                   verify_receipt(continuation, list(EXPECTED_CASES)[1:])]
        assert batches[0]["protectedSHA256"] == batches[1]["protectedSHA256"]
        locations = {name: directory if name == "acceptance" else continuation for name in EXPECTED_CASES}
        actual_names = ["acceptance", "original-event-url", *list(EXPECTED_CASES)[1:]]
    assert [name for batch in batches for name in batch["caseNames"]] == actual_names
    assert len(locations) == len(set(actual_names)) == 5
    # Only the original successful acceptance is promoted; the failed baseline
    # remains a failed attempt, and the corrected baseline is a separate call.
    assert actual_names.count("acceptance") == 1
    assert all(actual_names.count(name) == (2 if continuation is not None and name == "original-event-url" else 1)
               for name in EXPECTED_CASES)
    for name, error in [("reject-extra-mode", "Too many arguments"),
                        ("reject-structured-url", "Invalid value")]:
        assert error in (locations[name] / "originals" / f"{name}.stdout.original").read_text()
    raw = (locations["acceptance"] / "fixtures/acceptance_unsigned.shortcut").read_bytes()
    actual = plistlib.loads(raw)
    baseline = plistlib.loads((locations["original-event-url"] / "fixtures/original-event-url_unsigned.shortcut").read_bytes())
    header = {key: deepcopy(value) for key, value in baseline.items() if key != "WFWorkflowActions"}
    compare_whole_graph(actual, header)
    checked = gate.verify_bytes(raw)
    assert checked["checkedSetterCount"] == 14 and checked["totalActionCount"] == 17
    wrong = baseline["WFWorkflowActions"][1]["WFWorkflowActionParameters"]
    assert wrong["WFContentItemPropertyName"] == "URL"
    assert wrong["WFCalendarEventContentItemStartDate"] == LITERAL_URL
    assert "WFCalendarEventContentItemURL" not in wrong
    for workflow in [baseline, plistlib.loads((locations["shortcut-input"] / "fixtures/shortcut-input_unsigned.shortcut").read_bytes())]:
        try:
            gate.verify(workflow)
        except gate.WireError:
            pass
        else:
            raise AssertionError("Original unsupported wire must fail closed")
    return actual, {"status": "PASS_ORIGINAL_PURE_GRAPH_AND_BOUNDARIES",
                    "originalBatches": [{k: v for k, v in batch.items() if k != "protectedSHA256"} for batch in batches],
                    "originalCompilerInvocations": len(actual_names), "uniqueFixtureIdentities": 5,
                    "baselineParserFailureAttempts": 1 if continuation is not None else 0,
                    "qualifiedFixtureExits": EXPECTED_CASES, "unsignedSHA256": sha(raw),
                    "totalActions": 17, "urlSetters": 14, "allParametersAndTypesCompared": True,
                    "baselineHeaderCompared": True, "compilerBuilds": 0, "signingCalls": 0,
                    "nativeRuntimeCredit": False, "physicalIPadOSCredit": False}

class URLWireTests(unittest.TestCase):
    original_workflow = None

    @classmethod
    def setUpClass(cls):
        identities = {name: str(uuid.uuid5(uuid.NAMESPACE_URL, "synthetic-urls-control:" + name)) for name in NAMES}
        cls.workflow = cls.original_workflow or {"WFWorkflowActions": expected_actions(identities)}
        cls.manifest = json.loads((HERE / "manifest.json").read_text())

    def rejects(self, mutate, code="E_"):
        workflow = deepcopy(self.workflow)
        mutate(workflow["WFWorkflowActions"])
        with self.assertRaisesRegex(gate.WireError, code):
            gate.verify(workflow)

    def test_native_evidence_and_frozen_shared_primitives_have_exact_hashes(self):
        for source in self.manifest["nativeEvidence"]["sources"]:
            self.assertEqual(sha((ROOT / source["path"]).read_bytes()), source["sha256"])
        self.assertEqual(sha((HERE / "urls_setters.cherri").read_bytes()), self.manifest["module"]["sha256"])
        self.assertEqual(sha(gate.SHARED_PATH.read_bytes()), self.manifest["sharedVerifier"]["sha256"])
        self.assertEqual(sha(runner.SHARED_PATH.read_bytes()), self.manifest["sharedRunner"]["sha256"])
        self.assertEqual(sha((HERE / "run_original_pure.py").read_bytes()), self.manifest["runner"]["sha256"])

    def test_native_parameter_classes_defaults_and_roundtrips_support_bounded_profiles(self):
        data = json.loads((NATIVE / "parameter-encodings.json").read_text())
        roundtrips = json.loads((NATIVE / "encoding-roundtrips.json").read_text())["results"]
        for identifier, key in gate.PROFILES.items():
            params = {item["key"]: item for item in data["actionParameters"][identifier]}
            for name, cls in [(key, "WFURLStringParameterState"), ("WFInput", "WFVariableParameterState"),
                              ("Mode", "WFStringSubstitutableState"), ("WFContentItemPropertyName", "WFStringSubstitutableState")]:
                self.assertEqual(params[name]["singleStateClass"], cls)
            self.assertEqual(params[key]["class"], "WFURLParameter")
            self.assertIsNone(params[key]["default"])
            self.assertEqual(params["Mode"]["default"], "Set")
            if identifier.endswith("calendarevents"):
                self.assertIs(params["ValueLabel"]["default"], True)
            else:
                self.assertNotIn("ValueLabel", params)
        for cls, forms in {"WFVariableParameterState": ["attachment(output)"],
                           "WFURLStringParameterState": ["string", "tokenString"],
                           "WFStringSubstitutableState": ["string"]}.items():
            for form in forms:
                self.assertEqual(roundtrips[cls][form], "roundtrip")

    def test_fourteen_url_calls_preserve_literals_empty_remove_and_repeated_identity(self):
        result = gate.verify(self.workflow)
        self.assertEqual(result["totalActionCount"], 17)
        self.assertEqual(result["checkedSetterCount"], 14)
        self.assertEqual(result["uniqueProducerUUIDs"], 17)
        self.assertFalse(result["nativeRuntimeCredit"])
        self.assertFalse(result["otherActionParametersVerified"])
        for start, key in [(3, "WFCalendarEventContentItemURL"), (10, "WFReminderContentItemURL")]:
            params = [self.workflow["WFWorkflowActions"][index]["WFWorkflowActionParameters"]
                      for index in range(start, start + 4)]
            self.assertEqual([p[key] for p in params], [LITERAL_URL, LITERAL_URL, "", "Remove"])
            self.assertNotEqual(params[0]["UUID"], params[1]["UUID"])
            self.assertEqual({k: v for k, v in params[0].items() if k not in {"UUID", "CustomOutputName"}},
                             {k: v for k, v in params[1].items() if k not in {"UUID", "CustomOutputName"}})


    def test_property_mode_wrong_key_and_value_label_cannot_change_silently(self):
        changes = [{"Mode": "Remove"}, {"WFContentItemPropertyName": "Title"},
                   {"WFCalendarEventContentItemStartDate": "Remove"}, {"WFCalendarEventContentItemTitle": "Remove"},
                   {"RemoveSpecifiedValue": "Remove"}, {"ValueLabel": 1}]
        for change in changes:
            with self.subTest(change=change):
                self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].update(change))
        self.rejects(lambda a: a[10]["WFWorkflowActionParameters"].update(ValueLabel=True))

    def test_non_text_url_shapes_and_native_rejected_probes_are_rejected(self):
        native = json.loads((NATIVE / "encoding-roundtrips.json").read_text())["results"]["WFURLStringParameterState"]
        for form in ["attachment(output)", "attachment(variable)", "bool", "number", "wrappedSubject"]:
            self.assertEqual(native[form], "rejected")
        values = [None, True, 1, 1.0, [], {}, {"Value": {}, "WFSerializationType": "WFDictionaryFieldValue"},
                  deepcopy(self.workflow["WFWorkflowActions"][3]["WFWorkflowActionParameters"]["WFInput"])]
        for value in values:
            with self.subTest(value=value):
                self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].update(WFCalendarEventContentItemURL=value), "E_TITLE_SHAPE")

    def test_repeated_tokens_require_exact_utf16_offsets_and_all_attachments(self):
        for key in ["{29, 1}", "{30, 2}", "{030, 1}", "{30,1}", "{99, 1}"]:
            def mutate(actions):
                ranges = actions[8]["WFWorkflowActionParameters"]["WFCalendarEventContentItemURL"]["Value"]["attachmentsByRange"]
                ranges[key] = ranges.pop("{30, 1}")
            with self.subTest(key=key):
                self.rejects(mutate, "E_TITLE_RANGE")
        self.rejects(lambda a: a[8]["WFWorkflowActionParameters"]["WFCalendarEventContentItemURL"]["Value"]["attachmentsByRange"].pop("{39, 1}"), "E_TITLE_RANGE")

    def test_duplicate_or_forward_uuid_reference_is_rejected(self):
        self.rejects(lambda a: a[4]["WFWorkflowActionParameters"].update(UUID=a[3]["WFWorkflowActionParameters"]["UUID"].upper()), "E_DUPLICATE_UUID")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(OutputUUID=a[4]["WFWorkflowActionParameters"]["UUID"], OutputName="eventDuplicate"), "E_REFERENCE_ORDER")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(OutputUUID="not-a-uuid"), "E_UUID")

    def test_missing_or_fabricated_producer_name_is_rejected(self):
        self.rejects(lambda a: a[0]["WFWorkflowActionParameters"].pop("CustomOutputName"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(OutputName="fabricated"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[0]["WFWorkflowActionParameters"].pop("UUID"), "E_REFERENCE_ORDER")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].pop("UUID"), "E_OUTPUT_NAME")

    def test_unsupported_global_mutable_and_aggrandized_forms_reject_directly(self):
        for reference in [{"Type": "ExtensionInput"}, {"Type": "Variable", "VariableName": "urlText"},
                          {"Type": "ActionOutput", "OutputName": "urlText", "OutputUUID": str(uuid.uuid4()), "Aggrandizements": []}]:
            with self.subTest(reference=reference):
                with self.assertRaisesRegex(gate.WireError, "E_REFERENCE"):
                    gate.shared.reference(reference, 3, {})

    def test_cli_reads_original_bytes_without_modification(self):
        raw = plistlib.dumps(self.workflow, sort_keys=False)
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "synthetic.shortcut"
            path.write_bytes(raw)
            result = subprocess.run([sys.executable, "-B", str(HERE / "verify_url_setters.py"), str(path)], capture_output=True)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(json.loads(result.stdout)["inputSHA256"], sha(raw))
            self.assertEqual(path.read_bytes(), raw)

    def test_complete_graph_oracle_rejects_url_rewriting_unknown_data_and_dropped_action(self):
        header = {key: deepcopy(value) for key, value in self.workflow.items() if key != "WFWorkflowActions"}
        compare_whole_graph(self.workflow, header)
        def decode_percent(workflow):
            workflow["WFWorkflowActions"][3]["WFWorkflowActionParameters"]["WFCalendarEventContentItemURL"] = LITERAL_URL.replace("%2F", "/")
        def normalize_unicode(workflow):
            workflow["WFWorkflowActions"][3]["WFWorkflowActionParameters"]["WFCalendarEventContentItemURL"] = unicodedata.normalize("NFC", LITERAL_URL)
        def unrelated_parameter(workflow):
            workflow["WFWorkflowActions"][0]["WFWorkflowActionParameters"]["unobservedParameter"] = True
        def unrelated_header(workflow):
            workflow["unobservedHeader"] = 1.0
        def drop_duplicate(workflow):
            workflow["WFWorkflowActions"].pop(4)
        for mutate in [decode_percent, normalize_unicode, unrelated_parameter, unrelated_header, drop_duplicate]:
            with self.subTest(mutation=mutate.__name__):
                changed = deepcopy(self.workflow)
                mutate(changed)
                with self.assertRaises(AssertionError):
                    compare_whole_graph(changed, header)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--originals", type=Path)
    parser.add_argument("--continuation", type=Path, help="Immutable successor output after the retained first baseline parser failure")
    args = parser.parse_args()
    if args.continuation and not args.originals:
        parser.error("--continuation requires --originals")
    original = None
    if args.originals:
        URLWireTests.original_workflow, original = verify_originals(args.originals, args.continuation)
    result = unittest.TextTestRunner(verbosity=2).run(unittest.defaultTestLoader.loadTestsFromTestCase(URLWireTests))
    print(json.dumps({"status": "PASS" if result.wasSuccessful() else "FAIL", "tests": result.testsRun,
                      "failures": len(result.failures), "errors": len(result.errors), "skips": len(result.skipped),
                      "inputMode": "ORIGINAL_PURE_ARTIFACT" if args.originals else "SYNTHETIC_COMPONENT_CONTROL",
                      "originalComparison": original, "nativeRuntimeCredit": False}, sort_keys=True))
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    raise SystemExit(main())
