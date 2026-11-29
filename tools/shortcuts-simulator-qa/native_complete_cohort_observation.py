"""Replay actual native observations without converting missing evidence into values.

The native collection belongs to a separately source/product/device-bound owner.
These helpers consume original callback, UI and stored WorkflowKit value records.
They do not run a simulator, sign a shortcut, replace a source program, or grant
an acceptance tier. In particular the earlier macOS transient engine pilot is
not an authenticated iOS runtime observation.
"""
from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime
import hashlib
import json
import math
import os
from pathlib import Path, PurePosixPath
import re
import stat
from typing import Any

from native_go_fixture_stream import FixtureRejected, _json, sha

SCHEMA = "cherri-native-complete-case-observation/1"
VALUE_SCHEMA = "cherri-native-complete-value-events/2"
UI_SCHEMA = "cherri-native-complete-ui-events/2"
SHA = re.compile(r"[0-9a-f]{64}\Z")
COMMIT = re.compile(r"[0-9a-f]{40}\Z")
NONCE = re.compile(r"[0-9a-f]{32}\Z")
UUID = re.compile(r"[0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}\Z")
MAX_ORIGINAL = 64 * 1024 * 1024
MAX_VALUE_NODES = 8192
MAX_VALUE_DEPTH = 32


def require(value: bool, code: str) -> None:
    if not value:
        raise FixtureRejected(code)


def exact(left: Any, right: Any) -> bool:
    if type(left) is not type(right):
        return False
    if type(left) is dict:
        return left.keys() == right.keys() and all(exact(left[k], right[k]) for k in left)
    if type(left) is list:
        return len(left) == len(right) and all(exact(a, b) for a, b in zip(left, right))
    return left == right


def canonical(value: Any) -> bytes:
    return json.dumps(value, ensure_ascii=False, sort_keys=True,
                      separators=(",", ":"), allow_nan=False).encode("utf-8")


def keys(value: Any, expected: set[str] | frozenset[str], code: str) -> dict[str, Any]:
    require(type(value) is dict and set(value) == expected, code)
    return value


def instant(value: Any) -> datetime:
    require(type(value) is str and len(value) <= 40, "OBSERVATION_TIMESTAMP")
    try:
        result = datetime.fromisoformat(value.replace("Z", "+00:00"))
    except ValueError as error:
        raise FixtureRejected("OBSERVATION_TIMESTAMP") from error
    require(result.tzinfo is not None and result.utcoffset().total_seconds() == 0,
            "OBSERVATION_TIMESTAMP_UTC")
    return result


