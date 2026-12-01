"""Kernel-observed ancestry for the one opt-in BRG26 Go producer.

This Linux-only monitor creates no process and sends no signal. It uses the
unchanged 467 owner callback, raw procfs identities and pidfds. Its originals
are diagnostic/provenance material; no signing or native acceptance follows.
"""
from __future__ import annotations
import base64
import datetime
import errno
import os
from pathlib import Path
import re
import select
import stat
import time

SCHEMA = "cherri-live-signing-test-ancestry/1"
SELECTOR = "^TestP15NativeCompleteSigningLive$"
MAX_MEMBERS = 512
MAX_CHAIN = 16
MAX_STAT = 16384
MAX_CMDLINE = 65536
MAX_FDINFO = 16384
MAX_ORIGINAL = 1024 * 1024

def require(value, code):
    if not value:
        raise RuntimeError(code)

def utc():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()

def small(path, maximum):
    with open(path, "rb", buffering=0) as stream:
        raw = stream.read(maximum + 1)
    require(len(raw) <= maximum, "LIVE_ANCESTRY_READ_BOUND")
    return raw

def parse_stat(raw):
    require(type(raw) is bytes and 0 < len(raw) <= MAX_STAT, "LIVE_ANCESTRY_STAT_BYTES")
    text = raw.decode("ascii")
    close = text.rfind(")")
    first = text.find("(")
    require(first > 0 and close > first and text[close:close+2] == ") ", "LIVE_ANCESTRY_STAT_SHAPE")
    pid = int(text[:first].strip())
    fields = text[close+2:].split()
    require(len(fields) >= 20 and len(fields[0]) == 1, "LIVE_ANCESTRY_STAT_FIELDS")
    value = {"pid": pid, "state": fields[0], "ppid": int(fields[1]),
             "pgid": int(fields[2]), "sid": int(fields[3]), "startTicks": int(fields[19])}
    require(all(value[k] > 0 for k in ("pid","ppid","pgid","sid","startTicks")),
            "LIVE_ANCESTRY_STAT_IDENTITY")
    return value

def identity(row):
    return tuple(row[k] for k in ("pid","ppid","pgid","sid","startTicks"))

def exe_identity(pid):
    name = "/proc/%d/exe" % pid
    target = os.readlink(name)
    info = os.stat(name)
    require(target.startswith("/") and not target.endswith(" (deleted)")
            and "\n" not in target and "\x00" not in target and len(target) <= 4096
            and stat.S_ISREG(info.st_mode), "LIVE_ANCESTRY_EXECUTABLE")
    return {"path": target, "device": info.st_dev, "inode": info.st_ino,
            "bytes": info.st_size, "mode": stat.S_IMODE(info.st_mode),
            "mtimeNs": info.st_mtime_ns}

def snapshot(pid):
    before = small("/proc/%d/stat" % pid, MAX_STAT)
    before_row = parse_stat(before)
    argv_before = small("/proc/%d/cmdline" % pid, MAX_CMDLINE)
    executable_before = exe_identity(pid)
    executable_after = exe_identity(pid)
    argv_after = small("/proc/%d/cmdline" % pid, MAX_CMDLINE)
    after = small("/proc/%d/stat" % pid, MAX_STAT)
    after_row = parse_stat(after)
    require(before_row["pid"] == after_row["pid"] == pid
            and identity(before_row) == identity(after_row)
            and before_row["state"] not in ("Z","X","x")
            and after_row["state"] not in ("Z","X","x")
            and argv_before == argv_after and executable_before == executable_after,
            "LIVE_ANCESTRY_PID_REUSE_OR_EXEC_RACE")
    require(argv_before.endswith(b"\0") and argv_before != b"\0", "LIVE_ANCESTRY_CMDLINE")
    argv = [item.decode("utf-8") for item in argv_before[:-1].split(b"\0")]
    require(all(argv) and len(argv) <= 128, "LIVE_ANCESTRY_ARGV")
    original = {"pid": pid, "statBefore": before.decode("ascii"),
                "statAfter": after.decode("ascii"),
                "cmdlineBase64": base64.b64encode(argv_before).decode("ascii"),
                "executableBefore": executable_before, "executableAfter": executable_after}
    return original, after_row, argv

def selected_test(original, argv):
    if Path(original["executableAfter"]["path"]).name != "cherri.test":
        return False
    return ([x for x in argv if x.startswith("-test.run=")] == ["-test.run=" + SELECTOR]
            and "-test.run" not in argv)

