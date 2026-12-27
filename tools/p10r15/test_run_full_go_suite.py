import contextlib
import io
import copy
import json
import re
import tempfile
import os
from pathlib import Path
import subprocess
import unittest
from unittest.mock import Mock, patch
import run_full_go_suite as suite

class FullGoSuiteIntegrityTests(unittest.TestCase):
    def setUp(self):
        platform = patch.object(suite.sys, "platform", "linux")
        platform.start()
        self.addCleanup(platform.stop)
        self.packages = ["github.com/electrikmilk/cherri", suite.ACCEPTANCE_PACKAGE,
                         "github.com/electrikmilk/cherri/internal/language/schema"]
        self.parents = ["TestAlpha", "TestBeta", "TestDelta", "TestEpsilon",
                        "TestGamma", "TestZeta", "ExampleValue", "FuzzValue"]

    @staticmethod
    def events(names, failed=False):
        events = [{"Action": "start", "Package": suite.ACCEPTANCE_PACKAGE}]
        for index, name in enumerate(names):
            events.append({"Action": "run", "Package": suite.ACCEPTANCE_PACKAGE, "Test": name})
            events.append({"Action": "fail" if failed and index == 0 else "pass",
                           "Package": suite.ACCEPTANCE_PACKAGE, "Test": name})
        events.append({"Action": "fail" if failed else "pass", "Package": suite.ACCEPTANCE_PACKAGE})
        return b"".join((json.dumps(row) + "\n").encode() for row in events)

    def execute(self, plan, invoke):
        def capture(argv, *, cwd, check, env, **streams):
            result = invoke(argv, cwd=cwd, check=check, env=env)
            if streams:
                group = next(row for row in plan if row["argv"] == argv)
                if group["role"] == "ordinary":
                    streams["stdout"].write(b"ordinary fixture output\n")
                else:
                    streams["stdout"].write(self.events(group["parents"], result.returncode != 0))
            return result
        with tempfile.TemporaryDirectory() as folder:
            return suite.execute_plan(plan, Path("."), capture, output=Path(folder))

    def test_exact_inventory_and_ordinary_budget(self):
        plan = suite.execution_plan(self.packages, self.parents)
        self.assertEqual(plan[0]["packages"], [self.packages[0], self.packages[2]])
        self.assertEqual(plan[0]["timeout"], "20m")
        self.assertEqual(plan[0]["argv"], ["go", "test", "-count=1", "-timeout=20m", "-parallel=2", "-v", *plan[0]["packages"]])
        self.assertEqual(len(plan[1:]), 4)
        self.assertCountEqual(self.parents, [name for group in plan[1:] for name in group["parents"]])
        for index, group in enumerate(plan[1:]):
            self.assertEqual(group["packages"], [suite.ACCEPTANCE_PACKAGE])
            self.assertEqual(group["timeout"], "50m")
            self.assertEqual(group["shard_index"], index)
            self.assertEqual(group["argv"], ["go", "test", "-count=1", "-timeout=50m", "-json", "-v", "-run=" + suite.selection_pattern(group["parents"]), suite.ACCEPTANCE_PACKAGE])

    def test_reject_changed_or_ambiguous_cumulative_budget(self):
        for group_index, expected in ((0, "20m"), (1, "50m")):
            for mutation in ("historical", "longer", "unbounded", "absent", "duplicate",
                             "split_argument", "detached_metadata", "foreign_timeout_flag"):
                with self.subTest(group=group_index, mutation=mutation):
                    group = suite.execution_plan(self.packages, self.parents)[group_index]
                    index = next(i for i, arg in enumerate(group["argv"]) if arg.startswith("-timeout="))
                    group["timeout"] = expected
                    group["argv"][index] = "-timeout=" + expected
                    if mutation == "historical":
                        value = "15m" if group_index == 0 else "35m"
                        group["timeout"] = value
                        group["argv"][index] = "-timeout=" + value
                    elif mutation == "longer":
                        group["timeout"] = "90m"
                        group["argv"][index] = "-timeout=90m"
                    elif mutation == "unbounded":
                        group["timeout"] = "0"
                        group["argv"][index] = "-timeout=0"
                    elif mutation == "absent":
                        del group["argv"][index]
                    elif mutation == "duplicate":
                        group["argv"].insert(index, "-timeout=" + expected)
                    elif mutation == "split_argument":
                        group["argv"][index:index + 1] = ["-timeout", expected]
                    elif mutation == "detached_metadata":
                        group["timeout"] = "1m"
                    elif mutation == "foreign_timeout_flag":
                        group["argv"].insert(index, "-test.timeout=0")
                    with self.assertRaisesRegex(ValueError, "cumulative package budget"):
                        suite.execution_environment(group)

    def test_invocation_environments_are_owned_and_acceptance_marker_is_removed(self):
        for inherited in (None, "2", "99"):
            with self.subTest(inherited=inherited):
                parent = {"PATH": "owned-path", "UNRELATED_CONTROL": "preserved"}
                if inherited is not None:
                    parent[suite.SUBPROCESS_PARALLEL_ENV] = inherited
                environments = []

                def invoke(argv, *, cwd, check, env):
                    self.assertEqual(dict(os.environ), parent)
                    self.assertEqual(env["UNRELATED_CONTROL"], "preserved")
                    self.assertEqual(env["PATH"], "owned-path")
                    environments.append(dict(env))
                    env["UNRELATED_CONTROL"] = "child-only-change"
                    return subprocess.CompletedProcess(argv, 0)

                with patch.dict(os.environ, parent, clear=True), contextlib.redirect_stdout(io.StringIO()):
                    self.execute(suite.execution_plan(self.packages, self.parents), invoke)
                    self.assertEqual(dict(os.environ), parent)
                self.assertEqual(environments[0][suite.SUBPROCESS_PARALLEL_ENV], "2")
                self.assertNotIn(suite.SUBPROCESS_PARALLEL_ENV, environments[1])

    def test_reject_invalid_ordinary_parallel_limits_before_execution(self):
        for limits in ([], ["-parallel=1"], ["-parallel=3"], ["-parallel=0"],
                       ["-parallel=2", "-parallel=2"], ["-parallel", "2"],
                       ["-test.parallel=2"]):
            with self.subTest(limits=limits):
                plan = suite.execution_plan(self.packages, self.parents)
                index = plan[0]["argv"].index("-parallel=2")
                plan[0]["argv"][index:index + 1] = limits
                invoke = Mock()
                with contextlib.redirect_stdout(io.StringIO()), self.assertRaisesRegex(ValueError, "exactly -parallel=2"):
                    self.execute(plan, invoke)
                invoke.assert_not_called()

    def test_reject_parallel_acceptance_or_mixed_package_group(self):
        plan = suite.execution_plan(self.packages, self.parents)
        plan[1]["argv"].insert(2, "-parallel=2")
        with self.assertRaisesRegex(ValueError, "sequential producer"):
            suite.execution_environment(plan[1])
        plan = suite.execution_plan(self.packages, self.parents)
        plan[0]["packages"].append(suite.ACCEPTANCE_PACKAGE)
        with self.assertRaisesRegex(ValueError, "exactly -parallel=2"):
            suite.execution_environment(plan[0])

    def test_reject_absent_acceptance_package(self):
        with self.assertRaises(ValueError):
            suite.execution_plan(self.packages[:1], self.parents)

    def test_reject_duplicate_package(self):
        with self.assertRaises(ValueError):
            suite.execution_plan(self.packages + [self.packages[0]], self.parents)

    def test_reject_empty_or_malformed_inventory(self):
        for inventory in ([], [" "], [suite.ACCEPTANCE_PACKAGE], [*self.packages, " bad "]):
            with self.subTest(inventory=inventory), self.assertRaises(ValueError):
                suite.execution_plan(inventory, self.parents)

    def test_both_groups_run_after_first_failure(self):
        invoke = Mock(side_effect=[subprocess.CompletedProcess([], code) for code in (7, 0, 0, 0, 0)])
        with contextlib.redirect_stdout(io.StringIO()):
            results = self.execute(suite.execution_plan(self.packages, self.parents), invoke)
        self.assertEqual(invoke.call_count, 5)
        self.assertEqual([r["exit_code"] for r in results], [7, 0, 0, 0, 0])
        self.assertFalse(all(r["successful"] for r in results))

    def test_acceptance_failure_remains_failure(self):
        invoke = Mock(side_effect=[subprocess.CompletedProcess([], code) for code in (0, 3, 0, 0, 0)])
        with contextlib.redirect_stdout(io.StringIO()):
            results = self.execute(suite.execution_plan(self.packages, self.parents), invoke)
        self.assertEqual([r["exit_code"] for r in results], [0, 3, 0, 0, 0])
        self.assertFalse(results[1]["successful"])
        self.assertEqual(invoke.call_count, 5)

    def test_macos_changes_only_finite_cumulative_deadlines(self):
        ordinary_plan = suite.execution_plan(self.packages, self.parents)
        calls = []

        def invoke(argv, *, cwd, check, env):
            calls.append((list(argv), dict(env)))
            return subprocess.CompletedProcess(argv, 0)

        with patch.object(suite.sys, "platform", "darwin"):
            mac_plan = suite.execution_plan(self.packages, self.parents)
            self.assertEqual([group["timeout"] for group in mac_plan], ["40m", "100m", "100m", "100m", "100m"])
            with contextlib.redirect_stdout(io.StringIO()):
                results = self.execute(mac_plan, invoke)
        self.assertEqual(len(calls), 5)
        self.assertCountEqual(self.parents, [name for group in results[1:] for name in group["parents"]])
        for index, (normal, mac) in enumerate(zip(ordinary_plan, mac_plan)):
            self.assertEqual(normal["packages"], mac["packages"])
            self.assertEqual(
                [arg for arg in normal["argv"] if not arg.startswith("-timeout=")],
                [arg for arg in mac["argv"] if not arg.startswith("-timeout=")],
            )
            self.assertEqual(calls[index][0], mac["argv"])
            self.assertEqual(sum(arg.startswith("-run=") for arg in mac["argv"]), int(index != 0))
            self.assertNotIn("-skip", mac["argv"])
        self.assertEqual(calls[0][1][suite.SUBPROCESS_PARALLEL_ENV], "2")
        self.assertNotIn(suite.SUBPROCESS_PARALLEL_ENV, calls[1][1])

    def test_macos_rejects_alternate_and_unbounded_deadlines_before_spawn(self):
        with patch.object(suite.sys, "platform", "darwin"):
            for group_index in (0, 1):
                for mutation in ("historical", "foreign", "longer", "unbounded",
                                 "absent", "duplicate", "split", "detached"):
                    with self.subTest(group=group_index, mutation=mutation):
                        group = suite.execution_plan(self.packages, self.parents)[group_index]
                        index = next(i for i, arg in enumerate(group["argv"])
                                     if arg.startswith("-timeout="))
                        if mutation in ("historical", "longer", "unbounded"):
                            value = {"historical": ("20m", "50m")[group_index],
                                     "longer": "101m", "unbounded": "0"}[mutation]
                            group["timeout"] = value
                            group["argv"][index] = "-timeout=" + value
                        elif mutation == "foreign":
                            group["argv"].insert(index, "-test.timeout=0")
                        elif mutation == "absent":
                            del group["argv"][index]
                        elif mutation == "duplicate":
                            group["argv"].insert(index, group["argv"][index])
                        elif mutation == "split":
                            group["argv"][index:index + 1] = ["-timeout", group["timeout"]]
                        elif mutation == "detached":
                            group["timeout"] = "1m"
                        invoke = Mock()
                        with contextlib.redirect_stdout(io.StringIO()), self.assertRaisesRegex(
                                ValueError, "cumulative package budget"):
                            self.execute([group], invoke)
                        invoke.assert_not_called()

    def test_runtime_platform_must_match_the_owned_plan(self):
        linux = suite.execution_plan(self.packages, self.parents)
        with patch.object(suite.sys, "platform", "darwin"):
            mac = suite.execution_plan(self.packages, self.parents)
            for group in linux:
                with self.assertRaisesRegex(ValueError, "cumulative package budget"):
                    suite.execution_environment(group)
        for group in mac:
            with self.assertRaisesRegex(ValueError, "cumulative package budget"):
                suite.execution_environment(group)

    def test_other_platforms_keep_original_cumulative_budgets(self):
        for platform in ("win32", "freebsd14", "linux"):
            with self.subTest(platform=platform), patch.object(suite.sys, "platform", platform):
                self.assertEqual(
                    [group["timeout"] for group in suite.execution_plan(self.packages, self.parents)],
                    ["20m", "50m", "50m", "50m", "50m"],
                )

