"""Exercise the actual runner with synthetic build products and simulator commands."""
from contextlib import redirect_stderr, redirect_stdout
import hashlib
import io
import json
import os
from pathlib import Path
import plistlib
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
        self.assertEqual(sum(path.read_text().count("enum CherriNativeUICell {") for path in files), 1)

    def run_workspace(self, fault=None):
        manifest = json.loads((IOS / "NativeWorkspaceAcceptance/manifest.json").read_bytes())
        lane = manifest["lanes"]["ipad-he-light"]
        device = dict(simulator("iPad"), name=manifest["deviceNamePrefix"])
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        root = Path(temp.name)
        output = root / "output"
        products = root / "Build/Products"
        app = products / "Debug-iphonesimulator/Cherri.app"
        app.mkdir(parents=True)
        (app / "Info.plist").write_bytes(plistlib.dumps({"CFBundleExecutable": "Cherri"}))
        (app / "Cherri").write_bytes(b"fixture")
        (root / "Documents").mkdir()
        (root / "Documents" / manifest["fixtureFilename"]).write_bytes(b"fixture")
        runfile = products / (manifest["scheme"] + "_sim.xctestrun")
        original = plistlib.dumps({"TestBundlePath": "Current.xctest"})
        if fault == "stale":
            runfile.write_bytes(original)
            os.utime(runfile, (1, 1))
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
                if fault == "stale":
                    # A cached input can be read without being emitted by this build.
                    os.utime(runfile, (10, 1))
                else:
                    runfile.write_bytes(original)
            elif stage == "fixture-container":
                stdout.write(str(root))
            elif stage == "installed-app":
                stdout.write(str(app))
            elif stage.startswith("appearance-"):
                if len(argv) == 6:
                    appearance = argv[-1]
                stdout.write(appearance)
            elif stage == "selected-product-tests":
                self.assertEqual(argv[argv.index("-xctestrun") + 1], str(runfile))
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
                runfile.write_bytes(plistlib.dumps({"TestBundlePath": "Substituted.xctest"}))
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
            self.assertIn("runfile", receipt["failure"])
        else:
            self.assertEqual((code, receipt["status"]), (0, "PASS"))
            self.assertEqual(commands["language"][-2:], ["he", "en"])
            self.assertEqual(commands["locale"][-1], "he_IL")
        if fault != "stale":
            self.assertEqual(receipt["runfileSHA256"], hashlib.sha256(original).hexdigest())
        return any("test-without-building" in argv for argv in commands.values())

    def test_current_build(self):
        self.assertTrue(self.run_workspace())

    def test_stale_runfile_never_launched(self):
        self.assertFalse(self.run_workspace("stale"))

    def test_fixture_substitution_never_launched(self):
        self.assertFalse(self.run_workspace("prepare-original-fixture"))

    def test_last_appearance_probe_substitution_never_launched(self):
        self.assertFalse(self.run_workspace("appearance-start"))

    def test_substitution_during_test_rejects_results(self):
        self.assertTrue(self.run_workspace("selected-product-tests"))


if __name__ == "__main__":
    unittest.main()
