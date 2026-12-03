"""NEW hosted ordinary physical-source qualifier after genuine original-object publication.

Uses the unchanged source/Git/tool/process primitives from the actual API-source
qualification. This successor performs only the original thirty qualification
commands. It never constructs or publishes source, invokes R23, Go, or generators.
Actual upstream publication/adoption pins remain separate source authorities.
"""
from pathlib import Path
import datetime
import hashlib
import importlib.util
import json
import os
import platform
import re
import shutil
import stat
import sys
import time

ENABLED = True
SOURCE_REVIEW_PIN = {'path': '/workspace/scratch/cherri-ci-K69af-20261202-resume/UI-R23-56-successor-preparation-01/api-source-alternate-01/hosted-original-source-qualification-proposal-01/root-independent-source-review-01/result.original.json', 'bytes': 2962, 'sha256': 'fa3bf81079340a3f8105356c6dca4c5568c6b8bf2e4945e094c088e08aeb9520'}
CFG = {'baseline': '76d722502e20db977e84a095444d0172442655b8', 'controllerRef': 'refs/heads/probe/cherri-p10r15-original-s1-qualification-88b35a7f-20261203', 'exactImportedSources': [{'bytes': 44298, 'gitBlob': '10e9f697e669d36c6a1b31a41225e4367987889e', 'mode': '100644', 'relative': 'tools/p10r3/run_release_gates.py', 'sha256': '9cba82f54ec4fa6715fb8fe7b38c3fa238f96fd45d8ba12d5eb1cedf112bacf3'}, {'bytes': 6068, 'gitBlob': '3563670bacb55b29f6afb29747ef8dd44376d18f', 'mode': '100644', 'relative': 'tools/p10r3/protected_ios.py', 'sha256': 'e1f6dbceddf6c55aeb0983c8d50155d621157c15776d89b98e02ae707f681b52'}, {'bytes': 76840, 'gitBlob': '74bb67963a69f7310f10a6adfc23d42f8054623f', 'mode': '100644', 'relative': 'tools/p10r3/generate_catalog_and_pack_ledgers.py', 'sha256': '37e9244a5506f4dd5300be8343a31d45c2a9a1d66b76be089253e488e21df043'}], 'expectedProtectedCounts': [{'baselineTestsRetained': 9, 'path': 'ios/CherriUITests/CherriEditorUITests.swift', 'reviewedTests': 13}, {'baselineTestsRetained': 0, 'path': 'ios/CherriApp/Views/CodeEditorView.swift', 'reviewedTests': 0}], 'fileCount': 8631, 'filesSHA256': '849e919083d61179ee6a7107d8340ab17c4854f2635812a04db92e4145af4a6a', 'parents': ['cb888e51148218da7ecf13d73d0c74aaefce69a7'], 'protectedPaths': ['ios/CherriUITests/CherriEditorUITests.swift', 'ios/CherriApp/Views/CodeEditorView.swift'], 'repository': 'davidpovarsky/cherri', 'review': {'bytes': 3657, 'sha256': '3376e5802b9e7b8d7e9c7acc4ac23335cb0796895178ae62f6622ff5f9a03270'}, 'reviewRelative': 'docs/apple-runtime/p10/r23-protected-ios-review.json', 'reviewedCommit': 'eb5f1841b1a8b69cce6608a37acacb1040264bf7', 'runnerRelative': 'tools/p10r3/run_release_gates.py', 'source': '88b35a7fa60dc73a6ba3182f75924f274dfa2a60', 'sourceRef': 'refs/heads/proof/cherri-p10r15-canonical-c1-original-cb888e51-20261203', 'tree': '183f18147c1b8bf33f3af78e898efb0c1fb0b72e'}
HELPER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
AUTHORITY_SHA256 = 'b0ff4d5f4da047dbb17643376758abe692726cba552f67e0516f1f679e8fdbde'
QUALIFICATION_SECONDS = 360
R23_WHOLE_SECONDS = 180
GATE_SECONDS = 120
METADATA_SECONDS = 15
FSCK_SECONDS = 120
CLEANUP_SECONDS = 8
CLOSING_SECONDS = 30
MAX_STREAM_BYTES = 8388608
MAX_PHASE_BYTES = 67108864
MAX_ARTIFACT_BYTES = 268435456
MAX_ARTIFACT_MEMBERS = 2048
INITIAL_QUALIFICATION_FREE = 5368709120
LIVE_FREE_FLOOR = 2147483648
CONTROLLER_FILES = (
    ".github/workflows/p10r15-original-source-qualification.yml",
    "tools/ci/original_source_qualification/qualify.py",
    "tools/ci/original_source_qualification/owned_source_process.py",
    "tools/ci/original_source_qualification/source-authority.original.json",
)

def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def stable_stat(st):
    return {"dev": st.st_dev, "ino": st.st_ino, "mode": stat.S_IMODE(st.st_mode),
            "uid": st.st_uid, "gid": st.st_gid, "nlink": st.st_nlink,
            "size": st.st_size, "mtimeNs": st.st_mtime_ns, "ctimeNs": st.st_ctime_ns}


def git_tree(raw):
    rows = {}
    for item in raw.split(b"\0"):
        if not item:
            continue
        header, name = item.split(b"\t", 1)
        mode, kind, blob = header.decode().split()
        rel = name.decode("utf-8")
        if kind != "blob" or mode not in ("100644", "100755") or rel in rows:
            raise ValueError("FULL_GIT_TREE_KIND_OR_DUPLICATE")
        rows[rel] = {"mode": mode, "gitBlob": blob}
    return rows


