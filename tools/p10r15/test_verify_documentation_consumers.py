"""Collector controls use actual pinned shell scripts and explicitly modeled HTTP.

These tests do not publish a website, install an Apple app, or produce a
production acceptance record. Temporary Git repositories have synthetic data.
"""
import copy
import importlib.util
import json
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest


HERE = Path(__file__).resolve().parent
SPEC = importlib.util.spec_from_file_location("documentation_consumers", HERE / "verify_documentation_consumers.py")
GATE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(GATE)


class DocumentationCollectorTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory(prefix="cherri-d03-collector-model-")
        self.root = Path(self.temporary.name)
        self.source = self.root / "source"
        self.docs = self.root / "docs"
        self.skill = self.root / "installed-skill"
        for directory, origin in ((self.source, GATE.COMPILER_ORIGIN), (self.docs, GATE.DOCS_ORIGIN)):
            directory.mkdir()
            self.git(directory, "init", "-q")
            self.git(directory, "config", "core.autocrlf", "false")
            self.git(directory, "config", "user.name", "Synthetic D03 verifier test")
            self.git(directory, "config", "user.email", "synthetic@example.invalid")
            self.git(directory, "remote", "add", "origin", origin)
        for name in GATE.SOURCE_PATHS:
            target = self.docs / name
            target.parent.mkdir(exist_ok=True)
            target.write_text("# Current documentation\nshow(\"synthetic public control\")\n")
        (self.docs / "fork-language/triggers.md").write_text(
            "# Cherri native trigger reference\n\n**Trigger Fingerprint:** " + "4" * 64 +
            "\n\n## notification\n\nNative identifier: `WFNotificationTrigger`.\n")
        (self.docs / "language").mkdir()
        (self.docs / "language/raw-actions.md").write_text("# Historical reference\naction rawAction\n")
        self.docs_commit = self.commit(self.docs)
        self.pins = {"skillVersion": "2.0.0", "languageVersion": "2.0", "catalogSchemaVersion": "3.0",
                     "compilerRepo": GATE.COMPILER_ORIGIN, "docsRepo": GATE.DOCS_ORIGIN,
                     "compilerCommit": "a" * 40, "docsCommit": self.docs_commit,
                     "schemaFingerprint": "1" * 64, "codecFingerprint": "2" * 64, "macroFingerprint": "3" * 64}
        original = HERE.parents[1] / "skills/cherri-shortcuts"
        for name in GATE.SKILL_PATHS:
            if name == "compatibility-manifest.json":
                continue
            target = self.source / "skills/cherri-shortcuts" / name
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes((original / name).read_bytes())
        (self.source / "skills/cherri-shortcuts/compatibility-manifest.json").write_text(
            json.dumps(self.pins, indent=2) + "\n")
        self.implementation = self.commit(self.source)
        shutil.copytree(self.source / "skills/cherri-shortcuts", self.skill)
        self.bodies = {route: ("Synthetic fixture for " + route).encode() for route, _ in GATE.ROUTES}
        self.bodies["fork-language/actions"] = b"<html>Current generated show action</html>"
        self.bodies["fork-language/triggers"] = b"<html>Current generated notification trigger</html>"
        self.bodies["assets/js/search-data.json"] = self.encode({
            "0": {"doc": "Actions", "title": "show", "content": "Current V2 show",
                  "url": "/cherrilang.org/fork-language/actions#show",
                  "relUrl": "/fork-language/actions#show"},
            "1": {"doc": "Guide", "title": "Current guide", "content": "Current V2 guide",
                  "url": "/cherrilang.org/fork-language/guide", "relUrl": "/fork-language/guide"},
            "2": {"doc": "Triggers", "title": "notification", "content": "WFNotificationTrigger",
                  "url": "/cherrilang.org/fork-language/triggers#notification",
                  "relUrl": "/fork-language/triggers#notification"},
        })
        self.build = {
            "formatVersion": 2, "baseUrl": "/cherrilang.org", "publicationOrigin": "https://davidpovarsky.github.io",
            "currentSearchRoutes": ["/cherrilang.org", "/cherrilang.org/fork-language",
                                    "/cherrilang.org/fork-language/actions", "/cherrilang.org/fork-language/guide",
                                    "/cherrilang.org/fork-language/migration", "/cherrilang.org/fork-language/triggers"],
            "verifiedLocalLinks": 5, "historicalSearchEntries": 0,
            "docsCommit": self.docs_commit, "compilerCommit": self.pins["compilerCommit"],
            "sourceTreeClean": True, "sourceReferenceSha256": GATE.digest((self.docs / "fork-language/actions.md").read_bytes()),
            "renderedActionPage": "fork-language/actions.html",
            "renderedActionPageSha256": GATE.digest(self.bodies["fork-language/actions"]),
            "searchIndexSha256": GATE.digest(self.bodies["assets/js/search-data.json"]),
            "schemaFingerprints": [self.pins["schemaFingerprint"], self.pins["macroFingerprint"]],
            "nativeActionCount": 1, "renderedReferenceSignatures": 1,
            "searchEntries": 3, "actionSearchEntries": 1, "sitePublished": False,
            "sourceTriggerReferenceSha256": GATE.digest((self.docs / "fork-language/triggers.md").read_bytes()),
            "renderedTriggerPage": "fork-language/triggers.html",
            "renderedTriggerPageSha256": GATE.digest(self.bodies["fork-language/triggers"]),
            "triggerFingerprint": "4" * 64, "triggerFamilyCount": 1, "triggerSearchEntries": 1,
        }
        diagnostics = (
            "Default search includes a historical route: /language/obsolete",
            "Search result URL does not match its project-base route",
            "Search client does not load and use the verified project URLs",
            "Home page lacks its unique current-guide entry point",
            "Built site is missing a unique page: /assets/missing-control.png",
            "rendered action page lost canonical metadata: fingerprints=[]",
            "rendered trigger page lost canonical trigger metadata",
            "rendered trigger page lost canonical trigger metadata",
            "trigger search index lost canonical trigger metadata",
        )
        self.controls = {"formatVersion": 1, "docsCommit": self.docs_commit,
                         "compilerCommit": self.pins["compilerCommit"],
                         "passed": 9, "failed": 0, "skipped": 0, "artifactsRestoredExactly": True,
                         "controls": [{"name": name, "rejected": True, "diagnostic": diagnostic}
                                      for name, diagnostic in zip(GATE.CONTROL_NAMES, diagnostics)]}
        self.deployment = {"headSha": self.docs_commit, "conclusion": "success", "status": "completed",
                           "url": "https://github.com/davidpovarsky/cherrilang.org/actions/runs/123456",
                           "jobs": [{"name": name, "conclusion": "success", "status": "completed"}
                                    for name in ("build", "deploy")]}
        self.build_path, self.controls_path, self.deploy_path = [
            self.root / name for name in ("build.json", "controls.json", "deployment.json")]
        self.write_metadata()

    def tearDown(self):
        self.temporary.cleanup()

    @staticmethod
    def encode(value):
        return (json.dumps(value, indent=2) + "\n").encode()

    @staticmethod
    def git(root, *args):
        return subprocess.check_output(["git", "-C", str(root), *args], stderr=subprocess.PIPE).decode().strip()

    def commit(self, root):
        self.git(root, "add", ".")
        self.git(root, "commit", "-q", "-m", "Synthetic D03 fixture")
        return self.git(root, "rev-parse", "HEAD")

    def write_metadata(self):
        for path, value in ((self.build_path, self.build), (self.controls_path, self.controls),
                            (self.deploy_path, self.deployment)):
            path.write_bytes(self.encode(value))

    def fetch(self, route):
        return self.bodies[route], {"Content-Type": "application/json" if route.endswith(".json") else "application/javascript" if route.endswith(".js") else "text/html"}

    def collect(self, suffix="proof", execute=GATE.execute_owned):
        return GATE.collect(self.source, self.skill, self.docs, self.implementation,
                            self.build_path, self.controls_path, self.deploy_path, self.root / suffix,
                            fetch=self.fetch, execute=execute)

    def test_actual_installed_shell_matrix_with_explicitly_modeled_http(self):
        report, record = self.collect()
        self.assertEqual(len(report["searchCases"]), 9)
        self.assertEqual(len(report["httpObservations"]), 8)
        self.assertEqual(len(record["artifacts"]), 39)
        self.assertEqual(record["requirements"], ["D03"])
        self.assertEqual(record["tier"], "docs")
        self.assertEqual(report["before"], report["after"])
        self.assertEqual(self.git(self.source, "status", "--porcelain"), "")
        self.assertEqual(self.git(self.docs, "status", "--porcelain"), "")
        self.assertNotIn("appIntegration", record["assertions"])

    def test_installed_wrapper_drift_is_rejected_before_execution(self):
        for name in ("scripts/search-docs.sh", "scripts/common.sh", "scripts/json-object.awk"):
            path = self.skill / name
            original = path.read_bytes()
            try:
                path.write_bytes(original + b"\n# drift\n")
                with self.subTest(path=name), self.assertRaisesRegex(ValueError, "Installed Skill bytes differ"):
                    self.collect("drift-" + path.name)
            finally:
                path.write_bytes(original)

    def test_repository_copy_cannot_claim_installed_consumer(self):
        self.skill = self.source / "skills/cherri-shortcuts"
        with self.assertRaisesRegex(ValueError, "installed/packaged Skill"):
            self.collect()

    def test_dirty_and_wrong_origin_docs_are_rejected(self):
        (self.docs / "untracked.txt").write_text("control")
        with self.assertRaisesRegex(ValueError, "Dirty checkout"):
            self.collect("dirty")
        (self.docs / "untracked.txt").unlink()
        self.git(self.docs, "remote", "set-url", "origin", "https://example.invalid/docs.git")
        with self.assertRaisesRegex(ValueError, "origin mismatch"):
            self.collect("wrong-origin")

    def test_actual_error_controls_cannot_be_changed_to_success(self):
        for name, args in (("invalid-regex", ["["]), ("missing-current", [GATE.MISSING_QUERY])):
            def corrupted(command, env, cwd, target=args):
                if command[2:] == target:
                    return 0, b"", b"", False
                return GATE.execute_owned(command, env, cwd)
            with self.subTest(name=name), self.assertRaises(ValueError):
                self.collect("false-pass-" + name, corrupted)

    def test_timeout_and_historical_result_are_rejected(self):
        def timeout(command, env, cwd):
            return 0, b"", b"", True
        with self.assertRaisesRegex(ValueError, "timed out"):
            self.collect("timeout", timeout)

        def historical(command, env, cwd):
            if command[2:] == ["show"]:
                return 0, (str(self.docs / "language/old.md") + ":1:show old\n").encode(), b"", False
            return GATE.execute_owned(command, env, cwd)
        with self.assertRaisesRegex(ValueError, "escape"):
            self.collect("historical", historical)

    def test_live_bytes_must_match_the_pinned_deployment_build(self):
        self.bodies["fork-language/actions"] += b"changed"
        with self.assertRaisesRegex(ValueError, "Live action page differs"):
            self.collect()

    def test_historical_and_unbased_search_remain_rejected_when_hashes_are_recomputed(self):
        original = copy.deepcopy(self.bodies)
        for name, update in (
                ("historical", {"url": "/cherrilang.org/language/old", "relUrl": "/language/old"}),
                ("unbased", {"url": "/fork-language/actions#show"})):
            with self.subTest(name=name):
                self.bodies = copy.deepcopy(original)
                data = json.loads(self.bodies["assets/js/search-data.json"])
                data["0"].update(update)
                self.bodies["assets/js/search-data.json"] = self.encode(data)
                self.build["searchIndexSha256"] = GATE.digest(self.bodies["assets/js/search-data.json"])
                self.write_metadata()
                with self.assertRaisesRegex(ValueError, "Historical|Unbased"):
                    self.collect(name)

    def test_trigger_source_metadata_and_live_bytes_are_bound(self):
        original = copy.deepcopy(self.build)
        for key, value in (("sourceTriggerReferenceSha256", "0" * 64),
                           ("triggerFingerprint", "0" * 64), ("triggerFamilyCount", 0),
                           ("triggerSearchEntries", 0)):
            self.build = copy.deepcopy(original)
            self.build[key] = value
            self.write_metadata()
            with self.subTest(field=key), self.assertRaisesRegex(ValueError, "trigger reference differs"):
                self.collect("trigger-" + key)
        self.build = original
        self.write_metadata()
        self.bodies["fork-language/triggers"] += b"changed"
        with self.assertRaisesRegex(ValueError, "Live trigger page differs"):
            self.collect("trigger-live-drift")

    def test_missing_trigger_search_is_rejected_after_rehash(self):
        data = json.loads(self.bodies["assets/js/search-data.json"])
        del data["2"]
        self.bodies["assets/js/search-data.json"] = self.encode(data)
        self.build["searchIndexSha256"] = GATE.digest(self.bodies["assets/js/search-data.json"])
        self.build["searchEntries"] = len(data)
        self.write_metadata()
        with self.assertRaisesRegex(ValueError, "trigger search differs"):
            self.collect()

    def test_installed_trigger_query_requires_generated_trigger_hit(self):
        def hidden(command, env, cwd):
            if command[2:] == ["WFNotificationTrigger"]:
                return 0, (str(self.docs / "fork-language/guide.md") + ":1:WFNotificationTrigger\n").encode(), b"", False
            return GATE.execute_owned(command, env, cwd)
        with self.assertRaisesRegex(ValueError, "trigger search does not reach"):
            self.collect(execute=hidden)

    def test_failed_stale_duplicate_or_incomplete_publication_is_rejected(self):
        original = copy.deepcopy(self.deployment)
        for name, change in (
                ("failed", lambda d: d.update(conclusion="failure")),
                ("stale", lambda d: d.update(headSha="b" * 40)),
                ("missing", lambda d: d.update(jobs=d["jobs"][:1])),
                ("duplicate", lambda d: d["jobs"].append(copy.deepcopy(d["jobs"][0])))):
            self.deployment = copy.deepcopy(original)
            change(self.deployment)
            self.write_metadata()
            with self.subTest(name=name), self.assertRaises(ValueError):
                self.collect(name)

    def test_site_controls_require_all_independent_actual_diagnostics(self):
        original = copy.deepcopy(self.controls)
        for name, change in (
                ("missing", lambda d: d["controls"].pop()),
                ("duplicate", lambda d: d["controls"].__setitem__(1, copy.deepcopy(d["controls"][0]))),
                ("empty", lambda d: d["controls"][0].update(diagnostic="")),
                ("not-restored", lambda d: d.update(artifactsRestoredExactly=False))):
            self.controls = copy.deepcopy(original)
            change(self.controls)
            self.write_metadata()
            with self.subTest(name=name), self.assertRaises(ValueError):
                self.collect(name)

    def test_duplicate_json_and_nonempty_output_fail_closed(self):
        with self.assertRaisesRegex(ValueError, "Duplicate JSON"):
            GATE.load_json(b'{"passed":6,"passed":0}')
        with self.assertRaisesRegex(ValueError, "Nonfinite JSON"):
            GATE.load_json(b'{"duration":NaN}')
        output = self.root / "occupied"
        output.mkdir()
        (output / "keep.txt").write_text("unchanged")
        with self.assertRaisesRegex(ValueError, "not empty"):
            self.collect("occupied")
        self.assertEqual((output / "keep.txt").read_text(), "unchanged")

    def enable_current_site_model(self, *, preview=False):
        # Additional synthetic receipts model the original site's 19 controls;
        # none of the historical fixture or its original tests is replaced.
        (self.docs / "fork-language/actions.md").write_text(
            "# Actions\n\n## Module: General\n\n### `show`\n\nshow(\"synthetic public control\")\n")
        search = json.loads(self.bodies["assets/js/search-data.json"])
        search["action-overview"] = {"doc": "Actions", "title": "Actions", "content": "Current show action",
                                     "relUrl": "/fork-language/actions", "url": "/cherrilang.org/fork-language/actions"}
        self.build.update(actionHeadingCount=1, actionSearchSectionCount=1,
                          actionPageSearchEntries=1, actionAnchorBindingsVerified=True, actionSearchEntries=2)
        added = [
            ("missing-action-heading-with-text-retained", "rendered action page lost canonical heading identities"),
            ("missing-action-anchor-with-text-retained", "rendered action page lost unique action anchors"),
            ("broken-action-heading-self-link", "rendered action page has an unbound action heading link"),
            ("broken-action-heading-accessible-label", "rendered action page has an unbound action heading link"),
            ("duplicate-action-anchor-with-text-retained", "rendered action page lost unique action anchors"),
            ("changed-action-heading-with-signature-retained", "rendered action page lost canonical heading identities"),
            ("broken-action-search-anchor-with-text-retained", "action search index lost canonical section anchors"),
            ("duplicate-action-search-module-with-text-retained", "action search index lost canonical section anchors"),
            ("unbound-action-search-page-title", "action search index lost canonical section anchors"),
            ("action-search-name-prefix-is-not-identity", "action search index lost action identity in its canonical section"),
        ]
        if preview:
            source = b"---\ntitle: Shortcut Preview\npermalink: /fork-language/preview\n---\n\n# Shortcut Preview\n"
            (self.docs / "fork-language/preview.md").write_bytes(source)
            self.bodies["fork-language/preview"] = b"<h1>Shortcut Preview</h1><p>Synthetic modeled public page</p>"
            search["preview-overview"] = {"doc": "Shortcut Preview", "title": "Shortcut Preview", "content": "Local shortcut selection",
                                          "relUrl": "/fork-language/preview", "url": "/cherrilang.org/fork-language/preview"}
            self.build["currentSearchRoutes"] = sorted(self.build["currentSearchRoutes"] + ["/cherrilang.org/fork-language/preview"])
            self.build.update(sourcePreviewPageSha256=GATE.digest(source), renderedPreviewPage="fork-language/preview.html",
                              renderedPreviewPageSha256=GATE.digest(self.bodies["fork-language/preview"]),
                              previewSearchEntries=1, previewEntryPointBindingsVerified=True)
            added += [
                ("missing-preview-search-route", "Default search omits a current documentation route"),
                ("duplicate-preview-search-overview", "preview search index lost its canonical page identity"),
                ("unbound-preview-search-title", "preview search index lost its canonical page identity"),
                ("broken-preview-frame-target-with-text-retained", "rendered preview page has an unbound interactive frame"),
                ("missing-preview-fallback-with-text-retained", "rendered preview page has an unbound standalone entry"),
                ("missing-preview-navigation-entry", "rendered preview page is absent from current navigation"),
            ]
        self.docs_commit = self.commit(self.docs)
        self.pins["docsCommit"] = self.docs_commit
        manifest = self.encode(self.pins)
        (self.source / "skills/cherri-shortcuts/compatibility-manifest.json").write_bytes(manifest)
        (self.skill / "compatibility-manifest.json").write_bytes(manifest)
        self.implementation = self.commit(self.source)
        self.bodies["assets/js/search-data.json"] = self.encode(search)
        self.build.update(docsCommit=self.docs_commit, searchEntries=len(search),
                          searchIndexSha256=GATE.digest(self.bodies["assets/js/search-data.json"]),
                          sourceReferenceSha256=GATE.digest((self.docs / "fork-language/actions.md").read_bytes()))
        self.controls["controls"] += [{"name": name, "rejected": True, "diagnostic": diagnostic}
                                      for name, diagnostic in added]
        self.controls.update(docsCommit=self.docs_commit, passed=len(self.controls["controls"]))
        self.deployment["headSha"] = self.docs_commit
        self.write_metadata()

    def test_current_nineteen_site_controls_keep_original_consumer_shape(self):
        self.enable_current_site_model()
        report, record = self.collect()
        self.assertEqual(len(self.controls["controls"]), 19)
        self.assertEqual(len(report["httpObservations"]), 8)
        self.assertEqual(len(record["artifacts"]), 39)
        self.assertNotIn("previewSourceFile", report)

    def test_preview_is_additive_to_all_original_source_and_http_artifacts(self):
        self.enable_current_site_model(preview=True)
        report, record = self.collect()
        self.assertEqual(len(self.controls["controls"]), 25)
        self.assertEqual([row["path"] for row in report["sourceFiles"]], list(GATE.SOURCE_PATHS))
        self.assertEqual([row["route"] for row in report["httpObservations"][:8]], [route for route, _ in GATE.ROUTES])
        self.assertEqual(len(report["httpObservations"]), 9)
        self.assertEqual(len(record["artifacts"]), 41)
        self.assertEqual(report["previewSourceFile"]["path"], "fork-language/preview.md")
        self.assertEqual(report["before"], report["after"])
        self.assertEqual(report["before"]["docs/fork-language/preview.md"], self.build["sourcePreviewPageSha256"])

    def test_preview_cannot_drop_action_identities_or_legacy_routes(self):
        self.enable_current_site_model(preview=True)
        original = copy.deepcopy(self.build)
        for field in ("actionHeadingCount", "actionSearchSectionCount", "actionPageSearchEntries", "actionAnchorBindingsVerified"):
            del self.build[field]
        self.write_metadata()
        with self.assertRaisesRegex(ValueError, "cannot omit action identity controls"):
            self.collect("downgrade")
        for route in original["currentSearchRoutes"]:
            self.build = copy.deepcopy(original)
            self.build["currentSearchRoutes"].remove(route)
            self.write_metadata()
            with self.subTest(route=route), self.assertRaisesRegex(ValueError, "Site current routes differ"):
                self.collect("missing-route-" + route.rsplit("/", 1)[-1])

    def test_preview_metadata_is_mandatory_typed_and_source_bound(self):
        self.enable_current_site_model(preview=True)
        original = copy.deepcopy(self.build)
        fields = ("sourcePreviewPageSha256", "renderedPreviewPage", "renderedPreviewPageSha256",
                  "previewSearchEntries", "previewEntryPointBindingsVerified")
        changes = [("missing-" + field, lambda d, f=field: d.pop(f)) for field in fields]
        changes += [("null-" + field, lambda d, f=field: d.update({f: None})) for field in fields]
        changes += [("source-drift", lambda d: d.update(sourcePreviewPageSha256="0" * 64)),
                    ("string-count", lambda d: d.update(previewSearchEntries="1")),
                    ("boolean-count", lambda d: d.update(previewSearchEntries=True)),
                    ("duplicate-count", lambda d: d.update(previewSearchEntries=2)),
                    ("false-binding", lambda d: d.update(previewEntryPointBindingsVerified=False))]
        for name, change in changes:
            self.build = copy.deepcopy(original)
            change(self.build)
            self.write_metadata()
            with self.subTest(name=name), self.assertRaisesRegex(ValueError, "Preview build metadata"):
                self.collect(name)

    def test_preview_controls_preserve_all_nineteen_and_observed_diagnostics(self):
        self.enable_current_site_model(preview=True)
        original = copy.deepcopy(self.controls)
        for index in range(25):
            self.controls = copy.deepcopy(original)
            self.controls["controls"].pop(index)
            self.controls["passed"] -= 1
            self.write_metadata()
            with self.subTest(missing=index), self.assertRaisesRegex(ValueError, "site causal controls"):
                self.collect("missing-control-" + str(index))
        for name, change in (
                ("duplicate", lambda d: d["controls"].__setitem__(24, copy.deepcopy(d["controls"][23]))),
                ("unrelated-diagnostic", lambda d: d["controls"][24].update(diagnostic="unrelated failure")),
                ("did-not-reject", lambda d: d["controls"][24].update(rejected=False))):
            self.controls = copy.deepcopy(original)
            change(self.controls)
            self.write_metadata()
            with self.subTest(name=name), self.assertRaises(ValueError):
                self.collect(name)

    def test_preview_live_html_cannot_be_replaced(self):
        self.enable_current_site_model(preview=True)
        self.bodies["fork-language/preview"] += b"altered public body"
        with self.assertRaisesRegex(ValueError, "Live Preview page differs"):
            self.collect()

    def test_preview_search_identity_survives_rehashed_corruption(self):
        self.enable_current_site_model(preview=True)
        original = json.loads(self.bodies["assets/js/search-data.json"])
        for name, change in (
                ("missing", lambda d: d.pop("preview-overview")),
                ("duplicate", lambda d: d.update(duplicate=dict(d["preview-overview"]))),
                ("wrong-title", lambda d: d["preview-overview"].update(title="unbound")),
                ("wrong-doc", lambda d: d["preview-overview"].update(doc="unbound")),
                ("empty-content", lambda d: d["preview-overview"].update(content=" ")),
                ("unbound-anchor", lambda d: d["preview-overview"].update(
                    relUrl="/fork-language/preview#unbound", url="/cherrilang.org/fork-language/preview#unbound"))):
            search = copy.deepcopy(original)
            change(search)
            self.bodies["assets/js/search-data.json"] = self.encode(search)
            self.build.update(searchEntries=len(search), searchIndexSha256=GATE.digest(self.bodies["assets/js/search-data.json"]))
            self.write_metadata()
            with self.subTest(name=name), self.assertRaisesRegex(ValueError, "Preview search identity"):
                self.collect(name)

    def test_preview_git_failure_and_link_are_never_historical_absence(self):
        with self.assertRaises(subprocess.CalledProcessError):
            GATE.pinned_preview(self.docs, "0" * 40)
        target = self.docs / "fork-language/preview.md"
        target.symlink_to("guide.md")
        commit = self.commit(self.docs)
        with self.assertRaisesRegex(ValueError, "not one regular Git blob"):
            GATE.pinned_preview(self.docs, commit)


if __name__ == "__main__":
    unittest.main()
