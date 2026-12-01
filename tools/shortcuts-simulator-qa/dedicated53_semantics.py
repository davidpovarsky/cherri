"""Semantic replay of the original T01/FN04/M02 contracts, over actual frames."""
from __future__ import annotations

from typing import Any

import native_contract_fixtures as fixtures
from native_complete_cohort_observation import exact, keys, require
from native_complete_cohort_semantics import json_value, same_value, transport, void

PREFIX = "is.workflow.actions."


def params(action: dict[str, Any]) -> dict[str, Any]:
    return action.get("WFWorkflowActionParameters", {})


def semantic_params(action: dict[str, Any]) -> dict[str, Any]:
    # Match only the existing original oracle\'s UUID/name metadata treatment.
    # Full actual UUID/name fields stay bound to the exact signed action graph.
    return {key: value for key, value in params(action).items() if key not in ("UUID", "CustomOutputName")}


def edge(value: Any) -> str | None:
    if (type(value) is dict and set(value) == {"WFSerializationType", "Value"}
            and value["WFSerializationType"] == "WFTextTokenAttachment"
            and type(value["Value"]) is dict
            and {"Type", "OutputUUID"} <= set(value["Value"]) <= {"Type", "OutputUUID", "OutputName"}
            and ("OutputName" not in value["Value"] or type(value["Value"]["OutputName"]) is str)
            and value["Value"]["Type"] == "ActionOutput"
            and type(value["Value"]["OutputUUID"]) is str):
        return value["Value"]["OutputUUID"]
    return None


def literal(action: dict[str, Any]) -> str | None:
    value = params(action).get("WFTextActionText")
    if type(value) is str:
        return value
    if (type(value) is dict and value.get("WFSerializationType") == "WFTextTokenString"
            and type(value.get("Value")) is dict
            and value["Value"].get("attachmentsByRange", {}) == {}
            and type(value["Value"].get("string")) is str):
        return value["Value"]["string"]
    return None


def runtime_equal(left: dict[str, Any], right: dict[str, Any]) -> bool:
    if void(left) or void(right):
        return void(left) and void(right)
    return same_value(transport(left), transport(right))


