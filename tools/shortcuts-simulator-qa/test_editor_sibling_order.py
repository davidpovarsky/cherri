"""Sibling-order admission must not fabricate a complete AX comparison."""
import copy
import unittest

from editor_inspector import inspect
from test_editor_inspector import specimen


class EditorSiblingOrderTests(unittest.TestCase):
    def source(self, pages=1):
        return specimen(("שָׁלוֹם 😀", "שָׁלוֹם 😀"), pages)

    def inspect_unchanged(self, source):
        before = copy.deepcopy(source)
        result = inspect(*source, "qa-unit-v2", "run-1", "source-sha")
        self.assertEqual(source, before)
        return result

    def assert_invalid_page(self, source, page=1):
        observed, compared = self.inspect_unchanged(source)
        self.assertEqual(compared["status"], "NEEDS_REVIEW")
        self.assertIn(f"AX_SIBLING_ORDER_INVALID_PAGE_{page}", compared["issues"])
        self.assertEqual(compared["expectedNativeActionCount"], 2)
        self.assertFalse(any(card["page"] == page for card in observed["cards"]))
        return observed, compared

    def test_legacy_omission_preserves_identical_action_occurrences(self):
        source = self.source()
        self.assertTrue(all("siblingOrder" not in node for node in source[1]))
        observed, compared = self.inspect_unchanged(source)
        self.assertEqual(compared["status"], "PASS")
        self.assertEqual(observed["observedCardCount"], 2)
        self.assertEqual(len({row["nativeUUIDDigest"] for row in compared["actions"]}), 2)
        self.assertEqual([row["status"] for row in compared["actions"]], ["MATCH", "MATCH"])

    def test_zero_and_sparse_integer_orders_preserve_three_page_observations(self):
        source = self.source(pages=3)
        for node in source[1]:
            node["siblingOrder"] = node["nodeIndex"] * 10
        observed, compared = self.inspect_unchanged(source)
        self.assertEqual(compared["status"], "PASS")
        self.assertEqual(observed["observedCardCount"], 2)
        self.assertTrue(all([capture["page"] for capture in card["observations"]] == [1, 2, 3]
                            for card in observed["cards"]))
        self.assertEqual([row["sourceIndex"] for row in compared["actions"]], [0, 1])

    def test_malformed_card_order_cannot_match_or_raise_a_sort_error(self):
        for value in (False, True, 1.0, "1", None, [], {}):
            with self.subTest(value=value, value_type=type(value).__name__):
                source = self.source()
                source[1][1]["siblingOrder"] = copy.deepcopy(value)
                observed, compared = self.assert_invalid_page(source)
                self.assertEqual(observed["observedCardCount"], 0)
                self.assertEqual(compared["summary"]["matched"], 0)

    def test_malformed_single_child_order_cannot_verify_its_value(self):
        for value in (False, True, 1.0, "1", None, [], {}):
            with self.subTest(value=value, value_type=type(value).__name__):
                source = self.source()
                source[1][2]["siblingOrder"] = copy.deepcopy(value)
                _, compared = self.assert_invalid_page(source)
                self.assertEqual(compared["summary"]["matched"], 0)
                self.assertTrue(all(row["status"] != "MATCH" for row in compared["actions"]))

    def test_negative_order_on_root_card_or_value_cannot_produce_match(self):
        for index in (0, 1, 2):
            with self.subTest(node=index):
                source = self.source()
                source[1][index]["siblingOrder"] = -1
                _, compared = self.assert_invalid_page(source)
                self.assertEqual(compared["summary"]["matched"], 0)

    def test_bad_page_preserves_separate_valid_page_evidence(self):
        source = self.source(pages=2)
        source[1][1]["siblingOrder"] = []
        observed, compared = self.assert_invalid_page(source)
        self.assertEqual(observed["observedCardCount"], 2)
        self.assertEqual(compared["summary"]["matched"], 2)
        self.assertTrue(all([capture["page"] for capture in card["observations"]] == [2]
                            for card in observed["cards"]))
        self.assertTrue(all(all(item["page"] == 2 for item in row["evidence"])
                            for row in compared["actions"]))

    def test_mixed_omitted_and_present_orders_keep_existing_fallback(self):
        source = self.source()
        source[1][1]["siblingOrder"] = 0
        source[1][4]["siblingOrder"] = 5
        observed, compared = self.inspect_unchanged(source)
        self.assertEqual(compared["status"], "PASS")
        self.assertEqual([card["siblingOrder"] for card in observed["cards"]], [0, None])
        self.assertEqual([row["sourceIndex"] for row in compared["actions"]], [0, 1])


if __name__ == "__main__":
    unittest.main()
