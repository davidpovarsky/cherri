"""Two public-author native observations; no signing or provider execution."""
from __future__ import annotations

import copy
import datetime as dt
import hashlib
import json
import os
from pathlib import Path
import plistlib
import struct
import subprocess
import tempfile
import time
import unittest

from test_actions_app import adapter, fixture_state, retain_compiler_case
from test_actions_consumers import CONSUMER

ORIGINAL_NINE_SHA256 = "96b6cda935025ee357ea06c2e448007f0135304e30960aa54a99c42e7de8a9dd"
ORIGINAL_MAIN_SHA256 = "d4390ac5bb39b3f025f0ad55ddad052678ae9585c586168c2a2cfd07e2c1c062"
ORIGINAL_DISCOVERY_SHA256 = "b7ae529497094cf7f7636802918a090118da7348a7a7c14c16358bf2e2d62c04"
SPECIMENS = (
    {"stem": "refresh-record", "intent": "RandomEmojiIntent", "index": 0,
     "identifier": "com.sindresorhus.Actions.RandomEmojiIntent",
     "sha256": "0282743867de08deb393a91066976fde9beb5161ed3fca6c7eb92dc367635566",
     "recordSha256": "1a6d3493bb237fdb2b2c031de4ee56618e531a685d351b9feb3f0664a50a3ae9",
     "shortcutURL": "https://www.icloud.com/shortcuts/e3b39e37d8d6439db9119ebbff626958"},
    {"stem": "system-font-record", "intent": "UseSystemFontInRichTextIntent", "index": 2,
     "identifier": "com.sindresorhus.Actions.UseSystemFontInRichTextIntent",
     "sha256": "7f6b71ddbd2e99e5327d984ae4500c1d7b1d9dca06ef37f3cb0e22d72967f380",
     "recordSha256": "7e6315eac454862b32531c8556a281d89b503bd97e4e8c54822a23ee75cc32f1",
     "shortcutURL": "https://www.icloud.com/shortcuts/03aecdb46eca496aaf996ebc625a0c54"},
)


def digest(value):
    return hashlib.sha256(value).hexdigest()


def typed_plist_value(value):
    """Compare Plist values and types, without binary object-table aliases."""
    kind = type(value)
    if kind is dict:
        return ("dictionary", tuple((key, typed_plist_value(value[key])) for key in sorted(value)))
    if kind is list:
        return ("array", tuple(typed_plist_value(item) for item in value))
    if kind is float:
        return ("real", struct.pack(">d", value))
    if kind is dt.datetime:
        return ("date", value.isoformat(timespec="microseconds"))
    if kind is plistlib.UID:
        return ("uid", value.data)
    tags = {bool: "boolean", int: "integer", str: "string", bytes: "data"}
    if kind in tags:
        return (tags[kind], value)
    raise TypeError("Unsupported original Plist value type: " + kind.__name__)

def original_path(specimen):
    return Path(os.environ["CHERRI_ACTIONS_PUBLIC_EXAMPLES"]) / (specimen["stem"] + ".original.shortcut")


def observation(specimen):
    return next(row for row in adapter.load_native_descriptors()["observations"]
                if row["shortcutActionIdentifier"] == specimen["identifier"])


def evidence_directory(name):
    location = os.environ.get("CHERRI_ACTIONS_EVIDENCE_DIR")
    if location is None:
        return None
    folder = Path(location) / name
    folder.mkdir(parents=True, exist_ok=False)
    return folder


