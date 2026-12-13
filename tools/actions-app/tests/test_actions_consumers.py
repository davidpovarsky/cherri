#!/usr/bin/env python3
"""Consumer and real source-package controls; no signing or native execution."""
from __future__ import annotations

import contextlib
import datetime as dt
import importlib.util
import io
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest import mock
import zipfile


ROOT = Path(__file__).resolve().parents[3]
TOOLS = ROOT / "tools/actions-app"


def module(path, name):
    spec = importlib.util.spec_from_file_location(name, path)
    value = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(value)
    return value


CONSUMER = module(TOOLS / "consumer.py", "actions_consumer_test_subject")
ADAPTER = CONSUMER.load_adapter()
PACKAGER = module(ROOT / "tools/p10r15/package_skill.py", "actions_package_test_subject")


def provider(platform="macos", **changes):
    value = {"schema": "cherri.actions-app-provider/v1", "installed": True,
             "bundleIdentifier": ADAPTER.BUNDLE, "version": ADAPTER.VERSION,
             "teamIdentifier": ADAPTER.TEAM, "platform": platform, "osVersion": "27.0",
             "observedAt": dt.datetime.now(dt.timezone.utc).isoformat(),
             "infoPlistSha256": "a" * 64,
             "evidenceKind": "macos-codesign-info-plist" if platform == "macos" else "physical-device-inventory"}
    value.update(changes)
    return value



def consumer_before_formatted_extension():
    """Reverse only the two reviewed formatted-reference expression conditions."""
    source = Path(CONSUMER.__file__).read_text()
    replacements = [
        {
                "old": "        if kind in {\"single-output-text-token\", \"output-attachment\"}:",
                "new": "        if kind in {\"single-output-text-token\", \"output-attachment\", \"formatted-current-date-text-token\"}:"
        },
        {
                "old": "                               if kind == \"single-output-text-token\" else name)",
                "new": "                               if kind in {\"single-output-text-token\", \"formatted-current-date-text-token\"} else name)"
        }
]
    for replacement in reversed(replacements):
        if source.count(replacement["new"]) != 1:
            raise AssertionError("The consumer formatted-reference delta is not exact")
        source = source.replace(replacement["new"], replacement["old"], 1)
    return source.encode()

def original_consumer_source():
    """Restore only the declared formatter and occurrence additions for its prior-byte witness."""
    source = consumer_before_formatted_extension().decode()
    additions = ("    build.add_argument(\"--parameter-variant-at\", action=\"append\", default=[], metavar=\"NATIVE_ID@N=VARIANT\",\n                       help=\"Compile-only observed variant for a one-based exact native action occurrence\")\n",
                 "            if args.parameter_variant_at:\n                options[\"parameter_variant_occurrences\"] = adapter.parse_parameter_variant_occurrences(args.parameter_variant_at)\n")
    for addition in additions:
        if source.count(addition) != 1:
            raise AssertionError("The consumer has an unexpected occurrence-option delta")
        source = source.replace(addition, "", 1)
    return source.encode()


class ActionsConsumerTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory(prefix="cherri-actions-consumer-")
        self.addCleanup(self.temporary.cleanup)
        self.root = Path(self.temporary.name)

    def enabled(self, platform="macos", **changes):
        path = self.root / "provider.json"
        path.write_text(json.dumps(provider(platform, **changes)))
        return CONSUMER.shared_catalog(ADAPTER, path, True, platform)

    def test_metadata_default_keeps_every_discovery_row_disabled(self):
        rows, state, catalog = CONSUMER.shared_catalog(ADAPTER)
        self.assertIsNone(state)
        self.assertEqual((len(rows), catalog["count"], catalog["parameterCount"]), (108, 227, 570))
        self.assertEqual(catalog["discoveryOnlyCount"], 119)
        self.assertTrue(all(not row["canInsert"] and row["insertionSnippet"] is None for row in catalog["actions"]))
        self.assertEqual(CONSUMER.search_catalog(catalog, eligible_only=True), [])

    def test_search_preserves_shared_rows_and_exact_name_first(self):
        _, _, catalog = self.enabled()
        matches = CONSUMER.search_catalog(catalog, "appActionsIsOnline")
        self.assertEqual(matches[0]["cherriName"], "appActionsIsOnline")
        self.assertIs(matches[0], next(row for row in catalog["actions"] if row["cherriName"] == "appActionsIsOnline"))
        self.assertEqual(CONSUMER.search_catalog(catalog, "not-an-observed-action-347829"), [])

    def test_search_matches_human_description_and_is_not_a_regex(self):
        _, _, catalog = CONSUMER.shared_catalog(ADAPTER)
        self.assertTrue(CONSUMER.search_catalog(catalog, "duration"))
        self.assertEqual(CONSUMER.search_catalog(catalog, "[.*"), [])

    def test_provider_requires_opt_in_and_matching_current_version(self):
        path = self.root / "provider.json"
        path.write_text(json.dumps(provider()))
        with self.assertRaisesRegex(ADAPTER.GateError, "Enable Actions"):
            CONSUMER.shared_catalog(ADAPTER, path, False)
        path.write_text(json.dumps(provider(version="4.0.2")))
        with self.assertRaisesRegex(ADAPTER.GateError, "version"):
            CONSUMER.shared_catalog(ADAPTER, path, True)

    def test_stale_inventory_cannot_create_a_snippet(self):
        old = dt.datetime.now(dt.timezone.utc) - dt.timedelta(hours=2)
        with self.assertRaisesRegex(ADAPTER.GateError, "Refresh"):
            self.enabled(observedAt=old.isoformat())

    def test_mac_inventory_never_activates_ios(self):
        with self.assertRaisesRegex(ADAPTER.GateError, "Mac installation"):
            self.enabled("ios", evidenceKind="macos-codesign-info-plist")

    def test_platform_exclusion_uses_shared_eligibility(self):
        rows, state, catalog = self.enabled()
        self.assertEqual(catalog["callableCount"], 17)
        with self.assertRaisesRegex(ADAPTER.GateError, "not enabled"):
            CONSUMER.selected_snippet(ADAPTER, rows, state, catalog, "appActionsIsConnectedToVPN", "v2")
        rows, state, catalog = self.enabled("ios")
        value = CONSUMER.selected_snippet(ADAPTER, rows, state, catalog, "appActionsIsConnectedToVPN", "v2")
        self.assertEqual(value["insertionSnippet"], "appActionsIsConnectedToVPN()")
        self.assertFalse(value["nativeRuntimeVerified"])

    def test_snippet_requires_activation_and_exact_unique_selection(self):
        rows, state, catalog = CONSUMER.shared_catalog(ADAPTER)
        with self.assertRaisesRegex(ADAPTER.GateError, "explicit activation"):
            CONSUMER.selected_snippet(ADAPTER, rows, state, catalog, "appActionsIsOnline", "v2")
        rows, state, catalog = self.enabled()
        with self.assertRaisesRegex(ADAPTER.GateError, "exact Cherri"):
            CONSUMER.selected_snippet(ADAPTER, rows, state, catalog, "Online", "v2")
        repeated = {**catalog, "actions": catalog["actions"] + [next(row for row in catalog["actions"] if row["cherriName"] == "appActionsIsOnline")]}
        with self.assertRaisesRegex(ADAPTER.GateError, "exact Cherri"):
            CONSUMER.selected_snippet(ADAPTER, rows, state, repeated, "appActionsIsOnline", "v2")

    def test_unknown_descriptor_and_parameter_wire_cannot_be_inserted(self):
        rows, state, catalog = self.enabled()
        for name in ("appActionsColor", "appActionsSortList"):
            with self.assertRaisesRegex(ADAPTER.GateError, "not enabled"):
                CONSUMER.selected_snippet(ADAPTER, rows, state, catalog, name, "v2")
        unknown = next(row for row in catalog["actions"] if row["authoringStatus"] == "NEEDS_NATIVE_DESCRIPTOR_EVIDENCE")
        with self.assertRaises(ADAPTER.GateError):
            CONSUMER.selected_snippet(ADAPTER, rows, state, catalog, unknown["intentIdentifier"], "v2")

    def test_both_dialects_use_original_library_and_keep_optional_omission(self):
        rows, state, catalog = self.enabled()
        original = next(row for row in rows if row["appIntentDescriptor"]["AppIntentIdentifier"] == "IsOnlineIntent")
        for mode in ("legacy", "v2"):
            value = CONSUMER.selected_snippet(ADAPTER, rows, state, catalog, "appActionsIsOnline", mode)
            self.assertEqual(value["declarations"], ADAPTER.library([original], state, mode))
            self.assertEqual(value["standaloneSource"], value["declarations"] + "\nappActionsIsOnline()\n")
            self.assertNotIn("ActionRequiresAppInstallation", value["declarations"])
            self.assertFalse(value["signed"] or value["imported"] or value["executed"])

    def test_provenance_omits_private_bundle_path(self):
        _, state, catalog = self.enabled(appBundle="/private/example/Actions.app")
        output = json.dumps(CONSUMER.provenance(catalog, state))
        self.assertNotIn("/private/", output)
        self.assertEqual(json.loads(output)["sourceSha256"], ADAPTER.SOURCE_SHA256)

    def test_reference_is_shared_metadata_without_activation(self):
        _, _, catalog = CONSUMER.shared_catalog(ADAPTER)
        text = CONSUMER.reference(catalog, "Is Online")
        self.assertIn("Is Online", text)
        self.assertIn(ADAPTER.DISCOVERY_SHA256, text)
        self.assertNotIn("appActionsIsOnline()", text)
        self.assertEqual(CONSUMER.markdown_cell("<script>|`x`\nline"), "&lt;script&gt;&#124;&#96;x&#96; line")

    def test_compile_uses_existing_adapter_without_a_new_encoder(self):
        path = self.root / "provider.json"
        path.write_text(json.dumps(provider()))
        with mock.patch.object(CONSUMER, "load_adapter", return_value=ADAPTER), \
                mock.patch.object(ADAPTER, "compile_source", return_value={"unitCallObserved": True}) as compile_call, \
                contextlib.redirect_stdout(io.StringIO()) as stdout:
            status = CONSUMER.main(["compile", "example.cherri", "--output", "out.shortcut",
                                    "--compiler", "compiler", "--enable-actions-app", "--provider-state", str(path)])
        self.assertEqual(status, 0)
        self.assertEqual(compile_call.call_count, 1)
        self.assertEqual({}, compile_call.call_args.kwargs)
        args = compile_call.call_args.args
        self.assertEqual(args[:4], (Path("compiler"), Path("example.cherri"), Path("out.shortcut"), "v2"))
        self.assertEqual(len(args[4]), 108)
        self.assertTrue(json.loads(stdout.getvalue())["unitCallObserved"])

    def test_compile_without_provider_stops_before_compiler(self):
        with mock.patch.object(CONSUMER, "load_adapter", return_value=ADAPTER), \
                mock.patch.object(ADAPTER, "compile_source") as compile_call, \
                contextlib.redirect_stderr(io.StringIO()) as stderr:
            status = CONSUMER.main(["compile", "example.cherri", "--output", "out.shortcut", "--compiler", "compiler"])
        self.assertEqual(status, 1)
        self.assertEqual(json.loads(stderr.getvalue())["code"], "E_PROVIDER_DISABLED")
        compile_call.assert_not_called()


    def test_compile_forwards_exact_occurrence_selections_to_original_adapter(self):
        identifier = "com.sindresorhus.Actions.ApplyCaptureDateIntent"
        path = self.root / "provider.json"
        path.write_text(json.dumps(provider()))
        for mode in ("legacy", "v2"):
            with self.subTest(mode=mode), mock.patch.object(CONSUMER, "load_adapter", return_value=ADAPTER), \
                    mock.patch.object(ADAPTER, "compile_source", return_value={"unitCallObserved": True}) as compile_call, \
                    contextlib.redirect_stdout(io.StringIO()):
                status = CONSUMER.main([
                    "compile", "example.cherri", "--output", "out.shortcut", "--compiler", "compiler",
                    "--mode", mode, "--enable-actions-app", "--provider-state", str(path),
                    "--enable-observed-parameters", "--parameter-variant-at", identifier + "@2=image-output"])
            self.assertEqual(0, status)
            self.assertEqual(mode, compile_call.call_args.args[3])
            self.assertEqual({"include_observed_parameters": True,
                              "parameter_variant_occurrences": {identifier: {2: "image-output"}}},
                             compile_call.call_args.kwargs)

    def test_duplicate_occurrence_selection_stops_before_original_compiler(self):
        selection = "com.sindresorhus.Actions.ApplyCaptureDateIntent@2=image-output"
        path = self.root / "provider.json"
        path.write_text(json.dumps(provider()))
        with mock.patch.object(CONSUMER, "load_adapter", return_value=ADAPTER), \
                mock.patch.object(ADAPTER, "compile_source") as compile_call, \
                contextlib.redirect_stderr(io.StringIO()) as stderr:
            status = CONSUMER.main([
                "compile", "example.cherri", "--output", "out.shortcut", "--compiler", "compiler",
                "--enable-actions-app", "--provider-state", str(path), "--enable-observed-parameters",
                "--parameter-variant-at", selection, "--parameter-variant-at", selection])
        self.assertEqual(1, status)
        self.assertEqual("E_PARAMETER_OCCURRENCE", json.loads(stderr.getvalue())["code"])
        compile_call.assert_not_called()

    def test_occurrence_selection_does_not_activate_an_absent_provider(self):
        with mock.patch.object(CONSUMER, "load_adapter", return_value=ADAPTER), \
                mock.patch.object(ADAPTER, "compile_source") as compile_call, \
                contextlib.redirect_stderr(io.StringIO()) as stderr:
            status = CONSUMER.main([
                "compile", "example.cherri", "--output", "out.shortcut", "--compiler", "compiler",
                "--parameter-variant-at", "com.sindresorhus.Actions.ApplyCaptureDateIntent@2=image-output"])
        self.assertEqual(1, status)
        self.assertEqual("E_PROVIDER_DISABLED", json.loads(stderr.getvalue())["code"])
        compile_call.assert_not_called()

    def test_occurrence_option_is_not_a_catalog_or_snippet_selector(self):
        for command in (["search"], ["reference"], ["describe", "appActionsApplyCaptureDate"],
                        ["snippet", "appActionsApplyCaptureDate"]):
            with self.subTest(command=command), contextlib.redirect_stderr(io.StringIO()):
                with self.assertRaises(SystemExit) as caught:
                    CONSUMER.main(command + ["--parameter-variant-at",
                                             "com.sindresorhus.Actions.ApplyCaptureDateIntent@2=image-output"])
            self.assertEqual(2, caught.exception.code)