def gate_result(raw, cfg, historical, review):
    result = json.loads(raw)
    if not isinstance(result, dict):
        raise ValueError("R23_RESULT_OBJECT")
    without_hash = {k: v for k, v in result.items() if k != "outputSha256"}
    if result.get("outputSha256") != digest(json.dumps(without_hash, sort_keys=True).encode()):
        raise ValueError("R23_RESULT_ORIGINAL_HASH")
    if (result.get("id"), result.get("status"), result.get("exitCode")) != ("R23", "PASS", 0):
        raise ValueError("R23_ORIGINAL_RESULT_NOT_PASS")
    if result.get("reviewedCommit") != cfg["reviewedCommit"] or result.get("reviewSha256") != digest(review):
        raise ValueError("R23_REVIEW_IDENTITY")
    expected_historical = "FAIL" if historical.strip() else "PASS"
    if (result.get("historicalBaselineResult") != expected_historical or
            result.get("historicalDiffSha256") != digest(historical)):
        raise ValueError("R23_INDEPENDENT_HISTORICAL_DIFF")
    expected = cfg["expectedProtectedCounts"]
    rows = result.get("protectedFiles")
    if not isinstance(rows, list) or len(rows) != len(expected):
        raise ValueError("R23_EXACT_PROTECTED_ROWS")
    review_rows = json.loads(review)["files"]
    for actual, want, declared in zip(rows, expected, review_rows):
        if ({key: actual.get(key) for key in want} != want or
                actual.get("baselineBlob") != declared["baseline"]["blob"] or
                actual.get("reviewedBlob") != declared["reviewed"]["blob"]):
            raise ValueError("R23_PROTECTED_INVENTORY")
    observed = result.get("observations")
    if not isinstance(observed, list) or not observed or any(row.get("exitCode") != 0 for row in observed):
        raise ValueError("R23_NESTED_GIT_OBSERVATIONS")
    required = [
        ["git", "--no-replace-objects", "merge-base", "--is-ancestor", cfg["baseline"], cfg["reviewedCommit"]],
        ["git", "--no-replace-objects", "merge-base", "--is-ancestor", cfg["reviewedCommit"], "HEAD"],
    ]
    if any(sum(row.get("command") == command for row in observed) != 1 for command in required):
        raise ValueError("R23_ACTUAL_BASELINE_REVIEWED_HEAD_ANCESTRY")
    return result


def require(condition, code):
    if not condition:
        raise ValueError(code)


def exact_file(path, maximum=67108864):
    path = Path(path)
    before = path.lstat()
    require(stat.S_ISREG(before.st_mode) and not path.is_symlink() and
            0 <= before.st_size <= maximum, "BOUNDED_REGULAR_ORIGINAL:" + str(path))
    raw = path.read_bytes()
    require(stable_stat(before) == stable_stat(path.lstat()) and len(raw) == before.st_size,
            "INPUT_CHANGED_WHILE_READING:" + str(path))
    return raw


def pin_bytes(path, raw):
    return {"path": str(path), "bytes": len(raw), "sha256": digest(raw)}


def ordinary_directory(path):
    path = Path(path)
    require(path.is_absolute() and path.resolve(strict=True) == path and path.is_dir() and
            not path.is_symlink(), "REAL_ORDINARY_DIRECTORY:" + str(path))
    return path


def context():
    env = os.environ
    require(env.get("GITHUB_ACTIONS") == "true" and env.get("GITHUB_REPOSITORY") == CFG["repository"],
            "ACTUAL_GITHUB_REPOSITORY")
    require(env.get("GITHUB_EVENT_NAME") == "create" and env.get("GITHUB_REF") == CFG["controllerRef"] and
            env.get("GITHUB_RUN_ATTEMPT") == "1", "EXACT_CREATE_ATTEMPT")
    require(re.fullmatch(r"[0-9a-f]{40}", env.get("GITHUB_SHA", "")) is not None and
            re.fullmatch(r"[1-9][0-9]{0,19}", env.get("GITHUB_RUN_ID", "")) is not None,
            "ACTUAL_RUN_AND_CONTROLLER_IDENTITY")
    workflow_ref = CFG["repository"] + "/.github/workflows/p10r15-original-source-qualification.yml@" + CFG["controllerRef"]
    require(env.get("GITHUB_WORKFLOW_SHA") == env["GITHUB_SHA"] and
            env.get("GITHUB_WORKFLOW_REF") == workflow_ref, "EXACT_WORKFLOW_SOURCE")
    event = json.loads(exact_file(Path(env["GITHUB_EVENT_PATH"]), 1048576))
    require(event.get("ref_type") == "branch" and event.get("ref") == CFG["controllerRef"].removeprefix("refs/heads/") and
            event.get("repository", {}).get("full_name") == CFG["repository"], "ACTUAL_CREATE_EVENT")
    require(platform.system() == "Linux" and platform.machine() in ("aarch64", "arm64") and
            env.get("RUNNER_ARCH") == "ARM64" and os.getuid() != 0, "HOSTED_LINUX_ARM64_UNPRIVILEGED")
    workspace = ordinary_directory(Path(env["GITHUB_WORKSPACE"]))
    temporary = ordinary_directory(Path(env["RUNNER_TEMP"]))
    source = ordinary_directory(workspace / "producer")
    controller = ordinary_directory(workspace / "controller")
    require(Path(__file__).resolve().parents[3] == controller and source != controller,
            "SEPARATE_IMMUTABLE_SOURCE_AND_CONTROLLER")
    base = temporary / ("cherri-original-source-qualification-" + env["GITHUB_RUN_ID"] + "-1")
    return {"source": source, "controller": controller, "base": base, "evidence": base / "evidence",
            "runId": int(env["GITHUB_RUN_ID"]), "runAttempt": 1, "controllerSha": env["GITHUB_SHA"],
            "controllerRef": CFG["controllerRef"], "workflowRef": workflow_ref,
            "workflowSha": env["GITHUB_WORKFLOW_SHA"], "runnerUid": os.getuid(),
            "runnerGid": os.getgid(), "runnerImage": env.get("ImageOS", ""),
            "runnerImageVersion": env.get("ImageVersion", "")}


