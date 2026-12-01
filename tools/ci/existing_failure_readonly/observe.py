"""Read fixed, already-failed GitHub evidence; never dispatch or rerun a workflow."""
from pathlib import Path
import datetime
import hashlib
import importlib.util
import io
import json
import os
import platform
import re
import shutil
import stat
import sys
import time
import zipfile

CFG = json.loads(r'''{
  "annotationsCount": 0,
  "controllerBranch": "probe/cherri-p10r15-linux-log-escaped-output03-20261201",
  "jobCompletedAt": "2026-12-01T16:03:25Z",
  "jobStartedAt": "2026-12-01T14:50:46Z",
  "outputStem": "cherri-existing-linux-failure",
  "repository": "davidpovarsky/cherri",
  "role": "linux-failure",
  "source": "4f1d28e7d62593d23bbd203809368e3986597f86",
  "sourceFiles": 8538,
  "sourceParents": [
    "f8179058f3f572eefb770c9be3f07abf507724f6"
  ],
  "sourceTree": "ff58ecfc6a5938d05f105582dddebf1ac95bbd49",
  "targetBranch": "agent/cherri-p10r15-final-proof-repairs-20261201",
  "targetEvent": "push",
  "targetJobId": 142729708059,
  "targetJobName": "build-test-linux",
  "targetRunId": 46672032034,
  "targetWorkflow": ".github/workflows/build-test.yml",
  "targetWorkflowBytes": 14373,
  "targetWorkflowName": "Build & Test",
  "targetWorkflowSHA256": "9a7421a341b47670417fd98221a5f1014b1cd95943d8255c6bb9b0063145954c"
}''')
P = Path(__file__).resolve().parent
SOURCE = CFG["source"]
SOURCE_TREE = CFG["sourceTree"]
SOURCE_PARENTS = CFG["sourceParents"]
SOURCE_FILE_COUNT = CFG["sourceFiles"]
REPOSITORY = CFG["repository"]
WORKFLOW = ".github/workflows/p10r15-existing-failure-diagnostic.yml"
CONTROLLER_REF = "refs/heads/" + CFG["controllerBranch"]
OUTPUT_STEM = CFG["outputStem"]
API_PREFIX = "/repos/" + REPOSITORY
API_VERSION = "2026-03-10"
CONTROLLER_PATHS = (
    WORKFLOW,
    "tools/ci/existing_failure_readonly/observe.py",
    "tools/ci/existing_failure_readonly/owned_source_process.py",
    "tools/ci/existing_failure_readonly/encryption_original.py",
    "tools/ci/existing_failure_readonly/recipient.pem",
    "tools/ci/existing_failure_readonly/simulator_session_recovery.py",
    "tools/ci/existing_failure_readonly/qa_terminal_receipts.py",
    "tools/ci/existing_failure_readonly/project_prerequisite.py",
)
HELPER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
ENCRYPTION_SHA256 = "65148ffb9d2df8fd83c2887d1e56060d96ff2e7a978b9718753b74ab6ffdc24e"
RECIPIENT_SHA256 = "55956e825597a2e60acca4045e4ea8040ae27f17caa7964e9b4493824fa0c1f1"
WHOLE_SECONDS = 360
METADATA_SECONDS = 15
GET_SECONDS = 20
CLEANUP_SECONDS = 8
CLOSING_RESERVE_SECONDS = 30
MAX_FILE_BYTES = 64 * 1024 * 1024
MAX_JSON_BYTES = 1024 * 1024
MAX_LOG_BYTES = 16 * 1024 * 1024
MAX_PRIVATE_BYTES = 64 * 1024 * 1024
MAX_PRIVATE_MEMBERS = 512

helper_bytes = (P / "owned_source_process.py").read_bytes()
if hashlib.sha256(helper_bytes).hexdigest() != HELPER_SHA256:
    raise SystemExit("EXACT_467_HELPER_REQUIRED")
spec = importlib.util.spec_from_file_location("existing_failure_original467", P / "owned_source_process.py")
owned = importlib.util.module_from_spec(spec)
sys.modules[spec.name] = owned
exec(compile(helper_bytes, str(P / "owned_source_process.py"), "exec"), owned.__dict__)

