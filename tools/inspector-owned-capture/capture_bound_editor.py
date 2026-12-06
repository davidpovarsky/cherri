#!/usr/bin/env python3
"""Build and collect one bound synthetic editor without importing or running it."""
import argparse
from contextlib import contextmanager
from datetime import datetime, timezone
import fcntl
import hashlib
import json
import math
import os
from pathlib import Path
import plistlib
import re
import sqlite3
import subprocess
import sys
import time
sys.dont_write_bytecode = True

from assemble_owned_editor_capture import (ROOT, ORIGINAL_SHA, ORIGINAL_FILE, PROJECT_PREFIX,
    assembled_unit, source_contract, prepare_project)
from capture_contract import (require, pin, verify_pin, read_json, original_json,
                              capture_environment, inspect_capture)
from capture_owned import no_symlink, run_process, admission
import observed_import_verification as stored

DEVICE = stored.DEVICE
FIXTURE = stored.NAME
WITNESS_ROOT = Path("/Users/m1/builds/cherri-next-inspector-observed-import-4343abda")
WITNESS_SOURCE = "90975676450ff71d22d52163d4c49850571208ed"
WITNESS_VERIFIER_SHA = "525d255aaf16eac6957d4151a3f50b24a230cff2d01c7f6d8eed47728edec23f"
OWNER_FILE = Path("/Users/m1/builds/cherri-next-inspector-capture-4343abda/runs/inspector-01/phase-device-01/owner-record.json")
OWNER_SHA = "02830645f67583e97644c5004b94120f30aeb22772e8c56a3b93be0befde184d"
TEST = "CherriSimulatorQAUITests/CherriSimulatorQAUITests/test90_OwnedBoundRecordEditorCapture"
AGENT = "agent-b677d952fe974b5cb14c8fc5bee2dfc7"
CONVERSATION = "conv-4343abda95674a4aa2f067e7634dc8af"
GIB = 1024 ** 3


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def utc():
    return datetime.now(timezone.utc).isoformat()


def strict_nonce(value):
    require(type(value) is str and re.fullmatch(r"owned-editor-[0-9a-f]{32}", value),
            "OWNED_CAPTURE_NONCE")
    return value


def owned_environment(directory, nonce, source, proof):
    strict_nonce(nonce)
    require(re.fullmatch(r"[0-9a-f]{40}", source) is not None, "OWNED_CAPTURE_SOURCE")
    directory = no_symlink(directory)
    proof_path = no_symlink(verify_pin(proof))
    require(proof_path.parent == directory and proof_path.name == "verification-packet.original.json",
            "OWNED_CAPTURE_PROOF_PATH")
    env = capture_environment(directory, nonce, source)
    env.update({
        "TEST_RUNNER_CHERRI_QA_MAX_EDITOR_PAGES": "16",
        "TEST_RUNNER_CHERRI_QA_OWNED_CAPTURE_SOURCE_COMMIT": source,
        "TEST_RUNNER_CHERRI_QA_OWNED_VERIFICATION_PATH": str(proof_path),
        "TEST_RUNNER_CHERRI_QA_OWNED_VERIFICATION_SHA256": proof["sha256"],
    })
    require(env["TEST_RUNNER_CHERRI_QA_EXPECT_SIGNED_IMPORT"] == "false"
            and env["TEST_RUNNER_CHERRI_QA_EXPECT_RUNTIME_RUN"] == "false"
            and env["TEST_RUNNER_CHERRI_QA_DEFER_RUNTIME_TO_PHASE4B"] == "true",
            "OWNED_CAPTURE_RUNTIME_DISABLED")
    return env


def build_arguments(project, derived, result):
    return ["xcodebuild", "build-for-testing", "-project", str(project / "CherriSimulatorQA.xcodeproj"),
        "-scheme", "CherriSimulatorQAReceiver", "-destination", "generic/platform=iOS Simulator",
        "-derivedDataPath", str(derived), "-jobs", "1", "-disableAutomaticPackageResolution",
        "CODE_SIGNING_ALLOWED=NO", "CODE_SIGNING_REQUIRED=NO",
        "CLANG_MODULE_CACHE_PATH=" + str(derived / "ModuleCache.noindex"),
        "SWIFT_MODULE_CACHE_PATH=" + str(derived / "ModuleCache.noindex"),
        "-resultBundlePath", str(result)]


def capture_arguments(spec, result):
    return ["xcodebuild", "test-without-building", "-xctestrun", str(spec),
        "-destination", "platform=iOS Simulator,id=" + DEVICE,
        "-parallel-testing-enabled", "NO",
        "-maximum-concurrent-test-simulator-destinations", "1",
        "-only-testing:" + TEST, "-resultBundlePath", str(result)]


