"""Synthetic causal controls only; these fixtures are never native evidence."""
from __future__ import annotations

import base64
import copy
import hashlib
import json
import plistlib
import unittest

import native_contract_fixtures as original
from native_complete_cohort_observation import native_value, canonical
from native_complete_cohort_semantics import void
from shortcut_library_identity import typed_tree
import dedicated53_packets as packets
import dedicated53_observation as observation
import dedicated53_semantics as semantics

TOKEN = "1234567890abcdef1234567890abcdef"
NONCE = "abcdef1234567890abcdef1234567890"
CALLER_UUID = "22222222-2222-4222-8222-222222222222"
TARGET_UUID = "33333333-3333-4333-8333-333333333333"
SOURCE = "a" * 40
TREE = "b" * 40


def blob(document):
    raw = plistlib.dumps(document)
    return raw, {"unsignedBase64": base64.b64encode(raw).decode(),
                 "unsignedSha256": hashlib.sha256(raw).hexdigest(), "unsignedBytes": len(raw)}


def fixture_packet(key="M02/exact_native/actions_0", actions=None):
    """Protocol scaffolding; the actual Go producer remains the source authority."""
    case = packets.CASE_BY_KEY[key]
    if actions is None:
        actions = [] if key in packets.EMPTY_TARGETS else [{"WFWorkflowActionIdentifier": semantics.PREFIX + "nothing"}]
    document = {"WFWorkflowName": "M02_NATIVE", "WFWorkflowActions": copy.deepcopy(actions),
                "OriginalUnknownField": {"false": False, "zero": 0, "empty": "", "list": [], "map": {}}}
    source = b"synthetic protocol control, not an authored native execution"
    raw, encoded = blob(document)
    slots = [{"name": name, "authoredType": "Void", "present": False, "expectedValue": None}
             for name in case.slots]
    if case.requirement == "FN04":
        slots = [{"name": name, "authoredType": "Text", "present": True, "expectedValue": None}
                 for name in case.slots]
    fixture = {"schema": original.EXPORT_SCHEMA, "requirement": case.requirement, "caseId": case.case_id,
               "originalTest": case.original_test, "originalGraphOracle": case.oracle,
               "compileFilename": case.filename, "sourceBase64": base64.b64encode(source).decode(),
               "sourceSha256": original.sha(source), "sourceBytes": len(source), **encoded,
               "actionCount": len(actions), "observationMode": case.mode, "slots": slots,
               "requiredEffects": ["omitted:FIRST", "omitted:SECOND"] if case.case_id.startswith("effects/") else [],
               "nativeExecuted": False, "formalAcceptanceGranted": False}
    target_name = "CherriD53_" + case.requirement + "_" + hashlib.sha256(case.case_id.encode()).hexdigest()[:16] + "_" + TOKEN
    target = copy.deepcopy(document); target["WFWorkflowName"] = target_name
    indices = []
    for index, action in enumerate(target["WFWorkflowActions"]):
        if action["WFWorkflowActionIdentifier"] == semantics.PREFIX + "runworkflow":
            params = action["WFWorkflowActionParameters"]
            params["WFWorkflowName"] = target_name
            params["WFWorkflow"]["workflowName"] = target_name
            indices.append(index)
    _, target_body = blob(target)
    target_packet = {"name": target_name, "filename": target_name + ".shortcut", **target_body,
                     "actionCount": len(actions)}
    caller = None
    if case.requirement == "M02":
        name = "CherriD53Caller_" + hashlib.sha256(case.case_id.encode()).hexdigest()[:16] + "_" + TOKEN
        uuid_bytes = bytearray(hashlib.sha256(("dedicated53-caller:" + case.case_id + ":" + TOKEN).encode()).digest()[:16])
        uuid_bytes[6] = (uuid_bytes[6] & 15) | 64
        uuid_bytes[8] = (uuid_bytes[8] & 63) | 128
        h = uuid_bytes.hex()
        action_uuid = h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
        caller_document = {"WFWorkflowName": name, "WFWorkflowActions": [{
            "WFWorkflowActionIdentifier": semantics.PREFIX + "runworkflow",
            "WFWorkflowActionParameters": {"WFWorkflowName": target_name,
                "WFWorkflow": {"isSelf": False, "workflowName": target_name}, "UUID": action_uuid}}]}
        _, caller_body = blob(caller_document)
        caller = {"name": name, "filename": name + ".shortcut", **caller_body, "actionCount": 1}
    return {"schema": packets.SCHEMA, "requirement": case.requirement, "caseId": case.case_id,
            "packetToken": TOKEN, "fixtureId": key, "canonicalFixture": fixture,
            "target": target_packet, "caller": caller,
            "transport": {"kind": "EXACT_NAME_AND_SELF_REFERENCE_ONLY", "originalNamePresent": True,
                          "originalName": "M02_NATIVE", "selfCallIndices": indices},
            "nativeExecuted": False, "formalAcceptanceGranted": False}


def mutate_workflow(packet, role, mutation):
    value = packet[role]
    document = plistlib.loads(base64.b64decode(value["unsignedBase64"]))
    mutation(document)
    _, encoded = blob(document)
    value.update(encoded, actionCount=len(document["WFWorkflowActions"]))


def nil():
    return {"present": False, "nativeClass": None, "kind": "NIL"}


def text(value):
    return {"present": True, "nativeClass": "NSString", "kind": "NSSTRING", "value": value}


def number(value):
    return {"present": True, "nativeClass": "NSNumber", "kind": "NSNUMBER",
            "cfTypeId": 22, "cfBooleanTypeId": 21, "value": value}


