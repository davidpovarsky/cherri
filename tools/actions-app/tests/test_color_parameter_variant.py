"""Explicit native Color Image variant; defaults and native runtime remain separate."""
from __future__ import annotations

import copy
import hashlib
import json
import os
from pathlib import Path
import plistlib
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

from test_actions_app import adapter, fixture_state, retain_compiler_case
from test_actions_consumers import CONSUMER
from test_public_native_examples import typed_plist_value, evidence_directory

IDENTIFIER = "com.sindresorhus.Actions.CreateColorImageIntent"
NAME = "appActionsCreateColorImage"
VARIANT = "repeat-item-dimensions"
SELECTION = {IDENTIFIER: VARIANT}
PRIOR_NATIVE_SHA256 = "ed62e119b92b2d01bd38346a352e9ace79f433f070a0d7344000e2f744d81ad0"
ORIGINAL_SHA256 = "dea0989ac03859654a7f50319ebbb28dc611b1981d8ba47fa67fcf5f3d591783"
MAIN_SHA256 = "d4390ac5bb39b3f025f0ad55ddad052678ae9585c586168c2a2cfd07e2c1c062"
DISCOVERY_SHA256 = "b7ae529497094cf7f7636802918a090118da7348a7a7c14c16358bf2e2d62c04"
BASELINE_PROFILES_SHA256 = "23e8ceae7856d4549b49d0878c0292f560ca15d568c0309b1ad1ba593e688044"
BASELINE_LIBRARIES = {
    ("legacy", False): "9fdcc75c036f5ca7c8b5cdbb1653abc70d640d61b2d001f602b54af3dc90374e",
    ("legacy", True): "b65a24f24e661edc3d7565aad095c99f38f9876e96467d5a739891e7c8dbc578",
    ("v2", False): "391548a694f3407c2d115c29a8a4180e3413895443f2090e1f14fd0f7435bdd2",
    ("v2", True): "582f9698088b80321492fe53030adf8dca988c87680afcfbbc02adc04c325981",
}
REPEAT_CONTEXT = ["is.workflow.actions.repeat.count", "is.workflow.actions.repeat.count",
                  "is.workflow.actions.repeat.each"]
PARAMETERS = [
    {"name": "color", "wireType": "repeat-item-text-token",
     "sourceGlobal": "RepeatItem3", "nativeVariableName": "Repeat Item 3"},
    {"name": "width", "wireType": "output-attachment"},
    {"name": "height", "wireType": "output-attachment"},
    {"name": "opacity", "wireType": "observed-real", "values": [1.0]},
]


def digest(value):
    return hashlib.sha256(value).hexdigest()


def encoded_json(value):
    return (json.dumps(value, sort_keys=True, indent=2, ensure_ascii=False) + "\n").encode()


def original_path():
    return Path(os.environ["CHERRI_ACTIONS_PUBLIC_ISSUES"]) / "214" / "original.shortcut"


def observation():
    return adapter.load_native_descriptors()["parameterVariants"][0]


def arguments():
    return {"color": {"system": "RepeatItem3"}, "width": {"reference": "dimension"},
            "height": {"reference": "dimension"}, "opacity": 1.0}


def source_for(mode, fragment, in_context=True):
    includes = "#include 'actions/text'\n#include 'actions/math'\n" if mode == "legacy" else ""
    binding = "const" if mode == "legacy" else "let"
    declarations = (includes + binding + ' dimension = calculate("abs(x)", 32)\n' +
                    binding + ' colors = list("FF0000")\n')
    if not in_context:
        return declarations + fragment
    repeat = "repeat _ for 1" if mode == "legacy" else "repeat 1"
    return (declarations + repeat + " {\n  " + repeat + " {\n    for color in colors {\n      " +
            fragment.rstrip() + "\n    }\n  }\n}\n")