def device_identity():
    require(sys.platform == "darwin", "OWNED_CAPTURE_MAC_REQUIRED")
    require(sha(no_symlink(OWNER_FILE).read_bytes()) == OWNER_SHA, "OWNED_DEVICE_OWNER_CHANGED")
    owner = read_json(OWNER_FILE)
    require(owner["udid"] == DEVICE and owner["sourceCommit"] == stored.HARNESS
            and owner["runId"] == "inspector-4343abda-mac1-01", "OWNED_DEVICE_OWNER_IDENTITY")
    path = no_symlink(Path("/Users/m1/Library/Developer/CoreSimulator/Devices") / DEVICE / "device.plist")
    value = plistlib.loads(path.read_bytes())
    require(value.get("UDID") == DEVICE and value.get("name") == owner["deviceName"]
            and value.get("runtime") == owner["runtimeId"]
            and value.get("deviceType") == owner["deviceTypeIdentifier"]
            and value.get("state") == 3 and value.get("isDeleted") is False, "OWNED_DEVICE_NOT_READY")
    return {"owner": pin(OWNER_FILE), "deviceUdid": DEVICE, "state": value["state"],
            "name": value["name"], "runtime": value["runtime"]}


@contextmanager
def owned_phase(root, directory, run_id, phase, capacity_path):
    root, directory = no_symlink(root), no_symlink(directory)
    strict_nonce(run_id)
    require(phase in ("build", "capture"), "OWNED_PHASE_KIND")
    require(not directory.exists() and directory.is_relative_to(root.parent / "evidence"),
            "OWNED_PHASE_CREATE_ONLY")
    contract = source_contract(root)
    capacity = read_json(no_symlink(capacity_path))
    require(capacity.get("foreignGrowthReserveBytes", 0) >= 4 * GIB
            and capacity.get("foreignMemoryReserveBytes", 0) >= 2 * GIB,
            "OWNED_PHASE_FOREIGN_BUDGET")
    own_disk = 2 * GIB if phase == "build" else GIB
    own_memory = 2 * GIB if phase == "build" else int(2.5 * GIB)
    require(capacity.get("ownRemainingDiskBytes", -1) >= own_disk
            and capacity.get("ownPeakMemoryBytes", -1) >= own_memory,
            "OWNED_PHASE_MINIMUM_BUDGET")
    lock_root = Path("/Users/m1/.local/state/mac-storage/locks")
    lock_root.mkdir(parents=True, exist_ok=True)
    handle = open(lock_root / (sha(str(root.parent.resolve()).encode())[:24] + ".workspace.lock"), "a+")
    locked, created = False, False
    lease_path, lease = None, None
    state = {"succeeded": False}
    receipt = {"schema": "cherri-owned-editor-phase-control/1", "status": "FAILED",
               "phase": phase, "sourceCommit": contract["sourceCommit"], "runId": run_id,
               "startedUTC": utc(), "workflowExecuted": False}
    try:
        fcntl.flock(handle, fcntl.LOCK_EX | fcntl.LOCK_NB)
        locked = True
        directory.mkdir(parents=True)
        created = True
        context = {"sourceCommit": contract["sourceCommit"], "runId": run_id,
                   "runRoot": str(directory), "host": subprocess.check_output(["/bin/hostname"]).decode().strip()}
        original_json(directory / "source-contract.original.json", contract)
        admitted = admission(context, phase, capacity_path)
        original_json(directory / "resource-admission.original.json", admitted)
        lease_path = Path("/Users/m1/.local/state/mac-storage/leases") / (
            "cherri-next-owned-editor-" + sha(str(directory).encode())[:16] + ".json")
        require(not lease_path.exists(), "OWNED_LEASE_CREATE_ONLY")
        lease = {"status": "running", "pid": os.getpid(), "owner": AGENT, "conversation": CONVERSATION,
                 "workspace": str(root.parent), "runRoot": str(directory), "phase": phase,
                 "sourceCommit": contract["sourceCommit"], "startedUTC": utc(),
                 "diskBudgetBytes": capacity["ownRemainingDiskBytes"],
                 "memoryBudgetBytes": capacity["ownPeakMemoryBytes"]}
        if phase == "capture":
            lease["deviceUDID"] = DEVICE
        lease_path.parent.mkdir(parents=True, exist_ok=True)
        original_json(lease_path, lease)
        yield contract, state
    except BaseException as error:
        receipt.update(errorType=type(error).__name__, error=str(error))
        raise
    finally:
        try:
            if created:
                all_pins = {**contract["originalQA"], **contract["inheritedOwned"], **contract["owned"]}
                changed = []
                for name, value in all_pins.items():
                    path = root / name
                    if (not path.is_file() or path.is_symlink()
                            or sha(path.read_bytes()) != value["sha256"]):
                        changed.append(name)
                unchanged = not changed
                original_json(directory / "source-after.original.json",
                              {"sourceUnchanged": unchanged, "changed": changed,
                               "sourceMembers": len(all_pins), "sourceCommit": contract["sourceCommit"]})
                succeeded = state["succeeded"] is True and unchanged
                receipt.update(status="COMPLETED" if succeeded else "FAILED",
                               sourceUnchanged=unchanged, completedUTC=utc())
                if lease is not None:
                    lease.update(status="finished" if succeeded else "failed", completedUTC=utc())
                    lease_path.write_text(json.dumps(lease, indent=2, sort_keys=True) + "\n")
                original_json(directory / "phase-control.original.json", receipt)
                require(unchanged, "OWNED_PHASE_SOURCE_DRIFT")
        finally:
            if locked:
                fcntl.flock(handle, fcntl.LOCK_UN)
            handle.close()