def boolean(value):
    return {"present": True, "nativeClass": "__NSCFBoolean", "kind": "CFBOOLEAN",
            "cfTypeId": 21, "cfBooleanTypeId": 21, "value": value}


def mapping(value):
    return {"present": True, "nativeClass": "NSDictionary", "kind": "NSDICTIONARY",
            "cardinality": len(value), "entries": [{"key": text(k), "value": v} for k, v in sorted(value.items())]}


def array(values):
    return {"present": True, "nativeClass": "NSArray", "kind": "NSARRAY",
            "cardinality": len(values), "items": values}


def content(values):
    return {"present": True, "nativeClass": "WFContentCollection", "kind": "WFCONTENTCOLLECTION",
            "itemContainerClass": "NSArray", "cardinality": len(values), "items": values}


def native(raw):
    return native_value(raw).semantic()


def setup(packet):
    checked = packets.validate_packet(packet, packet_token=TOKEN)
    registry = {}
    for role, workflow in checked["workflows"].items():
        registry[role] = {"name": workflow["packet"]["name"],
                          "workflowUUID": TARGET_UUID if role == "target" else CALLER_UUID,
                          "unsignedSHA256": workflow["packet"]["unsignedSha256"],
                          "signedSHA256": ("c" if role == "target" else "d") * 64,
                          "storedGraphSHA256": original.sha(typed_tree(workflow["document"]["WFWorkflowActions"])),
                          "actionCount": len(workflow["document"]["WFWorkflowActions"])}
    role = checked["rootRole"]
    context = {"compilerCommitSha": SOURCE, "compilerTreeSha": TREE, "sourceReceiptSHA256": "e" * 64,
               "builtHarnessCommitSha": "c" * 40, "controllerCommitSha": "d" * 40,
               "runId": "unit-not-native", "runNonce": NONCE, "deviceUdid": "44444444-4444-4444-8444-444444444444",
               "deviceRuntimeIdentifier": "com.apple.CoreSimulator.SimRuntime.iOS-27-0",
               "phaseId": "import-" + role + "-" + NONCE, "fixtureId": packet["fixtureId"],
               **{key: registry[role][key] for key in
                  ("name", "workflowUUID", "unsignedSHA256", "signedSHA256", "storedGraphSHA256")},
               "executionProtocol": observation.PROTOCOL, "platform": "iOS",
               "signedImportExercised": True, "construction": "actual-signed-imported-stored-workflow",
               "macOSDiagnostic": False, "receiverSelfTest": False, "packetToken": TOKEN,
               "packetSHA256": original.sha(canonical(packet)),
               "workflowRegistrySHA256": original.sha(canonical(registry)), "rootRole": role}
    return checked, registry, context


def empty_events(checked, registry):
    rows = []
    def emit(role, frame, kind, detail):
        rows.append({"schema": observation.VALUE_SCHEMA, "sequence": len(rows), "runNonce": NONCE,
                     "workflowUUID": registry[role]["workflowUUID"],
                     "unsignedSHA256": registry[role]["unsignedSHA256"],
                     "uptime": 100.0 + len(rows), "frameId": frame, "kind": kind, "detail": detail})
    emit("caller", "root", "frame-start", {"parentFrameId": None, "parentInvocationId": None,
        "storedWorkflowUUID": CALLER_UUID, "storedGraphSHA256": registry["caller"]["storedGraphSHA256"], "input": nil()})
    action = checked["workflows"]["caller"]["document"]["WFWorkflowActions"][0]
    identity = {"invocationId": "call", "index": 0, "actualUUID": action["WFWorkflowActionParameters"]["UUID"],
                "identifier": action["WFWorkflowActionIdentifier"], "actualClass": "WFRunWorkflowAction"}
    emit("caller", "root", "action-will-run", dict(identity, input=nil(), processedParameters=mapping({})))
    emit("target", "target", "frame-start", {"parentFrameId": "root", "parentInvocationId": "call",
        "storedWorkflowUUID": TARGET_UUID, "storedGraphSHA256": registry["target"]["storedGraphSHA256"], "input": nil()})
    emit("target", "target", "frame-finished", {"cancelled": False, "error": None, "output": nil(), "actionOutputsAtFinish": mapping({})})
    emit("caller", "root", "action-completed", dict(identity, error=None, inputAtCompletion=nil(),
        output=nil(), controllerPendingInput=nil()))
    emit("caller", "root", "frame-finished", {"cancelled": False, "error": None, "output": nil(), "actionOutputsAtFinish": mapping({})})
    return rows


def encoded(rows):
    return b"".join(json.dumps(row, sort_keys=True, allow_nan=False).encode() + b"\n" for row in rows)


def observed(packet, rows=None):
    checked, registry, context = setup(packet)
    if rows is None:
        rows = empty_events(checked, registry)
    result = observation.validate_action_values(encoded(rows), context=context, registry=registry, checked_packet=checked)
    return checked, result


def synthetic_trace():
    checked, registry, context = setup(fixture_packet())
    result = observation.validate_action_values(encoded(empty_events(checked, registry)),
                                               context=context, registry=registry, checked_packet=checked)
    return semantics.Trace(checked, result, {})