class OriginalFiles:
    """Read only exact relative regular members of a separately verified artifact.

    Archive/run acquisition, device ownership and native process closure remain
    the outer intake's obligation. No symlink or lexical path escape is accepted.
    A file read is hash- and metadata-stable; only its original bytes are returned.
    """
    def __init__(self, root: Path):
        self.root = Path(root)
        require(self.root.is_absolute() and not self.root.is_symlink()
                and self.root.is_dir(), "ORIGINAL_ROOT")
        self.consumed: dict[str, dict[str, Any]] = {}

    def read(self, pin: Any, limit: int = MAX_ORIGINAL) -> bytes:
        keys(pin, {"path", "bytes", "sha256"}, "ORIGINAL_PIN_SCHEMA")
        name = pin["path"]
        require(type(name) is str and 0 < len(name) <= 512 and "\\" not in name
                and "\x00" not in name, "ORIGINAL_PATH")
        parts = PurePosixPath(name)
        require(bool(parts.parts) and not parts.is_absolute() and parts.as_posix() == name
                and all(p not in ("", ".", "..") for p in parts.parts), "ORIGINAL_PATH")
        require(type(pin["bytes"]) is int and 0 <= pin["bytes"] <= limit
                and type(pin["sha256"]) is str and SHA.fullmatch(pin["sha256"]) is not None,
                "ORIGINAL_PIN")
        opened: list[int] = []
        try:
            parent = os.open(self.root, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
            opened.append(parent)
            for part in parts.parts[:-1]:
                parent = os.open(part, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW, dir_fd=parent)
                opened.append(parent)
            fd = os.open(parts.parts[-1], os.O_RDONLY | os.O_NOFOLLOW, dir_fd=parent)
            opened.append(fd)
            before = os.fstat(fd)
            require(stat.S_ISREG(before.st_mode) and before.st_size == pin["bytes"], "ORIGINAL_FILE")
            with os.fdopen(os.dup(fd), "rb") as stream:
                raw = stream.read(limit + 1)
            after = os.fstat(fd)
            path_after = os.stat(parts.parts[-1], dir_fd=parent, follow_symlinks=False)
            fields = ("st_dev", "st_ino", "st_mode", "st_uid", "st_gid", "st_size", "st_mtime_ns")
            require(all(getattr(before, k) == getattr(after, k) == getattr(path_after, k)
                        for k in fields), "ORIGINAL_CHANGED")
        except OSError as error:
            raise FixtureRejected("ORIGINAL_MEMBER_UNAVAILABLE_OR_SYMLINK") from error
        finally:
            for fd in reversed(opened):
                os.close(fd)
        require(len(raw) == pin["bytes"] and sha(raw) == pin["sha256"], "ORIGINAL_HASH")
        prior = self.consumed.get(name)
        require(prior is None or exact(prior, pin), "ORIGINAL_REBOUND")
        self.consumed[name] = dict(pin)
        return raw

    def json(self, pin: Any, limit: int = MAX_ORIGINAL) -> Any:
        return _json(self.read(pin, limit))


@dataclass(frozen=True)
class NativeValue:
    """An observed representation, retaining absent, null and collection kinds."""
    kind: str
    value: Any
    native_class: str | None

    def semantic(self) -> dict[str, Any]:
        if self.kind in ("List", "OrderedSet", "ContentCollection"):
            value = [item.semantic() for item in self.value]
        elif self.kind == "Map":
            value = {key: item.semantic() for key, item in self.value}
        else:
            value = self.value
        return {"kind": self.kind, "value": value}


def native_value(value: Any) -> NativeValue:
    """Decode the existing observer's actual stored-value algebra.

    No KVC lookup, content coercion, string-to-number conversion, expected value,
    or UNKNOWN fallback is performed here. Every nested kind and cardinality is
    checked. A stored representation is used only when all eligible original
    stored-object representations agree exactly.
    """
    state = [0]

    def visit(row: Any, depth: int) -> NativeValue:
        state[0] += 1
        require(state[0] <= MAX_VALUE_NODES and depth <= MAX_VALUE_DEPTH, "NATIVE_VALUE_BOUNDS")
        require(type(row) is dict and type(row.get("kind")) is str, "NATIVE_VALUE_SCHEMA")
        kind = row["kind"]
        if kind == "NIL":
            keys(row, {"present", "nativeClass", "kind"}, "NATIVE_NIL_SCHEMA")
            require(row["present"] is False and row["nativeClass"] is None, "NATIVE_NIL")
            return NativeValue("Absent", None, None)
        require(row.get("present") is True and type(row.get("nativeClass")) is str
                and 0 < len(row["nativeClass"]) <= 256, "NATIVE_CLASS")
        native_class = row["nativeClass"]
        common = {"present", "nativeClass", "kind"}
        if kind == "NSNULL":
            keys(row, common, "NATIVE_NULL_SCHEMA")
            return NativeValue("Null", None, native_class)
        if kind in ("CFBOOLEAN", "NSNUMBER"):
            keys(row, common | {"cfTypeId", "cfBooleanTypeId", "value"}, "NATIVE_NUMBER_SCHEMA")
            require(all(type(row[k]) is int and row[k] > 0
                        for k in ("cfTypeId", "cfBooleanTypeId")), "NATIVE_CF_TYPE")
            if kind == "CFBOOLEAN":
                require(type(row["value"]) is bool and row["cfTypeId"] == row["cfBooleanTypeId"],
                        "NATIVE_BOOLEAN_IDENTITY")
                return NativeValue("Bool", row["value"], native_class)
            require(type(row["value"]) in (int, float) and math.isfinite(row["value"])
                    and row["cfTypeId"] != row["cfBooleanTypeId"], "NATIVE_NUMBER_IDENTITY")
            return NativeValue("Number", row["value"], native_class)
        if kind == "NSSTRING":
            keys(row, common | {"value"}, "NATIVE_TEXT_SCHEMA")
            require(type(row["value"]) is str and len(row["value"].encode("utf-8")) <= MAX_ORIGINAL,
                    "NATIVE_TEXT")
            return NativeValue("Text", row["value"], native_class)
        if kind == "UIIMAGE_CGIMAGE":
            # New iOS collector channel: actual UIImage.CGImage dimensions and
            # its copied PNG original. No dimension is supplied from an oracle.
            keys(row, common | {"pixelWidth", "pixelHeight", "imageScale", "imageOrientation", "pngOriginal"}, "NATIVE_IMAGE_SCHEMA")
            require(all(type(row[k]) is int and 0 < row[k] <= 65536
                        for k in ("pixelWidth", "pixelHeight")), "NATIVE_IMAGE_DIMENSIONS")
            require(type(row["imageScale"]) in (int, float) and math.isfinite(row["imageScale"])
                    and row["imageScale"] > 0 and type(row["imageOrientation"]) is int
                    and 0 <= row["imageOrientation"] <= 7, "NATIVE_IMAGE_SCALE_ORIENTATION")
            keys(row["pngOriginal"], {"path", "bytes", "sha256"}, "NATIVE_IMAGE_ORIGINAL_PIN")
            require(type(row["pngOriginal"]["path"]) is str
                    and type(row["pngOriginal"]["bytes"]) is int
                    and 0 < row["pngOriginal"]["bytes"] <= 32 * 1024 * 1024
                    and type(row["pngOriginal"]["sha256"]) is str
                    and SHA.fullmatch(row["pngOriginal"]["sha256"]) is not None, "NATIVE_IMAGE_PIN")
            return NativeValue("Image", {"pixelWidth": row["pixelWidth"], "pixelHeight": row["pixelHeight"],
                                         "imageScale": row["imageScale"], "imageOrientation": row["imageOrientation"],
                                         "pngOriginal": dict(row["pngOriginal"])}, native_class)
        if kind == "NSATTRIBUTEDSTRING":
            keys(row, common | {"plainString"}, "NATIVE_ATTRIBUTED_SCHEMA")
            child = visit(row["plainString"], depth + 1)
            require(child.kind == "Text", "NATIVE_ATTRIBUTED_TEXT")
            return NativeValue("Text", child.value, native_class)
        if kind == "WFOBJECTREPRESENTATION":
            keys(row, common | {"observationSource", "object"}, "NATIVE_REPRESENTATION_SCHEMA")
            require(row["observationSource"] == "stored-object-getter", "NATIVE_STORED_OBJECT")
            return visit(row["object"], depth + 1)
        if kind == "WFNUMBERCONTENTITEM":
            keys(row, common | {"number"}, "NATIVE_NUMBER_ITEM_SCHEMA")
            child = visit(row["number"], depth + 1)
            require(child.kind in ("Number", "Bool"), "NATIVE_NUMBER_ITEM")
            return NativeValue(child.kind, child.value, native_class)
        if kind in ("NSARRAY", "NSORDEREDSET", "WFCONTENTCOLLECTION"):
            expected = common | {"cardinality", "items"}
            if kind == "WFCONTENTCOLLECTION":
                expected.add("itemContainerClass")
                require(type(row.get("itemContainerClass")) is str and row["itemContainerClass"],
                        "NATIVE_ITEM_CONTAINER")
            keys(row, expected, "NATIVE_COLLECTION_SCHEMA")
            require(type(row["items"]) is list and type(row["cardinality"]) is int
                    and 0 <= row["cardinality"] == len(row["items"]) <= MAX_VALUE_NODES,
                    "NATIVE_COLLECTION_CARDINALITY")
            name = {"NSARRAY": "List", "NSORDEREDSET": "OrderedSet",
                    "WFCONTENTCOLLECTION": "ContentCollection"}[kind]
            return NativeValue(name, tuple(visit(item, depth + 1) for item in row["items"]), native_class)
        if kind == "NSDICTIONARY":
            keys(row, common | {"cardinality", "entries"}, "NATIVE_MAP_SCHEMA")
            require(type(row["entries"]) is list and type(row["cardinality"]) is int
                    and 0 <= row["cardinality"] == len(row["entries"]) <= MAX_VALUE_NODES,
                    "NATIVE_MAP_CARDINALITY")
            values: list[tuple[str, NativeValue]] = []
            seen: set[str] = set()
            for entry in row["entries"]:
                keys(entry, {"key", "value"}, "NATIVE_MAP_ENTRY")
                key = visit(entry["key"], depth + 1)
                require(key.kind == "Text" and key.value not in seen, "NATIVE_MAP_KEY")
                seen.add(key.value)
                values.append((key.value, visit(entry["value"], depth + 1)))
            return NativeValue("Map", tuple(sorted(values)), native_class)
        if kind in ("WFSTRINGCONTENTITEM", "WFDICTIONARYCONTENTITEM", "WFIMAGECONTENTITEM", "WFCONTENTITEM"):
            keys(row, common | {"representationSource", "representations"}, "NATIVE_CONTENT_ITEM_SCHEMA")
            require(row["representationSource"] == "stored-representationsByType", "NATIVE_STORED_REPRESENTATIONS")
            reps = row["representations"]
            keys(reps, common | {"cardinality", "entries"}, "NATIVE_REPRESENTATIONS_SCHEMA")
            require(reps["kind"] == "NSDICTIONARY" and reps["present"] is True
                    and type(reps["nativeClass"]) is str and reps["nativeClass"]
                    and type(reps["entries"]) is list and type(reps["cardinality"]) is int
                    and 0 < reps["cardinality"] == len(reps["entries"]) <= 64, "NATIVE_REPRESENTATIONS")
            candidates: list[NativeValue] = []
            names: set[str] = set()
            for entry in reps["entries"]:
                keys(entry, {"key", "value"}, "NATIVE_REPRESENTATION_ENTRY")
                descriptor = entry["key"]
                keys(descriptor, common | {"declaredClassName"}, "NATIVE_REPRESENTATION_TYPE_SCHEMA")
                require(descriptor["kind"] == "WFOBJECTTYPE" and descriptor["present"] is True
                        and type(descriptor["nativeClass"]) is str and descriptor["nativeClass"],
                        "NATIVE_REPRESENTATION_TYPE")
                class_name = visit(descriptor["declaredClassName"], depth + 1)
                require(class_name.kind == "Text" and class_name.value and class_name.value not in names,
                        "NATIVE_REPRESENTATION_TYPE_NAME")
                names.add(class_name.value)
                candidate = visit(entry["value"], depth + 1)
                # A descriptor alone is not a value: require its actual stored object.
                require(entry["value"].get("kind") == "WFOBJECTREPRESENTATION",
                        "NATIVE_NONOBJECT_REPRESENTATION")
                candidates.append(candidate)
            expected_kind = {"WFSTRINGCONTENTITEM": "Text", "WFDICTIONARYCONTENTITEM": "Map",
                             "WFIMAGECONTENTITEM": "Image"}.get(kind)
            first = candidates[0]
            require(expected_kind is None or first.kind == expected_kind, "NATIVE_ITEM_KIND")
            require(all(exact(item.semantic(), first.semantic()) for item in candidates),
                    "NATIVE_AMBIGUOUS_STORED_REPRESENTATIONS")
            return NativeValue(first.kind, first.value, native_class)
        raise FixtureRejected("NATIVE_UNOBSERVED_KIND")

    return visit(value, 0)


def validate_callback(events: Any, *, nonce: str, fixture_id: str, name: str,
                      expected_utf8: bytes | None = None) -> dict[str, Any]:
    """Require a single original x-callback; text digest never proves native type."""
    require(type(events) is list and len(events) <= 10000
            and all(type(row) is dict for row in events), "CALLBACK_ARRAY")
    matches = [row for row in events if row.get("runId") == nonce]
    require(len(matches) == 1, "EXACTLY_ONE_CALLBACK")
    event = matches[0]
    require(NONCE.fullmatch(nonce) is not None and nonce != "0" * 32
            and event.get("receiverSelfTest") is False
            and event.get("eventSource") == "shortcuts-x-callback"
            and event.get("status") == "SUCCESS" and event.get("fixtureId") == fixture_id
            and event.get("expectedShortcutName") == name, "ACTUAL_CALLBACK_IDENTITY")
    if expected_utf8 is not None:
        require(type(expected_utf8) is bytes, "EXPECTED_UTF8_TYPE")
        shape = event.get("resultShape")
        require(type(shape) is dict and type(shape.get("utf8ByteCount")) is int
                and shape["utf8ByteCount"] == len(expected_utf8)
                and shape.get("utf8SHA256") == sha(expected_utf8), "CALLBACK_RAW_TEXT")
    return event


def validate_reset(requested: bytes, observed: bytes, nonce: str) -> None:
    require(type(requested) is bytes and type(observed) is bytes
            and NONCE.fullmatch(nonce) is not None and nonce != "0" * 32,
            "RESET_CONTEXT")
    require(requested.startswith(("CHERRI-COHORT-RESET-" + nonce + "-").encode())
            and re.fullmatch(rb"CHERRI-COHORT-RESET-[0-9a-f]{32}-[0-9a-f]{32}", requested) is not None
            and requested == observed, "RESET_NOT_ACTUALLY_OBSERVED")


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
    bundle = {"ios-imported-workflow-engine/1": "org.cherrilang.qa.Receiver",
              "ios-shortcuts-x-callback/1": "com.apple.shortcuts"}.get(protocol)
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

def validate_action_values(raw: bytes, *, context: dict[str, Any],
                           action_points: dict[str, dict[str, Any]],
                           actions: list[dict[str, Any]]) -> dict[str, Any]:
    """Replay actual iOS frame and action events over the signed stored graph.

    The outer source/run/artifact intake authenticates the collector. These
    events must be emitted by actual native callbacks. A final result cannot
    manufacture child frames, prepared arguments, effects, or action counts.
    """
    require(type(raw) is bytes and 0 < len(raw) <= MAX_ORIGINAL and raw.endswith(b"\n"), "VALUE_STREAM")
    rows = [_json(line) for line in raw.splitlines()]
    require(2 <= len(rows) <= 100000, "VALUE_EVENT_COUNT")
    protocol = context.get("executionProtocol")
    require(protocol in ("ios-imported-workflow-engine/1", "ios-shortcuts-x-callback/1"),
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
    require(type(actions) is list and 0 < len(actions) <= 10000, "VALUE_ORIGINAL_ACTIONS")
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
                "input": native_value(detail["input"]).semantic(), "actions": [], "finished": False,
            }
            stack.append(frame_id)
        elif row["kind"] == "action-will-run":
            require(stack and stack[-1] == frame_id and frame_id not in active, "VALUE_ACTION_FRAME")
            keys(detail, {"invocationId", "index", "actualUUID", "identifier", "actualClass",
                          "input", "processedParameters"}, "VALUE_PREPARE_SCHEMA")
            invocation = identity(detail["invocationId"], "VALUE_INVOCATION_ID")
            require(invocation not in invocations and len(invocations) < 50000, "VALUE_INVOCATION_REPLAY")
            index, _ = action_identity(detail)
            parameters = native_value(detail["processedParameters"]).semantic()
            require(parameters["kind"] == "Map", "ACTUAL_PROCESSED_PARAMETERS_MAP")
            invocations[invocation] = {
                "invocationId": invocation, "frameId": frame_id, "index": index,
                "identifier": detail["identifier"], "actualUUID": detail["actualUUID"],
                "actualClass": detail["actualClass"], "prepareSequence": sequence,
                "prepareUptime": row["uptime"], "input": native_value(detail["input"]).semantic(),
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
                "inputAtCompletion": native_value(detail["inputAtCompletion"]).semantic(),
                "output": native_value(detail["output"]).semantic(),
                "pendingInputAtCompletion": native_value(detail["controllerPendingInput"]).semantic(),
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
                "output": native_value(detail["output"]).semantic(),
                "actionOutputsAtFinish": native_value(detail["actionOutputsAtFinish"]).semantic(),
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
