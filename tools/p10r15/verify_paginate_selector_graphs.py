#!/usr/bin/env python3
"""Bounded model of original emitted typed-selector graphs, not native evidence.

The existing ComplexGraph owns value cells, typed Dictionary/Array fields,
cache actions, numeric/Boolean conversions and its 20,000-step/1,000-item caps.
This explicitly new adapter adds original pagination GET/marker actions on
in-memory routes, actual nested-repeat aliases and deterministic Menu choices.
No network, compiler, native action, Shortcut import or source transformation occurs.
HTTP status handling, File provenance and native persistence remain separate.
"""
from pathlib import Path
import base64
import copy
import hashlib
import json
import math
import re
import sys
import urllib.parse

from verify_cache_graphs import NativeAbort, number, text
from verify_cache_complex_graphs import (
    ComplexGraph, cached_value, json_text, native_carrier_contract,
    typed_equal, validate_native_carriers,
)
from verify_cache_presence_graphs import MODES, metadata, node as presence_node
from verify_paginate_callback_lifecycle import RouteModel

# Keep all three existing cache adversaries. The additional explicit variant
# separates Boolean/Number categories while retaining singleton collapse and
# empty-Text cardinality, so typed numeric input reaches the new selector under
# those container adversaries as well. Category aliasing must still stop before
# the first GET, exactly as the original paginator requires.
SELECTOR_MODES = (*MODES, {**MODES[1], "alias_bool": False})


VALUE_CASES = (
    "dictionary_input", "text_input", "number_input", "bool_input", "false",
    "zero", "empty_text", "none", "empty_list", "one_list", "nested_list",
    "map_list", "cell_lookalike", "false_or_none", "none_or_false",
    "number_or_text", "menu_presence", "captured_snapshot", "outer_shadow", "empty_map",
)
EXPECTED_TESTS = {
    f"TestP15PaginateTypedSelectorValues/{name}/legacy={legacy}/{profile}"
    for name in VALUE_CASES for legacy in ("false", "true")
    for profile in ("debug", "release")
} | {
    f"TestP15PaginateTypedSelectorModesAndCaps/{mode}/{cap}/legacy={legacy}"
    for mode in ("url", "cursor", "page", "offset")
    for cap in ("bounded", "zero_pages", "zero_items", "one_item")
    for legacy in ("false", "true")
} | {
    f"TestP15PaginateTypedSelectorConsumers/{name}/legacy={legacy}"
    for name in ("index_presence", "range", "foreach_presence", "alias", "annotation")
    for legacy in ("false", "true") if name != "annotation" or legacy == "false"
} | {
    f"TestP15PaginateTypedSelectorNestedLoops/nested={nested}/legacy={legacy}"
    for nested in ("false", "true") for legacy in ("false", "true")
} | {
    f"TestP15PaginateTypedSelectorCache/ttl={ttl}/legacy={legacy}"
    for ttl in (0, 300) for legacy in ("false", "true")
} | {
    f"TestP15PaginateTypedSelectorIntegratedCache/ttl={ttl}/{case}/legacy={legacy}"
    for ttl in (0, 300)
    for case, legacy in (("annotated_numbers", "false"), ("alias_chain_numbers", "false"),
                         ("branch_alias_numbers", "false"), ("legacy_alias_numbers", "true"),
                         ("legacy_branch_alias_numbers", "true"))
} | {
    f"TestP15PaginateTypedSelectorOptionalCache/ttl={ttl}/{case}/legacy={legacy}"
    for ttl in (0, 300)
    for case, legacy in (("annotated_optional", "false"), ("alias_optional", "false"),
                         ("branch_optional", "false"), ("legacy_alias_optional", "true"),
                         ("legacy_branch_optional", "true"), ("widen_present_bool", "false"))
}


def params(action):
    value = action.get("WFWorkflowActionParameters")
    if value is None:
        return {}
    assert type(value) is dict
    return value


def name(action):
    value = action["WFWorkflowActionIdentifier"]
    assert value.startswith("is.workflow.actions.")
    return value.removeprefix("is.workflow.actions.")


