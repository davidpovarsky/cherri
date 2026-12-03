"""Private, file-only contracts for one genuine stored-workflow File diagnostic.

This module does not sign, import, execute, coerce, or add a File semantic kind.
Original complete-cohort value/acceptance validators are never changed. Unknown
stored representations remain explicit raw observations, never semantic values.
"""
from __future__ import annotations

import base64
import copy
import hashlib
import json
import math
from pathlib import Path
import plistlib
import re
from typing import Any

import native_complete_cohort_observation as observation
from native_go_fixture_stream import FixtureRejected, _json, sha

require, keys, exact = observation.require, observation.keys, observation.exact
SHA, NONCE, UUID = observation.SHA, observation.NONCE, observation.UUID
MAX_ORIGINAL = observation.MAX_ORIGINAL
MAX_VALUE_NODES = observation.MAX_VALUE_NODES
MAX_VALUE_DEPTH = observation.MAX_VALUE_DEPTH
CASE_ID = "qa-file-archive-zip-diagnostic-v2/native-class"
MANIFEST_SCHEMA = "cherri-native-file-diagnostic-inputs/1"
OWNER_SCHEMA = "cherri-native-file-diagnostic-owner/1"
OWNER_STATUS = "RAW_DIAGNOSTIC_OBSERVATION_CLOSED"
PLAN_SCHEMA = "cherri-native-file-diagnostic-plan/1"
SOURCE_PATH = "tools/shortcuts-simulator-qa/fixtures/qa-file-archive-zip-diagnostic-v2.cherri"
SOURCE_SHA256 = "b43f42f85b8dda06ccffecabe28849bc5899992a01ed13d3d834a9fce51aa5c0"
ORACLE_SHA256 = "539a079afd9ef25a7e6c893494300f86f9f8db22c9dc4b58bbb433d4e492c365"
EXPECTED_NAME = "cherri-debug.json"
EXPECTED_FILE_CLASS = "WFGenericFileContentItem"
EXPECTED_ROLES = {
    "originalText": (5, "is.workflow.actions.gettext", "original"),
    "archive": (6, "is.workflow.actions.makezip", "archive"),
    "extractedCollection": (7, "is.workflow.actions.unzip", "extracted"),
    "extractedCount": (8, "is.workflow.actions.count", "extractedCount"),
    "namedCollection": (9, "is.workflow.actions.setitemname", "named"),
    "namedCount": (10, "is.workflow.actions.count", "namedCount"),
    "namedPublicType": (11, "is.workflow.actions.getitemtype", "namedType"),
    "namedBytes64": (12, "is.workflow.actions.base64encode", "namedBytes64"),
    "nameStem": (13, "is.workflow.actions.getitemname", "namedStem"),
    "nameExtension": (14, "is.workflow.actions.properties.files", "namedExtension"),
    "extractedPublicType": (16, "is.workflow.actions.getitemtype", "extractedType"),
    "binaryWitness": (18, "is.workflow.actions.base64encode", "binaryWitness"),
    "textWitness": (19, "is.workflow.actions.gettext", "textWitness"),
    "dictionaryWitness": (20, "is.workflow.actions.dictionary", "dictionaryWitness"),
}