class Dedicated53PacketControls(unittest.TestCase):
    def test_entire_unknown_field_and_empty_target_preserved(self):
        packet = fixture_packet()
        checked = packets.validate_packet(packet, packet_token=TOKEN)
        self.assertEqual(len(checked["workflows"]["target"]["document"]["WFWorkflowActions"]), 0)
        self.assertEqual(checked["workflows"]["target"]["document"]["OriginalUnknownField"],
                         {"false": False, "zero": 0, "empty": "", "list": [], "map": {}})

    def test_unknown_native_value_changes_are_rejected(self):
        for key, value in (("false", 0), ("zero", False), ("empty", False), ("list", {}), ("map", [])):
            with self.subTest(field=key):
                packet = fixture_packet()
                checked = packets.validate_packet(packet, packet_token=TOKEN)
                before = checked["workflows"]["target"]["document"]["OriginalUnknownField"][key]
                self.assertNotEqual(type(before), type(value))
                mutate_workflow(packet, "target", lambda d: d["OriginalUnknownField"].__setitem__(key, value))
                with self.assertRaisesRegex(observation.FixtureRejected,
                                            "^DEDICATED53_COMPLETE_NAME_ONLY_TRANSFORMATION$"):
                    packets.validate_packet(packet, packet_token=TOKEN)

    def test_caller_identity_and_no_result_coercion(self):
        mutations = (
            lambda d: d["WFWorkflowActions"].append({"WFWorkflowActionIdentifier": "is.workflow.actions.output"}),
            lambda d: d["WFWorkflowActions"][0]["WFWorkflowActionParameters"]["WFWorkflow"].__setitem__("isSelf", True),
            lambda d: d["WFWorkflowActions"][0]["WFWorkflowActionParameters"].__setitem__("WFWorkflowName", "old"),
            lambda d: d["WFWorkflowActions"][0]["WFWorkflowActionParameters"].__setitem__("WFInput", "substitute"),
        )
        for index, mutation in enumerate(mutations):
            with self.subTest(mutation=index):
                packet = fixture_packet(); mutate_workflow(packet, "caller", mutation)
                with self.assertRaises(ValueError):
                    packets.validate_packet(packet, packet_token=TOKEN)

    def test_empty_allowance_is_not_generic(self):
        packet = fixture_packet("M02/main/empty_input_boundary", actions=[])
        with self.assertRaises(ValueError):
            packets.validate_packet(packet, packet_token=TOKEN)

    def test_empty_target_cannot_gain_marker(self):
        packet = fixture_packet()
        mutate_workflow(packet, "target", lambda d: d["WFWorkflowActions"].append(
            {"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"}))
        with self.assertRaises(ValueError):
            packets.validate_packet(packet, packet_token=TOKEN)

    def test_packet_token_and_claims(self):
        for field, value in (("nativeExecuted", True), ("formalAcceptanceGranted", True), ("packetToken", "0" * 32)):
            with self.subTest(field=field):
                packet = fixture_packet(); packet[field] = value
                with self.assertRaises(ValueError):
                    packets.validate_packet(packet, packet_token=TOKEN)

    def test_original_self_reference_only_names_change(self):
        action = {"WFWorkflowActionIdentifier": "is.workflow.actions.runworkflow", "WFWorkflowActionParameters": {
            "UUID": "55555555-5555-4555-8555-555555555555", "WFWorkflowName": "ORIGINAL",
            "WFWorkflow": {"isSelf": True, "workflowName": "ORIGINAL"}, "UnrelatedText": "ORIGINAL"}}
        packet = fixture_packet("FN04/nested_false", actions=[action])
        checked = packets.validate_packet(packet, packet_token=TOKEN)
        result = checked["workflows"]["target"]["document"]["WFWorkflowActions"][0]["WFWorkflowActionParameters"]
        self.assertEqual(result["UnrelatedText"], "ORIGINAL")
        self.assertEqual(result["UUID"], action["WFWorkflowActionParameters"]["UUID"])
        mutate_workflow(packet, "target", lambda d: d["WFWorkflowActions"][0]["WFWorkflowActionParameters"].__setitem__("UnrelatedText", "changed"))
        with self.assertRaises(ValueError):
            packets.validate_packet(packet, packet_token=TOKEN)


