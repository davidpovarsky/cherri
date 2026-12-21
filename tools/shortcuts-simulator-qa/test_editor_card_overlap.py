"""Distinct cards with unresolved same-page overlap are observations, not matches."""

import copy
import unittest

from editor_inspector import inspect
from test_editor_inspector import specimen


class EditorCardOverlapTests(unittest.TestCase):
    def reports(self, source):
        before = copy.deepcopy(source)
        observed, report = inspect(*source, "qa-unit-v2", "run-1", "source-sha")
        self.assertEqual(source, before, "Inspection must retain original native and AX data")
        return observed, report

    def place_second(self, source, *, page=1, y=50):
        for node in source[1]:
            if node["sourceScreenIndex"] == page and node["nodeIndex"] in (3, 4):
                node["frame"]["y"] = y + (40 if node["nodeIndex"] == 4 else 0)

    def assert_ambiguous_pair(self, observed, report, page):
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertIn(f"AX_CARD_OVERLAP_PAGE_{page}", report["issues"])
        self.assertEqual(report["observedCardCount"], report["expectedNativeActionCount"])
        self.assertEqual([row["status"] for row in report["actions"][:2]], ["AMBIGUOUS"] * 2)
        for card, row in zip(observed["cards"][:2], report["actions"][:2]):
            self.assertIn("GEOMETRY_OVERLAP", card["observationConflicts"])
            self.assertIn("GEOMETRY_OVERLAP", row["observationConflicts"])
            self.assertEqual(len(card["nativeUUIDDigests"]), 1)
            self.assertEqual(row["visibleParameters"][0]["status"], "AMBIGUOUS")
        self.assertEqual(len({row["nativeUUIDDigest"] for row in report["actions"][:2]}), 2)

    def test_coincident_cell_hint_and_mixed_cards_remain_distinct_and_ambiguous(self):
        for hinted in [(), (1, 3), (3,)]:
            with self.subTest(hinted=hinted):
                source = specimen()
                self.place_second(source)
                for index in hinted:
                    source[1][index]["elementTypeName"] = "Other"
                    source[1][index]["actionContainerHint"] = True
                observed, report = self.reports(source)
                self.assert_ambiguous_pair(observed, report, 1)
                self.assertEqual(len(observed["cards"]), 2)
                self.assertEqual(report["summary"]["matched"], 0)

    def test_partial_overlap_beyond_the_existing_one_point_tolerance_is_ambiguous(self):
        for y in (100, 138.5):
            with self.subTest(y=y):
                source = specimen()
                self.place_second(source, y=y)
                self.assert_ambiguous_pair(*self.reports(source), 1)

    def test_later_overlap_is_retained_through_clean_following_page(self):
        source = specimen(pages=3)
        self.place_second(source, page=2)
        observed, report = self.reports(source)
        self.assert_ambiguous_pair(observed, report, 2)
        self.assertEqual(report["issues"], ["AX_CARD_OVERLAP_PAGE_2"])
        self.assertTrue(all([capture["page"] for capture in card["observations"]] == [1, 2, 3]
                            for card in observed["cards"]))

    def test_initial_overlap_is_not_erased_by_a_later_complete_capture(self):
        source = specimen(pages=2)
        self.place_second(source, page=1)
        observed, report = self.reports(source)
        self.assert_ambiguous_pair(observed, report, 1)
        self.assertTrue(all(len(card["observations"]) == 2 for card in observed["cards"]))

    def test_uninvolved_card_keeps_its_independent_parameter_match(self):
        source = specimen(("same", "same", "separate"))
        self.place_second(source)
        observed, report = self.reports(source)
        self.assert_ambiguous_pair(observed, report, 1)
        self.assertEqual(report["summary"]["matched"], 1)
        self.assertEqual(report["actions"][2]["status"], "MATCH")
        self.assertEqual(report["actions"][2]["observationConflicts"], [])
        self.assertEqual(report["actions"][2]["visibleParameters"][0]["status"], "MATCH")

    def test_edges_tolerance_disjoint_columns_and_distinct_pages_preserve_valid_cards(self):
        controls = [("adjacent", specimen()), ("repeated_pages", specimen(pages=3))]
        for y in (139, 140):
            source = specimen()
            self.place_second(source, y=y)
            controls.append((f"edge_{y}", source))
        source = specimen()
        for card_index, field_index, x in [(1, 2, 10), (3, 4, 200)]:
            source[1][card_index]["frame"].update(x=x, y=50, width=190)
            source[1][field_index]["frame"].update(x=x + 10, y=90, width=170)
        controls.append(("disjoint_columns", source))
        source = specimen(pages=2)
        source[1][:] = [node for node in source[1]
                       if not (node["sourceScreenIndex"] == 1 and node["nodeIndex"] in (3, 4))
                       and not (node["sourceScreenIndex"] == 2 and node["nodeIndex"] in (1, 2))]
        self.place_second(source, page=2)
        controls.append(("distinct_pages", source))
        for label, source in controls:
            with self.subTest(label=label):
                observed, report = self.reports(source)
                self.assertEqual(report["status"], "PASS")
                self.assertEqual(report["issues"], [])
                self.assertEqual(len(observed["cards"]), 2)
                self.assertEqual(report["summary"]["matched"], 2)
                self.assertTrue(all(not card["observationConflicts"] for card in observed["cards"]))


if __name__ == "__main__":
    unittest.main()
