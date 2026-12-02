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
  "controllerBranch": "probe/cherri-p10r15-l-linux-terminal-job-log-20261202",
  "jobCompletedAt": "2026-12-02T06:36:42Z",
  "jobStartedAt": "2026-12-02T05:15:27Z",
  "outputStem": "cherri-existing-l-linux-terminal-job-log",
  "repository": "davidpovarsky/cherri",
  "role": "failed-job-complete-log",
  "source": "c06355719f22877270a913cdcf92ff64ed120bb8",
  "sourceFiles": 8605,
  "sourceParents": [
    "f2c0126f37b71d65dc75b534978fb5de4771d67b"
  ],
  "sourceTree": "39e7ff303fc94f677358f082cc2e748a0436858c",
  "targetBranch": "agent/cherri-p10r15-final-l-f2c0126-e337228-20261202",
  "targetEvent": "push",
  "targetJobId": 143236859354,
  "targetJobName": "build-test-linux",
  "targetRunId": 46815765355,
  "targetWorkflow": ".github/workflows/build-test.yml",
  "targetWorkflowBytes": 20763,
  "targetWorkflowName": "Build & Test",
  "targetWorkflowSHA256": "8cb0c9c32f43594ddb63f5496353d4ce66310b5137b39ed65b5a1a6e119eba26"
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
ENCRYPTION_SHA256 = "753a54d217fc1e318d9b77582b3f9abb297b060e1cc3c9e857ffb22d7aa913d5"
RECIPIENT_SHA256 = "55956e825597a2e60acca4045e4ea8040ae27f17caa7964e9b4493824fa0c1f1"
WHOLE_SECONDS = 360
METADATA_SECONDS = 15
GET_SECONDS = 20
CLEANUP_SECONDS = 8
CLOSING_RESERVE_SECONDS = 30
MAX_FILE_BYTES = 64 * 1024 * 1024
MAX_JSON_BYTES = 1024 * 1024
MAX_LOG_BYTES = 16 * 1024 * 1024
MAX_LOG_COMPLETE_BYTES = 48 * 1024 * 1024
MAX_RANGE_HEADER_BYTES = 16 * 1024
MAX_PRIVATE_BYTES = 63 * 1024 * 1024
MAX_PRIVATE_NAME_BYTES = 256
MAX_PRIVATE_MANIFEST_BYTES = 256 * 1024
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

    def api_get(self, operation, token, range_selection=None):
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
        ranged = operation in ("target-log-range-probe", "target-log-complete")
        if ranged:
            require(CFG["role"] == "failed-job-complete-log", "EXACT_RANGE_ROLE")
            if operation == "target-log-range-probe":
                require(range_selection is None, "FIXED_RANGE_PROBE")
                range_value, etag = "bytes=0-0", None
            else:
                require(type(range_selection) is dict and
                        set(range_selection) == {"start", "end", "total", "etag"}, "TAIL_RANGE_SELECTION")
                start, end, total, etag = (range_selection[key] for key in ("start", "end", "total", "etag"))
                require(all(type(value) is int for value in (start, end, total)) and
                        0 < total <= MAX_LOG_COMPLETE_BYTES and end == total - 1 and
                        start == 0 and
                        type(etag) is str and re.fullmatch(r'"[\x21\x23-\x7e]{1,256}"', etag) is not None,
                        "EXACT_AUTHENTICATED_COMPLETE_LOG_SELECTION")
                range_value = "bytes=%d-%d" % (start, end)
            argv.extend(["--include", "-H", "Accept-Encoding: identity", "-H", "Range: " + range_value])
            if etag is not None:
                argv.extend(["-H", "If-Match: " + etag])
        else:
            require(range_selection is None, "NO_RANGE_ON_METADATA")
        # Only fixed log responses may retain terminal escapes, and only privately.
        # gh owns redirects. --include renders its final response, not request or
        # intermediate redirect headers; --verbose is never enabled.
        if operation == "target-log" or ranged:
            argv.insert(2, "--allow-escape-sequences")
        request = owned.original(self.out / (name + ".request.original.json"), {
            "schema": "cherri-existing-failure-get-intent/1",
            "operation": operation, "method": "GET", "host": "api.github.com",
            "endpoint": endpoint, "argv": argv, "apiVersion": API_VERSION,
            "targetRunId": CFG["targetRunId"], "targetJobId": CFG["targetJobId"],
            "targetSource": SOURCE, "targetAttempt": 1,
            "allowanceSeconds": GET_SECONDS, "maximumResponseBytes": cap,
            "retryAllowed": False, "credentialValuesRetained": False,
            "finalCLIResponseHeadersRetained": ranged,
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


    def log_complete(self, token, source_snapshot):
        probe_wire = self.api_get("target-log-range-probe", token)
        probe_body, probe = parse_log_range(probe_wire, 0, 0)
        require(len(probe_body) == 1, "ONE_BYTE_PROBE")
        probe_stdout = dict(self.api_rows[-1]["stdout"])
        require(0 < probe["total"] <= MAX_LOG_COMPLETE_BYTES, "COMPLETE_LOG_EXCEEDS_ADMITTED_BOUND")
        selection = {"start": 0,
                     "end": probe["total"] - 1, "total": probe["total"], "etag": probe["etag"]}
        tail_wire = self.api_get("target-log-complete", token, selection)
        body, tail = parse_log_range(tail_wire, selection["start"], selection["end"],
                                    expected_total=probe["total"], expected_etag=probe["etag"])
        tail_stdout = dict(self.api_rows[-1]["stdout"])
        metadata = {"schema": "cherri-existing-failure-authenticated-complete-log/1",
                    "targetJobId": CFG["targetJobId"], "targetRunId": CFG["targetRunId"],
                    "probe": probe, "probeCLIStdout": probe_stdout,
                    "tail": tail, "tailCLIStdout": tail_stdout,
                    "representationUnchanged": True, "selectedTailReachesEOF": True,
                    "wholeLogObserved": tail["start"] == 0,
                    "selectedLogByteBound": MAX_LOG_COMPLETE_BYTES, "privateOriginalByteBound": MAX_PRIVATE_BYTES,
                    "originalLogNotReconstructed": True, "retryInvocations": 0}
        owned.original(self.out / "log-range-selection.original.json", metadata)
        known_tests = set()
        for name, row in source_snapshot["trackedPhysicalInputs"].items():
            if not name.endswith("_test.go"):
                continue
            raw = self.read(self.worktree / name)
            require(len(raw) == row["bytes"] and sha(raw) == row["sha256"], "PUBLIC_TEST_SOURCE_UNCHANGED")
            known_tests.update(match.decode("ascii") for match in
                               re.findall(rb"(?m)^func (Test[A-Za-z0-9_]+)\(", raw))
        require(known_tests, "SOURCE_DECLARED_PUBLIC_TEST_NAMES")
        return tail_failure_projection(body, tail, known_tests)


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
    if CFG["role"] == "failed-job-complete-log":
        endpoint = API_PREFIX + "/actions/jobs/" + str(CFG["targetJobId"]) + "/logs"
        plan["target-log-range-probe"] = (endpoint, MAX_JSON_BYTES)
        plan["target-log-complete"] = (endpoint, MAX_LOG_COMPLETE_BYTES + MAX_RANGE_HEADER_BYTES)
    elif CFG["role"] == "linux-failure":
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
    if CFG["role"] == "failed-job-complete-log":
        require((value.get("status") == "in_progress" and value.get("conclusion") is None) or
                (value.get("status") == "completed" and value.get("conclusion") == "failure"),
                "EXACT_PARENT_RUN_STATE_FOR_TERMINAL_FAILED_JOB")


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


def parse_log_range(raw, expected_start, expected_end, expected_total=None, expected_etag=None):
    require(type(raw) is bytes and type(expected_start) is int and type(expected_end) is int,
            "RANGE_RESPONSE_TYPES")
    first, newline, remaining = raw.partition(b"\n")
    require(newline and re.fullmatch(rb"HTTP/(?:1\.[01]|2\.0) 206(?: [\x20-\x7e]+)?",
                                    first.rstrip(b"\r")) is not None, "ACTUAL_PARTIAL_CONTENT_REQUIRED")
    headers_raw, separator, body = remaining.partition(b"\r\n\r\n")
    header_bytes = len(first) + 1 + len(headers_raw) + len(separator)
    require(separator and header_bytes <= MAX_RANGE_HEADER_BYTES, "BOUNDED_FINAL_RESPONSE_HEADERS")
    headers = {}
    for line in headers_raw.split(b"\r\n"):
        key, colon, value = line.partition(b":")
        require(colon and re.fullmatch(rb"[A-Za-z0-9-]{1,128}", key) is not None and
                all(32 <= byte <= 126 for byte in value), "FINAL_RESPONSE_HEADER_SHAPE")
        name, value = key.decode("ascii").lower(), value.strip().decode("ascii")
        require(name not in headers, "DUPLICATE_FINAL_RESPONSE_HEADER")
        headers[name] = value
    require(headers.get("content-encoding", "identity").lower() == "identity",
            "IDENTITY_LOG_REPRESENTATION")
    content_type = headers.get("content-type", "").split(";", 1)[0].strip().lower()
    require(content_type in ("text/plain", "application/octet-stream"),
            "BYTE_FAITHFUL_NON_JSON_LOG_CONTENT")
    require(not any(name in headers for name in ("location", "authorization", "proxy-authorization",
                                                 "set-cookie")), "NO_REDIRECT_OR_CREDENTIAL_HEADERS")
    match = re.fullmatch(r"bytes (0|[1-9][0-9]*)-(0|[1-9][0-9]*)/([1-9][0-9]*)",
                         headers.get("content-range", ""))
    require(match is not None, "EXACT_CONTENT_RANGE")
    start, end, total = (int(value) for value in match.groups())
    require(0 <= start <= end < total <= 9223372036854775807 and
            (start, end) == (expected_start, expected_end) and
            len(body) == end - start + 1 and
            headers.get("content-length") == str(len(body)), "EXACT_RANGE_BODY_AND_LENGTH")
    etag = headers.get("etag")
    require(type(etag) is str and re.fullmatch(r'"[\x21\x23-\x7e]{1,256}"', etag) is not None,
            "STRONG_LOG_ETAG")
    require(expected_total is None or total == expected_total, "LOG_TOTAL_CHANGED")
    require(expected_etag is None or etag == expected_etag, "LOG_ETAG_CHANGED")
    return body, {"start": start, "end": end, "total": total, "etag": etag,
                  "bytes": len(body), "sha256": sha(body), "bodyOffsetInCLIStdout": header_bytes,
                  "CLIStdoutBytes": len(raw), "CLIStdoutSHA256": sha(raw),
                  "renderedHeadersBytes": header_bytes, "renderedHeadersSHA256": sha(raw[:header_bytes]),
                  "finalHTTPStatusRenderedByCLI": 206, "rawWireHeadersClaimed": False,
                  "contentEncoding": "identity"}


def tail_failure_projection(raw, selection, known_tests):
    require(type(raw) is bytes and type(selection) is dict and type(known_tests) is set,
            "TAIL_PROJECTION_TYPES")
    require(len(raw) == selection["bytes"] and sha(raw) == selection["sha256"] and
            selection["end"] == selection["total"] - 1, "TAIL_PROJECTION_ORIGINAL")
    dropped = 0
    if selection["start"] != 0:
        newline = raw.find(b"\n")
        dropped = len(raw) if newline == -1 else newline + 1
    # Starting inside a UTF-8 character/line is possible. Discard exactly the
    # first selected line when the range starts after zero; retain its original
    # bytes in the encrypted stdout. Never replace malformed complete-line text.
    text = raw[dropped:].decode("utf-8", errors="strict")
    names, categories = set(), set()
    for line in text.splitlines():
        line = re.sub(r"\x1b\[[0-?]*[ -/]*[@-~]", "", line)
        line = re.sub(r"^\d{4}-\d\d-\d\dT\S+\s+", "", line)
        match = re.search(r"(?:^|\s)--- FAIL:\s+([^\s]+)\s+\([0-9.]+s\)", line)
        if match:
            categories.add("GO_TEST_FAILURE")
            root = match.group(1).split("/", 1)[0]
            if root in known_tests:
                names.add(root)
        if line.startswith("{"):
            try:
                value = json.loads(line)
            except ValueError:
                value = None
            if type(value) is dict and value.get("Action") == "fail":
                categories.add("GO_TEST_FAILURE")
                if type(value.get("Test")) is str:
                    root = value["Test"].split("/", 1)[0]
                    if root in known_tests:
                        names.add(root)
        if re.search(r"(?:^|\s)panic: test timed out after [0-9a-z.]+", line):
            categories.add("GO_TEST_TIMEOUT")
        elif re.search(r"(?:^|\s)panic:", line):
            categories.add("GO_PANIC")
        if "WARNING: DATA RACE" in line:
            categories.add("GO_DATA_RACE")
        if line.startswith("FAIL\t") or line == "FAIL":
            categories.add("GO_PACKAGE_FAILURE")
        if "[build failed]" in line:
            categories.add("GO_BUILD_FAILURE")
        if re.search(r"(?:^|\s)signal: killed(?:$|\s)", line):
            categories.add("GO_PROCESS_KILLED")
    require(len(names) <= 4096, "FAILED_TEST_IDENTIFIER_BOUND")
    return {"publicParentTestIdentifiers": sorted(names), "fixedFailureCategories": sorted(categories),
            "sourceDeclaredPublicParentNamesOnly": True, "privateSubtestNamesPublic": False,
            "rawFailureMessagesPublic": False, "tailRangeStart": selection["start"],
            "tailRangeEnd": selection["end"], "totalOriginalLogBytes": selection["total"],
            "selectedOriginalBytes": len(raw), "selectedOriginalSHA256": sha(raw),
            "discardedLeadingLineBytes": dropped, "completeSelectedLinesDecodedStrictly": True,
            "selectedTailReachesEOF": True, "wholeLogObserved": selection["start"] == 0,
            "firstOverallFailureClaimed": False, "noIdentifierDoesNotMeanNoFailure": True}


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
    # Admit bounded original bytes before creating either archive. A failed
    # read may still have useful complete metadata and partial response bytes.
    rows, omitted, total = [], [], 0
    enumeration_complete = True
    for path in sorted(owner.out.rglob("*")):
        owner.budget.check()
        info = path.lstat()
        name = path.relative_to(owner.out).as_posix()
        name_admitted = re.fullmatch(r"[A-Za-z0-9._/-]{1,256}", name) is not None
        if stat.S_ISDIR(info.st_mode) and not path.is_symlink():
            continue
        if len(rows) + len(omitted) >= MAX_PRIVATE_MEMBERS:
            enumeration_complete = False
            break
        reason, raw = None, None
        if not stat.S_ISREG(info.st_mode) or path.is_symlink():
            reason = "PRIVATE_MEMBER_TYPE"
        elif ".git" in Path(name).parts or not name_admitted or len(name.encode("utf-8")) > MAX_PRIVATE_NAME_BYTES:
            reason = "PRIVATE_MEMBER_NAME_BOUND"
        elif not 0 <= info.st_size <= MAX_FILE_BYTES:
            reason = "PRIVATE_MEMBER_SIZE_BOUND"
        elif total + info.st_size > MAX_PRIVATE_BYTES:
            reason = "PRIVATE_TOTAL_BYTE_BOUND"
        else:
            raw = owner.read(path)
            if type(token) is str and token.encode() in raw:
                reason = "TOKEN_IN_ORIGINALS"
        if reason is not None:
            omitted.append({"name": name if name_admitted else None,
                            "nameSHA256": sha(name.encode("utf-8")), "bytes": info.st_size,
                            "reason": reason})
            continue
        rows.append({"name": name, "bytes": len(raw), "sha256": sha(raw)})
        total += len(raw)
    all_admitted = not omitted and enumeration_complete
    manifest = (json.dumps({"schema": "cherri-existing-failure-private-originals/1",
        "repository": REPOSITORY, "targetSource": SOURCE,
        "targetRunId": CFG["targetRunId"], "targetAttempt": 1, "targetJobId": CFG["targetJobId"],
        "files": rows, "totalBytes": total, "omittedOriginals": omitted,
        "originalEnumerationComplete": enumeration_complete,
        "allOriginalMembersAdmitted": all_admitted},
        sort_keys=True, separators=(",", ":")) + "\n").encode()
    require(len(manifest) <= MAX_PRIVATE_MANIFEST_BYTES, "PRIVATE_MANIFEST_BOUND")
    stored_envelope_bytes = total + len(manifest) + 22 + sum(
        76 + 2 * len(name.encode("utf-8"))
        for name in [row["name"] for row in rows] + ["manifest.original.json"])
    require(stored_envelope_bytes <= encryption.ARCHIVE_LIMIT, "ADMITTED_STORED_ARCHIVE_ENVELOPE")

    def encode_originals(method):
        buffer = io.BytesIO()
        with zipfile.ZipFile(buffer, "w", compression=method, allowZip64=False) as archive:
            for row in rows:
                owner.budget.check()
                raw = owner.read(owner.out / row["name"])
                require(len(raw) == row["bytes"] and sha(raw) == row["sha256"],
                        "ADMITTED_ORIGINAL_BYTES_UNCHANGED")
                archive.writestr(row["name"], raw)
            archive.writestr("manifest.original.json", manifest)
        return buffer.getvalue()

    encoded = encode_originals(zipfile.ZIP_DEFLATED)
    compression_method = "ZIP_DEFLATED"
    if len(encoded) > encryption.ARCHIVE_LIMIT:
        # Same bytes, order and manifest, without a compression-ratio assumption.
        # This adds no HTTP request, producer run or new source acquisition.
        encoded = encode_originals(zipfile.ZIP_STORED)
        require(len(encoded) == stored_envelope_bytes, "EXACT_STORED_ARCHIVE_ENVELOPE")
        compression_method = "ZIP_STORED"
    require(0 < len(encoded) <= encryption.ARCHIVE_LIMIT, "EXACT_ENCRYPTION_ARCHIVE_BOUND")
    with zipfile.ZipFile(io.BytesIO(encoded)) as check:
        require(check.namelist() == [r["name"] for r in rows] + ["manifest.original.json"] and
                check.testzip() is None, "ZIP_MEMBER_AND_CRC_CLOSURE")
        for row in rows:
            raw = check.read(row["name"])
            require(len(raw) == row["bytes"] and sha(raw) == row["sha256"], "ZIP_ORIGINAL_BYTES")
        require(check.read("manifest.original.json") == manifest, "ZIP_MANIFEST_EXACT")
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
            "compressionMethod": compression_method, "storedEnvelopeBytes": stored_envelope_bytes,
            "compressionFallbackUsed": compression_method == "ZIP_STORED",
            "allOriginalMembersAdmitted": all_admitted, "omittedMemberCount": len(omitted),
            "originalEnumerationComplete": enumeration_complete, "omissionDetailsPrivate": True,
            "privateOriginalByteBound": MAX_PRIVATE_BYTES, "archiveByteBound": encryption.ARCHIVE_LIMIT,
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
        ("existing_failure_original651", "encryption_original.py", 69840,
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
    require(encryption.ARCHIVE_LIMIT == 63 * 1024 * 1024 + 896 * 1024 and
            encryption.METADATA_LIMIT == 64 * 1024 and
            encryption.RECIPIENT_SHA256 == RECIPIENT_SHA256,
            "ENCRYPTION_CRYPTO_RECIPIENT_AND_FINITE_ARCHIVE_PROFILE")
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
        "originalHelpersModified": True,
        "modifiedHelperScope": "encryption_original.py ARCHIVE_LIMIT only; crypto/process/recipient definitions unchanged",
    })
    return encryption


def main():
    require(len(sys.argv) == 1 and CFG["role"] in ("linux-failure", "pages-annotations", "failed-job-complete-log"),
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
            if CFG["role"] == "failed-job-complete-log":
                projection = owner.log_complete(token, before_source)
            elif CFG["role"] == "linux-failure":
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
                    "targetRunStatus": run.get("status") if isinstance(run, dict) else None,
                    "targetRunConclusion": run.get("conclusion") if isinstance(run, dict) else None,
                    "targetLogScope": "Complete log of the fixed completed failed job only, if within the admitted 48 MiB bound",
                    "wholeRunCompletionClaimed": False,
                    "wholeLogObserved": bool(projection and projection.get("wholeLogObserved")),
                    "firstOverallFailureClaimed": False,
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
                    require(sealed["allOriginalMembersAdmitted"], "PRIVATE_ORIGINAL_ADMISSION_INCOMPLETE")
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
                    summary_raw = (json.dumps(summary, sort_keys=True, indent=2) + "\n").encode()
                    require(len(summary_raw) <= MAX_JSON_BYTES, "BOUNDED_PUBLIC_SUMMARY")
                    summary_pin = owned.original(public / "summary.json", summary_raw)
        print(json.dumps({"summary": summary_pin, "status": summary["status"],
                          "publicProjection": projection}, sort_keys=True), flush=True)
        return 0 if summary["status"] == "READ_COMPLETE_AND_SEALED" else 1


if __name__ == "__main__":
    raise SystemExit(main())
