#!/usr/bin/env python3
"""Verify one already-performed import without changing its failed UI result.

The native witness is a model of copied stored bytes. No function in this module
imports, runs a workflow, changes a database, or claims observed Apple editor AX.
"""
import argparse
from datetime import datetime, timezone
import hashlib
import json
import math
from pathlib import Path
import plistlib
import re

from capture_contract import pin, read_json, require, original_json, verify_pin
from capture_owned import git, module, no_symlink

ROOT = Path(__file__).resolve().parents[2]
library = module(ROOT, "shortcut_library_identity")
DEVICE = "03100A57-3D45-4E53-BE26-2C66BD48E694"
NAME = "qa-scroll-editor-next-4343abda-v2"
UUID = "80DA67BE-35C1-4D9A-82F6-464483576039"
SOURCE = "239af024be87de7f9ebcad176a516b1ed5f3244e"
HARNESS = "071cb1417c0212587affc2824e602c4e1a8fd610"
COMPILER = "a466b1cdfce679a9e87d050623ea0a05dd0b293f"
ORIGINAL_PROBE = "fff603301fd59b176d6143741e1f74b64222379ac892e095bada75a0a19ef292"
GRAPH_SHA = "7e928bf2b5f83aa85c99339fee6a5d4199351dbedf837ff886b543bebcd012ea"
SIGNED_SHA = "255a3d81912b522f02a8f19ecb96e7e57f3c335eec420cfd6d5ebfc0d73dd6b8"
PINS = {
    "source.cherri": "062e68132fe49fb844d1df1c6f88e3241e01ea33be76eecf0b6bc6af261d4321",
    "unsigned.shortcut": "54462ecc8aa363f44cceab9b9b551c0f0746e5c98d9763c07eecd3bc74ad46d6",
    "stored.plist": "9ceba1b41d6995fe1534a8a57f55b3c922d925dc286657c9f632b44b81c64456",
    "diagnostic.json": "de483d7f5b775ec2bdabf2417436bd9c203c96f5900ba9d99be61008c9a00405",
    "context.json": "7eca9a872d066e8989731379cec62aa9c968ba2a58c314f01b20cb7a21cebee2",
    "before.json": "9cb9df7b9baf161b7ce94c738217b9b61a4933cf12005acdc42ccc07cd8cb67f",
    "dispatch.json": "44a31dd066b34cedf23968a8f5683e41d9622acbc7367f0b44b095f0d9eeaf92",
    "ack.json": "bfd27bcf4b493b1c4985d869699616e0f8e5449c2403e78d3ae13ba6e49567f9",
    "failed-phase.json": "d067ac6d9056f707cb3c02b1cd657e77f3972b08bf1f9b5994311cc283d81749",
}
WITNESS_KEYS = {"schema", "evidenceScope", "originalProbeSourceSHA256", "fixtureName",
    "fixtureSourceSHA256", "recordProofSHA256", "boundRecord", "observedCachedActionCount",
    "originalImportAccepted", "observedAppleAX", "workflowExecuted", "databaseOpened", "nativeModel"}
FALSE_CLAIMS = ("originalImportAccepted", "observedAppleAX", "workflowExecuted", "databaseOpened")


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def read_inputs(directory):
    directory = no_symlink(directory)
    values, originals = {}, {}
    for name, expected in PINS.items():
        path = no_symlink(directory / name)
        require(path.is_file() and path.stat().st_size <= 100000, "RETAINED_INPUT_BOUNDS")
        raw = path.read_bytes()
        require(sha(raw) == expected, "RETAINED_INPUT_HASH")
        originals[name] = raw
        values[name] = library.strict_json(raw) if name.endswith(".json") else raw
    return values, originals


