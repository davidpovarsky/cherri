"""Synthetic controls for original-byte intake; no Go, signer or workflow execution."""
from pathlib import Path
import json
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parent))
import verify_publication_suite as intake
import run_full_go_suite as canonical
import test_run_full_go_suite as fixtures

SANITIZER_TESTS = (
    "TestSanitizeTextRedactsPersonalValues",
    "TestSanitizeTextPreservesSystemConstants",
    "TestNormalizeValueShapes",
    "TestAnalyzeClassificationsAndEvidence",
)


def sanitizer_stdout():
    lines = ["ok\tgithub.com/electrikmilk/cherri\t0.01s"]
    for name in SANITIZER_TESTS:
        lines.extend(["=== RUN   " + name, "--- PASS: " + name + " (0.00s)"])
    lines.extend(["PASS", "ok\tgithub.com/electrikmilk/cherri/tools/shortcut-corpus\t0.02s"])
    return ("\n".join(lines) + "\n").encode()


def make_fixture(root, source="a"*40, run_id="123456", attempt="1"):
    """Reuse the existing complete canonical-suite fixture with explicit fake Go."""
    root = Path(root)
    report_root = root / "reports"
    report_root.mkdir()
    fixture = fixtures.AcceptancePartitionIntegrityTests()
    fixture.setUp()
    try:
        fixture.root = report_root
        fixture.source, fixture.run_id, fixture.attempt = source, run_id, attempt
        fixture.packages = ["github.com/electrikmilk/cherri",
                            "github.com/electrikmilk/cherri/tools/shortcut-corpus",
                            canonical.ACCEPTANCE_PACKAGE]
        ordinary_fake = fixture.fake_go
        def fake_go(argv, **kwargs):
            if "-json" not in argv:
                kwargs["stdout"].write(sanitizer_stdout())
                return subprocess.CompletedProcess(argv, 0)
            return ordinary_fake(argv, **kwargs)
        fixture.fake_go = fake_go
        reports = fixture.reports()
        for report in reports:
            old = report_root / (report["platform"] + "-" + str(report["shard_index"]))
            role = "ordinary" if report["mode"] == "ordinary" else report["shard_index"]
            destination = report_root / intake.report_name(report["platform"], role)
            old.rename(destination)
            report.update(observed_utc="2020-01-01T00:00:20Z", complete_suite_claimed=False)
            (destination / "cherri-full-go-suite.json").write_text(json.dumps(report, indent=2) + "\n")
        aggregate = canonical.aggregate_reports(reports, source=source, run_id=run_id, run_attempt=attempt)
        paths = sorted(report_root.glob("*/cherri-full-go-suite.json"))
        aggregate["input_reports"] = [canonical.file_pin(p) for p in paths]
        aggregate["observed_utc"] = "2020-01-01T00:00:40Z"
        aggregate_path = root / "cherri-full-go-suite-aggregate.json"
        aggregate_path.write_text(json.dumps(aggregate, indent=2) + "\n")
        return report_root, aggregate_path
    finally:
        fixture.doCleanups()


class PublicationSuiteIntakeTests(unittest.TestCase):
    def setUp(self):
        self.root = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.reports, self.aggregate = make_fixture(self.root)

    def verify(self):
        return intake.verify(self.reports, self.aggregate, "a"*40, "123456", "1")

    def rewrite(self, path, change):
        obj = json.loads(path.read_bytes())
        change(obj)
        path.write_text(json.dumps(obj) + "\n")

    def test_complete_originals_reuse_canonical_validator_without_execution(self):
        before = intake.inventory(self.root)
        with patch.object(intake.suite, "execute_plan", side_effect=AssertionError("execution forbidden")), \
             patch.object(intake.suite, "discover_acceptance", side_effect=AssertionError("discovery forbidden")):
            result = self.verify()
        self.assertEqual(result["report_count"], 10)
        self.assertEqual(result["ordinary_reports"], 2)
        self.assertEqual(result["acceptance_reports"], 8)
        self.assertTrue(result["aggregate_matches"])
        self.assertTrue(result["original_streams_verified"])
        self.assertFalse(result["test_execution_invoked"])
        self.assertFalse(result["formal_acceptance_granted"])
        self.assertEqual(intake.inventory(self.root), before)

    def test_missing_and_duplicate_role_do_not_become_complete(self):
        directory = self.reports / "cherri-full-go-suite-acceptance-ubuntu-latest-0"
        original = directory / "cherri-full-go-suite.json"
        original.unlink()
        with self.assertRaises((ValueError, FileNotFoundError)):
            self.verify()

    def test_stale_source_run_and_attempt_fail_closed(self):
        path = self.reports / "cherri-full-go-suite-build-test-linux/cherri-full-go-suite.json"
        saved = path.read_bytes()
        for key, value in (("source_sha", "b"*40), ("run_id", "999"), ("run_attempt", "2")):
            with self.subTest(key=key):
                path.write_bytes(saved)
                self.rewrite(path, lambda data: data.update({key: value}))
                with self.assertRaisesRegex(ValueError, "failed, stale"):
                    self.verify()

    def test_aggregate_booleans_cannot_replace_original_report_binding(self):
        self.rewrite(self.aggregate, lambda data: data["input_reports"][0].update(sha256="f"*64))
        with self.assertRaisesRegex(ValueError, "exact ten original"):
            self.verify()

    def test_dirty_partial_and_schema_ambiguity_rejected(self):
        path = self.reports / "cherri-full-go-suite-build-test-linux/cherri-full-go-suite.json"
        original = path.read_bytes()
        for change in (
                lambda data: data.update(source_status_before=" M private", source_status_after=" M private"),
                lambda data: data.update(complete_suite_claimed=True)):
            path.write_bytes(original)
            self.rewrite(path, change)
            with self.assertRaises(ValueError):
                self.verify()
        path.write_bytes(original[:-2] + b', "source_sha": "' + b"a"*40 + b'"}\n')
        with self.assertRaisesRegex(ValueError, "duplicate"):
            self.verify()

    def test_all_original_streams_remain_mandatory(self):
        stream = self.reports / "cherri-full-go-suite-build-test-macos/ordinary.stderr.original"
        original = stream.read_bytes()
        stream.write_bytes(original + b"tampered")
        with self.assertRaisesRegex(ValueError, "original stream bytes"):
            self.verify()
        stream.unlink()
        with self.assertRaises(ValueError):
            self.verify()
        target = self.root / "redirected.stderr"
        target.write_bytes(original)
        stream.symlink_to(target)
        with self.assertRaises(ValueError):
            self.verify()

    def test_changed_aggregate_coverage_is_recomputed(self):
        self.rewrite(self.aggregate, lambda data: data["platforms"]["linux"].update(acceptance_parents=999))
        with self.assertRaisesRegex(ValueError, "complete canonical"):
            self.verify()


if __name__ == "__main__":
    if len(sys.argv) == 6 and sys.argv[1] == "--write-synthetic-fixture":
        root, source, run_id, attempt = sys.argv[2:]
        reports, aggregate = make_fixture(Path(root), source, run_id, attempt)
        print(json.dumps({"synthetic": True, "reports": str(reports), "aggregate": str(aggregate),
                          "GoExecuted": False, "workflowExecuted": False, "formalAcceptance": False}))
    else:
        unittest.main()
