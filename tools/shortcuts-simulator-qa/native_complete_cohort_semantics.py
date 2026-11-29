"""Strict semantic replay of original complete runtime scenarios.

Expected values come from the authenticated original Go export and its fixed
source/oracle inventory. This module never invokes a native action, rewrites a
workflow, substitutes a fixture, or promotes macOS/PoC results to iOS evidence.
"""
from __future__ import annotations

from decimal import Decimal, InvalidOperation
import math
import re
from typing import Any

from native_complete_cohort_observation import exact, keys, require
from native_go_fixture_stream import FixtureRejected, sha


def transport(node: dict[str, Any]) -> dict[str, Any]:
    """Remove only an observed singleton WorkflowKit transport envelope.

    Empty content collections do not become empty Lists, empty Text, false or
    zero. A genuine List/Map node remains separately typed at every depth.
    """
    keys(node, {"kind", "value"}, "SEMANTIC_NODE")
    while node["kind"] == "ContentCollection":
        require(type(node["value"]) is list and len(node["value"]) == 1,
                "SEMANTIC_SINGLE_TRANSPORT_VALUE")
        node = node["value"][0]
        keys(node, {"kind", "value"}, "SEMANTIC_TRANSPORT_CHILD")
    return node


def json_value(value: Any) -> dict[str, Any]:
    if value is None:
        return {"kind": "Null", "value": None}
    if type(value) is bool:
        return {"kind": "Bool", "value": value}
    if type(value) in (int, float):
        require(math.isfinite(value), "EXPECTED_FINITE_NUMBER")
        return {"kind": "Number", "value": value}
    if type(value) is str:
        return {"kind": "Text", "value": value}
    if type(value) is list:
        return {"kind": "List", "value": [json_value(item) for item in value]}
    if type(value) is dict:
        require(all(type(key) is str for key in value), "EXPECTED_TEXT_MAP_KEYS")
        return {"kind": "Map", "value": {key: json_value(item) for key, item in value.items()}}
    raise FixtureRejected("EXPECTED_VALUE_KIND")


def same_value(actual: dict[str, Any], expected: dict[str, Any]) -> bool:
    """Language Number equality never conflates CFBoolean with NSNumber."""
    if actual["kind"] != expected["kind"]:
        return False
    if expected["kind"] == "Number":
        return (type(actual["value"]) in (int, float) and type(expected["value"]) in (int, float)
                and math.isfinite(actual["value"]) and actual["value"] == expected["value"])
    if expected["kind"] == "List":
        return (type(actual["value"]) is list and len(actual["value"]) == len(expected["value"])
                and all(same_value(a, b) for a, b in zip(actual["value"], expected["value"])))
    if expected["kind"] == "Map":
        return (type(actual["value"]) is dict and actual["value"].keys() == expected["value"].keys()
                and all(same_value(actual["value"][key], value) for key, value in expected["value"].items()))
    return exact(actual["value"], expected["value"])


def void(node: dict[str, Any]) -> bool:
    return (exact(node, {"kind": "Absent", "value": None})
            or exact(node, {"kind": "ContentCollection", "value": []}))


def source_literal(action: dict[str, Any]) -> str | None:
    value = action.get("WFWorkflowActionParameters", {}).get("WFTextActionText")
    if type(value) is str:
        return value
    if (type(value) is dict and value.get("WFSerializationType") == "WFTextTokenString"
            and type(value.get("Value")) is dict):
        token = value["Value"]
        if type(token.get("string")) is str and token.get("attachmentsByRange", {}) == {}:
            return token["string"]
    return None


