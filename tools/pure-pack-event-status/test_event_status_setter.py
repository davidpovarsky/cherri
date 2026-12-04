"""Bounded variable-reference controls against one original-Pure six-case batch.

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
spec = importlib.util.spec_from_file_location("event_status_wire_gate", HERE / "verify_event_status_setter.py")
gate = importlib.util.module_from_spec(spec)
spec.loader.exec_module(gate)
NAMES = ["eventA", "eventB", "statusA", "statusB", "eventFirst", "eventRepeated", "eventOther", "eventChained"]
EXPECTED_CASES = {"acceptance":0, "original-event-status":0, "reject-literal-status":1,
                  "reject-structured-status":1, "shortcut-status":0, "nil-status":0}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def strict(value):
    return json.dumps(value, sort_keys=True, ensure_ascii=True, allow_nan=False)


def native_reference(name, identities, state="WFVariableParameterState"):
    states = json.loads((NATIVE / "encoding-table.json").read_text())["stateClasses"]
    value = deepcopy(states[state]["variable:ActionOutput"])
    value["Value"].update(OutputName=name, OutputUUID=identities[name])
    return value


def getter(name, event, identities):
    return {"WFWorkflowActionIdentifier":"is.workflow.actions.properties.calendarevents",
            "WFWorkflowActionParameters":{"UUID":identities[name], "CustomOutputName":name,
                "WFInput":native_reference(event, identities), "WFContentItemPropertyName":"My Status"}}


def expected_actions(identities):
    actions = []
    for name, text in [("eventA", "public synthetic calendar event A"),
                       ("eventB", "public synthetic calendar event B")]:
        actions.append({"WFWorkflowActionIdentifier":"is.workflow.actions.gettext",
                        "WFWorkflowActionParameters":{"UUID":identities[name], "CustomOutputName":name,
                                                       "WFTextActionText":text}})
    actions += [getter("statusA", "eventA", identities), getter("statusB", "eventB", identities)]
    for name, event, status in [("eventFirst", "eventA", "statusA"),
                               ("eventRepeated", "eventA", "statusA"),
                               ("eventOther", "eventB", "statusB"),
                               ("eventChained", "eventFirst", "statusB")]:
        actions.append({"WFWorkflowActionIdentifier":"is.workflow.actions.setters.calendarevents",
                        "WFWorkflowActionParameters":{"UUID":identities[name], "CustomOutputName":name,
                            "WFInput":native_reference(event, identities),
                            "WFCalendarEventContentItemMyStatus":native_reference(status, identities, "WFStringSubstitutableState"),
                            "WFContentItemPropertyName":"My Status", "Mode":"Set", "ValueLabel":True}})
    return actions


def compare_whole_graph(actual, original_header):
    actions = actual["WFWorkflowActions"]
    assert [a["WFWorkflowActionParameters"].get("CustomOutputName") for a in actions] == NAMES
    identities = {name:actions[index]["WFWorkflowActionParameters"]["UUID"] for index,name in enumerate(NAMES)}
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
    assert receipt["schema"] == "pure-calendar-event-status-original-compile/1"
    assert receipt["status"] == "EXECUTED_ORIGINAL_SOURCE_AMD64_SIX_CASES"
    assert receipt["selectedCases"] == list(EXPECTED_CASES) and receipt["expectedExitCodes"] == EXPECTED_CASES
    assert receipt["fixtureCalls"] == 6 and receipt["compilerBuilds"] == receipt["signingCalls"] == receipt["nativeExecutions"] == 0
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
        assert {"bytes":len(data), "sha256":sha(data)} == expected
    expected_copies = {"event_status_setter.cherri", *[f"fixtures/{name}.cherri" for name in EXPECTED_CASES]}
    assert set(receipt["copiedInputs"]) == expected_copies
    for name, expected in receipt["copiedInputs"].items():
        data = (directory / name).read_bytes()
        assert data == (HERE / name).read_bytes()
        assert {"bytes":len(data), "sha256":sha(data)} == expected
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
            assert {"bytes":len(data), "sha256":sha(data)} == row[stream]
        artifact = directory / "fixtures" / f"{name}_unsigned.shortcut"
        assert artifact.exists() is (EXPECTED_CASES[name] == 0)
        if artifact.exists():
            data = artifact.read_bytes()
            assert {"bytes":len(data), "sha256":sha(data)} == row["unsignedArtifact"]
        else:
            assert "unsignedArtifact" not in row
    for name in ["reject-literal-status", "reject-structured-status"]:
        assert "Invalid value" in (directory / name / "stdout.original.bin").read_text()
    raw = (directory / "fixtures/acceptance_unsigned.shortcut").read_bytes()
    actual = plistlib.loads(raw)
    baseline = plistlib.loads((directory / "fixtures/original-event-status_unsigned.shortcut").read_bytes())
    header = {key: deepcopy(value) for key, value in baseline.items() if key != "WFWorkflowActions"}
    compare_whole_graph(actual, header)
    baseline_actions = baseline["WFWorkflowActions"]
    assert [a["WFWorkflowActionParameters"]["CustomOutputName"] for a in baseline_actions] == ["event", "status", "result"]
    ids = {a["WFWorkflowActionParameters"]["CustomOutputName"]:a["WFWorkflowActionParameters"]["UUID"] for a in baseline_actions}
    wrong_token = deepcopy(json.loads((NATIVE / "encoding-table.json").read_text())["stateClasses"]
                           ["WFVariableStringParameterState"]["variable:ActionOutput"])
    wrong_token["Value"]["attachmentsByRange"]["{0, 1}"].update(OutputName="status", OutputUUID=ids["status"])
    expected_baseline = [{"WFWorkflowActionIdentifier":"is.workflow.actions.gettext",
                          "WFWorkflowActionParameters":{"UUID":ids["event"], "CustomOutputName":"event",
                                                         "WFTextActionText":"public synthetic calendar event"}},
                         getter("status", "event", ids),
                         {"WFWorkflowActionIdentifier":"is.workflow.actions.setters.calendarevents",
                          "WFWorkflowActionParameters":{"UUID":ids["result"], "CustomOutputName":"result",
                              "WFInput":native_reference("event", ids), "WFContentItemPropertyName":"My Status",
                              "WFCalendarEventContentItemStartDate":wrong_token}}]
    assert strict(baseline_actions) == strict(expected_baseline), "Original wrong StartDate baseline changed"
    shortcut_input = plistlib.loads((directory / "fixtures/shortcut-status_unsigned.shortcut").read_bytes())
    nil_input = plistlib.loads((directory / "fixtures/nil-status_unsigned.shortcut").read_bytes())
    global_value = shortcut_input["WFWorkflowActions"][1]["WFWorkflowActionParameters"][gate.STATUS_KEY]
    assert global_value == {"WFSerializationType": "WFTextTokenAttachment",
                            "Value": {"Type": "ExtensionInput", "VariableName": "ShortcutInput"}}
    nil_params = nil_input["WFWorkflowActions"][1]["WFWorkflowActionParameters"]
    assert gate.STATUS_KEY not in nil_params and nil_params["Mode"] == "Set"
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
    assert result["totalActionCount"] == 8 and result["checkedSetterCount"] == 4
    return actual, raw, {"status": "PASS_ORIGINAL_PURE_GRAPH_AND_BOUNDARIES",
                         "compileReceiptSHA256": sha(raw_receipt), "compilerInvocations": 6,
                         "qualifiedFixtureExits": EXPECTED_CASES, "totalActions": 8, "eventStatusSetters": 4, "statusGetters": 2,
                         "allParametersAndTypesCompared": True, "baselineHeaderCompared": True,
                         "unsignedSHA256": sha(raw), "unsupportedWireErrors": errors,
                         "nativeRuntimeCredit": False, "physicalIPadOSCredit": False}


class EventStatusWireTests(unittest.TestCase):
    original_workflow = None
    original_bytes = None
    original_path = None

    @classmethod
    def setUpClass(cls):
        identities = {name:str(uuid.uuid5(uuid.NAMESPACE_URL, "synthetic-event-status-control:" + name)) for name in NAMES}
        cls.workflow = cls.original_workflow if cls.original_workflow is not None else {"WFWorkflowActions":expected_actions(identities)}
        cls.manifest = json.loads((HERE / "manifest.json").read_text())

    def rejects(self, mutate, code="E_"):
        workflow = deepcopy(self.workflow)
        mutate(workflow["WFWorkflowActions"])
        with self.assertRaisesRegex(gate.WireError, code):
            gate.verify(workflow)

    def test_native_sources_module_and_frozen_reference_guard_have_exact_hashes(self):
        for source in self.manifest["nativeEvidence"]["sources"]:
            self.assertEqual(sha((ROOT / source["path"]).read_bytes()), source["sha256"])
        self.assertEqual(sha((HERE / "event_status_setter.cherri").read_bytes()), self.manifest["module"]["sha256"])
        self.assertEqual(sha(gate.SHARED_PATH.read_bytes()), self.manifest["sharedVerifier"]["sha256"])

    def test_native_enumeration_getter_state_and_fixed_defaults_are_observed(self):
        data = json.loads((NATIVE / "parameter-encodings.json").read_text())
        params = {x["key"]:x for x in data["actionParameters"][gate.IDENTIFIER]}
        self.assertEqual(params[gate.STATUS_KEY]["class"], "WFEnumerationParameter")
        self.assertEqual(params[gate.STATUS_KEY]["singleStateClass"], "WFStringSubstitutableState")
        self.assertIsNone(params[gate.STATUS_KEY]["default"])
        self.assertIn("ActionOutput", params[gate.STATUS_KEY]["variableTypes"])
        self.assertEqual(params["WFInput"]["singleStateClass"], "WFVariableParameterState")
        self.assertEqual(params["Mode"]["default"], "Set")
        self.assertIs(params["ValueLabel"]["default"], True)
        native_getter = data["actionParameters"][gate.GETTER_IDENTIFIER]
        self.assertEqual([x["key"] for x in native_getter], ["WFContentItemPropertyName", "WFInput"])
        self.assertEqual([x["singleStateClass"] for x in native_getter],
                         ["WFStringSubstitutableState", "WFVariableParameterState"])
        snapshot = json.loads((NATIVE / "apple-runtime-snapshot.json").read_text())["actions"]
        for action in [gate.IDENTIFIER, gate.GETTER_IDENTIFIER]:
            self.assertEqual(snapshot[action]["parameters"], data["actionParameters"][action])
        rounds = json.loads((NATIVE / "encoding-roundtrips.json").read_text())["results"]
        for state in ["WFVariableParameterState", "WFStringSubstitutableState"]:
            self.assertEqual(rounds[state]["attachment(output)"], "roundtrip")
        self.assertEqual(rounds["WFStringSubstitutableState"]["string"], "roundtrip")
        self.assertFalse(self.manifest["authoringContract"]["literalEnumUniverseVerified"])

    def test_repeated_status_outputs_and_chained_events_preserve_identities(self):
        result = gate.verify(self.workflow)
        self.assertEqual((result["totalActionCount"], result["checkedSetterCount"], result["uniqueProducerUUIDs"]), (8, 4, 8))
        self.assertEqual(result["checkedStatusGetterIndices"], [2, 3])
        for key in ["nativeRuntimeCredit", "literalEnumUniverseVerified", "otherActionParametersVerified"]:
            self.assertFalse(result[key])
        params = [a["WFWorkflowActionParameters"] for a in self.workflow["WFWorkflowActions"]]
        self.assertNotEqual(params[4]["UUID"], params[5]["UUID"])
        self.assertEqual({k:v for k,v in params[4].items() if k not in {"UUID", "CustomOutputName"}},
                         {k:v for k,v in params[5].items() if k not in {"UUID", "CustomOutputName"}})
        self.assertEqual(params[7]["WFInput"]["Value"]["OutputUUID"], params[4]["UUID"])
        self.assertEqual(params[7][gate.STATUS_KEY]["Value"]["OutputUUID"], params[3]["UUID"])

    def test_property_mode_wrong_key_and_boolean_value_label_are_strict(self):
        for change in [{"Mode":"Remove"}, {"WFContentItemPropertyName":"Start Date"},
                       {"WFCalendarEventContentItemStartDate":"synthetic"}, {"RemoveSpecifiedValue":"synthetic"},
                       {"ValueLabel":1}, {"ValueLabel":1.0}, {"ValueLabel":"true"}]:
            with self.subTest(change=change):
                self.rejects(lambda a:a[4]["WFWorkflowActionParameters"].update(change))
        for missing in ["WFInput", gate.STATUS_KEY, "Mode", "WFContentItemPropertyName"]:
            with self.subTest(missing=missing):
                self.rejects(lambda a:a[4]["WFWorkflowActionParameters"].pop(missing), "E_SETTER_KEYS")

    def test_literal_and_unproven_native_shapes_fail_closed_without_inventing_enum_values(self):
        rounds = json.loads((NATIVE / "encoding-roundtrips.json").read_text())["results"]["WFStringSubstitutableState"]
        for form in ["bool", "number", "tokenString", "wrappedSubject"]:
            self.assertEqual(rounds[form], "rejected")
        # Native state accepts strings, but its complete enum domain is not
        # proven. Reject all literal strings under this dynamic-only contract.
        self.assertEqual(rounds["string"], "roundtrip")
        token = deepcopy(json.loads((NATIVE / "encoding-table.json").read_text())["stateClasses"]
                         ["WFVariableStringParameterState"]["variable:ActionOutput"])
        for value in [None, True, 0, 0.0, "", "Remove", "public synthetic unverified status", [], {}, token,
                      {"Value":{}, "WFSerializationType":"unobserved.synthetic.attachment"}]:
            for key in ["WFInput", gate.STATUS_KEY]:
                with self.subTest(value=value, key=key):
                    self.rejects(lambda a:a[4]["WFWorkflowActionParameters"].update({key:value}), "E_INPUT_ATTACHMENT")

    def test_duplicate_forward_and_invalid_uuid_references_are_rejected(self):
        self.rejects(lambda a:a[5]["WFWorkflowActionParameters"].update(UUID=a[4]["WFWorkflowActionParameters"]["UUID"].upper()), "E_DUPLICATE_UUID")
        for action, key in [(4, "WFInput"), (4, gate.STATUS_KEY), (2, "WFInput")]:
            with self.subTest(action=action, key=key):
                self.rejects(lambda a:a[action]["WFWorkflowActionParameters"][key]["Value"].update(
                    OutputUUID=a[5]["WFWorkflowActionParameters"]["UUID"], OutputName="eventRepeated"), "E_REFERENCE_ORDER")
                self.rejects(lambda a:a[action]["WFWorkflowActionParameters"][key]["Value"].update(OutputUUID="not-a-uuid"), "E_UUID")

    def test_missing_or_fabricated_producer_names_and_ids_are_rejected(self):
        for action, key, producer in [(4, "WFInput", 0), (4, gate.STATUS_KEY, 2), (2, "WFInput", 0)]:
            with self.subTest(action=action, key=key):
                self.rejects(lambda a:a[producer]["WFWorkflowActionParameters"].pop("CustomOutputName"), "E_REFERENCE_NAME")
                self.rejects(lambda a:a[action]["WFWorkflowActionParameters"][key]["Value"].update(OutputName="fabricated"), "E_REFERENCE_NAME")
                self.rejects(lambda a:a[producer]["WFWorkflowActionParameters"].pop("UUID"), "E_REFERENCE_ORDER")
        self.rejects(lambda a:a[4]["WFWorkflowActionParameters"].pop("UUID"), "E_OUTPUT_NAME")

    def test_global_mutable_aggrandized_and_extra_envelope_fields_fail_closed(self):
        for action, key in [(4, "WFInput"), (4, gate.STATUS_KEY), (2, "WFInput")]:
            for value in [{"Type":"ExtensionInput", "VariableName":"ShortcutInput"},
                          {"Type":"Variable", "VariableName":"statusA"},
                          {"Type":"ActionOutput", "OutputName":"statusA", "OutputUUID":str(uuid.uuid4()), "Aggrandizements":[]}]:
                with self.subTest(action=action, key=key, value=value):
                    self.rejects(lambda a:a[action]["WFWorkflowActionParameters"][key].update(Value=value), "E_REFERENCE")
            with self.subTest(action=action, key=key, field="unexpected"):
                self.rejects(lambda a:a[action]["WFWorkflowActionParameters"][key].update(unexpected=True), "E_INPUT_ATTACHMENT")

    def test_status_getter_identifier_property_keys_and_receiver_are_proven(self):
        self.rejects(lambda a:a[2].update(WFWorkflowActionIdentifier="is.workflow.actions.gettext"), "E_STATUS_PRODUCER")
        for value in ["Title", "My status", "", True]:
            with self.subTest(property=value):
                self.rejects(lambda a:a[2]["WFWorkflowActionParameters"].update(WFContentItemPropertyName=value), "E_STATUS_PROPERTY")
        self.rejects(lambda a:a[2]["WFWorkflowActionParameters"].update(Mode="Set"), "E_STATUS_PRODUCER_KEYS")
        self.rejects(lambda a:a[2]["WFWorkflowActionParameters"].pop("WFInput"), "E_STATUS_PRODUCER_KEYS")
        self.rejects(lambda a:a[2]["WFWorkflowActionParameters"].update(WFInput="synthetic receiver"), "E_INPUT_ATTACHMENT")
        # A well-formed reference to an arbitrary text producer is still outside
        # this profile, even when its UUID and output name match perfectly.
        self.rejects(lambda a:a[4]["WFWorkflowActionParameters"].update({gate.STATUS_KEY:deepcopy(a[4]["WFWorkflowActionParameters"]["WFInput"])}), "E_STATUS_PRODUCER")

    def test_whole_graph_rejects_changed_types_parameters_links_and_header(self):
        header = {k:deepcopy(v) for k,v in self.workflow.items() if k != "WFWorkflowActions"}
        compare_whole_graph(self.workflow, header)
        def integer(workflow):
            workflow["WFWorkflowActions"][4]["WFWorkflowActionParameters"]["ValueLabel"] = 1
        def floating(workflow):
            workflow["WFWorkflowActions"][4]["WFWorkflowActionParameters"]["ValueLabel"] = 1.0
        def unrelated_parameter(workflow):
            workflow["WFWorkflowActions"][2]["WFWorkflowActionParameters"]["Mode"] = "Set"
        def different_valid_status(workflow):
            workflow["WFWorkflowActions"][4]["WFWorkflowActionParameters"][gate.STATUS_KEY] = deepcopy(
                workflow["WFWorkflowActions"][6]["WFWorkflowActionParameters"][gate.STATUS_KEY])
        def different_valid_getter_receiver(workflow):
            workflow["WFWorkflowActions"][2]["WFWorkflowActionParameters"]["WFInput"] = deepcopy(
                workflow["WFWorkflowActions"][3]["WFWorkflowActionParameters"]["WFInput"])
        def unrelated_header(workflow):
            workflow["unobservedHeader"] = 1.0
        def drop(workflow):
            workflow["WFWorkflowActions"].pop(5)
        for mutate in [integer, floating, unrelated_parameter, different_valid_status,
                       different_valid_getter_receiver, unrelated_header, drop]:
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
            result = subprocess.run([sys.executable, "-I", "-B", str(HERE / "verify_event_status_setter.py"), str(path)], capture_output=True, timeout=10)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(json.loads(result.stdout)["inputSHA256"], sha(raw))
            self.assertEqual(path.read_bytes(), raw)

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--originals", type=Path)
    args = parser.parse_args()
    original = None
    if args.originals:
        EventStatusWireTests.original_workflow, EventStatusWireTests.original_bytes, original = verify_originals(args.originals)
        EventStatusWireTests.original_path = args.originals / "fixtures/acceptance_unsigned.shortcut"
    suite = unittest.defaultTestLoader.loadTestsFromTestCase(EventStatusWireTests)
    identities = [case.id() for case in suite]
    result = unittest.TextTestRunner(verbosity=2).run(suite)
    print(json.dumps({"status":"PASS" if result.wasSuccessful() else "FAIL", "tests":result.testsRun,
                      "testIDs":identities, "failures":len(result.failures), "errors":len(result.errors),
                      "skips":len(result.skipped), "inputMode":"ORIGINAL_PURE_ARTIFACT" if args.originals else "SYNTHETIC_COMPONENT_CONTROL",
                      "originalComparison":original, "nativeRuntimeCredit":False}, sort_keys=True))
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    raise SystemExit(main())