def bounded_raw_value(value: Any) -> dict:
    """Validate the existing encoder's wire grammar without decoding a value.

    In particular UNOBSERVED carries only its authentic class and presence. It
    cannot acquire value/bytes/name fields or become an accepted File value.
    """
    nodes = [0]
    common = {"present", "nativeClass", "kind"}

    def text(v, maximum=256):
        require(type(v) is str and 0 < len(v.encode()) <= maximum, "RAW_NATIVE_TEXT")

    def visit(row, depth):
        nodes[0] += 1
        require(nodes[0] <= MAX_VALUE_NODES and depth <= MAX_VALUE_DEPTH, "RAW_NATIVE_VALUE_BOUNDS")
        require(type(row) is dict and type(row.get("kind")) is str, "RAW_NATIVE_VALUE_SCHEMA")
        kind = row["kind"]
        if kind == "NIL":
            keys(row, common, "RAW_NATIVE_NIL_SCHEMA")
            require(row["present"] is False and row["nativeClass"] is None, "RAW_NATIVE_NIL")
            return
        require(row.get("present") is True, "RAW_NATIVE_PRESENT")
        text(row.get("nativeClass"))
        if kind in ("NSNULL", "UNOBSERVED"):
            keys(row, common, "RAW_NATIVE_OPAQUE_SCHEMA")
        elif kind in ("CFBOOLEAN", "NSNUMBER"):
            keys(row, common | {"cfTypeId", "cfBooleanTypeId", "value"}, "RAW_NATIVE_NUMBER_SCHEMA")
            require(all(type(row[k]) is int and row[k] > 0 for k in ("cfTypeId", "cfBooleanTypeId")),
                    "RAW_NATIVE_CF_TYPES")
            if kind == "CFBOOLEAN":
                require(type(row["value"]) is bool and row["cfTypeId"] == row["cfBooleanTypeId"],
                        "RAW_NATIVE_BOOLEAN")
            else:
                require(type(row["value"]) in (int, float) and math.isfinite(row["value"])
                        and row["cfTypeId"] != row["cfBooleanTypeId"], "RAW_NATIVE_NUMBER")
        elif kind == "NSSTRING":
            keys(row, common | {"value"}, "RAW_NATIVE_STRING_SCHEMA")
            require(type(row["value"]) is str and len(row["value"].encode()) <= 2 * 1024**2,
                    "RAW_NATIVE_STRING")
        elif kind == "NSATTRIBUTEDSTRING":
            keys(row, common | {"plainString"}, "RAW_NATIVE_ATTRIBUTED_SCHEMA")
            visit(row["plainString"], depth + 1)
            require(row["plainString"]["kind"] == "NSSTRING", "RAW_NATIVE_ATTRIBUTED_TEXT")
        elif kind == "WFOBJECTTYPE":
            keys(row, common | {"declaredClassName"}, "RAW_NATIVE_OBJECT_TYPE_SCHEMA")
            visit(row["declaredClassName"], depth + 1)
            require(row["declaredClassName"]["kind"] == "NSSTRING"
                    and row["declaredClassName"]["value"], "RAW_NATIVE_OBJECT_TYPE_NAME")
        elif kind == "WFOBJECTREPRESENTATION":
            keys(row, common | {"observationSource", "object"}, "RAW_NATIVE_REPRESENTATION_SCHEMA")
            require(row["observationSource"] == "stored-object-getter", "RAW_NATIVE_STORED_OBJECT_ONLY")
            visit(row["object"], depth + 1)
        elif kind == "WFNUMBERCONTENTITEM":
            keys(row, common | {"number"}, "RAW_NATIVE_NUMBER_ITEM_SCHEMA")
            visit(row["number"], depth + 1)
            require(row["number"]["kind"] in ("NSNUMBER", "CFBOOLEAN"), "RAW_NATIVE_NUMBER_ITEM")
        elif kind in ("NSARRAY", "NSORDEREDSET", "WFCONTENTCOLLECTION"):
            extra = {"itemContainerClass"} if kind == "WFCONTENTCOLLECTION" else set()
            keys(row, common | {"cardinality", "items"} | extra, "RAW_NATIVE_COLLECTION_SCHEMA")
            require(type(row["items"]) is list and type(row["cardinality"]) is int
                    and 0 <= row["cardinality"] == len(row["items"]) <= MAX_VALUE_NODES,
                    "RAW_NATIVE_COLLECTION_COUNT")
            if extra:
                text(row["itemContainerClass"])
            for child in row["items"]:
                visit(child, depth + 1)
        elif kind == "NSDICTIONARY":
            keys(row, common | {"cardinality", "entries"}, "RAW_NATIVE_MAP_SCHEMA")
            require(type(row["entries"]) is list and type(row["cardinality"]) is int
                    and 0 <= row["cardinality"] == len(row["entries"]) <= MAX_VALUE_NODES,
                    "RAW_NATIVE_MAP_COUNT")
            seen = set()
            for entry in row["entries"]:
                keys(entry, {"key", "value"}, "RAW_NATIVE_MAP_ENTRY")
                visit(entry["key"], depth + 1); visit(entry["value"], depth + 1)
                k = entry["key"]
                require(k["kind"] in ("NSSTRING", "WFOBJECTTYPE"), "RAW_NATIVE_MAP_KEY_KIND")
                name = (k["kind"], k["value"] if k["kind"] == "NSSTRING" else k["declaredClassName"]["value"])
                require(name not in seen, "RAW_NATIVE_DUPLICATE_KEY")
                seen.add(name)
        elif kind in ("WFSTRINGCONTENTITEM", "WFDICTIONARYCONTENTITEM", "WFIMAGECONTENTITEM", "WFCONTENTITEM"):
            keys(row, common | {"representationSource", "representations"}, "RAW_NATIVE_ITEM_SCHEMA")
            require(row["representationSource"] == "stored-representationsByType", "RAW_NATIVE_ITEM_STORED_ONLY")
            visit(row["representations"], depth + 1)
            require(row["representations"]["kind"] == "NSDICTIONARY", "RAW_NATIVE_ITEM_REPRESENTATIONS")
        elif kind == "UIIMAGE_CGIMAGE":
            # This fixed text/archive diagnostic has no image input or action.
            # Do not accept an image hash without authenticating original pixels.
            raise FixtureRejected("UNEXPECTED_IMAGE_IN_FILE_DIAGNOSTIC")
        else:
            raise FixtureRejected("RAW_NATIVE_UNKNOWN_WIRE_KIND")

    visit(value, 0)
    return copy.deepcopy(value)


