"""Dispatch the unchanged registered 105-action archive diagnostic once on its actual source."""
from pathlib import Path
import ast
import base64
import hashlib
import importlib.util
import json
import os
import platform
import re
import stat
import sys
import time
from urllib.parse import quote

P = Path(__file__).resolve().parent
HELPER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
HTTP_OWNER_SHA256 = "81e2b16d14b5e569c651a086330eaaec16fdc94e7fa524d435d7f98c725d5e9f"
FINAL_IMPLEMENTATION = "4aace84dcaac750db0b2b239798399b5066f93d9"
FINAL_TREE = "ec4a713d67d1d0fbc4112b2cae207cbd74dbdb9b"
FINAL_REF = "agent/cherri-p10r15-debug-export-docs-20261202"
FINAL_PARENTS = ["b93b1f38afb09822241ce555b3c6bb83111a3569"]
FINAL_FILE_COUNT = 8614
SOURCE = FINAL_IMPLEMENTATION
SOURCE_TREE = FINAL_TREE
SOURCE_BRANCH = FINAL_REF
SOURCE_PARENTS = FINAL_PARENTS
SOURCE_FILE_COUNT = FINAL_FILE_COUNT
REPOSITORY = "davidpovarsky/cherri"
API_PREFIX = "/repos/" + REPOSITORY
API_VERSION = "2026-03-10"
TOKEN_VARIABLE = "CHERRI_FINAL_IOS_TOKEN"
TARGET_WORKFLOW = ".github/workflows/cherri-ios27-shortcuts-simulator-qa.yml"
TARGET_WORKFLOW_BYTES = 16469
TARGET_WORKFLOW_SHA256 = "3ab5ddfce3951b55030d0ff091d190a7afb846f6abfb30f412e39a27b549a6df"
TARGET_WORKFLOW_BLOB = "86575510e8b9723ca06547b998bbc75493d7ac99"
WORKFLOW = ".github/workflows/p10r15-native-file-archive-dispatch.yml"
CONTROLLER_REF = "refs/heads/probe/cherri-p10r15-file-archive105-4aace84d-20261202"
CONTROLLER_PATHS = (
    WORKFLOW,
    "tools/ci/native_file_archive_dispatch/dispatch.py",
    "tools/ci/native_file_archive_dispatch/http_original.py",
    "tools/ci/native_file_archive_dispatch/owned_source_process.py",
)
WHOLE_SECONDS = 360
METADATA_SECONDS = 15
GET_SECONDS = 20
POST_SECONDS = 30
CLEANUP_SECONDS = 8
CLOSING_RESERVE_SECONDS = 30
MAX_FILE_BYTES = 64*1024*1024
MAX_API_RESPONSE_BYTES = 1024*1024
MAX_ARTIFACT_BYTES = 256*1024*1024
MAX_ARTIFACT_MEMBERS = 2048

helper_bytes = (P/"owned_source_process.py").read_bytes()
if hashlib.sha256(helper_bytes).hexdigest() != HELPER_SHA256:
    raise SystemExit("EXACT_467_HELPER_REQUIRED")
spec = importlib.util.spec_from_file_location("cherri_final_ios_dispatch_owned_process", P/"owned_source_process.py")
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


