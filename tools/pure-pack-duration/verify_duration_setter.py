#!/usr/bin/env python3
"""Read-only validation of one original-Pure Calendar quantity profile.

The existing compiler owns WFQuantityFieldValue emission. This gate validates
the observed envelope and proven references without normalizing, evaluating or
clamping its magnitude. Other action parameters remain explicitly unverified.
"""
from __future__ import annotations

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import plistlib
import re
import sys


SHARED_PATH = Path(__file__).resolve().parents[1] / "pure-pack-setters/verify_title_setters.py"
SHARED_SHA256 = "a3a4625cabd9411dbbd30b553ac3ff5a843ffcce2c5aaefeac618e3f07c65c2e"
if SHARED_PATH.is_symlink() or hashlib.sha256(SHARED_PATH.read_bytes()).hexdigest() != SHARED_SHA256:
    raise RuntimeError("Frozen native identity/reference verifier changed")
SPEC = importlib.util.spec_from_file_location("pure_duration_native_reference", SHARED_PATH)
shared = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(shared)
WireError = shared.WireError
require = shared.require
IDENTIFIER = "is.workflow.actions.setters.calendarevents"
VALUE_KEY = "WFCalendarEventContentItemDuration"


def quantity_value(value, index, producers):
    require(type(value) is dict and set(value) == {"Value", "WFSerializationType"}
            and value["WFSerializationType"] == "WFQuantityFieldValue", "E_DURATION_ENVELOPE", index)
    content = value["Value"]
    require(type(content) is dict and set(content) == {"Magnitude", "Unit"}, "E_DURATION_FIELDS", index)
    require(type(content["Unit"]) is str and content["Unit"] == "min", "E_DURATION_UNIT", index)
    magnitude = content["Magnitude"]
    if type(magnitude) is str:
        # A conservative component contract, not inferred native numeric limits.
        require(re.fullmatch(r"0|[1-9][0-9]*", magnitude) is not None, "E_DURATION_MAGNITUDE", index)
        return "literal-integer-text"
    # Native quantity state uses a bare ActionOutput inside Magnitude. It does
    # not use a WFTextTokenAttachment or WFTextTokenString wrapper at this point.
    shared.reference(magnitude, index, producers)
    return "action-output-magnitude"


def verify(workflow):
    require(type(workflow) is dict and type(workflow.get("WFWorkflowActions")) is list, "E_WORKFLOW")
    actions = workflow["WFWorkflowActions"]
    producers = {}
    for index, action in enumerate(actions):
        require(type(action) is dict and type(action.get("WFWorkflowActionIdentifier")) is str
                and type(action.get("WFWorkflowActionParameters")) is dict, "E_ACTION", index)
        params = action["WFWorkflowActionParameters"]
        if "UUID" in params:
            identity = shared.identity(params["UUID"], index)
            require(identity not in producers, "E_DUPLICATE_UUID", index)
            producers[identity] = (index, params)
    checked, forms = [], []
    for index, action in enumerate(actions):
        if action["WFWorkflowActionIdentifier"] != IDENTIFIER:
            continue
        params = action["WFWorkflowActionParameters"]
        required = {"WFInput", "WFContentItemPropertyName", "Mode", "ValueLabel", VALUE_KEY}
        require(set(params) - shared.IDENTITY_KEYS == required, "E_SETTER_KEYS", index)
        require(params["WFContentItemPropertyName"] == "Duration" and params["Mode"] == "Set",
                "E_SETTER_DISPATCH", index)
        require(params["ValueLabel"] is True, "E_VALUE_LABEL", index)
        if "CustomOutputName" in params:
            require("UUID" in params and type(params["CustomOutputName"]) is str
                    and bool(params["CustomOutputName"]), "E_OUTPUT_NAME", index)
        shared.input_attachment(params["WFInput"], index, producers)
        forms.append(quantity_value(params[VALUE_KEY], index, producers))
        checked.append(index)
    require(bool(checked), "E_NO_DURATION_SETTER")
    return {"status": "PASS_BOUNDED_DURATION_QUANTITY_WIRE", "totalActionCount": len(actions),
            "checkedSetterCount": len(checked), "checkedActionIndices": checked,
            "literalQuantityCount": forms.count("literal-integer-text"),
            "referencedMagnitudeCount": forms.count("action-output-magnitude"),
            "uniqueProducerUUIDs": len(producers), "quantityEvaluationVerified": False,
            "nativeRuntimeCredit": False, "otherActionParametersVerified": False}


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