def validate_graph(unsigned: bytes, oracle: bytes, points: dict) -> list:
    require(type(unsigned) is bytes and 0 < len(unsigned) <= 16 * 1024**2, "FILE_DIAGNOSTIC_UNSIGNED")
    require(type(oracle) is bytes and len(oracle) == 83 and sha(oracle) == ORACLE_SHA256,
            "FILE_DIAGNOSTIC_EXACT_ORACLE")
    try:
        graph = plistlib.loads(unsigned)
    except Exception as error:
        raise FixtureRejected("FILE_DIAGNOSTIC_PLIST") from error
    require(type(graph) is dict and type(graph.get("WFWorkflowActions")) is list, "FILE_DIAGNOSTIC_GRAPH")
    actions = graph["WFWorkflowActions"]
    require(len(actions) == 105 and len(actions) <= 2048, "FILE_DIAGNOSTIC_ORIGINAL105")
    require(type(points) is dict and set(points) == set(EXPECTED_ROLES), "FILE_DIAGNOSTIC_ALL_POINTS")
    for role, (index, identifier, name) in EXPECTED_ROLES.items():
        point = points[role]
        keys(point, {"index", "identifier", "parametersPresent", "uuidPresent", "uuid"}, "FILE_POINT_SCHEMA")
        action = actions[index]
        require(type(action) is dict and action.get("WFWorkflowActionIdentifier") == identifier,
                "FILE_POINT_IDENTIFIER")
        params = action.get("WFWorkflowActionParameters")
        require(type(params) is dict and params.get("CustomOutputName") == name
                and type(params.get("UUID")) is str and UUID.fullmatch(params["UUID"]), "FILE_POINT_OUTPUT")
        require(exact(point, {"index": index, "identifier": identifier, "parametersPresent": True,
                            "uuidPresent": True, "uuid": params["UUID"]}), "FILE_POINT_GRAPH_JOIN")
    require(actions[5]["WFWorkflowActionParameters"].get("WFTextActionText", "").encode() == oracle,
            "FILE_TEXT_ORACLE_JOIN")
    edges = [(6, "WFInput", "originalText"), (7, "WFArchive", "archive"),
             (8, "Input", "extractedCollection"), (9, "WFInput", "extractedCollection"),
             (10, "Input", "namedCollection"), (11, "WFInput", "namedCollection"),
             (12, "WFInput", "namedCollection"), (13, "WFInput", "namedCollection"),
             (14, "WFInput", "namedCollection"), (16, "WFInput", "extractedCollection")]
    for index, key, producer in edges:
        token = actions[index]["WFWorkflowActionParameters"].get(key)
        require(type(token) is dict and set(token) == {"Value", "WFSerializationType"}
                and token["WFSerializationType"] == "WFTextTokenAttachment", "FILE_FULL_COLLECTION_REFERENCE")
        value = token["Value"]
        require(type(value) is dict and set(value) == {"OutputName", "OutputUUID", "Type"}
                and value["Type"] == "ActionOutput" and value["OutputUUID"] == points[producer]["uuid"]
                and value["OutputName"] == EXPECTED_ROLES[producer][2], "FILE_EXACT_PRODUCER_EDGE")
    name = actions[9]["WFWorkflowActionParameters"]
    require(name.get("WFName") == EXPECTED_NAME and name.get("WFDontIncludeFileExtension") is False,
            "FILE_EXACT_NAME_AND_EXTENSION")
    require(actions[6]["WFWorkflowActionParameters"].get("WFArchiveFormat") == "zip",
            "FILE_ORIGINAL_ZIP_FORMAT")
    return actions


