"""NEW canonical tracked 56-gate report supervisor.
The production runner, all 56 definitions, and individual commands are unchanged.
This is report production; native/full-CI acceptance is determined by real outcomes.
"""
from pathlib import Path
from contextlib import contextmanager
import ast
import datetime
import hashlib
import importlib.util
import json
import math
import os
import platform
import re
import shutil
import stat
import sys
import time

START = time.monotonic()
SOURCE = 'a8b50e85b9e16123505edafcf56b8e55ac4cfe41'
SOURCE_TREE = '6ffdef8b2daca4796364047c4cedbfb42be66d38'
SOURCE_PARENTS = ['74a4a63708399959e1452538ae7709bfd5637b80']
SOURCE_FILES = 8629
INPUT_DEPENDENCY_FINGERPRINT = 'b51e801860965caeeeeabfe7c825559c66c9f5da87626e1ab3857514b51464cc'
CONTROLLER_REF = 'refs/heads/probe/cherri-p10r15-canonical56-k0-a8b50e85-20261203'
PURE_CORE_REF_SHA = '141b9cc96cf1df3f9d1593548dc49ae8a46a256a'
WORKFLOW = ".github/workflows/p10r15-canonical56-report.yml"
OWNER_PATH = "tools/ci/canonical56_report/produce.py"
HELPER_PATH = "tools/ci/canonical56_report/owned_source_process.py"
CONTROLLER_PATHS = (WORKFLOW, OWNER_PATH, HELPER_PATH)
REPOSITORY = "davidpovarsky/cherri"
RUNNER_PATH = "tools/p10r3/run_release_gates.py"
REPORT_PATH = "docs/apple-runtime/p10/p10r3-gate-results.json"
REVIEW_PATH = "docs/apple-runtime/p10/r23-protected-ios-review.json"
RUNNER_SHA256 = "9cba82f54ec4fa6715fb8fe7b38c3fa238f96fd45d8ba12d5eb1cedf112bacf3"
R23_VALIDATOR_SHA256 = "e1f6dbceddf6c55aeb0983c8d50155d621157c15776d89b98e02ae707f681b52"
HELPER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
WHOLE_SECONDS = 1200
PRODUCTION_SECONDS = 900
METADATA_SECONDS = 15
READONLY_FETCH_SECONDS = 90
CLEANUP_SECONDS = 8
CLOSING_SECONDS = 60
MAX_FILE_BYTES = 67108864
MAX_ARTIFACT_BYTES = 268435456
MAX_ARTIFACT_MEMBERS = 2048
BLOCKED = {"BLOCKED_EXTERNAL", "BLOCKED_PLATFORM", "BLOCKED_DEVICE", "BLOCKED_SIGNING", "BLOCKED_PERMISSION"}
EXPECTED_IDS = {prefix + str(i).zfill(2) for prefix in ("R", "A") for i in range(1, 29)}

def digest(raw):
    return hashlib.sha256(raw).hexdigest()

def blob(raw):
    return hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw).hexdigest()

def identity(path):
    s = path.lstat()
    return (s.st_dev, s.st_ino, s.st_mode, s.st_uid, s.st_gid, s.st_nlink,
            s.st_size, s.st_mtime_ns, s.st_ctime_ns)

def require(ok, code):
    if not ok:
        raise RuntimeError(code)

def encoded(value):
    return (json.dumps(value, sort_keys=True, ensure_ascii=False, indent=2) + "\n").encode()

def bounded_read(path, budget):
    path = Path(path)
    budget.check()
    before = identity(path)
    require(stat.S_ISREG(before[2]) and not path.is_symlink() and 0 <= before[6] <= MAX_FILE_BYTES,
            "BOUNDED_REGULAR_INPUT")
    chunks, total = [], 0
    with path.open("rb") as stream:
        while True:
            budget.check()
            part = stream.read(1048576)
            if not part:
                break
            total += len(part)
            require(total <= MAX_FILE_BYTES, "INPUT_READ_BOUND")
            chunks.append(part)
    raw = b"".join(chunks)
    require(identity(path) == before and len(raw) == before[6], "INPUT_CHANGED_DURING_READ")
    return raw

