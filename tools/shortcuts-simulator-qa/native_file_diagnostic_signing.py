"""Read genuine one-case signed-artifact originals; never sign or retry.

This is a new diagnostic schema, adapted from the original FN04 custody reader.
The original historical signer/owner/cases are not admitted by this module.
The source-qualified one-case signing authority must be bound before use.
"""
from __future__ import annotations
from pathlib import Path, PurePosixPath
import re
import native_caller_input_owner as base

SELECTION_SCHEMA = "cherri-native-file-signed-input-selection/1"
BUNDLE_SCHEMA = "cherri-native-file-exact-signing-originals/1"
SIGNING_SERVER = "https://sign.shortcuty.app/api/v1/sign?response=json"
CASES = ("qa-file-archive-zip-diagnostic-v2",)
ROOT_FILES = frozenset(("owner.original.py", "result.original.json",
    "signer-before.original.json", "signer-after.original.json",
    "signer-build-authority.original.json", "signer-build-info.original.txt",
    "packet-intake.original.json"))
COMMAND_SUFFIXES = ("process.original.json", "start.original.json", "stdout.original", "stderr.original")
CASE_INPUTS = ("packet.derived.json", "source.original.cherri", "unsigned.original.plist")
CASE_OUTPUTS = ("signed.original.shortcut", "provenance.original.json")
MAX_BUNDLE_BYTES = 16 * 1024 * 1024
require, sha, strict = base.require, base.sha, base.library.strict_json


def validate_authority(value, plan):
    require(type(value) is dict and set(value) == {"schema", "authorized", "scope", "caseId",
        "packetSHA256", "signerSource", "signerBinary", "signerBuildAuthority", "signerBuildInfo",
        "ownerSource", "ownerSourceReview", "originalCustodySHA256", "signingServer",
        "wholeOwnerSeconds", "childSeconds", "httpSeconds", "formalAcceptanceGranted"},
        "DIAGNOSTIC_SIGNING_AUTHORITY_SCHEMA")
    require(value["schema"] == "cherri-native-file-signing-authority/1" and value["authorized"] is True
        and value["scope"] == "ONE_EXISTING_AUTHENTICATED_SIGNING_OPERATION_ONLY"
        and value["caseId"] == plan["caseId"] == CASES[0]
        and value["packetSHA256"] == plan["bundleIntakeSHA256"]
        and value["signingServer"] == SIGNING_SERVER and value["wholeOwnerSeconds"] == 420
        and value["childSeconds"] == 120 and value["httpSeconds"] == 45
        and value["formalAcceptanceGranted"] is False, "EXACT_DIAGNOSTIC_SIGNING_ADMISSION")
    source = value["signerSource"]
    require(type(source) is dict and set(source) == {"commitSha", "treeSha", "sourceReceiptSHA256"}
        and all(type(source[k]) is str and re.fullmatch("[0-9a-f]{40}", source[k])
                for k in ("commitSha", "treeSha"))
        and re.fullmatch("[0-9a-f]{64}", source["sourceReceiptSHA256"]), "REAL_SIGNER_SOURCE")
    for name in ("signerBinary", "signerBuildAuthority", "signerBuildInfo", "ownerSource", "ownerSourceReview"):
        pin = value[name]
        require(type(pin) is dict and set(pin) == {"bytes", "sha256"}
            and type(pin["bytes"]) is int and 0 < pin["bytes"] <= (64 * 1024**2 if name == "signerBinary" else MAX_BUNDLE_BYTES)
            and type(pin["sha256"]) is str and re.fullmatch("[0-9a-f]{64}", pin["sha256"]),
            "EXACT_SIGNING_AUTHORITY_PIN")
    require(type(value["originalCustodySHA256"]) is str and
            re.fullmatch("[0-9a-f]{64}", value["originalCustodySHA256"]), "EXACT_SIGNING_CUSTODY_PIN")


