#!/usr/bin/env python3
"""Check retained actual cache graphs using the existing bounded action model.

This adds authored presence/shape expectations, independent archive inputs and
causal faults. The shared action model and its bounds remain unchanged. A local
Legacy adapter adds ordered Append Variable content and binds the result through
the original captured input and final producer/consumer edges. This remains a
declared action model, not Apple/native persistence evidence.
"""
from pathlib import Path
import copy
import hashlib
import json
import math
import re
import sys
import uuid

from verify_cache_complex_graphs import (
    B64, NUMBER, NULL, ComplexGraph, NativeAbort, b64, cached_value, child,
    deb64, json_text, namespace, native_carrier_contract, number,
    typed_equal as scalar_equal, validate_native_carriers,
)
from verify_cache_complex_faults import (
    body_start, capture_contract, eager_hit_polarity, literal, null_presence,
    name as action_name, params, refs, rows,
)


# These values are authored independently of the compiler's AST/type/codec.
# None below means absent only in an explicitly Optional source position.
CASES = {
    "optional_zero": ("optional<number>", 0),
    "optional_false": ("optional<bool>", False),
    "optional_empty_text": ("optional<text>", ""),
    "optional_none": ("optional<number>", None),
    "optional_empty_list": ("optional<list<number>>", []),
    "optional_one_list": ("optional<list<bool>>", [False]),
    "optional_empty_map": ("optional<map<number>>", {}),
    "optional_null": ("optional<null>", NULL),
    "optional_null_absent": ("optional<null>", None),
    "list_optional": ("list<optional<bool>>", [None, False, True, None]),
    "map_optional": ("map<optional<bool>>", {"missing": None, "false": False}),
    "list_null": ("list<null>", [NULL, NULL]),
    "map_null": ("map<null>", {"present": NULL}),
    "nested_optional": ("list<cell<list<optional<bool>>>>", [[], [None, False, True], []]),
    "nested_map": ("list<cell<list<map<number>>>>", [[{"zero": 0}], [], [{}]]),
    "map_nested": ("map<list<list<number>>>", {"values": [[], [0, 2], []]}),
    "map_optional_list": ("map<optional<list<number>>>", {"missing": None, "empty": [], "one": [0]}),
    "cell_lookalike": ("map<text>", {"_cherri_value_cell_v1": "1", "kind": "none", "has_value": "0"}),
}
LEGACY = {
    "list": ("list<number>", [0, -2.5, 7]),
    "map": ("map<bool>", {"false": False, "true": True}),
    "map_lists": ("map<list<number>>", {"empty": [], "one": [0]}),
    "map_nested": ("map<list<list<number>>>", {"empty": [], "lists": [[], [0], []]}),
    "list_maps": ("list<map<number>>", [{"x": 0}, {}]),
}
PROFILES = ("debug", "release")
EXPECTED_TESTS = {
    "TestP15CachePresenceShapeGraphs/" + name + "/" + profile
    for name in CASES for profile in PROFILES
} | {
    "TestP15CacheLegacyLiteralShapes/" + name + "/" + profile
    for name in LEGACY for profile in PROFILES
} | {
    "TestP15CachePresenceGlobalNamespace/" + profile for profile in PROFILES
} | {
    "TestP15CachePresenceUnusedResult/false", "TestP15CachePresenceUnusedResult/none",
} | {
    "TestP15CachePresenceCapturedSnapshot/ttl=0",
    "TestP15CachePresenceCapturedSnapshot/ttl=300",
}
MODES = (
    {"empty_items": 0, "alias_bool": False, "collapse_one": False,
     "drop_split_empty": False, "compact_numbers": True, "pretty": False},
    {"empty_items": 1, "alias_bool": True, "collapse_one": True,
     "drop_split_empty": True, "compact_numbers": True, "pretty": True},
    {"empty_items": 1, "alias_bool": True, "collapse_one": True,
     "drop_split_empty": True, "compact_numbers": False, "pretty": False},
)


# These are the five original authored Legacy fixtures, independent of the
# compiler's private-name allocator. The exact source join prevents this model
# from accepting an unrelated block merely because its name ends in _result.
LEGACY_LITERALS = {
    "list": "[0,-2.5,7]",
    "map": '{"false":false,"true":true}',
    "map_lists": '{"empty":[],"one":[0]}',
    "map_nested": '{"empty":[],"lists":[[],[0],[]]}',
    "list_maps": '[{"x":0},{}]',
}


