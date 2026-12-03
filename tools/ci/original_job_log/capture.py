"""Read one already-completed job's original log; never execute its tests.

This is a NEW, finite delivery route, not a replay or a replacement acceptance
receipt. The fixed job remains a failure. Authentication is used only for the
GitHub API request, never forwarded to the download redirect or recorded.
"""
from pathlib import Path
import hashlib
import importlib.util
import json
import os
import re
import resource
import stat
import sys
import time
import urllib.error
import urllib.parse
import urllib.request


REPOSITORY = "davidpovarsky/cherri"
BRANCH = "probe/cherri-p10r15-original-linux-log-855-20261203"
TARGET = {
    "id": 144275719896,
    "run_id": 47112799247,
    "run_attempt": 1,
    "head_sha": "8556248d43dafd1c180ecb0858cf7199ab92bf8d",
    "head_branch": "agent/cherri-p10r15-canonical56-report-k1-c4877c6f-20261203",
    "name": "build-test-linux",
    "status": "completed",
    "conclusion": "failure",
}
PROFILE = {
    "origin": "new-bounded-original-log-delivery-20261203",
    "wholeSeconds": 180,
    "metadataSeconds": 20,
    "logSeconds": 90,
    "localCommandSeconds": 5,
    "cleanupSeconds": 8,
    "finalReserveSeconds": 20,
    "socketSeconds": 15,
    "metadataBytes": 2 * 1024 * 1024,
    "logBytes": 128 * 1024 * 1024,
    "stderrBytes": 1024 * 1024,
    "retries": 0,
    "allowedDownloadRedirects": 1,
}
HELPER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
SOURCE_PATHS = (
    ".github/workflows/p10r15-original-linux-job-log.yml",
    "tools/ci/original_job_log/capture.py",
    "tools/ci/original_job_log/owned_source_process.py",
)
HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]


def read_regular(path, maximum):
    s = path.lstat()
    if not stat.S_ISREG(s.st_mode) or s.st_size > maximum:
        raise ValueError("REGULAR_BOUNDED_INPUT_REQUIRED")
    raw = path.read_bytes()
    if len(raw) != s.st_size:
        raise ValueError("INPUT_CHANGED_DURING_READ")
    return raw


def load_helper():
    path = HERE / "owned_source_process.py"
    raw = read_regular(path, 32768)
    if hashlib.sha256(raw).hexdigest() != HELPER_SHA256:
        raise ValueError("ORIGINAL_OWNER_HELPER_MISMATCH")
    spec = importlib.util.spec_from_file_location("cherri_original_log_owner", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def route_identity():
    expected = {
        "GITHUB_REPOSITORY": REPOSITORY,
        "GITHUB_EVENT_NAME": "create",
        "GITHUB_REF": "refs/heads/" + BRANCH,
        "GITHUB_RUN_ATTEMPT": "1",
    }
    if any(os.environ.get(k) != v for k, v in expected.items()):
        raise ValueError("FIXED_CONTROLLER_EVENT_REQUIRED")
    run_id = os.environ.get("GITHUB_RUN_ID", "")
    sha = os.environ.get("GITHUB_SHA", "")
    if not run_id.isdecimal() or not re.fullmatch(r"[0-9a-f]{40}", sha):
        raise ValueError("CONTROLLER_IDENTITY_REQUIRED")
    if not os.environ.get("GH_TOKEN"):
        raise ValueError("EXISTING_ACTIONS_TOKEN_REQUIRED")
    return {"runId": int(run_id), "runAttempt": 1, "source": sha,
            "repository": REPOSITORY, "ref": expected["GITHUB_REF"]}


def evidence_path(identity):
    parent = Path(os.environ["RUNNER_TEMP"]).resolve(strict=True)
    return parent / ("cherri-original-linux-log-" + str(identity["runId"]) + "-1")


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, request, fp, code, message, headers, new_url):
        return None


