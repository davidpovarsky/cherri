"""Observed formatted CurrentDate variant through original Actions authoring paths."""
from __future__ import annotations

import ast
import copy
import hashlib
import json
import os
from pathlib import Path
import plistlib
import subprocess
import tempfile
import unittest
from unittest.mock import patch

from test_actions_app import adapter, fixture_state, retain_compiler_case
from test_actions_consumers import CONSUMER, original_consumer_source, consumer_before_formatted_extension
from test_public_native_examples import typed_plist_value, evidence_directory

IDENTIFIER = "com.sindresorhus.Actions.SetImageCaptureDate"
NAME = "appActionsSetImageCaptureDate"
VARIANT = "formatted-current-date-image-output"
SELECTION = {IDENTIFIER: VARIANT}
OCCURRENCES = {IDENTIFIER: {2: VARIANT}}
PRIOR_NATIVE_SHA256 = "d1799d190b7e7ba90e8d053ed3af8d2fefe6f921b1aa36ee59ca2fed02ed5994"
PRIOR_ADAPTER_SHA256 = "67e66c164cca3050e00c09422052efd63cdfb4c503e9d2ba4a6f79c7a61b8cd2"
PRIOR_CONSUMER_SHA256 = "0fc1035bd4e704fba9b21db2360b6069f8438e29b4c2359cd18ffad2fac39440"
ORIGINAL_CONSUMER_SHA256 = "c2e083f63798413df41b1c804f7f31665de7deb504f1815290220d4411ac8465"
ORIGINAL_SHA256 = "612818d590ff0043a283293521b7ed4d8e76953ea866e1da014b15faaaef8753"
MAIN_SHA256 = "d4390ac5bb39b3f025f0ad55ddad052678ae9585c586168c2a2cfd07e2c1c062"
DISCOVERY_SHA256 = "b7ae529497094cf7f7636802918a090118da7348a7a7c14c16358bf2e2d62c04"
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

# Exact reviewed source delta for historical-byte witnesses, not a wire encoder.
ADAPTER_EXTENSION_REPLACEMENTS = [
    {
        "old": "                                             \"observed-real\", \"repeat-item-text-token\"}:",
        "new": "                                             \"observed-real\", \"repeat-item-text-token\",\n                                             \"formatted-current-date-text-token\"}:"
    },
    {
        "old": "            if parameter[\"wireType\"] == \"observed-real\":",
        "new": "            if parameter[\"wireType\"] == \"formatted-current-date-text-token\":\n                reference = parameter.get(\"nativeReference\")\n                if (type(reference) is not dict or set(reference) != {\"Type\", \"Aggrandizements\"}\n                        or reference[\"Type\"] != \"CurrentDate\"\n                        or type(reference[\"Aggrandizements\"]) is not list\n                        or len(reference[\"Aggrandizements\"]) != 1):\n                    raise GateError(\"E_PARAMETER_EVIDENCE\", \"The formatted date profile lacks its exact native system reference\")\n                date_format = reference[\"Aggrandizements\"][0]\n                if (type(date_format) is not dict\n                        or set(date_format) != {\"Type\", \"WFDateFormatStyle\", \"WFISO8601IncludeTime\"}\n                        or date_format[\"Type\"] != \"WFDateFormatVariableAggrandizement\"\n                        or date_format[\"WFDateFormatStyle\"] != \"RFC 2822\"\n                        or date_format[\"WFISO8601IncludeTime\"] is not False):\n                    raise GateError(\"E_PARAMETER_EVIDENCE\", \"The formatted date profile lacks its observed format and Boolean false\")\n            if parameter[\"wireType\"] == \"observed-real\":"
    },
    {
        "old": "        elif kind in {\"system-input-attachment\", \"current-date-text-token\", \"repeat-item-text-token\"}:",
        "new": "        elif kind in {\"system-input-attachment\", \"current-date-text-token\", \"repeat-item-text-token\",\n                      \"formatted-current-date-text-token\"}:"
    },
    {
        "old": "                         and repeat_context == profile[\"requiredRepeatContext\"])\n            else:\n                expected = \"CurrentDate\" if kind == \"current-date-text-token\" else \"ExtensionInput\"",
        "new": "                         and repeat_context == profile[\"requiredRepeatContext\"])\n            elif kind == \"formatted-current-date-text-token\":\n                expected = parameter[\"nativeReference\"]\n                valid = (valid and type(reference) is dict and set(reference) == set(expected)\n                         and reference[\"Type\"] == expected[\"Type\"])\n                if valid:\n                    transforms = reference[\"Aggrandizements\"]\n                    expected_format = expected[\"Aggrandizements\"][0]\n                    valid = (type(transforms) is list and len(transforms) == 1\n                             and type(transforms[0]) is dict and set(transforms[0]) == set(expected_format))\n                    if valid:\n                        valid = all(type(transforms[0][key]) is type(value) and transforms[0][key] == value\n                                    for key, value in expected_format.items())\n            else:\n                expected = \"CurrentDate\" if kind == \"current-date-text-token\" else \"ExtensionInput\""
    }
]


def digest(data):
    return hashlib.sha256(data).hexdigest()


