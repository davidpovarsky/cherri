"""Pure file-only controls for full current native harness input inventories.

All fixture file bodies, build records and product observations are synthetic.
No compiler, build, signer, device, network or native test is invoked.
"""
from __future__ import annotations

import copy
import hashlib
import io
import json
from pathlib import Path
import tempfile
from types import SimpleNamespace
import unittest
from contextlib import redirect_stdout
from unittest.mock import patch

import native_complete_harness_build as harness

# Actual current source path membership; contents below are synthetic parser
# inputs. The production owner derives membership from its full source proof.
CURRENT_NAMES = (
    "ReceiverApp/Info.plist",
    "ReceiverApp/NativeEngineBridge.h",
    "ReceiverApp/NativeEngineValues.h",
    "ReceiverApp/NativeEngineValues.m",
    "ReceiverApp/NativeStoredWorkflowEngine.m",
    "ReceiverApp/NativeTestActionProvider.h",
    "ReceiverApp/NativeTestActionProvider.m",
    "ReceiverApp/ReceiverApp.swift",
    "ReceiverApp/TriggerAutomationEventReceiver.swift",
    "ReceiverApp/TriggerNotificationFixture.swift",
    "Shared/CallbackPayloadDiagnostics.swift",
    "Shared/DebugLabelPreviewPolicy.swift",
    "Shared/DifferentialImportTiming.swift",
    "Shared/EditorForegroundRecovery.swift",
    "Shared/EvidenceGeometry.swift",
    "Shared/ImportSheetSelection.swift",
    "Shared/LibraryForegroundGate.swift",
    "Shared/PrimaryNoInputLaunch.swift",
    "Shared/QATriggerAutomationEventContract.swift",
    "UITests/CherriDifferentialBatchUITests.swift",
    "UITests/CherriSimulatorQAUITests.swift",
    "UITests/DebugLabelPreviewObserver.swift",
    "UITests/FreshTriggerFixtureAdmissionUITests.swift",
    "UITests/FreshTriggerFixtureProfile.swift",
    "UITests/FreshTriggerFixtureProfileTests.swift",
    "UITests/QAImportedShortcutObserver.swift",
    "UITests/TriggerAutomationEventContractTests.swift",
    "UITests/TriggerEntityFixtureProfile.swift",
    "UITests/TriggerEntityFixtureProfileTests.swift",
    "UITests/TriggerImportedShortcutInspectionUITests.swift",
    "UITests/TriggerNotificationPermissionUITests.swift",
    "project.yml",
)
ADDED_NAMES = {
    "UITests/FreshTriggerFixtureAdmissionUITests.swift",
    "UITests/FreshTriggerFixtureProfile.swift",
    "UITests/FreshTriggerFixtureProfileTests.swift",
}


def encoded(value):
    return (json.dumps(value, sort_keys=True) + "\n").encode()


def pin(raw):
    return {"bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest(),
            "mode": "100644",
            "gitBlob": hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw).hexdigest()}


