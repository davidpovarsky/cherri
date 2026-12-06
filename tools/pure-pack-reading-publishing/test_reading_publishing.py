#!/usr/bin/env python3
"""Verify retained original compiler artifacts; never compile or run a provider."""
from __future__ import annotations
import argparse
import copy
import hashlib
import importlib.util
import json
import math
from pathlib import Path
import plistlib
import sys
import unittest
import uuid

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent
SPEC = importlib.util.spec_from_file_location("reading_publishing_guard_test", HERE / "verify_reading_publishing.py")
guard = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(guard)
PREFIX = "is.workflow.actions."
ARTIFACTS = BASELINE = REPORT = None
IDENTITY = {"UUID", "CustomOutputName"}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def actions(workflow):
    return workflow["WFWorkflowActions"]


def named(workflow, name):
    return next(a for a in actions(workflow) if a.get("WFWorkflowActionParameters", {}).get("CustomOutputName") == name)


def params(workflow, name):
    return named(workflow, name)["WFWorkflowActionParameters"]


def reference(workflow, name):
    return {"Type": "ActionOutput", "OutputName": name, "OutputUUID": params(workflow, name)["UUID"]}


def attachment(workflow, name):
    return {"Value": reference(workflow, name), "WFSerializationType": "WFTextTokenAttachment"}


def tokens(workflow, name, string, offsets):
    return {"Value": {"string": string, "attachmentsByRange": {
        "{%d, 1}" % offset: reference(workflow, name) for offset in offsets}},
        "WFSerializationType": "WFTextTokenString"}


def full_action(workflow, name, identifier, values):
    original = params(workflow, name)
    return {"WFWorkflowActionIdentifier": PREFIX + identifier,
            "WFWorkflowActionParameters": {"CustomOutputName": name, "UUID": original["UUID"], **values}}


class RetainedOriginalTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.candidate = json.loads((ARTIFACTS / "originals/result.original.json").read_bytes())
        cls.baseline = json.loads((BASELINE / "originals/result.original.json").read_bytes())
        cls.raw = {p.name.removesuffix("_unsigned.shortcut"): p.read_bytes()
                   for p in (ARTIFACTS / "fixtures").glob("*_unsigned.shortcut")}
        cls.workflows = {name: plistlib.loads(data) for name, data in cls.raw.items()}

    def strict(self, actual, expected):
        self.assertIs(type(actual), type(expected))
        if type(expected) is dict:
            self.assertEqual(set(actual), set(expected))
            for key in expected:
                self.strict(actual[key], expected[key])
        elif type(expected) is list:
            self.assertEqual(len(actual), len(expected))
            for left, right in zip(actual, expected):
                self.strict(left, right)
        else:
            self.assertEqual(actual, expected)

    def workflow(self, name="references"):
        return copy.deepcopy(self.workflows[name])

    def rejection(self, workflow, code):
        with self.assertRaisesRegex(guard.WireError, code):
            guard.verify_workflow(workflow)

    def test_baseline_missing_actions_are_actual_original_errors(self):
        self.assertEqual(self.baseline["phase"], "baseline")
        self.assertEqual([r["name"] for r in self.baseline["steps"]], ["missing-get", "missing-add", "missing-post"])
        for row in self.baseline["steps"]:
            self.assertEqual(row["exitCode"], 1)
            self.assertNotIn("unsignedSHA256", row)
            stdout = (BASELINE / "originals" / (row["name"] + ".stdout.original")).read_bytes()
            stderr = (BASELINE / "originals" / (row["name"] + ".stderr.original")).read_bytes()
            self.assertEqual((sha(stdout), sha(stderr)), (row["stdoutSHA256"], row["stderrSHA256"]))
            expected = {"missing-get": "pureGetInstapaperBookmarks",
                        "missing-add": "pureAddToInstapaper", "missing-post": "purePostToTumblr"}[row["name"]]
            self.assertIn(("Error: Undefined action '" + expected + "()' (1:1)").encode(), stdout + stderr)

    def test_original_producer_and_all_selected_outcomes_are_bound(self):
        manifest = json.loads((HERE / "fixtures/cases.json").read_bytes())
        for record, root, phase in [(self.baseline, BASELINE, "baseline"), (self.candidate, ARTIFACTS, "candidate")]:
            self.assertEqual(record["status"], "EXECUTED_NEW_ORIGINAL_PURE_BATCH")
            self.assertTrue(record["inputsUnchanged"])
            self.assertEqual(record["producerBefore"], record["producerAfter"])
            self.assertEqual(record["producerBefore"]["binarySHA256"], "cb13cdbb1757783f21d81873fd2d907d6ad14ed0de5fe966ffffe7f2a8336046")
            self.assertEqual(len(record["producerBefore"]["sourceFiles"]), 112)
            self.assertEqual(record["selectedCases"], list(manifest[phase]))
            self.assertEqual(len(record["steps"]), len(manifest[phase]))
            self.assertEqual(record["nativeExecutions"], 0)
            self.assertEqual(record["signingCalls"], 0)
            for name, digest in record["inputsSHA256"].items():
                self.assertEqual(sha((root / name).read_bytes()), digest)
                self.assertEqual(sha((HERE / name).read_bytes()), digest)
            for row in record["steps"]:
                self.assertEqual(row["exitCode"], manifest[phase][row["name"]])
                self.assertFalse(row["timedOut"])
                self.assertFalse(row["processCensus"]["knownCompetingProducer"])
                for suffix in ["stdout", "stderr"]:
                    self.assertEqual(sha((root / "originals" / (row["name"] + "." + suffix + ".original")).read_bytes()), row[suffix + "SHA256"])
                artifact = root / "fixtures" / (row["name"] + "_unsigned.shortcut")
                self.assertEqual(artifact.exists(), row["exitCode"] == 0)
                if artifact.exists():
                    self.assertEqual(sha(artifact.read_bytes()), row["unsignedSHA256"])

    def test_three_native_identifiers_and_fourteen_fields_match_retained_contract(self):
        raw = (HERE / "native-contract.json").read_bytes()
        self.assertEqual(sha(raw), "419adc39d48975d26c2100d7a2f514f8834ff9e4d5992a8738e333f54e9a1129")
        native = json.loads(raw)
        self.assertEqual({a["identifier"] for a in native["actions"]}, set(guard.PROFILES))
        self.assertEqual(sum(len(a["parameters"]) for a in native["actions"]), 14)
        for action in native["actions"]:
            p = guard.PROFILES[action["identifier"]]
            self.assertEqual({v["native_key"] for v in action["parameters"]},
                             p["text"] | p["references"] | p["pickers"] | set(p["enums"]) | set(p["scalars"]))
            self.assertEqual({v["native_key"] for v in action["parameters"] if not v["optional"]}, p["required"])

    def test_literal_workflow_is_exact_full_original_graph(self):
        w = self.workflows["literals"]
        expected = [
            full_action(w, "content", "gettext", {"WFTextActionText": "תוכן 🧪"}),
            full_action(w, "bookmarks", "instapaper.get", {"WFInstapaperFolder": "ארכיון", "WFBookmarkCount": 1.5}),
            full_action(w, "added", "instapaper.add", {"WFInputURL": "https://example.invalid/מאמר", "WFInstapaperFolder": "ארכיון"}),
            full_action(w, "queued", "tumblr.post", {"WFInput": attachment(w, "content"), "WFComposeInApp": False,
                "WFBlogName": "synthetic-blog", "WFPostType": "Text", "WFPostState": "Add to Queue",
                "WFPostTitle": "כותרת", "WFPostSource": "מקור", "WFPostCaption": "כיתוב",
                "WFPostTags": "one,two", "WFPostDescription": "תיאור"}),
            full_action(w, "now", "tumblr.post", {"WFInput": attachment(w, "content"), "WFComposeInApp": False, "WFPostState": "Post Now"}),
            full_action(w, "draft", "tumblr.post", {"WFInput": attachment(w, "content"), "WFPostState": "Save as Draft"}),
            full_action(w, "privatePost", "tumblr.post", {"WFInput": attachment(w, "content"), "WFPostState": "Post Privately"}),
        ]
        self.strict(actions(w), expected)
        self.assertEqual(len(guard.verify_workflow(w)["verifiedReadingPublishingActions"]), 6)

    def test_all_eight_picker_combinations_are_exact_full_original_graph(self):
        w = self.workflows["references"]
        expected = []
        for name, value in [("content", "public synthetic content"), ("folder", "synthetic-folder"),
                            ("blog", "synthetic-blog"), ("postType", "Text"), ("state", "Save as Draft"),
                            ("title", "שלום 🧪"), ("url", "https://example.invalid/story")]:
            expected.append(full_action(w, name, "gettext", {"WFTextActionText": value}))
        expected.extend([
            full_action(w, "count", "number", {"WFNumberActionNumber": 2.5}),
            full_action(w, "compose", "number", {"WFNumberActionNumber": "0"}),
            full_action(w, "bookmarks", "instapaper.get", {"WFInstapaperFolder": attachment(w, "folder"), "WFBookmarkCount": attachment(w, "count")}),
            full_action(w, "added", "instapaper.add", {"WFInputURL": tokens(w, "url", "🧪 \ufffc + \ufffc", [3, 7]), "WFInstapaperFolder": attachment(w, "folder")}),
        ])
        for mask in range(8):
            expected.append(full_action(w, "post" + str(mask), "tumblr.post", {
                "WFInput": attachment(w, "content"), "WFComposeInApp": attachment(w, "compose"),
                "WFBlogName": attachment(w, "blog") if mask & 1 else "synthetic-blog",
                "WFPostType": attachment(w, "postType") if mask & 2 else "Text",
                "WFPostState": attachment(w, "state") if mask & 4 else "Save as Draft",
                "WFPostTitle": tokens(w, "title", "🧪 \ufffc + \ufffc", [3, 7]),
                "WFPostSource": tokens(w, "title", "\ufffc", [0]),
                "WFPostCaption": tokens(w, "title", "כיתוב \ufffc", [6]),
                "WFPostTags": tokens(w, "title", "\ufffc,\ufffc", [0, 2]),
                "WFPostDescription": tokens(w, "title", "תיאור \ufffc", [6]),
            }))
        self.strict(actions(w), expected)
        self.assertEqual(len(guard.verify_workflow(w)["verifiedReadingPublishingActions"]), 10)

    def test_optional_values_preserve_absence_empty_false_zero_negative_fraction(self):
        w = self.workflows["optional"]
        expected = [full_action(w, "content", "gettext", {"WFTextActionText": "public synthetic content"})]
        for name, value in [
            ("absent", {}), ("nilCount", {}), ("emptyFolder", {"WFInstapaperFolder": "", "WFBookmarkCount": 0}),
            ("negative", {"WFBookmarkCount": -1}), ("fraction", {"WFBookmarkCount": 1.5})]:
            expected.append(full_action(w, name, "instapaper.get", value))
        expected += [
            full_action(w, "addAbsent", "instapaper.add", {"WFInputURL": ""}),
            full_action(w, "addEmpty", "instapaper.add", {"WFInputURL": "", "WFInstapaperFolder": ""}),
            full_action(w, "postAbsent", "tumblr.post", {"WFInput": attachment(w, "content")}),
            full_action(w, "postEmpty", "tumblr.post", {"WFInput": attachment(w, "content"), "WFComposeInApp": False,
                "WFBlogName": "", "WFPostType": "", "WFPostTitle": "", "WFPostSource": "",
                "WFPostCaption": "", "WFPostTags": "", "WFPostDescription": ""}),
            full_action(w, "referencesAbsent", "tumblr.post", {"WFInput": attachment(w, "content")}),
            {"WFWorkflowActionIdentifier": PREFIX + "instapaper.get"},
        ]
        self.strict(actions(w), expected)
        self.assertEqual(len(guard.verify_workflow(w)["verifiedReadingPublishingActions"]), 11)

    def test_original_headers_and_unnamed_action_are_preserved(self):
        w = self.workflows["original-header"]
        self.strict(w["WFWorkflowInputContentItemClasses"], ["WFStringContentItem", "WFURLContentItem"])
        self.strict(w["WFWorkflowOutputContentItemClasses"], ["WFStringContentItem"])
        self.strict(w["WFWorkflowTypes"], ["MenuBar", "ActionExtension"])
        self.strict(w["WFWorkflowIcon"], {"WFWorkflowIconGlyphNumber": 59670, "WFWorkflowIconStartColor": 463140863})
        self.assertEqual(w["WFWorkflowClientVersion"], "5037.0.17")
        self.strict(actions(w), [
            full_action(w, "content", "gettext", {"WFTextActionText": "header synthetic"}),
            full_action(w, "result", "tumblr.post", {"WFInput": attachment(w, "content")}),
            {"WFWorkflowActionIdentifier": PREFIX + "instapaper.add", "WFWorkflowActionParameters": {"WFInputURL": "https://example.invalid/header"}},
        ])
        self.assertEqual(len(guard.verify_workflow(w)["verifiedReadingPublishingActions"]), 2)

    def test_all_original_reference_edges_target_earlier_unique_named_producers(self):
        counts = {}
        for case in ["literals", "references", "optional", "original-header"]:
            w = self.workflows[case]
            producers = {}
            for i, action in enumerate(actions(w)):
                p = action.get("WFWorkflowActionParameters", {})
                if "UUID" in p:
                    key = str(uuid.UUID(p["UUID"]))
                    self.assertNotIn(key, producers)
                    producers[key] = (i, p["CustomOutputName"])
            found = []
            def visit(value, consumer, path):
                if type(value) is dict:
                    if value.get("Type") == "ActionOutput":
                        self.assertEqual(set(value), {"Type", "OutputName", "OutputUUID"})
                        key = str(uuid.UUID(value["OutputUUID"]))
                        self.assertIn(key, producers)
                        index, name = producers[key]
                        self.assertLess(index, consumer)
                        self.assertEqual(name, value["OutputName"])
                        found.append((consumer, path, index, name))
                    for key, child in value.items():
                        visit(child, consumer, path + "/" + key)
                elif type(value) is list:
                    for i, child in enumerate(value):
                        visit(child, consumer, path + "/" + str(i))
            for i, action in enumerate(actions(w)):
                visit(action, i, "")
            counts[case] = len(found)
        self.assertEqual(counts, {"literals": 4, "references": 89, "optional": 3, "original-header": 1})

    def test_actual_original_unsupported_outputs_are_rejected_without_rewriting(self):
        codes = {"reject-required-nil": "missing-required-native-parameter",
                 "reject-global-content": "E_REFERENCE", "reject-mutable-content": "E_REFERENCE",
                 "reject-folder-token": "E_INPUT_ATTACHMENT", "reject-blog-token": "E_INPUT_ATTACHMENT",
                 "reject-type-token": "E_INPUT_ATTACHMENT", "reject-state-token": "E_INPUT_ATTACHMENT",
                 "reject-compose-true": "compose-in-app-true-not-lossless"}
        for name, code in codes.items():
            with self.subTest(case=name):
                raw = self.raw[name]
                with self.assertRaisesRegex(guard.WireError, code):
                    guard.verify_bytes(raw)
                self.assertEqual(raw, (ARTIFACTS / "fixtures" / (name + "_unsigned.shortcut")).read_bytes())

    def test_required_url_and_content_are_never_synthesized(self):
        for source, name, key in [("literals", "added", "WFInputURL"), ("literals", "queued", "WFInput")]:
            for state in ["absent", "null"]:
                w = self.workflow(source)
                if state == "absent":
                    del params(w, name)[key]
                    code = "missing-required-native-parameter"
                else:
                    params(w, name)[key] = None
                    code = "E_TITLE_SHAPE" if key == "WFInputURL" else "E_INPUT_ATTACHMENT"
                self.rejection(w, code)

    def test_unknown_native_keys_and_uninstantiated_definitions_are_rejected(self):
        for case, name, key in [("literals", "bookmarks", "WFFolderIdentifier"), ("literals", "added", "WFInput"),
                               ("literals", "queued", "WFTumblrAccount"), ("literals", "queued", "ValueLabel")]:
            w = self.workflow(case)
            params(w, name)[key] = "unqualified"
            self.rejection(w, "unsupported-native-parameter")

    def test_count_rejects_boolean_string_null_nonfinite_and_out_of_range(self):
        for value in [True, False, "1", None, [], float("nan"), float("inf"), -(1 << 63) - 1, 1 << 63]:
            w = self.workflow("literals")
            params(w, "bookmarks")["WFBookmarkCount"] = value
            self.rejection(w, "number-wire")
        for value in [-(1 << 63), (1 << 63) - 1, -0.0]:
            w = self.workflow("literals")
            params(w, "bookmarks")["WFBookmarkCount"] = value
            guard.verify_workflow(w)
            self.assertIs(type(params(w, "bookmarks")["WFBookmarkCount"]), type(value))

    def test_compose_literal_true_and_integer_boolean_are_not_coerced(self):
        for value, code in [(True, "compose-in-app-true-not-lossless"), (0, "boolean-wire"),
                            (1, "boolean-wire"), ("false", "boolean-wire"), (None, "boolean-wire")]:
            w = self.workflow("literals")
            params(w, "queued")["WFComposeInApp"] = value
            self.rejection(w, code)

    def test_enum_is_exact_but_reference_remains_dynamic(self):
        for value in ["post now", "", "public", "Post Now ", 0, False, None]:
            w = self.workflow("literals")
            params(w, "queued")["WFPostState"] = value
            self.rejection(w, "unsupported-enum-wire|picker-wire")
        w = self.workflow()
        # The wire guard proves identity, not a provider selection's runtime value.
        params(w, "state")["WFTextActionText"] = "unknown at runtime"
        self.assertFalse(guard.verify_workflow(w)["runtimeContentSubtypeProven"])

    def test_picker_and_ordinary_text_carriers_cannot_be_interchanged(self):
        for name, key in [("bookmarks", "WFInstapaperFolder"), ("added", "WFInstapaperFolder"),
                          ("post7", "WFBlogName"), ("post7", "WFPostType"), ("post7", "WFPostState")]:
            w = self.workflow()
            params(w, name)[key] = tokens(w, "title", "\ufffc", [0])
            self.rejection(w, "E_INPUT_ATTACHMENT")
        for name, key in [("added", "WFInputURL"), ("post7", "WFPostTitle"), ("post7", "WFPostSource"),
                          ("post7", "WFPostCaption"), ("post7", "WFPostTags"), ("post7", "WFPostDescription")]:
            w = self.workflow()
            params(w, name)[key] = attachment(w, "title")
            self.rejection(w, "E_TITLE_SHAPE")

    def test_reference_forward_self_and_missing_targets_are_rejected(self):
        for target in ["post7", "post0", None]:
            w = self.workflow()
            ref = params(w, "post0")["WFInput"]["Value"]
            if target is None:
                del params(w, "content")["UUID"]
            else:
                ref.update(reference(w, target))
            self.rejection(w, "E_REFERENCE_ORDER")

    def test_duplicate_uuid_including_case_alias_is_rejected(self):
        for uppercase in [False, True]:
            w = self.workflow()
            key = params(w, "content")["UUID"]
            params(w, "folder")["UUID"] = key.upper() if uppercase else key
            self.rejection(w, "duplicate-output-identity")

    def test_malformed_uuid_and_empty_output_names_are_rejected(self):
        for key, value, code in [("UUID", "invalid", "E_UUID"), ("UUID", 1, "E_UUID"),
                                 ("CustomOutputName", "", "output-name"), ("CustomOutputName", 1, "output-name")]:
            w = self.workflow()
            params(w, "folder")[key] = value
            self.rejection(w, code)

    def test_reference_name_global_variable_and_aggrandizements_are_rejected(self):
        for changes in [{"OutputName": "wrong"}, {"Type": "Variable"}, {"Type": "ExtensionInput"},
                        {"Aggrandizements": []}]:
            w = self.workflow()
            params(w, "post7")["WFInput"]["Value"].update(changes)
            self.rejection(w, "E_REFERENCE_NAME|E_REFERENCE")

    def test_attachment_envelope_extra_keys_and_wrong_types_are_rejected(self):
        for mutate in ["extra", "missing", "serialization", "value"]:
            w = self.workflow()
            ref = params(w, "post7")["WFInput"]
            if mutate == "extra":
                ref["Unobserved"] = True
            elif mutate == "missing":
                del ref["Value"]
            elif mutate == "serialization":
                ref["WFSerializationType"] = "WFTextTokenString"
            else:
                ref["Value"] = "content"
            self.rejection(w, "E_INPUT_ATTACHMENT|E_REFERENCE")

    def test_utf16_ranges_validate_surrogates_unclaimed_placeholders_and_links(self):
        for kind in ["surrogate", "outside", "missing", "unclaimed", "bad-name"]:
            w = self.workflow()
            body = params(w, "post7")["WFPostTitle"]["Value"]
            ranges = body["attachmentsByRange"]
            if kind == "surrogate":
                ranges["{1, 1}"] = ranges.pop("{3, 1}")
            elif kind == "outside":
                ranges["{100, 1}"] = ranges.pop("{3, 1}")
            elif kind == "missing":
                del ranges["{3, 1}"]
            elif kind == "unclaimed":
                body["string"] += "\ufffc"
            else:
                ranges["{3, 1}"]["OutputName"] = "different"
            self.rejection(w, "E_TITLE_RANGE|E_REFERENCE_NAME")

    def test_malformed_workflow_action_and_parameter_containers_are_rejected(self):
        self.rejection([], "workflow-shape")
        self.rejection({"WFWorkflowActions": {}}, "actions-shape")
        for change, code in [("action", "action-shape"), ("identifier", "action-identifier"), ("params", "parameters-shape")]:
            w = self.workflow()
            if change == "action":
                actions(w)[0] = None
            elif change == "identifier":
                actions(w)[0]["WFWorkflowActionIdentifier"] = 0
            else:
                actions(w)[0]["WFWorkflowActionParameters"] = None
            self.rejection(w, code)

    def test_other_actions_and_runtime_outcomes_remain_explicitly_unverified(self):
        w = self.workflow()
        out = guard.verify_workflow(w)
        self.assertEqual(out["unverifiedOtherActionIndices"], list(range(9)))
        self.assertFalse(out["otherActionParametersVerified"])
        self.assertFalse(out["nativeRuntimeCredit"])
        self.assertFalse(out["providerSelectionsDiscovered"])
        self.assertFalse(out["runtimeContentSubtypeProven"])
        w["WFWorkflowActions"] = actions(w)[:9]
        self.rejection(w, "no-reading-publishing-actions")

    def test_input_byte_bounds_and_invalid_plist_fail_closed(self):
        for raw in [b"invalid", b"", bytearray(b"invalid"), b"x" * (16 * 1024 * 1024 + 1)]:
            with self.assertRaises(guard.WireError):
                guard.verify_bytes(raw)

    def test_verification_preserves_all_original_bytes_and_in_memory_values(self):
        for name in ["literals", "references", "optional", "original-header"]:
            raw = self.raw[name]
            w = self.workflow(name)
            before = copy.deepcopy(w)
            guard.verify_workflow(w)
            guard.verify_bytes(raw)
            self.strict(w, before)
            self.assertEqual(raw, (ARTIFACTS / "fixtures" / (name + "_unsigned.shortcut")).read_bytes())


