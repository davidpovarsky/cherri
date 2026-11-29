import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import tempfile
import types
import unittest
from unittest.mock import Mock, patch


spec = importlib.util.spec_from_file_location("cleanup_control_runner", Path(__file__).with_name("runner.py"))
runner = importlib.util.module_from_spec(spec)
spec.loader.exec_module(runner)


class ProcessGroupCleanupTests(unittest.TestCase):
    def observed(self, text, code=0):
        return subprocess.CompletedProcess(["synthetic-state-observer"], code, text)

    def test_waits_for_observed_group_exit(self):
        # The table fixtures represent an existing synthetic owned group.
        # Mock its kernel existence probe as well as its process-table state.
        # Other groups cannot block or satisfy the owned group's cancellation.
        replies = [self.observed("8 Ss\n42 R\n42 Z\n"), self.observed("8 Ss\n42 Z+\n")]
        with patch.object(runner.sys, "platform", "linux"), \
             patch.object(runner.os, "killpg", return_value=None), \
             patch.object(runner.subprocess, "run", side_effect=replies) as observe:
            runner.wait_for_posix_group_exit(42, runner.time.monotonic() + 5)
        self.assertEqual(observe.call_count, 2)
        for call in observe.call_args_list:
            self.assertEqual(call.args[0], ["ps", "-A", "-o", "pgid=,stat="])
            self.assertGreater(call.kwargs["timeout"], 0)
            self.assertLessEqual(call.kwargs["timeout"], 1)
            self.assertEqual(set(call.kwargs["env"]), {"PATH", "LC_ALL"})

    def test_darwin_owned_group_snapshot_avoids_unrelated_enumeration(self):
        # Actual Darwin observations retained for this regression showed both
        # whole-host forms timing out at 1s, while the owned-PGID form returned
        # valid rows within that same bound. Reproduce that interface condition
        # deterministically; it does not turn an unavailable snapshot into PASS.
        for group, remaining in ((42, 1.0), (107, 0.25)):
            with self.subTest(group=group, remaining=remaining):
                def observe(command, **options):
                    self.assertEqual(options, {
                        "stdout": subprocess.PIPE, "stderr": subprocess.DEVNULL,
                        "text": True, "encoding": "ascii", "errors": "strict",
                        "env": {"PATH": runner.os.defpath, "LC_ALL": "C"},
                        "timeout": remaining, "check": False})
                    if "-A" in command:
                        raise subprocess.TimeoutExpired(command, remaining)
                    self.assertEqual(command, ["ps", "-g", str(group), "-o", "pgid=", "-o", "stat="])
                    return self.observed(str(group) + " Z\n")
                with patch.object(runner.sys, "platform", "darwin"), \
                     patch.object(runner.os, "killpg", return_value=None), \
                     patch.object(runner.time, "monotonic", return_value=10.0), \
                     patch.object(runner.subprocess, "run", side_effect=observe) as snapshot:
                    runner.wait_for_posix_group_exit(group, 10.0 + remaining)
                snapshot.assert_called_once()

    def test_live_threads_under_zombie_leader_exhaust_the_bound(self):
        with patch.object(runner.os, "killpg", return_value=None), \
             patch.object(runner.time, "monotonic", side_effect=[0.0, 0.01, 5.0]), \
             patch.object(runner.subprocess, "run", return_value=self.observed("42 Zsl\n")) as observe:
            with self.assertRaisesRegex(ValueError, "cleanup deadline expired"):
                runner.wait_for_posix_group_exit(42, 5.0)
        self.assertEqual(observe.call_count, 1)

    def test_uncertain_state_cannot_certify_cleanup(self):
        for reply in (self.observed("", 0), self.observed("42 Z\n", 1),
                      self.observed("42 Z unexpected\n"), self.observed("42 Zgarbage\n"),
                      self.observed("PGID STAT\n")):
            with self.subTest(observation=reply.stdout, exit_code=reply.returncode):
                with patch.object(runner.os, "killpg", return_value=None), \
                     patch.object(runner.subprocess, "run", return_value=reply):
                    with self.assertRaises(ValueError):
                        runner.wait_for_posix_group_exit(42, runner.time.monotonic() + 5)
        with patch.object(runner.os, "killpg", return_value=None), \
             patch.object(runner.subprocess, "run", side_effect=subprocess.TimeoutExpired(["ps"], 1)):
            with self.assertRaisesRegex(ValueError, "could not be observed"):
                runner.wait_for_posix_group_exit(42, runner.time.monotonic() + 5)

    def exercise_timeout(self, cleanup_error=None):
        original = subprocess.TimeoutExpired(["synthetic-adapter"], 0.6)
        process = Mock(pid=42, returncode=-9)
        order = []
        def communicate(*args, **kwargs):
            order.append("communicate")
            if len(order) == 1:
                raise original
            self.assertGreater(kwargs["timeout"], 0)
            self.assertLessEqual(kwargs["timeout"], 5)
        process.communicate.side_effect = communicate
        def kill(group, signal):
            self.assertEqual(group, 42)
            order.append("kill")
        def quiescence(group, deadline):
            self.assertEqual(group, 42)
            self.assertEqual(order, ["communicate", "kill", "communicate"])
            order.append("quiescence")
            if cleanup_error:
                raise cleanup_error
        owned_os = types.SimpleNamespace(name="posix", killpg=kill)
        with patch.object(runner, "os", owned_os), \
             patch.object(runner.subprocess, "Popen", return_value=process), \
             patch.object(runner, "wait_for_posix_group_exit", side_effect=quiescence):
            with self.assertRaises(ValueError if cleanup_error else subprocess.TimeoutExpired) as raised:
                runner.run_process(["synthetic-adapter"], {}, 0.6)
        self.assertEqual(order[-1], "quiescence")
        return original, raised.exception

    def test_original_timeout_is_preserved_after_quiescence(self):
        original, raised = self.exercise_timeout()
        self.assertIs(raised, original)
        self.assertEqual(raised.timeout, 0.6)

    def test_uncertain_cleanup_is_not_a_quiescent_timeout(self):
        original, raised = self.exercise_timeout(ValueError("synthetic observer failure"))
        self.assertNotIsInstance(raised, subprocess.TimeoutExpired)
        self.assertIn("could not establish termination", str(raised))


