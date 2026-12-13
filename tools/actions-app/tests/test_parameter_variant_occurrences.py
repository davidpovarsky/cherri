"""Explicit occurrence selectors reuse native profiles and the original compiler."""
from __future__ import annotations

import ast
import contextlib
import copy
import hashlib
import io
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
from test_actions_consumers import CONSUMER, original_consumer_source
from test_public_native_examples import typed_plist_value, evidence_directory
from test_formatted_date_parameter_variant import previous_adapter_source, previous_native_source, encoded_json

IDENTIFIER = "com.sindresorhus.Actions.ApplyCaptureDateIntent"
NAME = "appActionsApplyCaptureDate"
VARIANT = "image-output"
OVERRIDE = {IDENTIFIER: {2: VARIANT}}
COLOR_ID = "com.sindresorhus.Actions.CreateColorImageIntent"
COLOR_VARIANT = "repeat-item-dimensions"
ORIGINAL_SHA256 = "612818d590ff0043a283293521b7ed4d8e76953ea866e1da014b15faaaef8753"
NATIVE_SHA256 = "d1799d190b7e7ba90e8d053ed3af8d2fefe6f921b1aa36ee59ca2fed02ed5994"
CONSUMER_SHA256 = "c2e083f63798413df41b1c804f7f31665de7deb504f1815290220d4411ac8465"
ORIGINAL_RECEIPT_KEYS = {
    "status", "mode", "sourceSha256", "metadataSha256", "discoverySha256",
    "librarySha256", "compilerSha256", "outputSha256", "providerActionCount",
    "observedParameterProfilesEnabled", "selectedParameterVariants",
    "nativeDescriptorsSha256", "signed", "imported", "executed", "nativeRuntimeVerified",
}
PROTECTED_FUNCTIONS = {
    "GateError": "4730c27d483b963d1de8c47c6a20537e4de008c6edc497220901bd6ea1db4a7e",
    "digest": "023173f23a5e41eb6c8caa692c6ee26575eb0f7ce03e91da099f35bbd3de939e",
    "load_source": "521eb0f1c6d6d96f8b47fe9c8062855e7e37cbd31f4c7a4bad59f52084f0dd10",
    "load_discovery": "59098d43b6dddccee88173e2a0f8570cbe913d3dbdc759b9ae41f9cc24dc0a76",
    "enumeration_index": "e5a7bbba92c84e8ee9ab3884a0223792d6deb0b2fccf6696a119e9d3b31908ce",
    "parameter_enumeration": "188627608086ee49b19882ee157c8fe8f2e7293bdc12b4e276cca57270a39f7f",
    "parameter_enum_values": "7f5d5794ca67f56d13743c07f4f7a0594087d575ec64cdade66be595c5fdb885",
    "parameter_facts": "09501b6d53eb8cd100eca0d517ae7fe34d8b2e60380dea878ad425d4dd777632",
    "load_native_descriptors": "eb2b6dd839d82cd575855e0001144a2b74dfc790a32db93807c1d3a126d647f8",
    "load_authoring_source": "335fb3150042c2f65789d81c16dc35d49e4eb74abac7700d3db870aa410d064c",
    "_parameter_profiles": "0ca7a02c3fe526ef38c66248098c5bdc5ae161cd01e9850be15b702abc26777e",
    "parameter_variant_profiles": "0ff3ea61f2dd3b6fbba2d1e898e87e9a110a7610a3ae99665da61c945befb754",
    "parameter_profiles": "98b3345a78dc5f57402ea68c2f85eb57c405be68677cdd65c087037493bcb3e0",
    "parse_parameter_variants": "8f9a1a37c421696229b41a8831599cad507f32dda5e512418250ab428c29c7cb",
    "enabled_parameter_profiles": "318eb900e4fb0f4016b11afcfc111da835b5da077cacd6447139a12dbee7139d",
    "version_parts": "ebc450ab119551401bec4b1eb0e04493349047ecf986ca6d146b47fc5a19ac2b",
    "available": "117ee42adade4c6b8870b7ae1148117982ee2c328fb31bfd77204b19c8c599ae",
    "provider_state": "99fccb8da1bcd3ed0bdbaf5605995b0f501d713267029fea74f53cc1dde7d597",
    "callable_name": "b53f6bd9c8ac5f015b4e6b47faeaa533ff8ebfd196ae356a5528b10e6dffa874",
    "catalog": "584752bdd7aa1198f60a9a1eb1548bdc754722ffda3e8e40fa32c3e4968b3053",
    "library": "bc1231fe41e19e9dfac98f4465f2b17fff09f00379b0878ff25bbf3d1b35944b",
    "verify_parameter_profile": "d859d7505b2f76ea1c761a02bcd4ad56a74b9adfb32eeae43da43d86c5151075",
    "repeat_contexts": "c4d520bf12558916d3aaf1d9256b43f0ee1dbb08aee94eae06f8cb47875462ab",
    "capture_provider": "6003ea0b941430169a523753678e329b9bd317d2c7a856ee3a5f69a887abc0d5"
}


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def mixed_source(mode):
    binding = "const" if mode == "legacy" else "let"
    # The original compiler automatically includes its basic actions.
    return ('text("Coverage context")\n' + binding +
            ' renamedImage = setName(ShortcutInput, "Coverage image")\n' +
            NAME + "(ShortcutInput, 1)\n" + NAME + "(renamedImage, 1)\n")