def exact_context():
    for value in (SOURCE, SOURCE_TREE, PURE_CORE_REF_SHA):
        require(isinstance(value, str) and re.fullmatch(r"[0-9a-f]{40}", value), "ACTUAL_BOUND_SOURCE_REQUIRED")
    require(isinstance(SOURCE_PARENTS, list) and SOURCE_PARENTS and
            all(re.fullmatch(r"[0-9a-f]{40}", s) for s in SOURCE_PARENTS), "ACTUAL_ORDERED_PARENTS")
    require(isinstance(SOURCE_FILES, int) and SOURCE_FILES > 0 and
            isinstance(INPUT_DEPENDENCY_FINGERPRINT, str) and
            re.fullmatch(r"[0-9a-f]{64}", INPUT_DEPENDENCY_FINGERPRINT), "ACTUAL_C2_FINGERPRINT")
    env = os.environ
    require(env.get("GITHUB_ACTIONS") == "true" and env.get("GITHUB_REPOSITORY") == REPOSITORY and
            env.get("GITHUB_EVENT_NAME") == "create" and env.get("GITHUB_REF") == CONTROLLER_REF and
            env.get("GITHUB_RUN_ATTEMPT") == "1" and
            re.fullmatch(r"[1-9][0-9]*", env.get("GITHUB_RUN_ID", "")), "EXACT_ONCE_CREATE_CONTEXT")
    sha = env.get("GITHUB_SHA", "")
    require(re.fullmatch(r"[0-9a-f]{40}", sha) and env.get("GITHUB_WORKFLOW_SHA") == sha and
            env.get("GITHUB_WORKFLOW_REF") == REPOSITORY + "/" + WORKFLOW + "@" + CONTROLLER_REF,
            "EXACT_CONTROLLER_WORKFLOW")
    require(platform.system() == "Linux" and os.getuid() != 0, "ORIGINAL_LINUX_BUILD_RUNTIME")
    workspace, temporary = Path(env["GITHUB_WORKSPACE"]), Path(env["RUNNER_TEMP"])
    for path in (workspace, temporary):
        require(path.is_absolute() and path.resolve(strict=True) == path and path.is_dir() and
                not path.is_symlink(), "REAL_RUNNER_ROOT")
    controller, producer = workspace / "controller", workspace / "producer"
    require(Path(__file__).resolve().parents[3] == controller and
            producer.resolve(strict=True) == producer and controller != producer, "DISTINCT_ORDINARY_CHECKOUTS")
    event_path = Path(env["GITHUB_EVENT_PATH"])
    before = identity(event_path)
    require(stat.S_ISREG(before[2]) and not event_path.is_symlink() and before[6] <= 1048576, "BOUNDED_CREATE_EVENT")
    event_raw = event_path.read_bytes()
    require(identity(event_path) == before, "EVENT_STABLE")
    event = json.loads(event_raw)
    require(event.get("ref_type") == "branch" and
            event.get("ref") == CONTROLLER_REF.removeprefix("refs/heads/") and
            event.get("repository", {}).get("full_name") == REPOSITORY, "ACTUAL_CREATE_EVENT")
    out = temporary / ("canonical56-report-" + env["GITHUB_RUN_ID"] + "-1") / "evidence"
    require(not out.parent.exists(), "CREATE_ONLY_OUTPUT")
    out.mkdir(parents=True, mode=0o700)
    return {"controller": controller, "producer": producer, "output": out,
            "runId": env["GITHUB_RUN_ID"], "runAttempt": 1, "controllerSha": sha, "eventRaw": event_raw}