def exact_record(diagnostic, stored, unsigned, *, retained):
    require(type(diagnostic) is dict and type(diagnostic.get("nativeRecordCount")) is int
            and diagnostic["nativeRecordCount"] == 1
            and diagnostic.get("sourceSQLWrites") == 0
            and type(diagnostic.get("sourceSQLWrites")) is int
            and diagnostic.get("queryOnly") is True
            and diagnostic.get("exactName") == NAME, "OWNED_RECORD_SCOPE")
    records = diagnostic.get("records")
    require(type(records) is list and len(records) == 1 and type(records[0]) is dict,
            "OWNED_RECORD_UNIQUE")
    row = records[0]
    columns = row.get("nativeColumns")
    require(type(columns) is dict, "OWNED_RECORD_COLUMNS")
    for key, expected in (("Z_PK", 1), ("ZACTIONS", 1), ("ZHIDDENFROMLIBRARYANDSYNC", 0),
                          ("ZTOMBSTONED", 0)):
        require(type(columns.get(key)) is int and columns[key] == expected,
                "OWNED_RECORD_IDENTITY")
    require(columns.get("ZWORKFLOWID") == UUID and columns.get("ZNAME") == NAME,
            "OWNED_RECORD_IDENTITY")
    count = columns.get("ZACTIONCOUNT")
    require(type(count) is int and count in ((0,) if retained else (0, 44)),
            "OWNED_CACHED_COUNT")
    owner = row.get("actionRow")
    require(type(owner) is dict and set(owner) == {"Z_PK", "ZSHORTCUT"}
            and all(type(owner[key]) is int and owner[key] == 1 for key in owner),
            "OWNED_ACTION_OWNER")
    actions = plistlib.loads(stored)
    expected = plistlib.loads(unsigned)
    require(type(actions) is list and len(actions) == 44 and type(expected) is dict
            and library.typed_tree(actions) == library.typed_tree(expected.get("WFWorkflowActions"))
            and sha(library.typed_tree(actions)) == GRAPH_SHA, "OWNED_TYPED_GRAPH")
    require(type(row.get("storedCount")) is int and row["storedCount"] == 44
            and row.get("storedType") == "list"
            and row.get("originalTypedEqualsUnsigned") is True
            and row.get("originalTypedSHA") == GRAPH_SHA
            and row.get("actionIdentifiers") == library.native_action_identifiers(actions),
            "OWNED_RECORD_GRAPH_EVIDENCE")
    blob = row.get("originalActionBlob")
    require(type(blob) is dict and blob.get("sha256") == sha(stored)
            and type(blob.get("bytes")) is int and blob["bytes"] == len(stored),
            "OWNED_RECORD_BLOB")
    return row, actions


