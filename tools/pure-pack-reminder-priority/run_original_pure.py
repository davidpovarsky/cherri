#!/usr/bin/env python3
"""Qualify eight literal Reminder Priority fixtures using the separately proven original Pure build.

All producer paths are explicit. The pinned process helper is reused read-only;
this script never builds a compiler, installs a service, signs or runs Shortcuts.
"""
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
UPSTREAM = ("bcc0095754e2cc0baaeb4d93dae172b8153b4716",
            "4fe9fbc8c742aaf01d6ec8193d9be708fb1de7b5",
            "https://github.com/electrikmilk/cherri.git")
SERVICE_SHA = "f14022765a0ee23f98c98da66bad0717c466fe607ad4ae016275fd47cda3256a"
BUILD_SHA = "98573d54cc3d17739062d77e24c8cebf4400fc2c0dc00d2815971644c50460c3"
BINARY_SHA = "a3a3a3a3e814f0e1b24761bf5e95e597b477bbeb274b1c29c415ad6e55be8f09"
CASES = {"acceptance":0, "original-baseline":0, "original-missing-action":1,
         "reject-unknown-priority":1, "reject-number-priority":1,
         "reject-boolean-priority":1, "dynamic-priority":0, "nil-priority":0}
FILES = {"README.md", "manifest.json", "qualification.json", "reminder_priority_setter.cherri",
         "verify_reminder_priority.py", "test_reminder_priority.py", "run_original_pure.py",
         *[f"fixtures/{name}.cherri" for name in CASES]}
DEPENDENCIES = ["tools/pure-pack-setters/verify_title_setters.py",
                *["docs/apple-runtime/macos-27/" + name for name in
                  ("apple-runtime-snapshot.json", "parameter-encodings.json", "encoding-table.json", "encoding-roundtrips.json", "toolkit-registry.json")]]


def record(path):
    assert path.is_file() and not path.is_symlink(), str(path)
    before = path.stat()
    data = path.read_bytes()
    after = path.stat()
    assert (before.st_dev, before.st_ino, before.st_mtime_ns, before.st_size) == (
        after.st_dev, after.st_ino, after.st_mtime_ns, after.st_size)
    return {"bytes":len(data), "sha256":hashlib.sha256(data).hexdigest()}


def snapshot(directory):
    values = {}
    for path in sorted(directory.rglob("*")):
        assert not path.is_symlink(), str(path)
        if path.is_file():
            values[path.relative_to(directory).as_posix()] = record(path)
    return values


def component_inputs():
    own = snapshot(HERE)
    assert set(own) == FILES, sorted(set(own) ^ FILES)
    values = {"tools/pure-pack-reminder-priority/" + path: value for path, value in own.items()}
    values.update({path:record(ROOT / path) for path in DEPENDENCIES})
    assert len(values) == 21
    return values


def refuse_competing_binary(binary):
    conflicts = []
    for process in Path("/proc").iterdir():
        if not process.name.isdigit() or int(process.name) == os.getpid():
            continue
        try:
            if process.joinpath("exe").resolve(strict=True) == binary:
                conflicts.append(int(process.name))
        except (FileNotFoundError, PermissionError, ProcessLookupError):
            pass
    assert not conflicts, conflicts


