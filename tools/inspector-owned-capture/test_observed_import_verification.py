#!/usr/bin/env python3
"""Focused verifier tests; synthetic units never stand for Apple observations."""
import copy
from datetime import datetime, timedelta, timezone
import json
import os
from pathlib import Path
import plistlib
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parent))
import observed_import_verification as verifier


class ObservedImportVerificationTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.inputs = Path(os.environ["CHERRI_INSPECTOR_RETAINED_INPUTS"])
        cls.values, cls.originals = verifier.read_inputs(cls.inputs)
        cls.context, cls.row, cls.actions = verifier.retained_import(cls.values)

    def copied(self):
        return copy.deepcopy(self.values)

    def fails(self, values, code=None):
        if code:
            with self.assertRaisesRegex(ValueError, code):
                verifier.retained_import(values)
        else:
            with self.assertRaises((ValueError, KeyError, TypeError)):
                verifier.retained_import(values)

    def current_unit_fixture(self):
        value = copy.deepcopy(self.values["diagnostic.json"])
        value["schema"] = "cherri-owned-current-record-observation/1"
        value["deviceUdid"] = verifier.DEVICE
        now = datetime(2026, 12, 6, 4, 30, tzinfo=timezone.utc)
        value["readStartedUTC"] = (now - timedelta(seconds=2)).isoformat()
        value["readCompletedUTC"] = (now - timedelta(seconds=1)).isoformat()
        return value, now

    def envelope_unit_fixture(self):
        return {
            "schema": "cherri-owned-stored-graph-witness/1",
            "evidenceScope": "IN_MEMORY_NATIVE_MODEL_OF_COPIED_STORED_GRAPH",
            "originalProbeSourceSHA256": verifier.ORIGINAL_PROBE,
            "fixtureName": verifier.NAME,
            "fixtureSourceSHA256": verifier.PINS["source.cherri"],
            "recordProofSHA256": verifier.PINS["diagnostic.json"],
            "boundRecord": {"rowId": 1, "actionRowId": 1, "workflowUUID": verifier.UUID},
            "observedCachedActionCount": 0,
            "originalImportAccepted": False, "observedAppleAX": False,
            "workflowExecuted": False, "databaseOpened": False,
            "nativeModel": {"unitOnly": "opaque delegation sentinel; no Apple result"}
        }

    def test_actual_retained_diagnostic_keeps_both_original_failures(self):
        result = verifier.report(self.values, self.originals)
        self.assertEqual(result["status"], "RETAINED_DIAGNOSTIC_ONLY")
        self.assertEqual(result["originalImportStatus"], "FAILED")
        self.assertEqual(result["originalImportFailure"], "AMBIGUOUS_NAMED_LIBRARY_CELLS")
        self.assertEqual(result["originalLibraryFailure"], "LIBRARY_STORED_ACTIONS")
        self.assertEqual(result["storedTypedActionCount"], 44)
        self.assertEqual(result["originalCachedActionCount"], 0)
        self.assertEqual(result["nativeRecord"]["workflowUUID"], verifier.UUID)
        for key in ("originalImportAccepted", "observedAppleEditorAX", "workflowExecuted",
                    "formalAcceptanceGranted", "diagnosticCaptureAccepted"):
            self.assertIs(result[key], False)
        self.assertTrue(result["uiSelectionUnresolved"])
        self.assertNotIn("nativeCopiedGraph", result)
        self.assertEqual(result["originalInputSHA256"], verifier.PINS)

    def test_each_retained_original_byte_is_pinned(self):
        for name in verifier.PINS:
            with self.subTest(name=name), tempfile.TemporaryDirectory() as temp:
                target = Path(temp).resolve()
                for member, raw in self.originals.items():
                    (target / member).write_bytes(raw + (b"\n" if member == name else b""))
                with self.assertRaisesRegex(ValueError, "RETAINED_INPUT_HASH"):
                    verifier.read_inputs(target)

    def test_retained_input_symlink_is_rejected(self):
        with tempfile.TemporaryDirectory() as temp:
            target = Path(temp).resolve()
            for name, raw in self.originals.items():
                if name != "source.cherri":
                    (target / name).write_bytes(raw)
            (target / "source.cherri").symlink_to(self.inputs / "source.cherri")
            with self.assertRaises(ValueError):
                verifier.read_inputs(target)

    def test_actual_context_device_source_harness_compiler_and_nonce_are_bound(self):
        changes = {"deviceUdid": "11111111-1111-4111-8111-111111111111",
                   "expectedName": verifier.NAME + "-other",
                   "controllerCommitSha": "1" * 40, "builtHarnessCommitSha": "2" * 40,
                   "compilerCommitSha": "3" * 40, "unsignedSHA256": "4" * 64,
                   "signedSHA256": "5" * 64, "runId": "other-run",
                   "runNonce": "other-nonce", "phaseId": "other-phase"}
        for key, value in changes.items():
            with self.subTest(key=key):
                values = self.copied()
                values["context.json"][key] = value
                self.fails(values, "OWNED_IMPORT_CONTEXT")

    def test_original_failed_phase_cannot_be_promoted_or_rebound(self):
        changes = {"status": "PASS", "error": None, "runtimeExecuted": True,
                   "formalAcceptanceGranted": True, "sourceCommit": "f" * 40,
                   "runNonce": "other", "phase": "capture"}
        for key, value in changes.items():
            with self.subTest(key=key):
                values = self.copied()
                values["failed-phase.json"][key] = value
                self.fails(values, "ORIGINAL_IMPORT_FAILURE_MUST_REMAIN")

    def test_actual_ui_ambiguity_and_count_cannot_be_laundered(self):
        values = self.copied()
        values["ack.json"]["outcome"] = "IMPORTED"
        self.fails(values, "ORIGINAL_UI_FAILURE_MUST_REMAIN")
        for key, value in (("libraryCurrentNamedCellCount", 1),
                           ("libraryCurrentNamedCellCount", True),
                           ("sheetCurrentContainerCount", 2),
                           ("sheetIdentityMatched", False),
                           ("sheetCanTap", False),
                           ("librarySelectionReason", "UNIQUE_CURRENT_NAMED_CELL")):
            with self.subTest(key=key, value=value):
                values = self.copied()
                values["ack.json"]["importTiming"][key] = value
                self.fails(values, "ORIGINAL_SHEET_AND_AMBIGUITY")

    def test_original_absence_observation_remains_an_independent_guard(self):
        values = self.copied()
        values["before.json"]["matchingRecordCount"] = 1
        self.fails(values)
        values = self.copied()
        values["before.json"]["records"] = [{"unitOnly": "preexisting record"}]
        self.fails(values)
        values = self.copied()
        values["before.json"]["expectedActionsTypedSHA256"] = "0" * 64
        self.fails(values)
        values = self.copied()
        values["before.json"]["queryOnly"] = False
        self.fails(values)

    def test_dispatch_device_signature_exit_and_exact_sixty_seconds(self):
        for key, value in (("timeoutSeconds", 120), ("timeoutSeconds", True),
                           ("parentReaped", False), ("timedOut", True),
                           ("exitCode", 1), ("exitCode", False), ("outcome", "PENDING")):
            with self.subTest(key=key, value=value):
                values = self.copied()
                values["dispatch.json"][key] = value
                self.fails(values, "ORIGINAL_DISPATCH_CONTRACT")
        for index, value in ((3, "11111111-1111-4111-8111-111111111111"),
                             (4, "file:///tmp/unsigned.shortcut")):
            values = self.copied()
            values["dispatch.json"]["command"][index] = value
            self.fails(values, "ORIGINAL_DISPATCH_IDENTITY")

    def test_actual_add_and_observation_chronology_are_not_invented(self):
        values = self.copied()
        values["ack.json"]["importTiming"]["addTappedUTC"] = "2026-12-06T04:08:00Z"
        self.fails(values, "ORIGINAL_IMPORT_TIMELINE")
        values = self.copied()
        values["ack.json"]["importTiming"]["currentSearchDeadlineUTC"] = "2026-12-06T04:09:45Z"
        self.fails(values, "ORIGINAL_IMPORT_BUDGET")
        values = self.copied()
        values["diagnostic.json"]["records"][0]["nativeColumns"]["ZCREATIONDATE"] = 0
        self.fails(values, "ORIGINAL_RECORD_TIMELINE")
        actual_created = verifier.library.instant(verifier.library.apple_date(
            self.row["nativeColumns"]["ZCREATIONDATE"]))
        actual_add = verifier.library.instant(self.values["ack.json"]["importTiming"]["addTappedUTC"])
        self.assertLess(actual_created, actual_add)
        verifier.retained_import(self.values)

    def test_one_active_physical_record_and_exact_native_identity(self):
        for rows in ([], [self.row, self.row]):
            values = self.copied()
            values["diagnostic.json"]["records"] = copy.deepcopy(rows)
            self.fails(values, "OWNED_RECORD_UNIQUE")
        for key, value in (("Z_PK", True), ("ZACTIONS", 2), ("ZTOMBSTONED", 1),
                           ("ZHIDDENFROMLIBRARYANDSYNC", 1), ("ZWORKFLOWID", "other"),
                           ("ZNAME", "cherri-aliased-name")):
            with self.subTest(key=key):
                values = self.copied()
                values["diagnostic.json"]["records"][0]["nativeColumns"][key] = value
                self.fails(values, "OWNED_RECORD_IDENTITY")
        values = self.copied()
        values["diagnostic.json"]["records"][0]["actionRow"]["ZSHORTCUT"] = True
        self.fails(values, "OWNED_ACTION_OWNER")

    def test_record_read_only_scope_and_false_claims_are_strict(self):
        for key, value in (("nativeRecordCount", True), ("nativeRecordCount", 2),
                           ("sourceSQLWrites", False), ("sourceSQLWrites", 1),
                           ("queryOnly", False), ("exactName", verifier.NAME + "-other")):
            with self.subTest(key=key, value=value):
                values = self.copied()
                values["diagnostic.json"][key] = value
                self.fails(values, "OWNED_RECORD_SCOPE")
        for key in ("originalImportAccepted", "workflowExecuted"):
            values = self.copied()
            values["diagnostic.json"][key] = True
            self.fails(values, "ORIGINAL_DIAGNOSTIC_SCOPE")

    def test_original_typed_graph_rejects_reorder_and_integer_boolean_change(self):
        values = self.copied()
        actions = plistlib.loads(values["stored.plist"])
        actions[0], actions[-1] = actions[-1], actions[0]
        values["stored.plist"] = plistlib.dumps(actions)
        self.fails(values, "OWNED_TYPED_GRAPH")
        values = self.copied()
        actions = plistlib.loads(values["stored.plist"])
        for action in actions:
            if action["WFWorkflowActionIdentifier"] == "is.workflow.actions.number":
                parameters = action["WFWorkflowActionParameters"]
                number_key = next(key for key in parameters if key.startswith("WF") and
                                  type(parameters[key]) in (int, float, str))
                parameters[number_key] = True
                break
        else:
            self.fail("Retained graph must contain its actual Number action")
        values["stored.plist"] = plistlib.dumps(actions)
        self.fails(values, "OWNED_TYPED_GRAPH")

    def test_cached_zero_and_stored_graph_proof_are_kept_distinct(self):
        for count in (44, True, -1):
            values = self.copied()
            values["diagnostic.json"]["records"][0]["nativeColumns"]["ZACTIONCOUNT"] = count
            self.fails(values, "OWNED_CACHED_COUNT")
        for key, value in (("storedCount", True), ("storedCount", 0),
                           ("originalTypedEqualsUnsigned", False),
                           ("originalTypedSHA", "0" * 64)):
            values = self.copied()
            values["diagnostic.json"]["records"][0][key] = value
            self.fails(values, "OWNED_RECORD_GRAPH_EVIDENCE")
        values = self.copied()
        values["diagnostic.json"]["records"][0]["originalActionBlob"]["sha256"] = "0" * 64
        self.fails(values, "OWNED_RECORD_BLOB")

    def test_outer_native_witness_cannot_claim_import_ax_execution_or_database(self):
        for key in verifier.FALSE_CLAIMS:
            for forged in (True, 0, None):
                with self.subTest(key=key, forged=forged):
                    value = self.envelope_unit_fixture()
                    value[key] = forged
                    with self.assertRaisesRegex(ValueError, "WITNESS_CLAIM_OVERREACH"):
                        verifier.native_witness(value, self.context, self.row, self.actions)
        value = self.envelope_unit_fixture()
        value["unknownClaim"] = "PASS"
        with self.assertRaisesRegex(ValueError, "WITNESS_SCOPE"):
            verifier.native_witness(value, self.context, self.row, self.actions)

    def test_outer_witness_exact_input_record_and_cached_count_guards(self):
        for key in ("originalProbeSourceSHA256", "fixtureName", "fixtureSourceSHA256",
                    "recordProofSHA256"):
            value = self.envelope_unit_fixture()
            value[key] = "other"
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, "WITNESS_ORIGINAL_INPUTS"):
                verifier.native_witness(value, self.context, self.row, self.actions)
        for key, bad in (("rowId", True), ("actionRowId", 2), ("workflowUUID", "other")):
            value = self.envelope_unit_fixture()
            value["boundRecord"][key] = bad
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, "WITNESS_RECORD_IDENTITY"):
                verifier.native_witness(value, self.context, self.row, self.actions)
        value = self.envelope_unit_fixture()
        value["observedCachedActionCount"] = 44
        with self.assertRaisesRegex(ValueError, "WITNESS_RECORD_IDENTITY"):
            verifier.native_witness(value, self.context, self.row, self.actions)

    def test_nested_payload_delegates_to_original_validator_without_reconstruction(self):
        value = self.envelope_unit_fixture()
        sentinel = object()
        with patch.object(verifier.library, "validate_native_model_stdout", return_value=sentinel) as validator:
            result = verifier.native_witness(value, self.context, self.row, self.actions)
        self.assertIs(result, sentinel)
        args, kwargs = validator.call_args
        self.assertEqual(args[0], verifier.library.canonical(value["nativeModel"]))
        self.assertIs(args[2], self.context)
        self.assertIs(kwargs["stored_actions"], self.actions)
        self.assertEqual(args[1]["actionsTypedSHA256"], verifier.GRAPH_SHA)
        # The synthetic payload cannot pass the actual unchanged validator.
        with self.assertRaisesRegex(ValueError, "NATIVE_MODEL_FIELDS"):
            verifier.native_witness(value, self.context, self.row, self.actions)

    def test_current_read_must_be_fresh_unique_and_device_bound(self):
        value, now = self.current_unit_fixture()
        current, actions = verifier.fresh_record(value, self.values["stored.plist"],
                                                 self.values["unsigned.shortcut"], now)
        self.assertEqual(current["nativeColumns"]["ZACTIONCOUNT"], 0)
        self.assertEqual(len(actions), 44)
        for key, bad, code in (
            ("deviceUdid", "11111111-1111-4111-8111-111111111111", "CURRENT_RECORD_SCOPE"),
            ("workflowExecuted", True, "CURRENT_RECORD_SCOPE"),
            ("readCompletedUTC", (now + timedelta(seconds=1)).isoformat(), "CURRENT_RECORD_FRESHNESS"),
            ("readStartedUTC", (now - timedelta(seconds=10)).isoformat(), "CURRENT_RECORD_FRESHNESS")):
            altered = copy.deepcopy(value)
            altered[key] = bad
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, code):
                verifier.fresh_record(altered, self.values["stored.plist"],
                                      self.values["unsigned.shortcut"], now)
        with self.assertRaisesRegex(ValueError, "CURRENT_RECORD_FRESHNESS"):
            verifier.fresh_record(value, self.values["stored.plist"], self.values["unsigned.shortcut"],
                                  now + timedelta(seconds=301))
        value["records"].append(copy.deepcopy(value["records"][0]))
        with self.assertRaisesRegex(ValueError, "OWNED_RECORD_UNIQUE"):
            verifier.fresh_record(value, self.values["stored.plist"], self.values["unsigned.shortcut"], now)

    def test_current_metadata_refresh_is_explicit_and_does_not_rewrite_original_zero(self):
        value, now = self.current_unit_fixture()
        value["records"][0]["nativeColumns"]["ZACTIONCOUNT"] = 44
        verifier.fresh_record(value, self.values["stored.plist"], self.values["unsigned.shortcut"], now)
        result = verifier.report(self.values, self.originals)
        self.assertEqual(result["originalCachedActionCount"], 0)
        self.assertEqual(value["records"][0]["nativeColumns"]["ZACTIONCOUNT"], 44)
        for count in (True, 43, 45):
            value["records"][0]["nativeColumns"]["ZACTIONCOUNT"] = count
            with self.assertRaisesRegex(ValueError, "OWNED_CACHED_COUNT"):
                verifier.fresh_record(value, self.values["stored.plist"], self.values["unsigned.shortcut"], now)

    def test_cli_retained_only_is_create_only_and_never_emits_native_acceptance(self):
        with tempfile.TemporaryDirectory() as temp:
            out = Path(temp).resolve() / "diagnostic-only.json"
            argv = [sys.executable, "-B", str(Path(verifier.__file__)), "--inputs",
                    str(self.inputs), "--out", str(out), "--retained-only"]
            first = subprocess.run(argv, capture_output=True, timeout=10)
            self.assertEqual(first.returncode, 0, first.stderr.decode())
            original = out.read_bytes()
            result = json.loads(original)
            self.assertEqual(result["status"], "RETAINED_DIAGNOSTIC_ONLY")
            self.assertFalse(result["originalImportAccepted"])
            self.assertFalse(result["observedAppleEditorAX"])
            second = subprocess.run(argv, capture_output=True, timeout=10)
            self.assertNotEqual(second.returncode, 0)
            self.assertIn(b"VERIFICATION_OUTPUT_CREATE_ONLY", second.stderr)
            self.assertEqual(out.read_bytes(), original)

    def test_cli_rejects_incomplete_or_mixed_native_inputs(self):
        with tempfile.TemporaryDirectory() as temp:
            out = Path(temp) / "unwritten.json"
            argv = [sys.executable, "-B", str(Path(verifier.__file__)), "--inputs",
                    str(self.inputs), "--out", str(out)]
            for tail, code in (([], b"COMPLETE_VERIFICATION_INPUTS_REQUIRED"),
                               (["--native-output", "/not-a-result"], b"COMPLETE_VERIFICATION_INPUTS_REQUIRED"),
                               (["--retained-only", "--native-build", "/not-a-build"],
                                b"AUDIT_CANNOT_ADOPT_NATIVE_CLAIMS")):
                with self.subTest(tail=tail):
                    result = subprocess.run(argv + tail, capture_output=True, timeout=10)
                    self.assertNotEqual(result.returncode, 0)
                    self.assertIn(code, result.stderr)
                    self.assertFalse(out.exists())


if __name__ == "__main__":
    unittest.main(verbosity=2)
