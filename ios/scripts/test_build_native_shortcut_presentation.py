"""File-only refusal controls for the native presentation build hook.

These controls install nothing and give no generated-byte or native-app credit.
The interpreter-routing control uses bounded local shell fixtures; the separate
future real generation comparison must cover the exact 106 + 1 output union.
"""
import hashlib
import importlib.util
import json
import os
import subprocess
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


    def test_mutating_cache_scan_tolerates_a_removed_temporary_entry(self):
        cache = self.root / "live-cache"
        temporary = cache / "npm-cache/_cacache/tmp/extraction/react/cjs/icon.js"
        temporary.parent.mkdir(parents=True)
        temporary.write_bytes(b"temporary package entry")
        retained = cache / "retained"
        retained.write_bytes(b"retained")
        original_lstat = Path.lstat
        removed = []

        def remove_after_enumeration(path, *args, **kwargs):
            if path == temporary and not removed:
                path.unlink()
                removed.append(path)
            return original_lstat(path, *args, **kwargs)

        with patch.object(Path, "lstat", remove_after_enumeration):
            observed = BUILD.storage_bounds(cache, self.generated, cache_is_mutating=True)
        self.assertEqual(removed, [temporary])
        self.assertEqual(observed["trees"][str(cache)]["bytes"], len(b"retained"))
        # Once the child stops, the normal strict scan still succeeds on the
        # complete remaining tree; no missing input is manufactured or restored.
        BUILD.storage_bounds(cache, self.generated)

    def test_removed_entries_remain_errors_in_strict_or_output_scans(self):
        for name, live, location in (("strict", False, "cache"), ("output", True, "output")):
            with self.subTest(name=name):
                cache = self.root / (name + "-cache")
                output = self.root / (name + "-output")
                cache.mkdir()
                output.mkdir()
                removed_path = (cache if location == "cache" else output) / "removed"
                removed_path.write_bytes(b"must not disappear in this scope")
                original_lstat = Path.lstat
                removed = []

                def remove_after_enumeration(path, *args, **kwargs):
                    if path == removed_path and not removed:
                        path.unlink()
                        removed.append(path)
                    return original_lstat(path, *args, **kwargs)

                with patch.object(Path, "lstat", remove_after_enumeration):
                    with self.assertRaises(FileNotFoundError):
                        BUILD.storage_bounds(cache, output, cache_is_mutating=live)
                self.assertEqual(removed, [removed_path])

    def test_mutating_cache_scan_preserves_other_failures_and_limits(self):
        cache = self.root / "bounded-live-cache"
        cache.mkdir()
        retained = cache / "retained"
        retained.write_bytes(b"retained")
        original_lstat = Path.lstat

        def deny_stat(path, *args, **kwargs):
            if path == retained:
                raise PermissionError("causal permission refusal")
            return original_lstat(path, *args, **kwargs)

        with patch.object(Path, "lstat", deny_stat):
            with self.assertRaises(PermissionError):
                BUILD.storage_bounds(cache, self.generated, cache_is_mutating=True)
        for setting, message in (("cacheBytes", "STORAGE_BYTE_BOUND"),
                                 ("treeEntries", "STORAGE_ENTRY_BOUND")):
            with self.subTest(setting=setting), patch.dict(BUILD.PROFILE, {setting: 0}):
                with self.assertRaisesRegex(ValueError, message):
                    BUILD.storage_bounds(cache, self.generated, cache_is_mutating=True)
        escaped = cache / "external"
        escaped.symlink_to(self.committed, target_is_directory=True)
        with self.assertRaisesRegex(ValueError, "DEPENDENCY_SYMLINK_ESCAPE"):
            BUILD.storage_bounds(cache, self.generated, cache_is_mutating=True)
        escaped.unlink()
        usage = type("Usage", (), {"free": 0})()
        with patch.object(BUILD.shutil, "disk_usage", return_value=usage):
            with self.assertRaisesRegex(ValueError, "PRIVATE_STORAGE_FREE_SPACE"):
                BUILD.storage_bounds(cache, self.generated, cache_is_mutating=True)

    def test_wheel_data_payload_uses_its_real_installed_path(self):
        cache, wheel, lock = self.wheel_fixture()
        member = "fonttools-1.0.data/data/share/man/man1/ttx.1"
        manual = b"authentic fixture manual payload\n"
        with zipfile.ZipFile(wheel, "a") as archive:
            archive.writestr(member, manual)
        lock["fontTools"]["sha256"] = hashlib.sha256(wheel.read_bytes()).hexdigest()
        installed = cache / "site-packages/share/man/man1/ttx.1"
        installed.parent.mkdir(parents=True)
        installed.write_bytes(manual)
        snapshots = BUILD.verify_wheel_install(cache, lock)
        self.assertIn(installed, [path for path, _ in snapshots])
        BUILD.require_unchanged(snapshots)
        installed.write_bytes(b"changed manual")
        with self.assertRaisesRegex(ValueError, "FONTTOOLS_INSTALLED_FILE_CHANGED"):
            BUILD.verify_wheel_install(cache, lock)
        installed.unlink()
        with self.assertRaises(FileNotFoundError):
            BUILD.verify_wheel_install(cache, lock)
        # Merely leaving an unspread archive-shaped copy cannot substitute for
        # the genuine installed destination that must be snapshotted.
        unspread = cache / "site-packages" / member
        unspread.parent.mkdir(parents=True)
        unspread.write_bytes(manual)
        with self.assertRaises(FileNotFoundError):
            BUILD.verify_wheel_install(cache, lock)

    def test_wheel_data_mapping_rejects_unsupported_or_escaping_members(self):
        cache, wheel, lock = self.wheel_fixture()
        module = (cache / "site-packages/fontTools/__init__.py").read_bytes()
        cases = (
            ("fonttools-1.0.data/scripts/ttx", "FONTTOOLS_WHEEL_DATA_SCHEME"),
            ("fonttools-1.0.data/data/../../outside", "WHEEL_MEMBER_PATH_OR_SIZE"),
            ("/fonttools-1.0.data/data/outside", "WHEEL_MEMBER_PATH_OR_SIZE"),
        )
        for member, message in cases:
            with self.subTest(member=member):
                with zipfile.ZipFile(wheel, "w") as archive:
                    archive.writestr("fontTools/__init__.py", module)
                    archive.writestr(member, b"must be refused")
                lock["fontTools"]["sha256"] = hashlib.sha256(wheel.read_bytes()).hexdigest()
                with self.assertRaisesRegex(ValueError, message):
                    BUILD.verify_wheel_install(cache, lock)


    def test_xcode_prebuild_uses_the_selected_python_despite_toolchain_path(self):
        project = (SOURCE.parents[1] / "project.yml").read_text()
        anchor = "      - name: Regenerate and verify pinned native presentation\n        script: |\n"
        self.assertEqual(project.count(anchor), 1)
        script = project.split(anchor, 1)[1].splitlines()[0].strip()
        xcode = self.root / "xcode-toolchain"
        selected = self.root / "selected-python"
        override = self.root / "explicit interpreter"
        for directory in (xcode, selected, override):
            directory.mkdir()
        shadow = xcode / "python3"
        shadow.write_text("#!/bin/sh\nexit 91\n")
        shadow.chmod(0o700)
        expected = ["-I", "-B", str(self.root / "source with spaces/scripts/build_native_shortcut_presentation.py"), "verify"]
        for executable in (selected / "python3.12", override / "python"):
            executable.write_text('#!/bin/sh\nprintf "%s\\n" "$0" "$@" > "$RECORD"\n')
            executable.chmod(0o700)
        environment = {"PATH": os.pathsep.join(map(str, (xcode, selected, Path("/usr/bin"), Path("/bin")))),
                       "SRCROOT": str(self.root / "source with spaces"), "RECORD": str(self.root / "argv.original")}
        for value, executable in ((None, selected / "python3.12"), ("", selected / "python3.12"),
                                  (str(override / "python"), override / "python")):
            with self.subTest(interpreter=value):
                active = dict(environment)
                if value is not None:
                    active["CHERRI_NATIVE_PRESENTATION_PYTHON"] = value
                outcome = subprocess.run(["/bin/sh", "-c", script], env=active, capture_output=True, timeout=5)
                self.assertEqual(outcome.returncode, 0, outcome.stderr.decode())
                self.assertEqual(Path(active["RECORD"]).read_text().splitlines(), [str(executable)] + expected)
                Path(active["RECORD"]).unlink()
        refused = dict(environment, CHERRI_NATIVE_PRESENTATION_PYTHON=str(self.root / "missing interpreter"))
        outcome = subprocess.run(["/bin/sh", "-c", script], env=refused, capture_output=True, timeout=5)
        self.assertNotEqual(outcome.returncode, 0)
        self.assertFalse(Path(refused["RECORD"]).exists())

    def variable_fixture(self):
        repo = self.root / "variable-repo"
        source = self.root / "variable-shared"
        (repo / "ios/scripts").mkdir(parents=True)
        (source / "src").mkdir(parents=True)
        source_files = {"src/value.ts": b"original variable input\n", "src/render.ts": b"original rendering input\n"}
        files = {}
        pins = {}
        for name, body in source_files.items():
            (source / name).write_bytes(body)
            files[name] = {"bytes": len(body), "gitBlob": hashlib.sha1(b"blob " + str(len(body)).encode() + b"\0" + body).hexdigest(), "mode": "100644"}
            pins[name] = {"bytes": len(body), "sha256": hashlib.sha256(body).hexdigest()}
        exporter = repo / "ios/scripts/export_native_variable_presentation.py"
        exporter.write_bytes(b"# pinned exporter fixture\n")
        data = b'{"version":1,"fixture":"variable"}\n'
        extra = "ShortcutPresentation/variable-presentation.json"
        for root in (self.generated, self.committed):
            (root / extra).write_bytes(data)
        lock = {"sharedPresentation": {"commit": "a" * 40, "files": files}, "outputs": dict(self.expected)}
        manifest = {"schema": "cherri-native-variable-presentation-build-inputs/1", "sharedCommit": "a" * 40,
                    "sourceFiles": pins, "nativeExporter": {"bytes": exporter.stat().st_size, "sha256": hashlib.sha256(exporter.read_bytes()).hexdigest()},
                    "outputs": {extra: {"bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()}}}
        path = repo / "ios/scripts/native_variable_presentation_inputs.json"
        path.write_text(json.dumps(manifest))
        return repo, source, lock, path, manifest, exporter, extra

    def test_variable_resource_is_required_in_the_same_exact_output_closure(self):
        repo, source, lock, path, manifest, exporter, extra = self.variable_fixture()
        actual_exporter, expected, snapshots = BUILD.variable_inputs(repo, source, lock)
        self.assertEqual(actual_exporter, exporter)
        self.assertEqual(set(expected), set(self.expected) | {extra})
        self.assertEqual(lock["outputs"], self.expected)
        BUILD.require_unchanged(snapshots + BUILD.compare_outputs(self.generated, self.committed, expected))
        (self.generated / extra).write_bytes(b"wrong variable metadata")
        with self.assertRaisesRegex(ValueError, "PINNED_FILE_MISMATCH"):
            BUILD.compare_outputs(self.generated, self.committed, expected)
        (self.generated / extra).unlink()
        with self.assertRaisesRegex(ValueError, "GENERATED_OUTPUT_MEMBERSHIP_CHANGED"):
            BUILD.compare_outputs(self.generated, self.committed, expected)

    def test_variable_manifest_refuses_wrong_source_exporter_and_overlapping_output(self):
        repo, source, lock, path, manifest, exporter, extra = self.variable_fixture()
        original_manifest = path.read_bytes()
        manifest["sharedCommit"] = "b" * 40
        path.write_text(json.dumps(manifest))
        with self.assertRaisesRegex(ValueError, "VARIABLE_PRESENTATION_INPUT_SCHEMA_OR_SOURCE"):
            BUILD.variable_inputs(repo, source, lock)
        path.write_bytes(original_manifest)
        input_path = source / "src/value.ts"
        input_original = input_path.read_bytes()
        input_path.write_bytes(b"changed variable source")
        with self.assertRaisesRegex(ValueError, "PINNED_FILE_MISMATCH"):
            BUILD.variable_inputs(repo, source, lock)
        forged = json.loads(original_manifest)
        forged["sourceFiles"]["src/value.ts"] = {"bytes": input_path.stat().st_size, "sha256": hashlib.sha256(input_path.read_bytes()).hexdigest()}
        path.write_text(json.dumps(forged))
        with self.assertRaisesRegex(ValueError, "VARIABLE_INPUT_OUTSIDE_PINNED_SHARED_SOURCE"):
            BUILD.variable_inputs(repo, source, lock)
        path.write_bytes(original_manifest)
        input_path.write_bytes(input_original)
        original_exporter = exporter.read_bytes()
        exporter.write_bytes(b"changed exporter")
        with self.assertRaisesRegex(ValueError, "PINNED_FILE_MISMATCH"):
            BUILD.variable_inputs(repo, source, lock)
        exporter.write_bytes(original_exporter)
        lock["outputs"][extra] = json.loads(original_manifest)["outputs"][extra]
        with self.assertRaisesRegex(ValueError, "VARIABLE_PRESENTATION_OUTPUT_COLLISION"):
            BUILD.variable_inputs(repo, source, lock)

if __name__ == "__main__":
    unittest.main()
