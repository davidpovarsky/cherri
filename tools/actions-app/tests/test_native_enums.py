"""Native enum metadata completes bounded Actions authoring, not runtime proof.

Provider inventories, input values and malformed fixtures are synthetic. Exact
metadata comes from the retained, hash-checked Actions 4.0.1 bundle extraction.
"""
import copy
import hashlib
import json
import os
from pathlib import Path
import plistlib
import tempfile
import unittest
from unittest.mock import patch

import test_actions_app as action_tests
from test_actions_app import extractor, fixture_state, retain_compiler_case
from test_actions_consumers import ADAPTER, CONSUMER
from test_observed_parameters import fixture_workflow


SORT_VALUES = ["natural", "localized", "localizedCaseInsensitive", "number"]
SORT_IDENTIFIER = ADAPTER.BUNDLE + ".SortListIntent"
ORIGINAL_OBSERVATIONS_SHA256 = "96b6cda935025ee357ea06c2e448007f0135304e30960aa54a99c42e7de8a9dd"


class NativeEnumExtraction(unittest.TestCase):
    def make_fixture(self):
        temporary = tempfile.TemporaryDirectory(prefix="cherri-enum-extraction-")
        self.addCleanup(temporary.cleanup)
        app = Path(temporary.name) / "Actions.app"
        root = action_tests.MetadataExtraction().make_container(app, ADAPTER.BUNDLE, "macos")
        path = root / "Resources/Metadata.appintents/extract.actionsdata"
        return app, root, path

    def metadata(self, value="one"):
        return {"actions": {"FixtureIntent": {
            "identifier": "FixtureIntent", "parameters": [{"name": "mode", "valueType": {
                "linkEnumeration": {"wrapper": {"identifier": "FixtureEnum"}}}}]}},
            "enums": [{"identifier": "FixtureEnum", "cases": [{"identifier": value}],
                       "displayTypeName": {"key": "Synthetic fixture"}}]}

    def test_same_enum_identifier_in_two_containers_remains_distinct(self):
        app, root, path = self.make_fixture()
        path.write_text(json.dumps(self.metadata("main")))
        extension = action_tests.MetadataExtraction().make_container(
            root / "Extensions/Fixture.appex", ADAPTER.BUNDLE + ".Fixture", "macos")
        other = extension / "Resources/Metadata.appintents/extract.actionsdata"
        other.write_text(json.dumps(self.metadata("extension")))
        result = extractor.extract(app)
        self.assertEqual(2, result["enumCount"])
        index = ADAPTER.enumeration_index(result)
        self.assertEqual("main", index[(ADAPTER.BUNDLE, "FixtureEnum")]["definition"]["cases"][0]["identifier"])
        self.assertEqual("extension", index[(ADAPTER.BUNDLE + ".Fixture", "FixtureEnum")]["definition"]["cases"][0]["identifier"])
        self.assertNotEqual(index[(ADAPTER.BUNDLE, "FixtureEnum")]["metadataSourceSha256"],
                            index[(ADAPTER.BUNDLE + ".Fixture", "FixtureEnum")]["metadataSourceSha256"])
        self.assertFalse(result["nativeRuntimeVerified"])
        self.assertEqual(result, extractor.extract(app))

    def test_invalid_or_duplicate_native_enum_records_are_rejected(self):
        app, _, path = self.make_fixture()
        invalid = [None, {}, [None], [{}], [{"identifier": "", "cases": [{"identifier": "one"}]}],
                   [{"identifier": "FixtureEnum", "cases": []}],
                   [{"identifier": "FixtureEnum", "cases": {}}],
                   [{"identifier": "FixtureEnum", "cases": [None]}],
                   [{"identifier": "FixtureEnum", "cases": [{"identifier": True}]}],
                   [{"identifier": "FixtureEnum", "cases": [{"identifier": ""}]}],
                   [{"identifier": "FixtureEnum", "cases": [{"identifier": "one"}, {"identifier": "one"}]}]]
        valid = self.metadata()["enums"][0]
        invalid.append([valid, copy.deepcopy(valid)])
        for enums in invalid:
            with self.subTest(enums=enums):
                metadata = self.metadata()
                metadata["enums"] = enums
                path.write_text(json.dumps(metadata))
                with self.assertRaises(ValueError):
                    extractor.extract(app)

    def test_enum_reference_cannot_fall_back_to_another_container(self):
        app, root, path = self.make_fixture()
        metadata = self.metadata()
        metadata["enums"] = []
        path.write_text(json.dumps(metadata))
        extension = action_tests.MetadataExtraction().make_container(
            root / "Extensions/Fixture.appex", ADAPTER.BUNDLE + ".Fixture", "macos")
        (extension / "Resources/Metadata.appintents/extract.actionsdata").write_text(
            json.dumps(self.metadata()))
        with self.assertRaisesRegex(ValueError, "missing from its container"):
            extractor.extract(app)

    def test_malformed_enum_reference_is_rejected_before_export(self):
        app, _, path = self.make_fixture()
        invalid = [None, {}, {"wrapper": None}, {"wrapper": {"identifier": []}},
                   {"wrapper": {"identifier": "FixtureEnum", "other": True}},
                   {"wrapper": {"identifier": "UnknownEnum"}}]
        for link in invalid:
            with self.subTest(link=link):
                metadata = self.metadata()
                metadata["actions"]["FixtureIntent"]["parameters"][0]["valueType"]["linkEnumeration"] = link
                path.write_text(json.dumps(metadata))
                with self.assertRaisesRegex(ValueError, "enumeration"):
                    extractor.extract(app)


