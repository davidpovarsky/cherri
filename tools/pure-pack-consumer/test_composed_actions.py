#!/usr/bin/env python3
"""New complete Pack consumer composition checks, using retained actual outputs.

These methods never invoke the compiler, sign a shortcut or execute a provider.
Previously accepted expected-action functions are reused as pure test oracles;
their old test cohorts are not run. All actions and scalar types are compared.
"""
from __future__ import annotations
import argparse
import ast
from copy import deepcopy
import hashlib
import importlib.util
import json
from pathlib import Path
import plistlib
import re
import shutil
import sys
import tempfile
import unittest
import uuid

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
TOOLS = HERE.parent
PINNED_EXPECTATIONS = {'pure-pack-integration/test_integration.py': '9e600359ff5051b42b0f9505a3c8560dee2d6ee5d91b51bcf055ca7c9a78dfe0', 'pure-pack-trello/test_trello.py': '8128fe4b53b6b866a03329e944005233a5f77ca9a405df2c4575b61014b5092e', 'pure-pack-evernote/test_evernote.py': '6fc3aa3b9f7c436bbb314ff7290b9433f9369ffc216cf87491ef5de95e79940a', 'pure-pack-wordpress/test_wordpress.py': 'a748e3af7a9bca19aec93547e80de84c889fcdce34681056620ff05af732e35b'}
DEFAULT_HEADER = {'WFQuickActionSurfaces': [], 'WFWorkflowClientVersion': '5037.0.17', 'WFWorkflowHasOutputFallback': False, 'WFWorkflowHasShortcutInputVariables': False, 'WFWorkflowIcon': {'WFWorkflowIconGlyphNumber': 61440, 'WFWorkflowIconStartColor': 3031607807}, 'WFWorkflowImportQuestions': [], 'WFWorkflowInputContentItemClasses': ['WFAVAssetContentItem', 'WFAppContentItem', 'WFAppStoreAppContentItem', 'WFArticleContentItem', 'WFContactContentItem', 'WFDCMapsLinkContentItem', 'WFDateContentItem', 'WFDictionaryContentItem', 'WFEmailAddressContentItem', 'WFFolderContentItem', 'WFGenericFileContentItem', 'WFImageContentItem', 'WFLocationContentItem', 'WFNumberContentItem', 'WFPDFContentItem', 'WFPhoneNumberContentItem', 'WFRichTextContentItem', 'WFSafariWebPageContentItem', 'WFStringContentItem', 'WFURLContentItem', 'WFiTunesProductContentItem'], 'WFWorkflowMinimumClientVersion': 900, 'WFWorkflowMinimumClientVersionString': '900', 'WFWorkflowNoInputBehavior': {}, 'WFWorkflowOutputContentItemClasses': [], 'WFWorkflowTriggers': [], 'WFWorkflowTypes': ['Watch', 'WFWorkflowTypeShowInSearch']}
P = "is.workflow.actions."
PRIOR_OUTPUT = b"previous synthetic destination\n"


def sha(data):
    return hashlib.sha256(data).hexdigest()


def strict(value):
    if type(value) is dict:
        return ("dict", tuple((k, strict(v)) for k, v in sorted(value.items())))
    if type(value) is list:
        return ("list", tuple(strict(v) for v in value))
    return (type(value).__name__, value)


def expected_helper(relative, functions=("expected_actions",)):
    """Load exact prior independent oracle functions; run no prior tests."""
    path = TOOLS / relative
    data = path.read_bytes()
    if sha(data) != PINNED_EXPECTATIONS[relative]:
        raise AssertionError("Original independent expectation source changed: " + relative)
    tree = ast.parse(data)
    selected = [node for node in tree.body
                if isinstance(node, ast.FunctionDef) and node.name in functions]
    if {node.name for node in selected} != set(functions):
        raise AssertionError("Missing original expectation function")
    namespace = {"deepcopy": deepcopy, "PREFIX": P, "P": P,
                 "ID": P + "wordpress.post"}
    exec(compile(ast.Module(body=selected, type_ignores=[]), str(path), "exec"), namespace)
    return namespace["expected_actions"]


