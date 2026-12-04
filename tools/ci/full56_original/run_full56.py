"""Run the unchanged current-source 56-gate CLI once and retain its original outputs.

This is a newly declared containing owner. It does not modify gate commands,
classifiers, timeouts, the checked-out producer, or the report it emits.
"""
from pathlib import Path
import hashlib
import importlib.util
import json
import math
import os
import re
import shutil
import stat
import sys
import time

P = Path(__file__).resolve().parent
SOURCE = "06bc39dd245e7fafb4f641d6eb8035bec01b23cb"
SOURCE_TREE = "942005a6cef60a022fb8662b1ed42b1cbd8580fd"
SOURCE_PARENTS = ["3d30c93a751a62af43ce4f0ed2a6e069b4c76ff0"]
SOURCE_FILE_COUNT = 8771
SOURCE_REF = "agent/cherri-p10r15-native-variable-integration-20261204"
REPOSITORY = "davidpovarsky/cherri"
CONTROLLER_REF = "refs/heads/probe/cherri-p10r15-full56-native202-06bc39dd-20261204"
CONTROLLER_PATHS = (
    ".github/workflows/p10r15-full56-original.yml",
    "tools/ci/full56_original/run_full56.py",
    "tools/ci/full56_original/owned_source_process.py",
    "tools/ci/full56_original/source-map.original.json",
)
HELPER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
SOURCE_MAP_SHA256 = "9fb6f85d0915a921c8694ca8161b6d075311102839faeed8ae01bcb967746fa2"
PRODUCER_PATH = "tools/p10r3/run_release_gates.py"
PRODUCER_SHA256 = "9cba82f54ec4fa6715fb8fe7b38c3fa238f96fd45d8ba12d5eb1cedf112bacf3"
EXPECTED_FINGERPRINT = "25cb155310b584b9a2b74ce3dd0b7120bfa158957590011d21ea640120db4895"
QUALIFICATION_CUSTODY = {
    "bytes": 147427,
    "sha256": "877bdcf127a557f9323a55d74d8ebb17df21eb3a7e1fbef1a82fd643ad2e4083",
    "status": "PASS_ORIGINALS",
    "source": SOURCE,
    "runId": 47262872597,
    "scope": "Existing independently admitted original source and R23 qualification; its full body is retained by the publisher, not recreated here.",
}
WHOLE_SECONDS = 1800
PRODUCER_SECONDS = 1500
VERIFY_SECONDS = 120
METADATA_SECONDS = 15
TOOL_SECONDS = 20
CLEANUP_SECONDS = 8
CLOSING_RESERVE_SECONDS = 90
MAX_FILE_BYTES = 64 * 1024 * 1024
MAX_ARTIFACT_BYTES = 256 * 1024 * 1024
MAX_ARTIFACT_MEMBERS = 2048
MIN_FREE_BYTES = 1024 * 1024 * 1024

helper_bytes = (P / "owned_source_process.py").read_bytes()
if hashlib.sha256(helper_bytes).hexdigest() != HELPER_SHA256:
    raise SystemExit("EXACT_467_HELPER_REQUIRED")
spec = importlib.util.spec_from_file_location("cherri_full56_owned_process", P / "owned_source_process.py")
owned = importlib.util.module_from_spec(spec)
sys.modules[spec.name] = owned
spec.loader.exec_module(owned)

def require(condition, code):
    if not condition:
        raise owned.OwnerAbort(code)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def identity(info):
    return (info.st_dev, info.st_ino, info.st_mode, info.st_uid, info.st_gid,
            info.st_nlink, info.st_size, info.st_mtime_ns, info.st_ctime_ns)


