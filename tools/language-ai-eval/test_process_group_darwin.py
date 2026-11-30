"""Darwin group-probe ambiguity never substitutes for termination evidence."""

import errno
import importlib.util
import os
from pathlib import Path
import selectors
import signal
import subprocess
import sys
import time
import unittest
from unittest.mock import patch


ROOT = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("darwin_cleanup_runner", ROOT / "runner.py")
runner = importlib.util.module_from_spec(spec)
spec.loader.exec_module(runner)


class DarwinProcessGroupControls(unittest.TestCase):
    def denied(self):
        return PermissionError(errno.EPERM, "PRIVATE_OBSERVER_CANARY")

    def test_eperm_is_not_kernel_absence(self):
        with patch.object(runner.sys, "platform", "darwin"), \
                patch.object(runner.os, "killpg", side_effect=self.denied()) as probe, \
                patch.object(runner.time, "monotonic", return_value=10.0):
            self.assertFalse(runner.posix_group_absent(101, 11.0))
        probe.assert_called_once_with(101, 0)

    def test_eperm_requires_exact_owned_zombie_rows(self):
        for rows in ("101 Z\n", "101 Z\n101 Z+\n202 S\n"):
            with self.subTest(rows=rows), \
                    patch.object(runner.sys, "platform", "darwin"), \
                    patch.object(runner.os, "killpg", side_effect=self.denied()) as probe, \
                    patch.object(runner.subprocess, "run", return_value=subprocess.CompletedProcess(["ps"], 0, rows)) as table, \
                    patch.object(runner.time, "monotonic", return_value=10.0):
                runner.wait_for_posix_group_exit(101, 11.0)
                probe.assert_called_once_with(101, 0)
                table.assert_called_once()
                self.assertEqual(table.call_args.args[0], ["ps", "-g", "101", "-o", "pgid=", "-o", "stat="])
                self.assertEqual(table.call_args.kwargs["timeout"], 1.0)

    def test_eperm_with_live_or_threaded_zombie_waits_for_real_absence(self):
        for state in ("S", "R", "Zl"):
            with self.subTest(state=state), \
                    patch.object(runner.sys, "platform", "darwin"), \
                    patch.object(runner.os, "killpg", side_effect=[self.denied(), ProcessLookupError()]) as probe, \
                    patch.object(runner.subprocess, "run", return_value=subprocess.CompletedProcess(["ps"], 0, "101 " + state + "\n")) as table, \
                    patch.object(runner.time, "monotonic", return_value=10.0):
                runner.wait_for_posix_group_exit(101, 11.0)
                self.assertEqual(probe.call_count, 2, "EPERM plus a live row cannot establish termination")
                table.assert_called_once()

    def test_eperm_does_not_certify_missing_or_unavailable_snapshot(self):
        outcomes = (
            subprocess.TimeoutExpired(["ps"], 1.0),
            OSError("PRIVATE_OBSERVER_CANARY"),
            UnicodeError("PRIVATE_OBSERVER_CANARY"),
            subprocess.CompletedProcess(["ps"], 1, ""),
            subprocess.CompletedProcess(["ps"], 0, ""),
            subprocess.CompletedProcess(["ps"], 0, "202 Z\n"),
            subprocess.CompletedProcess(["ps"], 0, "101 Z\n" + "0 S\n" * runner.MAX_ADAPTER_BYTES),
        )
        for outcome in outcomes:
            options = {"side_effect": outcome} if isinstance(outcome, BaseException) else {"return_value": outcome}
            with self.subTest(kind=type(outcome).__name__, code=getattr(outcome, "returncode", None)), \
                    patch.object(runner.sys, "platform", "darwin"), \
                    patch.object(runner.os, "killpg", side_effect=self.denied()), \
                    patch.object(runner.subprocess, "run", **options), \
                    patch.object(runner.time, "monotonic", return_value=10.0):
                with self.assertRaisesRegex(ValueError, "could not be observed") as failure:
                    runner.wait_for_posix_group_exit(101, 11.0)
                self.assertNotIn("PRIVATE_OBSERVER_CANARY", str(failure.exception))

    def test_eperm_keeps_owned_row_parser_and_cleanup_deadline(self):
        for rows in ("101 ?\n", "101\n", "101 Z extra\n", "unknown Z\n101 Z\n"):
            with self.subTest(rows=rows), \
                    patch.object(runner.sys, "platform", "darwin"), \
                    patch.object(runner.os, "killpg", side_effect=self.denied()), \
                    patch.object(runner.subprocess, "run", return_value=subprocess.CompletedProcess(["ps"], 0, rows)), \
                    patch.object(runner.time, "monotonic", return_value=10.0):
                with self.assertRaisesRegex(ValueError, "state was malformed"):
                    runner.wait_for_posix_group_exit(101, 11.0)
        with patch.object(runner.sys, "platform", "darwin"), \
                patch.object(runner.os, "killpg", side_effect=self.denied()), \
                patch.object(runner.subprocess, "run", return_value=subprocess.CompletedProcess(["ps"], 0, "101 Z\n")), \
                patch.object(runner.time, "monotonic", side_effect=[10.0, 12.0]):
            with self.assertRaisesRegex(ValueError, "deadline expired"):
                runner.wait_for_posix_group_exit(101, 11.0)

    def test_other_platforms_and_probe_errors_still_fail_closed(self):
        cases = (("linux", self.denied()), ("darwin", PermissionError()),
                 ("darwin", PermissionError(errno.EACCES, "PRIVATE_OBSERVER_CANARY")),
                 ("darwin", OSError(errno.EIO, "PRIVATE_OBSERVER_CANARY")))
        for platform, error in cases:
            with self.subTest(platform=platform, errno=error.errno), \
                    patch.object(runner.sys, "platform", platform), \
                    patch.object(runner.os, "killpg", side_effect=error), \
                    patch.object(runner.subprocess, "run") as table, \
                    patch.object(runner.time, "monotonic", return_value=10.0):
                with self.assertRaisesRegex(ValueError, "could not be observed") as failure:
                    runner.wait_for_posix_group_exit(101, 11.0)
                self.assertEqual(failure.exception.observation["category"], "kernel_probe_os_error")
                self.assertNotIn("PRIVATE_OBSERVER_CANARY", str(failure.exception))
                table.assert_not_called()

    @unittest.skipUnless(sys.platform == "darwin", "requires the actual Darwin process-group implementation")
    def test_actual_owned_darwin_zombie_group_is_nonexecuting(self):
        # Keep this direct child unreaped until its real zombie row is observed.
        # No observer or kernel result is substituted in this platform control.
        command = [sys.executable, "-c", "import signal; print('READY', flush=True); signal.pause()"]
        process = subprocess.Popen(command, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                                   stderr=subprocess.DEVNULL, start_new_session=True)
        try:
            with selectors.DefaultSelector() as selector:
                selector.register(process.stdout, selectors.EVENT_READ)
                self.assertTrue(selector.select(timeout=1), "owned child failed to reach readiness")
                self.assertEqual(os.read(process.stdout.fileno(), 6), b"READY\n")
            self.assertEqual(os.getpgid(process.pid), process.pid)
            os.killpg(process.pid, signal.SIGKILL)
            deadline = time.monotonic() + 2
            observed = None
            while True:
                remaining = deadline - time.monotonic()
                if remaining <= 0:
                    self.fail("owned child did not produce the required actual zombie row")
                observed = subprocess.run(["ps", "-p", str(process.pid), "-o", "pgid=", "-o", "stat="],
                                          capture_output=True, text=True, encoding="ascii",
                                          timeout=min(1, remaining), check=False)
                if time.monotonic() >= deadline:
                    self.fail("owned zombie observation exceeded its two-second deadline")
                fields = observed.stdout.split()
                if observed.returncode == 0 and len(fields) == 2 and fields[0] == str(process.pid) and fields[1].startswith("Z"):
                    break
                remaining = deadline - time.monotonic()
                if remaining > 0:
                    time.sleep(min(0.01, remaining))
            self.assertNotIn("l", fields[1], "a threaded zombie is not termination proof")
            runner.wait_for_posix_group_exit(process.pid, time.monotonic() + 5)
            self.assertEqual(process.wait(timeout=1), -signal.SIGKILL)
            with self.assertRaises(ProcessLookupError):
                os.killpg(process.pid, 0)
        finally:
            if process.poll() is None:
                process.kill()
            process.wait(timeout=5)
            process.stdout.close()


if __name__ == "__main__":
    unittest.main()
