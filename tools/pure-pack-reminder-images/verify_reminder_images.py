#!/usr/bin/env python3
"""Validate the bounded Reminder Images reference profile without rewriting it.

Native parameter serialization is checked; runtime Reminder/image content types,
other action semantics, native execution and installation are not established.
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
SPEC = importlib.util.spec_from_file_location("pure_reminder_images_shared_wire", SHARED_PATH)
shared = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(shared)
WireError = shared.WireError
require = shared.require
IDENTIFIER = "is.workflow.actions.setters.reminders"
IMAGES_KEY = "WFReminderContentItemImages"


def verify(workflow):
    require(type(workflow) is dict and type(workflow.get("WFWorkflowActions")) is list,
            "E_WORKFLOW")
    actions = workflow["WFWorkflowActions"]
    producers = {}
    for index, action in enumerate(actions):
        require(type(action) is dict
                and type(action.get("WFWorkflowActionIdentifier")) is str,
                "E_ACTION", index)
        # The original Nothing action omits this field. Preserve that absence;
        # a present invalid map or a setter without its map must still fail.
        if "WFWorkflowActionParameters" not in action:
            require(action["WFWorkflowActionIdentifier"] != IDENTIFIER, "E_ACTION", index)
            continue
        params = action["WFWorkflowActionParameters"]
        require(type(params) is dict, "E_ACTION", index)
        if "UUID" in params:
            identity = shared.identity(params["UUID"], index)
            require(identity not in producers, "E_DUPLICATE_UUID", index)
            producers[identity] = (index, params)
    checked = []
    for index, action in enumerate(actions):
        if action["WFWorkflowActionIdentifier"] != IDENTIFIER:
            continue
        params = action["WFWorkflowActionParameters"]
        required = {"WFInput", "WFContentItemPropertyName", "Mode", IMAGES_KEY}
        require(set(params) - shared.IDENTITY_KEYS == required, "E_SETTER_KEYS", index)
        require(params["WFContentItemPropertyName"] == "Images" and params["Mode"] == "Set",
                "E_SETTER_DISPATCH", index)
        if "CustomOutputName" in params:
            require("UUID" in params and type(params["CustomOutputName"]) is str
                    and bool(params["CustomOutputName"]), "E_OUTPUT_NAME", index)
        shared.input_attachment(params["WFInput"], index, producers)
        shared.input_attachment(params[IMAGES_KEY], index, producers)
        checked.append(index)
    require(bool(checked), "E_NO_REMINDER_IMAGES_SETTER")
    return {
        "status": "PASS_BOUNDED_REMINDER_IMAGES_WIRE",
        "totalActionCount": len(actions),
        "checkedSetterCount": len(checked),
        "checkedActionIndices": checked,
        "uniqueProducerUUIDs": len(producers),
        "nativeRuntimeCredit": False,
        "runtimeReminderTypeValidated": False,
        "runtimeImageContentsValidated": False,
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
