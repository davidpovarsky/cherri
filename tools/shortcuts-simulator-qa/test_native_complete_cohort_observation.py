"""Portable negative controls only; no native device or acceptance is simulated."""
from __future__ import annotations

import copy
import hashlib
import json
from pathlib import Path
import tempfile
import unittest

import native_complete_cohort_observation as observation


def nil():
    return {"present": False, "nativeClass": None, "kind": "NIL"}


def text(value):
    return {"present": True, "nativeClass": "__NSCFString", "kind": "NSSTRING", "value": value}


def number(value):
    return {"present": True, "nativeClass": "__NSCFNumber", "kind": "NSNUMBER",
            "cfTypeId": 22, "cfBooleanTypeId": 21, "value": value}


def boolean(value):
    return {"present": True, "nativeClass": "__NSCFBoolean", "kind": "CFBOOLEAN",
            "cfTypeId": 21, "cfBooleanTypeId": 21, "value": value}


def collection(kind, items):
    result = {"present": True, "nativeClass": "NSArray", "kind": kind,
              "cardinality": len(items), "items": items}
    if kind == "WFCONTENTCOLLECTION":
        result["nativeClass"] = "WFContentCollection"
        result["itemContainerClass"] = "NSOrderedSet"
    return result


def mapping(entries):
    return {"present": True, "nativeClass": "__NSDictionaryI", "kind": "NSDICTIONARY",
            "cardinality": len(entries),
            "entries": [{"key": text(k), "value": v} for k, v in entries]}


def represented(kind, value, extra=None):
    def item(name, native):
        return {"key": {"present": True, "nativeClass": "WFObjectType", "kind": "WFOBJECTTYPE",
                        "declaredClassName": text(name)},
                "value": {"present": True, "nativeClass": "WFObjectRepresentation",
                          "kind": "WFOBJECTREPRESENTATION", "observationSource": "stored-object-getter",
                          "object": native}}
    entries = [item("NSString" if kind == "WFSTRINGCONTENTITEM" else "NSDictionary", value)]
    if extra is not None:
        entries.append(item("NSMutableString", extra))
    return {"present": True, "nativeClass": "WFStringContentItem" if kind == "WFSTRINGCONTENTITEM"
            else "WFDictionaryContentItem", "kind": kind,
            "representationSource": "stored-representationsByType",
            "representations": {"present": True, "nativeClass": "__NSDictionaryI", "kind": "NSDICTIONARY",
                                "cardinality": len(entries), "entries": entries}}


