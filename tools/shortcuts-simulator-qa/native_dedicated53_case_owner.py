"""One distinct source-bound dedicated53 signed/imported iOS case.

All actual target/caller originals remain separate. The unchanged complete149
transport methods are reused only for owned process/device/build closure.
This owner acquires observations; the separate original replay grants semantics.
"""
from __future__ import annotations
import argparse
import fcntl
import json
import os
from pathlib import Path
import signal
import sys
import threading
import time
import uuid

import native_complete_cohort_owner as common
import native_dedicated53_bundle as bundle
import native_complete_cohort_observation as observation
import dedicated53_packets as packets
import dedicated53_observation as dedicated
import dedicated53_replay as replay
from simulator_session_recovery import defer_cancellation_signals

base, caller, native, capture, library, binding, harness = (
    common.base, common.caller, common.native, common.capture, common.library, common.binding, common.harness)
require, sha, read, record, original = common.require, common.sha, common.read, common.record, common.original
SCHEMA = bundle.OWNER_SCHEMA
PLAN_SCHEMA = "cherri-dedicated53-case-plan/1"
PLAN_KEYS = common.PLAN_KEYS
PROFILE = dict(common.PROFILE, schema="cherri-dedicated53-case-profile/1")
WHOLE_SECONDS = PROFILE["wholeSeconds"]
FINAL_RESERVE_SECONDS = PROFILE["finalReserveSeconds"]
CRITICAL = tuple(dict.fromkeys(common.CRITICAL + tuple("tools/shortcuts-simulator-qa/" + n for n in
    ("native_dedicated53_case_owner.py", "native_dedicated53_bundle.py",
     "dedicated53_packets.py", "dedicated53_observation.py", "dedicated53_replay.py",
     "dedicated53_semantics.py", "native_contract_fixtures.py"))))


def validate_plan(value):
    observation.keys(value, PLAN_KEYS, "DEDICATED53_CASE_PLAN")
    require(value["schema"] == PLAN_SCHEMA, "DEDICATED53_CASE_PLAN_VERSION")
    # Generic path/source/owned-device admission remains the exact complete149
    # transport validator. Its temporary schema is never recorded as this plan.
    common.validate_plan(dict(value, schema=common.PLAN_SCHEMA))
    require(value["caseKey"] in packets.CASE_BY_KEY, "EXACT_ORIGINAL_DEDICATED53_CASE")
    return value


def packet_roles(checked):
    roles = ("target", "caller") if checked["packet"]["requirement"] == "M02" else ("target",)
    observation.keys(checked["workflows"], set(roles), "DEDICATED53_EXACT_ROLE_ORDER")
    require(checked["rootRole"] == roles[-1], "DEDICATED53_ROOT_ROLE")
    counts = {role: len(checked["workflows"][role]["document"]["WFWorkflowActions"]) for role in roles}
    require(all(0 <= count <= dedicated.ENGINE_MAX_ACTIONS for count in counts.values()) and
            sum(counts.values()) <= dedicated.ENGINE_MAX_ACTIONS, "DEDICATED53_TOTAL_ENGINE_ACTION_BOUND")
    for role, count in counts.items():
        require((count == 0) == (role == "target" and checked["packet"]["fixtureId"] in packets.EMPTY_TARGETS),
                "DEDICATED53_CANONICAL_EMPTY_ONLY")
    return roles


def current_library_rows(before, after, expected, dispatch, empty_target=None):
    """Same record/blob across the one run; no count or UUID normalization."""
    b = library.validate_observation(before, expected, "after", empty_target=empty_target)
    a = library.validate_observation(after, expected, "after", empty_target=empty_target)
    require(len(b) == len(a) == 1, "ONE_CURRENT_LIBRARY_RECORD")
    left, right = b[0], a[0]
    require(set(left) == set(right), "CLOSING_LIBRARY_ROW_SHAPE")
    stable = set(left) - {"modifiedUTC", "nativeActionModel"}
    require(all(observation.exact(left[k], right[k]) for k in stable), "CLOSING_LIBRARY_STABLE_FIELDS")
    start, end = library.instant(dispatch["startedAt"]), library.instant(dispatch["finishedAt"])
    require(library.instant(before["readCompletedUTC"]) <= start <= end <=
            library.instant(after["readStartedUTC"]), "LIBRARY_RUN_INTERVAL")
    old, new = library.instant(left["modifiedUTC"]), library.instant(right["modifiedUTC"])
    require(old == new or start <= new <= library.instant(after["readCompletedUTC"]),
            "LIBRARY_MODIFIED_OUTSIDE_RUN")
    return {"before": left, "after": right}


def imported_unique(owner, expected, unsigned, signed, *, native_probe=None, empty_target=None):
    """Original Add-only import, with the existing optional native-model proof."""
    before_dir = owner.folder / (expected["phaseId"] + "-library-before")
    before = library.observe(owner.device_data_path, expected, "before", unsigned, signed,
                             before_dir, native_probe_config=native_probe, empty_target=empty_target)
    library.admit_absence(before, expected, empty_target=empty_target)
    import_copy = common.named_import_copy(owner, expected, signed)
    dispatched = caller.dispatch_ui(owner, expected["phaseId"], "import", expected["expectedName"],
        caller.import_dispatch_argv(owner, expected["phaseId"], import_copy))
    ui = native.differential.wait_file(owner.folder / ("ack-" + expected["phaseId"] + ".json"),
                                      90, owner.xctest)
    require(ui.get("id") == expected["phaseId"] and ui.get("operation") == "import" and
        ui.get("name") == expected["expectedName"] and ui.get("outcome") == "IMPORTED" and
        ui.get("identityVerified") is True and ui.get("libraryIdentityVerified") is True and
        ui.get("libraryUniqueCurrentCellVerified") is True and
        ui.get("requiresAbsentLibraryRecord") is True and ui.get("replaceTapped") is False,
        "UNIQUE_SIGNED_IMPORT_UI")
    timing = ui.get("importTiming", {})
    require(type(timing.get("sheetMatchedCandidateCount")) is int and
        timing["sheetMatchedCandidateCount"] == 1 and
        type(timing.get("libraryCurrentNamedCellCount")) is int and
        timing["libraryCurrentNamedCellCount"] == 1 and
        isinstance(timing.get("sheetMatchedAfterCaptureUTC"), str) and
        isinstance(timing.get("libraryMatchedAfterCaptureUTC"), str), "FRESH_IMPORT_UI_OBSERVATIONS")
    caller.retain_library_rows(owner, ui, dispatched, expected["phaseId"], expected["expectedName"])
    after_dir = owner.folder / (expected["phaseId"] + "-library-after")
    after = library.observe(owner.device_data_path, expected, "after", unsigned, signed,
                            after_dir, native_probe_config=native_probe, empty_target=empty_target)
    receipt = library.bind_new_record(before, after, expected, dispatched, empty_target=empty_target)
    record(owner.folder / (expected["phaseId"] + "-new-record.original.json"), receipt)
    return receipt, after


