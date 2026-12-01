"""Pinned single-process Sentinel entry for the local complete-cohort owner.

Replace only SELECTION_JSON's None literal with one canonical JSON string.
The full resulting source is the provider request.content original. No file is
created, no child is spawned and no credential is read in this preflight.
The exec replacement and outer owner share the provider's original whole cap.
"""
from __future__ import annotations
import hashlib
import json
import math
import os
import pwd
from pathlib import Path
import re
import signal
import stat
import sys
import time

SELECTION_JSON = None
SCHEMA = "cherri-native-complete-sentinel-launch-selection/1"
PREFLIGHT_SECONDS = 10
WHOLE_SECONDS = {"case": 1240, "dedicated53": 1240, "build": 820}
KEYS = {"schema", "kind", "hostId", "linkId", "providerTimeoutSeconds",
        "sourceCommitSha", "runId", "runNonce", "invocationPlanFile",
        "outerSource", "pythonExecutable"}
PIN_KEYS = {"path", "bytes", "sha256"}
HOST = "host_4b47bdb65d00e49d"
LINK = "link_6b05f2866b80819186b74f8c85154eac"


def require(value, code):
    if not value: raise ValueError(code)


def strict_json(raw):
    def pairs(rows):
        result = {}
        for key, value in rows:
            require(key not in result, "DUPLICATE_LAUNCH_KEY")
            result[key] = value
        return result
    def constant(value): raise ValueError("NONFINITE_LAUNCH_JSON")
    return json.loads(raw, object_pairs_hook=pairs, parse_constant=constant)


def selection(raw):
    require(type(raw) is str and len(raw.encode()) <= 16384, "BOUND_LAUNCH_SELECTION")
    value = strict_json(raw)
    require(type(value) is dict and set(value) == KEYS and value["schema"] == SCHEMA,
            "EXACT_LAUNCH_SELECTION")
    require(value["kind"] in WHOLE_SECONDS and
            type(value["providerTimeoutSeconds"]) is int and
            value["providerTimeoutSeconds"] == WHOLE_SECONDS[value["kind"]] and
            value["hostId"] == HOST and value["linkId"] == LINK, "BOUND_PROVIDER_ROUTE")
    for field, pattern in (("sourceCommitSha", "[0-9a-f]{40}"),
                           ("runId", "[A-Za-z0-9_-]{1,64}"), ("runNonce", "[0-9a-f]{32}")):
        require(type(value[field]) is str and re.fullmatch(pattern, value[field]), "BOUND_LAUNCH_CONTEXT")
    require(value["runNonce"] != "0"*32, "FRESH_LAUNCH_NONCE")
    require(raw == json.dumps(value, ensure_ascii=True, allow_nan=False, sort_keys=True,
                              separators=(",", ":")), "CANONICAL_LAUNCH_SELECTION")
    return value


def file_identity(st):
    return (st.st_dev, st.st_ino, st.st_mode, st.st_size, st.st_mtime_ns, st.st_ctime_ns)


def pinned(pin, limit, keep=False, allow_symlink=False):
    require(type(pin) is dict and set(pin) == PIN_KEYS and
            type(pin["path"]) is str and "\0" not in pin["path"] and
            "\n" not in pin["path"], "EXACT_LAUNCH_PIN")
    path = Path(pin["path"])
    require(path.is_absolute() and ".." not in path.parts and
            (allow_symlink or not path.is_symlink()), "LAUNCH_PIN_PATH")
    require(type(pin["bytes"]) is int and 0 < pin["bytes"] <= limit and
            type(pin["sha256"]) is str and re.fullmatch("[0-9a-f]{64}", pin["sha256"]),
            "LAUNCH_PIN_BOUNDS")
    with path.open("rb") as stream:
        before = os.fstat(stream.fileno())
        require(stat.S_ISREG(before.st_mode) and before.st_size == pin["bytes"], "LAUNCH_REGULAR_PIN")
        digest, size, pieces = hashlib.sha256(), 0, []
        while True:
            block = stream.read(1024*1024)
            if not block: break
            size += len(block); require(size <= limit, "LAUNCH_PIN_READ_BOUND")
            digest.update(block)
            if keep: pieces.append(block)
        require(file_identity(os.fstat(stream.fileno())) == file_identity(before), "LAUNCH_PIN_READ_CHANGED")
    require(size == pin["bytes"] and digest.hexdigest() == pin["sha256"] and
            file_identity(path.stat()) == file_identity(before), "LAUNCH_PIN_CHANGED")
    return b"".join(pieces) if keep else None, file_identity(before)