class PublicNativeContract(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.rows, cls.state = adapter.load_authoring_source(), fixture_state()
        cls.catalog = adapter.catalog(cls.rows, cls.state, True)

    def test_all_prior_observation_bytes_and_metadata_sources_stay_exact(self):
        native = adapter.load_native_descriptors()
        self.assertEqual(16, len(native["observations"]))
        projection = {k: v for k, v in native.items() if k != "parameterVariants"}
        projection["observations"] = native["observations"][:9]
        data = (json.dumps(projection, indent=2, sort_keys=True, ensure_ascii=False) + "\n").encode()
        self.assertEqual(ORIGINAL_NINE_SHA256, digest(data))
        self.assertEqual(ORIGINAL_MAIN_SHA256, digest(adapter.SOURCE.read_bytes()))
        self.assertEqual(ORIGINAL_DISCOVERY_SHA256, digest(adapter.DISCOVERY.read_bytes()))
        self.assertIsNone(native["providerVersionAtCreation"])
        self.assertFalse(native["nativeRuntimeVerified"])

    def test_public_identity_and_provenance_come_from_exact_observations(self):
        for specimen in SPECIMENS:
            with self.subTest(intent=specimen["intent"]):
                native = observation(specimen)
                row = next(r for r in self.rows if r["shortcutActionIdentifier"] == specimen["identifier"])
                self.assertEqual(specimen["sha256"], native["sourceInputSha256"])
                self.assertEqual(specimen["index"], native["sourceActionIndex"])
                self.assertEqual(specimen["shortcutURL"], native["publicSource"]["shortcutURL"])
                self.assertEqual(specimen["recordSha256"], native["publicSource"]["recordSha256"])
                self.assertEqual("https://sindresorhus.com/actions", native["publicSource"]["authorPage"])
                self.assertEqual("3514.0.4.200", native["publicSource"]["workflowClientVersion"])
                self.assertEqual(native["publicSource"], row["nativeDescriptorEvidence"]["publicSource"])
                self.assertEqual(native["appIntentDescriptor"], row["appIntentDescriptor"])
                self.assertEqual(specimen["intent"], row["appIntentDescriptor"]["AppIntentIdentifier"])
                self.assertEqual({"AppIntentIdentifier", "BundleIdentifier", "Name", "TeamIdentifier"},
                                 set(row["appIntentDescriptor"]))
                self.assertNotIn("ActionRequiresAppInstallation", row["appIntentDescriptor"])
                self.assertNotIn("downloadURL", json.dumps(native))
                self.assertEqual(adapter.BUNDLE + ".Intents-Extension", row["metadataContainerBundleIdentifier"])

    def test_shared_catalog_enables_only_the_observed_additions(self):
        self.assertEqual((227, 570, 108, 119, 10, 17, 10),
                         tuple(self.catalog[key] for key in ("count", "parameterCount", "descriptorSourceCount",
                               "discoveryOnlyCount", "observedParameterProfileCount", "callableCount",
                               "parameterizedCallableCount")))
        unknown = [r for r in self.catalog["actions"] if r["appIntentDescriptor"] is None]
        self.assertTrue(all(r["shortcutActionIdentifier"] is None and not r["canInsert"]
                            and not r["canCompileWithParameters"] for r in unknown))
        for row in adapter.catalog(self.rows, include_observed_parameters=True)["actions"]:
            self.assertFalse(row["canInsert"] or row["canCompileWithParameters"])
        random = next(r for r in self.catalog["actions"] if r["shortcutActionIdentifier"] == SPECIMENS[0]["identifier"])
        rich = next(r for r in self.catalog["actions"] if r["shortcutActionIdentifier"] == SPECIMENS[1]["identifier"])
        self.assertEqual("appActionsRandomEmoji()", random["insertionSnippet"])
        self.assertTrue(random["canInsert"])
        self.assertFalse(rich["canInsert"])
        self.assertIsNone(rich["insertionSnippet"])
        self.assertTrue(rich["canCompileWithParameters"])
        self.assertEqual("NOT_EXECUTED", rich["nativeRuntimeStatus"])

    def test_rich_text_reuses_the_existing_required_attachment_profile(self):
        rich = adapter.parameter_profiles()[SPECIMENS[1]["identifier"]]
        self.assertEqual([{"name": "richText", "wireType": "output-attachment"}], rich["parameters"])
        self.assertEqual([], rich["unobservedParameters"])
        self.assertTrue(rich["allObservedParametersRequired"])
        self.assertTrue(rich["referenceProducerPrecedesConsumer"])
        self.assertFalse(rich["nativeRuntimeVerified"])
        detail = CONSUMER.describe_action(adapter, self.catalog, "UseSystemFontInRichTextIntent")
        self.assertEqual(["richText"], [p["name"] for p in detail["parameterDetails"]])
        self.assertFalse(detail["parameterDetails"][0]["metadataOptional"])
        self.assertTrue(detail["parameterDetails"][0]["requiredForObservedProfile"])
        self.assertFalse(detail["metadataDefaultsAreWireDefaults"])
        self.assertIsNone(detail["parameterDetails"][0]["acceptedEnumValues"])

    def test_both_snippet_dialects_bind_existing_source_references(self):
        for mode in ("legacy", "v2"):
            with self.subTest(mode=mode):
                random = CONSUMER.selected_snippet(adapter, self.rows, self.state, self.catalog,
                                                   "appActionsRandomEmoji", mode)
                self.assertEqual("appActionsRandomEmoji()", random["insertionSnippet"])
                self.assertIsNotNone(random["standaloneSource"])
                rich = CONSUMER.selected_snippet(adapter, self.rows, self.state, self.catalog,
                    "appActionsUseSystemFontInRichText", mode, {"richText": {"reference": "rich"}})
                self.assertEqual("appActionsUseSystemFontInRichText(rich)", rich["insertionSnippet"])
                self.assertEqual(["rich"], rich["requiredBindings"])
                self.assertIsNone(rich["standaloneSource"])
                self.assertFalse(rich["sourceBindingsVerified"] or rich["nativeRuntimeVerified"])
                self.assertIn("variable richText: 'richText'", rich["declarations"])
                self.assertNotIn("ActionRequiresAppInstallation", rich["declarations"])
                self.assertNotIn(" appActionsUseSystemFontInRichText(",
                                 adapter.library(self.rows, self.state, mode))

    def test_missing_extra_literal_and_injected_arguments_are_rejected(self):
        invalid = ({}, {"richText": "literal"}, {"richText": None},
                   {"richText": {"reference": "rich"}, "font": "system"},
                   {"richText": {"reference": "rich"}, "UUID": "not an authoring argument"},
                   {"richText": {"reference": "rich", "Value": {}}},
                   {"richText": {"reference": 'rich); show("injected"'}},
                   {"richText": {"reference": ""}}, {"richText": {"reference": 1}})
        for arguments in invalid:
            with self.subTest(arguments=arguments), self.assertRaises(adapter.GateError) as caught:
                CONSUMER.selected_snippet(adapter, self.rows, self.state, self.catalog,
                    "appActionsUseSystemFontInRichText", "v2", arguments)
            self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)

    def test_comparator_preserves_types_and_values_without_container_aliases(self):
        shared = []
        self.assertEqual(typed_plist_value({"a": shared, "b": shared}),
                         typed_plist_value({"a": [], "b": []}))
        date = dt.datetime(2026, 12, 4, 16, 4, 55)
        pairs = [(True, 1), (1, 1.0), (0.0, -0.0),
                 (b"data", "data"), (date, date.isoformat()),
                 (plistlib.UID(1), 1), ({"a": 1}, {"b": 1}),
                 ([1, 2], [2, 1]), ("original", "changed")]
        for left, right in pairs:
            with self.subTest(left_type=type(left).__name__, right_type=type(right).__name__):
                self.assertNotEqual(typed_plist_value(left), typed_plist_value(right))

    def test_new_profile_still_requires_its_separate_opt_in(self):
        ordinary = adapter.catalog(self.rows, self.state)
        with self.assertRaises(adapter.GateError) as caught:
            CONSUMER.selected_snippet(adapter, self.rows, self.state, ordinary,
                "appActionsUseSystemFontInRichText", "v2", {"richText": {"reference": "rich"}})
        self.assertEqual("E_ACTION_INELIGIBLE", caught.exception.code)


