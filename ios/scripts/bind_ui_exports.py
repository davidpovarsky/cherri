"""Read a pinned xcresult export into a review index; never grant acceptance.

No commands, simulator calls, mutable state, or release-contract changes occur.
The caller retains ownership of source/run binding and visual acceptance.
"""
import hashlib
import json
import math
import re
import stat
from pathlib import Path


class BindingError(ValueError):
    pass


def require(value, reason):
    if not value:
        raise BindingError(reason)


def unique(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, "DUPLICATE_JSON_KEY")
        result[key] = value
    return result


def decode(raw):
    def reject_constant(_):
        raise BindingError("NONFINITE_JSON")
    return json.loads(raw, object_pairs_hook=unique, parse_constant=reject_constant)


def bound_file(root, relative, pins):
    require(isinstance(relative, str) and relative, "RELATIVE_FILE_REQUIRED")
    name = Path(relative)
    require(not name.is_absolute() and ".." not in name.parts, "FILE_OUTSIDE_ROOT")
    require(name.name and str(name) == relative, "CANONICAL_FILE_REQUIRED")
    path = root / name
    cursor = path
    while cursor != root:
        require(not cursor.is_symlink(), "SYMLINK_NOT_AN_ORIGINAL")
        cursor = cursor.parent
    require(path.resolve().is_relative_to(root), "FILE_OUTSIDE_ROOT")
    pin = pins.get(relative)
    require(isinstance(pin, dict) and isinstance(pin.get("sha256"), str)
            and re.fullmatch(r"[a-f0-9]{64}", pin["sha256"])
            and type(pin.get("bytes")) is int and 0 <= pin["bytes"] <= 64 * 1024**2,
            "ORIGINAL_CUSTODY_PIN_REQUIRED")
    before = path.stat()
    require(stat.S_ISREG(before.st_mode) and before.st_size == pin["bytes"], "ORIGINAL_FILE_SIZE")
    raw = path.read_bytes()
    after = path.stat()
    require((before.st_dev, before.st_ino, before.st_size, before.st_mtime_ns)
            == (after.st_dev, after.st_ino, after.st_size, after.st_mtime_ns), "FILE_CHANGED_DURING_READ")
    require(hashlib.sha256(raw).hexdigest() == pin["sha256"], "ORIGINAL_FILE_HASH")
    return raw, {"path": str(path), "sha256": pin["sha256"], "bytes": len(raw)}


def cases_from_nodes(nodes):
    require(type(nodes) is list, "TEST_NODES_REQUIRED")
    result = {}
    def visit(node):
        require(type(node) is dict, "TEST_NODE_SHAPE")
        if node.get("nodeType") == "Test Case":
            url, identifier = node.get("nodeIdentifierURL"), node.get("nodeIdentifier")
            require(isinstance(url, str) and url.startswith("test://com.apple.xcode/")
                    and isinstance(identifier, str) and identifier.endswith("()"), "EXACT_CASE_ID_REQUIRED")
            require(url not in result, "DUPLICATE_CASE_URL")
            parts = url.split("/")
            require(len(parts) >= 7 and "/".join(parts[-2:]) + "()" == identifier,
                    "CASE_URL_IDENTIFIER_MISMATCH")
            require(node.get("result") in ("Passed", "Failed", "Skipped", "Expected Failure"),
                    "OBSERVED_TERMINAL_REQUIRED")
            result[url] = {"testIdentifier": identifier, "testIdentifierURL": url,
                           "method": "/".join(parts[-3:]), "observedResult": node["result"]}
        children = node.get("children", [])
        require(type(children) is list, "TEST_CHILDREN_SHAPE")
        for child in children:
            visit(child)
    for node in nodes:
        visit(node)
    return result


def observed_workspace(raw):
    text = raw.decode("utf-8")
    labels = re.findall(r"identifier: 'workspaceDisplayModeMenu', label: '([^']*)'", text)
    languages = {"Workspace View": "en", "תצוגת העורך": "he"}
    observed = {languages[label] for label in labels if label in languages}
    require(len(observed) <= 1, "AMBIGUOUS_WORKSPACE_LANGUAGE")
    require(not labels or all(label in languages for label in labels), "UNKNOWN_WORKSPACE_LABEL")
    return {"workspaceLabels": labels, "workspaceLanguage": next(iter(observed), None),
            "editorAXPresent": "identifier: 'cherriCodeEditor'" in text,
            "screenshotVisuallyReviewed": False}


