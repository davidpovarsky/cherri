"""NEW hosted focused-Go qualification supervisor.
Thirteen exact source-symbol and existing mobile parents, on one genuine integrated source.
This is not full CI, native, workflow, publication, or final179 acceptance.
"""
from pathlib import Path
import ast
import base64
import datetime
import fcntl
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
SOURCE = 'f9bbf6907eb668c495afac021cad196fc58596e0'
SOURCE_TREE = '6413bab566011c573c5d0db2766c76f77786df65'
SOURCE_PARENTS = ['2efcfee91d13d0ea9dd0413c4b722debb8269e08']
SOURCE_FILES = 8621
SOURCE_REF = 'refs/heads/agent/cherri-p10r15-ios-actions-consumer-20261202'
CONTROLLER_REF = 'refs/heads/probe/cherri-p10r15-mobile-symbols-official-go-f9bbf690-20261203'
PROSPECTIVE_PLAN_SHA256 = 'ed0275cf718a53d3f0d45d9f7d36e903be6cd95a2f129df6fa3de9ce4a5c6bcf'
PROSPECTIVE_PLAN_BYTES = 5688
ORDINARY_CUSTODY_SHA256 = '2bdfbf3513484bd632486a67da352010489daccefad99025eacf0a206eaec9d6'
WORKFLOW = ".github/workflows/p10r15-ci-consumer-focused-go.yml"
OWNER_PATH = "tools/ci/consumer_focused_go/qualify.py"
HELPER_PATH = "tools/ci/consumer_focused_go/owned_source_process.py"
MODULE_MANIFEST_PATH = "tools/ci/consumer_focused_go/module-manifest.original.json"
MODULE_MANIFEST_BYTES = 382847
MODULE_MANIFEST_SHA256 = 'bcb853a0048d1dcc51528865abb0d94c6a9cae591a9d02b72764fa35c9f77d41'
MODULE_ACQUIRER_PATH = "tools/ci/consumer_focused_go/acquire_modules.py"
MODULE_ACQUIRER_BYTES = 27445
MODULE_ACQUIRER_SHA256 = 'bc509d5119bbf67e1a97280251e8a9e2a57fd86b6c9df5224cad8952d511b022'
MODULE_FILE_COUNT = 9480
MODULE_TOTAL_BYTES = 529751469
DEPENDENCY_SOURCE_FILE_COUNT = 1263
CONTROLLER_PATHS = (WORKFLOW, OWNER_PATH, HELPER_PATH, MODULE_MANIFEST_PATH, MODULE_ACQUIRER_PATH)
REPOSITORY = "davidpovarsky/cherri"
HELPER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
WHOLE_SECONDS = 900
PRODUCTION_SECONDS = 600
GO_PACKAGE_SECONDS = 180
METADATA_SECONDS = 15
CLEANUP_SECONDS = 8
CLOSING_SECONDS = 60
MAX_FILE_BYTES = 67108864
MAX_ARTIFACT_BYTES = 268435456
MAX_ARTIFACT_MEMBERS = 2048
ADMISSION_FREE_BYTES = 4 * 1024**3
ADMISSION_MEMORY_BYTES = 2 * 1024**3
LIVE_FREE_BYTES = 1024**3
LIVE_MEMORY_BYTES = 512 * 1024**2
EXPECTED_GO_VERSION = "go version go1.24.13 linux/amd64"
ROOTS = ['TestP15MobileSourceSymbolsBothDialectsAndWire', 'TestP15MobileSourceSymbolsUseActualDocumentImports', 'TestP15MobileSourceSymbolsFailuresStayUnauthoritative', 'TestP15MobileSourceSymbolsAreIsolatedAcrossRequests', 'TestP15MobileSourceSymbolsSinkDoesNotChangeNativeOutput', 'TestIOS001_InvalidV2Source_DiagnosticNotLegacy', 'TestIOS002_ValidLegacySource', 'TestIOS003_PaletteActionSnippetsInV2', 'TestIOS004_AdvancedV2SourceVisualEdit', 'TestIOS005_UnsupportedVisualEdit_SourcePreserved', 'TestIOS006_ConcurrentRepeatedCompile', 'TestBackendRecovery27MobileCompletionEdits', 'TestBackendRecovery27MobileEditOracleRejectsChanges']
COMMAND = ['go', 'test', '-count=1', '-timeout=180s', '.', '-run', '^(TestP15MobileSourceSymbolsBothDialectsAndWire|TestP15MobileSourceSymbolsUseActualDocumentImports|TestP15MobileSourceSymbolsFailuresStayUnauthoritative|TestP15MobileSourceSymbolsAreIsolatedAcrossRequests|TestP15MobileSourceSymbolsSinkDoesNotChangeNativeOutput|TestIOS001_InvalidV2Source_DiagnosticNotLegacy|TestIOS002_ValidLegacySource|TestIOS003_PaletteActionSnippetsInV2|TestIOS004_AdvancedV2SourceVisualEdit|TestIOS005_UnsupportedVisualEdit_SourcePreserved|TestIOS006_ConcurrentRepeatedCompile|TestBackendRecovery27MobileCompletionEdits|TestBackendRecovery27MobileEditOracleRejectsChanges)$', '-v']
REVIEWED_SOURCE_PINS = {'build_profile.go': {'bytes': 6722, 'sha256': '5c7b65dd3ef50a3be1e3f375eb1858d02d1b12a09f223ef574b97654ee08bf7e', 'gitBlob': '43805c90e8fe388951491fef49915df33f35a7bb', 'mode': '100644'}, 'language_emit_adapter.go': {'bytes': 17942, 'sha256': 'f42cdf1c287bd646575c5852c170f0c5aebe57885e70c9fcfa8246ffa8b48d30', 'gitBlob': '06ec52e4b893060f6d847b5e6900a55bb7bd878a', 'mode': '100644'}, 'mobile_compiler.go': {'bytes': 19092, 'sha256': '67e7daf1dff6ead468dec382e9ae284ac3a14a532115b38ea604315c8cba2bce', 'gitBlob': 'b1af10b626279f2141056d15c7b348984ad947a4', 'mode': '100644'}, 'mobile_source_symbols.go': {'bytes': 2670, 'sha256': '24f926ffc6e6cbad1e71254df5fb421e9ccad4b96c5c9346538dded818277e1f', 'gitBlob': 'ac2c5fef1221b2f057eb5ce080a816f876f1fd08', 'mode': '100644'}, 'p15_mobile_source_symbols_test.go': {'bytes': 10668, 'sha256': '607838d37ed318f825f402d713f618a9ab6d055ae2599291b5742a8bf8df3d09', 'gitBlob': 'a743c72403f664fd3660543b905fa13ecc332b19', 'mode': '100644'}, 'ios_bridge_matrix_test.go': {'bytes': 8657, 'sha256': '0325590096b32c94d277823e96c662c9925122ac53a2512db1fb0a0f9f6c8ff5', 'gitBlob': 'f1bdab8b7fbaa02e30080f7077a9380954582d53', 'mode': '100644'}, 'p15_joined_editor_mobile_test.go': {'bytes': 6086, 'sha256': '30d417d90dcebf11a14587ee75c08f2bdce0ea09d3ad60f3d507cd535cea77e8', 'gitBlob': 'e9b0bb8561d79a8cdc2a1f4044d67f3f98f343a2', 'mode': '100644'}}
GO_TOOL_PINS = {'bin/go': {'bytes': 14327489, 'sha256': '84a0e87421e4cc48036b48ee32374de17479b7f8592822dcc57c93aa3ff337a7'}, 'bin/gofmt': {'bytes': 2926077, 'sha256': 'a59ea679748488c066579f525672abc840cc387d27eabc7100e30aba9e55218c'}, 'pkg/tool/linux_amd64/test2json': {'bytes': 2393560, 'sha256': '3da2c10bdfc9661385b50d0bf77644e4f8c930decfb6e186ee6751ed31885658'}, 'pkg/tool/linux_amd64/compile': {'bytes': 21165764, 'sha256': '793a5bed984dfe32210faaec36903ae1ab0b14953b172208b07a5369b2f0bc2b'}, 'pkg/tool/linux_amd64/link': {'bytes': 6230794, 'sha256': 'daef945dd4393fc6131a077d2bbc9870b861315ea37eb472e6157eab5c5059dc'}}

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
    for value in (SOURCE, SOURCE_TREE):
        require(isinstance(value, str) and re.fullmatch(r"[0-9a-f]{40}", value), "ACTUAL_BOUND_SOURCE_REQUIRED")
    require(isinstance(SOURCE_PARENTS, list) and SOURCE_PARENTS and
            all(re.fullmatch(r"[0-9a-f]{40}", s) for s in SOURCE_PARENTS), "ACTUAL_ORDERED_PARENTS")
    require(type(SOURCE_FILES) is int and SOURCE_FILES > 0 and
            isinstance(SOURCE_REF, str) and SOURCE_REF.startswith("refs/heads/") and
            isinstance(CONTROLLER_REF, str) and CONTROLLER_REF.startswith("refs/heads/") and
            SOURCE_REF != CONTROLLER_REF, "ACTUAL_DISTINCT_SOURCE_AND_CONTROLLER_REFS")
    require(type(PROSPECTIVE_PLAN_BYTES) is int and PROSPECTIVE_PLAN_BYTES > 0 and
            isinstance(PROSPECTIVE_PLAN_SHA256, str) and re.fullmatch(r"[0-9a-f]{64}", PROSPECTIVE_PLAN_SHA256) and
            isinstance(ORDINARY_CUSTODY_SHA256, str) and re.fullmatch(r"[0-9a-f]{64}", ORDINARY_CUSTODY_SHA256),
            "ACTUAL_PLAN_AND_ORDINARY_CUSTODY_BINDING")
    env = os.environ
    require(env.get("GITHUB_ACTIONS") == "true" and env.get("GITHUB_REPOSITORY") == REPOSITORY and
            env.get("GITHUB_EVENT_NAME") == "create" and env.get("GITHUB_REF") == CONTROLLER_REF and
            env.get("GITHUB_RUN_ATTEMPT") == "1" and
            re.fullmatch(r"[1-9][0-9]*", env.get("GITHUB_RUN_ID", "")), "EXACT_ONCE_CREATE_CONTEXT")
    sha = env.get("GITHUB_SHA", "")
    require(re.fullmatch(r"[0-9a-f]{40}", sha) and env.get("GITHUB_WORKFLOW_SHA") == sha and
            env.get("GITHUB_WORKFLOW_REF") == REPOSITORY + "/" + WORKFLOW + "@" + CONTROLLER_REF,
            "EXACT_CONTROLLER_WORKFLOW")
    require(platform.system() == "Linux" and platform.machine() in ("x86_64", "amd64") and
            env.get("RUNNER_ARCH") == "X64" and os.getuid() != 0, "ORIGINAL_LINUX_BUILD_RUNTIME")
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
    out = temporary / ("consumer-focused-go-" + env["GITHUB_RUN_ID"] + "-1") / "evidence"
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
        self.minimum = None
        self.cache = self.out.parent / "cache"
        self.lockfd = None
        self.lock_identity = None
        self.lock_released = False
        self.env = {key: os.environ[key] for key in
                    ("PATH", "HOME", "USER", "LOGNAME", "LANG", "LC_ALL", "TMPDIR", "GOPATH", "GOCACHE", "GOMODCACHE")
                    if key in os.environ}
        self.env.update(GIT_TERMINAL_PROMPT="0", GIT_ASKPASS="/bin/false", GIT_CONFIG_NOSYSTEM="1",
                        GIT_OPTIONAL_LOCKS="0", GOTOOLCHAIN="local", GOWORK="off", GOENV="off",
                        GOMAXPROCS="2", GOFLAGS="-mod=readonly", GOPROXY="off", GOSUMDB="off",
                        GOCACHE=str(self.cache/"gobuild"), GOMODCACHE=str(self.cache/"gomod"),
                        GOPATH=str(self.cache/"gopath"), GOTMPDIR=str(self.cache/"tmp"), TMPDIR=str(self.cache/"tmp"),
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
        current = capacity(self.out.parent)
        if self.minimum is None:
            self.minimum = dict(current)
        else:
            for key in ("freeBytes", "availableMemoryBytes"):
                self.minimum[key] = min(self.minimum[key], current[key])
        require(current["freeBytes"] >= LIVE_FREE_BYTES and current["availableMemoryBytes"] >= LIVE_MEMORY_BYTES,
                "ORIGINAL_LIVE_RESOURCE_FLOOR")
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
    def snapshot(self, cwd, expected_head, expected_tree, expected_count, finalizing=False):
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
        require(status == "" and branch == "", "EXACT_CLEAN_DETACHED_SOURCE")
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
            require(observed["gitBlob"] == git_id, "EVERY_TRACKED_SOURCE_BLOB_EXACT")
            rows[relative] = {"committedBlob": git_id, **observed}
        require(len(rows) == expected_count, "COMPLETE_EXPECTED_FILE_COUNT")
        return {"head": head, "tree": tree, "parents": parents[1:], "branch": branch, "status": status, "files": rows}

def validate_verbose(raw):
    # The admitted command is -v, not a substituted -json invocation.
    lines = raw.decode("utf-8").splitlines()
    names = {key: [] for key in ("run", "pass", "fail", "skip")}
    for line in lines:
        match = re.fullmatch(r"\s*=== RUN\s+(\S+)", line)
        if match:
            names["run"].append(match.group(1))
        match = re.fullmatch(r"\s*--- (PASS|FAIL|SKIP): (\S+) \([0-9.]+s\)", line)
        if match:
            names[match.group(1).lower()].append(match.group(2))
    require(all(len(value) == len(set(value)) for value in names.values()), "NO_DUPLICATE_NAMED_OUTCOME")
    require(not names["fail"] and not names["skip"] and set(names["run"]) == set(names["pass"]),
            "ALL_ACTUALLY_RUN_NAMES_PASSED_WITHOUT_SKIP")
    parents = [name for name in names["run"] if "/" not in name]
    require(set(parents) == set(ROOTS) and len(parents) == 13, "ALL_THIRTEEN_EXACT_PARENTS_EXECUTED_ONCE")
    require(all(name.split("/", 1)[0] in ROOTS for name in names["run"]), "NO_UNSELECTED_PARENT")
    require(sum(line == "PASS" for line in lines) == 1 and not any(line == "FAIL" for line in lines) and
            len([line for line in lines if re.fullmatch(r"ok\s+github\.com/electrikmilk/cherri\s+[0-9.]+s", line)]) == 1,
            "ONE_REAL_SUCCESSFUL_PACKAGE_OUTCOME")
    return {"parents": parents, "counts": {key: len(value) for key, value in names.items()}, "names": names}
def seal(owner, result):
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
    mp = owner.original("artifact-manifest.original.json", {
        "schema": "cherri-consumer-focused-go-original-artifact-manifest/1", **authority,
        "files": rows, "totalBytes": total, "credentialsOrGitConfigurationArchived": False})
    owner.original("artifact-summary.original.json", {
        "schema": "cherri-consumer-focused-go-original-artifact-summary/1", **authority,
        "status": result["status"], "manifest": mp, "focusedGoOnly": True,
        "actualTestCounts": result.get("testCounts"), "nativeExecuted": False,
        "fullCIReplacement": False})

def capacity(root):
    memory = {line.split(":", 1)[0]: int(line.split()[1]) * 1024
              for line in Path("/proc/meminfo").read_text().splitlines()
              if line.startswith(("MemTotal:", "MemAvailable:"))}
    return {"freeBytes": shutil.disk_usage(root).free, "availableMemoryBytes": memory["MemAvailable"],
            "totalMemoryBytes": memory["MemTotal"], "affinityCPUs": len(os.sched_getaffinity(0))}

def directory_snapshot(root, budget, maximum=8*1024**3, max_members=200000):
    require(root.is_dir() and root.resolve(strict=True) == root and not root.is_symlink(), "REAL_SNAPSHOT_DIRECTORY")
    rows, total = {}, 0
    for directory, dirs, files in os.walk(root, followlinks=False):
        dirs.sort()
        files.sort()
        for name in dirs:
            require(not (Path(directory)/name).is_symlink(), "NO_DIRECTORY_SYMLINK")
        for name in files:
            budget.check()
            path = Path(directory)/name
            before = identity(path)
            require(stat.S_ISREG(before[2]) and not path.is_symlink(), "NO_SNAPSHOT_SPECIAL_FILE")
            total += before[6]
            require(total <= maximum and len(rows) < max_members, "BOUNDED_COMPLETE_DIRECTORY_SNAPSHOT")
            hasher = hashlib.sha256()
            seen = 0
            with path.open("rb") as stream:
                fd_before = os.fstat(stream.fileno())
                require((fd_before.st_dev, fd_before.st_ino, fd_before.st_mode, fd_before.st_uid,
                         fd_before.st_gid, fd_before.st_nlink, fd_before.st_size,
                         fd_before.st_mtime_ns, fd_before.st_ctime_ns) == before, "SNAPSHOT_FD_JOIN")
                while True:
                    budget.check()
                    part = stream.read(1048576)
                    if not part:
                        break
                    seen += len(part)
                    require(seen <= before[6] and seen <= maximum, "SNAPSHOT_STREAM_BOUND")
                    hasher.update(part)
                fd_after = os.fstat(stream.fileno())
                require((fd_after.st_dev, fd_after.st_ino, fd_after.st_mode, fd_after.st_uid,
                         fd_after.st_gid, fd_after.st_nlink, fd_after.st_size,
                         fd_after.st_mtime_ns, fd_after.st_ctime_ns) == before, "SNAPSHOT_FD_STABLE")
            require(identity(path) == before and seen == before[6], "SNAPSHOT_INPUT_STABLE")
            rows[path.relative_to(root).as_posix()] = {"bytes": seen, "sha256": hasher.hexdigest(), "mode": stat.S_IMODE(before[2])}
    return {"files": rows, "bytes": total}

def tool_snapshot(tool_root, budget):
    require(tool_root.is_dir() and tool_root.resolve(strict=True) == tool_root, "REAL_GO_TOOLCHAIN_ROOT")
    rows = {}
    for relative, expected in GO_TOOL_PINS.items():
        path = tool_root/relative
        raw = bounded_read(path, budget)
        require(len(raw) == expected["bytes"] and digest(raw) == expected["sha256"], "EXACT_ORIGINAL_GO88_TOOL_BYTES")
        rows[relative] = {"path": str(path), "identity": identity(path), **expected}
    for key, path in (("python", Path(sys.executable).resolve(strict=True)), ("git", Path("/usr/bin/git").resolve(strict=True))):
        raw = bounded_read(path, budget)
        rows[key] = {"path": str(path), "identity": identity(path), "bytes": len(raw), "sha256": digest(raw)}
    return rows

def stage_authentic_module_cache(owner, before_source, tools_before):
    """New full-root scope, using the same bounded official private intake."""
    budget = owner.budget
    root = owner.cache / "gomod"
    require(directory_snapshot(root, budget) == {"files": {}, "bytes": 0}, "FRESH_MODULE_STAGING_DESTINATION")
    manifest_path = owner.ctx["controller"] / MODULE_MANIFEST_PATH
    raw = bounded_read(manifest_path, budget)
    require(len(raw) == MODULE_MANIFEST_BYTES and digest(raw) == MODULE_MANIFEST_SHA256,
            "EXACT_METADATA_ONLY_MODULE_MANIFEST")
    manifest = json.loads(raw)
    require(manifest.get("schema") == "cherri-root-go-official-module-manifest/1" and
            manifest.get("package") == "." and manifest.get("fileCount") == MODULE_FILE_COUNT and
            manifest.get("totalBytes") == MODULE_TOTAL_BYTES and
            manifest.get("sourceFileCount") == DEPENDENCY_SOURCE_FILE_COUNT and
            manifest.get("sourceBytesOrEncodedModulePayloadIncluded") is False and
            manifest.get("dependencyBodiesExported") is False and manifest.get("priorRefusedCarrierRepublished") is False and
            manifest.get("fullBytesHashProjectionSHA256") ==
                "795fe802f14fb1e02243f44d27b2d1ee13e9dc2f3771964d1eff70b88a8b6884",
            "EXACT_ROOT_OFFICIAL_MODULE_MANIFEST_SCOPE")
    source_pins = manifest["sourceFiles"]
    require(isinstance(source_pins, dict) and len(source_pins) == DEPENDENCY_SOURCE_FILE_COUNT and
            set(source_pins) == {name for name in before_source["files"]
                                if name.endswith(".go") or Path(name).name in ("go.mod", "go.sum")},
            "EVERY_TRACKED_GO_AND_MODULE_SOURCE_PIN")
    for relative, expected in source_pins.items():
        budget.check()
        actual = before_source["files"].get(relative)
        require(actual is not None and set(expected) == {"bytes", "sha256", "gitBlob", "mode"} and
                all(actual.get(key) == value for key, value in expected.items()),
                "EVERY_COMPILED_DEPENDENCY_SOURCE_EXACT")
    metadata = manifest["metadataFiles"]
    require(isinstance(metadata, dict) and len(metadata) == manifest["metadataFileCount"] == 232 and
            len(manifest["moduleZips"]) == manifest["expandedModuleCount"] == 31 and
            manifest["endpointCount"] == 123 and
            all(set(row) == {"bytes", "sha256", "mode"} for row in metadata.values()),
            "EXACT_ROOT_MODULE_METADATA_PINS")
    acquirer = owner.ctx["controller"] / MODULE_ACQUIRER_PATH
    acquisition_raw = bounded_read(acquirer, budget)
    require(len(acquisition_raw) == MODULE_ACQUIRER_BYTES and
            digest(acquisition_raw) == MODULE_ACQUIRER_SHA256, "EXACT_REVIEWED_OFFICIAL_ACQUIRER")
    python = Path(tools_before["python"]["path"])
    python_raw = bounded_read(python, budget)
    require(identity(python) == tuple(tools_before["python"]["identity"]) and
            len(python_raw) == tools_before["python"]["bytes"] and
            digest(python_raw) == tools_before["python"]["sha256"], "EXACT_QUALIFIED_PYTHON_FOR_ACQUISITION")
    owner.original("module-manifest.original.json", raw)
    owner.original("module-acquirer.original.py", acquisition_raw)
    output = owner.out / "official-module-acquisition"
    require(not output.exists(), "ONCE_ONLY_MODULE_ACQUISITION_OUTPUT")
    argv = [str(python), "-I", "-B", str(acquirer), str(manifest_path), str(root),
            str(output), str(owner.ctx["producer"]), MODULE_MANIFEST_SHA256, owner.ctx["runId"]]
    row, _ = owner.command("official-module-acquisition", argv, owner.ctx["producer"],
                           seconds=PRODUCTION_SECONDS)
    owner.successful(row)
    acquired = json.loads(bounded_read(output / "result.original.json", budget))
    expected = acquired.get("cacheSnapshot")
    require(isinstance(expected, dict) and set(expected) == {"files", "bytes"} and
            expected["bytes"] == MODULE_TOTAL_BYTES and isinstance(expected["files"], dict) and
            len(expected["files"]) == MODULE_FILE_COUNT, "COMPLETE_ROOT_CACHE_SNAPSHOT_REQUIRED")
    projection = {}
    for relative, observed in expected["files"].items():
        budget.check()
        require(isinstance(relative, str) and not relative.startswith("/") and "\\" not in relative and
                all(part not in ("", ".", "..") for part in relative.split("/")) and
                set(observed) == {"bytes", "sha256", "mode"} and type(observed["bytes"]) is int and
                0 <= observed["bytes"] <= MODULE_TOTAL_BYTES and
                re.fullmatch(r"[0-9a-f]{64}", observed["sha256"]) and
                observed["mode"] == (0o664 if relative.startswith("cache/download/") else 0o444),
                "EXACT_ROOT_SNAPSHOT_ROW_SHAPE")
        projection[relative] = {key: observed[key] for key in ("bytes", "sha256")}
    projection_raw = (json.dumps(projection, sort_keys=True, separators=(",", ":")) + "\n").encode()
    require(digest(projection_raw) == manifest["fullBytesHashProjectionSHA256"] and
            sum(row["bytes"] for row in projection.values()) == MODULE_TOTAL_BYTES and
            all(expected["files"].get(name) == row for name, row in metadata.items()),
            "ALL_9480_HISTORICAL_BYTE_HASH_ROWS_AUTHENTICATED")
    require(acquired.get("status") == "PASS_OFFICIAL_EXACT_9480_MODULE_FILES" and
            acquired.get("errorType") is None and acquired.get("errorCode") is None and
            acquired.get("runIdFromActualParent") == owner.ctx["runId"] and
            acquired.get("endpointAttempts") == acquired.get("requiredEndpoints") == 123 and
            acquired.get("cacheFiles") == MODULE_FILE_COUNT and acquired.get("cacheBytes") == MODULE_TOTAL_BYTES and
            acquired.get("networkUsed") is True and acquired.get("retry") is False and
            acquired.get("goTestInvocations") == 0 and acquired.get("sourceMutation") is False and
            acquired.get("credentialsReadOrSent") is False and acquired.get("dependencyContentsExported") is False and
            acquired.get("allInputIdentitiesUnchanged") is True,
            "ACTUAL_ROOT_OFFICIAL_ACQUISITION_REQUIRED")
    require(directory_snapshot(root, budget) == expected, "COMPLETE_STAGED_MODULE_SNAPSHOT")
    require(bounded_read(acquirer, budget) == acquisition_raw and bounded_read(manifest_path, budget) == raw,
            "OFFICIAL_ACQUIRER_AND_MANIFEST_UNCHANGED")
    owner.original("module-staging.original.json", {"schema": "cherri-root-go-module-staging/1",
        "manifestBytes": len(raw), "manifestSHA256": digest(raw), "sourceFiles": len(source_pins),
        "fileCount": len(projection), "totalBytes": MODULE_TOTAL_BYTES, "networkUsed": True,
        "fullBytesHashProjectionSHA256": digest(projection_raw),
        "historicalModuleAuthority": manifest["originalModuleAuthority"],
        "officialAcquisitionResult": {"bytes": (output / "result.original.json").stat().st_size,
            "sha256": digest(bounded_read(output / "result.original.json", budget))},
        "existingCacheReadOrMutation": False, "newPrivateCacheOnly": True,
        "subsequentGoTestGOPROXY": "off", "subsequentGoTestGOSUMDB": "off"})
    return expected
def main():
    os.umask(0o077)
    ctx = exact_context()
    helper = Path(__file__).resolve().parent / "owned_source_process.py"
    raw = helper.read_bytes()
    require(len(raw) == 13465 and digest(raw) == HELPER_SHA256, "EXACT_PROCESS_HELPER")
    spec = importlib.util.spec_from_file_location("consumer_focused_original_owned_process", helper)
    owned = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = owned
    spec.loader.exec_module(owned)
    with owned.WholeBudget(WHOLE_SECONDS, cleanup_seconds=CLEANUP_SECONDS, final_reserve=CLOSING_SECONDS) as budget:
        budget.started = START
        budget.deadline = START + WHOLE_SECONDS
        owner = ReportOwner(ctx, budget, owned)
        source, controller = ctx["producer"], ctx["controller"]
        result = {"schema": "cherri-mobile-source-symbols-hosted-owner/1", "status": "FAIL",
                  "source": SOURCE, "sourceTree": SOURCE_TREE, "sourceParents": SOURCE_PARENTS,
                  "sourceRef": SOURCE_REF, "sourceFileCount": SOURCE_FILES,
                  "runId": ctx["runId"], "runAttempt": 1, "controllerSha": ctx["controllerSha"],
                  "prospectivePlanSHA256": PROSPECTIVE_PLAN_SHA256, "prospectivePlanBytes": PROSPECTIVE_PLAN_BYTES,
                  "ordinaryCustodySHA256": ORDINARY_CUSTODY_SHA256,
                  "profileKind": "NEW_ROOT_MODULE_SCOPE_WITH_ORIGINAL_FOCUSED_GO_LIMITS",
                  "wholeSeconds": WHOLE_SECONDS, "childSeconds": PRODUCTION_SECONDS,
                  "goPackageSeconds": GO_PACKAGE_SECONDS, "cleanupSeconds": CLEANUP_SECONDS,
                  "closingSeconds": CLOSING_SECONDS, "processes": owner.rows, "failures": [],
                  "goTestInvocations": 0, "nativeExecuted": False, "fullCIReplacement": False,
                  "formalAcceptance": False, "remoteSourceMutation": False, "focusedGoOnly": True}
        before_source = before_controller = module_before = tools_before = git_before = None
        tool_root = None
        test_row = None
        owner.original("event.original.json", ctx["eventRaw"])
        owner.original("owner.original.py", bounded_read(Path(__file__), budget))
        owner.original("helper.original.py", raw)
        owner.original("workflow.original.yml", bounded_read(controller / WORKFLOW, budget))
        try:
            current = capacity(owner.out.parent)
            owner.original("capacity-before.original.json", current)
            require(current["freeBytes"] >= ADMISSION_FREE_BYTES and
                    current["availableMemoryBytes"] >= ADMISSION_MEMORY_BYTES, "ORIGINAL_RESOURCE_ADMISSION")
            require(not owner.cache.exists(), "FRESH_EXCLUSIVE_CACHE_NAMESPACE")
            owner.cache.mkdir(mode=0o700)
            for name in ("gobuild", "gomod", "gopath", "tmp"):
                (owner.cache/name).mkdir(mode=0o700)
            lock_path = owner.cache/"owner.lock"
            owner.lockfd = os.open(lock_path, os.O_RDWR | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, 0o600)
            owner.lock_identity = identity(lock_path)
            require(os.fstat(owner.lockfd).st_ino == owner.lock_identity[1] and
                    owner.lock_identity[3] == os.getuid() and owner.lock_identity[5] == 1,
                    "EXACT_CREATED_CACHE_LOCK")
            fcntl.flock(owner.lockfd, fcntl.LOCK_EX | fcntl.LOCK_NB)
            owner.original("cache-ownership.original.json", {"namespace": str(owner.cache), "lock": str(lock_path),
                "identity": owner.lock_identity, "uid": os.getuid(), "exclusive": True,
                "moduleDownloadsAllowed": "official-pinned-preparation-child-only", "sharedGCPOrMacCacheUsed": False})
            controller_tree = owner.git(controller, "rev-parse", "HEAD^{tree}").decode().strip()
            before_controller = owner.snapshot(controller, ctx["controllerSha"], controller_tree, SOURCE_FILES + len(CONTROLLER_PATHS))
            require(before_controller["parents"] == [SOURCE], "SOLE_ACTUAL_SOURCE_CONTROLLER_PARENT")
            delta = owner.git(controller, "diff-tree", "--no-commit-id", "--name-status", "--no-renames",
                              "-r", SOURCE, ctx["controllerSha"]).decode().splitlines()
            require(sorted(delta) == sorted("A\t" + path for path in CONTROLLER_PATHS), "ONLY_FIVE_CONTROLLER_ADDITIONS")
            owner.original("controller-before.original.json", before_controller)
            origin = owner.git(source, "remote", "get-url", "origin").decode().strip()
            require(origin in ("https://github.com/" + REPOSITORY, "https://github.com/" + REPOSITORY + ".git"),
                    "EXACT_QUALIFIED_CHECKOUT_ORIGIN")
            before_source = owner.snapshot(source, SOURCE, SOURCE_TREE, SOURCE_FILES)
            require(before_source["parents"] == SOURCE_PARENTS, "EXACT_ACTUAL_SOURCE_ORDERED_PARENTS")
            require(all(before_controller["files"].get(path) == row for path, row in before_source["files"].items()),
                    "CONTROLLER_BASE_SOURCE_EXACT")
            for name, expected in REVIEWED_SOURCE_PINS.items():
                actual = before_source["files"][name]
                require(all(actual[key] == value for key, value in expected.items()), "EXACT_REVIEWED_CONSUMER_SOURCE")
            owner.original("source-before.original.json", before_source)
            git_before = directory_snapshot(source/".git", budget)
            owner.original("git-metadata-before.original.json", git_before)
            go = Path(shutil.which("go", path=owner.env["PATH"])).resolve(strict=True)
            require(go.name == "go" and go.parent.name == "bin", "EXACT_SETUP_GO_EXECUTABLE_LAYOUT")
            tool_root = go.parent.parent
            tools_before = tool_snapshot(tool_root, budget)
            owner.original("tools-before.original.json", tools_before)
            version_row, version = owner.command("go-version", [str(go), "version"], source)
            owner.successful(version_row)
            require(version.decode().strip() == EXPECTED_GO_VERSION, "ORIGINAL_QUALIFIED_GO_VERSION")
            expected_modules = stage_authentic_module_cache(owner, before_source, tools_before)
            module_before = directory_snapshot(owner.cache/"gomod", budget)
            require(module_before == expected_modules, "AUTHENTIC_POPULATED_OFFLINE_MODULE_CACHE")
            owner.original("module-cache-before.original.json", module_before)
            argv = [str(go)] + COMMAND[1:]
            require(argv[1:] == ["test", "-count=1", "-timeout=180s", ".", "-run",
                                "^(" + "|".join(ROOTS) + ")$", "-v"], "EXACT_ADMITTED_THIRTEEN_PARENT_ARGV")
            owner.original("invocation.original.json", {"schema": "cherri-consumer-focused-go-invocation/1",
                "source": SOURCE, "sourceTree": SOURCE_TREE, "runId": ctx["runId"], "runAttempt": 1,
                "controllerSha": ctx["controllerSha"], "argv": argv, "roots": ROOTS,
                "originalCommand": COMMAND, "testSelectionChanged": False,
                "actualGoPathSubstitutionOnly": True, "fakeGithubSourceEnvironment": False})
            owner.original("environment.original.json", {key: owner.env[key] for key in
                ("GOTOOLCHAIN", "GOWORK", "GOENV", "GOMAXPROCS", "GOFLAGS", "GOPROXY", "GOSUMDB",
                 "GOCACHE", "GOMODCACHE", "GOPATH", "GOTMPDIR", "TMPDIR", "GIT_OPTIONAL_LOCKS")})
            result["goTestInvocations"] = 1
            test_row, stdout = owner.command("thirteen-mobile-symbol-parents", argv, source, seconds=PRODUCTION_SECONDS)
            outcomes = validate_verbose(stdout)
            owner.original("named-outcomes.original.json", outcomes)
            result["testCounts"] = outcomes["counts"]
            owner.successful(test_row)
            result["status"] = "PASS_THIRTEEN_MOBILE_SOURCE_SYMBOL_PARENTS"
        except BaseException as error:
            result["failures"].append({"stage": "qualification", "type": type(error).__name__, "message": str(error)})
        finally:
            with budget.finalizing():
                closing_groups = []
                try:
                    after_source = owner.snapshot(source, SOURCE, SOURCE_TREE, SOURCE_FILES, finalizing=True)
                    owner.original("source-after.original.json", after_source)
                    require(before_source is not None and after_source == before_source, "ENTIRE_SOURCE_UNCHANGED")
                    after_controller = owner.snapshot(controller, ctx["controllerSha"], before_controller["tree"], SOURCE_FILES + len(CONTROLLER_PATHS), finalizing=True)
                    owner.original("controller-after.original.json", after_controller)
                    require(after_controller == before_controller, "ENTIRE_CONTROLLER_UNCHANGED")
                    git_after = directory_snapshot(source/".git", budget)
                    owner.original("git-metadata-after.original.json", git_after)
                    require(git_before is not None and git_after == git_before, "ORIGINAL_GIT_METADATA_UNCHANGED")
                    module_after = directory_snapshot(owner.cache/"gomod", budget)
                    owner.original("module-cache-after.original.json", module_after)
                    require(module_before is not None and module_after == module_before, "OFFLINE_MODULE_CACHE_UNCHANGED")
                    tools_after = tool_snapshot(tool_root, budget)
                    owner.original("tools-after.original.json", tools_after)
                    require(tools_before is not None and tools_after == tools_before, "ORIGINAL_TOOLS_UNCHANGED")
                    require(bounded_read(helper, budget) == raw, "EXACT_HELPER_AFTER")
                    result["sourceAndControllerAndGitUnchanged"] = True
                    result["moduleCacheAndToolsUnchanged"] = True
                except BaseException as error:
                    result["failures"].append({"stage": "closing-identities", "type": type(error).__name__, "message": str(error)})
                try:
                    for row in owner.rows:
                        budget.check()
                        observed = owned.group_observation(row["pgid"]) if row.get("pgid") is not None else None
                        closing_groups.append({"name": row["name"], "pid": row.get("pid"), "pgid": row.get("pgid"),
                                               "sid": row.get("sid"), "observation": observed})
                        require(row["cleanup"].get("parentReaped") is True and observed is not None and
                                observed.get("state") == "ABSENT", "FRESH_OWNED_GROUP_ABSENCE")
                    owner.original("groups-closing.original.json", closing_groups)
                except BaseException as error:
                    result["failures"].append({"stage": "group-closure", "type": type(error).__name__, "message": str(error)})
                try:
                    if owner.lockfd is not None:
                        lock_path = owner.cache/"owner.lock"
                        require(identity(lock_path) == owner.lock_identity and
                                os.fstat(owner.lockfd).st_ino == owner.lock_identity[1], "EXACT_OWNED_CACHE_LOCK_AFTER")
                        fcntl.flock(owner.lockfd, fcntl.LOCK_UN)
                        os.close(owner.lockfd)
                        owner.lockfd = None
                        owner.lock_released = True
                    owner.original("cache-release.original.json", {"lockReleased": owner.lock_released,
                        "identity": owner.lock_identity, "cacheRetained": True, "foreignCacheMutation": False})
                except BaseException as error:
                    result["failures"].append({"stage": "lock-closure", "type": type(error).__name__, "message": str(error)})
                if budget.cancel_signal is not None or budget.alarm_fired or time.monotonic() >= budget.deadline:
                    result["failures"].append({"stage": "owner", "type": "CANCELLED_OR_DEADLINE", "signal": budget.cancel_signal})
                result["elapsedSeconds"] = time.monotonic() - START
                result["ownedGroups"] = len(owner.rows)
                result["minimumCapacity"] = owner.minimum
                result["cacheLockReleased"] = owner.lock_released
                result["allOwnedGroupsClosed"] = all(row["cleanup"].get("parentReaped") and
                    row["cleanup"].get("after", {}).get("state") == "ABSENT" for row in owner.rows)
                if result["failures"] or not result["allOwnedGroupsClosed"] or not owner.lock_released:
                    result["status"] = "FAIL"
                with budget.defer():
                    result_pin = owner.original("result.original.json", result)
                try:
                    seal(owner, result)
                except BaseException as error:
                    with budget.defer():
                        owner.original("artifact-seal-failure.original.json", {"schema": "cherri-consumer-focused-go-seal-failure/1",
                            "result": result_pin, "type": type(error).__name__, "message": str(error),
                            "existingOriginalsPreserved": True, "formalAcceptance": False})
                    raise
        print(json.dumps({"status": result["status"], "source": SOURCE, "result": str(owner.out/"result.original.json"),
                          "testCounts": result.get("testCounts"), "formalAcceptance": False}))
        return 0 if result["status"] == "PASS_THIRTEEN_MOBILE_SOURCE_SYMBOL_PARENTS" else 1
if __name__ == "__main__":
    raise SystemExit(main())
