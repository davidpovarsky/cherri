"""Publish unchanged public S2 once through the exact nonforce source-create-only protocol."""
from pathlib import Path
import hashlib
import importlib.util
import json
import os
import platform
import re
import stat
import sys
import time

P = Path(__file__).resolve().parent
HELPER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
SOURCE = "51160261e2845cea7448ad96ff07839ae6b126f8"
SOURCE_TREE = "89577dac240490f94520b14b9e97387251d70aae"
SOURCE_PARENT = "03a2bad1ce570974067539311d16b2d815ddc98c"
TARGET = "51160261e2845cea7448ad96ff07839ae6b126f8"
TARGET_TREE = "89577dac240490f94520b14b9e97387251d70aae"
RAW_COMMIT_BYTES = 348
RAW_COMMIT_SHA256 = "e131a3b855ed3bf88b1daf5232a5bb05a10c62ce5d0b12e3b340b6f8255bdae5"
BUNDLE_BYTES = 2027
BUNDLE_SHA256 = "53479baae87c447297c219e74bb84f96b19a9b78d2af8ade8e6723343c2abada"
BUNDLE_REF = "refs/heads/proof/cherri-p10r15-canonical-c1-original-03a2bad-20261202"
TARGET_REF = "refs/heads/proof/cherri-p10r15-final-compiler-s2-20261202"
CONTROLLER_REF = "refs/heads/probe/cherri-p10r15-final-compiler-source-20261202"
REPOSITORY = "davidpovarsky/cherri"
REMOTE = "https://github.com/davidpovarsky/cherri.git"
WORKFLOW = ".github/workflows/p10r15-final-compiler-source-publish.yml"
CONTROLLER_PATHS = (
    WORKFLOW,
    "tools/ci/final_compiler_source_publish/publish.py",
    "tools/ci/final_compiler_source_publish/owned_source_process.py",
    "tools/ci/final_compiler_source_publish/canonical-c2.original.bundle",
)
PRODUCTS = {
    "docs/apple-runtime/p10/apple-discovered-not-supported.md": {
        "bytes": 13618,
        "sha256": "cc141645fe34e149ef2fd0c156570a6a5b9bbe9b2387c0a118691bcb09a26cc6",
        "blob": "ffa7a4a9632ce66af94911e8f1e1ef9a5b15a8d2",
        "mode": "100644"
    },
    "docs/apple-runtime/p10/baseline-state.json": {
        "bytes": 2845,
        "sha256": "2edc407bc2cc41f92fa365421452bbcb3abceba19ba9de05badb69e4a616e333",
        "blob": "d1458cef6730133740260f6a83b20f8310cbd7d7",
        "mode": "100644"
    },
    "docs/apple-runtime/p10/catalog-supported-by-compiler.md": {
        "bytes": 101181,
        "sha256": "3dffe9f8b116b437edf9689827a8e37baeb01afa623f53877260393768786c25",
        "blob": "d0abd6519d77f7524ca3f084ad88b71f8274867f",
        "mode": "100644"
    },
    "docs/apple-runtime/p10/p10-505-catalog-coverage-matrix.json": {
        "bytes": 1408778,
        "sha256": "ca90d44657fd1d4a8cde2b6df8b4080f0b20cc8909d0cef74d5612937cafd991",
        "blob": "d69b71ed3b491ddd6d8e29b170e77278e926f59b",
        "mode": "100644"
    },
    "docs/apple-runtime/p10/p10-apple-cherri-crosswalk.json": {
        "bytes": 14529,
        "sha256": "6004a7458f278663353889bbf7bfe8361288daa2c16a698fc02ba9f1f1b53f74",
        "blob": "c21a109b0eb94ef759436c963b69c803a0f8c81f",
        "mode": "100644"
    },
    "docs/apple-runtime/p10/p10-pack-15-go-only-audit.json": {
        "bytes": 23458,
        "sha256": "8ea415aebdf8c69fe5ed5323c45eaf04cf4b934a7b84326948649791b9408443",
        "blob": "2941e2e633245e2fb09763c8982dc29d7baa014f",
        "mode": "100644"
    },
    "docs/apple-runtime/p10/pure-pack-portability.md": {
        "bytes": 3723,
        "sha256": "474699fe4503ab31656a6628eb086581e5e3a07774aee9c9663919a437481898",
        "blob": "fac1ca7b15cb9c5dfa0dbcc6f2e0775c279aabab",
        "mode": "100644"
    }
}
WHOLE_SECONDS = 360
METADATA_SECONDS = 15
PUSH_SECONDS = 90
CLEANUP_SECONDS = 8
CLOSING_RESERVE_SECONDS = 30
MAX_FILE_BYTES = 64 * 1024 * 1024
MAX_ARTIFACT_BYTES = 256 * 1024 * 1024
MAX_ARTIFACT_MEMBERS = 2048

