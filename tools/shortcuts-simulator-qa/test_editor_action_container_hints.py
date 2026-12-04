import json
from pathlib import Path
import unittest

from editor_inspector import extract_cards, inspect
from test_editor_inspector import specimen


MISSING = object()
MALFORMED_TRUE_VALUES = ("false", "true", "0", 1, 1.0, -1, [True], {"hint": True})


class EditorActionContainerHintTests(unittest.TestCase):
    """Synthetic hint mutations; the saved AX fixture is replayed, not captured."""

    def source(self, shape="other", hint=MISSING, current=True):
        source = specimen(("first", "second") if shape == "wrapper" else ("only action",))
        document, nodes, coverage = source
        if current:
            coverage.update(
                schemaVersion="1.5", axTreePersisted=True,
                captureStatus="EDITOR_CAPTURE_COMPLETE", totalPagesCaptured=1,
                maxEditorPages=12,
                bottomReachedEvidence="SINGLE_PAGE_NO_SCROLL_CONTAINER")
        if shape == "other":
            target = nodes[1]
            target["elementTypeName"] = "Other"
        elif shape == "parameter":
            target = nodes[1]
            target["parentIndex"] = 100
            target.pop("nativeActionIdentifier")
            target.pop("nativeUUIDDigests")
            nodes.append({
                "nodeIndex": 100, "parentIndex": 0, "sourceScreenIndex": 1,
                "elementTypeName": "Table", "visible": True,
                "frame": {"x": 10, "y": 50, "width": 380, "height": 90}})
        elif shape == "wrapper":
            target = {
                "nodeIndex": 100, "parentIndex": 0, "sourceScreenIndex": 1,
                "elementTypeName": "Cell", "visible": True,
                "frame": {"x": 0, "y": 30, "width": 400, "height": 240}}
            for node in nodes:
                if node["nodeIndex"] in (1, 3):
                    node["parentIndex"] = 100
            nodes.append(target)
        else:
            raise AssertionError(shape)
        if hint is not MISSING:
            target["actionContainerHint"] = hint
        return source

    def result(self, source):
        original = json.dumps(source, ensure_ascii=False, sort_keys=True)
        result = inspect(*source, "qa-unit-v2", "run-1", "synthetic-source-sha")
        self.assertEqual(json.dumps(source, ensure_ascii=False, sort_keys=True), original)
        return result

    def assert_no_card(self, source):
        hierarchy, report = self.result(source)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertEqual(report["observedCardCount"], 0)
        self.assertIn("ACTION_COUNT_MISMATCH", report["issues"])
        self.assertEqual(hierarchy["cards"], [])
        self.assertEqual(report["summary"]["matched"], 0)
        self.assertEqual(report["actions"][0]["status"], "NOT_FOUND")
        self.assertEqual(report["actions"][0]["evidence"], [])
        self.assertEqual(report["actions"][0]["visibleParameters"], [])

    def assert_two_real_cards(self, source):
        hierarchy, report = self.result(source)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(report["issues"], [])
        self.assertEqual(report["observedCardCount"], 2)
        self.assertEqual([card["nodeId"] for card in hierarchy["cards"]], ["p1:n1", "p1:n3"])
        self.assertEqual([row["status"] for row in report["actions"]], ["MATCH", "MATCH"])
        self.assertNotEqual(report["actions"][0]["nativeUUIDDigest"],
                            report["actions"][1]["nativeUUIDDigest"])
        self.assertEqual([
            card["observations"][0]["valueControls"] for card in hierarchy["cards"]], [
                [{"nodeId": "p1:n2", "role": "TextView", "value": "first"}],
                [{"nodeId": "p1:n4", "role": "TextView", "value": "second"}]])

    def test_string_hints_do_not_promote_other_nodes(self):
        for value in ("false", "true", "0"):
            with self.subTest(value=value):
                self.assert_no_card(self.source(hint=value))

    def test_numeric_and_container_hints_do_not_promote_other_nodes(self):
        for value in (1, 1.0, -1, [True], {"hint": True}):
            with self.subTest(type=type(value).__name__, value=value):
                self.assert_no_card(self.source(hint=value))

    def test_malformed_hints_do_not_promote_parameter_cells(self):
        for value in MALFORMED_TRUE_VALUES:
            with self.subTest(type=type(value).__name__, value=value):
                self.assert_no_card(self.source("parameter", value))

    def test_malformed_wrapper_hints_keep_real_children(self):
        for value in MALFORMED_TRUE_VALUES:
            with self.subTest(type=type(value).__name__, value=value):
                self.assert_two_real_cards(self.source("wrapper", value))

    def test_false_and_missing_hints_remain_unproven(self):
        for value in (MISSING, False, None, 0, 0.0, "", [], {}):
            for shape in ("other", "parameter", "wrapper"):
                with self.subTest(shape=shape, type=type(value).__name__):
                    source = self.source(shape, value)
                    if shape == "wrapper":
                        self.assert_two_real_cards(source)
                    else:
                        self.assert_no_card(source)

    def test_true_hint_preserves_exact_action_and_value_evidence(self):
        hierarchy, report = self.result(self.source(hint=True))
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(report["issues"], [])
        self.assertEqual(report["actions"][0]["status"], "MATCH")
        self.assertEqual(hierarchy["cards"][0]["nodeId"], "p1:n1")
        self.assertEqual(hierarchy["cards"][0]["containerRole"], "Other")
        self.assertEqual(report["actions"][0]["visibleParameters"][0]["valueEvidence"], [
            {"kind": "AX", "page": 1, "nodeId": "p1:n2", "role": "TextView", "field": "value"}])

    def test_true_parameter_hint_does_not_invent_native_identity(self):
        hierarchy, report = self.result(self.source("parameter", True))
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertEqual(report["observedCardCount"], 1)
        self.assertEqual(hierarchy["cards"][0]["nodeId"], "p1:n1")
        self.assertEqual(hierarchy["cards"][0]["nativeIdentifiers"], [])
        self.assertEqual(hierarchy["cards"][0]["nativeUUIDDigests"], [])
        self.assertEqual(report["actions"][0]["status"], "AX_UNEXPOSED")
        self.assertEqual(report["actions"][0]["visibleParameters"][0]["status"], "AX_UNEXPOSED")

    def test_true_outer_hint_preserves_existing_wrapper_policy(self):
        hierarchy, report = self.result(self.source("wrapper", True))
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertEqual(report["observedCardCount"], 1)
        self.assertEqual([card["nodeId"] for card in hierarchy["cards"]], ["p1:n100"])
        self.assertEqual([row["status"] for row in report["actions"]], ["AX_UNEXPOSED", "NOT_FOUND"])
        self.assertEqual(report["summary"]["matched"], 0)
        capture = hierarchy["cards"][0]["observations"][0]
        self.assertEqual({node["nodeId"] for node in capture["axTree"]["nodes"]},
                         {"p1:n100", "p1:n1", "p1:n2", "p1:n3", "p1:n4"})
        self.assertEqual({control["value"] for control in capture["valueControls"]}, {"first", "second"})

    def test_nested_card_native_identity_remains_independent_of_hint(self):
        original_card = specimen(("only action",))[1][1]
        for key in ("nativeActionIdentifier", "nativeUUIDDigests"):
            for hint in (MISSING, False, "false", 1):
                with self.subTest(key=key, hint=repr(hint)):
                    source = self.source("parameter", hint)
                    source[1][1][key] = original_card[key]
                    hierarchy, report = self.result(source)
                    self.assertEqual(report["status"], "PASS")
                    self.assertEqual(report["actions"][0]["status"], "MATCH")
                    self.assertEqual(hierarchy["cards"][0]["nodeId"], "p1:n1")

    def test_true_hint_does_not_override_visibility_or_geometry(self):
        for key in ("visible", "geometryValid"):
            with self.subTest(key=key):
                source = self.source(hint=True)
                source[1][1][key] = False
                self.assert_no_card(source)

    def test_true_hint_does_not_override_editor_coverage(self):
        for key in ("editorOpened", "editorIdentityVerified"):
            with self.subTest(key=key):
                source = self.source(hint=True)
                source[2][key] = False
                hierarchy, report = self.result(source)
                self.assertEqual(report["status"], "NEEDS_REVIEW")
                self.assertIn("EDITOR_IDENTITY_NOT_VERIFIED", report["issues"])
                self.assertEqual(report["actions"][0]["status"], "MATCH")
                self.assertEqual(hierarchy["cards"][0]["nodeId"], "p1:n1")

    def test_legacy_true_false_and_missing_hint_policy_is_preserved(self):
        for hint in (MISSING, False):
            self.assert_no_card(self.source(hint=hint, current=False))
        hierarchy, report = self.result(self.source(hint=True, current=False))
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(report["actions"][0]["status"], "MATCH")
        self.assertEqual(hierarchy["cards"][0]["nodeId"], "p1:n1")

    def test_equal_adjacent_hinted_actions_remain_distinct(self):
        source = specimen(("same", "same"))
        for node in source[1]:
            if node["elementTypeName"] == "Cell":
                node["actionContainerHint"] = True
        hierarchy, report = self.result(source)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual([card["nodeId"] for card in hierarchy["cards"]], ["p1:n1", "p1:n3"])
        self.assertEqual([row["status"] for row in report["actions"]], ["MATCH", "MATCH"])
        self.assertNotEqual(report["actions"][0]["nativeUUIDDigest"],
                            report["actions"][1]["nativeUUIDDigest"])

    def test_original_canvas_groups_do_not_require_a_true_hint(self):
        fixture = json.loads((Path(__file__).with_name("testdata") /
                              "legacy-ax-groups-44238251950.json").read_text(encoding="utf-8"))
        expected = ["p1:n33", "p1:n65", "p1:n97", "p2:n197", "p2:n219", "p2:n233", "p2:n301",
                    "p3:n115", "p3:n129", "p3:n197"]
        for hint in (MISSING, False, "false", 1):
            with self.subTest(hint=repr(hint)):
                nodes = json.loads(json.dumps(fixture["nodes"]))
                for node in nodes:
                    identity = f"p{node['sourceScreenIndex']}:n{node['nodeIndex']}"
                    if identity in expected and hint is not MISSING:
                        node["actionContainerHint"] = hint
                original = json.dumps(nodes, sort_keys=True)
                cards, issues = extract_cards(nodes, fixture["coverage"])
                self.assertEqual(json.dumps(nodes, sort_keys=True), original)
                self.assertEqual([card["nodeId"] for card in cards], expected)
                self.assertTrue(all(card["containerEvidence"] == "AX_CANVAS_GROUP" for card in cards))
                self.assertTrue(all(not card["nativeUUIDDigests"] and not card["nativeIdentifiers"] for card in cards))
                self.assertIn("PAGE_OVERLAP_WITHOUT_STABLE_IDENTITY", issues)


if __name__ == "__main__":
    unittest.main()