def legacy_result_binding(record):
    test = record["test"].split("/")
    assert len(test) == 3 and test[0] == "TestP15CacheLegacyLiteralShapes"
    assert test[1] in LEGACY_LITERALS and test[2] in PROFILES
    assert record["legacy"] is True and record["profile"] == test[2]
    expected_source = (
        '#define name Cache Legacy literal\n#define version 27\n'
        'const cached=cache("P15_COMPLEX_KEY",300,false){\n'
        'text("P15_CACHE_BODY_ONCE")\nyield ' + LEGACY_LITERALS[test[1]] + '\n}\n'
    )
    assert record["source"] == expected_source, "exact authored Legacy source"
    actions = record["actions"]
    capture_contract(record)
    captured = params(actions[0])["WFVariableName"]
    assert re.fullmatch(r"__cherri_block_[0-9a-f]{32}_input", captured)
    prefix = captured[:-len("_input")]
    result = prefix + "_result"
    result_names = {params(action).get("WFVariableName") for action in actions
                    if action_name(action) in ("setvariable", "appendvariable")
                    and re.fullmatch(r"__cherri_block_[0-9a-f]{32}_result",
                                     str(params(action).get("WFVariableName", "")))}
    assert result_names == {result}, ("one source-owned Legacy cache result", result_names)
    assert len(actions) >= 2
    final, consumer = actions[-2:]
    assert action_name(final) == action_name(consumer) == "getvariable"
    output, consumed = params(final), params(consumer)
    assert set(output) == set(consumed) == {"WFVariable", "UUID", "CustomOutputName"}
    assert output["CustomOutputName"] == prefix + "_" + output["UUID"]
    assert output["WFVariable"] == {
        "WFSerializationType": "WFTextTokenAttachment",
        "Value": {"Type": "Variable", "VariableName": result},
    }, "Legacy final snapshot is not the captured call's result"
    assert consumed["CustomOutputName"] == "cached"
    assert consumed["WFVariable"] == {
        "WFSerializationType": "WFTextTokenAttachment",
        "Value": {"Type": "ActionOutput", "OutputUUID": output["UUID"],
                  "OutputName": output["CustomOutputName"]},
    }, "authored cached binding lost its exact final producer"
    prior = {}
    for action in actions:
        p = params(action)
        if action_name(action) == "appendvariable":
            # The retained Apple action metadata declares WFVariableName as a
            # WFVariableFieldParameter and WFInput as a WFVariablePickerParameter.
            # Only the explicit producer-bound form emitted by these fixtures is
            # supported here; no implicit input or guessed Text coercion.
            assert set(p) == {"WFVariableName", "WFInput"}
            assert p["WFVariableName"] == result
            token = p["WFInput"]
            assert type(token) is dict and set(token) == {"Value", "WFSerializationType"}
            assert token["WFSerializationType"] == "WFTextTokenAttachment"
            identity = token["Value"]
            assert type(identity) is dict and set(identity) == {"Type", "OutputUUID", "OutputName"}
            assert identity["Type"] == "ActionOutput" and identity["OutputUUID"] in prior
            assert identity["OutputName"] == prior[identity["OutputUUID"]]
        if p.get("UUID"):
            assert p["UUID"] not in prior, "duplicate Legacy producer"
            prior[p["UUID"]] = p.get("CustomOutputName")
    return {"variable": result, "snapshot": output["UUID"], "consumer": consumed["UUID"]}


class LegacyPresenceGraph(ComplexGraph):
    """Only add the original fixtures' explicit ordered-content append form."""

    def __init__(self, actions, *, result_variable, **options):
        self.result_variable = result_variable
        super().__init__(actions, **options)

    def execute(self, start=0, end=None):
        if end is None:
            end = len(self.a)
        i = start
        while i < end:
            action = self.a[i]
            p = params(action)
            name = action_name(action)
            if name == "appendvariable":
                assert set(p) == {"WFVariableName", "WFInput"}
                variable = p["WFVariableName"]
                assert variable == self.result_variable and variable in self.variables
                incoming = self.resolve(p["WFInput"])
                # Apple documents Add to Variable as ordered content accumulation.
                # Nothing contributes no content, a Dictionary remains one item,
                # and the existing sequence rule handles list/scalar carriers.
                # Allocate a new sequence: a previously captured ActionOutput must
                # not change when this mutable variable receives a later append.
                result = copy.deepcopy(self.sequence(self.variables[variable]) + self.sequence(incoming))
                assert len(result) <= 1000, "original content-item bound"
                self.steps += 1
                assert self.steps <= 20000, "original structural-step bound"
                self.variables[variable] = result
                self.last = result
                i += 1
                continue
            stop = self.ends[i] + 1 if p.get("WFControlFlowMode") == 0 else i + 1
            assert stop <= end, "native group escaped its original frame"
            super().execute(i, stop)
            if name == "output":
                return self.last
            i = stop
        return self.last


