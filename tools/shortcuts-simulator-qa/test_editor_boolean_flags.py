import json
import unittest

from editor_inspector import inspect
from test_editor_inspector import specimen


class EditorBooleanEvidenceTests(unittest.TestCase):
    """Synthetic collector inputs; these tests do not capture Apple UI."""

    def source(self, values=("only action",), current=True):
        document, nodes, coverage = specimen(values)
        if current:
            coverage.update(
                schemaVersion="1.5", axTreePersisted=True,
                captureStatus="EDITOR_CAPTURE_COMPLETE", totalPagesCaptured=1,
                maxEditorPages=12,
                bottomReachedEvidence="SINGLE_PAGE_NO_SCROLL_CONTAINER")
        return document, nodes, coverage

    def result(self, source):
        original = json.dumps(source, ensure_ascii=False, sort_keys=True)
        result = inspect(*source, "qa-unit-v2", "run-1", "synthetic-source-sha")
        self.assertEqual(json.dumps(source, ensure_ascii=False, sort_keys=True), original)
        return result

    def assert_unobserved_card(self, source):
        hierarchy, report = self.result(source)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertEqual(report["observedCardCount"], 0)
        self.assertIn("ACTION_COUNT_MISMATCH", report["issues"])
        self.assertEqual(hierarchy["cards"], [])
        row = report["actions"][0]
        self.assertEqual(row["status"], "NOT_FOUND")
        self.assertEqual(row["evidence"], [])
        self.assertEqual(row["visibleParameters"], [])
        self.assertEqual(report["summary"]["matched"], 0)

    def assert_unverified_editor(self, source):
        hierarchy, report = self.result(source)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertIn("EDITOR_IDENTITY_NOT_VERIFIED", report["issues"])
        # Retain the existing per-card observations; this is an overall editor
        # verification gate, not a rewrite or suppression of collected values.
        self.assertEqual(report["observedCardCount"], 1)
        self.assertEqual(report["actions"][0]["status"], "MATCH")
        capture = hierarchy["cards"][0]["observations"][0]
        self.assertEqual(capture["valueControls"], [
            {"nodeId": "p1:n2", "role": "TextView", "value": "only action"}])

    def test_string_card_visibility_cannot_verify_an_action(self):
        for value in ("false", "true", "0"):
            with self.subTest(value=value):
                source = self.source()
                source[1][1]["visible"] = value
                self.assert_unobserved_card(source)

    def test_numeric_card_visibility_cannot_verify_an_action(self):
        for value in (1, 1.0, -1, 2.5):
            with self.subTest(type=type(value).__name__, value=value):
                source = self.source()
                source[1][1]["visible"] = value
                self.assert_unobserved_card(source)

    def test_container_card_visibility_cannot_verify_an_action(self):
        for value in ([True], {"visible": True}):
            with self.subTest(type=type(value).__name__):
                source = self.source()
                source[1][1]["visible"] = value
                self.assert_unobserved_card(source)

    def test_editor_opened_requires_boolean_true(self):
        for value in ("false", "true", 1, 1.0, [True], {"opened": True}):
            with self.subTest(type=type(value).__name__, value=value):
                source = self.source()
                source[2]["editorOpened"] = value
                self.assert_unverified_editor(source)

    def test_editor_identity_verified_requires_boolean_true(self):
        for value in ("false", "true", 1, 1.0, [True], {"verified": True}):
            with self.subTest(type=type(value).__name__, value=value):
                source = self.source()
                source[2]["editorIdentityVerified"] = value
                self.assert_unverified_editor(source)

    def test_false_and_missing_card_visibility_remain_unobserved(self):
        for value in (False, None, 0, "", [], {}):
            with self.subTest(value=value):
                source = self.source()
                source[1][1]["visible"] = value
                self.assert_unobserved_card(source)
        source = self.source()
        del source[1][1]["visible"]
        self.assert_unobserved_card(source)

    def test_false_and_missing_editor_flags_remain_unverified(self):
        for key in ("editorOpened", "editorIdentityVerified"):
            for value in (False, None, 0, "", [], {}):
                with self.subTest(key=key, value=value):
                    source = self.source()
                    source[2][key] = value
                    self.assert_unverified_editor(source)
            source = self.source()
            del source[2][key]
            self.assert_unverified_editor(source)

    def test_real_true_flags_preserve_exact_value_evidence(self):
        hierarchy, report = self.result(self.source())
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(report["issues"], [])
        parameter = report["actions"][0]["visibleParameters"][0]
        self.assertEqual(parameter["status"], "MATCH")
        self.assertEqual(parameter["valueEvidence"], [
            {"kind": "AX", "page": 1, "nodeId": "p1:n2",
             "role": "TextView", "field": "value"}])
        tree = hierarchy["cards"][0]["observations"][0]["axTree"]
        self.assertIs(tree["nodes"][0]["visible"], True)
        self.assertIs(tree["nodes"][1]["visible"], True)

    def test_legacy_unversioned_true_flags_preserve_matching(self):
        source = self.source(current=False)
        self.assertNotIn("schemaVersion", source[2])
        hierarchy, report = self.result(source)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(report["actions"][0]["status"], "MATCH")
        self.assertEqual(hierarchy["cards"][0]["nodeId"], "p1:n1")

    def test_equal_adjacent_actions_keep_their_distinct_observations(self):
        hierarchy, report = self.result(self.source(("same", "same")))
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(report["observedCardCount"], 2)
        self.assertEqual([row["status"] for row in report["actions"]], ["MATCH", "MATCH"])
        self.assertEqual([card["nodeId"] for card in hierarchy["cards"]], ["p1:n1", "p1:n3"])
        self.assertNotEqual(report["actions"][0]["nativeUUIDDigest"],
                            report["actions"][1]["nativeUUIDDigest"])


if __name__ == "__main__":
    unittest.main()