class LiveSigningMonitor:
    def __init__(self, helper, budget, expected_argv, nonce, compiler_source, guard):
        require(os.name == "posix" and Path("/proc").is_dir()
                and hasattr(os, "pidfd_open"), "LIVE_ANCESTRY_LINUX_PIDFD_REQUIRED")
        require(re.fullmatch(r"[0-9a-f]{32}", nonce) is not None and nonce != "0"*32
                and re.fullmatch(r"[0-9a-f]{40}", compiler_source) is not None,
                "LIVE_ANCESTRY_PUBLIC_BINDINGS")
        self.helper, self.budget, self.guard = helper, budget, guard
        self.expected_argv = list(expected_argv)
        self.nonce, self.compiler_source = nonce, compiler_source
        self.boot_id = small("/proc/sys/kernel/random/boot_id", 128).decode("ascii").strip()
        require(re.fullmatch(r"[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}", self.boot_id)
                is not None, "LIVE_ANCESTRY_BOOT_ID")
        self.clock_ticks = os.sysconf("SC_CLK_TCK")
        require(type(self.clock_ticks) is int and 0 < self.clock_ticks <= 1000000,
                "LIVE_ANCESTRY_CLOCK_TICKS")
        self.observer_pid = os.getpid()
        require(parse_stat(small("/proc/self/stat", MAX_STAT))["pid"] == self.observer_pid,
                "LIVE_ANCESTRY_PROC_NAMESPACE")
        self.driver = None
        self.driver_identity = None
        self.test_pid = None
        self.test_identity = None
        self.chain_identities = None
        self.test_fd = None
        self.samples = []
        self.exit_observation = None
        self.closed = False
        self.created_utc = utc()

    def _pidfd(self):
        require(self.test_fd is not None, "LIVE_ANCESTRY_PIDFD_NOT_OPEN")
        poller = select.poll()
        poller.register(self.test_fd, select.POLLIN)
        observed = poller.poll(0)
        require(len(observed) <= 1 and all(fd == self.test_fd for fd, _ in observed),
                "LIVE_ANCESTRY_PIDFD_RESULT")
        events = 0 if not observed else observed[0][1]
        require(events in (0, select.POLLIN, select.POLLIN | select.POLLHUP),
                "LIVE_ANCESTRY_PIDFD_UNKNOWN")
        raw = small("/proc/self/fdinfo/%d" % self.test_fd, MAX_FDINFO).decode("ascii")
        fields = {}
        for line in raw.splitlines():
            key, sep, val = line.partition(":")
            require(sep and key not in fields, "LIVE_ANCESTRY_FDINFO")
            fields[key] = val.strip()
        require("Pid" in fields and int(fields["Pid"]) in (self.test_pid, -1),
                "LIVE_ANCESTRY_PIDFD_IDENTITY")
        if events == 0:
            require(int(fields["Pid"]) == self.test_pid, "LIVE_ANCESTRY_PIDFD_GAP")
        return {"events": events, "fdinfo": raw}

    def journal(self, event, row):
        require(event == "started" and self.driver is None, "LIVE_ANCESTRY_ONE_DRIVER")
        pid = row["pid"]
        require(type(pid) is int and pid > 1 and row["pgid"] == row["sid"] == pid
                and row["argv"] == self.expected_argv, "LIVE_ANCESTRY_REAL_DRIVER")
        original, observed, argv = snapshot(pid)
        require(observed["ppid"] == self.observer_pid and observed["pgid"] == observed["sid"] == pid
                and argv == self.expected_argv
                and original["executableAfter"]["path"] == os.path.realpath(self.expected_argv[0]),
                "LIVE_ANCESTRY_DRIVER_KERNEL_JOIN")
        self.driver_identity = identity(observed)
        self.driver = {"journal": dict(row), "snapshot": original,
                       "observedUTC": utc(), "observedMonotonicNs": time.monotonic_ns()}

    def _chain(self, pid):
        require(self.driver is not None, "LIVE_ANCESTRY_DRIVER_NOT_STARTED")
        root = self.driver["journal"]["pid"]
        chain, identities, seen = [], [], set()
        while True:
            require(pid not in seen and len(chain) < MAX_CHAIN, "LIVE_ANCESTRY_PARENT_CHAIN_BOUND")
            seen.add(pid)
            original, row, argv = snapshot(pid)
            require(row["pgid"] == row["sid"] == root, "LIVE_ANCESTRY_PARENT_GROUP")
            if not chain:
                require(selected_test(original, argv), "LIVE_ANCESTRY_TEST_ARGV")
            chain.append(original); identities.append(identity(row))
            if pid == root:
                require(identity(row) == self.driver_identity and argv == self.expected_argv,
                        "LIVE_ANCESTRY_DRIVER_REUSED")
                break
            pid = row["ppid"]
        chain.reverse(); identities.reverse()
        require(len(chain) >= 2 and all(a[4] <= b[4] for a, b in zip(identities,identities[1:])),
                "LIVE_ANCESTRY_PARENT_START_ORDER")
        return chain, tuple(identities)

    def _observe_exit(self, fd_observation):
        require(fd_observation["events"] in (select.POLLIN, select.POLLIN|select.POLLHUP),
                "LIVE_ANCESTRY_REAL_EXIT_REQUIRED")
        require(len(self.samples) == 2, "LIVE_ANCESTRY_TWO_LIVE_SNAPSHOTS_REQUIRED")
        self.exit_observation = {"observedUTC": utc(),
                                 "observedMonotonicNs": time.monotonic_ns(),
                                 "pidfd": fd_observation}

    def __call__(self):
        self.budget.check()
        self.guard()
        require(self.driver is not None and not self.closed, "LIVE_ANCESTRY_ACTIVE_OWNER")
        if self.exit_observation is not None:
            try:
                current = parse_stat(small("/proc/%d/stat" % self.test_pid, MAX_STAT))
            except FileNotFoundError:
                return
            require(identity(current) == self.test_identity, "LIVE_ANCESTRY_PID_REUSED_AFTER_EXIT")
            return
        if self.test_pid is None:
            root = self.driver["journal"]["pid"]
            group = self.helper.group_observation(root)
            require(group.get("state") in ("LIVE","ZOMBIE_ONLY")
                    and type(group.get("members")) is list
                    and 0 < len(group["members"]) <= MAX_MEMBERS,
                    "LIVE_ANCESTRY_GROUP_OBSERVATION")
            candidates = []
            for member in group["members"]:
                pid = member["pid"]
                if pid == root:
                    continue
                if member["state"] in ("Z", "X", "x"):
                    continue
                try:
                    raw_argv = small("/proc/%d/cmdline" % pid, MAX_CMDLINE)
                except (FileNotFoundError, ProcessLookupError):
                    # Unselected compile descendants may disappear. A selected
                    # test has a pidfd and may not use this discovery exception.
                    continue
                if ("-test.run=" + SELECTOR).encode("ascii") not in raw_argv.split(b"\0"):
                    continue
                original, row, argv = snapshot(pid)
                if selected_test(original, argv):
                    candidates.append((pid,row))
            require(len(candidates) <= 1, "LIVE_ANCESTRY_COMPETING_TESTS")
            if not candidates:
                return
            self.test_pid = candidates[0][0]
            self.test_identity = identity(candidates[0][1])
            self.test_fd = os.pidfd_open(self.test_pid, 0)
            fd_observation = self._pidfd()
            require(fd_observation["events"] == 0, "LIVE_ANCESTRY_TEST_ALREADY_EXITED")
        else:
            fd_observation = self._pidfd()
            if fd_observation["events"]:
                self._observe_exit(fd_observation)
                return
        try:
            chain, identities = self._chain(self.test_pid)
        except (FileNotFoundError, ProcessLookupError):
            observed = self._pidfd()
            require(observed["events"] != 0, "LIVE_ANCESTRY_UNEXPLAINED_OBSERVATION_GAP")
            self._observe_exit(observed)
            return
        require(identities[-1] == self.test_identity, "LIVE_ANCESTRY_TEST_REUSED")
        if self.chain_identities is None:
            self.chain_identities = identities
        require(identities == self.chain_identities, "LIVE_ANCESTRY_REPARENTED")
        observed = self._pidfd()
        if observed["events"]:
            self._observe_exit(observed)
            return
        if len(self.samples) < 2:
            sample = {"observedUTC": utc(), "observedMonotonicNs": time.monotonic_ns(),
                      "chain": chain, "pidfd": observed}
            if not self.samples or sample["observedMonotonicNs"] > self.samples[-1]["observedMonotonicNs"]:
                self.samples.append(sample)

    def finish(self, process):
        self.budget.check()
        require(process["status"] == "PASS" and process["exitCode"] == 0
                and process["cleanup"]["parentReaped"] is True
                and process["cleanup"]["after"]["state"] == "ABSENT",
                "LIVE_ANCESTRY_ORIGINAL_DRIVER_CLOSURE")
        require(self.test_pid is not None and len(self.samples) == 2,
                "LIVE_ANCESTRY_TEST_NOT_OBSERVED_TWICE")
        if self.exit_observation is None:
            self._observe_exit(self._pidfd())
        return {"schema": SCHEMA, "attemptNonce": self.nonce, "compilerSource": self.compiler_source,
                "observerPID": self.observer_pid, "bootId": self.boot_id, "clockTicks": self.clock_ticks,
                "createdUTC": self.created_utc, "driver": self.driver,
                "samples": self.samples, "exit": self.exit_observation,
                "limits": {"members":MAX_MEMBERS,"chain":MAX_CHAIN,"samples":2,
                           "statBytes":MAX_STAT,"cmdlineBytes":MAX_CMDLINE,
                           "fdinfoBytes":MAX_FDINFO,"originalBytes":MAX_ORIGINAL},
                "nativeExecuted":False,"formalAcceptance":False}

    def close(self):
        if self.test_fd is not None:
            os.close(self.test_fd)
            self.test_fd = None
        self.closed = True
