"""Two source-bound date profiles; native execution remains unverified."""
from __future__ import annotations

import copy
import hashlib
import json
import os
from pathlib import Path
import plistlib
import subprocess
import tempfile
import time
import unittest
from unittest.mock import patch

from test_actions_app import adapter, fixture_state, retain_compiler_case
from test_actions_consumers import CONSUMER
from test_public_native_examples import typed_plist_value, evidence_directory

PRIOR_FOURTEEN_SHA256 = "38fe5cac3550e7faea42604cd6b5da58746ac674c69f00ab040720672b0f8aeb"
ORIGINAL_SHA256 = "612818d590ff0043a283293521b7ed4d8e76953ea866e1da014b15faaaef8753"
MAIN_SHA256 = "d4390ac5bb39b3f025f0ad55ddad052678ae9585c586168c2a2cfd07e2c1c062"
DISCOVERY_SHA256 = "b7ae529497094cf7f7636802918a090118da7348a7a7c14c16358bf2e2d62c04"
SPECS = (
    {"index": 0, "intent": "ApplyCaptureDateIntent", "name": "appActionsApplyCaptureDate",
     "identifier": "com.sindresorhus.Actions.ApplyCaptureDateIntent",
     "parameters": [{"name": "images", "wireType": "system-input-attachment"},
                    {"name": "setModificationDate", "wireType": "observed-integer", "values": [1]}]},
    {"index": 1, "intent": "SetImageCaptureDate", "name": "appActionsSetImageCaptureDate",
     "identifier": "com.sindresorhus.Actions.SetImageCaptureDate",
     "parameters": [{"name": "captureDate", "wireType": "current-date-text-token"},
                    {"name": "images", "wireType": "system-input-attachment"}]},
)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def original_path():
    return Path(os.environ["CHERRI_ACTIONS_PUBLIC_ISSUES"]) / "316" / "original.shortcut"


def observation(spec):
    return next(row for row in adapter.load_native_descriptors()["observations"]
                if row["shortcutActionIdentifier"] == spec["identifier"])


def arguments(spec):
    if spec["index"] == 0:
        return {"images": {"system": "ShortcutInput"}, "setModificationDate": 1}
    return {"captureDate": {"system": "CurrentDate"}, "images": {"system": "ShortcutInput"}}


def extension_input():
    return {"WFSerializationType": "WFTextTokenAttachment", "Value": {"Type": "ExtensionInput"}}


def current_date():
    return {"WFSerializationType": "WFTextTokenString",
            "Value": {"string": "\ufffc", "attachmentsByRange": {"{0, 1}": {"Type": "CurrentDate"}}}}


def expected_parameters(spec):
    if spec["index"] == 0:
        return {"images": extension_input(), "setModificationDate": 1}
    return {"captureDate": current_date(), "images": extension_input()}


