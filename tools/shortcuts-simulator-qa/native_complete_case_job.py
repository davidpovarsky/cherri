"""One independently captured local complete-cohort owner invocation.

The authenticated Sentinel request/job/terminal and this qualified child
capture are separate from all case self-reports. This adapter never retries,
selects a substitute plan, signs, imports or runs a workflow itself.
"""
from __future__ import annotations
import argparse
import importlib
import json
import math
import os
from pathlib import Path
import re
import signal
import sys
import time

SCHEMA = "cherri-native-complete-owned-invocation/1"
SOURCE_HELPER_SHA256 = "65148ffb9d2df8fd83c2887d1e56060d96ff2e7a978b9718753b74ab6ffdc24e"
PLAN_KEYS = {"schema", "kind", "root", "sourceCommitSha", "repo", "ownerSource",
             "planOriginal", "pythonExecutable", "helperSource", "runId", "runNonce"}
PROFILES = {
    "case": {"wholeSeconds": 1240, "childSeconds": 1200, "cleanupSeconds": 8,
             "finalReserveSeconds": 20, "streamBytesPerChannel": 2*1024**2},
    "dedicated53": {"wholeSeconds": 1240, "childSeconds": 1200, "cleanupSeconds": 8,
                    "finalReserveSeconds": 20, "streamBytesPerChannel": 2*1024**2},
    "build": {"wholeSeconds": 820, "childSeconds": 780, "cleanupSeconds": 8,
              "finalReserveSeconds": 20, "streamBytesPerChannel": 2*1024**2}}


def require(condition, code):
    if not condition: raise ValueError(code)


def digest(data):
    import hashlib
    return hashlib.sha256(data).hexdigest()


def pinned(value, maximum):
    require(type(value) is dict and set(value) == {"path", "bytes", "sha256"}, "EXACT_INVOCATION_PIN")
    path = Path(value["path"])
    require(path.is_absolute() and ".." not in path.parts and path.is_file(), "INVOCATION_PIN_PATH")
    require(type(value["bytes"]) is int and 0 <= value["bytes"] <= maximum and
            type(value["sha256"]) is str and re.fullmatch("[0-9a-f]{64}", value["sha256"]), "INVOCATION_PIN")
    with path.open("rb") as stream: data = stream.read(maximum + 1)
    require(len(data) == value["bytes"] and digest(data) == value["sha256"], "INVOCATION_INPUT_CHANGED")
    return data


def write(root, name, data):
    path = root / name
    with path.open("xb") as stream:
        stream.write(data); stream.flush(); os.fsync(stream.fileno())
    return {"path": name, "bytes": len(data), "sha256": digest(data)}


def record(root, name, value):
    return write(root, name, (json.dumps(value, sort_keys=True, indent=2, allow_nan=False) + "\n").encode())


