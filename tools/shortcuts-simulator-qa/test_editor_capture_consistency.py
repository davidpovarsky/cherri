import copy
import json
from pathlib import Path
import plistlib
import subprocess
import sys
import tempfile
import unittest

from editor_inspector import inspect
from prepare_public_artifacts import scan_public_privacy
from test_editor_inspector import specimen


class EditorCaptureConsistencyTests(unittest.TestCase):
    def inspect(self, source):
        return inspect(*source, "qa-unit-v2", "run-1", "source-sha")

    def test_reordered_overlap_does_not_disappear_during_deduplication(self):
        source = specimen(("first", "second"), pages=2)
        for node in source[1]:
            if node["sourceScreenIndex"] == 2 and node.get("parentIndex") is not None:
                node["frame"]["y"] += 100 if node["nodeIndex"] <= 2 else -100
        observed, report = self.inspect(source)
        self.assertEqual(observed["observedCardCount"], 2)
        self.assertIn("AX_CARD_ORDER_CHANGED_BETWEEN_PAGES", report["issues"])
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertTrue(all(row["status"] == "AMBIGUOUS" for row in report["actions"]))
        self.assertTrue(all(parameter["status"] != "MATCH" for row in report["actions"]
                            for parameter in row["visibleParameters"]))

    def test_changed_complete_value_cannot_match_an_earlier_capture(self):
        source = specimen(("expected",), pages=3)
        source[1][5]["value"] = "changed during capture"
        observed, report = self.inspect(source)
        self.assertIn("AX_CARD_CONTENT_CHANGED_BETWEEN_PAGES", report["issues"])
        self.assertEqual(report["actions"][0]["status"], "AMBIGUOUS")
        captures = observed["cards"][0]["observations"]
        self.assertEqual(len(captures), 3)
        self.assertEqual([capture["texts"] for capture in captures],
                         [["expected"], ["changed during capture"], ["expected"]])

    def test_same_text_set_does_not_hide_swapped_control_values(self):
        source = specimen(("first",), pages=2)
        for page in (1, 2):
            source[1].append({
                "nodeIndex": 3, "parentIndex": 1, "sourceScreenIndex": page,
                "elementTypeName": "TextField", "visible": True, "value": "second",
                "frame": {"x": 20, "y": 110, "width": 350, "height": 20},
            })
        source[1][5]["value"] = "second"
        source[1][-1]["value"] = "first"
        _, report = self.inspect(source)
        self.assertIn("AX_CARD_CONTENT_CHANGED_BETWEEN_PAGES", report["issues"])
        self.assertNotEqual(report["status"], "PASS")

    def test_unchanged_controls_survive_scroll_and_transient_node_indices(self):
        source = specimen(("שָׁלוֹם 😀", "same"), pages=3)
        for node in source[1]:
            if node["sourceScreenIndex"] != 2:
                continue
            node["nodeIndex"] += 100
            if node.get("parentIndex") is not None:
                node["parentIndex"] += 100
                node["frame"]["y"] += 10
        observed, report = self.inspect(source)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(len(observed["cards"]), 2)
        self.assertTrue(all(len(card["observations"]) == 3 for card in observed["cards"]))

    def test_partial_observation_does_not_invent_a_content_conflict(self):
        source = specimen(("first",), pages=2)
        source[1][1]["frame"]["y"] = -10
        source[1][2]["visible"] = False
        observed, report = self.inspect(source)
        self.assertEqual(report["status"], "PASS")
        self.assertFalse(observed["cards"][0]["observations"][0]["fullyVisible"])
        self.assertTrue(observed["cards"][0]["observations"][1]["fullyVisible"])

    def test_partial_expected_value_cannot_mask_complete_changed_value(self):
        source = specimen(("expected",), pages=2)
        source[1][1]["frame"]["y"] = -10
        source[1][5]["value"] = "changed during capture"
        observed, report = self.inspect(source)
        self.assertIn("expected", observed["cards"][0]["texts"])
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertEqual(report["actions"][0]["visibleParameters"][0]["status"], "HIDDEN")
        self.assertEqual(report["actions"][0]["visibleParameters"][0]["evidence"], [])

    def test_parameter_evidence_identifies_complete_observation(self):
        source = specimen(("expected",), pages=2)
        source[1][1]["frame"]["y"] = -10
        _, report = self.inspect(source)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(report["actions"][0]["visibleParameters"][0]["evidence"],
                         [{"kind": "AX", "page": 2, "nodeId": "p2:n1"}])

    def test_hierarchy_retains_actual_nested_controls_and_source_page(self):
        source = specimen(("only",))
        source[1][2]["elementTypeName"] = "Other"
        source[1].append({
            "nodeIndex": 3, "parentIndex": 2, "sourceScreenIndex": 1,
            "elementTypeName": "TextField", "visible": True, "enabled": False,
            "value": "nested", "identifier": "must-not-copy-raw-identifier",
            "frame": {"x": 25, "y": 95, "width": 300, "height": 20},
        })
        observed, _ = self.inspect(source)
        capture = observed["cards"][0]["observations"][0]
        tree = capture["axTree"]
        self.assertEqual(tree["rootNodeId"], "p1:n1")
        indexed = {node["nodeId"]: node for node in tree["nodes"]}
        self.assertEqual(indexed["p1:n1"]["childNodeIds"], ["p1:n2"])
        self.assertEqual(indexed["p1:n2"]["childNodeIds"], ["p1:n3"])
        self.assertEqual(indexed["p1:n3"]["parentNodeId"], "p1:n2")
        self.assertEqual(indexed["p1:n3"]["value"], "nested")
        self.assertFalse(indexed["p1:n3"]["enabled"])
        self.assertNotIn("must-not-copy-raw-identifier", json.dumps(tree))

    def test_expected_values_never_fill_missing_observed_controls(self):
        source = specimen(("expected-only-in-native-plist",))
        source[1][2].pop("value")
        observed, report = self.inspect(source)
        self.assertNotIn("expected-only-in-native-plist", json.dumps(observed["cards"]))
        self.assertNotEqual(report["status"], "PASS")

    def test_inspection_keeps_original_inputs_unchanged(self):
        source = specimen(("same", "same"), pages=3)
        original = copy.deepcopy(source)
        observed, report = self.inspect(source)
        self.assertEqual(source, original)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(len(observed["cards"]), 2)
        self.assertNotEqual(observed["cards"][0]["nodeId"], observed["cards"][1]["nodeId"])
        json.dumps((observed, report), allow_nan=False)

    def test_cli_preserves_hierarchy_and_returns_nonzero_for_changed_capture(self):
        source = specimen(("שָׁלוֹם 😀",), pages=2)
        source[1][5]["value"] = "changed"
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            (root / "native.plist").write_bytes(plistlib.dumps(source[0]))
            (root / "tree.json").write_text(json.dumps(source[1]), encoding="utf-8")
            (root / "coverage.json").write_text(json.dumps(source[2]), encoding="utf-8")
            result = subprocess.run([
                sys.executable, str(Path(__file__).with_name("editor_inspector.py")),
                "--plist", str(root / "native.plist"), "--tree", str(root / "tree.json"),
                "--coverage", str(root / "coverage.json"), "--fixture", "qa-unit-v2",
                "--run-id", "run-1", "--source-sha", "source-sha", "--out-dir", str(root / "editor"),
            ], capture_output=True, text=True, check=False)
            self.assertEqual(result.returncode, 2, result.stderr)
            self.assertEqual(json.loads(result.stdout)["status"], "NEEDS_REVIEW")
            document = json.loads((root / "editor/editor-actions.json").read_text(encoding="utf-8"))
            self.assertEqual(document["schemaVersion"], "1.6")
            self.assertEqual(document["cards"][0]["observations"][0]["axTree"]["nodes"][1]["value"],
                             "שָׁלוֹם 😀")
            self.assertEqual(scan_public_privacy(root), {"passed": True, "violations": []})

    def test_existing_publication_gate_scans_new_nested_observations(self):
        source = specimen(("synthetic",))
        source[1][2]["value"] = "CHERRI_PRIVATE_CANARY"
        observed, _ = self.inspect(source)
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            (root / "editor").mkdir()
            (root / "editor/editor-actions.json").write_text(json.dumps(observed), encoding="utf-8")
            failures = scan_public_privacy(root)
            self.assertEqual(failures, {"passed": False, "violations": [
                {"path": "editor/editor-actions.json", "reason": "SECRET_OR_PRIVATE_CANARY"}]})


if __name__ == "__main__":
    unittest.main()