class ColorVariantContract(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.rows, cls.state = adapter.load_authoring_source(), fixture_state()
        cls.default = adapter.catalog(cls.rows, cls.state, True)
        cls.selected = adapter.catalog(cls.rows, cls.state, True, SELECTION)

    def snippet(self, mode="v2", values=None, selected=True):
        return CONSUMER.selected_snippet(adapter, self.rows, self.state,
                                        self.selected if selected else self.default, NAME, mode,
                                        arguments() if values is None else values)

    def test_complete_prior_sixteen_object_and_original_metadata_are_exact(self):
        native = adapter.load_native_descriptors()
        self.assertEqual(16, len(native["observations"]))
        self.assertEqual([VARIANT], [row["variantIdentifier"] for row in native["parameterVariants"]
                                    if row["shortcutActionIdentifier"] == IDENTIFIER])
        prior = {key: value for key, value in native.items() if key != "parameterVariants"}
        self.assertEqual(PRIOR_NATIVE_SHA256, digest(encoded_json(prior)))
        self.assertEqual(MAIN_SHA256, digest(adapter.SOURCE.read_bytes()))
        self.assertEqual(DISCOVERY_SHA256, digest(adapter.DISCOVERY.read_bytes()))
        self.assertIsNone(native["providerVersionAtCreation"])
        self.assertFalse(native["nativeRuntimeVerified"])
        self.assertNotIn("OutputUUID", json.dumps(observation()))
        self.assertNotIn("downloadURL", json.dumps(observation()))

    def test_all_default_profiles_and_declaration_bytes_remain_exact(self):
        profiles = copy.deepcopy(adapter.parameter_profiles())
        for profile in profiles.values():
            self.assertEqual(adapter.NATIVE_DESCRIPTORS_SHA256, profile["sourceSha256"])
            profile["sourceSha256"] = PRIOR_NATIVE_SHA256
        # Independent pre-change producer output, not a second action catalog.
        self.assertEqual(BASELINE_PROFILES_SHA256,
                         digest((json.dumps(profiles, sort_keys=True, indent=2) + "\n").encode()))
        for (mode, enabled), expected in BASELINE_LIBRARIES.items():
            with self.subTest(mode=mode, parameters=enabled):
                self.assertEqual(expected, digest(adapter.library(self.rows, self.state, mode, enabled).encode()))

    def test_variant_uses_one_identity_and_never_changes_default_insertion(self):
        for catalog in (self.default, self.selected):
            self.assertEqual((227, 570, 108, 119, 10, 2, 17, 10),
                             tuple(catalog[k] for k in ("count", "parameterCount", "descriptorSourceCount",
                                   "discoveryOnlyCount", "observedParameterProfileCount", "observedParameterVariantCount",
                                   "callableCount", "parameterizedCallableCount")))
            matches = [row for row in catalog["actions"] if row["shortcutActionIdentifier"] == IDENTIFIER]
            self.assertEqual(1, len(matches))
            self.assertFalse(matches[0]["canInsert"])
            self.assertIsNone(matches[0]["insertionSnippet"])
            self.assertEqual(NAME, matches[0]["cherriName"])
            self.assertFalse(matches[0]["observedParameterVariants"][VARIANT]["nativeRuntimeVerified"])
        default = CONSUMER.selected_action(adapter, self.default, NAME)
        selected = CONSUMER.selected_action(adapter, self.selected, NAME)
        self.assertIsNone(default["selectedParameterVariant"])
        self.assertEqual(VARIANT, selected["selectedParameterVariant"])
        self.assertEqual(["color", "width", "height"],
                         [p["name"] for p in default["observedParameterProfile"]["parameters"]])
        self.assertEqual(PARAMETERS, selected["observedParameterProfile"]["parameters"])
        self.assertEqual(REPEAT_CONTEXT, selected["observedParameterProfile"]["requiredRepeatContext"])
        self.assertEqual(ORIGINAL_SHA256, selected["observedParameterProfile"]["sourceInputSha256"])
        self.assertEqual(20, selected["observedParameterProfile"]["sourceActionIndex"])

    def test_variant_requires_parameter_opt_in_before_generation(self):
        for generate in (lambda: adapter.catalog(self.rows, self.state, False, SELECTION),
                         lambda: adapter.library(self.rows, self.state, "legacy", False, SELECTION),
                         lambda: adapter.verify_descriptors(b"not a plist", self.rows, self.state, False, SELECTION)):
            with self.subTest(generate=generate), self.assertRaises(adapter.GateError) as caught:
                generate()
            self.assertEqual("E_PARAMETER_VARIANT_DISABLED", caught.exception.code)

    def test_variant_selection_requires_exact_native_id_and_unique_cli_key(self):
        self.assertEqual(SELECTION, adapter.parse_parameter_variants([IDENTIFIER + "=" + VARIANT]))
        for values in ([IDENTIFIER + "=" + VARIANT, IDENTIFIER + "=" + VARIANT],
                       ["=" + VARIANT], [IDENTIFIER + "="], [IDENTIFIER], [IDENTIFIER + "==" + VARIANT], "not-a-list"):
            with self.subTest(values=values), self.assertRaises(adapter.GateError) as caught:
                adapter.parse_parameter_variants(values)
            self.assertEqual("E_PARAMETER_VARIANT", caught.exception.code)
        for selected in ({NAME: VARIANT}, {"CreateColorImageIntent": VARIANT},
                         {IDENTIFIER: "unknown"}, {IDENTIFIER: True}, [], "not-a-mapping"):
            with self.subTest(selected=selected), self.assertRaises(adapter.GateError) as caught:
                adapter.parameter_profiles(selected)
            self.assertEqual("E_PARAMETER_VARIANT", caught.exception.code)

    def test_duplicate_or_changed_variant_identity_is_rejected(self):
        original = adapter.load_native_descriptors()
        for change in (
                lambda d: d["parameterVariants"].append(copy.deepcopy(d["parameterVariants"][0])),
                lambda d: d["parameterVariants"][0].update(variantIdentifier="not a selector"),
                lambda d: d["parameterVariants"][0].update(shortcutActionIdentifier=NAME),
                lambda d: d["parameterVariants"][0]["appIntentDescriptor"].update(ActionRequiresAppInstallation=True),
                lambda d: d.update(parameterVariants=None)):
            changed = copy.deepcopy(original)
            change(changed)
            with self.subTest(change=change), patch.object(adapter, "load_native_descriptors", return_value=changed):
                with self.assertRaises(adapter.GateError) as caught:
                    adapter.parameter_variant_profiles()
                self.assertEqual("E_PARAMETER_VARIANT", caught.exception.code)

    def test_real_evidence_does_not_accept_integer_boolean_or_nonfinite_values(self):
        for values in ([1], [True], ["1.0"], [], [1.0, 1.0], [float("nan")], [float("inf")]):
            changed = copy.deepcopy(adapter.load_native_descriptors())
            changed["parameterVariants"][0]["parameterWireProfile"]["parameters"][-1]["values"] = values
            with self.subTest(values=values), patch.object(adapter, "load_native_descriptors", return_value=changed):
                with self.assertRaises(adapter.GateError) as caught:
                    adapter.parameter_variant_profiles()
                self.assertEqual("E_PARAMETER_EVIDENCE", caught.exception.code)

    def test_repeat_evidence_cannot_promote_other_globals_or_contexts(self):
        mutations = [
            lambda p: p["parameters"][0].update(sourceGlobal="RepeatItem2"),
            lambda p: p["parameters"][0].update(nativeVariableName="Repeat Item 2"),
            lambda p: p.update(requiredRepeatContext=REPEAT_CONTEXT[:2]),
            lambda p: p.update(requiredRepeatContext=list(reversed(REPEAT_CONTEXT))),
            lambda p: p["parameters"][0].update(wireType="single-output-text-token"),
        ]
        for mutate in mutations:
            changed = copy.deepcopy(adapter.load_native_descriptors())
            mutate(changed["parameterVariants"][0]["parameterWireProfile"])
            with self.subTest(mutate=mutate), patch.object(adapter, "load_native_descriptors", return_value=changed):
                with self.assertRaises(adapter.GateError) as caught:
                    adapter.parameter_variant_profiles()
                self.assertEqual("E_PARAMETER_EVIDENCE", caught.exception.code)

    def test_metadata_default_remains_separate_from_required_real_argument(self):
        default = CONSUMER.describe_action(adapter, self.default, NAME)
        selected = CONSUMER.describe_action(adapter, self.selected, NAME)
        self.assertEqual(default["parameterMetadata"], selected["parameterMetadata"])
        old = next(p for p in default["parameterDetails"] if p["name"] == "opacity")
        new = next(p for p in selected["parameterDetails"] if p["name"] == "opacity")
        self.assertFalse(old["requiredForObservedProfile"])
        self.assertIsNone(old["observedWireProfile"])
        self.assertFalse(new["metadataOptional"])
        self.assertEqual({"double": {"wrapper": 1}}, new["defaultValueMetadata"])
        self.assertEqual(PARAMETERS[-1], new["observedWireProfile"])
        self.assertTrue(new["requiredForObservedProfile"])
        self.assertFalse(selected["metadataDefaultsAreWireDefaults"])
        self.assertFalse(selected["nativeRuntimeVerified"])

    def test_selected_snippet_requires_context_and_named_producers(self):
        for mode in ("legacy", "v2"):
            with self.subTest(mode=mode):
                result = self.snippet(mode)
                call = NAME + "(" + ('f' if mode == "v2" else '') + '"{RepeatItem3}", dimension, dimension, 1.0)'
                self.assertEqual(call, result["insertionSnippet"])
                self.assertEqual(["dimension"], result["requiredBindings"])
                self.assertEqual(REPEAT_CONTEXT, result["requiredRepeatContext"])
                self.assertFalse(result["sourceControlFlowVerified"])
                self.assertFalse(result["sourceBindingsVerified"])
                self.assertIsNone(result["standaloneSource"])
                self.assertIn("variable width: 'width'", result["declarations"])
                self.assertIn("variable height: 'height'", result["declarations"])
                self.assertIn("float opacity: 'opacity'", result["declarations"])
                self.assertNotIn("?opacity", result["declarations"])
                self.assertEqual(1, result["declarations"].count("action '" + IDENTIFIER + "'"))
                self.assertNotIn("rawAction", result["declarations"])
                self.assertNotIn("OutputUUID", result["declarations"])
                self.assertTrue(result["action"]["appIntentDescriptor"]["ActionRequiresAppInstallation"])

    def test_default_snippet_keeps_three_original_arguments(self):
        values = {"color": {"reference": "color"}, "width": "32", "height": "32"}
        for mode in ("legacy", "v2"):
            result = self.snippet(mode, values, False)
            self.assertEqual(NAME + "(" + ('f' if mode == "v2" else '') + '"{color}", "32", "32")',
                             result["insertionSnippet"])
            self.assertNotIn("opacity", result["declarations"])
            self.assertNotIn("requiredRepeatContext", result)
            self.assertIn("text width: 'width'", result["declarations"])

    def test_observed_real_argument_is_not_coerced(self):
        for value in (1, True, "1.0", None, 0.5, 0.0, -0.0, float("nan"), float("inf")):
            values = arguments()
            values["opacity"] = value
            for mode in ("legacy", "v2"):
                with self.subTest(mode=mode, value=value), self.assertRaises(adapter.GateError) as caught:
                    self.snippet(mode, values)
                self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)

    def test_system_and_dimension_arguments_are_explicit_and_closed(self):
        variants = []
        for value in ("RepeatItem3", {"reference": "RepeatItem3"}, {"system": "RepeatItem2"},
                      {"system": "CurrentDate"}, {"system": "RepeatItem3", "extra": True}):
            variants.append({**arguments(), "color": value})
        for key in ("width", "height"):
            for value in ("32", 32, {"system": "ShortcutInput"}, {"reference": "not a source identifier"}):
                variants.append({**arguments(), key: value})
        variants += [{k: v for k, v in arguments().items() if k != "opacity"},
                     {**arguments(), "unobserved": 1}]
        for values in variants:
            with self.subTest(values=values), self.assertRaises(adapter.GateError) as caught:
                self.snippet(values=values)
            self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)

    def test_profile_shapes_cannot_be_used_without_selecting_the_variant(self):
        with self.assertRaises(adapter.GateError) as caught:
            self.snippet(selected=False)
        self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)
        with self.assertRaises(adapter.GateError) as caught:
            self.snippet(values={"color": {"reference": "color"}, "width": "32", "height": "32"})
        self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)

    def test_metadata_selection_does_not_activate_a_provider(self):
        catalog = adapter.catalog(self.rows, None, True, SELECTION)
        selected = CONSUMER.selected_action(adapter, catalog, NAME)
        self.assertFalse(selected["canCompileWithParameters"])
        self.assertFalse(selected["canInsert"])
        with self.assertRaises(adapter.GateError) as caught:
            CONSUMER.selected_snippet(adapter, self.rows, None, catalog, NAME, "v2", arguments())
        self.assertEqual("E_PROVIDER_DISABLED", caught.exception.code)

    def test_consumer_cli_reads_the_selected_shared_variant(self):
        command = [sys.executable, "-B", str(Path(CONSUMER.__file__)), "describe", NAME,
                   "--enable-observed-parameters", "--parameter-variant", IDENTIFIER + "=" + VARIANT]
        process = subprocess.run(command, capture_output=True, text=True, timeout=30)
        self.assertEqual(0, process.returncode, process.stderr)
        data = json.loads(process.stdout)
        self.assertEqual(VARIANT, data["action"]["selectedParameterVariant"])
        self.assertEqual(1, data["catalog"]["observedParameterVariantCount"])
        self.assertFalse(data["catalog"]["providerEnabled"])
        self.assertFalse(data["action"]["canCompileWithParameters"])

    def test_consumer_cli_returns_nonstandalone_fragment_under_existing_activation(self):
        with tempfile.TemporaryDirectory() as tmp:
            inventory = Path(tmp) / "synthetic-provider.json"
            inventory.write_text(json.dumps(self.state))
            command = [sys.executable, "-B", str(Path(CONSUMER.__file__)), "snippet", NAME, "--mode", "legacy",
                       "--enable-actions-app", "--provider-state", str(inventory), "--enable-observed-parameters",
                       "--parameter-variant", IDENTIFIER + "=" + VARIANT, "--arguments-json", json.dumps(arguments())]
            process = subprocess.run(command, capture_output=True, text=True, timeout=30)
            self.assertEqual(0, process.returncode, process.stderr)
            data = json.loads(process.stdout)
            self.assertEqual(REPEAT_CONTEXT, data["requiredRepeatContext"])
            self.assertIsNone(data["standaloneSource"])
            self.assertIn('"{RepeatItem3}"', data["insertionSnippet"])

    def test_reference_still_has_one_action_row(self):
        text = CONSUMER.reference(self.selected, IDENTIFIER)
        self.assertEqual(1, text.count(NAME))
        self.assertEqual(1, len(CONSUMER.search_catalog(self.selected, IDENTIFIER)))


