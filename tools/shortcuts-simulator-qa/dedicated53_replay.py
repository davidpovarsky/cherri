"""Original-artifact replay for the dedicated53 native bundle.

The independent Go intake supplies expected only after authenticating the real
producer and every source/build/device/owned-process/import/cleanup original.
This file re-reads the exact complete archive and performs native semantics. It
never executes a test or workflow and never grants the final runtime union.
"""
from __future__ import annotations

import math
from pathlib import Path
import plistlib
from typing import Any

import native_contract_fixtures as fixtures
from native_complete_cohort_observation import canonical, exact, instant, keys, native_value, require, validate_reset
from native_complete_cohort_replay import BundleFiles, _acquisition, _producer, _source_identity
from shortcut_library_identity import typed_tree
from dedicated53_packets import CASE_BY_KEY, COMMAND, EMPTY_TARGETS, parse_packets
from dedicated53_observation import PROTOCOL, validate_action_values, validate_registry, validate_ui_sequence
from dedicated53_semantics import validate_semantics

BUNDLE_SCHEMA = "cherri-dedicated53-native-bundle/1"
OBSERVATION_SCHEMA = "cherri-dedicated53-case-observation/1"
OWNER_KEYS = frozenset(("sourceBefore", "sourceAfter", "productsBefore", "productsAfter",
                       "ownerResult", "ownerCommand", "ownerProcesses", "deviceLease",
                       "deviceCleanup", "signingReceipt", "importReceipt", "libraryClosing"))
ROLE_OWNER_KEYS = frozenset(("signingReceipt", "importReceipt", "libraryClosing"))
WORKFLOW_ORIGINAL_KEYS = frozenset(("unsignedArtifact", "signedArtifact", "storedActionsPlist",
                                   "libraryRowBefore", "libraryRowAfter", "libraryBlobBefore", "libraryBlobAfter"))
DISPATCH_KEYS = frozenset(("ordinal", "invocationId", "startedAt", "finishedAt",
                          "startedUptime", "finishedUptime"))
SHOWRESULT_CASES = frozenset(("M02/main/return_text", "M02/main/return_empty_text",
                             "M02/main/return_false", "M02/main/return_zero"))


def empty_policy(packet: dict[str, Any], role: str, packet_sha: str) -> dict[str, Any] | None:
    if role != "target" or packet["fixtureId"] not in EMPTY_TARGETS:
        return None
    return {"schema": "cherri-native-empty-target-policy/1", "caseId": packet["fixtureId"],
            "role": "target", "targetName": packet["target"]["name"],
            "unsignedSHA256": packet["target"]["unsignedSha256"], "packetSHA256": packet_sha}


def _stored_workflow(files: BundleFiles, originals: Any, workflow: dict[str, Any],
                     registry: dict[str, Any], library_rows: Any) -> None:
    keys(originals, WORKFLOW_ORIGINAL_KEYS, "D53_WORKFLOW_ORIGINALS")
    unsigned = files.read(originals["unsignedArtifact"], fixtures.MAX_NATIVE)
    signed = files.read(originals["signedArtifact"], 16 * 1024 * 1024)
    require(unsigned == workflow["raw"] and fixtures.sha(unsigned) == registry["unsignedSHA256"]
            and fixtures.sha(signed) == registry["signedSHA256"], "D53_COMPLETE_SIGNED_UNSIGNED")
    require(len(signed) >= 16 and signed[:4] == b"AEA1" and any(signed[4:]), "D53_REAL_SIGNED_CONTAINER")
    try:
        stored = plistlib.loads(files.read(originals["storedActionsPlist"], 16 * 1024 * 1024))
    except (plistlib.InvalidFileException, ValueError, TypeError, OverflowError, RecursionError) as error:
        raise fixtures.FixtureRejected("D53_STORED_ACTIONS_PLIST") from error
    wanted = workflow["document"]["WFWorkflowActions"]
    require(type(stored) is list and exact(stored, wanted)
            and len(stored) == registry["actionCount"], "D53_COMPLETE_STORED_ACTIONS_UNCHANGED")
    require(fixtures.sha(typed_tree(stored)) == registry["storedGraphSHA256"],
            "D53_TYPED_IMPORTED_GRAPH_DIGEST")
    before = files.read(originals["libraryBlobBefore"])
    after = files.read(originals["libraryBlobAfter"])
    require(before == after, "D53_ORIGINAL_LIBRARY_BLOB_UNCHANGED")
    keys(library_rows, {"before", "after"}, "D53_AUTHENTICATED_LIBRARY_ROWS")
    require(exact(files.json(originals["libraryRowBefore"]), library_rows["before"])
            and exact(files.json(originals["libraryRowAfter"]), library_rows["after"]),
            "D53_ACTUAL_ORIGINAL_LIBRARY_ROWS")


