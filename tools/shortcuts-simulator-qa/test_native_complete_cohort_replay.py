"""Portable corruption controls for original bundle and semantic replay.

These synthetic bytes test rejection boundaries. They are not native originals
and are never passed to the acceptance gate as a successful runtime cohort.
"""
from __future__ import annotations

import copy
import hashlib
import json
from pathlib import Path
import plistlib
import tempfile
from types import SimpleNamespace
import unittest

import native_complete_cohort_observation as observation
import native_complete_cohort_replay as replay
import native_complete_cohort_semantics as semantics
import native_complete_cohorts as cohorts


def encoded(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":")).encode()


def put(root, name, value):
    raw = value if type(value) is bytes else encoded(value)
    path = root / name
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(raw)
    return {"path": name, "bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest()}


def member_map(pins):
    return {pin["path"]: {"bytes": pin["bytes"], "sha256": pin["sha256"]} for pin in pins}


class CompleteBundleOriginalControls(unittest.TestCase):
    source = {"commitSha": "1" * 40, "treeSha": "2" * 40, "sourceReceiptSHA256": "3" * 64}

    def producer_fixture(self, root, mutate=None, mode="hosted-source-tree-files"):
        stdout, stderr = b'{"Action":"pass","Package":"synthetic-control"}\n', b""
        argv = ["/qualified/go", "test", "-json", "-count=1", "-timeout=3m", "-run", "^Original$", "."]
        command = {"argv": argv, "name": "synthetic-go-original", "pid": 31001, "pgid": 31001,
                   "sid": 31001, "startedAt": "2026-11-29T00:00:00+00:00", "ownershipVerified": True}
        process = dict(command, finishedAt="2026-11-29T00:00:01+00:00", status="PASS", exitCode=0,
                       timedOut=False, cancelled=False, wholeDeadlineExceeded=False, error=None,
                       stdout={"bytes": len(stdout), "sha256": hashlib.sha256(stdout).hexdigest(), "complete": True},
                       stderr={"bytes": 0, "sha256": hashlib.sha256(stderr).hexdigest(), "complete": True},
                       cleanup={"parentReaped": True, "noLiveGroupMembers": True,
                                "after": {"state": "ABSENT", "live": False}, "errors": []})
        if mode == "hosted-source-tree-files":
            snapshot = {"source": self.source["commitSha"], "tree": self.source["treeSha"],
                        "files": {"example.go": {"sha256": "4" * 64}}}
        else:
            snapshot = {"head": self.source["commitSha"], "tree": self.source["treeSha"],
                        "trackedPhysicalInputs": {"example.go": {"sha256": "4" * 64}}}
        if mutate:
            mutate(command, process, snapshot)
        pins = {"stdout": put(root, "stdout", stdout), "stderr": put(root, "stderr", stderr),
                "command": put(root, "command.json", command), "process": put(root, "process.json", process),
                "sourceBefore": put(root, "before.json", snapshot), "sourceAfter": put(root, "after.json", snapshot)}
        acquisition = {"kind": "github-actions-original-producer/1", "repository": "owner/repo",
                       "controllerCommitSha": "a" * 40, "runId": 1, "attempt": 1,
                       "workflowPath": ".github/workflows/original.yml", "jobId": 2,
                       "artifactId": 3, "originalIntakeSHA256": "b" * 64}
        binding = {"acquisition": acquisition, "argv": argv, "commandSeconds": 180, "processSchema": "owned-source-process-4672474/1",
                   "sourceSnapshotSchema": mode, "originals": pins}
        return replay.BundleFiles(root, member_map(pins.values())), {"acquisition": acquisition, "originals": pins}, binding, stdout

    def test_real_process_schema_and_both_explicit_source_shapes(self):
        for mode in ("hosted-source-tree-files", "source-owner-tracked-physical-inputs"):
            with self.subTest(mode=mode), tempfile.TemporaryDirectory() as directory:
                root = Path(directory)
                files, pins, binding, stdout = self.producer_fixture(root, mode=mode)
                actual = replay._producer(files, pins, binding, self.source,
                                          ("go", "test", "-json", "-count=1", "-timeout=3m",
                                           "-run", "^Original$", "."))
                self.assertEqual(actual, stdout)
                self.assertEqual(len(files.consumed), 6)

    def test_failed_open_group_or_changed_stream_cannot_be_a_producer(self):
        faults = (
            lambda c, p, s: p.update(exitCode=1),
            lambda c, p, s: p.update(exitCode=False),
            lambda c, p, s: p.update(timedOut=True),
            lambda c, p, s: p.update(error="original failure"),
            lambda c, p, s: p["cleanup"].update(parentReaped=False),
            lambda c, p, s: p["cleanup"]["after"].update(state="ZOMBIE", live=True),
            lambda c, p, s: p["cleanup"].update(errors=["unreaped"]),
            lambda c, p, s: p["stdout"].update(complete=False),
            lambda c, p, s: p["stdout"].update(sha256="0" * 64),
            lambda c, p, s: c.update(ownershipVerified=False),
            lambda c, p, s: p.update(pid=31002),
            lambda c, p, s: s.update(source="5" * 40),
            lambda c, p, s: s.update(files=[]),
            lambda c, p, s: s.pop("source"),
        )
        for index, change in enumerate(faults):
            with self.subTest(fault=index), tempfile.TemporaryDirectory() as directory:
                root = Path(directory)
                files, pins, binding, _ = self.producer_fixture(root, mutate=change)
                with self.assertRaises(observation.FixtureRejected):
                    replay._producer(files, pins, binding, self.source, tuple(binding["argv"]))

    def test_manifest_has_one_explicit_self_pin_omission(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            payload = put(root, "originals/payload.bin", b"untouched original")
            identity = {"runId": "actual-mac-owner-control", "hostId": "synthetic-control-host",
                        "controllerCommitSha": "a" * 40, "ownerSourceSHA256": "b" * 64}
            acquisition = {"kind": "mac-owned-native-custody/1", "nativeIdentity": identity}
            manifest = {"acquisition": acquisition, "contentMembers": member_map([payload])}
            manifest_pin = put(root, "bundle.json", manifest)
            members = member_map([payload, manifest_pin])
            expected = {"acquisition": dict(acquisition, members=members,
                custody={"archiveBytes": 1000, "archiveSHA256": "c" * 64,
                         "custodyReceiptSHA256": "d" * 64}), "bundleManifestPath": "bundle.json"}
            replay._acquisition(manifest, expected, replay.BundleFiles(root, members))
            for mode in ("self", "missing", "extra"):
                wrong = copy.deepcopy(manifest)
                if mode == "self":
                    wrong["contentMembers"]["bundle.json"] = members["bundle.json"]
                elif mode == "missing":
                    wrong["contentMembers"].clear()
                else:
                    wrong["contentMembers"]["unacquired"] = members["originals/payload.bin"]
                wrong_pin = put(root, "bundle.json", wrong)
                wrong_members = member_map([payload, wrong_pin])
                wrong_expected = copy.deepcopy(expected)
                wrong_expected["acquisition"]["members"] = wrong_members
                with self.subTest(mode=mode), self.assertRaises(observation.FixtureRejected):
                    replay._acquisition(wrong, wrong_expected, replay.BundleFiles(root, wrong_members))

    def test_bundle_member_pin_and_path_cannot_escape_acquired_inventory(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            original = put(root, "payload", b"exact")
            files = replay.BundleFiles(root, member_map([original]))
            self.assertEqual(files.read(original), b"exact")
            for change in ({"path": "../payload"}, {"sha256": "0" * 64}, {"bytes": True},
                           {"path": "unacquired"}):
                wrong = dict(original, **change)
                with self.subTest(change=change), self.assertRaises(observation.FixtureRejected):
                    files.read(wrong)
            (root / "alias").symlink_to(root / "payload")
            alias = dict(original, path="alias")
            with self.assertRaises(observation.FixtureRejected):
                replay.BundleFiles(root, member_map([alias])).read(alias)

    def test_a_summary_cannot_replace_the_complete_cohort(self):
        for manifest in ({}, {"schema": replay.BUNDLE_SCHEMA, "PASS": True},
                         {"schema": replay.BUNDLE_SCHEMA, "formalAcceptanceGranted": True}):
            with self.subTest(manifest=manifest), tempfile.TemporaryDirectory() as directory:
                with self.assertRaises(observation.FixtureRejected):
                    cohorts.replay_complete_cohort(Path(directory), Path(directory), manifest, {})


class CompleteGraphAndSemanticControls(unittest.TestCase):
    def test_whole_graph_binding_preserves_opaque_values_and_output_edges(self):
        old = "11111111-1111-4111-8111-111111111111"
        new = "22222222-2222-4222-8222-222222222222"
        document = {"WFWorkflowActions": [
            {"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
             "WFWorkflowActionParameters": {"UUID": old, "WFTextActionText": "value"}},
            {"WFWorkflowActionIdentifier": "is.workflow.actions.setclipboard",
             "WFWorkflowActionParameters": {"WFInput": {"WFSerializationType": "WFTextTokenAttachment",
                 "Value": {"Type": "ActionOutput", "OutputUUID": old, "OutputName": "Text"}}}},
        ], "OpaqueUserDictionary": {"literalUUIDLookingText": old, "false": False, "empty": []}}
        original = plistlib.dumps(document)
        fresh = copy.deepcopy(document)
        fresh["WFWorkflowActions"][0]["WFWorkflowActionParameters"]["UUID"] = new
        fresh["WFWorkflowActions"][1]["WFWorkflowActionParameters"]["WFInput"]["Value"]["OutputUUID"] = new
        candidate = plistlib.dumps(fresh)
        binding = cohorts.complete_graph_binding(original, candidate, source=b'text("value")',
                                                old_name="original", new_name="fresh")
        self.assertEqual(binding["nativeUUIDs"], {old: new})
        faults = []
        wrong = copy.deepcopy(fresh); wrong["OpaqueUserDictionary"]["literalUUIDLookingText"] = new; faults.append(wrong)
        wrong = copy.deepcopy(fresh); wrong["OpaqueUserDictionary"]["false"] = 0; faults.append(wrong)
        wrong = copy.deepcopy(fresh); wrong["WFWorkflowActions"].pop(); faults.append(wrong)
        wrong = copy.deepcopy(fresh); wrong["WFWorkflowActions"][1]["WFWorkflowActionParameters"]["WFInput"]["Value"]["OutputUUID"] = old; faults.append(wrong)
        wrong = copy.deepcopy(fresh); wrong["OpaqueUserDictionary"]["empty"] = ""; faults.append(wrong)
        for index, wrong in enumerate(faults):
            with self.subTest(fault=index), self.assertRaises(observation.FixtureRejected):
                cohorts.complete_graph_binding(original, plistlib.dumps(wrong), source=b'text("value")',
                                               old_name="original", new_name="fresh")

    def test_typed_value_equality_never_collapses_presence_or_bool(self):
        bool_node = semantics.json_value(False)
        number_node = semantics.json_value(0)
        self.assertFalse(semantics.same_value(bool_node, number_node))
        self.assertTrue(semantics.same_value(semantics.json_value(1), semantics.json_value(1.0)))
        pairs = (([], {}), (None, []), ("", None), ([False], [0]), ({"x": []}, {"x": None}))
        for left, right in pairs:
            with self.subTest(left=left, right=right):
                self.assertFalse(semantics.same_value(semantics.json_value(left), semantics.json_value(right)))
        self.assertFalse(semantics.void(semantics.json_value([])))
        self.assertTrue(semantics.void({"kind": "ContentCollection", "value": []}))
        with self.assertRaises(observation.FixtureRejected):
            semantics.transport({"kind": "ContentCollection", "value": []})

    def test_image_channel_binds_pixels_scale_orientation_and_complete_png(self):
        import struct
        import zlib
        def chunk(kind, data):
            return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data) & 0xffffffff)
        png = (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", 1, 1, 8, 6, 0, 0, 0))
               + chunk(b"IDAT", zlib.compress(b"\0\1\2\3\xff")) + chunk(b"IEND", b""))
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            pin = put(root, "original.png", png)
            raw = {"present": True, "nativeClass": "UIImage", "kind": "UIIMAGE_CGIMAGE",
                   "pixelWidth": 1, "pixelHeight": 1, "imageScale": 2.0, "imageOrientation": 6,
                   "pngOriginal": pin}
            node = observation.native_value(raw).semantic()
            self.assertEqual(node["value"]["imageScale"], 2.0)
            self.assertEqual(node["value"]["imageOrientation"], 6)
            observed = {"frames": {"root": {"input": node, "output": node,
                         "actionOutputsAtFinish": {"kind": "Absent", "value": None}}}, "actions": []}
            replay._image_originals(replay.BundleFiles(root, member_map([pin])), observed)
            for name, bad_value in (("imageScale", 0), ("imageScale", False),
                                    ("imageOrientation", True), ("imageOrientation", 8),
                                    ("pixelWidth", False)):
                bad = copy.deepcopy(raw); bad[name] = bad_value
                with self.subTest(field=name, value=bad_value), self.assertRaises(observation.FixtureRejected):
                    observation.native_value(bad)
            for name, changed in (("truncated", png[:-12]), ("corrupted", png[:-9] + b"\xff" + png[-8:])):
                bad_pin = put(root, name + ".png", changed)
                bad_node = copy.deepcopy(node); bad_node["value"]["pngOriginal"] = bad_pin
                bad_observed = {"frames": {"root": {"input": bad_node, "output": bad_node,
                    "actionOutputsAtFinish": {"kind": "Absent", "value": None}}}, "actions": []}
                with self.subTest(original=name), self.assertRaises(observation.FixtureRejected):
                    replay._image_originals(replay.BundleFiles(root, member_map([bad_pin])), bad_observed)

    def short_circuit(self, fault=None):
        names = ["AND_TF", "AND_TT", "OR_FF", "OR_FT", "MIX_A", "MIX_B", "MIX_C",
                 "MIX_D", "MIX_E", "MIX_F", "NEED_H", "NEED_J"]
        expected = "P15_RP18_LOCAL_OK:calls=12:order=" + "".join("|" + name for name in names)
        export = SimpleNamespace(group="flow", requirement="RP18", case_id="full-original-scenario", key="RP18/full-original-scenario",
                                 record={"expectedText": expected})
        actions, events = [], []
        prefix = ""
        for index, name in enumerate(names):
            prefix += "|" + name
            actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                            "WFWorkflowActionParameters": {"WFTextActionText": {
                                "WFSerializationType": "WFTextTokenString", "Value": {"string": "\ufffc|" + name}}}})
            events.append({"identifier": "is.workflow.actions.gettext", "index": index, "frameId": "root",
                           "output": semantics.json_value(prefix)})
        observed = {"rootFrameId": "root", "frames": {"root": {"parentFrameId": None}},
                    "actions": events, "finalOutput": semantics.json_value(expected)}
        if fault:
            fault(actions, observed)
        return export, actions, observed

    def test_original_short_circuit_actual_effect_order_not_only_final_text(self):
        export, actions, observed = self.short_circuit()
        result = semantics.validate_semantics(export, {"variantId": "original"}, observed, actions, {})
        self.assertFalse(result["formalAcceptanceGranted"])
        faults = (
            lambda a, o: o["actions"].pop(),
            lambda a, o: o["actions"].reverse(),
            lambda a, o: o["actions"][2].update(output=semantics.json_value("invented final prefix")),
            lambda a, o: a[0]["WFWorkflowActionParameters"]["WFTextActionText"]["Value"].update(string="\ufffc|SKIP_G"),
            lambda a, o: o["frames"].update(borrowed={"parentFrameId": "root"}),
        )
        for index, change in enumerate(faults):
            export, actions, observed = self.short_circuit(change)
            with self.subTest(fault=index), self.assertRaises(observation.FixtureRejected):
                semantics.validate_semantics(export, {}, observed, actions, {})

    def test_channels_are_derived_from_original_cases(self):
        provider = SimpleNamespace(group="rp12", requirement="RP12",
            record={"originalCase": {"prerequisitePartition": "provider"}})
        image = SimpleNamespace(group="rp12", requirement="RP12",
            record={"originalCase": {"prerequisitePartition": "image"}})
        self.assertIn("actual_original_provider", cohorts.required_channels(provider, "ios-imported-workflow-engine/1"))
        self.assertNotIn("actual_callback", cohorts.required_channels(provider, "ios-imported-workflow-engine/1"))
        self.assertIn("original_image_input_and_effect", cohorts.required_channels(image, "ios-shortcuts-x-callback/1"))
        self.assertIn("actual_callback", cohorts.required_channels(image, "ios-shortcuts-x-callback/1"))
        with self.assertRaises(observation.FixtureRejected):
            cohorts.required_channels(provider, "macos-transient-helper/1")


