"""Publish one exact original C2 commit; no generator, test, or replacement commit."""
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
SOURCE = '01c7fb00d3e1f37632df16ef45e204bd437edba8'
SOURCE_TREE = 'b15a5fd56f84c1b4df485073b3b480526f4b5f87'
TARGET = '47b74f3aee053faaf7ca7b1af485326446206204'
TARGET_TREE = '16cdb69184a9d5bdb9768dc8bdb70d6e283a789d'
RAW_COMMIT_BYTES = 348
RAW_COMMIT_SHA256 = 'beb3b49fd25594e966c1e9f3efcf81e64810fcc5d5c184b96879d680366dab6b'
BUNDLE_BYTES = 1873
BUNDLE_SHA256 = 'fb3651d32d13aa57f852f51c5e1fff841edb93c2954c867da36846710e933e4d'
BUNDLE_REF = 'refs/heads/proof/cherri-p10r15-canonical-c1-original-147d443b-20261203'
TARGET_REF = 'refs/heads/proof/cherri-p10r15-canonical-c2-original-47b74f3a-20261203'
CONTROLLER_REF = 'refs/heads/probe/cherri-p10r15-c2-original-object-47b74f3a-20261203'
REPOSITORY = "davidpovarsky/cherri"
REMOTE = "https://github.com/davidpovarsky/cherri.git"
WORKFLOW = ".github/workflows/p10r15-c2-original-object-publish.yml"
CONTROLLER_PATHS = (
    WORKFLOW,
    "tools/ci/c2_original_publish/publish.py",
    "tools/ci/c2_original_publish/owned_source_process.py",
    "tools/ci/c2_original_publish/canonical-c2.original.bundle",
)
PRODUCTS = {'docs/apple-runtime/p10/apple-discovered-not-supported.md': {'bytes': 13618, 'sha256': '14b290d53bf5ef54a6d5269d7a5508a42498da4a24c2e8c2afd6bc93740f13f4', 'mode': '100644', 'blob': '1d959814c2f29acbfe0418fc62ce5acaa432f67f'}, 'docs/apple-runtime/p10/baseline-state.json': {'bytes': 2845, 'sha256': 'aa728ee33f6e63723e0bcab710a54d06f5da3bcffc714b4111b39cf475470d83', 'mode': '100644', 'blob': 'c6a36a7474615d876f09cbc2fad75554e71544a0'}, 'docs/apple-runtime/p10/catalog-supported-by-compiler.md': {'bytes': 101181, 'sha256': '270460af95f04c6c1e60c6a2ed18d9ea4d4a41c57bc035860d3efa66abc3b46e', 'mode': '100644', 'blob': 'e0bf9c6871fc827d4c06cc96f670606e69e79905'}, 'docs/apple-runtime/p10/p10-505-catalog-coverage-matrix.json': {'bytes': 1408778, 'sha256': '16d86a0fe17d8a46a216e648c7ff64ab0300518adf20fc99c03b458fc62d9d09', 'mode': '100644', 'blob': '334f677530c1aec07200db2879943c5cd60a50b4'}, 'docs/apple-runtime/p10/p10-apple-cherri-crosswalk.json': {'bytes': 14529, 'sha256': 'c422c1755cc1fea159bc967662d5b5504a182bbdbe433cc87b7711d57630a56f', 'mode': '100644', 'blob': '244d74358faa6b57f4c3e54f1165f6751f16f8dd'}, 'docs/apple-runtime/p10/p10-pack-15-go-only-audit.json': {'bytes': 23458, 'sha256': '9c7e510fd2a17b0087522ae0f9847b9d5348c3fecfd06998621e30c9ff910b4e', 'mode': '100644', 'blob': '4be1747b6540b92ea76b95598de3394b9e870ffe'}, 'docs/apple-runtime/p10/pure-pack-portability.md': {'bytes': 3723, 'sha256': 'ede8b511c805ddd95c921bd5290e9fce7bb8cb5ae3aa27a3cb309dcf3d8dc18d', 'mode': '100644', 'blob': '39cafd471745027d13b427d89f219983352cec5f'}}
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
    output = temporary/("cherri-c2-original-publish-"+env["GITHUB_RUN_ID"]+"-1")/"evidence"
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
        "schema": "cherri-c2-original-object-publication-artifacts/1", **authority,
        "files": rows, "totalBytes": total, "tokensOrGitConfigurationRetained": False})
    owned.original(owner.out/"artifact-summary.original.json", {
        "schema": "cherri-c2-original-object-publication-summary/1", **authority,
        "status": report["status"], "result": result_pin, "manifest": manifest_pin,
        "goExecuted": False, "nativeAcceptance": False, "formalAcceptance": False})
    owner.budget.check()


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
        result_pin = None
        owned.original(out/"event.original.json", ctx["eventRaw"])
        owned.original(out/"publisher.original.py", owner.read(P/"publish.py"))
        owned.original(out/"helper.original.py", helper_bytes)
        owned.original(out/"workflow.original.yml", owner.read(ctx["controller"]/WORKFLOW))
        owned.original(out/"invocation.original.json", {
            "schema": "cherri-c2-original-object-publication-invocation/1",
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
                    len(before_controller["trackedPhysicalInputs"]) == 8632, "EXACT_CLEAN_CONTROLLER")
            require(owner.git("rev-list", "--parents", "-n", "1", "HEAD").decode().strip().split() ==
                    [ctx["controllerSha"], SOURCE], "SOLE_SOURCE_PARENT_CONTROLLER")
            require(sorted(owner.git("diff", "--name-status", "--no-renames", SOURCE, "HEAD").decode().splitlines()) ==
                    sorted("A\t"+name for name in CONTROLLER_PATHS), "ONLY_FOUR_ADDITIVE_CONTROLLER_PATHS")
            owner.worktree = ctx["producer"]
            before_source = owner.snapshot()
            owned.original(out/"source-before.original.json", before_source)
            require((before_source["head"], before_source["tree"], before_source["branch"], before_source["status"]) ==
                    (SOURCE, SOURCE_TREE, "", "") and len(before_source["trackedPhysicalInputs"]) == 8628,
                    "EXACT_UNCHANGED_DETACHED_SOURCE")
            require(all(before_controller["trackedPhysicalInputs"].get(name) == row
                        for name, row in before_source["trackedPhysicalInputs"].items()), "CONTROLLER_BASE_SOURCE_EXACT")
            bundle_path = P/"canonical-c2.original.bundle"
            bundle = owner.read(bundle_path)
            require(len(bundle) == BUNDLE_BYTES and sha(bundle) == BUNDLE_SHA256, "EXACT_ORIGINAL_C2_BUNDLE")
            owned.original(out/"bundle.original.bundle", bundle)
            header = bundle.split(bytes([10, 10]), 1)[0].decode()
            require([line[1:].split(" ", 1)[0] for line in header.splitlines() if line.startswith("-")] ==
                    [SOURCE], "ONE_EXACT_BUNDLE_PREREQUISITE")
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
                    ["parent "+SOURCE], "EXACT_ORIGINAL_TREE_AND_SOLE_PARENT")
            require(sorted(owner.git("diff-tree", "--no-commit-id", "--name-status", "--no-renames",
                                     "-r", SOURCE, TARGET).decode().splitlines()) ==
                    sorted("M\t"+name for name in PRODUCTS), "ONLY_SEVEN_ORIGINAL_PRODUCT_CHANGES")
            target_rows = tree_rows(owner.git("ls-tree", "-rz", "--full-tree", TARGET))
            require(set(target_rows) == set(before_source["trackedPhysicalInputs"]), "FULL8628_TARGET_INVENTORY")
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
            before_ref = owner.git("ls-remote", "--heads", REMOTE, TARGET_REF)
            owned.original(out/"target-ref-before.original.txt", before_ref)
            require(before_ref == b"", "TARGET_REF_MUST_BE_ABSENT")
            push_attempted = True
            owner.command("publish-original", [
                "push", "--porcelain", "--no-follow-tags",
                "--force-with-lease="+TARGET_REF+":", REMOTE, TARGET+":"+TARGET_REF],
                seconds=PUSH_SECONDS)
            push_passed = True
        except BaseException as error:
            failures.append({"stage": "publication", "type": type(error).__name__, "message": str(error)})
        finally:
            with budget.finalizing():
                try:
                    owner.worktree = ctx["producer"]
                    after_source = owner.snapshot(finalizing=True)
                    owned.original(out/"source-after.original.json", after_source)
                    require(before_source is not None and after_source == before_source,
                            "ALL8628_SOURCE_FILES_AND_HEAD_UNCHANGED")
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
                        after_ref = owner.git("ls-remote", "--heads", REMOTE, TARGET_REF, finalizing=True)
                        owned.original(out/"target-ref-after.original.txt", after_ref)
                        require(after_ref.decode().strip().split() == [TARGET, TARGET_REF],
                                "EXACT_PUBLISHED_ORIGINAL_REF_READBACK")
                    except BaseException as error:
                        failures.append({"stage": "ref-readback", "type": type(error).__name__, "message": str(error)})
                if budget.cancel_signal is not None or time.monotonic() >= budget.deadline:
                    failures.append({"stage": "owner", "type": "CANCELLED_OR_DEADLINE",
                                     "signal": budget.cancel_signal})
                passed = not failures and push_attempted and push_passed and before_ref == b"" and after_ref is not None
                report = {
                    "schema": "cherri-c2-original-object-publication/1", "status": "PASS" if passed else "FAIL",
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
