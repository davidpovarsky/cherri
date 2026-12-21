#!/usr/bin/env python3
"""One three-fixture integration batch using the previously built original Pure.

Reuse the frozen process helper and component runner's custody/admission
utilities. No compiler build, service installation, signing or native execution.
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
import shutil
import sys

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
sys.path.insert(0, str(HERE))
from assemble_pack import assemble, package_files, verify_package

COMMON = ROOT / "tools/pure-pack-reminder-priority/run_original_pure.py"
COMMON_SHA = "b3906b69a38a787b822abcaab808d5f863fb7c18bfb5e84204b469a9a4f7f85f"
CASES = ("mixed", "original-baseline", "dynamic-priority")


def load_exact(path, digest, name):
    data = path.read_bytes()
    if path.is_symlink() or hashlib.sha256(data).hexdigest() != digest:
        raise ValueError("Frozen dependency changed: " + str(path))
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    exec(compile(data, str(path), "exec"), module.__dict__)
    return module


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ["checkout", "binary", "build-receipt", "process-helper", "base-pack", "components-root", "output"]:
        parser.add_argument("--" + name, type=Path, required=True)
    args = parser.parse_args()
    common = load_exact(COMMON, COMMON_SHA, "pure_integration_existing_admission")
    record, snapshot = common.record, common.snapshot
    out = args.output.absolute()
    out.mkdir(mode=0o700)
    receipt = {"schema": "pure-pack-original-integration/1", "status": "FAIL",
               "startedUTC": datetime.datetime.now(datetime.timezone.utc).isoformat(),
               "sourceCommit": common.UPSTREAM[0], "sourceTree": common.UPSTREAM[1],
               "binarySHA256": common.BINARY_SHA, "buildReceiptSHA256": common.BUILD_SHA,
               "processHelperSHA256": common.SERVICE_SHA, "admissionHelperSHA256": COMMON_SHA,
               "architecture": platform.machine(), "uid": os.getuid(), "gid": os.getgid(),
               "selectedCases": list(CASES), "steps": [], "fixtureCalls": 0,
               "compilerBuilds": 0, "signingCalls": 0, "nativeExecutions": 0,
               "nativeRuntimeCredit": False, "wireComparisonPassed": False}
    service = None
    pins = None

    def input_snapshot():
        return {"own": snapshot(HERE), "components": snapshot(args.components_root),
                "basePack": snapshot(args.base_pack), "admissionHelper": record(COMMON),
                "nativeEncodingTable": record(ROOT / "docs/apple-runtime/macos-27/encoding-table.json")}

    def postflight():
        assert pins is not None and service is not None
        assert service.verify_checkout(args.checkout, common.UPSTREAM) == 112
        source_after = {name: record(args.checkout / name)["sha256"] for name in receipt["sourceSHA256Before"]}
        receipt["sourceSHA256After"] = source_after
        receipt["inputsAfter"] = input_snapshot()
        receipt["binaryAfter"] = record(args.binary)
        assert source_after == receipt["sourceSHA256Before"]
        assert receipt["inputsAfter"] == pins
        assert receipt["binaryAfter"]["sha256"] == common.BINARY_SHA
        assert record(args.process_helper)["sha256"] == common.SERVICE_SHA
        assert record(args.build_receipt)["sha256"] == common.BUILD_SHA
        if "packageBefore" in receipt:
            receipt["packageAfter"] = snapshot(out / "package")
            assert receipt["packageBefore"] == receipt["packageAfter"]
        if "stageInputs" in receipt:
            assert all(record(out / "stage" / name) == value for name, value in receipt["stageInputs"].items())
        receipt["allInputsUnchanged"] = True

    try:
        assert sys.platform == "linux" and platform.machine() == "x86_64"
        assert record(args.binary)["sha256"] == common.BINARY_SHA
        assert record(args.build_receipt)["sha256"] == common.BUILD_SHA
        build = json.loads(args.build_receipt.read_text())
        assert build["status"] == "BUILT_ORIGINAL_SOURCE_DISTINCT_AMD64_PRODUCER"
        assert build["binarySHA256"] == common.BINARY_SHA and build["compilerBuilds"] == 1
        assert build["sourceCommit"] == common.UPSTREAM[0] and build["sourceTree"] == common.UPSTREAM[1]
        assert build["fixtureCalls"] == 0 and build["sourceBytesUnchanged"] is True
        assert build["goVersion"] == "go version go1.24.13 linux/amd64"
        service = load_exact(args.process_helper, common.SERVICE_SHA, "pure_integration_owned_process")
        assert service.verify_checkout(args.checkout, common.UPSTREAM) == 112
        source = {name: record(args.checkout / name)["sha256"] for name in build["sourceSHA256"]}
        assert len(source) == 112 and source == build["sourceSHA256"]
        receipt["sourceSHA256Before"] = source
        pins = input_snapshot()
        receipt["inputsBefore"] = pins
        free = shutil.disk_usage(out).free
        available = int(next(line.split()[1] for line in Path("/proc/meminfo").read_text().splitlines()
                             if line.startswith("MemAvailable:"))) * 1024
        assert free >= 128 * 1024 * 1024 and available >= 512 * 1024 * 1024
        common.refuse_competing_binary(args.binary.resolve())
        receipt.update(admissionFreeBytes=free, admissionAvailableMemoryBytes=available)
        receipt["assembly"] = assemble(args.base_pack, out / "package", [args.components_root], out / "package.tar.gz")
        receipt["repeatAssembly"] = assemble(args.base_pack, out / "package-repeat", [args.components_root], out / "package-repeat.tar.gz")
        assert (out / "package.tar.gz").read_bytes() == (out / "package-repeat.tar.gz").read_bytes()
        receipt["packageBefore"] = snapshot(out / "package")
        # Pure resolves nested includes relative to the entry source directory.
        # Stage an unchanged package copy beside the unchanged fixture entries.
        # The canonical assembled package is never used as compiler workspace.
        shutil.copytree(out / "package", out / "stage")
        for name in CASES:
            data = (HERE / "fixtures" / (name + ".cherri")).read_bytes()
            with (out / "stage" / (name + ".cherri")).open("xb") as stream:
                stream.write(data)
        receipt["stageInputs"] = snapshot(out / "stage")
        for name in CASES:
            common.refuse_competing_binary(args.binary.resolve())
            assert record(args.binary)["sha256"] == common.BINARY_SHA
            source_path = out / "stage" / (name + ".cherri")
            step = out / "processes" / name
            step.mkdir(parents=True)
            receipt["fixtureCalls"] += 1
            process = service.execute([str(args.binary), str(source_path), "--no-ansi", "--skip-sign"],
                                      source_path.parent, step, timeout=30)
            row = {"name": name, "expectedExitCode": 0, "process": process, "source": record(source_path),
                   "stdout": record(step / "stdout.original.bin"), "stderr": record(step / "stderr.original.bin")}
            artifact = source_path.with_name(name + "_unsigned.shortcut")
            if artifact.exists():
                row["unsignedArtifact"] = record(artifact)
            receipt["steps"].append(row)
            assert process["exitCode"] == 0 and not process["timedOut"] and not process["cancelled"]
            assert process["cleanup"]["groupGone"] and process["cleanup"]["signals"] == []
            assert artifact.exists()
        receipt["status"] = "EXECUTED_ORIGINAL_PURE_THREE_INTEGRATION_FIXTURES"
    except BaseException as error:
        receipt["error"] = {"type": type(error).__name__, "message": str(error)}
    finally:
        try:
            postflight()
        except BaseException as error:
            receipt["postflightError"] = {"type": type(error).__name__, "message": str(error)}
            receipt["status"] = "FAIL"
        receipt["finishedUTC"] = datetime.datetime.now(datetime.timezone.utc).isoformat()
        common.write_json(out / "compile.original.json", receipt)

    final = {"schema": "pure-pack-integration-qualification/1", "status": "FAIL",
             "compileReceipt": record(out / "compile.original.json"), "fixtureCalls": receipt["fixtureCalls"],
             "compilerBuilds": 0, "signingCalls": 0, "nativeRuntimeCredit": False}
    if receipt["status"] == "EXECUTED_ORIGINAL_PURE_THREE_INTEGRATION_FIXTURES":
        originals = snapshot(out)
        final["originalOutputsBeforeTests"] = originals
        try:
            test_dir = out / "component-tests"
            test_dir.mkdir()
            process = service.execute([sys.executable, "-I", "-B", str(HERE / "test_integration.py"),
                                       "--originals", str(out)], HERE, test_dir, timeout=45)
            final["testProcess"] = process
            final["testStdout"] = record(test_dir / "stdout.original.bin")
            final["testStderr"] = record(test_dir / "stderr.original.bin")
            assert process["exitCode"] == 0 and not process["timedOut"] and not process["cancelled"]
            assert process["cleanup"]["groupGone"] and process["cleanup"]["signals"] == []
            report = json.loads((test_dir / "stdout.original.bin").read_text())
            final["testReport"] = report
            assert report["status"] == "PASS" and report["tests"] == 22
            assert report["failures"] == report["errors"] == report["skips"] == 0
            final["status"] = "PASS_ORIGINAL_PURE_COMPOSED_PACKAGE"
        except BaseException as error:
            final["error"] = {"type": type(error).__name__, "message": str(error)}
        finally:
            try:
                postflight()
                after = {name: value for name, value in snapshot(out).items() if not name.startswith("component-tests/")}
                final["originalOutputsAfterTests"] = after
                assert after == originals
                final["allInputsUnchanged"] = True
            except BaseException as error:
                final["postflightError"] = {"type": type(error).__name__, "message": str(error)}
                final["status"] = "FAIL"
    final["finishedUTC"] = datetime.datetime.now(datetime.timezone.utc).isoformat()
    common.write_json(out / "result.original.json", final)
    print(json.dumps({"status": final["status"], "fixtureCalls": final["fixtureCalls"],
                      "tests": final.get("testReport", {}).get("tests", 0),
                      "receiptSHA256": record(out / "result.original.json")["sha256"],
                      "error": final.get("error"), "nativeRuntimeCredit": False}, sort_keys=True))
    return 0 if final["status"] == "PASS_ORIGINAL_PURE_COMPOSED_PACKAGE" else 1


if __name__ == "__main__":
    raise SystemExit(main())