# Complete original public action/point contracts retained from the acquired
# failed 443 stream a1ade3ed21adc7b3927f88f0b34e5026d175bfa05c7a727aa8ac9ed0cdbb812a.
# Their two export leaves passed; the enclosing failed suite stays failed.
# The observations below are deliberately synthetic and grant no native credit.
_CAPTURE_ORIGINALS = json.loads("{\"BRG10\":{\"requirement\":\"BRG10\",\"caseId\":\"joined_capture_order\",\"actionPoints\":{\"clipboard_capture\":{\"identifier\":\"is.workflow.actions.getclipboard\",\"index\":7,\"parametersPresent\":true,\"uuid\":\"ED0FB091-4328-4818-BC8D-77820CF0479B\",\"uuidPresent\":true},\"effect_A\":{\"identifier\":\"is.workflow.actions.gettext\",\"index\":11,\"parametersPresent\":true,\"uuid\":\"C359D496-BB0E-4201-8F31-4931BE749BCA\",\"uuidPresent\":true},\"effect_B\":{\"identifier\":\"is.workflow.actions.gettext\",\"index\":10,\"parametersPresent\":true,\"uuid\":\"CDE3589B-A041-4557-8FDD-EFB0B7606104\",\"uuidPresent\":true},\"named_call\":{\"identifier\":\"com.example.c01.order\",\"index\":12,\"parametersPresent\":true,\"uuid\":\"\",\"uuidPresent\":false},\"observation\":{\"identifier\":\"is.workflow.actions.gettext\",\"index\":13,\"parametersPresent\":true,\"uuid\":\"8EB2813E-37FB-43F3-AB3D-06F3C7342783\",\"uuidPresent\":true},\"variable_capture\":{\"identifier\":\"is.workflow.actions.getvariable\",\"index\":2,\"parametersPresent\":true,\"uuid\":\"2AD20506-D6B7-4E59-9F5E-578404D91359\",\"uuidPresent\":true}},\"expected\":{\"capturedClipboard\":\"clip_initial\",\"capturedNumber\":1,\"expectedClipboard\":\"CHERRI_BINDING_CAPTURE_OK\\nNUM_CAPTURED=1\\nNUM_AGAIN=1\\nCLIP_CAPTURED=clip_initial\\nCLIP_AGAIN=clip_initial\",\"namedArgumentOrder\":[\"P15_C01_B\",\"P15_C01_A\"],\"namedBindings\":{\"A\":\"P15_C01_A\",\"B\":\"P15_C01_B\"},\"resultType\":\"Void\"},\"originalExportSHA256\":\"4e45f566318e692f971e4148123cb9ce20b9ece1ae37e5726e722a1716091804\",\"unsignedBase64\":\"PD94bWwgdmVyc2lvbj0iMS4wIiBlbmNvZGluZz0iVVRGLTgiPz4KPCFET0NUWVBFIHBsaXN0IFBVQkxJQyAiLS8vQXBwbGUvL0RURCBQTElTVCAxLjAvL0VOIiAiaHR0cDovL3d3dy5hcHBsZS5jb20vRFREcy9Qcm9wZXJ0eUxpc3QtMS4wLmR0ZCI+CjxwbGlzdCB2ZXJzaW9uPSIxLjAiPgoJPGRpY3Q+CgkJPGtleT5XRldvcmtmbG93QWN0aW9uczwva2V5PgoJCTxhcnJheT4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMubnVtYmVyPC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PkN1c3RvbU91dHB1dE5hbWU8L2tleT4KCQkJCQk8c3RyaW5nPk51bWJlcjwvc3RyaW5nPgoJCQkJCTxrZXk+VVVJRDwva2V5PgoJCQkJCTxzdHJpbmc+MjBGOUQ4OUUtRkFFMS00QTMxLUI1MTYtQjQ4NURBQkQ1NzEyPC9zdHJpbmc+CgkJCQkJPGtleT5XRk51bWJlckFjdGlvbk51bWJlcjwva2V5PgoJCQkJCTxpbnRlZ2VyPjE8L2ludGVnZXI+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuc2V0dmFyaWFibGU8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+V0ZJbnB1dDwva2V5PgoJCQkJCTxkaWN0PgoJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5PdXRwdXROYW1lPC9rZXk+CgkJCQkJCQk8c3RyaW5nPk51bWJlcjwvc3RyaW5nPgoJCQkJCQkJPGtleT5PdXRwdXRVVUlEPC9rZXk+CgkJCQkJCQk8c3RyaW5nPjIwRjlEODlFLUZBRTEtNEEzMS1CNTE2LUI0ODVEQUJENTcxMjwvc3RyaW5nPgoJCQkJCQkJPGtleT5UeXBlPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkFjdGlvbk91dHB1dDwvc3RyaW5nPgoJCQkJCQk8L2RpY3Q+CgkJCQkJCTxrZXk+V0ZTZXJpYWxpemF0aW9uVHlwZTwva2V5PgoJCQkJCQk8c3RyaW5nPldGVGV4dFRva2VuQXR0YWNobWVudDwvc3RyaW5nPgoJCQkJCTwvZGljdD4KCQkJCQk8a2V5PldGVmFyaWFibGVOYW1lPC9rZXk+CgkJCQkJPHN0cmluZz5udW1DYXB0dXJlU3JjPC9zdHJpbmc+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuZ2V0dmFyaWFibGU8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+Q3VzdG9tT3V0cHV0TmFtZTwva2V5PgoJCQkJCTxzdHJpbmc+bnVtQ2FwdHVyZWQ8L3N0cmluZz4KCQkJCQk8a2V5PlVVSUQ8L2tleT4KCQkJCQk8c3RyaW5nPjJBRDIwNTA2LUQ2QjctNEU1OS05RjVFLTU3ODQwNEQ5MTM1OTwvc3RyaW5nPgoJCQkJCTxrZXk+V0ZWYXJpYWJsZTwva2V5PgoJCQkJCTxkaWN0PgoJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5UeXBlPC9rZXk+CgkJCQkJCQk8c3RyaW5nPlZhcmlhYmxlPC9zdHJpbmc+CgkJCQkJCQk8a2V5PlZhcmlhYmxlTmFtZTwva2V5PgoJCQkJCQkJPHN0cmluZz5udW1DYXB0dXJlU3JjPC9zdHJpbmc+CgkJCQkJCTwvZGljdD4KCQkJCQkJPGtleT5XRlNlcmlhbGl6YXRpb25UeXBlPC9rZXk+CgkJCQkJCTxzdHJpbmc+V0ZUZXh0VG9rZW5BdHRhY2htZW50PC9zdHJpbmc+CgkJCQkJPC9kaWN0PgoJCQkJPC9kaWN0PgoJCQk8L2RpY3Q+CgkJCTxkaWN0PgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uSWRlbnRpZmllcjwva2V5PgoJCQkJPHN0cmluZz5pcy53b3JrZmxvdy5hY3Rpb25zLm51bWJlcjwvc3RyaW5nPgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uUGFyYW1ldGVyczwva2V5PgoJCQkJPGRpY3Q+CgkJCQkJPGtleT5DdXN0b21PdXRwdXROYW1lPC9rZXk+CgkJCQkJPHN0cmluZz5OdW1iZXIxPC9zdHJpbmc+CgkJCQkJPGtleT5VVUlEPC9rZXk+CgkJCQkJPHN0cmluZz5FODIxRkE1RC04REEwLTQ4QTAtODk4OC1BQkFFMTkwMzlGOUQ8L3N0cmluZz4KCQkJCQk8a2V5PldGTnVtYmVyQWN0aW9uTnVtYmVyPC9rZXk+CgkJCQkJPGludGVnZXI+MjwvaW50ZWdlcj4KCQkJCTwvZGljdD4KCQkJPC9kaWN0PgoJCQk8ZGljdD4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvbklkZW50aWZpZXI8L2tleT4KCQkJCTxzdHJpbmc+aXMud29ya2Zsb3cuYWN0aW9ucy5zZXR2YXJpYWJsZTwvc3RyaW5nPgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uUGFyYW1ldGVyczwva2V5PgoJCQkJPGRpY3Q+CgkJCQkJPGtleT5XRklucHV0PC9rZXk+CgkJCQkJPGRpY3Q+CgkJCQkJCTxrZXk+VmFsdWU8L2tleT4KCQkJCQkJPGRpY3Q+CgkJCQkJCQk8a2V5Pk91dHB1dE5hbWU8L2tleT4KCQkJCQkJCTxzdHJpbmc+TnVtYmVyMTwvc3RyaW5nPgoJCQkJCQkJPGtleT5PdXRwdXRVVUlEPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkU4MjFGQTVELThEQTAtNDhBMC04OTg4LUFCQUUxOTAzOUY5RDwvc3RyaW5nPgoJCQkJCQkJPGtleT5UeXBlPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkFjdGlvbk91dHB1dDwvc3RyaW5nPgoJCQkJCQk8L2RpY3Q+CgkJCQkJCTxrZXk+V0ZTZXJpYWxpemF0aW9uVHlwZTwva2V5PgoJCQkJCQk8c3RyaW5nPldGVGV4dFRva2VuQXR0YWNobWVudDwvc3RyaW5nPgoJCQkJCTwvZGljdD4KCQkJCQk8a2V5PldGVmFyaWFibGVOYW1lPC9rZXk+CgkJCQkJPHN0cmluZz5udW1DYXB0dXJlU3JjPC9zdHJpbmc+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuZ2V0dGV4dDwvc3RyaW5nPgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uUGFyYW1ldGVyczwva2V5PgoJCQkJPGRpY3Q+CgkJCQkJPGtleT5DdXN0b21PdXRwdXROYW1lPC9rZXk+CgkJCQkJPHN0cmluZz5UZXh0PC9zdHJpbmc+CgkJCQkJPGtleT5VVUlEPC9rZXk+CgkJCQkJPHN0cmluZz4yMEQxMzFCNy0wN0Y4LTQ1QjQtOTQ2Ny1FODAzNkYxRDI2MkQ8L3N0cmluZz4KCQkJCQk8a2V5PldGVGV4dEFjdGlvblRleHQ8L2tleT4KCQkJCQk8c3RyaW5nPmNsaXBfaW5pdGlhbDwvc3RyaW5nPgoJCQkJPC9kaWN0PgoJCQk8L2RpY3Q+CgkJCTxkaWN0PgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uSWRlbnRpZmllcjwva2V5PgoJCQkJPHN0cmluZz5pcy53b3JrZmxvdy5hY3Rpb25zLnNldGNsaXBib2FyZDwvc3RyaW5nPgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uUGFyYW1ldGVyczwva2V5PgoJCQkJPGRpY3Q+CgkJCQkJPGtleT5VVUlEPC9rZXk+CgkJCQkJPHN0cmluZz5BMEVGQkQ5Ri1BNjVBLTQxNTQtQkRDMi02QjgyQjA1RDY5OTU8L3N0cmluZz4KCQkJCQk8a2V5PldGSW5wdXQ8L2tleT4KCQkJCQk8ZGljdD4KCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQk8ZGljdD4KCQkJCQkJCTxrZXk+T3V0cHV0TmFtZTwva2V5PgoJCQkJCQkJPHN0cmluZz5UZXh0PC9zdHJpbmc+CgkJCQkJCQk8a2V5Pk91dHB1dFVVSUQ8L2tleT4KCQkJCQkJCTxzdHJpbmc+MjBEMTMxQjctMDdGOC00NUI0LTk0NjctRTgwMzZGMUQyNjJEPC9zdHJpbmc+CgkJCQkJCQk8a2V5PlR5cGU8L2tleT4KCQkJCQkJCTxzdHJpbmc+QWN0aW9uT3V0cHV0PC9zdHJpbmc+CgkJCQkJCTwvZGljdD4KCQkJCQkJPGtleT5XRlNlcmlhbGl6YXRpb25UeXBlPC9rZXk+CgkJCQkJCTxzdHJpbmc+V0ZUZXh0VG9rZW5BdHRhY2htZW50PC9zdHJpbmc+CgkJCQkJPC9kaWN0PgoJCQkJPC9kaWN0PgoJCQk8L2RpY3Q+CgkJCTxkaWN0PgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uSWRlbnRpZmllcjwva2V5PgoJCQkJPHN0cmluZz5pcy53b3JrZmxvdy5hY3Rpb25zLmdldGNsaXBib2FyZDwvc3RyaW5nPgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uUGFyYW1ldGVyczwva2V5PgoJCQkJPGRpY3Q+CgkJCQkJPGtleT5DdXN0b21PdXRwdXROYW1lPC9rZXk+CgkJCQkJPHN0cmluZz5jbGlwQWxpYXM8L3N0cmluZz4KCQkJCQk8a2V5PlVVSUQ8L2tleT4KCQkJCQk8c3RyaW5nPkVEMEZCMDkxLTQzMjgtNDgxOC1CQzhELTc3ODIwQ0YwNDc5Qjwvc3RyaW5nPgoJCQkJPC9kaWN0PgoJCQk8L2RpY3Q+CgkJCTxkaWN0PgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uSWRlbnRpZmllcjwva2V5PgoJCQkJPHN0cmluZz5pcy53b3JrZmxvdy5hY3Rpb25zLmdldHRleHQ8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+Q3VzdG9tT3V0cHV0TmFtZTwva2V5PgoJCQkJCTxzdHJpbmc+VGV4dDwvc3RyaW5nPgoJCQkJCTxrZXk+VVVJRDwva2V5PgoJCQkJCTxzdHJpbmc+QkQ1MTgyQkMtQUJCMy00RDA4LTgyMkQtMUM3QjdCRUJEOERGPC9zdHJpbmc+CgkJCQkJPGtleT5XRlRleHRBY3Rpb25UZXh0PC9rZXk+CgkJCQkJPHN0cmluZz5jbGlwX292ZXJ3cml0dGVuPC9zdHJpbmc+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuc2V0Y2xpcGJvYXJkPC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PlVVSUQ8L2tleT4KCQkJCQk8c3RyaW5nPjJDRjg2N0JGLTY3QTMtNDg0RC1CMjAwLTYwNzIxQThDRTY4MTwvc3RyaW5nPgoJCQkJCTxrZXk+V0ZJbnB1dDwva2V5PgoJCQkJCTxkaWN0PgoJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5PdXRwdXROYW1lPC9rZXk+CgkJCQkJCQk8c3RyaW5nPlRleHQ8L3N0cmluZz4KCQkJCQkJCTxrZXk+T3V0cHV0VVVJRDwva2V5PgoJCQkJCQkJPHN0cmluZz5CRDUxODJCQy1BQkIzLTREMDgtODIyRC0xQzdCN0JFQkQ4REY8L3N0cmluZz4KCQkJCQkJCTxrZXk+VHlwZTwva2V5PgoJCQkJCQkJPHN0cmluZz5BY3Rpb25PdXRwdXQ8L3N0cmluZz4KCQkJCQkJPC9kaWN0PgoJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJPHN0cmluZz5XRlRleHRUb2tlbkF0dGFjaG1lbnQ8L3N0cmluZz4KCQkJCQk8L2RpY3Q+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuZ2V0dGV4dDwvc3RyaW5nPgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uUGFyYW1ldGVyczwva2V5PgoJCQkJPGRpY3Q+CgkJCQkJPGtleT5VVUlEPC9rZXk+CgkJCQkJPHN0cmluZz5DREUzNTg5Qi1BMDQxLTQ1NTctOEZERC1FRkIwQjc2MDYxMDQ8L3N0cmluZz4KCQkJCQk8a2V5PldGVGV4dEFjdGlvblRleHQ8L2tleT4KCQkJCQk8c3RyaW5nPlAxNV9DMDFfQjwvc3RyaW5nPgoJCQkJPC9kaWN0PgoJCQk8L2RpY3Q+CgkJCTxkaWN0PgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uSWRlbnRpZmllcjwva2V5PgoJCQkJPHN0cmluZz5pcy53b3JrZmxvdy5hY3Rpb25zLmdldHRleHQ8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+VVVJRDwva2V5PgoJCQkJCTxzdHJpbmc+QzM1OUQ0OTYtQkIwRS00MjAxLThGMzEtNDkzMUJFNzQ5QkNBPC9zdHJpbmc+CgkJCQkJPGtleT5XRlRleHRBY3Rpb25UZXh0PC9rZXk+CgkJCQkJPHN0cmluZz5QMTVfQzAxX0E8L3N0cmluZz4KCQkJCTwvZGljdD4KCQkJPC9kaWN0PgoJCQk8ZGljdD4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvbklkZW50aWZpZXI8L2tleT4KCQkJCTxzdHJpbmc+Y29tLmV4YW1wbGUuYzAxLm9yZGVyPC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PkE8L2tleT4KCQkJCQk8ZGljdD4KCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQk8ZGljdD4KCQkJCQkJCTxrZXk+T3V0cHV0TmFtZTwva2V5PgoJCQkJCQkJPHN0cmluZz5UZXh0PC9zdHJpbmc+CgkJCQkJCQk8a2V5Pk91dHB1dFVVSUQ8L2tleT4KCQkJCQkJCTxzdHJpbmc+QzM1OUQ0OTYtQkIwRS00MjAxLThGMzEtNDkzMUJFNzQ5QkNBPC9zdHJpbmc+CgkJCQkJCQk8a2V5PlR5cGU8L2tleT4KCQkJCQkJCTxzdHJpbmc+QWN0aW9uT3V0cHV0PC9zdHJpbmc+CgkJCQkJCTwvZGljdD4KCQkJCQkJPGtleT5XRlNlcmlhbGl6YXRpb25UeXBlPC9rZXk+CgkJCQkJCTxzdHJpbmc+V0ZUZXh0VG9rZW5BdHRhY2htZW50PC9zdHJpbmc+CgkJCQkJPC9kaWN0PgoJCQkJCTxrZXk+Qjwva2V5PgoJCQkJCTxkaWN0PgoJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5PdXRwdXROYW1lPC9rZXk+CgkJCQkJCQk8c3RyaW5nPlRleHQ8L3N0cmluZz4KCQkJCQkJCTxrZXk+T3V0cHV0VVVJRDwva2V5PgoJCQkJCQkJPHN0cmluZz5DREUzNTg5Qi1BMDQxLTQ1NTctOEZERC1FRkIwQjc2MDYxMDQ8L3N0cmluZz4KCQkJCQkJCTxrZXk+VHlwZTwva2V5PgoJCQkJCQkJPHN0cmluZz5BY3Rpb25PdXRwdXQ8L3N0cmluZz4KCQkJCQkJPC9kaWN0PgoJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJPHN0cmluZz5XRlRleHRUb2tlbkF0dGFjaG1lbnQ8L3N0cmluZz4KCQkJCQk8L2RpY3Q+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuZ2V0dGV4dDwvc3RyaW5nPgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uUGFyYW1ldGVyczwva2V5PgoJCQkJPGRpY3Q+CgkJCQkJPGtleT5DdXN0b21PdXRwdXROYW1lPC9rZXk+CgkJCQkJPHN0cmluZz5yZXN1bHQ8L3N0cmluZz4KCQkJCQk8a2V5PlVVSUQ8L2tleT4KCQkJCQk8c3RyaW5nPjhFQjI4MTNFLTM3RkItNDNGMy1BQjNELTA2RjNDNzM0Mjc4Mzwvc3RyaW5nPgoJCQkJCTxrZXk+V0ZUZXh0QWN0aW9uVGV4dDwva2V5PgoJCQkJCTxkaWN0PgoJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5hdHRhY2htZW50c0J5UmFuZ2U8L2tleT4KCQkJCQkJCTxkaWN0PgoJCQkJCQkJCTxrZXk+ezM5LCAxfTwva2V5PgoJCQkJCQkJCTxkaWN0PgoJCQkJCQkJCQk8a2V5Pk91dHB1dE5hbWU8L2tleT4KCQkJCQkJCQkJPHN0cmluZz5udW1DYXB0dXJlZDwvc3RyaW5nPgoJCQkJCQkJCQk8a2V5Pk91dHB1dFVVSUQ8L2tleT4KCQkJCQkJCQkJPHN0cmluZz4yQUQyMDUwNi1ENkI3LTRFNTktOUY1RS01Nzg0MDREOTEzNTk8L3N0cmluZz4KCQkJCQkJCQkJPGtleT5UeXBlPC9rZXk+CgkJCQkJCQkJCTxzdHJpbmc+QWN0aW9uT3V0cHV0PC9zdHJpbmc+CgkJCQkJCQkJPC9kaWN0PgoJCQkJCQkJCTxrZXk+ezUxLCAxfTwva2V5PgoJCQkJCQkJCTxkaWN0PgoJCQkJCQkJCQk8a2V5Pk91dHB1dE5hbWU8L2tleT4KCQkJCQkJCQkJPHN0cmluZz5udW1DYXB0dXJlZDwvc3RyaW5nPgoJCQkJCQkJCQk8a2V5Pk91dHB1dFVVSUQ8L2tleT4KCQkJCQkJCQkJPHN0cmluZz4yQUQyMDUwNi1ENkI3LTRFNTktOUY1RS01Nzg0MDREOTEzNTk8L3N0cmluZz4KCQkJCQkJCQkJPGtleT5UeXBlPC9rZXk+CgkJCQkJCQkJCTxzdHJpbmc+QWN0aW9uT3V0cHV0PC9zdHJpbmc+CgkJCQkJCQkJPC9kaWN0PgoJCQkJCQkJCTxrZXk+ezY3LCAxfTwva2V5PgoJCQkJCQkJCTxkaWN0PgoJCQkJCQkJCQk8a2V5Pk91dHB1dE5hbWU8L2tleT4KCQkJCQkJCQkJPHN0cmluZz5jbGlwQ2FwdHVyZWQ8L3N0cmluZz4KCQkJCQkJCQkJPGtleT5PdXRwdXRVVUlEPC9rZXk+CgkJCQkJCQkJCTxzdHJpbmc+RUQwRkIwOTEtNDMyOC00ODE4LUJDOEQtNzc4MjBDRjA0NzlCPC9zdHJpbmc+CgkJCQkJCQkJCTxrZXk+VHlwZTwva2V5PgoJCQkJCQkJCQk8c3RyaW5nPkFjdGlvbk91dHB1dDwvc3RyaW5nPgoJCQkJCQkJCTwvZGljdD4KCQkJCQkJCQk8a2V5Pns4MCwgMX08L2tleT4KCQkJCQkJCQk8ZGljdD4KCQkJCQkJCQkJPGtleT5PdXRwdXROYW1lPC9rZXk+CgkJCQkJCQkJCTxzdHJpbmc+Y2xpcEFsaWFzPC9zdHJpbmc+CgkJCQkJCQkJCTxrZXk+T3V0cHV0VVVJRDwva2V5PgoJCQkJCQkJCQk8c3RyaW5nPkVEMEZCMDkxLTQzMjgtNDgxOC1CQzhELTc3ODIwQ0YwNDc5Qjwvc3RyaW5nPgoJCQkJCQkJCQk8a2V5PlR5cGU8L2tleT4KCQkJCQkJCQkJPHN0cmluZz5BY3Rpb25PdXRwdXQ8L3N0cmluZz4KCQkJCQkJCQk8L2RpY3Q+CgkJCQkJCQk8L2RpY3Q+CgkJCQkJCQk8a2V5PnN0cmluZzwva2V5PgoJCQkJCQkJPHN0cmluZz5DSEVSUklfQklORElOR19DQVBUVVJFX09LJiN4QTtOVU1fQ0FQVFVSRUQ977+8JiN4QTtOVU1fQUdBSU4977+8JiN4QTtDTElQX0NBUFRVUkVEPe+/vCYjeEE7Q0xJUF9BR0FJTj3vv7w8L3N0cmluZz4KCQkJCQkJPC9kaWN0PgoJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJPHN0cmluZz5XRlRleHRUb2tlblN0cmluZzwvc3RyaW5nPgoJCQkJCTwvZGljdD4KCQkJCTwvZGljdD4KCQkJPC9kaWN0PgoJCQk8ZGljdD4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvbklkZW50aWZpZXI8L2tleT4KCQkJCTxzdHJpbmc+aXMud29ya2Zsb3cuYWN0aW9ucy5zZXRjbGlwYm9hcmQ8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+VVVJRDwva2V5PgoJCQkJCTxzdHJpbmc+MjEzQjBBMTQtOTI3MS00NTYyLTg5RTktNTE3NUEwQkM5OTcyPC9zdHJpbmc+CgkJCQkJPGtleT5XRklucHV0PC9rZXk+CgkJCQkJPGRpY3Q+CgkJCQkJCTxrZXk+VmFsdWU8L2tleT4KCQkJCQkJPGRpY3Q+CgkJCQkJCQk8a2V5Pk91dHB1dE5hbWU8L2tleT4KCQkJCQkJCTxzdHJpbmc+cmVzdWx0PC9zdHJpbmc+CgkJCQkJCQk8a2V5Pk91dHB1dFVVSUQ8L2tleT4KCQkJCQkJCTxzdHJpbmc+OEVCMjgxM0UtMzdGQi00M0YzLUFCM0QtMDZGM0M3MzQyNzgzPC9zdHJpbmc+CgkJCQkJCQk8a2V5PlR5cGU8L2tleT4KCQkJCQkJCTxzdHJpbmc+QWN0aW9uT3V0cHV0PC9zdHJpbmc+CgkJCQkJCTwvZGljdD4KCQkJCQkJPGtleT5XRlNlcmlhbGl6YXRpb25UeXBlPC9rZXk+CgkJCQkJCTxzdHJpbmc+V0ZUZXh0VG9rZW5BdHRhY2htZW50PC9zdHJpbmc+CgkJCQkJPC9kaWN0PgoJCQkJPC9kaWN0PgoJCQk8L2RpY3Q+CgkJCTxkaWN0PgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uSWRlbnRpZmllcjwva2V5PgoJCQkJPHN0cmluZz5pcy53b3JrZmxvdy5hY3Rpb25zLm5vdGhpbmc8L3N0cmluZz4KCQkJPC9kaWN0PgoJCTwvYXJyYXk+CgkJPGtleT5XRldvcmtmbG93Q2xpZW50VmVyc2lvbjwva2V5PgoJCTxzdHJpbmc+NTAzNy4wLjE3PC9zdHJpbmc+CgkJPGtleT5XRldvcmtmbG93SGFzT3V0cHV0RmFsbGJhY2s8L2tleT4KCQk8ZmFsc2UvPgoJCTxrZXk+V0ZXb3JrZmxvd0hhc1Nob3J0Y3V0SW5wdXRWYXJpYWJsZXM8L2tleT4KCQk8ZmFsc2UvPgoJCTxrZXk+V0ZXb3JrZmxvd0ljb248L2tleT4KCQk8ZGljdD4KCQkJPGtleT5XRldvcmtmbG93SWNvbkdseXBoTnVtYmVyPC9rZXk+CgkJCTxpbnRlZ2VyPjYxNDQwPC9pbnRlZ2VyPgoJCQk8a2V5PldGV29ya2Zsb3dJY29uU3RhcnRDb2xvcjwva2V5PgoJCQk8aW50ZWdlcj4zMDMxNjA3ODA3PC9pbnRlZ2VyPgoJCTwvZGljdD4KCQk8a2V5PldGV29ya2Zsb3dJbXBvcnRRdWVzdGlvbnM8L2tleT4KCQk8YXJyYXk+CgkJPC9hcnJheT4KCQk8a2V5PldGV29ya2Zsb3dJbnB1dENvbnRlbnRJdGVtQ2xhc3Nlczwva2V5PgoJCTxhcnJheT4KCQkJPHN0cmluZz5XRkFWQXNzZXRDb250ZW50SXRlbTwvc3RyaW5nPgoJCQk8c3RyaW5nPldGQXBwQ29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRkFwcFN0b3JlQXBwQ29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRkFydGljbGVDb250ZW50SXRlbTwvc3RyaW5nPgoJCQk8c3RyaW5nPldGQm9vbGVhbkNvbnRlbnRJdGVtPC9zdHJpbmc+CgkJCTxzdHJpbmc+V0ZDb250YWN0Q29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRkNvbnRlbnRJdGVtPC9zdHJpbmc+CgkJCTxzdHJpbmc+V0ZEQ01hcHNMaW5rQ29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRkRhdGVDb250ZW50SXRlbTwvc3RyaW5nPgoJCQk8c3RyaW5nPldGRGljdGlvbmFyeUNvbnRlbnRJdGVtPC9zdHJpbmc+CgkJCTxzdHJpbmc+V0ZFbWFpbEFkZHJlc3NDb250ZW50SXRlbTwvc3RyaW5nPgoJCQk8c3RyaW5nPldGRm9sZGVyQ29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRkdlbmVyaWNGaWxlQ29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRkltYWdlQ29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRkxvY2F0aW9uQ29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRk51bWJlckNvbnRlbnRJdGVtPC9zdHJpbmc+CgkJCTxzdHJpbmc+V0ZQREZDb250ZW50SXRlbTwvc3RyaW5nPgoJCQk8c3RyaW5nPldGUGhvbmVOdW1iZXJDb250ZW50SXRlbTwvc3RyaW5nPgoJCQk8c3RyaW5nPldGUmljaFRleHRDb250ZW50SXRlbTwvc3RyaW5nPgoJCQk8c3RyaW5nPldGU2FmYXJpV2ViUGFnZUNvbnRlbnRJdGVtPC9zdHJpbmc+CgkJCTxzdHJpbmc+V0ZTdHJpbmdDb250ZW50SXRlbTwvc3RyaW5nPgoJCQk8c3RyaW5nPldGVVJMQ29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRmlUdW5lc1Byb2R1Y3RDb250ZW50SXRlbTwvc3RyaW5nPgoJCTwvYXJyYXk+CgkJPGtleT5XRldvcmtmbG93TWluaW11bUNsaWVudFZlcnNpb248L2tleT4KCQk8aW50ZWdlcj45MDA8L2ludGVnZXI+CgkJPGtleT5XRldvcmtmbG93TWluaW11bUNsaWVudFZlcnNpb25TdHJpbmc8L2tleT4KCQk8c3RyaW5nPjkwMDwvc3RyaW5nPgoJCTxrZXk+V0ZXb3JrZmxvd1R5cGVzPC9rZXk+CgkJPGFycmF5PgoJCQk8c3RyaW5nPldhdGNoPC9zdHJpbmc+CgkJCTxzdHJpbmc+V0ZXb3JrZmxvd1R5cGVTaG93SW5TZWFyY2g8L3N0cmluZz4KCQk8L2FycmF5PgoJPC9kaWN0Pgo8L3BsaXN0Pg==\",\"unsignedBytes\":11245,\"unsignedSha256\":\"ff195a7700adc14d956a86a3e8bdfc18ce202740b74fe09e776b51133d655d3d\"},\"RP14\":{\"requirement\":\"RP14\",\"caseId\":\"full-original-scenario\",\"actionPoints\":{\"capture_bool\":{\"identifier\":\"is.workflow.actions.getvariable\",\"index\":7,\"parametersPresent\":true,\"uuid\":\"C3EDCF61-DAA5-43FB-AC40-9659F1915B65\",\"uuidPresent\":true},\"capture_clipboard\":{\"identifier\":\"is.workflow.actions.getclipboard\",\"index\":28,\"parametersPresent\":true,\"uuid\":\"DE2CD4CE-643E-4F62-8335-6D577970793C\",\"uuidPresent\":true},\"capture_list\":{\"identifier\":\"is.workflow.actions.getvariable\",\"index\":18,\"parametersPresent\":true,\"uuid\":\"B7CE2394-5E04-4AFC-8236-3B19AB94C8F9\",\"uuidPresent\":true},\"capture_map\":{\"identifier\":\"is.workflow.actions.getvariable\",\"index\":23,\"parametersPresent\":true,\"uuid\":\"BE7FFE38-68ED-45DD-A09B-1A47538A2375\",\"uuidPresent\":true},\"capture_number\":{\"identifier\":\"is.workflow.actions.getvariable\",\"index\":2,\"parametersPresent\":true,\"uuid\":\"CE8634E7-44E7-4F92-9858-25F2CD837138\",\"uuidPresent\":true},\"capture_text\":{\"identifier\":\"is.workflow.actions.getvariable\",\"index\":12,\"parametersPresent\":true,\"uuid\":\"84B26BA8-D732-4AEC-8DF1-DF8D53F40B9E\",\"uuidPresent\":true},\"consumer\":{\"identifier\":\"com.example.p15.typed-capture\",\"index\":31,\"parametersPresent\":true,\"uuid\":\"\",\"uuidPresent\":false},\"void_boundary\":{\"identifier\":\"is.workflow.actions.nothing\",\"index\":32,\"parametersPresent\":false,\"uuid\":\"\",\"uuidPresent\":false}},\"expected\":{\"capturedValues\":{\"bool\":{\"type\":\"Bool\",\"value\":false},\"clipboard\":{\"type\":\"AnyContent\",\"value\":\"rp14_clip_before\"},\"list\":{\"type\":\"List<AnyContent>\",\"value\":[0,false,\"\"]},\"map\":{\"type\":\"Map<Text, AnyContent>\",\"value\":{\"bool\":false,\"list\":[],\"map\":{},\"number\":0,\"text\":\"\"}},\"number\":{\"type\":\"Number\",\"value\":0},\"text\":{\"type\":\"Text\",\"value\":\"\"}},\"finalClipboard\":\"rp14_clip_after\",\"resultType\":\"Void\",\"standaloneBoolCarrier\":\"The original graph uses Number 0/1; the original unit contract proves semantic Bool. Raw Apple classes remain unobserved.\"},\"originalExportSHA256\":\"26742abc3923b5311b8ac2066ce015abb5424171675bb5aa6d6833f5c78b180f\",\"unsignedBase64\":\"PD94bWwgdmVyc2lvbj0iMS4wIiBlbmNvZGluZz0iVVRGLTgiPz4KPCFET0NUWVBFIHBsaXN0IFBVQkxJQyAiLS8vQXBwbGUvL0RURCBQTElTVCAxLjAvL0VOIiAiaHR0cDovL3d3dy5hcHBsZS5jb20vRFREcy9Qcm9wZXJ0eUxpc3QtMS4wLmR0ZCI+CjxwbGlzdCB2ZXJzaW9uPSIxLjAiPgoJPGRpY3Q+CgkJPGtleT5XRldvcmtmbG93QWN0aW9uczwva2V5PgoJCTxhcnJheT4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMubnVtYmVyPC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PkN1c3RvbU91dHB1dE5hbWU8L2tleT4KCQkJCQk8c3RyaW5nPk51bWJlcjwvc3RyaW5nPgoJCQkJCTxrZXk+VVVJRDwva2V5PgoJCQkJCTxzdHJpbmc+Q0FEOEQ2RDgtMEUyRi00N0MyLThCNDMtMzZDQzhDMUFCMjQyPC9zdHJpbmc+CgkJCQkJPGtleT5XRk51bWJlckFjdGlvbk51bWJlcjwva2V5PgoJCQkJCTxpbnRlZ2VyPjA8L2ludGVnZXI+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuc2V0dmFyaWFibGU8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+V0ZJbnB1dDwva2V5PgoJCQkJCTxkaWN0PgoJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5PdXRwdXROYW1lPC9rZXk+CgkJCQkJCQk8c3RyaW5nPk51bWJlcjwvc3RyaW5nPgoJCQkJCQkJPGtleT5PdXRwdXRVVUlEPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkNBRDhENkQ4LTBFMkYtNDdDMi04QjQzLTM2Q0M4QzFBQjI0Mjwvc3RyaW5nPgoJCQkJCQkJPGtleT5UeXBlPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkFjdGlvbk91dHB1dDwvc3RyaW5nPgoJCQkJCQk8L2RpY3Q+CgkJCQkJCTxrZXk+V0ZTZXJpYWxpemF0aW9uVHlwZTwva2V5PgoJCQkJCQk8c3RyaW5nPldGVGV4dFRva2VuQXR0YWNobWVudDwvc3RyaW5nPgoJCQkJCTwvZGljdD4KCQkJCQk8a2V5PldGVmFyaWFibGVOYW1lPC9rZXk+CgkJCQkJPHN0cmluZz5udW1iZXJWYWx1ZTwvc3RyaW5nPgoJCQkJPC9kaWN0PgoJCQk8L2RpY3Q+CgkJCTxkaWN0PgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uSWRlbnRpZmllcjwva2V5PgoJCQkJPHN0cmluZz5pcy53b3JrZmxvdy5hY3Rpb25zLmdldHZhcmlhYmxlPC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PkN1c3RvbU91dHB1dE5hbWU8L2tleT4KCQkJCQk8c3RyaW5nPnNhdmVkTnVtYmVyPC9zdHJpbmc+CgkJCQkJPGtleT5VVUlEPC9rZXk+CgkJCQkJPHN0cmluZz5DRTg2MzRFNy00NEU3LTRGOTItOTg1OC0yNUYyQ0Q4MzcxMzg8L3N0cmluZz4KCQkJCQk8a2V5PldGVmFyaWFibGU8L2tleT4KCQkJCQk8ZGljdD4KCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQk8ZGljdD4KCQkJCQkJCTxrZXk+VHlwZTwva2V5PgoJCQkJCQkJPHN0cmluZz5WYXJpYWJsZTwvc3RyaW5nPgoJCQkJCQkJPGtleT5WYXJpYWJsZU5hbWU8L2tleT4KCQkJCQkJCTxzdHJpbmc+bnVtYmVyVmFsdWU8L3N0cmluZz4KCQkJCQkJPC9kaWN0PgoJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJPHN0cmluZz5XRlRleHRUb2tlbkF0dGFjaG1lbnQ8L3N0cmluZz4KCQkJCQk8L2RpY3Q+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMubnVtYmVyPC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PkN1c3RvbU91dHB1dE5hbWU8L2tleT4KCQkJCQk8c3RyaW5nPk51bWJlcjE8L3N0cmluZz4KCQkJCQk8a2V5PlVVSUQ8L2tleT4KCQkJCQk8c3RyaW5nPkM0MUQ5QzU2LTMxQUItNEExNC1COTdFLUEyQUEyOTBDNTZGNDwvc3RyaW5nPgoJCQkJCTxrZXk+V0ZOdW1iZXJBY3Rpb25OdW1iZXI8L2tleT4KCQkJCQk8aW50ZWdlcj43PC9pbnRlZ2VyPgoJCQkJPC9kaWN0PgoJCQk8L2RpY3Q+CgkJCTxkaWN0PgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uSWRlbnRpZmllcjwva2V5PgoJCQkJPHN0cmluZz5pcy53b3JrZmxvdy5hY3Rpb25zLnNldHZhcmlhYmxlPC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PldGSW5wdXQ8L2tleT4KCQkJCQk8ZGljdD4KCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQk8ZGljdD4KCQkJCQkJCTxrZXk+T3V0cHV0TmFtZTwva2V5PgoJCQkJCQkJPHN0cmluZz5OdW1iZXIxPC9zdHJpbmc+CgkJCQkJCQk8a2V5Pk91dHB1dFVVSUQ8L2tleT4KCQkJCQkJCTxzdHJpbmc+QzQxRDlDNTYtMzFBQi00QTE0LUI5N0UtQTJBQTI5MEM1NkY0PC9zdHJpbmc+CgkJCQkJCQk8a2V5PlR5cGU8L2tleT4KCQkJCQkJCTxzdHJpbmc+QWN0aW9uT3V0cHV0PC9zdHJpbmc+CgkJCQkJCTwvZGljdD4KCQkJCQkJPGtleT5XRlNlcmlhbGl6YXRpb25UeXBlPC9rZXk+CgkJCQkJCTxzdHJpbmc+V0ZUZXh0VG9rZW5BdHRhY2htZW50PC9zdHJpbmc+CgkJCQkJPC9kaWN0PgoJCQkJCTxrZXk+V0ZWYXJpYWJsZU5hbWU8L2tleT4KCQkJCQk8c3RyaW5nPm51bWJlclZhbHVlPC9zdHJpbmc+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMubnVtYmVyPC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PkN1c3RvbU91dHB1dE5hbWU8L2tleT4KCQkJCQk8c3RyaW5nPk51bWJlcjI8L3N0cmluZz4KCQkJCQk8a2V5PlVVSUQ8L2tleT4KCQkJCQk8c3RyaW5nPjE3MkIxMTZGLTFEQjktNDlCMy04RERGLTgwMTM1MjAzQzE4Qzwvc3RyaW5nPgoJCQkJCTxrZXk+V0ZOdW1iZXJBY3Rpb25OdW1iZXI8L2tleT4KCQkJCQk8cmVhbD4wPC9yZWFsPgoJCQkJPC9kaWN0PgoJCQk8L2RpY3Q+CgkJCTxkaWN0PgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uSWRlbnRpZmllcjwva2V5PgoJCQkJPHN0cmluZz5pcy53b3JrZmxvdy5hY3Rpb25zLnNldHZhcmlhYmxlPC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PldGSW5wdXQ8L2tleT4KCQkJCQk8ZGljdD4KCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQk8ZGljdD4KCQkJCQkJCTxrZXk+T3V0cHV0TmFtZTwva2V5PgoJCQkJCQkJPHN0cmluZz5OdW1iZXIyPC9zdHJpbmc+CgkJCQkJCQk8a2V5Pk91dHB1dFVVSUQ8L2tleT4KCQkJCQkJCTxzdHJpbmc+MTcyQjExNkYtMURCOS00OUIzLThEREYtODAxMzUyMDNDMThDPC9zdHJpbmc+CgkJCQkJCQk8a2V5PlR5cGU8L2tleT4KCQkJCQkJCTxzdHJpbmc+QWN0aW9uT3V0cHV0PC9zdHJpbmc+CgkJCQkJCTwvZGljdD4KCQkJCQkJPGtleT5XRlNlcmlhbGl6YXRpb25UeXBlPC9rZXk+CgkJCQkJCTxzdHJpbmc+V0ZUZXh0VG9rZW5BdHRhY2htZW50PC9zdHJpbmc+CgkJCQkJPC9kaWN0PgoJCQkJCTxrZXk+V0ZWYXJpYWJsZU5hbWU8L2tleT4KCQkJCQk8c3RyaW5nPmJvb2xWYWx1ZTwvc3RyaW5nPgoJCQkJPC9kaWN0PgoJCQk8L2RpY3Q+CgkJCTxkaWN0PgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uSWRlbnRpZmllcjwva2V5PgoJCQkJPHN0cmluZz5pcy53b3JrZmxvdy5hY3Rpb25zLmdldHZhcmlhYmxlPC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PkN1c3RvbU91dHB1dE5hbWU8L2tleT4KCQkJCQk8c3RyaW5nPnNhdmVkQm9vbDwvc3RyaW5nPgoJCQkJCTxrZXk+VVVJRDwva2V5PgoJCQkJCTxzdHJpbmc+QzNFRENGNjEtREFBNS00M0ZCLUFDNDAtOTY1OUYxOTE1QjY1PC9zdHJpbmc+CgkJCQkJPGtleT5XRlZhcmlhYmxlPC9rZXk+CgkJCQkJPGRpY3Q+CgkJCQkJCTxrZXk+VmFsdWU8L2tleT4KCQkJCQkJPGRpY3Q+CgkJCQkJCQk8a2V5PlR5cGU8L2tleT4KCQkJCQkJCTxzdHJpbmc+VmFyaWFibGU8L3N0cmluZz4KCQkJCQkJCTxrZXk+VmFyaWFibGVOYW1lPC9rZXk+CgkJCQkJCQk8c3RyaW5nPmJvb2xWYWx1ZTwvc3RyaW5nPgoJCQkJCQk8L2RpY3Q+CgkJCQkJCTxrZXk+V0ZTZXJpYWxpemF0aW9uVHlwZTwva2V5PgoJCQkJCQk8c3RyaW5nPldGVGV4dFRva2VuQXR0YWNobWVudDwvc3RyaW5nPgoJCQkJCTwvZGljdD4KCQkJCTwvZGljdD4KCQkJPC9kaWN0PgoJCQk8ZGljdD4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvbklkZW50aWZpZXI8L2tleT4KCQkJCTxzdHJpbmc+aXMud29ya2Zsb3cuYWN0aW9ucy5udW1iZXI8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+Q3VzdG9tT3V0cHV0TmFtZTwva2V5PgoJCQkJCTxzdHJpbmc+TnVtYmVyMzwvc3RyaW5nPgoJCQkJCTxrZXk+VVVJRDwva2V5PgoJCQkJCTxzdHJpbmc+NEQzQjgzNEMtOUY2Ri00Qjg0LUEyRjYtNDQyMzMzRkZGMzQwPC9zdHJpbmc+CgkJCQkJPGtleT5XRk51bWJlckFjdGlvbk51bWJlcjwva2V5PgoJCQkJCTxyZWFsPjE8L3JlYWw+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuc2V0dmFyaWFibGU8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+V0ZJbnB1dDwva2V5PgoJCQkJCTxkaWN0PgoJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5PdXRwdXROYW1lPC9rZXk+CgkJCQkJCQk8c3RyaW5nPk51bWJlcjM8L3N0cmluZz4KCQkJCQkJCTxrZXk+T3V0cHV0VVVJRDwva2V5PgoJCQkJCQkJPHN0cmluZz40RDNCODM0Qy05RjZGLTRCODQtQTJGNi00NDIzMzNGRkYzNDA8L3N0cmluZz4KCQkJCQkJCTxrZXk+VHlwZTwva2V5PgoJCQkJCQkJPHN0cmluZz5BY3Rpb25PdXRwdXQ8L3N0cmluZz4KCQkJCQkJPC9kaWN0PgoJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJPHN0cmluZz5XRlRleHRUb2tlbkF0dGFjaG1lbnQ8L3N0cmluZz4KCQkJCQk8L2RpY3Q+CgkJCQkJPGtleT5XRlZhcmlhYmxlTmFtZTwva2V5PgoJCQkJCTxzdHJpbmc+Ym9vbFZhbHVlPC9zdHJpbmc+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuZ2V0dGV4dDwvc3RyaW5nPgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uUGFyYW1ldGVyczwva2V5PgoJCQkJPGRpY3Q+CgkJCQkJPGtleT5DdXN0b21PdXRwdXROYW1lPC9rZXk+CgkJCQkJPHN0cmluZz5UZXh0PC9zdHJpbmc+CgkJCQkJPGtleT5VVUlEPC9rZXk+CgkJCQkJPHN0cmluZz42M0MwOEJCOC1CRkJCLTQyMUQtQTIwMC04MTdCNzEzMzY5MDE8L3N0cmluZz4KCQkJCQk8a2V5PldGVGV4dEFjdGlvblRleHQ8L2tleT4KCQkJCQk8c3RyaW5nLz4KCQkJCTwvZGljdD4KCQkJPC9kaWN0PgoJCQk8ZGljdD4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvbklkZW50aWZpZXI8L2tleT4KCQkJCTxzdHJpbmc+aXMud29ya2Zsb3cuYWN0aW9ucy5zZXR2YXJpYWJsZTwvc3RyaW5nPgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uUGFyYW1ldGVyczwva2V5PgoJCQkJPGRpY3Q+CgkJCQkJPGtleT5XRklucHV0PC9rZXk+CgkJCQkJPGRpY3Q+CgkJCQkJCTxrZXk+VmFsdWU8L2tleT4KCQkJCQkJPGRpY3Q+CgkJCQkJCQk8a2V5Pk91dHB1dE5hbWU8L2tleT4KCQkJCQkJCTxzdHJpbmc+VGV4dDwvc3RyaW5nPgoJCQkJCQkJPGtleT5PdXRwdXRVVUlEPC9rZXk+CgkJCQkJCQk8c3RyaW5nPjYzQzA4QkI4LUJGQkItNDIxRC1BMjAwLTgxN0I3MTMzNjkwMTwvc3RyaW5nPgoJCQkJCQkJPGtleT5UeXBlPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkFjdGlvbk91dHB1dDwvc3RyaW5nPgoJCQkJCQk8L2RpY3Q+CgkJCQkJCTxrZXk+V0ZTZXJpYWxpemF0aW9uVHlwZTwva2V5PgoJCQkJCQk8c3RyaW5nPldGVGV4dFRva2VuQXR0YWNobWVudDwvc3RyaW5nPgoJCQkJCTwvZGljdD4KCQkJCQk8a2V5PldGVmFyaWFibGVOYW1lPC9rZXk+CgkJCQkJPHN0cmluZz50ZXh0VmFsdWU8L3N0cmluZz4KCQkJCTwvZGljdD4KCQkJPC9kaWN0PgoJCQk8ZGljdD4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvbklkZW50aWZpZXI8L2tleT4KCQkJCTxzdHJpbmc+aXMud29ya2Zsb3cuYWN0aW9ucy5nZXR2YXJpYWJsZTwvc3RyaW5nPgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uUGFyYW1ldGVyczwva2V5PgoJCQkJPGRpY3Q+CgkJCQkJPGtleT5DdXN0b21PdXRwdXROYW1lPC9rZXk+CgkJCQkJPHN0cmluZz5zYXZlZFRleHQ8L3N0cmluZz4KCQkJCQk8a2V5PlVVSUQ8L2tleT4KCQkJCQk8c3RyaW5nPjg0QjI2QkE4LUQ3MzItNEFFQy04REYxLURGOEQ1M0Y0MEI5RTwvc3RyaW5nPgoJCQkJCTxrZXk+V0ZWYXJpYWJsZTwva2V5PgoJCQkJCTxkaWN0PgoJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5UeXBlPC9rZXk+CgkJCQkJCQk8c3RyaW5nPlZhcmlhYmxlPC9zdHJpbmc+CgkJCQkJCQk8a2V5PlZhcmlhYmxlTmFtZTwva2V5PgoJCQkJCQkJPHN0cmluZz50ZXh0VmFsdWU8L3N0cmluZz4KCQkJCQkJPC9kaWN0PgoJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJPHN0cmluZz5XRlRleHRUb2tlbkF0dGFjaG1lbnQ8L3N0cmluZz4KCQkJCQk8L2RpY3Q+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuZ2V0dGV4dDwvc3RyaW5nPgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uUGFyYW1ldGVyczwva2V5PgoJCQkJPGRpY3Q+CgkJCQkJPGtleT5DdXN0b21PdXRwdXROYW1lPC9rZXk+CgkJCQkJPHN0cmluZz5UZXh0PC9zdHJpbmc+CgkJCQkJPGtleT5VVUlEPC9rZXk+CgkJCQkJPHN0cmluZz5DRDlCOTUyNC1EQURBLTRDMzktQTkzNy01QzRBNDZGQ0M5M0Y8L3N0cmluZz4KCQkJCQk8a2V5PldGVGV4dEFjdGlvblRleHQ8L2tleT4KCQkJCQk8c3RyaW5nPmNoYW5nZWQ8L3N0cmluZz4KCQkJCTwvZGljdD4KCQkJPC9kaWN0PgoJCQk8ZGljdD4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvbklkZW50aWZpZXI8L2tleT4KCQkJCTxzdHJpbmc+aXMud29ya2Zsb3cuYWN0aW9ucy5zZXR2YXJpYWJsZTwvc3RyaW5nPgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uUGFyYW1ldGVyczwva2V5PgoJCQkJPGRpY3Q+CgkJCQkJPGtleT5XRklucHV0PC9rZXk+CgkJCQkJPGRpY3Q+CgkJCQkJCTxrZXk+VmFsdWU8L2tleT4KCQkJCQkJPGRpY3Q+CgkJCQkJCQk8a2V5Pk91dHB1dE5hbWU8L2tleT4KCQkJCQkJCTxzdHJpbmc+VGV4dDwvc3RyaW5nPgoJCQkJCQkJPGtleT5PdXRwdXRVVUlEPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkNEOUI5NTI0LURBREEtNEMzOS1BOTM3LTVDNEE0NkZDQzkzRjwvc3RyaW5nPgoJCQkJCQkJPGtleT5UeXBlPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkFjdGlvbk91dHB1dDwvc3RyaW5nPgoJCQkJCQk8L2RpY3Q+CgkJCQkJCTxrZXk+V0ZTZXJpYWxpemF0aW9uVHlwZTwva2V5PgoJCQkJCQk8c3RyaW5nPldGVGV4dFRva2VuQXR0YWNobWVudDwvc3RyaW5nPgoJCQkJCTwvZGljdD4KCQkJCQk8a2V5PldGVmFyaWFibGVOYW1lPC9rZXk+CgkJCQkJPHN0cmluZz50ZXh0VmFsdWU8L3N0cmluZz4KCQkJCTwvZGljdD4KCQkJPC9kaWN0PgoJCQk8ZGljdD4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvbklkZW50aWZpZXI8L2tleT4KCQkJCTxzdHJpbmc+aXMud29ya2Zsb3cuYWN0aW9ucy5udW1iZXI8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+Q3VzdG9tT3V0cHV0TmFtZTwva2V5PgoJCQkJCTxzdHJpbmc+TnVtYmVyNDwvc3RyaW5nPgoJCQkJCTxrZXk+VVVJRDwva2V5PgoJCQkJCTxzdHJpbmc+RjYyNTUyNDAtODNDMi00MTE1LTgwQTItMkMxMThDRkY1REU3PC9zdHJpbmc+CgkJCQkJPGtleT5XRk51bWJlckFjdGlvbk51bWJlcjwva2V5PgoJCQkJCTxpbnRlZ2VyPjA8L2ludGVnZXI+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMubGlzdDwvc3RyaW5nPgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uUGFyYW1ldGVyczwva2V5PgoJCQkJPGRpY3Q+CgkJCQkJPGtleT5DdXN0b21PdXRwdXROYW1lPC9rZXk+CgkJCQkJPHN0cmluZz5MaXN0PC9zdHJpbmc+CgkJCQkJPGtleT5VVUlEPC9rZXk+CgkJCQkJPHN0cmluZz5ENkIxRERCMi04MUJBLTQ3QjgtODNEQy1CMkJCMTM5QTg4N0E8L3N0cmluZz4KCQkJCQk8a2V5PldGSXRlbXM8L2tleT4KCQkJCQk8YXJyYXk+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5XRkl0ZW1UeXBlPC9rZXk+CgkJCQkJCQk8aW50ZWdlcj4wPC9pbnRlZ2VyPgoJCQkJCQkJPGtleT5XRlZhbHVlPC9rZXk+CgkJCQkJCQk8ZGljdD4KCQkJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCQkJPGRpY3Q+CgkJCQkJCQkJCTxrZXk+T3V0cHV0TmFtZTwva2V5PgoJCQkJCQkJCQk8c3RyaW5nPk51bWJlcjQ8L3N0cmluZz4KCQkJCQkJCQkJPGtleT5PdXRwdXRVVUlEPC9rZXk+CgkJCQkJCQkJCTxzdHJpbmc+RjYyNTUyNDAtODNDMi00MTE1LTgwQTItMkMxMThDRkY1REU3PC9zdHJpbmc+CgkJCQkJCQkJCTxrZXk+VHlwZTwva2V5PgoJCQkJCQkJCQk8c3RyaW5nPkFjdGlvbk91dHB1dDwvc3RyaW5nPgoJCQkJCQkJCTwvZGljdD4KCQkJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJCQk8c3RyaW5nPldGVGV4dFRva2VuQXR0YWNobWVudDwvc3RyaW5nPgoJCQkJCQkJPC9kaWN0PgoJCQkJCQk8L2RpY3Q+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5XRkl0ZW1UeXBlPC9rZXk+CgkJCQkJCQk8aW50ZWdlcj4wPC9pbnRlZ2VyPgoJCQkJCQkJPGtleT5XRlZhbHVlPC9rZXk+CgkJCQkJCQk8ZmFsc2UvPgoJCQkJCQk8L2RpY3Q+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5XRkl0ZW1UeXBlPC9rZXk+CgkJCQkJCQk8aW50ZWdlcj4wPC9pbnRlZ2VyPgoJCQkJCQkJPGtleT5XRlZhbHVlPC9rZXk+CgkJCQkJCQk8c3RyaW5nLz4KCQkJCQkJPC9kaWN0PgoJCQkJCTwvYXJyYXk+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuc2V0dmFyaWFibGU8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+V0ZJbnB1dDwva2V5PgoJCQkJCTxkaWN0PgoJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5PdXRwdXROYW1lPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkxpc3Q8L3N0cmluZz4KCQkJCQkJCTxrZXk+T3V0cHV0VVVJRDwva2V5PgoJCQkJCQkJPHN0cmluZz5ENkIxRERCMi04MUJBLTQ3QjgtODNEQy1CMkJCMTM5QTg4N0E8L3N0cmluZz4KCQkJCQkJCTxrZXk+VHlwZTwva2V5PgoJCQkJCQkJPHN0cmluZz5BY3Rpb25PdXRwdXQ8L3N0cmluZz4KCQkJCQkJPC9kaWN0PgoJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJPHN0cmluZz5XRlRleHRUb2tlbkF0dGFjaG1lbnQ8L3N0cmluZz4KCQkJCQk8L2RpY3Q+CgkJCQkJPGtleT5XRlZhcmlhYmxlTmFtZTwva2V5PgoJCQkJCTxzdHJpbmc+bGlzdFZhbHVlPC9zdHJpbmc+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuZ2V0dmFyaWFibGU8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+Q3VzdG9tT3V0cHV0TmFtZTwva2V5PgoJCQkJCTxzdHJpbmc+c2F2ZWRMaXN0PC9zdHJpbmc+CgkJCQkJPGtleT5VVUlEPC9rZXk+CgkJCQkJPHN0cmluZz5CN0NFMjM5NC01RTA0LTRBRkMtODIzNi0zQjE5QUI5NEM4Rjk8L3N0cmluZz4KCQkJCQk8a2V5PldGVmFyaWFibGU8L2tleT4KCQkJCQk8ZGljdD4KCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQk8ZGljdD4KCQkJCQkJCTxrZXk+VHlwZTwva2V5PgoJCQkJCQkJPHN0cmluZz5WYXJpYWJsZTwvc3RyaW5nPgoJCQkJCQkJPGtleT5WYXJpYWJsZU5hbWU8L2tleT4KCQkJCQkJCTxzdHJpbmc+bGlzdFZhbHVlPC9zdHJpbmc+CgkJCQkJCTwvZGljdD4KCQkJCQkJPGtleT5XRlNlcmlhbGl6YXRpb25UeXBlPC9rZXk+CgkJCQkJCTxzdHJpbmc+V0ZUZXh0VG9rZW5BdHRhY2htZW50PC9zdHJpbmc+CgkJCQkJPC9kaWN0PgoJCQkJPC9kaWN0PgoJCQk8L2RpY3Q+CgkJCTxkaWN0PgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uSWRlbnRpZmllcjwva2V5PgoJCQkJPHN0cmluZz5pcy53b3JrZmxvdy5hY3Rpb25zLmxpc3Q8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+Q3VzdG9tT3V0cHV0TmFtZTwva2V5PgoJCQkJCTxzdHJpbmc+TGlzdDwvc3RyaW5nPgoJCQkJCTxrZXk+VVVJRDwva2V5PgoJCQkJCTxzdHJpbmc+NjlGNUUyRjUtMDA5My00NjM0LTkzM0EtREMxMjE5NDY0MDYxPC9zdHJpbmc+CgkJCQkJPGtleT5XRkl0ZW1zPC9rZXk+CgkJCQkJPGFycmF5PgoJCQkJCQk8ZGljdD4KCQkJCQkJCTxrZXk+V0ZJdGVtVHlwZTwva2V5PgoJCQkJCQkJPGludGVnZXI+MDwvaW50ZWdlcj4KCQkJCQkJCTxrZXk+V0ZWYWx1ZTwva2V5PgoJCQkJCQkJPHN0cmluZz5jaGFuZ2VkPC9zdHJpbmc+CgkJCQkJCTwvZGljdD4KCQkJCQk8L2FycmF5PgoJCQkJPC9kaWN0PgoJCQk8L2RpY3Q+CgkJCTxkaWN0PgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uSWRlbnRpZmllcjwva2V5PgoJCQkJPHN0cmluZz5pcy53b3JrZmxvdy5hY3Rpb25zLnNldHZhcmlhYmxlPC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PldGSW5wdXQ8L2tleT4KCQkJCQk8ZGljdD4KCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQk8ZGljdD4KCQkJCQkJCTxrZXk+T3V0cHV0TmFtZTwva2V5PgoJCQkJCQkJPHN0cmluZz5MaXN0PC9zdHJpbmc+CgkJCQkJCQk8a2V5Pk91dHB1dFVVSUQ8L2tleT4KCQkJCQkJCTxzdHJpbmc+NjlGNUUyRjUtMDA5My00NjM0LTkzM0EtREMxMjE5NDY0MDYxPC9zdHJpbmc+CgkJCQkJCQk8a2V5PlR5cGU8L2tleT4KCQkJCQkJCTxzdHJpbmc+QWN0aW9uT3V0cHV0PC9zdHJpbmc+CgkJCQkJCTwvZGljdD4KCQkJCQkJPGtleT5XRlNlcmlhbGl6YXRpb25UeXBlPC9rZXk+CgkJCQkJCTxzdHJpbmc+V0ZUZXh0VG9rZW5BdHRhY2htZW50PC9zdHJpbmc+CgkJCQkJPC9kaWN0PgoJCQkJCTxrZXk+V0ZWYXJpYWJsZU5hbWU8L2tleT4KCQkJCQk8c3RyaW5nPmxpc3RWYWx1ZTwvc3RyaW5nPgoJCQkJPC9kaWN0PgoJCQk8L2RpY3Q+CgkJCTxkaWN0PgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uSWRlbnRpZmllcjwva2V5PgoJCQkJPHN0cmluZz5pcy53b3JrZmxvdy5hY3Rpb25zLmRpY3Rpb25hcnk8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+Q3VzdG9tT3V0cHV0TmFtZTwva2V5PgoJCQkJCTxzdHJpbmc+RGljdGlvbmFyeTwvc3RyaW5nPgoJCQkJCTxrZXk+VVVJRDwva2V5PgoJCQkJCTxzdHJpbmc+NTYwMDJBQzctN0Q0NS00MTZBLUE5ODMtNkE1QzgzNjdEODlCPC9zdHJpbmc+CgkJCQkJPGtleT5XRkl0ZW1zPC9rZXk+CgkJCQkJPGRpY3Q+CgkJCQkJCTxrZXk+VmFsdWU8L2tleT4KCQkJCQkJPGRpY3Q+CgkJCQkJCQk8a2V5PldGRGljdGlvbmFyeUZpZWxkVmFsdWVJdGVtczwva2V5PgoJCQkJCQkJPGFycmF5PgoJCQkJCQkJCTxkaWN0PgoJCQkJCQkJCQk8a2V5PldGSXRlbVR5cGU8L2tleT4KCQkJCQkJCQkJPGludGVnZXI+NDwvaW50ZWdlcj4KCQkJCQkJCQkJPGtleT5XRktleTwva2V5PgoJCQkJCQkJCQk8ZGljdD4KCQkJCQkJCQkJCTxrZXk+VmFsdWU8L2tleT4KCQkJCQkJCQkJCTxkaWN0PgoJCQkJCQkJCQkJCTxrZXk+c3RyaW5nPC9rZXk+CgkJCQkJCQkJCQkJPHN0cmluZz5ib29sPC9zdHJpbmc+CgkJCQkJCQkJCQk8L2RpY3Q+CgkJCQkJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJCQkJCTxzdHJpbmc+V0ZUZXh0VG9rZW5TdHJpbmc8L3N0cmluZz4KCQkJCQkJCQkJPC9kaWN0PgoJCQkJCQkJCQk8a2V5PldGVmFsdWU8L2tleT4KCQkJCQkJCQkJPGRpY3Q+CgkJCQkJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCQkJCQk8ZmFsc2UvPgoJCQkJCQkJCQkJPGtleT5XRlNlcmlhbGl6YXRpb25UeXBlPC9rZXk+CgkJCQkJCQkJCQk8c3RyaW5nPldGTnVtYmVyU3Vic3RpdHV0YWJsZVN0YXRlPC9zdHJpbmc+CgkJCQkJCQkJCTwvZGljdD4KCQkJCQkJCQk8L2RpY3Q+CgkJCQkJCQkJPGRpY3Q+CgkJCQkJCQkJCTxrZXk+V0ZJdGVtVHlwZTwva2V5PgoJCQkJCQkJCQk8aW50ZWdlcj4yPC9pbnRlZ2VyPgoJCQkJCQkJCQk8a2V5PldGS2V5PC9rZXk+CgkJCQkJCQkJCTxkaWN0PgoJCQkJCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQkJCQkJPGRpY3Q+CgkJCQkJCQkJCQkJPGtleT5zdHJpbmc8L2tleT4KCQkJCQkJCQkJCQk8c3RyaW5nPmxpc3Q8L3N0cmluZz4KCQkJCQkJCQkJCTwvZGljdD4KCQkJCQkJCQkJCTxrZXk+V0ZTZXJpYWxpemF0aW9uVHlwZTwva2V5PgoJCQkJCQkJCQkJPHN0cmluZz5XRlRleHRUb2tlblN0cmluZzwvc3RyaW5nPgoJCQkJCQkJCQk8L2RpY3Q+CgkJCQkJCQkJCTxrZXk+V0ZWYWx1ZTwva2V5PgoJCQkJCQkJCQk8ZGljdD4KCQkJCQkJCQkJCTxrZXk+VmFsdWU8L2tleT4KCQkJCQkJCQkJCTxhcnJheT4KCQkJCQkJCQkJCTwvYXJyYXk+CgkJCQkJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJCQkJCTxzdHJpbmc+V0ZBcnJheVBhcmFtZXRlclN0YXRlPC9zdHJpbmc+CgkJCQkJCQkJCTwvZGljdD4KCQkJCQkJCQk8L2RpY3Q+CgkJCQkJCQkJPGRpY3Q+CgkJCQkJCQkJCTxrZXk+V0ZJdGVtVHlwZTwva2V5PgoJCQkJCQkJCQk8aW50ZWdlcj4xPC9pbnRlZ2VyPgoJCQkJCQkJCQk8a2V5PldGS2V5PC9rZXk+CgkJCQkJCQkJCTxkaWN0PgoJCQkJCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQkJCQkJPGRpY3Q+CgkJCQkJCQkJCQkJPGtleT5zdHJpbmc8L2tleT4KCQkJCQkJCQkJCQk8c3RyaW5nPm1hcDwvc3RyaW5nPgoJCQkJCQkJCQkJPC9kaWN0PgoJCQkJCQkJCQkJPGtleT5XRlNlcmlhbGl6YXRpb25UeXBlPC9rZXk+CgkJCQkJCQkJCQk8c3RyaW5nPldGVGV4dFRva2VuU3RyaW5nPC9zdHJpbmc+CgkJCQkJCQkJCTwvZGljdD4KCQkJCQkJCQkJPGtleT5XRlZhbHVlPC9rZXk+CgkJCQkJCQkJCTxkaWN0PgoJCQkJCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQkJCQkJPGRpY3Q+CgkJCQkJCQkJCQkJPGtleT5XRkRpY3Rpb25hcnlGaWVsZFZhbHVlSXRlbXM8L2tleT4KCQkJCQkJCQkJCQk8YXJyYXk+CgkJCQkJCQkJCQkJPC9hcnJheT4KCQkJCQkJCQkJCTwvZGljdD4KCQkJCQkJCQkJCTxrZXk+V0ZTZXJpYWxpemF0aW9uVHlwZTwva2V5PgoJCQkJCQkJCQkJPHN0cmluZz5XRkRpY3Rpb25hcnlGaWVsZFZhbHVlPC9zdHJpbmc+CgkJCQkJCQkJCTwvZGljdD4KCQkJCQkJCQk8L2RpY3Q+CgkJCQkJCQkJPGRpY3Q+CgkJCQkJCQkJCTxrZXk+V0ZJdGVtVHlwZTwva2V5PgoJCQkJCQkJCQk8aW50ZWdlcj4zPC9pbnRlZ2VyPgoJCQkJCQkJCQk8a2V5PldGS2V5PC9rZXk+CgkJCQkJCQkJCTxkaWN0PgoJCQkJCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQkJCQkJPGRpY3Q+CgkJCQkJCQkJCQkJPGtleT5zdHJpbmc8L2tleT4KCQkJCQkJCQkJCQk8c3RyaW5nPm51bWJlcjwvc3RyaW5nPgoJCQkJCQkJCQkJPC9kaWN0PgoJCQkJCQkJCQkJPGtleT5XRlNlcmlhbGl6YXRpb25UeXBlPC9rZXk+CgkJCQkJCQkJCQk8c3RyaW5nPldGVGV4dFRva2VuU3RyaW5nPC9zdHJpbmc+CgkJCQkJCQkJCTwvZGljdD4KCQkJCQkJCQkJPGtleT5XRlZhbHVlPC9rZXk+CgkJCQkJCQkJCTxkaWN0PgoJCQkJCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQkJCQkJPGRpY3Q+CgkJCQkJCQkJCQkJPGtleT5zdHJpbmc8L2tleT4KCQkJCQkJCQkJCQk8c3RyaW5nPjA8L3N0cmluZz4KCQkJCQkJCQkJCTwvZGljdD4KCQkJCQkJCQkJCTxrZXk+V0ZTZXJpYWxpemF0aW9uVHlwZTwva2V5PgoJCQkJCQkJCQkJPHN0cmluZz5XRlRleHRUb2tlblN0cmluZzwvc3RyaW5nPgoJCQkJCQkJCQk8L2RpY3Q+CgkJCQkJCQkJPC9kaWN0PgoJCQkJCQkJCTxkaWN0PgoJCQkJCQkJCQk8a2V5PldGSXRlbVR5cGU8L2tleT4KCQkJCQkJCQkJPGludGVnZXI+MDwvaW50ZWdlcj4KCQkJCQkJCQkJPGtleT5XRktleTwva2V5PgoJCQkJCQkJCQk8ZGljdD4KCQkJCQkJCQkJCTxrZXk+VmFsdWU8L2tleT4KCQkJCQkJCQkJCTxkaWN0PgoJCQkJCQkJCQkJCTxrZXk+c3RyaW5nPC9rZXk+CgkJCQkJCQkJCQkJPHN0cmluZz50ZXh0PC9zdHJpbmc+CgkJCQkJCQkJCQk8L2RpY3Q+CgkJCQkJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJCQkJCTxzdHJpbmc+V0ZUZXh0VG9rZW5TdHJpbmc8L3N0cmluZz4KCQkJCQkJCQkJPC9kaWN0PgoJCQkJCQkJCQk8a2V5PldGVmFsdWU8L2tleT4KCQkJCQkJCQkJPGRpY3Q+CgkJCQkJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCQkJCQk8ZGljdD4KCQkJCQkJCQkJCQk8a2V5PnN0cmluZzwva2V5PgoJCQkJCQkJCQkJCTxzdHJpbmcvPgoJCQkJCQkJCQkJPC9kaWN0PgoJCQkJCQkJCQkJPGtleT5XRlNlcmlhbGl6YXRpb25UeXBlPC9rZXk+CgkJCQkJCQkJCQk8c3RyaW5nPldGVGV4dFRva2VuU3RyaW5nPC9zdHJpbmc+CgkJCQkJCQkJCTwvZGljdD4KCQkJCQkJCQk8L2RpY3Q+CgkJCQkJCQk8L2FycmF5PgoJCQkJCQk8L2RpY3Q+CgkJCQkJCTxrZXk+V0ZTZXJpYWxpemF0aW9uVHlwZTwva2V5PgoJCQkJCQk8c3RyaW5nPldGRGljdGlvbmFyeUZpZWxkVmFsdWU8L3N0cmluZz4KCQkJCQk8L2RpY3Q+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuc2V0dmFyaWFibGU8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+V0ZJbnB1dDwva2V5PgoJCQkJCTxkaWN0PgoJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5PdXRwdXROYW1lPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkRpY3Rpb25hcnk8L3N0cmluZz4KCQkJCQkJCTxrZXk+T3V0cHV0VVVJRDwva2V5PgoJCQkJCQkJPHN0cmluZz41NjAwMkFDNy03RDQ1LTQxNkEtQTk4My02QTVDODM2N0Q4OUI8L3N0cmluZz4KCQkJCQkJCTxrZXk+VHlwZTwva2V5PgoJCQkJCQkJPHN0cmluZz5BY3Rpb25PdXRwdXQ8L3N0cmluZz4KCQkJCQkJPC9kaWN0PgoJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJPHN0cmluZz5XRlRleHRUb2tlbkF0dGFjaG1lbnQ8L3N0cmluZz4KCQkJCQk8L2RpY3Q+CgkJCQkJPGtleT5XRlZhcmlhYmxlTmFtZTwva2V5PgoJCQkJCTxzdHJpbmc+bWFwVmFsdWU8L3N0cmluZz4KCQkJCTwvZGljdD4KCQkJPC9kaWN0PgoJCQk8ZGljdD4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvbklkZW50aWZpZXI8L2tleT4KCQkJCTxzdHJpbmc+aXMud29ya2Zsb3cuYWN0aW9ucy5nZXR2YXJpYWJsZTwvc3RyaW5nPgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uUGFyYW1ldGVyczwva2V5PgoJCQkJPGRpY3Q+CgkJCQkJPGtleT5DdXN0b21PdXRwdXROYW1lPC9rZXk+CgkJCQkJPHN0cmluZz5zYXZlZE1hcDwvc3RyaW5nPgoJCQkJCTxrZXk+VVVJRDwva2V5PgoJCQkJCTxzdHJpbmc+QkU3RkZFMzgtNjhFRC00NURELUEwOUItMUE0NzUzOEEyMzc1PC9zdHJpbmc+CgkJCQkJPGtleT5XRlZhcmlhYmxlPC9rZXk+CgkJCQkJPGRpY3Q+CgkJCQkJCTxrZXk+VmFsdWU8L2tleT4KCQkJCQkJPGRpY3Q+CgkJCQkJCQk8a2V5PlR5cGU8L2tleT4KCQkJCQkJCTxzdHJpbmc+VmFyaWFibGU8L3N0cmluZz4KCQkJCQkJCTxrZXk+VmFyaWFibGVOYW1lPC9rZXk+CgkJCQkJCQk8c3RyaW5nPm1hcFZhbHVlPC9zdHJpbmc+CgkJCQkJCTwvZGljdD4KCQkJCQkJPGtleT5XRlNlcmlhbGl6YXRpb25UeXBlPC9rZXk+CgkJCQkJCTxzdHJpbmc+V0ZUZXh0VG9rZW5BdHRhY2htZW50PC9zdHJpbmc+CgkJCQkJPC9kaWN0PgoJCQkJPC9kaWN0PgoJCQk8L2RpY3Q+CgkJCTxkaWN0PgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uSWRlbnRpZmllcjwva2V5PgoJCQkJPHN0cmluZz5pcy53b3JrZmxvdy5hY3Rpb25zLmRpY3Rpb25hcnk8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+Q3VzdG9tT3V0cHV0TmFtZTwva2V5PgoJCQkJCTxzdHJpbmc+RGljdGlvbmFyeTwvc3RyaW5nPgoJCQkJCTxrZXk+VVVJRDwva2V5PgoJCQkJCTxzdHJpbmc+MDMzQUEwQTAtQkZCMS00ODM5LThGMTAtNzEzMTc1RDFEMkE1PC9zdHJpbmc+CgkJCQkJPGtleT5XRkl0ZW1zPC9rZXk+CgkJCQkJPGRpY3Q+CgkJCQkJCTxrZXk+VmFsdWU8L2tleT4KCQkJCQkJPGRpY3Q+CgkJCQkJCQk8a2V5PldGRGljdGlvbmFyeUZpZWxkVmFsdWVJdGVtczwva2V5PgoJCQkJCQkJPGFycmF5PgoJCQkJCQkJCTxkaWN0PgoJCQkJCQkJCQk8a2V5PldGSXRlbVR5cGU8L2tleT4KCQkJCQkJCQkJPGludGVnZXI+NDwvaW50ZWdlcj4KCQkJCQkJCQkJPGtleT5XRktleTwva2V5PgoJCQkJCQkJCQk8ZGljdD4KCQkJCQkJCQkJCTxrZXk+VmFsdWU8L2tleT4KCQkJCQkJCQkJCTxkaWN0PgoJCQkJCQkJCQkJCTxrZXk+c3RyaW5nPC9rZXk+CgkJCQkJCQkJCQkJPHN0cmluZz5jaGFuZ2VkPC9zdHJpbmc+CgkJCQkJCQkJCQk8L2RpY3Q+CgkJCQkJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJCQkJCTxzdHJpbmc+V0ZUZXh0VG9rZW5TdHJpbmc8L3N0cmluZz4KCQkJCQkJCQkJPC9kaWN0PgoJCQkJCQkJCQk8a2V5PldGVmFsdWU8L2tleT4KCQkJCQkJCQkJPGRpY3Q+CgkJCQkJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCQkJCQk8dHJ1ZS8+CgkJCQkJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJCQkJCTxzdHJpbmc+V0ZOdW1iZXJTdWJzdGl0dXRhYmxlU3RhdGU8L3N0cmluZz4KCQkJCQkJCQkJPC9kaWN0PgoJCQkJCQkJCTwvZGljdD4KCQkJCQkJCTwvYXJyYXk+CgkJCQkJCTwvZGljdD4KCQkJCQkJPGtleT5XRlNlcmlhbGl6YXRpb25UeXBlPC9rZXk+CgkJCQkJCTxzdHJpbmc+V0ZEaWN0aW9uYXJ5RmllbGRWYWx1ZTwvc3RyaW5nPgoJCQkJCTwvZGljdD4KCQkJCTwvZGljdD4KCQkJPC9kaWN0PgoJCQk8ZGljdD4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvbklkZW50aWZpZXI8L2tleT4KCQkJCTxzdHJpbmc+aXMud29ya2Zsb3cuYWN0aW9ucy5zZXR2YXJpYWJsZTwvc3RyaW5nPgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uUGFyYW1ldGVyczwva2V5PgoJCQkJPGRpY3Q+CgkJCQkJPGtleT5XRklucHV0PC9rZXk+CgkJCQkJPGRpY3Q+CgkJCQkJCTxrZXk+VmFsdWU8L2tleT4KCQkJCQkJPGRpY3Q+CgkJCQkJCQk8a2V5Pk91dHB1dE5hbWU8L2tleT4KCQkJCQkJCTxzdHJpbmc+RGljdGlvbmFyeTwvc3RyaW5nPgoJCQkJCQkJPGtleT5PdXRwdXRVVUlEPC9rZXk+CgkJCQkJCQk8c3RyaW5nPjAzM0FBMEEwLUJGQjEtNDgzOS04RjEwLTcxMzE3NUQxRDJBNTwvc3RyaW5nPgoJCQkJCQkJPGtleT5UeXBlPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkFjdGlvbk91dHB1dDwvc3RyaW5nPgoJCQkJCQk8L2RpY3Q+CgkJCQkJCTxrZXk+V0ZTZXJpYWxpemF0aW9uVHlwZTwva2V5PgoJCQkJCQk8c3RyaW5nPldGVGV4dFRva2VuQXR0YWNobWVudDwvc3RyaW5nPgoJCQkJCTwvZGljdD4KCQkJCQk8a2V5PldGVmFyaWFibGVOYW1lPC9rZXk+CgkJCQkJPHN0cmluZz5tYXBWYWx1ZTwvc3RyaW5nPgoJCQkJPC9kaWN0PgoJCQk8L2RpY3Q+CgkJCTxkaWN0PgoJCQkJPGtleT5XRldvcmtmbG93QWN0aW9uSWRlbnRpZmllcjwva2V5PgoJCQkJPHN0cmluZz5pcy53b3JrZmxvdy5hY3Rpb25zLmdldHRleHQ8L3N0cmluZz4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvblBhcmFtZXRlcnM8L2tleT4KCQkJCTxkaWN0PgoJCQkJCTxrZXk+VVVJRDwva2V5PgoJCQkJCTxzdHJpbmc+MTVFNUYzMTQtQzQzNy00QkI2LTg5NkUtMTFERTUxMTg4QTJEPC9zdHJpbmc+CgkJCQkJPGtleT5XRlRleHRBY3Rpb25UZXh0PC9rZXk+CgkJCQkJPHN0cmluZz5ycDE0X2NsaXBfYmVmb3JlPC9zdHJpbmc+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuc2V0Y2xpcGJvYXJkPC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PlVVSUQ8L2tleT4KCQkJCQk8c3RyaW5nPkQxQTlDOUFELUQ3MTEtNDAwNi1CMzk3LTU2M0JBM0I0RUIwMjwvc3RyaW5nPgoJCQkJCTxrZXk+V0ZJbnB1dDwva2V5PgoJCQkJCTxkaWN0PgoJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5PdXRwdXROYW1lPC9rZXk+CgkJCQkJCQk8c3RyaW5nPlRleHQ8L3N0cmluZz4KCQkJCQkJCTxrZXk+T3V0cHV0VVVJRDwva2V5PgoJCQkJCQkJPHN0cmluZz4xNUU1RjMxNC1DNDM3LTRCQjYtODk2RS0xMURFNTExODhBMkQ8L3N0cmluZz4KCQkJCQkJCTxrZXk+VHlwZTwva2V5PgoJCQkJCQkJPHN0cmluZz5BY3Rpb25PdXRwdXQ8L3N0cmluZz4KCQkJCQkJPC9kaWN0PgoJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJPHN0cmluZz5XRlRleHRUb2tlbkF0dGFjaG1lbnQ8L3N0cmluZz4KCQkJCQk8L2RpY3Q+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuZ2V0Y2xpcGJvYXJkPC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PkN1c3RvbU91dHB1dE5hbWU8L2tleT4KCQkJCQk8c3RyaW5nPnNhdmVkQ2xpcGJvYXJkPC9zdHJpbmc+CgkJCQkJPGtleT5VVUlEPC9rZXk+CgkJCQkJPHN0cmluZz5ERTJDRDRDRS02NDNFLTRGNjItODMzNS02RDU3Nzk3MDc5M0M8L3N0cmluZz4KCQkJCTwvZGljdD4KCQkJPC9kaWN0PgoJCQk8ZGljdD4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvbklkZW50aWZpZXI8L2tleT4KCQkJCTxzdHJpbmc+aXMud29ya2Zsb3cuYWN0aW9ucy5nZXR0ZXh0PC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PlVVSUQ8L2tleT4KCQkJCQk8c3RyaW5nPjM0RDlBRTQxLTU3ODQtNEY5OS04QTRFLUI3NkYwMjk1RDkwRjwvc3RyaW5nPgoJCQkJCTxrZXk+V0ZUZXh0QWN0aW9uVGV4dDwva2V5PgoJCQkJCTxzdHJpbmc+cnAxNF9jbGlwX2FmdGVyPC9zdHJpbmc+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmlzLndvcmtmbG93LmFjdGlvbnMuc2V0Y2xpcGJvYXJkPC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PlVVSUQ8L2tleT4KCQkJCQk8c3RyaW5nPjcwMTUwQTk3LUY2RUUtNDAzNS04RDIxLTRCRTFBRUM1QUI0Njwvc3RyaW5nPgoJCQkJCTxrZXk+V0ZJbnB1dDwva2V5PgoJCQkJCTxkaWN0PgoJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5PdXRwdXROYW1lPC9rZXk+CgkJCQkJCQk8c3RyaW5nPlRleHQ8L3N0cmluZz4KCQkJCQkJCTxrZXk+T3V0cHV0VVVJRDwva2V5PgoJCQkJCQkJPHN0cmluZz4zNEQ5QUU0MS01Nzg0LTRGOTktOEE0RS1CNzZGMDI5NUQ5MEY8L3N0cmluZz4KCQkJCQkJCTxrZXk+VHlwZTwva2V5PgoJCQkJCQkJPHN0cmluZz5BY3Rpb25PdXRwdXQ8L3N0cmluZz4KCQkJCQkJPC9kaWN0PgoJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJPHN0cmluZz5XRlRleHRUb2tlbkF0dGFjaG1lbnQ8L3N0cmluZz4KCQkJCQk8L2RpY3Q+CgkJCQk8L2RpY3Q+CgkJCTwvZGljdD4KCQkJPGRpY3Q+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25JZGVudGlmaWVyPC9rZXk+CgkJCQk8c3RyaW5nPmNvbS5leGFtcGxlLnAxNS50eXBlZC1jYXB0dXJlPC9zdHJpbmc+CgkJCQk8a2V5PldGV29ya2Zsb3dBY3Rpb25QYXJhbWV0ZXJzPC9rZXk+CgkJCQk8ZGljdD4KCQkJCQk8a2V5PmJvb2w8L2tleT4KCQkJCQk8ZGljdD4KCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQk8ZGljdD4KCQkJCQkJCTxrZXk+T3V0cHV0TmFtZTwva2V5PgoJCQkJCQkJPHN0cmluZz5zYXZlZEJvb2w8L3N0cmluZz4KCQkJCQkJCTxrZXk+T3V0cHV0VVVJRDwva2V5PgoJCQkJCQkJPHN0cmluZz5DM0VEQ0Y2MS1EQUE1LTQzRkItQUM0MC05NjU5RjE5MTVCNjU8L3N0cmluZz4KCQkJCQkJCTxrZXk+VHlwZTwva2V5PgoJCQkJCQkJPHN0cmluZz5BY3Rpb25PdXRwdXQ8L3N0cmluZz4KCQkJCQkJPC9kaWN0PgoJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJPHN0cmluZz5XRlRleHRUb2tlbkF0dGFjaG1lbnQ8L3N0cmluZz4KCQkJCQk8L2RpY3Q+CgkJCQkJPGtleT5jbGlwYm9hcmQ8L2tleT4KCQkJCQk8ZGljdD4KCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQk8ZGljdD4KCQkJCQkJCTxrZXk+T3V0cHV0TmFtZTwva2V5PgoJCQkJCQkJPHN0cmluZz5zYXZlZENsaXBib2FyZDwvc3RyaW5nPgoJCQkJCQkJPGtleT5PdXRwdXRVVUlEPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkRFMkNENENFLTY0M0UtNEY2Mi04MzM1LTZENTc3OTcwNzkzQzwvc3RyaW5nPgoJCQkJCQkJPGtleT5UeXBlPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkFjdGlvbk91dHB1dDwvc3RyaW5nPgoJCQkJCQk8L2RpY3Q+CgkJCQkJCTxrZXk+V0ZTZXJpYWxpemF0aW9uVHlwZTwva2V5PgoJCQkJCQk8c3RyaW5nPldGVGV4dFRva2VuQXR0YWNobWVudDwvc3RyaW5nPgoJCQkJCTwvZGljdD4KCQkJCQk8a2V5Pmxpc3Q8L2tleT4KCQkJCQk8ZGljdD4KCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQk8ZGljdD4KCQkJCQkJCTxrZXk+T3V0cHV0TmFtZTwva2V5PgoJCQkJCQkJPHN0cmluZz5zYXZlZExpc3Q8L3N0cmluZz4KCQkJCQkJCTxrZXk+T3V0cHV0VVVJRDwva2V5PgoJCQkJCQkJPHN0cmluZz5CN0NFMjM5NC01RTA0LTRBRkMtODIzNi0zQjE5QUI5NEM4Rjk8L3N0cmluZz4KCQkJCQkJCTxrZXk+VHlwZTwva2V5PgoJCQkJCQkJPHN0cmluZz5BY3Rpb25PdXRwdXQ8L3N0cmluZz4KCQkJCQkJPC9kaWN0PgoJCQkJCQk8a2V5PldGU2VyaWFsaXphdGlvblR5cGU8L2tleT4KCQkJCQkJPHN0cmluZz5XRlRleHRUb2tlbkF0dGFjaG1lbnQ8L3N0cmluZz4KCQkJCQk8L2RpY3Q+CgkJCQkJPGtleT5tYXA8L2tleT4KCQkJCQk8ZGljdD4KCQkJCQkJPGtleT5WYWx1ZTwva2V5PgoJCQkJCQk8ZGljdD4KCQkJCQkJCTxrZXk+T3V0cHV0TmFtZTwva2V5PgoJCQkJCQkJPHN0cmluZz5zYXZlZE1hcDwvc3RyaW5nPgoJCQkJCQkJPGtleT5PdXRwdXRVVUlEPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkJFN0ZGRTM4LTY4RUQtNDVERC1BMDlCLTFBNDc1MzhBMjM3NTwvc3RyaW5nPgoJCQkJCQkJPGtleT5UeXBlPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkFjdGlvbk91dHB1dDwvc3RyaW5nPgoJCQkJCQk8L2RpY3Q+CgkJCQkJCTxrZXk+V0ZTZXJpYWxpemF0aW9uVHlwZTwva2V5PgoJCQkJCQk8c3RyaW5nPldGVGV4dFRva2VuQXR0YWNobWVudDwvc3RyaW5nPgoJCQkJCTwvZGljdD4KCQkJCQk8a2V5Pm51bWJlcjwva2V5PgoJCQkJCTxkaWN0PgoJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5PdXRwdXROYW1lPC9rZXk+CgkJCQkJCQk8c3RyaW5nPnNhdmVkTnVtYmVyPC9zdHJpbmc+CgkJCQkJCQk8a2V5Pk91dHB1dFVVSUQ8L2tleT4KCQkJCQkJCTxzdHJpbmc+Q0U4NjM0RTctNDRFNy00RjkyLTk4NTgtMjVGMkNEODM3MTM4PC9zdHJpbmc+CgkJCQkJCQk8a2V5PlR5cGU8L2tleT4KCQkJCQkJCTxzdHJpbmc+QWN0aW9uT3V0cHV0PC9zdHJpbmc+CgkJCQkJCTwvZGljdD4KCQkJCQkJPGtleT5XRlNlcmlhbGl6YXRpb25UeXBlPC9rZXk+CgkJCQkJCTxzdHJpbmc+V0ZUZXh0VG9rZW5BdHRhY2htZW50PC9zdHJpbmc+CgkJCQkJPC9kaWN0PgoJCQkJCTxrZXk+dGV4dDwva2V5PgoJCQkJCTxkaWN0PgoJCQkJCQk8a2V5PlZhbHVlPC9rZXk+CgkJCQkJCTxkaWN0PgoJCQkJCQkJPGtleT5PdXRwdXROYW1lPC9rZXk+CgkJCQkJCQk8c3RyaW5nPnNhdmVkVGV4dDwvc3RyaW5nPgoJCQkJCQkJPGtleT5PdXRwdXRVVUlEPC9rZXk+CgkJCQkJCQk8c3RyaW5nPjg0QjI2QkE4LUQ3MzItNEFFQy04REYxLURGOEQ1M0Y0MEI5RTwvc3RyaW5nPgoJCQkJCQkJPGtleT5UeXBlPC9rZXk+CgkJCQkJCQk8c3RyaW5nPkFjdGlvbk91dHB1dDwvc3RyaW5nPgoJCQkJCQk8L2RpY3Q+CgkJCQkJCTxrZXk+V0ZTZXJpYWxpemF0aW9uVHlwZTwva2V5PgoJCQkJCQk8c3RyaW5nPldGVGV4dFRva2VuQXR0YWNobWVudDwvc3RyaW5nPgoJCQkJCTwvZGljdD4KCQkJCTwvZGljdD4KCQkJPC9kaWN0PgoJCQk8ZGljdD4KCQkJCTxrZXk+V0ZXb3JrZmxvd0FjdGlvbklkZW50aWZpZXI8L2tleT4KCQkJCTxzdHJpbmc+aXMud29ya2Zsb3cuYWN0aW9ucy5ub3RoaW5nPC9zdHJpbmc+CgkJCTwvZGljdD4KCQk8L2FycmF5PgoJCTxrZXk+V0ZXb3JrZmxvd0NsaWVudFZlcnNpb248L2tleT4KCQk8c3RyaW5nPjUwMzcuMC4xNzwvc3RyaW5nPgoJCTxrZXk+V0ZXb3JrZmxvd0hhc091dHB1dEZhbGxiYWNrPC9rZXk+CgkJPGZhbHNlLz4KCQk8a2V5PldGV29ya2Zsb3dIYXNTaG9ydGN1dElucHV0VmFyaWFibGVzPC9rZXk+CgkJPGZhbHNlLz4KCQk8a2V5PldGV29ya2Zsb3dJY29uPC9rZXk+CgkJPGRpY3Q+CgkJCTxrZXk+V0ZXb3JrZmxvd0ljb25HbHlwaE51bWJlcjwva2V5PgoJCQk8aW50ZWdlcj42MTQ0MDwvaW50ZWdlcj4KCQkJPGtleT5XRldvcmtmbG93SWNvblN0YXJ0Q29sb3I8L2tleT4KCQkJPGludGVnZXI+MzAzMTYwNzgwNzwvaW50ZWdlcj4KCQk8L2RpY3Q+CgkJPGtleT5XRldvcmtmbG93SW1wb3J0UXVlc3Rpb25zPC9rZXk+CgkJPGFycmF5PgoJCTwvYXJyYXk+CgkJPGtleT5XRldvcmtmbG93SW5wdXRDb250ZW50SXRlbUNsYXNzZXM8L2tleT4KCQk8YXJyYXk+CgkJCTxzdHJpbmc+V0ZBVkFzc2V0Q29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRkFwcENvbnRlbnRJdGVtPC9zdHJpbmc+CgkJCTxzdHJpbmc+V0ZBcHBTdG9yZUFwcENvbnRlbnRJdGVtPC9zdHJpbmc+CgkJCTxzdHJpbmc+V0ZBcnRpY2xlQ29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRkJvb2xlYW5Db250ZW50SXRlbTwvc3RyaW5nPgoJCQk8c3RyaW5nPldGQ29udGFjdENvbnRlbnRJdGVtPC9zdHJpbmc+CgkJCTxzdHJpbmc+V0ZDb250ZW50SXRlbTwvc3RyaW5nPgoJCQk8c3RyaW5nPldGRENNYXBzTGlua0NvbnRlbnRJdGVtPC9zdHJpbmc+CgkJCTxzdHJpbmc+V0ZEYXRlQ29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRkRpY3Rpb25hcnlDb250ZW50SXRlbTwvc3RyaW5nPgoJCQk8c3RyaW5nPldGRW1haWxBZGRyZXNzQ29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRkZvbGRlckNvbnRlbnRJdGVtPC9zdHJpbmc+CgkJCTxzdHJpbmc+V0ZHZW5lcmljRmlsZUNvbnRlbnRJdGVtPC9zdHJpbmc+CgkJCTxzdHJpbmc+V0ZJbWFnZUNvbnRlbnRJdGVtPC9zdHJpbmc+CgkJCTxzdHJpbmc+V0ZMb2NhdGlvbkNvbnRlbnRJdGVtPC9zdHJpbmc+CgkJCTxzdHJpbmc+V0ZOdW1iZXJDb250ZW50SXRlbTwvc3RyaW5nPgoJCQk8c3RyaW5nPldGUERGQ29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRlBob25lTnVtYmVyQ29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRlJpY2hUZXh0Q29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRlNhZmFyaVdlYlBhZ2VDb250ZW50SXRlbTwvc3RyaW5nPgoJCQk8c3RyaW5nPldGU3RyaW5nQ29udGVudEl0ZW08L3N0cmluZz4KCQkJPHN0cmluZz5XRlVSTENvbnRlbnRJdGVtPC9zdHJpbmc+CgkJCTxzdHJpbmc+V0ZpVHVuZXNQcm9kdWN0Q29udGVudEl0ZW08L3N0cmluZz4KCQk8L2FycmF5PgoJCTxrZXk+V0ZXb3JrZmxvd01pbmltdW1DbGllbnRWZXJzaW9uPC9rZXk+CgkJPGludGVnZXI+OTAwPC9pbnRlZ2VyPgoJCTxrZXk+V0ZXb3JrZmxvd01pbmltdW1DbGllbnRWZXJzaW9uU3RyaW5nPC9rZXk+CgkJPHN0cmluZz45MDA8L3N0cmluZz4KCQk8a2V5PldGV29ya2Zsb3dUeXBlczwva2V5PgoJCTxhcnJheT4KCQkJPHN0cmluZz5XYXRjaDwvc3RyaW5nPgoJCQk8c3RyaW5nPldGV29ya2Zsb3dUeXBlU2hvd0luU2VhcmNoPC9zdHJpbmc+CgkJPC9hcnJheT4KCTwvZGljdD4KPC9wbGlzdD4=\",\"unsignedBytes\":25463,\"unsignedSha256\":\"b90a56be315a69d5e5289fe821ced197c2d6b16de8021cdb1e8030e1ccecfdc2\"}}")


