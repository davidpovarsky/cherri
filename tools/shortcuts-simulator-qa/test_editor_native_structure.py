"""Expected native regions retain markers without manufacturing AX evidence."""

import copy
import hashlib
import json
from pathlib import Path
import plistlib
import unittest

from editor_inspector import inspect
from test_editor_inspector import specimen


PREFIX = "is.workflow.actions."


def control(kind, group, mode):
    return {"WFWorkflowActionIdentifier": PREFIX + kind,
            "WFWorkflowActionParameters": {"GroupingIdentifier": group,
                                           "WFControlFlowMode": mode}}


def nothing():
    return {"WFWorkflowActionIdentifier": PREFIX + "nothing"}


class EditorNativeStructureTests(unittest.TestCase):
    def reports(self, actions, source=None):
        if source is None:
            source = ({"WFWorkflowActions": actions}, [], {})
        before = copy.deepcopy(source)
        observed, report = inspect(*source, "qa-unit-v2", "run-1", "source-sha")
        self.assertEqual(source, before, "Native and AX inputs must remain exact")
        self.assertEqual(len(report["actions"]), len(actions))
        self.assertEqual([row["sourceIndex"] for row in report["actions"]], list(range(len(actions))))
        self.assertTrue("expectedNativeStructure" in report, "Expected native structure is absent")
        tree = report["expectedNativeStructure"]
        self.assertEqual(tree["schemaVersion"], "1.0")
        self.assertEqual((tree["basis"], tree["uiEvidence"]), ("COMPILED_PLIST", "NOT_OBSERVED"))
        self.assertEqual(tree["actionCount"], len(actions))
        self.assertEqual([node["sourceIndex"] for node in tree["nodes"]], list(range(len(actions))))
        self.assertEqual(json.loads(json.dumps(tree)), tree)
        return observed, report, tree

    def assert_valid(self, tree, groups, depth):
        self.assertEqual(tree["status"], "WELL_FORMED_SUPPORTED_GROUPS")
        self.assertEqual(tree["issues"], [])
        self.assertEqual((tree["groupCount"], tree["maxControlDepth"]), (groups, depth))
        pending = list(reversed(tree["rootSourceIndices"]))
        ordered = []
        while pending:
            index = pending.pop()
            self.assertNotIn(index, ordered, "An occurrence must appear only once")
            ordered.append(index)
            node = tree["nodes"][index]
            for child in node["childSourceIndices"]:
                self.assertEqual(tree["nodes"][child]["parentSourceIndex"], index)
            pending.extend(reversed(node["childSourceIndices"]))
        self.assertEqual(ordered, list(range(tree["actionCount"])))

    def assert_unresolved(self, actions, expected_code):
        _, report, tree = self.reports(actions)
        self.assertEqual(tree["status"], "UNRESOLVED")
        self.assertIsNone(tree["groupCount"])
        self.assertIsNone(tree["maxControlDepth"])
        self.assertIn(expected_code, {issue["code"] for issue in tree["issues"]})
        self.assertEqual(tree["rootSourceIndices"], list(range(len(actions))))
        self.assertTrue(all(node["role"] == "UNRESOLVED"
                            and node["parentSourceIndex"] is None
                            and node["childSourceIndices"] == [] for node in tree["nodes"]))
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertTrue(any(issue.startswith(expected_code + "_AT_ACTION_") for issue in report["issues"]))

    def test_linear_repeated_actions_and_parameterless_nothing_keep_all_occurrences(self):
        source = specimen(("same", "same"), pages=3)
        observed, report, tree = self.reports(source[0]["WFWorkflowActions"], source)
        self.assert_valid(tree, 0, 0)
        self.assertEqual(tree["rootSourceIndices"], [0, 1])
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(report["summary"]["matched"], 2)
        self.assertEqual(len(observed["cards"]), 2)
        _, _, empty_parameters = self.reports([nothing(), nothing()])
        self.assert_valid(empty_parameters, 0, 0)
        self.assertEqual(empty_parameters["rootSourceIndices"], [0, 1])

    def test_if_otherwise_and_end_remain_explicit_with_nested_repeats(self):
        actions = [control("conditional", "if-A", 0), nothing(),
                   control("repeat.count", "count-B", 0), nothing(),
                   control("repeat.count", "count-B", 2),
                   control("conditional", "if-A", 1),
                   control("repeat.each", "each-C", 0), nothing(),
                   control("repeat.each", "each-C", 2),
                   control("conditional", "if-A", 2), nothing()]
        _, _, tree = self.reports(actions)
        self.assert_valid(tree, 3, 2)
        self.assertEqual(tree["rootSourceIndices"], [0, 10])
        self.assertEqual(tree["nodes"][0]["childSourceIndices"], [1, 2, 5, 9])
        self.assertEqual(tree["nodes"][2]["childSourceIndices"], [3, 4])
        self.assertEqual(tree["nodes"][5]["childSourceIndices"], [6])
        self.assertEqual(tree["nodes"][6]["childSourceIndices"], [7, 8])
        self.assertEqual([(tree["nodes"][i]["role"], tree["nodes"][i]["groupStartSourceIndex"])
                          for i in (4, 5, 8, 9)],
                         [("GROUP_END", 2), ("GROUP_BRANCH", 0), ("GROUP_END", 6), ("GROUP_END", 0)])
        self.assertEqual([tree["nodes"][i]["endSourceIndex"] for i in (0, 2, 6)], [9, 4, 8])

    def test_menu_allows_several_branches_and_empty_nested_regions(self):
        actions = [control("choosefrommenu", "menu", 0),
                   control("choosefrommenu", "menu", 1),
                   control("conditional", "inner", 0), control("conditional", "inner", 2),
                   control("choosefrommenu", "menu", 1), nothing(),
                   control("choosefrommenu", "menu", 1),
                   control("choosefrommenu", "menu", 2)]
        _, _, tree = self.reports(actions)
        self.assert_valid(tree, 2, 2)
        self.assertEqual(tree["nodes"][0]["childSourceIndices"], [1, 4, 6, 7])
        self.assertEqual(tree["nodes"][1]["childSourceIndices"], [2])
        self.assertEqual(tree["nodes"][4]["childSourceIndices"], [5])
        self.assertEqual(tree["nodes"][6]["childSourceIndices"], [])

    def test_original_compiler_plist_preserves_full_sequence_without_new_compilation(self):
        path = Path(__file__).with_name("testdata") / "function-envelope-presence-compiled.original.plist"
        original = path.read_bytes()
        self.assertEqual(hashlib.sha256(original).hexdigest(),
                         "54889840e546acc60ffe05c8399e1d4bd54f0dc846ec3fd520b4fffc0aa6c7d0")
        document = plistlib.loads(original)
        actions = document["WFWorkflowActions"]
        self.assertEqual(len(actions), 379)
        _, report, tree = self.reports(actions, (document, [], {}))
        starts = [index for index, action in enumerate(actions)
                  if action.get("WFWorkflowActionParameters", {}).get("WFControlFlowMode") == 0]
        ends = [index for index, action in enumerate(actions)
                if action.get("WFWorkflowActionParameters", {}).get("WFControlFlowMode") == 2]
        self.assertEqual(len(starts), 47)
        self.assertEqual(len(starts), len(ends))
        self.assertEqual([node["sourceIndex"] for node in tree["nodes"] if node["role"] == "GROUP_START"], starts)
        self.assertEqual([node["sourceIndex"] for node in tree["nodes"] if node["role"] == "GROUP_END"], ends)
        self.assertEqual(tree["status"], "WELL_FORMED_SUPPORTED_GROUPS")
        self.assert_valid(tree, 47, 4)
        self.assertEqual(tree["nodes"][16]["endSourceIndex"], 378)
        self.assertEqual(tree["nodes"][33]["endSourceIndex"], 95)
        self.assertEqual(tree["nodes"][33]["parentSourceIndex"], 20)
        self.assertEqual(tree["nodes"][41]["parentSourceIndex"], 33)
        self.assertEqual(tree["nodes"][44]["parentSourceIndex"], 43)
        self.assertEqual(sum(node["role"] == "GROUP_BRANCH" for node in tree["nodes"]), 16)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertEqual(path.read_bytes(), original)

    def test_native_regions_never_promote_independent_ax_evidence(self):
        source = specimen(("If", "Otherwise", "End If"), pages=2)
        actions = source[0]["WFWorkflowActions"]
        for index, action in enumerate(actions):
            action["WFWorkflowActionIdentifier"] = PREFIX + "conditional"
            parameters = action["WFWorkflowActionParameters"]
            parameters.pop("WFTextActionText")
            parameters.update(GroupingIdentifier="same-group", WFControlFlowMode=index)
        for node in source[1]:
            if node.get("nativeActionIdentifier"):
                node["nativeActionIdentifier"] = PREFIX + "conditional"
        observed, report, tree = self.reports(actions, source)
        self.assert_valid(tree, 1, 1)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertEqual(report["summary"]["matched"], 0)
        self.assertEqual(len(observed["cards"]), 3)
        self.assertTrue(all(row["status"] == "NEEDS_REVIEW" for row in report["actions"]))
        self.assertTrue(all(row["nativeIdentityEvidence"] == "UUID" for row in report["actions"]))

    def test_invalid_native_structure_lowers_summary_without_rewriting_card_facts(self):
        source = specimen(("visible",))
        action = source[0]["WFWorkflowActions"][0]
        action["WFWorkflowActionIdentifier"] = PREFIX + "conditional"
        action["WFWorkflowActionParameters"].pop("WFTextActionText")
        source[1][1]["nativeActionIdentifier"] = PREFIX + "conditional"
        observed, report, tree = self.reports(source[0]["WFWorkflowActions"], source)
        self.assertEqual(tree["status"], "UNRESOLVED")
        self.assertEqual(report["actions"][0]["status"], "MATCH")
        self.assertEqual(report["summary"]["matched"], 1)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertEqual(observed["status"], "NEEDS_REVIEW")
        self.assertEqual(len(observed["cards"]), 1)

    def test_mode_types_cannot_alias_native_integer_markers(self):
        for mode in (False, True, 0.0, 1.0, "0", None, [], {}, -1, 3):
            with self.subTest(mode=repr(mode)):
                self.assert_unresolved([control("conditional", "A", mode)], "NATIVE_CONTROL_MODE_INVALID")

    def test_missing_empty_and_nonstring_groups_are_unresolved(self):
        for group in (None, "", 0, False, [], {}):
            with self.subTest(group=repr(group)):
                self.assert_unresolved([control("conditional", group, 0)], "NATIVE_CONTROL_GROUP_INVALID")
        action = control("conditional", "A", 0)
        del action["WFWorkflowActionParameters"]["GroupingIdentifier"]
        self.assert_unresolved([action], "NATIVE_CONTROL_GROUP_INVALID")

    def test_crossed_orphan_unclosed_and_kind_mismatched_groups_remain_flat(self):
        cases = [
            ([control("conditional", "A", 2)], "NATIVE_CONTROL_ORPHAN_BOUNDARY"),
            ([control("conditional", "A", 1)], "NATIVE_CONTROL_ORPHAN_BOUNDARY"),
            ([control("conditional", "A", 0), nothing()], "NATIVE_CONTROL_UNCLOSED"),
            ([control("conditional", "A", 0), control("repeat.each", "B", 0),
              control("conditional", "A", 2), control("repeat.each", "B", 2)], "NATIVE_CONTROL_GROUP_MISMATCH"),
            ([control("conditional", "A", 0), control("repeat.count", "A", 2)], "NATIVE_CONTROL_KIND_MISMATCH"),
        ]
        for actions, code in cases:
            with self.subTest(code=code, count=len(actions)):
                self.assert_unresolved(actions, code)

    def test_group_lifetimes_and_branch_grammar_are_not_guessed(self):
        cases = [
            ([control("conditional", "A", 0), control("conditional", "A", 0)], "NATIVE_CONTROL_GROUP_REUSED"),
            ([control("conditional", "A", 0), control("conditional", "A", 2),
              control("conditional", "A", 0), control("conditional", "A", 2)], "NATIVE_CONTROL_GROUP_REUSED"),
            ([control("conditional", "A", 0), control("conditional", "A", 1),
              control("conditional", "A", 1), control("conditional", "A", 2)], "NATIVE_CONTROL_OTHERWISE_REPEATED"),
        ]
        for kind in ("repeat.count", "repeat.each"):
            cases.append(([control(kind, "A", 0), control(kind, "A", 1), control(kind, "A", 2)],
                          "NATIVE_CONTROL_BRANCH_UNSUPPORTED"))
        for actions, code in cases:
            with self.subTest(code=code, actions=actions):
                self.assert_unresolved(actions, code)

    def test_group_identity_is_exact_and_ordinary_structural_looking_data_stays_opaque(self):
        actions = [control("conditional", "ABC", 0), control("conditional", "ABC", 2),
                   control("conditional", "abc", 0), control("conditional", "abc", 2)]
        _, _, tree = self.reports(actions)
        self.assert_valid(tree, 2, 1)
        self.assert_unresolved([control("conditional", "ABC", 0), control("conditional", "abc", 2)],
                               "NATIVE_CONTROL_GROUP_MISMATCH")
        opaque = {"WFWorkflowActionIdentifier": "example.opaque.action",
                  "WFWorkflowActionParameters": {"GroupingIdentifier": ["raw", "data"],
                                                 "WFControlFlowMode": {"untouched": True}}}
        _, _, leaf = self.reports([opaque, nothing()])
        self.assert_valid(leaf, 0, 0)
        self.assertEqual(leaf["rootSourceIndices"], [0, 1])

    def test_deep_control_nesting_keeps_json_shallow_and_all_end_markers(self):
        depth = 1100
        actions = [control("repeat.count", str(i), 0) for i in range(depth)]
        actions += [nothing()]
        actions += [control("repeat.count", str(i), 2) for i in reversed(range(depth))]
        _, _, tree = self.reports(actions)
        self.assert_valid(tree, depth, depth)
        self.assertEqual(tree["rootSourceIndices"], [0])
        self.assertEqual(tree["nodes"][0]["endSourceIndex"], 2 * depth)
        self.assertEqual(sum(node["role"] == "GROUP_END" for node in tree["nodes"]), depth)


if __name__ == "__main__":
    unittest.main()
