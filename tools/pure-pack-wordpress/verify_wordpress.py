#!/usr/bin/env python3
"""Read-only original-Pure WordPress wire qualification.

This checks the bounded authoring profile, original native field shapes and
earlier named output references. It never rewrites or executes a workflow.
"""
from __future__ import annotations
import argparse
import hashlib
import importlib.util
import json
import math
from pathlib import Path
import plistlib
import sys

sys.dont_write_bytecode = True
SHARED_PATH = Path(__file__).resolve().parents[1] / "pure-pack-setters/verify_title_setters.py"
SHARED_SHA256 = "a3a4625cabd9411dbbd30b553ac3ff5a843ffcce2c5aaefeac618e3f07c65c2e"
if SHARED_PATH.is_symlink() or hashlib.sha256(SHARED_PATH.read_bytes()).hexdigest() != SHARED_SHA256:
    raise RuntimeError("Frozen original title/reference validator changed")
SPEC = importlib.util.spec_from_file_location("pure_wordpress_wire", SHARED_PATH)
shared = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(shared)
WireError, require = shared.WireError, shared.require
IDENTIFIER = "is.workflow.actions.wordpress.post"
TEXT_KEYS = {"Title", "Slug", "Excerpt", "Date"}
LITERAL_KEYS = {"WFAccount", "Blog"}
PICKER_KEYS = {"Type", "Format", "Status", "Categories", "Tags", "Template"}
REFERENCE_KEYS = {"WFInput", "ThumbnailImage"}
CONTROL_KEYS = {"Advanced", "ShowCustomFields"}
PARAMETER_KEYS = TEXT_KEYS | LITERAL_KEYS | PICKER_KEYS | REFERENCE_KEYS | CONTROL_KEYS | {"AllowComments", "CustomFields"}


def literal_dictionary_text(value, index):
    require(type(value) is dict and set(value) == {"WFSerializationType", "Value"}
            and value["WFSerializationType"] == "WFTextTokenString",
            "dictionary-text-wrapper", index)
    body = value["Value"]
    require(type(body) is dict and set(body) == {"string"} and type(body["string"]) is str,
            "dictionary-literal-text", index)
    return body["string"]


def custom_fields(value, index):
    require(type(value) is dict and set(value) == {"WFSerializationType", "Value"}
            and value["WFSerializationType"] == "WFDictionaryFieldValue",
            "custom-fields-wrapper", index)
    body = value["Value"]
    # Value:{} was observed to normalize to null in Apple. Empty is supported
    # only through the original explicit empty array, never by repairing bytes.
    require(type(body) is dict and set(body) == {"WFDictionaryFieldValueItems"}
            and type(body["WFDictionaryFieldValueItems"]) is list,
            "custom-fields-explicit-items", index)
    keys, normalization_items = set(), []
    for cell_index, item in enumerate(body["WFDictionaryFieldValueItems"]):
        require(type(item) is dict and set(item) == {"WFItemType", "WFKey", "WFValue"},
                "custom-fields-flat-text-only", index)
        tag = item["WFItemType"]
        # The unchanged original #ref decoder emits JSON zero as plist real 0.
        # A direct Foundation/WFAction observation retained original typed bytes
        # and found exactly real 0 -> integer 0 for these native text-item tags.
        # Record this known normalization; do not coerce or modify the input.
        require((type(tag) is int and tag == 0) or
                (type(tag) is float and tag == 0.0 and math.copysign(1.0, tag) > 0),
                "custom-fields-flat-text-only", index)
        if type(tag) is float:
            normalization_items.append(cell_index)
        key = literal_dictionary_text(item["WFKey"], index)
        require(key not in keys, "custom-fields-duplicate-key", index)
        keys.add(key)
        literal_dictionary_text(item["WFValue"], index)
    return normalization_items