def files_fingerprint(rows):
    return digest(json.dumps(rows, sort_keys=True, separators=(",", ":")).encode())


def physical_snapshot(root, budget, monitor, include_git=False):
    root = ordinary_directory(root)
    files, metadata = {}, {}
    for current, directories, names in os.walk(root, followlinks=False):
        budget.check()
        current = Path(current)
        if not include_git and current == root:
            directories[:] = [name for name in directories if name != ".git"]
        directories.sort()
        names.sort()
        rel_directory = current.relative_to(root).as_posix()
        metadata[rel_directory] = stable_stat(current.lstat())
        for name in directories:
            require(stat.S_ISDIR((current / name).lstat().st_mode) and not (current / name).is_symlink(),
                    "NO_LINKED_SOURCE_DIRECTORY")
        for name in names:
            budget.check()
            path = current / name
            rel = path.relative_to(root).as_posix()
            before = path.lstat()
            require(stat.S_ISREG(before.st_mode) and not path.is_symlink(), "REGULAR_SOURCE_OR_GIT_FILE:" + rel)
            h = hashlib.sha256()
            g = hashlib.sha1(b"blob " + str(before.st_size).encode() + b"\0")
            count = 0
            with path.open("rb") as stream:
                while True:
                    budget.check()
                    chunk = stream.read(1048576)
                    if not chunk:
                        break
                    count += len(chunk)
                    h.update(chunk)
                    g.update(chunk)
            after = path.lstat()
            require(count == before.st_size and stable_stat(before) == stable_stat(after),
                    "SOURCE_CHANGED_WHILE_READING:" + rel)
            metadata[rel] = stable_stat(after)
            files[rel] = {"bytes": count, "sha256": h.hexdigest(), "gitBlob": g.hexdigest(),
                          "mode": "100755" if after.st_mode & 0o111 else "100644"}
            if len(files) % 128 == 0:
                monitor()
    return {"files": files, "metadata": metadata}


def tool_snapshot():
    result = {}
    for name in ("/usr/bin/python3", "/usr/bin/git"):
        selected = Path(name)
        resolved = selected.resolve(strict=True)
        before = resolved.stat()
        raw = exact_file(resolved)
        require(before.st_uid == 0 and before.st_mode & 0o022 == 0 and before.st_mode & 0o111,
                "SYSTEM_EXECUTABLE_IDENTITY")
        result[name] = {"selected": name, "resolved": str(resolved), "bytes": len(raw),
                        "sha256": digest(raw), "stat": stable_stat(before)}
    require(Path(sys.executable).resolve() == Path(result["/usr/bin/python3"]["resolved"]),
            "ACTUAL_SYSTEM_PYTHON_INTERPRETER")
    return result


def load_helper():
    path = Path(__file__).with_name("owned_source_process.py")
    raw = exact_file(path)
    require(len(raw) == 13465 and digest(raw) == HELPER_SHA256, "EXACT_UNCHANGED_HELPER467")
    spec = importlib.util.spec_from_file_location("api_source_r23_owned_process", path)
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module
    spec.loader.exec_module(module)
    return module, raw


