import datetime as dt
import importlib.util
import json
import os
from pathlib import Path
import plistlib
import subprocess
import tempfile
import unittest

MODULE = Path(__file__).parents[1] / "actions_app.py"
spec = importlib.util.spec_from_file_location("actions_app", MODULE)
adapter = importlib.util.module_from_spec(spec)
spec.loader.exec_module(adapter)
extract_spec = importlib.util.spec_from_file_location("extract_discovery", MODULE.with_name("extract_discovery.py"))
extractor = importlib.util.module_from_spec(extract_spec)
extract_spec.loader.exec_module(extractor)


def fixture_state():
    # Synthetic provider inventory for compiler/guard tests, never installation evidence.
    return {"schema": "cherri.actions-app-provider/v1", "installed": True,
            "bundleIdentifier": adapter.BUNDLE, "version": "4.0.1", "teamIdentifier": adapter.TEAM,
            "platform": "macos", "osVersion": "27.0", "infoPlistSha256": "a" * 64,
            "observedAt": dt.datetime.now(dt.timezone.utc).isoformat(),
            "evidenceKind": "macos-codesign-info-plist"}


def retain_compiler_case(name, source, output, receipt):
    if os.environ.get("CHERRI_ACTIONS_EVIDENCE_DIR"):
        folder = Path(os.environ["CHERRI_ACTIONS_EVIDENCE_DIR"]) / name
        folder.mkdir(parents=True, exist_ok=False)
        (folder / "source.cherri").write_bytes(source.read_bytes())
        (folder / "unsigned.shortcut").write_bytes(output.read_bytes())
        (folder / "receipt.original.json").write_text(json.dumps({**receipt, "syntheticProviderInventory": True}, indent=2) + "\n")


