"""File-only material derivation and immutable native-evidence replay.

The caller is the independently authenticated Go intake. This adapter does not
authenticate its own request, provider records, source inventory, or live test
ancestry. It compares original bytes and reuses the unchanged source parsers and
semantic validators. No signing, import, native execution, or final acceptance
is performed here.
"""
from __future__ import annotations

import argparse
import json
import os
from pathlib import Path
import plistlib
import re
import signal
import stat
import sys
import time

import native_complete_cohort_observation as observation
import native_complete_cohort_replay as replay149
import native_complete_cohorts as cohorts
import native_complete_signing_fixtures as signing
import dedicated53_packets as packets53
import dedicated53_observation as observation53
import dedicated53_replay as replay53
import shortcut_library_identity as library
from native_go_fixture_stream import _decoded, _json, sha

require, keys, exact = cohorts.require, observation.keys, observation.exact
SCHEMA = "cherri-native-complete-intake-bridge-request/1"
COMMON_KEYS = frozenset(("schema", "kind", "bundleRoot", "sourceRoot", "members",
                        "bundleManifest", "source", "sourceReceipt"))
MATERIAL_KEYS = COMMON_KEYS | {"executionProtocol", "packetToken", "producerBindings",
                              "liveSigning", "caseOriginals"}
REPLAY_KEYS = COMMON_KEYS | {"expected", "libraryBindings"}
SELECTION_KEYS = frozenset(("runNonce", "packet", "canonicalExport", "canonicalUnsigned",
                            "canonicalSource", "workflows", "input"))
LIBRARY_KEYS = frozenset(("context", "beforeImport", "afterImport", "importDispatch",
                         "importReceipt", "closing"))
CASE_KEYS = ("key", "requirement", "caseId", "variantId", "dialect", "buildProfile")
PIN_KEYS = frozenset(("path", "bytes", "sha256"))
PROFILE = {
    "schema": "cherri-native-complete-intake-bridge-profile/1",
    "wholeSeconds": 180, "finalReceiptReserveSeconds": 30,
    "requestBytes": 16 * 1024**2, "maximumOutputBytes": 16 * 1024**2,
    "maximumOriginalBytes": 64 * 1024**2,
    "maximumBundleBytes": 512 * 1024**2, "maximumMembers": 20000,
    "children": 0, "network": 0, "nativeCalls": 0,
}
TOKEN = re.compile(r"[0-9a-f]{32}\Z")


def encoded(value):
    return json.dumps(value, ensure_ascii=False, allow_nan=False,
                      sort_keys=True, separators=(",", ":")).encode() + b"\n"


def owned_root(value):
    require(type(value) is str and "\0" not in value, "BRIDGE_ROOT_TYPE")
    p = Path(value)
    require(p.is_absolute() and ".." not in p.parts and p.is_dir()
            and not p.is_symlink() and p.resolve() == p, "BRIDGE_ROOT")
    return p


def nonce(value):
    require(type(value) is str and TOKEN.fullmatch(value) is not None
            and value != "0" * 32, "BRIDGE_CASE_NONCE")
    return value


def selected(files, pin, expected=None, limit=64 * 1024**2):
    """Preserve the selected alias; comparing bytes never substitutes a pin."""
    keys(pin, PIN_KEYS, "BRIDGE_ORIGINAL_PIN")
    raw = files.read(pin, limit)
    if expected is not None:
        require(type(expected) is bytes and raw == expected, "BRIDGE_ORIGINAL_BYTES")
    return dict(pin), raw