class Trace:
    def __init__(self, checked_packet: dict[str, Any], observed: dict[str, Any], auxiliary: dict[str, Any]):
        self.checked = checked_packet
        self.packet = checked_packet["packet"]
        self.fixture = self.packet["canonicalFixture"]
        self.case = checked_packet["case"]
        self.actions = checked_packet["workflows"]["target"]["document"]["WFWorkflowActions"]
        self.observed, self.aux = observed, auxiliary
        self.frames, self.events = observed["frames"], observed["actions"]
        self.root_id = observed["rootFrameId"]
        self.root = self.frames[self.root_id]
        self.checks = []
        self.check(self.root["role"] == checked_packet["rootRole"], "actual_root_role")

    def check(self, value: bool, label: str) -> None:
        require(value, self.packet["fixtureId"] + ":" + label)
        self.checks.append(label)

    def once(self, rows: list[Any], label: str) -> Any:
        self.check(len(rows) == 1, "exactly_once:" + label)
        return rows[0]

    def at(self, index: int, frame: str) -> list[dict[str, Any]]:
        return [event for event in self.events if event["role"] == "target"
                and event["index"] == index and event["frameId"] == frame]

    def by_kind(self, name: str, frame: str | None = None) -> list[dict[str, Any]]:
        return [event for event in self.events if event["identifier"] == PREFIX + name
                and (frame is None or event["frameId"] == frame)]

    def value(self, actual: dict[str, Any], expected: Any, label: str) -> dict[str, Any]:
        decoded = transport(actual)
        self.check(same_value(decoded, json_value(expected)), label)
        return decoded

    def mapping(self, actual: dict[str, Any], label: str) -> dict[str, Any]:
        decoded = transport(actual)
        self.check(decoded["kind"] == "Map" and type(decoded["value"]) is dict, label)
        return decoded["value"]

    def slot(self, actual: dict[str, Any], slot: dict[str, Any], label: str) -> None:
        if not slot["present"]:
            self.check(slot["expectedValue"] is None and void(actual), label + ":independent_absence")
            return
        value = slot["expectedValue"]
        if slot["authoredType"] == "Bool":
            # The unchanged original graph carries standalone Bool as Number0/1.
            # Retain Number in all raw evidence; never claim CFBoolean or apply
            # this rule to a Boolean nested inside a List/Map.
            self.check(type(value) is bool, label + ":authored_bool")
            self.value(actual, 1 if value else 0, label + ":original_number_bool_carrier")
        else:
            self.value(actual, value, label + ":original_typed_value")

    def typed_return(self, frame: dict[str, Any], slot: dict[str, Any], label: str) -> None:
        self.slot(frame["output"], slot, label)

    def envelope(self, frame: dict[str, Any], function: str) -> dict[str, Any]:
        fields = self.mapping(frame["input"], "actual_function_envelope")
        for key, expected in (("function", function), ("_cherri_magic", "__cherri_fn_envelope_v2__"),
                              ("cherri_functions", "1")):
            self.check(key in fields, "function_envelope_field:" + key)
            self.value(fields[key], expected, "function_envelope_value:" + key)
        return fields

    def bind_call(self, call: dict[str, Any], label: str) -> dict[str, Any]:
        child = self.frames[self.once(call["childFrames"], label + ":child_frame")]
        self.check(child["parentFrameId"] == call["frameId"]
                   and child["parentInvocationId"] == call["invocationId"]
                   and call["prepareSequence"] < child["startSequence"]
                   < child["finishSequence"] < call["completionSequence"],
                   label + ":actual_call_frame_lifetime")
        self.check(runtime_equal(call["output"], child["output"]), label + ":actual_child_result")
        prepared = self.mapping(call["processedParameters"], label + ":processed_parameters")
        source_role = self.checked["workflows"][call["role"]]
        original = params(source_role["document"]["WFWorkflowActions"][call["index"]])
        if "WFInput" in original:
            self.check("WFInput" in prepared
                       and runtime_equal(prepared["WFInput"], child["input"]),
                       label + ":processed_argument_reaches_child")
        else:
            self.check(void(child["input"]), label + ":original_no_input")
        return child

    def root_void(self) -> None:
        self.check(void(self.observed["finalOutput"]), "original_main_void")
        last = self.once(self.at(len(self.actions) - 1, self.root_id), "terminal_nothing")
        self.check(self.actions[-1] == {"WFWorkflowActionIdentifier": PREFIX + "nothing"}
                   and last["actualClass"] == "WFNothingAction"
                   and self.root["actions"][-1] == last["invocationId"]
                   and void(last["output"]), "original_parameter_free_nothing")

    def guard(self, child: dict[str, Any], parameter: int, supplied: bool) -> None:
        presence = self.once([i for i, action in enumerate(self.actions)
                              if action["WFWorkflowActionIdentifier"] == PREFIX + "getvalueforkey"
                              and params(action).get("WFDictionaryKey") == "has_arg_" + str(parameter)],
                             "source_presence_reader")
        presence_event = self.once(self.at(presence, child["frameId"]), "actual_presence_reader")
        self.value(presence_event["output"], "1" if supplied else "0", "actual_supplied_flag")
        source_uuid = params(self.actions[presence]).get("UUID")
        guard = self.once([i for i, action in enumerate(self.actions)
                           if action["WFWorkflowActionIdentifier"] == PREFIX + "conditional"
                           and params(action).get("WFControlFlowMode") == 0
                           and edge(params(action).get("WFInput")) == source_uuid
                           and params(action).get("WFCondition") == 4
                           and params(action).get("WFConditionalActionString") == "1"],
                          "source_presence_guard")
        group = params(self.actions[guard])["GroupingIdentifier"]
        otherwise = self.once([i for i, action in enumerate(self.actions)
                               if action["WFWorkflowActionIdentifier"] == PREFIX + "conditional"
                               and params(action).get("GroupingIdentifier") == group
                               and params(action).get("WFControlFlowMode") == 1], "source_default_boundary")
        end = self.once([i for i, action in enumerate(self.actions)
                         if action["WFWorkflowActionIdentifier"] == PREFIX + "conditional"
                         and params(action).get("GroupingIdentifier") == group
                         and params(action).get("WFControlFlowMode") == 2], "source_default_join")
        self.check(presence < guard < otherwise < end, "original_default_control_order")
        self.once(self.at(guard, child["frameId"]), "actual_presence_guard")
        for index in range(guard + 1, otherwise):
            self.check(len(self.at(index, child["frameId"])) == (1 if supplied else 0),
                       "actual_supplied_branch:" + str(index))
        for index in range(otherwise + 1, end):
            self.check(len(self.at(index, child["frameId"])) == (0 if supplied else 1),
                       "actual_default_branch:" + str(index))

    def optional(self, actual: dict[str, Any], slot: dict[str, Any],
                 marker: str, label: str) -> dict[str, Any] | None:
        fields = self.mapping(actual, label + ":carrier_map")
        wanted = {marker, "has_value"} | ({"value"} if slot["present"] else set())
        self.check(set(fields) == wanted, label + ":independent_presence_field_set")
        self.value(fields[marker], "1", label + ":original_marker")
        self.value(fields["has_value"], "1" if slot["present"] else "0", label + ":presence")
        if slot["present"]:
            self.slot(fields["value"], slot, label + ":payload")
            return fields["value"]
        return None

    def optional_decode(self, call: dict[str, Any], slot: dict[str, Any]) -> None:
        uuid = params(self.actions[call["index"]]).get("UUID")
        presence = self.once([i for i, action in enumerate(self.actions)
                              if action["WFWorkflowActionIdentifier"] == PREFIX + "getvalueforkey"
                              and params(action).get("WFDictionaryKey") == "has_value"
                              and edge(params(action).get("WFInput")) == uuid], "original_result_presence_decode")
        event = self.once(self.at(presence, self.root_id), "actual_result_presence_decode")
        self.value(event["output"], "1" if slot["present"] else "0", "result_presence_not_payload_truthiness")
        payload = self.once([i for i, action in enumerate(self.actions)
                             if action["WFWorkflowActionIdentifier"] == PREFIX + "getvalueforkey"
                             and params(action).get("WFDictionaryKey") == "value"
                             and edge(params(action).get("WFInput")) == uuid], "original_result_payload_decode")
        self.check(len(self.at(payload, self.root_id)) == (1 if slot["present"] else 0),
                   "absent_payload_not_read")

    def literal_events(self, value: str, frame: str | None = None) -> list[dict[str, Any]]:
        rows = [event for event in self.events if event["role"] == "target"
                and event["identifier"] == PREFIX + "gettext"
                and literal(self.actions[event["index"]]) == value
                and (frame is None or event["frameId"] == frame)]
        for event in rows:
            self.value(event["output"], value, "actual_source_literal:" + value)
        return rows

    def finish(self) -> dict[str, Any]:
        return {"requirement": self.case.requirement, "caseId": self.case.case_id,
                "checks": self.checks, "nativeFrames": len(self.frames),
                "nativeActionInvocations": len(self.events), "originalTypedKindsRetained": True,
                "formalAcceptanceGranted": False}