class SourceOwner:
    def __init__(self, worktree, output, budget):
        self.worktree, self.out, self.budget = worktree, output, budget
        self.commands = output/"commands"
        self.commands.mkdir(mode=0o700)
        self.rows = []
        self.counter = 0
        # No token is forwarded to Git. Environment values and Git config
        # are never recorded. Only the fixed HTTP child receives the scoped
        # ephemeral token through its unrecorded private environment.
        allowed = ("PATH", "HOME", "USER", "LOGNAME", "LANG", "LC_ALL",
                   "TMPDIR", "XDG_CONFIG_HOME", "GIT_CONFIG_GLOBAL")
        self.env = {key: os.environ[key] for key in allowed if key in os.environ}
        self.env.update(GIT_TERMINAL_PROMPT="0", GIT_ASKPASS="/bin/false",
                        GIT_CONFIG_NOSYSTEM="1", LC_ALL="C", TZ="UTC")
        self.git_base = ["/usr/bin/git", "--no-replace-objects",
                         "-c", "gc.auto=0", "-c", "maintenance.auto=false",
                         "-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false",
                         "-c", "push.followTags=false", "-c", "http.followRedirects=false"]

    def monitor(self):
        self.budget.check()

    def read(self, path):
        self.budget.check()
        path = Path(path)
        before = path.lstat()
        require(stat.S_ISREG(before.st_mode) and not path.is_symlink() and
                0 <= before.st_size <= MAX_FILE_BYTES, "BOUNDED_REGULAR_INPUT")
        chunks, size = [], 0
        with path.open("rb") as stream:
            while True:
                self.budget.check()
                chunk = stream.read(1024 * 1024)
                if not chunk:
                    break
                size += len(chunk)
                require(size <= MAX_FILE_BYTES, "INPUT_SIZE_CHANGED")
                chunks.append(chunk)
        raw = b"".join(chunks)
        require(identity(before) == identity(path.lstat()) and len(raw) == before.st_size,
                "INPUT_CHANGED_DURING_READ")
        self.budget.check()
        return raw

    def command(self, label, args, seconds=METADATA_SECONDS, finalizing=False):
        self.budget.check()
        self.counter += 1
        name = "%03d-%s" % (self.counter, label)
        argv = self.git_base + ["-C", str(self.worktree)] + list(args)
        row = owned.run_owned(argv, cwd=self.worktree, env=self.env,
                              output=self.commands, name=name, budget=self.budget,
                              seconds=seconds, monitor=self.monitor,
                              post_reserve=0 if finalizing else CLOSING_RESERVE_SECONDS)
        self.rows.append(row)
        owned.require_success(row)
        require(row["cleanup"].get("after", {}).get("state") == "ABSENT" and
                row["cleanup"].get("parentReaped") is True and
                row["cleanup"].get("signals", []) == [] and
                row["cleanup"].get("errors", []) == [] and
                row.get("streamHashIncomplete", False) is False and
                all(row[key]["complete"] for key in ("stdout", "stderr")),
                "EXACT_PROCESS_AND_STREAM_CLOSURE")
        return row, self.read(self.commands/(name+".stdout.original"))

    def git(self, *args, finalizing=False):
        return self.command("git", args, finalizing=finalizing)[1]

    def snapshot(self, finalizing=False):
        self.budget.check()
        w = self.worktree
        require(w.resolve(strict=True) == w and (w/".git").is_dir() and not (w/".git").is_symlink(), "ORDINARY_SOURCE_REQUIRED")
        require(not (w/".git/objects/info/alternates").exists() and not (w/".git/info/grafts").exists(), "NO_ALTERNATES_OR_GRAFTS")
        require(not self.git("replace", "-l", finalizing=finalizing), "NO_REPLACE_REFS")
        metadata = {}
        for key, args in (("head", ("rev-parse", "HEAD")), ("tree", ("rev-parse", "HEAD^{tree}")),
                          ("branch", ("branch", "--show-current")), ("status", ("status", "--porcelain=v1", "--untracked-files=all"))):
            raw = self.git(*args, finalizing=finalizing).decode()
            metadata[key] = raw if key == "status" else raw.strip()
        tracked = {}
        listing = self.git("ls-tree", "-rz", "--full-tree", "HEAD", finalizing=finalizing)
        for index, line in enumerate(listing.split(b"\0")):
            if not line:
                continue
            self.budget.check()
            if index % 128 == 0:
                self.monitor()
            left, name = line.split(b"\t", 1)
            mode, kind, blob = left.decode().split()
            name = name.decode()
            require(kind == "blob" and mode in ("100644", "100755", "120000"), "TRACKED_FILE_KIND")
            path = w/name
            info = path.lstat()
            if mode == "120000":
                require(stat.S_ISLNK(info.st_mode), "TRACKED_LINK_KIND")
                raw = os.fsencode(os.readlink(path))
            else:
                require(stat.S_ISREG(info.st_mode) and bool(info.st_mode & 0o111) == (mode == "100755"), "TRACKED_FILE_MODE")
                raw = self.read(path)
            require(hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw).hexdigest() == blob, "PHYSICAL_GIT_BLOB_MISMATCH")
            tracked[name] = {"mode": mode, "blob": blob, "bytes": len(raw), "sha256": sha(raw)}
        metadata["trackedPhysicalInputs"] = tracked
        return metadata



