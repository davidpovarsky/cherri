#!/usr/bin/env python3
"""Qualify retained original-Pure WordPress outputs without compiler/native replay."""
from __future__ import annotations
import argparse
import base64
import math
from copy import deepcopy
import hashlib
import json
from pathlib import Path
import plistlib
import sys
import unittest
import uuid

sys.dont_write_bytecode = True
import verify_wordpress as gate
import encode_wordpress_fields as encoder
HERE = Path(__file__).resolve().parent
ID = "is.workflow.actions.wordpress.post"
P = "is.workflow.actions."
NAMES = {
    "full": ["content", "image", "label", "post", "result"],
    "references": ["content", "image", "label", "picker", "enabled", "referencedPost", "reusedPost", "result"],
    "optional": ["content", "minimal", "allNil", "emptyText", "absentControls", "inactiveControls"],
    "explicit-empty": ["content", "picker", "emptyFields", "referenceEmpty"],
    "encoded-fields": ["content", "post"],
}
PICKERS = ("Type", "Format", "Status", "Categories", "Tags", "Template")
ALL_KEYS = {"WFInput", "Title", "WFAccount", "Blog", "Type", "Format", "Status",
            "Categories", "Tags", "Advanced", "AllowComments", "Slug", "Excerpt",
            "Date", "Template", "ThumbnailImage", "ShowCustomFields", "CustomFields"}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def strict(value):
    if type(value) is dict:
        return ("dict", tuple((k, strict(v)) for k, v in sorted(value.items())))
    if type(value) is list:
        return ("list", tuple(strict(v) for v in value))
    return (type(value).__name__, value)


def literal_text(value):
    return {"WFSerializationType": "WFTextTokenString", "Value": {"string": value}}


def dictionary(key=None, value=None):
    items = [] if key is None else [{"WFItemType": 0.0, "WFKey": literal_text(key),
                                     "WFValue": literal_text(value)}]
    return {"WFSerializationType": "WFDictionaryFieldValue",
            "Value": {"WFDictionaryFieldValueItems": items}}


