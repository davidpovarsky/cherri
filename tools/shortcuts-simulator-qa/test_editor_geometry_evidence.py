import copy
import json
from pathlib import Path
import plistlib
import subprocess
import sys
import tempfile
import unittest

from editor_inspector import inspect
from test_editor_capture_coverage import current_capture
from test_editor_inspector import specimen


FIXTURE = Path(__file__).with_name("testdata") / "legacy-ax-groups-44238251950.json"


class EditorGeometryEvidenceTests(unittest.TestCase):
    def inspect_unchanged(self, source):
        before = copy.deepcopy(source)
        result = inspect(*source, "qa-unit-v2", "run-1", "synthetic-source")
        self.assertEqual(source, before)
        return result

    def assert_unverified(self, source):
        observed, report = self.inspect_unchanged(source)
        self.assertEqual(observed["status"], "NEEDS_REVIEW")
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertLess(report["summary"]["matched"], len(source[0]["WFWorkflowActions"]))
        return observed, report

    def test_valid_integer_and_fractional_current_frames_remain_verified(self):
        for fractional in (False, True):
            with self.subTest(fractional=fractional):
                source = current_capture(pages=2)
                if fractional:
                    for bounds in [source[2]["scrollContainerFrame"]] + [n["frame"] for n in source[1]]:
                        bounds["x"] += 0.25
                        bounds["y"] += 0.5
                        bounds["width"] = float(bounds["width"])
                        bounds["height"] = float(bounds["height"])
                observed, report = self.inspect_unchanged(source)
                self.assertEqual(report["status"], "PASS")
                self.assertEqual(observed["observedCardCount"], 2)
                self.assertTrue(all(len(card["observations"]) == 2 for card in observed["cards"]))
                self.assertEqual(report["schemaVersion"], "1.6")

    def test_original_unversioned_valid_geometry_remains_verified(self):
        source = specimen(("same", "same"), pages=3)
        self.assertNotIn("schemaVersion", source[2])
        observed, report = self.inspect_unchanged(source)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(len(observed["cards"]), 2)
        self.assertTrue(all(len(card["observations"]) == 3 for card in observed["cards"]))

    def test_missing_canvas_coordinates_cannot_invent_an_origin(self):
        for key in ("x", "y"):
            with self.subTest(key=key):
                source = current_capture(pages=1)
                del source[2]["scrollContainerFrame"][key]
                _, report = self.assert_unverified(source)
                self.assertIn("AX_CANVAS_NOT_IDENTIFIED", report["issues"])

    def test_missing_scroll_ancestor_coordinates_cannot_establish_a_canvas(self):
        for key in ("x", "y"):
            with self.subTest(key=key):
                source = current_capture(pages=1)
                del source[1][0]["frame"][key]
                _, report = self.assert_unverified(source)
                self.assertIn("ACTION_COUNT_MISMATCH", report["issues"])

    def test_missing_card_fields_are_rejected_without_sorting_errors(self):
        for key in ("x", "y", "width", "height"):
            with self.subTest(key=key):
                source = current_capture(pages=1)
                for node in source[1]:
                    if node["elementTypeName"] == "Cell":
                        del node["frame"][key]
                _, report = self.assert_unverified(source)
                self.assertIn("ACTION_COUNT_MISMATCH", report["issues"])

    def test_missing_value_control_coordinates_do_not_verify_parameters(self):
        for key in ("x", "y"):
            with self.subTest(key=key):
                source = current_capture(pages=1)
                source[0]["WFWorkflowActions"] = source[0]["WFWorkflowActions"][:1]
                source[1][:] = source[1][:3]
                for node in source[1][1:]:
                    node["frame"]["x"] = 0
                    node["frame"]["y"] = 0
                del source[1][2]["frame"][key]
                observed, report = self.assert_unverified(source)
                parameter = report["actions"][0]["visibleParameters"][0]
                self.assertEqual(report["summary"]["matched"], 0)
                self.assertEqual(parameter["status"], "HIDDEN")
                self.assertEqual(parameter["evidence"], [])
                self.assertEqual(parameter["valueEvidence"], [])
                value_node = observed["cards"][0]["observations"][0]["axTree"]["nodes"][1]
                self.assertEqual(value_node["value"], "same")
                self.assertIsNone(value_node["frame"])
                self.assertIs(value_node["geometryValid"], False)
                self.assertNotIn(key, source[1][2]["frame"])

    def test_boolean_canvas_coordinates_are_not_numeric_evidence(self):
        for key in ("x", "y"):
            for value in (False, True):
                with self.subTest(key=key, value=value):
                    source = current_capture(pages=1)
                    source[2]["scrollContainerFrame"][key] = value
                    _, report = self.assert_unverified(source)
                    self.assertIn("AX_CANVAS_NOT_IDENTIFIED", report["issues"])

    def test_boolean_card_coordinate_is_not_numeric_evidence(self):
        for value in (False, True):
            with self.subTest(value=value):
                source = current_capture(pages=1)
                for node in source[1]:
                    if node["elementTypeName"] == "Cell":
                        node["frame"]["x"] = value
                self.assert_unverified(source)

    def test_boolean_value_control_dimensions_cannot_verify_a_parameter(self):
        for key in ("width", "height"):
            with self.subTest(key=key):
                source = current_capture(pages=1)
                for node in source[1]:
                    if node["elementTypeName"] == "TextView":
                        node["frame"][key] = True
                observed, report = self.assert_unverified(source)
                self.assertEqual(len(observed["cards"]), 2)
                self.assertEqual(report["summary"]["matched"], 0)
                for row in report["actions"]:
                    parameter = row["visibleParameters"][0]
                    self.assertEqual(parameter["status"], "HIDDEN")
                    self.assertEqual(parameter["evidence"], [])
                    self.assertEqual(parameter["valueEvidence"], [])
                for card in observed["cards"]:
                    value_node = card["observations"][0]["axTree"]["nodes"][1]
                    self.assertEqual(value_node["value"], "same")
                    self.assertIsNone(value_node["frame"])
                    self.assertIs(value_node["geometryValid"], False)
                for node in source[1]:
                    if node["elementTypeName"] == "TextView":
                        self.assertIs(node["frame"][key], True)

    def test_finite_components_with_overflowing_extents_are_unverified(self):
        for position, dimension in (("x", "width"), ("y", "height")):
            with self.subTest(position=position):
                source = current_capture(pages=1)
                for bounds in [source[2]["scrollContainerFrame"]] + [n["frame"] for n in source[1]]:
                    bounds[position] = 1e308
                    bounds[dimension] = 1e308
                _, report = self.assert_unverified(source)
                self.assertIn("AX_CANVAS_NOT_IDENTIFIED", report["issues"])

    def test_nonobject_frames_and_unrepresentable_json_integers_do_not_crash(self):
        malformed = [None, [], "unknown", True, 17,
                     {"x": 10 ** 400, "y": 90, "width": 350, "height": 30}]
        for bounds in malformed:
            with self.subTest(boundsType=type(bounds).__name__):
                source = current_capture(pages=1)
                for node in source[1]:
                    if node["elementTypeName"] == "TextView":
                        node["frame"] = bounds
                observed, report = self.assert_unverified(source)
                self.assertEqual(observed["observedCardCount"], 2)
                self.assertTrue(all(row["visibleParameters"][0]["valueEvidence"] == []
                                    for row in report["actions"]))

    def test_later_complete_capture_cannot_reuse_a_value_with_invalid_geometry(self):
        source = current_capture(pages=2)
        for node in source[1]:
            if node["sourceScreenIndex"] == 2 and node["elementTypeName"] == "TextView":
                node["frame"]["width"] = True
        observed, report = self.assert_unverified(source)
        self.assertEqual(observed["observedCardCount"], 2)
        self.assertTrue(all(len(card["observations"]) == 2 for card in observed["cards"]))
        self.assertTrue(all(row["visibleParameters"][0]["valueEvidence"] == []
                            for row in report["actions"]))

    def test_original_nonfinite_and_zero_dimension_controls_remain_unverified(self):
        for value in (float("inf"), float("-inf"), float("nan"), 0):
            with self.subTest(value=value):
                source = current_capture(pages=1)
                for node in source[1]:
                    if node["elementTypeName"] == "TextView":
                        node["frame"]["width"] = value
                self.assert_unverified(source)

    def test_extra_geometry_metadata_and_authored_values_remain_unchanged(self):
        source = current_capture(pages=1)
        text = "עברית e\u0301 😀"
        for action in source[0]["WFWorkflowActions"]:
            action["WFWorkflowActionParameters"]["WFTextActionText"] = text
        for node in source[1]:
            node["frame"]["future"] = {"opaque": [False, "מקור"]}
            if node["elementTypeName"] == "TextView":
                node["value"] = text
        observed, report = self.inspect_unchanged(source)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(observed["observedCardCount"], 2)
        for card in observed["cards"]:
            value_node = card["observations"][0]["axTree"]["nodes"][1]
            self.assertEqual(value_node["value"].encode("utf-8"), text.encode("utf-8"))
            self.assertEqual(value_node["frame"]["future"], {"opaque": [False, "מקור"]})

    def test_actual_legacy_fixture_retains_all_observations_without_identity_credit(self):
        fixture = json.loads(FIXTURE.read_text(encoding="utf-8"))
        before = copy.deepcopy(fixture)
        native = {"WFWorkflowActions": [{"WFWorkflowActionIdentifier": "is.workflow.actions.comment",
                   "WFWorkflowActionParameters": {"WFCommentActionText": "ANCHOR_CARD_01_TOP_HEADER"}}]}
        observed, report = inspect(native, fixture["nodes"], fixture["coverage"],
                                   "qa-functional-legacy", fixture["coverage"]["runId"], fixture["compilerSha"])
        self.assertEqual(fixture, before)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertEqual(observed["observedCardCount"], 10)
        self.assertEqual(report["summary"]["matched"], 0)
        self.assertTrue(all(not card["nativeUUIDDigests"] and not card["nativeIdentifiers"]
                            for card in observed["cards"]))

    def test_cli_rejects_boolean_geometry_and_preserves_input_files(self):
        source = current_capture(pages=1)
        source[2]["scrollContainerFrame"]["x"] = False
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            inputs = {"native.plist": plistlib.dumps(source[0]),
                      "tree.json": json.dumps(source[1]).encode("utf-8"),
                      "coverage.json": json.dumps(source[2]).encode("utf-8")}
            for name, content in inputs.items():
                (root / name).write_bytes(content)
            result = subprocess.run([
                sys.executable, str(Path(__file__).with_name("editor_inspector.py")),
                "--plist", str(root / "native.plist"), "--tree", str(root / "tree.json"),
                "--coverage", str(root / "coverage.json"), "--fixture", "qa-unit-v2",
                "--run-id", "run-1", "--source-sha", "synthetic-source", "--out-dir", str(root / "out"),
            ], capture_output=True, text=True, check=False, timeout=10)
            self.assertEqual(result.returncode, 2, result.stderr)
            self.assertEqual(json.loads(result.stdout)["status"], "NEEDS_REVIEW")
            report = json.loads((root / "out/editor-comparison.json").read_text(encoding="utf-8"))
            self.assertIn("AX_CANVAS_NOT_IDENTIFIED", report["issues"])
            self.assertEqual({name: (root / name).read_bytes() for name in inputs}, inputs)


if __name__ == "__main__":
    unittest.main()