class PhaseOwner:
    def __init__(self, ctx, helper, budget, output):
        self.ctx, self.helper, self.budget, self.output = ctx, helper, budget, output
        self.groups = []
        self.sequence = 0
        self.gate_invocations = 0
        self.minimum_free = shutil.disk_usage(ctx["base"].parent).free
        self.env = {"PATH": "/usr/bin:/bin", "LANG": "C.UTF-8", "LC_ALL": "C.UTF-8", "TZ": "UTC",
                    "PYTHONDONTWRITEBYTECODE": "1", "PYTHONHASHSEED": "0",
                    "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": "/dev/null",
                    "GIT_OPTIONAL_LOCKS": "0", "GIT_NO_REPLACE_OBJECTS": "1",
                    "GIT_TERMINAL_PROMPT": "0"}

    def monitor(self):
        self.budget.check()
        free = shutil.disk_usage(self.ctx["base"].parent).free
        self.minimum_free = min(self.minimum_free, free)
        require(free >= LIVE_FREE_FLOOR, "LIVE_DISK_FLOOR")
        total = 0
        for path in self.output.rglob("*"):
            info = path.lstat()
            require(not path.is_symlink(), "NO_OUTPUT_SYMLINK")
            if stat.S_ISREG(info.st_mode):
                total += info.st_size
                require(info.st_size <= MAX_PHASE_BYTES, "INDIVIDUAL_OUTPUT_LIMIT")
                if path.name.endswith((".stdout.original", ".stderr.original")):
                    require(info.st_size <= MAX_STREAM_BYTES, "ORIGINAL_STREAM_LIMIT")
            else:
                require(stat.S_ISDIR(info.st_mode), "NO_SPECIAL_OUTPUT")
        require(total <= MAX_PHASE_BYTES, "PHASE_OUTPUT_LIMIT")

    def save(self, name, data):
        self.monitor()
        path = self.output / name
        result = self.helper.original(path, data)
        self.monitor()
        return {"path": str(path), **result}

    def command(self, label, argv, seconds=METADATA_SECONDS, cwd=None, allow_stderr=False):
        self.monitor()
        self.sequence += 1
        name = "%03d-%s" % (self.sequence, label)
        row = self.helper.run_owned([str(a) for a in argv], cwd=cwd or self.ctx["source"],
            env=self.env, output=self.output / "commands", name=name,
            budget=self.budget, seconds=seconds, monitor=self.monitor)
        self.groups.append(row)
        if label == "R23" and row.get("pid") is not None:
            self.gate_invocations += 1
        self.helper.require_success(row)
        require(row["stdout"].get("complete") and row["stderr"].get("complete") and
                row["cleanup"].get("parentReaped") and row["cleanup"].get("noLiveGroupMembers"),
                "COMPLETE_ORIGINAL_STREAMS_AND_CLOSED_GROUP")
        require(allow_stderr or row["stderr"]["bytes"] == 0, "UNEXPECTED_STDERR:" + label)
        path = self.output / "commands" / (name + ".stdout.original")
        return exact_file(path, MAX_STREAM_BYTES), pin_bytes(path, exact_file(path, MAX_STREAM_BYTES))

    def git(self, label, *args, seconds=METADATA_SECONDS, controller=False, allow_stderr=False):
        root = self.ctx["controller"] if controller else self.ctx["source"]
        return self.command(label, ["/usr/bin/git", "--no-replace-objects", "-C", str(root), *args],
                            seconds=seconds, cwd=root, allow_stderr=allow_stderr)

    def source_metadata(self, prefix):
        source = self.ctx["source"]
        gitdir = ordinary_directory(source / ".git")
        for forbidden in (gitdir / "objects/info/alternates", gitdir / "info/grafts", gitdir / "shallow"):
            require(not forbidden.exists(), "NO_ALTERNATES_GRAFTS_OR_SHALLOW")
        raw, raw_pin = self.git(prefix + "-raw-commit", "cat-file", "commit", "HEAD")
        require(hashlib.sha1(b"commit " + str(len(raw)).encode() + b"\0" + raw).hexdigest() == CFG["source"],
                "GENUINE_RAW_COMMIT_IDENTITY")
        headers = raw.split(b"\n\n", 1)[0].splitlines()
        require([s[5:].decode() for s in headers if s.startswith(b"tree ")] == [CFG["tree"]] and
                [s[7:].decode() for s in headers if s.startswith(b"parent ")] == CFG["parents"],
                "GENUINE_TREE_AND_ORDERED_PARENTS")
        listed, _ = self.git(prefix + "-tree", "ls-tree", "-r", "-z", "--full-tree", "HEAD")
        rows = git_tree(listed)
        require(len(rows) == CFG["fileCount"], "COMPLETE_SOURCE_TREE_COUNT")
        status, _ = self.git(prefix + "-status", "status", "--porcelain=v1", "-z",
                             "--untracked-files=all", "--ignored=matching")
        require(status == b"", "SOURCE_COMPLETELY_CLEAN")
        branch, _ = self.git(prefix + "-branch", "branch", "--show-current")
        require(branch == b"", "GENUINE_DETACHED_CHECKOUT")
        replaces, _ = self.git(prefix + "-replace", "replace", "-l")
        shallow, _ = self.git(prefix + "-shallow", "rev-parse", "--is-shallow-repository")
        require(replaces == b"" and shallow.strip() == b"false", "ORDINARY_COMPLETE_HISTORY")
        origin, _ = self.git(prefix + "-origin", "remote", "get-url", "origin")
        require(origin.decode().strip() in ("https://github.com/davidpovarsky/cherri",
                                            "https://github.com/davidpovarsky/cherri.git"),
                "CANONICAL_CREDENTIAL_FREE_ORIGIN")
        remote, _ = self.git(prefix + "-published-ref", "rev-parse", "--verify",
                             "refs/remotes/origin/" + CFG["sourceRef"].removeprefix("refs/heads/"))
        require(remote.strip().decode() == CFG["source"], "ACTUAL_CHECKOUT_PUBLISHED_REF")
        common, _ = self.git(prefix + "-common-dir", "rev-parse", "--git-common-dir")
        actual_common = Path(common.decode().strip())
        if not actual_common.is_absolute():
            actual_common = source / actual_common
        require(actual_common.resolve(strict=True) == gitdir, "ORDINARY_UNSHARED_GIT_STORAGE")
        return {"raw": raw, "rawPin": raw_pin, "rows": rows, "origin": origin.decode().strip()}

    def controller_snapshot(self, prefix):
        raw, _ = self.git(prefix + "-controller-raw", "cat-file", "commit", "HEAD", controller=True)
        headers = raw.split(b"\n\n", 1)[0].splitlines()
        require(hashlib.sha1(b"commit " + str(len(raw)).encode() + b"\0" + raw).hexdigest() ==
                self.ctx["controllerSha"] and
                [s[7:].decode() for s in headers if s.startswith(b"parent ")] == [CFG["source"]],
                "ACTUAL_SOLE_SOURCE_CONTROLLER_PARENT")
        status, _ = self.git(prefix + "-controller-status", "status", "--porcelain=v1",
                            "--untracked-files=all", controller=True)
        require(status == b"", "CLEAN_CONTROLLER")
        changes, _ = self.git(prefix + "-controller-diff", "diff", "--name-status", CFG["source"], "HEAD",
                             controller=True)
        require(sorted(changes.decode().splitlines()) == sorted("A\t" + s for s in CONTROLLER_FILES),
                "EXACT_FOUR_ADDITIVE_CONTROLLER_FILES")
        listed, _ = self.git(prefix + "-controller-files", "ls-tree", "-r", "-z", "--full-tree", "HEAD",
                            "--", *CONTROLLER_FILES, controller=True)
        expected = git_tree(listed)
        require(set(expected) == set(CONTROLLER_FILES), "COMPLETE_CONTROLLER_FILE_SET")
        files = {}
        for name, row in expected.items():
            path = self.ctx["controller"] / name
            body = exact_file(path)
            require(row["mode"] == "100644" and not path.stat().st_mode & 0o111 and
                    hashlib.sha1(b"blob " + str(len(body)).encode() + b"\0" + body).hexdigest() == row["gitBlob"],
                    "EXACT_CONTROLLER_PHYSICAL_BLOB")
            files[name] = {"bytes": len(body), "sha256": digest(body), **row}
        return {"sha": self.ctx["controllerSha"], "files": files}

    def close_groups(self):
        rows = []
        for row in self.groups:
            pid = row.get("pgid")
            observation = self.helper.group_observation(pid) if pid is not None else {"live": False}
            require(observation.get("live") is False and row.get("cleanup", {}).get("parentReaped") and
                    row.get("cleanup", {}).get("noLiveGroupMembers") and
                    row.get("stdout", {}).get("complete") and row.get("stderr", {}).get("complete"),
                    "FINAL_OWNED_GROUP_OR_STREAM_NOT_CLOSED")
            rows.append({"name": row["name"], "pid": row.get("pid"), "pgid": pid,
                         "parentReaped": row["cleanup"]["parentReaped"], "observation": observation})
        require(bool(rows), "NO_ORIGINAL_COMMAND_GROUPS")
        return rows