def validate_t01(t: Trace) -> None:
    slots = t.fixture["slots"]
    call_indices = [i for i, action in enumerate(t.actions)
                    if action["WFWorkflowActionIdentifier"] == PREFIX + "runworkflow"]
    consumer_indices = [i for i, action in enumerate(t.actions)
                        if action["WFWorkflowActionIdentifier"] == PREFIX + "getvariable"
                        and set(semantic_params(action)) == {"WFVariable"}
                        and edge(params(action)["WFVariable"]) is not None]
    t.check(len(call_indices) == len(consumer_indices) == len(slots),
            "original_main_slot_and_call_inventory")
    t.check(len(t.frames) == 1 + len(slots) and t.root["role"] == "target",
            "all_and_only_original_echo_frames")
    children = {}
    optional = t.case.case_id.startswith("optional/") or t.case.case_id == "effects/optional_true"
    effects = t.case.case_id.startswith("effects/")
    for order, (slot, call_index, consumer_index) in enumerate(zip(slots, call_indices, consumer_indices)):
        label = slot["name"]
        call = t.once(t.at(call_index, t.root_id), "original_call:" + label)
        consumer = t.once(t.at(consumer_index, t.root_id), "original_consumer:" + label)
        t.check(call_index < consumer_index and (order + 1 == len(slots)
                   or consumer_index < call_indices[order + 1]), "source_slot_order:" + label)
        t.check(call["completionSequence"] < consumer["prepareSequence"], "actual_slot_order:" + label)
        child = t.bind_call(call, label)
        children[label] = child
        fields = t.envelope(child, "echo")
        if t.case.case_id.startswith("typed/"):
            supplied = label != "omitted"
            t.check("has_arg_0" in fields and ("arg_0" in fields) == supplied, "typed_argument_field_presence")
            t.value(fields["has_arg_0"], "1" if supplied else "0", "typed_argument_supplied_flag")
            if supplied:
                t.slot(fields["arg_0"], slot, "actual_supplied_argument:" + label)
            t.guard(child, 0, supplied)
            t.slot(child["output"], slot, "actual_child_typed_return:" + label)
            t.check(edge(params(t.actions[consumer_index])["WFVariable"])
                       == params(t.actions[call_index])["UUID"], "direct_original_consumer_edge")
        elif t.case.case_id.startswith("optional/"):
            mode = t.case.case_id.split("/")[-1]
            supplied = mode != "omitted"
            t.check("has_arg_0" in fields and ("arg_0" in fields) == supplied, "optional_argument_presence")
            t.value(fields["has_arg_0"], "1" if supplied else "0", "optional_argument_supplied_flag")
            if supplied:
                argument = {"name": "argument", "authoredType": "Map<Text,AnyContent>?",
                            "present": mode == "empty", "expectedValue": {} if mode == "empty" else None}
                t.optional(fields["arg_0"], argument, "_cherri_optional_argument_v1", "actual_optional_argument")
            t.guard(child, 0, supplied)
        else:
            t.check(effects and label in ("supplied", "omitted"), "original_effect_case")
            supplied = label == "supplied"
            t.check("arg_0" in fields and "has_arg_0" in fields and "has_arg_1" in fields
                    and ("arg_1" in fields) == supplied, "effect_argument_fields")
            t.value(fields["arg_0"], "SEED", "original_seed_argument")
            t.value(fields["has_arg_0"], "1", "original_seed_supplied")
            t.value(fields["has_arg_1"], "1" if supplied else "0", "effect_value_supplied_flag")
            if supplied:
                if optional:
                    t.optional(fields["arg_1"], slot, "_cherri_optional_argument_v1", "supplied_effect_argument")
                else:
                    t.slot(fields["arg_1"], slot, "supplied_effect_argument")
            t.guard(child, 1, supplied)
        if optional:
            t.optional(call["output"], slot, "_cherri_optional_result_v1", "actual_optional_result:" + label)
            t.optional(child["output"], slot, "_cherri_optional_result_v1", "actual_child_optional_result:" + label)
            t.optional_decode(call, slot)
        else:
            t.slot(call["output"], slot, "actual_call_result:" + label)
        t.slot(consumer["output"], slot, "actual_authored_consumer:" + label)
    if effects:
        omitted, supplied = children["omitted"], children["supplied"]
        first = t.once(t.literal_events("FIRST"), "all_original_FIRST_effects")
        second = t.once(t.literal_events("SECOND"), "all_original_SECOND_effects")
        t.check(first["frameId"] == second["frameId"] == omitted["frameId"]
                and first["completionSequence"] < second["prepareSequence"],
                "default_effects_only_omitted_child_and_original_order")
        t.check(not t.literal_events("FIRST", supplied["frameId"])
                and not t.literal_events("SECOND", supplied["frameId"]), "supplied_default_effects_not_run")
        t.check(t.fixture["requiredEffects"] == ["omitted:FIRST", "omitted:SECOND"],
                "original_effect_inventory")
    t.root_void()