def metadata(cell, kind, present):
    assert type(cell) is dict, ("cell is one Dictionary", cell)
    fields = {"_cherri_value_cell_v1", "kind", "has_value"}
    if present and kind != "null":
        fields.add("value")
    assert set(cell) == fields, ("exact cell fields", cell, fields)
    expected = {"_cherri_value_cell_v1": "1", "kind": kind if present else "none",
                "has_value": "1" if present else "0"}
    for key, value in expected.items():
        assert type(cell[key]) is str and cell[key] == value, ("exact Text metadata", key, cell)


def equal(kind, actual, expected, restored=False):
    if kind.startswith("optional<"):
        inner = child(kind)
        metadata(actual, inner.split("<", 1)[0], expected is not None)
        if expected is not None:
            equal(inner, actual if inner == "null" else actual["value"], expected, restored)
    elif kind.startswith("cell<"):
        inner = child(kind)
        assert inner.startswith("list<")
        metadata(actual, "list", True)
        equal(inner, actual["value"], expected, restored)
    elif kind.startswith("list<"):
        values = [] if actual is None else actual if type(actual) is list else [actual]
        assert len(values) == len(expected), ("exact ordered cardinality", kind, values, expected)
        for value, want in zip(values, expected):
            equal(child(kind), value, want, restored)
    elif kind.startswith("map<"):
        assert type(actual) is dict and set(actual) == set(expected), ("exact Map keys", actual, expected)
        for key, want in expected.items():
            equal(child(kind), actual[key], want, restored)
    else:
        scalar_equal(kind, actual, expected, native_bool=restored)


def node(kind, value, compact=True):
    if kind.startswith("cell<"):
        return node(child(kind), value, compact)
    if kind.startswith("optional<"):
        payload = "p:0" if value is None else "p:1:" + b64(node(child(kind), value, compact))
    elif kind.startswith("list<"):
        records = [b64(node(child(kind), item, compact)) for item in value]
        return "c2|" + kind + "|" + str(len(value)) + "|c:" + ";".join(records)
    elif kind.startswith("map<"):
        records = [b64("k:" + key) + "." + b64(node(child(kind), item, compact)) for key, item in value.items()]
        return "c2|" + kind + "|" + str(len(value)) + "|c:" + ";".join(records)
    elif kind == "text":
        payload = "s:" + b64("t:" + value)
    elif kind == "number":
        payload = "n:" + json_text(float(value), compact)
    elif kind == "bool":
        payload = "b:" + str(int(value))
    else:
        assert kind == "null" and value == NULL
        payload = "null"
    return "c2|" + kind + "|1|" + payload


def cell(kind, value=None, present=True):
    result = {"_cherri_value_cell_v1": "1", "kind": kind if present else "none",
              "has_value": "1" if present else "0"}
    if present and kind != "null":
        result["value"] = value
    return result


def inspect(kind, encoded):
    if kind.startswith("cell<"):
        return cell("list", inspect(child(kind), encoded))
    fields = encoded.split("|")
    assert len(fields) == 4
    version, tag, count, payload = fields
    assert version == "c2" and tag == kind and re.fullmatch(r"0|[1-9][0-9]*", count)
    if kind.startswith(("list<", "map<")):
        assert payload.startswith("c:")
        records = payload[2:].split(";") if int(count) else []
        assert len(records) == int(count) and (records or payload == "c:") and all(records)
        if kind.startswith("list<"):
            return [inspect(child(kind), "c2|" + deb64(record, "c2|")) for record in records]
        result = {}
        for record in records:
            pair = record.split(".")
            assert len(pair) == 2
            key = deb64(pair[0], "k:")
            assert key and "." not in key and key not in result
            result[key] = inspect(child(kind), "c2|" + deb64(pair[1], "c2|"))
        return result
    assert count == "1"
    if kind.startswith("optional<"):
        if payload == "p:0":
            return cell("none", present=False)
        assert payload.startswith("p:1:") and re.fullmatch(B64, payload[4:])
        inner = child(kind)
        value = inspect(inner, "c2|" + deb64(payload[4:], "c2|"))
        return cell(inner.split("<", 1)[0], value)
    if kind == "text":
        assert payload.startswith("s:")
        return deb64(payload[2:], "t:")
    if kind == "number":
        assert payload.startswith("n:") and re.fullmatch(NUMBER, payload[2:])
        value = number(payload[2:])
        assert math.isfinite(value)
        return value
    if kind == "bool":
        assert payload in ("b:0", "b:1")
        return payload == "b:1"
    assert kind == "null" and payload == "null"
    return copy.deepcopy(NULL)


