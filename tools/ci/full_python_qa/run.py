"""Run the original complete shortcuts QA discovery once on a pinned Linux source.

This is a new Linux carrier, not a historical acceptance or native-runtime owner.
The process helper is reused verbatim; test selection remains unittest discovery.
"""
from pathlib import Path, PurePosixPath
from contextlib import contextmanager
import hashlib
import importlib.util
import json
import os
import re
import signal
import stat
import sys
import time

HELPER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
AUTHORITY_SHA256 = 'd8f2d516e001dca0271f9967d17d413cbe809693ebe94e383ecac19a112390ac'
SOURCE_MAP_SHA256 = 'f382eb651da2081c0e3f9e7146f61eec2d815a601833536e8056c61f8b74a9e9'
SOURCE_SHA = '147d443b25cace2befe4243f901c01d2ab266ea5'
SOURCE_TREE = '4dae588b94ce3f20d2501c8f7fe84566b7b60aca'
SOURCE_PARENTS = ['20e7ff0407e5d31d6bc933dc0688320eefdfd14e']
SOURCE_COUNT = 8628
CONTROLLER_REF = 'refs/heads/probe/cherri-p10r15-full-python-qa-147d443b-20261203'
PROFILE = {"wholeSeconds": 1200, "testSeconds": 900, "installSeconds": 120,
           "venvSeconds": 30, "metadataSeconds": 20, "cleanupSeconds": 8,
           "closingReserveSeconds": 60, "workflowMinutes": 25, "ownerMinutes": 21}
TEST_ARGS = ["-m", "unittest", "discover", "-s", "tools/shortcuts-simulator-qa",
             "-p", "test_*.py", "-v"]
CONTROLLER_ADDITIONS = [".github/workflows/p10r15-full-python-qa-linux.yml",
                        "tools/ci/full_python_qa/run.py",
                        "tools/ci/full_python_qa/owned_source_process.py",
                        "tools/ci/full_python_qa/authority.json",
                        "tools/ci/full_python_qa/source-file-map.json"]


def require(condition, reason):
    if not condition:
        raise ValueError(reason)


def read_pinned(path, expected, maximum):
    require(type(expected) is str and re.fullmatch(r"[0-9a-f]{64}", expected),
            "UNBOUND_FILE_AUTHORITY")
    before = path.lstat()
    require(stat.S_ISREG(before.st_mode) and not path.is_symlink(), "REGULAR_AUTHORITY_REQUIRED")
    require(before.st_size <= maximum, "AUTHORITY_SIZE")
    with path.open("rb") as stream:
        require(file_identity(os.fstat(stream.fileno())) == file_identity(before), "AUTHORITY_OPEN_IDENTITY")
        raw = stream.read(maximum + 1)
        require(file_identity(os.fstat(stream.fileno())) == file_identity(before), "AUTHORITY_READ_IDENTITY")
    require(len(raw) == before.st_size and file_identity(path.lstat()) == file_identity(before),
            "AUTHORITY_STABLE_SIZE")
    require(hashlib.sha256(raw).hexdigest() == expected, "AUTHORITY_HASH")
    return raw


