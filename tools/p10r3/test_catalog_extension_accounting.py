"""Current source accounting preserves historical Pure/Pack and exact test references."""
import pathlib
import tempfile
import unittest
from unittest import mock

import generate_catalog_and_pack_ledgers as gen


class CatalogExtensionAccountingTests(unittest.TestCase):
    def classify(self, name, source=None):
        return gen.classify_pack_support(
            name, {"original"}, {"packed"}, {"alias"},
            {"setter": {"classification": "P10_ONLY_GO_REQUIRED"},
             "intent": {"classification": "REQUIRES_APPINTENT_DESCRIPTOR"},
             "retained": {"classification": "ALREADY_UPSTREAM"}},
            {name: ("actions_std.go", 17)} if source is None else source)

    def test_historical_categories_remain_distinct(self):
        for name, expected in (("original", "UPSTREAM_CORE"),
                               ("packed", "PACK_DECLARATIVE_MODULE"),
                               ("alias", "PACK_DECLARATIVE_MODULE"),
                               ("setter", "P10_ONLY_GO_REQUIRED"),
                               ("intent", "REQUIRES_APPINTENT_DESCRIPTOR"),
                               ("retained", "UPSTREAM_CORE"),
                               ("setAnnounceNotifications", "PACK_DECLARATIVE_MODULE")):
            with self.subTest(name=name):
                self.assertEqual(expected, self.classify(name))

    def test_later_name_has_no_inferred_pack_or_runtime_support(self):
        self.assertEqual("FORK_CATALOG_EXTENSION", self.classify("laterAction"))
        self.assertEqual("FORK_CATALOG_EXTENSION", self.classify("originalAlias"))

    def test_unmapped_or_invalid_current_source_is_rejected(self):
        for source in ({}, {"laterAction": ("", 1)}, {"laterAction": ("file.go", 0)},
                       {"laterAction": ("file.go", True)}, {"laterAction": ("file.go", "1")},
                       {"laterAction": ("file.go",)}):
            with self.subTest(source=source):
                with self.assertRaisesRegex(RuntimeError, "exact current source"):
                    self.classify("laterAction", source)

    def test_index_preserves_word_boundaries_constructs_and_first_three_files(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = pathlib.Path(temporary)
            sources = {
                "a_test.go": "foo foobar _foo foo_ repeat.each repeat.eachX",
                "b_test.go": "éfoo fooé foobar foo_ _foo repeat_each",
                "c_test.go": "foo repeat.each",
                "d_test.go": "foo repeat.each",
                "e_test.go": "foo repeat.each",
                "p10_catalog_execution_test.go": "foo repeat.each absent",
                "ignored.go": "absent",
            }
            for name, text in sources.items():
                (root / name).write_text(text, encoding="utf-8")
            with mock.patch.object(gen, "REPO_ROOT", root):
                found = gen.locate_real_unit_test_refs(["foo", "repeat.each", "absent", "foobar"])
            base = "p10_catalog_execution_test.go::TestP10_VerifyAndRecord505CatalogExecution"
            self.assertEqual(base + "[foo]; a_test.go; c_test.go; d_test.go", found["foo"])
            self.assertEqual(base + "[repeat.each]; a_test.go; c_test.go; d_test.go", found["repeat.each"])
            self.assertEqual(base + "[absent]", found["absent"])
            self.assertEqual(base + "[foobar]; a_test.go; b_test.go", found["foobar"])


if __name__ == "__main__":
    unittest.main()