class Trace:
    def __init__(self, export: Any, variant: dict[str, Any], observed: dict[str, Any],
                 actions: list[dict[str, Any]], auxiliary: dict[str, Any]):
        self.export, self.variant, self.observed = export, variant, observed
        self.actions, self.aux = actions, auxiliary
        self.root_id = observed["rootFrameId"]
        self.events = observed["actions"]
        self.frames = observed["frames"]
        self.checks: list[str] = []
        require(self.root_id in self.frames and self.frames[self.root_id]["parentFrameId"] is None,
                "SEMANTIC_ROOT_FRAME")

    def check(self, condition: bool, label: str) -> None:
        require(condition, self.export.key + ":" + label)
        self.checks.append(label)

    def value(self, actual: dict[str, Any], expected: Any, label: str) -> dict[str, Any]:
        result = transport(actual)
        self.check(same_value(result, json_value(expected)), label)
        return result

    def typed(self, actual: dict[str, Any], expected: dict[str, Any], label: str) -> dict[str, Any]:
        result = transport(actual)
        self.check(same_value(result, expected), label)
        return result

    def mapping(self, node: dict[str, Any], label: str) -> dict[str, Any]:
        actual = transport(node)
        self.check(actual["kind"] == "Map" and type(actual["value"]) is dict, label)
        return actual["value"]

    def final(self, value: Any) -> None:
        self.value(self.observed["finalOutput"], value, "original_final_value")

    def final_void(self) -> None:
        self.check(void(self.observed["finalOutput"]), "original_void_boundary")

    def by_identifier(self, identifier: str, *, frame: str | None = None) -> list[dict[str, Any]]:
        return [row for row in self.events if row["identifier"] == identifier
                and (frame is None or row["frameId"] == frame)]

    def at(self, index: int, *, frame: str | None = None) -> list[dict[str, Any]]:
        self.check(type(index) is int and 0 <= index < len(self.actions), "original_action_index")
        return [row for row in self.events if row["index"] == index
                and (frame is None or row["frameId"] == frame)]

    def named(self, name: str, *, frame: str | None = None) -> list[dict[str, Any]]:
        indices = [i for i, action in enumerate(self.actions)
                   if action.get("WFWorkflowActionParameters", {}).get("CustomOutputName") == name]
        self.check(len(indices) == 1, "unique_named_original_producer:" + name)
        return self.at(indices[0], frame=frame)

    def point(self, name: str, *, count: int | None = None,
              frame: str | None = None) -> list[dict[str, Any]]:
        points = self.export.record.get("actionPoints", {})
        self.check(type(points) is dict and name in points, "source_oracle_point:" + name)
        rows = self.at(points[name]["index"], frame=frame)
        if count is not None:
            self.check(len(rows) == count, "point_execution_count:" + name)
        return rows

    def once(self, rows: list[dict[str, Any]], label: str) -> dict[str, Any]:
        self.check(len(rows) == 1, "exactly_once:" + label)
        return rows[0]

    def params(self, event: dict[str, Any]) -> dict[str, Any]:
        return self.mapping(event["processedParameters"], "actual_processed_parameters")

    def parameter(self, event: dict[str, Any], key: str, expected: Any) -> None:
        fields = self.params(event)
        self.check(key in fields, "actual_parameter_present:" + key)
        self.value(fields[key], expected, "original_parameter_value:" + key)

    def scalar(self, node: dict[str, Any], kind: str, label: str) -> Any:
        value = transport(node)
        self.check(value["kind"] == kind, label + "_kind")
        return value["value"]

    def marker_events(self, prefix: str) -> list[dict[str, Any]]:
        rows = []
        for event in self.events:
            action = self.actions[event["index"]]
            literal = source_literal(action)
            if event["identifier"] == "is.workflow.actions.gettext" and type(literal) is str and literal.startswith(prefix):
                self.value(event["output"], literal, "actual_literal_producer:" + literal)
                rows.append(event)
        return rows

    def literal_count(self, literal: str, count: int) -> list[dict[str, Any]]:
        rows = [event for event in self.marker_events(literal)
                if source_literal(self.actions[event["index"]]) == literal]
        self.check(len(rows) == count, "literal_execution_count:" + literal)
        return rows

    def function_frames(self, name: str) -> list[dict[str, Any]]:
        result = []
        for frame in sorted(self.frames.values(), key=lambda row: row["startSequence"]):
            if frame["parentFrameId"] is None:
                continue
            fields = self.mapping(frame["input"], "actual_child_frame_dictionary")
            if "function" in fields and same_value(transport(fields["function"]), json_value(name)):
                result.append(frame)
        return result

    def function(self, name: str, arguments: dict[int, Any], expected: Any,
                 presence: dict[int, bool] | None = None) -> dict[str, Any]:
        frame = self.once(self.function_frames(name), "function_frame:" + name)
        self.frame_arguments(frame, arguments, presence)
        self.value(frame["output"], expected, "original_child_result:" + name)
        return frame

    def frame_arguments(self, frame: dict[str, Any], arguments: dict[int, Any],
                        presence: dict[int, bool] | None = None) -> dict[str, Any]:
        fields = self.mapping(frame["input"], "actual_function_envelope")
        for index, expected in arguments.items():
            key = "arg_" + str(index)
            self.check(key in fields, "actual_argument_present:" + key)
            self.value(fields[key], expected, "original_argument_binding:" + key)
        for index, supplied in (presence or {}).items():
            key = "has_arg_" + str(index)
            self.check(key in fields, "actual_argument_flag_present:" + key)
            self.value(fields[key], "1" if supplied else "0", "original_supplied_flag:" + key)
        return fields

    def clipboard(self, expected: str | None = None) -> bytes:
        raw = self.aux.get("clipboard")
        self.check(type(raw) is bytes, "original_clipboard_bytes")
        if expected is not None:
            self.check(raw == expected.encode("utf-8"), "exact_original_clipboard_utf8")
        return raw

    def clipboard_number(self, expected: str) -> None:
        raw = self.clipboard()
        self.check(re.fullmatch(rb"-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?", raw) is not None,
                   "observed_numeric_clipboard_rendering")
        try:
            value = Decimal(raw.decode("ascii"))
        except (UnicodeError, InvalidOperation) as error:
            raise FixtureRejected("NUMERIC_CLIPBOARD") from error
        self.check(value.is_finite() and value == Decimal(expected), "original_numeric_clipboard_value")

    def expected_json(self, observation: dict[str, Any]) -> Any:
        kind, value = observation["kind"], observation.get("value")
        if kind == "Text":
            self.check(type(value) is str, "expected_text_contract")
            return value
        if kind == "Number":
            self.check(type(value) is str and re.fullmatch(r"-?[0-9]+(?:\.[0-9]+)?", value) is not None,
                       "expected_number_contract")
            return float(value) if "." in value else int(value)
        if kind == "Bool":
            self.check(value in ("false", "true"), "expected_bool_contract")
            return value == "true"
        raise FixtureRejected("UNSUPPORTED_ORIGINAL_EXPECTED_KIND")

    def completed_case(self) -> dict[str, Any]:
        self.check(bool(self.events), "actual_native_actions_required")
        return {"requirement": self.export.requirement, "caseId": self.export.case_id,
                "variantId": self.variant["variantId"], "checks": list(self.checks),
                "nativeActionInvocations": len(self.events), "nativeFrames": len(self.frames),
                "originalTypedKindsRetained": True, "formalAcceptanceGranted": False}


def validate_flow(t: Trace) -> None:
    t.final(t.export.record["expectedText"])
    if t.export.requirement in ("RP18", "BRG13"):
        t.check(len(t.frames) == 1, "short_circuit_has_no_substituted_helper_frames")
        expected_order = t.export.record["expectedText"].split(":order=", 1)[1].split("|")[1:]
        allowed = set(expected_order) | {"AND_FF", "AND_FT", "OR_TF", "OR_TT", "SKIP_G", "SKIP_I"}
        observed_order = []
        prefix = ""
        for event in t.events:
            if event["identifier"] != "is.workflow.actions.gettext":
                continue
            text = t.actions[event["index"]].get("WFWorkflowActionParameters", {}).get("WFTextActionText")
            if type(text) is dict and text.get("WFSerializationType") == "WFTextTokenString":
                text = text.get("Value", {}).get("string")
            if type(text) is not str:
                continue
            matches = [name for name in allowed if text.endswith("|" + name)]
            if not matches:
                continue
            t.check(len(matches) == 1, "original_short_circuit_marker_identity")
            observed_order.append(matches[0])
            prefix += "|" + matches[0]
            t.value(event["output"], prefix, "computed_original_short_circuit_prefix")
        t.check(observed_order == expected_order and len(observed_order) == 12,
                "all_original_rhs_evaluations_once_in_order")
    elif t.export.requirement == "RP24":
        added = t.function("add", {0: 2, 1: 3}, 5, {0: True, 1: True})
        t.check(added["parentFrameId"] == t.root_id, "original_add_call_parent")
        facts = t.function_frames("fact")
        t.check(len(facts) == 3 and len(t.frames) == 5, "original_factorial_exact_frame_count")
        parent = t.root_id
        for number, result, frame in zip((3, 2, 1), (6, 2, 1), facts):
            t.check(frame["parentFrameId"] == parent, "actual_factorial_parent_chain")
            t.frame_arguments(frame, {0: number}, {0: True})
            t.value(frame["output"], result, "actual_factorial_result")
            parent = frame["frameId"]
        t.check(added["finishSequence"] < facts[0]["startSequence"],
                "original_add_then_recursion_order")
        # The original exact final tuple already observes doubled=10,
        # recursion=6 and continuation=7 without guessing anonymous producer names.
    else:
        raise FixtureRejected("UNMODELED_ORIGINAL_FLOW")


