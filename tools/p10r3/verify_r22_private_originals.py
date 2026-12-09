#!/usr/bin/env python3
"""Verify an already-decrypted original R22 ZIP inside the owner's workspace.

Read-only and offline: no key discovery, decryption, extraction, subprocess,
network access or native invocation. Only fixed checks, counts and digests leave
this verifier. The pinned protocol independently binds the public provider
packet to every immutable Git source blob and the original public projection.
"""
import datetime
import hashlib
import io
import json
import math
import os
from pathlib import Path, PurePosixPath
import re
import stat
import sys
import zipfile

PROTOCOL_SHA256 = "9fd9fed41e7ab4ac07ef8121280d09c6d474d7b55d277dcfcdc8fc1163d3cf6d"
SCHEMA = "cherri-original-r22-observation/1"
ARCHIVE_LIMIT = 9 * 1024 * 1024
PRIVATE_LIMIT = 24 * 1024 * 1024
STREAM_LIMIT = 2 * 1024 * 1024
SIMCTL = ["xcrun", "simctl", "list", "runtimes"]
NATIVE = ["bash", "scripts/ios27_runtime_poc.sh"]
TERMINAL = b"IOS27_SHORTCUTS_RUNTIME_POC=PASS (All 5 fixtures verified pass)\n"
GIT_PHASES = {"head": ["rev-parse", "HEAD"],
              "tree": ["rev-parse", "HEAD^{tree}"],
              "status": ["status", "--porcelain=v1", "--untracked-files=no"],
              "files": ["ls-tree", "-rz", "HEAD"]}


class Rejected(ValueError):
    pass


def require(condition, code):
    if not condition:
        raise Rejected(code)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def canonical(value):
    return (json.dumps(value, sort_keys=True, separators=(",", ":"),
                       ensure_ascii=True, allow_nan=False) + "\n").encode()


def unique(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, "DUPLICATE_JSON_FIELD")
        result[key] = value
    return result


def parse(raw):
    def invalid_constant(_):
        raise Rejected("NONFINITE_JSON")
    return json.loads(raw.decode("utf-8", errors="strict"),
                      object_pairs_hook=unique, parse_constant=invalid_constant)


def finite(value):
    return type(value) in (int, float) and math.isfinite(value)


def bound(raw, record, code):
    require(type(record) is dict and type(record.get("bytes")) is int and
            record["bytes"] == len(raw) and record.get("sha256") == sha(raw), code)


def read_bounded(path, limit):
    path = Path(path)
    before = path.lstat()
    require(stat.S_ISREG(before.st_mode) and not path.is_symlink() and
            before.st_size <= limit, "INPUT_FILE_BOUND")
    with path.open("rb") as stream:
        opened = os.fstat(stream.fileno())
        require((before.st_dev, before.st_ino) == (opened.st_dev, opened.st_ino),
                "INPUT_FILE_CHANGED")
        raw = stream.read(limit + 1)
        after = os.fstat(stream.fileno())
    require(len(raw) == before.st_size <= limit and
            (before.st_size, before.st_mtime_ns, before.st_ctime_ns) ==
            (after.st_size, after.st_mtime_ns, after.st_ctime_ns), "INPUT_FILE_CHANGED")
    return raw


def expected_members():
    names = {"context.original.json", "owner-process.original.json",
             "source.before.original.json", "source.after.original.json",
             "gate-result.original.json", "observation-result.original.json",
             "native-public-projection.original"}
    for phase in ("before", "after"):
        for command in GIT_PHASES:
            for suffix in ("stdout.original", "stderr.original", "process.original.json"):
                names.add(phase + "-" + command + "." + suffix)
    for label in ("01-platform", "02-native-poc"):
        for suffix in ("intent.original.json", "started.original.json", "finished.original.json",
                       "process.original.json", "stdout.original", "stderr.original"):
            names.add(label + "." + suffix)
    require(len(names) == 43, "VERIFIER_MEMBER_CONTRACT")
    return names


