import copy
import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest import mock

import editor_publication_probe as probe
import editor_swift_intake as intake


class EditorPublicationProbeIntakeTests(unittest.TestCase):
    def control_rows(self):
        # Synthetic intake controls only; never passed to a production registrar.
        return [
            {"event": "control", "name": name, "result": "PASS",
             "scope": "controlled adapter; actual production method body", "observation": {}}
            for name in sorted(probe.CONTROL_NAMES)
        ] + [{"event": "summary", "controls": len(probe.CONTROL_NAMES), "failed": 0, "uiExecuted": False, "realCompilerExecuted": False}]

    def test_synthetic_complete_parser_control(self):
        controls, summary = probe.inspect_output("\n".join(json.dumps(row) for row in self.control_rows()).encode())
        self.assertEqual(len(probe.ORIGINAL_CONTROL_NAMES), 26)
        self.assertEqual(len(probe.DOCUMENT_CONTROL_NAMES), 12)
        prior_names = probe.ORIGINAL_CONTROL_NAMES | probe.DOCUMENT_CONTROL_NAMES
        self.assertEqual(len(prior_names), 38)
        observed_names = {row["name"] for row in controls}
        self.assertEqual(observed_names - prior_names, {
            "provider_activation_blocks_build", "provider_issue_blocks_build",
            "provider_generation_discards_build", "provider_issue_discards_build",
            "provider_generation_discards_completion", "provider_filters_completion",
            "language_analysis_owner_forwarded", "language_completion_owner_forwarded",
            "language_completion_owner_changed_drops_result", "language_completion_document_changed_drops_result",
            "language_completion_generation_changed_drops_result", "language_completion_closed_owner_drops_result",
            "language_completion_missing_owner_does_not_dispatch", "language_completion_unregistered_owner_does_not_dispatch",
        })
        self.assertEqual(len(controls), 52)
        self.assertEqual(summary["failed"], 0)

    def test_rejects_selection_scope_and_summary_mutations(self):
        for name in ("missing", "duplicate", "unknown", "wrong_event", "unearned_ui", "unearned_compiler", "dropped_failure", "boolean_count", "invalid_result"):
            with self.subTest(name=name):
                rows = self.control_rows()
                if name == "missing": rows.pop(0)
                elif name == "duplicate": rows[1] = copy.deepcopy(rows[0])
                elif name == "unknown": rows[0]["name"] = "foreign"
                elif name == "wrong_event": rows[0]["event"] = "unused"
                elif name == "unearned_ui": rows[-1]["uiExecuted"] = True
                elif name == "unearned_compiler": rows[-1]["realCompilerExecuted"] = True
                elif name == "dropped_failure": rows[0]["result"] = "FAIL"
                elif name == "boolean_count": rows[-1]["failed"] = False
                elif name == "invalid_result": rows[0]["result"] = "SKIP"
                with self.assertRaises(ValueError):
                    probe.inspect_output("\n".join(json.dumps(row) for row in rows).encode())

    def test_preserves_failed_actual_control_outcome(self):
        rows = self.control_rows()
        rows[0]["result"] = "FAIL"
        rows[-1]["failed"] = 1
        controls, summary = probe.inspect_output("\n".join(json.dumps(row) for row in rows).encode())
        self.assertEqual(controls[0]["result"], "FAIL")
        self.assertEqual(summary["failed"], 1)

    def test_region_requires_unique_unconditional_ordered_ownership(self):
        self.assertEqual(probe.region("A\nbody\nB", "A", "B"), "A\nbody")
        for text in ("A A body B", "A body", "B body A", "A\n#if false\nbody\nB"):
            with self.subTest(text=text), self.assertRaises(ValueError):
                probe.region(text, "A", "B")

    def test_workspace_draft_contract(self):
        repo = Path(__file__).resolve().parents[2]
        app = repo / "ios/CherriApp"
        generated, files = probe.generate(repo)
        workspace = files["ios/CherriApp/App/WorkspaceView.swift"].decode()
        compact = lambda source: " ".join(source.split())
        template = compact(files["tools/p10r15/editor_publication_probe.swift"].decode())
        signatures = {
            "App/WorkspaceView.swift": (
                "var structuralValidation: CherriActionIdentityRevision?",
                "var historyRestoredRequest: CherriEditorBuildRequest?",
                "var liveSourceEdits: CherriLiveSourceEdits?",
                "var sourceParameterDraftIssue: CompilationDiagnostic?",
                "func adoptCompilation(_ result: CompiledShortcut, identityOrder: [Int?]? = nil, "
                "restoredIdentities: [Int: UUID]? = nil, restoredSelection: Set<String>? = nil)",
            ),
            "Preview/CherriActionIdentityHistory.swift": (
                "final class CherriActionIdentityRevision", "let request: CherriEditorBuildRequest",
                "func prepareVerification() async throws",
                "func identities(for result: CompiledShortcut, documentID: UUID) throws -> [Int: UUID]",
                "func selection(for identities: [Int: UUID]) -> Set<String>",
            ),
            "Documents/CherriDocument.swift": ("var sourceUndoSnapshot: CherriSourceUndoHistory.Snapshot",),
            "Editor/CherriSourceUndoHistory.swift": ("struct Snapshot: Sendable { let documentID: UUID let source: String",),
            "Preview/CherriLiveSourceEdits.swift": ("struct CherriLiveSourceEdits", "request: CherriEditorBuildRequest", "hasIncompleteExpression: Bool"),
        }
        for path, required in signatures.items():
            actual = compact((app / path).read_text())
            for signature in required:
                with self.subTest(path=path, signature=signature):
                    self.assertTrue(signature in actual, "production declaration changed")
                    self.assertTrue(signature in template, "probe declaration missing")
        build = probe.region(workspace, "    private func build(", "\n    @MainActor\n    private func refreshActionCatalog",
                             probe.REVIEWED_BUILD_DEBUG_OBSERVATIONS)
        self.assertIn(build.replace("private func ", "func ", 1), generated)
        self.assertIn("await checkDraftPublication()", generated)

    def test_actual_build_debug_observations_are_preserved_and_fail_closed(self):
        repo = Path(__file__).resolve().parents[2]
        workspace = (repo / "ios/CherriApp/App/WorkspaceView.swift").read_text()
        start = "    private func build("
        end = "\n    @MainActor\n    private func refreshActionCatalog"
        reviewed = probe.REVIEWED_BUILD_DEBUG_OBSERVATIONS
        self.assertEqual(len(reviewed), 3)
        actual = workspace[workspace.index(start):workspace.index(end)].strip()
        self.assertEqual(probe.region(workspace, start, end, reviewed), actual)
        generated, _ = probe.generate(repo)
        self.assertIn(actual.replace("private func ", "func ", 1), generated)
        for block in reviewed:
            self.assertEqual(generated.count(block), 1)
            for label, changed in (
                ("missing", workspace.replace(block, "", 1)),
                ("duplicate", workspace.replace(block, block + "\n" + block, 1)),
                ("foreign_condition", workspace.replace(block, block.replace("#if DEBUG", "#if OTHER"), 1)),
                ("changed_observer", workspace.replace(block, block.replace("shared?", "other?"), 1)),
                ("unreviewed_else", workspace.replace(block, block.replace("#endif", "#else\nreturn\n#endif"), 1)),
            ):
                with self.subTest(label=label, block=block), self.assertRaises(ValueError):
                    probe.region(changed, start, end, reviewed)
        # An extra conditional inside the method is rejected with the allowlist.
        extra = workspace.replace(start, start + "\n#if OTHER\n", 1)
        with self.assertRaises(ValueError):
            probe.region(extra, start, end, reviewed)

    def test_rejects_invalid_process_time_or_status(self):
        original = {"exit_code": 0, "timed_out": False, "within_budget": True, "duration_seconds": 1.0, "timeout_seconds": 2.0}
        self.assertTrue(probe.successful(original))
        for field, value in [("exit_code", False), ("exit_code", 1), ("timed_out", True), ("within_budget", False), ("duration_seconds", 3), ("duration_seconds", -1), ("duration_seconds", float("nan")), ("duration_seconds", float("inf")), ("timeout_seconds", 0)]:
            changed = dict(original); changed[field] = value
            with self.subTest(field=field, value=value):
                self.assertFalse(probe.successful(changed))

    def test_actual_finite_child(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            result = probe.invoke([sys.executable, "-c", "print('OWNED_CONTROL')"], root, root, "child", 5)
            self.assertTrue(probe.successful(result), result)
            self.assertEqual((root / "child.stdout").read_bytes().strip(), b"OWNED_CONTROL")

    def test_actual_timed_out_owned_child_is_not_success(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            result = probe.invoke([sys.executable, "-c", "import time; time.sleep(5)"], root, root, "child", 0.05)
            self.assertTrue(result["timed_out"], result)
            self.assertFalse(probe.successful(result), result)


    def test_actual_generation_owns_request_context_and_wire_dependencies(self):
        repo = Path(__file__).resolve().parents[2]
        generated, files = probe.generate(repo)
        self.assertEqual(set(files), {
            "ios/CherriApp/App/WorkspaceView.swift",
            "ios/CherriApp/Editor/CherriEditorView.swift",
            "ios/CherriApp/Editor/CherriNativeLanguageDocuments.swift",
            "ios/CherriApp/Editor/CherriCompletionRequest.swift",
            "ios/CherriApp/Editor/CherriEditorBuildRequest.swift",
            "ios/CherriApp/Compiler/CherriCompiler.swift",
            "ios/CherriApp/Compiler/CherriDocumentCompileContext.swift",
            "tools/p10r15/editor_publication_probe.py",
            "tools/p10r15/editor_publication_probe.swift",
        })
        workspace = files["ios/CherriApp/App/WorkspaceView.swift"].decode()
        request = probe.region(workspace, "    private var currentBuildRequest:",
                               "\n    @MainActor\n    private func formatSource")
        self.assertIn(request.replace("private var ", "var ", 1), generated)
        compiler = files["ios/CherriApp/Compiler/CherriCompiler.swift"].decode()
        self.assertIn(probe.completion_types(compiler), generated)
        for name in ("CherriCompletionItem", "CherriWirePosition", "CherriWireRange", "CherriTextEditItem"):
            self.assertEqual(generated.count("struct "+name+":"), 1)
        self.assertNotIn("__ACTUAL_", generated)

    def test_wire_dependency_ownership_rejects_missing_duplicate_and_conditional_regions(self):
        repo = Path(__file__).resolve().parents[2]
        original = (repo/"ios/CherriApp/Compiler/CherriCompiler.swift").read_text()
        for marker in ("struct CherriCompletionItem:", "struct CherriWirePosition:", "struct CherriTextEditItem:"):
            for changed in (original.replace(marker, "struct MissingDependency:", 1),
                            original + "\n"+marker,
                            original.replace(marker, marker+"\n#if false\n", 1)):
                with self.subTest(marker=marker, changed=changed[-80:]), self.assertRaises(ValueError):
                    probe.completion_types(changed)

    def assert_intake_generation_boundary(self, files, generated, expected_error):
        # Deliberately incomplete synthetic receipt: it has no compiler process
        # or executable. It may only reach and then FAIL the process gate.
        # Git is an explicit in-memory source adapter; no result is registered.
        repo = Path(__file__).resolve().parents[2]
        source = "a" * 40
        with tempfile.TemporaryDirectory() as temp:
            output = Path(temp)
            generated_bytes = generated.encode("utf-8")
            (output / "editor-publication-generated.swift").write_bytes(generated_bytes)
            receipt = {
                "schema_version": 1, "uiExecuted": False,
                "formalRequirementsProved": [], "sources_unchanged": True,
                "passed": True, "realCompilerExecuted": False,
                "scope": "portable Swift control-flow only, controlled backend adapters",
                "sources": [{"path": name, "bytes": len(raw), "sha256": probe.sha(raw)}
                            for name, raw in sorted(files.items())],
                "generated": {"path": "editor-publication-generated.swift",
                              "bytes": len(generated_bytes),
                              "sha256": probe.sha(generated_bytes)},
            }
            (output / "receipt.json").write_text(json.dumps(receipt), encoding="utf-8")
            def immutable_source(command, timeout):
                self.assertEqual(timeout, 10)
                self.assertEqual(command[:6], ["git", "--no-replace-objects", "-C", str(repo), "cat-file", "blob"])
                self.assertTrue(command[6].startswith(source + ":"))
                return files[command[6][len(source) + 1:]]
            with mock.patch.object(intake.subprocess, "check_output", side_effect=immutable_source) as reads:
                with self.assertRaisesRegex(ValueError, expected_error):
                    intake.verify(repo, source, output, "publication", repo, output)
                self.assertEqual(reads.call_count, len(files))
            self.assertFalse((output / "editor-publication-probe").exists())

    def test_independent_intake_preserves_reviewed_production_debug_body(self):
        repo = Path(__file__).resolve().parents[2]
        generated, files = probe.generate(repo)
        for block in probe.REVIEWED_BUILD_DEBUG_OBSERVATIONS:
            self.assertEqual(generated.count(block), 1)
        # Old intake fails on the conditional instead. Correct intake proves
        # the actual complete generated body before rejecting absent processes.
        self.assert_intake_generation_boundary(
            files, generated, "^failed or changed bounded Swift process$")

    def test_independent_intake_rejects_missing_changed_and_unreviewed_debug_blocks(self):
        repo = Path(__file__).resolve().parents[2]
        generated, files = probe.generate(repo)
        path = "ios/CherriApp/App/WorkspaceView.swift"
        original = files[path].decode("utf-8")
        for block in probe.REVIEWED_BUILD_DEBUG_OBSERVATIONS:
            for label, changed in (
                ("missing", original.replace(block, "", 1)),
                ("duplicate", original.replace(block, block + "\n" + block, 1)),
                ("changed_condition", original.replace(block, block.replace("#if DEBUG", "#if OTHER"), 1)),
                ("changed_observer", original.replace(block, block.replace("shared?", "other?"), 1)),
                ("unreviewed_else", original.replace(block, block.replace("#endif", "#else\nreturn\n#endif"), 1)),
            ):
                with self.subTest(label=label, block=block):
                    self.assert_intake_generation_boundary(
                        {**files, path: changed.encode("utf-8")}, generated,
                        "^reviewed conditional ownership changed$")
        start = "    private func build("
        changed = original.replace(start, start + "\n#if OTHER\n", 1)
        self.assert_intake_generation_boundary(
            {**files, path: changed.encode("utf-8")}, generated,
            "^conditional method ownership is not reviewed$")


if __name__ == "__main__":
    unittest.main()
