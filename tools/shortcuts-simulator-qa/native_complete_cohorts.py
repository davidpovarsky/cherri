"""Collect the complete original native runtime programs from their real Go streams.

Each family keeps its existing parser, exact Go argv, event inventory, source
bytes and complete graph oracle. This module does not replace a producer with a
prebuilt test executable, run native shortcuts, or grant an acceptance tier.
The separately closed owner authenticates source/toolchain/process/stream
provenance before using the collected export objects.
"""
from __future__ import annotations

import base64
from dataclasses import dataclass
from pathlib import Path
import importlib
import json
import plistlib
import re
from typing import Any

from native_complete_cohort_observation import exact

from native_go_fixture_stream import FixtureRejected, _decoded, _json, parse_complete_exports, sha

SCHEMA = "cherri-native-complete-export-bundle/1"
INPUT_SCHEMA = "cherri-native-complete-packet-inputs/1"
MAX_STREAM_TOTAL = 192 * 1024 * 1024
REQUIREMENTS = (
    "F02", "RP12", "RP14", "RP15", "RP17", "RP18", "RP19", "RP21",
    "RP22", "RP24", "RP25", "RP26", "BRG08", "BRG10", "BRG11",
    "BRG12", "BRG13", "BRG14", "BRG15", "BRG16", "BRG26",
)
GROUPS = (
    ("flow", "native_flow_contract_fixtures", 3),
    ("loops", "native_loop_contract_fixtures", 3),
    ("numeric", "native_numeric_contract_fixtures", 37),
    ("typed", "native_typed_default_fixtures", 14),
    ("rp12", "native_rp12_original_fixtures", 50),
    ("signing", "native_explicit_signing_fixtures", 2),
    ("supplement", "native_complete_supplement_fixtures", 13),
)
COUNTS = {
    "F02": 1, "RP12": 50, "RP14": 1, "RP15": 1, "RP17": 1,
    "RP18": 1, "RP19": 1, "RP21": 18, "RP22": 1, "RP24": 1,
    "RP25": 13, "RP26": 3, "BRG08": 1, "BRG10": 1, "BRG11": 1,
    "BRG12": 1, "BRG13": 1, "BRG14": 7, "BRG15": 1, "BRG16": 15, "BRG26": 2,
}
COMMIT = re.compile(r"[0-9a-f]{40}\Z")
TOKEN = re.compile(r"[0-9a-f]{32}\Z")
SHA = re.compile(r"[0-9a-f]{64}\Z")


def require(condition: bool, code: str) -> None:
    if not condition:
        raise FixtureRejected(code)


def canonical(value: Any) -> bytes:
    return json.dumps(value, ensure_ascii=False, sort_keys=True,
                      separators=(",", ":"), allow_nan=False).encode("utf-8")


@dataclass(frozen=True)
class Export:
    group: str
    record: dict[str, Any]
    original_json: bytes
    go_stream_sha256: str
    go_test: str

    @property
    def requirement(self) -> str:
        return self.record["requirement"]

    @property
    def case_id(self) -> str:
        return self.record["caseId"]

    @property
    def key(self) -> str:
        return self.requirement + "/" + self.case_id

    @property
    def dialect(self) -> str:
        return self.record.get("dialect", "v2")

    @property
    def build_profile(self) -> str:
        # Every existing exporter uses CompileSourceToPlist's explicit empty
        # options contract, which the pinned build_profile.go defines as Debug.
        return self.record.get("buildProfile", "debug")

    @property
    def source(self) -> bytes:
        record = self.record["currentSource"] if self.group == "signing" else {
            "base64": self.record["sourceBase64"], "sha256": self.record["sourceSha256"],
            "bytes": self.record["sourceBytes"]}
        return _decoded(record["base64"], record["bytes"], record["sha256"], 1024 * 1024)

    @property
    def unsigned(self) -> bytes:
        record = self.record["currentUnsigned"] if self.group == "signing" else {
            "base64": self.record["unsignedBase64"], "sha256": self.record["unsignedSha256"],
            "bytes": self.record["unsignedBytes"]}
        return _decoded(record["base64"], record["bytes"], record["sha256"], 8 * 1024 * 1024)

    def input(self) -> dict[str, Any]:
        """Keep the exact original export, not a second expected-value registry."""
        return {"group": self.group, "requirement": self.requirement, "caseId": self.case_id,
                "dialect": self.dialect, "buildProfile": self.build_profile,
                "canonicalExportBase64": base64.b64encode(self.original_json).decode("ascii"),
                "canonicalExportSHA256": sha(self.original_json),
                "canonicalExportBytes": len(self.original_json),
                "canonicalGoStreamSHA256": self.go_stream_sha256, "canonicalGoTest": self.go_test,
                "sourceBase64": base64.b64encode(self.source).decode("ascii"),
                "sourceSHA256": sha(self.source), "sourceBytes": len(self.source),
                "canonicalUnsignedBase64": base64.b64encode(self.unsigned).decode("ascii"),
                "canonicalUnsignedSHA256": sha(self.unsigned), "canonicalUnsignedBytes": len(self.unsigned),
                "liveSigningEntryContractRequired": self.group == "signing"}


def protocol(group: str):
    found = [item for item in GROUPS if item[0] == group]
    require(len(found) == 1, "UNKNOWN_ORIGINAL_EXPORT_GROUP")
    _, name, count = found[0]
    module = importlib.import_module(name)
    if group == "supplement":
        # This 456-event producer retains all original 443 events and its independently reviewed
        # 15-minute Go invocation. The six historical routes retain their
        # exact three-minute command and option order below.
        expected = ("go", "test", "-count=1", "-json", "-timeout=15m",
                    "-run", module.PROTOCOL["selector"], ".")
        require(module.EXPORT_COMMAND == expected, "ORIGINAL_SUPPLEMENT_GO_PRODUCER_COMMAND")
    else:
        require(type(module.EXPORT_COMMAND) is tuple
                and module.EXPORT_COMMAND[:5] == ("go", "test", "-json", "-count=1", "-timeout=3m")
                and module.EXPORT_COMMAND[-1] == ".", "ORIGINAL_GO_PRODUCER_COMMAND")
    return module, count


