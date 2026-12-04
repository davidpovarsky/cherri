"""Causal composition controls against one new original-Pure mixed package batch.

The complete graph oracle below is authored from the fixture and existing native
envelopes. It does not read the production dispatch registry to decide expected
parameter keys, values, action order or reference destinations.
"""
from copy import deepcopy
import argparse
import hashlib
import json
from pathlib import Path
import plistlib
import shutil
import sys
import tarfile
import tempfile
import unittest
from unittest.mock import patch
import uuid

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
from registry import Registry, RegistryError
from verify_workflow import verify, verify_bytes
from assemble_pack import verify_package, package_files, archive_package, assemble

NAMES = ["event", "reminder", "label", "minutes", "enabled", "fileOne", "status",
         "eventTitle", "reminderTitle", "eventNotes", "reminderNotes", "eventAllDay",
         "reminderCompleted", "reminderFlagged", "eventEndDate", "reminderDueDate",
         "eventDuration", "eventLocation", "eventAttachments", "eventStatus",
         "reminderPriorityResult", "eventURL", "reminderURL", "eventRepeated", "literalDuration"]


def strict(value):
    return json.dumps(value, ensure_ascii=True, sort_keys=True, allow_nan=False)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def expected_actions(identities, states):
    def reference(name):
        value = deepcopy(states["WFVariableParameterState"]["variable:ActionOutput"])
        value["Value"].update(OutputUUID=identities[name], OutputName=name)
        return value

    def text(template):
        parts = template.split("{label}")
        content, attachments = parts[0], {}
        for part in parts[1:]:
            offset = len(content.encode("utf-16-le")) // 2
            attachments["{" + str(offset) + ", 1}"] = reference("label")["Value"]
            content += "\ufffc" + part
        return {"WFSerializationType": "WFTextTokenString",
                "Value": {"string": content, "attachmentsByRange": attachments}}

    def quantity(dynamic):
        value = deepcopy(states["WFQuantityParameterState"]["variable:ActionOutput"])
        value["Value"]["Magnitude"] = reference("minutes")["Value"] if dynamic else "15"
        value["Value"]["Unit"] = "min"
        return value

    actions = []

    def add(name, identifier, params):
        actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions." + identifier,
                        "WFWorkflowActionParameters": {"UUID": identities[name],
                                                       "CustomOutputName": name, **params}})

    for name, value in [("event", "public synthetic event"),
                        ("reminder", "public synthetic reminder"), ("label", "שלום 🌸")]:
        add(name, "gettext", {"WFTextActionText": value})
    add("minutes", "number", {"WFNumberActionNumber": 15})
    add("enabled", "number", {"WFNumberActionNumber": "1"})
    add("fileOne", "file.select", {"SelectMultiple": False})
    add("status", "properties.calendarevents", {"WFInput": reference("event"),
                                               "WFContentItemPropertyName": "My Status"})
    rows = [
        ("eventTitle", "event", "calendarevents", "Title", "WFCalendarEventContentItemTitle", text("🌸 {label}")),
        ("reminderTitle", "reminder", "reminders", "Title", "WFReminderContentItemTitle", "Reminder title"),
        ("eventNotes", "eventTitle", "calendarevents", "Notes", "WFCalendarEventContentItemNotes", "first\nsecond"),
        ("reminderNotes", "reminderTitle", "reminders", "Notes", "WFReminderContentItemNotes", text("{label}")),
        ("eventAllDay", "eventNotes", "calendarevents", "Is All Day", "WFCalendarEventContentItemIsAllDay", reference("enabled")),
        ("reminderCompleted", "reminderNotes", "reminders", "Is Completed", "WFReminderContentItemIsCompleted", True),
        ("reminderFlagged", "reminderCompleted", "reminders", "Is Flagged", "WFReminderContentItemIsFlagged", False),
        ("eventEndDate", "eventAllDay", "calendarevents", "End Date", "WFCalendarEventContentItemEndDate", "2026-12-04T18:45:00+02:00"),
        ("reminderDueDate", "reminderFlagged", "reminders", "Due Date", "WFReminderContentItemDueDate", "2026-12-05T10:00:00Z"),
        ("eventDuration", "eventEndDate", "calendarevents", "Duration", "WFCalendarEventContentItemDuration", quantity(True)),
        ("eventLocation", "eventDuration", "calendarevents", "Location", "WFCalendarEventContentItemLocation", text("🌸 מקום: {label} | {label}")),
        ("eventAttachments", "eventLocation", "calendarevents", "Attachments", "WFCalendarEventContentItemAttachments", reference("fileOne")),
        ("eventStatus", "eventAttachments", "calendarevents", "My Status", "WFCalendarEventContentItemMyStatus", reference("status")),
        ("reminderPriorityResult", "reminderDueDate", "reminders", "Priority", "WFReminderContentItemPriority", "High"),
        ("eventURL", "eventStatus", "calendarevents", "URL", "WFCalendarEventContentItemURL", text("https://example.invalid/{label}")),
        ("reminderURL", "reminderPriorityResult", "reminders", "URL", "WFReminderContentItemURL", "https://example.invalid/reminder"),
        ("eventRepeated", "eventURL", "calendarevents", "Title", "WFCalendarEventContentItemTitle", "Repeated title"),
        ("literalDuration", "eventRepeated", "calendarevents", "Duration", "WFCalendarEventContentItemDuration", quantity(False)),
    ]
    for name, source, category, property_name, key, value in rows:
        params = {"WFInput": reference(source), "WFContentItemPropertyName": property_name,
                  "Mode": "Set", key: value}
        if category == "calendarevents":
            params["ValueLabel"] = True
        add(name, "setters." + category, params)
    actions.append({"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"})
    return actions