def retained_import(values):
    context = library.context(values["context.json"])
    require(context["deviceUdid"] == DEVICE and context["expectedName"] == NAME
            and context["controllerCommitSha"] == SOURCE
            and context["builtHarnessCommitSha"] == HARNESS
            and context["compilerCommitSha"] == COMPILER
            and context["unsignedSHA256"] == PINS["unsigned.shortcut"]
            and context["signedSHA256"] == SIGNED_SHA
            and context["runId"] == "inspector-4343abda-mac1-02"
            and context["runNonce"] == "inspect-ac32cd2e71404b078b3e3cbb87c3affb"
            and context["phaseId"] == "inspector-owned-import", "OWNED_IMPORT_CONTEXT")
    before = values["before.json"]
    library.admit_absence(before, context)
    require(before["expectedActionsTypedSHA256"] == GRAPH_SHA
            and before["expectedActionCount"] == 44, "ORIGINAL_ABSENCE_GRAPH")
    failed = values["failed-phase.json"]
    require(failed.get("schema") == "cherri-owned-capture-phase/1"
            and failed.get("phase") == "import" and failed.get("status") == "FAILED"
            and failed.get("error") == "IMPORT_ACK_NOT_PROVEN"
            and failed.get("sourceCommit") == SOURCE
            and failed.get("runId") == context["runId"]
            and failed.get("runNonce") == context["runNonce"]
            and failed.get("runtimeExecuted") is False
            and failed.get("formalAcceptanceGranted") is False,
            "ORIGINAL_IMPORT_FAILURE_MUST_REMAIN")
    dispatch, ack = values["dispatch.json"], values["ack.json"]
    require(dispatch.get("outcome") == "EXITED" and dispatch.get("timedOut") is False
            and type(dispatch.get("exitCode")) is int and dispatch["exitCode"] == 0
            and dispatch.get("parentReaped") is True
            and type(dispatch.get("timeoutSeconds")) is int and dispatch["timeoutSeconds"] == 60,
            "ORIGINAL_DISPATCH_CONTRACT")
    command = dispatch.get("command")
    require(type(command) is list and len(command) == 5
            and command[:4] == ["xcrun", "simctl", "openurl", DEVICE]
            and command[4] == "file:///Users/m1/builds/cherri-next-inspector-capture-4343abda/runs/inspector-01/phase-sign-02/"
                              + NAME + ".shortcut", "ORIGINAL_DISPATCH_IDENTITY")
    require(ack.get("id") == "import-f95b1e9ba8d24795b7265d59302fce08"
            and ack.get("operation") == "import" and ack.get("name") == NAME
            and ack.get("outcome") == "AMBIGUOUS_NAMED_LIBRARY_CELLS",
            "ORIGINAL_UI_FAILURE_MUST_REMAIN")
    timing = ack.get("importTiming")
    require(type(timing) is dict and timing.get("dispatchState") == "EXITED"
            and timing.get("sheetIdentityMatched") is True and timing.get("sheetCanTap") is True
            and timing.get("sheetSelectionReason") == "UNIQUE_CURRENT_NAMED_CONTAINER"
            and type(timing.get("sheetCurrentContainerCount")) is int
            and timing["sheetCurrentContainerCount"] == 1
            and type(timing.get("libraryCurrentNamedCellCount")) is int
            and timing["libraryCurrentNamedCellCount"] == 2
            and timing.get("librarySelectionReason") == "AMBIGUOUS_NAMED_LIBRARY_CELLS",
            "ORIGINAL_SHEET_AND_AMBIGUITY")
    at = library.instant
    require(at(before["readCompletedUTC"]) <= at(dispatch["startedUTC"])
            <= at(dispatch["completedUTC"]) <= at(timing["addObservedUTC"])
            <= at(timing["sheetMatchedAfterCaptureUTC"]) <= at(timing["addTappedUTC"])
            <= at(timing["librarySelectionObservedUTC"]) <= at(failed["completedUTC"]),
            "ORIGINAL_IMPORT_TIMELINE")
    require(at(timing["addTappedUTC"]) <= at(timing["currentSearchDeadlineUTC"])
            and at(dispatch["completedUTC"]) <= at(timing["dispatchDeadlineUTC"]),
            "ORIGINAL_IMPORT_BUDGET")
    diagnostic = values["diagnostic.json"]
    require(diagnostic.get("schema") == "cherri-owned-import-failure-typed-diagnostic/1"
            and diagnostic.get("originalImportAccepted") is False
            and diagnostic.get("workflowExecuted") is False
            and diagnostic.get("originalGuardFailure") == ack["outcome"],
            "ORIGINAL_DIAGNOSTIC_SCOPE")
    row, actions = exact_record(diagnostic, values["stored.plist"], values["unsigned.shortcut"], retained=True)
    created = at(library.apple_date(row["nativeColumns"]["ZCREATIONDATE"]))
    modified = at(library.apple_date(row["nativeColumns"]["ZMODIFICATIONDATE"]))
    require(at(dispatch["startedUTC"]) <= created <= modified <= at(diagnostic["at"])
            and at(failed["completedUTC"]) <= at(diagnostic["at"]), "ORIGINAL_RECORD_TIMELINE")
    # The record may be prepared before Add; never invent a later creation time.
    return context, row, actions


def native_witness(value, context, row, actions):
    require(type(value) is dict and set(value) == WITNESS_KEYS
            and value["schema"] == "cherri-owned-stored-graph-witness/1"
            and value["evidenceScope"] == "IN_MEMORY_NATIVE_MODEL_OF_COPIED_STORED_GRAPH",
            "WITNESS_SCOPE")
    require(all(value[key] is False for key in FALSE_CLAIMS), "WITNESS_CLAIM_OVERREACH")
    require(value["originalProbeSourceSHA256"] == ORIGINAL_PROBE
            and value["fixtureName"] == NAME
            and value["fixtureSourceSHA256"] == PINS["source.cherri"]
            and value["recordProofSHA256"] == PINS["diagnostic.json"], "WITNESS_ORIGINAL_INPUTS")
    bound = value["boundRecord"]
    require(type(bound) is dict and set(bound) == {"rowId", "actionRowId", "workflowUUID"}
            and type(bound["rowId"]) is int and bound["rowId"] == 1
            and type(bound["actionRowId"]) is int and bound["actionRowId"] == 1
            and bound["workflowUUID"] == UUID
            and type(value["observedCachedActionCount"]) is int
            and value["observedCachedActionCount"] == 0, "WITNESS_RECORD_IDENTITY")
    model_row = {"actionsBlobSHA256": PINS["stored.plist"], "storedActionCount": 44,
        "expectedActionCount": 44, "actionIdentifiers": row["actionIdentifiers"],
        "actionsTypedSHA256": GRAPH_SHA}
    # This is the actual nested native payload, not a reconstructed model.
    return library.validate_native_model_stdout(library.canonical(value["nativeModel"]),
        model_row, context, stored_actions=actions)


