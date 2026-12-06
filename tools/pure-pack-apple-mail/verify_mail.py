#!/usr/bin/env python3
"""Check the bounded original-Pure Mail authoring profile without rewriting it.

The twelve native action identities/descriptors are retained observations from
PR53. Passing this checker proves authored wire shape and reference provenance,
not Mail entity validity, provider execution, import, or runtime effects.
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
HERE = Path(__file__).resolve().parent
COMMON_PATH = HERE.parent / "pure-pack-setters/verify_title_setters.py"
COMMON_SHA256 = "a3a4625cabd9411dbbd30b553ac3ff5a843ffcce2c5aaefeac618e3f07c65c2e"
CONTRACT_SHA256 = "bf65a7d2a1137a24629673b703067133183cb70b26e4002e11bb1eae698d4dfa"
if COMMON_PATH.is_symlink() or hashlib.sha256(COMMON_PATH.read_bytes()).hexdigest() != COMMON_SHA256:
    raise RuntimeError("Original Pack reference validator changed")
SPEC = importlib.util.spec_from_file_location("pure_mail_original_reference", COMMON_PATH)
common = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(common)
WireError, require = common.WireError, common.require


def contract():
    path = HERE / "native-contract.json"
    require(not path.is_symlink() and path.is_file(), "E_NATIVE_CONTRACT")
    raw = path.read_bytes()
    require(hashlib.sha256(raw).hexdigest() == CONTRACT_SHA256, "E_NATIVE_CONTRACT")
    actions = json.loads(raw)["actions"]
    require(len(actions) == 12, "E_NATIVE_CONTRACT")
    profiles = {}
    for action in actions:
        identifier = action["identifier"]
        require(identifier not in profiles and identifier == "com.apple.mail." + action["intent"],
                "E_NATIVE_CONTRACT")
        parameters = {p["key"]: p for p in action["parameters"] if p["profile"] != "show"}
        profiles[identifier] = {**action, "parametersByKey": parameters}
    require(sum(len(a["parametersByKey"]) for a in profiles.values()) == 47, "E_NATIVE_CONTRACT")
    return profiles


PROFILES = contract()
IDENTITY_KEYS = {"UUID", "CustomOutputName"}
MAX_ACTIONS = 10000
MAX_NODES = 250000
MAX_DEPTH = 96


def walk(value, visit, index=None):
    """Visit every stored mapping, retaining cycles/depth as explicit failures."""
    active, count = set(), [0]
    def descend(node, depth):
        count[0] += 1
        require(count[0] <= MAX_NODES and depth <= MAX_DEPTH, "E_VALUE_BOUND", index)
        if type(node) not in (dict, list):
            return
        marker = id(node)
        require(marker not in active, "E_VALUE_CYCLE", index)
        active.add(marker)
        try:
            if type(node) is dict:
                visit(node)
                for item in node.values():
                    descend(item, depth + 1)
            else:
                for item in node:
                    descend(item, depth + 1)
        finally:
            active.remove(marker)
    descend(value, 0)


def verify(workflow, *, allow_parameterless_unrelated=False):
    require(type(workflow) is dict and type(workflow.get("WFWorkflowActions")) is list,
            "E_WORKFLOW")
    walk(workflow, lambda node: None)
    actions = workflow["WFWorkflowActions"]
    require(len(actions) <= MAX_ACTIONS, "E_ACTION_BOUND")
    producers, void_ids, void_names = {}, set(), set()
    for index, action in enumerate(actions):
        require(type(action) is dict
                and type(action.get("WFWorkflowActionIdentifier")) is str
                and ("WFWorkflowActionParameters" in action
                     or (allow_parameterless_unrelated
                         and action["WFWorkflowActionIdentifier"] not in PROFILES))
                and type(action.get("WFWorkflowActionParameters", {})) is dict,
                "E_ACTION", index)
        identifier, params = action["WFWorkflowActionIdentifier"], action.get("WFWorkflowActionParameters", {})
        require(not identifier.startswith("com.apple.mail.") or identifier in PROFILES,
                "E_MAIL_IDENTIFIER", index)
        if "UUID" in params:
            key = common.identity(params["UUID"], index)
            require(key not in producers, "E_DUPLICATE_UUID", index)
            producers[key] = (index, params)
        if identifier in PROFILES:
            require("UUID" in params, "E_MAIL_UUID", index)
            require(type(params.get("CustomOutputName")) is str and bool(params["CustomOutputName"]),
                    "E_MAIL_IDENTITY_ANCHOR", index)
            if not PROFILES[identifier]["outputType"]:
                void_ids.add(common.identity(params["UUID"], index))
                void_names.add(params["CustomOutputName"])
    # This scans ALL action parameters, including unrelated later actions.
    # A native-void identity anchor cannot acquire an output through a foreign
    # action or nested text/opaque reference envelope.
    for index, action in enumerate(actions):
        def reject_void(node):
            candidate = node.get("OutputUUID")
            if type(candidate) is str:
                try:
                    key = common.identity(candidate, index)
                except WireError:
                    key = None
                require(key not in void_ids, "E_VOID_REFERENCE", index)
            if node.get("Type") == "ActionOutput":
                name = node.get("OutputName")
                require(type(name) is not str or name not in void_names, "E_VOID_REFERENCE", index)
            if node.get("Type") == "Variable":
                name = node.get("VariableName")
                require(type(name) is not str or name not in void_names, "E_VOID_REFERENCE", index)
        walk(action.get("WFWorkflowActionParameters", {}), reject_void, index)

    checked, fields, edges = [], {}, []
    for index, action in enumerate(actions):
        identifier, params = action["WFWorkflowActionIdentifier"], action.get("WFWorkflowActionParameters", {})
        if identifier not in PROFILES:
            continue
        profile = PROFILES[identifier]
        allowed = set(profile["parametersByKey"]) | IDENTITY_KEYS | {"AppIntentDescriptor"}
        require(set(params) <= allowed, "E_MAIL_KEYS", index)
        descriptor = params.get("AppIntentDescriptor")
        require(type(descriptor) is dict and descriptor == profile["descriptor"]
                and all(type(v) is str for v in descriptor.values()), "E_MAIL_DESCRIPTOR", index)
        for key, parameter in profile["parametersByKey"].items():
            require(parameter["optional"] or key in params, "E_MAIL_REQUIRED:" + key, index)
            if key not in params:
                continue
            value, kind = params[key], parameter["profile"]
            if kind in {"array", "entity", "recipients"}:
                common.input_attachment(value, index, producers)
            elif kind == "date":
                common.title_value(value, index, producers)
                require(type(value) is dict and value["Value"]["string"] == "\ufffc"
                        and set(value["Value"]["attachmentsByRange"]) == {"{0, 1}"},
                        "E_MAIL_DATE", index)
            elif kind == "bool":
                if type(value) is not bool:
                    common.input_attachment(value, index, producers)
            elif kind == "text":
                common.title_value(value, index, producers)
            elif kind == "flag":
                if type(value) is str:
                    require(value in parameter["enumValues"], "E_MAIL_FLAG", index)
                else:
                    common.input_attachment(value, index, producers)
            else:
                raise WireError("E_MAIL_PROFILE at action index " + str(index))
            def record_edge(node):
                if node.get("Type") == "ActionOutput":
                    common.reference(node, index, producers)
                    producer = producers[common.identity(node["OutputUUID"], index)]
                    edges.append({"consumerIndex": index, "parameterKey": key,
                                  "producerIndex": producer[0], "outputName": node["OutputName"],
                                  "outputUUID": node["OutputUUID"]})
            walk(value, record_edge, index)
            fields.setdefault(identifier, []).append(key)
        checked.append(index)
    require(bool(checked), "E_NO_MAIL_ACTION")
    return {"status": "PASS_BOUNDED_ORIGINAL_PURE_MAIL_WIRE",
            "totalActionCount": len(actions), "checkedActionCount": len(checked),
            "checkedActionIndices": checked, "uniqueProducerUUIDs": len(producers),
            "voidIdentityAnchorCount": len(void_ids), "referenceEdges": edges,
            "checkedFieldsByIdentifier": fields,
            "nativeRuntimeCredit": False, "entityTypeValidityVerified": False,
            "otherActionParametersVerified": False, "assemblyAdoption": False}


def verify_bytes(data):
    require(type(data) is bytes and len(data) <= 16 * 1024 * 1024, "E_INPUT_SIZE")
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
        print(json.dumps({"ok": False, "error": str(error), "nativeRuntimeCredit": False}),
              file=sys.stderr)
        return 1
    print(json.dumps({"ok": True, **result}, ensure_ascii=False, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