def _original_payloads(raw: bytes, module: Any) -> dict[str, bytes]:
    """Recover the exact marker bytes only after the original parser accepted."""
    buffers: dict[str, str] = {}
    result: dict[str, bytes] = {}
    for line in raw.splitlines():
        event = _json(line)
        if event.get("Action") != "output":
            continue
        test = event.get("Test", "")
        text = buffers.get(test, "") + event["Output"]
        while "\n" in text:
            output, text = text.split("\n", 1)
            if module.MARKER_TEXT not in output:
                continue
            match = module.MARKER.fullmatch(output)
            require(match is not None and test not in result, "ORIGINAL_EXPORT_PAYLOAD")
            result[test] = _decoded(match[3], int(match[2]), match[1], 16 * 1024 * 1024)
        buffers[test] = text
    require(set(result) == set(module.CASE_BY_TEST), "ORIGINAL_EXPORT_PAYLOAD_INVENTORY")
    return result


def collect_group(group: str, raw: bytes, digest: str) -> tuple[Export, ...]:
    module, count = protocol(group)
    values = module.parse_exports(raw, expected_sha256=digest)
    require(type(values) is tuple and len(values) == count, "ORIGINAL_EXPORT_COUNT")
    payloads = _original_payloads(raw, module)
    by_key: dict[str, tuple[str, bytes]] = {}
    for test, original in payloads.items():
        decoded = _json(original)
        key = decoded["requirement"] + "/" + decoded["caseId"]
        require(key not in by_key, "DUPLICATE_ORIGINAL_CASE")
        by_key[key] = (test, original)
    result: list[Export] = []
    for record in values:
        key = record["requirement"] + "/" + record["caseId"]
        require(key in by_key, "ORIGINAL_EXPORT_MISSING")
        test, original = by_key.pop(key)
        require(canonical(_json(original)) == canonical(record), "ORIGINAL_EXPORT_REENCODED_VALUE_CHANGED")
        item = Export(group, record, original, digest, test)
        require(item.requirement in REQUIREMENTS and item.dialect in ("v2", "legacy")
                and item.build_profile == "debug", "ORIGINAL_CASE_MODE")
        # Decode source/native bytes at collection time, not only when a later
        # consumer asks for them. The original family parser is still authority.
        require(bool(item.source) and bool(item.unsigned), "ORIGINAL_CASE_BYTES")
        result.append(item)
    require(not by_key, "EXTRA_ORIGINAL_CASE")
    return tuple(result)


def collect_exports(streams: dict[str, tuple[bytes, str]]) -> tuple[Export, ...]:
    """Require all seven actual streams and all122 original positive programs."""
    require(type(streams) is dict and set(streams) == {item[0] for item in GROUPS},
            "COMPLETE_SEVEN_GROUP_INVENTORY")
    require(all(type(value) is tuple and len(value) == 2 and type(value[0]) is bytes
                and type(value[1]) is str for value in streams.values()), "ORIGINAL_STREAM_BINDINGS")
    require(sum(len(value[0]) for value in streams.values()) <= MAX_STREAM_TOTAL,
            "COMPLETE_GO_STREAM_TOTAL")
    result: list[Export] = []
    digests: set[str] = set()
    for group, _, _ in GROUPS:
        raw, digest = streams[group]
        require(type(digest) is str and SHA.fullmatch(digest) is not None and digest not in digests,
                "BORROWED_EXPORT_STREAM")
        digests.add(digest)
        result.extend(collect_group(group, raw, digest))
    require(len(result) == 122 and len({case.key for case in result}) == 122,
            "COMPLETE_ORIGINAL_CASE_INVENTORY")
    counts = {requirement: sum(case.requirement == requirement for case in result)
              for requirement in REQUIREMENTS}
    require(counts == COUNTS, "COMPLETE_ORIGINAL_REQUIREMENT_COUNTS")
    return tuple(result)


def packet_inputs(exports: tuple[Export, ...], *, compiler_commit: str, compiler_tree: str,
                  packet_token: str) -> bytes:
    require(COMMIT.fullmatch(compiler_commit) is not None
            and COMMIT.fullmatch(compiler_tree) is not None, "FINAL_COMPILER_IDENTITY")
    require(TOKEN.fullmatch(packet_token) is not None and packet_token != "0" * 32,
            "FRESH_COMPLETE_PACKET_TOKEN")
    require(type(exports) is tuple and len(exports) == 122
            and len({item.key for item in exports}) == 122, "COMPLETE_PACKET_INPUT_CASES")
    require({key: sum(item.requirement == key for item in exports) for key in REQUIREMENTS} == COUNTS,
            "COMPLETE_PACKET_INPUT_REQUIREMENTS")
    value = {"schema": INPUT_SCHEMA, "compilerCommitSha": compiler_commit,
             "compilerTreeSha": compiler_tree, "packetToken": packet_token,
             "cases": [case.input() for case in exports],
             "nativeExecuted": False, "formalAcceptanceGranted": False}
    return canonical(value) + b"\n"


def actions(export: Export) -> list[dict[str, Any]]:
    document = plistlib.loads(export.unsigned)
    require(type(document) is dict and type(document.get("WFWorkflowActions")) is list,
            "ORIGINAL_ACTION_ARRAY")
    return document["WFWorkflowActions"]


def all_action_points(export: Export) -> dict[str, dict[str, Any]]:
    """Retain every original identity, including absence of a parameters map."""
    points: dict[str, dict[str, Any]] = {}
    for index, action in enumerate(actions(export)):
        require(type(action) is dict and type(action.get("WFWorkflowActionIdentifier")) is str,
                "ORIGINAL_ACTION_ENVELOPE")
        present = "WFWorkflowActionParameters" in action
        parameters = action.get("WFWorkflowActionParameters", {})
        require(type(parameters) is dict, "ORIGINAL_PARAMETER_ENVELOPE")
        identity = parameters.get("UUID", "")
        require(type(identity) is str, "ORIGINAL_ACTION_UUID_TYPE")
        points[str(index)] = {"index": index, "identifier": action["WFWorkflowActionIdentifier"],
                              "parametersPresent": present,
                              "uuidPresent": "UUID" in parameters, "uuid": identity}
    return points