class CompleteReplayRegressionControls(unittest.TestCase):
    def test_nested_native_self_descriptor_is_bound_without_rewriting_authored_maps(self):
        old_name, new_name = "p15-value-block-combined", "CherriNative_Fresh_Control"
        original = {"WFWorkflowActions": [{
            "WFWorkflowActionIdentifier": "is.workflow.actions.runworkflow",
            "WFWorkflowActionParameters": {"WFWorkflowName": old_name,
                "WFWorkflow": {"isSelf": True, "workflowName": old_name}}}],
            "OpaqueAuthoredDictionary": {"isSelf": True, "workflowName": old_name}}
        fresh = copy.deepcopy(original)
        params = fresh["WFWorkflowActions"][0]["WFWorkflowActionParameters"]
        params["WFWorkflowName"] = new_name
        params["WFWorkflow"]["workflowName"] = new_name
        before, candidate = plistlib.dumps(original), plistlib.dumps(fresh)
        binding = cohorts.complete_graph_binding(before, candidate, source=b"function child()->Void{}",
                                                old_name=old_name, new_name=new_name)
        self.assertEqual(binding["selfCalls"], 1)
        self.assertEqual(original["OpaqueAuthoredDictionary"]["workflowName"], old_name)
        faults = [
            lambda p, d: p["WFWorkflow"].update(workflowName=old_name),
            lambda p, d: p["WFWorkflow"].update(isSelf=False),
            lambda p, d: p["WFWorkflow"].update(isSelf=1),
            lambda p, d: p["WFWorkflow"].update(extra="authored"),
            lambda p, d: p["WFWorkflow"].pop("isSelf"),
            lambda p, d: p.pop("WFWorkflow"),
            lambda p, d: p.update(WFWorkflow={"isSelf": True, "workflowName": "different"}),
            lambda p, d: d["OpaqueAuthoredDictionary"].update(workflowName=new_name),
        ]
        for index, mutate in enumerate(faults):
            wrong = copy.deepcopy(fresh)
            mutate(wrong["WFWorkflowActions"][0]["WFWorkflowActionParameters"], wrong)
            with self.subTest(fault=index), self.assertRaises(observation.FixtureRejected):
                cohorts.complete_graph_binding(before, plistlib.dumps(wrong), source=b"function child()->Void{}",
                                               old_name=old_name, new_name=new_name)
        self.assertEqual(before, plistlib.dumps(original))
        self.assertEqual(candidate, plistlib.dumps(fresh))

    def test_image_descriptor_must_match_the_actual_native_image_and_png(self):
        import struct
        import zlib
        def chunk(kind, data):
            return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data) & 0xffffffff)
        png = (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", 1, 1, 8, 6, 0, 0, 0))
               + chunk(b"IDAT", zlib.compress(b"\0\1\2\3\xff")) + chunk(b"IEND", b""))
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            pin = put(root, "actual.png", png)
            alias = put(root, "different-object.png", png)
            leaf = {"present": True, "nativeClass": "UIImage", "kind": "UIIMAGE_CGIMAGE",
                    "pixelWidth": 1, "pixelHeight": 1, "imageScale": 2.0,
                    "imageOrientation": 6, "pngOriginal": pin}
            native = {"present": True, "nativeClass": "WFContentCollection", "kind": "WFCONTENTCOLLECTION",
                      "itemContainerClass": "NSArray", "cardinality": 1, "items": [leaf]}
            descriptor = {"nativeClass": "UIImage", "pixelWidth": 1, "pixelHeight": 1,
                          "encodedBytes": len(png), "encodedSHA256": pin["sha256"], "originalPin": pin}
            image = {"schema": "cherri-native-original-image-event/1",
                     "runNonce": "1" * 32, "workflowUUID": "2" * 36,
                     "frameId": "root", "invocationId": "resize",
                     "input": copy.deepcopy(descriptor), "output": copy.deepcopy(descriptor),
                     "nativeInput": copy.deepcopy(native), "nativeOutput": copy.deepcopy(native)}
            context = {"runNonce": image["runNonce"], "workflowUUID": image["workflowUUID"],
                       "unsignedSHA256": "3" * 64, "signedSHA256": "4" * 64}
            def run(value, name):
                image_pin = put(root, name, value)
                files = replay.BundleFiles(root, member_map([pin, alias, image_pin]))
                return replay._original_auxiliary(files, {"imageTrace": image_pin},
                                                  SimpleNamespace(), {}, context)
            good = run(image, "positive.json")
            self.assertEqual(good["image"]["nativeOutput"], observation.native_value(native).semantic())
            faults = [
                lambda d: d["output"].update(pixelWidth=128),
                lambda d: d["output"].update(pixelHeight=64),
                lambda d: d["output"].update(pixelWidth=True),
                lambda d: d["output"].update(nativeClass="UnrelatedUIImageSubclass"),
                lambda d: d["output"].update(encodedBytes=len(png) + 1),
                lambda d: d["output"].update(encodedSHA256="0" * 64),
                lambda d: d["output"].update(originalPin=alias),
                lambda d: (d["output"].update(pixelWidth=2),
                           d["nativeOutput"]["items"][0].update(pixelWidth=2)),
            ]
            for index, mutate in enumerate(faults):
                wrong = copy.deepcopy(image); mutate(wrong)
                with self.subTest(fault=index), self.assertRaises(observation.FixtureRejected):
                    run(wrong, "fault-" + str(index) + ".json")

    def test_no_injected_input_requires_actual_absence_not_an_empty_value(self):
        variant = {"inputContract": {"mode": "no-injected-input"}}
        for value in ({"kind": "Absent", "value": None}, {"kind": "ContentCollection", "value": []}):
            replay._original_input_mode(variant, {"rootInput": value})
        present = [semantics.json_value(value) for value in (None, "", [], {}, False, 0)]
        present.append({"kind": "ContentCollection", "value": [semantics.json_value("")]})
        for value in present:
            with self.subTest(actual=value), self.assertRaises(observation.FixtureRejected):
                replay._original_input_mode(variant, {"rootInput": value})
        # Original dictionary/image/caller variants keep their own independent
        # typed contract; an absent-input rule must not replace those checks.
        replay._original_input_mode({"inputContract": {"mode": "original-dictionary"}},
                                    {"rootInput": semantics.json_value({})})

    def capture_fixture(self, requirement):
        original = copy.deepcopy(_CAPTURE_ORIGINALS[requirement])
        import base64
        unsigned = base64.b64decode(original["unsignedBase64"], validate=True)
        self.assertEqual(len(unsigned), original["unsignedBytes"])
        self.assertEqual(hashlib.sha256(unsigned).hexdigest(), original["unsignedSha256"])
        actions = plistlib.loads(unsigned)["WFWorkflowActions"]
        points, expected = original["actionPoints"], original["expected"]
        export = SimpleNamespace(group="supplement", requirement=requirement, case_id=original["caseId"],
            key=requirement + "/" + original["caseId"],
            record={"actionPoints": points, "expectedLanguageSemantics": expected})
        values, variables, events = {}, {}, []
        absent = {"kind": "Absent", "value": None}
        clipboard = ""
        def reference(value):
            self.assertEqual(value["WFSerializationType"], "WFTextTokenAttachment")
            self.assertEqual(value["Value"]["Type"], "ActionOutput")
            return copy.deepcopy(values[value["Value"]["OutputUUID"]])
        for index, action in enumerate(actions):
            identifier = action["WFWorkflowActionIdentifier"]
            fields = action.get("WFWorkflowActionParameters", {})
            result, actual_input, processed = copy.deepcopy(absent), copy.deepcopy(absent), {}
            if identifier == "is.workflow.actions.number":
                result = semantics.json_value(fields["WFNumberActionNumber"])
            elif identifier == "is.workflow.actions.gettext":
                literal = semantics.source_literal(action)
                result = semantics.json_value(literal if literal is not None else expected["expectedClipboard"])
            elif identifier == "is.workflow.actions.list":
                # Independently specified original source values; not obtained
                # from the new production overwrite decoder.
                value = [0, False, ""] if index == points["capture_list"]["index"] - 2 else ["changed"]
                result = semantics.json_value(value)
            elif identifier == "is.workflow.actions.dictionary":
                value = {"number": 0, "bool": False, "text": "", "list": [], "map": {}} if index == points["capture_map"]["index"] - 2 else {"changed": True}
                result = semantics.json_value(value)
            elif identifier == "is.workflow.actions.setvariable":
                actual_input = reference(fields["WFInput"])
                variables[fields["WFVariableName"]] = copy.deepcopy(actual_input)
                processed = {"WFInput": actual_input,
                             "WFVariableName": semantics.json_value(fields["WFVariableName"])}
            elif identifier == "is.workflow.actions.getvariable":
                result = copy.deepcopy(variables[fields["WFVariable"]["Value"]["VariableName"]])
            elif identifier == "is.workflow.actions.setclipboard":
                actual_input = reference(fields["WFInput"])
                clipboard = actual_input["value"]
                processed = {"WFInput": actual_input}
            elif identifier == "is.workflow.actions.getclipboard":
                result = semantics.json_value(clipboard)
            elif identifier.startswith("com.example."):
                processed = {name: reference(value) for name, value in fields.items()}
                if identifier == "com.example.c01.order":
                    result = semantics.json_value(json.dumps({"A": "P15_C01_A", "B": "P15_C01_B"},
                                                           sort_keys=True, separators=(",", ":")))
            else:
                self.assertEqual(identifier, "is.workflow.actions.nothing")
            event = {"identifier": identifier, "index": index, "frameId": "root",
                     "invocationId": "original-action-" + str(index), "actualClass": "SyntheticOriginalClass",
                     "prepareSequence": 2 * index + 1, "completionSequence": 2 * index + 2,
                     "input": copy.deepcopy(actual_input), "inputAtCompletion": copy.deepcopy(actual_input),
                     "processedParameters": {"kind": "Map", "value": processed}, "output": result}
            events.append(event)
            if "UUID" in fields:
                values[fields["UUID"]] = copy.deepcopy(result)
        provider = next(event for event in events if event["identifier"].startswith("com.example."))
        registration = {"identifier": provider["identifier"], "actualClass": provider["actualClass"],
                        "nativePlatform": "iOS", "implementationSource": {"synthetic": True},
                        "implementationBinary": {"synthetic": True},
                        "loadedImage": {"platform": 7, "path": "synthetic-control-only"}}
        invocation = {key: copy.deepcopy(provider[key]) for key in
                      ("identifier", "actualClass", "frameId", "invocationId", "processedParameters", "output")}
        auxiliary = {"providers": {"registrations": [registration], "invocations": [invocation]},
                     "clipboard": clipboard.encode("utf-8")}
        observed = {"rootFrameId": "root", "frames": {"root": {"parentFrameId": None}},
                    "actions": events, "finalOutput": {"kind": "ContentCollection", "value": []}}
        return export, {"variantId": "original"}, observed, actions, auxiliary

    def capture_corruptions(self, requirement, write_indices):
        args = self.capture_fixture(requirement)
        result = semantics.validate_semantics(*args)
        self.assertFalse(result["formalAcceptanceGranted"])
        for index in write_indices:
            for mode in ("omitted", "late", "wrong_input", "wrong_literal_and_input"):
                export, variant, observed, actions, auxiliary = self.capture_fixture(requirement)
                event = next(event for event in observed["actions"] if event["index"] == index)
                if mode == "omitted":
                    observed["actions"].remove(event)
                elif mode == "late":
                    event["prepareSequence"], event["completionSequence"] = 1000, 1001
                elif mode == "wrong_input":
                    event["processedParameters"]["value"]["WFInput"] = semantics.json_value("forged overwrite")
                else:
                    wanted = actions[index]["WFWorkflowActionParameters"]["WFInput"]["Value"]["OutputUUID"]
                    producer_index = next(i for i, action in enumerate(actions)
                                          if action.get("WFWorkflowActionParameters", {}).get("UUID") == wanted)
                    producer = next(event for event in observed["actions"] if event["index"] == producer_index)
                    producer["output"] = semantics.json_value("consistent but not the original literal")
                    event["processedParameters"]["value"]["WFInput"] = copy.deepcopy(producer["output"])
                with self.subTest(requirement=requirement, write=index, fault=mode), self.assertRaises(observation.FixtureRejected):
                    semantics.validate_semantics(export, variant, observed, actions, auxiliary)

    def test_rp14_requires_each_original_write_capture_overwrite_and_consumption(self):
        self.capture_corruptions("RP14", (1, 4, 6, 9, 11, 14, 17, 20, 22, 25, 27, 30))

    def test_brg10_requires_number_and_clipboard_overwrites_before_saved_use(self):
        self.capture_corruptions("BRG10", (1, 4, 6, 9))

    def test_provider_original_inventory_cannot_have_extra_or_borrowed_invocations(self):
        semantics.validate_semantics(*self.capture_fixture("RP14"))
        for mode in ("extra", "duplicate", "missing", "different_frame", "changed_output"):
            args = list(self.capture_fixture("RP14"))
            providers = args[4]["providers"]
            if mode == "extra":
                row = copy.deepcopy(providers["invocations"][0]); row["invocationId"] += "-unobserved"
                providers["invocations"].append(row)
            elif mode == "duplicate":
                providers["invocations"].append(copy.deepcopy(providers["invocations"][0]))
            elif mode == "missing":
                providers["invocations"].clear()
            elif mode == "different_frame":
                providers["invocations"][0]["frameId"] = "borrowed-frame"
            else:
                providers["invocations"][0]["output"] = semantics.json_value("borrowed result")
            with self.subTest(fault=mode), self.assertRaises(observation.FixtureRejected):
                semantics.validate_semantics(*args)

    def empty_yield_fixture(self):
        # A minimal synthetic point trace exercises the complete BRG14 semantic
        # validator. Source/graph authentication is a separate required layer.
        actions, events, points = [], [], {}
        def point(name, outputs, literal=None):
            index = len(actions)
            fields = {"WFTextActionText": literal} if literal is not None else {}
            actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                            "WFWorkflowActionParameters": fields})
            points[name] = {"index": index}
            for value in outputs:
                ordinal = len(events)
                events.append({"identifier": "is.workflow.actions.gettext", "index": index,
                               "frameId": "root", "invocationId": name + "-" + str(ordinal),
                               "prepareSequence": ordinal * 2 + 1, "completionSequence": ordinal * 2 + 2,
                               "output": semantics.json_value(value),
                               "processedParameters": semantics.json_value({})})
        point("if_result", [1])
        point("menu_result", [0])
        point("false_yield", [False])
        point("true_yield", [])
        point("menu_start", ["A"])
        point("zero_result", [[]])
        point("many_result", [["", "", ""]])
        point("each_result", [["A", "B"]])
        point("empty_yield", ["", "", ""])
        point("each_yield", ["A", "B"])
        point("joined_text", ["synthetic computed joined text"])
        point("clipboard", [None])
        clipboard = events[-1]
        clipboard["processedParameters"] = semantics.json_value({"WFInput": "synthetic computed joined text"})
        point("incidental", ["BRG14_UNUSED"], "BRG14_UNUSED")
        expected = {"branch": {"value": 1}, "menuValues": {"A": False, "B": True},
                    "zeroIterationResult": [], "threeIterationResult": ["", "", ""],
                    "forResult": ["A", "B"], "incidentalTail": "BRG14_UNUSED"}
        export = SimpleNamespace(group="supplement", requirement="BRG14", case_id="joined_values",
                                 key="BRG14/joined_values",
                                 record={"actionPoints": points, "expectedLanguageSemantics": expected})
        menu = next(event for event in events if event["index"] == points["menu_start"]["index"])
        auxiliary = {"clipboard": b"synthetic computed joined text",
                     "ui": {"selected": ["A"], "menuInvocations": [menu["invocationId"]]}}
        observed = {"rootFrameId": "root", "frames": {"root": {"parentFrameId": None}},
                    "actions": events, "finalOutput": {"kind": "Absent", "value": None}}
        return export, {"variantId": "menu.A", "menuSelections": ["A"]}, observed, actions, auxiliary

    def test_each_repeated_empty_yield_must_be_observed_as_empty_text(self):
        semantics.validate_semantics(*self.empty_yield_fixture())
        for ordinal in range(3):
            for value in ("nonempty", None, [], {}, False, 0):
                args = list(self.empty_yield_fixture())
                point = args[0].record["actionPoints"]["empty_yield"]["index"]
                yielded = [event for event in args[2]["actions"] if event["index"] == point]
                yielded[ordinal]["output"] = semantics.json_value(value)
                with self.subTest(iteration=ordinal, value=value), self.assertRaises(observation.FixtureRejected):
                    semantics.validate_semantics(*args)



