"""One source-pinned Actions descriptor Go test; no native or general suite."""

import collections
import datetime
import hashlib
import json
import os
from pathlib import Path
import resource
import shutil
import signal
import subprocess
import sys
import time

SOURCE_SHA = "b7e629b5fc1c810bfa37a0767b261ef9ca8993fe"
SOURCE_TREE = "dd7a79513963b366e84bf28cac5bebcc8e23ab46"
BRANCH = "probe/cherri-actions-descriptor-b7e629b5-20261129-01"
TEST = "TestP15ActionsAppNineIntentEvidenceAndKnownDescriptors"
INTENTS = ("CreateColorImageIntent", "IsLocationServicesEnabledIntent", "PickColorIntent")


def digest(data):
    return hashlib.sha256(data).hexdigest()


def verify_events(path):
    events = [json.loads(line) for line in path.read_text().splitlines() if line]
    leaves = {
        f"{TEST}/{intent}/Actions-4.0.1-{intent}/{fmt}/{fidelity}/{mode}"
        for intent in INTENTS for fmt in (1, 2)
        for fidelity in ("hybrid", "lossless") for mode in ("legacy", "v2")
    }
    expected = {TEST, *(f"{TEST}/{intent}" for intent in INTENTS), *leaves}
    runs = collections.Counter(e["Test"] for e in events if e.get("Action") == "run" and "Test" in e)
    passes = collections.Counter(e["Test"] for e in events if e.get("Action") == "pass" and "Test" in e)
    assert runs == passes == collections.Counter({name: 1 for name in expected}), "missing, extra, repeated, skipped or unexecuted named test"
    assert not any(e.get("Action") in ("fail", "skip") for e in events), "Go failure or skip event"
    package_pass = [e for e in events if e.get("Action") == "pass" and "Test" not in e]
    assert len(package_pass) == 1 and package_pass[0]["Package"] == "github.com/electrikmilk/cherri"
    specimens = []
    for event in events:
        output = event.get("Output", "")
        marker = "P15_NATIVE_SPECIMEN:"
        if marker in output:
            record = json.loads(output.split(marker, 1)[1].strip())
            assert event.get("Test") in leaves
            assert record["exact_tree"] is True and record["runtime_observed"] is False and record["action_count"] == 3
            specimens.append(record)
    expected_specimens = {
        (f"Actions-4.0.1-{intent}", fmt, fidelity, mode)
        for intent in INTENTS for fmt in (1, 2)
        for fidelity in ("hybrid", "lossless") for mode in ("legacy", "v2")
    }
    assert len(specimens) == 24
    assert {(r["name"], r["format"], r["fidelity"], r["mode"]) for r in specimens} == expected_specimens
    return {"namedParentPassed": TEST, "intentSubtestsPassed": 3, "roundtripSubtestsPassed": 24,
            "namedRunEvents": len(runs), "namedPassEvents": len(passes), "specimens": specimens}