class CompleteNativeValueControls(unittest.TestCase):
    def test_exact_native_kinds_and_hierarchy(self):
        cases = [
            (nil(), "Absent", None),
            ({"present": True, "nativeClass": "NSNull", "kind": "NSNULL"}, "Null", None),
            (boolean(False), "Bool", False), (number(0), "Number", 0),
            (number(2.5), "Number", 2.5), (text(""), "Text", ""),
            (collection("NSARRAY", []), "List", []),
            (collection("WFCONTENTCOLLECTION", []), "ContentCollection", []),
            (mapping([]), "Map", {}),
        ]
        for native, kind, expected in cases:
            with self.subTest(kind=kind):
                actual = observation.native_value(native).semantic()
                self.assertTrue(observation.exact(actual, {"kind": kind, "value": expected}))
        nested = mapping([("n", number(0)), ("b", boolean(False)),
                          ("list", collection("NSARRAY", [text(""), mapping([])]))])
        result = observation.native_value(nested).semantic()
        self.assertEqual(result["value"]["n"]["kind"], "Number")
        self.assertEqual(result["value"]["b"]["kind"], "Bool")
        self.assertEqual(result["value"]["list"]["value"][1], {"kind": "Map", "value": {}})
        unicode_text = "שָׁלוֹם👩‍💻é|é|🌍\n"
        self.assertEqual(observation.native_value(text(unicode_text)).value.encode(), unicode_text.encode())

    def test_stored_representations_without_coercion(self):
        actual = observation.native_value(represented("WFSTRINGCONTENTITEM", text("raw")))
        self.assertEqual(actual.semantic(), {"kind": "Text", "value": "raw"})
        raw_map = mapping([("zero", number(0)), ("false", boolean(False))])
        actual_map = observation.native_value(represented("WFDICTIONARYCONTENTITEM", raw_map))
        self.assertEqual(actual_map.kind, "Map")
        self.assertEqual(actual_map.value[0][1].kind, "Bool")
        for bad in [
            represented("WFSTRINGCONTENTITEM", number(1)),
            represented("WFSTRINGCONTENTITEM", text("raw"), text("other")),
            {"present": True, "nativeClass": "WFUnknownItem", "kind": "UNOBSERVED"},
            {"present": True, "nativeClass": "WFObjectType", "kind": "WFOBJECTTYPE",
             "declaredClassName": text("NSString")},
        ]:
            with self.subTest(bad=bad.get("kind")):
                with self.assertRaises(observation.FixtureRejected):
                    observation.native_value(bad)

    def test_corrupt_kind_cardinality_or_identity_is_rejected(self):
        bad = []
        value = boolean(False); value["cfTypeId"] = 22; bad.append(value)
        value = number(0); value["cfTypeId"] = 21; bad.append(value)
        value = boolean(False); value["value"] = 0; bad.append(value)
        value = number(0); value["value"] = False; bad.append(value)
        value = number(0); value["value"] = float("inf"); bad.append(value)
        value = collection("NSARRAY", [text("x")]); value["cardinality"] = 0; bad.append(value)
        value = mapping([("x", text("a")), ("x", text("b"))]); bad.append(value)
        value = mapping([]); value["cardinality"] = True; bad.append(value)
        value = nil(); value["present"] = True; bad.append(value)
        value = text("x"); value["expected"] = "x"; bad.append(value)
        value = represented("WFSTRINGCONTENTITEM", text("x"))
        value["representationSource"] = "coerced-stringValue"; bad.append(value)
        value = represented("WFSTRINGCONTENTITEM", text("x"))
        value["representations"]["entries"][0]["value"]["observationSource"] = "coerced"; bad.append(value)
        value = text("too-deep")
        for _ in range(observation.MAX_VALUE_DEPTH + 1):
            value = collection("NSARRAY", [value])
        bad.append(value)
        for index, value in enumerate(bad):
            with self.subTest(fault=index), self.assertRaises(observation.FixtureRejected):
                observation.native_value(value)