@unittest.skipUnless(shutil.which("git"), "source-package controls require real Git")
class ActionsSkillPackageTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.temporary = tempfile.TemporaryDirectory(prefix="cherri-actions-package-")
        cls.addClassCleanup(cls.temporary.cleanup)
        cls.root = Path(cls.temporary.name)
        cls.repo = cls.root / "fixture-repository"
        cls.repo.mkdir()
        # This deliberately minimal repository is a package-integrity fixture,
        # not an installed Skill or a compiler/source qualification authority.
        for name in ("SKILL.md", "scripts/actions-app.sh"):
            destination = cls.repo / "skills/cherri-shortcuts" / name
            destination.parent.mkdir(parents=True, exist_ok=True)
            destination.write_bytes((ROOT / "skills/cherri-shortcuts" / name).read_bytes())
        for name in ("setup.sh", "self-test.sh", "common.sh", "json-object.awk",
                     "installation.sh", "build.sh", "prepare-edit.sh"):
            (cls.repo / "skills/cherri-shortcuts/scripts" / name).write_text("# package-integrity fixture; not executed\n")
        (cls.repo / "LICENSE").write_text("Public package-integrity fixture.\n")
        manifest = {"compilerCommit": "1" * 40, "docsCommit": "2" * 40,
                    "schemaFingerprint": "3" * 64, "codecFingerprint": "4" * 64,
                    "macroFingerprint": "5" * 64}
        (cls.repo / "skills/cherri-shortcuts/compatibility-manifest.json").write_text(json.dumps(manifest))
        for name in PACKAGER.ACTIONS_PROVIDER_FILES:
            destination = cls.repo / name
            destination.parent.mkdir(parents=True, exist_ok=True)
            destination.write_bytes((ROOT / name).read_bytes())
        cls.git("init", "-q")
        cls.git("add", "--", ".")
        cls.git("-c", "user.name=Cherri fixture", "-c", "user.email=fixture@example.invalid",
                "commit", "-qm", "Synthetic package integrity fixture")
        cls.commit = cls.git("rev-parse", "HEAD").strip()
        cls.files, cls.receipt = PACKAGER.expected_package(cls.repo, cls.commit, "source")
        cls.archive = cls.root / "skill.zip"
        PACKAGER.create_archive(cls.archive, cls.files)
        cls.unpacked = cls.root / "unpacked"
        PACKAGER.verify_archive(cls.archive, cls.files, cls.unpacked)

    @classmethod
    def git(cls, *arguments):
        return subprocess.check_output(["git", *arguments], cwd=cls.repo, text=True, timeout=10,
                                       stderr=subprocess.PIPE)

    def test_committed_provider_bytes_and_modes_are_in_the_archive(self):
        with zipfile.ZipFile(self.archive) as archive:
            for name in PACKAGER.ACTIONS_PROVIDER_FILES:
                target = "cherri-shortcuts/providers/actions-app/" + name.removeprefix("tools/actions-app/")
                self.assertEqual(archive.read(target), (ROOT / name).read_bytes())
                self.assertEqual(archive.getinfo(target).external_attr >> 16, 0o100644)
            self.assertNotIn("cherri-shortcuts/providers/actions-app/tests/test_actions_consumers.py", archive.namelist())
        self.assertIsNone(self.receipt["runtime"])
        self.assertEqual(self.receipt["skillCommit"], self.commit)

    def test_installed_search_needs_neither_checkout_nor_compiler(self):
        unrelated = self.root / "unrelated"
        unrelated.mkdir(exist_ok=True)
        (unrelated / "actions_app.py").write_text("raise RuntimeError('wrong working-directory module')\n")
        script = self.unpacked / "cherri-shortcuts/scripts/actions-app.sh"
        result = subprocess.run(["sh", str(script), "search", "--query", "appActionsIsOnline"],
                                cwd=unrelated, capture_output=True, text=True, timeout=20,
                                env={**os.environ, "CHERRI_BIN": "/does/not/exist", "PYTHONPATH": str(unrelated)})
        self.assertEqual(result.returncode, 0, result.stderr)
        data = json.loads(result.stdout)
        self.assertEqual(data["actions"][0]["cherriName"], "appActionsIsOnline")
        self.assertFalse(data["catalog"]["providerEnabled"])
        self.assertFalse(data["actions"][0]["canInsert"])

    def test_installed_snippet_uses_actual_shared_provider_gates(self):
        state = self.root / "synthetic-provider.json"
        state.write_text(json.dumps(provider()))
        script = self.unpacked / "cherri-shortcuts/scripts/actions-app.sh"
        result = subprocess.run(["sh", str(script), "snippet", "appActionsIsOnline", "--enable-actions-app",
                                 "--provider-state", str(state), "--platform", "macos"],
                                cwd=self.root, capture_output=True, text=True, timeout=20)
        self.assertEqual(result.returncode, 0, result.stderr)
        data = json.loads(result.stdout)
        self.assertEqual(data["insertionSnippet"], "appActionsIsOnline()")
        self.assertIn("AppIntentDescriptor", data["standaloneSource"])
        self.assertFalse(data["nativeRuntimeVerified"])

    def test_missing_shared_provider_is_not_a_successful_package(self):
        self.git("rm", "--", "tools/actions-app/consumer.py")
        missing_tree = self.git("write-tree").strip()
        env = {**os.environ, "GIT_AUTHOR_NAME": "Fixture", "GIT_AUTHOR_EMAIL": "fixture@example.invalid",
               "GIT_COMMITTER_NAME": "Fixture", "GIT_COMMITTER_EMAIL": "fixture@example.invalid"}
        missing_commit = subprocess.check_output(["git", "commit-tree", missing_tree, "-m", "Missing provider fixture"],
                                                 cwd=self.repo, env=env, text=True, timeout=10).strip()
        try:
            with self.assertRaisesRegex(ValueError, "shared Actions provider package is incomplete"):
                PACKAGER.committed_files(self.repo, missing_commit)
        finally:
            self.git("restore", "--source=" + self.commit, "--staged", "--worktree", "--", "tools/actions-app/consumer.py")

    def test_corrupt_provider_archive_fails_exact_byte_verification(self):
        damaged = self.root / "damaged.zip"
        with zipfile.ZipFile(self.archive) as original, zipfile.ZipFile(damaged, "w") as archive:
            for info in original.infolist():
                data = original.read(info)
                if info.filename.endswith("/actions_app.py"):
                    data = data.replace(b"provider", b"PROVIDER", 1)
                archive.writestr(info, data)
        with self.assertRaisesRegex(ValueError, "archive bytes mismatch"):
            PACKAGER.verify_archive(damaged, self.files)

    def test_historical_skill_without_wrapper_retains_its_package_inventory(self):
        self.git("rm", "--", "skills/cherri-shortcuts/scripts/actions-app.sh")
        historical_tree = self.git("write-tree").strip()
        env = {**os.environ, "GIT_AUTHOR_NAME": "Fixture", "GIT_AUTHOR_EMAIL": "fixture@example.invalid",
               "GIT_COMMITTER_NAME": "Fixture", "GIT_COMMITTER_EMAIL": "fixture@example.invalid"}
        historical_commit = subprocess.check_output(["git", "commit-tree", historical_tree, "-m", "Historical Skill fixture"],
                                                    cwd=self.repo, env=env, text=True, timeout=10).strip()
        try:
            files, _ = PACKAGER.committed_files(self.repo, historical_commit)
            self.assertFalse(any(path.startswith("cherri-shortcuts/providers/") for path in files))
            self.assertIn("cherri-shortcuts/SKILL.md", files)
        finally:
            self.git("restore", "--source=" + self.commit, "--staged", "--worktree", "--", "skills/cherri-shortcuts/scripts/actions-app.sh")


if __name__ == "__main__":
    unittest.main()
