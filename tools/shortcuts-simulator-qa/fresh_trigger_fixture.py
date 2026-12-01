#!/usr/bin/env python3
"""Admit fresh root-owned trigger identities from existing original evidence.

This is an offline validator. It never compiles, signs, accesses Apple databases,
launches native tools, enables automations, or certifies automatic execution.
Historical fixture manifests are retained unchanged; local relocation is supplied
by a separately pinned request. Synthetic tests confer no Apple authority.
"""
import argparse
import datetime
import math
from pathlib import Path
import plistlib
import re
import uuid

import shortcut_library_identity as library

SCHEMA = "cherri-fresh-trigger-admission-request/1"
PROFILE_SCHEMA = "cherri-fresh-native-trigger-profile/1"
OWNER = "PRO-02/root"
MAX_REQUEST = 65536
MAX_COMPILER = 64 * 1024 * 1024
SOURCE_FIELDS = ("compilerSource", "builtHarnessSource", "controllerSource")
ROOT_FIELDS = SOURCE_FIELDS + ("runId", "simulatorUDID", "name", "nonce",
                               "compilerSHA256", "compilerReceiptSHA256")
REQUEST_KEYS = {"schema", "owner", "kind", "targetBundle", "dialect", "files",
                "supportingFiles"} | set(ROOT_FIELDS[:-2])
FILE_ROLES = {"fixtureManifest", "compiler", "compilerReceipt", "source", "unsigned",
              "signed", "signingSidecar", "context", "before", "after", "dispatch",
              "binding", "importResult", "current"}
HISTORICAL_SOURCES = {"ed1c242afe3c9150ae667d85297c7df1eac6cd9d",
                      "cec7e9d597bae4291cdbb2f02e3ab89c00979eb0"}
HISTORICAL_NONCES = {"a021bb81591d41c7940c1959e496ce5f",
                     "7261f1f5f325c0d0d6d05a26cf667c54",
                     "669acf4e70558b291197df1c865bf6f0",
                     "1960c28d511b40d495a8299716b5fc9a"}
TARGETS = {"org.cherrilang.qa.Receiver": "Cherri QA Receiver",
           "com.davidpovarsky.NotebookHebrew": "Notebook Hebrew"}
MANIFEST_BASE_KEYS = {
    "schema", "compilerSource", "compilerSHA256", "compilerReceiptSHA256",
    "name", "nonce", "source", "unsigned", "signed", "signingSidecar", "actionCount",
    "compile", "sign", "predeclaredExpectedEntity", "compilerCoercionAdded",
    "notificationSourceAnnotation", "imported", "nativeExecution", "formalAcceptanceGranted"}
MANIFEST_LEGACY_KEYS = MANIFEST_BASE_KEYS | {
    "preparedUTC", "dialect", "actionIdentifiers", "triggerUUID", "intent",
    "structuralIntake", "sourceBindings", "expectedTitle", "expectedBody",
    "receiverArmingArguments", "sourceSchedulingArguments", "argumentsPreparedOnly",
    "propertyMaterialization", "signingVerificationTier", "originalProcessRecords"}
EXPECTED_ENTITY = {
    "persistentID": "cherri-qa-notification-content-v1",
    "displayType": "Cherri QA PNG Content", "displayMarker": "CHERRI_QA_ENTITY_PNG_V1",
    "associatedCount": 1, "exportContentType": "public.png", "exportBytes": 781,
    "exportSHA256": "d8c55e88690d6d4fe54f23a4b818129064c2075051a56b98aa069daa1891dfa8",
    "typeLabels": "retain actual native type; arbitrary values do not pass"}
PROCESS_SIMPLE_KEYS = {"argv", "started", "finished", "exitCode", "stdout", "stderr"}
PROCESS_BOUNDED_KEYS = {"argv", "cwd", "startedUTC", "timeoutSeconds", "exitCode",
                        "timedOut", "parentReaped", "completedUTC", "elapsedSeconds",
                        "stdout", "stderr"}
IMPORT_RESULT_KEYS = {"status", "nativeRuntimeInvoked", "eventInputVerified", "importReceipt",
                      "storedGraphBound", "nativeRecordUUID", "xctestExit"}
require = library.require


