#!/usr/bin/env python3
"""Read-only check for three bounded native Boolean setter profiles.

This does not write a workflow, infer a value, compile, sign or execute actions.
Named earlier producers are an authoring restriction, not an Apple requirement.
"""
from __future__ import annotations

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import plistlib
import sys


SHARED_PATH = Path(__file__).resolve().parents[1] / "pure-pack-setters/verify_title_setters.py"
SHARED_SHA256 = "a3a4625cabd9411dbbd30b553ac3ff5a843ffcce2c5aaefeac618e3f07c65c2e"
if SHARED_PATH.is_symlink() or hashlib.sha256(SHARED_PATH.read_bytes()).hexdigest() != SHARED_SHA256:
    raise RuntimeError("Frozen native reference guard changed")
SPEC = importlib.util.spec_from_file_location("pure_switch_reference_wire", SHARED_PATH)
shared = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(shared)
WireError = shared.WireError
require = shared.require
PROFILES = {
    ("is.workflow.actions.setters.calendarevents", "Is All Day"): "WFCalendarEventContentItemIsAllDay",
    ("is.workflow.actions.setters.reminders", "Is Completed"): "WFReminderContentItemIsCompleted",
    ("is.workflow.actions.setters.reminders", "Is Flagged"): "WFReminderContentItemIsFlagged",
}
SETTER_IDS = {identifier for identifier, _ in PROFILES}


def boolean_value(value, index, producers):
    # Python bool is a subclass of int; exact type is deliberate. Native probes
    # also accept numeric states, but this bounded Boolean authoring profile does
    # not silently coerce or extend to that separate form.
    if type(value) is bool:
        return
    require(type(value) is dict, "E_BOOLEAN_VALUE", index)
    shared.input_attachment(value, index, producers)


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
            identity = shared.identity(params["UUID"], index)
            require(identity not in producers, "E_DUPLICATE_UUID", index)
            producers[identity] = (index, params)
    checked = []
    for index, action in enumerate(actions):
        identifier = action["WFWorkflowActionIdentifier"]
        if identifier not in SETTER_IDS:
            continue
        params = action["WFWorkflowActionParameters"]
        property_name = params.get("WFContentItemPropertyName")
        require(type(property_name) is str, "E_SETTER_PROFILE", index)
        value_key = PROFILES.get((identifier, property_name))
        require(value_key is not None, "E_SETTER_PROFILE", index)
        required = {"WFInput", "WFContentItemPropertyName", "Mode", value_key}
        if identifier.endswith("calendarevents"):
            required.add("ValueLabel")
            require(params.get("ValueLabel") is True, "E_VALUE_LABEL", index)
        require(set(params) - shared.IDENTITY_KEYS == required, "E_SETTER_KEYS", index)
        require(params["Mode"] == "Set", "E_SETTER_DISPATCH", index)
        if "CustomOutputName" in params:
            require("UUID" in params and type(params["CustomOutputName"]) is str
                    and bool(params["CustomOutputName"]), "E_OUTPUT_NAME", index)
        shared.input_attachment(params["WFInput"], index, producers)
        boolean_value(params[value_key], index, producers)
        checked.append(index)
    require(bool(checked), "E_NO_SWITCH_SETTER")
    return {"status": "PASS_BOUNDED_SWITCH_SETTER_WIRE", "totalActionCount": len(actions),
            "checkedSetterCount": len(checked), "checkedActionIndices": checked,
            "uniqueProducerUUIDs": len(producers), "nativeRuntimeCredit": False,
            "otherActionParametersVerified": False}


def verify_bytes(data):
    require(len(data) <= 16 * 1024 * 1024, "E_INPUT_SIZE")
    try:
        workflow = plistlib.loads(data)
    except Exception as error:
        raise WireError("E_PLIST") from error
    result = verify(workflow)
    result.update(inputSHA256=hashlib.sha256(data).hexdigest(), inputBytes=len(data))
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
