"""Focused controls using one original-Pure eight-fixture batch.

The complete graph oracle uses retained native envelopes and fixture literals;
it does not obtain expected parameters from the module or wire gate.
"""
from copy import deepcopy
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import plistlib
import subprocess
import sys
import tempfile
import unittest
import uuid

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
NATIVE = ROOT / "docs/apple-runtime/macos-27"
spec = importlib.util.spec_from_file_location("reminder_priority_wire_gate", HERE / "verify_reminder_priority.py")
gate = importlib.util.module_from_spec(spec)
spec.loader.exec_module(gate)
NAMES = ["reminderA", "reminderB", "priorityNone", "priorityLow", "priorityMedium",
         "priorityHigh", "priorityRepeated", "priorityChained"]
EXPECTED_CASES = {"acceptance": 0, "original-baseline": 0, "original-missing-action": 1,
                  "reject-unknown-priority": 1, "reject-number-priority": 1,
                  "reject-boolean-priority": 1, "dynamic-priority": 0, "nil-priority": 0}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def strict(value):
    return json.dumps(value, sort_keys=True, ensure_ascii=True, allow_nan=False)


def native_reference(name, identities):
    states = json.loads((NATIVE / "encoding-table.json").read_text())["stateClasses"]
    value = deepcopy(states["WFVariableParameterState"]["variable:ActionOutput"])
    value["Value"].update(OutputName=name, OutputUUID=identities[name])
    return value


def expected_actions(identities):
    actions = []
    for name, text in [("reminderA", "public synthetic reminder A"),
                       ("reminderB", "public synthetic reminder B")]:
        actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                        "WFWorkflowActionParameters": {"UUID": identities[name], "CustomOutputName": name,
                                                       "WFTextActionText": text}})
    # These exact native case IDs are independently asserted below. Their
    # authoring order exercises every value and repeated/chained references.
    for name, reminder, priority in [("priorityNone", "reminderA", "None"),
                                    ("priorityLow", "reminderA", "Low"),
                                    ("priorityMedium", "reminderB", "Medium"),
                                    ("priorityHigh", "reminderA", "High"),
                                    ("priorityRepeated", "reminderA", "High"),
                                    ("priorityChained", "priorityHigh", "Medium")]:
        actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.setters.reminders",
                        "WFWorkflowActionParameters": {"UUID": identities[name], "CustomOutputName": name,
                            "WFInput": native_reference(reminder, identities),
                            "WFReminderContentItemPriority": priority,
                            "WFContentItemPropertyName": "Priority", "Mode": "Set"}})
    return actions


def compare_whole_graph(actual, original_header):
    actions = actual["WFWorkflowActions"]
    assert [a["WFWorkflowActionParameters"].get("CustomOutputName") for a in actions] == NAMES
    identities = {name: actions[index]["WFWorkflowActionParameters"]["UUID"] for index, name in enumerate(NAMES)}
    assert len({str(uuid.UUID(value)) for value in identities.values()}) == 8
    expected = deepcopy(original_header)
    assert "WFWorkflowActions" not in expected
    expected["WFWorkflowActions"] = expected_actions(identities)
    assert strict(actual) == strict(expected), "Complete graph/header/parameter/type comparison failed"
    return identities


