"""Additive packets for all 53 original T01/FN04/M02 native contracts.

This module never signs, imports, executes, or grants native acceptance. The
source-bound Go producer runs the unchanged original source factories and full
graph oracles. Complete canonical target bytes remain inside every packet.
"""
from __future__ import annotations

import copy
import hashlib
import plistlib
import re
from typing import Any

import native_contract_fixtures as fixtures
from native_complete_cohort_observation import exact, keys, require

SCHEMA = "cherri-dedicated53-native-packet/1"
PARENT = "TestP15Dedicated53NativePackets"
COMMAND = ("go", "test", "-json", "-count=1", "-timeout=3m", "-run", "^" + PARENT + "$", ".")
TOKEN = re.compile(r"[0-9a-f]{32}\Z")
MAX_PACKET = 4 * 1024 * 1024
PACKET_KEYS = frozenset(("schema", "requirement", "caseId", "packetToken", "fixtureId",
                         "canonicalFixture", "target", "caller", "transport",
                         "nativeExecuted", "formalAcceptanceGranted"))
WORKFLOW_KEYS = frozenset(("name", "filename", "unsignedBase64", "unsignedSha256",
                           "unsignedBytes", "actionCount"))
CASE_BY_KEY = {case.requirement + "/" + case.case_id: case for case in fixtures.CASES}
EVENTS = frozenset([PARENT] + [PARENT + "/" + name for name in ("T01", "FN04", "M02")]
                   + [PARENT + "/" + key for key in CASE_BY_KEY])
EMPTY_TARGETS = frozenset(("M02/exact_native/actions_0", "M02/migration/source_0"))
MARKER_TEXT = "P15_DEDICATED53_PACKET"
MARKER = re.compile(r"^\s*[A-Za-z0-9_./-]+\.go:[0-9]+: P15_DEDICATED53_PACKET "
                    r"sha256=([0-9a-f]{64}) bytes=([1-9][0-9]*) base64=([A-Za-z0-9+/]+={0,2})$")


def workflow_name(requirement: str, case_id: str, token: str, *, caller: bool = False) -> str:
    prefix = "CherriD53Caller_" if caller else "CherriD53_" + requirement + "_"
    return prefix + fixtures.sha(case_id.encode())[:16] + "_" + token


def caller_uuid(case_id: str, token: str) -> str:
    value = bytearray(hashlib.sha256(("dedicated53-caller:" + case_id + ":" + token).encode()).digest()[:16])
    value[6] = (value[6] & 0x0f) | 0x40
    value[8] = (value[8] & 0x3f) | 0x80
    h = value.hex()
    return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]


def document(raw: bytes) -> dict[str, Any]:
    try:
        value = plistlib.loads(raw)
    except (plistlib.InvalidFileException, ValueError, TypeError, OverflowError, RecursionError) as error:
        raise fixtures.FixtureRejected("DEDICATED53_WORKFLOW_PLIST") from error
    require(type(value) is dict and type(value.get("WFWorkflowActions")) is list,
            "DEDICATED53_WORKFLOW_DOCUMENT")
    require(len(value["WFWorkflowActions"]) <= 10000, "DEDICATED53_ACTION_BOUND")
    for action in value["WFWorkflowActions"]:
        require(type(action) is dict and type(action.get("WFWorkflowActionIdentifier")) is str
                and bool(action["WFWorkflowActionIdentifier"]), "DEDICATED53_ACTION_ENVELOPE")
        require("WFWorkflowActionParameters" not in action
                or type(action["WFWorkflowActionParameters"]) is dict, "DEDICATED53_PARAMETERS")
    return value


def fresh_target(original: dict[str, Any], name: str) -> tuple[dict[str, Any], dict[str, Any]]:
    """Only exact known name fields change; every other native value is retained."""
    target = copy.deepcopy(original)
    present = "WFWorkflowName" in original
    old_name = original.get("WFWorkflowName")
    require(not present or type(old_name) is str, "DEDICATED53_ORIGINAL_NAME")
    target["WFWorkflowName"] = name
    self_calls = []
    for index, action in enumerate(target["WFWorkflowActions"]):
        if action["WFWorkflowActionIdentifier"] != "is.workflow.actions.runworkflow":
            continue
        params = action.get("WFWorkflowActionParameters", {})
        selector = params.get("WFWorkflow")
        keys(selector, {"isSelf", "workflowName"}, "DEDICATED53_ORIGINAL_SELF_SELECTOR")
        require(selector["isSelf"] is True and type(selector["workflowName"]) is str
                and bool(selector["workflowName"])
                and params.get("WFWorkflowName") == selector["workflowName"],
                "DEDICATED53_ORIGINAL_SELF_NAMES")
        selector["workflowName"] = name
        params["WFWorkflowName"] = name
        self_calls.append(index)
    return target, {"kind": "EXACT_NAME_AND_SELF_REFERENCE_ONLY",
                    "originalNamePresent": present, "originalName": old_name,
                    "selfCallIndices": self_calls}


