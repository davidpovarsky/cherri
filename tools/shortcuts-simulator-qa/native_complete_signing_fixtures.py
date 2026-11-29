"""Replay the ten actual original BRG26 signing entrypoint records.

No remote request is made here. Genuine original Go PASS events, full uploads,
provider bodies, current B plists and returned AEA1 bytes are all retained.
Structural AEA1 verification remains distinct from Apple validation/import/run.
"""
from __future__ import annotations

import base64
from email import policy
from email.parser import BytesParser
import json
from pathlib import Path
import re
from typing import Any
from urllib.parse import urlparse

import native_explicit_signing_fixtures as original
from native_complete_cohort_observation import exact, instant, keys, require
from native_go_fixture_stream import _decoded, _json, parse_complete_exports, sha

PARENT = "TestP15NativeCompleteSigningLive"
VARIANTS = ("bytes.multipart", "bytes.json", "file.multipart", "file.json", "mobile")
CASE_BY_TEST = {PARENT + "/" + dialect + "/" + variant: (dialect, variant)
                for dialect in ("v2", "legacy") for variant in VARIANTS}
REQUIRED_EVENTS = frozenset((PARENT, *CASE_BY_TEST))
EXPORT_COMMAND_PREFIX = ("go", "test", "-json", "-count=1")
# The ten live calls need their own reviewed finite Go/owner timeout. No 53/3
# timeout is inherited here, and no live invocation is performed by this parser.
EXPORT_SELECTOR = "^" + PARENT + "$"
MARKER_TEXT = "P15_NATIVE_COMPLETE_SIGNING"
MARKER = re.compile(r"^\s*p15_native_complete_signing_test.go:[0-9]+: "
                    r"P15_NATIVE_COMPLETE_SIGNING sha256=([0-9a-f]{64}) "
                    r"bytes=([1-9][0-9]*) base64=([A-Za-z0-9+/]+={0,2})$")
PROVIDERS = {
    "multipart": ("Shortcuty Sign", "https://sign.shortcuty.app/api/v1/sign?response=json"),
    "json": ("RoutineHub HubSign", "https://hubsign.routinehub.services/sign"),
}
RECORD_KEYS = frozenset((
    "schema", "requirement", "caseId", "dialect", "variant", "buildProfile",
    "originalProductionTest", "originalHelper", "originalGraphOracle",
    "sourceAuthorityPath", "sourceAuthoritySha256", "sourceAuthorities",
    "compilerSource", "processId", "attemptNonce", "api", "protocol", "serviceName",
    "serviceURL", "observationBoundary", "httpRedirectChainObserved",
    "originalHTTPTimeoutSeconds", "originalIPv4FallbackPreserved", "newRetryPolicy",
    "startedUTC", "status", "staleStateCompileOrder", "entrypointCompilesCurrentAgain",
    "earlierName", "currentName", "earlierSource", "currentSource", "earlierUnsigned",
    "initialCurrentUnsigned", "ambientUnsigned", "ambientInputBasename",
    "ambientOutputBasename", "ambientBasename", "ambientWorkflowName",
    "explicitInputBasename", "explicitOutputBasename", "existingDestination",
    "staleAmbientVerifiedBeforeEntry", "directoryBefore", "expectedObservations",
    "liveSigningExecuted", "appleSignatureValidated", "shortcutImported",
    "nativeExecuted", "formalAcceptanceGranted", "entrypointInvoked", "currentUnsigned",
    "signedArtifact", "directoryAfter", "verificationTier",
    "sourceAndOriginalInputsPreserved", "onlyExplicitDestinationReplaced",
    "requestAttempts", "droppedObservations", "finishedUTC", "testFailed",
))
ATTEMPT_KEYS = frozenset((
    "index", "method", "targetURL", "transport", "requestContentType", "requestBody",
    "requestBytesObserved", "responseStatus", "responseContentType", "responseBody",
    "responseBytesObserved", "responseURLMatchesTarget", "tlsVerified", "tlsServerName",
    "errorType", "startedUTC", "finishedUTC", "bodyCopiesComplete",
))


def blob(value: Any, limit: int) -> bytes:
    keys(value, {"base64", "sha256", "bytes"}, "LIVE_SIGNING_BLOB")
    return _decoded(value["base64"], value["bytes"], value["sha256"], limit)


