#!/usr/bin/env python3
"""Read the bounded textual Calendar Location wire profile without modifying it.

This gate reuses the frozen native text/reference primitives. It does not
geocode, normalize locations, serialize workflows, sign, or run Shortcuts.
"""
from __future__ import annotations

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import plistlib
import sys

sys.dont_write_bytecode = True
SHARED_PATH = Path(__file__).resolve().parents[1] / "pure-pack-setters/verify_title_setters.py"
SHARED_SHA256 = "a3a4625cabd9411dbbd30b553ac3ff5a843ffcce2c5aaefeac618e3f07c65c2e"
if SHARED_PATH.is_symlink() or hashlib.sha256(SHARED_PATH.read_bytes()).hexdigest() != SHARED_SHA256:
    raise RuntimeError("Frozen native reference/text primitives changed")
SPEC = importlib.util.spec_from_file_location("pure_location_shared_wire", SHARED_PATH)
shared = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(shared)
WireError = shared.WireError
require = shared.require
IDENTIFIER = "is.workflow.actions.setters.calendarevents"
LOCATION_KEY = "WFCalendarEventContentItemLocation"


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
        if action["WFWorkflowActionIdentifier"] != IDENTIFIER:
            continue
        params = action["WFWorkflowActionParameters"]
        require(params.get("ValueLabel") is True, "E_VALUE_LABEL", index)
        required = {"WFInput", "WFContentItemPropertyName", "Mode", "ValueLabel", LOCATION_KEY}
        require(set(params) - shared.IDENTITY_KEYS == required, "E_SETTER_KEYS", index)
        require(params["WFContentItemPropertyName"] == "Location" and params["Mode"] == "Set",
                "E_SETTER_DISPATCH", index)
        if "CustomOutputName" in params:
            require("UUID" in params and type(params["CustomOutputName"]) is str
                    and bool(params["CustomOutputName"]), "E_OUTPUT_NAME", index)
        shared.input_attachment(params["WFInput"], index, producers)
        # Calendar Location uses the same actual variable-string state as Title.
        # The shared guard checks exact token envelopes and UTF-16 attachments;
        # it neither coerces strings nor accepts a structured location object.
        shared.title_value(params[LOCATION_KEY], index, producers)
        checked.append(index)
    require(bool(checked), "E_NO_LOCATION_SETTER")
    return {
        "status": "PASS_BOUNDED_TEXTUAL_CALENDAR_LOCATION_WIRE",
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