def required_channels(export: Export, execution_protocol: str | None = None) -> tuple[str, ...]:
    """Select observation mechanisms from the fixed original family, not a recorder."""
    require(execution_protocol in (None, "ios-imported-workflow-engine/1",
                                   "ios-shortcuts-x-callback/1"), "EXECUTION_PROTOCOL")
    base = ["fresh_reset", "exact_signed_import", "exact_owner_closure",
            "original_typed_action_values"]
    if execution_protocol == "ios-imported-workflow-engine/1":
        base.append("actual_stored_engine_start")
    elif execution_protocol == "ios-shortcuts-x-callback/1":
        base.append("actual_callback")
    if export.group == "flow" or export.requirement in ("RP19", "BRG08"):
        return tuple(base + ["exact_result_utf8"])
    if export.group == "loops":
        return tuple(base + ["ordered_original_result_ui"])
    if export.group == "numeric":
        extra = []
        if export.requirement in ("RP15", "BRG16"):
            extra.append("actual_clipboard")
        if export.requirement in ("RP21", "BRG16"):
            extra.append("actual_lookup_execution_count")
        return tuple(base + extra)
    if export.group == "typed":
        extra = []
        if export.record["requiredEffects"]:
            extra.append("ordered_original_native_effects")
        return tuple(base + extra)
    if export.group == "rp12":
        extra = ["original_evaluation_count_order_bindings"]
        partition = export.record["originalCase"]["prerequisitePartition"]
        if partition == "provider":
            extra.append("actual_original_provider")
        elif partition == "image":
            extra.append("original_image_input_and_effect")
        return tuple(base + extra)
    if export.group == "signing":
        return tuple(base + ["original_A_then_B_live_signing_entries",
                             "original_B_intermediate"])
    require(export.group == "supplement", "UNSUPPORTED_ORIGINAL_GROUP")
    extra = []
    if export.record["requiredOriginalProviders"]:
        extra.append("actual_original_provider")
    if export.requirement == "BRG14" and export.case_id == "joined_values":
        extra.extend(["original_menu_choices", "actual_clipboard"])
    if export.requirement in ("RP14", "BRG10"):
        extra.append("actual_clipboard")
    if export.requirement == "RP26":
        extra.append("original_partial_marker_input_matrix")
    return tuple(base + extra)


VARIANT_SCHEMA = "cherri-native-complete-execution-inventory/1"
SIGNING_VARIANTS = ("bytes.multipart", "bytes.json", "file.multipart", "file.json", "mobile")
INPUT_NAMES = ("empty_dictionary", "marker_only", "magic_only", "wrong_magic",
               "wrong_marker", "present_empty_magic", "valid_private_markers")


def original_providers(export: Export) -> tuple[str, ...]:
    if export.group == "rp12":
        case = export.record["originalCase"]
        return (case["requiredProvider"],) if case["prerequisitePartition"] == "provider" else ()
    if export.group == "supplement":
        return tuple(export.record["requiredOriginalProviders"])
    return ()


def _variant(export: Export, variant_id: str, input_contract: dict[str, Any],
             menu: tuple[str, ...] = (), signing_entry: str | None = None) -> dict[str, Any]:
    return {
        "key": export.key + "/" + variant_id, "requirement": export.requirement,
        "caseId": export.case_id, "variantId": variant_id, "group": export.group,
        "dialect": export.dialect, "buildProfile": export.build_profile,
        "canonicalExportSHA256": sha(export.original_json), "sourceSHA256": sha(export.source),
        "requiredChannels": list(required_channels(export)),
        "requiredOriginalProviders": list(original_providers(export)),
        "inputContract": input_contract, "menuSelections": list(menu),
        "liveSigningEntry": signing_entry,
    }


def execution_variants(exports: tuple[Export, ...]) -> tuple[dict[str, Any], ...]:
    """Derive all149 runs from the same122 authenticated original exports.

    Nonempty caller/image specimens are genuine runtime inputs whose original
    bytes and observed start types must be independently retained. They are
    explicitly not relabelled as a specimen fixed by the original Go program.
    """
    require(type(exports) is tuple and len(exports) == 122
            and len({case.key for case in exports}) == 122, "VARIANT_ORIGINAL_CASES")
    result: list[dict[str, Any]] = []
    for export in exports:
        if export.requirement == "RP26":
            record = export.record
            rows = record["inputCases"]
            require(type(rows) is list and tuple(row["name"] for row in rows) == INPUT_NAMES
                    and all(type(row) is dict and set(row) == {"name", "input", "dispatch"}
                            and type(row["input"]) is dict and type(row["dispatch"]) is bool
                            for row in rows), "ORIGINAL_RP26_VARIANT_ROWS")
            for row in rows:
                input_bytes = canonical(row["input"])
                result.append(_variant(export, "input." + row["name"], {
                    "mode": "original-dictionary", "matrixSHA256": record["inputMatrixSha256"],
                    "originalRowName": row["name"], "originalDispatchSelection": row["dispatch"],
                    "dictionary": row["input"], "dictionaryJSONBase64": base64.b64encode(input_bytes).decode("ascii"),
                    "dictionaryJSONSHA256": sha(input_bytes), "inputMatrixScope": record["inputMatrixScope"],
                    "requiresActualDictionaryAtWorkflowStart": True,
                }))
        elif export.requirement == "BRG14" and export.case_id == "joined_values":
            choices = export.record["expectedLanguageSemantics"]["requiredMenuSelections"]
            require(type(choices) is list and choices == ["A", "B"], "ORIGINAL_MENU_VARIANTS")
            for choice in choices:
                result.append(_variant(export, "menu." + choice,
                                       {"mode": "no-injected-input"}, (choice,)))
        elif export.requirement == "BRG26":
            require(export.group == "signing" and export.case_id in ("v2", "legacy"),
                    "ORIGINAL_SIGNING_VARIANTS")
            for entry in SIGNING_VARIANTS:
                result.append(_variant(export, entry, {"mode": "no-injected-input"},
                                       signing_entry=entry))
        elif export.requirement == "BRG15":
            result.append(_variant(export, "original", {
                "mode": "recorded-nonempty-caller-dictionary",
                "fixedByOriginalSource": False,
                "requiresActualDictionaryAtWorkflowStart": True,
                "comparison": "exact typed start/caller/ShortcutInput restoration; preserve original source",
            }))
        elif export.group == "rp12" and export.record["originalCase"]["prerequisitePartition"] == "image":
            result.append(_variant(export, "original", {
                "mode": "recorded-original-image-input", "fixedByOriginalSource": False,
                "comparison": "same authenticated input image, original argument order and actual native resize result",
            }))
        else:
            result.append(_variant(export, "original", {"mode": "no-injected-input"}))
    require(len(result) == 149 and len({row["key"] for row in result}) == 149,
            "COMPLETE_EXECUTION_VARIANTS")
    require(sum(row["requirement"] == "RP26" for row in result) == 21
            and sum(row["requirement"] == "BRG14" for row in result) == 8
            and sum(row["requirement"] == "BRG26" for row in result) == 10,
            "ORIGINAL_VARIANT_COUNTS")
    return tuple(result)


