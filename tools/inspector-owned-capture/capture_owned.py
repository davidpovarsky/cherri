#!/usr/bin/env python3
"""Run one newly authored fixture through unchanged import/capture/Inspector tools.

No global settings, existing device, hosted whitelist or original acceptance
test is changed. Each phase is explicit, create-only and source-bound.
"""
import argparse
from datetime import datetime, timezone
import importlib.util
import json
import os
from pathlib import Path
import plistlib
import re
import shutil
import signal
import socket
import subprocess
import sys
import time
import uuid

from capture_contract import (
    BASE, PREFIX, FIXTURE, IMPORT_TEST, CAPTURE_TEST, GIB, RUN, COMMIT,
    admit_capacity, capture_environment, digest, finish_command, import_ack,
    import_command, import_dispatch_timeout, inspect_capture, now, original_json, pin, read_json, require,
    safe_environment, signing_provenance, verify_pin,
)

from capture_continuation import prepare_continuation, validate_continuation

COMPILER_SHA = "a466b1cdfce679a9e87d050623ea0a05dd0b293f"
COMPILER_BINARY_SHA = "f004beb7d4ce47a361928e60c17d5f1fc0d9a0c6f936e442139c32749a8ef157"
DEVICE_TYPE = "com.apple.CoreSimulator.SimDeviceType.iPad-mini-A17-Pro"
RUNTIME = "com.apple.CoreSimulator.SimRuntime.iOS-27-0"
DEVICE_NAME = "Cherri Inspector 4343abda isolated iPad"
PHASES = ("compile", "sign", "build", "device", "boot", "import", "capture", "inspect")
BUDGETS = {"compile": 30, "sign": 75, "build": 360, "device": 30,
           "boot": 180, "import": 240, "capture": 240, "inspect": 30}


def git(root, *args):
    result = subprocess.run(["git", "-C", str(root), *args], capture_output=True,
                            check=True, timeout=30)
    return result.stdout


def no_symlink(path):
    path = Path(path)
    require(path.is_absolute() and ".." not in path.parts, "ABSOLUTE_PATH_REQUIRED")
    for item in (path, *path.parents):
        require(not item.is_symlink(), "SYMLINK_PATH")
    return path


def module(root, name):
    path = root / "tools/shortcuts-simulator-qa" / (name + ".py")
    # Existing helpers import each other from their original repository directory.
    directory = str(path.parent)
    if directory not in sys.path:
        sys.path.insert(0, directory)
    spec = importlib.util.spec_from_file_location("original_" + name, path)
    value = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = value
    spec.loader.exec_module(value)
    return value