def invoke(plan, started, latch):
    require(type(plan) is dict and set(plan) == PLAN_KEYS and
            plan["schema"] == "cherri-native-complete-invocation-plan/1", "INVOCATION_PLAN")
    require(plan["kind"] in PROFILES and re.fullmatch("[0-9a-f]{40}", plan["sourceCommitSha"]) and
            re.fullmatch("[A-Za-z0-9_-]{1,64}", plan["runId"]) and
            re.fullmatch("[0-9a-f]{32}", plan["runNonce"]) and plan["runNonce"] != "0"*32,
            "INVOCATION_CONTEXT")
    profile = PROFILES[plan["kind"]]; hard = started + profile["wholeSeconds"]
    repo, root = Path(plan["repo"]), Path(plan["root"])
    require(sys.platform == "darwin" and repo.is_dir() and not repo.is_symlink() and
            root.is_absolute() and str(root).startswith("/Users/m1/") and ".." not in root.parts and
            root.parent.is_dir() and not root.parent.is_symlink() and not root.exists() and
            repo not in root.parents, "NEW_LOCAL_INVOCATION_SCOPE")
    require(not any(value for key, value in os.environ.items() if key.startswith("GITHUB_")),
            "LOCAL_NOT_GITHUB")
    root.mkdir(mode=0o700)
    result = {"schema": SCHEMA, "kind": plan["kind"], "status": "FAIL",
        "sourceCommitSha": plan["sourceCommitSha"], "ownerSource": plan["ownerSource"],
        "planOriginal": plan["planOriginal"], "helperSource": plan["helperSource"],
        "profile": profile, "runId": plan["runId"], "runNonce": plan["runNonce"],
        "startedUTC": None, "completedUTC": None, "observation": None, "process": None,
        "stdout": None, "stderr": None, "firstInterruption": None, "error": None}
    record(root, "invocation-plan.original.json", plan)
    write(root, "invocation-owner.original.py", Path(__file__).read_bytes())
    last = {}
    try:
        qa = repo / "tools/shortcuts-simulator-qa"
        expected = qa / {"case": "native_complete_cohort_owner.py",
                         "dedicated53": "native_dedicated53_case_owner.py",
                         "build": "native_complete_harness_build.py"}[plan["kind"]]
        require(Path(plan["ownerSource"]["path"]) == expected and
                Path(plan["helperSource"]["path"]) == qa / "project_prerequisite_observation.py" and
                plan["helperSource"]["sha256"] == SOURCE_HELPER_SHA256, "EXACT_OWNER_HELPER_PATHS")
        owner_raw = pinned(plan["ownerSource"], 2*1024**2)
        plan_raw = pinned(plan["planOriginal"], 4*1024**2)
        helper_raw = pinned(plan["helperSource"], 2*1024**2)
        python_raw = pinned(plan["pythonExecutable"], 64*1024**2)
        require(Path(plan["pythonExecutable"]["path"]).resolve() == Path(sys.executable).resolve(),
                "ACTUAL_INVOCATION_PYTHON")
        child_plan = json.loads(plan_raw)
        child_source = child_plan["controllerCommitSha"] if plan["kind"] in ("case", "dedicated53") else child_plan["source"]["commitSha"]
        require(child_source == plan["sourceCommitSha"], "CHILD_SOURCE_JOIN")
        if plan["kind"] in ("case", "dedicated53"):
            require(child_plan["runId"] == plan["runId"] and child_plan["runNonce"] == plan["runNonce"],
                    "CHILD_FRESH_CASE_JOIN")
        write(root, "child-owner.original.py", owner_raw)
        write(root, "child-plan.original.json", plan_raw)
        write(root, "capture-helper.original.py", helper_raw)
        sys.path.insert(0, str(qa)); sys.dont_write_bytecode = True
        capture = importlib.import_module("project_prerequisite_observation")
        require(Path(capture.__file__).resolve() == Path(plan["helperSource"]["path"]).resolve(), "LOADED_CAPTURE")
        argv = [plan["pythonExecutable"]["path"], "-B", str(expected), "--plan", plan["planOriginal"]["path"]]
        result["argv"] = argv; result["startedUTC"] = capture.utc() if hasattr(capture, "utc") else __import__("datetime").datetime.now(__import__("datetime").timezone.utc).isoformat()
        def journal(event, details):
            last.clear(); last.update(details)
            record(root, "process-" + event + ".original.json", details)
        end = min(hard-profile["finalReserveSeconds"]-profile["cleanupSeconds"],
                  time.monotonic()+profile["childSeconds"])
        require(end > time.monotonic(), "INVOCATION_TIME_ADMISSION")
        with (root / "stdout.original").open("xb") as out, (root / "stderr.original").open("xb") as err:
            observed, process = capture.capture(argv, end-time.monotonic(), output=out, error_output=err,
                execution_deadline=end, hard_deadline=end+8,
                stream_limit=profile["streamBytesPerChannel"], journal=journal)
        result.update(observation=observed, process=process)
        require(observed["result"] == "PASS" and observed["exitCode"] == 0 and
                process["cleanupParentReaped"] is True and process["groupPresentAfterCleanup"] is False and
                all(process[k]["eof"] is True and process[k]["overflow"] is False for k in ("stdout", "stderr")),
                "ORIGINAL_CHILD_INVOCATION_CLOSURE")
        require(pinned(plan["ownerSource"], 2*1024**2) == owner_raw and
                pinned(plan["planOriginal"], 4*1024**2) == plan_raw and
                pinned(plan["helperSource"], 2*1024**2) == helper_raw and
                pinned(plan["pythonExecutable"], 64*1024**2) == python_raw, "INVOCATION_SOURCE_CHANGED")
        result["status"] = "PASS"
    except BaseException as error:
        result["error"] = {"type": type(error).__name__, "message": str(error)[:1200]}
    finally:
        result["process"] = result["process"] or last
        for key in ("stdout", "stderr"):
            p = root / (key + ".original")
            if p.is_file():
                data = p.read_bytes(); require(len(data) <= profile["streamBytesPerChannel"], "COMPLETE_OUTER_STREAM")
                result[key] = {"path": p.name, "bytes": len(data), "sha256": digest(data)}
        result.update(completedUTC=__import__("datetime").datetime.now(__import__("datetime").timezone.utc).isoformat(),
            elapsedSeconds=time.monotonic()-started, firstInterruption=latch["reason"])
        if latch["reason"] or time.monotonic() >= hard: result["status"] = "FAIL"
        pin = record(root, "result.original.json", result)
        print(json.dumps({"schema": "cherri-native-complete-invocation-output/1",
                          "status": result["status"], "kind": plan["kind"],
                          "result": dict(pin, path=str(root/"result.original.json")),
                          "runId": plan["runId"], "runNonce": plan["runNonce"]}))
    return 0 if result["status"] == "PASS" else 1


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__); parser.add_argument("--plan", required=True)
    parser.add_argument("--launcher-started-monotonic", type=float)
    args = parser.parse_args(argv)
    require(signal.getitimer(signal.ITIMER_REAL) == (0., 0.), "NO_FOREIGN_INVOCATION_TIMER")
    entered = time.monotonic()
    # The provider and selected interpreter may have different Python monotonic epochs.
    # Sample local time first, then debit the complete shared-kernel elapsed interval.
    launcher_elapsed = (0. if args.launcher_started_monotonic is None else
                        time.clock_gettime(time.CLOCK_MONOTONIC)-args.launcher_started_monotonic)
    started = entered-launcher_elapsed
    require(math.isfinite(started) and math.isfinite(launcher_elapsed) and
            0 <= launcher_elapsed < 10, "BOUNDED_LAUNCHER_PREFLIGHT")
    latch = {"reason": None}
    previous = {sig: signal.getsignal(sig) for sig in (signal.SIGALRM, signal.SIGTERM, signal.SIGINT)}
    def interrupt(sig, frame):
        if latch["reason"] is not None: return
        latch["reason"] = "INVOCATION_SIGNAL_" + str(sig); signal.setitimer(signal.ITIMER_REAL, 0)
        raise TimeoutError(latch["reason"])
    for sig in previous: signal.signal(sig, interrupt)
    signal.setitimer(signal.ITIMER_REAL, 10)
    try:
        with Path(args.plan).open("rb") as stream: raw = stream.read(4*1024**2+1)
        require(len(raw) <= 4*1024**2, "INVOCATION_PLAN_SIZE")
        plan = json.loads(raw); require(plan.get("kind") in PROFILES, "INVOCATION_KIND")
        signal.setitimer(signal.ITIMER_REAL, max(.001, started+PROFILES[plan["kind"]]["wholeSeconds"]-time.monotonic()))
        return invoke(plan, started, latch)
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0)
        for sig, handler in previous.items(): signal.signal(sig, handler)


if __name__ == "__main__":
    raise SystemExit(main())
