"""Three public native parameter observations; no provider execution."""
from __future__ import annotations

import copy
import hashlib
import json
import os
from pathlib import Path
import plistlib
import subprocess
import tempfile
import time
import unittest

from test_actions_app import adapter, fixture_state, retain_compiler_case
from test_actions_consumers import CONSUMER
from test_public_native_examples import typed_plist_value, evidence_directory

PRIOR_ELEVEN_SHA256 = "714d933668cd475760cb244e23eb743160533ffaf12eb6536924e12dd06ff166"
MAIN_SHA256 = "d4390ac5bb39b3f025f0ad55ddad052678ae9585c586168c2a2cfd07e2c1c062"
DISCOVERY_SHA256 = "b7ae529497094cf7f7636802918a090118da7348a7a7c14c16358bf2e2d62c04"
SPECS = (
    {"issue": "304", "index": 1, "intent": "GetImageLocation", "name": "appActionsGetImageLocation",
     "sha256": "6439fd7e0d2c405e3b0c0949d135c7462294ea7056a2e8e2b5e55c49444076a6",
     "parameters": [("image", "output-attachment")]},
    {"issue": "214", "index": 16, "intent": "GetDominantColorsOfImage", "name": "appActionsGetDominantColorsOfImage",
     "sha256": "dea0989ac03859654a7f50319ebbb28dc611b1981d8ba47fa67fcf5f3d591783",
     "parameters": [("image", "output-attachment"), ("count", "positive-decimal-text")]},
    {"issue": "330", "index": 2, "intent": "ShowNotificationIntent", "name": "appActionsShowNotification",
     "sha256": "7f1c386ef62c32ad8976e203c93e78b5882cca46336d67374289555a944668f9",
     "parameters": [("title", "literal-text"), ("subtitle", "literal-text"),
                    ("body", "literal-text"), ("isTimeSensitive", "literal-boolean")]},
)


def digest(value):
    return hashlib.sha256(value).hexdigest()


def identifier(spec):
    return "com.sindresorhus.Actions." + spec["intent"]


def observation(spec):
    return next(row for row in adapter.load_native_descriptors()["observations"]
                if row["shortcutActionIdentifier"] == identifier(spec))


def original_path(spec):
    return Path(os.environ["CHERRI_ACTIONS_PUBLIC_ISSUES"]) / spec["issue"] / "original.shortcut"


def ordinary_arguments(spec):
    if spec["issue"] == "304":
        return {"image": {"reference": "image"}}
    if spec["issue"] == "214":
        return {"image": {"reference": "image"}, "count": "3"}
    return {"title": "Title", "subtitle": "Subtitle", "body": "Body", "isTimeSensitive": True}