def fn04_authored_reads(t: Trace, by_name: dict[str, dict[str, Any]], expected: str) -> None:
    """Join every original interpolated caller-input read to its executed frame.

    The unchanged p15CallerInputGraphForWorkflow owns the four text layouts.
    Envelope and final clipboard equality cannot replace these intermediate
    native output and processed-parameter observations.
    """
    caller = {"Type": "Variable", "VariableName": "_cherri_caller_input"}

    def raw_tokens(index: int) -> dict[str, Any] | None:
        action = t.actions[index]
        value = semantic_params(action).get("WFTextActionText")
        if (action["WFWorkflowActionIdentifier"] != PREFIX + "gettext"
                or set(semantic_params(action)) != {"WFTextActionText"}
                or type(value) is not dict or set(value) != {"WFSerializationType", "Value"}
                or value["WFSerializationType"] != "WFTextTokenString"
                or type(value["Value"]) is not dict
                or set(value["Value"]) != {"string", "attachmentsByRange"}
                or type(value["Value"]["attachmentsByRange"]) is not dict):
            return None
        return value["Value"]

    def output_uuid(ref: Any) -> str | None:
        return edge({"WFSerializationType": "WFTextTokenAttachment", "Value": ref})

    def select(count: int, caller_positions: set[int], label: str) -> int:
        rows = []
        for index in range(len(t.actions)):
            token = raw_tokens(index)
            if token is None or token["string"] != "|".join(["\ufffc"] * count):
                continue
            refs = token["attachmentsByRange"]
            if set(refs) != {"{" + str(i * 2) + ", 1}" for i in range(count)}:
                continue
            if all(exact(refs["{" + str(i * 2) + ", 1}"], caller) if i in caller_positions
                   else output_uuid(refs["{" + str(i * 2) + ", 1}"]) is not None
                   for i in range(count)):
                rows.append(index)
        return t.once(rows, "original_authored_input_text:" + label)

    def producer(index: int, position: int, label: str) -> int:
        token = raw_tokens(index)
        t.check(token is not None, "original_input_token:" + label)
        uuid = output_uuid(token["attachmentsByRange"]["{" + str(position * 2) + ", 1}"])
        return t.once([i for i, action in enumerate(t.actions) if params(action).get("UUID") == uuid],
                      "original_input_text_edge:" + label)

    def read(index: int, frame: dict[str, Any], value: str, label: str) -> dict[str, Any]:
        event = t.once([e for e in t.events if e["role"] == "target" and e["index"] == index],
                       "all_actual_authored_input_reads:" + label)
        t.check(event["frameId"] == frame["frameId"]
                and frame["startSequence"] < event["prepareSequence"]
                < event["completionSequence"] < frame["finishSequence"],
                "authored_input_read_owned_frame:" + label)
        t.value(event["output"], value, "actual_authored_input_text:" + label)
        prepared = t.mapping(event["processedParameters"], "authored_input_processed_parameters:" + label)
        t.check("WFTextActionText" in prepared, "authored_input_processed_text_present:" + label)
        t.value(prepared["WFTextActionText"], value, "actual_authored_input_parameter:" + label)
        return event

    inspect = select(3, {0, 1}, "inspect")
    before = select(2, {0, 1}, "before")
    observation = select(4, {2, 3}, "observation")
    outer = select(3, {0, 2}, "outer") if "outer" in by_name else None
    indices = {inspect, before, observation} | ({outer} if outer is not None else set())
    authored = {index for index in range(len(t.actions))
                if raw_tokens(index) is not None and
                any(exact(ref, caller) for ref in raw_tokens(index)["attachmentsByRange"].values())}
    t.check(indices == authored, "complete_original_authored_caller_read_inventory")
    argument = producer(inspect, 2, "inspect_argument")
    t.check(t.actions[argument]["WFWorkflowActionIdentifier"] == PREFIX + "getvalueforkey"
            and params(t.actions[argument]).get("WFDictionaryKey") == "arg_0",
            "original_inspect_argument_reader")
    argument_event = t.once(t.at(argument, by_name["inspect"]["frameId"]), "actual_inspect_argument")
    t.value(argument_event["output"], "VALUE", "actual_original_inspect_argument")
    inner = expected + "|" + expected + "|VALUE"
    inspect_event = read(inspect, by_name["inspect"], inner, "inspect")
    t.check(argument_event["completionSequence"] < inspect_event["prepareSequence"],
            "inspect_argument_precedes_authored_input_read")
    before_event = read(before, t.root, expected + "|" + expected, "before")
    root_child = by_name.get("outer", by_name["inspect"])
    root_call = t.once([event for event in t.events
                       if event["invocationId"] == root_child["parentInvocationId"]],
                      "original_root_function_call")
    t.check(root_call["frameId"] == t.root_id
            and before_event["completionSequence"] < root_call["prepareSequence"],
            "authored_before_read_precedes_root_call")
    if outer is not None:
        inner_call = t.once([event for event in t.events
                            if event["invocationId"] == by_name["inspect"]["parentInvocationId"]],
                           "original_nested_inspect_call")
        t.check(producer(outer, 1, "outer_inner") == inner_call["index"],
                "outer_text_uses_exact_original_inner_call")
        outer_event = read(outer, by_name["outer"], expected + "|" + inner + "|" + expected, "outer")
        t.check(inner_call["completionSequence"] < outer_event["prepareSequence"],
                "inner_call_precedes_outer_authored_input_read")
    t.check(producer(observation, 0, "observation_before") == before
            and producer(observation, 1, "observation_call") == root_call["index"],
            "observation_uses_original_before_and_root_call")
    observed = read(observation, t.root, fixtures.caller_input_expected(t.case.case_id, expected), "observation")
    t.check(root_call["completionSequence"] < observed["prepareSequence"],
            "root_call_precedes_authored_observation_read")


