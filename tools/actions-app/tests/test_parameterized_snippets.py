"""Argument-aware consumer snippets use the original provider and compiler.

Inventories and input values here are synthetic test data. Only the stored,
hash-checked provider metadata and wire profiles establish supported shapes.
"""
import copy
import json
import os
from pathlib import Path
import plistlib
import subprocess
import tempfile
import unittest

from test_actions_app import retain_compiler_case
from test_actions_consumers import ADAPTER, CONSUMER, ROOT, TOOLS, provider


ARGUMENTS = {
    "appActionsColor": {"color": {"reference": "seed"}},
    "appActionsCreateColorImage": {"height": "24", "color": {"reference": "seed"}, "width": "32"},
    "appActionsPickColor": {"initialColor": {"reference": "shade"}},
    "appActionsSortList": {"sortType": "natural", "list": {"reference": "items"}},
}


class ParameterizedSnippetTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory(prefix="cherri-parameter-snippet-")
        self.addCleanup(self.temporary.cleanup)
        self.folder = Path(self.temporary.name)
        self.record = self.folder / "synthetic-provider.json"
        self.record.write_text(json.dumps(provider()))
        self.rows, self.state, self.catalog = CONSUMER.shared_catalog(
            ADAPTER, self.record, True, "macos", True)

    def snippet(self, name, arguments, mode="v2", catalog=None):
        return CONSUMER.selected_snippet(
            ADAPTER, self.rows, self.state, self.catalog if catalog is None else catalog,
            name, mode, arguments)

    def assert_gate(self, code, callback):
        with self.assertRaises(ADAPTER.GateError) as error:
            callback()
        self.assertEqual(code, error.exception.code)

    def test_both_dialects_preserve_profile_order_and_original_declarations(self):
        for mode in ("legacy", "v2"):
            text = '"{seed}"' if mode == "legacy" else 'f"{seed}"'
            expected = {
                "appActionsColor": ("appActionsColor(" + text + ")", ["seed"]),
                "appActionsCreateColorImage": (
                    "appActionsCreateColorImage(" + text + ', "32", "24")', ["seed"]),
                "appActionsPickColor": ("appActionsPickColor(shade)", ["shade"]),
                "appActionsSortList": ('appActionsSortList(items, "natural")', ["items"]),
            }
            for name, (call, bindings) in expected.items():
                with self.subTest(mode=mode, name=name):
                    result = self.snippet(name, ARGUMENTS[name], mode)
                    row = next(r for r in self.rows if r["shortcutActionIdentifier"]
                               == result["action"]["shortcutActionIdentifier"])
                    self.assertEqual(call, result["insertionSnippet"])
                    self.assertEqual(call + "\n", result["sourceFragment"])
                    self.assertEqual(bindings, result["requiredBindings"])
                    self.assertEqual(ADAPTER.library([row], self.state, mode, True),
                                     result["declarations"])
                    self.assertEqual("cherri.actions-app-consumer-snippet/v2", result["schema"])
                    self.assertIsNone(result["standaloneSource"])
                    self.assertFalse(result["sourceBindingsVerified"])
                    self.assertFalse(result["action"]["canInsert"])
                    self.assertFalse(any(result[k] for k in
                                         ("signed", "imported", "executed", "nativeRuntimeVerified")))

    def test_opt_in_is_required_even_with_well_formed_arguments(self):
        disabled = ADAPTER.catalog(self.rows, self.state, False)
        for name, arguments in ARGUMENTS.items():
            with self.subTest(name=name):
                self.assert_gate("E_ACTION_INELIGIBLE",
                                 lambda: self.snippet(name, arguments, catalog=disabled))
                self.assert_gate("E_ACTION_INELIGIBLE", lambda: self.snippet(name, None))
        self.assert_gate("E_PROVIDER_DISABLED", lambda: CONSUMER.selected_snippet(
            ADAPTER, self.rows, None, self.catalog, "appActionsColor", "v2",
            ARGUMENTS["appActionsColor"]))

    def test_optional_metadata_never_inserts_unobserved_defaults(self):
        for name, key, value in (("appActionsColor", "opacity", 1.0),
                                 ("appActionsColor", "shouldSetOpacity", False),
                                 ("appActionsPickColor", "referenceImage", {"reference": "image"}),
                                 ("appActionsSortList", "ascending", True)):
            with self.subTest(name=name, key=key):
                arguments = {**ARGUMENTS[name], key: value}
                self.assert_gate("E_ACTION_ARGUMENTS", lambda: self.snippet(name, arguments))
        self.assert_gate("E_ACTION_ARGUMENTS", lambda: self.snippet("appActionsPickColor", {}))

    def test_exact_required_names_and_value_types_are_enforced(self):
        invalid = [
            ("appActionsColor", {}),
            ("appActionsColor", {"Color": {"reference": "seed"}}),
            ("appActionsColor", {"color": "FF0000"}),
            ("appActionsColor", {"color": None}),
            ("appActionsSortList", {"list": {"reference": "items"}, "sortType": "random"}),
            ("appActionsSortList", {"list": {"reference": "items"}, "sortType": 0}),
        ]
        for value in (32, True, None, "", "0", "00", "-1", "1.5", "+2", " 3", "2\n"):
            invalid.append(("appActionsCreateColorImage",
                            {**ARGUMENTS["appActionsCreateColorImage"], "width": value}))
        for name, arguments in invalid:
            with self.subTest(name=name, arguments=arguments):
                self.assert_gate("E_ACTION_ARGUMENTS", lambda: self.snippet(name, arguments))
        # Preserve exact accepted text, including leading zeros.
        result = self.snippet("appActionsCreateColorImage",
                              {**ARGUMENTS["appActionsCreateColorImage"], "width": "0032"})
        self.assertIn('"0032"', result["insertionSnippet"])

    def test_source_references_cannot_inject_code_or_extra_wire_fields(self):
        for value in ("seed", {"reference": "seed", "UUID": "invented"},
                      {"reference": ""}, {"reference": "seed}\")\nshow(\"extra"},
                      {"reference": "items[0]"}, {"reference": 1}, {"reference": "seed\n"},
                      {"reference": "1seed"}, {"reference": "seed-name"}):
            with self.subTest(value=value):
                self.assert_gate("E_ACTION_ARGUMENTS",
                                 lambda: self.snippet("appActionsColor", {"color": value}))
        self.assertIn('f"{seed_2}"', self.snippet(
            "appActionsColor", {"color": {"reference": "seed_2"}})["insertionSnippet"])

    def test_json_rejects_ambiguous_duplicate_names_and_nonobjects(self):
        for raw in ('{"color":1,"color":2}',
                    '{"color":{"reference":"one","reference":"two"}}',
                    "null", "[]", "true", '"text"', '{"color":', '{"color":1,}'):
            with self.subTest(raw=raw):
                self.assert_gate("E_ACTION_ARGUMENTS", lambda: CONSUMER.parse_arguments(ADAPTER, raw))
        self.assertEqual(ARGUMENTS["appActionsColor"], CONSUMER.parse_arguments(
            ADAPTER, '{"color":{"reference":"seed"}}'))

    def test_no_argument_contract_and_exact_selection_remain_compatible(self):
        for arguments in (None, {}):
            result = self.snippet("appActionsIsOnline", arguments)
            self.assertEqual("cherri.actions-app-consumer-snippet/v1", result["schema"])
            self.assertIn("appActionsIsOnline()", result["standaloneSource"])
        self.assert_gate("E_ACTION_ARGUMENTS",
                         lambda: self.snippet("appActionsIsOnline", {"unexpected": 1}))
        self.assert_gate("E_ACTION_SELECTION",
                         lambda: self.snippet("Color", ARGUMENTS["appActionsColor"]))
        self.assert_gate("E_MODE",
                         lambda: self.snippet("appActionsColor", ARGUMENTS["appActionsColor"], "auto"))
        by_identifier = self.snippet(ADAPTER.BUNDLE + ".ColorIntent", ARGUMENTS["appActionsColor"])
        self.assertEqual(self.snippet("appActionsColor", ARGUMENTS["appActionsColor"]), by_identifier)

    def test_cli_and_skill_wrapper_share_arguments_gates_and_original_metadata(self):
        script = ROOT / "skills/cherri-shortcuts/scripts/actions-app.sh"
        command = ["sh", str(script), "snippet", "appActionsCreateColorImage",
                   "--arguments-json", json.dumps(ARGUMENTS["appActionsCreateColorImage"]),
                   "--enable-actions-app", "--provider-state", str(self.record)]
        disabled = subprocess.run(command, capture_output=True, text=True, timeout=20)
        self.assertEqual(1, disabled.returncode)
        self.assertEqual("E_ACTION_INELIGIBLE", json.loads(disabled.stderr)["code"])
        enabled = subprocess.run(command + ["--enable-observed-parameters"],
                                 capture_output=True, text=True, timeout=20)
        self.assertEqual(0, enabled.returncode, enabled.stderr)
        self.assertEqual('appActionsCreateColorImage(f"{seed}", "32", "24")',
                         json.loads(enabled.stdout)["insertionSnippet"])
        # Metadata-only describe requires no compiler, provider, or working-directory import.
        describe = subprocess.run(["sh", str(script), "describe", "SortListIntent"],
                                  cwd=self.folder, capture_output=True, text=True, timeout=20,
                                  env={**os.environ, "CHERRI_BIN": "/does/not/exist"})
        self.assertEqual(0, describe.returncode, describe.stderr)
        result = json.loads(describe.stdout)
        original = next(r for r in ADAPTER.load_discovery()["actions"]
                        if r["intentIdentifier"] == "SortListIntent")
        self.assertEqual(original["parameters"], result["parameterMetadata"])
        self.assertFalse(result["catalog"]["providerEnabled"])


class ParameterDescriptionTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.rows, _, cls.catalog = CONSUMER.shared_catalog(ADAPTER)
        cls.discovery = ADAPTER.load_discovery()["actions"]

    def test_all_570_parameters_match_original_discovery_without_new_identifiers(self):
        count = 0
        for original in self.discovery:
            with self.subTest(intent=original["intentIdentifier"]):
                result = CONSUMER.describe_action(ADAPTER, self.catalog, original["intentIdentifier"])
                self.assertEqual(original["parameters"], result["parameterMetadata"])
                self.assertEqual(original["metadataContainerBundleIdentifier"],
                                 result["metadataContainerBundleIdentifier"])
                self.assertFalse(result["metadataDefaultsAreWireDefaults"])
                self.assertFalse(result["nativeRuntimeVerified"])
                self.assertFalse(result["action"]["canInsert"])
                count += len(result["parameterDetails"])
        self.assertEqual((227, 570), (len(self.discovery), count))

    def test_tagged_defaults_remain_distinct_from_absence_and_empty_string(self):
        defaults, empty, absent = [], [], []
        for original in self.discovery:
            result = CONSUMER.describe_action(ADAPTER, self.catalog, original["intentIdentifier"])
            for parameter, detail in zip(original["parameters"], result["parameterDetails"]):
                entries = parameter.get("typeSpecificMetadata", [])
                key = "LNValueTypeSpecificMetadataKeyDefaultValue"
                if key in entries[::2]:
                    expected = entries[entries.index(key) + 1]
                    self.assertTrue(detail["hasDefaultMetadata"])
                    self.assertEqual(expected, detail["defaultValueMetadata"])
                    defaults.append(expected)
                    if expected == {"string": {"wrapper": ""}}:
                        empty.append(detail)
                else:
                    self.assertFalse(detail["hasDefaultMetadata"])
                    self.assertIsNone(detail["defaultValueMetadata"])
                    absent.append(detail)
        self.assertTrue(empty and absent)
        integer = next(v for v in defaults if v == {"int": {"wrapper": 1}})
        self.assertIs(type(integer["int"]["wrapper"]), int)

    def test_optional_metadata_does_not_relax_observed_profile(self):
        result = CONSUMER.describe_action(ADAPTER, self.catalog, "PickColorIntent")
        detail = next(p for p in result["parameterDetails"] if p["name"] == "initialColor")
        self.assertTrue(detail["metadataOptional"])
        self.assertTrue(detail["requiredForObservedProfile"])
        self.assertEqual("output-attachment", detail["observedWireProfile"]["wireType"])
        self.assertFalse(result["action"]["canCompileWithParameters"])

    def test_unknown_descriptor_metadata_stays_disabled_and_enum_is_not_invented(self):
        unknown = next(r for r in self.catalog["actions"] if r["appIntentDescriptor"] is None
                       and r["parameters"])
        result = CONSUMER.describe_action(ADAPTER, self.catalog, unknown["intentIdentifier"])
        self.assertIsNone(result["action"]["shortcutActionIdentifier"])
        self.assertIsNone(result["action"]["cherriName"])
        self.assertIsNone(result["action"]["appIntentDescriptor"])
        sort = CONSUMER.describe_action(ADAPTER, self.catalog, "SortListIntent")
        enum = next(p for p in sort["parameterMetadata"] if p["name"] == "sortType")
        self.assertEqual("SortTypeAppEnum",
                         enum["valueType"]["linkEnumeration"]["wrapper"]["identifier"])
        detail = next(p for p in sort["parameterDetails"] if p["name"] == "sortType")
        self.assertEqual(["natural"], detail["observedWireProfile"]["values"])
        self.assertNotIn("enumValues", enum)

    def test_metadata_selection_requires_unique_exact_action(self):
        for name in ("sort", "", None):
            with self.subTest(name=name), self.assertRaises(ADAPTER.GateError):
                CONSUMER.describe_action(ADAPTER, self.catalog, name)
        repeated = copy.deepcopy(self.catalog)
        repeated["actions"].append(next(r for r in repeated["actions"]
                                        if r.get("intentIdentifier") == "SortListIntent"))
        with self.assertRaises(ADAPTER.GateError):
            CONSUMER.describe_action(ADAPTER, repeated, "SortListIntent")