def require(condition, code):
    if not condition:
        raise owned.OwnerAbort(code)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def identity(info):
    return (info.st_dev, info.st_ino, info.st_mode, info.st_uid, info.st_gid,
            info.st_nlink, info.st_size, info.st_mtime_ns, info.st_ctime_ns)


class DiagnosticOwner:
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

    def gh_version(self):
        selected = shutil.which("gh", path=self.env.get("PATH", ""))
        require(selected is not None, "EXISTING_GH_REQUIRED")
        self.gh = Path(selected).resolve(strict=True)
        require(self.gh.is_file() and not self.gh.is_symlink() and os.access(self.gh, os.X_OK),
                "EXISTING_GH_EXECUTABLE")
        raw = self.read(self.gh)
        self.gh_before = {"path": str(self.gh), "bytes": len(raw), "sha256": sha(raw)}
        self.counter += 1
        name = "%03d-gh-version" % self.counter
        row = owned.run_owned([str(self.gh), "--version"], cwd=self.worktree, env=self.env,
                              output=self.commands, name=name, budget=self.budget,
                              seconds=METADATA_SECONDS, monitor=self.monitor,
                              post_reserve=CLOSING_RESERVE_SECONDS)
        self.rows.append(row)
        closed_success(row)
        stdout = self.read(self.commands / (name + ".stdout.original"))
        stderr = self.read(self.commands / (name + ".stderr.original"))
        require(0 < len(stdout) <= 8192 and not stderr, "GH_VERSION_ORIGINAL")
        owned.original(self.out / "gh-binary.original.json", self.gh_before)

    def api_get(self, operation, token):
        self.budget.check()
        plan = request_plan()
        require(operation in plan and operation not in self.api_attempted, "FIXED_ONCE_GET")
        endpoint, cap = plan[operation]
        self.api_attempted.append(operation)  # No retry even if launch/journaling fails.
        self.counter += 1
        name = "%03d-%s" % (self.counter, operation)
        argv = [str(self.gh), "api", "--hostname", "github.com", "--method", "GET",
                "-H", "Accept: application/vnd.github+json",
                "-H", "X-GitHub-Api-Version: " + API_VERSION, endpoint]
        # gh 2.105 blocks ANSI-bearing log responses unless explicitly requested.
        # Only this fixed log GET may retain the original bytes. run_owned writes
        # stdout to the private file; the raw log is encrypted and never rendered.
        if operation == "target-log":
            argv.insert(2, "--allow-escape-sequences")
        request = owned.original(self.out / (name + ".request.original.json"), {
            "schema": "cherri-existing-failure-get-intent/1",
            "operation": operation, "method": "GET", "host": "api.github.com",
            "endpoint": endpoint, "argv": argv, "apiVersion": API_VERSION,
            "targetRunId": CFG["targetRunId"], "targetJobId": CFG["targetJobId"],
            "targetSource": SOURCE, "targetAttempt": 1,
            "allowanceSeconds": GET_SECONDS, "maximumResponseBytes": cap,
            "retryAllowed": False, "headersOrCredentialValuesRetained": False,
            "responseIsActualGHCLIStdout": True,
            "rawHTTPStatusOrRedirectHeadersNotClaimed": True})
        environment = dict(self.env)
        environment.update(GH_TOKEN=token, GH_PROMPT_DISABLED="1",
                           GH_NO_UPDATE_NOTIFIER="1", GH_NO_EXTENSION_UPDATE_NOTIFIER="1",
                           NO_COLOR="1", TERM="dumb")
        def guard():
            self.budget.check()
            for channel in ("stdout", "stderr"):
                path = self.commands / (name + "." + channel + ".original")
                if path.exists():
                    require(path.stat().st_size <= (cap if channel == "stdout" else MAX_JSON_BYTES),
                            "GH_RESPONSE_BOUND")
        row = None
        try:
            row = owned.run_owned(argv, cwd=self.worktree, env=environment,
                                  output=self.commands, name=name, budget=self.budget,
                                  seconds=GET_SECONDS, monitor=guard,
                                  post_reserve=CLOSING_RESERVE_SECONDS)
        finally:
            environment.pop("GH_TOKEN", None)
            if row is not None:
                self.rows.append(row)
        stdout = self.read(self.commands / (name + ".stdout.original"))
        stderr = self.read(self.commands / (name + ".stderr.original"))
        require(len(stdout) <= cap and len(stderr) <= MAX_JSON_BYTES, "GH_RESPONSE_BOUND")
        require(token.encode() not in stdout and token.encode() not in stderr, "TOKEN_IN_ORIGINALS")
        # gh owns HTTPS/authentication/redirect handling. We do not inspect,
        # print, reconstruct, or retain its authorization/redirect headers.
        error_status = re.search(rb"\bHTTP (401|403|404)\b", stderr)
        self.api_rows.append({
            "operation": operation, "request": request, "processName": row["name"],
            "stdout": {"path": str(self.commands / (name + ".stdout.original")),
                       "bytes": len(stdout), "sha256": sha(stdout)},
            "stderr": {"path": str(self.commands / (name + ".stderr.original")),
                       "bytes": len(stderr), "sha256": sha(stderr)},
            "cliExitCode": row["exitCode"],
            "httpStatusReportedByCLIError": int(error_status.group(1)) if error_status else None,
            "wireHTTPStatusObserved": False,
            "providerAccessDeniedOrUnavailable": error_status is not None})
        closed_success(row)  # Any failure/denial stops every later API operation.
        require(not stderr, "GH_SUCCESS_STDERR")
        return stdout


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
            "EXACT_DIAGNOSTIC_CREATE_EVENT")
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
    output = temporary/(OUTPUT_STEM+"-"+env["GITHUB_RUN_ID"]+"-1")/"private"
    require(not output.parent.exists(), "FRESH_DIAGNOSTIC_OUTPUT")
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