class PublicParameterContract(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.rows, cls.state = adapter.load_authoring_source(), fixture_state()
        cls.catalog = adapter.catalog(cls.rows, cls.state, True)

    def snippet(self, spec, mode="v2", arguments=None):
        return CONSUMER.selected_snippet(adapter, self.rows, self.state, self.catalog,
                                        spec["name"], mode,
                                        ordinary_arguments(spec) if arguments is None else arguments)

    def test_complete_prior_source_and_all_original_metadata_are_unchanged(self):
        native = adapter.load_native_descriptors()
        self.assertEqual(16, len(native["observations"]))
        projection = {k: v for k, v in native.items() if k != "parameterVariants"}
        projection["observations"] = native["observations"][:11]
        data = (json.dumps(projection, indent=2, sort_keys=True, ensure_ascii=False) + "\n").encode()
        self.assertEqual(PRIOR_ELEVEN_SHA256, digest(data))
        self.assertEqual(MAIN_SHA256, digest(adapter.SOURCE.read_bytes()))
        self.assertEqual(DISCOVERY_SHA256, digest(adapter.DISCOVERY.read_bytes()))
        self.assertIsNone(native["providerVersionAtCreation"])
        self.assertFalse(native["nativeRuntimeVerified"])

    def test_profiles_preserve_actual_observed_shapes_and_original99_descriptors(self):
        originals = {r["shortcutActionIdentifier"]: r for r in adapter.load_source()}
        profiles = adapter.parameter_profiles()
        self.assertEqual((227, 570, 108, 119, 10, 17, 10),
                         tuple(self.catalog[k] for k in ("count", "parameterCount", "descriptorSourceCount",
                               "discoveryOnlyCount", "observedParameterProfileCount", "callableCount",
                               "parameterizedCallableCount")))
        for spec in SPECS:
            with self.subTest(intent=spec["intent"]):
                native, profile = observation(spec), profiles[identifier(spec)]
                row = next(r for r in self.rows if r["shortcutActionIdentifier"] == identifier(spec))
                self.assertEqual(spec["sha256"], native["sourceInputSha256"])
                self.assertEqual(spec["index"], native["sourceActionIndex"])
                self.assertEqual([{"name": n, "wireType": t} for n, t in spec["parameters"]], profile["parameters"])
                self.assertEqual(originals[identifier(spec)], row)
                self.assertTrue(row["appIntentDescriptor"]["ActionRequiresAppInstallation"])
                self.assertNotIn("ActionRequiresAppInstallation", native["appIntentDescriptor"])
                self.assertEqual(native["appIntentDescriptor"],
                                 {k: v for k, v in row["appIntentDescriptor"].items()
                                  if k != "ActionRequiresAppInstallation"})
                self.assertTrue(profile["allObservedParametersRequired"])
                self.assertFalse(profile["nativeRuntimeVerified"])
                self.assertNotIn("downloadURL", json.dumps(native))
                self.assertNotIn("UUID", json.dumps(native))

    def test_describe_keeps_unobserved_defaults_and_metadata_types_separate(self):
        for spec in SPECS:
            detail = CONSUMER.describe_action(adapter, self.catalog, spec["intent"])
            expected = {n for n, _ in spec["parameters"]}
            self.assertEqual(expected, {p["name"] for p in detail["parameterDetails"] if p["requiredForObservedProfile"]})
            self.assertFalse(detail["metadataDefaultsAreWireDefaults"])
            self.assertFalse(detail["nativeRuntimeVerified"])
        colors = adapter.parameter_profiles()[identifier(SPECS[1])]
        self.assertEqual({"excludeWhite", "excludeBlack"}, set(colors["unobservedParameters"]))
        notification = adapter.parameter_profiles()[identifier(SPECS[2])]
        self.assertEqual(14, len(notification["unobservedParameters"]))
        self.assertTrue({"duration", "timing", "attachment", "location"} <= set(notification["unobservedParameters"]))

    def test_activation_profile_opt_in_and_available_target_are_required(self):
        for spec in SPECS:
            for state, enabled in [(None, True), (self.state, False)]:
                catalog = adapter.catalog(self.rows, state, enabled)
                with self.subTest(intent=spec["intent"], enabled=enabled), self.assertRaises(adapter.GateError):
                    CONSUMER.selected_snippet(adapter, self.rows, state, catalog,
                                              spec["name"], "v2", ordinary_arguments(spec))
        self.assertTrue(all(not r["canInsert"] for r in self.catalog["actions"]
                            if r["shortcutActionIdentifier"] in {identifier(s) for s in SPECS}))

    def test_snippets_require_exact_arguments_and_keep_references_explicit(self):
        for spec in SPECS:
            for mode in ("legacy", "v2"):
                result = self.snippet(spec, mode)
                expected_bindings = [] if spec["issue"] == "330" else ["image"]
                self.assertEqual(expected_bindings, result["requiredBindings"])
                self.assertEqual(bool(expected_bindings), result["standaloneSource"] is None)
                self.assertFalse(result["signed"] or result["executed"] or result["nativeRuntimeVerified"])
                self.assertFalse(result["sourceBindingsVerified"])
                self.assertNotIn("native.action", result["declarations"])
                self.assertNotIn("rawAction", result["declarations"])
                self.assertIn('"ActionRequiresAppInstallation": true', result["declarations"])
                for arguments in ({}, {**ordinary_arguments(spec), "unobserved": True}):
                    with self.assertRaises(adapter.GateError) as caught:
                        self.snippet(spec, mode, arguments)
                    self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)

    def test_boolean_and_decimal_text_are_never_coerced(self):
        cases = [
            (SPECS[1], "count", [3, True, 3.0, "0", "-1", "1.2", "", None]),
            (SPECS[2], "isTimeSensitive", [1, 0, 1.0, "true", "false", None, {}]),
            (SPECS[2], "title", [1, True, None, {"reference": "image"}]),
            (SPECS[0], "image", ["literal", None, {"reference": "x); show(1)"},
                                    {"reference": "image", "other": True}]),
        ]
        for spec, field, values in cases:
            for value in values:
                with self.subTest(intent=spec["intent"], field=field, type=type(value).__name__), self.assertRaises(adapter.GateError) as caught:
                    self.snippet(spec, arguments={**ordinary_arguments(spec), field: value})
                self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)
        for value in (True, False):
            for mode in ("legacy", "v2"):
                result = self.snippet(SPECS[2], mode, {**ordinary_arguments(SPECS[2]), "isTimeSensitive": value})
                self.assertTrue(result["insertionSnippet"].endswith(", " + str(value).lower() + ")"))
                self.assertIn("bool isTimeSensitive: 'isTimeSensitive'", result["declarations"])

    def test_unsupported_legacy_literal_combination_fails_without_source_rewriting(self):
        for value in ("{literal}\\", "quote'\n{literal}\\", "\"quoted\"\r{brace}\\\\", "{literal}\rreturn"):
            with self.subTest(value=value), self.assertRaises(adapter.GateError) as caught:
                self.snippet(SPECS[2], "legacy", {**ordinary_arguments(SPECS[2]), "title": value})
            self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)
            self.assertIn("use V2", str(caught.exception))
            self.assertIsNotNone(self.snippet(SPECS[2], "v2", {**ordinary_arguments(SPECS[2]), "title": value})["standaloneSource"])
        for value in ("\x00", "\x01", "\b", "\f", "\ud800", "\ufffe"):
            for mode in ("legacy", "v2"):
                with self.subTest(codepoint=ord(value), mode=mode), self.assertRaises(adapter.GateError) as caught:
                    self.snippet(SPECS[2], mode, {**ordinary_arguments(SPECS[2]), "title": value})
                self.assertEqual("E_ACTION_ARGUMENTS", caught.exception.code)

    def test_plain_text_snippets_do_not_request_or_fabricate_bindings(self):
        values = ("שלום café 🙂 {literal}", "quote'\"; show(1)\nnext\tline\rreturn", "back\\slash", "trailing\\", "")
        for mode in ("legacy", "v2"):
            for value in values:
                result = self.snippet(SPECS[2], mode, {**ordinary_arguments(SPECS[2]), "body": value})
                self.assertEqual([], result["requiredBindings"])
                self.assertIsNotNone(result["standaloneSource"])
                self.assertNotIn("OutputUUID", result["sourceFragment"])


