#!/usr/bin/env python3
"""Sample the already-built Inspector witness without granting acceptance.

This diagnostic never boots a device, builds, imports, executes a workflow or
changes the copied-model/AX verifier. It retains the original 12-second native
cap and records one bounded sample only for a uniquely identified new process.
"""
from __future__ import annotations

import argparse
import ctypes
import datetime as dt
import fcntl
import hashlib
import json
import os
from pathlib import Path
import signal
import socket
import subprocess
import sys
import time

DEVICE = "03100A57-3D45-4E53-BE26-2C66BD48E694"
NAME = "qa-scroll-editor-next-4343abda-v2"
EXECUTABLE_SHA = "82a5e7d46ac22add246892ef7e486389cf50c5024a7a2e9bde0f072635c708cc"
SOURCE_SHA = "ce49032981ae426a81082c5b0271613e08d9a998ab5ce139944a04348f35e360"
PINS = {
    "stored.plist": "9ceba1b41d6995fe1534a8a57f55b3c922d925dc286657c9f632b44b81c64456",
    "unsigned.shortcut": "54462ecc8aa363f44cceab9b9b551c0f0746e5c98d9763c07eecd3bc74ad46d6",
    "source.cherri": "062e68132fe49fb844d1df1c6f88e3241e01ea33be76eecf0b6bc6af261d4321",
    "diagnostic.json": "de483d7f5b775ec2bdabf2417436bd9c203c96f5900ba9d99be61008c9a00405",
}
NATIVE_SECONDS = 12
WHOLE_SECONDS = 16
STREAM_BYTES = 8 * 1024 * 1024


def require(value, reason):
    if not value:
        raise ValueError(reason)


def now():
    return dt.datetime.now(dt.timezone.utc).isoformat()


def regular(path, limit=STREAM_BYTES):
    path = Path(path)
    require(path.is_absolute() and path.resolve(strict=True) == path,
            "ABSOLUTE_NO_SYMLINK_INPUT")
    before = path.stat()
    require(path.is_file() and before.st_size <= limit, "BOUNDED_REGULAR_INPUT")
    data = path.read_bytes()
    after = path.stat()
    identity = lambda s: (s.st_dev, s.st_ino, s.st_mode, s.st_uid, s.st_gid,
                          s.st_nlink, s.st_size, s.st_mtime_ns, s.st_ctime_ns)
    require(identity(after) == identity(before) and len(data) == before.st_size,
            "INPUT_CHANGED_DURING_READ")
    return data


def pin(path):
    data = regular(path)
    return {"path": str(path), "bytes": len(data),
            "sha256": hashlib.sha256(data).hexdigest()}


def write_new(path, value):
    with Path(path).open("x") as stream:
        json.dump(value, stream, indent=2, sort_keys=True)
        stream.write("\n")


def exact_processes(executable):
    """Read actual process executable paths; do not infer ownership from names."""
    lib = ctypes.CDLL("/usr/lib/libproc.dylib")
    lib.proc_listallpids.argtypes = [ctypes.c_void_p, ctypes.c_int]
    lib.proc_listallpids.restype = ctypes.c_int
    lib.proc_pidpath.argtypes = [ctypes.c_int, ctypes.c_void_p, ctypes.c_uint32]
    lib.proc_pidpath.restype = ctypes.c_int
    capacity = 16384
    pids = (ctypes.c_int * capacity)()
    count = lib.proc_listallpids(pids, ctypes.sizeof(pids))
    require(0 < count < capacity, "PROCESS_INVENTORY_INCOMPLETE")
    matches, unreadable = [], []
    expected = os.fsencode(executable)
    for pid in pids[:count]:
        if pid <= 0:
            continue
        buffer = ctypes.create_string_buffer(4096)
        length = lib.proc_pidpath(pid, buffer, len(buffer))
        if length <= 0:
            unreadable.append(pid)
        elif buffer.value == expected:
            matches.append(pid)
    return {"matchingPIDs": sorted(matches), "unreadablePIDs": sorted(unreadable)}