class IntegrationTests(unittest.TestCase):
    originals = registry = workflow = raw = states = None

    def changed(self, name):
        value = deepcopy(self.workflow)
        return value, value["WFWorkflowActions"][NAMES.index(name)]["WFWorkflowActionParameters"]

    def rejected(self, value, code):
        before = strict(value)
        with self.assertRaisesRegex(self.registry.shared.WireError, code):
            verify(value, self.registry)
        self.assertEqual(before, strict(value))

    def test_complete_original_graph_and_header(self):
        actions = self.workflow["WFWorkflowActions"]
        self.assertEqual([a.get("WFWorkflowActionParameters", {}).get("CustomOutputName") for a in actions], NAMES + [None])
        identities = {name: actions[i]["WFWorkflowActionParameters"]["UUID"] for i, name in enumerate(NAMES)}
        self.assertEqual(len({str(uuid.UUID(value)) for value in identities.values()}), 25)
        baseline = plistlib.loads((self.originals / "stage/original-baseline_unsigned.shortcut").read_bytes())
        expected = {key: deepcopy(value) for key, value in baseline.items() if key != "WFWorkflowActions"}
        expected["WFWorkflowActions"] = expected_actions(identities, self.states)
        self.assertEqual(strict(self.workflow), strict(expected))

    def test_all_profiles_share_unfiltered_indices(self):
        before = strict(self.workflow)
        result = verify_bytes(self.raw, self.registry)
        self.assertEqual((result["totalActionCount"], result["checkedSetterCount"], result["uniqueProducerUUIDs"]), (26, 18, 25))
        self.assertEqual(result["checkedActionIndices"], list(range(7, 25)))
        self.assertEqual(len(result["profileCounts"]), 16)
        self.assertEqual(result["checkedStatusGetterIndices"], [6])
        self.assertEqual(result["quantityForms"], {"action-output-magnitude": 1, "literal-integer-text": 1})
        self.assertEqual(result["inputSHA256"], sha(self.raw))
        self.assertFalse(result["nativeRuntimeCredit"] or result["otherActionParametersVerified"])
        self.assertEqual(strict(self.workflow), before)

    def test_original_standalone_guards_reject_the_same_mixed_document(self):
        for name in ["title", "priority"]:
            with self.subTest(component=name):
                guard = self.registry.components[name]["guard"]
                # These frozen guards reject the original omitted Nothing map
                # before property dispatch; do not attribute this exception to
                # property mixing alone or synthesize a different workflow.
                with self.assertRaisesRegex(guard.WireError, "E_ACTION at action index 25"):
                    guard.verify(self.workflow)

    def test_cross_profile_forward_reference(self):
        value, params = self.changed("eventNotes")
        producer = value["WFWorkflowActions"][NAMES.index("eventLocation")]["WFWorkflowActionParameters"]
        params["WFInput"]["Value"].update(OutputUUID=producer["UUID"], OutputName="eventLocation")
        self.rejected(value, "E_REFERENCE_ORDER at action index 9")

    def test_duplicate_uuid_in_an_unrelated_action(self):
        value = deepcopy(self.workflow)
        value["WFWorkflowActions"][5]["WFWorkflowActionParameters"]["UUID"] = value["WFWorkflowActions"][0]["WFWorkflowActionParameters"]["UUID"].lower()
        self.rejected(value, "E_DUPLICATE_UUID at action index 5")

    def test_repeated_output_names_keep_distinct_uuid_identity(self):
        value = deepcopy(self.workflow)
        identities = {value["WFWorkflowActions"][i]["WFWorkflowActionParameters"]["UUID"] for i in [0, 1]}

        def rename(node):
            if isinstance(node, dict):
                if node.get("UUID") in identities:
                    node["CustomOutputName"] = "sharedName"
                if node.get("OutputUUID") in identities:
                    node["OutputName"] = "sharedName"
                for child in node.values():
                    rename(child)
            elif isinstance(node, list):
                for child in node:
                    rename(child)

        rename(value)
        self.assertEqual(verify(value, self.registry)["uniqueProducerUUIDs"], 25)

    def test_unknown_and_nonstring_property_fail_closed(self):
        for property_name in ["Start Date", {}, [], 1]:
            with self.subTest(property=property_name):
                value, params = self.changed("eventTitle")
                params["WFContentItemPropertyName"] = property_name
                self.rejected(value, "E_SETTER_PROFILE")

    def test_fixed_mode_value_label_and_extra_keys(self):
        for key, changed, code in [("Mode", "Add", "E_SETTER_DISPATCH"),
                                    ("ValueLabel", 1, "E_VALUE_LABEL"), ("Unexpected", True, "E_SETTER_KEYS")]:
            with self.subTest(key=key):
                value, params = self.changed("eventNotes")
                params[key] = changed
                self.rejected(value, code)
        value, params = self.changed("reminderTitle")
        params["ValueLabel"] = True
        self.rejected(value, "E_SETTER_KEYS")

    def test_property_value_key_mismatch_and_missing_value(self):
        value, params = self.changed("eventEndDate")
        params["WFCalendarEventContentItemStartDate"] = params.pop("WFCalendarEventContentItemEndDate")
        self.rejected(value, "E_SETTER_KEYS")
        value, params = self.changed("reminderPriorityResult")
        del params["WFReminderContentItemPriority"]
        self.rejected(value, "E_SETTER_KEYS")

    def test_boolean_scalar_is_not_a_number(self):
        for changed in [1, "true", None]:
            value, params = self.changed("reminderCompleted")
            params["WFReminderContentItemIsCompleted"] = changed
            self.rejected(value, "E_BOOLEAN_VALUE")

    def test_quantity_unit_and_nested_reference_contract(self):
        value, params = self.changed("eventDuration")
        params["WFCalendarEventContentItemDuration"]["Value"]["Unit"] = "hours"
        self.rejected(value, "E_DURATION_UNIT")
        value, params = self.changed("eventDuration")
        body = params["WFCalendarEventContentItemDuration"]["Value"]
        body["Magnitude"] = {"WFSerializationType": "WFTextTokenAttachment", "Value": body["Magnitude"]}
        self.rejected(value, "E_REFERENCE")

    def test_utf16_offsets_and_missing_replacement(self):
        value, params = self.changed("eventTitle")
        body = params["WFCalendarEventContentItemTitle"]["Value"]
        attachment = body["attachmentsByRange"].pop("{3, 1}")
        body["attachmentsByRange"]["{2, 1}"] = attachment
        self.rejected(value, "E_TITLE_RANGE")
        value, params = self.changed("eventLocation")
        body = params["WFCalendarEventContentItemLocation"]["Value"]
        del body["attachmentsByRange"][next(iter(body["attachmentsByRange"]))]
        self.rejected(value, "E_TITLE_RANGE")

    def test_status_checks_actual_getter_and_its_input(self):
        value = deepcopy(self.workflow)
        value["WFWorkflowActions"][6]["WFWorkflowActionIdentifier"] = "is.workflow.actions.gettext"
        self.rejected(value, "E_STATUS_PRODUCER")
        value, params = self.changed("status")
        params["WFContentItemPropertyName"] = "Title"
        self.rejected(value, "E_STATUS_PROPERTY")
        value, params = self.changed("status")
        params["WFInput"]["Value"].update(OutputName="eventStatus", OutputUUID=value["WFWorkflowActions"][19]["WFWorkflowActionParameters"]["UUID"])
        self.rejected(value, "E_REFERENCE_ORDER at action index 6")

    def test_actual_dynamic_priority_artifact_is_rejected(self):
        raw = (self.originals / "stage/dynamic-priority_unsigned.shortcut").read_bytes()
        self.rejected(plistlib.loads(raw), "E_PRIORITY_VALUE")

    def test_input_names_and_attachment_shapes(self):
        value, params = self.changed("eventAttachments")
        params["WFCalendarEventContentItemAttachments"] = "not a file output"
        self.rejected(value, "E_INPUT_ATTACHMENT")
        value, params = self.changed("eventNotes")
        params["WFInput"]["Value"]["OutputName"] = "wrong name"
        self.rejected(value, "E_REFERENCE_NAME")

    def test_zero_setters_is_reported_without_claiming_coverage(self):
        raw = (self.originals / "stage/original-baseline_unsigned.shortcut").read_bytes()
        result = verify_bytes(raw, self.registry)
        self.assertEqual((result["status"], result["checkedSetterCount"], result["totalActionCount"]), ("NO_OPT_IN_SETTERS", 0, 2))
        self.assertFalse(result["otherActionParametersVerified"])
        for malformed in [None, []]:
            value = deepcopy(self.workflow)
            value["WFWorkflowActions"][-1]["WFWorkflowActionParameters"] = malformed
            self.rejected(value, "E_ACTION at action index 25")
        value = deepcopy(self.workflow)
        del value["WFWorkflowActions"][7]["WFWorkflowActionParameters"]
        self.rejected(value, "E_ACTION at action index 7")

    def test_pinned_component_tampering_and_symlink(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary) / "components"
            shutil.copytree(self.originals / "package/components", root)
            path = root / "pure-pack-setters/verify_title_setters.py"
            original = path.read_bytes()
            path.write_bytes(original + b"\nraise AssertionError('must not execute')\n")
            with self.assertRaisesRegex(RegistryError, "E_COMPONENT_DIGEST"):
                Registry([root])
            path.write_bytes(original)
            alias = Path(temporary) / "alias"
            alias.symlink_to(root, target_is_directory=True)
            with self.assertRaisesRegex(RegistryError, "E_COMPONENT_SYMLINK"):
                Registry([alias])

    def test_assembled_inventory_and_generated_profile_metadata(self):
        result = verify_package(self.originals / "package")
        self.assertEqual(result["counts"], {"baseModules": 20, "supplementaryModules": 10,
                                          "modules": 30, "setterProfiles": 16})
        manifest = json.loads((self.originals / "package/package.json").read_text())
        self.assertEqual(len(manifest["profiles"]), 16)
        self.assertEqual({p["callable"] for p in manifest["profiles"]}, {
            "pureSetEventTitle", "pureSetReminderTitle", "pureSetEventNotes", "pureSetReminderNotes",
            "pureSetEventAllDay", "pureSetReminderCompleted", "pureSetReminderFlagged",
            "pureSetEventEndDate", "pureSetReminderDueDate", "pureSetEventDuration",
            "pureSetEventLocation", "pureSetEventAttachments", "pureSetEventStatus",
            "pureSetReminderPriority", "pureSetEventURL", "pureSetReminderURL"})
        index = (self.originals / "package/apple-actions-pack-index.cherri").read_text()
        self.assertEqual(sum(line.startswith("#include 'modules/") for line in index.splitlines()), 30)
        self.assertEqual([line for line in index.splitlines() if line.startswith("#include 'actions/")],
                         ["#include 'actions/" + name + "'" for name in
                          ["a11y", "dropbox", "intelligence", "storage", "translation"]])

    def test_archive_reproducibility_and_safe_members(self):
        first, second = self.originals / "package.tar.gz", self.originals / "package-repeat.tar.gz"
        self.assertEqual(first.read_bytes(), second.read_bytes())
        self.assertEqual(verify_package(self.originals / "package"), verify_package(self.originals / "package-repeat"))
        with tarfile.open(first) as archive:
            names = []
            for member in archive.getmembers():
                names.append(member.name)
                self.assertTrue(member.isfile())
                self.assertEqual((member.uid, member.gid, member.mtime, member.mode), (0, 0, 0, 0o644))
                self.assertNotIn("..", Path(member.name).parts)
                relative = Path(member.name).relative_to("cherri-apple-actions-pack")
                self.assertEqual(archive.extractfile(member).read(), (self.originals / "package" / relative).read_bytes())
            self.assertEqual(names, sorted(set(names)))

    def test_package_incomplete_extra_and_missing_files(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary) / "package"
            shutil.copytree(self.originals / "package", root)
            marker = root / ".incomplete"
            marker.write_text("interrupted")
            with self.assertRaisesRegex(RegistryError, "E_PACKAGE_INCOMPLETE"):
                verify_package(root)
            marker.unlink()
            extra = root / "unexpected.cherri"
            extra.write_text("nothing()\n")
            with self.assertRaisesRegex(RegistryError, "E_PACKAGE_CONTENTS"):
                verify_package(root)
            extra.unlink()
            (root / "modules/title_setters.cherri").unlink()
            with self.assertRaisesRegex(RegistryError, "E_PACKAGE_CONTENTS"):
                verify_package(root)

    def test_archive_uses_the_exact_verified_snapshot(self):
        root = self.originals / "package"
        first = package_files(root)
        second = {**first, "modules/title_setters.cherri": b"changed after validation"}
        with tempfile.TemporaryDirectory() as temporary:
            output = Path(temporary) / "snapshot.tar.gz"
            with patch("assemble_pack.package_files", side_effect=[first, second]) as read:
                archive_package(root, output)
                self.assertEqual(read.call_count, 1)
            with tarfile.open(output) as archive:
                name = "cherri-apple-actions-pack/modules/title_setters.cherri"
                self.assertEqual(archive.extractfile(name).read(), first["modules/title_setters.cherri"])

    def test_archive_cannot_add_itself_to_the_package(self):
        root = self.originals / "package"
        with self.assertRaisesRegex(RegistryError, "E_ARCHIVE_INSIDE_PACKAGE"):
            archive_package(root, root / "unsafe.tar.gz")
        self.assertFalse((root / "unsafe.tar.gz").exists())
        with tempfile.TemporaryDirectory() as temporary:
            destination = Path(temporary) / "new-package"
            with self.assertRaisesRegex(RegistryError, "E_ARCHIVE_INSIDE_PACKAGE"):
                assemble(Path(temporary) / "not-read", destination, archive=destination / "unsafe.tar.gz")
            self.assertFalse(destination.exists())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--originals", required=True, type=Path)
    args = parser.parse_args()
    IntegrationTests.originals = args.originals
    IntegrationTests.registry = Registry([args.originals / "package/components"])
    IntegrationTests.raw = (args.originals / "stage/mixed_unsigned.shortcut").read_bytes()
    IntegrationTests.workflow = plistlib.loads(IntegrationTests.raw)
    IntegrationTests.states = json.loads((HERE.parents[1] / "docs/apple-runtime/macos-27/encoding-table.json").read_text())["stateClasses"]
    suite = unittest.defaultTestLoader.loadTestsFromTestCase(IntegrationTests)
    ids = [test.id().rsplit(".", 1)[-1] for test in suite]
    result = unittest.TextTestRunner(verbosity=2).run(suite)
    print(json.dumps({"status": "PASS" if result.wasSuccessful() else "FAIL", "tests": result.testsRun,
                      "failures": len(result.failures), "errors": len(result.errors), "skips": len(result.skipped),
                      "testIDs": ids, "inputMode": "ORIGINAL_PURE_COMPOSED_PACKAGE_ARTIFACT",
                      "inputSHA256": sha(IntegrationTests.raw), "nativeRuntimeCredit": False}, sort_keys=True))
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    raise SystemExit(main())