def inventory(exports: tuple[Export, ...], *, compiler_commit: str,
              compiler_tree: str) -> dict[str, Any]:
    require(type(compiler_commit) is str and COMMIT.fullmatch(compiler_commit) is not None
            and type(compiler_tree) is str and COMMIT.fullmatch(compiler_tree) is not None,
            "INVENTORY_SOURCE_IDENTITY")
    variants = execution_variants(exports)
    return {"schema": VARIANT_SCHEMA, "compilerCommitSha": compiler_commit,
            "compilerTreeSha": compiler_tree, "canonicalCaseCount": len(exports),
            "executionVariantCount": len(variants), "requirementCount": len(REQUIREMENTS),
            "cases": [{"group": case.group, "requirement": case.requirement, "caseId": case.case_id,
                       "dialect": case.dialect, "buildProfile": case.build_profile,
                       "canonicalExportSHA256": sha(case.original_json),
                       "canonicalGoStreamSHA256": case.go_stream_sha256,
                       "canonicalGoTest": case.go_test, "sourceSHA256": sha(case.source),
                       "canonicalUnsignedSHA256": sha(case.unsigned)}
                      for case in exports],
            "variants": list(variants), "nativeExecuted": False,
            "formalAcceptanceGranted": False}


PACKET_SCHEMA = "cherri-native-complete-packet/1"
PACKET_PARENT = "TestP15NativeCompleteRuntimePackets"
PACKET_GRAPH_PARENT = "TestP15NativeCompletePacketGraphGuards"
PACKET_INPUT_PARENT = "TestP15NativeCompletePacketInputGuards"
PACKET_SELF_PARENT = "TestP15NativeCompletePacketSelfDescriptorGuards"
PACKET_SELF_FAULTS = ("wrong_nested_name", "wrong_self_flag", "wrong_self_kind",
                     "extra_descriptor_field", "missing_self_field", "missing_descriptor",
                     "authored_dictionary_rewritten")
PACKET_GRAPH_FAULTS = ("action_missing", "action_extra", "source_literal_changed",
                       "self_call_changed", "unknown_root_value", "parameter_presence", "duplicate_uuid")
PACKET_COMMAND = ("go", "test", "-json", "-count=1", "-timeout=3m", "-run",
                  "^(" + "|".join((PACKET_PARENT, PACKET_GRAPH_PARENT, PACKET_INPUT_PARENT,
                                    PACKET_SELF_PARENT)) + ")$", ".")
PACKET_MARKER_TEXT = "P15_NATIVE_COMPLETE_PACKET"
PACKET_MARKER = re.compile(
    r"^\s*p15_native_complete_packet_test.go:[0-9]+: P15_NATIVE_COMPLETE_PACKET "
    r"sha256=([0-9a-f]{64}) bytes=([1-9][0-9]*) base64=([A-Za-z0-9+/]+={0,2})$"
)
NATIVE_UUID = re.compile(r"[0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}\Z")
CONTROL_ACTIONS = frozenset(("is.workflow.actions.conditional", "is.workflow.actions.choosefrommenu",
                             "is.workflow.actions.repeat.count", "is.workflow.actions.repeat.each"))


def packet_name(key: str, token: str) -> str:
    require(type(key) is str and 0 < len(key) <= 512 and "\x00" not in key
            and type(token) is str and TOKEN.fullmatch(token) is not None and token != "0" * 32,
            "PACKET_UNIQUE_NAME")
    return "CherriNative_" + sha(key.encode())[:20] + "_" + token


EMPTY_PRIVATE_NAME = re.compile(
    r"(__cherri_scope_[1-9][0-9]*_emptyList_)([0-9A-Fa-f-]{36})\Z")
MEASURE_INPUT_NAME = re.compile(r"(__cherri_block_[0-9A-F]{32})_input\Z")
MEASURE_LOCAL_SUFFIX = re.compile(r"_([1-9][0-9]*)_([A-Za-z_][A-Za-z_0-9]*)\Z")


def _private_source_measures(source: bytes) -> list[dict[str, Any]] | None:
    """A conservative source-ownership proof, not another Cherri compiler.

    Quoted data and comments are opaque. Only an actual unqualified measure
    token, literal JSON string label, and balanced body authorize a scope.
    Native/import/provenance syntax and authored private namespaces retain
    literal comparison. Unsupported source forms cannot acquire a name map.
    """
    text = source.decode("utf-8", errors="strict")
    tokens: list[tuple[str, str]] = []
    i = 0
    forbidden = {"native", "rawAction", "rawWorkflow", "rawParameters",
                 "include", "import", "setVariable", "appendVariable"}
    while i < len(text):
        c = text[i]
        if c in " \t\n\r\v\f":
            i += 1
            continue
        if text.startswith("//", i):
            end = text.find("\n", i + 2)
            i = len(text) if end < 0 else end + 1
            continue
        if text.startswith("/*", i):
            end = text.find("*/", i + 2)
            if end < 0:
                return None
            i = end + 2
            continue
        if c == '"':
            end, escaped = i + 1, False
            while end < len(text):
                if not escaped and text[end] == '"':
                    break
                if not escaped and text[end] == "\\":
                    escaped = True
                else:
                    escaped = False
                end += 1
            if end == len(text):
                return None
            try:
                value = json.loads(text[i:end + 1])
            except (ValueError, TypeError):
                return None
            if type(value) is not str or "__cherri" in value.lower() or "is.workflow.actions." in value:
                return None
            tokens.append(("string", value))
            i = end + 1
            continue
        if c.isascii() and (c.isalpha() or c == "_"):
            end = i + 1
            while end < len(text) and text[end].isascii() and (text[end].isalnum() or text[end] == "_"):
                end += 1
            value = text[i:end]
            if value in forbidden or value.lower().startswith("__cherri"):
                return None
            tokens.append(("word", value))
            i = end
            continue
        if c in "#@'" or ord(c) == 96 or not c.isascii():
            return None
        tokens.append(("punct", c))
        i += 1

    stack: list[tuple[str, int]] = []
    closing: dict[int, int] = {}
    for index, (kind, value) in enumerate(tokens):
        if kind != "punct":
            continue
        if value in "({[":
            stack.append((value, index))
        elif value in ")}]":
            if not stack or "({["[")}]".index(value)] != stack[-1][0]:
                return None
            _, opening = stack.pop()
            closing[opening] = index
    if stack:
        return None
    measures = []
    for index, token in enumerate(tokens):
        if token != ("word", "measure"):
            continue
        if index and tokens[index - 1][1] in (".", "function", "action"):
            return None
        cursor = index + 1
        if cursor >= len(tokens) or tokens[cursor] != ("punct", "("):
            return None
        cursor += 1
        if tokens[cursor:cursor + 2] == [("word", "label"), ("punct", ":")]:
            cursor += 2
        if cursor >= len(tokens) or tokens[cursor][0] != "string" or not tokens[cursor][1].strip():
            return None
        label = tokens[cursor][1]
        cursor += 1
        if tokens[cursor:cursor + 2] != [("punct", ")"), ("punct", "{")]:
            return None
        opening = cursor + 1
        end = closing.get(opening)
        if end is None:
            return None
        names = set()
        for local in range(opening + 1, end):
            if tokens[local] in (("word", "var"), ("word", "let")):
                if local + 1 >= end or tokens[local + 1][0] != "word":
                    return None
                names.add(tokens[local + 1][1])
        measures.append({"label": label, "locals": names})
    return measures