class ReportOwner:
    def __init__(self, ctx, budget, owned):
        self.ctx, self.budget, self.owned = ctx, budget, owned
        self.out = ctx["output"]
        self.commands = self.out / "commands"
        self.commands.mkdir(mode=0o700)
        self.rows, self.counter = [], 0
        self.env = {key: os.environ[key] for key in
                    ("PATH", "HOME", "USER", "LOGNAME", "LANG", "LC_ALL", "TMPDIR", "GOPATH", "GOCACHE", "GOMODCACHE")
                    if key in os.environ}
        self.env.update(GIT_TERMINAL_PROMPT="0", GIT_ASKPASS="/bin/false", GIT_CONFIG_NOSYSTEM="1",
                        GIT_OPTIONAL_LOCKS="0", GOTOOLCHAIN="local", GOFLAGS="",
                        PYTHONDONTWRITEBYTECODE="1", LC_ALL="C", TZ="UTC")
        # The real Actions context belongs to the controller. Do not fabricate
        # GITHUB_SHA or a CI attestation for the distinct production checkout.
        self.git_base = ["/usr/bin/git", "--no-replace-objects", "-c", "gc.auto=0",
                         "-c", "maintenance.auto=false", "-c", "core.hooksPath=/dev/null",
                         "-c", "core.fsmonitor=false"]
    def original(self, name, value):
        return self.owned.original(self.out / name, value)
    def monitor(self):
        self.budget.check()
        total = 0
        count = 0
        for path in self.out.rglob("*"):
            self.budget.check()
            require(not path.is_symlink(), "NO_ARTIFACT_SYMLINK")
            if path.is_dir():
                continue
            info = path.lstat()
            require(stat.S_ISREG(info.st_mode) and 0 <= info.st_size <= MAX_FILE_BYTES,
                    "LIVE_ARTIFACT_FILE_BOUND")
            total += info.st_size
            count += 1
            require(total <= MAX_ARTIFACT_BYTES and count <= MAX_ARTIFACT_MEMBERS,
                    "LIVE_COMPLETE_ARTIFACT_BOUND")
    def command(self, label, argv, cwd, seconds=METADATA_SECONDS, finalizing=False):
        self.budget.check()
        self.counter += 1
        name = "%03d-%s" % (self.counter, label)
        row = self.owned.run_owned(argv, cwd=cwd, env=self.env, output=self.commands,
                                  name=name, budget=self.budget, seconds=seconds,
                                  monitor=self.monitor, post_reserve=0 if finalizing else CLOSING_SECONDS)
        self.rows.append(row)
        return row, bounded_read(self.commands / (name + ".stdout.original"), self.budget)
    def successful(self, row):
        self.owned.require_success(row)
        require(row["cleanup"].get("parentReaped") is True and
                row["cleanup"].get("after", {}).get("state") == "ABSENT" and
                not row["cleanup"].get("signals") and not row["cleanup"].get("errors") and
                not row.get("streamHashIncomplete") and
                all(row[k]["complete"] for k in ("stdout", "stderr")), "COMPLETE_OWNED_PROCESS")
    def git(self, cwd, *args, seconds=METADATA_SECONDS, finalizing=False):
        row, raw = self.command("git", self.git_base + ["-C", str(cwd)] + list(args),
                                cwd, seconds=seconds, finalizing=finalizing)
        self.successful(row)
        return raw
    def snapshot(self, cwd, expected_head, expected_tree, expected_count, report_pin=None, finalizing=False):
        require(cwd.resolve(strict=True) == cwd and (cwd / ".git").is_dir() and
                not (cwd / ".git").is_symlink() and
                not (cwd / ".git/objects/info/alternates").exists() and
                not (cwd / ".git/info/grafts").exists(), "ORDINARY_SOURCE_NO_ALTERNATES")
        require(not self.git(cwd, "replace", "-l", finalizing=finalizing), "NO_REPLACE_REFS")
        require(self.git(cwd, "rev-parse", "--is-shallow-repository", finalizing=finalizing) == b"false\n", "FULL_HISTORY")
        head = self.git(cwd, "rev-parse", "HEAD", finalizing=finalizing).decode().strip()
        tree = self.git(cwd, "rev-parse", "HEAD^{tree}", finalizing=finalizing).decode().strip()
        parents = self.git(cwd, "rev-list", "--parents", "-n", "1", "HEAD", finalizing=finalizing).decode().split()
        branch = self.git(cwd, "branch", "--show-current", finalizing=finalizing).decode().strip()
        status = self.git(cwd, "status", "--porcelain=v1", "--untracked-files=all", finalizing=finalizing).decode()
        require((head, tree) == (expected_head, expected_tree), "EXACT_SOURCE_HEAD_TREE")
        expected_status = "" if report_pin is None else " M " + REPORT_PATH + "\n"
        require(status == expected_status and branch == "", "ONLY_DECLARED_TRACKED_REPORT_CHANGE")
        listing = self.git(cwd, "ls-tree", "-rz", "--full-tree", "HEAD", finalizing=finalizing)
        rows = {}
        for line in listing.split(b"\0"):
            if not line:
                continue
            self.budget.check()
            left, name = line.split(b"\t", 1)
            mode, kind, git_id = left.decode().split()
            relative = name.decode()
            require(kind == "blob" and mode in ("100644", "100755", "120000") and
                    relative not in rows and not relative.startswith("/") and
                    all(part not in ("", ".", "..") for part in relative.split("/")), "SAFE_COMPLETE_GIT_ROW")
            path = cwd / relative
            before = identity(path)
            if mode == "120000":
                require(stat.S_ISLNK(before[2]), "SOURCE_SYMLINK_MODE")
                raw = os.fsencode(os.readlink(path))
                require(identity(path) == before, "SOURCE_SYMLINK_STABLE")
            else:
                require(stat.S_ISREG(before[2]) and bool(before[2] & 0o111) == (mode == "100755"), "SOURCE_EXECUTABLE_MODE")
                raw = bounded_read(path, self.budget)
            observed = {"mode": mode, "gitBlob": blob(raw), "bytes": len(raw), "sha256": digest(raw)}
            if report_pin is not None and relative == REPORT_PATH:
                require(observed["bytes"] == report_pin["bytes"] and observed["sha256"] == report_pin["sha256"],
                        "EXACT_ORIGINAL_PRODUCED_REPORT")
            else:
                require(observed["gitBlob"] == git_id, "EVERY_OTHER_TRACKED_SOURCE_BLOB_EXACT")
            rows[relative] = {"committedBlob": git_id, **observed}
        require(len(rows) == expected_count, "COMPLETE_EXPECTED_FILE_COUNT")
        return {"head": head, "tree": tree, "parents": parents[1:], "branch": branch, "status": status, "files": rows}

