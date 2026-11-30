#!/usr/bin/env python3
"""One explicit warm-browser fixture; no original native test or acceptance."""
import argparse
import contextlib
import hashlib
import importlib.util
import json
import math
import os
from pathlib import Path
import re
import signal
import stat
import sys
import time

SCHEMA = "cherri-document-browser-fixture-owner/1"
BASE_PIN = {"bytes": 47235, "sha256": "cc6801b9e5fe2061f61464ace4253ea3ba5be972db442362c6fbf78d538f679e"}
WHOLE_SECONDS = 600
COMMAND_SECONDS = 540
CLEANUP_SECONDS = 8
FINAL_SECONDS = 20
LIVE_FLOOR = 3 * 1024**3
OUTPUT_LIMIT = 256 * 1024**2
OVERHEAD = 16 * 1024**2
STREAM_LIMIT = 2 * 1024**2
MEMBER_LIMIT = 10000
METHOD = "CherriDocumentBrowserFixtureTests/CherriDocumentBrowserFixtureTests/testPrepareWarmDocumentBrowserWithoutCreatingDocument"
PREFIX = b"CHERRI_DOCUMENT_BROWSER_FIXTURE_TERMINAL:"
SOURCE_PATHS = (
    '.github/workflows/ios-build.yml',
    'ios/project.yml',
    'ios/CherriApp/App/WorkspaceView.swift',
    'ios/CherriApp/Documentation/DocumentationSearchView.swift',
    'ios/CherriApp/Editor/CherriEditorView.swift',
    'ios/CherriApp/Preview/ShortcutPreviewView.swift',
    'ios/CherriTests/CherriWorkspacePresentationTests.swift',
    'ios/scripts/collect_ios_test_evidence.py',
    'ios/scripts/record_workspace_presentation_source.py',
    'ios/CherriApp/Diagnostics/EditorDeliveryObservation.swift',
    'ios/CherriApp/Compiler/CherriCompiler.swift',
    'ios/CherriApp/Compiler/CherriDocumentCompileContext.swift',
    'ios/CherriApp/Editor/CherriEditorBuildRequest.swift',
    'ios/CherriApp/Preview/CherriPreviewEditTransaction.swift',
    'ios/CherriApp/Preview/CherriPreviewRenderState.swift',
    'ios/CherriUITests/CherriJoinedContractUITests.swift',
    'ios/CherriUITests/CherriPreviewDocumentUITests.swift',
    'ios/TestFixtures/joined-editor-contract.json',
    'ios/scripts/joined_editor_evidence.py',
    'ios/scripts/test_record_workspace_presentation_source.py',
    'ios/scripts/collect_ios_xcresult_summary.py',
    'ios/scripts/verify_ios_xcresult_summary.py',
    'ios/scripts/test_ios_xcresult_summary.py',
    'ios/scripts/seal_rp39_diagnostic.py',
    'ios/scripts/test_rp39_diagnostic_transport.py',
    'ios/scripts/source_git_identity.py',
    'ios/scripts/test_rp39_source_git_failure_retention.py',
    'tools/shortcuts-simulator-qa/simulator_session_recovery.py',
    'tools/shortcuts-simulator-qa/qa_terminal_receipts.py',
    'tools/shortcuts-simulator-qa/project_prerequisite.py',
    'tools/shortcuts-simulator-qa/project_prerequisite_observation.py',
    'tools/shortcuts-simulator-qa/xcode_environment_inventory_recipient.pem',
    'ios/CherriUITests/CherriEditorUITests.swift',
    'ios/CherriTests/CherriEditorInputTests.swift',
    'ios/CherriUITests/EditorStartupDeadline.swift',
    'ios/SimulatorFixtureTests/CherriDocumentBrowserFixtureTests.swift',
    'ios/scripts/run_document_browser_fixture.py',
)


class Stopped(BaseException):
    pass


def require(value, code):
    if not value:
        raise ValueError(code)


def load_base(repo):
    path = repo / "ios/scripts/collect_ios_xcresult_summary.py"
    info = path.lstat()
    require(stat.S_ISREG(info.st_mode) and info.st_size == BASE_PIN["bytes"], "BASE_SOURCE")
    raw = path.read_bytes()
    require(hashlib.sha256(raw).hexdigest() == BASE_PIN["sha256"], "BASE_SOURCE")
    spec = importlib.util.spec_from_file_location("_browser_fixture_base", path)
    module = importlib.util.module_from_spec(spec)
    # Compile the authenticated bytes, not a second filesystem import.
    exec(compile(raw, str(path), "exec"), module.__dict__)
    return module