def encoded_json(value):
    return (json.dumps(value, sort_keys=True, indent=2, ensure_ascii=False) + "\n").encode()


def observation():
    matches = [row for row in adapter.load_native_descriptors()["parameterVariants"]
               if (row["shortcutActionIdentifier"], row["variantIdentifier"]) == (IDENTIFIER, VARIANT)]
    if len(matches) != 1:
        raise AssertionError("The new observation must be unique")
    return matches[0]


def previous_native_source():
    """Remove only this exact newly introduced row for the older byte witnesses."""
    native = copy.deepcopy(adapter.load_native_descriptors())
    matches = [row for row in native["parameterVariants"]
               if (row["shortcutActionIdentifier"], row["variantIdentifier"]) == (IDENTIFIER, VARIANT)]
    if len(matches) != 1:
        raise AssertionError("The prior-source projection requires exactly the new formatted observation")
    native["parameterVariants"].remove(matches[0])
    return native


def previous_variant_profiles():
    profiles = copy.deepcopy(adapter.parameter_variant_profiles())
    if set(profiles.get(IDENTIFIER, {})) != {VARIANT}:
        raise AssertionError("Only the single formatted variant may be removed from this identity")
    del profiles[IDENTIFIER]
    return profiles


def previous_adapter_source():
    """Reverse only the two scoped formatter extensions and updated native pin."""
    source = Path(adapter.__file__).read_text()
    for replacement in reversed(ADAPTER_EXTENSION_REPLACEMENTS):
        if source.count(replacement["new"]) != 1:
            raise AssertionError("The adapter formatter delta is not exact")
        source = source.replace(replacement["new"], replacement["old"], 1)
    if source.count(adapter.NATIVE_DESCRIPTORS_SHA256) != 1:
        raise AssertionError("The adapter native source pin is not unique")
    return source.replace(adapter.NATIVE_DESCRIPTORS_SHA256, PRIOR_NATIVE_SHA256, 1).encode()


def arguments():
    return {"captureDate": {"reference": "formattedDate"}, "images": {"reference": "renamedImage"}}


def original_path():
    return Path(os.environ["CHERRI_ACTIONS_PUBLIC_ISSUES"]) / "316/original.shortcut"


def original_workflow():
    raw = original_path().read_bytes()
    if digest(raw) != ORIGINAL_SHA256:
        raise AssertionError("The retained original public workflow changed")
    return plistlib.loads(raw)


def source_for(mode, fragment, mixed=False, bare=False, style=None):
    binding = "const" if mode == "legacy" else "let"
    source = binding + ' renamedImage = setName(ShortcutInput, "Coverage image")\n'
    if not bare:
        reference = copy.deepcopy(observation()["parameterWireProfile"]["parameters"][0]["nativeReference"])
        if style is not None:
            reference["Aggrandizements"][0]["WFDateFormatStyle"] = style
        if mode == "legacy":
            source += 'const formattedDate = rawRef(CurrentDate, rawPlist(' + json.dumps(json.dumps(reference)) + '))\n'
        else:
            source += 'let formattedDate = native.ref("CurrentDate", aggrandizements: ' + json.dumps(reference["Aggrandizements"]) + ')\n'
    if mixed:
        source += NAME + "(" + ("f" if mode == "v2" else "") + '"{CurrentDate}", ShortcutInput)\n'
    if bare:
        fragment = fragment.replace("{formattedDate}", "{CurrentDate}")
    return source + fragment


