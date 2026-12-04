"""Explicit output-bound Apply Capture Date variant; original compiler owns encoding."""
from __future__ import annotations

import copy
import hashlib
import json
import os
from pathlib import Path
import plistlib
import tempfile
import unittest
from unittest.mock import patch

from test_actions_app import adapter, fixture_state, retain_compiler_case
from test_actions_consumers import CONSUMER
from test_public_native_examples import typed_plist_value, evidence_directory

IDENTIFIER = "com.sindresorhus.Actions.ApplyCaptureDateIntent"
NAME = "appActionsApplyCaptureDate"
VARIANT = "image-output"
SELECTION = {IDENTIFIER: VARIANT}
COLOR_ID = "com.sindresorhus.Actions.CreateColorImageIntent"
COLOR_SELECTION = {COLOR_ID: "repeat-item-dimensions"}
PRIOR_NATIVE_SHA256 = "fd11ade245635df58640da202e7edc76540d81244c75cf33e1d612a979fed7bb"
PRIOR_ADAPTER_SHA256 = "cb33b3f4dfa73ccde85c3d9b65ab2437afe920f8cca0e5bb381dc90bbe1f113a"
CONSUMER_SHA256 = "c2e083f63798413df41b1c804f7f31665de7deb504f1815290220d4411ac8465"
ORIGINAL_SHA256 = "612818d590ff0043a283293521b7ed4d8e76953ea866e1da014b15faaaef8753"
MAIN_SHA256 = "d4390ac5bb39b3f025f0ad55ddad052678ae9585c586168c2a2cfd07e2c1c062"
DISCOVERY_SHA256 = "b7ae529497094cf7f7636802918a090118da7348a7a7c14c16358bf2e2d62c04"
BASELINE_PROFILE_SHA256 = "01b720c106fa2835c02f8de9553f9103f0b1e5f16a1ab02b0866f7eb8acaba59"
BASELINE_VARIANTS_SHA256 = "39e776e3cfae94a0b0e42a4014f7296d0ed367b06028d12748c8c1b9115e6a37"
BASELINE_LIBRARIES = {
    ("legacy", False): "9fdcc75c036f5ca7c8b5cdbb1653abc70d640d61b2d001f602b54af3dc90374e",
    ("legacy", True): "b65a24f24e661edc3d7565aad095c99f38f9876e96467d5a739891e7c8dbc578",
    ("v2", False): "391548a694f3407c2d115c29a8a4180e3413895443f2090e1f14fd0f7435bdd2",
    ("v2", True): "582f9698088b80321492fe53030adf8dca988c87680afcfbbc02adc04c325981",
}
COLOR_LIBRARIES = {
    "legacy": "7b394253a9070cbe7353ed380552e5a173ebd2b97d1244690f4548862cef8672",
    "v2": "06e1d9dc9384afd01ff1ad2e0afadc750e8fa3a12b96181b45267035a3523210",
}
PARAMETERS = [
    {"name": "images", "wireType": "output-attachment"},
    {"name": "setModificationDate", "wireType": "observed-integer", "values": [1]},
]


def digest(data):
    return hashlib.sha256(data).hexdigest()


def encoded_json(value):
    return (json.dumps(value, sort_keys=True, indent=2, ensure_ascii=False) + "\n").encode()


def observation():
    return next(row for row in adapter.load_native_descriptors()["parameterVariants"]
                if row["shortcutActionIdentifier"] == IDENTIFIER and row["variantIdentifier"] == VARIANT)


def arguments():
    return {"images": {"reference": "renamedImage"}, "setModificationDate": 1}


def original_path():
    return Path(os.environ["CHERRI_ACTIONS_PUBLIC_ISSUES"]) / "316" / "original.shortcut"


def source_for(mode, fragment):
    binding = "const" if mode == "legacy" else "let"
    return binding + ' renamedImage = setName(ShortcutInput, "Coverage image")\n' + fragment