def freeze(repository, run_root, claim_path, *, parent_run=None,
           parent_checkpoint=None, parent_checkpoint_sha=None):
    repository, run_root = no_symlink(repository), no_symlink(run_root)
    claim = read_json(claim_path)
    require(claim.get("schema") == "cherri-owned-inspector-allocation/1",
            "ALLOCATION_SCHEMA")
    require(claim.get("task") == "1221197106347577"
            and claim.get("agentId") == "agent-b677d952fe974b5cb14c8fc5bee2dfc7"
            and claim.get("baseCommit") == BASE and claim.get("ownedPrefix") == PREFIX,
            "ALLOCATION_SCOPE")
    require(claim.get("host") == socket.gethostname()
            and claim.get("runtime") == RUNTIME
            and claim.get("deviceType") == DEVICE_TYPE
            and claim.get("deviceName") == DEVICE_NAME, "ALLOCATION_HOST_DEVICE")
    require(RUN.fullmatch(claim["runId"]), "RUN_ID")
    source = git(repository, "rev-parse", "HEAD").decode().strip()
    require(COMMIT.fullmatch(source) and source != BASE, "SOURCE_COMMIT_REQUIRED")
    changed = git(repository, "diff", "--name-only", BASE, source).decode().splitlines()
    require(changed and all(name.startswith(PREFIX) for name in changed), "SOURCE_SCOPE")
    git(repository, "diff", "--exit-code", BASE, source, "--",
        "tools/shortcuts-simulator-qa")
    git(repository, "diff", "--exit-code", "HEAD", "--",
        "tools/shortcuts-simulator-qa", PREFIX)
    names = git(repository, "ls-files", "-z", "--",
                "tools/shortcuts-simulator-qa", PREFIX).decode().split("\0")
    files = [pin(repository / name) for name in names if name]
    compiler = pin(claim["compilerBinary"])
    require(compiler["sha256"] == COMPILER_BINARY_SHA, "COMPILER_BINARY_HASH")
    require(not run_root.exists(), "RUN_CREATE_ONLY")
    frozen = {"schema": "cherri-owned-capture-frozen/1", "createdUTC": now(),
              "sourceCommit": source, "originalHarnessSourceCommit": BASE,
              "builtHarnessCommitSha": source, "controllerCommitSha": source,
              "compilerCommitSha": COMPILER_SHA, "compiler": compiler,
              "repository": str(repository), "runRoot": str(run_root),
              "host": socket.gethostname(), "runId": claim["runId"],
              "runNonce": "inspect-" + uuid.uuid4().hex,
              "allocation": claim, "allocationOriginal": pin(claim_path),
              "inputs": files, "runtimeExecutionAllowed": False}
    continuation_args = (parent_run, parent_checkpoint, parent_checkpoint_sha)
    require(all(value is None for value in continuation_args)
            or all(value is not None for value in continuation_args), "CONTINUATION_ARGUMENTS")
    if parent_run is not None:
        checkpoint = pin(no_symlink(parent_checkpoint))
        require(re.fullmatch(r"[0-9a-f]{64}", parent_checkpoint_sha)
                and checkpoint["sha256"] == parent_checkpoint_sha, "CONTINUATION_CHECKPOINT_HASH")
        reference = prepare_continuation(frozen, no_symlink(parent_run), checkpoint,
            load_parent=load_frozen, previous=previous, git=git)
        frozen["continuation"] = reference
        frozen["builtHarnessCommitSha"] = reference["builtHarnessCommitSha"]
    run_root.mkdir(mode=0o700)
    original_json(run_root / "freeze.json", frozen)
    return frozen


def load_frozen(run_root):
    run_root = no_symlink(run_root)
    f = read_json(run_root / "freeze.json", 32 * 1024 * 1024)
    require(f["runRoot"] == str(run_root) and f["host"] == socket.gethostname(),
            "FROZEN_HOST_ROOT")
    require(f["runtimeExecutionAllowed"] is False, "RUNTIME_DISABLED")
    root = no_symlink(f["repository"])
    require(git(root, "rev-parse", "HEAD").decode().strip() == f["sourceCommit"],
            "SOURCE_COMMIT_CHANGED")
    for item in f["inputs"]:
        verify_pin(item)
    verify_pin(f["compiler"])
    verify_pin(f["allocationOriginal"])
    if "continuation" in f:
        validate_continuation(f, load_parent=load_frozen, previous=previous, git=git)
    return f, root


def previous(run_root, phase, *, allow_failed=False):
    rows = []
    for path in sorted(run_root.glob("phase-" + phase + "-*/receipt.json")):
        item = read_json(path)
        if item.get("status") == "COMPLETED" or allow_failed:
            rows.append((path, item))
    manifest = run_root / "freeze.json"
    reference = read_json(manifest).get("continuation") if manifest.exists() else None
    if reference is not None and phase in reference["phases"]:
        load_frozen(run_root)
        require(not rows and not allow_failed, "PREREQUISITE_AMBIGUOUS")
        path = verify_pin(reference["phases"][phase])
        return path, read_json(path)
    require(rows, "PREREQUISITE_MISSING_" + phase.upper())
    if not allow_failed:
        require(len(rows) == 1, "PREREQUISITE_AMBIGUOUS")
    return rows[-1]


