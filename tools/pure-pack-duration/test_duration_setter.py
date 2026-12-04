"""Native quantity probes plus a complete original-Pure artifact comparison.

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
import verify_duration_setter as gate


HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
NATIVE = ROOT / "docs/apple-runtime/macos-27"
NAMES = ["event", "minutes", "zero", "literalZero", "literalFifteen",
         "repeatedFifteen", "dynamicMinutes", "dynamicZero", "chained"]


def sha(data):
    return hashlib.sha256(data).hexdigest()


def strict(value):
    # Distinguish true, 1, 1.0 and "1"; reject non-JSON numeric values.
    return json.dumps(value, sort_keys=True, ensure_ascii=True, allow_nan=False)


def native_input(name, identities):
    probes = json.loads((NATIVE / "encoding-table.json").read_text())
    result = deepcopy(probes["stateClasses"]["WFVariableParameterState"]["variable:ActionOutput"])
    result["Value"].update(OutputName=name, OutputUUID=identities[name])
    return result


def native_quantity(magnitude, identities, dynamic=False):
    metadata = json.loads((NATIVE / "parameter-encodings.json").read_text())
    if dynamic:
        probes = json.loads((NATIVE / "encoding-table.json").read_text())
        result = deepcopy(probes["stateClasses"]["WFQuantityParameterState"]["variable:ActionOutput"])
        result["Value"]["Magnitude"].update(OutputName=magnitude, OutputUUID=identities[magnitude])
        calendar = metadata["actionParameters"]["is.workflow.actions.setters.calendarevents"]
        default = next(p["default"] for p in calendar if p["key"] == "WFCalendarEventContentItemDuration")
        result["Value"]["Unit"] = default["Value"]["Unit"]
        # The bare reference probe and Calendar unit default are separate
        # observations. The original encoder joins them; this is not an export
        # of an executed Calendar action with this exact combined argument.
        return result
    timer = metadata["actionParameters"]["com.apple.UniversalAccess.UASettingsShortcuts.UASetBackgroundSoundsTimerIntent"]
    result = deepcopy(next(p["default"] for p in timer if p["key"] == "duration"))
    result["Value"]["Magnitude"] = magnitude
    # This literal envelope is a native default of the same parameter class,
    # not a Calendar runtime result or a claimed Calendar magnitude default.
    return result


def expected_actions(identities):
    # Independent authored graph; production profiles/module do not decide
    # expected names, order, count, properties, keys, values or scalar types.
    actions = []
    for name, identifier, key, value in [
        ("event", "is.workflow.actions.gettext", "WFTextActionText", "public synthetic event placeholder"),
        ("minutes", "is.workflow.actions.number", "WFNumberActionNumber", 15),
        ("zero", "is.workflow.actions.number", "WFNumberActionNumber", 0),
    ]:
        actions.append({"WFWorkflowActionIdentifier": identifier,
                        "WFWorkflowActionParameters": {"UUID": identities[name], "CustomOutputName": name, key: value}})
    for name, magnitude, dynamic, producer in [
        ("literalZero", "0", False, "event"),
        ("literalFifteen", "15", False, "event"),
        ("repeatedFifteen", "15", False, "event"),
        ("dynamicMinutes", "minutes", True, "event"),
        ("dynamicZero", "zero", True, "event"),
        ("chained", "120", False, "literalFifteen"),
    ]:
        params = {"UUID": identities[name], "CustomOutputName": name,
                  "WFInput": native_input(producer, identities),
                  "WFContentItemPropertyName": "Duration", "Mode": "Set", "ValueLabel": True,
                  "WFCalendarEventContentItemDuration": native_quantity(magnitude, identities, dynamic)}
        actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.setters.calendarevents",
                        "WFWorkflowActionParameters": params})
    return actions


def compare_graph(actual, baseline):
    actions = actual["WFWorkflowActions"]
    assert [a["WFWorkflowActionParameters"].get("CustomOutputName") for a in actions] == NAMES
    identities = {name: actions[i]["WFWorkflowActionParameters"]["UUID"] for i, name in enumerate(NAMES)}
    assert len({str(uuid.UUID(value)) for value in identities.values()}) == 9
    expected = {key: deepcopy(value) for key, value in baseline.items() if key != "WFWorkflowActions"}
    expected["WFWorkflowActions"] = expected_actions(identities)
    assert strict(actual) == strict(expected), "Complete original-Pure graph/header/type comparison failed"


EXPECTED_CASES = {"acceptance": 0, "original-event-duration": 0, "reject-unit": 0,
                  "reject-direct-number": 1, "reject-dictionary": 1, "shortcut-input": 0}
INITIAL_FAILED_RECEIPT_SHA256 = "0898b72a0288782823383051ffd6bff12394cf46c6db26f4ca862bf0e7223bc7"
INITIAL_DRIVER_SHA256 = "f154ddbe91b3fe984282e4e94319bae5ae43bc0ce35ae2dad8164a588fe9b1e1"


def verify_receipt(directory, names, initial_failure=False):
    raw_receipt = (directory / "originals/result.original.json").read_bytes()
    receipt = json.loads(raw_receipt)
    if initial_failure:
        # Preserve the actual first attempt as FAIL. It compiled these three
        # fixtures once and stopped because sec was unexpectedly accepted.
        assert sha(raw_receipt) == INITIAL_FAILED_RECEIPT_SHA256
        assert receipt["schema"] == "pure-duration-original-compile/1"
        assert receipt["status"] == "FAIL"
        assert receipt["error"] == "ValueError: Unexpected compiler exit for reject-unit"
        assert receipt["driverSHA256"] == INITIAL_DRIVER_SHA256
        assert names == list(EXPECTED_CASES)[:3]
    else:
        assert receipt["schema"] == "pure-duration-original-compile/2"
        assert receipt["status"] == "EXECUTED_ORIGINAL_PURE_BATCH" and receipt["error"] is None
        assert receipt["driverSHA256"] == sha((HERE / "run_original_pure.py").read_bytes())
        assert receipt["selectedCases"] == names
        assert receipt["completeExpectedBatch"] is (names == list(EXPECTED_CASES))
    assert receipt["binarySHA256"] == receipt["binarySHA256After"] == runner.common.BINARY_SHA256
    assert receipt["sourceStateBefore"] == receipt["sourceStateAfter"] == {
        "head": "bcc0095754e2cc0baaeb4d93dae172b8153b4716", "status": ""}
    assert receipt["architecture"] in {"aarch64", "arm64"} and receipt["uid"] == 1002
    assert receipt["protectedFilesCount"] == 43
    assert receipt["protectedFilesUnchanged"] is True and receipt["postflightErrors"] == []
    assert receipt["sharedRunnerUnchanged"] is True
    assert receipt["sharedRunnerSHA256"] == sha(runner.SHARED_PATH.read_bytes()) == runner.SHARED_SHA256
    assert sha((directory / "originals/shared-runner.original.py").read_bytes()) == runner.SHARED_SHA256
    assert receipt["compilerBuilds"] == receipt["signingCalls"] == receipt["nativeExecutions"] == 0
    assert [row["name"] for row in receipt["steps"]] == names
    expected_inputs = {"duration_setter.cherri", *[f"fixtures/{name}.cherri" for name in EXPECTED_CASES]}
    assert set(receipt["inputsSHA256"]) == expected_inputs
    for name, expected in receipt["inputsSHA256"].items():
        assert sha((directory / name).read_bytes()) == sha((HERE / name).read_bytes()) == expected
    for row in receipt["steps"]:
        name = row["name"]
        assert row["exitCode"] == EXPECTED_CASES[name]
        expected_before_observation = 1 if initial_failure and name == "reject-unit" else EXPECTED_CASES[name]
        assert row["expectedExitCode"] == expected_before_observation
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
            assert "Invalid value" in (directory / "originals" / f"{name}.stdout.original").read_text()
    for name in set(EXPECTED_CASES) - set(names):
        assert not (directory / "fixtures" / f"{name}_unsigned.shortcut").exists()
        assert not (directory / "originals" / f"{name}.stdout.original").exists()
        assert not (directory / "originals" / f"{name}.stderr.original").exists()
    return {"status": receipt["status"], "receiptSHA256": sha(raw_receipt),
            "caseNames": names, "exitCodes": [r["exitCode"] for r in receipt["steps"]],
            "initialFailedChronologyRetained": initial_failure}


def verify_originals(directory, continuation=None):
    if continuation is None:
        batches = [verify_receipt(directory, list(EXPECTED_CASES))]
        locations = {name: directory for name in EXPECTED_CASES}
    else:
        batches = [verify_receipt(directory, list(EXPECTED_CASES)[:3], initial_failure=True),
                   verify_receipt(continuation, list(EXPECTED_CASES)[3:])]
        locations = {name: directory if i < 3 else continuation for i, name in enumerate(EXPECTED_CASES)}
    assert [name for batch in batches for name in batch["caseNames"]] == list(EXPECTED_CASES)
    assert len({name for batch in batches for name in batch["caseNames"]}) == 6
    raw = (directory / "fixtures/acceptance_unsigned.shortcut").read_bytes()
    actual = plistlib.loads(raw)
    baseline = plistlib.loads((directory / "fixtures/original-event-duration_unsigned.shortcut").read_bytes())
    compare_graph(actual, baseline)
    result = gate.verify_bytes(raw)
    assert (result["checkedSetterCount"], result["totalActionCount"], result["literalQuantityCount"],
            result["referencedMagnitudeCount"]) == (6, 9, 4, 2)
    wrong = baseline["WFWorkflowActions"][1]["WFWorkflowActionParameters"]
    assert wrong["WFContentItemPropertyName"] == "Duration"
    assert wrong["WFCalendarEventContentItemStartDate"] == "15"
    assert "WFCalendarEventContentItemDuration" not in wrong
    unit = plistlib.loads((directory / "fixtures/reject-unit_unsigned.shortcut").read_bytes())
    observed_unit = unit["WFWorkflowActions"][1]["WFWorkflowActionParameters"]["WFCalendarEventContentItemDuration"]
    assert strict(observed_unit) == strict({"Value": {"Magnitude": "15", "Unit": "sec"}, "WFSerializationType": "WFQuantityFieldValue"})
    try:
        gate.verify(unit)
    except gate.WireError as error:
        assert str(error) == "E_DURATION_UNIT at action index 1"
    else:
        raise AssertionError("Original compiler acceptance must not bypass the unchanged minute wire contract")
    for workflow in [baseline, plistlib.loads((locations["shortcut-input"] / "fixtures/shortcut-input_unsigned.shortcut").read_bytes())]:
        try:
            gate.verify(workflow)
        except gate.WireError:
            pass
        else:
            raise AssertionError("Unsupported original output must fail closed")
    return actual, {"status": "PASS_ORIGINAL_PURE_GRAPH_AND_BOUNDARIES",
                    "originalBatches": batches, "originalCompilerInvocations": 6,
                    "uniqueCompilerCases": 6, "unsignedSHA256": sha(raw),
                    "totalActions": 9, "durationSetterCalls": 6, "literalQuantities": 4,
                    "referencedMagnitudes": 2, "allParametersAndTypesCompared": True,
                    "baselineHeaderCompared": True, "quantityEvaluationVerified": False,
                    "outOfContractUnitCompiledThenRejectedByGate": "E_DURATION_UNIT at action index 1",
                    "nativeRuntimeCredit": False, "physicalIPadOSCredit": False}


class DurationWireTests(unittest.TestCase):
    original_workflow = None

    @classmethod
    def setUpClass(cls):
        identities = {name: str(uuid.uuid5(uuid.NAMESPACE_URL, "synthetic-duration-control:" + name)) for name in NAMES}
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
        self.assertEqual(sha((HERE / "duration_setter.cherri").read_bytes()), self.manifest["module"]["sha256"])
        self.assertEqual(sha(gate.SHARED_PATH.read_bytes()), self.manifest["sharedVerifier"]["sha256"])
        self.assertEqual(sha(runner.SHARED_PATH.read_bytes()), self.manifest["sharedRunner"]["sha256"])

    def test_native_class_unit_and_separate_magnitude_probes_are_exact(self):
        data = json.loads((NATIVE / "parameter-encodings.json").read_text())
        params = {p["key"]: p for p in data["actionParameters"]["is.workflow.actions.setters.calendarevents"]}
        quantity = params["WFCalendarEventContentItemDuration"]
        self.assertEqual(quantity["class"], "WFDurationQuantityFieldParameter")
        self.assertEqual(quantity["singleStateClass"], "WFQuantityParameterState")
        self.assertEqual(quantity["default"], {"Value": {"Unit": "min"}, "WFSerializationType": "WFQuantityFieldValue"})
        self.assertEqual(params["Mode"]["default"], "Set")
        self.assertIs(params["ValueLabel"]["default"], True)
        self.assertEqual(params["WFInput"]["singleStateClass"], "WFVariableParameterState")
        other = data["actionParameters"]["com.apple.UniversalAccess.UASettingsShortcuts.UASetBackgroundSoundsTimerIntent"]
        other = next(p for p in other if p["key"] == "duration")
        self.assertEqual(other["class"], quantity["class"])
        self.assertEqual(other["default"], {"Value": {"Magnitude": "15", "Unit": "min"}, "WFSerializationType": "WFQuantityFieldValue"})
        probes = json.loads((NATIVE / "encoding-table.json").read_text())["stateClasses"]
        output = probes["WFQuantityParameterState"]["variable:ActionOutput"]
        self.assertEqual(set(output["Value"]), {"Magnitude"})
        self.assertEqual(output["Value"]["Magnitude"], probes["WFVariableParameterState"]["variable:ActionOutput"]["Value"])
        roundtrips = json.loads((NATIVE / "encoding-roundtrips.json").read_text())["results"]["WFQuantityParameterState"]
        for form in ["attachment(output)", "attachment(variable)", "tokenString"]:
            self.assertEqual(roundtrips[form], 'accepted, reserialized as {"Value":{},"WFSerializationType":"WFQuantityFieldValue"}')
        for form in ["string", "number", "bool", "wrappedSubject"]:
            self.assertEqual(roundtrips[form], "rejected")

    def test_complete_nine_action_graph_preserves_four_literals_two_refs_and_chain(self):
        compare_graph(self.workflow, self.workflow)
        result = gate.verify(self.workflow)
        self.assertEqual((result["totalActionCount"], result["checkedSetterCount"],
                          result["literalQuantityCount"], result["referencedMagnitudeCount"]), (9, 6, 4, 2))
        self.assertFalse(result["quantityEvaluationVerified"])
        params = [a["WFWorkflowActionParameters"] for a in self.workflow["WFWorkflowActions"]]
        self.assertEqual(params[4]["WFCalendarEventContentItemDuration"], params[5]["WFCalendarEventContentItemDuration"])
        self.assertNotEqual(params[4]["UUID"], params[5]["UUID"])
        for index, producer in [(6, 1), (7, 2)]:
            magnitude = params[index]["WFCalendarEventContentItemDuration"]["Value"]["Magnitude"]
            self.assertEqual(magnitude["OutputUUID"], params[producer]["UUID"])
            self.assertEqual(magnitude["OutputName"], params[producer]["CustomOutputName"])
        self.assertEqual(params[8]["WFInput"]["Value"]["OutputUUID"], params[4]["UUID"])

    def test_quantity_envelope_and_minute_contract_cannot_change(self):
        for value in ["15", 15, True, None, [], {}, {"Magnitude": "15", "Unit": "min"},
                      {"Value": {"Magnitude": "15", "Unit": "min"}, "WFSerializationType": "WFDictionaryFieldValue"}]:
            with self.subTest(value=value):
                self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].update(WFCalendarEventContentItemDuration=value), "E_DURATION_ENVELOPE")
        for unit in ["sec", "hr", "minutes", "", None, 1, True, {"Type": "Variable"}]:
            with self.subTest(unit=unit):
                self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFCalendarEventContentItemDuration"]["Value"].update(Unit=unit), "E_DURATION_UNIT")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFCalendarEventContentItemDuration"]["Value"].pop("Magnitude"), "E_DURATION_FIELDS")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFCalendarEventContentItemDuration"]["Value"].update(extra=True), "E_DURATION_FIELDS")

    def test_magnitude_types_and_literal_contract_are_not_coerced(self):
        for magnitude in [0, 15, 15.0, True, False, None, [], {}, float("nan"), "", "-1", "+15", "015", "15.0", "1e2", " 15", "１５"]:
            with self.subTest(magnitude=magnitude):
                self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFCalendarEventContentItemDuration"]["Value"].update(Magnitude=magnitude))

    def test_wrapped_and_unproven_dynamic_magnitudes_fail_closed(self):
        native = deepcopy(self.workflow["WFWorkflowActions"][6]["WFWorkflowActionParameters"]["WFCalendarEventContentItemDuration"]["Value"]["Magnitude"])
        for value in [{"Value": native, "WFSerializationType": "WFTextTokenAttachment"},
                      {"Value": {"string": "\ufffc", "attachmentsByRange": {"{0, 1}": native}}, "WFSerializationType": "WFTextTokenString"},
                      {"Type": "ExtensionInput"}, {"Type": "Variable", "VariableName": "minutes"},
                      {**native, "Aggrandizements": []}]:
            with self.subTest(value=value):
                self.rejects(lambda a: a[6]["WFWorkflowActionParameters"]["WFCalendarEventContentItemDuration"]["Value"].update(Magnitude=value), "E_REFERENCE")
        self.rejects(lambda a: a[1]["WFWorkflowActionParameters"].pop("CustomOutputName"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[6]["WFWorkflowActionParameters"]["WFCalendarEventContentItemDuration"]["Value"]["Magnitude"].update(OutputName="fabricated"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[6]["WFWorkflowActionParameters"]["WFCalendarEventContentItemDuration"]["Value"]["Magnitude"].update(OutputUUID=a[7]["WFWorkflowActionParameters"]["UUID"], OutputName="dynamicZero"), "E_REFERENCE_ORDER")

    def test_fixed_dispatch_and_every_identity_remain_guarded(self):
        for change in [{"WFCalendarEventContentItemStartDate": "15"}, {"Mode": "Remove"},
                       {"WFContentItemPropertyName": "Start Date"}, {"RemoveSpecifiedValue": True}, {"ValueLabel": 1}]:
            with self.subTest(change=change):
                self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].update(change))
        self.rejects(lambda a: a[5]["WFWorkflowActionParameters"].update(UUID=a[4]["WFWorkflowActionParameters"]["UUID"].upper()), "E_DUPLICATE_UUID")
        self.rejects(lambda a: a[0]["WFWorkflowActionParameters"].pop("CustomOutputName"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[8]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(OutputUUID=a[8]["WFWorkflowActionParameters"]["UUID"], OutputName="chained"), "E_REFERENCE_ORDER")

    def test_whole_graph_compares_original_producers_headers_and_scalar_types(self):
        for index, key, value in [(1, "WFNumberActionNumber", "15"), (1, "WFNumberActionNumber", 15.0),
                                  (1, "WFNumberActionNumber", True), (2, "WFNumberActionNumber", "0"),
                                  (2, "WFNumberActionNumber", 0.0), (2, "WFNumberActionNumber", False),
                                  (0, "WFTextActionText", "changed unrelated placeholder"), (3, "ValueLabel", 1)]:
            changed = deepcopy(self.workflow)
            changed["WFWorkflowActions"][index]["WFWorkflowActionParameters"][key] = value
            with self.subTest(index=index, key=key), self.assertRaises(AssertionError):
                compare_graph(changed, self.workflow)
        changed = deepcopy(self.workflow)
        changed["unexpectedHeader"] = True
        with self.assertRaises(AssertionError):
            compare_graph(changed, self.workflow)

    def test_cli_preserves_exact_bytes_counts_every_action_and_rejects_missing_profile(self):
        raw = plistlib.dumps(self.workflow, sort_keys=False)
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "synthetic.shortcut"
            path.write_bytes(raw)
            result = subprocess.run([sys.executable, "-B", str(HERE / "verify_duration_setter.py"), str(path)], capture_output=True)
            self.assertEqual(result.returncode, 0, result.stderr)
            report = json.loads(result.stdout)
            self.assertEqual(report["inputSHA256"], sha(raw))
            self.assertEqual(report["totalActionCount"], 9)
            self.assertFalse(report["otherActionParametersVerified"])
            self.assertFalse(report["quantityEvaluationVerified"])
            self.assertEqual(path.read_bytes(), raw)
        with self.assertRaisesRegex(gate.WireError, "E_NO_DURATION_SETTER"):
            gate.verify({"WFWorkflowActions": []})


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--originals", type=Path)
    parser.add_argument("--continuation", type=Path,
                        help="Only the three unstarted cases after the pinned initial failed attempt")
    args = parser.parse_args()
    if args.continuation and not args.originals:
        parser.error("--continuation requires the preserved initial --originals directory")
    original = None
    if args.originals:
        DurationWireTests.original_workflow, original = verify_originals(args.originals, args.continuation)
    result = unittest.TextTestRunner(verbosity=2).run(unittest.defaultTestLoader.loadTestsFromTestCase(DurationWireTests))
    print(json.dumps({"status": "PASS" if result.wasSuccessful() else "FAIL", "tests": result.testsRun,
                      "failures": len(result.failures), "errors": len(result.errors), "skips": len(result.skipped),
                      "inputMode": "ORIGINAL_PURE_ARTIFACT" if args.originals else "SYNTHETIC_COMPONENT_CONTROL",
                      "originalComparison": original, "nativeRuntimeCredit": False}, sort_keys=True))
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    raise SystemExit(main())