class Dedicated53CaseObservation(common.CompleteCaseObservation):
    def __init__(self, plan, *, started, latch):
        self.plan = validate_plan(plan)
        require(sys.platform == "darwin" and sys.version_info >= (3, 10), "DARWIN_REQUIRED")
        require(not any(v for k, v in os.environ.items() if k.startswith("GITHUB_")),
                "TRUTHFUL_LOCAL_NATIVE_ORIGIN")
        self.started = started
        self.hard_deadline = self.started + WHOLE_SECONDS
        self.deadline = self.hard_deadline - FINAL_RESERVE_SECONDS
        self.latch = latch
        self.root = Path(plan["root"]); bundle.owned_root(self.root.parent)
        self.root.mkdir(mode=0o700)
        self.folder = self.root / "runtime"; self.folder.mkdir(mode=0o700)
        self.process_folder = self.folder / "processes"; self.process_folder.mkdir(mode=0o700)
        self.repo = bundle.owned_root(plan["repo"])
        self.xctest = self.test_log = self.documents = self.build = self.before = None
        self.products_before = self.prepared = self.selected = None
        self.unsigned = self.signed = self.signed_pin = None
        self.named_imports = []
        self.device = self.device_data_path = self.device_record = None
        self.native_probe = None
        self.import_receipt = self.library_before = self.context = self.dispatch = None
        self.raw = self.library_rows = self.case_export = None
        self.roles = (); self.workflows = {}; self.registry = None
        self.workflow_originals = {}; self.import_contexts = {}; self.import_receipts = {}
        self.library_befores = {}; self.empty_policies = {}
        self.engine = None
        self.tools_before = None; self.installed_receiver = None
        self.created_device = False; self.initial_device_state = None
        self.admission_verified = False; self.caller_entered = False
        self.stop = threading.Event(); self.watcher = None
        self.minimum_free = None; self.capacity_reason = None; self.locks = []
        self.summary = {"schema": SCHEMA, "status": "FAIL", "plan": plan, "profile": PROFILE,
            "startedUTC": library.now(), "executionLocation": "EXISTING_LOCAL_MAC",
            "processes": [], "actualRuntimeDispatches": 0, "runtimeObservationAuthenticated": False,
            "formalAcceptanceGranted": False, "compilerRebuilt": False, "harnessRebuilt": False,
            "error": None, "finalizationErrors": []}
        record(self.root / "plan.original.json", plan)
        record(self.root / "profile.original.json", PROFILE)
        original(self.root / "owner.original.py", Path(__file__).read_bytes())
        record(self.root / "owner-command.original.json",
            {"argv": list(sys.argv), "pid": os.getpid(), "startedUTC": library.now(),
             "ownerSHA256": sha(Path(__file__).read_bytes()), "wholeSeconds": WHOLE_SECONDS})

    def bind_inputs(self):
        self.prepared = bundle.PreparedInputs(self.plan["preparedRoot"], self.plan["preparedManifest"],
                                              self.plan["compilerSource"])
        self.selected = self.prepared.case(self.plan["caseKey"])
        self.roles = packet_roles(self.selected)
        p = self.folder / ("case-" + self.plan["runNonce"] + "-inputs"); p.mkdir(mode=0o700)
        original(p / "packet-export.original.json", self.selected["originalJSON"])
        original(p / "canonical-unsigned.original.shortcut", self.selected["canonicalUnsigned"])
        original(p / "canonical-source.original.txt", self.selected["canonicalSource"])
        self.input_root = p
        packet_sha = sha(self.selected["originalJSON"])
        for role in self.roles:
            selected = self.selected["workflows"][role]
            role_root = p / role; role_root.mkdir(mode=0o700)
            unsigned, signed = role_root / "unsigned.original.shortcut", role_root / "signed.original.shortcut"
            original(unsigned, selected["raw"])
            self.workflows[role] = {"unsigned": unsigned, "signed": signed, "signedBytes": None,
                "signedPin": None, "name": selected["packet"]["name"]}
            self.empty_policies[role] = replay.empty_policy(self.selected["packet"], role, packet_sha)
        if self.selected["packet"]["requirement"] == "FN04":
            original(p / "runtime-input.original.utf8", ("CHERRI-CALLER-" + self.plan["runNonce"]).encode("utf-8"))
        probe = self.plan["nativeProbeConfig"]
        if probe is not None:
            blobs = {}
            for key in ("configuration", "buildReceipt"):
                item = probe[key]; data = read(item["path"], 65536)
                require(len(data) == item["bytes"] and sha(data) == item["sha256"], "NATIVE_PROBE_PIN")
                blobs[key] = data
                original(p / ("native-probe-" + key + ".original.json"), data)
            library.native_probe_configuration(blobs["configuration"], blobs["buildReceipt"])
            self.native_probe = Path(probe["configuration"]["path"])

    def sign_case_packet(self):
        policy = self.prepared.manifest["signingPolicy"]
        signer = Path(policy["signer"]["path"])
        before = read(signer, 64*1024**2)
        require(len(before) == policy["signer"]["bytes"] and sha(before) == policy["signer"]["sha256"],
                "ACTUAL_PINNED_SHORTCUTS_SIGNER")
        for role in self.roles:
            item, selected = self.workflows[role], self.selected["workflows"][role]
            unsigned, signed = item["unsigned"], item["signed"]
            require(not signed.exists() and read(unsigned) == selected["raw"],
                    "FRESH_EXACT_ROLE_SIGNING_TARGET")
            argv = [str(signer), "sign", "--mode", "anyone", "--input", str(unsigned), "--output", str(signed)]
            label = "sign-original-" + role
            self.capture(label, argv, 120)
            signed_raw = read(signed, 16*1024**2)
            require(len(signed_raw) >= 16 and signed_raw.startswith(b"AEA1") and any(signed_raw[4:]) and
                    read(unsigned) == selected["raw"] and read(signer, 64*1024**2) == before,
                    "ACTUAL_UNCHANGED_SIGNED_ROLE_PACKET")
            item["signedBytes"], item["signedPin"] = signed_raw, bundle.file_pin(signed)
            record(unsigned.parent / "signing-receipt.original.json",
                {"schema": "cherri-dedicated53-role-signing/1", "status": "SIGNED_ORIGINAL",
                 "compilerSource": self.plan["compilerSource"], "controllerCommitSha": self.plan["controllerCommitSha"],
                 "runId": self.plan["runId"], "runNonce": self.plan["runNonce"], "caseKey": self.plan["caseKey"],
                 "role": role, "packetToken": self.prepared.manifest["packetToken"],
                 "packetSHA256": sha(self.selected["originalJSON"]), "workflowName": item["name"],
                 "method": policy["method"], "argv": argv, "signer": policy["signer"],
                 "declaredChildSeconds": 120, "unsigned": self.local_pin(unsigned), "signed": self.local_pin(signed),
                 "process": self.local_pin(self.process_folder / label / "process.original.json"),
                 "signerBefore": {"bytes": len(before), "sha256": sha(before)},
                 "signerAfter": {"bytes": len(before), "sha256": sha(before)},
                 "compilePerformed": False, "formalAcceptanceGranted": False})

    def role_probe(self, role):
        return None if self.empty_policies[role] is not None else self.native_probe

    def import_case(self):
        registry = {}
        for role in self.roles:
            item = self.workflows[role]
            expected = {"schema": library.CONTEXT_SCHEMA, "runId": self.plan["runId"],
                "runNonce": self.plan["runNonce"], "deviceUdid": self.device,
                "phaseId": "import-" + role + "-" + self.plan["runNonce"], "expectedName": item["name"],
                "compilerCommitSha": self.plan["compilerSource"]["commitSha"],
                "builtHarnessCommitSha": self.plan["builtHarnessCommitSha"],
                "controllerCommitSha": self.plan["controllerCommitSha"],
                "unsignedSHA256": sha(self.selected["workflows"][role]["raw"]),
                "signedSHA256": item["signedPin"]["sha256"]}
            probe = self.role_probe(role)
            if probe is not None:
                expected[library.NATIVE_PROBE_CONTEXT_KEY] = self.plan["nativeProbeConfig"]["configuration"]["sha256"]
            expected = library.context(expected)
            self.import_contexts[role] = expected
            record(self.folder / ("import-context-" + role + ".original.json"), expected)
            receipt, before = imported_unique(self, expected, item["unsigned"], item["signed"],
                native_probe=probe, empty_target=self.empty_policies[role])
            self.import_receipts[role], self.library_befores[role] = receipt, before
            row = receipt["nativeRecord"]
            registry[role] = {"name": item["name"], "workflowUUID": row["workflowUUID"],
                "unsignedSHA256": expected["unsignedSHA256"], "signedSHA256": expected["signedSHA256"],
                "storedGraphSHA256": row["actionsTypedSHA256"],
                "actionCount": len(self.selected["workflows"][role]["document"]["WFWorkflowActions"])}
        self.registry = registry
        root_role = self.selected["rootRole"]; root = registry[root_role]
        self.context = {"compilerCommitSha": self.plan["compilerSource"]["commitSha"],
            "compilerTreeSha": self.plan["compilerSource"]["treeSha"],
            "sourceReceiptSHA256": self.plan["compilerSource"]["sourceReceiptSHA256"],
            "builtHarnessCommitSha": self.plan["builtHarnessCommitSha"],
            "controllerCommitSha": self.plan["controllerCommitSha"],
            "runId": self.plan["runId"], "runNonce": self.plan["runNonce"],
            "deviceUdid": self.device, "deviceRuntimeIdentifier": self.device_record["runtimeId"],
            "phaseId": self.import_contexts[root_role]["phaseId"], "fixtureId": self.plan["caseKey"],
            "name": root["name"], "workflowUUID": root["workflowUUID"],
            "unsignedSHA256": root["unsignedSHA256"], "signedSHA256": root["signedSHA256"],
            "storedGraphSHA256": root["storedGraphSHA256"], "executionProtocol": dedicated.PROTOCOL,
            "platform": "iOS", "signedImportExercised": True,
            "construction": "actual-signed-imported-stored-workflow",
            "macOSDiagnostic": False, "receiverSelfTest": False,
            "packetToken": self.prepared.manifest["packetToken"],
            "packetSHA256": sha(self.selected["originalJSON"]),
            "workflowRegistrySHA256": sha(observation.canonical(registry)), "rootRole": root_role}
        dedicated.validate_registry(self.context, registry, self.selected)
        # The native engine requires exact canonical JSON bytes without a newline.
        original(self.folder / "workflow-registry.original.json", observation.canonical(registry))
        record(self.folder / "native-context.original.json", self.context)

    def select_device(self):
        originals = {}
        for part in ("runtimes", "devicetypes", "devices"):
            _, raw, _ = self.capture("inventory-" + part,
                ["/usr/bin/xcrun", "simctl", "list", part, "--json"], 15)
            originals[part] = library.strict_json(raw)
        policy = self.plan["devicePolicy"]
        if policy["mode"] == "existing-owned":
            self.device_record = policy["record"]
        else:
            runtime = [r for r in originals["runtimes"]["runtimes"]
                       if r.get("identifier") == policy["runtimeId"] and r.get("isAvailable") is True]
            kinds = [r for r in originals["devicetypes"]["devicetypes"]
                     if r.get("identifier") == policy["deviceTypeIdentifier"]]
            require(len(runtime) == len(kinds) == 1, "PINNED_CASE_RUNTIME_AND_DEVICE_TYPE")
            name = "Cherri-Dedicated53-" + self.plan["runNonce"]
            require(not any(d.get("name") == name for rows in originals["devices"]["devices"].values()
                            for d in rows), "CASE_DEVICE_NAME_ALREADY_EXISTS")
            argv = ["/usr/bin/xcrun", "simctl", "create", name, policy["deviceTypeIdentifier"],
                    policy["runtimeId"]]
            record(self.folder / "device-create-intent.original.json", {"argv": argv,
                "name": name, "caseNonce": self.plan["runNonce"], "absenceInventory":
                self.local_pin(self.process_folder / "inventory-devices/stdout.original")})
            try:
                self.capture("create-case-device", argv, 30)
            finally:
                # Capture may close the genuine creator and then reject a
                # post-command floor. Retain its returned identity before that
                # exception reaches cleanup; never discover a substitute device.
                p = self.process_folder / "create-case-device/process.original.json"
                q = self.process_folder / "create-case-device/stdout.original"
                if p.is_file() and q.is_file():
                    actual = library.strict_json(read(p))
                    details = actual.get("details") or {}
                    observed = actual.get("observation") or {}
                    if (actual.get("argv") == argv and observed.get("exitCode") == 0 and
                        details.get("cleanupParentReaped") is True and
                        details.get("groupPresentAfterCleanup") is False):
                        udid = read(q, 256).decode().strip().upper()
                        require(base.selection.UUID.fullmatch(udid), "ACTUAL_CREATED_DEVICE_UDID")
                        self.device = udid; self.created_device = True
                        self.device_record = {"schema": base.selection.SCHEMA,
                            "sourceCommit": self.plan["controllerCommitSha"], "runId": self.plan["runId"],
                            "udid": udid, "deviceName": name,
                            "deviceTypeIdentifier": policy["deviceTypeIdentifier"],
                            "runtimeId": policy["runtimeId"], "runtimeName": runtime[0]["name"],
                            "runtimeVersion": runtime[0]["version"]}
                        record(self.folder / "device-created.original.json", self.device_record)
            require(self.created_device, "AUTHENTICATED_DEVICE_CREATION_REQUIRED")
            _, raw, _ = self.capture("inventory-created-device",
                ["/usr/bin/xcrun", "simctl", "list", "devices", "--json"], 15)
            originals["devices"] = library.strict_json(raw)
        self.device = self.device_record["udid"]
        selected = base.selection.select_owned(self.device_record, originals["runtimes"],
            originals["devicetypes"], originals["devices"], self.plan["controllerCommitSha"],
            self.plan["runId"], "iphone-fallback")
        found = [d for rows in originals["devices"]["devices"].values() for d in rows
                 if d.get("udid") == self.device]
        require(len(found) == 1 and type(found[0].get("dataPath")) is str, "ACTUAL_DEVICE_DATA_PATH")
        self.device_data_path = found[0]["dataPath"]; self.initial_device_state = found[0]["state"]
        require(self.initial_device_state in ("Shutdown", "Booted"), "STABLE_INITIAL_DEVICE_STATE")
        record(self.folder / "device-lease.original.json",
            {"schema": "cherri-dedicated53-device-lease/1", "record": self.device_record,
             "selection": selected, "createdByThisCase": self.created_device,
             "initialState": self.initial_device_state, "caseNonce": self.plan["runNonce"]})
        self.capture("session-pre-import", [sys.executable, "-B",
            str(self.repo / "tools/shortcuts-simulator-qa/simulator_phase_boundary.py"),
            "--repo", str(self.repo), "--root", str(self.folder / "session-pre-import"),
            "--udid", self.device, "--source-sha", self.plan["controllerCommitSha"],
            "--run-id", self.plan["runId"], "--attempt", "1",
            "--fixture-id", "dedicated53-" + self.plan["runNonce"], "--phase", "pre-import"], 310)

    def cleanup_device(self):
        """Restore only this recorded UDID; cleanup is not skipped by source failure."""
        result = {"schema": "cherri-dedicated53-device-cleanup/1",
            "udid": self.device, "createdByThisCase": self.created_device,
            "initialState": self.initial_device_state, "status": "NOT_SELECTED", "errors": []}
        if self.device is None:
            record(self.folder / "device-cleanup.original.json", result)
            return
        if self.device_record is not None:
            require(self.device_record["udid"] == self.device and
                    self.device_record["sourceCommit"] == self.plan["controllerCommitSha"] and
                    self.device_record["runId"] == self.plan["runId"], "OWNED_DEVICE_CLEANUP_IDENTITY")
        elif not self.created_device:
            raise ValueError("UNRECORDED_EXISTING_DEVICE")
        def closing(label, argv, seconds):
            return self.capture(label, argv, seconds, require_pass=False, closing=True)
        if self.admission_verified:
            try:
                observation_result, _, stderr = closing("receiver-close",
                    ["/usr/bin/xcrun", "simctl", "terminate", self.device, native.launch.RECEIVER], 15)
                require(native.termination_is_stopped(observation_result, stderr), "OWNED_RECEIVER_NOT_CLOSED")
            except BaseException as error:
                result["errors"].append("receiver:" + type(error).__name__ + ":" + str(error)[:500])
        # These calls are independent of Receiver/source closure. No erase or
        # discovery of another device is permitted.
        try:
            if self.created_device or self.initial_device_state == "Shutdown":
                closing("owned-device-shutdown", ["/usr/bin/xcrun", "simctl", "shutdown", self.device], 15)
            if self.created_device:
                observed, _, _ = closing("owned-device-delete",
                    ["/usr/bin/xcrun", "simctl", "delete", self.device], 30)
                require(observed["result"] == "PASS" and observed["exitCode"] == 0, "OWNED_DEVICE_DELETE")
            observed, raw, _ = closing("owned-device-closing-inventory",
                ["/usr/bin/xcrun", "simctl", "list", "devices", "--json"], 15)
            require(observed["result"] == "PASS" and observed["exitCode"] == 0, "DEVICE_CLOSING_INVENTORY")
            rows = library.strict_json(raw)["devices"]
            matched = [(rid, d) for rid, values in rows.items() for d in values if d.get("udid") == self.device]
            if self.created_device:
                require(not matched, "OWNED_NEW_DEVICE_STILL_PRESENT")
                result["status"] = "OWNED_CREATED_DEVICE_ABSENT"
            else:
                require(len(matched) == 1 and matched[0][0] == self.device_record["runtimeId"] and
                        matched[0][1]["name"] == self.device_record["deviceName"] and
                        matched[0][1]["state"] == self.initial_device_state,
                        "EXISTING_DEVICE_STATE_NOT_RESTORED")
                result["status"] = "EXISTING_DEVICE_INITIAL_STATE_RESTORED"
            result["inventory"] = self.local_pin(
                self.process_folder / "owned-device-closing-inventory/stdout.original")
        except BaseException as error:
            result["errors"].append("device:" + type(error).__name__ + ":" + str(error)[:500])
        finally:
            if result["errors"]: result["status"] = "FAIL"
            record(self.folder / "device-cleanup.original.json", result)
        require(not result["errors"], "OWNED_DEVICE_CLOSURE_FAILED")

    def runtime_case(self):
        nonce = self.plan["runNonce"]; prefix = "case-" + nonce
        reset = ("CHERRI-COHORT-RESET-" + nonce + "-" + uuid.uuid4().hex).encode()
        reset_path = self.folder / (prefix + "-reset-request.original.txt")
        original(reset_path, reset)
        self.capture("clipboard-reset", [sys.executable, "-I", "-B", "-c",
            caller.PBCOPY_EXEC, self.device, str(reset_path)], 25)
        _, observed_reset, _ = self.capture("clipboard-reset-readback",
            ["/usr/bin/xcrun", "simctl", "pbpaste", self.device], 25)
        observed_path = self.folder / (prefix + "-reset-observed.original.txt")
        original(observed_path, observed_reset)
        observation.validate_reset(reset, observed_reset, nonce)
        command_id = "runtime-original-" + nonce
        seed_path = self.input_root / "runtime-input.original.utf8"
        seed = {"mode": "none", "original": None}
        if self.selected["packet"]["requirement"] == "FN04":
            require(read(seed_path) == ("CHERRI-CALLER-" + nonce).encode("utf-8"), "D53_ACTUAL_FN04_UTF8_INPUT")
            seed = {"mode": "utf8-text", "original": self.local_pin(seed_path)}
        workflow_originals = {}
        for role in self.roles:
            workflow_originals[role] = {
                "unsignedOriginal": self.local_pin(self.workflows[role]["unsigned"]),
                "importReceiptOriginal": self.local_pin(self.folder /
                    (self.import_contexts[role]["phaseId"] + "-new-record.original.json"))}
        root_originals = workflow_originals[self.selected["rootRole"]]
        request = {"schema": "cherri-ios-stored-dedicated53-engine-request/1",
            "runNonce": nonce, "caseId": self.plan["caseKey"], "deviceUdid": self.device,
            "compilerSource": self.plan["compilerSource"]["commitSha"],
            "controllerCommitSha": self.plan["controllerCommitSha"], "commandId": command_id,
            "workflowUUID": self.context["workflowUUID"], "shortcutName": self.context["name"],
            "runDirectory": str(self.folder), "unsignedOriginal": root_originals["unsignedOriginal"],
            "importReceiptOriginal": root_originals["importReceiptOriginal"],
            "inputSeed": seed, "context": self.context,
            "workflowRegistryOriginal": self.local_pin(self.folder / "workflow-registry.original.json"),
            "workflowOriginals": workflow_originals}
        request_path = self.folder / (prefix + "-engine-request.original.json"); record(request_path, request)
        displays = ["M02_NOISE"] if self.plan["caseKey"] in replay.SHOWRESULT_CASES else []
        ui_request = {"schema": "cherri-native-complete-ui-request/1", "runNonce": nonce,
            "shortcutName": self.context["name"], "deviceUdid": self.device,
            "executionProtocol": dedicated.PROTOCOL, "expectedDisplays": displays, "menuChoices": [],
            "progressFile": "native-progress-" + command_id + ".json"}
        record(self.folder / ("runtime-observation-" + command_id + ".json"), ui_request)
        record(self.folder / (prefix + "-runtime-claim.original.json"), {
            "schema": "cherri-dedicated53-dispatch-claim/1", "ordinal": 1,
            "invocationId": command_id, "context": self.context,
            "request": self.local_pin(request_path), "formalAcceptanceGranted": False})
        self.engine = self.folder / ("native-engine-" + nonce)
        require(not self.engine.exists(), "CREATE_ONLY_NATIVE_ENGINE")
        started_at, started_uptime = library.now(), time.monotonic()
        argv = ["/usr/bin/env",
            "SIMCTL_CHILD_CHERRI_NATIVE_ENGINE_REQUEST=" + str(request_path),
            "SIMCTL_CHILD_CHERRI_NATIVE_ENGINE_REQUEST_SHA256=" + sha(read(request_path)),
            "/usr/bin/xcrun", "simctl", "launch", "--terminate-running-process",
            self.device, native.launch.RECEIVER]
        self.caller_entered = True
        try:
            self.capture("actual-stored-engine-launch", argv, 30)
        finally:
            start_file = self.process_folder / "actual-stored-engine-launch/process-started.original.json"
            if start_file.is_file():
                actual = library.strict_json(read(start_file))
                require(type(actual.get("pid")) is int and actual["pid"] > 1, "REAL_RUNTIME_CHILD")
                self.summary["actualRuntimeDispatches"] = 1
                record(self.folder / (prefix + "-actual-launch.original.json"),
                       {"processStarted": self.local_pin(start_file), "ordinal": 1})
        require(self.summary["actualRuntimeDispatches"] == 1, "ACTUAL_RUNTIME_LAUNCH_REQUIRED")
        native.differential.atomic_json(self.folder / "command.json",
            {"id": command_id, "operation": "runtime-observe-original", "shortcutName": self.context["name"]})
        ui = native.differential.wait_file(self.folder / ("ack-" + command_id + ".json"),
                                           PROFILE["uiSeconds"], self.xctest)
        require(ui.get("id") == command_id and ui.get("operation") == "runtime-observe-original"
                and ui.get("outcome") == "ORIGINAL_RUNTIME_AX_AND_TAPS_RETAINED", "ORIGINAL_RUNTIME_UI_CLOSURE")
        terminal = library.strict_json(read(self.engine / "engine-terminal.original.json"))
        require(terminal.get("outcome") == "COMPLETED" and terminal.get("error") is None
                and terminal.get("cancelled") is False, "ACTUAL_NATIVE_ENGINE_TERMINAL")
        self.dispatch = {"ordinal": 1, "invocationId": command_id,
            "startedAt": started_at, "finishedAt": library.now(),
            "startedUptime": started_uptime, "finishedUptime": time.monotonic()}
        record(self.folder / (prefix + "-dispatch.original.json"), self.dispatch)
        self.raw = {"packetExport": self.local_pin(self.input_root / "packet-export.original.json"),
            "canonicalUnsignedArtifact": self.local_pin(self.input_root / "canonical-unsigned.original.shortcut"),
            "canonicalSource": self.local_pin(self.input_root / "canonical-source.original.txt"),
            "nativeTrace": self.local_pin(self.engine / "native-values.original.jsonl"),
            "engineStart": self.local_pin(self.engine / "engine-start.original.json"),
            "engineTerminal": self.local_pin(self.engine / "engine-terminal.original.json"),
            "resetRequest": self.local_pin(reset_path), "resetObserved": self.local_pin(observed_path)}
        if self.selected["packet"]["requirement"] == "FN04":
            self.raw["inputUTF8"] = self.local_pin(seed_path)
            if self.selected["packet"]["caseId"] != "without_functions":
                _, data, _ = self.capture("actual-clipboard", ["/usr/bin/xcrun", "simctl", "pbpaste", self.device], 25)
                p = self.folder / (prefix + "-actual-clipboard.original.txt"); original(p, data)
                self.raw["clipboard"] = self.local_pin(p)
        if self.plan["caseKey"] in replay.SHOWRESULT_CASES:
            self.raw["uiEvents"] = self.local_pin(self.folder /
                (command_id + "-original-runtime-ui/events.original.jsonl"))
        self.library_rows = {}
        for role in self.roles:
            item = self.workflows[role]; expected = self.import_contexts[role]
            closing_dir = self.folder / (expected["phaseId"] + "-library-closing")
            closing = library.observe(self.device_data_path, expected, "after",
                item["unsigned"], item["signed"], closing_dir,
                native_probe_config=self.role_probe(role), empty_target=self.empty_policies[role])
            rows = current_library_rows(self.library_befores[role], closing, expected, self.dispatch,
                                        empty_target=self.empty_policies[role])
            self.library_rows[role] = rows
            record(self.folder / ("library-closing-" + role + ".original.json"), closing)
            role_originals = {"unsignedArtifact": self.local_pin(item["unsigned"]),
                "signedArtifact": self.local_pin(item["signed"]),
                "storedActionsPlist": self.local_pin(self.engine / ("stored-actions-" + role + ".original.plist"))}
            for side, label, observation_dir in (
                ("Before", "before", self.folder / (expected["phaseId"] + "-library-after")),
                ("After", "after", closing_dir)):
                row = rows[label]
                p = self.folder / (prefix + "-" + role + "-library-row-" + label + ".original.json")
                record(p, row); role_originals["libraryRow" + side] = self.local_pin(p)
                blob_name = row["actionsOriginalFile"]
                require(type(blob_name) is str and blob_name ==
                        "record-" + str(row["rowId"]) + "-actions.original.plist",
                        "EXACT_OWNED_LIBRARY_BLOB_NAME")
                role_originals["libraryBlob" + side] = self.local_pin(observation_dir / blob_name)
            self.workflow_originals[role] = role_originals
        self.authenticate_native()

    def authenticate_native(self):
        files = observation.OriginalFiles(self.folder)
        trace = read(self.engine / "native-values.original.jsonl", 64*1024**2)
        observed = dedicated.validate_action_values(trace, context=self.context,
            registry=self.registry, checked_packet=self.selected)
        for role in self.roles:
            replay._stored_workflow(files, self.workflow_originals[role], self.selected["workflows"][role],
                                    self.registry[role], self.library_rows[role])
        start = files.json(self.raw["engineStart"]); terminal = files.json(self.raw["engineTerminal"])
        observation.keys(start, {"schema", "context", "workflowRegistry", "dispatchInvocationId",
            "storedWorkflowUUID", "storedGraphSHA256", "rootFrameId", "input"}, "D53_RAW_ENGINE_START")
        observation.keys(terminal, {"schema", "context", "dispatchInvocationId", "rootFrameId", "outcome",
            "error", "cancelled", "nativeTraceOriginal", "storedActionsOriginals", "finishedUptime"},
            "D53_RAW_ENGINE_TERMINAL")
        root = observed["frames"][observed["rootFrameId"]]
        wanted_stored = {role: self.workflow_originals[role]["storedActionsPlist"] for role in self.roles}
        require(start["schema"] == "cherri-dedicated53-stored-engine-start/1" and
            terminal["schema"] == "cherri-dedicated53-stored-engine-terminal/1" and
            observation.exact(start["context"], self.context) and observation.exact(terminal["context"], self.context) and
            observation.exact(start["workflowRegistry"], self.registry) and
            start["dispatchInvocationId"] == terminal["dispatchInvocationId"] == self.dispatch["invocationId"] and
            start["storedWorkflowUUID"] == self.context["workflowUUID"] and
            start["storedGraphSHA256"] == self.context["storedGraphSHA256"] and
            start["rootFrameId"] == terminal["rootFrameId"] == observed["rootFrameId"] and
            observation.exact(observation.native_value(start["input"]).semantic(), observed["rootInput"]) and
            terminal["outcome"] == "COMPLETED" and terminal["error"] is None and terminal["cancelled"] is False and
            observation.exact(terminal["nativeTraceOriginal"], self.raw["nativeTrace"]) and
            observation.exact(terminal["storedActionsOriginals"], wanted_stored) and
            self.dispatch["startedUptime"] <= root["startUptime"] <= root["finishUptime"] <=
                terminal["finishedUptime"] <= self.dispatch["finishedUptime"], "D53_EXACT_NATIVE_ENGINE_JOIN")
        cleanup = library.strict_json(read(self.engine / "engine-cleanup.original.json"))
        require(cleanup.get("schema") == "cherri-native-stored-engine-cleanup/1" and
            cleanup.get("runNonce") == self.plan["runNonce"] and cleanup.get("complete") is True and
            cleanup.get("errors") == [] and
            {r["frameId"] for r in cleanup["frames"]} == set(observed["frames"]) and
            all(r["errors"] == [] for r in cleanup["frames"]), "NATIVE_OBSERVER_RESTORED")
        keys = {"packetExport", "canonicalUnsignedArtifact", "canonicalSource", "nativeTrace",
                "resetRequest", "resetObserved", "engineStart", "engineTerminal"}
        if self.selected["packet"]["requirement"] == "FN04":
            keys.add("inputUTF8")
            if self.selected["packet"]["caseId"] != "without_functions": keys.add("clipboard")
        if self.plan["caseKey"] in replay.SHOWRESULT_CASES: keys.add("uiEvents")
        observation.keys(self.raw, keys, "D53_REQUIRED_ORIGINAL_CHANNELS")
        if "uiEvents" in self.raw:
            dedicated.validate_ui_sequence(files.read(self.raw["uiEvents"]), files=files,
                context=dict(self.context, shortcutName=self.context["name"]), native=observed,
                expected_displays=("M02_NOISE",), expected_choices=())
        self.summary["runtimeEvidence"] = {"context": self.context, "dispatch": self.dispatch,
            "workflowRegistry": self.registry, "nativeTrace": self.raw["nativeTrace"],
            "frameCount": len(observed["frames"]), "actionInvocations": len(observed["actions"]),
            "raw": self.raw, "workflowOriginals": self.workflow_originals,
            "semanticReplayExecuted": False,
            "nativeObserverCleanup": self.local_pin(self.engine / "engine-cleanup.original.json")}

    def export_case(self):
        require(self.summary["status"] == bundle.OWNER_STATUS and self.summary["error"] is None
                and self.summary["finalizationErrors"] == [] and self.raw and self.library_rows,
                "ONLY_CLOSED_CASE_CAN_EXPORT")
        mapping, pins = self.retained_mapping()
        def pin(path):
            key = str(path); require(key in pins, "RETAINED_ORIGINAL_REQUIRED"); return pins[key]
        raw = {k: pin(self.folder / value["path"]) for k, value in self.raw.items()}
        workflows = {role: {k: pin(self.folder / value["path"]) for k, value in fields.items()}
                     for role, fields in self.workflow_originals.items()}
        require(raw["nativeTrace"] == self.raw["nativeTrace"] and all(
                workflows[role]["storedActionsPlist"] == self.workflow_originals[role]["storedActionsPlist"]
                for role in self.roles), "D53_NATIVE_PIN_PATHS_UNCHANGED")
        originals = {
            "sourceBefore": pin(self.folder / "source-before/snapshot.original.json"),
            "sourceAfter": pin(self.folder / "source-after/snapshot.original.json"),
            "productsBefore": pin(self.folder / "products-before.original.json"),
            "productsAfter": pin(self.folder / "products-after.original.json"),
            "ownerResult": pin(self.root / "result.original.json"),
            "ownerCommand": pin(self.root / "owner-command.original.json"),
            "ownerProcesses": pin(self.root / "all-processes.original.json"),
            "deviceLease": pin(self.folder / "device-lease.original.json"),
            "deviceCleanup": pin(self.folder / "device-cleanup.original.json"),
            "signingReceipt": {role: pin(self.workflows[role]["unsigned"].parent / "signing-receipt.original.json")
                               for role in self.roles},
            "importReceipt": {role: pin(self.folder /
                (self.import_contexts[role]["phaseId"] + "-new-record.original.json")) for role in self.roles},
            "libraryClosing": {role: pin(self.folder / ("library-closing-" + role + ".original.json"))
                               for role in self.roles}}
        observation.keys(originals, replay.OWNER_KEYS, "D53_EXACT_OWNER_ORIGINALS")
        packet = self.selected["packet"]
        exported = {"schema": "cherri-dedicated53-case-export/1",
            "case": {"key": packet["fixtureId"], "requirement": packet["requirement"],
                     "caseId": packet["caseId"], "variantId": "canonical"},
            "context": self.context, "dispatch": self.dispatch, "registry": self.registry,
            "raw": raw, "workflowOriginals": workflows, "ownerOriginals": originals,
            "libraryRows": self.library_rows, "retainedFiles": mapping}
        record(self.root / "case-export.original.json", exported)
        return exported

    def close_inputs(self):
        if self.prepared is None: return
        self.prepared.unchanged()
        signer = self.prepared.manifest["signingPolicy"]["signer"]
        data = read(signer["path"], 64*1024**2)
        require(len(data) == signer["bytes"] and sha(data) == signer["sha256"],
                "SIGNER_CHANGED_BEFORE_CASE_CLOSURE")
        for role in self.roles:
            item = self.workflows[role]
            require(read(item["unsigned"]) == self.selected["workflows"][role]["raw"] and
                    read(item["signed"]) == item["signedBytes"], "EXECUTED_ROLE_PACKET_CHANGED")
        common.close_named_imports(self)
        self.summary["preparedInputsUnchanged"] = True

    def run(self):
        errors = []
        try:
            self.acquire_locks()
            self.bind_tools()
            self.capacity_admission()
            self.start_capacity_watch()
            self.before = binding.source_inventory(self.repo, self.plan["controllerCommitSha"],
                self.folder / "source-before", list(CRITICAL))
            require(self.before["completeTrackedSource"] is True, "FULL_CURRENT_CONTROLLER_SOURCE")
            self.build = harness.bind_build(self.plan, self.before)
            record(self.folder / "build-binding.original.json", self.build)
            self.products_before = native.test_products_inventory(self.build["xctestrun"])
            record(self.folder / "products-before.original.json", self.products_before)
            self.bind_inputs()
            self.sign_case_packet()
            self.select_device()
            self.start_observer()
            self.import_case()
            self.runtime_case()
            self.summary["status"] = "OBSERVATION_ACQUIRED"
        except BaseException as error:
            self.summary["error"] = {"type": type(error).__name__, "message": str(error)[:1200]}
        finally:
            self.stop.set()
            if self.watcher is not None: self.watcher.join(timeout=2)
            # The original bounded XCTest finish always precedes source checks.
            # The reserved closing interval includes its unchanged worst case.
            self.deadline = self.hard_deadline - PROFILE["finalReceiptSeconds"]
            signal.setitimer(signal.ITIMER_REAL, max(0.001, self.hard_deadline - time.monotonic()))
            try:
                with defer_cancellation_signals():
                    native.NativeObservation.finish(self)
            except BaseException as error:
                errors.append("xctest-cleanup:" + type(error).__name__ + ":" + str(error)[:600])
            if self.test_log is not None and not self.test_log.closed:
                self.test_log.close()
            if self.summary["status"] == "OBSERVATION_ACQUIRED":
                try: native.validate_xctest(read(self.folder / "xctest.log"), self.xctest.returncode)
                except BaseException as error:
                    errors.append("xctest-result:" + type(error).__name__ + ":" + str(error)[:600])
            try: self.cleanup_device()
            except BaseException as error:
                errors.append("device-cleanup:" + type(error).__name__ + ":" + str(error)[:600])
            for name, operation in (
                ("source", self.close_source), ("products", self.close_products),
                ("prepared-inputs", self.close_inputs), ("tools", self.close_tools)):
                try:
                    require(time.monotonic() < self.deadline, "CLOSING_RESERVE_EXHAUSTED")
                    operation()
                except BaseException as error:
                    errors.append(name + ":" + type(error).__name__ + ":" + str(error)[:600])
            for handle in reversed(self.locks):
                try: fcntl.flock(handle.fileno(), fcntl.LOCK_UN); handle.close()
                except BaseException as error:
                    errors.append("lock:" + type(error).__name__ + ":" + str(error)[:400])
            if self.latch.reason is not None:
                errors.append("first-interruption:" + self.latch.reason)
            if time.monotonic() >= self.hard_deadline:
                errors.append("whole-owner-deadline")
            self.summary["finalizationErrors"] = errors
            if errors or self.summary["error"] is not None:
                self.summary["status"] = "FAIL"
            elif self.summary["status"] == "OBSERVATION_ACQUIRED":
                self.summary.update(status=bundle.OWNER_STATUS, runtimeObservationAuthenticated=True)
            self.summary.update(firstInterruption=self.latch.reason,
                minimumFreeBytes=self.minimum_free, originalLiveFloorBytes=PROFILE["liveFloorBytes"],
                elapsedSeconds=time.monotonic() - self.started, finishedUTC=library.now(),
                actualDeviceUdid=self.device, privateXCTestResult=str(self.folder / "NativeComplete.xcresult"),
                privateXCResultBodyIndependentlyIntaken=False, semanticReplayExecuted=False)
            processes = {"schema": "cherri-dedicated53-owned-processes/1",
                "captured": [], "sourceBefore": None, "sourceAfter": None,
                "xctestStarted": None, "xctestFinished": None}
            for row in self.summary["processes"]:
                p = self.process_folder / row["label"] / "process.original.json"
                processes["captured"].append(library.strict_json(read(p)))
            for key, relative in (("sourceBefore", "source-before/result.original.json"),
                                  ("sourceAfter", "source-after/result.original.json"),
                                  ("xctestStarted", "xctest-process.started.original.json"),
                                  ("xctestFinished", "xctest-process.finished.original.json")):
                p = self.folder / relative
                if p.is_file(): processes[key] = library.strict_json(read(p))
            # Import UI dispatches use the unchanged dedicated helper and retain
            # their complete capture records separately from capture().
            processes["importDispatch"] = {}
            for role in self.roles:
                phase_id = "import-" + role + "-" + self.plan["runNonce"]
                import_dir = self.folder / ("dispatch-" + phase_id)
                import_receipt = self.folder / ("dispatch-" + phase_id + ".json")
                if import_dir.is_dir():
                    import_originals = {}
                    for p in sorted(import_dir.iterdir()):
                        require(p.is_file() and not p.is_symlink(), "IMPORT_PROCESS_ORIGINAL_KIND")
                        import_originals[p.name] = {"pin": self.local_pin(p)}
                        if p.name.endswith(".json"):
                            import_originals[p.name]["value"] = library.strict_json(read(p))
                    processes["importDispatch"][role] = {"originals": import_originals,
                        "receipt": library.strict_json(read(import_receipt)) if import_receipt.is_file() else None}
            record(self.root / "all-processes.original.json", processes)
            record(self.root / "result.original.json", self.summary)
            if self.summary["status"] == bundle.OWNER_STATUS:
                try:
                    self.case_export = self.export_case()
                except BaseException as error:
                    # The completed owner result remains immutable. Export failure
                    # is a separate refusal; consumers require both exact originals.
                    record(self.root / "export-failure.original.json",
                        {"status": "FAIL_EXPORT", "type": type(error).__name__, "message": str(error)[:1200]})
                    raise
        return self.summary

    def close_source(self):
        if self.before is None: return
        after = binding.source_inventory(self.repo, self.plan["controllerCommitSha"],
            self.folder / "source-after", list(CRITICAL))
        require(after == self.before, "CURRENT_CONTROLLER_SOURCE_CHANGED")
        self.summary["sourceUnchanged"] = True


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--plan", required=True)
    args = parser.parse_args(argv)
    require(signal.getitimer(signal.ITIMER_REAL) == (0.0, 0.0), "NO_FOREIGN_OWNER_TIMER")
    started = time.monotonic()
    latch = base.InterruptionLatch()
    previous = {sig: signal.getsignal(sig) for sig in (signal.SIGALRM, signal.SIGTERM, signal.SIGINT)}
    def interrupted(signum, frame):
        latch.interrupt("DEDICATED53_CASE_SIGNAL_" + str(signum))
    for sig in previous: signal.signal(sig, interrupted)
    signal.setitimer(signal.ITIMER_REAL, WHOLE_SECONDS - FINAL_RESERVE_SECONDS)
    try:
        plan = validate_plan(library.strict_json(read(Path(args.plan), 4 * 1024**2)))
        owner = Dedicated53CaseObservation(plan, started=started, latch=latch)
        result = owner.run()
        result_original = owner.root / "result.original.json"
        export_original = owner.root / "case-export.original.json"
        output = {"schema": "cherri-dedicated53-case-output/1", "status": result["status"], "caseKey": plan["caseKey"],
            "actualRuntimeDispatches": result["actualRuntimeDispatches"],
            "runtimeObservationAuthenticated": result["runtimeObservationAuthenticated"],
            "semanticReplayExecuted": False, "formalAcceptanceGranted": False,
            "ownerResult": dict(bundle.file_pin(result_original), path=str(result_original)),
            "caseExport": (dict(bundle.file_pin(export_original), path=str(export_original))
                           if result["status"] == bundle.OWNER_STATUS else None)}
        print(json.dumps(output))
        return 0 if result["status"] == bundle.OWNER_STATUS else 1
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0)
        for sig, old in previous.items(): signal.signal(sig, old)


if __name__ == "__main__":
    raise SystemExit(main())