def request_original(kind):
    """One parent-owned child: raw body only on stdout, safe terminal sidecar."""
    identity = route_identity()
    output = evidence_path(identity)
    if not output.is_dir() or output.is_symlink():
        raise ValueError("PARENT_RESERVED_OUTPUT_REQUIRED")
    if kind not in ("metadata", "log"):
        raise ValueError("FIXED_REQUEST_KIND_REQUIRED")
    limit = PROFILE["metadataBytes" if kind == "metadata" else "logBytes"]
    endpoint = "https://api.github.com/repos/" + REPOSITORY + "/actions/jobs/" + str(TARGET["id"])
    if kind == "log":
        endpoint += "/logs"
    # Ignore proxy configuration; do not disclose the API token to a proxy or
    # the signed storage URL. Each open is GET, with no retry or pagination.
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())
    headers = {"Accept": "application/vnd.github+json", "Accept-Encoding": "identity",
               "X-GitHub-Api-Version": "2026-03-10", "User-Agent": "cherri-original-log-custody",
               "Authorization": "Bearer " + os.environ["GH_TOKEN"]}
    row = {"kind": kind, "target": TARGET, "startedAt": owner.utc(),
           "status": "FAILED", "requestsStarted": 0, "redirectsFollowed": 0,
           "redirectAuthorizationForwarded": False, "stdoutBytes": 0,
           "stdoutSHA256": None, "error": None}
    response = None
    digest = hashlib.sha256()
    try:
        row["requestsStarted"] += 1
        try:
            response = opener.open(urllib.request.Request(endpoint, headers=headers, method="GET"),
                                   timeout=PROFILE["socketSeconds"])
        except urllib.error.HTTPError as error:
            if kind != "log" or error.code != 302:
                raise
            location = error.headers.get("Location", "")
            row["initialStatus"] = error.code
            error.close()
            parsed = urllib.parse.urlsplit(location)
            if (parsed.scheme != "https" or not parsed.hostname or parsed.username is not None
                    or parsed.password is not None or parsed.port not in (None, 443) or parsed.fragment):
                raise ValueError("INVALID_GITHUB_DOWNLOAD_REDIRECT")
            row["redirectsFollowed"] = 1
            row["requestsStarted"] += 1
            # A new request with no API Authorization header. The opaque signed
            # URL stays only in memory and is never serialized into an artifact.
            response = opener.open(urllib.request.Request(location, headers={
                "Accept-Encoding": "identity", "User-Agent": "cherri-original-log-custody"},
                method="GET"), timeout=PROFILE["socketSeconds"])
        row["finalStatus"] = response.status
        if response.status != 200 or (kind == "log" and row["redirectsFollowed"] != 1):
            raise ValueError("ORIGINAL_RESPONSE_STATUS_REQUIRED")
        encoding = response.headers.get("Content-Encoding", "identity").lower()
        if encoding != "identity":
            raise ValueError("UNTRANSFORMED_RESPONSE_REQUIRED")
        length = response.headers.get("Content-Length")
        row["contentLength"] = int(length) if length is not None else None
        row["contentType"] = response.headers.get("Content-Type")
        if row["contentLength"] is not None and not 0 <= row["contentLength"] <= limit:
            raise ValueError("RESPONSE_EXCEEDS_NEW_ROUTE_LIMIT")
        while True:
            chunk = response.read(min(1024 * 1024, limit - row["stdoutBytes"] + 1))
            if not chunk:
                break
            if row["stdoutBytes"] + len(chunk) > limit:
                raise ValueError("RESPONSE_EXCEEDS_NEW_ROUTE_LIMIT")
            sys.stdout.buffer.write(chunk)
            digest.update(chunk)
            row["stdoutBytes"] += len(chunk)
        sys.stdout.buffer.flush()
        if row["contentLength"] is not None and row["stdoutBytes"] != row["contentLength"]:
            raise ValueError("INCOMPLETE_RESPONSE_BODY")
        if row["stdoutBytes"] == 0:
            raise ValueError("EMPTY_ORIGINAL_RESPONSE")
        row["stdoutSHA256"] = digest.hexdigest()
        row["status"] = "PASS_ORIGINAL_BODY"
    except BaseException as error:
        # Exception strings may include a signed URL. Preserve type/status only.
        row["error"] = {"type": type(error).__name__,
                        "httpStatus": error.code if isinstance(error, urllib.error.HTTPError) else None}
    finally:
        if response is not None:
            response.close()
        row["finishedAt"] = owner.utc()
        owner.original(output / (kind + ".http.original.json"), row)
    return 0 if row["status"] == "PASS_ORIGINAL_BODY" else 1