class Dedicated53FrameControls(unittest.TestCase):
    def test_real_empty_target_has_own_frame(self):
        checked, result = observed(fixture_packet())
        self.assertEqual(len(result["frames"]), 2)
        self.assertNotEqual(result["frames"]["root"]["workflowUUID"], result["frames"]["target"]["workflowUUID"])
        receipt = semantics.validate_semantics(checked, result, {})
        self.assertFalse(receipt["formalAcceptanceGranted"])

    def test_wrong_workflow_or_graph_or_parent_rejected(self):
        changes = (
            (2, "workflowUUID", CALLER_UUID),
            (2, "unsignedSHA256", "f" * 64),
            (2, "frameId", "root"),
        )
        for index, field, value in changes:
            with self.subTest(field=field):
                checked, registry, context = setup(fixture_packet())
                rows = empty_events(checked, registry); rows[index][field] = value
                with self.assertRaises(ValueError):
                    observation.validate_action_values(encoded(rows), context=context, registry=registry, checked_packet=checked)
        for field, value in (("storedGraphSHA256", "f" * 64), ("parentInvocationId", "missing"), ("parentFrameId", None)):
            with self.subTest(detail=field):
                checked, registry, context = setup(fixture_packet())
                rows = empty_events(checked, registry); rows[2]["detail"][field] = value
                with self.assertRaises(ValueError):
                    observation.validate_action_values(encoded(rows), context=context, registry=registry, checked_packet=checked)

    def test_missing_child_cannot_be_replaced_by_a_result(self):
        checked, registry, context = setup(fixture_packet())
        rows = empty_events(checked, registry)
        rows = rows[:2] + rows[4:]
        for sequence, row in enumerate(rows): row["sequence"] = sequence
        with self.assertRaises(ValueError):
            observation.validate_action_values(encoded(rows), context=context, registry=registry, checked_packet=checked)

    def test_completion_uuid_must_match_actual_call(self):
        checked, registry, context = setup(fixture_packet())
        rows = empty_events(checked, registry); rows[4]["detail"]["actualUUID"] = TARGET_UUID
        with self.assertRaises(ValueError):
            observation.validate_action_values(encoded(rows), context=context, registry=registry, checked_packet=checked)

    def test_wrong_parent_result_not_adopted(self):
        checked, registry, context = setup(fixture_packet())
        rows = empty_events(checked, registry)
        rows[4]["detail"]["output"] = text("unrelated")
        rows[5]["detail"]["output"] = text("unrelated")
        result = observation.validate_action_values(encoded(rows), context=context, registry=registry, checked_packet=checked)
        with self.assertRaises(ValueError):
            semantics.validate_semantics(checked, result, {})

    def test_missing_finish_and_late_event_rejected(self):
        for mode in ("missing", "late"):
            with self.subTest(mode=mode):
                checked, registry, context = setup(fixture_packet())
                rows = empty_events(checked, registry)
                rows = rows[:-1] if mode == "missing" else rows + [copy.deepcopy(rows[-1])]
                for sequence, row in enumerate(rows): row["sequence"] = sequence
                with self.assertRaises(ValueError):
                    observation.validate_action_values(encoded(rows), context=context, registry=registry, checked_packet=checked)

    def test_distinct_registry_cannot_alias_imported_uuid(self):
        checked, registry, context = setup(fixture_packet())
        registry["target"]["workflowUUID"] = CALLER_UUID
        context["workflowRegistrySHA256"] = original.sha(canonical(registry))
        with self.assertRaises(ValueError):
            observation.validate_registry(context, registry, checked)

    def test_native_errors_and_cancel_are_failures(self):
        for field, value in (("cancelled", True), ("error", "native failure")):
            with self.subTest(field=field):
                checked, registry, context = setup(fixture_packet())
                rows = empty_events(checked, registry); rows[3]["detail"][field] = value
                with self.assertRaises(ValueError):
                    observation.validate_action_values(encoded(rows), context=context, registry=registry, checked_packet=checked)


    def test_original_engine_bounds_are_not_replaced_by_file_caps(self):
        packet = fixture_packet()
        checked, registry, context = setup(packet)
        rows = empty_events(checked, registry)
        with self.assertRaisesRegex(observation.FixtureRejected, "D53_ORIGINAL_ENGINE_EVENT_BOUND"):
            observation.validate_action_values(encoded(rows * 3000), context=context,
                                               registry=registry, checked_packet=checked)
        late = copy.deepcopy(rows)
        late[-1]["uptime"] = rows[0]["uptime"] + 31
        with self.assertRaisesRegex(observation.FixtureRejected, "D53_ORIGINAL_ENGINE_TIME_BOUND"):
            observation.validate_action_values(encoded(late), context=context,
                                               registry=registry, checked_packet=checked)
        many = fixture_packet("M02/main/unused_text",
                              [{"WFWorkflowActionIdentifier": semantics.PREFIX + "nothing"}] * 2049)
        checked_many = packets.validate_packet(many, packet_token=TOKEN)
        registry_many = copy.deepcopy(registry)
        registry_many["target"]["name"] = many["target"]["name"]
        registry_many["target"]["unsignedSHA256"] = many["target"]["unsignedSha256"]
        registry_many["target"]["actionCount"] = 2049
        # The count is rejected at its original engine boundary before any
        # unrelated graph/context mismatch could decide this negative control.
        context_many = dict(context, fixtureId=many["fixtureId"],
                            packetSHA256=original.sha(canonical(many)),
                            workflowRegistrySHA256=original.sha(canonical(registry_many)))
        with self.assertRaisesRegex(observation.FixtureRejected, "D53_ORIGINAL_ENGINE_ACTION_BOUND"):
            observation.validate_registry(context_many, registry_many, checked_many)


        total = fixture_packet("M02/main/unused_text",
                               [{"WFWorkflowActionIdentifier": semantics.PREFIX + "nothing"}] * 2048)
        checked_total, registry_total, context_total = setup(total)
        with self.assertRaisesRegex(observation.FixtureRejected, "D53_ORIGINAL_ENGINE_TOTAL_ACTION_BOUND"):
            observation.validate_registry(context_total, registry_total, checked_total)