def caller_document(name: str, target_name: str, case_id: str, token: str) -> dict[str, Any]:
    # This is a new, explicitly authored caller graph. Its native lookup is
    # qualified only when the imported engine records the actual target UUID.
    return {"WFWorkflowName": name, "WFWorkflowActions": [{
        "WFWorkflowActionIdentifier": "is.workflow.actions.runworkflow",
        "WFWorkflowActionParameters": {
            "WFWorkflowName": target_name,
            "WFWorkflow": {"isSelf": False, "workflowName": target_name},
            "UUID": caller_uuid(case_id, token),
        },
    }]}


def _workflow(value: Any, name: str) -> tuple[bytes, dict[str, Any]]:
    keys(value, WORKFLOW_KEYS, "DEDICATED53_WORKFLOW_PACKET")
    require(value["name"] == name and value["filename"] == name + ".shortcut",
            "DEDICATED53_WORKFLOW_FRESH_NAME")
    raw = fixtures._decoded(value["unsignedBase64"], value["unsignedBytes"],
                            value["unsignedSha256"], fixtures.MAX_NATIVE)
    decoded = document(raw)
    require(decoded.get("WFWorkflowName") == name and type(value["actionCount"]) is int
            and value["actionCount"] == len(decoded["WFWorkflowActions"]),
            "DEDICATED53_WORKFLOW_NAME_COUNT")
    return raw, decoded


def validate_packet(value: Any, *, packet_token: str) -> dict[str, Any]:
    keys(value, PACKET_KEYS, "DEDICATED53_PACKET_SCHEMA")
    require(value["schema"] == SCHEMA and type(packet_token) is str
            and TOKEN.fullmatch(packet_token) is not None and packet_token != "0" * 32
            and value["packetToken"] == packet_token, "DEDICATED53_PACKET_TOKEN")
    require(type(value["fixtureId"]) is str and value["fixtureId"] in CASE_BY_KEY,
            "DEDICATED53_PACKET_CASE")
    case = CASE_BY_KEY[value["fixtureId"]]
    require(value["requirement"] == case.requirement and value["caseId"] == case.case_id
            and value["nativeExecuted"] is False and value["formalAcceptanceGranted"] is False,
            "DEDICATED53_ORIGINAL_CASE_NO_ACCEPTANCE")
    original_fixture = fixtures.validate_fixture(value["canonicalFixture"], case)
    canonical_raw = fixtures._decoded(original_fixture["unsignedBase64"], original_fixture["unsignedBytes"],
                                      original_fixture["unsignedSha256"], fixtures.MAX_NATIVE)
    canonical_source = fixtures._decoded(original_fixture["sourceBase64"], original_fixture["sourceBytes"],
                                         original_fixture["sourceSha256"], fixtures.MAX_SOURCE)
    canonical_document = document(canonical_raw)
    target_name = workflow_name(case.requirement, case.case_id, packet_token)
    target_raw, target = _workflow(value["target"], target_name)
    reconstructed, transport = fresh_target(canonical_document, target_name)
    require(exact(value["transport"], transport) and exact(target, reconstructed),
            "DEDICATED53_COMPLETE_NAME_ONLY_TRANSFORMATION")
    is_empty = value["fixtureId"] in EMPTY_TARGETS
    require((len(target["WFWorkflowActions"]) == 0) == is_empty,
            "DEDICATED53_EXACT_EMPTY_TARGET_INVENTORY")
    workflows = {"target": {"packet": value["target"], "raw": target_raw, "document": target}}
    if case.requirement == "M02":
        caller_name = workflow_name(case.requirement, case.case_id, packet_token, caller=True)
        caller_raw, caller = _workflow(value["caller"], caller_name)
        require(exact(caller, caller_document(caller_name, target_name, case.case_id, packet_token)),
                "DEDICATED53_COMPLETE_SEPARATE_CALLER_GRAPH")
        workflows["caller"] = {"packet": value["caller"], "raw": caller_raw, "document": caller}
    else:
        require(value["caller"] is None, "DEDICATED53_UNAUTHORED_CALLER")
    return {"case": case, "packet": value, "canonicalUnsigned": canonical_raw,
            "canonicalSource": canonical_source, "workflows": workflows,
            "rootRole": "caller" if case.requirement == "M02" else "target"}


