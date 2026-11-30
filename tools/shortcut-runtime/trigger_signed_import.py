#!/usr/bin/env python3
"""Synthetic trigger import through the existing strict Shortcuts XCTest observer."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import uuid
sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "shortcuts-simulator-qa"))
from run_differential_batch import atomic_json, command, wait_file, load_json
from shortcut_library_identity import context, strict_json, observe, admit_absence, bind_new_record

def main():
    p = argparse.ArgumentParser()
    for key in ("signed", "unsigned", "context", "device-data-path", "name", "simulator", "harness", "derived", "output"):
        p.add_argument("--" + key, required=True)
    p.add_argument("--native-probe-config")
    args = p.parse_args()
    signed = Path(args.signed).resolve()
    data = signed.read_bytes()
    if data[:4] != b"AEA1":
        raise ValueError("Expected signed AEA1 artifact")
    expected = context(strict_json(Path(args.context).resolve().read_bytes()))
    if expected["expectedName"] != args.name or expected["deviceUdid"] != args.simulator:
        raise ValueError("Import arguments do not match the bound native context")
    out = Path(args.output).resolve()
    out.mkdir(parents=True, exist_ok=False)
    atomic_json(out / "intent.json", {
        "schema": "cherri-trigger-native-import/1",
        "shortcutName": args.name,
        "simulator": args.simulator,
        "signedSHA256": hashlib.sha256(data).hexdigest(),
        "signedBytes": len(data),
        "source": str(signed),
        "context": expected,
        "requiresAbsentLibraryRecord": True,
        "nativeRuntimeInvoked": False,
        "eventInputVerified": False
    })
    cli = ["xcodebuild", "test-without-building", "-project",
           str(Path(args.harness) / "CherriSimulatorQA.xcodeproj"),
           "-scheme", "CherriSimulatorQAReceiver",
           "-destination", "platform=iOS Simulator,id=" + args.simulator,
           "-derivedDataPath", args.derived, "-parallel-testing-enabled", "NO",
           "-only-testing:CherriSimulatorQAUITests/CherriDifferentialBatchUITests/testDifferentialImportsAndRuntimeConsent",
           "-resultBundlePath", str(out / "Import.xcresult")]
    env = os.environ.copy()
    env["TEST_RUNNER_CHERRI_QA_DIFF_RUN_DIR"] = str(out)
    process = None
    result = {"status": "STARTED", "nativeRuntimeInvoked": False, "eventInputVerified": False}
    with (out / "xctest.log").open("w") as log:
        try:
            before = observe(args.device_data_path, expected, "before", args.unsigned,
                             args.signed, out / "library-before", native_probe_config=args.native_probe_config)
            atomic_json(out / "absence-admission.json", admit_absence(before, expected))
            process = subprocess.Popen(cli, stdout=log, stderr=subprocess.STDOUT,
                                       env=env, start_new_session=True)
            atomic_json(out / "process.json", {"pid": process.pid, "command": cli})
            wait_file(out / "ready.json", 120, process)
            import_id = expected["phaseId"]
            phase = {"id": import_id, "operation": "import", "shortcutName": args.name,
                     "requiresAbsentLibraryRecord": True}
            receipt = out / ("dispatch-" + import_id + ".json")
            command(["xcrun", "simctl", "openurl", args.simulator, signed.as_uri()], timeout=60,
                    on_started=lambda: atomic_json(out / "command.json", phase),
                    receipt_path=receipt)
            result["importReceipt"] = wait_file(out / ("ack-" + import_id + ".json"), 90, process)
            result["status"] = result["importReceipt"]["outcome"]
            after = observe(args.device_data_path, expected, "after", args.unsigned,
                            args.signed, out / "library-after", native_probe_config=args.native_probe_config)
            binding = bind_new_record(before, after, expected, load_json(receipt, {}))
            atomic_json(out / "new-library-record.json", binding)
            result["storedGraphBound"] = True
            result["nativeRecordUUID"] = binding["nativeRecord"]["workflowUUID"]
            if result["status"] == "IMPORTED":
                result["status"] = "IMPORTED_BOUND"
        except Exception as exc:
            result["status"] = "ERROR"
            result["error"] = str(exc)
        finally:
            if process is not None and process.poll() is None:
                finish_id = "finish-" + uuid.uuid4().hex
                atomic_json(out / "command.json", {"id": finish_id, "operation": "finish"})
                try:
                    process.wait(timeout=60)
                except subprocess.TimeoutExpired:
                    os.killpg(process.pid, signal.SIGTERM)
                    try:
                        process.wait(timeout=15)
                    except subprocess.TimeoutExpired:
                        os.killpg(process.pid, signal.SIGKILL)
                        process.wait()
            result["xctestExit"] = process.returncode if process is not None else None
            atomic_json(out / "result.json", result)
    print(json.dumps(result, indent=2))
    return 0 if result["status"] == "IMPORTED_BOUND" and result["xctestExit"] == 0 else 1

if __name__ == "__main__":
    raise SystemExit(main())