helper_path = P/"owned_source_process.py"
helper_bytes = helper_path.read_bytes()
if len(helper_bytes) != 13465 or hashlib.sha256(helper_bytes).hexdigest() != HELPER_SHA256:
    raise SystemExit("EXACT_ORIGINAL_PROCESS_HELPER_REQUIRED")
spec = importlib.util.spec_from_file_location("c2_original_publication_owned_process", helper_path)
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


class PublisherOwner:
    def __init__(self, worktree, output, budget):
        self.worktree, self.out, self.budget = worktree, output, budget
        self.commands = output/"commands"
        self.commands.mkdir(mode=0o700)
        self.rows = []
        self.counter = 0
        # Retain neither environment values nor Git configuration. Managed
        # checkout credentials remain available to Git through its normal
        # HOME/XDG/config location; trace and token environment is not forwarded.
        allowed = ("PATH", "HOME", "USER", "LOGNAME", "LANG", "LC_ALL",
                   "TMPDIR", "XDG_CONFIG_HOME", "GIT_CONFIG_GLOBAL")
        self.env = {key: os.environ[key] for key in allowed if key in os.environ}
        self.env.update(GIT_TERMINAL_PROMPT="0", GIT_ASKPASS="/bin/false",
                        GIT_CONFIG_NOSYSTEM="1", LC_ALL="C", TZ="UTC")
        self.git_base = ["/usr/bin/git", "--no-replace-objects",
                         "-c", "gc.auto=0", "-c", "maintenance.auto=false",
                         "-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false",
                         "-c", "push.followTags=false", "-c", "http.followRedirects=false",
                         # Nonpersistent destination pin: the ordinary origin fetch URL
                         # remains untouched; push porcelain uses the contract URL.
                         "-c", "remote.origin.pushurl="+REMOTE]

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




def tree_rows(raw):
    result = {}
    for item in raw.split(bytes([0])):
        if not item:
            continue
        left, path = item.split(bytes([9]), 1)
        mode, kind, digest = left.decode().split()
        name = path.decode()
        require(kind == "blob" and mode in ("100644", "100755", "120000") and
                name not in result and not name.startswith("/") and
                all(part not in ("", ".", "..") for part in name.split("/")),
                "EXACT_SAFE_TREE_ENTRY")
        result[name] = {"mode": mode, "blob": digest}
    return result