def verify_source_snapshot(observed, metadata):
    rows = observed["files"]
    require(len(rows) == CFG["fileCount"] and files_fingerprint(rows) == CFG["filesSHA256"],
            "ALL_EXPECTED_PHYSICAL_BYTES_MODES_SHA256")
    require({p: {"mode": r["mode"], "gitBlob": r["gitBlob"]} for p, r in rows.items()} == metadata["rows"],
            "ALL_PHYSICAL_ROWS_MATCH_ACTUAL_GIT_TREE")
    for declared in CFG["exactImportedSources"]:
        require(rows[declared["relative"]] == {k: declared[k] for k in ("bytes", "sha256", "gitBlob", "mode")},
                "EXACT_UNCHANGED_R23_PRODUCTION_SOURCE")


def qualification_input(ctx):
    path = ctx["evidence"] / "qualification/result.original.json"
    raw = exact_file(path)
    result = json.loads(raw)
    require(result.get("schema") == "cherri-api-source-hosted-ordinary-qualification/1" and
            result.get("status") == "PASS" and result.get("source") == CFG["source"] and
            result.get("tree") == CFG["tree"] and result.get("parents") == CFG["parents"] and
            result.get("fileCount") == CFG["fileCount"] and
            result.get("sourceRef") == CFG["sourceRef"] and
            result.get("controllerSha") == ctx["controllerSha"] and
            result.get("runId") == ctx["runId"] and result.get("runAttempt") == 1 and
            result.get("failures") == [], "ACTUAL_PRIOR_SAME_RUN_SOURCE_QUALIFICATION")
    for key in ("ordinaryGit", "completeHistory", "sourceUnchanged", "gitUnchanged",
                "controllerUnchanged", "toolsUnchanged", "allOwnedGroupsClosed"):
        require(result.get(key) is True, "QUALIFICATION_GUARD:" + key)
    for key, name in (("fullMap", "source-file-map.original.json"), ("rawCommit", "raw-commit.original.txt"),
                      ("sourceAfter", "source-after.original.json"), ("gitAfter", "git-after.original.json"),
                      ("toolsAfter", "tools-after.original.json"), ("controllerAfter", "controller-after.original.json")):
        selected = ctx["evidence"] / "qualification" / name
        body = exact_file(selected)
        require(result[key] == pin_bytes(selected, body), "ACTUAL_PRIOR_ORIGINAL_PIN:" + key)
    return result, pin_bytes(path, raw)


