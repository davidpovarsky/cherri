#!/usr/bin/env python3
"""Compare retained original-Pure artifacts; never compile or execute a Shortcut."""
from __future__ import annotations

import argparse
from copy import deepcopy
import hashlib
import json
from pathlib import Path
import plistlib
import sys
import unittest
import uuid

import run_original_pure as runner
import verify_duration_units as gate

HERE = Path(__file__).resolve().parent
PRODUCERS = [("event", "gettext", "WFTextActionText", "public synthetic event placeholder"),
             ("seconds", "number", "WFNumberActionNumber", 30),
             ("minutes", "number", "WFNumberActionNumber", 0.5),
             ("hours", "number", "WFNumberActionNumber", 1.25),
             ("days", "number", "WFNumberActionNumber", 2.5),
             ("zero", "number", "WFNumberActionNumber", 0)]
SETTERS = [("literalSeconds", "30", "sec", False, "event"),
           ("literalMinutes", "0.5", "min", False, "event"),
           ("literalHours", "1.25", "hr", False, "event"),
           ("literalDays", "2.5", "days", False, "event"),
           ("literalZero", "0", "min", False, "event"),
           ("repeatedMinutes", "0.5", "min", False, "event"),
           ("legacyMinutes", "15", "min", False, "event"),
           ("dynamicSeconds", "seconds", "sec", True, "event"),
           ("dynamicMinutes", "minutes", "min", True, "event"),
           ("dynamicHours", "hours", "hr", True, "event"),
           ("dynamicDays", "days", "days", True, "event"),
           ("dynamicZero", "zero", "min", True, "event"),
           ("chainedHours", "2", "hr", False, "literalMinutes")]
NAMES = [p[0] for p in PRODUCERS] + [p[0] for p in SETTERS]


def sha(data):
    return hashlib.sha256(data).hexdigest()


def strict(value):
    # Python equality alone conflates bool/int/float; plist scalar types matter.
    if type(value) is dict:
        return ("dict", tuple((k, strict(v)) for k, v in sorted(value.items())))
    if type(value) is list:
        return ("list", tuple(strict(v) for v in value))
    return (type(value).__name__, value)


def expected_actions(identities):
    # This authored graph does not consult the production profile or module.
    def ref(name):
        return {"Type": "ActionOutput", "OutputUUID": identities[name], "OutputName": name}
    actions = [{"WFWorkflowActionIdentifier": "is.workflow.actions." + identifier,
                "WFWorkflowActionParameters": {"UUID": identities[name], "CustomOutputName": name, key: value}}
               for name, identifier, key, value in PRODUCERS]
    for name, magnitude, unit, dynamic, producer in SETTERS:
        params = {"UUID": identities[name], "CustomOutputName": name,
                  "WFInput": {"Value": ref(producer), "WFSerializationType": "WFTextTokenAttachment"},
                  "WFContentItemPropertyName": "Duration", "Mode": "Set", "ValueLabel": True,
                  "WFCalendarEventContentItemDuration": {"Value": {"Magnitude": ref(magnitude) if dynamic else magnitude,
                                                                   "Unit": unit},
                                                        "WFSerializationType": "WFQuantityFieldValue"}}
        actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.setters.calendarevents",
                        "WFWorkflowActionParameters": params})
    return actions