def base(request, command):
    keys(request, MATERIAL_KEYS if command == "materials" else REPLAY_KEYS,
         "BRIDGE_REQUEST_FIELDS")
    require(request["schema"] == SCHEMA and request["kind"] in ("case", "dedicated53"),
            "BRIDGE_REQUEST_SCHEMA")
    root, source_root = owned_root(request["bundleRoot"]), owned_root(request["sourceRoot"])
    source = replay149._source_identity(request["source"])
    files = replay149.BundleFiles(root, request["members"])
    for pin in files.members.values():
        require(pin["bytes"] <= PROFILE["maximumOriginalBytes"], "BRIDGE_INDIVIDUAL_BOUND")
    manifest_pin, manifest_raw = selected(files, request["bundleManifest"], limit=2 * 1024**2)
    manifest = _json(manifest_raw)
    manifest_keys = {"schema", "source", "executionProtocol", "acquisition", "contentMembers",
                     "packetGoExport", "cases"}
    if request["kind"] == "case":
        manifest_keys |= {"canonicalGoExports", "liveSigningGoExport"}
    keys(manifest, manifest_keys, "BRIDGE_FINAL_BUNDLE_FIELDS")
    schema = replay149.BUNDLE_SCHEMA if request["kind"] == "case" else replay53.BUNDLE_SCHEMA
    require(manifest["schema"] == schema and exact(manifest["source"], source),
            "BRIDGE_FINAL_BUNDLE_SOURCE")
    others = {name: value for name, value in files.members.items() if name != manifest_pin["path"]}
    require(exact(manifest["contentMembers"], others), "BRIDGE_COMPLETE_CONTENT_INVENTORY")
    receipt, _ = selected(files, request["sourceReceipt"])
    require(receipt["sha256"] == source["sourceReceiptSHA256"], "BRIDGE_EXTERNAL_SOURCE_RECEIPT")
    # These are selected original inventory bytes. Their independent source
    # authentication is the Go caller's obligation, not a flag in this JSON.
    return root, source_root, files, manifest, source, receipt


def close_files(root, members, files):
    files.finish()
    # Re-read even already consumed originals; do not turn a cached read into
    # source-after evidence or accept changed aliases at closure.
    replay149.BundleFiles(root, members).finish()


def packet_rows53(files, manifest, binding, source, token):
    require(type(binding) is dict and type(binding.get("commandSeconds")) in (int, float)
            and binding["commandSeconds"] == 180, "BRIDGE_D53_ORIGINAL_180_SECONDS")
    raw = replay149._producer(files, manifest["packetGoExport"], binding, source, packets53.COMMAND)
    rows = packets53.parse_packets(raw, expected_sha256=sha(raw), packet_token=token)
    result = {row["packet"]["fixtureId"]: row for row in rows}
    require(set(result) == set(packets53.CASE_BY_KEY), "BRIDGE_D53_EXACT_53")
    return result


