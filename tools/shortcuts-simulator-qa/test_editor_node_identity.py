"""AX receipt identities must obey the native collector's integer contract."""
import copy
import unittest

import test_editor_inspector as fixtures
from editor_inspector import inspect


class EditorNodeIdentityTests(unittest.TestCase):
    def result(self, source):
        before = copy.deepcopy(source)
        report = inspect(*source, "qa-unit-v2", "run-1", "source-sha")[1]
        self.assertEqual(source, before)
        return report

    def assert_rejected(self, source, diagnostic):
        report = self.result(source)
        self.assertNotEqual(report["status"], "PASS")
        self.assertIn(diagnostic, report["issues"])
        return report

    def test_invalid_node_identities_cannot_bind_cards(self):
        for value in (True, False, 1.0, 0.0, -1, "1", [], {}):
            with self.subTest(value=value):
                source = fixtures.specimen()
                source[1][1]["nodeIndex"] = value
                report = self.assert_rejected(source, "AX_NODE_INDEX_INVALID_PAGE_1")
                self.assertEqual(report["observedCardCount"], 0)

    def test_invalid_parent_identities_cannot_bind_values(self):
        for value in (True, False, 1.0, 0.0, -1, "1", [], {}):
            with self.subTest(value=value):
                source = fixtures.specimen()
                source[1][2]["parentIndex"] = value
                report = self.assert_rejected(source, "AX_PARENT_INDEX_INVALID_PAGE_1")
                self.assertEqual(report["observedCardCount"], 0)

    def test_consistently_remapped_invalid_graphs_cannot_pass(self):
        for kind in ("negative-pair", "string-graph"):
            with self.subTest(kind=kind):
                source = fixtures.specimen()
                if kind == "negative-pair":
                    source[1][1]["nodeIndex"] = -1
                    source[1][2]["parentIndex"] = -1
                else:
                    for node in source[1]:
                        node["nodeIndex"] = str(node["nodeIndex"])
                        if node.get("parentIndex") is not None:
                            node["parentIndex"] = str(node["parentIndex"])
                self.assert_rejected(source, "AX_NODE_INDEX_INVALID_PAGE_1")

    def test_invalid_page_does_not_supply_or_erase_other_page_observations(self):
        for field in ("nodeIndex", "parentIndex"):
            with self.subTest(field=field):
                source = fixtures.specimen(pages=2)
                node = next(n for n in source[1]
                            if n["sourceScreenIndex"] == 2 and n["nodeIndex"] == (1 if field == "nodeIndex" else 2))
                node[field] = True
                diagnostic = "AX_NODE_INDEX_INVALID_PAGE_2" if field == "nodeIndex" else "AX_PARENT_INDEX_INVALID_PAGE_2"
                report = self.assert_rejected(source, diagnostic)
                self.assertEqual(report["observedCardCount"], 2)
                for action in report["actions"]:
                    self.assertTrue(action["evidence"])
                    self.assertEqual({item["page"] for item in action["evidence"]}, {1})

    def test_zero_sparse_and_omitted_root_parent_remain_valid(self):
        for omit_root_parent in (False, True):
            with self.subTest(omit_root_parent=omit_root_parent):
                source = fixtures.specimen(("שָׁלוֹם 😀", "שָׁלוֹם 😀"), pages=2)
                ids = {0: 10, 1: 0, 2: 20, 3: 30, 4: 40}
                for node in source[1]:
                    node["nodeIndex"] = ids[node["nodeIndex"]]
                    if node.get("parentIndex") is not None:
                        node["parentIndex"] = ids[node["parentIndex"]]
                    elif omit_root_parent:
                        node.pop("parentIndex")
                report = self.result(source)
                self.assertEqual(report["status"], "PASS")
                self.assertEqual(report["issues"], [])
                self.assertEqual(report["observedCardCount"], 2)
                self.assertEqual(len(report["actions"]), 2)
                self.assertNotEqual(report["actions"][0]["nativeUUIDDigest"], report["actions"][1]["nativeUUIDDigest"])

    def test_existing_missing_duplicate_and_orphan_diagnostics_remain(self):
        for kind, diagnostic in (
            ("missing", "DUPLICATE_OR_MISSING_NODE_INDEX_PAGE_1"),
            ("duplicate", "DUPLICATE_OR_MISSING_NODE_INDEX_PAGE_1"),
            ("orphan", "ORPHAN_NODE_PAGE_1"),
        ):
            with self.subTest(kind=kind):
                source = fixtures.specimen()
                if kind == "missing":
                    source[1][1].pop("nodeIndex")
                elif kind == "duplicate":
                    source[1][1]["nodeIndex"] = 0
                else:
                    source[1][2]["parentIndex"] = 999
                report = self.assert_rejected(source, diagnostic)
                self.assertFalse(any(issue.startswith(("AX_NODE_INDEX_INVALID", "AX_PARENT_INDEX_INVALID"))
                                     for issue in report["issues"]))

    def test_nonaction_nodes_do_not_bypass_identity_validation(self):
        for field in ("nodeIndex", "parentIndex"):
            with self.subTest(field=field):
                source = fixtures.specimen()
                node = {"nodeIndex": 99, "parentIndex": 0, "sourceScreenIndex": 1,
                        "elementTypeName": "StaticText", "visible": False}
                node[field] = {}
                source[1].append(node)
                diagnostic = "AX_NODE_INDEX_INVALID_PAGE_1" if field == "nodeIndex" else "AX_PARENT_INDEX_INVALID_PAGE_1"
                self.assert_rejected(source, diagnostic)


if __name__ == "__main__":
    unittest.main()
