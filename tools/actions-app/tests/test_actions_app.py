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
        self.rows = adapter.load_source()

    def test_exact_extraction_is_recovered(self):
        self.assertEqual(99, len(self.rows))
        self.assertEqual(301, sum(len(x["parameters"]) for x in self.rows))
        self.assertEqual({adapter.BUNDLE}, {x["bundleIdentifier"] for x in self.rows})
        self.assertEqual(99, len({adapter.callable_name(x) for x in self.rows}))
        self.assertEqual(13, sum(not x["parameters"] for x in self.rows))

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
        self.assertEqual(99, result["count"])
        self.assertEqual(0, result["callableCount"])
        self.assertTrue(all(x["insertionSnippet"] is None for x in result["actions"]))

    def test_common_catalog_and_library_share_exact_supported_names(self):
        state = adapter.provider_state(self.record, True, "macos")
        result = adapter.catalog(self.rows, state)
        self.assertEqual(13, result["callableCount"])
        self.assertEqual(86, sum(x["authoringStatus"] == "NEEDS_PARAMETER_WIRE_EVIDENCE" for x in result["actions"]))
        for mode in ("legacy", "v2"):
            code = adapter.library(self.rows, state, mode)
            for row in result["actions"]:
                self.assertEqual(row["canInsert"], ("' " + row["cherriName"] + "(") in code)
                self.assertEqual("NOT_EXECUTED", row["nativeRuntimeStatus"])
            self.assertNotIn("rawAction", code)
            self.assertNotIn("native.action", code)
            self.assertIn('"ActionRequiresAppInstallation": true', code)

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


@unittest.skipUnless(os.environ.get("CHERRI_BIN"), "Set CHERRI_BIN for actual compiler qualification")
class CompilerIntegration(unittest.TestCase):
    def test_descriptor_only_calls_use_the_real_compiler(self):
        rows = adapter.load_source()
        state = fixture_state()
        compiler = Path(os.environ["CHERRI_BIN"])
        with tempfile.TemporaryDirectory() as folder:
            directory = Path(folder)
            for row in rows:
                if row["parameters"]:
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
                        self.assertIs(actions[0]["WFWorkflowActionParameters"]["AppIntentDescriptor"]["ActionRequiresAppInstallation"], True)
                        self.assertEqual("COMPILED_UNSIGNED", receipt["status"])
                        self.assertEqual(1, receipt["providerActionCount"])
                        self.assertFalse(receipt["executed"])
                        self.assertEqual(adapter.callable_name(row) + "()\n", source.read_text())
            self.assertFalse(list(directory.glob(".cherri-actions-*")))

    def test_named_result_is_consumed_in_both_modes(self):
        rows, state = adapter.load_source(), fixture_state()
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
        rows, state = adapter.load_source(), fixture_state()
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


if __name__ == "__main__":
    unittest.main(verbosity=2)