class PublicDateContract(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.rows, cls.state = adapter.load_authoring_source(), fixture_state()
        cls.catalog = adapter.catalog(cls.rows, cls.state, True)

    def snippet(self, spec, mode="v2", values=None):
        return CONSUMER.selected_snippet(adapter, self.rows, self.state, self.catalog,
                                        spec["name"], mode, arguments(spec) if values is None else values)

    def test_prior_fourteen_and_all_original_metadata_remain_exact(self):
        native = adapter.load_native_descriptors()
        self.assertEqual(16, len(native["observations"]))
        prior = {k: v for k, v in native.items() if k != "parameterVariants"}
        prior["observations"] = native["observations"][:14]
        self.assertEqual(PRIOR_FOURTEEN_SHA256,
                         digest((json.dumps(prior, indent=2, sort_keys=True, ensure_ascii=False) + "\n").encode()))
        self.assertEqual(MAIN_SHA256, digest(adapter.SOURCE.read_bytes()))
        self.assertEqual(DISCOVERY_SHA256, digest(adapter.DISCOVERY.read_bytes()))
        self.assertIsNone(native["providerVersionAtCreation"])
        self.assertFalse(native["nativeRuntimeVerified"])

    def test_only_exact_two_native_profiles_extend_authoring(self):
        profiles = adapter.parameter_profiles()
        self.assertEqual((227, 570, 108, 119, 10, 17, 10),
                         tuple(self.catalog[k] for k in ("count", "parameterCount", "descriptorSourceCount",
                               "discoveryOnlyCount", "observedParameterProfileCount", "callableCount",
                               "parameterizedCallableCount")))
        original_rows = {r["shortcutActionIdentifier"]: r for r in adapter.load_source()}
        rows = {r["shortcutActionIdentifier"]: r for r in self.rows}
        for spec in SPECS:
            with self.subTest(intent=spec["intent"]):
                observed, profile = observation(spec), profiles[spec["identifier"]]
                self.assertEqual(spec["parameters"], profile["parameters"])
                self.assertEqual(ORIGINAL_SHA256, profile["sourceInputSha256"])
                self.assertEqual(spec["index"], profile["sourceActionIndex"])
                self.assertEqual([], profile["unobservedParameters"])
                self.assertTrue(profile["allObservedParametersRequired"])
                self.assertFalse(profile["nativeRuntimeVerified"])
                self.assertNotIn("ActionRequiresAppInstallation", observed["appIntentDescriptor"])
                self.assertNotIn("UUID", json.dumps(observed))
                self.assertNotIn("downloadURL", json.dumps(observed))
        self.assertNotIn(SPECS[0]["identifier"], original_rows)
        self.assertEqual(observation(SPECS[0])["appIntentDescriptor"],
                         rows[SPECS[0]["identifier"]]["appIntentDescriptor"])
        self.assertEqual(original_rows[SPECS[1]["identifier"]], rows[SPECS[1]["identifier"]])
        self.assertTrue(rows[SPECS[1]["identifier"]]["appIntentDescriptor"]["ActionRequiresAppInstallation"])

    def test_describe_keeps_boolean_metadata_and_zero_default_separate_from_integer_one(self):
        detail = CONSUMER.describe_action(adapter, self.catalog, SPECS[0]["intent"])
        item = next(p for p in detail["parameterDetails"] if p["name"] == "setModificationDate")
        self.assertFalse(item["metadataOptional"])
        self.assertTrue(item["hasDefaultMetadata"])
        self.assertEqual({"int": {"wrapper": 0}}, item["defaultValueMetadata"])
        self.assertEqual({"name": "setModificationDate", "wireType": "observed-integer", "values": [1]},
                         item["observedWireProfile"])
        self.assertTrue(item["requiredForObservedProfile"])
        self.assertFalse(detail["metadataDefaultsAreWireDefaults"])
        native = next(p for p in detail["parameterMetadata"] if p["name"] == "setModificationDate")
        self.assertEqual(1, native["valueType"]["primitive"]["wrapper"]["typeIdentifier"])
        self.assertFalse(detail["nativeRuntimeVerified"])

    def test_snippets_use_existing_system_globals_without_fabricated_bindings(self):
        for mode in ("legacy", "v2"):
            for spec in SPECS:
                with self.subTest(mode=mode, intent=spec["intent"]):
                    result = self.snippet(spec, mode)
                    call = ("appActionsApplyCaptureDate(ShortcutInput, 1)" if spec["index"] == 0 else
                            'appActionsSetImageCaptureDate(' + ('f' if mode == "v2" else '') +
                            '"{CurrentDate}", ShortcutInput)')
                    self.assertEqual(call, result["insertionSnippet"])
                    self.assertEqual([], result["requiredBindings"])
                    self.assertEqual(result["declarations"] + "\n" + call + "\n", result["standaloneSource"])
                    self.assertIn("variable images: 'images'", result["declarations"])
                    if spec["index"] == 0:
                        self.assertIn("number setModificationDate: 'setModificationDate'", result["declarations"])
                        self.assertNotIn("ActionRequiresAppInstallation", result["declarations"])
                    else:
                        self.assertIn("text captureDate: 'captureDate'", result["declarations"])
                        self.assertIn('"ActionRequiresAppInstallation": true', result["declarations"])
                    self.assertNotIn("OutputUUID", result["standaloneSource"])
                    self.assertNotIn("rawAction", result["declarations"])
                    self.assertNotIn("native.action", result["declarations"])
                    self.assertFalse(result["sourceBindingsVerified"])
                    self.assertFalse(result["signed"] or result["executed"] or result["nativeRuntimeVerified"])

    def test_unsupported_system_names_shapes_and_source_expressions_are_rejected(self):
        bad_images = ("ShortcutInput", {"reference": "ShortcutInput"}, {"system": "CurrentDate"},
                      {"system": "ExtensionInput"}, {"system": "ShortcutInput", "extra": True},
                      {"system": "ShortcutInput); show(1)"}, {"system": True}, None)
        bad_dates = ("CurrentDate", "{CurrentDate}", {"reference": "CurrentDate"},
                     {"system": "ShortcutInput"}, {"system": "CurrentDate", "format": "RFC 2822"},
                     {"system": "currentDate"}, {"system": ["CurrentDate"]}, None)
        for spec in SPECS:
            cases = {"images": bad_images}
            if spec["index"] == 1:
                cases["captureDate"] = bad_dates
            for field, values in cases.items():
                for value in values:
                    for mode in ("legacy", "v2"):
                        with self.subTest(intent=spec["intent"], field=field, mode=mode, value=value), self.assertRaises(adapter.GateError) as caught:
                            self.snippet(spec, mode, {**arguments(spec), field: value})
                        self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)

    def test_only_observed_integer_one_is_accepted_without_boolean_or_default_coercion(self):
        for value in (True, False, 0, 2, -1, 1.0, "1", None, {}, []):
            for mode in ("legacy", "v2"):
                with self.subTest(value=value, type=type(value).__name__, mode=mode), self.assertRaises(adapter.GateError) as caught:
                    self.snippet(SPECS[0], mode, {**arguments(SPECS[0]), "setModificationDate": value})
                self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)

    def test_profile_evidence_refuses_boolean_or_ambiguous_integer_whitelists(self):
        for values in ([True], [1.0], ["1"], [], [1, 1], None):
            changed = copy.deepcopy(adapter.load_native_descriptors())
            entry = next(r for r in changed["observations"] if r["shortcutActionIdentifier"] == SPECS[0]["identifier"])
            entry["parameterWireProfile"]["parameters"][1]["values"] = values
            with self.subTest(values=values), patch.object(adapter, "load_native_descriptors", return_value=changed):
                with self.assertRaises(adapter.GateError) as caught:
                    adapter.parameter_profiles()
                self.assertEqual("E_PARAMETER_EVIDENCE", caught.exception.code)

    def test_missing_extra_arguments_activation_and_opt_in_still_fail(self):
        for spec in SPECS:
            for values in ({}, {**arguments(spec), "default": 0},
                           {k: v for k, v in arguments(spec).items() if k != "images"}):
                with self.subTest(intent=spec["intent"], values=values), self.assertRaises(adapter.GateError) as caught:
                    self.snippet(spec, values=values)
                self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)
            for state, enabled in ((None, True), (self.state, False)):
                catalog = adapter.catalog(self.rows, state, enabled)
                with self.assertRaises(adapter.GateError):
                    CONSUMER.selected_snippet(adapter, self.rows, state, catalog,
                                              spec["name"], "v2", arguments(spec))
            item = next(r for r in self.catalog["actions"] if r["shortcutActionIdentifier"] == spec["identifier"])
            self.assertFalse(item["canInsert"])
            self.assertIsNone(item["insertionSnippet"])