class OutputDateVariantContract(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.rows, cls.state = adapter.load_authoring_source(), fixture_state()
        cls.default = adapter.catalog(cls.rows, cls.state, True)
        cls.selected = adapter.catalog(cls.rows, cls.state, True, SELECTION)

    def snippet(self, mode="v2", values=None, selected=True):
        return CONSUMER.selected_snippet(adapter, self.rows, self.state,
                                        self.selected if selected else self.default, NAME, mode,
                                        arguments() if values is None else values)

    def test_complete_previous_source_is_exact_after_only_new_variant_removal(self):
        native = adapter.load_native_descriptors()
        self.assertEqual(16, len(native["observations"]))
        self.assertEqual(2, len(native["parameterVariants"]))
        prior = copy.deepcopy(native)
        prior["parameterVariants"] = [row for row in prior["parameterVariants"]
                                     if row["shortcutActionIdentifier"] != IDENTIFIER]
        self.assertEqual(PRIOR_NATIVE_SHA256, digest(encoded_json(prior)))
        self.assertEqual(MAIN_SHA256, digest(adapter.SOURCE.read_bytes()))
        self.assertEqual(DISCOVERY_SHA256, digest(adapter.DISCOVERY.read_bytes()))
        self.assertFalse(native["nativeRuntimeVerified"])
        self.assertIsNone(native["providerVersionAtCreation"])
        self.assertNotIn("UUID", json.dumps(observation()))
        self.assertNotIn("downloadURL", json.dumps(observation()))

    def test_adapter_changes_only_native_source_fingerprint_and_consumer_is_unchanged(self):
        source = Path(adapter.__file__).read_text()
        self.assertEqual(1, source.count(adapter.NATIVE_DESCRIPTORS_SHA256))
        restored = source.replace(adapter.NATIVE_DESCRIPTORS_SHA256, PRIOR_NATIVE_SHA256)
        self.assertEqual(PRIOR_ADAPTER_SHA256, digest(restored.encode()))
        self.assertEqual(CONSUMER_SHA256, digest(Path(CONSUMER.__file__).read_bytes()))

    def test_all_default_profiles_and_previous_color_variant_are_unchanged(self):
        profiles = copy.deepcopy(adapter.parameter_profiles())
        for profile in profiles.values():
            profile["sourceSha256"] = PRIOR_NATIVE_SHA256
        self.assertEqual(BASELINE_PROFILE_SHA256, digest((json.dumps(profiles, sort_keys=True, indent=2) + "\n").encode()))
        variants = copy.deepcopy(adapter.parameter_variant_profiles())
        variants.pop(IDENTIFIER)
        for choices in variants.values():
            for profile in choices.values():
                profile["sourceSha256"] = PRIOR_NATIVE_SHA256
        self.assertEqual(BASELINE_VARIANTS_SHA256, digest((json.dumps(variants, sort_keys=True, indent=2) + "\n").encode()))

    def test_all_six_previous_declaration_outputs_are_byte_exact(self):
        for (mode, enabled), expected in BASELINE_LIBRARIES.items():
            with self.subTest(mode=mode, enabled=enabled):
                self.assertEqual(expected, digest(adapter.library(self.rows, self.state, mode, enabled).encode()))
        for mode, expected in COLOR_LIBRARIES.items():
            with self.subTest(mode=mode, color=True):
                self.assertEqual(expected, digest(adapter.library(
                    self.rows, self.state, mode, True, COLOR_SELECTION).encode()))

    def test_one_existing_action_row_retains_default_and_explicit_variant(self):
        for catalog in (self.default, self.selected):
            self.assertEqual((227, 570, 108, 119, 10, 2, 17, 10),
                             tuple(catalog[key] for key in ("count", "parameterCount", "descriptorSourceCount",
                                   "discoveryOnlyCount", "observedParameterProfileCount", "observedParameterVariantCount",
                                   "callableCount", "parameterizedCallableCount")))
            rows = [row for row in catalog["actions"] if row["shortcutActionIdentifier"] == IDENTIFIER]
            self.assertEqual(1, len(rows))
            self.assertFalse(rows[0]["canInsert"])
            self.assertIsNone(rows[0]["insertionSnippet"])
        original = CONSUMER.selected_action(adapter, self.default, NAME)
        selected = CONSUMER.selected_action(adapter, self.selected, NAME)
        self.assertIsNone(original["selectedParameterVariant"])
        self.assertEqual("system-input-attachment", original["observedParameterProfile"]["parameters"][0]["wireType"])
        self.assertEqual(VARIANT, selected["selectedParameterVariant"])
        self.assertEqual(PARAMETERS, selected["observedParameterProfile"]["parameters"])
        self.assertEqual(4, selected["observedParameterProfile"]["sourceActionIndex"])
        self.assertEqual(ORIGINAL_SHA256, selected["observedParameterProfile"]["sourceInputSha256"])
        self.assertNotIn("requiredRepeatContext", selected["observedParameterProfile"])

    def test_both_variants_select_independently_without_new_declarations(self):
        combined = {**COLOR_SELECTION, **SELECTION}
        profiles = adapter.parameter_profiles(combined)
        self.assertEqual(PARAMETERS, profiles[IDENTIFIER]["parameters"])
        self.assertEqual("repeat-item-text-token", profiles[COLOR_ID]["parameters"][0]["wireType"])
        for mode in ("legacy", "v2"):
            self.assertEqual(adapter.library(self.rows, self.state, mode, True, COLOR_SELECTION),
                             adapter.library(self.rows, self.state, mode, True, combined))
            self.assertEqual(adapter.library(self.rows, self.state, mode, True),
                             adapter.library(self.rows, self.state, mode, True, SELECTION))

    def test_explicit_selection_requires_original_parameter_opt_in(self):
        with self.assertRaises(adapter.GateError) as caught:
            adapter.catalog(self.rows, self.state, False, SELECTION)
        self.assertEqual("E_PARAMETER_VARIANT_DISABLED", caught.exception.code)
        with self.assertRaises(adapter.GateError) as caught:
            adapter.parameter_profiles({IDENTIFIER: "unobserved-variant"})
        self.assertEqual("E_PARAMETER_VARIANT", caught.exception.code)

    def test_native_descriptor_is_preserved_without_an_original99_installation_flag(self):
        self.assertNotIn(IDENTIFIER, {row["shortcutActionIdentifier"] for row in adapter.load_source()})
        row = next(row for row in self.rows if row["shortcutActionIdentifier"] == IDENTIFIER)
        self.assertEqual(typed_plist_value(observation()["appIntentDescriptor"]),
                         typed_plist_value(row["appIntentDescriptor"]))
        self.assertNotIn("ActionRequiresAppInstallation", row["appIntentDescriptor"])

    def test_discovery_boolean_and_zero_default_do_not_change_integer_wire_contract(self):
        default = CONSUMER.describe_action(adapter, self.default, NAME)
        selected = CONSUMER.describe_action(adapter, self.selected, NAME)
        self.assertEqual(default["parameterMetadata"], selected["parameterMetadata"])
        flag = next(p for p in selected["parameterDetails"] if p["name"] == "setModificationDate")
        self.assertEqual({"int": {"wrapper": 0}}, flag["defaultValueMetadata"])
        self.assertEqual(PARAMETERS[1], flag["observedWireProfile"])
        self.assertTrue(flag["requiredForObservedProfile"])
        self.assertFalse(selected["metadataDefaultsAreWireDefaults"])
        self.assertFalse(selected["nativeRuntimeVerified"])

    def test_named_reference_snippets_keep_original_source_expression_in_both_dialects(self):
        for mode in ("legacy", "v2"):
            snippet = self.snippet(mode)
            self.assertEqual(NAME + "(renamedImage, 1)", snippet["insertionSnippet"])
            self.assertEqual([ "renamedImage" ], snippet["requiredBindings"])
            self.assertFalse(snippet["sourceBindingsVerified"])
            self.assertIsNone(snippet["standaloneSource"])
            self.assertNotIn("requiredRepeatContext", snippet)
            self.assertIn("variable images: 'images'", snippet["declarations"])
            self.assertIn("number setModificationDate: 'setModificationDate'", snippet["declarations"])
            self.assertFalse(any(snippet[k] for k in ("signed", "imported", "executed", "nativeRuntimeVerified")))

    def test_default_shortcut_input_snippet_remains_exact_and_distinct(self):
        values = {"images": {"system": "ShortcutInput"}, "setModificationDate": 1}
        for mode in ("legacy", "v2"):
            snippet = self.snippet(mode, values, False)
            self.assertEqual(NAME + "(ShortcutInput, 1)", snippet["insertionSnippet"])
            self.assertEqual([], snippet["requiredBindings"])
            with self.assertRaises(adapter.GateError) as caught:
                self.snippet(mode, values, True)
            self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)
            with self.assertRaises(adapter.GateError) as caught:
                self.snippet(mode, arguments(), False)
            self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)

    def test_only_exact_named_source_reference_arguments_are_accepted(self):
        for value in ("renamedImage", {}, {"reference": ""}, {"reference": "x.y"},
                      {"reference": 1}, {"reference": "renamedImage", "system": "ShortcutInput"},
                      {"system": "ShortcutInput"}, {"system": "CurrentDate"}):
            for mode in ("legacy", "v2"):
                with self.subTest(mode=mode, value=value), self.assertRaises(adapter.GateError) as caught:
                    self.snippet(mode, {"images": value, "setModificationDate": 1})
                self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)

    def test_observed_integer_argument_is_not_coerced_or_defaulted(self):
        for value in (True, False, 1.0, "1", 0, 2, None):
            with self.subTest(value=value), self.assertRaises(adapter.GateError) as caught:
                self.snippet(values={"images": {"reference": "renamedImage"}, "setModificationDate": value})
            self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)
        for values in ({"images": {"reference": "renamedImage"}},
                       {**arguments(), "captureDate": {"system": "CurrentDate"}}):
            with self.subTest(values=values), self.assertRaises(adapter.GateError) as caught:
                self.snippet(values=values)
            self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)

    def test_variant_evidence_rejects_changed_native_identity_and_integer_type(self):
        for modify, code in (
                (lambda row: row["appIntentDescriptor"].update(ActionRequiresAppInstallation=True), "E_PARAMETER_VARIANT"),
                (lambda row: row["parameterWireProfile"]["parameters"][1].update(values=[True]), "E_PARAMETER_EVIDENCE"),
                (lambda row: row["parameterWireProfile"]["parameters"][1].update(values=[1.0]), "E_PARAMETER_EVIDENCE"),
                (lambda row: row["parameterWireProfile"].update(referenceProducerPrecedesConsumer=False), "E_PARAMETER_EVIDENCE")):
            data = copy.deepcopy(adapter.load_native_descriptors())
            row = next(row for row in data["parameterVariants"] if row["shortcutActionIdentifier"] == IDENTIFIER)
            modify(row)
            with patch.object(adapter, "load_native_descriptors", return_value=data):
                with self.assertRaises(adapter.GateError) as caught:
                    adapter.parameter_variant_profiles()
            self.assertEqual(code, caught.exception.code)

    def test_selection_does_not_activate_an_absent_provider(self):
        with self.assertRaises(adapter.GateError) as caught:
            CONSUMER.selected_snippet(adapter, self.rows, None, self.selected, NAME, "v2", arguments())
        self.assertEqual("E_PROVIDER_DISABLED", caught.exception.code)


