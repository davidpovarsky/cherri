#!/usr/bin/env python3
"""Synthetic controls for fresh admission. No Apple or native execution evidence."""
import copy
import datetime
import json
from pathlib import Path
import plistlib
import unittest

import fresh_trigger_fixture as fresh
import shortcut_library_identity as library
import test_shortcut_library_identity as original_controls


class FreshTriggerFixtureTests(unittest.TestCase):
    def setUp(self):
        self.identity = original_controls.ShortcutLibraryIdentityTests(methodName="runTest")
        self.identity.setUp()
        self.addCleanup(self.identity.doCleanups)
        self.root = self.identity.root
        self.source = "e346c3a1ad9fe8d8f831b922cd89a96142e9b983"
        self.nonce = "11111111111111111111111111111111"
        self.name = "cherri-pro02-entity-e346c3a1-" + self.nonce
        self.origin = Path("/archived-synthetic-only")
        self.raw = {}
        self.supporting = {}
        self.originals = {}
        self.request = {
            "schema": fresh.SCHEMA, "owner": fresh.OWNER, "kind": "notification-app-entity",
            "targetBundle": "org.cherrilang.qa.Receiver", "dialect": "v2",
            "compilerSource": self.source, "builtHarnessSource": "2" * 40, "controllerSource": "3" * 40,
            "runId": "synthetic-offline-admission", "simulatorUDID": self.identity.udid,
            "name": self.name, "nonce": self.nonce, "files": {}, "supportingFiles": self.supporting}
        self.build("v2")

    def pin(self, path, raw):
        path.write_bytes(raw)
        return {"path": str(path), "sha256": library.sha(raw)}

    def put(self, role, value):
        raw = value if type(value) is bytes else library.canonical(value)
        self.raw[role] = raw
        self.request["files"][role] = self.pin(self.root / ("fresh-" + role + ".original"), raw)

    def original(self, relative, raw, *, support=False):
        path = str(self.origin / relative)
        record = {"path": path, "bytes": len(raw), "sha256": library.sha(raw)}
        self.originals[path] = raw
        if support:
            local = self.root / ("support-" + str(len(self.supporting)) + ".original")
            self.supporting[path] = self.pin(local, raw)
        return record

    def support(self, relative, value):
        raw = value if type(value) is bytes else library.canonical(value)
        return self.original(relative, raw, support=True)

    def build(self, dialect):
        """Author a known synthetic double using the original producer's schema."""
        self.request["dialect"] = dialect
        self.supporting.clear()
        self.originals.clear()
        self.actions = []
        for label in ("Title", "Body", "Associated Content"):
            self.actions.append({
                "WFWorkflowActionIdentifier": "is.workflow.actions.getvariable",
                "WFWorkflowActionParameters": {"WFVariable": {
                    "Value": {"Type": "TriggerOutput", "TriggerIdentifier": "WFNotificationTrigger",
                              "Aggrandizements": [{"Type": "WFPropertyVariableAggrandizement", "PropertyName": label}]},
                    "WFSerializationType": "WFTextTokenAttachment"}}})
        for action in ("getitemtype", "count", "hash"):
            self.actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions." + action,
                                 "WFWorkflowActionParameters": {}})
        for _ in range(3 if dialect == "legacy" else 1):
            self.actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.urlencode",
                                 "WFWorkflowActionParameters": {}})
        self.actions.append({
            "WFWorkflowActionIdentifier": "is.workflow.actions.openurl",
            "WFWorkflowActionParameters": {"WFInput": {
                "Value": {"string": "cherriqa://automation-event?nonce=" + self.nonce + "&shortcut=" + self.name +
                          "&title=synthetic-unexecuted&body=synthetic-unexecuted&associatedType=synthetic&associatedCount=1",
                          "attachmentsByRange": {}}, "WFSerializationType": "WFTextTokenString"}}})
        self.trigger = {
            "WFTriggerIdentifier": "WFNotificationTrigger",
            "WFTriggerSerializedParameters": {
                "SelectedApps": {"BundleIdentifier": "org.cherrilang.qa.Receiver"},
                "Conditions": {
                    "Value": {"WFActionParameterFilterPrefix": 1,
                              "WFActionParameterFilterTemplates": [
                                  {"Operator": 0, "Property": "Title", "Removable": True,
                                   "Values": {"Title": "CHERRI_QA_TRIGGER"}}],
                              "WFContentPredicateBoundedDate": False},
                    "WFSerializationType": "WFContentPredicateTableTemplate"}},
            "WFTriggerUUID": "00112233-4455-6677-8899-aabbccddeeff"}
        # The original compiler omits WFWorkflowName; this is intentional.
        self.unsigned = plistlib.dumps({"WFWorkflowActions": self.actions, "WFWorkflowTriggers": [self.trigger]})
        self.signed = b"AEA1synthetic-only-not-a-cryptographic-signature"
        self.put("compiler", b"synthetic-compiler-bytes-never-executed")
        self.put("compilerReceipt", b'{"syntheticOnly":true,"notBuildEvidence":true}')
        self.put("source", ("// synthetic admission fixture; never compiled\n" + self.name + "\n" + self.nonce).encode())
        self.put("unsigned", self.unsigned)
        self.put("signed", self.signed)
        refs = {
            "source": self.original(self.name + ".cherri", self.raw["source"]),
            "unsigned": self.original(self.name + ".unsigned.shortcut", self.unsigned),
            "signed": self.original("signed/" + self.name + ".shortcut", self.signed)}
        self.pins = {key: self.request[key] for key in fresh.ROOT_FIELDS[:-2]}
        self.pins.update(compilerSHA256=library.sha(self.raw["compiler"]),
                         compilerReceiptSHA256=library.sha(self.raw["compilerReceipt"]))
        sidecar = {
            "schemaVersion": "1.4", "compilerCommitSha": self.source, "signingMethod": "HUBSIGN_REMOTE_SERVICE",
            "serviceName": "Shortcuty Sign", "shortcutName": self.name,
            "sourceFile": Path(refs["source"]["path"]).name, "sourceSha256": library.sha(self.raw["source"]),
            "unsignedFile": Path(refs["unsigned"]["path"]).name, "unsignedPlistSha256": library.sha(self.unsigned),
            "unsignedByteSize": len(self.unsigned), "nativeActionCount": len(self.actions),
            "signedFile": Path(refs["signed"]["path"]).name, "signedArtifactSha256": library.sha(self.signed),
            "signedByteSize": len(self.signed), "headerMagic": "AEA1", "verificationTier": "AEA1_HEADER_PASS"}
        self.put("signingSidecar", sidecar)
        refs["signingSidecar"] = self.original("signed/" + self.name + ".manifest.json", self.raw["signingSidecar"])
        executable = str(self.origin / "compiler/cherri")
        compile_args = [executable, "compile", refs["source"]["path"], "--mode=" + dialect,
                        "--skip-sign", "--no-ansi", "--output=" + refs["unsigned"]["path"]]
        sign_args = [executable, "sign", refs["unsigned"]["path"], "--output=" + refs["signed"]["path"],
                     "--hubsign", "--source-file=" + refs["source"]["path"], "--compiler-sha=" + self.source,
                     "--manifest-out=" + refs["signingSidecar"]["path"], "--no-ansi"]
        clock = library.instant("2026-11-25T23:59:50+00:00")
        processes = {}
        for index, (stage, argv) in enumerate((("compile", compile_args), ("sign", sign_args))):
            begin = clock + datetime.timedelta(seconds=index * 2)
            end = begin + datetime.timedelta(seconds=1)
            logs = {stream: self.support(stage + "." + stream + ".original", b"")
                    for stream in ("stdout", "stderr")}
            if dialect == "v2":
                processes[stage] = {"argv": argv, "started": begin.timestamp(), "finished": end.timestamp(),
                                    "exitCode": 0, **logs}
            else:
                processes[stage] = {
                    "argv": ["runuser", "-u", "fixture_user", "--"] + argv,
                    "cwd": str(self.origin), "startedUTC": begin.isoformat(), "timeoutSeconds": 60,
                    "exitCode": 0, "timedOut": False, "parentReaped": True, "completedUTC": end.isoformat(),
                    "elapsedSeconds": 1.0, **logs}
        self.manifest = {
            "schema": "cherri-native-associated-entity-fixture/1", "compilerSource": self.source,
            "compilerSHA256": self.pins["compilerSHA256"], "compilerReceiptSHA256": self.pins["compilerReceiptSHA256"],
            "name": self.name, "nonce": self.nonce, **refs, "actionCount": len(self.actions),
            **processes, "predeclaredExpectedEntity": copy.deepcopy(fresh.EXPECTED_ENTITY),
            "compilerCoercionAdded": False,
            "notificationSourceAnnotation": "Public UNMutableNotificationContent.appEntityIdentifiers; synthetic only",
            "imported": False, "nativeExecution": False, "formalAcceptanceGranted": False}
        if dialect == "legacy":
            self.manifest.update(
                preparedUTC=clock.isoformat(), dialect="legacy",
                actionIdentifiers=[action["WFWorkflowActionIdentifier"] for action in self.actions],
                triggerUUID=self.trigger["WFTriggerUUID"],
                intent=self.support("fixture-intent.original.json", {"syntheticOnly": True}),
                structuralIntake=self.support("structural-intake.original.json", {"syntheticOnly": True}),
                sourceBindings=[self.support("source-binding.original", self.raw["source"])],
                expectedTitle="CHERRI_QA_TRIGGER_TITLE_" + self.nonce,
                expectedBody="CHERRI_QA_TRIGGER_BODY_" + self.nonce,
                receiverArmingArguments=["--trigger-event-nonce", self.nonce, "--trigger-event-shortcut", self.name],
                sourceSchedulingArguments=["--trigger-notification-entity-fixture", self.nonce],
                argumentsPreparedOnly=True,
                propertyMaterialization="Synthetic Title, Body and Associated Content fixture; not execution",
                signingVerificationTier="AEA1_HEADER_PASS",
                originalProcessRecords=[self.support(stage + ".process.original.json", processes[stage])
                                        for stage in ("compile", "sign")])
        self.put("fixtureManifest", self.manifest)
        self.context = {
            "schema": library.CONTEXT_SCHEMA, "runId": self.pins["runId"], "runNonce": self.nonce,
            "deviceUdid": self.identity.udid, "phaseId": "synthetic-import", "expectedName": self.name,
            "compilerCommitSha": self.source, "builtHarnessCommitSha": self.pins["builtHarnessSource"],
            "controllerCommitSha": self.pins["controllerSource"], "unsignedSHA256": library.sha(self.unsigned),
            "signedSHA256": library.sha(self.signed)}
        self.identity.expected = self.context
        self.identity.actions = self.actions
        self.identity.unsigned = self.unsigned
        # Rebuilding the synthetic dialect uses a new empty test database.
        import sqlite3
        with sqlite3.connect(self.identity.database) as connection:
            connection.execute("DELETE FROM ZSHORTCUT")
            connection.execute("DELETE FROM ZSHORTCUTACTIONS")
        self.before = self.identity.observation("before")
        self.identity.add(number=31, name=self.name, actions=self.actions)
        self.after = self.identity.observation("after", start="2026-11-26T00:00:04+00:00",
                                               end="2026-11-26T00:00:05+00:00")
        self.dispatch = {"outcome": "EXITED", "timedOut": False, "exitCode": 0, "parentReaped": True,
                         "startedUTC": "2026-11-26T00:00:01.500000+00:00",
                         "completedUTC": "2026-11-26T00:00:03+00:00"}
        self.binding = library.bind_new_record(self.before, self.after, self.context, self.dispatch)
        self.current = copy.deepcopy(self.after)
        self.current.update(readStartedUTC="2026-11-26T00:00:06+00:00", readCompletedUTC="2026-11-26T00:00:07+00:00")
        self.result = {
            "status": "IMPORTED_BOUND", "nativeRuntimeInvoked": False, "eventInputVerified": False,
            "storedGraphBound": True, "nativeRecordUUID": self.binding["nativeRecord"]["workflowUUID"],
            "xctestExit": 0, "importReceipt": {
                "id": self.context["phaseId"], "operation": "import", "outcome": "IMPORTED", "name": self.name,
                "identityVerified": True, "libraryIdentityVerified": True, "libraryUniqueCurrentCellVerified": True,
                "requiresAbsentLibraryRecord": True, "replaceTapped": False}}
        for role in ("context", "before", "after", "dispatch", "binding", "current"):
            self.put(role, getattr(self, role))
        self.put("importResult", self.result)
        self.now = library.instant("2026-11-26T00:01:00+00:00")

    def admit(self, *, now=None, pins=None, raw=None, pin=None):
        raw = library.canonical(self.request) if raw is None else raw
        return fresh.admit(raw, request_sha256=pin or library.sha(raw),
                           pins=self.pins if pins is None else pins, now=now or self.now)

    def test_synthetic_v2_profile_has_no_runtime_or_acceptance_authority(self):
        profile = self.admit()
        self.assertEqual(profile["scope"], "IMPORT_IDENTITY_ONLY")
        self.assertEqual(profile["rowId"], 31)
        self.assertEqual(profile["nonce"], self.nonce)
        for key in ("executionAuthorized", "manualShortcutDispatchAllowed",
                    "automaticTriggerVerified", "formalAcceptanceGranted"):
            self.assertIs(profile[key], False)

    def test_synthetic_legacy_original_variant_is_supported_without_rewriting(self):
        self.build("legacy")
        originals = {path: Path(path).read_bytes() for path in
                     (entry["path"] for entry in self.request["files"].values())}
        profile = self.admit()
        self.assertEqual(profile["storedActionCount"], 10)
        self.assertEqual(profile["dialect"], "legacy")
        self.assertTrue(all(Path(path).read_bytes() == raw for path, raw in originals.items()))

    def test_duplicate_unknown_missing_and_claimed_execution_request_fields_fail(self):
        original = library.canonical(self.request)
        duplicate = b'{"owner":"PRO-02/root",' + original[1:]
        with self.assertRaisesRegex(ValueError, "DUPLICATE_JSON_KEY"):
            self.admit(raw=duplicate)
        for key in ("automaticTriggerVerified", "executionAuthorized", "unknown"):
            value = copy.deepcopy(self.request)
            value[key] = True
            with self.assertRaisesRegex(ValueError, "FRESH_REQUEST_KEYS"):
                self.admit(raw=library.canonical(value))
        value = copy.deepcopy(self.request)
        del value["nonce"]
        with self.assertRaisesRegex(ValueError, "FRESH_REQUEST_KEYS"):
            self.admit(raw=library.canonical(value))

    def test_request_byte_pin_and_size_are_not_advisory(self):
        with self.assertRaisesRegex(ValueError, "FRESH_REQUEST_PIN"):
            self.admit(pin="f" * 64)
        for raw in (b"", b" " * 65537):
            with self.assertRaisesRegex(ValueError, "FRESH_REQUEST_PIN"):
                self.admit(raw=raw)

    def test_root_source_nonce_and_owned_name_cannot_be_rebound_to_history(self):
        for source in fresh.HISTORICAL_SOURCES:
            pins = dict(self.pins, compilerSource=source)
            with self.assertRaisesRegex(ValueError, "FRESH_HISTORICAL_SOURCE"):
                self.admit(pins=pins)
        pins = dict(self.pins, nonce="a021bb81591d41c7940c1959e496ce5f")
        with self.assertRaisesRegex(ValueError, "FRESH_NONCE_PIN"):
            self.admit(pins=pins)
        pins = dict(self.pins, name="cherri-stage1-input-ed1c242a-20261130")
        with self.assertRaisesRegex(ValueError, "FRESH_OWNED_NAME"):
            self.admit(pins=pins)

    def test_request_cannot_override_independently_pinned_root_identity(self):
        for key, value in (("compilerSource", "a" * 40), ("builtHarnessSource", "b" * 40),
                           ("controllerSource", "c" * 40), ("runId", "different-run"),
                           ("simulatorUDID", "00112233-4455-6677-8899-AABBCCDDEEFF"),
                           ("name", self.name + "-changed"), ("nonce", "2" * 32)):
            request = copy.deepcopy(self.request)
            request[key] = value
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, "FRESH_REQUEST_IDENTITY"):
                self.admit(raw=library.canonical(request))

    def test_substituted_file_bytes_rejected_before_any_receipt_claim(self):
        path = Path(self.request["files"]["signed"]["path"])
        path.write_bytes(self.signed + b"changed")
        with self.assertRaisesRegex(ValueError, "FRESH_FILE_HASH"):
            self.admit()

    def test_symlink_and_relative_paths_fail_without_following_archive_metadata(self):
        descriptor = copy.deepcopy(self.request["files"]["source"])
        target = Path(descriptor["path"])
        link = self.root / "source-link"
        link.symlink_to(target)
        for path in (str(link), "relative.cherri"):
            with self.subTest(path=path), self.assertRaisesRegex(ValueError, "FRESH_FILE_PATH"):
                fresh.PinnedFiles().read(dict(descriptor, path=path))

    def test_manifest_unknown_fields_identity_and_runtime_claims_fail(self):
        original = copy.deepcopy(self.manifest)
        for key, value, error in (
                ("unknown", 1, "FRESH_MANIFEST_KEYS"), ("compilerSource", "a" * 40, "FRESH_MANIFEST_IDENTITY"),
                ("nonce", "2" * 32, "FRESH_MANIFEST_IDENTITY"), ("imported", True, "FRESH_MANIFEST_SCOPE"),
                ("nativeExecution", True, "FRESH_MANIFEST_SCOPE"),
                ("formalAcceptanceGranted", True, "FRESH_MANIFEST_SCOPE"),
                ("compilerCoercionAdded", True, "FRESH_MANIFEST_SCOPE")):
            manifest = copy.deepcopy(original)
            manifest[key] = value
            self.put("fixtureManifest", manifest)
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, error):
                self.admit()

    def test_manifest_file_lengths_hashes_and_compiler_binary_are_actual(self):
        manifest = copy.deepcopy(self.manifest)
        manifest["unsigned"]["bytes"] += 1
        self.put("fixtureManifest", manifest)
        with self.assertRaisesRegex(ValueError, "FRESH_ORIGINAL_FILE_MISMATCH"):
            self.admit()
        self.put("fixtureManifest", self.manifest)
        self.put("compiler", b"repinned-different-compiler")
        with self.assertRaisesRegex(ValueError, "FRESH_COMPILER_BYTES"):
            self.admit()

    def test_unsupported_app_producer_cannot_inherit_entity_manifest(self):
        self.request.update(kind="app-open", targetBundle="com.davidpovarsky.NotebookHebrew")
        with self.assertRaisesRegex(ValueError, "FRESH_PRODUCER_NOT_ADMITTED"):
            self.admit()

    def test_notebook_and_receiver_routes_have_exact_event_and_target_identity(self):
        for target in fresh.TARGETS:
            for kind, event in (("app-open", "opened"), ("app-close", "closed")):
                document = {"WFWorkflowTriggers": [{"WFTriggerIdentifier": "WFAppInFocusTrigger",
                    "WFTriggerSerializedParameters": {"WFSelectedApps": {"BundleIdentifier": target},
                                                      "WFAppState": event},
                    "WFTriggerUUID": "00112233-4455-6677-8899-aabbccddeeff"}]}
                encoded = plistlib.dumps(document)
                fresh.trigger_route(encoded, kind, target)
                with self.assertRaisesRegex(ValueError, "FRESH_TRIGGER_STATE"):
                    fresh.trigger_route(encoded, "app-close" if kind == "app-open" else "app-open", target)
                wrong = "org.cherrilang.qa.Receiver" if "Notebook" in target else "com.davidpovarsky.NotebookHebrew"
                with self.assertRaisesRegex(ValueError, "FRESH_TRIGGER_TARGET"):
                    fresh.trigger_route(encoded, kind, wrong)

    def test_notification_predicate_and_single_target_cannot_be_broadened(self):
        document = plistlib.loads(self.unsigned)
        document["WFWorkflowTriggers"][0]["WFTriggerSerializedParameters"]["Conditions"]["Value"][
            "WFActionParameterFilterTemplates"][0]["Values"]["Title"] = ""
        with self.assertRaisesRegex(ValueError, "FRESH_NOTIFICATION_CONDITIONS"):
            fresh.trigger_route(plistlib.dumps(document), "notification-app-entity", "org.cherrilang.qa.Receiver")
        document = plistlib.loads(self.unsigned)
        document["WFWorkflowTriggers"].append(copy.deepcopy(self.trigger))
        with self.assertRaisesRegex(ValueError, "FRESH_SINGLE_TRIGGER"):
            fresh.trigger_route(plistlib.dumps(document), "notification-app-entity", "org.cherrilang.qa.Receiver")

    def test_predeclared_appentity_contract_cannot_be_substituted(self):
        for key, value in (("exportSHA256", "f" * 64), ("associatedCount", True), ("exportBytes", 782),
                           ("persistentID", "foreign-entity")):
            manifest = copy.deepcopy(self.manifest)
            manifest["predeclaredExpectedEntity"][key] = value
            self.put("fixtureManifest", manifest)
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, "FRESH_EXPECTED_ENTITY"):
                self.admit()

    def test_compile_sign_failures_and_command_substitution_fail(self):
        for stage in ("compile", "sign"):
            manifest = copy.deepcopy(self.manifest)
            manifest[stage]["exitCode"] = 1
            self.put("fixtureManifest", manifest)
            with self.subTest(stage=stage), self.assertRaisesRegex(ValueError, "FRESH_PROCESS_EXIT"):
                self.admit()
        manifest = copy.deepcopy(self.manifest)
        manifest["sign"]["argv"].append("--signing-server=https://example.invalid")
        self.put("fixtureManifest", manifest)
        with self.assertRaisesRegex(ValueError, "FRESH_COMMAND_BINDING"):
            self.admit()

    def test_legacy_timeout_unreaped_and_source_scheduling_substitution_fail(self):
        self.build("legacy")
        original = copy.deepcopy(self.manifest)
        for key, value, error in (("timedOut", True, "FRESH_PROCESS_REAP"),
                                  ("parentReaped", False, "FRESH_PROCESS_REAP"),
                                  ("elapsedSeconds", 61, "FRESH_PROCESS_BUDGET")):
            manifest = copy.deepcopy(original)
            manifest["compile"][key] = value
            self.put("fixtureManifest", manifest)
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, error):
                self.admit()
        manifest = copy.deepcopy(original)
        manifest["sourceSchedulingArguments"][1] = "2" * 32
        self.put("fixtureManifest", manifest)
        with self.assertRaisesRegex(ValueError, "FRESH_LEGACY_ARGUMENTS"):
            self.admit()

    def test_supporting_originals_cannot_be_missing_or_mixed(self):
        missing = next(iter(self.supporting))
        del self.supporting[missing]
        with self.assertRaisesRegex(ValueError, "FRESH_SUPPORTING_FILES"):
            self.admit()

    def test_original_binding_cannot_gain_an_acceptance_field(self):
        binding = copy.deepcopy(self.binding)
        binding["automaticTriggerVerified"] = True
        self.put("binding", binding)
        with self.assertRaisesRegex(ValueError, "FRESH_ORIGINAL_BINDING"):
            self.admit()

    def test_original_validator_rejects_a_preexisting_exact_name(self):
        before = copy.deepcopy(self.before)
        before.update(records=copy.deepcopy(self.after["records"]), matchingRecordCount=1, activeRecordCount=1)
        self.put("before", before)
        with self.assertRaisesRegex(ValueError, "PREEXISTING_LIBRARY_RECORD"):
            self.admit()

    def test_context_cannot_mix_source_device_name_or_unsigned_hash(self):
        for key, value in (("compilerCommitSha", "b" * 40), ("builtHarnessCommitSha", "a" * 40),
                           ("controllerCommitSha", "c" * 40), ("expectedName", self.name + "-other"),
                           ("unsignedSHA256", "f" * 64)):
            context = dict(self.context, **{key: value})
            self.put("context", context)
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, "FRESH_IMPORT_CONTEXT"):
                self.admit()

    def test_recorded_graph_hash_cannot_replace_actual_unsigned_graph(self):
        before, after = copy.deepcopy(self.before), copy.deepcopy(self.after)
        before["expectedActionsTypedSHA256"] = after["expectedActionsTypedSHA256"] = "f" * 64
        after["records"][0]["actionsTypedSHA256"] = "f" * 64
        binding = library.bind_new_record(before, after, self.context, self.dispatch)
        self.put("before", before)
        self.put("after", after)
        self.put("binding", binding)
        with self.assertRaisesRegex(ValueError, "FRESH_REAL_UNSIGNED_GRAPH"):
            self.admit()

    def test_native_import_requires_exited_test_and_original_unique_ack(self):
        for field, value in (("nativeRuntimeInvoked", True), ("eventInputVerified", True),
                             ("status", "IMPORTED"), ("xctestExit", True), ("xctestExit", 65)):
            result = copy.deepcopy(self.result)
            result[field] = value
            self.put("importResult", result)
            with self.subTest(field=field, value=value), self.assertRaisesRegex(ValueError, "FRESH_IMPORT_RESULT"):
                self.admit()
        result = copy.deepcopy(self.result)
        result["importReceipt"]["replaceTapped"] = True
        self.put("importResult", result)
        with self.assertRaisesRegex(ValueError, "FRESH_NATIVE_IMPORT_ACK"):
            self.admit()

    def test_current_observation_must_bind_original_row_uuid_and_graph(self):
        for key, value in (("rowId", 32), ("workflowUUID", "00112233-4455-6677-8899-AABBCCDDEEFF")):
            current = copy.deepcopy(self.current)
            current["records"][0][key] = value
            self.put("current", current)
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, "FRESH_CURRENT_RECORD"):
                self.admit()

    def test_original_120_second_window_rejects_stale_future_and_rollback(self):
        observed = library.instant(self.current["readCompletedUTC"])
        self.admit(now=observed + datetime.timedelta(seconds=120))
        for now in (observed + datetime.timedelta(seconds=120.001), observed - datetime.timedelta(microseconds=1)):
            with self.assertRaisesRegex(ValueError, "FRESH_CURRENT_STALE"):
                self.admit(now=now)
        current = copy.deepcopy(self.current)
        current["readStartedUTC"] = self.after["readStartedUTC"]
        self.put("current", current)
        with self.assertRaisesRegex(ValueError, "FRESH_CURRENT_STALE"):
            self.admit()

    def test_unsigned_aea_magic_and_custom_signer_do_not_grant_admission(self):
        sidecar = library.strict_json(self.raw["signingSidecar"])
        sidecar["serviceName"] = "Custom Signing Server"
        self.put("signingSidecar", sidecar)
        manifest = copy.deepcopy(self.manifest)
        manifest["signingSidecar"].update(bytes=len(self.raw["signingSidecar"]),
                                          sha256=library.sha(self.raw["signingSidecar"]))
        self.put("fixtureManifest", manifest)
        with self.assertRaisesRegex(ValueError, "FRESH_HUBSIGN_SERVICE"):
            self.admit()

    def test_original_json_duplicate_keys_fail_even_with_matching_file_hash(self):
        original = self.raw["before"]
        self.put("before", b'{"status":"OBSERVED",' + original[1:])
        with self.assertRaisesRegex(ValueError, "DUPLICATE_JSON_KEY"):
            self.admit()



    def test_callback_marker_in_unused_parameter_does_not_bind_actual_endpoint(self):
        document = plistlib.loads(self.unsigned)
        parameters = document["WFWorkflowActions"][-1]["WFWorkflowActionParameters"]
        parameters["UnusedCallbackClaim"] = parameters["WFInput"]["Value"]["string"]
        parameters["WFInput"]["Value"]["string"] = "cherriqa://automation-event?nonce=" + "2" * 32
        raw = dict(self.raw, unsigned=plistlib.dumps(document))
        manifest = copy.deepcopy(self.manifest)
        manifest["unsigned"].update(bytes=len(raw["unsigned"]), sha256=library.sha(raw["unsigned"]))
        with self.assertRaisesRegex(ValueError, "FRESH_CALLBACK_IDENTITY"):
            fresh.validate_manifest(manifest, self.request, self.pins, raw, fresh.PinnedFiles())

    def test_missing_actual_trigger_input_cannot_be_replaced_by_expected_entity_metadata(self):
        document = plistlib.loads(self.unsigned)
        document["WFWorkflowActions"][2]["WFWorkflowActionParameters"] = {"ignored": "Associated Content"}
        raw = dict(self.raw, unsigned=plistlib.dumps(document))
        manifest = copy.deepcopy(self.manifest)
        manifest["unsigned"].update(bytes=len(raw["unsigned"]), sha256=library.sha(raw["unsigned"]))
        with self.assertRaisesRegex(ValueError, "FRESH_TRIGGER_INPUT_PROPERTIES"):
            fresh.validate_manifest(manifest, self.request, self.pins, raw, fresh.PinnedFiles())

    def test_cli_writes_only_canonical_identity_profile_and_never_overwrites(self):
        import subprocess
        import sys
        current = copy.deepcopy(self.current)
        ended = datetime.datetime.now(datetime.timezone.utc) - datetime.timedelta(seconds=1)
        current.update(readStartedUTC=(ended - datetime.timedelta(seconds=1)).isoformat(),
                       readCompletedUTC=ended.isoformat())
        self.put("current", current)
        request_raw = library.canonical(self.request)
        request_path = self.root / "cli-request.json"
        request_path.write_bytes(request_raw)
        output = self.root / "cli-profile.json"
        argv = [sys.executable, "-B", str(Path(fresh.__file__).resolve()),
                "--request", str(request_path), "--request-sha256", library.sha(request_raw),
                "--output", str(output)]
        flags = {"compilerSource": "compiler-source", "builtHarnessSource": "harness-source",
                 "controllerSource": "controller-source", "runId": "run-id", "simulatorUDID": "simulator-udid",
                 "name": "name", "nonce": "nonce", "compilerSHA256": "compiler-sha256",
                 "compilerReceiptSHA256": "compiler-receipt-sha256"}
        for key, flag in flags.items():
            argv += ["--" + flag, self.pins[key]]
        first = subprocess.run(argv, capture_output=True, timeout=10, check=True)
        actual = output.read_bytes()
        profile = library.strict_json(actual)
        self.assertEqual(actual, library.canonical(profile))
        self.assertEqual(first.stdout.decode().strip(), "IMPORT_IDENTITY_ONLY " + library.sha(actual))
        self.assertIs(profile["executionAuthorized"], False)
        second = subprocess.run(argv, capture_output=True, timeout=10)
        self.assertNotEqual(second.returncode, 0)
        self.assertIn(b"FRESH_OUTPUT_CREATE_ONLY", second.stderr)
        self.assertEqual(output.read_bytes(), actual)

if __name__ == "__main__":
    unittest.main()