@unittest.skipUnless(os.environ.get("CHERRI_ACTIONS_PUBLIC_ISSUES"), "Retained public issue originals are required")
class PublicParameterOriginals(unittest.TestCase):
    def test_original_assets_prove_exact_descriptors_keys_and_scalar_types(self):
        for spec in SPECS:
            with self.subTest(issue=spec["issue"]):
                path = original_path(spec)
                raw = path.read_bytes()
                self.assertEqual(spec["sha256"], digest(raw))
                workflow = plistlib.loads(raw)
                action = workflow["WFWorkflowActions"][spec["index"]]
                params, native = action["WFWorkflowActionParameters"], observation(spec)
                self.assertEqual(identifier(spec), action["WFWorkflowActionIdentifier"])
                self.assertEqual(typed_plist_value(native["appIntentDescriptor"]),
                                 typed_plist_value(params["AppIntentDescriptor"]))
                self.assertEqual(set(native["observedParameterKeys"]),
                                 set(params) - {"AppIntentDescriptor", "UUID", "CustomOutputName"})
                info = json.loads((path.parent / "sanitized-observations.json").read_text())
                self.assertEqual(info["issueURL"], native["publicSource"]["issueURL"])
                for file, field in (("issue.original.json", "issueRecordSha256"),
                                    ("icloud-record.original.json", "recordSha256")):
                    self.assertEqual(native["publicSource"][field], digest((path.parent / file).read_bytes()))
                self.assertEqual(workflow["WFWorkflowClientVersion"], native["publicSource"]["workflowClientVersion"])
                if spec["issue"] == "330":
                    self.assertIs(type(params["isTimeSensitive"]), bool)
                    self.assertTrue(params["isTimeSensitive"])
                    self.assertTrue(all(type(params[key]) is str for key in ("title", "subtitle", "body")))
                if spec["issue"] == "214":
                    self.assertIs(type(params["count"]), str)
                    self.assertRegex(params["count"], r"^0*[1-9][0-9]*$")

    def test_original_image_references_have_exact_earlier_producers(self):
        for spec in SPECS[:2]:
            actions = plistlib.loads(original_path(spec).read_bytes())["WFWorkflowActions"]
            image = actions[spec["index"]]["WFWorkflowActionParameters"]["image"]
            self.assertEqual({"Value", "WFSerializationType"}, set(image))
            self.assertEqual("WFTextTokenAttachment", image["WFSerializationType"])
            reference = image["Value"]
            self.assertEqual({"Type", "OutputUUID", "OutputName"}, set(reference))
            self.assertEqual("ActionOutput", reference["Type"])
            producers = [i for i, a in enumerate(actions)
                         if a["WFWorkflowActionParameters"].get("UUID") == reference["OutputUUID"]]
            self.assertEqual([spec["index"] - 1], producers)
            self.assertNotIn(reference["OutputUUID"], json.dumps(observation(spec)))