@unittest.skipUnless(os.environ.get("CHERRI_ACTIONS_PUBLIC_ISSUES"), "Retained public original is required")
class OutputDateVariantOriginal(unittest.TestCase):
    def test_original_action_and_earlier_producer_bind_exact_source_and_types(self):
        raw = original_path().read_bytes()
        self.assertEqual(ORIGINAL_SHA256, digest(raw))
        workflow = plistlib.loads(raw)
        self.assertEqual(5, len(workflow["WFWorkflowActions"]))
        native = observation()
        action = workflow["WFWorkflowActions"][4]
        params = action["WFWorkflowActionParameters"]
        self.assertEqual(IDENTIFIER, action["WFWorkflowActionIdentifier"])
        self.assertEqual(typed_plist_value(native["appIntentDescriptor"]), typed_plist_value(params["AppIntentDescriptor"]))
        self.assertNotIn("ActionRequiresAppInstallation", params["AppIntentDescriptor"])
        self.assertEqual(set(native["observedParameterKeys"]), set(params) - {"AppIntentDescriptor", "UUID"})
        self.assertIs(type(params["setModificationDate"]), int)
        self.assertEqual(1, params["setModificationDate"])
        image = params["images"]
        self.assertEqual({"Value", "WFSerializationType"}, set(image))
        self.assertEqual("WFTextTokenAttachment", image["WFSerializationType"])
        self.assertEqual({"Type", "OutputName", "OutputUUID"}, set(image["Value"]))
        self.assertEqual("ActionOutput", image["Value"]["Type"])
        self.assertIs(type(image["Value"]["OutputName"]), str)
        self.assertTrue(image["Value"]["OutputName"])
        referenced = [i for i, a in enumerate(workflow["WFWorkflowActions"])
                      if a.get("WFWorkflowActionParameters", {}).get("UUID") == image["Value"]["OutputUUID"]]
        self.assertEqual([2], referenced)
        self.assertEqual({"images": 2}, native["parameterSourceProducerIndices"])
        self.assertEqual("is.workflow.actions.setitemname", workflow["WFWorkflowActions"][2]["WFWorkflowActionIdentifier"])
        self.assertEqual(native["publicSource"]["issueRecordSha256"],
                         digest((original_path().parent / "issue.original.json").read_bytes()))
        self.assertEqual(native["publicSource"]["recordSha256"],
                         digest((original_path().parent / "icloud-record.original.json").read_bytes()))
        self.assertEqual(workflow["WFWorkflowClientVersion"], native["publicSource"]["workflowClientVersion"])


