"""Native-probe controls; --originals also compares the complete actual Pure graph.

Only synthetic fixtures and unsigned wire are inspected. No Shortcut is run.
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

import run_original_pure as runner
import verify_switch_setters as gate


HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
NATIVE = ROOT / "docs/apple-runtime/macos-27"
SUFFIXES = ["LiteralTrue", "LiteralFalse", "DynamicTrue", "DynamicFalse", "Chained"]
NAMES = ["event", "reminder", "enabled", "disabled"] + [prefix + suffix
         for prefix in ("event", "completed", "flagged") for suffix in SUFFIXES]


def sha(data):
    return hashlib.sha256(data).hexdigest()


def strict(value):
    # JSON distinguishes true, 1 and 1.0; normal dict equality does not.
    return json.dumps(value, sort_keys=True, ensure_ascii=True, allow_nan=False)


def native_reference(name, identities, state="WFVariableParameterState"):
    probes = json.loads((NATIVE / "encoding-table.json").read_text())
    result = deepcopy(probes["stateClasses"][state]["variable:ActionOutput"])
    result["Value"].update(OutputName=name, OutputUUID=identities[name])
    return result


def expected_actions(identities):
    # Independent authored graph: do not read production profiles/module to
    # choose expected properties, keys, values, count, type or order.
    actions = []
    for name, identifier, key, value in [
        ("event", "is.workflow.actions.gettext", "WFTextActionText", "public synthetic event placeholder"),
        ("reminder", "is.workflow.actions.gettext", "WFTextActionText", "public synthetic reminder placeholder"),
        ("enabled", "is.workflow.actions.number", "WFNumberActionNumber", "1"),
        ("disabled", "is.workflow.actions.number", "WFNumberActionNumber", "0"),
    ]:
        actions.append({"WFWorkflowActionIdentifier": identifier,
                        "WFWorkflowActionParameters": {"UUID": identities[name], "CustomOutputName": name, key: value}})
    for prefix, producer, identifier, property_name, key in [
        ("event", "event", "is.workflow.actions.setters.calendarevents", "Is All Day", "WFCalendarEventContentItemIsAllDay"),
        ("completed", "reminder", "is.workflow.actions.setters.reminders", "Is Completed", "WFReminderContentItemIsCompleted"),
        ("flagged", "reminder", "is.workflow.actions.setters.reminders", "Is Flagged", "WFReminderContentItemIsFlagged"),
    ]:
        variants = [("LiteralTrue", True, producer), ("LiteralFalse", False, producer),
                    ("DynamicTrue", native_reference("enabled", identities, "WFBooleanSubstitutableState"), producer),
                    ("DynamicFalse", native_reference("disabled", identities, "WFBooleanSubstitutableState"), producer),
                    ("Chained", False, prefix + "LiteralTrue")]
        for suffix, value, input_name in variants:
            name = prefix + suffix
            params = {"UUID": identities[name], "CustomOutputName": name,
                      "WFInput": native_reference(input_name, identities),
                      "WFContentItemPropertyName": property_name, "Mode": "Set", key: value}
            if prefix == "event":
                params["ValueLabel"] = True
            actions.append({"WFWorkflowActionIdentifier": identifier, "WFWorkflowActionParameters": params})
    return actions


def compare_graph(actual, baseline):
    actions = actual["WFWorkflowActions"]
    assert [a["WFWorkflowActionParameters"].get("CustomOutputName") for a in actions] == NAMES
    identities = {name: actions[i]["WFWorkflowActionParameters"]["UUID"] for i, name in enumerate(NAMES)}
    assert len({str(uuid.UUID(value)) for value in identities.values()}) == 19
    expected = {key: deepcopy(value) for key, value in baseline.items() if key != "WFWorkflowActions"}
    expected["WFWorkflowActions"] = expected_actions(identities)
    assert strict(actual) == strict(expected), "Complete original-Pure graph/header/type comparison failed"


def verify_originals(directory):
    raw_receipt = (directory / "originals/result.original.json").read_bytes()
    receipt = json.loads(raw_receipt)
    assert receipt["status"] == "EXECUTED_ORIGINAL_PURE_BATCH"
    assert receipt["binarySHA256"] == receipt["binarySHA256After"] == runner.common.BINARY_SHA256
    assert receipt["sourceStateBefore"] == receipt["sourceStateAfter"] == {
        "head": "bcc0095754e2cc0baaeb4d93dae172b8153b4716", "status": ""}
    assert receipt["architecture"] in {"aarch64", "arm64"} and receipt["uid"] == 1002
    assert receipt["protectedFilesUnchanged"] is True and receipt["postflightErrors"] == []
    assert receipt["sharedRunnerUnchanged"] is True
    assert receipt["sharedRunnerSHA256"] == sha(runner.SHARED_PATH.read_bytes()) == runner.SHARED_SHA256
    assert sha((directory / "originals/shared-runner.original.py").read_bytes()) == runner.SHARED_SHA256
    assert receipt["driverSHA256"] == sha((HERE / "run_original_pure.py").read_bytes())
    assert receipt["compilerBuilds"] == receipt["signingCalls"] == receipt["nativeExecutions"] == 0
    expected_cases = {"acceptance": 0, "original-event-boolean-text": 0, "reject-string": 1,
                      "reject-number": 1, "reject-extra-mode": 1, "shortcut-input": 0}
    assert [row["name"] for row in receipt["steps"]] == list(expected_cases)
    expected_inputs = {"switch_setters.cherri", *[f"fixtures/{name}.cherri" for name in expected_cases]}
    assert set(receipt["inputsSHA256"]) == expected_inputs
    for name, expected in receipt["inputsSHA256"].items():
        assert sha((directory / name).read_bytes()) == sha((HERE / name).read_bytes()) == expected
    for row in receipt["steps"]:
        name = row["name"]
        assert row["exitCode"] == row["expectedExitCode"] == expected_cases[name]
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
    for name, expected_error in [("reject-string", "Invalid value"), ("reject-number", "Invalid value"),
                                 ("reject-extra-mode", "Too many arguments")]:
        assert expected_error in (directory / "originals" / f"{name}.stdout.original").read_text()
    raw = (directory / "fixtures/acceptance_unsigned.shortcut").read_bytes()
    actual = plistlib.loads(raw)
    baseline = plistlib.loads((directory / "fixtures/original-event-boolean-text_unsigned.shortcut").read_bytes())
    compare_graph(actual, baseline)
    result = gate.verify_bytes(raw)
    assert result["checkedSetterCount"] == 15 and result["totalActionCount"] == 19
    wrong = baseline["WFWorkflowActions"][1]["WFWorkflowActionParameters"]
    assert wrong["WFContentItemPropertyName"] == "Is All Day"
    assert wrong["WFCalendarEventContentItemStartDate"] == "true"
    assert "WFCalendarEventContentItemIsAllDay" not in wrong
    for workflow in [baseline, plistlib.loads((directory / "fixtures/shortcut-input_unsigned.shortcut").read_bytes())]:
        try:
            gate.verify(workflow)
        except gate.WireError:
            pass
        else:
            raise AssertionError("Unsupported original output must fail closed")
    return actual, {"status": "PASS_ORIGINAL_PURE_GRAPH_AND_BOUNDARIES",
                    "originalReceiptSHA256": sha(raw_receipt), "unsignedSHA256": sha(raw),
                    "totalActions": 19, "switchSetters": 15, "allParametersAndTypesCompared": True,
                    "baselineHeaderCompared": True, "nativeRuntimeCredit": False, "physicalIPadOSCredit": False}


class SwitchWireTests(unittest.TestCase):
    original_workflow = None

    @classmethod
    def setUpClass(cls):
        identities = {name: str(uuid.uuid5(uuid.NAMESPACE_URL, "synthetic-switch-control:" + name)) for name in NAMES}
        cls.workflow = cls.original_workflow or {"WFWorkflowActions": expected_actions(identities)}
        cls.manifest = json.loads((HERE / "manifest.json").read_text())

    def rejects(self, change, code="E_"):
        workflow = deepcopy(self.workflow)
        change(workflow["WFWorkflowActions"])
        with self.assertRaisesRegex(gate.WireError, code):
            gate.verify(workflow)

    def test_native_sources_module_and_both_frozen_dependencies_are_exact(self):
        for source in self.manifest["nativeEvidence"]["sources"]:
            self.assertEqual(sha((ROOT / source["path"]).read_bytes()), source["sha256"])
        self.assertEqual(sha((HERE / "switch_setters.cherri").read_bytes()), self.manifest["module"]["sha256"])
        self.assertEqual(sha(gate.SHARED_PATH.read_bytes()), self.manifest["sharedVerifier"]["sha256"])
        self.assertEqual(sha(runner.SHARED_PATH.read_bytes()), self.manifest["sharedRunner"]["sha256"])

    def test_native_switch_classes_defaults_and_observed_forms(self):
        encodings = json.loads((NATIVE / "parameter-encodings.json").read_text())
        roundtrips = json.loads((NATIVE / "encoding-roundtrips.json").read_text())["results"]
        for (identifier, _), key in gate.PROFILES.items():
            params = {p["key"]: p for p in encodings["actionParameters"][identifier]}
            self.assertEqual(params[key]["singleStateClass"], "WFBooleanSubstitutableState")
            self.assertEqual(params[key]["class"], "WFSwitchParameter")
            self.assertIsNone(params[key]["default"])
            self.assertEqual(params["WFInput"]["singleStateClass"], "WFVariableParameterState")
            self.assertEqual(params["Mode"]["default"], "Set")
            if identifier.endswith("calendarevents"):
                self.assertIs(params["ValueLabel"]["default"], True)
            else:
                self.assertNotIn("ValueLabel", params)
        self.assertEqual(roundtrips["WFBooleanSubstitutableState"]["bool"], "roundtrip")
        self.assertEqual(roundtrips["WFBooleanSubstitutableState"]["attachment(output)"], "roundtrip")
        self.assertNotEqual(roundtrips["WFBooleanSubstitutableState"]["string"], "roundtrip")
        self.assertEqual(roundtrips["WFBooleanSubstitutableState"]["tokenString"], "rejected")

    def test_all_fifteen_calls_keep_true_false_and_distinct_producer_identity(self):
        result = gate.verify(self.workflow)
        self.assertEqual((result["totalActionCount"], result["checkedSetterCount"], result["uniqueProducerUUIDs"]), (19, 15, 19))
        self.assertFalse(result["nativeRuntimeCredit"])
        self.assertFalse(result["otherActionParametersVerified"])
        for start, key in [(4, "WFCalendarEventContentItemIsAllDay"), (9, "WFReminderContentItemIsCompleted"),
                           (14, "WFReminderContentItemIsFlagged")]:
            params = [self.workflow["WFWorkflowActions"][i]["WFWorkflowActionParameters"] for i in range(start, start + 5)]
            self.assertIs(params[0][key], True)
            self.assertIs(params[1][key], False)
            self.assertIs(params[4][key], False)
            self.assertEqual(params[2][key]["Value"]["OutputName"], "enabled")
            self.assertEqual(params[3][key]["Value"]["OutputName"], "disabled")
            self.assertEqual(params[4]["WFInput"]["Value"]["OutputUUID"], params[0]["UUID"])

    def test_numbers_strings_and_non_boolean_shapes_do_not_become_switches(self):
        for value in [0, 1, 1.0, 0.0, -1, float("nan"), "true", "false", "Remove", "", None, [], {},
                      {"Value": {"string": "true", "attachmentsByRange": {}}, "WFSerializationType": "WFTextTokenString"}]:
            with self.subTest(value=value):
                self.rejects(lambda a: a[4]["WFWorkflowActionParameters"].update(WFCalendarEventContentItemIsAllDay=value))

    def test_property_identifier_keys_and_fixed_mode_cannot_drift(self):
        for change in [{"Mode": "Remove"}, {"RemoveSpecifiedValue": True}, {"WFContentItemPropertyName": "Title"},
                       {"WFContentItemPropertyName": []}, {"WFCalendarEventContentItemStartDate": True},
                       {"WFReminderContentItemIsCompleted": True}, {"ValueLabel": 1}]:
            with self.subTest(change=change):
                self.rejects(lambda a: a[4]["WFWorkflowActionParameters"].update(change))
        self.rejects(lambda a: a[9]["WFWorkflowActionParameters"].update(ValueLabel=True))
        self.rejects(lambda a: a[9]["WFWorkflowActionParameters"].update(WFContentItemPropertyName="Is Flagged"))
        self.rejects(lambda a: a[5]["WFWorkflowActionParameters"].pop("WFCalendarEventContentItemIsAllDay"))

    def test_input_and_boolean_reference_need_unique_earlier_real_named_producers(self):
        self.rejects(lambda a: a[5]["WFWorkflowActionParameters"].update(UUID=a[4]["WFWorkflowActionParameters"]["UUID"].upper()), "E_DUPLICATE_UUID")
        self.rejects(lambda a: a[6]["WFWorkflowActionParameters"]["WFCalendarEventContentItemIsAllDay"]["Value"].update(OutputUUID=a[7]["WFWorkflowActionParameters"]["UUID"], OutputName="eventDynamicFalse"), "E_REFERENCE_ORDER")
        self.rejects(lambda a: a[2]["WFWorkflowActionParameters"].pop("CustomOutputName"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[6]["WFWorkflowActionParameters"]["WFCalendarEventContentItemIsAllDay"]["Value"].update(OutputName="fabricated"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[6]["WFWorkflowActionParameters"]["WFCalendarEventContentItemIsAllDay"]["Value"].update(OutputUUID="invalid"), "E_UUID")
        self.rejects(lambda a: a[4]["WFWorkflowActionParameters"].pop("UUID"), "E_OUTPUT_NAME")

    def test_global_mutable_aggrandized_and_malformed_attachments_fail_directly(self):
        for value in [{"Type": "ExtensionInput"}, {"Type": "Variable", "VariableName": "enabled"},
                      {"Type": "ActionOutput", "OutputUUID": str(uuid.uuid4()), "OutputName": "enabled", "Aggrandizements": []}]:
            with self.subTest(value=value), self.assertRaisesRegex(gate.WireError, "E_REFERENCE"):
                gate.shared.reference(value, 6, {})
        for value in [{"WFSerializationType": "WFTextTokenAttachment", "Value": []},
                      {"WFSerializationType": "WFTextTokenAttachment", "Value": {}, "Extra": True}]:
            self.rejects(lambda a: a[6]["WFWorkflowActionParameters"].update(WFCalendarEventContentItemIsAllDay=value))

    def test_full_graph_comparison_checks_types_and_unrelated_seed_parameters(self):
        baseline = {k: deepcopy(v) for k, v in self.workflow.items() if k != "WFWorkflowActions"}
        compare_graph(self.workflow, baseline)
        for index, key, value in [(4, "WFCalendarEventContentItemIsAllDay", 1), (2, "WFNumberActionNumber", 1),
                                  (0, "WFTextActionText", "changed unrelated seed")]:
            changed = deepcopy(self.workflow)
            changed["WFWorkflowActions"][index]["WFWorkflowActionParameters"][key] = value
            with self.subTest(index=index), self.assertRaises(AssertionError):
                compare_graph(changed, baseline)

    def test_missing_actions_or_unsupported_setter_property_cannot_pass(self):
        for value in [{}, {"WFWorkflowActions": []}, {"WFWorkflowActions": "false"}]:
            with self.subTest(value=value), self.assertRaises(gate.WireError):
                gate.verify(value)
        self.rejects(lambda a: a[14]["WFWorkflowActionParameters"].update(WFContentItemPropertyName="Notes"), "E_SETTER_PROFILE")

    def test_cli_reports_exact_input_hash_and_leaves_artifact_bytes_unchanged(self):
        raw = plistlib.dumps(self.workflow, sort_keys=False)
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "synthetic.shortcut"
            path.write_bytes(raw)
            result = subprocess.run([sys.executable, "-B", str(HERE / "verify_switch_setters.py"), str(path)], capture_output=True)
            self.assertEqual(result.returncode, 0, result.stderr)
            report = json.loads(result.stdout)
            self.assertEqual(report["inputSHA256"], sha(raw))
            self.assertEqual(report["totalActionCount"], 19)
            self.assertEqual(path.read_bytes(), raw)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--originals", type=Path)
    args = parser.parse_args()
    original = None
    if args.originals:
        SwitchWireTests.original_workflow, original = verify_originals(args.originals)
    result = unittest.TextTestRunner(verbosity=2).run(unittest.defaultTestLoader.loadTestsFromTestCase(SwitchWireTests))
    print(json.dumps({"status": "PASS" if result.wasSuccessful() else "FAIL", "tests": result.testsRun,
                      "failures": len(result.failures), "errors": len(result.errors), "skips": len(result.skipped),
                      "inputMode": "ORIGINAL_PURE_ARTIFACT" if args.originals else "SYNTHETIC_COMPONENT_CONTROL",
                      "originalComparison": original, "nativeRuntimeCredit": False}, sort_keys=True))
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    raise SystemExit(main())