@unittest.skipUnless(os.environ.get("CHERRI_BIN"), "Qualified original compiler is required")
class PublicParameterCompiler(unittest.TestCase):
    def setUp(self):
        self.rows, self.state = adapter.load_authoring_source(), fixture_state()
        self.catalog = adapter.catalog(self.rows, self.state, True)
        self.compiler = Path(os.environ["CHERRI_BIN"])
        expected = os.environ.get("CHERRI_ACTIONS_EXPECTED_COMPILER_SHA256")
        if expected:
            self.assertEqual(expected, digest(self.compiler.read_bytes()))

    def test_legacy_preserves_three_profiles_and_special_literal_values(self):
        self._compile_and_compare_mode("legacy")

    def test_v2_preserves_three_profiles_and_special_literal_values(self):
        self._compile_and_compare_mode("v2")

    def _compile_and_compare_mode(self, mode):
        with self.subTest(mode=mode), tempfile.TemporaryDirectory() as tmp:
            source, output = Path(tmp) / "profiles.cherri", Path(tmp) / "profiles.shortcut"
            binding = "const" if mode == "legacy" else "let"
            header = "#include 'actions/images'\n" if mode == "legacy" else ""
            lines = [header + f"{binding} image = getImages(ShortcutInput)"]
            requested = []
            for spec in SPECS[:2]:
                args = ordinary_arguments(spec)
                snippet = CONSUMER.selected_snippet(adapter, self.rows, self.state, self.catalog,
                                                    spec["name"], mode, args)
                lines.append(snippet["sourceFragment"])
                requested.append((spec, args))
            notifications = [
                {"title": "שלום café 🙂 {literal}", "subtitle": "quote'\"; show(1)\nnext\tline\rreturn",
                 "body": "back\\slash and \\'quote", "isTimeSensitive": False},
                {"title": "trailing\\", "subtitle": "", "body": "quote'\nline\\", "isTimeSensitive": True},
            ]
            if mode == "v2":
                notifications.append({"title": "{literal}\\", "subtitle": "quote'\n{literal}\\",
                                      "body": "\"quoted\"\r{brace}\\\\", "isTimeSensitive": False})
            for args in notifications:
                snippet = CONSUMER.selected_snippet(adapter, self.rows, self.state, self.catalog,
                                                    SPECS[2]["name"], mode, args)
                lines.append(snippet["sourceFragment"])
                requested.append((SPECS[2], args))
            code = "\n".join(lines) + "\n"
            source.write_text(code)
            receipt = adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state, True)
            retain_compiler_case("public-parameters-" + mode, source, output, receipt)
            workflow = plistlib.loads(output.read_bytes())
            actions = workflow["WFWorkflowActions"]
            providers = [(i, a) for i, a in enumerate(actions) if a["WFWorkflowActionIdentifier"] in {identifier(s) for s in SPECS}]
            self.assertEqual(len(requested), len(providers))
            producer_index, producer = next((i, a) for i, a in enumerate(actions)
                if a["WFWorkflowActionParameters"].get("CustomOutputName") == "image")
            self.assertEqual("is.workflow.actions.detect.images", producer["WFWorkflowActionIdentifier"])
            for (index, action), (spec, arguments) in zip(providers, requested):
                params = action["WFWorkflowActionParameters"]
                original = next(r for r in self.rows if r["shortcutActionIdentifier"] == identifier(spec))
                self.assertEqual(typed_plist_value(original["appIntentDescriptor"]),
                                 typed_plist_value(params["AppIntentDescriptor"]))
                self.assertEqual(set(arguments), set(params) - {"AppIntentDescriptor", "UUID", "CustomOutputName"})
                for key, value in arguments.items():
                    if key == "image":
                        self.assertGreater(index, producer_index)
                        expected = {"WFSerializationType": "WFTextTokenAttachment",
                                    "Value": {"Type": "ActionOutput", "OutputName": "image",
                                              "OutputUUID": producer["WFWorkflowActionParameters"]["UUID"]}}
                        self.assertEqual(typed_plist_value(expected), typed_plist_value(params[key]))
                    else:
                        self.assertEqual(typed_plist_value(value), typed_plist_value(params[key]))
            self.assertEqual(len(requested), receipt["providerActionCount"])
            self.assertFalse(receipt["signed"] or receipt["executed"] or receipt["nativeRuntimeVerified"])
            self.assertEqual(code.encode(), source.read_bytes())
            self.assertFalse(list(Path(tmp).glob(".cherri-actions-*")))
            self._reject_mutated_products(workflow)

    def _reject_mutated_products(self, workflow):
        ids = {s["issue"]: identifier(s) for s in SPECS}
        def params(w, issue):
            return next(a["WFWorkflowActionParameters"] for a in w["WFWorkflowActions"]
                        if a["WFWorkflowActionIdentifier"] == ids[issue])
        mutations = {
            "image literal": lambda w: params(w, "304").__setitem__("image", "literal"),
            "image coercion": lambda w: params(w, "304")["image"]["Value"].__setitem__("Aggrandizements", []),
            "count integer": lambda w: params(w, "214").__setitem__("count", 3),
            "count boolean": lambda w: params(w, "214").__setitem__("count", True),
            "count real": lambda w: params(w, "214").__setitem__("count", 3.0),
            "count zero": lambda w: params(w, "214").__setitem__("count", "0"),
            "unobserved color default": lambda w: params(w, "214").__setitem__("excludeWhite", False),
            "notification integer": lambda w: params(w, "330").__setitem__("isTimeSensitive", 1),
            "notification string": lambda w: params(w, "330").__setitem__("isTimeSensitive", "true"),
            "notification real": lambda w: params(w, "330").__setitem__("isTimeSensitive", 1.0),
            "text token": lambda w: params(w, "330").__setitem__("title", copy.deepcopy(params(w, "304")["image"])),
            "missing notification body": lambda w: params(w, "330").pop("body"),
            "unobserved duration": lambda w: params(w, "330").__setitem__("duration", "10"),
        }
        for label, mutate in mutations.items():
            changed = copy.deepcopy(workflow)
            mutate(changed)
            with self.subTest(mutation=label), self.assertRaises(adapter.GateError) as caught:
                adapter.verify_descriptors(plistlib.dumps(changed), self.rows, self.state, True)
            self.assertEqual("E_PARAMETER_WIRE", caught.exception.code)
        changed = copy.deepcopy(workflow)
        params(changed, "330")["AppIntentDescriptor"].pop("ActionRequiresAppInstallation")
        with self.assertRaises(adapter.GateError) as caught:
            adapter.verify_descriptors(plistlib.dumps(changed), self.rows, self.state, True)
        self.assertEqual("E_DESCRIPTOR", caught.exception.code)

    def test_invalid_boolean_and_missing_arguments_preserve_prior_outputs(self):
        cases = (("bool-string", 'appActionsShowNotification("title", "subtitle", "body", "true")\n'),
                 ("missing-body", 'appActionsShowNotification("title", "subtitle")\n'))
        for mode in ("legacy", "v2"):
            for label, code in cases:
                with self.subTest(mode=mode, label=label), tempfile.TemporaryDirectory() as tmp:
                    source, output = Path(tmp) / "invalid.cherri", Path(tmp) / "previous.shortcut"
                    source.write_text(code)
                    output.write_bytes(b"KEEP_PREVIOUS_OUTPUT")
                    with self.assertRaises(adapter.GateError) as caught:
                        adapter.compile_source(self.compiler, source, output, mode, self.rows, self.state, True)
                    folder = evidence_directory("public-parameters-refused-" + label + "-" + mode)
                    if folder:
                        (folder / "source.cherri").write_bytes(source.read_bytes())
                        (folder / "previous-output.original").write_bytes(output.read_bytes())
                        (folder / "receipt.json").write_text(json.dumps({
                            "errorCode": caught.exception.code, "error": str(caught.exception),
                            "compilerSha256": digest(self.compiler.read_bytes()),
                            "syntheticProviderInventory": True, "nativeRuntimeVerified": False}, indent=2) + "\n")
                    self.assertEqual("E_COMPILER", caught.exception.code)
                    self.assertEqual(b"KEEP_PREVIOUS_OUTPUT", output.read_bytes())
                    self.assertEqual(code.encode(), source.read_bytes())
                    self.assertFalse(list(Path(tmp).glob(".cherri-actions-*")))

    @unittest.skipUnless(os.environ.get("CHERRI_ACTIONS_PUBLIC_ISSUES"), "Retained public originals are required")
    def test_three_public_workflows_lossless_roundtrip_in_both_dialects(self):
        for spec in SPECS:
            original = original_path(spec).read_bytes()
            self.assertEqual(spec["sha256"], digest(original))
            for mode in ("legacy", "v2"):
                with self.subTest(issue=spec["issue"], mode=mode), tempfile.TemporaryDirectory() as tmp:
                    source, output = Path(tmp) / "imported.cherri", Path(tmp) / "roundtrip.shortcut"
                    folder = evidence_directory("public-parameters-roundtrip-" + spec["issue"] + "-" + mode)
                    for number, command in enumerate([
                        [str(self.compiler), "import", str(original_path(spec)), "--mode=" + mode,
                         "--fidelity=lossless", "--output=" + str(source)],
                        [str(self.compiler), "compile", str(source), "--mode=" + mode,
                         "--output=" + str(output), "--skip-sign", "--no-ansi"],
                    ], 1):
                        start = time.monotonic()
                        result = subprocess.run(command, capture_output=True, text=True, timeout=60)
                        if folder:
                            (folder / ("process-" + str(number) + ".original.json")).write_text(json.dumps({
                                "argv": command, "exitCode": result.returncode, "durationSeconds": time.monotonic() - start,
                                "stdout": result.stdout, "stderr": result.stderr}, indent=2) + "\n")
                            for name, path in (("imported.cherri", source), ("unsigned.shortcut", output)):
                                if path.exists():
                                    (folder / name).write_bytes(path.read_bytes())
                        self.assertEqual(0, result.returncode, result.stdout + result.stderr)
                    restored = output.read_bytes()
                    lhs, rhs = typed_plist_value(plistlib.loads(original)), typed_plist_value(plistlib.loads(restored))
                    if folder:
                        (folder / "receipt.json").write_text(json.dumps({
                            "status": "LOSSLESS_TYPED_PLIST_MATCH" if lhs == rhs else "TYPED_PLIST_MISMATCH",
                            "mode": mode, "originalSha256": spec["sha256"], "outputSha256": digest(restored),
                            "originalTypedValueSha256": digest(repr(lhs).encode()),
                            "restoredTypedValueSha256": digest(repr(rhs).encode()),
                            "binaryByteIdentical": original == restored, "compilerSha256": digest(self.compiler.read_bytes()),
                            "actionCount": len(plistlib.loads(original)["WFWorkflowActions"]),
                            "signed": False, "nativeImported": False, "executed": False, "nativeRuntimeVerified": False},
                            indent=2) + "\n")
                    self.assertEqual(lhs, rhs)
                    self.assertEqual(original, original_path(spec).read_bytes())


if __name__ == "__main__":
    unittest.main(verbosity=2)