def closed_success(row):
    owned.require_success(row)
    require(row["cleanup"].get("after", {}).get("state") == "ABSENT" and
            row["cleanup"].get("parentReaped") is True and
            row["cleanup"].get("signals", []) == [] and row["cleanup"].get("errors", []) == [] and
            row.get("streamHashIncomplete", False) is False and
            all(row[key]["complete"] for key in ("stdout", "stderr")),
            "EXACT_PROCESS_AND_STREAM_CLOSURE")


def request_plan():
    plan = {
        "target-run": (API_PREFIX + "/actions/runs/" + str(CFG["targetRunId"]), MAX_JSON_BYTES),
        "target-job": (API_PREFIX + "/actions/jobs/" + str(CFG["targetJobId"]), MAX_JSON_BYTES),
    }
    if CFG["role"] == "linux-failure":
        plan["target-log"] = (API_PREFIX + "/actions/jobs/" + str(CFG["targetJobId"]) + "/logs",
                              MAX_LOG_BYTES)
    else:
        require(CFG["role"] == "pages-annotations", "FIXED_DIAGNOSTIC_ROLE")
        plan["target-check"] = (API_PREFIX + "/check-runs/" + str(CFG["targetJobId"]), MAX_JSON_BYTES)
        plan["target-annotations"] = (
            API_PREFIX + "/check-runs/" + str(CFG["targetJobId"]) + "/annotations?per_page=100&page=1",
            MAX_JSON_BYTES)
    return plan


def utc(value):
    require(type(value) is str and re.fullmatch(r"\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ", value) is not None,
            "PROVIDER_UTC_TIMESTAMP")
    return datetime.datetime.fromisoformat(value.replace("Z", "+00:00"))


def validate_run(value):
    require(type(value) is dict and value.get("id") == CFG["targetRunId"] and
            value.get("run_attempt") == 1 and value.get("head_sha") == SOURCE and
            value.get("head_branch") == CFG["targetBranch"] and
            value.get("event") == CFG["targetEvent"] and value.get("path") == CFG["targetWorkflow"] and
            value.get("name") == CFG["targetWorkflowName"] and
            value.get("repository", {}).get("full_name") == REPOSITORY and
            value.get("head_repository", {}).get("full_name") == REPOSITORY and
            value.get("url") == "https://api.github.com" + API_PREFIX + "/actions/runs/" + str(CFG["targetRunId"]),
            "EXACT_ORIGINAL_TARGET_RUN")
    require(utc(value["created_at"]) <= utc(value["updated_at"]), "RUN_TIME_ORDER")


