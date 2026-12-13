"""Only the source/selector boundary changed by the 37020c43 successor.
The device/configuration values are synthetic; no Native controller is imported.
"""
from pathlib import Path
import copy
import importlib.util
import unittest

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("cell_successor_subject", HERE / "native_ui_cell_a49175c8.py")
cell = importlib.util.module_from_spec(spec)
spec.loader.exec_module(cell)
DEVICE = "00000000-0000-4000-8000-000000000001"  # Original synthetic control; never a destination.
METHOD = "CherriUITests/NativeSourceParameterUITests/testScriptParameterListAndReentryKeepPublishedDraftAndSingleUndo"
CFG = {
    "source": "37020c4315cf2284ba0efb4fd3abc65cd218910f",
    "simulator": DEVICE, "selectedTests": [METHOD], "testCount": 1,
    "testCaseSeconds": 180, "testAggregateSeconds": 600,
    "phaseWholeSeconds": {"test": 1200},
    "phaseForecasts": {"test": {"RAMGiB": 4, "incrementalDiskGiB": 2}},
    "clientRSSBackstopBytes": 2 * 1024**3,
    "phaseEvidence": {"test": "synthetic-ipad-he-dark-01"},
    "uiCell": {"shardID": "synthetic-ipad-he-dark-01", "deviceID": DEVICE,
               "deviceTypeIdentifier": "com.apple.CoreSimulator.SimDeviceType.iPad-Synthetic",
               "deviceFamily": "iPad", "language": "he", "appearance": "dark",
               "selectedTests": [METHOD]},
}


class ChangedBoundaryTests(unittest.TestCase):
    def test_exact_frozen_source_accepts_exact_added_selector(self):
        self.assertEqual(cell.validate_scope(CFG, [METHOD], DEVICE), CFG["uiCell"])

    def test_original_source_is_not_accepted_for_new_candidate(self):
        candidate = copy.deepcopy(CFG)
        candidate["source"] = "2eac59ff74d219ea8521c38f40ecbb01aa278bff"
        with self.assertRaisesRegex(AssertionError, "^FROZEN_QA_SOURCE_37020C43_REQUIRED$"):
            cell.validate_scope(candidate, [METHOD], DEVICE)

    def test_parent_without_new_document_qa_is_not_the_frozen_source(self):
        candidate = copy.deepcopy(CFG)
        candidate["source"] = "f6c44b2dc915fc74700e45024be897fa98391dbf"
        with self.assertRaisesRegex(AssertionError, "^FROZEN_QA_SOURCE_37020C43_REQUIRED$"):
            cell.validate_scope(candidate, [METHOD], DEVICE)

    def test_added_selector_does_not_admit_a_near_match(self):
        candidate = copy.deepcopy(CFG)
        selected = [METHOD + "_unreviewed"]
        candidate["selectedTests"] = selected
        candidate["uiCell"]["selectedTests"] = selected
        with self.assertRaisesRegex(AssertionError, "^ONLY_EXACT_REVIEWED_ORIGINAL_UI_METHODS$"):
            cell.validate_scope(candidate, selected, DEVICE)


if __name__ == "__main__":
    unittest.main(verbosity=2)