class ProcBSDInfo(ctypes.Structure):
    """Public Darwin proc_bsdinfo layout from the installed macOS SDK."""
    _fields_ = (
        [(name, ctypes.c_uint32) for name in
         ("flags", "status", "exit_status", "pid", "ppid", "uid", "gid",
          "ruid", "rgid", "saved_uid", "saved_gid", "reserved")]
        + [("command", ctypes.c_char * 16), ("name", ctypes.c_char * 32)]
        + [(name, ctypes.c_uint32) for name in
           ("files", "pgid", "job_count", "terminal", "terminal_pgid")]
        + [("nice", ctypes.c_int32), ("start_seconds", ctypes.c_uint64),
           ("start_microseconds", ctypes.c_uint64)]
    )


def process_identity(pid):
    """Read path and kernel start time twice; never identify by display name."""
    require(ctypes.sizeof(ProcBSDInfo) == 136, "PROCESS_ABI_SIZE")
    lib = ctypes.CDLL("/usr/lib/libproc.dylib", use_errno=True)
    lib.proc_pidinfo.argtypes = [ctypes.c_int, ctypes.c_int, ctypes.c_uint64,
                                ctypes.c_void_p, ctypes.c_int]
    lib.proc_pidinfo.restype = ctypes.c_int
    lib.proc_pidpath.argtypes = [ctypes.c_int, ctypes.c_void_p, ctypes.c_uint32]
    lib.proc_pidpath.restype = ctypes.c_int

    def read():
        info = ProcBSDInfo()
        count = lib.proc_pidinfo(pid, 3, 0, ctypes.byref(info), ctypes.sizeof(info))
        require(count == ctypes.sizeof(info) and info.pid == pid
                and info.start_seconds > 0 and info.start_microseconds < 1_000_000,
                "PROCESS_IDENTITY_UNREADABLE")
        return info

    first = read()
    buffer = ctypes.create_string_buffer(4096)
    require(lib.proc_pidpath(pid, buffer, len(buffer)) > 0,
            "PROCESS_EXECUTABLE_UNREADABLE")
    second = read()
    key = lambda i: (i.pid, i.uid, i.start_seconds, i.start_microseconds)
    require(key(first) == key(second), "PROCESS_IDENTITY_CHANGED_DURING_READ")
    return {"pid": second.pid, "executable": os.fsdecode(buffer.value),
            "uid": second.uid, "parentPID": second.ppid,
            "processGroupID": second.pgid,
            "startSeconds": second.start_seconds,
            "startMicroseconds": second.start_microseconds}


def valid_identity(identity, pid, executable, dispatch_microseconds):
    return (identity["pid"] == pid and identity["executable"] == str(executable)
            and identity["uid"] == os.geteuid()
            and identity["startSeconds"] * 1_000_000
            + identity["startMicroseconds"] >= dispatch_microseconds)


def stop_owned(process):
    if process.poll() is None:
        os.killpg(process.pid, signal.SIGTERM)
        try:
            process.wait(timeout=1)
        except subprocess.TimeoutExpired:
            os.killpg(process.pid, signal.SIGKILL)
            process.wait(timeout=1)


def run_process(argv, out, seconds):
    started, clock = now(), time.monotonic()
    with (out / "stdout.original.log").open("xb") as stdout, \
            (out / "stderr.original.log").open("xb") as stderr:
        process = subprocess.Popen(argv, stdout=stdout, stderr=stderr,
                                   start_new_session=True)
        timed_out = False
        try:
            process.wait(timeout=seconds)
        except subprocess.TimeoutExpired:
            timed_out = True
            stop_owned(process)
    return {"argv": argv, "pid": process.pid, "startedUTC": started,
            "completedUTC": now(), "elapsedSeconds": time.monotonic() - clock,
            "exitCode": process.returncode, "timedOut": timed_out,
            "parentReaped": process.poll() is not None,
            "stdout": pin(out / "stdout.original.log"),
            "stderr": pin(out / "stderr.original.log")}