def _upload(content_type: str, raw: bytes, protocol: str) -> tuple[str, bytes]:
    if protocol == "json":
        require(content_type == "application/json", "LIVE_SIGNING_JSON_CONTENT_TYPE")
        value = _json(raw)
        keys(value, {"shortcutName", "shortcut"}, "LIVE_SIGNING_JSON_KEYS")
        require(all(type(item) is str for item in value.values()), "LIVE_SIGNING_JSON_STRINGS")
        # The producer separately verifies Go's exact JSON encoding. Decode the
        # same original bytes without rewriting or accepting duplicate keys.
        return value["shortcutName"], value["shortcut"].encode("utf-8")
    require(protocol == "multipart" and "\r" not in content_type and "\n" not in content_type,
            "LIVE_SIGNING_MULTIPART_CONTENT_TYPE")
    message = BytesParser(policy=policy.default).parsebytes(
        b"Content-Type: " + content_type.encode("ascii") + b"\r\nMIME-Version: 1.0\r\n\r\n" + raw)
    require(not message.defects and message.get_content_type() == "multipart/form-data",
            "LIVE_SIGNING_MULTIPART_ENVELOPE")
    boundary = message.get_boundary()
    require(type(boundary) is str and boundary
            and raw.startswith(("--" + boundary + "\r\n").encode())
            and raw.endswith(("\r\n--" + boundary + "--\r\n").encode())
            and message.preamble is None and message.epilogue in (None, ""),
            "LIVE_SIGNING_MULTIPART_COMPLETE")
    parts = list(message.iter_parts())
    require(len(parts) == 1 and not parts[0].defects, "LIVE_SIGNING_MULTIPART_PART_COUNT")
    part = parts[0]
    require(part.get_content_disposition() == "form-data"
            and part.get_param("name", header="content-disposition") == "file"
            and part.get_content_type() == "application/octet-stream"
            and len(list(part.raw_items())) == 2
            and set(part.keys()) == {"Content-Disposition", "Content-Type"}, "LIVE_SIGNING_MULTIPART_FILE")
    name = part.get_filename()
    payload = part.get_payload(decode=True)
    require(type(name) is str and name and type(payload) is bytes, "LIVE_SIGNING_UPLOAD")
    return name, payload


def _response(attempt: dict[str, Any], signed: bytes, target: str) -> None:
    require(attempt["responseStatus"] == 200 and type(attempt["responseStatus"]) is int
            and attempt["errorType"] == "" and attempt["responseURLMatchesTarget"] is True
            and attempt["tlsVerified"] is True and attempt["tlsServerName"] == urlparse(target).hostname,
            "LIVE_SIGNING_REAL_TLS_RESPONSE")
    body = blob(attempt["responseBody"], 16 * 1024 * 1024)
    if "application/json" in attempt["responseContentType"].lower():
        value = _json(body)
        require(type(value) is dict and value.get("success") is True and type(value.get("file")) is dict,
                "LIVE_SIGNING_PROVIDER_JSON")
        file = value["file"]
        encoded = file.get("content_base64")
        require(type(encoded) is str, "LIVE_SIGNING_RESPONSE_BASE64")
        try:
            decoded = base64.b64decode(encoded, validate=True)
        except ValueError as error:
            raise original.FixtureRejected("LIVE_SIGNING_RESPONSE_BASE64") from error
        require(decoded == signed, "LIVE_SIGNING_PROVIDER_RETURNED_SAME_BYTES")
        checksum = file.get("signed_sha256", "")
        require(type(checksum) is str and (not checksum or checksum.strip().lower() == sha(signed)),
                "LIVE_SIGNING_PROVIDER_CHECKSUM")
    else:
        require(body == signed, "LIVE_SIGNING_BINARY_RETURNED_SAME_BYTES")


