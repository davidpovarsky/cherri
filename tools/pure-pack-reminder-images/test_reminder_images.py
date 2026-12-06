"""Focused Reminder Images controls on one retained original-Pure seven-case batch.

Expected parameter envelopes come from the retained native state probes.
The full document oracle uses fixture literals; it does not ask the module
or gate which parameters or actions should exist.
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
import unittest
import uuid

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
NATIVE = ROOT / "docs/apple-runtime/macos-27"
spec = importlib.util.spec_from_file_location("reminder_images_wire_gate", HERE / "verify_reminder_images.py")
gate = importlib.util.module_from_spec(spec)
spec.loader.exec_module(gate)
NAMES = ["reminderA", "reminderB", "photoOne", "photoMany", "imagesSingle",
         "imagesRepeated", "imagesMultiple", "imagesChained"]
EXPECTED_CASES = {"acceptance": 0, "original-baseline": 0, "original-missing-action": 1,
                  "reject-literal-string": 1, "reject-dictionary": 1,
                  "shortcut-input": 0, "nil-value": 0}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def strict(value):
    return json.dumps(value, sort_keys=True, ensure_ascii=True, allow_nan=False)


def native_reference(name, identities):
    states = json.loads((NATIVE / "encoding-table.json").read_text())["stateClasses"]
    value = deepcopy(states["WFVariableParameterState"]["variable:ActionOutput"])
    value["Value"].update(OutputName=name, OutputUUID=identities[name])
    return value


def named_action(identifier, name, identities, parameters):
    return {"WFWorkflowActionIdentifier": identifier,
            "WFWorkflowActionParameters": {"UUID": identities[name],
                                           "CustomOutputName": name, **parameters}}


def expected_producers(identities):
    actions = []
    for name, text in [("reminderA", "public synthetic reminder A"),
                       ("reminderB", "public synthetic reminder B")]:
        actions.append(named_action("is.workflow.actions.gettext", name, identities,
                                    {"WFTextActionText": text}))
    for name, multiple in [("photoOne", False), ("photoMany", True)]:
        actions.append(named_action("is.workflow.actions.selectphoto", name, identities,
                                    {"WFSelectMultiplePhotos": multiple}))
    return actions


def expected_actions(identities):
    actions = expected_producers(identities)
    for name, reminder, photos in [("imagesSingle", "reminderA", "photoOne"),
                                   ("imagesRepeated", "reminderA", "photoOne"),
                                   ("imagesMultiple", "reminderB", "photoMany"),
                                   ("imagesChained", "imagesSingle", "photoMany")]:
        actions.append(named_action("is.workflow.actions.setters.reminders", name, identities, {
            "WFInput": native_reference(reminder, identities),
            "WFReminderContentItemImages": native_reference(photos, identities),
            "WFContentItemPropertyName": "Images", "Mode": "Set"}))
    actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"})
    return actions


def identities_for(actions, names):
    assert [a.get("WFWorkflowActionParameters", {}).get("CustomOutputName")
            for a in actions[:len(names)]] == names
    identities = {name: actions[i]["WFWorkflowActionParameters"]["UUID"]
                  for i, name in enumerate(names)}
    assert all(type(value) is str for value in identities.values())
    assert len({str(uuid.UUID(value)) for value in identities.values()}) == len(names)
    return identities


def compare_whole_graph(actual, original_header):
    actions = actual["WFWorkflowActions"]
    assert len(actions) == 9
    identities = identities_for(actions, NAMES)
    expected = deepcopy(original_header)
    assert "WFWorkflowActions" not in expected
    expected["WFWorkflowActions"] = expected_actions(identities)
    assert strict(actual) == strict(expected), "Complete graph/header/parameter/type comparison failed"
    return identities


def verify_originals(directory, receipt_source=None):
    manifest = json.loads((HERE / "manifest.json").read_text())
    raw_receipt = (directory / "compile.original.json").read_bytes()
    receipt = json.loads(raw_receipt)
    assert receipt["schema"] == "pure-reminder-images-original-compile/1"
    assert receipt["status"] == "EXECUTED_ORIGINAL_SOURCE_AMD64_SEVEN_CASES"
    assert receipt["selectedCases"] == list(EXPECTED_CASES) and receipt["expectedExitCodes"] == EXPECTED_CASES
    assert receipt["fixtureCalls"] == 7
    assert receipt["compilerBuilds"] == receipt["signingCalls"] == receipt["nativeExecutions"] == 0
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
    assert receipt["inputsBefore"] == receipt["inputsAfter"] and len(receipt["inputsBefore"]) == 20
    assert receipt.get("error") is None and receipt.get("postflightError") is None
    source_root = Path(receipt_source) if receipt_source is not None else ROOT
    for name, expected in receipt["inputsBefore"].items():
        data = (source_root / name).read_bytes()
        assert {"bytes": len(data), "sha256": sha(data)} == expected
    expected_copies = {"reminder_images_setter.cherri", *[f"fixtures/{name}.cherri" for name in EXPECTED_CASES]}
    assert set(receipt["copiedInputs"]) == expected_copies
    for name, expected in receipt["copiedInputs"].items():
        data = (directory / name).read_bytes()
        assert data == (HERE / name).read_bytes()
        assert {"bytes": len(data), "sha256": sha(data)} == expected
    assert [row["name"] for row in receipt["steps"]] == list(EXPECTED_CASES)
    diagnostics = {}
    for row in receipt["steps"]:
        name, process = row["name"], row["process"]
        assert process["exitCode"] == row["expectedExitCode"] == EXPECTED_CASES[name]
        assert process["timedOut"] is False and process["cancelled"] is False
        assert process["cleanup"]["groupGone"] is True and process["cleanup"]["signals"] == []
        assert process["pid"] == process["pgid"] == process["sid"]
        assert process["argv"][2:] == ["--no-ansi", "--skip-sign"]
        assert row["source"] == receipt["copiedInputs"][f"fixtures/{name}.cherri"]
        streams = []
        for stream in ("stdout", "stderr"):
            data = (directory / name / f"{stream}.original.bin").read_bytes()
            assert {"bytes": len(data), "sha256": sha(data)} == row[stream]
            streams.append(data.decode())
        artifact = directory / "fixtures" / f"{name}_unsigned.shortcut"
        assert artifact.exists() is (EXPECTED_CASES[name] == 0)
        if artifact.exists():
            data = artifact.read_bytes()
            assert {"bytes": len(data), "sha256": sha(data)} == row["unsignedArtifact"]
        else:
            assert "unsignedArtifact" not in row
            needle = "Undefined action 'editReminder()'" if name == "original-missing-action" else "Invalid value"
            assert needle in "".join(streams)
            diagnostics[name] = needle
    raw = (directory / "fixtures/acceptance_unsigned.shortcut").read_bytes()
    actual = plistlib.loads(raw)
    baseline = plistlib.loads((directory / "fixtures/original-baseline_unsigned.shortcut").read_bytes())
    header = {key: deepcopy(value) for key, value in baseline.items() if key != "WFWorkflowActions"}
    compare_whole_graph(actual, header)
    baseline_ids = identities_for(baseline["WFWorkflowActions"], NAMES[:4])
    expected_baseline = {**deepcopy(header), "WFWorkflowActions": expected_producers(baseline_ids)
                         + [{"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"}]}
    assert strict(baseline) == strict(expected_baseline)
    errors = []
    for case, code in [("shortcut-input", "E_REFERENCE"), ("nil-value", "E_SETTER_KEYS")]:
        document = plistlib.loads((directory / f"fixtures/{case}_unsigned.shortcut").read_bytes())
        identities = identities_for(document["WFWorkflowActions"], ["reminder", "result"])
        params = {"WFInput": native_reference("reminder", identities),
                  "WFContentItemPropertyName": "Images", "Mode": "Set"}
        if case == "shortcut-input":
            params["WFReminderContentItemImages"] = {
                "WFSerializationType": "WFTextTokenAttachment",
                "Value": {"Type": "ExtensionInput", "VariableName": "ShortcutInput"}}
        unsupported_header = deepcopy(header)
        if case == "shortcut-input":
            unsupported_header["WFWorkflowHasShortcutInputVariables"] = True
        expected = {**unsupported_header, "WFWorkflowActions": [
            named_action("is.workflow.actions.gettext", "reminder", identities,
                         {"WFTextActionText": "public synthetic reminder"}),
            named_action("is.workflow.actions.setters.reminders", "result", identities, params)]}
        assert strict(document) == strict(expected), "Unsupported original document was not preserved exactly"
        try:
            gate.verify(document)
        except gate.WireError as error:
            assert str(error).startswith(code)
            errors.append(str(error))
        else:
            raise AssertionError("Unsupported original wire must fail closed")
    result = gate.verify_bytes(raw)
    assert (result["totalActionCount"], result["checkedSetterCount"], result["uniqueProducerUUIDs"]) == (9, 4, 8)
    return actual, raw, {"status": "PASS_ORIGINAL_PURE_GRAPH_AND_BOUNDARIES",
                         "compileReceiptSHA256": sha(raw_receipt), "compilerInvocations": 7,
                         "qualifiedFixtureExits": EXPECTED_CASES, "totalActions": 9,
                         "reminderImagesSetters": 4, "uniqueActionUUIDs": 8,
                         "backwardInputReferences": 8, "allParametersAndTypesCompared": True,
                         "baselineHeaderCompared": True, "nothingParametersOmitted": True,
                         "unsignedSHA256": sha(raw), "unsupportedWireErrors": errors,
                         "compilerRejectionDiagnostics": diagnostics,
                         "runtimeImageContentsValidated": False, "runtimeReminderTypeValidated": False,
                         "nativeRuntimeCredit": False, "physicalIPadOSCredit": False}


class ReminderImagesWireTests(unittest.TestCase):
    original_workflow = None
    original_bytes = None
    original_path = None

    @classmethod
    def setUpClass(cls):
        assert cls.original_workflow is not None, "Original producer artifact is required"
        cls.workflow = cls.original_workflow
        cls.manifest = json.loads((HERE / "manifest.json").read_text())

    def rejects(self, mutate, code="E_"):
        workflow = deepcopy(self.workflow)
        mutate(workflow["WFWorkflowActions"])
        with self.assertRaisesRegex(gate.WireError, code):
            gate.verify(workflow)

    def test_native_sources_module_and_reference_guard_are_exact(self):
        for source in self.manifest["nativeEvidence"]["sources"]:
            self.assertEqual(sha((ROOT / source["path"]).read_bytes()), source["sha256"])
        self.assertEqual(sha((HERE / "reminder_images_setter.cherri").read_bytes()), self.manifest["module"]["sha256"])
        self.assertEqual(sha(gate.SHARED_PATH.read_bytes()), self.manifest["sharedVerifier"]["sha256"])

    def test_native_property_variable_state_and_photo_boolean_contracts(self):
        toolkit = json.loads((NATIVE / "toolkit-registry.json").read_text())["tools"]
        setter, getter = toolkit[1984], toolkit[1930]
        self.assertEqual(setter["identifier"], "is.workflow.actions.setters.reminders")
        self.assertEqual(setter["parameters"][7]["key"], "WFReminderContentItemImages")
        self.assertEqual(getter["identifier"], "is.workflow.actions.properties.reminders")
        self.assertEqual(getter["parameters"][0]["type"]["cases"][8]["id"], "Images")
        data = json.loads((NATIVE / "parameter-encodings.json").read_text())
        params = {x["key"]: x for x in data["actionParameters"][gate.IDENTIFIER]}
        for key in ["WFInput", gate.IMAGES_KEY]:
            self.assertEqual((params[key]["class"], params[key]["singleStateClass"]),
                             ("WFVariablePickerParameter", "WFVariableParameterState"))
            self.assertIsNone(params[key]["default"])
        self.assertEqual(params["Mode"]["default"], "Set")
        self.assertNotIn("ValueLabel", params)
        snapshot = json.loads((NATIVE / "apple-runtime-snapshot.json").read_text())["actions"]
        self.assertEqual(snapshot[gate.IDENTIFIER]["parameters"], data["actionParameters"][gate.IDENTIFIER])
        picker = {x["key"]: x for x in snapshot["is.workflow.actions.selectphoto"]["parameters"]}
        self.assertEqual(picker["WFSelectMultiplePhotos"]["class"], "WFSwitchParameter")
        self.assertIs(picker["WFSelectMultiplePhotos"]["default"], False)
        rounds = json.loads((NATIVE / "encoding-roundtrips.json").read_text())["results"]
        self.assertEqual(rounds["WFVariableParameterState"]["attachment(output)"], "roundtrip")
        self.assertEqual(rounds["WFBooleanSubstitutableState"]["bool"], "roundtrip")

    def test_repeated_photo_outputs_and_chained_reminders_keep_identities(self):
        result = gate.verify(self.workflow)
        self.assertEqual((result["totalActionCount"], result["checkedSetterCount"], result["uniqueProducerUUIDs"]), (9, 4, 8))
        for key in ["nativeRuntimeCredit", "runtimeReminderTypeValidated",
                    "runtimeImageContentsValidated", "otherActionParametersVerified"]:
            self.assertFalse(result[key])
        params = [a.get("WFWorkflowActionParameters", {}) for a in self.workflow["WFWorkflowActions"]]
        self.assertIs(params[2]["WFSelectMultiplePhotos"], False)
        self.assertIs(params[3]["WFSelectMultiplePhotos"], True)
        self.assertNotEqual(params[4]["UUID"], params[5]["UUID"])
        self.assertEqual({k: v for k, v in params[4].items() if k not in {"UUID", "CustomOutputName"}},
                         {k: v for k, v in params[5].items() if k not in {"UUID", "CustomOutputName"}})
        self.assertEqual(params[7]["WFInput"]["Value"]["OutputUUID"], params[4]["UUID"])
        self.assertEqual(params[7][gate.IMAGES_KEY]["Value"]["OutputUUID"], params[3]["UUID"])

    def test_property_mode_missing_keys_and_value_label_are_rejected(self):
        for change in [{"Mode": "Remove"}, {"WFContentItemPropertyName": "Title"},
                       {"WFReminderContentItemTitle": "synthetic"}, {"RemoveSpecifiedValue": "synthetic"},
                       {"ValueLabel": True}, {"Mode": True}]:
            with self.subTest(change=change):
                self.rejects(lambda a: a[4]["WFWorkflowActionParameters"].update(change))
        for missing in ["WFInput", gate.IMAGES_KEY, "Mode", "WFContentItemPropertyName"]:
            with self.subTest(missing=missing):
                self.rejects(lambda a: a[4]["WFWorkflowActionParameters"].pop(missing), "E_SETTER_KEYS")

    def test_scalar_structured_and_token_string_values_fail_closed(self):
        rounds = json.loads((NATIVE / "encoding-roundtrips.json").read_text())["results"]["WFVariableParameterState"]
        for form in ["bool", "number", "string", "tokenString", "wrappedSubject"]:
            self.assertEqual(rounds[form], "rejected")
        token = json.loads((NATIVE / "encoding-table.json").read_text())["stateClasses"]["WFVariableStringParameterState"]["variable:ActionOutput"]
        for value in [None, True, 0, 0.0, "", "Remove", [], {}, {"synthetic": True}, token,
                      {"Value": {}, "WFSerializationType": "unobserved.synthetic.attachment"}]:
            for key in ["WFInput", gate.IMAGES_KEY]:
                with self.subTest(value=value, key=key):
                    self.rejects(lambda a: a[4]["WFWorkflowActionParameters"].update({key: value}), "E_INPUT_ATTACHMENT")

    def test_duplicate_forward_and_invalid_uuid_references_are_rejected(self):
        self.rejects(lambda a: a[5]["WFWorkflowActionParameters"].update(UUID=a[4]["WFWorkflowActionParameters"]["UUID"].upper()), "E_DUPLICATE_UUID")
        for key in ["WFInput", gate.IMAGES_KEY]:
            with self.subTest(key=key):
                self.rejects(lambda a: a[4]["WFWorkflowActionParameters"][key]["Value"].update(
                    OutputUUID=a[5]["WFWorkflowActionParameters"]["UUID"], OutputName="imagesRepeated"), "E_REFERENCE_ORDER")
                self.rejects(lambda a: a[4]["WFWorkflowActionParameters"][key]["Value"].update(OutputUUID="not-a-uuid"), "E_UUID")

    def test_missing_or_fabricated_producer_names_and_ids_are_rejected(self):
        for key, producer in [("WFInput", 0), (gate.IMAGES_KEY, 2)]:
            with self.subTest(key=key):
                self.rejects(lambda a: a[producer]["WFWorkflowActionParameters"].pop("CustomOutputName"), "E_REFERENCE_NAME")
                self.rejects(lambda a: a[4]["WFWorkflowActionParameters"][key]["Value"].update(OutputName="fabricated"), "E_REFERENCE_NAME")
                self.rejects(lambda a: a[producer]["WFWorkflowActionParameters"].pop("UUID"), "E_REFERENCE_ORDER")
        self.rejects(lambda a: a[4]["WFWorkflowActionParameters"].pop("UUID"), "E_OUTPUT_NAME")

    def test_global_mutable_aggrandized_and_extra_fields_are_rejected(self):
        for key in ["WFInput", gate.IMAGES_KEY]:
            for value in [{"Type": "ExtensionInput", "VariableName": "ShortcutInput"},
                          {"Type": "Variable", "VariableName": "photoOne"},
                          {"Type": "ActionOutput", "OutputName": "photoOne",
                           "OutputUUID": str(uuid.uuid4()), "Aggrandizements": []}]:
                with self.subTest(key=key, value=value):
                    self.rejects(lambda a: a[4]["WFWorkflowActionParameters"][key].update(Value=value), "E_REFERENCE")
            self.rejects(lambda a: a[4]["WFWorkflowActionParameters"][key].update(unexpected=True), "E_INPUT_ATTACHMENT")

    def test_whole_graph_rejects_type_parameter_link_header_or_omission_changes(self):
        header = {k: deepcopy(v) for k, v in self.workflow.items() if k != "WFWorkflowActions"}
        compare_whole_graph(self.workflow, header)
        changes = [
            lambda w: w["WFWorkflowActions"][2]["WFWorkflowActionParameters"].update(WFSelectMultiplePhotos=0),
            lambda w: w["WFWorkflowActions"][3]["WFWorkflowActionParameters"].update(WFSelectMultiplePhotos=1.0),
            lambda w: w["WFWorkflowActions"][2]["WFWorkflowActionParameters"].update(unobserved=True),
            lambda w: w["WFWorkflowActions"][4]["WFWorkflowActionParameters"].update(
                WFReminderContentItemImages=deepcopy(w["WFWorkflowActions"][6]["WFWorkflowActionParameters"][gate.IMAGES_KEY])),
            lambda w: w.update(unobservedHeader=1),
            lambda w: w["WFWorkflowActions"][-1].update(WFWorkflowActionParameters={}),
            lambda w: w["WFWorkflowActions"].pop(5)]
        for index, mutate in enumerate(changes):
            with self.subTest(mutation=index):
                changed = deepcopy(self.workflow)
                mutate(changed)
                with self.assertRaises(AssertionError):
                    compare_whole_graph(changed, header)

    def test_ordinary_missing_parameters_are_preserved_but_invalid_present_maps_fail(self):
        self.assertNotIn("WFWorkflowActionParameters", self.workflow["WFWorkflowActions"][-1])
        self.assertEqual(gate.verify(self.workflow)["checkedSetterCount"], 4)
        for value in [None, [], "", True]:
            with self.subTest(value=value):
                self.rejects(lambda a: a[-1].update(WFWorkflowActionParameters=value), "E_ACTION")
        self.rejects(lambda a: a[4].pop("WFWorkflowActionParameters"), "E_ACTION")
        self.rejects(lambda a: a.__setitem__(slice(None), a[:4] + a[-1:]), "E_NO_REMINDER_IMAGES_SETTER")

    def test_cli_reads_original_bytes_without_modification(self):
        raw = self.original_bytes
        result = subprocess.run([sys.executable, "-I", "-B", str(HERE / "verify_reminder_images.py"),
                                 str(self.original_path)], capture_output=True, timeout=10)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(json.loads(result.stdout)["inputSHA256"], sha(raw))
        self.assertEqual(self.original_path.read_bytes(), raw)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--originals", type=Path, required=True)
    parser.add_argument("--receipt-source", type=Path,
                        help="Explicit immutable source snapshot for retained compiler receipts")
    args = parser.parse_args()
    ReminderImagesWireTests.original_workflow, ReminderImagesWireTests.original_bytes, original = verify_originals(args.originals, args.receipt_source)
    ReminderImagesWireTests.original_path = args.originals / "fixtures/acceptance_unsigned.shortcut"
    suite = unittest.defaultTestLoader.loadTestsFromTestCase(ReminderImagesWireTests)
    identities = [case.id() for case in suite]
    result = unittest.TextTestRunner(verbosity=2).run(suite)
    print(json.dumps({"status": "PASS" if result.wasSuccessful() else "FAIL", "tests": result.testsRun,
                      "testIDs": identities, "failures": len(result.failures), "errors": len(result.errors),
                      "skips": len(result.skipped), "inputMode": "ORIGINAL_PURE_ARTIFACT",
                      "originalComparison": original, "nativeRuntimeCredit": False}, sort_keys=True))
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    raise SystemExit(main())
