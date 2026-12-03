"""Causal controls for the separate dedicated53 lifecycle glue.

Every signature/import/runtime in this module is a synthetic stub. No child,
native engine, simulator, signing service or source mutation is permitted.
"""
import contextlib
import copy
import hashlib
import json
import os
from pathlib import Path
import plistlib
import tempfile
import unittest
from unittest import mock

import native_dedicated53_case_owner as owner
import native_dedicated53_bundle as bundle
import dedicated53_packets as packets
import native_complete_case_job as outer
import native_complete_sentinel_launcher as launcher

TOKEN = "1234567890abcdef1234567890abcdef"
NONCE = "abcdef0123456789abcdef0123456789"
SOURCE = {"commitSha": "a"*40, "treeSha": "b"*40, "sourceReceiptSHA256": "c"*64}
ROLE_UUIDS = {"target": "00000000-0000-4000-8000-000000000001",
              "caller": "00000000-0000-4000-8000-000000000002"}


def checked_case(key, target_count=1, caller_count=1):
    requirement, case_id = key.split("/", 1)
    packet = {"requirement": requirement, "caseId": case_id, "fixtureId": key, "packetToken": TOKEN}
    roles = ("target", "caller") if requirement == "M02" else ("target",)
    workflows = {}
    for role in roles:
        name = packets.workflow_name(requirement, case_id, TOKEN, caller=role == "caller")
        count = target_count if role == "target" else caller_count
        document = {"WFWorkflowName": name, "WFWorkflowActions": [
            {"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"} for _ in range(count)]}
        raw = plistlib.dumps(document, fmt=plistlib.FMT_BINARY)
        record = {"name": name, "unsignedSha256": owner.sha(raw), "actionCount": count}
        workflows[role] = {"packet": record, "raw": raw, "document": document}
        packet[role] = record
    if "caller" not in workflows: packet["caller"] = None
    original = json.dumps(packet, sort_keys=True, separators=(",", ":")).encode()
    return {"packet": packet, "workflows": workflows, "rootRole": roles[-1], "originalJSON": original,
            "canonicalUnsigned": workflows["target"]["raw"], "canonicalSource": b""}


def plan(root, key):
    return {"schema": owner.PLAN_SCHEMA, "repo": "/Users/m1/d53-source",
        "root": "/Users/m1/d53-case", "controllerCommitSha": "d"*40, "compilerSource": SOURCE,
        "builtHarnessCommitSha": "d"*40, "buildRoot": "/Users/m1/d53-build",
        "buildResultSHA256": "e"*64, "preparedRoot": "/Users/m1/d53-prepared",
        "preparedManifest": {"path": "manifest.json", "bytes": 1, "sha256": "f"*64},
        "runId": "synthetic_d53", "runNonce": NONCE, "caseKey": key,
        "devicePolicy": {"mode": "create-only-case-owned",
            "runtimeId": "com.apple.CoreSimulator.SimRuntime.iOS-27-0",
            "deviceTypeIdentifier": "com.apple.CoreSimulator.SimDeviceType.iPhone-16"},
        "estimatedIncrementalBytes": 1, "pythonExecutableSHA256": "1"*64, "nativeProbeConfig": None}


