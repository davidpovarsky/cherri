#!/usr/bin/env python3
"""Focused ledger integration controls using an explicitly supplied compiler.

Set CHERRI_TEST_BINARY and CHERRI_MACRO_LABEL_CONTROLS (the retained LABEL
graph-controls report). CHERRI_MACRO_TEST_OUTPUT may name a fresh evidence
directory. This suite does not build Go, sign, execute on Apple, or refresh a
ledger. The existing full refresh remains the owner of the joined source run.
"""
import copy
import hashlib
import json
import os
from pathlib import Path
import plistlib
import subprocess
import tempfile
import unittest

import generate_macro_contract_coverage as ledger


HISTORICAL_ID = "measure_legacy_control_value_rejected"
HISTORICAL_SOURCE = 'measure("control") {\nconst value = if 1 == 1 {\ntext("body")\n}\nyield value\n}\n'
HISTORICAL_SHA = "ba01deae9a8943fe49d9bf3d2c7d2851c890261b53c043a431b971ae831314fe"
ORDINARY_SOURCE = 'const value = if 1 == 1 {\ntext("body")\n}\ngetVariable(value)\n'


class MacroControlCoverageTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.repo = ledger.ROOT
        binary = os.environ.get("CHERRI_TEST_BINARY")
        controls = os.environ.get("CHERRI_MACRO_LABEL_CONTROLS")
        if not binary or not controls:
            raise RuntimeError("set CHERRI_TEST_BINARY and CHERRI_MACRO_LABEL_CONTROLS for the focused integration suite")
        cls.binary = Path(binary).resolve(strict=True)
        cls.compiler_hash = ledger.sha(cls.binary.read_bytes())
        output = os.environ.get("CHERRI_MACRO_TEST_OUTPUT")
        if output:
            cls.work = Path(output).resolve()
            cls.work.mkdir()
        else:
            cls.temporary = tempfile.TemporaryDirectory(prefix="cherri-macro-control-test-")
            cls.addClassCleanup(cls.temporary.cleanup)
            cls.work = Path(cls.temporary.name)
        cls.rows, cls.graphs, cls.ordinary = {}, {}, {}
        for profile, fixture in (("debug", HISTORICAL_ID), ("release", "measure_legacy_control_value_release")):
            spec = next(row for row in ledger.fixture_specs() if row["id"] == fixture)
            row, graph = ledger.compile_case(spec, cls.binary, cls.repo, cls.work)
            cls.rows[profile], cls.graphs[profile] = row, graph
            ordinary = cls.work / ("ordinary-" + profile)
            ordinary.mkdir()
            source, target = ordinary / "source.cherri", ordinary / "output.shortcut"
            source.write_text(ORDINARY_SOURCE, encoding="utf-8")
            argv = [str(cls.binary), "compile", str(source), "--output=" + str(target), "--skip-sign",
                    "--mode=legacy", "--build-profile=" + profile, "--load-all-actions", "--no-ansi"]
            compiled = subprocess.run(argv, cwd=cls.repo, capture_output=True, timeout=20)
            (ordinary / "stdout.original").write_bytes(compiled.stdout)
            (ordinary / "stderr.original").write_bytes(compiled.stderr)
            if compiled.returncode or not target.is_file():
                raise AssertionError("ordinary control compile failed: " + compiled.stderr.decode(errors="replace"))
            cls.ordinary[profile] = plistlib.loads(target.read_bytes())["WFWorkflowActions"]
            ledger.write_json(ordinary / "compilation.original.json", {
                "argv": argv, "exitCode": compiled.returncode, "sourceSHA256": ledger.sha(source.read_bytes()),
                "outputSHA256": ledger.sha(target.read_bytes()), "compilerSHA256": cls.compiler_hash,
                "nativeExecution": "NOT_RUN",
            })
        cls.label_original = json.loads(Path(controls).read_text(encoding="utf-8"))
        cls.label_original_hash = ledger.sha(Path(controls).read_bytes())
        if ledger.sha(cls.binary.read_bytes()) != cls.compiler_hash:
            raise AssertionError("compiler changed during focused controls")

    @classmethod
    def tearDownClass(cls):
        ledger.write_json(cls.work / "focused-compiles.original.json", {
            "scope": "FOCUSED_CLI_GRAPH_CONTROLS_ONLY", "compilerSHA256": cls.compiler_hash,
            "compiles": list(cls.rows.values()), "retainedLabelControlsSHA256": cls.label_original_hash,
            "nativeExecution": "NOT_RUN", "formalAcceptanceGranted": False,
        })

    def test_historical_id_source_and_obsolete_diagnostic_remain_explicit(self):
        spec = next(row for row in ledger.fixture_specs() if row["id"] == HISTORICAL_ID)
        self.assertEqual(spec["source"], HISTORICAL_SOURCE)
        self.assertEqual(ledger.sha(spec["source"].encode()), HISTORICAL_SHA)
        self.assertEqual(spec["kind"], "measure-control")
        self.assertEqual(spec["historicalDiagnostic"], "E_BLOCK_LEGACY_CONTROL_VALUE")
        self.assertIn("Original rejected suffix", spec["historicalIDNote"])
        self.assertEqual(self.rows["debug"]["historicalDiagnostic"], spec["historicalDiagnostic"])
        old = {"diagnostic": spec["historicalDiagnostic"]}
        self.assertFalse(ledger.negative_result_matches(old, 0, "", True))
        self.assertTrue(ledger.negative_result_matches(old, 1, spec["historicalDiagnostic"], False))

    def test_actual_two_profiles_require_complete_graph_and_lossless_roundtrip(self):
        for profile, count in (("debug", 11), ("release", 5)):
            with self.subTest(profile=profile):
                row, graph = self.rows[profile], self.graphs[profile]
                self.assertEqual(row["exitCode"], 0)
                self.assertEqual(row["verdict"], "PASS")
                self.assertEqual(row["source"], HISTORICAL_SOURCE)
                self.assertEqual(row["nativeActionCount"], count)
                self.assertEqual(row["structuralChecks"], {"legacyControlWholeGraph": True})
                self.assertEqual(row["decompile"]["importExitCode"], 0)
                self.assertEqual(row["decompile"]["recompileExitCode"], 0)
                self.assertIs(row["decompile"]["nativeActionsExact"], True)
                self.assertTrue(ledger.legacy_control_measure_graph_matches(graph, profile, "legacy"))

    def test_entire_authored_body_matches_real_ordinary_control(self):
        # The owning Go oracle makes this same narrow projection only after
        # checking the wrapper. Remap opaque producer/group identities and the
        # two bound lexical names; keep all literal values and native fields.
        for profile in ("debug", "release"):
            with self.subTest(profile=profile):
                graph = self.graphs[profile]
                self.assertTrue(ledger.legacy_control_measure_graph_matches(graph, profile, "legacy"))
                offset = 3 if profile == "debug" else 0
                body = copy.deepcopy(graph[offset:offset + 4] + [graph[-1]])
                ordinary = self.ordinary[profile]
                mapping = {
                    ledger.params(body[0])["UUID"]: ledger.params(ordinary[0])["UUID"],
                    ledger.params(body[1])["GroupingIdentifier"]: ledger.params(ordinary[1])["GroupingIdentifier"],
                    ledger.params(body[3])["UUID"]: ledger.params(ordinary[3])["UUID"],
                    ledger.params(body[0])["CustomOutputName"]: ledger.params(ordinary[0])["CustomOutputName"],
                    ledger.params(body[4])["WFVariable"]["Value"]["OutputName"]: "value",
                }
                body[-1]["WFWorkflowActionParameters"] = {
                    "WFVariable": ledger.params(body[-1])["WFVariable"]}
                def remap(value):
                    if type(value) is dict:
                        return {key: mapping.get(child, child) if key in (
                            "UUID", "OutputUUID", "GroupingIdentifier", "CustomOutputName", "OutputName")
                            and type(child) is str else remap(child) for key, child in value.items()}
                    if type(value) is list:
                        return [remap(child) for child in value]
                    return value
                self.assertEqual(ledger.canonical(remap(body)), ledger.canonical(ordinary))

    def test_all_new_control_mutations_are_causal_and_prior_inventory_retained(self):
        outputs = {self.rows[profile]["id"]: graph for profile, graph in self.graphs.items()}
        rows = [row for row in ledger.check_mutations(outputs)
                if row.get("intendedCheck") == "legacyControlWholeGraph"]
        self.assertEqual(len(rows), 42)
        self.assertTrue(all(row["positiveControl"] and row["faultRejected"] and row["verdict"] == "PASS"
                            for row in rows), rows)
        self.assertEqual(len(ledger.MUTATION_SCENARIOS) - len(rows), 56)
        self.assertEqual(len({(row["case"], row["mutation"]) for row in rows}), len(rows))
        ledger.write_json(self.work / "control-mutations.original.json", rows)

    def test_wrong_profiles_unknown_fields_and_native_scalar_kinds_fail_closed(self):
        for profile in ("debug", "release"):
            graph = self.graphs[profile]
            offset = 3 if profile == "debug" else 0
            self.assertFalse(ledger.legacy_control_measure_graph_matches(graph, profile, "v2"))
            self.assertFalse(ledger.legacy_control_measure_graph_matches(
                graph, "release" if profile == "debug" else "debug", "legacy"))
            for value in (True, 1.0, plistlib.UID(1), "1"):
                with self.subTest(profile=profile, nativeNumber=repr(value)):
                    changed = copy.deepcopy(graph)
                    ledger.params(changed[offset])["WFNumberActionNumber"] = value
                    self.assertFalse(ledger.legacy_control_measure_graph_matches(changed, profile, "legacy"))
            for name in (None, False, 0, [], {}):
                with self.subTest(profile=profile, forwardName=repr(name)):
                    changed = copy.deepcopy(graph)
                    ledger.params(changed[-1])["CustomOutputName"] = name
                    self.assertFalse(ledger.legacy_control_measure_graph_matches(changed, profile, "legacy"))
            changed = copy.deepcopy(graph)
            changed[offset + 2]["UnexpectedActionField"] = "unowned"
            self.assertFalse(ledger.legacy_control_measure_graph_matches(changed, profile, "legacy"))
            changed = copy.deepcopy(graph)
            changed.append({"WFWorkflowActionIdentifier": ledger.NATIVE_PREFIX + "nothing"})
            self.assertFalse(ledger.legacy_control_measure_graph_matches(changed, profile, "legacy"))

    def label_report(self):
        # Receipt-shaped verifier test double using retained actual observations.
        # This does not claim a fresh joined compile or change the original report.
        helper = ledger.label_helper(self.repo)
        by_id = {row["fixtureId"]: row for row in self.label_original["rows"]}
        rows = []
        for fixture in helper.SOURCE_HASHES:
            retained = by_id[fixture]
            rows.append({"fixtureId": fixture, "source": {
                "sourceSha256": helper.SOURCE_HASHES[fixture], "mode": helper.fixture_mode(fixture),
                "syntheticOnly": True, "nativeExecution": "NOT_RUN", "formalAcceptanceGranted": False},
                "unsignedPlistSha256": retained["retainedUnsignedSha256"],
                "nativeActionCount": retained["nativeActionCount"], "graph": copy.deepcopy(retained["graph"]),
                "causalMutations": copy.deepcopy(retained["causalMutations"])})
        source_inputs = ledger.label_source_inputs(self.repo, helper)
        source = "1" * 40
        controls = {"schemaVersion": "1", "implementationSha": source, "cleanCheckout": True,
                    "compilerSha256": self.compiler_hash, "helperSha256": source_inputs[ledger.LABEL_HELPER],
                    "fixtures": rows, "actualCompileCount": 12, "rejectedMutationCount": 410,
                    "nativeExecution": "NOT_RUN", "formalAcceptanceGranted": False, "sourceInputs": source_inputs}
        return {"sourceSha": source, "worktreeDirtyBeforeExecution": False,
                "compilerSHA256": self.compiler_hash, "labelControls": controls}

    def test_label_verifier_consumes_shared_12_fixture_counts_and_410_names(self):
        report = self.label_report()
        ledger.verify_label_controls(report, self.repo)
        helper = ledger.label_helper(self.repo)
        for row in report["labelControls"]["fixtures"]:
            self.assertEqual(row["nativeActionCount"], helper.expected_action_count(row["fixtureId"]))
            self.assertEqual(row["causalMutations"]["rejected"],
                             list(helper.expected_causal_mutation_names(row["fixtureId"])))

    def test_stale_legacy_count_and_dropped_carrier_mutation_are_rejected(self):
        report = self.label_report()
        stale = copy.deepcopy(report)
        next(row for row in stale["labelControls"]["fixtures"] if row["fixtureId"].endswith("-legacy"))[
            "nativeActionCount"] -= 1
        with self.assertRaisesRegex(ValueError, "MACRO_LABEL_GRAPH_CONTRACT_MISMATCH"):
            ledger.verify_label_controls(stale, self.repo)
        missing = copy.deepcopy(report)
        row = missing["labelControls"]["fixtures"][0]
        row["causalMutations"]["rejected"].pop()
        row["causalMutations"]["count"] -= 1
        missing["labelControls"]["rejectedMutationCount"] -= 1
        with self.assertRaisesRegex(ValueError, "MACRO_LABEL_MUTATION_INVENTORY_MISMATCH"):
            ledger.verify_label_controls(missing, self.repo)
        wrong_total = copy.deepcopy(report)
        wrong_total["labelControls"]["rejectedMutationCount"] = 314
        with self.assertRaisesRegex(ValueError, "MACRO_LABEL_EXECUTION_COUNT_MISMATCH"):
            ledger.verify_label_controls(wrong_total, self.repo)


if __name__ == "__main__":
    unittest.main()