def envelope(kind, value, global_value, compact, created=1010):
    numeric = lambda value: json_text(float(value), compact)
    return {"version": "2", "typeTag": kind, "created": numeric(created),
            "expires": numeric(created + 300), "ttl": numeric(300),
            "namespace": namespace(kind, global_value), "value": node(kind, value, compact)}


def selected(test):
    parts = test.split("/")
    if parts[0] == "TestP15CacheLegacyLiteralShapes":
        kind, value = LEGACY[parts[1]]
        return kind, value, False, False
    if parts[0] == "TestP15CachePresenceGlobalNamespace":
        kind, value = CASES["optional_false"]
        return kind, value, True, True
    if parts[0] == "TestP15CachePresenceUnusedResult":
        return "optional<bool>", None if parts[1] == "none" else False, False, False
    kind, value = CASES[parts[1]]
    return kind, value, False, kind.startswith("optional<")


def check(record, mode):
    test = record["test"]
    assert test in EXPECTED_TESTS and not record.get("error")
    kind, value, global_value, consumer = selected(test)
    assert record["legacy"] is test.startswith("TestP15CacheLegacyLiteralShapes/")
    legacy = legacy_result_binding(record) if record["legacy"] else None
    validate_native_carriers(record["actions"])
    if not test.startswith("TestP15CachePresenceUnusedResult/"):
        capture_contract(record)
    key = namespace(kind, global_value)
    slot = ("global" if global_value else "shortcut-A", key)
    checks = []

    def run(label, archive=None, want=value, now=1100, miss=False, scope="shortcut-A", abort=False):
        storage = {} if archive is None else {slot: archive if type(archive) is str else json_text(archive)}
        model = LegacyPresenceGraph if legacy else ComplexGraph
        options = {"result_variable": legacy["variable"]} if legacy else {}
        graph = model(copy.deepcopy(record["actions"]), storage=storage,
                      clock=(now, now + 10), scope=scope, **mode, **options)
        failed = False
        try:
            graph.execute()
        except NativeAbort:
            failed = True
        assert failed is abort, (test, label, "native abort", failed, abort)
        if not abort:
            actual = graph.variables[legacy["variable"]] if legacy else cached_value(graph)
            equal(kind, actual, want, restored=not miss)
            if legacy:
                # Keep both the source-owned result and its actual authored
                # consumer under the original independent typed oracle.
                equal(kind, graph.outputs[legacy["snapshot"]], want, restored=not miss)
                equal(kind, graph.outputs[legacy["consumer"]], want, restored=not miss)
                equal(kind, graph.last, want, restored=not miss)
            assert (graph.effects, graph.reads, graph.writes) == (int(miss), 1, int(miss)), (test, label, "lifecycle", graph.effects, graph.reads, graph.writes)
            if consumer:
                assert type(graph.last) in (int, float) and graph.last == int(want is not None), (test, label, "independent presence consumer", graph.last, want)
        checks.append({"scenario": label, "body": graph.effects, "reads": graph.reads,
                       "writes": graph.writes, "nativeAbortModeled": failed})
        return graph

    first = run("miss", miss=True)
    archive = first.storage[slot]
    saved = json.loads(archive)
    assert set(saved) == {"version", "typeTag", "created", "expires", "ttl", "namespace", "value"}
    assert all(type(item) is str for item in saved.values())
    expected_header = envelope(kind, value, global_value, mode["compact_numbers"], 1110)
    assert {key: value for key, value in saved.items() if key != "value"} == {
        key: value for key, value in expected_header.items() if key != "value"
    }, (test, "actual archive metadata", saved)
    equal(kind, inspect(kind, saved["value"]), value, restored=True)
    run("actual_saved_hit", archive, now=1111)
    original = envelope(kind, value, global_value, mode["compact_numbers"])
    run("independent_archive_hit", original)
    run("expiry", original, now=1310, miss=True)
    run("clock_rollback", original, now=1009, miss=True)
    run("other_scope", original, scope="shortcut-B", miss=not global_value)
    if kind.startswith("optional<"):
        # A hit must use stored presence, even when it disagrees with this
        # source body's authored result. No body may run to decide presence.
        if value is not None:
            run("stored_none_over_present_body", envelope(kind, None, global_value, mode["compact_numbers"]), want=None)
        else:
            alternate = NULL if child(kind) == "null" else 0 if child(kind) == "number" else False
            run("stored_present_over_none_body", envelope(kind, alternate, global_value, mode["compact_numbers"]), want=alternate)
        for payload in ("p:2", "p:00", "p:0:extra", "p:1:", "p:1:" + b64("c2|text|1|s:" + b64("t:wrong"))):
            damaged = copy.deepcopy(original)
            damaged["value"] = "c2|" + kind + "|1|" + payload
            # The final wrong-kind Text mutation is valid for Optional<Text>;
            # use Number there so every declared negative is actually invalid.
            if child(kind) == "text" and payload.startswith("p:1:") and payload != "p:1:":
                damaged["value"] = "c2|" + kind + "|1|p:1:" + b64("c2|number|1|n:7")
            run("invalid_presence_" + payload, damaged, miss=True)
    for field, invalid in (("version", "1"), ("ttl", "301"), ("namespace", "foreign"), ("created", True), ("typeTag", "wrong-source-type")):
        damaged = copy.deepcopy(original)
        damaged[field] = invalid
        run("invalid_" + field, damaged, miss=True)
    for count in ("01", "true", "-1"):
        damaged = copy.deepcopy(original)
        fields = damaged["value"].split("|")
        fields[2] = count
        damaged["value"] = "|".join(fields)
        run("invalid_count_" + count, damaged, miss=True)
    run("malformed_json_retains_native_abort", "{", abort=True)
    return checks