class SelectorGraph(ComplexGraph):
    def __init__(self, actions, routes, storage=None, clock=(1100, 1110), **mode):
        super().__init__(actions, storage, clock=clock, **mode)
        self.server = RouteModel(routes)
        self.depth = 0
        self.entries = []
        self.appends = []
        self.variable_reads = []
        self.menu_visits = 0
        self.menu_choices = []
        self.alert = None
        self.last_count_input = None
        self.executed_indices = set()
        self.terminal_getter_reads = []

    def comparison(self, p):
        if p["WFCondition"] == 100:
            assert type(p["WFCondition"]) is int
            assert "WFNumberValue" not in p and "WFConditionalActionString" not in p, "unary presence condition has no right operand"
            value = self.resolve(p["WFInput"])
            # Native Any is content presence, not Python truthiness. Retain the
            # existing Items/empty-Text adversaries; False and zero are content.
            count = 0 if value is None else len(value) if isinstance(value, list) else self.empty_items if value == "" else 1
            return count > 0
        if "WFNumberValue" in p:
            return super().comparison(p)
        # Retain the original paginator's case-insensitive Text adversary.
        # Authored URL/key identity is proved by its hash guards, not by this
        # convenient comparator. Presence flags remain exact Text 0/1.
        left = text(self.resolve(p["WFInput"])).casefold()
        right = text(self.resolve(p["WFConditionalActionString"])).casefold()
        return {0: lambda: left < right, 1: lambda: left <= right,
                2: lambda: left > right, 3: lambda: left >= right,
                4: lambda: left == right, 5: lambda: left != right,
                8: lambda: left.startswith(right), 99: lambda: right in left}[p["WFCondition"]]()

    def tick(self):
        self.steps += 1
        assert self.steps <= 20000, "original graph step cap"

    def result(self, p, value):
        self.last = value
        if p.get("UUID"):
            self.outputs[p["UUID"]] = value

    def execute(self, start=0, end=None):
        end = len(self.a) if end is None else end
        i = start
        while i < end:
            action = self.a[i]
            p, kind = params(action), name(action)
            if p.get("WFControlFlowMode") == 0:
                self.tick()
                close = self.ends[i]
                if kind == "conditional":
                    alternate = self.elses.get(i, close)
                    if self.comparison(p):
                        self.execute(i + 1, alternate)
                    elif alternate != close:
                        self.execute(alternate + 1, close)
                elif kind in ("repeat.each", "repeat.count"):
                    if kind == "repeat.each":
                        items = self.sequence(self.resolve(p["WFInput"]))
                    else:
                        count = number(self.resolve(p["WFRepeatCount"]))
                        assert count == int(count) and 0 <= count <= 1000
                        items = list(range(1, int(count) + 1))
                    assert len(items) <= 1000, "original graph item cap"
                    self.depth += 1
                    suffix = "" if self.depth == 1 else " " + str(self.depth)
                    keys = (("Repeat Item" + suffix, "Repeat Index" + suffix)
                            if kind == "repeat.each" else ("Repeat Index" + suffix,))
                    old = {key: (key in self.variables, self.variables.get(key)) for key in keys}
                    try:
                        for index, item in enumerate(items, 1):
                            if kind == "repeat.each":
                                self.variables[keys[0]] = item
                            self.variables[keys[-1]] = index
                            self.execute(i + 1, close)
                    finally:
                        for key, (existed, value) in old.items():
                            if existed:
                                self.variables[key] = value
                            else:
                                self.variables.pop(key, None)
                        self.depth -= 1
                elif kind == "choosefrommenu":
                    group = p["GroupingIdentifier"]
                    cases = [j for j in range(i + 1, close)
                             if params(self.a[j]).get("GroupingIdentifier") == group
                             and params(self.a[j]).get("WFControlFlowMode") == 1]
                    assert len(cases) == 2
                    chosen = self.menu_visits % 2
                    self.menu_visits += 1
                    self.menu_choices.append(chosen)
                    boundary = cases[chosen + 1] if chosen + 1 < len(cases) else close
                    self.execute(cases[chosen] + 1, boundary)
                else:
                    raise AssertionError(("unknown control", kind))
                self.result(params(self.a[close]), self.last)
                self.executed_indices.update((i, close))
                i = close + 1
                continue
            handled = True
            if kind == "downloadurl":
                assert set(p) <= {"WFURL", "WFHTTPMethod", "WFHTTPHeaders", "UUID", "CustomOutputName"}
                assert p["WFHTTPMethod"] == "GET"
                raw = p.get("WFHTTPHeaders")
                headers = {} if raw is None or raw == {"WFSerializationType": "WFDictionaryFieldValue", "Value": {}} else self.resolve(raw)
                assert type(headers) is dict
                _, body = self.server.request(text(self.resolve(p["WFURL"])), headers)
                value = body if type(body) is str else json_text(body)
            elif kind == "appendvariable":
                incoming = self.resolve(p["WFInput"]) if "WFInput" in p else self.last
                current = self.sequence(self.variables[p["WFVariableName"]])
                current.extend(self.sequence(incoming))
                self.variables[p["WFVariableName"]] = current
                value = current
                if p["WFVariableName"].endswith("_results"):
                    self.appends.append((p["WFVariableName"], copy.deepcopy(incoming)))
            elif kind == "urlencode":
                assert set(p) - {"UUID", "CustomOutputName"} == {"WFInput", "WFEncodeMode"}
                incoming = text(self.resolve(p["WFInput"]))
                if p["WFEncodeMode"] == "Encode":
                    value = urllib.parse.quote(incoming, safe="-._~", encoding="utf-8", errors="strict")
                else:
                    assert p["WFEncodeMode"] == "Decode"
                    value = urllib.parse.unquote(incoming, encoding="utf-8", errors="strict")
            elif kind == "round":
                assert set(p) - {"UUID", "CustomOutputName"} == {"WFInput", "WFRoundTo", "WFRoundMode"}
                assert p["WFRoundTo"] == "Ones Place" and p["WFRoundMode"] == "Normal"
                value = math.floor(number(self.resolve(p["WFInput"])) + 0.5)
            elif kind == "getitemfromlist" and p["WFItemSpecifier"] == "Items in Range":
                items = self.sequence(self.resolve(p["WFInput"]))
                first, last = number(self.resolve(p["WFItemRangeStart"])), number(self.resolve(p["WFItemRangeEnd"]))
                if first != int(first) or last != int(last) or not 1 <= first <= last <= len(items):
                    raise NativeAbort("native range outside content")
                value = self.collapse(items[int(first) - 1:int(last)])
            elif kind == "delay":
                assert number(self.resolve(p["WFDelayTime"])) == 0
                value = None
            elif kind == "alert":
                self.alert = p.get("WFAlertActionMessage")
                value = None
            elif kind == "exit":
                raise NativeAbort(self.alert or "original native stop")
            else:
                handled = False
            if handled:
                self.tick()
                self.result(p, value)
            else:
                if kind == "count":
                    self.last_count_input = copy.deepcopy(self.resolve(p["Input"]))
                # All cache/value/Dictionary/Array/JSON/reference semantics and
                # their failure behavior stay in the qualified original model.
                super().execute(i, i + 1)
            if kind == "getvariable" and str(p.get("CustomOutputName", "")).endswith("_selector_input"):
                self.entries.append((p["CustomOutputName"], copy.deepcopy(self.last), self.depth))
            if kind == "getvariable":
                self.variable_reads.append((len(self.entries), copy.deepcopy(self.last)))
                if i >= len(self.a) - 2:
                    self.terminal_getter_reads.append((i, copy.deepcopy(self.last), self.depth))
            self.executed_indices.add(i)
            if kind == "output":
                return self.last
            i += 1
        return self.last