def producers149(files, manifest, bindings, live, source, token, source_root):
    groups = {group for group, _, _ in cohorts.GROUPS}
    keys(bindings, {"canonical", "packet"}, "BRIDGE_149_PRODUCER_SET")
    keys(bindings["canonical"], groups, "BRIDGE_SEVEN_CANONICAL_BINDINGS")
    keys(manifest["canonicalGoExports"], groups, "BRIDGE_SEVEN_CANONICAL_ORIGINALS")
    streams = {}
    for group, _, _ in cohorts.GROUPS:
        module, _ = cohorts.protocol(group)
        record = manifest["canonicalGoExports"][group]
        raw = replay149._producer(files, record, bindings["canonical"][group],
                                  source, module.EXPORT_COMMAND)
        streams[group] = (raw, sha(raw))
    exports = cohorts.collect_exports(streams)
    variants = {row["key"]: row for row in cohorts.execution_variants(exports)}
    exports_by_key = {row.key: row for row in exports}
    packet_raw = replay149._producer(files, manifest["packetGoExport"], bindings["packet"],
                                     source, cohorts.PACKET_COMMAND)
    packets = cohorts.collect_packets(packet_raw, sha(packet_raw), exports,
        compiler_commit=source["commitSha"], compiler_tree=source["treeSha"], packet_token=token)
    packet_originals = replay149._marker_originals(packet_raw, cohorts.PACKET_MARKER_TEXT,
                                                  cohorts.PACKET_MARKER)
    keys(live, {"producer", "attemptNonce", "testProcessId", "testProcessOriginals"},
         "BRIDGE_LIVE_SIGNING_BINDING")
    # The following are protocol joins, not descendant authentication. The
    # independently selected Go ancestry intake must have succeeded beforehand.
    require(type(live["testProcessId"]) is int and live["testProcessId"] > 1
            and type(live["testProcessOriginals"]) is list and live["testProcessOriginals"],
            "BRIDGE_SELECTED_LIVE_TEST")
    for pin in live["testProcessOriginals"]:
        files.read(pin)
    replay149._live_command(live)
    live_raw = replay149._producer(files, manifest["liveSigningGoExport"], live["producer"], source, None)
    live_rows = signing.collect_live_signing(live_raw, sha(live_raw), root=source_root,
        compiler_commit=source["commitSha"], attempt_nonce=live["attemptNonce"],
        test_process_pid=live["testProcessId"])
    live_originals = replay149._marker_originals(live_raw, signing.MARKER_TEXT, signing.MARKER)
    require(len(variants) == 149 and len(packets) == 139 and len(live_rows) == 10,
            "BRIDGE_ORIGINAL_149_VARIANTS")
    return exports_by_key, variants, packets, packet_originals, live_rows, live_originals


def workflow(files, selection, name, raw, signed=None):
    keys(selection, {"unsigned", "originalSigned"}, "BRIDGE_WORKFLOW_SELECTION")
    unsigned_pin, _ = selected(files, selection["unsigned"], raw, 8 * 1024**2)
    require(type(name) is str and 0 < len(name.encode()) <= 4096 and "\0" not in name,
            "BRIDGE_SOURCE_WORKFLOW_NAME")
    doc = plistlib.loads(raw)
    require(type(doc) is dict and type(doc.get("WFWorkflowActions")) is list
            and doc.get("WFWorkflowName") == name and len(doc["WFWorkflowActions"]) <= 2048,
            "BRIDGE_SOURCE_WORKFLOW_GRAPH")
    signed_pin = None
    if signed is None:
        require(selection["originalSigned"] is None, "BRIDGE_NO_INVENTED_ORIGINAL_SIGNATURE")
    else:
        require(len(signed) >= 16 and signed[:4] == b"AEA1" and any(signed[4:]),
                "BRIDGE_REAL_LIVE_SIGNED_BYTES")
        signed_pin, _ = selected(files, selection["originalSigned"], signed, 16 * 1024**2)
    return {"Name": name, "Unsigned": unsigned_pin, "OriginalSigned": signed_pin,
            "ActionCount": len(doc["WFWorkflowActions"])}


def input149(files, pin, contract):
    mode = contract["mode"]
    if mode == "no-injected-input":
        require(pin is None, "BRIDGE_NO_INJECTED_INPUT")
        return "none", None
    selected_pin, raw = selected(files, pin, limit=16 * 1024**2)
    if mode == "original-dictionary":
        wanted = _decoded(contract["dictionaryJSONBase64"],
            len(cohorts.canonical(contract["dictionary"])), contract["dictionaryJSONSHA256"],
            16 * 1024**2)
        require(raw == wanted and exact(_json(raw), contract["dictionary"]),
                "BRIDGE_ORIGINAL_INPUT_MATRIX")
        return "dictionary-json", selected_pin
    if mode == "recorded-nonempty-caller-dictionary":
        value = _json(raw)
        require(type(value) is dict and value, "BRIDGE_RECORDED_NONEMPTY_INPUT")
        return "dictionary-json", selected_pin
    require(mode == "recorded-original-image-input" and raw.startswith(b"\x89PNG\r\n\x1a\n"),
            "BRIDGE_RECORDED_IMAGE_INPUT")
    return "png-image", selected_pin


