#!/usr/bin/env python3
"""Observe one owned simctl launch without changing native acceptance.

This adapter imports the frozen original process-identity and retention helpers.
It never builds or boots. Its one optional stack sample targets the exact new
launcher only while the original witness has not appeared.
"""
from __future__ import annotations

import argparse
import datetime as dt
import fcntl
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import plistlib
import socket
import subprocess
import sys
import time

sys.dont_write_bytecode = True
BASE = Path(__file__).with_name("sample_owned_witness.py")
BASE_SHA256 = "d1614833f08a66af04ee0388136f12f988d5b97820debdb442480f164def7447"
if hashlib.sha256(BASE.read_bytes()).hexdigest() != BASE_SHA256:
    raise ValueError("FROZEN_ORIGINAL_HELPER_CHANGED")
spec = importlib.util.spec_from_file_location("original_witness_diagnostic", BASE)
original = importlib.util.module_from_spec(spec)
spec.loader.exec_module(original)

EXECUTABLE = Path("/Users/m1/builds/cherri-final-inspector-af233cf2/evidence/serialization-build01/owned-stored-graph-witness")
EXECUTABLE_SHA256 = "46fbf5bc3cc5166221704a720b2fa236b204af4f1ca998930d122e6f14f9da6c"
WITNESS_SOURCE = Path("/Users/m1/builds/cherri-final-inspector-af233cf2/source-serialization-observation01/owned_stored_graph_witness.m")
WITNESS_SOURCE_SHA256 = "be1f7fe7631ad0ab981bedddd2c460e33f3f6e33d2435ae85c1926187b1fb013"
INPUTS = Path("/Users/m1/builds/cherri-next-inspector-observed-import-4343abda/evidence/verification-source-inputs01")
SIMCTL = Path("/Library/Developer/PrivateFrameworks/CoreSimulator.framework/Versions/A/Resources/bin/simctl")
SIMCTL_SHA256 = "3f644d5dc842574dec0124bd9e240c4d55b7b065f69231e03f813876baa00c82"
SHIM = Path("/Applications/Xcode.app/Contents/Developer/usr/bin/simctl")
SHIM_SHA256 = "3aa7fb5fe56ffa521705ebd884d23750e9005ce51c2b51c48d96bca1b09ef932"
INFO = Path("/Library/Developer/PrivateFrameworks/CoreSimulator.framework/Versions/A/Resources/Info.plist")
INFO_SHA256 = "3bc5759780e6f287d643f498447a28526ae7aa97bf34178a58ecd63b1dc739b8"
SCOPE = "one-original-witness-with-one-launcher-stack-sample"
SAMPLE_AFTER_SECONDS = 3.0
INTERMEDIATE_PATHS = {"/usr/bin/xcrun", "/bin/bash"}


def owned_launcher(identity, pid, dispatch_microseconds):
    """The target must remain the direct child and its own process-group leader."""
    return (identity["pid"] == pid and identity["uid"] == os.geteuid()
            and identity["parentPID"] == os.getpid()
            and identity["processGroupID"] == pid
            and identity["startSeconds"] * 1_000_000
            + identity["startMicroseconds"] >= dispatch_microseconds)