def main():
    workspace = Path(os.environ["GITHUB_WORKSPACE"])
    source = workspace / "source"
    controller = workspace / "controller"
    out = Path(os.environ["RUNNER_TEMP"]) / "cherri-actions-descriptor-b7e629b5"
    out.mkdir(exist_ok=False)
    shutil.copyfile(__file__, out / "owner.original.py")
    shutil.copyfile(controller / ".github/workflows/p10r15-actions-descriptor-focused.yml", out / "workflow.original.yml")
    started = time.monotonic()
    deadline = started + 540
    processes = []
    result = {"schema": "cherri-actions-descriptor-focused-go/1", "status": "FAILED",
              "source": SOURCE_SHA, "tree": SOURCE_TREE, "test": TEST,
              "runId": os.environ.get("GITHUB_RUN_ID"), "attempt": os.environ.get("GITHUB_RUN_ATTEMPT"),
              "controller": os.environ.get("GITHUB_SHA"), "nativeExecuted": False,
              "fullSuiteExecuted": False, "privateCorpusUsed": False}
    common_env = dict(os.environ, GOTOOLCHAIN="local", GOENV="off", GOWORK="off",
                      GOFLAGS="-p=2 -mod=readonly", GOMAXPROCS="2")

    def run(label, argv, cwd=source, seconds=20, env=None):
        remaining = deadline - time.monotonic()
        assert remaining > 0, "owner deadline expired"
        begin = datetime.datetime.now(datetime.timezone.utc).isoformat()
        tick = time.monotonic()
        stdout = out / (label + ".stdout.original")
        stderr = out / (label + ".stderr.original")
        with stdout.open("wb") as so, stderr.open("wb") as se:
            proc = subprocess.Popen(argv, cwd=cwd, env=env or common_env, stdout=so, stderr=se, start_new_session=True)
            timed_out = False
            try:
                code = proc.wait(timeout=min(seconds, remaining))
            except subprocess.TimeoutExpired:
                timed_out = True
                os.killpg(proc.pid, signal.SIGKILL)
                code = proc.wait(timeout=5)
        try:
            os.killpg(proc.pid, 0)
            group_survived = True
            os.killpg(proc.pid, signal.SIGKILL)
        except ProcessLookupError:
            group_survived = False
        receipt = {"label": label, "argv": argv, "cwd": str(cwd), "pid": proc.pid,
                   "startedUTC": begin, "elapsedSeconds": time.monotonic() - tick,
                   "exitCode": code, "timedOut": timed_out, "parentReaped": True,
                   "groupSurvivedParent": group_survived,
                   "goEnvironment": {k: (env or common_env).get(k) for k in ("GOTOOLCHAIN", "GOENV", "GOWORK", "GOFLAGS", "GOMAXPROCS", "GOPROXY", "GOSUMDB")},
                   "stdout": {"bytes": stdout.stat().st_size, "sha256": digest(stdout.read_bytes())},
                   "stderr": {"bytes": stderr.stat().st_size, "sha256": digest(stderr.read_bytes())}}
        (out / (label + ".process.original.json")).write_text(json.dumps(receipt, indent=2) + "\n")
        processes.append(receipt)
        assert code == 0 and not timed_out and not group_survived, f"{label} exited {code}; timeout={timed_out}; surviving group={group_survived}"
        return stdout.read_bytes()

    def snapshot(label):
        head = run(label + "-head", ["git", "rev-parse", "HEAD"]).decode().strip()
        tree = run(label + "-tree", ["git", "rev-parse", "HEAD^{tree}"]).decode().strip()
        dirty = run(label + "-status", ["git", "status", "--porcelain=v1", "--untracked-files=all"]).decode()
        assert head == SOURCE_SHA and tree == SOURCE_TREE and not dirty, "source identity/dirty-state mismatch"
        names = run(label + "-files", ["git", "ls-files", "-z"]).decode().split("\0")
        files = {}
        for name in filter(None, names):
            path = source / name
            data = os.readlink(path).encode() if path.is_symlink() else path.read_bytes()
            files[name] = {"bytes": len(data), "sha256": digest(data)}
        state = {"sha": head, "tree": tree, "dirty": dirty, "files": files}
        raw = (json.dumps(state, sort_keys=True, indent=2) + "\n").encode()
        (out / (label + ".original.json")).write_bytes(raw)
        return digest(raw)

    before = None
    try:
        assert os.environ["GITHUB_REPOSITORY"] == "davidpovarsky/cherri"
        assert os.environ["GITHUB_EVENT_NAME"] == "create" and os.environ["GITHUB_RUN_ATTEMPT"] == "1"
        event = json.loads(Path(os.environ["GITHUB_EVENT_PATH"]).read_text())
        assert event["ref_type"] == "branch" and event["ref"] == BRANCH
        controller_head = run("controller-head", ["git", "rev-parse", "HEAD"], controller).decode().strip()
        assert controller_head == os.environ["GITHUB_SHA"]
        assert not run("controller-status", ["git", "status", "--porcelain=v1", "--untracked-files=all"], controller)
        free = shutil.disk_usage(source).free
        available = int(next(line.split()[1] for line in Path("/proc/meminfo").read_text().splitlines() if line.startswith("MemAvailable:"))) * 1024
        result["admission"] = {"freeBytes": free, "memoryAvailableBytes": available, "cpuCount": os.cpu_count(),
                               "phaseDiskAllowanceBytes": 2 * 1024**3, "osHeadroomBytes": 1024**3}
        assert free >= 3 * 1024**3 and available >= 2 * 1024**3, "insufficient measured focused-build capacity"
        before = snapshot("source-before")
        result["sourceBeforeSHA256"] = before
        go_env = json.loads(run("go-environment", ["go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOMOD", "GOMODCACHE", "GOCACHE"]))
        assert (go_env["GOVERSION"], go_env["GOOS"], go_env["GOARCH"]) == ("go1.24.13", "linux", "arm64")
        assert Path(go_env["GOMOD"]).resolve() == (source / "go.mod").resolve()
        result["go"] = go_env
        module_pins = {name: digest((source / name).read_bytes()) for name in ("go.mod", "go.sum")}
        warm_env = dict(common_env, GOPROXY="https://proxy.golang.org", GOSUMDB="sum.golang.org")
        run("go-mod-download", ["go", "mod", "download", "-json"], seconds=180, env=warm_env)
        run("go-mod-verify", ["go", "mod", "verify"], seconds=30, env=warm_env)
        assert module_pins == {name: digest((source / name).read_bytes()) for name in module_pins}
        run("module-input-diff", ["git", "diff", "--exit-code", "--", "go.mod", "go.sum"])
        result["moduleInputSHA256"] = module_pins
        offline_env = dict(common_env, GOPROXY="off", GOSUMDB="off")
        run("focused-go-test", ["go", "test", "-json", "-count=1", "-parallel=1", "-p=2", "-timeout=120s", "-run", "^" + TEST + "$", "."], seconds=300, env=offline_env)
        result["executed"] = verify_events(out / "focused-go-test.stdout.original")
        result["status"] = "PASS_FOCUSED_GO_TEST"
    except BaseException as error:
        result["error"] = type(error).__name__ + ": " + str(error)
    finally:
        if before is not None:
            try:
                after = snapshot("source-after")
                result["sourceAfterSHA256"] = after
                assert before == after, "tracked source changed during execution"
            except BaseException as error:
                result["status"] = "FAILED"
                result["sourceAfterError"] = type(error).__name__ + ": " + str(error)
        result["processCount"] = len(processes)
        result["processes"] = processes
        result["elapsedSeconds"] = time.monotonic() - started
        result["maxChildRSSKiB"] = resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss
        result["finishedUTC"] = datetime.datetime.now(datetime.timezone.utc).isoformat()
        result["finalFreeBytes"] = shutil.disk_usage(source).free
        result["ownerSHA256"] = digest(Path(__file__).read_bytes())
        (out / "result.original.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({k: result[k] for k in ("status", "source", "test", "elapsedSeconds")}))
    return 0 if result["status"] == "PASS_FOCUSED_GO_TEST" else 1


if __name__ == "__main__":
    sys.exit(main())