def build(root, directory, run_id, capacity_path):
    result = {"schema": "cherri-owned-editor-build/1", "status": "FAILED",
              "startedUTC": utc(), "uiExecuted": False, "workflowExecuted": False}
    with owned_phase(root, directory, run_id, "build", capacity_path) as (contract, outcome):
        try:
            assembly = prepare_project(root, directory / "assembly")
            project = Path(assembly["project"])
            run_process(["/opt/homebrew/bin/xcodegen", "generate", "--spec", str(project / "project.yml")],
                        directory, "xcodegen", 30, cwd=project)
            derived = directory / "DerivedData"
            process, _ = run_process(build_arguments(project, derived, directory / "Build.xcresult"),
                                     directory, "build", 180, cwd=project)
            products_root = derived / "Build/Products"
            specs = list(products_root.glob("*.xctestrun"))
            require(len(specs) == 1, "OWNED_XCTESTRUN_AMBIGUOUS")
            products = []
            for app in products_root.glob("*/*.app"):
                for path in sorted(app.rglob("*")):
                    if path.is_file() and not path.is_symlink():
                        products.append(pin(path))
            require(products, "OWNED_BUILD_PRODUCTS_MISSING")
            result.update(status="BUILD_PASS", sourceCommit=contract["sourceCommit"],
                          sourceContract=pin(directory / "source-contract.original.json"),
                          assembly=pin(directory / "assembly/assembly.original.json"),
                          xctestrun=pin(specs[0]), products=products,
                          process=pin(directory / "build.process.json"),
                          originalPrefixSHA256=ORIGINAL_SHA,
                          generatedUnitSHA256=assembly["composition"]["generatedUnitSHA256"],
                          originalQASourceChanged=False, newHarnessIdentity=True)
            outcome["succeeded"] = True
        except BaseException as error:
            result.update(errorType=type(error).__name__, error=str(error))
            raise
        finally:
            result["completedUTC"] = utc()
            original_json(directory / "build-receipt.original.json", result)
    return result