class CompleteProjectInventoryControls(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name).resolve(strict=True)
        self.sequence = 0
        self.no_child = patch("subprocess.Popen", side_effect=AssertionError("NO_CONTROL_CHILD"))
        self.child_mock = self.no_child.start()
        self.addCleanup(self.no_child.stop)
        self.no_network = patch("socket.create_connection", side_effect=AssertionError("NO_CONTROL_NETWORK"))
        self.no_network.start()
        self.addCleanup(self.no_network.stop)

    def project(self, count=32):
        names = list(CURRENT_NAMES)
        if count == 29:
            names = [name for name in names if name not in ADDED_NAMES]
        elif count == 33:
            names.append("UITests/InventoryGrowthControl.swift")
        elif count != len(CURRENT_NAMES):
            self.fail("unsupported synthetic inventory size")
        self.assertEqual(len(names), count)
        return {harness.PROJECT + name: pin(("// synthetic input: " + name + "\n").encode())
                for name in names}

    def plan(self, count=32):
        tool = {"path": "/Users/m1/synthetic-tool", "bytes": 1, "sha256": "1"*64}
        return {"schema": "cherri-native-complete-harness-plan/1",
                "repo": "/Users/m1/synthetic-source",
                "root": "/Users/m1/synthetic-build",
                "source": {"commitSha": "a"*40, "treeSha": "b"*40},
                "projectInputs": self.project(count),
                **{key: dict(tool) for key in ("macStorageTool", "macStorageImplementation",
                                              "xcodegenTool", "pythonTool")}}

    def binding_fixture(self, count=32, change=None):
        self.sequence += 1
        root = self.root / str(self.sequence)
        root.mkdir()
        build_plan = self.plan(count)
        source = {"commit": "a"*40, "tree": "b"*40, "completeTrackedSource": True,
                  "files": copy.deepcopy(build_plan["projectInputs"])}
        current = copy.deepcopy(source)
        after = copy.deepcopy(source)
        products = {"syntheticProductInventory": True}
        result = {"schema": harness.SCHEMA, "status": "BUILD_VALIDATED",
                  "builtHarnessCommitSha": "a"*40, "builtHarnessTree": "b"*40,
                  "executionLocation": "EXISTING_LOCAL_MAC", "sourceUnchanged": True,
                  "toolsUnchanged": True, "testsExecuted": False, "nativeInvocation": False,
                  "error": None, "finalizationErrors": [], "firstInterruption": None,
                  "profile": copy.deepcopy(harness.PROFILE), "projectInputCount": count,
                  "xctestrun": "/Users/m1/synthetic-products/QA.xctestrun",
                  "receiverApp": "/Users/m1/synthetic-products/Receiver.app",
                  "processes": [{"observation": {"result": "PASS", "exitCode": 0},
                                 "process": {"cleanupParentReaped": True,
                                             "groupPresentAfterCleanup": False}}]}
        if change is not None:
            change(build_plan, source, after, current, result)
        for name, data in (("source-before", source), ("source-after", after)):
            folder = root / name
            folder.mkdir()
            raw = encoded(data)
            (folder / "snapshot.original.json").write_bytes(raw)
            field = "sourceBeforeSHA256" if name == "source-before" else "sourceAfterSHA256"
            result[field] = hashlib.sha256(raw).hexdigest()
        (root / "plan.original.json").write_bytes(encoded(build_plan))
        raw = encoded(products)
        (root / "build-products.original.json").write_bytes(raw)
        result["productInventory"] = {"bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest()}
        raw = encoded(result)
        (root / "result.original.json").write_bytes(raw)
        selected = {"buildRoot": str(root), "buildResultSHA256": hashlib.sha256(raw).hexdigest(),
                    "builtHarnessCommitSha": "a"*40}
        return selected, current, products

    def bind(self, count=32, change=None):
        selected, current, products = self.binding_fixture(count, change)
        with patch.object(harness.native, "test_products_inventory", return_value=products) as observed:
            value = harness.bind_build(selected, current)
        self.assertEqual(observed.call_count, 1)
        return value

    def rejected(self, change, message, count=32):
        selected, current, products = self.binding_fixture(count, change)
        with patch.object(harness.native, "test_products_inventory", return_value=products), \
                self.assertRaisesRegex(ValueError, message):
            harness.bind_build(selected, current)

    def test_current32_plan_preserves_every_selected_pin(self):
        plan = self.plan()
        before = copy.deepcopy(plan)
        self.assertIs(harness.validate_plan(plan), plan)
        self.assertEqual(plan, before)
        self.assertEqual(len(plan["projectInputs"]), 32)

    def test_future33_plan_is_source_inventory_not_a_second_fixed_count(self):
        plan = self.plan(33)
        self.assertIs(harness.validate_plan(plan), plan)
        self.assertIn(harness.PROJECT + "UITests/InventoryGrowthControl.swift", plan["projectInputs"])

    def test_historical_complete29_plan_remains_explicitly_historical_fixture(self):
        plan = self.plan(29)
        self.assertIs(harness.validate_plan(plan), plan)
        self.assertEqual(len(plan["projectInputs"]), 29)

    def test_empty_plan_cannot_claim_a_complete_project(self):
        plan = self.plan()
        plan["projectInputs"] = {}
        with self.assertRaisesRegex(ValueError, "ACTUAL_COMPLETE_29_PROJECT_INPUTS"):
            harness.validate_plan(plan)

    def test_project_spec_is_required(self):
        plan = self.plan()
        del plan["projectInputs"][harness.PROJECT + "project.yml"]
        with self.assertRaisesRegex(ValueError, "ACTUAL_COMPLETE_29_PROJECT_INPUTS"):
            harness.validate_plan(plan)

    def test_foreign_namespace_is_rejected(self):
        plan = self.plan()
        plan["projectInputs"]["tools/shortcuts-simulator-qa/XcodeProject-other/foreign.swift"] = pin(b"foreign")
        with self.assertRaisesRegex(ValueError, "ACTUAL_COMPLETE_29_PROJECT_INPUTS"):
            harness.validate_plan(plan)

    def test_noncanonical_relative_paths_remain_rejected(self):
        for relative in ("UITests/../foreign.swift", "UITests//foreign.swift", "UITests/"):
            with self.subTest(relative=relative):
                plan = self.plan()
                plan["projectInputs"][harness.PROJECT + relative] = pin(b"invalid")
                with self.assertRaises(ValueError):
                    harness.validate_plan(plan)

    def test_symlink_mode_remains_rejected(self):
        plan = self.plan()
        plan["projectInputs"][harness.PROJECT + "project.yml"]["mode"] = "120000"
        with self.assertRaisesRegex(ValueError, "PROJECT_PIN_IDENTITY"):
            harness.validate_plan(plan)

    def test_original_per_file_bound_remains_exact(self):
        plan = self.plan()
        plan["projectInputs"][harness.PROJECT + "project.yml"]["bytes"] = 2*1024**2 + 1
        with self.assertRaisesRegex(ValueError, "PROJECT_PIN_IDENTITY"):
            harness.validate_plan(plan)

    def test_current32_binding_returns_the_full_current_inventory(self):
        value = self.bind()
        self.assertEqual(value["projectInputCount"], 32)
        self.assertEqual(value["projectInputs"], self.project())
        self.assertFalse(value["nativeInvocation"])
        self.assertFalse(value["formalAcceptanceGranted"])

    def test_future33_binding_derives_count_from_all_authenticated_rows(self):
        value = self.bind(33)
        self.assertEqual(value["projectInputCount"], 33)
        self.assertEqual(value["projectInputs"], self.project(33))

    def test_historical29_binding_does_not_relabel_it_current32(self):
        value = self.bind(29)
        self.assertEqual(value["projectInputCount"], 29)
        self.assertEqual(value["projectInputs"], self.project(29))

    def test_current32_rejects_stale29_receipt(self):
        self.rejected(lambda p, b, a, c, r: r.update(projectInputCount=29),
                      "CURRENT_ENTIRE_RECEIVER_PROJECT_MATCHES_BUILD")

    def test_current32_rejects_overclaimed33_receipt(self):
        self.rejected(lambda p, b, a, c, r: r.update(projectInputCount=33),
                      "CURRENT_ENTIRE_RECEIVER_PROJECT_MATCHES_BUILD")

    def test_noninteger_or_zero_count_cannot_equal_real_membership(self):
        for value in (True, 32.0, "32", 0, -1):
            with self.subTest(value=repr(value)):
                self.rejected(lambda p, b, a, c, r: r.update(projectInputCount=value),
                              "EXACT_LOCAL_BUILD_PROFILE")

    def test_omitted_added_input_is_rejected(self):
        def change(p, b, a, c, r):
            del p["projectInputs"][harness.PROJECT + "UITests/FreshTriggerFixtureProfile.swift"]
        self.rejected(change, "CURRENT_ENTIRE_RECEIVER_PROJECT_MATCHES_BUILD")

    def test_unselected_extra_input_is_rejected(self):
        def change(p, b, a, c, r):
            p["projectInputs"][harness.PROJECT + "UITests/Unselected.swift"] = pin(b"unselected")
        self.rejected(change, "CURRENT_ENTIRE_RECEIVER_PROJECT_MATCHES_BUILD")

    def test_same_count_path_substitution_is_rejected(self):
        def change(p, b, a, c, r):
            old = harness.PROJECT + "UITests/FreshTriggerFixtureProfile.swift"
            p["projectInputs"][harness.PROJECT + "UITests/Unselected.swift"] = p["projectInputs"].pop(old)
        self.rejected(change, "CURRENT_ENTIRE_RECEIVER_PROJECT_MATCHES_BUILD")

    def test_changed_project_hash_is_rejected(self):
        def change(p, b, a, c, r):
            p["projectInputs"][harness.PROJECT + "UITests/FreshTriggerFixtureProfile.swift"]["sha256"] = "e"*64
        self.rejected(change, "CURRENT_ENTIRE_RECEIVER_PROJECT_MATCHES_BUILD")

    def test_changed_project_mode_is_rejected(self):
        def change(p, b, a, c, r):
            p["projectInputs"][harness.PROJECT + "UITests/FreshTriggerFixtureProfile.swift"]["mode"] = "100755"
        self.rejected(change, "CURRENT_ENTIRE_RECEIVER_PROJECT_MATCHES_BUILD")

    def test_changed_after_source_is_rejected(self):
        def change(p, b, a, c, r):
            a["files"][harness.PROJECT + "UITests/FreshTriggerFixtureProfile.swift"]["sha256"] = "e"*64
        self.rejected(change, "BUILD_FULL_SOURCE_CLOSURE")

    def test_current_source_must_match_every_built_project_input(self):
        def change(p, b, a, c, r):
            c["files"][harness.PROJECT + "UITests/FreshTriggerFixtureProfile.swift"]["gitBlob"] = "e"*40
        self.rejected(change, "CURRENT_ENTIRE_RECEIVER_PROJECT_MATCHES_BUILD")

    def test_source_must_still_be_complete_tracked_source(self):
        def change(p, b, a, c, r):
            b["completeTrackedSource"] = a["completeTrackedSource"] = False
        self.rejected(change, "BUILD_FULL_SOURCE_CLOSURE")

    def test_product_hash_guard_remains_enforced(self):
        selected, current, products = self.binding_fixture()
        root = Path(selected["buildRoot"])
        (root / "build-products.original.json").write_bytes(encoded({"changed": True}))
        with patch.object(harness.native, "test_products_inventory", return_value=products), \
                self.assertRaisesRegex(ValueError, "BUILD_PRODUCT_ORIGINAL_HASH"):
            harness.bind_build(selected, current)

    def test_unreaped_group_cannot_be_hidden_by_inventory_growth(self):
        def change(p, b, a, c, r):
            r["processes"][0]["process"]["cleanupParentReaped"] = False
        self.rejected(change, "BUILD_ORIGINAL_PROCESS_CLOSURE")

    def test_original_build_profile_cannot_be_widened(self):
        def change(p, b, a, c, r):
            r["profile"]["buildSeconds"] += 1
        self.rejected(change, "EXACT_LOCAL_BUILD_PROFILE")

    def test_pre_child_failure_report_records_selected32_without_a_child(self):
        plan = self.plan()
        plan["repo"] = str(self.root / "source")
        plan["root"] = str(self.root / "failed-build")
        Path(plan["repo"]).mkdir()
        with patch.object(harness.sys, "platform", "darwin"), \
                patch.dict(harness.os.environ, {}, clear=True), \
                patch.object(harness, "tool_bytes", side_effect=ValueError("SYNTHETIC_PRE_CHILD_STOP")), \
                patch.object(harness.shutil, "disk_usage", return_value=SimpleNamespace(free=8*1024**3)), \
                patch.object(harness.signal, "setitimer"), redirect_stdout(io.StringIO()):
            status = harness.execute(plan, harness.time.monotonic(), SimpleNamespace(reason=None))
        self.assertEqual(status, 1)
        result = json.loads((Path(plan["root"]) / "result.original.json").read_bytes())
        self.assertEqual(result["projectInputCount"], 32)
        self.assertEqual(result["status"], "FAIL")
        self.assertEqual(result["processes"], [])
        self.assertIn("SYNTHETIC_PRE_CHILD_STOP", result["error"]["message"])
        self.assertFalse(result["testsExecuted"])
        self.assertFalse(result["nativeInvocation"])
        self.child_mock.assert_not_called()


if __name__ == "__main__":
    unittest.main(verbosity=2)
