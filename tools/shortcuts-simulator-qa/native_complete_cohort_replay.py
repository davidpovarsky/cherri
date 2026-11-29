"""Strict source-bound replay of the complete native runtime bundle.

Acquisition and each native owner are independently authenticated by the Go
intake. This module re-reads the same originals and computes semantic results;
it never launches, imports, signs, or dispatches a workflow.
"""
from __future__ import annotations

from pathlib import Path
import plistlib
import re
from typing import Any

from native_go_fixture_stream import FixtureRejected, _decoded, _json, sha
from native_complete_cohort_observation import exact
from native_complete_cohorts import (
    Export, GROUPS, REQUIREMENTS, COMMIT, TOKEN, SHA, MAX_STREAM_TOTAL,
    PACKET_COMMAND, PACKET_PARENT, PACKET_MARKER_TEXT, PACKET_MARKER,
    protocol, collect_exports, execution_variants, collect_packets,
    required_channels, original_providers, _original_payloads, require,
)


# The outer Go intake authenticates the actual repository/run/job/artifact and
# every native owner using its specifically reviewed process schema. These
# concrete bindings are data derived from those originals, never an
# "authenticated" boolean. The Python replay independently re-reads all members.
BUNDLE_SCHEMA = "cherri-native-complete-cohort-bundle/1"
REPLAY_SCHEMA = "cherri-native-complete-replay/1"
MAX_BUNDLE_BYTES = 512 * 1024 * 1024
GITHUB_ACQUISITION_KEYS = frozenset(("kind", "repository", "controllerCommitSha", "runId", "attempt",
                                    "workflowPath", "jobId", "artifactId", "originalIntakeSHA256"))
NATIVE_IDENTITY_KEYS = frozenset(("runId", "hostId", "controllerCommitSha", "ownerSourceSHA256"))
PRODUCER_KEYS = frozenset(("stdout", "stderr", "command", "process", "sourceBefore", "sourceAfter"))
OWNER_ORIGINAL_KEYS = frozenset((
    "sourceBefore", "sourceAfter", "productsBefore", "productsAfter",
    "ownerResult", "ownerCommand", "ownerProcesses", "deviceLease",
    "deviceCleanup", "signingReceipt", "importReceipt", "libraryClosing",
))
CONTEXT_KEYS = frozenset((
    "compilerCommitSha", "compilerTreeSha", "sourceReceiptSHA256",
    "builtHarnessCommitSha", "controllerCommitSha", "runId", "runNonce",
    "deviceUdid", "deviceRuntimeIdentifier", "phaseId", "fixtureId", "name",
    "workflowUUID", "unsignedSHA256", "signedSHA256", "storedGraphSHA256",
    "executionProtocol", "platform", "signedImportExercised", "construction",
    "macOSDiagnostic", "receiverSelfTest",
))
DISPATCH_KEYS = frozenset(("ordinal", "invocationId", "startedAt", "finishedAt",
                           "startedUptime", "finishedUptime"))
BASE_RAW_KEYS = frozenset((
    "canonicalExport", "packetExport", "unsignedArtifact", "signedArtifact",
    "nativeTrace", "resetRequest", "resetObserved", "storedActionsPlist",
    "libraryRowBefore", "libraryRowAfter", "libraryBlobBefore", "libraryBlobAfter",
))


class BundleFiles:
    """Add the independently acquired complete ZIP inventory to OriginalFiles."""
    def __init__(self, root: Path, members: dict[str, Any]):
        from native_complete_cohort_observation import OriginalFiles, keys
        require(type(members) is dict and 0 < len(members) <= 20000, "BUNDLE_MEMBER_INVENTORY")
        total = 0
        for name, pin in members.items():
            keys(pin, {"bytes", "sha256"}, "BUNDLE_MEMBER_PIN")
            require(type(name) is str and type(pin["bytes"]) is int and pin["bytes"] >= 0
                    and type(pin["sha256"]) is str and SHA.fullmatch(pin["sha256"]) is not None,
                    "BUNDLE_MEMBER_PIN_TYPES")
            total += pin["bytes"]
        require(total <= MAX_BUNDLE_BYTES, "BUNDLE_TOTAL_BOUND")
        self.originals = OriginalFiles(root)
        self.members = members

    @property
    def consumed(self) -> dict[str, Any]:
        return self.originals.consumed

    def read(self, pin: Any, limit: int = 64 * 1024 * 1024) -> bytes:
        from native_complete_cohort_observation import keys
        keys(pin, {"path", "bytes", "sha256"}, "BUNDLE_ORIGINAL_PIN")
        require(pin["path"] in self.members
                and exact(self.members[pin["path"]], {"bytes": pin["bytes"], "sha256": pin["sha256"]}),
                "BUNDLE_UNACQUIRED_OR_REBOUND_MEMBER")
        return self.originals.read(pin, limit)

    def json(self, pin: Any, limit: int = 64 * 1024 * 1024) -> Any:
        return _json(self.read(pin, limit))

    def pin(self, name: str) -> dict[str, Any]:
        require(name in self.members, "BUNDLE_REQUIRED_MEMBER")
        return dict(self.members[name], path=name)

    def finish(self) -> None:
        # Even an owner diagnostic which is not a semantic channel must remain
        # an exact original artifact member. No extra archive file is ignored.
        for name in self.members:
            if name not in self.consumed:
                self.read(self.pin(name))


def _github_acquisition(value: Any) -> None:
    from native_complete_cohort_observation import keys
    keys(value, GITHUB_ACQUISITION_KEYS, "GO_GITHUB_ACQUISITION_SCHEMA")
    require(value["kind"] == "github-actions-original-producer/1", "GO_GITHUB_ACQUISITION_KIND")
    for field in ("runId", "attempt", "jobId", "artifactId"):
        require(type(value[field]) is int and value[field] > 0, "GO_ACQUISITION_POSITIVE_" + field)
    require(type(value["controllerCommitSha"]) is str
            and COMMIT.fullmatch(value["controllerCommitSha"]) is not None
            and type(value["originalIntakeSHA256"]) is str
            and SHA.fullmatch(value["originalIntakeSHA256"]) is not None, "GO_ACQUISITION_ORIGINAL_IDENTITY")
    require(type(value["repository"]) is str
            and re.fullmatch(r"[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+", value["repository"]) is not None,
            "GO_ACQUISITION_REPOSITORY")
    require(type(value["workflowPath"]) is str
            and value["workflowPath"].startswith(".github/workflows/")
            and ".." not in value["workflowPath"].split("/"), "GO_ACQUISITION_WORKFLOW")


