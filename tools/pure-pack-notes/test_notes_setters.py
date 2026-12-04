"""Native-probe wire controls and an explicit original-Pure artifact comparison.

Default execution uses synthetic component controls. Pass --originals to bind
the same controls to a retained run_original_pure.py output directory and also
compare its entire 15-action graph, every parameter/type and baseline header.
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

import verify_notes_setters as gate
import run_original_pure as runner


HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
NATIVE = ROOT / "docs/apple-runtime/macos-27"
SUFFIXES = ["Literal", "Empty", "Multiline", "Dynamic", "Interpolated", "Chained"]
NAMES = ["event", "reminder", "notes"] + [item + suffix for item in ("event", "reminder") for suffix in SUFFIXES]


def sha(data):
    return hashlib.sha256(data).hexdigest()


def strict(value):
    return json.dumps(value, sort_keys=True, ensure_ascii=True, allow_nan=False)


def native_reference(name, identities, state="WFVariableParameterState"):
    probes = json.loads((NATIVE / "encoding-table.json").read_text())
    result = deepcopy(probes["stateClasses"][state]["variable:ActionOutput"])
    value = result["Value"]
    if state == "WFVariableStringParameterState":
        value = value["attachmentsByRange"]["{0, 1}"]
    value.update(OutputName=name, OutputUUID=identities[name])
    return result


def expected_actions(identities):
    # The authored fixture fixes ordering/values independently of the module and
    # validator. Serialization envelopes come from retained native probes.
    actions = []
    for name, value in [("event", "public synthetic event placeholder"),
                        ("reminder", "public synthetic reminder placeholder"), ("notes", "שלום 🌸")]:
        actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                        "WFWorkflowActionParameters": {"UUID": identities[name], "CustomOutputName": name,
                                                       "WFTextActionText": value}})
    for item, identifier, notes_key in [
        ("event", "is.workflow.actions.setters.calendarevents", "WFCalendarEventContentItemNotes"),
        ("reminder", "is.workflow.actions.setters.reminders", "WFReminderContentItemNotes"),
    ]:
        dynamic = native_reference("notes", identities, "WFVariableStringParameterState")
        interpolated = deepcopy(dynamic)
        attachment = interpolated["Value"]["attachmentsByRange"]["{0, 1}"]
        prefix, between = "🌸 שלום ", " / "
        first = len(prefix.encode("utf-16-le")) // 2
        second = first + 1 + len(between.encode("utf-16-le")) // 2
        assert (first, second) == (8, 12)
        interpolated["Value"] = {
            "string": prefix + "\ufffc" + between + "\ufffc",
            "attachmentsByRange": {f"{{{first}, 1}}": deepcopy(attachment),
                                   f"{{{second}, 1}}": deepcopy(attachment)},
        }
        variants = [("Literal", "Remove", item), ("Empty", "", item),
                    ("Multiline", "first\nsecond", item), ("Dynamic", dynamic, item),
                    ("Interpolated", interpolated, item),
                    ("Chained", "after first " + item, item + "Literal")]
        for suffix, value, producer in variants:
            name = item + suffix
            params = {"UUID": identities[name], "CustomOutputName": name,
                      "WFInput": native_reference(producer, identities),
                      "WFContentItemPropertyName": "Notes", "Mode": "Set", notes_key: value}
            if item == "event":
                params["ValueLabel"] = True
            actions.append({"WFWorkflowActionIdentifier": identifier, "WFWorkflowActionParameters": params})
    return actions


def verify_originals(directory):
    receipt_data = (directory / "originals/result.original.json").read_bytes()
    receipt = json.loads(receipt_data)
    assert receipt["status"] == "EXECUTED_ORIGINAL_PURE_BATCH"
    assert receipt["binarySHA256"] == "f1f4396d8e45479b323ad63247f49bd28f0e50a6cd79f1f435f3e392fcf4bec5"
    assert receipt["sourceStateBefore"] == receipt["sourceStateAfter"] == {
        "head": "bcc0095754e2cc0baaeb4d93dae172b8153b4716", "status": ""}
    assert receipt["architecture"] in {"aarch64", "arm64"}
    assert receipt["protectedFilesUnchanged"] is True
    assert receipt["postflightErrors"] == []
    assert receipt["binarySHA256After"] == receipt["binarySHA256"]
    assert receipt["compilerBuilds"] == receipt["signingCalls"] == receipt["nativeExecutions"] == 0
    assert receipt["driverSHA256"] == sha((HERE / "run_original_pure.py").read_bytes())
    expected_cases = {"acceptance": 0, "original-event-notes": 0, "reject-extra-mode": 1,
                      "reject-structured-notes": 1, "shortcut-input": 0}
    assert [row["name"] for row in receipt["steps"]] == list(expected_cases)
    for name, expected in receipt["inputsSHA256"].items():
        assert sha((directory / name).read_bytes()) == sha((HERE / name).read_bytes()) == expected
    for row in receipt["steps"]:
        name = row["name"]
        assert row["exitCode"] == row["expectedExitCode"] == expected_cases[name]
        assert row["timedOut"] is False
        assert row["sourceUnchanged"] is True
        assert row["sourceSHA256"] == receipt["inputsSHA256"][f"fixtures/{name}.cherri"]
        for kind in ("stdout", "stderr"):
            assert sha((directory / "originals" / f"{name}.{kind}.original").read_bytes()) == row[kind + "SHA256"]
        artifact = directory / "fixtures" / f"{name}_unsigned.shortcut"
        if row["exitCode"] == 0:
            assert sha(artifact.read_bytes()) == row["unsignedSHA256"]
            assert artifact.stat().st_size == row["unsignedBytes"]
        else:
            assert not artifact.exists() and "unsignedSHA256" not in row
        assert row["command"][2:] == ["--no-ansi", "--skip-sign"]
    for name, error in [("reject-extra-mode", "Too many arguments"),
                        ("reject-structured-notes", "Invalid value")]:
        assert error in (directory / "originals" / f"{name}.stdout.original").read_text()
    raw = (directory / "fixtures/acceptance_unsigned.shortcut").read_bytes()
    actual = plistlib.loads(raw)
    baseline = plistlib.loads((directory / "fixtures/original-event-notes_unsigned.shortcut").read_bytes())
    actions = actual["WFWorkflowActions"]
    assert [action["WFWorkflowActionParameters"].get("CustomOutputName") for action in actions] == NAMES
    identities = {name: actions[i]["WFWorkflowActionParameters"]["UUID"] for i, name in enumerate(NAMES)}
    assert len({str(uuid.UUID(value)) for value in identities.values()}) == 15
    expected = {key: deepcopy(value) for key, value in baseline.items() if key != "WFWorkflowActions"}
    expected["WFWorkflowActions"] = expected_actions(identities)
    assert strict(actual) == strict(expected), "Complete original-Pure graph/header/type comparison failed"
    checked = gate.verify_bytes(raw)
    assert checked["checkedSetterCount"] == 12 and checked["totalActionCount"] == 15
    wrong = baseline["WFWorkflowActions"][1]["WFWorkflowActionParameters"]
    assert wrong["WFContentItemPropertyName"] == "Notes"
    assert wrong["WFCalendarEventContentItemStartDate"] == "Remove"
    assert "WFCalendarEventContentItemNotes" not in wrong
    for workflow in [baseline, plistlib.loads((directory / "fixtures/shortcut-input_unsigned.shortcut").read_bytes())]:
        try:
            gate.verify(workflow)
        except gate.WireError:
            pass
        else:
            raise AssertionError("Original unsupported wire must fail closed")
    return actual, {"status": "PASS_ORIGINAL_PURE_GRAPH_AND_BOUNDARIES",
                    "originalReceiptSHA256": sha(receipt_data), "unsignedSHA256": sha(raw),
                    "totalActions": 15, "notesSetters": 12, "allParametersAndTypesCompared": True,
                    "baselineHeaderCompared": True, "compilerBuilds": 0, "signingCalls": 0,
                    "nativeRuntimeCredit": False, "physicalIPadOSCredit": False}


class NotesWireTests(unittest.TestCase):
    original_workflow = None

    @classmethod
    def setUpClass(cls):
        identities = {name: str(uuid.uuid5(uuid.NAMESPACE_URL, "synthetic-notes-control:" + name)) for name in NAMES}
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
        self.assertEqual(sha((HERE / "notes_setters.cherri").read_bytes()), self.manifest["module"]["sha256"])
        self.assertEqual(sha(gate.SHARED_PATH.read_bytes()), self.manifest["sharedVerifier"]["sha256"])

    def test_native_parameter_classes_defaults_and_roundtrips_support_bounded_profiles(self):
        data = json.loads((NATIVE / "parameter-encodings.json").read_text())
        roundtrips = json.loads((NATIVE / "encoding-roundtrips.json").read_text())["results"]
        for identifier, key in gate.PROFILES.items():
            params = {item["key"]: item for item in data["actionParameters"][identifier]}
            for name, cls in [(key, "WFVariableStringParameterState"), ("WFInput", "WFVariableParameterState"),
                              ("Mode", "WFStringSubstitutableState"), ("WFContentItemPropertyName", "WFStringSubstitutableState")]:
                self.assertEqual(params[name]["singleStateClass"], cls)
            self.assertEqual(params["Mode"]["default"], "Set")
            if identifier.endswith("calendarevents"):
                self.assertIs(params["ValueLabel"]["default"], True)
            else:
                self.assertNotIn("ValueLabel", params)
        for cls, forms in {"WFVariableParameterState": ["attachment(output)"],
                           "WFVariableStringParameterState": ["string", "tokenString"],
                           "WFStringSubstitutableState": ["string"]}.items():
            for form in forms:
                self.assertEqual(roundtrips[cls][form], "roundtrip")

    def test_twelve_notes_calls_keep_real_count_values_and_distinct_identity(self):
        result = gate.verify(self.workflow)
        self.assertEqual(result["totalActionCount"], 15)
        self.assertEqual(result["checkedSetterCount"], 12)
        self.assertEqual(result["uniqueProducerUUIDs"], 15)
        self.assertFalse(result["nativeRuntimeCredit"])
        self.assertFalse(result["otherActionParametersVerified"])
        for start, key in [(3, "WFCalendarEventContentItemNotes"), (9, "WFReminderContentItemNotes")]:
            values = [self.workflow["WFWorkflowActions"][i]["WFWorkflowActionParameters"][key] for i in range(start, start + 3)]
            self.assertEqual(values, ["Remove", "", "first\nsecond"])

    def test_property_mode_wrong_key_and_value_label_cannot_change_silently(self):
        changes = [{"Mode": "Remove"}, {"WFContentItemPropertyName": "Title"},
                   {"WFCalendarEventContentItemStartDate": "Remove"}, {"WFCalendarEventContentItemTitle": "Remove"},
                   {"RemoveSpecifiedValue": "Remove"}, {"ValueLabel": 1}]
        for change in changes:
            with self.subTest(change=change):
                self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].update(change))
        self.rejects(lambda a: a[9]["WFWorkflowActionParameters"].update(ValueLabel=True))

    def test_non_text_notes_shapes_are_rejected(self):
        values = [True, 1, 1.0, [], {}, {"Value": {}, "WFSerializationType": "WFDictionaryFieldValue"},
                  deepcopy(self.workflow["WFWorkflowActions"][3]["WFWorkflowActionParameters"]["WFInput"])]
        for value in values:
            with self.subTest(value=value):
                self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].update(WFCalendarEventContentItemNotes=value), "E_TITLE_SHAPE")

    def test_repeated_tokens_require_exact_utf16_offsets_and_all_attachments(self):
        for key in ["{7, 1}", "{8, 2}", "{08, 1}", "{8,1}", "{99, 1}"]:
            def mutate(actions):
                ranges = actions[7]["WFWorkflowActionParameters"]["WFCalendarEventContentItemNotes"]["Value"]["attachmentsByRange"]
                ranges[key] = ranges.pop("{8, 1}")
            with self.subTest(key=key):
                self.rejects(mutate, "E_TITLE_RANGE")
        self.rejects(lambda a: a[7]["WFWorkflowActionParameters"]["WFCalendarEventContentItemNotes"]["Value"]["attachmentsByRange"].pop("{12, 1}"), "E_TITLE_RANGE")

    def test_duplicate_or_forward_uuid_reference_is_rejected(self):
        self.rejects(lambda a: a[4]["WFWorkflowActionParameters"].update(UUID=a[3]["WFWorkflowActionParameters"]["UUID"].upper()), "E_DUPLICATE_UUID")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(OutputUUID=a[4]["WFWorkflowActionParameters"]["UUID"], OutputName="eventEmpty"), "E_REFERENCE_ORDER")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(OutputUUID="not-a-uuid"), "E_UUID")

    def test_missing_or_fabricated_producer_name_is_rejected(self):
        self.rejects(lambda a: a[0]["WFWorkflowActionParameters"].pop("CustomOutputName"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(OutputName="fabricated"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[0]["WFWorkflowActionParameters"].pop("UUID"), "E_REFERENCE_ORDER")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].pop("UUID"), "E_OUTPUT_NAME")

    def test_unsupported_global_mutable_and_aggrandized_forms_reject_directly(self):
        for reference in [{"Type": "ExtensionInput"}, {"Type": "Variable", "VariableName": "notes"},
                          {"Type": "ActionOutput", "OutputName": "notes", "OutputUUID": str(uuid.uuid4()), "Aggrandizements": []}]:
            with self.subTest(reference=reference):
                with self.assertRaisesRegex(gate.WireError, "E_REFERENCE"):
                    gate.shared.reference(reference, 3, {})

    def test_cli_reads_original_bytes_without_modification(self):
        raw = plistlib.dumps(self.workflow, sort_keys=False)
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "synthetic.shortcut"
            path.write_bytes(raw)
            result = subprocess.run([sys.executable, "-B", str(HERE / "verify_notes_setters.py"), str(path)], capture_output=True)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(json.loads(result.stdout)["inputSHA256"], sha(raw))
            self.assertEqual(path.read_bytes(), raw)

    def test_runner_timeout_keeps_partial_stdout_stderr_and_distinct_failure(self):
        with tempfile.TemporaryDirectory() as directory:
            command = [sys.executable, "-u", "-c",
                       "import sys,time; print('synthetic partial stdout'); print('synthetic partial stderr', file=sys.stderr); time.sleep(10)"]
            code, stdout, stderr, timed_out = runner.capture_command(command, directory, timeout=0.25)
            self.assertEqual(code, 124)
            self.assertTrue(timed_out)
            self.assertEqual(stdout, b"synthetic partial stdout\n")
            self.assertEqual(stderr, b"synthetic partial stderr\n")

    def test_runner_postflight_failure_remains_recordable(self):
        with tempfile.TemporaryDirectory() as directory:
            missing = Path(directory) / "missing"
            values, errors = runner.postflight(missing, missing / "binary", missing / "driver", {}, missing / "output")
            self.assertIsNone(values["source"])
            self.assertIsNone(values["protected"])
            self.assertIsNone(values["binarySHA256"])
            self.assertIsNone(values["driver"])
            self.assertEqual({row["check"] for row in errors}, {"source", "protected", "binarySHA256", "binaryIdentity", "driver"})
            self.assertEqual(json.loads(json.dumps({"postflightErrors": errors}))["postflightErrors"], errors)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--originals", type=Path)
    args = parser.parse_args()
    original = None
    if args.originals:
        NotesWireTests.original_workflow, original = verify_originals(args.originals)
    result = unittest.TextTestRunner(verbosity=2).run(unittest.defaultTestLoader.loadTestsFromTestCase(NotesWireTests))
    print(json.dumps({"status": "PASS" if result.wasSuccessful() else "FAIL", "tests": result.testsRun,
                      "failures": len(result.failures), "errors": len(result.errors), "skips": len(result.skipped),
                      "inputMode": "ORIGINAL_PURE_ARTIFACT" if args.originals else "SYNTHETIC_COMPONENT_CONTROL",
                      "originalComparison": original, "nativeRuntimeCredit": False}, sort_keys=True))
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    raise SystemExit(main())