class DurationUnitsTests(unittest.TestCase):
    original_directory = None

    @classmethod
    def setUpClass(cls):
        if cls.original_directory is None:
            raise ValueError("Retained actual original-Pure output is required; no synthetic fallback")
        cls.root = cls.original_directory
        cls.raw = (cls.root / "fixtures/acceptance_unsigned.shortcut").read_bytes()
        cls.workflow = plistlib.loads(cls.raw)
        cls.actions = cls.workflow["WFWorkflowActions"]
        cls.identities = {p["CustomOutputName"]: p["UUID"] for a in cls.actions for p in [a["WFWorkflowActionParameters"]]}

    def test_complete_original_graph_header_scalar_types_and_identity(self):
        self.assertEqual([a["WFWorkflowActionParameters"].get("CustomOutputName") for a in self.actions], NAMES)
        self.assertEqual(len({str(uuid.UUID(v)) for v in self.identities.values()}), 19)
        baseline = plistlib.loads((self.root / "fixtures/original-header_unsigned.shortcut").read_bytes())
        expected = {k: deepcopy(v) for k, v in baseline.items() if k != "WFWorkflowActions"}
        expected["WFWorkflowActions"] = expected_actions(self.identities)
        self.assertEqual(strict(self.workflow), strict(expected))
        result = gate.verify_bytes(self.raw)
        self.assertEqual((result["totalActionCount"], result["checkedSetterCount"], result["integerLiteralCount"],
                          result["decimalLiteralCount"], result["referencedMagnitudeCount"], result["uniqueProducerUUIDs"]),
                         (19, 13, 4, 4, 5, 19))
        self.assertEqual(result["unitCounts"], {"sec": 2, "min": 6, "hr": 3, "days": 2})
        self.assertFalse(result["quantityEvaluationVerified"])
        self.assertFalse(result["nativeRuntimeCredit"])

    def test_observed_native_units_and_five_literal_parameter_states(self):
        definition = json.loads((HERE / "native-evidence/duration-unit-definition.json").read_text())
        self.assertIs(definition["isMissing"], False)
        self.assertEqual(definition["identifier"], "is.workflow.actions.setters.calendarevents")
        self.assertEqual(definition["actionClass"], "WFContentItemSetterAction")
        self.assertFalse(definition["runtimeExecuted"])
        parameter = definition["parameters"][0]
        self.assertEqual(parameter["key"], "WFCalendarEventContentItemDuration")
        self.assertEqual(parameter["class"], "WFDurationQuantityFieldParameter")
        self.assertEqual(parameter["stateClass"], "WFQuantityParameterState")
        self.assertEqual(parameter["possibleUnits"], ["sec", "min", "hr", "days"])
        native = json.loads((HERE / "native-evidence/duration-unit-wire.json").read_text())
        self.assertEqual([n["name"] for n in native], ["duration_sec_30", "duration_min_0.5", "duration_hr_1.25", "duration_days_2.5", "duration_min_0"])
        for index, observation in enumerate(native):
            with self.subTest(native=observation["name"]):
                params = {k: v for k, v in self.actions[index + 6]["WFWorkflowActionParameters"].items()
                          if k not in {"UUID", "CustomOutputName", "WFInput"}}
                self.assertEqual(set(observation["validity"]), set(params))
                self.assertTrue(all(value is True for value in observation["validity"].values()))
                self.assertEqual(strict(params), strict(observation["submitted"]))
                self.assertEqual(strict(params), strict(observation["serialized"]))

    def test_original_minute_contract_is_frozen_and_new_contract_is_separate(self):
        self.assertEqual(sha(gate.DURATION_PATH.read_bytes()), gate.DURATION_SHA256)
        old_module = HERE.parent / "pure-pack-duration/duration_setter.cherri"
        self.assertEqual(sha(old_module.read_bytes()), "90486d84f6625d43f3171c7b06d87f5395701cbbdb20b2231fbd6ae4d18ac7ba")
        self.assertEqual(sha(gate.shared.__file__ and Path(gate.shared.__file__).read_bytes()),
                         "a3a4625cabd9411dbbd30b553ac3ff5a843ffcce2c5aaefeac618e3f07c65c2e")
        with self.assertRaisesRegex(gate.WireError, "E_DURATION_UNIT"):
            gate.duration.verify(self.workflow)
        fractional = self.actions[7]["WFWorkflowActionParameters"]["WFCalendarEventContentItemDuration"]
        with self.assertRaisesRegex(gate.WireError, "E_DURATION_MAGNITUDE"):
            gate.duration.quantity_value(fractional, 7, {})
        legacy = self.actions[12]["WFWorkflowActionParameters"]["WFCalendarEventContentItemDuration"]
        self.assertEqual(gate.duration.quantity_value(legacy, 12, {}), "literal-integer-text")

    def test_actual_original_compiler_acceptance_does_not_bypass_wire_refusals(self):
        for case, error in [("reject-unit", "E_DURATION_UNIT"), ("reject-negative", "E_DURATION_MAGNITUDE")]:
            with self.subTest(case=case):
                data = (self.root / "fixtures" / (case + "_unsigned.shortcut")).read_bytes()
                with self.assertRaisesRegex(gate.WireError, error):
                    gate.verify_bytes(data)
        self.assertFalse((self.root / "fixtures/reject-direct-number_unsigned.shortcut").exists())
        text = (self.root / "originals/reject-direct-number.stdout.original").read_text()
        self.assertIn("Invalid value", text)

    def test_reject_changed_units_magnitudes_envelopes_and_fixed_dispatch(self):
        changes = [
            ("unknown-unit", lambda p: p[gate.VALUE_KEY]["Value"].update(Unit="day"), "E_DURATION_UNIT"),
            ("unit-case", lambda p: p[gate.VALUE_KEY]["Value"].update(Unit="HR"), "E_DURATION_UNIT"),
            ("numeric-unit", lambda p: p[gate.VALUE_KEY]["Value"].update(Unit=1), "E_DURATION_UNIT"),
            ("float-wire-magnitude", lambda p: p[gate.VALUE_KEY]["Value"].update(Magnitude=0.5), "E_REFERENCE"),
            ("negative", lambda p: p[gate.VALUE_KEY]["Value"].update(Magnitude="-1.25"), "E_DURATION_MAGNITUDE"),
            ("exponent", lambda p: p[gate.VALUE_KEY]["Value"].update(Magnitude="1e2"), "E_DURATION_MAGNITUDE"),
            ("nan", lambda p: p[gate.VALUE_KEY]["Value"].update(Magnitude="NaN"), "E_DURATION_MAGNITUDE"),
            ("infinity", lambda p: p[gate.VALUE_KEY]["Value"].update(Magnitude="Infinity"), "E_DURATION_MAGNITUDE"),
            ("leading-zero", lambda p: p[gate.VALUE_KEY]["Value"].update(Magnitude="01.5"), "E_DURATION_MAGNITUDE"),
            ("extra-quantity-field", lambda p: p[gate.VALUE_KEY]["Value"].update(Unknown=True), "E_DURATION_FIELDS"),
            ("wrong-envelope", lambda p: p[gate.VALUE_KEY].update(WFSerializationType="WFDictionaryFieldValue"), "E_DURATION_ENVELOPE"),
            ("extra-action-field", lambda p: p.update(Unknown=True), "E_SETTER_KEYS"),
            ("non-boolean-fixed-flag", lambda p: p.update(ValueLabel=1), "E_VALUE_LABEL"),
            ("remove-dispatch", lambda p: p.update(Mode="Remove"), "E_SETTER_DISPATCH"),
            ("other-property", lambda p: p.update(WFContentItemPropertyName="Title"), "E_SETTER_DISPATCH"),
        ]
        for name, change, error in changes:
            with self.subTest(boundary=name):
                workflow = deepcopy(self.workflow)
                change(workflow["WFWorkflowActions"][7]["WFWorkflowActionParameters"])
                with self.assertRaisesRegex(gate.WireError, error):
                    gate.verify(workflow)

    def test_reject_unproved_dynamic_identity_order_and_wrapped_carriers(self):
        def magnitude(workflow):
            return workflow["WFWorkflowActions"][14]["WFWorkflowActionParameters"][gate.VALUE_KEY]["Value"]
        changes = [
            ("forward-producer", lambda w: magnitude(w)["Magnitude"].update(OutputUUID=self.identities["chainedHours"], OutputName="chainedHours"), "E_REFERENCE_ORDER"),
            ("missing-producer", lambda w: magnitude(w)["Magnitude"].update(OutputUUID="00000000-0000-4000-8000-000000000000"), "E_REFERENCE_ORDER"),
            ("name-mismatch", lambda w: magnitude(w)["Magnitude"].update(OutputName="wrong"), "E_REFERENCE_NAME"),
            ("mutable-reference", lambda w: magnitude(w).update(Magnitude={"Type": "Variable", "VariableName": "minutes"}), "E_REFERENCE"),
            ("wrapped-reference", lambda w: magnitude(w).update(Magnitude={"Value": deepcopy(magnitude(w)["Magnitude"]), "WFSerializationType": "WFTextTokenAttachment"}), "E_REFERENCE"),
            ("aggrandized-reference", lambda w: magnitude(w)["Magnitude"].update(Aggrandizements=[]), "E_REFERENCE"),
            ("duplicate-producer", lambda w: w["WFWorkflowActions"][1]["WFWorkflowActionParameters"].update(UUID=self.identities["minutes"]), "E_DUPLICATE_UUID"),
            ("unnamed-producer", lambda w: w["WFWorkflowActions"][2]["WFWorkflowActionParameters"].pop("CustomOutputName"), "E_REFERENCE_NAME"),
        ]
        for name, change, error in changes:
            with self.subTest(boundary=name):
                workflow = deepcopy(self.workflow)
                change(workflow)
                with self.assertRaisesRegex(gate.WireError, error):
                    gate.verify(workflow)

    def test_retained_compiler_receipt_source_and_output_custody(self):
        raw = (self.root / "originals/result.original.json").read_bytes()
        receipt = json.loads(raw)
        self.assertEqual(sha(raw), "f365ba9c5fe084814b1be631945957d1b4bc132f2d04e51bfb9d53e98070823e")
        self.assertEqual(receipt["status"], "EXECUTED_NEW_ORIGINAL_PURE_BATCH")
        self.assertEqual(receipt["producerBefore"], receipt["producerAfter"])
        self.assertEqual(len(receipt["producerBefore"]["sourceFiles"]), 112)
        self.assertEqual(receipt["producerBefore"]["source"], {"head": "bcc0095754e2cc0baaeb4d93dae172b8153b4716", "status": ""})
        self.assertEqual(receipt["producerBefore"]["binarySHA256"], runner.BINARY_SHA256)
        self.assertEqual(receipt["producerBefore"]["buildReceiptSHA256"], runner.BUILD_RECEIPT_SHA256)
        self.assertEqual(receipt["selectedCases"], list(runner.CASES))
        self.assertTrue(receipt["completeExpectedBatch"])
        self.assertTrue(receipt["inputsUnchanged"])
        self.assertIsNone(receipt["error"])
        self.assertIsNone(receipt["postflightError"])
        self.assertEqual(receipt["signingCalls"], 0)
        self.assertEqual(receipt["nativeExecutions"], 0)
        self.assertFalse(receipt["historicalProducerAcceptanceInherited"])
        self.assertEqual(sha((HERE / "run_original_pure.py").read_bytes()), receipt["driverSHA256"])
        self.assertEqual(sha((self.root / "originals/shared-runner.original.py").read_bytes()), runner.SHARED_SHA256)
        self.assertEqual(sha((self.root / "originals/build-receipt.original.json").read_bytes()), runner.BUILD_RECEIPT_SHA256)
        for name, digest in receipt["inputsSHA256"].items():
            self.assertEqual(sha((HERE / name).read_bytes()), digest)
            self.assertEqual(sha((self.root / name).read_bytes()), digest)
        self.assertEqual([row["exitCode"] for row in receipt["steps"]], [0, 0, 0, 0, 1])
        for row in receipt["steps"]:
            self.assertFalse(row["timedOut"])
            self.assertEqual(row["command"][2:], ["--no-ansi", "--skip-sign"])
            for stream in ["stdout", "stderr"]:
                self.assertEqual(sha((self.root / "originals" / (row["name"] + "." + stream + ".original")).read_bytes()), row[stream + "SHA256"])
            if "unsignedSHA256" in row:
                data = (self.root / "fixtures" / (row["name"] + "_unsigned.shortcut")).read_bytes()
                self.assertEqual(sha(data), row["unsignedSHA256"])
                self.assertEqual(len(data), row["unsignedBytes"])