def verify_originals(directory):
    manifest = json.loads((HERE / "manifest.json").read_text())
    raw_receipt = (directory / "compile.original.json").read_bytes()
    receipt = json.loads(raw_receipt)
    assert receipt["schema"] == "pure-reminder-priority-original-compile/1"
    assert receipt["status"] == "EXECUTED_ORIGINAL_SOURCE_AMD64_EIGHT_CASES"
    assert receipt["selectedCases"] == list(EXPECTED_CASES) and receipt["expectedExitCodes"] == EXPECTED_CASES
    assert receipt["fixtureCalls"] == 8 and receipt["compilerBuilds"] == receipt["signingCalls"] == receipt["nativeExecutions"] == 0
    assert receipt["sourceCommit"] == manifest["producer"]["sourceCommit"]
    assert receipt["sourceTree"] == manifest["producer"]["sourceTree"]
    assert receipt["sourceBefore"] == receipt["sourceAfter"] == 112
    assert len(receipt["sourceSHA256Before"]) == 112
    assert receipt["sourceSHA256Before"] == receipt["sourceSHA256After"]
    assert receipt["binarySHA256"] == receipt["binaryAfter"]["sha256"] == manifest["producer"]["binarySHA256"]
    assert receipt["buildReceiptSHA256"] == manifest["producer"]["buildReceiptSHA256"]
    assert receipt["serviceSHA256"] == manifest["processHelper"]["sha256"]
    assert receipt["driverSHA256"] == sha((HERE / "run_original_pure.py").read_bytes())
    assert receipt["architecture"] == "x86_64" and receipt["oracleAccess"] is False
    assert receipt["historicalARM64ProducerCredit"] is False and receipt["allInputsUnchanged"] is True
    assert receipt["inputsBefore"] == receipt["inputsAfter"]
    assert receipt.get("error") is None and receipt.get("postflightError") is None
    for name, expected in receipt["inputsBefore"].items():
        data = (ROOT / name).read_bytes()
        assert {"bytes": len(data), "sha256": sha(data)} == expected
    expected_copies = {"reminder_priority_setter.cherri", *[f"fixtures/{name}.cherri" for name in EXPECTED_CASES]}
    assert set(receipt["copiedInputs"]) == expected_copies
    for name, expected in receipt["copiedInputs"].items():
        data = (directory / name).read_bytes()
        assert data == (HERE / name).read_bytes()
        assert {"bytes": len(data), "sha256": sha(data)} == expected
    assert [row["name"] for row in receipt["steps"]] == list(EXPECTED_CASES)
    for row in receipt["steps"]:
        name, process = row["name"], row["process"]
        assert process["exitCode"] == row["expectedExitCode"] == EXPECTED_CASES[name]
        assert process["timedOut"] is False and process["cancelled"] is False
        assert process["cleanup"]["groupGone"] is True and process["cleanup"]["signals"] == []
        assert process["pid"] == process["pgid"] == process["sid"]
        assert process["argv"][2:] == ["--no-ansi", "--skip-sign"]
        assert row["source"] == receipt["copiedInputs"][f"fixtures/{name}.cherri"]
        for stream in ("stdout", "stderr"):
            data = (directory / name / f"{stream}.original.bin").read_bytes()
            assert {"bytes": len(data), "sha256": sha(data)} == row[stream]
        artifact = directory / "fixtures" / f"{name}_unsigned.shortcut"
        assert artifact.exists() is (EXPECTED_CASES[name] == 0)
        if artifact.exists():
            data = artifact.read_bytes()
            assert {"bytes": len(data), "sha256": sha(data)} == row["unsignedArtifact"]
        else:
            assert "unsignedArtifact" not in row
    diagnostics = {}
    for name, needle in [("original-missing-action", "Undefined action 'editReminder()'"),
                         ("reject-unknown-priority", "Invalid value 'high'"),
                         ("reject-number-priority", "Invalid value"),
                         ("reject-boolean-priority", "Invalid value")]:
        text = (directory / name / "stdout.original.bin").read_text() + (directory / name / "stderr.original.bin").read_text()
        assert needle in text
        diagnostics[name] = needle
    raw = (directory / "fixtures/acceptance_unsigned.shortcut").read_bytes()
    actual = plistlib.loads(raw)
    baseline = plistlib.loads((directory / "fixtures/original-baseline_unsigned.shortcut").read_bytes())
    header = {key: deepcopy(value) for key, value in baseline.items() if key != "WFWorkflowActions"}
    compare_whole_graph(actual, header)
    baseline_actions = baseline["WFWorkflowActions"]
    assert [a["WFWorkflowActionParameters"]["CustomOutputName"] for a in baseline_actions] == ["reminderA", "reminderB"]
    baseline_ids = {a["WFWorkflowActionParameters"]["CustomOutputName"]: a["WFWorkflowActionParameters"]["UUID"] for a in baseline_actions}
    # Only the first two producer rows are needed; the independent setter
    # oracle requires all names, so fill the unused IDs without reading output.
    baseline_ids.update({name: str(uuid.uuid5(uuid.NAMESPACE_URL, "unused-baseline:" + name)) for name in NAMES[2:]})
    assert strict(baseline_actions) == strict(expected_actions(baseline_ids)[:2])
    assert len({str(uuid.UUID(a["WFWorkflowActionParameters"]["UUID"])) for a in baseline_actions}) == 2

    dynamic = plistlib.loads((directory / "fixtures/dynamic-priority_unsigned.shortcut").read_bytes())
    dynamic_actions = dynamic["WFWorkflowActions"]
    assert [a["WFWorkflowActionParameters"]["CustomOutputName"] for a in dynamic_actions] == ["reminder", "priority", "result"]
    dynamic_ids = {a["WFWorkflowActionParameters"]["CustomOutputName"]: a["WFWorkflowActionParameters"]["UUID"] for a in dynamic_actions}
    token = deepcopy(json.loads((NATIVE / "encoding-table.json").read_text())["stateClasses"]
                     ["WFVariableStringParameterState"]["variable:ActionOutput"])
    token["Value"]["attachmentsByRange"]["{0, 1}"].update(OutputName="priority", OutputUUID=dynamic_ids["priority"])
    expected_dynamic = [{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                         "WFWorkflowActionParameters": {"UUID": dynamic_ids["reminder"], "CustomOutputName": "reminder",
                                                        "WFTextActionText": "public synthetic reminder"}},
                        {"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                         "WFWorkflowActionParameters": {"UUID": dynamic_ids["priority"], "CustomOutputName": "priority",
                                                        "WFTextActionText": "High"}},
                        {"WFWorkflowActionIdentifier": "is.workflow.actions.setters.reminders",
                         "WFWorkflowActionParameters": {"UUID": dynamic_ids["result"], "CustomOutputName": "result",
                             "WFInput": native_reference("reminder", dynamic_ids), "WFReminderContentItemPriority": token,
                             "WFContentItemPropertyName": "Priority", "Mode": "Set"}}]
    assert strict(dynamic_actions) == strict(expected_dynamic)
    assert len({str(uuid.UUID(value)) for value in dynamic_ids.values()}) == 3
    nil_input = plistlib.loads((directory / "fixtures/nil-priority_unsigned.shortcut").read_bytes())
    nil_actions = nil_input["WFWorkflowActions"]
    assert [a["WFWorkflowActionParameters"]["CustomOutputName"] for a in nil_actions] == ["reminder", "result"]
    nil_ids = {a["WFWorkflowActionParameters"]["CustomOutputName"]: a["WFWorkflowActionParameters"]["UUID"] for a in nil_actions}
    expected_nil = [{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                     "WFWorkflowActionParameters": {"UUID": nil_ids["reminder"], "CustomOutputName": "reminder",
                                                    "WFTextActionText": "public synthetic reminder"}},
                    {"WFWorkflowActionIdentifier": "is.workflow.actions.setters.reminders",
                     "WFWorkflowActionParameters": {"UUID": nil_ids["result"], "CustomOutputName": "result",
                         "WFInput": native_reference("reminder", nil_ids),
                         "WFContentItemPropertyName": "Priority", "Mode": "Set"}}]
    assert strict(nil_actions) == strict(expected_nil)
    assert len({str(uuid.UUID(value)) for value in nil_ids.values()}) == 2
    errors = []
    for workflow, code in [(dynamic, "E_PRIORITY_VALUE"), (nil_input, "E_SETTER_KEYS")]:
        try:
            gate.verify(workflow)
        except gate.WireError as error:
            assert str(error).startswith(code)
            errors.append(str(error))
        else:
            raise AssertionError("Unsupported original wire must fail closed")
    result = gate.verify_bytes(raw)
    assert result["totalActionCount"] == 8 and result["checkedSetterCount"] == 6
    return actual, raw, {"status": "PASS_ORIGINAL_PURE_GRAPH_AND_BOUNDARIES",
                         "compileReceiptSHA256": sha(raw_receipt), "compilerInvocations": 8,
                         "qualifiedFixtureExits": EXPECTED_CASES, "totalActions": 8,
                         "reminderPrioritySetters": 6, "uniqueActionUUIDs": 8, "backwardInputReferences": 6,
                         "allParametersAndTypesCompared": True, "baselineHeaderCompared": True,
                         "unsignedSHA256": sha(raw), "unsupportedWireErrors": errors,
                         "compilerRejectionDiagnostics": diagnostics,
                         "nativeRuntimeCredit": False, "physicalIPadOSCredit": False}