def validate_build_receipt(value, path, contract, root):
    path, root = no_symlink(path), no_symlink(root)
    directory = path.parent
    require(path.name == "build-receipt.original.json"
            and directory.is_relative_to(root.parent / "evidence"), "OWNED_BUILD_RECEIPT_SCOPE")
    require(type(value) is dict and value.get("schema") == "cherri-owned-editor-build/1"
            and value.get("status") == "BUILD_PASS"
            and value.get("sourceCommit") == contract["sourceCommit"]
            and value.get("originalPrefixSHA256") == ORIGINAL_SHA
            and value.get("originalQASourceChanged") is False
            and value.get("newHarnessIdentity") is True
            and value.get("uiExecuted") is False and value.get("workflowExecuted") is False,
            "OWNED_BUILD_BINDING")
    source_pin = value.get("sourceContract")
    require(no_symlink(verify_pin(source_pin)) == directory / "source-contract.original.json"
            and read_json(source_pin["path"]) == contract, "OWNED_BUILD_SOURCE_CONTRACT")
    assembly_path = no_symlink(verify_pin(value["assembly"]))
    require(assembly_path == directory / "assembly/assembly.original.json", "OWNED_ASSEMBLY_SCOPE")
    assembly = read_json(assembly_path)
    require(assembly.get("schema") == "cherri-owned-editor-harness-assembly/1"
            and assembly.get("source") == contract and assembly.get("newTest") == TEST
            and type(assembly.get("originalQAFileCount")) is int
            and assembly["originalQAFileCount"] == 409
            and assembly.get("originalRepositoryFilesChanged") is False
            and assembly.get("nativeBuildExecuted") is False
            and assembly.get("uiExecuted") is False, "OWNED_ASSEMBLY_BINDING")
    original = (root / ORIGINAL_FILE).read_bytes()
    extension = (root / "tools/inspector-owned-capture/owned_editor_capture_extension.swift").read_bytes()
    unit, composition = assembled_unit(original, extension, contract["sourceCommit"])
    require(assembly.get("composition") == composition
            and value.get("generatedUnitSHA256") == composition["generatedUnitSHA256"],
            "OWNED_ASSEMBLY_COMPOSITION")
    project = no_symlink(assembly.get("project", ""))
    require(project == directory / "assembly/XcodeProject", "OWNED_PROJECT_SCOPE")
    expected_files = {name.removeprefix(PROJECT_PREFIX): expected
                      for name, expected in contract["originalQA"].items()
                      if name.startswith(PROJECT_PREFIX)}
    generated = assembly.get("generatedFiles")
    require(type(generated) is dict and set(generated) == set(expected_files),
            "OWNED_GENERATED_INVENTORY")
    for name, expected in expected_files.items():
        actual = no_symlink(verify_pin(generated[name]))
        require(actual == project / name, "OWNED_GENERATED_PATH")
        data = unit if PROJECT_PREFIX + name == ORIGINAL_FILE else (root / (PROJECT_PREFIX + name)).read_bytes()
        require(actual.read_bytes() == data, "OWNED_GENERATED_SOURCE_CHANGED")
    derived = directory / "DerivedData"
    products_root = derived / "Build/Products"
    spec = no_symlink(verify_pin(value["xctestrun"]))
    require(spec.parent == products_root and spec.suffix == ".xctestrun", "OWNED_XCTESTRUN_SCOPE")
    products = value.get("products")
    require(type(products) is list and products, "OWNED_PRODUCTS_REQUIRED")
    actual_products = []
    for app in products_root.glob("*/*.app"):
        for actual in sorted(app.rglob("*")):
            if actual.is_file() and not actual.is_symlink():
                actual_products.append(pin(no_symlink(actual)))
    require(products == actual_products, "OWNED_PRODUCT_INVENTORY_CHANGED")
    for item in products:
        require(no_symlink(verify_pin(item)).is_relative_to(products_root), "OWNED_PRODUCT_SCOPE")
    process_path = no_symlink(verify_pin(value["process"]))
    require(process_path == directory / "build.process.json", "OWNED_BUILD_PROCESS_SCOPE")
    process = read_json(process_path)
    require(process.get("command") == build_arguments(project, derived, directory / "Build.xcresult")
            and type(process.get("exitCode")) is int and process["exitCode"] == 0
            and process.get("timedOut") is False and process.get("parentReaped") is True
            and type(process.get("timeoutSeconds")) is int and process["timeoutSeconds"] == 180,
            "OWNED_BUILD_PROCESS_BINDING")
    require(type(process.get("streams")) is list and len(process["streams"]) == 2,
            "OWNED_BUILD_STREAMS")
    for item in process["streams"]:
        require(no_symlink(verify_pin(item)).parent == directory, "OWNED_BUILD_STREAM_SCOPE")
    after = read_json(directory / "source-after.original.json")
    require(after.get("sourceCommit") == contract["sourceCommit"]
            and after.get("sourceUnchanged") is True and after.get("changed") == []
            and type(after.get("sourceMembers")) is int and after["sourceMembers"] == 427,
            "OWNED_BUILD_SOURCE_AFTER")
    return spec