class DispatchOwner:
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

    def api(self, operation, label, token, finalizing=False):
        self.budget.check()
        require(operation in ("source-ref", "source-commit", "workflow-file", "workflow-info", "dispatch") and
                re.fullmatch(r"[a-z0-9-]{1,48}", label) is not None, "FIXED_API_OPERATION")
        require(sha(self.read(P/"http_original.py")) == HTTP_OWNER_SHA256, "EXACT_HTTP_CHILD")
        if operation == "dispatch":
            require(self.dispatch_ready is True and self.post_invocations == 0, "SOLE_POST_AFTER_PREFLIGHT")
            self.dispatch_ready = False
            self.post_invocations += 1
        method, path, body = request_plan(operation)
        self.counter += 1
        name = "%03d-%s" % (self.counter, label)
        request_pin = owned.original(self.out/(name+".request.original.json"), {
            "operation": operation, "method": method, "url": "https://api.github.com"+path,
            "apiVersion": API_VERSION, "body": json.loads(body) if body else None,
            "bodyBytes": len(body), "bodySHA256": sha(body),
            "authorizationHeaderRetained": False, "retryAllowed": False})
        environment = dict(self.env)
        environment[TOKEN_VARIABLE] = token
        row = None
        try:
            row = owned.run_owned(
                ["/usr/bin/python3", "-I", "-B", str(P/"http_original.py"), operation],
                cwd=P.parents[2], env=environment, output=self.commands, name=name,
                budget=self.budget, seconds=POST_SECONDS if operation == "dispatch" else GET_SECONDS,
                monitor=self.monitor, post_reserve=0 if finalizing else CLOSING_RESERVE_SECONDS)
        finally:
            environment.pop(TOKEN_VARIABLE, None)
            if row is not None:
                self.rows.append(row)
        owned.require_success(row)
        require(row["cleanup"].get("after", {}).get("state") == "ABSENT" and
                row["cleanup"].get("parentReaped") is True and
                row["cleanup"].get("signals", []) == [] and row["cleanup"].get("errors", []) == [] and
                row.get("streamHashIncomplete", False) is False and
                all(row[key]["complete"] for key in ("stdout", "stderr")), "EXACT_HTTP_PROCESS_CLOSURE")
        stdout = self.read(self.commands/(name+".stdout.original"))
        require(not self.read(self.commands/(name+".stderr.original")) and
                len(stdout) <= 2*1024*1024 and token.encode() not in stdout, "SAFE_HTTP_CHILD_STREAMS")
        envelope = strict_json(stdout)
        require(envelope["schema"] == "cherri-final-ios-http-original/1" and
                envelope["operation"] == operation and envelope["method"] == method and
                envelope["host"] == "api.github.com" and envelope["path"] == path and
                envelope["apiVersion"] == API_VERSION and
                envelope["requestBodyBytes"] == len(body) and envelope["requestBodySHA256"] == sha(body) and
                envelope["requestInvoked"] is True and envelope["requestCount"] == 1 and
                envelope["error"] is None and envelope["redirectsFollowed"] == envelope["retries"] == 0 and
                envelope["credentialOrEnvironmentRecorded"] is False, "EXACT_HTTP_ORIGINAL")
        raw = base64.b64decode(envelope["responseBase64"], validate=True)
        require(len(raw) == envelope["responseBytes"] <= MAX_API_RESPONSE_BYTES and
                sha(raw) == envelope["responseSHA256"] and token.encode() not in raw, "SAFE_RESPONSE_BYTES")
        response_pin = owned.original(self.out/(name+".response.original.json"), raw)
        status = envelope["responseStatus"]
        require(type(status) is int and 100 <= status <= 599, "ACTUAL_HTTP_STATUS")
        self.api_rows.append({"operation": operation, "label": label, "status": status,
            "request": request_pin, "response": response_pin, "processName": row["name"]})
        return status, raw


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
            "EXACT_DISPATCH_CREATE_EVENT")
    require(platform.system() == "Linux" and platform.machine() in ("aarch64", "arm64") and
            env.get("RUNNER_ARCH") == "ARM64" and os.getuid() != 0, "UNPRIVILEGED_LINUX_OWNER")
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
    output = temporary/("cherri-final-ios-dispatch-"+env["GITHUB_RUN_ID"]+"-1")/"evidence"
    require(not output.parent.exists(), "FRESH_DISPATCH_OUTPUT")
    output.mkdir(parents=True, mode=0o700)
    return {"runId": env["GITHUB_RUN_ID"], "runAttempt": 1,
            "controllerSha": env["GITHUB_SHA"], "controller": controller,
            "producer": producer, "output": output, "eventRaw": event_raw,
            "workflowRef": env["GITHUB_WORKFLOW_REF"], "workflowSha": env["GITHUB_WORKFLOW_SHA"]}


def strict_json(raw):
    def pairs(rows):
        value = {}
        for key, entry in rows:
            require(key not in value, "DUPLICATE_JSON_KEY")
            value[key] = entry
        return value
    def invalid_constant(_value):
        raise owned.OwnerAbort("NONFINITE_JSON_VALUE")
    return json.loads(raw, object_pairs_hook=pairs, parse_constant=invalid_constant)


