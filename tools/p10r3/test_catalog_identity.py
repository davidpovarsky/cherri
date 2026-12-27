"""Causal controls for source-bound catalog identity and evidence counts."""
import copy
import importlib.util
import pathlib
import tempfile
import unittest
from unittest import mock

SPEC = importlib.util.spec_from_file_location("catalog_identity_subject", pathlib.Path(__file__).with_name("generate_catalog_and_pack_ledgers.py"))
subject = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(subject)


class CurrentCatalogIdentityTests(unittest.TestCase):
    def setUp(self):
        self.rows = [
            {"name": "syntheticAction", "shortcutIdentifier": "example.synthetic.action", "compilerConstruct": False},
            {"name": "syntheticConstruct", "shortcutIdentifier": "example.synthetic.construct", "compilerConstruct": True},
        ]
        self.expected = subject.catalog_identity_index(self.rows, "independent source fixture")

    def test_complete_identity_and_legitimate_cli_omission(self):
        self.assertEqual(subject.require_catalog_identities(list(reversed(self.rows)), self.expected, "reordered"), self.expected)
        row = {"name": "emptyNativeIdentifier"}
        self.assertEqual(subject.catalog_identity_index([row], "CLI", allow_omitted_identity=True),
                         {"emptyNativeIdentifier": {"shortcutIdentifier": "", "compilerConstruct": False}})
        with self.assertRaises(ValueError):
            subject.catalog_identity_index([row], "execution")

    def test_equal_count_and_membership_corruption_is_rejected(self):
        mutants = {}
        for field, value in (("name", "foreignName"), ("shortcutIdentifier", "wrong.identifier"), ("compilerConstruct", True)):
            rows = copy.deepcopy(self.rows)
            rows[0][field] = value
            mutants["changed_" + field] = rows
        mutants["duplicate_name_same_total"] = [self.rows[0], self.rows[0]]
        mutants["missing"] = self.rows[:1]
        mutants["extra"] = self.rows + [{"name": "extra", "shortcutIdentifier": "", "compilerConstruct": False}]
        mutants["empty"] = []
        for name, rows in mutants.items():
            with self.subTest(name=name), self.assertRaises(ValueError):
                subject.require_catalog_identities(rows, self.expected, "corrupted fixture")

    def test_explicit_invalid_identity_values_are_not_cli_omission(self):
        for field, values in (("name", [None, "", 1]), ("shortcutIdentifier", [None, 7]),
                              ("compilerConstruct", [None, "false", 0, 1])):
            for value in values:
                rows = copy.deepcopy(self.rows)
                rows[0][field] = value
                with self.subTest(field=field, value=value), self.assertRaises(ValueError):
                    subject.catalog_identity_index(rows, "CLI", allow_omitted_identity=True)
        with self.assertRaises(ValueError):
            subject.require_catalog_identities(self.rows, {}, "missing independent authority")

    def execution(self):
        flags = {"legacySupported": "legacyPassCount", "v2Supported": "v2PassCount",
                 "plistIdentifierVerified": "plistIdentifierPassCount", "parameterContractVerified": "parameterContractPassCount",
                 "decompileSupported": "decompilePassCount", "roundTripVerified": "roundTripPassCount",
                 "structuralRoundTripPass": "structuralRoundTripCount"}
        entries = copy.deepcopy(self.rows)
        for row in entries:
            row.update({flag: True for flag in flags})
            row.update(nativeSpecimenParityStatus="NEEDS_EVIDENCE", appleRuntimeExecutedStatus="BLOCKED_DEVICE")
        return {"entries": entries, "totalCatalogEntries": 2, "callableCount": 1, "constructCount": 1,
                **{counter: 2 for counter in flags.values()}, "nativeSpecimenParityCount": 0,
                "appleRuntimeExecutedCount": 0}

    def test_execution_requires_actual_identity_and_truthful_counters(self):
        report = self.execution()
        self.assertEqual(set(subject.validate_execution_catalog(report, self.expected)), set(self.expected))
        mutations = {
            "total": lambda x: x.update(totalCatalogEntries=505),
            "kinds": lambda x: x.update(constructCount=0),
            "inflated_compile": lambda x: x.update(legacyPassCount=3),
            "inflated_native": lambda x: x.update(appleRuntimeExecutedCount=2),
            "truthy_string": lambda x: x["entries"][0].update(legacySupported="false"),
            "stale_identifier": lambda x: x["entries"][0].update(shortcutIdentifier="prior.source"),
            "boolean_count": lambda x: x.update(callableCount=True),
            "duplicate": lambda x: x["entries"].__setitem__(1, copy.deepcopy(x["entries"][0])),
        }
        for name, mutate in mutations.items():
            damaged = copy.deepcopy(report)
            mutate(damaged)
            with self.subTest(name=name), self.assertRaises(ValueError):
                subject.validate_execution_catalog(damaged, self.expected)

    def matrix(self):
        flags = {"legacySupported": "legacySupportedCount", "v2Supported": "v2SupportedCount",
                 "plistIdentifierVerified": "plistIdentifierVerifiedCount", "parameterContractVerified": "parameterContractVerifiedCount",
                 "decompileSupported": "decompileSupportedCount", "roundTripVerified": "roundTripVerifiedCount",
                 "structuralRoundTripPass": "structuralRoundTripVerifiedCount",
                 "pureOriginalSupported": "pureOriginalSupportedCount", "purePlusPackSupported": "purePlusPackSupportedCount"}
        entries = copy.deepcopy(self.rows)
        for row in entries:
            row["cherriName"] = row.pop("name")
            row["entryKind"] = "compilerConstruct" if row["compilerConstruct"] else "action"
            row.update({flag: True for flag in flags})
            row.update(nativeSpecimenParityStatus="NEEDS_EVIDENCE", appleRuntimeExecutedStatus="BLOCKED_DEVICE",
                       packSupportKind="PURE_ORIGINAL")
        summary = {"totalEntries": 2, "totalCatalogEntries": 2, "callableActions": 1, "compilerConstructs": 1,
                   **{counter: 2 for counter in flags.values()}, "nativeSpecimenParityCount": 0,
                   "needsEvidenceCount": 2, "appleRuntimeExecutedCount": 0, "blockedDeviceCount": 2,
                   "p10OnlyGoRequiredCount": 0, "requiresAppIntentDescriptorCount": 0}
        return {"entries": entries, "totalCatalogEntries": 2, "summary": summary}

    def test_matrix_counts_are_bound_to_source_and_actual_rows(self):
        matrix = self.matrix()
        subject.validate_matrix_catalog_counts(matrix, self.expected)
        mutations = {
            "historical_total": lambda x: x.update(totalCatalogEntries=505),
            "summary_total": lambda x: x["summary"].update(totalEntries=505),
            "wrong_construct_total": lambda x: x["summary"].update(compilerConstructs=0),
            "wrong_kind": lambda x: x["entries"][0].update(entryKind="compilerConstruct"),
            "false_runtime_claim": lambda x: x["summary"].update(appleRuntimeExecutedCount=2),
            "wrong_pure_count": lambda x: x["summary"].update(pureOriginalSupportedCount=1),
            "same_total_wrong_identifier": lambda x: x["entries"][0].update(shortcutIdentifier="prior.source"),
            "null_compile": lambda x: x["entries"][0].update(v2Supported=None),
        }
        for name, mutate in mutations.items():
            damaged = copy.deepcopy(matrix)
            mutate(damaged)
            with self.subTest(name=name), self.assertRaises(ValueError):
                subject.validate_matrix_catalog_counts(damaged, self.expected)

    def test_exact_source_locations_include_constructor_entries(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            (root / "actions").mkdir()
            (root / "actions_std.go").write_text('var source = map[string]*actionDefinition{\n\t"literal": {\n\t"findPlaces": newFindPlacesAction(),\n\t"getOnScreenContext": newOnScreenContextAction(),\n}\n')
            (root / "raw_actions.go").write_text('actions["rawAction"] = definition\n')
            (root / "actions_catalog.go").write_text('\t\tName: "syntheticConstruct",\n')
            templates = root / "internal/shortcuttemplates"
            templates.mkdir(parents=True)
            (templates / "catalog.json").write_text('[{\n    "name": "embedded",\n    "parameters": [{"name": "nested"}]}]')
            (root / "official_actions.json").write_text('{"actions": {\n    "official": {\n}}}')
            with mock.patch.object(subject, "REPO_ROOT", root):
                actual = subject.locate_exact_action_sources()
            self.assertEqual(actual["embedded"], ("internal/shortcuttemplates/catalog.json", 2))
            self.assertEqual(actual["official"], ("official_actions.json", 2))
            self.assertNotIn("nested", actual)
            self.assertEqual(actual["literal"], ("actions_std.go", 2))
            self.assertEqual(actual["findPlaces"], ("actions_std.go", 3))
            self.assertEqual(actual["getOnScreenContext"], ("actions_std.go", 4))
            self.assertEqual(actual["rawAction"], ("raw_actions.go", 1))
            self.assertEqual(actual["syntheticConstruct"], ("actions_catalog.go", 1))


    def test_adapter_source_locations_use_only_real_after_literals(self):
        lines = [
            "package main",
            "var standardActionSourcePatches = map[string][]standardActionSourcePatch{",
            '\t"actions/example.cherri": {',
            "\t\t{",
            "\t\t\tbefore: `action 'old' renamed()",
            "action 'removed' onlyBefore()",
            "`,",
            "\t\t\tafter: `action 'new' renamed()",
            "action 'extra' newAction()",
            "action toggleSet 'toggle' Mode 'Enabled'(bool enabled)",
            "`,",
            "\t\t},",
            "\t},",
            "}",
        ]
        with tempfile.TemporaryDirectory() as directory:
            path = pathlib.Path(directory) / "standard_action_source_adapter.go"
            path.write_text("\n".join(lines) + "\n")
            actual = subject.locate_standard_action_adapter_sources(path)
        self.assertEqual(actual, {"renamed": (path.name, 8), "newAction": (path.name, 9),
                                  "setMode": (path.name, 10), "toggleMode": (path.name, 10)})
        self.assertNotIn("onlyBefore", actual)

    def test_malformed_adapter_source_cannot_invent_locations(self):
        with tempfile.TemporaryDirectory() as directory:
            path = pathlib.Path(directory) / "standard_action_source_adapter.go"
            self.assertEqual(subject.locate_standard_action_adapter_sources(path), {})
            for source in ("package main\n", 'var standardActionSourcePatches = map[string][]standardActionSourcePatch{\n\tafter: "not a raw declaration literal",\n}\n'):
                path.write_text(source)
                with self.subTest(source=source), self.assertRaises(ValueError):
                    subject.locate_standard_action_adapter_sources(path)

    def test_adapter_enum_braces_do_not_end_go_patch_map(self):
        lines = [
            "package main",
            "var standardActionSourcePatches = map[string][]standardActionSourcePatch{",
            '\t"actions/brace}key.cherri": {',
            "\t\t// } is a comment, not the map boundary",
            "\t\t{",
            "\t\t\tbefore: `enum OldMode {",
            "    'Old',",
            "}",
            "action 'old' beforeOnly()",
            "`,",
            "\t\t\tafter: `enum NewMode {",
            "    'New',",
            "}",
            "action 'new' fromEnum()",
            "`,",
            "\t\t},",
            "\t\t/* } remains inside the comment */",
            "\t\t{",
            "\t\t\tbefore: `action 'old.later' later()`,",
            "\t\t\tafter: `action 'new.later' later()`,",
            "\t\t},",
            "\t},",
            "}",
        ]
        with tempfile.TemporaryDirectory() as directory:
            path = pathlib.Path(directory) / "standard_action_source_adapter.go"
            path.write_text("\n".join(lines) + "\n")
            actual = subject.locate_standard_action_adapter_sources(path)
            self.assertEqual(actual, {"fromEnum": (path.name, 14), "later": (path.name, 20)})
            self.assertNotIn("beforeOnly", actual)
            for malformed in ("\n".join(lines[:-1]) + "\n",
                              "\n".join(lines[:14]) + "\n",
                              "\n".join(lines[:17]) + "\n\t\t/* unterminated }"):
                path.write_text(malformed)
                with self.subTest(source=malformed), self.assertRaisesRegex(ValueError, "STANDARD_ACTION_ADAPTER_SOURCE_MAP"):
                    subject.locate_standard_action_adapter_sources(path)


    def test_current_effective_actions_point_to_real_adapter_definitions(self):
        actual = subject.locate_exact_action_sources()
        adapter = subject.REPO_ROOT / "standard_action_source_adapter.go"
        lines = adapter.read_text(encoding="utf-8").splitlines()
        names = {"openRemindersList": "openRemindersList(", "addEvent": "addEvent(",
                 "importAudioFiles": "importAudioFiles(", "getiTunesArtistDetail": "getiTunesArtistDetail(",
                 "getiTunesProductDetail": "getiTunesProductDetail(", "followPodcast": "followPodcast(",
                 "postToSharedAlbum": "postToSharedAlbum(", "switchWallpaper": "switchWallpaper(",
                 "setAlwaysOnDisplay": "AlwaysOnDisplay 'OnValue'(",
                 "toggleAlwaysOnDisplay": "AlwaysOnDisplay 'OnValue'("}
        for name, definition in names.items():
            with self.subTest(name=name):
                source, line = actual[name]
                self.assertEqual(source, adapter.name)
                self.assertGreater(line, 0)
                self.assertIn(definition, lines[line - 1])
                self.assertNotIn("before:", lines[line - 1])
        for name in ("makeShortcut", "searchVoiceMemos"):
            self.assertEqual(actual[name][0], "actions_std.go")


if __name__ == "__main__":
    unittest.main()
