#!/usr/bin/env python3
"""Read-only simulator library identity for an explicitly bound engineering import.

A successful UI query is not proof that a new signed workflow was imported. This
module records the complete exact-name SQLite result before and after the native
import, and compares the new stored action tree with the original unsigned bytes.
It never writes the source database, deletes a record, or launches a shortcut.
"""
import argparse
import base64
import binascii
import datetime
import hashlib
import json
import math
import os
from pathlib import Path
import re
import sqlite3
import stat
import subprocess
import sys
import time
import uuid
import plistlib

SCHEMA = "cherri-simulator-library-identity/1"
SCHEMA_V2 = "cherri-simulator-library-identity/2"
CONTEXT_SCHEMA = "cherri-simulator-library-import-context/1"
CONTEXT_KEYS = {"schema", "runId", "runNonce", "deviceUdid", "phaseId", "expectedName",
                "compilerCommitSha", "builtHarnessCommitSha", "controllerCommitSha",
                "unsignedSHA256", "signedSHA256"}
COLUMNS = ("Z_PK", "ZNAME", "ZWORKFLOWID", "ZACTIONCOUNT", "ZACTIONS",
           "ZHIDDENFROMLIBRARYANDSYNC", "ZTOMBSTONED", "ZCREATIONDATE", "ZMODIFICATIONDATE")
QUERY = "SELECT " + ",".join(COLUMNS) + " FROM ZSHORTCUT WHERE ZNAME COLLATE BINARY = ? ORDER BY Z_PK LIMIT 33"
MAX_FILE = 4 * 1024 * 1024
MAX_ROWS = 32
MAX_NODES = 100000
READ_SECONDS = 8


def require(condition, code):
    if not condition:
        raise ValueError(code)


def sha(value):
    return hashlib.sha256(value).hexdigest()


def now():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()


def strict_json(raw):
    def object_pairs(pairs):
        result = {}
        for key, value in pairs:
            require(key not in result, "DUPLICATE_JSON_KEY")
            result[key] = value
        return result
    return json.loads(raw.decode("utf-8"), object_pairs_hook=object_pairs,
                      parse_constant=lambda value: (_ for _ in ()).throw(ValueError("NONFINITE_JSON")))


def canonical(value):
    return json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":"), allow_nan=False).encode("utf-8")


def read(path, limit=MAX_FILE):
    path = Path(path)
    require(path.is_absolute(), "ABSOLUTE_PATH_REQUIRED")
    info = path.lstat()
    require(stat.S_ISREG(info.st_mode) and info.st_size <= limit, "REGULAR_BOUNDED_INPUT_REQUIRED")
    with path.open("rb") as stream:
        value = stream.read(limit + 1)
    require(len(value) <= limit and len(value) == info.st_size, "INPUT_SIZE_CHANGED")
    return value


def context(value):
    require(isinstance(value, dict) and set(value) in (CONTEXT_KEYS, CONTEXT_KEYS | {NATIVE_PROBE_CONTEXT_KEY}) and
            value["schema"] == CONTEXT_SCHEMA, "CONTEXT_FIELDS")
    for key in ("runId", "runNonce", "phaseId"):
        require(isinstance(value[key], str) and re.fullmatch(r"[A-Za-z0-9_-]{1,128}", value[key]) is not None,
                "CONTEXT_RUN_IDENTITY")
    require(isinstance(value["expectedName"], str) and 0 < len(value["expectedName"].encode("utf-8")) <= 4096
            and "\0" not in value["expectedName"], "CONTEXT_NAME")
    require(isinstance(value["deviceUdid"], str) and
            str(uuid.UUID(value["deviceUdid"])).upper() == value["deviceUdid"], "CONTEXT_DEVICE")
    for key in ("compilerCommitSha", "builtHarnessCommitSha", "controllerCommitSha"):
        require(isinstance(value[key], str) and re.fullmatch(r"[0-9a-f]{40}", value[key]) is not None,
                "CONTEXT_SOURCE")
    for key in ("unsignedSHA256", "signedSHA256"):
        require(isinstance(value[key], str) and re.fullmatch(r"[0-9a-f]{64}", value[key]) is not None,
                "CONTEXT_ARTIFACT")
    if NATIVE_PROBE_CONTEXT_KEY in value:
        require(type(value[NATIVE_PROBE_CONTEXT_KEY]) is str
                and re.fullmatch(r"[0-9a-f]{64}", value[NATIVE_PROBE_CONTEXT_KEY]) is not None,
                "CONTEXT_NATIVE_PROBE")
    return value


def database_path(device_data_path, device_udid):
    data = Path(device_data_path)
    require(data.is_absolute() and ".." not in data.parts and data.name == "data"
            and data.parent.name == device_udid and data.parent.parent.name == "Devices"
            and data.parent.parent.parent.name == "CoreSimulator", "DEVICE_DATA_PATH")
    target = data / "Library/Shortcuts/Shortcuts.sqlite"
    for component in (target, *target.parents):
        info = component.lstat()
        require(not stat.S_ISLNK(info.st_mode), "DATABASE_PATH_SYMLINK")
        require(stat.S_ISREG(info.st_mode) if component == target else stat.S_ISDIR(info.st_mode),
                "DATABASE_PATH_KIND")
    return target


def typed_tree(value):
    # A typed tree encoding, not plist writer interning: plistlib can merge
    # 0.0 and -0.0 while serializing one container. Float hex keeps their exact
    # finite binary values; explicit tags retain Bool/Integer/UID distinctions.
    count = [0]
    def encode(item, depth):
        count[0] += 1
        require(count[0] <= MAX_NODES and depth <= 64, "ACTION_TREE_BOUNDS")
        if type(item) is dict:
            require(all(type(key) is str for key in item), "ACTION_DICTIONARY_KEYS")
            return ["dictionary", [[key, encode(item[key], depth + 1)] for key in sorted(item)]]
        if type(item) is list:
            return ["array", [encode(child, depth + 1) for child in item]]
        if type(item) is bool:
            return ["boolean", item]
        if type(item) is int:
            require(-(1 << 63) <= item < (1 << 64), "ACTION_INTEGER_BOUNDS")
            return ["integer", str(item)]
        if type(item) in (str, bytes):
            require(len(item.encode("utf-8") if type(item) is str else item) <= MAX_FILE,
                    "ACTION_VALUE_BOUNDS")
            return ["string", item] if type(item) is str else ["data", base64.b64encode(item).decode("ascii")]
        if type(item) is float:
            require(math.isfinite(item), "ACTION_NONFINITE")
            return ["real", item.hex()]
        if type(item) is datetime.datetime:
            return ["date", item.isoformat(timespec="microseconds")]
        if type(item) is plistlib.UID:
            return ["uid", str(item.data)]
        raise ValueError("ACTION_VALUE_KIND")
    return canonical(["cherri-typed-plist-tree/1", encode(value, 0)])


EMPTY_TARGET_CASES = frozenset(("M02/exact_native/actions_0", "M02/migration/source_0"))
EMPTY_TARGET_POLICY_KEYS = frozenset(("schema", "caseId", "role", "targetName",
                                     "unsignedSHA256", "packetSHA256"))