def authored_consumer_value(record, graph):
    """Observe the authored final getter while retaining the real MainVoid tail."""
    actions = record["actions"]
    assert graph.a == actions and type(record["legacy"]) is bool
    assert actions, "original authored consumer graph is empty"
    index = len(actions) - 1
    if not record["legacy"]:
        assert name(actions[index]) == "nothing" and params(actions[index]) == {}, "V2 main must end in parameter-free Nothing"
        assert index in graph.executed_indices and graph.last is None, "V2 final Nothing must really execute"
        index -= 1
    assert index >= 0 and name(actions[index]) == "getvariable", "authored consumer is the exact terminal getter"
    getter = params(actions[index])
    assert "WFVariable" in getter and set(getter) <= {"WFVariable", "UUID", "CustomOutputName"}
    assert type(record["source"]) is str, "original authored fixture source is Text"
    lines = [line.strip() for line in record["source"].splitlines() if line.strip()]
    assert lines, "original authored fixture source is empty"
    source = re.fullmatch(r"getVariable\((?:count\((?P<count>@?[A-Za-z_][A-Za-z0-9_]*)\)|(?P<direct>@?[A-Za-z_][A-Za-z0-9_]*))\)", lines[-1])
    assert source, "original fixture must end in its authored getVariable consumer"
    authored = source.group("count") or source.group("direct")
    assert not authored.startswith("@") or record["legacy"]
    authored = authored.removeprefix("@")

    def bind_reference(raw, before, expected_name=None):
        assert type(raw) is dict and set(raw) == {"Value", "WFSerializationType"}
        assert raw["WFSerializationType"] == "WFTextTokenAttachment"
        ref = raw["Value"]
        assert type(ref) is dict
        if ref.get("Type") == "ActionOutput":
            assert set(ref) == {"Type", "OutputUUID", "OutputName"}
            matches = [i for i, action in enumerate(actions) if params(action).get("UUID") == ref["OutputUUID"]]
            assert len(matches) == 1 and matches[0] < before, "authored consumer has one real prior producer"
            producer = matches[0]
            assert producer in graph.executed_indices and ref["OutputUUID"] in graph.outputs, "authored producer really executed"
            output_name = params(actions[producer]).get("CustomOutputName")
            if output_name is None:
                assert name(actions[producer]) == "count", "unnamed authored producer is the inline Count"
                output_name = "Count"
            assert ref["OutputName"] == output_name, "authored reference preserves its producer name"
            if expected_name is not None:
                if record["legacy"] and source.group("direct") and before == index and output_name != expected_name:
                    bind_legacy_selected_read(producer, before, expected_name)
                else:
                    assert output_name == expected_name, "consumer reference is bound to its source identifier"
            return producer
        assert ref.get("Type") == "Variable" and set(ref) == {"Type", "VariableName"}
        assert expected_name is not None and ref["VariableName"] == expected_name
        writes = [i for i in graph.executed_indices if i < before
                  and name(actions[i]) in ("setvariable", "appendvariable")
                  and params(actions[i]).get("WFVariableName") == expected_name]
        assert writes and expected_name in graph.variables, "authored mutable variable has a real executed writer"
        return None


    def bind_legacy_selected_read(producer, before, expected_name):
        # The Legacy selected-cell reader materializes its conditional result
        # before the authored getter. Prove that complete original decode chain;
        # a generated-looking name alone is never authority for another value.
        assert record["legacy"] and producer == before - 1 and producer >= 5
        first = producer - 5
        chain = actions[first:producer + 1]
        assert [name(action) for action in chain] == [
            "getvalueforkey", "conditional", "getvalueforkey",
            "conditional", "nothing", "conditional",
        ], "authored Legacy consumer has the exact selected-cell reader"
        presence, start, payload, alternate, absent, finish = map(params, chain)
        assert set(presence) == {"UUID", "WFDictionaryKey", "WFGetDictionaryValueType", "WFInput"}
        assert presence["WFDictionaryKey"] == "has_value" and presence["WFGetDictionaryValueType"] == "Value"
        bind_reference(presence["WFInput"], first, expected_name)
        presence_id = presence["UUID"]
        assert type(presence_id) is str and presence_id
        assert [i for i, action in enumerate(actions) if params(action).get("UUID") == presence_id] == [first]
        group = start.get("GroupingIdentifier")
        assert type(group) is str and group
        assert start == {
            "GroupingIdentifier": group, "WFControlFlowMode": 0, "WFCondition": 4,
            "WFConditionalActionString": "1", "WFConditionalLegacyComparisonBehavior": True,
            "WFInput": {"Type": "Variable", "Variable": {
                "WFSerializationType": "WFTextTokenAttachment",
                "Value": {"Type": "ActionOutput", "OutputUUID": presence_id},
            }},
        }, "selected-cell presence reads its exact real producer"
        assert type(start["WFCondition"]) is int and type(start["WFControlFlowMode"]) is int
        assert start["WFConditionalLegacyComparisonBehavior"] is True
        assert payload == {"WFDictionaryKey": "value", "WFGetDictionaryValueType": "Value",
                           "WFInput": presence["WFInput"]}, "present payload belongs to the same source cell"
        assert alternate == {"GroupingIdentifier": group, "WFControlFlowMode": 1}
        assert type(alternate["WFControlFlowMode"]) is int
        assert absent == {}, "absent selected cell executes parameter-free Nothing"
        assert set(finish) == {"GroupingIdentifier", "WFControlFlowMode", "UUID", "CustomOutputName"}
        assert type(finish["CustomOutputName"]) is str and finish["CustomOutputName"], "materialized reader name is nonempty Text"
        assert finish["GroupingIdentifier"] == group and type(finish["WFControlFlowMode"]) is int and finish["WFControlFlowMode"] == 2
        assert graph.ends.get(first + 1) == producer and graph.elses.get(first + 1) == first + 3
        assert {first, first + 1, producer} <= graph.executed_indices
        assert presence_id in graph.outputs, "selected-cell presence really executed"
        cell = graph.resolve(presence["WFInput"])
        assert type(cell) is dict and type(cell.get("has_value")) is str and cell["has_value"] in ("0", "1")
        observed_presence = graph.outputs[presence_id]
        assert type(observed_presence) is str and observed_presence == cell["has_value"], "presence output is not stale"
        present = observed_presence == "1"
        assert (first + 2 in graph.executed_indices) is present
        assert (first + 4 in graph.executed_indices) is not present
        if present:
            assert "value" in cell
        expected = cell["value"] if present else None
        observed = graph.outputs[finish["UUID"]]
        assert type(observed) is type(expected) and observed == expected, "decode result preserves the selected payload or real absence"

    if source.group("count") is not None:
        producer = bind_reference(getter["WFVariable"], index)
        assert producer is not None and name(actions[producer]) == "count"
        count = params(actions[producer])
        assert count.get("WFCountType", "Items") == "Items"
        bind_reference(count["Input"], producer, authored)
    else:
        bind_reference(getter["WFVariable"], index, authored)
    reads = [entry for entry in graph.terminal_getter_reads if entry[0] == index]
    assert len(reads) == 1 and reads[0][2] == 0, "observe this exact authored getter once at top level"
    value = reads[0][1]
    resolved = graph.resolve(getter["WFVariable"])
    assert type(value) is type(resolved) and value == resolved, "observed getter agrees with its actual producer"
    if record["legacy"]:
        assert type(graph.last) is type(value) and graph.last == value, "Legacy keeps its actual terminal result"
    return value