def terminate_owned(process):
    if process.poll() is None:
        try:
            os.killpg(process.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
    process.wait(timeout=10)


def run_process(args, directory, label, timeout, *, cwd=None, extra=None, allowed=(0,)):
    """Keep original streams and reap only this newly created process group."""
    out, err = directory / (label + ".stdout.log"), directory / (label + ".stderr.log")
    receipt = {"command": [str(a) for a in args], "startedUTC": now(),
               "timeoutSeconds": timeout, "explicitTestEnvironment": extra or {},
               "exitCode": None, "timedOut": False, "parentReaped": False}
    began, process = time.monotonic(), None
    try:
        with out.open("xb") as stdout, err.open("xb") as stderr:
            process = subprocess.Popen(receipt["command"], cwd=cwd,
                env=safe_environment(os.environ, extra), stdin=subprocess.DEVNULL,
                stdout=stdout, stderr=stderr, start_new_session=True)
            receipt["pid"] = process.pid
            receipt["exitCode"] = process.wait(timeout=timeout)
            require(receipt["exitCode"] in allowed, "PROCESS_EXIT_NONZERO")
    except subprocess.TimeoutExpired:
        receipt["timedOut"] = True
        raise
    finally:
        if process is not None:
            terminate_owned(process)
            receipt["parentReaped"] = process.returncode is not None
            receipt["exitCode"] = process.returncode
        receipt.update(completedUTC=now(), elapsedSeconds=time.monotonic() - began)
        receipt["streams"] = [pin(p) for p in (out, err) if p.exists()]
        original_json(directory / (label + ".process.json"), receipt)
    return receipt, out.read_text(errors="replace")


def query(args):
    result = subprocess.run(args, env=safe_environment(os.environ),
                            capture_output=True, text=True, timeout=20, check=True)
    return result.stdout


def admission(frozen, phase, admission_path):
    require(admission_path is not None, "PHASE_ADMISSION_REQUIRED")
    value = read_json(admission_path)
    pressure = query(["/usr/bin/memory_pressure"])
    match = re.search(r"System-wide memory free percentage:\s*(\d+)%", pressure)
    require(match is not None, "MEMORY_MEASUREMENT_UNAVAILABLE")
    memory = int(query(["/usr/sbin/sysctl", "-n", "hw.memsize"]).strip())
    available = memory * int(match[1]) // 100
    free = shutil.disk_usage(frozen["runRoot"]).free
    result = admit_capacity(value, phase=phase, source=frozen["sourceCommit"],
        run_id=frozen["runId"], host=frozen["host"],
        observed_now=datetime.now(timezone.utc), current_free_disk=free,
        current_available_memory=available)
    result["originalReceipt"] = pin(admission_path)
    result["memoryPressureOriginal"] = pressure
    return result


def inventory(directory, label):
    target = directory / label
    target.mkdir()
    result = {}
    for key, command in (("devices", "devices"), ("runtimes", "runtimes"),
                         ("deviceTypes", "devicetypes")):
        text = query(["xcrun", "simctl", "list", command, "--json"])
        path = target / ("sim-" + command + ".json")
        with path.open("x") as stream:
            stream.write(text)
        result[key] = json.loads(text)
    return result


def selected_device(frozen, root, run_root, directory, label):
    _, device = previous(run_root, "device")
    lease = read_json(verify_pin(device["result"]["ownerRecord"]))
    inventories = inventory(directory, label)
    source, owner_run = frozen["sourceCommit"], frozen["runId"]
    if "continuation" in frozen:
        source = frozen["continuation"]["deviceOwnerSourceCommit"]
        owner_run = frozen["continuation"]["deviceOwnerRunId"]
    require(device["sourceCommit"] == source and device["runId"] == owner_run,
            "DEVICE_OWNER_RECEIPT_IDENTITY")
    selected = module(root, "owned_simulator_selection").select_owned(
        lease, inventories["runtimes"], inventories["deviceTypes"],
        inventories["devices"], source, owner_run, "ipad-default")
    require(selected["udid"] == device["result"]["udid"], "DEVICE_CREATION_IDENTITY")
    return selected["udid"]


def library_context(frozen, udid, unsigned, signed):
    return {"schema": "cherri-simulator-library-import-context/1",
        "runId": frozen["runId"], "runNonce": frozen["runNonce"],
        "deviceUdid": udid, "phaseId": "inspector-owned-import",
        "expectedName": FIXTURE, "compilerCommitSha": COMPILER_SHA,
        "builtHarnessCommitSha": frozen["builtHarnessCommitSha"],
        "controllerCommitSha": frozen["controllerCommitSha"],
        "unsignedSHA256": pin(unsigned)["sha256"], "signedSHA256": pin(signed)["sha256"]}


def artifacts(run_root):
    _, compiled = previous(run_root, "compile")
    _, signed = previous(run_root, "sign")
    return verify_pin(compiled["result"]["unsigned"]), verify_pin(signed["result"]["signed"])


def xctest_arguments(run_root, udid, test, result_path):
    _, built = previous(run_root, "build")
    spec = verify_pin(built["result"]["xctestrun"])
    for value in built["result"]["products"]:
        verify_pin(value)
    return ["xcodebuild", "test-without-building", "-xctestrun", str(spec),
        "-destination", "platform=iOS Simulator,id=" + udid,
        "-parallel-testing-enabled", "NO", "-maximum-concurrent-test-simulator-destinations", "1",
        "-only-testing:" + test, "-resultBundlePath", str(result_path)]


def import_fixture(frozen, root, run_root, directory):
    udid = selected_device(frozen, root, run_root, directory, "inventory")
    previous(run_root, "boot")
    unsigned, signed = artifacts(run_root)
    helper, library = module(root, "run_differential_batch"), module(root, "shortcut_library_identity")
    context = library_context(frozen, udid, unsigned, signed)
    original_json(directory / "context.json", context)
    run_process(["xcrun", "simctl", "launch", udid, "com.apple.shortcuts"],
                directory, "shortcuts-initialize", 25)
    data_path = Path.home() / "Library/Developer/CoreSimulator/Devices" / udid / "data"
    database = data_path / "Library/Shortcuts/Shortcuts.sqlite"
    end = time.monotonic() + 20
    while not database.exists() and time.monotonic() < end:
        time.sleep(0.25)
    before = library.observe(data_path, context, "before", unsigned, signed, directory / "library-before")
    original_json(directory / "absence.json", library.admit_absence(before, context))
    ui = directory / "ui"
    ui.mkdir()
    extra = {"TEST_RUNNER_CHERRI_QA_DIFF_RUN_DIR": str(ui)}
    args = xctest_arguments(run_root, udid, IMPORT_TEST, directory / "Import.xcresult")
    process, started, deadline = None, time.monotonic(), time.monotonic() + BUDGETS["import"]
    out, err = directory / "xctest.stdout.log", directory / "xctest.stderr.log"
    process_receipt = {"command": args, "startedUTC": now(), "explicitTestEnvironment": extra,
                       "timeoutSeconds": BUDGETS["import"], "timedOut": False}
    def remaining():
        value = deadline - time.monotonic()
        require(value > 0, "IMPORT_PHASE_DEADLINE")
        return value
    try:
        with out.open("xb") as stdout, err.open("xb") as stderr:
            process = subprocess.Popen(args, env=safe_environment(os.environ, extra),
                stdout=stdout, stderr=stderr, stdin=subprocess.DEVNULL, start_new_session=True)
            process_receipt["pid"] = process.pid
            helper.wait_file(ui / "ready.json", min(75, remaining()), process)
            command = import_command("import-" + uuid.uuid4().hex)
            dispatch_path = ui / ("dispatch-" + command["id"] + ".json")
            helper.command(["xcrun", "simctl", "openurl", udid, signed.as_uri()],
                timeout=import_dispatch_timeout(remaining()), receipt_path=dispatch_path,
                on_started=lambda: helper.atomic_json(ui / "command.json", command))
            ack = helper.wait_file(ui / ("ack-" + command["id"] + ".json"), remaining(), process)
            import_ack(ack, command)
            after = library.observe(data_path, context, "after", unsigned, signed, directory / "library-after")
            binding = library.bind_new_record(before, after, context, read_json(dispatch_path))
            original_json(directory / "record-binding.json", binding)
            finish = finish_command("finish-" + uuid.uuid4().hex)
            helper.atomic_json(ui / "command.json", finish)
            done = helper.wait_file(ui / ("ack-" + finish["id"] + ".json"), remaining(), process)
            require(done.get("id") == finish["id"] and done.get("outcome") == "FINISHED",
                    "FINISH_ACK")
            code = process.wait(timeout=remaining())
            require(code == 0, "IMPORT_XCTEST_FAILED")
    except (subprocess.TimeoutExpired, TimeoutError):
        process_receipt["timedOut"] = True
        raise
    finally:
        if process is not None:
            terminate_owned(process)
            process_receipt.update(exitCode=process.returncode, parentReaped=True)
        process_receipt.update(completedUTC=now(), elapsedSeconds=time.monotonic() - started)
        process_receipt["streams"] = [pin(p) for p in (out, err) if p.exists()]
        original_json(directory / "xctest.process.json", process_receipt)
    return {"udid": udid, "binding": pin(directory / "record-binding.json"),
            "context": pin(directory / "context.json"),
            "before": pin(directory / "library-before/result.original.json"),
            "dispatch": pin(dispatch_path), "ack": pin(ui / ("ack-" + command["id"] + ".json")),
            "runtimeExecuted": False, "commandsSubmitted": ["import", "finish"]}


def phase(frozen, root, run_root, name, attempt, admission_path):
    require(name in PHASES and re.fullmatch(r"[0-9]{2}", attempt), "PHASE_ARGUMENT")
    require(name not in frozen.get("continuation", {}).get("phases", {}),
            "ACCEPTED_PHASE_REPLAY")
    for path in run_root.glob("phase-" + name + "-*/receipt.json"):
        require(read_json(path).get("status") != "COMPLETED", "ACCEPTED_PHASE_REPLAY")
    directory = run_root / ("phase-" + name + "-" + attempt)
    directory.mkdir(mode=0o700)
    receipt = {"schema": "cherri-owned-capture-phase/1", "phase": name,
               "attempt": attempt, "sourceCommit": frozen["sourceCommit"],
               "runId": frozen["runId"], "runNonce": frozen["runNonce"],
               "startedUTC": now(), "status": "FAILED", "runtimeExecuted": False,
               "formalAcceptanceGranted": False}
    try:
        receipt["admission"] = admission(frozen, name, admission_path)
        if name == "compile":
            compiler = str(verify_pin(frozen["compiler"]))
            fixture = root / PREFIX / (FIXTURE + ".cherri")
            target = directory / (FIXTURE + ".shortcut")
            run_process([compiler, "compile", str(fixture), "--mode=v2", "--skip-sign",
                "--output", str(target)], directory, "compile", BUDGETS[name], cwd=root)
            parsed = plistlib.loads(target.read_bytes())
            actions = parsed.get("WFWorkflowActions")
            require(type(actions) is list and actions, "COMPILED_ACTIONS_MISSING")
            result = {"unsigned": pin(target), "source": pin(fixture),
                      "nativeActionCount": len(actions),
                      "actionIdentifiers": [a.get("WFWorkflowActionIdentifier") for a in actions],
                      "actualOutputs": [pin(p) for p in directory.glob("*.shortcut")]}
        elif name == "sign":
            _, compiled = previous(run_root, "compile")
            unsigned = verify_pin(compiled["result"]["unsigned"])
            fixture = verify_pin(compiled["result"]["source"])
            target, provenance = directory / (FIXTURE + ".shortcut"), directory / "signing-provenance.json"
            run_process([str(verify_pin(frozen["compiler"])), "sign", str(unsigned), "--output",
                str(target), "--hubsign", "--source-file", str(fixture), "--compiler-sha",
                COMPILER_SHA, "--manifest-out", str(provenance)], directory, "sign", BUDGETS[name])
            require(target.read_bytes().startswith(b"AEA1"), "SIGNED_AEA1_REQUIRED")
            value = read_json(provenance)
            binding = signing_provenance(value, source=pin(fixture), unsigned=pin(unsigned),
                signed=pin(target), compiler=COMPILER_SHA,
                action_count=compiled["result"]["nativeActionCount"])
            result = {"signed": pin(target), "provenance": pin(provenance),
                      "unsigned": pin(unsigned), "source": pin(fixture),
                      "provenanceFields": value, "binding": binding}
        elif name == "build":
            staged = directory / "XcodeProject"
            shutil.copytree(root / "tools/shortcuts-simulator-qa/XcodeProject", staged)
            copied = []
            for source in sorted((root / "tools/shortcuts-simulator-qa/XcodeProject").rglob("*")):
                if source.is_file():
                    target = staged / source.relative_to(root / "tools/shortcuts-simulator-qa/XcodeProject")
                    require(source.read_bytes() == target.read_bytes(), "HARNESS_STAGE_COPY")
                    copied.append(pin(target))
            original_json(directory / "harness-source-copy.json", copied)
            run_process(["/opt/homebrew/bin/xcodegen", "generate", "--spec", str(staged / "project.yml")],
                        directory, "xcodegen", 30, cwd=staged)
            derived = run_root / "DerivedData"
            run_process(["xcodebuild", "build-for-testing", "-project", str(staged / "CherriSimulatorQA.xcodeproj"),
                "-scheme", "CherriSimulatorQAReceiver", "-destination", "generic/platform=iOS Simulator",
                "-derivedDataPath", str(derived), "-jobs", "1", "-disableAutomaticPackageResolution",
                "CODE_SIGNING_ALLOWED=NO", "CODE_SIGNING_REQUIRED=NO",
                "CLANG_MODULE_CACHE_PATH=" + str(derived / "ModuleCache.noindex"),
                "SWIFT_MODULE_CACHE_PATH=" + str(derived / "ModuleCache.noindex"),
                "-resultBundlePath", str(directory / "Build.xcresult")],
                directory, "build", BUDGETS[name], cwd=staged)
            products = derived / "Build/Products"
            specs = list(products.glob("*.xctestrun"))
            require(len(specs) == 1, "XCTESTRUN_AMBIGUOUS")
            pins = []
            for app in products.glob("*/*.app"):
                for path in sorted(app.rglob("*")):
                    if path.is_file() and not path.is_symlink():
                        pins.append(pin(path))
            require(pins, "BUILD_PRODUCTS_MISSING")
            result = {"xctestrun": pin(specs[0]), "products": pins,
                      "harnessSource": pin(directory / "harness-source-copy.json"),
                      "builtHarnessCommitSha": frozen["sourceCommit"]}
        elif name == "device":
            previous(run_root, "build")
            inv = inventory(directory, "before")
            names = [d.get("name") for group in inv["devices"]["devices"].values() for d in group]
            require(DEVICE_NAME not in names, "DEVICE_NAME_ALREADY_EXISTS")
            runtimes = [r for r in inv["runtimes"]["runtimes"] if r.get("identifier") == RUNTIME]
            require(len(runtimes) == 1 and runtimes[0].get("isAvailable") is True, "RUNTIME_UNAVAILABLE")
            _, output = run_process(["xcrun", "simctl", "create", DEVICE_NAME, DEVICE_TYPE, RUNTIME],
                                    directory, "create", BUDGETS[name])
            udid = output.strip()
            require(str(uuid.UUID(udid)).upper() == udid, "CREATED_DEVICE_UUID")
            record = {"schema": "cherri-owned-simulator-selection/1", "sourceCommit": frozen["sourceCommit"],
                "runId": frozen["runId"], "udid": udid, "deviceName": DEVICE_NAME,
                "deviceTypeIdentifier": DEVICE_TYPE, "runtimeId": RUNTIME,
                "runtimeName": runtimes[0]["name"], "runtimeVersion": runtimes[0]["version"]}
            original_json(directory / "owner-record.json", record)
            after = inventory(directory, "after")
            module(root, "owned_simulator_selection").select_owned(record, after["runtimes"],
                after["deviceTypes"], after["devices"], frozen["sourceCommit"], frozen["runId"], "ipad-default")
            result = {"udid": udid, "ownerRecord": pin(directory / "owner-record.json")}
        elif name == "boot":
            udid = selected_device(frozen, root, run_root, directory, "inventory")
            run_process(["xcrun", "simctl", "boot", udid], directory, "boot", 25)
            run_process(["xcrun", "simctl", "bootstatus", udid, "-b"], directory, "bootstatus", BUDGETS[name])
            result = {"udid": udid}
        elif name == "import":
            result = import_fixture(frozen, root, run_root, directory)
        elif name == "capture":
            import_path, imported = previous(run_root, "import")
            binding = read_json(verify_pin(imported["result"]["binding"]))
            require(binding.get("storedActionsMatchUnsigned") is True
                    and binding.get("beforeExactNameAbsent") is True
                    and binding.get("afterExactNameUnique") is True
                    and binding.get("runtimeExecuted") is False, "IMPORT_BINDING_REQUIRED")
            udid = selected_device(frozen, root, run_root, directory, "inventory")
            require(udid == imported["result"]["udid"], "CAPTURE_DEVICE_MISMATCH")
            unsigned, signed = artifacts(run_root)
            library = module(root, "shortcut_library_identity")
            context = read_json(verify_pin(imported["result"]["context"]))
            before = read_json(verify_pin(imported["result"]["before"]))
            dispatch = read_json(verify_pin(imported["result"]["dispatch"]))
            data_path = Path.home() / "Library/Developer/CoreSimulator/Devices" / udid / "data"
            current = library.observe(data_path, context, "after", unsigned, signed, directory / "library-current")
            current_binding = library.bind_new_record(before, current, context, dispatch)
            require(current_binding["nativeRecord"] == binding["nativeRecord"], "IMPORTED_RECORD_CHANGED")
            output = directory / "editor"
            output.mkdir()
            args = xctest_arguments(run_root, udid, CAPTURE_TEST, directory / "Capture.xcresult")
            receipt["result"] = {"udid": udid, "editorDirectory": str(output)}
            process, _ = run_process(args, directory, "capture", BUDGETS[name],
                extra=capture_environment(output, frozen["runNonce"], frozen["builtHarnessCommitSha"]), allowed=(0, 65))
            receipt["xctestExitCode"] = process["exitCode"]
            receipt["result"] = {"udid": udid, "editorDirectory": str(output)}
            observed = inspect_capture(output, nonce=frozen["runNonce"])
            original_json(directory / "capture-validation.json", observed)
            require(process["exitCode"] == 0, "CAPTURE_XCTEST_FAILED")
            result = {"udid": udid, "editorDirectory": str(output),
                      "observation": pin(directory / "capture-validation.json")}
        else:
            _, captured = previous(run_root, "capture", allow_failed=True)
            output = Path(captured["result"]["editorDirectory"])
            unsigned, _ = artifacts(run_root)
            result_dir = directory / "inspector"
            result_dir.mkdir()
            args = [sys.executable, str(root / "tools/shortcuts-simulator-qa/editor_inspector.py"),
                "--plist", str(unsigned), "--tree", str(output / "editor-tree.json"),
                "--coverage", str(output / "editor-action-coverage.json"),
                "--fixture", FIXTURE, "--run-id", frozen["runNonce"],
                "--source-sha", COMPILER_SHA, "--out-dir", str(result_dir)]
            process, _ = run_process(args, directory, "inspector", BUDGETS[name], allowed=(0, 2))
            comparison = read_json(result_dir / "editor-comparison.json")
            result = {"inspectorExitCode": process["exitCode"], "comparison": pin(result_dir / "editor-comparison.json"),
                      "actions": pin(result_dir / "editor-actions.json"), "report": pin(result_dir / "editor-report.md"),
                      "comparisonStatus": comparison.get("status"), "capturePhaseStatus": captured["status"],
                      "expectedTreeEvidence": "COMPILED_PLIST_NOT_OBSERVED"}
        load_frozen(run_root)
        receipt.update(status="COMPLETED", result=result)
        return receipt
    except BaseException as error:
        receipt.update(errorType=type(error).__name__, error=str(error))
        raise
    finally:
        receipt["completedUTC"] = now()
        original_json(directory / "receipt.json", receipt)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    p = sub.add_parser("freeze")
    p.add_argument("--repository", required=True)
    p.add_argument("--run-root", required=True)
    p.add_argument("--allocation", required=True)
    p.add_argument("--parent-run")
    p.add_argument("--parent-checkpoint")
    p.add_argument("--parent-checkpoint-sha")
    p = sub.add_parser("phase")
    p.add_argument("phase", choices=PHASES)
    p.add_argument("--run-root", required=True)
    p.add_argument("--attempt", default="01")
    p.add_argument("--admission", required=True)
    args = parser.parse_args()
    if args.command == "freeze":
        value = freeze(Path(args.repository), Path(args.run_root), Path(args.allocation),
            parent_run=args.parent_run, parent_checkpoint=args.parent_checkpoint,
            parent_checkpoint_sha=args.parent_checkpoint_sha)
        print(json.dumps({"sourceCommit": value["sourceCommit"], "runId": value["runId"],
                          "inputs": len(value["inputs"])}))
    else:
        run_root = Path(args.run_root)
        frozen, root = load_frozen(run_root)
        value = phase(frozen, root, run_root, args.phase, args.attempt, Path(args.admission))
        print(json.dumps({"phase": value["phase"], "status": value["status"],
                          "receipt": str(run_root / ("phase-" + args.phase + "-" + args.attempt) / "receipt.json")}))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
