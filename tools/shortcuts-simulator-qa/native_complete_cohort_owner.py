"""One source-bound signed/imported iOS complete-cohort case.

This is a new local controller. It reuses the original import, XCTest, process,
source and typed-value authorities; it does not run the old fixed FN04 case or
claim a GitHub identity. A failed case is never retried or promoted.
"""
from __future__ import annotations
import argparse
import base64
import fcntl
import hashlib
import json
import os
from pathlib import Path
import plistlib
import re
import shutil
import signal
import stat
import subprocess
import sys
import threading
import time
import uuid

import native_caller_input_owner as base
import native_caller_input_observation as caller
import native_complete_cohort_bundle as bundle
import native_complete_cohort_observation as observation
import native_complete_cohort_replay as replay
import native_complete_cohort_semantics as semantics
import native_complete_cohorts as cohorts
import native_complete_harness_build as harness
import native_file_diagnostic_inputs as named_inputs
from simulator_session_recovery import defer_cancellation_signals

native, capture, library, binding = base.native, base.capture, base.library, base.source_binding
require, sha, read, record, original = base.require, base.sha, base.read, base.record, base.original
SCHEMA = bundle.OWNER_SCHEMA
PLAN_SCHEMA = "cherri-native-complete-case-plan/1"
PLAN_KEYS = frozenset(("schema", "repo", "root", "controllerCommitSha", "compilerSource",
    "builtHarnessCommitSha", "buildRoot", "buildResultSHA256", "preparedRoot",
    "preparedManifest", "runId", "runNonce", "caseKey", "devicePolicy",
    "estimatedIncrementalBytes", "pythonExecutableSHA256", "nativeProbeConfig"))
PROFILE = {"schema": "cherri-native-complete-case-profile/1", "wholeSeconds": 1200,
    "finalReserveSeconds": 430, "originalFN04ClosingReserveSeconds": 300,
    "extraClosingReservePurpose": "132s XCTest closure + 115s owned-device closure + 120s source closure + 43s input/product/receipt allowance",
    "cleanupSeconds": 8, "finalReceiptSeconds": 20, "engineSeconds": 30, "uiSeconds": 40,
    "xctestStartupSeconds": 120, "importAckSeconds": 90, "preImportSeconds": 310,
    "receiverInstallSeconds": 90, "liveFloorBytes": native.LIVE_FLOOR_BYTES,
    "ramAdmissionBytes": 2 * 1024**3, "caseOriginalBytes": 256 * 1024**2,
    "parentProfileIsNew": True}
WHOLE_SECONDS = PROFILE["wholeSeconds"]
FINAL_RESERVE_SECONDS = PROFILE["finalReserveSeconds"]
PROJECT = "tools/shortcuts-simulator-qa/XcodeProject/"
CRITICAL = tuple("tools/shortcuts-simulator-qa/" + n for n in
    ("native_complete_cohort_owner.py", "native_complete_cohort_bundle.py",
     "native_complete_harness_build.py", "native_complete_cohort_observation.py",
     "native_complete_cohort_replay.py", "native_complete_cohort_semantics.py",
     "native_complete_cohorts.py", "native_caller_input_owner.py",
     "native_caller_input_observation.py", "shortcut_library_identity.py",
     "native_file_diagnostic_inputs.py", "native_file_diagnostic_protocol.py",
     "source_binding_observation.py", "project_prerequisite_observation.py",
     "simulator_phase_boundary.py", "simulator_session_recovery.py",
     "function_envelope_observer.py", "run_differential_batch.py"))


def validate_plan(value):
    observation.keys(value, PLAN_KEYS, "COMPLETE_CASE_PLAN")
    require(value["schema"] == PLAN_SCHEMA, "COMPLETE_CASE_PLAN_VERSION")
    replay._source_identity(value["compilerSource"])
    for key in ("controllerCommitSha", "builtHarnessCommitSha"):
        require(type(value[key]) is str and re.fullmatch("[0-9a-f]{40}", value[key]), "CASE_SOURCE_IDENTITY")
    for key in ("buildResultSHA256", "pythonExecutableSHA256"):
        require(type(value[key]) is str and re.fullmatch("[0-9a-f]{64}", value[key]), "CASE_SOURCE_PIN")
    require(type(value["runId"]) is str and re.fullmatch("[A-Za-z0-9_-]{1,64}", value["runId"]),
            "LOCAL_RUN_ID")
    require(type(value["runNonce"]) is str and re.fullmatch("[0-9a-f]{32}", value["runNonce"])
            and value["runNonce"] != "0" * 32, "FRESH_CASE_NONCE")
    require(type(value["caseKey"]) is str and 0 < len(value["caseKey"]) <= 512, "CASE_KEY")
    roots = {}
    for key in ("repo", "root", "buildRoot", "preparedRoot"):
        p = Path(value[key])
        require(type(value[key]) is str and value[key].startswith("/Users/m1/")
                and p.is_absolute() and ".." not in p.parts and "\n" not in str(p)
                and len(str(p).encode()) <= 4096, "OWNED_LOCAL_CASE_PATH")
        roots[key] = p
    require(len(set(roots.values())) == 4 and all(a not in b.parents
        for ka, a in roots.items() for kb, b in roots.items() if ka != kb),
        "SEPARATE_CASE_NAMESPACES")
    require(type(value["estimatedIncrementalBytes"]) is int and
            0 < value["estimatedIncrementalBytes"] <= 1024**3, "MEASURED_CASE_ESTIMATE")
    policy = value["devicePolicy"]
    require(type(policy) is dict, "DEVICE_POLICY")
    if policy.get("mode") == "existing-owned":
        observation.keys(policy, {"mode", "record"}, "EXISTING_DEVICE_POLICY")
        observation.keys(policy["record"], base.selection.RECORD_FIELDS, "EXISTING_DEVICE_RECORD")
        require(policy["record"]["sourceCommit"] == value["controllerCommitSha"] and
                policy["record"]["runId"] == value["runId"], "DEVICE_SOURCE_RUN")
    else:
        observation.keys(policy, {"mode", "runtimeId", "deviceTypeIdentifier"}, "NEW_DEVICE_POLICY")
        require(policy["mode"] == "create-only-case-owned" and
                re.fullmatch(r"com\.apple\.CoreSimulator\.SimRuntime\.iOS-27(?:-[0-9]+)+",
                             policy["runtimeId"]) and
                policy["deviceTypeIdentifier"] == "com.apple.CoreSimulator.SimDeviceType.iPhone-16",
                "EXACT_NEW_CASE_DEVICE")
    probe = value["nativeProbeConfig"]
    if probe is not None:
        observation.keys(probe, {"configuration", "buildReceipt"}, "EXACT_NATIVE_MODEL_INPUTS")
        for item in probe.values():
            observation.keys(item, {"path", "bytes", "sha256"}, "NATIVE_MODEL_INPUT_PIN")
            require(Path(item["path"]).is_absolute() and ".." not in Path(item["path"]).parts,
                    "NATIVE_MODEL_ABSOLUTE_INPUT")
    return value