@unittest.skipUnless(os.environ.get("CHERRI_ACTIONS_PUBLIC_ISSUES"), "Retained public issue original is required")
class PublicDateOriginals(unittest.TestCase):
    def test_original_proves_exact_two_keys_types_and_descriptor_authorities(self):
        raw = original_path().read_bytes()
        self.assertEqual(ORIGINAL_SHA256, digest(raw))
        workflow = plistlib.loads(raw)
        self.assertEqual(5, len(workflow["WFWorkflowActions"]))
        folder = original_path().parent
        for spec in SPECS:
            native = observation(spec)
            action = workflow["WFWorkflowActions"][spec["index"]]
            params = action["WFWorkflowActionParameters"]
            with self.subTest(intent=spec["intent"]):
                self.assertEqual(native["shortcutActionIdentifier"], action["WFWorkflowActionIdentifier"])
                self.assertEqual(typed_plist_value(native["appIntentDescriptor"]),
                                 typed_plist_value(params["AppIntentDescriptor"]))
                actual = {k: v for k, v in params.items() if k not in {"AppIntentDescriptor", "UUID"}}
                self.assertEqual(typed_plist_value(expected_parameters(spec)), typed_plist_value(actual))
                self.assertEqual(native["publicSource"]["issueRecordSha256"],
                                 digest((folder / "issue.original.json").read_bytes()))
                self.assertEqual(native["publicSource"]["recordSha256"],
                                 digest((folder / "icloud-record.original.json").read_bytes()))
                self.assertEqual(workflow["WFWorkflowClientVersion"], native["publicSource"]["workflowClientVersion"])
                adapter.verify_parameter_profile(params, adapter.parameter_profiles()[spec["identifier"]], {}, spec["index"])
        self.assertIs(type(workflow["WFWorkflowActions"][0]["WFWorkflowActionParameters"]["setModificationDate"]), int)

    def test_other_original_date_format_and_output_reference_variants_remain_unsupported(self):
        raw = original_path().read_bytes()
        self.assertEqual(ORIGINAL_SHA256, digest(raw))
        actions = plistlib.loads(raw)["WFWorkflowActions"]
        profiles = adapter.parameter_profiles()
        # These original variants are retained evidence, not new supported profiles.
        for index in (3, 4):
            action = actions[index]
            with self.subTest(originalIndex=index), self.assertRaises(adapter.GateError) as caught:
                adapter.verify_parameter_profile(action["WFWorkflowActionParameters"],
                                                 profiles[action["WFWorkflowActionIdentifier"]], {}, index)
            self.assertEqual("E_PARAMETER_WIRE", caught.exception.code)