class ReminderPriorityWireTests(unittest.TestCase):
    original_workflow = None
    original_bytes = None
    original_path = None

    @classmethod
    def setUpClass(cls):
        identities = {name: str(uuid.uuid5(uuid.NAMESPACE_URL, "synthetic-reminder-priority-control:" + name)) for name in NAMES}
        cls.workflow = cls.original_workflow if cls.original_workflow is not None else {"WFWorkflowActions": expected_actions(identities)}
        cls.manifest = json.loads((HERE / "manifest.json").read_text())

    def rejects(self, mutate, code="E_"):
        workflow = deepcopy(self.workflow)
        mutate(workflow["WFWorkflowActions"])
        with self.assertRaisesRegex(gate.WireError, code):
            gate.verify(workflow)

    def test_native_sources_module_and_frozen_reference_guard_have_exact_hashes(self):
        for source in self.manifest["nativeEvidence"]["sources"]:
            self.assertEqual(sha((ROOT / source["path"]).read_bytes()), source["sha256"])
        self.assertEqual(sha((HERE / "reminder_priority_setter.cherri").read_bytes()), self.manifest["module"]["sha256"])
        self.assertEqual(sha(gate.SHARED_PATH.read_bytes()), self.manifest["sharedVerifier"]["sha256"])

    def test_native_case_ids_string_state_and_mode_are_observed_without_value_label(self):
        toolkit = json.loads((NATIVE / "toolkit-registry.json").read_text())["tools"]
        setter, getter = toolkit[1984], toolkit[1930]
        self.assertEqual(setter["identifier"], "is.workflow.actions.setters.reminders")
        parameter = setter["parameters"][4]
        self.assertEqual((parameter["key"], parameter["kind"], parameter["type"]["kind"]),
                         ("WFReminderContentItemPriority", "string", "enum"))
        self.assertEqual([case["id"] for case in parameter["type"]["cases"]], ["High", "Low", "Medium", "None"])
        self.assertEqual(getter["identifier"], "is.workflow.actions.properties.reminders")
        self.assertEqual(getter["parameters"][0]["type"]["cases"][16]["id"], "Priority")
        data = json.loads((NATIVE / "parameter-encodings.json").read_text())
        original = data["actionParameters"][gate.IDENTIFIER]
        params = {x["key"]: x for x in original}
        self.assertEqual(params[gate.PRIORITY_KEY]["class"], "WFEnumerationParameter")
        self.assertEqual(params[gate.PRIORITY_KEY]["singleStateClass"], "WFStringSubstitutableState")
        self.assertIsNone(params[gate.PRIORITY_KEY]["default"])
        self.assertEqual(params["Mode"]["default"], "Set")
        self.assertNotIn("ValueLabel", params)
        snapshot = json.loads((NATIVE / "apple-runtime-snapshot.json").read_text())["actions"]
        self.assertEqual(snapshot[gate.IDENTIFIER]["parameters"], original)
        states = json.loads((NATIVE / "encoding-table.json").read_text())["stateClasses"]
        self.assertEqual(states["WFStringSubstitutableState"]["value:string"], "hello")
        rounds = json.loads((NATIVE / "encoding-roundtrips.json").read_text())["results"]
        self.assertEqual(rounds["WFStringSubstitutableState"]["string"], "roundtrip")
        self.assertEqual(rounds["WFVariableParameterState"]["attachment(output)"], "roundtrip")

    def test_all_four_literals_repeated_calls_and_chained_inputs_preserve_identities(self):
        result = gate.verify(self.workflow)
        self.assertEqual((result["totalActionCount"], result["checkedSetterCount"], result["uniqueProducerUUIDs"]), (8, 6, 8))
        self.assertEqual(result["priorityValues"], ["None", "Low", "Medium", "High", "High", "Medium"])
        for key in ["nativeRuntimeCredit", "allFutureNativeEnumValuesVerified", "otherActionParametersVerified"]:
            self.assertFalse(result[key])
        params = [a["WFWorkflowActionParameters"] for a in self.workflow["WFWorkflowActions"]]
        self.assertNotEqual(params[5]["UUID"], params[6]["UUID"])
        self.assertEqual({k: v for k, v in params[5].items() if k not in {"UUID", "CustomOutputName"}},
                         {k: v for k, v in params[6].items() if k not in {"UUID", "CustomOutputName"}})
        self.assertEqual(params[7]["WFInput"]["Value"]["OutputUUID"], params[5]["UUID"])
        self.assertEqual(params[2][gate.PRIORITY_KEY], "None")
        self.assertEqual(params[2]["Mode"], "Set")

    def test_property_mode_missing_keys_and_extra_value_label_are_rejected(self):
        for change in [{"Mode": "Remove"}, {"WFContentItemPropertyName": "Title"},
                       {"WFReminderContentItemTitle": "synthetic"}, {"RemoveSpecifiedValue": "synthetic"},
                       {"ValueLabel": True}, {"Mode": True}]:
            with self.subTest(change=change):
                self.rejects(lambda a: a[2]["WFWorkflowActionParameters"].update(change))
        for missing in ["WFInput", gate.PRIORITY_KEY, "Mode", "WFContentItemPropertyName"]:
            with self.subTest(missing=missing):
                self.rejects(lambda a: a[2]["WFWorkflowActionParameters"].pop(missing), "E_SETTER_KEYS")

    def test_literal_values_are_exact_strings_without_case_space_or_numeric_coercion(self):
        for value in [None, True, False, 0, 1, 1.0, "", "high", "HIGH", " High", "High ", "Nоne", "Remove", [], {},
                      {"Value": "High", "WFSerializationType": "WFTextTokenString"}]:
            with self.subTest(value=value):
                self.rejects(lambda a: a[2]["WFWorkflowActionParameters"].update({gate.PRIORITY_KEY: value}), "E_PRIORITY_VALUE")
        native_output = deepcopy(self.workflow["WFWorkflowActions"][2]["WFWorkflowActionParameters"]["WFInput"])
        self.rejects(lambda a: a[2]["WFWorkflowActionParameters"].update({gate.PRIORITY_KEY: native_output}), "E_PRIORITY_VALUE")

    def test_duplicate_forward_and_invalid_uuid_references_are_rejected(self):
        self.rejects(lambda a: a[6]["WFWorkflowActionParameters"].update(UUID=a[5]["WFWorkflowActionParameters"]["UUID"].upper()), "E_DUPLICATE_UUID")
        self.rejects(lambda a: a[2]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(
            OutputUUID=a[6]["WFWorkflowActionParameters"]["UUID"], OutputName="priorityRepeated"), "E_REFERENCE_ORDER")
        self.rejects(lambda a: a[2]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(OutputUUID="not-a-uuid"), "E_UUID")

    def test_missing_or_fabricated_producer_names_and_ids_are_rejected(self):
        self.rejects(lambda a: a[0]["WFWorkflowActionParameters"].pop("CustomOutputName"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[2]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(OutputName="fabricated"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[0]["WFWorkflowActionParameters"].pop("UUID"), "E_REFERENCE_ORDER")
        self.rejects(lambda a: a[2]["WFWorkflowActionParameters"].pop("UUID"), "E_OUTPUT_NAME")
        for value in ["", True, 1, None]:
            with self.subTest(value=value):
                self.rejects(lambda a: a[2]["WFWorkflowActionParameters"].update(CustomOutputName=value), "E_OUTPUT_NAME")

    def test_global_mutable_aggrandized_and_extra_reference_fields_fail_closed(self):
        for value in [{"Type": "ExtensionInput", "VariableName": "ShortcutInput"},
                      {"Type": "Variable", "VariableName": "reminderA"},
                      {"Type": "ActionOutput", "OutputName": "reminderA", "OutputUUID": str(uuid.uuid4()), "Aggrandizements": []}]:
            with self.subTest(value=value):
                self.rejects(lambda a: a[2]["WFWorkflowActionParameters"]["WFInput"].update(Value=value), "E_REFERENCE")
        self.rejects(lambda a: a[2]["WFWorkflowActionParameters"]["WFInput"].update(unexpected=True), "E_INPUT_ATTACHMENT")
        for value in ["synthetic", 1, True, [], {}]:
            with self.subTest(input=value):
                self.rejects(lambda a: a[2]["WFWorkflowActionParameters"].update(WFInput=value), "E_INPUT_ATTACHMENT")

    def test_uuid_case_aliases_resolve_without_rewriting_input(self):
        workflow = deepcopy(self.workflow)
        for action in workflow["WFWorkflowActions"][2:]:
            ref = action["WFWorkflowActionParameters"]["WFInput"]["Value"]
            ref["OutputUUID"] = ref["OutputUUID"].swapcase()
        before = strict(workflow)
        self.assertEqual(gate.verify(workflow)["checkedSetterCount"], 6)
        self.assertEqual(strict(workflow), before)

    def test_malformed_workflows_actions_and_absent_profile_fail_closed(self):
        for workflow in [None, [], {}, {"WFWorkflowActions": {}}, {"WFWorkflowActions": [None]},
                         {"WFWorkflowActions": [{"WFWorkflowActionIdentifier": True, "WFWorkflowActionParameters": {}}]},
                         {"WFWorkflowActions": []}]:
            with self.subTest(workflow=workflow):
                with self.assertRaises(gate.WireError):
                    gate.verify(workflow)
        with self.assertRaisesRegex(gate.WireError, "E_PLIST"):
            gate.verify_bytes(b"synthetic invalid plist")

    def test_whole_graph_rejects_changed_types_values_links_header_and_missing_actions(self):
        header = {k: deepcopy(v) for k, v in self.workflow.items() if k != "WFWorkflowActions"}
        compare_whole_graph(self.workflow, header)
        def numeric(workflow):
            workflow["WFWorkflowActions"][2]["WFWorkflowActionParameters"]["WFReminderContentItemPriority"] = 1
        def floating(workflow):
            workflow["WFWorkflowActions"][2]["WFWorkflowActionParameters"]["WFReminderContentItemPriority"] = 1.0
        def boolean(workflow):
            workflow["WFWorkflowActions"][2]["WFWorkflowActionParameters"]["WFReminderContentItemPriority"] = True
        def different_valid_priority(workflow):
            workflow["WFWorkflowActions"][2]["WFWorkflowActionParameters"]["WFReminderContentItemPriority"] = "High"
        def different_valid_receiver(workflow):
            workflow["WFWorkflowActions"][2]["WFWorkflowActionParameters"]["WFInput"] = deepcopy(
                workflow["WFWorkflowActions"][4]["WFWorkflowActionParameters"]["WFInput"])
        def extra_parameter(workflow):
            workflow["WFWorkflowActions"][2]["WFWorkflowActionParameters"]["ValueLabel"] = True
        def unrelated_header(workflow):
            workflow["unobservedHeader"] = 1.0
        def drop(workflow):
            workflow["WFWorkflowActions"].pop(6)
        for mutate in [numeric, floating, boolean, different_valid_priority, different_valid_receiver,
                       extra_parameter, unrelated_header, drop]:
            with self.subTest(mutation=mutate.__name__):
                changed = deepcopy(self.workflow)
                mutate(changed)
                with self.assertRaises(AssertionError):
                    compare_whole_graph(changed, header)

    def test_cli_reads_exact_original_or_synthetic_bytes_without_modification(self):
        raw = self.original_bytes if self.original_bytes is not None else plistlib.dumps(self.workflow, sort_keys=False)
        with tempfile.TemporaryDirectory() as directory:
            path = self.original_path or Path(directory) / "synthetic.shortcut"
            if self.original_path is None:
                path.write_bytes(raw)
            result = subprocess.run([sys.executable, "-I", "-B", str(HERE / "verify_reminder_priority.py"), str(path)], capture_output=True, timeout=10)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(json.loads(result.stdout)["inputSHA256"], sha(raw))
            self.assertEqual(path.read_bytes(), raw)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--originals", type=Path)
    args = parser.parse_args()
    original = None
    if args.originals:
        ReminderPriorityWireTests.original_workflow, ReminderPriorityWireTests.original_bytes, original = verify_originals(args.originals)
        ReminderPriorityWireTests.original_path = args.originals / "fixtures/acceptance_unsigned.shortcut"
    suite = unittest.defaultTestLoader.loadTestsFromTestCase(ReminderPriorityWireTests)
    identities = [case.id() for case in suite]
    result = unittest.TextTestRunner(verbosity=2).run(suite)
    print(json.dumps({"status": "PASS" if result.wasSuccessful() else "FAIL", "tests": result.testsRun,
                      "testIDs": identities, "failures": len(result.failures), "errors": len(result.errors),
                      "skips": len(result.skipped), "inputMode": "ORIGINAL_PURE_ARTIFACT" if args.originals else "SYNTHETIC_COMPONENT_CONTROL",
                      "originalComparison": original, "nativeRuntimeCredit": False}, sort_keys=True))
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    raise SystemExit(main())