# Actual public canonical graph specimens, retained byte-for-byte; these
# synthetic control copies are not a native or packet execution.
_PRIVATE_PACKET_ORIGINALS = {'empty': {'canonicalExportSHA256': '2742144b98d358dcdef7930d2a42a387e1b99a74003609d113672b7d9ea378df',
           'canonicalGoStreamSHA256': '1ef6091d31638977b644cc4cef822c62126efeae73ae7dab7c565bf6cd40d7ca',
           'case': 'RP21/static_empty',
           'compileFilename': 'combined-rp21-static_empty.cherri',
           'measureLabel': None,
           'source': 'let items: List<Text> = []\nlet observed = items[0]\nreturn observed\n',
           'sourceSHA256': '61fcb8f795ad9750a8873a3d600628cc597c6e91b7d0c0d8faaa46c183dc8a59',
           'unsignedBytes': 10636,
           'unsignedSHA256': '6078249b6ae1b759abfad6434446f3075f1e2c54a104e63fbdf33ecbf7a33d6e',
           'unsignedZlibBase64': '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'},
 'local': {'canonicalExportSHA256': 'bc08b0302dd979abe06b28f5235fabfb5be7244c32c25b60944049cba1f5543d',
           'canonicalGoStreamSHA256': 'd7b6a0b2ba01cf1c0853ad6d8826f930d9f9ae5d6d0252d4ef885e8fe1f12575',
           'case': 'RP12/snapshot_boundaries/bodies[0]',
           'compileFilename': 'p15-short-circuit.cherri',
           'measureLabel': 'local',
           'source': 'function c01Pair(a:Text,b:Text)->Text{return a}\n'
                     'var value=text("outer")\n'
                     'var other=text("other")\n'
                     'c01Pair(a:value,b:measure("local"){var '
                     'value=text("local");value=text("changed");value})',
           'sourceSHA256': '7e874415a02b27d0db4d72dcfea13d5405b4b9098b05ba8bef9b655af152934a',
           'unsignedBytes': 36724,
           'unsignedSHA256': 'c8a39f01f71aff690cf1c3ff16dbbfe7a5b496a0f47e6e9d2af61bff70a2119e',
           'unsignedZlibBase64': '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'},
 'measure': {'canonicalExportSHA256': '32c412c367c92e42b4bdec03b0b967a21bdf76001d7fcff2d7205d31972d0b72',
             'canonicalGoStreamSHA256': 'd7b6a0b2ba01cf1c0853ad6d8826f930d9f9ae5d6d0252d4ef885e8fe1f12575',
             'case': 'RP12/scalar_snapshots/custom',
             'compileFilename': 'p15-short-circuit.cherri',
             'measureLabel': 'change',
             'source': 'action c01Native(a: Text, b: Text) -> Text {\n'
                       'identifier: "com.example.c01.order"\n'
                       'primary: "b"\n'
                       'bindings: {a: {key: "A", codec: "text"}, b: {key: "B", codec: "text"}}\n'
                       '}\n'
                       'var value=text("P15_C01_INITIAL")\n'
                       'c01Native(a:value,b:measure("change"){value=text("P15_C01_NEW");value})',
             'sourceSHA256': '56608585d123b77e7b047dbdc3c7907598a57a37ebb4d7b0837af88107131f0c',
             'unsignedBytes': 10637,
             'unsignedSHA256': 'e98b4694294af39e7deace69e4d641c730c3aa67b1ef6d2032d783bf45a6fad0',
             'unsignedZlibBase64': 'eNrtWtlu4zYUfZ75CtfPpUUt1FJ4MpBEaWrAk3HHdoI+GbTE2EK0QaInkxb9swL9pP5CaSveZCsSsg2c5snbuYfkvYeHV5a6H79HYesbzfIgiT+0xQ5st2jsJX4Qzz60xyMX6O2PZ++7P+Ev9uj3gdNKwyBnrcHY6vfsVhsIgpmmIRUEPMKtQb83HLU4hyA45+1We85Y+osg3NzcdMgS1fGSaAnMhUGWpDRjt31OBnhAx2d+mw9TsO9N5+z9u64feIy/vute09uzS/cyya6vwuTG9BiH5V1h+fXyZ5JlZPVuG1IR1PNpzIKrgGabaI7MWcbXfRbknZs7dIcUY3RmlDH6nXWFO0w19YBkJKKMr2GXejufImo87uGd3zdjGwaSJUvSgOq4ClAcBQMTqyawdEczRUt0TSjtT2I9ixGfXjGD0Wqih9wDEU1sKE56571Rz+yX1iJsprj79qnzmFP2jWQBmYb0yXJ56fbidLG/5B1MAbog4YLuQvYxBejLgnGicz7mHnKzotGBBPYjy1V9VF3vmEe3acVsihwVI5djd2q4TdOQ8syHwR9kpZIy75q2kNIouaaxyRjx5hGvcVlzwmERLu7qWk7fmvdbUYEfILrZM4iuagPrkmJboq4AiZcbKLy8wBSxBJAiK5bmmjJS8PENfLGZ4qN1XK2Zi6N52JIfL+G9RXxRsZ20TdXtkMnEm9MsCybTMPGuJ1gyIZQMx0aOqkiaayHT0GRkQ1lX+RfuJIgPdv6bjd8rf3uRZXypmDB6Ao650YNPp4vZhAURzSbU9xTR8CWDkqlCFPXVO6qBdEdEmgM0yUZAkbALTIgxkBSMDIQtB+mn7KhPsOlfowO/VMOtqrKMDBECV5chUExoA8syHCCJqmvrNhaRaz624T53Lt9c+gWb7QfU9K3ZPsWjQcMSL6XKm22EZX40KIgfDQq/qkKyKIu2yoVgvTXbp2D1vLWZUnZDaezz3ix/duWIrox0FxoAK5BfpkkQAsPBNlCgKaq6oyJ+TX5cOU9lf2RTgdy6/UriWVkEeyFFzJ/w55b41z6uDKwSZaMmuCyvg49LxiLkuGT//efv5xHs8G7QWmcccSmNuQBDN0uiYo0nXKtKC6k1kUddRrwuJYzj4Gh/NqReEvv5DzkmSZpyrzvl9oxnt2UVnt3Ch6bdtFl7gBO/tmattEHDZPbqOzcoy9hSJRPYuoaBooo20HUVAWzoUBcdZMsQPXvn9ibxE2oRX06aim0YhqgC2bU0oCgmBiaSdICQa8mSq+q2Jv1waR69NGimxgdcNP2P1eglUYd+J9Hq/jUUO0nmL3FPpEHzyaRSXe8H3JE6rQPWettvr9v944TNyy3/dryusHnuozScHQZ8pIvicZLtYyJ3LAjKWgd2RG2Xt8TwK8mLJLskDKfEu96yXJEwp8LxmOE8yZi3YKtefH0q5A1ie97uRLcZPUR9Cm/T+fkimu5msRvEjM5odqaKigK7wvpjBceQkYzZSZgco5ChLKpQ06G2x7OT9xJhlPJF/7agedVTOdWFWuXJTvgoMesxGtkhyXN6/MmejVTNC5ODdsP2BbIFpmkj0JAlGW0GzljghbQeaCVJSElcD1wiuNybAe9HYPszSfN+EF83wPKmtgEqWG1Ekt3WY52IBKHp+xnN83q0m4T8OK3HfaIxNzDPDZokvReRWQNYP/FWbliPLLZZPW6AG5RnME9i2pTxa+DNl5ZcjxySK+4zl3Q6aLT44k+Uetz4a78eFIwWMc0HWeIvKiVcvfk/B3EQLaIKs15bjwH3/awByXD/36nN/eQlU6XjL8/G+42HMG9ekYhdEn4GcF8bUpLtw7eJWFtpV1g993j2H6QZKMI='}}


