"""Build and bind the complete current Receiver project on the existing Mac.

This is a new local build adapter, not the historical fifteen-file hosted
identity. It never executes a test or compiler program. Source, all current
project inputs, the managed plan and actual product bytes remain independent
originals for the later native owner and Go intake.
"""
from __future__ import annotations
import argparse
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import signal
import stat
import sys
import threading
import time

import native_complete_cohort_bundle as bundle
import native_complete_cohort_observation as observation
import native_caller_input_owner as old
import source_binding_observation as binding
import project_prerequisite_observation as capture
import function_envelope_observer as native

require, read, original, record, sha = old.require, old.read, old.original, old.record, old.sha
SCHEMA = "cherri-native-complete-local-harness-build/1"
PROFILE = {"schema": "cherri-native-complete-harness-profile/1", "wholeSeconds": 780,
    "buildSeconds": 600, "cleanupSeconds": 8, "closingReserveSeconds": 160,
    "finalReceiptSeconds": 20, "sourceOriginalWholeSeconds": 120,
    "incrementalEstimateBytes": 1024**3, "managedMarginBytes": 2*1024**3,
    "liveOSReserveBytes": 512*1024**2, "ramAdmissionBytes": 2*1024**3,
    "nativeInvocation": False, "testsExecuted": False,
    "note": "Original 600s build maximum is capped by remaining whole time; no worst-case 600s availability is asserted."}
PROJECT = "tools/shortcuts-simulator-qa/XcodeProject/"
PLAN_KEYS = {"schema", "repo", "root", "source", "projectInputs",
             "macStorageTool", "macStorageImplementation", "xcodegenTool", "pythonTool"}
HELPERS = {
    "tools/shortcuts-simulator-qa/project_prerequisite_observation.py":
        "65148ffb9d2df8fd83c2887d1e56060d96ff2e7a978b9718753b74ab6ffdc24e",
    "tools/shortcuts-simulator-qa/source_binding_observation.py":
        "3c70e78347abeea9d84ff2c32b0f9c1b593bef0774f09d1fba9f9519d998f318",
    "tools/shortcuts-simulator-qa/function_envelope_observer.py":
        "2b401b53120233742eb3a333d5a3ae7c48089d6d08eb17e2f9e6748080336c00"}
CRITICAL = list(HELPERS) + ["tools/shortcuts-simulator-qa/native_complete_harness_build.py",
                           "tools/shortcuts-simulator-qa/native_complete_cohort_bundle.py"]


def tool_bytes(item):
    observation.keys(item, {"path", "bytes", "sha256"}, "BUILD_TOOL_PIN")
    path = Path(item["path"])
    require(path.is_absolute() and ".." not in path.parts, "BUILD_TOOL_PATH")
    data = read(path, 64*1024**2)
    require(len(data) == item["bytes"] and sha(data) == item["sha256"], "BUILD_TOOL_CHANGED")
    return data


def validate_plan(value):
    observation.keys(value, PLAN_KEYS, "COMPLETE_HARNESS_PLAN")
    require(value["schema"] == "cherri-native-complete-harness-plan/1", "HARNESS_PLAN_VERSION")
    observation.keys(value["source"], {"commitSha", "treeSha"}, "HARNESS_SOURCE")
    require(all(type(v) is str and re.fullmatch("[0-9a-f]{40}", v)
                for v in value["source"].values()), "HARNESS_SOURCE_IDENTITY")
    for name in ("repo", "root"):
        path = Path(value[name])
        require(path.is_absolute() and str(path).startswith("/Users/m1/") and ".." not in path.parts,
                "HARNESS_OWNED_PATH")
    repo, root = Path(value["repo"]), Path(value["root"])
    require(repo != root and repo not in root.parents and root not in repo.parents,
            "HARNESS_NAMESPACES_SEPARATE")
    pins = value["projectInputs"]
    # The current full source snapshot, not a historical file count, supplies
    # the exact namespace in execute() and bind_build(). Keep the original
    # diagnostic identifier for callers that classify admission failures.
    require(type(pins) is dict and bool(pins) and PROJECT + "project.yml" in pins and
            all(type(p) is str and p.startswith(PROJECT) for p in pins),
            "ACTUAL_COMPLETE_29_PROJECT_INPUTS")
    for path, pin in pins.items():
        bundle.relative(path)
        observation.keys(pin, {"bytes", "sha256", "mode", "gitBlob"}, "PROJECT_PIN")
        require(type(pin["bytes"]) is int and 0 <= pin["bytes"] <= 2*1024**2 and
            re.fullmatch("[0-9a-f]{64}", pin["sha256"]) and re.fullmatch("[0-9a-f]{40}", pin["gitBlob"]) and
            pin["mode"] in ("100644", "100755"), "PROJECT_PIN_IDENTITY")
    return value