class CompleteRawChannelControls(unittest.TestCase):
    nonce = "1" * 32

    def callback(self, raw):
        return {"runId": self.nonce, "fixtureId": "case-a", "expectedShortcutName": "original-a",
                "receiverSelfTest": False, "eventSource": "shortcuts-x-callback", "status": "SUCCESS",
                "resultSummary": raw.decode(), "resultShape": {
                    "utf8ByteCount": len(raw), "utf8SHA256": hashlib.sha256(raw).hexdigest()}}

    def test_original_callback_digest_and_nonce_not_summary(self):
        expected = "é é שלום\r\n".encode()
        original = self.callback(expected)
        observation.validate_callback([original], nonce=self.nonce, fixture_id="case-a",
                                      name="original-a", expected_utf8=expected)
        faults = []
        wrong = copy.deepcopy(original); wrong["receiverSelfTest"] = True; faults.append([wrong])
        wrong = copy.deepcopy(original); wrong["runId"] = "2" * 32; faults.append([wrong])
        wrong = copy.deepcopy(original); wrong["fixtureId"] = "borrowed"; faults.append([wrong])
        wrong = copy.deepcopy(original); wrong["expectedShortcutName"] = "another"; faults.append([wrong])
        wrong = copy.deepcopy(original); wrong["status"] = "ERROR"; faults.append([wrong])
        wrong = copy.deepcopy(original); wrong["eventSource"] = "receiver-self-test"; faults.append([wrong])
        wrong = copy.deepcopy(original); wrong["resultShape"]["utf8SHA256"] = hashlib.sha256(
            expected.replace(b"\r\n", b"\n")).hexdigest(); faults.append([wrong])
        wrong = copy.deepcopy(original); wrong["resultShape"]["utf8ByteCount"] = True; faults.append([wrong])
        faults.extend(([original, copy.deepcopy(original)], []))
        for index, events in enumerate(faults):
            with self.subTest(fault=index), self.assertRaises(observation.FixtureRejected):
                observation.validate_callback(events, nonce=self.nonce, fixture_id="case-a",
                                              name="original-a", expected_utf8=expected)

    def test_reset_requires_actual_same_fresh_bytes(self):
        reset = ("CHERRI-COHORT-RESET-" + self.nonce + "-" + "2" * 32).encode()
        observation.validate_reset(reset, reset, self.nonce)
        for requested, observed, nonce in (
            (reset, b"", self.nonce), (reset, reset + b"\n", self.nonce),
            (reset, reset, "3" * 32), (b"BEFORE", b"BEFORE", self.nonce),
            (reset, reset, "0" * 32),
        ):
            with self.subTest(nonce=nonce), self.assertRaises(observation.FixtureRejected):
                observation.validate_reset(requested, observed, nonce)

    def test_original_artifacts_are_bound_and_contained(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            raw = b"retained-original\n"
            (root / "event").write_bytes(raw)
            files = observation.OriginalFiles(root)
            pin = {"path": "event", "bytes": len(raw), "sha256": observation.sha(raw)}
            self.assertEqual(files.read(pin), raw)
            for wrong in (".", "../event", "/event", "a/../event", "./event", "a\\event"):
                bad = dict(pin, path=wrong)
                with self.subTest(path=wrong), self.assertRaises(observation.FixtureRejected):
                    files.read(bad)
            (root / "linked").symlink_to(root / "event")
            with self.assertRaises(observation.FixtureRejected):
                files.read(dict(pin, path="linked"))
            bad = dict(pin, sha256="0" * 64)
            with self.assertRaises(observation.FixtureRejected):
                files.read(bad)
            (root / "event").write_bytes(raw[:-1] + b"x")
            with self.assertRaises(observation.FixtureRejected):
                files.read(pin)


class CompleteActionTraceControls(unittest.TestCase):
    nonce = "1" * 32
    action_uuid = "22222222-2222-4222-8222-222222222222"

    def fixture(self):
        context = {"platform": "iOS", "deviceRuntimeIdentifier": "com.apple.CoreSimulator.SimRuntime.iOS-27-0",
                   "signedImportExercised": True, "construction": "actual-signed-imported-stored-workflow",
                   "macOSDiagnostic": False, "receiverSelfTest": False,
                   "executionProtocol": "ios-imported-workflow-engine/1",
                   "runNonce": self.nonce, "unsignedSHA256": "3" * 64, "storedGraphSHA256": "5" * 64,
                   "shortcutName": "original-test", "workflowUUID": "44444444-4444-4444-8444-444444444444"}
        actions = [{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                    "WFWorkflowActionParameters": {"UUID": self.action_uuid, "WFTextActionText": "value"}}]
        points = {"observation": {"index": 0, "identifier": "is.workflow.actions.gettext",
                                  "parametersPresent": True, "uuidPresent": True, "uuid": self.action_uuid}}
        identity = {"invocationId": "root.0", "index": 0, "actualUUID": self.action_uuid,
                    "identifier": "is.workflow.actions.gettext", "actualClass": "WFTextAction"}
        details = [
            ("frame-start", {"parentFrameId": None, "parentInvocationId": None,
                             "storedWorkflowUUID": context["workflowUUID"],
                             "storedGraphSHA256": context["storedGraphSHA256"],
                             "input": collection("WFCONTENTCOLLECTION", [])}),
            ("action-will-run", dict(identity, input=nil(), processedParameters=mapping([("Text", text("value"))]))),
            ("action-completed", dict(identity, error=None, inputAtCompletion=nil(),
                                      output=collection("WFCONTENTCOLLECTION", [text("value")]),
                                      controllerPendingInput=nil())),
            ("frame-finished", {"cancelled": False, "error": None,
                                "output": collection("WFCONTENTCOLLECTION", []),
                                "actionOutputsAtFinish": mapping([(self.action_uuid, text("value"))])}),
        ]
        rows = [{"schema": observation.VALUE_SCHEMA, "sequence": index, "runNonce": self.nonce,
                 "workflowUUID": context["workflowUUID"], "unsignedSHA256": context["unsignedSHA256"],
                 "uptime": index + 1.0, "frameId": "root", "kind": kind, "detail": detail}
                for index, (kind, detail) in enumerate(details)]
        return context, actions, points, rows

    def parse(self, context, actions, points, rows):
        raw = b"".join(observation.canonical(row) + b"\n" for row in rows)
        return observation.validate_action_values(raw, context=context, action_points=points, actions=actions)

    def test_genuine_type_shape_and_completion_phase_preserved(self):
        context, actions, points, rows = self.fixture()
        result = self.parse(context, actions, points, rows)
        self.assertFalse(result["completionInputIsWillRunInput"])
        self.assertFalse(result["formalAcceptanceGranted"])
        self.assertEqual(len(result["points"]["observation"]), 1)
        self.assertEqual(result["rootFrameId"], "root")
        self.assertEqual(result["finalOutput"], {"kind": "ContentCollection", "value": []})
        self.assertEqual(result["actions"][0]["output"]["value"][0], {"kind": "Text", "value": "value"})
        self.assertEqual(result["actions"][0]["prepareSequence"], 1)
        self.assertEqual(result["actions"][0]["completionSequence"], 2)
        self.assertEqual(result["actions"][0]["processedParameters"]["kind"], "Map")

    def test_mac_pilot_and_cross_case_trace_rejected(self):
        for field, value in (
            ("platform", "macOS"), ("deviceRuntimeIdentifier", "com.apple.CoreSimulator.SimRuntime.iOS-26-0"),
            ("signedImportExercised", False), ("construction", "transient-WFWorkflow"),
            ("receiverSelfTest", True), ("macOSDiagnostic", True),
            ("executionProtocol", "macos-diagnostic"), ("runNonce", "2" * 32),
            ("unsignedSHA256", "9" * 64), ("storedGraphSHA256", "8" * 64),
            ("workflowUUID", "99999999-9999-4999-8999-999999999999"),
        ):
            context, actions, points, rows = self.fixture()
            context[field] = value
            with self.subTest(field=field), self.assertRaises(observation.FixtureRejected):
                self.parse(context, actions, points, rows)

    def test_missing_extra_wrong_identity_or_failed_action_rejected(self):
        mutators = (
            lambda r: r.pop(1),
            lambda r: r.append(copy.deepcopy(r[-1])),
            lambda r: r[1].update(sequence=0),
            lambda r: r[1].update(runNonce="9" * 32),
            lambda r: r[1]["detail"].update(index=True),
            lambda r: r[1]["detail"].update(index=99),
            lambda r: r[1]["detail"].update(identifier="is.workflow.actions.nothing"),
            lambda r: r[1]["detail"].update(actualUUID="99999999-9999-4999-8999-999999999999"),
            lambda r: r[1]["detail"].update(processedParameters=nil()),
            lambda r: r[2]["detail"].update(error={"code": 1}),
            lambda r: r[2]["detail"].update(actualClass="AnotherAction"),
            lambda r: r[2]["detail"].update(invocationId="borrowed"),
            lambda r: r[2]["detail"].update(output={"present": True, "nativeClass": "Any", "kind": "UNOBSERVED"}),
            lambda r: r[-1]["detail"].update(cancelled=True),
            lambda r: r[-1]["detail"].update(error={"domain": "failure"}),
            lambda r: r[-1].update(kind="pilot-error"),
            lambda r: r[-1].update(frameId="unobserved-child"),
        )
        for index, mutate in enumerate(mutators):
            context, actions, points, rows = self.fixture()
            mutate(rows)
            with self.subTest(fault=index), self.assertRaises(observation.FixtureRejected):
                self.parse(context, actions, points, rows)

    def nested_fixture(self):
        context, actions, _, rows = self.fixture()
        child_action = copy.deepcopy(actions[0])
        call_uuid = "66666666-6666-4666-8666-666666666666"
        call = {"WFWorkflowActionIdentifier": "is.workflow.actions.runworkflow",
                "WFWorkflowActionParameters": {"UUID": call_uuid, "WFWorkflowName": "original-test"}}
        call_identity = {"invocationId": "call.0", "index": 0, "actualUUID": call_uuid,
                         "identifier": call["WFWorkflowActionIdentifier"], "actualClass": "WFRunWorkflowAction"}
        child_identity = {"invocationId": "child.1", "index": 1, "actualUUID": self.action_uuid,
                          "identifier": child_action["WFWorkflowActionIdentifier"], "actualClass": "WFTextAction"}
        contents = [
            ("root", "frame-start", rows[0]["detail"]),
            ("root", "action-will-run", dict(call_identity, input=nil(), processedParameters=mapping([]))),
            ("child", "frame-start", dict(rows[0]["detail"], parentFrameId="root",
                                          parentInvocationId="call.0", input=mapping([("function", text("child"))]))),
            ("child", "action-will-run", dict(child_identity, input=nil(), processedParameters=mapping([]))),
            ("child", "action-completed", dict(child_identity, error=None, inputAtCompletion=nil(),
                                               output=text("value"), controllerPendingInput=nil())),
            ("child", "frame-finished", dict(rows[-1]["detail"], output=text("value"))),
            ("root", "action-completed", dict(call_identity, error=None, inputAtCompletion=nil(),
                                              output=text("value"), controllerPendingInput=nil())),
            ("root", "frame-finished", rows[-1]["detail"]),
        ]
        rows = [dict(rows[0], frameId=frame, kind=kind, detail=detail, sequence=index, uptime=index+1.0)
                for index, (frame, kind, detail) in enumerate(contents)]
        return context, [call, child_action], {}, rows

    def test_actual_child_frame_topology_and_original_graph_identity(self):
        args = self.nested_fixture()
        result = self.parse(*args)
        self.assertEqual(len(result["frames"]), 2)
        self.assertEqual(result["frames"]["child"]["parentInvocationId"], "call.0")
        self.assertEqual(result["actions"][0]["childFrames"], ["child"])
        self.assertEqual(result["actions"][0]["output"], {"kind": "Text", "value": "value"})
        self.assertFalse(result["formalAcceptanceGranted"])

    def test_child_frame_cannot_be_inferred_or_borrowed(self):
        faults = (
            lambda rows: rows[2]["detail"].update(parentInvocationId="another"),
            lambda rows: rows[2]["detail"].update(parentFrameId=None),
            lambda rows: rows[2]["detail"].update(storedGraphSHA256="9"*64),
            lambda rows: rows[2]["detail"].update(storedWorkflowUUID="99999999-9999-4999-8999-999999999999"),
            lambda rows: rows[5].update(frameId="root"),
            lambda rows: rows[6].update(frameId="child"),
            lambda rows: rows[3]["detail"].update(invocationId="call.0"),
        )
        for index, mutate in enumerate(faults):
            context, actions, points, rows = self.nested_fixture()
            mutate(rows)
            with self.subTest(fault=index), self.assertRaises(observation.FixtureRejected):
                self.parse(context, actions, points, rows)
        context, actions, points, rows = self.nested_fixture()
        actions[0]["WFWorkflowActionIdentifier"] = "is.workflow.actions.gettext"
        rows[1]["detail"]["identifier"] = actions[0]["WFWorkflowActionIdentifier"]
        with self.assertRaises(observation.FixtureRejected):
            self.parse(context, actions, points, rows)


class CompleteOriginalUIControls(unittest.TestCase):
    """Synthetic raw UI/collector originals; these controls grant no native tier."""
    def fixture(self, root, menu=False):
        context = {"runNonce": "3" * 32, "shortcutName": "synthetic-original",
                   "deviceUdid": "11111111-1111-4111-8111-111111111111",
                   "executionProtocol": "ios-imported-workflow-engine/1"}
        native = {"actions": []}
        rows = []
        def pin(name, value):
            data = json.dumps(value, sort_keys=True, separators=(",", ":")).encode()
            (root / name).write_bytes(data)
            return {"path": name, "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()}
        def event(kind, uptime, detail):
            rows.append(dict(context, schema=observation.UI_SCHEMA, sequence=len(rows),
                             uptime=uptime, event=kind, detail=detail))
        def node(path, kind, label, count):
            return {"path": path, "type": 1, "typeName": kind, "label": label, "identifier": "",
                    "enabled": True, "selected": False, "frame": {"x": 0, "y": 0, "width": 100, "height": 50},
                    "childCount": count}
        event("started", 0.0, {"tapCount": 0})
        values = ["A"] if menu else ["same", "same"]
        for index, label in enumerate(values):
            start = float(index * 10 + 1)
            identity = {"invocationId": "invocation." + str(index), "frameId": "root", "index": index,
                        "identifier": ("is.workflow.actions.choosefrommenu" if menu
                                       else "is.workflow.actions.showresult"), "prepareSequence": index * 2 + 1}
            native["actions"].append(dict(identity, prepareUptime=start, completionUptime=start + 8))
            progress = dict(context, schema="cherri-native-complete-progress/1", state="active",
                            uptime=start + 1, **identity)
            nodes = [node([], "application", "", 1), node([0], "alert", "", 1 if menu else 2)]
            if menu:
                nodes.append(node([0, 0], "button", label, 0))
            else:
                nodes.extend([node([0, 0], "staticText", label, 0), node([0, 1], "button", "Done", 0)])
            tree = {"schema": "cherri-native-complete-ax/1", "bundleIdentifier": "org.cherrilang.qa.Receiver",
                    "applicationState": 4, "uptime": start + 2, "nodes": nodes}
            detail = dict(identity, progress=pin("progress-" + str(index) + ".json", progress),
                          snapshot=pin("ax-" + str(index) + ".json", tree), containerPath=[0],
                          contentPath=[0, 0], buttonPath=[0, 0] if menu else [0, 1], actualText=label)
            event("choice-observed" if menu else "result-observed", start + 2, detail)
            event("tapped", start + 3, {"invocationId": identity["invocationId"], "frameId": "root",
                                       "buttonPath": detail["buttonPath"], "tapCount": 1,
                                       "returnedUptime": start + 4})
        event("finished", float(len(values) * 10), {"tapCount": len(values)})
        return context, native, rows

    def parse(self, root, context, native, rows, menu=False):
        raw = b"".join(json.dumps(row, sort_keys=True).encode() + b"\n" for row in rows)
        return observation.validate_ui_sequence(
            raw, files=observation.OriginalFiles(root), context=context, native=native,
            expected_displays=() if menu else ("same", "same"),
            expected_choices=("A",) if menu else ())

    def test_equal_adjacent_dialogs_require_distinct_actual_invocations(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            context, native, rows = self.fixture(root)
            result = self.parse(root, context, native, rows)
            self.assertEqual(result["displayed"], ["same", "same"])
            self.assertEqual(result["displayInvocations"], ["invocation.0", "invocation.1"])
            self.assertFalse(result["formalAcceptanceGranted"])
            # No synthetic dialog-absent interval is inserted or required.
            self.assertEqual([row["event"] for row in rows],
                             ["started", "result-observed", "tapped", "result-observed", "tapped", "finished"])

    def test_ui_corruptions_reject_borrowed_invocations_and_unobserved_text(self):
        faults = (
            lambda rows: rows[3]["detail"].update(invocationId="invocation.0"),
            lambda rows: rows[1]["detail"].update(actualText="expected-but-unobserved"),
            lambda rows: rows[1]["detail"].update(frameId="borrowed"),
            lambda rows: rows[1]["detail"].update(prepareSequence=99),
            lambda rows: rows[2]["detail"].update(tapCount=2),
            lambda rows: rows[2]["detail"].update(returnedUptime=True),
            lambda rows: rows[1]["detail"].update(buttonPath=[0, 0]),
            lambda rows: rows[1].update(uptime=20),
            lambda rows: rows[1]["detail"]["snapshot"].update(sha256="0" * 64),
            lambda rows: rows[-1]["detail"].update(tapCount=1),
            lambda rows: rows[1].update(deviceUdid="22222222-2222-4222-8222-222222222222"),
        )
        for index, change in enumerate(faults):
            with self.subTest(fault=index), tempfile.TemporaryDirectory() as directory:
                root = Path(directory)
                context, native, rows = self.fixture(root)
                change(rows)
                with self.assertRaises(observation.FixtureRejected):
                    self.parse(root, context, native, rows)

    def test_original_menu_choice_is_the_actual_tapped_button(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            context, native, rows = self.fixture(root, menu=True)
            result = self.parse(root, context, native, rows, menu=True)
            self.assertEqual(result["selected"], ["A"])
            rows[1]["detail"]["actualText"] = "B"
            with self.assertRaises(observation.FixtureRejected):
                self.parse(root, context, native, rows, menu=True)


if __name__ == "__main__":
    unittest.main()