def routes_for(kind="dictionary", mode="url"):
    values = {"dictionary": [{"id": 0}, {"id": 1}, {"id": 2}],
              "number": [0, 1, 2], "text": ["alpha", "β", "tail"],
              "bool": [False, True, False]}[kind]
    initial, next_path, marker = "/pages/one.json", "/pages/two.json", "https://example.invalid/pages/two.json"
    if mode == "cursor":
        next_path, marker = "/pages/one.json?cursor=n2", "n2"
    elif mode == "page":
        initial, next_path, marker = "/pages/one.json?page=1", "/pages/one.json?page=2", 2
    elif mode == "offset":
        initial, next_path, marker = "/pages/one.json?offset=0", "/pages/one.json?offset=2", 2
    # Numeric markers stop on the original missing-key branch. Empty Text is
    # a cursor/URL terminal fixture, never a Number in the existing adversaries.
    terminal = {"items": values[2:]}
    if mode not in ("page", "offset"):
        terminal["next"] = ""
    return {initial: (200, {"items": values[:2], "next": marker}),
            next_path: (200, terminal)}, [initial, next_path], values


def cell_equal(actual, kind, expected):
    metadata(actual, kind, kind != "none")
    if kind in ("none", "null"):
        return
    value = actual["value"]
    if kind == "list":
        assert type(value) is list and len(value) == len(expected), ("nested exact Array", value, expected)
        for item, (child_kind, child_value, stored_cell) in zip(value, expected):
            if stored_cell:
                cell_equal(item, child_kind, child_value)
            else:
                typed_equal(child_kind, item, child_value)
    elif kind == "map":
        assert type(value) is dict and set(value) == set(expected), ("exact user Dictionary", value, expected)
        for key, (child_kind, child_value) in expected.items():
            typed_equal(child_kind, value[key], child_value)
    else:
        typed_equal(kind, value, expected)