def _private_graph_binding(left: list[Any], right: list[Any], source: bytes,
                           native_ids: dict[str, str], control_ids: dict[str, str]) -> dict[str, Any]:
    proof: dict[str, Any] = {"variables": {}, "scopes": {}, "outputs": {}}
    measures = _private_source_measures(source)
    if measures is None:
        return proof
    authored = source.decode("utf-8", errors="strict").lower()
    inverse: dict[str, str] = {}
    used_measures: set[int] = set()
    local_names: set[str] = set()

    def params(action: Any, identifier: str) -> dict[str, Any]:
        require(type(action) is dict
                and set(action) == {"WFWorkflowActionIdentifier", "WFWorkflowActionParameters"}
                and action["WFWorkflowActionIdentifier"] == "is.workflow.actions." + identifier
                and type(action["WFWorkflowActionParameters"]) is dict,
                "PACKET_PRIVATE_ACTION_RECIPE")
        return action["WFWorkflowActionParameters"]

    def variable(name: str) -> dict[str, Any]:
        return {"WFSerializationType": "WFTextTokenAttachment",
                "Value": {"Type": "Variable", "VariableName": name}}

    def output(identity: str) -> dict[str, Any]:
        return {"WFSerializationType": "WFTextTokenAttachment",
                "Value": {"Type": "ActionOutput", "OutputUUID": identity,
                          "OutputName": "Time Between Dates"}}

    def date_text(value: dict[str, Any]) -> dict[str, Any]:
        return {"WFSerializationType": "WFTextTokenString",
                "Value": {"string": "\ufffc", "attachmentsByRange": {"{0, 1}": value}}}

    def bind(before: str, after: Any) -> None:
        require(type(after) is str and before and after
                and before.lower() not in authored and after.lower() not in authored,
                "PACKET_PRIVATE_SOURCE_EXCLUSION")
        require(proof["variables"].get(before, after) == after
                and inverse.get(after, before) == before, "PACKET_PRIVATE_VARIABLE_BIJECTION")
        proof["variables"][before] = after
        inverse[after] = before

    def definitions(actions: list[Any], name: str) -> list[int]:
        return [index for index, action in enumerate(actions)
                if type(action) is dict
                and action.get("WFWorkflowActionIdentifier") in
                ("is.workflow.actions.setvariable", "is.workflow.actions.appendvariable")
                and type(action.get("WFWorkflowActionParameters")) is dict
                and action["WFWorkflowActionParameters"].get("WFVariableName") == name]

    for index, action in enumerate(left):
        if type(action) is not dict or action.get("WFWorkflowActionIdentifier") != "is.workflow.actions.setvariable":
            continue
        original = action.get("WFWorkflowActionParameters")
        if type(original) is not dict or type(original.get("WFVariableName")) is not str:
            continue
        name = original["WFVariableName"]
        match = EMPTY_PRIVATE_NAME.fullmatch(name)
        if match:
            require(0 < index < len(left) - 1 and NATIVE_UUID.fullmatch(match[2]) is not None,
                    "PACKET_PRIVATE_EMPTY_POSITION")
            for actions, expected_name, identity in (
                    (left, name, match[2]),
                    (right, match[1] + str(native_ids.get(match[2], "")), native_ids.get(match[2]))):
                require(actions[index - 1] == {"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"},
                        "PACKET_PRIVATE_EMPTY_CLEAR")
                require(exact(params(actions[index], "setvariable"), {"WFVariableName": expected_name}),
                        "PACKET_PRIVATE_EMPTY_STORE")
                read = params(actions[index + 1], "getvariable")
                require(set(read) in ({"UUID", "WFVariable"}, {"UUID", "WFVariable", "CustomOutputName"})
                        and type(identity) is str and read.get("UUID") == identity
                        and exact(read.get("WFVariable"), variable(expected_name))
                        and definitions(actions, expected_name) == [index],
                        "PACKET_PRIVATE_EMPTY_PRODUCER_LINK")
            bind(name, match[1] + native_ids[match[2]])
            continue

        match = MEASURE_INPUT_NAME.fullmatch(name)
        if not match:
            continue
        require(index + 2 < len(left), "PACKET_PRIVATE_MEASURE_POSITION")
        fresh = params(right[index], "setvariable").get("WFVariableName")
        fresh_match = MEASURE_INPUT_NAME.fullmatch(fresh) if type(fresh) is str else None
        require(fresh_match is not None, "PACKET_PRIVATE_MEASURE_SCOPE")
        prefix, next_prefix = match[1], fresh_match[1]
        require(prefix not in proof["scopes"] and next_prefix not in proof["scopes"].values(),
                "PACKET_PRIVATE_SCOPE_BIJECTION")
        for scope, identities in ((prefix, set(native_ids) | set(control_ids)),
                                  (next_prefix, set(native_ids.values()) | set(control_ids.values()))):
            compact = scope[len("__cherri_block_"):].lower()
            require(compact != "0" * 32
                    and compact not in {identity.replace("-", "").lower() for identity in identities},
                    "PACKET_PRIVATE_SCOPE_IDENTITY_COLLISION")
        timer = params(left[index + 1], "setvariable").get("WFVariableName")
        chosen = next((ordinal for ordinal, measure in enumerate(measures)
                       if ordinal not in used_measures and
                       timer == "__cherri_debug_timer_" +
                       sha((measure["label"] + ":" + prefix).encode())[:16]), None)
        require(chosen is not None, "PACKET_PRIVATE_SOURCE_LABEL_AND_TIMER")
        measure = measures[chosen]
        next_timer = "__cherri_debug_timer_" + sha((measure["label"] + ":" + next_prefix).encode())[:16]
        stop_indices = []
        timer_token = date_text({"Type": "Variable", "VariableName": timer})
        for stop_index in range(index + 3, len(left)):
            candidate = left[stop_index]
            if (type(candidate) is dict and
                    candidate.get("WFWorkflowActionIdentifier") == "is.workflow.actions.gettimebetweendates"
                    and type(candidate.get("WFWorkflowActionParameters")) is dict
                    and exact(candidate["WFWorkflowActionParameters"].get("WFTimeUntilFromDate"), timer_token)):
                stop_indices.append(stop_index)
        require(len(stop_indices) == 1 and stop_indices[0] + 2 < len(left),
                "PACKET_PRIVATE_TIMER_STOP_INVENTORY")
        stop_index = stop_indices[0]
        for actions, input_name, timer_name in ((left, name, timer), (right, fresh, next_timer)):
            require(exact(params(actions[index], "setvariable"), {"WFVariableName": input_name})
                    and exact(params(actions[index + 1], "setvariable"),
                              {"WFVariableName": timer_name,
                               "WFInput": {"WFSerializationType": "WFTextTokenAttachment",
                                           "Value": {"Type": "CurrentDate"}}}),
                    "PACKET_PRIVATE_CAPTURE_AND_TIMER_START")
            restore = params(actions[index + 2], "getvariable")
            require(set(restore) == {"UUID", "WFVariable"}
                    and exact(restore["WFVariable"], variable(input_name))
                    and definitions(actions, input_name) == [index]
                    and definitions(actions, timer_name) == [index + 1],
                    "PACKET_PRIVATE_INPUT_RESTORE")
            stop = params(actions[stop_index], "gettimebetweendates")
            require(set(stop) == {"UUID", "WFInput", "WFTimeUntilFromDate", "WFTimeUntilUnit"}
                    and stop["WFTimeUntilUnit"] == "Seconds"
                    and exact(stop["WFInput"], date_text({"Type": "CurrentDate"}))
                    and exact(stop["WFTimeUntilFromDate"],
                              date_text({"Type": "Variable", "VariableName": timer_name})),
                    "PACKET_PRIVATE_TIMER_STOP")
            require(exact(params(actions[stop_index + 1], "appendvariable"),
                          {"WFVariableName": "__cherri_debug_log", "WFInput": output(stop["UUID"])}),
                    "PACKET_PRIVATE_TIMER_LOG_EDGE")
            timer_result = params(actions[stop_index + 2], "getvariable")
            require(set(timer_result) == {"UUID", "WFVariable"}
                    and exact(timer_result["WFVariable"], output(stop["UUID"])),
                    "PACKET_PRIVATE_TIMER_RESULT_EDGE")
        used_measures.add(chosen)
        proof["scopes"][prefix] = next_prefix
        bind(name, fresh)
        bind(timer, next_timer)
        for local_index, local in enumerate(left):
            if (type(local) is not dict or local.get("WFWorkflowActionIdentifier") not in
                    ("is.workflow.actions.setvariable", "is.workflow.actions.appendvariable")):
                continue
            lp = local.get("WFWorkflowActionParameters")
            local_name = lp.get("WFVariableName") if type(lp) is dict else None
            if type(local_name) is not str or not local_name.startswith(prefix + "_") or local_name == name:
                continue
            suffix = local_name[len(prefix):]
            declaration = MEASURE_LOCAL_SUFFIX.fullmatch(suffix)
            require(declaration is not None and declaration[2] in measure["locals"]
                    and index + 2 < local_index < stop_index,
                    "PACKET_PRIVATE_LOCAL_SOURCE_AND_SCOPE")
            rp = right[local_index].get("WFWorkflowActionParameters", {})
            expected_name = next_prefix + suffix
            require(rp.get("WFVariableName") == expected_name, "PACKET_PRIVATE_LOCAL_ORDINAL")
            bind(local_name, expected_name)
            local_names.add(local_name)

    if proof["scopes"]:
        require(len(used_measures) == len(measures), "PACKET_PRIVATE_MEASURE_SOURCE_INVENTORY")

    # An OutputName can follow a private local only through its real producer.
    # A coincidentally equal string on an unrelated action or in user data does
    # not acquire an alias. Producer order makes forwarding ancestry explicit.
    for action in left:
        if type(action) is not dict or type(action.get("WFWorkflowActionParameters")) is not dict:
            continue
        ap = action["WFWorkflowActionParameters"]
        identity = ap.get("UUID")
        if type(identity) is not str:
            continue
        explicit = ap.get("CustomOutputName")
        if type(explicit) is str and explicit in local_names:
            proof["outputs"][identity] = explicit
        if action.get("WFWorkflowActionIdentifier") != "is.workflow.actions.getvariable":
            continue
        token = ap.get("WFVariable")
        if (type(token) is not dict or set(token) != {"WFSerializationType", "Value"}
                or token["WFSerializationType"] != "WFTextTokenAttachment"
                or type(token["Value"]) is not dict):
            continue
        value = token["Value"]
        if (value.get("Type") == "Variable" and type(value.get("VariableName")) is str
                and value["VariableName"] in local_names):
            proof["outputs"][identity] = value["VariableName"]
        elif (value.get("Type") == "ActionOutput"
              and type(value.get("OutputName")) is str and type(value.get("OutputUUID")) is str
              and proof["outputs"].get(value["OutputUUID"]) == value["OutputName"]):
            proof["outputs"][identity] = value["OutputName"]
    return proof


