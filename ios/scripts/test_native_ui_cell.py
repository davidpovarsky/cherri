import json
from pathlib import Path
import plistlib
import tempfile
import unittest
from unittest.mock import patch

import native_ui_cell as cell


IOS = Path(__file__).resolve().parents[1]
DEVICE = "00000000-0000-4000-8000-000000000001"
METHOD = "CherriUITests/NativeSourceParameterUITests/testScriptParameterListAndReentryKeepPublishedDraftAndSingleUndo"


def simulator(family):
    return {"udid": DEVICE, "state": "Booted",
            "deviceTypeIdentifier": "com.apple.CoreSimulator.SimDeviceType." + family + "-Synthetic"}


class NativeCellTests(unittest.TestCase):
    def setUp(self):
        self.lane = dict(language="he", appearance="dark", family="iPad", tests=[METHOD])
        self.receipt = {}
        self.appearance = "light"
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.bundle = Path(folder.name).resolve() / "Synthetic.xctestproducts"
        self.runfile = self.bundle / "Tests/0/Synthetic.xctestrun"
        self.runfile.parent.mkdir(parents=True)
        (self.bundle / "Info.plist").write_bytes(plistlib.dumps({}))
        self.runfile.write_bytes(plistlib.dumps({"TestConfigurations": []}))
        cell.bind_runfile(self.bundle, self.receipt)

    def validate(self, **changes):
        cell.validate_lane(dict(self.lane, **changes), DEVICE, simulator("iPad"), "Cherri", IOS / "CherriUITests")

    def test_exact_parameter_reentry_only(self):
        self.validate()
        for selected in ([METHOD + "_unreviewed"], [METHOD[:-1]], [METHOD, METHOD], [],
                         [cell.RECOVERY_CLASS + cell.RECOVERY_FAMILIES[0] + "English"]):
            with self.subTest(selected=selected), self.assertRaises(ValueError):
                self.validate(tests=selected)

    def test_current_manifests_and_reviewed_selectors(self):
        for path in IOS.glob("Native*Acceptance/manifest.json"):
            manifest = json.loads(path.read_bytes())
            for lane in manifest["lanes"].values():
                with self.subTest(path=path, lane=lane):
                    cell.validate_lane(lane, DEVICE, simulator(lane["family"]), manifest["scheme"],
                                       IOS / manifest["testSourceDirectory"])
        for language, suffix in (("he", "Hebrew"), ("en", "English")):
            self.validate(language=language, tests=list(cell.CONFIGURABLE) + [
                cell.RECOVERY_CLASS + name + suffix for name in cell.RECOVERY_FAMILIES])

    def test_mismatched_scope(self):
        for change in (dict(family="iPhone"), dict(language="fr"), dict(appearance="auto")):
            with self.subTest(change=change), self.assertRaises(ValueError):
                self.validate(**change)
        with self.assertRaises(ValueError):
            cell.validate_lane(self.lane, DEVICE[:-1] + "2", simulator("iPad"), "Cherri", IOS / "CherriUITests")

    def test_conflicting_inputs(self):
        for key in (*cell.KEYS, "CHERRI_SOURCE_REPLACEMENT_DIAGNOSTICS", "TEST_RUNNER_CHERRI_UI_LANGUAGE"):
            with self.subTest(key=key), self.assertRaises(ValueError):
                cell.runner_environment({key: "override"}, self.lane, self.runfile.read_bytes())
            nested = {"TestConfigurations": [{"EnvironmentVariables": {key: "override"}}]}
            with self.subTest(key=key), self.assertRaises(ValueError):
                cell.runner_environment({}, self.lane, plistlib.dumps(nested))

    def run_ui(self, stage, command, *, timeout):
        self.assertEqual(command[:5], ["xcrun", "simctl", "ui", DEVICE, "appearance"])
        if len(command) == 6:
            self.appearance = command[-1]
        return self.appearance + "\n"

    def environment(self, run=None):
        return cell.test_environment(run or self.run_ui, DEVICE, self.lane, {"OTHER": "keep"},
                                     self.bundle, self.receipt)

    def test_environment_and_restore(self):
        with self.environment() as env:
            self.assertEqual(env, {"OTHER": "keep", "TEST_RUNNER_CHERRI_UI_LANGUAGE": "he",
                                   "TEST_RUNNER_CHERRI_UI_APPEARANCE": "dark"})
            self.assertEqual(self.appearance, "dark")
        self.assertEqual(self.appearance, "light")
        self.assertEqual(self.receipt["appearance-restored"], "light")

    def test_failed_test_and_partial_setup_restore(self):
        for failure in ("appearance-set", "appearance-start", "test", "appearance-end"):
            def run(stage, *args, **kwargs):
                value = self.run_ui(stage, *args, **kwargs)
                if stage == failure:
                    raise RuntimeError(stage)
                return value
            with self.subTest(failure=failure), self.assertRaisesRegex(RuntimeError, failure):
                with self.environment(run):
                    if failure == "test":
                        raise RuntimeError("test")
            self.assertEqual(self.appearance, "light")

    def test_runfile_changed(self):
        with self.assertRaisesRegex(ValueError, "runfile changed"):
            with self.environment():
                self.runfile.write_bytes(b"changed")
        self.assertEqual(self.appearance, "light")

    def test_same_bytes_in_replacement_runfile_reject_results(self):
        replacement = self.bundle.parent / "replacement.copy"
        replacement.write_bytes(self.runfile.read_bytes())
        with self.assertRaisesRegex(ValueError, "runfile changed"):
            with self.environment():
                replacement.replace(self.runfile)
        self.assertEqual(self.appearance, "light")

    def test_digest_checked_before_and_after_test_even_with_unchanged_metadata(self):
        original = self.runfile.read_bytes()
        for stage in ("appearance-start", "test"):
            with self.subTest(stage=stage), patch.object(cell, "runfile_bytes", return_value=original) as read:
                def run(name, *args, **kwargs):
                    if name == stage:
                        read.return_value = b"changed"
                    return self.run_ui(name, *args, **kwargs)

                launched = False
                with self.assertRaisesRegex(ValueError, "runfile changed"):
                    with self.environment(run):
                        launched = True
                        read.return_value = b"changed"
                self.assertEqual(launched, stage == "test")
                self.assertEqual(self.appearance, "light")

    def test_unknown_initial_appearance_never_changes_device(self):
        self.appearance = "automatic"
        with self.assertRaisesRegex(ValueError, "before"):
            with self.environment():
                self.fail("Unexpected test launch")
        self.assertEqual(self.appearance, "automatic")
        self.assertNotIn("appearance-restored", self.receipt)

    def test_failed_restore_is_reported(self):
        def run(stage, *args, **kwargs):
            if stage == "appearance-restore":
                return ""
            return self.run_ui(stage, *args, **kwargs)
        with self.assertRaisesRegex(ValueError, "restored"):
            with self.environment(run):
                pass


if __name__ == "__main__":
    unittest.main()