def missing_cell_field(actions):
    for action in actions[body_start(actions) + 1:]:
        fields = rows(action)
        if {literal(row["WFKey"]) for row in fields} >= {"_cherri_value_cell_v1", "has_value", "kind"}:
            fields.remove(next(row for row in fields if literal(row["WFKey"]) == "has_value"))
            return
    raise AssertionError("missing causal cell site")


def variable_names(value):
    if type(value) is dict:
        own = [value["VariableName"]] if value.get("Type") == "Variable" and "VariableName" in value else []
        return own + [name for child_value in value.values() for name in variable_names(child_value)]
    if type(value) is list:
        return [name for child_value in value for name in variable_names(child_value)]
    return []


def snapshot_sites(actions):
    """Prove the actual two independent snapshots precede the real overwrite."""
    start = body_start(actions)
    contexts, stack = [], []
    for action in actions:
        p = params(action)
        group = p.get("GroupingIdentifier")
        if group is not None:
            control = p["WFControlFlowMode"]
            if control == 0:
                stack.append((group, 0))
            elif control == 1:
                assert stack and stack[-1][0] == group
                stack[-1] = (group, 1)
            else:
                assert control == 2 and stack and stack[-1][0] == group
                stack.pop()
        contexts.append(tuple(stack))
    assert not stack
    writes = [i for i, action in enumerate(actions)
              if action_name(action) == "setvariable" and params(action).get("WFVariableName") == "value"]
    assert len(writes) == 3 and writes[0] < start < writes[1] < writes[2], ("three authored source writes", writes)
    initial, cleared, final = writes
    assert contexts[cleared] == contexts[start], "source None overwrite became conditional inside the body"
    assert contexts[initial] == contexts[final] == (), "outer source writes escaped their original frame"
    # The original clearing helper uses a real Nothing and an omitted-input
    # Set Variable; zero/empty/None are not inferred from native truthiness.
    assert "WFInput" not in params(actions[cleared])
    assert action_name(actions[cleared - 1]) == "nothing" and contexts[cleared - 1] == contexts[cleared]
    producers = {params(action)["UUID"]: i for i, action in enumerate(actions) if params(action).get("UUID")}

    def scalar_input(index, kind, expected):
        source = refs(params(actions[index])["WFInput"])
        assert len(source) == 1 and source[0] in producers
        producer = producers[source[0]]
        assert producer < index and action_name(actions[producer]) == kind
        key = "WFNumberActionNumber" if kind == "number" else "WFTextActionText"
        actual = params(actions[producer])[key]
        if kind == "number":
            assert type(actual) in (int, float) and actual == expected
        else:
            assert literal(actual) == expected

    scalar_input(initial, "number", 0)
    scalar_input(final, "number", 1)
    flags = {params(action)["WFVariableName"] for action in actions[:initial]
             if action_name(action) == "setvariable" and
             params(action).get("WFVariableName", "").startswith("_cherri_optional_presence_")}
    assert len(flags) == 1, ("one source-owned mutable presence flag", flags)
    flag = next(iter(flags))
    flag_writes = [i for i, action in enumerate(actions)
                   if action_name(action) == "setvariable" and params(action).get("WFVariableName") == flag]
    assert len(flag_writes) == 3
    assert flag_writes[0] < initial < start < flag_writes[1] < cleared < flag_writes[2] < final
    for index, expected in zip(flag_writes, ("1", "0", "1")):
        scalar_input(index, "gettext", expected)
    assert contexts[flag_writes[1]] == contexts[start]
    captures = {}
    for label, name in (("payload", "value"), ("presence", flag)):
        candidates = [i for i in range(start + 1, flag_writes[1])
                      if action_name(actions[i]) == "getvariable" and
                      variable_names(params(actions[i]).get("WFVariable")) == [name]]
        assert len(candidates) == 1, ("independent immutable capture", label, candidates)
        index = candidates[0]
        assert contexts[index] == contexts[start]
        captures[label] = {"index": index, "uuid": params(actions[index])["UUID"], "variable": name}
    decoders = [i for i in range(cleared + 1, final)
                if action_name(actions[i]) == "getvalueforkey" and
                params(actions[i]).get("WFGetDictionaryValueType") == "Value" and
                params(actions[i]).get("WFDictionaryKey") == "has_value"]
    assert decoders, "actual returned Optional cell decoder missing"
    return {"start": start, "cleared": cleared, "final": final, "flag": flag,
            "captures": captures, "decoder": decoders[-1]}