def context(budget):
    budget.check()
    env = os.environ
    require(env.get("GITHUB_ACTIONS") == "true" and
            env.get("GITHUB_REPOSITORY") == REPOSITORY and
            env.get("GITHUB_EVENT_NAME") == "create" and
            env.get("GITHUB_REF") == CONTROLLER_REF and
            env.get("GITHUB_RUN_ATTEMPT") == "1" and
            re.fullmatch(r"[1-9][0-9]{0,19}", env.get("GITHUB_RUN_ID", "")) is not None and
            re.fullmatch(r"[a-f0-9]{40}", env.get("GITHUB_SHA", "")) is not None and
            env.get("GITHUB_WORKFLOW_SHA") == env["GITHUB_SHA"] and
            env.get("GITHUB_WORKFLOW_REF") == REPOSITORY+"/"+WORKFLOW+"@"+CONTROLLER_REF,
            "EXACT_PUBLICATION_CREATE_EVENT")
    require(platform.system() == "Linux" and os.getuid() != 0, "UNPRIVILEGED_LINUX_OWNER")
    event_path = Path(env["GITHUB_EVENT_PATH"])
    event_info = event_path.lstat()
    require(stat.S_ISREG(event_info.st_mode) and not event_path.is_symlink() and
            0 < event_info.st_size <= 1024 * 1024, "BOUNDED_CREATE_EVENT")
    event_raw = event_path.read_bytes()
    require(identity(event_info) == identity(event_path.lstat()), "STABLE_CREATE_EVENT")
    event = json.loads(event_raw)
    require(event.get("ref_type") == "branch" and
            event.get("ref") == CONTROLLER_REF.removeprefix("refs/heads/") and
            event.get("repository", {}).get("full_name") == REPOSITORY, "ACTUAL_BRANCH_EVENT")
    workspace, temporary = (Path(env[key]) for key in ("GITHUB_WORKSPACE", "RUNNER_TEMP"))
    for path in (workspace, temporary):
        require(path.is_absolute() and path.resolve(strict=True) == path and path.is_dir() and
                not path.is_symlink(), "REAL_RUNNER_ROOT")
    controller, producer = workspace/"controller", workspace/"producer"
    require(Path(__file__).resolve().parents[3] == controller and
            controller.resolve(strict=True) == controller and
            producer.resolve(strict=True) == producer and controller != producer,
            "DISTINCT_ORDINARY_CHECKOUTS")
    output = temporary/("cherri-final-compiler-source-publish-"+env["GITHUB_RUN_ID"]+"-1")/"evidence"
    require(not output.parent.exists(), "FRESH_PUBLICATION_OUTPUT")
    output.mkdir(parents=True, mode=0o700)
    return {"runId": env["GITHUB_RUN_ID"], "runAttempt": 1,
            "controllerSha": env["GITHUB_SHA"], "controller": controller,
            "producer": producer, "output": output, "eventRaw": event_raw,
            "workflowRef": env["GITHUB_WORKFLOW_REF"], "workflowSha": env["GITHUB_WORKFLOW_SHA"]}


def seal(owner, report, result_pin):
    owner.budget.check()
    rows, total = [], 0
    for path in sorted(owner.out.rglob("*")):
        owner.budget.check()
        info = path.lstat()
        if stat.S_ISDIR(info.st_mode):
            continue
        name = path.relative_to(owner.out).as_posix()
        require(".git" not in path.relative_to(owner.out).parts and
                name not in ("artifact-manifest.original.json", "artifact-summary.original.json") and
                stat.S_ISREG(info.st_mode) and not path.is_symlink() and
                len(rows) < MAX_ARTIFACT_MEMBERS and info.st_size <= MAX_FILE_BYTES and
                total + info.st_size <= MAX_ARTIFACT_BYTES, "SAFE_CLOSED_PUBLICATION_ARTIFACT")
        raw = owner.read(path)
        rows.append({"path": name, "bytes": len(raw), "sha256": sha(raw)})
        total += len(raw)
    authority = {key: report[key] for key in ("runId", "runAttempt", "controllerSha",
                                             "source", "sourceTree", "target", "targetTree", "targetRef")}
    manifest_pin = owned.original(owner.out/"artifact-manifest.original.json", {
        "schema": "cherri-final-compiler-source-publication-artifacts/1", **authority,
        "files": rows, "totalBytes": total, "tokensOrGitConfigurationRetained": False})
    owned.original(owner.out/"artifact-summary.original.json", {
        "schema": "cherri-final-compiler-source-publication-summary/1", **authority,
        "status": report["status"], "result": result_pin, "manifest": manifest_pin,
        "goExecuted": False, "nativeAcceptance": False, "formalAcceptance": False})
    owner.budget.check()


def publication_step(owner, row, stdout):
    """Retain actual original command and full streams without changing argv."""
    stderr = owner.read(owner.commands/(row["name"]+".stderr.original"))
    return {"command": list(row["argv"]), "exitCode": row["exitCode"],
            "stdout": stdout.decode("utf-8"), "stderr": stderr.decode("utf-8"),
            "startedAt": row["startedAt"], "finishedAt": row["finishedAt"],
            "originalProcess": row}