class Dedicated53ValueControls(unittest.TestCase):
    def test_empty_native_list_is_present_but_empty_transport_is_void(self):
        t = synthetic_trace()
        slot = {"name": "value", "authoredType": "List<Text>", "present": True, "expectedValue": []}
        t.slot(native(array([])), slot, "native_list")
        with self.assertRaises(ValueError):
            t.slot(native(content([])), slot, "void_is_not_list")
        self.assertTrue(void(native(content([]))))

    def test_standalone_bool_keeps_original_number_carrier(self):
        t = synthetic_trace()
        slot = {"name": "value", "authoredType": "Bool", "present": True, "expectedValue": False}
        t.slot(native(number(0)), slot, "number_bool")
        with self.assertRaises(ValueError):
            t.slot(native(boolean(False)), slot, "cfboolean_is_not_original_number_carrier")

    def test_empty_text_false_zero_map_and_list_stay_distinct(self):
        values = [("", "Text", text("")), (0, "Number", number(0)),
                  ({}, "Map<Text,AnyContent>", mapping({})), ([], "List<Text>", array([]))]
        for index, (expected, annotation, own) in enumerate(values):
            slot = {"name": "value", "authoredType": annotation, "present": True, "expectedValue": expected}
            synthetic_trace().slot(native(own), slot, "own")
            for other, (_, _, wrong) in enumerate(values):
                if index == other: continue
                with self.subTest(expected=index, wrong=other), self.assertRaises(ValueError):
                    synthetic_trace().slot(native(wrong), slot, "wrong")

    def test_optional_none_has_independent_flag_and_no_payload(self):
        slot = {"name": "value", "authoredType": "Map<Text,AnyContent>?", "present": False, "expectedValue": None}
        valid = {"_cherri_optional_result_v1": text("1"), "has_value": text("0")}
        synthetic_trace().optional(native(mapping(valid)), slot, "_cherri_optional_result_v1", "none")
        for payload in (mapping({}), boolean(False), number(0), text("")):
            with self.subTest(kind=payload["kind"]), self.assertRaises(ValueError):
                synthetic_trace().optional(native(mapping(dict(valid, value=payload))), slot,
                                           "_cherri_optional_result_v1", "forged_absent_payload")

    def test_optional_empty_map_cannot_become_none(self):
        slot = {"name": "value", "authoredType": "Map<Text,AnyContent>?", "present": True, "expectedValue": {}}
        valid = {"_cherri_optional_result_v1": text("1"), "has_value": text("1"), "value": mapping({})}
        synthetic_trace().optional(native(mapping(valid)), slot, "_cherri_optional_result_v1", "empty_present")
        valid["has_value"] = text("0")
        with self.assertRaises(ValueError):
            synthetic_trace().optional(native(mapping(valid)), slot, "_cherri_optional_result_v1", "false_presence")

    def test_nested_boolean_number_identity_is_not_coerced(self):
        slot = {"name": "value", "authoredType": "Map<Text,AnyContent>", "present": True, "expectedValue": {"b": False}}
        synthetic_trace().slot(native(mapping({"b": boolean(False)})), slot, "nested_boolean")
        with self.assertRaises(ValueError):
            synthetic_trace().slot(native(mapping({"b": number(0)})), slot, "nested_number")

    def test_forged_cf_type_is_rejected(self):
        value = boolean(False); value["cfTypeId"] = 22
        with self.assertRaises(ValueError): native(value)


class Dedicated53DefaultGuardControls(unittest.TestCase):
    def trace(self, supplied):
        t = synthetic_trace()
        attach = {"WFSerializationType": "WFTextTokenAttachment",
                  "Value": {"Type": "ActionOutput", "OutputUUID": "presence", "OutputName": "actual metadata"}}
        t.actions = [
            {"WFWorkflowActionIdentifier": semantics.PREFIX + "getvalueforkey",
             "WFWorkflowActionParameters": {"WFDictionaryKey": "has_arg_0", "UUID": "presence"}},
            {"WFWorkflowActionIdentifier": semantics.PREFIX + "conditional",
             "WFWorkflowActionParameters": {"WFControlFlowMode": 0, "GroupingIdentifier": "guard",
                  "WFCondition": 4, "WFConditionalActionString": "1", "WFInput": attach}},
            {"WFWorkflowActionIdentifier": semantics.PREFIX + "getvalueforkey"},
            {"WFWorkflowActionIdentifier": semantics.PREFIX + "conditional",
             "WFWorkflowActionParameters": {"WFControlFlowMode": 1, "GroupingIdentifier": "guard"}},
            {"WFWorkflowActionIdentifier": semantics.PREFIX + "gettext"},
            {"WFWorkflowActionIdentifier": semantics.PREFIX + "conditional",
             "WFWorkflowActionParameters": {"WFControlFlowMode": 2, "GroupingIdentifier": "guard"}},
        ]
        t.events = [{"role": "target", "frameId": "echo", "index": i,
                     "output": native(text("1" if supplied else "0"))} for i in (0, 1, 2 if supplied else 4)]
        return t

    def test_supplied_branch_excludes_original_default(self):
        t = self.trace(True); t.guard({"frameId": "echo"}, 0, True)
        t.events.append({"role": "target", "frameId": "echo", "index": 4})
        with self.assertRaises(ValueError): t.guard({"frameId": "echo"}, 0, True)

    def test_omitted_default_is_exactly_once(self):
        t = self.trace(False); t.guard({"frameId": "echo"}, 0, False)
        for mutation in ("missing", "duplicated"):
            with self.subTest(mutation=mutation):
                bad = self.trace(False)
                if mutation == "missing": bad.events = bad.events[:-1]
                else: bad.events.append(copy.deepcopy(bad.events[-1]))
                with self.assertRaises(ValueError): bad.guard({"frameId": "echo"}, 0, False)

    def test_guard_cannot_read_an_unrelated_presence_uuid(self):
        t = self.trace(False)
        t.actions[1]["WFWorkflowActionParameters"]["WFInput"]["Value"]["OutputUUID"] = "wrong"
        with self.assertRaises(ValueError): t.guard({"frameId": "echo"}, 0, False)