def validate_fn04(t: Trace) -> None:
    raw = t.aux.get("inputUTF8")
    expected = "CHERRI-CALLER-" + t.aux["runNonce"]
    t.check(type(raw) is bytes and raw == expected.encode(), "fresh_actual_caller_input")
    t.value(t.observed["rootInput"], expected, "original_root_caller_input")
    if t.case.case_id == "without_functions":
        t.check(len(t.frames) == 1 and len(t.actions) == 3
                and [event["index"] for event in t.events] == [0, 1, 2], "original_two_reads_then_void")
        for index in (0, 1):
            t.check(semantic_params(t.actions[index]) == {"WFVariable": {
                "WFSerializationType": "WFTextTokenAttachment", "Value": {"Type": "ExtensionInput"}}},
                "original_input_attachment:" + str(index))
            event = t.once(t.at(index, t.root_id), "original_input_read:" + str(index))
            t.value(event["output"], expected, "actual_input_read:" + str(index))
    else:
        nested = t.case.case_id == "nested_true"
        t.check(len(t.frames) == (3 if nested else 2), "original_function_frame_count")
        children = [frame for frame in sorted(t.frames.values(), key=lambda frame: frame["startSequence"])
                    if frame["frameId"] != t.root_id]
        wanted_names = ["outer", "inspect"] if nested else ["inspect"]
        parent = t.root_id
        by_name = {}
        for frame, name in zip(children, wanted_names):
            t.check(frame["parentFrameId"] == parent and frame["role"] == "target",
                    "original_nested_parent_chain")
            fields = t.envelope(frame, name)
            for key in ("_cherri_caller_input", "arg_0", "has_arg_0"):
                t.check(key in fields, "original_input_envelope_field:" + key)
            t.value(fields["_cherri_caller_input"], expected, "caller_input_survives_each_envelope")
            t.value(fields["arg_0"], "VALUE", "original_function_argument")
            t.value(fields["has_arg_0"], "1", "original_function_argument_presence")
            call = t.once([event for event in t.events if event["invocationId"] == frame["parentInvocationId"]],
                          "actual_parent_call_event")
            t.check(t.bind_call(call, "FN04:" + name)["frameId"] == frame["frameId"],
                    "caller_input_child_frame_not_substituted")
            by_name[name] = frame
            parent = frame["frameId"]
        fn04_authored_reads(t, by_name, expected)
        inner = expected + "|" + expected + "|VALUE"
        t.value(by_name["inspect"]["output"], inner, "original_inspect_result")
        if nested:
            t.value(by_name["outer"]["output"], expected + "|" + inner + "|" + expected,
                    "original_outer_result")
        expected_clipboard = fixtures.caller_input_expected(t.case.case_id, expected)
        clipboard = t.aux.get("clipboard")
        t.check(type(clipboard) is bytes and clipboard == expected_clipboard.encode(),
                "original_clipboard_bytes")
        consumer = t.once(t.by_kind("setclipboard", frame=t.root_id), "original_clipboard_effect")
        original_params = params(t.actions[consumer["index"]])
        uuid = edge(original_params.get("WFInput"))
        index = t.once([i for i, action in enumerate(t.actions) if params(action).get("UUID") == uuid],
                       "original_clipboard_source")
        producer = t.once(t.at(index, t.root_id), "actual_clipboard_source")
        t.value(producer["output"], expected_clipboard, "complete_original_caller_result")
        prepared = t.mapping(consumer["processedParameters"], "actual_clipboard_parameters")
        t.check("WFInput" in prepared, "clipboard_original_input_present")
        t.value(prepared["WFInput"], expected_clipboard, "clipboard_consumes_actual_original_result")
        t.check(producer["completionSequence"] < consumer["prepareSequence"], "clipboard_effect_order")
    t.root_void()


