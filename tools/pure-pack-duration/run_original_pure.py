#!/usr/bin/env python3
"""Qualify Duration-quantity fixtures using the unchanged original ARM64 Pure binary.

Reuses the frozen Notes runner's custody, timeout, source, process and postflight
primitives. Only a new output directory is created; no build, cache, install,
source mutation, signing or native action execution is performed.
"""
from __future__ import annotations

import argparse
import datetime
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import platform
import time


SHARED_PATH = Path(__file__).resolve().parents[1] / "pure-pack-notes/run_original_pure.py"
SHARED_SHA256 = "80f0a1b8d00a0ee677c93b57c19b6fc30ad7b607f260cd72ecb9377dbd943920"
if SHARED_PATH.is_symlink() or hashlib.sha256(SHARED_PATH.read_bytes()).hexdigest() != SHARED_SHA256:
    raise RuntimeError("Frozen original-Pure runner primitives changed")
SPEC = importlib.util.spec_from_file_location("pure_duration_runner_custody", SHARED_PATH)
common = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(common)
CASES = {"acceptance": 0, "original-event-duration": 0, "reject-unit": 0,
         "reject-direct-number": 1, "reject-dictionary": 1, "shortcut-input": 0}


def run(installation, output, cases=None):
    selected = list(CASES) if cases is None else list(cases)
    if not selected or len(selected) != len(set(selected)) or selected != [name for name in CASES if name in selected]:
        raise ValueError("Select unique known cases in their original order")
    root = installation.resolve(strict=True)
    output = output.absolute()
    if platform.machine() not in {"aarch64", "arm64"} or os.getuid() != 1002:
        raise ValueError("Require the existing authorized ARM64 UID1002 route; no rebuild or emulation")
    if output.parent.resolve(strict=True) != root / "outputs" or output.exists() or output.is_symlink():
        raise ValueError("Output must be a new immediate child of the original installation outputs")
    before_source = common.source_state(root)
    if before_source != {"head": common.SOURCE_COMMIT, "status": ""}:
        raise ValueError("Original Pure source identity/cleanliness changed")
    binary = root / "bin/cherri"
    if common.sha(common.regular_bytes(binary)) != common.BINARY_SHA256:
        raise ValueError("Original Pure binary changed")
    binary_identity = (binary.stat().st_dev, binary.stat().st_ino)
    protected = common.protected_files(root)
    here = Path(__file__).resolve().parent
    driver_before = common.regular_bytes(Path(__file__))
    shared_before = common.regular_bytes(SHARED_PATH)
    if common.sha(shared_before) != SHARED_SHA256:
        raise ValueError("Shared runner changed before execution")
    inputs = {name: common.regular_bytes(here / name) for name in
              ["duration_setter.cherri", *[f"fixtures/{name}.cherri" for name in CASES]]}
    common.refuse_competing_runs(root)
    output.mkdir(mode=0o700)
    (output / "fixtures").mkdir()
    originals = output / "originals"
    originals.mkdir()
    for name, data in inputs.items():
        with (output / name).open("xb") as stream:
            stream.write(data)
    with (originals / "shared-runner.original.py").open("xb") as stream:
        stream.write(shared_before)
    started = datetime.datetime.now(datetime.timezone.utc).isoformat()
    steps, error = [], None
    try:
        for name in selected:
            expected_exit = CASES[name]
            common.refuse_competing_runs(root)
            source = output / "fixtures" / f"{name}.cherri"
            command = [str(binary), str(source), "--no-ansi", "--skip-sign"]
            began = time.monotonic()
            code, stdout, stderr, timed_out = common.capture_command(command, source.parent)
            (originals / f"{name}.stdout.original").write_bytes(stdout)
            (originals / f"{name}.stderr.original").write_bytes(stderr)
            row = {"name": name, "command": command, "cwd": str(source.parent),
                   "exitCode": code, "expectedExitCode": expected_exit, "timedOut": timed_out,
                   "seconds": time.monotonic() - began, "sourceSHA256": common.sha(common.regular_bytes(source)),
                   "sourceUnchanged": common.regular_bytes(source) == inputs[f"fixtures/{name}.cherri"],
                   "stdoutSHA256": common.sha(stdout), "stderrSHA256": common.sha(stderr)}
            artifact = source.with_name(f"{name}_unsigned.shortcut")
            if artifact.exists():
                data = common.regular_bytes(artifact)
                row.update(unsignedSHA256=common.sha(data), unsignedBytes=len(data))
            steps.append(row)
            if timed_out:
                raise ValueError(f"Compiler timed out for {name}; partial streams retained")
            if code != expected_exit:
                raise ValueError(f"Unexpected compiler exit for {name}")
    except Exception as failure:
        error = type(failure).__name__ + ": " + str(failure)
    after, postflight_errors = common.postflight(root, binary, Path(__file__).resolve(), inputs, output)
    shared_unchanged = False
    try:
        shared_unchanged = (common.regular_bytes(SHARED_PATH) == shared_before
                            and common.regular_bytes(originals / "shared-runner.original.py") == shared_before)
    except Exception as failure:
        postflight_errors.append({"check": "sharedRunner", "error": type(failure).__name__ + ": " + str(failure)})
    unchanged = (not postflight_errors and shared_unchanged and before_source == after["source"]
                 and protected == after["protected"] and after["binarySHA256"] == common.BINARY_SHA256
                 and binary_identity == after["binaryIdentity"] and driver_before == after["driver"]
                 and after["inputsUnchanged"] is True)
    record = {"schema": "pure-duration-original-compile/2",
              "status": "EXECUTED_ORIGINAL_PURE_BATCH" if error is None and unchanged else "FAIL",
              "startedUTC": started, "finishedUTC": datetime.datetime.now(datetime.timezone.utc).isoformat(),
              "host": platform.node(), "architecture": platform.machine(), "uid": os.getuid(), "gid": os.getgid(),
              "driverSHA256": common.sha(driver_before), "sharedRunnerSHA256": SHARED_SHA256,
              "sharedRunnerUnchanged": shared_unchanged, "binarySHA256": common.BINARY_SHA256,
              "binarySHA256After": after["binarySHA256"], "sourceStateBefore": before_source,
              "sourceStateAfter": after["source"], "inputsSHA256": {name: common.sha(data) for name, data in inputs.items()},
              "selectedCases": selected, "completeExpectedBatch": selected == list(CASES),
              "steps": steps, "protectedFilesCount": len(protected), "protectedFilesUnchanged": unchanged,
              "protectedSHA256": protected, "compilerBuilds": 0, "signingCalls": 0, "nativeExecutions": 0,
              "wireComparisonPassed": False, "error": error, "postflightErrors": postflight_errors}
    receipt = originals / "result.original.json"
    with receipt.open("x", encoding="utf-8") as stream:
        json.dump(record, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"status": record["status"], "receiptSHA256": common.sha(receipt.read_bytes()),
                      "steps": len(steps), "protectedFilesUnchanged": unchanged,
                      "wireComparisonPassed": False, "nativeRuntimeCredit": False}))
    return 0 if error is None and unchanged else 1


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--installation", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--cases", nargs="+", choices=list(CASES),
                        help="Explicit ordered subset, e.g. only fixtures not executed by a retained failed batch")
    args = parser.parse_args()
    return run(args.installation, args.output, args.cases)


if __name__ == "__main__":
    raise SystemExit(main())