class Dedicated53GoStreamControls(unittest.TestCase):
    def stream(self):
        events = []
        def event(action, test="", **extra):
            events.append({"Action": action, "Package": original.PACKAGE, **({"Test": test} if test else {}), **extra})
        event("start"); event("run", packets.PARENT)
        for requirement in ("T01", "FN04", "M02"):
            group = packets.PARENT + "/" + requirement; event("run", group)
            for key, case in sorted(packets.CASE_BY_KEY.items()):
                if case.requirement != requirement: continue
                test = packets.PARENT + "/" + key; event("run", test)
                raw = canonical(fixture_packet(key))
                marker = "packet_test.go:1: P15_DEDICATED53_PACKET sha256=" + original.sha(raw) + " bytes=" + str(len(raw)) + " base64=" + base64.b64encode(raw).decode() + "\n"
                event("output", test, Output=marker); event("pass", test)
            event("pass", group)
        event("pass", packets.PARENT); event("pass")
        return events

    def test_all_original_53_and_57_named_events_required(self):
        raw = encoded(self.stream())
        rows = packets.parse_packets(raw, expected_sha256=original.sha(raw), packet_token=TOKEN)
        self.assertEqual(len(rows), 53)
        self.assertEqual({name: sum(r["case"].requirement == name for r in rows)
                          for name in ("T01", "FN04", "M02")}, {"T01": 23, "FN04": 3, "M02": 27})

    def test_missing_skip_duplicate_and_late_events_rejected(self):
        for mode in ("missing", "skip", "duplicate", "late"):
            with self.subTest(mode=mode):
                rows = self.stream()
                index = next(i for i, row in enumerate(rows) if row["Action"] == "pass" and row.get("Test", "").count("/") > 2)
                if mode == "missing": del rows[index]
                elif mode == "skip": rows[index]["Action"] = "skip"
                elif mode == "duplicate": rows.insert(index, copy.deepcopy(rows[index]))
                else: rows.append({"Action": "output", "Package": original.PACKAGE, "Output": "late\n"})
                raw = encoded(rows)
                with self.assertRaises(ValueError):
                    packets.parse_packets(raw, expected_sha256=original.sha(raw), packet_token=TOKEN)


def straight_target_events(checked, registry, *, caller, root_input, outputs, final_output):
    rows = []
    def emit(role, frame, kind, detail):
        rows.append({"schema": observation.VALUE_SCHEMA, "sequence": len(rows), "runNonce": NONCE,
                     "workflowUUID": registry[role]["workflowUUID"], "unsignedSHA256": registry[role]["unsignedSHA256"],
                     "uptime": 100.0 + len(rows), "frameId": frame, "kind": kind, "detail": detail})
    if caller:
        skeleton = empty_events(checked, registry)
        rows.extend(skeleton[:3])
        frame = "target"
    else:
        frame = "root"
        emit("target", frame, "frame-start", {"parentFrameId": None, "parentInvocationId": None,
             "storedWorkflowUUID": registry["target"]["workflowUUID"],
             "storedGraphSHA256": registry["target"]["storedGraphSHA256"], "input": root_input})
    actions = checked["workflows"]["target"]["document"]["WFWorkflowActions"]
    for index, (action, output) in enumerate(zip(actions, outputs)):
        name = action["WFWorkflowActionIdentifier"]
        identity = {"invocationId": "target-" + str(index), "index": index,
                    "actualUUID": action.get("WFWorkflowActionParameters", {}).get("UUID"),
                    "identifier": name, "actualClass": "WFNothingAction" if name.endswith(".nothing")
                    else "WFShowResultAction" if name.endswith(".showresult") else "WFUnitAction"}
        emit("target", frame, "action-will-run", dict(identity, input=root_input, processedParameters=mapping({})))
        emit("target", frame, "action-completed", dict(identity, error=None, inputAtCompletion=root_input,
                                                       output=output, controllerPendingInput=output))
    emit("target", frame, "frame-finished", {"cancelled": False, "error": None,
                                           "output": final_output, "actionOutputsAtFinish": mapping({})})
    if caller:
        identity = {key: rows[1]["detail"][key] for key in
                    ("invocationId", "index", "actualUUID", "identifier", "actualClass")}
        emit("caller", "root", "action-completed", dict(identity, error=None, inputAtCompletion=nil(),
                                                       output=final_output, controllerPendingInput=final_output))
        emit("caller", "root", "frame-finished", {"cancelled": False, "error": None,
                                                 "output": final_output, "actionOutputsAtFinish": mapping({})})
    return rows