def _acquisition(manifest: Any, expected: Any, files: BundleFiles) -> None:
    from native_complete_cohort_observation import keys
    authority = expected["acquisition"]
    keys(authority, {"kind", "nativeIdentity", "custody", "members"}, "EXPECTED_NATIVE_ACQUISITION_SCHEMA")
    require(authority["kind"] == "mac-owned-native-custody/1", "GENUINE_MAC_NATIVE_CUSTODY_REQUIRED")
    identity = authority["nativeIdentity"]
    keys(identity, NATIVE_IDENTITY_KEYS, "NATIVE_OWNER_IDENTITY_SCHEMA")
    require(type(identity["runId"]) is str and re.fullmatch(r"[A-Za-z0-9._:-]{1,128}", identity["runId"]) is not None
            and type(identity["hostId"]) is str and 0 < len(identity["hostId"]) <= 256
            and type(identity["controllerCommitSha"]) is str
            and COMMIT.fullmatch(identity["controllerCommitSha"]) is not None
            and type(identity["ownerSourceSHA256"]) is str
            and SHA.fullmatch(identity["ownerSourceSHA256"]) is not None, "ACTUAL_MAC_OWNER_IDENTITY")
    custody = authority["custody"]
    keys(custody, {"archiveBytes", "archiveSHA256", "custodyReceiptSHA256"}, "NATIVE_EXTERNAL_CUSTODY_SCHEMA")
    require(type(custody["archiveBytes"]) is int and 0 < custody["archiveBytes"] <= MAX_BUNDLE_BYTES
            and all(type(custody[k]) is str and SHA.fullmatch(custody[k]) is not None
                    for k in ("archiveSHA256", "custodyReceiptSHA256")), "NATIVE_EXTERNAL_CUSTODY_PINS")
    keys(manifest["acquisition"], {"kind", "nativeIdentity"}, "MANIFEST_NATIVE_ACQUISITION_SCHEMA")
    require(exact(manifest["acquisition"], {"kind": authority["kind"], "nativeIdentity": identity}),
            "NATIVE_PRODUCTION_KNOWN_IDENTITY")
    path = expected["bundleManifestPath"]
    require(type(path) is str and path in files.members, "BUNDLE_MANIFEST_MEMBER")
    actual = files.json(files.pin(path), 2 * 1024 * 1024)
    require(exact(actual, manifest), "BUNDLE_MANIFEST_ORIGINAL")
    # Native archive/custody hashes exist only after packaging. They remain in
    # the external authenticated context, never cyclic claims inside this file.
    # The manifest's own member is the sole content inventory omission.
    wanted = {key: value for key, value in files.members.items() if key != path}
    require(exact(manifest["contentMembers"], wanted), "BUNDLE_SELF_PIN_FREE_INVENTORY")


def _source_identity(value: Any) -> dict[str, str]:
    from native_complete_cohort_observation import keys
    keys(value, {"commitSha", "treeSha", "sourceReceiptSHA256"}, "COMPLETE_SOURCE_SCHEMA")
    require(all(type(value[k]) is str and COMMIT.fullmatch(value[k]) is not None
                for k in ("commitSha", "treeSha"))
            and type(value["sourceReceiptSHA256"]) is str
            and SHA.fullmatch(value["sourceReceiptSHA256"]) is not None, "COMPLETE_SOURCE_IDENTITY")
    return value


