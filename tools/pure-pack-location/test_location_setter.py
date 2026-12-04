"""Bounded wire controls, optionally bound to one original-Pure five-case batch.

The full graph oracle is authored independently of the module and wire gate.
Native probes supply envelopes; fixture literals supply the expected values.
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
import unicodedata
import unittest
import uuid

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
NATIVE = ROOT / "docs/apple-runtime/macos-27"
spec = importlib.util.spec_from_file_location("location_wire_gate", HERE / "verify_location_setter.py")
gate = importlib.util.module_from_spec(spec)
spec.loader.exec_module(gate)
LITERAL_LOCATION = "רחוב הדוגמה 5, ירושלים 🌸 e\u0301"
DYNAMIC_LOCATION = "Building B — East entrance"
NAMES = ["event", "locationText", "eventLiteral", "eventDuplicate", "eventEmpty",
         "eventRemove", "eventDynamic", "eventInterpolated", "eventChained"]
EXPECTED_CASES = {"acceptance": 0, "original-event-location": 0,
                  "reject-extra-mode": 1, "reject-structured-location": 1, "shortcut-input": 0}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def strict(value):
    # JSON spelling distinguishes bool/int/float; NaN is never accepted.
    return json.dumps(value, sort_keys=True, ensure_ascii=True, allow_nan=False)


def native_reference(name, identities, text=False):
    table = json.loads((NATIVE / "encoding-table.json").read_text())["stateClasses"]
    state = "WFVariableStringParameterState" if text else "WFVariableParameterState"
    result = deepcopy(table[state]["variable:ActionOutput"])
    value = result["Value"]["attachmentsByRange"]["{0, 1}"] if text else result["Value"]
    value.update(OutputName=name, OutputUUID=identities[name])
    return result


def expected_actions(identities):
    actions = []
    for name, value in [("event", "public synthetic event placeholder"), ("locationText", DYNAMIC_LOCATION)]:
        actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                        "WFWorkflowActionParameters": {"UUID": identities[name], "CustomOutputName": name,
                                                       "WFTextActionText": value}})
    dynamic = native_reference("locationText", identities, text=True)
    attachment = dynamic["Value"]["attachmentsByRange"]["{0, 1}"]
    prefix, between = "🌸 מקום: ", " | שוב: "
    first = len(prefix.encode("utf-16-le")) // 2
    second = first + 1 + len(between.encode("utf-16-le")) // 2
    assert (first, second) == (9, 18)
    interpolated = {"WFSerializationType": "WFTextTokenString", "Value": {
        "string": prefix + "\ufffc" + between + "\ufffc",
        "attachmentsByRange": {"{9, 1}": deepcopy(attachment), "{18, 1}": deepcopy(attachment)}}}
    variants = [("Literal", LITERAL_LOCATION, "event"), ("Duplicate", LITERAL_LOCATION, "event"),
                ("Empty", "", "event"), ("Remove", "Remove", "event"),
                ("Dynamic", dynamic, "event"), ("Interpolated", interpolated, "event"),
                ("Chained", "Room C / north entrance", "eventLiteral")]
    for suffix, value, producer in variants:
        name = "event" + suffix
        actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.setters.calendarevents",
                        "WFWorkflowActionParameters": {
                            "UUID": identities[name], "CustomOutputName": name,
                            "WFInput": native_reference(producer, identities),
                            "WFContentItemPropertyName": "Location", "Mode": "Set", "ValueLabel": True,
                            "WFCalendarEventContentItemLocation": value}})
    return actions


def compare_whole_graph(actual, original_header):
    actions = actual["WFWorkflowActions"]
    assert [a["WFWorkflowActionParameters"].get("CustomOutputName") for a in actions] == NAMES
    identities = {name: actions[index]["WFWorkflowActionParameters"]["UUID"]
                  for index, name in enumerate(NAMES)}
    assert len({str(uuid.UUID(value)) for value in identities.values()}) == 9
    expected = deepcopy(original_header)
    assert "WFWorkflowActions" not in expected
    expected["WFWorkflowActions"] = expected_actions(identities)
    assert strict(actual) == strict(expected), "Complete graph/header/parameter/type comparison failed"
    return identities


def verify_originals(directory):
    manifest = json.loads((HERE / "manifest.json").read_text())
    raw_receipt = (directory / "compile.original.json").read_bytes()
    receipt = json.loads(raw_receipt)
    assert receipt["schema"] == "pure-textual-event-location-original-compile/1"
    assert receipt["status"] == "EXECUTED_ORIGINAL_SOURCE_AMD64_FIVE_CASES"
    assert receipt["selectedCases"] == list(EXPECTED_CASES) and receipt["expectedExitCodes"] == EXPECTED_CASES
    assert receipt["fixtureCalls"] == 5 and receipt["compilerBuilds"] == receipt["signingCalls"] == receipt["nativeExecutions"] == 0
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
    expected_copies = {"location_setter.cherri", *[f"fixtures/{name}.cherri" for name in EXPECTED_CASES]}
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
    for name, text in [("reject-extra-mode", "Too many arguments"), ("reject-structured-location", "Invalid value")]:
        assert text in (directory / name / "stdout.original.bin").read_text()
    raw = (directory / "fixtures/acceptance_unsigned.shortcut").read_bytes()
    actual = plistlib.loads(raw)
    baseline = plistlib.loads((directory / "fixtures/original-event-location_unsigned.shortcut").read_bytes())
    header = {key: deepcopy(value) for key, value in baseline.items() if key != "WFWorkflowActions"}
    compare_whole_graph(actual, header)
    wrong = baseline["WFWorkflowActions"][1]["WFWorkflowActionParameters"]
    assert wrong["WFContentItemPropertyName"] == "Location"
    assert wrong["WFCalendarEventContentItemStartDate"] == LITERAL_LOCATION
    assert "WFCalendarEventContentItemLocation" not in wrong
    unsupported = plistlib.loads((directory / "fixtures/shortcut-input_unsigned.shortcut").read_bytes())
    errors = []
    for workflow, code in [(baseline, "E_VALUE_LABEL"), (unsupported, "E_REFERENCE")]:
        try:
            gate.verify(workflow)
        except gate.WireError as error:
            assert str(error).startswith(code)
            errors.append(str(error))
        else:
            raise AssertionError("Unsupported original wire must fail closed")
    result = gate.verify_bytes(raw)
    assert result["totalActionCount"] == 9 and result["checkedSetterCount"] == 7
    return actual, raw, {"status": "PASS_ORIGINAL_PURE_GRAPH_AND_BOUNDARIES",
                         "compileReceiptSHA256": sha(raw_receipt), "compilerInvocations": 5,
                         "qualifiedFixtureExits": EXPECTED_CASES, "totalActions": 9, "locationSetters": 7,
                         "allParametersAndTypesCompared": True, "baselineHeaderCompared": True,
                         "unsignedSHA256": sha(raw), "unsupportedWireErrors": errors,
                         "nativeRuntimeCredit": False, "physicalIPadOSCredit": False}


class LocationWireTests(unittest.TestCase):
    original_workflow = None
    original_bytes = None
    original_path = None

    @classmethod
    def setUpClass(cls):
        identities = {name: str(uuid.uuid5(uuid.NAMESPACE_URL, "synthetic-location-control:" + name)) for name in NAMES}
        cls.workflow = cls.original_workflow if cls.original_workflow is not None else {"WFWorkflowActions": expected_actions(identities)}
        cls.manifest = json.loads((HERE / "manifest.json").read_text())

    def rejects(self, mutate, code="E_"):
        workflow = deepcopy(self.workflow)
        mutate(workflow["WFWorkflowActions"])
        with self.assertRaisesRegex(gate.WireError, code):
            gate.verify(workflow)

    def test_native_sources_module_and_frozen_shared_guard_have_exact_hashes(self):
        for source in self.manifest["nativeEvidence"]["sources"]:
            self.assertEqual(sha((ROOT / source["path"]).read_bytes()), source["sha256"])
        self.assertEqual(sha((HERE / "location_setter.cherri").read_bytes()), self.manifest["module"]["sha256"])
        self.assertEqual(sha(gate.SHARED_PATH.read_bytes()), self.manifest["sharedVerifier"]["sha256"])

    def test_actual_calendar_location_is_text_state_with_verified_fixed_fields(self):
        data = json.loads((NATIVE / "parameter-encodings.json").read_text())
        params = {x["key"]: x for x in data["actionParameters"]["is.workflow.actions.setters.calendarevents"]}
        location = params["WFCalendarEventContentItemLocation"]
        self.assertEqual(location["class"], "WFTextInputParameter")
        self.assertEqual(location["singleStateClass"], "WFVariableStringParameterState")
        self.assertIsNone(location["default"])
        self.assertEqual(params["WFInput"]["singleStateClass"], "WFVariableParameterState")
        self.assertEqual(params["Mode"]["default"], "Set")
        self.assertIs(params["ValueLabel"]["default"], True)
        snapshot = json.loads((NATIVE / "apple-runtime-snapshot.json").read_text())["actions"][gate.IDENTIFIER]
        self.assertEqual(snapshot["parameters"], data["actionParameters"][gate.IDENTIFIER])
        rounds = json.loads((NATIVE / "encoding-roundtrips.json").read_text())["results"]
        for state, forms in {"WFVariableStringParameterState": ["string", "tokenString"],
                             "WFVariableParameterState": ["attachment(output)"],
                             "WFStringSubstitutableState": ["string"]}.items():
            for form in forms:
                self.assertEqual(rounds[state][form], "roundtrip")

    def test_seven_calls_preserve_literal_empty_remove_and_duplicate_identity(self):
        result = gate.verify(self.workflow)
        self.assertEqual((result["totalActionCount"], result["checkedSetterCount"], result["uniqueProducerUUIDs"]), (9, 7, 9))
        self.assertFalse(result["nativeRuntimeCredit"])
        self.assertFalse(result["otherActionParametersVerified"])
        params = [self.workflow["WFWorkflowActions"][index]["WFWorkflowActionParameters"] for index in range(2, 6)]
        self.assertEqual([p[gate.LOCATION_KEY] for p in params], [LITERAL_LOCATION, LITERAL_LOCATION, "", "Remove"])
        self.assertNotEqual(params[0]["UUID"], params[1]["UUID"])
        self.assertEqual({k:v for k,v in params[0].items() if k not in {"UUID", "CustomOutputName"}},
                         {k:v for k,v in params[1].items() if k not in {"UUID", "CustomOutputName"}})

    def test_property_mode_wrong_key_and_boolean_value_label_are_strict(self):
        for change in [{"Mode":"Remove"}, {"WFContentItemPropertyName":"Start Date"},
                       {"WFCalendarEventContentItemStartDate":"Room C"}, {"RemoveSpecifiedValue":"Room C"},
                       {"ValueLabel":1}, {"ValueLabel":1.0}, {"ValueLabel":"true"}]:
            with self.subTest(change=change):
                self.rejects(lambda a: a[2]["WFWorkflowActionParameters"].update(change))

    def test_structured_locations_and_native_rejected_text_shapes_are_rejected(self):
        rounds = json.loads((NATIVE / "encoding-roundtrips.json").read_text())["results"]["WFVariableStringParameterState"]
        for form in ["attachment(output)", "attachment(variable)", "bool", "number", "wrappedSubject"]:
            self.assertEqual(rounds[form], "rejected")
        for value in [None, True, 0, 0.0, [], {}, {"latitude":0, "longitude":0},
                      {"Value":{}, "WFSerializationType":"unobserved.synthetic.location"},
                      deepcopy(self.workflow["WFWorkflowActions"][2]["WFWorkflowActionParameters"]["WFInput"])]:
            with self.subTest(value=value):
                self.rejects(lambda a: a[2]["WFWorkflowActionParameters"].update({gate.LOCATION_KEY:value}), "E_TITLE_SHAPE")

    def test_repeated_tokens_require_utf16_offsets_and_all_attachments(self):
        for key in ["{8, 1}", "{9, 2}", "{09, 1}", "{9,1}", "{99, 1}"]:
            def mutate(actions):
                ranges = actions[7]["WFWorkflowActionParameters"][gate.LOCATION_KEY]["Value"]["attachmentsByRange"]
                ranges[key] = ranges.pop("{9, 1}")
            with self.subTest(key=key):
                self.rejects(mutate, "E_TITLE_RANGE")
        self.rejects(lambda a: a[7]["WFWorkflowActionParameters"][gate.LOCATION_KEY]["Value"]["attachmentsByRange"].pop("{18, 1}"), "E_TITLE_RANGE")

    def test_duplicate_forward_and_invalid_uuid_references_are_rejected(self):
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].update(UUID=a[2]["WFWorkflowActionParameters"]["UUID"].upper()), "E_DUPLICATE_UUID")
        self.rejects(lambda a: a[2]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(OutputUUID=a[3]["WFWorkflowActionParameters"]["UUID"], OutputName="eventDuplicate"), "E_REFERENCE_ORDER")
        self.rejects(lambda a: a[2]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(OutputUUID="not-a-uuid"), "E_UUID")

    def test_missing_or_fabricated_output_names_are_rejected(self):
        self.rejects(lambda a: a[0]["WFWorkflowActionParameters"].pop("CustomOutputName"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[2]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(OutputName="fabricated"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[0]["WFWorkflowActionParameters"].pop("UUID"), "E_REFERENCE_ORDER")
        self.rejects(lambda a: a[2]["WFWorkflowActionParameters"].pop("UUID"), "E_OUTPUT_NAME")

    def test_global_mutable_and_aggrandized_references_fail_closed_directly(self):
        for value in [{"Type":"ExtensionInput"}, {"Type":"Variable", "VariableName":"locationText"},
                      {"Type":"ActionOutput", "OutputName":"locationText", "OutputUUID":str(uuid.uuid4()), "Aggrandizements":[]}]:
            with self.subTest(reference=value):
                with self.assertRaisesRegex(gate.WireError, "E_REFERENCE"):
                    gate.shared.reference(value, 3, {})

    def test_cli_reads_exact_original_or_synthetic_bytes_without_modification(self):
        raw = self.original_bytes if self.original_bytes is not None else plistlib.dumps(self.workflow, sort_keys=False)
        with tempfile.TemporaryDirectory() as directory:
            path = self.original_path or Path(directory) / "synthetic.shortcut"
            if self.original_path is None:
                path.write_bytes(raw)
            result = subprocess.run([sys.executable, "-I", "-B", str(HERE / "verify_location_setter.py"), str(path)], capture_output=True, timeout=10)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(json.loads(result.stdout)["inputSHA256"], sha(raw))
            self.assertEqual(path.read_bytes(), raw)

    def test_whole_graph_rejects_text_normalization_unknown_values_and_dropped_action(self):
        header = {k:deepcopy(v) for k,v in self.workflow.items() if k != "WFWorkflowActions"}
        compare_whole_graph(self.workflow, header)
        def normalize(workflow):
            workflow["WFWorkflowActions"][2]["WFWorkflowActionParameters"][gate.LOCATION_KEY] = unicodedata.normalize("NFC", LITERAL_LOCATION)
        def coerce(workflow):
            workflow["WFWorkflowActions"][2]["WFWorkflowActionParameters"]["ValueLabel"] = 1
        def unrelated_parameter(workflow):
            workflow["WFWorkflowActions"][0]["WFWorkflowActionParameters"]["unobservedParameter"] = True
        def unrelated_header(workflow):
            workflow["unobservedHeader"] = 1.0
        def drop(workflow):
            workflow["WFWorkflowActions"].pop(3)
        for mutate in [normalize, coerce, unrelated_parameter, unrelated_header, drop]:
            with self.subTest(mutation=mutate.__name__):
                changed = deepcopy(self.workflow)
                mutate(changed)
                with self.assertRaises(AssertionError):
                    compare_whole_graph(changed, header)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--originals", type=Path)
    args = parser.parse_args()
    original = None
    if args.originals:
        LocationWireTests.original_workflow, LocationWireTests.original_bytes, original = verify_originals(args.originals)
        LocationWireTests.original_path = args.originals / "fixtures/acceptance_unsigned.shortcut"
    suite = unittest.defaultTestLoader.loadTestsFromTestCase(LocationWireTests)
    identities = [case.id() for case in suite]
    result = unittest.TextTestRunner(verbosity=2).run(suite)
    print(json.dumps({"status":"PASS" if result.wasSuccessful() else "FAIL", "tests":result.testsRun,
                      "testIDs":identities, "failures":len(result.failures), "errors":len(result.errors),
                      "skips":len(result.skipped), "inputMode":"ORIGINAL_PURE_ARTIFACT" if args.originals else "SYNTHETIC_COMPONENT_CONTROL",
                      "originalComparison":original, "nativeRuntimeCredit":False}, sort_keys=True))
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    raise SystemExit(main())