def complete_graph_binding(canonical_raw: bytes, candidate_raw: bytes, *,
                           source: bytes, old_name: str, new_name: str) -> dict[str, Any]:
    """Replay the exact generated-identity/name boundary over both complete plists."""
    try:
        before, after = plistlib.loads(canonical_raw), plistlib.loads(candidate_raw)
        authored = source.decode("utf-8", errors="strict").lower()
    except (ValueError, TypeError, UnicodeError, plistlib.InvalidFileException,
            OverflowError, RecursionError) as error:
        raise FixtureRejected("PACKET_PLIST_OR_SOURCE") from error
    require(type(before) is dict and type(after) is dict
            and type(before.get("WFWorkflowActions")) is list
            and type(after.get("WFWorkflowActions")) is list, "PACKET_COMPLETE_ROOT")
    left, right = before["WFWorkflowActions"], after["WFWorkflowActions"]
    require(type(old_name) is str and old_name and type(new_name) is str and new_name
            and 0 < len(left) == len(right) <= 10000, "PACKET_ACTION_CARDINALITY")
    result = {"nativeUUIDs": {}, "controlGroups": {}, "privateVariables": {}, "measureScopes": {}, "selfCalls": 0,
              "rootNameChanged": False, "actionCount": len(left)}
    old_ids: set[str] = set()
    new_ids: set[str] = set()
    old_groups: set[str] = set()
    new_groups: set[str] = set()

    def bind(a: Any, b: Any, group: bool) -> None:
        require(type(a) is str and type(b) is str and NATIVE_UUID.fullmatch(a) is not None
                and NATIVE_UUID.fullmatch(b) is not None and a.replace("-", "") != "0" * 32
                and b.replace("-", "") != "0" * 32, "PACKET_NATIVE_IDENTITY")
        require(a.lower() not in authored or a == b, "PACKET_AUTHORED_IDENTITY_CHANGED")
        table = result["controlGroups" if group else "nativeUUIDs"]
        if group and a in table:
            require(table[a] == b, "PACKET_SPLIT_CONTROL_GROUP")
            return
        require(a.lower() not in old_ids | old_groups and b.lower() not in new_ids | new_groups,
                "PACKET_IDENTITY_COLLISION")
        table[a] = b
        (old_groups if group else old_ids).add(a.lower())
        (new_groups if group else new_ids).add(b.lower())

    for a, b in zip(left, right):
        require(type(a) is dict and type(b) is dict and type(a.get("WFWorkflowActionIdentifier")) is str
                and a["WFWorkflowActionIdentifier"] == b.get("WFWorkflowActionIdentifier"),
                "PACKET_ACTION_IDENTITY")
        present = "WFWorkflowActionParameters" in a
        require(present == ("WFWorkflowActionParameters" in b), "PACKET_PARAMETERS_PRESENCE")
        if not present:
            continue
        ap, bp = a["WFWorkflowActionParameters"], b["WFWorkflowActionParameters"]
        require(type(ap) is dict and type(bp) is dict, "PACKET_PARAMETERS_TYPE")
        for key in ("UUID", "GroupingIdentifier"):
            require((key in ap) == (key in bp), "PACKET_IDENTITY_PRESENCE")
            if key not in ap:
                continue
            require(type(ap[key]) is str and type(bp[key]) is str, "PACKET_IDENTITY_TYPE")
            if key == "GroupingIdentifier" and a["WFWorkflowActionIdentifier"] not in CONTROL_ACTIONS:
                require(exact(ap[key], bp[key]), "PACKET_NONCONTROL_GROUP_DATA")
                continue
            bind(ap[key], bp[key], key == "GroupingIdentifier")
    private = _private_graph_binding(left, right, source, result["nativeUUIDs"], result["controlGroups"])
    result["privateVariables"], result["measureScopes"] = private["variables"], private["scopes"]
    # Decoded comparison copies only; original byte payloads are retained.
    for a, b in zip(left, right):
        ap = a.get("WFWorkflowActionParameters")
        if ap is None:
            continue
        bp = b["WFWorkflowActionParameters"]
        name = ap.get("WFVariableName")
        if (a["WFWorkflowActionIdentifier"] in ("is.workflow.actions.setvariable", "is.workflow.actions.appendvariable")
                and type(name) is str and name in private["variables"]):
            require(bp.get("WFVariableName") == private["variables"][name], "PACKET_PRIVATE_DEFINITION_EDGE")
            ap["WFVariableName"] = private["variables"][name]
        output_name = ap.get("CustomOutputName")
        if type(output_name) is str and output_name in private["variables"]:
            require(type(ap.get("UUID")) is str and private["outputs"].get(ap["UUID"]) == output_name
                    and bp.get("CustomOutputName") == private["variables"][output_name],
                    "PACKET_PRIVATE_CUSTOM_OUTPUT_PRODUCER")
            ap["CustomOutputName"] = private["variables"][output_name]
        if "UUID" in ap:
            ap["UUID"] = result["nativeUUIDs"][ap["UUID"]]
        if ap.get("GroupingIdentifier") in result["controlGroups"]:
            ap["GroupingIdentifier"] = result["controlGroups"][ap["GroupingIdentifier"]]
        if a["WFWorkflowActionIdentifier"] == "is.workflow.actions.runworkflow" and ap.get("WFWorkflowName") == old_name:
            require(bp.get("WFWorkflowName") == new_name, "PACKET_SELF_WORKFLOW_NAME")
            if "WFWorkflow" in ap:
                # Only the compiler-owned self descriptor at this exact native
                # runworkflow parameter boundary follows its fresh filename.
                # Authored dictionaries elsewhere remain part of full equality.
                target, fresh_target = ap["WFWorkflow"], bp.get("WFWorkflow")
                require(type(target) is dict and set(target) == {"isSelf", "workflowName"}
                        and target["isSelf"] is True and target["workflowName"] == old_name
                        and type(fresh_target) is dict
                        and set(fresh_target) == {"isSelf", "workflowName"}
                        and fresh_target["isSelf"] is True
                        and fresh_target["workflowName"] == new_name,
                        "PACKET_SELF_WORKFLOW_DESCRIPTOR")
                target["workflowName"] = new_name
            ap["WFWorkflowName"] = new_name
            result["selfCalls"] += 1
    if "WFWorkflowName" in before and before["WFWorkflowName"] == old_name:
        require(after.get("WFWorkflowName") == new_name, "PACKET_ROOT_NAME")
        before["WFWorkflowName"] = new_name
        result["rootNameChanged"] = True

    def compare(a: Any, b: Any, path: str, state: int = 0) -> None:
        require(type(a) is type(b), "PACKET_PLIST_VALUE_KIND")
        if type(a) is dict:
            require(a.keys() == b.keys(), "PACKET_PLIST_FIELD_PRESENCE")
            for key, value in a.items():
                if state == 1 and key == "OutputUUID" and a.get("Type") == "ActionOutput":
                    require(type(value) is str and result["nativeUUIDs"].get(value) == b[key],
                            "PACKET_ACTION_OUTPUT_EDGE")
                    continue
                if state == 1 and ((key == "VariableName" and a.get("Type") == "Variable")
                                   or (key == "OutputName" and a.get("Type") == "ActionOutput")):
                    if type(value) is str and value in private["variables"]:
                        if key == "OutputName":
                            require(type(a.get("OutputUUID")) is str
                                    and private["outputs"].get(a["OutputUUID"]) == value,
                                    "PACKET_PRIVATE_OUTPUT_NAME_PRODUCER")
                        require(b[key] == private["variables"][value], "PACKET_PRIVATE_TYPED_NAME_EDGE")
                        continue
                child_state = 0
                in_parameters = path.startswith("root.WFWorkflowActions[") and "].WFWorkflowActionParameters" in path
                if in_parameters and key == "Value":
                    if a.get("WFSerializationType") == "WFTextTokenAttachment":
                        child_state = 1
                    elif a.get("WFSerializationType") == "WFTextTokenString":
                        child_state = 2
                if state == 2 and key == "attachmentsByRange":
                    child_state = 3
                if state == 3:
                    child_state = 1
                compare(value, b[key], path + "." + key, child_state)
        elif type(a) is list:
            require(len(a) == len(b), "PACKET_PLIST_COLLECTION_CARDINALITY")
            for index, value in enumerate(a):
                compare(value, b[index], path + "[" + str(index) + "]")
        else:
            require(exact(a, b), "PACKET_PLIST_VALUE_CHANGED")

    compare(before, after, "root")
    return result