class FormattedDateContract(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.rows, cls.state = adapter.load_authoring_source(), fixture_state()
        cls.default = adapter.catalog(cls.rows, cls.state, True)
        cls.selected = adapter.catalog(cls.rows, cls.state, True, SELECTION)

    def snippet(self, mode="v2", values=None):
        return CONSUMER.selected_snippet(adapter, self.rows, self.state, self.selected, NAME, mode,
                                        arguments() if values is None else values)

    def test_complete_previous_native_source_and_original_metadata_are_exact(self):
        native = adapter.load_native_descriptors()
        self.assertEqual(16, len(native["observations"]))
        self.assertEqual(3, len(native["parameterVariants"]))
        self.assertEqual(PRIOR_NATIVE_SHA256, digest(encoded_json(previous_native_source())))
        self.assertEqual(MAIN_SHA256, digest(adapter.SOURCE.read_bytes()))
        self.assertEqual(DISCOVERY_SHA256, digest(adapter.DISCOVERY.read_bytes()))
        self.assertEqual(adapter.NATIVE_DESCRIPTORS_SHA256, digest(adapter.NATIVE_DESCRIPTORS.read_bytes()))

    def test_only_declared_adapter_and_consumer_extensions_are_present(self):
        self.assertEqual(PRIOR_ADAPTER_SHA256, digest(previous_adapter_source()))
        self.assertEqual(PRIOR_CONSUMER_SHA256, digest(consumer_before_formatted_extension()))
        self.assertEqual(ORIGINAL_CONSUMER_SHA256, digest(original_consumer_source()))

    def test_all_original_default_and_color_declaration_bytes_remain_exact(self):
        for (mode, enabled), expected in BASELINE_LIBRARIES.items():
            with self.subTest(mode=mode, enabled=enabled):
                self.assertEqual(expected, digest(adapter.library(self.rows, self.state, mode, enabled).encode()))
        for mode, expected in COLOR_LIBRARIES.items():
            self.assertEqual(expected, digest(adapter.library(self.rows, self.state, mode, True, {
                "com.sindresorhus.Actions.CreateColorImageIntent": "repeat-item-dimensions"}).encode()))

    def test_new_variant_uses_identical_original_declarations_in_both_dialects(self):
        for mode in ("legacy", "v2"):
            self.assertEqual(adapter.library(self.rows, self.state, mode, True),
                             adapter.library(self.rows, self.state, mode, True, SELECTION))

    def test_default_profile_stays_bare_current_date_and_system_input(self):
        profile = adapter.parameter_profiles()[IDENTIFIER]
        self.assertEqual([{"name": "captureDate", "wireType": "current-date-text-token"},
                          {"name": "images", "wireType": "system-input-attachment"}], profile["parameters"])
        selected = adapter.parameter_profiles(SELECTION)[IDENTIFIER]
        self.assertEqual("formatted-current-date-text-token", selected["parameters"][0]["wireType"])
        self.assertEqual("output-attachment", selected["parameters"][1]["wireType"])
        self.assertEqual(3, selected["sourceActionIndex"])
        self.assertFalse(selected["nativeRuntimeVerified"])

    def test_shared_catalog_keeps_one_existing_identity_and_truthful_gates(self):
        matching = [row for row in self.selected["actions"] if row["shortcutActionIdentifier"] == IDENTIFIER]
        self.assertEqual(1, len(matching))
        row = matching[0]
        self.assertEqual(NAME, row["cherriName"])
        self.assertTrue(row["canCompileWithParameters"])
        self.assertFalse(row["canInsert"])
        self.assertEqual(VARIANT, row["selectedParameterVariant"])
        self.assertEqual({VARIANT}, set(row["observedParameterVariants"]))
        self.assertEqual("NOT_EXECUTED", row["nativeRuntimeStatus"])
        self.assertEqual(self.default["count"], self.selected["count"])
        self.assertEqual(self.default["descriptorSourceCount"], self.selected["descriptorSourceCount"])
        self.assertEqual(self.default["discoveryOnlyCount"], self.selected["discoveryOnlyCount"])
        self.assertEqual(3, self.selected["observedParameterVariantCount"])

    def test_provider_activation_and_parameter_opt_in_remain_required(self):
        with self.assertRaises(adapter.GateError) as caught:
            adapter.catalog(self.rows, self.state, False, SELECTION)
        self.assertEqual("E_PARAMETER_VARIANT_DISABLED", caught.exception.code)
        with self.assertRaises(adapter.GateError) as caught:
            CONSUMER.selected_snippet(adapter, self.rows, None, self.selected, NAME, "v2", arguments())
        self.assertEqual("E_PROVIDER_DISABLED", caught.exception.code)
        catalog = adapter.catalog(self.rows, None, True, SELECTION)
        self.assertFalse(next(row for row in catalog["actions"] if row["shortcutActionIdentifier"] == IDENTIFIER)["canCompileWithParameters"])

    def test_snippets_require_real_caller_bindings_in_both_dialects(self):
        for mode in ("legacy", "v2"):
            result = self.snippet(mode)
            self.assertEqual(NAME + "(" + ("f" if mode == "v2" else "") + '"{formattedDate}", renamedImage)',
                             result["insertionSnippet"])
            self.assertEqual(["formattedDate", "renamedImage"], result["requiredBindings"])
            self.assertIsNone(result["standaloneSource"])
            self.assertFalse(result["sourceBindingsVerified"])
            self.assertFalse(result["nativeRuntimeVerified"])
            self.assertEqual(result["insertionSnippet"] + "\n", result["sourceFragment"])
            self.assertEqual(adapter.library([row for row in self.rows if row["shortcutActionIdentifier"] == IDENTIFIER],
                                             self.state, mode, True, SELECTION), result["declarations"])

    def test_consumer_rejects_literals_system_shorthand_and_invalid_reference_names(self):
        invalid = ["CurrentDate", {"system": "CurrentDate"}, {"reference": ""}, {"reference": 1},
                   {"reference": "bad name"}, {"reference": "x", "other": True}, None]
        for field in ("captureDate", "images"):
            for value in invalid:
                values = arguments()
                values[field] = value
                with self.subTest(field=field, value=value), self.assertRaises(adapter.GateError) as caught:
                    self.snippet(values=values)
                self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)

    def test_consumer_requires_exact_observed_argument_set(self):
        for values in ({}, {"captureDate": {"reference": "formattedDate"}},
                       {**arguments(), "format": "RFC 2822"}):
            with self.assertRaises(adapter.GateError) as caught:
                self.snippet(values=values)
            self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)

    def test_describe_and_search_read_the_same_authoritative_variant(self):
        described = CONSUMER.describe_action(adapter, self.selected, NAME, self.state)
        self.assertEqual(IDENTIFIER, described["action"]["shortcutActionIdentifier"])
        details = {row["name"]: row for row in described["parameterDetails"]}
        self.assertEqual(observation()["parameterWireProfile"]["parameters"][0],
                         details["captureDate"]["observedWireProfile"])
        self.assertFalse(described["metadataDefaultsAreWireDefaults"])
        self.assertFalse(described["nativeRuntimeVerified"])
        matches = CONSUMER.search_catalog(self.selected, NAME)
        self.assertEqual([IDENTIFIER], [row["shortcutActionIdentifier"] for row in matches])
        reference = CONSUMER.reference(self.selected, NAME)
        self.assertEqual(1, reference.count("| " + NAME + " |"))

    def test_occurrence_profile_is_eligible_without_changing_default_declarations(self):
        parsed = adapter.parse_parameter_variant_occurrences([IDENTIFIER + "@2=" + VARIANT])
        self.assertEqual(OCCURRENCES, parsed)
        result = adapter.parameter_occurrence_profiles(self.rows, self.state, True, None, parsed)
        self.assertEqual(VARIANT, result[IDENTIFIER][2]["variantIdentifier"])
        self.assertEqual("current-date-text-token", adapter.parameter_profiles()[IDENTIFIER]["parameters"][0]["wireType"])
        with self.assertRaises(adapter.GateError) as caught:
            adapter.parameter_occurrence_profiles(self.rows, self.state, True, SELECTION, parsed)
        self.assertEqual("E_PARAMETER_OCCURRENCE_CONFLICT", caught.exception.code)

    def test_native_format_profile_rejects_changed_or_incomplete_evidence(self):
        def change_field(field, value):
            return lambda r: r["parameterWireProfile"]["parameters"][0]["nativeReference"]["Aggrandizements"][0].__setitem__(field, value)
        mutations = [
            lambda r: r["parameterWireProfile"]["parameters"][0].pop("nativeReference"),
            lambda r: r["parameterWireProfile"]["parameters"][0]["nativeReference"].update(Type="Clipboard"),
            lambda r: r["parameterWireProfile"]["parameters"][0]["nativeReference"].update(Aggrandizements=[]),
            lambda r: r["parameterWireProfile"]["parameters"][0]["nativeReference"]["Aggrandizements"].append({}),
            lambda r: r["parameterWireProfile"]["parameters"][0]["nativeReference"].update(Extra=True),
            change_field("Type", "WFCoercionVariableAggrandizement"),
            change_field("WFDateFormatStyle", "ISO 8601"),
            change_field("WFISO8601IncludeTime", True),
            change_field("WFISO8601IncludeTime", 0),
            change_field("WFISO8601IncludeTime", 0.0),
            change_field("WFISO8601IncludeTime", "false"),
            change_field("Extra", False),
        ]
        for index, mutate in enumerate(mutations):
            data = copy.deepcopy(adapter.load_native_descriptors())
            row = next(row for row in data["parameterVariants"] if row["variantIdentifier"] == VARIANT)
            mutate(row)
            with self.subTest(index=index), patch.object(adapter, "load_native_descriptors", return_value=data):
                with self.assertRaises(adapter.GateError) as caught:
                    adapter.parameter_variant_profiles()
            self.assertEqual("E_PARAMETER_EVIDENCE", caught.exception.code)

    def test_variant_descriptor_and_exact_identity_cannot_be_replaced(self):
        for key, value in (("shortcutActionIdentifier", NAME), ("variantIdentifier", "invalid selector")):
            data = copy.deepcopy(adapter.load_native_descriptors())
            row = next(row for row in data["parameterVariants"] if row["variantIdentifier"] == VARIANT)
            row[key] = value
            with patch.object(adapter, "load_native_descriptors", return_value=data), self.assertRaises(adapter.GateError) as caught:
                adapter.parameter_variant_profiles()
            self.assertEqual("E_PARAMETER_VARIANT", caught.exception.code)
        data = copy.deepcopy(adapter.load_native_descriptors())
        next(row for row in data["parameterVariants"] if row["variantIdentifier"] == VARIANT)["appIntentDescriptor"]["ActionRequiresAppInstallation"] = True
        with patch.object(adapter, "load_native_descriptors", return_value=data), self.assertRaises(adapter.GateError) as caught:
            adapter.parameter_variant_profiles()
        self.assertEqual("E_PARAMETER_VARIANT", caught.exception.code)

    def test_source_descriptor_omission_does_not_replace_original99_authoring_flag(self):
        self.assertNotIn("ActionRequiresAppInstallation", observation()["appIntentDescriptor"])
        row = next(row for row in self.rows if row["shortcutActionIdentifier"] == IDENTIFIER)
        self.assertIs(row["appIntentDescriptor"]["ActionRequiresAppInstallation"], True)
        self.assertEqual({key: value for key, value in row["appIntentDescriptor"].items()
                          if key != "ActionRequiresAppInstallation"}, observation()["appIntentDescriptor"])

    def test_evidence_has_no_created_uuid_version_or_native_runtime_claim(self):
        native = adapter.load_native_descriptors()
        self.assertIsNone(native["providerVersionAtCreation"])
        self.assertFalse(native["nativeRuntimeVerified"])
        self.assertFalse(observation()["parameterWireProfile"]["nativeRuntimeVerified"])
        self.assertNotIn("UUID", json.dumps(observation()))
        self.assertNotIn("downloadURL", json.dumps(observation()))
        self.assertEqual({"images": 2}, observation()["parameterSourceProducerIndices"])


