"""Synthetic controller controls; no Go build, real compiler or final tuple.

The fake Go metadata command and fake capability executable are explicitly local
fixtures. Successful proposal capture here qualifies only controller behavior.
Keep fixtures and process originals under CHERRI_CONSUMER_CONTROLS_ROOT, outside
the checkout. No fixture or receipt is deleted by this module.
"""
from __future__ import annotations

import hashlib
import importlib.util
import json
import os
from pathlib import Path
import platform
import sys
import tempfile
import types
import unittest
from unittest import mock

sys.dont_write_bytecode = True
REPO = Path(__file__).resolve().parents[2]
PRODUCER = Path(__file__).with_name("prepare_consumer_manifest.py")
HELPER = REPO / "tools/ci/distinct_functions/owned_source_process.py"


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    sys.modules[name] = module
    spec.loader.exec_module(module)
    return module


producer = load("consumer_manifest_controls_subject", PRODUCER)
owner = load("consumer_manifest_controls_process_owner", HELPER)


def control_directory(label):
    selected = os.environ.get("CHERRI_CONSUMER_CONTROLS_ROOT")
    if not selected:
        raise RuntimeError("Set CHERRI_CONSUMER_CONTROLS_ROOT to an owned external evidence directory")
    root = Path(selected).absolute()
    if root.resolve() != root or root == REPO or root.is_relative_to(REPO) or REPO.is_relative_to(root):
        raise RuntimeError("Control evidence must be physical and separate from the checkout")
    root.mkdir(parents=True, exist_ok=True)
    return Path(tempfile.mkdtemp(prefix=label + "-", dir=root))


def encoded(value):
    return (json.dumps(value, sort_keys=True, indent=2) + "\n").encode()


