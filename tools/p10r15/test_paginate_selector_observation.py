#!/usr/bin/env python3
"""Synthetic observer/condition controls only; no compiler or native acceptance."""
import copy
import unittest

from verify_paginate_selector_graphs import (
    SELECTOR_MODES, SelectorGraph, authored_consumer_value,
)


def action(kind, **parameters):
    return {"WFWorkflowActionIdentifier": "is.workflow.actions." + kind,
            "WFWorkflowActionParameters": parameters}


def output(uuid, name):
    return {"WFSerializationType": "WFTextTokenAttachment",
            "Value": {"Type": "ActionOutput", "OutputUUID": uuid, "OutputName": name}}


def named_record(value=2, legacy=False):
    actions = [
        action("number", WFNumberActionNumber=str(value), UUID="producer", CustomOutputName="selectedCount"),
        action("getvariable", WFVariable=output("producer", "selectedCount")),
    ]
    if not legacy:
        actions.append(action("nothing"))
    return {"actions": actions, "legacy": legacy,
            "source": "let selectedCount=" + str(value) + "\ngetVariable(selectedCount)\n"}


def mutable_record(value, legacy=False):
    actions = [
        action("setvariable", WFVariableName="observed", WFInput=value),
        action("getvariable", WFVariable={"WFSerializationType": "WFTextTokenAttachment",
                                         "Value": {"Type": "Variable", "VariableName": "observed"}}),
    ]
    if not legacy:
        actions.append(action("nothing"))
    return {"actions": actions, "legacy": legacy,
            "source": "getVariable(" + ("@" if legacy else "") + "observed)\n"}


def execute(record, end=None):
    graph = SelectorGraph(copy.deepcopy(record["actions"]), {}, **SELECTOR_MODES[0])
    graph.execute(end=end)
    return graph


