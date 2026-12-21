#!/usr/bin/env python3
"""Qualify a repaired composed guard against unchanged original compiler artifacts.

The source batch is authenticated by its caller-supplied original result hash.
This continuation builds no compiler and invokes no compiler. It assembles a new
validator package, preserves exact original Plist bytes in a separate directory,
and records its new test process separately from the original failed process.
"""
from __future__ import annotations

import argparse
import datetime
import hashlib
import json
from pathlib import Path
import sys

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
from run_original_pure import COMMON, COMMON_SHA, CASES, load_exact
from assemble_pack import assemble, package_files


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ["originals", "process-helper", "base-pack", "components-root", "output"]:
        parser.add_argument("--" + name, required=True, type=Path)
    parser.add_argument("--original-result-sha256", required=True)
    args = parser.parse_args()
    common = load_exact(COMMON, COMMON_SHA, "pure_integration_existing_admission_recheck")
    record, snapshot = common.record, common.snapshot
    original, out = args.originals.absolute(), args.output.absolute()
    assert out != original and original not in out.parents
    out.mkdir(mode=0o700)
    result = {"schema": "pure-pack-existing-artifacts-qualification/1", "status": "FAIL",
              "startedUTC": datetime.datetime.now(datetime.timezone.utc).isoformat(),
              "fixtureCalls": 0, "compilerBuilds": 0, "signingCalls": 0,
              "nativeExecutions": 0, "nativeRuntimeCredit": False,
              "sourceResultSHA256": args.original_result_sha256,
              "sourceCompilerCallsReused": 3, "sourceFailedTestsNotOverwritten": True}
    originals_before = inputs = None

    def input_snapshot():
        return {"own": snapshot(HERE), "components": snapshot(args.components_root),
                "basePack": snapshot(args.base_pack), "admissionHelper": record(COMMON),
                "processHelper": record(args.process_helper),
                "nativeEncodingTable": record(HERE.parents[1] / "docs/apple-runtime/macos-27/encoding-table.json")}

    try:
        assert record(original / "result.original.json")["sha256"] == args.original_result_sha256
        previous = json.loads((original / "result.original.json").read_text())
        assert previous["schema"] == "pure-pack-integration-qualification/1"
        assert record(original / "compile.original.json") == previous["compileReceipt"]
        compiled = json.loads((original / "compile.original.json").read_text())
        assert compiled["status"] == "EXECUTED_ORIGINAL_PURE_THREE_INTEGRATION_FIXTURES"
        assert compiled["fixtureCalls"] == 3 and compiled["selectedCases"] == list(CASES)
        assert compiled["compilerBuilds"] == compiled["signingCalls"] == compiled["nativeExecutions"] == 0
        assert compiled["binarySHA256"] == common.BINARY_SHA
        assert compiled["sourceCommit"] == common.UPSTREAM[0] and compiled["sourceTree"] == common.UPSTREAM[1]
        assert compiled["allInputsUnchanged"] is True
        assert compiled["sourceSHA256Before"] == compiled["sourceSHA256After"]
        assert len(compiled["sourceSHA256Before"]) == 112
        assert compiled["inputsBefore"] == compiled["inputsAfter"]
        assert [row["name"] for row in compiled["steps"]] == list(CASES)
        originals_before = snapshot(original)
        inputs = input_snapshot()
        assert inputs["components"] == compiled["inputsBefore"]["components"]
        assert inputs["basePack"] == compiled["inputsBefore"]["basePack"]
        for name in CASES:
            assert inputs["own"]["fixtures/" + name + ".cherri"] == compiled["inputsBefore"]["own"]["fixtures/" + name + ".cherri"]
        result.update(originalsBefore=originals_before, inputsBefore=inputs,
                      sourceCompileReceipt=record(original / "compile.original.json"))
        service = load_exact(args.process_helper, common.SERVICE_SHA, "pure_pack_existing_artifact_process")
        result["assembly"] = assemble(args.base_pack, out / "package", [args.components_root], out / "package.tar.gz")
        result["repeatAssembly"] = assemble(args.base_pack, out / "package-repeat", [args.components_root], out / "package-repeat.tar.gz")
        assert (out / "package.tar.gz").read_bytes() == (out / "package-repeat.tar.gz").read_bytes()
        old_package, new_package = package_files(original / "package"), package_files(out / "package")
        assert set(old_package) == set(new_package)
        changed = sorted(name for name in old_package if old_package[name] != new_package[name])
        # This is the precise validator repair. Every compiled module, include,
        # original component guard and manifest remains byte-for-byte identical.
        assert changed == ["checksums.sha256", "package.json", "verify_workflow.py"]
        result["changedPackageFiles"] = changed
        result["allOriginalModuleIncludeAndComponentBytesUnchanged"] = True
        stage = out / "stage"
        stage.mkdir()
        result["copiedOriginalArtifacts"] = []
        for row in compiled["steps"]:
            name, process = row["name"], row["process"]
            assert process["exitCode"] == 0 and not process["timedOut"] and not process["cancelled"]
            assert process["cleanup"]["groupGone"] and process["cleanup"]["signals"] == []
            for stream in ["stdout", "stderr"]:
                assert record(original / "processes" / name / (stream + ".original.bin")) == row[stream]
            source_artifact = original / "stage" / (name + "_unsigned.shortcut")
            assert record(source_artifact) == row["unsignedArtifact"]
            data = source_artifact.read_bytes()
            assert {"bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()} == row["unsignedArtifact"]
            destination = stage / source_artifact.name
            with destination.open("xb") as stream:
                stream.write(data)
            assert destination.read_bytes() == data
            assert record(destination) == row["unsignedArtifact"]
            result["copiedOriginalArtifacts"].append({"case": name, "originalPath": str(source_artifact),
                                                     "original": row["unsignedArtifact"], "copy": record(destination)})
        # All pre-test package/archive/artifact bytes are retained. Mutating
        # negative controls run only on in-memory objects or temporary copies.
        before_tests = snapshot(out)
        result["candidateBeforeTests"] = before_tests
        test_dir = out / "component-tests"
        test_dir.mkdir()
        process = service.execute([sys.executable, "-I", "-B", str(HERE / "test_integration.py"),
                                   "--originals", str(out)], HERE, test_dir, timeout=45)
        result["testProcess"] = process
        result["testStdout"] = record(test_dir / "stdout.original.bin")
        result["testStderr"] = record(test_dir / "stderr.original.bin")
        report = json.loads((test_dir / "stdout.original.bin").read_text())
        result["testReport"] = report
        assert process["exitCode"] == 0 and not process["timedOut"] and not process["cancelled"]
        assert process["cleanup"]["groupGone"] and process["cleanup"]["signals"] == []
        assert report["status"] == "PASS" and report["tests"] == 22
        assert report["failures"] == report["errors"] == report["skips"] == 0
        after_tests = {name: value for name, value in snapshot(out).items() if not name.startswith("component-tests/")}
        result["candidateAfterTests"] = after_tests
        assert after_tests == before_tests
        result["status"] = "PASS_COMPOSED_GUARD_ON_UNCHANGED_ORIGINAL_ARTIFACTS"
    except BaseException as error:
        result["error"] = {"type": type(error).__name__, "message": str(error)}
    finally:
        try:
            assert originals_before is not None and inputs is not None
            result["originalsAfter"] = snapshot(original)
            result["inputsAfter"] = input_snapshot()
            assert result["originalsAfter"] == originals_before
            assert result["inputsAfter"] == inputs
            result["allOriginalsAndInputsUnchanged"] = True
        except BaseException as error:
            result["postflightError"] = {"type": type(error).__name__, "message": str(error)}
            result["status"] = "FAIL"
        result["finishedUTC"] = datetime.datetime.now(datetime.timezone.utc).isoformat()
        common.write_json(out / "result.original.json", result)
    print(json.dumps({"status": result["status"], "fixtureCalls": 0,
                      "sourceCompilerCallsReused": 3, "tests": result.get("testReport", {}).get("tests", 0),
                      "receiptSHA256": record(out / "result.original.json")["sha256"],
                      "error": result.get("error"), "nativeRuntimeCredit": False}, sort_keys=True))
    return 0 if result["status"] == "PASS_COMPOSED_GUARD_ON_UNCHANGED_ORIGINAL_ARTIFACTS" else 1


if __name__ == "__main__":
    raise SystemExit(main())