def write_json(path, value):
    with path.open("x") as stream:
        json.dump(value, stream, indent=2, ensure_ascii=False)
        stream.write("\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--checkout", required=True, type=Path)
    parser.add_argument("--binary", required=True, type=Path)
    parser.add_argument("--build-receipt", required=True, type=Path)
    parser.add_argument("--process-helper", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    out = args.output.absolute()
    out.mkdir(mode=0o700)
    compile_result = {"schema":"pure-reminder-priority-original-compile/1", "status":"FAIL",
                      "startedUTC":datetime.datetime.now(datetime.timezone.utc).isoformat(),
                      "driverSHA256":record(Path(__file__))["sha256"], "serviceSHA256":SERVICE_SHA,
                      "buildReceiptSHA256":BUILD_SHA, "binarySHA256":BINARY_SHA,
                      "sourceCommit":UPSTREAM[0], "sourceTree":UPSTREAM[1],
                      "architecture":platform.machine(), "uid":os.getuid(), "gid":os.getgid(),
                      "selectedCases":list(CASES), "expectedExitCodes":CASES, "steps":[],
                      "fixtureCalls":0, "compilerBuilds":0, "signingCalls":0, "nativeExecutions":0,
                      "oracleAccess":False, "historicalARM64ProducerCredit":False, "wireComparisonPassed":False}
    service = None
    inputs = source_map = binary_identity = copied = None
    checkout, binary = args.checkout.absolute(), args.binary.absolute()

    def postflight():
        assert service is not None and inputs is not None and source_map is not None
        compile_result["sourceAfter"] = service.verify_checkout(checkout, UPSTREAM)
        compile_result["sourceSHA256After"] = {path:record(checkout / path)["sha256"] for path in source_map}
        compile_result["inputsAfter"] = component_inputs()
        compile_result["binaryAfter"] = record(binary)
        assert compile_result["sourceAfter"] == compile_result["sourceBefore"] == 112
        assert compile_result["sourceSHA256After"] == source_map
        assert compile_result["inputsAfter"] == inputs
        assert compile_result["binaryAfter"]["sha256"] == BINARY_SHA
        assert (binary.stat().st_dev, binary.stat().st_ino) == binary_identity
        assert record(args.process_helper)["sha256"] == SERVICE_SHA
        assert record(args.build_receipt)["sha256"] == BUILD_SHA
        assert record(Path(__file__))["sha256"] == compile_result["driverSHA256"]
        if copied is not None:
            assert all((out / name).read_bytes() == data for name, data in copied.items())
        compile_result["allInputsUnchanged"] = True

    try:
        assert platform.machine() == "x86_64" and sys.platform == "linux"
        assert record(args.process_helper)["sha256"] == SERVICE_SHA
        assert record(args.build_receipt)["sha256"] == BUILD_SHA
        build = json.loads(args.build_receipt.read_text())
        assert build["status"] == "BUILT_ORIGINAL_SOURCE_DISTINCT_AMD64_PRODUCER"
        assert build["binarySHA256"] == BINARY_SHA and build["compilerBuilds"] == 1
        assert build["fixtureCalls"] == 0 and build["sourceBytesUnchanged"] is True
        assert build["sourceCommit"] == UPSTREAM[0] and build["sourceTree"] == UPSTREAM[1]
        assert build["goVersion"] == "go version go1.24.13 linux/amd64"
        spec = importlib.util.spec_from_file_location("reminder_priority_owned_process", args.process_helper)
        service = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(service)
        compile_result["sourceBefore"] = service.verify_checkout(checkout, UPSTREAM)
        assert compile_result["sourceBefore"] == build["sourceBefore"] == build["sourceAfter"] == 112
        source_map = {path:record(checkout / path)["sha256"] for path in build["sourceSHA256"]}
        assert len(source_map) == 112 and source_map == build["sourceSHA256"]
        compile_result["sourceSHA256Before"] = source_map
        inputs = component_inputs()
        compile_result["inputsBefore"] = inputs
        manifest = json.loads((HERE / "manifest.json").read_text())
        assert record(binary)["sha256"] == BINARY_SHA
        binary_identity = (binary.stat().st_dev, binary.stat().st_ino)
        refuse_competing_binary(binary)
        free = shutil.disk_usage(out).free
        available = int(next(line.split()[1] for line in Path("/proc/meminfo").read_text().splitlines()
                             if line.startswith("MemAvailable:"))) * 1024
        assert free >= 128 * 1024 * 1024 and available >= 512 * 1024 * 1024
        compile_result.update(admissionFreeBytes=free, admissionAvailableMemoryBytes=available)
        (out / "fixtures").mkdir()
        copied = {"reminder_priority_setter.cherri":(HERE / "reminder_priority_setter.cherri").read_bytes()}
        copied.update({f"fixtures/{name}.cherri":(HERE / f"fixtures/{name}.cherri").read_bytes() for name in CASES})
        for name, data in copied.items():
            with (out / name).open("xb") as stream:
                stream.write(data)
        compile_result["copiedInputs"] = {name:record(out / name) for name in copied}
        for name, expected_exit in CASES.items():
            refuse_competing_binary(binary)
            assert record(binary)["sha256"] == BINARY_SHA
            source, step_dir = out / f"fixtures/{name}.cherri", out / name
            step_dir.mkdir()
            compile_result["fixtureCalls"] += 1
            process = service.execute([str(binary), str(source), "--no-ansi", "--skip-sign"],
                                      source.parent, step_dir, timeout=30)
            row = {"name":name, "expectedExitCode":expected_exit, "process":process,
                   "source":record(source), "stdout":record(step_dir / "stdout.original.bin"),
                   "stderr":record(step_dir / "stderr.original.bin")}
            artifact = source.with_name(name + "_unsigned.shortcut")
            if artifact.exists():
                row["unsignedArtifact"] = record(artifact)
            compile_result["steps"].append(row)
            assert process["exitCode"] == expected_exit and not process["timedOut"] and not process["cancelled"]
            assert process["cleanup"]["groupGone"]
            assert source.read_bytes() == copied[f"fixtures/{name}.cherri"]
            assert artifact.exists() is (expected_exit == 0)
        compile_result["status"] = "EXECUTED_ORIGINAL_SOURCE_AMD64_EIGHT_CASES"
    except BaseException as error:
        compile_result["error"] = {"type":type(error).__name__, "message":str(error)}
    finally:
        try:
            postflight()
        except BaseException as error:
            compile_result["postflightError"] = {"type":type(error).__name__, "message":str(error)}
            compile_result["status"] = "FAIL"
        compile_result["finishedUTC"] = datetime.datetime.now(datetime.timezone.utc).isoformat()
        write_json(out / "compile.original.json", compile_result)

    final = {"schema":"pure-reminder-priority-qualification/1", "status":"FAIL",
             "compileReceipt":record(out / "compile.original.json"), "fixtureCalls":compile_result["fixtureCalls"],
             "nativeRuntimeCredit":False, "signingCalls":0, "compilerBuilds":0}
    if compile_result["status"] == "EXECUTED_ORIGINAL_SOURCE_AMD64_EIGHT_CASES":
        original_outputs = None
        try:
            original_outputs = snapshot(out)
            final["originalOutputsBeforeTests"] = original_outputs
            test_dir = out / "component-tests"
            test_dir.mkdir()
            process = service.execute([sys.executable, "-I", "-B", str(HERE / "test_reminder_priority.py"),
                                       "--originals", str(out)], HERE, test_dir, timeout=30)
            final["testProcess"] = process
            final["testStdout"] = record(test_dir / "stdout.original.bin")
            final["testStderr"] = record(test_dir / "stderr.original.bin")
            assert process["exitCode"] == 0 and not process["timedOut"] and not process["cancelled"]
            assert process["cleanup"]["groupGone"]
            report = json.loads((test_dir / "stdout.original.bin").read_text())
            final["testReport"] = report
            assert report["status"] == "PASS" and report["tests"] == 12
            assert report["failures"] == report["errors"] == report["skips"] == 0
            assert report["testIDs"] == manifest["componentTestIDs"]
            assert report["inputMode"] == "ORIGINAL_PURE_ARTIFACT"
            final["status"] = "PASS_ORIGINAL_PURE_REMINDER_PRIORITY_COMPONENT"
        except BaseException as error:
            final["error"] = {"type":type(error).__name__, "message":str(error)}
        finally:
            try:
                postflight()
                final["producerSourceAfterTests"] = compile_result["sourceSHA256After"]
                final["producerBinaryAfterTests"] = compile_result["binaryAfter"]
                final["inputsAfterTests"] = component_inputs()
                assert final["inputsAfterTests"] == inputs
                assert original_outputs is not None
                final["originalOutputsAfterTests"] = {name:value for name,value in snapshot(out).items()
                                                       if not name.startswith("component-tests/")}
                assert final["originalOutputsAfterTests"] == original_outputs
            except BaseException as error:
                final["postflightError"] = {"type":type(error).__name__, "message":str(error)}
                final["status"] = "FAIL"
    else:
        final["error"] = {"type":"CompileQualificationFailed", "message":"See unchanged compile.original.json"}
    final["finishedUTC"] = datetime.datetime.now(datetime.timezone.utc).isoformat()
    write_json(out / "result.original.json", final)
    print(json.dumps({"status":final["status"], "fixtureCalls":final["fixtureCalls"],
                      "tests":final.get("testReport", {}).get("tests", 0),
                      "receiptSHA256":record(out / "result.original.json")["sha256"],
                      "error":final.get("error"), "nativeRuntimeCredit":False}))
    return 0 if final["status"] == "PASS_ORIGINAL_PURE_REMINDER_PRIORITY_COMPONENT" else 1


if __name__ == "__main__":
    raise SystemExit(main())
