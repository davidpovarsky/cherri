#!/usr/bin/env python3
"""Verify bounded original-Pure Maps wire shape without rewriting the artifact.

This is not Maps entity validity, provider execution or native runtime evidence.
Array/entity values require actual earlier named output references.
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
OBSERVATIONS = {
    "metadata.original.json": "d10bea6b40ca797fe12bee8414b73c4ff0273bccdff06e4d054422d8130543bc",
    "carriers.original.json": "8519fda19c3f160811287886095d3a6250208ec0c72bd00ba9f11b14d00cf1cf",
    "factory.original.go.txt": "b5c66af4fbed2ff5a0e1abb5609ed28b01fae39db661b5d8c52e703ea98415d6",
}
if COMMON_PATH.is_symlink() or hashlib.sha256(COMMON_PATH.read_bytes()).hexdigest() != COMMON_SHA256:
    raise RuntimeError("Original Pack reference validator changed")
SPEC = importlib.util.spec_from_file_location("pure_maps_original_reference", COMMON_PATH)
common = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(common)
WireError, require = common.WireError, common.require

# Ordered fields and output declarations follow the exact retained native
# catalog factory above. They do not create a new native output or entity type.
DEFINITIONS = {
    "MapsShowPlacesInAppIntent": {
        "fields": {"places": "array", "attributes": "array", "languageId": "text"},
        "optional": set(), "outputType": "",
    },
    "StartNavigationIntent": {
        "fields": {"origin": "entity", "destinations": "array",
                   "transportationType": "transport", "preferences": "array"},
        "optional": {"preferences"}, "outputType": "variable",
    },
    "UpdateNavigationIntent": {
        "fields": {"navigation": "entity", "waypoints": "array"},
        "optional": set(), "outputType": "variable",
    },
}
OPTIONS = ("driving", "walking", "transit", "cycling", "any")


def profiles():
    originals = {}
    for name, digest in OBSERVATIONS.items():
        path = HERE / "native-observations" / name
        require(path.is_file() and not path.is_symlink(), "E_NATIVE_OBSERVATION")
        raw = path.read_bytes()
        require(hashlib.sha256(raw).hexdigest() == digest, "E_NATIVE_OBSERVATION")
        if name.endswith(".json"):
            originals[name] = json.loads(raw)
    metadata, carriers = originals["metadata.original.json"], originals["carriers.original.json"]
    require(len(metadata["native"]) == 3 and len(carriers["parameters"]) == 9,
            "E_NATIVE_OBSERVATION")
    source = {a["appIntentIdentifier"]: a for a in metadata["source"]["actions"]}
    result = {}
    for native in metadata["native"]:
        descriptor = native["descriptor"]
        intent = descriptor["AppIntentIdentifier"]
        require(intent in DEFINITIONS, "E_NATIVE_OBSERVATION")
        identifier = "com.apple.Maps." + intent
        require(native["outerIdentifier"] == identifier and identifier not in result,
                "E_NATIVE_OBSERVATION")
        expected = {"AppIntentIdentifier": intent, "BundleIdentifier": "com.apple.Maps",
                    "Name": "Maps", "TeamIdentifier": "0000000000"}
        require(descriptor == expected and all(type(v) is str for v in descriptor.values()),
                "E_NATIVE_OBSERVATION")
        spec = DEFINITIONS[intent]
        require([p["key"] for p in native["parameters"]] == list(spec["fields"])
                and [p["key"] for p in source[intent]["parameters"]] == list(spec["fields"]),
                "E_NATIVE_OBSERVATION")
        for key in spec["fields"]:
            observed = [p for p in carriers["parameters"]
                        if p["identifier"] == identifier and p["key"] == key]
            require(len(observed) == 1, "E_NATIVE_OBSERVATION")
            refs = [s for s in observed[0]["states"] if s["name"] == "ActionOutput"]
            require(len(refs) == 1 and refs[0].get("valid") is True
                    and refs[0].get("accepted") is True
                    and refs[0]["input"] == refs[0]["serialized"], "E_NATIVE_OBSERVATION")
        result[identifier] = {**spec, "descriptor": descriptor}
    require(len(result) == 3 and sum(len(p["fields"]) for p in result.values()) == 9,
            "E_NATIVE_OBSERVATION")
    prefs = [p for p in source["StartNavigationIntent"]["parameters"] if p["key"] == "preferences"]
    require(len(prefs) == 1 and prefs[0]["declaredDefault"] == {"array": {"elements": []}},
            "E_NATIVE_OBSERVATION")
    transport = [p for a in metadata["native"]
                 if a["descriptor"]["AppIntentIdentifier"] == "StartNavigationIntent"
                 for p in a["parameters"] if p["key"] == "transportationType"]
    require(len(transport) == 1 and len(transport[0]["states"]) == len(OPTIONS),
            "E_NATIVE_OBSERVATION")
    for state, option in zip(transport[0]["states"], OPTIONS):
        require(state["input"] == option
                and state["serialized"] == {"identifier": option, "value": option},
                "E_NATIVE_OBSERVATION")
    return result


PROFILES = profiles()
IDENTITY_KEYS = {"UUID", "CustomOutputName"}
MAX_ACTIONS, MAX_NODES, MAX_DEPTH = 10000, 250000, 96


def walk(value, visit, index=None):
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
    producers, names, void_ids, void_names = {}, {}, set(), set()
    for index, action in enumerate(actions):
        require(type(action) is dict
                and type(action.get("WFWorkflowActionIdentifier")) is str
                and ("WFWorkflowActionParameters" in action
                     or (allow_parameterless_unrelated
                         and action["WFWorkflowActionIdentifier"] not in PROFILES))
                and type(action.get("WFWorkflowActionParameters", {})) is dict, "E_ACTION", index)
        identifier, params = action["WFWorkflowActionIdentifier"], action.get("WFWorkflowActionParameters", {})
        require(not identifier.startswith("com.apple.Maps.") or identifier in PROFILES,
                "E_MAPS_IDENTIFIER", index)
        if "UUID" in params:
            key = common.identity(params["UUID"], index)
            require(key not in producers, "E_DUPLICATE_UUID", index)
            producers[key] = (index, params)
            if type(params.get("CustomOutputName")) is str and params["CustomOutputName"]:
                names.setdefault(params["CustomOutputName"], set()).add(key)
        if identifier in PROFILES:
            require("UUID" in params, "E_MAPS_UUID", index)
            require(type(params.get("CustomOutputName")) is str and bool(params["CustomOutputName"]),
                    "E_MAPS_IDENTITY_ANCHOR", index)
            if not PROFILES[identifier]["outputType"]:
                void_ids.add(common.identity(params["UUID"], index))
                void_names.add(params["CustomOutputName"])

    # The native-void action gains an identity, not an output. Check even nested
    # parameters of unrelated actions so no later consumer can turn it into one.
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
        require(len(names[params["CustomOutputName"]]) == 1, "E_MAPS_NAME_AMBIGUOUS", index)
        require(set(params) <= set(profile["fields"]) | IDENTITY_KEYS | {"AppIntentDescriptor"},
                "E_MAPS_KEYS", index)
        descriptor = params.get("AppIntentDescriptor")
        require(type(descriptor) is dict and descriptor == profile["descriptor"]
                and all(type(v) is str for v in descriptor.values()), "E_MAPS_DESCRIPTOR", index)
        for key, kind in profile["fields"].items():
            require(key in profile["optional"] or key in params, "E_MAPS_REQUIRED:" + key, index)
            if key not in params:
                continue
            value = params[key]
            if kind in {"array", "entity"}:
                require(type(value) is dict and value.get("WFSerializationType") == "WFTextTokenAttachment",
                        "E_MAPS_REFERENCE_ONLY:" + key, index)
                common.input_attachment(value, index, producers)
            elif kind == "text":
                common.title_value(value, index, producers)
            elif kind == "transport":
                if type(value) is dict and set(value) == {"identifier", "value"}:
                    require(type(value["identifier"]) is str and type(value["value"]) is str
                            and value["identifier"] in OPTIONS and value["value"] == value["identifier"],
                            "E_MAPS_TRANSPORT", index)
                else:
                    common.input_attachment(value, index, producers)
            else:
                raise WireError("E_MAPS_PROFILE at action index " + str(index))
            def record_edge(node):
                if node.get("Type") == "ActionOutput":
                    common.reference(node, index, producers)
                    require(len(names.get(node["OutputName"], set())) == 1,
                            "E_MAPS_NAME_AMBIGUOUS", index)
                    producer = producers[common.identity(node["OutputUUID"], index)]
                    edges.append({"consumerIndex": index, "parameterKey": key,
                                  "producerIndex": producer[0], "outputName": node["OutputName"],
                                  "outputUUID": node["OutputUUID"]})
            walk(value, record_edge, index)
            fields.setdefault(identifier, []).append(key)
        checked.append(index)
    require(bool(checked), "E_NO_MAPS_ACTION")
    return {"status": "PASS_BOUNDED_ORIGINAL_PURE_MAPS_WIRE",
            "totalActionCount": len(actions), "checkedActionCount": len(checked),
            "checkedActionIndices": checked, "uniqueProducerUUIDs": len(producers),
            "voidIdentityAnchorCount": len(void_ids), "referenceEdges": edges,
            "checkedFieldsByIdentifier": fields, "nativeRuntimeCredit": False,
            "entityTypeValidityVerified": False, "otherActionParametersVerified": False,
            "literalArraysSupported": False, "assemblyAdoption": False}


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