def parse_packets(raw: bytes, *, expected_sha256: str, packet_token: str) -> tuple[dict[str, Any], ...]:
    """Read a genuine complete source/process-bound Go stream, not summary flags."""
    require(type(raw) is bytes and 0 < len(raw) <= fixtures.MAX_JSONL and raw.endswith(b"\n"),
            "DEDICATED53_GO_STREAM")
    require(type(expected_sha256) is str and fixtures.SHA.fullmatch(expected_sha256) is not None
            and fixtures.sha(raw) == expected_sha256, "DEDICATED53_GO_STREAM_HASH")
    require(type(packet_token) is str and TOKEN.fullmatch(packet_token) is not None
            and packet_token != "0" * 32, "DEDICATED53_GO_PACKET_TOKEN")
    states, buffers, packets = {}, {}, {}
    package_started = package_passed = False
    for line in raw.splitlines():
        require(bool(line), "DEDICATED53_EMPTY_GO_EVENT")
        event = fixtures._json(line)
        require(type(event) is dict and event.get("Package") == fixtures.PACKAGE,
                "DEDICATED53_GO_PACKAGE")
        action, test = event.get("Action"), event.get("Test", "")
        require(type(action) is str and type(test) is str and not package_passed,
                "DEDICATED53_GO_EVENT_ORDER")
        if not test:
            if action == "start":
                require(not package_started, "DEDICATED53_DUPLICATE_PACKAGE_START")
                package_started = True
            elif action == "pass":
                require(package_started and set(states) == EVENTS
                        and all(state == "pass" for state in states.values()),
                        "DEDICATED53_PACKAGE_BEFORE_TESTS")
                package_passed = True
            else:
                require(action == "output", "DEDICATED53_PACKAGE_NOT_PASSED")
            continue
        require(package_started and test in EVENTS, "DEDICATED53_UNEXPECTED_TEST")
        if action == "run":
            require(test not in states, "DEDICATED53_DUPLICATE_TEST")
            if test != PARENT:
                require(states.get(PARENT) == "run", "DEDICATED53_CHILD_OUTSIDE_PARENT")
                group = PARENT + "/" + test.split("/")[1]
                require(test == group or states.get(group) == "run", "DEDICATED53_LEAF_OUTSIDE_GROUP")
            states[test] = "run"
        elif action == "output":
            require(states.get(test) == "run" and type(event.get("Output")) is str,
                    "DEDICATED53_OUTPUT_OUTSIDE_TEST")
            text = buffers.get(test, "") + event["Output"]
            require(len(text.encode()) <= 3 * MAX_PACKET, "DEDICATED53_TEST_OUTPUT_BOUND")
            while "\n" in text:
                output, text = text.split("\n", 1)
                if MARKER_TEXT not in output:
                    continue
                match = MARKER.fullmatch(output)
                key = test.removeprefix(PARENT + "/")
                require(match is not None and key in CASE_BY_KEY and test not in packets,
                        "DEDICATED53_MARKER_ORIGINAL_LEAF")
                encoded = fixtures._decoded(match[3], int(match[2]), match[1], MAX_PACKET)
                packet = fixtures._json(encoded)
                checked = validate_packet(packet, packet_token=packet_token)
                require(packet["fixtureId"] == key, "DEDICATED53_MARKER_CASE_IDENTITY")
                packets[test] = dict(checked, originalJSON=encoded,
                                     goStreamSHA256=expected_sha256, goTest=test)
            buffers[test] = text
        elif action == "pass":
            require(states.get(test) == "run" and not buffers.get(test),
                    "DEDICATED53_INVALID_TEST_PASS")
            require(all(state == "pass" for child, state in states.items()
                        if child.startswith(test + "/")), "DEDICATED53_PARENT_BEFORE_CHILD")
            require(test == PARENT or test in (PARENT + "/T01", PARENT + "/FN04", PARENT + "/M02")
                    or test in packets, "DEDICATED53_MISSING_PACKET")
            states[test] = "pass"
        else:
            raise fixtures.FixtureRejected("DEDICATED53_TEST_NOT_PASSED")
    require(package_passed and set(packets) == {PARENT + "/" + key for key in CASE_BY_KEY},
            "DEDICATED53_INCOMPLETE_PACKET_INVENTORY")
    return tuple(packets[PARENT + "/" + case.requirement + "/" + case.case_id] for case in fixtures.CASES)