class AuthoredConsumerObservationControls(unittest.TestCase):
    def test_count_observation_keeps_complete_v2_void(self):
        for count in (0, 1, 3):
            with self.subTest(count=count):
                record = named_record(count)
                graph = execute(record)
                outputs = copy.deepcopy(graph.outputs)
                self.assertIsNone(graph.last)
                self.assertEqual(authored_consumer_value(record, graph), count)
                self.assertIsNone(graph.last)
                self.assertEqual(graph.outputs, outputs)
                self.assertEqual(len(graph.a), 3)

    def test_legacy_uses_its_actual_last(self):
        record = named_record(3, legacy=True)
        graph = execute(record)
        self.assertEqual(authored_consumer_value(record, graph), 3)
        self.assertEqual(graph.last, 3)
        self.assertEqual(len(graph.a), 2)

    def test_false_and_zero_remain_distinct_authored_values(self):
        for legacy in (False, True):
            for value in (False, 0):
                with self.subTest(legacy=legacy, value=repr(value)):
                    record = mutable_record(value, legacy)
                    graph = execute(record)
                    observed = authored_consumer_value(record, graph)
                    self.assertIs(type(observed), type(value))
                    self.assertEqual(observed, value)
                    self.assertEqual(graph.variables["observed"], value)
                    if not legacy:
                        self.assertIsNone(graph.last)

    def test_inline_count_binds_the_named_source_input(self):
        record = {
            "legacy": False, "source": "getVariable(count(cached))\n",
            "actions": [
                action("number", WFNumberActionNumber="7", UUID="cached-id", CustomOutputName="cached"),
                action("count", Input=output("cached-id", "cached"), UUID="count-id"),
                action("getvariable", WFVariable=output("count-id", "Count")),
                action("nothing"),
            ],
        }
        graph = execute(record)
        self.assertEqual(authored_consumer_value(record, graph), 1)
        bad = copy.deepcopy(record)
        bad["source"] = "getVariable(count(unrelated))\n"
        with self.assertRaises(AssertionError):
            authored_consumer_value(bad, graph)

    def test_reject_missing_or_parameterized_main_void(self):
        for fault in ("missing", "parameters"):
            with self.subTest(fault=fault):
                record = named_record()
                if fault == "missing":
                    record["actions"].pop()
                else:
                    record["actions"][-1]["WFWorkflowActionParameters"]["UUID"] = "forbidden"
                graph = execute(record)
                with self.assertRaises(AssertionError):
                    authored_consumer_value(record, graph)

    def test_none_does_not_fake_unexecuted_terminal_nothing(self):
        record = mutable_record(None)
        graph = execute(record, end=len(record["actions"]) - 1)
        self.assertIsNone(graph.last)
        with self.assertRaises(AssertionError):
            authored_consumer_value(record, graph)

    def test_reject_unrelated_equal_earlier_value(self):
        record = named_record()
        record["actions"].insert(0, action("number", WFNumberActionNumber="2",
                                           UUID="other", CustomOutputName="other"))
        record["actions"][-2]["WFWorkflowActionParameters"]["WFVariable"] = output("other", "other")
        graph = execute(record)
        self.assertEqual(graph.terminal_getter_reads[-1][1], 2)
        with self.assertRaises(AssertionError):
            authored_consumer_value(record, graph)

    def test_reject_duplicate_real_producer_uuid(self):
        record = named_record()
        record["actions"].insert(0, action("number", WFNumberActionNumber="2",
                                           UUID="producer", CustomOutputName="selectedCount"))
        with self.assertRaises(AssertionError):
            graph = execute(record)
            authored_consumer_value(record, graph)

    def test_reject_wrong_authored_source_name(self):
        record = named_record()
        record["source"] = "getVariable(other)\n"
        graph = execute(record)
        with self.assertRaises(AssertionError):
            authored_consumer_value(record, graph)

    def test_reject_reexecuted_terminal_consumer(self):
        record = named_record()
        graph = execute(record)
        graph.execute(len(graph.a) - 2)
        with self.assertRaises(AssertionError):
            authored_consumer_value(record, graph)

    def test_reject_stale_runtime_output(self):
        record = named_record()
        graph = execute(record)
        graph.outputs["producer"] = 7
        with self.assertRaises(AssertionError):
            authored_consumer_value(record, graph)

    def test_reject_stale_runtime_mutable_variable(self):
        record = mutable_record(False)
        graph = execute(record)
        graph.variables["observed"] = 0
        with self.assertRaises(AssertionError):
            authored_consumer_value(record, graph)


class UnaryPresenceConditionControls(unittest.TestCase):
    def test_presence_is_not_python_truthiness(self):
        cases = ((None, False), ([], False), ([None], True), (False, True),
                 (0, True), ({}, True), ([0], True))
        for empty_items in (0, 1):
            graph = SelectorGraph([], {}, empty_items=empty_items)
            for value, expected in cases:
                with self.subTest(empty_items=empty_items, value=repr(value)):
                    self.assertIs(graph.comparison({"WFCondition": 100, "WFInput": value}), expected)
            self.assertIs(graph.comparison({"WFCondition": 100, "WFInput": ""}), bool(empty_items))

    def test_unary_presence_has_no_binary_operand(self):
        graph = SelectorGraph([], {})
        for key, value in (("WFNumberValue", 1), ("WFConditionalActionString", "x")):
            with self.subTest(key=key):
                with self.assertRaises(AssertionError):
                    graph.comparison({"WFCondition": 100, "WFInput": 1, key: value})
        with self.assertRaises(AssertionError):
            graph.comparison({"WFCondition": 100.0, "WFInput": 1})

    def test_existing_binary_comparison_is_preserved(self):
        graph = SelectorGraph([], {})
        self.assertTrue(graph.comparison({"WFCondition": 4, "WFInput": 2, "WFNumberValue": 2}))
        self.assertFalse(graph.comparison({"WFCondition": 4, "WFInput": 2, "WFNumberValue": 3}))
        self.assertTrue(graph.comparison({"WFCondition": 4, "WFInput": "MiXeD", "WFConditionalActionString": "mixed"}))


if __name__ == "__main__":
    unittest.main()
