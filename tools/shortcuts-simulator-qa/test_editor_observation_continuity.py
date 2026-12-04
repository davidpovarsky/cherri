import copy
import json
import unittest

from editor_inspector import digest, inspect
from test_editor_inspector import specimen


def aliased_specimen(values=("שָׁלוֹם 😀", "שָׁלוֹם 😀"), pages=3):
    source = specimen(values, pages=pages)
    for node in source[1]:
        if not node.get("nativeUUIDDigests"):
            continue
        index = (node["nodeIndex"] - 1) // 2
        uuid = source[0]["WFWorkflowActions"][index]["WFWorkflowActionParameters"]["UUID"]
        # These are the original collector's separate projections of one
        # observed identifier, including a changing non-UUID suffix.
        node["identifierDigest"] = digest(f"workflow-action-{uuid}-screen-{node['sourceScreenIndex']}")
        node["actionContainerHint"] = True
        node.pop("nativeActionIdentifier", None)
    return source


class EditorObservationContinuityTests(unittest.TestCase):
    def result(self, source):
        return inspect(*source, "qa-unit-v2", "run-1", "source-sha")

    def test_observed_uuid_continues_transient_identifiers_without_collapsing_equal_actions(self):
        source = aliased_specimen()
        original = copy.deepcopy(source)
        observed, report = self.result(source)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(observed["observedCardCount"], 2)
        self.assertEqual([len(card["observations"]) for card in observed["cards"]], [3, 3])
        self.assertNotEqual(observed["cards"][0]["nativeUUIDDigests"], observed["cards"][1]["nativeUUIDDigests"])
        self.assertEqual(source, original)
        json.dumps((observed, report), allow_nan=False)

    def test_every_original_identifier_and_hierarchy_remains_in_its_capture(self):
        source = aliased_specimen(("first",), pages=3)
        observed, _ = self.result(source)
        self.assertEqual(len(observed["cards"]), 1)
        captures = observed["cards"][0]["observations"]
        expected = [node for node in source[1] if node.get("nativeUUIDDigests")]
        self.assertEqual(len(captures), 3)
        for capture, node in zip(captures, expected):
            self.assertEqual(capture["stableIdentifierDigest"], node["identifierDigest"])
            self.assertEqual(capture["page"], node["sourceScreenIndex"])
            self.assertEqual(capture["axTree"]["rootNodeId"], capture["nodeId"])
            self.assertEqual(capture["axTree"]["nodes"][1]["value"], "first")

    def test_returning_to_an_earlier_identifier_keeps_one_occurrence(self):
        source = aliased_specimen(("only",), pages=4)
        cards = [node for node in source[1] if node.get("nativeUUIDDigests")]
        cards[2]["identifierDigest"] = cards[0]["identifierDigest"]
        cards[3]["identifierDigest"] = cards[1]["identifierDigest"]
        observed, report = self.result(source)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(len(observed["cards"]), 1)
        self.assertEqual(len(observed["cards"][0]["observations"]), 4)

    def test_missing_ax_identifier_still_prevents_cross_page_identity(self):
        for missing_pages in ((1, 2, 3), (2,)):
            with self.subTest(missing_pages=missing_pages):
                source = aliased_specimen(("only",), pages=3)
                for node in source[1]:
                    if node["sourceScreenIndex"] in missing_pages:
                        node.pop("identifierDigest", None)
                observed, report = self.result(source)
                self.assertNotEqual(report["status"], "PASS")
                self.assertIn("PAGE_OVERLAP_WITHOUT_STABLE_IDENTITY", report["issues"])
                self.assertEqual(sum(len(c["observations"]) for c in observed["cards"]), 3)

    def test_missing_or_multiple_observed_uuids_cannot_use_alias_continuity(self):
        for ambiguous in (False, True):
            with self.subTest(ambiguous=ambiguous):
                source = aliased_specimen(("same",), pages=2)
                for node in source[1]:
                    if node.get("nativeUUIDDigests"):
                        if ambiguous:
                            node["nativeUUIDDigests"].append(digest("another-observed-uuid"))
                        else:
                            node.pop("nativeUUIDDigests")
                observed, report = self.result(source)
                self.assertEqual(len(observed["cards"]), 2)
                self.assertNotEqual(report["status"], "PASS")

    def test_two_occurrences_of_one_uuid_on_a_page_are_retained(self):
        source = aliased_specimen(("same", "same"), pages=2)
        second_page = [n for n in source[1] if n["sourceScreenIndex"] == 2 and n.get("nativeUUIDDigests")]
        second_page[1]["nativeUUIDDigests"] = list(second_page[0]["nativeUUIDDigests"])
        observed, report = self.result(source)
        self.assertEqual(len(observed["cards"]), 4)
        self.assertNotEqual(report["status"], "PASS")
        self.assertEqual(sum(len(c["observations"]) for c in observed["cards"]), 4)

    def test_alias_cannot_hide_reordered_page(self):
        source = aliased_specimen(("first", "second"), pages=2)
        for node in source[1]:
            if node["sourceScreenIndex"] == 2 and node.get("parentIndex") is not None:
                node["frame"]["y"] += 100 if node["nodeIndex"] <= 2 else -100
        observed, report = self.result(source)
        self.assertEqual(len(observed["cards"]), 2)
        self.assertIn("AX_CARD_ORDER_CHANGED_BETWEEN_PAGES", report["issues"])
        self.assertTrue(all(row["status"] == "AMBIGUOUS" for row in report["actions"]))

    def test_alias_cannot_hide_changed_complete_value(self):
        source = aliased_specimen(("expected",), pages=3)
        source[1][5]["value"] = "changed"
        observed, report = self.result(source)
        self.assertEqual(len(observed["cards"]), 1)
        self.assertIn("AX_CARD_CONTENT_CHANGED_BETWEEN_PAGES", report["issues"])
        self.assertEqual(report["actions"][0]["status"], "AMBIGUOUS")
        self.assertEqual([c["texts"] for c in observed["cards"][0]["observations"]],
                         [["expected"], ["changed"], ["expected"]])

    def test_an_identifier_alias_reused_for_another_uuid_is_not_a_match(self):
        source = aliased_specimen(("first", "second"), pages=3)
        cards = [n for n in source[1] if n.get("nativeUUIDDigests")]
        # The third page reuses an alias first observed on the second page,
        # rather than the top-level identifier from the first capture.
        cards[4]["identifierDigest"] = cards[3]["identifierDigest"]
        observed, report = self.result(source)
        self.assertIn("REUSED_AX_IDENTIFIER_WITH_DIFFERENT_IDENTITY", report["issues"])
        self.assertNotEqual(report["status"], "PASS")
        self.assertEqual(sum(len(c["observations"]) for c in observed["cards"]), 6)

    def test_two_old_aliases_on_one_page_cannot_collapse_duplicate_cards(self):
        source = aliased_specimen(("only",), pages=3)
        cards = [n for n in source[1] if n.get("nativeUUIDDigests")]
        cards[2]["identifierDigest"] = cards[0]["identifierDigest"]
        duplicate = copy.deepcopy(cards[2])
        duplicate.update(nodeIndex=3, identifierDigest=cards[1]["identifierDigest"])
        duplicate["frame"]["y"] += 100
        value = copy.deepcopy(source[1][-1])
        value.update(nodeIndex=4, parentIndex=3)
        value["frame"]["y"] += 100
        source[1].extend([duplicate, value])
        observed, report = self.result(source)
        self.assertEqual(len(observed["cards"]), 2)
        self.assertNotEqual(report["status"], "PASS")
        self.assertEqual(sum(len(c["observations"]) for c in observed["cards"]), 4)

    def test_conflicting_native_kind_is_not_bridged_by_uuid_alias(self):
        source = aliased_specimen(("only",), pages=2)
        source[1][1]["nativeActionIdentifier"] = "is.workflow.actions.gettext"
        source[1][4]["nativeActionIdentifier"] = "is.workflow.actions.number"
        observed, report = self.result(source)
        self.assertEqual(len(observed["cards"]), 2)
        self.assertNotEqual(report["status"], "PASS")

    def test_expected_plist_cannot_change_the_observed_alias_join(self):
        source = aliased_specimen(("first", "second"), pages=3)
        original = copy.deepcopy(source)
        observed, report = self.result(source)
        self.assertEqual(report["status"], "PASS")
        source[0]["WFWorkflowActions"].reverse()
        reversed_observed, reversed_report = self.result(source)
        self.assertEqual(observed["cards"], reversed_observed["cards"])
        self.assertNotEqual(reversed_report["status"], "PASS")
        self.assertEqual(source[1:], original[1:])


if __name__ == "__main__":
    unittest.main()