def nested_fn04_events(nested):
    """Synthetic raw-event control, never an authored native execution."""
    actions = []
    def uuid(index):
        return f"{index + 1:08x}-3333-4333-8333-333333333333"
    def reference(index):
        return {"Type": "ActionOutput", "OutputUUID": uuid(index)}
    def attachment(index):
        return {"WFSerializationType": "WFTextTokenAttachment", "Value": reference(index)}
    caller = {"Type": "Variable", "VariableName": "_cherri_caller_input"}
    def action(kind, parameters):
        index = len(actions)
        actions.append({"WFWorkflowActionIdentifier": semantics.PREFIX + kind,
                        "WFWorkflowActionParameters": dict(parameters, UUID=uuid(index))})
        return index
    def text_action(refs):
        return action("gettext", {"WFTextActionText": {
            "WFSerializationType": "WFTextTokenString", "Value": {
                "string": "|".join(["\ufffc"] * len(refs)),
                "attachmentsByRange": {"{" + str(i * 2) + ", 1}": ref for i, ref in enumerate(refs)}}}})
    def call_action():
        return action("runworkflow", {"WFWorkflowName": "M02_NATIVE",
             "WFWorkflow": {"isSelf": True, "workflowName": "M02_NATIVE"}, "WFInput": "synthetic envelope"})
    argument = action("getvalueforkey", {"WFDictionaryKey": "arg_0"})
    inspect = text_action([caller, caller, reference(argument)])
    inner_call = call_action() if nested else None
    outer = text_action([caller, reference(inner_call), caller]) if nested else None
    before = text_action([caller, caller])
    root_call = call_action()
    observation_index = text_action([reference(before), reference(root_call), caller, caller])
    clipboard = action("setclipboard", {"WFInput": attachment(observation_index)})
    nothing = len(actions)
    actions.append({"WFWorkflowActionIdentifier": semantics.PREFIX + "nothing"})
    case_id = "nested_true" if nested else "nested_false"
    checked, registry, context = setup(fixture_packet("FN04/" + case_id, actions))
    actual = checked["workflows"]["target"]["document"]["WFWorkflowActions"]
    sentinel = "CHERRI-CALLER-" + NONCE
    inner = sentinel + "|" + sentinel + "|VALUE"
    result = sentinel + "|" + inner + "|" + sentinel if nested else inner
    final_text = original.caller_input_expected(case_id, sentinel)
    rows = []
    def emit(frame, kind, detail):
        rows.append({"schema": observation.VALUE_SCHEMA, "sequence": len(rows), "runNonce": NONCE,
                     "workflowUUID": registry["target"]["workflowUUID"],
                     "unsignedSHA256": registry["target"]["unsignedSHA256"],
                     "uptime": 100.0 + len(rows) / 10, "frameId": frame, "kind": kind, "detail": detail})
    def envelope(name):
        return mapping({"function": text(name), "_cherri_magic": text("__cherri_fn_envelope_v2__"),
                        "cherri_functions": text("1"), "_cherri_caller_input": text(sentinel),
                        "arg_0": text("VALUE"), "has_arg_0": text("1")})
    def frame_start(frame, parent, invocation, input_value):
        emit(frame, "frame-start", {"parentFrameId": parent, "parentInvocationId": invocation,
             "storedWorkflowUUID": registry["target"]["workflowUUID"],
             "storedGraphSHA256": registry["target"]["storedGraphSHA256"], "input": input_value})
    def frame_finish(frame, output):
        emit(frame, "frame-finished", {"cancelled": False, "error": None, "output": output,
                                      "actionOutputsAtFinish": mapping({})})
    def run(frame, index, output, prepared=None, child=None):
        source = actual[index]; name = source["WFWorkflowActionIdentifier"]
        identity = {"invocationId": frame + "-" + str(index), "index": index,
                    "actualUUID": source.get("WFWorkflowActionParameters", {}).get("UUID"),
                    "identifier": name, "actualClass": "WFNothingAction" if name.endswith(".nothing")
                    else "WFRunWorkflowAction" if name.endswith(".runworkflow") else "WFSyntheticTypedAction"}
        emit(frame, "action-will-run", dict(identity, input=nil(),
                                           processedParameters=mapping(prepared or {})))
        if child is not None: child(identity["invocationId"])
        emit(frame, "action-completed", dict(identity, error=None, inputAtCompletion=nil(),
                                             output=output, controllerPendingInput=output))
    def inspect_frame(parent, invocation):
        frame_start("inspect", parent, invocation, envelope("inspect"))
        run("inspect", argument, text("VALUE"))
        run("inspect", inspect, text(inner), {"WFTextActionText": text(inner)})
        frame_finish("inspect", text(inner))
    def root_child(invocation):
        if not nested:
            inspect_frame("root", invocation)
            return
        frame_start("outer", "root", invocation, envelope("outer"))
        run("outer", inner_call, text(inner), {"WFInput": envelope("inspect")},
            lambda own: inspect_frame("outer", own))
        run("outer", outer, text(result), {"WFTextActionText": text(result)})
        frame_finish("outer", text(result))
    frame_start("root", None, None, text(sentinel))
    run("root", before, text(sentinel + "|" + sentinel), {"WFTextActionText": text(sentinel + "|" + sentinel)})
    run("root", root_call, text(result), {"WFInput": envelope("outer" if nested else "inspect")}, root_child)
    run("root", observation_index, text(final_text), {"WFTextActionText": text(final_text)})
    run("root", clipboard, nil(), {"WFInput": text(final_text)})
    run("root", nothing, nil())
    frame_finish("root", nil())
    auxiliary = {"runNonce": NONCE, "inputUTF8": sentinel.encode(), "clipboard": final_text.encode()}
    return checked, registry, context, rows, auxiliary