class ProviderContract(unittest.TestCase):
    def setUp(self):
        self.folder = tempfile.TemporaryDirectory()
        self.addCleanup(self.folder.cleanup)
        self.record = Path(self.folder.name) / "provider.json"
        self.state = fixture_state()
        self.record.write_text(json.dumps(self.state))
        self.original_rows = adapter.load_source()
        self.rows = adapter.load_authoring_source()

    def test_exact_extraction_is_recovered(self):
        self.assertEqual(99, len(self.original_rows))
        self.assertEqual(301, sum(len(x["parameters"]) for x in self.original_rows))
        self.assertEqual({adapter.BUNDLE}, {x["bundleIdentifier"] for x in self.original_rows})
        self.assertEqual(99, len({adapter.callable_name(x) for x in self.original_rows}))
        self.assertEqual(13, sum(not x["parameters"] for x in self.original_rows))
        self.assertEqual(107, len(self.rows))
        self.assertEqual(18, sum(not x["parameters"] for x in self.rows))

    def test_corrupt_extraction_fails_before_generation(self):
        source = Path(self.folder.name) / "changed.json"
        source.write_bytes(adapter.SOURCE.read_bytes().replace(b"YG56YK5RN5", b"WRONG_TEAM", 1))
        with self.assertRaisesRegex(adapter.GateError, "differs"):
            adapter.load_source(source)

    def test_explicit_activation_and_dependency_are_required(self):
        for path, enabled, code in [(self.record, False, "E_PROVIDER_DISABLED"),
                                    (None, True, "E_PROVIDER_MISSING")]:
            with self.subTest(code=code), self.assertRaises(adapter.GateError) as caught:
                adapter.provider_state(path, enabled, "macos")
            self.assertEqual(code, caught.exception.code)

    def test_mismatched_provider_is_rejected(self):
        changes = {"installed": [False, 1, "true"], "bundleIdentifier": ["com.example.other"],
                   "version": ["4.0.2", "4.0", 4], "teamIdentifier": ["OTHERTEAM"],
                   "platform": ["ios"], "infoPlistSha256": ["", 42, []], "evidenceKind": ["downloaded-package", []],
                   "osVersion": ["27.x"], "observedAt": [None, 42, "2020-01-01T00:00:00Z", "2099-01-01T00:00:00Z", "2026-12-01"]}
        for key, values in changes.items():
            for value in values:
                changed = {**self.state, key: value}
                self.record.write_text(json.dumps(changed))
                with self.subTest(key=key, value=value), self.assertRaises(adapter.GateError):
                    adapter.provider_state(self.record, True, "macos")

    def test_malformed_inventory_shape_is_rejected(self):
        for value in [[], None, True, "provider"]:
            self.record.write_text(json.dumps(value))
            with self.subTest(value=value), self.assertRaises(adapter.GateError) as caught:
                adapter.provider_state(self.record, True, "macos")
            self.assertEqual("E_PROVIDER_FORMAT", caught.exception.code)

    def test_mac_inventory_is_not_ios_installation(self):
        self.record.write_text(json.dumps({**self.state, "platform": "ios"}))
        with self.assertRaisesRegex(adapter.GateError, "does not establish"):
            adapter.provider_state(self.record, True, "ios")

    def test_disabled_catalog_cannot_insert(self):
        result = adapter.catalog(self.rows)
        self.assertEqual("cherri.actions-app-catalog/v2", result["schema"])
        self.assertEqual(227, result["count"])
        self.assertEqual(570, result["parameterCount"])
        self.assertEqual(107, result["descriptorSourceCount"])
        self.assertEqual(120, result["discoveryOnlyCount"])
        self.assertEqual(0, result["callableCount"])
        self.assertTrue(all(x["insertionSnippet"] is None for x in result["actions"]))

    def test_common_catalog_and_library_share_exact_supported_names(self):
        state = adapter.provider_state(self.record, True, "macos")
        result = adapter.catalog(self.rows, state)
        self.assertEqual(17, result["callableCount"])
        self.assertEqual(89, sum(x["authoringStatus"] == "NEEDS_PARAMETER_WIRE_EVIDENCE" for x in result["actions"]))
        for mode in ("legacy", "v2"):
            code = adapter.library(self.rows, state, mode)
            for row in result["actions"]:
                declared = row["cherriName"] is not None and ("' " + row["cherriName"] + "(") in code
                self.assertEqual(row["canInsert"], declared)
                self.assertEqual("NOT_EXECUTED", row["nativeRuntimeStatus"])
            self.assertNotIn("rawAction", code)
            self.assertNotIn("native.action", code)
            self.assertIn('"ActionRequiresAppInstallation": true', code)

    def test_extension_discovery_never_invents_a_native_descriptor(self):
        result = adapter.catalog(self.rows, self.state)
        extension = [r for r in result["actions"] if r["appIntentDescriptor"] is None]
        self.assertEqual(120, len(extension))
        self.assertEqual(262, sum(len(r["parameters"]) for r in extension))
        self.assertEqual(24, sum(not r["parameters"] for r in extension))
        for row in extension:
            self.assertFalse(row["canInsert"])
            self.assertIsNone(row["insertionSnippet"])
            self.assertIsNone(row["shortcutActionIdentifier"])
            self.assertIsNone(row["cherriName"])
            self.assertEqual("NEEDS_NATIVE_DESCRIPTOR_EVIDENCE", row["authoringStatus"])
            self.assertEqual("NOT_EXECUTED", row["nativeRuntimeStatus"])

    def test_six_previously_missing_intents_have_exact_container_provenance(self):
        result = adapter.catalog(self.rows, self.state)
        extension = {r["intentIdentifier"]: r for r in result["actions"]
                     if r.get("metadataContainerBundleIdentifier") == adapter.BUNDLE + ".Intents-Extension"}
        names = {"ColorIntent", "IsConnectedToVPNIntent", "GetDeviceDetailsExtended",
                 "IsLowPowerModeIntent", "IsOnlineIntent", "SortListIntent"}
        self.assertTrue(names <= extension.keys())
        for name in names:
            self.assertEqual(adapter.BUNDLE + ".Intents-Extension", extension[name]["metadataContainerBundleIdentifier"])
            self.assertEqual("Intents_Extension." + name, extension[name]["fullyQualifiedTypeName"])
        self.assertFalse(extension["IsConnectedToVPNIntent"]["canInsert"])
        self.assertTrue(adapter.available(extension["IsConnectedToVPNIntent"], "ios", "27.0"))
        sources = {r["bundleIdentifier"]: r for r in result["metadataContainers"]}
        self.assertEqual("9b8ed9df8263aa549e7e649aefb28a363cca9f037176abdaea57123aedc705f3",
                         sources[adapter.BUNDLE + ".Intents-Extension"]["metadataSha256"])

    def test_discovery_preserves_original_authoring_rows_and_raw_parameter_metadata(self):
        result = adapter.catalog(self.rows, self.state)
        for original, current in zip(self.original_rows, result["actions"][:99]):
            for key, value in original.items():
                self.assertEqual(json.dumps(value, sort_keys=True), json.dumps(current[key], sort_keys=True))
        sort = next(r for r in result["actions"] if r.get("intentIdentifier") == "SortListIntent")
        self.assertEqual(["list", "ascending", "sortType"], [p["name"] for p in sort["parameters"]])
        self.assertEqual("SortTypeAppEnum", sort["parameters"][2]["valueType"]["linkEnumeration"]["wrapper"]["identifier"])
        self.assertIn("typeSpecificMetadata", sort["parameterMetadata"][2])

    def test_original_native_descriptors_are_joined_without_inventing_optional_flags(self):
        observed = adapter.load_native_descriptors()["observations"]
        self.assertEqual(11, len(observed))
        rows = {r["shortcutActionIdentifier"]: r for r in self.rows}
        for observation in observed:
            row = rows[observation["shortcutActionIdentifier"]]
            if "nativeDescriptorEvidence" not in row:
                continue
            self.assertEqual(observation["appIntentDescriptor"], row["appIntentDescriptor"])
            self.assertNotIn("ActionRequiresAppInstallation", row["appIntentDescriptor"])
            self.assertIsNone(row["nativeDescriptorEvidence"]["providerVersionAtCreation"])
        calls = adapter.library(self.rows, self.state)
        for name in ("GetDeviceDetailsExtended", "IsLowPowerModeIntent", "IsOnlineIntent"):
            row = rows[adapter.BUNDLE + "." + name]
            self.assertIn(adapter.callable_name(row) + "(", calls)
        self.assertNotIn("appActionsIsConnectedToVPN(", calls)
        self.assertNotIn("appActionsColor(", calls)
        self.assertNotIn("appActionsSortList(", calls)

    def test_mutated_native_observation_or_descriptor_is_rejected(self):
        path = Path(self.folder.name) / "native-changed.json"
        path.write_bytes(adapter.NATIVE_DESCRIPTORS.read_bytes() + b" ")
        with self.assertRaises(adapter.GateError) as caught:
            adapter.load_native_descriptors(path)
        self.assertEqual("E_NATIVE_DESCRIPTOR_DIGEST", caught.exception.code)
        changed = json.loads(json.dumps(self.rows))
        changed[-1]["appIntentDescriptor"]["ActionRequiresAppInstallation"] = True
        with self.assertRaises(adapter.GateError) as caught:
            adapter.catalog(changed, self.state)
        self.assertEqual("E_DISCOVERY_MAIN_SOURCE", caught.exception.code)

    def test_changed_discovery_or_original_source_cannot_replace_authoring_facts(self):
        source = Path(self.folder.name) / "changed-discovery.json"
        source.write_bytes(adapter.DISCOVERY.read_bytes() + b" ")
        with self.assertRaises(adapter.GateError) as caught:
            adapter.load_discovery(source)
        self.assertEqual("E_DISCOVERY_DIGEST", caught.exception.code)
        for value in ("changed title", False):
            changed = json.loads(json.dumps(self.rows))
            changed[0]["title"] = value
            with self.assertRaises(adapter.GateError) as caught:
                adapter.catalog(changed)
            self.assertEqual("E_DISCOVERY_MAIN_SOURCE", caught.exception.code)

    def test_descriptor_guard_rejects_identity_type_and_availability_changes(self):
        row = next(x for x in self.rows if x["appIntentDescriptor"]["AppIntentIdentifier"] == "GetPrinters")
        original = {"WFWorkflowActionIdentifier": row["shortcutActionIdentifier"],
                    "WFWorkflowActionParameters": {"AppIntentDescriptor": row["appIntentDescriptor"]}}
        data = plistlib.dumps({"WFWorkflowActions": [original]})
        self.assertEqual(1, adapter.verify_descriptors(data, self.rows, self.state))
        with self.assertRaises(adapter.GateError):
            adapter.verify_descriptors(data, self.rows, {**self.state, "platform": "ios"})
        for key, value in [("ActionRequiresAppInstallation", 1), ("TeamIdentifier", "OTHER"), ("AppIntentIdentifier", "Unknown")]:
            changed = json.loads(json.dumps(original))
            changed["WFWorkflowActionParameters"]["AppIntentDescriptor"][key] = value
            with self.subTest(key=key), self.assertRaises(adapter.GateError) as caught:
                adapter.verify_descriptors(plistlib.dumps({"WFWorkflowActions": [changed]}), self.rows, self.state)
            self.assertEqual("E_DESCRIPTOR", caught.exception.code)

    def test_native_platform_exclusions_are_preserved(self):
        printer = next(x for x in self.rows if x["appIntentDescriptor"]["AppIntentIdentifier"] == "GetPrinters")
        self.assertTrue(adapter.available(printer, "macos", "27.0"))
        self.assertFalse(adapter.available(printer, "ios", "27.0"))
        self.assertFalse(adapter.available(printer, "visionos", "27.0"))
        self.assertNotIn("appActionsGetPrinters", adapter.library(self.rows, {**self.state, "platform": "ios"}))
        compass = next(x for x in self.rows if x["appIntentDescriptor"]["AppIntentIdentifier"] == "GetCompassHeading")
        self.assertFalse(adapter.available(compass, "macos", "27.0"))
        self.assertTrue(adapter.available(compass, "ios", "27.0"))

    def test_availability_versions_are_numeric_and_unknown_is_closed(self):
        row = {"availability": {"LNPlatformNameWildcard": {"introducedVersion": "27.2", "obsoletedVersion": "27.11"}}}
        self.assertTrue(adapter.available(row, "macos", "27.10"))
        self.assertFalse(adapter.available(row, "macos", "27.1"))
        self.assertFalse(adapter.available(row, "macos", "27.11"))
        self.assertFalse(adapter.available({}, "macos", "27.0"))

    def test_cli_disabled_compile_preserves_existing_output(self):
        output = Path(self.folder.name) / "output.shortcut"
        output.write_bytes(b"existing")
        result = subprocess.run([os.sys.executable, str(MODULE), "compile", "missing-source.cherri",
                                 "--compiler", "missing-compiler", "--output", str(output)], capture_output=True, text=True)
        self.assertNotEqual(0, result.returncode)
        self.assertEqual("E_PROVIDER_DISABLED", json.loads(result.stderr)["code"])
        self.assertEqual(b"existing", output.read_bytes())