class RecordingResult(unittest.TextTestResult):
    def __init__(self, *args, **kwargs):
        super().__init__(*args, **kwargs)
        self.events = []
    def addSuccess(self, test):
        super().addSuccess(test)
        self.events.append({"test": test.id(), "status": "PASS"})
    def addFailure(self, test, err):
        super().addFailure(test, err)
        self.events.append({"test": test.id(), "status": "FAIL", "detail": self._exc_info_to_string(err, test)})
    def addError(self, test, err):
        super().addError(test, err)
        self.events.append({"test": test.id(), "status": "ERROR", "detail": self._exc_info_to_string(err, test)})


def main():
    global ARTIFACTS, BASELINE, REPORT
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--artifacts", type=Path, required=True)
    parser.add_argument("--baseline", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    parser.add_argument("--methods", nargs="+")
    args = parser.parse_args()
    ARTIFACTS, BASELINE, REPORT = args.artifacts, args.baseline, args.report
    if REPORT.exists() or REPORT.is_symlink():
        raise ValueError("Preserve existing test receipts; use a fresh report")
    names = unittest.defaultTestLoader.getTestCaseNames(RetainedOriginalTests)
    if args.methods:
        if len(set(args.methods)) != len(args.methods) or not set(args.methods) <= set(names):
            raise ValueError("Select distinct real test methods")
        names = args.methods
    suite = unittest.TestSuite(RetainedOriginalTests(name) for name in names)
    result = unittest.TextTestRunner(verbosity=2, resultclass=RecordingResult).run(suite)
    data = {"schema": "pure-reading-publishing-retained-artifact-tests/1",
            "testsRun": result.testsRun, "successful": result.wasSuccessful(), "events": result.events,
            "compilerInvocations": 0, "nativeExecutions": 0, "providerExecutions": 0,
            "sourceTestSHA256": sha(Path(__file__).read_bytes())}
    REPORT.write_text(json.dumps(data, indent=2, sort_keys=True) + "\n")
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    raise SystemExit(main())