def run_phase(phase):
    phase_started = time.monotonic()
    require(phase == "qualification", "ONLY_ORDINARY_QUALIFICATION_PHASE")
    require(ENABLED and SOURCE_REVIEW_PIN is not None and
            isinstance(SOURCE_REVIEW_PIN.get("bytes"), int) and SOURCE_REVIEW_PIN["bytes"] > 0 and
            re.fullmatch(r"[0-9a-f]{64}", SOURCE_REVIEW_PIN.get("sha256", "")) is not None,
            "DISABLED_UNTIL_ACTUAL_REVIEW_LITERAL_BINDING")
    ctx = context()
    helper, helper_raw = load_helper()
    self_raw = exact_file(Path(__file__))
    authority_path = Path(__file__).with_name("source-authority.original.json")
    authority_raw = exact_file(authority_path)
    require(digest(authority_raw) == AUTHORITY_SHA256, "EXACT_AUTHENTICATED_ORIGINAL_OBJECT_AUTHORITY")
    authority = json.loads(authority_raw)
    require(authority["schema"] == "cherri-original-object-hosted-qualification-authority/1" and
            authority["kind"] == "NORMAL_ORIGINAL_OBJECT_PUBLICATION" and
            authority["source"] == CFG["source"] and authority["tree"] == CFG["tree"] and
            authority["parents"] == CFG["parents"] and authority["fileCount"] == CFG["fileCount"] and
            authority["sourceRef"] == CFG["sourceRef"] and authority["filesSHA256"] == CFG["filesSHA256"],
            "REAL_PUBLISHED_ORIGINAL_SOURCE_TUPLE")
    for role in ("originalAdoptionResult", "originalPublisherResult", "originalPublisherCustody", "publicSourceClosure"):
        original = authority[role]
        require(isinstance(original, dict) and isinstance(original.get("path"), str) and
                isinstance(original.get("bytes"), int) and original["bytes"] > 0 and
                re.fullmatch(r"[0-9a-f]{64}", original.get("sha256", "")) is not None,
                "ACTUAL_ORIGINAL_PUBLICATION_PIN:" + role)
    require(authority["upstreamPublicationAccepted"] is True and
            isinstance(authority["rawCommitOriginal"], dict) and
            isinstance(authority["rawCommitOriginal"].get("bytes"), int) and
            0 < authority["rawCommitOriginal"]["bytes"] <= MAX_STREAM_BYTES and
            re.fullmatch(r"[0-9a-f]{64}", authority["rawCommitOriginal"].get("sha256", "")) is not None,
            "REAL_NORMAL_PUBLICATION_AND_RAW_COMMIT_AUTHORITY")
    os.umask(0o077)
    total_seconds = QUALIFICATION_SECONDS if phase == "qualification" else R23_WHOLE_SECONDS
    if phase == "qualification":
        require(not ctx["base"].exists() and shutil.disk_usage(ctx["base"].parent).free >=
                INITIAL_QUALIFICATION_FREE, "FRESH_HOSTED_NAMESPACE_AND_ORIGINAL_5GIB_ADMISSION")
        ctx["base"].mkdir(mode=0o700)
        ctx["evidence"].mkdir(mode=0o700)
    else:
        ordinary_directory(ctx["base"])
        ordinary_directory(ctx["evidence"])
        require(shutil.disk_usage(ctx["base"].parent).free >= LIVE_FREE_FLOOR + MAX_PHASE_BYTES,
                "ORIGINAL_R23_SMALL_OUTPUT_ADMISSION")
    output = ctx["evidence"] / phase
    require(not output.exists(), "CREATE_ONLY_PHASE")
    output.mkdir(mode=0o700)
    (output / "commands").mkdir(mode=0o700)
    phase_deadline = phase_started + total_seconds
    remaining = phase_deadline - time.monotonic()
    require(remaining > CLEANUP_SECONDS + CLOSING_SECONDS, "NO_REMAINING_PHASE_BUDGET")
    budget = helper.WholeBudget(remaining, cleanup_seconds=CLEANUP_SECONDS, final_reserve=CLOSING_SECONDS)
    budget.started, budget.deadline, budget.seconds = phase_started, phase_deadline, total_seconds
    owner = PhaseOwner(ctx, helper, budget, output)
    failures = []
    before = before_git = before_tools = before_controller = None
    after = after_git = after_tools = after_controller = None
    gate = None
    result = {"schema": "cherri-original-object-hosted-ordinary-qualification/1",
              "status": "FAIL", "source": CFG["source"], "tree": CFG["tree"], "parents": CFG["parents"],
              "fileCount": CFG["fileCount"], "sourceRef": CFG["sourceRef"], "sourceRoot": str(ctx["source"]),
              "sourceRepository": CFG["repository"], "invocationCount": 1,
              "goExecuted": False, "generatorExecuted": False,
              **{k: ctx[k] for k in ("runId", "runAttempt", "controllerSha", "controllerRef",
                                    "workflowRef", "workflowSha", "runnerUid", "runnerGid",
                                    "runnerImage", "runnerImageVersion")},
              "sourceConstructedByThisOwner": False, "sourcePublishedByThisOwner": False,
              "sourcePublicationKind": authority["kind"],
              "upstreamOriginalPublisherResult": authority["originalPublisherResult"],
              "upstreamOriginalPublisherCustody": authority["originalPublisherCustody"],
              "upstreamPublicSourceClosure": authority["publicSourceClosure"],
              "full56Claim": False, "nativeClaim": False, "formalAcceptance": False,
              "sourceReview": SOURCE_REVIEW_PIN, "sourceAuthoritySHA256": AUTHORITY_SHA256}
    with budget:
        try:
            owner.save("owner.executed.original.py", self_raw)
            owner.save("owned_source_process.original.py", helper_raw)
            owner.save("source-authority.original.json", authority_raw)
            owner.save("configuration.original.json", CFG)
            before_tools = tool_snapshot()
            result["toolsBefore"] = owner.save("tools-before.original.json", before_tools)
            before_controller = owner.controller_snapshot("before")
            result["controllerBefore"] = owner.save("controller-before.original.json", before_controller)
            metadata = owner.source_metadata("before")
            require(len(metadata["raw"]) == authority["rawCommitOriginal"]["bytes"] and
                    digest(metadata["raw"]) == authority["rawCommitOriginal"]["sha256"],
                    "EXACT_UPSTREAM_ORIGINAL_RAW_COMMIT_BYTES")
            before = physical_snapshot(ctx["source"], budget, owner.monitor)
            before_git = physical_snapshot(ctx["source"] / ".git", budget, owner.monitor, include_git=True)
            verify_source_snapshot(before, metadata)
            result["sourceBefore"] = owner.save("source-before.original.json", before)
            result["gitBefore"] = owner.save("git-before.original.json", before_git)
            result["rawCommit"] = owner.save("raw-commit.original.txt", metadata["raw"])
            result["fullMap"] = owner.save("source-file-map.original.json",
                {"source": CFG["source"], "tree": CFG["tree"], "parents": CFG["parents"],
                 "fileCount": CFG["fileCount"], "files": before["files"]})
            if phase == "qualification":
                owner.git("full-history-fsck", "fsck", "--full", "--strict", "--no-reflogs",
                          seconds=FSCK_SECONDS, allow_stderr=True)
                count, _ = owner.git("history-count", "rev-list", "--count", "HEAD")
                require(re.fullmatch(rb"[1-9][0-9]*\n", count) is not None and int(count) > 1,
                        "ACTUAL_COMPLETE_HISTORY_COUNT")
                owner.git("reviewed-ancestor", "merge-base", "--is-ancestor", CFG["reviewedCommit"], "HEAD")
                owner.git("historical-ancestor", "merge-base", "--is-ancestor", CFG["baseline"], CFG["reviewedCommit"])
                result.update(ordinaryGit=True, completeHistory=True, historyCommitCount=int(count),
                              origin=metadata["origin"], sourceFilesSHA256=CFG["filesSHA256"])
            else:
                prior, prior_pin = qualification_input(ctx)
                result["qualificationOriginal"] = prior_pin
                prior_before = json.loads(exact_file(ctx["evidence"] / "qualification/source-after.original.json"))
                prior_git = json.loads(exact_file(ctx["evidence"] / "qualification/git-after.original.json"))
                require(before == prior_before and before_git == prior_git and
                        before_tools == json.loads(exact_file(ctx["evidence"] / "qualification/tools-after.original.json")) and
                        before_controller == json.loads(exact_file(ctx["evidence"] / "qualification/controller-after.original.json")),
                        "UNCHANGED_SAME_CHECKOUT_TOOLS_CONTROLLER_BETWEEN_QUALIFICATION_AND_R23")
                review = exact_file(ctx["source"] / CFG["reviewRelative"])
                require(len(review) == CFG["review"]["bytes"] and digest(review) == CFG["review"]["sha256"],
                        "EXACT_COMMITTED_CURRENT_R23_REVIEW")
                declared = json.loads(review)
                require(declared["baseline"] == CFG["baseline"] and declared["reviewedCommit"] == CFG["reviewedCommit"],
                        "FIXED_BASELINE_AND_REAL_REVIEWED_ANCESTOR")
                historical, historical_pin = owner.git("historical-baseline-diff", "diff",
                    CFG["baseline"] + "..HEAD", "--", *CFG["protectedPaths"])
                stdout, stdout_pin = owner.command("R23",
                    ["/usr/bin/python3", "-I", "-B", str(ctx["source"] / CFG["runnerRelative"]), "--gate", "R23"],
                    seconds=GATE_SECONDS)
                gate = gate_result(stdout, CFG, historical, review)
                result.update(gateResult=gate, gateStdoutOriginal=stdout_pin, historicalDiffOriginal=historical_pin,
                              reviewedCommit=CFG["reviewedCommit"], baseline=CFG["baseline"])
        except BaseException as error:
            failures.append({"phase": phase, "type": type(error).__name__, "message": str(error)})
        finally:
            with budget.finalizing():
                try:
                    if before is not None and before_git is not None:
                        closed_metadata = owner.source_metadata("after")
                        after = physical_snapshot(ctx["source"], budget, owner.monitor)
                        after_git = physical_snapshot(ctx["source"] / ".git", budget, owner.monitor, include_git=True)
                        verify_source_snapshot(after, closed_metadata)
                        require(closed_metadata["raw"] == metadata["raw"], "RAW_COMMIT_CHANGED")
                        result["sourceAfter"] = owner.save("source-after.original.json", after)
                        result["gitAfter"] = owner.save("git-after.original.json", after_git)
                        require(before == after and before_git == after_git, "SOURCE_OR_GIT_STORAGE_CHANGED")
                    after_controller = owner.controller_snapshot("after")
                    result["controllerAfter"] = owner.save("controller-after.original.json", after_controller)
                    after_tools = tool_snapshot()
                    result["toolsAfter"] = owner.save("tools-after.original.json", after_tools)
                    require(before_controller == after_controller and before_tools == after_tools,
                            "CONTROLLER_OR_TOOLS_CHANGED")
                    require(exact_file(Path(__file__)) == self_raw and
                            exact_file(authority_path) == authority_raw and
                            exact_file(Path(__file__).with_name("owned_source_process.py")) == helper_raw,
                            "EXECUTED_OWNER_OR_AUTHORITY_CHANGED")
                    result["groupClosure"] = owner.save("group-closure.original.json", owner.close_groups())
                    result["allOwnedGroupsClosed"] = True
                except BaseException as error:
                    failures.append({"phase": "closing", "type": type(error).__name__, "message": str(error)})
                result.update(groups=owner.groups, failures=failures, gateInvocations=owner.gate_invocations,
                              sourceUnchanged=before is not None and before == after,
                              gitUnchanged=before_git is not None and before_git == after_git,
                              sourceAndGitUnchanged=before is not None and before == after and
                                                    before_git is not None and before_git == after_git,
                              controllerUnchanged=before_controller is not None and before_controller == after_controller,
                              toolsUnchanged=before_tools is not None and before_tools == after_tools,
                              elapsedSeconds=time.monotonic() - budget.started, wholeOwnerSeconds=total_seconds,
                              minimumFreeBytes=owner.minimum_free,
                              completedUtc=datetime.datetime.now(datetime.timezone.utc).isoformat())
                result["snapshots"] = {role: {"before": result.get(role + "Before"),
                    "after": result.get(role + "After")} for role in ("source", "git", "controller", "tools")}
                with budget.defer():
                    # Retain the bounded original index even when monitoring has already
                    # rejected cancellation, capacity or the absolute phase deadline.
                    try:
                        require(len(owner.groups) <= (30 if phase == "qualification" else 28),
                                "FINITE_FIXED_PHASE_COMMAND_COUNT")
                        index_path = output / "process-index.original.json"
                        index_raw = (json.dumps(owner.groups, sort_keys=True, indent=2) + "\n").encode()
                        require(len(index_raw) <= 1048576, "BOUNDED_FINAL_PROCESS_INDEX")
                        result["processIndex"] = {"path": str(index_path),
                                                 **helper.original(index_path, index_raw)}
                    except BaseException as error:
                        failures.append({"phase": "process-index", "type": type(error).__name__,
                                         "message": str(error)})
                        result["processIndex"] = None
                    result["elapsedSeconds"] = time.monotonic() - phase_started
                    result["wholeDeadlineExceeded"] = time.monotonic() >= phase_deadline
                    result["cancelSignal"] = budget.cancel_signal
                    result["alarmFired"] = budget.alarm_fired
                    result["admittedRemainingSeconds"] = remaining
                    closed = (not failures and result.get("allOwnedGroupsClosed") is True and
                              result["sourceAndGitUnchanged"] and result["controllerUnchanged"] and
                              result["toolsUnchanged"] and not result["wholeDeadlineExceeded"] and
                              result["cancelSignal"] is None and not result["alarmFired"])
                    if closed and phase == "qualification" and result.get("completeHistory") and owner.gate_invocations == 0:
                        result["status"] = "PASS"
                    elif closed and phase == "r23" and gate is not None and owner.gate_invocations == 1:
                        result["status"] = "PASS_R23_SOURCE_PRESERVATION_ONLY"
                    helper.original(output / "result.original.json", result)
    print(json.dumps({"status": result["status"], "source": CFG["source"], "runId": ctx["runId"],
                      "phase": phase, "originalResult": str(output / "result.original.json"),
                      "gateInvocations": owner.gate_invocations, "failures": failures}), flush=True)
    return 0 if result["status"] in ("PASS", "PASS_R23_SOURCE_PRESERVATION_ONLY") else 1


