"""Exercise the actual runner with synthetic build products and simulator commands."""
from contextlib import redirect_stderr, redirect_stdout
import hashlib
import io
import json
import os
from pathlib import Path
import plistlib
import shutil
import sys
import tempfile
import unittest
from unittest.mock import patch

import run_native_workspace_acceptance as runner
from test_native_ui_cell import DEVICE, IOS, simulator


class WorkspaceRunnerTests(unittest.TestCase):
    def test_workspace_target_includes_cell_definition(self):
        spec = (IOS / "project-workspace-acceptance.yml").read_text()
        sources = spec.split("  CherriWorkspaceAcceptanceTests:", 1)[1].split("    settings:", 1)[0]
        files = [IOS / line.split("- path: ", 1)[1] for line in sources.splitlines() if "- path: " in line]
        self.assertIn(IOS / "CherriUITests/NativeWorkspaceLayoutUITests.swift", files)
        sources = "\n".join(path.read_text() for path in files)
        self.assertEqual(sources.count("enum CherriNativeUICell {"), 1)
        cell = sources.split("enum CherriNativeUICell {", 1)[1].split("\n}", 1)[0]
        for member in ("static func language()", "static func applyAppearance()", "static var hasLanguageOverride:"):
            self.assertIn(member, cell)

    def run_workspace(self, fault=None, *, previous=(), linked=False):
        manifest = json.loads((IOS / "NativeWorkspaceAcceptance/manifest.json").read_bytes())
        lane = manifest["lanes"]["ipad-he-light"]
        device = dict(simulator("iPad"), name=manifest["deviceNamePrefix"])
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        root = Path(temp.name).resolve()
        output = root / "output"
        products = root / "Build/Products"
        bundle = output / "acceptance.xctestproducts"
        candidate = bundle / "Binaries/0/Debug-iphonesimulator/Cherri.app"
        app = products / "Debug-iphonesimulator/Cherri.app"
        app.mkdir(parents=True)
        (app / "Info.plist").write_bytes(plistlib.dumps({"CFBundleExecutable": "Cherri"}))
        (app / "Cherri").write_bytes(b"fixture")
        (root / "Documents").mkdir()
        (root / "Documents" / manifest["fixtureFilename"]).write_bytes(b"fixture")
        scheme = manifest["scheme"]
        runfile = bundle / "Tests/0" / (scheme + ".xctestrun")
        shared = products / (scheme + "_sim.xctestrun")
        collision = products / (scheme + "_Extra_sim.xctestrun")
        other = products / (scheme + "Extra_sim.xctestrun")
        nested = app / shared.name
        original = plistlib.dumps({"TestBundlePath": "Current.xctest"})
        substituted = plistlib.dumps({"TestBundlePath": "Substituted.xctest"})
        old = [products / (scheme + "_" + suffix + ".xctestrun") for suffix in previous]
        for path in [other, nested, collision, *old]:
            path.write_bytes(substituted)
            os.utime(path, (1, 1))
        if linked:
            products.rename(root / "unrelated")
            products.symlink_to(root / "unrelated")
        if fault == "build-failure":
            (products / (scheme + "_zz.xctestrun")).mkdir()
        commands = {}
        appearance = "dark"

        def simulate(argv, *, stdout, env, **kwargs):
            nonlocal appearance
            stage = Path(stdout.name).stem
            commands[stage] = argv
            if stage == "devices":
                stdout.write(json.dumps({"devices": {"runtime": [device]}}))
            elif stage == "storage-plan":
                stdout.write(json.dumps({"derived": str(root), "sources": str(root)}))
            elif stage == "build-for-testing":
                if fault == "build-failure":
                    return 65
                self.assertIn("-project", argv)
                self.assertEqual(argv[argv.index("-scheme") + 1], scheme)
                self.assertEqual(argv[argv.index("-testProductsPath") + 1], str(bundle))
                self.assertFalse(bundle.exists())
                if fault in ("stale", "touch-old"):
                    os.utime(shared, (10, 1 if fault == "stale" else 10))
                    return 0
                shutil.copytree(app, candidate)
                runfile.parent.mkdir(parents=True)
                (bundle / "Info.plist").write_bytes(plistlib.dumps({"plan": "Tests/0/" + runfile.name}))
                (runfile.parent / candidate.parent.name).symlink_to("../../Binaries/0/" + candidate.parent.name)
                if fault == "symlink":
                    runfile.symlink_to(other)
                elif fault == "directory":
                    runfile.mkdir()
                else:
                    runfile.write_bytes(original)
                    if fault == "two-new":
                        (runfile.parent / "second.xctestrun").write_bytes(original)
                    if fault == "linked-plan":
                        runfile.parent.rename(root / "outside")
                        runfile.parent.symlink_to(root / "outside")
            elif stage == "install-candidate":
                self.assertEqual(argv[-1], str(candidate))
            elif stage == "fixture-container":
                stdout.write(str(root))
            elif stage == "installed-app":
                stdout.write(str(app))
            elif stage.startswith("appearance-"):
                if len(argv) == 6:
                    appearance = argv[-1]
                stdout.write(appearance)
            elif stage == "selected-product-tests":
                for flag in ("-xctestrun", "-project", "-workspace", "-scheme"):
                    self.assertNotIn(flag, argv)
                selected = Path(argv[argv.index("-testProductsPath") + 1])
                self.assertEqual(selected, bundle)
                if fault == "transient":
                    runfile.write_bytes(substituted)
                if fault == "transient-plan":
                    runfile.parent.rename(root / "saved")
                    runfile.parent.mkdir()
                    runfile.write_bytes(substituted)
                index = plistlib.loads((selected / "Info.plist").read_bytes())
                consumed = plistlib.loads((selected / index["plan"]).read_bytes())["TestBundlePath"]
                if fault == "transient":
                    runfile.write_bytes(original)
                if fault == "transient-plan":
                    runfile.unlink()
                    runfile.parent.rmdir()
                    (root / "saved").rename(runfile.parent)
                if fault in ("transient", "transient-plan"):
                    self.assertEqual(consumed, "Substituted.xctest")
                else:
                    self.assertEqual(consumed, "Current.xctest")
                self.assertEqual([a for a in argv if a.startswith("-only-testing:")],
                                 ["-only-testing:" + test for test in lane["tests"]])
                self.assertEqual(env["TEST_RUNNER_CHERRI_UI_LANGUAGE"], "he")
                self.assertEqual(env["TEST_RUNNER_CHERRI_UI_APPEARANCE"], appearance)
                self.assertEqual(appearance, "light")
            elif stage == "result-summary":
                stdout.write(json.dumps(dict(passedTests=2, totalTestCount=2, skippedTests=0, failedTests=0)))
            elif stage == "result-tests":
                stdout.write(json.dumps({"testNodes": [
                    dict(nodeType="Test Case", nodeIdentifierURL="test://example/" + test, result="Passed")
                    for test in lane["tests"]]}))
            if stage == fault:
                runfile.write_bytes(substituted)
            return 0

        args = ["runner", "--device", DEVICE, "--lane", "ipad-he-light", "--profile", "test", "--output", str(output)]
        with patch.object(runner.subprocess, "Popen") as popen, patch.object(sys, "argv", args), \
                redirect_stdout(io.StringIO()), redirect_stderr(io.StringIO()):
            def start(*args, **kwargs):
                popen.return_value.__enter__.return_value.wait.return_value = simulate(*args, **kwargs)
                return popen.return_value
            popen.side_effect = start
            code = runner.main()
        receipt = json.loads((output / "receipt.original.json").read_bytes())
        self.assertEqual(appearance, "dark")
        self.assertIn("build-for-testing", commands)
        if fault:
            self.assertEqual(code, 1)
            self.assertEqual(receipt["status"], "FAIL")
            self.assertIn("build-for-testing failed" if fault == "build-failure" else "runfile", receipt["failure"])
        else:
            self.assertEqual((code, receipt["status"]), (0, "PASS"))
            self.assertEqual(commands["language"][-2:], ["he", "en"])
            self.assertEqual(commands["locale"][-1], "he_IL")
        for path in (other, nested, collision, *old):
            self.assertEqual(path.read_bytes(), substituted)
        if fault not in ("stale", "touch-old", "two-new", "symlink", "directory", "linked-plan", "build-failure"):
            self.assertEqual(receipt["runfilePath"], str(runfile))
            self.assertEqual(receipt["runfileSHA256"], hashlib.sha256(original).hexdigest())
        return any("test-without-building" in argv for argv in commands.values())

    def test_current_build(self):
        self.assertTrue(self.run_workspace())

    def test_stale_runfile_never_launched(self):
        self.assertFalse(self.run_workspace("stale", previous=("sim",)))

    def test_touch_old_never_launched(self):
        self.assertFalse(self.run_workspace("touch-old", previous=("sim",)))

    def test_new_with_old_sdk_runfiles(self):
        self.assertTrue(self.run_workspace(previous=("iphonesimulator26.0-x86_64", "iphonesimulator25.0-arm64")))

    def test_rebuilt_same_path(self):
        self.assertTrue(self.run_workspace(previous=("sim",)))

    def test_ambiguous_or_nonregular_build_output_never_launched(self):
        for fault in ("two-new", "symlink", "directory", "linked-plan"):
            with self.subTest(fault=fault):
                self.assertFalse(self.run_workspace(fault))

    def test_other_scheme_and_linked_products_survive_failed_build(self):
        for linked in (False, True):
            with self.subTest(linked=linked):
                self.assertFalse(self.run_workspace("build-failure", previous=("sim",), linked=linked))

    def test_consumes_private_bundle_with_shared_collisions(self):
        self.assertTrue(self.run_workspace(previous=("sim",), linked=True))

    def test_restored_plan_after_consuming_wrong_bundle_rejects_results(self):
        self.assertTrue(self.run_workspace("transient-plan"))

    def test_runfile_changed_during_collection_rejects_results(self):
        self.assertTrue(self.run_workspace("result-tests"))

    def test_fixture_substitution_never_launched(self):
        self.assertFalse(self.run_workspace("prepare-original-fixture"))

    def test_last_appearance_probe_substitution_never_launched(self):
        self.assertFalse(self.run_workspace("appearance-start"))

    def test_substitution_during_test_rejects_results(self):
        self.assertTrue(self.run_workspace("selected-product-tests"))

    def test_substitution_restored_during_test_rejects_results(self):
        self.assertTrue(self.run_workspace("transient"))


if __name__ == "__main__":
    unittest.main()