def row149(files, selection, export, variant, packets, packet_originals,
           live_rows, live_originals, source, receipt, token, protocol):
    keys(selection, SELECTION_KEYS, "BRIDGE_CASE_SELECTION")
    nonce(selection["runNonce"])
    require(selection["canonicalUnsigned"] is None and selection["canonicalSource"] is None,
            "BRIDGE_149_CANONICAL_FIELDS")
    canonical_pin, _ = selected(files, selection["canonicalExport"], export.original_json, 4 * 1024**2)
    keys(selection["workflows"], {""}, "BRIDGE_149_EMPTY_ROLE")
    live = export.group == "signing"
    if live:
        key = export.case_id + "/" + variant["variantId"]
        item = live_rows[key]
        blob = item["currentUnsigned"]
        unsigned = _decoded(blob["base64"], blob["bytes"], blob["sha256"], 8 * 1024**2)
        signed = signing.blob(item["signedArtifact"], 16 * 1024**2)
        packet_raw = live_originals[signing.PARENT + "/" + key]
        name = item["currentName"]
    else:
        item = packets[variant["key"]]
        unsigned = _decoded(item["unsignedBase64"], item["unsignedBytes"],
                            item["unsignedSHA256"], 8 * 1024**2)
        signed = None
        packet_raw = packet_originals[cohorts.PACKET_PARENT + "/" + variant["key"]]
        name = item["workflowName"]
    packet_pin, _ = selected(files, selection["packet"], packet_raw, 4 * 1024**2)
    mode, seed = input149(files, selection["input"], variant["inputContract"])
    return {
        "Source": dict(source), "SourceReceipt": dict(receipt),
        "Case": {key: variant[key] for key in CASE_KEYS}, "PacketToken": token,
        "Packet": packet_pin, "CanonicalExport": canonical_pin,
        "CanonicalUnsigned": None, "CanonicalSource": None,
        "Workflows": {"": workflow(files, selection["workflows"][""], name, unsigned, signed)},
        "RootRole": "", "LiveSigning": live, "InputMode": mode, "Input": seed,
        "ExpectedDisplays": export.record["expectedDisplays"] if export.group == "loops" else [],
        "MenuChoices": variant["menuSelections"],
        "RequiredRawKeys": sorted(replay149._case_raw_keys(export, variant, protocol)),
    }


def row53(files, selection, checked, source, receipt, token):
    keys(selection, SELECTION_KEYS, "BRIDGE_CASE_SELECTION")
    case_nonce = nonce(selection["runNonce"])
    packet = checked["packet"]
    require(selection["canonicalExport"] is None, "BRIDGE_D53_CANONICAL_FIELDS")
    packet_pin, _ = selected(files, selection["packet"], checked["originalJSON"], 4 * 1024**2)
    canonical_pin, _ = selected(files, selection["canonicalUnsigned"],
                                checked["canonicalUnsigned"], 8 * 1024**2)
    source_pin, _ = selected(files, selection["canonicalSource"], checked["canonicalSource"], 1024**2)
    roles = set(checked["workflows"])
    keys(selection["workflows"], roles, "BRIDGE_D53_EXACT_ROLES")
    workflows = {}
    for role in sorted(roles):
        item = checked["workflows"][role]
        workflows[role] = workflow(files, selection["workflows"][role],
                                  item["packet"]["name"], item["raw"])
    require(sum(item["ActionCount"] for item in workflows.values()) <= 2048,
            "BRIDGE_D53_TOTAL_ENGINE_ACTIONS")
    for role, item in workflows.items():
        require((item["ActionCount"] == 0) ==
                (role == "target" and packet["fixtureId"] in packets53.EMPTY_TARGETS),
                "BRIDGE_D53_ORIGINAL_EMPTY_TARGET_ONLY")
    raw_keys = {"packetExport", "canonicalUnsignedArtifact", "canonicalSource",
                "nativeTrace", "resetRequest", "resetObserved", "engineStart", "engineTerminal"}
    seed, mode = None, "none"
    if packet["requirement"] == "FN04":
        seed, _ = selected(files, selection["input"], ("CHERRI-CALLER-" + case_nonce).encode(), 1024)
        mode = "utf8-text"
        raw_keys.add("inputUTF8")
        if packet["caseId"] != "without_functions":
            raw_keys.add("clipboard")
    else:
        require(selection["input"] is None, "BRIDGE_D53_NO_INJECTED_INPUT")
    displays = ["M02_NOISE"] if packet["fixtureId"] in replay53.SHOWRESULT_CASES else []
    if displays:
        raw_keys.add("uiEvents")
    return {
        "Source": dict(source), "SourceReceipt": dict(receipt),
        "Case": {"key": packet["fixtureId"], "requirement": packet["requirement"],
                 "caseId": packet["caseId"], "variantId": "canonical"},
        "PacketToken": token, "Packet": packet_pin, "CanonicalExport": None,
        "CanonicalUnsigned": canonical_pin, "CanonicalSource": source_pin,
        "Workflows": workflows, "RootRole": checked["rootRole"], "LiveSigning": False,
        "InputMode": mode, "Input": seed, "ExpectedDisplays": displays,
        "MenuChoices": [], "RequiredRawKeys": sorted(raw_keys),
    }