def fresh_record(directory):
    device_identity()
    inputs = WITNESS_ROOT / "evidence/verification-source-inputs01"
    values, _ = stored.read_inputs(inputs)
    stored.retained_import(values)
    db = no_symlink(Path("/Users/m1/Library/Developer/CoreSimulator/Devices") /
                    DEVICE / "data/Library/Shortcuts/Shortcuts.sqlite")
    started = utc()
    deadline = time.monotonic() + 8
    connection = sqlite3.connect(db.as_uri() + "?mode=ro", uri=True, timeout=2)
    connection.row_factory = sqlite3.Row
    connection.set_progress_handler(lambda: int(time.monotonic() > deadline), 1000)
    records = []
    try:
        connection.execute("PRAGMA query_only=ON")
        require(connection.execute("PRAGMA query_only").fetchone()[0] == 1, "CURRENT_READ_NOT_QUERY_ONLY")
        connection.execute("BEGIN")
        rows = connection.execute(stored.library.QUERY, (FIXTURE,)).fetchall()
        require(len(rows) == 1, "CURRENT_PHYSICAL_RECORD_NOT_UNIQUE")
        expected = plistlib.loads(values["unsigned.shortcut"])["WFWorkflowActions"]
        for item in rows:
            columns = dict(item)
            actions_rows = connection.execute(
                "SELECT Z_PK,ZSHORTCUT,ZDATA FROM ZSHORTCUTACTIONS WHERE Z_PK=?",
                (columns["ZACTIONS"],)).fetchall()
            require(len(actions_rows) == 1, "CURRENT_ACTION_ROW_NOT_UNIQUE")
            action = actions_rows[0]
            blob = action["ZDATA"]
            require(type(blob) is bytes and 0 < len(blob) <= 4 * 1024 * 1024, "CURRENT_ACTION_BLOB_BOUNDS")
            path = directory / "current-stored-actions.original.plist"
            require(not path.exists(), "CURRENT_ACTION_BLOB_CREATE_ONLY")
            path.write_bytes(blob)
            actions = plistlib.loads(blob)
            records.append({
                "nativeColumns": columns, "actionRow": {"Z_PK": action["Z_PK"], "ZSHORTCUT": action["ZSHORTCUT"]},
                "originalActionBlob": pin(path), "storedType": type(actions).__name__,
                "storedCount": len(actions) if type(actions) is list else None,
                "originalTypedSHA": sha(stored.library.typed_tree(actions)),
                "originalTypedEqualsUnsigned": stored.library.typed_tree(actions) == stored.library.typed_tree(expected),
                "actionIdentifiers": stored.library.native_action_identifiers(actions) if type(actions) is list else [],
            })
        require(connection.total_changes == 0, "CURRENT_READ_WROTE_DATA")
    finally:
        connection.rollback()
        connection.close()
    require(time.monotonic() <= deadline, "CURRENT_READ_DEADLINE")
    result = {"schema": "cherri-owned-current-record-observation/1", "deviceUdid": DEVICE,
              "exactName": FIXTURE, "queryOnly": True, "sourceSQLWrites": 0,
              "readStartedUTC": started, "readCompletedUTC": utc(), "nativeRecordCount": len(records),
              "records": records, "workflowExecuted": False, "observedAppleAX": False,
              "query": stored.library.QUERY, "databaseDevice": db.stat().st_dev,
              "databaseInode": db.stat().st_ino}
    path = directory / "current-record.original.json"
    original_json(path, result)
    stored.fresh_record(result, values["stored.plist"], values["unsigned.shortcut"],
                        datetime.now(timezone.utc))
    return path


def qualify_current_packet(directory, ui, witness_phase):
    witness_phase = no_symlink(witness_phase)
    require(witness_phase.parent == WITNESS_ROOT / "evidence", "WITNESS_PHASE_SCOPE")
    phase = read_json(witness_phase / "receipt.json")
    require(phase.get("schema") == "cherri-owned-native-model-phase/1"
            and phase.get("sourceCommit") == WITNESS_SOURCE
            and phase.get("status") == "COPIED_NATIVE_GRAPH_VERIFIED"
            and type(phase.get("nativeInvocationCount")) is int and phase["nativeInvocationCount"] == 1
            and phase.get("sourceUnchanged") is True and phase.get("inputsUnchanged") is True
            and phase.get("workflowExecuted") is False and phase.get("observedAppleAX") is False,
            "ACTUAL_COPIED_NATIVE_GRAPH_REQUIRED")
    native_path = no_symlink(verify_pin(phase["nativeProcess"]))
    native = read_json(native_path)
    stdout_path = no_symlink(verify_pin(native["stdout"]))
    build = WITNESS_ROOT / "evidence/native-witness-build01/receipt.json"
    verifier = WITNESS_ROOT / "source/tools/inspector-owned-capture/observed_import_verification.py"
    require(sha(no_symlink(verifier).read_bytes()) == WITNESS_VERIFIER_SHA,
            "FROZEN_NATIVE_VERIFIER_CHANGED")
    require(subprocess.check_output(["git", "-C", str(WITNESS_ROOT / "source"),
                                     "rev-parse", "HEAD"]).decode().strip() == WITNESS_SOURCE,
            "FROZEN_NATIVE_SOURCE_CHANGED")
    current = fresh_record(directory)
    output = ui / "verification-packet.original.json"
    argv = [sys.executable, "-B", str(verifier), "--inputs",
            str(WITNESS_ROOT / "evidence/verification-source-inputs01"),
            "--out", str(output), "--native-output", str(stdout_path),
            "--native-process", str(native_path), "--native-build", str(build), "--current", str(current)]
    run_process(argv, directory, "verify-current-packet", 10, cwd=ROOT)
    return pin(output)