def replay_dedicated53_bundle(bundle_root: Path, manifest: dict[str, Any],
                              expected: dict[str, Any]) -> dict[str, Any]:
    """Consume the independent source/process/custody binding, never a self flag."""
    keys(expected, {"source", "executionProtocol", "acquisition", "bundleManifestPath",
                    "packetProducerBinding", "caseBindings", "packetToken"}, "D53_EXPECTED_BINDING")
    keys(manifest, {"schema", "source", "executionProtocol", "acquisition", "contentMembers",
                    "packetGoExport", "cases"}, "D53_BUNDLE_SCHEMA")
    require(manifest["schema"] == BUNDLE_SCHEMA and expected["executionProtocol"] == PROTOCOL
            and manifest["executionProtocol"] == PROTOCOL, "D53_BUNDLE_PROTOCOL")
    source = _source_identity(expected["source"])
    require(exact(manifest["source"], source), "D53_BUNDLE_SOURCE")
    files = BundleFiles(bundle_root, expected["acquisition"]["members"])
    _acquisition(manifest, expected, files)
    producer = expected["packetProducerBinding"]
    require(producer.get("commandSeconds") == 180, "D53_ORIGINAL_THREE_MINUTE_EXPORT")
    stream = _producer(files, manifest["packetGoExport"], producer, source, COMMAND)
    packets = parse_packets(stream, expected_sha256=fixtures.sha(stream), packet_token=expected["packetToken"])
    by_key = {row["packet"]["fixtureId"]: row for row in packets}
    require(set(by_key) == set(CASE_BY_KEY), "D53_ORIGINAL_53_INVENTORY")
    keys(manifest["cases"], set(by_key), "D53_MANIFEST_ALL_53_CASES")
    keys(expected["caseBindings"], set(by_key), "D53_EXPECTED_ALL_53_CASES")
    result_rows, nonces, imported, names = [], set(), set(), set()
    for key in sorted(by_key):
        checked = by_key[key]
        packet = checked["packet"]
        packet_sha = fixtures.sha(checked["originalJSON"])
        roles = set(checked["workflows"])
        binding = expected["caseBindings"][key]
        keys(binding, {"observation", "context", "dispatch", "registry", "raw",
                       "workflowOriginals", "ownerOriginals", "libraryRows"}, "D53_CASE_BINDING")
        require(exact(manifest["cases"][key], binding["observation"]), "D53_CASE_OBSERVATION_PIN")
        row = files.json(binding["observation"], 4 * 1024 * 1024)
        keys(row, {"schema", "case", "context", "dispatch", "registry", "raw",
                   "workflowOriginals", "ownerOriginals"}, "D53_CASE_ORIGINAL")
        require(row["schema"] == OBSERVATION_SCHEMA
                and exact(row["case"], {"key": key, "requirement": packet["requirement"],
                                       "caseId": packet["caseId"], "variantId": "canonical"}),
                "D53_ORIGINAL_CASE_VARIANT")
        for field in ("context", "dispatch", "registry", "raw", "workflowOriginals", "ownerOriginals"):
            require(exact(row[field], binding[field]), "D53_AUTHENTICATED_CASE_" + field)
        context, registry = row["context"], row["registry"]
        validate_registry(context, registry, checked)
        require(context["compilerCommitSha"] == source["commitSha"]
                and context["compilerTreeSha"] == source["treeSha"]
                and context["sourceReceiptSHA256"] == source["sourceReceiptSHA256"]
                and context["controllerCommitSha"] == manifest["acquisition"]["nativeIdentity"]["controllerCommitSha"]
                and context["runId"] == manifest["acquisition"]["nativeIdentity"]["runId"]
                and context["packetSHA256"] == packet_sha, "D53_ACTUAL_SOURCE_NATIVE_OWNER_PACKET")
        require(context["runNonce"] not in nonces, "D53_CASE_NONCE_REUSED")
        nonces.add(context["runNonce"])
        for entry in registry.values():
            require(entry["workflowUUID"].lower() not in imported and entry["name"] not in names,
                    "D53_IMPORTED_ID_OR_NAME_REUSED")
            imported.add(entry["workflowUUID"].lower()); names.add(entry["name"])
        dispatch = row["dispatch"]
        keys(dispatch, DISPATCH_KEYS, "D53_DISPATCH_SCHEMA")
        require(type(dispatch["ordinal"]) is int and dispatch["ordinal"] == 1
                and type(dispatch["invocationId"]) is str and 0 < len(dispatch["invocationId"]) <= 128,
                "D53_ONE_ORIGINAL_DISPATCH")
        require(instant(dispatch["startedAt"]) <= instant(dispatch["finishedAt"])
                and all(type(dispatch[k]) in (int, float) and math.isfinite(dispatch[k])
                        for k in ("startedUptime", "finishedUptime"))
                and 0 <= dispatch["startedUptime"] <= dispatch["finishedUptime"], "D53_DISPATCH_TIME")
        raw = row["raw"]
        raw_keys = {"packetExport", "canonicalUnsignedArtifact", "canonicalSource", "nativeTrace",
                    "resetRequest", "resetObserved", "engineStart", "engineTerminal"}
        if packet["requirement"] == "FN04":
            raw_keys.add("inputUTF8")
            if packet["caseId"] != "without_functions":
                raw_keys.add("clipboard")
        if key in SHOWRESULT_CASES:
            raw_keys.add("uiEvents")
        keys(raw, raw_keys, "D53_REQUIRED_ORIGINAL_CHANNELS")
        for pin in raw.values():
            files.read(pin)
        require(files.read(raw["packetExport"], 4 * 1024 * 1024) == checked["originalJSON"]
                and files.read(raw["canonicalUnsignedArtifact"], fixtures.MAX_NATIVE) == checked["canonicalUnsigned"]
                and files.read(raw["canonicalSource"], fixtures.MAX_SOURCE) == checked["canonicalSource"],
                "D53_EXACT_ORIGINAL_PACKET_CANONICAL_BYTES")
        keys(row["workflowOriginals"], roles, "D53_ALL_IMPORTED_WORKFLOW_ORIGINALS")
        keys(binding["libraryRows"], roles, "D53_ALL_IMPORTED_WORKFLOW_ROWS")
        keys(row["ownerOriginals"], OWNER_KEYS, "D53_COMPLETE_OWNER_ORIGINALS")
        for field, value in row["ownerOriginals"].items():
            if field in ROLE_OWNER_KEYS:
                keys(value, roles, "D53_PER_WORKFLOW_OWNER_RECEIPTS")
                for pin in value.values():
                    files.read(pin)
            else:
                files.read(value)
        for role in sorted(roles):
            _stored_workflow(files, row["workflowOriginals"][role], checked["workflows"][role],
                             registry[role], binding["libraryRows"][role])
            policy = empty_policy(packet, role, packet_sha)
            for field in ("importReceipt", "libraryClosing"):
                original = files.json(row["ownerOriginals"][field][role], 32 * 1024 * 1024)
                require(type(original) is dict, "D53_ROLE_LIBRARY_ORIGINAL")
                if policy is None:
                    require("emptyTargetPolicy" not in original, "D53_NO_GENERIC_EMPTY_POLICY")
                else:
                    require(exact(original.get("emptyTargetPolicy"), policy),
                            "D53_EXACT_ORIGINAL_EMPTY_TARGET_POLICY")
        validate_reset(files.read(raw["resetRequest"]), files.read(raw["resetObserved"]), context["runNonce"])
        native_raw = files.read(raw["nativeTrace"])
        observed = validate_action_values(native_raw, context=context, registry=registry, checked_packet=checked)
        root = observed["frames"][observed["rootFrameId"]]
        require(dispatch["startedUptime"] <= root["startUptime"]
                <= root["finishUptime"] <= dispatch["finishedUptime"], "D53_TRACE_WITHIN_DISPATCH")
        start = files.json(raw["engineStart"])
        keys(start, {"schema", "context", "workflowRegistry", "dispatchInvocationId",
                     "storedWorkflowUUID", "storedGraphSHA256", "rootFrameId", "input"}, "D53_ENGINE_START")
        require(start["schema"] == "cherri-dedicated53-stored-engine-start/1"
                and exact(start["context"], context) and exact(start["workflowRegistry"], registry)
                and start["dispatchInvocationId"] == dispatch["invocationId"]
                and start["storedWorkflowUUID"] == context["workflowUUID"]
                and start["storedGraphSHA256"] == context["storedGraphSHA256"]
                and start["rootFrameId"] == observed["rootFrameId"]
                and exact(native_value(start["input"]).semantic(), observed["rootInput"]),
                "D53_ACTUAL_ENGINE_START_JOIN")
        terminal = files.json(raw["engineTerminal"])
        keys(terminal, {"schema", "context", "dispatchInvocationId", "rootFrameId", "outcome",
                        "error", "cancelled", "nativeTraceOriginal", "storedActionsOriginals",
                        "finishedUptime"}, "D53_ENGINE_TERMINAL")
        expected_stored = {role: row["workflowOriginals"][role]["storedActionsPlist"] for role in roles}
        require(terminal["schema"] == "cherri-dedicated53-stored-engine-terminal/1"
                and exact(terminal["context"], context)
                and terminal["dispatchInvocationId"] == dispatch["invocationId"]
                and terminal["rootFrameId"] == observed["rootFrameId"]
                and terminal["outcome"] == "COMPLETED" and terminal["error"] is None
                and terminal["cancelled"] is False
                and exact(terminal["nativeTraceOriginal"], raw["nativeTrace"])
                and exact(terminal["storedActionsOriginals"], expected_stored)
                and type(terminal["finishedUptime"]) in (int, float)
                and math.isfinite(terminal["finishedUptime"])
                and root["finishUptime"] <= terminal["finishedUptime"] <= dispatch["finishedUptime"],
                "D53_ACTUAL_ENGINE_COMPLETE_GRAPH_CLOSURE")
        auxiliary = {"runNonce": context["runNonce"]}
        for channel in ("inputUTF8", "clipboard"):
            if channel in raw:
                auxiliary[channel] = files.read(raw[channel])
        if key in SHOWRESULT_CASES:
            auxiliary["ui"] = validate_ui_sequence(
                files.read(raw["uiEvents"]), files=files, context=dict(context, shortcutName=context["name"]),
                native=observed, expected_displays=("M02_NOISE",), expected_choices=())
        semantics = validate_semantics(checked, observed, auxiliary)
        result_rows.append({"key": key, "requirement": packet["requirement"], "caseId": packet["caseId"],
                            "variantId": "canonical", "packetSHA256": packet_sha,
                            "observationSHA256": binding["observation"]["sha256"],
                            "workflowRegistry": registry, "nativeTraceSHA256": fixtures.sha(native_raw),
                            "semantics": semantics, "raw": raw,
                            "workflowOriginals": row["workflowOriginals"], "ownerOriginals": row["ownerOriginals"]})
    require(len(result_rows) == 53 and {name: sum(row["requirement"] == name for row in result_rows)
                                      for name in ("T01", "FN04", "M02")} == {"T01": 23, "FN04": 3, "M02": 27},
            "D53_COMPLETE_23_3_27")
    files.finish()
    return {"schema": "cherri-dedicated53-native-replay/1", "source": source, "executionProtocol": PROTOCOL,
            "acquisition": {key: expected["acquisition"][key] for key in ("kind", "nativeIdentity", "custody")},
            "packetGoAcquisition": manifest["packetGoExport"]["acquisition"],
            "packetGoStreamSHA256": fixtures.sha(stream),
            "outcome": "PASS_DEDICATED53_NATIVE_SEMANTICS", "caseCount": 53,
            "requirements": ["T01", "FN04", "M02"], "cases": result_rows,
            "originalsConsumed": dict(files.consumed), "formalAcceptanceGranted": False,
            "fullSafeRuntimeContractVerified": False}
