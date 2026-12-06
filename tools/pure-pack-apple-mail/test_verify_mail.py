#!/usr/bin/env python3
"""Verify retained original-Pure Mail outputs; this suite never invokes Pure."""
from __future__ import annotations
import base64
import copy
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import plistlib
import re
import subprocess
import sys
import unittest
import uuid

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
SPEC = importlib.util.spec_from_file_location("pure_mail_wire_under_test", HERE / "verify_mail.py")
wire = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(wire)
ENCODER_SPEC = importlib.util.spec_from_file_location("pure_mail_descriptor_encoder", HERE / "encode_mail_descriptors.py")
encoder = importlib.util.module_from_spec(ENCODER_SPEC)
ENCODER_SPEC.loader.exec_module(encoder)
FIELDS = {
    "ArchiveMessageIntent": {"entities"},
    "ComposeMessageIntent": {"to", "cc", "bcc", "subject", "body", "account", "attachments"},
    "DeleteDraftIntent": {"entities"},
    "DeleteMessageIntent": {"entities"},
    "ForwardMessageIntent": {"target", "to", "cc", "bcc", "subject", "body", "account", "attachments"},
    "ReplyMessageIntent": {"target", "to", "cc", "bcc", "subject", "body", "account", "attachments", "isReplyAll"},
    "SaveDraftIntent": {"target"},
    "SendDraftIntent": {"target", "sendLaterDate"},
    "SendMail": {"to", "cc", "bcc", "attachments", "subject", "body", "account", "inReplyTo"},
    "SetMailMessageIsRead": {"message", "read"},
    "UnsubscribeMessageIntent": {"messages"},
    "UpdateMessageIntent": {"target", "isRead", "isFlagged", "isJunk", "flagColor", "mailbox"},
}
REQUIRED = {
    "ArchiveMessageIntent": {"entities"}, "ComposeMessageIntent": set(),
    "DeleteDraftIntent": {"entities"}, "DeleteMessageIntent": {"entities"},
    "ForwardMessageIntent": {"target"}, "ReplyMessageIntent": {"target"},
    "SaveDraftIntent": {"target"}, "SendDraftIntent": {"target"},
    "SendMail": {"to", "cc", "bcc", "attachments"},
    "SetMailMessageIsRead": {"message", "read"},
    "UnsubscribeMessageIntent": {"messages"}, "UpdateMessageIntent": {"target"},
}
VOID = {"DeleteDraftIntent", "SendDraftIntent", "SendMail", "SetMailMessageIsRead", "UnsubscribeMessageIntent"}
IDENTITY = {"UUID", "CustomOutputName", "AppIntentDescriptor"}


class MailWireTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.batch = Path(os.environ["PURE_MAIL_BATCH"]).resolve(strict=True)
        selected = json.loads((cls.batch / "qualified-case-set.json").read_bytes())
        if selected.get("schema") != "pure-mail-selected-originals/1":
            raise AssertionError("Require an explicitly incremental original case index")
        expected = json.loads((HERE / "fixtures/cases.json").read_bytes())["candidate"]
        if [entry["name"] for entry in selected["cases"]] != list(expected):
            raise AssertionError("Original case selection is incomplete or duplicated")
        origins = {}
        for key, origin in selected["origins"].items():
            raw = (cls.batch / origin["receiptPath"]).read_bytes()
            if hashlib.sha256(raw).hexdigest() != origin["receiptSHA256"]:
                raise AssertionError("Original producer receipt changed")
            record = json.loads(raw)
            if not record["inputsUnchanged"] or record["producerBefore"] != record["producerAfter"]:
                raise AssertionError("Original producer custody failed")
            origins[key] = record
        cls.receipt = {"steps": []}  # Selected original steps, never a synthetic original run.
        cls.originals = {}
        cls.digests = {}
        for entry in selected["cases"]:
            name, row = entry["name"], entry["step"]
            origin = origins[entry["origin"]]
            matching = [step for step in origin["steps"] if step["name"] == name]
            if matching != [row] or row["exitCode"] != expected[name] or row["timedOut"]:
                raise AssertionError("Selected original compiler outcome is not qualified: " + name)
            if hashlib.sha256((cls.batch / "fixtures" / (name + ".cherri")).read_bytes()).hexdigest() != row["sourceSHA256"]:
                raise AssertionError("Selected original source changed")
            if hashlib.sha256((HERE / "fixtures" / (name + ".cherri")).read_bytes()).hexdigest() != row["sourceSHA256"]:
                raise AssertionError("Current source differs from the selected original invocation")
            for stream in ["stdout", "stderr"]:
                raw = (cls.batch / "originals" / (name + "." + stream + ".original")).read_bytes()
                if hashlib.sha256(raw).hexdigest() != row[stream + "SHA256"]:
                    raise AssertionError("Selected original stream changed")
            cls.receipt["steps"].append(row)
            if row["exitCode"] == 0:
                path = cls.batch / "fixtures" / (name + "_unsigned.shortcut")
                raw = path.read_bytes()
                if hashlib.sha256(raw).hexdigest() != row["unsignedSHA256"]:
                    raise AssertionError("Original artifact changed: " + name)
                cls.originals[name] = plistlib.loads(raw)
                cls.digests[name] = hashlib.sha256(raw).hexdigest()
            elif (cls.batch / "fixtures" / (name + "_unsigned.shortcut")).exists():
                raise AssertionError("Rejected original invocation has an artifact")

    def source(self, name="all-fields"):
        return copy.deepcopy(self.originals[name])

    def action(self, workflow, intent):
        return next(a for a in workflow["WFWorkflowActions"]
                    if a["WFWorkflowActionIdentifier"] == "com.apple.mail." + intent)

    def params(self, workflow, intent):
        return self.action(workflow, intent)["WFWorkflowActionParameters"]

    def rejected(self, workflow, code):
        with self.assertRaisesRegex(wire.WireError, "^" + re.escape(code)):
            wire.verify(workflow)

    def rejected_original(self, name, code):
        self.rejected(self.source(name), code)

    def test_full_47_fields_and_12_original_identities(self):
        workflow = self.source()
        result = wire.verify(workflow)
        self.assertEqual((result["totalActionCount"], result["checkedActionCount"]), (19, 12))
        actual = {}
        for action in workflow["WFWorkflowActions"]:
            identifier = action["WFWorkflowActionIdentifier"]
            if identifier.startswith("com.apple.mail."):
                actual[identifier.removeprefix("com.apple.mail.")] = set(action["WFWorkflowActionParameters"]) - IDENTITY
        self.assertEqual(actual, FIELDS)
        self.assertEqual(sum(map(len, actual.values())), 47)
        self.assertEqual(len(result["referenceEdges"]), 33)
        self.assertEqual(result["voidIdentityAnchorCount"], 5)
        self.assertIs(result["nativeRuntimeCredit"], False)
        self.assertIs(result["entityTypeValidityVerified"], False)

    def test_descriptors_preserve_all_four_original_strings(self):
        for action in self.source()["WFWorkflowActions"]:
            identifier = action["WFWorkflowActionIdentifier"]
            if not identifier.startswith("com.apple.mail."):
                continue
            intent = identifier.removeprefix("com.apple.mail.")
            descriptor = action["WFWorkflowActionParameters"]["AppIntentDescriptor"]
            self.assertEqual(descriptor, {"TeamIdentifier": "0000000000", "BundleIdentifier": "com.apple.mail",
                                          "Name": "Mail", "AppIntentIdentifier": intent})
            self.assertTrue(all(type(v) is str for v in descriptor.values()))

    def test_optional_omission_and_explicit_false_are_distinct(self):
        workflow = self.source("optional")
        result = wire.verify(workflow)
        self.assertEqual((result["totalActionCount"], result["checkedActionCount"]), (19, 12))
        self.assertEqual(len(result["referenceEdges"]), 14)
        for intent, required in REQUIRED.items():
            self.assertEqual(set(self.params(workflow, intent)) - IDENTITY, required)
        self.assertIs(self.params(workflow, "SetMailMessageIsRead")["read"], False)
        self.assertNotIn("isReplyAll", self.params(workflow, "ReplyMessageIntent"))

    def test_literal_false_and_empty_text_values_survive(self):
        workflow = self.source()
        for intent in ["ComposeMessageIntent", "ForwardMessageIntent", "ReplyMessageIntent", "SendMail"]:
            self.assertEqual(self.params(workflow, intent)["body"], "")
            self.assertEqual(self.params(workflow, intent)["subject"], "שלום 🧪")
        self.assertIs(self.params(workflow, "ReplyMessageIntent")["isReplyAll"], False)
        self.assertIs(self.params(workflow, "SetMailMessageIsRead")["read"], False)
        update = self.params(workflow, "UpdateMessageIntent")
        self.assertIs(update["isRead"], False)
        self.assertIs(update["isFlagged"], True)
        self.assertIs(update["isJunk"], False)

    def test_references_resolve_47_actual_prior_edges(self):
        workflow = self.source("references")
        result = wire.verify(workflow)
        self.assertEqual((result["totalActionCount"], result["checkedActionCount"]), (21, 12))
        self.assertEqual(len(result["referenceEdges"]), 47)
        actions = workflow["WFWorkflowActions"]
        for edge in result["referenceEdges"]:
            self.assertLess(edge["producerIndex"], edge["consumerIndex"])
            producer = actions[edge["producerIndex"]]["WFWorkflowActionParameters"]
            self.assertEqual((producer["UUID"], producer["CustomOutputName"]),
                             (edge["outputUUID"], edge["outputName"]))
            self.assertNotIn(actions[edge["producerIndex"]]["WFWorkflowActionIdentifier"],
                             {"com.apple.mail." + intent for intent in VOID})

    def test_utf16_hebrew_emoji_and_whole_date_token(self):
        workflow = self.source("references")
        subject = self.params(workflow, "ComposeMessageIntent")["subject"]
        self.assertEqual(subject["WFSerializationType"], "WFTextTokenString")
        self.assertEqual(subject["Value"]["string"], "🧪 שלום \ufffc")
        self.assertEqual(set(subject["Value"]["attachmentsByRange"]), {"{8, 1}"})
        date = self.params(workflow, "SendDraftIntent")["sendLaterDate"]
        self.assertEqual(date["Value"]["string"], "\ufffc")
        self.assertEqual(set(date["Value"]["attachmentsByRange"]), {"{0, 1}"})
        reference = date["Value"]["attachmentsByRange"]["{0, 1}"]
        producer = next(a for a in workflow["WFWorkflowActions"]
                        if a["WFWorkflowActionParameters"].get("UUID") == reference["OutputUUID"])
        self.assertEqual(producer["WFWorkflowActionIdentifier"], "is.workflow.actions.date")
        self.assertEqual(producer["WFWorkflowActionParameters"]["WFDateActionMode"], "Specified Date")
        self.assertEqual(producer["WFWorkflowActionParameters"]["WFDateActionDate"], "2026-12-06T09:30:00Z")

    def test_literal_and_dynamic_flag_profiles_are_distinct_native_carriers(self):
        literal = self.params(self.source(), "UpdateMessageIntent")["flagColor"]
        dynamic = self.params(self.source("references"), "UpdateMessageIntent")["flagColor"]
        self.assertEqual(literal, "red")
        self.assertEqual(dynamic["WFSerializationType"], "WFTextTokenAttachment")
        self.assertEqual(dynamic["Value"]["Type"], "ActionOutput")
        self.assertEqual(dynamic["Value"]["OutputName"], "flagChoice")
        self.assertNotIn("attachmentsByRange", dynamic["Value"])

    def test_repeated_occurrences_have_unique_original_uuids(self):
        workflow = self.source("repeated-occurrences")
        result = wire.verify(workflow)
        self.assertEqual((result["totalActionCount"], result["checkedActionCount"]), (11, 10))
        ids = [a["WFWorkflowActionParameters"]["UUID"] for a in workflow["WFWorkflowActions"]]
        self.assertEqual(len({str(uuid.UUID(value)) for value in ids}), 11)
        flags = [a["WFWorkflowActionParameters"]["flagColor"] for a in workflow["WFWorkflowActions"]
                 if a["WFWorkflowActionIdentifier"] == "com.apple.mail.UpdateMessageIntent"]
        self.assertEqual(flags, ["red", "orange", "yellow", "green", "blue", "purple", "gray", "defaultColor"])
        self.assertEqual(len(result["referenceEdges"]), 8)

    def test_original_pure_void_declarations_are_empty_and_unconsumed(self):
        source = (HERE / "Mail.cherri").read_text()
        # Use the actual declaration terminators; the five void operations do not
        # acquire a synthetic : variable just to obtain an identity UUID.
        for intent in VOID:
            body = source.split("action 'com.apple.mail." + intent + "'", 1)[1].split("action '", 1)[0]
            signature = body.split("\n)", 1)[1].split("\n", 1)[0]
            self.assertEqual(signature, "")
        workflow = self.source()
        result = wire.verify(workflow)
        void_uuids = {self.params(workflow, intent)["UUID"] for intent in VOID}
        self.assertTrue(void_uuids.isdisjoint(edge["outputUUID"] for edge in result["referenceEdges"]))

    def test_encoded_descriptor_declarations_match_original_contract(self):
        generated = encoder.descriptor_lines()
        actual = [line for line in (HERE / "Mail.cherri").read_text().splitlines() if line.startswith("#ref ")]
        self.assertEqual(actual, generated)
        self.assertEqual(len(generated), 12)
        for line in generated:
            _, name, encoded = line.split()
            descriptor = json.loads(base64.b64decode(encoded, validate=True))
            self.assertEqual(name, "pureMailDescriptor" + descriptor["AppIntentIdentifier"])
            self.assertEqual(set(descriptor), {"TeamIdentifier", "BundleIdentifier", "Name", "AppIntentIdentifier"})

    def test_actual_descriptor_mismatch_is_rejected(self):
        self.rejected_original("reject-descriptor-mismatch", "E_MAIL_DESCRIPTOR")

    def test_actual_literal_descriptor_wrapper_is_rejected(self):
        workflow = self.source("descriptor-literal-baseline")
        raw = self.params(workflow, "ComposeMessageIntent")["AppIntentDescriptor"]
        self.assertEqual(raw["WFSerializationType"], "WFDictionaryFieldValue")
        self.rejected(workflow, "E_MAIL_DESCRIPTOR")

    def test_actual_required_nil_is_rejected(self):
        self.rejected_original("reject-required-nil", "E_MAIL_REQUIRED:read")

    def test_actual_unbound_output_and_void_are_rejected(self):
        self.rejected_original("reject-unbound-output", "E_MAIL_UUID")
        self.rejected_original("reject-unbound-void", "E_MAIL_UUID")

    def test_actual_void_reference_in_non_mail_text_is_rejected(self):
        workflow = self.source("reject-void-consumer")
        self.assertEqual(workflow["WFWorkflowActions"][-1]["WFWorkflowActionIdentifier"], "is.workflow.actions.gettext")
        self.rejected(workflow, "E_VOID_REFERENCE")

    def test_actual_extension_input_is_outside_this_pure_profile(self):
        self.rejected_original("reject-global", "E_REFERENCE")

    def test_actual_current_date_global_is_rejected(self):
        self.rejected_original("reject-currentdate", "E_REFERENCE")

    def test_actual_literal_date_is_rejected(self):
        self.rejected_original("reject-date-literal", "E_MAIL_DATE")

    def test_actual_flag_text_token_and_unknown_literal_are_rejected(self):
        self.rejected_original("reject-flag-token", "E_INPUT_ATTACHMENT")
        self.rejected_original("reject-flag-literal", "E_MAIL_FLAG")

    def test_actual_mutable_variable_is_outside_this_pure_profile(self):
        self.rejected_original("reject-mutable", "E_REFERENCE")

    def test_original_compiler_refusals_preserve_diagnostics_and_no_artifact(self):
        rows = {row["name"]: row for row in self.receipt["steps"]}
        for name in ["reject-missing-descriptor", "reject-missing-required"]:
            self.assertNotIn(name, self.originals)
            self.assertEqual(rows[name]["exitCode"], 1)
            self.assertFalse((self.batch / "fixtures" / (name + "_unsigned.shortcut")).exists())
            streams = (self.batch / "originals" / (name + ".stdout.original")).read_bytes()
            streams += (self.batch / "originals" / (name + ".stderr.original")).read_bytes()
            self.assertRegex(streams.decode(errors="replace").lower(), r"argument|required|expected")
            self.assertNotIn(b"panic:", streams)

    def test_descriptor_each_string_and_unknown_key_are_guarded(self):
        for key in ["TeamIdentifier", "BundleIdentifier", "Name", "AppIntentIdentifier", "unobserved"]:
            with self.subTest(key=key):
                workflow = self.source()
                self.params(workflow, "ComposeMessageIntent")["AppIntentDescriptor"][key] = "mutated"
                self.rejected(workflow, "E_MAIL_DESCRIPTOR")

    def test_uuid_required_valid_and_unique_across_all_actions(self):
        workflow = self.source()
        del self.params(workflow, "ComposeMessageIntent")["UUID"]
        self.rejected(workflow, "E_MAIL_UUID")
        workflow = self.source()
        self.params(workflow, "ComposeMessageIntent")["UUID"] = "invalid"
        self.rejected(workflow, "E_UUID")
        workflow = self.source()
        self.params(workflow, "ComposeMessageIntent")["UUID"] = self.params(workflow, "SetMailMessageIsRead")["UUID"].upper()
        self.rejected(workflow, "E_DUPLICATE_UUID")

    def test_prior_order_and_exact_output_name_are_enforced(self):
        workflow = self.source()
        reference = self.params(workflow, "ArchiveMessageIntent")["entities"]["Value"]
        later = self.params(workflow, "ComposeMessageIntent")
        reference.update(OutputUUID=later["UUID"], OutputName=later["CustomOutputName"])
        self.rejected(workflow, "E_REFERENCE_ORDER")
        workflow = self.source()
        self.params(workflow, "ArchiveMessageIntent")["entities"]["Value"]["OutputName"] = "wrong"
        self.rejected(workflow, "E_REFERENCE_NAME")

    def test_void_uuid_in_deep_foreign_envelope_is_rejected(self):
        workflow = self.source()
        anchor = self.params(workflow, "SetMailMessageIsRead")
        workflow["WFWorkflowActions"].append({"WFWorkflowActionIdentifier": "org.example.synthetic",
            "WFWorkflowActionParameters": {"opaque": [{"nested": {"OutputUUID": anchor["UUID"]}}]}})
        self.rejected(workflow, "E_VOID_REFERENCE")

    def test_void_name_variable_and_missing_uuid_reference_are_rejected(self):
        for kind, key in [("Variable", "VariableName"), ("ActionOutput", "OutputName")]:
            with self.subTest(kind=kind):
                workflow = self.source()
                anchor = self.params(workflow, "SetMailMessageIsRead")
                workflow["WFWorkflowActions"].append({"WFWorkflowActionIdentifier": "org.example.synthetic",
                    "WFWorkflowActionParameters": {"value": {"Type": kind, key: anchor["CustomOutputName"]}}})
                self.rejected(workflow, "E_VOID_REFERENCE")

    def test_boolean_numbers_null_and_text_are_not_boolean_values(self):
        for value in [0, 1, None, "", "false"]:
            with self.subTest(value=value):
                workflow = self.source()
                self.params(workflow, "SetMailMessageIsRead")["read"] = value
                self.rejected(workflow, "E_INPUT_ATTACHMENT")

    def test_literal_array_and_dictionary_substitutes_are_rejected(self):
        for value in [[], ["synthetic"], {}, {"WFSerializationType": "WFArrayParameterState", "Value": []}]:
            with self.subTest(value=value):
                workflow = self.source()
                self.params(workflow, "ArchiveMessageIntent")["entities"] = value
                self.rejected(workflow, "E_INPUT_ATTACHMENT")

    def test_date_token_requires_one_exact_reference_and_no_literal_prefix(self):
        workflow = self.source("references")
        date = self.params(workflow, "SendDraftIntent")["sendLaterDate"]
        date["Value"]["string"] = "x\ufffc"
        date["Value"]["attachmentsByRange"] = {"{1, 1}": next(iter(date["Value"]["attachmentsByRange"].values()))}
        self.rejected(workflow, "E_MAIL_DATE")
        workflow = self.source("references")
        date = self.params(workflow, "SendDraftIntent")["sendLaterDate"]
        date["Value"]["attachmentsByRange"]["{0, 1}"]["Aggrandizements"] = []
        self.rejected(workflow, "E_REFERENCE")

    def test_unknown_mail_action_and_unqualified_show_fields_are_rejected(self):
        workflow = self.source()
        self.action(workflow, "ComposeMessageIntent")["WFWorkflowActionIdentifier"] = "com.apple.mail.UnobservedIntent"
        self.rejected(workflow, "E_MAIL_IDENTIFIER")
        workflow = self.source()
        self.params(workflow, "SendDraftIntent")["ShowWhenRun"] = False
        self.rejected(workflow, "E_MAIL_KEYS")

    def test_cycles_and_deep_collections_are_explicitly_bounded(self):
        workflow = self.source()
        workflow["cycle"] = workflow
        self.rejected(workflow, "E_VALUE_CYCLE")
        workflow = self.source()
        node = workflow
        for _ in range(100):
            node["deeper"] = {}
            node = node["deeper"]
        self.rejected(workflow, "E_VALUE_BOUND")

    def test_invalid_plist_size_and_input_shapes_fail_closed(self):
        for value in [b"not a plist", b""]:
            with self.assertRaisesRegex(wire.WireError, "^E_PLIST"):
                wire.verify_bytes(value)
        with self.assertRaisesRegex(wire.WireError, "^E_INPUT_SIZE"):
            wire.verify_bytes(b"x" * (16 * 1024 * 1024 + 1))
        self.rejected({"WFWorkflowActions": []}, "E_NO_MAIL_ACTION")

    def test_checker_does_not_mutate_original_trees_or_bytes(self):
        for name in ["all-fields", "optional", "references", "repeated-occurrences"]:
            workflow = self.source(name)
            before = copy.deepcopy(workflow)
            wire.verify(workflow)
            self.assertEqual(workflow, before)
            raw = (self.batch / "fixtures" / (name + "_unsigned.shortcut")).read_bytes()
            self.assertEqual(hashlib.sha256(raw).hexdigest(), self.digests[name])

    def test_cli_accepts_original_positive_bytes(self):
        path = self.batch / "fixtures/all-fields_unsigned.shortcut"
        result = subprocess.run([sys.executable, "-B", str(HERE / "verify_mail.py"), str(path)],
                                capture_output=True, timeout=10)
        self.assertEqual(result.returncode, 0, result.stderr)
        value = json.loads(result.stdout)
        self.assertIs(value["ok"], True)
        self.assertEqual(value["checkedActionCount"], 12)
        self.assertIs(value["nativeRuntimeCredit"], False)
        self.assertEqual(value["inputSHA256"], self.digests["all-fields"])

    def test_cli_rejects_original_void_consumer_bytes(self):
        path = self.batch / "fixtures/reject-void-consumer_unsigned.shortcut"
        result = subprocess.run([sys.executable, "-B", str(HERE / "verify_mail.py"), str(path)],
                                capture_output=True, timeout=10)
        self.assertEqual(result.returncode, 1)
        value = json.loads(result.stderr)
        self.assertIs(value["ok"], False)
        self.assertTrue(value["error"].startswith("E_VOID_REFERENCE"))
        self.assertIs(value["nativeRuntimeCredit"], False)
        self.assertEqual(result.stdout, b"")


if __name__ == "__main__":
    unittest.main(verbosity=2)