@unittest.skipUnless(os.environ.get("CHERRI_ACTIONS_ORIGINAL_BUNDLE"),
                     "Set CHERRI_ACTIONS_ORIGINAL_BUNDLE for retained original bundle qualification")
class RetainedOriginalEnums(unittest.TestCase):
    def test_original_bundle_hashes_and_complete_enum_records_reproduce(self):
        app = Path(os.environ["CHERRI_ACTIONS_ORIGINAL_BUNDLE"])
        discovery = ADAPTER.load_discovery()
        original_count, cases, references = 0, 0, 0
        for container in discovery["containers"]:
            metadata_bytes = (app / container["metadataPath"]).read_bytes()
            info_bytes = (app / container["infoPlistPath"]).read_bytes()
            self.assertEqual(container["metadataSha256"], hashlib.sha256(metadata_bytes).hexdigest())
            self.assertEqual(container["infoPlistSha256"], hashlib.sha256(info_bytes).hexdigest())
            original = json.loads(metadata_bytes)
            self.assertEqual(original["enums"], container["enums"])
            original_count += len(original["enums"])
            cases += sum(len(row["cases"]) for row in original["enums"])
            by_id = {row["identifier"]: row for row in original["enums"]}
            catalog = ADAPTER.catalog(ADAPTER.load_authoring_source())
            for identifier, action in original["actions"].items():
                enum_parameters = [p for p in action["parameters"]
                                   if "linkEnumeration" in p.get("valueType", {})]
                if not enum_parameters:
                    continue
                described = CONSUMER.describe_action(ADAPTER, catalog, identifier)
                for parameter in enum_parameters:
                    references += 1
                    enum_id = parameter["valueType"]["linkEnumeration"]["wrapper"]["identifier"]
                    detail = next(p for p in described["parameterDetails"] if p["name"] == parameter["name"])
                    self.assertEqual(by_id[enum_id], detail["enumMetadata"]["definition"])
                    self.assertEqual(container["bundleIdentifier"],
                                     detail["enumMetadata"]["metadataContainerBundleIdentifier"])
                    self.assertEqual(container["metadataSha256"],
                                     detail["enumMetadata"]["metadataSourceSha256"])
                    self.assertFalse(described["metadataEnumValuesAreWireObservations"])
                    self.assertFalse(detail["enumMetadata"]["nativeRuntimeVerified"])
        self.assertEqual((65, 484, 65), (original_count, cases, references))
        self.assertEqual(discovery, extractor.extract(app))
        self.assertEqual(discovery, extractor.extract(app))