def seal():
    ctx = context()
    helper, _ = load_helper()
    with helper.WholeBudget(60, cleanup_seconds=8, final_reserve=5) as budget:
        ordinary_directory(ctx["evidence"])
        rows, total = [], 0
        for path in sorted(ctx["evidence"].rglob("*")):
            budget.check()
            info = path.lstat()
            if stat.S_ISDIR(info.st_mode):
                continue
            rel = path.relative_to(ctx["evidence"]).as_posix()
            require(rel not in ("artifact-manifest.original.json", "artifact-summary.original.json") and
                    stat.S_ISREG(info.st_mode) and not path.is_symlink() and
                    ".git" not in path.relative_to(ctx["evidence"]).parts, "ORIGINAL_ARTIFACT_MEMBER")
            raw = exact_file(path, MAX_PHASE_BYTES)
            total += len(raw)
            require(len(rows) < MAX_ARTIFACT_MEMBERS and total <= MAX_ARTIFACT_BYTES,
                    "ORIGINAL_FINITE_ARTIFACT_LIMIT")
            rows.append({"path": rel, "bytes": len(raw), "sha256": digest(raw)})
        helper.original(ctx["evidence"] / "artifact-manifest.original.json",
            {"schema": "cherri-original-object-qualification-hosted-artifact/1", "source": CFG["source"],
             "controllerSha": ctx["controllerSha"], "runId": ctx["runId"], "runAttempt": 1,
             "files": rows, "totalBytes": total, "rawCredentialsOrGitConfigurationRetained": False})
        statuses = {}
        for phase in ("qualification",):
            path = ctx["evidence"] / phase / "result.original.json"
            statuses[phase] = {"status": "NOT_PRODUCED"} if not path.is_file() else {
                "status": json.loads(exact_file(path))["status"], **pin_bytes(path, exact_file(path))}
        helper.original(ctx["evidence"] / "artifact-summary.original.json",
            {"source": CFG["source"], "controllerSha": ctx["controllerSha"], "phases": statuses,
             "sourceConstructedByThisOwner": False, "sourcePublishedByThisOwner": False,
             "goExecuted": False, "generatorExecuted": False, "r23Executed": False,
             "full56Claim": False, "nativeClaim": False, "formalAcceptance": False})
    print(json.dumps({"artifactFiles": len(rows), "artifactBytes": total, "phases": statuses}), flush=True)
    return 0


if __name__ == "__main__":
    require(len(sys.argv) == 2 and sys.argv[1] in ("qualification", "--seal"), "EXACT_FIXED_PHASE")
    raise SystemExit(seal() if sys.argv[1] == "--seal" else run_phase(sys.argv[1]))