def _producer(files: BundleFiles, record: Any, binding: Any, source: dict[str, str],
              original_argv: tuple[str, ...] | None) -> bytes:
    """Replay the actual467 source-bound Go-driver originals.

    Native owners and the live test child's descendant identity are separately
    authenticated by Go; their different schemas are never relabelled here.
    """
    from native_complete_cohort_observation import instant, keys
    keys(record, {"acquisition", "originals"}, "GO_PRODUCER_RECORD")
    pins = record["originals"]
    keys(pins, PRODUCER_KEYS, "GO_PRODUCER_ORIGINALS")
    keys(binding, {"acquisition", "argv", "commandSeconds", "processSchema", "sourceSnapshotSchema",
                   "originals"}, "GO_PRODUCER_BINDING")
    _github_acquisition(record["acquisition"])
    require(exact(record["acquisition"], binding["acquisition"]), "GO_ORIGINAL_GITHUB_JOIN")
    require(exact(pins, binding["originals"]), "GO_PRODUCER_EXPECTED_ORIGINALS")
    require(binding["processSchema"] == "owned-source-process-4672474/1"
            and type(binding["commandSeconds"]) in (int, float)
            and 0 < binding["commandSeconds"] <= 3600, "GO_PRODUCER_REVIEWED_BOUND")
    argv = binding["argv"]
    require(type(argv) is list and all(type(item) is str and item for item in argv)
            and argv and Path(argv[0]).name == "go", "ACTUAL_GO_DRIVER")
    if original_argv is not None:
        require(tuple(argv[1:]) == original_argv[1:], "ORIGINAL_GO_ARGV_PRESERVED")
    command, process = files.json(pins["command"]), files.json(pins["process"])
    stdout, stderr = files.read(pins["stdout"], MAX_STREAM_TOTAL), files.read(pins["stderr"])
    require(type(command) is dict and type(process) is dict and exact(command.get("argv"), argv)
            and exact(process.get("argv"), argv) and command.get("ownershipVerified") is True,
            "GO_COMMAND_PROCESS_IDENTITY")
    for field in ("name", "pid", "pgid", "sid", "startedAt"):
        require(field in command and exact(command[field], process.get(field)),
                "GO_COMMAND_PROCESS_" + field)
    require(all(type(process.get(key)) is int and process[key] > 1 for key in ("pid", "pgid", "sid"))
            and process["pid"] == process["pgid"] == process["sid"], "GO_OWNED_PROCESS_GROUP")
    require(process.get("status") == "PASS" and type(process.get("exitCode")) is int
            and process["exitCode"] == 0 and process.get("timedOut") is False
            and process.get("cancelled") is False and process.get("wholeDeadlineExceeded") is False
            and process.get("error") is None, "GO_ORIGINAL_TERMINAL")
    require(instant(process["startedAt"]) <= instant(process["finishedAt"]), "GO_ORIGINAL_TIME_ORDER")
    cleanup = process.get("cleanup")
    require(type(cleanup) is dict and cleanup.get("parentReaped") is True
            and cleanup.get("noLiveGroupMembers") is True and cleanup.get("errors") == []
            and type(cleanup.get("after")) is dict and cleanup["after"].get("state") == "ABSENT"
            and cleanup["after"].get("live") is False, "GO_ORIGINAL_GROUP_CLOSED")
    for name, raw in (("stdout", stdout), ("stderr", stderr)):
        stream = process.get(name)
        require(type(stream) is dict and stream.get("complete") is True
                and type(stream.get("bytes")) is int and stream["bytes"] == len(raw)
                and stream.get("sha256") == sha(raw), "GO_ORIGINAL_COMPLETE_" + name)
    before, after = files.read(pins["sourceBefore"]), files.read(pins["sourceAfter"])
    require(before == after, "GO_SOURCE_ORIGINAL_BYTES_UNCHANGED")
    snapshot = _json(before)
    mode = binding["sourceSnapshotSchema"]
    if mode == "hosted-source-tree-files":
        require(snapshot.get("source") == source["commitSha"] and snapshot.get("tree") == source["treeSha"]
                and type(snapshot.get("files")) is dict and snapshot["files"], "GO_HOSTED_SOURCE_SNAPSHOT")
    elif mode == "source-owner-tracked-physical-inputs":
        require(snapshot.get("head") == source["commitSha"] and snapshot.get("tree") == source["treeSha"]
                and type(snapshot.get("trackedPhysicalInputs")) is dict
                and snapshot["trackedPhysicalInputs"], "GO_SOURCE_OWNER_SNAPSHOT")
    else:
        raise FixtureRejected("GO_UNREVIEWED_SOURCE_SNAPSHOT_SCHEMA")
    return stdout


def _marker_originals(raw: bytes, marker_text: str, marker: Any) -> dict[str, bytes]:
    """Retain actual decoded payload bytes after a strict stream parser succeeds."""
    from types import SimpleNamespace
    tests: set[str] = set()
    buffers: dict[str, str] = {}
    for line in raw.splitlines():
        row = _json(line)
        if row.get("Action") == "output":
            name = row.get("Test", "")
            buffers[name] = buffers.get(name, "") + row["Output"]
            if marker_text in buffers[name]:
                tests.add(name)
    return _original_payloads(raw, SimpleNamespace(MARKER_TEXT=marker_text, MARKER=marker,
                                                   CASE_BY_TEST={name: None for name in tests}))


def _case_context(value: Any, expected: Any, source: dict[str, str], acquisition: Any,
                  protocol_name: str, variant: Any) -> dict[str, Any]:
    from native_complete_cohort_observation import keys, UUID
    keys(value, CONTEXT_KEYS, "NATIVE_CASE_CONTEXT")
    require(exact(value, expected), "NATIVE_CONTEXT_FROM_AUTHENTICATED_ORIGINALS")
    require(value["compilerCommitSha"] == source["commitSha"]
            and value["compilerTreeSha"] == source["treeSha"]
            and value["sourceReceiptSHA256"] == source["sourceReceiptSHA256"]
            and value["controllerCommitSha"] == acquisition["nativeIdentity"]["controllerCommitSha"]
            and value["runId"] == acquisition["nativeIdentity"]["runId"]
            and value["executionProtocol"] == protocol_name,
            "NATIVE_CASE_SHARED_SOURCE_RUN")
    require(value["platform"] == "iOS" and value["signedImportExercised"] is True
            and value["construction"] == "actual-signed-imported-stored-workflow"
            and value["macOSDiagnostic"] is False and value["receiverSelfTest"] is False,
            "NATIVE_GENUINE_SIGNED_STORED_IOS")
    require(type(value["builtHarnessCommitSha"]) is str
            and COMMIT.fullmatch(value["builtHarnessCommitSha"]) is not None,
            "NATIVE_ACTUAL_HARNESS_SOURCE")
    for key in ("deviceUdid", "workflowUUID"):
        require(type(value[key]) is str and UUID.fullmatch(value[key]) is not None, "NATIVE_UUID_" + key)
    require(type(value["runNonce"]) is str and TOKEN.fullmatch(value["runNonce"]) is not None
            and value["runNonce"] != "0" * 32, "NATIVE_FRESH_NONCE")
    for key in ("phaseId", "fixtureId", "name"):
        require(type(value[key]) is str and 0 < len(value[key].encode()) <= 512, "NATIVE_CONTEXT_" + key)
    require(value["fixtureId"] == variant["key"], "NATIVE_EXACT_VARIANT_FIXTURE")
    return value


def _case_raw_keys(export: Export, variant: Any, protocol_name: str) -> set[str]:
    result = set(BASE_RAW_KEYS)
    if protocol_name == "ios-imported-workflow-engine/1":
        result.update(("engineStart", "engineTerminal"))
    else:
        result.add("callbackEvents")
    channels = required_channels(export, protocol_name)
    if "exact_result_utf8" in channels:
        result.add("resultUTF8")
    if "actual_clipboard" in channels:
        result.add("clipboard")
    if "ordered_original_result_ui" in channels or "original_menu_choices" in channels:
        result.add("uiEvents")
    if "actual_original_provider" in channels:
        result.add("providerTrace")
    if "original_image_input_and_effect" in channels:
        result.add("imageTrace")
    if variant["inputContract"]["mode"] in ("original-dictionary", "recorded-nonempty-caller-dictionary"):
        result.add("inputJSON")
    return result