def snapshot_check(record, mode):
    test = record["test"]
    assert test in EXPECTED_TESTS and not record.get("error") and record["legacy"] is False
    actions = record["actions"]
    validate_native_carriers(actions)
    sites = snapshot_sites(actions)
    bypass = test.endswith("/ttl=0")
    kind = "optional<bool>"
    slot = ("shortcut-A", namespace(kind))
    checks = []

    def run(label, archive=None, want=False, miss=True, now=1100):
        storage = {} if archive is None else {slot: archive if type(archive) is str else json_text(archive)}
        original_storage = copy.deepcopy(storage)
        graph = ComplexGraph(copy.deepcopy(actions), storage=storage, clock=(now, now + 10), **mode)
        graph.execute()
        decoder = params(actions[sites["decoder"]])
        actual = graph.resolve(decoder["WFInput"])
        equal(kind, actual, want, restored=not miss)
        assert graph.outputs[decoder["UUID"]] == ("0" if want is None else "1")
        # False with present=true must survive both the in-body None write and
        # the later outer true write. A stored true/None hit must disagree with
        # the authored false body without evaluating that body.
        assert type(graph.last) in (int, float) and graph.last == int(want is False), (test, label, "captured value/presence consumer", graph.last)
        assert type(graph.variables["value"]) in (int, float) and graph.variables["value"] == 1
        assert graph.variables[sites["flag"]] == "1", "later source presence write missing"
        expected = (int(miss), 0 if bypass else 1, int(miss and not bypass))
        assert (graph.effects, graph.reads, graph.writes) == expected, (test, label, "lifecycle", graph.effects, graph.reads, graph.writes)
        for capture, expected_value in ((sites["captures"]["payload"], 0), (sites["captures"]["presence"], "1")):
            if miss:
                assert capture["uuid"] in graph.outputs and graph.outputs[capture["uuid"]] == expected_value
            else:
                assert capture["uuid"] not in graph.outputs, "hit executed a body snapshot"
        if bypass:
            assert graph.storage == original_storage, "zero TTL touched storage"
        else:
            equal(kind, cached_value(graph), want, restored=not miss)
        checks.append({"scenario": label, "body": graph.effects, "reads": graph.reads,
                       "writes": graph.writes, "capturedPresent": want is not None,
                       "finalObserved": graph.last, "laterSourceValue": graph.variables["value"]})
        return graph

    first = run("ttl0_miss" if bypass else "snapshot_miss")
    if bypass:
        run("ttl0_ignores_existing_storage", "{")
        return checks
    saved = first.storage[slot]
    envelope_value = json.loads(saved)
    assert set(envelope_value) == {"version", "typeTag", "created", "expires", "ttl", "namespace", "value"}
    expected = envelope(kind, False, False, mode["compact_numbers"], 1110)
    assert {key: value for key, value in envelope_value.items() if key != "value"} == {
        key: value for key, value in expected.items() if key != "value"}
    equal(kind, inspect(kind, envelope_value["value"]), False, restored=True)
    run("snapshot_saved_hit", saved, miss=False, now=1111)
    run("snapshot_independent_false_hit", envelope(kind, False, False, mode["compact_numbers"]), miss=False)
    run("snapshot_independent_true_hit", envelope(kind, True, False, mode["compact_numbers"]), want=True, miss=False)
    run("snapshot_independent_none_hit", envelope(kind, None, False, mode["compact_numbers"]), want=None, miss=False)
    return checks