@unittest.skipUnless(os.environ.get("CHERRI_ACTIONS_PUBLIC_ISSUES"), "Retained public original is required")
class FormattedDateOriginal(unittest.TestCase):
    def test_original_native_action_exact_types_and_earlier_producer_join(self):
        workflow = original_workflow()
        self.assertEqual(5, len(workflow["WFWorkflowActions"]))
        action = workflow["WFWorkflowActions"][3]
        params = action["WFWorkflowActionParameters"]
        row = observation()
        self.assertEqual(IDENTIFIER, action["WFWorkflowActionIdentifier"])
        self.assertEqual(typed_plist_value(params["AppIntentDescriptor"]), typed_plist_value(row["appIntentDescriptor"]))
        self.assertEqual(set(row["observedParameterKeys"]), set(params) - {"AppIntentDescriptor", "UUID"})
        token = params["captureDate"]
        self.assertEqual({"WFSerializationType", "Value"}, set(token))
        self.assertEqual("WFTextTokenString", token["WFSerializationType"])
        self.assertEqual({"string", "attachmentsByRange"}, set(token["Value"]))
        self.assertEqual("\ufffc", token["Value"]["string"])
        self.assertEqual({"{0, 1}"}, set(token["Value"]["attachmentsByRange"]))
        reference = token["Value"]["attachmentsByRange"]["{0, 1}"]
        self.assertEqual(typed_plist_value(reference),
                         typed_plist_value(row["parameterWireProfile"]["parameters"][0]["nativeReference"]))
        self.assertIs(reference["Aggrandizements"][0]["WFISO8601IncludeTime"], False)
        self.assertIn("UUID", params)
        image = params["images"]
        self.assertEqual("WFTextTokenAttachment", image["WFSerializationType"])
        self.assertEqual({"Type", "OutputUUID", "OutputName"}, set(image["Value"]))
        self.assertEqual("ActionOutput", image["Value"]["Type"])
        producers = [index for index, producer in enumerate(workflow["WFWorkflowActions"][:3])
                     if producer["WFWorkflowActionParameters"].get("UUID") == image["Value"]["OutputUUID"]]
        self.assertEqual([2], producers)
        self.assertEqual("is.workflow.actions.setitemname", workflow["WFWorkflowActions"][2]["WFWorkflowActionIdentifier"])

    def test_original_bare_default_remains_valid_and_formatted_input_requires_selection(self):
        workflow = original_workflow()
        rows, state = adapter.load_authoring_source(), fixture_state()
        default = adapter.parameter_profiles()[IDENTIFIER]
        original_default = workflow["WFWorkflowActions"][1]["WFWorkflowActionParameters"]
        adapter.verify_parameter_profile(original_default, default, {}, 1)
        altered = copy.deepcopy(original_default)
        altered["captureDate"] = copy.deepcopy(workflow["WFWorkflowActions"][3]["WFWorkflowActionParameters"]["captureDate"])
        with self.assertRaises(adapter.GateError) as caught:
            adapter.verify_parameter_profile(altered, default, {}, 1)
        self.assertEqual("E_PARAMETER_WIRE", caught.exception.code)
        self.assertEqual("current-date-text-token", default["parameters"][0]["wireType"])