class Dedicated53LifecycleControls(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="d53-control-", dir=os.environ.get("CHERRI_D53_CONTROL_TMP"))
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name).resolve(strict=True)
        self.addCleanup(mock.patch.stopall)
        mock.patch("subprocess.Popen", side_effect=AssertionError("NO_CHILD_IN_D53_CONTROLS")).start()
        mock.patch("os.execv", side_effect=AssertionError("NO_EXEC_IN_D53_CONTROLS")).start()

    def make_owner(self, checked):
        instance = object.__new__(owner.Dedicated53CaseObservation)
        instance.root = self.root / "case"; instance.root.mkdir()
        instance.folder = instance.root / "runtime"; instance.folder.mkdir()
        instance.process_folder = instance.folder / "processes"; instance.process_folder.mkdir()
        instance.plan = plan(self.root, checked["packet"]["fixtureId"])
        instance.selected = checked; instance.roles = owner.packet_roles(checked)
        instance.workflows = {}; instance.empty_policies = {}
        instance.import_contexts = {}; instance.import_receipts = {}; instance.library_befores = {}
        instance.workflow_originals = {}; instance.library_rows = {}
        instance.native_probe = None
        instance.device = "00000000-0000-4000-8000-000000000003"
        instance.device_record = {"runtimeId": "com.apple.CoreSimulator.SimRuntime.iOS-27-0"}
        instance.input_root = instance.folder / "inputs"; instance.input_root.mkdir()
        instance.summary = {"status": bundle.OWNER_STATUS, "error": None, "finalizationErrors": [],
                            "actualRuntimeDispatches": 0}
        signer_raw = b"synthetic-signer-only"
        instance.prepared = mock.Mock()
        instance.prepared.manifest = {"packetToken": TOKEN, "signingPolicy": {
            "method": "owned-dedicated53-role-shortcuts-sign/1", "childSeconds": 120,
            "signer": {"path": "/usr/bin/shortcuts", "bytes": len(signer_raw), "sha256": owner.sha(signer_raw)}}}
        for role in instance.roles:
            selected = checked["workflows"][role]
            p = instance.input_root / role; p.mkdir()
            unsigned, signed = p / "unsigned.original.shortcut", p / "signed.original.shortcut"
            unsigned.write_bytes(selected["raw"])
            instance.workflows[role] = {"unsigned": unsigned, "signed": signed, "signedBytes": None,
                                       "signedPin": None, "name": selected["packet"]["name"]}
            instance.empty_policies[role] = owner.replay.empty_policy(checked["packet"], role, owner.sha(checked["originalJSON"]))
        return instance, signer_raw

    def fake_imports(self, instance, *, duplicate=False):
        calls = []
        for role in instance.roles:
            item = instance.workflows[role]
            signed = b"AEA1" + role.encode()*20
            item["signed"].write_bytes(signed); item["signedBytes"] = signed
            item["signedPin"] = bundle.file_pin(item["signed"])
        def imported(actual_owner, expected, unsigned, signed, **kwargs):
            self.assertIs(actual_owner, instance)
            role = next(role for role in instance.roles if unsigned == instance.workflows[role]["unsigned"])
            self.assertEqual(expected["phaseId"], "import-" + role + "-" + NONCE)
            self.assertEqual(kwargs["empty_target"], instance.empty_policies[role])
            self.assertIsNone(kwargs["native_probe"])
            calls.append(role)
            actions = instance.selected["workflows"][role]["document"]["WFWorkflowActions"]
            row = {"workflowUUID": ROLE_UUIDS["target" if duplicate else role],
                   "actionsTypedSHA256": owner.sha(owner.library.typed_tree(actions))}
            return {"nativeRecord": row}, {"synthetic": role}
        return calls, imported

    def test_original_case_and_transport_limits_are_retained(self):
        for field in ("wholeSeconds", "finalReserveSeconds", "cleanupSeconds", "finalReceiptSeconds",
                      "engineSeconds", "uiSeconds", "xctestStartupSeconds", "importAckSeconds",
                      "preImportSeconds", "receiverInstallSeconds", "liveFloorBytes", "ramAdmissionBytes",
                      "caseOriginalBytes"):
            self.assertEqual(owner.PROFILE[field], owner.common.PROFILE[field])
        self.assertEqual((owner.WHOLE_SECONDS, owner.FINAL_RESERVE_SECONDS), (1200, 430))
        self.assertEqual(outer.PROFILES["dedicated53"], outer.PROFILES["case"])
        self.assertEqual(outer.PROFILES["dedicated53"]["streamBytesPerChannel"], 2*1024**2)

    def test_plan_has_distinct_schema_and_original53_inventory(self):
        wanted = plan(self.root, "FN04/without_functions")
        self.assertEqual(owner.validate_plan(wanted), wanted)
        for changed in (dict(wanted, schema=owner.common.PLAN_SCHEMA), dict(wanted, caseKey="BRG31/unlisted")):
            with self.assertRaises(Exception): owner.validate_plan(changed)

    def test_target_precedes_separate_caller(self):
        checked = checked_case("M02/main/return_text")
        self.assertEqual(owner.packet_roles(checked), ("target", "caller"))
        self.assertEqual(owner.packet_roles(checked_case("FN04/without_functions")), ("target",))

    def test_only_two_exact_empty_targets_are_admitted(self):
        for key in packets.EMPTY_TARGETS:
            self.assertEqual(owner.packet_roles(checked_case(key, target_count=0)), ("target", "caller"))
        for checked in (checked_case("M02/main/return_text", target_count=0),
                        checked_case("M02/exact_native/actions_0", target_count=0, caller_count=0)):
            with self.assertRaises(Exception): owner.packet_roles(checked)

    def test_total_action_cap_includes_real_caller(self):
        with self.assertRaises(Exception):
            owner.packet_roles(checked_case("M02/main/return_text", target_count=2048))
        self.assertEqual(owner.packet_roles(checked_case("M02/main/return_text", target_count=2047)),
                         ("target", "caller"))

    def test_unlisted_role_and_missing_caller_are_rejected(self):
        checked = checked_case("M02/main/return_text")
        checked["workflows"]["unknown"] = checked["workflows"]["target"]
        with self.assertRaises(Exception): owner.packet_roles(checked)
        del checked["workflows"]["unknown"]; del checked["workflows"]["caller"]
        with self.assertRaises(Exception): owner.packet_roles(checked)

    def test_import_binds_both_actual_records_and_root_caller(self):
        instance, _ = self.make_owner(checked_case("M02/main/return_text"))
        calls, imported = self.fake_imports(instance)
        with mock.patch.object(owner, "imported_unique", side_effect=imported):
            instance.import_case()
        self.assertEqual(calls, ["target", "caller"])
        self.assertEqual(instance.context["rootRole"], "caller")
        self.assertEqual(instance.context["workflowUUID"], ROLE_UUIDS["caller"])
        self.assertEqual(set(instance.registry), {"target", "caller"})
        self.assertEqual(instance.context["phaseId"], "import-caller-" + NONCE)
        raw = (instance.folder / "workflow-registry.original.json").read_bytes()
        self.assertFalse(raw.endswith(b"\n"))
        self.assertEqual(owner.sha(raw), instance.context["workflowRegistrySHA256"])

    def test_same_imported_uuid_cannot_stand_for_target_and_caller(self):
        instance, _ = self.make_owner(checked_case("M02/main/return_text"))
        _, imported = self.fake_imports(instance, duplicate=True)
        with mock.patch.object(owner, "imported_unique", side_effect=imported), self.assertRaises(Exception):
            instance.import_case()

    def test_empty_import_policy_is_only_on_target(self):
        instance, _ = self.make_owner(checked_case("M02/exact_native/actions_0", target_count=0))
        calls, imported = self.fake_imports(instance)
        with mock.patch.object(owner, "imported_unique", side_effect=imported):
            instance.import_case()
        self.assertEqual(calls, ["target", "caller"])
        self.assertIsNotNone(instance.empty_policies["target"])
        self.assertIsNone(instance.empty_policies["caller"])
        self.assertEqual(instance.registry["target"]["actionCount"], 0)
        self.assertEqual(instance.registry["caller"]["actionCount"], 1)

    def sign_with(self, instance, signer_raw, *, corrupt_unsigned=False, bad_signature=False):
        calls = []
        real_read = owner.read
        def read(path, *args, **kwargs):
            return signer_raw if str(path) == "/usr/bin/shortcuts" else real_read(path, *args, **kwargs)
        def capture(label, argv, seconds):
            role = label.removeprefix("sign-original-")
            self.assertIn(role, instance.roles)
            self.assertEqual(seconds, 120)
            item = instance.workflows[role]
            self.assertEqual(argv, ["/usr/bin/shortcuts", "sign", "--mode", "anyone",
                                   "--input", str(item["unsigned"]), "--output", str(item["signed"])])
            calls.append(role)
            item["signed"].write_bytes((b"NOPE" if bad_signature else b"AEA1") + b"synthetic"*3)
            if corrupt_unsigned: item["unsigned"].write_bytes(b"changed")
            p = instance.process_folder / label; p.mkdir()
            (p / "process.original.json").write_text('{"synthetic":true}\n')
        return calls, read, capture

    def test_each_role_is_signed_once_with_original_argv_and_bound(self):
        instance, signer = self.make_owner(checked_case("M02/main/return_text"))
        calls, read, capture = self.sign_with(instance, signer)
        with mock.patch.object(owner, "read", side_effect=read), mock.patch.object(instance, "capture", side_effect=capture):
            instance.sign_case_packet()
        self.assertEqual(calls, ["target", "caller"])
        for role in instance.roles:
            p = instance.workflows[role]["unsigned"].parent / "signing-receipt.original.json"
            receipt = json.loads(p.read_bytes())
            self.assertEqual(receipt["role"], role)
            self.assertEqual(receipt["schema"], "cherri-dedicated53-role-signing/1")
            self.assertEqual(receipt["packetSHA256"], owner.sha(instance.selected["originalJSON"]))

    def test_changed_target_unsigned_stops_before_signing_caller(self):
        instance, signer = self.make_owner(checked_case("M02/main/return_text"))
        calls, read, capture = self.sign_with(instance, signer, corrupt_unsigned=True)
        with mock.patch.object(owner, "read", side_effect=read), mock.patch.object(instance, "capture", side_effect=capture), self.assertRaises(Exception):
            instance.sign_case_packet()
        self.assertEqual(calls, ["target"])

    def test_unsigned_container_cannot_be_promoted_to_signed_role(self):
        instance, signer = self.make_owner(checked_case("M02/main/return_text"))
        calls, read, capture = self.sign_with(instance, signer, bad_signature=True)
        with mock.patch.object(owner, "read", side_effect=read), mock.patch.object(instance, "capture", side_effect=capture), self.assertRaises(Exception):
            instance.sign_case_packet()
        self.assertEqual(calls, ["target"])

    def reach_request(self, instance):
        _, imported = self.fake_imports(instance)
        with mock.patch.object(owner, "imported_unique", side_effect=imported):
            instance.import_case()
        for role in instance.roles:
            phase = instance.import_contexts[role]["phaseId"]
            (instance.folder / (phase + "-new-record.original.json")).write_text('{"synthetic":true}\n')
        calls = []
        class StopBeforeNative(Exception): pass
        def capture(label, argv, seconds):
            calls.append(label)
            if label == "clipboard-reset": return None, b"", b""
            if label == "clipboard-reset-readback":
                return None, (instance.folder / ("case-" + NONCE + "-reset-request.original.txt")).read_bytes(), b""
            if label == "actual-stored-engine-launch": raise StopBeforeNative()
            raise AssertionError("UNEXPECTED_CONTROL_CAPTURE")
        with mock.patch.object(instance, "capture", side_effect=capture):
            with self.assertRaises(StopBeforeNative): instance.runtime_case()
        p = instance.folder / ("case-" + NONCE + "-engine-request.original.json")
        return json.loads(p.read_bytes()), calls

    def test_engine_request_has_separate_role_originals_and_root_alias(self):
        instance, _ = self.make_owner(checked_case("M02/main/return_text"))
        request, calls = self.reach_request(instance)
        self.assertEqual(set(request["workflowOriginals"]), {"target", "caller"})
        self.assertEqual(request["unsignedOriginal"], request["workflowOriginals"]["caller"]["unsignedOriginal"])
        self.assertEqual(request["importReceiptOriginal"], request["workflowOriginals"]["caller"]["importReceiptOriginal"])
        self.assertNotEqual(request["workflowOriginals"]["target"], request["workflowOriginals"]["caller"])
        self.assertEqual(calls.count("actual-stored-engine-launch"), 1)
        self.assertEqual(instance.summary["actualRuntimeDispatches"], 0)

    def test_fn04_receives_real_original_utf8_input_mode(self):
        instance, _ = self.make_owner(checked_case("FN04/without_functions"))
        p = instance.input_root / "runtime-input.original.utf8"
        p.write_bytes(("CHERRI-CALLER-" + NONCE).encode())
        request, _ = self.reach_request(instance)
        self.assertEqual(request["inputSeed"]["mode"], "utf8-text")
        self.assertEqual(request["inputSeed"]["original"]["sha256"], owner.sha(p.read_bytes()))
        self.assertEqual(request["context"]["rootRole"], "target")

    def test_wrong_fn04_input_stops_before_runtime_claim(self):
        instance, _ = self.make_owner(checked_case("FN04/without_functions"))
        (instance.input_root / "runtime-input.original.utf8").write_bytes(b"wrong")
        _, imported = self.fake_imports(instance)
        with mock.patch.object(owner, "imported_unique", side_effect=imported): instance.import_case()
        calls = []
        def capture(label, argv, seconds):
            calls.append(label)
            return None, (instance.folder / ("case-" + NONCE + "-reset-request.original.txt")).read_bytes(), b""
        with mock.patch.object(instance, "capture", side_effect=capture), self.assertRaises(Exception):
            instance.runtime_case()
        self.assertNotIn("actual-stored-engine-launch", calls)
        self.assertFalse((instance.folder / ("case-" + NONCE + "-runtime-claim.original.json")).exists())

    def test_failed_case_cannot_export_original_success(self):
        instance, _ = self.make_owner(checked_case("FN04/without_functions"))
        instance.summary["status"] = "FAIL"
        with self.assertRaises(Exception): instance.export_case()
        self.assertFalse((instance.root / "case-export.original.json").exists())

    def test_dedicated_launcher_preserves_exact_case_timeout(self):
        pin = {"path": "/Users/m1/selected", "bytes": 1, "sha256": "f"*64}
        value = {"schema": launcher.SCHEMA, "kind": "dedicated53", "hostId": launcher.HOST,
            "linkId": launcher.LINK, "providerTimeoutSeconds": 1240,
            "sourceCommitSha": "a"*40, "runId": "synthetic_d53", "runNonce": NONCE,
            "invocationPlanFile": pin, "outerSource": pin, "pythonExecutable": pin}
        def canonical(v): return json.dumps(v, ensure_ascii=True, allow_nan=False, sort_keys=True, separators=(",", ":"))
        self.assertEqual(launcher.selection(canonical(value)), value)
        value["providerTimeoutSeconds"] = 1200
        with self.assertRaises(Exception): launcher.selection(canonical(value))


if __name__ == "__main__":
    unittest.main()
