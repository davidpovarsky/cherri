"""Run with the unsigned cherri-2.4 compiler and cherri debugger on PATH."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

HERE = Path(__file__).resolve().parent


def exact_import(taps, remaining_buttons):
    # A generic onboarding tap or a sheet that stayed open cannot prove import.
    return taps == [("Shortcuts", "Add Shortcut")] and "Add Shortcut" not in remaining_buttons


class LumenOffline(unittest.TestCase):
    def test_import_observations(self):
        exact = [("Shortcuts", "Add Shortcut")]
        self.assertTrue(exact_import(exact, []))
        self.assertFalse(exact_import(exact, ["Add Shortcut"]))
        for app, button in (("SpringBoard", "Add Shortcut"), ("Shortcuts", "Add"),
                            ("Shortcuts", "Allow"), ("Shortcuts", "+ Add Shortcut")):
            self.assertFalse(exact_import([(app, button)], []))

    def test_response_selection(self):
        scenarios = HERE / "scenarios.json"
        with tempfile.TemporaryDirectory() as directory:
            artifact = Path(directory) / "response.shortcut"
            subprocess.run(["cherri-2.4", str(HERE / "select.cherri"), "--skip-sign",
                            "--unsigned-output=" + str(artifact)], cwd=directory, check=True)
            process = subprocess.run(["cherri", "debug", str(artifact), "--scenarios=" + str(scenarios)],
                                     env=dict(os.environ, CHERRI_APPLE_RUNNER=""),
                                     cwd=directory, stdout=subprocess.PIPE, text=True)
            report = json.loads(process.stdout)
            self.assertEqual(process.returncode, 0, report["findings"])
            self.assertFalse(report.get("needsRealDevice"))
            self.assertEqual(report["coverage"]["ran"], report["coverage"]["actions"])
            self.assertEqual([(run["name"], run.get("output")) for run in report["runs"]
                              if not run.get("automatic")],
                             [(case["name"], case["expect"]["output"])
                              for case in json.loads(scenarios.read_text())])


if __name__ == "__main__":
    unittest.main()