def bind_build(plan, current_source):
    """File-only rejoin; independent Go intake still authenticates build custody."""
    root = bundle.owned_root(plan["buildRoot"])
    raw = read(root / "result.original.json", 16*1024**2)
    require(sha(raw) == plan["buildResultSHA256"], "EXACT_COMPLETE_BUILD_RECEIPT")
    value = old.library.strict_json(raw)
    require(value.get("schema") == SCHEMA and value.get("status") == "BUILD_VALIDATED" and
            value.get("builtHarnessCommitSha") == plan["builtHarnessCommitSha"] and
            value.get("executionLocation") == "EXISTING_LOCAL_MAC" and
            value.get("sourceUnchanged") is True and value.get("toolsUnchanged") is True and
            value.get("testsExecuted") is False and value.get("nativeInvocation") is False and
            value.get("error") is None and value.get("finalizationErrors") == [] and
            value.get("firstInterruption") is None, "AUTHENTIC_CLOSED_LOCAL_BUILD")
    require(value["profile"] == PROFILE and type(value["projectInputCount"]) is int and
            value["projectInputCount"] > 0, "EXACT_LOCAL_BUILD_PROFILE")
    original_plan = old.library.strict_json(read(root / "plan.original.json", 4*1024**2))
    validate_plan(original_plan)
    before = old.library.strict_json(read(root / "source-before/snapshot.original.json", 4*1024**2))
    after = old.library.strict_json(read(root / "source-after/snapshot.original.json", 4*1024**2))
    require(before == after and before["commit"] == value["builtHarnessCommitSha"]
            and before["tree"] == value["builtHarnessTree"] and before["completeTrackedSource"] is True,
            "BUILD_FULL_SOURCE_CLOSURE")
    actual = {p: row for p, row in current_source["files"].items() if p.startswith(PROJECT)}
    built = {p: row for p, row in before["files"].items() if p.startswith(PROJECT)}
    require(actual == built == original_plan["projectInputs"] and
            value["projectInputCount"] == len(actual),
            "CURRENT_ENTIRE_RECEIVER_PROJECT_MATCHES_BUILD")
    require(sha(read(root / "source-before/snapshot.original.json", 4*1024**2)) ==
            value["sourceBeforeSHA256"] and
            sha(read(root / "source-after/snapshot.original.json", 4*1024**2)) ==
            value["sourceAfterSHA256"], "BUILD_SOURCE_ORIGINAL_HASHES")
    product_raw = read(root / "build-products.original.json", 16*1024**2)
    require(sha(product_raw) == value["productInventory"]["sha256"] and
            len(product_raw) == value["productInventory"]["bytes"], "BUILD_PRODUCT_ORIGINAL_HASH")
    inventory = old.library.strict_json(product_raw)
    require(native.test_products_inventory(value["xctestrun"]) == inventory, "CURRENT_PRODUCT_BYTES_MATCH_BUILD")
    for row in value["processes"]:
        details = row.get("process", {})
        require(row.get("observation", {}).get("result") == "PASS" and
                row["observation"]["exitCode"] == 0 and
                details.get("cleanupParentReaped") is True and details.get("groupPresentAfterCleanup") is False,
                "BUILD_ORIGINAL_PROCESS_CLOSURE")
    return {"schema": "cherri-native-complete-built-harness-binding/1",
        "buildResult": {"path": str(root / "result.original.json"), "bytes": len(raw), "sha256": sha(raw)},
        "builtHarnessCommitSha": value["builtHarnessCommitSha"], "builtHarnessTree": value["builtHarnessTree"],
        "currentControllerCommitSha": current_source["commit"],
        "projectInputCount": len(actual), "projectInputs": actual, "receiverApp": value["receiverApp"],
        "xctestrun": value["xctestrun"], "productInventory": value["productInventory"],
        "buildOriginalsDirectory": str(root), "executionLocation": "EXISTING_LOCAL_MAC",
        "nativeInvocation": False, "formalAcceptanceGranted": False}