def validate_loops(t: Trace) -> None:
    wanted = t.export.record["expectedDisplays"]
    ui = t.aux.get("ui")
    t.check(type(ui) is dict and exact(ui.get("displayed"), wanted),
            "all_original_loop_displays_in_order")
    displays = t.by_identifier("is.workflow.actions.showresult")
    t.check(len(displays) == len(wanted), "actual_loop_display_count")
    for event, text in zip(displays, wanted):
        params = t.params(event)
        t.check("Text" in params, "original_show_result_parameter")
        t.value(params["Text"], text, "computed_loop_display")
    t.check(exact([row["invocationId"] for row in displays], ui.get("displayInvocations")),
            "ui_matches_actual_native_invocations")
    t.final_void()


def validate_numeric(t: Trace) -> None:
    expected = t.export.record["expectedObservations"]
    returned = expected["return"]
    if returned["kind"] == "None":
        t.final_void()
    elif t.export.requirement != "RP17":
        t.final(t.expected_json(returned))
    if t.export.requirement == "RP17":
        for name, value in expected["intermediate"].items():
            event = t.once(t.named(name), "arithmetic_result:" + name)
            if value["kind"] == "Bool":
                # Original p15AM comparison graph explicitly carries standalone
                # semantic Bool as Number0/1. Retain that raw kind; never label it
                # CFBoolean or allow this carrier inside a List/Map.
                t.value(event["output"], 1 if value["value"] == "true" else 0,
                        "original_comparison_number_carrier:" + name)
            else:
                t.value(event["output"], t.expected_json(value), "computed_arithmetic:" + name)
        summary = t.once(t.named("Text"), "original_computed_summary")
        final = transport(t.observed["finalOutput"])
        t.check(final["kind"] == "Text" and same_value(final, transport(summary["output"])),
                "computed_summary_reaches_original_return")
    if "clipboard" in expected:
        t.clipboard_number(expected["clipboard"]["value"])
    if "index" in expected:
        lookups = t.by_identifier("is.workflow.actions.getitemfromlist")
        t.check(len(lookups) == (1 if expected["index"]["lookup"] == "required" else 0),
                "actual_safe_lookup_execution_count")
    if t.export.requirement == "RP15":
        counters = []
        for event in t.by_identifier("is.workflow.actions.math"):
            params = t.actions[event["index"]].get("WFWorkflowActionParameters", {})
            reference = params.get("WFInput", {})
            if (type(reference) is dict and reference.get("WFSerializationType") == "WFTextTokenAttachment"
                    and reference.get("Value") == {"Type": "Variable", "VariableName": "calls"}):
                counters.append(event)
        t.check(len(counters) == 4, "actual_compound_rhs_evaluated_once")
        for index, event in enumerate(counters):
            t.value(event["output"], index + 1, "actual_rhs_counter_order")
        t.check(len(t.by_identifier("is.workflow.actions.setclipboard")) == 1,
                "single_original_compound_clipboard_effect")


def validate_typed(t: Trace) -> None:
    expected = t.export.record["expectedLanguageSemantics"]
    if t.export.requirement == "RP25":
        calls = expected["calls"]
        frames = t.function_frames("choose")
        t.check(len(frames) == len(calls), "original_default_call_count")
        call_order = ("omitted", "positional", "named", "missing") if "missing" in calls else ("omitted", "positional", "named")
        t.check(set(calls) == set(call_order), "original_default_call_names")
        for name, frame in zip(call_order, frames):
            value = calls[name]
            t.frame_arguments(frame, {}, {0: name != "omitted"})
            if value["present"]:
                t.value(frame["output"], value["value"], "original_default_value:" + name)
            else:
                t.check(void(frame["output"]), "original_optional_absence:" + name)
        if expected["finalKind"] == "Map":
            t.final({name: value["value"] for name, value in calls.items()})
        else:
            t.check(transport(t.observed["finalOutput"])["kind"] == "Text",
                    "original_optional_summary_text")
            # Presence and value were each observed in the genuine callee, not
            # inferred from string truthiness or from an empty callback.
    else:
        t.final(expected["fields"])
        frames = t.function_frames("forms")
        t.check(len(frames) == 3, "original_forms_call_count")
        for name, frame in zip(("omitted", "explicit", "named"), frames):
            t.value(frame["output"], expected["fields"][name], "original_forms_fields:" + name)
        effects = t.export.record["requiredEffects"]
        actual = [event for event in t.events if event["identifier"] in {item["action"] for item in effects}]
        t.check(len(actual) == len(effects), "original_native_effect_count")
        for event, effect in zip(actual, effects):
            t.check(event["identifier"] == effect["action"], "original_native_effect_order")
            t.parameter(event, effect["parameter"], effect["value"])



def _provider_inventory(t: Trace, providers: Any) -> None:
    """Every provider original must match one actually observed invocation."""
    t.check(type(providers) is dict and set(providers) == {"registrations", "invocations"},
            "original_provider_evidence")
    registrations, proofs = providers["registrations"], providers["invocations"]
    t.check(type(registrations) is list and type(proofs) is list
            and all(type(row) is dict for row in registrations + proofs),
            "complete_provider_inventory_shape")
    names = [row.get("identifier") for row in registrations]
    t.check(all(type(name) is str and name for name in names)
            and len(names) == len(set(names)) > 0, "complete_provider_registration_names")
    actual = [event for event in t.events if event["identifier"] in names]
    def identity(row: Any) -> tuple[str, str]:
        frame, invocation = row.get("frameId"), row.get("invocationId")
        t.check(type(frame) is str and frame and type(invocation) is str and invocation,
                "complete_provider_invocation_identity")
        return frame, invocation
    observed = {identity(event): event for event in actual}
    original = {identity(proof): proof for proof in proofs}
    t.check(len(observed) == len(actual) == len(original) == len(proofs) > 0
            and set(observed) == set(original), "complete_provider_invocation_bijection")
    for key, event in observed.items():
        proof = original[key]
        t.check(proof.get("identifier") == event["identifier"]
                and proof.get("actualClass") == event["actualClass"]
                and exact(proof.get("processedParameters"), event["processedParameters"])
                and exact(proof.get("output"), event["output"]),
                "complete_provider_original_matches_engine")


def _root_straight_line(t: Trace) -> None:
    """These two original capture scenarios execute every root action once."""
    rows = sorted(t.events, key=lambda event: event["prepareSequence"])
    t.check(len(t.frames) == 1 and all(event["frameId"] == t.root_id for event in rows)
            and [event["index"] for event in rows] == list(range(len(t.actions))),
            "complete_original_straight_line")
    t.check(all(event["identifier"] == t.actions[index]["WFWorkflowActionIdentifier"]
                for index, event in enumerate(rows)), "original_straight_line_identifiers")
    t.check(all(left["completionSequence"] < right["prepareSequence"]
                for left, right in zip(rows, rows[1:])),
            "original_straight_line_completion_order")