def one_supported_scalar(raw: dict, kind: str):
    """Use the unchanged decoder only for supported scalar witness outputs."""
    value = observation.native_value(raw)
    if value.kind == "ContentCollection":
        require(len(value.value) == 1, "FILE_WITNESS_SINGLE_OUTPUT")
        value = value.value[0]
    require(value.kind == kind, "FILE_WITNESS_SCALAR_KIND")
    return value.value


def producer_classes(raw: dict) -> dict:
    bounded_raw_value(raw)
    collection = raw["kind"] == "WFCONTENTCOLLECTION"
    items = raw["items"] if collection else []
    return {"containerKind": raw["kind"], "containerClass": raw["nativeClass"],
        "completeCollectionObserved": collection,
        "cardinality": raw["cardinality"] if collection else None,
        "itemClasses": [v["nativeClass"] for v in items],
        "itemKinds": [v["kind"] for v in items],
        "nominalFileClassObserved": collection and len(items) == 1
            and items[0]["kind"] == "WFCONTENTITEM" and items[0]["nativeClass"] == EXPECTED_FILE_CLASS,
        "semanticFileDecoded": False}


def project_outputs(observed: dict, oracle: bytes) -> dict:
    require(type(oracle) is bytes and len(oracle) == 83 and sha(oracle) == ORACLE_SHA256,
            "FILE_PROJECTION_ORACLE")
    require(set(observed["points"]) == set(EXPECTED_ROLES), "FILE_PROJECTION_POINTS")
    selected = {}
    for role, events in observed["points"].items():
        require(type(events) is list and len(events) == 1, "FILE_EXACT_SINGLE_PRODUCER_INVOCATION")
        require(events[0]["frameId"] == observed["rootFrameId"], "FILE_ORIGINAL_ROOT_PRODUCER")
        selected[role] = events[0]
    counts = {k: one_supported_scalar(selected[k]["output"], "Number")
              for k in ("extractedCount", "namedCount")}
    require(all(type(v) in (int, float) and v == 1 for v in counts.values()), "FILE_COMPLETE_COLLECTION_COUNT")
    text = {k: one_supported_scalar(selected[k]["output"], "Text")
            for k in ("namedBytes64", "nameStem", "nameExtension", "namedPublicType", "extractedPublicType")}
    require(all(type(v) is str and len(v.encode()) <= 512 for v in text.values()), "FILE_SCALAR_BYTE_BOUND")
    try:
        encoded = text["namedBytes64"].encode("ascii")
        decoded = base64.b64decode(encoded, validate=True)
    except (ValueError, UnicodeError) as error:
        raise FixtureRejected("FILE_EXACT_BASE64") from error
    require(base64.b64encode(decoded) == encoded and decoded == oracle, "FILE_EXACT83_BYTES")
    require(text["nameStem"] == "cherri-debug" and text["nameExtension"] == "json"
            and text["nameStem"] + "." + text["nameExtension"] == EXPECTED_NAME, "FILE_FULL_NAME")
    classes = {k: producer_classes(selected[k]["output"])
               for k in ("archive", "extractedCollection", "namedCollection", "binaryWitness", "textWitness", "dictionaryWitness")}
    for producer, count in (("extractedCollection", "extractedCount"), ("namedCollection", "namedCount")):
        if classes[producer]["completeCollectionObserved"]:
            require(classes[producer]["cardinality"] == counts[count], "FILE_NATIVE_COLLECTION_COUNT_JOIN")
    file_observed = classes["extractedCollection"]["nominalFileClassObserved"] and classes["namedCollection"]["nominalFileClassObserved"]
    return {"schema": "cherri-native-file-raw-output-projection/1",
        "status": "NOMINAL_FILE_CLASS_OBSERVED" if file_observed else "NOMINAL_FILE_CLASS_NOT_OBSERVED",
        "producerClasses": classes, "counts": counts, "bytes": len(decoded), "sha256": sha(decoded),
        "fullName": EXPECTED_NAME, "publicType": {k: text[k] for k in ("namedPublicType", "extractedPublicType")},
        "publicTypeUsedAsClassProof": False, "nativeFileClassObserved": file_observed,
        "storedFileRepresentationDecoded": False, "productionDebugExportFixed": False,
        "formalAcceptanceGranted": False, "semanticReplayExecuted": False,
        "actionJoins": {k: {f: v[f] for f in ("invocationId", "frameId", "index", "identifier", "actualUUID",
                                                   "prepareSequence", "completionSequence")}
                        for k, v in selected.items()}}