class MetadataExtraction(unittest.TestCase):
    def make_container(self, container, bundle, layout, version="4.0.1"):
        # Small synthetic filesystem fixtures exercise enumeration, never
        # installation or runtime qualification of a provider.
        contents = container / "Contents" if layout == "macos" else container
        contents.mkdir(parents=True)
        (contents / "Info.plist").write_bytes(plistlib.dumps({
            "CFBundleIdentifier": bundle, "CFBundleShortVersionString": version,
            "CFBundleVersion": "fixture", "CFBundleSupportedPlatforms": ["MacOSX" if layout == "macos" else "iPhoneOS"]}))
        metadata = contents / ("Resources/Metadata.appintents" if layout == "macos" else "Metadata.appintents")
        metadata.mkdir(parents=True)
        (metadata / "extract.actionsdata").write_text(json.dumps({"actions": {
            "RepeatedIntent": {"identifier": "RepeatedIntent", "parameters": [],
                               "title": {"key": "Synthetic fixture"}}}}))
        return contents

    def test_main_and_each_extension_are_enumerated_without_identifier_collapse(self):
        for layout, folder in (("macos", "Extensions"), ("macos", "PlugIns"), ("ios", "PlugIns")):
            with self.subTest(layout=layout, folder=folder), tempfile.TemporaryDirectory() as tmp:
                app = Path(tmp) / "Actions.app"
                root = self.make_container(app, adapter.BUNDLE, layout)
                self.make_container(root / folder / "One.appex", adapter.BUNDLE + ".One", layout)
                self.make_container(root / folder / "Two.appex", adapter.BUNDLE + ".Two", layout)
                result = extractor.extract(app)
                self.assertEqual(3, result["count"])
                self.assertEqual(3, len(result["containers"]))
                self.assertEqual(3, len({r["metadataContainerBundleIdentifier"] for r in result["actions"]}))
                self.assertEqual(result, extractor.extract(app))
                self.assertFalse(result["nativeRuntimeVerified"])
                self.assertTrue(all("appIntentDescriptor" not in row for row in result["actions"]))

    def test_extension_version_mismatch_fails_before_export(self):
        with tempfile.TemporaryDirectory() as tmp:
            app = Path(tmp) / "Actions.app"
            root = self.make_container(app, adapter.BUNDLE, "macos")
            self.make_container(root / "Extensions/One.appex", adapter.BUNDLE + ".One", "macos", "4.0.2")
            with self.assertRaisesRegex(ValueError, "identity/version"):
                extractor.extract(app)

    def test_duplicate_json_keys_are_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            app = Path(tmp) / "Actions.app"
            root = self.make_container(app, adapter.BUNDLE, "macos")
            (root / "Resources/Metadata.appintents/extract.actionsdata").write_text('{"actions": {}, "actions": {}}')
            with self.assertRaisesRegex(ValueError, "Duplicate metadata key"):
                extractor.extract(app)