class NativeEnumContract(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.rows, cls.state = ADAPTER.load_authoring_source(), fixture_state()
        cls.discovery = ADAPTER.load_discovery()
        cls.catalog = ADAPTER.catalog(cls.rows, cls.state, True)

    def test_original_wire_observations_and_native_enum_evidence_stay_distinct(self):
        native = ADAPTER.load_native_descriptors()
        prior = {k: v for k, v in native.items() if k != "parameterVariants"}
        prior["observations"] = native["observations"][:9]
        prior_bytes = (json.dumps(prior, indent=2, sort_keys=True, ensure_ascii=False) + "\n").encode()
        self.assertEqual(ORIGINAL_OBSERVATIONS_SHA256, hashlib.sha256(prior_bytes).hexdigest())
        original = next(r for r in ADAPTER.load_native_descriptors()["observations"]
                        if r["shortcutActionIdentifier"] == SORT_IDENTIFIER)
        original_parameter = next(p for p in original["parameterWireProfile"]["parameters"]
                                  if p["name"] == "sortType")
        self.assertEqual(["natural"], original_parameter["values"])
        self.assertNotIn("metadataEnum", original_parameter)
        profiles = ADAPTER.parameter_profiles()
        expanded = [(identifier, parameter) for identifier, profile in profiles.items()
                    for parameter in profile["parameters"] if "metadataEnum" in parameter]
        self.assertEqual(1, len(expanded))
        identifier, parameter = expanded[0]
        self.assertEqual(SORT_IDENTIFIER, identifier)
        self.assertEqual(["natural"], parameter["values"])
        self.assertEqual(["natural"], parameter["observedValues"])
        self.assertEqual(SORT_VALUES, ADAPTER.parameter_enum_values(parameter))
        self.assertEqual(ADAPTER.BUNDLE + ".Intents-Extension",
                         parameter["metadataEnum"]["metadataContainerBundleIdentifier"])
        self.assertEqual("9b8ed9df8263aa549e7e649aefb28a363cca9f037176abdaea57123aedc705f3",
                         parameter["metadataEnum"]["metadataSourceSha256"])
        self.assertFalse(parameter["metadataEnum"]["nativeRuntimeVerified"])
        self.assertEqual(["ascending"], profiles[SORT_IDENTIFIER]["unobservedParameters"])
        self.assertEqual(10, len(profiles))

    def test_describe_supplies_metadata_choices_without_new_descriptors_or_defaults(self):
        result = CONSUMER.describe_action(ADAPTER, self.catalog, "SortListIntent")
        detail = next(p for p in result["parameterDetails"] if p["name"] == "sortType")
        self.assertEqual(SORT_VALUES, detail["acceptedEnumValues"])
        self.assertEqual(SORT_VALUES, [r["identifier"] for r in detail["enumMetadata"]["definition"]["cases"]])
        self.assertEqual(["natural"], detail["observedWireProfile"]["values"])
        self.assertEqual({"string": {"wrapper": "natural"}}, detail["defaultValueMetadata"])
        self.assertFalse(result["metadataDefaultsAreWireDefaults"])
        self.assertFalse(result["metadataEnumValuesAreWireObservations"])
        self.assertEqual(65, result["catalog"]["enumCount"])
        other = CONSUMER.describe_action(ADAPTER, self.catalog, "SortListOfDictionariesIntent")
        other_detail = next(p for p in other["parameterDetails"] if p["name"] == "sortType")
        self.assertEqual(SORT_VALUES, [r["identifier"] for r in other_detail["enumMetadata"]["definition"]["cases"]])
        self.assertIsNone(other_detail["acceptedEnumValues"])
        self.assertIsNone(other["action"]["appIntentDescriptor"])
        self.assertIsNone(other["action"]["shortcutActionIdentifier"])
        self.assertFalse(other["action"]["canCompileWithParameters"])
        self.assertEqual(119, self.catalog["discoveryOnlyCount"])

    def test_all_four_native_values_generate_both_dialect_snippets(self):
        declaration = "enum appActionsSortListSortTypeObserved { 'natural', 'localized', 'localizedCaseInsensitive', 'number' }"
        for mode in ("legacy", "v2"):
            for value in SORT_VALUES:
                with self.subTest(mode=mode, value=value):
                    result = CONSUMER.selected_snippet(
                        ADAPTER, self.rows, self.state, self.catalog, "appActionsSortList",
                        mode, {"list": {"reference": "items"}, "sortType": value})
                    self.assertEqual('appActionsSortList(items, "' + value + '")', result["insertionSnippet"])
                    self.assertIn(declaration, result["declarations"])
                    self.assertNotIn("ascending:", result["declarations"])
                    self.assertEqual(["items"], result["requiredBindings"])
                    self.assertIsNone(result["standaloneSource"])
                    self.assertFalse(result["nativeRuntimeVerified"])

    def test_unknown_display_name_mistyped_and_injected_values_are_rejected(self):
        for value in ["random", "Natural", "Localized Case Insensitive",
                      "localizedcaseinsensitive", "", 1, True, None, [], {},
                      'number"); show("injection']:
            with self.subTest(value=value), self.assertRaises(ADAPTER.GateError) as caught:
                CONSUMER.selected_snippet(
                    ADAPTER, self.rows, self.state, self.catalog, "appActionsSortList",
                    "v2", {"list": {"reference": "items"}, "sortType": value})
            self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)

    def test_missing_wrong_container_and_conflicting_metadata_fail_closed(self):
        native = next(r for r in self.discovery["actions"] if r["intentIdentifier"] == "SortListIntent")
        parameter = next(p for p in native["parameters"] if p["name"] == "sortType")
        with self.assertRaisesRegex(ADAPTER.GateError, "own container"):
            ADAPTER.parameter_enumeration(self.discovery,
                dict(native, metadataContainerBundleIdentifier=ADAPTER.BUNDLE), parameter)
        changed = copy.deepcopy(self.discovery)
        enumeration = next(e for c in changed["containers"] for e in c["enums"]
                           if e["identifier"] == "SortTypeAppEnum")
        enumeration["cases"] = [e for e in enumeration["cases"] if e["identifier"] != "natural"]
        with patch.object(ADAPTER, "load_discovery", return_value=changed):
            with self.assertRaisesRegex(ADAPTER.GateError, "contradicts"):
                ADAPTER.parameter_profiles()
        changed = copy.deepcopy(self.discovery)
        container = next(c for c in changed["containers"] if c["bundleIdentifier"].endswith(".Intents-Extension"))
        container["enums"] = [e for e in container["enums"] if e["identifier"] != "SortTypeAppEnum"]
        container["enumCount"] -= 1
        changed["enumCount"] -= 1
        with self.assertRaisesRegex(ADAPTER.GateError, "own container"):
            ADAPTER.parameter_enumeration(changed, native, parameter)

    def test_container_count_type_and_case_identity_are_strict(self):
        for mutate in (
                lambda d: d.__setitem__("enumCount", True),
                lambda d: d["containers"][0].__setitem__("enumCount", True),
                lambda d: d["containers"][0].__setitem__("metadataSha256", ""),
                lambda d: d["containers"][0]["enums"].append(copy.deepcopy(d["containers"][0]["enums"][0])),
                lambda d: d["containers"][0]["enums"][0]["cases"].append(copy.deepcopy(d["containers"][0]["enums"][0]["cases"][0]))):
            changed = copy.deepcopy(self.discovery)
            mutate(changed)
            with self.subTest(mutate=mutate), self.assertRaises(ADAPTER.GateError):
                ADAPTER.enumeration_index(changed)

    def test_wire_guard_accepts_exact_metadata_values_and_rejects_other_shapes(self):
        for value in SORT_VALUES:
            workflow = fixture_workflow(self.rows)
            workflow["WFWorkflowActions"][-1]["WFWorkflowActionParameters"]["sortType"] = value
            self.assertEqual(4, ADAPTER.verify_descriptors(
                plistlib.dumps(workflow), self.rows, self.state, True))
        for value in ["random", "Localized", True, 3, {"Value": "number"}]:
            workflow = fixture_workflow(self.rows)
            workflow["WFWorkflowActions"][-1]["WFWorkflowActionParameters"]["sortType"] = value
            with self.subTest(value=value), self.assertRaises(ADAPTER.GateError) as caught:
                ADAPTER.verify_descriptors(plistlib.dumps(workflow), self.rows, self.state, True)
            self.assertEqual("E_PARAMETER_WIRE", caught.exception.code)

    def test_new_metadata_never_activates_the_provider_or_other_parameters(self):
        for catalog, state in ((ADAPTER.catalog(self.rows), None),
                               (ADAPTER.catalog(self.rows, self.state), self.state)):
            with self.assertRaises(ADAPTER.GateError):
                CONSUMER.selected_snippet(ADAPTER, self.rows, state, catalog,
                    "appActionsSortList", "v2", {"list": {"reference": "items"}, "sortType": "number"})
        for extra in ({"ascending": True}, {"sortType": None}):
            arguments = {"list": {"reference": "items"}, "sortType": "number", **extra}
            with self.assertRaises(ADAPTER.GateError):
                CONSUMER.selected_snippet(ADAPTER, self.rows, self.state, self.catalog,
                                         "appActionsSortList", "v2", arguments)