def _write_producer(t: Trace, write_index: int) -> int:
    reference = t.actions[write_index].get("WFWorkflowActionParameters", {}).get("WFInput")
    t.check(type(reference) is dict and set(reference) == {"WFSerializationType", "Value"}
            and reference["WFSerializationType"] == "WFTextTokenAttachment"
            and type(reference["Value"]) is dict, "original_write_input_attachment")
    value = reference["Value"]
    t.check(set(value) in ({"Type", "OutputUUID"}, {"Type", "OutputUUID", "OutputName"})
            and value["Type"] == "ActionOutput" and type(value["OutputUUID"]) is str,
            "original_write_input_output_edge")
    indices = [index for index, action in enumerate(t.actions)
               if action.get("WFWorkflowActionParameters", {}).get("UUID") == value["OutputUUID"]]
    t.check(len(indices) == 1 and indices[0] < write_index, "original_write_has_preceding_producer")
    return indices[0]


def _original_overwrite_value(t: Trace, index: int) -> Any:
    """Read literal overwrites from these authenticated original native graphs.

    This is deliberately limited to the real Number/Text/List/Bool-map literal
    constructors used by the two capture scenarios. No recorder supplies a
    substitute expected-value table and no native action is evaluated here.
    """
    action = t.actions[index]
    identifier = action["WFWorkflowActionIdentifier"]
    fields = action.get("WFWorkflowActionParameters", {})
    if identifier == "is.workflow.actions.number":
        value = fields.get("WFNumberActionNumber")
        t.check(type(value) in (int, float) and math.isfinite(value), "original_number_overwrite")
        return value
    if identifier == "is.workflow.actions.gettext":
        value = source_literal(action)
        t.check(type(value) is str, "original_text_overwrite")
        return value
    if identifier == "is.workflow.actions.list":
        items = fields.get("WFItems")
        t.check(type(items) is list and bool(items), "original_list_overwrite")
        result = []
        for item in items:
            t.check(type(item) is dict and set(item) == {"WFItemType", "WFValue"}
                    and type(item["WFItemType"]) is int and item["WFItemType"] == 0
                    and type(item["WFValue"]) is str, "original_list_literal_item")
            result.append(item["WFValue"])
        return result
    if identifier == "is.workflow.actions.dictionary":
        wrapper = fields.get("WFItems")
        t.check(type(wrapper) is dict and set(wrapper) == {"WFSerializationType", "Value"}
                and wrapper["WFSerializationType"] == "WFDictionaryFieldValue"
                and type(wrapper["Value"]) is dict
                and set(wrapper["Value"]) == {"WFDictionaryFieldValueItems"},
                "original_map_overwrite")
        items = wrapper["Value"]["WFDictionaryFieldValueItems"]
        t.check(type(items) is list and bool(items), "original_map_literal_items")
        result = {}
        for item in items:
            t.check(type(item) is dict and set(item) == {"WFItemType", "WFKey", "WFValue"}
                    and type(item["WFItemType"]) is int and item["WFItemType"] == 4,
                    "original_map_bool_literal")
            key = source_literal({"WFWorkflowActionParameters": {"WFTextActionText": item["WFKey"]}})
            value = item["WFValue"]
            t.check(type(key) is str and key not in result and type(value) is dict
                    and set(value) == {"WFSerializationType", "Value"}
                    and value["WFSerializationType"] == "WFNumberSubstitutableState"
                    and type(value["Value"]) is bool, "original_map_literal_key_and_value")
            result[key] = value["Value"]
        return result
    raise FixtureRejected("UNMODELED_ORIGINAL_CAPTURE_OVERWRITE")


def _capture_write_boundary(t: Trace, capture: Any, consumer: Any, expected_before: Any) -> None:
    """Prove actual initial write, capture, later overwrite, then consumption."""
    index = capture["index"]
    original = t.actions[index]
    variable_name = None
    if original["WFWorkflowActionIdentifier"] == "is.workflow.actions.getvariable":
        ref = original.get("WFWorkflowActionParameters", {}).get("WFVariable")
        t.check(type(ref) is dict and set(ref) == {"WFSerializationType", "Value"}
                and ref["WFSerializationType"] == "WFTextTokenAttachment"
                and type(ref["Value"]) is dict and set(ref["Value"]) == {"Type", "VariableName"}
                and ref["Value"]["Type"] == "Variable"
                and type(ref["Value"]["VariableName"]) is str, "original_capture_variable")
        variable_name = ref["Value"]["VariableName"]
        writes = [i for i, action in enumerate(t.actions)
                  if action["WFWorkflowActionIdentifier"] == "is.workflow.actions.setvariable"
                  and action.get("WFWorkflowActionParameters", {}).get("WFVariableName") == variable_name]
    else:
        t.check(original["WFWorkflowActionIdentifier"] == "is.workflow.actions.getclipboard",
                "original_capture_clipboard")
        writes = [i for i, action in enumerate(t.actions)
                  if i < consumer["index"]
                  and action["WFWorkflowActionIdentifier"] == "is.workflow.actions.setclipboard"]
    t.check(len(writes) == 2 and writes[0] < index < writes[1] < consumer["index"],
            "original_capture_two_write_boundary")
    before, after = [t.once(t.at(i, frame=t.root_id), "original_capture_write") for i in writes]
    producer_indices = [_write_producer(t, i) for i in writes]
    expected_after = _original_overwrite_value(t, producer_indices[1])
    t.check(not same_value(json_value(expected_before), json_value(expected_after)),
            "original_later_write_changes_value")
    for write, producer_index, value in zip((before, after), producer_indices,
                                            (expected_before, expected_after)):
        producer = t.once(t.at(producer_index, frame=t.root_id), "original_write_producer")
        t.value(producer["output"], value, "original_write_literal_computed")
        t.parameter(write, "WFInput", value)
        if variable_name is not None:
            t.parameter(write, "WFVariableName", variable_name)
        t.check(producer["completionSequence"] < write["prepareSequence"],
                "original_write_after_actual_producer")
    t.check(before["completionSequence"] < capture["prepareSequence"]
            and capture["completionSequence"] < after["prepareSequence"]
            and after["completionSequence"] < consumer["prepareSequence"],
            "actual_write_capture_overwrite_consumption_order")


