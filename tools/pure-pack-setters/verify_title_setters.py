#!/usr/bin/env python3
"""Verify the bounded native wire profile of the opt-in Pure title setters.

This reads an unsigned artifact once. It neither serializes a workflow nor signs,
publishes, executes, or claims to validate the other actions in that workflow.
"""
from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path
import plistlib
import re
import sys
import uuid


PROFILES = {
    "is.workflow.actions.setters.calendarevents": "WFCalendarEventContentItemTitle",
    "is.workflow.actions.setters.reminders": "WFReminderContentItemTitle",
}
IDENTITY_KEYS = {"UUID", "CustomOutputName"}
UUID_FORM = re.compile(r"[0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}")
RANGE_FORM = re.compile(r"\{(0|[1-9][0-9]*), 1\}")


class WireError(ValueError):
    pass


def require(condition, code, index=None):
    if not condition:
        suffix = "" if index is None else f" at action index {index}"
        raise WireError(code + suffix)


def identity(value, index):
    require(type(value) is str and UUID_FORM.fullmatch(value), "E_UUID", index)
    return str(uuid.UUID(value))


def reference(value, index, producers):
    require(type(value) is dict, "E_REFERENCE", index)
    require(set(value) == {"Type", "OutputUUID", "OutputName"}
            and value["Type"] == "ActionOutput", "E_REFERENCE", index)
    key = identity(value["OutputUUID"], index)
    producer = producers.get(key)
    require(producer is not None and producer[0] < index, "E_REFERENCE_ORDER", index)
    # This is an authoring restriction for compiler-created named producers.
    # Native Shortcuts can use ordinary output labels without CustomOutputName.
    name = value["OutputName"]
    require(type(name) is str and bool(name)
            and producer[1].get("CustomOutputName") == name,
            "E_REFERENCE_NAME", index)


def input_attachment(value, index, producers):
    require(type(value) is dict and set(value) == {"Value", "WFSerializationType"}
            and value["WFSerializationType"] == "WFTextTokenAttachment",
            "E_INPUT_ATTACHMENT", index)
    reference(value["Value"], index, producers)


def title_value(value, index, producers):
    if type(value) is str:
        return
    require(type(value) is dict and set(value) == {"Value", "WFSerializationType"}
            and value["WFSerializationType"] == "WFTextTokenString",
            "E_TITLE_SHAPE", index)
    body = value["Value"]
    require(type(body) is dict and set(body) == {"string", "attachmentsByRange"}
            and type(body["string"]) is str
            and type(body["attachmentsByRange"]) is dict
            and bool(body["attachmentsByRange"]), "E_TITLE_SHAPE", index)
    try:
        units = body["string"].encode("utf-16-le")
    except UnicodeEncodeError:
        raise WireError(f"E_TITLE_UTF16 at action index {index}") from None
    positions = set()
    for key, attachment in body["attachmentsByRange"].items():
        match = RANGE_FORM.fullmatch(key) if type(key) is str else None
        require(match is not None, "E_TITLE_RANGE", index)
        offset = int(match[1])
        require(offset not in positions and units[offset * 2:offset * 2 + 2] == b"\xfc\xff",
                "E_TITLE_RANGE", index)
        positions.add(offset)
        reference(attachment, index, producers)
    replacements = {i // 2 for i in range(0, len(units), 2) if units[i:i + 2] == b"\xfc\xff"}
    require(positions == replacements, "E_TITLE_RANGE", index)


def verify(workflow):
    require(type(workflow) is dict and type(workflow.get("WFWorkflowActions")) is list,
            "E_WORKFLOW")
    actions = workflow["WFWorkflowActions"]
    producers = {}
    for index, action in enumerate(actions):
        require(type(action) is dict
                and type(action.get("WFWorkflowActionIdentifier")) is str
                and type(action.get("WFWorkflowActionParameters")) is dict,
                "E_ACTION", index)
        params = action["WFWorkflowActionParameters"]
        if "UUID" in params:
            key = identity(params["UUID"], index)
            require(key not in producers, "E_DUPLICATE_UUID", index)
            producers[key] = (index, params)
    checked = []
    for index, action in enumerate(actions):
        identifier = action["WFWorkflowActionIdentifier"]
        if identifier not in PROFILES:
            continue
        params = action["WFWorkflowActionParameters"]
        title_key = PROFILES[identifier]
        required = {"WFInput", "WFContentItemPropertyName", "Mode", title_key}
        if identifier.endswith("calendarevents"):
            required.add("ValueLabel")
            require(params.get("ValueLabel") is True, "E_VALUE_LABEL", index)
        require(set(params) - IDENTITY_KEYS == required, "E_SETTER_KEYS", index)
        require(params["WFContentItemPropertyName"] == "Title"
                and params["Mode"] == "Set", "E_SETTER_DISPATCH", index)
        if "CustomOutputName" in params:
            require("UUID" in params and type(params["CustomOutputName"]) is str
                    and bool(params["CustomOutputName"]), "E_OUTPUT_NAME", index)
        input_attachment(params["WFInput"], index, producers)
        title_value(params[title_key], index, producers)
        checked.append(index)
    require(bool(checked), "E_NO_TITLE_SETTER")
    return {
        "status": "PASS_BOUNDED_TITLE_SETTER_WIRE",
        "totalActionCount": len(actions),
        "checkedSetterCount": len(checked),
        "checkedActionIndices": checked,
        "uniqueProducerUUIDs": len(producers),
        "nativeRuntimeCredit": False,
        "otherActionParametersVerified": False,
    }


def verify_bytes(data):
    require(len(data) <= 16 * 1024 * 1024, "E_INPUT_SIZE")
    try:
        workflow = plistlib.loads(data)
    except Exception as error:
        raise WireError("E_PLIST") from error
    result = verify(workflow)
    result.update({"inputSHA256": hashlib.sha256(data).hexdigest(), "inputBytes": len(data)})
    return result


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("unsigned", type=Path)
    args = parser.parse_args(argv)
    try:
        with args.unsigned.open("rb") as stream:
            data = stream.read(16 * 1024 * 1024 + 1)
        result = verify_bytes(data)
    except (OSError, WireError) as error:
        print(json.dumps({"ok": False, "error": str(error), "nativeRuntimeCredit": False}), file=sys.stderr)
        return 1
    print(json.dumps({"ok": True, **result}, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