def source_snapshot():
    answer = {}
    for relative in SOURCE_PATHS:
        path = ROOT / relative
        raw = read_regular(path, 65536)
        s = path.stat()
        answer[relative] = {"bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest(),
                            "mode": stat.S_IMODE(s.st_mode), "mtimeNS": s.st_mtime_ns}
    return answer


def main():
    identity = route_identity()
    output = evidence_path(identity)
    output.mkdir(mode=0o700, exist_ok=False)
    row = {"schema": "cherri-existing-job-original-log-capture/1", "controller": identity,
           "target": TARGET, "profile": PROFILE, "startedAt": owner.utc(), "status": "FAILED",
           "processes": [], "failures": [], "testReplays": 0, "acceptanceCredit": False,
           "compilerSourceChanged": False, "logCaptured": False}
    # The finite file-size ceiling is inherited by every owned child. It applies
    # only to this new delivery process, never to the original test run.
    resource.setrlimit(resource.RLIMIT_FSIZE, (PROFILE["logBytes"], PROFILE["logBytes"]))
    budget = owner.WholeBudget(PROFILE["wholeSeconds"], PROFILE["cleanupSeconds"],
                               PROFILE["finalReserveSeconds"])
    accepted = output / "result.original.json"
    promoted = None

    def late():
        return budget.cancel_signal is not None or budget.alarm_fired or time.monotonic() >= budget.deadline

    def demote():
        nonlocal promoted
        if promoted is not None:
            if hashlib.sha256(accepted.read_bytes()).hexdigest() != promoted:
                raise ValueError("PROMOTED_RECEIPT_CHANGED")
            rejected = output / "result.terminal-unaccepted.original.json"
            if rejected.exists():
                raise ValueError("TERMINAL_REFUSAL_ALREADY_PRESENT")
            with budget.defer():
                accepted.rename(rejected)
                promoted = None

    try:
        with budget:
            try:
                before = source_snapshot()
                row["sourceBefore"] = before
                source_dir = output / "controller-source"
                source_dir.mkdir()
                for relative in SOURCE_PATHS:
                    destination = source_dir / relative
                    destination.parent.mkdir(parents=True, exist_ok=True)
                    owner.original(destination, (ROOT / relative).read_bytes())
                owner.original(output / "request.original.json", {
                    "controller": identity, "target": TARGET, "profile": PROFILE,
                    "helperSHA256": HELPER_SHA256, "source": before})
                env = {k: v for k, v in os.environ.items()
                       if k not in {"GH_DEBUG", "DEBUG", "GIT_TRACE", "GIT_CURL_VERBOSE", "PYTHONPATH", "PYTHONHOME"}}

                def execute(name, argv, seconds, maximum):
                    def monitor():
                        for stream, cap in (("stdout", maximum), ("stderr", PROFILE["stderrBytes"])):
                            path = output / (name + "." + stream + ".original")
                            if path.exists() and path.stat().st_size > cap:
                                raise owner.OwnerAbort("NEW_ROUTE_STREAM_LIMIT")
                    process = owner.run_owned(argv, cwd=ROOT, env=env, output=output, name=name,
                                              budget=budget, seconds=seconds, monitor=monitor)
                    row["processes"].append(process)
                    owner.require_success(process)
                    if any(not process[k].get("complete") for k in ("stdout", "stderr")):
                        raise ValueError("INCOMPLETE_PROCESS_STREAM")
                    monitor()
                    return process

                execute("controller-head", ["/usr/bin/git", "rev-parse", "HEAD"],
                        PROFILE["localCommandSeconds"], 128)
                if (output / "controller-head.stdout.original").read_text().strip() != identity["source"]:
                    raise ValueError("CONTROLLER_HEAD_MISMATCH")
                execute("metadata", [sys.executable, "-I", "-B", str(Path(__file__).resolve()), "--request", "metadata"],
                        PROFILE["metadataSeconds"], PROFILE["metadataBytes"])
                metadata = json.loads((output / "metadata.stdout.original").read_bytes())
                if any(metadata.get(k) != v for k, v in TARGET.items()):
                    raise ValueError("ORIGINAL_TARGET_JOB_MISMATCH")
                failures = [step for step in metadata.get("steps", []) if step.get("conclusion") == "failure"]
                if len(failures) != 1 or failures[0].get("name") != "Ordinary Go package suite":
                    raise ValueError("ORIGINAL_FAILED_STEP_MISMATCH")
                process = execute("log", [sys.executable, "-I", "-B", str(Path(__file__).resolve()), "--request", "log"],
                                  PROFILE["logSeconds"], PROFILE["logBytes"])
                for kind in ("metadata", "log"):
                    http = json.loads(read_regular(output / (kind + ".http.original.json"), 32768))
                    capture = next(p for p in row["processes"] if p["name"] == kind)
                    if (http["status"] != "PASS_ORIGINAL_BODY" or http["target"] != TARGET
                            or http["stdoutBytes"] != capture["stdout"]["bytes"]
                            or http["stdoutSHA256"] != capture["stdout"]["sha256"]
                            or http["redirectAuthorizationForwarded"] is not False):
                        raise ValueError("ORIGINAL_HTTP_STREAM_JOIN_FAILED")
                execute("controller-status", ["/usr/bin/git", "status", "--porcelain=v1", "--untracked-files=all"],
                        PROFILE["localCommandSeconds"], PROFILE["metadataBytes"])
                if (output / "controller-status.stdout.original").read_bytes():
                    raise ValueError("CONTROLLER_SOURCE_NOT_CLEAN")
                row["sourceAfter"] = source_snapshot()
                if row["sourceAfter"] != before:
                    raise ValueError("CONTROLLER_INPUT_CHANGED")
                row["log"] = process["stdout"]
                row["logCaptured"] = True
                row["status"] = "PASS_ORIGINAL_LOG_DELIVERY_ONLY"
            except BaseException as error:
                row["failures"].append({"type": type(error).__name__, "message": str(error)})
            finally:
                with budget.finalizing():
                    row["freshGroups"] = [owner.group_observation(p["pgid"]) for p in row["processes"]
                                          if p.get("pgid") is not None]
                    if any(group["live"] is not False for group in row["freshGroups"]):
                        row["status"] = "FAILED"
                        row["failures"].append({"type": "Ownership", "message": "LIVE_OR_UNKNOWN_GROUP"})
                    row["finishedAt"] = owner.utc()
                    row["elapsedSeconds"] = time.monotonic() - budget.started
                    row["cancelSignal"] = budget.cancel_signal
                    if budget.alarm_fired or budget.cancel_signal or row["elapsedSeconds"] >= PROFILE["wholeSeconds"]:
                        row["status"] = "FAILED"
                    provisional = output / "result.provisional-unaccepted.original.json"
                    owner.original(provisional, row)
                    provisional_sha256 = hashlib.sha256(provisional.read_bytes()).hexdigest()
                    if late():
                        return 1
                    with budget.defer():
                        provisional.rename(accepted)
                        promoted = provisional_sha256
                    if late():
                        demote()
                        return 1
        if late():
            demote()
            return 1
        return 0 if row["status"] == "PASS_ORIGINAL_LOG_DELIVERY_ONLY" else 1
    except BaseException:
        demote()
        raise


if __name__ == "__main__":
    owner = load_helper()
    if len(sys.argv) == 3 and sys.argv[1] == "--request":
        raise SystemExit(request_original(sys.argv[2]))
    if len(sys.argv) != 1:
        raise SystemExit("FIXED_ENTRYPOINT_REQUIRED")
    raise SystemExit(main())