def request_plan(operation):
    paths = {
        "source-ref": API_PREFIX + "/git/ref/heads/" + quote(SOURCE_BRANCH, safe="/"),
        "source-commit": API_PREFIX + "/git/commits/" + SOURCE,
        "workflow-file": API_PREFIX + "/contents/.github/workflows/cherri-ios27-shortcuts-simulator-qa.yml?ref=" + SOURCE,
        "workflow-info": API_PREFIX + "/actions/workflows/cherri-ios27-shortcuts-simulator-qa.yml",
        "dispatch": API_PREFIX + "/actions/workflows/cherri-ios27-shortcuts-simulator-qa.yml/dispatches",
    }
    require(operation in paths, "FIXED_API_SELECTION")
    body = (json.dumps({"ref": SOURCE_BRANCH, "inputs": {'verify_local_ocr': False, 'probe_level': 'full', 'device_profile': 'ipad-default', 'sample_id': 'qa-file-archive-zip-diagnostic', 'capture_full_editor': True, 'max_editor_pages': '20', 'require_runtime': True, 'upload_sanitized_artifacts': True}},
                       sort_keys=True, separators=(",", ":")) + "\n").encode() if operation == "dispatch" else b""
    return ("POST" if operation == "dispatch" else "GET"), paths[operation], body


def validate_bindings():
    require(type(SOURCE) is str and re.fullmatch(r"[a-f0-9]{40}", SOURCE) is not None and
            type(SOURCE_TREE) is str and re.fullmatch(r"[a-f0-9]{40}", SOURCE_TREE) is not None,
            "FINAL_IMPLEMENTATION_UNBOUND")
    require(type(SOURCE_BRANCH) is str and
            re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._/-]{0,180}", SOURCE_BRANCH) is not None and
            not SOURCE_BRANCH.startswith("refs/") and not SOURCE_BRANCH.endswith(("/", ".", ".lock")) and
            ".." not in SOURCE_BRANCH and "//" not in SOURCE_BRANCH, "FINAL_REF_UNBOUND")
    require(type(SOURCE_PARENTS) is list and 1 <= len(SOURCE_PARENTS) <= 8 and
            len(SOURCE_PARENTS) == len(set(SOURCE_PARENTS)) and
            all(type(x) is str and re.fullmatch(r"[a-f0-9]{40}", x) is not None for x in SOURCE_PARENTS) and
            type(SOURCE_FILE_COUNT) is int and 1 <= SOURCE_FILE_COUNT <= 20000, "FINAL_FULL_SOURCE_UNBOUND")


def validate_ref(status, raw):
    require(status == 200, "SOURCE_REF_HTTP200")
    value = strict_json(raw)
    require(value["ref"] == "refs/heads/"+SOURCE_BRANCH and
            value["object"]["type"] == "commit" and value["object"]["sha"] == SOURCE, "EXACT_FROZEN_FINAL_REF")
    return value


def verify_child_binding(owner):
    raw = owner.read(P/"http_original.py")
    require(sha(raw) == HTTP_OWNER_SHA256, "EXACT_ACTIVE_HTTP_OWNER")
    values = {}
    for node in ast.parse(raw).body:
        if isinstance(node, ast.Assign) and len(node.targets) == 1 and isinstance(node.targets[0], ast.Name):
            if node.targets[0].id in ("FINAL_IMPLEMENTATION", "FINAL_REF", "REPOSITORY", "API_VERSION",
                                      "TOKEN_VARIABLE", "GET_SECONDS", "POST_SECONDS", "MAX_RESPONSE_BYTES"):
                values[node.targets[0].id] = ast.literal_eval(node.value)
    require(values == {"FINAL_IMPLEMENTATION": SOURCE, "FINAL_REF": SOURCE_BRANCH, "REPOSITORY": REPOSITORY,
                       "API_VERSION": API_VERSION, "TOKEN_VARIABLE": TOKEN_VARIABLE,
                       "GET_SECONDS": GET_SECONDS, "POST_SECONDS": POST_SECONDS,
                       "MAX_RESPONSE_BYTES": MAX_API_RESPONSE_BYTES}, "EXACT_PARENT_CHILD_BINDING")
    return raw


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
                total + info.st_size <= MAX_ARTIFACT_BYTES, "SAFE_CLOSED_DISPATCH_ARTIFACT")
        raw = owner.read(path)
        rows.append({"path": name, "bytes": len(raw), "sha256": sha(raw)})
        total += len(raw)
    authority = {key: report[key] for key in
                 ("runId", "runAttempt", "controllerSha", "source", "sourceTree", "sourceRef", "targetWorkflow")}
    manifest_pin = owned.original(owner.out/"artifact-manifest.original.json", {
        "schema": "cherri-final-ios-dispatch-artifacts/1", **authority,
        "files": rows, "totalBytes": total, "credentialOrEnvironmentOrGitConfigRetained": False})
    owned.original(owner.out/"artifact-summary.original.json", {
        "schema": "cherri-final-ios-dispatch-summary/1", **authority,
        "status": report["status"], "result": result_pin, "manifest": manifest_pin,
        "dispatchAccepted": report["dispatchAccepted"], "dispatchedRun": report["dispatchedRun"],
        "actualRunIdentityRequiresRootObservation": True, "ciPassed": False,
        "goExecutedByTransport": False, "nativeAcceptance": False, "formalAcceptance": False})
    owner.budget.check()