def observe(argv, executable, out, *, inventory=original.exact_processes,
            identity_reader=original.process_identity, pin_reader=original.pin,
            sample_runner=original.run_process,
            native_seconds=original.NATIVE_SECONDS,
            sample_after_seconds=SAMPLE_AFTER_SECONDS):
    """Injected short budgets and identities are only portable lifetime seams."""
    original.require(0 < native_seconds <= original.NATIVE_SECONDS
                     and 0 <= sample_after_seconds <= SAMPLE_AFTER_SECONDS,
                     "ORIGINAL_CAPS_ONLY")
    before = inventory(executable)
    original.require(not before["matchingPIDs"], "EXISTING_WITNESS_PROCESS")
    original.write_new(out / "processes-before.original.json", before)
    native = out / "native"
    native.mkdir()
    started, clock = original.now(), time.monotonic()
    deadline = clock + native_seconds
    discovery_deadline = deadline - min(5.0, native_seconds / 2)
    dispatch_microseconds = time.time_ns() // 1000
    observations, sample, sampled_pid = [], None, None
    timed_out = False
    with (native / "stdout.original.log").open("xb") as stdout, \
            (native / "stderr.original.log").open("xb") as stderr:
        process = subprocess.Popen(argv, stdout=stdout, stderr=stderr,
                                   start_new_session=True)
        try:
            while process.poll() is None and time.monotonic() < discovery_deadline:
                row = {"observedUTC": original.now(),
                       "elapsedSeconds": time.monotonic() - clock}
                observations.append(row)
                try:
                    current = inventory(executable)
                    row["witnessInventory"] = current
                    if current["matchingPIDs"]:
                        sample = {"status": "WITNESS_PRESENT_NO_LAUNCHER_SAMPLE",
                                  "pids": current["matchingPIDs"]}
                        break
                    if time.monotonic() - clock >= sample_after_seconds:
                        identity = identity_reader(process.pid)
                        row["launcherIdentity"] = identity
                        if not owned_launcher(identity, process.pid, dispatch_microseconds):
                            sample = {"status": "REFUSED_LAUNCHER_OWNERSHIP",
                                      "identity": identity}
                            break
                        path = identity["executable"]
                        if path in INTERMEDIATE_PATHS:
                            row["status"] = "WAITING_FOR_ORIGINAL_SIMCTL_ROUTE"
                        elif path != str(SIMCTL):
                            sample = {"status": "REFUSED_LAUNCHER_EXECUTABLE",
                                      "identity": identity}
                            break
                        else:
                            binary = pin_reader(SIMCTL)
                            if binary["path"] != str(SIMCTL) or binary["sha256"] != SIMCTL_SHA256:
                                sample = {"status": "REFUSED_LAUNCHER_SOURCE",
                                          "binary": binary}
                                break
                            # Recheck the witness and kernel identity immediately
                            # before the only sample; never redirect it to a new PID.
                            final_inventory = inventory(executable)
                            row["witnessInventoryBeforeSample"] = final_inventory
                            if final_inventory["matchingPIDs"]:
                                sample = {"status": "WITNESS_APPEARED_NO_LAUNCHER_SAMPLE",
                                          "pids": final_inventory["matchingPIDs"]}
                                break
                            confirmed = identity_reader(process.pid)
                            if confirmed != identity:
                                sample = {"status": "REFUSED_CHANGED_LAUNCHER_IDENTITY",
                                          "identity": identity,
                                          "confirmedIdentity": confirmed}
                                break
                            if process.poll() is not None:
                                sample = {"status": "LAUNCHER_EXITED_BEFORE_SAMPLE"}
                                break
                            if time.monotonic() >= discovery_deadline:
                                sample = {"status": "INSUFFICIENT_SAMPLE_BUDGET"}
                                break
                            sampled_pid = process.pid
                            sample_dir = out / "sample"
                            sample_dir.mkdir()
                            sample_argv = ["/usr/bin/sample", str(sampled_pid), "1", "5",
                                           "-file", str(sample_dir / "sample.original.txt")]
                            try:
                                result = sample_runner(
                                    sample_argv, sample_dir,
                                    min(3, max(0.01, deadline - time.monotonic())))
                                sample = {"status": "LAUNCHER_PROCESS_RECORDED",
                                          "target": "owned-simctl-launcher",
                                          "process": result, "identity": identity,
                                          "confirmedIdentity": confirmed,
                                          "binary": binary}
                                artifact = sample_dir / "sample.original.txt"
                                if artifact.exists():
                                    sample["artifact"] = original.pin(artifact)
                            except Exception as error:
                                sample = {"status": "SAMPLE_FAILED",
                                          "errorType": type(error).__name__,
                                          "error": str(error)}
                            break
                except Exception as error:
                    sample = {"status": "REFUSED_UNREADABLE_LAUNCH_OBSERVATION",
                              "errorType": type(error).__name__, "error": str(error)}
                    break
                time.sleep(min(0.05, max(0, discovery_deadline - time.monotonic())))
            # Observation or sample refusal does not shorten the original child.
            try:
                process.wait(timeout=max(0.001, deadline - time.monotonic()))
            except subprocess.TimeoutExpired:
                timed_out = True
                original.stop_owned(process)
        finally:
            original.stop_owned(process)
    after = inventory(executable)
    result = {
        "schema": "cherri-owned-launcher-stack-diagnostic/1",
        "scope": SCOPE, "startedUTC": started, "completedUTC": original.now(),
        "argv": argv, "nativePID": process.pid, "sampledPID": sampled_pid,
        "nativeTimeoutSeconds": native_seconds,
        "wholeBudgetSeconds": original.WHOLE_SECONDS,
        "discoveryBudgetSeconds": native_seconds - min(5.0, native_seconds / 2),
        "samplingAndCleanupReserveSeconds": min(5.0, native_seconds / 2),
        "earliestLauncherSampleSeconds": sample_after_seconds,
        "dispatchEpochMicroseconds": dispatch_microseconds,
        "elapsedSeconds": time.monotonic() - clock,
        "exitCode": process.returncode, "timedOut": timed_out,
        "parentReaped": process.poll() is not None,
        "observations": observations, "processesAfter": after,
        "sample": sample or {"status": "NO_VERIFIED_LAUNCHER_WITHIN_BUDGET"},
        "stdout": original.pin(native / "stdout.original.log"),
        "stderr": original.pin(native / "stderr.original.log"),
        "observedAppleAX": False, "workflowExecuted": False,
        "originalImportAccepted": False, "formalAcceptanceGranted": False,
        "verifierInvoked": False,
    }
    original.write_new(out / "receipt.original.json", result)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--admission", type=Path, required=True)
    parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()
    original.require(sys.platform == "darwin", "MAC_ONLY")
    admission = json.loads(original.regular(args.admission))
    original.require(
        admission["schema"] == "cherri-inspector-stack-diagnostic-admission/1"
        and admission["scope"] == SCOPE
        and admission["host"] == socket.gethostname()
        and admission["deviceUdid"] == original.DEVICE
        and admission["deviceLeaseOwned"] is True
        and admission["capacityAccepted"] is True,
        "PHASE_ADMISSION")
    timestamp = dt.datetime.fromisoformat(admission["observedUTC"])
    original.require(timestamp.tzinfo is not None
                     and 0 <= (dt.datetime.now(dt.timezone.utc) - timestamp).total_seconds() <= 90,
                     "FRESH_PHASE_ADMISSION")
    original.require(admission["executable"] == str(EXECUTABLE)
                     and admission["originalWitnessSource"] == str(WITNESS_SOURCE)
                     and admission["inputs"] == str(INPUTS),
                     "FROZEN_ORIGINAL_PATHS")
    expected = {EXECUTABLE: EXECUTABLE_SHA256, WITNESS_SOURCE: WITNESS_SOURCE_SHA256,
                SHIM: SHIM_SHA256, SIMCTL: SIMCTL_SHA256, INFO: INFO_SHA256,
                BASE.resolve(): BASE_SHA256,
                **{INPUTS / name: digest for name, digest in original.PINS.items()}}
    actual = {str(path): original.pin(path) for path in expected}
    original.require(all(actual[str(path)]["sha256"] == digest
                         for path, digest in expected.items()), "ORIGINAL_INPUT_AND_ROUTE_PINS")
    original.require(plistlib.loads(original.regular(INFO))["CFBundleVersion"] == "1171.7",
                     "ORIGINAL_SIMCTL_VERSION")
    original.require(args.out.is_absolute()
                     and args.out.parent.resolve(strict=True) == args.out.parent
                     and str(args.out) == admission["output"], "OWN_OUTPUT_ADMISSION")
    args.out.mkdir()
    lock_path = Path(admission["deviceLock"])
    original.require(lock_path.is_absolute()
                     and lock_path.parent.resolve(strict=True) == lock_path.parent
                     and not lock_path.is_symlink(), "DEVICE_LOCK_PATH")
    with lock_path.open("a+") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        device = plistlib.loads(original.regular(Path(admission["devicePlist"])))
        original.require(device["UDID"] == original.DEVICE and device["state"] == 3
                         and device["isDeleted"] is False, "OWN_DEVICE_ALREADY_BOOTED")
        original.write_new(args.out / "admission.original.json", admission)
        original.write_new(args.out / "inputs-before.original.json", actual)
        argv = ["/usr/bin/xcrun", "simctl", "spawn", original.DEVICE, str(EXECUTABLE),
                str(INPUTS / "stored.plist"), str(INPUTS / "unsigned.shortcut"),
                original.NAME, str(INPUTS / "source.cherri"), str(INPUTS / "diagnostic.json")]
        result = observe(argv, EXECUTABLE, args.out)
        after = {str(path): original.pin(path) for path in expected}
        original.write_new(args.out / "inputs-after.original.json",
                           {"unchanged": after == actual, "files": after})
        original.require(after == actual, "ORIGINAL_INPUT_OR_ROUTE_CHANGED")
        original.require(result["elapsedSeconds"] <= original.WHOLE_SECONDS,
                         "WHOLE_BUDGET_EXCEEDED")
        original.require(not result["processesAfter"]["matchingPIDs"],
                         "SURVIVING_WITNESS_PROCESS")
        print(json.dumps({"receipt": original.pin(args.out / "receipt.original.json"),
                          "nativeExitCode": result["exitCode"],
                          "nativeTimedOut": result["timedOut"],
                          "formalAcceptanceGranted": False}))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
