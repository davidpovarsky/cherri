#!/usr/bin/env python3
"""Collector controls only; synthetic process payloads never count as compiler evidence."""
import copy
import importlib.util
import json
import os
from pathlib import Path
import plistlib
import subprocess
import sys
import tempfile
import time
import unittest
import zipfile
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import documentation_recovery_intake as intake
SPEC = importlib.util.spec_from_file_location("documentation_recovery_examples", HERE / "documentation_recovery_examples.py")
collector = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(collector)
SOURCE = "a" * 40
FENCE = chr(96) * 3
PINS = {
    "languageVersion": "2.0", "catalogSchemaVersion": "3.0",
    "schemaFingerprint": "b" * 64, "codecFingerprint": "c" * 64,
    "macroFingerprint": "d" * 64,
}
CAPABILITIES = {**PINS, "protocolVersion": "1.0"}
BUILD_INFO = (
    "public-control: go1.25.6\n"
    "\tpath\tgithub.com/electrikmilk/cherri\n"
    "\tbuild\tvcs=git\n"
    "\tbuild\tvcs.revision=" + SOURCE + "\n"
    "\tbuild\tvcs.modified=false\n"
    "\tbuild\tGOOS=linux\n\tbuild\tGOARCH=amd64\n"
).encode()


def synthetic_receipt(command, cwd, code=0):
    return {
        "command": list(command), "cwd": str(cwd),
        "exitCode": code, "timedOut": False, "budgetSeconds": 30,
        "elapsedSeconds": 0.001,
        "stdout": {"path": "synthetic.stdout", "bytes": 0, "sha256": collector.digest(b"")},
        "stderr": {"path": "synthetic.stderr", "bytes": 0, "sha256": collector.digest(b"")},
    }


class IdentityControls(unittest.TestCase):
    def identity(self, caps, pins=None, metadata=BUILD_INFO):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            binary = root / "synthetic-nonexecuted-binary"
            binary.write_bytes(b"PUBLIC_SYNTHETIC_IDENTITY_CONTROL")
            def observed(output, name, command, cwd, budget=30):
                raw = metadata if name == "compiler-build-info" else json.dumps(caps).encode()
                return synthetic_receipt(command, cwd), raw, b""
            with patch.object(collector, "process", observed):
                return collector.compiler_identity(binary, SOURCE, pins or PINS, root)

    def test_documented_capabilities_do_not_invent_compiler_commit_field(self):
        self.assertNotIn("compilerCommit", CAPABILITIES)
        self.identity(CAPABILITIES)

    def test_protocol_is_supported_independently_of_manifest_omission(self):
        caps = {**CAPABILITIES, "compilerCommit": SOURCE}
        self.assertNotIn("protocolVersion", PINS)
        self.identity(caps)

    def test_wrong_vcs_and_capability_values_are_rejected(self):
        pins = {**PINS, "protocolVersion": "1.0"}
        caps = {**CAPABILITIES, "compilerCommit": SOURCE}
        for name, metadata, values in (
            ("wrong-vcs", BUILD_INFO.replace(SOURCE.encode(), b"e" * 40), caps),
            ("dirty-vcs", BUILD_INFO.replace(b"vcs.modified=false", b"vcs.modified=true"), caps),
            ("wrong-role", BUILD_INFO.replace(b"github.com/electrikmilk/cherri\n", b"github.com/electrikmilk/cherri/cmd/cherri-migrate\n"), caps),
            ("wrong-codec", BUILD_INFO, {**caps, "codecFingerprint": "e" * 64}),
            ("wrong-protocol", BUILD_INFO, {**caps, "protocolVersion": "2.0"}),
        ):
            with self.subTest(name=name):
                with self.assertRaises(ValueError):
                    self.identity(values, pins, metadata)


