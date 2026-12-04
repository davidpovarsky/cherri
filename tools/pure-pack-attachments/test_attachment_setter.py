"""Bounded variable-reference controls against one original-Pure seven-case batch.

The full graph oracle is independent of the module and gate: native state
probes supply reference envelopes, and the authored fixture supplies values.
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
spec = importlib.util.spec_from_file_location("attachment_wire_gate", HERE / "verify_attachment_setter.py")
gate = importlib.util.module_from_spec(spec)
spec.loader.exec_module(gate)
NAMES = ["event", "fileOne", "fileMany", "eventSingle", "eventRepeated", "eventMultiple", "eventChained"]
EXPECTED_CASES = {"acceptance": 0, "original-event-attachments": 0, "reject-extra-mode": 1,
                  "reject-literal-attachments": 1, "reject-structured-attachments": 1,
                  "shortcut-input": 0, "nil-attachments": 0}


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
    actions = [{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                "WFWorkflowActionParameters": {"UUID": identities["event"], "CustomOutputName": "event",
                                               "WFTextActionText": "public synthetic event placeholder"}}]
    for name, multiple in [("fileOne", False), ("fileMany", True)]:
        actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.file.select",
                        "WFWorkflowActionParameters": {"UUID": identities[name], "CustomOutputName": name,
                                                       "SelectMultiple": multiple}})
    for name, event, files in [("eventSingle", "event", "fileOne"),
                               ("eventRepeated", "event", "fileOne"),
                               ("eventMultiple", "event", "fileMany"),
                               ("eventChained", "eventSingle", "fileMany")]:
        actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.setters.calendarevents",
                        "WFWorkflowActionParameters": {"UUID": identities[name], "CustomOutputName": name,
                            "WFInput": native_reference(event, identities),
                            "WFCalendarEventContentItemAttachments": native_reference(files, identities),
                            "WFContentItemPropertyName": "Attachments", "Mode": "Set", "ValueLabel": True}})
    return actions


def compare_whole_graph(actual, original_header):
    actions = actual["WFWorkflowActions"]
    assert [a["WFWorkflowActionParameters"].get("CustomOutputName") for a in actions] == NAMES
    identities = {name: actions[index]["WFWorkflowActionParameters"]["UUID"] for index, name in enumerate(NAMES)}
    assert len({str(uuid.UUID(value)) for value in identities.values()}) == 7
    expected = deepcopy(original_header)
    assert "WFWorkflowActions" not in expected
    expected["WFWorkflowActions"] = expected_actions(identities)
    assert strict(actual) == strict(expected), "Complete graph/header/parameter/type comparison failed"
    return identities


def verify_originals(directory):
    manifest = json.loads((HERE / "manifest.json").read_text())
    raw_receipt = (directory / "compile.original.json").read_bytes()
    receipt = json.loads(raw_receipt)
    assert receipt["schema"] == "pure-calendar-attachments-original-compile/1"
    assert receipt["status"] == "EXECUTED_ORIGINAL_SOURCE_AMD64_SEVEN_CASES"
    assert receipt["selectedCases"] == list(EXPECTED_CASES) and receipt["expectedExitCodes"] == EXPECTED_CASES
    assert receipt["fixtureCalls"] == 7 and receipt["compilerBuilds"] == receipt["signingCalls"] == receipt["nativeExecutions"] == 0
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
    expected_copies = {"attachment_setter.cherri", *[f"fixtures/{name}.cherri" for name in EXPECTED_CASES]}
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
    for name, text in [("reject-extra-mode", "Too many arguments"),
                       ("reject-literal-attachments", "Invalid value"),
                       ("reject-structured-attachments", "Invalid value")]:
        assert text in (directory / name / "stdout.original.bin").read_text()
    raw = (directory / "fixtures/acceptance_unsigned.shortcut").read_bytes()
    actual = plistlib.loads(raw)
    baseline = plistlib.loads((directory / "fixtures/original-event-attachments_unsigned.shortcut").read_bytes())
    header = {key: deepcopy(value) for key, value in baseline.items() if key != "WFWorkflowActions"}
    compare_whole_graph(actual, header)
    wrong = baseline["WFWorkflowActions"][1]["WFWorkflowActionParameters"]
    assert wrong["WFContentItemPropertyName"] == "Attachments"
    assert wrong["WFCalendarEventContentItemStartDate"] == "public synthetic attachment placeholder"
    assert "WFCalendarEventContentItemAttachments" not in wrong
    shortcut_input = plistlib.loads((directory / "fixtures/shortcut-input_unsigned.shortcut").read_bytes())
    nil_input = plistlib.loads((directory / "fixtures/nil-attachments_unsigned.shortcut").read_bytes())
    global_value = shortcut_input["WFWorkflowActions"][1]["WFWorkflowActionParameters"][gate.ATTACHMENTS_KEY]
    assert global_value == {"WFSerializationType": "WFTextTokenAttachment",
                            "Value": {"Type": "ExtensionInput", "VariableName": "ShortcutInput"}}
    nil_params = nil_input["WFWorkflowActions"][1]["WFWorkflowActionParameters"]
    assert gate.ATTACHMENTS_KEY not in nil_params and nil_params["Mode"] == "Set"
    errors = []
    for workflow, code in [(baseline, "E_VALUE_LABEL"), (shortcut_input, "E_REFERENCE"),
                           (nil_input, "E_SETTER_KEYS")]:
        try:
            gate.verify(workflow)
        except gate.WireError as error:
            assert str(error).startswith(code)
            errors.append(str(error))
        else:
            raise AssertionError("Unsupported original wire must fail closed")
    result = gate.verify_bytes(raw)
    assert result["totalActionCount"] == 7 and result["checkedSetterCount"] == 4
    return actual, raw, {"status": "PASS_ORIGINAL_PURE_GRAPH_AND_BOUNDARIES",
                         "compileReceiptSHA256": sha(raw_receipt), "compilerInvocations": 7,
                         "qualifiedFixtureExits": EXPECTED_CASES, "totalActions": 7, "attachmentSetters": 4,
                         "allParametersAndTypesCompared": True, "baselineHeaderCompared": True,
                         "unsignedSHA256": sha(raw), "unsupportedWireErrors": errors,
                         "nativeRuntimeCredit": False, "physicalIPadOSCredit": False}


class AttachmentWireTests(unittest.TestCase):
    original_workflow = None
    original_bytes = None
    original_path = None

    @classmethod
    def setUpClass(cls):
        identities = {name: str(uuid.uuid5(uuid.NAMESPACE_URL, "synthetic-attachment-control:" + name)) for name in NAMES}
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
        self.assertEqual(sha((HERE / "attachment_setter.cherri").read_bytes()), self.manifest["module"]["sha256"])
        self.assertEqual(sha(gate.SHARED_PATH.read_bytes()), self.manifest["sharedVerifier"]["sha256"])

    def test_native_variable_state_and_file_picker_boolean_contracts(self):
        data = json.loads((NATIVE / "parameter-encodings.json").read_text())
        params = {x["key"]: x for x in data["actionParameters"][gate.IDENTIFIER]}
        for key in ["WFInput", gate.ATTACHMENTS_KEY]:
            self.assertEqual(params[key]["class"], "WFVariablePickerParameter")
            self.assertEqual(params[key]["singleStateClass"], "WFVariableParameterState")
            self.assertIsNone(params[key]["default"])
        self.assertEqual(params["Mode"]["default"], "Set")
        self.assertIs(params["ValueLabel"]["default"], True)
        snapshot = json.loads((NATIVE / "apple-runtime-snapshot.json").read_text())["actions"]
        self.assertEqual(snapshot[gate.IDENTIFIER]["parameters"], data["actionParameters"][gate.IDENTIFIER])
        picker = {x["key"]: x for x in snapshot["is.workflow.actions.file.select"]["parameters"]}
        self.assertEqual(picker["SelectMultiple"]["class"], "WFSwitchParameter")
        self.assertIs(picker["SelectMultiple"]["default"], False)
        rounds = json.loads((NATIVE / "encoding-roundtrips.json").read_text())["results"]
        for state, form in [("WFVariableParameterState", "attachment(output)"),
                            ("WFBooleanSubstitutableState", "bool"), ("WFStringSubstitutableState", "string")]:
            self.assertEqual(rounds[state][form], "roundtrip")

    def test_repeated_file_outputs_and_chained_events_preserve_identities(self):
        result = gate.verify(self.workflow)
        self.assertEqual((result["totalActionCount"], result["checkedSetterCount"], result["uniqueProducerUUIDs"]), (7, 4, 7))
        self.assertFalse(result["nativeRuntimeCredit"])
        self.assertFalse(result["otherActionParametersVerified"])
        params = [a["WFWorkflowActionParameters"] for a in self.workflow["WFWorkflowActions"]]
        self.assertIs(params[1]["SelectMultiple"], False)
        self.assertIs(params[2]["SelectMultiple"], True)
        self.assertNotEqual(params[3]["UUID"], params[4]["UUID"])
        self.assertEqual({k:v for k,v in params[3].items() if k not in {"UUID", "CustomOutputName"}},
                         {k:v for k,v in params[4].items() if k not in {"UUID", "CustomOutputName"}})
        self.assertEqual(params[6]["WFInput"]["Value"]["OutputUUID"], params[3]["UUID"])
        self.assertEqual(params[6][gate.ATTACHMENTS_KEY]["Value"]["OutputUUID"], params[2]["UUID"])

    def test_property_mode_wrong_key_and_boolean_value_label_are_strict(self):
        for change in [{"Mode":"Remove"}, {"WFContentItemPropertyName":"Start Date"},
                       {"WFCalendarEventContentItemStartDate":"synthetic"}, {"RemoveSpecifiedValue":"synthetic"},
                       {"ValueLabel":1}, {"ValueLabel":1.0}, {"ValueLabel":"true"}]:
            with self.subTest(change=change):
                self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].update(change))
        for missing in ["WFInput", gate.ATTACHMENTS_KEY, "Mode", "WFContentItemPropertyName"]:
            with self.subTest(missing=missing):
                self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].pop(missing), "E_SETTER_KEYS")

    def test_native_rejected_scalar_structured_and_token_string_shapes_fail_closed(self):
        rounds = json.loads((NATIVE / "encoding-roundtrips.json").read_text())["results"]["WFVariableParameterState"]
        for form in ["bool", "number", "string", "tokenString", "wrappedSubject"]:
            self.assertEqual(rounds[form], "rejected")
        token = deepcopy(json.loads((NATIVE / "encoding-table.json").read_text())["stateClasses"]
                         ["WFVariableStringParameterState"]["variable:ActionOutput"])
        for value in [None, True, 0, 0.0, "", "Remove", [], {}, {"synthetic":True}, token,
                      {"Value":{}, "WFSerializationType":"unobserved.synthetic.attachment"}]:
            for key in ["WFInput", gate.ATTACHMENTS_KEY]:
                with self.subTest(value=value, key=key):
                    self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].update({key:value}), "E_INPUT_ATTACHMENT")

    def test_duplicate_forward_and_invalid_uuid_references_are_rejected(self):
        self.rejects(lambda a: a[4]["WFWorkflowActionParameters"].update(UUID=a[3]["WFWorkflowActionParameters"]["UUID"].upper()), "E_DUPLICATE_UUID")
        for key in ["WFInput", gate.ATTACHMENTS_KEY]:
            with self.subTest(key=key):
                self.rejects(lambda a: a[3]["WFWorkflowActionParameters"][key]["Value"].update(
                    OutputUUID=a[4]["WFWorkflowActionParameters"]["UUID"], OutputName="eventRepeated"), "E_REFERENCE_ORDER")
                self.rejects(lambda a: a[3]["WFWorkflowActionParameters"][key]["Value"].update(OutputUUID="not-a-uuid"), "E_UUID")

    def test_missing_or_fabricated_producer_names_and_ids_are_rejected(self):
        for key, producer in [("WFInput", 0), (gate.ATTACHMENTS_KEY, 1)]:
            with self.subTest(key=key):
                self.rejects(lambda a: a[producer]["WFWorkflowActionParameters"].pop("CustomOutputName"), "E_REFERENCE_NAME")
                self.rejects(lambda a: a[3]["WFWorkflowActionParameters"][key]["Value"].update(OutputName="fabricated"), "E_REFERENCE_NAME")
                self.rejects(lambda a: a[producer]["WFWorkflowActionParameters"].pop("UUID"), "E_REFERENCE_ORDER")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].pop("UUID"), "E_OUTPUT_NAME")

    def test_global_mutable_aggrandized_and_extra_envelope_fields_fail_closed(self):
        for key in ["WFInput", gate.ATTACHMENTS_KEY]:
            for value in [{"Type":"ExtensionInput", "VariableName":"ShortcutInput"},
                          {"Type":"Variable", "VariableName":"fileOne"},
                          {"Type":"ActionOutput", "OutputName":"fileOne", "OutputUUID":str(uuid.uuid4()), "Aggrandizements":[]}]:
                with self.subTest(key=key, value=value):
                    self.rejects(lambda a: a[3]["WFWorkflowActionParameters"][key].update(Value=value), "E_REFERENCE")
            with self.subTest(key=key, field="unexpected"):
                self.rejects(lambda a: a[3]["WFWorkflowActionParameters"][key].update(unexpected=True), "E_INPUT_ATTACHMENT")

    def test_whole_graph_rejects_changed_boolean_types_parameters_links_and_header(self):
        header = {k:deepcopy(v) for k,v in self.workflow.items() if k != "WFWorkflowActions"}
        compare_whole_graph(self.workflow, header)
        def integer(workflow):
            workflow["WFWorkflowActions"][1]["WFWorkflowActionParameters"]["SelectMultiple"] = 0
        def floating(workflow):
            workflow["WFWorkflowActions"][2]["WFWorkflowActionParameters"]["SelectMultiple"] = 1.0
        def unrelated_parameter(workflow):
            workflow["WFWorkflowActions"][1]["WFWorkflowActionParameters"]["WFPickingMode"] = "Files"
        def different_valid_reference(workflow):
            workflow["WFWorkflowActions"][3]["WFWorkflowActionParameters"][gate.ATTACHMENTS_KEY] = deepcopy(
                workflow["WFWorkflowActions"][5]["WFWorkflowActionParameters"][gate.ATTACHMENTS_KEY])
        def unrelated_header(workflow):
            workflow["unobservedHeader"] = 1.0
        def drop(workflow):
            workflow["WFWorkflowActions"].pop(4)
        for mutate in [integer, floating, unrelated_parameter, different_valid_reference, unrelated_header, drop]:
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
            result = subprocess.run([sys.executable, "-I", "-B", str(HERE / "verify_attachment_setter.py"), str(path)], capture_output=True, timeout=10)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(json.loads(result.stdout)["inputSHA256"], sha(raw))
            self.assertEqual(path.read_bytes(), raw)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--originals", type=Path)
    args = parser.parse_args()
    original = None
    if args.originals:
        AttachmentWireTests.original_workflow, AttachmentWireTests.original_bytes, original = verify_originals(args.originals)
        AttachmentWireTests.original_path = args.originals / "fixtures/acceptance_unsigned.shortcut"
    suite = unittest.defaultTestLoader.loadTestsFromTestCase(AttachmentWireTests)
    identities = [case.id() for case in suite]
    result = unittest.TextTestRunner(verbosity=2).run(suite)
    print(json.dumps({"status":"PASS" if result.wasSuccessful() else "FAIL", "tests":result.testsRun,
                      "testIDs":identities, "failures":len(result.failures), "errors":len(result.errors),
                      "skips":len(result.skipped), "inputMode":"ORIGINAL_PURE_ARTIFACT" if args.originals else "SYNTHETIC_COMPONENT_CONTROL",
                      "originalComparison":original, "nativeRuntimeCredit":False}, sort_keys=True))
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    raise SystemExit(main())