def validate_job(value, run):
    require(type(value) is dict and value.get("id") == CFG["targetJobId"] and
            value.get("run_id") == CFG["targetRunId"] and value.get("run_attempt") == 1 and
            value.get("head_sha") == SOURCE and value.get("head_branch") == CFG["targetBranch"] and
            value.get("name") == CFG["targetJobName"] and
            value.get("workflow_name") == CFG["targetWorkflowName"] and
            value.get("status") == "completed" and value.get("conclusion") == "failure" and
            value.get("url") == "https://api.github.com" + API_PREFIX + "/actions/jobs/" + str(CFG["targetJobId"]) and
            value.get("run_url") == run["url"] and
            value.get("check_run_url") == "https://api.github.com" + API_PREFIX + "/check-runs/" + str(CFG["targetJobId"]),
            "EXACT_ORIGINAL_FAILED_JOB")
    require(utc(run["created_at"]) <= utc(value["started_at"]) <= utc(value["completed_at"]),
            "JOB_TIME_ORDER")
    require(value["started_at"] == CFG["jobStartedAt"] and value["completed_at"] == CFG["jobCompletedAt"],
            "UNCHANGED_ORIGINAL_JOB_TIMES")


def validate_check(value, job):
    require(type(value) is dict and value.get("id") == CFG["targetJobId"] and
            value.get("head_sha") == SOURCE and value.get("name") == CFG["targetJobName"] and
            value.get("status") == "completed" and value.get("conclusion") == "failure" and
            value.get("url") == job["check_run_url"] and value.get("details_url") == job["html_url"] and
            value.get("started_at") == job["started_at"] and value.get("completed_at") == job["completed_at"] and
            value.get("output", {}).get("annotations_count") == CFG["annotationsCount"] and
            value.get("output", {}).get("annotations_url") == job["check_run_url"] + "/annotations",
            "EXACT_ORIGINAL_FAILED_CHECK")


def safe_public_text(value, token):
    require(type(value) is str and len(value.encode()) <= 16384 and
            all(ord(c) >= 32 or c in "\n\t" for c in value), "PUBLIC_DIAGNOSIS_TEXT")
    require(token not in value and
            re.search(r"github_pat_|gh[pousr]_[A-Za-z0-9_]{16,}|BEGIN [A-Z ]*PRIVATE KEY|Authorization\s*[:=]",
                      value, re.IGNORECASE) is None and
            re.search(r"https?://\S*[?&](?:sig|signature|token|access_token|X-Amz-[A-Za-z-]*|X-Goog-[A-Za-z-]*)=",
                      value, re.IGNORECASE) is None, "PUBLIC_DIAGNOSIS_SENSITIVE_VALUE")
    return value


def annotation_projection(raw, check, token):
    values = strict_json(raw)
    require(type(values) is list and len(values) == check["output"]["annotations_count"] ==
            CFG["annotationsCount"] and 0 < len(values) <= 100, "COMPLETE_FIXED_ANNOTATIONS")
    projected = []
    for value in values:
        require(type(value) is dict and value.get("annotation_level") in ("notice", "warning", "failure") and
                type(value.get("start_line")) is int and value["start_line"] >= 0 and
                type(value.get("end_line")) is int and value["end_line"] >= value["start_line"],
                "ANNOTATION_WIRE_SHAPE")
        row = {key: value[key] for key in ("annotation_level", "start_line", "end_line")}
        for key in ("path", "message", "title", "raw_details"):
            item = value.get(key)
            row[key] = None if item is None else safe_public_text(item, token)
        require(type(row["message"]) is str, "ANNOTATION_MESSAGE")
        row["originalRowSHA256"] = sha(json.dumps(value, sort_keys=True, separators=(",", ":"),
                                                 ensure_ascii=True, allow_nan=False).encode() + b"\n")
        projected.append(row)
    return {"annotationCount": len(values), "annotations": projected,
            "completeOriginalResponseSHA256": sha(raw)}


def failed_test_projection(raw):
    text = raw.decode("utf-8", errors="replace")
    names = set()
    allowed = re.compile(r"[A-Za-z_][A-Za-z0-9_./#-]{0,255}")
    for line in text.splitlines():
        line = re.sub(r"^\d{4}-\d\d-\d\dT\S+\s+", "", line)
        match = re.search(r"(?:^|\s)--- FAIL:\s+([^\s]+)\s+\([0-9.]+s\)", line)
        if match and allowed.fullmatch(match.group(1)):
            names.add(match.group(1))
        if line.startswith("{"):
            try:
                value = json.loads(line)
            except ValueError:
                continue
            if (type(value) is dict and value.get("Action") == "fail" and
                    type(value.get("Test")) is str and allowed.fullmatch(value["Test"])):
                names.add(value["Test"])
    require(len(names) <= 4096, "FAILED_TEST_IDENTIFIER_BOUND")
    return {"failedTestIdentifiers": sorted(names), "originalLogBytes": len(raw),
            "originalLogSHA256": sha(raw), "rawFailureMessagesPublic": False,
            "noIdentifierDoesNotMeanNoFailure": True}


