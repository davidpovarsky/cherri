#!/usr/bin/env python3
"""Run bounded Instapaper/Tumblr fixtures with the hash-qualified unchanged original Pure binary.

This runner only compiles new synthetic sources. It does not build, install,
sign, execute shortcuts, contact Instapaper/Tumblr, or inherit P10 runtime acceptance.
"""
from __future__ import annotations
import argparse
import datetime
import fcntl
import ctypes
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import platform
import subprocess
import sys
import time

sys.dont_write_bytecode = True
SHARED_PATH = Path(__file__).resolve().parents[1] / "pure-pack-notes/run_original_pure.py"
SHARED_SHA256 = "80f0a1b8d00a0ee677c93b57c19b6fc30ad7b607f260cd72ecb9377dbd943920"
if SHARED_PATH.is_symlink() or hashlib.sha256(SHARED_PATH.read_bytes()).hexdigest() != SHARED_SHA256:
    raise RuntimeError("Frozen original Pure capture primitives changed")
SPEC = importlib.util.spec_from_file_location("pure_reading_publishing_capture", SHARED_PATH)
common = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(common)
BINARY_SHA256 = "cb13cdbb1757783f21d81873fd2d907d6ad14ed0de5fe966ffffe7f2a8336046"
BUILD_RECEIPT_SHA256 = "8169416a9e42fc0c6c46c37eacbf8d92db7f4d38f103f75f0c66a357b6307bc0"


def producer_state(root):
    source = common.source_state(root)
    if source != {"head": common.SOURCE_COMMIT, "status": ""}:
        raise ValueError("Original Pure source identity or cleanliness changed")
    raw = common.regular_bytes(root / "build-receipt.json")
    if common.sha(raw) != BUILD_RECEIPT_SHA256:
        raise ValueError("Qualified original Pure build receipt changed")
    receipt = json.loads(raw)
    if receipt["status"] != "PASS_FRESH_ORIGINAL_PURE_BUILD" or not receipt["sourceUnchanged"]:
        raise ValueError("Original Pure build is not qualified")
    paths = subprocess.check_output(["git", "ls-files", "-z"], cwd=root / "src").decode().split("\0")
    files = {p: common.sha(common.regular_bytes(root / "src" / p)) for p in sorted(paths) if p}
    if files != receipt["sourceBefore"]["files"] or files != receipt["sourceAfter"]["files"]:
        raise ValueError("Original Pure tracked bytes changed")
    binary = root / "bin/cherri"
    digest = common.sha(common.regular_bytes(binary))
    if digest != BINARY_SHA256 or digest != receipt["binary"]["sha256"]:
        raise ValueError("Qualified original Pure binary changed")
    return {"source": source, "sourceFiles": files, "binarySHA256": digest,
            "binaryIdentity": [binary.stat().st_dev, binary.stat().st_ino],
            "buildReceiptSHA256": common.sha(raw)}