def main():
    require(len(sys.argv) == 1, "FIXED_DISPATCH_ENTRYPOINT")
    validate_bindings()
    os.umask(0o077)
    with owned.WholeBudget(WHOLE_SECONDS, cleanup_seconds=CLEANUP_SECONDS,
                           final_reserve=CLOSING_RESERVE_SECONDS) as budget:
        ctx = context(budget)
        out = ctx["output"]
        token = os.environ.pop(TOKEN_VARIABLE, None)
        owner = DispatchOwner(ctx["producer"], out, budget)
        owner.api_rows = []
        owner.post_invocations = 0
        owner.dispatch_ready = False
        failures = []
        before_source = before_controller = after_source = after_controller = None
        source_ref_before = source_ref_after = None
        dispatch_status = None
        dispatch_accepted = False
        dispatched_run = None
        workflow_id = None
        owned.original(out/"event.original.json", ctx["eventRaw"])
        owned.original(out/"owner.original.py", owner.read(P/"dispatch.py"))
        owned.original(out/"helper.original.py", helper_bytes)
        owned.original(out/"controller-workflow.original.yml", owner.read(ctx["controller"]/WORKFLOW))
        owned.original(out/"invocation.original.json", {
            "schema": "cherri-final-ios-dispatch-invocation/1",
            "runId": ctx["runId"], "runAttempt": 1, "controllerSha": ctx["controllerSha"],
            "source": SOURCE, "sourceTree": SOURCE_TREE, "sourceRef": SOURCE_BRANCH,
            "sourceParents": SOURCE_PARENTS, "sourceFiles": SOURCE_FILE_COUNT,
            "sourceRole": "DIAGNOSTIC_IMPLEMENTATION", "targetWorkflow": TARGET_WORKFLOW,
            "targetWorkflowSHA256": TARGET_WORKFLOW_SHA256,
            "workflowRef": ctx["workflowRef"], "workflowSha": ctx["workflowSha"],
            "wholeSeconds": WHOLE_SECONDS, "metadataSeconds": METADATA_SECONDS,
            "httpGetSeconds": GET_SECONDS, "httpPostSeconds": POST_SECONDS,
            "cleanupSeconds": CLEANUP_SECONDS, "closingReserveSeconds": CLOSING_RESERVE_SECONDS,
            "apiVersion": API_VERSION, "returnRunDetailsParameterSent": False, "maximumPostInvocations": 1,
            "credentialScope": "repository-managed GITHUB_TOKEN; contents:read/actions:write",
            "credentialOrEnvironmentOrGitConfigurationArchived": False,
            "newTransportOnly": True, "originalCISuiteBudgetsChanged": False})
        try:
            require(type(token) is str and re.fullmatch(r"[\x21-\x7e]{20,4096}", token) is not None,
                    "SCOPED_EPHEMERAL_TOKEN_REQUIRED")
            owned.original(out/"http-owner.original.py", verify_child_binding(owner))
            owner.worktree = ctx["controller"]
            before_controller = owner.snapshot()
            owned.original(out/"controller-before.original.json", before_controller)
            require(before_controller["head"] == ctx["controllerSha"] and
                    before_controller["head"] != SOURCE and before_controller["status"] == "" and
                    len(before_controller["trackedPhysicalInputs"]) == SOURCE_FILE_COUNT+4, "EXACT_CLEAN_CONTROLLER")
            require(owner.git("rev-list", "--parents", "-n", "1", "HEAD").decode().strip().split() ==
                    [ctx["controllerSha"], SOURCE], "SOLE_FINAL_SOURCE_CONTROLLER_PARENT")
            require(sorted(owner.git("diff", "--name-status", "--no-renames", SOURCE, "HEAD").decode().splitlines()) ==
                    sorted("A\t"+name for name in CONTROLLER_PATHS), "ONLY_FOUR_ADDITIVE_DISPATCH_FILES")
            owner.worktree = ctx["producer"]
            before_source = owner.snapshot()
            owned.original(out/"source-before.original.json", before_source)
            require((before_source["head"], before_source["tree"], before_source["branch"], before_source["status"]) ==
                    (SOURCE, SOURCE_TREE, "", "") and
                    len(before_source["trackedPhysicalInputs"]) == SOURCE_FILE_COUNT, "EXACT_DETACHED_FINAL_SOURCE")
            require(all(before_controller["trackedPhysicalInputs"].get(name) == row
                        for name, row in before_source["trackedPhysicalInputs"].items()), "CONTROLLER_BASE_SOURCE_EXACT")
            target_workflow = owner.read(ctx["producer"]/TARGET_WORKFLOW)
            require(len(target_workflow) == TARGET_WORKFLOW_BYTES and sha(target_workflow) == TARGET_WORKFLOW_SHA256 and
                    before_source["trackedPhysicalInputs"][TARGET_WORKFLOW] ==
                    {"mode": "100644", "blob": TARGET_WORKFLOW_BLOB,
                     "bytes": TARGET_WORKFLOW_BYTES, "sha256": TARGET_WORKFLOW_SHA256}, "UNCHANGED_EXISTING_REGISTERED_QA")
            owned.original(out/"target-workflow.original.yml", target_workflow)
            status, raw = owner.api("source-ref", "source-ref-opening", token)
            source_ref_before = validate_ref(status, raw)
            status, raw = owner.api("source-commit", "source-commit", token)
            require(status == 200, "COMMIT_HTTP200")
            commit = strict_json(raw)
            require(commit["sha"] == SOURCE and commit["tree"]["sha"] == SOURCE_TREE and
                    [x["sha"] for x in commit["parents"]] == SOURCE_PARENTS, "FINAL_COMMIT_TREE_PARENTS")
            status, raw = owner.api("workflow-file", "target-workflow-bytes", token)
            require(status == 200, "WORKFLOW_FILE_HTTP200")
            content = strict_json(raw)
            require(content["type"] == "file" and content["path"] == TARGET_WORKFLOW and
                    content["sha"] == TARGET_WORKFLOW_BLOB and content["size"] == TARGET_WORKFLOW_BYTES and
                    content["encoding"] == "base64", "EXACT_PROVIDER_WORKFLOW_FILE")
            require(base64.b64decode("".join(content["content"].split()), validate=True) == target_workflow,
                    "PROVIDER_AND_PHYSICAL_WORKFLOW_IDENTICAL")
            status, raw = owner.api("workflow-info", "registered-workflow", token)
            require(status == 200, "REGISTERED_WORKFLOW_HTTP200")
            workflow = strict_json(raw)
            workflow_id = workflow["id"]
            require(type(workflow_id) is int and 0 < workflow_id < 2**63 and
                    workflow["path"] == TARGET_WORKFLOW and workflow["name"] == "Cherri iOS/iPadOS 27 Shortcuts Simulator QA" and
                    workflow["state"] == "active" and workflow["url"] ==
                    "https://api.github.com"+API_PREFIX+"/actions/workflows/"+str(workflow_id),
                    "EXACT_ACTIVE_EXISTING_WORKFLOW")
            status, raw = owner.api("source-ref", "source-ref-immediately-before-post", token)
            validate_ref(status, raw)
            owner.dispatch_ready = True
            dispatch_status, dispatch_response = owner.api("dispatch", "single-workflow-dispatch", token)
            if dispatch_status == 204:
                raise owned.OwnerAbort("DISPATCH_HTTP204_UNRESOLVED")
            require(dispatch_status == 200, "DISPATCH_NOT_HTTP200")
            response = strict_json(dispatch_response)
            run_id = response["workflow_run_id"]
            require(type(run_id) is int and 0 < run_id < 2**63 and
                    response["run_url"] == "https://api.github.com"+API_PREFIX+"/actions/runs/"+str(run_id) and
                    response["html_url"] == "https://github.com/"+REPOSITORY+"/actions/runs/"+str(run_id),
                    "EXACT_RETURNED_RUN_ID_AND_URLS")
            dispatched_run = {"id": run_id, "run_url": response["run_url"], "html_url": response["html_url"]}
            dispatch_accepted = True
            # Current 2026-03-10 requires 200 and run details. Unexpected 204
            # remains unresolved, without acceptance or an automatic retry.
        except BaseException as error:
            failures.append({"stage": "dispatch", "type": type(error).__name__,
                             "code": str(error) if isinstance(error, owned.OwnerAbort) else None})
        finally:
            with budget.finalizing():
                try:
                    if source_ref_before is not None and type(token) is str:
                        status, raw = owner.api("source-ref", "source-ref-closing", token, finalizing=True)
                        source_ref_after = validate_ref(status, raw)
                except BaseException as error:
                    failures.append({"stage": "ref-closure", "type": type(error).__name__,
                                     "code": str(error) if isinstance(error, owned.OwnerAbort) else None})
                try:
                    owner.worktree = ctx["producer"]
                    after_source = owner.snapshot(finalizing=True)
                    owned.original(out/"source-after.original.json", after_source)
                    require(before_source is not None and after_source == before_source, "FINAL_SOURCE_UNCHANGED")
                    owner.worktree = ctx["controller"]
                    after_controller = owner.snapshot(finalizing=True)
                    owned.original(out/"controller-after.original.json", after_controller)
                    require(before_controller is not None and after_controller == before_controller,
                            "DISPATCH_CONTROLLER_UNCHANGED")
                except BaseException as error:
                    failures.append({"stage": "source-closure", "type": type(error).__name__,
                                     "code": str(error) if isinstance(error, owned.OwnerAbort) else None})
                token = None
                if budget.cancel_signal is not None or time.monotonic() >= budget.deadline:
                    failures.append({"stage": "owner", "type": "CANCELLED_OR_DEADLINE", "signal": budget.cancel_signal})
                closed = (not failures and owner.post_invocations == 1 and dispatch_accepted and
                          source_ref_before is not None and source_ref_after is not None)
                status = "PASS_DISPATCH_ACCEPTED_RUN_ID" if closed else "FAIL"
                report = {
                    "schema": "cherri-final-ios-dispatch/1", "status": status,
                    "runId": ctx["runId"], "runAttempt": 1, "controllerSha": ctx["controllerSha"],
                    "source": SOURCE, "sourceTree": SOURCE_TREE, "sourceRef": SOURCE_BRANCH,
                    "sourceRole": "DIAGNOSTIC_IMPLEMENTATION", "targetWorkflow": TARGET_WORKFLOW,
                    "targetWorkflowSHA256": TARGET_WORKFLOW_SHA256, "targetWorkflowId": workflow_id,
                    "dispatchedRun": dispatched_run, "postInvocations": owner.post_invocations,
                    "dispatchHttpStatus": dispatch_status, "dispatchAccepted": dispatch_accepted,
                    "dispatchOutcomeUnknown": owner.post_invocations == 1 and
                        (dispatch_status in (None, 204) or (dispatch_status == 200 and dispatched_run is None)),
                    "actualRunIdentityRequiresRootObservation": True,
                    "expectedActualRun": {"head_sha": SOURCE, "event": "workflow_dispatch",
                                          "path": TARGET_WORKFLOW, "workflow_id": workflow_id},
                    "sourceUnchanged": before_source is not None and before_source == after_source,
                    "controllerUnchanged": before_controller is not None and before_controller == after_controller,
                    "apiOriginals": owner.api_rows, "processes": owner.rows,
                    "wholeOwnerSeconds": WHOLE_SECONDS, "elapsedSeconds": time.monotonic()-budget.started,
                    "metadataSeconds": METADATA_SECONDS, "httpGetSeconds": GET_SECONDS, "httpPostSeconds": POST_SECONDS,
                    "cleanupSeconds": CLEANUP_SECONDS, "closingReserveSeconds": CLOSING_RESERVE_SECONDS,
                    "failures": failures, "retryExecuted": False, "workflowOrSourceChanged": False,
                    "goExecutedByTransport": False, "nativeExecutedByTransport": False,
                    "ciPassed": False, "nativeAcceptance": False, "formalAcceptance": False,
                    "credentialOrEnvironmentOrGitConfigurationRetained": False}
                with budget.defer():
                    result_pin = owned.original(out/"result.original.json", report)
                seal(owner, report, result_pin)
        print(json.dumps({"result": str(out/"result.original.json"), **result_pin,
                          "status": report["status"], "dispatchedRun": dispatched_run}), flush=True)
        return 0 if report["status"] == "PASS_DISPATCH_ACCEPTED_RUN_ID" else 1


if __name__ == "__main__":
    raise SystemExit(main())
