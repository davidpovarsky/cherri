import copy
import json
from pathlib import Path
import plistlib
import subprocess
import sys
import tempfile
import unittest

from editor_inspector import inspect
from test_editor_capture_coverage import current_capture
from test_editor_inspector import specimen


DIGEST = "IDENTICAL_VISIBLE_LABEL_FRAME_DIGEST"
DELTA = "ZERO_LAST_CARD_Y_DELTA"
ANCHOR = "BOTTOM_ANCHOR_28_VISIBLE"
FIXTURE = Path(__file__).with_name("testdata") / "legacy-ax-groups-44238251950.json"


class EditorBottomEvidenceTests(unittest.TestCase):
    def inspect_unchanged(self, source):
        before = copy.deepcopy(source)
        result = inspect(*source, "qa-unit-v2", "run-1", "synthetic-source")
        self.assertEqual(source, before)
        return result

    def assert_unverified(self, source):
        observed, report = self.inspect_unchanged(source)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertEqual(observed["status"], "NEEDS_REVIEW")
        self.assertIn("EDITOR_BOTTOM_UNVERIFIED", report["issues"])
        self.assertIn("EDITOR_BOTTOM_UNVERIFIED", observed["issues"])
        return observed, report

    def test_actual_single_page_terminal_remains_supported(self):
        source = current_capture(pages=1)
        source[2]["bottomReachedEvidence"] = "SINGLE_PAGE_NO_SCROLL_CONTAINER"
        observed, report = self.inspect_unchanged(source)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(observed["observedCardCount"], 2)
        self.assertEqual(report["schemaVersion"], "1.6")

    def test_actual_multi_signal_terminals_preserve_repeated_actions(self):
        for signals in ((DIGEST, DELTA), (DIGEST, ANCHOR), (DELTA, ANCHOR),
                        (DIGEST, DELTA, ANCHOR)):
            with self.subTest(signals=signals):
                source = current_capture(pages=3)
                source[2]["bottomReachedEvidence"] = "MULTI_SIGNAL_STALL_AT_PAGE_3:" + "+".join(signals)
                observed, report = self.inspect_unchanged(source)
                self.assertEqual(report["status"], "PASS")
                self.assertEqual(observed["observedCardCount"], 2)
                self.assertNotEqual(observed["cards"][0]["nodeId"], observed["cards"][1]["nodeId"])
                self.assertTrue(all([capture["page"] for capture in card["observations"]] == [1, 2, 3]
                                    for card in observed["cards"]))

    def test_actual_identical_digest_only_stall_is_supported_after_page_one(self):
        for pages in (2, 3):
            with self.subTest(pages=pages):
                source = current_capture(pages=pages)
                source[2]["bottomReachedEvidence"] = f"MULTI_SIGNAL_STALL_AT_PAGE_{pages}:" + DIGEST
                _, report = self.inspect_unchanged(source)
                self.assertEqual(report["status"], "PASS")

    def test_original_unversioned_bottom_contract_is_unchanged(self):
        source = specimen(("same", "same"), pages=3)
        self.assertNotIn("schemaVersion", source[2])
        self.assertEqual(source[2]["bottomReachedEvidence"], "MULTI_SIGNAL_STALL_AT_PAGE_2")
        observed, report = self.inspect_unchanged(source)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(observed["observedCardCount"], 2)

    def test_blocked_unknown_missing_and_nonstring_terminals_are_unverified(self):
        for value in ("NOT_INSPECTED_FOREGROUND_UNAVAILABLE", "MAX_PAGES_REACHED",
                      "CAPTURE_FINISHED", "", None, True, False, 1, 0,
                      ["SINGLE_PAGE_NO_SCROLL_CONTAINER"], {"complete": True}):
            with self.subTest(value=value):
                source = current_capture()
                source[2]["bottomReachedEvidence"] = value
                self.assert_unverified(source)
        with self.subTest(value="missing-field"):
            source = current_capture()
            del source[2]["bottomReachedEvidence"]
            self.assert_unverified(source)

    def test_terminal_page_must_match_the_recorded_complete_inventory(self):
        for page in ("0", "1", "3", "02", "+2", "2.0", " 2", "2 ", "9" * 5000):
            with self.subTest(page=page[:20]):
                source = current_capture(pages=2)
                source[2]["bottomReachedEvidence"] = "MULTI_SIGNAL_STALL_AT_PAGE_" + page + ":" + DIGEST
                self.assert_unverified(source)

    def test_multiple_pages_cannot_claim_a_single_page_terminal(self):
        source = current_capture(pages=2)
        source[2]["bottomReachedEvidence"] = "SINGLE_PAGE_NO_SCROLL_CONTAINER"
        self.assert_unverified(source)

    def test_first_page_cannot_claim_a_scroll_stall(self):
        for signals in (DIGEST, DIGEST + "+" + DELTA, DELTA + "+" + ANCHOR):
            with self.subTest(signals=signals):
                source = current_capture(pages=1)
                source[2]["bottomReachedEvidence"] = "MULTI_SIGNAL_STALL_AT_PAGE_1:" + signals
                self.assert_unverified(source)

    def test_malformed_duplicate_and_unknown_stall_signals_are_unverified(self):
        for suffix in ("", "+", DIGEST + "+", "+" + DIGEST, DIGEST + "++" + DELTA,
                       DELTA + "+" + DELTA, DIGEST + "+" + DIGEST, "UNKNOWN+" + DELTA,
                       DIGEST + "+UNKNOWN", DIGEST.lower(), DIGEST + "\n", DIGEST + ":" + DELTA):
            with self.subTest(suffix=suffix):
                source = current_capture()
                source[2]["bottomReachedEvidence"] = "MULTI_SIGNAL_STALL_AT_PAGE_2:" + suffix
                self.assert_unverified(source)

    def test_one_non_digest_signal_cannot_establish_the_collector_stall_rule(self):
        for signal in (DELTA, ANCHOR):
            with self.subTest(signal=signal):
                source = current_capture()
                source[2]["bottomReachedEvidence"] = "MULTI_SIGNAL_STALL_AT_PAGE_2:" + signal
                self.assert_unverified(source)

    def test_explicit_completion_fields_cannot_bypass_bottom_checks_without_a_version(self):
        for bottom in ("CAPTURE_FINISHED", "MULTI_SIGNAL_STALL_AT_PAGE_3:" + DIGEST):
            with self.subTest(bottom=bottom):
                source = current_capture()
                del source[2]["schemaVersion"]
                source[2]["bottomReachedEvidence"] = bottom
                self.assert_unverified(source)

    def test_invalid_bottom_preserves_the_original_observed_cards_and_values(self):
        source = current_capture(pages=2)
        original_observed, original_report = self.inspect_unchanged(source)
        self.assertEqual(original_report["status"], "PASS")
        source[2]["bottomReachedEvidence"] = "NOT_INSPECTED_FOREGROUND_UNAVAILABLE"
        observed, report = self.assert_unverified(source)
        self.assertEqual(observed["cards"], original_observed["cards"])
        self.assertEqual(report["actions"], original_report["actions"])
        self.assertEqual(report["expectedNativeActionCount"], 2)
        self.assertEqual(report["summary"]["matched"], 2)

    def test_actual_partial_legacy_fixture_keeps_its_valid_terminal_but_stays_partial(self):
        fixture = json.loads(FIXTURE.read_text(encoding="utf-8"))
        before = copy.deepcopy(fixture)
        self.assertEqual(fixture["scope"], "EXACT_SANITIZED_AX_SUBTREES_NOT_A_COMPLETE_EDITOR_CAPTURE")
        self.assertEqual(fixture["coverage"]["bottomReachedEvidence"],
                         "MULTI_SIGNAL_STALL_AT_PAGE_7:" + "+".join((DIGEST, DELTA, ANCHOR)))
        native = {"WFWorkflowActions": [{"WFWorkflowActionIdentifier": "is.workflow.actions.comment",
                   "WFWorkflowActionParameters": {"WFCommentActionText": "ANCHOR_CARD_01_TOP_HEADER"}}]}
        observed, report = inspect(native, fixture["nodes"], fixture["coverage"],
                                   "qa-functional-legacy", fixture["coverage"]["runId"], fixture["compilerSha"])
        self.assertEqual(fixture, before)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertIn("AX_CAPTURE_PAGE_INVENTORY_MISMATCH", report["issues"])
        self.assertNotIn("EDITOR_BOTTOM_UNVERIFIED", report["issues"])
        self.assertEqual(observed["observedCardCount"], 10)
        self.assertEqual(report["summary"]["matched"], 0)

    def test_cli_rejects_a_wrong_terminal_page_and_retains_its_observations(self):
        source = current_capture(pages=2)
        source[2]["bottomReachedEvidence"] = "MULTI_SIGNAL_STALL_AT_PAGE_3:" + DIGEST
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            (root / "native.plist").write_bytes(plistlib.dumps(source[0]))
            (root / "tree.json").write_text(json.dumps(source[1]), encoding="utf-8")
            (root / "coverage.json").write_text(json.dumps(source[2]), encoding="utf-8")
            result = subprocess.run([
                sys.executable, str(Path(__file__).with_name("editor_inspector.py")),
                "--plist", str(root / "native.plist"), "--tree", str(root / "tree.json"),
                "--coverage", str(root / "coverage.json"), "--fixture", "qa-unit-v2",
                "--run-id", "run-1", "--source-sha", "synthetic-source", "--out-dir", str(root / "out"),
            ], capture_output=True, text=True, check=False, timeout=10)
            self.assertEqual(result.returncode, 2, result.stderr)
            self.assertEqual(json.loads(result.stdout)["status"], "NEEDS_REVIEW")
            observed = json.loads((root / "out/editor-actions.json").read_text(encoding="utf-8"))
            self.assertIn("EDITOR_BOTTOM_UNVERIFIED", observed["issues"])
            self.assertEqual(observed["observedCardCount"], 2)
            self.assertEqual(observed["cards"][0]["observations"][0]["axTree"]["nodes"][1]["value"], "same")


if __name__ == "__main__":
    unittest.main()
