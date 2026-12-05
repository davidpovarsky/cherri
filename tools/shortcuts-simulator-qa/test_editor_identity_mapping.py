"""Identity-based Inspector alignment never uses labels as an occurrence key."""
import copy
import json
import plistlib
import subprocess
import sys
import tempfile
from pathlib import Path
import unittest

from editor_inspector import digest, inspect
from test_editor_inspector import specimen


class EditorIdentityMappingTests(unittest.TestCase):
    def result(self, source):
        before = copy.deepcopy(source)
        observed, report = inspect(*source, "qa-unit-v2", "run-1", "source-sha")
        self.assertEqual(source, before)
        return observed, report

    def remove_card(self, source, position):
        ids = {position * 2 + 1, position * 2 + 2}
        source[1][:] = [node for node in source[1] if node["nodeIndex"] not in ids]

    def extra_first_card(self, source, keep_uuid=True):
        card = copy.deepcopy(source[1][1])
        value = copy.deepcopy(source[1][2])
        card.update(nodeIndex=101, identifierDigest=digest("extra-container"))
        card["frame"].update(y=5, height=40)
        card["nativeUUIDDigests"] = [digest("unrelated-extra-action")] if keep_uuid else []
        value.update(nodeIndex=102, parentIndex=101, value="extra")
        value["frame"].update(y=10, height=20)
        source[1].extend([card, value])

    def test_missing_first_card_preserves_later_identity_and_parameter_evidence(self):
        source = specimen(("missing", "second", "third"))
        self.remove_card(source, 0)
        observed, report = self.result(source)
        self.assertEqual([r["status"] for r in report["actions"]], ["NOT_FOUND", "MATCH", "MATCH"])
        self.assertEqual([r["observedIndex"] for r in report["actions"]], [None, 0, 1])
        self.assertEqual(report["actions"][1]["visibleParameters"][0]["valueEvidence"][0]["nodeId"], "p1:n4")
        self.assertEqual(report["identityMapping"]["unboundSourceIndices"], [0])
        self.assertEqual(report["identityMapping"]["orderConflictingSourceIndices"], [])
        self.assertEqual(len(observed["cards"]), 2)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertIn("ACTION_COUNT_MISMATCH", report["issues"])

    def test_extra_first_card_does_not_shift_other_values_or_disappear(self):
        source = specimen(("first", "second", "third"))
        self.extra_first_card(source)
        observed, report = self.result(source)
        self.assertEqual([r["status"] for r in report["actions"]], ["MATCH"] * 3)
        self.assertEqual([r["observedIndex"] for r in report["actions"]], [1, 2, 3])
        self.assertEqual(report["identityMapping"]["unboundObservedIndices"], [0])
        self.assertEqual(len(observed["cards"]), 4)
        self.assertNotEqual(report["status"], "PASS")

    def test_reordered_identified_actions_are_bound_but_still_mismatch(self):
        source = specimen(("first", "second", "third"))
        source[0]["WFWorkflowActions"][0:2] = reversed(source[0]["WFWorkflowActions"][0:2])
        _, report = self.result(source)
        self.assertEqual([r["status"] for r in report["actions"]], ["MISMATCH", "MISMATCH", "MATCH"])
        self.assertEqual([r["observedIndex"] for r in report["actions"]], [1, 0, 2])
        self.assertEqual(report["identityMapping"]["orderConflictingSourceIndices"], [0, 1])
        self.assertIn("ACTION_IDENTITY_ORDER_MISMATCH", report["issues"])
        self.assertEqual(report["actions"][0]["observedTexts"], ["second"])

    def test_native_kind_fallback_requires_observed_uniqueness_too(self):
        source = specimen(("only",))
        for node in source[1]:
            node.pop("nativeUUIDDigests", None)
        self.extra_first_card(source, keep_uuid=False)
        _, report = self.result(source)
        self.assertNotEqual(report["actions"][0]["status"], "MATCH")
        self.assertEqual(report["identityMapping"]["boundCount"], 0)

    def test_unique_kind_without_any_uuid_still_binds(self):
        source = specimen(("only",))
        for node in source[1]:
            node.pop("nativeUUIDDigests", None)
        _, report = self.result(source)
        self.assertEqual(report["status"], "PASS")
        self.assertEqual(report["identityMapping"]["bindings"][0]["basis"], "UNIQUE_NATIVE_IDENTIFIER")

    def test_duplicate_expected_uuid_cannot_fall_back_to_kind(self):
        source = specimen(("a", "b"))
        source[0]["WFWorkflowActions"][1]["WFWorkflowActionParameters"]["UUID"] = source[0]["WFWorkflowActions"][0]["WFWorkflowActionParameters"]["UUID"]
        _, report = self.result(source)
        self.assertEqual(report["identityMapping"]["boundCount"], 0)
        self.assertTrue(all(row["status"] != "MATCH" for row in report["actions"]))
        self.assertIn("DUPLICATE_EXPECTED_NATIVE_UUID", report["issues"])

    def test_duplicate_observed_uuid_does_not_choose_first_card(self):
        source = specimen(("a", "b"))
        source[1][3]["nativeUUIDDigests"] = list(source[1][1]["nativeUUIDDigests"])
        _, report = self.result(source)
        self.assertEqual(report["identityMapping"]["boundCount"], 0)
        self.assertEqual(report["identityMapping"]["bindings"][0]["candidateObservedIndices"], [0, 1])
        self.assertTrue(all(row["status"] != "MATCH" for row in report["actions"]))

    def test_multi_uuid_card_blocks_every_affected_identity(self):
        source = specimen(("a", "b"))
        source[1][1]["nativeUUIDDigests"].extend(source[1][3]["nativeUUIDDigests"])
        _, report = self.result(source)
        self.assertEqual(report["identityMapping"]["boundCount"], 0)
        self.assertEqual([row["status"] for row in report["actions"]], ["AMBIGUOUS", "AMBIGUOUS"])

    def test_observed_kind_conflict_cannot_be_overridden_by_uuid(self):
        source = specimen(("a",))
        source[1][2]["nativeActionIdentifier"] = "is.workflow.actions.number"
        _, report = self.result(source)
        self.assertEqual(report["identityMapping"]["boundCount"], 0)
        self.assertEqual(report["actions"][0]["status"], "AMBIGUOUS")
        self.assertTrue(all(v["status"] != "MATCH" for v in report["actions"][0]["visibleParameters"]))

    def test_contradictory_uuid_cannot_fall_back_to_unique_kind(self):
        source = specimen(("a",))
        source[1][1]["nativeUUIDDigests"] = [digest("wrong-instance")]
        _, report = self.result(source)
        self.assertEqual(report["identityMapping"]["boundCount"], 0)
        self.assertEqual(report["actions"][0]["status"], "MISMATCH")

    def test_unknown_identity_never_matches_by_equal_text_or_geometry(self):
        source = specimen(("same", "same"))
        for node in source[1]:
            node.pop("nativeActionIdentifier", None)
            node.pop("nativeUUIDDigests", None)
        _, report = self.result(source)
        self.assertEqual(report["identityMapping"]["boundCount"], 0)
        self.assertEqual([row["status"] for row in report["actions"]], ["AX_UNEXPOSED"] * 2)
        self.assertTrue(all(row["identityMapping"]["basis"] == "NONE" for row in report["actions"]))

    def test_repeated_kind_without_instance_identity_remains_unbound(self):
        source = specimen(("a", "b"))
        for node in source[1]:
            node.pop("nativeUUIDDigests", None)
        _, report = self.result(source)
        self.assertEqual(report["identityMapping"]["boundCount"], 0)
        self.assertNotEqual(report["status"], "PASS")

    def test_partial_capture_is_not_promoted_by_correct_identity(self):
        source = specimen(("a",))
        source[1][1]["frame"].update(y=-10, height=150)
        _, report = self.result(source)
        self.assertEqual(report["identityMapping"]["boundCount"], 1)
        self.assertEqual(report["actions"][0]["status"], "HIDDEN")
        self.assertNotEqual(report["status"], "PASS")

    def test_stale_run_cannot_be_promoted_by_complete_identity_mapping(self):
        source = specimen(("a", "b"))
        source[2]["runId"] = "other"
        _, report = self.result(source)
        self.assertEqual(report["identityMapping"]["boundCount"], 2)
        self.assertEqual(report["status"], "NEEDS_REVIEW")
        self.assertIn("AX_RUN_ID_UNVERIFIED", report["issues"])

    def test_unbound_diagnostic_position_cannot_reuse_a_bound_card(self):
        source = specimen(("missing", "second"))
        self.remove_card(source, 0)
        _, report = self.result(source)
        self.assertIsNone(report["actions"][0]["observedIndex"])
        self.assertEqual(report["actions"][0]["evidence"], [])
        self.assertEqual(report["actions"][1]["observedIndex"], 0)
        self.assertEqual(report["identityMapping"]["observations"][0]["sourceIndex"], 1)

    def test_same_count_substitution_remains_incomplete(self):
        source = specimen(("first", "second"))
        self.remove_card(source, 0)
        self.extra_first_card(source)
        _, report = self.result(source)
        self.assertNotEqual(report["status"], "PASS")
        self.assertEqual(report["identityMapping"]["unboundSourceIndices"], [0])
        self.assertEqual(report["identityMapping"]["unboundObservedIndices"], [0])
        self.assertEqual(report["actions"][1]["status"], "MATCH")

    def test_native_expected_tree_remains_distinct_from_observation_mapping(self):
        _, report = self.result(specimen(("שָׁלוֹם 😀", "שָׁלוֹם 😀")))
        tree = report["expectedNativeStructure"]
        self.assertEqual((tree["basis"], tree["uiEvidence"]), ("COMPILED_PLIST", "NOT_OBSERVED"))
        mapping = report["identityMapping"]
        self.assertEqual(mapping["basis"], "EXPOSED_AX_NATIVE_IDENTITY")
        self.assertEqual(mapping["boundCount"], 2)
        self.assertEqual(json.loads(json.dumps(mapping)), mapping)

    def test_actual_legacy_ax_fixture_does_not_gain_invented_identity(self):
        path = Path(__file__).with_name("testdata") / "legacy-ax-groups-44238251950.json"
        fixture = json.loads(path.read_text())
        native = [{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
                   "WFWorkflowActionParameters": {"UUID": str(i), "WFTextActionText": str(i)}} for i in range(10)]
        original = copy.deepcopy(fixture)
        observed, report = inspect({"WFWorkflowActions": native}, fixture["nodes"], fixture["coverage"],
            "qa-functional-legacy", fixture["coverage"]["runId"], fixture["compilerSha"])
        self.assertEqual(fixture, original)
        self.assertEqual(observed["observedCardCount"], 10)
        self.assertEqual(report["identityMapping"]["boundCount"], 0)
        self.assertEqual(report["summary"]["matched"], 0)
        self.assertNotEqual(report["status"], "PASS")


    def cli_result(self, source):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            (root / "input.plist").write_bytes(plistlib.dumps(source[0]))
            (root / "tree.json").write_text(json.dumps(source[1]))
            (root / "coverage.json").write_text(json.dumps(source[2]))
            command = [sys.executable, str(Path(__file__).with_name("editor_inspector.py")),
                       "--plist", str(root / "input.plist"), "--tree", str(root / "tree.json"),
                       "--coverage", str(root / "coverage.json"), "--fixture", "qa-unit-v2",
                       "--run-id", "run-1", "--source-sha", "source-sha", "--out-dir", str(root / "out")]
            result = subprocess.run(command, capture_output=True, text=True, timeout=10)
            self.assertEqual(result.stderr, "")
            files = {path.name: path.read_text() for path in (root / "out").iterdir()}
            self.assertEqual(set(files), {"editor-actions.json", "editor-comparison.json", "editor-report.md"})
            return result.returncode, json.loads(files["editor-comparison.json"]), files["editor-report.md"]

    def test_cli_writes_identity_alignment_and_keeps_missing_card_exit_two(self):
        source = specimen(("missing", "retained"))
        self.remove_card(source, 0)
        code, comparison, markdown = self.cli_result(source)
        self.assertEqual(code, 2)
        self.assertEqual(comparison["identityMapping"]["boundCount"], 1)
        self.assertEqual(comparison["actions"][1]["observedIndex"], 0)
        self.assertIn("| 1 | 0 | IDENTITY_BOUND |", markdown)
        self.assertIn("| 0 | — | NONE |", markdown)
        self.assertIn("Bound occurrence identities: 1", markdown)

    def test_cli_accepts_complete_independent_identity_and_value_evidence(self):
        code, comparison, markdown = self.cli_result(specimen(("retained",)))
        self.assertEqual(code, 0)
        self.assertEqual(comparison["status"], "PASS")
        self.assertIn("Unbound AX observation indices: [].", markdown)

if __name__ == "__main__":
    unittest.main()