def fresh_record(value, stored, unsigned, observed_now):
    require(value.get("schema") == "cherri-owned-current-record-observation/1"
            and value.get("deviceUdid") == DEVICE
            and value.get("workflowExecuted") is False, "CURRENT_RECORD_SCOPE")
    started, ended = library.instant(value["readStartedUTC"]), library.instant(value["readCompletedUTC"])
    require(observed_now.tzinfo is not None and started <= ended <= observed_now
            and 0 <= (observed_now - ended).total_seconds() <= 300
            and 0 <= (ended - started).total_seconds() <= 8, "CURRENT_RECORD_FRESHNESS")
    return exact_record(value, stored, unsigned, retained=False)


def native_process(build, process, raw, input_root, *, repository=ROOT):
    repository, input_root = no_symlink(repository), no_symlink(input_root)
    require(build.get("schema") == "cherri-owned-native-witness-build/1"
            and build.get("platform") == "darwin"
            and type(build.get("exitCode")) is int and build["exitCode"] == 0,
            "WITNESS_BUILD_REQUIRED")
    source = repository / "tools/inspector-owned-capture/owned_stored_graph_witness.m"
    require(build.get("source") == pin(source)
            and build.get("sourceCommit") == git(repository, "rev-parse", "HEAD").decode().strip(),
            "WITNESS_SOURCE_CHANGED")
    original = repository / "tools/inspector-owned-capture/provenance/original_workflow_action_model_probe.m"
    require(pin(original)["sha256"] == ORIGINAL_PROBE, "ORIGINAL_PROBE_CHANGED")
    require(type(build.get("sourceCommit")) is str
            and re.fullmatch(r"[0-9a-f]{40}", build["sourceCommit"]), "WITNESS_COMMIT_REQUIRED")
    for tracked in (source, original, Path(__file__).resolve()):
        require(git(repository, "show", build["sourceCommit"] + ":" + str(tracked.relative_to(repository)))
                == tracked.read_bytes(), "WITNESS_COMMITTED_SOURCE_CHANGED")
    git(repository, "diff", "--exit-code", "6506154c32dbca375016dfd22bee1fe3c1dd3c3d",
        build["sourceCommit"], "--", "tools/shortcuts-simulator-qa")
    executable = no_symlink(verify_pin(build["executable"]))
    expected_executable = repository.parent / "evidence/native-witness-build01/owned-stored-graph-witness"
    require(executable == expected_executable, "WITNESS_EXECUTABLE_SCOPE")
    require(executable.read_bytes()[:8] == bytes.fromhex("cffaedfe0c000001"),
            "WITNESS_EXECUTABLE_PLATFORM")
    sdk = build.get("sdkPath")
    require(type(sdk) is str and Path(sdk).is_absolute() and ".." not in Path(sdk).parts
            and sdk.endswith("/iPhoneSimulator27.0.sdk"), "WITNESS_SIMULATOR_SDK")
    recipe = ["/usr/bin/xcrun", "--sdk", "iphonesimulator", "clang",
        "-target", "arm64-apple-ios27.0-simulator", "-isysroot", sdk,
        "-fno-objc-arc", "-fblocks",
        "-fmodules-cache-path=" + str(expected_executable.parent / "ModuleCache.noindex"),
        "-framework", "Foundation", str(source), "-o", str(executable)]
    require(build.get("argv") == recipe, "WITNESS_BUILD_RECIPE")
    argv = ["/usr/bin/xcrun", "simctl", "spawn", DEVICE, str(executable),
        str(input_root / "stored.plist"), str(input_root / "unsigned.shortcut"), NAME,
        str(input_root / "source.cherri"), str(input_root / "diagnostic.json")]
    require(process.get("schema") == "cherri-owned-native-witness-process/1"
            and process.get("argv") == argv
            and process.get("sourceCommit") == build["sourceCommit"]
            and process.get("source") == build["source"]
            and process.get("executable") == build["executable"]
            and process.get("deviceUdid") == DEVICE, "WITNESS_PROCESS_IDENTITY")
    require(type(process.get("exitCode")) is int and process["exitCode"] == 0
            and process.get("parentReaped") is True and process.get("timedOut") is False
            and type(process.get("timeoutSeconds")) is int and process["timeoutSeconds"] == 12
            and type(process.get("elapsedSeconds")) in (int, float)
            and math.isfinite(process["elapsedSeconds"])
            and 0 <= process["elapsedSeconds"] <= 12, "WITNESS_PROCESS_RESULT")
    elapsed = (library.instant(process["completedUTC"]) - library.instant(process["startedUTC"])).total_seconds()
    require(0 <= elapsed <= 12, "WITNESS_PROCESS_DEADLINE")
    require(process.get("inputsBefore") == process.get("inputsAfter")
            and set(process.get("inputsBefore", {})) == set(PINS)
            and all(process["inputsBefore"][name] == expected for name, expected in PINS.items()),
            "WITNESS_PROCESS_INPUTS")
    stdout = verify_pin(process["stdout"])
    verify_pin(process["stderr"])
    require(stdout.read_bytes() == raw, "WITNESS_OUTPUT_CHANGED")