def materials(request):
    root, source_root, files, manifest, source, receipt = base(request, "materials")
    token = nonce(request["packetToken"])
    protocol = request["executionProtocol"]
    require(protocol == manifest["executionProtocol"], "BRIDGE_MATERIAL_PROTOCOL")
    selections = request["caseOriginals"]
    result, nonces = {}, set()
    if request["kind"] == "case":
        require(protocol in ("ios-imported-workflow-engine/1", "ios-shortcuts-x-callback/1"),
                "BRIDGE_ORIGINAL_149_PROTOCOL")
        exports, variants, packets, originals, live, live_originals = producers149(
            files, manifest, request["producerBindings"], request["liveSigning"],
            source, token, source_root)
        keys(selections, set(variants), "BRIDGE_ALL_149_SELECTIONS")
        keys(manifest["cases"], set(variants), "BRIDGE_ALL_149_BUNDLE_CASES")
        for key in sorted(variants):
            variant = variants[key]
            export = exports[variant["requirement"] + "/" + variant["caseId"]]
            result[key] = row149(files, selections[key], export, variant, packets, originals,
                                live, live_originals, source, receipt, token, protocol)
    else:
        require(protocol == observation53.PROTOCOL and request["liveSigning"] is None,
                "BRIDGE_DEDICATED53_PROTOCOL")
        keys(request["producerBindings"], {"packet"}, "BRIDGE_D53_PRODUCER_SET")
        rows = packet_rows53(files, manifest, request["producerBindings"]["packet"], source, token)
        keys(selections, set(rows), "BRIDGE_ALL_53_SELECTIONS")
        keys(manifest["cases"], set(rows), "BRIDGE_ALL_53_BUNDLE_CASES")
        for key in sorted(rows):
            result[key] = row53(files, selections[key], rows[key], source, receipt, token)
    for value in selections.values():
        case_nonce = nonce(value["runNonce"])
        require(case_nonce not in nonces, "BRIDGE_REUSED_CASE_NONCE")
        nonces.add(case_nonce)
    close_files(root, request["members"], files)
    return {"schema": "cherri-native-complete-derived-materials/1", "kind": request["kind"],
            "sourceReceipt": receipt, "cases": result, "nativeExecution": False,
            "formalAcceptance": False}