def expected_values(case, native):
    scalar = {"false": ("bool", False), "zero": ("number", 0),
              "empty_text": ("text", ""), "none": ("none", None),
              "empty_list": ("list", []), "empty_map": ("map", {}), "one_list": ("list", [("bool", False, False)]),
              "nested_list": ("list", [("list", [], True),
                  ("list", [("number", 0, False), ("number", 2, False)], True), ("list", [], True)]),
              "map_list": ("map", {"empty": ("list<bool>", []), "values": ("list<bool>", [False, True])}),
              "cell_lookalike": ("map", {"_cherri_value_cell_v1": ("text", "1"),
                  "kind": ("text", "none"), "has_value": ("text", "0")})}
    if case in scalar:
        return [scalar[case]] * 3
    if case == "dictionary_input":
        return [("map", {"id": ("number", row["id"])}) for row in native]
    if case in ("text_input", "number_input", "bool_input"):
        return [(case.split("_", 1)[0], value) for value in native]
    if case in ("false_or_none", "menu_presence"):
        return [("bool", False), ("none", None), ("bool", False)]
    if case == "none_or_false":
        return [("none", None), ("bool", False), ("none", None)]
    if case == "number_or_text":
        return [("text", ""), ("number", 0), ("text", "")]
    assert case in ("captured_snapshot", "outer_shadow")
    return [("number", value) for value in (0, 1, 2)]


def retained_results(graph):
    values = [(key, value) for key, value in graph.variables.items() if key.startswith("__cherri_paginate_") and key.endswith("_results")]
    assert values, "original result variable missing"
    # The outer paginator initializes before a nested one. Python's insertion
    # order here reflects actual emitted Set Variable execution, not source AST.
    return graph.sequence(values[0][1])

def check_optional_cache(record, graph, routes, requests, mode, case, expected):
    """New Optional selector/cache seam; the existing scalar cache path is exact."""
    ttl = int(case.split("=", 1)[1])
    assert graph.effects == 1
    if ttl == 0:
        assert graph.reads == graph.writes == 0 and not graph.storage
        return []
    assert graph.reads == graph.writes == 1 and len(graph.storage) == 1
    slot, archived = next(iter(graph.storage.items()))
    envelope = json.loads(archived)
    tag = "list<value-cell<optional<bool>>>"
    namespace = "cherri.cache.v2.local." + hashlib.sha256(tag.encode()).hexdigest() + "." + hashlib.sha256(b"typed-selector").hexdigest()
    assert slot == ("shortcut-A", namespace)
    assert set(envelope) == {"version", "typeTag", "created", "expires", "ttl", "namespace", "value"}
    assert all(type(value) is str for value in envelope.values())
    assert envelope["version"] == "2" and envelope["typeTag"] == tag and envelope["namespace"] == namespace
    cold = [value for _, value in expected]
    checks = []
    for label, values, now, miss, old_tag in (
            ("saved_hit", cold, 1111, False, False),
            ("independent_hit", [None, False, True], 1111, False, False),
            ("expiry", [None, False, True], 1500, True, False),
            ("old_layout_miss", [None, False, True], 1111, True, True)):
        independent = copy.deepcopy(envelope)
        if label != "saved_hit":
            selected_tag = "list<optional<bool>>" if old_tag else tag
            independent["typeTag"] = selected_tag
            children = [base64.b64encode(presence_node("optional<bool>", value, mode["compact_numbers"]).encode()).decode() for value in values]
            independent["value"] = "c2|" + selected_tag + "|3|c:" + ";".join(children)
        warm = SelectorGraph(copy.deepcopy(record["actions"]), routes, {slot: json_text(independent)}, clock=(now, now + 10), **mode)
        warm.execute()
        assert (warm.effects, warm.reads, warm.writes) == (int(miss), 1, int(miss))
        assert warm.server.requests == (requests if miss else []) and len(warm.entries) == (3 if miss else 0)
        assert len(warm.appends) == (3 if miss else 0)
        actual = warm.last_count_input
        assert type(actual) is list and len(actual) == 3 and authored_consumer_value(record, warm) == 3
        for cell, value in zip(actual, cold if miss else values):
            cell_equal(cell, "none" if value is None else "bool", value)
        checks.append({"scenario": label, "entries": len(warm.entries), "requests": warm.server.requests,
                       "body": warm.effects, "reads": warm.reads, "writes": warm.writes, "steps": warm.steps})
    return checks


