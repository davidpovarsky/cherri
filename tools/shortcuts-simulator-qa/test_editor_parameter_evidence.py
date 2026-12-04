"""Parameter credit must come from the observed value control, not card text."""

import copy
import unittest

from editor_inspector import inspect
from test_editor_inspector import specimen


class EditorParameterEvidenceTests(unittest.TestCase):
    def reports(self, source):
        return inspect(*source, "qa-unit-v2", "run-1", "source-sha")

    def assert_unverified(self, source):
        observed, report = self.reports(source)
        self.assertNotEqual(report["status"], "PASS")
        self.assertTrue(all(parameter["status"] != "MATCH"
                            for parameter in report["actions"][0]["visibleParameters"]))
        return observed, report

    def extra_control(self, source, value):
        node = copy.deepcopy(source[1][2])
        node.update(nodeIndex=3, value=value)
        node["frame"].update(y=125, height=10)
        source[1].append(node)

    def test_card_title_cannot_verify_a_wrong_parameter_value(self):
        source = specimen(("Text",))
        source[1][1]["label"] = "Text"
        source[1][2]["value"] = "wrong body"
        observed, report = self.assert_unverified(source)
        self.assertIn("Text", observed["cards"][0]["texts"])
        self.assertIn("wrong body", observed["cards"][0]["texts"])
        self.assertTrue(report["actions"][0]["visibleParameters"][0]["observedTextPresent"])

    def test_control_label_cannot_replace_its_different_value(self):
        source = specimen(("requested value",))
        source[1][2].update(label="requested value", value="wrong body")
        self.assert_unverified(source)

    def test_one_value_control_cannot_verify_two_native_parameters(self):
        source = specimen(("requested value",))
        source[0]["WFWorkflowActions"][0]["WFWorkflowActionParameters"]["AnotherParameter"] = "requested value"
        self.assert_unverified(source)

    def test_two_unmapped_controls_cannot_prove_parameter_assignment(self):
        for swap in (False, True):
            with self.subTest(swapped=swap):
                source = specimen(("first",))
                source[0]["WFWorkflowActions"][0]["WFWorkflowActionParameters"]["AnotherParameter"] = "second"
                source[1][2]["value"] = "second" if swap else "first"
                self.extra_control(source, "first" if swap else "second")
                self.assert_unverified(source)

    def test_positive_match_binds_the_actual_value_node(self):
        source = specimen(("שָׁלוֹם 😀",))
        observed, report = self.reports(source)
        self.assertEqual(report["status"], "PASS")
        parameter = report["actions"][0]["visibleParameters"][0]
        self.assertEqual(parameter["value"], "שָׁלוֹם 😀")
        self.assertTrue(parameter["observedValuePresent"])
        self.assertEqual(parameter["binding"], "SINGLE_VISIBLE_VALUE_CONTROL")
        self.assertEqual(parameter["evidence"], [{"kind": "AX", "page": 1, "nodeId": "p1:n1"}])
        self.assertEqual(parameter["valueEvidence"], [{"kind": "AX", "page": 1,
                         "nodeId": "p1:n2", "role": "TextView", "field": "value"}])
        control = observed["cards"][0]["observations"][0]["valueControls"][0]
        self.assertEqual(control, {"nodeId": "p1:n2", "role": "TextView", "value": "שָׁלוֹם 😀"})

    def test_missing_or_redacted_value_never_falls_back_to_label(self):
        for value in (None, "", "[REDACTED_NON_ALLOWLISTED_LEN_15]"):
            with self.subTest(value=value):
                source = specimen(("requested value",))
                source[1][2].update(label="requested value", value=value)
                self.assert_unverified(source)

    def test_non_text_control_is_not_a_proven_text_parameter(self):
        for role in ("StaticText", "Other", "Button", "Switch", "SecureTextField"):
            with self.subTest(role=role):
                source = specimen(("requested value",))
                source[1][2]["elementTypeName"] = role
                self.assert_unverified(source)

    def test_value_geometry_must_be_valid_and_inside_card_and_canvas(self):
        mutations = (
            lambda node: node.update(geometryValid=False),
            lambda node: node["frame"].update(y=200),
            lambda node: node["frame"].update(width=800),
        )
        for mutate in mutations:
            with self.subTest(mutation=mutate.__code__.co_firstlineno):
                source = specimen(("requested value",))
                mutate(source[1][2])
                self.assert_unverified(source)

    def test_repeated_value_controls_remain_ambiguous(self):
        source = specimen(("requested value",))
        self.extra_control(source, "requested value")
        self.assert_unverified(source)

    def test_unreadable_second_control_cannot_disappear_from_binding(self):
        for value in (None, "", "[REDACTED_NON_ALLOWLISTED_LEN_15]"):
            with self.subTest(value=value):
                source = specimen(("requested value",))
                self.extra_control(source, value)
                observed, _ = self.assert_unverified(source)
                self.assertEqual(observed["cards"][0]["observations"][0]["observedValueControlCount"], 2)

    def test_invalid_or_secure_second_control_keeps_assignment_unverified(self):
        for change in ("outside", "invalid", "secure", "missing-frame", "nonfinite", "zero-height"):
            with self.subTest(change=change):
                source = specimen(("requested value",))
                self.extra_control(source, "requested value")
                extra = source[1][-1]
                if change == "outside":
                    extra["frame"]["y"] = 200
                elif change == "invalid":
                    extra["geometryValid"] = False
                elif change == "secure":
                    extra["elementTypeName"] = "SecureTextField"
                elif change == "missing-frame":
                    extra.pop("frame")
                elif change == "nonfinite":
                    extra["frame"]["y"] = float("inf")
                else:
                    extra["frame"]["height"] = 0
                self.assert_unverified(source)

    def test_partial_capture_cannot_supply_a_later_complete_value(self):
        source = specimen(("requested value",), pages=2)
        source[1][1]["frame"].update(y=-10, height=150)
        source[1][-1].update(label="requested value", value="wrong body")
        observed, report = self.assert_unverified(source)
        self.assertEqual(len(observed["cards"][0]["observations"]), 2)
        self.assertEqual(report["actions"][0]["visibleParameters"][0]["evidence"], [])
        self.assertEqual(report["actions"][0]["visibleParameters"][0]["valueEvidence"], [])

    def test_complete_pages_keep_their_own_value_evidence(self):
        source = specimen(("requested value",), pages=3)
        observed, report = self.reports(source)
        self.assertEqual(report["status"], "PASS")
        parameter = report["actions"][0]["visibleParameters"][0]
        self.assertEqual([entry["nodeId"] for entry in parameter["evidence"]],
                         ["p1:n1", "p2:n1", "p3:n1"])
        self.assertEqual([entry["nodeId"] for entry in parameter["valueEvidence"]],
                         ["p1:n2", "p2:n2", "p3:n2"])
        self.assertEqual(len(observed["cards"][0]["observations"]), 3)

    def test_additional_hidden_parameter_prevents_invented_binding(self):
        source = specimen(("requested value",))
        source[0]["WFWorkflowActions"][0]["WFWorkflowActionParameters"]["WFInput"] = {
            "Value": {"OutputUUID": "opaque-reference"}}
        self.assert_unverified(source)

    def test_canonical_unicode_equivalence_cannot_substitute_value(self):
        source = specimen(("é",))
        source[1][2].update(label="é", value="e\u0301")
        self.assert_unverified(source)

    def test_parameterless_identified_action_retains_matching_behavior(self):
        source = specimen(("unused",))
        source[0]["WFWorkflowActions"][0]["WFWorkflowActionParameters"].pop("WFTextActionText")
        source[1].pop()
        self.assertEqual(self.reports(source)[1]["status"], "PASS")


if __name__ == "__main__":
    unittest.main()