def _provider(t: Trace, identifier: str, expected: dict[str, Any]) -> dict[str, Any]:
    """Require the original provider invocation, never a builtin substitute."""
    event = t.once(t.by_identifier(identifier), "original_provider:" + identifier)
    providers = t.aux.get("providers")
    _provider_inventory(t, providers)
    matching = [row for row in providers["invocations"]
                if row.get("invocationId") == event["invocationId"]]
    proof = t.once(matching, "provider_original_invocation")
    t.check(proof.get("identifier") == identifier
            and proof.get("actualClass") == event["actualClass"]
            and proof.get("frameId") == event["frameId"],
            "provider_identity_matches_engine")
    registrations = [row for row in providers["registrations"]
                     if row.get("identifier") == identifier]
    registration = t.once(registrations, "provider_registered_original_identifier")
    t.check(registration.get("actualClass") == event["actualClass"]
            and registration.get("nativePlatform") == "iOS"
            and type(registration.get("implementationSource")) is dict
            and type(registration.get("implementationBinary")) is dict
            and type(registration.get("loadedImage")) is dict
            and registration["loadedImage"].get("platform") == 7
            and type(registration["loadedImage"].get("path")) is str
            and bool(registration["loadedImage"]["path"]),
            "actual_ios_provider_registration")
    t.check(exact(proof.get("processedParameters"), event["processedParameters"])
            and exact(proof.get("output"), event["output"]),
            "provider_original_value_trace")
    for name, value in expected.items():
        t.parameter(event, name, value)
    return event


def _rp12_child(t: Trace, name: str, arguments: dict[int, Any], expected: Any,
                presence: dict[int, bool] | None = None) -> dict[str, Any]:
    frame = t.function(name, arguments, expected, presence)
    t.check(len(t.frames) == 2, "exact_original_single_call_frame_count")
    return frame


def _literal_order(t: Trace, prefix: str, wanted: list[str]) -> None:
    events = t.marker_events(prefix)
    actual = [source_literal(t.actions[event["index"]]) for event in events]
    t.check(exact(actual, wanted), "original_literal_execution_count_and_written_order")
    t.check(all(left["completionSequence"] < right["prepareSequence"]
                for left, right in zip(events, events[1:])),
            "original_effect_order_is_causal")


def _default_arguments(t: Trace, original: dict[str, Any]) -> None:
    case = t.export.case_id
    family = original["family"]
    earlier = case == "default_effects/earlier_parameter_scope" or original["oracleKind"] == "caller-scope"
    frame = t.once(t.function_frames("c01Defaults"), "original_default_frame")
    t.check(len(t.frames) == 2, "single_default_call")
    if earlier:
        t.frame_arguments(frame, {}, {0: False, 1: False})
        t.value(frame["output"], "P15_C01_DEFAULT_A", "earlier_callee_parameter_default")
        t.literal_count("P15_C01_DEFAULT_A", 1)
        t.literal_count("CALLER_A", 1 if original.get("caller") else 0)
        return
    call = original["call"]
    index = int(re.search(r"(?:call_|calls\[)([0-3])", case)[1])
    supplied = ({}, {0: "P15_C01_EXPLICIT_A"}, {1: "P15_C01_EXPLICIT_B"},
                {0: "P15_C01_EXPLICIT_A", 1: "P15_C01_EXPLICIT_B"})[index]
    default_a, default_b = "P15_C01_DEFAULT_A", "P15_C01_DEFAULT_B"
    if family == "default_guards":
        supplied = ({}, {0: "explicit"}, {1: "explicit"},
                    {0: "first", 1: "second"})[index]
    t.frame_arguments(frame, supplied, {0: 0 in supplied, 1: 1 in supplied})
    for number, literal in ((0, default_a), (1, default_b)):
        t.literal_count(literal, 0 if number in supplied else 1)
    for literal in set(supplied.values()):
        t.literal_count(literal, list(supplied.values()).count(literal))
    t.value(frame["output"], supplied.get(1, default_b), "original_default_result")
    # Actual pre-call producers retain the source's authored order. The signed
    # source and original structural oracle already bind each argument edge.
    markers = [source_literal(t.actions[event["index"]])
               for event in t.events if event["frameId"] == t.root_id
               and event["identifier"] == "is.workflow.actions.gettext"
               and source_literal(t.actions[event["index"]]) in supplied.values()]
    written = re.findall(r'text\("([^"]*)"\)', call)
    t.check(exact(markers, written), "supplied_default_arguments_execute_in_source_order")


def _resize(t: Trace, width: int, height: int | None,
            numeric_order: list[int] | None = None) -> None:
    event = t.once(t.by_identifier("is.workflow.actions.image.resize"), "original_resize")
    t.parameter(event, "WFImageResizeWidth", width)
    if height is not None:
        t.parameter(event, "WFImageResizeHeight", height)
    observed = t.aux.get("image")
    t.check(type(observed) is dict and observed.get("invocationId") == event["invocationId"]
            and observed.get("frameId") == event["frameId"],
            "image_observation_is_actual_resize")
    # The owner binds these two complete encoded images to the same actual
    # UIImage/CGImage objects at start/finish. Dimensions are measured, not
    # assigned from the expected width and height.
    incoming = observed.get("input")
    outgoing = observed.get("output")
    for label, item in (("input", incoming), ("output", outgoing)):
        t.check(type(item) is dict and set(item) == {"nativeClass", "pixelWidth", "pixelHeight",
                                                    "encodedBytes", "encodedSHA256", "originalPin"},
                "actual_image_" + label + "_shape")
        t.check(type(item["pixelWidth"]) is int and item["pixelWidth"] > 0
                and type(item["pixelHeight"]) is int and item["pixelHeight"] > 0
                and type(item["encodedBytes"]) is int and item["encodedBytes"] > 0,
                "actual_image_" + label + "_dimensions")
    t.check(outgoing["pixelWidth"] == width, "original_resize_width")
    if height is not None:
        t.check(outgoing["pixelHeight"] == height, "original_resize_height")
    else:
        # Only an observed original aspect ratio determines an auto height;
        # permit integer pixel rounding, not an invented fixture dimension.
        ratio_height = incoming["pixelHeight"] * width / incoming["pixelWidth"]
        t.check(abs(outgoing["pixelHeight"] - ratio_height) <= 1, "original_auto_resize_aspect_ratio")
    t.check(exact(observed.get("nativeInput"), event["input"])
            and exact(observed.get("nativeOutput"), event["output"]),
            "image_objects_match_actual_action_values")
    if numeric_order is not None:
        actual = []
        for row in t.events:
            if row["identifier"] == "is.workflow.actions.number":
                literal = t.actions[row["index"]].get("WFWorkflowActionParameters", {}).get("WFNumberActionNumber")
                if type(literal) in (int, float) and literal in numeric_order:
                    t.value(row["output"], literal, "actual_resize_number_producer")
                    actual.append(literal)
        t.check(exact(actual, numeric_order), "resize_argument_evaluation_order")