def verify_workflow(workflow):
    require(type(workflow) is dict, "workflow-shape")
    actions = workflow.get("WFWorkflowActions")
    require(type(actions) is list, "actions-shape")
    producers = {}
    for index, action in enumerate(actions):
        require(type(action) is dict and type(action.get("WFWorkflowActionIdentifier")) is str,
                "action-shape", index)
        params = action.get("WFWorkflowActionParameters", {})
        require(type(params) is dict, "parameters-shape", index)
        if "UUID" in params:
            key = shared.identity(params["UUID"], index)
            require(key not in producers, "duplicate-output-identity", index)
            producers[key] = (index, params)
        if "CustomOutputName" in params:
            require("UUID" in params and type(params["CustomOutputName"]) is str
                    and bool(params["CustomOutputName"]), "output-name", index)
    checked, unverified, normalizations = [], [], []
    for index, action in enumerate(actions):
        if action["WFWorkflowActionIdentifier"] != IDENTIFIER:
            unverified.append(index)
            continue
        params = action.get("WFWorkflowActionParameters", {})
        require(set(params) <= PARAMETER_KEYS | shared.IDENTITY_KEYS,
                "unsupported-native-parameter", index)
        require("WFInput" in params, "missing-content-reference", index)
        for key in REFERENCE_KEYS & set(params):
            shared.input_attachment(params[key], index, producers)
        for key in TEXT_KEYS & set(params):
            shared.title_value(params[key], index, producers)
        for key in LITERAL_KEYS & set(params):
            require(type(params[key]) is str, "account-blog-literal-only", index)
        for key in PICKER_KEYS & set(params):
            if type(params[key]) is not str:
                shared.input_attachment(params[key], index, producers)
        for key in CONTROL_KEYS & set(params):
            require(type(params[key]) is bool, "control-literal-boolean", index)
        if "AllowComments" in params and type(params["AllowComments"]) is not bool:
            shared.input_attachment(params["AllowComments"], index, producers)
        if "CustomFields" in params:
            for cell_index in custom_fields(params["CustomFields"], index):
                normalizations.append({
                    "path": ["WFWorkflowActions", index, "WFWorkflowActionParameters",
                             "CustomFields", "Value", "WFDictionaryFieldValueItems",
                             cell_index, "WFItemType"],
                    "submittedType": "plist real 0", "nativeReturnedType": "plist integer 0",
                })
        checked.append({"index": index,
                        "parametersPresent": sorted(set(params) - shared.IDENTITY_KEYS),
                        "parameterContainerPresent": "WFWorkflowActionParameters" in action})
    require(bool(checked), "no-wordpress-actions")
    return {"status": "PASS_SCOPED_WORDPRESS_WIRE", "actionsCount": len(actions),
            "verifiedWordPressActions": checked, "unverifiedOtherActionIndices": unverified,
            "referencePolicy": "earlier unique named ActionOutput only",
            "customFieldsPolicy": "original encoded flat literal text; explicit empty items array",
            "knownNativeNormalizations": normalizations,
            "runtimeContentSubtypeProven": False, "otherActionParametersVerified": False,
            "nativeRuntimeCredit": False}


def verify_bytes(data):
    require(type(data) is bytes and len(data) <= 16 * 1024 * 1024, "input-size-or-type")
    try:
        workflow = plistlib.loads(data)
    except Exception as failure:
        raise WireError("plist-decode") from failure
    return verify_workflow(workflow)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("shortcut", type=Path)
    args = parser.parse_args()
    try:
        require(not args.shortcut.is_symlink() and args.shortcut.is_file(), "ordinary-input-required")
        with args.shortcut.open("rb") as stream:
            data = stream.read(16 * 1024 * 1024 + 1)
        result = verify_bytes(data)
        result["inputSHA256"] = hashlib.sha256(data).hexdigest()
        print(json.dumps(result, sort_keys=True))
        return 0
    except (WireError, OSError) as failure:
        print(json.dumps({"status": "REJECT", "error": str(failure), "nativeRuntimeCredit": False}), file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