def validate_original_report(report, registry):
    require(report["sourceCommit"] == SOURCE and
            report["inputDependencyFingerprint"] == INPUT_DEPENDENCY_FINGERPRINT, "ACTUAL_EXECUTED_SOURCE_AND_FINGERPRINT")
    gates = report["gates"]
    require(isinstance(gates, list) and len(gates) == 56 and
            [row["id"] for row in gates] == list(registry) and
            {row["id"] for row in gates} == EXPECTED_IDS, "ALL_56_ORIGINAL_RESULTS_ONCE")
    counts = {"PASS": 0, "FAIL": 0, "blocked": 0}
    for row in gates:
        definition = registry[row["id"]]
        require(row["name"] == definition["name"] and row["sourceFile"] == definition["sourceFile"] and
                row["status"] in ({"PASS", "FAIL"} | BLOCKED) and
                type(row["durationSeconds"]) in (int, float) and math.isfinite(row["durationSeconds"]) and row["durationSeconds"] >= 0 and
                re.fullmatch(r"[a-f0-9]{64}", row["outputSha256"]), "AUTHENTIC_REGISTRY_OUTCOME_SHAPE")
        if "command" in definition:
            require(row["command"] == " ".join(definition["command"]), "ORIGINAL_INDIVIDUAL_ARGV_SELECTION")
        if row["status"] in BLOCKED:
            counts["blocked"] += 1
            require(row["id"] == "R22", "NO_INVENTED_BLOCKED_TEST")
        else:
            counts[row["status"]] += 1
    summary = report["summary"]
    require(summary["totalGates"] == 56 and summary["passingGates"] == counts["PASS"] and
            summary["failingGates"] == counts["FAIL"] and summary["blockedExternalGates"] == counts["blocked"],
            "EXACT_56_COUNTS")
    expected = "NOT_READY" if counts["FAIL"] else ("PARTIAL_WITH_EXTERNAL_BLOCKERS" if counts["blocked"] else "READY")
    require(report["verdict"] == expected, "ORIGINAL_VERDICT_NOT_RELABELLED")
    r22 = next(row for row in gates if row["id"] == "R22")
    require(r22["status"] == "BLOCKED_PLATFORM" and r22["physicalDeviceBlockerClass"] == "BLOCKED_DEVICE",
            "LINUX_R22_TRUTHFUL_PLATFORM_RESULT")
    return counts

def seal(owner, result, write_terminal):
    rows, total = [], 0
    for path in sorted(owner.out.rglob("*")):
        owner.budget.check()
        if path.is_dir():
            require(not path.is_symlink(), "NO_ARTIFACT_DIRECTORY_SYMLINK")
            continue
        relative = path.relative_to(owner.out).as_posix()
        require(relative not in ("artifact-manifest.original.json", "artifact-summary.original.json") and
                ".git" not in path.relative_to(owner.out).parts, "SAFE_ARTIFACT_PATH")
        raw = bounded_read(path, owner.budget)
        total += len(raw)
        require(total <= MAX_ARTIFACT_BYTES and len(rows) < MAX_ARTIFACT_MEMBERS, "COMPLETE_ARTIFACT_BOUNDS")
        rows.append({"path": relative, "bytes": len(raw), "sha256": digest(raw)})
    authority = {key: result[key] for key in ("source", "sourceTree", "runId", "runAttempt", "controllerSha")}
    mp = write_terminal("artifact-manifest.original.json", {
        "schema": "cherri-canonical56-original-artifact-manifest/1", **authority,
        "files": rows, "totalBytes": total, "credentialsOrGitConfigurationArchived": False})
    write_terminal("artifact-summary.original.json", {
        "schema": "cherri-canonical56-original-artifact-summary/1", **authority,
        "status": result["status"], "manifest": mp, "full56Acceptance": result["full56Acceptance"],
        "actualGateCounts": result.get("actualGateCounts"), "nativeExecuted": False,
        "fullCIReplacement": False})

def terminal_expired(budget):
    """Inspect the original helper's latch even while it defers exceptions."""
    return (budget.cancel_signal is not None or budget.alarm_fired
        or time.monotonic() >= budget.deadline)

