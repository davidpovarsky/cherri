#!/usr/bin/env python3
"""Synthetic mixed-loop controls grounded in four retained native observations.

Count->Each and Each->Each both address the inner Item with suffix 2.
These controls preserve strict unresolved-reference failure; they do not turn
the native empty bare-Item observation into a general missing-variable value.
No compiler, original emitted graph, or native engine is invoked here.
"""
import copy
import unittest

from verify_cache_graphs import NativeAbort
from verify_cache_complex_graphs import ComplexGraph
from verify_paginate_selector_graphs import SelectorGraph


def action(kind, **parameters):
    return {"WFWorkflowActionIdentifier": "is.workflow.actions." + kind,
            "WFWorkflowActionParameters": parameters}


def variable(name):
    return {"WFSerializationType": "WFTextTokenAttachment",
            "Value": {"Type": "Variable", "VariableName": name}}


def each(group, values):
    return action("repeat.each", GroupingIdentifier=group,
                  WFControlFlowMode=0, WFInput=values)


def count(group, value):
    return action("repeat.count", GroupingIdentifier=group,
                  WFControlFlowMode=0, WFRepeatCount=value)


def end(kind, group, uuid):
    return action(kind, GroupingIdentifier=group, WFControlFlowMode=2, UUID=uuid)


def getter(name, uuid):
    return action("getvariable", WFVariable=variable(name), UUID=uuid)


def count_each():
    return [
        count("outer", 2), each("inner", ["INNER_A", "INNER_B"]),
        getter("Repeat Item 2", "inner-value"),
        getter("Repeat Index", "outer-index"),
        getter("Repeat Index 2", "inner-index"),
        end("repeat.each", "inner", "inner-result"),
        end("repeat.count", "outer", "outer-result"),
    ]


def each_count_each():
    return [
        each("outer", ["OUTER_A", "OUTER_B"]), count("middle", 2),
        each("inner", ["INNER"]),
        getter("Repeat Item", "outer-value"),
        getter("Repeat Item 3", "inner-value"),
        getter("Repeat Index", "outer-index"),
        getter("Repeat Index 2", "middle-index"),
        getter("Repeat Index 3", "inner-index"),
        end("repeat.each", "inner", "inner-result"),
        end("repeat.count", "middle", "middle-result"),
        end("repeat.each", "outer", "outer-result"),
    ]


class TraceComplex(ComplexGraph):
    def __init__(self, actions, observe_starts):
        super().__init__(actions)
        self.observe_starts = set(observe_starts)
        self.body_entries = []

    def execute(self, start=0, end=None):
        if start in self.observe_starts:
            self.body_entries.append((start, copy.deepcopy(self.variables)))
        return super().execute(start, end)


class TraceSelector(SelectorGraph):
    def __init__(self, actions, observe_starts):
        super().__init__(actions, {})
        self.observe_starts = set(observe_starts)
        self.body_entries = []

    def execute(self, start=0, end=None):
        if start in self.observe_starts:
            self.body_entries.append((start, copy.deepcopy(self.variables)))
        return super().execute(start, end)


ENGINES = (TraceComplex, TraceSelector)