class ProductChecks:
    def assert_product(self, workflow, rows, state, mixed, case):
        actions = workflow["WFWorkflowActions"]
        providers = [(index, action) for index, action in enumerate(actions)
                     if action["WFWorkflowActionIdentifier"] == IDENTIFIER]
        self.assertEqual(2 if mixed else 1, len(providers))
        producers = [(index, action) for index, action in enumerate(actions)
                     if action.get("WFWorkflowActionParameters", {}).get("CustomOutputName") == "renamedImage"]
        self.assertEqual(1, len(producers))
        producer_index, producer = producers[0]
        self.assertEqual("is.workflow.actions.setitemname", producer["WFWorkflowActionIdentifier"])
        self.assertLess(producer_index, providers[-1][0])
        native = original_workflow()["WFWorkflowActions"]
        authoring = next(row["appIntentDescriptor"] for row in rows if row["shortcutActionIdentifier"] == IDENTIFIER)
        comparisons = []
        for (_, action), native_index in zip(providers, (1, 3) if mixed else (3,)):
            params = action["WFWorkflowActionParameters"]
            self.assertEqual({"AppIntentDescriptor", "captureDate", "images"}, set(params))
            self.assertEqual(typed_plist_value(authoring), typed_plist_value(params["AppIntentDescriptor"]))
            self.assertIs(params["AppIntentDescriptor"]["ActionRequiresAppInstallation"], True)
            original = native[native_index]["WFWorkflowActionParameters"]
            self.assertNotIn("ActionRequiresAppInstallation", original["AppIntentDescriptor"])
            expected = {key: copy.deepcopy(original[key]) for key in ("captureDate", "images")}
            if native_index == 3:
                expected["images"]["Value"].update(
                    OutputUUID=producer["WFWorkflowActionParameters"]["UUID"],
                    OutputName=producer["WFWorkflowActionParameters"]["CustomOutputName"])
            actual = {key: params[key] for key in ("captureDate", "images")}
            self.assertEqual(typed_plist_value(expected), typed_plist_value(actual))
            comparisons.append({"sourceActionIndex": native_index,
                                "expectedTypedSha256": digest(repr(typed_plist_value(expected)).encode()),
                                "actualTypedSha256": digest(repr(typed_plist_value(actual)).encode()),
                                "referenceMapping": "images.OutputUUID/OutputName to actual producer only" if native_index == 3 else "none",
                                "descriptorAuthority": "original99 includes installation=true; source-native omission retained separately",
                                "sourceTargetUUIDPresent": "UUID" in original, "authoredTargetUUIDPresent": "UUID" in params})
        mutations = self.reject_mutations(workflow, rows, state, providers[-1][0], producer_index, mixed)
        folder = evidence_directory(case + "-comparison")
        if folder is not None:
            (folder / "receipt.json").write_text(json.dumps({
                "typedComparisons": comparisons, "rejectedMutations": mutations,
                "sourceInputSha256": ORIGINAL_SHA256, "nativeProducerIndex": 2,
                "compiledProducerIndex": producer_index, "parameterPayloadsTypedEqual": True,
                "wholeNativeActionEqualityClaimed": False, "binaryByteIdentityClaimed": False,
                "nativeExecution": False
            }, indent=2) + "\n")

    def reject_mutations(self, workflow, rows, state, index, producer_index, mixed):
        def params(w):
            return w["WFWorkflowActions"][index]["WFWorkflowActionParameters"]
        def token(w):
            return params(w)["captureDate"]
        def ref(w):
            return token(w)["Value"]["attachmentsByRange"]["{0, 1}"]
        def fmt(w):
            return ref(w)["Aggrandizements"][0]
        def image(w):
            return params(w)["images"]["Value"]
        def producer(w):
            return w["WFWorkflowActions"][producer_index]["WFWorkflowActionParameters"]
        def later_producer(w):
            w["WFWorkflowActions"].append(w["WFWorkflowActions"].pop(producer_index))
        mutations = {
            "format Boolean true": lambda w: fmt(w).__setitem__("WFISO8601IncludeTime", True),
            "format Integer zero": lambda w: fmt(w).__setitem__("WFISO8601IncludeTime", 0),
            "format Real zero": lambda w: fmt(w).__setitem__("WFISO8601IncludeTime", 0.0),
            "format String false": lambda w: fmt(w).__setitem__("WFISO8601IncludeTime", "false"),
            "format flag missing": lambda w: fmt(w).pop("WFISO8601IncludeTime"),
            "different date style": lambda w: fmt(w).__setitem__("WFDateFormatStyle", "ISO 8601"),
            "different transform type": lambda w: fmt(w).__setitem__("Type", "WFCoercionVariableAggrandizement"),
            "extra transform key": lambda w: fmt(w).__setitem__("Extra", False),
            "extra transform": lambda w: ref(w)["Aggrandizements"].append(copy.deepcopy(fmt(w))),
            "missing transform": lambda w: ref(w).pop("Aggrandizements"),
            "wrong system reference": lambda w: ref(w).__setitem__("Type", "Clipboard"),
            "extra reference field": lambda w: ref(w).__setitem__("OutputUUID", producer(w)["UUID"]),
            "wrong token envelope": lambda w: token(w).__setitem__("WFSerializationType", "WFTextTokenAttachment"),
            "extra token envelope key": lambda w: token(w).__setitem__("Extra", True),
            "wrong token text": lambda w: token(w)["Value"].__setitem__("string", "text"),
            "wrong token range": lambda w: token(w)["Value"].__setitem__(
                "attachmentsByRange", {"{0,1}": copy.deepcopy(ref(w))}),
            "missing date": lambda w: params(w).pop("captureDate"),
            "images wrong reference": lambda w: image(w).__setitem__("Type", "ExtensionInput"),
            "images missing identity": lambda w: image(w).pop("OutputUUID"),
            "images wrong producer name": lambda w: image(w).__setitem__("OutputName", "Unbound synthetic name"),
            "images unobserved conversion": lambda w: image(w).__setitem__("Aggrandizements", []),
            "producer not explicitly named": lambda w: producer(w).pop("CustomOutputName"),
            "producer duplicate identity": lambda w: w["WFWorkflowActions"].insert(0, copy.deepcopy(w["WFWorkflowActions"][producer_index])),
            "producer follows consumer": later_producer,
            "unobserved parameter": lambda w: params(w).__setitem__("Unexpected", False),
        }
        if mixed:
            first = next(i for i, action in enumerate(workflow["WFWorkflowActions"])
                         if action["WFWorkflowActionIdentifier"] == IDENTIFIER)
            mutations["unspecified slot remains default"] = lambda w: w["WFWorkflowActions"][first]["WFWorkflowActionParameters"].__setitem__(
                "captureDate", copy.deepcopy(params(w)["captureDate"]))
        for label, mutate in mutations.items():
            changed = copy.deepcopy(workflow)
            mutate(changed)
            with self.subTest(mutation=label), self.assertRaises(adapter.GateError) as caught:
                adapter.verify_descriptors(plistlib.dumps(changed), rows, state, True,
                                           None if mixed else SELECTION, OCCURRENCES if mixed else None)
            self.assertEqual("E_PARAMETER_WIRE", caught.exception.code)
        changed = copy.deepcopy(workflow)
        params(changed)["AppIntentDescriptor"].pop("ActionRequiresAppInstallation")
        with self.assertRaises(adapter.GateError) as caught:
            adapter.verify_descriptors(plistlib.dumps(changed), rows, state, True,
                                       None if mixed else SELECTION, OCCURRENCES if mixed else None)
        self.assertEqual("E_DESCRIPTOR", caught.exception.code)
        return list(mutations) + ["authoring descriptor installation flag removed"]


