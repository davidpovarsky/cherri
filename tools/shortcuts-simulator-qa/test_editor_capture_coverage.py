import copy
import json
from pathlib import Path
import plistlib
import subprocess
import sys
import tempfile
import unittest

from editor_inspector import inspect
from test_editor_inspector import specimen


FIXTURE = Path(__file__).with_name("testdata") / "legacy-ax-groups-44238251950.json"


def current_capture(pages=2):
    """Synthetic AX control using the actual collector's declared field names."""
    source = specimen(("same", "same"), pages=pages)
    source[2].update({"schemaVersion": "1.5", "axTreePersisted": True,
                      "captureStatus": "EDITOR_CAPTURE_COMPLETE",
                      "totalPagesCaptured": pages, "maxEditorPages": 20})
    source[2]["bottomReachedEvidence"] = (
        "SINGLE_PAGE_NO_SCROLL_CONTAINER" if pages == 1 else
        f"MULTI_SIGNAL_STALL_AT_PAGE_{pages}:IDENTICAL_VISIBLE_LABEL_FRAME_DIGEST+ZERO_LAST_CARD_Y_DELTA")
    return source


class EditorCaptureCoverageTests(unittest.TestCase):
    def inspect_unchanged(self, source):
        before = copy.deepcopy(source)
        result = inspect(*source, "qa-unit-v2", "run-1", "synthetic-source")
        self.assertEqual(source, before)
        return result

    def assert_unverified(self, source, issue):
        observed, report = self.inspect_unchanged(source)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertEqual(observed["status"], "NEEDS_REVIEW")
        self.assertIn(issue, report["issues"])
        self.assertIn(issue, observed["issues"])
        return observed, report

    def test_complete_capture_keeps_repeated_actions_and_page_observations(self):
        observed, report = self.inspect_unchanged(current_capture(pages=3))
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(report["issues"], [])
        self.assertEqual(report["expectedNativeActionCount"], 2)
        self.assertEqual(observed["observedCardCount"], 2)
        self.assertTrue(all([capture["page"] for capture in card["observations"]] == [1, 2, 3]
                            for card in observed["cards"]))
        self.assertNotEqual(observed["cards"][0]["nodeId"], observed["cards"][1]["nodeId"])

    def test_single_page_complete_capture_remains_supported(self):
        _, report = self.inspect_unchanged(current_capture(pages=1))
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(report["schemaVersion"], "1.6")

    def test_unversioned_callers_without_completion_fields_keep_original_contract(self):
        source = specimen(("same", "same"), pages=3)
        self.assertNotIn("schemaVersion", source[2])
        observed, report = self.inspect_unchanged(source)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(report["issues"], [])
        self.assertEqual(len(observed["cards"]), 2)

    def test_explicit_failed_or_unproven_persistence_cannot_pass(self):
        for value in (False, None, 0, 1, "true", "false", [], {}):
            with self.subTest(value=value):
                source = current_capture()
                source[2]["axTreePersisted"] = value
                observed, report = self.assert_unverified(source, "AX_TREE_PERSISTENCE_UNVERIFIED")
                self.assertEqual(observed["observedCardCount"], 2)
                self.assertEqual(report["summary"]["matched"], 2)

    def test_partial_blocked_or_unknown_capture_status_cannot_pass(self):
        for value in ("PARTIAL_EDITOR_CAPTURE", "BLOCKED_SIMULATOR_APP", "COMPLETE", "", None, True):
            with self.subTest(value=value):
                source = current_capture()
                source[2]["captureStatus"] = value
                self.assert_unverified(source, "EDITOR_CAPTURE_INCOMPLETE")

    def test_declared_current_schema_requires_every_completion_field(self):
        for key, issue in (("axTreePersisted", "AX_TREE_PERSISTENCE_UNVERIFIED"),
                           ("captureStatus", "EDITOR_CAPTURE_INCOMPLETE"),
                           ("totalPagesCaptured", "AX_CAPTURE_PAGE_COUNT_INVALID"),
                           ("maxEditorPages", "AX_CAPTURE_PAGE_LIMIT_INVALID")):
            with self.subTest(key=key):
                source = current_capture()
                del source[2][key]
                self.assert_unverified(source, issue)
        source = current_capture()
        for key in ("axTreePersisted", "captureStatus", "totalPagesCaptured", "maxEditorPages"):
            del source[2][key]
        _, report = self.assert_unverified(source, "EDITOR_CAPTURE_INCOMPLETE")
        self.assertIn("AX_TREE_PERSISTENCE_UNVERIFIED", report["issues"])

    def test_total_pages_requires_a_positive_integer_without_boolean_coercion(self):
        for value in (None, False, True, 0, -1, 2.0, "2", [], {}):
            with self.subTest(value=value):
                source = current_capture()
                source[2]["totalPagesCaptured"] = value
                self.assert_unverified(source, "AX_CAPTURE_PAGE_COUNT_INVALID")

    def test_page_limit_requires_a_positive_integer_and_covers_declared_total(self):
        for value in (None, False, True, 0, -1, 1, 20.0, "20", [], {}):
            with self.subTest(value=value):
                source = current_capture()
                source[2]["maxEditorPages"] = value
                self.assert_unverified(source, "AX_CAPTURE_PAGE_LIMIT_INVALID")

    def test_missing_middle_page_cannot_be_hidden_by_matching_action_count(self):
        source = current_capture(pages=3)
        source[1][:] = [node for node in source[1] if node["sourceScreenIndex"] != 2]
        observed, report = self.assert_unverified(source, "AX_CAPTURE_PAGE_INVENTORY_MISMATCH")
        self.assertEqual(observed["observedCardCount"], 2)
        self.assertEqual(report["summary"]["matched"], 2)
        self.assertEqual([capture["page"] for capture in observed["cards"][0]["observations"]], [1, 3])

    def test_page_inventory_must_start_at_one_and_end_at_declared_total(self):
        for total in (1, 3, 10 ** 30):
            with self.subTest(total=total):
                source = current_capture()
                source[2]["totalPagesCaptured"] = total
                source[2]["maxEditorPages"] = max(total, 20)
                self.assert_unverified(source, "AX_CAPTURE_PAGE_INVENTORY_MISMATCH")
        for mapping in ({1: 2, 2: 3}, {1: 1, 2: 3}):
            with self.subTest(mapping=mapping):
                source = current_capture()
                for node in source[1]:
                    node["sourceScreenIndex"] = mapping[node["sourceScreenIndex"]]
                self.assert_unverified(source, "AX_CAPTURE_PAGE_INVENTORY_MISMATCH")

    def test_invalid_page_indices_are_rejected_without_coercion_or_sorting_crash(self):
        for value in (None, False, True, 0, -1, 1.0, "1", [], {}):
            with self.subTest(value=value):
                source = current_capture()
                source[1][0]["sourceScreenIndex"] = value
                self.assert_unverified(source, "AX_CAPTURE_PAGE_INDEX_INVALID")
        source = current_capture()
        del source[1][0]["sourceScreenIndex"]
        self.assert_unverified(source, "AX_CAPTURE_PAGE_INDEX_INVALID")

    def test_explicit_fields_cannot_bypass_checks_by_omitting_schema_version(self):
        source = current_capture()
        del source[2]["schemaVersion"]
        self.assertEqual(self.inspect_unchanged(source)[1]["status"], "PASS")
        for key, value, issue in (("axTreePersisted", False, "AX_TREE_PERSISTENCE_UNVERIFIED"),
                                  ("captureStatus", "PARTIAL_EDITOR_CAPTURE", "EDITOR_CAPTURE_INCOMPLETE"),
                                  ("totalPagesCaptured", 3, "AX_CAPTURE_PAGE_INVENTORY_MISMATCH")):
            with self.subTest(key=key):
                changed = copy.deepcopy(source)
                changed[2][key] = value
                self.assert_unverified(changed, issue)
        source = specimen()
        source[2]["axTreePersisted"] = False
        self.assert_unverified(source, "AX_TREE_PERSISTENCE_UNVERIFIED")

    def test_unknown_declared_schema_does_not_borrow_current_completion_contract(self):
        for version in (None, "", "1.4", "1.6", 1.5, True):
            with self.subTest(version=version):
                source = current_capture()
                source[2]["schemaVersion"] = version
                self.assert_unverified(source, "AX_CAPTURE_SCHEMA_UNSUPPORTED")

    def test_actual_legacy_subtree_fixture_is_not_a_complete_page_inventory(self):
        fixture = json.loads(FIXTURE.read_text(encoding="utf-8"))
        before = copy.deepcopy(fixture)
        self.assertEqual(fixture["scope"], "EXACT_SANITIZED_AX_SUBTREES_NOT_A_COMPLETE_EDITOR_CAPTURE")
        self.assertEqual(fixture["coverage"]["schemaVersion"], "1.5")
        self.assertEqual(fixture["coverage"]["totalPagesCaptured"], 7)
        self.assertEqual({node["sourceScreenIndex"] for node in fixture["nodes"]}, {1, 2, 3})
        native = {"WFWorkflowActions": [{"WFWorkflowActionIdentifier": "is.workflow.actions.comment",
                   "WFWorkflowActionParameters": {"WFCommentActionText": "ANCHOR_CARD_01_TOP_HEADER"}}]}
        observed, report = inspect(native, fixture["nodes"], fixture["coverage"],
                                   "qa-functional-legacy", fixture["coverage"]["runId"], fixture["compilerSha"])
        self.assertEqual(fixture, before)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertIn("AX_CAPTURE_PAGE_INVENTORY_MISMATCH", report["issues"])
        self.assertIn("PAGE_OVERLAP_WITHOUT_STABLE_IDENTITY", report["issues"])
        self.assertEqual(observed["observedCardCount"], 10)
        self.assertEqual(report["summary"]["matched"], 0)
        self.assertEqual(report["actions"][0]["status"], "AX_UNEXPOSED")

    def test_completion_metadata_never_grants_empty_workflow_acceptance(self):
        source = current_capture()
        source[0]["WFWorkflowActions"] = []
        _, report = self.inspect_unchanged(source)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertEqual(report["summary"]["matched"], 0)
        self.assertIn("ACTION_COUNT_MISMATCH", report["issues"])

    def test_cli_returns_nonzero_for_failed_persistence_and_retains_observations(self):
        source = current_capture()
        source[2]["axTreePersisted"] = False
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
            ], capture_output=True, text=True, check=False)
            self.assertEqual(result.returncode, 2, result.stderr)
            self.assertEqual(json.loads(result.stdout)["status"], "NEEDS_REVIEW")
            observed = json.loads((root / "out/editor-actions.json").read_text(encoding="utf-8"))
            self.assertIn("AX_TREE_PERSISTENCE_UNVERIFIED", observed["issues"])
            self.assertEqual(observed["observedCardCount"], 2)
            self.assertEqual(observed["cards"][0]["observations"][0]["axTree"]["nodes"][1]["value"], "same")


if __name__ == "__main__":
    unittest.main()