class Fixture:
    def __init__(self, *, compiler_exit=0, module_path="github.com/electrikmilk/cherri", mutate_source=False,
                 captured_capability_changes=None, compiler_goos="linux", compiler_goarch="arm64",
                 native_machine="aarch64"):
        self.root = control_directory("synthetic-tuple")
        self.native_machine = native_machine
        self.commands = self.root / "fixture-git-originals"
        self.commands.mkdir()
        self.sequence = 0
        self.caps = {"languageVersion": "2.0", "catalogSchemaVersion": "3.0", "protocolVersion": "1.0",
                     "schemaFingerprint": "1" * 64, "codecFingerprint": "2" * 64,
                     "macroFingerprint": "3" * 64, "triggerFingerprint": "6" * 64,
                     "syntheticControlOnly": True}
        actions = ("Synthetic reference; no catalog acceptance.\n"
                   "**Schema Fingerprint:** `" + self.caps["schemaFingerprint"] + "`\n"
                   "**Compiler Macro Fingerprint:** `" + self.caps["macroFingerprint"] + "`\n").encode()
        triggers = ("Synthetic trigger reference.\n**Trigger Fingerprint:** " +
                    self.caps["triggerFingerprint"] + "\n").encode()
        self.source = self.make_repo("compiler", producer.COMPILER_REPO, {
            "README": b"Synthetic source fixture; not a Cherri build.\n",
            "docs/language-v2/actions-reference.md": actions,
            "docs/language-v2/triggers-reference.md": triggers})
        self.s = self.git(self.source, "rev-parse", "HEAD")
        front = b"---\ntitle: Synthetic action reference\n---\n\n"
        trigger_front = b"---\ntitle: Synthetic trigger reference\n---\n\n"
        self.docs = self.make_repo("docs", producer.DOCS_REPO, {
            "scripts/smoke_test_snippets.py": ("PINNED_CHERRI_REPO = " + repr(producer.COMPILER_REPO) +
                "\nPINNED_CHERRI_COMMIT = " + repr(self.s) + "\n").encode(),
            "scripts/verify_generated_reference.py": ("COMPILER_SHA = " + repr(self.s) +
                "\nFRONTMATTER = " + repr(front) + "\nTRIGGER_FRONTMATTER = " + repr(trigger_front) + "\n").encode(),
            "fork-language/actions.md": front + actions,
            "fork-language/triggers.md": trigger_front + triggers})
        self.d = self.git(self.docs, "rev-parse", "HEAD")
        self.base_manifest = {"compilerRepo": producer.COMPILER_REPO, "docsRepo": producer.DOCS_REPO,
                              "compilerCommit": "a" * 40, "docsCommit": "b" * 40,
                              "compilerBinarySHA256": "0" * 64,
                              "languageVersion": "2.0", "catalogSchemaVersion": "3.0",
                              "schemaFingerprint": "7" * 64, "codecFingerprint": "8" * 64,
                              "macroFingerprint": "9" * 64, "skillVersion": "synthetic-old",
                              "syntheticControlOnly": True, "preserveThisField": "caller-owned metadata"}
        self.consumer = self.make_repo("consumer", producer.COMPILER_REPO, {
            producer.MANIFEST: encoded(self.base_manifest),
            producer.PACKAGE_HELPER: (REPO / producer.PACKAGE_HELPER).read_bytes()})
        self.k = self.git(self.consumer, "rev-parse", "HEAD")
        self.binary, self.go = self.root / "synthetic-compiler", self.root / "synthetic-go-metadata"
        self.cap_marker, self.metadata_probe = self.root / "capabilities-called", self.root / "metadata-snapshot.json"
        mutation = ""
        if mutate_source:
            mutation = "Path(" + repr(str(self.source / "README")) + ").write_text('changed during capture\\n')\n"
        captured = dict(self.caps)
        for key, value in (captured_capability_changes or {}).items():
            if value is None:
                del captured[key]
            else:
                captured[key] = value
        script = ("#!" + sys.executable + "\nimport json,sys\nfrom pathlib import Path\n"
                  "assert sys.argv[1:] == ['--capabilities-json']\n"
                  "Path(" + repr(str(self.cap_marker)) + ").write_text('synthetic invocation\\n')\n" +
                  mutation + "print(" + repr(json.dumps(captured)) + ")\nraise SystemExit(" + str(compiler_exit) + ")\n")
        self.binary.write_text(script)
        self.binary.chmod(0o755)
        # These are declared synthetic metadata inputs, not host or build evidence.
        script = ("#!" + sys.executable + "\nimport json,sys\nfrom pathlib import Path\n"
                  "assert sys.argv[1:3] == ['version','-m'] and len(sys.argv) == 4\n"
                  "Path(" + repr(str(self.metadata_probe)) + ").write_text(json.dumps({'snapshot':sys.argv[3]}))\n"
                  "print(sys.argv[3] + ': synthetic metadata only')\n"
                  "print('\\tpath\\t" + module_path + "')\n"
                  "print('\\tbuild\\tvcs=git')\n"
                  "print('\\tbuild\\tvcs.revision=" + self.s + "')\n"
                  "print('\\tbuild\\tvcs.modified=false')\n"
                  "print(" + repr("\tbuild\tGOOS=" + compiler_goos) + ")\n"
                  "print(" + repr("\tbuild\tGOARCH=" + compiler_goarch) + ")\n")
        self.go.write_text(script)
        self.go.chmod(0o755)
        self.output = self.root / "proposal-output"

    def git(self, repo, *args):
        self.sequence += 1
        name = "%03d" % self.sequence
        env = {key: value for key, value in os.environ.items() if not key.startswith("GIT_")}
        env.update(GIT_OPTIONAL_LOCKS="0", GIT_TERMINAL_PROMPT="0")
        argv = ["git", "--no-replace-objects", "-c", "user.name=Synthetic consumer control",
                "-c", "user.email=synthetic-control@example.invalid", "-c", "commit.gpgsign=false",
                "-c", "core.hooksPath=/dev/null", "-C", str(repo), *args]
        with owner.WholeBudget(20, cleanup_seconds=3, final_reserve=1) as budget:
            row = owner.run_owned(argv, cwd=str(self.root), env=env, output=self.commands,
                                  name=name, budget=budget, seconds=10)
            owner.require_success(row)
        return (self.commands / (name + ".stdout.original")).read_text().strip()

    def make_repo(self, name, origin, files):
        repo = self.root / name
        repo.mkdir()
        for relative, raw in files.items():
            path = repo / relative
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(raw)
        self.git(repo, "init", "--template=", "-b", "synthetic-control")
        self.git(repo, "remote", "add", "origin", origin)
        self.git(repo, "add", "--all")
        self.git(repo, "commit", "-m", "Synthetic controller fixture only")
        return repo

    def arguments(self):
        return ["--consumer-source", str(self.consumer), "--consumer-commit", self.k,
                "--compiler-source", str(self.source), "--compiler-commit", self.s,
                "--compiler", str(self.binary), "--compiler-sha256", hashlib.sha256(self.binary.read_bytes()).hexdigest(),
                "--docs", str(self.docs), "--docs-commit", self.d, "--go", str(self.go),
                "--skill-version", "synthetic-control-only", "--process-owner-library", str(HELPER),
                "--output-dir", str(self.output)]

    def run(self, *, change=None, cancel_at_proposal=False, native_architecture=None):
        args = self.arguments()
        if native_architecture is not None:
            args += ["--native-architecture", native_architecture]
        if change:
            for flag, value in change.items():
                args[args.index(flag) + 1] = str(value)
        # Only this already-synthetic controller fixture substitutes machine metadata.
        # The production entry point has no platform override or alternate input route.
        entry = self.root / "synthetic-controller-entry.py"
        entry.write_text("""import importlib.util,os,signal,sys,types
from pathlib import Path
path = Path(%r)
spec = importlib.util.spec_from_file_location('synthetic_manifest_subject', path)
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
m.platform = types.SimpleNamespace(machine=lambda: %r)
if %r:
    original_loader = m.module_from_bytes
    def loader(name, path, raw):
        module = original_loader(name, path, raw)
        if name == 'consumer_manifest_owned_process':
            original = module.original
            def observed(path, value):
                result = original(path, value)
                if Path(path).name == 'compatibility-manifest.proposed.json':
                    os.kill(os.getpid(), signal.SIGTERM)
                return result
            module.original = observed
        return module
    m.module_from_bytes = loader
sys.argv[0] = str(path)
raise SystemExit(m.main())
""" % (str(PRODUCER), self.native_machine, cancel_at_proposal))
        command_output = self.root / "producer-process-originals"
        command_output.mkdir()
        env = dict(os.environ, PYTHONDONTWRITEBYTECODE="1", TMPDIR=str(self.source))
        with owner.WholeBudget(90, cleanup_seconds=8, final_reserve=5) as budget:
            row = owner.run_owned([sys.executable, str(entry), *args], cwd=str(self.root), env=env,
                output=command_output, name="producer", budget=budget, seconds=65)
        receipt = self.output / "result.original.json"
        return row, json.loads(receipt.read_bytes()) if receipt.is_file() else None