class OccurrenceSelectors(unittest.TestCase):
    def test_absent_and_empty_cli_selection_preserve_empty_mapping(self):
        self.assertEqual({}, adapter.parse_parameter_variant_occurrences(None))
        self.assertEqual({}, adapter.parse_parameter_variant_occurrences([]))

    def test_canonical_positive_ordinals_group_by_exact_identity(self):
        self.assertEqual({IDENTIFIER: {2: VARIANT, 12: VARIANT}},
                         adapter.parse_parameter_variant_occurrences([
                             IDENTIFIER + "@2=" + VARIANT, IDENTIFIER + "@12=" + VARIANT]))

    def test_duplicate_slot_is_rejected_even_when_variant_matches(self):
        for second in (VARIANT, "unobserved-variant"):
            with self.subTest(second=second), self.assertRaises(adapter.GateError) as caught:
                adapter.parse_parameter_variant_occurrences([
                    IDENTIFIER + "@2=" + VARIANT, IDENTIFIER + "@2=" + second])
            self.assertEqual("E_PARAMETER_OCCURRENCE", caught.exception.code)

    def test_noncanonical_or_missing_ordinals_are_rejected(self):
        for value in ("", "0", "-1", "+1", "01", "1.0", " 1", "1 ", "1e1", "١", "1_0"):
            with self.subTest(value=value), self.assertRaises(adapter.GateError) as caught:
                adapter.parse_parameter_variant_occurrences([IDENTIFIER + "@" + value + "=" + VARIANT])
            self.assertEqual("E_PARAMETER_OCCURRENCE", caught.exception.code)

    def test_separator_and_value_errors_are_rejected(self):
        for value in (IDENTIFIER, IDENTIFIER + "=image-output", "@1=image-output",
                      IDENTIFIER + "@1=", IDENTIFIER + "@1==image-output",
                      IDENTIFIER + "@1@2=image-output", None, 2, True):
            with self.subTest(value=value), self.assertRaises(adapter.GateError) as caught:
                adapter.parse_parameter_variant_occurrences([value])
            self.assertEqual("E_PARAMETER_OCCURRENCE", caught.exception.code)

    def test_cli_collection_type_is_not_coerced(self):
        for value in (IDENTIFIER + "@1=" + VARIANT, (), {}, True):
            with self.subTest(value=value), self.assertRaises(adapter.GateError) as caught:
                adapter.parse_parameter_variant_occurrences(value)
            self.assertEqual("E_PARAMETER_OCCURRENCE", caught.exception.code)


