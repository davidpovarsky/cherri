"""Synthetic selector controls, never actual B01 publication or acceptance."""

import argparse
import copy
import importlib.util
import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest import mock

SPEC = importlib.util.spec_from_file_location(
    "prepare_baseline_context", Path(__file__).with_name("prepare_baseline_context.py"))
selector = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(selector)


class BaselineContextSelectorTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name).resolve()
        # Only the production Oracle location prefix is replaced for synthetic
        # controls; source-directory and no-follow filesystem checks stay real.
        source_prefix = mock.patch.object(selector, "SOURCE_ROOT", selector.PurePosixPath(str(self.root)))
        source_prefix.start()
        self.addCleanup(source_prefix.stop)
        self.source = self.root / "source"
        self.source.mkdir()
        self.evidence = self.root / "originals"
        self.evidence.mkdir()
        self.locators = self.root / "receipt-locators.json"
        self.publication_path = self.evidence / "result.original.json"
        self.args = argparse.Namespace(
            publication=str(self.publication_path), publication_sha256="",
            receipt_locators=str(self.locators), receipt_locators_sha256="",
            evidence_root=str(self.evidence),
            source_directory=str(self.source),
            base_sha="a" * 40, source_sha="b" * 40, source_tree="c" * 40,
            local_ref="refs/heads/agent/synthetic-local",
            published_ref="refs/heads/agent/synthetic-published",
            output_directory=str(self.root / "context"))
        self.receipts = {}
        self.publication = {
            "schema": "cherri-oracle-atomic-create-only-publication/1",
            "status": "PUBLISHED_REMOTE_VERIFIED", "sourceCommit": self.args.source_sha,
            "sourceTree": self.args.source_tree, "sourceDirectory": self.args.source_directory,
            "localRef": self.args.local_ref, "ref": self.args.published_ref,
            "processes": [], "syntheticControlOnly": True,
        }
        for label in selector.LABELS:
            step = {"label": label, "exitCode": 2 if label == "09-destination-before" else 0,
                    "elapsedSeconds": 0.01, "syntheticControlOnly": True}
            for stream in ("stdout", "stderr"):
                path = self.evidence / (label + "." + stream)
                data = (label + " synthetic original\n").encode() if stream == "stdout" else b""
                path.write_bytes(data)
                step[stream] = dict(selector.pin(data), path=str(path))
            receipt = self.evidence / (label + ".receipt.json")
            receipt.write_bytes(selector.encoded(step))
            self.receipts[label] = str(receipt)
            self.publication["processes"].append(step)
        self.repin()

    def repin(self):
        self.publication_path.write_bytes(selector.encoded(self.publication))
        self.locators.write_bytes(selector.encoded(self.receipts))
        self.args.publication_sha256 = selector.digest(self.publication_path.read_bytes())
        self.args.receipt_locators_sha256 = selector.digest(self.locators.read_bytes())

    def assertRejected(self):
        with self.assertRaises((selector.ContextError, OSError, ValueError, TypeError)):
            selector.prepare(self.args)
        self.assertFalse(Path(self.args.output_directory).exists())

    def test_selects_exact_bytes_and_never_claims_acceptance(self):
        before = {p.name: p.read_bytes() for p in self.evidence.iterdir()}
        result = selector.prepare(self.args)
        self.assertEqual(result["status"], "PREPARED_NOT_VERIFIED")
        self.assertFalse(result["acceptanceGranted"])
        self.assertEqual(result["originalFiles"], 64)
        expected_path = Path(result["environment"]["CHERRI_BASELINE_EXPECTED"])
        manifest_path = Path(result["environment"]["CHERRI_BASELINE_MANIFEST"])
        expected = json.loads(expected_path.read_bytes())
        manifest = json.loads(manifest_path.read_bytes())
        self.assertEqual(selector.digest(expected_path.read_bytes()),
                         result["environment"]["CHERRI_BASELINE_EXPECTED_SHA256"])
        self.assertEqual(expected["manifestSha256"], selector.digest(manifest_path.read_bytes()))
        self.assertEqual(expected["baseSha"], self.args.base_sha)
        self.assertEqual(expected["source"]["sha"], self.args.source_sha)
        self.assertEqual(set(expected["files"]), set(manifest["files"]))
        self.assertEqual(len(expected["files"]), 64)
        for identifier, path in manifest["files"].items():
            self.assertEqual(expected["files"][identifier], selector.pin(Path(path).read_bytes()))
        self.assertEqual(before, {p.name: p.read_bytes() for p in self.evidence.iterdir()})
        self.assertEqual(expected_path.stat().st_mode & 0o777, 0o600)
        self.assertEqual(expected_path.parent.stat().st_mode & 0o777, 0o700)

    def test_independent_source_selection_is_not_derived_from_receipt(self):
        for field, value in (("base_sha", self.args.source_sha), ("source_sha", "d" * 40),
                             ("source_tree", "e" * 40), ("local_ref", "refs/heads/agent/other"),
                             ("published_ref", "refs/heads/agent/other")):
            with self.subTest(field=field):
                original = getattr(self.args, field)
                setattr(self.args, field, value)
                self.assertRejected()
                setattr(self.args, field, original)

    def test_rejects_wrong_publication_class_even_with_reconciled_digest(self):
        self.publication["schema"] = "cherri-root-only-frozen-source-proof-checkpoint-publication/1"
        self.repin()
        self.assertRejected()

    def test_rejects_unpinned_publication_or_locator(self):
        for field in ("publication_sha256", "receipt_locators_sha256"):
            with self.subTest(field=field):
                original = getattr(self.args, field)
                setattr(self.args, field, "0" * 64)
                self.assertRejected()
                setattr(self.args, field, original)

    def test_rejects_missing_extra_reordered_or_repeated_processes(self):
        original = copy.deepcopy(self.publication["processes"])
        variants = (original[:-1], original + [original[-1]], list(reversed(original)),
                    [original[0]] + original[:-1])
        for processes in variants:
            with self.subTest(labels=[s["label"] for s in processes]):
                self.publication["processes"] = processes
                self.repin()
                self.assertRejected()

    def test_rejects_missing_or_extra_receipt_locator(self):
        self.receipts.pop(selector.LABELS[0])
        self.repin()
        self.assertRejected()
        self.receipts["unexpected"] = str(self.evidence / "unknown")
        self.repin()
        self.assertRejected()

    def test_rejects_stream_tampering_without_repinning_original(self):
        path = Path(self.publication["processes"][0]["stdout"]["path"])
        path.write_bytes(b"tampered original\n")
        self.assertRejected()

    def test_rejects_process_receipt_tampering(self):
        path = Path(self.receipts[selector.LABELS[0]])
        data = json.loads(path.read_bytes())
        data["exitCode"] = 1
        path.write_bytes(selector.encoded(data))
        self.assertRejected()

    def test_rejects_boolean_number_substitution_in_receipt(self):
        path = Path(self.receipts[selector.LABELS[0]])
        data = json.loads(path.read_bytes())
        data["exitCode"] = False
        path.write_bytes(selector.encoded(data))
        self.assertRejected()

    def test_rejects_original_outside_operator_selected_root(self):
        outside = self.root / "outside.json"
        outside.write_bytes(Path(self.receipts[selector.LABELS[0]]).read_bytes())
        self.receipts[selector.LABELS[0]] = str(outside)
        self.repin()
        self.assertRejected()

    def test_rejects_traversal_and_aliases(self):
        original = self.receipts[selector.LABELS[0]]
        for path in (str(self.evidence) + "/../originals/01-origin.receipt.json",
                     str(self.evidence) + "//01-origin.receipt.json",
                     "relative/receipt.json"):
            with self.subTest(path=path):
                self.receipts[selector.LABELS[0]] = path
                self.repin()
                self.assertRejected()
        self.receipts[selector.LABELS[0]] = original

    def test_rejects_symlink_original_and_directory(self):
        original = Path(self.receipts[selector.LABELS[0]])
        alias = self.evidence / "alias.receipt.json"
        alias.symlink_to(original)
        self.receipts[selector.LABELS[0]] = str(alias)
        self.repin()
        self.assertRejected()
        self.receipts[selector.LABELS[0]] = str(original)
        self.repin()
        alias_dir = self.root / "alias-root"
        alias_dir.symlink_to(self.evidence, target_is_directory=True)
        self.args.publication = str(alias_dir / self.publication_path.name)
        self.args.evidence_root = str(alias_dir)
        self.assertRejected()

    def test_rejects_duplicate_json_keys_even_with_reconciled_digest(self):
        payload = self.publication_path.read_bytes().rstrip()
        payload = payload[:-1] + b', "status": "PUBLISHED_REMOTE_VERIFIED"}\n'
        self.publication_path.write_bytes(payload)
        self.args.publication_sha256 = selector.digest(payload)
        self.assertRejected()

    def test_rejects_same_original_reused(self):
        step = self.publication["processes"][0]
        step["stderr"] = copy.deepcopy(step["stdout"])
        Path(self.receipts[selector.LABELS[0]]).write_bytes(selector.encoded(step))
        self.repin()
        self.assertRejected()

    def test_rejects_nonregular_original_without_blocking(self):
        path = Path(self.receipts[selector.LABELS[0]])
        path.unlink()
        os.mkfifo(path)
        self.assertRejected()

    def test_rejects_original_inventory_over_budget(self):
        # Patch only the bounded reader limit to exercise the real limit path.
        with mock.patch.object(selector, "MAX_BYTES", 1024):
            self.assertRejected()

    def test_rejects_original_above_canonical_four_mib_limit(self):
        step = self.publication["processes"][0]
        path = Path(step["stdout"]["path"])
        data = b"x" * (4 * 1024 * 1024 + 1)
        self.assertLess(len(data), selector.MAX_BYTES)
        path.write_bytes(data)
        step["stdout"] = dict(selector.pin(data), path=str(path))
        Path(self.receipts[selector.LABELS[0]]).write_bytes(selector.encoded(step))
        self.repin()
        self.assertRejected()

    def test_refuses_existing_output_without_modifying_it(self):
        output = Path(self.args.output_directory)
        output.mkdir()
        sentinel = output / "keep.txt"
        sentinel.write_bytes(b"existing work")
        with self.assertRaises(FileExistsError):
            selector.prepare(self.args)
        self.assertEqual(sentinel.read_bytes(), b"existing work")
        self.assertEqual([p.name for p in output.iterdir()], ["keep.txt"])

    def test_rejects_symlink_output_parent(self):
        physical = self.root / "physical"
        physical.mkdir()
        alias = self.root / "output-alias"
        alias.symlink_to(physical, target_is_directory=True)
        self.args.output_directory = str(alias / "context")
        self.assertRejected()
        self.assertEqual(list(physical.iterdir()), [])

    def test_rejects_symlink_source_before_writing_into_physical_source(self):
        alias = self.root / "source-alias"
        alias.symlink_to(self.source, target_is_directory=True)
        self.args.source_directory = str(alias)
        self.publication["sourceDirectory"] = str(alias)
        self.args.output_directory = str(self.source / "unexpected-context")
        self.repin()
        self.assertRejected()
        self.assertEqual(list(self.source.iterdir()), [])

    def test_rejects_missing_source_before_creating_context(self):
        self.source.rmdir()
        self.assertRejected()

    def test_rejects_output_inside_originals_or_source(self):
        for value in (str(self.evidence / "context"), self.args.source_directory + "/context"):
            with self.subTest(output=value):
                self.args.output_directory = value
                self.assertRejected()

    def test_rejects_double_slash_output_alias_into_protected_locations(self):
        for value in ("/" + str(self.evidence / "unexpected-context"),
                      "/" + self.args.source_directory + "/context"):
            with self.subTest(output=value):
                self.args.output_directory = value
                self.assertRejected()
        self.assertEqual(len(list(self.evidence.iterdir())), 64)

    def test_rejects_double_slash_input_alias(self):
        for value in ("//tmp/original", "///tmp/original"):
            with self.subTest(path=value):
                with self.assertRaises(selector.ContextError):
                    selector.exact_path(value)

    def test_rereads_originals_before_creating_context(self):
        original_reader = selector.read_file
        calls = {"publication": 0}
        def mutate_after_first_read(path, root=None):
            if str(path) == str(self.publication_path):
                calls["publication"] += 1
                if calls["publication"] == 2:
                    self.publication_path.write_bytes(b"changed during selection\n")
            return original_reader(path, root)
        with mock.patch.object(selector, "read_file", side_effect=mutate_after_first_read):
            self.assertRejected()


if __name__ == "__main__":
    unittest.main()