def collect_live_signing(raw: bytes, digest: str, *, root: Path, compiler_commit: str,
                         attempt_nonce: str, test_process_pid: int) -> dict[str, dict[str, Any]]:
    require(re.fullmatch(r"[0-9a-f]{40}", compiler_commit) is not None
            and re.fullmatch(r"[0-9a-f]{32}", attempt_nonce) is not None
            and attempt_nonce != "0" * 32 and type(test_process_pid) is int and test_process_pid > 1,
            "LIVE_SIGNING_OWNED_CONTEXT")

    def validate(value: Any, case: tuple[str, str]) -> dict[str, Any]:
        keys(value, RECORD_KEYS, "LIVE_SIGNING_RECORD_SCHEMA")
        mode, variant = case
        api, protocol = ("mobile", "multipart") if variant == "mobile" else tuple(variant.split("."))
        parent = {"bytes": original.ORIGINAL_PARENTS[0], "file": original.ORIGINAL_PARENTS[1],
                  "mobile": original.ORIGINAL_PARENTS[2]}[api]
        name, target = PROVIDERS[protocol]
        fixed = {
            "schema": "cherri-native-complete-signing/1", "requirement": "BRG26",
            "caseId": mode, "dialect": mode, "variant": variant, "buildProfile": "debug",
            "originalProductionTest": parent, "originalHelper": "p15BRG26StaleState",
            "originalGraphOracle": "p15BRG26NativeLiteral", "sourceAuthorityPath": original.AUTHORITY_PATH,
            "sourceAuthoritySha256": original.AUTHORITY_SHA, "compilerSource": compiler_commit,
            "processId": test_process_pid, "attemptNonce": attempt_nonce, "api": api, "protocol": protocol,
            "serviceName": name, "serviceURL": target, "observationBoundary": "original doSigningPOST.runOnce",
            "httpRedirectChainObserved": False, "originalHTTPTimeoutSeconds": 45,
            "originalIPv4FallbackPreserved": True, "newRetryPolicy": False,
            "status": "SIGNED_API_SUCCEEDED_NOT_NATIVE_ACCEPTED", "staleStateCompileOrder": ["A", "B"],
            "entrypointCompilesCurrentAgain": api == "mobile",
            "earlierName": "BRG26 A earlier", "currentName": original.CURRENT_NAME,
            "ambientInputBasename": "A earlier.shortcut", "ambientOutputBasename": "A stale output.shortcut",
            "ambientBasename": "BRG26_STALE_A_NAME", "ambientWorkflowName": "BRG26_STALE_A_WORKFLOW",
            "explicitInputBasename": "B current unsigned.shortcut",
            "explicitOutputBasename": original.CURRENT_NAME + ".shortcut",
            "existingDestination": "BRG26_EXISTING_DESTINATION", "staleAmbientVerifiedBeforeEntry": True,
            "expectedObservations": original.expected_observations(mode),
            "liveSigningExecuted": True, "appleSignatureValidated": False, "shortcutImported": False,
            "nativeExecuted": False, "formalAcceptanceGranted": False, "entrypointInvoked": True,
            "verificationTier": "AEA1_HEADER_PASS", "sourceAndOriginalInputsPreserved": True,
            "onlyExplicitDestinationReplaced": api == "file", "droppedObservations": 0, "testFailed": False,
        }
        require(all(exact(value[key], wanted) for key, wanted in fixed.items()), "LIVE_SIGNING_ORIGINAL_BINDINGS")
        source_names = {original.AUTHORITY_PATH, "p15_native_explicit_signing_export_test.go",
                        "mobile_compiler.go", "signing.go", "p15_native_complete_signing_test.go"}
        authorities = value["sourceAuthorities"]
        require(type(authorities) is dict and set(authorities) == source_names, "LIVE_SIGNING_SOURCE_INVENTORY")
        for path, pin in authorities.items():
            keys(pin, {"bytes", "sha256"}, "LIVE_SIGNING_SOURCE_PIN")
            content = (root / path).read_bytes()
            require(type(pin["bytes"]) is int and len(content) == pin["bytes"]
                    and sha(content) == pin["sha256"], "LIVE_SIGNING_SELECTED_SOURCE_BYTES")
        original.source_blob(value["earlierSource"], original.SOURCE_A)
        original.source_blob(value["currentSource"], original.SOURCE_B)
        a = original.plist_blob(value["earlierUnsigned"], mode, original.EARLIER, "BRG26 A earlier")
        ambient = original.plist_blob(value["ambientUnsigned"], mode, original.EARLIER, "BRG26 A earlier")
        initial = original.plist_blob(value["initialCurrentUnsigned"], mode, original.CURRENT, original.CURRENT_NAME)
        current = original.plist_blob(value["currentUnsigned"], mode, original.CURRENT, original.CURRENT_NAME)
        require(a != initial and a != current and ambient != initial and ambient != current,
                "LIVE_SIGNING_STALE_A_DISTINCT")
        # Ambient A is marshalled from the original A struct, not recompiled.
        # Its own complete native A oracle above is authoritative; XML bytes
        # need not equal the earlier serialization. Both originals are retained.
        if api != "mobile":
            require(current == initial, "LIVE_SIGNING_EXPLICIT_CURRENT_B_BYTES")
        signed = blob(value["signedArtifact"], 16 * 1024 * 1024)
        # Match the original structural verification tier exactly. Apple
        # cryptographic validation and fresh stored import remain separate.
        require(len(signed) >= 16 and signed[:4] == b"AEA1" and any(signed[4:]),
                "LIVE_SIGNING_STRUCTURAL_AEA1")
        start, finish = instant(value["startedUTC"]), instant(value["finishedUTC"])
        require(start <= finish, "LIVE_SIGNING_TIME")
        attempts = value["requestAttempts"]
        require(type(attempts) is list and len(attempts) in (1, 2), "LIVE_SIGNING_ORIGINAL_ATTEMPT_COUNT")
        previous = start
        for index, row in enumerate(attempts):
            keys(row, ATTEMPT_KEYS, "LIVE_SIGNING_ATTEMPT_SCHEMA")
            require(type(row["index"]) is int and row["index"] == index and row["method"] == "POST"
                    and row["targetURL"] == target
                    and row["transport"] == ("original_default" if index == 0 else "original_ipv4_fallback")
                    and row["bodyCopiesComplete"] is True, "LIVE_SIGNING_ORIGINAL_TRANSPORT")
            begin, end = instant(row["startedUTC"]), instant(row["finishedUTC"])
            require(previous <= begin <= end <= finish, "LIVE_SIGNING_ATTEMPT_TIMES")
            previous = end
            request = blob(row["requestBody"], 2 * 1024 * 1024)
            response = blob(row["responseBody"], 16 * 1024 * 1024)
            require(type(row["requestBytesObserved"]) is int and row["requestBytesObserved"] == len(request)
                    and type(row["responseBytesObserved"]) is int and row["responseBytesObserved"] == len(response),
                    "LIVE_SIGNING_COMPLETE_BODY_COPIES")
            upload_name, uploaded = _upload(row["requestContentType"], request, protocol)
            expected_name = original.CURRENT_NAME + (".shortcut" if protocol == "multipart" else "")
            require(upload_name == expected_name and uploaded == current, "LIVE_SIGNING_ACTUAL_UPLOADED_B")
            if index < len(attempts) - 1:
                require(type(row["errorType"]) is str and row["errorType"], "LIVE_SIGNING_ORIGINAL_FALLBACK_ONLY")
        _response(attempts[-1], signed, target)
        before = _json(blob(value["directoryBefore"], 4 * 1024 * 1024))
        after = _json(blob(value["directoryAfter"], 4 * 1024 * 1024))
        require(type(before) is dict and type(after) is dict and before.keys() == after.keys(),
                "LIVE_SIGNING_FILE_SCOPE")
        if api == "file":
            output = value["explicitOutputBasename"]
            require(output in before and not exact(before[output], after[output]), "LIVE_SIGNING_DESTINATION_REPLACED")
            before, after = dict(before), dict(after)
            del before[output]
            del after[output]
        require(exact(before, after), "LIVE_SIGNING_UNRELATED_FILES_PRESERVED")
        return value

    parsed = parse_complete_exports(
        raw, expected_sha256=digest, package=original.PACKAGE,
        required_events=REQUIRED_EVENTS, case_by_test=CASE_BY_TEST,
        marker_text=MARKER_TEXT, marker=MARKER, validate_fixture=validate,
        max_jsonl=192 * 1024 * 1024, max_export=24 * 1024 * 1024)
    return {mode + "/" + variant: parsed[PARENT + "/" + mode + "/" + variant]
            for mode in ("v2", "legacy") for variant in VARIANTS}
