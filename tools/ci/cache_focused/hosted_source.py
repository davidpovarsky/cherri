"""NEW hosted custody for the exact cache-focused cohort; no Oracle identity claim.

The original 467 process owner and shared public-module prerequisite retain
their own deadlines and source/cache predicates.  This module observes two
ordinary Actions checkouts.  It never edits source, formats in place, dispatches
another workflow, or treats a historical report as current acceptance.
"""
from pathlib import Path
import hashlib
import importlib.util
import json
import os
import re
import shutil
import stat
import sys
import time

sys.dont_write_bytecode = True
SOURCE = "22c34cdb91b8a547acaa15fc2b68bc82e60e64cb"
TREE = "92346d53feb1b902bcd4252f976d1c1b1e71a399"
PARENTS = ('fdccf0910ca440274e6a8e643d73c1bc6e035700', 'e493c3112888576a496cee6b12a3b33d4667d235')
BRANCH = "probe/cherri-p10r15-pagination145-22c34cd-20261130"
OUTPUT = "cherri-pagination145-22c34cd-20261130"
SOURCE_COUNT = 8448
GO_AND_ROOT_MODULE_COUNT = 1160
HELPER_SHA = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
DEPENDENCY_SHA = "8c80c72bfcfa0aa572c08df09c1a7d02abcee0267bdf5098458f57c16d49dd12"
CONTRACT_SHA = "a98bee9835b3d3b24e43ee37bdf3b9e523fc94bbb8d7dcf77adbbbb5417ac91c"
AUTHORITY_SHA = "f2e6bc8f5f732fbda8008595fd26d43fd92666acc22c618f01b41a1b7682d5d2"
INVENTORY_SHA = "fd7625a8e0ca5140e668ab955613359699325f0d46605c063f67b5e96113c0d0"
GOFMT_SHA = "2b4f1f53e408951d0bdc58828a249497450fb2e0ae13d136be271b9d81e1fc28"
ADMISSION = {"disk": 8 * 1024**3, "memory": 4 * 1024**3, "shm": 384 * 1024**2}
LIVE = {"disk": 2 * 1024**3, "memory": 2 * 1024**3, "shm": 192 * 1024**2}
FIELDS = ("st_dev", "st_ino", "st_mode", "st_uid", "st_gid", "st_size", "st_mtime_ns", "st_ctime_ns")


def require(value, code):
    if not value:
        raise RuntimeError(code)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def load_module(path, name, digest):
    require(path.resolve(strict=True) == path and stat.S_ISREG(path.lstat().st_mode) and
            sha(path.read_bytes()) == digest, "EXACT_REVIEWED_MODULE:" + name)
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    sys.modules[name] = module
    spec.loader.exec_module(module)
    return module


def context():
    here = Path(__file__).resolve(strict=True).parent
    dependency = load_module(here / "module_prerequisite.py", "cache_hosted_prerequisite", DEPENDENCY_SHA)
    ctx = dependency.context()
    require(ctx["binding"]["role"] == "cache_focused" and
            (ctx["binding"]["source"], ctx["binding"]["tree"], tuple(ctx["binding"]["parents"]),
             ctx["binding"]["controllerBranch"], ctx["binding"]["outputName"], ctx["binding"]["sourceFileCount"]) ==
            (SOURCE, TREE, PARENTS, BRANCH, OUTPUT, SOURCE_COUNT), "EXACT_CURRENT_HOSTED_SELECTION")
    owned = dependency.load_owned(ctx)
    contract = load_module(here / "qualification_contract.py", "cache_focused_contract", CONTRACT_SHA)
    authority_raw = (here / "source-authorities.original.json").read_bytes()
    inventory_raw = (here / "test-inventory.original.json").read_bytes()
    require(sha(authority_raw) == AUTHORITY_SHA and sha(inventory_raw) == INVENTORY_SHA,
            "EXACT_SOURCE_AND_CASE_AUTHORITIES")
    authority, inventory = json.loads(authority_raw), json.loads(inventory_raw)
    require((authority["source"], authority["tree"], tuple(authority["parents"])) ==
            (SOURCE, TREE, PARENTS), "CURRENT_AUTHORITY_IDENTITY")
    return ctx, dependency, owned, contract, authority, inventory