def expected_actions(case, ids):
    # This full graph is independent of the production profile/key sets.
    def ref(name):
        return {"Type": "ActionOutput", "OutputUUID": ids[name], "OutputName": name}
    def attachment(name):
        return {"WFSerializationType": "WFTextTokenAttachment", "Value": ref(name)}
    def text(value, ranges):
        return {"WFSerializationType": "WFTextTokenString",
                "Value": {"string": value, "attachmentsByRange": {k: ref(n) for k, n in ranges}}}
    def action(identifier, name, **params):
        return {"WFWorkflowActionIdentifier": P + identifier,
                "WFWorkflowActionParameters": {"UUID": ids[name], "CustomOutputName": name, **params}}
    if case == "full":
        return [
            action("gettext", "content", WFTextActionText="תוכן 🧪"),
            action("gettext", "image", WFTextActionText="synthetic image placeholder"),
            action("gettext", "label", WFTextActionText="פרויקט"),
            action("wordpress.post", "post", WFInput=attachment("content"),
                   Title=text("🧪 \ufffc + \ufffc", [("{3, 1}", "label"), ("{7, 1}", "label")]),
                   WFAccount="synthetic-account", Blog="synthetic-blog", Type="page",
                   Format="quote", Status="draft", Categories="alpha,beta", Tags="tag",
                   Advanced=True, AllowComments=False, Slug="url-slug",
                   Excerpt=text("excerpt \ufffc", [("{8, 1}", "label")]), Date="2026-12-06 12:34",
                   Template="default", ThumbnailImage=attachment("image"), ShowCustomFields=True,
                   CustomFields=dictionary("שלום", "value🧪")),
            action("gettext", "result", WFTextActionText=text("Post \ufffc", [("{5, 1}", "post")])),
        ]
    if case == "references":
        return [
            action("gettext", "content", WFTextActionText="reference content"),
            action("gettext", "image", WFTextActionText="synthetic image placeholder"),
            action("gettext", "label", WFTextActionText="שלום 🧪"),
            action("gettext", "picker", WFTextActionText="opaque provider choice"),
            action("number", "enabled", WFNumberActionNumber="1"),
            action("wordpress.post", "referencedPost", WFInput=attachment("content"),
                   Title=text("\ufffc", [("{0, 1}", "label")]), WFAccount="", Blog="synthetic-blog",
                   Type=attachment("picker"), Format=attachment("picker"), Status=attachment("picker"),
                   Categories=attachment("picker"), Tags=attachment("picker"), Advanced=False,
                   AllowComments=attachment("enabled"), Slug=text("🔗 \ufffc", [("{3, 1}", "label")]),
                   Excerpt=text("\ufffc", [("{0, 1}", "label")]),
                   Date=text("תאריך \ufffc", [("{6, 1}", "label")]), Template=attachment("picker"),
                   ThumbnailImage=attachment("image"), ShowCustomFields=False,
                   CustomFields=dictionary("empty", "")),
            action("wordpress.post", "reusedPost", WFInput=attachment("referencedPost"),
                   Type=attachment("picker"), Template=attachment("picker"), CustomFields=dictionary()),
            action("gettext", "result", WFTextActionText=text("Result \ufffc", [("{7, 1}", "reusedPost")])),
        ]
    if case == "optional":
        return [
            action("gettext", "content", WFTextActionText="optional content"),
            action("wordpress.post", "minimal", WFInput=attachment("content")),
            action("wordpress.post", "allNil", WFInput=attachment("content")),
            action("wordpress.post", "emptyText", WFInput=attachment("content"),
                   Title="", WFAccount="", Blog="", Type="", Format="", Status="", Categories="",
                   Tags="", Advanced=False, AllowComments=False, Slug="", Excerpt="", Date="",
                   Template="", ShowCustomFields=False),
            action("wordpress.post", "absentControls", WFInput=attachment("content"), AllowComments=False,
                   Slug="visible despite absent control", CustomFields=dictionary("absent", "")),
            action("wordpress.post", "inactiveControls", WFInput=attachment("content"), Advanced=False,
                   AllowComments=True, Slug="visible despite false control", ShowCustomFields=False,
                   CustomFields=dictionary("inactive", "still present")),
        ]
    if case == "explicit-empty":
        return [
            action("gettext", "content", WFTextActionText="empty fields content"),
            action("gettext", "picker", WFTextActionText="opaque choice"),
            action("wordpress.post", "emptyFields", WFInput=attachment("content"), Title="",
                   Advanced=False, ShowCustomFields=False, CustomFields=dictionary()),
            action("wordpress.post", "referenceEmpty", WFInput=attachment("content"),
                   Type=attachment("picker"), Format=attachment("picker"), Status=attachment("picker"),
                   Categories=attachment("picker"), Tags=attachment("picker"), Template=attachment("picker"),
                   AllowComments=False, CustomFields=dictionary()),
        ]
    if case == "encoded-fields":
        fields = dictionary()
        fields["Value"]["WFDictionaryFieldValueItems"] = [
            {"WFItemType": 0.0, "WFKey": literal_text(key), "WFValue": literal_text(value)}
            for key, value in [("", ""), ("{opaque}", "{notAVariable} 🧪"),
                               ("שלום", "false / 0 / 0.0")]
        ]
        return [
            action("gettext", "content", WFTextActionText="literal field data"),
            action("wordpress.post", "post", WFInput=attachment("content"), CustomFields=fields),
        ]
    raise ValueError(case)