def matches(value, pattern):
    return type(value) is str and re.fullmatch(pattern, value) is not None


def exact_keys(value, expected, code):
    require(type(value) is dict and set(value) == expected, code)


def canonical_uuid(value):
    return type(value) is str and str(uuid.UUID(value)).upper() == value


class PinnedFiles:
    """Reads only explicit local paths; original archived path strings are metadata."""

    def __init__(self):
        self.pins = {}

    def read(self, descriptor, *, limit=library.MAX_FILE):
        exact_keys(descriptor, {"path", "sha256"}, "FRESH_FILE_KEYS")
        path, pin = descriptor["path"], descriptor["sha256"]
        require(matches(pin, r"[a-f0-9]{64}") and type(path) is str and "\0" not in path,
                "FRESH_FILE_PIN")
        item = Path(path)
        require(item.is_absolute() and str(item.resolve(strict=True)) == path, "FRESH_FILE_PATH")
        if path in self.pins:
            require(self.pins[path][0] == pin, "FRESH_FILE_CONFLICTING_PIN")
        raw = library.read(path, limit=limit)
        require(library.sha(raw) == pin, "FRESH_FILE_HASH")
        self.pins[path] = (pin, limit)
        return raw

    def unchanged(self):
        for path, (pin, limit) in self.pins.items():
            require(library.sha(library.read(path, limit=limit)) == pin, "FRESH_FILE_CHANGED")


def original_file(record):
    exact_keys(record, {"path", "bytes", "sha256"}, "FRESH_ORIGINAL_FILE_KEYS")
    require(type(record["path"]) is str and record["path"].startswith("/")
            and "\0" not in record["path"] and ".." not in Path(record["path"]).parts,
            "FRESH_ORIGINAL_PATH")
    require(type(record["bytes"]) is int and record["bytes"] >= 0
            and matches(record["sha256"], r"[a-f0-9]{64}"), "FRESH_ORIGINAL_FILE_PIN")
    return record


def compare_original(record, raw):
    record = original_file(record)
    require(record["bytes"] == len(raw) and record["sha256"] == library.sha(raw),
            "FRESH_ORIGINAL_FILE_MISMATCH")


def validate_root_pins(pins):
    exact_keys(pins, set(ROOT_FIELDS), "FRESH_ROOT_PIN_KEYS")
    require(all(matches(pins[key], r"[a-f0-9]{40}") for key in SOURCE_FIELDS),
            "FRESH_SOURCE_PIN_SYNTAX")
    require(pins["compilerSource"] not in HISTORICAL_SOURCES, "FRESH_HISTORICAL_SOURCE")
    require(matches(pins["runId"], r"[A-Za-z0-9_-]{1,128}") and canonical_uuid(pins["simulatorUDID"]),
            "FRESH_RUN_DEVICE_PIN")
    require(matches(pins["nonce"], r"[a-f0-9]{32}") and pins["nonce"] not in HISTORICAL_NONCES,
            "FRESH_NONCE_PIN")
    require(matches(pins["name"], r"cherri-pro02-[a-z0-9-]{1,114}")
            and pins["nonce"] in pins["name"] and pins["compilerSource"][:8] in pins["name"],
            "FRESH_OWNED_NAME")
    require(all(matches(pins[key], r"[a-f0-9]{64}") for key in ROOT_FIELDS[-2:]),
            "FRESH_COMPILER_PIN")