def empty_target_policy(value, *, expected_name=None, unsigned_sha256=None):
    """Only independently selected original empty M02 target graphs opt in."""
    if value is None:
        return False
    require(type(value) is dict and set(value) == EMPTY_TARGET_POLICY_KEYS and
            value["schema"] == "cherri-native-empty-target-policy/1" and
            value["caseId"] in EMPTY_TARGET_CASES and value["role"] == "target",
            "EXACT_EMPTY_TARGET_POLICY")
    require(type(value["targetName"]) is str and 0 < len(value["targetName"].encode()) <= 4096
            and "\0" not in value["targetName"], "EMPTY_TARGET_NAME")
    suffix = sha(value["caseId"].split("/", 1)[1].encode())[:16]
    match = re.fullmatch("CherriD53_M02_" + suffix + r"_([0-9a-f]{32})", value["targetName"])
    require(match is not None and match.group(1) != "0"*32, "EMPTY_TARGET_CANONICAL_FRESH_NAME")
    for key in ("unsignedSHA256", "packetSHA256"):
        require(type(value[key]) is str and re.fullmatch(r"[0-9a-f]{64}", value[key]) is not None,
                "EMPTY_TARGET_SOURCE_PIN")
    if expected_name is not None:
        require(value["targetName"] == expected_name, "EMPTY_TARGET_EXPECTED_NAME")
    if unsigned_sha256 is not None:
        require(value["unsignedSHA256"] == unsigned_sha256, "EMPTY_TARGET_UNSIGNED_PIN")
    return True


def action_input(raw, *, empty_target=None):
    value = plistlib.loads(raw)
    empty = empty_target_policy(empty_target, unsigned_sha256=sha(raw))
    require(type(value) is dict and type(value.get("WFWorkflowActions")) is list
            and 0 <= len(value["WFWorkflowActions"]) <= 5000
            and (len(value["WFWorkflowActions"]) == 0) is empty, "UNSIGNED_ACTIONS")
    if empty:
        require(value.get("WFWorkflowName") == empty_target["targetName"], "EMPTY_TARGET_UNSIGNED_NAME")
    actions = value["WFWorkflowActions"]
    return actions, sha(typed_tree(actions))


def apple_date(value):
    require(type(value) in (float, int) and math.isfinite(value), "LIBRARY_DATE")
    return (datetime.datetime(2001, 1, 1, tzinfo=datetime.timezone.utc) +
            datetime.timedelta(seconds=value)).isoformat()


def instant(value):
    require(isinstance(value, str), "TIMESTAMP_KIND")
    parsed = datetime.datetime.fromisoformat(value.replace("Z", "+00:00"))
    require(parsed.tzinfo is not None, "TIMESTAMP_ZONE")
    return parsed.astimezone(datetime.timezone.utc)



NATIVE_PROBE_CONTEXT_KEY = "nativeProbeConfigSHA256"
NATIVE_PROBE_CONFIG_SCHEMA = "cherri-native-action-model-probe-config/1"
NATIVE_PROBE_CONFIG_SCHEMA_V2 = "cherri-native-action-model-probe-config/2"
NATIVE_PROBE_RESOURCE_PROFILE_V2 = {
    "schema": "cherri-actionkit-initialization-budget/1",
    "nativeProbeSeconds": 12, "observationSeconds": 16,
}
NATIVE_PROBE_CONFIG_KEYS = {"schema", "executablePath", "executableSHA256", "sourcePath",
                            "sourceSHA256", "sourceCommitSha", "buildReceiptPath", "buildReceiptSHA256"}
NATIVE_PROBE_CONFIG_KEYS_V2 = NATIVE_PROBE_CONFIG_KEYS | {"modelSchema", "resourceProfile"}
NATIVE_PROBE_BUILD_SCHEMA = "cherri-native-action-model-probe-build/1"
NATIVE_PROBE_BUILD_KEYS = {"schema", "sourceCommitSha", "sourceSHA256", "executableSHA256",
                           "platform", "argv", "sdkPath", "exitCode"}
NATIVE_MODEL_SCHEMA = "cherri-native-action-model/1"
NATIVE_MODEL_SCHEMA_V2 = "cherri-native-action-model/2"
NATIVE_NOTHING_REPRESENTATION_RULE = "wf-nothing-absent-parameters-to-empty/1"
NATIVE_MODEL_KEYS = {"schema", "actionsBlobSHA256", "unsignedSHA256", "nativeDecodedActionCount",
                     "nativeActions", "nativeSerializedActionsEqualStored", "nativeFileActionCount",
                     "nativeRecordPayloadCount", "nativeSerializedActionsPlistBase64",
                     "nativeRecordActionsPlistBase64", "deviceUdid", "operatingSystemVersion"}
NATIVE_MODEL_KEYS_V2 = NATIVE_MODEL_KEYS | {"nativeRecordActionsEqualStored", "representationDifferences"}
NATIVE_EVIDENCE_SCHEMA = "cherri-native-action-model-evidence/1"
NATIVE_EVIDENCE_SCHEMA_V2 = "cherri-native-action-model-evidence/2"
NATIVE_EVIDENCE_KEYS = {"schema", "context", "rowId", "workflowUUID", "actionsBlobSHA256",
                        "actionsBlobBytes", "actionsTypedSHA256", "configOriginal",
                        "buildReceiptOriginal", "configSHA256", "argv", "startedUTC", "completedUTC",
                        "exitCode", "timedOut", "parentReaped", "stdout", "stderr", "stdoutSHA256",
                        "stderrSHA256", "stdoutFile", "stderrFile", "actionsFile", "unsignedFile"}
NATIVE_EVIDENCE_KEYS_V2 = NATIVE_EVIDENCE_KEYS | {
    "actionsPlistBase64", "probeTimeoutSeconds", "probeElapsedSeconds",
}
NATIVE_PROBE_SECONDS = 6
NATIVE_PROBE_MAX_OUTPUT = 16 * 1024 * 1024