def main():
    os.umask(0o077)
    with owned.WholeBudget(WHOLE_SECONDS, cleanup_seconds=CLEANUP_SECONDS,
                           final_reserve=CLOSING_RESERVE_SECONDS) as budget:
        ctx = context(budget)
        out = ctx["output"]
        owner = PublisherOwner(ctx["producer"], out, budget)
        failures = []
        before_source = before_controller = after_source = after_controller = None
        before_ref = after_ref = None
        push_attempted = push_passed = False
        publication_steps = []
        result_pin = None
        owned.original(out/"event.original.json", ctx["eventRaw"])
        owned.original(out/"publisher.original.py", owner.read(P/"publish.py"))
        owned.original(out/"helper.original.py", helper_bytes)
        owned.original(out/"workflow.original.yml", owner.read(ctx["controller"]/WORKFLOW))
        owned.original(out/"invocation.original.json", {
            "schema": "cherri-final-compiler-source-publication-invocation/1",
            "runId": ctx["runId"], "runAttempt": 1, "controllerSha": ctx["controllerSha"],
            "source": SOURCE, "sourceTree": SOURCE_TREE, "target": TARGET,
            "targetTree": TARGET_TREE, "targetRef": TARGET_REF,
            "workflowRef": ctx["workflowRef"], "workflowSha": ctx["workflowSha"],
            "uid": os.getuid(), "gid": os.getgid(), "publisherSHA256": sha(owner.read(P/"publish.py")),
            "helperSHA256": HELPER_SHA256, "wholeSeconds": WHOLE_SECONDS,
            "metadataSeconds": METADATA_SECONDS, "pushSeconds": PUSH_SECONDS,
            "cleanupSeconds": CLEANUP_SECONDS, "closingReserveSeconds": CLOSING_RESERVE_SECONDS,
            "managedCheckoutCredentialRetainedOnlyByCheckout": True,
            "environmentOrGitConfigurationArchived": False})
        try:
            owner.worktree = ctx["controller"]
            before_controller = owner.snapshot()
            owned.original(out/"controller-before.original.json", before_controller)
            require(before_controller["head"] == ctx["controllerSha"] and
                    before_controller["head"] != SOURCE and before_controller["status"] == "" and
                    len(before_controller["trackedPhysicalInputs"]) == 8604, "EXACT_CLEAN_CONTROLLER")
            require(owner.git("rev-list", "--parents", "-n", "1", "HEAD").decode().strip().split() ==
                    [ctx["controllerSha"], SOURCE], "SOLE_SOURCE_PARENT_CONTROLLER")
            require(sorted(owner.git("diff", "--name-status", "--no-renames", SOURCE, "HEAD").decode().splitlines()) ==
                    sorted("A\t"+name for name in CONTROLLER_PATHS), "ONLY_FOUR_ADDITIVE_CONTROLLER_PATHS")
            owner.worktree = ctx["producer"]
            before_source = owner.snapshot()
            owned.original(out/"source-before.original.json", before_source)
            require((before_source["head"], before_source["tree"], before_source["branch"], before_source["status"]) ==
                    (SOURCE, SOURCE_TREE, "", "") and len(before_source["trackedPhysicalInputs"]) == 8600,
                    "EXACT_UNCHANGED_DETACHED_SOURCE")
            require(all(before_controller["trackedPhysicalInputs"].get(name) == row
                        for name, row in before_source["trackedPhysicalInputs"].items()), "CONTROLLER_BASE_SOURCE_EXACT")
            require(owner.git("remote", "get-url", "origin").decode().strip() in
                    (REMOTE, REMOTE.removesuffix(".git")), "EXACT_CANONICAL_SOURCE_ORIGIN")
            require(owner.git("remote", "get-url", "--push", "--all", "origin").decode() ==
                    REMOTE+"\n", "EXACT_SOLE_NONPERSISTENT_PUSH_DESTINATION")
            bundle_path = P/"canonical-c2.original.bundle"
            bundle = owner.read(bundle_path)
            require(len(bundle) == BUNDLE_BYTES and sha(bundle) == BUNDLE_SHA256, "EXACT_ORIGINAL_C2_BUNDLE")
            owned.original(out/"bundle.original.bundle", bundle)
            header = bundle.split(bytes([10, 10]), 1)[0].decode()
            require([line[1:].split(" ", 1)[0] for line in header.splitlines() if line.startswith("-")] ==
                    [SOURCE_PARENT], "ONE_EXACT_BUNDLE_PREREQUISITE")
            owner.git("bundle", "verify", str(bundle_path))
            require(owner.git("bundle", "list-heads", str(bundle_path)).decode().strip().split() ==
                    [TARGET, BUNDLE_REF], "ONE_EXACT_ORIGINAL_BUNDLE_HEAD")
            owner.git("fetch", "--no-tags", "--no-write-fetch-head", str(bundle_path), BUNDLE_REF)
            commit = owner.git("cat-file", "commit", TARGET)
            require(len(commit) == RAW_COMMIT_BYTES and sha(commit) == RAW_COMMIT_SHA256 and
                    hashlib.sha1(b"commit "+str(len(commit)).encode()+bytes([0])+commit).hexdigest() == TARGET,
                    "EXACT_ORIGINAL_COMMIT_BYTES_AND_IDENTITY")
            owned.original(out/"target-commit.original.txt", commit)
            commit_lines = commit.split(bytes([10, 10]), 1)[0].splitlines()
            require([line.decode() for line in commit_lines if line.startswith(b"tree ")] ==
                    ["tree "+TARGET_TREE] and
                    [line.decode() for line in commit_lines if line.startswith(b"parent ")] ==
                    ["parent "+SOURCE_PARENT], "EXACT_ORIGINAL_TREE_AND_SOLE_PARENT")
            require(sorted(owner.git("diff-tree", "--no-commit-id", "--name-status", "--no-renames",
                                     "-r", SOURCE_PARENT, TARGET).decode().splitlines()) ==
                    sorted("M\t"+name for name in PRODUCTS), "ONLY_SEVEN_ORIGINAL_PRODUCT_CHANGES")
            target_rows = tree_rows(owner.git("ls-tree", "-rz", "--full-tree", TARGET))
            require(set(target_rows) == set(before_source["trackedPhysicalInputs"]), "FULL8600_TARGET_INVENTORY")
            for name, row in target_rows.items():
                old = before_source["trackedPhysicalInputs"][name]
                expected = PRODUCTS.get(name, old)
                require(row == {key: expected[key] for key in ("mode", "blob")}, "EXACT_TARGET_TREE_ROW")
            for name, expected in PRODUCTS.items():
                raw = owner.git("cat-file", "blob", expected["blob"])
                require(len(raw) == expected["bytes"] and sha(raw) == expected["sha256"] and
                        hashlib.sha1(b"blob "+str(len(raw)).encode()+bytes([0])+raw).hexdigest() == expected["blob"],
                        "EXACT_ACCEPTED_ORIGINAL_PRODUCT_BYTES")
            owned.original(out/"target-tree.original.json", target_rows)
            before_row, before_ref = owner.command("remote-before", [
                "ls-remote", "--heads", "origin", TARGET_REF])
            publication_steps.append(publication_step(owner, before_row, before_ref))
            owned.original(out/"target-ref-before.original.txt", before_ref)
            require(before_ref == b"", "TARGET_REF_MUST_BE_ABSENT")
            push_attempted = True
            push_row, push_stdout = owner.command("publish-source", [
                "push", "--porcelain", "origin", TARGET+":"+TARGET_REF],
                seconds=PUSH_SECONDS)
            push_passed = True
            publication_steps.append(publication_step(owner, push_row, push_stdout))
            require(("To "+REMOTE+"\n").encode() in push_stdout and
                    ("*\t"+TARGET+":"+TARGET_REF+"\t[new branch]\n").encode() in push_stdout,
                    "EXACT_NONFORCE_NEW_BRANCH_PORCELAIN")
        except BaseException as error:
            failures.append({"stage": "publication", "type": type(error).__name__, "message": str(error)})
        finally:
            with budget.finalizing():
                try:
                    owner.worktree = ctx["producer"]
                    after_source = owner.snapshot(finalizing=True)
                    owned.original(out/"source-after.original.json", after_source)
                    require(before_source is not None and after_source == before_source,
                            "ALL8600_SOURCE_FILES_AND_HEAD_UNCHANGED")
                    owner.worktree = ctx["controller"]
                    after_controller = owner.snapshot(finalizing=True)
                    owned.original(out/"controller-after.original.json", after_controller)
                    require(before_controller is not None and after_controller == before_controller,
                            "COMPLETE_CONTROLLER_UNCHANGED")
                except BaseException as error:
                    failures.append({"stage": "source-closure", "type": type(error).__name__, "message": str(error)})
                if push_attempted:
                    try:
                        owner.worktree = ctx["producer"]
                        after_row, after_ref = owner.command("remote-after", [
                            "ls-remote", "--heads", "origin", TARGET_REF], finalizing=True)
                        publication_steps.append(publication_step(owner, after_row, after_ref))
                        owned.original(out/"target-ref-after.original.txt", after_ref)
                        require(after_ref.decode().strip().split() == [TARGET, TARGET_REF],
                                "EXACT_PUBLISHED_ORIGINAL_REF_READBACK")
                    except BaseException as error:
                        failures.append({"stage": "ref-readback", "type": type(error).__name__, "message": str(error)})
                if budget.cancel_signal is not None or time.monotonic() >= budget.deadline:
                    failures.append({"stage": "owner", "type": "CANCELLED_OR_DEADLINE",
                                     "signal": budget.cancel_signal})
                passed = (not failures and push_attempted and push_passed and before_ref == b"" and
                          after_ref is not None and len(publication_steps) == 3)
                report = {
                    "schema": "cherri-final-compiler-source-publication/1", "status": "PASS" if passed else "FAIL",
                    "runId": ctx["runId"], "runAttempt": 1, "controllerSha": ctx["controllerSha"],
                    "source": SOURCE, "sourceTree": SOURCE_TREE, "target": TARGET,
                    "targetTree": TARGET_TREE, "targetRef": TARGET_REF,
                    "bundleSHA256": BUNDLE_SHA256, "originalCommitSHA256": RAW_COMMIT_SHA256,
                    "pushAttempted": push_attempted, "pushCommandPassed": push_passed,
                    "sourceUnchanged": before_source is not None and before_source == after_source,
                    "controllerUnchanged": before_controller is not None and before_controller == after_controller,
                    "processes": owner.rows, "wholeOwnerSeconds": WHOLE_SECONDS,
                    "elapsedSeconds": time.monotonic()-budget.started,
                    "metadataSeconds": METADATA_SECONDS, "pushSeconds": PUSH_SECONDS,
                    "cleanupSeconds": CLEANUP_SECONDS, "closingReserveSeconds": CLOSING_RESERVE_SECONDS,
                    "failures": failures, "sourceCommitCreated": False,
                    "goExecuted": False, "generatorExecuted": False, "nativeAcceptance": False,
                    "formalAcceptance": False, "credentialOrGitConfigurationRetained": False}
                with budget.defer():
                    publication_receipt = {
                        "schema": "source-create-only/1", "status": "PASS" if passed else "FAIL",
                        "sourceCommit": TARGET, "sourceTree": TARGET_TREE, "ref": TARGET_REF,
                        "sourceCleanAfter": (before_source is not None and before_source == after_source and
                                             after_source["head"] == TARGET and after_source["status"] == ""),
                        "startedAt": publication_steps[0]["startedAt"] if publication_steps else None,
                        "finishedAt": publication_steps[-1]["finishedAt"] if len(publication_steps) == 3 else None,
                        "steps": publication_steps,
                        "originalOwnerResult": "result.original.json",
                        "formalAcceptanceGranted": False}
                    report["sourceCreateOnlyReceipt"] = owned.original(
                        out/"source-create-only.original.json", publication_receipt)
                    owned.original(out/"branch-result.original.json", {
                        "runId": ctx["runId"], "runAttempt": 1, "controllerSha": ctx["controllerSha"],
                        "source": SOURCE, "target": TARGET, "targetRef": TARGET_REF,
                        "beforeAbsent": before_ref == b"" if before_ref is not None else None,
                        "pushAttempted": push_attempted, "pushCommandPassed": push_passed,
                        "after": None if after_ref is None else after_ref.decode(),
                        "retryExecuted": False, "otherRemoteRefRequested": False})
                    result_pin = owned.original(out/"result.original.json", report)
                seal(owner, report, result_pin)
        print(json.dumps({"result": str(out/"result.original.json"), **result_pin,
                          "status": report["status"], "target": TARGET, "targetRef": TARGET_REF}), flush=True)
        return 0 if report["status"] == "PASS" else 1


if __name__ == "__main__":
    raise SystemExit(main())