def process_record(value):
    require(type(value) is dict and set(value) in (PROCESS_SIMPLE_KEYS, PROCESS_BOUNDED_KEYS),
            "FRESH_PROCESS_KEYS")
    require(type(value["exitCode"]) is int and value["exitCode"] == 0, "FRESH_PROCESS_EXIT")
    require(type(value["argv"]) is list and len(value["argv"]) <= 32
            and all(type(arg) is str and arg and "\0" not in arg for arg in value["argv"]),
            "FRESH_PROCESS_ARGV")
    if set(value) == PROCESS_SIMPLE_KEYS:
        require(all(type(value[key]) in (int, float) and math.isfinite(value[key])
                    for key in ("started", "finished")) and value["started"] <= value["finished"],
                "FRESH_PROCESS_TIME")
        return (datetime.datetime.fromtimestamp(value["started"], datetime.timezone.utc),
                datetime.datetime.fromtimestamp(value["finished"], datetime.timezone.utc))
    require(value["timedOut"] is False and value["parentReaped"] is True, "FRESH_PROCESS_REAP")
    require(type(value["timeoutSeconds"]) in (int, float) and math.isfinite(value["timeoutSeconds"])
            and value["timeoutSeconds"] > 0 and type(value["elapsedSeconds"]) in (int, float)
            and math.isfinite(value["elapsedSeconds"])
            and 0 <= value["elapsedSeconds"] <= value["timeoutSeconds"], "FRESH_PROCESS_BUDGET")
    require(type(value["cwd"]) is str and value["cwd"].startswith("/"), "FRESH_PROCESS_CWD")
    began, ended = library.instant(value["startedUTC"]), library.instant(value["completedUTC"])
    require(began <= ended, "FRESH_PROCESS_TIME")
    return began, ended


def compiler_command(argv, operation):
    # These are the original producer's direct or runuser forms. No shell argv,
    # configurable extra flag, custom signer, or alternate operation is admitted.
    if len(argv) > 4 and argv[0] == "runuser":
        require(argv[1] == "-u" and matches(argv[2], r"[a-z_][a-z0-9_-]*")
                and argv[3] == "--", "FRESH_PROCESS_WRAPPER")
        argv = argv[4:]
    require(len(argv) >= 2 and Path(argv[0]).is_absolute()
            and Path(argv[0]).name == "cherri" and argv[1] == operation, "FRESH_COMPILER_COMMAND")
    return argv


def trigger_route(unsigned, kind, target):
    """Read the compiler's existing native metadata; this is not a trigger codec."""
    require(kind in ("notification-app-entity", "app-open", "app-close") and target in TARGETS,
            "FRESH_TRIGGER_ROUTE")
    root = plistlib.loads(unsigned)
    require(type(root) is dict and type(root.get("WFWorkflowTriggers")) is list
            and len(root["WFWorkflowTriggers"]) == 1, "FRESH_SINGLE_TRIGGER")
    trigger = root["WFWorkflowTriggers"][0]
    exact_keys(trigger, {"WFTriggerIdentifier", "WFTriggerSerializedParameters", "WFTriggerUUID"},
               "FRESH_TRIGGER_KEYS")
    require(type(trigger["WFTriggerUUID"]) is str
            and str(uuid.UUID(trigger["WFTriggerUUID"])).lower() == trigger["WFTriggerUUID"].lower(),
            "FRESH_TRIGGER_UUID")
    parameters = trigger["WFTriggerSerializedParameters"]
    notification = kind == "notification-app-entity"
    require(trigger["WFTriggerIdentifier"] ==
            ("WFNotificationTrigger" if notification else "WFAppInFocusTrigger"), "FRESH_TRIGGER_KIND")
    key = "SelectedApps" if notification else "WFSelectedApps"
    exact_keys(parameters, {key, "Conditions"} if notification else {key, "WFAppState"},
               "FRESH_TRIGGER_PARAMETERS")
    if notification:
        # The original fixture's predicate is retained exactly, not broadened.
        expected_conditions = {
            "Value": {"WFActionParameterFilterPrefix": 1,
                      "WFActionParameterFilterTemplates": [
                          {"Operator": 0, "Property": "Title", "Removable": True,
                           "Values": {"Title": "CHERRI_QA_TRIGGER"}}],
                      "WFContentPredicateBoundedDate": False},
            "WFSerializationType": "WFContentPredicateTableTemplate"}
        require(library.canonical(parameters["Conditions"]) == library.canonical(expected_conditions),
                "FRESH_NOTIFICATION_CONDITIONS")
    apps = parameters[key] if type(parameters[key]) is list else [parameters[key]]
    require(apps == [{"BundleIdentifier": target}], "FRESH_TRIGGER_TARGET")
    if not notification:
        require(parameters["WFAppState"] == {"app-open": "opened", "app-close": "closed"}.get(kind),
                "FRESH_TRIGGER_STATE")
    return root, trigger