def load_helper(directory):
    path = directory / "owned_source_process.py"
    read_pinned(path, HELPER_SHA256, 20000)
    spec = importlib.util.spec_from_file_location("full_python_qa_owned_process", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def source_rows(root, expected, budget, expected_count=None):
    actual = {}
    total = 0
    count = SOURCE_COUNT if expected_count is None else expected_count
    require(type(expected) is dict and len(expected) == count, "SOURCE_MAP_COUNT")
    for name, row in sorted(expected.items()):
        budget.check()
        rel = PurePosixPath(name)
        require(not rel.is_absolute() and str(rel) == name and
                all(p not in ("", ".", "..") for p in rel.parts), "SOURCE_PATH")
        require(set(row) == {"bytes", "sha256", "gitBlob", "mode"} and
                row["mode"] in ("100644", "100755"), "SOURCE_ROW_SCHEMA")
        path = root / name
        require(path.resolve(strict=True) == path and not path.is_symlink(), "SOURCE_SYMLINK")
        before = path.stat()
        require(stat.S_ISREG(before.st_mode) and before.st_size == row["bytes"] and
                0 <= before.st_size <= 32 * 1024 * 1024, "SOURCE_FILE_SIZE")
        require(bool(before.st_mode & 0o111) == (row["mode"] == "100755"), "SOURCE_MODE")
        sha = hashlib.sha256()
        blob = hashlib.sha1(("blob " + str(before.st_size) + "\0").encode())
        with path.open("rb") as stream:
            for chunk in iter(lambda: stream.read(1024 * 1024), b""):
                budget.check()
                sha.update(chunk)
                blob.update(chunk)
        after = path.stat()
        require(file_identity(before) == file_identity(after), "SOURCE_MOVED_DURING_READ")
        observed = {"bytes": after.st_size, "sha256": sha.hexdigest(),
                    "gitBlob": blob.hexdigest(), "mode": row["mode"]}
        require(observed == row, "SOURCE_BYTES:" + name)
        total += after.st_size
        require(total <= 512 * 1024 * 1024, "SOURCE_TOTAL_SIZE")
        actual[name] = observed
    return actual


def file_identity(value):
    return [value.st_dev, value.st_ino, value.st_mode, value.st_uid, value.st_gid,
            value.st_nlink, value.st_size, value.st_mtime_ns, value.st_ctime_ns]


@contextmanager
def invocation_budget():
    """One absolute deadline includes verified-helper loading and all setup."""
    started = time.monotonic()
    deadline = started + PROFILE["wholeSeconds"]
    require(sys.platform == "linux", "LINUX_OWNER_REQUIRED")
    require(signal.getitimer(signal.ITIMER_REAL) == (0.0, 0.0), "NO_INHERITED_ALARM")
    previous = {}

    def prelude_signal(signum, _frame):
        raise RuntimeError("INVOCATION_DEADLINE" if signum == signal.SIGALRM else "INVOCATION_CANCELLED")

    try:
        for signum in (signal.SIGINT, signal.SIGTERM, signal.SIGALRM):
            previous[signum] = signal.getsignal(signum)
            signal.signal(signum, prelude_signal)
        signal.setitimer(signal.ITIMER_REAL, max(0.000001, deadline - time.monotonic()))
        here = Path(__file__).resolve().parent
        helper = load_helper(here)
        require(time.monotonic() < deadline, "PRELUDE_DEADLINE")
        budget = helper.WholeBudget(PROFILE["wholeSeconds"],
                                   cleanup_seconds=PROFILE["cleanupSeconds"],
                                   final_reserve=PROFILE["closingReserveSeconds"])
        # Bind the existing helper's public timing fields to the same entry
        # instant; its numeric profile and every child deadline stay unchanged.
        budget.started = started
        budget.deadline = deadline
        signal.setitimer(signal.ITIMER_REAL, 0)
        for signum, handler in previous.items():
            signal.signal(signum, handler)
        previous.clear()
        with budget:
            budget.check()
            yield helper, budget, here
    finally:
        if previous:
            signal.setitimer(signal.ITIMER_REAL, 0)
            for signum, handler in previous.items():
                signal.signal(signum, handler)


def clean_namespace(root, expected, budget):
    """Inventory every checkout path outside its separately observed .git."""
    wanted_dirs = {"."}
    for name in expected:
        wanted_dirs.update(str(p) for p in PurePosixPath(name).parents)
    files, directories = {}, {}
    for directory, dirs, names in os.walk(root, topdown=True, followlinks=False):
        budget.check()
        path = Path(directory)
        relative = str(path.relative_to(root))
        value = path.lstat()
        require(stat.S_ISDIR(value.st_mode) and not path.is_symlink(), "CHECKOUT_DIRECTORY")
        directories[relative] = file_identity(value)
        if path == root:
            require(".git" in dirs and (root / ".git").is_dir() and
                    not (root / ".git").is_symlink(), "ORDINARY_GIT_DIRECTORY")
            dirs.remove(".git")
        for name in sorted(dirs + names):
            budget.check()
            item = path / name
            value = item.lstat()
            require(not item.is_symlink() and
                    (stat.S_ISREG(value.st_mode) or stat.S_ISDIR(value.st_mode)), "CHECKOUT_ENTRY_KIND")
            if name in names:
                require(stat.S_ISREG(value.st_mode), "CHECKOUT_REGULAR_FILE")
                files[str(item.relative_to(root))] = file_identity(value)
        require(len(files) + len(directories) <= 4 * (SOURCE_COUNT + len(CONTROLLER_ADDITIONS)),
                "CHECKOUT_NAMESPACE_BOUND")
        dirs.sort()
    require(set(files) == set(expected) and set(directories) == wanted_dirs,
            "EXACT_CLEAN_CHECKOUT_NAMESPACE")
    return {"files": files, "directories": directories}


def git_storage(root, budget):
    """Hash every regular Git file and retain stable inode metadata, including refs/config."""
    git_root = root / ".git"
    require(git_root.resolve(strict=True) == git_root and git_root.is_dir(), "ORDINARY_GIT_STORAGE")
    files, directories = {}, {}
    total = 0
    for directory, dirs, names in os.walk(git_root, topdown=True, followlinks=False):
        budget.check()
        path = Path(directory)
        info = path.lstat()
        require(stat.S_ISDIR(info.st_mode) and not path.is_symlink(), "GIT_DIRECTORY")
        directories[str(path.relative_to(git_root))] = file_identity(info)
        for name in sorted(dirs):
            item = path / name
            require(stat.S_ISDIR(item.lstat().st_mode) and not item.is_symlink(), "GIT_NO_SYMLINK_DIRECTORY")
        for name in sorted(names):
            budget.check()
            item = path / name
            before = item.lstat()
            require(stat.S_ISREG(before.st_mode) and not item.is_symlink(), "GIT_REGULAR_FILE")
            require(0 <= before.st_size <= 512 * 1024 * 1024, "GIT_FILE_BOUND")
            total += before.st_size
            require(total <= 512 * 1024 * 1024, "GIT_TOTAL_BOUND")
            digest = hashlib.sha256()
            consumed = 0
            with item.open("rb") as stream:
                require(file_identity(os.fstat(stream.fileno())) == file_identity(before), "GIT_OPEN_IDENTITY")
                for chunk in iter(lambda: stream.read(1024 * 1024), b""):
                    budget.check()
                    consumed += len(chunk)
                    require(consumed <= before.st_size, "GIT_FILE_GREW")
                    digest.update(chunk)
                require(file_identity(os.fstat(stream.fileno())) == file_identity(before), "GIT_READ_IDENTITY")
            require(consumed == before.st_size and file_identity(item.lstat()) == file_identity(before),
                    "GIT_STORAGE_CHANGED_DURING_READ")
            files[str(item.relative_to(git_root))] = {
                "identity": file_identity(before), "bytes": consumed, "sha256": digest.hexdigest()}
        require(len(files) + len(directories) <= 4 * (SOURCE_COUNT + len(CONTROLLER_ADDITIONS)),
                "GIT_NAMESPACE_BOUND")
        dirs.sort()
    return {"files": files, "directories": directories, "bytes": total}


def retain_terminal(output, result, helper, budget):
    """A provisional result cannot become accepted PASS after cancellation or the deadline."""
    accepted = output / "result.original.json"
    provisional = output / "result.provisional-unaccepted.original.json"
    late = output / "result.terminal-unaccepted.original.json"
    with budget.defer():
        result["finishedAt"] = helper.utc()
        result["ownerSeconds"] = time.monotonic() - budget.started
        result["cancelSignal"] = budget.cancel_signal
        result["alarmFired"] = budget.alarm_fired
        if budget.cancel_signal is not None or budget.alarm_fired or time.monotonic() >= budget.deadline:
            result["status"] = "FAILED"
        raw = (json.dumps(result, sort_keys=True, indent=2) + "\n").encode()
        require(len(raw) <= 2 * 1024 * 1024, "TERMINAL_RESULT_BOUND")
        with provisional.open("xb") as stream:
            stream.write(raw)
            stream.flush()
            os.fsync(stream.fileno())
        observation = {
            "schema": "cherri-linux-qa-terminal-retention-observation/1",
            "resultBytes": len(raw), "resultSHA256": hashlib.sha256(raw).hexdigest(),
            "phase": "after-provisional-result-retention", "observedAt": helper.utc(),
            "ownerSeconds": time.monotonic() - budget.started,
            "cancelSignal": budget.cancel_signal, "alarmFired": budget.alarm_fired,
            "acceptedResultClaim": False,
        }
        helper.original(output / "terminal-retention.original.json", observation)
        if budget.cancel_signal is not None or budget.alarm_fired or time.monotonic() >= budget.deadline:
            result["status"] = "FAILED"
            return False
        require(not accepted.exists() and not late.exists(), "TERMINAL_NAMESPACE")
        provisional.rename(accepted)
        if budget.cancel_signal is not None or budget.alarm_fired or time.monotonic() >= budget.deadline:
            accepted.rename(late)
            result["status"] = "FAILED"
            return False
        return True


def main():
    with invocation_budget() as (helper, budget, here):
        require(sys.platform == "linux" and Path("/proc/self/stat").is_file(), "LINUX_OWNER_REQUIRED")
        require(len(sys.argv) == 1, "FIXED_ROUTE_ONLY")
        require(type(SOURCE_SHA) is str and re.fullmatch(r"[0-9a-f]{40}", SOURCE_SHA) and
                type(SOURCE_TREE) is str and re.fullmatch(r"[0-9a-f]{40}", SOURCE_TREE) and
                type(SOURCE_PARENTS) is list and len(SOURCE_PARENTS) == 1 and
                all(type(p) is str and re.fullmatch(r"[0-9a-f]{40}", p) for p in SOURCE_PARENTS) and
                type(SOURCE_COUNT) is int and SOURCE_COUNT > 0, "UNBOUND_SOURCE")
        require(os.environ.get("GITHUB_REPOSITORY") == "davidpovarsky/cherri" and
                os.environ.get("GITHUB_EVENT_NAME") == "create" and
                os.environ.get("GITHUB_RUN_ATTEMPT") == "1" and
                os.environ.get("GITHUB_REF") == CONTROLLER_REF and
                type(CONTROLLER_REF) is str and CONTROLLER_REF.startswith("refs/heads/probe/"),
                "EVENT_IDENTITY")
        run_id = os.environ.get("GITHUB_RUN_ID", "")
        controller_sha = os.environ.get("GITHUB_SHA", "")
        require(run_id.isdecimal() and re.fullmatch(r"[0-9a-f]{40}", controller_sha), "RUN_IDENTITY")
        base = Path(os.environ["GITHUB_WORKSPACE"]).resolve(strict=True)
        controller = base / "controller"
        root = base / "producer"
        require(here == controller / "tools/ci/full_python_qa" and root.resolve(strict=True) == root,
                "ISOLATED_CHECKOUTS")
        temp = Path(os.environ["RUNNER_TEMP"]).resolve(strict=True)
        work = temp / ("cherri-full-python-qa-" + run_id + "-1")
        work.mkdir(mode=0o700)
        output = work / "evidence"
        output.mkdir(mode=0o700)
        child_temp = work / "child-temp"
        child_temp.mkdir(mode=0o700)
        child_env = {key: os.environ[key] for key in
                     ("PATH", "HOME", "LANG", "LC_ALL", "GOROOT", "GOMODCACHE", "GOCACHE")
                     if key in os.environ}
        child_env.update(PYTHONDONTWRITEBYTECODE="1", PYTHONNOUSERSITE="1",
                         TMPDIR=str(child_temp), GIT_TERMINAL_PROMPT="0", GIT_OPTIONAL_LOCKS="0")
        uname = os.uname()
        result = {"schema": "cherri-full-linux-python-qa/1", "status": "INCOMPLETE",
                  "source": SOURCE_SHA, "tree": SOURCE_TREE, "sourceParents": SOURCE_PARENTS,
                  "controller": controller_sha, "controllerRef": CONTROLLER_REF,
                  "runID": run_id, "attempt": 1, "profile": PROFILE,
                  "testSelection": TEST_ARGS, "testInvocations": 0, "testSummary": None,
                  "sourceBefore": None, "sourceAfter": None,
                  "controllerBefore": None, "controllerAfter": None, "error": None,
                  "nativeAcceptance": False, "formal179Acceptance": False,
                  "environment": {"python": sys.version, "platform": {"system": uname.sysname, "release": uname.release, "machine": uname.machine},
                                  "uid": os.geteuid(), "gid": os.getegid()},
                  "processes": []}
        def command(name, args, cwd=root, seconds=PROFILE["metadataSeconds"]):
            row = helper.run_owned(args, cwd=cwd, env=child_env, output=output, name=name,
                                   budget=budget, seconds=seconds,
                                   post_reserve=0 if name.startswith("after-") else None)
            result["processes"].append(row)
            return row

        def git(name, args, cwd=root):
            row = command(name, ["/usr/bin/git", "--no-optional-locks", *args], cwd=cwd)
            helper.require_success(row)
            return (output / (name + ".stdout.original")).read_bytes()

        def verify_source(phase, expected):
            require(git(phase + "-head", ["rev-parse", "HEAD"]).decode().strip() == SOURCE_SHA,
                    "SOURCE_HEAD")
            raw_commit = git(phase + "-commit", ["cat-file", "commit", SOURCE_SHA])
            require(hashlib.sha1(b"commit " + str(len(raw_commit)).encode() + b"\0" + raw_commit).hexdigest() == SOURCE_SHA,
                    "SOURCE_RAW_COMMIT_HASH")
            header = raw_commit.split(b"\n\n", 1)[0].decode().splitlines()
            require([x[5:] for x in header if x.startswith("tree ")] == [SOURCE_TREE] and
                    [x[7:] for x in header if x.startswith("parent ")] == SOURCE_PARENTS,
                    "SOURCE_COMMIT")
            raw_tree = git(phase + "-tree", ["ls-tree", "-rz", "--full-tree", SOURCE_SHA])
            entries = {}
            for entry in raw_tree.split(b"\0"):
                if not entry:
                    continue
                meta, name = entry.split(b"\t", 1)
                mode, kind, blob = meta.decode().split(" ")
                require(kind == "blob" and name.decode() not in entries, "SOURCE_TREE_ENTRY")
                entries[name.decode()] = {"mode": mode, "gitBlob": blob}
            require(entries == {p: {k: r[k] for k in ("mode", "gitBlob")} for p, r in expected.items()},
                    "SOURCE_FULL_GIT_MAP")
            require(git(phase + "-status", ["status", "--porcelain=v1", "--untracked-files=all", "--ignored"]) == b"",
                    "SOURCE_NOT_CLEAN")
            actual = source_rows(root, expected, budget)
            pin = helper.original(output / (phase + "-physical-map.original.json"), actual)
            namespace = helper.original(output / (phase + "-namespace.original.json"),
                                        clean_namespace(root, expected, budget))
            storage = helper.original(output / (phase + "-git-storage.original.json"),
                                      git_storage(root, budget))
            return {"source": SOURCE_SHA, "tree": SOURCE_TREE, "files": len(actual),
                    "physicalMap": pin, "namespace": namespace, "gitStorage": storage}

        def verify_controller(phase, expected):
            prefix = phase + "-controller"
            require(git(prefix + "-head", ["rev-parse", "HEAD"], controller).decode().strip() == controller_sha,
                    "CONTROLLER_HEAD")
            raw = git(prefix + "-commit", ["cat-file", "commit", controller_sha], controller)
            require(hashlib.sha1(b"commit " + str(len(raw)).encode() + b"\0" + raw).hexdigest() == controller_sha,
                    "CONTROLLER_RAW_COMMIT_HASH")
            header = raw.split(b"\n\n", 1)[0].decode().splitlines()
            trees = [x[5:] for x in header if x.startswith("tree ")]
            require(len(trees) == 1 and re.fullmatch(r"[0-9a-f]{40}", trees[0]) and
                    [x[7:] for x in header if x.startswith("parent ")] == [SOURCE_SHA],
                    "CONTROLLER_SOLE_PARENT")
            delta = git(prefix + "-delta", ["diff-tree", "--no-commit-id", "--name-status", "-r",
                                             controller_sha], controller).decode().splitlines()
            require(sorted(delta) == ["A\t" + p for p in sorted(CONTROLLER_ADDITIONS)],
                    "CONTROLLER_ONLY_DECLARED_ADDITIONS")
            raw_tree = git(prefix + "-tree", ["ls-tree", "-rz", "--full-tree", controller_sha], controller)
            entries = {}
            for entry in raw_tree.split(b"\0"):
                if not entry:
                    continue
                meta, name = entry.split(b"\t", 1)
                mode, kind, blob = meta.decode().split(" ")
                require(kind == "blob" and name.decode() not in entries, "CONTROLLER_TREE_ENTRY")
                entries[name.decode()] = {"mode": mode, "gitBlob": blob}
            require(set(entries) == set(expected) | set(CONTROLLER_ADDITIONS), "CONTROLLER_COMPLETE_PATHS")
            for name, row in expected.items():
                require(entries[name] == {k: row[k] for k in ("mode", "gitBlob")}, "CONTROLLER_INHERITED_SOURCE")
            controller_expected = dict(expected)
            for name in CONTROLLER_ADDITIONS:
                budget.check()
                path = controller / name
                before = path.lstat()
                require(stat.S_ISREG(before.st_mode) and not path.is_symlink() and
                        0 <= before.st_size <= 32 * 1024 * 1024, "CONTROLLER_FILE_BOUND")
                with path.open("rb") as stream:
                    require(file_identity(os.fstat(stream.fileno())) == file_identity(before), "CONTROLLER_OPEN_IDENTITY")
                    raw = stream.read(32 * 1024 * 1024 + 1)
                    require(file_identity(os.fstat(stream.fileno())) == file_identity(before), "CONTROLLER_READ_IDENTITY")
                require(len(raw) == before.st_size and file_identity(path.lstat()) == file_identity(before),
                        "CONTROLLER_STABLE_FILE")
                row = {"bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest(),
                       "gitBlob": hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw).hexdigest(),
                       "mode": "100755" if before.st_mode & 0o111 else "100644"}
                require(entries[name] == {k: row[k] for k in ("mode", "gitBlob")}, "CONTROLLER_ACTUAL_PUBLIC_BODY")
                controller_expected[name] = row
            require(git(prefix + "-status", ["status", "--porcelain=v1", "--untracked-files=all", "--ignored"], controller) == b"",
                    "CONTROLLER_NOT_CLEAN")
            actual = source_rows(controller, controller_expected, budget, SOURCE_COUNT + len(CONTROLLER_ADDITIONS))
            physical = helper.original(output / (prefix + "-physical-map.original.json"), actual)
            namespace = helper.original(output / (prefix + "-namespace.original.json"),
                                        clean_namespace(controller, controller_expected, budget))
            storage = helper.original(output / (prefix + "-git-storage.original.json"),
                                      git_storage(controller, budget))
            return {"source": controller_sha, "tree": trees[0], "files": len(actual),
                    "physicalMap": physical, "namespace": namespace, "gitStorage": storage}

        expected = None
        terminal_retained = False
        try:
            event = json.loads(Path(os.environ["GITHUB_EVENT_PATH"]).read_bytes())
            require(event.get("ref_type") == "branch" and
                    "refs/heads/" + event.get("ref", "") == CONTROLLER_REF, "CREATE_EVENT")
            raw_authority = read_pinned(here / "authority.json", AUTHORITY_SHA256, 1024 * 1024)
            authority = json.loads(raw_authority)
            require(authority["schema"] == "cherri-full-linux-python-qa-authority/1" and
                    authority["source"] == SOURCE_SHA and authority["tree"] == SOURCE_TREE and
                    authority["parents"] == SOURCE_PARENTS and authority["fileCount"] == SOURCE_COUNT and
                    authority["controllerRef"] == CONTROLLER_REF and authority["profile"] == PROFILE and
                    authority["ownQualificationStatus"] == "PASS" and
                    type(authority["ownQualification"]) is dict and
                    type(authority["sourcePublication"]) is dict, "CURRENT_SOURCE_AUTHORITY")
            for role in ("sourcePublication", "ownQualification"):
                pin = authority[role]
                require(type(pin.get("bytes")) is int and pin["bytes"] > 0 and
                        type(pin.get("sha256")) is str and re.fullmatch(r"[0-9a-f]{64}", pin["sha256"]),
                        "ORIGINAL_AUTHORITY_PIN")
            raw_map = read_pinned(here / "source-file-map.json", SOURCE_MAP_SHA256, 4 * 1024 * 1024)
            mapping = json.loads(raw_map)
            require(mapping["source"] == SOURCE_SHA and mapping["tree"] == SOURCE_TREE and mapping["fileCount"] == SOURCE_COUNT and
                    mapping["parents"] == SOURCE_PARENTS, "SOURCE_MAP_IDENTITY")
            expected = mapping["files"]
            helper.original(output / "authority.original.json", raw_authority)
            helper.original(output / "expected-source-map.original.json", raw_map)
            result["controllerBefore"] = verify_controller("before", expected)
            result["sourceBefore"] = verify_source("before", expected)
            helper.require_success(command("go-version", ["go", "version"]))
            venv = work / "venv"
            helper.require_success(command("create-venv", ["/usr/bin/python3", "-m", "venv", str(venv)],
                                           seconds=PROFILE["venvSeconds"]))
            python = venv / "bin/python3"
            helper.require_success(command("install-dependencies", [str(python), "-m", "pip", "install",
                "--disable-pip-version-check", "--no-input", "--no-cache-dir", "--retries", "0",
                "--timeout", "30", "-r", str(root / "tools/shortcuts-simulator-qa/requirements-test.txt")],
                seconds=PROFILE["installSeconds"]))
            helper.require_success(command("installed-dependencies", [str(python), "-m", "pip", "freeze",
                                                                    "--disable-pip-version-check"]))
            child_env["PATH"] = str(venv / "bin") + os.pathsep + child_env["PATH"]
            result["testInvocations"] = 1
            row = command("full-python-unittest", [str(python), *TEST_ARGS], seconds=PROFILE["testSeconds"])
            stderr = (output / "full-python-unittest.stderr.original").read_text(errors="replace")
            summaries = re.findall(r"(?m)^Ran (\d+) tests? in ([0-9.]+)s\s*$", stderr)
            require(len(summaries) == 1, "ONE_ACTUAL_UNITTEST_SUMMARY_REQUIRED")
            count, elapsed = summaries[0]
            result["testSummary"] = {"testsRun": int(count), "reportedSeconds": float(elapsed),
                "ok": bool(re.search(r"(?m)^OK(?: \([^\n]*\))?\s*$", stderr)),
                "failureSummary": re.findall(r"(?m)^FAILED \([^\n]*\)\s*$", stderr),
                "skipReasons": re.findall(r"(?m)^.*\.\.\. skipped ([^\n]*)$", stderr)}
            require(int(count) > 0, "EMPTY_DISCOVERY")
            helper.require_success(row)
            require(result["testSummary"]["ok"] and not result["testSummary"]["failureSummary"],
                    "UNITTEST_RESULT")
            result["status"] = "PASS_FULL_PYTHON_DISCOVERY_PENDING_SOURCE_CLOSE"
        except BaseException as error:
            result["status"] = "FAILED"
            result["error"] = {"type": type(error).__name__, "message": str(error)}
        finally:
            with budget.finalizing():
                result["closingErrors"] = []
                for role, observer in (("source", verify_source), ("controller", verify_controller)):
                    try:
                        if expected is not None:
                            result[role + "After"] = observer("after", expected)
                        require(result[role + "Before"] is not None and result[role + "After"] is not None,
                                role.upper() + "_CLOSURE_REQUIRED")
                        require(result[role + "Before"] == result[role + "After"], role.upper() + "_BEFORE_AFTER")
                    except BaseException as error:
                        result["status"] = "FAILED"
                        result["closingErrors"].append({"role": role, "type": type(error).__name__, "message": str(error)})
                if result["status"] == "PASS_FULL_PYTHON_DISCOVERY_PENDING_SOURCE_CLOSE" and not result["closingErrors"]:
                    result["status"] = "PASS_FULL_LINUX_PYTHON_DISCOVERY"
                try:
                    terminal_retained = retain_terminal(output, result, helper, budget)
                except BaseException as error:
                    result["status"] = "FAILED"
                    result["terminalError"] = {"type": type(error).__name__, "message": str(error)}
                with budget.defer():
                    if not terminal_retained or budget.cancel_signal is not None or budget.alarm_fired or time.monotonic() >= budget.deadline:
                        accepted = output / "result.original.json"
                        if accepted.exists():
                            accepted.rename(output / "result.final-observation-unaccepted.original.json")
                        result["status"] = "FAILED"
        print(json.dumps({"status": result["status"], "source": SOURCE_SHA,
                          "testSummary": result["testSummary"], "evidence": str(output)}, sort_keys=True))
        return 0 if terminal_retained and result["status"] == "PASS_FULL_LINUX_PYTHON_DISCOVERY" else 1


if __name__ == "__main__":
    sys.exit(main())
