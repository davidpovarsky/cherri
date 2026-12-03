"""One fixed GitHub API request under the unchanged 467 process owner."""
import base64
import hashlib
import http.client
import json
import os
import re
import ssl
import sys
import time
from urllib.parse import quote

FINAL_IMPLEMENTATION = "4aace84dcaac750db0b2b239798399b5066f93d9"
FINAL_REF = "agent/cherri-p10r15-debug-export-docs-20261202"
SOURCE = FINAL_IMPLEMENTATION
SOURCE_BRANCH = FINAL_REF
REPOSITORY = "davidpovarsky/cherri"
API_HOST = "api.github.com"
API_PREFIX = "/repos/" + REPOSITORY
API_VERSION = "2026-03-10"
TOKEN_VARIABLE = "CHERRI_FINAL_IOS_TOKEN"
MAX_RESPONSE_BYTES = 1048576
GET_SECONDS = 20
POST_SECONDS = 30
OPERATIONS = ("source-ref", "source-commit", "workflow-file", "workflow-info", "dispatch")


class RequestRejected(Exception):
    def __init__(self, code):
        self.code = code
        super().__init__(code)


def require(condition, code):
    if not condition:
        raise RequestRejected(code)


def plan(operation):
    require(type(SOURCE) is str and re.fullmatch(r"[a-f0-9]{40}", SOURCE) is not None,
            "FINAL_IMPLEMENTATION_UNBOUND")
    require(type(SOURCE_BRANCH) is str and
            re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._/-]{0,180}", SOURCE_BRANCH) is not None and
            not SOURCE_BRANCH.startswith("refs/") and not SOURCE_BRANCH.endswith(("/", ".", ".lock")) and
            ".." not in SOURCE_BRANCH and "//" not in SOURCE_BRANCH, "FINAL_REF_UNBOUND_OR_INVALID")
    paths = {
        "source-ref": API_PREFIX + "/git/ref/heads/" + quote(SOURCE_BRANCH, safe="/"),
        "source-commit": API_PREFIX + "/git/commits/" + SOURCE,
        "workflow-file": API_PREFIX + "/contents/.github/workflows/cherri-ios27-shortcuts-simulator-qa.yml?ref=" + SOURCE,
        "workflow-info": API_PREFIX + "/actions/workflows/cherri-ios27-shortcuts-simulator-qa.yml",
        "dispatch": API_PREFIX + "/actions/workflows/cherri-ios27-shortcuts-simulator-qa.yml/dispatches",
    }
    require(operation in paths, "FIXED_OPERATION")
    body = (json.dumps({"ref": SOURCE_BRANCH, "inputs": {'verify_local_ocr': False, 'probe_level': 'full', 'device_profile': 'ipad-default', 'sample_id': 'qa-file-archive-zip-diagnostic', 'capture_full_editor': True, 'max_editor_pages': '20', 'require_runtime': True, 'upload_sanitized_artifacts': True}},
                       sort_keys=True, separators=(",", ":")) + "\n").encode() if operation == "dispatch" else b""
    return ("POST" if operation == "dispatch" else "GET"), paths[operation], body


def main():
    started = time.monotonic()
    conn = None
    token = None
    operation = None
    method = path = None
    request_body = b""
    request_invoked = False
    response_status = None
    response_body = b""
    error = None
    try:
        require(len(sys.argv) == 2 and sys.argv[1] in OPERATIONS, "FIXED_ONE_REQUEST_ARGUMENT")
        operation = sys.argv[1]
        method, path, request_body = plan(operation)
        token = os.environ.pop(TOKEN_VARIABLE, None)
        require(type(token) is str and re.fullmatch(r"[\x21-\x7e]{20,4096}", token) is not None,
                "MANAGED_TOKEN_REQUIRED")
        # Fixed host, verified TLS, no proxy, redirects, auth negotiation or retries.
        # The unchanged 467 parent enforces the absolute process deadline.
        conn = http.client.HTTPSConnection(API_HOST, 443,
            timeout=POST_SECONDS if method == "POST" else GET_SECONDS,
            context=ssl.create_default_context())
        headers = {"Accept": "application/vnd.github+json", "Accept-Encoding": "identity",
                   "Authorization": "Bearer " + token, "X-GitHub-Api-Version": API_VERSION,
                   "User-Agent": "cherri-final-ios-dispatch-original"}
        if method == "POST":
            headers["Content-Type"] = "application/json"
        request_invoked = True
        conn.request(method, path, body=request_body if method == "POST" else None, headers=headers)
        response = conn.getresponse()
        response_status = response.status
        response_body = response.read(MAX_RESPONSE_BYTES + 1)
        require(len(response_body) <= MAX_RESPONSE_BYTES, "BOUNDED_API_RESPONSE")
        require(token.encode() not in response_body, "RESPONSE_SECRET_NOT_RETAINED")
    except BaseException as failure:
        error = {"type": type(failure).__name__,
                 "code": failure.code if isinstance(failure, RequestRejected) else "HTTP_TRANSPORT_EXCEPTION"}
        response_body = b""
    finally:
        if conn is not None:
            try:
                conn.close()
            except BaseException:
                if error is None:
                    error = {"type": "CloseError", "code": "HTTP_CONNECTION_CLOSE"}
    record = {
        "schema": "cherri-final-ios-http-original/1", "operation": operation,
        "method": method, "host": API_HOST, "path": path, "apiVersion": API_VERSION,
        "requestBodyBytes": len(request_body), "requestBodySHA256": hashlib.sha256(request_body).hexdigest(),
        "requestInvoked": request_invoked, "requestCount": 1 if request_invoked else 0,
        "responseStatus": response_status, "responseBytes": len(response_body),
        "responseSHA256": hashlib.sha256(response_body).hexdigest(),
        "responseBase64": base64.b64encode(response_body).decode("ascii"),
        "elapsedSeconds": time.monotonic() - started, "redirectsFollowed": 0, "retries": 0,
        "error": error, "credentialOrEnvironmentRecorded": False,
    }
    serialized = json.dumps(record, sort_keys=True, separators=(",", ":"))
    if token is not None and token in serialized:
        return 2
    token = None
    print(serialized, flush=True)
    return 0 if error is None else 1


if __name__ == "__main__":
    raise SystemExit(main())