def validate_selection(value, plan, packet_sha256):
    require(type(value) is dict and set(value) ==
            {"schema", "packetSHA256", "bundleRoot", "bundleIntakeSHA256"}
            and value["schema"] == SELECTION_SCHEMA, "CLOSED_SIGNING_SELECTION")
    require(value["packetSHA256"] == packet_sha256,
            "EXACT_DIAGNOSTIC_PACKET_SELECTION")
    require(type(value["bundleIntakeSHA256"]) is str and
            re.fullmatch("[0-9a-f]{64}", value["bundleIntakeSHA256"]) is not None,
            "SIGNING_INTAKE_PIN")
    path = value["bundleRoot"]
    require(type(path) is str and
            path.startswith("/Users/m1/") and
            len(path.encode()) <= 4096 and "\n" not in path and
            str(PurePosixPath(path)) == path and ".." not in PurePosixPath(path).parts,
            "OWNED_SIGNING_BUNDLE_PATH")
    bundle = Path(path)
    require(all(bundle != Path(plan[key]) and bundle not in Path(plan[key]).parents
                and Path(plan[key]) not in bundle.parents
                for key in ("repo", "root", "buildRoot", "preparedRoot")),
            "SEPARATE_SIGNING_NAMESPACE")
    return value



def relative_name(name):
    require(type(name) is str and 0 < len(name) <= 200 and
            re.fullmatch("[A-Za-z0-9_./-]+", name) is not None and
            not name.startswith("/") and str(PurePosixPath(name)) == name and
            all(p not in (".", "..") for p in PurePosixPath(name).parts),
            "CLOSED_SIGNING_MEMBER")
    return name



def load_bundle(root, expected_sha256):
    root = base.native.launch.owned_root(root)
    intake_raw = base.read(root / "intake.original.json", 128 * 1024)
    require(sha(intake_raw) == expected_sha256, "SIGNING_BUNDLE_PIN")
    intake = strict(intake_raw)
    require(type(intake) is dict and intake.get("schema") == BUNDLE_SCHEMA and
            type(intake.get("files")) is dict and 1 <= len(intake["files"]) <= 64,
            "SIGNING_BUNDLE_SCHEMA")
    files = {}
    total = 0
    for name, pin in intake["files"].items():
        path = root / relative_name(name)
        require(all(not p.is_symlink() for p in path.parents), "SIGNING_DIRECTORY_REDIRECT")
        raw = base.pinned(path, pin, MAX_BUNDLE_BYTES)
        total += len(raw)
        require(total <= MAX_BUNDLE_BYTES, "SIGNING_BUNDLE_BOUND")
        files[name] = raw
    return intake_raw, intake, files



def original_json(files, name):
    require(name in files, "MISSING_SIGNING_ORIGINAL")
    return strict(files[name])



def expected_argv(result, prepared):
    return ["/usr/sbin/runuser", "-u", "chatgpt-agent", "--",
        result["signerBinary"]["path"], "sign", prepared["unsigned"],
        "--output", prepared["signed"], "--signing-server", SIGNING_SERVER,
        "--source-file", prepared["source"], "--compiler-sha", result["compilerCommitSha"],
        "--manifest-out", prepared["manifest"]]