def current_library_rows(before, after, expected, dispatch):
    """Same record/blob across the one run; no count or UUID normalization."""
    b = library.validate_observation(before, expected, "after")
    a = library.validate_observation(after, expected, "after")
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


def named_import_copy(owner, expected, signed):
    """Preserve the signed custody original and copy its bytes under the UI name."""
    raw, _ = named_inputs.current_original(signed, named_inputs.MAX_INPUT_BYTES)
    require(sha(raw) == expected["signedSHA256"], "NAMED_IMPORT_SIGNED_CONTEXT")
    copied = named_inputs.materialize_named_signed_import(signed, expected["expectedName"],
        {"bytes": len(raw), "sha256": expected["signedSHA256"]})
    # Register the copy before retaining its receipt: later failure must still
    # re-read this invocation's original and named file during input closure.
    owner.named_imports.append(copied)
    record(Path(signed).parent / "named-import-copy.original.json", copied)
    return named_inputs.validate_named_signed_import(copied)


def close_named_imports(owner):
    for copied in owner.named_imports:
        named_inputs.validate_named_signed_import(copied)
        receipt = Path(copied["original"]["path"]).parent / "named-import-copy.original.json"
        require(read(receipt) == library.canonical(copied) + b"\n",
                "NAMED_IMPORT_RECEIPT_CHANGED")


def imported_unique(owner, expected, unsigned, signed):
    """Original Add-only import, with the existing optional native-model proof."""
    before_dir = owner.folder / (expected["phaseId"] + "-library-before")
    before = library.observe(owner.device_data_path, expected, "before", unsigned, signed,
                             before_dir, native_probe_config=owner.native_probe)
    library.admit_absence(before, expected)
    import_copy = named_import_copy(owner, expected, signed)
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
                            after_dir, native_probe_config=owner.native_probe)
    receipt = library.bind_new_record(before, after, expected, dispatched)
    record(owner.folder / (expected["phaseId"] + "-new-record.original.json"), receipt)
    return receipt, after