def late_snapshot_lookup(actions, label):
    sites = snapshot_sites(actions)
    captured = sites["captures"][label]
    # Keep the original capture and every native token envelope valid. Add a
    # later read of the same mutable slot and redirect only its consumers to
    # that producer, so the semantic oracle must detect the overwrite.
    late = copy.deepcopy(actions[captured["index"]])
    late_uuid = str(uuid.UUID(bytes=hashlib.sha256((label + captured["uuid"]).encode()).digest()[:16], version=4))
    assert all(params(action).get("UUID") != late_uuid for action in actions)
    params(late)["UUID"] = late_uuid
    changed = 0

    def replace(value):
        nonlocal changed
        if type(value) is dict:
            if value.get("Type") == "ActionOutput" and value.get("OutputUUID") == captured["uuid"]:
                value["OutputUUID"] = late_uuid
                changed += 1
                return
            for item in value.values():
                replace(item)
        elif type(value) is list:
            for item in value:
                replace(item)
    for action in actions[sites["cleared"] + 1:]:
        replace(params(action))
    assert changed, ("snapshot fault must alter actual consumers", label)
    actions.insert(sites["cleared"] + 1, late)


def legacy_causal_fault(record, fault):
    actions = record["actions"]
    binding = legacy_result_binding(record)
    if fault == "result_from_wrong_declared_variable":
        # The hit flag is a real earlier-declared variable, not an unresolved ref.
        params(actions[-2])["WFVariable"]["Value"]["VariableName"] = binding["variable"][:-len("result")] + "hit"
    elif fault == "consumer_from_wrong_existing_producer":
        other = next(params(action) for action in actions[:-2]
                     if action_name(action) == "number" and params(action).get("UUID"))
        params(actions[-1])["WFVariable"]["Value"] = {
            "Type": "ActionOutput", "OutputUUID": other["UUID"],
            "OutputName": other["CustomOutputName"],
        }
    elif fault == "second_private_result_slot":
        prefix = "__cherri_block_" + ("f" * 32 if "f" * 32 not in binding["variable"] else "e" * 32)
        actions.insert(len(actions) - 1, {
            "WFWorkflowActionIdentifier": "is.workflow.actions.setvariable",
            "WFWorkflowActionParameters": {
                "WFVariableName": prefix + "_result",
                "WFInput": copy.deepcopy(params(actions[-1])["WFVariable"]),
            },
        })
    else:
        indices = [i for i, action in enumerate(actions) if action_name(action) == "appendvariable"]
        assert len(indices) >= 2
        first, last = indices[0], indices[-1]
        if fault == "append_item_lost":
            actions[first] = {"WFWorkflowActionIdentifier": "is.workflow.actions.nothing",
                              "WFWorkflowActionParameters": {}}
        elif fault == "append_items_reordered":
            # Move each producer together with its append. All UUID edges remain
            # backward and resolvable, so order is checked semantically.
            before = copy.deepcopy(actions[first - 1:first + 1])
            after = copy.deepcopy(actions[last - 1:last + 1])
            actions[first - 1:first + 1] = after
            actions[last - 1:last + 1] = before
        elif fault == "append_item_duplicated":
            params(actions[last])["WFInput"] = copy.deepcopy(params(actions[first])["WFInput"])
        elif fault == "append_replaced_by_set":
            actions[last]["WFWorkflowActionIdentifier"] = "is.workflow.actions.setvariable"
        else:
            raise AssertionError(("unknown Legacy causal fault", fault))