def sources(base, repo, context):
    path = repo / "ios/.build/rp39-diagnostic-source/before.original.json"
    raw = base.read_regular(path, 65536)
    value = base.json_value(raw)
    base.exact_keys(value, {"schema", "context", "source", "methods", "scope", "nativeAcceptanceGranted", "phase"})
    require(value["schema"] == "cherri-rp39-diagnostic-source/1" and value["phase"] == "before"
            and value["scope"] == "declared-rp39-diagnostic-source-only"
            and value["nativeAcceptanceGranted"] is False, "SOURCE_SCHEMA")
    require(value["context"] == {"source": context["sourceSha"], "runId": context["runId"],
            "attempt": context["attempt"], "repository": "davidpovarsky/cherri", "workflow": "iOS Build"}
            and value["methods"] == ["CherriUITests/CherriJoinedContractUITests/testRP39ActualCombinedEditorAndDelayedAnalysisUI"], "SOURCE_CONTEXT")
    base.exact_keys(value["source"], {"tree", "files"})
    require(base.HEX40.fullmatch(value["source"]["tree"])
            and set(value["source"]["files"]) == set(SOURCE_PATHS), "SOURCE_PATHS")
    for name, recorded in value["source"]["files"].items():
        data = base.read_regular(repo / name, 1024**2)
        info = (repo / name).lstat()
        blob = hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()
        expected = {"gitBlob": blob, "sha256": hashlib.sha256(data).hexdigest(), "bytes": len(data),
                    "mode": "100755" if info.st_mode & 0o111 else "100644"}
        require(recorded == expected, "SOURCE_CHANGED")
    return {"beforeReceipt": base.digest_record(raw), "context": value["context"], "source": value["source"]}


def output_usage(root, *, running=False):
    logical = allocated = members = 0
    for current, dirs, files in os.walk(root, followlinks=False):
        for name in dirs + files:
            path = Path(current) / name
            try:
                info = path.lstat()
            except FileNotFoundError:
                # Xcode may remove its own transient file during a live usage
                # sample. Final custody is strict and is performed by the sealer.
                if running:
                    continue
                raise
            require(stat.S_ISDIR(info.st_mode) or stat.S_ISREG(info.st_mode), "OUTPUT_TYPE")
            members += 1
            logical += info.st_size if stat.S_ISREG(info.st_mode) else 0
            allocated += info.st_blocks * 512
            require(members <= MEMBER_LIMIT and max(logical, allocated) <= OUTPUT_LIMIT, "OUTPUT_LIMIT")
    return {"logicalBytes": logical, "allocatedBytes": allocated, "members": members}


def free_bytes(path):
    value = os.statvfs(path)
    return value.f_bavail * value.f_frsize


@contextlib.contextmanager
def guarded(base, root, started):
    def interrupt(signum, frame):
        try:
            require(signum == signal.SIGALRM, "INTERRUPTED")
            require(time.monotonic() < started + WHOLE_SECONDS - FINAL_SECONDS, "WHOLE_RESERVE")
            require(free_bytes(root) >= LIVE_FLOOR, "LIVE_DISK_FLOOR")
            output_usage(root, running=True)
        except BaseException as error:
            # One interruption only: allow the unchanged capture primitive its
            # bounded owned-group cleanup and retain the failed phase.
            signal.setitimer(signal.ITIMER_REAL, 0)
            raise Stopped(str(error)) from error
    previous = {kind: signal.signal(kind, interrupt)
                for kind in (signal.SIGALRM, signal.SIGTERM, signal.SIGINT)}
    signal.setitimer(signal.ITIMER_REAL, 1, 1)
    try:
        yield
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0)
        for kind, handler in previous.items():
            signal.signal(kind, handler)