class CompleteCaseObservation(base.NativeCallerObservation):
    """New case lifecycle; unchanged helpers retain their original local bounds."""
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

    def local_pin(self, path):
        path = Path(path)
        return bundle.pin(read(path, 64 * 1024 * 1024), path.relative_to(self.folder).as_posix())

    def owned_pin(self, path):
        path = Path(path)
        return bundle.pin(read(path, 64 * 1024 * 1024),
                          "owners/" + self.plan["runNonce"] + "/" + path.relative_to(self.root).as_posix())

    def capture(self, label, argv, seconds, *, require_pass=True, closing=False):
        """Same capture, explicit full cleanup allowance and closing reservation."""
        if not closing: self.check_capacity()
        require(time.monotonic() + 8 < self.deadline, "CASE_EXECUTION_RESERVE")
        end = min(self.deadline - 8, time.monotonic() + seconds)
        folder = self.process_folder / label; folder.mkdir(mode=0o700)
        observed, details, last = None, None, {}
        def journal(event, value):
            last.clear(); last.update(value)
            record(folder / ("process-" + event + ".original.json"), value)
        try:
            with (folder / "stdout.original").open("xb") as out, (folder / "stderr.original").open("xb") as err:
                observed, details = capture.capture(argv, max(0, end - time.monotonic()),
                    output=out, error_output=err, execution_deadline=end,
                    hard_deadline=end + 8, journal=journal)
        finally:
            receipt = {"argv": argv, "observation": observed, "details": details or last,
                "firstInterruption": self.latch.reason, "declaredChildSeconds": seconds,
                "executionDeadlineMonotonic": end, "cleanupDeadlineMonotonic": end + 8}
            p = record(folder / "process.original.json", receipt)
            self.summary["processes"].append({"label": label, "receipt": p})
        require(details and details.get("cleanupParentReaped") is True and
                details.get("groupPresentAfterCleanup") is False, "OWNED_PROCESS_CLEANUP")
        require(all(details.get(k, {}).get("eof") is True and not details[k].get("overflow")
                    for k in ("stdout", "stderr")), "COMPLETE_OWNED_STREAMS")
        if require_pass:
            require(observed["result"] == "PASS" and observed["exitCode"] == 0, "CASE_PROCESS_" + label)
        if not closing: self.check_capacity()
        return observed, read(folder / "stdout.original"), read(folder / "stderr.original")

    def capacity_admission(self):
        free = self.check_capacity()
        require(free >= PROFILE["liveFloorBytes"] + self.plan["estimatedIncrementalBytes"],
                "ORIGINAL_LIVE_FLOOR_PLUS_MEASURED_INCREMENT")
        _, raw, _ = self.capture("memory-admission", ["/usr/bin/vm_stat"], 5)
        page = int(re.search(rb"page size of ([0-9]+) bytes", raw).group(1))
        fields = {}
        for line in raw.decode().splitlines()[1:]:
            if ":" in line:
                k, v = line.split(":", 1); v = v.strip().rstrip(".")
                if v.isdigit(): fields[k] = int(v)
        available = sum(fields[k] for k in ("Pages free", "Pages inactive", "Pages speculative")) * page
        require(available >= PROFILE["ramAdmissionBytes"], "NATIVE_RAM_ADMISSION")
        self.summary["capacityAdmission"] = {"freeBytes": free, "estimatedIncrementalBytes":
            self.plan["estimatedIncrementalBytes"], "originalLiveFloorBytes": PROFILE["liveFloorBytes"],
            "availableMemoryEstimateBytes": available}

    def bind_tools(self, closing=False):
        python = read(Path(sys.executable).resolve(), 64*1024**2)
        require(sha(python) == self.plan["pythonExecutableSHA256"], "ACTUAL_CASE_PYTHON_BYTES")
        value = {"pythonExecutable": {"path": str(Path(sys.executable).resolve()),
            "bytes": len(python), "sha256": sha(python)}, "qualifiedSourceHelpers": {}}
        for name, expected in harness.HELPERS.items():
            data = read(self.repo / name, 2*1024**2)
            require(sha(data) == expected, "UNCHANGED_ORIGINAL_CASE_HELPER")
            value["qualifiedSourceHelpers"][name] = {"bytes": len(data), "sha256": sha(data)}
        record(self.folder / ("tools-after.original.json" if closing else "tools-before.original.json"), value)
        if closing:
            require(value == self.tools_before, "CASE_PYTHON_HELPERS_CHANGED")
            self.summary["toolsUnchanged"] = True
        else:
            self.tools_before = value

    def bind_inputs(self):
        self.prepared = bundle.PreparedInputs(self.plan["preparedRoot"], self.plan["preparedManifest"],
                                              self.plan["compilerSource"])
        self.selected = self.prepared.case(self.plan["caseKey"])
        if self.selected["variant"]["group"] == "signing":
            require(self.plan["devicePolicy"]["mode"] == "create-only-case-owned",
                    "FIXED_SIGNING_NAME_REQUIRES_FRESH_CASE_LIBRARY")
        p = self.folder / ("case-" + self.plan["runNonce"] + "-inputs"); p.mkdir(mode=0o700)
        original(p / "canonical-export.original.json", self.selected["export"].original_json)
        original(p / "packet-export.original.json", self.selected["packetOriginal"])
        self.unsigned, self.signed = p / "unsigned.original.shortcut", p / "signed.original.shortcut"
        original(self.unsigned, self.selected["unsigned"])
        if self.selected["signed"] is not None:
            original(self.signed, self.selected["signed"])
            self.signed_pin = bundle.file_pin(self.signed)
        record(p / "signing-selection.derived.json", self.selected["signature"])
        if self.selected["input"] is not None:
            original(p / "runtime-input.original", self.selected["input"])
        probe = self.plan["nativeProbeConfig"]
        if probe is not None:
            blobs = {}
            for key in ("configuration", "buildReceipt"):
                item = probe[key]; data = read(item["path"], 65536)
                require(len(data) == item["bytes"] and sha(data) == item["sha256"], "NATIVE_PROBE_PIN")
                blobs[key] = data
                original(p / ("native-probe-" + key + ".original.json"), data)
            self.native_probe = library.native_probe_configuration(blobs["configuration"], blobs["buildReceipt"])
            # NativeActionModelProbe consumes the original configuration path;
            # no globals or old qualified resource profile are changed here.
            self.native_probe = Path(probe["configuration"]["path"])

    def sign_case_packet(self):
        if self.selected["export"].group == "signing":
            require(self.selected["signed"] is not None and self.signed_pin is not None,
                    "UNCHANGED_ORIGINAL_LIVE_SIGNING_REQUIRED")
            return
        policy = self.prepared.manifest["signingPolicy"]
        signer = Path(policy["signer"]["path"])
        before = read(signer, 64*1024**2)
        require(len(before) == policy["signer"]["bytes"] and sha(before) == policy["signer"]["sha256"],
                "ACTUAL_PINNED_SHORTCUTS_SIGNER")
        require(not self.signed.exists() and read(self.unsigned) == self.selected["unsigned"],
                "FRESH_EXACT_SIGNING_TARGET")
        argv = [str(signer), "sign", "--mode", "anyone",
                "--input", str(self.unsigned), "--output", str(self.signed)]
        self.capture("sign-original-packet", argv, 120)
        signed = read(self.signed, 16*1024**2)
        require(len(signed) >= 16 and signed.startswith(b"AEA1") and any(signed[4:]) and
                read(self.unsigned) == self.selected["unsigned"] and
                read(signer, 64*1024**2) == before, "ACTUAL_UNCHANGED_SIGNED_PACKET")
        self.selected["signed"] = signed
        self.signed_pin = bundle.file_pin(self.signed)
        record(self.unsigned.parent / "signing-receipt.original.json",
            {"schema": "cherri-native-complete-case-signing/1", "status": "SIGNED_ORIGINAL",
             "compilerSource": self.plan["compilerSource"], "controllerCommitSha": self.plan["controllerCommitSha"],
             "runId": self.plan["runId"], "runNonce": self.plan["runNonce"], "caseKey": self.plan["caseKey"],
             "packetToken": self.prepared.manifest["packetToken"], "workflowName": self.selected["name"],
             "method": policy["method"], "argv": argv, "signer": policy["signer"],
             "declaredChildSeconds": 120, "unsigned": self.local_pin(self.unsigned),
             "signed": self.local_pin(self.signed),
             "process": self.local_pin(self.process_folder / "sign-original-packet/process.original.json"),
             "signerBefore": {"bytes": len(before), "sha256": sha(before)},
             "signerAfter": {"bytes": len(before), "sha256": sha(before)},
             "compilePerformed": False, "formalAcceptanceGranted": False})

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
            name = "Cherri-Complete-" + self.plan["runNonce"]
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
            {"schema": "cherri-native-complete-device-lease/1", "record": self.device_record,
             "selection": selected, "createdByThisCase": self.created_device,
             "initialState": self.initial_device_state, "caseNonce": self.plan["runNonce"]})
        self.capture("session-pre-import", [sys.executable, "-B",
            str(self.repo / "tools/shortcuts-simulator-qa/simulator_phase_boundary.py"),
            "--repo", str(self.repo), "--root", str(self.folder / "session-pre-import"),
            "--udid", self.device, "--source-sha", self.plan["controllerCommitSha"],
            "--run-id", self.plan["runId"], "--attempt", "1",
            "--fixture-id", "complete-" + self.plan["runNonce"], "--phase", "pre-import"], 310)

    def start_observer(self):
        argv = ["/usr/bin/xcodebuild", "test-without-building", "-xctestrun", self.build["xctestrun"],
            "-destination", "platform=iOS Simulator,id=" + self.device,
            "-parallel-testing-enabled", "NO", "-only-testing:" + native.TEST,
            "-resultBundlePath", str(self.folder / "NativeComplete.xcresult")]
        env = os.environ.copy(); env["TEST_RUNNER_CHERRI_QA_DIFF_RUN_DIR"] = str(self.folder)
        self.test_log = (self.folder / "xctest.log").open("x")
        with defer_cancellation_signals():
            self.xctest = subprocess.Popen(argv, stdout=self.test_log, stderr=subprocess.STDOUT,
                stdin=subprocess.DEVNULL, env=env, start_new_session=True)
            record(self.folder / "xctest-process.started.original.json",
                {"argv": argv, "pid": self.xctest.pid, "pgid": os.getpgid(self.xctest.pid),
                 "startedUTC": library.now(), "startupTimeoutSeconds": 120,
                 "wholeOwnerSeconds": WHOLE_SECONDS, "privateResultBundle": str(self.folder / "NativeComplete.xcresult")})
        ready = native.differential.wait_file(self.folder / "ready.json", 120, self.xctest)
        require(ready == {"ready": True}, "ORIGINAL_XCTEST_READY")
        self.capture("receiver-install", ["/usr/bin/xcrun", "simctl", "install",
                     self.device, self.build["receiverApp"]], 90)
        _, raw, _ = self.capture("receiver-app-container", ["/usr/bin/xcrun", "simctl",
                     "get_app_container", self.device, native.launch.RECEIVER, "app"], 25)
        self.installed_receiver = Path(raw.decode().strip())
        identity = native.differential.receiver_image_identity(Path(self.build["receiverApp"]),
                                                               self.installed_receiver)
        record(self.folder / "receiver-image-identity.original.json", identity)
        require(identity["outcome"] == "MATCH", "INSTALLED_RECEIVER_IMAGE")
        self.capture("receiver-fresh-launch", ["/usr/bin/xcrun", "simctl", "launch",
                     "--terminate-running-process", self.device, native.launch.RECEIVER], 60)
        _, raw, _ = self.capture("receiver-data-container", ["/usr/bin/xcrun", "simctl",
                     "get_app_container", self.device, native.launch.RECEIVER, "data"], 25)
        self.documents = native.launch.owned_root(Path(raw.decode().strip()) / "Documents")
        self.admission_verified = True

    def start_capacity_watch(self):
        def watch():
            while not self.stop.wait(1):
                try:
                    self.check_capacity()
                    total = 0
                    for directory, dirs, files in os.walk(self.root, followlinks=False):
                        require(len(dirs) + len(files) <= 10000, "CASE_DIRECTORY_BOUND")
                        for name in files:
                            p = Path(directory) / name
                            try: st = p.lstat()
                            except FileNotFoundError:
                                # Only generated transient XCTest files can disappear.
                                require("NativeComplete.xcresult" in p.parts, "CASE_ORIGINAL_DISAPPEARED")
                                continue
                            require(stat.S_ISREG(st.st_mode) and not p.is_symlink(), "CASE_SPECIAL_FILE")
                            total += st.st_size
                            require(total <= PROFILE["caseOriginalBytes"], "CASE_ORIGINAL_BYTE_BOUND")
                    log = self.folder / "xctest.log"
                    require(not log.exists() or log.stat().st_size <= native.MAX_ORIGINAL,
                            "ORIGINAL_XCTEST_LOG_BOUND")
                except BaseException as error:
                    self.capacity_reason = type(error).__name__ + ":" + str(error)
                    os.kill(os.getpid(), signal.SIGTERM)
                    return
        self.watcher = threading.Thread(target=watch, daemon=True)
        self.watcher.start()

    def acquire_locks(self):
        state = Path("/Users/m1/.local/state/mac-storage")
        paths = [(state / "maintenance.lock", fcntl.LOCK_SH),
                 (Path("/Users/m1/caches/.scaleway-cache-maintenance.lock"), fcntl.LOCK_SH),
                 (state / "locks" / (sha(str(self.repo).encode())[:24] + ".workspace.lock"), fcntl.LOCK_EX)]
        for path, mode in paths:
            require(path.exists() and not path.is_symlink(), "EXISTING_STORAGE_LOCK_REQUIRED")
            handle = path.open("r+")
            try: fcntl.flock(handle.fileno(), mode | fcntl.LOCK_NB)
            except BaseException:
                handle.close(); raise
            self.locks.append(handle)
        record(self.root / "locks.original.json",
               [{"path": str(p), "mode": "SH" if m == fcntl.LOCK_SH else "EX"} for p, m in paths])

    def import_case(self):
        expected = {"schema": library.CONTEXT_SCHEMA, "runId": self.plan["runId"],
            "runNonce": self.plan["runNonce"], "deviceUdid": self.device,
            "phaseId": "import-" + self.plan["runNonce"], "expectedName": self.selected["name"],
            "compilerCommitSha": self.plan["compilerSource"]["commitSha"],
            "builtHarnessCommitSha": self.plan["builtHarnessCommitSha"],
            "controllerCommitSha": self.plan["controllerCommitSha"],
            "unsignedSHA256": sha(self.selected["unsigned"]),
            "signedSHA256": self.signed_pin["sha256"]}
        if self.native_probe is not None:
            expected[library.NATIVE_PROBE_CONTEXT_KEY] = self.plan["nativeProbeConfig"]["configuration"]["sha256"]
        self.import_context = library.context(expected)
        record(self.folder / "import-context.original.json", self.import_context)
        self.import_receipt, self.library_before = imported_unique(
            self, self.import_context, self.unsigned, self.signed)
        row = self.import_receipt["nativeRecord"]
        self.context = {"compilerCommitSha": expected["compilerCommitSha"],
            "compilerTreeSha": self.plan["compilerSource"]["treeSha"],
            "sourceReceiptSHA256": self.plan["compilerSource"]["sourceReceiptSHA256"],
            "builtHarnessCommitSha": self.plan["builtHarnessCommitSha"],
            "controllerCommitSha": self.plan["controllerCommitSha"],
            "runId": self.plan["runId"], "runNonce": self.plan["runNonce"],
            "deviceUdid": self.device, "deviceRuntimeIdentifier": self.device_record["runtimeId"],
            "phaseId": expected["phaseId"], "fixtureId": self.plan["caseKey"],
            "name": expected["expectedName"], "workflowUUID": row["workflowUUID"],
            "unsignedSHA256": expected["unsignedSHA256"], "signedSHA256": expected["signedSHA256"],
            "storedGraphSHA256": row["actionsTypedSHA256"],
            "executionProtocol": "ios-imported-workflow-engine/1", "platform": "iOS",
            "signedImportExercised": True, "construction": "actual-signed-imported-stored-workflow",
            "macOSDiagnostic": False, "receiverSelfTest": False}
        observation.keys(self.context, replay.CONTEXT_KEYS, "COMPLETE_ACTUAL_CONTEXT")
        record(self.folder / "native-context.original.json", self.context)

    def runtime_case(self):
        nonce = self.plan["runNonce"]
        prefix = "case-" + nonce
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
        mode = self.selected["variant"]["inputContract"]["mode"]
        seed_path = self.unsigned.parent / "runtime-input.original"
        seed = {"mode": "none", "original": None}
        if self.selected["input"] is not None:
            seed = {"mode": "png-image" if mode == "recorded-original-image-input" else "dictionary-json",
                    "original": self.local_pin(seed_path)}
        request = {"schema": "cherri-ios-stored-workflow-engine-request/1",
            "runNonce": nonce, "caseId": self.plan["caseKey"], "deviceUdid": self.device,
            "compilerSource": self.plan["compilerSource"]["commitSha"],
            "controllerCommitSha": self.plan["controllerCommitSha"], "commandId": command_id,
            "workflowUUID": self.context["workflowUUID"], "shortcutName": self.selected["name"],
            "runDirectory": str(self.folder), "unsignedOriginal": self.local_pin(self.unsigned),
            "importReceiptOriginal": self.local_pin(self.folder /
                (self.import_context["phaseId"] + "-new-record.original.json")),
            "inputSeed": seed, "context": self.context}
        request_path = self.folder / (prefix + "-engine-request.original.json")
        record(request_path, request)
        displays = self.selected["export"].record["expectedDisplays"] if self.selected["export"].group == "loops" else []
        ui_request = {"schema": "cherri-native-complete-ui-request/1", "runNonce": nonce,
            "shortcutName": self.context["name"], "deviceUdid": self.device,
            "executionProtocol": self.context["executionProtocol"], "expectedDisplays": displays,
            "menuChoices": self.selected["variant"]["menuSelections"],
            "progressFile": "native-progress-" + command_id + ".json"}
        record(self.folder / ("runtime-observation-" + command_id + ".json"), ui_request)
        record(self.folder / (prefix + "-runtime-claim.original.json"), {
            "schema": "cherri-native-complete-dispatch-claim/1", "ordinal": 1,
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
        self.raw = {"canonicalExport": self.local_pin(self.unsigned.parent / "canonical-export.original.json"),
            "packetExport": self.local_pin(self.unsigned.parent / "packet-export.original.json"),
            "unsignedArtifact": self.local_pin(self.unsigned), "signedArtifact": self.local_pin(self.signed),
            "nativeTrace": self.local_pin(self.engine / "native-values.original.jsonl"),
            "engineStart": self.local_pin(self.engine / "engine-start.original.json"),
            "engineTerminal": self.local_pin(self.engine / "engine-terminal.original.json"),
            "storedActionsPlist": self.local_pin(self.engine / "stored-actions.original.plist"),
            "resetRequest": self.local_pin(reset_path), "resetObserved": self.local_pin(observed_path)}
        raw_keys = replay._case_raw_keys(self.selected["export"], self.selected["variant"],
                                         self.context["executionProtocol"])
        if "clipboard" in raw_keys:
            _, data, _ = self.capture("actual-clipboard", ["/usr/bin/xcrun", "simctl", "pbpaste", self.device], 25)
            p = self.folder / (prefix + "-actual-clipboard.original.txt"); original(p, data)
            self.raw["clipboard"] = self.local_pin(p)
        if "inputJSON" in raw_keys:
            self.raw["inputJSON"] = self.local_pin(seed_path)
        if "uiEvents" in raw_keys:
            p = self.folder / (command_id + "-original-runtime-ui/events.original.jsonl")
            self.raw["uiEvents"] = self.local_pin(p)
        closing_dir = self.folder / (self.import_context["phaseId"] + "-library-closing")
        closing = library.observe(self.device_data_path, self.import_context, "after",
            self.unsigned, self.signed, closing_dir, native_probe_config=self.native_probe)
        self.library_rows = current_library_rows(self.library_before, closing, self.import_context, self.dispatch)
        record(self.folder / "library-closing.original.json", closing)
        for side, label, observation_dir in (
            ("Before", "before", self.folder / (self.import_context["phaseId"] + "-library-after")),
            ("After", "after", closing_dir)):
            row = self.library_rows[label]
            p = self.folder / (prefix + "-library-row-" + label + ".original.json")
            record(p, row); self.raw["libraryRow" + side] = self.local_pin(p)
            blob_name = row["actionsOriginalFile"]
            require(type(blob_name) is str and blob_name == "record-" + str(row["rowId"]) + "-actions.original.plist",
                    "EXACT_OWNED_LIBRARY_BLOB_NAME")
            blob = observation_dir / blob_name
            self.raw["libraryBlob" + side] = self.local_pin(blob)
        self.authenticate_native(raw_keys)

    def shared_original(self, raw, suffix):
        require(type(suffix) is str and re.fullmatch("[A-Za-z0-9_.-]{1,80}", suffix), "SHARED_SUFFIX")
        folder = self.folder / "shared" / sha(raw); folder.mkdir(parents=True, mode=0o700, exist_ok=True)
        p = folder / suffix
        if p.exists(): require(read(p, 64 * 1024**2) == raw, "SHARED_ORIGINAL_COLLISION")
        else: original(p, raw)
        return self.local_pin(p)

    def provider_projection(self, observed):
        """Deterministic projection; complete raw native provider files stay retained."""
        facts = library.strict_json(read(self.engine / "provider-registration.original.json"))
        final = library.strict_json(read(self.engine / "provider-final.original.json"))
        provider_keys = {"schema", "definitionAuthority", "definitionTemplates", "registrations",
                         "invocationCount", "observationErrors", "observationErrorsDropped"}
        observation.keys(facts, provider_keys, "EXACT_INITIAL_PROVIDER_FACTS")
        observation.keys(final, provider_keys, "EXACT_FINAL_PROVIDER_FACTS")
        require(facts["schema"] == final["schema"] == "cherri-native-original-provider-implementation/2" and
                facts["definitionAuthority"] == final["definitionAuthority"] and
                facts["definitionTemplates"] == final["definitionTemplates"] and
                type(facts["invocationCount"]) is int and facts["invocationCount"] == 0 and
                facts["observationErrors"] == [] and type(facts["observationErrorsDropped"]) is int and
                facts["observationErrorsDropped"] == 0 and facts["registrations"] ==
                final["registrations"] and final.get("observationErrors") == []
                and type(final.get("observationErrorsDropped")) is int
                and final["observationErrorsDropped"] == 0, "ACTUAL_PROVIDER_REGISTRATION_CLOSURE")
        wanted = set(cohorts.original_providers(self.selected["export"]))
        selected = [r for r in facts["registrations"] if r["identifier"] in wanted]
        require(len(selected) == len(wanted) and {r["identifier"] for r in selected} == wanted,
                "EXACT_PROVIDER_REGISTRATIONS")
        source = self.repo / (PROJECT + "ReceiverApp/NativeTestActionProvider.m")
        source_pin = self.shared_original(read(source), "NativeTestActionProvider.m")
        registrations = []
        for row in selected:
            image = row["loadedImage"]
            observation.keys(image, {"path", "platform", "imageUUID", "binarySHA256", "binaryBytes"},
                             "RAW_PROVIDER_IMAGE")
            loaded = Path(image["path"])
            require(loaded.is_absolute() and ".." not in loaded.parts and
                    self.installed_receiver in loaded.parents, "PROVIDER_LOADED_FROM_BOUND_APP")
            relative_image = loaded.relative_to(self.installed_receiver)
            executable = Path(self.build["receiverApp"]) / relative_image
            binary = read(executable, 32 * 1024**2)
            require(read(loaded, 32 * 1024**2) == binary, "ACTUAL_INSTALLED_PROVIDER_IMAGE_BYTES")
            binary_pin = self.shared_original(binary, "provider-receiver.original.macho")
            require(image["platform"] == 7 and type(image["platform"]) is int
                    and image["binarySHA256"] == sha(binary) and image["binaryBytes"] == len(binary),
                    "ACTUAL_PROVIDER_COMPILED_IMAGE")
            registrations.append({"identifier": row["identifier"], "actualClass": row["actualClass"],
                "nativePlatform": "iOS", "implementationSource": source_pin,
                "implementationBinary": binary_pin,
                "loadedImage": {k: image[k] for k in ("path", "platform", "imageUUID", "binarySHA256")}})
        trace = read(self.engine / "provider-invocations.original.jsonl", 64 * 1024**2)
        require(trace.endswith(b"\n"), "COMPLETE_PROVIDER_STREAM")
        rows = [library.strict_json(line) for line in trace.splitlines()]
        require(0 < len(rows) <= 10000, "PROVIDER_INVOCATION_BOUND")
        actions = {r["invocationId"]: r for r in observed["actions"]}
        invocations, ids = [], set()
        for row in rows:
            observation.keys(row, {"schema", "runNonce", "frameId", "invocationId", "actualAction",
                                  "uptime", "processedParameters", "output", "error"}, "RAW_PROVIDER_EVENT")
            action = row["actualAction"]; invocation = row["invocationId"]
            require(row["schema"] == "cherri-native-test-provider-invocation/1"
                    and row["runNonce"] == self.plan["runNonce"] and row["error"] is None
                    and invocation in actions and invocation not in ids, "RAW_PROVIDER_CONTEXT")
            actual = actions[invocation]
            require(action["invocationId"] == invocation and row["frameId"] == actual["frameId"]
                    and all(observation.exact(action[k], actual[k]) for k in
                            ("index", "identifier", "actualClass", "actualUUID"))
                    and actual["identifier"] in wanted
                    and actual["prepareUptime"] <= row["uptime"] <= actual["completionUptime"]
                    and observation.exact(observation.native_value(row["output"]).semantic(), actual["output"]),
                    "RAW_PROVIDER_ACTION_JOIN")
            ids.add(invocation)
            invocations.append({"identifier": actual["identifier"], "actualClass": actual["actualClass"],
                "frameId": row["frameId"], "invocationId": invocation,
                "processedParameters": row["processedParameters"], "output": row["output"]})
        require(ids == {a["invocationId"] for a in observed["actions"] if a["identifier"] in wanted},
                "ALL_ACTUAL_PROVIDER_INVOCATIONS")
        require(type(final.get("invocationCount")) is int and final["invocationCount"] == len(invocations),
                "PROVIDER_NATIVE_COUNT")
        p = self.folder / ("case-" + self.plan["runNonce"] + "-provider-projection.derived.json")
        record(p, {"schema": "cherri-native-original-provider-events/1",
            "runNonce": self.plan["runNonce"], "workflowUUID": self.context["workflowUUID"],
            "registrations": registrations, "invocations": invocations})
        self.summary.setdefault("deterministicProjections", []).append({
            "kind": "provider-shape-only", "output": self.local_pin(p),
            "inputs": [self.local_pin(self.engine / name) for name in
                ("provider-registration.original.json", "provider-invocations.original.jsonl", "provider-final.original.json")]})
        return self.local_pin(p)

    def image_projection(self, rows, observed):
        candidates = [a for a in observed["actions"] if a["identifier"] == "is.workflow.actions.resizeimage"]
        require(len(candidates) == 1, "EXACT_ORIGINAL_IMAGE_ACTION")
        action = candidates[0]
        will = [r["detail"] for r in rows if r["kind"] == "action-will-run" and
                r["detail"]["invocationId"] == action["invocationId"]]
        done = [r["detail"] for r in rows if r["kind"] == "action-completed" and
                r["detail"]["invocationId"] == action["invocationId"]]
        require(len(will) == len(done) == 1, "ACTUAL_IMAGE_ACTION_EVENTS")
        def descriptor(value):
            leaves = []
            def visit(v):
                if type(v) is dict:
                    if v.get("kind") == "UIIMAGE_CGIMAGE": leaves.append(v)
                    else:
                        for child in v.values(): visit(child)
                elif type(v) is list:
                    for child in v: visit(child)
            observation.native_value(value); visit(value)
            require(leaves and all(observation.exact(v, leaves[0]) for v in leaves), "UNIQUE_NATIVE_IMAGE")
            image = leaves[0]; pin = image["pngOriginal"]
            return {"nativeClass": image["nativeClass"], "pixelWidth": image["pixelWidth"],
                "pixelHeight": image["pixelHeight"], "encodedBytes": pin["bytes"],
                "encodedSHA256": pin["sha256"], "originalPin": pin}
        incoming, outgoing = will[0]["input"], done[0]["output"]
        p = self.folder / ("case-" + self.plan["runNonce"] + "-image-projection.derived.json")
        record(p, {"schema": "cherri-native-original-image-event/1", "runNonce": self.plan["runNonce"],
            "workflowUUID": self.context["workflowUUID"], "frameId": action["frameId"],
            "invocationId": action["invocationId"], "input": descriptor(incoming),
            "output": descriptor(outgoing), "nativeInput": incoming, "nativeOutput": outgoing})
        self.summary.setdefault("deterministicProjections", []).append({
            "kind": "actual-resize-invocation-shape-only", "output": self.local_pin(p),
            "inputs": [self.raw["nativeTrace"]]})
        return self.local_pin(p)

    def authenticate_native(self, raw_keys):
        original_actions = plistlib.loads(self.selected["unsigned"])["WFWorkflowActions"]
        points = {}
        for i, action in enumerate(original_actions):
            parameters = action.get("WFWorkflowActionParameters", {})
            points[str(i)] = {"index": i, "identifier": action["WFWorkflowActionIdentifier"],
                "parametersPresent": "WFWorkflowActionParameters" in action,
                "uuidPresent": "UUID" in parameters, "uuid": parameters.get("UUID", "")}
        trace = read(self.engine / "native-values.original.jsonl", 64 * 1024**2)
        observed = observation.validate_action_values(trace, context=self.context,
            action_points=points, actions=original_actions)
        files = observation.OriginalFiles(self.folder)
        replay._stored_library(files, self.raw, self.selected["unsigned"], self.context,
                               {"libraryRows": self.library_rows})
        replay._image_originals(files, observed)
        replay._original_input_mode(self.selected["variant"], observed)
        start = files.json(self.raw["engineStart"]); terminal = files.json(self.raw["engineTerminal"])
        observation.keys(start, {"schema", "context", "dispatchInvocationId", "storedWorkflowUUID",
            "storedGraphSHA256", "rootFrameId", "input"}, "RAW_ENGINE_START")
        observation.keys(terminal, {"schema", "context", "dispatchInvocationId", "rootFrameId", "outcome",
            "error", "cancelled", "nativeTraceOriginal", "storedActionsOriginal", "finishedUptime"},
            "RAW_ENGINE_TERMINAL")
        root = observed["frames"][observed["rootFrameId"]]
        require(start["schema"] == "cherri-native-stored-engine-start/1" and
            terminal["schema"] == "cherri-native-stored-engine-terminal/1" and
            observation.exact(start["context"], self.context) and observation.exact(terminal["context"], self.context) and
            start["dispatchInvocationId"] == terminal["dispatchInvocationId"] == self.dispatch["invocationId"] and
            start["storedWorkflowUUID"] == self.context["workflowUUID"] and
            start["storedGraphSHA256"] == self.context["storedGraphSHA256"] and
            start["rootFrameId"] == terminal["rootFrameId"] == observed["rootFrameId"] and
            observation.exact(observation.native_value(start["input"]).semantic(), observed["rootInput"]) and
            terminal["outcome"] == "COMPLETED" and terminal["error"] is None and terminal["cancelled"] is False and
            observation.exact(terminal["nativeTraceOriginal"], self.raw["nativeTrace"]) and
            observation.exact(terminal["storedActionsOriginal"], self.raw["storedActionsPlist"]) and
            self.dispatch["startedUptime"] <= root["startUptime"] <= root["finishUptime"] <=
                terminal["finishedUptime"] <= self.dispatch["finishedUptime"], "EXACT_NATIVE_ENGINE_JOIN")
        cleanup = library.strict_json(read(self.engine / "engine-cleanup.original.json"))
        require(cleanup.get("schema") == "cherri-native-stored-engine-cleanup/1" and
            cleanup.get("runNonce") == self.plan["runNonce"] and cleanup.get("complete") is True and
            cleanup.get("errors") == [] and
            {r["frameId"] for r in cleanup["frames"]} == set(observed["frames"]) and
            all(r["errors"] == [] for r in cleanup["frames"]), "NATIVE_OBSERVER_RESTORED")
        if "resultUTF8" in raw_keys:
            value = semantics.transport(observed["finalOutput"])
            require(value["kind"] == "Text" and type(value["value"]) is str, "ACTUAL_FINAL_TEXT")
            p = self.folder / ("case-" + self.plan["runNonce"] + "-result.derived.utf8")
            original(p, value["value"].encode()); self.raw["resultUTF8"] = self.local_pin(p)
            self.summary.setdefault("deterministicProjections", []).append({
                "kind": "UTF8-from-actual-root-frame-output", "output": self.raw["resultUTF8"],
                "inputs": [self.raw["nativeTrace"]], "rootFrameId": observed["rootFrameId"]})
        if "providerTrace" in raw_keys:
            self.raw["providerTrace"] = self.provider_projection(observed)
        if "imageTrace" in raw_keys:
            rows = [library.strict_json(line) for line in trace.splitlines()]
            self.raw["imageTrace"] = self.image_projection(rows, observed)
        require(set(self.raw) == raw_keys, "EXACT_REQUIRED_CHANNELS")
        replay._original_auxiliary(files, self.raw, self.selected["export"], self.selected["variant"], self.context)
        if "uiEvents" in self.raw:
            observation.validate_ui_sequence(files.read(self.raw["uiEvents"]), files=files,
                context=dict(self.context, shortcutName=self.context["name"]), native=observed,
                expected_displays=tuple(self.selected["export"].record["expectedDisplays"])
                    if self.selected["export"].group == "loops" else (),
                expected_choices=tuple(self.selected["variant"]["menuSelections"]))
        self.summary["runtimeEvidence"] = {"context": self.context, "dispatch": self.dispatch,
            "nativeTrace": self.raw["nativeTrace"], "frameCount": len(observed["frames"]),
            "actionInvocations": len(observed["actions"]), "raw": self.raw,
            "semanticReplayExecuted": False, "nativeObserverCleanup": self.local_pin(
                self.engine / "engine-cleanup.original.json")}

    def cleanup_device(self):
        """Restore only this recorded UDID; cleanup is not skipped by source failure."""
        result = {"schema": "cherri-native-complete-device-cleanup/1",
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

    def retained_mapping(self):
        """Raw internal pins stay exact; other originals share their exact SHA256."""
        result, path_to_pin = {}, {}
        nonce = self.plan["runNonce"]
        opaque = self.folder / "NativeComplete.xcresult"
        private_members, private_total = {}, 0
        if opaque.exists():
            require(opaque.is_dir() and not opaque.is_symlink(), "PRIVATE_XCRESULT_KIND")
            for p in sorted(opaque.rglob("*")):
                require(not p.is_symlink(), "PRIVATE_XCRESULT_SYMLINK")
                if p.is_file():
                    info = bundle.file_pin(p); private_total += info["bytes"]
                    require(private_total <= PROFILE["caseOriginalBytes"] and len(private_members) < 10000,
                            "PRIVATE_XCRESULT_INVENTORY_BOUND")
                    private_members[p.relative_to(opaque).as_posix()] = info
            record(self.root / "private-xcresult-inventory.original.json",
                {"schema": "cherri-private-xcresult-retention-inventory/1", "path": str(opaque),
                 "members": private_members, "bytes": private_total,
                 "bodyIncludedInSemanticBundle": False, "independentBodyIntakeExecuted": False})
        for p in sorted(self.root.rglob("*")):
            if p.is_dir() or opaque in p.parents:
                continue
            require(not p.is_symlink() and stat.S_ISREG(p.lstat().st_mode), "OWNED_RETAINED_FILE")
            input_name = p.relative_to(self.root).as_posix()
            require(input_name != "case-export.original.json", "EXPORT_IS_CREATE_ONLY")
            info = bundle.file_pin(p)
            relative_runtime = p.relative_to(self.folder).as_posix() if self.folder in p.parents else None
            if relative_runtime and (relative_runtime.startswith("native-engine-" + nonce + "/") or
                relative_runtime.startswith("runtime-original-" + nonce + "-original-runtime-ui/") or
                relative_runtime.startswith("shared/")):
                output = relative_runtime
            else:
                # Relative paths inside immutable engine/UI records are never
                # rewritten. Other independently pinned original files have no
                # such wire-path requirement and may be deduplicated by bytes.
                output = "shared/" + info["sha256"] + "/" + p.name
            descriptor = {"input": dict(info, path=input_name), "output": output}
            if output in result:
                require(result[output]["input"]["sha256"] == info["sha256"] and
                        result[output]["input"]["bytes"] == info["bytes"], "RETENTION_COLLISION")
            else:
                result[output] = descriptor
            path_to_pin[str(p)] = dict(info, path=output)
        return result, path_to_pin

    def export_case(self):
        require(self.summary["status"] == bundle.OWNER_STATUS and self.summary["error"] is None
                and self.summary["finalizationErrors"] == [] and self.raw and self.library_rows,
                "ONLY_CLOSED_CASE_CAN_EXPORT")
        mapping, pins = self.retained_mapping()
        def pin(path):
            key = str(path); require(key in pins, "RETAINED_ORIGINAL_REQUIRED"); return pins[key]
        raw = {k: pin(self.folder / value["path"]) for k, value in self.raw.items()}
        # Engine terminal contains these exact original relative path pins.
        require(raw["nativeTrace"] == self.raw["nativeTrace"] and
                raw["storedActionsPlist"] == self.raw["storedActionsPlist"], "NATIVE_PIN_PATHS_UNCHANGED")
        signing = (self.unsigned.parent / "packet-export.original.json" if self.selected["export"].group == "signing"
                   else self.unsigned.parent / "signing-receipt.original.json")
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
            "signingReceipt": pin(signing),
            "importReceipt": pin(self.folder / (self.import_context["phaseId"] + "-new-record.original.json")),
            "libraryClosing": pin(self.folder / "library-closing.original.json")}
        observation.keys(originals, replay.OWNER_ORIGINAL_KEYS, "EXACT_OWNER_ORIGINALS")
        exported = {"schema": "cherri-native-complete-case-export/1",
            "case": {k: self.selected["variant"][k] for k in bundle.CASE_KEYS},
            "context": self.context, "dispatch": self.dispatch, "raw": raw,
            "ownerOriginals": originals, "libraryRows": self.library_rows, "retainedFiles": mapping}
        record(self.root / "case-export.original.json", exported)
        return exported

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
            processes = {"schema": "cherri-native-complete-owned-processes/1",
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
            processes["importDispatch"] = None
            import_dir = self.folder / ("dispatch-import-" + self.plan["runNonce"])
            import_receipt = self.folder / ("dispatch-import-" + self.plan["runNonce"] + ".json")
            if import_dir.is_dir():
                import_originals = {}
                for p in sorted(import_dir.iterdir()):
                    require(p.is_file() and not p.is_symlink(), "IMPORT_PROCESS_ORIGINAL_KIND")
                    import_originals[p.name] = {"pin": self.local_pin(p)}
                    if p.name.endswith(".json"):
                        import_originals[p.name]["value"] = library.strict_json(read(p))
                processes["importDispatch"] = {"originals": import_originals,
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

    def close_products(self):
        if self.products_before is None: return
        after = native.test_products_inventory(self.build["xctestrun"])
        record(self.folder / "products-after.original.json", after)
        require(after == self.products_before, "CURRENT_BUILT_PRODUCTS_CHANGED")
        self.summary["productsUnchanged"] = True

    def close_tools(self):
        if self.tools_before is not None:
            self.bind_tools(closing=True)

    def close_inputs(self):
        if self.prepared is None: return
        self.prepared.unchanged()
        if self.selected["export"].group != "signing":
            signer = self.prepared.manifest["signingPolicy"]["signer"]
            data = read(signer["path"], 64*1024**2)
            require(len(data) == signer["bytes"] and sha(data) == signer["sha256"],
                    "SIGNER_CHANGED_BEFORE_CASE_CLOSURE")
        require(read(self.unsigned) == self.selected["unsigned"] and
                read(self.signed) == self.selected["signed"], "EXECUTED_PACKET_CHANGED")
        close_named_imports(self)
        self.summary["preparedInputsUnchanged"] = True


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--plan", required=True)
    args = parser.parse_args(argv)
    require(signal.getitimer(signal.ITIMER_REAL) == (0.0, 0.0), "NO_FOREIGN_OWNER_TIMER")
    started = time.monotonic()
    latch = base.InterruptionLatch()
    previous = {sig: signal.getsignal(sig) for sig in (signal.SIGALRM, signal.SIGTERM, signal.SIGINT)}
    def interrupted(signum, frame):
        latch.interrupt("COMPLETE_CASE_SIGNAL_" + str(signum))
    for sig in previous: signal.signal(sig, interrupted)
    signal.setitimer(signal.ITIMER_REAL, WHOLE_SECONDS - FINAL_RESERVE_SECONDS)
    try:
        plan = validate_plan(library.strict_json(read(Path(args.plan), 4 * 1024**2)))
        owner = CompleteCaseObservation(plan, started=started, latch=latch)
        result = owner.run()
        result_original = owner.root / "result.original.json"
        export_original = owner.root / "case-export.original.json"
        output = {"status": result["status"], "caseKey": plan["caseKey"],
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