class OccurrenceContracts(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.rows, cls.state = adapter.load_authoring_source(), fixture_state()

    def resolve(self, occurrences=None, enabled=True, global_variants=None, rows=None, state=None):
        return adapter.parameter_occurrence_profiles(
            self.rows if rows is None else rows, self.state if state is None else state,
            enabled, global_variants, occurrences)

    def test_absent_option_does_not_add_preflight_or_profile_loading(self):
        with patch.object(adapter, "enabled_parameter_profiles", side_effect=AssertionError("unrequested profile read")):
            self.assertEqual({}, self.resolve(None, False))
            self.assertEqual({}, self.resolve({}, False))

    def test_occurrence_option_requires_existing_parameter_opt_in(self):
        with self.assertRaises(adapter.GateError) as caught:
            self.resolve(OVERRIDE, False)
        self.assertEqual("E_PARAMETER_VARIANT_DISABLED", caught.exception.code)

    def test_api_mapping_requires_strict_positive_integer_slots(self):
        invalid = [[], True, {IDENTIFIER: []}, {IDENTIFIER: {}}, {"": {1: VARIANT}},
                   {IDENTIFIER: {True: VARIANT}}, {IDENTIFIER: {1.0: VARIANT}},
                   {IDENTIFIER: {"1": VARIANT}}, {IDENTIFIER: {0: VARIANT}},
                   {IDENTIFIER: {-1: VARIANT}}, {IDENTIFIER: {1: ""}},
                   {IDENTIFIER: {1: None}}]
        for value in invalid:
            with self.subTest(value=value), self.assertRaises(adapter.GateError) as caught:
                self.resolve(value)
            self.assertEqual("E_PARAMETER_OCCURRENCE", caught.exception.code)

    def test_global_and_occurrence_selection_for_same_id_conflict(self):
        with self.assertRaises(adapter.GateError) as caught:
            self.resolve(OVERRIDE, global_variants={IDENTIFIER: VARIANT})
        self.assertEqual("E_PARAMETER_OCCURRENCE_CONFLICT", caught.exception.code)

    def test_unknown_profile_or_identity_cannot_create_a_call(self):
        for value in ({IDENTIFIER: {1: "unobserved-variant"}},
                      {"is.workflow.actions.text": {1: VARIANT}}):
            with self.subTest(value=value), self.assertRaises(adapter.GateError) as caught:
                self.resolve(value)
            self.assertEqual("E_PARAMETER_VARIANT", caught.exception.code)

    def test_only_one_eligible_original_action_row_may_be_selected(self):
        target = next(row for row in self.rows if row["shortcutActionIdentifier"] == IDENTIFIER)
        for rows in ([r for r in self.rows if r is not target], self.rows + [target]):
            with self.subTest(count=len(rows)), self.assertRaises(adapter.GateError) as caught:
                self.resolve(OVERRIDE, rows=rows)
            self.assertEqual("E_PARAMETER_VARIANT", caught.exception.code)
        with patch.object(adapter, "available", return_value=False):
            with self.assertRaises(adapter.GateError) as caught:
                self.resolve(OVERRIDE)
        self.assertEqual("E_PARAMETER_VARIANT", caught.exception.code)

    def test_existing_output_variant_preserves_default_and_declarations(self):
        default = adapter.parameter_profiles()[IDENTIFIER]
        selected = self.resolve(OVERRIDE)[IDENTIFIER][2]
        self.assertEqual("system-input-attachment", default["parameters"][0]["wireType"])
        self.assertEqual(adapter.parameter_variant_profiles()[IDENTIFIER][VARIANT], selected)
        for mode in ("legacy", "v2"):
            self.assertEqual(adapter.library(self.rows, self.state, mode, True),
                             adapter.library(self.rows, self.state, mode, True, {IDENTIFIER: VARIANT}))

    def test_unrelated_global_selection_keeps_original_library_compatibility(self):
        global_variants = {COLOR_ID: COLOR_VARIANT}
        self.assertEqual(VARIANT, self.resolve(OVERRIDE, global_variants=global_variants)[IDENTIFIER][2]["variantIdentifier"])
        for mode in ("legacy", "v2"):
            self.assertEqual(adapter.library(self.rows, self.state, mode, True, global_variants),
                             adapter.library(self.rows, self.state, mode, True,
                                             {**global_variants, IDENTIFIER: VARIANT}))

    def test_different_original_signature_is_rejected(self):
        with self.assertRaises(adapter.GateError) as caught:
            self.resolve({COLOR_ID: {1: COLOR_VARIANT}})
        self.assertEqual("E_PARAMETER_OCCURRENCE_SIGNATURE", caught.exception.code)

    def test_either_dialect_declaration_difference_is_causal(self):
        original = adapter.library
        for changed_mode in ("legacy", "v2"):
            def changed(rows, state, mode="legacy", enabled=False, variants=None):
                value = original(rows, state, mode, enabled, variants)
                return value + "// synthetic contract mutation\n" if mode == changed_mode and variants else value
            with self.subTest(mode=changed_mode), patch.object(adapter, "library", side_effect=changed):
                with self.assertRaises(adapter.GateError) as caught:
                    self.resolve(OVERRIDE)
                self.assertEqual("E_PARAMETER_OCCURRENCE_SIGNATURE", caught.exception.code)

    def test_incompatible_signature_fails_before_any_compiler_or_prepared_input(self):
        with tempfile.TemporaryDirectory() as temp:
            directory = Path(temp)
            compiler, source, output = directory / "process-double", directory / "input.cherri", directory / "output.shortcut"
            compiler.write_bytes(b"STATIC_PROCESS_DOUBLE")
            source.write_text(mixed_source("v2"))
            output.write_bytes(b"PREVIOUS_OUTPUT_MUST_REMAIN")
            before = {p.name: p.read_bytes() for p in directory.iterdir()}
            with patch.object(adapter.subprocess, "run", side_effect=AssertionError("compiler must not start")) as run:
                with self.assertRaises(adapter.GateError) as caught:
                    adapter.compile_source(compiler, source, output, "v2", self.rows, self.state, True,
                                           parameter_variant_occurrences={COLOR_ID: {1: COLOR_VARIANT}})
            self.assertEqual("E_PARAMETER_OCCURRENCE_SIGNATURE", caught.exception.code)
            run.assert_not_called()
            self.assertEqual(before, {p.name: p.read_bytes() for p in directory.iterdir()})

    def test_cli_forwards_parsed_occurrences_only_to_compile(self):
        argv = ["actions_app.py", "compile", "synthetic.cherri", "--output", "synthetic.shortcut",
                "--compiler", "synthetic-compiler", "--enable-actions-app", "--enable-observed-parameters",
                "--parameter-variant-at", IDENTIFIER + "@2=" + VARIANT]
        with patch.object(sys, "argv", argv), patch.object(adapter, "load_authoring_source", return_value=self.rows), \
                patch.object(adapter, "provider_state", return_value=self.state), \
                patch.object(adapter, "compile_source", return_value={"static": True}) as compile_mock, \
                contextlib.redirect_stdout(io.StringIO()):
            self.assertEqual(0, adapter.main())
        self.assertEqual(OVERRIDE, compile_mock.call_args.args[-1])
        with patch.object(sys, "argv", ["actions_app.py", "catalog", "--parameter-variant-at",
                                        IDENTIFIER + "@2=" + VARIANT]), contextlib.redirect_stderr(io.StringIO()):
            with self.assertRaises(SystemExit) as caught:
                adapter.main()
        self.assertEqual(2, caught.exception.code)

    def test_no_option_receipt_keys_remain_exact_with_static_process_double(self):
        # This unit control does not claim a real compiler or native execution.
        def produce(argv, **_kwargs):
            output = Path(next(a.removeprefix("--output=") for a in argv if a.startswith("--output=")))
            output.write_bytes(plistlib.dumps({"WFWorkflowActions": []}))
            return subprocess.CompletedProcess(argv, 0, "", "")
        with tempfile.TemporaryDirectory() as temp:
            directory = Path(temp)
            compiler, source, output = directory / "process-double", directory / "empty.cherri", directory / "empty.shortcut"
            compiler.write_bytes(b"STATIC_PROCESS_DOUBLE")
            source.write_text("// empty unit-control input\n")
            with patch.object(adapter.subprocess, "run", side_effect=produce) as run:
                for occurrences in (None, {}):
                    receipt = adapter.compile_source(compiler, source, output, "v2", self.rows, self.state,
                                                     parameter_variant_occurrences=occurrences)
                    self.assertEqual(ORIGINAL_RECEIPT_KEYS, set(receipt))
            self.assertEqual(2, run.call_count)
            self.assertEqual([], list(directory.glob(".cherri-actions-*")))

    def test_native_authority_original_consumer_and_24_functions_are_exact(self):
        source = previous_adapter_source().decode()
        definitions = {node.name: digest(ast.get_source_segment(source, node).encode())
                       for node in ast.parse(source).body if isinstance(node, (ast.FunctionDef, ast.ClassDef))}
        self.assertEqual(24, len(PROTECTED_FUNCTIONS))
        self.assertEqual(PROTECTED_FUNCTIONS, {name: definitions[name] for name in PROTECTED_FUNCTIONS})
        self.assertEqual(NATIVE_SHA256, digest(encoded_json(previous_native_source())))
        self.assertEqual("d4390ac5bb39b3f025f0ad55ddad052678ae9585c586168c2a2cfd07e2c1c062",
                         digest(adapter.SOURCE.read_bytes()))
        self.assertEqual("b7ae529497094cf7f7636802918a090118da7348a7a7c14c16358bf2e2d62c04",
                         digest(adapter.DISCOVERY.read_bytes()))
        self.assertEqual(CONSUMER_SHA256, digest(original_consumer_source()))


@unittest.skipUnless(os.environ.get("CHERRI_BIN"), "Qualified original compiler is required")
class OccurrenceCompiler(unittest.TestCase):
    def setUp(self):
        self.rows, self.state = adapter.load_authoring_source(), fixture_state()
        self.compiler = Path(os.environ["CHERRI_BIN"])
        expected = os.environ.get("CHERRI_ACTIONS_EXPECTED_COMPILER_SHA256")
        if expected:
            self.assertEqual(expected, digest(self.compiler.read_bytes()))

    def test_legacy_mixed_native_shapes(self):
        self._positive("legacy")

    def test_v2_mixed_native_shapes(self):
        self._positive("v2")

    def test_legacy_wrong_occurrence(self):
        self._refusal("legacy", "wrong-slot", {IDENTIFIER: {1: VARIANT}}, "E_PARAMETER_WIRE")

    def test_v2_wrong_occurrence(self):
        self._refusal("v2", "wrong-slot", {IDENTIFIER: {1: VARIANT}}, "E_PARAMETER_WIRE")

    def test_legacy_unconsumed_occurrence(self):
        self._refusal("legacy", "unused-slot", {IDENTIFIER: {2: VARIANT, 3: VARIANT}}, "E_PARAMETER_OCCURRENCE_UNUSED")

    def test_v2_unconsumed_occurrence(self):
        self._refusal("v2", "unused-slot", {IDENTIFIER: {2: VARIANT, 3: VARIANT}}, "E_PARAMETER_OCCURRENCE_UNUSED")

    def test_legacy_without_override(self):
        self._refusal("legacy", "no-override", None, "E_PARAMETER_WIRE")

    def test_v2_without_override(self):
        self._refusal("v2", "no-override", None, "E_PARAMETER_WIRE")

    def _positive(self, mode):
        code = mixed_source(mode)
        with tempfile.TemporaryDirectory() as temp:
            source, output = Path(temp) / "mixed.cherri", Path(temp) / "mixed.shortcut"
            source.write_text(code)
            receipt = adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state, True,
                                             parameter_variant_occurrences=OVERRIDE)
            retain_compiler_case("occurrences-" + mode, source, output, receipt)
            self.assertEqual(ORIGINAL_RECEIPT_KEYS | {"selectedParameterVariantOccurrences"}, set(receipt))
            self.assertEqual([{"nativeActionIdentifier": IDENTIFIER, "occurrence": 2, "variantIdentifier": VARIANT}],
                             receipt["selectedParameterVariantOccurrences"])
            self.assertEqual({}, receipt["selectedParameterVariants"])
            self.assertEqual(2, receipt["providerActionCount"])
            self.assertFalse(any(receipt[key] for key in ("signed", "imported", "executed", "nativeRuntimeVerified")))
            self.assertEqual(code.encode(), source.read_bytes())
            workflow = plistlib.loads(output.read_bytes())
            actions = workflow["WFWorkflowActions"]
            providers = [(i, a) for i, a in enumerate(actions) if a["WFWorkflowActionIdentifier"] == IDENTIFIER]
            self.assertEqual(2, len(providers))
            producers = [(i, a) for i, a in enumerate(actions)
                         if a.get("WFWorkflowActionParameters", {}).get("CustomOutputName") == "renamedImage"]
            self.assertEqual(1, len(producers))
            producer_index, producer = producers[0]
            self.assertLess(producer_index, providers[1][0])
            self.assertEqual("is.workflow.actions.setitemname", producer["WFWorkflowActionIdentifier"])
            original = Path(os.environ["CHERRI_ACTIONS_PUBLIC_ISSUES"]) / "316/original.shortcut"
            self.assertEqual(ORIGINAL_SHA256, digest(original.read_bytes()))
            native = plistlib.loads(original.read_bytes())["WFWorkflowActions"]
            comparisons = []
            for (index, action), native_index in zip(providers, (0, 4)):
                expected = copy.deepcopy(native[native_index]["WFWorkflowActionParameters"])
                expected.pop("UUID", None)
                expected.pop("CustomOutputName", None)
                if native_index == 4:
                    expected["images"]["Value"].update(
                        OutputUUID=producer["WFWorkflowActionParameters"]["UUID"],
                        OutputName=producer["WFWorkflowActionParameters"]["CustomOutputName"])
                actual = {key: value for key, value in action["WFWorkflowActionParameters"].items()
                          if key not in {"UUID", "CustomOutputName"}}
                self.assertEqual(typed_plist_value(expected), typed_plist_value(actual))
                self.assertIs(type(actual["setModificationDate"]), int)
                self.assertEqual(1, actual["setModificationDate"])
                self.assertNotIn("ActionRequiresAppInstallation", actual["AppIntentDescriptor"])
                comparisons.append({"sourceActionIndex": native_index, "compiledActionIndex": index,
                                    "expectedTypedSha256": digest(repr(typed_plist_value(expected)).encode()),
                                    "actualTypedSha256": digest(repr(typed_plist_value(actual)).encode()),
                                    "referenceMapping": "OutputUUID/OutputName only" if native_index == 4 else "none"})
            controls = self._ordinal_controls(workflow, providers, producer_index)
            folder = evidence_directory("occurrences-comparison-" + mode)
            if folder is not None:
                (folder / "receipt.json").write_text(json.dumps({
                    "mode": mode, "outputSha256": digest(output.read_bytes()),
                    "sourceSha256": ORIGINAL_SHA256, "comparisons": comparisons,
                    "actualProducerIndex": producer_index, "selectedOccurrences": receipt["selectedParameterVariantOccurrences"],
                    "rejectedControls": controls, "unrelatedActionOrderControlPassed": True,
                    "signed": False, "nativeExecution": False
                }, indent=2) + "\n")

    def _ordinal_controls(self, workflow, providers, producer_index):
        first, second = providers[0][0], providers[1][0]
        def params(value, index):
            return value["WFWorkflowActions"][index]["WFWorkflowActionParameters"]
        def swap(value):
            actions = value["WFWorkflowActions"]
            actions[first], actions[second] = actions[second], actions[first]
        def later_producer(value):
            producer = value["WFWorkflowActions"].pop(producer_index)
            value["WFWorkflowActions"].append(producer)
        mutations = {
            "swap native occurrences": (swap, "E_PARAMETER_WIRE"),
            "remove first native occurrence": (lambda w: w["WFWorkflowActions"].pop(first), "E_PARAMETER_WIRE"),
            "insert another default native occurrence": (
                lambda w: w["WFWorkflowActions"].insert(first, copy.deepcopy(w["WFWorkflowActions"][first])), "E_PARAMETER_WIRE"),
            "remove selected final occurrence": (lambda w: w["WFWorkflowActions"].pop(second), "E_PARAMETER_OCCURRENCE_UNUSED"),
            "replace default images with output": (
                lambda w: params(w, first).__setitem__("images", copy.deepcopy(params(w, second)["images"])), "E_PARAMETER_WIRE"),
            "replace selected images with system input": (
                lambda w: params(w, second).__setitem__("images", copy.deepcopy(params(w, first)["images"])), "E_PARAMETER_WIRE"),
            "selected integer Boolean": (lambda w: params(w, second).__setitem__("setModificationDate", True), "E_PARAMETER_WIRE"),
            "selected integer Real": (lambda w: params(w, second).__setitem__("setModificationDate", 1.0), "E_PARAMETER_WIRE"),
            "default integer metadata zero": (lambda w: params(w, first).__setitem__("setModificationDate", 0), "E_PARAMETER_WIRE"),
            "invented installation flag": (
                lambda w: params(w, second)["AppIntentDescriptor"].__setitem__("ActionRequiresAppInstallation", True), "E_DESCRIPTOR"),
            "producer follows consumer": (later_producer, "E_PARAMETER_WIRE"),
        }
        for label, (mutate, expected) in mutations.items():
            changed = copy.deepcopy(workflow)
            mutate(changed)
            with self.subTest(control=label), self.assertRaises(adapter.GateError) as caught:
                adapter.verify_descriptors(plistlib.dumps(changed), self.rows, self.state, True,
                                           parameter_variant_occurrences=OVERRIDE)
            self.assertEqual(expected, caught.exception.code)
        # Moving an unrelated builtin into the middle must not change the native ordinal.
        changed = copy.deepcopy(workflow)
        text_index = next(i for i, a in enumerate(changed["WFWorkflowActions"])
                          if a["WFWorkflowActionIdentifier"] == "is.workflow.actions.gettext")
        text_action = changed["WFWorkflowActions"].pop(text_index)
        changed["WFWorkflowActions"].insert(second - 1, text_action)
        self.assertEqual(2, adapter.verify_descriptors(plistlib.dumps(changed), self.rows, self.state, True,
                                                      parameter_variant_occurrences=OVERRIDE))
        return list(mutations)

    def _refusal(self, mode, label, occurrences, expected):
        code = mixed_source(mode)
        with tempfile.TemporaryDirectory() as temp:
            source, output = Path(temp) / "mixed.cherri", Path(temp) / "previous.shortcut"
            source.write_text(code)
            previous = b"PREVIOUS_OUTPUT_MUST_REMAIN"
            output.write_bytes(previous)
            with self.assertRaises(adapter.GateError) as caught:
                adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state, True,
                                       parameter_variant_occurrences=occurrences)
            self.assertEqual(expected, caught.exception.code)
            if expected == "E_PARAMETER_WIRE":
                self.assertIn("images", str(caught.exception))
            else:
                self.assertIn(IDENTIFIER + "@3", str(caught.exception))
            self.assertEqual(previous, output.read_bytes())
            self.assertEqual(code.encode(), source.read_bytes())
            self.assertEqual([], list(source.parent.glob(".cherri-actions-*")))
            folder = evidence_directory("occurrences-refused-" + label + "-" + mode)
            if folder is not None:
                (folder / "source.cherri").write_bytes(source.read_bytes())
                (folder / "previous-output.bin").write_bytes(output.read_bytes())
                (folder / "receipt.json").write_text(json.dumps({
                    "status": "REFUSED", "mode": mode, "case": label, "code": caught.exception.code,
                    "diagnostic": str(caught.exception), "sourceSha256": digest(source.read_bytes()),
                    "previousOutputSha256": digest(previous), "previousOutputPreserved": True,
                    "selectedParameterVariantOccurrences": occurrences, "nativeExecution": False
                }, indent=2) + "\n")