class Phase:
    """File custody plus original-owned commands; every phase has its own budget."""

    def __init__(self, ctx, owned, budget, suffix, output_cap):
        self.ctx, self.owned, self.budget = ctx, owned, budget
        self.source, self.controller = ctx["source"], ctx["controller"]
        self.output = Path(ctx["environment"]["RUNNER_TEMP"]).resolve(strict=True) / (OUTPUT + suffix)
        self.processes = []
        self.minimum = {key: 1 << 62 for key in LIVE}
        self.output_cap, self.last_output_check = output_cap, 0
        self.monitor()
        require(all(self.minimum[key] >= value for key, value in ADMISSION.items()),
                "EXISTING_HOSTED_ADMISSION_NOT_ORACLE_VOLUME_ALIAS")
        require(not self.output.exists() and not self.output.is_symlink(), "CREATE_ONLY_PHASE_OUTPUT")
        self.output.mkdir(mode=0o700)
        self.commands, self.temporary = self.output / "commands", self.output / "tmp"
        self.commands.mkdir(mode=0o700)
        self.temporary.mkdir(mode=0o700)
        self.env = {key: ctx["environment"][key] for key in ("PATH", "LANG", "LC_ALL", "LC_CTYPE", "TZ")
                    if key in ctx["environment"]}
        self.env.update(PYTHONDONTWRITEBYTECODE="1", GOMAXPROCS="1", GOFLAGS="-p=1 -mod=readonly",
                        GOMEMLIMIT="1GiB", GOTOOLCHAIN="local", GOENV="off", GOWORK="off",
                        GOTELEMETRY="off", GOPROXY="off", GOSUMDB="off", GIT_NO_REPLACE_OBJECTS="1",
                        GIT_OPTIONAL_LOCKS="0", GIT_TERMINAL_PROMPT="0",
                        TMPDIR=str(self.temporary), GOTMPDIR=str(self.temporary))
        self.owned.original(self.output / "admission.original.json", {
            "observed": dict(self.minimum), "admission": ADMISSION, "live": LIVE,
            "route": "NEW hosted Linux ARM64; no Oracle root/development-volume or UID identity claim"})

    def monitor(self):
        self.budget.check()
        memory = {key: int(value.strip().split()[0]) * 1024 for key, value in
                  (line.split(":", 1) for line in Path("/proc/meminfo").read_text().splitlines())}
        observed = {"disk": min(shutil.disk_usage(path).free for path in
                    (self.source, Path(self.ctx["environment"]["RUNNER_TEMP"]))),
                    "memory": memory["MemAvailable"], "shm": shutil.disk_usage("/dev/shm").free}
        for key, value in observed.items():
            self.minimum[key] = min(self.minimum[key], value)
            require(value >= LIVE[key], "UNCHANGED_HOSTED_LIVE_FLOOR:" + key)
        if self.output.exists() and time.monotonic() - self.last_output_check >= 1:
            self.last_output_check = time.monotonic()
            total = 0
            for root, directories, files in os.walk(self.output, followlinks=False):
                for name in directories + files:
                    info = (Path(root) / name).lstat()
                    require(stat.S_ISREG(info.st_mode) or stat.S_ISDIR(info.st_mode), "NO_OUTPUT_LINK_OR_SPECIAL")
                    if stat.S_ISREG(info.st_mode):
                        total += info.st_size
            require(total <= self.output_cap, "BOUNDED_RETAINED_PHASE_OUTPUT")

    def stable(self, path, cap=128 * 1024**2):
        path = Path(path)
        before = path.lstat()
        require(path.resolve(strict=True) == path and stat.S_ISREG(before.st_mode) and before.st_size <= cap,
                "REGULAR_BOUNDED_PHYSICAL_INPUT:" + str(path))
        digest = hashlib.sha256()
        blob = hashlib.sha1(("blob %d\0" % before.st_size).encode())
        with path.open("rb") as stream:
            require(all(getattr(os.fstat(stream.fileno()), k) == getattr(before, k) for k in FIELDS),
                    "HELD_INPUT_IDENTITY")
            for chunk in iter(lambda: stream.read(1024**2), b""):
                self.budget.check()
                digest.update(chunk)
                blob.update(chunk)
            require(all(getattr(os.fstat(stream.fileno()), k) == getattr(before, k) for k in FIELDS),
                    "HELD_INPUT_UNCHANGED")
        require(all(getattr(path.lstat(), k) == getattr(before, k) for k in FIELDS), "PHYSICAL_INPUT_UNCHANGED")
        return {"bytes": before.st_size, "sha256": digest.hexdigest(), "blob": blob.hexdigest(),
                "mode": stat.S_IMODE(before.st_mode)}

    def run(self, name, argv, seconds=20, finalizing=False, require_zero=True):
        name = "%03d-%s" % (len(self.processes) + 1, name)
        row = self.owned.run_owned(argv, cwd=self.source, env=self.env, output=self.commands,
                                   name=name, budget=self.budget, seconds=seconds,
                                   monitor=self.monitor, post_reserve=2 if finalizing else None)
        self.processes.append(row)
        require(row["cleanup"]["parentReaped"] and row["cleanup"]["after"]["state"] == "ABSENT",
                "ORIGINAL_GROUP_CLOSED_BEFORE_NEXT_COMMAND")
        if require_zero:
            self.owned.require_success(row)
        stdout = self.commands / (name + ".stdout.original")
        stderr = self.commands / (name + ".stderr.original")
        return row, stdout, stderr

    def git(self, directory, name, *args, finalizing=False):
        _, stdout, stderr = self.run(name, ["git", "--no-replace-objects", "-C", str(directory), *args],
                                     20, finalizing)
        require(stderr.stat().st_size == 0, "READ_ONLY_GIT_STDERR_EMPTY")
        return stdout.read_bytes()

    def snapshot(self, directory, source, tree=None, selected=None, finalizing=False):
        require(not self.git(directory, "replace", "replace", "-l", finalizing=finalizing), "NO_REPLACE_REFS")
        actual = self.git(directory, "identity", "rev-parse", "HEAD", "HEAD^{tree}",
                          finalizing=finalizing).decode().splitlines()
        require(actual[0] == source and (tree is None or actual[1] == tree), "EXACT_SELECTED_GIT_IDENTITY")
        require(not self.git(directory, "status", "status", "--porcelain=v1", "--untracked-files=all",
                             finalizing=finalizing), "CLEAN_ORDINARY_SOURCE")
        entries = self.git(directory, "tree", "ls-tree", "-rz", "--full-tree", "HEAD",
                           *(["--", *selected] if selected else []), finalizing=finalizing)
        files = {}
        for entry in entries.split(b"\0"):
            if not entry:
                continue
            metadata, path = entry.split(b"\t", 1)
            mode, kind, blob = metadata.decode().split()
            path = path.decode()
            require(mode in ("100644", "100755") and kind == "blob" and not path.startswith("/") and
                    all(part not in ("", ".", "..", ".git") for part in path.split("/")) and path not in files,
                    "EXACT_CLOSED_TRACKED_FILE")
            observed = self.stable(directory / path)
            require(observed["blob"] == blob and (observed["mode"] & 0o111) == (int(mode, 8) & 0o111),
                    "COMPLETE_PHYSICAL_BYTES_MATCH_GIT")
            files[path] = observed
        require(files and (selected is None or set(files) == set(selected)), "COMPLETE_TRACKED_SELECTION")
        return {"source": actual[0], "tree": actual[1], "files": files}

    def source_pair(self, finalizing=False):
        source = self.snapshot(self.source, SOURCE, TREE, finalizing=finalizing)
        require(len(source["files"]) == SOURCE_COUNT and sum(
            name.endswith(".go") or name in ("go.mod", "go.sum") for name in source["files"]) ==
            GO_AND_ROOT_MODULE_COUNT, "EXACT_CURRENT_COMPLETE_SOURCE_COUNTS")
        controller = self.snapshot(self.controller, self.ctx["controllerSHA"],
                                   selected=self.ctx["controllerFiles"], finalizing=finalizing)
        return source, controller

    def require_authorities(self, snapshot, authority):
        files = snapshot["files"]
        for name, row in authority["candidateFiles"].items():
            observed = files[name]
            require(all(observed[key] == row[key] for key in ("bytes", "sha256", "blob")),
                    "EXACT_CURRENT_REVIEWED_CACHE_CANDIDATE:" + name)
        require(len(authority["candidateFiles"]) == 30 and
                len([p for p in authority["candidateFiles"] if p.endswith(".go")]) == 26,
                "ALL_THIRTY_CACHE_CANDIDATES_TWENTYSIX_GO")
        require(set(authority["candidateFiles"]) == set(authority["preservedOriginalCachePaths"]),
                "ALL_ORIGINAL_THIRTY_CACHE_PATHS_RETAINED")
        require(type(authority["repairFiles"]) is dict and authority["repairFiles"] and
                not set(authority["repairFiles"]).intersection(authority["candidateFiles"]),
                "EXACT_ADDITIONAL_REPAIR_AUTHORITY_SET")
        for name, row in authority["repairFiles"].items():
            require(all(files[name][key] == row[key] for key in ("bytes", "sha256", "blob")),
                    "EXACT_ADDITIONAL_REVIEWED_REPAIR_SOURCE:" + name)
        require(set(authority["preservedOriginalSelectedPaths"]) <= set(authority["selectedCurrentRows"]),
                "ALL_ORIGINAL_SELECTED_INPUT_PATHS_RETAINED")
        for prefix in authority["requiredAdditionalPackagePrefixes"]:
            require({name for name in files if name.startswith(prefix)} <= set(authority["selectedCurrentRows"]),
                    "COMPLETE_ADDITIONAL_PACKAGE_INPUT_SUBTREE:" + prefix)
        for name, row in authority["dependencyFiles"].items():
            require(all(files[name][key] == row[key] for key in ("bytes", "sha256", "blob")),
                    "EXACT_COMPLETE_LOCAL_REPLACEMENT_DEPENDENCY:" + name)
        require(len(authority["dependencyFiles"]) == 66 and
                {p for p in files if p.startswith("third_party/go-plist/")} ==
                set(authority["dependencyFiles"]) - {"go.mod", "go.sum"}, "ALL_SIXTYFOUR_LOCAL_PLIST_INPUTS")
        for name, row in authority["selectedCurrentRows"].items():
            require(files[name]["bytes"] == row["bytes"] and files[name]["blob"] == row["blob"] and
                    (files[name]["mode"] & 0o111) == (int(row["mode"], 8) & 0o111),
                    "CURRENT_SELECTED_INPUT_AND_FIXTURE:" + name)

    def retain_authorities(self):
        self.owned.original(self.output / "github-event.original.json",
                            Path(self.ctx["environment"]["GITHUB_EVENT_PATH"]).read_bytes())
        for name in self.ctx["controllerFiles"]:
            target = self.output / "controller-originals" / name
            target.parent.mkdir(parents=True, exist_ok=True)
            self.owned.original(target, (self.controller / name).read_bytes())

    def complete_groups(self):
        rows = []
        for row in self.processes:
            self.budget.check()
            require(row["cleanup"]["parentReaped"] and row["cleanup"]["after"]["state"] == "ABSENT",
                    "ALL_ACTUAL_GROUPS_CLOSED")
            actual = json.loads((self.commands / (row["name"] + ".process.original.json")).read_bytes())
            start = json.loads((self.commands / (row["name"] + ".start.original.json")).read_bytes())
            require(actual == row and all(start[k] == row[k] for k in ("name", "argv", "pid", "pgid", "sid")),
                    "ACTUAL_COMPLETE_PROCESS_START_AND_TERMINAL")
            for stream in ("stdout", "stderr"):
                pin = self.stable(self.commands / (row["name"] + "." + stream + ".original"))
                require(row[stream]["complete"] and all(pin[k] == row[stream][k] for k in ("bytes", "sha256")),
                        "ALL_ORIGINAL_STREAM_BYTES_RETAINED")
            rows.append(row)
        require(len(list(self.commands.glob("*.process.original.json"))) == len(rows), "NO_UNDECLARED_PROCESS_RECORD")
        return rows

    def terminal(self, result):
        try:
            groups = self.complete_groups()
        except BaseException as error:
            result["failures"].append({"stage": "process-custody", "type": type(error).__name__, "message": str(error)})
            groups = self.processes
        result.update(processes=groups, closedGroups=len(groups),
                      minimumCapacity=self.minimum, elapsedSeconds=time.monotonic() - self.budget.started,
                      finishedAt=self.owned.utc())
        if self.budget.cancel_signal is not None or self.budget.alarm_fired or time.monotonic() >= self.budget.deadline:
            result["failures"].append({"stage": "deadline", "message": "ORIGINAL_WHOLE_DEADLINE_OR_CANCEL"})
        if result["failures"]:
            result["status"] = "FAILED"
        with self.budget.defer():
            pin = self.owned.original(self.output / "result.original.json", result)
        print(json.dumps({"path": str(self.output / "result.original.json"), **pin,
                          "status": result["status"], "failures": result["failures"]}), flush=True)
        return 0 if result["status"].startswith("PASS_") else 1