def witness(base, raw):
    lines = [line[len(PREFIX):] for line in raw.splitlines() if line.startswith(PREFIX)]
    require(len(lines) == 1, "EXACT_ONE_WITNESS")
    value = base.json_value(lines[0])
    base.exact_keys(value, {"schema", "nonce", "bundleIdentifier", "scope", "readinessBudgetSeconds",
        "testMaximumSeconds", "launchCalls", "launchReturned", "terminationCalls", "appNotRunning",
        "newDocumentTaps", "documentsOpened", "browserReady", "observations", "status", "failure",
        "elapsedSeconds", "coldStartupQualified", "nativeAcceptanceGranted"})
    require(all(type(value[k]) is int for k in ("readinessBudgetSeconds", "testMaximumSeconds",
            "launchCalls", "terminationCalls", "newDocumentTaps", "documentsOpened")), "FIXTURE_COUNT_TYPES")
    require(value["schema"] == "cherri-document-browser-fixture-witness/1"
            and re.fullmatch(r"[0-9A-Fa-f]{8}-(?:[0-9A-Fa-f]{4}-){3}[0-9A-Fa-f]{12}", value["nonce"])
            and value["bundleIdentifier"] == "org.cherrilang.Cherri"
            and value["scope"] == "warm-app-and-system-browser-precondition-only"
            and value["readinessBudgetSeconds"] == 180 and value["testMaximumSeconds"] == 240
            and value["launchCalls"] == value["terminationCalls"] == 1
            and value["newDocumentTaps"] == value["documentsOpened"] == 0
            and value["launchReturned"] is True and value["appNotRunning"] is True
            and value["browserReady"] is True and value["status"] == "READY_AND_APP_TERMINATED"
            and value["failure"] is None and value["coldStartupQualified"] is False
            and value["nativeAcceptanceGranted"] is False, "FIXTURE_NOT_READY")
    require(type(value["elapsedSeconds"]) in (int, float) and math.isfinite(value["elapsedSeconds"])
            and 0 < value["elapsedSeconds"] < 240, "FIXTURE_DEADLINE")
    rows = value["observations"]
    require(type(rows) is list and 1 <= len(rows) <= 360, "OBSERVATION_COUNT")
    last_end = 0.0
    counts = ("recentsCount", "browseCount", "createCount", "emptyRecentsCount", "editorCount", "alertCount")
    flags = ("foregroundBefore", "foregroundAfter", "recentsHittable", "browseHittable", "createHittable", "recentsSelected")
    for index, row in enumerate(rows):
        base.exact_keys(row, {"ordinal", "startedElapsedSeconds", "finishedElapsedSeconds", "ready", *counts, *flags})
        begin, end = row["startedElapsedSeconds"], row["finishedElapsedSeconds"]
        require(type(begin) in (int, float) and type(end) in (int, float)
                and math.isfinite(begin) and math.isfinite(end) and last_end <= begin <= end < 180
                and type(row["ordinal"]) is int and row["ordinal"] == index, "OBSERVATION_TIMING")
        require(all(type(row[k]) is int and 0 <= row[k] <= 10000 for k in counts)
                and all(type(row[k]) is bool for k in (*flags, "ready")), "OBSERVATION_TYPES")
        ready = all(row[k] for k in flags) and all(row[k] == 1 for k in counts[:4]) \
            and row["editorCount"] == row["alertCount"] == 0
        require(row["ready"] == ready and ready == (index == len(rows) - 1), "OBSERVATION_READY")
        last_end = end
    require(last_end <= value["elapsedSeconds"], "OBSERVATION_TIMING")
    return value, lines[0]


def test_events(raw):
    case = "CherriDocumentBrowserFixtureTests.CherriDocumentBrowserFixtureTests testPrepareWarmDocumentBrowserWithoutCreatingDocument"
    lines = [line for line in raw.decode("utf-8", errors="strict").splitlines()
             if line.startswith("Test Case '-[")]
    require(len(lines) == 2 and lines[0] == "Test Case '-[" + case + "]' started."
            and re.fullmatch(re.escape("Test Case '-[" + case + "]' passed (")
                             + r"[0-9.]+ seconds\)\.", lines[1]), "EXACT_ONE_FIXTURE_TEST")
    return {"method": METHOD, "started": 1, "passed": 1, "failed": 0, "skipped": 0,
            "originals": lines}