def renamed_original(relative, case, prefix, ids, functions=("expected_actions",)):
    fn = expected_helper(relative, functions)
    local_ids = {name[len(prefix):][0].lower() + name[len(prefix):][1:]: identity
                 for name, identity in ids.items() if name.startswith(prefix) and len(name) > len(prefix)}
    rows = fn(case, local_ids)
    def rename(node):
        if type(node) is dict:
            for key, value in node.items():
                if key in {"CustomOutputName", "OutputName"}:
                    node[key] = prefix + value[0].upper() + value[1:]
                else:
                    rename(value)
        elif type(node) is list:
            for value in node:
                rename(value)
    rename(rows)
    return rows


def complete_expected_actions(ids):
    def ref(name):
        return {"Type": "ActionOutput", "OutputUUID": ids[name], "OutputName": name}
    def attachment(name):
        return {"WFSerializationType": "WFTextTokenAttachment", "Value": ref(name)}
    def tokens(template):
        content, ranges, start = "", {}, 0
        for match in re.finditer(r"\{([A-Za-z_][A-Za-z_0-9]*)\}", template):
            content += template[start:match.start()]
            offset = len(content.encode("utf-16-le")) // 2
            ranges["{%d, 1}" % offset] = ref(match[1])
            content += "\ufffc"
            start = match.end()
        content += template[start:]
        return {"WFSerializationType": "WFTextTokenString",
                "Value": {"string": content, "attachmentsByRange": ranges}}
    def quantity(magnitude, unit):
        return {"WFSerializationType": "WFQuantityFieldValue",
                "Value": {"Magnitude": magnitude, "Unit": unit}}
    def action(identifier, name=None, **params):
        if not identifier.startswith("com.apple."):
            identifier = P + identifier
        if name is not None:
            params = {"UUID": ids[name], "CustomOutputName": name, **params}
        result = {"WFWorkflowActionIdentifier": identifier}
        if params:
            result["WFWorkflowActionParameters"] = params
        return result
    def text(name, value):
        return action("gettext", name, WFTextActionText=value)
    def descriptor(intent, app):
        return {"AppIntentIdentifier": intent, "BundleIdentifier": "com.apple." + app,
                "Name": "Mail" if app == "mail" else "Maps", "TeamIdentifier": "0000000000"}
    def native(intent, app, name, values):
        return action("com.apple." + app + "." + intent, name,
                      AppIntentDescriptor=descriptor(intent, app), **values)
    states = {
        "WFVariableParameterState": {"variable:ActionOutput": attachment("event")},
        "WFQuantityParameterState": {"variable:ActionOutput": quantity(ref("minutes"), "min")},
    }
    rows = expected_helper("pure-pack-integration/test_integration.py")(ids, states)
    rows += [
        text("packImage", "synthetic image reference"),
        action("setters.reminders", "packImages1", WFInput=attachment("reminderURL"),
               WFContentItemPropertyName="Images", Mode="Set",
               WFReminderContentItemImages=attachment("packImage")),
        action("setters.reminders", "packImages2", WFInput=attachment("packImages1"),
               WFContentItemPropertyName="Images", Mode="Set",
               WFReminderContentItemImages=attachment("fileOne")),
        action("setters.calendarevents", "packHours", WFInput=attachment("eventRepeated"),
               WFContentItemPropertyName="Duration", Mode="Set", ValueLabel=True,
               WFCalendarEventContentItemDuration=quantity("2.5", "hr")),
        action("setters.calendarevents", "packSeconds", WFInput=attachment("packHours"),
               WFContentItemPropertyName="Duration", Mode="Set", ValueLabel=True,
               WFCalendarEventContentItemDuration=quantity(ref("minutes"), "sec")),
    ]
    rows += [text(name, value) for name, value in [
        ("mailMessages", "synthetic message collection"),
        ("mailRecipients", "synthetic recipient collection"),
        ("mailAccount", "synthetic account reference"),
        ("mailAttachments", "synthetic attachments"),
        ("mailMailbox", "synthetic mailbox reference"),
    ]]
    rows += [action("date", "mailScheduled", WFDateActionMode="Specified Date",
                    WFDateActionDate="2026-12-06T09:30:00Z"), text("mailLabel", "שלום 🧪")]
    common_mail = {"to": attachment("mailRecipients"), "cc": attachment("mailRecipients"),
                   "bcc": attachment("mailRecipients"), "subject": "שלום 🧪", "body": "",
                   "account": attachment("mailAccount"), "attachments": attachment("mailAttachments")}
    mail_rows = [
        ("ArchiveMessageIntent", "mailOutputArchiveMessageIntent", {"entities": attachment("mailMessages")}),
        ("ComposeMessageIntent", "mailOutputComposeMessageIntent", common_mail),
        ("DeleteDraftIntent", "mailAnchorDeleteDraftIntent", {"entities": attachment("mailMessages")}),
        ("DeleteMessageIntent", "mailOutputDeleteMessageIntent", {"entities": attachment("mailMessages")}),
        ("ForwardMessageIntent", "mailOutputForwardMessageIntent", {"target": attachment("mailMessages"), **common_mail}),
        ("ReplyMessageIntent", "mailOutputReplyMessageIntent", {"target": attachment("mailMessages"), **common_mail, "isReplyAll": False}),
        ("SaveDraftIntent", "mailOutputSaveDraftIntent", {"target": attachment("mailMessages")}),
        ("SendDraftIntent", "mailAnchorSendDraftIntent", {"target": attachment("mailMessages"), "sendLaterDate": tokens("{mailScheduled}")}),
        ("SendMail", "mailAnchorSendMail", {**common_mail, "inReplyTo": attachment("mailMessages")}),
        ("SetMailMessageIsRead", "mailAnchorSetMailMessageIsRead", {"message": attachment("mailMessages"), "read": False}),
        ("UnsubscribeMessageIntent", "mailAnchorUnsubscribeMessageIntent", {"messages": attachment("mailMessages")}),
        ("UpdateMessageIntent", "mailOutputUpdateMessageIntent", {"target": attachment("mailMessages"), "isRead": False,
            "isFlagged": True, "isJunk": False, "flagColor": "red", "mailbox": attachment("mailMailbox")}),
    ]
    rows += [native(intent, "mail", name, values) for intent, name, values in mail_rows]
    rows += renamed_original("pure-pack-trello/test_trello.py", "full", "trello", ids)
    rows += renamed_original("pure-pack-evernote/test_evernote.py", "full", "ever", ids)
    rows += renamed_original("pure-pack-wordpress/test_wordpress.py", "full", "wp", ids,
                             ("literal_text", "dictionary", "expected_actions"))
    rows += [
        text("readingContent", "תוכן 🧪"),
        action("instapaper.get", "readingBookmarks", WFInstapaperFolder="ארכיון", WFBookmarkCount=1.5),
        action("instapaper.add", "readingAdded", WFInputURL="https://example.invalid/מאמר", WFInstapaperFolder="ארכיון"),
        action("tumblr.post", "readingQueued", WFInput=attachment("readingContent"), WFComposeInApp=False,
               WFBlogName="synthetic-blog", WFPostType="Text", WFPostState="Add to Queue",
               WFPostTitle="כותרת", WFPostSource="מקור", WFPostCaption="כיתוב", WFPostTags="one,two", WFPostDescription="תיאור"),
        action("tumblr.post", "readingNow", WFInput=attachment("readingContent"), WFComposeInApp=False, WFPostState="Post Now"),
        action("tumblr.post", "readingDraft", WFInput=attachment("readingContent"), WFPostState="Save as Draft"),
        action("tumblr.post", "readingPrivatePost", WFInput=attachment("readingContent"), WFPostState="Post Privately"),
        text("mapsPlaces", "synthetic Maps entity collection"),
        text("mapsLanguage", "עברית"), text("mapsTransportation", "walking"),
        native("StartNavigationIntent", "Maps", "mapsDynamicSession", {
            "origin": attachment("mapsPlaces"), "destinations": attachment("mapsPlaces"),
            "transportationType": attachment("mapsTransportation"), "preferences": attachment("mapsPlaces")}),
        native("UpdateNavigationIntent", "Maps", "mapsDynamicUpdated", {
            "navigation": attachment("mapsDynamicSession"), "waypoints": attachment("mapsPlaces")}),
        native("MapsShowPlacesInAppIntent", "Maps", "mapsShownDynamicAnchor", {
            "places": attachment("mapsPlaces"), "attributes": attachment("mapsPlaces"),
            "languageId": tokens("🧭 שלום {mapsLanguage}")}),
        text("mailFlag", "red"),
        native("UpdateMessageIntent", "mail", "mailDynamicFlag", {
            "target": attachment("mailMessages"), "isRead": False, "isFlagged": True, "isJunk": False,
            "flagColor": attachment("mailFlag"), "mailbox": attachment("mailMailbox")}),
        action("wordpress.post", "wpReferences", WFInput=attachment("wpContent"),
               WFAccount="synthetic-account", Blog="synthetic-blog",
               **{key: attachment("wpLabel") for key in ("Type", "Format", "Status", "Categories", "Tags", "Template")},
               Advanced=False, AllowComments=False, ThumbnailImage=attachment("wpImage"), ShowCustomFields=False,
               CustomFields={"WFSerializationType": "WFDictionaryFieldValue", "Value": {"WFDictionaryFieldValueItems": []}}),
        action("instapaper.get", "readingReferenceFolder", WFInstapaperFolder=attachment("readingContent"), WFBookmarkCount=2),
        action("instapaper.add", "readingReferenceAdd", WFInputURL="https://example.invalid/compose", WFInstapaperFolder=attachment("readingContent")),
        action("tumblr.post", "readingReferencePost", WFInput=attachment("readingContent"), WFComposeInApp=False,
               WFBlogName=attachment("readingContent"), WFPostType=attachment("readingContent"), WFPostState=attachment("readingContent")),
        native("StartNavigationIntent", "Maps", "mapsLiteralSession", {
            "origin": attachment("mapsPlaces"), "destinations": attachment("mapsPlaces"),
            "transportationType": {"identifier": "driving", "value": "driving"}, "preferences": attachment("mapsPlaces")}),
        action("evernote.new", "packCrossNote", WFInput=attachment("trelloCard"), WFEvernoteNoteTitle="Cross-component source"),
        native("ComposeMessageIntent", "mail", "packCrossMail", {
            "to": attachment("mailRecipients"), "subject": tokens("Board {trelloCard}"), "body": tokens("Post {wpPost}")}),
    ]
    return rows


class ComposedActionsTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.index = json.loads((cls.batch / "index.original.json").read_bytes())
        cls.cases = {row["name"]: row for row in cls.index["cases"]}
        cls.records = {}
        cls.raw = {}
        for name, row in cls.cases.items():
            receipt = cls.batch / row["receiptRelativePath"]
            data = receipt.read_bytes()
            if sha(data) != row["receiptSHA256"]:
                raise AssertionError("Original consumer receipt changed")
            cls.records[name] = json.loads(data)
            if row.get("artifactRelativePath"):
                data = (cls.batch / row["artifactRelativePath"]).read_bytes()
                if sha(data) != row["artifactSHA256"]:
                    raise AssertionError("Original unsigned artifact changed")
                cls.raw[name] = data
        cls.workflow = plistlib.loads(cls.raw["mixed"])
        cls.actions = cls.workflow["WFWorkflowActions"]
        cls.named = {a.get("WFWorkflowActionParameters", {}).get("CustomOutputName"): (i, a)
                     for i, a in enumerate(cls.actions)
                     if a.get("WFWorkflowActionParameters", {}).get("CustomOutputName")}
        cls.ids = {name: a["WFWorkflowActionParameters"]["UUID"] for name, (_, a) in cls.named.items()}
        cls.registry = cls.registry_module.Registry([cls.package / "components"], cls.package / "components.lock.json")

    def changed(self, name):
        workflow = deepcopy(self.workflow)
        return workflow, workflow["WFWorkflowActions"][self.named[name][0]]["WFWorkflowActionParameters"]

    def rejected(self, workflow, code):
        before = strict(workflow)
        with self.assertRaisesRegex(self.registry.shared.WireError, code):
            self.verifier.verify(workflow, self.registry)
        self.assertEqual(strict(workflow), before)

    def test_complete_101_action_graph_scalar_types_and_original_header(self):
        expected = deepcopy(DEFAULT_HEADER)
        expected["WFWorkflowActions"] = complete_expected_actions(self.ids)
        self.assertEqual(len(expected["WFWorkflowActions"]), 101)
        self.assertEqual(len(self.actions), 101)
        self.assertEqual(strict(self.workflow), strict(expected))
        self.assertEqual(len({str(uuid.UUID(identity)) for identity in self.ids.values()}), 99)

    def test_actual_consumer_calls_and_publication_custody(self):
        self.assertEqual(len(self.cases), 7)
        self.assertEqual(self.index["compilerCalls"], 8)
        self.assertEqual(self.index["selectedCompilerCalls"], 7)
        self.assertEqual(self.index["excludedCompilerCalls"], 1)
        self.assertEqual(set(self.raw), set(self.cases))
        for name, row in self.cases.items():
            with self.subTest(name=name):
                record = self.records[name]
                self.assertEqual(record["compilerCalls"], 1)
                self.assertEqual(record["signingCalls"], 0)
                self.assertFalse(record["nativeRuntimeCredit"])
                self.assertEqual(row["consumerExitCode"], 0 if name == "mixed" else 1)
                self.assertIs(record["publicationCommitted"], name == "mixed")
                self.assertEqual(record["unsignedArtifact"]["sha256"], sha(self.raw[name]))
                self.assertEqual(record["producer"]["binary"]["sha256"], self.index["producerBinarySHA256"])
                self.assertEqual(record["consumerSource"]["sha256"], "85693e302768b6e597f3ff81b861867ade7928ad0339d2b2ee89b754fee5d7b0")

    def test_original_process_groups_exited_without_timeout_or_cancel(self):
        for name, record in self.records.items():
            with self.subTest(name=name):
                process = record["process"]
                self.assertEqual(process["status"], "COMPLETED")
                self.assertEqual(process["exitCode"], 0)
                self.assertFalse(process["timedOut"] or process["cancelled"])
                self.assertTrue(process["cleanup"]["groupGone"])

    def test_actual_negative_cases_preserve_previous_destination_bytes(self):
        for name, row in self.cases.items():
            if name == "mixed":
                continue
            with self.subTest(name=name):
                self.assertEqual((self.batch / row["outputRelativePath"]).read_bytes(), PRIOR_OUTPUT)
                self.assertEqual(row["beforeOutputSHA256"], sha(PRIOR_OUTPUT))
                self.assertEqual(row["afterOutputSHA256"], sha(PRIOR_OUTPUT))
                self.assertFalse(self.records[name]["publicationCommitted"])

    def test_positive_publication_is_original_byte_exact_with_all_inputs_unchanged(self):
        record, row = self.records["mixed"], self.cases["mixed"]
        self.assertEqual(record["status"], "PUBLISHED_UNSIGNED_VALIDATED_SNAPSHOT")
        self.assertTrue(record["inputsUnchanged"])
        self.assertEqual((self.batch / row["outputRelativePath"]).read_bytes(), self.raw["mixed"])
        self.assertTrue(self.index["frozenInputsUnchanged"])
        self.assertFalse(self.index["nativeRuntimeCredit"])

    def test_all_17_setter_profiles_and_29_extension_identities_are_consumed(self):
        result = self.verifier.verify_bytes(self.raw["mixed"], self.registry)
        self.assertEqual(result["status"], "PASS_BOUNDED_COMPOSED_ACTION_WIRE")
        self.assertEqual((result["totalActionCount"], result["checkedSetterCount"],
                          result["availableProfileCount"], result["availableSetterCallables"]), (101, 22, 17, 18))
        self.assertEqual(len(result["profileCounts"]), 17)
        self.assertEqual(result["availableExtensionActionProfiles"], 29)
        self.assertEqual(result["checkedExtensionActionCount"], 47)
        self.assertEqual(set(result["extensionResults"]), {
            "trello", "evernote", "wordpress", "reading-publishing", "apple-mail", "apple-maps"})
        native_ids = {self.actions[i]["WFWorkflowActionIdentifier"] for i in result["checkedExtensionActionIndices"]}
        self.assertEqual(len(native_ids), 29)
        self.assertEqual(result["uniqueProducerUUIDs"], 99)

    def test_both_duration_apis_preserve_original_min_and_add_qualified_units(self):
        result = self.verifier.verify(self.workflow, self.registry)
        self.assertEqual(result["quantityForms"], {
            "action-output-magnitude": 2, "literal-integer-text": 1, "literal-decimal-text": 1})
        profile = next(p for p in self.registry.catalogue() if p["property"] == "Duration")
        self.assertEqual(profile["callableAliases"], ["pureSetEventDuration", "pureSetEventDurationQuantity"])
        self.assertEqual(profile["valueComponents"], ["duration", "duration-units"])
        for name in ["duration_setter.cherri", "duration_units.cherri"]:
            self.assertTrue((self.package / "modules" / name).is_file())

    def test_original_nothing_omission_requires_explicit_composition_option(self):
        self.assertEqual(self.actions[25], {"WFWorkflowActionIdentifier": P + "nothing"})
        before = strict(self.workflow)
        for name in ["apple-mail", "apple-maps"]:
            with self.subTest(component=name):
                guard = self.registry.components[name]["guard"]
                with self.assertRaisesRegex(guard.WireError, "E_ACTION at action index 25"):
                    guard.verify(self.workflow)
                result = guard.verify(self.workflow, allow_parameterless_unrelated=True)
                self.assertEqual(result["totalActionCount"], 101)
        self.assertEqual(strict(self.workflow), before)

    def test_actual_owned_native_actions_without_parameter_maps_stay_refused(self):
        for name in ["maps-missing-parameters", "mail-missing-parameters"]:
            with self.subTest(name=name):
                workflow = plistlib.loads(self.raw[name])
                self.assertNotIn("WFWorkflowActionParameters", workflow["WFWorkflowActions"][0])
                self.assertIn("E_ACTION", self.records[name]["error"]["message"])
                self.rejected(workflow, "E_ACTION")

    def test_present_malformed_unrelated_parameter_maps_are_not_omissions(self):
        for value in [None, [], False, 0, ""]:
            with self.subTest(value=value):
                workflow = deepcopy(self.workflow)
                workflow["WFWorkflowActions"][25]["WFWorkflowActionParameters"] = value
                self.rejected(workflow, "E_ACTION")

    def test_unknown_maps_and_mail_identifiers_cannot_escape_family_dispatch(self):
        for identifier, code in [("com.apple.Maps.StartNavigationIntent.invalid-control", "E_MAPS_IDENTIFIER"),
                                 ("com.apple.mail.ArchiveMessageIntent.invalid-control", "E_MAIL_IDENTIFIER")]:
            with self.subTest(identifier=identifier):
                workflow = deepcopy(DEFAULT_HEADER)
                workflow["WFWorkflowActions"] = [{"WFWorkflowActionIdentifier": identifier}]
                self.rejected(workflow, code)

    def test_actual_void_references_into_foreign_family_stay_refused(self):
        for name in ["maps-void-cross-family", "mail-void-cross-family"]:
            with self.subTest(name=name):
                workflow = plistlib.loads(self.raw[name])
                self.assertIn(P + "trello.add.board",
                              [a["WFWorkflowActionIdentifier"] for a in workflow["WFWorkflowActions"]])
                self.assertIn("E_VOID_REFERENCE", self.records[name]["error"]["message"])
                self.rejected(workflow, "E_VOID_REFERENCE")

    def test_maps_and_mail_exact_descriptors_remain_mandatory(self):
        for name, code in [("mapsDynamicSession", "E_MAPS_DESCRIPTOR"),
                           ("mailOutputArchiveMessageIntent", "E_MAIL_DESCRIPTOR")]:
            for key in ["AppIntentIdentifier", "BundleIdentifier", "Name", "TeamIdentifier"]:
                with self.subTest(name=name, key=key):
                    workflow, params = self.changed(name)
                    params["AppIntentDescriptor"][key] = "invalid-control"
                    self.rejected(workflow, code)

    def test_required_native_fields_remain_mandatory_inside_composition(self):
        for name, key, code in [("mapsDynamicSession", "origin", "E_MAPS_REQUIRED"),
                                ("mailOutputArchiveMessageIntent", "entities", "E_MAIL_REQUIRED")]:
            with self.subTest(name=name):
                workflow, params = self.changed(name)
                del params[key]
                self.rejected(workflow, code)

    def test_cross_family_future_reference_and_name_mismatch_fail(self):
        for change, code in [("future", "E_REFERENCE_ORDER"), ("name", "E_REFERENCE_NAME")]:
            workflow, params = self.changed("mailOutputArchiveMessageIntent")
            if change == "future":
                params["entities"]["Value"].update(OutputUUID=self.ids["trelloCard"], OutputName="trelloCard")
            else:
                params["entities"]["Value"]["OutputName"] = "incorrect-name"
            self.rejected(workflow, code)

    def test_duplicate_uuid_across_unrelated_and_extension_actions_fails(self):
        workflow, params = self.changed("wpPost")
        params["UUID"] = self.ids["event"].lower()
        self.rejected(workflow, "E_DUPLICATE_UUID")

    def test_images_actual_shortcut_input_and_nil_remain_unpublished(self):
        for name in ["images-shortcut-input", "images-nil"]:
            with self.subTest(name=name):
                workflow = plistlib.loads(self.raw[name])
                self.assertFalse(self.records[name]["publicationCommitted"])
                expected = "E_REFERENCE" if name.endswith("shortcut-input") else "E_SETTER_KEYS"
                self.assertIn(expected, self.records[name]["error"]["message"])
                with self.assertRaises(self.registry.shared.WireError):
                    self.verifier.verify(workflow, self.registry)

    def test_duration_union_does_not_accept_unsupported_unit_or_bad_magnitude(self):
        for key, value, code in [("Unit", "fortnight-control", "E_DURATION_UNIT"),
                                  ("Magnitude", "1e3", "E_DURATION_MAGNITUDE")]:
            workflow, params = self.changed("packHours")
            params["WFCalendarEventContentItemDuration"]["Value"][key] = value
            self.rejected(workflow, code)

    def test_original_guard_results_keep_original_action_indices_and_graph(self):
        before = strict(self.workflow)
        result = self.verifier.verify(self.workflow, self.registry)
        all_indices = result["checkedActionIndices"] + result["checkedExtensionActionIndices"]
        self.assertEqual(len(all_indices), len(set(all_indices)))
        for name in ["apple-mail", "apple-maps"]:
            item = result["extensionResults"][name]
            original = item["originalGuardResult"]
            self.assertEqual(item["checkedActionIndices"], original["checkedActionIndices"])
            self.assertEqual(original["totalActionCount"], 101)
            self.assertFalse(original["nativeRuntimeCredit"] or original["entityTypeValidityVerified"])
            for edge in original["referenceEdges"]:
                self.assertLess(edge["producerIndex"], edge["consumerIndex"])
                producer = self.actions[edge["producerIndex"]]["WFWorkflowActionParameters"]
                self.assertEqual((edge["outputUUID"], edge["outputName"]),
                                 (producer["UUID"], producer["CustomOutputName"]))
        self.assertEqual(strict(self.workflow), before)

    def test_all_38_modules_and_maps_observation_dependencies_are_in_package(self):
        result = self.assembler.verify_package(self.package)
        self.assertEqual(result["fileCount"], 105)
        self.assertEqual(result["counts"], {"baseModules": 20, "modules": 38,
            "setterCallables": 18, "setterProfiles": 17, "supplementaryModules": 18,
            "workflowActionProfiles": 29, "workflowComponents": 6})
        maps = next(c for c in self.registry.lock["components"] if c["id"] == "apple-maps")
        self.assertEqual(len(maps["supportingFiles"]), 3)
        for pin in maps["supportingFiles"]:
            data = (self.package / "components" / pin["path"]).read_bytes()
            self.assertEqual((len(data), sha(data)), (pin["bytes"], pin["sha256"]))

    def test_maps_transitive_observation_tampering_fails_before_guard_execution(self):
        with tempfile.TemporaryDirectory(prefix="pure-composition-contract-") as td:
            root = Path(td) / "package"
            shutil.copytree(self.package, root)
            path = root / "components/pure-pack-apple-maps/native-observations/carriers.original.json"
            path.write_bytes(path.read_bytes() + b"\n")
            with self.assertRaisesRegex(self.registry_module.RegistryError, "E_COMPONENT_DIGEST"):
                self.registry_module.Registry([root / "components"], root / "components.lock.json")


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--batch", type=Path, required=True)
    parser.add_argument("--package", type=Path, required=True)
    args = parser.parse_args(argv)
    package = args.package.resolve(strict=True)
    sys.path.insert(0, str(package))
    import registry
    import verify_workflow
    import assemble_pack
    ComposedActionsTests.batch = args.batch.resolve(strict=True)
    ComposedActionsTests.package = package
    ComposedActionsTests.registry_module = registry
    ComposedActionsTests.verifier = verify_workflow
    ComposedActionsTests.assembler = assemble_pack
    suite = unittest.defaultTestLoader.loadTestsFromTestCase(ComposedActionsTests)
    result = unittest.TextTestRunner(verbosity=2).run(suite)
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    raise SystemExit(main())
