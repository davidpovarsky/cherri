"""File-only refusal controls for the native presentation build hook.

These controls install nothing, spawn no tools, and give no generated-byte or
native-app credit. The separate real generation comparison covers all 106 files.
"""
import hashlib
import importlib.util
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
import zipfile

SOURCE = Path(__file__).with_name("build_native_shortcut_presentation.py")
SPEC = importlib.util.spec_from_file_location("native_presentation_build", SOURCE)
BUILD = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(BUILD)


class NativePresentationBuildControls(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.addCleanup(self.temporary.cleanup)
        self.root = Path(self.temporary.name)
        self.generated = self.root / "generated"
        self.committed = self.root / "committed"
        self.generated.mkdir()
        self.committed.mkdir()
        self.expected = {}
        for name, data in (("ShortcutPresentation/presentation.json", b'{"version":1}\n'),
                           ("Assets.xcassets/icon.imageset/icon.svg", b'<svg/>\n')):
            for base in (self.generated, self.committed):
                path = base / name
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_bytes(data)
            self.expected[name] = {"bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()}

    def test_exact_generated_bytes_are_required(self):
        snapshots = BUILD.compare_outputs(self.generated, self.committed, self.expected)
        self.assertEqual(len(snapshots), 4)
        BUILD.require_unchanged(snapshots)

    def test_generated_tampering_refuses(self):
        (self.generated / "ShortcutPresentation/presentation.json").write_bytes(b'{"version":2}\n')
        with self.assertRaisesRegex(ValueError, "PINNED_FILE_MISMATCH"):
            BUILD.compare_outputs(self.generated, self.committed, self.expected)

    def test_committed_tampering_refuses(self):
        (self.committed / "ShortcutPresentation/presentation.json").write_bytes(b'{"version":2}\n')
        with self.assertRaisesRegex(ValueError, "PINNED_FILE_MISMATCH"):
            BUILD.compare_outputs(self.generated, self.committed, self.expected)

    def test_missing_generated_file_refuses(self):
        (self.generated / "Assets.xcassets/icon.imageset/icon.svg").unlink()
        with self.assertRaisesRegex(ValueError, "GENERATED_OUTPUT_MEMBERSHIP_CHANGED"):
            BUILD.compare_outputs(self.generated, self.committed, self.expected)

    def test_unexpected_generated_file_refuses(self):
        (self.generated / "unexpected.js").write_text("runtime()")
        with self.assertRaisesRegex(ValueError, "GENERATED_OUTPUT_MEMBERSHIP_CHANGED"):
            BUILD.compare_outputs(self.generated, self.committed, self.expected)

    def test_symlink_generated_file_refuses(self):
        path = self.generated / "Assets.xcassets/icon.imageset/icon.svg"
        path.unlink()
        path.symlink_to(self.committed / "Assets.xcassets/icon.imageset/icon.svg")
        with self.assertRaisesRegex(ValueError, "REGULAR_BOUNDED_INPUT_REQUIRED"):
            BUILD.compare_outputs(self.generated, self.committed, self.expected)

    def test_source_change_after_comparison_refuses(self):
        snapshots = BUILD.compare_outputs(self.generated, self.committed, self.expected)
        path = self.committed / "ShortcutPresentation/presentation.json"
        path.write_bytes(path.read_bytes() + b" ")
        with self.assertRaisesRegex(ValueError, "SOURCE_OR_DEPENDENCY_CHANGED"):
            BUILD.require_unchanged(snapshots)

    def test_shared_source_git_blob_change_refuses(self):
        rows = BUILD.tree_files(self.committed)
        lock = {"sharedPresentation": {"files": {
            name: {key: row[key] for key in ("bytes", "gitBlob", "mode")}
            for name, row in rows.items()}}}
        BUILD.require_shared_source(self.committed, lock)
        (self.committed / "ShortcutPresentation/presentation.json").write_bytes(b'{"version":2}\n')
        with self.assertRaisesRegex(ValueError, "SHARED_SOURCE_CHANGED"):
            BUILD.require_shared_source(self.committed, lock)

    def test_shared_source_missing_path_refuses(self):
        rows = BUILD.tree_files(self.committed)
        lock = {"sharedPresentation": {"files": {
            name: {key: row[key] for key in ("bytes", "gitBlob", "mode")}
            for name, row in rows.items()}}}
        (self.committed / "Assets.xcassets/icon.imageset/icon.svg").unlink()
        with self.assertRaisesRegex(ValueError, "SHARED_SOURCE_MEMBERSHIP_CHANGED"):
            BUILD.require_shared_source(self.committed, lock)

    def wheel_fixture(self):
        cache = self.root / "cache"
        (cache / "wheels").mkdir(parents=True)
        site = cache / "site-packages/fontTools"
        site.mkdir(parents=True)
        body = b'__version__ = "fixture"\n'
        (site / "__init__.py").write_bytes(body)
        wheel = cache / "wheels/fixture.whl"
        with zipfile.ZipFile(wheel, "w") as archive:
            archive.writestr("fontTools/__init__.py", body)
        lock = {"fontTools": {"filename": wheel.name,
                              "sha256": hashlib.sha256(wheel.read_bytes()).hexdigest()}}
        return cache, wheel, lock

    def test_wheel_hash_mismatch_refuses(self):
        cache, wheel, lock = self.wheel_fixture()
        wheel.write_bytes(wheel.read_bytes() + b"changed")
        with self.assertRaisesRegex(ValueError, "FONTTOOLS_WHEEL_HASH"):
            BUILD.verify_wheel_install(cache, lock)

    def test_installed_module_mutation_refuses(self):
        cache, wheel, lock = self.wheel_fixture()
        BUILD.verify_wheel_install(cache, lock)
        (cache / "site-packages/fontTools/__init__.py").write_text("changed")
        with self.assertRaisesRegex(ValueError, "FONTTOOLS_INSTALLED_FILE_CHANGED"):
            BUILD.verify_wheel_install(cache, lock)

    def test_unexpected_installed_module_refuses(self):
        cache, wheel, lock = self.wheel_fixture()
        (cache / "site-packages/fontTools/extra.py").write_text("unexpected")
        with self.assertRaisesRegex(ValueError, "FONTTOOLS_MODULE_MEMBERSHIP_CHANGED"):
            BUILD.verify_wheel_install(cache, lock)

    def test_external_dependency_symlink_refuses(self):
        cache, wheel, lock = self.wheel_fixture()
        (cache / "external").symlink_to(self.committed, target_is_directory=True)
        with self.assertRaisesRegex(ValueError, "DEPENDENCY_SYMLINK_ESCAPE"):
            BUILD.dependency_paths(cache, {"sharedSource": str(self.committed)})

    def test_missing_prepare_receipt_fails_before_any_command(self):
        with self.assertRaises(FileNotFoundError):
            BUILD.verify(None, self.root, self.root / "missing", {}, "unset", self.root, None)

    def test_cache_byte_limit_refuses(self):
        with patch.dict(BUILD.PROFILE, {"cacheBytes": 1}):
            with self.assertRaisesRegex(ValueError, "STORAGE_BYTE_BOUND"):
                BUILD.storage_bounds(self.committed, self.generated)

    def test_private_free_space_limit_refuses(self):
        usage = type("Usage", (), {"free": 0})()
        with patch.object(BUILD.shutil, "disk_usage", return_value=usage):
            with self.assertRaisesRegex(ValueError, "PRIVATE_STORAGE_FREE_SPACE"):
                BUILD.storage_bounds(self.committed, self.generated)


if __name__ == "__main__":
    unittest.main()