@unittest.skipUnless(os.environ.get("CHERRI_ACTIONS_PUBLIC_ISSUES"), "Retained public issue original is required")
class ColorVariantOriginal(unittest.TestCase):
    def test_original_native_parameter_types_and_source_joins(self):
        raw = original_path().read_bytes()
        self.assertEqual(ORIGINAL_SHA256, digest(raw))
        workflow = plistlib.loads(raw)
        self.assertEqual(38, len(workflow["WFWorkflowActions"]))
        native = observation()
        action = workflow["WFWorkflowActions"][20]
        params = action["WFWorkflowActionParameters"]
        self.assertEqual(IDENTIFIER, action["WFWorkflowActionIdentifier"])
        self.assertEqual(typed_plist_value(native["appIntentDescriptor"]),
                         typed_plist_value(params["AppIntentDescriptor"]))
        self.assertEqual(set(native["observedParameterKeys"]), set(params) - {"AppIntentDescriptor", "UUID"})
        self.assertIs(type(params["opacity"]), float)
        self.assertEqual(1.0.hex(), params["opacity"].hex())
        self.assertEqual({"WFSerializationType": "WFTextTokenString",
                          "Value": {"string": "\ufffc", "attachmentsByRange":
                                    {"{0, 1}": {"Type": "Variable", "VariableName": "Repeat Item 3"}}}},
                         params["color"])
        for field in ("width", "height"):
            attachment = params[field]
            self.assertEqual({"Value", "WFSerializationType"}, set(attachment))
            self.assertEqual("WFTextTokenAttachment", attachment["WFSerializationType"])
            self.assertEqual({"Type", "OutputName", "OutputUUID"}, set(attachment["Value"]))
            self.assertEqual("ActionOutput", attachment["Value"]["Type"])
            referenced = [i for i, a in enumerate(workflow["WFWorkflowActions"])
                          if a.get("WFWorkflowActionParameters", {}).get("UUID") == attachment["Value"]["OutputUUID"]]
            self.assertEqual([12], referenced)
            self.assertEqual("is.workflow.actions.math", workflow["WFWorkflowActions"][12]["WFWorkflowActionIdentifier"])
        self.assertEqual(native["publicSource"]["issueRecordSha256"],
                         digest((original_path().parent / "issue.original.json").read_bytes()))
        self.assertEqual(native["publicSource"]["recordSha256"],
                         digest((original_path().parent / "icloud-record.original.json").read_bytes()))
        self.assertEqual(workflow["WFWorkflowClientVersion"], native["publicSource"]["workflowClientVersion"])
        self.assertNotIn("ActionRequiresAppInstallation", params["AppIntentDescriptor"])
        row = next(r for r in adapter.load_source() if r["shortcutActionIdentifier"] == IDENTIFIER)
        self.assertTrue(row["appIntentDescriptor"]["ActionRequiresAppInstallation"])

    def test_original_open_context_and_group_closure_preserve_end_kind_difference(self):
        raw = original_path().read_bytes()
        self.assertEqual(ORIGINAL_SHA256, digest(raw))
        workflow = plistlib.loads(raw)
        stack, seen, pairs, at_action = [], set(), [], None
        for index, action in enumerate(workflow["WFWorkflowActions"]):
            if index == 20:
                at_action = list(stack)
            kind = action["WFWorkflowActionIdentifier"]
            if kind not in set(REPEAT_CONTEXT):
                continue
            params = action["WFWorkflowActionParameters"]
            self.assertIs(type(params["WFControlFlowMode"]), int)
            group = params["GroupingIdentifier"]
            self.assertIs(type(group), str)
            if params["WFControlFlowMode"] == 0:
                self.assertNotIn(group.casefold(), seen)
                seen.add(group.casefold())
                stack.append((kind, group, index))
            else:
                self.assertEqual(2, params["WFControlFlowMode"])
                begin_kind, begin_group, begin_index = stack.pop()
                self.assertEqual(begin_group, group)
                pairs.append((begin_index, index, begin_kind, kind))
        self.assertEqual([], stack)
        self.assertEqual(REPEAT_CONTEXT, [kind for kind, _, _ in at_action])
        self.assertEqual([13, 14, 19], [index for _, _, index in at_action])
        # The original export uses an each end for one count begin. Preserve
        # that evidence; only newly authored compiler output has the stricter
        # matching-kind requirement enforced by the provider guard.
        self.assertEqual([
            (19, 22, "is.workflow.actions.repeat.each", "is.workflow.actions.repeat.each"),
            (14, 30, "is.workflow.actions.repeat.count", "is.workflow.actions.repeat.each"),
            (13, 35, "is.workflow.actions.repeat.count", "is.workflow.actions.repeat.count"),
        ], pairs)