def validate_rp12(t: Trace) -> None:
    case, original = t.export.case_id, t.export.record["originalCase"]
    t.check(original["mapId"] == case, "original_rp12_case_identity")
    kind = original["oracleKind"]
    t.final_void()
    if kind == "written":
        _literal_order(t, "P15_C01_", original["order"])
        if original["native"]:
            _provider(t, "com.example.c01.order", {"A": "P15_C01_A", "B": "P15_C01_B"})
            t.check(len(t.frames) == 1, "custom_call_is_not_substituted_function")
        else:
            _rp12_child(t, "c01Function", {0: "P15_C01_A", 1: "P15_C01_B", 2: "P15_C01_C"},
                        "P15_C01_A", {0: True, 1: True, 2: True})
    elif kind == "written-image":
        _resize(t, 101, 202, [202, 101])
    elif case.startswith("flow/"):
        _rp12_child(t, "c01Flow", {0: 1, 1: 1}, 1, {0: True, 1: True})
        assigned = [event for event in t.by_identifier("is.workflow.actions.setvariable")
                    if t.actions[event["index"]].get("WFWorkflowActionParameters", {}).get("WFVariableName") == "value"]
        t.check(bool(assigned), "original_assignment_before_read")
        t.value(assigned[-1]["input"], 1, "actual_assigned_value")
        frame = t.function_frames("c01Flow")[0]
        t.check(assigned[-1]["completionSequence"] < frame["startSequence"],
                "written_assignment_precedes_callee")
    elif kind in ("defaults", "guards", "caller-scope") or case == "default_effects/earlier_parameter_scope":
        _default_arguments(t, original)
    elif kind == "scalar":
        a = ("value:" if case.endswith("_fstring") else "") + "P15_C01_INITIAL"
        _literal_order(t, "P15_C01_", ["P15_C01_INITIAL", "P15_C01_NEW"])
        if "custom" in case:
            _provider(t, "com.example.c01.order", {"A": a, "B": "P15_C01_NEW"})
            t.check(len(t.frames) == 1, "snapshot_custom_call_remains_native")
        else:
            _rp12_child(t, "c01Pair", {0: a, 1: "P15_C01_NEW"}, a, {0: True, 1: True})
    elif kind == "snapshot-image":
        _resize(t, 12, 99, [12, 99])
    elif kind == "shadow":
        _rp12_child(t, "c01Pair", {0: "outer", 1: "changed"}, "outer", {0: True, 1: True})
        t.literal_count("changed", 1)
    elif kind == "standalone":
        t.literal_count("unused", 1)
        t.check(len(t.frames) == 1, "standalone_void_no_hidden_call")
    elif kind == "nested-custom":
        _literal_order(t, "P15_C01_", ["P15_C01_FIRST", "P15_C01_SECOND", "P15_C01_THIRD"])
        event = _provider(t, "com.example.c01.order",
                          {"A": "P15_C01_THIRD", "B": "P15_C01_SECOND"})
        provider_value = transport(event["output"])
        t.check(provider_value["kind"] == "Text", "declared_original_provider_text_output")
        frame = t.once(t.function_frames("c01Pair"), "nested_original_pair")
        fields = t.frame_arguments(frame, {1: "P15_C01_FIRST"}, {0: True, 1: True})
        t.check("arg_0" in fields and same_value(transport(fields["arg_0"]), provider_value),
                "actual_provider_output_reaches_outer_argument")
        t.check(same_value(transport(frame["output"]), provider_value)
                and event["completionSequence"] < frame["startSequence"],
                "nested_provider_evaluates_once_before_outer_call")
        t.check(len(t.frames) == 2, "nested_original_frame_count")
    elif kind == "aggregate":
        captured = ["prefix", "initial"] if case.endswith("/list") else {"key": "initial"}
        _rp12_child(t, "c01Aggregate", {0: captured, 1: "changed"}, "changed",
                    {0: True, 1: True})
        t.literal_count("initial", 1)
        t.literal_count("changed", 1)
    elif kind == "accepted-custom":
        _provider(t, "com.example.c02.binding", {"A": 11, "B": "selected"})
        t.check(len(t.frames) == 1, "explicit_primary_native_call")
    elif kind == "accepted-general":
        match = re.fullmatch(r"accepted_bindings/general\[([0-9]+)\]", case)
        t.check(match is not None, "original_accepted_general_identity")
        number = int(match[1])
        if number < 2:
            event = t.once(t.by_identifier("is.workflow.actions.number"), "actual_zero_number")
            t.value(event["output"], 0, "zero_not_missing")
        elif number < 4:
            t.literal_count("", 1)
        elif number < 7:
            _resize(t, 800, None if number == 4 else 600)
        elif number < 10:
            args = ({0: 0}, {0: 1, 1: 3}, {0: 1, 1: 2})[number - 7]
            _rp12_child(t, "c02Choose", args, args[0], {0: True, 1: number != 7})
        elif number < 12:
            _rp12_child(t, "c02Alias", {0: 1}, 1, {0: True})
        elif number < 14:
            _rp12_child(t, "c02Names", {0: 1, 1: 2}, 1, {0: True, 1: True})
        else:
            name = "c02Optional" if number == 14 else "c02Nullable"
            frame = t.once(t.function_frames(name), "original_void_user_function")
            t.frame_arguments(frame, {}, {0: number == 15})
            t.check(void(frame["output"]) and len(t.frames) == 2, "void_does_not_leak_comment")
    else:
        raise FixtureRejected("UNMODELED_ORIGINAL_RP12_CASE:" + case)



def _point_value(t: Trace, name: str, expected: Any, frame: str | None = None) -> dict[str, Any]:
    event = t.once(t.point(name, frame=frame), "source_point:" + name)
    t.value(event["output"], expected, "source_point_value:" + name)
    return event


def _loop_collection(t: Trace, name: str, expected: list[Any]) -> None:
    event = t.once(t.point(name), "original_loop_collection:" + name)
    value = event["output"]
    # WorkflowKit may represent a loop's collection with its own content
    # collection. Preserve that observed kind and check its actual cardinality;
    # never apply this rule to optional absence or a scalar return.
    if value["kind"] == "ContentCollection" and len(value["value"]) == 1:
        contained = value["value"][0]
        if contained["kind"] == "List":
            value = contained
    t.check(value["kind"] in ("List", "ContentCollection")
            and len(value["value"]) == len(expected), "original_loop_cardinality:" + name)
    for index, (item, wanted) in enumerate(zip(value["value"], expected)):
        t.value(item, wanted, "original_loop_element:" + name + ":" + str(index))


def _caller_envelope(t: Trace, frame: dict[str, Any], caller: Any) -> None:
    fields = t.mapping(frame["input"], "actual_private_caller_envelope")
    t.check("_cherri_caller_input" in fields, "caller_field_is_present")
    t.value(fields["_cherri_caller_input"], caller, "exact_original_caller_in_child")