def validate_selection(value, *, stage, proof_sha):
    require(type(value) is dict and value.get("schema") == "cherri-owned-current-cell-selection/1"
            and value.get("stage") == stage and value.get("fixture") == FIXTURE
            and value.get("nativeRecordUUID") == stored.UUID
            and value.get("verificationSHA256") == proof_sha, "SELECTION_CONTEXT")
    candidates = value.get("candidates")
    require(type(candidates) is list and 1 <= len(candidates) <= 8, "SELECTION_BOUNDS")
    indices = []
    for index, row in enumerate(candidates):
        require(type(row) is dict and type(row.get("queryIndex")) is int
                and row["queryIndex"] == index and type(row.get("exists")) is bool
                and type(row.get("hittable")) is bool, "SELECTION_ROW")
        label = row.get("label")
        require(type(label) is str and (not row["exists"] or label == FIXTURE
                or label.startswith(FIXTURE + ", ")), "SELECTION_EXACT_NAME")
        frame = row.get("frame")
        require(type(frame) is dict and set(frame) == {"x", "y", "width", "height"}
                and all(type(number) in (int, float) and math.isfinite(number)
                        for number in frame.values())
                and frame["width"] >= 0 and frame["height"] >= 0, "SELECTION_GEOMETRY")
        if row["hittable"]:
            require(row["exists"] and frame["width"] > 0 and frame["height"] > 0,
                    "SELECTION_HITTABLE_SHAPE")
            indices.append(index)
    require(len(indices) == 1 and value.get("hittableIndices") == indices
            and all(type(index) is int for index in value.get("hittableIndices", [])),
            "SELECTION_HITTABLE_NOT_UNIQUE")
    return {"selectedQueryIndex": indices[0], "observedAliasCount": len(candidates),
            "selectionRule": "EXACTLY_ONE_CURRENT_HITTABLE_EXACT_NAME",
            "doesNotReclassifyOriginalAmbiguousImport": True}


def validate_owned_capture(directory, *, nonce, source, proof_sha):
    state = read_json(directory / "owned-editor-state.json")
    require(state.get("schema") == "cherri-owned-bound-editor-observation/1"
            and state.get("deviceUdid") == DEVICE and state.get("fixture") == FIXTURE
            and state.get("nativeRecordUUID") == stored.UUID
            and state.get("runNonce") == nonce and state.get("captureSourceCommit") == source
            and state.get("verificationSHA256") == proof_sha, "OWNED_OBSERVATION_CONTEXT")
    require(state.get("originalImportAccepted") is False and state.get("workflowExecuted") is False
            and state.get("formalAcceptanceGranted") is False
            and state.get("expectedGraphIsNotObservedAX") is True
            and state.get("observedNativeActionCount") is None, "OWNED_OBSERVATION_OVERCLAIM")
    selections = {}
    for stage in ("initial", "before-navigation"):
        selections[stage] = validate_selection(read_json(directory / (stage + "-selection.json")),
                                               stage=stage, proof_sha=proof_sha)
    observed = inspect_capture(directory, nonce=nonce)
    tree = read_json(directory / "editor-tree.json")
    strings = [value for node in tree if node.get("visible") is True
               for value in (node.get("label"), node.get("value")) if type(value) is str]
    anchors = ["ANCHOR_CARD_%02d" % number for number in range(1, 29)]
    missing = [anchor for anchor in anchors if not any(anchor in value for value in strings)]
    rtl = any("ANCHOR_RTL_01" in value for value in strings)
    require(state.get("missingAnchors") == missing and state.get("rtlAnchorObserved") is rtl,
            "OWNED_ANCHOR_ACCOUNTING")
    require(not missing and rtl and state.get("status") == "OBSERVED_EDITOR_ANCHORS_COMPLETE"
            and state.get("observedEditor") is True, "OWNED_ANCHORS_INCOMPLETE")
    require(type(state.get("capturedPages")) is int and state["capturedPages"] == observed["pages"]
            and type(state.get("observedNodeCount")) is int
            and state["observedNodeCount"] == observed["actualAXNodes"], "OWNED_OBSERVATION_COUNTS")
    return {"schema": "cherri-owned-editor-capture-validation/1", "capture": observed,
            "selections": selections, "observedAnchorCount": 28, "rtlAnchorObserved": True,
            "expectedCompiledActions": 44, "observedNativeActionCount": None,
            "mappingAcceptance": "DEFERRED_TO_UNCHANGED_INSPECTOR",
            "originalImportAccepted": False, "workflowExecuted": False,
            "formalAcceptanceGranted": False}


