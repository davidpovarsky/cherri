"""Dedicated53 frame replay over an authenticated per-workflow graph registry.

The immutable149 observer is unchanged. All typed value decoding remains its
existing strict native_value implementation. No result substitutes for a frame.
"""
from __future__ import annotations

import math
import re
from typing import Any

import native_contract_fixtures as fixtures
from native_complete_cohort_observation import (
    COMMIT, NONCE, SHA, UUID, MAX_ORIGINAL, canonical, exact, keys, native_value, require,
)
from dedicated53_packets import EMPTY_TARGETS
from native_complete_cohort_observation import OriginalFiles

from native_go_fixture_stream import FixtureRejected, _json

PROTOCOL = "ios-imported-dedicated53-engine/1"
VALUE_SCHEMA = "cherri-dedicated53-value-events/1"
# Preserve the actual engine ceilings as well as the inherited file-parser caps.
ENGINE_MAX_ACTIONS = 2048
ENGINE_MAX_FRAMES = 128
ENGINE_MAX_EVENTS = 16384
ENGINE_SECONDS = 30
REGISTRY_KEYS = frozenset(("name", "workflowUUID", "unsignedSHA256", "signedSHA256",
                           "storedGraphSHA256", "actionCount"))
CONTEXT_KEYS = frozenset((
    "compilerCommitSha", "compilerTreeSha", "sourceReceiptSHA256",
    "builtHarnessCommitSha", "controllerCommitSha", "runId", "runNonce",
    "deviceUdid", "deviceRuntimeIdentifier", "phaseId", "fixtureId", "name",
    "workflowUUID", "unsignedSHA256", "signedSHA256", "storedGraphSHA256",
    "executionProtocol", "platform", "signedImportExercised", "construction",
    "macOSDiagnostic", "receiverSelfTest", "packetToken", "packetSHA256",
    "workflowRegistrySHA256", "rootRole",
))