def utc_time(text):
    value = datetime.datetime.fromisoformat(text.replace("Z", "+00:00"))
    require(value.tzinfo is not None and value.utcoffset() == datetime.timedelta(0),
            "CAPTURE_TIME_ZONE")
    return value


def verify_capture(row, raw, label, argv, allowance):
    require(row["argv"] == argv and row["result"] == "PASS" and
            type(row["exitCode"]) is int and row["exitCode"] == 0 and
            type(row["elapsedMs"]) is int and 0 <= row["elapsedMs"] <= allowance * 1000,
            "PROCESS_RESULT")
    capture = row["capture"]
    require(capture["stdin"] == "DEVNULL" and type(capture["pid"]) is int and
            capture["pid"] > 0 and type(capture["returnCodeObserved"]) is int and
            capture["returnCodeObserved"] == 0 and capture["cleanupParentReaped"] is True and
            capture["groupPresentAfterCleanup"] is False and
            capture["groupBeforeCleanup"]["state"] == "ABSENT" and
            capture["groupBeforeCleanup"]["present"] is False and
            capture["groupAfterCleanup"]["state"] == "ABSENT" and
            capture["groupAfterCleanup"]["present"] is False and
            capture["cleanupGroupSignal"]["state"] in ("SENT", "ABSENT") and
            type(capture["cleanupGroupSignalSent"]) is bool and
            capture["cleanupGroupSignalSent"] == capture["cleanupGroupSignal"]["signalSent"],
            "PROCESS_CLEANUP")
    started, finished = (utc_time(capture[k]) for k in ("startedAt", "finishedAt"))
    require(finished >= started, "PROCESS_TIME_ORDER")
    for stream in ("stdout", "stderr"):
        content = raw[label + "." + stream + ".original"]
        require(len(content) <= STREAM_LIMIT and capture[stream]["eof"] is True and
                capture[stream]["overflow"] is False, "PROCESS_STREAM_COMPLETE")
        bound(content, capture[stream], "PROCESS_STREAM_BINDING")
    return capture


