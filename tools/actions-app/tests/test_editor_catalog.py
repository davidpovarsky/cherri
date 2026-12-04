#!/usr/bin/env python3
"""Shared-producer/editor-resource controls; no compiler or native execution."""
from __future__ import annotations

import base64
import hashlib
import importlib.util
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest


ROOT = Path(__file__).resolve().parents[3]
SCRIPT = ROOT / "ios/scripts/build_actions_provider_catalog.py"
spec = importlib.util.spec_from_file_location("actions_editor_export_test_subject", SCRIPT)
EXPORT = importlib.util.module_from_spec(spec)
spec.loader.exec_module(EXPORT)


class ActionsEditorCatalogTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.adapter = EXPORT.load_adapter(ROOT)
        cls.shared = cls.adapter.catalog(cls.adapter.load_authoring_source())
        cls.projected = EXPORT.payload(ROOT)

    def temporary_root(self):
        directory = tempfile.TemporaryDirectory(prefix="cherri-editor-catalog-")
        self.addCleanup(directory.cleanup)
        root = Path(directory.name)
        for relative in EXPORT.INPUTS:
            target = root / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(ROOT / relative, target)
        return root

    def test_resource_is_exact_deterministic_shared_projection(self):
        first = EXPORT.render(ROOT)
        self.assertEqual(first, EXPORT.render(ROOT))
        self.assertEqual(first, (ROOT / EXPORT.RESOURCE).read_bytes())
        envelope = json.loads(first)
        body = base64.b64decode(envelope["payloadBase64"], validate=True)
        self.assertEqual(hashlib.sha256(body).hexdigest(), envelope["payloadSHA256"])
        self.assertEqual(json.loads(body), self.projected)

    def test_complete_inventory_and_metadata_are_preserved(self):
        for field in ("count", "parameterCount", "descriptorSourceCount", "discoveryOnlyCount"):
            self.assertEqual(self.projected[field], self.shared[field])
        expected_ids = [
            row.get("shortcutActionIdentifier")
            or row["metadataContainerBundleIdentifier"] + ":" + row["intentIdentifier"]
            for row in self.shared["actions"]
        ]
        self.assertGreater(len(expected_ids), 0)
        self.assertEqual([row["id"] for row in self.projected["actions"]], expected_ids)
        self.assertEqual(len(set(expected_ids)), self.projected["count"])
        for original, projected in zip(self.shared["actions"], self.projected["actions"]):
            for field in ("title", "description", "availability", "authoringStatus"):
                self.assertEqual(projected[field], original[field])
            self.assertEqual(projected["parameterCount"], len(original["parameters"]))

    def test_default_resource_contains_no_activation_or_native_claim(self):
        self.assertFalse(self.projected["providerActivationIncluded"])
        self.assertFalse(self.projected["nativeRuntimeVerified"])
        self.assertTrue(all(row["canInsert"] is False for row in self.projected["actions"]))
        self.assertNotIn("observedAt", self.projected)
        self.assertNotIn("installed", self.projected)
        self.assertNotIn("appBundle", self.projected)

    def test_unknown_and_parameterized_rows_have_no_declarations(self):
        unknown = [row for row in self.projected["actions"] if row["authoringStatus"] == "NEEDS_NATIVE_DESCRIPTOR_EVIDENCE"]
        self.assertEqual(len(unknown), self.shared["discoveryOnlyCount"])
        for row in self.projected["actions"]:
            if row["authoringStatus"] != "DESCRIPTOR_ONLY_CALL":
                self.assertEqual(row["declarations"], {})
            if row in unknown:
                self.assertIsNone(row["shortcutActionIdentifier"])
                self.assertIsNone(row["cherriName"])

    def test_templates_are_exact_original_library_in_both_dialects(self):
        originals = {row["shortcutActionIdentifier"]: row for row in self.adapter.load_authoring_source()}
        expected = {
            identifier for identifier, source in originals.items()
            if not source["parameters"] and EXPORT.template_target(self.adapter, source) is not None
        }
        self.assertGreater(len(expected), 0)
        self.assertEqual(len(originals), self.shared["descriptorSourceCount"])
        observed = set()
        for row in self.projected["actions"]:
            if not row["declarations"]:
                continue
            observed.add(row["shortcutActionIdentifier"])
            source = originals[row["shortcutActionIdentifier"]]
            target = EXPORT.template_target(self.adapter, source)
            self.assertIsNotNone(target)
            self.assertEqual(set(target), {"platform", "osVersion"})
            self.assertTrue(self.adapter.available(source, **{"platform": target["platform"], "os_version": target["osVersion"]}))
            for mode in ("legacy", "v2"):
                self.assertEqual(row["declarations"][mode], self.adapter.library([source], target, mode))
        self.assertEqual(observed, expected)

    def test_optional_installation_flag_is_preserved_as_absent(self):
        row = next(row for row in self.projected["actions"] if row["cherriName"] == "appActionsIsOnline")
        self.assertTrue(row["declarations"])
        self.assertTrue(all("ActionRequiresAppInstallation" not in value for value in row["declarations"].values()))

    def test_template_witness_does_not_override_ios_availability(self):
        original = next(row for row in self.adapter.load_authoring_source()
                        if row["shortcutActionIdentifier"].endswith(".GetDefaultPrinter"))
        target = EXPORT.template_target(self.adapter, original)
        self.assertIsNotNone(target)
        self.assertFalse(self.adapter.available(original, "ios", "27.0"))
        projected = next(row for row in self.projected["actions"] if row["shortcutActionIdentifier"] == original["shortcutActionIdentifier"])
        self.assertEqual(projected["availability"], original["availability"])
        self.assertFalse(projected["canInsert"])

    def test_unavailable_metadata_does_not_get_a_template_target(self):
        row = {"availability": {"LNPlatformNameWildcard": {"introducedVersion": "*", "obsoletedVersion": "*"}}}
        self.assertIsNone(EXPORT.template_target(self.adapter, row))
        self.assertIsNone(EXPORT.template_target(self.adapter, {"availability": {}}))

    def test_shared_data_corruption_is_refused_before_projection(self):
        root = self.temporary_root()
        data = root / EXPORT.INPUTS[2]
        data.write_bytes(data.read_bytes() + b" ")
        with self.assertRaisesRegex(ValueError, "discovery differs"):
            EXPORT.render(root)

    def test_current_producer_bytes_are_part_of_the_resource_identity(self):
        root = self.temporary_root()
        producer = root / EXPORT.INPUTS[0]
        producer.write_bytes(producer.read_bytes() + b"\n# Source identity control.\n")
        changed = EXPORT.payload(root)
        self.assertEqual(changed["actions"], self.projected["actions"])
        self.assertNotEqual(changed["sourceInputs"][EXPORT.INPUTS[0]], self.projected["sourceInputs"][EXPORT.INPUTS[0]])
        self.assertNotEqual(EXPORT.render(root), EXPORT.render(ROOT))

    def test_verifier_refuses_a_stale_resource_without_rewriting_it(self):
        data = EXPORT.render(ROOT) + b" "
        with self.assertRaisesRegex(ValueError, "differs"):
            EXPORT.verify(data, ROOT)
        self.assertTrue(data.endswith(b" "))

    def test_real_verify_cli_works_outside_repository_and_fails_closed(self):
        with tempfile.TemporaryDirectory(prefix="cherri-editor-cli-") as directory:
            output = Path(directory) / "catalog.json"
            valid = (ROOT / EXPORT.RESOURCE).read_bytes()
            output.write_bytes(valid)
            command = [sys.executable, "-I", "-B", str(SCRIPT), "--verify-output", "--output", str(output)]
            passed = subprocess.run(command, cwd=directory, capture_output=True, timeout=10)
            self.assertEqual(passed.returncode, 0, passed.stderr.decode())
            self.assertEqual(output.read_bytes(), valid)
            output.write_bytes(valid + b" ")
            refused = subprocess.run(command, cwd=directory, capture_output=True, timeout=10)
            self.assertNotEqual(refused.returncode, 0)
            self.assertEqual(output.read_bytes(), valid + b" ")


if __name__ == "__main__":
    unittest.main()