def run_record(record, mode):
    test = record["test"]
    assert test in EXPECTED_TESTS and not record.get("error"), record.get("error")
    assert record["legacy"] is ("legacy=true" in test)
    assert record["profile"] == ("release" if test.endswith("/release") else "debug")
    actions = record["actions"]
    validate_native_carriers(actions)
    parts = test.split("/")
    parent, case = parts[0], parts[1]
    kind, mode_name = "dictionary", "url"
    if parent.endswith("Values"):
        kind = case.split("_", 1)[0] if case.endswith("_input") else "number" if case in ("false_or_none", "none_or_false", "number_or_text", "outer_shadow") else "dictionary"
    elif parent.endswith(("Consumers", "NestedLoops", "Cache")):
        kind = "number"
    elif parent.endswith("ModesAndCaps"):
        mode_name = case
    routes, requests, native = routes_for(kind, mode_name)
    if parent.endswith("NestedLoops") and case == "nested=true":
        routes["/nested/one.json"] = (200, {"items": [7, 8], "next": ""})
        requests = ["/pages/one.json", "/nested/one.json", "/nested/one.json", "/pages/two.json", "/nested/one.json"]
    if parent.endswith("ModesAndCaps"):
        if parts[2] in ("zero_pages", "zero_items"):
            requests = []
        elif parts[2] == "one_item":
            requests = requests[:1]
    graph = SelectorGraph(copy.deepcopy(actions), routes, **mode)
    if kind in ("number", "bool") and mode["alias_bool"]:
        try:
            graph.execute()
        except NativeAbort as error:
            assert str(error) == "PAGINATE_" + kind.upper() + "_TYPE_UNAVAILABLE"
        else:
            raise AssertionError("original ambiguous-category preflight was bypassed")
        assert not graph.server.requests and not graph.entries and not graph.appends and graph.writes == 0
        return [{"scenario": "original_category_unavailable", "requests": [], "entries": 0,
                 "guard": graph.alert, "steps": graph.steps}]
    graph.execute()
    consumer = authored_consumer_value(record, graph)
    assert graph.server.requests == requests, ("original GET targets/order/caps", test, graph.server.requests, requests)
    assert all(headers == {} for headers in graph.server.request_headers)
    if parent.endswith("Values"):
        expected = expected_values(case, native)
    elif parent.endswith("ModesAndCaps"):
        expected = [] if not requests else [("bool", False)] * (1 if parts[2] == "one_item" else 3)
    elif parent.endswith("Consumers"):
        expected = expected_values("false_or_none", native)
    elif parent.endswith("NestedLoops"):
        expected = [("number", value) for value in native]
        if case == "nested=true":
            expected = [("list", [("number", 7, True), ("number", 8, True)])] * 3
    elif parent.endswith("OptionalCache"):
        expected = [("bool", False)] * 3 if parts[2] == "widen_present_bool" else expected_values("false_or_none", native)
    else:
        assert parent.endswith("Cache")
        expected = [("number", value) for value in native]
    actual = retained_results(graph)
    assert type(actual) is list and len(actual) == len(expected), ("one result per item", actual, expected)
    for value, (tag, want) in zip(actual, expected):
        cell_equal(value, tag, want)
    entry_count = 9 if parent.endswith("NestedLoops") and case == "nested=true" else len(expected)
    assert len(graph.entries) == entry_count and len(graph.appends) == entry_count, ("exact lazy body/appends", len(graph.entries), len(graph.appends), entry_count)
    if parent.endswith("Values") and case == "captured_snapshot":
        assert graph.variables["visits"] == 3 and graph.variables["observed"] == 3
    if parent.endswith("Values") and case == "outer_shadow":
        assert (3, "OUTER_SELECTOR_VALUE") in graph.variable_reads, "outer parameter shadow was not restored after traversal"
    if parent.endswith("NestedLoops"):
        assert graph.variables["observed"] == (12 if case == "nested=true" else 6), "authored nested loop effects/depth"
    if parent.endswith("Consumers"):
        if case in ("index_presence", "foreach_presence"):
            assert consumer == 2 and graph.variables["observed"] == 2
        elif case == "range":
            assert consumer == 2 and len(graph.last_count_input) == 2
            for value, (tag, want) in zip(graph.last_count_input, expected[1:]):
                cell_equal(value, tag, want)
        elif case == "annotation":
            assert consumer == 1 and graph.variables["observed"] == 1
        else:
            typed_equal("bool", consumer, False)
    else:
        assert consumer == len(expected), ("logical result count", consumer, len(expected))
    checks = [{"scenario": "cold", "entries": len(graph.entries), "requests": graph.server.requests,
               "steps": graph.steps, "results": len(expected)}]
    if parent.endswith("OptionalCache"):
        checks.extend(check_optional_cache(record, graph, routes, requests, mode, case, expected))
        return checks
    if parent.endswith("Cache"):
        ttl = int(case.split("=", 1)[1])
        assert graph.effects == 1
        if ttl == 0:
            assert graph.reads == graph.writes == 0 and not graph.storage
        else:
            assert graph.reads == graph.writes == 1 and len(graph.storage) == 1
            slot, archived = next(iter(graph.storage.items()))
            envelope = json.loads(archived)
            tag = "list<value-cell<number>>"
            namespace = "cherri.cache.v2.local." + hashlib.sha256(tag.encode()).hexdigest() + "." + hashlib.sha256(b"typed-selector").hexdigest()
            assert slot == ("shortcut-A", namespace)
            assert set(envelope) == {"version", "typeTag", "created", "expires", "ttl", "namespace", "value"}
            assert all(type(value) is str for value in envelope.values())
            assert envelope["version"] == "2" and envelope["typeTag"] == tag and envelope["namespace"] == namespace
            for label, values, now, miss, old_tag in (("saved_hit", [0, 1, 2], 1111, False, False),
                  ("independent_hit", [7, 0, -2.5], 1111, False, False),
                  ("expiry", [7, 0, -2.5], 1500, True, False),
                  ("old_layout_miss", [7, 0, -2.5], 1111, True, True)):
                independent = copy.deepcopy(envelope)
                if label != "saved_hit":
                    child = lambda value: base64.b64encode(("c2|number|1|n:" + json_text(float(value), mode["compact_numbers"])).encode()).decode()
                    selected_tag = "list<number>" if old_tag else tag
                    independent["typeTag"] = selected_tag
                    independent["value"] = "c2|" + selected_tag + "|3|c:" + ";".join(child(value) for value in values)
                warm = SelectorGraph(copy.deepcopy(actions), routes, {slot: json_text(independent)}, clock=(now, now + 10), **mode)
                warm.execute()
                assert authored_consumer_value(record, warm) == 3
                assert (warm.effects, warm.reads, warm.writes) == (int(miss), 1, int(miss))
                assert warm.server.requests == (requests if miss else []) and len(warm.entries) == (3 if miss else 0)
                actual_cached = warm.last_count_input
                assert type(actual_cached) is list and len(actual_cached) == 3
                for value, want in zip(actual_cached, [0, 1, 2] if miss else values):
                    cell_equal(value, "number", want)
                checks.append({"scenario": label, "entries": len(warm.entries), "requests": warm.server.requests,
                               "body": warm.effects, "reads": warm.reads, "writes": warm.writes, "steps": warm.steps})
    return checks