def report(values, originals, *, native=None, current=None):
    context, row, _ = retained_import(values)
    result = {"schema": "cherri-owned-import-verification-only/1",
        "status": "RETAINED_DIAGNOSTIC_ONLY" if native is None else "COPIED_STORED_GRAPH_VERIFIED",
        "fixture": NAME, "deviceUdid": DEVICE, "originalContext": context,
        "originalInputSHA256": {name: sha(raw) for name, raw in originals.items()},
        "originalImportStatus": "FAILED", "originalImportFailure": "AMBIGUOUS_NAMED_LIBRARY_CELLS",
        "originalLibraryFailure": "LIBRARY_STORED_ACTIONS",
        "originalSheetIdentityMatched": True, "originalAddTapped": True,
        "originalCachedActionCount": row["nativeColumns"]["ZACTIONCOUNT"],
        "storedTypedActionCount": 44, "storedTypedSHA256": GRAPH_SHA,
        "nativeRecord": {"rowId": 1, "actionRowId": 1, "workflowUUID": UUID},
        "uiSelectionUnresolved": True, "observedAppleEditorAX": False,
        "originalImportAccepted": False, "workflowExecuted": False,
        "formalAcceptanceGranted": False, "diagnosticCaptureAccepted": False}
    if native is not None:
        require(current is not None, "FRESH_RECORD_REQUIRED")
        result["nativeCopiedGraph"] = native
        result["currentRecordObservation"] = current
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--inputs", required=True)
    parser.add_argument("--out", required=True)
    parser.add_argument("--retained-only", action="store_true")
    for name in ("native-output", "native-process", "native-build", "current"):
        parser.add_argument("--" + name)
    args = parser.parse_args()
    inputs = no_symlink(args.inputs)
    values, originals = read_inputs(inputs)
    context, row, actions = retained_import(values)
    paths = (args.native_output, args.native_process, args.native_build, args.current)
    if args.retained_only:
        require(all(path is None for path in paths), "AUDIT_CANNOT_ADOPT_NATIVE_CLAIMS")
        result = report(values, originals)
    else:
        require(all(path is not None for path in paths), "COMPLETE_VERIFICATION_INPUTS_REQUIRED")
        output = no_symlink(args.native_output)
        require(output.stat().st_size <= 16 * 1024 * 1024, "WITNESS_OUTPUT_BOUNDS")
        raw = output.read_bytes()
        native_process(read_json(args.native_build), read_json(args.native_process), raw, inputs)
        native = native_witness(library.strict_json(raw), context, row, actions)
        current = read_json(args.current)
        fresh_record(current, values["stored.plist"], values["unsigned.shortcut"],
                     datetime.now(timezone.utc))
        result = report(values, originals, native=native, current=current)
        result["newEvidence"] = {name: pin(path) for name, path in zip(
            ("nativeOutput", "nativeProcess", "nativeBuild", "currentRecord"), paths)}
    output = no_symlink(args.out)
    require(output.parent.is_dir() and not output.exists(), "VERIFICATION_OUTPUT_CREATE_ONLY")
    original_json(output, result)
    print(json.dumps({"status": result["status"], "output": pin(output),
                      "originalImportAccepted": False, "observedAppleEditorAX": False}))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
