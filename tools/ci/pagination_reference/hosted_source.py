"""Qualified hosted source/process primitives, adapted to one NEW generator role.

All source, module-cache, process and stream closures remain explicit.
No formatter, test, model, native action or source adoption is performed.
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
SOURCE = 'f5b7d2f0dd5cc43aaa199756215e7ba6a1388f43'
TREE = 'f5cce7464eb89bf38fc13dbdfcbcec4e248683be'
PARENTS = ('7d16b28b6f70804058e213adfe05524959a87d65',)
BRANCH = "probe/cherri-p10r15-pagination-reference-f5b7d2f-20261130"
OUTPUT = "cherri-pagination-reference-f5b7d2f"
SOURCE_COUNT = 8446
GO_AND_ROOT_MODULE_COUNT = 1158
HELPER_SHA = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
DEPENDENCY_SHA = "2911dda7fd8378b4691e6bb0b385fcd825819a92f0b56df2e6a074b8be41d3a8"
CONTRACT_SHA = "48c829073011b50c1747e23b310ab632718b8aa0e1f84eb6a366ca117d4ea46d"
AUTHORITY_SHA = "8451fbbf80cb3fa1ff4cdbc7c94a92fbd00f401a5b6b873af75ec78b1a44904f"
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
    dependency = load_module(here / "module_prerequisite.py", "pagination_reference_prerequisite", DEPENDENCY_SHA)
    ctx = dependency.context()
    require(ctx["binding"]["role"] == "pagination_reference" and
            (ctx["binding"]["source"], ctx["binding"]["tree"], tuple(ctx["binding"]["parents"]),
             ctx["binding"]["controllerBranch"], ctx["binding"]["outputName"], ctx["binding"]["sourceFileCount"]) ==
            (SOURCE, TREE, PARENTS, BRANCH, OUTPUT, SOURCE_COUNT), "EXACT_CURRENT_GENERATOR_SOURCE_BINDING")
    owned = dependency.load_owned(ctx)
    authority_raw = (here / "source-authorities.original.json").read_bytes()
    contract_raw = (here / "generation-contract.original.json").read_bytes()
    require(sha(authority_raw) == AUTHORITY_SHA and sha(contract_raw) == CONTRACT_SHA,
            "EXACT_SOURCE_AND_GENERATION_CONTRACT")
    authority, contract = dependency.strict_json(authority_raw), dependency.strict_json(contract_raw)
    require(authority["status"] == "BOUND" and
            (authority["source"], authority["tree"], tuple(authority["parents"])) ==
            (SOURCE, TREE, PARENTS), "ACTUAL_PUBLISHED_GENERATOR_SOURCE_IDENTITY")
    return ctx, dependency, owned, authority, contract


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

    def run(self, name, argv, seconds=20, finalizing=False, require_zero=True, cwd=None):
        selected_cwd = self.source if cwd is None else cwd
        require(selected_cwd in (self.source, self.source / "tools/language-docs") and
                selected_cwd.resolve(strict=True) == selected_cwd and selected_cwd.is_dir(),
                "EXACT_SOURCE_OR_ORIGINAL_GENERATOR_PACKAGE_CWD")
        name = "%03d-%s" % (len(self.processes) + 1, name)
        row = self.owned.run_owned(argv, cwd=selected_cwd, env=self.env, output=self.commands,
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
        require(authority["completeSourceFileCount"] == SOURCE_COUNT and
                authority["goAndRootModuleCount"] == GO_AND_ROOT_MODULE_COUNT and
                authority["reviewedFeaturePathCount"] == 41 and
                type(authority["featureFiles"]) is dict and len(authority["featureFiles"]) == 41,
                "EXACT_PUBLISHED_SOURCE_AND_REVIEWED_FEATURE_COUNTS")
        for name, row in authority["featureFiles"].items():
            require(all(files[name][key] == row[key] for key in ("bytes", "sha256", "blob")),
                    "EXACT_REVIEWED_POST_FORMAT_PAGINATION_FILE:" + name)
        for name, row in authority["dependencyFiles"].items():
            require(all(files[name][key] == row[key] for key in ("bytes", "sha256", "blob")),
                    "EXACT_COMPLETE_LOCAL_REPLACEMENT_DEPENDENCY:" + name)
        require(len(authority["dependencyFiles"]) == 66 and
                {p for p in files if p.startswith("third_party/go-plist/")} ==
                set(authority["dependencyFiles"]) - {"go.mod", "go.sum"}, "ALL_SIXTYFOUR_LOCAL_PLIST_INPUTS")
        required = {name for name in files if name.endswith(".go") or name in ("go.mod", "go.sum")}
        require(len(required) == GO_AND_ROOT_MODULE_COUNT, "ALL_CURRENT_GO_AND_ROOT_MODULE_ROWS")
        require(authority["requiredPackagePrefixes"] ==
                ["tools/language-docs/", "internal/language/schema/", "internal/language/types/"],
                "EXACT_GENERATOR_AND_SHARED_SCHEMA_SOURCE_SUBTREES")
        for prefix in authority["requiredPackagePrefixes"]:
            required.update(name for name in files if name.startswith(prefix))
        required.update(authority["dependencyFiles"])
        require(set(authority["selectedCurrentRows"]) == required,
                "COMPLETE_GENERATOR_GO_MODULE_SCHEMA_AND_LOCAL_DEPENDENCY_AUTHORITY_SET")
        for name, row in authority["selectedCurrentRows"].items():
            require(files[name]["bytes"] == row["bytes"] and files[name]["blob"] == row["blob"] and
                    (files[name]["mode"] & 0o111) == (int(row["mode"], 8) & 0o111),
                    "EXACT_CURRENT_GENERATOR_INPUT:" + name)
        main = authority["generatorMain"]
        require(main["path"] == "tools/language-docs/main.go" and
                all(files[main["path"]][key] == main[key] for key in ("bytes", "sha256", "blob")),
                "UNCHANGED_CANONICAL_GENERATOR_ALGORITHM")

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
