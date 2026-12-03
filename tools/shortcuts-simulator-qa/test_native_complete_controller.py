"""Causal file-only controls for the new complete-cohort controller.

All native/signing/device/process operations are stubs. These controls provide
no native, build, signing, simulator, or provider authenticity credit.
"""
from __future__ import annotations
import io
import json
import os
from pathlib import Path
import tempfile
import threading
import time
from types import SimpleNamespace
import unittest
from unittest.mock import patch

import native_complete_cohort_bundle as bundle
import native_complete_cohort_owner as owner_module
import native_complete_case_job as job
import native_complete_harness_build as harness


class CompleteControllerControls(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name).resolve(strict=True)
        self.no_child = patch("subprocess.Popen", side_effect=AssertionError("NO_CONTROL_NATIVE_OR_CHILD"))
        self.no_child.start(); self.addCleanup(self.no_child.stop)

    def write(self, name, data):
        path = self.root / name; path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(data)
        return path

    def test_relative_paths_reject_escape_ambiguity_and_nul(self):
        for value in ("../x", "/x", "a/../x", "a//x", "./x", "a/./x", "x\\y", "x\0y", ""):
            with self.subTest(value=repr(value)), self.assertRaises(ValueError):
                bundle.relative(value)
        self.assertEqual(bundle.relative("originals/אב.json"), "originals/אב.json")

    def test_original_file_limit_rejects_before_read(self):
        p = self.write("big.original", b"12345")
        with patch.object(bundle, "MAX_ORIGINAL_BYTES", 4), self.assertRaises(ValueError):
            bundle.file_pin(p)

    def test_archive_roundtrip_complete_empty_and_nested_members(self):
        d = self.root / "bundle"; d.mkdir()
        bundle.create(d, "nested/a.original", b"authentic bytes")
        bundle.create(d, "empty.original", b"")
        expected = bundle.inventory(d)
        result = bundle.archive_bundle(d, self.root / "originals.zip", expected)
        self.assertEqual(result["members"], expected)
        self.assertEqual(result["expandedBytes"], len(b"authentic bytes"))
        self.assertFalse(result["providerAuthenticationExecuted"])
        self.assertFalse(result["nativeAcceptanceGranted"])

    def test_archive_rejects_changed_member_before_output(self):
        d = self.root / "bundle"; d.mkdir(); bundle.create(d, "a", b"first")
        expected = bundle.inventory(d); (d / "a").write_bytes(b"other")
        target = self.root / "rejected.zip"
        with self.assertRaises(ValueError): bundle.archive_bundle(d, target, expected)
        self.assertFalse(target.exists())

    def test_archive_never_replaces_existing_original(self):
        d = self.root / "bundle"; d.mkdir(); bundle.create(d, "a", b"x")
        target = self.write("existing.zip", b"protected original")
        with self.assertRaises(ValueError):
            bundle.archive_bundle(d, target, bundle.inventory(d))
        self.assertEqual(target.read_bytes(), b"protected original")

    def test_inventory_rejects_symlink_even_inside_owned_root(self):
        d = self.root / "bundle"; d.mkdir(); (d / "real").write_bytes(b"x")
        (d / "alias").symlink_to(d / "real")
        with self.assertRaises(ValueError): bundle.inventory(d)

    def test_prepared_closure_rehashes_previously_consumed_original(self):
        d = self.root / "prepared"; d.mkdir()
        data = bundle.create(d, "payload.original", b"before")
        members = {"payload.original": {"bytes": data["bytes"], "sha256": data["sha256"]}}
        manifest = {"contentMembers": members}
        mp = bundle.create(d, "prepared-manifest.original.json", bundle.encoded(manifest))
        prepared = object.__new__(bundle.PreparedInputs)
        prepared.root = d; prepared.manifest = manifest; prepared.manifest_pin = mp
        prepared.files = bundle.replay.BundleFiles(d, members)
        prepared.files.read(data)
        (d / "payload.original").write_bytes(b"AFTER!")
        with self.assertRaises(ValueError): prepared.unchanged()

    def device_owner(self, group_absent=True):
        o = object.__new__(owner_module.CompleteCaseObservation)
        o.root = self.root / "case"; o.root.mkdir()
        o.folder = o.root / "runtime"; o.folder.mkdir()
        o.process_folder = o.folder / "processes"; o.process_folder.mkdir()
        o.device = None; o.created_device = False; o.device_record = None
        o.plan = {"devicePolicy": {"mode": "create-only-case-owned",
            "runtimeId": "com.apple.CoreSimulator.SimRuntime.iOS-27-0",
            "deviceTypeIdentifier": "com.apple.CoreSimulator.SimDeviceType.iPhone-16"},
            "controllerCommitSha": "a"*40, "runId": "synthetic-control", "runNonce": "1"*32}
        inventory = {
            "runtimes": {"runtimes": [{"identifier": o.plan["devicePolicy"]["runtimeId"],
                "isAvailable": True, "name": "iOS 27.0", "version": "27.0"}]},
            "devicetypes": {"devicetypes": [{"identifier": o.plan["devicePolicy"]["deviceTypeIdentifier"]}]},
            "devices": {"devices": {}}}
        def fake_capture(label, argv, seconds):
            q = o.process_folder / label; q.mkdir()
            if label.startswith("inventory-"):
                data = bundle.encoded(inventory[label.removeprefix("inventory-")])
                (q / "stdout.original").write_bytes(data)
                return {}, data, b""
            self.assertEqual(label, "create-case-device"); self.assertEqual(seconds, 30)
            data = b"12345678-1234-4321-ABCD-123456789012\n"
            (q / "stdout.original").write_bytes(data)
            (q / "process.original.json").write_bytes(bundle.encoded({"argv": argv,
                "observation": {"exitCode": 0}, "details": {"cleanupParentReaped": True,
                "groupPresentAfterCleanup": not group_absent}}))
            raise ValueError("SYNTHETIC_POST_CREATE_FLOOR")
        o.capture = fake_capture
        return o

    def test_created_udid_survives_post_command_guard_failure(self):
        o = self.device_owner()
        with self.assertRaisesRegex(ValueError, "SYNTHETIC_POST_CREATE_FLOOR"): o.select_device()
        self.assertTrue(o.created_device)
        self.assertEqual(o.device, "12345678-1234-4321-ABCD-123456789012")
        self.assertTrue((o.folder / "device-created.original.json").is_file())

    def test_unclosed_creator_never_grants_device_cleanup_ownership(self):
        o = self.device_owner(group_absent=False)
        with self.assertRaisesRegex(ValueError, "SYNTHETIC_POST_CREATE_FLOOR"): o.select_device()
        self.assertFalse(o.created_device); self.assertIsNone(o.device)
        self.assertFalse((o.folder / "device-created.original.json").exists())

    def signing_owner(self, fault=None):
        o = object.__new__(owner_module.CompleteCaseObservation)
        o.root = self.root / "case"; o.root.mkdir()
        o.folder = o.root / "runtime"; o.folder.mkdir()
        o.process_folder = o.folder / "processes"; o.process_folder.mkdir()
        o.unsigned = o.folder / "unsigned.original.shortcut"; o.unsigned.write_bytes(b"original packet")
        o.signed = o.folder / "signed.original.shortcut"
        signer = self.write("synthetic-signer", b"ORIGINAL SIGNER CONTROL")
        policy = {"method": "owned-case-shortcuts-sign/1", "childSeconds": 120,
                  "signer": dict(bundle.file_pin(signer), path=str(signer))}
        o.prepared = SimpleNamespace(manifest={"signingPolicy": policy, "packetToken": "2"*32})
        o.selected = {"export": SimpleNamespace(group="flow"), "unsigned": o.unsigned.read_bytes(),
                      "signed": None, "name": "SyntheticControl"}
        o.plan = {"compilerSource": {"commitSha": "a"*40, "treeSha": "b"*40,
                   "sourceReceiptSHA256": "c"*64}, "controllerCommitSha": "a"*40,
                  "runId": "synthetic", "runNonce": "1"*32, "caseKey": "synthetic-control"}
        calls = []
        def fake_capture(label, argv, seconds):
            calls.append((label, argv, seconds))
            q = o.process_folder / label; q.mkdir()
            (q / "process.original.json").write_bytes(b'{"syntheticControl":true}\n')
            o.signed.write_bytes((b"AEA1" + b"CONTROL" * 3) if fault != "container" else b"not signed")
            if fault == "input": o.unsigned.write_bytes(b"changed packet")
            if fault == "signer": signer.write_bytes(b"changed signer")
        o.capture = fake_capture
        return o, calls

    def test_actual_signing_route_retains_original_argv_and_120(self):
        o, calls = self.signing_owner(); o.sign_case_packet()
        self.assertEqual(calls[0][0], "sign-original-packet"); self.assertEqual(calls[0][2], 120)
        self.assertEqual(calls[0][1][1:], ["sign","--mode","anyone","--input",str(o.unsigned),"--output",str(o.signed)])
        r = json.loads((o.folder / "signing-receipt.original.json").read_bytes())
        self.assertEqual(r["declaredChildSeconds"], 120)
        self.assertFalse(r["formalAcceptanceGranted"])
        self.assertEqual(o.selected["signed"], o.signed.read_bytes())

    def test_signing_rejects_changed_compiler_packet(self):
        o, _ = self.signing_owner("input")
        with self.assertRaises(ValueError): o.sign_case_packet()
        self.assertFalse((o.folder / "signing-receipt.original.json").exists())

    def test_signing_rejects_changed_signer(self):
        o, _ = self.signing_owner("signer")
        with self.assertRaises(ValueError): o.sign_case_packet()

    def test_signing_rejects_non_AEA1_output(self):
        o, _ = self.signing_owner("container")
        with self.assertRaises(ValueError): o.sign_case_packet()

    def test_retention_dedups_content_without_rewriting_engine_relative_pins(self):
        o = object.__new__(owner_module.CompleteCaseObservation)
        o.root = self.root / "case"; o.root.mkdir()
        o.folder = o.root / "runtime"; o.folder.mkdir()
        o.plan = {"runNonce": "1"*32}
        for name in ("source-before", "source-after"):
            p = o.folder / name; p.mkdir(); (p / "snapshot.original.json").write_bytes(b'{"same":"source"}\n')
        engine = o.folder / ("native-engine-" + "1"*32); engine.mkdir()
        (engine / "native-values.original.jsonl").write_bytes(b'{"synthetic":"control"}\n')
        mapping, pins = o.retained_mapping()
        left = pins[str(o.folder / "source-before/snapshot.original.json")]
        right = pins[str(o.folder / "source-after/snapshot.original.json")]
        self.assertEqual(left, right); self.assertEqual(len(mapping), 2)
        raw = pins[str(engine / "native-values.original.jsonl")]
        self.assertEqual(raw["path"], "native-engine-" + "1"*32 + "/native-values.original.jsonl")

    def test_cleanup_precedes_independent_source_failure(self):
        o = object.__new__(owner_module.CompleteCaseObservation)
        o.root = self.root / "case"; o.root.mkdir()
        o.folder = o.root / "runtime"; o.folder.mkdir()
        o.process_folder = o.folder / "processes"; o.process_folder.mkdir()
        (o.folder / "xctest.log").write_bytes(b"SYNTHETIC CONTROL ONLY")
        o.plan = {"controllerCommitSha": "a"*40, "runNonce": "1"*32, "runId": "synthetic"}; o.repo = self.root
        o.started = time.monotonic(); o.hard_deadline = o.started + 1200
        o.latch = SimpleNamespace(reason=None); o.stop = threading.Event(); o.watcher = None
        o.test_log = None; o.xctest = SimpleNamespace(returncode=0)
        o.locks = []; o.minimum_free = 99; o.device = "synthetic"
        o.summary = {"status": "FAIL", "error": None, "processes": [], "finalizationErrors": []}
        calls = []
        for name in ("acquire_locks","bind_tools","capacity_admission","start_capacity_watch",
                     "bind_inputs","sign_case_packet","select_device","start_observer","import_case","runtime_case",
                     "close_products","close_inputs","close_tools"):
            setattr(o, name, lambda name=name: calls.append(name))
        o.cleanup_device = lambda: calls.append("cleanup_device")
        def source_fail():
            calls.append("close_source"); raise ValueError("SYNTHETIC_SOURCE_CHANGED")
        o.close_source = source_fail
        with patch.object(owner_module.binding, "source_inventory", return_value={"completeTrackedSource": True}), \
             patch.object(harness, "bind_build", return_value={"xctestrun": "synthetic"}), \
             patch.object(owner_module.native, "test_products_inventory", return_value={}), \
             patch.object(owner_module.native.NativeObservation, "finish", side_effect=lambda _:calls.append("finish")), \
             patch.object(owner_module.native, "validate_xctest"), patch("signal.setitimer"):
            result = o.run()
        self.assertEqual(result["status"], "FAIL")
        self.assertLess(calls.index("finish"), calls.index("cleanup_device"))
        self.assertLess(calls.index("cleanup_device"), calls.index("close_source"))
        self.assertIn("SYNTHETIC_SOURCE_CHANGED", " ".join(result["finalizationErrors"]))

    def test_local_invocation_profiles_preserve_original_child_and_cleanup_limits(self):
        self.assertEqual(job.PROFILES["case"]["childSeconds"], 1200)
        self.assertEqual(job.PROFILES["build"]["childSeconds"], 780)
        self.assertEqual(job.PROFILES["case"]["wholeSeconds"], 1240)
        self.assertEqual(job.PROFILES["build"]["wholeSeconds"], 820)
        for profile in job.PROFILES.values():
            self.assertEqual(profile["cleanupSeconds"], 8)
            self.assertEqual(profile["finalReserveSeconds"], 20)
        self.assertEqual(owner_module.PROFILE["engineSeconds"], 30)
        self.assertEqual(owner_module.PROFILE["uiSeconds"], 40)
        self.assertEqual(owner_module.PROFILE["preImportSeconds"], 310)


if __name__ == "__main__":
    unittest.main()