class ProcessGroupObservationDiagnosticTests(unittest.TestCase):
    def snapshots(self):
        canary = "PRIVATE_OBSERVER_CANARY"
        return [
            ("snapshot_timeout", subprocess.TimeoutExpired(
                [canary], 1, output=canary.encode(), stderr=canary.encode())),
            ("snapshot_os_error", PermissionError(13, canary)),
            ("snapshot_encoding_error", UnicodeError(canary)),
            ("snapshot_nonzero", subprocess.CompletedProcess(
                ["ps"], 7, canary, canary)),
            ("snapshot_empty", subprocess.CompletedProcess(["ps"], 0, " \n")),
            ("snapshot_oversized", subprocess.CompletedProcess(
                ["ps"], 0, canary + "Z" * (runner.MAX_ADAPTER_BYTES + 1))),
            ("snapshot_missing_owned_row", subprocess.CompletedProcess(
                ["ps"], 0, "7 Z\n")),
        ]

    def snapshot_mock(self, response):
        return ({"side_effect": response} if isinstance(response, BaseException)
                else {"return_value": response})

    def test_unavailable_snapshot_diagnostics_preserve_fail_closed_bounds(self):
        for category, response in self.snapshots():
            with self.subTest(category=category):
                with patch.object(runner.sys, "platform", "darwin"), \
                     patch.object(runner.time, "monotonic", return_value=10.0), \
                     patch.object(runner.os, "killpg", return_value=None) as probe, \
                     patch.object(runner.subprocess, "run", **self.snapshot_mock(response)) as snapshot:
                    with self.assertRaises(runner.ProcessGroupObservationError) as raised:
                        runner.wait_for_posix_group_exit(42, 10.25)
                error = raised.exception
                self.assertEqual(str(error), "adapter process-group state could not be observed")
                self.assertEqual(error.observation["category"], category)
                self.assertNotIn("PRIVATE_OBSERVER_CANARY", json.dumps(error.observation))
                self.assertEqual(probe.call_count, 2)
                for call in probe.call_args_list:
                    self.assertEqual(call.args, (42, 0))
                snapshot.assert_called_once()
                self.assertEqual(snapshot.call_args.args[0],
                                 ["ps", "-g", "42", "-o", "pgid=", "-o", "stat="])
                self.assertEqual(snapshot.call_args.kwargs["timeout"], 0.25)
                self.assertIs(snapshot.call_args.kwargs["stderr"], subprocess.DEVNULL)
                if isinstance(response, subprocess.CompletedProcess):
                    captured = response.stdout[:runner.MAX_ADAPTER_BYTES + 1]
                    self.assertEqual(error.observation, {
                        "category": category,
                        "return_code": response.returncode,
                        "stdout_characters": len(response.stdout),
                        "stdout_hashed_characters": len(captured),
                        "stdout_sha256": hashlib.sha256(captured.encode("utf-8")).hexdigest()})
                else:
                    expected = {"category": category}
                    if category == "snapshot_os_error":
                        expected["errno"] = 13
                    self.assertEqual(error.observation, expected)

    def test_kernel_probe_reports_only_fixed_category_and_errno(self):
        with patch.object(runner.os, "killpg",
                          side_effect=PermissionError(13, "PRIVATE_KERNEL_CANARY")) as probe, \
             patch.object(runner.subprocess, "run") as snapshot:
            with self.assertRaises(runner.ProcessGroupObservationError) as raised:
                runner.posix_group_absent(42, 20.0)
        probe.assert_called_once_with(42, 0)
        snapshot.assert_not_called()
        self.assertEqual(raised.exception.observation,
                         {"category": "kernel_probe_os_error", "errno": 13})
        self.assertNotIn("PRIVATE_KERNEL_CANARY", str(raised.exception))

    def test_fresh_kernel_absence_still_resolves_unavailable_snapshots(self):
        for category, response in self.snapshots():
            with self.subTest(category=category):
                with patch.object(runner.time, "monotonic", return_value=10.0), \
                     patch.object(runner.os, "killpg",
                                  side_effect=[None, ProcessLookupError]) as probe, \
                     patch.object(runner.subprocess, "run", **self.snapshot_mock(response)) as snapshot:
                    runner.wait_for_posix_group_exit(42, 10.25)
                self.assertEqual(probe.call_count, 2)
                snapshot.assert_called_once()
                self.assertEqual(snapshot.call_args.kwargs["timeout"], 0.25)

    def test_unregistered_diagnostic_category_cannot_publish_arbitrary_text(self):
        with self.assertRaises(ValueError) as raised:
            runner.ProcessGroupObservationError("PRIVATE_UNREGISTERED_CANARY")
        self.assertEqual(str(raised.exception), "invalid cleanup observation category")

    def exercise_failed_cleanup(self, observer_error):
        process = Mock(pid=42, returncode=-9)
        process.communicate.side_effect = [
            subprocess.TimeoutExpired(["synthetic-adapter"], 0.6), None]
        owned_os = types.SimpleNamespace(**vars(runner.os))
        owned_os.name = "posix"
        owned_os.killpg = Mock()
        with tempfile.TemporaryDirectory() as temporary:
            originals = Path(temporary) / "originals"
            with patch.object(runner, "os", owned_os), \
                 patch.object(runner.subprocess, "Popen", return_value=process), \
                 patch.object(runner, "wait_for_posix_group_exit",
                              side_effect=observer_error) as quiescence:
                with self.assertRaises(ValueError) as raised:
                    runner.run_process(["synthetic-adapter"], {}, 0.6, originals=originals)
            receipt = json.loads((originals / "process.json").read_bytes())
        owned_os.killpg.assert_called_once_with(42, runner.signal.SIGKILL)
        self.assertEqual(process.communicate.call_count, 2)
        self.assertEqual(process.communicate.call_args_list[0].kwargs["timeout"], 0.6)
        self.assertGreater(process.communicate.call_args_list[1].kwargs["timeout"], 0)
        self.assertLessEqual(process.communicate.call_args_list[1].kwargs["timeout"], 5)
        quiescence.assert_called_once()
        self.assertTrue(receipt["timed_out"])
        return raised.exception, receipt

    def test_run_process_retains_redacted_diagnostic_in_original_receipt(self):
        observer_error = runner.ProcessGroupObservationError(
            "snapshot_nonzero", observed=subprocess.CompletedProcess(
                ["ps"], 2, "PRIVATE_OBSERVER_CANARY", "PRIVATE_STDERR_CANARY"))
        raised, receipt = self.exercise_failed_cleanup(observer_error)
        self.assertEqual(type(raised), ValueError)
        self.assertEqual(str(raised),
                         "adapter process-group cleanup could not establish termination: state_unobservable")
        self.assertEqual(receipt["cleanup_observation"], observer_error.observation)
        self.assertEqual(raised.cleanup_observation, observer_error.observation)
        published = json.dumps(receipt) + str(raised) + repr(getattr(raised, "__notes__", []))
        self.assertNotIn("PRIVATE_OBSERVER_CANARY", published)
        self.assertNotIn("PRIVATE_STDERR_CANARY", published)
        if hasattr(raised, "add_note"):
            self.assertEqual(raised.__notes__, [
                "cleanup_observation=" + json.dumps(observer_error.observation, sort_keys=True)])

    def test_foreign_exception_metadata_does_not_enter_the_receipt(self):
        observer_error = ValueError("PRIVATE_EXCEPTION_CANARY")
        observer_error.observation = {"category": "PRIVATE_ATTRIBUTE_CANARY"}
        raised, receipt = self.exercise_failed_cleanup(observer_error)
        self.assertEqual(str(raised),
                         "adapter process-group cleanup could not establish termination: process_cleanup_error")
        self.assertNotIn("cleanup_observation", receipt)
        self.assertFalse(hasattr(raised, "cleanup_observation"))
        published = json.dumps(receipt) + str(raised) + repr(getattr(raised, "__notes__", []))
        self.assertNotIn("PRIVATE_EXCEPTION_CANARY", published)
        self.assertNotIn("PRIVATE_ATTRIBUTE_CANARY", published)


if __name__ == "__main__":
    unittest.main()