def verify_packet(plain, summary_raw, cipher, expected):
    """Semantic verifier; callers must authenticate expected before this call."""
    bound(summary_raw, expected["summary"], "PUBLIC_SUMMARY_BINDING")
    summary = parse(summary_raw)
    context = {k: expected[k] for k in ("sourceCommitSha", "runId", "runAttempt")}
    require(summary["schema"] == SCHEMA and all(summary[k] == v for k, v in context.items()) and
            type(summary["runAttempt"]) is int and summary["status"] == "PASS" and
            summary["gateInvocations"] == summary["nativeScriptInvocations"] == 1 and
            summary["originalGateStatus"] == "PASS" and summary["sourceUnchanged"] is True and
            summary["privateOriginalsEncrypted"] is True and summary["errorCategories"] == [] and
            summary["otherGatesAccepted"] is False and summary["final179Acceptance"] is False and
            finite(summary["elapsedSeconds"]) and 0 < summary["elapsedSeconds"] < 3900,
            "PUBLIC_SUMMARY_CONTEXT")
    require(summary["encryption"] == {"archive": expected["archive"],
            "ciphertext": expected["ciphertext"], "members": 43}, "PUBLIC_CUSTODY")
    require(len(plain) <= ARCHIVE_LIMIT and len(cipher) <= ARCHIVE_LIMIT + 65536 and
            cipher.startswith(b"\x30"), "ARCHIVE_BOUND")
    bound(plain, expected["archive"], "PLAINTEXT_ARCHIVE_BINDING")
    bound(cipher, expected["ciphertext"], "CIPHERTEXT_BINDING")
    fixed = expected_members()
    with zipfile.ZipFile(io.BytesIO(plain)) as archive:
        entries = archive.infolist()
        names = [entry.filename for entry in entries]
        require(len(names) == 44 and len(set(names)) == 44 and
                set(names) == fixed | {"manifest.original.json"}, "ZIP_MEMBER_SET")
        require(all(not entry.is_dir() and not entry.flag_bits & 1 and
                    not stat.S_ISLNK(entry.external_attr >> 16) and
                    entry.file_size <= PRIVATE_LIMIT and
                    entry.compress_type in (zipfile.ZIP_STORED, zipfile.ZIP_DEFLATED)
                    for entry in entries), "ZIP_MEMBER_TYPE_OR_BOUND")
        require(sum(entry.file_size for entry in entries) <= PRIVATE_LIMIT + 16384,
                "ZIP_TOTAL_BOUND")
        raw = {entry.filename: archive.read(entry) for entry in entries}
    manifest = parse(raw["manifest.original.json"])
    require(set(manifest) == {"schema", *context, "members"} and
            manifest["schema"] == SCHEMA and all(manifest[k] == v for k, v in context.items()) and
            type(manifest["runAttempt"]) is int and
            [row["name"] for row in manifest["members"]] == sorted(fixed) and
            names == sorted(fixed) + ["manifest.original.json"], "MANIFEST_CONTEXT_OR_ORDER")
    require(sum(len(raw[name]) for name in fixed) <= PRIVATE_LIMIT, "PRIVATE_TOTAL_BOUND")
    for member in manifest["members"]:
        require(set(member) == {"name", "bytes", "sha256"}, "MANIFEST_MEMBER_FIELDS")
        bound(raw[member["name"]], member, "MANIFEST_MEMBER_BINDING")
    require(raw["manifest.original.json"] == canonical(manifest), "MANIFEST_CANONICAL_BYTES")
    require(raw["context.original.json"] == canonical(context), "OWNER_CONTEXT")
    owner = parse(raw["owner-process.original.json"])
    cwd = owner["cwd"]
    require(type(owner["pid"]) is int and owner["pid"] > 0 and
            PurePosixPath(cwd).is_absolute() and owner["wholeSeconds"] == 3900 and
            owner["nativeSeconds"] == 3600 and owner["newBoundedOwner"] is True and
            owner["historicalNativeTimeoutClaimed"] is False and
            finite(owner["startedMonotonic"]) and finite(owner["wholeDeadlineMonotonic"]) and
            owner["wholeDeadlineMonotonic"] == owner["startedMonotonic"] + 3900,
            "OWNER_BOUNDED_PROCESS")
    args, actual = owner["effectivePythonArgv"], owner["actualProcessArgv"]
    require(len(args) == 7 and args[0] in ("tools/p10r3/observe_r22_native_gate.py",
            cwd + "/tools/p10r3/observe_r22_native_gate.py") and
            args[1] == "--repo" and args[2] in (cwd, ".") and args[3] == "--private" and
            args[5] == "--public" and len(actual) > len(args) and actual[-len(args):] == args,
            "OWNER_COMMAND_ROUTE")
    private, public, repo = (PurePosixPath(v) for v in (args[4], args[6], cwd))
    # The original workflow passes --repo . and --public r22-public. Resolve
    # that public path against the captured owner cwd, never this verifier's cwd.
    # Parent segments cannot be resolved safely without the original filesystem.
    require(all(".." not in path.parts for path in (private, public, repo)),
            "OWNER_ROOT_SEPARATION")
    if not public.is_absolute():
        public = repo / public
    require(private.is_absolute() and public.is_absolute() and private != public and
            repo not in private.parents and private not in repo.parents and
            private not in public.parents and public not in private.parents,
            "OWNER_ROOT_SEPARATION")
    before = parse(raw["source.before.original.json"])
    require(raw["source.before.original.json"] == raw["source.after.original.json"] ==
            canonical(before) and before["head"] == context["sourceCommitSha"] and
            before["tree"] == expected["source"]["tree"] and before["trackedStatus"] == "" and
            before["untrackedNativeProductsExcluded"] is True, "SOURCE_SNAPSHOT_IDENTITY")
    files = before["trackedPhysicalInputs"]
    require(len(files) == expected["source"]["files"] <= 16384 and
            sha(canonical(files)) == expected["source"]["trackedPhysicalInputsSHA256"] and
            sum(item["bytes"] for item in files.values()) == expected["source"]["physicalBytes"],
            "SOURCE_ALL_IMMUTABLE_BLOBS")
    for pin in expected["producerFiles"]:
        bound_record = files[pin["path"]]
        require(bound_record["bytes"] == pin["bytes"] and
                bound_record["sha256"] == pin["sha256"], "SOURCE_PRODUCER_PIN")
    for phase in ("before", "after"):
        for operation, argv in GIT_PHASES.items():
            label = phase + "-" + operation
            row = parse(raw[label + ".process.original.json"])
            verify_capture(row, raw, label, ["git", "--no-replace-objects", "-C", cwd, *argv], 15)
            require(raw[label + ".stderr.original"] == b"", "SOURCE_GIT_STDERR")
            content = raw[label + ".stdout.original"]
            if operation == "files":
                bound(content, expected["source"]["listing"], "SOURCE_GIT_LISTING")
            else:
                value = {"head": context["sourceCommitSha"] + "\n",
                         "tree": expected["source"]["tree"] + "\n", "status": ""}[operation]
                require(content == value.encode(), "SOURCE_GIT_RESULT")
    children = []
    for label, argv, allowance in (("01-platform", SIMCTL, 15), ("02-native-poc", NATIVE, 3600)):
        row = parse(raw[label + ".process.original.json"])
        capture = verify_capture(row, raw, label, argv, allowance)
        require(row["label"] == label and row["spawned"] is True and
                row["pid"] == capture["pid"] and row["pid"] != owner["pid"] and
                raw[label + ".process.original.json"] == canonical(row), "CHILD_PROCESS_IDENTITY")
        intent = parse(raw[label + ".intent.original.json"])
        require(intent["argv"] == argv and intent["cwd"] == cwd and intent["stdin"] == "DEVNULL" and
                intent["allowanceSeconds"] == allowance and
                intent["originalOptions"] == {"cwd": cwd, "capture_output": True, "text": True,
                                               "encoding": "utf-8", "errors": "replace"} and
                finite(intent["startedMonotonic"]) and
                owner["startedMonotonic"] <= intent["startedMonotonic"] and
                intent["startedMonotonic"] + allowance + 120 < owner["wholeDeadlineMonotonic"],
                "CHILD_ORIGINAL_INTENT")
        started = parse(raw[label + ".started.original.json"])
        require(started["pid"] == capture["pid"] and started["startedAt"] == capture["startedAt"] and
                started["stdin"] == "DEVNULL" and started["returnCodeObserved"] is None and
                "finishedAt" not in started and
                all(started[s] == {"bytes": 0, "overflow": False, "eof": False, "sha256": sha(b"")}
                    for s in ("stdout", "stderr")), "CHILD_START_JOURNAL")
        require(raw[label + ".finished.original.json"] == canonical(capture), "CHILD_FINISH_JOURNAL")
        children.append(row)
    require(b"iOS 27" in raw["01-platform.stdout.original"], "ORIGINAL_PLATFORM_OBSERVATION")
    native_out, native_err = (raw["02-native-poc." + s + ".original"] for s in ("stdout", "stderr"))
    terminal = re.compile(rb"(?m)^" + re.escape(TERMINAL))
    require(len(terminal.findall(native_out)) == 1 and terminal.search(native_err) is None,
            "ORIGINAL_NATIVE_TERMINAL")
    gate = parse(raw["gate-result.original.json"])
    decoded = native_out.decode("utf-8", errors="replace") + native_err.decode("utf-8", errors="replace")
    require(gate["id"] == "R22" and gate["status"] == "PASS" and gate["exitCode"] == 0 and
            gate["tier"] == "PRODUCTION_PATH" and gate["blockerClass"] is None and
            gate["physicalDeviceBlockerClass"] == "BLOCKED_DEVICE" and
            gate["command"] == "bash scripts/ios27_runtime_poc.sh" and
            gate["sourceFile"] == "scripts/ios27_runtime_poc.sh" and
            finite(gate["durationSeconds"]) and 0 <= gate["durationSeconds"] < 3900 and
            gate["outputSha256"] == sha(decoded.encode()) and
            sha(canonical(gate)) == summary["gateResultSHA256"] and
            raw["gate-result.original.json"] == canonical(gate), "ORIGINAL_GATE_RESULT")
    observation = parse(raw["observation-result.original.json"])
    require(observation["schema"] == SCHEMA and all(observation[k] == v for k, v in context.items()) and
            observation["status"] == observation["originalGateStatus"] == "PASS" and
            observation["gateInvocations"] == observation["nativeScriptInvocations"] == 1 and
            observation["wholeSeconds"] == 3900 and observation["nativeSeconds"] == 3600 and
            observation["originalNativeContractChanged"] is False and
            observation["otherGatesAccepted"] is False and observation["final179Acceptance"] is False and
            observation["errors"] == [] and observation["sourceUnchanged"] is True and
            finite(observation["elapsedSeconds"]) and
            0 < observation["elapsedSeconds"] <= summary["elapsedSeconds"], "ORIGINAL_OBSERVATION")
    projection = b"R22_NATIVE_PROCESS_ORIGINAL=" + canonical({"argv": NATIVE, "pid": children[1]["pid"],
        "processSHA256": sha(raw["02-native-poc.process.original.json"]),
        "stdoutSHA256": sha(native_out), "stderrSHA256": sha(native_err)}) + TERMINAL
    require(raw["native-public-projection.original"] == projection, "ORIGINAL_PUBLIC_PROJECTION")
    bound(projection, expected["projection"], "PUBLISHED_PROJECTION_BINDING")
    return {"schema": "cherri-r22-private-originals-verification/1", "localVerificationPassed": True,
            **context, "archiveSHA256": sha(plain), "ciphertextSHA256": sha(cipher),
            "summarySHA256": sha(summary_raw), "originalMembersVerified": 43,
            "originalProcessReceiptsVerified": 10, "originalProcessStreamsVerified": 20,
            "sourceFilesVerified": len(files), "sourcePhysicalBytesVerified": expected["source"]["physicalBytes"],
            "allImmutableSourceBlobsMatched": True, "originalR22GatePassed": True,
            "originalNativeInvocations": 1, "originalPublicProjectionMatched": True,
            "decryptionPerformed": False, "plaintextOrKeyTransferred": False,
            "nativeProcessInvoked": False, "physicalDeviceAcceptanceClaimed": False,
            "otherGatesAccepted": False, "final179Acceptance": False}


def verify(plain_path, summary_path, cipher_path, protocol_path):
    protocol_raw = read_bounded(protocol_path, 16 * 1024)
    require(sha(protocol_raw) == PROTOCOL_SHA256, "APPROVED_PROTOCOL_BINDING")
    expected = parse(protocol_raw)
    result = verify_packet(read_bounded(plain_path, ARCHIVE_LIMIT),
                           read_bounded(summary_path, 4096),
                           read_bounded(cipher_path, ARCHIVE_LIMIT + 65536), expected)
    result["expectedProtocolSHA256"] = sha(protocol_raw)
    return result


def main(argv):
    try:
        require(len(argv) == 4, "ARGUMENT_COUNT")
        result = verify(*argv)
    except Rejected as error:
        result = {"localVerificationPassed": False, "failedCheck": str(error),
                  "plaintextOrKeyTransferred": False, "decryptionPerformed": False}
    except Exception:
        result = {"localVerificationPassed": False, "failedCheck": "INVALID_OR_UNAVAILABLE_INPUT",
                  "plaintextOrKeyTransferred": False, "decryptionPerformed": False}
    print(json.dumps(result, sort_keys=True))
    return 0 if result["localVerificationPassed"] else 1


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