class AcceptancePartitionIntegrityTests(unittest.TestCase):
    def setUp(self):
        self.root = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.enterContext(patch.object(suite.sys, "platform", "linux"))
        self.packages = ["github.com/electrikmilk/cherri", suite.ACCEPTANCE_PACKAGE]
        self.names = ["TestAlpha", "TestBeta", "TestGamma", "TestDelta", "TestEpsilon",
                      "ExampleOutput", "FuzzSeeds", "TestUnicodeΩ", "TestZeta"]
        self.source, self.run_id, self.attempt = "a" * 40, "123456", "1"

    def discovery_bytes(self, names=None):
        names = self.names if names is None else names
        events = [{"Action": "start", "Package": suite.ACCEPTANCE_PACKAGE}]
        events.extend({"Action": "output", "Package": suite.ACCEPTANCE_PACKAGE,
                       "Output": name + "\n"} for name in names)
        events.extend([{"Action": "output", "Package": suite.ACCEPTANCE_PACKAGE,
                        "Output": "ok\t" + suite.ACCEPTANCE_PACKAGE + "\t0.123s\n"},
                       {"Action": "pass", "Package": suite.ACCEPTANCE_PACKAGE}])
        return b"".join((json.dumps(event) + "\n").encode() for event in events)

    def write_events(self, name, data):
        path = self.root / name
        path.write_bytes(data)
        return path

    def fake_go(self, argv, *, cwd, check, env, **streams):
        if any(arg.startswith("-list=") for arg in argv):
            self.assertEqual(streams["timeout"], 600)
            streams["stdout"].write(self.discovery_bytes())
        elif streams and "-json" not in argv:
            streams["stdout"].write(b"ordinary fixture output\n")
        elif streams:
            pattern = next(arg[len("-run="):] for arg in argv if arg.startswith("-run="))
            names = [name for name in sorted(self.names) if re.fullmatch(pattern, name)]
            streams["stdout"].write(FullGoSuiteIntegrityTests.events(names))
        return subprocess.CompletedProcess(argv, 0)

    def reports(self):
        reports = []
        for platform in ("linux", "darwin"):
            with patch.object(suite.sys, "platform", platform):
                for mode, index in [("ordinary", None), *(('acceptance', i) for i in range(4))]:
                    directory = self.root / (platform + "-" + str(index))
                    directory.mkdir()
                    names, discovery = None, None
                    if mode == "acceptance":
                        names, discovery = suite.discover_acceptance(directory, directory, self.fake_go)
                    plan = suite.execution_plan(self.packages, names, mode=mode, shard_index=index)
                    with contextlib.redirect_stdout(io.StringIO()):
                        invocations = suite.execute_plan(plan, directory, self.fake_go, output=directory)
                    report = {"schema_version": 2, "source_sha": self.source,
                              "run_id": self.run_id, "run_attempt": self.attempt,
                              "source_status_before": "", "source_status_after": "",
                              "platform": platform, "mode": mode, "shard_index": index,
                              "all_packages": self.packages, "acceptance_inventory": names,
                              "inventory_sha256": suite.inventory_digest(names) if names else None,
                              "acceptance_discovery": discovery, "invocations": invocations,
                              "success": True, "failures": []}
                    suite.validate_original_streams(report, directory)
                    reports.append(report)
        return reports

    def aggregate(self, reports):
        return suite.aggregate_reports(reports, source=self.source,
                                       run_id=self.run_id, run_attempt=self.attempt)

    def test_discovery_uses_actual_names_including_examples_and_fuzz_seeds(self):
        path = self.write_events("discovery.jsonl", self.discovery_bytes())
        self.assertEqual(suite.parse_discovery(path), sorted(self.names))
        parts = suite.acceptance_partitions(self.names)
        self.assertEqual(parts, suite.acceptance_partitions(list(reversed(self.names))))
        self.assertCountEqual([name for group in parts for name in group], self.names)
        for group in parts:
            pattern = suite.selection_pattern(group)
            self.assertEqual([name for name in sorted(self.names) if re.fullmatch(pattern, name)], group)
            self.assertIsNone(re.fullmatch(pattern, "TestUnlisted"))
            self.assertIsNone(re.fullmatch(pattern, group[0] + "PrivateSuffix"))

    def test_discovery_rejects_duplicates_benchmarks_subtests_and_false_success(self):
        fixtures = [self.discovery_bytes(self.names + [self.names[0]]),
                    self.discovery_bytes(["BenchmarkNotRunByDefault"]),
                    self.discovery_bytes(["TestAlpha/private"]),
                    self.discovery_bytes([]), self.discovery_bytes().replace(b'"Action": "pass"', b'"Action": "skip"'),
                    self.discovery_bytes().replace(suite.ACCEPTANCE_PACKAGE.encode(), b"private.invalid/package"),
                    FullGoSuiteIntegrityTests.events(self.names), b"not JSON\n"]
        for index, data in enumerate(fixtures):
            with self.subTest(index=index):
                path = self.write_events(str(index) + ".jsonl", data)
                with self.assertRaises(ValueError):
                    suite.parse_discovery(path)

    def test_all_groups_are_validated_before_first_child(self):
        plan = suite.execution_plan(self.packages, self.names)
        plan[-1]["argv"].insert(-1, "-skip=TestAlpha")
        invoke = Mock()
        with self.assertRaisesRegex(ValueError, "exact owned selection"):
            suite.execute_plan(plan, self.root, invoke, output=self.root)
        invoke.assert_not_called()

    def test_empty_shards_never_run_an_empty_regex_or_claim_a_child(self):
        plan = suite.execution_plan(self.packages, ["TestOnly"])
        calls = []
        def invoke(argv, **kwargs):
            calls.append(argv)
            if "stdout" in kwargs:
                kwargs["stdout"].write(FullGoSuiteIntegrityTests.events(["TestOnly"]))
            return subprocess.CompletedProcess(argv, 0)
        with contextlib.redirect_stdout(io.StringIO()):
            results = suite.execute_plan(plan, self.root, invoke, output=self.root)
        self.assertEqual(len(calls), 2)
        self.assertTrue(all(not row["child_invoked"] and row["exit_code"] is None for row in results[2:]))

    def test_parent_accounting_preserves_skips_and_all_fuzz_seed_subtests(self):
        data = FullGoSuiteIntegrityTests.events(["FuzzSeeds", "ExampleOutput", "TestAlpha"])
        extra = [{"Action": "run", "Package": suite.ACCEPTANCE_PACKAGE, "Test": "FuzzSeeds/seed#0"},
                 {"Action": "pass", "Package": suite.ACCEPTANCE_PACKAGE, "Test": "FuzzSeeds/seed#0"}]
        data = b"".join((json.dumps(event) + "\n").encode() for event in extra) + data
        data = data.replace(b'"Action": "pass", "Package": "' + suite.ACCEPTANCE_PACKAGE.encode() + b'", "Test": "TestAlpha"',
                            b'"Action": "skip", "Package": "' + suite.ACCEPTANCE_PACKAGE.encode() + b'", "Test": "TestAlpha"')
        result = suite.parent_results(self.write_events("seeds.jsonl", data), ["FuzzSeeds", "ExampleOutput", "TestAlpha"])
        self.assertTrue(result["successful"])
        self.assertEqual(result["parents"]["TestAlpha"]["skip"], 1)
        self.assertEqual(result["parents"]["TestAlpha"]["pass"], 0)
        self.assertEqual(set(result["parents"]), {"FuzzSeeds", "ExampleOutput", "TestAlpha"})

    def test_missing_duplicate_or_foreign_parents_cannot_pass(self):
        valid = FullGoSuiteIntegrityTests.events(["TestAlpha"])
        fixtures = [(valid, ["TestAlpha", "TestMissing"]),
                    (valid + valid, ["TestAlpha"]),
                    (FullGoSuiteIntegrityTests.events(["TestForeign"]), ["TestAlpha"])]
        for index, (data, names) in enumerate(fixtures):
            with self.subTest(index=index):
                path = self.write_events("coverage-" + str(index), data)
                try:
                    result = suite.parent_results(path, names)
                except ValueError:
                    continue
                self.assertFalse(result["successful"])

    def test_complete_hosted_aggregate_rejects_missing_duplicate_stale_and_changed_inventory(self):
        original = self.reports()
        accepted = self.aggregate(original)
        self.assertTrue(accepted["success"])
        self.assertEqual(accepted["platforms"]["darwin"]["acceptance_parents"], len(self.names))
        for mutation in ("missing", "duplicate", "source", "run", "attempt", "inventory", "failed", "source_dirty", "skipped_parent", "deadline", "unbounded_discovery"):
            reports = copy.deepcopy(original)
            if mutation == "missing": reports.pop()
            elif mutation == "duplicate": reports[-1] = copy.deepcopy(reports[-2])
            elif mutation == "source": reports[0]["source_sha"] = "b" * 40
            elif mutation == "run": reports[0]["run_id"] = "old"
            elif mutation == "attempt": reports[0]["run_attempt"] = "0"
            elif mutation == "inventory": reports[1]["acceptance_inventory"].pop()
            elif mutation == "failed": reports[1]["success"] = False
            elif mutation == "source_dirty": reports[0]["source_status_after"] = " M changed.go\n"
            elif mutation == "skipped_parent": reports[1]["invocations"][0]["parent_results"]["parents"].pop(next(iter(reports[1]["invocations"][0]["parent_results"]["parents"])))
            elif mutation == "deadline": reports[1]["invocations"][0]["timeout"] = "0"
            elif mutation == "unbounded_discovery": reports[1]["acceptance_discovery"]["external_timeout_seconds"] = None
            with self.subTest(mutation=mutation), self.assertRaises(ValueError):
                self.aggregate(reports)

    def test_actual_streams_are_required_not_just_reported_names(self):
        reports = self.reports()
        report = reports[1]
        directory = self.root / "linux-0"
        path = directory / "acceptance-discovery.jsonl"
        path.write_bytes(self.discovery_bytes(["TestInvented"]))
        with self.assertRaisesRegex(ValueError, "original stream bytes"):
            suite.validate_original_streams(report, directory)
        report["acceptance_discovery"]["stdout"] = suite.file_pin(path)
        with self.assertRaisesRegex(ValueError, "actual toolchain discovery"):
            suite.validate_original_streams(report, directory)

    def test_main_uses_partitioned_route_and_partial_mode_never_claims_full_suite(self):
        calls = []
        def invoke(argv, **kwargs):
            calls.append(argv)
            if argv[:3] == ["git", "rev-parse", "HEAD"]:
                return subprocess.CompletedProcess(argv, 0, self.source + "\n", "")
            if argv[:2] == ["git", "status"]:
                return subprocess.CompletedProcess(argv, 0, "", "")
            if argv == ["go", "list", "./..."]:
                return subprocess.CompletedProcess(argv, 0, "\n".join(self.packages) + "\n", "")
            return self.fake_go(argv, **kwargs)
        for mode, extra, count in [("all", [], 5), ("ordinary", [], 1), ("acceptance", ["--shard-index", "2"], 1)]:
            calls.clear()
            report_path = self.root / mode / "cherri-full-go-suite.json"
            with patch.object(suite.subprocess, "run", side_effect=invoke), contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(suite.main(["--mode", mode, "--report", str(report_path), *extra]), 0)
            report = json.loads(report_path.read_bytes())
            self.assertEqual(len(report["invocations"]), count)
            self.assertEqual(report["complete_suite_claimed"], mode == "all")
            self.assertEqual(sum(any(arg.startswith("-list=") for arg in argv) for argv in calls), int(mode != "ordinary"))
            self.assertTrue(all("-count=1" in argv for argv in calls if argv[:2] == ["go", "test"]))

        def failed_discovery(argv, **kwargs):
            if any(arg.startswith("-list=") for arg in argv):
                calls.append(argv)
                kwargs["stderr"].write(b"fixture compiler failure\n")
                return subprocess.CompletedProcess(argv, 9)
            return invoke(argv, **kwargs)
        calls.clear()
        failed_report = self.root / "failed-discovery" / "cherri-full-go-suite.json"
        with patch.object(suite.subprocess, "run", side_effect=failed_discovery), contextlib.redirect_stdout(io.StringIO()):
            self.assertEqual(suite.main(["--report", str(failed_report)]), 1)
        failure = json.loads(failed_report.read_bytes())
        self.assertFalse(failure["success"])
        self.assertEqual([row["role"] for row in failure["invocations"]], ["ordinary"])
        self.assertEqual(len(failure["discovery_original_streams"]), 2)

    def test_suite_triggers_and_history_for_archived_fixtures(self):
        workflows = Path(__file__).resolve().parents[2] / ".github/workflows"
        build = (workflows / "build-test.yml").read_text()
        triggers = build.split("\non:\n", 1)[1].split("\n\n", 1)[0]
        self.assertIn('  push:\n    branches: ["**"]\n', triggers)
        self.assertIn("  pull_request:\n", triggers)
        self.assertNotIn("paths", triggers)
        for name in ("build-test", "official-compilers", "openminis-skill", "shortcut-corpus"):
            with self.subTest(workflow=name):
                text = (workflows / (name + ".yml")).read_text()
                checkouts = text.split("uses: actions/checkout@")[1:]
                self.assertTrue(checkouts)
                for checkout in checkouts:
                    options = re.split(r"\n +- ", checkout, maxsplit=1)[0]
                    self.assertRegex(options, r"(?m)^ +fetch-depth: 0$")

    def test_workflow_uses_independent_shards_and_mandatory_exact_aggregate(self):
        workflow = Path(__file__).resolve().parents[2] / ".github/workflows/build-test.yml"
        text = workflow.read_text()
        acceptance = text.split("  acceptance-test:\n", 1)[1].split("  full-go-suite-coverage:\n", 1)[0]
        self.assertIn("runs-on: ${{ matrix.runner }}", acceptance)
        self.assertIn("runner: [ubuntu-latest, macos-15-intel]", acceptance)
        self.assertIn("shard: [0, 1, 2, 3]", acceptance)
        self.assertIn("fail-fast: false", acceptance)
        self.assertIn("timeout-minutes: 150", acceptance)
        self.assertIn("fetch-depth: 0", acceptance)
        self.assertIn("--mode acceptance --shard-index ${{ matrix.shard }}", acceptance)
        self.assertIn("parent = 'TestBackendStateActualAvailableProduction'", acceptance)
        self.assertIn("parent not in report['acceptance_inventory']", acceptance)
        self.assertIn("steps.state_evidence_owner.outputs.selected == 'true'", acceptance)
        self.assertEqual(text.count("name: Upload original Linux state race evidence"), 1)
        race_upload = acceptance.split("    - name: Upload original Linux state race evidence\n", 1)[1].split("    - name:", 1)[0]
        self.assertIn("if-no-files-found: error", race_upload)
        self.assertIn("name: cherri-state-race-linux-${{ github.run_id }}-${{ github.run_attempt }}", race_upload)
        self.assertEqual(race_upload.count("/state/state-race-*/"), 5)
        producer_upload = acceptance.split("    - name: Upload original public acceptance producer evidence\n", 1)[1]
        self.assertIn("${{ runner.temp }}/acceptance-suite/cherri-full-go-suite.json", producer_upload)
        self.assertIn("if-no-files-found: error", producer_upload)
        self.assertNotIn("if-no-files-found: warn", producer_upload)
        self.assertEqual(text.count('--mode ordinary --report'), 2)
        aggregate = text.split("  full-go-suite-coverage:\n", 1)[1].split("  build-test-nix:\n", 1)[0]
        self.assertIn("if: always()", aggregate)
        self.assertIn("needs: [build-test-linux, build-test-macos, acceptance-test]", aggregate)
        self.assertIn("--verify-reports", aggregate)
        self.assertNotIn("continue-on-error", aggregate + acceptance)


