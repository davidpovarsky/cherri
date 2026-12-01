"""Synthetic shared-clock controls; no exec, build, signing or native operation."""
from __future__ import annotations
import contextlib
import json
from pathlib import Path
import tempfile
import types
import unittest
from unittest import mock

import native_complete_case_job as job
import native_complete_sentinel_launcher as launcher


class ExecObserved(BaseException):
    pass


class NativeLauncherClockTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        child = mock.patch("subprocess.Popen", side_effect=AssertionError("NO_CONTROL_CHILD"))
        child.start()
        self.addCleanup(child.stop)

    def plan(self, kind):
        p = self.root / (kind + ".json")
        p.write_text(json.dumps({"kind": kind}))
        return p

    def invoke(self, kind, entered, kernel_now, kernel_start, later=None):
        plan = self.plan(kind)
        values = [entered, entered if later is None else later]
        with mock.patch.object(job.time, "monotonic", side_effect=values), \
             mock.patch.object(job.time, "clock_gettime", return_value=kernel_now) as clock, \
             mock.patch("signal.getitimer", return_value=(0., 0.)), \
             mock.patch("signal.setitimer") as timer, mock.patch("signal.signal"), \
             mock.patch.object(job, "invoke", return_value=0) as called:
            args = ["--plan", str(plan)]
            if kernel_start is not None:
                args += ["--launcher-started-monotonic", str(kernel_start)]
            self.assertEqual(job.main(args), 0)
            return called.call_args.args[1], clock.call_args_list, timer.call_args_list

    def test_distinct_interpreter_epochs_debit_every_outer_kind(self):
        for kind, whole in (("build", 820), ("case", 1240), ("dedicated53", 1240)):
            with self.subTest(kind=kind):
                start, clocks, timers = self.invoke(kind, 601052.2, 601045.38, 601045.34)
                self.assertAlmostEqual(start, 601052.16, places=8)
                self.assertEqual(clocks, [mock.call(job.time.CLOCK_MONOTONIC)])
                self.assertAlmostEqual(timers[1].args[1], whole - .04, places=8)
                self.assertEqual(job.PROFILES[kind]["cleanupSeconds"], 8)
                self.assertEqual(job.PROFILES[kind]["finalReserveSeconds"], 20)

    def test_zero_elapsed_has_no_added_budget(self):
        start, _, timers = self.invoke("build", 123.0, 600000.0, 600000.0)
        self.assertEqual(start, 123.0)
        self.assertEqual(timers[1].args[1], 820.0)

    def test_near_ten_seconds_preserves_full_elapsed_debit(self):
        start, _, timers = self.invoke("case", 100000.0, 600009.999, 600000.0)
        self.assertAlmostEqual(start, 99990.001, places=8)
        self.assertAlmostEqual(timers[1].args[1], 1230.001, places=8)

    def test_owner_sample_precedes_kernel_sample_and_cannot_reset_budget(self):
        plan = self.plan("case")
        sequence = []
        def local():
            sequence.append("local")
            return 1000.0 if len(sequence) == 1 else 1000.25
        def kernel(clock):
            sequence.append("kernel")
            self.assertEqual(clock, job.time.CLOCK_MONOTONIC)
            return 600005.0
        with mock.patch.object(job.time, "monotonic", side_effect=local), \
             mock.patch.object(job.time, "clock_gettime", side_effect=kernel), \
             mock.patch("signal.getitimer", return_value=(0., 0.)), \
             mock.patch("signal.setitimer") as timer, mock.patch("signal.signal"), \
             mock.patch.object(job, "invoke", return_value=0) as called:
            self.assertEqual(job.main(["--plan", str(plan), "--launcher-started-monotonic", "600000"]), 0)
            self.assertEqual(sequence, ["local", "kernel", "local"])
            self.assertEqual(called.call_args.args[1], 995.0)
            self.assertEqual(timer.call_args_list[1].args[1], 1234.75)

    def test_expired_future_and_nonfinite_shared_clock_refuse_before_invoke(self):
        for value in ("599990", "600000.1", "nan", "inf", "-inf", "0.036"):
            with self.subTest(value=value), \
                 mock.patch.object(job.time, "monotonic", return_value=0.1), \
                 mock.patch.object(job.time, "clock_gettime", return_value=600000.0), \
                 mock.patch("signal.getitimer", return_value=(0., 0.)), \
                 mock.patch("signal.setitimer"), mock.patch("signal.signal"), \
                 mock.patch.object(job, "invoke") as called:
                with self.assertRaisesRegex(ValueError, "BOUNDED_LAUNCHER_PREFLIGHT"):
                    job.main(["--plan", str(self.root / "must-not-read.json"),
                              "--launcher-started-monotonic=" + value])
                called.assert_not_called()

    def test_direct_entry_remains_local_and_never_reads_cross_clock(self):
        start, clocks, timers = self.invoke("dedicated53", 20.0, 999999.0, None)
        self.assertEqual(start, 20.0)
        self.assertEqual(clocks, [])
        self.assertEqual(timers[1].args[1], 1240.0)

    def launcher_fixture(self, second):
        repo = "/Users/m1/clock-synthetic-source"
        outer = repo + "/tools/shortcuts-simulator-qa/native_complete_case_job.py"
        python = "/opt/homebrew/bin/python3.12"
        plan_path = "/Users/m1/clock-synthetic-plan.json"
        pin = lambda path: {"path": path, "bytes": 1, "sha256": "a"*64}
        value = {"schema": launcher.SCHEMA, "kind": "case",
            "hostId": launcher.HOST, "linkId": launcher.LINK, "providerTimeoutSeconds": 1240,
            "sourceCommitSha": "b"*40, "runId": "synthetic", "runNonce": "1"*32,
            "invocationPlanFile": pin(plan_path), "outerSource": pin(outer),
            "pythonExecutable": pin(python)}
        plan = {"schema": "cherri-native-complete-invocation-plan/1", "kind": "case",
            "sourceCommitSha": value["sourceCommitSha"], "runId": value["runId"],
            "runNonce": value["runNonce"], "pythonExecutable": value["pythonExecutable"], "repo": repo}
        info = types.SimpleNamespace(st_dev=1, st_ino=2, st_mode=0o100600, st_size=1,
                                     st_mtime_ns=3, st_ctime_ns=4)
        identity = launcher.file_identity(info)
        stack = contextlib.ExitStack()
        stack.enter_context(mock.patch("signal.getitimer", return_value=(0., 0.)))
        stack.enter_context(mock.patch("signal.setitimer"))
        stack.enter_context(mock.patch("signal.signal"))
        stack.enter_context(mock.patch.object(launcher.time, "monotonic",
                                             side_effect=AssertionError("NO_PROCESS_LOCAL_EPOCH_EXPORT")))
        clocks = stack.enter_context(mock.patch.object(launcher.time, "clock_gettime",
                                                        side_effect=[600000.0, second]))
        stack.enter_context(mock.patch.object(launcher, "drop_to_mac_owner"))
        stack.enter_context(mock.patch.object(launcher, "pinned", side_effect=[
            (json.dumps(plan).encode(), identity), (None, identity), (None, identity)]))
        stack.enter_context(mock.patch.object(Path, "is_symlink", return_value=False))
        stack.enter_context(mock.patch.object(Path, "stat", return_value=info))
        stack.enter_context(mock.patch.object(launcher.os, "access", return_value=True))
        executed = stack.enter_context(mock.patch.object(launcher.os, "execv", side_effect=ExecObserved()))
        raw = json.dumps(value, ensure_ascii=True, sort_keys=True, separators=(",", ":"))
        return stack, raw, executed, clocks, [python, "-B", outer, "--plan", plan_path,
            "--launcher-started-monotonic", "600000.0"]

    def test_launcher_transmits_shared_clock_in_unchanged_exec_argv(self):
        stack, raw, executed, clocks, expected = self.launcher_fixture(600005.0)
        with stack:
            with self.assertRaises(ExecObserved):
                launcher.launch(raw)
            executed.assert_called_once_with(expected[0], expected)
            self.assertEqual(clocks.call_args_list, [mock.call(launcher.time.CLOCK_MONOTONIC)]*2)

    def test_launcher_preflight_ten_second_boundary_still_refuses_exec(self):
        stack, raw, executed, _, _ = self.launcher_fixture(600010.0)
        with stack:
            with self.assertRaisesRegex(ValueError, "LAUNCH_PREFLIGHT_AVAILABLE"):
                launcher.launch(raw)
            executed.assert_not_called()


if __name__ == "__main__":
    unittest.main()