def _image_originals(files: BundleFiles, observed: Any) -> None:
    """Join every typed Image node to its actual complete encoded PNG original."""
    import struct
    import zlib
    def visit(node: Any) -> None:
        if type(node) is not dict or set(node) != {"kind", "value"}:
            return
        kind, value = node["kind"], node["value"]
        if kind == "Image":
            raw = files.read(value["pngOriginal"], 32 * 1024 * 1024)
            require(len(raw) >= 57 and raw[:8] == b"\x89PNG\r\n\x1a\n", "ACTUAL_IMAGE_PNG_HEADER")
            offset, chunks, seen_data, ended = 8, 0, False, False
            while offset < len(raw):
                require(chunks < 4096 and offset + 12 <= len(raw), "ACTUAL_IMAGE_PNG_CHUNK_BOUND")
                length = struct.unpack(">I", raw[offset:offset + 4])[0]
                kind_bytes = raw[offset + 4:offset + 8]
                end = offset + length + 12
                require(end <= len(raw) and all(65 <= c <= 90 or 97 <= c <= 122 for c in kind_bytes),
                        "ACTUAL_IMAGE_PNG_CHUNK")
                require(zlib.crc32(raw[offset + 4:end - 4]) & 0xffffffff
                        == struct.unpack(">I", raw[end - 4:end])[0], "ACTUAL_IMAGE_PNG_CRC")
                if chunks == 0:
                    require(kind_bytes == b"IHDR" and length == 13, "ACTUAL_IMAGE_PNG_IHDR")
                    width, height = struct.unpack(">II", raw[offset + 8:offset + 16])
                    require(width == value["pixelWidth"] and height == value["pixelHeight"],
                            "ACTUAL_IMAGE_NATIVE_PNG_DIMENSIONS")
                else:
                    require(kind_bytes != b"IHDR", "ACTUAL_IMAGE_PNG_SINGLE_IHDR")
                if kind_bytes == b"IDAT":
                    require(length > 0, "ACTUAL_IMAGE_PNG_IMAGE_DATA")
                    seen_data = True
                if kind_bytes == b"IEND":
                    require(length == 0 and end == len(raw), "ACTUAL_IMAGE_PNG_COMPLETE_END")
                    ended = True
                offset, chunks = end, chunks + 1
            require(ended and seen_data, "ACTUAL_IMAGE_PNG_COMPLETE_ORIGINAL")
        elif kind in ("List", "OrderedSet", "ContentCollection"):
            for child in value:
                visit(child)
        elif kind == "Map":
            for child in value.values():
                visit(child)
    for frame in observed["frames"].values():
        visit(frame["input"]); visit(frame["output"]); visit(frame["actionOutputsAtFinish"])
    for action in observed["actions"]:
        for field in ("input", "inputAtCompletion", "processedParameters", "output"):
            visit(action[field])


def _image_descriptor(files: BundleFiles, descriptor: Any, raw_value: Any) -> dict[str, Any]:
    """Bind the auxiliary descriptor to the actual UIImage leaf and PNG bytes."""
    from native_complete_cohort_observation import keys, native_value
    from native_complete_cohort_semantics import transport
    keys(descriptor, {"nativeClass", "pixelWidth", "pixelHeight", "encodedBytes",
                      "encodedSHA256", "originalPin"}, "ORIGINAL_IMAGE_ENCODED_IDENTITY")
    decoded = native_value(raw_value).semantic()
    image = transport(decoded)
    require(image["kind"] == "Image", "ORIGINAL_IMAGE_ACTUAL_NATIVE_KIND")
    leaves = []
    def visit(value: Any) -> None:
        # native_value already checked every node, depth and representation.
        if type(value) is dict:
            if value.get("kind") == "UIIMAGE_CGIMAGE":
                leaves.append(value)
            else:
                for child in value.values():
                    visit(child)
        elif type(value) is list:
            for child in value:
                visit(child)
    visit(raw_value)
    require(bool(leaves), "ORIGINAL_IMAGE_ACTUAL_UIIMAGE_REQUIRED")
    pin = image["value"]["pngOriginal"]
    require(type(descriptor["nativeClass"]) is str and descriptor["nativeClass"]
            and all(leaf["nativeClass"] == descriptor["nativeClass"]
                    and exact(leaf["pngOriginal"], pin)
                    and leaf["pixelWidth"] == image["value"]["pixelWidth"]
                    and leaf["pixelHeight"] == image["value"]["pixelHeight"] for leaf in leaves),
            "ORIGINAL_IMAGE_SAME_NATIVE_OBJECT_REPRESENTATIONS")
    require(type(descriptor["pixelWidth"]) is int and type(descriptor["pixelHeight"]) is int
            and descriptor["pixelWidth"] == image["value"]["pixelWidth"]
            and descriptor["pixelHeight"] == image["value"]["pixelHeight"]
            and exact(descriptor["originalPin"], pin)
            and type(descriptor["encodedBytes"]) is int
            and descriptor["encodedBytes"] == pin["bytes"]
            and descriptor["encodedSHA256"] == pin["sha256"],
            "ORIGINAL_IMAGE_DESCRIPTOR_NATIVE_IDENTITY")
    data = files.read(pin, 32 * 1024 * 1024)
    require(data and len(data) == descriptor["encodedBytes"]
            and sha(data) == descriptor["encodedSHA256"], "ORIGINAL_IMAGE_FULL_BYTES")
    # Reuse the same complete PNG parser that authenticates every action/frame
    # value, including the native dimensions, all CRCs and the actual end.
    _image_originals(files, {"frames": {"image": {
        "input": decoded, "output": decoded,
        "actionOutputsAtFinish": {"kind": "Absent", "value": None}}}, "actions": []})
    return decoded


