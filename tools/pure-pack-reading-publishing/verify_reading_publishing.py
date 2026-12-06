#!/usr/bin/env python3
"""Read-only, fail-closed wire guard for standalone original-Pure Instapaper and Tumblr workflows.

Verifies only three qualified native shapes and earlier named ActionOutput
references. Does not execute, authenticate, serialize or rewrite any workflow.
Native runtime content subtypes and other action parameters remain unverified.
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
SPEC = importlib.util.spec_from_file_location("pure_reading_publishing_wire", SHARED_PATH)
shared = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(shared)
WireError, require = shared.WireError, shared.require
PREFIX = "is.workflow.actions."
# Fourteen instantiated fields from native-contract.json. Dynamic picker values
# are opaque supplied values; no account lookup or inferred provider enumeration.
PROFILES = {
    PREFIX + "instapaper.get": {
        "required": set(), "text": set(), "references": set(),
        "pickers": {"WFInstapaperFolder"}, "enums": {},
        "scalars": {"WFBookmarkCount": "number"}},
    PREFIX + "instapaper.add": {
        "required": {"WFInputURL"}, "text": {"WFInputURL"}, "references": set(),
        "pickers": {"WFInstapaperFolder"}, "enums": {}, "scalars": {}},
    PREFIX + "tumblr.post": {
        "required": {"WFInput"}, "references": {"WFInput"},
        "text": {"WFPostTitle", "WFPostSource", "WFPostCaption", "WFPostTags", "WFPostDescription"},
        "pickers": {"WFBlogName", "WFPostType"},
        "enums": {"WFPostState": ("Post Now", "Add to Queue", "Save as Draft", "Post Privately")},
        "scalars": {"WFComposeInApp": "boolean"}},
}


def picker(value, index, producers, choices=None):
    if type(value) is dict:
        shared.input_attachment(value, index, producers)
    else:
        require(type(value) is str, "picker-wire", index)
        if choices is not None:
            require(value in choices, "unsupported-enum-wire", index)


def scalar(value, kind, index, producers):
    if type(value) is dict:
        shared.input_attachment(value, index, producers)
        return
    if kind == "boolean":
        require(type(value) is bool, "boolean-wire", index)
    else:
        # Original Pure literals are signed 64-bit integers or finite doubles.
        # Preserve their exact types and values; do not clamp or coerce counts.
        valid = (type(value) is int and -(1 << 63) <= value < (1 << 63)) or (type(value) is float and math.isfinite(value))
        require(valid, "number-wire", index)


def verify_workflow(workflow):
    require(type(workflow) is dict, "workflow-shape")
    actions = workflow.get("WFWorkflowActions")
    require(type(actions) is list, "actions-shape")
    producers = {}
    for index, action in enumerate(actions):
        require(type(action) is dict, "action-shape", index)
        require(type(action.get("WFWorkflowActionIdentifier")) is str, "action-identifier", index)
        params = action.get("WFWorkflowActionParameters", {})
        require(type(params) is dict, "parameters-shape", index)
        if "UUID" in params:
            key = shared.identity(params["UUID"], index)
            require(key not in producers, "duplicate-output-identity", index)
            producers[key] = (index, params)
        if "CustomOutputName" in params:
            require(type(params["CustomOutputName"]) is str and bool(params["CustomOutputName"]), "output-name", index)
    verified, unverified = [], []
    for index, action in enumerate(actions):
        identifier = action["WFWorkflowActionIdentifier"]
        if identifier not in PROFILES:
            unverified.append(index)
            continue
        profile = PROFILES[identifier]
        params = action.get("WFWorkflowActionParameters", {})
        allowed = profile["text"] | profile["references"] | profile["pickers"] | set(profile["enums"]) | set(profile["scalars"]) | shared.IDENTITY_KEYS
        require(set(params) <= allowed, "unsupported-native-parameter", index)
        require(profile["required"] <= set(params), "missing-required-native-parameter", index)
        for key in profile["text"] & set(params):
            shared.title_value(params[key], index, producers)
        for key in profile["references"] & set(params):
            shared.input_attachment(params[key], index, producers)
        for key in profile["pickers"] & set(params):
            picker(params[key], index, producers)
        for key, choices in profile["enums"].items():
            if key in params:
                picker(params[key], index, producers, choices)
        for key, kind in profile["scalars"].items():
            if key in params:
                scalar(params[key], kind, index, producers)
        if identifier == PREFIX + "tumblr.post" and params.get("WFComposeInApp") is True:
            raise WireError("compose-in-app-true-not-lossless-on-observed-macos at action index " + str(index))
        verified.append({"index": index, "identifier": identifier,
                         "parametersPresent": sorted(set(params) - shared.IDENTITY_KEYS),
                         "parameterContainerPresent": "WFWorkflowActionParameters" in action})
    require(bool(verified), "no-reading-publishing-actions")
    return {"status": "PASS_SCOPED_READING_PUBLISHING_WIRE", "actionsCount": len(actions),
            "verifiedReadingPublishingActions": verified, "unverifiedOtherActionIndices": unverified,
            "referencePolicy": "earlier unique named ActionOutput only",
            "dynamicPickerPolicy": "opaque literal or earlier named ActionOutput; no token-string picker",
            "composeInAppLiteralTrueQualified": False, "providerSelectionsDiscovered": False,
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
