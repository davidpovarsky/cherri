#!/usr/bin/env python3
"""Read-only native Duration units/decimal profile for the original Pure encoder.

No quantity is serialized, normalized, converted, clamped or evaluated here.
The original min/integer component and its identity/reference guards stay frozen.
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

DURATION_PATH = Path(__file__).resolve().parents[1] / "pure-pack-duration/verify_duration_setter.py"
DURATION_SHA256 = "c2153609782174bfa1878aec9f03e9a13e11087910cbe5bf399ea00334a9daf4"
if DURATION_PATH.is_symlink() or hashlib.sha256(DURATION_PATH.read_bytes()).hexdigest() != DURATION_SHA256:
    raise RuntimeError("Frozen original Duration verifier changed")
SPEC = importlib.util.spec_from_file_location("pure_duration_units_original_guard", DURATION_PATH)
duration = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(duration)
shared = duration.shared
WireError = duration.WireError
require = duration.require
IDENTIFIER = duration.IDENTIFIER
VALUE_KEY = duration.VALUE_KEY
UNITS = ("sec", "min", "hr", "days")
DECIMAL_FORM = re.compile(r"(?:0|[1-9][0-9]*)(?:\.[0-9]+)?")


def quantity_value(value, index, producers):
    require(type(value) is dict and set(value) == {"Value", "WFSerializationType"}
            and value["WFSerializationType"] == "WFQuantityFieldValue", "E_DURATION_ENVELOPE", index)
    content = value["Value"]
    require(type(content) is dict and set(content) == {"Magnitude", "Unit"}, "E_DURATION_FIELDS", index)
    require(type(content["Unit"]) is str and content["Unit"] in UNITS, "E_DURATION_UNIT", index)
    magnitude = content["Magnitude"]
    if type(magnitude) is str:
        # A bounded authoring contract, not an assertion about native numeric limits.
        require(DECIMAL_FORM.fullmatch(magnitude) is not None, "E_DURATION_MAGNITUDE", index)
        return "literal-decimal-text" if "." in magnitude else "literal-integer-text"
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
    units = {unit: 0 for unit in UNITS}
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
        units[params[VALUE_KEY]["Value"]["Unit"]] += 1
        checked.append(index)
    require(bool(checked), "E_NO_DURATION_SETTER")
    return {"status": "PASS_BOUNDED_DURATION_UNITS_WIRE", "totalActionCount": len(actions),
            "checkedSetterCount": len(checked), "checkedActionIndices": checked,
            "integerLiteralCount": forms.count("literal-integer-text"),
            "decimalLiteralCount": forms.count("literal-decimal-text"),
            "referencedMagnitudeCount": forms.count("action-output-magnitude"),
            "unitCounts": units, "uniqueProducerUUIDs": len(producers),
            "quantityEvaluationVerified": False, "nativeRuntimeCredit": False,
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
