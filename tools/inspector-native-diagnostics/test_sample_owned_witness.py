"""Process-lifetime controls only; these tests never invoke Apple software."""
import importlib.util
import json
import os
import time
from unittest import mock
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
        self.identities = {}
        self.identity_patch = mock.patch.object(
            diagnostic, "process_identity", self.fake_identity, create=True)
        self.identity_patch.start()
        self.addCleanup(self.identity_patch.stop)

    def fake_identity(self, pid):
        if pid not in self.identities:
            started = time.time_ns() // 1000
            self.identities[pid] = {
                "pid": pid, "executable": "/synthetic/UNIT_TEST_ONLY",
                "uid": os.geteuid(), "parentPID": 42, "processGroupID": 42,
                "startSeconds": started // 1_000_000,
                "startMicroseconds": started % 1_000_000,
                "unitTestOnly": True,
            }
        return dict(self.identities[pid])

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


    def test_delayed_launch_after_first_second_is_sampled_within_original_budget(self):
        clock, calls = time.monotonic(), []
        def delayed(_):
            elapsed = time.monotonic() - clock
            return {"matchingPIDs": [81] if 1.1 < elapsed < 1.4 else [],
                    "unreadablePIDs": [987654]}
        def sample(argv, out, seconds):
            calls.append((argv, seconds))
            (out / "sample.original.txt").write_bytes(b"UNIT_TEST_ONLY late stack\n")
            return {"exitCode": 0, "unitTestOnly": True}
        result = diagnostic.diagnose(
            self.command("import time; time.sleep(1.45); print('UNIT_TEST_ONLY complete')"),
            "/synthetic/UNIT_TEST_ONLY", self.root, inventory=delayed,
            sample_runner=sample, native_seconds=3)
        self.assertEqual(len(calls), 1)
        self.assertEqual(result["sampledPID"], 81)
        self.assertEqual(result["exitCode"], 0)
        self.assertFalse(result["timedOut"])
        self.assertEqual(result["nativeTimeoutSeconds"], 3)
        self.assertLess(result["elapsedSeconds"], 3)
        self.assertFalse(result["formalAcceptanceGranted"])

    def test_changed_kernel_start_time_refuses_before_sampling(self):
        count = 0
        def changed(pid):
            nonlocal count
            value = self.fake_identity(pid)
            count += 1
            value["startSeconds"] += count
            return value
        def forbidden(*_):
            self.fail("a reused PID must not be sampled")
        with mock.patch.object(diagnostic, "process_identity", changed):
            result = diagnostic.diagnose(
                self.command("import time; time.sleep(.06)"),
                "/synthetic/UNIT_TEST_ONLY", self.root,
                inventory=self.inventory([[], [82], []]),
                sample_runner=forbidden, native_seconds=.4)
        self.assertEqual(result["sample"]["status"], "REFUSED_CHANGED_IDENTITY")
        self.assertIsNone(result["sampledPID"])
        self.assertEqual(result["exitCode"], 0)

    def test_identity_started_before_dispatch_refuses_sampling(self):
        value = self.fake_identity(83)
        value["startSeconds"], value["startMicroseconds"] = 1, 0
        def forbidden(*_):
            self.fail("a process predating this dispatch must not be sampled")
        with mock.patch.object(diagnostic, "process_identity", return_value=value):
            result = diagnostic.diagnose(
                self.command("import time; time.sleep(.06)"),
                "/synthetic/UNIT_TEST_ONLY", self.root,
                inventory=self.inventory([[], [83], []]),
                sample_runner=forbidden, native_seconds=.4)
        self.assertEqual(result["sample"]["status"], "REFUSED_WITNESS_IDENTITY")
        self.assertIsNone(result["sampledPID"])
        self.assertEqual(result["exitCode"], 0)

    def test_full_executable_identity_mismatch_refuses_sampling(self):
        def changed_path(pid):
            value = self.fake_identity(pid)
            value["executable"] = "/synthetic/FOREIGN_UNIT_TEST_ONLY"
            return value
        def forbidden(*_):
            self.fail("a different executable must not be sampled")
        with mock.patch.object(diagnostic, "process_identity", changed_path):
            result = diagnostic.diagnose(
                self.command("import time; time.sleep(.06)"),
                "/synthetic/UNIT_TEST_ONLY", self.root,
                inventory=self.inventory([[], [84], []]),
                sample_runner=forbidden, native_seconds=.4)
        self.assertEqual(result["sample"]["status"], "REFUSED_WITNESS_IDENTITY")
        self.assertIsNone(result["sampledPID"])

    def test_unreadable_identity_preserves_actual_child_output(self):
        def forbidden(*_):
            self.fail("an unreadable identity must not be sampled")
        with mock.patch.object(diagnostic, "process_identity",
                               side_effect=PermissionError("UNIT_TEST_ONLY")):
            result = diagnostic.diagnose(
                self.command("import time; time.sleep(.06); print('identity refused, child retained')"),
                "/synthetic/UNIT_TEST_ONLY", self.root,
                inventory=self.inventory([[], [85], []]),
                sample_runner=forbidden, native_seconds=.4)
        self.assertEqual(result["sample"]["status"], "REFUSED_UNREADABLE_IDENTITY")
        self.assertIsNone(result["sampledPID"])
        self.assertEqual(result["exitCode"], 0)
        self.assertEqual((self.root / "native/stdout.original.log").read_bytes(),
                         b"identity refused, child retained\n")

    def test_inventory_cannot_consume_reserved_sampling_cleanup_budget(self):
        calls = 0
        def slow(_):
            nonlocal calls
            calls += 1
            if calls == 2:
                time.sleep(.1)
            return {"matchingPIDs": [86] if calls == 2 else [],
                    "unreadablePIDs": [987654]}
        def forbidden(*_):
            self.fail("sampling cannot consume the native timeout reserve")
        result = diagnostic.diagnose(
            self.command("import time; time.sleep(.12)"),
            "/synthetic/UNIT_TEST_ONLY", self.root, inventory=slow,
            sample_runner=forbidden, native_seconds=.16)
        self.assertEqual(result["sample"]["status"], "INSUFFICIENT_SAMPLE_BUDGET")
        self.assertIsNone(result["sampledPID"])
        self.assertLess(result["elapsedSeconds"], .5)
        self.assertEqual(result["nativeTimeoutSeconds"], .16)


if __name__ == "__main__":
    unittest.main(verbosity=2)
