"""OCR pages use the same positive, exact-integer identity as captured AX pages."""

import copy
import unittest

from editor_ocr import OCRError, supplement
import test_editor_ocr as ocr_fixtures


class EditorOCRPageIdentityTests(unittest.TestCase):
    def inputs(self, documents, captures):
        return (*ocr_fixtures.EditorOCRTests().hidden(), documents, captures)

    def assert_rejected(self, inputs, reason):
        before = copy.deepcopy(inputs)
        try:
            with self.assertRaisesRegex(OCRError, "^" + reason + "$"):
                supplement(*inputs)
        finally:
            self.assertEqual(inputs, before)

    def assert_ax_preserved(self, before, after):
        before, after = copy.deepcopy(before), copy.deepcopy(after)
        for document in (before, after):
            for key in ("ocrUsed", "ocrSupplement"):
                document.pop(key, None)
            for collection in ("cards", "actions"):
                for item in document.get(collection, []):
                    item.pop("ocrOnlyObservations", None)
        self.assertEqual(after, before)

    def test_positive_integer_page_keeps_ocr_only_identity(self):
        inputs = self.inputs([ocr_fixtures.observation()], [ocr_fixtures.manifest()])
        before = copy.deepcopy(inputs)
        observed, report = supplement(*inputs)
        self.assertEqual(inputs, before)
        self.assert_ax_preserved(inputs[0], observed)
        self.assert_ax_preserved(inputs[1], report)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertEqual(report["ocrSupplement"]["observationCount"], 1)
        self.assertEqual(report["ocrSupplement"]["promotedAXStatuses"], 0)
        item = report["ocrSupplement"]["observations"][0]
        self.assertEqual((item["status"], item["matchingCard"], item["page"]),
                         ("OCR_ONLY", "p1:n1", 1))
        self.assertIs(type(item["page"]), int)
        self.assertFalse(item["identityProven"])
        self.assertFalse(item["hiddenValueProven"])

    def test_empty_ocr_keeps_ax_and_valid_manifest_behavior(self):
        for captures in ([], [ocr_fixtures.manifest()]):
            with self.subTest(captures=captures):
                inputs = self.inputs([], captures)
                before = copy.deepcopy(inputs)
                observed, report = supplement(*inputs)
                self.assertEqual(inputs, before)
                for original, result in zip(inputs[:2], (observed, report)):
                    self.assert_ax_preserved(original, result)
                    self.assertFalse(result["ocrUsed"])
                    self.assertEqual(result["ocrSupplement"]["observations"], [])
                    self.assertEqual(result["ocrSupplement"]["observationCount"], 0)
                    self.assertEqual(result["ocrSupplement"]["promotedAXStatuses"], 0)

    def test_boolean_and_float_documents_cannot_alias_integer_page(self):
        for page in (True, 1.0):
            with self.subTest(page=page, kind=type(page).__name__):
                self.assert_rejected(self.inputs([ocr_fixtures.observation(page=page)],
                                                 [ocr_fixtures.manifest()]),
                                     "OCR_PAGE_INDEX_INVALID")

    def test_boolean_and_float_manifests_cannot_alias_integer_page(self):
        for page in (True, 1.0):
            with self.subTest(page=page, kind=type(page).__name__):
                self.assert_rejected(self.inputs([ocr_fixtures.observation()],
                                                 [ocr_fixtures.manifest(page=page)]),
                                     "SCREENSHOT_PAGE_INDEX_INVALID")

    def test_invalid_paired_pages_are_rejected_before_indexing(self):
        for page in (0, -1, "1", None, False, [], {}):
            with self.subTest(page=page, kind=type(page).__name__):
                self.assert_rejected(self.inputs([ocr_fixtures.observation(page=page)],
                                                 [ocr_fixtures.manifest(page=page)]),
                                     "SCREENSHOT_PAGE_INDEX_INVALID")
        document, capture = ocr_fixtures.observation(), ocr_fixtures.manifest()
        del document["pageIndex"]
        del capture["pageIndex"]
        with self.subTest(page="missing"):
            self.assert_rejected(self.inputs([document], [capture]),
                                 "SCREENSHOT_PAGE_INDEX_INVALID")

    def test_unhashable_documents_raise_typed_page_error(self):
        for page in ([], {}):
            with self.subTest(page=page, kind=type(page).__name__):
                self.assert_rejected(self.inputs([ocr_fixtures.observation(page=page)],
                                                 [ocr_fixtures.manifest()]),
                                     "OCR_PAGE_INDEX_INVALID")

    def test_unused_invalid_manifest_is_still_rejected(self):
        for page in (0, True, []):
            with self.subTest(page=page, kind=type(page).__name__):
                self.assert_rejected(self.inputs([], [ocr_fixtures.manifest(page=page)]),
                                     "SCREENSHOT_PAGE_INDEX_INVALID")


if __name__ == "__main__":
    unittest.main()
