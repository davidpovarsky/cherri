"""Source/profile negatives only; these controls confer no native authority."""
from __future__ import annotations

import ast
import copy
import hashlib
import json
from pathlib import Path
import unittest
from unittest import mock

import native_complete_supplement_fixtures as supplement
from native_go_fixture_stream import FixtureRejected


class SupplementAuthorityProfileTests(unittest.TestCase):
    def setUp(self):
        self.root = Path(supplement.__file__).resolve().parents[2]
        self.value = {
            "schema": supplement.EXPORT_SCHEMA,
            "sourceAuthorityProfile": supplement.AUTHORITY_PROFILE,
            "sourceAuthorities": copy.deepcopy(supplement.AUTHORITIES),
        }

    def test_current_profile_preserves_the_complete_historical_authority_map(self):
        supplement.validate_authority_profile(self.value)
        self.assertEqual(self.value["schema"], "cherri-native-complete-supplement-fixture/2")
        self.assertEqual(self.value["sourceAuthorityProfile"], "cherri-native-supplement-typed-comparisons/1")
        self.assertEqual(supplement.TYPED_FIELDS_AUTHORITY_PROFILE, "cherri-native-supplement-typed-fields/1")
        self.assertEqual(supplement.ANALYSIS_WARNINGS_AUTHORITY_PROFILE, "cherri-native-supplement-analysis-warnings/1")
        self.assertEqual(supplement.NAVIGATION_DEBUG_AUTHORITY_PROFILE, "cherri-native-supplement-navigation-debug/1")
        self.assertEqual(supplement.VISUAL_SOURCE_MAPS_AUTHORITY_PROFILE,
                         "cherri-native-supplement-visual-source-maps/1")
        self.assertEqual(supplement.SOURCE_SYMBOLS_AUTHORITY_PROFILE,
                         "cherri-native-supplement-source-symbols/1")
        self.assertEqual(supplement.TRIGGER_INPUT_AUTHORITY_PROFILE,
                         "cherri-native-supplement-trigger-input/1")
        self.assertEqual(len(supplement.HISTORICAL_AUTHORITIES), 16)
        self.assertEqual(supplement.HISTORICAL_AUTHORITIES["language_emit_adapter.go"],
                         "3d5b6845843e352322cc3849d751ba3292943c597b436ce25e5dbcd905e2e4b9")
        trigger = copy.deepcopy(supplement.HISTORICAL_AUTHORITIES)
        trigger["language_emit_adapter.go"] = "4b94b127c5c6544325fa71fa90dc1d154642fdc49882fc41ee9363687bcc5ab7"
        self.assertEqual(supplement.TRIGGER_INPUT_AUTHORITIES, trigger)
        source_symbols = copy.deepcopy(trigger)
        source_symbols["build_profile.go"] = "5c7b65dd3ef50a3be1e3f375eb1858d02d1b12a09f223ef574b97654ee08bf7e"
        source_symbols["language_emit_adapter.go"] = "f42cdf1c287bd646575c5852c170f0c5aebe57885e70c9fcfa8246ffa8b48d30"
        self.assertEqual(supplement.SOURCE_SYMBOLS_AUTHORITIES, source_symbols)
        visual = copy.deepcopy(source_symbols)
        visual["build_profile.go"] = "a4d1dc041679d9982b60bc05e27ee2f9bb75a6bee2fcfe3dc7b44db666cdda1c"
        visual["language_emit_adapter.go"] = "07e0e167efc2ddebc050b27d5ea328d111301651632eab5da1fbb6271481358d"
        self.assertEqual(supplement.VISUAL_SOURCE_MAPS_AUTHORITIES, visual)
        navigation = copy.deepcopy(visual)
        navigation["build_profile.go"] = "63b692e481464e5957087ccc38ca02e436c7d1aee8895547a407743eaec298be"
        navigation["language_emit_adapter.go"] = "433a739e41d252879cb88eb567e280956a0e3b592dedf476a9565b9c634647fc"
        self.assertEqual(supplement.NAVIGATION_DEBUG_AUTHORITIES, navigation)
        current = copy.deepcopy(navigation)
        current["build_profile.go"] = "0148383e4ef2c330e3f0ca862b421e0bf8f661c172a91f76cc7fb528590e5f4d"
        current["language_emit_adapter.go"] = "27b2e6b69c5e120520edf7a7bb371d973a48f0746d17810d6550a2cff6f6a83e"
        self.assertEqual(supplement.ANALYSIS_WARNINGS_AUTHORITIES, current)
        current = copy.deepcopy(current)
        current["p15_typed_capture_acceptance_test.go"] = "631a531908031bdb6d4fa954a2f8199241e8e5cb0c10892c373420fc32b2fef6"
        self.assertEqual(supplement.TYPED_FIELDS_AUTHORITIES, current)
        current["language_emit_adapter.go"] = "ad55fcc92d9c4640e546b9d528188cf702e54171b9ba6ed9169efc8052a56e33"
        current["p15_combined_value_blocks_test.go"] = "f961a6f6d46a3595bad951a8637574dc7014c1e3f73b2e2b62ca44e3b6033ba9"
        current["p15_function_transport_strict_oracle_test.go"] = "b52e15d1a82f5a3fe62b9a41743dff874d3a2261edc37e1367e69e88b2a613d7"
        self.assertEqual(supplement.AUTHORITIES, current)
        differences = {key for key in supplement.HISTORICAL_AUTHORITIES
                       if supplement.HISTORICAL_AUTHORITIES[key] != supplement.AUTHORITIES[key]}
        self.assertEqual(differences, {"build_profile.go", "language_emit_adapter.go", "p15_typed_capture_acceptance_test.go",
                                       "p15_combined_value_blocks_test.go", "p15_function_transport_strict_oracle_test.go"})
        self.assertEqual(set(supplement.HISTORICAL_AUTHORITIES), set(supplement.AUTHORITIES))
        self.assertIsNot(supplement.HISTORICAL_AUTHORITIES, supplement.TRIGGER_INPUT_AUTHORITIES)
        self.assertIsNot(supplement.TRIGGER_INPUT_AUTHORITIES, supplement.AUTHORITIES)
        self.assertIsNot(supplement.HISTORICAL_AUTHORITIES, supplement.AUTHORITIES)
        self.assertIsNot(supplement.TRIGGER_INPUT_AUTHORITIES, supplement.SOURCE_SYMBOLS_AUTHORITIES)
        self.assertIsNot(supplement.SOURCE_SYMBOLS_AUTHORITIES, supplement.AUTHORITIES)
        self.assertEqual({path for path in source_symbols if source_symbols[path] != supplement.ANALYSIS_WARNINGS_AUTHORITIES[path]},
                         {"build_profile.go", "language_emit_adapter.go"})

    def test_previous_trigger_input_records_cannot_be_relabelled_as_current(self):
        previous = {
            "schema": supplement.EXPORT_SCHEMA,
            "sourceAuthorityProfile": supplement.TRIGGER_INPUT_AUTHORITY_PROFILE,
            "sourceAuthorities": copy.deepcopy(supplement.TRIGGER_INPUT_AUTHORITIES),
        }
        variants = {"unchanged_previous_record": previous}
        profile_only = copy.deepcopy(previous)
        profile_only["sourceAuthorityProfile"] = supplement.AUTHORITY_PROFILE
        variants["current_profile_on_previous_bytes"] = profile_only
        map_only = copy.deepcopy(previous)
        map_only["sourceAuthorities"] = copy.deepcopy(supplement.AUTHORITIES)
        variants["previous_profile_on_current_bytes"] = map_only
        for label, value in variants.items():
            with self.subTest(record=label):
                before = json.dumps(value, sort_keys=True)
                with self.assertRaisesRegex(FixtureRejected, "SUPPLEMENT_SOURCE_AUTHORITY_PROFILE"):
                    supplement.validate_authority_profile(value)
                self.assertEqual(json.dumps(value, sort_keys=True), before)

    def test_previous_source_symbols_records_cannot_be_relabelled_as_current(self):
        previous = {
            "schema": supplement.EXPORT_SCHEMA,
            "sourceAuthorityProfile": supplement.SOURCE_SYMBOLS_AUTHORITY_PROFILE,
            "sourceAuthorities": copy.deepcopy(supplement.SOURCE_SYMBOLS_AUTHORITIES),
        }
        variants = {"unchanged_previous_record": previous}
        profile_only = copy.deepcopy(previous)
        profile_only["sourceAuthorityProfile"] = supplement.AUTHORITY_PROFILE
        variants["current_profile_on_previous_bytes"] = profile_only
        map_only = copy.deepcopy(previous)
        map_only["sourceAuthorities"] = copy.deepcopy(supplement.AUTHORITIES)
        variants["previous_profile_on_current_bytes"] = map_only
        for label, value in variants.items():
            with self.subTest(record=label):
                before = json.dumps(value, sort_keys=True)
                with self.assertRaisesRegex(FixtureRejected, "SUPPLEMENT_SOURCE_AUTHORITY_PROFILE"):
                    supplement.validate_authority_profile(value)
                self.assertEqual(json.dumps(value, sort_keys=True), before)

    def test_visual_and_navigation_records_cannot_be_relabelled_as_current(self):
        for profile, sources in (
            (supplement.TYPED_FIELDS_AUTHORITY_PROFILE, supplement.TYPED_FIELDS_AUTHORITIES),
            (supplement.TYPED_FIELDS_AUTHORITY_PROFILE, supplement.AUTHORITIES),
            (supplement.AUTHORITY_PROFILE, supplement.TYPED_FIELDS_AUTHORITIES),
            (supplement.ANALYSIS_WARNINGS_AUTHORITY_PROFILE, supplement.ANALYSIS_WARNINGS_AUTHORITIES),
            (supplement.ANALYSIS_WARNINGS_AUTHORITY_PROFILE, supplement.AUTHORITIES),
            (supplement.AUTHORITY_PROFILE, supplement.ANALYSIS_WARNINGS_AUTHORITIES),
            (supplement.NAVIGATION_DEBUG_AUTHORITY_PROFILE, supplement.NAVIGATION_DEBUG_AUTHORITIES),
            (supplement.NAVIGATION_DEBUG_AUTHORITY_PROFILE, supplement.AUTHORITIES),
            (supplement.AUTHORITY_PROFILE, supplement.NAVIGATION_DEBUG_AUTHORITIES),
            (supplement.VISUAL_SOURCE_MAPS_AUTHORITY_PROFILE, supplement.VISUAL_SOURCE_MAPS_AUTHORITIES),
            (supplement.VISUAL_SOURCE_MAPS_AUTHORITY_PROFILE, supplement.AUTHORITIES),
            (supplement.AUTHORITY_PROFILE, supplement.VISUAL_SOURCE_MAPS_AUTHORITIES),
        ):
            with self.subTest(profile=profile):
                value = dict(self.value, sourceAuthorityProfile=profile, sourceAuthorities=copy.deepcopy(sources))
                with self.assertRaisesRegex(FixtureRejected, "SUPPLEMENT_SOURCE_AUTHORITY_PROFILE"):
                    supplement.validate_authority_profile(value)

    def test_mixed_reviewed_compiler_revisions_cannot_supply_current_authority(self):
        for path in ("build_profile.go", "language_emit_adapter.go"):
            previous_digests = {supplement.HISTORICAL_AUTHORITIES[path],
                                supplement.TRIGGER_INPUT_AUTHORITIES[path],
                                supplement.SOURCE_SYMBOLS_AUTHORITIES[path],
                                supplement.VISUAL_SOURCE_MAPS_AUTHORITIES[path],
                                supplement.NAVIGATION_DEBUG_AUTHORITIES[path]}
            for digest in sorted(previous_digests):
                with self.subTest(path=path, previousDigest=digest):
                    value = copy.deepcopy(self.value)
                    value["sourceAuthorities"][path] = digest
                    before = json.dumps(value, sort_keys=True)
                    with self.assertRaisesRegex(FixtureRejected, "SUPPLEMENT_SOURCE_AUTHORITY_PROFILE"):
                        supplement.validate_authority_profile(value)
                    self.assertEqual(json.dumps(value, sort_keys=True), before)

    def test_unknown_or_relabelled_historical_profiles_are_rejected_without_mutation(self):
        mutations = {
            "old_schema": lambda v: v.update(schema=supplement.HISTORICAL_EXPORT_SCHEMA),
            "missing_schema": lambda v: v.pop("schema"),
            "missing_profile": lambda v: v.pop("sourceAuthorityProfile"),
            "boolean_profile": lambda v: v.update(sourceAuthorityProfile=True),
            "unknown_profile": lambda v: v.update(sourceAuthorityProfile="cherri-native-supplement-trigger-input/2"),
            "empty_profile": lambda v: v.update(sourceAuthorityProfile=""),
            "historical_map_under_current_profile": lambda v: v.update(
                sourceAuthorities=copy.deepcopy(supplement.HISTORICAL_AUTHORITIES)),
            "arbitrary_adapter": lambda v: v["sourceAuthorities"].update(language_emit_adapter_go="0" * 64),
            "missing_authorities": lambda v: v.pop("sourceAuthorities"),
            "list_authorities": lambda v: v.update(sourceAuthorities=list(supplement.AUTHORITIES)),
            "null_authorities": lambda v: v.update(sourceAuthorities=None),
        }
        for label, mutate in mutations.items():
            with self.subTest(corruption=label):
                value = copy.deepcopy(self.value)
                mutate(value)
                original = json.dumps(value, sort_keys=True)
                with self.assertRaisesRegex(FixtureRejected, "SUPPLEMENT_SOURCE_AUTHORITY_PROFILE"):
                    supplement.validate_authority_profile(value)
                self.assertEqual(json.dumps(value, sort_keys=True), original)

    def test_every_current_authority_requires_exact_path_value_and_type(self):
        for path in supplement.AUTHORITIES:
            for value in (None, True, 0, "0" * 64):
                with self.subTest(path=path, replacement=value):
                    changed = copy.deepcopy(self.value)
                    changed["sourceAuthorities"][path] = value
                    with self.assertRaisesRegex(FixtureRejected, "SUPPLEMENT_SOURCE_AUTHORITY_PROFILE"):
                        supplement.validate_authority_profile(changed)
            with self.subTest(missing=path):
                changed = copy.deepcopy(self.value)
                del changed["sourceAuthorities"][path]
                with self.assertRaisesRegex(FixtureRejected, "SUPPLEMENT_SOURCE_AUTHORITY_PROFILE"):
                    supplement.validate_authority_profile(changed)

    def test_fixture_boundary_checks_profile_before_any_graph_credit(self):
        case = next(value for value in supplement.CASES if value["requirement"] != "RP26")
        stub = {key: None for key in supplement.KEYS}
        stub.update(self.value)
        # A profile alone never supplies the required original source or graph.
        with self.assertRaisesRegex(FixtureRejected, "SUPPLEMENT_ORIGINAL_CASE_BINDING"):
            supplement.validate_fixture(stub, case)
        stub["sourceAuthorities"] = copy.deepcopy(supplement.HISTORICAL_AUTHORITIES)
        with self.assertRaisesRegex(FixtureRejected, "SUPPLEMENT_SOURCE_AUTHORITY_PROFILE"):
            supplement.validate_fixture(stub, case)
        stub["sourceAuthorities"] = copy.deepcopy(supplement.AUTHORITIES)
        del stub["sourceAuthorityProfile"]
        with self.assertRaisesRegex(FixtureRejected, "SUPPLEMENT_EXPORT_SCHEMA"):
            supplement.validate_fixture(stub, case)

    def test_historical_record_shape_cannot_be_rewritten_as_a_current_record(self):
        case = next(value for value in supplement.CASES if value["requirement"] != "RP26")
        historical = {key: None for key in supplement.KEYS if key != "sourceAuthorityProfile"}
        historical.update(schema=supplement.HISTORICAL_EXPORT_SCHEMA,
                          sourceAuthorities=copy.deepcopy(supplement.HISTORICAL_AUTHORITIES))
        before = json.dumps(historical, sort_keys=True).encode()
        with self.assertRaisesRegex(FixtureRejected, "SUPPLEMENT_EXPORT_SCHEMA"):
            supplement.validate_fixture(historical, case)
        self.assertEqual(json.dumps(historical, sort_keys=True).encode(), before)
        self.assertNotIn("sourceAuthorityProfile", historical)

    def test_all_physical_source_authority_changes_fail_before_collection(self):
        original_read = Path.read_bytes
        for path in supplement.AUTHORITIES:
            with self.subTest(changedSource=path):
                target = self.root / path
                def changed_read(actual, target=target):
                    raw = original_read(actual)
                    return raw + b"\n" if actual == target else raw
                with mock.patch.object(Path, "read_bytes", autospec=True, side_effect=changed_read):
                    with self.assertRaisesRegex(FixtureRejected, "ORIGINAL_SUPPLEMENT_SOURCE_CHANGED"):
                        supplement.original_events()

    def test_all_three_event_authorities_remain_bound(self):
        self.assertEqual(len(supplement.PROTOCOL["eventAuthorities"]), 3)
        original_read = Path.read_bytes
        for path in supplement.PROTOCOL["eventAuthorities"]:
            with self.subTest(changedEventAuthority=path):
                target = self.root / path
                def changed_read(actual, target=target):
                    raw = original_read(actual)
                    return raw + b"\n" if actual == target else raw
                with mock.patch.object(Path, "read_bytes", autospec=True, side_effect=changed_read):
                    with self.assertRaisesRegex(FixtureRejected, "ORIGINAL_SUPPLEMENT_EVENT_AUTHORITY"):
                        supplement.original_events()

    def test_original_protocol_bytes_and_all_456_events_are_preserved(self):
        tree = ast.parse(Path(supplement.__file__).read_text())
        literals = [ast.literal_eval(node.value.args[0]) for node in tree.body
                    if isinstance(node, ast.Assign)
                    and any(isinstance(target, ast.Name) and target.id == "PROTOCOL" for target in node.targets)]
        self.assertEqual(len(literals), 1)
        self.assertEqual(hashlib.sha256(literals[0].encode()).hexdigest(), "66b2555fdb61b44e901132cfd3407e397ae915e0a719178fa58d2b217eec4b28")
        self.assertEqual(len(supplement.original_events()), 456)
        self.assertEqual(len({name.split("/")[0] for name in supplement.REQUIRED_EVENTS}), 14)
        self.assertEqual(len(supplement.CASES), 13)


if __name__ == "__main__":
    unittest.main()