def no_competing_binary(root):
    # libproc avoids invoking an unbounded ps command on a busy shared Mac.
    library = ctypes.CDLL("/usr/lib/libproc.dylib")
    library.proc_listpids.argtypes = [ctypes.c_uint32, ctypes.c_uint32, ctypes.c_void_p, ctypes.c_int]
    library.proc_listpids.restype = ctypes.c_int
    library.proc_pidpath.argtypes = [ctypes.c_int, ctypes.c_void_p, ctypes.c_uint32]
    library.proc_pidpath.restype = ctypes.c_int
    size = library.proc_listpids(1, 0, None, 0)
    if size <= 0 or size > 4 * 1024 * 1024:
        raise ValueError("Cannot bound the live process census")
    buffer = (ctypes.c_int * (size // ctypes.sizeof(ctypes.c_int) + 512))()
    used = library.proc_listpids(1, 0, buffer, ctypes.sizeof(buffer))
    if used <= 0 or used >= ctypes.sizeof(buffer):
        raise ValueError("Process census changed beyond its bound")
    target, unknown, seen = str(root / "bin/cherri"), [], 0
    for pid in buffer[:used // ctypes.sizeof(ctypes.c_int)]:
        if pid <= 0 or pid == os.getpid():
            continue
        seen += 1
        path = ctypes.create_string_buffer(4096)
        if library.proc_pidpath(pid, path, len(path)) <= 0:
            unknown.append(pid)
            continue
        if os.fsdecode(path.value) == target:
            raise ValueError("Original Pure binary is owned by PID " + str(pid))
    return {"listedPIDs": seen, "unreadablePIDs": unknown, "knownCompetingProducer": False,
            "ownershipBasis": "fresh Asana/Heartbeat/GitHub/server coordinated lease"}



def run(producer, output, phase, selected=None):
    root = producer.absolute()
    if root != root.resolve(strict=True) or root.stat().st_uid != os.getuid():
        raise ValueError("Require the ordinary owned producer directory")
    if platform.system() != "Darwin" or platform.machine() != "arm64":
        raise ValueError("This qualified producer is macOS arm64")
    output = output.absolute()
    if output.parent != output.parent.resolve(strict=True) or output.parent.stat().st_uid != os.getuid():
        raise ValueError("Require an ordinary owned output parent")
    if output.exists() or output.is_symlink():
        raise ValueError("Output must be a fresh directory")
    here = Path(__file__).resolve().parent
    manifest = common.regular_bytes(here / "fixtures/cases.json")
    cases = json.loads(manifest)[phase]
    selected = list(cases) if selected is None else selected
    if not selected or selected != [n for n in cases if n in selected]:
        raise ValueError("Select unique known cases in manifest order")
    before = producer_state(root)
    names = ["fixtures/cases.json"] + ["fixtures/" + n + ".cherri" for n in selected]
    if phase != "baseline":
        names += ["reading_publishing.cherri"]
    inputs = {n: common.regular_bytes(here / n) for n in names}
    driver = common.regular_bytes(Path(__file__))
    shared = common.regular_bytes(SHARED_PATH)
    with (output.parent / ".pure-reading-publishing-compile.lock").open("a+") as lock:
        fcntl.flock(lock.fileno(), fcntl.LOCK_EX | fcntl.LOCK_NB)
        census = no_competing_binary(root)
        output.mkdir(mode=0o700)
        (output / "fixtures").mkdir()
        originals = output / "originals"
        originals.mkdir()
        for n, data in inputs.items():
            (output / n).write_bytes(data)
        (originals / "driver.original.py").write_bytes(driver)
        (originals / "shared-runner.original.py").write_bytes(shared)
        (originals / "build-receipt.original.json").write_bytes(common.regular_bytes(root / "build-receipt.json"))
        started = datetime.datetime.now(datetime.timezone.utc).isoformat()
        rows, error = [], None
        try:
            for name in selected:
                census = no_competing_binary(root)
                source = output / "fixtures" / (name + ".cherri")
                command = [str(root / "bin/cherri"), str(source), "--no-ansi", "--skip-sign"]
                began = time.monotonic()
                code, stdout, stderr, timed_out = common.capture_command(command, source.parent)
                (originals / (name + ".stdout.original")).write_bytes(stdout)
                (originals / (name + ".stderr.original")).write_bytes(stderr)
                row = {"name": name, "command": command, "cwd": str(source.parent),
                       "exitCode": code, "expectedExitCode": cases[name], "timedOut": timed_out,
                       "processCensus": census,
                       "seconds": time.monotonic() - began, "sourceSHA256": common.sha(source.read_bytes()),
                       "stdoutSHA256": common.sha(stdout), "stderrSHA256": common.sha(stderr)}
                artifact = source.with_name(name + "_unsigned.shortcut")
                if artifact.exists():
                    data = common.regular_bytes(artifact)
                    row.update(unsignedSHA256=common.sha(data), unsignedBytes=len(data))
                rows.append(row)
                if timed_out or code != cases[name]:
                    raise ValueError("Unexpected original compiler result: " + name)
                if code == 0 and "unsignedSHA256" not in row:
                    raise ValueError("Successful original compiler produced no case-owned artifact: " + name)
                if code != 0 and artifact.exists():
                    raise ValueError("Rejected original compiler left a case-owned artifact: " + name)
                known = {r["name"] + "_unsigned.shortcut" for r in rows if "unsignedSHA256" in r}
                if {p.name for p in source.parent.glob("*_unsigned.shortcut")} != known:
                    raise ValueError("Original compiler output escaped case-owned filenames: " + name)
        except Exception as failure:
            error = type(failure).__name__ + ": " + str(failure)
        after, postflight_error = None, None
        try:
            after = producer_state(root)
            unchanged = before == after and driver == common.regular_bytes(Path(__file__)) and shared == common.regular_bytes(SHARED_PATH)
            unchanged = unchanged and all(common.regular_bytes(here / n) == data and common.regular_bytes(output / n) == data for n, data in inputs.items())
        except Exception as failure:
            unchanged = False
            postflight_error = type(failure).__name__ + ": " + str(failure)
        record = {"schema": "pure-reading-publishing-original-compile/1", "phase": phase,
                  "status": "EXECUTED_NEW_ORIGINAL_PURE_BATCH" if error is None and unchanged else "FAIL",
                  "startedUTC": started, "finishedUTC": datetime.datetime.now(datetime.timezone.utc).isoformat(),
                  "host": platform.node(), "platform": platform.platform(), "uid": os.getuid(),
                  "producerBefore": before, "producerAfter": after, "inputsUnchanged": unchanged,
                  "inputsSHA256": {n: common.sha(data) for n, data in inputs.items()},
                  "driverSHA256": common.sha(driver), "sharedRunnerSHA256": common.sha(shared),
                  "selectedCases": selected, "completeExpectedBatch": selected == list(cases),
                  "steps": rows, "error": error, "postflightError": postflight_error,
                  "compilerBuildsInBatch": 0, "signingCalls": 0, "nativeExecutions": 0,
                  "historicalProducerAcceptanceInherited": False, "wireComparisonPassed": False}
        receipt = originals / "result.original.json"
        receipt.write_text(json.dumps(record, indent=2, sort_keys=True) + "\n")
        print(json.dumps({"status": record["status"], "phase": phase, "steps": len(rows),
                          "receiptSHA256": common.sha(receipt.read_bytes()),
                          "inputsUnchanged": unchanged, "error": error, "nativeRuntimeCredit": False}))
        return 0 if error is None and unchanged else 1


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--producer", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--phase", choices=["baseline", "candidate"], required=True)
    parser.add_argument("--cases", nargs="+")
    args = parser.parse_args()
    return run(args.producer, args.output, args.phase, args.cases)


if __name__ == "__main__":
    raise SystemExit(main())