class Dedicated53ConsumerControls(unittest.TestCase):
    def test_nested_fn04_all_authored_read_outputs_are_joined(self):
        for nested in (False, True):
            with self.subTest(nested=nested):
                checked, registry, context, rows, auxiliary = nested_fn04_events(nested)
                result = observation.validate_action_values(encoded(rows), context=context,
                                                             registry=registry, checked_packet=checked)
                receipt = semantics.validate_semantics(checked, result, auxiliary)
                for name in ("inspect", "before", "observation") + (("outer",) if nested else ()):
                    self.assertIn("actual_authored_input_text:" + name, receipt["checks"])
                    self.assertIn("actual_authored_input_parameter:" + name, receipt["checks"])

    def test_nested_fn04_corrupt_read_cannot_hide_behind_original_results(self):
        for nested in (False, True):
            for frame in ("inspect", "outer") if nested else ("inspect",):
                for field in ("output", "processed"):
                    with self.subTest(nested=nested, frame=frame, field=field):
                        checked, registry, context, rows, auxiliary = nested_fn04_events(nested)
                        baseline = copy.deepcopy(rows)
                        kind = "action-completed" if field == "output" else "action-will-run"
                        victim = next(row for row in rows if row["frameId"] == frame and row["kind"] == kind
                                      and row["detail"]["identifier"] == semantics.PREFIX + "gettext")
                        if field == "output":
                            victim["detail"]["output"] = text("SUBSTITUTED_CALLER_READ")
                        else:
                            victim["detail"]["processedParameters"] = mapping({
                                "WFTextActionText": text("SUBSTITUTED_CALLER_READ")})
                        # Preserve the actual argument envelopes, every frame
                        # result and root aggregate/clipboard observations.
                        self.assertEqual([r for r in rows if r["kind"] in ("frame-start", "frame-finished")],
                                         [r for r in baseline if r["kind"] in ("frame-start", "frame-finished")])
                        self.assertEqual([r for r in rows if r["frameId"] == "root"],
                                         [r for r in baseline if r["frameId"] == "root"])
                        result = observation.validate_action_values(encoded(rows), context=context,
                                                                     registry=registry, checked_packet=checked)
                        label = "actual_authored_input_text" if field == "output" else "actual_authored_input_parameter"
                        with self.assertRaisesRegex(ValueError, label + ":" + frame):
                            semantics.validate_semantics(checked, result, auxiliary)

    def plain(self):
        getter = {"WFWorkflowActionIdentifier": semantics.PREFIX + "getvariable",
                  "WFWorkflowActionParameters": {"WFVariable": {
                      "WFSerializationType": "WFTextTokenAttachment", "Value": {"Type": "ExtensionInput"}}}}
        packet = fixture_packet("FN04/without_functions", [getter, copy.deepcopy(getter),
            {"WFWorkflowActionIdentifier": semantics.PREFIX + "nothing"}])
        checked, registry, context = setup(packet)
        sentinel = "CHERRI-CALLER-" + NONCE
        rows = straight_target_events(checked, registry, caller=False, root_input=text(sentinel),
                                      outputs=[text(sentinel), text(sentinel), nil()], final_output=nil())
        return checked, registry, context, rows, {"runNonce": NONCE, "inputUTF8": sentinel.encode()}

    def test_plain_fn04_preserves_two_actual_input_reads(self):
        checked, registry, context, rows, auxiliary = self.plain()
        result = observation.validate_action_values(encoded(rows), context=context, registry=registry, checked_packet=checked)
        semantics.validate_semantics(checked, result, auxiliary)

    def test_plain_fn04_rejects_stale_or_missing_read(self):
        for mode in ("stale", "replayed_first_index"):
            with self.subTest(mode=mode):
                checked, registry, context, rows, auxiliary = self.plain()
                if mode == "stale":
                    rows[4]["detail"]["output"] = text("CHERRI-CALLER-" + "f" * 32)
                else:
                    rows[3]["detail"]["index"] = 0; rows[4]["detail"]["index"] = 0
                result = observation.validate_action_values(encoded(rows), context=context, registry=registry, checked_packet=checked)
                with self.assertRaises(ValueError):
                    semantics.validate_semantics(checked, result, auxiliary)

    def test_dedicated_protocol_does_not_admit_old149_context(self):
        checked, registry, context, rows, _ = self.plain()
        context["executionProtocol"] = "ios-imported-workflow-engine/1"
        with self.assertRaises(ValueError):
            observation.validate_action_values(encoded(rows), context=context, registry=registry, checked_packet=checked)

    def show(self):
        actions = [
            {"WFWorkflowActionIdentifier": semantics.PREFIX + "gettext",
             "WFWorkflowActionParameters": {"WFTextActionText": "M02_NOISE", "UUID": "noise"}},
            {"WFWorkflowActionIdentifier": semantics.PREFIX + "showresult"},
            {"WFWorkflowActionIdentifier": semantics.PREFIX + "gettext",
             "WFWorkflowActionParameters": {"WFTextActionText": "M02_RETURNED", "UUID": "returned"}},
            {"WFWorkflowActionIdentifier": semantics.PREFIX + "output"},
        ]
        packet = fixture_packet("M02/main/return_text", actions)
        packet["canonicalFixture"]["slots"] = [{"name": "result", "authoredType": "Text",
                                                "present": True, "expectedValue": "M02_RETURNED"}]
        checked, registry, context = setup(packet)
        rows = straight_target_events(checked, registry, caller=True, root_input=nil(),
            outputs=[text("M02_NOISE"), nil(), text("M02_RETURNED"), text("M02_RETURNED")],
            final_output=text("M02_RETURNED"))
        result = observation.validate_action_values(encoded(rows), context=context, registry=registry, checked_packet=checked)
        ui = {"displayed": ["M02_NOISE"], "selected": [], "displayInvocations": ["target-1"], "menuInvocations": []}
        return checked, result, ui

    def test_m02_preserves_original_show_and_typed_return(self):
        checked, result, ui = self.show()
        semantics.validate_semantics(checked, result, {"ui": ui})

    def test_m02_show_requires_real_matching_dismissal(self):
        for mode in ("missing", "wrong_invocation", "wrong_text"):
            with self.subTest(mode=mode):
                checked, result, ui = self.show()
                if mode == "wrong_invocation": ui["displayInvocations"] = ["other"]
                if mode == "wrong_text": ui["displayed"] = ["substitute"]
                with self.assertRaises(ValueError):
                    semantics.validate_semantics(checked, result, {} if mode == "missing" else {"ui": ui})


if __name__ == "__main__":
    unittest.main()
