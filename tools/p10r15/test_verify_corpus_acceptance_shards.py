import copy
import json
import os
import subprocess
import sys
import unittest
from pathlib import Path
import run_full_go_suite as suite
import test_run_full_go_suite as original_controls
import verify_corpus_acceptance_shards as corpus


class CorpusAcceptanceCustodyTests(unittest.TestCase):
    def setUp(self):
        self.fixture = original_controls.AcceptancePartitionIntegrityTests(
            "test_discovery_uses_actual_names_including_examples_and_fuzz_seeds")
        self.fixture.setUp()
        self.addCleanup(self.fixture.doCleanups)
        all_reports = self.fixture.reports()
        self.reports = [r for r in all_reports if r["platform"] == "linux" and r["mode"] == "acceptance"]
        self.identity = {"source": self.fixture.source, "run_id": self.fixture.run_id,
                         "run_attempt": self.fixture.attempt}
        for report in self.reports:
            path = self.fixture.root / ("linux-" + str(report["shard_index"])) / "cherri-full-go-suite.json"
            path.write_text(json.dumps(report))
        self.root = self.fixture.root

    def test_original_four_shards_and_streams_pass_without_full_suite_credit(self):
        result = corpus.verify_directory(self.root, **self.identity)
        self.assertTrue(result["success"])
        self.assertEqual(result["acceptance_parents"], len(self.fixture.names))
        self.assertEqual(result["passed_parents"], len(self.fixture.names))
        self.assertEqual(result["skipped_parents"], 0)
        self.assertFalse(result["complete_suite_claimed"])
        self.assertFalse(result["native_acceptance_claimed"])
        with self.assertRaises(ValueError):
            suite.aggregate_reports(self.reports, **self.identity)

    def test_missing_duplicate_foreign_stale_failed_dirty_or_changed_inventory_rejected(self):
        for mutation in ("missing", "duplicate", "foreign", "source", "run", "attempt",
                         "failed", "dirty", "inventory", "packages", "selection", "timeout"):
            reports = copy.deepcopy(self.reports)
            if mutation == "missing": reports.pop()
            elif mutation == "duplicate": reports[-1] = copy.deepcopy(reports[0])
            elif mutation == "foreign": reports[0]["platform"] = "darwin"
            elif mutation == "source": reports[0]["source_sha"] = "b" * 40
            elif mutation == "run": reports[0]["run_id"] = "old"
            elif mutation == "attempt": reports[0]["run_attempt"] = "2"
            elif mutation == "failed": reports[0]["success"] = False
            elif mutation == "dirty":
                reports[0]["source_status_before"] = reports[0]["source_status_after"] = " M file.go\n"
            elif mutation == "inventory": reports[0]["acceptance_inventory"].pop()
            elif mutation == "packages": reports[0]["all_packages"] = reports[0]["all_packages"] + ["foreign/package"]
            elif mutation == "selection": reports[0]["invocations"][0]["parents"].pop()
            elif mutation == "timeout": reports[0]["invocations"][0]["timeout"] = "0"
            with self.subTest(mutation=mutation), self.assertRaises(ValueError):
                corpus.aggregate(reports, **self.identity)

    def test_tampered_originals_and_rebound_digest_without_actual_events_rejected(self):
        report = self.reports[0]
        directory = self.root / "linux-0"
        path = directory / "acceptance-0.jsonl"
        path.write_bytes(original_controls.FullGoSuiteIntegrityTests.events(["TestInvented"]))
        with self.assertRaisesRegex(ValueError, "original stream bytes"):
            corpus.verify_directory(self.root, **self.identity)
        report["invocations"][0]["stdout"] = suite.file_pin(path)
        (directory / "cherri-full-go-suite.json").write_text(json.dumps(report))
        with self.assertRaisesRegex(ValueError, "outside its selected shard"):
            corpus.verify_directory(self.root, **self.identity)

    def test_extra_duplicate_field_and_symlink_reports_rejected(self):
        path = self.root / "linux-0/cherri-full-go-suite.json"
        original = path.read_bytes()
        path.write_bytes(b'{"success":false,' + original[1:])
        with self.assertRaisesRegex(ValueError, "duplicate"):
            corpus.verify_directory(self.root, **self.identity)
        path.unlink()
        other = self.root / "detached.json"
        other.write_bytes(original)
        path.symlink_to(other)
        with self.assertRaisesRegex(ValueError, "invalid original"):
            corpus.verify_directory(self.root, **self.identity)
        path.unlink()
        path.write_bytes(original)
        extra = self.root / "extra"
        extra.mkdir()
        (extra / path.name).write_bytes(original)
        with self.assertRaisesRegex(ValueError, "exactly four"):
            corpus.verify_directory(self.root, **self.identity)

    def test_original_conditional_skip_remains_skip(self):
        report = self.reports[0]
        directory = self.root / "linux-0"
        path = directory / "acceptance-0.jsonl"
        raw = path.read_bytes()
        selected = report["invocations"][0]["parents"][0]
        events = [json.loads(line) for line in raw.splitlines()]
        for event in events:
            if event.get("Test") == selected and event["Action"] == "pass":
                event["Action"] = "skip"
        path.write_bytes(b"".join((json.dumps(event) + "\n").encode() for event in events))
        row = report["invocations"][0]
        row["stdout"] = suite.file_pin(path)
        row["parent_results"] = suite.parent_results(path, row["parents"])
        (directory / "cherri-full-go-suite.json").write_text(json.dumps(report))
        result = corpus.verify_directory(self.root, **self.identity)
        self.assertEqual(result["skipped_parents"], 1)
        self.assertEqual(result["passed_parents"], len(self.fixture.names) - 1)


    def test_actual_corpus_bash_dispatch_keeps_every_other_tool_and_rejects_bad_inventory(self):
        workflow = Path(__file__).resolve().parents[2] / ".github/workflows/shortcut-corpus.yml"
        text = workflow.read_text()
        section = text.split("      - name: Corpus and iCloud resolver tests\n", 1)[1].split("      - name:", 1)[0]
        body = section.split("        run: |\n", 1)[1]
        command = "\n".join(line[10:] for line in body.splitlines() if line.strip())
        binary_dir = self.root / "bin"
        binary_dir.mkdir()
        stub = binary_dir / "go"
        stub.write_text("#!" + sys.executable + "\n" + """import json, os, sys
if sys.argv[1:] == ['list', './tools/...']:
    print(os.environ['CORPUS_TEST_INVENTORY'])
    sys.exit(int(os.environ.get('CORPUS_TEST_LIST_EXIT', '0')))
with open(os.environ['CORPUS_TEST_CAPTURE'], 'a') as stream:
    stream.write(json.dumps(sys.argv[1:]) + '\\n')
""")
        stub.chmod(0o700)
        tools = ["github.com/electrikmilk/cherri/tools/shortcut-corpus",
                 suite.ACCEPTANCE_PACKAGE, "github.com/electrikmilk/cherri/tools/language-schema"]
        for mutation in ("valid", "missing", "duplicate", "list_failed", "empty"):
            capture = self.root / (mutation + ".commands.jsonl")
            inventory = list(tools)
            if mutation == "missing": inventory.remove(suite.ACCEPTANCE_PACKAGE)
            elif mutation == "duplicate": inventory.append(suite.ACCEPTANCE_PACKAGE)
            elif mutation == "empty": inventory = []
            env = dict(os.environ, PATH=str(binary_dir) + os.pathsep + os.environ["PATH"],
                       CORPUS_TEST_INVENTORY="\n".join(inventory),
                       CORPUS_TEST_CAPTURE=str(capture),
                       CORPUS_TEST_LIST_EXIT="3" if mutation == "list_failed" else "0")
            result = subprocess.run(["bash", "-c", command], env=env,
                                    capture_output=True, text=True, timeout=10)
            calls = [json.loads(line) for line in capture.read_text().splitlines()] if capture.exists() else []
            with self.subTest(mutation=mutation):
                if mutation == "valid":
                    self.assertEqual(result.returncode, 0, result.stderr)
                    self.assertEqual(calls, [
                        ["test", "-count=1", "-timeout", "20m", "-v", tools[0], tools[2]],
                        ["test", "-count=1", "./internal/icloudshortcut/...", "-v"]])
                else:
                    self.assertNotEqual(result.returncode, 0)
                    self.assertEqual(calls, [])


if __name__ == "__main__":
    unittest.main()