class CompletePrivateIdentityControls(unittest.TestCase):
    """Synthetic mutations of byte-pinned original public graph specimens."""

    def private_fixture(self, name, seed=1):
        import base64
        import zlib
        row = _PRIVATE_PACKET_ORIGINALS[name]
        compressed = base64.b64decode(row["unsignedZlibBase64"], validate=True)
        stream = zlib.decompressobj()
        raw = stream.decompress(compressed, 128 * 1024 + 1)
        self.assertTrue(stream.eof)
        self.assertEqual(stream.unused_data, b"")
        self.assertEqual(stream.unconsumed_tail, b"")
        self.assertEqual(len(raw), row["unsignedBytes"])
        self.assertEqual(hashlib.sha256(raw).hexdigest(), row["unsignedSHA256"])
        source = row["source"].encode()
        self.assertEqual(hashlib.sha256(source).hexdigest(), row["sourceSHA256"])
        original = plistlib.loads(raw)
        fresh = copy.deepcopy(original)
        actions = original["WFWorkflowActions"]
        replacements = {}
        counter = 0
        for action in actions:
            p = action.get("WFWorkflowActionParameters", {})
            for field in ("UUID", "GroupingIdentifier"):
                value = p.get(field)
                if isinstance(value, str) and value not in replacements:
                    counter += 1
                    replacements[value] = "EEEEEEEE-0000-4000-8000-" + format(seed * 1000 + counter, "012X")
        prefixes = []
        for action in actions:
            p = action.get("WFWorkflowActionParameters", {})
            name_value = p.get("WFVariableName")
            if type(name_value) is str and name_value.startswith("__cherri_block_") and name_value.endswith("_input"):
                prefixes.append(name_value[:-6])
        for index, prefix in enumerate(prefixes):
            next_prefix = "__cherri_block_" + format(seed * 1000 + index + 0xFA0000, "032X")
            replacements[prefix] = next_prefix
            label = row["measureLabel"]
            before_timer = "__cherri_debug_timer_" + hashlib.sha256((label + ":" + prefix).encode()).hexdigest()[:16]
            after_timer = "__cherri_debug_timer_" + hashlib.sha256((label + ":" + next_prefix).encode()).hexdigest()[:16]
            replacements[before_timer] = after_timer

        def replace(value):
            if type(value) is str:
                for before, after in replacements.items():
                    value = value.replace(before, after)
                return value
            if type(value) is dict:
                return {key: replace(item) for key, item in value.items()}
            if type(value) is list:
                return [replace(item) for item in value]
            return value

        fresh = replace(fresh)
        old_name = Path(row["compileFilename"]).stem
        new_name = "Private_Control_" + str(seed)
        for action in fresh["WFWorkflowActions"]:
            p = action.get("WFWorkflowActionParameters", {})
            if action["WFWorkflowActionIdentifier"] == "is.workflow.actions.runworkflow" and p.get("WFWorkflowName") == old_name:
                p["WFWorkflowName"] = new_name
                if "WFWorkflow" in p:
                    self.assertEqual(p["WFWorkflow"], {"isSelf": True, "workflowName": old_name})
                    p["WFWorkflow"]["workflowName"] = new_name
        if fresh.get("WFWorkflowName") == old_name:
            fresh["WFWorkflowName"] = new_name
        return original, fresh, source, old_name, new_name

    def compare_private(self, fixture):
        original, fresh, source, old_name, new_name = fixture
        return cohorts.complete_graph_binding(plistlib.dumps(original), plistlib.dumps(fresh),
                                             source=source, old_name=old_name, new_name=new_name)

    def replace_private(self, value, before, after):
        if type(value) is str:
            return value.replace(before, after)
        if type(value) is dict:
            for key in value:
                value[key] = self.replace_private(value[key], before, after)
        elif type(value) is list:
            for index in range(len(value)):
                value[index] = self.replace_private(value[index], before, after)
        return value

    def private_set(self, document, kind):
        for index, action in enumerate(document["WFWorkflowActions"]):
            if action["WFWorkflowActionIdentifier"] != "is.workflow.actions.setvariable":
                continue
            name = action.get("WFWorkflowActionParameters", {}).get("WFVariableName", "")
            if ((kind == "empty" and "_emptyList_" in name)
                    or (kind == "input" and name.startswith("__cherri_block_") and name.endswith("_input"))
                    or (kind == "local" and name.startswith("__cherri_block_") and name.endswith("_value"))):
                return index, name
        self.fail("required actual original private construction is missing")

    def test_actual_empty_private_name_requires_ordinal_clear_and_producer_uuid(self):
        fixture = self.private_fixture("empty")
        binding = self.compare_private(fixture)
        self.assertEqual(len(binding["privateVariables"]), 1)
        self.assertEqual(binding["measureScopes"], {})
        for fault in ("wrong_producer", "wrong_ordinal", "input_added", "broken_read", "clear_replaced"):
            row = list(self.private_fixture("empty"))
            index, name = self.private_set(row[1], "empty")
            actions = row[1]["WFWorkflowActions"]
            if fault == "wrong_producer":
                self.replace_private(row[1], name, "__cherri_scope_1_emptyList_00000000-0000-4000-8000-000000000099")
            elif fault == "wrong_ordinal":
                self.replace_private(row[1], name, name.replace("__cherri_scope_1_", "__cherri_scope_2_", 1))
            elif fault == "input_added":
                actions[index]["WFWorkflowActionParameters"]["WFInput"] = "injected"
            elif fault == "broken_read":
                actions[index + 1]["WFWorkflowActionParameters"]["WFVariable"]["Value"]["VariableName"] = "unrelated"
            else:
                actions[index - 1]["WFWorkflowActionIdentifier"] = "is.workflow.actions.gettext"
            with self.subTest(fault=fault), self.assertRaises(observation.FixtureRejected):
                self.compare_private(row)

    def test_actual_measure_requires_capture_restore_source_label_and_timer_recipe(self):
        self.assertEqual(len(self.compare_private(self.private_fixture("measure"))["measureScopes"]), 1)
        for fault in ("capture_input", "restore_name", "timer_hash", "timer_label",
                      "stop_missing", "timer_log_edge", "timer_result_edge"):
            row = list(self.private_fixture("measure"))
            index, name = self.private_set(row[1], "input")
            actions = row[1]["WFWorkflowActions"]
            timer = actions[index + 1]["WFWorkflowActionParameters"]["WFVariableName"]
            stop = next(i for i, a in enumerate(actions)
                        if a["WFWorkflowActionIdentifier"] == "is.workflow.actions.gettimebetweendates")
            if fault == "capture_input":
                actions[index]["WFWorkflowActionParameters"]["WFInput"] = "injected"
            elif fault == "restore_name":
                actions[index + 2]["WFWorkflowActionParameters"]["WFVariable"]["Value"]["VariableName"] = "unrelated"
            elif fault in ("timer_hash", "timer_label"):
                replacement = ("__cherri_debug_timer_0000000000000000" if fault == "timer_hash" else
                               "__cherri_debug_timer_" + hashlib.sha256(("different-label:" + name[:-6]).encode()).hexdigest()[:16])
                self.replace_private(row[1], timer, replacement)
            elif fault == "stop_missing":
                del actions[stop]["WFWorkflowActionParameters"]["WFTimeUntilFromDate"]
            elif fault == "timer_log_edge":
                actions[stop + 1]["WFWorkflowActionParameters"]["WFInput"]["Value"]["OutputUUID"] = "00000000-0000-4000-8000-000000000099"
            else:
                actions[stop + 2]["WFWorkflowActionParameters"]["WFVariable"]["Value"]["OutputUUID"] = "00000000-0000-4000-8000-000000000099"
            with self.subTest(fault=fault), self.assertRaises(observation.FixtureRejected):
                self.compare_private(row)

    def test_actual_local_scope_keeps_ordinal_source_name_and_output_ancestry(self):
        self.assertEqual(len(self.compare_private(self.private_fixture("local"))["privateVariables"]), 3)
        for fault in ("ordinal", "source_name", "output_name", "output_producer"):
            row = list(self.private_fixture("local"))
            _, name = self.private_set(row[1], "local")
            if fault in ("ordinal", "source_name"):
                prefix = name[:len("__cherri_block_") + 32]
                replacement = prefix + "_999_value" if fault == "ordinal" else name[:-len("value")] + "undeclared"
                self.replace_private(row[1], name, replacement)
            else:
                changed = False

                def mutate(value):
                    nonlocal changed
                    if type(value) is dict:
                        if not changed and value.get("Type") == "ActionOutput" and value.get("OutputName") == name:
                            value["OutputName" if fault == "output_name" else "OutputUUID"] = (
                                "unrelated_output" if fault == "output_name" else "00000000-0000-4000-8000-000000000099")
                            changed = True
                        for child in value.values():
                            mutate(child)
                    elif type(value) is list:
                        for child in value:
                            mutate(child)

                mutate(row[1])
                self.assertTrue(changed)
            with self.subTest(fault=fault), self.assertRaises(observation.FixtureRejected):
                self.compare_private(row)

    def test_authored_imported_unknown_and_opaque_names_cannot_acquire_aliases(self):
        for fault in ("authored_private", "imported", "ordinary_variable", "opaque_dictionary", "unknown_private"):
            row = list(self.private_fixture("local"))
            _, old_name = self.private_set(row[0], "local")
            _, new_name = self.private_set(row[1], "local")
            if fault == "authored_private":
                row[2] += ("\n// retained authored identity " + old_name).encode()
            elif fault == "imported":
                row[2] = b'#include "native-original"\n' + row[2]
            elif fault == "ordinary_variable":
                # The original outer Variable "other" is source-owned.
                self.replace_private(row[1], "other", "renamed_other")
            elif fault == "unknown_private":
                self.replace_private(row[1], new_name, new_name[:-len("value")] + "unknown")
            else:
                row[0]["OpaqueAuthoredDictionary"] = {"VariableName": old_name, "OutputName": old_name, "WFVariableName": old_name}
                row[1]["OpaqueAuthoredDictionary"] = {"VariableName": new_name, "OutputName": new_name, "WFVariableName": new_name}
            with self.subTest(fault=fault), self.assertRaises(observation.FixtureRejected):
                self.compare_private(row)

    def test_measure_scope_bijection_rejects_a_coherent_duplicate_scope(self):
        first = list(self.private_fixture("measure", 1))
        second_original = self.private_fixture("measure", 2)[1]
        second_fresh = self.private_fixture("measure", 3)[1]
        # A synthetic two-scope comparison assembled from independently renamed
        # copies of the one original specimen. This is not native execution.
        first[0]["WFWorkflowActions"] += second_original["WFWorkflowActions"]
        first[1]["WFWorkflowActions"] += second_fresh["WFWorkflowActions"]
        first[2] += b'\nc01Native(a:value,b:measure("change"){value=text("P15_C01_NEW");value})'
        result = self.compare_private(first)
        self.assertEqual(len(result["measureScopes"]), 2)
        prefixes = list(result["measureScopes"].values())
        before_timer = "__cherri_debug_timer_" + hashlib.sha256(("change:" + prefixes[1]).encode()).hexdigest()[:16]
        after_timer = "__cherri_debug_timer_" + hashlib.sha256(("change:" + prefixes[0]).encode()).hexdigest()[:16]
        self.replace_private(first[1], prefixes[1], prefixes[0])
        self.replace_private(first[1], before_timer, after_timer)
        with self.assertRaises(observation.FixtureRejected):
            self.compare_private(first)

    def test_measure_ownership_ignores_quoted_comments_and_rejects_member_substitution(self):
        source = _PRIVATE_PACKET_ORIGINALS["measure"]["source"].encode()
        owned = cohorts._private_source_measures(source)
        self.assertIsNotNone(owned)
        self.assertEqual([row["label"] for row in owned], ["change"])
        for suffix in (b'\n// measure("invented"){var forged=1;forged}',
                       b'\n/* measure("invented"){var forged=1;forged} */',
                       b'\ntext("measure(\\"invented\\"){var forged=1;forged}")'):
            self.assertEqual(cohorts._private_source_measures(source + suffix), owned)
        self.assertIsNone(cohorts._private_source_measures(source.replace(b'measure("change")', b'borrowed.measure("change")')))
        self.assertIsNone(cohorts._private_source_measures(source.replace(b'measure("change")', b'measure(value)')))


if __name__ == "__main__":
    unittest.main()