def diagnose(argv, executable, out, *, inventory=exact_processes,
             sample_runner=run_process, native_seconds=NATIVE_SECONDS):
    """The injectable seams support process-lifetime tests, not native claims."""
    before = inventory(executable)
    require(not before["matchingPIDs"], "EXISTING_WITNESS_PROCESS")
    write_new(out / "processes-before.original.json", before)
    native = out / "native"
    native.mkdir()
    started, clock = now(), time.monotonic()
    deadline = clock + native_seconds
    dispatch_microseconds = time.time_ns() // 1000
    # At the production 12 s cap, reserve 3 s for sample and its original
    # two 1 s cleanup waits. Discovery therefore spans 7 s, not just 1 s.
    # The smaller injected budget is solely for portable lifetime controls.
    sampling_reserve = min(5.0, native_seconds / 2)
    discovery_deadline = deadline - sampling_reserve
    observations, sample, own_pid = [], None, None
    timed_out = False
    with (native / "stdout.original.log").open("xb") as stdout, \
            (native / "stderr.original.log").open("xb") as stderr:
        process = subprocess.Popen(argv, stdout=stdout, stderr=stderr,
                                   start_new_session=True)
        try:
            # simctl can reach the witness after the old one-second search.
            # Observe within the existing envelope, keeping sampling one-shot.
            while process.poll() is None and time.monotonic() < discovery_deadline:
                current = inventory(executable)
                observations.append({**current, "observedUTC": now(),
                                     "elapsedSeconds": time.monotonic() - clock})
                matches = current["matchingPIDs"]
                if len(matches) > 1:
                    sample = {"status": "REFUSED_AMBIGUOUS_EXECUTABLE", "pids": matches}
                    break
                if len(matches) == 1:
                    if time.monotonic() >= discovery_deadline:
                        sample = {"status": "INSUFFICIENT_SAMPLE_BUDGET"}
                        break
                    pid = matches[0]
                    try:
                        identity = process_identity(pid)
                        if not valid_identity(identity, pid, executable, dispatch_microseconds):
                            sample = {"status": "REFUSED_WITNESS_IDENTITY",
                                      "identity": identity}
                            break
                        confirmed = process_identity(pid)
                        if confirmed != identity:
                            sample = {"status": "REFUSED_CHANGED_IDENTITY",
                                      "identity": identity, "confirmedIdentity": confirmed}
                            break
                    except Exception as error:
                        sample = {"status": "REFUSED_UNREADABLE_IDENTITY",
                                  "errorType": type(error).__name__, "error": str(error)}
                        break
                    if time.monotonic() >= discovery_deadline:
                        sample = {"status": "INSUFFICIENT_SAMPLE_BUDGET",
                                  "identity": identity}
                        break
                    own_pid = pid
                    sample_dir = out / "sample"
                    sample_dir.mkdir()
                    sample_argv = ["/usr/bin/sample", str(own_pid), "1", "5",
                                   "-file", str(sample_dir / "sample.original.txt")]
                    try:
                        result = sample_runner(sample_argv, sample_dir,
                                               min(3, max(0.01, deadline - time.monotonic())))
                        sample = {"status": "PROCESS_RECORDED", "process": result,
                                  "identity": identity, "confirmedIdentity": confirmed}
                        sample_path = sample_dir / "sample.original.txt"
                        if sample_path.exists():
                            sample["artifact"] = pin(sample_path)
                    except Exception as error:
                        # Diagnostic failure must neither erase nor shorten the
                        # original native process observation.
                        sample = {"status": "SAMPLE_FAILED", "errorType": type(error).__name__,
                                  "error": str(error)}
                    break
                time.sleep(min(0.05, max(0, discovery_deadline - time.monotonic())))
            remaining = max(0.001, deadline - time.monotonic())
            try:
                process.wait(timeout=remaining)
            except subprocess.TimeoutExpired:
                timed_out = True
                stop_owned(process)
        finally:
            stop_owned(process)
    after = inventory(executable)
    result = {
        "schema": "cherri-original-witness-stack-diagnostic/2",
        "startedUTC": started, "completedUTC": now(),
        "argv": argv, "nativePID": process.pid, "sampledPID": own_pid,
        "nativeTimeoutSeconds": native_seconds,
        "wholeBudgetSeconds": WHOLE_SECONDS,
        "discoveryBudgetSeconds": native_seconds - sampling_reserve,
        "samplingAndCleanupReserveSeconds": sampling_reserve,
        "dispatchEpochMicroseconds": dispatch_microseconds,
        "elapsedSeconds": time.monotonic() - clock,
        "exitCode": process.returncode, "timedOut": timed_out,
        "parentReaped": process.poll() is not None,
        "observations": observations, "processesAfter": after,
        "sample": sample or {"status": "NO_UNIQUE_LIVE_WITNESS"},
        "stdout": pin(native / "stdout.original.log"),
        "stderr": pin(native / "stderr.original.log"),
        "observedAppleAX": False, "workflowExecuted": False,
        "originalImportAccepted": False, "formalAcceptanceGranted": False,
        "verifierInvoked": False,
    }
    write_new(out / "receipt.original.json", result)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--admission", type=Path, required=True)
    parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()
    require(sys.platform == "darwin", "MAC_ONLY")
    admission = json.loads(regular(args.admission))
    require(admission["schema"] == "cherri-inspector-stack-diagnostic-admission/1"
            and admission["scope"] == "one-original-witness-with-one-stack-sample"
            and admission["host"] == socket.gethostname()
            and admission["deviceUdid"] == DEVICE
            and admission["deviceLeaseOwned"] is True
            and admission["capacityAccepted"] is True, "PHASE_ADMISSION")
    timestamp = dt.datetime.fromisoformat(admission["observedUTC"])
    require(timestamp.tzinfo is not None and
            0 <= (dt.datetime.now(dt.timezone.utc) - timestamp).total_seconds() <= 90,
            "FRESH_PHASE_ADMISSION")
    executable = Path(admission["executable"])
    source = Path(admission["originalWitnessSource"])
    inputs = Path(admission["inputs"])
    expected = {executable: EXECUTABLE_SHA, source: SOURCE_SHA,
                **{inputs / name: sha for name, sha in PINS.items()}}
    actual = {str(path): pin(path) for path in expected}
    require(all(actual[str(path)]["sha256"] == sha for path, sha in expected.items()),
            "ORIGINAL_INPUT_PIN")
    require(args.out.is_absolute() and args.out.parent.resolve(strict=True) == args.out.parent,
            "OWN_OUTPUT_PATH")
    require(str(args.out) == admission["output"], "OUTPUT_ADMISSION_BINDING")
    args.out.mkdir()
    lock_path = Path(admission["deviceLock"])
    require(lock_path.is_absolute() and lock_path.parent.resolve(strict=True) == lock_path.parent
            and not lock_path.is_symlink(), "DEVICE_LOCK_PATH")
    with lock_path.open("a+") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        import plistlib
        device = plistlib.loads(regular(Path(admission["devicePlist"])))
        require(device["UDID"] == DEVICE and device["state"] == 3
                and device["isDeleted"] is False, "OWN_DEVICE_ALREADY_BOOTED")
        write_new(args.out / "admission.original.json", admission)
        write_new(args.out / "inputs-before.original.json", actual)
        argv = ["/usr/bin/xcrun", "simctl", "spawn", DEVICE, str(executable),
                str(inputs / "stored.plist"), str(inputs / "unsigned.shortcut"),
                NAME, str(inputs / "source.cherri"), str(inputs / "diagnostic.json")]
        result = diagnose(argv, executable, args.out)
        unchanged = all(pin(path) == actual[str(path)] for path in expected)
        write_new(args.out / "inputs-after.original.json",
                  {"unchanged": unchanged, "files": {str(p): pin(p) for p in expected}})
        require(unchanged, "ORIGINAL_INPUT_CHANGED")
        require(result["elapsedSeconds"] <= WHOLE_SECONDS, "WHOLE_BUDGET_EXCEEDED")
        require(not result["processesAfter"]["matchingPIDs"], "SURVIVING_WITNESS_PROCESS")
        print(json.dumps({"receipt": pin(args.out / "receipt.original.json"),
                          "nativeExitCode": result["exitCode"],
                          "nativeTimedOut": result["timedOut"],
                          "formalAcceptanceGranted": False}))
    return 0


if __name__ == "__main__":
    sys.dont_write_bytecode = True
    raise SystemExit(main())