@unittest.skipUnless(os.environ.get("CHERRI_BIN") and os.environ.get("CHERRI_ACTIONS_ORIGINAL_MANIFEST"),
                     "Qualified compiler and original compatibility manifest are required")
class OccurrenceSkillShell(unittest.TestCase):
    def test_real_skill_legacy_entrypoint(self):
        self._shell_mode("legacy")

    def test_real_skill_v2_entrypoint(self):
        self._shell_mode("v2")

    def _shell_mode(self, mode):
        root = Path(__file__).resolve().parents[3]
        script = root / "skills/cherri-shortcuts/scripts/actions-app.sh"
        compiler = Path(os.environ["CHERRI_BIN"])
        manifest = Path(os.environ["CHERRI_ACTIONS_ORIGINAL_MANIFEST"])
        self.assertEqual("76d15bbc74fe010b1110eba291eee5d3f6934e5132caf824017d558c65a64ea0",
                         digest(manifest.read_bytes()))
        self.assertEqual("10b79140dbd3293faa67461b8178b26bf9e00765",
                         json.loads(manifest.read_text())["compilerCommit"])
        self.assertEqual(os.environ["CHERRI_ACTIONS_EXPECTED_COMPILER_SHA256"], digest(compiler.read_bytes()))
        self.assertEqual("1b7ddb4ea54e1e2d5c586e7776ee62c5aca1274bf7339ae4b4e1533f95a8336a",
                         digest(script.read_bytes()))
        self.assertEqual("04e339f1f0b4ddc1293631bb9b705395269d8ae72d521a9b0492f57c08783428",
                         digest((script.parent / "common.sh").read_bytes()))
        with tempfile.TemporaryDirectory() as temp:
            directory = Path(temp)
            source, output, inventory = directory / "mixed.cherri", directory / "mixed.shortcut", directory / "synthetic-provider.json"
            code = mixed_source(mode)
            source.write_text(code)
            inventory.write_text(json.dumps(fixture_state()))
            env = {key: value for key, value in os.environ.items() if not key.startswith("CHERRI_")}
            env.update(CHERRI_BIN=str(compiler), CHERRI_MANIFEST_FILE=str(manifest),
                       CHERRI_HOME=str(directory / "isolated-home"), TMPDIR=str(directory),
                       PYTHONDONTWRITEBYTECODE="1")
            command = ["/bin/sh", str(script), "compile", str(source), "--output", str(output),
                       "--mode", mode, "--enable-actions-app", "--provider-state", str(inventory),
                       "--platform", "macos", "--enable-observed-parameters",
                       "--parameter-variant-at", IDENTIFIER + "@2=" + VARIANT]
            result = subprocess.run(command, cwd=directory, env=env, capture_output=True, text=True, timeout=60)
            self.assertEqual(0, result.returncode, result.stdout + result.stderr)
            receipt = json.loads(result.stdout)
            self.assertEqual("COMPILED_UNSIGNED", receipt["status"])
            self.assertEqual(digest(compiler.read_bytes()), receipt["compilerSha256"])
            self.assertEqual(digest(output.read_bytes()), receipt["outputSha256"])
            self.assertEqual([{"nativeActionIdentifier": IDENTIFIER, "occurrence": 2, "variantIdentifier": VARIANT}],
                             receipt["selectedParameterVariantOccurrences"])
            self.assertEqual(2, receipt["providerActionCount"])
            self.assertEqual(code.encode(), source.read_bytes())
            self.assertFalse((directory / "isolated-home").exists())
            self.assertFalse(any(receipt[key] for key in ("signed", "imported", "executed", "nativeRuntimeVerified")))
            workflow = plistlib.loads(output.read_bytes())
            actions = workflow["WFWorkflowActions"]
            providers = [(index, action) for index, action in enumerate(actions)
                         if action["WFWorkflowActionIdentifier"] == IDENTIFIER]
            self.assertEqual(2, len(providers))
            producers = [(index, action) for index, action in enumerate(actions)
                         if action.get("WFWorkflowActionParameters", {}).get("CustomOutputName") == "renamedImage"]
            self.assertEqual(1, len(producers))
            producer_index, producer = producers[0]
            self.assertLess(producer_index, providers[1][0])
            original = Path(os.environ["CHERRI_ACTIONS_PUBLIC_ISSUES"]) / "316/original.shortcut"
            self.assertEqual(ORIGINAL_SHA256, digest(original.read_bytes()))
            native = plistlib.loads(original.read_bytes())["WFWorkflowActions"]
            comparisons = []
            for (_, action), native_index in zip(providers, (0, 4)):
                expected = copy.deepcopy(native[native_index]["WFWorkflowActionParameters"])
                expected.pop("UUID", None)
                expected.pop("CustomOutputName", None)
                if native_index == 4:
                    expected["images"]["Value"].update(
                        OutputUUID=producer["WFWorkflowActionParameters"]["UUID"],
                        OutputName=producer["WFWorkflowActionParameters"]["CustomOutputName"])
                actual = {key: value for key, value in action["WFWorkflowActionParameters"].items()
                          if key not in {"UUID", "CustomOutputName"}}
                self.assertEqual(typed_plist_value(expected), typed_plist_value(actual))
                comparisons.append({"sourceActionIndex": native_index,
                                    "expectedTypedSha256": digest(repr(typed_plist_value(expected)).encode()),
                                    "actualTypedSha256": digest(repr(typed_plist_value(actual)).encode()),
                                    "referenceMapping": "OutputUUID/OutputName only" if native_index == 4 else "none"})
            retain_compiler_case("occurrences-skill-shell-" + mode, source, output, receipt)
            folder = evidence_directory("occurrences-skill-shell-comparison-" + mode)
            if folder is not None:
                (folder / "provider.synthetic.json").write_bytes(inventory.read_bytes())
                (folder / "receipt.json").write_text(json.dumps({
                    "mode": mode, "command": command, "exitCode": result.returncode,
                    "stdoutSha256": digest(result.stdout.encode()), "stderrSha256": digest(result.stderr.encode()),
                    "manifestSha256": digest(manifest.read_bytes()), "compilerSha256": receipt["compilerSha256"],
                    "typedComparisons": comparisons, "syntheticProviderInventory": True,
                    "isolatedHomeCreated": False, "nativeExecution": False,
                    "originalShellNestedCommands": ["--capabilities-json", "compile"],
                    "nestedCommandInventoryBasis": "unchanged original shell/common/adapter source; parent and final products retained"
                }, indent=2) + "\n")


if __name__ == "__main__":
    unittest.main()