PACKET_KEYS = frozenset((
    "schema", "requirement", "caseId", "variantId", "group", "dialect", "buildProfile", "packetToken",
    "compilerCommitSha", "compilerTreeSha", "workflowName", "compileFilename", "canonicalCompileFilename",
    "canonicalExportSHA256", "canonicalGoStreamSHA256", "canonicalUnsignedSHA256", "sourceBase64",
    "sourceSHA256", "sourceBytes", "unsignedBase64", "unsignedSHA256", "unsignedBytes", "actionCount",
    "graphBinding", "nativeExecuted", "formalAcceptanceGranted",
))


def collect_packets(raw: bytes, digest: str, exports: tuple[Export, ...], *,
                    compiler_commit: str, compiler_tree: str, packet_token: str) -> dict[str, dict[str, Any]]:
    cases = {case.key: case for case in exports}
    variants = tuple(v for v in execution_variants(exports) if v["requirement"] != "BRG26")
    require(len(variants) == 139, "PACKET_NON_SIGNING_INVENTORY")
    by_test = {PACKET_PARENT + "/" + row["key"]: row for row in variants}
    events = frozenset((PACKET_PARENT, *by_test, PACKET_GRAPH_PARENT, PACKET_INPUT_PARENT,
                        *(PACKET_GRAPH_PARENT + "/" + fault for fault in PACKET_GRAPH_FAULTS),
                        PACKET_SELF_PARENT,
                        *(PACKET_SELF_PARENT + "/" + fault for fault in PACKET_SELF_FAULTS)))
    require(len(events) == 157, "PACKET_GO_EVENT_INVENTORY")

    def validate(value: Any, variant: dict[str, Any]) -> dict[str, Any]:
        require(type(value) is dict and set(value) == PACKET_KEYS, "PACKET_EXPORT_SCHEMA")
        case = cases[variant["requirement"] + "/" + variant["caseId"]]
        filename = case.record.get("compileFilename", case.record.get("originalCase", {}).get("compileFilename"))
        require(type(filename) is str and filename, "PACKET_ORIGINAL_FILENAME")
        name = packet_name(variant["key"], packet_token)
        fixed = {
            "schema": PACKET_SCHEMA, "requirement": case.requirement, "caseId": case.case_id,
            "variantId": variant["variantId"], "group": case.group, "dialect": case.dialect,
            "buildProfile": case.build_profile, "packetToken": packet_token,
            "compilerCommitSha": compiler_commit, "compilerTreeSha": compiler_tree,
            "workflowName": name, "compileFilename": name + ".cherri",
            "canonicalCompileFilename": filename, "canonicalExportSHA256": sha(case.original_json),
            "canonicalGoStreamSHA256": case.go_stream_sha256, "canonicalUnsignedSHA256": sha(case.unsigned),
            "sourceBase64": base64.b64encode(case.source).decode("ascii"),
            "sourceSHA256": sha(case.source), "sourceBytes": len(case.source),
            "nativeExecuted": False, "formalAcceptanceGranted": False,
        }
        require(all(exact(value[k], expected) for k, expected in fixed.items()), "PACKET_ORIGINAL_CASE_JOIN")
        unsigned = _decoded(value["unsignedBase64"], value["unsignedBytes"], value["unsignedSHA256"], 8 * 1024 * 1024)
        old_name = Path(filename).stem
        derived = complete_graph_binding(case.unsigned, unsigned, source=case.source,
                                         old_name=old_name, new_name=name)
        require(type(value["actionCount"]) is int and value["actionCount"] == derived["actionCount"]
                and exact(value["graphBinding"], derived), "PACKET_COMPLETE_GRAPH_BINDING")
        return value

    parsed = parse_complete_exports(
        raw, expected_sha256=digest, package="github.com/electrikmilk/cherri",
        required_events=events, case_by_test=by_test, marker_text=PACKET_MARKER_TEXT,
        marker=PACKET_MARKER, validate_fixture=validate,
        max_jsonl=128 * 1024 * 1024, max_export=16 * 1024 * 1024)
    return {row["key"]: parsed[PACKET_PARENT + "/" + row["key"]] for row in variants}


def replay_complete_cohort(root: Path, bundle_root: Path, manifest: dict[str, Any],
                           expected: dict[str, Any]) -> dict[str, Any]:
    """Replay only after the separately source-pinned Go acquisition joins."""
    from native_complete_cohort_replay import replay_complete_cohort as replay
    return replay(root, bundle_root, manifest, expected)