def terminal_read(path):
    """Read only a bounded owned terminal original, including during demotion."""
    before = identity(path)
    require(stat.S_ISREG(before[2]) and not path.is_symlink() and before[5] == 1
            and 0 <= before[6] <= MAX_FILE_BYTES, "TERMINAL_OWNED_REGULAR_INPUT")
    with path.open("rb") as stream:
        require((os.fstat(stream.fileno()).st_dev, os.fstat(stream.fileno()).st_ino) == before[:2],
                "TERMINAL_OPENED_IDENTITY")
        raw = stream.read(MAX_FILE_BYTES + 1)
    require(len(raw) <= MAX_FILE_BYTES and len(raw) == before[6] and identity(path) == before,
            "TERMINAL_STABLE_BOUNDED_READ")
    return raw, before

def terminal_sync_directory(output):
    fd = os.open(output, os.O_RDONLY | os.O_DIRECTORY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)

def terminal_guard(state, retained):
    """Demote the result and both seals owned by this invocation on late failure."""
    budget = state.get("budget")
    if budget is None or state.get("result") is None:
        state["retained"] = False
        return False
    if not retained or terminal_expired(budget):
        state["retained"] = False
        state["result"]["status"] = "FAIL"
        state["result"]["full56Acceptance"] = False
        # Keep cancellation latched throughout demotion. The original alarm
        # remains live; only each atomic rename and state bookkeeping defer it.
        with budget.finalizing():
            for name in ("result.original.json", "artifact-manifest.original.json", "artifact-summary.original.json"):
                record = state["promoted"].get(name)
                if record is None:
                    continue
                accepted = state["output"] / name
                late = state["output"] / name.replace(".original.json", ".terminal-unaccepted.original.json")
                raw, info = terminal_read(accepted)
                require(info[:2] == tuple(record["identity"]) and len(raw) == record["pin"]["bytes"]
                        and digest(raw) == record["pin"]["sha256"], "TERMINAL_PROMOTED_ORIGINAL_CHANGED")
                require(not late.exists() and not late.is_symlink(), "TERMINAL_DEMOTION_NAMESPACE")
                with budget.defer():
                    accepted.rename(late)
                    state["unaccepted"][name] = {"path": late.name, **record["pin"]}
                    del state["promoted"][name]
                terminal_sync_directory(state["output"])
        return False
    require(state.get("complete") is True and set(state["promoted"]) == {
        "result.original.json", "artifact-manifest.original.json", "artifact-summary.original.json"},
        "TERMINAL_COMPLETE_THREE_ORIGINAL_PROMOTION")
    state["retained"] = True
    return True

def terminal_save(state, name, value):
    """Retain a create-only provisional body with the original serializer and a live alarm."""
    require(name in ("result.original.json", "artifact-manifest.original.json", "artifact-summary.original.json")
            and name not in state["pending"] and name not in state["promoted"], "TERMINAL_DECLARED_NAME_ONCE")
    output = state["output"]
    provisional = output / name.replace(".original.json", ".provisional-unaccepted.original.json")
    accepted = output / name
    late = output / name.replace(".original.json", ".terminal-unaccepted.original.json")
    require(all(not p.exists() and not p.is_symlink() for p in (accepted, provisional, late)),
            "TERMINAL_CREATE_ONLY_NAMESPACE")
    raw = value if isinstance(value, bytes) else (json.dumps(value, sort_keys=True, indent=2) + "\n").encode()
    require(len(raw) <= MAX_FILE_BYTES, "TERMINAL_ORIGINAL_FILE_BOUND")
    wanted = state["owner"].original(provisional.name, raw)
    observed, before = terminal_read(provisional)
    require(observed == raw and wanted == {"bytes": len(raw), "sha256": digest(raw)},
            "TERMINAL_PROVISIONAL_EXACT_ORIGINAL")
    with provisional.open("rb") as stream:
        opened = os.fstat(stream.fileno())
        require((opened.st_dev, opened.st_ino) == before[:2], "TERMINAL_FSYNC_OWNED_IDENTITY")
        os.fsync(stream.fileno())
    require(identity(provisional) == before, "TERMINAL_PROVISIONAL_FSYNC_STABLE")
    state["pending"][name] = {"provisional": provisional.name, "pin": wanted, "identity": before[:2]}
    return wanted

