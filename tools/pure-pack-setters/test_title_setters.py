"""Original-Pure graph and native-probe controls; no compiler or Apple execution."""
from copy import deepcopy
import hashlib
import json
from pathlib import Path
import plistlib
import subprocess
import sys
import tempfile
import unittest
import zipfile

import verify_title_setters as gate


HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]


class TitleSettersTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.manifest = json.loads((HERE / "manifest.json").read_text())
        with zipfile.ZipFile(HERE / "evidence/public-originals.zip") as archive:
            cls.originals = {name: archive.read(name) for name in archive.namelist()}
        with zipfile.ZipFile(HERE / "evidence/boundary-originals.zip") as archive:
            cls.boundaries = {name: archive.read(name) for name in archive.namelist()}
        cls.raw = cls.originals["fixtures/acceptance_unsigned.shortcut"]
        cls.workflow = plistlib.loads(cls.raw)
        cls.baseline = plistlib.loads(cls.originals["fixtures/original-event-title_unsigned.shortcut"])
        native = ROOT / "docs/apple-runtime/macos-27"
        cls.encodings = json.loads((native / "encoding-table.json").read_text())
        cls.parameters = json.loads((native / "parameter-encodings.json").read_text())
        cls.roundtrips = json.loads((native / "encoding-roundtrips.json").read_text())

    def test_original_receipts_sources_and_native_evidence_have_exact_custody(self):
        archive = self.manifest["verification"]["originalArchive"]
        self.assertEqual(hashlib.sha256((HERE / archive["path"]).read_bytes()).hexdigest(), archive["sha256"])
        self.assertEqual(set(self.originals), set(archive["membersSHA256"]))
        for name, value in self.originals.items():
            self.assertEqual(hashlib.sha256(value).hexdigest(), archive["membersSHA256"][name], name)
        for name in ("title_setters.cherri", "fixtures/acceptance.cherri", "fixtures/original-event-title.cherri"):
            self.assertEqual((HERE / name).read_bytes(), self.originals[name], name)
        for source in self.manifest["nativeEvidence"]["sources"]:
            self.assertEqual(hashlib.sha256((ROOT / source["path"]).read_bytes()).hexdigest(), source["sha256"])
        receipt = json.loads(self.originals["include-working-directory/result.original.json"])
        self.assertEqual(receipt["exitCode"], 0)
        self.assertIn("--skip-sign", receipt["command"])
        self.assertEqual(receipt["stdout"], "")
        self.assertEqual(receipt["stderr"], "")

    def test_fixed_profiles_are_bound_to_original_native_parameter_probes(self):
        classes = {
            "WFInput": "WFVariableParameterState",
            "WFContentItemPropertyName": "WFStringSubstitutableState",
            "Mode": "WFStringSubstitutableState",
        }
        for identifier, title_key in gate.PROFILES.items():
            params = {p["key"]: p for p in self.parameters["actionParameters"][identifier]}
            for key, expected in {**classes, title_key: "WFVariableStringParameterState"}.items():
                self.assertEqual(params[key]["singleStateClass"], expected)
            self.assertEqual(params["Mode"]["default"], "Set")
            if identifier.endswith("calendarevents"):
                self.assertIs(params["ValueLabel"]["default"], True)
            else:
                self.assertNotIn("ValueLabel", params)
        for cls, forms in {
            "WFVariableParameterState": ["attachment(output)"],
            "WFVariableStringParameterState": ["string", "tokenString"],
            "WFStringSubstitutableState": ["string"],
        }.items():
            for form in forms:
                self.assertEqual(self.roundtrips["results"][cls][form], "roundtrip")

    def test_complete_original_pure_graph_and_all_types_match_native_wire_oracle(self):
        # The oracle's complete graph comes from the authored fixture. Native
        # envelopes come from the independent retained Apple serializer probes.
        actions = self.workflow["WFWorkflowActions"]
        names = [a["WFWorkflowActionParameters"].get("CustomOutputName") for a in actions]
        expected_names = ["event", "reminder", "title", "eventLiteral", "eventEmpty",
                          "eventDynamic", "eventInterpolated", "eventChained", "reminderLiteral",
                          "reminderEmpty", "reminderDynamic", "reminderInterpolated", "reminderChained"]
        self.assertEqual(names, expected_names)
        ids = {name: actions[i]["WFWorkflowActionParameters"]["UUID"] for i, name in enumerate(names)}
        self.assertEqual(len(set(ids.values())), 13)

        def native_reference(name, state="WFVariableParameterState"):
            result = deepcopy(self.encodings["stateClasses"][state]["variable:ActionOutput"])
            value = result["Value"]
            if state == "WFVariableStringParameterState":
                value = value["attachmentsByRange"]["{0, 1}"]
            value.update(OutputName=name, OutputUUID=ids[name])
            return result

        expected = []
        for name, value in [("event", "public synthetic event placeholder"),
                            ("reminder", "public synthetic reminder placeholder"), ("title", "שלום 🌸")]:
            expected.append({"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                             "WFWorkflowActionParameters": {"CustomOutputName": name, "UUID": ids[name], "WFTextActionText": value}})
        for item, identifier, title_key in [("event", "is.workflow.actions.setters.calendarevents", "WFCalendarEventContentItemTitle"),
                                            ("reminder", "is.workflow.actions.setters.reminders", "WFReminderContentItemTitle")]:
            dynamic = native_reference("title", "WFVariableStringParameterState")
            interpolated = deepcopy(dynamic)
            prefix = "🌸 שלום "
            offset = len(prefix.encode("utf-16-le")) // 2
            self.assertEqual(offset, 8)
            attachment = interpolated["Value"]["attachmentsByRange"].pop("{0, 1}")
            interpolated["Value"] = {"string": prefix + "\ufffc", "attachmentsByRange": {f"{{{offset}, 1}}": attachment}}
            for suffix, value, producer in [("Literal", "Remove", item), ("Empty", "", item),
                                            ("Dynamic", dynamic, item), ("Interpolated", interpolated, item),
                                            ("Chained", "after first " + item, item + "Literal")]:
                name = item + suffix
                params = {"CustomOutputName": name, "UUID": ids[name], "Mode": "Set",
                          "WFContentItemPropertyName": "Title", "WFInput": native_reference(producer), title_key: value}
                if item == "event":
                    params["ValueLabel"] = True
                expected.append({"WFWorkflowActionIdentifier": identifier, "WFWorkflowActionParameters": params})
        # Type-sensitive JSON equality distinguishes true, 1 and 1.0. Nothing
        # is dropped: action order, every parameter and the full header count.
        expected_workflow = {k: deepcopy(v) for k, v in self.baseline.items() if k != "WFWorkflowActions"}
        expected_workflow["WFWorkflowActions"] = expected
        self.assertEqual(json.dumps(self.workflow, sort_keys=True), json.dumps(expected_workflow, sort_keys=True))
        receipt = gate.verify_bytes(self.raw)
        self.assertEqual(receipt["checkedSetterCount"], 10)
        self.assertEqual(receipt["totalActionCount"], 13)
        self.assertEqual(receipt["uniqueProducerUUIDs"], 13)
        self.assertFalse(receipt["nativeRuntimeCredit"])

    def test_actual_original_generic_setter_wrong_key_is_rejected(self):
        p = self.baseline["WFWorkflowActions"][1]["WFWorkflowActionParameters"]
        self.assertEqual(p["WFContentItemPropertyName"], "Title")
        self.assertEqual(p["WFCalendarEventContentItemStartDate"], "Remove")
        self.assertNotIn("WFCalendarEventContentItemTitle", p)
        with self.assertRaises(gate.WireError):
            gate.verify(self.baseline)

    def rejects(self, mutator, code=None):
        workflow = deepcopy(self.workflow)
        mutator(workflow["WFWorkflowActions"])
        with self.assertRaisesRegex(gate.WireError, code or "E_"):
            gate.verify(workflow)

    def test_wrong_keys_property_mode_and_value_label_fail_closed(self):
        cases = [
            lambda a: a[3]["WFWorkflowActionParameters"].update(Mode="Remove"),
            lambda a: a[3]["WFWorkflowActionParameters"].update(WFContentItemPropertyName="Notes"),
            lambda a: a[3]["WFWorkflowActionParameters"].update(WFCalendarEventContentItemStartDate="Remove"),
            lambda a: a[3]["WFWorkflowActionParameters"].update(RemoveSpecifiedValue="Remove"),
            lambda a: a[3]["WFWorkflowActionParameters"].update(ValueLabel=1),
            lambda a: a[8]["WFWorkflowActionParameters"].update(ValueLabel=True),
        ]
        for case in cases:
            with self.subTest(case=cases.index(case)):
                self.rejects(case)

    def test_non_native_title_shapes_fail_closed(self):
        wrong = [True, 2, 2.0, [], {"WFSerializationType": "WFDictionaryFieldValue", "Value": {}},
                 deepcopy(self.workflow["WFWorkflowActions"][3]["WFWorkflowActionParameters"]["WFInput"])]
        for value in wrong:
            with self.subTest(value=value):
                self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].update(WFCalendarEventContentItemTitle=value), "E_TITLE_SHAPE")

    def test_utf16_ranges_cannot_be_scalar_offsets_unbound_or_overlapping(self):
        for key in ("{7, 1}", "{8, 2}", "{99, 1}", "{08, 1}", "{8,1}"):
            def mutate(actions):
                ranges = actions[6]["WFWorkflowActionParameters"]["WFCalendarEventContentItemTitle"]["Value"]["attachmentsByRange"]
                ranges[key] = ranges.pop("{8, 1}")
            with self.subTest(key=key):
                self.rejects(mutate, "E_TITLE_RANGE")
        self.rejects(lambda a: a[6]["WFWorkflowActionParameters"]["WFCalendarEventContentItemTitle"]["Value"].update(string="🌸 שלום x"), "E_TITLE_RANGE")
        self.rejects(lambda a: a[6]["WFWorkflowActionParameters"]["WFCalendarEventContentItemTitle"]["Value"].update(string="🌸 שלום \ufffc\ufffc"), "E_TITLE_RANGE")

    def test_duplicate_uuid_and_future_reference_fail_closed(self):
        self.rejects(lambda a: a[4]["WFWorkflowActionParameters"].update(UUID=a[3]["WFWorkflowActionParameters"]["UUID"]), "E_DUPLICATE_UUID")
        self.rejects(lambda a: a[4]["WFWorkflowActionParameters"].update(UUID=a[3]["WFWorkflowActionParameters"]["UUID"].upper()), "E_DUPLICATE_UUID")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(OutputUUID=a[4]["WFWorkflowActionParameters"]["UUID"], OutputName="eventEmpty"), "E_REFERENCE_ORDER")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(OutputUUID="not-a-uuid"), "E_UUID")

    def test_missing_or_fabricated_output_names_fail_closed(self):
        self.rejects(lambda a: a[0]["WFWorkflowActionParameters"].pop("CustomOutputName"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(OutputName="fabricated"), "E_REFERENCE_NAME")
        self.rejects(lambda a: a[0]["WFWorkflowActionParameters"].pop("UUID"), "E_REFERENCE_ORDER")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].pop("UUID"), "E_OUTPUT_NAME")

    def test_unsupported_variable_and_input_envelopes_fail_closed(self):
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"].update(WFInput="event"), "E_INPUT_ATTACHMENT")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFInput"].update(WFSerializationType="WFTextTokenString"), "E_INPUT_ATTACHMENT")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFInput"].update(Value={"Type": "Variable", "VariableName": "event"}), "E_REFERENCE")
        self.rejects(lambda a: a[3]["WFWorkflowActionParameters"]["WFInput"]["Value"].update(Aggrandizements=[]), "E_REFERENCE")

    def test_actual_shortcut_input_with_unproven_extra_field_fails_closed(self):
        workflow = plistlib.loads(self.boundaries["fixtures/shortcut-input_unsigned.shortcut"])
        native = self.encodings["variables"]["WFShortcutInputVariable"]
        self.assertEqual(native, {"Type": "ExtensionInput"})
        actual = workflow["WFWorkflowActions"][1]["WFWorkflowActionParameters"]["WFInput"]["Value"]
        self.assertEqual(actual, {"Type": "ExtensionInput", "VariableName": "ShortcutInput"})
        self.assertNotEqual(actual, native)
        with self.assertRaisesRegex(gate.WireError, "E_REFERENCE"):
            gate.verify(workflow)
        # Check the native form directly so another unsupported WFInput in the
        # three-action workflow cannot mask accidental acceptance here.
        with self.assertRaisesRegex(gate.WireError, "E_REFERENCE"):
            gate.reference(native, 1, {})

    def test_actual_pure_dsl_rejects_extra_mode_dictionary_title_and_app_intent(self):
        receipt = json.loads(self.boundaries["boundary-controls/result.original.json"])
        observations = {row["name"]: row for row in receipt["steps"]}
        for name, diagnostic in [("reject-extra-mode", "Too many arguments"),
                                 ("reject-structured-title", "Invalid value"),
                                 ("reject-app-intent", "Undefined action")]:
            row = observations[name]
            self.assertEqual(row["exitCode"], 1, name)
            self.assertIn(diagnostic, row["stdout"])
            self.assertTrue(row["sourceUnchanged"])
            self.assertNotIn("unsignedSHA256", row)
            self.assertNotIn("fixtures/" + name + "_unsigned.shortcut", self.boundaries)
        self.assertTrue(receipt["existingProtectedFilesUnchanged"])
        self.assertEqual(receipt["compilerBuilds"], 0)
        self.assertEqual(receipt["signingCalls"], 0)
        self.assertEqual(receipt["nativeExecutions"], 0)

    def test_boundary_original_archive_and_sources_have_exact_custody(self):
        archive = self.manifest["verification"]["boundaryArchive"]
        self.assertEqual(hashlib.sha256((HERE / archive["path"]).read_bytes()).hexdigest(), archive["sha256"])
        self.assertEqual(set(self.boundaries), set(archive["membersSHA256"]))
        for name, value in self.boundaries.items():
            self.assertEqual(hashlib.sha256(value).hexdigest(), archive["membersSHA256"][name], name)
            if name.startswith("fixtures/") and name.endswith(".cherri"):
                self.assertEqual((HERE / name).read_bytes(), value, name)

    def test_cli_hashes_exact_original_bytes_and_rejects_original_defect(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "candidate.shortcut"
            path.write_bytes(self.raw)
            positive = subprocess.run([sys.executable, str(HERE / "verify_title_setters.py"), str(path)], capture_output=True, text=True)
            self.assertEqual(positive.returncode, 0, positive.stderr)
            self.assertEqual(json.loads(positive.stdout)["inputSHA256"], hashlib.sha256(self.raw).hexdigest())
            self.assertEqual(path.read_bytes(), self.raw)
            path.write_bytes(self.originals["fixtures/original-event-title_unsigned.shortcut"])
            negative = subprocess.run([sys.executable, str(HERE / "verify_title_setters.py"), str(path)], capture_output=True, text=True)
            self.assertEqual(negative.returncode, 1)
            self.assertFalse(json.loads(negative.stderr)["ok"])
            self.assertEqual(negative.stdout, "")


if __name__ == "__main__":
    unittest.main()