def strict_json(raw):
    def object_pairs(pairs):
        result = {}
        for key, value in pairs:
            require(key not in result, "DUPLICATE_JSON_KEY")
            result[key] = value
        return result
    def invalid_constant(value):
        raise owned.OwnerAbort("NONFINITE_JSON_CONSTANT:" + value)
    return json.loads(raw, object_pairs_hook=object_pairs, parse_constant=invalid_constant)


def pin_bytes(raw):
    return {"bytes": len(raw), "sha256": sha(raw)}


def snapshot_pin(owner, path):
    before = identity(path.lstat())
    raw = owner.read(path)
    require(identity(path.lstat()) == before, "PIN_INPUT_CHANGED")
    return {"path": str(path), **pin_bytes(raw), "identity": list(before)}


def run_process(owner, label, argv, seconds):
    owner.counter += 1
    name = "%03d-%s" % (owner.counter, label)
    last_storage_check = [0.0]
    def bounded_output_monitor():
        owner.monitor()
        now = time.monotonic()
        if now - last_storage_check[0] < 1:
            return
        last_storage_check[0] = now
        artifact_root = owner.out.parent
        require(shutil.disk_usage(artifact_root).free >= MIN_FREE_BYTES, "LIVE_OUTPUT_FREE_SPACE")
        total, count = 0, 0
        for path in artifact_root.rglob("*"):
            try:
                info = path.lstat()
            except FileNotFoundError:
                continue
            if stat.S_ISDIR(info.st_mode):
                continue
            require(stat.S_ISREG(info.st_mode) and not path.is_symlink(), "LIVE_OUTPUT_REGULAR_FILE")
            count += 1; total += info.st_size
            require(info.st_size <= MAX_FILE_BYTES and count <= MAX_ARTIFACT_MEMBERS and
                    total <= MAX_ARTIFACT_BYTES, "LIVE_OUTPUT_STORAGE_BOUNDS")
    row = owned.run_owned(argv, cwd=owner.worktree, env=owner.env,
                          output=owner.commands, name=name, budget=owner.budget,
                          seconds=seconds, monitor=bounded_output_monitor,
                          post_reserve=CLOSING_RESERVE_SECONDS)
    owner.rows.append(row)
    require(row.get("cleanup", {}).get("parentReaped") is True and
            row.get("cleanup", {}).get("after", {}).get("state") == "ABSENT" and
            row.get("cleanup", {}).get("signals", []) == [] and
            row.get("cleanup", {}).get("errors", []) == [] and
            all(row.get(key, {}).get("complete") is True for key in ("stdout", "stderr")) and
            not row.get("streamHashIncomplete", False), "EXACT_PROCESS_AND_STREAM_CLOSURE")
    owned.require_success(row)
    return row


def source_expected(raw):
    require(sha(raw) == SOURCE_MAP_SHA256, "EXACT_AUTHENTIC_PUBLIC_MAP")
    value = strict_json(raw)
    require(value["schema"] == "cherri-api-provenance-source-published-map/1" and
            value["sourceCommit"] == SOURCE and value["sourceTree"] == SOURCE_TREE and
            value["parents"] == SOURCE_PARENTS and value["branch"] == SOURCE_REF and
            value["fileCount"] == SOURCE_FILE_COUNT == len(value["files"]), "AUTHENTIC_SOURCE_MAP_TUPLE")
    return {name: {"mode": row["mode"], "blob": row["gitBlob"],
                   "bytes": row["bytes"], "sha256": row["sha256"]}
            for name, row in value["files"].items()}


def check_snapshot(value, expected, head, tree=None):
    require(value["head"] == head and value["branch"] == "" and value["status"] == "", "EXACT_CLEAN_DETACHED_CHECKOUT")
    if tree is not None:
        require(value["tree"] == tree, "EXACT_SOURCE_TREE")
    require(value["trackedPhysicalInputs"] == expected, "COMPLETE_PHYSICAL_SOURCE_MAP")


