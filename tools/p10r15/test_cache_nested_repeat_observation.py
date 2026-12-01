#!/usr/bin/env python3
"""Synthetic nested-loop model controls; no compiler/native acceptance."""
import copy
import unittest

from verify_cache_graphs import NativeAbort
from verify_cache_complex_graphs import ComplexGraph


def action(kind, **parameters):
    return {"WFWorkflowActionIdentifier": "is.workflow.actions." + kind,
            "WFWorkflowActionParameters": parameters}


def variable(name):
    return {"WFSerializationType": "WFTextTokenAttachment",
            "Value": {"Type": "Variable", "VariableName": name}}


def begin(group, values):
    return action("repeat.each", GroupingIdentifier=group,
                  WFControlFlowMode=0, WFInput=values)


def end(group, uuid):
    return action("repeat.each", GroupingIdentifier=group,
                  WFControlFlowMode=2, UUID=uuid)


def getter(name, uuid):
    return action("getvariable", WFVariable=variable(name), UUID=uuid)


def nested_actions(values=None):
    return [
        begin("outer", [[10, 20], [30]] if values is None else values),
        begin("inner", variable("Repeat Item")),
        getter("Repeat Item", "outer-value"),
        getter("Repeat Item 2", "inner-value"),
        getter("Repeat Index", "outer-index"),
        getter("Repeat Index 2", "inner-index"),
        end("inner", "inner-result"),
        end("outer", "outer-result"),
    ]


class TraceGraph(ComplexGraph):
    """Observe body-entry variable bindings; delegate all execution unchanged."""
    def __init__(self, actions, observe_starts, **mode):
        super().__init__(actions, **mode)
        self.observe_starts = set(observe_starts)
        self.body_entries = []

    def execute(self, start=0, end=None):
        if start in self.observe_starts:
            self.body_entries.append((start, copy.deepcopy(self.variables)))
        return super().execute(start, end)


def entries(graph, keys):
    return [tuple(values[key] for key in keys) for _, values in graph.body_entries]


