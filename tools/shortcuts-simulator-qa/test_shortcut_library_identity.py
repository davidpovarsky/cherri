#!/usr/bin/env python3
"""Synthetic SQLite and receipt controls; no Apple import or runtime authority."""
import copy
import datetime
import hashlib
import json
from pathlib import Path
import plistlib
import sqlite3
import struct
import sys
import tempfile
import unittest
import uuid
from unittest import mock

import shortcut_library_identity as identity


class ShortcutLibraryIdentityTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory(prefix="cherri-library-identity-")
        self.root = Path(self.temporary.name).resolve(strict=True)
        self.addCleanup(self.temporary.cleanup)
        self.udid = "D631D98E-2271-4948-B465-8EDBA9BD4D68"
        self.data = self.root / "CoreSimulator/Devices" / self.udid / "data"
        self.database = self.data / "Library/Shortcuts/Shortcuts.sqlite"
        self.database.parent.mkdir(parents=True)
        self.actions = [{"WFWorkflowActionIdentifier": "is.workflow.actions.comment",
                         "WFWorkflowActionParameters": {"WFCommentActionText": "owned synthetic 🧪",
                                                        "number": 0, "flag": False}}]
        self.unsigned = plistlib.dumps({"WFWorkflowActions": self.actions})
        self.signed = b"synthetic-signed-input-not-a-native-signature"
        self.unsigned_path = self.root / "input.shortcut"
        self.signed_path = self.root / "input.signed.shortcut"
        self.unsigned_path.write_bytes(self.unsigned)
        self.signed_path.write_bytes(self.signed)
        self.expected = {"schema": identity.CONTEXT_SCHEMA, "runId": "test-run", "runNonce": "test-nonce",
                         "deviceUdid": self.udid, "phaseId": "import-test", "expectedName": "owned-fixture",
                         "compilerCommitSha": "1" * 40, "builtHarnessCommitSha": "2" * 40,
                         "controllerCommitSha": "3" * 40, "unsignedSHA256": identity.sha(self.unsigned),
                         "signedSHA256": identity.sha(self.signed)}
        with sqlite3.connect(self.database) as c:
            c.execute("CREATE TABLE ZSHORTCUT (Z_PK INTEGER PRIMARY KEY,ZNAME VARCHAR,ZWORKFLOWID VARCHAR,"
                      "ZACTIONCOUNT INTEGER,ZACTIONS INTEGER,ZHIDDENFROMLIBRARYANDSYNC INTEGER,"
                      "ZTOMBSTONED INTEGER,ZCREATIONDATE TIMESTAMP,ZMODIFICATIONDATE TIMESTAMP)")
            c.execute("CREATE TABLE ZSHORTCUTACTIONS (Z_PK INTEGER PRIMARY KEY,ZSHORTCUT INTEGER,ZDATA BLOB)")

    def add(self, number=1, *, name=None, actions=None, hidden=0, tombstoned=0, workflow=None,
            created=817344002.0, modified=817344002.0):
        # These are authored fixture rows, never copies of user/private data.
        actions = self.actions if actions is None else actions
        workflow = str(uuid.UUID(int=number)).upper() if workflow is None else workflow
        with sqlite3.connect(self.database) as c:
            c.execute("INSERT INTO ZSHORTCUT VALUES (?,?,?,?,?,?,?,?,?)",
                      (number, name or self.expected["expectedName"], workflow, len(actions), number,
                       hidden, tombstoned, created, modified))
            c.execute("INSERT INTO ZSHORTCUTACTIONS VALUES (?,?,?)",
                      (number, number, plistlib.dumps(actions, fmt=plistlib.FMT_BINARY)))
        return workflow

    def read(self, name=None):
        return identity.read_library(self.database, name or self.expected["expectedName"], self.unsigned)

    def observation(self, stage, rows=None, *, start="2026-11-26T00:00:00+00:00",
                    end="2026-11-26T00:00:01+00:00"):
        # Explicit synthetic contract double for pure validator tests. It does
        # not report a real Darwin execution or confer native authority.
        measured = self.read()
        if rows is not None:
            measured.update(records=rows, matchingRecordCount=len(rows),
                            activeRecordCount=sum(not row["tombstoned"] for row in rows))
        return {"schema": identity.SCHEMA, "status": "OBSERVED", "stage": stage,
                "context": copy.deepcopy(self.expected), "actualPlatform": "darwin",
                "unsignedSHA256": self.expected["unsignedSHA256"],
                "signedSHA256": self.expected["signedSHA256"], "formalAcceptanceGranted": False,
                "nativeInvocationCount": 0, "readStartedUTC": start, "readCompletedUTC": end, **measured}

    def pair(self):
        before = self.observation("before")
        self.add()
        after = self.observation("after", start="2026-11-26T00:00:04+00:00",
                                 end="2026-11-26T00:00:05+00:00")
        dispatch = {"outcome": "EXITED", "timedOut": False, "exitCode": 0, "parentReaped": True,
                    "startedUTC": "2026-11-26T00:00:01.500000+00:00",
                    "completedUTC": "2026-11-26T00:00:03+00:00"}
        return before, after, dispatch

    def test_absence_uses_actual_complete_exact_name_sql_query(self):
        self.add(name="unrelated")
        before = self.observation("before")
        self.assertEqual(before["records"], [])
        self.assertEqual(identity.admit_absence(before, self.expected)["admission"], "ABSENT_BEFORE_IMPORT")

    def test_existing_one_or_duplicate_records_refuse_admission(self):
        for count in (1, 2):
            with self.subTest(records=count):
                if count == 1:
                    self.add()
                else:
                    self.add(2)
                with self.assertRaisesRegex(ValueError, "PREEXISTING_LIBRARY_RECORD"):
                    identity.admit_absence(self.observation("before"), self.expected)

    def test_hidden_active_record_also_refuses_admission(self):
        self.add(hidden=1)
        with self.assertRaisesRegex(ValueError, "PREEXISTING_LIBRARY_RECORD"):
            identity.admit_absence(self.observation("before"), self.expected)

    def test_tombstoned_record_is_retained_but_not_active(self):
        self.add(tombstoned=1)
        before = self.observation("before")
        self.assertEqual(before["matchingRecordCount"], 1)
        self.assertEqual(before["activeRecordCount"], 0)
        self.assertTrue(before["records"][0]["tombstoned"])
        identity.admit_absence(before, self.expected)

    def test_exact_unicode_and_sql_parameters(self):
        for title in ("שלום 🧪", "e\u0301", "x' OR 1=1 --"):
            with self.subTest(title=title):
                number = 1 + len(list(self.root.glob("marker-*")))
                (self.root / ("marker-" + str(number))).touch()
                self.add(number, name=title)
                self.assertEqual(self.read(title)["matchingRecordCount"], 1)
        self.assertEqual(self.read("é")["matchingRecordCount"], 0)
        self.assertEqual(self.read("owned")["matchingRecordCount"], 0)

    def test_readonly_connection_and_source_bytes(self):
        self.add()
        before = self.database.read_bytes()
        actual_connect = sqlite3.connect
        connections = []
        statements = []
        def connect(*args, **kwargs):
            self.assertTrue(args[0].endswith("?mode=ro"))
            self.assertIs(kwargs["uri"], True)
            c = actual_connect(*args, **kwargs)
            c.set_trace_callback(statements.append)
            connections.append(c)
            return c
        with mock.patch.object(identity.sqlite3, "connect", side_effect=connect):
            self.assertEqual(self.read()["activeRecordCount"], 1)
        self.assertEqual(self.database.read_bytes(), before)
        self.assertEqual(len(connections), 1)
        self.assertTrue(any("query_only=ON" in value for value in statements))
        self.assertFalse(any(value.lstrip().upper().startswith(("INSERT", "UPDATE", "DELETE", "REPLACE", "CREATE", "DROP"))
                             for value in statements))
        with actual_connect(self.database.as_uri() + "?mode=ro", uri=True) as c:
            with self.assertRaises(sqlite3.OperationalError):
                c.execute("DELETE FROM ZSHORTCUT")

    def test_native_record_and_action_owner_are_retained(self):
        native_id = self.add()
        row = self.read()["records"][0]
        self.assertEqual((row["rowId"], row["actionRowId"], row["workflowUUID"]), (1, 1, native_id))
        self.assertEqual(row["actionCount"], 1)
        self.assertTrue(row["actionsMatchUnsigned"])
        self.assertEqual(row["actionsTypedSHA256"], identity.action_input(self.unsigned)[1])

    def test_original_blob_retained_before_semantic_rejection(self):
        self.add()
        raw = b"not a plist"
        with sqlite3.connect(self.database) as c:
            c.execute("UPDATE ZSHORTCUTACTIONS SET ZDATA=?", (raw,))
        retained = []
        with self.assertRaises(Exception):
            identity.read_library(self.database, self.expected["expectedName"], self.unsigned,
                                  save_blob=lambda row, value: retained.append((row, value)) or "raw")
        self.assertEqual(retained, [(1, raw)])

    def test_boolean_number_and_nested_types_are_not_collapsed(self):
        for number, replacement in enumerate((1, False, 0.0, "0", [], {}, b"0"), 1):
            with self.subTest(replacement=repr(replacement)):
                actions = copy.deepcopy(self.actions)
                actions[0]["WFWorkflowActionParameters"]["number"] = replacement
                self.add(number, name="type-" + str(number), actions=actions)
                row = self.read("type-" + str(number))["records"][0]
                self.assertFalse(row["actionsMatchUnsigned"])
        self.assertNotEqual(identity.typed_tree([True]), identity.typed_tree([1]))
        self.assertNotEqual(identity.typed_tree([False]), identity.typed_tree([0]))

    def test_action_order_and_value_changes_are_rejected(self):
        for actions in ([*self.actions, *self.actions],
                        [{"WFWorkflowActionIdentifier": "different", "WFWorkflowActionParameters": {}}]):
            with self.subTest(actions=actions):
                with sqlite3.connect(self.database) as c:
                    c.execute("DELETE FROM ZSHORTCUT"); c.execute("DELETE FROM ZSHORTCUTACTIONS")
                self.add(actions=actions)
                self.assertFalse(self.read()["records"][0]["actionsMatchUnsigned"])

    def test_path_requires_exact_owned_device_and_no_symlink(self):
        self.assertEqual(identity.database_path(self.data, self.udid), self.database)
        with self.assertRaises(ValueError):
            identity.database_path(self.data, "00000000-0000-0000-0000-000000000001")
        alias = self.root / "alias"
        alias.symlink_to(self.data.parent.parent.parent, target_is_directory=True)
        with self.assertRaises(ValueError):
            identity.database_path(alias / "Devices" / self.udid / "data", self.udid)
        original = self.database.with_suffix(".original")
        self.database.rename(original)
        self.database.symlink_to(original)
        with self.assertRaisesRegex(ValueError, "DATABASE_PATH_SYMLINK"):
            identity.database_path(self.data, self.udid)

    def test_missing_database_is_not_absence(self):
        self.database.unlink()
        with self.assertRaises(ValueError):
            self.read()
        with self.assertRaises(FileNotFoundError):
            identity.database_path(self.data, self.udid)

    def test_unknown_schema_is_not_absence(self):
        with sqlite3.connect(self.database) as c:
            c.execute("ALTER TABLE ZSHORTCUT RENAME COLUMN ZNAME TO OTHER")
        with self.assertRaisesRegex(ValueError, "LIBRARY_SCHEMA"):
            self.read()

    def test_wrong_action_owner_and_missing_actions_are_rejected(self):
        self.add()
        with sqlite3.connect(self.database) as c:
            c.execute("UPDATE ZSHORTCUTACTIONS SET ZSHORTCUT=2")
        with self.assertRaisesRegex(ValueError, "LIBRARY_ACTION_OWNER"):
            self.read()
        with sqlite3.connect(self.database) as c:
            c.execute("DELETE FROM ZSHORTCUTACTIONS")
        with self.assertRaisesRegex(ValueError, "LIBRARY_ACTION_OWNER"):
            self.read()

    def test_malformed_record_states_and_dates(self):
        self.add()
        for column, value in (("ZTOMBSTONED", 2), ("ZHIDDENFROMLIBRARYANDSYNC", 2),
                              ("ZACTIONCOUNT", -1), ("ZWORKFLOWID", "not-an-id"),
                              ("ZCREATIONDATE", None)):
            with self.subTest(column=column):
                with sqlite3.connect(self.database) as c:
                    original = c.execute("SELECT " + column + " FROM ZSHORTCUT").fetchone()[0]
                    c.execute("UPDATE ZSHORTCUT SET " + column + "=?", (value,))
                with self.assertRaises((ValueError, TypeError)):
                    self.read()
                with sqlite3.connect(self.database) as c:
                    c.execute("UPDATE ZSHORTCUT SET " + column + "=?", (original,))

    def test_duplicate_uuid_is_rejected(self):
        identifier = self.add()
        self.add(2, workflow=identifier)
        with self.assertRaisesRegex(ValueError, "LIBRARY_RECORD_IDENTITY_DUPLICATE"):
            self.read()

    def test_query_bound_does_not_truncate_to_first_match(self):
        for number in range(1, 34):
            self.add(number)
        with self.assertRaisesRegex(ValueError, "LIBRARY_MATCH_BOUNDS"):
            self.read()

    def test_fresh_absent_to_unique_original_record_join(self):
        before, after, dispatch = self.pair()
        result = identity.bind_new_record(before, after, self.expected, dispatch)
        self.assertTrue(result["beforeExactNameAbsent"])
        self.assertTrue(result["afterExactNameUnique"])
        self.assertTrue(result["storedActionsMatchUnsigned"])
        self.assertFalse(result["formalAcceptanceGranted"])
        self.assertFalse(result["runtimeExecuted"])

    def test_post_import_missing_or_duplicates_are_rejected(self):
        before, after, dispatch = self.pair()
        for rows in ([], [after["records"][0], copy.deepcopy(after["records"][0])]):
            with self.subTest(count=len(rows)):
                value = copy.deepcopy(after)
                value.update(records=rows, activeRecordCount=len(rows), matchingRecordCount=len(rows))
                with self.assertRaisesRegex(ValueError, "NO_UNIQUE_NEW_LIBRARY_RECORD"):
                    identity.bind_new_record(before, value, self.expected, dispatch)

    def test_post_import_hidden_or_changed_actions_are_rejected(self):
        before, after, dispatch = self.pair()
        for field, value in (("hidden", True), ("actionsMatchUnsigned", False),
                             ("actionsTypedSHA256", "0" * 64)):
            with self.subTest(field=field):
                changed = copy.deepcopy(after); changed["records"][0][field] = value
                with self.assertRaisesRegex(ValueError, "NEW_RECORD_ACTION_IDENTITY"):
                    identity.bind_new_record(before, changed, self.expected, dispatch)

    def test_preexisting_record_cannot_be_relabeled_as_fresh(self):
        before, after, dispatch = self.pair()
        before.update(records=copy.deepcopy(after["records"]), activeRecordCount=1, matchingRecordCount=1)
        with self.assertRaisesRegex(ValueError, "PREEXISTING_LIBRARY_RECORD"):
            identity.bind_new_record(before, after, self.expected, dispatch)

    def test_tombstoned_uuid_cannot_be_reused_as_new(self):
        before, after, dispatch = self.pair()
        row = copy.deepcopy(after["records"][0]); row["tombstoned"] = True
        before.update(records=[row], activeRecordCount=0, matchingRecordCount=1)
        with self.assertRaisesRegex(ValueError, "REUSED_LIBRARY_RECORD_UUID"):
            identity.bind_new_record(before, after, self.expected, dispatch)

    def test_context_and_signed_or_unsigned_inputs_are_exact(self):
        before, after, dispatch = self.pair()
        for key in sorted(identity.CONTEXT_KEYS):
            with self.subTest(contextField=key):
                changed = copy.deepcopy(after); changed["context"][key] = "different"
                with self.assertRaises(ValueError):
                    identity.bind_new_record(before, changed, self.expected, dispatch)
        for key in ("signedSHA256", "unsignedSHA256"):
            with self.subTest(input=key):
                changed = copy.deepcopy(after); changed[key] = "f" * 64
                with self.assertRaisesRegex(ValueError, "LIBRARY_OBSERVATION_ARTIFACTS"):
                    identity.bind_new_record(before, changed, self.expected, dispatch)

    def test_platform_scope_counts_and_status_are_not_inherited(self):
        before, after, dispatch = self.pair()
        mutations = {"actualPlatform": "linux", "status": "FAILED", "queryOnly": False,
                     "sourceSQLWrites": 1, "formalAcceptanceGranted": True,
                     "matchingRecordCount": 0, "activeRecordCount": 0,
                     "query": "SELECT FIRST", "queryName": "other", "stage": "before"}
        for key, value in mutations.items():
            with self.subTest(field=key):
                changed = copy.deepcopy(after); changed[key] = value
                with self.assertRaises(ValueError):
                    identity.bind_new_record(before, changed, self.expected, dispatch)

    def test_import_process_failure_is_not_overridden_by_library(self):
        before, after, dispatch = self.pair()
        for field, value in (("outcome", "TIMED_OUT"), ("timedOut", True), ("exitCode", 1),
                             ("exitCode", False), ("parentReaped", False)):
            with self.subTest(field=field, value=value):
                changed = dict(dispatch); changed[field] = value
                with self.assertRaisesRegex(ValueError, "LIBRARY_IMPORT_PROCESS"):
                    identity.bind_new_record(before, after, self.expected, changed)

    def test_preflight_import_and_postflight_timeline_is_required(self):
        before, after, dispatch = self.pair()
        for owner, field, value in (
            ("before", "readCompletedUTC", "2026-11-26T00:00:02+00:00"),
            ("after", "readStartedUTC", "2026-11-26T00:00:02+00:00"),
            ("dispatch", "completedUTC", "2026-11-26T00:00:01+00:00")):
            with self.subTest(owner=owner, field=field):
                values = {"before": copy.deepcopy(before), "after": copy.deepcopy(after),
                          "dispatch": copy.deepcopy(dispatch)}
                values[owner][field] = value
                with self.assertRaises(ValueError):
                    identity.bind_new_record(values["before"], values["after"], self.expected, values["dispatch"])

    def test_record_creation_is_within_this_import(self):
        before, after, dispatch = self.pair()
        for field, value in (("createdUTC", "2026-11-25T23:59:59+00:00"),
                             ("createdUTC", "2026-11-26T00:00:06+00:00"),
                             ("modifiedUTC", "2026-11-26T00:00:01+00:00"),
                             ("modifiedUTC", "2026-11-26T00:00:06+00:00")):
            with self.subTest(field=field, value=value):
                changed = copy.deepcopy(after); changed["records"][0][field] = value
                with self.assertRaisesRegex(ValueError, "NEW_RECORD_CREATION_TIMELINE"):
                    identity.bind_new_record(before, changed, self.expected, dispatch)

    def test_strict_context_json_and_timestamps(self):
        with self.assertRaises(ValueError):
            identity.strict_json(b'{"schema":1,"schema":1}')
        with self.assertRaises(ValueError):
            identity.strict_json(b'{"value":NaN}')
        with self.assertRaises(ValueError):
            identity.context({**self.expected, "extra": True})
        with self.assertRaises(ValueError):
            identity.instant("2026-11-26T00:00:00")
        self.assertEqual(identity.context(copy.deepcopy(self.expected)), self.expected)

    def test_failed_platform_is_retained_with_actual_platform(self):
        with mock.patch.object(identity.sys, "platform", "linux"):
            result = identity.observe(self.data, self.expected, "before", self.unsigned_path,
                                      self.signed_path, self.root / "platform-failure")
        self.assertEqual(result["status"], "FAILED")
        self.assertEqual(result["error"], "DARWIN_REQUIRED")
        self.assertEqual(result["actualPlatform"], "linux")
        self.assertEqual(result["nativeInvocationCount"], 0)
        self.assertEqual(identity.strict_json((self.root/"platform-failure/result.original.json").read_bytes()), result)

    def test_malformed_input_failure_is_retained_in_synthetic_darwin_double(self):
        self.unsigned_path.write_bytes(b"changed")
        with mock.patch.object(identity.sys, "platform", "darwin"):
            result = identity.observe(self.data, self.expected, "before", self.unsigned_path,
                                      self.signed_path, self.root / "input-failure")
        self.assertEqual(result["status"], "FAILED")
        self.assertEqual(result["error"], "LIBRARY_INPUT_HASH")
        self.assertEqual(result["nativeInvocationCount"], 0)
        self.assertTrue((self.root/"input-failure/result.original.json").is_file())

    def test_create_only_output_preserves_existing_originals(self):
        output = self.root / "existing"; output.mkdir(); (output/"keep").write_bytes(b"original")
        with self.assertRaisesRegex(ValueError, "LIBRARY_OUTPUT_CREATE_ONLY"):
            identity.observe(self.data, self.expected, "before", self.unsigned_path, self.signed_path, output)
        self.assertEqual((output/"keep").read_bytes(), b"original")


    def native_configuration(self):
        """Synthetic pinned files; subprocess is always mocked in these controls."""
        if hasattr(self, "probe_config"):
            return self.probe_config
        probe = self.root / "model-probe"
        probe.mkdir()
        self.probe_source = probe / "probe.m"
        self.probe_binary = probe / "probe"
        self.probe_source.write_bytes(b"synthetic source; never compiled or run\n")
        self.probe_binary.write_bytes(bytes.fromhex("cffaedfe0c000001") + b"synthetic executable; never run")
        self.probe_binary.chmod(0o700)
        sdk = probe / "iPhoneSimulator.sdk"
        sdk.mkdir()
        build = {"schema": identity.NATIVE_PROBE_BUILD_SCHEMA, "sourceCommitSha": "a" * 40,
                 "sourceSHA256": identity.sha(self.probe_source.read_bytes()),
                 "executableSHA256": identity.sha(self.probe_binary.read_bytes()),
                 "platform": "darwin", "exitCode": 0, "sdkPath": str(sdk),
                 "argv": ["/usr/bin/xcrun", "--sdk", "iphonesimulator", "clang", "-isysroot", str(sdk),
                          str(self.probe_source), "-o", str(self.probe_binary)]}
        self.probe_build = probe / "build.json"
        self.probe_build.write_bytes(identity.canonical(build))
        config = {"schema": identity.NATIVE_PROBE_CONFIG_SCHEMA, "sourceCommitSha": build["sourceCommitSha"],
                  "sourcePath": str(self.probe_source), "sourceSHA256": build["sourceSHA256"],
                  "executablePath": str(self.probe_binary), "executableSHA256": build["executableSHA256"],
                  "buildReceiptPath": str(self.probe_build),
                  "buildReceiptSHA256": identity.sha(self.probe_build.read_bytes())}
        if getattr(self, "native_config_version", 1) == 2:
            config.update(schema="cherri-native-action-model-probe-config/2",
                          modelSchema="cherri-native-action-model/2",
                          resourceProfile={"schema": "cherri-actionkit-initialization-budget/1",
                                           "nativeProbeSeconds": 12, "observationSeconds": 16})
        self.probe_config = probe / "config.json"
        self.probe_config.write_bytes(identity.canonical(config))
        self.expected[identity.NATIVE_PROBE_CONTEXT_KEY] = identity.sha(self.probe_config.read_bytes())
        return self.probe_config

    def synthetic_native_output(self, argv):
        self.assertEqual(argv[:4], ["/usr/bin/xcrun", "simctl", "spawn", self.udid])
        self.assertEqual(argv[4], str(self.probe_binary))
        self.assertEqual(argv[7], self.expected["expectedName"])
        stored, unsigned = Path(argv[5]).read_bytes(), Path(argv[6]).read_bytes()
        actions = plistlib.loads(stored)
        serialized = identity.base64.b64encode(plistlib.dumps(actions, fmt=plistlib.FMT_BINARY)).decode("ascii")
        return {"schema": identity.NATIVE_MODEL_SCHEMA, "actionsBlobSHA256": identity.sha(stored),
                "unsignedSHA256": identity.sha(unsigned), "nativeDecodedActionCount": len(actions),
                "nativeActions": [{"class": "WFCommentAction", "identifier": action["WFWorkflowActionIdentifier"],
                                   "serializedEqualToStored": True} for action in actions],
                "nativeSerializedActionsEqualStored": True, "nativeFileActionCount": len(actions),
                "nativeRecordPayloadCount": len(actions), "nativeSerializedActionsPlistBase64": serialized,
                "nativeRecordActionsPlistBase64": serialized, "deviceUdid": self.udid,
                "operatingSystemVersion": "synthetic non-native unit-test double"}

    def native_observation(self, stage, output, *, mutate=None, exit_code=0, timeout=False):
        config = self.native_configuration()
        def run(argv, *, stdout, stderr, timeout, check):
            result = self.synthetic_native_output(argv)
            if mutate:
                mutate(result, argv)
            stdout.write(identity.canonical(result) + b"\n")
            stderr.write(b"synthetic mocked native-model producer; no Apple execution\n")
            if timed_out:
                raise identity.subprocess.TimeoutExpired(argv, timeout)
            return identity.subprocess.CompletedProcess(argv, exit_code)
        timed_out = timeout
        with mock.patch.object(identity.sys, "platform", "darwin"), \
                mock.patch.object(identity.subprocess, "run", side_effect=run) as invoked:
            result = identity.observe(self.data, self.expected, stage, self.unsigned_path,
                                      self.signed_path, self.root / output, native_probe_config=config)
        return result, invoked.call_count

    def cached_count(self, value):
        with sqlite3.connect(self.database) as connection:
            connection.execute("UPDATE ZSHORTCUT SET ZACTIONCOUNT=?", (value,))

    def native_pair(self):
        self.native_configuration()
        before, calls = self.native_observation("before", "before-native")
        self.assertEqual(calls, 0)
        started = identity.now()
        created = (datetime.datetime.now(datetime.timezone.utc) -
                   datetime.datetime(2001, 1, 1, tzinfo=datetime.timezone.utc)).total_seconds()
        self.add(created=created, modified=created)
        self.cached_count(0)
        ended = identity.now()
        after, calls = self.native_observation("after", "after-native")
        self.assertEqual(calls, 1)
        dispatch = {"outcome": "EXITED", "timedOut": False, "exitCode": 0, "parentReaped": True,
                    "startedUTC": started, "completedUTC": ended}
        return before, after, dispatch

    def test_cached_count_mismatch_keeps_original_failure_without_native_opt_in(self):
        self.add()
        self.cached_count(0)
        raw_before = self.database.read_bytes()
        with self.assertRaisesRegex(ValueError, "LIBRARY_STORED_ACTIONS"):
            self.read()
        with mock.patch.object(identity.sys, "platform", "darwin"):
            result = identity.observe(self.data, self.expected, "after", self.unsigned_path,
                                      self.signed_path, self.root / "count-failure")
        self.assertEqual(result["error"], "LIBRARY_STORED_ACTIONS")
        self.assertEqual(result["nativeActionModelProbeInvocationCount"], 0)
        self.assertTrue((self.root / "count-failure/record-1-actions.original.plist").is_file())
        self.assertEqual(self.database.read_bytes(), raw_before)

    def test_native_probe_pin_without_configuration_cannot_downgrade(self):
        self.native_configuration()
        with mock.patch.object(identity.sys, "platform", "darwin"):
            result = identity.observe(self.data, self.expected, "before", self.unsigned_path,
                                      self.signed_path, self.root / "missing-config")
        self.assertEqual(result["error"], "NATIVE_PROBE_CONFIG_REQUIRED")
        self.assertEqual(result["nativeActionModelProbeInvocationCount"], 0)

    def test_opt_in_native_model_qualifies_exact_metadata_discrepancy_only(self):
        before, after, dispatch = self.native_pair()
        self.assertEqual(after["status"], "OBSERVED")
        row = after["records"][0]
        self.assertEqual((row["actionCount"], row["cachedActionCount"], row["storedActionCount"],
                          row["expectedActionCount"]), (0, 0, 1, 1))
        self.assertFalse(row["cachedActionCountMatchesStored"])
        self.assertEqual(row["countValidation"], "NATIVE_ACTION_MODEL_CONFIRMED_METADATA_DISCREPANCY")
        self.assertEqual(after["nativeInvocationCount"], 0)
        self.assertEqual(after["nativeActionModelProbeInvocationCount"], 1)
        self.assertEqual(after["sourceSQLWrites"], 0)
        proof = row["nativeActionModel"]
        self.assertEqual(proof["actionsBlobSHA256"],
                         identity.sha(Path(proof["actionsFile"]).read_bytes()))
        self.assertEqual(proof["stdoutSHA256"], identity.sha(Path(proof["stdoutFile"]).read_bytes()))
        binding = identity.bind_new_record(before, after, self.expected, dispatch)
        self.assertEqual(binding["nativeRecord"]["cachedActionCount"], 0)
        self.assertFalse(binding["runtimeExecuted"])
        self.assertFalse(binding["formalAcceptanceGranted"])

    def test_cached_equal_route_does_not_launch_a_probe(self):
        self.add()
        result, calls = self.native_observation("after", "matching-count")
        self.assertEqual(result["status"], "OBSERVED")
        self.assertEqual(calls, 0)
        self.assertEqual(result["records"][0]["countValidation"], "CACHED_MATCHES_STORED")
        self.assertNotIn("nativeActionModel", result["records"][0])

    def test_mismatched_expected_graph_never_reaches_native_probe(self):
        changed = copy.deepcopy(self.actions)
        changed[0]["WFWorkflowActionParameters"]["number"] = False
        self.add(actions=changed)
        self.cached_count(0)
        result, calls = self.native_observation("after", "different-graph")
        self.assertEqual(result["error"], "NATIVE_MODEL_EXPECTED_GRAPH")
        self.assertEqual(calls, 0)
        self.assertEqual(result["nativeActionModelProbeInvocationCount"], 0)

    def test_native_model_corruption_fails_closed_with_original_streams(self):
        self.add()
        self.cached_count(0)
        mutations = {
            "unknown field": lambda value: value.update(unknown=True),
            "wrong schema": lambda value: value.update(schema="unknown"),
            "wrong device": lambda value: value.update(deviceUdid=str(uuid.UUID(int=99)).upper()),
            "wrong stored blob": lambda value: value.update(actionsBlobSHA256="0" * 64),
            "wrong unsigned": lambda value: value.update(unsignedSHA256="0" * 64),
            "boolean decoded count": lambda value: value.update(nativeDecodedActionCount=True),
            "zero native file count": lambda value: value.update(nativeFileActionCount=0),
            "wrong record payload count": lambda value: value.update(nativeRecordPayloadCount=2),
            "serialization not equal": lambda value: value.update(nativeSerializedActionsEqualStored=False),
            "missing action": lambda value: value["nativeActions"][0].update({"class": "WFMissingAction"}),
            "abstract action": lambda value: value["nativeActions"][0].update({"class": "WFAction"}),
            "unknown action identifier": lambda value: value["nativeActions"][0].update(identifier="unknown"),
            "row serialization changed": lambda value: value["nativeActions"][0].update(serializedEqualToStored=False),
            "unknown row field": lambda value: value["nativeActions"][0].update(unknown=True),
            "no decoded actions": lambda value: value.update(nativeActions=[]),
            "invalid base64": lambda value: value.update(nativeSerializedActionsPlistBase64="%%%not-base64"),
            "xml instead of native binary": lambda value: value.update(
                nativeRecordActionsPlistBase64=identity.base64.b64encode(plistlib.dumps(self.actions)).decode("ascii")),
        }
        for number, (title, mutate) in enumerate(mutations.items()):
            with self.subTest(corruption=title):
                result, calls = self.native_observation("after", "native-corrupt-" + str(number),
                                                       mutate=lambda value, argv: mutate(value))
                self.assertEqual(result["status"], "FAILED")
                self.assertEqual(calls, 1)
                self.assertEqual(result["nativeActionModelProbeInvocationCount"], 1)
                self.assertTrue((self.root / ("native-corrupt-" + str(number)) /
                                 "record-1-native-model.stdout.original").is_file())
                self.assertNotIn("records", result)

    def test_actual_serialized_native_values_keep_bool_int_uid_types(self):
        self.add()
        self.cached_count(0)
        for number, replacement in enumerate((False, 0.0, plistlib.UID(0), "0")):
            with self.subTest(replacement=repr(replacement)):
                def mutate(value, argv):
                    changed = copy.deepcopy(self.actions)
                    changed[0]["WFWorkflowActionParameters"]["number"] = replacement
                    value["nativeSerializedActionsPlistBase64"] = identity.base64.b64encode(
                        plistlib.dumps(changed, fmt=plistlib.FMT_BINARY)).decode("ascii")
                result, calls = self.native_observation("after", "native-type-" + str(number), mutate=mutate)
                self.assertEqual(result["error"], "NATIVE_MODEL_TYPED_GRAPH")
                self.assertEqual(calls, 1)

    def test_typed_digest_retains_mixed_signed_zero_and_native_scalar_types(self):
        mixed, positive = [0.0, -0.0], [0.0, 0.0]
        # Causal reproduction of the old serializer's interning collision.
        self.assertEqual(plistlib.dumps(mixed, fmt=plistlib.FMT_BINARY),
                         plistlib.dumps(positive, fmt=plistlib.FMT_BINARY))
        self.assertNotEqual(identity.typed_tree(mixed), identity.typed_tree(positive))
        self.assertNotEqual(identity.typed_tree(positive), identity.typed_tree(mixed))
        self.assertNotEqual(identity.typed_tree([-0.0, 0.0]), identity.typed_tree([-0.0, -0.0]))
        for left, right in ((0, False), (1, True), (0, 0.0), (0, plistlib.UID(0)),
                            (b"x", "x"), (datetime.datetime(2026, 1, 1), "2026-01-01T00:00:00.000000")):
            with self.subTest(left=repr(left), right=repr(right)):
                self.assertNotEqual(identity.typed_tree([left]), identity.typed_tree([right]))
        self.assertEqual(identity.typed_tree({"second": 2, "first": 1}),
                         identity.typed_tree({"first": 1, "second": 2}))
        for invalid in (float("inf"), float("nan"), 1 << 64, -(1 << 63) - 1):
            with self.subTest(invalid=repr(invalid)), self.assertRaises(ValueError):
                identity.typed_tree([invalid])

    def test_native_signed_zero_change_is_rejected_in_both_payloads(self):
        def binary(actions, negative_zero):
            value = copy.deepcopy(actions)
            # Keep distinct object-table slots before replacing the -1.0 bytes.
            value[0]["WFWorkflowActionParameters"]["zeroPair"] = [0.0, -1.0 if negative_zero else 0.0]
            raw = plistlib.dumps(value, fmt=plistlib.FMT_BINARY)
            if negative_zero:
                marker = b"\x23" + struct.pack(">d", -1.0)
                self.assertEqual(raw.count(marker), 1)
                raw = raw.replace(marker, b"\x23" + struct.pack(">d", -0.0), 1)
            return raw
        for negative in (False, True):
            for field in ("nativeSerializedActionsPlistBase64", "nativeRecordActionsPlistBase64"):
                with self.subTest(expectedNegativeZero=negative, field=field):
                    self.actions[0]["WFWorkflowActionParameters"]["zeroPair"] = [0.0, -0.0 if negative else 0.0]
                    self.unsigned = plistlib.dumps({"WFWorkflowActions": self.actions})
                    self.unsigned_path.write_bytes(self.unsigned)
                    self.expected["unsignedSHA256"] = identity.sha(self.unsigned)
                    stored, changed = binary(self.actions, negative), binary(self.actions, not negative)
                    self.assertNotEqual(identity.typed_tree(plistlib.loads(stored)),
                                        identity.typed_tree(plistlib.loads(changed)))
                    with sqlite3.connect(self.database) as connection:
                        connection.execute("DELETE FROM ZSHORTCUT")
                        connection.execute("DELETE FROM ZSHORTCUTACTIONS")
                    self.add()
                    with sqlite3.connect(self.database) as connection:
                        connection.execute("UPDATE ZSHORTCUTACTIONS SET ZDATA=?", (stored,))
                    self.cached_count(0)
                    def mutate(value, argv):
                        for key in ("nativeSerializedActionsPlistBase64", "nativeRecordActionsPlistBase64"):
                            value[key] = identity.base64.b64encode(stored).decode("ascii")
                        value[field] = identity.base64.b64encode(changed).decode("ascii")
                    result, calls = self.native_observation(
                        "after", "native-zero-" + str(negative) + "-" + field, mutate=mutate)
                    self.assertEqual(result["error"], "NATIVE_MODEL_TYPED_GRAPH")
                    self.assertEqual(calls, 1)

    def test_native_process_nonzero_and_timeout_never_admit(self):
        self.add()
        self.cached_count(0)
        for title, code, timed_out in (("nonzero", 7, False), ("timeout", 0, True)):
            with self.subTest(process=title):
                result, calls = self.native_observation("after", title, exit_code=code, timeout=timed_out)
                self.assertEqual(result["status"], "FAILED")
                self.assertEqual(result["error"], "NATIVE_PROBE_TIMEOUT" if timed_out else "NATIVE_PROBE_PROCESS")
                self.assertEqual(calls, 1)
                self.assertEqual(result["nativeActionModelProbeInvocationCount"], 1)
                original = identity.strict_json((self.root / title /
                    "record-1-native-model.process.original.json").read_bytes())
                self.assertEqual(original["timedOut"], timed_out)
                self.assertTrue(original["parentReaped"])

    def test_probe_source_change_during_process_is_rejected(self):
        self.add()
        self.cached_count(0)
        def mutate(value, argv):
            self.probe_source.write_bytes(b"changed after native process start")
        result, calls = self.native_observation("after", "changed-probe", mutate=mutate)
        self.assertEqual(result["error"], "NATIVE_PROBE_CHANGED")
        self.assertEqual(calls, 1)

    def test_configuration_context_unknowns_and_symlinks_are_rejected(self):
        path = self.native_configuration()
        original = path.read_bytes()
        path.write_bytes(original + b"\n")
        with mock.patch.object(identity.sys, "platform", "darwin"), \
                mock.patch.object(identity.subprocess, "run") as run:
            result = identity.observe(self.data, self.expected, "before", self.unsigned_path,
                                      self.signed_path, self.root / "config-changed", native_probe_config=path)
        self.assertEqual(result["error"], "NATIVE_PROBE_CONTEXT_HASH")
        run.assert_not_called()
        path.write_bytes(original)
        alias = self.root / "probe-alias.json"
        alias.symlink_to(path)
        with mock.patch.object(identity.sys, "platform", "darwin"):
            result = identity.observe(self.data, self.expected, "before", self.unsigned_path,
                                      self.signed_path, self.root / "config-alias", native_probe_config=alias)
        self.assertEqual(result["error"], "NATIVE_PROBE_PATH_SYMLINK")
        with self.assertRaisesRegex(ValueError, "CONTEXT_NATIVE_PROBE"):
            identity.context({**self.expected, identity.NATIVE_PROBE_CONTEXT_KEY: True})

    def test_binding_revalidates_native_model_context_process_and_typed_bytes(self):
        before, after, dispatch = self.native_pair()
        mutations = {
            "row identity": lambda row, proof: proof.update(rowId=2),
            "row bool identity": lambda row, proof: proof.update(rowId=True),
            "UUID": lambda row, proof: proof.update(workflowUUID=str(uuid.UUID(int=99)).upper()),
            "source context": lambda row, proof: proof["context"].update(compilerCommitSha="f" * 40),
            "config pin": lambda row, proof: proof.update(configSHA256="0" * 64),
            "binary argv": lambda row, proof: proof["argv"].__setitem__(4, "/unapproved-probe"),
            "simulator argv": lambda row, proof: proof["argv"].__setitem__(3, str(uuid.UUID(int=9)).upper()),
            "extra argv": lambda row, proof: proof["argv"].append("--write"),
            "exit boolean": lambda row, proof: proof.update(exitCode=False),
            "timeout": lambda row, proof: proof.update(timedOut=True),
            "unreaped process": lambda row, proof: proof.update(parentReaped=False),
            "stream altered": lambda row, proof: proof.update(stdout=proof["stdout"] + " "),
            "claim cached equality": lambda row, proof: row.update(cachedActionCountMatchesStored=True),
            "dropped model": lambda row, proof: row.pop("nativeActionModel"),
            "empty stored graph count": lambda row, proof: row.update(storedActionCount=0),
        }
        for title, mutate in mutations.items():
            with self.subTest(corruption=title):
                changed = copy.deepcopy(after)
                row = changed["records"][0]
                mutate(row, row["nativeActionModel"])
                with self.assertRaises(ValueError):
                    identity.bind_new_record(before, changed, self.expected, dispatch)

    def test_native_model_does_not_override_import_process_or_creation_time(self):
        before, after, dispatch = self.native_pair()
        failed = {**dispatch, "exitCode": 1}
        with self.assertRaisesRegex(ValueError, "LIBRARY_IMPORT_PROCESS"):
            identity.bind_new_record(before, after, self.expected, failed)
        stale = copy.deepcopy(after)
        stale["records"][0]["createdUTC"] = "2026-01-01T00:00:00+00:00"
        with self.assertRaisesRegex(ValueError, "NEW_RECORD_CREATION_TIMELINE"):
            identity.bind_new_record(before, stale, self.expected, dispatch)



    def test_native_serialized_action_order_must_match_with_same_identifiers(self):
        second = copy.deepcopy(self.actions[0])
        second["WFWorkflowActionParameters"]["WFCommentActionText"] = "second distinct action"
        self.actions.append(second)
        self.unsigned = plistlib.dumps({"WFWorkflowActions": self.actions})
        self.unsigned_path.write_bytes(self.unsigned)
        self.expected["unsignedSHA256"] = identity.sha(self.unsigned)
        self.add()
        self.cached_count(0)
        def mutate(value, argv):
            value["nativeSerializedActionsPlistBase64"] = identity.base64.b64encode(
                plistlib.dumps(list(reversed(self.actions)), fmt=plistlib.FMT_BINARY)).decode("ascii")
        result, calls = self.native_observation("after", "native-order", mutate=mutate)
        self.assertEqual(result["error"], "NATIVE_MODEL_TYPED_GRAPH")
        self.assertEqual(calls, 1)

    def test_native_probe_invocation_count_is_not_a_self_reported_override(self):
        before, after, dispatch = self.native_pair()
        for count in (0, 2, True):
            with self.subTest(count=count):
                changed = copy.deepcopy(after)
                changed["nativeActionModelProbeInvocationCount"] = count
                with self.assertRaisesRegex(ValueError, "LIBRARY_NATIVE_PROBE_COUNT"):
                    identity.bind_new_record(before, changed, self.expected, dispatch)


    def prepare_nothing_graph(self, original_parameters=None, *, include_parameters=False):
        self.native_config_version = 2
        # A comment followed by Nothing; these are synthetic typed fixtures.
        # The only candidate representation addition is at index 1.
        self.actions = [
            {"WFWorkflowActionIdentifier": "is.workflow.actions.comment",
             "WFWorkflowActionParameters": {"WFCommentActionText": "preserve exact other row",
                                            "number": 0, "flag": False}},
            {"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"},
        ]
        if include_parameters:
            self.actions[1]["WFWorkflowActionParameters"] = original_parameters
        self.unsigned = plistlib.dumps({"WFWorkflowActions": self.actions}, fmt=plistlib.FMT_BINARY)
        self.unsigned_path.write_bytes(self.unsigned)
        self.expected["unsignedSHA256"] = identity.sha(self.unsigned)
        with sqlite3.connect(self.database) as connection:
            connection.execute("DELETE FROM ZSHORTCUT")
            connection.execute("DELETE FROM ZSHORTCUTACTIONS")

    def synthetic_nothing_v2(self, value, argv, surfaces=("nativeSerializedActions", "nativeRecordActions")):
        original = plistlib.loads(Path(argv[5]).read_bytes())
        native = copy.deepcopy(original)
        native[1]["WFWorkflowActionParameters"] = {}
        value.update(schema="cherri-native-action-model/2", representationDifferences=[])
        value["nativeActions"][1]["class"] = "WFNothingAction"
        value["nativeActions"][1]["serializedEqualToStored"] = "nativeSerializedActions" not in surfaces
        for surface, field, equality in (
                ("nativeSerializedActions", "nativeSerializedActionsPlistBase64", "nativeSerializedActionsEqualStored"),
                ("nativeRecordActions", "nativeRecordActionsPlistBase64", "nativeRecordActionsEqualStored")):
            changed = surface in surfaces
            value[field] = identity.base64.b64encode(plistlib.dumps(
                native if changed else original, fmt=plistlib.FMT_BINARY)).decode("ascii")
            value[equality] = not changed
            if changed:
                value["representationDifferences"].append({
                    "surface": surface, "index": 1, "rule": "wf-nothing-absent-parameters-to-empty/1"})
        value["representationDifferences"].sort(key=lambda item: (item["surface"], item["index"]))

    def nothing_native_pair(self, label, *, surfaces=("nativeSerializedActions", "nativeRecordActions")):
        self.prepare_nothing_graph()
        self.native_configuration()
        before, calls = self.native_observation("before", label + "-before")
        self.assertEqual(calls, 0)
        started = identity.now()
        created = (datetime.datetime.now(datetime.timezone.utc) -
                   datetime.datetime(2001, 1, 1, tzinfo=datetime.timezone.utc)).total_seconds()
        self.add(created=created, modified=created)
        self.cached_count(0)
        ended = identity.now()
        after, calls = self.native_observation(
            "after", label + "-after", mutate=lambda value, argv: self.synthetic_nothing_v2(value, argv, surfaces))
        self.assertEqual(calls, 1)
        dispatch = {"outcome": "EXITED", "timedOut": False, "exitCode": 0, "parentReaped": True,
                    "startedUTC": started, "completedUTC": ended}
        return before, after, dispatch

    def test_native_v2_retains_raw_nothing_differences_on_each_surface(self):
        for number, surfaces in enumerate((("nativeSerializedActions", "nativeRecordActions"),
                                           ("nativeSerializedActions",), ("nativeRecordActions",), ())):
            with self.subTest(surfaces=surfaces):
                before, after, dispatch = self.nothing_native_pair("v2-positive-" + str(number), surfaces=surfaces)
                self.assertEqual(after["status"], "OBSERVED")
                row = after["records"][0]
                self.assertEqual((row["cachedActionCount"], row["storedActionCount"]), (0, 2))
                self.assertFalse(row["cachedActionCountMatchesStored"])
                proof = row["nativeActionModel"]
                self.assertEqual(proof["schema"], "cherri-native-action-model-evidence/2")
                stored = identity.base64.b64decode(proof["actionsPlistBase64"], validate=True)
                self.assertEqual(stored, Path(proof["actionsFile"]).read_bytes())
                self.assertEqual(identity.sha(stored), row["actionsBlobSHA256"])
                self.assertNotIn("WFWorkflowActionParameters", plistlib.loads(stored)[1])
                output = identity.strict_json(proof["stdout"].encode())
                self.assertIs(output["nativeSerializedActionsEqualStored"], "nativeSerializedActions" not in surfaces)
                self.assertIs(output["nativeRecordActionsEqualStored"], "nativeRecordActions" not in surfaces)
                self.assertEqual(output["representationDifferences"], [
                    {"surface": surface, "index": 1, "rule": "wf-nothing-absent-parameters-to-empty/1"}
                    for surface in sorted(surfaces)])
                binding = identity.bind_new_record(before, after, self.expected, dispatch)
                self.assertFalse(binding["runtimeExecuted"])
                self.assertFalse(binding["formalAcceptanceGranted"])
                self.assertEqual(after["nativeInvocationCount"], 0)
                self.assertEqual(after["sourceSQLWrites"], 0)

    def test_native_v1_cannot_use_v2_representation_equivalence(self):
        self.prepare_nothing_graph()
        self.add()
        self.cached_count(0)
        for number, change in enumerate(("keep-extra-fields", "remove-extra-fields", "lie-about-equality")):
            with self.subTest(change=change):
                def mutate(value, argv):
                    self.synthetic_nothing_v2(value, argv)
                    value["schema"] = "cherri-native-action-model/1"
                    if change != "keep-extra-fields":
                        value.pop("nativeRecordActionsEqualStored")
                        value.pop("representationDifferences")
                    if change == "lie-about-equality":
                        value["nativeSerializedActionsEqualStored"] = True
                        value["nativeActions"][1]["serializedEqualToStored"] = True
                result, calls = self.native_observation("after", "v1-no-rule-" + str(number), mutate=mutate)
                self.assertEqual(result["status"], "FAILED")
                self.assertNotIn("records", result)
                self.assertEqual(calls, 1)

    def test_native_v2_rejects_nonempty_wrong_type_and_other_nothing_fields(self):
        self.prepare_nothing_graph()
        self.add()
        self.cached_count(0)
        replacements = [{"unexpected": "value"}, [], False, 0, "", plistlib.UID(0)]
        mutations = [("parameters-" + str(index),
                      lambda action, replacement=replacement: action.update(WFWorkflowActionParameters=replacement))
                     for index, replacement in enumerate(replacements)]
        mutations += [
            ("missing-parameters", lambda action: action.pop("WFWorkflowActionParameters")),
            ("extra-UUID", lambda action: action.update(UUID="11111111-1111-1111-1111-111111111111")),
            ("extra-top-level-field", lambda action: action.update(Unexpected=False)),
            ("wrong-native-id", lambda action: action.update(WFWorkflowActionIdentifier="is.workflow.actions.comment")),
        ]
        for field in ("nativeSerializedActionsPlistBase64", "nativeRecordActionsPlistBase64"):
            for number, (title, corrupt) in enumerate(mutations):
                with self.subTest(surface=field, corruption=title):
                    def mutate(value, argv):
                        self.synthetic_nothing_v2(value, argv)
                        native = plistlib.loads(identity.base64.b64decode(value[field]))
                        corrupt(native[1])
                        value[field] = identity.base64.b64encode(
                            plistlib.dumps(native, fmt=plistlib.FMT_BINARY)).decode("ascii")
                    result, calls = self.native_observation(
                        "after", "v2-param-" + field + "-" + str(number), mutate=mutate)
                    self.assertEqual(result["status"], "FAILED")
                    self.assertNotIn("records", result)
                    self.assertEqual(calls, 1)
        for number, actual_class in enumerate(("WFCommentAction", "WFNothingActionSubclass", "WFMissingAction")):
            with self.subTest(actualClass=actual_class):
                def mutate(value, argv):
                    self.synthetic_nothing_v2(value, argv)
                    value["nativeActions"][1]["class"] = actual_class
                result, calls = self.native_observation("after", "v2-class-" + str(number), mutate=mutate)
                self.assertEqual(result["status"], "FAILED")
                self.assertEqual(calls, 1)

    def test_native_v2_rejects_original_parameters_and_hidden_other_row_changes(self):
        for number, original in enumerate(({}, {"original": "must remain"}, False, [], "empty", 0)):
            with self.subTest(originalParameters=repr(original)):
                self.prepare_nothing_graph(original, include_parameters=True)
                self.add()
                self.cached_count(0)
                result, calls = self.native_observation("after", "v2-original-" + str(number),
                                                       mutate=self.synthetic_nothing_v2)
                self.assertEqual(result["status"], "FAILED")
                self.assertEqual(calls, 1)
        self.prepare_nothing_graph()
        self.add()
        self.cached_count(0)
        for field in ("nativeSerializedActionsPlistBase64", "nativeRecordActionsPlistBase64"):
            for number, replacement in enumerate((False, 0.0, plistlib.UID(0), "0", -0.0)):
                with self.subTest(surface=field, hiddenReplacement=repr(replacement)):
                    def mutate(value, argv):
                        self.synthetic_nothing_v2(value, argv)
                        native = plistlib.loads(identity.base64.b64decode(value[field]))
                        native[0]["WFWorkflowActionParameters"]["number"] = replacement
                        value[field] = identity.base64.b64encode(
                            plistlib.dumps(native, fmt=plistlib.FMT_BINARY)).decode("ascii")
                        if field == "nativeSerializedActionsPlistBase64":
                            # Truthful flags cannot authorize this hidden difference.
                            value["nativeActions"][0]["serializedEqualToStored"] = False
                    result, calls = self.native_observation(
                        "after", "v2-hidden-" + field + "-" + str(number), mutate=mutate)
                    self.assertEqual(result["error"], "NATIVE_MODEL_TYPED_GRAPH")
                    self.assertEqual(calls, 1)

    def test_native_v2_requires_exact_ordered_typed_difference_inventory(self):
        self.prepare_nothing_graph()
        self.add()
        self.cached_count(0)
        mutations = {
            "empty": lambda value: value.update(representationDifferences=[]),
            "missing-surface": lambda value: value["representationDifferences"].pop(),
            "duplicate-row": lambda value: value["representationDifferences"].append(
                copy.deepcopy(value["representationDifferences"][0])),
            "reversed": lambda value: value["representationDifferences"].reverse(),
            "wrong-index": lambda value: value["representationDifferences"][0].update(index=0),
            "extra-index": lambda value: value["representationDifferences"].append(
                {"surface": "nativeRecordActions", "index": 0, "rule": "wf-nothing-absent-parameters-to-empty/1"}),
            "outside-index": lambda value: value["representationDifferences"][0].update(index=2),
            "negative-index": lambda value: value["representationDifferences"][0].update(index=-1),
            "boolean-index": lambda value: value["representationDifferences"][0].update(index=True),
            "real-index": lambda value: value["representationDifferences"][0].update(index=1.0),
            "unknown-rule": lambda value: value["representationDifferences"][0].update(rule="ignore-empty/1"),
            "unknown-surface": lambda value: value["representationDifferences"][0].update(surface="unsigned"),
            "unknown-entry-key": lambda value: value["representationDifferences"][0].update(ignoreUUID=True),
            "missing-entry-key": lambda value: value["representationDifferences"][0].pop("rule"),
            "wrong-inventory-kind": lambda value: value.update(representationDifferences={}),
        }
        for number, (title, corrupt) in enumerate(mutations.items()):
            with self.subTest(corruption=title):
                def mutate(value, argv):
                    self.synthetic_nothing_v2(value, argv)
                    corrupt(value)
                result, calls = self.native_observation("after", "v2-inventory-" + str(number), mutate=mutate)
                self.assertEqual(result["error"], "NATIVE_MODEL_REPRESENTATION_INVENTORY")
                self.assertEqual(calls, 1)

    def test_native_v2_requires_truthful_raw_equality_flags(self):
        self.prepare_nothing_graph()
        self.add()
        self.cached_count(0)
        mutations = {
            "array-lie": lambda value: value.update(nativeSerializedActionsEqualStored=True),
            "record-lie": lambda value: value.update(nativeRecordActionsEqualStored=True),
            "array-zero": lambda value: value.update(nativeSerializedActionsEqualStored=0),
            "record-zero": lambda value: value.update(nativeRecordActionsEqualStored=0),
            "row-lie": lambda value: value["nativeActions"][1].update(serializedEqualToStored=True),
            "row-zero": lambda value: value["nativeActions"][1].update(serializedEqualToStored=0),
            "unchanged-row-lie": lambda value: value["nativeActions"][0].update(serializedEqualToStored=False),
        }
        for number, (title, corrupt) in enumerate(mutations.items()):
            with self.subTest(corruption=title):
                def mutate(value, argv):
                    self.synthetic_nothing_v2(value, argv)
                    corrupt(value)
                result, calls = self.native_observation("after", "v2-raw-flag-" + str(number), mutate=mutate)
                self.assertEqual(result["status"], "FAILED")
                self.assertEqual(calls, 1)
        def claim_difference_on_equal_record(value, argv):
            self.synthetic_nothing_v2(value, argv, surfaces=("nativeSerializedActions",))
            value["nativeRecordActionsEqualStored"] = False
        result, calls = self.native_observation("after", "v2-equal-record-flag", mutate=claim_difference_on_equal_record)
        self.assertEqual(result["error"], "NATIVE_MODEL_RAW_EQUALITY")
        self.assertEqual(calls, 1)

    def test_native_v2_binding_rechecks_original_blob_and_evidence_schema(self):
        before, after, dispatch = self.nothing_native_pair("v2-binding")
        self.assertEqual(after["status"], "OBSERVED")
        proof = after["records"][0]["nativeActionModel"]
        raw = identity.base64.b64decode(proof["actionsPlistBase64"])
        changed = plistlib.loads(raw)
        changed[1]["WFWorkflowActionParameters"] = {}
        mutations = {
            "drop-original": lambda item: item.pop("actionsPlistBase64"),
            "unknown-proof-field": lambda item: item.update(ignoredFields=["UUID"]),
            "invalid-original-base64": lambda item: item.update(actionsPlistBase64="not-base64"),
            "changed-original-bytes": lambda item: item.update(actionsPlistBase64=identity.base64.b64encode(
                raw + b"\n").decode("ascii")),
            "changed-original-graph": lambda item: item.update(actionsPlistBase64=identity.base64.b64encode(
                plistlib.dumps(changed, fmt=plistlib.FMT_BINARY)).decode("ascii")),
            "wrong-evidence-version": lambda item: item.update(schema="cherri-native-action-model-evidence/1"),
        }
        for title, corrupt in mutations.items():
            with self.subTest(corruption=title):
                mutated = copy.deepcopy(after)
                corrupt(mutated["records"][0]["nativeActionModel"])
                with self.assertRaises(ValueError):
                    identity.bind_new_record(before, mutated, self.expected, dispatch)
        row = after["records"][0]
        with self.assertRaisesRegex(ValueError, "NATIVE_MODEL_STORED_GRAPH"):
            identity.validate_native_model_stdout(proof["stdout"].encode(), row, self.expected)

    def select_native_resource_profile(self, version):
        path = self.native_configuration()
        config = identity.strict_json(path.read_bytes())
        if version == 1:
            config["schema"] = "cherri-native-action-model-probe-config/1"
            config.pop("modelSchema", None)
            config.pop("resourceProfile", None)
        else:
            self.assertEqual(version, 2)
            config.update(schema="cherri-native-action-model-probe-config/2",
                          modelSchema="cherri-native-action-model/2",
                          resourceProfile={"schema": "cherri-actionkit-initialization-budget/1",
                                           "nativeProbeSeconds": 12, "observationSeconds": 16})
        path.write_bytes(identity.canonical(config))
        self.expected[identity.NATIVE_PROBE_CONTEXT_KEY] = identity.sha(path.read_bytes())
        return path

    def direct_native_probe(self, label, version):
        config = self.select_native_resource_profile(version)
        output = self.root / label
        output.mkdir()
        def original(name, raw):
            with (output / name).open("xb") as stream:
                stream.write(raw)
            return name
        # Synthetic constructor double only; the owned timeout child below runs on the real host.
        with mock.patch.object(identity.sys, "platform", "darwin"):
            probe = identity.NativeActionModelProbe(self.expected, config, output, self.unsigned, original)
        measured = identity.read_library(self.database, self.expected["expectedName"], self.unsigned,
            save_blob=lambda number, raw: original("record-" + str(number) + "-actions.original.plist", raw))
        row = measured["records"][0]
        row["actionIdentifiers"] = identity.native_action_identifiers(self.actions)
        blob = (output / row["actionsOriginalFile"]).read_bytes()
        return probe, row, blob, output

    @staticmethod
    def exact_native_v2(value, argv):
        value.update(schema="cherri-native-action-model/2", nativeRecordActionsEqualStored=True,
                     representationDifferences=[])

    def test_versioned_resource_limits_are_selected_before_native_output(self):
        self.add()
        for version, probe_seconds, observation_seconds in ((1, 6, 8), (2, 12, 16)):
            with self.subTest(configVersion=version):
                probe, row, blob, output = self.direct_native_probe("fixed-budget-" + str(version), version)
                self.assertEqual((probe.probe_seconds, probe.observation_seconds),
                                 (probe_seconds, observation_seconds))
                def run(argv, *, stdout, stderr, timeout, check):
                    self.assertEqual(timeout, probe_seconds)
                    self.assertFalse(check)
                    value = self.synthetic_native_output(argv)
                    if version == 2:
                        self.exact_native_v2(value, argv)
                    stdout.write(identity.canonical(value))
                    return identity.subprocess.CompletedProcess(argv, 0)
                with mock.patch.object(identity.subprocess, "run", side_effect=run) as called:
                    proof = probe.verify(row, blob, self.actions, 1000)
                self.assertEqual(called.call_count, 1)
                self.assertEqual(proof["schema"], "cherri-native-action-model-evidence/" + str(version))
                process = identity.strict_json((output / "record-1-native-model.process.original.json").read_bytes())
                self.assertEqual(process["timeoutSeconds"], probe_seconds)
                self.assertEqual(process["configuredModelSchema"], "cherri-native-action-model/" + str(version))
                self.assertFalse(process["deadlineExceeded"])
                self.assertTrue(process["parentReaped"])
                if version == 2:
                    self.assertEqual(proof["probeTimeoutSeconds"], 12)
                    self.assertGreaterEqual(proof["probeElapsedSeconds"], 0)
                    self.assertLessEqual(proof["probeElapsedSeconds"], 12)

    def test_versioned_resource_profile_rejects_arbitrary_budgets_and_schema_confusion(self):
        path = self.select_native_resource_profile(2)
        original = identity.strict_json(path.read_bytes())
        build = self.probe_build.read_bytes()
        valid = identity.native_probe_configuration(path.read_bytes(), build)
        self.assertEqual(identity.native_probe_limits(valid), ("cherri-native-action-model/2", 12, 16))
        mutations = [
            ("schema-one-with-profile", lambda value: value.update(schema="cherri-native-action-model-probe-config/1")),
            ("unknown-schema", lambda value: value.update(schema="cherri-native-action-model-probe-config/3")),
            ("missing-model", lambda value: value.pop("modelSchema")),
            ("wrong-model", lambda value: value.update(modelSchema="cherri-native-action-model/1")),
            ("missing-profile", lambda value: value.pop("resourceProfile")),
            ("null-profile", lambda value: value.update(resourceProfile=None)),
            ("extra-profile-field", lambda value: value["resourceProfile"].update(otherAllowance=100)),
            ("unknown-profile", lambda value: value["resourceProfile"].update(schema="cherri-actionkit-initialization-budget/2")),
            ("missing-profile-schema", lambda value: value["resourceProfile"].pop("schema")),
        ]
        for key, fixed in (("nativeProbeSeconds", 12), ("observationSeconds", 16)):
            for replacement in (fixed + 1, fixed - 1, 999999, 0, -1, float(fixed), True, False, str(fixed), None):
                mutations.append((key + "-" + repr(replacement),
                    lambda value, key=key, replacement=replacement: value["resourceProfile"].update({key: replacement})))
            mutations.append((key + "-missing", lambda value, key=key: value["resourceProfile"].pop(key)))
        for label, mutate in mutations:
            with self.subTest(profileMutation=label):
                value = copy.deepcopy(original)
                mutate(value)
                with self.assertRaises(ValueError):
                    identity.native_probe_configuration(identity.canonical(value), build)
        self.select_native_resource_profile(1)
        legacy = identity.native_probe_configuration(path.read_bytes(), build)
        self.assertEqual(identity.native_probe_limits(legacy), ("cherri-native-action-model/1", 6, 8))
        legacy["schema"] = "cherri-native-action-model-probe-config/2"
        with self.assertRaisesRegex(ValueError, "NATIVE_PROBE_CONFIG_FIELDS"):
            identity.native_probe_configuration(identity.canonical(legacy), build)

    def test_native_output_cannot_select_or_upgrade_its_own_resource_profile(self):
        self.add()
        self.cached_count(0)
        for version in (1, 2):
            with self.subTest(configVersion=version):
                self.select_native_resource_profile(version)
                mutate = self.exact_native_v2 if version == 1 else None
                result, calls = self.native_observation("after", "wrong-output-model-" + str(version), mutate=mutate)
                self.assertEqual(result["status"], "FAILED")
                self.assertEqual(result["error"], "NATIVE_MODEL_CONFIG_SCHEMA")
                self.assertEqual(calls, 1)
                self.assertNotIn("records", result)
                original = identity.strict_json((self.root / ("wrong-output-model-" + str(version)) /
                    "record-1-native-model.process.original.json").read_bytes())
                self.assertEqual(original["timeoutSeconds"], 6 if version == 1 else 12)
                self.assertEqual(original["configuredModelSchema"], "cherri-native-action-model/" + str(version))

    def test_late_successful_native_child_is_rejected_with_original_exit_and_reaping(self):
        self.add()
        for version, limit in ((1, 6), (2, 12)):
            with self.subTest(configVersion=version):
                probe, row, blob, output = self.direct_native_probe("late-native-" + str(version), version)
                def run(argv, *, stdout, stderr, timeout, check):
                    self.assertEqual(timeout, limit)
                    stdout.write(b'{"late":true}\n')
                    return identity.subprocess.CompletedProcess(argv, 0)
                with mock.patch.object(identity.subprocess, "run", side_effect=run), \
                        mock.patch.object(identity.time, "monotonic", side_effect=(100.0, 100.0 + limit + 0.25)):
                    with self.assertRaisesRegex(ValueError, "NATIVE_PROBE_DEADLINE"):
                        probe.verify(row, blob, self.actions, 1000)
                process = identity.strict_json((output / "record-1-native-model.process.original.json").read_bytes())
                self.assertEqual(process["exitCode"], 0)
                self.assertFalse(process["timedOut"])
                self.assertTrue(process["parentReaped"])
                self.assertTrue(process["deadlineExceeded"])
                self.assertEqual(process["elapsedSeconds"], limit + 0.25)
                self.assertEqual((output / "record-1-native-model.stdout.original").read_bytes(), b'{"late":true}\n')

    def test_remaining_observation_time_caps_native_probe_allowance(self):
        self.add()
        probe, row, blob, output = self.direct_native_probe("remaining-budget", 2)
        def run(argv, *, stdout, stderr, timeout, check):
            self.assertEqual(timeout, 0.75)
            value = self.synthetic_native_output(argv)
            self.exact_native_v2(value, argv)
            stdout.write(identity.canonical(value))
            return identity.subprocess.CompletedProcess(argv, 0)
        with mock.patch.object(identity.subprocess, "run", side_effect=run):
            proof = probe.verify(row, blob, self.actions, 0.75)
        self.assertEqual(proof["probeTimeoutSeconds"], 0.75)
        self.assertLess(proof["probeElapsedSeconds"], 0.75)
        for invalid in (0, -1, True, float("nan"), float("inf")):
            with self.subTest(remaining=repr(invalid)), self.assertRaisesRegex(ValueError, "LIBRARY_READ_DEADLINE"):
                probe.verify(row, blob, self.actions, invalid)

    def test_hung_owned_host_child_is_killed_reaped_and_retains_timeout_original(self):
        self.add()
        probe, row, blob, output = self.direct_native_probe("owned-host-timeout", 2)
        pid_path = output / "owned-child.pid"
        real_run = identity.subprocess.run
        def run(argv, *, stdout, stderr, timeout, check):
            # This is an owned host Python child, never an Apple process or Shortcut.
            self.assertEqual(argv[:4], ["/usr/bin/xcrun", "simctl", "spawn", self.udid])
            self.assertEqual(timeout, 0.3)
            return real_run([sys.executable, "-c",
                "import os,sys,time; from pathlib import Path; Path(sys.argv[1]).write_text(str(os.getpid())); time.sleep(60)",
                str(pid_path)], stdout=stdout, stderr=stderr, timeout=timeout, check=check)
        with mock.patch.object(identity.subprocess, "run", side_effect=run):
            with self.assertRaisesRegex(ValueError, "NATIVE_PROBE_TIMEOUT"):
                probe.verify(row, blob, self.actions, 0.3)
        pid = int(pid_path.read_text())
        with self.assertRaises(ChildProcessError):
            identity.os.waitpid(pid, identity.os.WNOHANG)
        with self.assertRaises(ProcessLookupError):
            identity.os.kill(pid, 0)
        process = identity.strict_json((output / "record-1-native-model.process.original.json").read_bytes())
        self.assertIsNone(process["exitCode"])
        self.assertTrue(process["timedOut"])
        self.assertTrue(process["parentReaped"])
        self.assertTrue(process["deadlineExceeded"])
        self.assertEqual(process["timeoutSeconds"], 0.3)
        self.assertLess(process["elapsedSeconds"], 3)

    def test_v2_observation_profile_is_bound_even_when_absence_launches_no_probe(self):
        self.select_native_resource_profile(2)
        before, calls = self.native_observation("before", "budget-bound-absence")
        self.assertEqual(before["schema"], "cherri-simulator-library-identity/2")
        self.assertEqual(calls, 0)
        resource = before["nativeModelResources"]
        self.assertEqual(resource["observationSeconds"], 16)
        self.assertEqual(identity.sha(resource["configOriginal"].encode()),
                         self.expected["nativeProbeConfigSHA256"])
        self.assertEqual(identity.admit_absence(before, self.expected)["admission"], "ABSENT_BEFORE_IMPORT")
        mutations = {
            "missing-resources": lambda value: value.pop("nativeModelResources"),
            "null-resources": lambda value: value.update(nativeModelResources=None),
            "unknown-resource-version": lambda value: value["nativeModelResources"].update(schema="unknown"),
            "unknown-resource-field": lambda value: value["nativeModelResources"].update(extra=16),
            "unbound-config": lambda value: value["nativeModelResources"].update(configOriginal=resource["configOriginal"] + "\n"),
            "unbound-build": lambda value: value["nativeModelResources"].update(buildReceiptOriginal=resource["buildReceiptOriginal"] + "\n"),
            "wrong-limit": lambda value: value["nativeModelResources"].update(observationSeconds=17),
            "float-limit": lambda value: value["nativeModelResources"].update(observationSeconds=16.0),
            "bool-limit": lambda value: value["nativeModelResources"].update(observationSeconds=True),
            "late-observation": lambda value: value["nativeModelResources"].update(elapsedSeconds=16.001),
            "negative-elapsed": lambda value: value["nativeModelResources"].update(elapsedSeconds=-1),
            "bool-elapsed": lambda value: value["nativeModelResources"].update(elapsedSeconds=False),
            "nan-elapsed": lambda value: value["nativeModelResources"].update(elapsedSeconds=float("nan")),
            "infinite-elapsed": lambda value: value["nativeModelResources"].update(elapsedSeconds=float("inf")),
            "late-read": lambda value: value.update(readSeconds=16.001),
            "bool-read": lambda value: value.update(readSeconds=False),
            "late-wall-clock": lambda value: value.update(readCompletedUTC=(
                identity.instant(value["readStartedUTC"]) + datetime.timedelta(seconds=17)).isoformat()),
            "v1-with-resources": lambda value: value.update(schema="cherri-simulator-library-identity/1"),
        }
        for label, mutate in mutations.items():
            with self.subTest(observationMutation=label):
                changed = copy.deepcopy(before)
                mutate(changed)
                with self.assertRaises(ValueError):
                    identity.admit_absence(changed, self.expected)

    def test_v2_binding_rechecks_deadlines_and_prevents_profile_downgrade(self):
        before, after, dispatch = self.nothing_native_pair("profile-binding")
        identity.bind_new_record(before, after, self.expected, dispatch)
        mutations = {
            "missing-timeout": lambda proof: proof.pop("probeTimeoutSeconds"),
            "oversized-timeout": lambda proof: proof.update(probeTimeoutSeconds=12.001),
            "zero-timeout": lambda proof: proof.update(probeTimeoutSeconds=0),
            "bool-timeout": lambda proof: proof.update(probeTimeoutSeconds=True),
            "nonfinite-timeout": lambda proof: proof.update(probeTimeoutSeconds=float("inf")),
            "negative-elapsed": lambda proof: proof.update(probeElapsedSeconds=-0.001),
            "late-elapsed": lambda proof: proof.update(probeElapsedSeconds=13),
            "bool-elapsed": lambda proof: proof.update(probeElapsedSeconds=False),
            "nonfinite-elapsed": lambda proof: proof.update(probeElapsedSeconds=float("nan")),
            "late-wall-clock": lambda proof: proof.update(completedUTC=(
                identity.instant(proof["startedUTC"]) + datetime.timedelta(seconds=13)).isoformat()),
        }
        for label, mutate in mutations.items():
            with self.subTest(proofMutation=label):
                changed = copy.deepcopy(after)
                mutate(changed["records"][0]["nativeActionModel"])
                with self.assertRaises(ValueError):
                    identity.bind_new_record(before, changed, self.expected, dispatch)
        for stages in (("before",), ("after",), ("before", "after")):
            with self.subTest(downgradedStages=stages):
                first, last = copy.deepcopy(before), copy.deepcopy(after)
                for stage, value in (("before", first), ("after", last)):
                    if stage in stages:
                        value["schema"] = "cherri-simulator-library-identity/1"
                        value.pop("nativeModelResources")
                with self.assertRaises(ValueError):
                    identity.bind_new_record(first, last, self.expected, dispatch)

    def test_enclosing_v2_deadline_includes_configuration_and_post_read_work(self):
        config = self.select_native_resource_profile(2)
        real_read = identity.read_library
        for label, seconds, expected_error in (
                ("setup-exhausted", 17, "LIBRARY_READ_DEADLINE"),
                ("postread-exhausted", 17, "LIBRARY_OBSERVATION_DEADLINE")):
            with self.subTest(expiredDuring=label):
                clock = [100.0]
                def read_library(*args, **kwargs):
                    self.assertEqual(kwargs["deadline"], 116.0)
                    if label == "setup-exhausted":
                        clock[0] += seconds
                    measured = real_read(*args, **kwargs)
                    if label == "postread-exhausted":
                        clock[0] += seconds
                    return measured
                with mock.patch.object(identity.sys, "platform", "darwin"), \
                        mock.patch.object(identity.time, "monotonic", side_effect=lambda: clock[0]), \
                        mock.patch.object(identity, "read_library", side_effect=read_library), \
                        mock.patch.object(identity.subprocess, "run") as native:
                    result = identity.observe(self.data, self.expected, "before", self.unsigned_path,
                        self.signed_path, self.root / label, native_probe_config=config)
                self.assertEqual(result["status"], "FAILED")
                self.assertEqual(result["error"], expected_error)
                self.assertEqual(result["nativeModelResources"]["elapsedSeconds"], 17)
                self.assertEqual(result["nativeActionModelProbeInvocationCount"], 0)
                native.assert_not_called()

    def test_read_deadline_cannot_be_expanded_by_a_caller(self):
        self.add()
        for supplied in (None, 1000.0):
            with self.subTest(deadline=supplied):
                with mock.patch.object(identity.time, "monotonic", side_effect=(100.0, 108.001)):
                    with self.assertRaisesRegex(ValueError, "LIBRARY_READ_DEADLINE"):
                        identity.read_library(self.database, self.expected["expectedName"], self.unsigned,
                                              deadline=supplied)


    def test_v1_representation_rejections_still_reach_semantics_under_legacy_profile(self):
        # Preserve the original three /1 representation controls at the /1
        # semantic boundary, independently of the newer model/config mismatch gate.
        self.prepare_nothing_graph()
        self.select_native_resource_profile(1)
        self.add()
        self.cached_count(0)
        for number, change in enumerate(("keep-extra-fields", "remove-extra-fields", "lie-about-equality")):
            with self.subTest(change=change):
                def mutate(value, argv):
                    self.synthetic_nothing_v2(value, argv)
                    value["schema"] = "cherri-native-action-model/1"
                    if change != "keep-extra-fields":
                        value.pop("nativeRecordActionsEqualStored")
                        value.pop("representationDifferences")
                    if change == "lie-about-equality":
                        value["nativeSerializedActionsEqualStored"] = True
                        value["nativeActions"][1]["serializedEqualToStored"] = True
                label = "v1-fixed-profile-semantics-" + str(number)
                result, calls = self.native_observation("after", label, mutate=mutate)
                self.assertEqual(result["status"], "FAILED")
                self.assertNotEqual(result["error"], "NATIVE_MODEL_CONFIG_SCHEMA")
                self.assertTrue(result["error"].startswith("NATIVE_MODEL_"), result)
                self.assertNotIn("records", result)
                self.assertEqual(calls, 1)
                process = identity.strict_json((self.root / label /
                    "record-1-native-model.process.original.json").read_bytes())
                self.assertEqual(process["timeoutSeconds"], 6)
                self.assertEqual(process["configuredModelSchema"], "cherri-native-action-model/1")


if __name__ == "__main__":
    unittest.main()
