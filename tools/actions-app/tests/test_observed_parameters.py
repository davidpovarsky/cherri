"""Bounded wire authoring: original shape evidence, real compiler, and corruption controls."""
import copy
import json
import os
from pathlib import Path
import plistlib
import subprocess
import tempfile
import unittest

from test_actions_app import adapter, fixture_state, retain_compiler_case


SEED_UUID = "11111111-2222-4333-8444-555555555555"
SHADE_UUID = "66666666-7777-4888-8999-AAAAAAAAAAAA"


def reference(uuid=SEED_UUID, name="seed"):
    return {"Type": "ActionOutput", "OutputUUID": uuid, "OutputName": name}


def text_token(ref):
    return {"WFSerializationType": "WFTextTokenString",
            "Value": {"string": "\ufffc", "attachmentsByRange": {"{0, 1}": ref}}}


def attachment(ref):
    return {"WFSerializationType": "WFTextTokenAttachment", "Value": ref}


def fixture_workflow(rows):
    """Synthetic values in the shapes independently observed in the originals."""
    descriptors = {r["appIntentDescriptor"]["AppIntentIdentifier"]: r["appIntentDescriptor"] for r in rows}
    actions = [{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                "WFWorkflowActionParameters": {"UUID": SEED_UUID, "CustomOutputName": "seed",
                                               "WFTextActionText": "FF0000"}}]
    for intent, values in [
        ("ColorIntent", {"color": text_token(reference()), "UUID": SHADE_UUID, "CustomOutputName": "shade"}),
        ("CreateColorImageIntent", {"color": text_token(reference()), "width": "32", "height": "24"}),
        ("PickColorIntent", {"initialColor": attachment(reference(SHADE_UUID, "shade"))}),
        ("SortListIntent", {"list": attachment(reference()), "sortType": "natural"}),
    ]:
        actions.append({"WFWorkflowActionIdentifier": adapter.BUNDLE + "." + intent,
                        "WFWorkflowActionParameters": {"AppIntentDescriptor": descriptors[intent], **values}})
    return {"WFWorkflowActions": actions}