def validate_registry(context: Any, registry: Any, checked_packet: dict[str, Any]) -> dict[str, str]:
    keys(context, CONTEXT_KEYS, "D53_CONTEXT_SCHEMA")
    packet = checked_packet["packet"]
    roles = set(checked_packet["workflows"])
    keys(registry, roles, "D53_REGISTRY_ROLES")
    require(context["executionProtocol"] == PROTOCOL and context["platform"] == "iOS"
            and context["signedImportExercised"] is True
            and context["construction"] == "actual-signed-imported-stored-workflow"
            and context["macOSDiagnostic"] is False and context["receiverSelfTest"] is False,
            "D53_GENUINE_SIGNED_IOS")
    require(type(context["deviceRuntimeIdentifier"]) is str and re.fullmatch(
        r"com\.apple\.CoreSimulator\.SimRuntime\.iOS-27(?:-[0-9]+)+",
        context["deviceRuntimeIdentifier"]) is not None, "D53_IOS_RUNTIME")
    for field in ("compilerCommitSha", "compilerTreeSha", "builtHarnessCommitSha", "controllerCommitSha"):
        require(type(context[field]) is str and COMMIT.fullmatch(context[field]) is not None,
                "D53_CONTEXT_" + field)
    for field in ("sourceReceiptSHA256", "packetSHA256", "workflowRegistrySHA256"):
        require(type(context[field]) is str and SHA.fullmatch(context[field]) is not None,
                "D53_CONTEXT_" + field)
    require(type(context["deviceUdid"]) is str and UUID.fullmatch(context["deviceUdid"]) is not None,
            "D53_DEVICE_UUID")
    require(type(context["runNonce"]) is str and NONCE.fullmatch(context["runNonce"]) is not None
            and context["runNonce"] != "0" * 32, "D53_NONZERO_RUN_NONCE")
    for field in ("runId", "phaseId"):
        require(type(context[field]) is str and 0 < len(context[field].encode()) <= 128,
                "D53_CONTEXT_" + field)
    require(context["fixtureId"] == packet["fixtureId"]
            and context["packetToken"] == packet["packetToken"]
            and context["rootRole"] == checked_packet["rootRole"]
            and context["phaseId"] == "import-" + checked_packet["rootRole"] + "-" + context["runNonce"]
            and context["workflowRegistrySHA256"] == fixtures.sha(canonical(registry)),
            "D53_SOURCE_PACKET_REGISTRY_JOIN")
    uuids, names = {}, set()
    for role, entry in registry.items():
        keys(entry, REGISTRY_KEYS, "D53_REGISTRY_ENTRY")
        workflow = checked_packet["workflows"][role]
        count = len(workflow["document"]["WFWorkflowActions"])
        require(count <= ENGINE_MAX_ACTIONS, "D53_ORIGINAL_ENGINE_ACTION_BOUND")
        require(entry["name"] == workflow["packet"]["name"]
                and entry["unsignedSHA256"] == workflow["packet"]["unsignedSha256"]
                and type(entry["actionCount"]) is int and entry["actionCount"] == count,
                "D53_REGISTRY_PACKET_GRAPH")
        require((count == 0) == (role == "target" and packet["fixtureId"] in EMPTY_TARGETS),
                "D53_ONLY_TWO_ORIGINAL_EMPTY_TARGETS")
        require(type(entry["workflowUUID"]) is str and UUID.fullmatch(entry["workflowUUID"]) is not None,
                "D53_REGISTRY_IMPORTED_UUID")
        require(entry["workflowUUID"].lower() not in uuids and entry["name"] not in names,
                "D53_DISTINCT_IMPORTED_WORKFLOWS")
        for field in ("unsignedSHA256", "signedSHA256", "storedGraphSHA256"):
            require(type(entry[field]) is str and SHA.fullmatch(entry[field]) is not None,
                    "D53_REGISTRY_HASH_" + field)
        uuids[entry["workflowUUID"].lower()] = role
        names.add(entry["name"])
    require(sum(entry["actionCount"] for entry in registry.values()) <= ENGINE_MAX_ACTIONS,
            "D53_ORIGINAL_ENGINE_TOTAL_ACTION_BOUND")
    root = registry[context["rootRole"]]
    require(all(context[field] == root[field] for field in
                ("name", "workflowUUID", "unsignedSHA256", "signedSHA256", "storedGraphSHA256")),
            "D53_ACTUAL_ROOT_CONTEXT")
    return uuids