def _json_from_observed(t: Trace, value: dict[str, Any], label: str) -> Any:
    """Retain an actual explicitly recorded caller specimen, not a fixed oracle."""
    value = transport(value)
    kind = value["kind"]
    t.check(kind in ("Bool", "Number", "Text", "Null", "List", "Map"), label + "_json_kind")
    if kind == "List":
        return [_json_from_observed(t, item, label + "_item") for item in value["value"]]
    if kind == "Map":
        return {name: _json_from_observed(t, item, label + "_field") for name, item in value["value"].items()}
    return value["value"]


def validate_rp14(t: Trace) -> None:
    _root_straight_line(t)
    expected = t.export.record["expectedLanguageSemantics"]
    provider = _provider(t, "com.example.p15.typed-capture", {})
    params = t.params(provider)
    for name, contract in expected["capturedValues"].items():
        point = t.once(t.point("capture_" + name), "original_typed_capture:" + name)
        value = contract["value"]
        if name == "bool":
            # This is the original standalone Number0/1 carrier, not a claim
            # that CFBoolean and NSNumber are the same native type.
            value = int(value)
        captured = t.value(point["output"], value, "captured_before_write:" + name)
        t.check(name in params and same_value(transport(params[name]), captured),
                "saved_typed_capture_reaches_provider:" + name)
        t.check(point["completionSequence"] < provider["prepareSequence"],
                "capture_is_before_provider:" + name)
        _capture_write_boundary(t, point, provider, value)
    t.clipboard(expected["finalClipboard"])
    t.final_void()
    t.check(len(t.frames) == 1, "typed_capture_has_no_helper_frame")


def validate_brg10(t: Trace) -> None:
    _root_straight_line(t)
    expected = t.export.record["expectedLanguageSemantics"]
    _literal_order(t, "P15_C01_", expected["namedArgumentOrder"])
    provider = _provider(t, "com.example.c01.order", expected["namedBindings"])
    effects = [t.once(t.point(name), name) for name in ("effect_B", "effect_A")]
    t.check(effects[0]["completionSequence"] < effects[1]["prepareSequence"]
            and effects[1]["completionSequence"] < provider["prepareSequence"],
            "named_effects_before_real_consumer")
    variable = _point_value(t, "variable_capture", expected["capturedNumber"])
    clipboard = _point_value(t, "clipboard_capture", expected["capturedClipboard"])
    _capture_write_boundary(t, variable, provider, expected["capturedNumber"])
    _capture_write_boundary(t, clipboard, provider, expected["capturedClipboard"])
    observation = _point_value(t, "observation", expected["expectedClipboard"])
    t.clipboard(expected["expectedClipboard"])
    writes = t.by_identifier("is.workflow.actions.setclipboard")
    t.check(bool(writes) and observation["completionSequence"] < writes[-1]["prepareSequence"],
            "original_computed_observation_precedes_final_clipboard")
    t.final_void()
    t.check(len(t.frames) == 1, "joined_capture_no_substitute_child")


def validate_brg14(t: Trace) -> None:
    expected, case = t.export.record["expectedLanguageSemantics"], t.export.case_id
    if case == "joined_values":
        t.final_void()
        _point_value(t, "if_result", expected["branch"]["value"])
        choice = t.variant["menuSelections"][0]
        t.check(choice in expected["menuValues"], "original_menu_selection")
        _point_value(t, "menu_result", int(expected["menuValues"][choice]))
        selected = "false_yield" if choice == "A" else "true_yield"
        unselected = "true_yield" if choice == "A" else "false_yield"
        t.point(selected, count=1)
        t.point(unselected, count=0)
        menu = t.once(t.point("menu_start"), "actual_original_menu")
        ui = t.aux.get("ui")
        t.check(type(ui) is dict and ui.get("selected") == [choice]
                and ui.get("menuInvocations") == [menu["invocationId"]],
                "actual_menu_ui_selection_matches_native")
        for name, values in (("zero_result", expected["zeroIterationResult"]),
                             ("many_result", expected["threeIterationResult"]),
                             ("each_result", expected["forResult"])):
            _loop_collection(t, name, values)
        for event in t.point("empty_yield", count=3):
            t.value(event["output"], "", "actual_empty_text_yield")
        each = t.point("each_yield", count=2)
        for event, value in zip(each, expected["forResult"]):
            t.value(event["output"], value, "original_for_item")
        t.literal_count("unexecuted", 0)
        joined = t.once(t.point("joined_text"), "original_joined_interpolation")
        rendered = t.scalar(joined["output"], "Text", "actual_joined_text")
        clipboard = t.once(t.point("clipboard"), "original_joined_clipboard")
        fields = t.params(clipboard)
        t.check("WFInput" in fields, "actual_joined_clipboard_input")
        t.value(fields["WFInput"], rendered, "computed_joined_text_consumed")
        t.clipboard(rendered)
        t.literal_count(expected["incidentalTail"], 1)
    elif case == "both_branches_return":
        t.final(expected["value"])
        t.literal_count(expected["value"], 1)
        t.literal_count(expected["unselectedReturn"], 0)
        t.point("early_output", count=1)
    elif case == "main_early_return":
        t.final_void()
        t.literal_count(expected["continuedText"], 1)
        t.literal_count(expected["unselectedReturn"], 0)
        t.point("early_output", count=0)
    elif case == "main_bare_return":
        t.final_void()
        t.literal_count(expected["incidentalText"], 1)
        t.point("clear_return", count=1)
        t.point("bare_output", count=1)
    elif case == "zero_iteration_return":
        t.final_void()
        t.literal_count(expected["unreachedReturn"], 0)
        t.point("void_boundary", count=1)
    elif case in ("child_early_return", "child_bare_return"):
        t.final_void()
        frame = t.once(t.function_frames("child"), "original_child_frame")
        t.check(len(t.frames) == 2, "original_parent_child_count")
        continued = t.literal_count(expected["continuedText"], 1)[0]
        t.check(frame["finishSequence"] < continued["prepareSequence"],
                "parent_continues_after_actual_child_exit")
        if case == "child_early_return":
            t.value(frame["output"], expected["childValue"], "actual_child_early_return")
            t.literal_count(expected["unselectedChildReturn"], 0)
        else:
            t.check(void(frame["output"]), "bare_child_clears_incidental_value")
            t.literal_count(expected["childIncidentalText"], 1)
    else:
        raise FixtureRejected("UNMODELED_ORIGINAL_BRG14_CASE")
    if not case.startswith("child_"):
        t.check(len(t.frames) == 1, "original_main_only_frame_count")