class ObservedParameterContract(unittest.TestCase):
    def setUp(self):
        self.rows, self.state = adapter.load_authoring_source(), fixture_state()

    def verify(self, workflow):
        return adapter.verify_descriptors(plistlib.dumps(workflow), self.rows, self.state,
                                          include_observed_parameters=True)

    def test_exact_original_join_keeps_unobserved_parameters_disabled(self):
        profiles = adapter.parameter_profiles()
        self.assertEqual({adapter.BUNDLE + "." + n for n in (
            "ColorIntent", "CreateColorImageIntent", "PickColorIntent", "SortListIntent",
            "UseSystemFontInRichTextIntent", "GetImageLocation", "GetDominantColorsOfImage",
            "ShowNotificationIntent", "ApplyCaptureDateIntent", "SetImageCaptureDate")}, set(profiles))
        color = profiles[adapter.BUNDLE + ".ColorIntent"]
        self.assertEqual(1132, color["sourceActionIndex"])
        self.assertEqual("ac5d000b82011e18e2e996c9012785aca1b6d4f935949a0b7c0737935e84fd81", color["sourceInputSha256"])
        self.assertEqual(["shouldSetOpacity", "opacity"], color["unobservedParameters"])
        sort = profiles[adapter.BUNDLE + ".SortListIntent"]
        self.assertEqual(760, sort["sourceActionIndex"])
        self.assertEqual(["ascending"], sort["unobservedParameters"])
        self.assertTrue(all(p["nativeRuntimeVerified"] is False for p in profiles.values()))

    def test_optin_never_fabricates_blank_insertion_snippets(self):
        for enabled, state, expected in [(False, self.state, 0), (True, None, 0), (True, self.state, 10)]:
            result = adapter.catalog(self.rows, state, enabled)
            self.assertEqual(expected, result["parameterizedCallableCount"])
            self.assertEqual(10, result["observedParameterProfileCount"])
            self.assertEqual(17 if state else 0, result["callableCount"])
            for row in result["actions"]:
                if row["observedParameterProfile"]:
                    self.assertFalse(row["canInsert"])
                    self.assertIsNone(row["insertionSnippet"])
            self.assertFalse(any(r["canCompileWithParameters"] for r in result["actions"]
                                 if r["appIntentDescriptor"] is None))

    def test_declarations_require_observed_arguments_without_new_defaults(self):
        for mode in ("legacy", "v2"):
            default = adapter.library(self.rows, self.state, mode)
            enabled = adapter.library(self.rows, self.state, mode, True)
            for call in ("Color", "CreateColorImage", "PickColor", "SortList"):
                self.assertNotIn(" appActions" + call + "(", default)
                self.assertIn(" appActions" + call + "(", enabled)
            self.assertIn("enum appActionsSortListSortTypeObserved { 'natural', 'localized', 'localizedCaseInsensitive', 'number' }", enabled)
            self.assertNotIn("shouldSetOpacity:", enabled)
            self.assertNotIn("opacity:", enabled)
            self.assertNotIn("ascending:", enabled)
            self.assertNotIn("native.action(", enabled)
            self.assertNotIn("rawAction(", enabled)

    def test_original_shapes_with_synthetic_values_validate(self):
        self.assertEqual(4, self.verify(fixture_workflow(self.rows)))
        with self.assertRaises(adapter.GateError) as caught:
            adapter.verify_descriptors(plistlib.dumps(fixture_workflow(self.rows)), self.rows, self.state)
        self.assertEqual("E_DESCRIPTOR", caught.exception.code)

    def test_wire_mutations_are_rejected(self):
        def parameters(workflow, index):
            return workflow["WFWorkflowActions"][index]["WFWorkflowActionParameters"]

        def duplicate_with_lowercase_uuid(workflow):
            duplicate = copy.deepcopy(workflow["WFWorkflowActions"][1])
            duplicate["WFWorkflowActionParameters"]["UUID"] = SHADE_UUID.lower()
            workflow["WFWorkflowActions"].append(duplicate)

        def invented_name_without_named_producer(workflow):
            parameters(workflow, 0).pop("CustomOutputName")
            parameters(workflow, 1)["color"]["Value"]["attachmentsByRange"]["{0, 1}"]["OutputName"] = "fabricated output name"

        mutations = {
            "unobserved literal color": lambda w: parameters(w, 1).__setitem__("color", "FF0000"),
            "extra opacity default": lambda w: parameters(w, 1).__setitem__("opacity", 1.0),
            "missing color": lambda w: parameters(w, 1).pop("color"),
            "numeric width": lambda w: parameters(w, 2).__setitem__("width", 32),
            "zero width": lambda w: parameters(w, 2).__setitem__("width", "0"),
            "negative height": lambda w: parameters(w, 2).__setitem__("height", "-1"),
            "unknown enum": lambda w: parameters(w, 4).__setitem__("sortType", "random"),
            "extra ascending default": lambda w: parameters(w, 4).__setitem__("ascending", True),
            "wrong envelope": lambda w: parameters(w, 3).__setitem__("initialColor", text_token(reference(SHADE_UUID, "shade"))),
            "unknown reference": lambda w: parameters(w, 1)["color"]["Value"]["attachmentsByRange"]["{0, 1}"].__setitem__("OutputUUID", "BBBBBBBB-CCCC-4DDD-8EEE-FFFFFFFFFFFF"),
            "future producer": lambda w: parameters(w, 1)["color"]["Value"]["attachmentsByRange"]["{0, 1}"].__setitem__("OutputUUID", SHADE_UUID),
            "wrong output name": lambda w: parameters(w, 3)["initialColor"]["Value"].__setitem__("OutputName", "different"),
            "wrong reference type": lambda w: parameters(w, 3)["initialColor"]["Value"].__setitem__("Type", "Variable"),
            "extra coercion": lambda w: parameters(w, 3)["initialColor"]["Value"].__setitem__("Aggrandizements", []),
            "extra text": lambda w: parameters(w, 1)["color"]["Value"].__setitem__("string", "x\ufffc"),
            "wrong token range": lambda w: parameters(w, 1)["color"]["Value"].__setitem__("attachmentsByRange", {"{1, 1}": reference()}),
            "malformed token": lambda w: parameters(w, 1)["color"]["Value"].__setitem__("attachmentsByRange", {"{0, 1}": []}),
            "duplicate producer": lambda w: w["WFWorkflowActions"].append(copy.deepcopy(w["WFWorkflowActions"][0])),
            "case-variant duplicate producer": duplicate_with_lowercase_uuid,
            "unproven output name": invented_name_without_named_producer,
        }
        for name, mutate in mutations.items():
            with self.subTest(mutation=name):
                workflow = fixture_workflow(self.rows)
                mutate(workflow)
                with self.assertRaises(adapter.GateError) as caught:
                    self.verify(workflow)
                self.assertEqual("E_PARAMETER_WIRE", caught.exception.code)


