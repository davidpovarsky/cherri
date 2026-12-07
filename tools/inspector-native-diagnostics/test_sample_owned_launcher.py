"""New launcher process-lifetime controls; no Apple executable is invoked."""
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time
import unittest

sys.dont_write_bytecode = True
spec = importlib.util.spec_from_file_location(
    "launcher_diagnostic", Path(__file__).with_name("sample_owned_launcher.py"))
launcher = importlib.util.module_from_spec(spec)
spec.loader.exec_module(launcher)


class LauncherLifetimeTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name).resolve()
        self.addCleanup(self.temp.cleanup)
        self.identities = {}
        self.samples = []

    def inventory(self, rows=None):
        rows = iter(rows or [[]])
        return lambda _: {"matchingPIDs": next(rows, []),
                          "unreadablePIDs": [987654]}

    def identity(self, pid):
        if pid not in self.identities:
            stamp = time.time_ns() // 1000
            self.identities[pid] = {
                "pid": pid, "uid": os.geteuid(), "parentPID": os.getpid(),
                "processGroupID": pid, "startSeconds": stamp // 1_000_000,
                "startMicroseconds": stamp % 1_000_000,
                "executable": str(launcher.SIMCTL),
                "unitTestOnly": True,
            }
        return dict(self.identities[pid])

    def binary_pin(self, path):
        return {"path": str(path), "sha256": launcher.SIMCTL_SHA256,
                "bytes": 1, "unitTestOnly": True}

    def sample(self, argv, out, seconds):
        self.samples.append({"argv": argv, "capSeconds": seconds})
        (out / "sample.original.txt").write_bytes(b"UNIT_TEST_ONLY launcher stack\n")
        return {"exitCode": 0, "unitTestOnly": True}

    def run_child(self, body="import time; time.sleep(.12)", **overrides):
        args = {
            "inventory": self.inventory(),
            "identity_reader": self.identity, "pin_reader": self.binary_pin,
            "sample_runner": self.sample, "native_seconds": .6,
            "sample_after_seconds": 0,
        }
        args.update(overrides)
        return launcher.observe([sys.executable, "-c", body],
                                "/synthetic/UNIT_TEST_ONLY_WITNESS",
                                self.root, **args)

    def assert_no_acceptance(self, result):
        for key in ("observedAppleAX", "workflowExecuted", "originalImportAccepted",
                    "formalAcceptanceGranted", "verifierInvoked"):
            self.assertIs(result[key], False)

    def test_existing_witness_refuses_before_starting_child(self):
        marker = self.root / "must-not-exist"
        with self.assertRaisesRegex(ValueError, "EXISTING_WITNESS_PROCESS"):
            self.run_child(f"open({str(marker)!r}, 'w').write('bad')",
                           inventory=self.inventory([[77]]))
        self.assertFalse(marker.exists())
        self.assertFalse((self.root / "native").exists())
        self.assertEqual(self.samples, [])

    def test_actual_nonzero_output_survives_without_any_sample(self):
        result = self.run_child("import sys; print('UNIT_TEST_ONLY failure'); sys.exit(7)",
                                sample_after_seconds=.2)
        self.assertEqual(result["exitCode"], 7)
        self.assertFalse(result["timedOut"])
        self.assertEqual(self.samples, [])
        self.assertEqual((self.root / "native/stdout.original.log").read_bytes(),
                         b"UNIT_TEST_ONLY failure\n")
        self.assert_no_acceptance(result)

    def test_only_exact_new_direct_child_is_sampled_once(self):
        result = self.run_child()
        self.assertEqual(result["sample"]["status"], "LAUNCHER_PROCESS_RECORDED")
        self.assertEqual(result["exitCode"], 0)
        self.assertEqual(len(self.samples), 1)
        self.assertEqual(self.samples[0]["argv"][:4],
                         ["/usr/bin/sample", str(result["nativePID"]), "1", "5"])
        self.assertEqual(result["sampledPID"], result["nativePID"])
        self.assertLessEqual(self.samples[0]["capSeconds"], 3)
        self.assertTrue(result["parentReaped"])
        self.assertEqual((self.root / "sample/sample.original.txt").read_bytes(),
                         b"UNIT_TEST_ONLY launcher stack\n")
        self.assertEqual(json.loads((self.root / "receipt.original.json").read_text()), result)
        self.assert_no_acceptance(result)

    def test_intermediate_xcrun_is_never_sampled(self):
        calls = 0
        def changing_route(pid):
            nonlocal calls
            value = self.identity(pid)
            calls += 1
            if calls == 1:
                value["executable"] = "/usr/bin/xcrun"
            return value
        result = self.run_child("import time; time.sleep(.18)",
                                identity_reader=changing_route)
        self.assertEqual(len(self.samples), 1)
        self.assertEqual(result["sample"]["identity"]["executable"], str(launcher.SIMCTL))
        self.assertTrue(any(x.get("status") == "WAITING_FOR_ORIGINAL_SIMCTL_ROUTE"
                            for x in result["observations"]))

    def test_old_foreign_uid_parent_group_or_pid_refuses_sampling(self):
        variants = {
            "pid": lambda x: x.update(pid=x["pid"] + 1),
            "uid": lambda x: x.update(uid=os.geteuid() + 1),
            "parent": lambda x: x.update(parentPID=os.getpid() + 1),
            "group": lambda x: x.update(processGroupID=x["pid"] + 1),
            "old": lambda x: x.update(startSeconds=1, startMicroseconds=0),
        }
        for name, change in variants.items():
            with self.subTest(name=name):
                folder = self.root / name
                folder.mkdir()
                def mismatched(pid):
                    value = self.identity(pid)
                    change(value)
                    return value
                result = launcher.observe(
                    [sys.executable, "-c", "import time; time.sleep(.06)"],
                    "/synthetic/UNIT_TEST_ONLY_WITNESS", folder,
                    inventory=self.inventory(), identity_reader=mismatched,
                    pin_reader=self.binary_pin, sample_runner=self.sample,
                    native_seconds=.4, sample_after_seconds=0)
                self.assertEqual(result["sample"]["status"], "REFUSED_LAUNCHER_OWNERSHIP")
                self.assertEqual(result["exitCode"], 0)
                self.assertIsNone(result["sampledPID"])
        self.assertEqual(self.samples, [])

    def test_foreign_executable_is_not_a_launcher(self):
        def foreign_path(pid):
            value = self.identity(pid)
            value["executable"] = "/synthetic/FOREIGN_EXECUTABLE"
            return value
        result = self.run_child(identity_reader=foreign_path)
        self.assertEqual(result["sample"]["status"], "REFUSED_LAUNCHER_EXECUTABLE")
        self.assertEqual(self.samples, [])
        self.assertEqual(result["exitCode"], 0)

    def test_changed_kernel_identity_refuses_before_sample(self):
        calls = 0
        def changed(pid):
            nonlocal calls
            value = self.identity(pid)
            calls += 1
            if calls > 1:
                value["startMicroseconds"] = (value["startMicroseconds"] + 1) % 1_000_000
            return value
        result = self.run_child(identity_reader=changed)
        self.assertEqual(result["sample"]["status"], "REFUSED_CHANGED_LAUNCHER_IDENTITY")
        self.assertEqual(self.samples, [])
        self.assertEqual(result["exitCode"], 0)

    def test_exact_route_hash_drift_refuses_sampling(self):
        def drift(path):
            value = self.binary_pin(path)
            value["sha256"] = "0" * 64
            return value
        result = self.run_child(pin_reader=drift)
        self.assertEqual(result["sample"]["status"], "REFUSED_LAUNCHER_SOURCE")
        self.assertEqual(self.samples, [])
        self.assertEqual(result["exitCode"], 0)

    def test_witness_already_present_prevents_launcher_sampling(self):
        result = self.run_child(inventory=self.inventory([[], [81], []]))
        self.assertEqual(result["sample"]["status"], "WITNESS_PRESENT_NO_LAUNCHER_SAMPLE")
        self.assertEqual(self.samples, [])
        self.assertEqual(result["exitCode"], 0)

    def test_witness_appearing_during_verification_prevents_sample(self):
        result = self.run_child(inventory=self.inventory([[], [], [82], []]))
        self.assertEqual(result["sample"]["status"], "WITNESS_APPEARED_NO_LAUNCHER_SAMPLE")
        self.assertEqual(self.samples, [])
        self.assertEqual(result["exitCode"], 0)

    def test_unreadable_identity_retains_original_child_output(self):
        def unreadable(_):
            raise PermissionError("UNIT_TEST_ONLY inaccessible process")
        result = self.run_child(
            "import time; time.sleep(.06); print('UNIT_TEST_ONLY complete')",
            identity_reader=unreadable)
        self.assertEqual(result["sample"]["status"], "REFUSED_UNREADABLE_LAUNCH_OBSERVATION")
        self.assertEqual(self.samples, [])
        self.assertEqual(result["exitCode"], 0)
        self.assertEqual((self.root / "native/stdout.original.log").read_bytes(),
                         b"UNIT_TEST_ONLY complete\n")

    def test_sample_failure_does_not_shorten_or_hide_child_failure(self):
        def refused(*_):
            self.samples.append("attempted")
            raise PermissionError("UNIT_TEST_ONLY sample denied")
        result = self.run_child(
            "import time,sys; time.sleep(.12); print('UNIT_TEST_ONLY retained'); sys.exit(9)",
            sample_runner=refused)
        self.assertEqual(result["sample"]["status"], "SAMPLE_FAILED")
        self.assertEqual(result["exitCode"], 9)
        self.assertFalse(result["timedOut"])
        self.assertGreaterEqual(result["elapsedSeconds"], .12)
        self.assertEqual(self.samples, ["attempted"])
        self.assertEqual((self.root / "native/stdout.original.log").read_bytes(),
                         b"UNIT_TEST_ONLY retained\n")

    def test_real_deadline_reaps_only_owned_child(self):
        result = self.run_child("import time; time.sleep(10)", native_seconds=.15,
                                sample_after_seconds=3)
        self.assertTrue(result["timedOut"])
        self.assertTrue(result["parentReaped"])
        self.assertLess(result["elapsedSeconds"], 2.2)
        self.assertEqual(self.samples, [])
        self.assertNotEqual(result["exitCode"], 0)
        with self.assertRaises(ProcessLookupError):
            os.kill(result["nativePID"], 0)
        self.assert_no_acceptance(result)

    def test_identity_work_cannot_consume_sampling_reserve(self):
        calls = 0
        def slow_confirmation(pid):
            nonlocal calls
            value = self.identity(pid)
            calls += 1
            if calls == 2:
                time.sleep(.11)
            return value
        result = self.run_child("import time; time.sleep(.12)",
                                identity_reader=slow_confirmation,
                                native_seconds=.16)
        self.assertEqual(result["sample"]["status"], "INSUFFICIENT_SAMPLE_BUDGET")
        self.assertEqual(self.samples, [])
        self.assertLess(result["elapsedSeconds"], .5)
        self.assertEqual(result["nativeTimeoutSeconds"], .16)

    def test_caps_cannot_be_increased_by_the_adapter(self):
        with self.assertRaisesRegex(ValueError, "ORIGINAL_CAPS_ONLY"):
            self.run_child(native_seconds=13)
        self.assertFalse((self.root / "native").exists())


if __name__ == "__main__":
    unittest.main(verbosity=2)
