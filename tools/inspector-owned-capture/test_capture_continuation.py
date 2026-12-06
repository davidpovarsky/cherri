"""Focused synthetic provenance/timing controls; these do not observe Apple UI."""
import copy
import json
import math
import os
from pathlib import Path
import plistlib
import socket
import subprocess
import tempfile
import unittest

import capture_owned as controller
from capture_contract import BASE, PREFIX, FIXTURE, import_dispatch_timeout, original_json, pin, signing_provenance
from capture_continuation import prepare_continuation, validate_continuation


class ContinuationContractTests(unittest.TestCase):
    def setUp(self):
        location = Path(os.environ["INSPECTOR_CONTINUATION_TEST_ROOT"]).resolve()
        location.mkdir(parents=True, exist_ok=True)
        self.temp = tempfile.TemporaryDirectory(dir=location)
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.parent_repo = self.root / "parent-source"
        self.parent_repo.mkdir()
        self.parent_run = self.root / "parent-run"
        self.parent_run.mkdir()
        self.child_repo = self.root / "child-source"
        self.child_run = self.root / "child-run"
        self.child_run.mkdir()
        self.qa_name = "tools/shortcuts-simulator-qa/XcodeProject/Shared/Proof.swift"
        self.fixture_name = PREFIX + FIXTURE + ".cherri"
        for name, data in ((self.qa_name, b"import Foundation\n"),
                           (self.fixture_name, b'text("synthetic contract fixture")\n'),
                           (PREFIX + "controller-version.txt", b"parent\n")):
            self.write(self.parent_repo / name, data)
        self.command(["git", "init", "-q"], self.parent_repo)
        self.commit(self.parent_repo, "synthetic parent")
        self.command(["git", "clone", "-q", "--no-hardlinks", str(self.parent_repo), str(self.child_repo)], self.root)
        (self.child_repo / PREFIX / "controller-version.txt").write_bytes(b"child\n")
        self.commit(self.child_repo, "synthetic child")
        self.binary = self.root / "synthetic-compiler"
        self.binary.write_bytes(b"synthetic compiler bytes; never executable")
        self.parent = self.frozen(self.parent_repo, self.parent_run, "synthetic-parent")
        self.child = self.frozen(self.child_repo, self.child_run, "synthetic-child")
        original_json(self.parent_run / "freeze.json", self.parent)

        actions = [{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                    "WFWorkflowActionParameters": {"WFTextActionText": "synthetic contract fixture"}}]
        unsigned = self.parent_run / "phase-compile-01" / (FIXTURE + ".shortcut")
        self.write(unsigned, plistlib.dumps({"WFWorkflowActions": actions}))
        fixture_pin = pin(self.parent_repo / self.fixture_name)
        self.receipts = {}
        self.receipt("compile", {"source": fixture_pin, "unsigned": pin(unsigned),
            "nativeActionCount": 1, "actionIdentifiers": ["is.workflow.actions.gettext"],
            "actualOutputs": [pin(unsigned)]})

        signed = self.parent_run / "phase-sign-01" / (FIXTURE + ".shortcut")
        self.write(signed, b"AEA1" + b"\x01" * 32)
        provenance = {"schemaVersion": "1.4", "compilerCommitSha": controller.COMPILER_SHA,
            "signingMethod": "HUBSIGN_REMOTE_SERVICE", "serviceName": "Shortcuty Sign",
            "shortcutName": FIXTURE, "sourceFile": FIXTURE + ".cherri",
            "sourceSha256": fixture_pin["sha256"], "unsignedFile": unsigned.name,
            "unsignedPlistSha256": pin(unsigned)["sha256"], "unsignedByteSize": unsigned.stat().st_size,
            "nativeActionCount": 1, "signedFile": signed.name, "signedArtifactSha256": pin(signed)["sha256"],
            "signedByteSize": signed.stat().st_size, "headerMagic": "AEA1", "verificationTier": "AEA1_HEADER_PASS"}
        prov_path = signed.parent / "signing-provenance.json"
        original_json(prov_path, provenance)
        binding = signing_provenance(provenance, source=fixture_pin, unsigned=pin(unsigned),
            signed=pin(signed), compiler=controller.COMPILER_SHA, action_count=1)
        self.receipt("sign", {"source": fixture_pin, "unsigned": pin(unsigned), "signed": pin(signed),
            "provenance": pin(prov_path), "provenanceFields": provenance, "binding": binding})
        stage = self.parent_run / "phase-build-01/XcodeProject/Shared/Proof.swift"
        self.write(stage, (self.parent_repo / self.qa_name).read_bytes())
        copied = stage.parents[2] / "harness-source-copy.json"
        original_json(copied, [pin(stage)])
        products = self.parent_run / "DerivedData/Build/Products"
        product = products / "Debug-iphonesimulator/QA.app/QA"
        self.write(product, b"synthetic retained product; never executable")
        spec = products / "QA.xctestrun"
        self.write(spec, plistlib.dumps({"SyntheticContractFixture": True}))
        self.receipt("build", {"builtHarnessCommitSha": self.parent["sourceCommit"],
            "harnessSource": pin(copied), "xctestrun": pin(spec), "products": [pin(product)]})
        self.owner = {"schema": "cherri-owned-simulator-selection/1",
            "sourceCommit": self.parent["sourceCommit"], "runId": self.parent["runId"],
            "udid": "00000000-0000-4000-8000-000000000001",
            "deviceName": controller.DEVICE_NAME, "deviceTypeIdentifier": controller.DEVICE_TYPE,
            "runtimeId": controller.RUNTIME, "runtimeName": "iOS 27.0", "runtimeVersion": "27.0"}
        owner_path = self.parent_run / "phase-device-01/owner-record.json"
        owner_path.parent.mkdir()
        original_json(owner_path, self.owner)
        self.receipt("device", {"ownerRecord": pin(owner_path), "udid": self.owner["udid"]})
        self.checkpoint_path = self.root / "checkpoint.json"
        self.checkpoint = {"schema": "cherri-inspector-preparation-checkpoint/1",
            "sourceCommit": self.parent["sourceCommit"], "runId": self.parent["runId"],
            "host": self.parent["host"], "task": self.parent["allocation"]["task"],
            "agent": self.parent["allocation"]["agentId"],
            "members": [pin(self.parent_run / "freeze.json")] + [
                pin(self.parent_run / ("phase-" + name + "-01/receipt.json")) for name in self.receipts]}
        original_json(self.checkpoint_path, self.checkpoint)

    @staticmethod
    def write(path, data):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(data)

    @staticmethod
    def command(args, cwd):
        return subprocess.check_output(args, cwd=cwd, stderr=subprocess.PIPE)

    def commit(self, root, message):
        self.command(["git", "add", "."], root)
        self.command(["git", "-c", "user.name=Synthetic Fixture",
                      "-c", "user.email=fixture@example.invalid", "commit", "-q", "-m", message], root)

    def frozen(self, repo, run, name):
        source = self.command(["git", "rev-parse", "HEAD"], repo).decode().strip()
        allocation = {"task": "1221197106347577", "agentId": "agent-b677d952fe974b5cb14c8fc5bee2dfc7",
            "baseCommit": BASE, "ownedPrefix": PREFIX, "host": socket.gethostname(),
            "runtime": controller.RUNTIME, "deviceType": controller.DEVICE_TYPE,
            "deviceName": controller.DEVICE_NAME}
        claim = run / "allocation.json"
        original_json(claim, allocation)
        names = self.command(["git", "ls-files"], repo).decode().splitlines()
        return {"schema": "cherri-owned-capture-frozen/1", "sourceCommit": source,
            "originalHarnessSourceCommit": BASE, "builtHarnessCommitSha": source,
            "controllerCommitSha": source, "compilerCommitSha": controller.COMPILER_SHA,
            "compiler": pin(self.binary), "repository": str(repo), "runRoot": str(run),
            "host": socket.gethostname(), "runId": name, "runNonce": "nonce-" + name,
            "allocation": allocation, "allocationOriginal": pin(claim),
            "inputs": [pin(repo / name) for name in names], "runtimeExecutionAllowed": False}

    def receipt(self, name, result):
        value = {"schema": "cherri-owned-capture-phase/1", "phase": name, "status": "COMPLETED",
            "sourceCommit": self.parent["sourceCommit"], "runId": self.parent["runId"],
            "runNonce": self.parent["runNonce"], "runtimeExecuted": False,
            "formalAcceptanceGranted": False, "result": result}
        path = self.parent_run / ("phase-" + name + "-01/receipt.json")
        path.parent.mkdir(exist_ok=True)
        original_json(path, value)
        self.receipts[name] = value

    def prepare(self, child=None):
        return prepare_continuation(child or self.child, self.parent_run, pin(self.checkpoint_path),
            load_parent=controller.load_frozen, previous=controller.previous, git=controller.git)

    def adopted_child(self):
        value = copy.deepcopy(self.child)
        value["continuation"] = self.prepare(value)
        value["builtHarnessCommitSha"] = value["continuation"]["builtHarnessCommitSha"]
        original_json(self.child_run / "freeze.json", value)
        return value

    def repin_receipt(self, name):
        path = self.parent_run / ("phase-" + name + "-01/receipt.json")
        path.write_text(json.dumps(self.receipts[name]))
        self.checkpoint["members"] = [pin(path) if row["path"] == str(path) else row
                                      for row in self.checkpoint["members"]]
        self.checkpoint_path.write_text(json.dumps(self.checkpoint))

    def test_references_preserve_parent_source_owner_and_never_copy_pass_receipts(self):
        value = self.prepare()
        self.assertEqual(value["parentSourceCommit"], self.parent["sourceCommit"])
        self.assertNotEqual(value["parentSourceCommit"], self.child["sourceCommit"])
        self.assertEqual(value["deviceOwnerRunId"], self.parent["runId"])
        self.assertEqual(set(value["phases"]), {"compile", "sign", "build", "device"})
        self.assertFalse(value["reusedNativeAcceptance"])
        self.assertFalse(list(self.child_run.glob("phase-*/receipt.json")))

    def test_child_load_and_xctest_use_exact_retained_parent_products(self):
        child = self.adopted_child()
        loaded, _ = controller.load_frozen(self.child_run)
        self.assertEqual(loaded["builtHarnessCommitSha"], self.parent["sourceCommit"])
        args = controller.xctest_arguments(self.child_run, self.owner["udid"], "owned-test", self.root / "result")
        self.assertIn(self.receipts["build"]["result"]["xctestrun"]["path"], args)
        self.assertEqual(controller.previous(self.child_run, "compile")[0].parent,
                         self.parent_run / "phase-compile-01")

    def test_adopted_preparation_phases_cannot_be_replayed(self):
        child = self.adopted_child()
        for phase in ("compile", "sign", "build", "device"):
            with self.subTest(phase=phase), self.assertRaisesRegex(ValueError, "ACCEPTED_PHASE_REPLAY"):
                controller.phase(child, self.child_repo, self.child_run, phase, "01", self.root / "missing")
        self.assertFalse(list(self.child_run.glob("phase-*")))

    def test_parent_source_mutation_is_rejected(self):
        (self.parent_repo / self.qa_name).write_text("changed")
        with self.assertRaisesRegex(ValueError, "INPUT_HASH_CHANGED"):
            self.prepare()

    def test_child_harness_mutation_with_recomputed_pin_is_rejected(self):
        p = self.child_repo / self.qa_name
        p.write_text("changed")
        self.child["inputs"] = [pin(p) if row["path"] == str(p) else row for row in self.child["inputs"]]
        with self.assertRaisesRegex(ValueError, "CONTINUATION_HARNESS_SOURCE_CHANGED"):
            self.prepare()

    def test_child_fixture_mutation_is_rejected(self):
        p = self.child_repo / self.fixture_name
        p.write_text('text("different")')
        self.child["inputs"] = [pin(p) if row["path"] == str(p) else row for row in self.child["inputs"]]
        with self.assertRaisesRegex(ValueError, "CONTINUATION_FIXTURE_CHANGED"):
            self.prepare()

    def test_signed_artifact_mutation_is_rejected(self):
        p = Path(self.receipts["sign"]["result"]["signed"]["path"])
        p.write_bytes(p.read_bytes() + b"changed")
        with self.assertRaisesRegex(ValueError, "INPUT_HASH_CHANGED"):
            self.prepare()

    def test_signing_provenance_mutation_is_rejected(self):
        p = Path(self.receipts["sign"]["result"]["provenance"]["path"])
        p.write_text("{}")
        with self.assertRaisesRegex(ValueError, "INPUT_HASH_CHANGED"):
            self.prepare()

    def test_parent_receipt_even_metadata_only_change_is_rejected(self):
        p = self.parent_run / "phase-build-01/receipt.json"
        value = json.loads(p.read_text()); value["newMetadata"] = True
        p.write_text(json.dumps(value))
        with self.assertRaisesRegex(ValueError, "CONTINUATION_PARENT_RECEIPT_CHANGED"):
            self.prepare()

    def test_parent_freeze_change_is_rejected_by_original_checkpoint(self):
        p = self.parent_run / "freeze.json"
        value = json.loads(p.read_text()); value["newMetadata"] = True
        p.write_text(json.dumps(value))
        with self.assertRaisesRegex(ValueError, "CONTINUATION_PARENT_FREEZE_CHANGED"):
            self.prepare()

    def test_resealed_wrong_harness_identity_still_fails(self):
        self.receipts["build"]["result"]["builtHarnessCommitSha"] = self.child["sourceCommit"]
        self.repin_receipt("build")
        with self.assertRaisesRegex(ValueError, "CONTINUATION_BUILT_HARNESS_IDENTITY"):
            self.prepare()

    def test_resealed_wrong_device_owner_still_fails(self):
        p = Path(self.receipts["device"]["result"]["ownerRecord"]["path"])
        changed = dict(self.owner, sourceCommit=self.child["sourceCommit"])
        p.write_text(json.dumps(changed))
        self.receipts["device"]["result"]["ownerRecord"] = pin(p)
        self.repin_receipt("device")
        with self.assertRaisesRegex(ValueError, "CONTINUATION_DEVICE_OWNER_IDENTITY"):
            self.prepare()

    def test_child_wrong_host_or_owner_is_rejected(self):
        child = copy.deepcopy(self.child); child["host"] = "other-host"
        with self.assertRaisesRegex(ValueError, "CONTINUATION_HOST_RUNTIME"):
            self.prepare(child)
        child = copy.deepcopy(self.child); child["allocation"]["agentId"] = "other-agent"
        with self.assertRaisesRegex(ValueError, "CONTINUATION_ALLOCATION_IDENTITY"):
            self.prepare(child)

    def test_duplicate_accepted_parent_phase_is_ambiguous(self):
        p = self.parent_run / "phase-compile-02/receipt.json"
        self.write(p, json.dumps(self.receipts["compile"]).encode())
        with self.assertRaisesRegex(ValueError, "PREREQUISITE_AMBIGUOUS"):
            self.prepare()

    def test_failed_parent_phase_is_never_adopted(self):
        self.receipts["build"]["status"] = "FAILED"
        self.repin_receipt("build")
        with self.assertRaisesRegex(ValueError, "PREREQUISITE_MISSING_BUILD"):
            self.prepare()

    def test_new_unpinned_app_product_is_rejected(self):
        self.write(self.parent_run / "DerivedData/Build/Products/Debug-iphonesimulator/QA.app/extra", b"new")
        with self.assertRaisesRegex(ValueError, "CONTINUATION_PRODUCT_SET_CHANGED"):
            self.prepare()

    def test_import_or_boot_cannot_be_injected_into_adopted_phases(self):
        child = self.adopted_child()
        child["continuation"]["phases"]["import"] = child["continuation"]["phases"]["build"]
        with self.assertRaisesRegex(ValueError, "CONTINUATION_REFERENCE_SHAPE"):
            validate_continuation(child, load_parent=controller.load_frozen,
                                  previous=controller.previous, git=controller.git)


class DispatchBudgetTests(unittest.TestCase):
    def test_exact_original_sixty_seconds_is_returned(self):
        for remaining in (60, 60.000001, 120, 240):
            self.assertEqual(import_dispatch_timeout(remaining), 60)

    def test_insufficient_remaining_time_fails_before_dispatch(self):
        for remaining in (-1, 0, 59.999999):
            with self.subTest(remaining=remaining), self.assertRaisesRegex(ValueError, "IMPORT_DISPATCH_BUDGET_INSUFFICIENT"):
                import_dispatch_timeout(remaining)

    def test_nonfinite_and_non_numeric_budget_is_rejected(self):
        for remaining in (True, None, "60", math.nan, math.inf, -math.inf):
            with self.subTest(remaining=remaining), self.assertRaisesRegex(ValueError, "IMPORT_DISPATCH_BUDGET_INSUFFICIENT"):
                import_dispatch_timeout(remaining)


if __name__ == "__main__":
    unittest.main(verbosity=2)