@unittest.skipUnless(os.environ.get("CHERRI_BIN"), "Qualified original compiler is required")
class PublicDateCompiler(unittest.TestCase):
    def setUp(self):
        self.rows, self.state = adapter.load_authoring_source(), fixture_state()
        self.catalog = adapter.catalog(self.rows, self.state, True)
        self.compiler = Path(os.environ["CHERRI_BIN"])
        expected = os.environ.get("CHERRI_ACTIONS_EXPECTED_COMPILER_SHA256")
        if expected:
            self.assertEqual(expected, digest(self.compiler.read_bytes()))

    def test_legacy_compiles_exact_system_references_and_integer(self):
        self._compile_mode("legacy")

    def test_v2_compiles_exact_system_references_and_integer(self):
        self._compile_mode("v2")

    def _compile_mode(self, mode):
        snippets = [CONSUMER.selected_snippet(adapter, self.rows, self.state, self.catalog,
                                              spec["name"], mode, arguments(spec)) for spec in SPECS]
        code = "".join(s["sourceFragment"] for s in snippets)
        with tempfile.TemporaryDirectory() as tmp:
            source, output = Path(tmp) / "dates.cherri", Path(tmp) / "dates.shortcut"
            source.write_text(code)
            receipt = adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state, True)
            retain_compiler_case("public-dates-" + mode, source, output, receipt)
            workflow = plistlib.loads(output.read_bytes())
            providers = [a for a in workflow["WFWorkflowActions"] if a["WFWorkflowActionIdentifier"] in {s["identifier"] for s in SPECS}]
            self.assertEqual(2, len(providers))
            rows = {r["shortcutActionIdentifier"]: r for r in self.rows}
            for action, spec in zip(providers, SPECS):
                params = action["WFWorkflowActionParameters"]
                self.assertEqual(spec["identifier"], action["WFWorkflowActionIdentifier"])
                self.assertEqual(typed_plist_value(rows[spec["identifier"]]["appIntentDescriptor"]),
                                 typed_plist_value(params["AppIntentDescriptor"]))
                actual = {k: v for k, v in params.items() if k not in {"AppIntentDescriptor", "UUID", "CustomOutputName"}}
                self.assertEqual(typed_plist_value(expected_parameters(spec)), typed_plist_value(actual))
            self.assertEqual(2, receipt["providerActionCount"])
            self.assertFalse(receipt["signed"] or receipt["executed"] or receipt["nativeRuntimeVerified"])
            self.assertEqual(code.encode(), source.read_bytes())
            self.assertFalse(list(Path(tmp).glob(".cherri-actions-*")))
            self._reject_mutated_products(workflow)

    def _reject_mutated_products(self, workflow):
        def params(w, index):
            return next(a["WFWorkflowActionParameters"] for a in w["WFWorkflowActions"]
                        if a["WFWorkflowActionIdentifier"] == SPECS[index]["identifier"])
        def date_token(w):
            return params(w, 1)["captureDate"]["Value"]["attachmentsByRange"]["{0, 1}"]
        mutations = {
            "integer boolean": lambda w: params(w, 0).__setitem__("setModificationDate", True),
            "integer real": lambda w: params(w, 0).__setitem__("setModificationDate", 1.0),
            "integer string": lambda w: params(w, 0).__setitem__("setModificationDate", "1"),
            "integer metadata default": lambda w: params(w, 0).__setitem__("setModificationDate", 0),
            "integer unknown": lambda w: params(w, 0).__setitem__("setModificationDate", 2),
            "missing integer": lambda w: params(w, 0).pop("setModificationDate"),
            "input literal": lambda w: params(w, 0).__setitem__("images", "ShortcutInput"),
            "input wrong envelope": lambda w: params(w, 0)["images"].__setitem__("WFSerializationType", "WFTextTokenString"),
            "input wrong system": lambda w: params(w, 0)["images"]["Value"].__setitem__("Type", "CurrentDate"),
            "input unexpected identity key": lambda w: params(w, 0)["images"]["Value"].__setitem__("OutputUUID", "synthetic-extra-key-negative"),
            "input conversion": lambda w: params(w, 0)["images"]["Value"].__setitem__("Aggrandizements", []),
            "date literal": lambda w: params(w, 1).__setitem__("captureDate", "CurrentDate"),
            "date attachment envelope": lambda w: params(w, 1).__setitem__("captureDate", {"WFSerializationType": "WFTextTokenAttachment", "Value": {"Type": "CurrentDate"}}),
            "date extra text": lambda w: params(w, 1)["captureDate"]["Value"].__setitem__("string", "x\ufffc"),
            "date extra range": lambda w: params(w, 1)["captureDate"]["Value"]["attachmentsByRange"].__setitem__("{1, 1}", {"Type": "CurrentDate"}),
            "date wrong system": lambda w: date_token(w).__setitem__("Type", "ExtensionInput"),
            "date conversion": lambda w: date_token(w).__setitem__("Aggrandizements", []),
            "unobserved parameter": lambda w: params(w, 1).__setitem__("format", "RFC 2822"),
        }
        for label, mutate in mutations.items():
            changed = copy.deepcopy(workflow)
            mutate(changed)
            with self.subTest(mutation=label), self.assertRaises(adapter.GateError) as caught:
                adapter.verify_descriptors(plistlib.dumps(changed), self.rows, self.state, True)
            self.assertEqual("E_PARAMETER_WIRE", caught.exception.code)
        for index in (0, 1):
            changed = copy.deepcopy(workflow)
            descriptor = params(changed, index)["AppIntentDescriptor"]
            if index == 0:
                descriptor["ActionRequiresAppInstallation"] = True
            else:
                descriptor.pop("ActionRequiresAppInstallation")
            with self.subTest(descriptor=index), self.assertRaises(adapter.GateError) as caught:
                adapter.verify_descriptors(plistlib.dumps(changed), self.rows, self.state, True)
            self.assertEqual("E_DESCRIPTOR", caught.exception.code)

    def test_unobserved_zero_and_literal_date_preserve_previous_output(self):
        for mode in ("legacy", "v2"):
            for label, code in (
                ("zero", "appActionsApplyCaptureDate(ShortcutInput, 0)\n"),
                ("literal-date", 'appActionsSetImageCaptureDate("CurrentDate", ShortcutInput)\n'),
            ):
                with self.subTest(mode=mode, label=label), tempfile.TemporaryDirectory() as tmp:
                    source, output = Path(tmp) / "invalid.cherri", Path(tmp) / "previous.shortcut"
                    source.write_text(code)
                    output.write_bytes(b"KEEP_PREVIOUS_OUTPUT")
                    with self.assertRaises(adapter.GateError) as caught:
                        adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state, True)
                    folder = evidence_directory("public-dates-refused-" + label + "-" + mode)
                    if folder:
                        (folder / "source.cherri").write_bytes(source.read_bytes())
                        (folder / "previous-output.original").write_bytes(output.read_bytes())
                        (folder / "receipt.json").write_text(json.dumps({
                            "errorCode": caught.exception.code, "error": str(caught.exception),
                            "compilerSha256": digest(self.compiler.read_bytes()),
                            "syntheticProviderInventory": True, "nativeRuntimeVerified": False}, indent=2) + "\n")
                    self.assertEqual("E_PARAMETER_WIRE", caught.exception.code)
                    self.assertEqual(b"KEEP_PREVIOUS_OUTPUT", output.read_bytes())
                    self.assertEqual(code.encode(), source.read_bytes())
                    self.assertFalse(list(Path(tmp).glob(".cherri-actions-*")))

    @unittest.skipUnless(os.environ.get("CHERRI_ACTIONS_PUBLIC_ISSUES"), "Retained public original is required")
    def test_original_workflow_lossless_roundtrips_in_both_dialects(self):
        original = original_path().read_bytes()
        self.assertEqual(ORIGINAL_SHA256, digest(original))
        for mode in ("legacy", "v2"):
            with self.subTest(mode=mode), tempfile.TemporaryDirectory() as tmp:
                source, output = Path(tmp) / "imported.cherri", Path(tmp) / "roundtrip.shortcut"
                folder = evidence_directory("public-dates-roundtrip-" + mode)
                if folder:
                    (folder / "original.shortcut").write_bytes(original)
                for number, command in enumerate([
                    [str(self.compiler), "import", str(original_path()), "--mode=" + mode,
                     "--fidelity=lossless", "--output=" + str(source)],
                    [str(self.compiler), "compile", str(source), "--mode=" + mode,
                     "--output=" + str(output), "--skip-sign", "--no-ansi"],
                ], 1):
                    started = time.monotonic()
                    result = subprocess.run(command, capture_output=True, text=True, timeout=60)
                    if folder:
                        (folder / ("process-" + str(number) + ".original.json")).write_text(json.dumps({
                            "argv": command, "exitCode": result.returncode, "durationSeconds": time.monotonic() - started,
                            "stdout": result.stdout, "stderr": result.stderr}, indent=2) + "\n")
                        for name, path in (("imported.cherri", source), ("unsigned.shortcut", output)):
                            if path.exists():
                                (folder / name).write_bytes(path.read_bytes())
                    self.assertEqual(0, result.returncode, result.stdout + result.stderr)
                restored = output.read_bytes()
                lhs, rhs = typed_plist_value(plistlib.loads(original)), typed_plist_value(plistlib.loads(restored))
                if folder:
                    (folder / "receipt.json").write_text(json.dumps({
                        "status": "LOSSLESS_TYPED_PLIST_MATCH" if lhs == rhs else "TYPED_PLIST_MISMATCH",
                        "mode": mode, "originalSha256": ORIGINAL_SHA256, "outputSha256": digest(restored),
                        "originalTypedValueSha256": digest(repr(lhs).encode()),
                        "restoredTypedValueSha256": digest(repr(rhs).encode()),
                        "binaryByteIdentical": original == restored, "compilerSha256": digest(self.compiler.read_bytes()),
                        "actionCount": len(plistlib.loads(original)["WFWorkflowActions"]),
                        "signed": False, "nativeImported": False, "executed": False, "nativeRuntimeVerified": False},
                        indent=2) + "\n")
                self.assertEqual(lhs, rhs)
                self.assertEqual(original, original_path().read_bytes())


if __name__ == "__main__":
    unittest.main(verbosity=2)
