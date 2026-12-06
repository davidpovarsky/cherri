#!/usr/bin/env python3
"""Unit qualification only: no Apple process, simulator, UI or import is executed.

The two-alias fixture below transcribes the retained original observation; all
other receipts, products, AX nodes and PNGs created here are deliberately
synthetic UNIT_TEST_ONLY contract cases, never product execution evidence.
"""
import copy
from contextlib import contextmanager
import hashlib
import json
from pathlib import Path
import plistlib
import struct
import sys
import tempfile
import unittest
from unittest import mock
import zlib
sys.dont_write_bytecode = True

import assemble_owned_editor_capture as assembly
import capture_bound_editor as capture
from capture_contract import pin, safe_environment, read_json

PREFIX = "tools/inspector-owned-capture/"
NONCE = "owned-editor-" + "a" * 32
PROOF_SHA = "7" * 64


def encoded(value):
    return (json.dumps(value, ensure_ascii=False, indent=2, sort_keys=True) + "\n").encode()


def save(path, value):
    path.write_bytes(encoded(value))
    return pin(path)


def png(red):
    # A real valid tiny PNG for byte/viewport unit guards, never an Apple image.
    def chunk(kind, body):
        return struct.pack(">I", len(body)) + kind + body + struct.pack(">I", zlib.crc32(kind + body) & 0xffffffff)
    return (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", 2, 2, 8, 2, 0, 0, 0))
            + chunk(b"IDAT", zlib.compress((b"\0" + bytes((red, 0, 0)) * 2) * 2))
            + chunk(b"IEND", b""))


def selection(stage="initial"):
    # Original retained AX snapshot SHA6900ca1f...; physical record binding is
    # separate. These two aliases had the same frame, only queryIndex0 hittable.
    return {"schema": "cherri-owned-current-cell-selection/1", "stage": stage,
            "fixture": capture.FIXTURE, "nativeRecordUUID": capture.stored.UUID,
            "verificationSHA256": PROOF_SHA, "hittableIndices": [0],
            "candidates": [
                {"queryIndex": 0, "exists": True, "hittable": True,
                 "label": capture.FIXTURE + ", No actions",
                 "frame": {"x": 16, "y": 144, "width": 248, "height": 112}},
                {"queryIndex": 1, "exists": True, "hittable": False,
                 "label": capture.FIXTURE + ", No actions",
                 "frame": {"x": 16, "y": 144, "width": 248, "height": 112}},
            ]}


class BoundEditorContractTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.root = assembly.ROOT
        cls.contract = assembly.source_contract(cls.root)
        evidence = cls.root.parent / "evidence"
        evidence.mkdir(exist_ok=True)
        cls.temporary = tempfile.TemporaryDirectory(prefix="unit-bound-editor-", dir=evidence)
        cls.base = Path(cls.temporary.name).resolve()
        cls.build_dir = cls.base / "build"
        cls.build_dir.mkdir()
        cls.assembled = assembly.prepare_project(cls.root, cls.build_dir / "assembly")
        save(cls.build_dir / "source-contract.original.json", cls.contract)
        cls.products_root = cls.build_dir / "DerivedData/Build/Products"
        app = cls.products_root / "Debug-iphonesimulator/UNIT_TEST_ONLY.app"
        app.mkdir(parents=True)
        (app / "unit-product").write_bytes(b"UNIT_TEST_ONLY_NOT_AN_APP_EXECUTABLE\n")
        (app / "Info.plist").write_bytes(plistlib.dumps({"UnitTestOnly": True}))
        cls.spec = cls.products_root / "UNIT_TEST_ONLY.xctestrun"
        cls.spec.write_bytes(plistlib.dumps({"UnitTestOnly": True}))
        cls.streams = []
        for name in ("build.stdout.log", "build.stderr.log"):
            path = cls.build_dir / name
            path.write_bytes(b"UNIT_TEST_ONLY_NO_XCODE_INVOCATION\n")
            cls.streams.append(pin(path))
        project = Path(cls.assembled["project"])
        cls.process = {"unitTestOnly": True,
            "command": capture.build_arguments(project, cls.build_dir / "DerivedData",
                                                cls.build_dir / "Build.xcresult"),
            "exitCode": 0, "timedOut": False, "parentReaped": True,
            "timeoutSeconds": 180, "streams": cls.streams}
        save(cls.build_dir / "build.process.json", cls.process)
        save(cls.build_dir / "source-after.original.json",
             {"sourceCommit": cls.contract["sourceCommit"], "sourceUnchanged": True,
              "changed": [], "sourceMembers": 427})
        cls.built = {"unitTestOnly": True, "schema": "cherri-owned-editor-build/1",
            "status": "BUILD_PASS", "sourceCommit": cls.contract["sourceCommit"],
            "sourceContract": pin(cls.build_dir / "source-contract.original.json"),
            "assembly": pin(cls.build_dir / "assembly/assembly.original.json"),
            "xctestrun": pin(cls.spec),
            "products": [pin(path) for path in sorted(app.rglob("*")) if path.is_file()],
            "process": pin(cls.build_dir / "build.process.json"),
            "originalPrefixSHA256": assembly.ORIGINAL_SHA,
            "generatedUnitSHA256": cls.assembled["composition"]["generatedUnitSHA256"],
            "originalQASourceChanged": False, "newHarnessIdentity": True,
            "uiExecuted": False, "workflowExecuted": False}
        cls.build_path = cls.build_dir / "build-receipt.original.json"
        save(cls.build_path, cls.built)
        cls.capture_dir = cls.base / "capture"
        cls.capture_dir.mkdir()
        cls.ui = cls.capture_dir / "editor"
        cls.ui.mkdir()
        cls.make_observation(cls.ui)
        cls.proof = pin(cls.ui / "verification-packet.original.json")
        # The two selection records are new synthetic unit envelopes using the
        # retained alias geometry; their digest binds this unit proof only.
        for stage in ("initial", "before-navigation"):
            data = selection(stage)
            data["verificationSHA256"] = cls.proof["sha256"]
            save(cls.ui / (stage + "-selection.json"), data)
        state = read_json(cls.ui / "owned-editor-state.json")
        state["verificationSHA256"] = cls.proof["sha256"]
        save(cls.ui / "owned-editor-state.json", state)
        process = {"unitTestOnly": True,
            "command": capture.capture_arguments(cls.spec, cls.capture_dir / "Capture.xcresult"),
            "parentReaped": True, "timedOut": False, "exitCode": 0,
            "explicitTestEnvironment": capture.owned_environment(
                cls.ui, NONCE, cls.contract["sourceCommit"], cls.proof)}
        save(cls.capture_dir / "capture.process.json", process)
        cls.captured = {"unitTestOnly": True, "schema": "cherri-owned-editor-capture/1",
            "status": "OBSERVED_CAPTURE_COMPLETE", "sourceCommit": cls.contract["sourceCommit"],
            "runNonce": NONCE, "editorDirectory": str(cls.ui), "verification": cls.proof,
            "buildReceipt": pin(cls.build_path),
            "captureProcess": pin(cls.capture_dir / "capture.process.json"),
            "captureArtifacts": {path.name: pin(path) for path in sorted(cls.ui.iterdir())},
            "originalImportAccepted": False, "workflowExecuted": False, "formalAcceptanceGranted": False}
        cls.capture_path = cls.capture_dir / "capture-receipt.original.json"
        save(cls.capture_path, cls.captured)

    @classmethod
    def tearDownClass(cls):
        cls.temporary.cleanup()

    @classmethod
    def make_observation(cls, ui):
        # Synthetic guard inputs. No real UI acceptance is derived from these.
        save(ui / "verification-packet.original.json", {"unitTestOnly": True, "notNativeEvidence": True})
        tree, shots = [], []
        for page in (1, 2):
            numbers = range(1, 15) if page == 1 else range(15, 29)
            nodes = [{"sourceScreenIndex": page, "nodeIndex": index, "visible": True,
                      "label": "ANCHOR_CARD_%02d" % number, "value": None}
                     for index, number in enumerate(numbers)]
            if page == 2:
                nodes.append({"sourceScreenIndex": page, "nodeIndex": 14,
                              "visible": True, "label": "ANCHOR_RTL_01 שלום", "value": None})
            tree.extend(nodes)
            image = ui / ("page-%04d.png" % page)
            image.write_bytes(png(page))
            shots.append({"pageIndex": page, "fileName": image.name,
                          "imageSha256": pin(image)["sha256"], "viewportWidth": 2,
                          "viewportHeight": 2, "visibleNodeCount": len(nodes),
                          "visibleLabelFrameDigest": hashlib.sha256(str(page).encode()).hexdigest()})
        save(ui / "editor-tree.json", tree)
        save(ui / "screenshots-manifest.json", shots)
        coverage = {"runId": NONCE, "expectedShortcutName": capture.FIXTURE,
                    "runtimeTriggerDispatched": False, "runtimeCallbackObservedInUI": False,
                    "captureStatus": "EDITOR_CAPTURE_COMPLETE", "totalPagesCaptured": 2}
        for key in ("axTreePersisted", "shortcutLaunched", "shortcutForegroundVerified",
                    "shortcutExistsInLibrary", "editorOpened", "editorIdentityVerified", "scrollContainerFound"):
            coverage[key] = True
        save(ui / "editor-action-coverage.json", coverage)
        save(ui / "owned-editor-state.json",
             {"schema": "cherri-owned-bound-editor-observation/1", "deviceUdid": capture.DEVICE,
              "fixture": capture.FIXTURE, "nativeRecordUUID": capture.stored.UUID,
              "runNonce": NONCE, "captureSourceCommit": cls.contract["sourceCommit"],
              "verificationSHA256": PROOF_SHA, "originalImportAccepted": False,
              "workflowExecuted": False, "formalAcceptanceGranted": False,
              "expectedGraphIsNotObservedAX": True, "observedNativeActionCount": None,
              "missingAnchors": [], "rtlAnchorObserved": True,
              "status": "OBSERVED_EDITOR_ANCHORS_COMPLETE", "observedEditor": True,
              "capturedPages": 2, "observedNodeCount": len(tree)})

    def check_build(self, value=None):
        return capture.validate_build_receipt(value or self.built, self.build_path, self.contract, self.root)

    def check_capture(self):
        return capture.validate_owned_capture(self.ui, nonce=NONCE,
            source=self.contract["sourceCommit"], proof_sha=self.proof["sha256"])

    def altered_file(self, path, value):
        @contextmanager
        def change():
            original = path.read_bytes()
            try:
                path.write_bytes(value if type(value) is bytes else encoded(value))
                yield
            finally:
                path.write_bytes(original)
        return change()

    def test_original_prefix_and_collector_are_byte_identical(self):
        original = (self.root / assembly.ORIGINAL_FILE).read_bytes()
        extension = (self.root / PREFIX / "owned_editor_capture_extension.swift").read_bytes()
        unit, composition = assembly.assembled_unit(original, extension, self.contract["sourceCommit"])
        self.assertEqual(unit[:len(original)], original)
        body = assembly.original_collector(original)
        self.assertEqual(hashlib.sha256(body).hexdigest(), assembly.COLLECTOR_SHA)
        self.assertEqual(unit[len(original):].count(body), 1)
        self.assertFalse(composition["originalTest02Changed"])
        self.assertTrue(composition["newHarnessIdentityRequired"])
        self.assertNotIn(assembly.COMMIT_TOKEN.encode(), unit)
        self.assertNotIn(assembly.COLLECTOR_TOKEN.encode(), unit)

    def test_original_mutation_and_ambiguous_assembly_are_rejected(self):
        original = (self.root / assembly.ORIGINAL_FILE).read_bytes()
        extension = (self.root / PREFIX / "owned_editor_capture_extension.swift").read_bytes()
        cases = [(original + b"\n", extension, self.contract["sourceCommit"]),
                 (original, extension + assembly.COLLECTOR_TOKEN.encode(), self.contract["sourceCommit"]),
                 (original, extension.replace(assembly.COMMIT_TOKEN.encode(), b"absent"), self.contract["sourceCommit"]),
                 (original, extension, "bad-commit")]
        for inputs in cases:
            with self.subTest(case=cases.index(inputs)), self.assertRaises(ValueError):
                assembly.assembled_unit(*inputs)

    def test_actual_child_contract_closes_five_source_paths(self):
        self.assertNotEqual(self.contract["sourceCommit"], assembly.BASE)
        self.assertEqual(len(self.contract["originalQA"]), 409)
        self.assertEqual(len(self.contract["inheritedOwned"]), 13)
        self.assertEqual(set(self.contract["owned"]), {PREFIX + name for name in assembly.OWN_FILES})
        self.assertEqual(len(self.contract["owned"]), 5)

    def test_launch_environment_strips_inherited_runtime_requests(self):
        extra = capture.owned_environment(self.ui, NONCE, self.contract["sourceCommit"], self.proof)
        actual = safe_environment({"CHERRI_RUN": "true", "TEST_RUNNER_CHERRI_QA_EXPECT_RUNTIME_RUN": "true",
                                   "SIMCTL_CHILD_CHERRI_RUN": "true", "PATH": "/unit-only"}, extra)
        self.assertNotIn("CHERRI_RUN", actual)
        self.assertNotIn("SIMCTL_CHILD_CHERRI_RUN", actual)
        self.assertEqual(actual["TEST_RUNNER_CHERRI_QA_EXPECT_RUNTIME_RUN"], "false")
        self.assertEqual(actual["TEST_RUNNER_CHERRI_QA_EXPECT_SIGNED_IMPORT"], "false")
        self.assertEqual(actual["TEST_RUNNER_CHERRI_QA_DEFER_RUNTIME_TO_PHASE4B"], "true")
        self.assertEqual(actual["TEST_RUNNER_CHERRI_QA_MAX_EDITOR_PAGES"], "16")

    def test_nonce_source_proof_hash_and_path_guards(self):
        cases = [(self.ui, "old-import", self.contract["sourceCommit"], self.proof),
                 (self.ui, NONCE, "bad", self.proof),
                 (self.ui, NONCE, self.contract["sourceCommit"], {**self.proof, "sha256": "0" * 64}),
                 (self.base, NONCE, self.contract["sourceCommit"], self.proof)]
        for args in cases:
            with self.subTest(case=cases.index(args)), self.assertRaises(ValueError):
                capture.owned_environment(*args)

    def test_native_arguments_select_only_distinct_owned_entrypoint(self):
        args = capture.capture_arguments(self.spec, self.base / "Unit.xcresult")
        selected = [item for item in args if item.startswith("-only-testing:")]
        self.assertEqual(selected, ["-only-testing:" + capture.TEST])
        self.assertIn("platform=iOS Simulator,id=" + capture.DEVICE, args)
        self.assertNotIn("test02_", " ".join(args))
        self.assertNotIn("openurl", args)
        build = capture.build_arguments(self.base / "Project", self.base / "Derived", self.base / "Build.xcresult")
        self.assertEqual(build[build.index("-jobs") + 1], "1")
        self.assertIn("CODE_SIGNING_ALLOWED=NO", build)

    def test_retained_two_aliases_select_one_current_hittable_cell(self):
        result = capture.validate_selection(selection(), stage="initial", proof_sha=PROOF_SHA)
        self.assertEqual(result["selectedQueryIndex"], 0)
        self.assertEqual(result["observedAliasCount"], 2)
        self.assertTrue(result["doesNotReclassifyOriginalAmbiguousImport"])

    def test_zero_or_multiple_hittable_aliases_fail_closed(self):
        for indices in ([], [0, 1]):
            data = selection()
            for index, row in enumerate(data["candidates"]):
                row["hittable"] = index in indices
            data["hittableIndices"] = indices
            with self.subTest(indices=indices), self.assertRaisesRegex(ValueError, "SELECTION_HITTABLE_NOT_UNIQUE"):
                capture.validate_selection(data, stage="initial", proof_sha=PROOF_SHA)

    def test_selection_identity_and_geometry_are_strict(self):
        mutations = [
            lambda d: d["candidates"][0].update(queryIndex=True),
            lambda d: d["candidates"][1].update(queryIndex=0),
            lambda d: d["candidates"][0].update(exists=False),
            lambda d: d["candidates"][0]["frame"].update(width=0),
            lambda d: d["candidates"][0]["frame"].update(x=float("nan")),
            lambda d: d["candidates"][0]["frame"].update(width=True),
            lambda d: d["candidates"][0].update(label=capture.FIXTURE + "-another"),
            lambda d: d.update(hittableIndices=[False]),
        ]
        for number, change in enumerate(mutations):
            data = selection(); change(data)
            with self.subTest(case=number), self.assertRaises(ValueError):
                capture.validate_selection(data, stage="initial", proof_sha=PROOF_SHA)

    def test_selection_cannot_adopt_another_record_or_stage(self):
        for key, value in (("nativeRecordUUID", "other"), ("fixture", "other"),
                           ("verificationSHA256", "0" * 64), ("stage", "before-navigation")):
            data = selection(); data[key] = value
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, "SELECTION_CONTEXT"):
                capture.validate_selection(data, stage="initial", proof_sha=PROOF_SHA)

    def test_build_chain_requires_new_harness_and_exact_source(self):
        self.assertEqual(self.check_build(), self.spec)
        for key, value in (("sourceCommit", assembly.BASE), ("newHarnessIdentity", False),
                           ("originalQASourceChanged", True), ("uiExecuted", True),
                           ("workflowExecuted", True), ("status", "FAILED")):
            data = copy.deepcopy(self.built); data[key] = value
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, "OWNED_BUILD_BINDING"):
                self.check_build(data)

    def test_build_product_and_spec_tampering_are_refused(self):
        for path in (self.spec, Path(self.built["products"][0]["path"])):
            with self.subTest(path=path.name), self.altered_file(path, b"UNIT_TAMPERED"), self.assertRaises(ValueError):
                self.check_build()
        data = copy.deepcopy(self.built); data["products"] = data["products"][:-1]
        with self.assertRaisesRegex(ValueError, "OWNED_PRODUCT_INVENTORY_CHANGED"):
            self.check_build(data)

    def test_generated_unit_and_composition_are_bound(self):
        generated = Path(self.assembled["generatedFiles"]["UITests/CherriSimulatorQAUITests.swift"]["path"])
        with self.altered_file(generated, generated.read_bytes() + b"\n"), self.assertRaises(ValueError):
            self.check_build()
        data = copy.deepcopy(self.built); data["generatedUnitSHA256"] = "0" * 64
        with self.assertRaisesRegex(ValueError, "OWNED_ASSEMBLY_COMPOSITION"):
            self.check_build(data)

    def test_failed_or_unreaped_build_cannot_be_adopted(self):
        path = self.build_dir / "build.process.json"
        for key, value in (("exitCode", 65), ("exitCode", False), ("timedOut", True),
                           ("parentReaped", False), ("timeoutSeconds", 240),
                           ("command", ["xcodebuild", "test"])):
            process = copy.deepcopy(self.process); process[key] = value
            with self.subTest(key=key, value=value), self.altered_file(path, process):
                data = copy.deepcopy(self.built); data["process"] = pin(path)
                with self.assertRaisesRegex(ValueError, "OWNED_BUILD_PROCESS_BINDING"):
                    self.check_build(data)
        after = self.build_dir / "source-after.original.json"
        changed = read_json(after); changed["sourceUnchanged"] = False
        with self.altered_file(after, changed), self.assertRaisesRegex(ValueError, "OWNED_BUILD_SOURCE_AFTER"):
            self.check_build()

    def test_ax_anchor_observation_never_promotes_expected_action_count(self):
        result = self.check_capture()
        self.assertEqual(result["observedAnchorCount"], 28)
        self.assertEqual(result["expectedCompiledActions"], 44)
        self.assertIsNone(result["observedNativeActionCount"])
        self.assertFalse(result["originalImportAccepted"])
        self.assertEqual(result["mappingAcceptance"], "DEFERRED_TO_UNCHANGED_INSPECTOR")

    def test_missing_or_invisible_middle_anchor_is_not_reconstructed(self):
        path = self.ui / "editor-tree.json"
        for invisible in (False, True):
            tree = read_json(path)
            node = next(n for n in tree if n.get("label") == "ANCHOR_CARD_15")
            node["label"] = "UNIT_MISSING_ANCHOR"
            # Keep existing page counts intact; this is an additional completeness
            # assertion beyond the unchanged collector's first/last anchors.
            if invisible:
                node["value"] = "ANCHOR_CARD_15"
                node["visible"] = False
            state_path = self.ui / "owned-editor-state.json"
            state = read_json(state_path); state["missingAnchors"] = ["ANCHOR_CARD_15"]
            shots_path = self.ui / "screenshots-manifest.json"
            shots = read_json(shots_path)
            if invisible:
                shots[1]["visibleNodeCount"] -= 1
            with self.subTest(invisible=invisible), self.altered_file(path, tree), self.altered_file(state_path, state), self.altered_file(shots_path, shots):
                with self.assertRaisesRegex(ValueError, "OWNED_ANCHORS_INCOMPLETE"):
                    self.check_capture()

    def test_native_count_runtime_and_formal_acceptance_overclaims_fail(self):
        path = self.ui / "owned-editor-state.json"
        for key, value in (("observedNativeActionCount", 44), ("workflowExecuted", True),
                           ("formalAcceptanceGranted", True), ("originalImportAccepted", True),
                           ("expectedGraphIsNotObservedAX", False)):
            state = read_json(path); state[key] = value
            with self.subTest(key=key), self.altered_file(path, state), self.assertRaisesRegex(ValueError, "OWNED_OBSERVATION_OVERCLAIM"):
                self.check_capture()

    def test_capture_custody_binds_run_proof_products_and_directory(self):
        ui, nonce = capture.bound_capture_artifacts(self.captured, self.capture_path, self.root, self.contract)
        self.assertEqual((ui, nonce), (self.ui, NONCE))
        for key, value in (("runNonce", "owned-editor-" + "b" * 32),
                           ("editorDirectory", str(self.base)), ("sourceCommit", assembly.BASE),
                           ("verification", {**self.proof, "sha256": "0" * 64})):
            data = copy.deepcopy(self.captured); data[key] = value
            with self.subTest(key=key), self.assertRaises(ValueError):
                capture.bound_capture_artifacts(data, self.capture_path, self.root, self.contract)

    def test_capture_artifact_bytes_and_image_manifest_are_pinned(self):
        tree = self.ui / "editor-tree.json"
        with self.altered_file(tree, b"[]"), self.assertRaises(ValueError):
            capture.bound_capture_artifacts(self.captured, self.capture_path, self.root, self.contract)
        shots_path = self.ui / "screenshots-manifest.json"
        shots = read_json(shots_path); shots[0]["imageSha256"] = "0" * 64
        with self.altered_file(shots_path, shots):
            data = copy.deepcopy(self.captured); data["captureArtifacts"][shots_path.name] = pin(shots_path)
            with self.assertRaisesRegex(ValueError, "OWNED_CAPTURE_IMAGE_CHANGED"):
                capture.bound_capture_artifacts(data, self.capture_path, self.root, self.contract)

    def test_xctest_failure_preserves_observation_but_never_succeeds(self):
        # Only the OS/native boundary is mocked. Real capture orchestration and
        # real guard validation must keep exit65 as failure despite complete
        # synthetic guard data. This is NOT an XCTest/native execution.
        out = self.base / "failed-unit-capture"; out.mkdir()
        outcome = {"succeeded": False}
        @contextmanager
        def phase(*args):
            yield self.contract, outcome
        def proof(directory, ui, ignored):
            for path in self.ui.iterdir():
                (ui / path.name).write_bytes(path.read_bytes())
            return pin(ui / "verification-packet.original.json")
        def run(argv, directory, label, timeout, **kwargs):
            process = {"unitTestOnly": True, "command": argv, "exitCode": 65, "parentReaped": True}
            save(directory / "capture.process.json", process)
            return process, ""
        with mock.patch.object(capture, "owned_phase", phase), mock.patch.object(capture, "device_identity", return_value={"unitTestOnly": True}), mock.patch.object(capture, "qualify_current_packet", proof), mock.patch.object(capture, "run_process", run):
            result = capture.capture(self.root, out, NONCE, self.base / "unused-capacity",
                                     self.build_path, self.base / "unused-native")
        self.assertEqual(result["status"], "FAILED")
        self.assertEqual(result["error"], "OWNED_CAPTURE_XCTEST_FAILED")
        self.assertEqual(result["xctestExitCode"], 65)
        self.assertIn("observation", result)
        self.assertFalse(outcome["succeeded"])
        self.assertEqual(read_json(out / "capture-receipt.original.json")["status"], "FAILED")


if __name__ == "__main__":
    unittest.main(verbosity=2)