def validate_originals(intake, files, plan, checked, admitted):
    """Authenticate the distinct one-case signing producer, structural tier only."""
    validate_authority(admitted, plan)
    SIGNER_SOURCE = admitted["signerSource"]["commitSha"]
    SIGNER_SHA256 = admitted["signerBinary"]["sha256"]
    SIGNER_BYTES = admitted["signerBinary"]["bytes"]
    AUTHORITY_SHA256 = admitted["signerBuildAuthority"]["sha256"]
    BUILD_INFO_SHA256 = admitted["signerBuildInfo"]["sha256"]
    SIGNING_OWNER_SHA256 = admitted["ownerSource"]["sha256"]
    result = original_json(files, "result.original.json")
    require(result.get("schema") == "cherri-native-file-exact-file-signing/1" and
            result.get("compilerCommitSha") == plan["compilerCommitSha"] and
            result.get("packetIntakeSHA256") == plan["bundleIntakeSHA256"] and
            sha(files["packet-intake.original.json"]) == plan["bundleIntakeSHA256"],
            "SIGNING_PACKET_COMPILER_BINDING")
    require(intake.get("originalResultSHA256") == sha(files["result.original.json"]) and
            intake.get("originalOverallStatus") == result.get("status") and
            intake.get("compilerCommitSha") == result["compilerCommitSha"] and
            intake.get("packetIntakeSHA256") == result["packetIntakeSHA256"],
            "ORIGINAL_SIGNING_RESULT_JOIN")
    require(result.get("signingServer") == SIGNING_SERVER and
            result.get("signingMethod") == "HUBSIGN_REMOTE_SERVICE" and
            result.get("providerFallback") is False and
            result.get("wholeOwnerSeconds") == 420 and result.get("childSeconds") == 120 and
            result.get("httpSeconds") == 45, "ORIGINAL_EXACT_FILE_SIGNING_ROUTE")
    require(all(result.get(k) is False for k in
                ("compiled", "nativeExecuted", "appleSignatureValidated", "formalAcceptanceGranted"))
            and all(intake.get(k) is False for k in
                ("nativeExecuted", "appleSignatureValidated", "formalAcceptanceGranted")),
            "SIGNING_TIER_OVERCLAIM")
    require(result.get("sourceAndSignerUnchanged") is True and
            "closingError" not in result and intake.get("sourceAndSignerUnchanged") is True and
            intake.get("allParentsReapedAndGroupsAbsent") is True, "SIGNING_CLOSING_PROOF")
    owner_sha = sha(files["owner.original.py"])
    require(owner_sha == SIGNING_OWNER_SHA256 and len(files["owner.original.py"]) == admitted["ownerSource"]["bytes"],
            "QUALIFIED_DIAGNOSTIC_SIGNING_OWNER")
    retry = False
    attempt_cases = CASES
    authority = original_json(files, "signer-build-authority.original.json")
    require(sha(files["signer-build-authority.original.json"]) == AUTHORITY_SHA256 ==
            result.get("signerBuildAuthoritySHA256") and
            sha(files["signer-build-info.original.txt"]) == BUILD_INFO_SHA256 ==
            result.get("signerBuildInfoSHA256"), "SIGNER_AUTHORITY_ORIGINALS")
    require(authority.get("status") == "PASS_ORIGINAL_PAIR_RESTORED_AND_ACTUAL_CAPABILITIES"
            and authority.get("compilerSource") == SIGNER_SOURCE
            and authority.get("sourceUnchanged") is True
            and authority["products"]["cherri"]["sha256"] == SIGNER_SHA256
            and authority["products"]["cherri"]["bytes"] == SIGNER_BYTES,
            "AUTHENTICATED_SIGNER_BUILD")
    before = original_json(files, "signer-before.original.json")
    after = original_json(files, "signer-after.original.json")
    require(before == after == result.get("signerBinary") and
            before.get("sha256") == SIGNER_SHA256 and before.get("bytes") == SIGNER_BYTES and
            result.get("signerCompilerCommitSha") == intake.get("signerCompilerCommitSha") ==
            SIGNER_SOURCE and intake.get("signerBinarySHA256") == SIGNER_SHA256,
            "SIGNER_DISTINCT_SOURCE_AND_BYTES")
    require(type(before.get("path")) is str and before["path"].startswith(
            "/mnt/development/projects/agent-workspaces/cherri-remote/") and
            Path(before["path"]).name == "cherri" and before.get("uid") == 1002 and
            before.get("mode") == 0o700, "ORIGINAL_SIGNER_EXECUTABLE")
    processes, completed = result.get("processes"), result.get("cases")
    require(type(processes) is list and len(processes) == len(attempt_cases) and
            [p.get("name") for p in processes] == ["sign-" + c for c in attempt_cases]
            and type(completed) is list, "EXACT_DISTINCT_SIGNING_ATTEMPTS")
    require(type(result.get("prepared")) is dict and set(result["prepared"]) == set(attempt_cases),
            "ORIGINAL_SIGNING_CASES")
    successes, failed, owned_ids = [], [], set()
    expected_files = set(ROOT_FILES)
    for case, process in zip(attempt_cases, processes):
        prefix = "commands/sign-" + case + "."
        expected_files.update(prefix + suffix for suffix in COMMAND_SUFFIXES)
        expected_files.update("cases/" + case + "/" + name for name in CASE_INPUTS)
        prepared = result["prepared"][case]
        require(process.get("argv") == expected_argv(result, prepared) and
                process.get("commandSeconds") == 120 and process.get("wholeOwnerSeconds") == 420,
                "EXACT_SIGNER_ARGV_AND_BOUNDS")
        start = original_json(files, prefix + "start.original.json")
        require(start.get("ownershipVerified") is True and
                all(start.get(k) == process.get(k) for k in
                    ("argv", "name", "pid", "pgid", "sid", "startedAt", "commandSeconds", "wholeOwnerSeconds")),
                "OWNED_SIGNER_PROCESS_START")
        require(original_json(files, prefix + "process.original.json") == process and
                type(process.get("pid")) is int and process["pid"] > 1 and
                process["pid"] == process.get("pgid") == process.get("sid") and
                process["pid"] not in owned_ids, "DISTINCT_ORIGINAL_SIGNER_PROCESS")
        owned_ids.add(process["pid"])
        cleanup = process.get("cleanup", {})
        require(cleanup.get("parentReaped") is True and
                cleanup.get("after", {}).get("state") == "ABSENT" and
                cleanup.get("errors") == [], "SIGNER_PROCESS_CLEANUP")
        for key in ("cancelled", "timedOut", "wholeDeadlineExceeded"):
            require(process.get(key) is False, "SIGNER_PROCESS_INTERRUPTED")
        for side in ("stdout", "stderr"):
            stream = files[prefix + side + ".original"]
            pin = process.get(side, {})
            require(pin.get("complete") is True and pin.get("bytes") == len(stream) and
                    pin.get("sha256") == sha(stream), "COMPLETE_ORIGINAL_SIGNER_STREAM")
        require(type(process.get("exitCode")) is int and process.get("error") is None,
                "OBSERVED_SIGNER_EXIT")
        if process.get("status") == "PASS" and process["exitCode"] == 0:
            require(not failed, "NO_SIGNING_AFTER_FAILURE")
            successes.append(case)
            expected_files.update("cases/" + case + "/" + name for name in CASE_OUTPUTS)
        else:
            require(case == CASES[-1] and process.get("status") == "EXIT_NONZERO"
                    and process["exitCode"] != 0, "ORIGINAL_SIGNER_FAILURE_BOUNDARY")
            failed.append(case)
    require(set(files) == expected_files and
            [c.get("caseId") for c in completed] == successes and
            intake.get("successfulCases") == successes and intake.get("failedCases") == failed,
            "EXACT_SIGNING_FILE_AND_RESULT_INVENTORY")
    if failed:
        require(result["status"] == "FAIL" and
                result.get("error", {}).get("type") == "OwnerAbort" and
                result["error"].get("message") == "PROCESS_FAILED:sign-" + failed[0] and
                intake.get("status") == "VALIDATED_ORIGINAL_DIAGNOSTIC_SIGNER_FAILURE",
                "PRESERVE_AGGREGATE_SIGNING_FAILURE")
    else:
        require(result["status"] == "PASS_ONE_EXACT_UNSIGNED_PACKET_SIGNED_STRUCTURAL_ONLY"
                and "error" not in result and intake.get("status") == "VALIDATED_DIAGNOSTIC_SIGNING_ORIGINALS",
                "COMPLETE_SIGNING_OUTCOME")
    require(plan["caseId"] in successes and checked["caseId"] == plan["caseId"],
            "SELECTED_PACKET_NOT_SIGNED")
    case = plan["caseId"]
    row = next(c for c in completed if c["caseId"] == case)
    prepared = result["prepared"][case]
    prefix = "cases/" + case + "/"
    source, unsigned, signed = (files[prefix + name] for name in
        ("source.original.cherri", "unsigned.original.plist", "signed.original.shortcut"))
    require(source == checked["source"] and unsigned == checked["unsigned"] and
            prepared["name"] == row.get("workflowName") == checked["name"] and
            prepared["sourcePin"] == {"bytes": len(source), "sha256": sha(source)} and
            prepared["unsignedPin"] == {"bytes": len(unsigned), "sha256": sha(unsigned)},
            "EXACT_SIGNED_PACKET_INPUTS")
    packet = original_json(files, prefix + "packet.derived.json")
    require(packet.get("workflowName") == checked["name"] and packet.get("caseId") == case and
            packet.get("sourceSha256") == sha(source) and packet.get("unsignedSha256") == sha(unsigned)
            and packet.get("actionCount") == prepared["actions"], "ORIGINAL_SIGNED_PACKET_GRAPH")
    manifest_raw = files[prefix + "provenance.original.json"]
    manifest = strict(manifest_raw)
    expected = {"schemaVersion": "1.4", "compilerCommitSha": plan["compilerCommitSha"],
        "signingMethod": "HUBSIGN_REMOTE_SERVICE", "serviceName": "Custom Signing Server",
        "shortcutName": checked["name"], "sourceFile": Path(prepared["source"]).name,
        "sourceSha256": sha(source), "unsignedFile": Path(prepared["unsigned"]).name,
        "unsignedPlistSha256": sha(unsigned), "unsignedByteSize": len(unsigned),
        "nativeActionCount": prepared["actions"], "signedFile": Path(prepared["signed"]).name,
        "signedArtifactSha256": sha(signed), "signedByteSize": len(signed),
        "headerMagic": "AEA1", "verificationTier": "AEA1_HEADER_PASS"}
    require(manifest == expected and row.get("manifest") ==
            {"bytes": len(manifest_raw), "sha256": sha(manifest_raw)} and
            row.get("signed") == {"bytes": len(signed), "sha256": sha(signed)} and
            row.get("verificationTier") == "AEA1_HEADER_PASS", "EXACT_SIGNING_MANIFEST")
    require(len(signed) >= 16 and signed.startswith(b"AEA1") and any(signed[4:]),
            "SIGNED_CONTAINER_STRUCTURE_ONLY")
    return signed, {"schema": "cherri-native-file-bound-exact-signature/1",
        "caseId": case, "workflowName": checked["name"], "compilerCommitSha": plan["compilerCommitSha"],
        "signerCompilerCommitSha": SIGNER_SOURCE, "signerBinarySHA256": SIGNER_SHA256,
        "originalOverallStatus": result["status"], "successfulCases": successes, "failedCases": failed,
        "historicalFN04SigningReusedAsDiagnostic": False,
        "unsignedSHA256": sha(unsigned), "signed": row["signed"],
        "verificationTier": "AEA1_HEADER_PASS", "nativeExecuted": False,
        "appleSignatureValidated": False, "formalAcceptanceGranted": False}



def bind_signed_bundle(selection, plan, checked, admitted):
    intake_raw, intake, files = load_bundle(selection["bundleRoot"], selection["bundleIntakeSHA256"])
    require(sha(intake_raw) == admitted["originalCustodySHA256"], "ADMITTED_SIGNING_CUSTODY_PIN")
    signed, receipt = validate_originals(intake, files, plan, checked, admitted)
    return signed, receipt, intake_raw, intake, files