@unittest.skipUnless(os.environ.get("CHERRI_BIN"), "Set CHERRI_BIN for actual compiler qualification")
class NativeEnumCompiler(unittest.TestCase):
    def test_all_values_compile_with_original_descriptor_and_reference_in_both_dialects(self):
        rows, state = ADAPTER.load_authoring_source(), fixture_state()
        catalog = ADAPTER.catalog(rows, state, True)
        original = next(r for r in rows if r["shortcutActionIdentifier"] == SORT_IDENTIFIER)
        with tempfile.TemporaryDirectory(prefix="cherri-native-enum-compiler-") as tmp:
            folder = Path(tmp)
            for mode in ("legacy", "v2"):
                with self.subTest(mode=mode):
                    binding = "const" if mode == "legacy" else "let"
                    code = f'{binding} words = list("item10", "Item2", "item1")\n{binding} numbers = list("10", "2", "1")\n'
                    expected_bindings = {}
                    for index, value in enumerate(SORT_VALUES):
                        producer = "numbers" if value == "number" else "words"
                        snippet = CONSUMER.selected_snippet(ADAPTER, rows, state, catalog,
                            "appActionsSortList", mode, {"list": {"reference": producer}, "sortType": value})
                        name = "sorted" + str(index)
                        expected_bindings[name] = (value, producer)
                        code += f'{binding} {name} = {snippet["sourceFragment"]}'
                    code += "show(sorted3)\n"
                    source, output = folder / (mode + ".cherri"), folder / (mode + ".shortcut")
                    source.write_text(code)
                    if os.environ.get("CHERRI_ACTIONS_EVIDENCE_DIR"):
                        before = Path(os.environ["CHERRI_ACTIONS_EVIDENCE_DIR"]) / ("native-enum-input-" + mode)
                        before.mkdir(parents=True, exist_ok=False)
                        (before / "source.cherri").write_bytes(source.read_bytes())
                    receipt = ADAPTER.compile_source(Path(os.environ["CHERRI_BIN"]), source, output,
                                                     mode, rows, state, True)
                    retain_compiler_case("native-enums-" + mode, source, output, receipt)
                    self.assertEqual(code, source.read_text())
                    actions = plistlib.loads(output.read_bytes())["WFWorkflowActions"]
                    native = [(i, a["WFWorkflowActionParameters"]) for i, a in enumerate(actions)
                              if a["WFWorkflowActionIdentifier"] == SORT_IDENTIFIER]
                    self.assertEqual(4, len(native))
                    all_uuids = [a.get("WFWorkflowActionParameters", {}).get("UUID") for a in actions]
                    all_uuids = [u for u in all_uuids if u is not None]
                    self.assertEqual(len(all_uuids), len(set(all_uuids)))
                    for index, parameters in native:
                        name = parameters["CustomOutputName"]
                        value, producer = expected_bindings[name]
                        source_index, source_parameters = next(
                            (i, a["WFWorkflowActionParameters"]) for i, a in enumerate(actions)
                            if a.get("WFWorkflowActionParameters", {}).get("CustomOutputName") == producer)
                        self.assertLess(source_index, index)
                        self.assertRegex(parameters["UUID"], r"^[0-9A-Fa-f-]{36}$")
                        self.assertEqual({"UUID", "CustomOutputName", "AppIntentDescriptor", "list", "sortType"},
                                         set(parameters))
                        self.assertEqual(original["appIntentDescriptor"], parameters["AppIntentDescriptor"])
                        self.assertEqual(value, parameters["sortType"])
                        self.assertEqual({"WFSerializationType": "WFTextTokenAttachment", "Value": {
                            "Type": "ActionOutput", "OutputUUID": source_parameters["UUID"],
                            "OutputName": producer}}, parameters["list"])
                    self.assertEqual(4, receipt["providerActionCount"])
                    self.assertFalse(receipt["nativeRuntimeVerified"])
                    self.assertFalse(receipt["signed"])
                    self.assertEqual(ADAPTER.DISCOVERY_SHA256, receipt["discoverySha256"])

    def test_unknown_value_is_rejected_without_replacing_prior_output(self):
        rows, state = ADAPTER.load_authoring_source(), fixture_state()
        with tempfile.TemporaryDirectory(prefix="cherri-enum-rejection-") as tmp:
            folder = Path(tmp)
            for mode in ("legacy", "v2"):
                with self.subTest(mode=mode):
                    source, output = folder / (mode + ".cherri"), folder / (mode + ".shortcut")
                    binding = "const" if mode == "legacy" else "let"
                    code = f'{binding} items = list("a", "b")\n{binding} sorted = appActionsSortList(items, "random")\n'
                    source.write_text(code)
                    prior = b"existing-output-preserved"
                    output.write_bytes(prior)
                    with self.assertRaises(ADAPTER.GateError) as caught:
                        ADAPTER.compile_source(Path(os.environ["CHERRI_BIN"]), source, output,
                                               mode, rows, state, True)
                    expected_gate = "E_COMPILER" if mode == "legacy" else "E_PARAMETER_WIRE"
                    self.assertEqual(expected_gate, caught.exception.code)
                    self.assertEqual(prior, output.read_bytes())
                    self.assertEqual(code, source.read_text())
                    if os.environ.get("CHERRI_ACTIONS_EVIDENCE_DIR"):
                        destination = Path(os.environ["CHERRI_ACTIONS_EVIDENCE_DIR"]) / ("native-enum-reject-" + mode)
                        destination.mkdir(parents=True, exist_ok=False)
                        (destination / "source.cherri").write_bytes(source.read_bytes())
                        (destination / "preserved-output.bin").write_bytes(output.read_bytes())
                        (destination / "rejection.json").write_text(json.dumps({
                            "mode": mode, "errorCode": caught.exception.code,
                            "message": str(caught.exception), "outputPreserved": True,
                            "syntheticProviderInventory": True, "nativeExecution": False}, indent=2) + "\n")


if __name__ == "__main__":
    unittest.main()