def drop_to_mac_owner():
    """Use the existing ordinary Mac account, including its real home context."""
    require(sys.platform == "darwin", "ACTUAL_MAC_PLATFORM")
    account = pwd.getpwnam("m1")
    require((account.pw_uid, account.pw_gid, account.pw_dir) == (501, 20, "/Users/m1"),
            "EXACT_EXISTING_MAC_ACCOUNT")
    require(os.getuid() == os.geteuid() and os.geteuid() in (0, 501), "AUTHORIZED_LAUNCH_IDENTITY")
    if os.geteuid() == 0:
        os.initgroups("m1", 20)
        os.setgid(20)
        os.setuid(501)
    require((os.getuid(), os.geteuid(), os.getgid(), os.getegid()) == (501, 501, 20, 20),
            "ACTUAL_MAC_OWNER")
    os.environ["HOME"] = account.pw_dir
    os.environ["USER"] = os.environ["LOGNAME"] = "m1"


def launch(raw=SELECTION_JSON):
    require(signal.getitimer(signal.ITIMER_REAL) == (0., 0.), "NO_FOREIGN_LAUNCH_TIMER")
    started = time.clock_gettime(time.CLOCK_MONOTONIC)
    old = signal.getsignal(signal.SIGALRM)
    def interrupted(sig, frame): raise TimeoutError("LAUNCH_PREFLIGHT_DEADLINE")
    signal.signal(signal.SIGALRM, interrupted)
    signal.setitimer(signal.ITIMER_REAL, PREFLIGHT_SECONDS)
    try:
        value = selection(raw)
        drop_to_mac_owner()
        plan_raw, plan_stat = pinned(value["invocationPlanFile"], 4*1024**2, keep=True)
        _, outer_stat = pinned(value["outerSource"], 2*1024**2)
        _, python_stat = pinned(value["pythonExecutable"], 64*1024**2, allow_symlink=True)
        plan = strict_json(plan_raw)
        require(type(plan) is dict and plan.get("schema") == "cherri-native-complete-invocation-plan/1" and
                plan.get("kind") == value["kind"] and
                all(plan.get(k) == value[k] for k in ("sourceCommitSha", "runId", "runNonce", "pythonExecutable")),
                "LAUNCH_PLAN_CONTEXT")
        repo = Path(plan["repo"])
        require(repo.is_absolute() and str(repo).startswith("/Users/m1/") and
                ".." not in repo.parts and not repo.is_symlink() and
                Path(value["outerSource"]["path"]) == repo / "tools/shortcuts-simulator-qa/native_complete_case_job.py" and
                value["invocationPlanFile"]["path"].startswith("/Users/m1/"),
                "BOUND_OUTER_AND_PLAN_PATHS")
        python = value["pythonExecutable"]["path"]
        require(python.startswith("/opt/homebrew/") and os.access(python, os.X_OK), "ACTUAL_PINNED_HOMEBREW_PYTHON")
        require(all(file_identity(Path(pin["path"]).stat()) == before for pin, before in (
                    (value["invocationPlanFile"], plan_stat), (value["outerSource"], outer_stat),
                    (value["pythonExecutable"], python_stat))), "LAUNCH_FINAL_INPUT_IDENTITIES")
        require(math.isfinite(started) and 0 <= time.clock_gettime(time.CLOCK_MONOTONIC)-started < PREFLIGHT_SECONDS,
                "LAUNCH_PREFLIGHT_AVAILABLE")
        argv = [python, "-B", value["outerSource"]["path"], "--plan", value["invocationPlanFile"]["path"],
                "--launcher-started-monotonic", repr(started)]
        signal.setitimer(signal.ITIMER_REAL, 0)
        os.execv(python, argv)
        raise AssertionError("EXEC_RETURNED")
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0)
        signal.signal(signal.SIGALRM, old)


if __name__ == "__main__":
    launch()