def replace_text(value, old, new):
    if value == old:
        return new
    if type(value) is dict:
        return {key: replace_text(child, old, new) for key, child in value.items()}
    if type(value) is list:
        return [replace_text(child, old, new) for child in value]
    return value


def corrupt_cell(actions, field):
    for action in actions:
        if name(action) != "dictionary":
            continue
        p = params(action)
        rows = p.get("WFItems", {}).get("Value", {}).get("WFDictionaryFieldValueItems", [])
        def literal(raw):
            if type(raw) is str:
                return raw
            body = raw.get("Value", {}) if type(raw) is dict else {}
            return body.get("string") if type(body) is dict and not body.get("attachmentsByRange") else body if type(body) is str else None
        by_key = {literal(row["WFKey"]): row for row in rows}
        if "_cherri_value_cell_v1" not in by_key or literal(by_key["kind"]["WFValue"]) != "bool":
            continue
        if field == "missing_payload":
            rows.remove(by_key["value"])
        else:
            key, before, after = ("has_value", "1", "0") if field == "false_became_none" else ("kind", "bool", "number")
            by_key[key]["WFValue"] = replace_text(by_key[key]["WFValue"], before, after)
        return
    raise AssertionError("causal selector cell target absent")


def corrupt_raw_append(actions):
    entry = next(params(action)["WFVariable"] for action in actions
                 if str(params(action).get("CustomOutputName", "")).endswith("_selector_input"))
    append = next(params(action) for action in actions if name(action) == "appendvariable"
                  and str(params(action).get("WFVariableName", "")).endswith("_results"))
    append["WFInput"] = copy.deepcopy(entry)