def bind_exports(root, *, tests, summary, manifest, pins, source, custody_sha256):
    """Return observations from original pinned bytes; all acceptance stays null."""
    root = Path(root).resolve()
    require(root.is_dir() and re.fullmatch(r"[a-f0-9]{40}", source)
            and re.fullmatch(r"[a-f0-9]{64}", custody_sha256), "EXPLICIT_SOURCE_CUSTODY_REQUIRED")
    loaded, refs = {}, {}
    for kind, name in (("tests", tests), ("summary", summary), ("manifest", manifest)):
        raw, refs[kind] = bound_file(root, name, pins)
        loaded[kind] = decode(raw)
    tree, summary_data, rows = loaded["tests"], loaded["summary"], loaded["manifest"]
    require(type(tree) is dict and type(summary_data) is dict and type(rows) is list, "EXPORT_SHAPES")
    cases = cases_from_nodes(tree.get("testNodes"))
    devices = tree.get("devices")
    require(type(devices) is list and devices, "ACTUAL_DEVICE_EXPORT_REQUIRED")
    by_device = {}
    for device in devices:
        require(type(device) is dict and isinstance(device.get("deviceId"), str)
                and device["deviceId"] not in by_device, "UNIQUE_EXPORTED_DEVICE")
        by_device[device["deviceId"]] = device
    configs = set()
    for config in tree.get("testPlanConfigurations", []):
        name = config.get("configurationName") if isinstance(config, dict) else None
        require(isinstance(name, str) and name and name not in configs, "UNIQUE_EXPORTED_CONFIGURATION")
        configs.add(name)
    require(configs, "ACTUAL_CONFIGURATION_REQUIRED")
    summary_devices = summary_data.get("devicesAndConfigurations")
    require(type(summary_devices) is list and summary_devices, "SUMMARY_DEVICE_CONFIGURATION_REQUIRED")
    summary_pairs = set()
    for row in summary_devices:
        device, config = row.get("device", {}), row.get("testPlanConfiguration", {})
        require(device.get("deviceId") in by_device
                and device == by_device[device["deviceId"]], "SUMMARY_TEST_DEVICE_MISMATCH")
        require(config.get("configurationName") in configs, "SUMMARY_CONFIGURATION_MISMATCH")
        pair = (device["deviceId"], config["configurationName"])
        require(pair not in summary_pairs, "DUPLICATE_SUMMARY_PAIR")
        summary_pairs.add(pair)
    indexed, used_cases, used_files = [], set(), {tests, summary, manifest}
    attachment_dir = Path(manifest).parent
    for row in rows:
        require(type(row) is dict, "MANIFEST_ROW_SHAPE")
        url = row.get("testIdentifierURL")
        require(url in cases and row.get("testIdentifier") == cases[url]["testIdentifier"],
                "MANIFEST_CASE_NOT_IN_ACTUAL_TREE")
        require(url not in used_cases, "DUPLICATE_MANIFEST_CASE")
        used_cases.add(url)
        case = dict(cases[url])
        case["observations"] = []
        attachments = row.get("attachments")
        require(type(attachments) is list, "ATTACHMENTS_SHAPE")
        groups = {}
        for item in attachments:
            require(type(item) is dict, "ATTACHMENT_SHAPE")
            name = item.get("exportedFileName")
            require(isinstance(name, str) and Path(name).name == name and name not in ("", ".", ".."),
                    "EXPORTED_BASENAME_REQUIRED")
            relative = str(attachment_dir / name)
            require(relative not in used_files, "ATTACHMENT_REUSED_ACROSS_CASES")
            used_files.add(relative)
            device, config = item.get("deviceId"), item.get("configurationName")
            require((device, config) in summary_pairs and item.get("deviceName") == by_device[device]["deviceName"],
                    "ATTACHMENT_DEVICE_CONFIGURATION_MISMATCH")
            stamp = item.get("timestamp")
            require(type(stamp) in (int, float) and math.isfinite(stamp)
                    and summary_data["startTime"] <= stamp <= summary_data["finishTime"], "ATTACHMENT_TIME_OUTSIDE_RUN")
            require(type(item.get("isAssociatedWithFailure")) is bool, "FAILURE_ASSOCIATION_REQUIRED")
            raw, ref = bound_file(root, relative, pins)
            title = item.get("suggestedHumanReadableName")
            require(isinstance(title, str), "ATTACHMENT_TITLE_REQUIRED")
            match = re.fullmatch(r"(.*)_([0-9]+)_[0-9A-Fa-f-]{36}\.(png|txt|json)", title)
            observation = {"file": ref, "title": title, "observedAtEpoch": stamp,
                           "deviceID": device, "configurationName": config,
                           "isAssociatedWithFailure": item["isAssociatedWithFailure"]}
            if match:
                stage, index, kind = match.groups()
                # Some current tests add the attachment role to the common stage title.
                if kind == "txt":
                    stage = stage.removesuffix(" accessibility").removesuffix(" hierarchy")
                elif kind == "png":
                    stage = stage.removesuffix(" screenshot")
                key = (stage, index, device, config)
                group = groups.setdefault(key, {"stage": stage, "attachmentIndex": index,
                                               "deviceID": device, "configurationName": config})
                require(kind not in group, "AMBIGUOUS_STAGE_ATTACHMENT")
                if kind == "png":
                    require(raw.startswith(b"\x89PNG\r\n\x1a\n") and len(raw) > 1024, "ACTUAL_PNG_REQUIRED")
                if kind == "txt":
                    observation["AX"] = observed_workspace(raw)
                group[kind] = observation
            else:
                case["observations"].append(observation)
        case["stageGroups"] = list(groups.values())
        indexed.append(case)
    return {"schema": "cherri-ui-export-binding-review/1", "kind": "pinned-observation-index-only",
            "callerSourceBinding": {"source": source, "custodySHA256": custody_sha256},
            "inputs": refs, "devices": devices, "cases": indexed,
            "nativeTestsExecuted": 0, "sourceAcceptance": None, "cellAcceptance": None,
            "environmentReceipt": None, "rootVisualReview": None,
            "limitations": ["No native run is performed or reclassified.",
                            "Attachment grouping is for review, not visual equivalence.",
                            "Workspace labels are AX observations, not screenshot or appearance acceptance.",
                            "Source/run admission and final acceptance remain with the original controllers and root."]}