def validate_raw_action_values(raw: bytes, *, context: dict[str, Any],
                           action_points: dict[str, dict[str, Any]],
                           actions: list[dict[str, Any]]) -> dict[str, Any]:
    """Authenticate raw iOS callbacks over the exact signed stored graph.

    The outer source/run/artifact intake authenticates the collector. These
    events must be emitted by actual native callbacks. A final result cannot
    manufacture child frames, prepared arguments, effects, or action counts.
    """
    require(type(raw) is bytes and 0 < len(raw) <= MAX_ORIGINAL and raw.endswith(b"\n"), "VALUE_STREAM")
    rows = [_json(line) for line in raw.splitlines()]
    require(2 <= len(rows) <= 100000, "VALUE_EVENT_COUNT")
    protocol = context.get("executionProtocol")
    require(protocol == "ios-imported-workflow-engine/1",
            "VALUE_EXECUTION_PROTOCOL")
    require(context.get("platform") == "iOS" and context.get("signedImportExercised") is True
            and context.get("construction") == "actual-signed-imported-stored-workflow"
            and context.get("macOSDiagnostic") is False and context.get("receiverSelfTest") is False
            and type(context.get("deviceRuntimeIdentifier")) is str
            and re.fullmatch(r"com\.apple\.CoreSimulator\.SimRuntime\.iOS-27(?:-[0-9]+)+",
                             context["deviceRuntimeIdentifier"]) is not None,
            "SIGNED_IOS_VALUE_AUTHORITY")
    for field, pattern in (("runNonce", NONCE), ("unsignedSHA256", SHA),
                           ("storedGraphSHA256", SHA), ("workflowUUID", UUID)):
        require(type(context.get(field)) is str and pattern.fullmatch(context[field]) is not None,
                "VALUE_CONTEXT_" + field)
    require(context["runNonce"] != "0" * 32, "VALUE_CONTEXT_NONZERO_NONCE")
    require(type(actions) is list and 0 < len(actions) <= 2048, "VALUE_ORIGINAL_ACTIONS")
    for action in actions:
        require(type(action) is dict and type(action.get("WFWorkflowActionIdentifier")) is str
                and action["WFWorkflowActionIdentifier"], "VALUE_ORIGINAL_ACTION")
        require("WFWorkflowActionParameters" not in action or
                type(action["WFWorkflowActionParameters"]) is dict, "VALUE_ORIGINAL_PARAMETERS")
    for point in action_points.values():
        keys(point, {"index", "identifier", "parametersPresent", "uuidPresent", "uuid"}, "VALUE_POINT_SCHEMA")
        index = point["index"]
        require(type(index) is int and 0 <= index < len(actions), "VALUE_POINT_INDEX")
        parameters = actions[index].get("WFWorkflowActionParameters", {})
        require(point["identifier"] == actions[index]["WFWorkflowActionIdentifier"]
                and type(point["parametersPresent"]) is bool
                and point["parametersPresent"] == ("WFWorkflowActionParameters" in actions[index])
                and type(point["uuidPresent"]) is bool and point["uuidPresent"] == ("UUID" in parameters)
                and type(point["uuid"]) is str and point["uuid"] == parameters.get("UUID", ""),
                "VALUE_POINT_ORIGINAL_BINDING")
    frames: dict[str, dict[str, Any]] = {}
    invocations: dict[str, dict[str, Any]] = {}
    active: dict[str, str] = {}
    stack: list[str] = []
    observed: dict[str, list[dict[str, Any]]] = {key: [] for key in action_points}
    events: list[dict[str, Any]] = []
    previous_uptime = None
    root_frame = None

    def identity(value: Any, code: str) -> str:
        require(type(value) is str and re.fullmatch(r"[A-Za-z0-9._:-]{1,128}", value) is not None, code)
        return value

    def action_identity(detail: dict[str, Any]) -> tuple[int, dict[str, Any]]:
        index = detail["index"]
        require(type(index) is int and 0 <= index < len(actions), "VALUE_ACTION_INDEX")
        action = actions[index]
        require(detail["identifier"] == action["WFWorkflowActionIdentifier"]
                and type(detail["actualClass"]) is str and 0 < len(detail["actualClass"]) <= 256,
                "ORIGINAL_ACTION_IDENTIFIER")
        parameters = action.get("WFWorkflowActionParameters", {})
        if "UUID" in parameters:
            require(detail["actualUUID"] == parameters["UUID"], "ORIGINAL_ACTION_UUID")
        else:
            require(detail["actualUUID"] is None or
                    (type(detail["actualUUID"]) is str and UUID.fullmatch(detail["actualUUID"]) is not None),
                    "RUNTIME_ASSIGNED_ACTION_UUID")
        return index, action

    for sequence, row in enumerate(rows):
        keys(row, {"schema", "sequence", "runNonce", "workflowUUID", "unsignedSHA256",
                   "uptime", "frameId", "kind", "detail"}, "VALUE_EVENT_SCHEMA")
        require(row["schema"] == "cherri-native-complete-value-events/2"
                and type(row["sequence"]) is int and row["sequence"] == sequence
                and row["runNonce"] == context["runNonce"]
                and row["workflowUUID"] == context["workflowUUID"]
                and row["unsignedSHA256"] == context["unsignedSHA256"], "VALUE_EVENT_IDENTITY")
        require(type(row["uptime"]) in (int, float) and math.isfinite(row["uptime"])
                and row["uptime"] >= 0
                and (previous_uptime is None or row["uptime"] >= previous_uptime), "VALUE_EVENT_TIME")
        previous_uptime = row["uptime"]
        frame_id = identity(row["frameId"], "VALUE_FRAME_ID")
        detail = row["detail"]
        if row["kind"] == "frame-start":
            keys(detail, {"parentFrameId", "parentInvocationId", "storedWorkflowUUID",
                          "storedGraphSHA256", "input"}, "VALUE_FRAME_START_SCHEMA")
            require(frame_id not in frames and len(frames) < 4096, "VALUE_FRAME_REPLAY")
            require(detail["storedWorkflowUUID"] == context["workflowUUID"]
                    and detail["storedGraphSHA256"] == context["storedGraphSHA256"],
                    "VALUE_FRAME_STORED_GRAPH")
            parent, invocation = detail["parentFrameId"], detail["parentInvocationId"]
            if root_frame is None:
                require(sequence == 0 and parent is None and invocation is None, "VALUE_ROOT_START")
                root_frame = frame_id
            else:
                require(stack and parent == stack[-1] and parent in active
                        and active[parent] == invocation and invocation in invocations,
                        "VALUE_CHILD_ACTUAL_PARENT")
                call = invocations[invocation]
                require(call["identifier"] == "is.workflow.actions.runworkflow"
                        and not call["completed"] and not call["childFrames"], "VALUE_CHILD_ORIGINAL_CALL")
                call["childFrames"].append(frame_id)
            frames[frame_id] = {
                "frameId": frame_id, "parentFrameId": parent, "parentInvocationId": invocation,
                "startSequence": sequence, "startUptime": row["uptime"],
                "input": bounded_raw_value(detail["input"]), "actions": [], "finished": False,
            }
            stack.append(frame_id)
        elif row["kind"] == "action-will-run":
            require(stack and stack[-1] == frame_id and frame_id not in active, "VALUE_ACTION_FRAME")
            keys(detail, {"invocationId", "index", "actualUUID", "identifier", "actualClass",
                          "input", "processedParameters"}, "VALUE_PREPARE_SCHEMA")
            invocation = identity(detail["invocationId"], "VALUE_INVOCATION_ID")
            require(invocation not in invocations and len(invocations) < 50000, "VALUE_INVOCATION_REPLAY")
            index, _ = action_identity(detail)
            parameters = bounded_raw_value(detail["processedParameters"])
            require(parameters["kind"] == "NSDICTIONARY", "ACTUAL_PROCESSED_PARAMETERS_MAP")
            invocations[invocation] = {
                "invocationId": invocation, "frameId": frame_id, "index": index,
                "identifier": detail["identifier"], "actualUUID": detail["actualUUID"],
                "actualClass": detail["actualClass"], "prepareSequence": sequence,
                "prepareUptime": row["uptime"], "input": bounded_raw_value(detail["input"]),
                "processedParameters": parameters, "childFrames": [], "completed": False,
            }
            active[frame_id] = invocation
        elif row["kind"] == "action-completed":
            require(stack and stack[-1] == frame_id and frame_id in active, "VALUE_COMPLETION_FRAME")
            keys(detail, {"invocationId", "index", "actualUUID", "identifier", "actualClass",
                          "error", "inputAtCompletion", "output", "controllerPendingInput"},
                 "VALUE_COMPLETION_SCHEMA")
            invocation = detail["invocationId"]
            require(invocation == active[frame_id] and invocation in invocations, "VALUE_COMPLETION_INVOCATION")
            event = invocations[invocation]
            action_identity(detail)
            require(all(exact(detail[field], event[field]) for field in
                        ("index", "actualUUID", "identifier", "actualClass"))
                    and detail["error"] is None and not event["completed"], "VALUE_COMPLETION_IDENTITY")
            event.update({
                "completionSequence": sequence, "completionUptime": row["uptime"],
                "inputAtCompletion": bounded_raw_value(detail["inputAtCompletion"]),
                "output": bounded_raw_value(detail["output"]),
                "pendingInputAtCompletion": bounded_raw_value(detail["controllerPendingInput"]),
                "completed": True,
            })
            frames[frame_id]["actions"].append(invocation)
            events.append(event)
            for name, point in action_points.items():
                if event["index"] == point["index"]:
                    observed[name].append(event)
            del active[frame_id]
        elif row["kind"] == "frame-finished":
            require(stack and stack[-1] == frame_id and frame_id not in active, "VALUE_FINISH_FRAME")
            keys(detail, {"cancelled", "error", "output", "actionOutputsAtFinish"}, "VALUE_FINISH_SCHEMA")
            require(detail["cancelled"] is False and detail["error"] is None
                    and not frames[frame_id]["finished"], "VALUE_NATIVE_FAILURE")
            frames[frame_id].update({
                "finishSequence": sequence, "finishUptime": row["uptime"],
                "output": bounded_raw_value(detail["output"]),
                "actionOutputsAtFinish": bounded_raw_value(detail["actionOutputsAtFinish"]),
                "finished": True,
            })
            stack.pop()
            if frame_id == root_frame:
                require(sequence == len(rows) - 1 and not stack, "VALUE_ROOT_FINISH")
        else:
            raise FixtureRejected("VALUE_UNEXPECTED_EVENT")
    require(root_frame is not None and not stack and not active
            and all(frame["finished"] for frame in frames.values())
            and all(event["completed"] for event in invocations.values()), "INCOMPLETE_NATIVE_VALUES")
    root = frames[root_frame]
    return {"points": observed, "actions": sorted(events, key=lambda row: row["prepareSequence"]),
            "frames": frames, "rootFrameId": root_frame, "rootInput": root["input"],
            "finalOutput": root["output"], "actionOutputsAtFinish": root["actionOutputsAtFinish"],
            "rawStreamSHA256": sha(raw), "executionProtocol": protocol,
            "completionInputIsWillRunInput": False, "formalAcceptanceGranted": False}