@unittest.skipUnless(os.environ.get("CHERRI_BIN") and os.environ.get("CHERRI_ACTIONS_PUBLIC_ISSUES"),
                     "Qualified compiler and retained public original are required")
class FormattedDateCompiler(ProductChecks, unittest.TestCase):
    def setUp(self):
        self.rows, self.state = adapter.load_authoring_source(), fixture_state()
        self.catalog = adapter.catalog(self.rows, self.state, True, SELECTION)
        self.compiler = Path(os.environ["CHERRI_BIN"])
        self.assertEqual(os.environ["CHERRI_ACTIONS_EXPECTED_COMPILER_SHA256"], digest(self.compiler.read_bytes()))

    def snippet(self, mode):
        return CONSUMER.selected_snippet(adapter, self.rows, self.state, self.catalog, NAME, mode, arguments())

    def test_legacy_mixed_default_and_formatted_occurrences(self):
        self.compile_mixed("legacy")

    def test_v2_mixed_default_and_formatted_occurrences(self):
        self.compile_mixed("v2")

    def compile_mixed(self, mode):
        code = source_for(mode, self.snippet(mode)["sourceFragment"], mixed=True)
        with tempfile.TemporaryDirectory() as tmp:
            source, output = Path(tmp) / "mixed.cherri", Path(tmp) / "mixed.shortcut"
            source.write_text(code)
            receipt = adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state,
                                             True, None, OCCURRENCES)
            retain_compiler_case("formatted-date-mixed-" + mode, source, output, receipt)
            self.assertEqual([{"nativeActionIdentifier": IDENTIFIER, "occurrence": 2, "variantIdentifier": VARIANT}],
                             receipt["selectedParameterVariantOccurrences"])
            self.assertEqual({}, receipt["selectedParameterVariants"])
            self.assertEqual(2, receipt["providerActionCount"])
            self.assertEqual(code.encode(), source.read_bytes())
            self.assertFalse(any(receipt[key] for key in ("signed", "imported", "executed", "nativeRuntimeVerified")))
            self.assert_product(plistlib.loads(output.read_bytes()), self.rows, self.state, True,
                                "formatted-date-mixed-" + mode)

    def test_legacy_unsupported_date_sources_preserve_previous_output(self):
        self.refuse_sources("legacy")

    def test_v2_unsupported_date_sources_preserve_previous_output(self):
        self.refuse_sources("v2")

    def refuse_sources(self, mode):
        fragment = self.snippet(mode)["sourceFragment"]
        cases = [("bare", source_for(mode, fragment, bare=True)),
                 ("different-style", source_for(mode, fragment, style="ISO 8601"))]
        for name, code in cases:
            with self.subTest(mode=mode, name=name), tempfile.TemporaryDirectory() as tmp:
                source, output = Path(tmp) / "refused.cherri", Path(tmp) / "previous.shortcut"
                source.write_text(code)
                previous = b"PREVIOUS_FORMATTED_DATE_OUTPUT"
                output.write_bytes(previous)
                with self.assertRaises(adapter.GateError) as caught:
                    adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state, True, SELECTION)
                self.assertEqual("E_PARAMETER_WIRE", caught.exception.code)
                self.assertIn("captureDate", str(caught.exception))
                self.assertEqual(previous, output.read_bytes())
                self.assertEqual(code.encode(), source.read_bytes())
                folder = evidence_directory("formatted-date-refused-" + name + "-" + mode)
                if folder is not None:
                    (folder / "source.cherri").write_bytes(source.read_bytes())
                    (folder / "previous-output.bin").write_bytes(output.read_bytes())
                    (folder / "receipt.json").write_text(json.dumps({
                        "status": "REFUSED", "mode": mode, "case": name, "code": caught.exception.code,
                        "sourceSha256": digest(source.read_bytes()), "previousOutputSha256": digest(previous),
                        "previousOutputPreserved": True, "selectedParameterVariants": SELECTION,
                        "compilerSha256": digest(self.compiler.read_bytes()), "nativeExecution": False
                    }, indent=2) + "\n")