@unittest.skipUnless(os.environ.get("CHERRI_ACTIONS_PUBLIC_EXAMPLES"),
                     "Set CHERRI_ACTIONS_PUBLIC_EXAMPLES to the retained original public assets")
class PublicNativeOriginals(unittest.TestCase):
    def test_original_native_assets_prove_full_descriptors_and_parameter_keys(self):
        for specimen in SPECIMENS:
            with self.subTest(intent=specimen["intent"]):
                data = original_path(specimen).read_bytes()
                self.assertEqual(specimen["sha256"], digest(data))
                self.assertTrue(data.startswith(b"bplist00"))
                workflow = plistlib.loads(data)
                action = workflow["WFWorkflowActions"][specimen["index"]]
                native = observation(specimen)
                self.assertEqual(action["WFWorkflowActionIdentifier"], native["shortcutActionIdentifier"])
                parameters = action["WFWorkflowActionParameters"]
                self.assertEqual(json.dumps(parameters["AppIntentDescriptor"], sort_keys=True),
                                 json.dumps(native["appIntentDescriptor"], sort_keys=True))
                self.assertEqual(sorted(set(parameters) - {"AppIntentDescriptor", "UUID", "CustomOutputName"}),
                                 native["observedParameterKeys"])
                self.assertEqual(workflow["WFWorkflowClientVersion"], native["publicSource"]["workflowClientVersion"])
                self.assertNotIn(parameters["UUID"], json.dumps(native))

    def test_comparator_detects_original_uuid_descriptor_and_action_order_changes(self):
        workflow = plistlib.loads(original_path(SPECIMENS[1]).read_bytes())
        original = typed_plist_value(workflow)
        actions = workflow["WFWorkflowActions"]
        variants = []
        changed = copy.deepcopy(workflow)
        changed["WFWorkflowActions"][2]["WFWorkflowActionParameters"]["UUID"] = actions[0]["WFWorkflowActionParameters"]["UUID"]
        variants.append(changed)
        changed = copy.deepcopy(workflow)
        changed["WFWorkflowActions"][2]["WFWorkflowActionParameters"]["AppIntentDescriptor"]["AppIntentIdentifier"] = SPECIMENS[0]["intent"]
        variants.append(changed)
        changed = copy.deepcopy(workflow)
        changed["WFWorkflowActions"][0], changed["WFWorkflowActions"][1] = changed["WFWorkflowActions"][1], changed["WFWorkflowActions"][0]
        variants.append(changed)
        for changed in variants:
            self.assertNotEqual(original, typed_plist_value(changed))

    def test_native_rich_text_refers_to_one_earlier_original_producer(self):
        specimen = SPECIMENS[1]
        workflow = plistlib.loads(original_path(specimen).read_bytes())
        actions = workflow["WFWorkflowActions"]
        attachment = actions[specimen["index"]]["WFWorkflowActionParameters"]["richText"]
        self.assertEqual({"Value", "WFSerializationType"}, set(attachment))
        self.assertEqual("WFTextTokenAttachment", attachment["WFSerializationType"])
        reference = attachment["Value"]
        self.assertEqual({"Type", "OutputName", "OutputUUID"}, set(reference))
        self.assertEqual("ActionOutput", reference["Type"])
        producers = [(index, row) for index, row in enumerate(actions)
                     if row["WFWorkflowActionParameters"].get("UUID") == reference["OutputUUID"]]
        self.assertEqual(1, len(producers))
        index, producer = producers[0]
        self.assertLess(index, specimen["index"])
        self.assertEqual("is.workflow.actions.getrichtextfrommarkdown", producer["WFWorkflowActionIdentifier"])
        self.assertNotIn("CustomOutputName", producer["WFWorkflowActionParameters"])
        # The adapter requires explicit names only for newly authored compiler
        # output. Do not impose that narrower restriction on this native source.
        self.assertNotIn(reference["OutputUUID"], json.dumps(observation(specimen)))