class OrdinaryOriginalStreamIntegrityTests(unittest.TestCase):
    def setUp(self):
        self.root = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.enterContext(patch.object(suite.sys, "platform", "linux"))
        self.plan = suite.execution_plan(["github.com/electrikmilk/cherri", suite.ACCEPTANCE_PACKAGE], mode="ordinary")

    def test_original_bytes_and_failure_are_retained_without_command_change_or_retry(self):
        stdout_bytes = b"=== RUN   TestOriginal\r\ninvalid-utf8:\xff\n"
        stderr_bytes = b"separate diagnostic\x00\r\n"
        calls = []
        def invoke(argv, **kwargs):
            calls.append((argv, kwargs["env"][suite.SUBPROCESS_PARALLEL_ENV]))
            kwargs["stdout"].write(stdout_bytes)
            kwargs["stderr"].write(stderr_bytes)
            return subprocess.CompletedProcess(argv, 7)
        with contextlib.redirect_stdout(io.StringIO()):
            result = suite.execute_plan(self.plan, self.root, invoke, output=self.root)
        self.assertEqual(calls, [(self.plan[0]["argv"], "2")])
        self.assertEqual(result[0]["exit_code"], 7)
        self.assertFalse(result[0]["successful"])
        for stream, content in [("stdout", stdout_bytes), ("stderr", stderr_bytes)]:
            path = self.root / ("ordinary." + stream + ".original")
            self.assertEqual(path.read_bytes(), content)
            self.assertEqual(result[0][stream], suite.file_pin(path))
        self.assertEqual(result[0]["argv"], self.plan[0]["argv"])

    def test_ordinary_aggregate_requires_both_untampered_owned_original_streams(self):
        def invoke(argv, **kwargs):
            kwargs["stdout"].write(b"=== RUN   TestOriginal\n--- PASS: TestOriginal (0.01s)\nPASS\n")
            kwargs["stderr"].write(b"original stderr\n")
            return subprocess.CompletedProcess(argv, 0)
        with contextlib.redirect_stdout(io.StringIO()):
            rows = suite.execute_plan(self.plan, self.root, invoke, output=self.root)
        report = {"mode": "ordinary", "invocations": rows}
        suite.validate_original_streams(report, self.root)
        for stream in ("stdout", "stderr"):
            missing = copy.deepcopy(report)
            del missing["invocations"][0][stream]
            with self.subTest(stream=stream, mutation="missing pin"), self.assertRaises(ValueError):
                suite.validate_original_streams(missing, self.root)
            wrong_name = copy.deepcopy(report)
            wrong_name["invocations"][0][stream]["file"] = "unrelated.original"
            with self.subTest(stream=stream, mutation="wrong name"), self.assertRaises(ValueError):
                suite.validate_original_streams(wrong_name, self.root)
            path = self.root / ("ordinary." + stream + ".original")
            original = path.read_bytes()
            path.write_bytes(original + b"changed")
            with self.subTest(stream=stream, mutation="changed bytes"), self.assertRaises(ValueError):
                suite.validate_original_streams(report, self.root)
            path.unlink()
            with self.subTest(stream=stream, mutation="missing file"), self.assertRaises(ValueError):
                suite.validate_original_streams(report, self.root)
            target = self.root / (stream + "-other.original")
            target.write_bytes(original)
            path.symlink_to(target)
            with self.subTest(stream=stream, mutation="symlink"), self.assertRaises(ValueError):
                suite.validate_original_streams(report, self.root)
            path.unlink()
            path.write_bytes(original)
        suite.validate_original_streams(report, self.root)

    def test_ordinary_capture_is_create_only_and_both_platform_uploads_retain_streams(self):
        (self.root / "ordinary.stdout.original").write_bytes(b"previous original")
        invoke = Mock()
        with contextlib.redirect_stdout(io.StringIO()), self.assertRaises(FileExistsError):
            suite.execute_plan(self.plan, self.root, invoke, output=self.root)
        invoke.assert_not_called()
        self.assertEqual((self.root / "ordinary.stdout.original").read_bytes(), b"previous original")
        with contextlib.redirect_stdout(io.StringIO()), self.assertRaises(ValueError):
            suite.execute_plan(self.plan, self.root, invoke)
        invoke.assert_not_called()
        workflow = Path(__file__).resolve().parents[2] / ".github/workflows/build-test.yml"
        text = workflow.read_text()
        for section in text.split("    - name: Upload complete Go suite execution receipt\n")[1:]:
            upload = section.split("    - name:", 1)[0]
            self.assertIn("if: always()", upload)
            self.assertIn("ordinary.stdout.original", upload)
            self.assertIn("ordinary.stderr.original", upload)
            self.assertIn("if-no-files-found: error", upload)
        self.assertEqual(text.count("    - name: Upload complete Go suite execution receipt\n"), 2)


if __name__ == "__main__":
    unittest.main()