class NumberedNestedRepeatControls(unittest.TestCase):
    def test_outer_inner_values_and_indices_are_independent(self):
        graph = TraceGraph(nested_actions(), {2})
        graph.execute()
        self.assertEqual(entries(graph, ("Repeat Item", "Repeat Item 2",
                                         "Repeat Index", "Repeat Index 2")),
                         [([10, 20], 10, 1, 1), ([10, 20], 20, 1, 2), ([30], 30, 2, 1)])
        self.assertEqual(graph.outputs["outer-value"], [30])
        self.assertEqual(graph.outputs["inner-value"], 30)
        self.assertEqual(graph.outputs["outer-index"], 2)
        self.assertEqual(graph.outputs["inner-index"], 1)
        self.assertEqual(graph.outputs["inner-result"], 1)
        self.assertEqual(graph.outputs["outer-result"], 1)
        self.assertEqual(graph.variables, {})
        self.assertEqual(graph.repeat_depth, 0)

    def test_preexisting_bindings_are_restored_after_nested_success(self):
        graph = TraceGraph(nested_actions(), {2})
        baseline = {"Repeat Item": "outer-sentinel", "Repeat Index": 91,
                    "Repeat Item 2": "inner-sentinel", "Repeat Index 2": 92,
                    "unrelated": False}
        graph.variables.update(copy.deepcopy(baseline))
        graph.execute()
        self.assertEqual(graph.variables, baseline)
        self.assertEqual(graph.repeat_depth, 0)

    def test_three_levels_capture_each_actual_depth(self):
        actions = [
            begin("outer", [[[1, 2], [3]], [[4]]]),
            begin("middle", variable("Repeat Item")),
            begin("inner", variable("Repeat Item 2")),
            getter("Repeat Item", "outer-value"),
            getter("Repeat Item 2", "middle-value"),
            getter("Repeat Item 3", "inner-value"),
            getter("Repeat Index", "outer-index"),
            getter("Repeat Index 2", "middle-index"),
            getter("Repeat Index 3", "inner-index"),
            end("inner", "inner-result"), end("middle", "middle-result"),
            end("outer", "outer-result"),
        ]
        graph = TraceGraph(actions, {3})
        graph.execute()
        self.assertEqual(entries(graph, ("Repeat Item 3", "Repeat Index",
                                         "Repeat Index 2", "Repeat Index 3")),
                         [(1, 1, 1, 1), (2, 1, 1, 2), (3, 1, 2, 1), (4, 2, 1, 1)])
        self.assertEqual(graph.outputs["outer-value"], [[4]])
        self.assertEqual(graph.outputs["middle-value"], [4])
        self.assertEqual(graph.outputs["inner-value"], 4)
        self.assertEqual(graph.variables, {})
        self.assertEqual(graph.repeat_depth, 0)

    def test_sibling_loops_reuse_depth_two_and_restore_outer(self):
        actions = [
            begin("outer", [10, 20]),
            begin("first", [1, 2]), getter("Repeat Item 2", "first-value"),
            end("first", "first-result"),
            getter("Repeat Item", "between"),
            begin("second", [3]), getter("Repeat Item 2", "second-value"),
            end("second", "second-result"), end("outer", "outer-result"),
        ]
        graph = TraceGraph(actions, {2, 6})
        graph.execute()
        self.assertEqual(entries(graph, ("Repeat Item", "Repeat Item 2",
                                         "Repeat Index", "Repeat Index 2")),
                         [(10, 1, 1, 1), (10, 2, 1, 2), (10, 3, 1, 1),
                          (20, 1, 2, 1), (20, 2, 2, 2), (20, 3, 2, 1)])
        self.assertEqual(graph.outputs["between"], 20)
        self.assertEqual(graph.variables, {})
        self.assertEqual(graph.repeat_depth, 0)

    def test_empty_inner_and_outer_restore_bindings(self):
        for values, expected in (([], []), ([[], [3]], [([3], 3, 2, 1)])):
            with self.subTest(values=values):
                graph = TraceGraph(nested_actions(values), {2})
                baseline = {"Repeat Item 2": None, "Repeat Index 2": 19}
                graph.variables.update(baseline)
                graph.execute()
                self.assertEqual(entries(graph, ("Repeat Item", "Repeat Item 2",
                                                 "Repeat Index", "Repeat Index 2")), expected)
                self.assertEqual(graph.variables, baseline)
                self.assertEqual(graph.repeat_depth, 0)

    def test_native_abort_restores_all_owned_bindings(self):
        actions = nested_actions()
        actions[2] = action("exit")
        graph = TraceGraph(actions, {2})
        baseline = {"Repeat Item": "outer", "Repeat Index": 71,
                    "Repeat Item 2": "inner", "Repeat Index 2": 72}
        graph.variables.update(baseline)
        with self.assertRaises(NativeAbort):
            graph.execute()
        self.assertEqual(graph.variables, baseline)
        self.assertEqual(graph.repeat_depth, 0)
        self.assertNotIn("inner-result", graph.outputs)
        self.assertNotIn("outer-result", graph.outputs)

    def test_original_item_and_step_caps_still_abort_and_restore(self):
        for fault in ("items", "steps"):
            with self.subTest(fault=fault):
                actions = nested_actions([[0] * 1001] if fault == "items" else None)
                graph = TraceGraph(actions, {2})
                baseline = {"Repeat Item": "outer", "Repeat Index": 71}
                graph.variables.update(baseline)
                if fault == "steps":
                    graph.steps = 19999
                with self.assertRaises(AssertionError):
                    graph.execute()
                self.assertEqual(graph.body_entries, [])
                self.assertEqual(graph.variables, baseline)
                self.assertEqual(graph.repeat_depth, 0)

    def test_unqualified_inner_reference_is_causally_rejected(self):
        original = nested_actions()
        graph = TraceGraph(copy.deepcopy(original), {2})
        graph.execute()
        self.assertEqual(graph.outputs["inner-value"], 30)
        corrupted = copy.deepcopy(original)
        corrupted[3]["WFWorkflowActionParameters"]["WFVariable"] = variable("Repeat Item")
        wrong = TraceGraph(corrupted, {2})
        wrong.execute()
        self.assertEqual(wrong.outputs["inner-value"], [30])
        with self.assertRaises(AssertionError):
            self.assertEqual(wrong.outputs["inner-value"], 30)


if __name__ == "__main__":
    unittest.main()