def native_probe_configuration(config_raw, build_raw):
    config = strict_json(config_raw)
    version2 = type(config) is dict and config.get("schema") == NATIVE_PROBE_CONFIG_SCHEMA_V2
    require(type(config) is dict
            and ((set(config) == NATIVE_PROBE_CONFIG_KEYS and config["schema"] == NATIVE_PROBE_CONFIG_SCHEMA)
                 or (set(config) == NATIVE_PROBE_CONFIG_KEYS_V2 and version2)), "NATIVE_PROBE_CONFIG_FIELDS")
    if version2:
        require(config["modelSchema"] == NATIVE_MODEL_SCHEMA_V2, "NATIVE_PROBE_CONFIG_MODEL")
        require(canonical(config["resourceProfile"]) == canonical(NATIVE_PROBE_RESOURCE_PROFILE_V2),
                "NATIVE_PROBE_RESOURCE_PROFILE")
    for field in ("executablePath", "sourcePath", "buildReceiptPath"):
        value = config[field]
        require(type(value) is str and 0 < len(value) <= 4096 and "\0" not in value
                and Path(value).is_absolute() and ".." not in Path(value).parts, "NATIVE_PROBE_CONFIG_PATH")
    for field in ("executableSHA256", "sourceSHA256", "buildReceiptSHA256"):
        require(type(config[field]) is str and re.fullmatch(r"[0-9a-f]{64}", config[field]) is not None,
                "NATIVE_PROBE_CONFIG_HASH")
    require(type(config["sourceCommitSha"]) is str
            and re.fullmatch(r"[0-9a-f]{40}", config["sourceCommitSha"]) is not None,
            "NATIVE_PROBE_CONFIG_SOURCE")
    require(sha(build_raw) == config["buildReceiptSHA256"], "NATIVE_PROBE_BUILD_HASH")
    build = strict_json(build_raw)
    require(type(build) is dict and set(build) == NATIVE_PROBE_BUILD_KEYS
            and build["schema"] == NATIVE_PROBE_BUILD_SCHEMA, "NATIVE_PROBE_BUILD_FIELDS")
    require(build["platform"] == "darwin" and type(build["exitCode"]) is int and build["exitCode"] == 0,
            "NATIVE_PROBE_BUILD_PROCESS")
    require(all(build[field] == config[field] for field in
                ("sourceCommitSha", "sourceSHA256", "executableSHA256")), "NATIVE_PROBE_BUILD_IDENTITY")
    argv = build["argv"]
    require(type(argv) is list and 1 <= len(argv) <= 128
            and all(type(part) is str and 0 < len(part) <= 4096 and "\0" not in part for part in argv),
            "NATIVE_PROBE_BUILD_ARGV")
    require(type(build["sdkPath"]) is str and Path(build["sdkPath"]).is_absolute()
            and config["sourcePath"] in argv and "-o" in argv and "-isysroot" in argv,
            "NATIVE_PROBE_BUILD_INPUTS")
    require(argv.index("-o") + 1 < len(argv) and argv[argv.index("-o") + 1] == config["executablePath"]
            and argv.index("-isysroot") + 1 < len(argv)
            and argv[argv.index("-isysroot") + 1] == build["sdkPath"], "NATIVE_PROBE_BUILD_OUTPUTS")
    return config


def native_probe_limits(config):
    """The configuration is validated before selecting this fixed profile."""
    if config["schema"] == NATIVE_PROBE_CONFIG_SCHEMA:
        return NATIVE_MODEL_SCHEMA, NATIVE_PROBE_SECONDS, READ_SECONDS
    require(config["schema"] == NATIVE_PROBE_CONFIG_SCHEMA_V2, "NATIVE_PROBE_CONFIG_FIELDS")
    return config["modelSchema"], config["resourceProfile"]["nativeProbeSeconds"], config["resourceProfile"]["observationSeconds"]


def native_observation_resources(value, expected):
    if value["schema"] == SCHEMA:
        require("nativeModelResources" not in value, "LIBRARY_RESOURCE_PROFILE")
        return NATIVE_MODEL_SCHEMA
    resources = value.get("nativeModelResources")
    require(type(resources) is dict and set(resources) == {
        "schema", "configOriginal", "buildReceiptOriginal", "observationSeconds", "elapsedSeconds",
    } and resources["schema"] == "cherri-native-model-observation-budget/1",
        "LIBRARY_RESOURCE_PROFILE")
    require(type(resources["configOriginal"]) is str and type(resources["buildReceiptOriginal"]) is str,
            "LIBRARY_RESOURCE_PROFILE")
    config_raw, build_raw = resources["configOriginal"].encode("utf-8"), resources["buildReceiptOriginal"].encode("utf-8")
    require(len(config_raw) <= 65536 and len(build_raw) <= 65536
            and sha(config_raw) == expected.get(NATIVE_PROBE_CONTEXT_KEY), "LIBRARY_RESOURCE_CONTEXT")
    config = native_probe_configuration(config_raw, build_raw)
    require(config["schema"] == NATIVE_PROBE_CONFIG_SCHEMA_V2, "LIBRARY_RESOURCE_PROFILE")
    model, _, allowance = native_probe_limits(config)
    require(type(resources["observationSeconds"]) is int and resources["observationSeconds"] == allowance
            and type(resources["elapsedSeconds"]) in (int, float) and math.isfinite(resources["elapsedSeconds"])
            and 0 <= resources["elapsedSeconds"] <= allowance, "LIBRARY_OBSERVATION_DEADLINE")
    require(type(value.get("readSeconds")) in (int, float) and math.isfinite(value["readSeconds"])
            and 0 <= value["readSeconds"] <= allowance
            and 0 <= (instant(value["readCompletedUTC"]) - instant(value["readStartedUTC"])).total_seconds() <= allowance,
            "LIBRARY_OBSERVATION_DEADLINE")
    return model


def native_action_identifiers(actions):
    require(type(actions) is list and 0 < len(actions) <= 5000
            and all(type(action) is dict and type(action.get("WFWorkflowActionIdentifier")) is str
                    and 0 < len(action["WFWorkflowActionIdentifier"].encode("utf-8")) <= 4096
                    for action in actions), "NATIVE_MODEL_ACTION_SHAPE")
    return [action["WFWorkflowActionIdentifier"] for action in actions]