def terminal_promote(state, name):
    budget = state["budget"]
    if terminal_expired(budget):
        return terminal_guard(state, False)
    record = state["pending"][name]
    provisional, accepted = state["output"] / record["provisional"], state["output"] / name
    raw, info = terminal_read(provisional)
    require(info[:2] == tuple(record["identity"]) and len(raw) == record["pin"]["bytes"]
            and digest(raw) == record["pin"]["sha256"], "TERMINAL_PROVISIONAL_CHANGED_BEFORE_PROMOTION")
    require(not accepted.exists() and not accepted.is_symlink(), "TERMINAL_PROMOTION_NAMESPACE")
    if terminal_expired(budget):
        return terminal_guard(state, False)
    with budget.defer():
        provisional.rename(accepted)
        state["promoted"][name] = record
        del state["pending"][name]
    if terminal_expired(budget):
        return terminal_guard(state, False)
    terminal_sync_directory(state["output"])
    if terminal_expired(budget):
        return terminal_guard(state, False)
    return True

def retain_terminal(state):
    """Seal the original result and artifact index without publishing a premature success."""
    owner, result, budget = state["owner"], state["result"], state["budget"]
    if terminal_expired(budget):
        result["status"] = "FAIL"
        result["full56Acceptance"] = False
    provisional = terminal_save(state, "result.original.json", result)
    owner.original("terminal-retention.original.json", {
        "schema": "cherri-canonical56-terminal-retention-observation/1",
        "result": provisional, "phase": "after-provisional-result-retention",
        "ownerElapsedSeconds": time.monotonic() - budget.started,
        "cancelSignal": budget.cancel_signal, "alarmFired": budget.alarm_fired,
        "acceptedResultClaim": False})
    if not terminal_promote(state, "result.original.json"):
        return False
    seal(owner, result, lambda name, value: terminal_save(state, name, value))
    for name in ("artifact-manifest.original.json", "artifact-summary.original.json"):
        if not terminal_promote(state, name):
            return False
    state["complete"] = True
    return terminal_guard(state, True)

@contextmanager
def terminal_closure(state):
    """Enclose WholeBudget.__exit__; its cleanup cannot hide a final cancellation."""
    try:
        yield
    except BaseException:
        terminal_guard(state, False)
        raise
    else:
        terminal_guard(state, state["retained"])

def publish_terminal(state):
    result = state["result"]
    retained = terminal_guard(state, state["retained"])
    print(json.dumps({"status": result["status"], "source": SOURCE,
        "result": str(state["output"] / "result.original.json") if retained else None,
        "actualGateCounts": result.get("actualGateCounts"), "full56Acceptance": result["full56Acceptance"],
        "terminalRetained": retained}, sort_keys=True), flush=True)
    terminal_guard(state, retained)

def terminal_exit(state):
    retained = terminal_guard(state, state["retained"])
    return 0 if retained and state["result"]["status"].startswith("PASS_") else 1

