#!/usr/bin/env python3
"""Validate the complete action graph against all pinned opt-in setter profiles.

No action is filtered, renumbered, rewritten or serialized. This gate proves the
bounded wire contracts of the included setters, not arbitrary Apple actions or
the runtime types of synthetic Calendar/Reminder objects.
"""
from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path
import plistlib
import sys

sys.dont_write_bytecode = True
from registry import Registry, RegistryError

LIMIT = 16 * 1024 * 1024


def verify(workflow, registry=None):
    registry = registry or Registry()
    shared = registry.shared
    shared.require(type(workflow) is dict and type(workflow.get("WFWorkflowActions")) is list,
                   "E_WORKFLOW")
    actions = workflow["WFWorkflowActions"]
    producers = {}
    for index, action in enumerate(actions):
        shared.require(type(action) is dict
                       and type(action.get("WFWorkflowActionIdentifier")) is str,
                       "E_ACTION", index)
        if "WFWorkflowActionParameters" not in action:
            # Original Pure omits this field for parameterless actions such as
            # Nothing. Leave that action untouched; it has no producer fields.
            # Recognized setters still require their complete parameter map.
            shared.require(action["WFWorkflowActionIdentifier"] not in registry.identifiers,
                           "E_ACTION", index)
            continue
        params = action["WFWorkflowActionParameters"]
        shared.require(type(params) is dict, "E_ACTION", index)
        if "UUID" in params:
            identity = shared.identity(params["UUID"], index)
            shared.require(identity not in producers, "E_DUPLICATE_UUID", index)
            producers[identity] = (index, params)
    checked, counts, getters, quantities = [], {}, set(), {}
    for index, action in enumerate(actions):
        identifier = action["WFWorkflowActionIdentifier"]
        if identifier not in registry.identifiers:
            continue
        params = action["WFWorkflowActionParameters"]
        property_name = params.get("WFContentItemPropertyName")
        shared.require(type(property_name) is str, "E_SETTER_PROFILE", index)
        profile = registry.profiles.get((identifier, property_name))
        shared.require(profile is not None, "E_SETTER_PROFILE", index)
        fixed = profile["fixedParameters"]
        required = {"WFInput", profile["valueKey"], *fixed}
        shared.require(set(params) - shared.IDENTITY_KEYS == required, "E_SETTER_KEYS", index)
        for key, expected in fixed.items():
            code = "E_VALUE_LABEL" if key == "ValueLabel" else "E_SETTER_DISPATCH"
            shared.require(type(params[key]) is type(expected) and params[key] == expected,
                           code, index)
        if "CustomOutputName" in params:
            shared.require("UUID" in params and type(params["CustomOutputName"]) is str
                           and bool(params["CustomOutputName"]), "E_OUTPUT_NAME", index)
        shared.input_attachment(params["WFInput"], index, producers)
        detail = registry.check_value(profile, params[profile["valueKey"]], index, actions, producers)
        if profile["valueKind"] == "event-status":
            getters.add(detail)
        elif profile["valueKind"] == "quantity":
            quantities[detail] = quantities.get(detail, 0) + 1
        checked.append(index)
        counts[profile["callable"]] = counts.get(profile["callable"], 0) + 1
    extensions = registry.check_workflow_components(workflow)
    extension_indices = sorted(index for result in extensions.values()
                               for index in result["checkedActionIndices"])
    return {
        "status": ("PASS_BOUNDED_COMPOSED_ACTION_WIRE" if extensions else
                   "PASS_BOUNDED_COMPOSED_SETTER_WIRE" if checked else "NO_OPT_IN_SETTERS"),
        "checkedExtensionActionCount": len(extension_indices),
        "checkedExtensionActionIndices": extension_indices,
        "extensionResults": extensions,
        "availableExtensionActionProfiles": len(registry.workflow_identifiers),
        "availableSetterCallables": registry.setter_callable_count,
        "totalActionCount": len(actions), "checkedSetterCount": len(checked),
        "checkedActionIndices": checked, "profileCounts": dict(sorted(counts.items())),
        "availableProfileCount": len(registry.profiles),
        "uniqueProducerUUIDs": len(producers), "checkedStatusGetterIndices": sorted(getters),
        "quantityForms": quantities, "nativeRuntimeCredit": False,
        "runtimeValueEvaluationVerified": False, "otherActionParametersVerified": False,
        "componentLockSHA256": hashlib.sha256(registry.lock_bytes).hexdigest(),
    }


def verify_bytes(data, registry=None):
    registry = registry or Registry()
    registry.shared.require(len(data) <= LIMIT, "E_INPUT_SIZE")
    try:
        workflow = plistlib.loads(data)
    except Exception as error:
        raise registry.shared.WireError("E_PLIST") from error
    result = verify(workflow, registry)
    return {**result, "inputSHA256": hashlib.sha256(data).hexdigest(), "inputBytes": len(data)}


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("unsigned", type=Path)
    parser.add_argument("--components-root", type=Path, action="append",
                        help="Root containing the original component folders; repeat for separate branches")
    args = parser.parse_args(argv)
    try:
        registry = Registry(args.components_root)
        with args.unsigned.open("rb") as stream:
            data = stream.read(LIMIT + 1)
        result = verify_bytes(data, registry)
    except (OSError, ValueError, RuntimeError) as error:
        print(json.dumps({"ok": False, "error": str(error), "nativeRuntimeCredit": False}), file=sys.stderr)
        return 1
    print(json.dumps({"ok": True, **result}, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
