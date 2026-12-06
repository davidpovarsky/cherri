#!/usr/bin/env python3
"""Compile only new Duration fixtures with the separately qualified original Pure build.

The compiler source, binary and original Pack remain untouched. Reuses frozen
capture/source primitives; this Mac qualification does not inherit ARM/Linux credit.
"""
from __future__ import annotations
import argparse
import datetime
import fcntl
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import platform
import shlex
import subprocess
import time

SHARED_PATH = Path(__file__).resolve().parents[1] / "pure-pack-notes/run_original_pure.py"
SHARED_SHA256 = "80f0a1b8d00a0ee677c93b57c19b6fc30ad7b607f260cd72ecb9377dbd943920"
if SHARED_PATH.is_symlink() or hashlib.sha256(SHARED_PATH.read_bytes()).hexdigest() != SHARED_SHA256:
    raise RuntimeError("Frozen original Pure runner primitives changed")
SPEC = importlib.util.spec_from_file_location("pure_duration_units_capture", SHARED_PATH)
common = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(common)
BINARY_SHA256 = "cb13cdbb1757783f21d81873fd2d907d6ad14ed0de5fe966ffffe7f2a8336046"
BUILD_RECEIPT_SHA256 = "8169416a9e42fc0c6c46c37eacbf8d92db7f4d38f103f75f0c66a357b6307bc0"
CASES = {"acceptance": 0, "original-header": 0, "reject-unit": 0,
         "reject-negative": 0, "reject-direct-number": 1}


def producer_state(root):
    source = common.source_state(root)
    if source != {"head": common.SOURCE_COMMIT, "status": ""}:
        raise ValueError("Original Pure source identity or cleanliness changed")
    receipt_bytes = common.regular_bytes(root / "build-receipt.json")
    if common.sha(receipt_bytes) != BUILD_RECEIPT_SHA256:
        raise ValueError("Fresh original-Pure build receipt changed")
    receipt = json.loads(receipt_bytes)
    if receipt["status"] != "PASS_FRESH_ORIGINAL_PURE_BUILD" or not receipt["sourceUnchanged"]:
        raise ValueError("Original-Pure build was not qualified")
    paths = subprocess.check_output(["git", "ls-files", "-z"], cwd=root / "src").decode().split("\0")
    source_files = {p: common.sha(common.regular_bytes(root / "src" / p)) for p in sorted(paths) if p}
    if source_files != receipt["sourceBefore"]["files"] or source_files != receipt["sourceAfter"]["files"]:
        raise ValueError("Original Pure tracked source bytes changed")
    binary = root / "bin/cherri"
    binary_sha = common.sha(common.regular_bytes(binary))
    if binary_sha != BINARY_SHA256 or binary_sha != receipt["binary"]["sha256"]:
        raise ValueError("Qualified original Pure binary changed")
    return {"source": source, "sourceFiles": source_files, "binarySHA256": binary_sha,
            "binaryIdentity": [binary.stat().st_dev, binary.stat().st_ino],
            "buildReceiptSHA256": common.sha(receipt_bytes)}


def no_competing_binary(root):
    binary = str(root / "bin/cherri")
    for line in subprocess.check_output(["ps", "-axo", "pid=,command="], text=True).splitlines():
        fields = line.strip().split(None, 1)
        if len(fields) != 2 or int(fields[0]) == os.getpid():
            continue
        try:
            argv = shlex.split(fields[1])
        except ValueError:
            continue
        if binary in argv:
            raise ValueError("Original Pure producer busy: PID " + fields[0])