# Byte-exact pure helper from the reviewed dedicated53 owner; its default
# empty_target=None preserves the ordinary149 rule as well.
def current_library_rows(before, after, expected, dispatch, empty_target=None):
    """Same record/blob across the one run; no count or UUID normalization."""
    b = library.validate_observation(before, expected, "after", empty_target=empty_target)
    a = library.validate_observation(after, expected, "after", empty_target=empty_target)
    require(len(b) == len(a) == 1, "ONE_CURRENT_LIBRARY_RECORD")
    left, right = b[0], a[0]
    require(set(left) == set(right), "CLOSING_LIBRARY_ROW_SHAPE")
    stable = set(left) - {"modifiedUTC", "nativeActionModel"}
    require(all(observation.exact(left[k], right[k]) for k in stable), "CLOSING_LIBRARY_STABLE_FIELDS")
    start, end = library.instant(dispatch["startedAt"]), library.instant(dispatch["finishedAt"])
    require(library.instant(before["readCompletedUTC"]) <= start <= end <=
            library.instant(after["readStartedUTC"]), "LIBRARY_RUN_INTERVAL")
    old, new = library.instant(left["modifiedUTC"]), library.instant(right["modifiedUTC"])
    require(old == new or start <= new <= library.instant(after["readCompletedUTC"]),
            "LIBRARY_MODIFIED_OUTSIDE_RUN")
    return {"before": left, "after": right}


def library_case(files, kind, key, binding, selections, checked=None):
    context = binding["context"]
    roles = {""} if kind == "case" else set(checked["workflows"])
    keys(selections, roles, "BRIDGE_LIBRARY_ROLE_SET")
    if kind == "dedicated53":
        keys(binding["libraryRows"], roles, "BRIDGE_EXPECTED_LIBRARY_ROLE_SET")
    result = {}
    for role in sorted(roles):
        chosen = selections[role]
        keys(chosen, LIBRARY_KEYS, "BRIDGE_LIBRARY_ORIGINAL_SELECTION")
        originals = {field: files.json(pin, 32 * 1024**2) for field, pin in chosen.items()}
        expected = library.context(originals["context"])
        if role == "":
            raw = binding["raw"]
            unsigned_pin, signed_pin = raw["unsignedArtifact"], raw["signedArtifact"]
            name = context["name"]
            import_pin = binding["ownerOriginals"]["importReceipt"]
            closing_pin = binding["ownerOriginals"]["libraryClosing"]
            expected_rows = binding["libraryRows"]
            policy = None
        else:
            workflow_originals = binding["workflowOriginals"][role]
            unsigned_pin, signed_pin = workflow_originals["unsignedArtifact"], workflow_originals["signedArtifact"]
            workflow_original = checked["workflows"][role]
            name = workflow_original["packet"]["name"]
            import_pin = binding["ownerOriginals"]["importReceipt"][role]
            closing_pin = binding["ownerOriginals"]["libraryClosing"][role]
            expected_rows = binding["libraryRows"][role]
            policy = replay53.empty_policy(checked["packet"], role, sha(checked["originalJSON"]))
        unsigned = files.read(unsigned_pin, 8 * 1024**2)
        signed = files.read(signed_pin, 16 * 1024**2)
        if role:
            require(unsigned == checked["workflows"][role]["raw"], "BRIDGE_ROLE_UNSIGNED_BYTES")
        require(len(signed) >= 16 and signed[:4] == b"AEA1" and any(signed[4:]),
                "BRIDGE_LIBRARY_SIGNED_CONTAINER")
        phase = "import-" + ((role + "-") if role else "") + nonce(context["runNonce"])
        wanted_context = {
            "schema": library.CONTEXT_SCHEMA, "phaseId": phase, "expectedName": name,
            "unsignedSHA256": sha(unsigned), "signedSHA256": sha(signed),
        }
        for field in ("runId", "runNonce", "deviceUdid", "compilerCommitSha",
                      "builtHarnessCommitSha", "controllerCommitSha"):
            wanted_context[field] = context[field]
        # The optional configuration hash is part of the actual context
        # original already authenticated by Go, not synthesized here.
        if library.NATIVE_PROBE_CONTEXT_KEY in expected:
            wanted_context[library.NATIVE_PROBE_CONTEXT_KEY] = expected[library.NATIVE_PROBE_CONTEXT_KEY]
        require(exact(expected, wanted_context), "BRIDGE_LIBRARY_EXPECTED_CONTEXT")
        actions, action_sha = library.action_input(unsigned, empty_target=policy)
        for field in ("beforeImport", "afterImport", "closing"):
            item = originals[field]
            require(item.get("expectedActionCount") == len(actions)
                    and type(item.get("expectedActionCount")) is int
                    and item.get("expectedActionsTypedSHA256") == action_sha,
                    "BRIDGE_LIBRARY_FULL_UNSIGNED_GRAPH")
        reconstructed = library.bind_new_record(
            originals["beforeImport"], originals["afterImport"], expected,
            originals["importDispatch"], empty_target=policy)
        require(exact(reconstructed, originals["importReceipt"]), "BRIDGE_IMPORTED_RECEIPT_REPLAY")
        require(files.read(chosen["importReceipt"]) == files.read(import_pin),
                "BRIDGE_IMPORTED_RECEIPT_ALIAS")
        require(files.read(chosen["closing"]) == files.read(closing_pin),
                "BRIDGE_CLOSING_OBSERVATION_ALIAS")
        rows = current_library_rows(originals["afterImport"], originals["closing"], expected,
                                    binding["dispatch"], empty_target=policy)
        require(exact(rows, expected_rows), "BRIDGE_RECONSTRUCTED_LIBRARY_ROWS")
        result[role] = {"originals": {field: dict(pin) for field, pin in chosen.items()},
                        "rowsSHA256": sha(observation.canonical(rows))}
    return result