def native_model_plist_bytes(text):
    require(type(text) is str and 0 < len(text) <= ((MAX_FILE + 2) // 3) * 4, "NATIVE_MODEL_PLIST_BOUNDS")
    try:
        data = base64.b64decode(text, validate=True)
    except (ValueError, binascii.Error) as error:
        raise ValueError("NATIVE_MODEL_PLIST_BASE64") from error
    require(data.startswith(b"bplist00") and len(data) <= MAX_FILE, "NATIVE_MODEL_BINARY_PLIST")
    return data


def native_representation_differences(original, native, actions, surface):
    """One witnessed, versioned representation rule; retain every raw difference."""
    differences = []
    for index, (stored, serialized, action) in enumerate(zip(original, native, actions)):
        equal = typed_tree(stored) == typed_tree(serialized)
        if surface == "nativeSerializedActions":
            require(action["serializedEqualToStored"] is equal, "NATIVE_MODEL_RAW_ACTION_EQUALITY")
        if equal:
            continue
        # No parameters may be discarded from the original. The sole accepted
        # addition is an empty parameter dictionary emitted by WFNothingAction.
        require(action["class"] == "WFNothingAction"
                and stored["WFWorkflowActionIdentifier"] == "is.workflow.actions.nothing"
                and serialized["WFWorkflowActionIdentifier"] == "is.workflow.actions.nothing"
                and "WFWorkflowActionParameters" not in stored
                and type(serialized.get("WFWorkflowActionParameters")) is dict
                and not serialized["WFWorkflowActionParameters"]
                and typed_tree(stored) == typed_tree({
                    key: value for key, value in serialized.items() if key != "WFWorkflowActionParameters"
                }), "NATIVE_MODEL_TYPED_GRAPH")
        differences.append({"surface": surface, "index": index, "rule": NATIVE_NOTHING_REPRESENTATION_RULE})
    return differences


def validate_native_model_stdout(raw, row, expected, stored_actions=None):
    require(type(raw) is bytes and 0 < len(raw) <= NATIVE_PROBE_MAX_OUTPUT, "NATIVE_MODEL_OUTPUT_BOUNDS")
    result = strict_json(raw)
    version2 = type(result) is dict and result.get("schema") == NATIVE_MODEL_SCHEMA_V2
    require(type(result) is dict
            and ((set(result) == NATIVE_MODEL_KEYS and result["schema"] == NATIVE_MODEL_SCHEMA)
                 or (set(result) == NATIVE_MODEL_KEYS_V2 and version2)), "NATIVE_MODEL_FIELDS")
    require(result["deviceUdid"] == expected["deviceUdid"]
            and type(result["operatingSystemVersion"]) is str
            and 0 < len(result["operatingSystemVersion"]) <= 256, "NATIVE_MODEL_PLATFORM")
    require(result["actionsBlobSHA256"] == row["actionsBlobSHA256"]
            and result["unsignedSHA256"] == expected["unsignedSHA256"], "NATIVE_MODEL_INPUT_HASH")
    count = row["storedActionCount"]
    require(type(count) is int and 0 < count <= 5000 and row["expectedActionCount"] == count
            and all(type(result[field]) is int and result[field] == count for field in
                    ("nativeDecodedActionCount", "nativeFileActionCount", "nativeRecordPayloadCount")),
            "NATIVE_MODEL_COUNT")
    if not version2:
        require(result["nativeSerializedActionsEqualStored"] is True, "NATIVE_MODEL_SERIALIZATION")
    actions = result["nativeActions"]
    require(type(actions) is list and len(actions) == count
            and type(row.get("actionIdentifiers")) is list and len(row["actionIdentifiers"]) == count,
            "NATIVE_MODEL_ACTION_COUNT")
    for index, action in enumerate(actions):
        require(type(action) is dict and set(action) == {"class", "identifier", "serializedEqualToStored"},
                "NATIVE_MODEL_ACTION_FIELDS")
        require(type(action["class"]) is str
                and re.fullmatch(r"[A-Za-z_][A-Za-z0-9_.$]{0,255}", action["class"]) is not None
                and action["class"] not in ("WFAction", "WFMissingAction")
                and "missing" not in action["class"].lower(), "NATIVE_MODEL_MISSING_ACTION")
        require(action["identifier"] == row["actionIdentifiers"][index]
                and (type(action["serializedEqualToStored"]) is bool if version2
                     else action["serializedEqualToStored"] is True), "NATIVE_MODEL_ACTION_IDENTITY")
    surfaces = (("nativeSerializedActions", "nativeSerializedActionsPlistBase64",
                 "nativeSerializedActionsEqualStored"),
                ("nativeRecordActions", "nativeRecordActionsPlistBase64", "nativeRecordActionsEqualStored"))
    parsed_surfaces = []
    for surface, field, equality_field in surfaces:
        parsed = plistlib.loads(native_model_plist_bytes(result[field]))
        require(type(parsed) is list and len(parsed) == count
                and native_action_identifiers(parsed) == row["actionIdentifiers"], "NATIVE_MODEL_TYPED_GRAPH")
        if not version2:
            require(sha(typed_tree(parsed)) == row["actionsTypedSHA256"], "NATIVE_MODEL_TYPED_GRAPH")
        parsed_surfaces.append((surface, parsed, equality_field))
    if version2:
        require(type(stored_actions) is list and len(stored_actions) == count
                and sha(typed_tree(stored_actions)) == row["actionsTypedSHA256"]
                and native_action_identifiers(stored_actions) == row["actionIdentifiers"],
                "NATIVE_MODEL_STORED_GRAPH")
        differences = result["representationDifferences"]
        require(type(differences) is list and len(differences) <= 2 * count
                and all(type(item) is dict and set(item) == {"surface", "index", "rule"}
                        and item["surface"] in ("nativeSerializedActions", "nativeRecordActions")
                        and type(item["index"]) is int and 0 <= item["index"] < count
                        and item["rule"] == NATIVE_NOTHING_REPRESENTATION_RULE for item in differences),
                "NATIVE_MODEL_REPRESENTATION_INVENTORY")
        derived = []
        for surface, parsed, equality_field in sorted(parsed_surfaces, key=lambda item: item[0]):
            equal = typed_tree(stored_actions) == typed_tree(parsed)
            require(result[equality_field] is equal, "NATIVE_MODEL_RAW_EQUALITY")
            derived.extend(native_representation_differences(stored_actions, parsed, actions, surface))
        require(canonical(differences) == canonical(derived), "NATIVE_MODEL_REPRESENTATION_INVENTORY")
    return result


def validate_native_model_evidence(value, row, expected):
    version2 = type(value) is dict and value.get("schema") == NATIVE_EVIDENCE_SCHEMA_V2
    require(type(value) is dict
            and ((set(value) == NATIVE_EVIDENCE_KEYS and value["schema"] == NATIVE_EVIDENCE_SCHEMA)
                 or (set(value) == NATIVE_EVIDENCE_KEYS_V2 and version2))
            and value["context"] == expected, "NATIVE_MODEL_EVIDENCE_FIELDS")
    require(expected.get(NATIVE_PROBE_CONTEXT_KEY) == value["configSHA256"]
            and type(value["configOriginal"]) is str and type(value["buildReceiptOriginal"]) is str,
            "NATIVE_MODEL_EVIDENCE_CONFIG")
    config_raw, build_raw = value["configOriginal"].encode("utf-8"), value["buildReceiptOriginal"].encode("utf-8")
    require(len(config_raw) <= 65536 and len(build_raw) <= 65536
            and sha(config_raw) == value["configSHA256"], "NATIVE_MODEL_EVIDENCE_CONFIG_HASH")
    config = native_probe_configuration(config_raw, build_raw)
    model_schema, probe_limit, _ = native_probe_limits(config)
    require(version2 is (config["schema"] == NATIVE_PROBE_CONFIG_SCHEMA_V2), "NATIVE_MODEL_CONFIG_SCHEMA")
    for field in ("rowId", "workflowUUID", "actionsBlobSHA256", "actionsBlobBytes", "actionsTypedSHA256"):
        require(type(value[field]) is type(row[field]) and value[field] == row[field], "NATIVE_MODEL_EVIDENCE_ROW")
    require(type(value["exitCode"]) is int and value["exitCode"] == 0
            and value["timedOut"] is False and value["parentReaped"] is True, "NATIVE_MODEL_EVIDENCE_PROCESS")
    require(instant(value["startedUTC"]) <= instant(value["completedUTC"]), "NATIVE_MODEL_EVIDENCE_CLOCK")
    if version2:
        require(type(value["probeTimeoutSeconds"]) in (int, float)
                and math.isfinite(value["probeTimeoutSeconds"]) and 0 < value["probeTimeoutSeconds"] <= probe_limit
                and type(value["probeElapsedSeconds"]) in (int, float)
                and math.isfinite(value["probeElapsedSeconds"])
                and 0 <= value["probeElapsedSeconds"] <= value["probeTimeoutSeconds"]
                and (instant(value["completedUTC"]) - instant(value["startedUTC"])).total_seconds()
                    <= value["probeTimeoutSeconds"], "NATIVE_MODEL_EVIDENCE_DEADLINE")
    for field in ("stdout", "stderr"):
        require(type(value[field]) is str
                and len(value[field].encode("utf-8")) <= NATIVE_PROBE_MAX_OUTPUT
                and sha(value[field].encode("utf-8")) == value[field + "SHA256"], "NATIVE_MODEL_EVIDENCE_STREAM")
    for field, suffix in (("actionsFile", "-actions.original.plist"), ("stdoutFile", "-native-model.stdout.original"),
                          ("stderrFile", "-native-model.stderr.original")):
        path = value[field]
        require(type(path) is str and Path(path).is_absolute() and ".." not in Path(path).parts
                and Path(path).name == "record-" + str(row["rowId"]) + suffix, "NATIVE_MODEL_EVIDENCE_PATH")
    require(type(value["unsignedFile"]) is str and Path(value["unsignedFile"]).is_absolute()
            and ".." not in Path(value["unsignedFile"]).parts
            and Path(value["unsignedFile"]).name == "unsigned.original.shortcut", "NATIVE_MODEL_EVIDENCE_PATH")
    require(value["argv"] == ["/usr/bin/xcrun", "simctl", "spawn", expected["deviceUdid"],
                              config["executablePath"], value["actionsFile"], value["unsignedFile"],
                              expected["expectedName"]], "NATIVE_MODEL_EVIDENCE_ARGV")
    stored_actions = None
    if version2:
        stored_raw = native_model_plist_bytes(value["actionsPlistBase64"])
        require(len(stored_raw) == row["actionsBlobBytes"] and sha(stored_raw) == row["actionsBlobSHA256"],
                "NATIVE_MODEL_STORED_BLOB")
        stored_actions = plistlib.loads(stored_raw)
    result = validate_native_model_stdout(value["stdout"].encode("utf-8"), row, expected, stored_actions)
    require(result["schema"] == model_schema, "NATIVE_MODEL_EVIDENCE_SCHEMA")
    return result


class NativeActionModelProbe:
    """One pinned, read-only native model process; never runs a Shortcut."""

    def __init__(self, expected, config_path, output, unsigned_raw, original):
        self.expected, self.output, self.original = context(expected), Path(output), original
        self.invocations = 0
        require(sys.platform == "darwin", "NATIVE_PROBE_DARWIN_REQUIRED")
        self.config_path = Path(config_path)
        self.config_raw = self.pinned_read(self.config_path, 65536)
        require(sha(self.config_raw) == expected.get(NATIVE_PROBE_CONTEXT_KEY), "NATIVE_PROBE_CONTEXT_HASH")
        provisional = strict_json(self.config_raw)
        require(type(provisional) is dict
                and set(provisional) in (NATIVE_PROBE_CONFIG_KEYS, NATIVE_PROBE_CONFIG_KEYS_V2),
                "NATIVE_PROBE_CONFIG_FIELDS")
        self.build_raw = self.pinned_read(provisional["buildReceiptPath"], 65536)
        self.config = native_probe_configuration(self.config_raw, self.build_raw)
        self.model_schema, self.probe_seconds, self.observation_seconds = native_probe_limits(self.config)
        self.source_raw = self.pinned_read(self.config["sourcePath"])
        self.executable_raw = self.pinned_read(self.config["executablePath"])
        require(sha(self.source_raw) == self.config["sourceSHA256"]
                and sha(self.executable_raw) == self.config["executableSHA256"], "NATIVE_PROBE_FILE_HASH")
        require(self.executable_raw[:8] == bytes.fromhex("cffaedfe0c000001")
                and os.access(self.config["executablePath"], os.X_OK), "NATIVE_PROBE_ARM64_EXECUTABLE")
        self.unsigned_raw = unsigned_raw
        require(sha(unsigned_raw) == expected["unsignedSHA256"], "NATIVE_PROBE_UNSIGNED_HASH")
        self.unsigned_path = self.output / original("unsigned.original.shortcut", unsigned_raw)
        original("native-probe-config.original.json", self.config_raw)
        original("native-probe-build.original.json", self.build_raw)
        original("native-probe-source.original.m", self.source_raw)

    @staticmethod
    def pinned_read(path, limit=MAX_FILE):
        path = Path(path)
        require(path.is_absolute() and ".." not in path.parts, "NATIVE_PROBE_ABSOLUTE_PATH")
        for component in (path, *path.parents):
            info = component.lstat()
            require(not stat.S_ISLNK(info.st_mode), "NATIVE_PROBE_PATH_SYMLINK")
        return read(path, limit)

    def verify(self, row, blob, actions, seconds):
        require(type(seconds) in (int, float) and math.isfinite(seconds) and seconds > 0, "LIBRARY_READ_DEADLINE")
        actions_path = self.output / row["actionsOriginalFile"]
        require(read(actions_path) == blob and read(self.unsigned_path) == self.unsigned_raw,
                "NATIVE_PROBE_COPIED_INPUT")
        argv = ["/usr/bin/xcrun", "simctl", "spawn", self.expected["deviceUdid"],
                self.config["executablePath"], str(actions_path), str(self.unsigned_path), self.expected["expectedName"]]
        prefix = "record-" + str(row["rowId"])
        stdout_path = self.output / (prefix + "-native-model.stdout.original")
        stderr_path = self.output / (prefix + "-native-model.stderr.original")
        timeout_seconds = min(self.probe_seconds, seconds)
        process = {"schema": "cherri-native-action-model-process/1", "argv": argv, "startedUTC": now(),
                   "exitCode": None, "timedOut": False, "parentReaped": False,
                   "timeoutSeconds": timeout_seconds, "configuredModelSchema": self.model_schema}
        probe_started = time.monotonic()
        self.invocations += 1
        try:
            with stdout_path.open("xb") as stdout, stderr_path.open("xb") as stderr:
                completed = subprocess.run(argv, stdout=stdout, stderr=stderr,
                                           timeout=timeout_seconds, check=False)
            process.update(exitCode=completed.returncode, parentReaped=True)
        except subprocess.TimeoutExpired:
            process.update(timedOut=True, parentReaped=True)
            raise ValueError("NATIVE_PROBE_TIMEOUT")
        finally:
            process["completedUTC"] = now()
            process["elapsedSeconds"] = time.monotonic() - probe_started
            process["deadlineExceeded"] = process["elapsedSeconds"] > timeout_seconds
            self.original(prefix + "-native-model.process.original.json", canonical(process) + b"\n")
        require(not process["deadlineExceeded"], "NATIVE_PROBE_DEADLINE")
        require(type(process["exitCode"]) is int and process["exitCode"] == 0, "NATIVE_PROBE_PROCESS")
        stdout_raw, stderr_raw = read(stdout_path, NATIVE_PROBE_MAX_OUTPUT), read(stderr_path, NATIVE_PROBE_MAX_OUTPUT)
        require(self.pinned_read(self.config_path, 65536) == self.config_raw
                and self.pinned_read(self.config["buildReceiptPath"], 65536) == self.build_raw
                and self.pinned_read(self.config["sourcePath"]) == self.source_raw
                and self.pinned_read(self.config["executablePath"]) == self.executable_raw,
                "NATIVE_PROBE_CHANGED")
        require(read(actions_path) == blob and read(self.unsigned_path) == self.unsigned_raw,
                "NATIVE_PROBE_COPIED_INPUT_CHANGED")
        proof = {"schema": NATIVE_EVIDENCE_SCHEMA, "context": self.expected,
                 **{field: row[field] for field in ("rowId", "workflowUUID", "actionsBlobSHA256",
                                                   "actionsBlobBytes", "actionsTypedSHA256")},
                 "configOriginal": self.config_raw.decode("utf-8"), "buildReceiptOriginal": self.build_raw.decode("utf-8"),
                 "configSHA256": sha(self.config_raw), "argv": argv, "startedUTC": process["startedUTC"],
                 "completedUTC": process["completedUTC"], "exitCode": process["exitCode"],
                 "timedOut": False, "parentReaped": True, "stdout": stdout_raw.decode("utf-8"),
                 "stderr": stderr_raw.decode("utf-8"), "stdoutSHA256": sha(stdout_raw),
                 "stderrSHA256": sha(stderr_raw), "stdoutFile": str(stdout_path), "stderrFile": str(stderr_path),
                 "actionsFile": str(actions_path), "unsignedFile": str(self.unsigned_path)}
        output_value = strict_json(stdout_raw)
        require(type(output_value) is dict and output_value.get("schema") == self.model_schema, "NATIVE_MODEL_CONFIG_SCHEMA")
        if self.model_schema == NATIVE_MODEL_SCHEMA_V2:
            proof.update(schema=NATIVE_EVIDENCE_SCHEMA_V2, actionsPlistBase64=base64.b64encode(blob).decode("ascii"),
                         probeTimeoutSeconds=process["timeoutSeconds"], probeElapsedSeconds=process["elapsedSeconds"])
        validate_native_model_evidence(proof, row, self.expected)
        return proof


def read_library(database, expected_name, unsigned_raw, *, save_blob=None, native_model=None, deadline=None, empty_target=None):
    """One actual read transaction, exact-name scope, no record modifications."""
    database = Path(database)
    require(database.is_absolute() and database.is_file() and not database.is_symlink(), "DATABASE_FILE")
    empty = empty_target_policy(empty_target, expected_name=expected_name, unsigned_sha256=sha(unsigned_raw))
    expected_actions, expected_digest = action_input(unsigned_raw, empty_target=empty_target)
    begin = time.monotonic()
    allowance = native_model.observation_seconds if type(native_model) is NativeActionModelProbe else READ_SECONDS
    if deadline is not None:
        require(type(deadline) in (int, float) and math.isfinite(deadline), "LIBRARY_READ_DEADLINE")
    deadline = min(deadline, begin + allowance) if deadline is not None else begin + allowance
    require(begin < deadline, "LIBRARY_READ_DEADLINE")
    connection = sqlite3.connect(database.as_uri() + "?mode=ro", uri=True, timeout=2)
    try:
        connection.execute("PRAGMA query_only=ON")
        require(connection.execute("PRAGMA query_only").fetchone() == (1,), "SQLITE_QUERY_ONLY")
        connection.set_progress_handler(lambda: int(time.monotonic() > deadline), 512)
        connection.execute("BEGIN")
        columns = {row[1]: row[2].upper() for row in connection.execute("PRAGMA table_info(ZSHORTCUT)")}
        require(all(key in columns for key in COLUMNS), "LIBRARY_SCHEMA")
        action_columns = {row[1] for row in connection.execute("PRAGMA table_info(ZSHORTCUTACTIONS)")}
        require({"Z_PK", "ZSHORTCUT", "ZDATA"} <= action_columns, "LIBRARY_ACTION_SCHEMA")
        connection.row_factory = sqlite3.Row
        rows = connection.execute(QUERY, (expected_name,)).fetchall()
        require(len(rows) <= MAX_ROWS, "LIBRARY_MATCH_BOUNDS")
        records = []
        for row in rows:
            require(time.monotonic() < deadline, "LIBRARY_READ_DEADLINE")
            value = dict(row)
            require(type(value["Z_PK"]) is int and value["Z_PK"] > 0 and
                    type(value["ZACTIONS"]) is int and value["ZACTIONS"] > 0, "LIBRARY_RECORD_KEY")
            require(type(value["ZNAME"]) is str and
                    value["ZNAME"].encode("utf-8") == expected_name.encode("utf-8"), "LIBRARY_EXACT_NAME")
            require(type(value["ZWORKFLOWID"]) is str and
                    str(uuid.UUID(value["ZWORKFLOWID"])).upper() == value["ZWORKFLOWID"], "LIBRARY_RECORD_UUID")
            require(type(value["ZACTIONCOUNT"]) is int and 0 <= value["ZACTIONCOUNT"] <= 5000,
                    "LIBRARY_ACTION_COUNT")
            for field in ("ZHIDDENFROMLIBRARYANDSYNC", "ZTOMBSTONED"):
                require(type(value[field]) is int and value[field] in (0, 1), "LIBRARY_RECORD_STATE")
            item = {"rowId": value["Z_PK"], "name": value["ZNAME"], "workflowUUID": value["ZWORKFLOWID"],
                    "actionRowId": value["ZACTIONS"], "actionCount": value["ZACTIONCOUNT"],
                    "hidden": bool(value["ZHIDDENFROMLIBRARYANDSYNC"]), "tombstoned": bool(value["ZTOMBSTONED"]),
                    "createdUTC": apple_date(value["ZCREATIONDATE"]),
                    "modifiedUTC": apple_date(value["ZMODIFICATIONDATE"])}
            action_rows = connection.execute("SELECT Z_PK,ZSHORTCUT,ZDATA FROM ZSHORTCUTACTIONS WHERE Z_PK=?",
                                             (value["ZACTIONS"],)).fetchall()
            require(len(action_rows) == 1 and action_rows[0]["ZSHORTCUT"] == value["Z_PK"], "LIBRARY_ACTION_OWNER")
            blob = action_rows[0]["ZDATA"]
            require(type(blob) is bytes and 0 < len(blob) <= MAX_FILE, "LIBRARY_ACTION_BLOB")
            item["actionsBlobSHA256"] = sha(blob)
            item["actionsBlobBytes"] = len(blob)
            if save_blob is not None:
                item["actionsOriginalFile"] = save_blob(value["Z_PK"], blob)
            parsed = plistlib.loads(blob)
            require(type(parsed) is list and 0 <= len(parsed) <= 5000 and
                    (len(parsed) == 0) is empty, "LIBRARY_STORED_ACTIONS")
            if empty:
                require(value["ZACTIONCOUNT"] == 0, "EMPTY_TARGET_CACHED_COUNT_MUST_MATCH")
            item.update(cachedActionCount=value["ZACTIONCOUNT"], storedActionCount=len(parsed),
                        expectedActionCount=len(expected_actions),
                        cachedActionCountMatchesStored=value["ZACTIONCOUNT"] == len(parsed))
            item["actionsTypedSHA256"] = sha(typed_tree(parsed))
            item["actionsMatchUnsigned"] = item["actionsTypedSHA256"] == expected_digest
            if item["cachedActionCountMatchesStored"]:
                item["countValidation"] = "CACHED_MATCHES_STORED"
            else:
                # The old failure remains the default; only the independently
                # decoded native action graph can qualify this exact discrepancy.
                require(type(native_model) is NativeActionModelProbe, "LIBRARY_STORED_ACTIONS")
                require(item["actionsMatchUnsigned"] and len(parsed) == len(expected_actions),
                        "NATIVE_MODEL_EXPECTED_GRAPH")
                require(save_blob is not None and "actionsOriginalFile" in item, "NATIVE_MODEL_ORIGINAL_REQUIRED")
                item["actionIdentifiers"] = native_action_identifiers(parsed)
                item["nativeActionModel"] = native_model.verify(item, blob, parsed, deadline - time.monotonic())
                item["countValidation"] = "NATIVE_ACTION_MODEL_CONFIRMED_METADATA_DISCREPANCY"
            require(time.monotonic() < deadline, "LIBRARY_READ_DEADLINE")
            records.append(item)
        require(len({item["rowId"] for item in records}) == len(records)
                and len({item["workflowUUID"] for item in records}) == len(records), "LIBRARY_RECORD_IDENTITY_DUPLICATE")
        connection.rollback()
        return {"query": QUERY, "queryName": expected_name, "records": records,
                "matchingRecordCount": len(records), "activeRecordCount": sum(not row["tombstoned"] for row in records),
                "expectedActionsTypedSHA256": expected_digest, "expectedActionCount": len(expected_actions),
                "sqliteVersion": sqlite3.sqlite_version,
                "queryOnly": True, "sourceSQLWrites": 0, "readSeconds": time.monotonic() - begin}
    finally:
        connection.close()


def validate_observation(value, expected, stage, *, empty_target=None):
    expected = context(expected)
    empty = empty_target_policy(empty_target, expected_name=expected["expectedName"],
                                unsigned_sha256=expected["unsignedSHA256"])
    if empty:
        require(type(value) is dict and value.get("emptyTargetPolicy") == empty_target,
                "EMPTY_TARGET_OBSERVATION_POLICY")
    else:
        require(type(value) is dict and "emptyTargetPolicy" not in value, "UNEXPECTED_EMPTY_TARGET_POLICY")
    require(type(value) is dict and value.get("schema") in (SCHEMA, SCHEMA_V2) and value.get("status") == "OBSERVED"
            and value.get("stage") == stage and value.get("context") == expected, "LIBRARY_OBSERVATION_CONTEXT")
    model_schema = native_observation_resources(value, expected)
    require(value.get("unsignedSHA256") == expected["unsignedSHA256"] and
            value.get("signedSHA256") == expected["signedSHA256"], "LIBRARY_OBSERVATION_ARTIFACTS")
    require(value.get("actualPlatform") == "darwin" and value.get("queryOnly") is True and
            type(value.get("sourceSQLWrites")) is int and value["sourceSQLWrites"] == 0
            and value.get("formalAcceptanceGranted") is False, "LIBRARY_OBSERVATION_SCOPE")
    require(value.get("query") == QUERY and value.get("queryName") == expected["expectedName"], "LIBRARY_QUERY_IDENTITY")
    records = value.get("records")
    require(type(records) is list and len(records) <= MAX_ROWS and
            type(value.get("matchingRecordCount")) is int and value["matchingRecordCount"] == len(records),
            "LIBRARY_OBSERVATION_RECORD_COUNT")
    require(all(type(row) is dict and type(row.get("tombstoned")) is bool and
                type(row.get("name")) is str and row["name"].encode("utf-8") == expected["expectedName"].encode("utf-8")
                for row in records), "LIBRARY_OBSERVATION_RECORDS")
    active = [row for row in records if not row["tombstoned"]]
    require(type(value.get("activeRecordCount")) is int and value["activeRecordCount"] == len(active),
            "LIBRARY_OBSERVATION_ACTIVE_COUNT")
    require(instant(value["readStartedUTC"]) <= instant(value["readCompletedUTC"]), "LIBRARY_OBSERVATION_CLOCK")
    require(type(value.get("expectedActionCount")) is int and 0 <= value["expectedActionCount"] <= 5000
            and (value["expectedActionCount"] == 0) is empty,
            "LIBRARY_EXPECTED_ACTION_COUNT")
    for row in records:
        require(type(row.get("actionCount")) is int and type(row.get("cachedActionCount")) is int
                and row["actionCount"] == row["cachedActionCount"] and 0 <= row["cachedActionCount"] <= 5000
                and type(row.get("storedActionCount")) is int and 0 <= row["storedActionCount"] <= 5000
                and (row["storedActionCount"] == 0) is empty
                and type(row.get("expectedActionCount")) is int
                and row["expectedActionCount"] == value["expectedActionCount"], "LIBRARY_COUNT_EVIDENCE")
        if empty:
            require(row["cachedActionCount"] == 0 and "nativeActionModel" not in row,
                    "EMPTY_TARGET_COUNT_REQUIRES_EXACT_STORED_ZERO")
        matches = row["cachedActionCount"] == row["storedActionCount"]
        require(type(row.get("cachedActionCountMatchesStored")) is bool
                and row["cachedActionCountMatchesStored"] == matches, "LIBRARY_CACHED_COUNT_STATE")
        if matches:
            require(row.get("countValidation") == "CACHED_MATCHES_STORED"
                    and "nativeActionModel" not in row, "LIBRARY_COUNT_EVIDENCE")
        else:
            require(row.get("countValidation") == "NATIVE_ACTION_MODEL_CONFIRMED_METADATA_DISCREPANCY"
                    and row.get("actionsMatchUnsigned") is True
                    and row.get("actionsTypedSHA256") == value.get("expectedActionsTypedSHA256"),
                    "LIBRARY_NATIVE_COUNT_EVIDENCE")
            proof = row.get("nativeActionModel")
            model = validate_native_model_evidence(proof, row, expected)
            require(model["schema"] == model_schema, "LIBRARY_RESOURCE_PROFILE")
            require(instant(value["readStartedUTC"]) <= instant(proof["startedUTC"])
                    <= instant(proof["completedUTC"]) <= instant(value["readCompletedUTC"]),
                    "LIBRARY_NATIVE_PROBE_TIMELINE")
    probe_count = value.get("nativeActionModelProbeInvocationCount", 0)
    require(type(probe_count) is int and probe_count == sum("nativeActionModel" in row for row in records),
            "LIBRARY_NATIVE_PROBE_COUNT")
    return active


def admit_absence(before, expected, *, empty_target=None):
    require(not validate_observation(before, expected, "before", empty_target=empty_target), "PREEXISTING_LIBRARY_RECORD")
    return {"admission": "ABSENT_BEFORE_IMPORT", "context": expected,
            "observationSHA256": sha(canonical(before)), "completedUTC": before["readCompletedUTC"]}


def bind_new_record(before, after, expected, dispatch, *, empty_target=None):
    admit_absence(before, expected, empty_target=empty_target)
    active = validate_observation(after, expected, "after", empty_target=empty_target)
    require(before["schema"] == after["schema"], "LIBRARY_OBSERVATION_PROFILE")
    require(len(active) == 1, "NO_UNIQUE_NEW_LIBRARY_RECORD")
    row = active[0]
    require(row.get("hidden") is False and row.get("actionsMatchUnsigned") is True and
            row.get("actionsTypedSHA256") == before.get("expectedActionsTypedSHA256") ==
            after.get("expectedActionsTypedSHA256"), "NEW_RECORD_ACTION_IDENTITY")
    require(type(row.get("rowId")) is int and row["rowId"] > 0 and
            type(row.get("workflowUUID")) is str and
            str(uuid.UUID(row["workflowUUID"])).upper() == row["workflowUUID"], "NEW_RECORD_NATIVE_IDENTITY")
    require(row["workflowUUID"] not in {item["workflowUUID"] for item in before["records"]},
            "REUSED_LIBRARY_RECORD_UUID")
    require(dispatch.get("outcome") == "EXITED" and dispatch.get("timedOut") is False and
            type(dispatch.get("exitCode")) is int and dispatch["exitCode"] == 0 and
            dispatch.get("parentReaped") is True, "LIBRARY_IMPORT_PROCESS")
    began, ended = instant(dispatch["startedUTC"]), instant(dispatch["completedUTC"])
    require(instant(before["readCompletedUTC"]) <= began <= ended <= instant(after["readStartedUTC"]),
            "LIBRARY_IMPORT_TIMELINE")
    require(began <= instant(row["createdUTC"]) <= instant(after["readCompletedUTC"]) and
            instant(row["createdUTC"]) <= instant(row["modifiedUTC"]) <= instant(after["readCompletedUTC"]),
            "NEW_RECORD_CREATION_TIMELINE")
    result = {"schema": "cherri-new-native-library-record/1", "context": expected, "nativeRecord": row,
            "beforeObservationSHA256": sha(canonical(before)), "afterObservationSHA256": sha(canonical(after)),
            "beforeExactNameAbsent": True, "afterExactNameUnique": True, "storedActionsMatchUnsigned": True,
            "formalAcceptanceGranted": False, "runtimeExecuted": False}
    if empty_target is not None:
        result["emptyTargetPolicy"] = dict(empty_target)
    return result


def observe(device_data_path, expected, stage, unsigned, signed, output, *, native_probe_config=None, empty_target=None):
    expected = context(expected)
    empty = empty_target_policy(empty_target, expected_name=expected["expectedName"],
                                unsigned_sha256=expected["unsignedSHA256"])
    require(stage in ("before", "after"), "LIBRARY_STAGE")
    output = Path(output)
    require(output.is_absolute() and not output.exists(), "LIBRARY_OUTPUT_CREATE_ONLY")
    output.mkdir(mode=0o700)
    observation_started = time.monotonic()
    result = {"schema": SCHEMA, "status": "FAILED", "stage": stage, "context": expected,
              "readStartedUTC": now(), "actualPlatform": sys.platform, "sourceSQLWrites": 0,
              "formalAcceptanceGranted": False, "nativeInvocationCount": 0}
    native_model = None
    if empty:
        result["emptyTargetPolicy"] = dict(empty_target)
    def original(name, raw):
        with (output / name).open("xb") as stream:
            stream.write(raw)
        return name
    try:
        require(sys.platform == "darwin", "DARWIN_REQUIRED")
        database = database_path(device_data_path, expected["deviceUdid"])
        unsigned_raw, signed_raw = read(unsigned), read(signed)
        require(sha(unsigned_raw) == expected["unsignedSHA256"] and sha(signed_raw) == expected["signedSHA256"],
                "LIBRARY_INPUT_HASH")
        result.update(unsignedSHA256=sha(unsigned_raw), signedSHA256=sha(signed_raw),
                      databasePath=str(database), databaseDevice=database.stat().st_dev,
                      databaseInode=database.stat().st_ino)
        if native_probe_config is not None:
            native_model = NativeActionModelProbe(expected, native_probe_config, output, unsigned_raw, original)
        else:
            require(NATIVE_PROBE_CONTEXT_KEY not in expected, "NATIVE_PROBE_CONFIG_REQUIRED")
        observation_deadline = None
        if native_model is not None and native_model.config["schema"] == NATIVE_PROBE_CONFIG_SCHEMA_V2:
            result["schema"] = SCHEMA_V2
            result["nativeModelResources"] = {
                "schema": "cherri-native-model-observation-budget/1",
                "configOriginal": native_model.config_raw.decode("utf-8"),
                "buildReceiptOriginal": native_model.build_raw.decode("utf-8"),
                "observationSeconds": native_model.observation_seconds,
            }
            observation_deadline = observation_started + native_model.observation_seconds
        result.update(read_library(database, expected["expectedName"], unsigned_raw,
            save_blob=lambda row, raw: original("record-" + str(row) + "-actions.original.plist", raw),
            native_model=native_model, deadline=observation_deadline, empty_target=empty_target))
        require(read(unsigned) == unsigned_raw and read(signed) == signed_raw, "LIBRARY_INPUT_CHANGED")
        result["status"] = "OBSERVED"
    except Exception as error:
        result.update(errorType=type(error).__name__, error=str(error))
    finally:
        result["nativeActionModelProbeInvocationCount"] = native_model.invocations if native_model is not None else 0
        result["readCompletedUTC"] = now()
        if "nativeModelResources" in result:
            elapsed = time.monotonic() - observation_started
            result["nativeModelResources"]["elapsedSeconds"] = elapsed
            if result["status"] == "OBSERVED" and elapsed > native_model.observation_seconds:
                result.update(status="FAILED", errorType="ValueError", error="LIBRARY_OBSERVATION_DEADLINE")
        original("result.original.json", canonical(result) + b"\n")
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--device-data-path", required=True)
    parser.add_argument("--context", required=True)
    parser.add_argument("--stage", required=True, choices=("before", "after"))
    parser.add_argument("--unsigned", required=True)
    parser.add_argument("--signed", required=True)
    parser.add_argument("--output", required=True)
    parser.add_argument("--native-probe-config")
    args = parser.parse_args()
    os.umask(0o077)
    value = observe(args.device_data_path, strict_json(read(args.context, 65536)), args.stage,
                    args.unsigned, args.signed, args.output, native_probe_config=args.native_probe_config)
    sys.stdout.buffer.write(canonical(value) + b"\n")
    return 0 if value["status"] == "OBSERVED" else 1


if __name__ == "__main__":
    raise SystemExit(main())