def action_strings_and_properties(actions):
    strings, properties, stack = [], set(), [actions]
    visited = 0
    while stack:
        item = stack.pop()
        visited += 1
        require(visited <= library.MAX_NODES, "FRESH_ACTION_GRAPH_BOUND")
        if type(item) is dict:
            if item.get("Type") == "TriggerOutput" and item.get("TriggerIdentifier") == "WFNotificationTrigger":
                for prop in item.get("Aggrandizements", []):
                    if type(prop) is dict and prop.get("Type") == "WFPropertyVariableAggrandizement":
                        properties.add(prop.get("PropertyName"))
            stack.extend(item.values())
        elif type(item) is list:
            stack.extend(item)
        elif type(item) is str:
            strings.append(item)
    return strings, properties


def validate_manifest(manifest, request, pins, raw, local):
    """Consume the two observed /1 manifest variants without rewriting them."""
    legacy = request["dialect"] == "legacy"
    exact_keys(manifest, MANIFEST_LEGACY_KEYS if legacy else MANIFEST_BASE_KEYS, "FRESH_MANIFEST_KEYS")
    require(manifest["schema"] == "cherri-native-associated-entity-fixture/1", "FRESH_MANIFEST_SCHEMA")
    # No original app-open/close producer manifest has yet been admitted. Routing
    # metadata can be inspected independently, but it cannot inherit entity proof.
    require(request["kind"] == "notification-app-entity" and
            request["targetBundle"] == "org.cherrilang.qa.Receiver", "FRESH_PRODUCER_NOT_ADMITTED")
    for key in ("compilerSource", "name", "nonce", "compilerSHA256", "compilerReceiptSHA256"):
        require(manifest[key] == pins[key], "FRESH_MANIFEST_IDENTITY")
    require(manifest["compilerSHA256"] == library.sha(raw["compiler"]) and
            manifest["compilerReceiptSHA256"] == library.sha(raw["compilerReceipt"]), "FRESH_COMPILER_BYTES")
    for key in ("source", "unsigned", "signed", "signingSidecar"):
        compare_original(manifest[key], raw[key])
    require(all(manifest[key] is False for key in
                ("compilerCoercionAdded", "imported", "nativeExecution", "formalAcceptanceGranted")),
            "FRESH_MANIFEST_SCOPE")
    require(library.canonical(manifest["predeclaredExpectedEntity"]) == library.canonical(EXPECTED_ENTITY),
            "FRESH_EXPECTED_ENTITY")
    require(type(manifest["notificationSourceAnnotation"]) is str
            and "UNMutableNotificationContent.appEntityIdentifiers" in manifest["notificationSourceAnnotation"],
            "FRESH_ENTITY_ANNOTATION")
    actions, typed_sha = library.action_input(raw["unsigned"])
    require(type(manifest["actionCount"]) is int and manifest["actionCount"] == len(actions)
            == (10 if legacy else 8), "FRESH_ACTION_COUNT")
    root, trigger = trigger_route(raw["unsigned"], request["kind"], request["targetBundle"])
    # Original compiler artifacts omit WFWorkflowName. Their name is bound by
    # source, signed sidecar, callback literal, import context and native row.
    require("WFWorkflowName" not in root or root["WFWorkflowName"] == pins["name"],
            "FRESH_UNSIGNED_NAME")
    text = raw["source"].decode("utf-8")
    require(pins["name"] in text and pins["nonce"] in text, "FRESH_SOURCE_IDENTITY")
    _, properties = action_strings_and_properties(actions)
    require({"Title", "Body", "Associated Content"} <= properties, "FRESH_TRIGGER_INPUT_PROPERTIES")
    require(actions[-1].get("WFWorkflowActionIdentifier") == "is.workflow.actions.openurl",
            "FRESH_CALLBACK_ACTION")
    parameters = actions[-1].get("WFWorkflowActionParameters")
    endpoint = parameters.get("WFInput") if type(parameters) is dict else None
    value = endpoint.get("Value") if type(endpoint) is dict else None
    callback = "cherriqa://automation-event?nonce=" + pins["nonce"] + "&shortcut=" + pins["name"] + "&title="
    require(type(endpoint) is dict and endpoint.get("WFSerializationType") == "WFTextTokenString"
            and type(value) is dict and type(value.get("string")) is str
            and value["string"].startswith(callback), "FRESH_CALLBACK_IDENTITY")

    compile_begin, compile_end = process_record(manifest["compile"])
    sign_begin, sign_end = process_record(manifest["sign"])
    require(compile_end <= sign_begin <= sign_end, "FRESH_COMPILE_SIGN_ORDER")
    compile_argv = compiler_command(manifest["compile"]["argv"], "compile")
    sign_argv = compiler_command(manifest["sign"]["argv"], "sign")
    expected_compile = [compile_argv[0], "compile", manifest["source"]["path"],
                        "--mode=" + request["dialect"], "--skip-sign", "--no-ansi",
                        "--output=" + manifest["unsigned"]["path"]]
    expected_sign = [compile_argv[0], "sign", manifest["unsigned"]["path"],
                     "--output=" + manifest["signed"]["path"], "--hubsign",
                     "--source-file=" + manifest["source"]["path"],
                     "--compiler-sha=" + pins["compilerSource"],
                     "--manifest-out=" + manifest["signingSidecar"]["path"], "--no-ansi"]
    require(compile_argv == expected_compile and sign_argv == expected_sign, "FRESH_COMMAND_BINDING")
    references = [manifest[stage][stream] for stage in ("compile", "sign") for stream in ("stdout", "stderr")]
    if legacy:
        require(manifest["dialect"] == "legacy" and manifest["argumentsPreparedOnly"] is True
                and manifest["signingVerificationTier"] == "AEA1_HEADER_PASS", "FRESH_LEGACY_SCOPE")
        require(manifest["expectedTitle"] == "CHERRI_QA_TRIGGER_TITLE_" + pins["nonce"]
                and manifest["expectedBody"] == "CHERRI_QA_TRIGGER_BODY_" + pins["nonce"],
                "FRESH_LEGACY_EXPECTATIONS")
        require(manifest["receiverArmingArguments"] ==
                ["--trigger-event-nonce", pins["nonce"], "--trigger-event-shortcut", pins["name"]]
                and manifest["sourceSchedulingArguments"] ==
                ["--trigger-notification-entity-fixture", pins["nonce"]], "FRESH_LEGACY_ARGUMENTS")
        require(manifest["actionIdentifiers"] == [a["WFWorkflowActionIdentifier"] for a in actions]
                and manifest["triggerUUID"] == trigger["WFTriggerUUID"], "FRESH_LEGACY_GRAPH")
        require(type(manifest["sourceBindings"]) is list and 1 <= len(manifest["sourceBindings"]) <= 32
                and type(manifest["originalProcessRecords"]) is list
                and 2 <= len(manifest["originalProcessRecords"]) <= 32, "FRESH_LEGACY_ORIGINALS")
        library.instant(manifest["preparedUTC"])
        require(type(manifest["propertyMaterialization"]) is str and manifest["propertyMaterialization"],
                "FRESH_LEGACY_MATERIALIZATION")
        references += [manifest["intent"], manifest["structuralIntake"]]
        references += manifest["sourceBindings"] + manifest["originalProcessRecords"]
    expected_references = {}
    for record in references:
        original_file(record)
        if record["path"] in expected_references:
            require(record == expected_references[record["path"]], "FRESH_ORIGINAL_PATH_CONFLICT")
        expected_references[record["path"]] = record
    require(type(request["supportingFiles"]) is dict
            and set(request["supportingFiles"]) == set(expected_references), "FRESH_SUPPORTING_FILES")
    for original_path, record in expected_references.items():
        compare_original(record, local.read(request["supportingFiles"][original_path]))
    return actions, typed_sha, sign_end