def failure(error, stage):
    message = str(error)
    return {"stage": stage, "type": type(error).__name__,
            "code": message if isinstance(error, owned.OwnerAbort) and
            re.fullmatch(r"[A-Z0-9_:-]{1,160}", message) else None}


def seal_encrypted(owner, public, token, encryption):
    require(time.monotonic() + 25 < owner.budget.deadline, "SEAL_BUDGET_UNAVAILABLE")
    rows, total = [], 0
    buffer = io.BytesIO()
    with zipfile.ZipFile(buffer, "w", compression=zipfile.ZIP_DEFLATED) as archive:
        for path in sorted(owner.out.rglob("*")):
            owner.budget.check()
            info = path.lstat()
            if stat.S_ISDIR(info.st_mode):
                require(not path.is_symlink(), "PRIVATE_DIRECTORY_LINK")
                continue
            require(stat.S_ISREG(info.st_mode) and not path.is_symlink(), "PRIVATE_MEMBER_TYPE")
            raw = owner.read(path)
            require(type(token) is not str or token.encode() not in raw, "TOKEN_IN_ORIGINALS")
            name = path.relative_to(owner.out).as_posix()
            require(".git" not in Path(name).parts and
                    len(rows) < MAX_PRIVATE_MEMBERS and total + len(raw) <= MAX_PRIVATE_BYTES,
                    "PRIVATE_ARCHIVE_BOUND")
            rows.append({"name": name, "bytes": len(raw), "sha256": sha(raw)})
            total += len(raw)
            archive.writestr(name, raw)
        manifest = (json.dumps({"schema": "cherri-existing-failure-private-originals/1",
            "repository": REPOSITORY, "targetSource": SOURCE,
            "targetRunId": CFG["targetRunId"], "targetAttempt": 1, "targetJobId": CFG["targetJobId"],
            "files": rows, "totalBytes": total}, sort_keys=True, separators=(",", ":")) + "\n").encode()
        archive.writestr("manifest.original.json", manifest)
    encoded = buffer.getvalue()
    require(0 < len(encoded) <= encryption.ARCHIVE_LIMIT, "EXACT_ENCRYPTION_ARCHIVE_BOUND")
    with zipfile.ZipFile(io.BytesIO(encoded)) as check:
        require(check.namelist() == [r["name"] for r in rows] + ["manifest.original.json"] and
                check.testzip() is None, "ZIP_MEMBER_AND_CRC_CLOSURE")
        for row in rows:
            raw = check.read(row["name"])
            require(len(raw) == row["bytes"] and sha(raw) == row["sha256"], "ZIP_ORIGINAL_BYTES")
    archive_path = owner.out / "diagnostic-originals.zip"
    archive_pin = owned.original(archive_path, encoded)
    binding = {"bytes": len(encoded), "sha256": sha(encoded)}
    cipher = encryption.encrypt_archive(owner.out, public, archive_path, binding,
                                        P / "recipient.pem", owner.budget.deadline)
    source = public / "project-prerequisite.zip.p7m"
    target = public / "diagnostic-originals.zip.p7m"
    require(not target.exists() and not target.is_symlink(), "CIPHER_COLLISION")
    source.rename(target)
    cipher_raw = owner.read(target)
    require(len(cipher_raw) == cipher["bytes"] and sha(cipher_raw) == cipher["sha256"],
            "EXACT_CIPHERTEXT_BYTES")
    process = strict_json(owner.read(owner.out / "encryption.process.json"))
    require(process.get("result") == "PASS" and process.get("exitCode") == 0,
            "ORIGINAL_ENCRYPTION_PROCESS")
    require(not owner.read(owner.out / "encryption.stdout") and
            not owner.read(owner.out / "encryption.stderr"), "EMPTY_ENCRYPTION_STREAMS")
    return {"archive": binding, "ciphertext": cipher, "members": len(rows),
            "manifestSHA256": sha(manifest), "recipientSHA256": RECIPIENT_SHA256,
            "encryptionProcess": process, "decryptedOrNativeAcceptance": False}