def document_witnesses(root):
    # These are explicit document-unit inputs, not a substitute for Git source
    # provenance. End-to-end controls above exercise the full source inspector.
    return {"files": {path.relative_to(root).as_posix(): {
                "mode": "100644", "bytes": path.stat().st_size,
                "sha256": hashlib.sha256(path.read_bytes()).hexdigest()}
            for path in root.rglob("*") if path.is_file() and ".git" not in path.relative_to(root).parts}}


class ConsumerManifestControls(unittest.TestCase):
    def assert_failed_without_proposal(self, fixture, row, receipt):
        self.assertNotEqual(row["exitCode"], 0)
        self.assertIsNotNone(receipt)
        self.assertEqual(receipt["status"], "FAILED")
        self.assertFalse(receipt["releaseAcceptance"])
        self.assertIsNone(receipt["finalSkillCommit"])
        self.assertFalse((fixture.output / "compatibility-manifest.proposed.json").exists())
        self.assertFalse((fixture.output / "compatibility-manifest.proposed.patch").exists())

    def test_exact_tuple_proposal_preserves_metadata_and_owns_inspector_temp(self):
        fixture = Fixture()
        row, receipt = fixture.run()
        self.assertEqual(row["status"], "PASS")
        self.assertEqual(row["exitCode"], 0)
        self.assertEqual(receipt["status"], "PROPOSAL_CAPTURED_NO_RELEASE_ACCEPTANCE")
        self.assertFalse(receipt["releaseAcceptance"])
        self.assertIsNone(receipt["finalSkillCommit"])
        manifest = json.loads((fixture.output / "compatibility-manifest.proposed.json").read_bytes())
        expected = dict(fixture.base_manifest)
        expected.update(compilerCommit=fixture.s, docsCommit=fixture.d,
                        skillVersion="synthetic-control-only", languageVersion="2.0",
                        catalogSchemaVersion="3.0", schemaFingerprint="1" * 64,
                        codecFingerprint="2" * 64, macroFingerprint="3" * 64,
                        compilerBinarySHA256=hashlib.sha256(fixture.binary.read_bytes()).hexdigest())
        self.assertEqual(manifest, expected)
        self.assertEqual(manifest["compilerBinarySHA256"], receipt["compiler"]["sha256"])
        self.assertEqual((receipt["compiler"]["goos"], receipt["compiler"]["goarch"]), ("linux", "arm64"))
        inspected = Path(json.loads(fixture.metadata_probe.read_text())["snapshot"])
        self.assertTrue(inspected.is_relative_to(fixture.output / "runtime"))
        self.assertFalse(inspected.is_relative_to(fixture.source))
        self.assertTrue(fixture.cap_marker.is_file())
        for source in (fixture.source, fixture.docs, fixture.consumer):
            self.assertEqual(fixture.git(source, "status", "--porcelain=v1", "--untracked-files=all"), "")

    def test_source_and_binary_identity_reject_before_capability_execution(self):
        for problem in ("wrong-source", "wrong-artifact", "wrong-binary-role", "hidden-source-change",
                        "wrong-os", "wrong-architecture", "wrong-native-host"):
            with self.subTest(problem=problem):
                fixture = Fixture(module_path="github.com/electrikmilk/cherri/cmd/cherri-migrate"
                                  if problem == "wrong-binary-role" else "github.com/electrikmilk/cherri",
                                  compiler_goos="darwin" if problem == "wrong-os" else "linux",
                                  compiler_goarch="amd64" if problem == "wrong-architecture" else "arm64",
                                  native_machine="x86_64" if problem == "wrong-native-host" else "aarch64")
                changes = {}
                if problem == "wrong-source":
                    changes["--compiler-commit"] = "0" * 40
                elif problem == "wrong-artifact":
                    changes["--compiler-sha256"] = "f" * 64
                elif problem == "hidden-source-change":
                    fixture.git(fixture.source, "update-index", "--assume-unchanged", "README")
                    (fixture.source / "README").write_text("hidden synthetic change\n")
                row, receipt = fixture.run(change=changes)
                self.assert_failed_without_proposal(fixture, row, receipt)
                self.assertFalse(fixture.cap_marker.exists())

    def test_explicit_amd64_profile_requires_matching_host_and_binary(self):
        cases = (
            ("native_amd64", "amd64", "x86_64", "linux", "amd64", True),
            ("default_still_arm64", "amd64", "x86_64", "linux", None, False),
            ("wrong_native_host", "amd64", "aarch64", "linux", "amd64", False),
            ("wrong_compiler_architecture", "arm64", "x86_64", "linux", "amd64", False),
            ("wrong_os", "amd64", "x86_64", "darwin", "amd64", False),
            ("unknown_host", "amd64", "unrecognized", "linux", "amd64", False),
        )
        for name, architecture, machine, system, selection, accepted in cases:
            with self.subTest(case=name):
                fixture = Fixture(compiler_goarch=architecture, native_machine=machine,
                                  compiler_goos=system)
                row, receipt = fixture.run(native_architecture=selection)
                self.assertEqual(receipt["nativeArchitecture"], selection or "arm64")
                if accepted:
                    self.assertEqual(row["exitCode"], 0)
                    self.assertEqual(receipt["status"], "PROPOSAL_CAPTURED_NO_RELEASE_ACCEPTANCE")
                    self.assertFalse(receipt["releaseAcceptance"])
                    self.assertEqual(receipt["compiler"]["goarch"], "amd64")
                    manifest = json.loads((fixture.output / "compatibility-manifest.proposed.json").read_bytes())
                    self.assertEqual(manifest["compilerBinarySHA256"],
                                     hashlib.sha256(fixture.binary.read_bytes()).hexdigest())
                    self.assertEqual(manifest["compilerCommit"], fixture.s)
                    self.assertEqual(manifest["docsCommit"], fixture.d)
                    self.assertTrue(fixture.cap_marker.is_file())
                else:
                    self.assert_failed_without_proposal(fixture, row, receipt)
                    self.assertFalse(fixture.cap_marker.exists())

    def test_semantic_capability_drift_rejects_after_actual_synthetic_capture(self):
        for changes, expected_error in (({"protocolVersion": "2.0"}, "protocol change"),
                                        ({"macroFingerprint": None}, "missing capability field")):
            with self.subTest(changes=changes):
                fixture = Fixture(captured_capability_changes=changes)
                row, receipt = fixture.run()
                self.assert_failed_without_proposal(fixture, row, receipt)
                self.assertTrue(fixture.cap_marker.is_file())
                self.assertNotIn("finalSourceError", receipt)
                self.assertIn(expected_error, receipt["error"]["message"])

    def test_documentation_literals_reject_additional_binding_routes(self):
        initial = b"COMPILER_SHA = 'selected'\n"
        self.assertEqual(producer.literal(initial + b"def read():\n    return COMPILER_SHA\n", "COMPILER_SHA"), "selected")
        additions = ("COMPILER_SHA: str = 'other'\n", "COMPILER_SHA += 'other'\n",
                     "if True:\n    COMPILER_SHA = 'other'\n", "del COMPILER_SHA\n",
                     "from somewhere import other as COMPILER_SHA\n",
                     "globals()['COMPILER_SHA'] = 'other'\n")
        for addition in additions:
            with self.subTest(addition=addition), self.assertRaises(ValueError):
                producer.literal(initial + addition.encode(), "COMPILER_SHA")

    def test_both_docs_pins_and_complete_reference_bodies_are_required(self):
        fixture = Fixture()
        selected = ("scripts/smoke_test_snippets.py", "scripts/verify_generated_reference.py",
                    "fork-language/actions.md", "fork-language/triggers.md")
        original = {name: (fixture.docs / name).read_bytes() for name in selected}
        for name in selected:
            with self.subTest(path=name):
                changed = original[name].replace(fixture.s.encode(), b"c" * 40) if name.startswith("scripts/") else original[name] + b"body drift\n"
                (fixture.docs / name).write_bytes(changed)
                with self.assertRaises(ValueError):
                    producer.verify_documentation(fixture.source, document_witnesses(fixture.source),
                        fixture.docs, document_witnesses(fixture.docs), fixture.s, fixture.caps)
                (fixture.docs / name).write_bytes(original[name])

    def test_terminal_stderr_burst_cannot_bypass_stream_bound(self):
        root = control_directory("terminal-stderr")
        (root / "commands").mkdir()
        def terminal(argv, **kwargs):
            output, name = kwargs["output"], kwargs["name"]
            (output / (name + ".stdout.original")).write_bytes(b"otherwise valid output\n")
            (output / (name + ".stderr.original")).write_bytes(b"x" * 1025)
            return {"status": "PASS", "exitCode": 0}
        observed = types.SimpleNamespace(run_owned=terminal, require_success=lambda row: row)
        audit = producer.Audit(observed, None, root)
        with mock.patch.object(producer, "MAX_STREAM", 1024), self.assertRaises(ValueError):
            audit.command(["synthetic-terminal-burst"], root)

    def test_command_failure_and_source_change_preserve_failure_originals(self):
        for problem in ("command-failure", "source-change"):
            with self.subTest(problem=problem):
                fixture = Fixture(compiler_exit=7 if problem == "command-failure" else 0,
                                  mutate_source=problem == "source-change")
                row, receipt = fixture.run()
                self.assert_failed_without_proposal(fixture, row, receipt)
                self.assertTrue(fixture.cap_marker.is_file())
                self.assertTrue(list((fixture.output / "commands").glob("*.process.original.json")))
                if problem == "source-change":
                    self.assertIn("finalSourceError", receipt)

    def test_cancel_after_proposal_write_cannot_return_success(self):
        fixture = Fixture()
        row, receipt = fixture.run(cancel_at_proposal=True)
        self.assertNotEqual(row["exitCode"], 0)
        self.assertIsNotNone(receipt)
        self.assertEqual(receipt["status"], "FAILED")
        self.assertFalse(receipt["releaseAcceptance"])
        self.assertIsNone(receipt["finalSkillCommit"])
        self.assertEqual(receipt["error"]["type"], "OwnerAbort")
        # The written partial proposal is preserved as an interrupted original;
        # its presence never substitutes for a successful owner terminal result.
        self.assertTrue((fixture.output / "compatibility-manifest.proposed.json").is_file())

    def test_occupied_and_source_overlapping_outputs_stop_before_loading_tools(self):
        fixture = Fixture()
        occupied = fixture.root / "occupied"
        occupied.mkdir()
        marker = occupied / "preserve"
        marker.write_bytes(b"existing bytes\n")
        for selected in (occupied, fixture.source / "new-output"):
            args = fixture.arguments()
            args[args.index("--output-dir") + 1] = str(selected)
            with self.subTest(output=str(selected)), mock.patch.object(sys, "argv", [str(PRODUCER), *args]), \
                    mock.patch.object(producer, "module_from_bytes", side_effect=AssertionError("must not load")), \
                    self.assertRaises(ValueError):
                producer.main()
        self.assertEqual(marker.read_bytes(), b"existing bytes\n")
        self.assertFalse((fixture.source / "new-output").exists())

    def test_capability_json_requires_one_finite_unambiguous_object(self):
        self.assertEqual(producer.strict_object(b'{"version":"synthetic"}'), {"version": "synthetic"})
        for raw in (b'{"x":1,"x":2}', b'[]', b'{"x":NaN}', b'{"x":1e400}', b'{"x":"\xff"}'):
            with self.subTest(raw=raw), self.assertRaises((ValueError, UnicodeError)):
                producer.strict_object(raw)


if __name__ == "__main__":
    unittest.main(verbosity=2)