class NativeMixedRepeatControls(unittest.TestCase):
    def closed(self, graph, baseline):
        self.assertEqual(graph.variables, baseline)
        self.assertEqual(graph.repeat_depth, 0)
        if isinstance(graph, SelectorGraph):
            self.assertEqual(graph.depth, 0)

    def test_count_each_uses_native_suffix_two(self):
        for engine in ENGINES:
            with self.subTest(engine=engine.__name__):
                graph = engine(count_each(), {2})
                graph.execute()
                values = [row for _, row in graph.body_entries]
                self.assertEqual([(r["Repeat Item 2"], r["Repeat Index"], r["Repeat Index 2"])
                                  for r in values],
                                 [("INNER_A", 1, 1), ("INNER_B", 1, 2),
                                  ("INNER_A", 2, 1), ("INNER_B", 2, 2)])
                self.assertTrue(all("Repeat Item" not in r for r in values))
                self.assertEqual(graph.outputs["inner-value"], "INNER_B")
                self.assertEqual(graph.outputs["outer-index"], 2)
                self.assertEqual(graph.outputs["inner-index"], 2)
                self.closed(graph, {})

    def test_count_binds_index_only_without_inventing_or_clobbering_item(self):
        for engine in ENGINES:
            for baseline in ({}, {"Repeat Item": "EXISTING", "Repeat Index": 91}):
                with self.subTest(engine=engine.__name__, baseline=baseline):
                    actions = [count("count", 2), getter("Repeat Index", "index"),
                               end("repeat.count", "count", "result")]
                    graph = engine(actions, {1})
                    graph.variables.update(copy.deepcopy(baseline))
                    graph.execute()
                    values = [row for _, row in graph.body_entries]
                    self.assertEqual([r["Repeat Index"] for r in values], [1, 2])
                    for row in values:
                        if "Repeat Item" in baseline:
                            self.assertEqual(row["Repeat Item"], "EXISTING")
                        else:
                            self.assertNotIn("Repeat Item", row)
                    self.assertEqual(graph.outputs["index"], 2)
                    self.closed(graph, baseline)

    def test_count_each_bare_item_stays_an_unresolved_reference(self):
        for engine in ENGINES:
            with self.subTest(engine=engine.__name__):
                actions = count_each()
                actions[2]["WFWorkflowActionParameters"]["WFVariable"] = variable("Repeat Item")
                graph = engine(actions, {2})
                with self.assertRaisesRegex(AssertionError, "undefined variable"):
                    graph.execute()
                self.assertNotIn("inner-value", graph.outputs)
                self.assertNotIn("inner-result", graph.outputs)
                self.assertNotIn("outer-result", graph.outputs)
                self.closed(graph, {})

    def test_each_count_each_counts_both_loop_kinds(self):
        for engine in ENGINES:
            with self.subTest(engine=engine.__name__):
                graph = engine(each_count_each(), {3})
                graph.execute()
                values = [row for _, row in graph.body_entries]
                self.assertEqual([(r["Repeat Item"], r["Repeat Item 3"],
                                   r["Repeat Index"], r["Repeat Index 2"], r["Repeat Index 3"])
                                  for r in values],
                                 [("OUTER_A", "INNER", 1, 1, 1),
                                  ("OUTER_A", "INNER", 1, 2, 1),
                                  ("OUTER_B", "INNER", 2, 1, 1),
                                  ("OUTER_B", "INNER", 2, 2, 1)])
                self.assertTrue(all("Repeat Item 2" not in r for r in values))
                self.assertEqual(graph.outputs["outer-value"], "OUTER_B")
                self.assertEqual(graph.outputs["inner-value"], "INNER")
                self.closed(graph, {})

    def test_count_count_each_owns_only_the_third_item(self):
        for engine in ENGINES:
            with self.subTest(engine=engine.__name__):
                actions = [
                    count("outer", 2), count("middle", 2), each("inner", ["INNER"]),
                    getter("Repeat Item 3", "inner-value"),
                    end("repeat.each", "inner", "inner-result"),
                    end("repeat.count", "middle", "middle-result"),
                    end("repeat.count", "outer", "outer-result"),
                ]
                graph = engine(actions, {3})
                graph.execute()
                values = [row for _, row in graph.body_entries]
                self.assertEqual([(r["Repeat Index"], r["Repeat Index 2"], r["Repeat Index 3"])
                                  for r in values], [(1, 1, 1), (1, 2, 1), (2, 1, 1), (2, 2, 1)])
                self.assertTrue(all(r["Repeat Item 3"] == "INNER" for r in values))
                self.assertTrue(all("Repeat Item" not in r and "Repeat Item 2" not in r
                                    for r in values))
                self.closed(graph, {})

    def test_sibling_each_and_count_reuse_depth_without_item_leak(self):
        for engine in ENGINES:
            with self.subTest(engine=engine.__name__):
                actions = [
                    count("outer", 2),
                    each("first", ["INNER"]), getter("Repeat Item 2", "first-value"),
                    end("repeat.each", "first", "first-result"),
                    count("second", 2), getter("Repeat Index 2", "second-index"),
                    end("repeat.count", "second", "second-result"),
                    end("repeat.count", "outer", "outer-result"),
                ]
                graph = engine(actions, {2, 5})
                graph.execute()
                first = [row for start, row in graph.body_entries if start == 2]
                second = [row for start, row in graph.body_entries if start == 5]
                self.assertEqual([(r["Repeat Index"], r["Repeat Item 2"]) for r in first],
                                 [(1, "INNER"), (2, "INNER")])
                self.assertEqual([(r["Repeat Index"], r["Repeat Index 2"]) for r in second],
                                 [(1, 1), (1, 2), (2, 1), (2, 2)])
                self.assertTrue(all("Repeat Item" not in r and "Repeat Item 2" not in r
                                    for r in second))
                self.closed(graph, {})

    def test_mixed_success_restores_preexisting_bindings(self):
        baseline = {"Repeat Item": "OUTER_OLD", "Repeat Index": 71,
                    "Repeat Item 2": "COUNT_MUST_NOT_TOUCH", "Repeat Index 2": 72,
                    "Repeat Item 3": "INNER_OLD", "Repeat Index 3": 73, "unrelated": False}
        for engine in ENGINES:
            with self.subTest(engine=engine.__name__):
                graph = engine(each_count_each(), {3})
                graph.variables.update(copy.deepcopy(baseline))
                graph.execute()
                self.assertTrue(all(row["Repeat Item 2"] == "COUNT_MUST_NOT_TOUCH"
                                    for _, row in graph.body_entries))
                self.assertEqual(graph.outputs["inner-value"], "INNER")
                self.closed(graph, baseline)

    def test_zero_iterations_restore_without_body_execution(self):
        cases = [
            [count("outer", 0), each("inner", ["INNER"]), getter("Repeat Item 2", "value"),
             end("repeat.each", "inner", "inner-result"), end("repeat.count", "outer", "result")],
            [count("outer", 1), each("inner", []), getter("Repeat Item 2", "value"),
             end("repeat.each", "inner", "inner-result"), end("repeat.count", "outer", "result")],
            [each("outer", ["OUTER"]), count("inner", 0), getter("Repeat Index 2", "value"),
             end("repeat.count", "inner", "inner-result"), end("repeat.each", "outer", "result")],
            [each("outer", []), count("inner", 1), getter("Repeat Index 2", "value"),
             end("repeat.count", "inner", "inner-result"), end("repeat.each", "outer", "result")],
        ]
        baseline = {"Repeat Item": None, "Repeat Index": 71,
                    "Repeat Item 2": False, "Repeat Index 2": 72}
        for engine in ENGINES:
            for case, actions in enumerate(cases):
                with self.subTest(engine=engine.__name__, case=case):
                    graph = engine(copy.deepcopy(actions), {2})
                    graph.variables.update(copy.deepcopy(baseline))
                    graph.execute()
                    self.assertEqual(graph.body_entries, [])
                    self.assertNotIn("value", graph.outputs)
                    self.closed(graph, baseline)

    def test_native_abort_restores_mixed_owned_scope(self):
        baseline = {"Repeat Item": "OUTER_OLD", "Repeat Index": 71,
                    "Repeat Item 2": "UNTOUCHED", "Repeat Index 2": 72,
                    "Repeat Item 3": "INNER_OLD", "Repeat Index 3": 73}
        for engine in ENGINES:
            with self.subTest(engine=engine.__name__):
                actions = each_count_each()
                actions[3] = action("exit")
                graph = engine(actions, {3})
                graph.variables.update(copy.deepcopy(baseline))
                with self.assertRaises(NativeAbort):
                    graph.execute()
                self.assertNotIn("inner-result", graph.outputs)
                self.assertNotIn("middle-result", graph.outputs)
                self.assertNotIn("outer-result", graph.outputs)
                self.closed(graph, baseline)

    def test_original_count_admission_and_nested_unwind_remain_strict(self):
        for engine in ENGINES:
            for value, error in ((-1, AssertionError), (1.5, AssertionError),
                                 (1001, AssertionError), (True, NativeAbort),
                                 ("not-a-number", NativeAbort), (float("inf"), NativeAbort)):
                with self.subTest(engine=engine.__name__, value=repr(value)):
                    actions = [each("outer", ["OUTER"]), count("inner", value),
                               getter("Repeat Index 2", "value"),
                               end("repeat.count", "inner", "inner-result"),
                               end("repeat.each", "outer", "outer-result")]
                    baseline = {"Repeat Item": "OLD", "Repeat Index": 71}
                    graph = engine(actions, {2})
                    graph.variables.update(copy.deepcopy(baseline))
                    with self.assertRaises(error):
                        graph.execute()
                    self.assertEqual(graph.body_entries, [])
                    self.assertNotIn("value", graph.outputs)
                    self.closed(graph, baseline)

    def test_original_item_and_step_caps_unwind_count_scope(self):
        for engine in ENGINES:
            for fault in ("items", "steps"):
                with self.subTest(engine=engine.__name__, fault=fault):
                    actions = count_each()
                    if fault == "items":
                        actions[1]["WFWorkflowActionParameters"]["WFInput"] = [0] * 1001
                    graph = engine(actions, {2})
                    baseline = {"Repeat Item": "UNTOUCHED", "Repeat Index": 71}
                    graph.variables.update(copy.deepcopy(baseline))
                    if fault == "steps":
                        graph.steps = 19999
                    with self.assertRaises(AssertionError):
                        graph.execute()
                    self.assertEqual(graph.body_entries, [])
                    self.assertNotIn("inner-result", graph.outputs)
                    self.assertNotIn("outer-result", graph.outputs)
                    self.closed(graph, baseline)

    def test_wrong_depth_mutants_cannot_pass_the_inner_observation(self):
        for engine in ENGINES:
            with self.subTest(engine=engine.__name__):
                original = each_count_each()
                good = engine(copy.deepcopy(original), {3})
                good.execute()
                self.assertEqual(good.outputs["inner-value"], "INNER")
                bare = copy.deepcopy(original)
                bare[4]["WFWorkflowActionParameters"]["WFVariable"] = variable("Repeat Item")
                wrong = engine(bare, {3})
                wrong.execute()
                self.assertEqual(wrong.outputs["inner-value"], "OUTER_B")
                with self.assertRaises(AssertionError):
                    self.assertEqual(wrong.outputs["inner-value"], "INNER")
                nonexistent = copy.deepcopy(original)
                nonexistent[4]["WFWorkflowActionParameters"]["WFVariable"] = variable("Repeat Item 2")
                absent = engine(nonexistent, {3})
                with self.assertRaisesRegex(AssertionError, "undefined variable"):
                    absent.execute()
                self.assertNotIn("inner-value", absent.outputs)
                self.closed(good, {})
                self.closed(wrong, {})
                self.closed(absent, {})


if __name__ == "__main__":
    unittest.main()