def load_encryption_authority(owner):
    # Verify the complete import-time closure before executing any of it.
    # The original helpers import each other by these exact module names.
    # Preloading their verified bytes preserves -I without adding a search path.
    modules = (
        ("simulator_session_recovery", "simulator_session_recovery.py", 19628,
         "99f0cb92dc9ec32b2727f671f851053d53ae8e204b02d9405d0af85f188c230d"),
        ("qa_terminal_receipts", "qa_terminal_receipts.py", 41814,
         "f6cb752dcdb158d9384156075b3e6c1a71f76e1893ee1100dc23f78ee809b99a"),
        ("project_prerequisite", "project_prerequisite.py", 4717,
         "6c0bed088dc53e73af138221ce72a6faff0dfa0bc0279cc254ae622dd54bd843"),
        ("existing_failure_original651", "encryption_original.py", 69826,
         ENCRYPTION_SHA256),
    )
    verified = {}
    for name, filename, size, digest in modules:
        raw = owner.read(P / filename)
        require(len(raw) == size and sha(raw) == digest,
                "EXACT_APPROVED_ENCRYPTION_IMPORT_CLOSURE")
        verified[name] = raw
    recipient_raw = owner.read(P / "recipient.pem")
    require(sha(recipient_raw) == RECIPIENT_SHA256,
            "EXACT_APPROVED_ENCRYPTION_AUTHORITY")
    require(all(name not in sys.modules for name, _, _, _ in modules),
            "ENCRYPTION_MODULE_NAMESPACE_COLLISION")
    loaded = {}
    for name, filename, size, digest in modules:
        spec = importlib.util.spec_from_file_location(name, P / filename)
        module = importlib.util.module_from_spec(spec)
        sys.modules[name] = module
        try:
            exec(compile(verified[name], str(P / filename), "exec"), module.__dict__)
        except BaseException:
            sys.modules.pop(name, None)
            raise
        loaded[name] = module
    encryption = loaded["existing_failure_original651"]
    require(encryption.ARCHIVE_LIMIT == 9 * 1024 * 1024 and
            encryption.METADATA_LIMIT == 64 * 1024 and
            encryption.RECIPIENT_SHA256 == RECIPIENT_SHA256,
            "ENCRYPTION_PROFILE_UNCHANGED")
    for name, filename, size, digest in modules:
        retained = ("encryption-helper.original.py" if name == "existing_failure_original651"
                    else "encryption-dependency-" + name + ".original.py")
        owned.original(owner.out / retained, verified[name])
    owned.original(owner.out / "recipient.original.pem", recipient_raw)
    owned.original(owner.out / "encryption-import-closure.original.json", {
        "schema": "cherri-existing-failure-encryption-import-closure/1",
        "modules": [{"name": name, "file": filename, "bytes": size, "sha256": digest}
                    for name, filename, size, digest in modules],
        "allBytesVerifiedBeforeModuleExecution": True,
        "isolatedInterpreterRetained": True,
        "searchPathExtended": False,
        "originalHelpersModified": False,
    })
    return encryption