class RecordedResult(unittest.TextTestResult):
    def __init__(self, *args, **kwargs):
        super().__init__(*args, **kwargs)
        self.events = []

    def addSuccess(self, test):
        super().addSuccess(test)
        self.events.append({"name": test.id(), "status": "PASS"})

    def addFailure(self, test, err):
        super().addFailure(test, err)
        self.events.append({"name": test.id(), "status": "FAIL", "detail": self._exc_info_to_string(err, test)})

    def addError(self, test, err):
        super().addError(test, err)
        self.events.append({"name": test.id(), "status": "ERROR", "detail": self._exc_info_to_string(err, test)})

    def addSubTest(self, test, subtest, err):
        super().addSubTest(test, subtest, err)
        self.events.append({"name": subtest.id(), "status": "PASS" if err is None else "FAIL"})


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--originals", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    if args.report.exists():
        raise ValueError("Refuse to replace prior verification evidence")
    DurationUnitsTests.original_directory = args.originals.resolve(strict=True)
    result = unittest.TextTestRunner(verbosity=2, resultclass=RecordedResult).run(unittest.defaultTestLoader.loadTestsFromTestCase(DurationUnitsTests))
    record = {"schema": "pure-duration-units-wire-comparison/1", "status": "PASS" if result.wasSuccessful() else "FAIL",
              "testSHA256": sha(Path(__file__).read_bytes()), "testsRun": result.testsRun,
              "events": result.events, "failures": len(result.failures), "errors": len(result.errors), "skipped": len(result.skipped),
              "compilerInvocationsInVerification": 0, "nativeRuntimeCredit": False,
              "quantityEvaluationVerified": False, "allWorkflowHeadersActionsParametersAndScalarTypesCompared": result.wasSuccessful()}
    args.report.write_text(json.dumps(record, indent=2, sort_keys=True) + "\n")
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    raise SystemExit(main())