def _original_input_mode(variant: Any, observed: Any) -> None:
    """An absent-input variant must have an actually absent workflow input."""
    from native_complete_cohort_semantics import void
    if variant["inputContract"]["mode"] == "no-injected-input":
        require(void(observed["rootInput"]), "ORIGINAL_NO_INJECTED_INPUT_REQUIRED")


def _original_auxiliary(files: BundleFiles, raw: dict[str, Any], export: Export,
                        variant: Any, context: Any) -> dict[str, Any]:
    from native_complete_cohort_observation import keys, native_value
    result: dict[str, Any] = {"unsignedSHA256": context["unsignedSHA256"],
                              "signedSHA256": context["signedSHA256"]}
    if "clipboard" in raw:
        result["clipboard"] = files.read(raw["clipboard"])
    if "inputJSON" in raw:
        input_value = files.json(raw["inputJSON"])
        require(type(input_value) is dict, "ORIGINAL_WORKFLOW_INPUT_DICTIONARY")
        contract = variant["inputContract"]
        if contract["mode"] == "original-dictionary":
            require(exact(input_value, contract["dictionary"]), "ORIGINAL_INPUT_MATRIX_BYTES")
        else:
            require(bool(input_value), "NONEMPTY_RECORDED_CALLER_INPUT")
        result["inputJSON"] = input_value
    if "providerTrace" in raw:
        providers = files.json(raw["providerTrace"])
        keys(providers, {"schema", "runNonce", "workflowUUID", "registrations", "invocations"},
             "ORIGINAL_PROVIDER_TRACE")
        require(providers["schema"] == "cherri-native-original-provider-events/1"
                and providers["runNonce"] == context["runNonce"]
                and providers["workflowUUID"] == context["workflowUUID"], "ORIGINAL_PROVIDER_CONTEXT")
        registrations, invocations = providers["registrations"], providers["invocations"]
        wanted = original_providers(export)
        require(type(registrations) is list and len(registrations) == len(wanted)
                and {r.get("identifier") for r in registrations if type(r) is dict} == set(wanted),
                "ORIGINAL_PROVIDER_REGISTRATION_INVENTORY")
        for record in registrations:
            keys(record, {"identifier", "actualClass", "nativePlatform", "implementationSource",
                          "implementationBinary", "loadedImage"}, "ORIGINAL_PROVIDER_REGISTRATION")
            require(record["nativePlatform"] == "iOS" and type(record["actualClass"]) is str
                    and record["actualClass"], "ORIGINAL_PROVIDER_NATIVE_CLASS")
            require(bool(files.read(record["implementationSource"], 2 * 1024 * 1024))
                    and bool(files.read(record["implementationBinary"], 32 * 1024 * 1024)),
                    "ORIGINAL_PROVIDER_IMPLEMENTATION_BYTES")
            keys(record["loadedImage"], {"path", "platform", "imageUUID", "binarySHA256"},
                 "ORIGINAL_PROVIDER_LOADED_IMAGE")
            require(record["loadedImage"]["platform"] == 7
                    and record["loadedImage"]["binarySHA256"] == record["implementationBinary"]["sha256"],
                    "ORIGINAL_PROVIDER_ACTUAL_IOS_IMAGE")
        require(type(invocations) is list and 0 < len(invocations) <= 10000, "ORIGINAL_PROVIDER_INVOCATIONS")
        normalized = []
        for record in invocations:
            keys(record, {"identifier", "actualClass", "frameId", "invocationId",
                          "processedParameters", "output"}, "ORIGINAL_PROVIDER_INVOCATION")
            require(record["identifier"] in wanted, "ORIGINAL_PROVIDER_ONLY")
            normalized.append(dict(record,
                processedParameters=native_value(record["processedParameters"]).semantic(),
                output=native_value(record["output"]).semantic()))
        result["providers"] = {"registrations": registrations, "invocations": normalized}
    if "imageTrace" in raw:
        image = files.json(raw["imageTrace"])
        keys(image, {"schema", "runNonce", "workflowUUID", "frameId", "invocationId",
                     "input", "output", "nativeInput", "nativeOutput"}, "ORIGINAL_IMAGE_TRACE")
        require(image["schema"] == "cherri-native-original-image-event/1"
                and image["runNonce"] == context["runNonce"] and image["workflowUUID"] == context["workflowUUID"],
                "ORIGINAL_IMAGE_CONTEXT")
        incoming = _image_descriptor(files, image["input"], image["nativeInput"])
        outgoing = _image_descriptor(files, image["output"], image["nativeOutput"])
        result["image"] = dict(image, nativeInput=incoming, nativeOutput=outgoing)
    return result


def _stored_library(files: BundleFiles, raw: Any, unsigned: bytes, context: Any,
                    binding: Any) -> None:
    """Keep original full graph and native library closure; no UUID normalization."""
    from shortcut_library_identity import action_input, typed_tree
    stored = files.read(raw["storedActionsPlist"], 16 * 1024 * 1024)
    actual_actions = plistlib.loads(stored)
    expected_actions, expected_digest = action_input(unsigned)
    require(type(actual_actions) is list and exact(actual_actions, expected_actions),
            "ORIGINAL_IMPORTED_WHOLE_ACTION_GRAPH")
    require(sha(typed_tree(actual_actions)) == expected_digest == context["storedGraphSHA256"],
            "ORIGINAL_LIBRARY_TYPED_GRAPH_DIGEST")
    before, after = files.read(raw["libraryBlobBefore"]), files.read(raw["libraryBlobAfter"])
    require(before == after, "ORIGINAL_LIBRARY_BLOB_UNCHANGED")
    before_row, after_row = files.json(raw["libraryRowBefore"]), files.json(raw["libraryRowAfter"])
    from native_complete_cohort_observation import keys
    keys(binding["libraryRows"], {"before", "after"}, "NATIVE_EXPECTED_LIBRARY_ROWS")
    # The exact stable-field/modifiedUTC rule is checked by the separately
    # reviewed owner adapter in Go, using its actual dispatch interval. Python
    # joins both original typed rows to those independent concrete projections.
    require(exact(before_row, binding["libraryRows"]["before"])
            and exact(after_row, binding["libraryRows"]["after"]), "ORIGINAL_TYPED_LIBRARY_ROWS")