def signing_sidecar(raw, manifest, pins, count):
    value = library.strict_json(raw["signingSidecar"])
    service = value.get("serviceName") if type(value) is dict else None
    require(service in ("Shortcuty Sign", "RoutineHub HubSign"), "FRESH_HUBSIGN_SERVICE")
    expected = {
        "schemaVersion": "1.4", "compilerCommitSha": pins["compilerSource"],
        "signingMethod": "HUBSIGN_REMOTE_SERVICE", "serviceName": service,
        "shortcutName": pins["name"], "sourceFile": Path(manifest["source"]["path"]).name,
        "sourceSha256": library.sha(raw["source"]), "unsignedFile": Path(manifest["unsigned"]["path"]).name,
        "unsignedPlistSha256": library.sha(raw["unsigned"]), "unsignedByteSize": len(raw["unsigned"]),
        "nativeActionCount": count, "signedFile": Path(manifest["signed"]["path"]).name,
        "signedArtifactSha256": library.sha(raw["signed"]), "signedByteSize": len(raw["signed"]),
        "headerMagic": "AEA1", "verificationTier": "AEA1_HEADER_PASS"}
    require(library.canonical(value) == library.canonical(expected), "FRESH_SIGNING_SIDECAR")
    require(len(raw["signed"]) >= 16 and raw["signed"].startswith(b"AEA1") and any(raw["signed"][4:])
            and raw["signed"] != raw["unsigned"], "FRESH_SIGNED_CONTAINER")