def replay(request):
    root, source_root, files, manifest, source, receipt = base(request, "replay")
    expected = request["expected"]
    require(type(expected) is dict and exact(expected.get("source"), source),
            "BRIDGE_REPLAY_SOURCE")
    require(expected.get("bundleManifestPath") == request["bundleManifest"]["path"],
            "BRIDGE_REPLAY_MANIFEST_ALIAS")
    require(type(expected.get("acquisition")) is dict
            and exact(expected["acquisition"].get("members"), request["members"]),
            "BRIDGE_REPLAY_EXTERNAL_INVENTORY")
    replay149._acquisition(manifest, expected, files)
    bindings, selections = expected["caseBindings"], request["libraryBindings"]
    require(type(bindings) is dict, "BRIDGE_REPLAY_CASE_BINDINGS")
    keys(selections, set(bindings), "BRIDGE_ALL_LIBRARY_CASES")
    checked = None
    if request["kind"] == "dedicated53":
        checked = packet_rows53(files, manifest, expected["packetProducerBinding"],
                               source, expected["packetToken"])
        keys(bindings, set(checked), "BRIDGE_D53_REPLAY_EXACT_CASES")
    else:
        require(len(bindings) == 149, "BRIDGE_149_REPLAY_CASE_COUNT")
    library_result = {}
    for key in sorted(bindings):
        library_result[key] = library_case(files, request["kind"], key, bindings[key],
                                          selections[key], None if checked is None else checked[key])
    close_files(root, request["members"], files)
    if request["kind"] == "case":
        result = replay149.replay_complete_cohort(source_root, root, manifest, expected)
    else:
        result = replay53.replay_dedicated53_bundle(root, manifest, expected)
    # The immutable replay reads all its originals again. A fresh final read
    # closes aliases selected for the library reconstruction as well.
    replay149.BundleFiles(root, request["members"]).finish()
    return {"schema": "cherri-native-complete-intake-bridge-replay/1",
            "kind": request["kind"], "sourceReceipt": receipt,
            "libraryBindings": library_result, "result": result,
            "nativeExecution": False, "formalAcceptance": False}


