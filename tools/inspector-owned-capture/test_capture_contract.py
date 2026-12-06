"""Focused controller controls; synthetic AX here is never Apple observation."""
import copy
from datetime import datetime, timedelta, timezone
import json
import os
from pathlib import Path
import struct
import subprocess
import sys
import tempfile
import unittest

import capture_contract as contract
import capture_owned as controller


class OwnedCaptureContractTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.directory = Path(self.temporary.name)
        self.nonce = "inspect-unit"
        self.coverage = {"runId": self.nonce, "expectedShortcutName": contract.FIXTURE,
            "axTreePersisted": True, "shortcutLaunched": True,
            "shortcutForegroundVerified": True, "shortcutExistsInLibrary": True,
            "editorOpened": True, "editorIdentityVerified": True, "scrollContainerFound": True,
            "runtimeTriggerDispatched": False, "runtimeCallbackObservedInUI": False,
            "captureStatus": "EDITOR_CAPTURE_COMPLETE", "totalPagesCaptured": 2}
        self.tree = [
            {"sourceScreenIndex": 1, "nodeIndex": 0, "visible": True, "label": "ANCHOR_CARD_01"},
            {"sourceScreenIndex": 1, "nodeIndex": 1, "visible": True, "label": "Repeated card"},
            {"sourceScreenIndex": 2, "nodeIndex": 0, "visible": True, "label": "Repeated card"},
            {"sourceScreenIndex": 2, "nodeIndex": 1, "visible": True, "label": "ANCHOR_CARD_28"},
        ]
        self.shots = []
        for page in (1, 2):
            # Only a contract header fixture, not a visual/native PNG receipt.
            image = self.directory / ("page-" + str(page) + ".png")
            image.write_bytes(b"\x89PNG\r\n\x1a\n" + b"\0\0\0\rIHDR" +
                              struct.pack(">II", 1200, 1800) + bytes([page]))
            self.shots.append({"pageIndex": page, "fileName": image.name,
                "imageSha256": contract.pin(image)["sha256"], "viewportWidth": 600,
                "viewportHeight": 900, "visibleNodeCount": 2,
                "visibleLabelFrameDigest": str(page) * 64})
        self.write()

    def tearDown(self):
        self.temporary.cleanup()

    def write(self):
        for name, value in (("editor-action-coverage.json", self.coverage),
                            ("editor-tree.json", self.tree), ("screenshots-manifest.json", self.shots)):
            (self.directory / name).write_text(json.dumps(value))

    def observe(self):
        self.write()
        return contract.inspect_capture(self.directory, nonce=self.nonce)

    def rejects(self, code):
        with self.assertRaisesRegex(ValueError, "^" + code + "$"):
            self.observe()

    def test_capture_keeps_repeated_cards_and_separate_mapping_status(self):
        observed = self.observe()
        self.assertEqual(observed["actualAXNodes"], 4)
        self.assertEqual(observed["pages"], 2)
        self.assertEqual(observed["mappingAcceptance"], "DEFERRED_TO_UNCHANGED_INSPECTOR")
        self.assertFalse(observed["formalAcceptanceGranted"])
        self.assertFalse(observed["runtimeExecuted"])

    def test_foreground_pass_does_not_substitute_for_editor_identity(self):
        self.coverage["editorIdentityVerified"] = False
        self.rejects("CAPTURE_NOT_COMPLETE")

    def test_coverage_claim_does_not_substitute_for_ax_anchor(self):
        self.coverage["detectedAnchors"] = ["ANCHOR_CARD_01", "ANCHOR_CARD_28"]
        self.tree[-1]["label"] = "Unrelated visible text"
        self.rejects("SCROLL_ANCHORS_NOT_OBSERVED")

    def test_hidden_anchor_does_not_count_as_seen(self):
        self.tree[-1]["visible"] = False
        self.shots[1]["visibleNodeCount"] = 1
        self.rejects("SCROLL_ANCHORS_NOT_OBSERVED")

    def test_partial_capture_stays_partial(self):
        self.coverage["captureStatus"] = "PARTIAL_EDITOR_CAPTURE"
        self.rejects("CAPTURE_PARTIAL")

    def test_run_and_exact_fixture_identity_are_required(self):
        for key, value in (("runId", "old-run"), ("expectedShortcutName", "foreign shortcut")):
            prior = self.coverage[key]
            self.coverage[key] = value
            self.rejects("CAPTURE_RUN_IDENTITY")
            self.coverage[key] = prior

    def test_runtime_marker_is_not_ignored(self):
        for key in ("runtimeTriggerDispatched", "runtimeCallbackObservedInUI"):
            self.coverage[key] = True
            self.rejects("RUNTIME_OBSERVED_UNEXPECTEDLY")
            self.coverage[key] = False

    def test_screenshot_hash_binds_actual_retained_bytes(self):
        (self.directory / self.shots[0]["fileName"]).write_bytes(b"changed")
        self.rejects("IMAGE_HASH")

    def test_screenshot_path_cannot_leave_capture_directory(self):
        self.shots[0]["fileName"] = "../unrelated.png"
        self.rejects("IMAGE_FILENAME")

    def test_pages_keep_exact_integer_identity(self):
        for value in (True, 1.0, "1", 2):
            self.shots[0]["pageIndex"] = value
            self.rejects("PAGE_IDENTITIES")

    def test_unlisted_ax_page_cannot_be_counted(self):
        self.tree[0]["sourceScreenIndex"] = 3
        self.rejects("AX_PAGE_IDENTITY")

    def test_same_page_duplicate_node_is_rejected(self):
        self.tree[1]["nodeIndex"] = 0
        self.rejects("AX_NODE_DUPLICATE")

    def test_visible_counts_are_checked_against_actual_nodes(self):
        self.shots[0]["visibleNodeCount"] = 3
        self.rejects("VISIBLE_NODE_COUNT")

    def test_unchanged_viewport_digest_cannot_prove_scroll(self):
        self.shots[1]["visibleLabelFrameDigest"] = self.shots[0]["visibleLabelFrameDigest"]
        self.rejects("SCROLL_UNCHANGED")

    def test_unchanged_screenshots_cannot_prove_visual_scroll(self):
        (self.directory / self.shots[1]["fileName"]).write_bytes(
            (self.directory / self.shots[0]["fileName"]).read_bytes())
        self.shots[1]["imageSha256"] = self.shots[0]["imageSha256"]
        self.rejects("SCROLL_IMAGES_UNCHANGED")

    def test_viewport_and_image_dimensions_must_agree(self):
        self.shots[0]["viewportWidth"] = 100
        self.rejects("VIEWPORT_IMAGE_SCALE")

    def test_json_duplicate_keys_are_rejected(self):
        path = self.directory / "duplicate.json"
        path.write_text('{"runtimeExecuted":false,"runtimeExecuted":true}')
        with self.assertRaisesRegex(ValueError, "DUPLICATE_JSON_KEY"):
            contract.read_json(path)

    def test_frozen_file_change_is_detected(self):
        path = self.directory / "source.txt"
        path.write_text("original")
        frozen = contract.pin(path)
        path.write_text("changed!")
        with self.assertRaisesRegex(ValueError, "INPUT_HASH_CHANGED"):
            contract.verify_pin(frozen)

    def test_child_environment_removes_inherited_native_requests(self):
        source = {"PATH": "/usr/bin", "CHERRI_NATIVE_ENGINE_REQUEST": "/foreign/request",
                  "TEST_RUNNER_CHERRI_QA_EXPECT_RUNTIME_RUN": "true",
                  "SIMCTL_CHILD_CHERRI_NATIVE_ENGINE_REQUEST": "/other"}
        candidate = contract.safe_environment(source,
            contract.capture_environment(self.directory, self.nonce, "a" * 40))
        self.assertNotIn("CHERRI_NATIVE_ENGINE_REQUEST", candidate)
        self.assertNotIn("SIMCTL_CHILD_CHERRI_NATIVE_ENGINE_REQUEST", candidate)
        self.assertEqual(candidate["TEST_RUNNER_CHERRI_QA_EXPECT_RUNTIME_RUN"], "false")
        self.assertEqual(candidate["TEST_RUNNER_CHERRI_QA_EXPECT_SIGNED_IMPORT"], "false")
        self.assertEqual(candidate["TEST_RUNNER_CHERRI_QA_DEFER_RUNTIME_TO_PHASE4B"], "true")
        self.assertEqual(source["TEST_RUNNER_CHERRI_QA_EXPECT_RUNTIME_RUN"], "true")

    def test_closed_command_helpers_only_produce_import_or_finish(self):
        self.assertEqual(contract.import_command("import-a"), {
            "id": "import-a", "operation": "import", "shortcutName": contract.FIXTURE,
            "requiresAbsentLibraryRecord": True})
        self.assertEqual(contract.finish_command("finish-a"), {"id": "finish-a", "operation": "finish"})
        with self.assertRaisesRegex(ValueError, "FIXTURE_NAME"):
            contract.import_command("import-a", "foreign")
        with self.assertRaisesRegex(ValueError, "COMMAND_ID"):
            contract.finish_command("../../runtime")

    def test_import_ack_cannot_accept_replacement_or_old_phase(self):
        command = contract.import_command("import-current")
        ack = {"id": command["id"], "operation": "import", "outcome": "IMPORTED",
               "libraryUniqueCurrentCellVerified": True, "requiresAbsentLibraryRecord": True,
               "replaceTapped": False}
        contract.import_ack(ack, command)
        ack["replaceTapped"] = True
        with self.assertRaisesRegex(ValueError, "IMPORT_ACK_NOT_PROVEN"):
            contract.import_ack(ack, command)
        ack["replaceTapped"], ack["id"] = False, "import-old"
        with self.assertRaisesRegex(ValueError, "IMPORT_ACK_IDENTITY"):
            contract.import_ack(ack, command)

    def capacity(self):
        instant = datetime.now(timezone.utc)
        receipt = {"schema": "cherri-owned-capture-capacity/1", "phase": "build",
            "sourceCommit": "a" * 40, "runId": "current", "host": "host",
            "observedUTC": instant.isoformat(), "exactLeaseConflict": False,
            "foreignProducers": [{"pid": 12, "owner": "foreign"}], "unknownPIDs": [13],
            "ownRemainingDiskBytes": 6 * contract.GIB,
            "foreignGrowthReserveBytes": 2 * contract.GIB, "diskFloorBytes": 6 * contract.GIB,
            "ownPeakMemoryBytes": 2 * contract.GIB,
            "foreignMemoryReserveBytes": 2 * contract.GIB, "memoryMarginBytes": contract.GIB}
        args = {"phase": "build", "source": "a" * 40, "run_id": "current",
                "host": "host", "observed_now": instant,
                "current_free_disk": 15 * contract.GIB, "current_available_memory": 6 * contract.GIB}
        return receipt, args

    def test_foreign_producer_is_counted_without_global_idle_requirement(self):
        receipt, args = self.capacity()
        result = contract.admit_capacity(receipt, **args)
        self.assertEqual(result["diskNeedBytes"], 14 * contract.GIB)
        self.assertEqual(receipt["unknownPIDs"], [13])

    def test_foreign_growth_reserve_can_block_disk_admission(self):
        receipt, args = self.capacity()
        args["current_free_disk"] = 13 * contract.GIB
        with self.assertRaisesRegex(ValueError, "CAPACITY_DISK_INSUFFICIENT"):
            contract.admit_capacity(receipt, **args)

    def test_new_work_and_foreign_memory_are_both_reserved(self):
        receipt, args = self.capacity()
        args["current_available_memory"] = 4 * contract.GIB
        with self.assertRaisesRegex(ValueError, "CAPACITY_MEMORY_INSUFFICIENT"):
            contract.admit_capacity(receipt, **args)

    def test_stale_capacity_never_admits_new_phase(self):
        receipt, args = self.capacity()
        receipt["observedUTC"] = (args["observed_now"] - timedelta(seconds=301)).isoformat()
        with self.assertRaisesRegex(ValueError, "CAPACITY_STALE"):
            contract.admit_capacity(receipt, **args)

    def test_exact_lease_conflict_blocks_even_with_capacity(self):
        receipt, args = self.capacity()
        receipt["exactLeaseConflict"] = True
        with self.assertRaisesRegex(ValueError, "CAPACITY_LEASE_CONFLICT"):
            contract.admit_capacity(receipt, **args)

    def test_floor_and_foreign_reserves_cannot_be_omitted(self):
        receipt, args = self.capacity()
        receipt["diskFloorBytes"] = 5 * contract.GIB
        with self.assertRaisesRegex(ValueError, "CAPACITY_DISK_FLOOR"):
            contract.admit_capacity(receipt, **args)

    def test_actual_owned_process_timeout_is_reaped_and_retained(self):
        with self.assertRaises(subprocess.TimeoutExpired):
            controller.run_process([sys.executable, "-c", "import time; time.sleep(10)"],
                self.directory, "timeout-child", 0.05)
        receipt = contract.read_json(self.directory / "timeout-child.process.json")
        self.assertTrue(receipt["timedOut"])
        self.assertTrue(receipt["parentReaped"])
        self.assertLess(receipt["exitCode"], 0)
        self.assertEqual(len(receipt["streams"]), 2)

    def test_actual_nonzero_process_keeps_original_streams(self):
        with self.assertRaisesRegex(ValueError, "PROCESS_EXIT_NONZERO"):
            controller.run_process([sys.executable, "-c",
                "import sys; print('original stdout'); print('original stderr',file=sys.stderr); sys.exit(7)"],
                self.directory, "failed-child", 5)
        receipt = contract.read_json(self.directory / "failed-child.process.json")
        self.assertEqual(receipt["exitCode"], 7)
        self.assertTrue(receipt["parentReaped"])
        self.assertEqual((self.directory / "failed-child.stdout.log").read_text(), "original stdout\n")
        self.assertEqual((self.directory / "failed-child.stderr.log").read_text(), "original stderr\n")

    def test_completed_phase_cannot_be_replayed(self):
        phase_dir = self.directory / "phase-build-01"
        phase_dir.mkdir()
        contract.original_json(phase_dir / "receipt.json", {"status": "COMPLETED"})
        with self.assertRaisesRegex(ValueError, "ACCEPTED_PHASE_REPLAY"):
            controller.phase({}, self.directory, self.directory, "build", "02", None)


    def signing_inputs(self):
        source = self.directory / (contract.FIXTURE + ".cherri")
        unsigned = self.directory / "unsigned.shortcut"
        signed = self.directory / (contract.FIXTURE + ".shortcut")
        source.write_text('text("original")')
        unsigned.write_bytes(b"original unsigned fixture")
        signed.write_bytes(b"AEA1original signed fixture")
        values = {key: contract.pin(path) for key, path in
                  (("source", source), ("unsigned", unsigned), ("signed", signed))}
        args = dict(values, compiler="a" * 40, action_count=42)
        provenance = {"schemaVersion": "1.4", "compilerCommitSha": args["compiler"],
            "shortcutName": contract.FIXTURE, "sourceFile": source.name,
            "sourceSha256": values["source"]["sha256"], "unsignedFile": unsigned.name,
            "unsignedPlistSha256": values["unsigned"]["sha256"],
            "unsignedByteSize": values["unsigned"]["bytes"], "nativeActionCount": 42,
            "signedFile": signed.name, "signedArtifactSha256": values["signed"]["sha256"],
            "signedByteSize": values["signed"]["bytes"], "headerMagic": "AEA1",
            "signingMethod": "HUBSIGN_REMOTE_SERVICE", "verificationTier": {"retained": True}}
        return provenance, args

    def test_signing_provenance_binds_files_without_import_credit(self):
        value, args = self.signing_inputs()
        result = contract.signing_provenance(value, **args)
        self.assertEqual(result["status"], "EXACT_SIGNING_PROVENANCE_BOUND")
        self.assertFalse(result["nativeImportProven"])
        self.assertFalse(result["runtimeExecuted"])

    def test_signing_wrong_source_compiler_count_or_artifact_is_rejected(self):
        value, args = self.signing_inputs()
        for key in ("compilerCommitSha", "sourceSha256", "unsignedPlistSha256",
                    "signedArtifactSha256", "sourceFile", "signedFile", "shortcutName",
                    "nativeActionCount", "signedByteSize", "unsignedByteSize", "headerMagic"):
            changed = dict(value)
            changed[key] = 0 if type(value[key]) is int else "other"
            with self.subTest(field=key):
                with self.assertRaisesRegex(ValueError, "SIGNING_ARTIFACT_BINDING"):
                    contract.signing_provenance(changed, **args)

    def test_signing_native_count_preserves_integer_type(self):
        value, args = self.signing_inputs()
        value["nativeActionCount"] = 42.0
        with self.assertRaisesRegex(ValueError, "SIGNING_ARTIFACT_BINDING"):
            contract.signing_provenance(value, **args)


if __name__ == "__main__":
    unittest.main(verbosity=2)
