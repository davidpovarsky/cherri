"""Process-lifetime controls only; these tests never invoke Apple software."""
import importlib.util
import json
from pathlib import Path
import sys
import tempfile
import unittest

spec = importlib.util.spec_from_file_location("diagnostic", Path(__file__).with_name("sample_owned_witness.py"))
diagnostic = importlib.util.module_from_spec(spec)
spec.loader.exec_module(diagnostic)


class DiagnosticLifetimeTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name).resolve()
        self.addCleanup(self.temp.cleanup)

    def inventory(self, sequence):
        rows = iter(sequence)
        def read(_):
            return {"matchingPIDs": next(rows, []), "unreadablePIDs": [987654]}
        return read

    def command(self, body):
        return [sys.executable, "-c", body]

    def test_existing_matching_process_refuses_before_any_invocation(self):
        marker = self.root / "must-not-exist"
        with self.assertRaisesRegex(ValueError, "EXISTING_WITNESS_PROCESS"):
            diagnostic.diagnose(self.command(f"open({str(marker)!r}, 'w').write('bad')"),
                                "/synthetic/UNIT_TEST_ONLY", self.root,
                                inventory=self.inventory([[45]]), native_seconds=0.2)
        self.assertFalse(marker.exists())
        self.assertFalse((self.root / "native").exists())

    def test_actual_nonzero_child_output_is_preserved_without_acceptance(self):
        result = diagnostic.diagnose(self.command("import sys; print('UNIT_TEST_ONLY'); sys.exit(7)"),
                                     "/synthetic/UNIT_TEST_ONLY", self.root,
                                     inventory=self.inventory([[]]), native_seconds=0.4)
        self.assertEqual(result["exitCode"], 7)
        self.assertFalse(result["timedOut"])
        self.assertEqual((self.root / "native/stdout.original.log").read_bytes(), b"UNIT_TEST_ONLY\n")
        self.assertFalse(result["formalAcceptanceGranted"])
        self.assertFalse(result["observedAppleAX"])
        self.assertFalse(result["verifierInvoked"])
        self.assertEqual(result["processesAfter"]["unreadablePIDs"], [987654])

    def test_actual_timeout_reaps_only_the_started_process(self):
        result = diagnostic.diagnose(self.command("import time; time.sleep(10)"),
                                     "/synthetic/UNIT_TEST_ONLY", self.root,
                                     inventory=self.inventory([[]]), native_seconds=0.15)
        self.assertTrue(result["timedOut"])
        self.assertTrue(result["parentReaped"])
        self.assertLess(result["elapsedSeconds"], 2.2)
        self.assertNotEqual(result["exitCode"], 0)
        self.assertFalse(result["formalAcceptanceGranted"])

    def test_ambiguous_new_matches_never_sample_any_process(self):
        def forbidden(*_):
            self.fail("an ambiguous executable must not be sampled")
        result = diagnostic.diagnose(self.command("import time; time.sleep(.06)"),
                                     "/synthetic/UNIT_TEST_ONLY", self.root,
                                     inventory=self.inventory([[], [51, 52], []]),
                                     sample_runner=forbidden, native_seconds=0.4)
        self.assertEqual(result["sample"]["status"], "REFUSED_AMBIGUOUS_EXECUTABLE")
        self.assertEqual(result["exitCode"], 0)
        self.assertIsNone(result["sampledPID"])

    def test_sample_error_preserves_actual_native_exit_and_complete_output(self):
        def refused(*_):
            raise PermissionError("UNIT_TEST_ONLY sample refusal")
        result = diagnostic.diagnose(self.command("import time,sys; time.sleep(.06); print('complete'); sys.exit(9)"),
                                     "/synthetic/UNIT_TEST_ONLY", self.root,
                                     inventory=self.inventory([[], [61], []]),
                                     sample_runner=refused, native_seconds=0.4)
        self.assertEqual(result["sample"]["status"], "SAMPLE_FAILED")
        self.assertEqual(result["exitCode"], 9)
        self.assertFalse(result["timedOut"])
        self.assertEqual((self.root / "native/stdout.original.log").read_bytes(), b"complete\n")

    def test_unique_match_samples_once_and_retains_original_sample_bytes(self):
        calls = []
        def sample(argv, out, seconds):
            calls.append((argv, seconds))
            (out / "sample.original.txt").write_bytes(b"UNIT_TEST_ONLY sampled stack\n")
            return {"exitCode": 0, "unitTestOnly": True}
        result = diagnostic.diagnose(self.command("import time; time.sleep(.06)"),
                                     "/synthetic/UNIT_TEST_ONLY", self.root,
                                     inventory=self.inventory([[], [71], []]),
                                     sample_runner=sample, native_seconds=0.4)
        self.assertEqual(len(calls), 1)
        self.assertEqual(calls[0][0][:4], ["/usr/bin/sample", "71", "1", "5"])
        self.assertEqual(result["sample"]["artifact"]["bytes"], 29)
        self.assertEqual(result["exitCode"], 0)
        self.assertEqual(json.loads((self.root / "receipt.original.json").read_text()), result)
        self.assertFalse(result["formalAcceptanceGranted"])


if __name__ == "__main__":
    unittest.main(verbosity=2)