@unittest.skipUnless(os.environ.get("CHERRI_BIN"), "Qualified original compiler is required")
class ColorVariantCompiler(unittest.TestCase):
    def setUp(self):
        self.rows, self.state = adapter.load_authoring_source(), fixture_state()
        self.catalog = adapter.catalog(self.rows, self.state, True, SELECTION)
        self.compiler = Path(os.environ["CHERRI_BIN"])
        expected = os.environ.get("CHERRI_ACTIONS_EXPECTED_COMPILER_SHA256")
        if expected:
            self.assertEqual(expected, digest(self.compiler.read_bytes()))

    def snippet(self, mode):
        return CONSUMER.selected_snippet(adapter, self.rows, self.state, self.catalog, NAME, mode, arguments())

    def test_legacy_compiles_selected_variant_and_rejects_causal_mutations(self):
        self._compile_mode("legacy")

    def test_v2_compiles_selected_variant_and_rejects_causal_mutations(self):
        self._compile_mode("v2")

    def _compile_mode(self, mode):
        snippet = self.snippet(mode)
        code = source_for(mode, snippet["sourceFragment"])
        with tempfile.TemporaryDirectory() as tmp:
            source, output = Path(tmp) / "color.cherri", Path(tmp) / "color.shortcut"
            source.write_text(code)
            receipt = adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state, True, SELECTION)
            retain_compiler_case("color-variant-" + mode, source, output, receipt)
            workflow = plistlib.loads(output.read_bytes())
            actions = workflow["WFWorkflowActions"]
            providers = [(i, a) for i, a in enumerate(actions) if a["WFWorkflowActionIdentifier"] == IDENTIFIER]
            self.assertEqual(1, len(providers))
            index, action = providers[0]
            producers = [(i, a) for i, a in enumerate(actions)
                         if a.get("WFWorkflowActionParameters", {}).get("CustomOutputName") == "dimension"]
            self.assertEqual(1, len(producers))
            producer_index, producer = producers[0]
            self.assertLess(producer_index, index)
            self.assertEqual("is.workflow.actions.math", producer["WFWorkflowActionIdentifier"])
            original = original_path().read_bytes()
            self.assertEqual(ORIGINAL_SHA256, digest(original))
            expected = copy.deepcopy(plistlib.loads(original)["WFWorkflowActions"][20]["WFWorkflowActionParameters"])
            expected.pop("UUID", None)
            expected.pop("CustomOutputName", None)
            # Newly authored calls retain original99 descriptor authority.
            expected["AppIntentDescriptor"] = next(r["appIntentDescriptor"] for r in self.rows
                                                   if r["shortcutActionIdentifier"] == IDENTIFIER)
            producer_params = producer["WFWorkflowActionParameters"]
            for field in ("width", "height"):
                expected[field]["Value"].update(OutputUUID=producer_params["UUID"],
                                                OutputName=producer_params["CustomOutputName"])
            actual = {k: v for k, v in action["WFWorkflowActionParameters"].items()
                      if k not in {"UUID", "CustomOutputName"}}
            self.assertEqual(typed_plist_value(expected), typed_plist_value(actual))
            self.assertIs(type(actual["opacity"]), float)
            self.assertEqual(REPEAT_CONTEXT, adapter.repeat_contexts(actions)[index])
            self.assertEqual(SELECTION, receipt["selectedParameterVariants"])
            self.assertFalse(receipt["nativeRuntimeVerified"])
            controls = self._reject_mutations(workflow)
            folder = evidence_directory("color-variant-comparison-" + mode)
            if folder is not None:
                (folder / "receipt.json").write_text(json.dumps({
                    "mode": mode, "outputSha256": digest(output.read_bytes()),
                    "originalSourceSha256": ORIGINAL_SHA256, "originalActionIndex": 20,
                    "expectedTypedSha256": digest(repr(typed_plist_value(expected)).encode()),
                    "actualTypedSha256": digest(repr(typed_plist_value(actual)).encode()),
                    "exactTypedParameters": True, "referenceMapping": {
                        "nativeProducerIndex": 12, "compiledProducerIndex": producer_index,
                        "fields": ["width", "height"], "scope": "OutputUUID/OutputName only"},
                    "descriptorAuthority": "original99 authoring; native omission retained separately",
                    "strictRealOne": True, "requiredRepeatContext": REPEAT_CONTEXT,
                    "rejectedMutations": controls, "signed": False, "nativeExecution": False
                }, indent=2) + "\n")

    def _reject_mutations(self, workflow):
        def acts(w):
            return w["WFWorkflowActions"]

        def p(w):
            return next(a["WFWorkflowActionParameters"] for a in acts(w)
                        if a["WFWorkflowActionIdentifier"] == IDENTIFIER)

        def dimension(w):
            return next(a for a in acts(w) if a.get("WFWorkflowActionParameters", {}).get("CustomOutputName") == "dimension")

        def starts(w):
            return [a for a in acts(w) if a["WFWorkflowActionIdentifier"] in set(REPEAT_CONTEXT)
                    and a["WFWorkflowActionParameters"]["WFControlFlowMode"] == 0]

        def ends(w):
            return [a for a in acts(w) if a["WFWorkflowActionIdentifier"] in set(REPEAT_CONTEXT)
                    and a["WFWorkflowActionParameters"]["WFControlFlowMode"] == 2]

        def token(w):
            return p(w)["color"]["Value"]["attachmentsByRange"]["{0, 1}"]

        def late_producer(w):
            value = dimension(w)
            acts(w).remove(value)
            acts(w).append(value)

        def duplicate_producer(w):
            value = copy.deepcopy(dimension(w))
            value["WFWorkflowActionParameters"]["UUID"] = value["WFWorkflowActionParameters"]["UUID"].swapcase()
            acts(w).append(value)

        def wrong_context(w):
            for action in (starts(w)[2], ends(w)[0]):
                action["WFWorkflowActionIdentifier"] = "is.workflow.actions.repeat.count"

        def outside_each(w):
            provider = next(a for a in acts(w) if a["WFWorkflowActionIdentifier"] == IDENTIFIER)
            acts(w).remove(provider)
            end = ends(w)[0]
            acts(w).insert(acts(w).index(end) + 1, provider)

        mutations = []
        for label, value in (("integer", 1), ("boolean", True), ("text", "1.0"), ("different-real", 0.5),
                             ("nonfinite", float("inf")), ("nan", float("nan"))):
            mutations.append(("opacity-" + label, lambda w, v=value: p(w).update(opacity=v)))
        mutations += [
            ("wrong-repeat-item", lambda w: token(w).update(VariableName="Repeat Item 2")),
            ("wrong-variable-type", lambda w: token(w).update(Type="ActionOutput")),
            ("extra-variable-key", lambda w: token(w).update(Aggrandizements=[])),
            ("mixed-text", lambda w: p(w)["color"]["Value"].update(string="x\ufffc")),
            ("wrong-range", lambda w: p(w)["color"]["Value"].update(
                attachmentsByRange={"{1, 1}": copy.deepcopy(token(w))})),
            ("width-string", lambda w: p(w).update(width="32")),
            ("height-string", lambda w: p(w).update(height="32")),
            ("unnamed-producer", lambda w: dimension(w)["WFWorkflowActionParameters"].pop("CustomOutputName")),
            ("wrong-output-name", lambda w: p(w)["width"]["Value"].update(OutputName="different")),
            ("missing-output-producer", lambda w: p(w)["width"]["Value"].update(
                OutputUUID=starts(w)[0]["WFWorkflowActionParameters"]["GroupingIdentifier"])),
            ("late-output-producer", late_producer),
            ("duplicate-output-producer", duplicate_producer),
            ("extra-parameter", lambda w: p(w).update(unobserved=True)),
            ("missing-opacity", lambda w: p(w).pop("opacity")),
            ("changed-descriptor-flag", lambda w: p(w)["AppIntentDescriptor"].update(ActionRequiresAppInstallation=False)),
            ("missing-descriptor-flag", lambda w: p(w)["AppIntentDescriptor"].pop("ActionRequiresAppInstallation")),
            ("missing-repeat-begin", lambda w: acts(w).remove(starts(w)[0])),
            ("missing-repeat-end", lambda w: acts(w).remove(ends(w)[-1])),
            ("boolean-repeat-mode", lambda w: starts(w)[0]["WFWorkflowActionParameters"].update(WFControlFlowMode=False)),
            ("reused-repeat-group", lambda w: starts(w)[1]["WFWorkflowActionParameters"].update(
                GroupingIdentifier=starts(w)[0]["WFWorkflowActionParameters"]["GroupingIdentifier"].swapcase())),
            ("misnested-repeat-end", lambda w: ends(w)[0]["WFWorkflowActionParameters"].update(
                GroupingIdentifier=ends(w)[1]["WFWorkflowActionParameters"]["GroupingIdentifier"])),
            ("balanced-wrong-context", wrong_context),
            ("action-outside-each", outside_each),
        ]
        rejected = []
        for label, mutate in mutations:
            changed = copy.deepcopy(workflow)
            mutate(changed)
            with self.subTest(mutation=label), self.assertRaises(adapter.GateError) as caught:
                adapter.verify_descriptors(plistlib.dumps(changed, fmt=plistlib.FMT_BINARY),
                                           self.rows, self.state, True, SELECTION)
            self.assertIn(caught.exception.code, {"E_PARAMETER_WIRE", "E_PARAMETER_CONTEXT", "E_DESCRIPTOR"})
            rejected.append({"mutation": label, "code": caught.exception.code})
        return rejected

    def test_legacy_invalid_sources_reach_wire_guard_and_preserve_output(self):
        self._refused_mode("legacy")

    def test_v2_invalid_sources_reach_wire_guard_and_preserve_output(self):
        self._refused_mode("v2")

    def _refused_mode(self, mode):
        snippet = self.snippet(mode)
        invalid = [
            ("real", source_for(mode, snippet["sourceFragment"].replace(", 1.0)", ", 0.5)"))),
            ("context", source_for(mode, snippet["sourceFragment"], in_context=False)),
        ]
        for kind, code in invalid:
            with self.subTest(mode=mode, kind=kind), tempfile.TemporaryDirectory() as tmp:
                source, output = Path(tmp) / "refused.cherri", Path(tmp) / "previous.shortcut"
                source.write_text(code)
                previous = b"previous output is preserved by the adapter"
                output.write_bytes(previous)
                with self.assertRaises(adapter.GateError) as caught:
                    adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state, True, SELECTION)
                self.assertEqual("E_PARAMETER_WIRE", caught.exception.code)
                self.assertEqual(previous, output.read_bytes())
                folder = evidence_directory("color-variant-refused-" + kind + "-" + mode)
                if folder is not None:
                    (folder / "source.cherri").write_bytes(source.read_bytes())
                    (folder / "previous-output.bin").write_bytes(output.read_bytes())
                    (folder / "receipt.json").write_text(json.dumps({
                        "status": "REFUSED", "mode": mode, "kind": kind, "code": caught.exception.code,
                        "sourceSha256": digest(source.read_bytes()), "previousOutputSha256": digest(previous),
                        "compilerSha256": digest(self.compiler.read_bytes()), "previousOutputPreserved": True,
                        "selectedParameterVariants": SELECTION, "nativeExecution": False
                    }, indent=2) + "\n")