@unittest.skipUnless(os.environ.get("CHERRI_BIN"), "Qualified original compiler is required")
class OutputDateVariantCompiler(unittest.TestCase):
    def setUp(self):
        self.rows, self.state = adapter.load_authoring_source(), fixture_state()
        self.catalog = adapter.catalog(self.rows, self.state, True, SELECTION)
        self.compiler = Path(os.environ["CHERRI_BIN"])
        expected = os.environ.get("CHERRI_ACTIONS_EXPECTED_COMPILER_SHA256")
        if expected:
            self.assertEqual(expected, digest(self.compiler.read_bytes()))

    def snippet(self, mode):
        return CONSUMER.selected_snippet(adapter, self.rows, self.state, self.catalog, NAME, mode, arguments())

    def test_legacy_compiles_exact_observed_parameters_and_rejects_causal_mutations(self):
        self._compile_mode("legacy")

    def test_v2_compiles_exact_observed_parameters_and_rejects_causal_mutations(self):
        self._compile_mode("v2")

    def _compile_mode(self, mode):
        code = source_for(mode, self.snippet(mode)["sourceFragment"])
        with tempfile.TemporaryDirectory() as tmp:
            source, output = Path(tmp) / "image-output.cherri", Path(tmp) / "image-output.shortcut"
            source.write_text(code)
            receipt = adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state, True, SELECTION)
            retain_compiler_case("date-output-variant-" + mode, source, output, receipt)
            workflow = plistlib.loads(output.read_bytes())
            actions = workflow["WFWorkflowActions"]
            providers = [(i, a) for i, a in enumerate(actions) if a["WFWorkflowActionIdentifier"] == IDENTIFIER]
            self.assertEqual(1, len(providers))
            index, action = providers[0]
            producers = [(i, a) for i, a in enumerate(actions)
                         if a.get("WFWorkflowActionParameters", {}).get("CustomOutputName") == "renamedImage"]
            self.assertEqual(1, len(producers))
            producer_index, producer = producers[0]
            self.assertLess(producer_index, index)
            self.assertEqual("is.workflow.actions.setitemname", producer["WFWorkflowActionIdentifier"])
            raw = original_path().read_bytes()
            self.assertEqual(ORIGINAL_SHA256, digest(raw))
            expected = copy.deepcopy(plistlib.loads(raw)["WFWorkflowActions"][4]["WFWorkflowActionParameters"])
            expected.pop("UUID", None)
            expected.pop("CustomOutputName", None)
            # Only the native reference is mapped to the actual named compiler producer.
            producer_params = producer["WFWorkflowActionParameters"]
            expected["images"]["Value"].update(OutputUUID=producer_params["UUID"],
                                                OutputName=producer_params["CustomOutputName"])
            actual = {k: v for k, v in action["WFWorkflowActionParameters"].items()
                      if k not in {"UUID", "CustomOutputName"}}
            self.assertEqual(typed_plist_value(expected), typed_plist_value(actual))
            self.assertNotIn("ActionRequiresAppInstallation", actual["AppIntentDescriptor"])
            self.assertIs(type(actual["setModificationDate"]), int)
            self.assertEqual(1, actual["setModificationDate"])
            self.assertEqual(SELECTION, receipt["selectedParameterVariants"])
            self.assertEqual(1, receipt["providerActionCount"])
            self.assertEqual(code.encode(), source.read_bytes())
            self.assertFalse(receipt["nativeRuntimeVerified"])
            controls = self._reject_mutations(workflow, index, producer_index)
            folder = evidence_directory("date-output-variant-comparison-" + mode)
            if folder is not None:
                (folder / "receipt.json").write_text(json.dumps({
                    "mode": mode, "outputSha256": digest(output.read_bytes()),
                    "originalSourceSha256": ORIGINAL_SHA256, "originalActionIndex": 4,
                    "expectedTypedSha256": digest(repr(typed_plist_value(expected)).encode()),
                    "actualTypedSha256": digest(repr(typed_plist_value(actual)).encode()),
                    "exactTypedParameters": True, "referenceMapping": {
                        "nativeProducerIndex": 2, "compiledProducerIndex": producer_index,
                        "fields": ["images"], "scope": "OutputUUID/OutputName only"},
                    "descriptorAuthority": "exact native omission; absent from original99",
                    "strictIntegerOne": True, "rejectedMutations": controls,
                    "signed": False, "nativeExecution": False
                }, indent=2) + "\n")

    def _reject_mutations(self, workflow, index, producer_index):
        def params(w):
            return w["WFWorkflowActions"][index]["WFWorkflowActionParameters"]
        def producer(w):
            return w["WFWorkflowActions"][producer_index]["WFWorkflowActionParameters"]
        def ref(w):
            return params(w)["images"]["Value"]
        def later_producer(w):
            action = w["WFWorkflowActions"].pop(producer_index)
            w["WFWorkflowActions"].append(action)
        mutations = {
            "integer Boolean": lambda w: params(w).__setitem__("setModificationDate", True),
            "integer Real": lambda w: params(w).__setitem__("setModificationDate", 1.0),
            "integer String": lambda w: params(w).__setitem__("setModificationDate", "1"),
            "integer metadata zero": lambda w: params(w).__setitem__("setModificationDate", 0),
            "integer unobserved": lambda w: params(w).__setitem__("setModificationDate", 2),
            "missing integer": lambda w: params(w).pop("setModificationDate"),
            "images literal": lambda w: params(w).__setitem__("images", "renamedImage"),
            "images missing": lambda w: params(w).pop("images"),
            "images wrong envelope": lambda w: params(w)["images"].__setitem__("WFSerializationType", "WFTextTokenString"),
            "images unexpected envelope key": lambda w: params(w)["images"].__setitem__("unexpected", True),
            "images wrong reference type": lambda w: ref(w).__setitem__("Type", "ExtensionInput"),
            "images missing UUID": lambda w: ref(w).pop("OutputUUID"),
            "images malformed UUID": lambda w: ref(w).__setitem__("OutputUUID", "synthetic-invalid-identity"),
            "images missing name": lambda w: ref(w).pop("OutputName"),
            "images empty name": lambda w: ref(w).__setitem__("OutputName", ""),
            "images different name": lambda w: ref(w).__setitem__("OutputName", "differentProducerName"),
            "images unobserved conversion": lambda w: ref(w).__setitem__("Aggrandizements", []),
            "unobserved parameter": lambda w: params(w).__setitem__("unexpected", 1),
            "producer missing identity": lambda w: producer(w).pop("UUID"),
            "producer missing explicit name": lambda w: producer(w).pop("CustomOutputName"),
            "producer duplicate identity": lambda w: w["WFWorkflowActions"].insert(
                0, copy.deepcopy(w["WFWorkflowActions"][producer_index])),
            "producer after consumer": later_producer,
        }
        for label, mutate in mutations.items():
            changed = copy.deepcopy(workflow)
            mutate(changed)
            with self.subTest(mutation=label), self.assertRaises(adapter.GateError) as caught:
                adapter.verify_descriptors(plistlib.dumps(changed), self.rows, self.state, True, SELECTION)
            self.assertEqual("E_PARAMETER_WIRE", caught.exception.code)
        changed = copy.deepcopy(workflow)
        params(changed)["AppIntentDescriptor"]["ActionRequiresAppInstallation"] = True
        with self.assertRaises(adapter.GateError) as caught:
            adapter.verify_descriptors(plistlib.dumps(changed), self.rows, self.state, True, SELECTION)
        self.assertEqual("E_DESCRIPTOR", caught.exception.code)
        return list(mutations) + ["descriptor invented installation flag"]

    def test_legacy_unsupported_sources_reach_wire_guard_without_replacing_output(self):
        self._refused_mode("legacy")

    def test_v2_unsupported_sources_reach_wire_guard_without_replacing_output(self):
        self._refused_mode("v2")

    def _refused_mode(self, mode):
        fragment = self.snippet(mode)["sourceFragment"]
        invalid = [
            ("zero", source_for(mode, fragment.replace(", 1)", ", 0)"))),
            ("system-input", source_for(mode, NAME + "(ShortcutInput, 1)\n")),
        ]
        for kind, code in invalid:
            with self.subTest(mode=mode, kind=kind), tempfile.TemporaryDirectory() as tmp:
                source, output = Path(tmp) / "refused.cherri", Path(tmp) / "previous.shortcut"
                source.write_text(code)
                previous = b"PREVIOUS_OUTPUT_MUST_REMAIN"
                output.write_bytes(previous)
                with self.assertRaises(adapter.GateError) as caught:
                    adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state, True, SELECTION)
                self.assertEqual("E_PARAMETER_WIRE", caught.exception.code)
                self.assertEqual(previous, output.read_bytes())
                self.assertEqual(code.encode(), source.read_bytes())
                folder = evidence_directory("date-output-variant-refused-" + kind + "-" + mode)
                if folder is not None:
                    (folder / "source.cherri").write_bytes(source.read_bytes())
                    (folder / "previous-output.bin").write_bytes(output.read_bytes())
                    (folder / "receipt.json").write_text(json.dumps({
                        "status": "REFUSED", "mode": mode, "kind": kind, "code": caught.exception.code,
                        "sourceSha256": digest(source.read_bytes()), "previousOutputSha256": digest(previous),
                        "compilerSha256": digest(self.compiler.read_bytes()), "previousOutputPreserved": True,
                        "selectedParameterVariants": SELECTION, "nativeExecution": False
                    }, indent=2) + "\n")


if __name__ == "__main__":
    unittest.main()