def capture(root, directory, run_id, capacity_path, build_path, witness_phase):
    result = {"schema": "cherri-owned-editor-capture/1", "status": "FAILED",
              "startedUTC": utc(), "originalImportAccepted": False,
              "workflowExecuted": False, "formalAcceptanceGranted": False}
    with owned_phase(root, directory, run_id, "capture", capacity_path) as (contract, outcome):
        ui = directory / "editor"
        ui.mkdir()
        result.update(sourceCommit=contract["sourceCommit"], runNonce=run_id, editorDirectory=str(ui))
        try:
            result["device"] = device_identity()
            built = read_json(no_symlink(build_path))
            spec = validate_build_receipt(built, build_path, contract, root)
            result["buildReceipt"] = pin(build_path)
            proof = qualify_current_packet(directory, ui, witness_phase)
            result["verification"] = proof
            env = owned_environment(ui, run_id, contract["sourceCommit"], proof)
            process, _ = run_process(capture_arguments(spec, directory / "Capture.xcresult"),
                                     directory, "capture", 240, extra=env, allowed=(0, 65))
            result["xctestExitCode"] = process["exitCode"]
            result["captureProcess"] = pin(directory / "capture.process.json")
            observed = validate_owned_capture(ui, nonce=run_id, source=contract["sourceCommit"],
                                              proof_sha=proof["sha256"])
            original_json(directory / "capture-validation.original.json", observed)
            result["observation"] = pin(directory / "capture-validation.original.json")
            require(process["exitCode"] == 0, "OWNED_CAPTURE_XCTEST_FAILED")
            result["status"] = "OBSERVED_CAPTURE_COMPLETE"
            outcome["succeeded"] = True
        except BaseException as error:
            result.update(errorType=type(error).__name__, error=str(error))
        finally:
            if (directory / "capture.process.json").is_file():
                result["captureProcess"] = pin(directory / "capture.process.json")
            result["captureArtifacts"] = {path.name: pin(path) for path in sorted(ui.iterdir())
                                          if path.is_file() and not path.is_symlink()}
            result["completedUTC"] = utc()
            original_json(directory / "capture-receipt.original.json", result)
    return result


def bound_capture_artifacts(captured, path, root, contract):
    path, root = no_symlink(path), no_symlink(root)
    require(path.name == "capture-receipt.original.json"
            and path.parent.is_relative_to(root.parent / "evidence"), "OWNED_CAPTURE_RECEIPT_SCOPE")
    require(type(captured) is dict and captured.get("schema") == "cherri-owned-editor-capture/1"
            and captured.get("status") in ("FAILED", "OBSERVED_CAPTURE_COMPLETE")
            and captured.get("sourceCommit") == contract["sourceCommit"]
            and captured.get("workflowExecuted") is False
            and captured.get("formalAcceptanceGranted") is False
            and captured.get("originalImportAccepted") is False, "OWNED_CAPTURE_RECEIPT")
    nonce = strict_nonce(captured.get("runNonce"))
    ui = no_symlink(captured.get("editorDirectory", ""))
    require(ui == path.parent / "editor", "OWNED_CAPTURE_ARTIFACT_SCOPE")
    artifacts = captured.get("captureArtifacts")
    require(type(artifacts) is dict and 1 <= len(artifacts) <= 128, "OWNED_CAPTURE_ARTIFACT_BOUNDS")
    for name, item in artifacts.items():
        require(type(name) is str and Path(name).name == name, "OWNED_CAPTURE_ARTIFACT_NAME")
        require(no_symlink(verify_pin(item)) == ui / name, "OWNED_CAPTURE_ARTIFACT_PATH")
    required = {"owned-editor-state.json", "verification-packet.original.json", "editor-tree.json",
                "editor-action-coverage.json", "screenshots-manifest.json"}
    require(required.issubset(artifacts), "OWNED_CAPTURE_OBSERVATIONS_MISSING")
    proof = captured.get("verification")
    require(proof == artifacts["verification-packet.original.json"], "OWNED_CAPTURE_PROOF_CHANGED")
    state = read_json(ui / "owned-editor-state.json")
    require(state.get("runNonce") == nonce
            and state.get("captureSourceCommit") == contract["sourceCommit"]
            and state.get("fixture") == FIXTURE and state.get("deviceUdid") == DEVICE
            and state.get("nativeRecordUUID") == stored.UUID
            and state.get("verificationSHA256") == proof["sha256"]
            and state.get("originalImportAccepted") is False
            and state.get("workflowExecuted") is False, "OWNED_CAPTURE_STATE_BINDING")
    process_path = no_symlink(verify_pin(captured["captureProcess"]))
    require(process_path == path.parent / "capture.process.json", "OWNED_CAPTURE_PROCESS_SCOPE")
    process = read_json(process_path)
    build_path = no_symlink(verify_pin(captured["buildReceipt"]))
    spec = validate_build_receipt(read_json(build_path), build_path, contract, root)
    require(process.get("command") == capture_arguments(spec, path.parent / "Capture.xcresult")
            and process.get("parentReaped") is True
            and process.get("explicitTestEnvironment") == owned_environment(
                ui, nonce, contract["sourceCommit"], proof),
            "OWNED_CAPTURE_PROCESS_BINDING")
    shots = read_json(ui / "screenshots-manifest.json")
    require(type(shots) is list and 0 < len(shots) <= 16, "OWNED_CAPTURE_IMAGES")
    for row in shots:
        require(type(row) is dict and row.get("fileName") in artifacts
                and row.get("imageSha256") == artifacts[row["fileName"]]["sha256"],
                "OWNED_CAPTURE_IMAGE_CHANGED")
    return ui, nonce