@unittest.skipUnless(os.environ.get("CHERRI_BIN") and os.environ.get("CHERRI_ACTIONS_PUBLIC_ISSUES")
                     and os.environ.get("CHERRI_ACTIONS_ORIGINAL_MANIFEST"),
                     "Qualified compiler, original manifest and retained public original are required")
class FormattedDateSkillShell(ProductChecks, unittest.TestCase):
    def test_real_skill_legacy_global_variant(self):
        self.shell_mode("legacy")

    def test_real_skill_v2_global_variant(self):
        self.shell_mode("v2")

    def shell_mode(self, mode):
        root = Path(__file__).resolve().parents[3]
        script = root / "skills/cherri-shortcuts/scripts/actions-app.sh"
        compiler, manifest = Path(os.environ["CHERRI_BIN"]), Path(os.environ["CHERRI_ACTIONS_ORIGINAL_MANIFEST"])
        self.assertEqual("76d15bbc74fe010b1110eba291eee5d3f6934e5132caf824017d558c65a64ea0", digest(manifest.read_bytes()))
        self.assertEqual("10b79140dbd3293faa67461b8178b26bf9e00765", json.loads(manifest.read_text())["compilerCommit"])
        self.assertEqual(os.environ["CHERRI_ACTIONS_EXPECTED_COMPILER_SHA256"], digest(compiler.read_bytes()))
        self.assertEqual("1b7ddb4ea54e1e2d5c586e7776ee62c5aca1274bf7339ae4b4e1533f95a8336a", digest(script.read_bytes()))
        self.assertEqual("04e339f1f0b4ddc1293631bb9b705395269d8ae72d521a9b0492f57c08783428", digest((script.parent / "common.sh").read_bytes()))
        rows, state = adapter.load_authoring_source(), fixture_state()
        catalog = adapter.catalog(rows, state, True, SELECTION)
        snippet = CONSUMER.selected_snippet(adapter, rows, state, catalog, NAME, mode, arguments())
        self.assertEqual(["formattedDate", "renamedImage"], snippet["requiredBindings"])
        self.assertIsNone(snippet["standaloneSource"])
        code = source_for(mode, snippet["sourceFragment"])
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            source, output, inventory = directory / "formatted.cherri", directory / "formatted.shortcut", directory / "provider.synthetic.json"
            source.write_text(code)
            inventory.write_text(json.dumps(state))
            env = {key: value for key, value in os.environ.items() if not key.startswith("CHERRI_")}
            env.update(CHERRI_BIN=str(compiler), CHERRI_MANIFEST_FILE=str(manifest),
                       CHERRI_HOME=str(directory / "isolated-home"), TMPDIR=str(directory), PYTHONDONTWRITEBYTECODE="1")
            command = ["/bin/sh", str(script), "compile", str(source), "--output", str(output),
                       "--mode", mode, "--enable-actions-app", "--provider-state", str(inventory),
                       "--platform", "macos", "--enable-observed-parameters",
                       "--parameter-variant", IDENTIFIER + "=" + VARIANT]
            result = subprocess.run(command, cwd=directory, env=env, capture_output=True, text=True, timeout=60)
            self.assertEqual(0, result.returncode, result.stdout + result.stderr)
            receipt = json.loads(result.stdout)
            self.assertEqual("COMPILED_UNSIGNED", receipt["status"])
            self.assertEqual(digest(compiler.read_bytes()), receipt["compilerSha256"])
            self.assertEqual(digest(output.read_bytes()), receipt["outputSha256"])
            self.assertEqual(SELECTION, receipt["selectedParameterVariants"])
            self.assertNotIn("selectedParameterVariantOccurrences", receipt)
            self.assertEqual(1, receipt["providerActionCount"])
            self.assertEqual(code.encode(), source.read_bytes())
            self.assertFalse((directory / "isolated-home").exists())
            self.assertFalse(any(receipt[key] for key in ("signed", "imported", "executed", "nativeRuntimeVerified")))
            retain_compiler_case("formatted-date-skill-" + mode, source, output, receipt)
            self.assert_product(plistlib.loads(output.read_bytes()), rows, state, False, "formatted-date-skill-" + mode)
            folder = evidence_directory("formatted-date-skill-" + mode + "-shell")
            if folder is not None:
                (folder / "provider.synthetic.json").write_bytes(inventory.read_bytes())
                (folder / "stdout.original").write_text(result.stdout)
                (folder / "stderr.original").write_text(result.stderr)
                (folder / "receipt.json").write_text(json.dumps({
                    "mode": mode, "command": command, "exitCode": result.returncode,
                    "stdoutSha256": digest(result.stdout.encode()), "stderrSha256": digest(result.stderr.encode()),
                    "manifestSha256": digest(manifest.read_bytes()), "compilerSha256": receipt["compilerSha256"],
                    "syntheticProviderInventory": True, "isolatedHomeCreated": False, "nativeExecution": False,
                    "originalShellNestedCommands": ["--capabilities-json", "compile"],
                    "nestedCommandInventoryBasis": "unchanged original shell/common plus reviewed consumer/adapter source; shell and final products retained, nested argv/streams not separately captured"
                }, indent=2) + "\n")


if __name__ == "__main__":
    unittest.main()