def retain_xctestrun(root, xctestrun, inventory):
    """Keep the exact existing product configuration, not app binary bodies."""
    path = Path(xctestrun)
    raw, source_identity = capture.bound_read(path, native.MAX_ORIGINAL)
    require(bool(raw) and sha(raw) == inventory["xctestrunSHA256"],
            "BUILD_XCTESTRUN_PRODUCT_DIGEST")
    destination = Path(root) / "xctestrun.original"
    saved_pin = original(destination, raw)
    saved, _ = capture.bound_read(destination, native.MAX_ORIGINAL)
    require(saved == raw and saved_pin == {"bytes": len(saved), "sha256": sha(saved)} and
            sha(saved) == inventory["xctestrunSHA256"], "BUILD_XCTESTRUN_ORIGINAL_READBACK")
    require(list(capture.file_identity(path.lstat())) == source_identity,
            "BUILD_XCTESTRUN_SOURCE_CHANGED")


def execute(plan, started, latch):
    require(sys.platform == "darwin" and sys.version_info >= (3, 10), "DARWIN_BUILD_ONLY")
    require(not any(v for k, v in os.environ.items() if k.startswith("GITHUB_")), "LOCAL_BUILD_NOT_HOSTED")
    repo = bundle.owned_root(plan["repo"]); root = Path(plan["root"]); bundle.owned_root(root.parent)
    root.mkdir(mode=0o700); (root / "processes").mkdir(mode=0o700)
    record(root / "plan.original.json", plan); record(root / "profile.original.json", PROFILE)
    original(root / "owner.original.py", Path(__file__).read_bytes())
    hard = started + PROFILE["wholeSeconds"]; active = hard - PROFILE["closingReserveSeconds"]
    result = {"schema": SCHEMA, "status": "FAIL", "profile": PROFILE,
        "builtHarnessCommitSha": plan["source"]["commitSha"], "builtHarnessTree": plan["source"]["treeSha"],
        "projectInputCount": len(plan["projectInputs"]), "executionLocation": "EXISTING_LOCAL_MAC", "startedAt": binding.utc(),
        "testsExecuted": False, "nativeInvocation": False, "compilerRebuilt": False,
        "processes": [], "error": None, "finalizationErrors": [], "sourceUnchanged": False,
        "toolsUnchanged": False, "firstInterruption": None}
    before = None; locks = []; stop = threading.Event(); watcher = None; minimum = None
    tools_before = {}; copied = root / "project-inputs"; managed = None
    def capacity():
        nonlocal minimum
        free = shutil.disk_usage("/System/Volumes/Data").free
        minimum = free if minimum is None else min(minimum, free)
        require(free >= PROFILE["liveOSReserveBytes"], "BUILD_ORIGINAL_OS_RESERVE")
        return free
    def command(label, argv, seconds):
        capacity(); end = min(active - 8, time.monotonic() + seconds)
        require(end > time.monotonic(), "BUILD_CLOSING_RESERVE")
        folder = root / "processes" / label; folder.mkdir(mode=0o700)
        observed = details = None; last = {}
        def journal(event, values):
            last.clear(); last.update(values); record(folder / (event + ".original.json"), values)
        try:
            with (folder / "stdout.original").open("xb") as out, (folder / "stderr.original").open("xb") as err:
                observed, details = capture.capture(argv, max(0, end-time.monotonic()),
                    output=out, error_output=err, execution_deadline=end, hard_deadline=end+8, journal=journal)
        finally:
            row = {"label": label, "argv": argv, "observation": observed, "process": details or last,
                "declaredSeconds": seconds, "executionDeadlineMonotonic": end,
                "cleanupDeadlineMonotonic": end+8, "firstInterruption": latch.reason}
            record(folder / "result.original.json", row); result["processes"].append(row)
        require(observed and observed["result"] == "PASS" and observed["exitCode"] == 0,
                "BUILD_COMMAND_" + label)
        require(details["cleanupParentReaped"] is True and details["groupPresentAfterCleanup"] is False and
                all(details[k]["eof"] is True and details[k]["overflow"] is False for k in ("stdout", "stderr")),
                "BUILD_ORIGINAL_GROUP_STREAM_CLOSURE")
        capacity()
        return read(folder / "stdout.original")
    try:
        for name in ("macStorageTool", "macStorageImplementation", "xcodegenTool", "pythonTool"):
            data = tool_bytes(plan[name]); tools_before[name] = {"bytes": len(data), "sha256": sha(data)}
            original(root / (name + ".original"), data)
        require(Path(plan["pythonTool"]["path"]).resolve() == Path(sys.executable).resolve(),
                "ACTUAL_BOUND_PYTHON")
        for path, digest in HELPERS.items():
            require(sha(read(repo / path, 2*1024**2)) == digest, "UNCHANGED_QUALIFIED_BUILD_HELPER")
        # Existing policy locks. The managed wrapper acquires its own copied
        # project workspace lock; this separate source lock protects read custody.
        state = Path("/Users/m1/.local/state/mac-storage")
        for path, mode in ((state / "maintenance.lock", fcntl.LOCK_SH),
            (Path("/Users/m1/caches/.scaleway-cache-maintenance.lock"), fcntl.LOCK_SH),
            (state / "locks" / (sha(str(repo).encode())[:24] + ".workspace.lock"), fcntl.LOCK_EX)):
            require(path.is_file() and not path.is_symlink(), "EXISTING_BUILD_LOCK")
            handle = path.open("r+")
            try: fcntl.flock(handle.fileno(), mode | fcntl.LOCK_NB)
            except BaseException: handle.close(); raise
            locks.append(handle)
        free = capacity()
        require(free >= PROFILE["incrementalEstimateBytes"] + PROFILE["managedMarginBytes"],
                "ACTUAL_INCREMENTAL_PLUS_MANAGED_MARGIN")
        result["freeBefore"] = free
        vm = command("memory-admission", ["/usr/bin/vm_stat"], 5)
        page = int(re.search(rb"page size of ([0-9]+) bytes", vm).group(1))
        fields = {}
        for line in vm.decode().splitlines()[1:]:
            if ":" in line:
                name, text = line.split(":", 1); text = text.strip().rstrip(".")
                if text.isdigit(): fields[name] = int(text)
        memory = sum(fields[n] for n in ("Pages free", "Pages inactive", "Pages speculative")) * page
        require(memory >= PROFILE["ramAdmissionBytes"], "BUILD_RAM_ADMISSION")
        result["availableMemoryEstimateBytes"] = memory
        version = command("xcode-version", ["/usr/bin/xcodebuild", "-version"], 15).decode()
        require(version.splitlines()[0].startswith("Xcode 27"), "EXISTING_XCODE27")
        result["xcodeVersion"] = version
        before = binding.source_inventory(repo, plan["source"]["commitSha"],
            root / "source-before", list(plan["projectInputs"]) + CRITICAL)
        require(before["tree"] == plan["source"]["treeSha"] and before["completeTrackedSource"] is True,
                "ACTUAL_WHOLE_BUILD_SOURCE")
        actual = {p: row for p, row in before["files"].items() if p.startswith(PROJECT)}
        require(actual == plan["projectInputs"], "EXACT_ENTIRE_PROJECT_INPUTS")
        result["sourceBeforeSHA256"] = sha(read(root / "source-before/snapshot.original.json", 4*1024**2))
        copied.mkdir(mode=0o700)
        for path, pin in sorted(actual.items()):
            data = read(repo / path, 2*1024**2)
            require(len(data) == pin["bytes"] and sha(data) == pin["sha256"], "PROJECT_INPUT_CHANGED")
            target = copied / path.removeprefix(PROJECT)
            target.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
            original(target, data); os.chmod(target, 0o755 if pin["mode"] == "100755" else 0o644)
        record(root / "compiled-inputs.actual.original.json", actual)
        def monitor():
            while not stop.wait(1):
                try: capacity()
                except BaseException:
                    os.kill(os.getpid(), signal.SIGTERM); return
        watcher = threading.Thread(target=monitor, daemon=True); watcher.start()
        common = ["--workspace", str(copied), "--project", "CherriSimulatorQAReceiver",
                  "--profile", "complete149-receiver"]
        for path in sorted(actual):
            common += ["--dependency-file", str(copied / path.removeprefix(PROJECT))]
        storage = plan["macStorageTool"]["path"]
        plan_raw = command("managed-plan", [storage, "plan", *common], 20)
        original(root / "managed-plan.original.json", plan_raw)
        managed = old.library.strict_json(plan_raw)
        require(managed["workspace"] == str(copied) and
                managed["project"] == "CherriSimulatorQAReceiver" and
                managed["profile"] == "complete149-receiver", "EXACT_MANAGED_BUILD_SCOPE")
        for name, parent in (("derived", "derived"), ("sources", "sources"), ("packages", "packages")):
            p = Path(managed[name])
            require(p.parent == Path("/Users/m1/caches/managed") / parent and
                    re.fullmatch("[0-9a-f]{24}", p.name), "EXACT_MANAGED_OUTPUT_ROOT")
        # This is a fresh project path, so neither a previous build nor another
        # owner can silently supply the compiled output.
        require(not Path(managed["derived"]).exists(), "CREATE_ONLY_MANAGED_DERIVED_OUTPUT")
        command("xcodegen", [plan["xcodegenTool"]["path"], "generate",
                            "--spec", str(copied / "project.yml")], 30)
        generated = copied / "CherriSimulatorQA.xcodeproj"
        require(generated.is_dir() and not generated.is_symlink(), "GENERATED_RECEIVER_PROJECT")
        command("xcodebuild", [storage, "build", *common, "--need-gib", "1", "--margin-gib", "2", "--",
            "build-for-testing", "-project", str(generated), "-scheme", "CherriSimulatorQAReceiver",
            "-destination", "generic/platform=iOS Simulator", "CODE_SIGNING_ALLOWED=YES",
            "CODE_SIGNING_REQUIRED=NO", "CODE_SIGN_IDENTITY=-"], PROFILE["buildSeconds"])
        products = Path(managed["derived"]) / "Build/Products"
        xct = list(products.glob("*.xctestrun")); require(len(xct) == 1, "ONE_ACTUAL_XCTESTRUN")
        receiver = products / "Debug-iphonesimulator/CherriSimulatorQAReceiver.app"
        runner = products / "Debug-iphonesimulator/CherriSimulatorQAUITests-Runner.app"
        for label, path in (("receiver", receiver), ("runner", runner)):
            command("codesign-verify-" + label, ["/usr/bin/codesign", "--verify", "--deep", "--strict", str(path)], 20)
        inventory = native.test_products_inventory(xct[0])
        retain_xctestrun(root, xct[0], inventory)
        result["productInventory"] = record(root / "build-products.original.json", inventory)
        result["receiverImage"] = record(root / "receiver-image.original.json",
                                         native.differential.receiver_image_inventory(receiver))
        result.update(receiverApp=str(receiver), xctestrun=str(xct[0]),
            productFiles=len(inventory["files"]), productBytes=inventory["bytes"],
            managedPlan=managed, managedPlanSHA256=sha(plan_raw), status="BUILD_VALIDATED")
    except BaseException as error:
        result["error"] = {"type": type(error).__name__, "message": str(error)[:1200]}
    finally:
        stop.set()
        if watcher is not None: watcher.join(timeout=2)
        signal.setitimer(signal.ITIMER_REAL, max(.001, hard-time.monotonic()))
        if before is not None:
            try:
                after = binding.source_inventory(repo, plan["source"]["commitSha"],
                    root / "source-after", list(plan["projectInputs"]) + CRITICAL)
                require(after == before, "BUILD_SOURCE_CHANGED")
                result["sourceAfterSHA256"] = sha(read(root / "source-after/snapshot.original.json", 4*1024**2))
                result["sourceUnchanged"] = True
            except BaseException as error:
                result["finalizationErrors"].append("source:" + type(error).__name__ + ":" + str(error)[:600])
        try:
            for name, info in tools_before.items():
                data = tool_bytes(plan[name])
                require({"bytes": len(data), "sha256": sha(data)} == info, "BUILD_TOOLS_CHANGED")
            result["toolsUnchanged"] = len(tools_before) == 4
            if copied.exists():
                for path, pin in plan["projectInputs"].items():
                    data = read(copied / path.removeprefix(PROJECT), 2*1024**2)
                    require(len(data) == pin["bytes"] and sha(data) == pin["sha256"], "COPIED_BUILD_SOURCE_CHANGED")
                result["copiedProjectInputsUnchanged"] = True
        except BaseException as error:
            result["finalizationErrors"].append("inputs:" + type(error).__name__ + ":" + str(error)[:600])
        for handle in reversed(locks):
            try: fcntl.flock(handle.fileno(), fcntl.LOCK_UN); handle.close()
            except BaseException as error:
                result["finalizationErrors"].append("lock:" + type(error).__name__ + ":" + str(error)[:400])
        result.update(firstInterruption=latch.reason, minimumDataFreeBytes=minimum,
            freeAfter=shutil.disk_usage("/System/Volumes/Data").free,
            elapsedSeconds=time.monotonic()-started, completedAt=binding.utc())
        if (result["error"] or result["finalizationErrors"] or latch.reason or
            time.monotonic() >= hard or not result["sourceUnchanged"] or not result["toolsUnchanged"]):
            result["status"] = "FAIL"
        pin = record(root / "result.original.json", result)
        print(json.dumps({"status": result["status"], "receipt": str(root / "result.original.json"),
                          **pin, "nativeInvocation": False, "testsExecuted": False}))
    return 0 if result["status"] == "BUILD_VALIDATED" else 1


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__); parser.add_argument("--plan", required=True)
    args = parser.parse_args(argv)
    require(signal.getitimer(signal.ITIMER_REAL) == (0., 0.), "NO_FOREIGN_BUILD_TIMER")
    started = time.monotonic(); latch = old.InterruptionLatch()
    previous = {sig: signal.getsignal(sig) for sig in (signal.SIGALRM, signal.SIGTERM, signal.SIGINT)}
    def cancel(sig, frame): latch.interrupt("COMPLETE_HARNESS_SIGNAL_" + str(sig))
    for sig in previous: signal.signal(sig, cancel)
    signal.setitimer(signal.ITIMER_REAL, PROFILE["wholeSeconds"]-PROFILE["closingReserveSeconds"])
    try:
        plan = validate_plan(old.library.strict_json(read(args.plan, 4*1024**2)))
        return execute(plan, started, latch)
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0)
        for sig, handler in previous.items(): signal.signal(sig, handler)


if __name__ == "__main__":
    raise SystemExit(main())