def admit(request_raw, *, request_sha256, pins, now=None):
    """Return identity-only profile after revalidating every pinned original."""
    validate_root_pins(pins)
    require(type(request_raw) is bytes and 0 < len(request_raw) <= MAX_REQUEST
            and matches(request_sha256, r"[a-f0-9]{64}")
            and library.sha(request_raw) == request_sha256, "FRESH_REQUEST_PIN")
    request = library.strict_json(request_raw)
    exact_keys(request, REQUEST_KEYS, "FRESH_REQUEST_KEYS")
    require(request["schema"] == SCHEMA and request["owner"] == OWNER, "FRESH_REQUEST_SCOPE")
    require(all(request[key] == pins[key] for key in ROOT_FIELDS[:-2]), "FRESH_REQUEST_IDENTITY")
    require(request["dialect"] in ("legacy", "v2") and
            request["kind"] in ("notification-app-entity", "app-open", "app-close")
            and request["targetBundle"] in TARGETS, "FRESH_REQUEST_ROUTE")
    exact_keys(request["files"], FILE_ROLES, "FRESH_REQUEST_FILES")
    local = PinnedFiles()
    raw = {key: local.read(value, limit=MAX_COMPILER if key == "compiler" else library.MAX_FILE)
           for key, value in request["files"].items()}
    manifest = library.strict_json(raw["fixtureManifest"])
    actions, typed_sha, signed_at = validate_manifest(manifest, request, pins, raw, local)
    signing_sidecar(raw, manifest, pins, len(actions))
    context = library.context(library.strict_json(raw["context"]))
    expected_context = {
        "compilerCommitSha": pins["compilerSource"], "builtHarnessCommitSha": pins["builtHarnessSource"],
        "controllerCommitSha": pins["controllerSource"], "runId": pins["runId"], "runNonce": pins["nonce"],
        "deviceUdid": pins["simulatorUDID"], "expectedName": pins["name"],
        "unsignedSHA256": library.sha(raw["unsigned"]), "signedSHA256": library.sha(raw["signed"])}
    require(all(context[key] == expected for key, expected in expected_context.items()), "FRESH_IMPORT_CONTEXT")
    before, after, dispatch, binding, current, result = (
        library.strict_json(raw[key]) for key in ("before", "after", "dispatch", "binding", "current", "importResult"))
    rebound = library.bind_new_record(before, after, context, dispatch)
    require(library.canonical(binding) == library.canonical(rebound), "FRESH_ORIGINAL_BINDING")
    require(signed_at <= library.instant(before["readStartedUTC"]), "FRESH_SIGN_IMPORT_ORDER")
    for observation in (before, after, current):
        require(observation.get("expectedActionCount") == len(actions) and
                type(observation.get("expectedActionCount")) is int and
                observation.get("expectedActionsTypedSHA256") == typed_sha, "FRESH_REAL_UNSIGNED_GRAPH")
    exact_keys(result, IMPORT_RESULT_KEYS, "FRESH_IMPORT_RESULT_KEYS")
    require(result["status"] == "IMPORTED_BOUND" and result["nativeRuntimeInvoked"] is False
            and result["eventInputVerified"] is False and result["storedGraphBound"] is True
            and type(result["xctestExit"]) is int and result["xctestExit"] == 0
            and result["nativeRecordUUID"] == rebound["nativeRecord"]["workflowUUID"], "FRESH_IMPORT_RESULT")
    ack = result["importReceipt"]
    require(type(ack) is dict and ack.get("id") == context["phaseId"] and ack.get("operation") == "import"
            and ack.get("outcome") == "IMPORTED" and ack.get("name") == pins["name"]
            and ack.get("identityVerified") is True and ack.get("libraryIdentityVerified") is True
            and ack.get("libraryUniqueCurrentCellVerified") is True
            and ack.get("requiresAbsentLibraryRecord") is True and ack.get("replaceTapped") is False,
            "FRESH_NATIVE_IMPORT_ACK")
    active = library.validate_observation(current, context, "after")
    require(len(active) == 1 and active[0].get("hidden") is False
            and active[0].get("actionsMatchUnsigned") is True, "FRESH_CURRENT_UNIQUE")
    row = active[0]
    for key in ("rowId", "workflowUUID", "name", "storedActionCount", "actionsTypedSHA256"):
        require(type(row.get(key)) is type(rebound["nativeRecord"].get(key))
                and row.get(key) == rebound["nativeRecord"].get(key), "FRESH_CURRENT_RECORD")
    require(row["actionsTypedSHA256"] == typed_sha, "FRESH_CURRENT_GRAPH")
    now = now or datetime.datetime.now(datetime.timezone.utc)
    require(isinstance(now, datetime.datetime) and now.tzinfo is not None, "FRESH_CURRENT_CLOCK")
    observed = library.instant(current["readCompletedUTC"])
    require(library.instant(after["readCompletedUTC"]) <= library.instant(current["readStartedUTC"])
            and 0 <= (now - observed).total_seconds() <= 120, "FRESH_CURRENT_STALE")
    local.unchanged()
    return {
        "schema": PROFILE_SCHEMA, "scope": "IMPORT_IDENTITY_ONLY", "owner": OWNER,
        **{key: pins[key] for key in ROOT_FIELDS[:-2]},
        "kind": request["kind"], "targetBundle": request["targetBundle"],
        "targetLabel": TARGETS[request["targetBundle"]], "dialect": request["dialect"],
        "rowId": row["rowId"], "workflowUUID": row["workflowUUID"], "storedActionCount": row["storedActionCount"],
        "sourceSHA256": library.sha(raw["source"]), "unsignedSHA256": library.sha(raw["unsigned"]),
        "signedSHA256": library.sha(raw["signed"]), "fixtureManifestSHA256": library.sha(raw["fixtureManifest"]),
        "nativeImportBindingSHA256": library.sha(raw["binding"]),
        "currentObservationSHA256": library.sha(raw["current"]), "requestSHA256": request_sha256,
        "observedUTC": current["readCompletedUTC"], "actionsEqualUnsigned": True,
        "exactNameUnique": True, "queryOnly": True, "sourceSQLWrites": 0,
        "nativeImportStatus": "IMPORTED_BOUND", "executionAuthorized": False,
        "manualShortcutDispatchAllowed": False, "automaticTriggerVerified": False,
        "formalAcceptanceGranted": False}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("request", "request-sha256", "output"):
        parser.add_argument("--" + name, required=True)
    flags = {"compilerSource": "compiler-source", "builtHarnessSource": "harness-source",
             "controllerSource": "controller-source", "runId": "run-id", "simulatorUDID": "simulator-udid",
             "name": "name", "nonce": "nonce", "compilerSHA256": "compiler-sha256",
             "compilerReceiptSHA256": "compiler-receipt-sha256"}
    for flag in flags.values():
        parser.add_argument("--" + flag, required=True)
    args = parser.parse_args()
    pins = {key: getattr(args, flag.replace("-", "_")) for key, flag in flags.items()}
    output = Path(args.output)
    require(output.is_absolute() and str(output.resolve()) == str(output) and not output.exists(),
            "FRESH_OUTPUT_CREATE_ONLY")
    request_raw = library.read(args.request, limit=MAX_REQUEST)
    profile = admit(request_raw, request_sha256=args.request_sha256, pins=pins)
    # Exact compact encoding is also checked by the independent Swift consumer.
    with output.open("xb") as stream:
        stream.write(library.canonical(profile))
    print("IMPORT_IDENTITY_ONLY " + library.sha(library.canonical(profile)))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