def bounded_request(path):
    p = Path(path)
    require(p.is_absolute() and not p.is_symlink() and p.resolve() == p,
            "BRIDGE_REQUEST_PATH")
    before = p.stat()
    require(stat.S_ISREG(before.st_mode) and 0 < before.st_size <= PROFILE["requestBytes"],
            "BRIDGE_REQUEST_BOUND")
    with p.open("rb") as handle:
        raw = handle.read(PROFILE["requestBytes"] + 1)
    after = p.stat()
    require(len(raw) == before.st_size and
            (before.st_dev, before.st_ino, before.st_size, before.st_mtime_ns) ==
            (after.st_dev, after.st_ino, after.st_size, after.st_mtime_ns),
            "BRIDGE_REQUEST_CHANGED")
    return p, raw, _json(raw)


def create_output(path, value, request_path, request):
    p = Path(path)
    require(p.is_absolute() and ".." not in p.parts and not p.exists()
            and not p.is_symlink() and p.parent.is_dir()
            and p.parent.resolve() == p.parent and p != request_path,
            "BRIDGE_CREATE_ONLY_OUTPUT")
    require(not any(p.is_relative_to(owned_root(request[key]))
                    for key in ("bundleRoot", "sourceRoot")),
            "BRIDGE_OUTPUT_OUTSIDE_PROTECTED_INPUTS")
    raw = encoded(value)
    require(len(raw) <= PROFILE["maximumOutputBytes"], "BRIDGE_OUTPUT_BOUND")
    descriptor = {"path": str(p), "bytes": len(raw), "sha256": sha(raw)}
    fd = os.open(p, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    with os.fdopen(fd, "wb") as handle:
        handle.write(raw)
        handle.flush()
        os.fsync(handle.fileno())
    with p.open("rb") as handle:
        reread = handle.read(PROFILE["maximumOutputBytes"] + 1)
    require(reread == raw, "BRIDGE_OUTPUT_READBACK")
    parent = os.open(p.parent, os.O_RDONLY)
    try:
        os.fsync(parent)
    finally:
        os.close(parent)
    return descriptor


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("command", choices=("materials", "replay"))
    parser.add_argument("--request", required=True)
    parser.add_argument("--output", required=True)
    args = parser.parse_args(argv)
    began = time.monotonic()
    active_end = began + PROFILE["wholeSeconds"] - PROFILE["finalReceiptReserveSeconds"]
    previous = signal.getsignal(signal.SIGALRM)

    def expired(_signum, _frame):
        raise TimeoutError("BRIDGE_WHOLE_DEADLINE")

    signal.signal(signal.SIGALRM, expired)
    signal.setitimer(signal.ITIMER_REAL, PROFILE["wholeSeconds"])
    try:
        request_path, original, request = bounded_request(args.request)
        result = materials(request) if args.command == "materials" else replay(request)
        require(time.monotonic() < active_end, "BRIDGE_FINAL_RECEIPT_RESERVE")
        _, after, _ = bounded_request(args.request)
        require(after == original, "BRIDGE_REQUEST_CLOSURE")
        descriptor = create_output(args.output, result, request_path, request)
        print(json.dumps(descriptor, sort_keys=True, separators=(",", ":")), flush=True)
        return 0
    except Exception as error:
        # Never print original case payloads, source text, credentials, or a
        # purported successful result after a partial read/output failure.
        text = str(error)
        code = text if re.fullmatch(r"[A-Z][A-Z0-9_]{0,159}", text) else "BRIDGE_FAILURE"
        print(json.dumps({"schema": "cherri-native-complete-intake-bridge-failure/1",
                          "errorType": type(error).__name__, "code": code},
                         sort_keys=True, separators=(",", ":")), file=sys.stderr, flush=True)
        return 1
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0)
        signal.signal(signal.SIGALRM, previous)


if __name__ == "__main__":
    raise SystemExit(main())