@unittest.skipUnless(os.environ.get("CHERRI_BIN"), "Set CHERRI_BIN for actual compiler qualification")
class CompilerIntegration(unittest.TestCase):
    def test_descriptor_only_calls_use_the_real_compiler(self):
        rows = adapter.load_authoring_source()
        state = fixture_state()
        compiler = Path(os.environ["CHERRI_BIN"])
        with tempfile.TemporaryDirectory() as folder:
            directory = Path(folder)
            for row in rows:
                if row["parameters"] or not adapter.available(row, state["platform"], state["osVersion"]):
                    continue
                for mode in ("legacy", "v2"):
                    with self.subTest(intent=row["shortcutActionIdentifier"], mode=mode):
                        source = directory / (mode + ".cherri")
                        source.write_text(adapter.callable_name(row) + "()\n")
                        output = directory / (mode + ".shortcut")
                        receipt = adapter.compile_source(compiler, source, output, mode, rows, state)
                        retain_compiler_case(adapter.callable_name(row) + "-" + mode, source, output, receipt)
                        native = plistlib.loads(output.read_bytes())
                        actions = native["WFWorkflowActions"]
                        self.assertEqual(1 if mode == "legacy" else 2, len(actions))
                        if mode == "v2":
                            self.assertEqual({"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"}, actions[-1])
                        self.assertEqual(row["shortcutActionIdentifier"], actions[0]["WFWorkflowActionIdentifier"])
                        self.assertEqual(row["appIntentDescriptor"], actions[0]["WFWorkflowActionParameters"]["AppIntentDescriptor"])
                        if "ActionRequiresAppInstallation" in row["appIntentDescriptor"]:
                            self.assertIs(actions[0]["WFWorkflowActionParameters"]["AppIntentDescriptor"]["ActionRequiresAppInstallation"], True)
                        else:
                            self.assertNotIn("ActionRequiresAppInstallation", actions[0]["WFWorkflowActionParameters"]["AppIntentDescriptor"])
                        self.assertEqual("COMPILED_UNSIGNED", receipt["status"])
                        self.assertEqual(1, receipt["providerActionCount"])
                        self.assertFalse(receipt["executed"])
                        self.assertEqual(adapter.callable_name(row) + "()\n", source.read_text())
            self.assertFalse(list(directory.glob(".cherri-actions-*")))

    def test_named_result_is_consumed_in_both_modes(self):
        rows, state = adapter.load_authoring_source(), fixture_state()
        with tempfile.TemporaryDirectory() as folder:
            directory = Path(folder)
            source, output = directory / "consume.cherri", directory / "consume.shortcut"
            source.write_text("show(appActionsIsLocationServicesEnabled())\n")
            for mode in ("legacy", "v2"):
                with self.subTest(mode=mode):
                    receipt = adapter.compile_source(Path(os.environ["CHERRI_BIN"]), source, output, mode, rows, state)
                    retain_compiler_case("consume-" + mode, source, output, receipt)
                    actions = plistlib.loads(output.read_bytes())["WFWorkflowActions"]
                    provider = next(x for x in actions if x["WFWorkflowActionIdentifier"] == adapter.BUNDLE + ".IsLocationServicesEnabledIntent")
                    consumer = next(x for x in actions if x["WFWorkflowActionIdentifier"] == "is.workflow.actions.showresult")
                    reference = provider["WFWorkflowActionParameters"]["UUID"]

                    def output_references(value):
                        if isinstance(value, dict):
                            if value.get("Type") == "ActionOutput":
                                yield value.get("OutputUUID")
                            for child in value.values():
                                yield from output_references(child)
                        elif isinstance(value, list):
                            for child in value:
                                yield from output_references(child)

                    self.assertIn(reference, list(output_references(consumer["WFWorkflowActionParameters"])))

    def test_overridden_descriptor_cannot_replace_existing_output(self):
        rows, state = adapter.load_authoring_source(), fixture_state()
        row = next(x for x in rows if x["appIntentDescriptor"]["AppIntentIdentifier"] == "IsLocationServicesEnabledIntent")
        wrong = {**row["appIntentDescriptor"], "ActionRequiresAppInstallation": 1}
        with tempfile.TemporaryDirectory() as folder:
            directory = Path(folder)
            source, output = directory / "override.cherri", directory / "previous.shortcut"
            source.write_text("appActionsIsLocationServicesEnabled(__actionsAppDescriptor: " + json.dumps(wrong) + ")\n")
            output.write_bytes(b"KEEP_PREVIOUS_OUTPUT")
            with self.assertRaises(adapter.GateError) as caught:
                adapter.compile_source(Path(os.environ["CHERRI_BIN"]), source, output, "v2", rows, state)
            self.assertEqual("E_DESCRIPTOR", caught.exception.code)
            self.assertEqual(b"KEEP_PREVIOUS_OUTPUT", output.read_bytes())
            self.assertFalse(list(directory.glob(".cherri-actions-*")))

    def test_ios_only_observed_descriptor_uses_the_real_compiler(self):
        rows = adapter.load_authoring_source()
        state = {**fixture_state(), "platform": "ios", "evidenceKind": "physical-device-inventory"}
        with tempfile.TemporaryDirectory() as folder:
            directory = Path(folder)
            for row in rows:
                if ("nativeDescriptorEvidence" not in row or row["parameters"]
                        or adapter.available(row, "macos", "27.0")
                        or not adapter.available(row, "ios", "27.0")):
                    continue
                for mode in ("legacy", "v2"):
                    with self.subTest(intent=row["shortcutActionIdentifier"], mode=mode):
                        source, output = directory / "ios.cherri", directory / "ios.shortcut"
                        source.write_text(adapter.callable_name(row) + "()\n")
                        receipt = adapter.compile_source(Path(os.environ["CHERRI_BIN"]), source, output, mode, rows, state)
                        retain_compiler_case(adapter.callable_name(row) + "-" + mode, source, output, receipt)
                        actions = plistlib.loads(output.read_bytes())["WFWorkflowActions"]
                        self.assertEqual(row["appIntentDescriptor"], actions[0]["WFWorkflowActionParameters"]["AppIntentDescriptor"])
                        self.assertFalse(receipt["nativeRuntimeVerified"])


if __name__ == "__main__":
    unittest.main(verbosity=2)