def validate_m02(t: Trace) -> None:
    t.check(t.root["role"] == "caller" and len(t.root["actions"]) == 1
            and void(t.observed["rootInput"]), "separate_caller_one_real_call_no_input")
    call = t.once([event for event in t.events if event["frameId"] == t.root_id], "separate_caller_event")
    t.check(call["index"] == 0 and call["identifier"] == PREFIX + "runworkflow",
            "separate_caller_original_run_shortcut")
    target = t.bind_call(call, "M02:target")
    t.check(target["role"] == "target" and target["workflowUUID"] != t.root["workflowUUID"],
            "distinct_imported_target_frame")
    slot = t.fixture["slots"][0]
    t.slot(target["output"], slot, "original_main_target_result")
    t.slot(call["output"], slot, "original_target_result_at_caller")
    t.slot(t.observed["finalOutput"], slot, "separate_caller_result")
    t.check(runtime_equal(target["output"], t.observed["finalOutput"]), "no_substituted_caller_result")
    target_id = target["frameId"]
    case_id = t.case.case_id
    own = [event for event in t.events if event["frameId"] == target_id]
    if case_id.startswith("exact_native/") or case_id.startswith("migration/"):
        wanted_count = 0 if case_id in ("exact_native/actions_0", "migration/source_0") else 1
        t.check(len(t.frames) == 2 and len(t.actions) == wanted_count and len(own) == wanted_count,
                "complete_original_native_or_migrated_action_inventory")
        if wanted_count:
            t.check(own[0]["index"] == 0 and own[0]["identifier"] == PREFIX + "gettext",
                    "original_native_or_migrated_single_action")
            t.slot(own[0]["output"], slot, "original_native_or_migrated_action_result")
        else:
            t.check(target["startSequence"] + 1 == target["finishSequence"],
                    "genuine_empty_target_frame_without_marker")
        return
    name = case_id.removeprefix("main/")
    child_cases = {"child_return_parent_falls_through", "child_bare_return_parent_continues",
                   "parent_explicit_return_after_child"}
    t.check(len(t.frames) == (3 if name in child_cases else 2), "original_main_child_frame_inventory")
    if name in child_cases:
        child = t.once([frame for frame in t.frames.values() if frame["parentFrameId"] == target_id],
                       "original_child_function")
        fields = t.envelope(child, "child")
        child_call = t.once([event for event in own if event["invocationId"] == child["parentInvocationId"]],
                            "original_child_function_call")
        t.bind_call(child_call, "M02:child")
        if name == "child_bare_return_parent_continues":
            t.check(void(child["output"]), "original_child_bare_return_void")
            t.once(t.literal_events("M02_CHILD_NOISE", child["frameId"]), "child_noise_before_bare_return")
            t.once(t.literal_events("M02_PARENT_CONTINUED", target_id), "parent_continues_after_child")
        else:
            t.value(child["output"], "M02_CHILD", "original_explicit_child_return")
            if name == "child_return_parent_falls_through":
                t.once(t.literal_events("M02_PARENT", target_id), "parent_falls_through_after_child_value")
        t.check("arg_0" not in fields, "original_zero_parameter_child")
    if name == "partial_early_return":
        t.check(not t.literal_events("M02_EARLY"), "untaken_early_return_not_executed")
        t.once(t.literal_events("M02_FALLTHROUGH", target_id), "original_partial_return_fallthrough")
    elif name == "both_branches_return":
        t.once(t.literal_events("M02_THEN", target_id), "original_taken_return")
        t.check(not t.literal_events("M02_ELSE"), "untaken_else_return_not_executed")
    elif name == "zero_iteration_return":
        t.check(not t.literal_events("M02_LOOP"), "zero_count_body_not_executed")
        starts = [event for event in own if event["identifier"] == PREFIX + "repeat.count"
                  and params(t.actions[event["index"]]).get("WFControlFlowMode") == 0]
        repeat = t.once(starts, "original_zero_repeat_header")
        prepared = t.mapping(repeat["processedParameters"], "actual_zero_repeat_parameters")
        t.check("WFRepeatCount" in prepared, "actual_repeat_count_present")
        t.value(prepared["WFRepeatCount"], 0, "actual_zero_repeat_count")
    if name in ("return_text", "return_empty_text", "return_false", "return_zero"):
        t.once(t.literal_events("M02_NOISE", target_id), "original_noise_before_return")
        show = t.once(t.by_kind("showresult", target_id), "original_show_effect_before_return")
        ui = t.aux.get("ui")
        t.check(type(ui) is dict and ui.get("displayed") == ["M02_NOISE"]
                and ui.get("selected") == [] and ui.get("displayInvocations") == [show["invocationId"]]
                and ui.get("menuInvocations") == [], "actual_original_show_presentation_and_one_dismissal")
    last = t.once([event for event in own if event["invocationId"] == target["actions"][-1]],
                  "actual_last_target_action")
    if name in ("legacy_mode_preserves_incidental_result",):
        wanted_last = "gettext"
    elif name in ("authored_native_stop", "return_empty_", "return_empty_none"):
        wanted_last = "exit"
    elif slot["present"]:
        wanted_last = "output"
    else:
        wanted_last = "nothing"
    t.check(last["identifier"] == PREFIX + wanted_last, "original_main_return_or_fallthrough_boundary")
    if wanted_last == "nothing":
        t.check(t.actions[last["index"]] == {"WFWorkflowActionIdentifier": PREFIX + "nothing"}
                and last["actualClass"] == "WFNothingAction" and void(last["output"]),
                "original_parameter_free_main_nothing")


def validate_semantics(checked_packet: dict[str, Any], observed: dict[str, Any],
                       auxiliary: dict[str, Any]) -> dict[str, Any]:
    trace = Trace(checked_packet, observed, auxiliary)
    if trace.case.requirement == "T01":
        validate_t01(trace)
    elif trace.case.requirement == "FN04":
        validate_fn04(trace)
    elif trace.case.requirement == "M02":
        validate_m02(trace)
    else:
        raise fixtures.FixtureRejected("D53_UNKNOWN_REQUIREMENT")
    return trace.finish()
