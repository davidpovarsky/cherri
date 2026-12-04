"""Native structure and output wiring need evidence beyond card identity."""

import copy
import unittest

from editor_inspector import inspect
from test_editor_inspector import specimen


class EditorStructuralEvidenceTests(unittest.TestCase):
    def reports(self, source):
        before = copy.deepcopy(source)
        result = inspect(*source, "qa-unit-v2", "run-1", "source-sha")
        self.assertEqual(source, before, "Inspection must preserve native and AX inputs")
        return result

    def assert_unobserved(self, source, expected_keys):
        observed, report = self.reports(source)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertEqual(report["summary"]["matched"], 0)
        self.assertEqual(report["observedCardCount"], len(source[0]["WFWorkflowActions"]))
        for row in report["actions"]:
            self.assertEqual(row["status"], "NEEDS_REVIEW")
            self.assertEqual(row["nativeIdentityEvidence"], "UUID")
            self.assertEqual({field["key"] for field in row["hiddenOrUnobserved"]}, expected_keys)
            self.assertTrue(all(field["status"] == "AX_UNEXPOSED"
                                for field in row["hiddenOrUnobserved"]))
        return observed, report

    def test_native_group_membership_cannot_be_borrowed_from_action_uuid(self):
        source = specimen(("visible text",))
        source[0]["WFWorkflowActions"][0]["WFWorkflowActionParameters"]["GroupingIdentifier"] = (
            "00000000-0000-4000-8000-999999999999")
        self.assert_unobserved(source, {"GroupingIdentifier"})

    def test_control_flow_mode_requires_independent_observation_for_every_value(self):
        for mode in (0, 1, 2, False, True, "2", None):
            with self.subTest(mode=repr(mode)):
                source = specimen(("visible text",))
                source[0]["WFWorkflowActions"][0]["WFWorkflowActionParameters"]["WFControlFlowMode"] = mode
                _, report = self.assert_unobserved(source, {"WFControlFlowMode"})
                self.assertIs(report["actions"][0]["controlFlowMode"], mode)

    def test_output_uuid_is_not_verified_by_the_action_uuid(self):
        source = specimen(("visible text",))
        parameters = source[0]["WFWorkflowActions"][0]["WFWorkflowActionParameters"]
        parameters["OutputUUID"] = parameters["UUID"]
        self.assert_unobserved(source, {"OutputUUID"})

    def test_output_names_do_not_inherit_visible_parameter_evidence(self):
        for key in ("CustomOutputName", "OutputName"):
            for output_name in ("visible text", "unseen output name"):
                with self.subTest(key=key, name=output_name):
                    source = specimen(("visible text",))
                    source[0]["WFWorkflowActions"][0]["WFWorkflowActionParameters"][key] = output_name
                    _, report = self.assert_unobserved(source, {key})
                    parameter = report["actions"][0]["visibleParameters"][0]
                    self.assertTrue(parameter["observedValuePresent"])
                    self.assertEqual(parameter["binding"], "UNPROVEN_PARAMETER_ASSIGNMENT")
                    self.assertNotEqual(parameter["status"], "MATCH")

    def test_empty_structural_and_output_values_are_not_silently_skipped(self):
        for key in ("GroupingIdentifier", "OutputUUID", "CustomOutputName", "OutputName"):
            for value in ("", None):
                with self.subTest(key=key, value=value):
                    source = specimen(("visible text",))
                    source[0]["WFWorkflowActions"][0]["WFWorkflowActionParameters"][key] = value
                    self.assert_unobserved(source, {key})

    def test_if_otherwise_end_cards_do_not_prove_their_native_group_relationship(self):
        source = specimen(("If", "Otherwise", "End If"), pages=2)
        for index, action in enumerate(source[0]["WFWorkflowActions"]):
            action["WFWorkflowActionIdentifier"] = "is.workflow.actions.conditional"
            action["WFWorkflowActionParameters"].pop("WFTextActionText")
            action["WFWorkflowActionParameters"].update(
                GroupingIdentifier="00000000-0000-4000-8000-999999999999", WFControlFlowMode=index)
        for node in source[1]:
            if node.get("nativeActionIdentifier"):
                node["nativeActionIdentifier"] = "is.workflow.actions.conditional"
        observed, report = self.assert_unobserved(source, {"GroupingIdentifier", "WFControlFlowMode"})
        self.assertEqual(len(observed["cards"]), 3)
        self.assertEqual([row["controlFlowMode"] for row in report["actions"]], [0, 1, 2])
        self.assertEqual(len({row["nativeUUIDDigest"] for row in report["actions"]}), 3)
        self.assertTrue(all(len(card["observations"]) == 2 for card in observed["cards"]))

    def test_parameterless_action_with_only_its_uuid_remains_verified(self):
        source = specimen(("Nothing",))
        action = source[0]["WFWorkflowActions"][0]
        action["WFWorkflowActionIdentifier"] = "is.workflow.actions.nothing"
        action["WFWorkflowActionParameters"].pop("WFTextActionText")
        source[1][1]["nativeActionIdentifier"] = "is.workflow.actions.nothing"
        _, report = self.reports(source)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(report["actions"][0]["nativeIdentityEvidence"], "UUID")
        self.assertEqual(report["actions"][0]["hiddenOrUnobserved"], [])

    def test_text_value_and_scroll_identity_keep_the_existing_positive_contract(self):
        source = specimen(("שָׁלוֹם 😀", "שָׁלוֹם 😀"), pages=3)
        observed, report = self.reports(source)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(report["summary"]["matched"], 2)
        self.assertEqual(len(observed["cards"]), 2)
        self.assertTrue(all(len(card["observations"]) == 3 for card in observed["cards"]))
        self.assertTrue(all(row["visibleParameters"][0]["status"] == "MATCH"
                            for row in report["actions"]))


if __name__ == "__main__":
    unittest.main()