def main():
    os.umask(0o077)
    ctx = exact_context()
    helper = Path(__file__).resolve().parent / "owned_source_process.py"
    raw = helper.read_bytes()
    require(len(raw) == 13465 and digest(raw) == HELPER_SHA256, "EXACT_PROCESS_HELPER")
    spec = importlib.util.spec_from_file_location("canonical56_original_owned_process", helper)
    owned = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = owned
    spec.loader.exec_module(owned)
    terminal = {"budget": None, "result": None, "owner": None, "output": ctx["output"],
                "promoted": {}, "pending": {}, "unaccepted": {}, "retained": False, "complete": False}
    with terminal_closure(terminal), owned.WholeBudget(WHOLE_SECONDS, cleanup_seconds=CLEANUP_SECONDS, final_reserve=CLOSING_SECONDS) as budget:
        terminal["budget"] = budget
        budget.started = START
        budget.deadline = START + WHOLE_SECONDS
        owner = ReportOwner(ctx, budget, owned)
        source, controller = ctx["producer"], ctx["controller"]
        result = {"schema": "cherri-canonical56-production-owner/1", "status": "FAIL", "source": SOURCE,
                  "sourceTree": SOURCE_TREE, "sourceParents": SOURCE_PARENTS, "sourceFileCount": SOURCE_FILES,
                  "runId": ctx["runId"], "runAttempt": 1, "controllerSha": ctx["controllerSha"],
                  "inputDependencyFingerprint": INPUT_DEPENDENCY_FINGERPRINT, "profileKind": "NEW_SUPERVISOR",
                  "wholeSeconds": WHOLE_SECONDS, "productionSeconds": PRODUCTION_SECONDS,
                  "cleanupSeconds": CLEANUP_SECONDS, "closingSeconds": CLOSING_SECONDS,
                  "processes": owner.rows, "full56Acceptance": False, "fullCIReplacement": False,
                  "remoteSourceMutation": False, "trackedReportAdoption": False,
                  "nativeExecuted": False, "failures": []}
        terminal["owner"] = owner
        terminal["result"] = result
        before_source = before_controller = produced_pin = None
        production_row = None
        owner.original("event.original.json", ctx["eventRaw"])
        owner.original("owner.original.py", bounded_read(Path(__file__), budget))
        owner.original("helper.original.py", raw)
        owner.original("workflow.original.yml", bounded_read(controller / WORKFLOW, budget))
        owner.original("invocation.original.json", {
            "schema": "cherri-canonical56-original-invocation/1", "source": SOURCE,
            "sourceTree": SOURCE_TREE, "runId": ctx["runId"], "runAttempt": 1,
            "controllerSha": ctx["controllerSha"], "sourceReport": REPORT_PATH,
            "argv": [sys.executable, RUNNER_PATH, "--run-all"], "testSelectionChanged": False,
            "genuineActionsContextRetainedOnlyByController": True, "fakeGithubSourceEnvironment": False})
        try:
            controller_tree = owner.git(controller, "rev-parse", "HEAD^{tree}").decode().strip()
            before_controller = owner.snapshot(controller, ctx["controllerSha"], controller_tree, SOURCE_FILES + 3)
            require(before_controller["parents"] == [SOURCE], "SOLE_C2_CONTROLLER_PARENT")
            delta = owner.git(controller, "diff-tree", "--no-commit-id", "--name-status", "--no-renames",
                              "-r", SOURCE, ctx["controllerSha"]).decode().splitlines()
            require(sorted(delta) == sorted("A\t" + path for path in CONTROLLER_PATHS), "ONLY_THREE_CONTROLLER_ADDITIONS")
            owner.original("controller-before.original.json", before_controller)
            origin = owner.git(source, "remote", "get-url", "origin").decode().strip()
            require(origin in ("https://github.com/" + REPOSITORY, "https://github.com/" + REPOSITORY + ".git"),
                    "EXACT_CANONICAL_CHECKOUT_ORIGIN")
            owner.original("canonical-origin.original.json", {"origin": origin, "repository": REPOSITORY})
            # The original Build step explicitly acquires this existing public branch.
            owner.git(source, "fetch", "origin", "apple-actions-pack-pure-core-20261022", seconds=READONLY_FETCH_SECONDS)
            require(owner.git(source, "rev-parse", "FETCH_HEAD").decode().strip() == PURE_CORE_REF_SHA,
                    "EXACT_ORIGINAL_PURE_CORE_PREREQUISITE")
            before_source = owner.snapshot(source, SOURCE, SOURCE_TREE, SOURCE_FILES)
            require(before_source["parents"] == SOURCE_PARENTS, "EXACT_C2_ORDERED_PARENTS")
            require(all(before_controller["files"].get(path) == row for path, row in before_source["files"].items()),
                    "CONTROLLER_BASE_SOURCE_EXACT")
            owner.original("source-before.original.json", before_source)
            runner = bounded_read(source / RUNNER_PATH, budget)
            require(len(runner) == 44298 and digest(runner) == RUNNER_SHA256, "UNCHANGED_PRODUCTION_RUNNER")
            validator = bounded_read(source / "tools/p10r3/protected_ios.py", budget)
            require(len(validator) == 6068 and digest(validator) == R23_VALIDATOR_SHA256, "UNCHANGED_R23_VALIDATOR")
            registry = None
            for node in ast.parse(runner).body:
                if isinstance(node, ast.Assign) and any(isinstance(t, ast.Name) and t.id == "GATE_DEFINITIONS" for t in node.targets):
                    registry = ast.literal_eval(node.value)
            require(isinstance(registry, dict) and set(registry) == EXPECTED_IDS and len(registry) == 56,
                    "UNCHANGED_FULL_56_SELECTION")
            require(sum(v.get("command", [""])[0] == "go" for v in registry.values()) == 41 and
                    sum(v.get("command", [""])[0] == "python" for v in registry.values()) == 13 and
                    registry["R22"].get("isPlatformSimulatorCheck") is True and
                    registry["R23"].get("protectedIOSReview") == REVIEW_PATH, "ORIGINAL_REGISTRY_PARTITION")
            owner.original("gate-selection.original.json", registry)
            owner.original("tracked-report-before.original.json", bounded_read(source / REPORT_PATH, budget))
            tool_paths = {"python": Path(sys.executable).resolve(strict=True),
                          "go": Path(shutil.which("go", path=owner.env["PATH"])).resolve(strict=True),
                          "git": Path("/usr/bin/git").resolve(strict=True)}
            tools_before = {key: {"path": str(path), "identity": identity(path), "sha256": digest(bounded_read(path, budget))}
                            for key, path in tool_paths.items()}
            owner.original("tools-before.original.json", tools_before)
            version_row, version = owner.command("go-version", [str(tool_paths["go"]), "version"], source)
            owner.successful(version_row)
            require(version.decode().strip() == "go version go1.24.13 linux/amd64", "ORIGINAL_BUILD_GO_VERSION")
            production_row, _ = owner.command("original-56-production",
                [sys.executable, RUNNER_PATH, "--run-all"], source, seconds=PRODUCTION_SECONDS)
            produced = bounded_read(source / REPORT_PATH, budget)
            produced_pin = owner.original("gate-results.original.json", produced)
            report = json.loads(produced)
            counts = validate_original_report(report, registry)
            result.update(actualGateCounts=counts, originalReportVerdict=report["verdict"],
                          actualReport=produced_pin, full56Acceptance=all(r["status"] == "PASS" for r in report["gates"]))
            owner.successful(production_row)
            require(counts["FAIL"] == 0, "ORIGINAL_GATE_FAILURES_RETAINED")
            for key, path in tool_paths.items():
                require(identity(path) == tuple(tools_before[key]["identity"]) and
                        digest(bounded_read(path, budget)) == tools_before[key]["sha256"], "ACTUAL_TOOLS_UNCHANGED")
            result["status"] = "PASS_CANONICAL_REPORT_PRODUCTION_WITH_ORIGINAL_PLATFORM_BLOCKER"
        except BaseException as error:
            result["failures"].append({"stage": "production", "type": type(error).__name__, "message": str(error)})
        finally:
            with budget.finalizing():
                try:
                    after_source = owner.snapshot(source, SOURCE, SOURCE_TREE, SOURCE_FILES,
                                                  report_pin=produced_pin, finalizing=True)
                    owner.original("source-after.original.json", after_source)
                    require(before_source is not None and
                            all(after_source["files"][p] == r for p, r in before_source["files"].items() if p != REPORT_PATH),
                            "ALL_OTHER_SOURCE_ROWS_UNCHANGED")
                    after_controller = owner.snapshot(controller, ctx["controllerSha"],
                        before_controller["tree"], SOURCE_FILES + 3, finalizing=True)
                    owner.original("controller-after.original.json", after_controller)
                    require(after_controller == before_controller, "COMPLETE_CONTROLLER_UNCHANGED")
                    result["onlyDeclaredReportChanged"] = True
                except BaseException as error:
                    result["status"] = "FAIL"
                    result["failures"].append({"stage": "source-closure", "type": type(error).__name__, "message": str(error)})
                closing_groups = []
                try:
                    for row in owner.rows:
                        budget.check()
                        observed = owned.group_observation(row["pgid"]) if row.get("pgid") is not None else None
                        closing_groups.append({"name": row["name"], "pid": row.get("pid"),
                            "pgid": row.get("pgid"), "sid": row.get("sid"), "observation": observed})
                        require(row["cleanup"].get("parentReaped") is True and observed is not None and
                                observed.get("state") == "ABSENT", "FRESH_OWNED_GROUP_ABSENCE")
                    owner.original("groups-closing.original.json", closing_groups)
                except BaseException as error:
                    result["status"] = "FAIL"
                    result["failures"].append({"stage": "group-closure", "type": type(error).__name__, "message": str(error)})
                if budget.cancel_signal is not None or budget.alarm_fired or time.monotonic() >= budget.deadline:
                    result["status"] = "FAIL"
                    result["failures"].append({"stage": "owner", "type": "CANCELLED_OR_DEADLINE",
                                               "signal": budget.cancel_signal})
                result["elapsedSeconds"] = time.monotonic() - START
                result["ownedGroups"] = len(owner.rows)
                result["allOwnedGroupsClosed"] = all(r["cleanup"].get("parentReaped") and
                    r["cleanup"].get("after", {}).get("state") == "ABSENT" for r in owner.rows)
                if not result["allOwnedGroupsClosed"] or result["failures"]:
                    result["status"] = "FAIL"
                try:
                    retain_terminal(terminal)
                except BaseException as error:
                    terminal_guard(terminal, False)
                    owner.original("artifact-seal-failure.original.json", {
                        "schema": "cherri-canonical56-artifact-seal-failure/1",
                        "stage": "terminal-retention-and-seal", "type": type(error).__name__, "message": str(error),
                        "elapsedSeconds": time.monotonic() - START,
                        "existingOriginalsPreserved": True, "full56Acceptance": False})
                    raise
        publish_terminal(terminal)
    return terminal_exit(terminal)

if __name__ == "__main__":
    raise SystemExit(main())