@unittest.skipUnless(os.environ.get("CHERRI_BIN"), "Set CHERRI_BIN for actual compiler qualification")
class ObservedParameterCompilerIntegration(unittest.TestCase):
    def setUp(self):
        self.rows, self.state = adapter.load_authoring_source(), fixture_state()
        self.compiler = Path(os.environ["CHERRI_BIN"])

    def test_both_dialects_match_original_shapes_and_real_producers(self):
        for mode in ("legacy", "v2"):
            with self.subTest(mode=mode), tempfile.TemporaryDirectory() as tmp:
                source, output = Path(tmp) / "parameters.cherri", Path(tmp) / "parameters.shortcut"
                binding, interpolation = ("const", '"{seed}"') if mode == "legacy" else ("let", 'f"{seed}"')
                code = (f'{binding} seed = text("FF0000")\n'
                        f'{binding} items = list("item10", "item2")\n'
                        f'{binding} shade = appActionsColor({interpolation})\n'
                        f'{binding} image = appActionsCreateColorImage({interpolation}, "32", "24")\n'
                        f'{binding} picked = appActionsPickColor(shade)\n'
                        f'{binding} sorted = appActionsSortList(items, "natural")\n'
                        'show(sorted)\n')
                source.write_text(code)
                receipt = adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state, True)
                retain_compiler_case("observed-parameters-" + mode, source, output, receipt)
                actions = plistlib.loads(output.read_bytes())["WFWorkflowActions"]
                providers = {a["WFWorkflowActionIdentifier"].rsplit(".", 1)[-1]: a["WFWorkflowActionParameters"]
                             for a in actions if a["WFWorkflowActionIdentifier"].startswith(adapter.BUNDLE + ".")}
                producers = {a.get("WFWorkflowActionParameters", {}).get("CustomOutputName"): a.get("WFWorkflowActionParameters", {}) for a in actions}
                seed = reference(producers["seed"]["UUID"], "seed")
                self.assertEqual(text_token(seed), providers["ColorIntent"]["color"])
                self.assertEqual(text_token(seed), providers["CreateColorImageIntent"]["color"])
                self.assertEqual("32", providers["CreateColorImageIntent"]["width"])
                self.assertEqual("24", providers["CreateColorImageIntent"]["height"])
                self.assertEqual(attachment(reference(producers["shade"]["UUID"], "shade")), providers["PickColorIntent"]["initialColor"])
                self.assertEqual(attachment(reference(producers["items"]["UUID"], "items")), providers["SortListIntent"]["list"])
                self.assertEqual("natural", providers["SortListIntent"]["sortType"])
                self.assertNotIn("ascending", providers["SortListIntent"])
                self.assertNotIn("opacity", providers["ColorIntent"])
                self.assertEqual(4, receipt["providerActionCount"])
                self.assertTrue(receipt["observedParameterProfilesEnabled"])
                self.assertFalse(receipt["nativeRuntimeVerified"])
                self.assertEqual(code, source.read_text())
                self.assertEqual(1 if mode == "v2" else 0, sum(a["WFWorkflowActionIdentifier"] == "is.workflow.actions.nothing" for a in actions))
                self.assertFalse(list(Path(tmp).glob(".cherri-actions-*")))

    def test_unobserved_parameter_value_preserves_previous_output(self):
        for mode in ("legacy", "v2"):
            with self.subTest(mode=mode), tempfile.TemporaryDirectory() as tmp:
                source, output = Path(tmp) / "invalid.cherri", Path(tmp) / "previous.shortcut"
                source.write_text('appActionsColor("FF0000")\n')
                output.write_bytes(b"KEEP_PREVIOUS_OUTPUT")
                with self.assertRaises(adapter.GateError) as caught:
                    adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state, True)
                self.assertEqual("E_PARAMETER_WIRE", caught.exception.code)
                self.assertEqual(b"KEEP_PREVIOUS_OUTPUT", output.read_bytes())
                self.assertFalse(list(Path(tmp).glob(".cherri-actions-*")))

    def test_shared_consumer_compiles_only_with_explicit_profile_activation(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            provider, source, output = root / "provider.json", root / "sample.cherri", root / "sample.shortcut"
            provider.write_text(json.dumps(self.state))
            source.write_text('let seed = text("FF0000")\nshow(appActionsColor(f"{seed}"))\n')
            command = [os.sys.executable, str(adapter.SOURCE.parents[2] / "consumer.py"), "compile", str(source),
                       "--compiler", str(self.compiler), "--output", str(output), "--enable-actions-app",
                       "--provider-state", str(provider), "--mode", "v2"]
            denied = subprocess.run(command, capture_output=True, text=True)
            self.assertNotEqual(0, denied.returncode)
            self.assertFalse(output.exists())
            accepted = subprocess.run(command + ["--enable-observed-parameters"], capture_output=True, text=True)
            self.assertEqual(0, accepted.returncode, accepted.stderr)
            receipt = json.loads(accepted.stdout)
            self.assertEqual(1, receipt["providerActionCount"])
            self.assertTrue(receipt["observedParameterProfilesEnabled"])
            retain_compiler_case("observed-parameters-consumer-v2", source, output, receipt)


if __name__ == "__main__":
    unittest.main(verbosity=2)