def run(producer, output, selected=None):
    selected = list(CASES) if selected is None else selected
    if not selected or selected != [name for name in CASES if name in selected]:
        raise ValueError("Select unique known cases in their original order")
    root = producer.absolute()
    if root != root.resolve(strict=True) or root.stat().st_uid != os.getuid():
        raise ValueError("Require the owned ordinary producer directory")
    if platform.system() != "Darwin" or platform.machine() != "arm64":
        raise ValueError("This newly qualified producer requires macOS arm64")
    output = output.absolute()
    if output.parent.resolve(strict=True) != root / "outputs" or output.exists() or output.is_symlink():
        raise ValueError("Output must be a new immediate child of producer outputs")
    before = producer_state(root)
    here = Path(__file__).resolve().parent
    inputs = {name: common.regular_bytes(here / name) for name in
              ["duration_units.cherri", *["fixtures/" + name + ".cherri" for name in CASES]]}
    driver = common.regular_bytes(Path(__file__))
    shared = common.regular_bytes(SHARED_PATH)
    with (root / "duration-qualification.lock").open("a+") as lock:
        fcntl.flock(lock.fileno(), fcntl.LOCK_EX | fcntl.LOCK_NB)
        no_competing_binary(root)
        output.mkdir(mode=0o700)
        (output / "fixtures").mkdir()
        originals = output / "originals"
        originals.mkdir()
        for name, data in inputs.items():
            (output / name).write_bytes(data)
        (originals / "driver.original.py").write_bytes(driver)
        (originals / "shared-runner.original.py").write_bytes(shared)
        (originals / "build-receipt.original.json").write_bytes(common.regular_bytes(root / "build-receipt.json"))
        started = datetime.datetime.now(datetime.timezone.utc).isoformat()
        steps, error = [], None
        try:
            for name in selected:
                no_competing_binary(root)
                source = output / "fixtures" / (name + ".cherri")
                command = [str(root / "bin/cherri"), str(source), "--no-ansi", "--skip-sign"]
                start = time.monotonic()
                code, stdout, stderr, timed_out = common.capture_command(command, source.parent)
                (originals / (name + ".stdout.original")).write_bytes(stdout)
                (originals / (name + ".stderr.original")).write_bytes(stderr)
                row = {"name": name, "command": command, "cwd": str(source.parent),
                       "exitCode": code, "expectedExitCode": CASES[name], "timedOut": timed_out,
                       "seconds": time.monotonic() - start, "sourceSHA256": common.sha(common.regular_bytes(source)),
                       "stdoutSHA256": common.sha(stdout), "stderrSHA256": common.sha(stderr)}
                artifact = source.with_name(name + "_unsigned.shortcut")
                if artifact.exists():
                    data = common.regular_bytes(artifact)
                    row.update(unsignedSHA256=common.sha(data), unsignedBytes=len(data))
                steps.append(row)
                if timed_out or code != CASES[name]:
                    raise ValueError("Unexpected original compiler result: " + name)
        except Exception as failure:
            error = type(failure).__name__ + ": " + str(failure)
        after, postflight_error = None, None
        try:
            after = producer_state(root)
            unchanged = before == after and driver == common.regular_bytes(Path(__file__)) and shared == common.regular_bytes(SHARED_PATH)
            unchanged = unchanged and all(common.regular_bytes(here / n) == b and common.regular_bytes(output / n) == b for n, b in inputs.items())
        except Exception as failure:
            unchanged = False
            postflight_error = type(failure).__name__ + ": " + str(failure)
        record = {"schema": "pure-duration-units-original-compile/1",
                  "status": "EXECUTED_NEW_ORIGINAL_PURE_BATCH" if error is None and unchanged else "FAIL",
                  "startedUTC": started, "finishedUTC": datetime.datetime.now(datetime.timezone.utc).isoformat(),
                  "host": platform.node(), "platform": platform.platform(), "uid": os.getuid(),
                  "producerBefore": before, "producerAfter": after, "inputsUnchanged": unchanged,
                  "inputsSHA256": {n: common.sha(b) for n, b in inputs.items()},
                  "driverSHA256": common.sha(driver), "sharedRunnerSHA256": common.sha(shared),
                  "selectedCases": selected, "completeExpectedBatch": selected == list(CASES),
                  "steps": steps, "error": error, "postflightError": postflight_error,
                  "compilerBuildsInBatch": 0, "signingCalls": 0, "nativeExecutions": 0,
                  "historicalProducerAcceptanceInherited": False, "wireComparisonPassed": False}
        receipt = originals / "result.original.json"
        receipt.write_text(json.dumps(record, indent=2, sort_keys=True) + "\n")
        print(json.dumps({"status": record["status"], "steps": len(steps), "receiptSHA256": common.sha(receipt.read_bytes()),
                          "inputsUnchanged": unchanged, "error": error, "nativeRuntimeCredit": False}))
        return 0 if error is None and unchanged else 1


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--producer", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--cases", nargs="+", choices=list(CASES))
    args = parser.parse_args()
    return run(args.producer, args.output, args.cases)


if __name__ == "__main__":
    raise SystemExit(main())