def _same_input_texts(t: Trace, names: tuple[str, ...]) -> dict[str, str]:
    values = {}
    for name in names:
        event = t.once(t.point(name, frame=t.root_id), "caller_observation:" + name)
        values[name] = t.scalar(event["output"], "Text", "caller_text:" + name)
    t.check(len(set(values.values())) == 1, "caller_text_preserved_before_and_after")
    return values


def validate_rp26(t: Trace) -> None:
    expected = t.export.record["expectedLanguageSemantics"]
    contract = t.variant["inputContract"]
    incoming = contract["dictionary"]
    t.value(t.observed["rootInput"], incoming, "exact_original_rp26_dictionary_start")
    if contract["originalDispatchSelection"]:
        t.check(contract["originalRowName"] == "valid_private_markers"
                and incoming["function"] == "inspect", "original_private_dispatch_row")
        t.check(len(t.frames) == 1, "private_dispatch_does_not_execute_main_children")
        for point in ("before", "between", "after", "outer_call", "main_terminal"):
            t.point(point, count=0)
        t.point("inspect_result", count=1, frame=t.root_id)
        t.final({"payload": incoming["arg_0"],
                 "caller": incoming["_cherri_caller_input"],
                 "shortcut": incoming["_cherri_caller_input"]})
        # This proves the authored two-predicate selection, not validation of
        # every otherwise malformed complete private envelope.
        return
    t.check(len(t.frames) == 5, "original_rp26_nested_and_void_frame_count")
    lookalike = expected["lookalikeUserValue"]
    inspected = {"payload": lookalike, "caller": incoming, "shortcut": incoming}
    outer = {"inner": inspected, "caller": incoming, "shortcut": incoming}
    outer_frame = t.function("outer", {0: lookalike}, outer, {0: True})
    inner_frame = t.function("inspect", {0: lookalike}, inspected, {0: True})
    t.check(inner_frame["parentFrameId"] == outer_frame["frameId"]
            and outer_frame["parentFrameId"] == t.root_id,
            "original_rp26_nested_call_topology")
    for frame in (outer_frame, inner_frame):
        _caller_envelope(t, frame, incoming)
    for name, incidental in (("bare", "RP26_BARE_INCIDENTAL"),
                             ("falling", "RP26_FALLTHROUGH_INCIDENTAL")):
        frame = t.once(t.function_frames(name), "original_void_frame:" + name)
        t.check(frame["parentFrameId"] == t.root_id and void(frame["output"]),
                "original_void_child_boundary:" + name)
        _caller_envelope(t, frame, incoming)
        t.literal_count(incidental, 1)
    texts = _same_input_texts(t, ("before", "between", "after"))
    if expected["mainTerminalMode"] == "value":
        t.final({"before": texts["before"], "returned": outer,
                 "between": texts["between"], "after": texts["after"]})
    else:
        t.final_void()


def validate_brg15(t: Trace) -> None:
    expected = t.export.record["expectedLanguageSemantics"]
    caller = t.aux.get("inputJSON")
    t.check(type(caller) is dict and bool(caller), "recorded_nonempty_caller_specimen")
    t.value(t.observed["rootInput"], caller, "actual_original_nonempty_caller_start")
    routes, recursions = t.function_frames("route"), t.function_frames("recurse")
    t.check(len(routes) == 3 and len(recursions) == 9 and len(t.frames) == 13,
            "complete_original_recursive_frame_inventory")
    wanted_values = (expected["omittedValue"], expected["emptyValue"], expected["suppliedValue"])
    results: dict[str, Any] = {}
    for index, (name, route, value) in enumerate(zip(expected["parameterModes"], routes, wanted_values)):
        t.check(route["parentFrameId"] == t.root_id, "original_route_parent")
        t.frame_arguments(route, {} if index == 0 else {0: value}, {0: index != 0})
        _caller_envelope(t, route, caller)
        nested = recursions[index * 3:index * 3 + 3]
        parent = route["frameId"]
        for depth, frame in zip((2, 1, 0), nested):
            t.check(frame["parentFrameId"] == parent, "actual_original_recursion_topology")
            t.frame_arguments(frame, {0: depth, 1: value}, {0: True, 1: True})
            _caller_envelope(t, frame, caller)
            t.value(frame["output"], value, "typed_value_preserved_across_recursion")
            parent = frame["frameId"]
        result = {"value": value, "caller": caller, "shortcut": caller}
        t.value(route["output"], result, "original_route_result:" + name)
        results[name] = result
    t.point("default_value", count=1)
    texts = _same_input_texts(t, ("before", "after"))
    t.final(dict(results, before=texts["before"], after=texts["after"]))


def validate_signing_runtime(t: Trace) -> None:
    expected = t.export.record
    live = t.aux.get("liveSigning")
    t.check(type(live) is dict and live.get("caseId") == t.export.case_id
            and live.get("variant") == t.variant["liveSigningEntry"],
            "original_live_signing_entry_variant")
    t.check(live.get("currentUnsigned", {}).get("sha256") == t.aux.get("unsignedSHA256")
            and live.get("signedArtifact", {}).get("sha256") == t.aux.get("signedSHA256"),
            "executed_artifact_is_this_entry_current_B")
    # Both dialects contain the original B producer, even where V2 intentionally
    # ends at a Void boundary. Empty output alone cannot distinguish stale A.
    expected_text = expected["expectedObservations"]["intermediateText"]
    t.literal_count(expected_text, 1)
    old_text = expected["expectedObservations"]["earlierTextForbidden"]
    t.literal_count(old_text, 0)
    if t.export.dialect == "legacy":
        t.final(expected_text)
    else:
        t.final_void()
    t.check(len(t.frames) == 1, "original_signing_runtime_not_helper_graph")


def validate_semantics(export: Any, variant: dict[str, Any], observed: dict[str, Any],
                       actions: list[dict[str, Any]], auxiliary: dict[str, Any]) -> dict[str, Any]:
    trace = Trace(export, variant, observed, actions, auxiliary)
    validators = {
        "flow": validate_flow, "loops": validate_loops, "numeric": validate_numeric,
        "typed": validate_typed, "rp12": validate_rp12, "signing": validate_signing_runtime,
    }
    if export.group == "supplement":
        validators_by_requirement = {
            "RP14": validate_rp14, "BRG10": validate_brg10, "BRG14": validate_brg14,
            "RP26": validate_rp26, "BRG15": validate_brg15,
        }
        require(export.requirement in validators_by_requirement, "SEMANTIC_SUPPLEMENT_REQUIREMENT")
        validators_by_requirement[export.requirement](trace)
    else:
        require(export.group in validators, "SEMANTIC_ORIGINAL_GROUP")
        validators[export.group](trace)
    return trace.completed_case()
