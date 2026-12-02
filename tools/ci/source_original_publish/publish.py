"""Publish the exact preconstructed source merge and preserved original components; no generator or test."""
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
SOURCE = "726103a38d407c073e0924b0bf551be8802ab3c0"
SOURCE_TREE = "f521f36f77ae87049d54edd72054a43caa7ee609"
TARGET = "5c18a74c275c2b6f4d50b14d64d9a1ad70fb4e9d"
TARGET_TREE = "a170e824db292c1ea7a9805ee73c68cad7072687"
RAW_COMMIT_BYTES = 772
RAW_COMMIT_SHA256 = "740d6ee96a23d52b07655fd9ea8b14a85645950b9c7e78949819e06ec76f24d0"
BUNDLE_BYTES = 47365
BUNDLE_SHA256 = "3c11d8506fd3e2ab0af0631c26af18ec71933aa39e0ba128a0c9b7fe4e4f3a64"
BUNDLE_REF = "HEAD"
TARGET_REF = "refs/heads/proof/cherri-p10r15-repair-metadata-original-20261202"
CONTROLLER_REF = "refs/heads/probe/cherri-p10r15-repair-metadata-original-publish-20261202"
REPOSITORY = "davidpovarsky/cherri"
REMOTE = "https://github.com/davidpovarsky/cherri.git"
WORKFLOW = ".github/workflows/p10r15-repair-metadata-original-publish.yml"
CONTROLLER_PATHS = (
    WORKFLOW,
    "tools/ci/source_original_publish/publish.py",
    "tools/ci/source_original_publish/owned_source_process.py",
    "tools/ci/source_original_publish/repair-wave-metadata.original.bundle",
)
PRODUCTS = {
    "docs/apple-runtime/p10/r23-protected-ios-review.json": {
        "mode": "100644",
        "blob": "6f1b386261bcab02dfaef83247f1fd4ec39782ee",
        "bytes": 3301,
        "sha256": "5a1960988eae043ee4cafd7284ae441bc786aa4cf893e92723806db44dc2bb47"
    },
    "docs/apple-runtime/p10/r23-protected-ios-review.md": {
        "mode": "100644",
        "blob": "622d8c4e48d534e1490dee486caf89c227a7ec01",
        "bytes": 26430,
        "sha256": "e7d71645b37d989e8b99d334a8752d69a7af224b03a925d1092f8f8d03b27891"
    },
    "docs/fork-action-provenance.json": {
        "mode": "100644",
        "blob": "ca39baf14d5f18d5f2f22f40a46ee38801594c9e",
        "bytes": 352930,
        "sha256": "27fc9d9141fad98aef29e7688b4b3e892c8bf03c38d2192934d7b57842e3e2f9"
    },
    "ios/CherriApp/Preview/CherriPreviewPageState.swift": {
        "mode": "100644",
        "blob": "dd17d07cfc19ff8b545c026c948d4c74c7c71fed",
        "bytes": 4102,
        "sha256": "57ec92a64d36708f4bb99dd94c7f93488d48b82f3b40c6958ae81d811cbdda29"
    },
    "ios/CherriApp/Preview/ShortcutPreviewView.swift": {
        "mode": "100644",
        "blob": "6b6586eea6c434fc6c1cc2e791fa7cf42865246a",
        "bytes": 13973,
        "sha256": "6e3651f91a5b5da1e495047674788a8ae99467ea4fd80e63d664e6b51a3c78a5"
    },
    "ios/CherriTests/CherriPreviewPageStateTests.swift": {
        "mode": "100644",
        "blob": "231b0bdb5a40bd69a9ff5f81ceb3ebaba3f38ea2",
        "bytes": 14209,
        "sha256": "17c6581c9e90b1648e746f5860ba96d7d073024738ab1360c7caf631f8d9fb39"
    },
    "ios/CherriUITests/CherriEditorUITests.swift": {
        "mode": "100644",
        "blob": "949af67b323299ed9c4f7c1ef952a16b4d25b4d3",
        "bytes": 59492,
        "sha256": "2be445fa03b3561d912698e22f3e4ee7e8c53659f870c38173ab51aa22f1044a"
    },
    "ios/CherriUITests/CherriPreviewDocumentUITests.swift": {
        "mode": "100644",
        "blob": "100c9649ca126be4ee1c8f4ce99f4fb53afabec8",
        "bytes": 21177,
        "sha256": "42551c886bdbdf1010f8d1dd7aaff22dd44c6d64d2e6a1498ceb78e323158793"
    },
    "ios/CherriUITests/EditorStartupDeadline.swift": {
        "mode": "100644",
        "blob": "471eaa2736f3bccd6ee31873a2d8b26ea876b86b",
        "bytes": 15130,
        "sha256": "7dbbabf0f8991c9fe5014eeb7a542e6d48b7fc1151b671af485dc3de3af3edb3"
    },
    "ios/scripts/collect_ios_test_evidence.py": {
        "mode": "100644",
        "blob": "11f02021d1d11b60aa17c8360ae1e4e814c155d5",
        "bytes": 59632,
        "sha256": "4c5c864f8e4ab3e76a5868534383f40f0c724c9715916265ec75cfe166cbb56b"
    },
    "ios/scripts/e07_pane_observations.py": {
        "mode": "100644",
        "blob": "25b160d1e4cb94eb7c1f81ca0361ed6e559da44f",
        "bytes": 8847,
        "sha256": "7b09802e1de96c9d71847621489e34fca192a424faa095ec8e15c7da6736c23b"
    },
    "ios/scripts/test_collect_ios_test_evidence.py": {
        "mode": "100644",
        "blob": "c7f923efbd260f8cf639cea92f5bfea031c3039d",
        "bytes": 120372,
        "sha256": "8e9f4b174dfb84576c18045720fa780cef2a4c2b3fe322b2d4e77b7886488c2a"
    },
    "ios/scripts/verify_editor_startup.swift": {
        "mode": "100644",
        "blob": "2d3c52ff601f16a495839ed2d1c67b7c219f4663",
        "bytes": 43504,
        "sha256": "d54fd794666960ad0258f14e9afc7e64d2770572446b06262e96c0556f639e2e"
    },
    "scoped_blocks_legacy.go": {
        "mode": "100644",
        "blob": "c2cb354859d6182ecc7b89f155d01fdf1045fd82",
        "bytes": 30923,
        "sha256": "2f8d8138f2855238003eb021e6a457f314159f9f52e910b7034e52f21c8957fc"
    },
    "shortcutgen.go": {
        "mode": "100644",
        "blob": "1df1abba3a166811900131e6419b92fcb819b293",
        "bytes": 56245,
        "sha256": "2540100bb03eb66d375a7937e971d8bf1abc82f37bd50216bab8724523564e2a"
    }
}
EXPECTED_CHANGES = {
    "docs/apple-runtime/p10/r23-protected-ios-review.json": "M",
    "docs/apple-runtime/p10/r23-protected-ios-review.md": "M",
    "docs/fork-action-provenance.json": "M",
    "ios/CherriApp/Preview/CherriPreviewPageState.swift": "A",
    "ios/CherriApp/Preview/ShortcutPreviewView.swift": "M",
    "ios/CherriTests/CherriPreviewPageStateTests.swift": "A",
    "ios/CherriUITests/CherriEditorUITests.swift": "M",
    "ios/CherriUITests/CherriPreviewDocumentUITests.swift": "M",
    "ios/CherriUITests/EditorStartupDeadline.swift": "M",
    "ios/scripts/collect_ios_test_evidence.py": "M",
    "ios/scripts/e07_pane_observations.py": "M",
    "ios/scripts/test_collect_ios_test_evidence.py": "M",
    "ios/scripts/verify_editor_startup.swift": "M",
    "scoped_blocks_legacy.go": "M",
    "shortcutgen.go": "M"
}
TARGET_PARENTS = [
    "6efaecf00cfbe44687746bdb3d16f6e010e1bd82",
    "666e98b0380652e63ad69560ca7b4a04c2c9327b"
]
COMPONENT_COMMITS = [
    {
        "commit": "b7de089aa1fb257d9633b79b1c3ee00f9f0340af",
        "tree": "962fbfd7d84767a279351e70623ef4bed816235c",
        "parents": [
            "726103a38d407c073e0924b0bf551be8802ab3c0"
        ],
        "bytes": 700,
        "sha256": "2bf187100609cf2c25007cfcb9dbe0f366bba26c789b7f2793aa02ee2f7665fc"
    },
    {
        "commit": "d361a00733210e9a73bb0c832a8b7e79d3565aa2",
        "tree": "57d77660e3694938099daa114dffb1d296b0acf4",
        "parents": [
            "726103a38d407c073e0924b0bf551be8802ab3c0"
        ],
        "bytes": 527,
        "sha256": "e223711998ce107e3521401c5c3be6bd5607e215c33991127aa55413428b44d6"
    },
    {
        "commit": "f43b936ca718180362a85d6020cf053dbc39f98a",
        "tree": "73936bb0ad766366f7f7190958e97bd0e8f8c4e9",
        "parents": [
            "726103a38d407c073e0924b0bf551be8802ab3c0"
        ],
        "bytes": 835,
        "sha256": "08d3adc66ef20d63914840443351afae09ddb7ae8b7e8eb57fd1a5fc7969019d"
    },
    {
        "commit": "6efaecf00cfbe44687746bdb3d16f6e010e1bd82",
        "tree": "327051fdc5e7c153529f4bb78c29e309a389c30d",
        "parents": [
            "b7de089aa1fb257d9633b79b1c3ee00f9f0340af",
            "d361a00733210e9a73bb0c832a8b7e79d3565aa2",
            "f43b936ca718180362a85d6020cf053dbc39f98a"
        ],
        "bytes": 978,
        "sha256": "a40de8d64e30717b04cb0f248f03426ca40c2bcece53849c839762428a84b51f"
    },
    {
        "commit": "666e98b0380652e63ad69560ca7b4a04c2c9327b",
        "tree": "84cbe756322308a95d292bdc62709cfa41c2f577",
        "parents": [
            "f43b936ca718180362a85d6020cf053dbc39f98a"
        ],
        "bytes": 644,
        "sha256": "f60df153c04dd1a3460ec09929c85fc3297f4bf623b5c326b05dc6f8f53c296f"
    }
]
BUNDLE_PREREQUISITES = [
    "726103a38d407c073e0924b0bf551be8802ab3c0"
]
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
spec = importlib.util.spec_from_file_location("source_original_publication_owned_process", helper_path)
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
    output = temporary/("cherri-repair-metadata-original-publish-"+env["GITHUB_RUN_ID"]+"-1")/"evidence"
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
        "schema": "cherri-source-original-object-publication-artifacts/1", **authority,
        "files": rows, "totalBytes": total, "tokensOrGitConfigurationRetained": False})
    owned.original(owner.out/"artifact-summary.original.json", {
        "schema": "cherri-source-original-object-publication-summary/1", **authority,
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
            "schema": "cherri-source-original-object-publication-invocation/1",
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
                    len(before_controller["trackedPhysicalInputs"]) == 8609, "EXACT_CLEAN_CONTROLLER")
            require(owner.git("rev-list", "--parents", "-n", "1", "HEAD").decode().strip().split() ==
                    [ctx["controllerSha"], SOURCE], "SOLE_SOURCE_PARENT_CONTROLLER")
            require(sorted(owner.git("diff", "--name-status", "--no-renames", SOURCE, "HEAD").decode().splitlines()) ==
                    sorted("A\t"+name for name in CONTROLLER_PATHS), "ONLY_FOUR_ADDITIVE_CONTROLLER_PATHS")
            owner.worktree = ctx["producer"]
            before_source = owner.snapshot()
            owned.original(out/"source-before.original.json", before_source)
            require((before_source["head"], before_source["tree"], before_source["branch"], before_source["status"]) ==
                    (SOURCE, SOURCE_TREE, "", "") and len(before_source["trackedPhysicalInputs"]) == 8605,
                    "EXACT_UNCHANGED_DETACHED_SOURCE")
            require(all(before_controller["trackedPhysicalInputs"].get(name) == row
                        for name, row in before_source["trackedPhysicalInputs"].items()), "CONTROLLER_BASE_SOURCE_EXACT")
            bundle_path = P/"repair-wave-metadata.original.bundle"
            bundle = owner.read(bundle_path)
            require(len(bundle) == BUNDLE_BYTES and sha(bundle) == BUNDLE_SHA256, "EXACT_FROZEN_SOURCE_OBJECT_BUNDLE")
            owned.original(out/"bundle.original.bundle", bundle)
            header = bundle.split(bytes([10, 10]), 1)[0].decode()
            require([line[1:].split(" ", 1)[0] for line in header.splitlines() if line.startswith("-")] ==
                    BUNDLE_PREREQUISITES, "EXACT_FROZEN_BUNDLE_PREREQUISITES")
            for prerequisite in BUNDLE_PREREQUISITES:
                owner.git("merge-base", "--is-ancestor", prerequisite, SOURCE)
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
                    ["parent "+parent for parent in TARGET_PARENTS],
                    "EXACT_PRECONSTRUCTED_TREE_AND_ORDERED_PARENTS")
            for original in COMPONENT_COMMITS:
                component = owner.git("cat-file", "commit", original["commit"])
                require(len(component) == original["bytes"] and sha(component) == original["sha256"] and
                        hashlib.sha1(b"commit "+str(len(component)).encode()+bytes([0])+component).hexdigest() ==
                        original["commit"], "EXACT_PRESERVED_COMPONENT_COMMIT_BYTES")
                component_lines = component.split(bytes([10, 10]), 1)[0].splitlines()
                require([line.decode() for line in component_lines if line.startswith(b"tree ")] ==
                        ["tree "+original["tree"]] and
                        [line.decode() for line in component_lines if line.startswith(b"parent ")] ==
                        ["parent "+parent for parent in original["parents"]],
                        "EXACT_COMPONENT_TREE_AND_ORIGINAL_PARENTS")
                owned.original(out/("component-"+original["commit"]+".commit.original.txt"), component)
            require(len(PRODUCTS) == 15 and set(EXPECTED_CHANGES) == set(PRODUCTS) and
                    sorted(EXPECTED_CHANGES.values()) == ["A","A","M","M","M","M","M","M","M","M","M","M","M","M","M"],
                    "EXACT_FIFTEEN_REVIEWED_SOURCE_CHANGE_ROLES")
            require(sorted(owner.git("diff-tree", "--no-commit-id", "--name-status", "--no-renames",
                                     "-r", SOURCE, TARGET).decode().splitlines()) ==
                    sorted(status+"\t"+name for name, status in EXPECTED_CHANGES.items()),
                    "ONLY_FIFTEEN_REVIEWED_SOURCE_CHANGES")
            source_rows = before_source["trackedPhysicalInputs"]
            require(all((name in source_rows) == (status == "M")
                        for name, status in EXPECTED_CHANGES.items()), "EXACT_SOURCE_PREIMAGE_MEMBERSHIP")
            target_rows = tree_rows(owner.git("ls-tree", "-rz", "--full-tree", TARGET))
            expected_names = set(source_rows) | {
                name for name, status in EXPECTED_CHANGES.items() if status == "A"}
            require(len(target_rows) == 8607 and set(target_rows) == expected_names,
                    "FULL8607_EXACT_TARGET_INVENTORY")
            for name, row in target_rows.items():
                expected = PRODUCTS[name] if name in PRODUCTS else source_rows[name]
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
                            "ALL8605_SOURCE_FILES_AND_HEAD_UNCHANGED")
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
                    "schema": "cherri-source-original-object-publication/1", "status": "PASS" if passed else "FAIL",
                    "runId": ctx["runId"], "runAttempt": 1, "controllerSha": ctx["controllerSha"],
                    "source": SOURCE, "sourceTree": SOURCE_TREE, "target": TARGET,
                    "targetTree": TARGET_TREE, "targetRef": TARGET_REF,
                    "bundleSHA256": BUNDLE_SHA256, "originalCommitSHA256": RAW_COMMIT_SHA256,
                    "orderedTargetParents": TARGET_PARENTS, "componentCommits": COMPONENT_COMMITS,
                    "bundlePrerequisites": BUNDLE_PREREQUISITES,
                    "sourceFileCount": 8605, "targetFileCount": 8607,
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
