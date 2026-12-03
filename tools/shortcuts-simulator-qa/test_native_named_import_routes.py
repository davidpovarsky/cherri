"""File-only controls for exact-byte native import naming.

Only selected pure/file functions are compiled from source ASTs. No operational
owner module, signer, simulator, observer, native process, or provider is run.
The two routing controls deliberately stop at the dispatch boundary; they never
manufacture an import acknowledgement or a native PASS.
"""
from __future__ import annotations

import ast
import copy
import hashlib
import json
import os
from pathlib import Path
import plistlib
import re
import stat
import tempfile
from types import SimpleNamespace
import unicodedata
import unittest


HERE = Path(__file__).resolve().parent


def _require(value, code):
    if not value:
        raise ValueError(code)


def _keys(value, names, code):
    _require(type(value) is dict and set(value) == set(names), code)


def _sha(raw):
    return hashlib.sha256(raw).hexdigest()


def _selected(filename, names, namespace, class_name=None):
    tree = ast.parse((HERE / filename).read_text(encoding="utf-8"))
    nodes = tree.body
    if class_name is not None:
        classes = [node for node in nodes if isinstance(node, ast.ClassDef) and node.name == class_name]
        _require(len(classes) == 1, "CONTROL_CLASS_SOURCE")
        nodes = classes[0].body
    selected = [copy.deepcopy(node) for node in nodes
                if isinstance(node, ast.FunctionDef) and node.name in names]
    _require({node.name for node in selected} == set(names), "CONTROL_FUNCTION_SOURCE")
    module = ast.fix_missing_locations(ast.Module(body=selected, type_ignores=[]))
    exec(compile(module, str(HERE / filename), "exec"), namespace)
    return namespace


class DispatchBoundaryReached(Exception):
    pass


class NativeNamedImportRoutesTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        policy = {"Path": Path, "os": os, "re": re, "stat": stat,
                  "unicodedata": unicodedata, "require": _require, "keys": _keys,
                  "sha": _sha, "MAX_INPUT_BYTES": 16 * 1024**2}
        _selected("native_file_diagnostic_inputs.py",
                  {"identity", "current_original", "named_signed_import_filename",
                   "materialize_named_signed_import", "validate_named_signed_import"}, policy)
        cls.named = SimpleNamespace(**policy)
        canonical = _selected("shortcut_library_identity.py", {"canonical"}, {"json": json})["canonical"]
        recorder = {"Path": Path, "os": os, "sha": _sha,
                    "library": SimpleNamespace(canonical=canonical)}
        _selected("native_caller_input_owner.py", {"original", "record"}, recorder)
        cls.original_record = staticmethod(recorder["record"])
        cls.canonical = staticmethod(canonical)

    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory(prefix="native-named-import-control-")
        self.root = Path(self.temporary.name).resolve()
        self.raw = b"AEA1" + plistlib.dumps({"WFWorkflowActions": [], "controlOnly": True}, fmt=plistlib.FMT_BINARY)
        self.signed = self.root / "signed.original.shortcut"
        self.signed.write_bytes(self.raw)
        self.owner = SimpleNamespace(named_imports=[])
        self.expected = {"expectedName": "qa-exact-name", "signedSHA256": _sha(self.raw), "phaseId": "original"}
        self.namespace = {"Path": Path, "named_inputs": self.named, "require": _require,
                          "sha": _sha, "record": self.original_record,
                          "read": lambda p, *unused: Path(p).read_bytes(),
                          "library": SimpleNamespace(canonical=self.canonical)}
        _selected("native_complete_cohort_owner.py", {"named_import_copy", "close_named_imports"}, self.namespace)

    def tearDown(self):
        self.temporary.cleanup()

    def create(self, name=None):
        if name is not None:
            self.expected["expectedName"] = name
        return self.namespace["named_import_copy"](self.owner, self.expected, self.signed)

    def close(self):
        return self.namespace["close_named_imports"](self.owner)

    def test_missing_workflow_name_never_changes_signed_body(self):
        before = self.named.identity(self.signed)
        target = self.create()
        self.assertNotIn("WFWorkflowName", plistlib.loads(target.read_bytes()[4:]))
        self.assertEqual(target.name, "qa-exact-name.shortcut")
        self.assertEqual(target.read_bytes(), self.raw)
        self.assertEqual(self.signed.read_bytes(), self.raw)
        self.assertEqual(self.named.identity(self.signed), before)
        self.close()

    def test_existing_workflow_name_remains_exact(self):
        self.raw = b"AEA1" + plistlib.dumps({"WFWorkflowName": "qa-exact-name", "WFWorkflowActions": []})
        self.signed.write_bytes(self.raw)
        self.expected["signedSHA256"] = _sha(self.raw)
        target = self.create()
        self.assertEqual(target.read_bytes(), self.raw)
        self.assertEqual(plistlib.loads(target.read_bytes()[4:])["WFWorkflowName"], "qa-exact-name")
        self.close()

    def test_hebrew_rtl_and_other_unicode_keep_exact_name(self):
        name = "בדיקת קיצור – 日本語 🐈"
        target = self.create(name)
        self.assertEqual(target.name, name + ".shortcut")
        self.assertEqual(self.owner.named_imports[0]["expectedName"], name)
        self.assertEqual(target.read_bytes(), self.raw)
        self.close()

    def test_combining_unicode_is_not_normalized(self):
        name = "Cafe\u0301 – שָׁלוֹם"
        self.assertNotEqual(name, unicodedata.normalize("NFC", name))
        target = self.create(name)
        self.assertEqual(target.name.encode(), (name + ".shortcut").encode())
        self.close()

    def test_spaces_percent_hash_and_shortcut_suffix_preserve_identity(self):
        name = "50% #1 (copy).shortcut"
        target = self.create(name)
        self.assertEqual(target.name, name + ".shortcut")
        self.assertIn("%25", target.as_uri())
        self.assertIn("%23", target.as_uri())
        self.close()

    def test_255_byte_unicode_filename_boundary(self):
        name = "א" * 123
        target = self.create(name)
        self.assertEqual(len(target.name.encode()), 255)
        self.close()

    def test_over_255_byte_filename_refuses_before_copy(self):
        with self.assertRaisesRegex(ValueError, "NAMED_SIGNED_IMPORT_FILENAME_BOUND"):
            self.create("א" * 124)
        self.assertFalse((self.root / "named-import").exists())
        self.assertEqual(self.owner.named_imports, [])

    def test_separators_and_ambiguous_components_are_rejected(self):
        for name in ("", ".", "..", "../escape", "a/b", "a\\b", "a:b", " name", "name ", "name."):
            with self.subTest(name=name), self.assertRaises(ValueError):
                self.create(name)
        self.assertFalse((self.root / "named-import").exists())

    def test_controls_direction_overrides_and_surrogates_are_rejected(self):
        for name in ("a\0b", "a\nb", "a\rb", "a\tb", "a\u202eb", "a\u200fb", "a\u200db",
                     "a\u2028b", "a\u2029b", "a\ud800b"):
            with self.subTest(name=repr(name)), self.assertRaises(ValueError):
                self.create(name)
        self.assertFalse((self.root / "named-import").exists())

    def test_context_hash_mismatch_cannot_create_a_copy(self):
        self.expected["signedSHA256"] = "0" * 64
        with self.assertRaisesRegex(ValueError, "NAMED_IMPORT_SIGNED_CONTEXT"):
            self.create()
        self.assertFalse((self.root / "named-import").exists())
        self.assertEqual(self.signed.read_bytes(), self.raw)

    def test_helper_rejects_wrong_expected_size(self):
        with self.assertRaisesRegex(ValueError, "NAMED_SIGNED_IMPORT_ORIGINAL_PIN"):
            self.named.materialize_named_signed_import(self.signed, "safe", {"bytes": len(self.raw) + 1, "sha256": _sha(self.raw)})
        self.assertFalse((self.root / "named-import").exists())

    def test_foreign_named_directory_and_file_are_never_overwritten(self):
        folder = self.root / "named-import"; folder.mkdir()
        foreign = folder / "qa-exact-name.shortcut"; foreign.write_bytes(b"FOREIGN")
        before = self.named.identity(foreign)
        with self.assertRaises(FileExistsError):
            self.create()
        self.assertEqual(foreign.read_bytes(), b"FOREIGN")
        self.assertEqual(self.named.identity(foreign), before)
        self.assertEqual(self.owner.named_imports, [])

    def test_symlink_named_directory_cannot_redirect_copy(self):
        foreign = self.root / "foreign"; foreign.mkdir()
        (self.root / "named-import").symlink_to(foreign, target_is_directory=True)
        with self.assertRaises(FileExistsError):
            self.create()
        self.assertEqual(list(foreign.iterdir()), [])

    def test_symlink_original_is_rejected(self):
        actual = self.root / "actual.shortcut"; self.signed.rename(actual)
        self.signed.symlink_to(actual)
        with self.assertRaisesRegex(ValueError, "REGULAR_SINGLE_LINK"):
            self.create()
        self.assertEqual(actual.read_bytes(), self.raw)

    def test_hardlinked_original_is_rejected(self):
        os.link(self.signed, self.root / "second-link.shortcut")
        with self.assertRaisesRegex(ValueError, "REGULAR_SINGLE_LINK"):
            self.create()
        self.assertFalse((self.root / "named-import").exists())

    def test_copy_has_distinct_inode_and_no_acceptance_claim(self):
        target = self.create()
        binding = self.owner.named_imports[0]
        self.assertNotEqual((binding["original"]["identity"]["st_dev"], binding["original"]["identity"]["st_ino"]),
                            (binding["copy"]["identity"]["st_dev"], binding["copy"]["identity"]["st_ino"]))
        self.assertIs(binding["signingRepeated"], False)
        self.assertIs(binding["nativeAcceptanceGranted"], False)
        self.assertEqual(binding["copy"]["sha256"], self.expected["signedSHA256"])
        self.assertEqual(target.read_bytes(), self.signed.read_bytes())

    def test_changed_copy_is_rejected_at_closure(self):
        target = self.create(); target.write_bytes(self.raw + b"changed")
        with self.assertRaises(ValueError):
            self.close()

    def test_changed_original_is_rejected_at_closure(self):
        self.create(); self.signed.write_bytes(self.raw + b"changed")
        with self.assertRaises(ValueError):
            self.close()

    def test_same_byte_replaced_copy_is_rejected_at_closure(self):
        target = self.create()
        replacement = target.parent / "replacement"; replacement.write_bytes(self.raw)
        os.replace(replacement, target)
        with self.assertRaisesRegex(ValueError, "NAMED_SIGNED_IMPORT_CHANGED"):
            self.close()

    def test_changed_copy_receipt_is_rejected_at_closure(self):
        self.create()
        (self.root / "named-import-copy.original.json").write_bytes(b"{}\n")
        with self.assertRaisesRegex(ValueError, "NAMED_IMPORT_RECEIPT_CHANGED"):
            self.close()

    def test_failed_receipt_write_keeps_copy_in_closure_inventory(self):
        (self.root / "named-import-copy.original.json").write_bytes(b"FOREIGN RECEIPT")
        with self.assertRaises(FileExistsError):
            self.create()
        self.assertEqual(len(self.owner.named_imports), 1)
        self.assertEqual((self.root / "named-import-copy.original.json").read_bytes(), b"FOREIGN RECEIPT")
        with self.assertRaisesRegex(ValueError, "NAMED_IMPORT_RECEIPT_CHANGED"):
            self.close()

    def route(self, dedicated=False, absence_error=False):
        calls = []
        def observe(*args, **kwargs):
            calls.append(("before", args[3], args[4])); return {"controlOnly": True}
        def absence(*args, **kwargs):
            calls.append(("absence",))
            if absence_error:
                raise ValueError("CONTROL_ABSENCE_REFUSED")
        def argv(owner, phase, signed):
            calls.append(("argv", signed)); return ["xcrun", "simctl", "openurl", "CONTROL-DEVICE", Path(signed).as_uri()]
        def dispatch(*args):
            calls.append(("dispatch", args[3], args[4])); raise DispatchBoundaryReached()
        namespace = dict(self.namespace, common=SimpleNamespace(**self.namespace),
                         library=SimpleNamespace(observe=observe, admit_absence=absence),
                         caller=SimpleNamespace(import_dispatch_argv=argv, dispatch_ui=dispatch))
        filename = "native_dedicated53_case_owner.py" if dedicated else "native_complete_cohort_owner.py"
        _selected(filename, {"imported_unique"}, namespace)
        self.owner.folder = self.root
        self.owner.device_data_path = self.root / "unused-device-data"
        self.owner.native_probe = None
        unsigned = self.root / "unsigned.original.shortcut"
        expected_error = ValueError if absence_error else DispatchBoundaryReached
        with self.assertRaises(expected_error):
            namespace["imported_unique"](self.owner, self.expected, unsigned, self.signed)
        return calls, unsigned

    def test_complete_route_dispatches_named_copy_after_absence(self):
        calls, unsigned = self.route()
        self.assertEqual([call[0] for call in calls], ["before", "absence", "argv", "dispatch"])
        self.assertEqual(calls[0][1:], (unsigned, self.signed))
        target = self.root / "named-import" / "qa-exact-name.shortcut"
        self.assertEqual(calls[2][1], target)
        self.assertEqual(calls[3][1:], (self.expected["expectedName"], ["xcrun", "simctl", "openurl", "CONTROL-DEVICE", target.as_uri()]))
        self.close()

    def test_dedicated_route_uses_same_copy_contract(self):
        calls, unsigned = self.route(dedicated=True)
        self.assertEqual([call[0] for call in calls], ["before", "absence", "argv", "dispatch"])
        self.assertEqual(calls[0][1:], (unsigned, self.signed))
        self.assertEqual(calls[2][1], self.root / "named-import" / "qa-exact-name.shortcut")
        self.assertEqual(calls[3][1], self.expected["expectedName"])
        self.close()

    def test_absence_refusal_does_not_copy_or_dispatch(self):
        for dedicated in (False, True):
            with self.subTest(dedicated=dedicated):
                calls, _ = self.route(dedicated=dedicated, absence_error=True)
                self.assertEqual([call[0] for call in calls], ["before", "absence"])
                self.assertFalse((self.root / "named-import").exists())
                self.assertEqual(self.owner.named_imports, [])

    def test_real_complete_input_closure_checks_named_copy(self):
        target = self.create(); target.write_bytes(self.raw + b"changed")
        unsigned = self.root / "unsigned.original.shortcut"; unsigned.write_bytes(b"UNSIGNED")
        self.owner.prepared = SimpleNamespace(unchanged=lambda: None)
        self.owner.selected = {"export": SimpleNamespace(group="signing"), "unsigned": b"UNSIGNED", "signed": self.raw}
        self.owner.unsigned, self.owner.signed, self.owner.summary = unsigned, self.signed, {}
        namespace = dict(self.namespace)
        _selected("native_complete_cohort_owner.py", {"close_inputs"}, namespace, "CompleteCaseObservation")
        with self.assertRaises(ValueError):
            namespace["close_inputs"](self.owner)
        self.assertNotIn("preparedInputsUnchanged", self.owner.summary)

    def test_real_dedicated_input_closure_checks_named_copy(self):
        target = self.create(); target.write_bytes(self.raw + b"changed")
        unsigned = self.root / "unsigned.original.shortcut"; unsigned.write_bytes(b"UNSIGNED")
        signer = self.root / "signer"; signer.write_bytes(b"SYNTHETIC SIGNER PIN")
        pin = {"path": str(signer), "bytes": signer.stat().st_size, "sha256": _sha(signer.read_bytes())}
        self.owner.prepared = SimpleNamespace(unchanged=lambda: None, manifest={"signingPolicy": {"signer": pin}})
        self.owner.roles = ("target",)
        self.owner.workflows = {"target": {"unsigned": unsigned, "signed": self.signed, "signedBytes": self.raw}}
        self.owner.selected = {"workflows": {"target": {"raw": b"UNSIGNED"}}}
        self.owner.summary = {}
        namespace = dict(self.namespace, common=SimpleNamespace(**self.namespace))
        _selected("native_dedicated53_case_owner.py", {"close_inputs"}, namespace, "Dedicated53CaseObservation")
        with self.assertRaises(ValueError):
            namespace["close_inputs"](self.owner)
        self.assertNotIn("preparedInputsUnchanged", self.owner.summary)


if __name__ == "__main__":
    unittest.main()