def retain_source_commit(owner, source, prefix):
    require(owner.git("rev-parse", "--is-shallow-repository").strip() == b"false", "FULL_HISTORY_REQUIRED")
    origin = owner.git("remote", "get-url", "origin").decode().strip()
    require(origin in ("https://github.com/" + REPOSITORY, "https://github.com/" + REPOSITORY + ".git"), "EXPECTED_PUBLIC_ORIGIN")
    raw = owner.git("cat-file", "commit", source)
    require(hashlib.sha1(b"commit " + str(len(raw)).encode() + b"\0" + raw).hexdigest() == source, "RAW_GIT_COMMIT_IDENTITY")
    parents = [line[7:].decode() for line in raw.split(b"\n\n", 1)[0].splitlines() if line.startswith(b"parent ")]
    expected_parents = SOURCE_PARENTS if prefix == "source" else [SOURCE]
    require(parents == expected_parents, "EXACT_ORDERED_PARENTS")
    commit_pin = owned.original(owner.out / (prefix + "-raw-commit.original.bin"), raw)
    history = owner.git("rev-list", "--parents", source)
    history_pin = owned.original(owner.out / (prefix + "-history.original.txt"), history)
    return {"commit": commit_pin, "parents": parents, "history": history_pin,
            "historyRows": len(history.splitlines()), "origin": origin}


def validate_report(report, attestation, run_id, workflow):
    wanted = ["R%02d" % i for i in range(1, 29)] + ["A%02d" % i for i in range(1, 29)]
    require(report["milestone"] == "P10R4" and report["sourceCommit"] == SOURCE and
            report["inputDependencyFingerprint"] == EXPECTED_FINGERPRINT and
            report["verdict"] == "PARTIAL_WITH_EXTERNAL_BLOCKERS", "ACTUAL_CURRENT_REPORT_IDENTITY")
    gates = report["gates"]
    require(type(gates) is list and [g["id"] for g in gates] == wanted, "ALL_56_ORIGINAL_GATE_IDENTITIES")
    for gate in gates:
        require(gate["exitCode"] == 0 and
                type(gate["durationSeconds"]) in (int, float) and
                math.isfinite(gate["durationSeconds"]) and gate["durationSeconds"] >= 0 and
                re.fullmatch("[0-9a-f]{64}", gate["outputSha256"]) is not None, "ACTUAL_GATE_RECORD")
        require(gate["status"] == ("BLOCKED_PLATFORM" if gate["id"] == "R22" else "PASS"), "ORIGINAL_GATE_OUTCOME_REQUIRED")
    r22 = gates[21]
    require(r22["blockerClass"] == "BLOCKED_PLATFORM" and r22["physicalDeviceBlockerClass"] == "BLOCKED_DEVICE", "R22_PLATFORM_AND_PHYSICAL_BLOCKERS_PRESERVED")
    summary = report["summary"]
    require(summary["totalGates"] == 56 and summary["passingGates"] == 55 and
            summary["blockedExternalGates"] == 1 and summary["failingGates"] == 0 and
            summary["rGatesTotal"] == 28 and summary["rGatesPassing"] == 27 and
            summary["rGatesBlockedExternal"] == 1 and summary["aGatesTotal"] == 28 and
            summary["aGatesPassing"] == 28 and summary["aGatesFailing"] == 0, "ORIGINAL_SUMMARY_ARITHMETIC")
    require(attestation["headCommit"] == SOURCE and attestation["inputDependencyFingerprint"] == EXPECTED_FINGERPRINT and
            attestation["runId"] == run_id and attestation["workflow"] == workflow and
            attestation["runnerOs"] == "Linux" and attestation["summary"] == summary and
            attestation["timestamp"] == report["timestamp"] and
            attestation["verdict"] == report["verdict"], "GENUINE_ATTESTATION_JOIN")
    require(attestation["gates"] == [{key: gate[key] for key in ("id", "status", "exitCode", "durationSeconds", "outputSha256")} for gate in gates], "ALL_56_ATTESTATION_GATE_FIELDS")
    return summary