def _live_command(binding: Any) -> None:
    import native_complete_signing_fixtures as live
    argv = binding["producer"]["argv"]
    require(type(argv) is list and len(argv) == 8 and Path(argv[0]).name == "go"
            and tuple(argv[1:4]) == live.EXPORT_COMMAND_PREFIX[1:]
            and type(argv[4]) is str and re.fullmatch(r"-timeout=[1-9][0-9]*(?:s|m)", argv[4]) is not None
            and argv[5:] == ["-run", live.EXPORT_SELECTOR, "."], "LIVE_SIGNING_REVIEWED_GO_COMMAND")
    # argv has eight elements: go/test/json/count/timeout/run/selector/package.
    # Keep the explicit independent binding, without manufacturing a duration.


def replay_complete_cohort(root: Path, bundle_root: Path, manifest: dict[str, Any],
                           expected: dict[str, Any]) -> dict[str, Any]:
    """Offline semantic authority after independent actual source/run intake.

    Expected is constructed by the source-pinned Go intake after authenticating
    the original run/artifact plus every case's real owner, signing, import,
    input, reset and process closure. Native schemas remain explicitly selected
    by that intake; standalone successful JSON summaries cannot construct it.
    """
    import math
    from native_complete_cohort_observation import (
        keys, instant, validate_action_values, validate_callback, validate_reset,
        validate_ui_sequence,
    )
    from native_complete_cohort_semantics import transport, validate_semantics
    keys(expected, {"source", "executionProtocol", "acquisition", "bundleManifestPath",
                    "producerBindings", "caseBindings", "packetToken", "liveSigning"},
         "COMPLETE_EXPECTED_CONTEXT")
    keys(manifest, {"schema", "source", "executionProtocol", "acquisition", "contentMembers",
                    "canonicalGoExports", "packetGoExport", "liveSigningGoExport", "cases"},
         "COMPLETE_BUNDLE_SCHEMA")
    require(manifest["schema"] == BUNDLE_SCHEMA, "COMPLETE_BUNDLE_VERSION")
    source = _source_identity(expected["source"])
    require(exact(manifest["source"], source), "COMPLETE_BUNDLE_SOURCE")
    protocol_name = expected["executionProtocol"]
    require(protocol_name in ("ios-imported-workflow-engine/1", "ios-shortcuts-x-callback/1")
            and manifest["executionProtocol"] == protocol_name, "COMPLETE_PROTOCOL_SELECTION")
    files = BundleFiles(bundle_root, expected["acquisition"]["members"])
    _acquisition(manifest, expected, files)
    keys(expected["producerBindings"], {"canonical", "packet"}, "EXPECTED_PRODUCER_SET")
    require(type(manifest["canonicalGoExports"]) is dict
            and set(manifest["canonicalGoExports"]) == {g for g, _, _ in GROUPS}
            and type(expected["producerBindings"]["canonical"]) is dict
            and set(expected["producerBindings"]["canonical"]) == set(manifest["canonicalGoExports"]),
            "COMPLETE_CANONICAL_PRODUCERS")
    streams = {}
    for group, _, _ in GROUPS:
        module, _ = protocol(group)
        pins = manifest["canonicalGoExports"][group]
        original = _producer(files, pins, expected["producerBindings"]["canonical"][group],
                             source, module.EXPORT_COMMAND)
        streams[group] = (original, pins["originals"]["stdout"]["sha256"])
    exports = collect_exports(streams)
    variants = execution_variants(exports)
    cases = {case.key: case for case in exports}
    packet_raw = _producer(files, manifest["packetGoExport"], expected["producerBindings"]["packet"],
                           source, PACKET_COMMAND)
    packets = collect_packets(packet_raw, sha(packet_raw), exports, compiler_commit=source["commitSha"],
                              compiler_tree=source["treeSha"], packet_token=expected["packetToken"])
    packet_originals = _marker_originals(packet_raw, PACKET_MARKER_TEXT, PACKET_MARKER)
    keys(expected["liveSigning"], {"producer", "attemptNonce", "testProcessId", "testProcessOriginals"},
         "LIVE_SIGNING_EXPECTED_CONTEXT")
    # The independent Go owner must authenticate this real test descendant and
    # its ancestry; the Go driver's PID is not the test process PID.
    require(type(expected["liveSigning"]["testProcessId"]) is int
            and expected["liveSigning"]["testProcessId"] > 1
            and type(expected["liveSigning"]["testProcessOriginals"]) is list
            and expected["liveSigning"]["testProcessOriginals"], "LIVE_SIGNING_ACTUAL_TEST_PROCESS")
    for pin in expected["liveSigning"]["testProcessOriginals"]:
        files.read(pin)
    _live_command(expected["liveSigning"])
    live_raw = _producer(files, manifest["liveSigningGoExport"],
                         expected["liveSigning"]["producer"], source, None)
    import native_complete_signing_fixtures as live
    live_rows = live.collect_live_signing(
        live_raw, sha(live_raw), root=root, compiler_commit=source["commitSha"],
        attempt_nonce=expected["liveSigning"]["attemptNonce"],
        test_process_pid=expected["liveSigning"]["testProcessId"])
    live_originals = _marker_originals(live_raw, live.MARKER_TEXT, live.MARKER)
    require(type(manifest["cases"]) is dict and type(expected["caseBindings"]) is dict
            and set(manifest["cases"]) == set(expected["caseBindings"]) == {v["key"] for v in variants},
            "COMPLETE_149_CASE_BINDINGS")
    result_rows = []
    nonces: set[str] = set()
    imported: set[str] = set()
    for variant in variants:
        key = variant["key"]
        export = cases[variant["requirement"] + "/" + variant["caseId"]]
        binding = expected["caseBindings"][key]
        keys(binding, {"observation", "context", "dispatch", "raw", "ownerOriginals", "libraryRows"},
             "COMPLETE_NATIVE_CASE_BINDING")
        require(exact(manifest["cases"][key], binding["observation"]), "NATIVE_CASE_OBSERVATION_PIN")
        row = files.json(binding["observation"], 4 * 1024 * 1024)
        keys(row, {"schema", "case", "context", "dispatch", "raw", "ownerOriginals"},
             "COMPLETE_NATIVE_CASE_ORIGINAL")
        require(row["schema"] == "cherri-native-complete-case-observation/1"
                and exact(row["case"], {k: variant[k] for k in
                    ("key", "requirement", "caseId", "variantId", "dialect", "buildProfile")}),
                "NATIVE_ORIGINAL_VARIANT_IDENTITY")
        context = _case_context(row["context"], binding["context"], source, manifest["acquisition"],
                                protocol_name, variant)
        require(context["runNonce"] not in nonces and context["workflowUUID"].lower() not in imported,
                "NATIVE_CASE_REPLAYED_NONCE_OR_IMPORTED_ID")
        nonces.add(context["runNonce"]); imported.add(context["workflowUUID"].lower())
        dispatch = row["dispatch"]
        keys(dispatch, DISPATCH_KEYS, "NATIVE_DISPATCH_SCHEMA")
        require(exact(dispatch, binding["dispatch"]) and type(dispatch["ordinal"]) is int
                and dispatch["ordinal"] == 1 and type(dispatch["invocationId"]) is str
                and bool(dispatch["invocationId"]), "NATIVE_SINGLE_ORIGINAL_DISPATCH")
        require(instant(dispatch["startedAt"]) <= instant(dispatch["finishedAt"])
                and all(type(dispatch[k]) in (int, float) and math.isfinite(dispatch[k])
                        for k in ("startedUptime", "finishedUptime"))
                and 0 <= dispatch["startedUptime"] <= dispatch["finishedUptime"],
                "NATIVE_ORIGINAL_DISPATCH_INTERVAL")
        raw = row["raw"]
        keys(raw, _case_raw_keys(export, variant, protocol_name), "ORIGINAL_REQUIRED_CHANNEL_MEMBERS")
        require(exact(raw, binding["raw"]), "NATIVE_ORIGINAL_CHANNEL_PINS")
        keys(row["ownerOriginals"], OWNER_ORIGINAL_KEYS, "NATIVE_COMPLETE_OWNER_ORIGINALS")
        require(exact(row["ownerOriginals"], binding["ownerOriginals"]),
                "NATIVE_AUTHENTICATED_OWNER_ORIGINALS")
        for pin in row["ownerOriginals"].values():
            files.read(pin)
        for pin in raw.values():
            files.read(pin)
        require(files.read(raw["canonicalExport"]) == export.original_json,
                "CASE_ACTUAL_CANONICAL_EXPORT_BYTES")
        if export.group == "signing":
            live_key = export.case_id + "/" + variant["variantId"]
            require(live_key in live_rows, "THIS_LIVE_SIGNING_ENTRY")
            packet = live_rows[live_key]
            test = live.PARENT + "/" + live_key
            require(test in live_originals, "THIS_LIVE_SIGNING_TEST_PAYLOAD")
            payload = live_originals[test]
            unsigned = live.blob(packet["currentUnsigned"], 8 * 1024 * 1024) if set(packet["currentUnsigned"]) == {"bytes", "sha256", "base64"} else _decoded(
                packet["currentUnsigned"]["base64"], packet["currentUnsigned"]["bytes"],
                packet["currentUnsigned"]["sha256"], 8 * 1024 * 1024)
            signed = live.blob(packet["signedArtifact"], 16 * 1024 * 1024)
            require(context["name"] == packet["currentName"], "LIVE_SIGNING_ORIGINAL_NAME")
        else:
            packet = packets[key]
            test = PACKET_PARENT + "/" + key
            require(test in packet_originals, "THIS_FRESH_PACKET_TEST_PAYLOAD")
            payload = packet_originals[test]
            unsigned = _decoded(packet["unsignedBase64"], packet["unsignedBytes"],
                                packet["unsignedSHA256"], 8 * 1024 * 1024)
            signed = files.read(raw["signedArtifact"], 16 * 1024 * 1024)
            require(context["name"] == packet["workflowName"], "FRESH_PACKET_NAME")
        require(files.read(raw["packetExport"]) == payload, "CASE_ACTUAL_PACKET_EXPORT_BYTES")
        require(files.read(raw["unsignedArtifact"], 8 * 1024 * 1024) == unsigned
                and files.read(raw["signedArtifact"], 16 * 1024 * 1024) == signed
                and sha(unsigned) == context["unsignedSHA256"]
                and sha(signed) == context["signedSHA256"], "CASE_COMPLETE_SIGNED_UNSIGNED_BYTES")
        require(len(signed) >= 16 and signed[:4] == b"AEA1" and any(signed[4:]),
                "CASE_REAL_AEA1_CONTAINER_BOUNDARY")
        _stored_library(files, raw, unsigned, context, binding)
        validate_reset(files.read(raw["resetRequest"]), files.read(raw["resetObserved"]), context["runNonce"])
        document = plistlib.loads(unsigned)
        require(type(document) is dict and type(document.get("WFWorkflowActions")) is list,
                "EXECUTED_UNSIGNED_ACTIONS")
        executed_actions = document["WFWorkflowActions"]
        point_export = Export(export.group, export.record, export.original_json,
                              export.go_stream_sha256, export.go_test)
        # Named semantic points retain canonical indices. Every actual action's
        # identity comes from this exact fresh packet, not a previous UUID set.
        points = {}
        for index, action in enumerate(executed_actions):
            parameters = action.get("WFWorkflowActionParameters", {})
            points[str(index)] = {"index": index, "identifier": action["WFWorkflowActionIdentifier"],
                                  "parametersPresent": "WFWorkflowActionParameters" in action,
                                  "uuidPresent": "UUID" in parameters, "uuid": parameters.get("UUID", "")}
        native_raw = files.read(raw["nativeTrace"])
        observed = validate_action_values(native_raw, context=context, action_points=points,
                                          actions=executed_actions)
        _image_originals(files, observed)
        _original_input_mode(variant, observed)
        root_frame = observed["frames"][observed["rootFrameId"]]
        require(dispatch["startedUptime"] <= root_frame["startUptime"]
                <= root_frame["finishUptime"] <= dispatch["finishedUptime"], "TRACE_INSIDE_ACTUAL_DISPATCH")
        auxiliary = _original_auxiliary(files, raw, export, variant, context)
        if export.group == "signing":
            auxiliary["liveSigning"] = packet
        if "uiEvents" in raw:
            displays = tuple(export.record["expectedDisplays"]) if export.group == "loops" else ()
            auxiliary["ui"] = validate_ui_sequence(
                files.read(raw["uiEvents"]), files=files,
                context=dict(context, shortcutName=context["name"]), native=observed,
                expected_displays=displays, expected_choices=tuple(variant["menuSelections"]))
        if protocol_name == "ios-shortcuts-x-callback/1":
            validate_callback(files.json(raw["callbackEvents"]), nonce=context["runNonce"],
                              fixture_id=context["fixtureId"], name=context["name"],
                              expected_utf8=files.read(raw["resultUTF8"]) if "resultUTF8" in raw else None)
        else:
            start = files.json(raw["engineStart"])
            keys(start, {"schema", "context", "dispatchInvocationId", "storedWorkflowUUID",
                         "storedGraphSHA256", "rootFrameId", "input"}, "ACTUAL_STORED_ENGINE_START")
            require(start["schema"] == "cherri-native-stored-engine-start/1"
                    and exact(start["context"], context)
                    and start["dispatchInvocationId"] == dispatch["invocationId"]
                    and start["storedWorkflowUUID"] == context["workflowUUID"]
                    and start["storedGraphSHA256"] == context["storedGraphSHA256"]
                    and start["rootFrameId"] == observed["rootFrameId"], "ACTUAL_ENGINE_ORIGINAL_JOIN")
            from native_complete_cohort_observation import native_value
            require(exact(native_value(start["input"]).semantic(), observed["rootInput"]),
                    "ACTUAL_ENGINE_ORIGINAL_INPUT")
            terminal = files.json(raw["engineTerminal"])
            keys(terminal, {"schema", "context", "dispatchInvocationId", "rootFrameId", "outcome",
                            "error", "cancelled", "nativeTraceOriginal", "storedActionsOriginal",
                            "finishedUptime"}, "ACTUAL_STORED_ENGINE_TERMINAL")
            require(terminal["schema"] == "cherri-native-stored-engine-terminal/1"
                    and exact(terminal["context"], context)
                    and terminal["dispatchInvocationId"] == dispatch["invocationId"]
                    and terminal["rootFrameId"] == observed["rootFrameId"]
                    and terminal["outcome"] == "COMPLETED" and terminal["error"] is None
                    and terminal["cancelled"] is False
                    and exact(terminal["nativeTraceOriginal"], raw["nativeTrace"])
                    and exact(terminal["storedActionsOriginal"], raw["storedActionsPlist"])
                    and type(terminal["finishedUptime"]) in (int, float)
                    and math.isfinite(terminal["finishedUptime"])
                    and root_frame["finishUptime"] <= terminal["finishedUptime"] <= dispatch["finishedUptime"],
                    "ACTUAL_ENGINE_CLOSED_ORIGINALS")
        semantics = validate_semantics(point_export, variant, observed, executed_actions, auxiliary)
        if "resultUTF8" in raw:
            final = transport(observed["finalOutput"])
            require(final["kind"] == "Text" and files.read(raw["resultUTF8"]) == final["value"].encode("utf-8"),
                    "ORIGINAL_TYPED_FINAL_TEXT_BYTES")
        result_row = {key: variant[key] for key in ("requirement", "caseId", "variantId", "dialect", "buildProfile")}
        result_row.update({
            "requiredChannels": list(required_channels(export, protocol_name)),
            "canonicalExportSHA256": sha(export.original_json),
            "canonicalGoStreamSHA256": export.go_stream_sha256,
            "unsignedSHA256": sha(unsigned), "signedSHA256": sha(signed),
            "observationSHA256": binding["observation"]["sha256"],
            "nativeTraceSHA256": sha(native_raw), "originals": dict(raw),
            "ownerOriginals": dict(row["ownerOriginals"]), "semantics": semantics,
        })
        if export.group == "signing":
            result_row.update(liveSigningRecordSHA256=sha(payload), liveSigningGoStreamSHA256=sha(live_raw))
        else:
            result_row.update(packetSHA256=sha(payload), packetGoStreamSHA256=sha(packet_raw))
        result_rows.append(result_row)
    files.finish()
    return {"schema": REPLAY_SCHEMA, "source": source, "executionProtocol": protocol_name,
            "acquisition": {key: expected["acquisition"][key] for key in ("kind", "nativeIdentity", "custody")},
            "goAcquisitions": dict({group: manifest["canonicalGoExports"][group]["acquisition"]
                                     for group, _, _ in GROUPS},
                                    packet=manifest["packetGoExport"]["acquisition"],
                                    liveSigning=manifest["liveSigningGoExport"]["acquisition"]),
            "outcome": "PASS_COMPLETE_21_SEMANTIC_REPLAY", "canonicalCaseCount": len(exports),
            "executionVariantCount": len(result_rows), "requirements": list(REQUIREMENTS),
            "cases": result_rows, "originalsConsumed": dict(files.consumed),
            "formalAcceptanceGranted": False, "fullSafeRuntimeContractVerified": False}