def main():
    require(len(sys.argv) == 1 and CFG["role"] in ("linux-failure", "pages-annotations"),
            "FIXED_DIAGNOSTIC_ENTRYPOINT")
    os.umask(0o077)
    token = os.environ.pop("GH_TOKEN", None)
    os.environ.pop("GITHUB_TOKEN", None)
    with owned.WholeBudget(WHOLE_SECONDS, cleanup_seconds=CLEANUP_SECONDS,
                           final_reserve=CLOSING_RESERVE_SECONDS) as budget:
        ctx = context(budget)
        out = ctx["output"]
        public = out.parent / "public"
        public.mkdir(mode=0o700)
        owner = DiagnosticOwner(ctx["producer"], out, budget)
        owner.api_attempted, owner.api_rows = [], []
        errors, projection = [], None
        before_source = before_controller = after_source = after_controller = None
        run = job = check = None
        encryption = None
        sealed = None
        owned.original(out / "event.original.json", ctx["eventRaw"])
        owned.original(out / "owner.original.py", owner.read(P / "observe.py"))
        owned.original(out / "helper.original.py", helper_bytes)
        owned.original(out / "controller-workflow.original.yml", owner.read(ctx["controller"] / WORKFLOW))
        owned.original(out / "request-selection.original.json", {
            "schema": "cherri-existing-failure-fixed-selection/1", "configuration": CFG,
            "requests": request_plan(), "methods": ["GET"], "maximumPostInvocations": 0,
            "retryAllowed": False, "controllerRunId": ctx["runId"],
            "controllerRunAttempt": 1, "controllerSha": ctx["controllerSha"],
            "credentialScope": "same-repository built-in GITHUB_TOKEN; contents/actions/checks read only",
            "credentialOrEnvironmentOrGitConfigRetained": False})
        try:
            require(type(token) is str and re.fullmatch(r"[\x21-\x7e]{20,4096}", token) is not None,
                    "SCOPED_EPHEMERAL_TOKEN_REQUIRED")
            encryption = load_encryption_authority(owner)
            owner.worktree = ctx["controller"]
            before_controller = owner.snapshot()
            owned.original(out / "controller-before.original.json", before_controller)
            require(before_controller["head"] == ctx["controllerSha"] and
                    before_controller["head"] != SOURCE and before_controller["status"] == "" and
                    len(before_controller["trackedPhysicalInputs"]) == SOURCE_FILE_COUNT + 8,
                    "EXACT_CLEAN_DIAGNOSTIC_CONTROLLER")
            require(owner.git("rev-list", "--parents", "-n", "1", "HEAD").decode().strip().split() ==
                    [ctx["controllerSha"], SOURCE], "SOLE_TARGET_SOURCE_CONTROLLER_PARENT")
            require(sorted(owner.git("diff", "--name-status", "--no-renames", SOURCE, "HEAD").decode().splitlines()) ==
                    sorted("A\t" + name for name in CONTROLLER_PATHS), "ONLY_EIGHT_ADDITIVE_DIAGNOSTIC_FILES")
            owner.worktree = ctx["producer"]
            before_source = owner.snapshot()
            owned.original(out / "source-before.original.json", before_source)
            require((before_source["head"], before_source["tree"], before_source["branch"], before_source["status"]) ==
                    (SOURCE, SOURCE_TREE, "", "") and
                    len(before_source["trackedPhysicalInputs"]) == SOURCE_FILE_COUNT, "EXACT_DETACHED_TARGET_SOURCE")
            require(owner.git("rev-list", "--parents", "-n", "1", "HEAD").decode().strip().split() ==
                    [SOURCE] + SOURCE_PARENTS, "EXACT_TARGET_SOURCE_PARENTS")
            require(all(before_controller["trackedPhysicalInputs"].get(name) == row
                        for name, row in before_source["trackedPhysicalInputs"].items()), "CONTROLLER_BASE_SOURCE_EXACT")
            workflow = owner.read(ctx["producer"] / CFG["targetWorkflow"])
            require(len(workflow) == CFG["targetWorkflowBytes"] and sha(workflow) == CFG["targetWorkflowSHA256"],
                    "EXACT_ORIGINAL_TARGET_WORKFLOW")
            owned.original(out / "target-workflow.original.yml", workflow)
            owner.gh_version()
            run = strict_json(owner.api_get("target-run", token))
            validate_run(run)
            job = strict_json(owner.api_get("target-job", token))
            validate_job(job, run)
            if CFG["role"] == "linux-failure":
                projection = failed_test_projection(owner.api_get("target-log", token))
            else:
                check = strict_json(owner.api_get("target-check", token))
                validate_check(check, job)
                projection = annotation_projection(owner.api_get("target-annotations", token), check, token)
        except BaseException as error:
            errors.append(failure(error, "fixed-get-sequence"))
        finally:
            with budget.finalizing():
                try:
                    owner.worktree = ctx["producer"]
                    after_source = owner.snapshot(finalizing=True)
                    owned.original(out / "source-after.original.json", after_source)
                    require(before_source is not None and after_source == before_source, "TARGET_SOURCE_UNCHANGED")
                    owner.worktree = ctx["controller"]
                    after_controller = owner.snapshot(finalizing=True)
                    owned.original(out / "controller-after.original.json", after_controller)
                    require(before_controller is not None and after_controller == before_controller,
                            "DIAGNOSTIC_CONTROLLER_UNCHANGED")
                    if hasattr(owner, "gh"):
                        raw = owner.read(owner.gh)
                        require(owner.gh_before == {"path": str(owner.gh), "bytes": len(raw), "sha256": sha(raw)},
                                "GH_BINARY_UNCHANGED")
                except BaseException as error:
                    errors.append(failure(error, "local-source-closure"))
                if budget.cancel_signal is not None or time.monotonic() >= budget.deadline:
                    errors.append({"stage": "owner", "type": "CANCELLED_OR_DEADLINE", "code": None})
                report = {
                    "schema": "cherri-existing-failure-readonly-observation/1",
                    "status": "READ_COMPLETE" if not errors else "FAILED_READ_OR_BINDING",
                    "role": CFG["role"], "repository": REPOSITORY,
                    "controllerRunId": ctx["runId"], "controllerRunAttempt": 1,
                    "controllerSha": ctx["controllerSha"], "controllerRef": CONTROLLER_REF,
                    "targetRunId": CFG["targetRunId"], "targetAttempt": 1,
                    "targetJobId": CFG["targetJobId"], "targetSource": SOURCE,
                    "targetTree": SOURCE_TREE, "targetWorkflow": CFG["targetWorkflow"],
                    "targetJobStatus": job.get("status") if isinstance(job, dict) else None,
                    "targetJobConclusion": job.get("conclusion") if isinstance(job, dict) else None,
                    "targetJobStartedAt": job.get("started_at") if isinstance(job, dict) else None,
                    "targetJobCompletedAt": job.get("completed_at") if isinstance(job, dict) else None,
                    "requestOperationsAttempted": owner.api_attempted, "apiOriginals": owner.api_rows,
                    "processes": owner.rows, "failures": errors,
                    "sourceUnchanged": before_source is not None and before_source == after_source,
                    "controllerUnchanged": before_controller is not None and before_controller == after_controller,
                    "wholeOwnerSeconds": WHOLE_SECONDS, "elapsedSeconds": time.monotonic() - budget.started,
                    "metadataSeconds": METADATA_SECONDS, "getSeconds": GET_SECONDS,
                    "cleanupSeconds": CLEANUP_SECONDS, "closingReserveSeconds": CLOSING_RESERVE_SECONDS,
                    "postInvocations": 0, "retryInvocations": 0, "loginInvocations": 0,
                    "goBuildOrTestInvocations": 0, "nativeInvocations": 0,
                    "targetWorkflowRerun": False, "settingsChanged": False,
                    "nativeAcceptance": False, "final179Acceptance": False,
                    "credentialOrEnvironmentOrGitConfigRetained": False}
                owned.original(out / "observation-result.original.json", report)
                try:
                    require(encryption is not None, "ENCRYPTION_AUTHORITY_UNAVAILABLE")
                    sealed = seal_encrypted(owner, public, token, encryption)
                except BaseException as error:
                    errors.append(failure(error, "encrypted-original-retention"))
                if budget.cancel_signal is not None or time.monotonic() >= budget.deadline:
                    errors.append({"stage": "sealed-owner", "type": "CANCELLED_OR_DEADLINE", "code": None})
                summary = {key: value for key, value in report.items()
                           if key not in ("apiOriginals", "processes")}
                summary["status"] = "READ_COMPLETE_AND_SEALED" if not errors and sealed is not None else "FAILED_DIAGNOSTIC"
                summary["failures"] = errors
                summary["publicProjection"] = projection
                summary["originalsEncrypted"] = sealed is not None
                summary["encryption"] = sealed
                summary["scope"] = "Existing failed evidence only; no test, deployment, native, or release acceptance"
                summary["elapsedSeconds"] = time.monotonic() - budget.started
                token = None
                with budget.defer():
                    summary_pin = owned.original(public / "summary.json", summary)
        print(json.dumps({"summary": summary_pin, "status": summary["status"],
                          "publicProjection": projection}, sort_keys=True), flush=True)
        return 0 if summary["status"] == "READ_COMPLETE_AND_SEALED" else 1


if __name__ == "__main__":
    raise SystemExit(main())