def inspect(root, directory, captured_path):
    root, directory = no_symlink(root), no_symlink(directory)
    require(not directory.exists() and directory.is_relative_to(root.parent / "evidence"),
            "OWNED_INSPECTION_CREATE_ONLY")
    contract = source_contract(root)
    captured = read_json(no_symlink(captured_path))
    ui, nonce = bound_capture_artifacts(captured, captured_path, root, contract)
    directory.mkdir(parents=True)
    comparison_dir = directory / "inspector"
    comparison_dir.mkdir()
    args = [sys.executable, "-B", str(root / "tools/shortcuts-simulator-qa/editor_inspector.py"),
            "--plist", str(WITNESS_ROOT / "evidence/verification-source-inputs01/unsigned.shortcut"),
            "--tree", str(ui / "editor-tree.json"),
            "--coverage", str(ui / "editor-action-coverage.json"),
            "--fixture", FIXTURE, "--run-id", nonce, "--source-sha", stored.COMPILER,
            "--out-dir", str(comparison_dir)]
    process, _ = run_process(args, directory, "inspector", 30, allowed=(0, 2))
    comparison = read_json(comparison_dir / "editor-comparison.json")
    result = {"schema": "cherri-owned-editor-inspection/1",
              "status": "INSPECTOR_PASS" if process["exitCode"] == 0 else "INSPECTOR_NEEDS_REVIEW",
              "originalInspectorExitCode": process["exitCode"],
              "captureReceipt": pin(captured_path),
              "comparison": pin(comparison_dir / "editor-comparison.json"),
              "actions": pin(comparison_dir / "editor-actions.json"),
              "report": pin(comparison_dir / "editor-report.md"),
              "comparisonStatus": comparison.get("status"),
              "capturePhaseStatus": captured["status"],
              "expectedTreeEvidence": "COMPILED_PLIST_NOT_OBSERVED",
              "originalImportAccepted": False, "workflowExecuted": False,
              "formalAcceptanceGranted": False}
    original_json(directory / "inspection-receipt.original.json", result)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source-root", default=str(ROOT))
    sub = parser.add_subparsers(dest="command", required=True)
    for name in ("build", "capture"):
        command = sub.add_parser(name)
        command.add_argument("--out", required=True)
        command.add_argument("--run-id", required=True)
        command.add_argument("--capacity", required=True)
        if name == "capture":
            command.add_argument("--build-receipt", required=True)
            command.add_argument("--witness-phase", required=True)
    command = sub.add_parser("inspect")
    command.add_argument("--out", required=True)
    command.add_argument("--capture-receipt", required=True)
    args = parser.parse_args()
    root, out = Path(args.source_root), Path(args.out)
    if args.command == "build":
        result = build(root, out, args.run_id, Path(args.capacity))
    elif args.command == "capture":
        result = capture(root, out, args.run_id, Path(args.capacity),
                         Path(args.build_receipt), Path(args.witness_phase))
    else:
        result = inspect(root, out, Path(args.capture_receipt))
    print(json.dumps(result, ensure_ascii=False))
    return 0 if result.get("status") in ("BUILD_PASS", "OBSERVED_CAPTURE_COMPLETE", "INSPECTOR_PASS") else 2


if __name__ == "__main__":
    raise SystemExit(main())