def corrupt_late_snapshot(actions):
    # Repoint the result payload at a real, already-executed increment producer.
    # This is a valid carrier/reference corruption, not an unresolved UUID test.
    entries = [i for i, action in enumerate(actions)
               if str(params(action).get("CustomOutputName", "")).endswith("_selector_input")]
    assert len(entries) == 1
    increment = None
    for action in actions[entries[0] + 1:]:
        p = params(action)
        if name(action) == "math" and p.get("UUID") and p.get("WFMathOperation") == "+" and increment is None:
            increment = p
        if name(action) != "dictionary" or increment is None:
            continue
        raw = json.dumps(p, sort_keys=True)
        if "_cherri_value_cell_v1" not in raw:
            continue
        changed = []
        def alter(value):
            if type(value) is dict:
                if value.get("Type") == "ActionOutput":
                    value.clear()
                    value.update({"Type": "ActionOutput", "OutputUUID": increment["UUID"],
                                  "OutputName": increment.get("CustomOutputName", "")})
                    changed.append(True)
                    return
                for child in value.values():
                    alter(child)
            elif type(value) is list:
                for child in value:
                    alter(child)
        alter(p)
        if changed:
            return
    raise AssertionError("actual captured snapshot/reference mutation target absent")


def main(directory):
    records, total = {}, 0
    for path in sorted(Path(directory).glob("*.json")):
        stat = path.stat()
        assert path.is_file() and not path.is_symlink() and stat.st_size <= 8 * 1024 * 1024
        total += stat.st_size
        assert total <= 64 * 1024 * 1024
        raw = path.read_bytes()
        record = json.loads(raw)
        test = record.get("test")
        if test not in EXPECTED_TESTS:
            continue
        assert test not in records, "duplicate actual selector graph"
        records[test] = (path, hashlib.sha256(raw).hexdigest())
    assert set(records) == EXPECTED_TESTS, ("complete original selected graph inventory", sorted(EXPECTED_TESTS - set(records)))
    checks, failures, faults = [], [], []
    for test, (path, digest) in sorted(records.items()):
        raw = path.read_bytes()
        assert hashlib.sha256(raw).hexdigest() == digest
        record = json.loads(raw)
        for mode in SELECTOR_MODES:
            try:
                checks.append({"test": test, "graphSHA256": digest, "mode": mode, "checks": run_record(record, mode)})
            except (AssertionError, NativeAbort, KeyError, ValueError, TypeError, StopIteration) as error:
                failures.append({"test": test, "graphSHA256": digest, "mode": mode, "error": repr(error)})
    for legacy in ("false", "true"):
        for fault in ("missing_payload", "false_became_none", "wrong_kind", "raw_item_append", "late_snapshot"):
            case = "captured_snapshot" if fault == "late_snapshot" else "false"
            test = f"TestP15PaginateTypedSelectorValues/{case}/legacy={legacy}/debug"
            record = json.loads(records[test][0].read_bytes())
            # A causal negative cannot count unless its exact original passes.
            try:
                run_record(record, MODES[1])
                if fault == "raw_item_append":
                    corrupt_raw_append(record["actions"])
                elif fault == "late_snapshot":
                    corrupt_late_snapshot(record["actions"])
                else:
                    corrupt_cell(record["actions"], fault)
                rejected = False
                try:
                    run_record(record, MODES[1])
                except (AssertionError, NativeAbort, KeyError, ValueError, TypeError, StopIteration):
                    rejected = True
                faults.append({"name": fault, "legacy": legacy, "rejected": rejected})
            except (AssertionError, NativeAbort, KeyError, ValueError, TypeError, StopIteration) as error:
                failures.append({"causalFixture": fault, "test": test, "error": repr(error)})
    for legacy, case in (("false", "alias_optional"), ("true", "legacy_alias_optional")):
        for fault in ("false_became_none", "wrong_kind"):
            test = f"TestP15PaginateTypedSelectorOptionalCache/ttl=300/{case}/legacy={legacy}"
            record = json.loads(records[test][0].read_bytes())
            try:
                # This mode permits the original numeric preflight, so a
                # failure must be in real selector/persistence semantics.
                assert not SELECTOR_MODES[0]["alias_bool"]
                run_record(record, SELECTOR_MODES[0])
                corrupt_cell(record["actions"], fault)
                rejected = False
                try:
                    run_record(record, SELECTOR_MODES[0])
                except (AssertionError, NativeAbort, KeyError, ValueError, TypeError, StopIteration):
                    rejected = True
                faults.append({"name": "optional_cache_" + fault, "legacy": legacy, "rejected": rejected})
            except (AssertionError, NativeAbort, KeyError, ValueError, TypeError, StopIteration) as error:
                failures.append({"causalFixture": "optional_cache_" + fault, "test": test, "error": repr(error)})
    okay = not failures and len(faults) == 14 and all(row["rejected"] for row in faults)
    result = {"status": "PASS_MODEL" if okay else "FAIL", "graphs": len(records),
              "modelRuns": len(checks), "checks": checks, "failures": failures, "causalFaults": faults,
              "nativeCarrierMetadataSHA256": native_carrier_contract()[1],
              "nativeRuntimeExecuted": False, "networkRequests": 0,
              "scope": "Actual emitted compiler products under explicit bounded action/route assumptions; no Apple, File, retry, HTTP-status or native persistence acceptance."}
    print(json.dumps(result, ensure_ascii=False, indent=2))
    return 0 if okay else 1


if __name__ == "__main__":
    assert len(sys.argv) == 2
    raise SystemExit(main(sys.argv[1]))
