#!/usr/bin/env python3
"""Synthetic observer/condition controls only; no compiler or native acceptance."""
import copy
import unittest

from verify_paginate_selector_graphs import (
    SELECTOR_MODES, SelectorGraph, authored_consumer_value, NativeAbort, routes_for,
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


def selected_cell_record(value=False, present=True):
    """Synthetic native reader shape; never a compiler or native-engine claim."""
    cell = {"has_value": "1" if present else "0"}
    if present:
        cell["value"] = value
    selected = output("selected-cell", "selected")
    presence = {"WFSerializationType": "WFTextTokenAttachment",
                "Value": {"Type": "ActionOutput", "OutputUUID": "presence"}}
    return {
        "legacy": True, "source": "getVariable(selected)\n",
        "actions": [
            action("getitemfromlist", WFInput=[cell], WFItemSpecifier="Item At Index",
                   WFItemIndex=1, UUID="selected-cell", CustomOutputName="selected"),
            action("getvalueforkey", WFInput=selected, WFDictionaryKey="has_value",
                   WFGetDictionaryValueType="Value", UUID="presence"),
            action("conditional", GroupingIdentifier="read", WFControlFlowMode=0,
                   WFCondition=4, WFConditionalActionString="1",
                   WFConditionalLegacyComparisonBehavior=True,
                   WFInput={"Type": "Variable", "Variable": presence}),
            action("getvalueforkey", WFInput=selected, WFDictionaryKey="value",
                   WFGetDictionaryValueType="Value"),
            action("conditional", GroupingIdentifier="read", WFControlFlowMode=1),
            action("nothing"),
            action("conditional", GroupingIdentifier="read", WFControlFlowMode=2,
                   UUID="inline-value", CustomOutputName="materialized-reader"),
            action("getvariable", WFVariable=output("inline-value", "materialized-reader")),
        ],
    }


class LegacySelectedConsumerObservationControls(unittest.TestCase):
    def test_present_payload_types_keep_real_terminal_value(self):
        for value in (False, 0, "text"):
            with self.subTest(value=repr(value)):
                record = selected_cell_record(value)
                graph = execute(record)
                before = copy.deepcopy(graph.outputs)
                observed = authored_consumer_value(record, graph)
                self.assertIs(type(observed), type(value))
                self.assertEqual(observed, value)
                self.assertIs(type(graph.last), type(value))
                self.assertEqual(graph.last, value)
                self.assertEqual(graph.outputs, before)

    def test_absence_is_the_executed_nothing_arm(self):
        record = selected_cell_record(present=False)
        graph = execute(record)
        self.assertIsNone(authored_consumer_value(record, graph))
        self.assertIn(5, graph.executed_indices)
        self.assertNotIn(3, graph.executed_indices)
        self.assertIsNone(graph.last)

    def test_inline_spelling_is_not_the_decode_authority(self):
        record = selected_cell_record()
        record["actions"][6]["WFWorkflowActionParameters"]["CustomOutputName"] = "no-generated-prefix"
        record["actions"][7]["WFWorkflowActionParameters"]["WFVariable"] = output("inline-value", "no-generated-prefix")
        self.assertIs(authored_consumer_value(record, execute(record)), False)

    def test_reject_nontext_or_empty_materialized_reader_name(self):
        for invalid_name in (0, False, None, ""):
            with self.subTest(name=repr(invalid_name)):
                record = selected_cell_record()
                record["actions"][6]["WFWorkflowActionParameters"]["CustomOutputName"] = invalid_name
                record["actions"][7]["WFWorkflowActionParameters"]["WFVariable"] = output("inline-value", invalid_name)
                graph = execute(record)
                self.assertIs(graph.last, False)
                self.assertIs(graph.outputs["inline-value"], False)
                expected_error = ("unnamed authored producer is the inline Count" if invalid_name is None
                                  else "materialized reader name is nonempty Text")
                with self.assertRaisesRegex(AssertionError, expected_error):
                    authored_consumer_value(record, graph)

    def test_reject_wrong_authored_selected_cell(self):
        record = selected_cell_record()
        record["source"] = "getVariable(unrelated)\n"
        graph = execute(record)
        self.assertIs(graph.last, False)
        with self.assertRaises(AssertionError):
            authored_consumer_value(record, graph)

    def test_reject_equal_but_unrelated_presence_producer(self):
        record = selected_cell_record()
        record["actions"].insert(0, action("gettext", WFTextActionText="1",
                                          UUID="other-presence", CustomOutputName="other"))
        record["actions"][3]["WFWorkflowActionParameters"]["WFInput"]["Variable"]["Value"]["OutputUUID"] = "other-presence"
        graph = execute(record)
        self.assertIs(graph.last, False)
        with self.assertRaises(AssertionError):
            authored_consumer_value(record, graph)

    def test_reject_equal_but_unrelated_payload_cell(self):
        record = selected_cell_record()
        record["actions"].insert(0, action("getitemfromlist",
                                          WFInput=[{"has_value": "1", "value": False}],
                                          WFItemSpecifier="Item At Index", WFItemIndex=1,
                                          UUID="other-cell", CustomOutputName="other"))
        record["actions"][4]["WFWorkflowActionParameters"]["WFInput"] = output("other-cell", "other")
        graph = execute(record)
        self.assertIs(graph.last, False)
        with self.assertRaises(AssertionError):
            authored_consumer_value(record, graph)

    def test_reject_equal_wrong_presence_or_payload_field(self):
        for field in ("presence", "payload"):
            with self.subTest(field=field):
                record = selected_cell_record()
                cell = record["actions"][0]["WFWorkflowActionParameters"]["WFInput"][0]
                if field == "presence":
                    cell["other"] = "1"
                    record["actions"][1]["WFWorkflowActionParameters"]["WFDictionaryKey"] = "other"
                else:
                    cell["other"] = False
                    record["actions"][3]["WFWorkflowActionParameters"]["WFDictionaryKey"] = "other"
                graph = execute(record)
                self.assertIs(graph.last, False)
                with self.assertRaises(AssertionError):
                    authored_consumer_value(record, graph)

    def test_reject_changed_presence_condition_and_parameterized_absence(self):
        for fault in ("condition", "absent"):
            with self.subTest(fault=fault):
                record = selected_cell_record(present=False)
                if fault == "condition":
                    record["actions"][2]["WFWorkflowActionParameters"]["WFCondition"] = 5
                else:
                    record["actions"][5]["WFWorkflowActionParameters"]["UUID"] = "not-parameter-free"
                graph = execute(record)
                with self.assertRaises(AssertionError):
                    authored_consumer_value(record, graph)

    def test_reject_unexecuted_or_stale_presence_output(self):
        for fault in ("unexecuted", "stale"):
            with self.subTest(fault=fault):
                record = selected_cell_record()
                graph = execute(record)
                if fault == "unexecuted":
                    graph.executed_indices.remove(1)
                else:
                    graph.outputs["presence"] = "0"
                with self.assertRaises(AssertionError):
                    authored_consumer_value(record, graph)

    def test_reject_unexecuted_or_stale_source_cell(self):
        for fault in ("unexecuted", "stale"):
            with self.subTest(fault=fault):
                record = selected_cell_record()
                graph = execute(record)
                if fault == "unexecuted":
                    graph.executed_indices.remove(0)
                else:
                    graph.outputs["selected-cell"] = {"has_value": "0"}
                with self.assertRaises(AssertionError):
                    authored_consumer_value(record, graph)

    def test_reject_false_execution_history_for_either_arm(self):
        for present in (False, True):
            with self.subTest(present=present):
                record = selected_cell_record(present=present)
                graph = execute(record)
                graph.executed_indices.add(5 if present else 3)
                with self.assertRaises(AssertionError):
                    authored_consumer_value(record, graph)

    def test_reject_stale_inline_result_despite_equal_python_bool_number(self):
        record = selected_cell_record()
        graph = execute(record)
        graph.outputs["inline-value"] = 0
        self.assertIs(graph.last, False)
        with self.assertRaises(AssertionError):
            authored_consumer_value(record, graph)

    def test_legacy_decoder_does_not_override_v2_source_identity(self):
        record = selected_cell_record()
        record["legacy"] = False
        record["actions"].append(action("nothing"))
        graph = execute(record)
        self.assertIsNone(graph.last)
        with self.assertRaises(AssertionError):
            authored_consumer_value(record, graph)


def numeric_terminal_guard_actions(body):
    """Small explicit key-presence/type guard, independent of routes_for."""
    variable = {"WFSerializationType": "WFTextTokenAttachment",
                "Value": {"Type": "Variable", "VariableName": "Repeat Item"}}
    return [
        action("dictionary", WFItems=body, UUID="response", CustomOutputName="response"),
        action("getvalueforkey", WFInput=output("response", "response"),
               WFGetDictionaryValueType="All Keys", UUID="keys", CustomOutputName="keys"),
        action("repeat.each", WFInput=output("keys", "keys"),
               GroupingIdentifier="keys-loop", WFControlFlowMode=0),
        action("conditional", GroupingIdentifier="has-next", WFControlFlowMode=0,
               WFInput={"Type": "Variable", "Variable": variable},
               WFCondition=4, WFConditionalActionString="next"),
        action("getvalueforkey", WFInput=output("response", "response"),
               WFGetDictionaryValueType="Value", WFDictionaryKey="next",
               UUID="marker", CustomOutputName="marker"),
        action("count", Input=output("marker", "marker"), WFCountType="Items",
               UUID="cardinality", CustomOutputName="cardinality"),
        action("conditional", GroupingIdentifier="has-content", WFControlFlowMode=0,
               WFInput={"Type": "Variable", "Variable": output("cardinality", "cardinality")},
               WFCondition=2, WFNumberValue=0),
        action("getitemtype", WFInput=output("marker", "marker"),
               UUID="kind", CustomOutputName="kind"),
        action("conditional", GroupingIdentifier="wrong-kind", WFControlFlowMode=0,
               WFInput={"Type": "Variable", "Variable": output("kind", "kind")},
               WFCondition=5, WFConditionalActionString="Number"),
        action("alert", WFAlertActionMessage="PAGINATE_NEXT_NUMBER_REQUIRED"),
        action("exit"),
        action("conditional", GroupingIdentifier="wrong-kind", WFControlFlowMode=2),
        action("conditional", GroupingIdentifier="has-content", WFControlFlowMode=2),
        action("conditional", GroupingIdentifier="has-next", WFControlFlowMode=2),
        action("repeat.each", GroupingIdentifier="keys-loop", WFControlFlowMode=2),
    ]


class NumericTerminalFixtureControls(unittest.TestCase):
    def test_numeric_terminal_uses_missing_key_under_every_original_mode(self):
        for mode in ("page", "offset"):
            for kind in ("dictionary", "number", "text", "bool"):
                for options in SELECTOR_MODES:
                    with self.subTest(mode=mode, kind=kind, options=options):
                        routes, requests, values = routes_for(kind, mode)
                        first, terminal = routes[requests[0]][1], routes[requests[-1]][1]
                        self.assertEqual(first["next"], 2)
                        self.assertIs(type(first["next"]), int)
                        self.assertEqual(first["items"] + terminal["items"], values)
                        graph = SelectorGraph(numeric_terminal_guard_actions(terminal), {}, **options)
                        graph.execute()
                        self.assertNotIn(4, graph.executed_indices)
                        self.assertNotIn("next", graph.lookup_keys)
                        self.assertIsNone(graph.alert)

    def test_old_empty_text_terminal_reaches_unchanged_numeric_guard(self):
        for mode in ("page", "offset"):
            for options in SELECTOR_MODES:
                with self.subTest(mode=mode, options=options):
                    routes, requests, _ = routes_for(mode=mode)
                    terminal = copy.deepcopy(routes[requests[-1]][1])
                    terminal["next"] = ""
                    graph = SelectorGraph(numeric_terminal_guard_actions(terminal), {}, **options)
                    if options["empty_items"] == 1:
                        with self.assertRaisesRegex(NativeAbort, "PAGINATE_NEXT_NUMBER_REQUIRED"):
                            graph.execute()
                    else:
                        graph.execute()
                        self.assertIsNone(graph.alert)

    def test_url_and_cursor_keep_their_original_empty_text_terminal(self):
        for mode in ("url", "cursor"):
            for kind in ("dictionary", "number", "text", "bool"):
                with self.subTest(mode=mode, kind=kind):
                    routes, requests, values = routes_for(kind, mode)
                    self.assertEqual(routes[requests[-1]], (200, {"items": values[2:], "next": ""}))
                    marker = "n2" if mode == "cursor" else "https://example.invalid/pages/two.json"
                    self.assertEqual(routes[requests[0]], (200, {"items": values[:2], "next": marker}))


if __name__ == "__main__":
    unittest.main()
