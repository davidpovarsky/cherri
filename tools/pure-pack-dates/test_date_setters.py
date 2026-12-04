"""Native Date-state controls plus whole-graph original-Pure qualification.

Default mode is synthetic. --originals reads the one retained original-binary
batch, binds every stream/input/output, and runs the same component identities
on its actual artifact. No compiler, native action or signing service is run.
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

import verify_date_setters as gate
import run_original_pure as runner


HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
NATIVE = ROOT / "docs/apple-runtime/macos-27"
SUFFIXES = ["Literal", "Empty", "RemoveText", "DynamicText", "DateOutput", "Interpolated", "Chained"]
NAMES = ["event", "reminder", "dateText", "nativeDate"] + [
    item + suffix for item in ("event", "reminder") for suffix in SUFFIXES]
DATE_TEXT = "2026-12-04T18:45:00+02:00"


def sha(data):
    return hashlib.sha256(data).hexdigest()


def strict(value):
    return json.dumps(value, sort_keys=True, ensure_ascii=True, allow_nan=False)


def native_reference(name, identities, state="WFVariableParameterState"):
    probes = json.loads((NATIVE / "encoding-table.json").read_text())
    result = deepcopy(probes["stateClasses"][state]["variable:ActionOutput"])
    value = result["Value"]
    if state == "WFDateFieldParameterState":
        value = value["attachmentsByRange"]["{0, 1}"]
    value.update(OutputName=name, OutputUUID=identities[name])
    return result


def expected_actions(identities):
    # Independent of the module/verifier. Expected literals/order come from the
    # authored fixture; envelopes come from original retained native probes.
    actions = []
    for name, value in [("event", "public synthetic event placeholder"),
                        ("reminder", "public synthetic reminder placeholder"), ("dateText", DATE_TEXT)]:
        actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                        "WFWorkflowActionParameters": {"UUID": identities[name], "CustomOutputName": name,
                                                       "WFTextActionText": value}})
    # This is the unchanged original calendar module's date() declaration.
    actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.date",
                    "WFWorkflowActionParameters": {"UUID": identities["nativeDate"],
                                                   "CustomOutputName": "nativeDate",
                                                   "WFDateActionMode": "Specified Date",
                                                   "WFDateActionDate": "December 4, 2026"}})
    for item, identifier, property_name, date_key in [
        ("event", "is.workflow.actions.setters.calendarevents", "End Date", "WFCalendarEventContentItemEndDate"),
        ("reminder", "is.workflow.actions.setters.reminders", "Due Date", "WFReminderContentItemDueDate"),
    ]:
        dynamic = native_reference("dateText", identities, "WFDateFieldParameterState")
        date_output = native_reference("nativeDate", identities, "WFDateFieldParameterState")
        interpolated = deepcopy(dynamic)
        attachment = interpolated["Value"]["attachmentsByRange"]["{0, 1}"]
        prefix, between = "🌸 שלום ", " / "
        first = len(prefix.encode("utf-16-le")) // 2
        second = first + 1 + len(between.encode("utf-16-le")) // 2
        assert (first, second) == (8, 12)
        interpolated["Value"] = {"string": prefix + "\ufffc" + between + "\ufffc",
                                 "attachmentsByRange": {f"{{{first}, 1}}": deepcopy(attachment),
                                                        f"{{{second}, 1}}": deepcopy(attachment)}}
        variants = [("Literal", DATE_TEXT, item), ("Empty", "", item), ("RemoveText", "Remove", item),
                    ("DynamicText", dynamic, item), ("DateOutput", date_output, item),
                    ("Interpolated", interpolated, item), ("Chained", "2026-12-05T10:00:00Z", item + "Literal")]
        for suffix, value, producer in variants:
            name = item + suffix
            params = {"UUID": identities[name], "CustomOutputName": name,
                      "WFInput": native_reference(producer, identities),
                      "WFContentItemPropertyName": property_name, "Mode": "Set", date_key: value}
            if item == "event":
                params["ValueLabel"] = True
            actions.append({"WFWorkflowActionIdentifier": identifier, "WFWorkflowActionParameters": params})
    return actions


def compare_graph(actual, baseline):
    actions = actual["WFWorkflowActions"]
    assert [action["WFWorkflowActionParameters"].get("CustomOutputName") for action in actions] == NAMES
    identities = {name: actions[i]["WFWorkflowActionParameters"]["UUID"] for i, name in enumerate(NAMES)}
    assert len({str(uuid.UUID(value)) for value in identities.values()}) == 18
    expected = {key: deepcopy(value) for key, value in baseline.items() if key != "WFWorkflowActions"}
    expected["WFWorkflowActions"] = expected_actions(identities)
    assert strict(actual) == strict(expected), "Complete original-Pure graph/header/type comparison failed"


def verify_originals(directory):
    raw_receipt = (directory / "originals/result.original.json").read_bytes()
    receipt = json.loads(raw_receipt)
    assert receipt["schema"] == "pure-dates-original-compile/1"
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
    expected_cases = {"acceptance": 0, "original-event-end-date": 0, "reject-extra-mode": 1,
                      "reject-structured-date": 1, "shortcut-input": 0}
    assert [row["name"] for row in receipt["steps"]] == list(expected_cases)
    expected_inputs = {"date_setters.cherri", *[f"fixtures/{name}.cherri" for name in expected_cases]}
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
    for name, expected_error in [("reject-extra-mode", "Too many arguments"),
                                 ("reject-structured-date", "Invalid value")]:
        assert expected_error in (directory / "originals" / f"{name}.stdout.original").read_text()
    raw = (directory / "fixtures/acceptance_unsigned.shortcut").read_bytes()
    actual = plistlib.loads(raw)
    baseline = plistlib.loads((directory / "fixtures/original-event-end-date_unsigned.shortcut").read_bytes())
    compare_graph(actual, baseline)
    result = gate.verify_bytes(raw)
    assert result["checkedSetterCount"] == 14 and result["totalActionCount"] == 18
    wrong = baseline["WFWorkflowActions"][1]["WFWorkflowActionParameters"]
    assert wrong["WFContentItemPropertyName"] == "End Date"
    assert wrong["WFCalendarEventContentItemStartDate"] == DATE_TEXT
    assert "WFCalendarEventContentItemEndDate" not in wrong
    for workflow in [baseline, plistlib.loads((directory / "fixtures/shortcut-input_unsigned.shortcut").read_bytes())]:
        try:
            gate.verify(workflow)
        except gate.WireError:
            pass
        else:
            raise AssertionError("Unproven original output must fail closed")
    return actual, {"status": "PASS_ORIGINAL_PURE_GRAPH_AND_BOUNDARIES",
                    "originalReceiptSHA256": sha(raw_receipt), "unsignedSHA256": sha(raw),
                    "totalActions": 18, "dateSetterCalls": 14, "originalDateProducerRetained": True,
                    "allParametersAndTypesCompared": True, "baselineHeaderCompared": True,
                    "dateParsingOrEvaluationVerified": False, "nativeRuntimeCredit": False,
                    "physicalIPadOSCredit": False}


class DateWireTests(unittest.TestCase):
    original_workflow = None

    @classmethod
    def setUpClass(cls):
        identities = {name: str(uuid.uuid5(uuid.NAMESPACE_URL, "synthetic-date-control:" + name)) for name in NAMES}
        cls.workflow = cls.original_workflow or {"WFWorkflowActions": expected_actions(identities)}
        cls.manifest = json.loads((HERE / "manifest.json").read_text())

    def rejects(self, mutate, code="E_"):
        workflow = deepcopy(self.workflow)
        mutate(workflow["WFWorkflowActions"])
        with self.assertRaisesRegex(gate.WireError, code):
            gate.verify(workflow)

    def test_native_sources_module_and_frozen_dependencies_match(self):
        for source in self.manifest["nativeEvidence"]["sources"]:
            self.assertEqual(sha((ROOT / source["path"]).read_bytes()), source["sha256"])
        self.assertEqual(sha((HERE / "date_setters.cherri").read_bytes()), self.manifest["module"]["sha256"])
        self.assertEqual(sha(gate.SHARED_PATH.read_bytes()), self.manifest["sharedVerifier"]["sha256"])
        self.assertEqual(sha(runner.SHARED_PATH.read_bytes()), self.manifest["sharedRunner"]["sha256"])

    def test_native_date_class_forms_and_defaults_are_not_inferred_from_title(self):
        data = json.loads((NATIVE / "parameter-encodings.json").read_text())
        probes = json.loads((NATIVE / "encoding-table.json").read_text())["stateClasses"]
        roundtrips = json.loads((NATIVE / "encoding-roundtrips.json").read_text())["results"]
        for identifier, (_, key) in gate.PROFILES.items():
            params = {row["key"]: row for row in data["actionParameters"][identifier]}
            self.assertEqual(params[key]["class"], "WFDateFieldParameter")
            self.assertEqual(params[key]["singleStateClass"], "WFDateFieldParameterState")
            self.assertIsNone(params[key]["default"])
            self.assertEqual(params["Mode"]["default"], "Set")
            self.assertEqual(params["WFInput"]["singleStateClass"], "WFVariableParameterState")
            if identifier.endswith("calendarevents"):
                self.assertIs(params["ValueLabel"]["default"], True)
            else:
                self.assertNotIn("ValueLabel", params)
        self.assertEqual(roundtrips["WFDateFieldParameterState"]["string"], "roundtrip")
        self.assertEqual(roundtrips["WFDateFieldParameterState"]["tokenString"], "roundtrip")
        for form in ["attachment(output)", "attachment(variable)", "number", "bool", "wrappedSubject"]:
            self.assertEqual(roundtrips["WFDateFieldParameterState"][form], "rejected")
        self.assertEqual(probes["WFDateFieldParameterState"]["variable:ActionOutput"],
                         probes["WFVariableStringParameterState"]["variable:ActionOutput"])

    def test_all_four_producers_and_fourteen_setters_preserve_every_value_and_type(self):
        compare_graph(self.workflow, self.workflow)
        checked = gate.verify(self.workflow)
        self.assertEqual((checked["totalActionCount"], checked["checkedSetterCount"]), (18, 14))
        self.assertFalse(checked["dateParsingOrEvaluationVerified"])
        actions = self.workflow["WFWorkflowActions"]
        date_uuid = actions[3]["WFWorkflowActionParameters"]["UUID"]
        self.assertEqual(actions[3]["WFWorkflowActionIdentifier"], "is.workflow.actions.date")
        for start, key in [(4, "WFCalendarEventContentItemEndDate"), (11, "WFReminderContentItemDueDate")]:
            params = [a["WFWorkflowActionParameters"] for a in actions[start:start + 7]]
            self.assertEqual([p[key] for p in params[:3]], [DATE_TEXT, "", "Remove"])
            self.assertTrue(all(p["Mode"] == "Set" for p in params))
            ref = params[4][key]["Value"]["attachmentsByRange"]["{0, 1}"]
            self.assertEqual(ref["OutputUUID"], date_uuid)
            self.assertEqual(ref["OutputName"], "nativeDate")
            self.assertEqual(params[6]["WFInput"]["Value"]["OutputUUID"], params[0]["UUID"])

    def test_direct_attachment_numbers_booleans_and_structured_dates_fail_closed(self):
        actions = self.workflow["WFWorkflowActions"]
        direct = deepcopy(actions[4]["WFWorkflowActionParameters"]["WFInput"])
        for value in [direct, 0, 1, 1.0, True, False, None, [], {}, {"date": DATE_TEXT},
                      {"Value": DATE_TEXT, "WFSerializationType": "WFDateFieldValue"}]:
            with self.subTest(value=value):
                self.rejects(lambda a: a[4]["WFWorkflowActionParameters"].update(WFCalendarEventContentItemEndDate=value), "E_TITLE_SHAPE")

    def test_wrong_keys_properties_modes_and_value_label_fail_closed(self):
        for change in [{"WFCalendarEventContentItemStartDate": DATE_TEXT}, {"Mode": "Remove"},
                       {"WFContentItemPropertyName": "Start Date"}, {"WFContentItemPropertyName": "Notes"},
                       {"RemoveSpecifiedValue": True}, {"ValueLabel": 1}]:
            with self.subTest(change=change):
                self.rejects(lambda a: a[4]["WFWorkflowActionParameters"].update(change))
        self.rejects(lambda a: a[11]["WFWorkflowActionParameters"].update(ValueLabel=True))
        self.rejects(lambda a: a[11]["WFWorkflowActionParameters"].update(WFContentItemPropertyName="End Date"))
        self.rejects(lambda a: a[4]["WFWorkflowActionParameters"].pop("WFCalendarEventContentItemEndDate"))

    def test_source_producer_identity_order_names_and_unproven_refs_remain_guarded(self):
        self.rejects(lambda a: a[5]["WFWorkflowActionParameters"].update(UUID=a[4]["WFWorkflowActionParameters"]["UUID"].upper()), "E_DUPLICATE_UUID")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].pop("CustomOutputName"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[8]["WFWorkflowActionParameters"]["WFCalendarEventContentItemEndDate"]["Value"]["attachmentsByRange"]["{0, 1}"].update(OutputUUID=a[9]["WFWorkflowActionParameters"]["UUID"], OutputName="eventInterpolated"), "E_REFERENCE_ORDER")
        for value in [{"Type": "ExtensionInput"}, {"Type": "Variable", "VariableName": "dateText"},
                      {"Type": "ActionOutput", "OutputUUID": str(uuid.uuid4()), "OutputName": "nativeDate", "Aggrandizements": []}]:
            with self.subTest(value=value), self.assertRaises(gate.WireError):
                gate.shared.reference(value, 8, {})

    def test_date_token_utf16_ranges_cannot_be_dropped_or_shifted(self):
        field = self.workflow["WFWorkflowActions"][9]["WFWorkflowActionParameters"]["WFCalendarEventContentItemEndDate"]
        self.assertEqual(set(field["Value"]["attachmentsByRange"]), {"{8, 1}", "{12, 1}"})
        self.rejects(lambda a: a[9]["WFWorkflowActionParameters"]["WFCalendarEventContentItemEndDate"]["Value"]["attachmentsByRange"].pop("{12, 1}"), "E_TITLE_RANGE")
        def shift(actions):
            ranges = actions[9]["WFWorkflowActionParameters"]["WFCalendarEventContentItemEndDate"]["Value"]["attachmentsByRange"]
            ranges["{7, 1}"] = ranges.pop("{8, 1}")
        self.rejects(shift, "E_TITLE_RANGE")

    def test_whole_graph_comparison_also_checks_original_date_producer_and_header(self):
        for index, key, value in [(3, "WFDateActionMode", "Current Date"), (3, "WFDateActionDate", 2026),
                                  (0, "WFTextActionText", "changed unrelated placeholder"), (4, "ValueLabel", 1)]:
            changed = deepcopy(self.workflow)
            changed["WFWorkflowActions"][index]["WFWorkflowActionParameters"][key] = value
            with self.subTest(index=index, key=key), self.assertRaises(AssertionError):
                compare_graph(changed, self.workflow)
        changed = deepcopy(self.workflow)
        changed["unexpectedHeader"] = True
        with self.assertRaises(AssertionError):
            compare_graph(changed, self.workflow)

    def test_cli_reads_exact_bytes_counts_every_action_and_rejects_missing_profiles(self):
        raw = plistlib.dumps(self.workflow, sort_keys=False)
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "synthetic.shortcut"
            path.write_bytes(raw)
            result = subprocess.run([sys.executable, "-B", str(HERE / "verify_date_setters.py"), str(path)], capture_output=True)
            self.assertEqual(result.returncode, 0, result.stderr)
            report = json.loads(result.stdout)
            self.assertEqual(report["inputSHA256"], sha(raw))
            self.assertEqual(report["totalActionCount"], 18)
            self.assertFalse(report["otherActionParametersVerified"])
            self.assertEqual(path.read_bytes(), raw)
        with self.assertRaisesRegex(gate.WireError, "E_NO_DATE_SETTER"):
            gate.verify({"WFWorkflowActions": []})


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--originals", type=Path)
    args = parser.parse_args()
    original = None
    if args.originals:
        DateWireTests.original_workflow, original = verify_originals(args.originals)
    result = unittest.TextTestRunner(verbosity=2).run(unittest.defaultTestLoader.loadTestsFromTestCase(DateWireTests))
    print(json.dumps({"status": "PASS" if result.wasSuccessful() else "FAIL", "tests": result.testsRun,
                      "failures": len(result.failures), "errors": len(result.errors), "skips": len(result.skipped),
                      "inputMode": "ORIGINAL_PURE_ARTIFACT" if args.originals else "SYNTHETIC_COMPONENT_CONTROL",
                      "originalComparison": original, "nativeRuntimeCredit": False}, sort_keys=True))
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    raise SystemExit(main())