def validate_action_values(raw: bytes, *, context: dict[str, Any], registry: dict[str, Any],
                           checked_packet: dict[str, Any]) -> dict[str, Any]:
    uuid_roles = validate_registry(context, registry, checked_packet)
    require(type(raw) is bytes and 0 < len(raw) <= MAX_ORIGINAL and raw.endswith(b"\n"),
            "D53_VALUE_STREAM")
    rows = [fixtures._json(line) for line in raw.splitlines()]
    require(2 <= len(rows) <= 100000, "D53_VALUE_EVENT_COUNT")
    require(len(rows) <= ENGINE_MAX_EVENTS, "D53_ORIGINAL_ENGINE_EVENT_BOUND")
    graphs = {role: value["document"]["WFWorkflowActions"]
              for role, value in checked_packet["workflows"].items()}
    frames, invocations, active = {}, {}, {}
    stack, events = [], []
    previous_uptime = None
    root_frame = None

    def identity(value: Any, code: str) -> str:
        require(type(value) is str and re.fullmatch(r"[A-Za-z0-9._:-]{1,128}", value) is not None, code)
        return value

    def action_identity(detail: dict[str, Any], role: str) -> tuple[int, dict[str, Any]]:
        index = detail["index"]
        require(type(index) is int and 0 <= index < len(graphs[role]), "D53_VALUE_ACTION_INDEX")
        action = graphs[role][index]
        require(detail["identifier"] == action["WFWorkflowActionIdentifier"]
                and type(detail["actualClass"]) is str and 0 < len(detail["actualClass"]) <= 256,
                "D53_ORIGINAL_ACTION_IDENTIFIER")
        params = action.get("WFWorkflowActionParameters", {})
        if "UUID" in params:
            require(detail["actualUUID"] == params["UUID"], "D53_ORIGINAL_ACTION_UUID")
        else:
            require(detail["actualUUID"] is None or
                    (type(detail["actualUUID"]) is str and UUID.fullmatch(detail["actualUUID"]) is not None),
                    "D53_NATIVE_ASSIGNED_ACTION_UUID")
        return index, action

    for sequence, row in enumerate(rows):
        keys(row, {"schema", "sequence", "runNonce", "workflowUUID", "unsignedSHA256",
                   "uptime", "frameId", "kind", "detail"}, "D53_VALUE_EVENT_SCHEMA")
        require(row["schema"] == VALUE_SCHEMA and type(row["sequence"]) is int
                and row["sequence"] == sequence and row["runNonce"] == context["runNonce"],
                "D53_VALUE_EVENT_IDENTITY")
        require(type(row["workflowUUID"]) is str and row["workflowUUID"].lower() in uuid_roles,
                "D53_EVENT_IMPORTED_WORKFLOW")
        role = uuid_roles[row["workflowUUID"].lower()]
        entry = registry[role]
        require(row["workflowUUID"] == entry["workflowUUID"]
                and row["unsignedSHA256"] == entry["unsignedSHA256"], "D53_EVENT_ACTUAL_GRAPH_IDENTITY")
        require(type(row["uptime"]) in (int, float) and math.isfinite(row["uptime"])
                and row["uptime"] >= 0
                and (previous_uptime is None or row["uptime"] >= previous_uptime), "D53_VALUE_EVENT_TIME")
        previous_uptime = row["uptime"]
        frame_id = identity(row["frameId"], "D53_VALUE_FRAME_ID")
        detail = row["detail"]
        if row["kind"] == "frame-start":
            keys(detail, {"parentFrameId", "parentInvocationId", "storedWorkflowUUID",
                          "storedGraphSHA256", "input"}, "D53_VALUE_FRAME_START_SCHEMA")
            require(frame_id not in frames and len(frames) < 4096, "D53_VALUE_FRAME_REPLAY")
            require(len(frames) < ENGINE_MAX_FRAMES, "D53_ORIGINAL_ENGINE_FRAME_BOUND")
            require(detail["storedWorkflowUUID"] == entry["workflowUUID"]
                    and detail["storedGraphSHA256"] == entry["storedGraphSHA256"],
                    "D53_VALUE_FRAME_STORED_GRAPH")
            parent, invocation = detail["parentFrameId"], detail["parentInvocationId"]
            if root_frame is None:
                require(sequence == 0 and parent is None and invocation is None
                        and role == context["rootRole"], "D53_VALUE_ROOT_START")
                root_frame = frame_id
            else:
                require(stack and parent == stack[-1] and parent in active
                        and active[parent] == invocation and invocation in invocations,
                        "D53_VALUE_CHILD_ACTUAL_PARENT")
                call = invocations[invocation]
                require(call["identifier"] == "is.workflow.actions.runworkflow"
                        and not call["completed"] and not call["childFrames"],
                        "D53_VALUE_CHILD_ORIGINAL_CALL")
                parent_role = frames[parent]["role"]
                expected_self = parent_role == "target"
                require(role == "target" and (expected_self or
                        (parent_role == "caller" and parent == root_frame
                         and context["rootRole"] == "caller")), "D53_REGISTERED_CALL_TO_TARGET")
                original = graphs[parent_role][call["index"]]["WFWorkflowActionParameters"]
                require(exact(original.get("WFWorkflow"), {"isSelf": expected_self,
                                                           "workflowName": registry["target"]["name"]})
                        and original.get("WFWorkflowName") == registry["target"]["name"],
                        "D53_ORIGINAL_CALL_SELECTOR_AND_CHILD_UUID")
                call["childFrames"].append(frame_id)
            frames[frame_id] = {
                "frameId": frame_id, "role": role, "workflowUUID": entry["workflowUUID"],
                "unsignedSHA256": entry["unsignedSHA256"], "storedGraphSHA256": entry["storedGraphSHA256"],
                "parentFrameId": parent, "parentInvocationId": invocation,
                "startSequence": sequence, "startUptime": row["uptime"],
                "input": native_value(detail["input"]).semantic(), "actions": [], "finished": False,
            }
            stack.append(frame_id)
        elif row["kind"] == "action-will-run":
            require(stack and stack[-1] == frame_id and frame_id not in active
                    and frames[frame_id]["role"] == role, "D53_VALUE_ACTION_FRAME")
            keys(detail, {"invocationId", "index", "actualUUID", "identifier", "actualClass",
                          "input", "processedParameters"}, "D53_VALUE_PREPARE_SCHEMA")
            invocation = identity(detail["invocationId"], "D53_VALUE_INVOCATION_ID")
            require(invocation not in invocations and len(invocations) < 50000,
                    "D53_VALUE_INVOCATION_REPLAY")
            index, _ = action_identity(detail, role)
            parameters = native_value(detail["processedParameters"]).semantic()
            require(parameters["kind"] == "Map", "D53_ACTUAL_PROCESSED_PARAMETERS")
            invocations[invocation] = {
                "invocationId": invocation, "frameId": frame_id, "role": role, "index": index,
                "identifier": detail["identifier"], "actualUUID": detail["actualUUID"],
                "actualClass": detail["actualClass"], "prepareSequence": sequence,
                "prepareUptime": row["uptime"], "input": native_value(detail["input"]).semantic(),
                "processedParameters": parameters, "childFrames": [], "completed": False,
            }
            active[frame_id] = invocation
        elif row["kind"] == "action-completed":
            require(stack and stack[-1] == frame_id and frame_id in active
                    and frames[frame_id]["role"] == role, "D53_VALUE_COMPLETION_FRAME")
            keys(detail, {"invocationId", "index", "actualUUID", "identifier", "actualClass",
                          "error", "inputAtCompletion", "output", "controllerPendingInput"},
                 "D53_VALUE_COMPLETION_SCHEMA")
            invocation = detail["invocationId"]
            require(invocation == active[frame_id] and invocation in invocations,
                    "D53_VALUE_COMPLETION_INVOCATION")
            event = invocations[invocation]
            action_identity(detail, role)
            require(all(exact(detail[field], event[field]) for field in
                        ("index", "actualUUID", "identifier", "actualClass"))
                    and detail["error"] is None and not event["completed"],
                    "D53_VALUE_COMPLETION_IDENTITY")
            event.update({
                "completionSequence": sequence, "completionUptime": row["uptime"],
                "inputAtCompletion": native_value(detail["inputAtCompletion"]).semantic(),
                "output": native_value(detail["output"]).semantic(),
                "pendingInputAtCompletion": native_value(detail["controllerPendingInput"]).semantic(),
                "completed": True,
            })
            frames[frame_id]["actions"].append(invocation)
            events.append(event)
            del active[frame_id]
        elif row["kind"] == "frame-finished":
            require(stack and stack[-1] == frame_id and frame_id not in active
                    and frames[frame_id]["role"] == role, "D53_VALUE_FINISH_FRAME")
            keys(detail, {"cancelled", "error", "output", "actionOutputsAtFinish"}, "D53_VALUE_FINISH_SCHEMA")
            require(detail["cancelled"] is False and detail["error"] is None
                    and not frames[frame_id]["finished"], "D53_VALUE_NATIVE_FAILURE")
            require(bool(frames[frame_id]["actions"]) or
                    (role == "target" and context["fixtureId"] in EMPTY_TARGETS
                     and not graphs[role]), "D53_UNEXPLAINED_ACTIONLESS_FRAME")
            frames[frame_id].update({
                "finishSequence": sequence, "finishUptime": row["uptime"],
                "output": native_value(detail["output"]).semantic(),
                "actionOutputsAtFinish": native_value(detail["actionOutputsAtFinish"]).semantic(),
                "finished": True,
            })
            stack.pop()
            if frame_id == root_frame:
                require(sequence == len(rows) - 1 and not stack, "D53_VALUE_ROOT_FINISH")
        else:
            raise fixtures.FixtureRejected("D53_VALUE_UNEXPECTED_EVENT")
    require(root_frame is not None and not stack and not active
            and all(frame["finished"] for frame in frames.values())
            and all(event["completed"] for event in invocations.values()), "D53_INCOMPLETE_NATIVE_VALUES")
    for event in invocations.values():
        require(len(event["childFrames"]) == (1 if event["identifier"] == "is.workflow.actions.runworkflow" else 0),
                "D53_EVERY_REAL_CALL_HAS_ONE_REAL_FRAME")
    root = frames[root_frame]
    require(root["finishUptime"] - root["startUptime"] <= ENGINE_SECONDS,
            "D53_ORIGINAL_ENGINE_TIME_BOUND")
    return {"actions": sorted(events, key=lambda event: event["prepareSequence"]),
            "frames": frames, "rootFrameId": root_frame, "rootInput": root["input"],
            "finalOutput": root["output"], "actionOutputsAtFinish": root["actionOutputsAtFinish"],
            "rawStreamSHA256": fixtures.sha(raw), "executionProtocol": PROTOCOL,
            "completionInputIsWillRunInput": False, "formalAcceptanceGranted": False}


