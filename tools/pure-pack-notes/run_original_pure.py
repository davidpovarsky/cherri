#!/usr/bin/env python3
"""Run the bounded Notes fixtures with the existing unchanged ARM64 Pure binary.

This creates only a new output directory. It does not build, install, sign,
change source/Pack/wrappers, use a Go cache, or execute a Shortcut.
"""
from __future__ import annotations

import argparse
import datetime
import hashlib
import json
import os
from pathlib import Path
import platform
import subprocess
import time


SOURCE_COMMIT = "bcc0095754e2cc0baaeb4d93dae172b8153b4716"
BINARY_SHA256 = "f1f4396d8e45479b323ad63247f49bd28f0e50a6cd79f1f435f3e392fcf4bec5"
CASES = {
    "acceptance": 0,
    "original-event-notes": 0,
    "reject-extra-mode": 1,
    "reject-structured-notes": 1,
    "shortcut-input": 0,
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def regular_bytes(path):
    if path.is_symlink() or not path.is_file():
        raise ValueError(f"Expected regular owned input: {path.name}")
    return path.read_bytes()


def source_state(root):
    source = root / "src"
    if not (source / ".git").is_dir() or (source / ".git").is_symlink():
        raise ValueError("Original source must retain its ordinary Git directory")
    if (source / ".git/objects/info/alternates").exists():
        raise ValueError("Original source must not use Git object alternates")
    return {
        name: subprocess.run(["git", "-C", str(source), *args],
                             capture_output=True, text=True, check=True).stdout.strip()
        for name, args in [("head", ["rev-parse", "HEAD"]), ("status", ["status", "--porcelain"])]
    }


def protected_files(root):
    paths = [root / "installation.json"]
    for part in ("bin", "lib", "apple-actions-pack"):
        paths.extend(path for path in (root / part).rglob("*") if path.is_file())
    return {str(path.relative_to(root)): sha(regular_bytes(path)) for path in sorted(paths)}


def refuse_competing_runs(root):
    targets = {str(root / path) for path in
               ("bin/cherri", "bin/pure-cherri-service.sh", "bin/cherri-with-actions.sh", "lib/service.py")}
    conflicts = []
    for process in Path("/proc").iterdir():
        if not process.name.isdigit() or int(process.name) == os.getpid():
            continue
        try:
            args = process.joinpath("cmdline").read_bytes().decode("utf-8", errors="replace").split("\0")
            executable = str(process.joinpath("exe").resolve(strict=True))
        except (FileNotFoundError, PermissionError, ProcessLookupError):
            continue
        if targets.intersection(args) or executable in targets:
            conflicts.append(int(process.name))
    if conflicts:
        raise ValueError(f"Existing Pure process owns the installation: PIDs {conflicts}")


def capture_command(command, cwd, timeout=30):
    try:
        result = subprocess.run(command, cwd=cwd, capture_output=True, timeout=timeout)
        return result.returncode, result.stdout, result.stderr, False
    except subprocess.TimeoutExpired as failure:
        return 124, failure.stdout or b"", failure.stderr or b"", True


def postflight(root, binary, driver, inputs, output):
    values = {}
    errors = []
    checks = {
        "source": lambda: source_state(root),
        "protected": lambda: protected_files(root),
        "binarySHA256": lambda: sha(regular_bytes(binary)),
        "binaryIdentity": lambda: (binary.stat().st_dev, binary.stat().st_ino),
        "driver": lambda: regular_bytes(driver),
        "inputsUnchanged": lambda: all(regular_bytes(driver.parent / name) == data
                                       and regular_bytes(output / name) == data
                                       for name, data in inputs.items()),
    }
    for name, read in checks.items():
        try:
            values[name] = read()
        except Exception as failure:
            values[name] = None
            errors.append({"check": name, "error": type(failure).__name__ + ": " + str(failure)})
    return values, errors


def run(installation, output):
    root = installation.resolve(strict=True)
    output = output.absolute()
    if platform.machine() not in {"aarch64", "arm64"}:
        raise ValueError("Original binary requires ARM64; no rebuild or emulation is performed")
    if output.parent.resolve(strict=True) != root / "outputs" or output.exists() or output.is_symlink():
        raise ValueError("Output must be a new immediate child of this installation's outputs directory")
    before_source = source_state(root)
    if before_source != {"head": SOURCE_COMMIT, "status": ""}:
        raise ValueError("Original Pure source identity/cleanliness changed")
    binary = root / "bin/cherri"
    if sha(regular_bytes(binary)) != BINARY_SHA256:
        raise ValueError("Original Pure binary identity changed")
    binary_identity = (binary.stat().st_dev, binary.stat().st_ino)
    before_protected = protected_files(root)
    here = Path(__file__).resolve().parent
    driver_before = regular_bytes(Path(__file__))
    inputs = {name: regular_bytes(here / name) for name in
              ["notes_setters.cherri", *[f"fixtures/{name}.cherri" for name in CASES]]}
    refuse_competing_runs(root)
    output.mkdir(mode=0o700)
    (output / "fixtures").mkdir()
    (output / "originals").mkdir()
    for name, data in inputs.items():
        with (output / name).open("xb") as stream:
            stream.write(data)
    started = datetime.datetime.now(datetime.timezone.utc).isoformat()
    steps = []
    error = None
    try:
        for name, expected_exit in CASES.items():
            refuse_competing_runs(root)
            source = output / "fixtures" / f"{name}.cherri"
            command = [str(binary), str(source), "--no-ansi", "--skip-sign"]
            began = time.monotonic()
            exit_code, stdout_bytes, stderr_bytes, timed_out = capture_command(command, source.parent)
            stdout = output / "originals" / f"{name}.stdout.original"
            stderr = output / "originals" / f"{name}.stderr.original"
            stdout.write_bytes(stdout_bytes)
            stderr.write_bytes(stderr_bytes)
            row = {"name": name, "command": command, "cwd": str(source.parent),
                   "exitCode": exit_code, "expectedExitCode": expected_exit, "timedOut": timed_out,
                   "seconds": time.monotonic() - began, "sourceSHA256": sha(regular_bytes(source)),
                   "sourceUnchanged": regular_bytes(source) == inputs[f"fixtures/{name}.cherri"],
                   "stdoutSHA256": sha(stdout_bytes), "stderrSHA256": sha(stderr_bytes)}
            artifact = source.with_name(f"{name}_unsigned.shortcut")
            if artifact.exists():
                data = regular_bytes(artifact)
                row.update(unsignedSHA256=sha(data), unsignedBytes=len(data))
            steps.append(row)
            if timed_out:
                raise ValueError(f"Compiler timed out for {name}; partial streams retained")
            if exit_code != expected_exit:
                raise ValueError(f"Unexpected compiler exit for {name}")
    except Exception as failure:
        error = type(failure).__name__ + ": " + str(failure)
    after, postflight_errors = postflight(root, binary, Path(__file__).resolve(), inputs, output)
    unchanged = (not postflight_errors and before_source == after["source"]
                 and before_protected == after["protected"]
                 and after["binarySHA256"] == BINARY_SHA256
                 and binary_identity == after["binaryIdentity"]
                 and driver_before == after["driver"] and after["inputsUnchanged"] is True)
    record = {
        "schema": "pure-notes-original-compile/1",
        "status": "EXECUTED_ORIGINAL_PURE_BATCH" if error is None and unchanged else "FAIL",
        "startedUTC": started, "finishedUTC": datetime.datetime.now(datetime.timezone.utc).isoformat(),
        "host": platform.node(), "architecture": platform.machine(), "uid": os.getuid(), "gid": os.getgid(),
        "driverSHA256": sha(driver_before), "binarySHA256": BINARY_SHA256,
        "binarySHA256After": after["binarySHA256"],
        "sourceStateBefore": before_source, "sourceStateAfter": after["source"],
        "inputsSHA256": {name: sha(data) for name, data in inputs.items()}, "steps": steps,
        "protectedFilesCount": len(before_protected), "protectedFilesUnchanged": unchanged,
        "protectedSHA256": before_protected, "compilerBuilds": 0, "signingCalls": 0,
        "nativeExecutions": 0, "wireComparisonPassed": False, "error": error,
        "postflightErrors": postflight_errors,
    }
    receipt = output / "originals/result.original.json"
    with receipt.open("x", encoding="utf-8") as stream:
        json.dump(record, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"status": record["status"], "receiptSHA256": sha(receipt.read_bytes()),
                      "steps": len(steps), "protectedFilesUnchanged": unchanged,
                      "wireComparisonPassed": False, "nativeRuntimeCredit": False}))
    return 0 if error is None and unchanged else 1


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--installation", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    return run(args.installation, args.output)


if __name__ == "__main__":
    raise SystemExit(main())