@unittest.skipUnless(os.environ.get("CHERRI_BIN"), "Set CHERRI_BIN for focused actual CLI qualification")
class PublicNativeCompiler(unittest.TestCase):
    def setUp(self):
        self.rows, self.state = adapter.load_authoring_source(), fixture_state()
        self.compiler = Path(os.environ["CHERRI_BIN"])
        expected = os.environ.get("CHERRI_ACTIONS_EXPECTED_COMPILER_SHA256")
        if expected:
            self.assertEqual(expected, digest(self.compiler.read_bytes()))

    def test_both_modes_compile_exact_descriptors_and_real_attachment_references(self):
        for mode in ("legacy", "v2"):
            with self.subTest(mode=mode), tempfile.TemporaryDirectory() as tmp:
                source, output = Path(tmp) / "public.cherri", Path(tmp) / "public.shortcut"
                binding = "const" if mode == "legacy" else "let"
                header = "#include 'actions/text'\n" if mode == "legacy" else ""
                code = (header + f'{binding} rich = getRichTextFromMarkdown("**Actions provider fixture**")\n'
                        f'{binding} first = appActionsUseSystemFontInRichText(rich)\n'
                        f'{binding} second = appActionsUseSystemFontInRichText(rich)\n'
                        f'{binding} emojiOne = appActionsRandomEmoji()\n'
                        f'{binding} emojiTwo = appActionsRandomEmoji()\n'
                        'show(second)\nshow(emojiOne)\nshow(emojiTwo)\n')
                source.write_text(code)
                receipt = adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state, True)
                retain_compiler_case("public-native-" + mode, source, output, receipt)
                workflow = plistlib.loads(output.read_bytes())
                actions = workflow["WFWorkflowActions"]
                providers = [(i, a) for i, a in enumerate(actions)
                             if a["WFWorkflowActionIdentifier"] in {s["identifier"] for s in SPECIMENS}]
                self.assertEqual(4, len(providers))
                provider_uuids = [a["WFWorkflowActionParameters"]["UUID"] for _, a in providers]
                self.assertEqual(4, len(set(provider_uuids)))
                rich_index, producer = next((i, a) for i, a in enumerate(actions)
                    if a.get("WFWorkflowActionParameters", {}).get("CustomOutputName") == "rich")
                producer_parameters = producer["WFWorkflowActionParameters"]
                self.assertEqual("is.workflow.actions.getrichtextfrommarkdown", producer["WFWorkflowActionIdentifier"])
                for index, action in providers:
                    native = next(observation(s) for s in SPECIMENS
                                  if s["identifier"] == action["WFWorkflowActionIdentifier"])
                    parameters = action["WFWorkflowActionParameters"]
                    self.assertEqual(json.dumps(native["appIntentDescriptor"], sort_keys=True),
                                     json.dumps(parameters["AppIntentDescriptor"], sort_keys=True))
                    self.assertEqual(set(native["observedParameterKeys"]),
                                     set(parameters) - {"UUID", "CustomOutputName", "AppIntentDescriptor"})
                    if "richText" in parameters:
                        self.assertGreater(index, rich_index)
                        self.assertEqual({"WFSerializationType": "WFTextTokenAttachment",
                            "Value": {"Type": "ActionOutput", "OutputUUID": producer_parameters["UUID"],
                                      "OutputName": "rich"}}, parameters["richText"])
                self.assertEqual(code, source.read_text())
                self.assertEqual(4, receipt["providerActionCount"])
                self.assertFalse(receipt["signed"] or receipt["executed"] or receipt["nativeRuntimeVerified"])
                self.assertFalse(list(Path(tmp).glob(".cherri-actions-*")))
                self._reject_mutated_compiler_products(workflow)

    def _reject_mutated_compiler_products(self, workflow):
        rich_index = next(i for i, a in enumerate(workflow["WFWorkflowActions"])
                          if a["WFWorkflowActionIdentifier"] == SPECIMENS[1]["identifier"])
        producer_index = next(i for i, a in enumerate(workflow["WFWorkflowActions"])
                              if a.get("WFWorkflowActionParameters", {}).get("CustomOutputName") == "rich")
        def params(value):
            return value["WFWorkflowActions"][rich_index]["WFWorkflowActionParameters"]
        def forward_producer(value):
            producer = value["WFWorkflowActions"].pop(producer_index)
            value["WFWorkflowActions"].append(producer)
        def duplicate_producer(value):
            value["WFWorkflowActions"].append(copy.deepcopy(value["WFWorkflowActions"][producer_index]))
        mutations = {
            "missing richText": ("E_PARAMETER_WIRE", lambda w: params(w).pop("richText")),
            "literal instead of reference": ("E_PARAMETER_WIRE", lambda w: params(w).__setitem__("richText", "fixture")),
            "extra font default": ("E_PARAMETER_WIRE", lambda w: params(w).__setitem__("font", "system")),
            "wrong envelope": ("E_PARAMETER_WIRE", lambda w: params(w)["richText"].__setitem__("WFSerializationType", "WFTextTokenString")),
            "wrong reference type": ("E_PARAMETER_WIRE", lambda w: params(w)["richText"]["Value"].__setitem__("Type", "Variable")),
            "extra coercion": ("E_PARAMETER_WIRE", lambda w: params(w)["richText"]["Value"].__setitem__("Aggrandizements", [])),
            "missing output name": ("E_PARAMETER_WIRE", lambda w: params(w)["richText"]["Value"].pop("OutputName")),
            "unproven output label": ("E_PARAMETER_WIRE", lambda w: w["WFWorkflowActions"][producer_index]["WFWorkflowActionParameters"].pop("CustomOutputName")),
            "forward producer": ("E_PARAMETER_WIRE", forward_producer),
            "duplicate producer": ("E_PARAMETER_WIRE", duplicate_producer),
            "different observed intent": ("E_DESCRIPTOR", lambda w: params(w)["AppIntentDescriptor"].__setitem__("AppIntentIdentifier", SPECIMENS[0]["intent"])),
            "added installation flag": ("E_DESCRIPTOR", lambda w: params(w)["AppIntentDescriptor"].__setitem__("ActionRequiresAppInstallation", True)),
        }
        for label, (code, mutate) in mutations.items():
            with self.subTest(mutation=label):
                changed = copy.deepcopy(workflow)
                mutate(changed)
                with self.assertRaises(adapter.GateError) as caught:
                    adapter.verify_descriptors(plistlib.dumps(changed), self.rows, self.state, True)
                self.assertEqual(code, caught.exception.code)

    def _reject_invalid_argument(self, mode, label):
        binding = "const" if mode == "legacy" else "let"
        code = (f'{binding} rich = text("fixture")\n'
                'appActionsUseSystemFontInRichText(rich, "unobserved")\n') if label == "extra" else (
                "appActionsUseSystemFontInRichText()\n")
        with tempfile.TemporaryDirectory() as tmp:
            source, output = Path(tmp) / "invalid.cherri", Path(tmp) / "previous.shortcut"
            source.write_text(code)
            output.write_bytes(b"KEEP_PREVIOUS_OUTPUT")
            with self.assertRaises(adapter.GateError) as caught:
                adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state, True)
            self.assertEqual(b"KEEP_PREVIOUS_OUTPUT", output.read_bytes())
            self.assertEqual(code, source.read_text())
            self.assertFalse(list(Path(tmp).glob(".cherri-actions-*")))
            folder = evidence_directory("public-native-rejected-" + label + "-" + mode)
            if folder:
                (folder / "source.cherri").write_bytes(source.read_bytes())
                (folder / "previous-output.original").write_bytes(output.read_bytes())
                (folder / "receipt.json").write_text(json.dumps({
                    "status": "REJECTED_WITH_PRIOR_OUTPUT_PRESERVED", "mode": mode,
                    "errorCode": caught.exception.code, "error": str(caught.exception),
                    "compilerSha256": digest(self.compiler.read_bytes()),
                    "syntheticProviderInventory": True, "nativeRuntimeVerified": False}, indent=2) + "\n")
            # V2's second positional parameter is the existing internal
            # descriptor binding. Its override must reach the descriptor guard.
            expected = "E_DESCRIPTOR" if (mode, label) == ("v2", "extra") else "E_COMPILER"
            self.assertEqual(expected, caught.exception.code)

    def test_legacy_extra_argument_preserves_prior_output(self):
        self._reject_invalid_argument("legacy", "extra")

    def test_legacy_missing_argument_preserves_prior_output(self):
        self._reject_invalid_argument("legacy", "missing")

    def test_v2_descriptor_override_preserves_prior_output(self):
        self._reject_invalid_argument("v2", "extra")

    def test_v2_missing_argument_preserves_prior_output(self):
        self._reject_invalid_argument("v2", "missing")

    @unittest.skipUnless(os.environ.get("CHERRI_ACTIONS_PUBLIC_EXAMPLES"),
                         "Original public assets are required for lossless CLI comparison")
    def test_two_original_public_workflows_roundtrip_in_both_modes(self):
        for specimen in SPECIMENS:
            original = original_path(specimen).read_bytes()
            self.assertEqual(specimen["sha256"], digest(original))
            for mode in ("legacy", "v2"):
                with self.subTest(intent=specimen["intent"], mode=mode), tempfile.TemporaryDirectory() as tmp:
                    source, output = Path(tmp) / "imported.cherri", Path(tmp) / "roundtrip.shortcut"
                    folder = evidence_directory("public-roundtrip-" + specimen["stem"] + "-" + mode)
                    processes = []
                    for command in [
                        [str(self.compiler), "import", str(original_path(specimen)), "--mode=" + mode,
                         "--fidelity=lossless", "--output=" + str(source)],
                        [str(self.compiler), "compile", str(source), "--mode=" + mode,
                         "--output=" + str(output), "--skip-sign", "--no-ansi"],
                    ]:
                        started = time.monotonic()
                        result = subprocess.run(command, capture_output=True, text=True, timeout=60)
                        process = {"argv": command, "exitCode": result.returncode,
                                   "durationSeconds": time.monotonic() - started,
                                   "stdout": result.stdout, "stderr": result.stderr}
                        processes.append(process)
                        if folder:
                            (folder / ("process-" + str(len(processes)) + ".original.json")).write_text(
                                json.dumps(process, indent=2) + "\n")
                        self.assertEqual(0, result.returncode, result.stdout + result.stderr)
                    restored = output.read_bytes()
                    original_values = typed_plist_value(plistlib.loads(original))
                    restored_values = typed_plist_value(plistlib.loads(restored))
                    # Preserve actual outputs even when comparison fails.
                    if folder:
                        (folder / "imported.cherri").write_bytes(source.read_bytes())
                        (folder / "unsigned.shortcut").write_bytes(restored)
                        (folder / "receipt.json").write_text(json.dumps({
                            "status": "LOSSLESS_TYPED_PLIST_MATCH" if original_values == restored_values else "TYPED_PLIST_MISMATCH",
                            "mode": mode, "originalSha256": specimen["sha256"], "outputSha256": digest(restored),
                            "originalTypedValueSha256": digest(repr(original_values).encode()),
                            "restoredTypedValueSha256": digest(repr(restored_values).encode()),
                            "binaryByteIdentical": original == restored,
                            "compilerSha256": digest(self.compiler.read_bytes()),
                            "actionCount": len(plistlib.loads(original)["WFWorkflowActions"]),
                            "signed": False, "nativeImported": False, "executed": False,
                            "nativeRuntimeVerified": False}, indent=2) + "\n")
                    self.assertEqual(original_values, restored_values)
                    self.assertEqual(original, original_path(specimen).read_bytes())


if __name__ == "__main__":
    unittest.main(verbosity=2)