@unittest.skipUnless(os.environ.get("CHERRI_BIN"), "Set CHERRI_BIN for actual compiler qualification")
class GeneratedSnippetCompilerTests(unittest.TestCase):
    def test_generated_fragments_compile_in_both_dialects_with_exact_native_wire(self):
        with tempfile.TemporaryDirectory(prefix="cherri-snippets-compiler-") as tmp:
            folder = Path(tmp)
            state_path = folder / "synthetic-provider.json"
            state_path.write_text(json.dumps(provider()))
            rows, state, catalog = CONSUMER.shared_catalog(ADAPTER, state_path, True, "macos", True)
            for mode in ("legacy", "v2"):
                with self.subTest(mode=mode):
                    sources = {name: CONSUMER.selected_snippet(
                        ADAPTER, rows, state, catalog, name, mode, arguments)
                        for name, arguments in ARGUMENTS.items()}
                    binding = "const" if mode == "legacy" else "let"
                    code = f'{binding} seed = text("FF0000")\n{binding} items = list("item10", "item2")\n'
                    for name, variable in zip(ARGUMENTS, ("shade", "image", "picked", "sorted")):
                        code += f'{binding} {variable} = {sources[name]["sourceFragment"]}'
                    code += "show(sorted)\n"
                    source, output = folder / (mode + ".cherri"), folder / (mode + ".shortcut")
                    source.write_text(code)
                    receipt = ADAPTER.compile_source(
                        Path(os.environ["CHERRI_BIN"]), source, output, mode, rows, state, True)
                    retain_compiler_case("generated-parameter-snippets-" + mode, source, output, receipt)
                    self.assertEqual(code, source.read_text())
                    actions = plistlib.loads(output.read_bytes())["WFWorkflowActions"]
                    providers = [a for a in actions
                                 if a["WFWorkflowActionIdentifier"].startswith(ADAPTER.BUNDLE + ".")]
                    self.assertEqual(4, len(providers))
                    producers = {a.get("WFWorkflowActionParameters", {}).get("CustomOutputName"):
                                 a.get("WFWorkflowActionParameters", {}) for a in actions}

                    def reference(name):
                        return {"Type": "ActionOutput", "OutputUUID": producers[name]["UUID"],
                                "OutputName": name}

                    text_token = {"WFSerializationType": "WFTextTokenString",
                                  "Value": {"string": "\ufffc",
                                            "attachmentsByRange": {"{0, 1}": reference("seed")}}}

                    def attachment(name):
                        return {"WFSerializationType": "WFTextTokenAttachment", "Value": reference(name)}

                    expected = {
                        "ColorIntent": {"color": text_token},
                        "CreateColorImageIntent": {"color": text_token, "width": "32", "height": "24"},
                        "PickColorIntent": {"initialColor": attachment("shade")},
                        "SortListIntent": {"list": attachment("items"), "sortType": "natural"},
                    }
                    for action in providers:
                        identifier = action["WFWorkflowActionIdentifier"]
                        row = next(r for r in rows if r["shortcutActionIdentifier"] == identifier)
                        parameters = action["WFWorkflowActionParameters"]
                        self.assertEqual(row["appIntentDescriptor"], parameters["AppIntentDescriptor"])
                        values = {k: v for k, v in parameters.items()
                                  if k not in {"AppIntentDescriptor", "UUID", "CustomOutputName"}}
                        self.assertEqual(expected[identifier.rsplit(".", 1)[-1]], values)
                    self.assertEqual(4, receipt["providerActionCount"])
                    self.assertTrue(receipt["observedParameterProfilesEnabled"])
                    self.assertFalse(receipt["nativeRuntimeVerified"])
                    self.assertEqual(1 if mode == "v2" else 0, sum(
                        a["WFWorkflowActionIdentifier"] == "is.workflow.actions.nothing" for a in actions))
                    self.assertFalse(list(folder.glob(".cherri-actions-*")))

    def test_unbound_generated_reference_cannot_publish_or_replace_output(self):
        with tempfile.TemporaryDirectory(prefix="cherri-snippet-unbound-") as tmp:
            folder = Path(tmp)
            state_path = folder / "synthetic-provider.json"
            state_path.write_text(json.dumps(provider()))
            rows, state, catalog = CONSUMER.shared_catalog(ADAPTER, state_path, True, "macos", True)
            for mode in ("legacy", "v2"):
                with self.subTest(mode=mode):
                    result = CONSUMER.selected_snippet(
                        ADAPTER, rows, state, catalog, "appActionsPickColor", mode,
                        {"initialColor": {"reference": "missingProducer"}})
                    source, output = folder / (mode + ".cherri"), folder / (mode + ".shortcut")
                    source.write_text(result["sourceFragment"])
                    output.write_bytes(b"PREVIOUS_OUTPUT")
                    with self.assertRaises(ADAPTER.GateError):
                        ADAPTER.compile_source(Path(os.environ["CHERRI_BIN"]), source, output,
                                               mode, rows, state, True)
                    self.assertEqual(b"PREVIOUS_OUTPUT", output.read_bytes())
                    self.assertFalse(list(folder.glob(".cherri-actions-*")))


if __name__ == "__main__":
    unittest.main(verbosity=2)