def main():
    started = time.monotonic()
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", required=True)
    parser.add_argument("--udid", required=True)
    args = parser.parse_args()
    require(sys.flags.isolated == 1 and re.fullmatch(
        r"[0-9A-Fa-f]{8}-(?:[0-9A-Fa-f]{4}-){3}[0-9A-Fa-f]{12}", args.udid), "ARGUMENTS")
    repo = Path(args.repo).resolve(strict=True)
    require(repo == Path(os.environ["GITHUB_WORKSPACE"]).resolve(strict=True), "REPO_PATH")
    base = load_base(repo)
    context = base.ci_context()
    require(context["event"] == "workflow_dispatch" and os.environ.get("RP39_DIAGNOSTIC_ONLY") == "true"
            and os.environ.get("RUNNER_ARCH") == "X64", "INTEL_DIAGNOSTIC_ONLY")
    root = base.owned_root(context)
    parent_identity = base.directory_identity(root)
    require(base.read_regular(repo / "ios/.build/startup-observation-udid.txt", 128).decode().strip() == args.udid,
            "DEVICE_BINDING")
    before = sources(base, repo, context)
    helper = base.load_primitives(repo, None)
    output = root / "document-browser-fixture"
    require(not output.exists() and not output.is_symlink(), "CREATE_ONLY")
    require(free_bytes(root) >= LIVE_FLOOR + OUTPUT_LIMIT + OVERHEAD, "ADMISSION_DISK_FLOOR")
    output.mkdir(mode=0o700)
    base.write_json(output / "source-before.original.json", before)
    command = ["/usr/bin/xcodebuild", "-project", str(repo / "ios/Cherri.xcodeproj"),
        "-clonedSourcePackagesDirPath", str(repo / "ios/.build/SourcePackages"),
        "-disableAutomaticPackageResolution", "-scheme", "CherriDocumentBrowserFixture",
        "-configuration", "Debug", "-destination", "platform=iOS Simulator,id=" + args.udid,
        "-derivedDataPath", str(repo / "ios/.build/tests"),
        "-resultBundlePath", str(output / "fixture.xcresult"), "CODE_SIGNING_ALLOWED=NO",
        "-only-testing:" + METHOD, "-parallel-testing-enabled", "NO",
        "-maximum-concurrent-test-simulator-destinations", "1", "-test-iterations", "1",
        "-test-timeouts-enabled", "YES", "-default-test-execution-time-allowance", "240",
        "-maximum-test-execution-time-allowance", "240", "test"]
    result = {"schema": SCHEMA, "context": context, "simulatorUdid": args.udid, "command": command,
        "fixtureMethod": METHOD, "fixtureTestEvents": None,
        "profile": {"wholeSeconds": 600, "commandSeconds": 540, "cleanupSeconds": 8,
            "finalSeconds": 20, "readinessSeconds": 180, "xctestMaximumSeconds": 240,
            "streamLimitBytesEach": STREAM_LIMIT, "outputLimitBytes": OUTPUT_LIMIT,
            "liveDiskFloorBytes": LIVE_FLOOR, "admissionDiskFloorBytes": LIVE_FLOOR + OUTPUT_LIMIT + OVERHEAD},
        "status": "FAILED", "error": None, "observed": None, "capture": None,
        "sourceUnchanged": False, "fixtureWitness": None, "originalRP39StartedByThisOwner": False,
        "coldStartupQualified": False, "nativeAcceptanceGranted": False}
    base.write_json(output / "intent.original.json", result)

    def journal(phase, details):
        result["capture"] = json.loads(base.canonical(details))
        base.write_json(output / ("process-" + phase + ".original.json"), details)

    try:
        with guarded(base, output, started):
            now = time.monotonic()
            execution_deadline = min(now + COMMAND_SECONDS, started + WHOLE_SECONDS - FINAL_SECONDS - CLEANUP_SECONDS)
            with (output / "stdout.original").open("xb") as stdout, (output / "stderr.original").open("xb") as stderr:
                observed, details = helper.capture(command, execution_deadline - now,
                    output=stdout, error_output=stderr, execution_deadline=execution_deadline,
                    hard_deadline=execution_deadline + CLEANUP_SECONDS, stream_limit=STREAM_LIMIT, journal=journal)
            result.update(observed=observed, capture=details)
            require(observed["result"] == "PASS" and observed["exitCode"] == 0
                    and details["cleanupParentReaped"] is True
                    and details["groupAfterCleanup"]["state"] == "ABSENT"
                    and all(details[k]["eof"] and not details[k]["overflow"] for k in ("stdout", "stderr")), "FIXTURE_PROCESS")
            raw = base.read_regular(output / "stdout.original", STREAM_LIMIT)
            result["fixtureTestEvents"] = test_events(raw)
            value, witness_raw = witness(base, raw)
            require((output / "fixture.xcresult/Info.plist").is_file(), "MISSING_XCRESULT")
            base.write_new(output / "witness.original.json", witness_raw, 512 * 1024)
            result["fixtureWitness"] = base.digest_record(witness_raw)
            result["status"] = "READY_FOR_UNCHANGED_RP39"
    except BaseException as error:
        result["error"] = {"type": type(error).__name__, "message": str(error)[:512]}
    finally:
        try:
            after = sources(base, repo, context)
            base.write_json(output / "source-after.original.json", after)
            result["sourceUnchanged"] = before == after
            require(before == after and base.directory_identity(root) == parent_identity, "SOURCE_OR_ROOT_CHANGED")
            result["outputUsage"] = output_usage(output)
            require(free_bytes(output) >= LIVE_FLOOR and time.monotonic() < started + WHOLE_SECONDS, "FINAL_GUARD")
        except BaseException as error:
            result["error"] = result["error"] or {"type": type(error).__name__, "message": str(error)[:512]}
        if result["error"] is not None or not result["sourceUnchanged"]:
            result["status"] = "FAILED"
        result["elapsedSeconds"] = time.monotonic() - started
        base.write_json(output / "result.original.json", result)
    print("CHERRI_DOCUMENT_BROWSER_FIXTURE_RESULT:" + result["status"])
    return 0 if result["status"] == "READY_FOR_UNCHANGED_RP39" else 1


if __name__ == "__main__":
    raise SystemExit(main())