def legacy_fault_checks(records, checked):
    faults, failures = [], []
    for test, (original, digest) in sorted(records.items()):
        if not test.startswith("TestP15CacheLegacyLiteralShapes/"):
            continue
        labels = ["result_from_wrong_declared_variable", "consumer_from_wrong_existing_producer",
                  "second_private_result_slot"]
        if test.split("/")[1] in ("list", "list_maps"):
            labels += ["append_item_lost", "append_items_reordered", "append_item_duplicated",
                       "append_replaced_by_set"]
        if not any(row["test"] == test and row["mode"] == MODES[1] for row in checked):
            failures.append({"test": test, "causalFixture": "Legacy positive did not pass"})
            continue
        for label in labels:
            record = copy.deepcopy(original)
            try:
                legacy_causal_fault(record, label)
                validate_native_carriers(record["actions"])
                # Constructor-only validation retains the original strict UUID
                # and native control-envelope checks before semantic rejection.
                ComplexGraph(record["actions"], **MODES[1])
                rejected = False
                try:
                    check(record, MODES[1])
                except (AssertionError, NativeAbort, KeyError, ValueError, TypeError):
                    rejected = True
                faults.append({"test": test, "graphSHA256": digest, "name": label,
                               "originalPositivePassed": True,
                               "nativeCarriersAndReferencesPreserved": True, "rejected": rejected})
            except (AssertionError, NativeAbort, KeyError, ValueError, TypeError) as error:
                failures.append({"test": test, "causalFixture": label, "error": repr(error)})
    assert len(faults) <= 46
    return faults, failures


def main(directory):
    records = {}
    for path in sorted(Path(directory).glob("*.json")):
        raw = path.read_bytes()
        record = json.loads(raw)
        if record.get("test") not in EXPECTED_TESTS:
            continue
        assert record["test"] not in records, "duplicate actual graph"
        records[record["test"]] = (record, hashlib.sha256(raw).hexdigest())
    assert set(records) == EXPECTED_TESTS, ("complete selected graph inventory", sorted(EXPECTED_TESTS - set(records)))
    checked, failures, faults = [], [], []
    for test, (record, digest) in sorted(records.items()):
        for mode in MODES:
            try:
                checker = snapshot_check if test.startswith("TestP15CachePresenceCapturedSnapshot/") else check
                checks = checker(record, mode)
                checked.append({"test": test, "graphSHA256": digest, "mode": mode, "checks": checks})
            except (AssertionError, NativeAbort, KeyError, ValueError, TypeError) as error:
                failures.append({"test": test, "graphSHA256": digest, "mode": mode, "error": repr(error)})
    positive = "TestP15CachePresenceShapeGraphs/optional_false/debug"
    for label, mutation in (("payload_present_flag_lost", null_presence), ("required_cell_field_lost", missing_cell_field), ("eager_hit_body", eager_hit_polarity)):
        record = copy.deepcopy(records[positive][0])
        mutation(record["actions"])
        rejected = False
        try:
            check(record, MODES[1])
        except (AssertionError, NativeAbort, KeyError, ValueError, TypeError):
            rejected = True
        faults.append({"name": label, "rejected": rejected})
    for ttl in (0, 300):
        for label in ("payload", "presence"):
            test = "TestP15CachePresenceCapturedSnapshot/ttl=" + str(ttl)
            record = copy.deepcopy(records[test][0])
            late_snapshot_lookup(record["actions"], label)
            validate_native_carriers(record["actions"])
            snapshot_sites(record["actions"])
            rejected = False
            try:
                snapshot_check(record, MODES[1])
            except (AssertionError, NativeAbort, KeyError, ValueError, TypeError):
                rejected = True
            faults.append({"name": "snapshot_late_" + label + "_ttl=" + str(ttl),
                           "nativeCarriersAndSourceWritesPreserved": True, "rejected": rejected})
    legacy_faults, legacy_failures = legacy_fault_checks(records, checked)
    failures.extend(legacy_failures)
    okay = (not failures and all(row["rejected"] for row in faults)
            and len(legacy_faults) == 46 and all(row["rejected"] for row in legacy_faults))
    result = {"status": "PASS" if okay else "FAIL", "nativeRuntimeExecuted": False,
              "scope": "Independent actual emitted graph model; shared bounded semantics unchanged; explicit Legacy ordered-append/result-binding extension; no Apple/native acceptance.",
              "graphs": len(records), "modelRuns": len(checked), "checks": checked,
              "failures": failures, "causalFaults": faults,
              "legacyCausalFaults": legacy_faults,
              "nativeCarrierMetadataSHA256": native_carrier_contract()[1]}
    print(json.dumps(result, ensure_ascii=False, indent=2))
    return 0 if okay else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1]))
