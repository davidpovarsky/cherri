#!/usr/bin/env python3
"""Read-only, fail-closed wire guard for the standalone original-Pure Trello module.

This validates only these five native action shapes and their named, earlier
ActionOutput references. It neither executes nor authenticates a Trello action,
proves runtime content subtypes, serializes a plist, nor validates other actions.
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
    raise RuntimeError("Frozen original title/reference validator changed")
SPEC = importlib.util.spec_from_file_location("pure_trello_wire", SHARED_PATH)
shared = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(shared)
WireError, require = shared.WireError, shared.require
PREFIX = "is.workflow.actions."
# Component contract, not an alternate action catalog. Its exact native source
# and all seventeen keys are checked independently against native-contract.json.
PROFILES = {
    PREFIX + "trello.add.board": {
        "required": {"WFTrelloName"},
        "text": {"WFTrelloName", "WFTrelloDescription"}, "references": set(), "enums": {}},
    PREFIX + "trello.add.list": {
        "required": {"WFTrelloName", "WFTrelloBoard"},
        "text": {"WFTrelloName"}, "references": {"WFTrelloBoard"},
        "enums": {"WFTrelloPosition": ("Top", "Bottom")}},
    PREFIX + "trello.add.card": {
        "required": {"WFTrelloName", "WFTrelloBoard", "WFTrelloList"},
        "text": {"WFTrelloName", "WFTrelloDueDate", "WFTrelloDescription"},
        "references": {"WFTrelloBoard", "WFTrelloList", "WFTrelloAttachments"},
        "enums": {"WFTrelloCardPosition": ("Top", "Bottom")}},
    PREFIX + "trello.get": {
        "required": set(), "text": set(), "references": {"WFTrelloBoard", "WFTrelloList"},
        "enums": {"WFTrelloItemType": ("Boards", "Lists", "Cards")}},
    PREFIX + "properties.trello": {
        "required": {"WFInput", "WFContentItemPropertyName"}, "text": set(), "references": {"WFInput"},
        "enums": {"WFContentItemPropertyName": ("Description", "URL", "Card Due Date", "Card Attachments", "Name")}},
}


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
        allowed = profile["text"] | profile["references"] | set(profile["enums"]) | shared.IDENTITY_KEYS
        require(set(params) <= allowed, "unexpected-native-parameter", index)
        require(profile["required"] <= set(params), "missing-required-native-parameter", index)
        for key in profile["text"] & set(params):
            shared.title_value(params[key], index, producers)
        for key in profile["references"] & set(params):
            shared.input_attachment(params[key], index, producers)
        for key, choices in profile["enums"].items():
            if key in params:
                require(type(params[key]) is str and params[key] in choices, "unsupported-enum-wire", index)
        verified.append({"index": index, "identifier": identifier,
                         "parametersPresent": sorted(set(params) - shared.IDENTITY_KEYS),
                         "parameterContainerPresent": "WFWorkflowActionParameters" in action})
    require(bool(verified), "no-trello-actions")
    return {"status": "PASS_SCOPED_TRELLO_WIRE", "actionsCount": len(actions),
            "verifiedTrelloActions": verified, "unverifiedOtherActionIndices": unverified,
            "referencePolicy": "earlier unique named ActionOutput only",
            "dynamicEnumSupport": False, "runtimeContentSubtypeProven": False,
            "otherActionParametersVerified": False, "nativeRuntimeCredit": False}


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