class WordPressTests(unittest.TestCase):
    evidence = None

    @classmethod
    def setUpClass(cls):
        if cls.evidence is None:
            raise ValueError("Supply retained original evidence")
        cls.receipts, cls.artifacts, cls.snapshots = {}, {}, {}
        for label in ["baseline-01", "candidate-01", "candidate-02", "candidate-03"]:
            root = cls.evidence / label
            path = root / "originals/result.original.json"
            raw = path.read_bytes()
            receipt = json.loads(raw)
            cls.receipts[label] = receipt
            cls.snapshots[str(path)] = sha(raw)
            for name, digest in receipt["inputsSHA256"].items():
                target = root / name
                if sha(target.read_bytes()) != digest:
                    raise ValueError("Original input changed: " + name)
                cls.snapshots[str(target)] = digest
            for row in receipt["steps"]:
                for stream in ["stdout", "stderr"]:
                    target = root / "originals" / (row["name"] + "." + stream + ".original")
                    if sha(target.read_bytes()) != row[stream + "SHA256"]:
                        raise ValueError("Original stream changed")
                    cls.snapshots[str(target)] = row[stream + "SHA256"]
                if "unsignedSHA256" in row:
                    target = root / "fixtures" / (row["name"] + "_unsigned.shortcut")
                    raw = target.read_bytes()
                    if sha(raw) != row["unsignedSHA256"]:
                        raise ValueError("Original artifact changed")
                    cls.artifacts[row["name"]] = (raw, plistlib.loads(raw))
                    cls.snapshots[str(target)] = sha(raw)

    @classmethod
    def tearDownClass(cls):
        if any(sha(Path(p).read_bytes()) != digest for p, digest in cls.snapshots.items()):
            raise AssertionError("Retained originals changed")

    def workflow(self, case="full"):
        return deepcopy(self.artifacts[case][1])

    def assert_exact(self, case):
        workflow = self.workflow(case)
        actions = workflow["WFWorkflowActions"]
        self.assertEqual(len(actions), len(NAMES[case]))
        ids = {}
        for name, action in zip(NAMES[case], actions):
            params = action["WFWorkflowActionParameters"]
            self.assertEqual(params["CustomOutputName"], name)
            self.assertEqual(str(uuid.UUID(params["UUID"])), params["UUID"])
            ids[name] = params["UUID"]
        self.assertEqual(len(set(ids.values())), len(ids))
        expected = self.workflow("original-header")
        expected["WFWorkflowActions"] = expected_actions(case, ids)
        self.assertEqual(strict(workflow), strict(expected))
        self.assertEqual(gate.verify_bytes(self.artifacts[case][0])["status"], "PASS_SCOPED_WORDPRESS_WIRE")

    def assert_reject(self, workflow, pattern=None):
        with self.assertRaisesRegex(gate.WireError, pattern or "."):
            gate.verify_workflow(workflow)

    def test_full_original_tree_all_eighteen_fields_and_result_use(self):
        self.assert_exact("full")
        params = self.workflow()["WFWorkflowActions"][3]["WFWorkflowActionParameters"]
        self.assertEqual(set(params) - {"UUID", "CustomOutputName"}, ALL_KEYS)

    def test_reference_profile_real_producers_and_chained_result(self):
        self.assert_exact("references")

    def test_optional_nil_empty_false_and_inactive_fields(self):
        self.assert_exact("optional")

    def test_explicit_empty_profiles_full_original_tree(self):
        self.assert_exact("explicit-empty")

    def test_original_header_control(self):
        rows = self.workflow("original-header")["WFWorkflowActions"]
        self.assertEqual(len(rows), 1)
        self.assertEqual(rows[0]["WFWorkflowActionIdentifier"], P + "gettext")
        params = rows[0]["WFWorkflowActionParameters"]
        self.assertEqual(set(params), {"UUID", "CustomOutputName", "WFTextActionText"})
        self.assertEqual(params["CustomOutputName"], "header")
        self.assertEqual(params["WFTextActionText"], "header sentinel")
        uuid.UUID(params["UUID"])

    def test_original_producer_source_binary_and_no_runtime_inheritance(self):
        for receipt in self.receipts.values():
            self.assertEqual(receipt["status"], "EXECUTED_NEW_ORIGINAL_PURE_BATCH")
            self.assertTrue(receipt["inputsUnchanged"])
            self.assertEqual(receipt["producerBefore"], receipt["producerAfter"])
            self.assertEqual(len(receipt["producerBefore"]["sourceFiles"]), 112)
            self.assertEqual(receipt["producerBefore"]["source"]["head"], "bcc0095754e2cc0baaeb4d93dae172b8153b4716")
            self.assertEqual(receipt["producerBefore"]["binarySHA256"], "cb13cdbb1757783f21d81873fd2d907d6ad14ed0de5fe966ffffe7f2a8336046")
            self.assertEqual([receipt[k] for k in ["compilerBuildsInBatch", "signingCalls", "nativeExecutions"]], [0, 0, 0])
            self.assertFalse(receipt["historicalProducerAcceptanceInherited"])
            self.assertFalse(receipt["wireComparisonPassed"])

    def test_missing_api_baselines_retain_two_delivered_and_two_discarded_profiles(self):
        rows = self.receipts["baseline-01"]["steps"]
        self.assertEqual(len(rows), 4)
        for row in rows:
            self.assertEqual(row["exitCode"], 1)
            self.assertNotIn("unsignedSHA256", row)
            stream = self.evidence / "baseline-01/originals" / (row["name"] + ".stdout.original")
            self.assertIn(b"Undefined action", stream.read_bytes())

    def test_candidate_artifact_custody_is_complete_and_case_owned(self):
        rows = self.receipts["candidate-02"]["steps"]
        expected = ["full", "references", "optional", "explicit-empty", "original-header",
                    "reject-required-nil", "reject-global", "reject-mutable",
                    "reject-picker-token", "reject-account-reference", "reject-control-reference",
                    "reject-auto-empty", "reject-dict-number"]
        self.assertEqual([r["name"] for r in rows], expected)
        self.assertEqual(set(self.artifacts), set(expected) | {"encoded-fields"})
        for row in rows:
            self.assertEqual(row["exitCode"], 0)
            self.assertFalse(row["timedOut"])
            self.assertGreater(row["unsignedBytes"], 0)
            self.assertEqual(sha((self.evidence / "candidate-02/fixtures" / (row["name"] + "_unsigned.shortcut")).read_bytes()), row["unsignedSHA256"])
        original = self.receipts["candidate-01"]["steps"]
        self.assertEqual(len(original), 17)
        self.assertFalse(any("unsignedSHA256" in r for r in original))
        self.assertFalse(self.receipts["candidate-02"]["completeExpectedBatch"])

    def test_encoded_literal_fields_full_original_tree(self):
        self.assert_exact("encoded-fields")
        original = self.workflow("encoded-fields")
        result = gate.verify_workflow(original)
        expected_paths = [
            ["WFWorkflowActions", 1, "WFWorkflowActionParameters", "CustomFields",
             "Value", "WFDictionaryFieldValueItems", i, "WFItemType"] for i in range(3)
        ]
        self.assertEqual([r["path"] for r in result["knownNativeNormalizations"]], expected_paths)
        self.assertTrue(all(r["submittedType"] == "plist real 0" and
                            r["nativeReturnedType"] == "plist integer 0"
                            for r in result["knownNativeNormalizations"]))
        self.assertEqual(strict(original), strict(self.workflow("encoded-fields")))

    def test_encoder_is_original_source_and_matches_compiled_reference_bytes(self):
        raw = (HERE / "fixtures/encoded-fields.json").read_bytes()
        fields = encoder.parse_fields(raw)
        code = encoder.encode_reference("edgeFields", fields)
        captured = (self.evidence / "candidate-03/fixtures/encoded-fields.cherri").read_text()
        self.assertIn(code, captured)
        _, identifier, payload = code.strip().split()
        self.assertEqual(identifier, "edgeFields")
        decoded = json.loads(base64.b64decode(payload, validate=True))
        self.assertEqual(decoded, encoder.text_fields(fields))
        items = decoded["Value"]["WFDictionaryFieldValueItems"]
        self.assertTrue(all(type(item["WFItemType"]) is int and item["WFItemType"] == 0 for item in items))
        for item, (key, value) in zip(items, fields.items()):
            self.assertEqual(item["WFKey"], literal_text(key))
            self.assertEqual(item["WFValue"], literal_text(value))
        for name in ["full", "references", "optional", "explicit-empty", "encoded-fields"]:
            artifact = self.workflow(name)
            for row in artifact["WFWorkflowActions"]:
                if "CustomFields" in row["WFWorkflowActionParameters"]:
                    cells = row["WFWorkflowActionParameters"]["CustomFields"]["Value"]["WFDictionaryFieldValueItems"]
                    for cell in cells:
                        self.assertIs(type(cell["WFItemType"]), float)
                        self.assertEqual(cell["WFItemType"], 0.0)
                        self.assertEqual(math.copysign(1.0, cell["WFItemType"]), 1.0)

    def test_encoder_rejects_unsafe_names_shapes_duplicates_and_bounds(self):
        for fields in [None, [], {"x": False}, {"x": 0}, {"x": None},
                       {"x": []}, {"x": {}}, {1: "x"}, {str(i): "v" for i in range(1025)}]:
            with self.assertRaises(ValueError):
                encoder.encode_reference("fields", fields)
        for name in ["", "x y", "#ref x", "x\\ny", "é", "0start", "x" * 97,
                     encoder.EMPTY_NAME]:
            with self.assertRaises(ValueError):
                encoder.encode_reference(name, {})
        for raw in [b"", b"[]", b'{"a":"x","a":"y"}', b'{"x":false}',
                    b'{"x":{"a":"x","a":"y"}}', b"\\xff", b"x" * (encoder.MAX_BYTES + 1)]:
            with self.assertRaises((ValueError, UnicodeError)):
                encoder.parse_fields(raw)
        with self.assertRaises(ValueError):
            encoder.encode_reference("fields", {"x": "x" * encoder.MAX_BYTES})
        self.assertEqual(encoder.parse_fields(b'{"":""}'), {"": ""})
        self.assertEqual(encoder.text_fields({}), dictionary())

    def test_native_typed_boundary_preserves_originals_and_reports_exact_normalization(self):
        root = self.evidence / "native-boundary-01"
        raw = (root / "receipt.json").read_bytes()
        self.assertEqual(sha(raw), "f0c40a3af97201b6cb73e5f16ee744cc6ad38f7814225fdb6a05a145d7bd914b")
        receipt = json.loads(raw)
        self.assertEqual(receipt["status"], "OBSERVED_TYPED_NATIVE_BOUNDARY")
        self.assertEqual(receipt["caseCount"], 2)
        self.assertEqual(receipt["exit"], 0)
        self.assertTrue(receipt["producerUnchanged"])
        self.assertEqual(receipt["producerBefore"], receipt["producerAfter"])
        self.assertEqual(receipt["inputsChanged"], [])
        self.assertEqual([receipt[k] for k in ["providerPerformCalls", "guiCalls",
                                               "simulatorCalls", "priorNativeCasesReplayed"]], [0, 0, 0, 0])
        for name, member in receipt["files"].items():
            data = (root / name).read_bytes()
            self.assertEqual(sha(data), member["sha256"])
            self.snapshots[str(root / name)] = sha(data)
        self.snapshots[str(root / "receipt.json")] = sha(raw)
        observations = json.loads((root / "observations.json").read_bytes())
        self.assertEqual([r["name"] for r in observations], ["encoded-fields", "explicit-empty"])
        self.assertEqual(sum(r["parameterCount"] for r in observations), 7)
        for obs in observations:
            self.assertIs(obs["isMissing"], False)
            self.assertIs(obs["actionExecuted"], False)
            self.assertTrue(all(v is True for v in obs["validity"].values()))
            name = obs["name"]
            original = self.workflow(name)["WFWorkflowActions"][obs["actionIndex"]]["WFWorkflowActionParameters"]
            original = {k: v for k, v in original.items() if k not in {"UUID", "CustomOutputName"}}
            submitted = plistlib.loads((root / (name + ".submitted.plist")).read_bytes())
            returned = plistlib.loads((root / (name + ".returned.plist")).read_bytes())
            self.assertEqual(strict(submitted), strict(original))
            expected = deepcopy(submitted)
            if name == "encoded-fields":
                self.assertNotEqual(strict(returned), strict(submitted))
                for cell in expected["CustomFields"]["Value"]["WFDictionaryFieldValueItems"]:
                    self.assertIs(type(cell["WFItemType"]), float)
                    self.assertEqual(cell["WFItemType"], 0.0)
                    cell["WFItemType"] = 0
                self.assertEqual([x["objCType"] for x in obs["beforeNumbers"]], ["d"] * 3)
                self.assertEqual([x["objCType"] for x in obs["returnedNumbers"]], ["q"] * 3)
                self.assertEqual([x["cfNumberType"] for x in obs["beforeNumbers"]], [6] * 3)
                self.assertEqual([x["cfNumberType"] for x in obs["returnedNumbers"]], [4] * 3)
            self.assertEqual(strict(returned), strict(expected))

    def test_custom_fields_numeric_normalization_is_narrow_and_read_only(self):
        original = self.workflow("encoded-fields")
        for value in [False, True, "0", None, -0.0, 0.5, 1, -1, float("nan"), float("inf")]:
            changed = deepcopy(original)
            changed["WFWorkflowActions"][1]["WFWorkflowActionParameters"]["CustomFields"]["Value"]["WFDictionaryFieldValueItems"][0]["WFItemType"] = value
            self.assert_reject(changed, "custom-fields-flat-text-only")
        integer = deepcopy(original)
        for item in integer["WFWorkflowActions"][1]["WFWorkflowActionParameters"]["CustomFields"]["Value"]["WFDictionaryFieldValueItems"]:
            item["WFItemType"] = 0
        before = strict(integer)
        self.assertEqual(gate.verify_workflow(integer)["knownNativeNormalizations"], [])
        self.assertEqual(strict(integer), before)

    def test_native_contract_eighteen_observed_field_pairs(self):
        raw = (HERE / "native-contract.json").read_bytes()
        self.assertEqual(sha(raw), "6e0de0e23780dba66d6d95a9cc5f581016191170486099db69f3a18316264962")
        contract = json.loads(raw)
        self.assertEqual(contract["native_identifier"], ID)
        self.assertEqual(contract["native_class"], "WFWordPressPostAction")
        self.assertEqual(contract["provider"], "WFBundledActionProvider")
        self.assertIsNone(contract["app_intent_descriptor"])
        self.assertFalse(contract["runtime_executed"])
        self.assertEqual(len(contract["parameters"]), 18)
        native = {p["key"]: p["observed_native_parameter"] for p in contract["parameters"]}
        self.assertEqual(set(native), ALL_KEYS)
        for key in PICKERS:
            self.assertEqual(native[key]["stateClass"], "WFStringSubstitutableState")
        for key in ["Advanced", "ShowCustomFields"]:
            self.assertEqual(native[key]["stateClass"], "WFNumberParameterState")
            self.assertEqual(native[key]["variableTypes"], [])

    def test_static_type_boundaries_rejected_by_actual_original_compiler(self):
        rows = {r["name"]: r for r in self.receipts["candidate-01"]["steps"]}
        for name in ["reject-content-literal", "reject-control-number", "reject-dict-shape", "reject-picker-literal"]:
            self.assertEqual(rows[name]["exitCode"], 1)
            self.assertNotIn("unsignedSHA256", rows[name])
            stream = self.evidence / "candidate-01/originals" / (name + ".stdout.original")
            self.assertIn(b"Invalid value", stream.read_bytes())

    def test_actual_unsupported_compiled_wires_fail_closed(self):
        cases = {
            "reject-required-nil": "missing-content-reference",
            "reject-global": "E_REFERENCE",
            "reject-mutable": "E_REFERENCE",
            "reject-picker-token": "E_INPUT_ATTACHMENT",
            "reject-account-reference": "account-blog-literal-only",
            "reject-control-reference": "control-literal-boolean",
            "reject-auto-empty": "custom-fields-wrapper",
            "reject-dict-number": "custom-fields-flat-text-only",
        }
        for name, pattern in cases.items():
            with self.subTest(name=name):
                self.assertIn(name, self.artifacts)
                with self.assertRaisesRegex(gate.WireError, pattern):
                    gate.verify_bytes(self.artifacts[name][0])

    def test_empty_shape_matches_retained_native_parameter_not_value_object(self):
        expected = dictionary()
        native = json.loads((HERE / "native-empty-observation.json").read_bytes())[0]
        self.assertEqual(strict(native["submitted"]["CustomFields"]), strict(expected))
        self.assertEqual(strict(native["serialized"]["CustomFields"]), strict(expected))
        self.assertIs(native["validity"]["CustomFields"], True)
        for i in [2, 3]:
            actual = self.workflow("explicit-empty")["WFWorkflowActions"][i]["WFWorkflowActionParameters"]["CustomFields"]
            self.assertEqual(strict(actual), strict(expected))
        old = self.workflow("reject-auto-empty")["WFWorkflowActions"][-1]["WFWorkflowActionParameters"]["CustomFields"]
        self.assertEqual(old, {})
        self.assertNotEqual(strict(old), strict(expected))

    def test_required_and_unknown_fields_causal_rejection(self):
        original = self.workflow()
        gate.verify_workflow(original)
        missing = deepcopy(original)
        del missing["WFWorkflowActions"][3]["WFWorkflowActionParameters"]["WFInput"]
        self.assert_reject(missing, "missing-content-reference")
        for key in ["Unknown", "AppIntentDescriptor", "WFWordPressNotebook"]:
            changed = deepcopy(original)
            changed["WFWorkflowActions"][3]["WFWorkflowActionParameters"][key] = ""
            self.assert_reject(changed, "unsupported-native-parameter")

    def test_real_reference_identity_order_name_and_transforms(self):
        original = self.workflow()
        gate.verify_workflow(original)
        for fault in ["missing", "future", "wrong-name", "extra", "wrong-type"]:
            changed = deepcopy(original)
            params = changed["WFWorkflowActions"][3]["WFWorkflowActionParameters"]
            reference = params["WFInput"]["Value"]
            if fault == "missing":
                reference["OutputUUID"] = "00000000-0000-0000-0000-000000000001"
            elif fault == "future":
                reference.update(OutputUUID=changed["WFWorkflowActions"][4]["WFWorkflowActionParameters"]["UUID"], OutputName="result")
            elif fault == "wrong-name":
                reference["OutputName"] = "image"
            elif fault == "extra":
                reference["Aggrandizements"] = []
            else:
                reference["Type"] = "Variable"
            self.assert_reject(changed, "E_REFERENCE")

    def test_case_insensitive_duplicate_producer_identity_rejected(self):
        original = self.workflow()
        gate.verify_workflow(original)
        changed = deepcopy(original)
        params = changed["WFWorkflowActions"]
        params[1]["WFWorkflowActionParameters"]["UUID"] = params[0]["WFWorkflowActionParameters"]["UUID"].upper()
        self.assert_reject(changed, "duplicate-output-identity")

    def test_utf16_range_and_repeated_named_reference_guards(self):
        original = self.workflow()
        gate.verify_workflow(original)
        for fault in ["offset", "missing", "extra", "wrong-name"]:
            changed = deepcopy(original)
            token = changed["WFWorkflowActions"][3]["WFWorkflowActionParameters"]["Title"]["Value"]
            ranges = token["attachmentsByRange"]
            if fault == "offset":
                ranges["{2, 1}"] = ranges.pop("{3, 1}")
            elif fault == "missing":
                del ranges["{7, 1}"]
            elif fault == "extra":
                ranges["{0, 1}"] = deepcopy(ranges["{3, 1}"])
            else:
                ranges["{3, 1}"]["OutputName"] = "image"
            self.assert_reject(changed, "E_TITLE_RANGE|E_REFERENCE_NAME")

    def test_six_native_picker_carriers_require_plain_text_or_attachment(self):
        original = self.workflow("references")
        gate.verify_workflow(original)
        for key in PICKERS:
            for value in [True, 0, None, [], {"WFSerializationType": "WFTextTokenString", "Value": {"string": "text"}}]:
                changed = deepcopy(original)
                changed["WFWorkflowActions"][5]["WFWorkflowActionParameters"][key] = value
                self.assert_reject(changed, "E_INPUT_ATTACHMENT")

    def test_account_blog_are_literal_and_controls_are_real_booleans(self):
        original = self.workflow()
        gate.verify_workflow(original)
        for key in ["WFAccount", "Blog", "Advanced", "ShowCustomFields"]:
            for value in [None, 0, 1, [], {}]:
                changed = deepcopy(original)
                changed["WFWorkflowActions"][3]["WFWorkflowActionParameters"][key] = value
                self.assert_reject(changed, "account-blog-literal-only|control-literal-boolean")

    def test_allow_comments_keeps_boolean_or_actual_reference(self):
        rows = self.workflow("references")["WFWorkflowActions"]
        reference = rows[5]["WFWorkflowActionParameters"]["AllowComments"]
        self.assertEqual(reference["Value"]["OutputUUID"], rows[4]["WFWorkflowActionParameters"]["UUID"])
        for value in [0, 1, "", None, [], {"Value": True}]:
            changed = self.workflow()
            changed["WFWorkflowActions"][3]["WFWorkflowActionParameters"]["AllowComments"] = value
            self.assert_reject(changed, "E_INPUT_ATTACHMENT")

    def test_custom_dictionary_rejects_missing_items_nested_dynamic_and_duplicates(self):
        original = self.workflow()
        gate.verify_workflow(original)
        for fault in ["missing-items", "null-items", "wrong-type", "bool-type", "dynamic-value", "nested", "duplicate", "extra-cell"]:
            changed = deepcopy(original)
            value = changed["WFWorkflowActions"][3]["WFWorkflowActionParameters"]["CustomFields"]
            items = value["Value"]["WFDictionaryFieldValueItems"]
            if fault == "missing-items":
                value["Value"] = {}
            elif fault == "null-items":
                value["Value"]["WFDictionaryFieldValueItems"] = None
            elif fault == "wrong-type":
                items[0]["WFItemType"] = 1
            elif fault == "bool-type":
                items[0]["WFItemType"] = False
            elif fault == "dynamic-value":
                items[0]["WFValue"] = deepcopy(changed["WFWorkflowActions"][3]["WFWorkflowActionParameters"]["Title"])
            elif fault == "nested":
                items[0]["WFValue"] = dictionary("nested", "text")
            elif fault == "duplicate":
                items.append(deepcopy(items[0]))
            else:
                items[0]["unexpected"] = True
            self.assert_reject(changed, "custom-fields|dictionary-")

    def test_guard_is_read_only_and_other_actions_are_explicitly_unverified(self):
        for case in NAMES:
            original = self.workflow(case)
            before = strict(original)
            result = gate.verify_workflow(original)
            self.assertEqual(strict(original), before)
            self.assertFalse(result["nativeRuntimeCredit"])
            self.assertFalse(result["runtimeContentSubtypeProven"])
            self.assertFalse(result["otherActionParametersVerified"])
            verified = {r["index"] for r in result["verifiedWordPressActions"]}
            self.assertEqual(verified, {i for i, r in enumerate(original["WFWorkflowActions"]) if r["WFWorkflowActionIdentifier"] == ID})
            self.assertEqual(set(result["unverifiedOtherActionIndices"]), set(range(len(original["WFWorkflowActions"]))) - verified)

    def test_input_bounds_malformed_shapes_and_no_target_rejected(self):
        for value in [b"", b"not a plist", b"x" * (16 * 1024 * 1024 + 1), "text"]:
            with self.assertRaises(gate.WireError):
                gate.verify_bytes(value)
        for value in [None, [], {}, {"WFWorkflowActions": {}}, {"WFWorkflowActions": [None]}]:
            self.assert_reject(value)
        self.assert_reject(self.workflow("original-header"), "no-wordpress-actions")

    def test_output_names_require_owned_uuid(self):
        changed = self.workflow()
        del changed["WFWorkflowActions"][0]["WFWorkflowActionParameters"]["UUID"]
        self.assert_reject(changed, "output-name")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--evidence", type=Path, required=True)
    args = parser.parse_args()
    WordPressTests.evidence = args.evidence
    suite = unittest.defaultTestLoader.loadTestsFromTestCase(WordPressTests)
    result = unittest.TextTestRunner(verbosity=2).run(suite)
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    raise SystemExit(main())