def artifact_index(output, budget):
    rows, total = [], 0
    for path in sorted(output.rglob("*")):
        budget.check()
        info = path.lstat()
        if stat.S_ISDIR(info.st_mode):
            continue
        require(stat.S_ISREG(info.st_mode) and not path.is_symlink(), "ARTIFACT_REGULAR_FILE_REQUIRED")
        require(info.st_size <= MAX_FILE_BYTES and len(rows) < MAX_ARTIFACT_MEMBERS, "ARTIFACT_FILE_BOUNDS")
        before = identity(info)
        raw = path.read_bytes()
        require(identity(path.lstat()) == before and len(raw) == info.st_size, "ARTIFACT_CHANGED_DURING_SEAL")
        total += len(raw)
        require(total <= MAX_ARTIFACT_BYTES, "ARTIFACT_TOTAL_BOUND")
        rows.append({"path": path.relative_to(output).as_posix(), **pin_bytes(raw)})
    return {"schema": "cherri-full56-original-artifact-manifest/1", "source": SOURCE,
            "files": rows, "totalBytes": total, "credentialOrEnvironmentOrGitConfigRetained": False}


def main():
    require(os.name == "posix" and sys.platform.startswith("linux"), "ACTUAL_LINUX_OWNER_REQUIRED")
    require(os.getuid() != 0 and os.environ.get("GITHUB_ACTIONS") == "true" and
            os.environ.get("GITHUB_REPOSITORY") == REPOSITORY and
            os.environ.get("GITHUB_EVENT_NAME") == "create" and
            os.environ.get("GITHUB_REF") == CONTROLLER_REF and
            os.environ.get("GITHUB_RUN_ATTEMPT") == "1", "EXACT_ORIGINAL_CREATE_RUN")
    run_id = os.environ.get("GITHUB_RUN_ID", "")
    controller_sha = os.environ.get("GITHUB_SHA", "")
    require(re.fullmatch(r"[0-9]+", run_id) is not None and re.fullmatch(r"[0-9a-f]{40}", controller_sha) is not None, "ACTUAL_RUN_AND_CONTROLLER_SHA")
    workflow = os.environ.get("GITHUB_WORKFLOW", "")
    require(workflow == "Produce Current Original 56 Gates" and
            os.environ.get("GITHUB_WORKFLOW_SHA") == controller_sha and
            os.environ.get("GITHUB_WORKFLOW_REF") == REPOSITORY + "/" + CONTROLLER_PATHS[0] + "@" + CONTROLLER_REF,
            "EXACT_WORKFLOW_NAME_AND_SOURCE")
    event_path = Path(os.environ["GITHUB_EVENT_PATH"])
    event_info = event_path.lstat()
    require(stat.S_ISREG(event_info.st_mode) and not event_path.is_symlink() and
            0 < event_info.st_size <= 1024 * 1024, "BOUNDED_CREATE_EVENT")
    event_raw = event_path.read_bytes()
    require(identity(event_info) == identity(event_path.lstat()), "STABLE_CREATE_EVENT")
    event = strict_json(event_raw)
    require(event.get("ref_type") == "branch" and
            event.get("ref") == CONTROLLER_REF.removeprefix("refs/heads/") and
            event.get("repository", {}).get("full_name") == REPOSITORY, "ACTUAL_BRANCH_EVENT")
    workspace = Path(os.environ["GITHUB_WORKSPACE"]).resolve(strict=True)
    controller = workspace / "controller"
    source = workspace / "producer"
    require(P.parents[2] == controller and controller.resolve(strict=True) == controller and
            source.resolve(strict=True) == source and source != controller, "SEPARATE_EXACT_CHECKOUTS")
    temp = Path(os.environ["RUNNER_TEMP"]).resolve(strict=True)
    root = temp / ("cherri-full56-original-" + run_id + "-1")
    require(not root.exists() and not root.is_symlink() and shutil.disk_usage(temp).free >= MIN_FREE_BYTES, "PRIVATE_OUTPUT_AND_CAPACITY")
    root.mkdir(mode=0o700)
    output = root / "evidence"; output.mkdir(mode=0o700)
    cache = root / "cache"; cache.mkdir(mode=0o700)
    (cache / "tmp").mkdir(mode=0o700)
    source_output = output / "source-inspection"; source_output.mkdir(mode=0o700)
    controller_output = output / "controller-inspection"; controller_output.mkdir(mode=0o700)
    report_path = output / "p10r3-gate-results.original.json"
    attestation_path = output / "p10r4-ci-attestation.original.json"
    failure = None; before = after = controller_before = controller_after = None
    producer = verification = None; summary = None; tool_before = tool_after = None
    original_report = emitted_report = emitted_attestation = None
    source_commit = controller_commit = None
    with owned.WholeBudget(WHOLE_SECONDS, CLEANUP_SECONDS, CLOSING_RESERVE_SECONDS) as budget:
        src = SourceOwner(source, source_output, budget)
        ctl = SourceOwner(controller, controller_output, budget)
        if "LD_LIBRARY_PATH" in os.environ:
            src.env["LD_LIBRARY_PATH"] = os.environ["LD_LIBRARY_PATH"]
        src.env.update(PYTHONDONTWRITEBYTECODE="1", PYTHONUNBUFFERED="1",
                       GOCACHE=str(cache / "go-build"), GOTMPDIR=str(cache / "tmp"), TMPDIR=str(cache / "tmp"),
                       GITHUB_RUN_ID=run_id, GITHUB_WORKFLOW=workflow, RUNNER_OS="Linux")
        try:
            owned.original(output / "create-event.original.json", event_raw)
            public_map = src.read(P / "source-map.original.json")
            expected = source_expected(public_map)
            owned.original(output / "public-source-map.original.json", public_map)
            before = src.snapshot(); check_snapshot(before, expected, SOURCE, SOURCE_TREE)
            owned.original(output / "source-before.original.json", before)
            source_commit = retain_source_commit(src, SOURCE, "source")
            controller_before = ctl.snapshot()
            require(controller_before["head"] == controller_sha and controller_before["branch"] == "" and controller_before["status"] == "", "EXACT_CONTROLLER_CHECKOUT")
            cfiles = controller_before["trackedPhysicalInputs"]
            require(set(cfiles) == set(expected) | set(CONTROLLER_PATHS) and
                    not set(expected) & set(CONTROLLER_PATHS) and
                    all(cfiles[name] == row for name, row in expected.items()), "ONLY_FOUR_CONTROLLER_ADDITIONS")
            owned.original(output / "controller-before.original.json", controller_before)
            controller_commit = retain_source_commit(ctl, controller_sha, "controller")
            tools = {"python": Path(sys.executable).resolve(strict=True),
                     "go": Path(shutil.which("go") or "").resolve(strict=True), "git": Path("/usr/bin/git").resolve(strict=True)}
            require(all(path.is_file() and not path.is_symlink() for path in tools.values()), "ACTUAL_TOOL_BINARIES")
            tool_before = {name: snapshot_pin(src, path) for name, path in tools.items()}
            owned.original(output / "tools-before.original.json", tool_before)
            run_process(src, "python-version", [str(tools["python"]), "--version"], TOOL_SECONDS)
            run_process(src, "go-version", [str(tools["go"]), "version"], TOOL_SECONDS)
            run_process(src, "git-version", ["/usr/bin/git", "--version"], TOOL_SECONDS)
            producer_raw = src.read(source / PRODUCER_PATH)
            require(sha(producer_raw) == PRODUCER_SHA256, "EXACT_UNMODIFIED_GATE_PRODUCER")
            owned.original(output / "run_release_gates.source.original.py", producer_raw)
            original_report = owned.original(output / "prior-tracked-gate-report.original.json", src.read(source / "docs/apple-runtime/p10/p10r3-gate-results.json"))
            owned.original(output / "owned_source_process.source.original.py", helper_bytes)
            owned.original(output / "owner.source.original.py", src.read(Path(__file__)))
            producer_argv = [str(tools["python"]), "-I", "-B", "-u", str(source / PRODUCER_PATH),
                             "--run-all", "--out-results", str(report_path), "--ci-attestation", str(attestation_path)]
            producer = run_process(src, "original-full56", producer_argv, PRODUCER_SECONDS)
            report_raw = src.read(report_path); attestation_raw = src.read(attestation_path)
            emitted_report = pin_bytes(report_raw); emitted_attestation = pin_bytes(attestation_raw)
            summary = validate_report(strict_json(report_raw), strict_json(attestation_raw), run_id, workflow)
            verification = run_process(src, "original-verify-commit-external-report",
                [str(tools["python"]), "-I", "-B", "-u", str(source / PRODUCER_PATH),
                 "--verify-commit", "--out-results", str(report_path)], VERIFY_SECONDS)
            require(src.read(report_path) == report_raw and src.read(attestation_path) == attestation_raw,
                    "EMITTED_ORIGINALS_UNCHANGED_BY_VERIFICATION")
            require(sha(src.read(source / PRODUCER_PATH)) == PRODUCER_SHA256, "PRODUCER_SOURCE_UNCHANGED")
        except BaseException as error:
            failure = {"type": type(error).__name__, "message": str(error)}
        finally:
            with budget.finalizing():
                try:
                    after = src.snapshot(finalizing=True)
                    owned.original(output / "source-after.original.json", after)
                    controller_after = ctl.snapshot(finalizing=True)
                    owned.original(output / "controller-after.original.json", controller_after)
                    require(before is not None and after == before, "COMPLETE_SOURCE_UNCHANGED")
                    require(controller_before is not None and controller_after == controller_before, "COMPLETE_CONTROLLER_UNCHANGED")
                    if tool_before is not None:
                        tool_after = {name: snapshot_pin(src, Path(value["path"])) for name, value in tool_before.items()}
                        owned.original(output / "tools-after.original.json", tool_after)
                        require(tool_before == tool_after, "ACTUAL_TOOLS_UNCHANGED")
                    budget.check()
                except BaseException as error:
                    failure = failure or {"type": type(error).__name__, "message": str(error)}
        status = "PASS_CURRENT_ORIGINAL_56_WITH_PLATFORM_BLOCKER" if failure is None else "FAILED_CURRENT_ORIGINAL_56"
        result = {"schema": "cherri-current-original-full56-execution/1", "status": status,
            "source": SOURCE, "tree": SOURCE_TREE, "parents": SOURCE_PARENTS, "fileCount": SOURCE_FILE_COUNT,
            "sourceRef": SOURCE_REF, "controllerSha": controller_sha, "controllerRef": CONTROLLER_REF,
            "runId": run_id, "runAttempt": 1, "sourceQualificationAuthority": QUALIFICATION_CUSTODY,
            "newContainingProfile": {"wholeSeconds": WHOLE_SECONDS, "producerSeconds": PRODUCER_SECONDS,
                "verifySeconds": VERIFY_SECONDS, "metadataSeconds": METADATA_SECONDS,
                "toolSeconds": TOOL_SECONDS, "cleanupSeconds": CLEANUP_SECONDS,
                "closingReserveSeconds": CLOSING_RESERVE_SECONDS},
            "originalInternalCommandsAndSemanticsUnmodified": True,
            "producerAttempts": sum("original-full56" in x["name"] for x in src.rows),
            "producerInvocations": sum("original-full56" in x["name"] and x["pid"] is not None for x in src.rows),
            "verifyCommitAttempts": sum("original-verify-commit" in x["name"] for x in src.rows),
            "verifyCommitInvocations": sum("original-verify-commit" in x["name"] and x["pid"] is not None for x in src.rows),
            "producer": producer, "verification": verification, "report": emitted_report,
            "attestation": emitted_attestation, "priorTrackedReport": original_report,
            "summary": summary, "sourceCommitOriginal": source_commit, "controllerCommitOriginal": controller_commit,
            "sourceUnchanged": before is not None and after == before,
            "controllerUnchanged": controller_before is not None and controller_after == controller_before,
            "toolsUnchanged": tool_before is not None and tool_after == tool_before,
            "processes": {"source": src.rows, "controller": ctl.rows},
            "failures": [] if failure is None else [failure], "elapsedSeconds": time.monotonic() - budget.started,
            "perGateEvidenceScope": "The unchanged producer emits genuine per-gate status, exit, duration and combined-output SHA256. It does not retain individual child stdout/stderr. Full outer producer and verifier stdout/stderr and process closure are retained.",
            "sourceReportWritten": False, "reportPublished": False, "newGitHubDispatch": False,
            "successfulOwnerAndArtifactCustodyRequired": True,
            "nativeExecuted": False, "physicalDeviceExecuted": False, "formalAcceptance": False, "releaseReady": False}
        owned.original(output / "result.original.json", result)
        manifest = artifact_index(output, budget)
        manifest_pin = owned.original(output / "artifact-manifest.original.json", manifest)
        owned.original(output / "artifact-summary.original.json", {"schema": "cherri-current-original-full56-summary/1",
            "status": status, "source": SOURCE, "runId": run_id, "controllerSha": controller_sha,
            "summary": summary, "manifest": manifest_pin, "reportPublished": False,
            "nativeExecuted": False, "formalAcceptance": False, "releaseReady": False})
        budget.check()
        print(json.dumps({"status": status, "source": SOURCE, "runId": run_id,
                          "summary": summary, "failures": result["failures"]}, sort_keys=True))
    return 0 if failure is None else 1


if __name__ == "__main__":
    sys.exit(main())