class DeadlineControls(unittest.TestCase):
    def test_real_child_exit_zero_after_original_budget_is_not_success(self):
        original = subprocess.Popen
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            marker = root / "child-started"
            def delayed_launch(*args, **kwargs):
                child = original(*args, **kwargs)
                end = time.monotonic() + 2
                while not marker.exists() and time.monotonic() < end:
                    time.sleep(0.005)
                self.assertTrue(marker.exists(), "the actual child must run")
                time.sleep(0.08)
                return child
            with patch.object(collector.subprocess, "Popen", delayed_launch):
                row, _, _ = collector.process(root, "late-exit-zero",
                    [sys.executable, "-c", "from pathlib import Path;Path(" + repr(str(marker)) + ").write_text('PUBLIC_STARTED')"],
                    root, budget=0.02)
            self.assertGreater(row["elapsedSeconds"], row["budgetSeconds"])
            self.assertTrue(row["timedOut"],
                "late real exit zero cannot satisfy the original deadline")

    def test_real_child_control_is_observed_and_raw_bytes_retained(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            row, out, err = collector.process(root, "real-control",
                [sys.executable, "-c", "import sys;sys.stdout.buffer.write(b'PUBLIC_CONTROL\\x00\\n');sys.stderr.write('PUBLIC_STDERR\\n')"],
                root, budget=5)
            self.assertEqual(row["exitCode"], 0)
            self.assertFalse(row["timedOut"])
            self.assertLessEqual(row["elapsedSeconds"], row["budgetSeconds"])
            self.assertEqual(out, b"PUBLIC_CONTROL\x00\n")
            self.assertEqual(err.replace(b"\r\n", b"\n"), b"PUBLIC_STDERR\n")
            self.assertEqual(row["stdout"]["sha256"], collector.digest(out))
            self.assertEqual(row["stderr"]["sha256"], collector.digest(err))


class DiagnosticControls(unittest.TestCase):
    def execute(self, diagnostic, expected=(), compile_error=b""):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            case = {"mode": "v2", "source": 'text("PUBLIC_SYNTHETIC")\n',
                    "expectedErrors": list(expected)}
            def observed(output, name, command, cwd, budget=30):
                if name == "check":
                    code = 1 if expected else 0
                    return synthetic_receipt(command, cwd, code), json.dumps(diagnostic).encode(), b""
                if not expected:
                    (Path(output) / "snippet_unsigned.shortcut").write_bytes(plistlib.dumps({
                        "WFWorkflowActions": [{"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"}]}))
                return synthetic_receipt(command, cwd, 1 if expected else 0), b"", compile_error
            with patch.object(collector, "process", observed):
                return collector.execute_example(root / "not-executed", case, root / "example")

    def test_malformed_empty_diagnostic_container_cannot_pass(self):
        for invalid in ({}, False, ""):
            with self.subTest(value=repr(invalid)):
                row = self.execute({"valid": True, "diagnostics": invalid})
                self.assertFalse(row["passed"], "non-array diagnostics were accepted")

    def test_documented_nil_slice_wire_is_empty_only_when_valid(self):
        # The actual f05 public check emits diagnostics:null for no diagnostics;
        # its original bytes are retained in the component evidence.
        self.assertTrue(self.execute({"valid": True, "diagnostics": None})["passed"])
        self.assertFalse(self.execute({"valid": False, "diagnostics": None})["passed"])
        self.assertFalse(self.execute({"valid": True})["passed"])

    def test_compile_failure_must_match_the_intended_diagnostic(self):
        row = self.execute({"valid": False, "diagnostics": [
            {"severity": "ERROR", "code": "E_ARGUMENT_TYPE", "message": "PUBLIC_TYPE_ERROR"}]},
            expected=("E_ARGUMENT_TYPE",), compile_error=b"UNRELATED_CRASH_OR_PATH_FAILURE\n")
        self.assertFalse(row["passed"], "an unrelated compile failure counted as an intended-error example")

    def test_synthetic_valid_control_is_not_runtime_or_compiler_credit(self):
        row = self.execute({"valid": True, "diagnostics": []})
        self.assertTrue(row["passed"])


class InventoryControls(unittest.TestCase):
    def test_unclosed_cherri_fence_cannot_disappear_from_inventory(self):
        with self.assertRaises(ValueError):
            collector.fence_examples("Heading\n" + FENCE + 'cherri\ntext("PUBLIC")\n', "compiler", "guide.md")

    def test_exact_original_fenced_bytes_are_retained(self):
        raw = '\n  text("PUBLIC")  \n'
        cases = collector.fence_examples(FENCE + "cherri\n" + raw + FENCE + "\n", "compiler", "guide.md")
        self.assertEqual(len(cases), 1)
        self.assertEqual(cases[0]["originalSnippet"], raw)
        self.assertEqual(cases[0]["originalSnippetSHA256"], collector.digest(raw.encode()))

    def test_complete_valid_and_intended_error_inventory_controls(self):
        text = (FENCE + 'cherri\ntext("PUBLIC")\n' + FENCE + '\n'
                '<!-- cherri-test: diagnostic E_ARGUMENT_TYPE -->\n'
                + FENCE + 'cherri\nwait("wrong")\n' + FENCE + '\n')
        cases = collector.fence_examples(text, "compiler", "guide.md")
        self.assertEqual(len(cases), 2)
        self.assertEqual(cases[0]["expectedErrors"], [])
        self.assertEqual(cases[1]["expectedErrors"], ["E_ARGUMENT_TYPE"])


class PinnedInventoryControls(unittest.TestCase):
    """Real Git source controls; these metadata fixtures grant no execution credit."""

    def git(self, root, *args):
        return subprocess.run(["git", "--no-replace-objects",
            "-c", "user.name=Public inventory control",
            "-c", "user.email=inventory-control@example.invalid", *args],
            cwd=root, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
            check=True, timeout=30).stdout

    def write(self, root, path, text):
        target = root / path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(text, encoding="utf8")

    def commit(self, root):
        self.git(root, "add", "--all")
        self.git(root, "commit", "--quiet", "-m", "Public source inventory fixture")
        return self.git(root, "rev-parse", "HEAD").decode().strip()

    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        base = Path(self.temp.name)
        self.compiler, self.docs, self.consumer = (base / role for role in ("compiler", "docs", "consumer"))
        for root in (self.compiler, self.docs, self.consumer):
            root.mkdir()
            self.git(root, "init", "--quiet")
        self.valid = FENCE + 'cherri\ntext("PUBLIC_INVENTORY")\n' + FENCE + "\n"
        self.invalid = ('<!-- cherri-test: diagnostic E_ARGUMENT_TYPE -->\n' +
            FENCE + 'cherri\nwait("PUBLIC_INTENDED_ERROR")\n' + FENCE + "\n")
        self.write(self.compiler, collector.COMPILER_GUIDES[0], self.valid + self.invalid)
        self.compiler_sha = self.commit(self.compiler)
        for index, path in enumerate(collector.DOCS_GUIDES):
            self.write(self.docs, path, self.valid.replace("cherri\n", "cherri-legacy\n", 1)
                       if index == 0 else self.valid)
        self.docs_sha = self.commit(self.docs)
        for path in collector.SKILL_GUIDES:
            self.write(self.consumer, path, self.valid + '\n## Public context\n' +
                       chr(96) + 'debugLog("PUBLIC_CONTEXT")' + chr(96) + '\n')
        self.pin_consumer()

    def pin_consumer(self):
        self.pins = {**PINS, "compilerCommit": self.compiler_sha, "docsCommit": self.docs_sha}
        self.pin_raw = (json.dumps(self.pins, sort_keys=True) + "\n").encode()
        self.write(self.consumer, "skills/cherri-shortcuts/compatibility-manifest.json",
                   self.pin_raw.decode())
        self.source = self.commit(self.consumer)

    def report(self):
        cases, sources, tokens = [], [], []
        for root, commit, role, paths in (
            (self.compiler, self.compiler_sha, "compiler", collector.COMPILER_GUIDES),
            (self.docs, self.docs_sha, "docs", collector.DOCS_GUIDES),
            (self.consumer, self.source, "consumer", collector.SKILL_GUIDES)):
            for path in paths:
                raw = self.git(root, "show", commit + ":" + path)
                sources.append({"repository": role, "commit": commit, "path": path,
                                "bytes": len(raw), "sha256": collector.digest(raw)})
                cases += collector.fence_examples(raw.decode(), role, path)
                if role == "consumer":
                    inline, inventory = collector.skill_examples(raw.decode(), path)
                    cases += inline
                    tokens += inventory
        return {"implementationSha": self.source, "compilerCommit": self.compiler_sha,
            "docsCommit": self.docs_sha, "manifestSha256": collector.digest(self.pin_raw),
            "formalAcceptanceGranted": False, "nativeExecution": "NOT_RUN",
            "sources": sources, "inlineInventory": tokens,
            "examples": [{**case, "passed": True, "failures": []} for case in cases],
            "summary": {"executed": len(cases), "passed": len(cases), "failed": 0,
                "intendedErrorExamples": sum(bool(c["expectedErrors"]) for c in cases),
                "explicitLegacyExamples": sum(c["mode"] == "legacy" for c in cases),
                "contextualExamples": sum(c["classification"] == "contextual" for c in cases)}}

    def verify(self, report):
        return intake.verify_example_inventory(report, self.pins, self.consumer,
            self.docs, self.source, compiler_repo=self.compiler)

    def test_complete_inventory_follows_new_immutable_source(self):
        before = self.report()
        self.assertEqual(len(self.verify(before)), 16)
        guide = collector.COMPILER_GUIDES[0]
        self.write(self.compiler, guide, self.valid + self.valid + self.invalid)
        self.compiler_sha = self.commit(self.compiler)
        self.pin_consumer()
        after = self.report()
        self.assertEqual(len(self.verify(after)), 17)
        self.assertFalse(after["formalAcceptanceGranted"])
        self.assertEqual(after["nativeExecution"], "NOT_RUN")
        with self.assertRaisesRegex(ValueError, "tuple"):
            self.verify(before)

    def test_omitted_duplicate_extra_misbound_and_failed_cases_rejected(self):
        mutations = {
            "omitted": lambda r: r["examples"].pop(),
            "duplicate": lambda r: r["examples"].__setitem__(1, copy.deepcopy(r["examples"][0])),
            "extra": lambda r: r["examples"].append(copy.deepcopy(r["examples"][0])),
            "misbound": lambda r: r["examples"][0].__setitem__("path", "different-guide.md"),
            "reordered": lambda r: r["examples"].reverse(),
            "boolean-ordinal": lambda r: r["examples"][0].__setitem__("ordinal", True),
            "false-result": lambda r: r["examples"][0].__setitem__("passed", False),
            "hidden-failure": lambda r: r["examples"][0].__setitem__("failures", ["PUBLIC_FAILURE"]),
            "different-code": lambda r: r["examples"][0].__setitem__("source", 'text("ALTERED")\n'),
            "summary-count": lambda r: r["summary"].__setitem__("passed", 88),
            "boolean-summary": lambda r: r["summary"].__setitem__("failed", False),
            "foreign-manifest": lambda r: r.__setitem__("manifestSha256", "f" * 64),
            "foreign-source": lambda r: r["sources"][0].__setitem__("commit", "f" * 40),
            "omitted-source": lambda r: r["sources"].pop(),
            "omitted-inline-token": lambda r: r["inlineInventory"].pop(),
            "fabricated-native": lambda r: r.__setitem__("nativeExecution", "PASSED"),
            "fabricated-closure": lambda r: r.__setitem__("formalAcceptanceGranted", True),
        }
        original = self.report()
        self.verify(original)
        for name, mutate in mutations.items():
            with self.subTest(name=name):
                changed = copy.deepcopy(original)
                mutate(changed)
                with self.assertRaises(ValueError):
                    self.verify(changed)

    def test_relabeling_old_cases_to_different_source_is_rejected(self):
        old = self.report()
        path = collector.DOCS_GUIDES[1]
        self.write(self.docs, path, self.valid.replace("PUBLIC_INVENTORY", "OTHER_PINNED_SOURCE"))
        self.docs_sha = self.commit(self.docs)
        self.pin_consumer()
        current = self.report()
        old.update({key: current[key] for key in ("implementationSha", "compilerCommit", "docsCommit",
                                                "manifestSha256", "sources")})
        with self.assertRaisesRegex(ValueError, "altered original example inventory"):
            self.verify(old)

    def test_undeclared_alternative_cannot_borrow_a_fence_identity(self):
        report = self.report()
        report["examples"][0]["variant"] = 0
        with self.assertRaisesRegex(ValueError, "alternative identity"):
            self.verify(report)



class RunnableLegacyFenceControls(unittest.TestCase):
    """Pure inventory and mocked-command controls; no compiler/native credit."""

    def test_current_documented_legacy_run_forms_preserve_source_and_dialect(self):
        sources = (
            "#trigger notification {\"apps\":[\"com.davidpovarsky.NotebookHebrew\"]}\nrun(\"Notebook Notes Resume\", NotificationInput['Associated Content'])\n",
            "#define name Literal cache\n#define version 27\nconst cached = cache(\"docs.literal\", 60) {\n    yield {\"empty\": [], \"values\": [0]}\n}\n",
            "const rows = paginateSelect(\n    \"https://example.invalid/pages/one.json\", \"items\", \"next\", 3, 20\n) { item in\n    yield [[], [0, 2], []]\n}\nconst selectedCount = count(rows)\ngetVariable(selectedCount)\n",
        )
        for raw in sources:
            with self.subTest(source=collector.digest(raw.encode())):
                cases = collector.fence_examples(
                    FENCE + "cherri-legacy-run\n" + raw + FENCE + "\n",
                    "docs", "fork-language/guide.md")
                self.assertEqual(len(cases), 1)
                case = cases[0]
                self.assertEqual(case["mode"], "legacy")
                self.assertEqual(case["classification"], "runnable")
                self.assertEqual(case["originalSnippet"], raw)
                self.assertEqual(case["originalSnippetSHA256"], collector.digest(raw.encode()))
                self.assertEqual(case["contextPrefix"], "")
                self.assertEqual(case["contextSuffix"], "")
                self.assertEqual(case["source"], raw)
                self.assertEqual(case["expectedErrors"], [])
                self.assertEqual((case["repository"], case["path"], case["location"],
                                  case["ordinal"], case["lineStart"]),
                                 ("docs", "fork-language/guide.md", "fence", 1, 2))

    def test_runnable_legacy_never_borrows_historical_migration_context(self):
        for raw, prefix in (
            ("resizeImage(@photo, 800, 600)\n", "@photo = selectPhotos()\n"),
            ("@first = getListItem(@list, 1) // 1-based action index\n",
             '@list = ["first", "second"]\n'),
        ):
            with self.subTest(source=raw):
                historical = collector.fence_examples(
                    FENCE + "cherri-legacy\n" + raw + FENCE + "\n",
                    "docs", "fork-language/migration.md")[0]
                runnable = collector.fence_examples(
                    FENCE + "cherri-legacy-run\n" + raw + FENCE + "\n",
                    "docs", "fork-language/migration.md")[0]
                self.assertEqual(historical["mode"], "legacy")
                self.assertEqual(historical["classification"], "historical-context")
                self.assertEqual(historical["contextPrefix"], prefix)
                self.assertEqual(historical["source"], prefix + raw)
                self.assertEqual(runnable["mode"], "legacy")
                self.assertEqual(runnable["classification"], "runnable")
                self.assertEqual(runnable["contextPrefix"], "")
                self.assertEqual(runnable["source"], raw)

    def test_runnable_legacy_uses_original_legacy_compile_without_v2_check(self):
        raw = 'text("PUBLIC_LEGACY_COMMAND_CONTROL")\n'
        case = collector.fence_examples(
            FENCE + "cherri-legacy-run\n" + raw + FENCE + "\n",
            "docs", "guide.md")[0]
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            binary = root / "synthetic-nonexecuted-compiler"
            calls = []
            def observed(output, name, command, cwd, budget=30):
                self.assertEqual(name, "compile")
                calls.append((list(command), Path(cwd), budget))
                (Path(output) / "snippet_unsigned.shortcut").write_bytes(plistlib.dumps({
                    "WFWorkflowActions": [
                        {"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"}]}))
                return synthetic_receipt(command, cwd), b"", b""
            with patch.object(collector, "process", observed):
                row = collector.execute_example(binary, case, root / "example")
            self.assertTrue(row["passed"])
            self.assertNotIn("check", row)
            self.assertFalse(binary.exists())
            self.assertEqual(calls, [(
                [str(binary), "compile", str(root / "example" / "snippet.cherri"),
                 "--mode=legacy", "--load-all-actions", "--skip-sign", "--no-ansi"],
                root / "example", 30)])
            self.assertEqual((root / "example" / "snippet.cherri").read_bytes(), raw.encode())

    def test_runnable_legacy_rejects_v2_diagnostic_annotations(self):
        text = ('<!-- cherri-test: diagnostic E_ARGUMENT_TYPE -->\n' +
                FENCE + 'cherri-legacy-run\ntext("PUBLIC")\n' + FENCE + "\n")
        with self.assertRaisesRegex(ValueError, "LEGACY_ANNOTATION_AMBIGUOUS"):
            collector.fence_examples(text, "docs", "guide.md")

    def test_unknown_or_decorated_fence_labels_remain_rejected(self):
        for kind in ("cherri-legacy-run-extra", "cherri-legacy-run title=example",
                     "cherri-Legacy-run", "cherri-legacy-runx",
                     "cherri-legacy-run;echo", "cherri-legacy-rün"):
            with self.subTest(kind=kind), self.assertRaisesRegex(
                    ValueError, "UNSUPPORTED_DOCUMENTATION_FENCE"):
                collector.fence_examples(
                    FENCE + kind + '\ntext("PUBLIC")\n' + FENCE + "\n",
                    "docs", "guide.md")
        with self.assertRaisesRegex(ValueError, "UNIMPLEMENTED_CONTEXTUAL_FENCE:cherri-future"):
            collector.fence_examples(
                FENCE + 'cherri-future\ntext("PUBLIC")\n' + FENCE + "\n",
                "docs", "guide.md")

    def test_mixed_inventory_preserves_each_fence_location_and_order(self):
        kinds = ("cherri", "cherri-legacy-run", "cherri-legacy")
        sources = ('text("PUBLIC_V2")\n', 'text("PUBLIC_LEGACY_RUN")\n',
                   'text("PUBLIC_HISTORICAL")\n')
        text = "".join(FENCE + kind + "\n" + raw + FENCE + "\n"
                       for kind, raw in zip(kinds, sources))
        cases = collector.fence_examples(text, "docs", "guide.md")
        self.assertEqual([c["mode"] for c in cases], ["v2", "legacy", "legacy"])
        self.assertEqual([c["classification"] for c in cases],
                         ["runnable", "runnable", "historical-context"])
        self.assertEqual([c["originalSnippet"] for c in cases], list(sources))
        self.assertEqual([c["source"] for c in cases], list(sources))
        self.assertEqual([c["ordinal"] for c in cases], [1, 2, 3])
        self.assertEqual([c["lineStart"] for c in cases], [2, 5, 8])



class NamedUnsignedOutputControls(unittest.TestCase):
    """Synthetic file/process-receipt controls; no compiler or native execution."""

    named_source = (
        '#define name Literal cache\n#define version 27\n'
        'const cached = cache("docs.literal", 60) {\n'
        '    yield {"empty": [], "values": [0]}\n}\n'
    )
    named_output = "Literal cache_unsigned.shortcut"

    def native_bytes(self):
        return plistlib.dumps({"WFWorkflowActions": [
            {"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"}]})

    def execute_case(self, produce, code=0, mode="legacy", expected=()):
        raw = self.named_source if mode == "legacy" else 'unknownAction()\n'
        annotation = ("<!-- cherri-test: diagnostic " + " ".join(expected) + " -->\n"
                      if expected else "")
        kind = "cherri-legacy-run" if mode == "legacy" else "cherri"
        case = collector.fence_examples(annotation + FENCE + kind + "\n" + raw +
                                        FENCE + "\n", "docs", "fork-language/guide.md")[0]
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            binary = root / "synthetic-not-executed-compiler"
            calls = []
            def observed(output, name, command, cwd, budget=30):
                calls.append((name, list(command), str(cwd), budget))
                if name == "check":
                    diagnostic = {"valid": not expected, "diagnostics": [
                        {"severity": "ERROR", "code": item, "message": "synthetic"}
                        for item in expected]}
                    return (synthetic_receipt(command, cwd, 1 if expected else 0),
                            json.dumps(diagnostic).encode(), b"")
                self.assertEqual(name, "compile")
                produce(Path(output), root)
                return (synthetic_receipt(command, cwd, 1 if expected else code),
                        b"", (" ".join(expected)).encode())
            with patch.object(collector, "process", observed):
                row = collector.execute_example(binary, case, root / "example")
            self.assertFalse(binary.exists())
            self.assertEqual((root / "example" / "snippet.cherri").read_bytes(), raw.encode())
            return row, calls

    def test_named_legacy_output_preserves_source_command_and_filename(self):
        row, calls = self.execute_case(
            lambda output, root: (output / self.named_output).write_bytes(self.native_bytes()))
        self.assertTrue(row["passed"])
        self.assertEqual(row["failures"], [])
        self.assertEqual(row["originalSnippet"], self.named_source)
        self.assertEqual(row["sourceSHA256"], collector.digest(self.named_source.encode()))
        self.assertEqual(row["artifact"]["path"], self.named_output)
        self.assertEqual(row["artifact"]["sha256"], collector.digest(self.native_bytes()))
        self.assertEqual(row["artifact"]["actionCount"], 1)
        self.assertEqual(len(calls), 1)
        name, command, cwd, budget = calls[0]
        self.assertEqual(name, "compile")
        self.assertEqual(command, [command[0], "compile", str(Path(cwd) / "snippet.cherri"),
                                   "--mode=legacy", "--load-all-actions", "--skip-sign", "--no-ansi"])
        self.assertEqual(budget, 30)
        self.assertNotIn("check", row)

    def test_missing_ambiguous_foreign_nested_and_linked_outputs_rejected(self):
        def emit(output, root, kind):
            if kind == "missing":
                return
            if kind == "borrowed":
                (root / self.named_output).write_bytes(self.native_bytes())
                return
            if kind == "nested":
                (output / "nested").mkdir()
                (output / "nested" / self.named_output).write_bytes(self.native_bytes())
                return
            if kind == "directory":
                (output / self.named_output).mkdir()
                return
            if kind == "linked":
                target = root / "foreign.original"
                target.write_bytes(self.native_bytes())
                (output / self.named_output).symlink_to(target)
                return
            if kind == "foreign":
                (output / "Foreign.shortcut").write_bytes(self.native_bytes())
                return
            (output / self.named_output).write_bytes(self.native_bytes())
            (output / "Other_unsigned.shortcut").write_bytes(self.native_bytes())
        for kind in ("missing", "borrowed", "nested", "directory", "linked", "foreign", "ambiguous"):
            with self.subTest(kind=kind):
                row, calls = self.execute_case(lambda output, root: emit(output, root, kind))
                self.assertFalse(row["passed"])
                self.assertIsNone(row["artifact"])
                self.assertTrue(any(failure.startswith("compile:") for failure in row["failures"]))
                self.assertEqual(len(calls), 1)

    def test_existing_directory_and_check_output_cannot_supply_stale_artifact(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            output = root / "existing"
            output.mkdir()
            (output / self.named_output).write_bytes(self.native_bytes())
            case = {"mode": "legacy", "source": self.named_source, "expectedErrors": []}
            with patch.object(collector, "process", side_effect=AssertionError("unexpected child")):
                with self.assertRaises(FileExistsError):
                    collector.execute_example(root / "not-executed", case, output)
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            calls = []
            def check_only(output, name, command, cwd, budget=30):
                calls.append(name)
                self.assertEqual(name, "check")
                (Path(output) / self.named_output).write_bytes(self.native_bytes())
                return (synthetic_receipt(command, cwd),
                        b'{"valid":true,"diagnostics":[]}', b"")
            case = {"mode": "v2", "source": 'text("synthetic")\n', "expectedErrors": []}
            with patch.object(collector, "process", check_only):
                with self.assertRaisesRegex(ValueError, "STALE_UNSIGNED_OUTPUT"):
                    collector.execute_example(root / "not-executed", case, root / "example")
            self.assertEqual(calls, ["check"])

    def test_output_inventory_rejects_duplicate_traversal_and_foreign_roles(self):
        self.assertEqual(collector.unsigned_output_names(
            ["snippet.cherri", "compile.stdout", self.named_output]), [self.named_output])
        for names in (
            [self.named_output, self.named_output], ["../" + self.named_output],
            ["/" + self.named_output], ["nested/" + self.named_output],
            ["nested\\" + self.named_output], [""], [None], [False],
            ["Foreign.shortcut"], ["_unsigned.shortcut"],
        ):
            with self.subTest(names=names), self.assertRaises(ValueError):
                collector.unsigned_output_names(names)

    def test_named_output_does_not_hide_compile_failure_or_invalid_plist(self):
        row, _ = self.execute_case(
            lambda output, root: (output / self.named_output).write_bytes(self.native_bytes()), code=1)
        self.assertFalse(row["passed"])
        self.assertIn("compile:RUNNABLE_COMPILE_FAILED", row["failures"])
        for raw in (b"not a plist", plistlib.dumps({"WFWorkflowActions": False}),
                    plistlib.dumps({"WFWorkflowActions": [{}]})):
            with self.subTest(raw=raw):
                row, _ = self.execute_case(
                    lambda output, root: (output / self.named_output).write_bytes(raw))
                self.assertFalse(row["passed"])
                self.assertIsNone(row["artifact"])

    def intake_fixture(self, expected=()):
        prefix = "consumers/examples/"
        base = prefix + "example-0000/"
        cwd = "/synthetic/nonexecuted/example-0000"
        binary = "/synthetic/nonexecuted/compiler"
        mode = "v2" if expected else "legacy"
        source = 'unknownAction()\n' if expected else self.named_source
        case = {"mode": mode, "source": source, "expectedErrors": list(expected)}
        command = ([binary, str(Path(cwd) / "snippet.cherri"), "--skip-sign", "--no-ansi"]
                   if expected else [binary, "compile", str(Path(cwd) / "snippet.cherri"),
                                     "--mode=legacy", "--load-all-actions", "--skip-sign", "--no-ansi"])
        files = {base + "snippet.cherri": source.encode(),
                 base + self.named_output: self.native_bytes()}
        def receipt(name, argv, code, stdout=b"", stderr=b""):
            result = synthetic_receipt(argv, cwd, code)
            result.update(startedUTC="2026-01-01T00:00:00+00:00",
                          endedUTC="2026-01-01T00:00:00.001000+00:00", launchError=None)
            for stream, raw in (("stdout", stdout), ("stderr", stderr)):
                result[stream] = {"path": name + "." + stream, "bytes": len(raw),
                                  "sha256": collector.digest(raw)}
                files[base + name + "." + stream] = raw
            files[base + name + ".process.json"] = json.dumps(result).encode()
            return result
        compiled = receipt("compile", command, 1 if expected else 0,
                           stderr=" ".join(expected).encode())
        row = {**case, "sourceSHA256": collector.digest(source.encode()), "compile": compiled,
               "passed": True, "failures": [], "artifact": None if expected else {
                   "path": self.named_output, "bytes": len(self.native_bytes()),
                   "sha256": collector.digest(self.native_bytes()), "actionCount": 1}}
        if expected:
            diagnostic = {"valid": False, "diagnostics": [
                {"severity": "ERROR", "code": code, "message": "synthetic"} for code in expected]}
            row["check"] = receipt("check", [binary, "check", str(Path(cwd) / "snippet.cherri"),
                                          "--json", "--no-ansi"], 1,
                                   stdout=json.dumps(diagnostic).encode())
            row["actualErrors"] = list(expected)
            row["compileErrors"] = list(expected)
        report = {"formatVersion": 1, "implementationSha": SOURCE,
                  "compiler": {"path": binary}, "examples": [row],
                  "nativeExecution": "NOT_RUN", "formalAcceptanceGranted": False}
        self.seal_fixture(files, report, base)
        return files, report, case, base

    def seal_fixture(self, files, report, base):
        files["consumers/examples/documentation-examples.json"] = json.dumps(report).encode()
        files[base + "example.json"] = json.dumps(report["examples"][0]).encode()

    def verify_fixture(self, files, report, case):
        # These two unrelated provenance layers have their original controls.
        # The actual receipt, command, complete member inventory and plist
        # validators below execute unmocked in this named-output unit control.
        with patch.object(intake, "verify_example_inventory", return_value=[case]), \
             patch.object(intake, "identity", return_value={"syntheticControlOnly": True}):
            return intake.examples_evidence(files, report, {}, Path("/synthetic/compiler"),
                                            Path("/synthetic/docs"), SOURCE)

    def test_independent_intake_binds_exact_named_output_and_original_command(self):
        files, report, case, base = self.intake_fixture()
        self.assertEqual(self.verify_fixture(files, report, case), {"syntheticControlOnly": True})
        self.assertEqual(report["examples"][0]["artifact"]["path"], self.named_output)
        self.assertNotIn(base + "snippet_unsigned.shortcut", files)
        self.assertNotIn("--output", report["examples"][0]["compile"]["command"])

    def test_independent_intake_rejects_missing_extra_foreign_and_borrowed_output(self):
        for kind in ("missing", "extra", "foreign", "nested", "borrowed",
                     "reported-traversal", "reported-other-name", "wrong-digest"):
            with self.subTest(kind=kind):
                files, report, case, base = self.intake_fixture()
                original = files[base + self.named_output]
                artifact = report["examples"][0]["artifact"]
                if kind == "missing":
                    del files[base + self.named_output]
                elif kind == "extra":
                    files[base + "Other_unsigned.shortcut"] = original
                elif kind == "foreign":
                    files[base + "Foreign.shortcut"] = original
                elif kind == "nested":
                    del files[base + self.named_output]
                    files[base + "nested/" + self.named_output] = original
                elif kind == "borrowed":
                    del files[base + self.named_output]
                    files["consumers/examples/example-0001/" + self.named_output] = original
                elif kind == "reported-traversal":
                    artifact["path"] = "../" + self.named_output
                elif kind == "reported-other-name":
                    artifact["path"] = "Other_unsigned.shortcut"
                else:
                    artifact["sha256"] = "f" * 64
                self.seal_fixture(files, report, base)
                with self.assertRaises(ValueError):
                    self.verify_fixture(files, report, case)

    def test_intended_error_cannot_emit_a_named_unsigned_output(self):
        expected = ("E_UNKNOWN_ACTION",)
        row, calls = self.execute_case(
            lambda output, root: (output / self.named_output).write_bytes(self.native_bytes()),
            mode="v2", expected=expected)
        self.assertFalse(row["passed"])
        self.assertIn("compile:INVALID_EXAMPLE_EMITTED_OUTPUT", row["failures"])
        self.assertEqual([call[0] for call in calls], ["check", "compile"])
        files, report, case, base = self.intake_fixture(expected)
        with self.assertRaisesRegex(ValueError, "invalid example produced output"):
            self.verify_fixture(files, report, case)
        del files[base + self.named_output]
        self.assertEqual(self.verify_fixture(files, report, case), {"syntheticControlOnly": True})

    def test_original_archive_rejects_linked_and_nonregular_output_members(self):
        name = "consumers/examples/example-0000/" + self.named_output
        raw = self.native_bytes()
        manifest = {"schemaVersion": 1, "files": [
            {"path": name, "bytes": len(raw), "sha256": collector.digest(raw)}]}
        for mode in (0o120777, 0o010644, 0o100600, 0):
            with self.subTest(mode=oct(mode)), tempfile.TemporaryDirectory() as temp:
                archive = Path(temp) / "synthetic.zip"
                entry = zipfile.ZipInfo(name)
                entry.create_system = 3
                entry.external_attr = mode << 16
                with zipfile.ZipFile(archive, "w") as output:
                    output.writestr(entry, raw)
                    output.writestr("manifest.json", json.dumps(manifest).encode())
                if mode in (0o120777, 0o010644):
                    with self.assertRaisesRegex(ValueError, "unsafe nested archive path"):
                        intake.read_archive(archive)
                else:
                    actual_manifest, files = intake.read_archive(archive)
                    self.assertEqual(actual_manifest, manifest)
                    self.assertEqual(files, {name: raw})


class V2UnsignedAliasControls(unittest.TestCase):
    """Synthetic receipts/files for the real V2 two-output contract; no compiler run."""

    named_source = 'let name = "Alice"\nlet count = 42\n'
    named_output = "snippet_unsigned.shortcut"
    alias_output = "snippet.shortcut"
    native_bytes = NamedUnsignedOutputControls.native_bytes
    seal_fixture = NamedUnsignedOutputControls.seal_fixture
    verify_fixture = NamedUnsignedOutputControls.verify_fixture

    def execute_pair(self, mutate=None, code=0, mode="v2", expected=()):
        source = ('unknownAction()\n' if expected else
                  NamedUnsignedOutputControls.named_source if mode == "legacy" else self.named_source)
        case = {"mode": mode, "source": source, "expectedErrors": list(expected)}
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            binary = root / "synthetic-not-executed-compiler"
            calls = []
            def observed(output, name, command, cwd, budget=30):
                calls.append((name, list(command), str(cwd), budget))
                if name == "check":
                    diagnostic = {"valid": not expected, "diagnostics": [
                        {"severity": "ERROR", "code": item, "message": "synthetic"}
                        for item in expected]}
                    return (synthetic_receipt(command, cwd, 1 if expected else 0),
                            json.dumps(diagnostic).encode(), b"")
                self.assertEqual(name, "compile")
                for filename in (self.named_output, self.alias_output):
                    (Path(output) / filename).write_bytes(self.native_bytes())
                if mutate is not None:
                    mutate(Path(output), root)
                return (synthetic_receipt(command, cwd, 1 if expected else code),
                        b"", (" ".join(expected)).encode())
            with patch.object(collector, "process", observed):
                row = collector.execute_example(binary, case, root / "example")
            self.assertFalse(binary.exists())
            self.assertEqual((root / "example" / "snippet.cherri").read_bytes(), source.encode())
            return row, calls

    def intake_pair_fixture(self, expected=(), mode="v2"):
        files, report, case, base = NamedUnsignedOutputControls.intake_fixture(self, expected)
        row = report["examples"][0]
        case["mode"] = mode
        row["mode"] = mode
        compiled = row["compile"]
        cwd = compiled["cwd"]
        binary = report["compiler"]["path"]
        if mode == "v2":
            compiled["command"] = [binary, str(Path(cwd) / "snippet.cherri"),
                                   "--skip-sign", "--no-ansi"]
            diagnostic = {"valid": not expected, "diagnostics": [
                {"severity": "ERROR", "code": item, "message": "synthetic"}
                for item in expected]}
            raw = json.dumps(diagnostic).encode()
            checked = synthetic_receipt(
                [binary, "check", str(Path(cwd) / "snippet.cherri"), "--json", "--no-ansi"],
                cwd, 1 if expected else 0)
            checked.update(startedUTC=compiled["startedUTC"], endedUTC=compiled["endedUTC"],
                           launchError=None)
            for stream, data in (("stdout", raw), ("stderr", b"")):
                checked[stream] = {"path": "check." + stream, "bytes": len(data),
                                   "sha256": collector.digest(data)}
                files[base + "check." + stream] = data
            row["check"] = checked
            row["actualErrors"] = list(expected)
            files[base + "check.process.json"] = json.dumps(checked).encode()
        files[base + "compile.process.json"] = json.dumps(compiled).encode()
        files[base + self.alias_output] = self.native_bytes()
        row["outputAlias"] = {"path": self.alias_output, "bytes": len(self.native_bytes()),
                              "sha256": collector.digest(self.native_bytes())}
        self.seal_fixture(files, report, base)
        return files, report, case, base

    def test_v2_pair_preserves_both_original_names_bytes_and_compile_argv(self):
        row, calls = self.execute_pair()
        self.assertTrue(row["passed"])
        self.assertEqual(row["failures"], [])
        self.assertEqual(row["sourceSHA256"], collector.digest(self.named_source.encode()))
        self.assertEqual(row["artifact"], {
            "path": self.named_output, "bytes": len(self.native_bytes()),
            "sha256": collector.digest(self.native_bytes()), "actionCount": 1})
        self.assertEqual(row["outputAlias"], {
            "path": self.alias_output, "bytes": len(self.native_bytes()),
            "sha256": collector.digest(self.native_bytes())})
        self.assertEqual([call[0] for call in calls], ["check", "compile"])
        name, command, cwd, budget = calls[1]
        self.assertEqual(command, [command[0], str(Path(cwd) / "snippet.cherri"),
                                   "--skip-sign", "--no-ansi"])
        self.assertEqual(budget, 30)
        self.assertNotIn("--output", command)

    def test_v2_pair_rejects_different_bytes_and_wrong_output_roles(self):
        def mutate(output, root, kind):
            if kind == "different-bytes":
                (output / self.alias_output).write_bytes(self.native_bytes() + b"\n")
            elif kind == "alias-only":
                (output / self.named_output).unlink()
            elif kind == "wrong-stem":
                (output / self.alias_output).rename(output / "Other.shortcut")
            elif kind == "wrong-unsigned-stem":
                (output / self.named_output).rename(output / "Other_unsigned.shortcut")
            elif kind == "extra-alias":
                (output / "Other.shortcut").write_bytes(self.native_bytes())
            else:
                (output / "Other_unsigned.shortcut").write_bytes(self.native_bytes())
        for kind in ("different-bytes", "alias-only", "wrong-stem", "wrong-unsigned-stem",
                     "extra-alias", "extra-unsigned"):
            with self.subTest(kind=kind):
                row, _ = self.execute_pair(lambda output, root: mutate(output, root, kind))
                self.assertFalse(row["passed"])
                self.assertIsNone(row["artifact"])
                self.assertNotIn("outputAlias", row)
                if kind == "different-bytes":
                    self.assertIn("compile:V2_UNSIGNED_ALIAS_MISMATCH", row["failures"])

    def test_v2_pair_rejects_symbolic_and_hard_links(self):
        def link(output, root, name, kind):
            target = root / "foreign-original"
            target.write_bytes(self.native_bytes())
            path = output / name
            path.unlink()
            if kind == "symlink":
                path.symlink_to(target)
            else:
                os.link(target, path)
                self.assertEqual(path.lstat().st_nlink, 2)
        for name in (self.named_output, self.alias_output):
            for kind in ("symlink", "hardlink"):
                with self.subTest(name=name, kind=kind):
                    row, _ = self.execute_pair(
                        lambda output, root: link(output, root, name, kind))
                    self.assertFalse(row["passed"])
                    self.assertIsNone(row["artifact"])
                    self.assertIn("compile:EXAMPLE_OUTPUT_NOT_REGULAR", row["failures"])

    def test_v2_pair_created_during_check_is_stale_and_compile_never_starts(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            calls = []
            def check_only(output, name, command, cwd, budget=30):
                calls.append(name)
                self.assertEqual(name, "check")
                for filename in (self.named_output, self.alias_output):
                    (Path(output) / filename).write_bytes(self.native_bytes())
                return (synthetic_receipt(command, cwd),
                        b'{"valid":true,"diagnostics":[]}', b"")
            case = {"mode": "v2", "source": self.named_source, "expectedErrors": []}
            with patch.object(collector, "process", check_only):
                with self.assertRaisesRegex(ValueError, "STALE_UNSIGNED_OUTPUT"):
                    collector.execute_example(root / "not-executed", case, root / "example")
            self.assertEqual(calls, ["check"])

    def test_v2_pair_cannot_change_legacy_or_intended_error_semantics(self):
        row, calls = self.execute_pair(mode="legacy")
        self.assertFalse(row["passed"])
        self.assertIsNone(row["artifact"])
        self.assertIn("compile:FOREIGN_SHORTCUT_OUTPUT", row["failures"])
        self.assertEqual([call[0] for call in calls], ["compile"])
        row, calls = self.execute_pair(expected=("E_UNKNOWN_ACTION",))
        self.assertFalse(row["passed"])
        self.assertIsNone(row["artifact"])
        self.assertIn("compile:INVALID_EXAMPLE_EMITTED_OUTPUT", row["failures"])
        self.assertEqual([call[0] for call in calls], ["check", "compile"])

    def test_v2_pair_does_not_hide_compile_failure_or_invalid_native_graph(self):
        row, _ = self.execute_pair(code=1)
        self.assertFalse(row["passed"])
        self.assertIsNone(row["artifact"])
        self.assertIn("compile:RUNNABLE_COMPILE_FAILED", row["failures"])
        for raw in (b"not a plist", plistlib.dumps({"WFWorkflowActions": False}),
                    plistlib.dumps({"WFWorkflowActions": [{}]})):
            def invalid(output, root):
                for filename in (self.named_output, self.alias_output):
                    (output / filename).write_bytes(raw)
            with self.subTest(raw=raw):
                row, _ = self.execute_pair(invalid)
                self.assertFalse(row["passed"])
                self.assertIsNone(row["artifact"])
                self.assertNotIn("outputAlias", row)

    def test_v2_output_role_requires_exact_source_and_no_duplicate_names(self):
        names = ["snippet.cherri", self.named_output, self.alias_output]
        self.assertEqual(collector.unsigned_output_names(names, "snippet.cherri"),
                         [self.named_output])
        for changed, source in (
            (names + [self.alias_output], "snippet.cherri"),
            (names + [self.named_output], "snippet.cherri"),
            (names, "Other.cherri"), (names, None), (names, False),
            (names, "../snippet.cherri"), (names, ".cherri"),
            (["snippet.cherri", "../" + self.alias_output, self.named_output], "snippet.cherri"),
        ):
            with self.subTest(names=changed, source=source), self.assertRaises(ValueError):
                collector.unsigned_output_names(changed, source)

    def test_independent_intake_binds_both_v2_outputs_and_actual_command(self):
        files, report, case, base = self.intake_pair_fixture()
        self.assertEqual(self.verify_fixture(files, report, case), {"syntheticControlOnly": True})
        row = report["examples"][0]
        self.assertEqual(row["artifact"]["path"], self.named_output)
        self.assertEqual(row["outputAlias"]["path"], self.alias_output)
        self.assertEqual(files[base + self.named_output], files[base + self.alias_output])
        self.assertEqual(row["artifact"]["sha256"], row["outputAlias"]["sha256"])
        self.assertNotIn("--output", row["compile"]["command"])

    def test_independent_intake_rejects_missing_foreign_and_mismatched_alias_bytes(self):
        for kind in ("missing-alias", "missing-primary", "different-bytes",
                     "wrong-stem", "extra-alias", "extra-primary"):
            with self.subTest(kind=kind):
                files, report, case, base = self.intake_pair_fixture()
                if kind == "missing-alias":
                    del files[base + self.alias_output]
                elif kind == "missing-primary":
                    del files[base + self.named_output]
                elif kind == "different-bytes":
                    raw = self.native_bytes() + b"\n"
                    files[base + self.alias_output] = raw
                    report["examples"][0]["outputAlias"].update(
                        bytes=len(raw), sha256=collector.digest(raw))
                elif kind == "wrong-stem":
                    files[base + "Other.shortcut"] = files.pop(base + self.alias_output)
                elif kind == "extra-alias":
                    files[base + "Other.shortcut"] = self.native_bytes()
                else:
                    files[base + "Other_unsigned.shortcut"] = self.native_bytes()
                self.seal_fixture(files, report, base)
                if kind == "different-bytes":
                    with self.assertRaisesRegex(ValueError, "V2 unsigned output alias bytes differ"):
                        self.verify_fixture(files, report, case)
                else:
                    with self.assertRaises(ValueError):
                        self.verify_fixture(files, report, case)

    def test_independent_intake_rejects_forged_alias_pins_and_borrowed_members(self):
        for kind in ("missing-pin", "digest", "bytes", "path", "traversal", "borrowed", "nonobject"):
            with self.subTest(kind=kind):
                files, report, case, base = self.intake_pair_fixture()
                row = report["examples"][0]
                if kind == "missing-pin":
                    del row["outputAlias"]
                elif kind == "digest":
                    row["outputAlias"]["sha256"] = "f" * 64
                elif kind == "bytes":
                    row["outputAlias"]["bytes"] += 1
                elif kind == "path":
                    row["outputAlias"]["path"] = self.named_output
                elif kind == "traversal":
                    row["outputAlias"]["path"] = "../" + self.alias_output
                elif kind == "borrowed":
                    files["consumers/examples/example-0001/" + self.alias_output] = files.pop(
                        base + self.alias_output)
                else:
                    row["outputAlias"] = False
                self.seal_fixture(files, report, base)
                with self.assertRaises(ValueError):
                    self.verify_fixture(files, report, case)

    def test_independent_intake_keeps_legacy_and_error_aliases_forbidden(self):
        files, report, case, base = self.intake_pair_fixture(mode="legacy")
        with self.assertRaises(ValueError):
            self.verify_fixture(files, report, case)
        files, report, case, base = self.intake_pair_fixture(expected=("E_UNKNOWN_ACTION",))
        with self.assertRaisesRegex(ValueError, "invalid example produced output"):
            self.verify_fixture(files, report, case)
        for name in (self.named_output, self.alias_output):
            del files[base + name]
        del report["examples"][0]["outputAlias"]
        self.seal_fixture(files, report, base)
        self.assertEqual(self.verify_fixture(files, report, case), {"syntheticControlOnly": True})
        report["examples"][0]["outputAlias"] = {
            "path": self.alias_output, "bytes": len(self.native_bytes()),
            "sha256": collector.digest(self.native_bytes())}
        self.seal_fixture(files, report, base)
        with self.assertRaisesRegex(ValueError, "invalid example produced output"):
            self.verify_fixture(files, report, case)

    def test_original_archive_cannot_hide_duplicate_nested_or_linked_alias(self):
        base = "consumers/examples/example-0000/"
        for kind in ("duplicate", "nested", "symlink"):
            with self.subTest(kind=kind), tempfile.TemporaryDirectory() as temp:
                archive = Path(temp) / "synthetic.zip"
                alias = base + (("nested/" if kind == "nested" else "") + self.alias_output)
                entries = {base + self.named_output: self.native_bytes(), alias: self.native_bytes()}
                manifest = {"schemaVersion": 1, "files": [
                    {"path": path, "bytes": len(raw), "sha256": collector.digest(raw)}
                    for path, raw in sorted(entries.items())]}
                with zipfile.ZipFile(archive, "w") as output:
                    for path, raw in entries.items():
                        entry = zipfile.ZipInfo(path)
                        entry.create_system = 3
                        entry.external_attr = (0o120777 if kind == "symlink" and path == alias
                                               else 0o100600) << 16
                        output.writestr(entry, raw)
                    if kind == "duplicate":
                        with self.assertWarns(UserWarning):
                            output.writestr(alias, self.native_bytes())
                    output.writestr("manifest.json", json.dumps(manifest).encode())
                if kind in ("duplicate", "symlink"):
                    with self.assertRaises(ValueError):
                        intake.read_archive(archive)
                else:
                    _, files = intake.read_archive(archive)
                    with self.assertRaisesRegex(ValueError, "UNSAFE_EXAMPLE_OUTPUT_NAME"):
                        collector.unsigned_output_names(
                            ["snippet.cherri"] + [name[len(base):] for name in files],
                            "snippet.cherri")

    def test_single_unsigned_control_stays_supported_without_an_alias_claim(self):
        row, calls = self.execute_pair(lambda output, root: (output / self.alias_output).unlink())
        self.assertTrue(row["passed"])
        self.assertNotIn("outputAlias", row)
        self.assertEqual([call[0] for call in calls], ["check", "compile"])
        files, report, case, base = self.intake_pair_fixture()
        del files[base + self.alias_output]
        del report["examples"][0]["outputAlias"]
        self.seal_fixture(files, report, base)
        self.assertEqual(self.verify_fixture(files, report, case), {"syntheticControlOnly": True})


class ExternalV2UnsignedAliasControls(unittest.TestCase):
    """Actual V2 output shape, with synthetic receipts and strict byte controls."""

    def emit_pair(self, output, root):
        raw = NamedUnsignedOutputControls().native_bytes()
        (output / "snippet_unsigned.shortcut").write_bytes(raw)
        (output / "snippet.shortcut").write_bytes(raw)

    def test_v2_original_unsigned_and_identical_sibling_are_one_artifact(self):
        row, calls = NamedUnsignedOutputControls().execute_case(self.emit_pair, mode="v2")
        self.assertTrue(row["passed"], row["failures"])
        self.assertEqual(row["artifact"]["path"], "snippet_unsigned.shortcut")
        self.assertEqual([call[0] for call in calls], ["check", "compile"])
        self.assertNotIn("--output", calls[-1][1])

    def test_v2_alias_cannot_hide_changed_extra_missing_or_linked_outputs(self):
        def emit(output, root, kind):
            self.emit_pair(output, root)
            alias = output / "snippet.shortcut"
            if kind == "different":
                alias.write_bytes(plistlib.dumps({"WFWorkflowActions": []}))
            elif kind == "signed":
                alias.write_bytes(b"AEA1_PUBLIC_SYNTHETIC")
            elif kind == "foreign":
                (output / "other.shortcut").write_bytes(alias.read_bytes())
            elif kind == "orphan":
                (output / "snippet_unsigned.shortcut").unlink()
            elif kind == "second-unsigned":
                (output / "other_unsigned.shortcut").write_bytes(alias.read_bytes())
            elif kind == "directory":
                alias.unlink()
                alias.mkdir()
            else:
                alias.unlink()
                alias.symlink_to(output / "snippet_unsigned.shortcut")
        for kind in ("different", "signed", "foreign", "orphan", "second-unsigned", "directory", "symlink"):
            with self.subTest(kind=kind):
                row, _ = NamedUnsignedOutputControls().execute_case(
                    lambda output, root: emit(output, root, kind), mode="v2")
                self.assertFalse(row["passed"])
                self.assertIsNone(row["artifact"])

    def test_v2_check_cannot_supply_a_stale_alias_or_pair(self):
        for kind in ("alias", "pair"):
            with self.subTest(kind=kind), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                calls = []
                def checked(output, name, command, cwd, budget=30):
                    calls.append(name)
                    self.assertEqual(name, "check")
                    if kind == "pair":
                        self.emit_pair(Path(output), root)
                    else:
                        (Path(output) / "snippet.shortcut").write_bytes(b"PUBLIC_STALE")
                    return (synthetic_receipt(command, cwd), b'{"valid":true,"diagnostics":[]}', b"")
                case = {"mode": "v2", "source": 'text("synthetic")\n', "expectedErrors": []}
                with patch.object(collector, "process", checked), self.assertRaises(ValueError):
                    collector.execute_example(root / "not-executed", case, root / "example")
                self.assertEqual(calls, ["check"])

    def test_alias_role_is_exact_and_v2_only(self):
        pair = ["snippet_unsigned.shortcut", "snippet.shortcut"]
        self.assertEqual(collector.unsigned_output_names(["snippet.cherri", *pair], "snippet.cherri"), [pair[0]])
        for names, mode in ((pair, "legacy"), (pair, "unknown"),
                            (["named_unsigned.shortcut", "named.shortcut"], "v2"),
                            (["snippet.shortcut"], "v2")):
            with self.subTest(names=names, mode=mode), self.assertRaises(ValueError):
                collector.unsigned_output_names(["snippet.cherri", *names], "snippet.cherri" if mode == "v2" else None)

    def intake_pair(self):
        helper = NamedUnsignedOutputControls()
        files, report, case, base = helper.intake_fixture()
        row = report["examples"][0]
        case.update(mode="v2", source='text("synthetic")\n')
        row.update(case)
        row["sourceSHA256"] = collector.digest(case["source"].encode())
        files[base + "snippet.cherri"] = case["source"].encode()
        raw = files.pop(base + helper.named_output)
        files[base + "snippet_unsigned.shortcut"] = raw
        files[base + "snippet.shortcut"] = raw
        row["artifact"]["path"] = "snippet_unsigned.shortcut"
        row["outputAlias"] = {"path": "snippet.shortcut", "bytes": len(raw), "sha256": collector.digest(raw)}
        compiled = row["compile"]
        binary = report["compiler"]["path"]
        source = str(Path(compiled["cwd"]) / "snippet.cherri")
        compiled["command"] = [binary, source, "--skip-sign", "--no-ansi"]
        files[base + "compile.process.json"] = json.dumps(compiled).encode()
        checked = copy.deepcopy(compiled)
        checked["command"] = [binary, "check", source, "--json", "--no-ansi"]
        for stream, data in (("stdout", b'{"valid":true,"diagnostics":[]}'), ("stderr", b"")):
            checked[stream] = {"path": "check." + stream, "bytes": len(data),
                               "sha256": collector.digest(data)}
            files[base + "check." + stream] = data
        files[base + "check.process.json"] = json.dumps(checked).encode()
        row["check"] = checked
        row["actualErrors"] = []
        helper.seal_fixture(files, report, base)
        return files, report, case, base

    def test_independent_intake_requires_original_alias_byte_identity(self):
        files, report, case, _ = self.intake_pair()
        self.assertEqual(NamedUnsignedOutputControls().verify_fixture(files, report, case),
                         {"syntheticControlOnly": True})

    def test_independent_intake_rejects_alias_corruptions(self):
        for kind in ("different", "signed", "orphan", "foreign", "second-unsigned"):
            with self.subTest(kind=kind):
                files, report, case, base = self.intake_pair()
                if kind == "different":
                    files[base + "snippet.shortcut"] = plistlib.dumps({"WFWorkflowActions": []})
                elif kind == "signed":
                    files[base + "snippet.shortcut"] = b"AEA1_PUBLIC_SYNTHETIC"
                elif kind == "orphan":
                    del files[base + "snippet_unsigned.shortcut"]
                elif kind == "foreign":
                    files[base + "other.shortcut"] = files[base + "snippet.shortcut"]
                else:
                    files[base + "other_unsigned.shortcut"] = files[base + "snippet.shortcut"]
                with self.assertRaises(ValueError):
                    NamedUnsignedOutputControls().verify_fixture(files, report, case)

    def test_intended_error_cannot_emit_even_an_identical_v2_pair(self):
        row, _ = NamedUnsignedOutputControls().execute_case(
            self.emit_pair, mode="v2", expected=("E_UNKNOWN_ACTION",))
        self.assertFalse(row["passed"])
        self.assertIn("compile:INVALID_EXAMPLE_EMITTED_OUTPUT", row["failures"])



class GenerationEventInventoryControls(unittest.TestCase):
    """Closed canonical test inventory; synthetic events do not execute Go."""

    package = "github.com/electrikmilk/cherri/tools/language-docs"
    parents = ("TestP15D01PrimaryParameterContract", "TestP15D01AllGeneratedSignaturesAndCategories",
               "TestP15D01CheckGateProducesAndRejectsFaults")
    children = ("optional_primary", "typed_default", "callable_identity", "wire_key", "return_type",
                "macro_identity", "scoped_dialect", "scoped_void_result", "block_header", "block_input_type",
                "block_optionality", "selector_cardinality", "selector_dialect", "missing_category", "extra_section")
    added = ("block_header", "block_input_type", "block_optionality", "selector_cardinality", "selector_dialect")

    def fixture(self):
        rows = []
        def event(action, test=None):
            row = {"Time": "2026-01-01T00:00:00.500000Z", "Action": action, "Package": self.package}
            if test is not None:
                row["Test"] = test
            if action == "pass":
                row["Elapsed"] = 0.001
            rows.append(row)
        event("start")
        for parent in self.parents:
            event("run", parent)
            if parent == self.parents[2]:
                for child in self.children:
                    event("run", parent + "/" + child)
                    event("pass", parent + "/" + child)
            event("pass", parent)
        event("pass")
        return rows

    def verify(self, rows):
        receipt = {"startedUTC": "2026-01-01T00:00:00+00:00",
                   "endedUTC": "2026-01-01T00:00:01+00:00", "elapsedSeconds": 1.0, "budgetSeconds": 90}
        raw = b"\n".join(json.dumps(row).encode() for row in rows) + b"\n"
        intake.go_events(raw, self.package, intake.GEN_EVENTS, receipt)

    def test_complete_canonical_parent_and_child_inventory_is_required(self):
        expected = self.parents + tuple(self.parents[2] + "/" + name for name in self.children)
        self.assertEqual(intake.GEN_EVENTS, expected)
        self.assertEqual(len(expected), 18)
        self.verify(self.fixture())

    def test_each_block_and_selector_child_must_run_and_pass(self):
        for child in self.added:
            test = self.parents[2] + "/" + child
            for omission in ("whole-child", "pass-only"):
                with self.subTest(child=child, omission=omission), self.assertRaises(ValueError):
                    self.verify([row for row in self.fixture() if not (
                        row.get("Test") == test and (omission == "whole-child" or row["Action"] == "pass"))])

    def test_extra_failed_skipped_or_out_of_parent_child_stays_rejected(self):
        test = self.parents[2] + "/block_header"
        for kind in ("extra", "fail", "skip", "early-parent-pass", "orphan-child"):
            with self.subTest(kind=kind):
                rows = self.fixture()
                index = next(i for i, row in enumerate(rows) if row.get("Test") == test and row["Action"] == "pass")
                if kind == "extra":
                    rows[index]["Test"] = self.parents[2] + "/unselected_child"
                elif kind in ("fail", "skip"):
                    rows[index]["Action"] = kind
                elif kind == "early-parent-pass":
                    parent_index = next(i for i, row in enumerate(rows)
                                        if row.get("Test") == self.parents[2] and row["Action"] == "pass")
                    rows.insert(index, rows.pop(parent_index))
                else:
                    rows = [row for row in rows if not (row.get("Test") == test and row["Action"] == "run")]
                with self.assertRaises(ValueError):
                    self.verify(rows)



if __name__ == "__main__":
    unittest.main(verbosity=2)