def validate_ui_sequence(raw: bytes, *, files: OriginalFiles, context: dict[str, Any],
                         native: dict[str, Any], expected_displays: tuple[str, ...],
                         expected_choices: tuple[str, ...] = ()) -> dict[str, Any]:
    """Join actual modal AX/tap originals to distinct native invocations.

    Consecutive equal result dialogs need no artificial absent interval. A
    second tap must belong to a different genuine active action invocation.
    The collector progress bytes and native trace independently bind that fact.
    """
    require(type(raw) is bytes and 0 < len(raw) <= MAX_ORIGINAL and raw.endswith(b"\n"), "UI_STREAM")
    rows = [_json(line) for line in raw.splitlines()]
    require(2 <= len(rows) <= 4096, "UI_EVENT_COUNT")
    protocol = context["executionProtocol"]
    bundle = "org.cherrilang.qa.Receiver" if protocol == PROTOCOL else None
    require(bundle is not None, "UI_NATIVE_PROTOCOL")
    actions = {event["invocationId"]: event for event in native["actions"]}
    displayed: list[str] = []
    choices: list[str] = []
    display_invocations: list[str] = []
    menu_invocations: list[str] = []
    tapped: set[str] = set()
    pending: dict[str, Any] | None = None
    previous = -1.0
    snapshots: list[dict[str, Any]] = []

    def tree(pin: Any, uptime: float) -> dict[tuple[int, ...], dict[str, Any]]:
        value = files.json(pin, 2 * 1024 * 1024)
        keys(value, {"schema", "bundleIdentifier", "applicationState", "uptime", "nodes"}, "UI_TREE_SCHEMA")
        require(value["schema"] == "cherri-native-complete-ax/1"
                and value["bundleIdentifier"] == bundle
                and type(value["applicationState"]) is int and value["applicationState"] == 4
                and type(value["uptime"]) in (int, float) and value["uptime"] == uptime,
                "UI_FOREGROUND_NATIVE_TREE")
        require(type(value["nodes"]) is list and 0 < len(value["nodes"]) <= 8192, "UI_TREE_BOUNDS")
        found: dict[tuple[int, ...], dict[str, Any]] = {}
        for row in value["nodes"]:
            keys(row, {"path", "type", "typeName", "label", "identifier", "enabled", "selected",
                       "frame", "childCount"}, "UI_NODE_SCHEMA")
            require(type(row["path"]) is list and len(row["path"]) <= 64
                    and all(type(i) is int and 0 <= i <= 8192 for i in row["path"]), "UI_NODE_PATH")
            path = tuple(row["path"])
            require(path not in found and (not path or path[:-1] in found), "UI_TREE_PATH_ORDER")
            require(type(row["type"]) is int and row["type"] >= 0
                    and row["typeName"] in ("application", "window", "sheet", "alert", "button",
                                             "staticText", "textView", "other", "unsupported")
                    and type(row["label"]) is str and len(row["label"].encode()) <= 65536
                    and type(row["identifier"]) is str and len(row["identifier"].encode()) <= 4096
                    and type(row["enabled"]) is bool and type(row["selected"]) is bool
                    and type(row["childCount"]) is int and 0 <= row["childCount"] <= 8192, "UI_NODE_VALUES")
            keys(row["frame"], {"x", "y", "width", "height"}, "UI_FRAME_SCHEMA")
            require(all(type(number) in (int, float) and math.isfinite(number)
                        for number in row["frame"].values()), "UI_FRAME_VALUES")
            found[path] = row
        require(() in found and found[()]["typeName"] == "application", "UI_TREE_ROOT")
        for path, row in found.items():
            actual = [p[-1] for p in found if p and p[:-1] == path]
            require(actual == list(range(row["childCount"])), "UI_COMPLETE_CHILD_TREE")
        return found

    for sequence, row in enumerate(rows):
        keys(row, {"schema", "sequence", "runNonce", "shortcutName", "deviceUdid",
                   "executionProtocol", "uptime", "event", "detail"}, "UI_EVENT_SCHEMA")
        require(row["schema"] == "cherri-native-complete-ui-events/2"
                and type(row["sequence"]) is int and row["sequence"] == sequence
                and all(row[k] == context[k] for k in
                        ("runNonce", "shortcutName", "deviceUdid", "executionProtocol")), "UI_EVENT_CONTEXT")
        now = row["uptime"]
        require(type(now) in (int, float) and math.isfinite(now) and now >= previous, "UI_EVENT_TIME")
        previous = now
        detail, kind = row["detail"], row["event"]
        if kind == "started":
            keys(detail, {"tapCount"}, "UI_STARTED_SCHEMA")
            require(sequence == 0 and type(detail["tapCount"]) is int and detail["tapCount"] == 0, "UI_STARTED")
        elif kind in ("result-observed", "choice-observed"):
            keys(detail, {"invocationId", "frameId", "index", "identifier", "prepareSequence",
                          "progress", "snapshot", "containerPath", "contentPath", "buttonPath",
                          "actualText"}, "UI_OBSERVATION_SCHEMA")
            require(pending is None and detail["invocationId"] in actions
                    and detail["invocationId"] not in tapped, "UI_DISTINCT_NATIVE_INVOCATION")
            event = actions[detail["invocationId"]]
            require(all(exact(detail[k], event[k]) for k in
                        ("frameId", "index", "identifier", "prepareSequence"))
                    and event["prepareUptime"] <= now <= event["completionUptime"], "UI_ACTIVE_ACTION")
            expected_id = ("is.workflow.actions.showresult" if kind == "result-observed"
                           else "is.workflow.actions.choosefrommenu")
            require(event["identifier"] == expected_id, "UI_ORIGINAL_MODAL_ACTION")
            progress = files.json(detail["progress"], 65536)
            keys(progress, {"schema", "runNonce", "shortcutName", "deviceUdid", "executionProtocol",
                            "state", "uptime", "frameId", "invocationId", "index", "identifier",
                            "prepareSequence"}, "UI_PROGRESS_SCHEMA")
            require(progress["schema"] == "cherri-native-complete-progress/1"
                    and progress["state"] == "active"
                    and all(exact(progress[k], context[k]) for k in
                            ("runNonce", "shortcutName", "deviceUdid", "executionProtocol"))
                    and all(exact(progress[k], detail[k]) for k in
                            ("frameId", "invocationId", "index", "identifier", "prepareSequence"))
                    and event["prepareUptime"] <= progress["uptime"] <= now, "UI_ACTUAL_COLLECTOR_PROGRESS")
            nodes = tree(detail["snapshot"], now)
            paths = {}
            for key in ("containerPath", "contentPath", "buttonPath"):
                require(type(detail[key]) is list and all(type(i) is int for i in detail[key]), "UI_SELECTED_PATH")
                path = tuple(detail[key])
                require(path in nodes, "UI_SELECTED_NODE")
                paths[key] = path
            container = paths["containerPath"]
            modals = [path for path, node in nodes.items() if node["typeName"] in ("alert", "sheet")
                      and node["frame"]["width"] > 0 and node["frame"]["height"] > 0]
            require(modals == [container], "UI_UNIQUE_NATIVE_MODAL")
            require(all(len(path) > len(container) and path[:len(container)] == container
                        for key, path in paths.items() if key != "containerPath"), "UI_MODAL_CONTAINMENT")
            content, button = nodes[paths["contentPath"]], nodes[paths["buttonPath"]]
            require(button["typeName"] == "button" and button["enabled"]
                    and button["frame"]["width"] > 0 and button["frame"]["height"] > 0,
                    "UI_ACTUAL_ENABLED_BUTTON")
            require(type(detail["actualText"]) is str and content["label"] == detail["actualText"],
                    "UI_TEXT_COMES_FROM_AX")
            if kind == "result-observed":
                require(content["typeName"] in ("staticText", "textView")
                        and button["label"] in ("Done", "OK"), "UI_RESULT_CONTENT")
            else:
                require(paths["contentPath"] == paths["buttonPath"], "UI_MENU_CHOICE_IS_TAPPED_BUTTON")
            snapshots.append(dict(detail["snapshot"]))
            pending = {"kind": kind, "detail": detail, "observedUptime": now}
        elif kind == "tapped":
            keys(detail, {"invocationId", "frameId", "buttonPath", "tapCount", "returnedUptime"}, "UI_TAP_SCHEMA")
            require(pending is not None and type(detail["tapCount"]) is int and detail["tapCount"] == 1
                    and all(exact(detail[k], pending["detail"][k])
                            for k in ("invocationId", "frameId", "buttonPath")), "UI_ONE_ACTUAL_TAP")
            event = actions[detail["invocationId"]]
            require(type(detail["returnedUptime"]) in (int, float) and math.isfinite(detail["returnedUptime"])
                    and pending["observedUptime"] <= now <= detail["returnedUptime"]
                    and now <= event["completionUptime"], "UI_TAP_DURING_INVOCATION")
            identity = detail["invocationId"]
            tapped.add(identity)
            if pending["kind"] == "result-observed":
                displayed.append(pending["detail"]["actualText"])
                display_invocations.append(identity)
            else:
                choices.append(pending["detail"]["actualText"])
                menu_invocations.append(identity)
            pending = None
        elif kind == "finished":
            keys(detail, {"tapCount"}, "UI_FINISHED_SCHEMA")
            require(sequence == len(rows) - 1 and pending is None
                    and type(detail["tapCount"]) is int and detail["tapCount"] == len(tapped), "UI_FINISHED")
        else:
            raise FixtureRejected("UI_UNKNOWN_EVENT")
    require(rows[0]["event"] == "started" and rows[-1]["event"] == "finished", "UI_COMPLETE_STREAM")
    require(tuple(displayed) == expected_displays and tuple(choices) == expected_choices,
            "ORIGINAL_UI_SEQUENCE_MISMATCH")
    return {"displayed": displayed, "selected": choices, "displayInvocations": display_invocations,
            "menuInvocations": menu_invocations, "snapshotPins": snapshots,
            "nativeRawTypeObserved": False, "formalAcceptanceGranted": False}

