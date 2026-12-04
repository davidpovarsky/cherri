#!/usr/bin/env python3
"""Run ordinary packages once and partition fresh acceptance tests exactly once."""
from __future__ import annotations
import argparse
from collections import Counter
from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import time

ACCEPTANCE_PACKAGE = "github.com/electrikmilk/cherri/tools/language-acceptance"
SUBPROCESS_PARALLEL_ENV = "CHERRI_FULL_SUITE_SUBPROCESS_PARALLEL"
ORDINARY_BUDGET = "20m"
ACCEPTANCE_BUDGET = "50m"
MACOS_ORDINARY_BUDGET = "40m"
MACOS_ACCEPTANCE_BUDGET = "100m"
ACCEPTANCE_SHARDS = 4
DISCOVERY_SECONDS = 600
MAX_INVENTORY_BYTES = 1024 * 1024
MAX_EVENT_LINE_BYTES = 2 * 1024 * 1024
MAX_REPORT_BYTES = 4 * 1024 * 1024
HOSTED_PLATFORMS = ("linux", "darwin")


def cumulative_budget(*, acceptance):
    # Keep the existing finite per-invocation budgets. Independent acceptance
    # shards stop completed parents from consuming the next parent's deadline.
    if sys.platform == "darwin":
        return MACOS_ACCEPTANCE_BUDGET if acceptance else MACOS_ORDINARY_BUDGET
    return ACCEPTANCE_BUDGET if acceptance else ORDINARY_BUDGET


def package_inventory(packages):
    if not packages or any(not isinstance(p, str) or not p or p.strip() != p for p in packages):
        raise ValueError("empty or malformed Go package inventory")
    if len(set(packages)) != len(packages) or packages.count(ACCEPTANCE_PACKAGE) != 1:
        raise ValueError("the exact acceptance package must occur once in a unique inventory")
    ordinary = [p for p in packages if p != ACCEPTANCE_PACKAGE]
    if not ordinary:
        raise ValueError("ordinary Go package inventory is empty")
    return ordinary


def parent_inventory(names):
    if not names or any(not isinstance(n, str) or not n.isidentifier()
                        or not n.startswith(("Test", "Example", "Fuzz"))
                        or n == "TestMain" for n in names):
        raise ValueError("invalid Test/Example/Fuzz parent inventory")
    if len(set(names)) != len(names):
        raise ValueError("duplicate acceptance parent in actual inventory")
    return sorted(names)


def inventory_digest(names):
    return hashlib.sha256(("\n".join(names) + "\n").encode("utf-8")).hexdigest()


def acceptance_partitions(names):
    names = parent_inventory(names)
    groups = [names[index::ACCEPTANCE_SHARDS] for index in range(ACCEPTANCE_SHARDS)]
    if Counter(name for group in groups for name in group) != Counter(names):
        raise ValueError("acceptance partition lost or duplicated a parent")
    return groups


def selection_pattern(names):
    # A single anchored component selects each whole parent and all its subtests.
    # Example functions and normal Fuzz seed corpora follow the same -run filter.
    return "^(" + "|".join(re.escape(name) for name in names) + ")$" if names else "^$"


def execution_plan(packages, acceptance_names=None, *, mode="all", shard_index=None):
    ordinary = package_inventory(packages)
    if mode not in ("all", "ordinary", "acceptance"):
        raise ValueError("unknown Go suite execution mode")
    if mode == "acceptance":
        if type(shard_index) is not int or not 0 <= shard_index < ACCEPTANCE_SHARDS:
            raise ValueError("acceptance mode requires one exact shard index")
    elif shard_index is not None:
        raise ValueError("shard index is only valid in acceptance mode")
    plan = []
    if mode in ("all", "ordinary"):
        budget = cumulative_budget(acceptance=False)
        plan.append({"role": "ordinary", "packages": ordinary, "timeout": budget,
                     "argv": ["go", "test", "-count=1", "-timeout=" + budget,
                              "-parallel=2", "-v", *ordinary]})
    if mode != "ordinary":
        names = parent_inventory(acceptance_names)
        for index, selected in enumerate(acceptance_partitions(names)):
            if mode == "acceptance" and index != shard_index:
                continue
            budget = cumulative_budget(acceptance=True)
            plan.append({"role": "acceptance", "packages": [ACCEPTANCE_PACKAGE],
                         "timeout": budget, "shard_index": index,
                         "shard_count": ACCEPTANCE_SHARDS, "parents": selected,
                         "inventory_sha256": inventory_digest(names),
                         "argv": ["go", "test", "-count=1", "-timeout=" + budget,
                                  "-json", "-v", "-run=" + selection_pattern(selected),
                                  ACCEPTANCE_PACKAGE]})
    return plan


def execution_environment(group):
    expected = cumulative_budget(acceptance=group["packages"] == [ACCEPTANCE_PACKAGE])
    deadlines = [arg for arg in group["argv"]
                 if arg in ("-timeout", "-test.timeout")
                 or arg.startswith(("-timeout=", "-test.timeout="))]
    if group["timeout"] != expected or deadlines != ["-timeout=" + expected]:
        raise ValueError("execution requires the exact reviewed cumulative package budget")
    environment = os.environ.copy()
    environment.pop(SUBPROCESS_PARALLEL_ENV, None)
    limits = [arg for arg in group["argv"]
              if arg in ("-parallel", "-test.parallel")
              or arg.startswith(("-parallel=", "-test.parallel="))]
    if group["packages"] == [ACCEPTANCE_PACKAGE]:
        if limits:
            raise ValueError("acceptance execution must retain sequential producer policy")
        names = group.get("parents")
        if not isinstance(names, list) or (names and parent_inventory(names) != names):
            raise ValueError("acceptance execution requires its exact selected parents")
        index = group.get("shard_index")
        if (group.get("role") != "acceptance" or type(index) is not int
                or not 0 <= index < ACCEPTANCE_SHARDS
                or group.get("shard_count") != ACCEPTANCE_SHARDS):
            raise ValueError("acceptance execution requires one reviewed shard")
        argv = ["go", "test", "-count=1", "-timeout=" + expected,
                "-json", "-v", "-run=" + selection_pattern(names), ACCEPTANCE_PACKAGE]
    else:
        if ACCEPTANCE_PACKAGE in group["packages"] or limits != ["-parallel=2"]:
            raise ValueError("ordinary execution requires exactly -parallel=2")
        if group.get("role") != "ordinary":
            raise ValueError("ordinary role does not match packages")
        argv = ["go", "test", "-count=1", "-timeout=" + expected,
                "-parallel=2", "-v", *group["packages"]]
        environment[SUBPROCESS_PARALLEL_ENV] = "2"
    if group["argv"] != argv:
        raise ValueError("execution arguments differ from the exact owned selection")
    return environment


def file_pin(path):
    digest = hashlib.sha256()
    size = 0
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
            size += len(chunk)
    return {"file": path.name, "bytes": size, "sha256": digest.hexdigest()}


def json_events(path):
    with path.open("rb") as stream:
        while line := stream.readline(MAX_EVENT_LINE_BYTES + 1):
            if len(line) > MAX_EVENT_LINE_BYTES:
                raise ValueError("oversized Go JSON event")
            event = json.loads(line)
            if not isinstance(event, dict) or event.get("Package") != ACCEPTANCE_PACKAGE:
                raise ValueError("Go JSON event is not from the acceptance package")
            yield event


def parse_discovery(path):
    if path.stat().st_size > MAX_INVENTORY_BYTES:
        raise ValueError("oversized actual acceptance inventory")
    names = []
    passed = 0
    for event in json_events(path):
        if event.get("Test") is not None or event.get("Action") not in ("start", "output", "pass"):
            raise ValueError("inventory command executed tests or failed")
        if event.get("Action") == "pass":
            passed += 1
        if event.get("Action") != "output":
            continue
        text = event.get("Output")
        if not isinstance(text, str):
            raise ValueError("malformed inventory output")
        for line in text.splitlines():
            if line.isidentifier() and line.startswith(("Test", "Example", "Fuzz")):
                names.append(line)
            elif not re.fullmatch(r"ok\s+" + re.escape(ACCEPTANCE_PACKAGE)
                                  + r"\s+[0-9]+\.[0-9]+s", line):
                raise ValueError("unexpected actual inventory output")
    if passed != 1:
        raise ValueError("actual inventory did not finish exactly once")
    return parent_inventory(names)


def discover_acceptance(repo, output, invoke=None):
    invoke = invoke or subprocess.run
    argv = ["go", "test", "-count=1", "-timeout=" + cumulative_budget(acceptance=True),
            "-json", "-list=^(Test|Example|Fuzz)", ACCEPTANCE_PACKAGE]
    environment = os.environ.copy()
    environment.pop(SUBPROCESS_PARALLEL_ENV, None)
    stdout = output / "acceptance-discovery.jsonl"
    stderr = output / "acceptance-discovery.stderr"
    started = time.monotonic()
    with stdout.open("xb") as out, stderr.open("xb") as err:
        result = invoke(argv, cwd=repo, check=False, env=environment,
                        stdout=out, stderr=err, timeout=DISCOVERY_SECONDS)
    receipt = {"argv": argv, "exit_code": result.returncode,
               "elapsed_seconds": round(time.monotonic() - started, 3),
               "external_timeout_seconds": DISCOVERY_SECONDS,
               "stdout": file_pin(stdout), "stderr": file_pin(stderr)}
    if result.returncode:
        raise ValueError("actual acceptance discovery failed; original streams retained")
    return parse_discovery(stdout), receipt


def parent_results(path, names):
    observed = {name: {"run": 0, "pass": 0, "fail": 0, "skip": 0} for name in names}
    package_end = []
    for event in json_events(path):
        name = event.get("Test")
        action = event.get("Action")
        if name is None:
            if action in ("pass", "fail", "skip"):
                package_end.append(action)
            continue
        if not isinstance(name, str) or name.split("/", 1)[0] not in observed:
            raise ValueError("acceptance ran a parent outside its selected shard")
        if "/" not in name and action in ("run", "pass", "fail", "skip"):
            observed[name][action] += 1
    exact = all(row["run"] == 1 and row["pass"] + row["fail"] + row["skip"] == 1
                for row in observed.values())
    successful = exact and package_end == ["pass"] and all(row["fail"] == 0 for row in observed.values())
    return {"parents": observed, "every_selected_parent_started_and_finished_once": exact,
            "package_terminal": package_end, "successful": successful}


def execute_plan(plan, repo, invoke=None, *, output=None):
    # Validate every group before starting the first one. A failed group never
    # cancels the remaining disjoint selections or gets retried implicitly.
    invoke = invoke or subprocess.run
    environments = [execution_environment(group) for group in plan]
    if plan and output is None:
        raise ValueError("Go suite execution requires an original-stream directory")
    results = []
    for group, environment in zip(plan, environments):
        print("GO_SUITE_EXECUTE " + json.dumps(group), flush=True)
        started = time.monotonic()
        if group["role"] == "ordinary":
            # Preserve the original -v command and both byte streams. Ordinary
            # output is verbose Go text, never reconstructed Go JSON events.
            stdout = output / "ordinary.stdout.original"
            stderr = output / "ordinary.stderr.original"
            with stdout.open("xb") as out, stderr.open("xb") as err:
                result = invoke(group["argv"], cwd=repo, check=False, env=environment,
                                stdout=out, stderr=err)
            results.append({**group, "exit_code": result.returncode, "child_invoked": True,
                            "elapsed_seconds": round(time.monotonic() - started, 3),
                            "stdout": file_pin(stdout), "stderr": file_pin(stderr),
                            "successful": result.returncode == 0})
            continue
        if not group["parents"]:
            results.append({**group, "exit_code": None, "child_invoked": False,
                            "elapsed_seconds": 0, "empty_shard": True, "successful": True,
                            "parent_results": {"parents": {},
                                "every_selected_parent_started_and_finished_once": True,
                                "package_terminal": [], "successful": True}})
            continue
        stdout = output / ("acceptance-" + str(group["shard_index"]) + ".jsonl")
        stderr = output / ("acceptance-" + str(group["shard_index"]) + ".stderr")
        with stdout.open("xb") as out, stderr.open("xb") as err:
            result = invoke(group["argv"], cwd=repo, check=False, env=environment,
                            stdout=out, stderr=err)
        row = {**group, "exit_code": result.returncode, "child_invoked": True,
               "elapsed_seconds": round(time.monotonic() - started, 3),
               "stdout": file_pin(stdout), "stderr": file_pin(stderr)}
        try:
            row["parent_results"] = parent_results(stdout, group["parents"])
            row["successful"] = result.returncode == 0 and row["parent_results"]["successful"]
        except (ValueError, UnicodeError) as error:
            row["successful"] = False
            row["coverage_error"] = str(error)
        results.append(row)
    return results


def validate_report(report, source, run_id, run_attempt):
    if (report.get("schema_version") != 2 or report.get("source_sha") != source
            or report.get("run_id") != run_id or report.get("run_attempt") != run_attempt
            or report.get("success") is not True or report.get("failures") != []
            or report.get("source_status_before") != report.get("source_status_after")):
        raise ValueError("failed, stale, or source-changing suite report")
    if report.get("platform") not in HOSTED_PLATFORMS:
        raise ValueError("unexpected hosted Go platform")
    packages = report["all_packages"]
    ordinary = package_inventory(packages)
    mode = report.get("mode")
    results = report.get("invocations")
    if mode == "ordinary":
        if (report.get("acceptance_inventory") is not None or len(results) != 1
                or results[0].get("role") != "ordinary" or results[0].get("packages") != ordinary
                or results[0].get("exit_code") != 0 or results[0].get("child_invoked") is not True
                or results[0].get("successful") is not True):
            raise ValueError("invalid ordinary suite receipt")
        budget = MACOS_ORDINARY_BUDGET if report["platform"] == "darwin" else ORDINARY_BUDGET
        expected = ["go", "test", "-count=1", "-timeout=" + budget, "-parallel=2", "-v", *ordinary]
        if results[0].get("timeout") != budget or results[0].get("argv") != expected:
            raise ValueError("ordinary receipt changed its exact command")
        return (report["platform"], "ordinary")
    if mode != "acceptance" or len(results) != 1:
        raise ValueError("hosted receipt is not one exact acceptance shard")
    names = parent_inventory(report["acceptance_inventory"])
    if report["acceptance_inventory"] != names or report.get("inventory_sha256") != inventory_digest(names):
        raise ValueError("detached actual acceptance inventory")
    discovery = report.get("acceptance_discovery", {})
    if discovery.get("exit_code") != 0 or discovery.get("external_timeout_seconds") != DISCOVERY_SECONDS:
        raise ValueError("acceptance receipt lacks successful bounded discovery")
    index = report.get("shard_index")
    if type(index) is not int or not 0 <= index < ACCEPTANCE_SHARDS:
        raise ValueError("invalid hosted shard index")
    selected = acceptance_partitions(names)[index]
    row = results[0]
    budget = MACOS_ACCEPTANCE_BUDGET if report["platform"] == "darwin" else ACCEPTANCE_BUDGET
    if discovery.get("argv") != ["go", "test", "-count=1", "-timeout=" + budget,
                                 "-json", "-list=^(Test|Example|Fuzz)", ACCEPTANCE_PACKAGE]:
        raise ValueError("acceptance inventory command changed")
    expected = ["go", "test", "-count=1", "-timeout=" + budget,
                "-json", "-v", "-run=" + selection_pattern(selected), ACCEPTANCE_PACKAGE]
    if (row.get("role") != "acceptance" or row.get("packages") != [ACCEPTANCE_PACKAGE]
            or row.get("parents") != selected or row.get("shard_index") != index
            or row.get("shard_count") != ACCEPTANCE_SHARDS or row.get("timeout") != budget
            or row.get("argv") != expected or row.get("inventory_sha256") != inventory_digest(names)
            or row.get("successful") is not True):
        raise ValueError("acceptance receipt changed its exact shard")
    events = row.get("parent_results", {})
    counts = events.get("parents", {})
    if (set(counts) != set(selected) or events.get("successful") is not True
            or events.get("every_selected_parent_started_and_finished_once") is not True):
        raise ValueError("acceptance parent coverage is incomplete")
    for item in counts.values():
        if (set(item) != {"run", "pass", "fail", "skip"}
                or any(type(value) is not int or value < 0 for value in item.values())
                or item["run"] != 1 or item["fail"] != 0 or item["pass"] + item["skip"] != 1):
            raise ValueError("acceptance parent did not finish exactly once")
    if selected:
        if row.get("exit_code") != 0 or row.get("child_invoked") is not True or events.get("package_terminal") != ["pass"]:
            raise ValueError("acceptance Go command did not pass")
    elif row.get("child_invoked") is not False or row.get("exit_code") is not None or events.get("package_terminal") != []:
        raise ValueError("empty acceptance shard falsely claimed a Go execution")
    return (report["platform"], index)


def validate_original_streams(report, directory):
    def original(pin, name):
        if pin.get("file") != name:
            raise ValueError("unexpected original stream filename")
        path = directory / name
        if path.is_symlink() or not path.is_file() or file_pin(path) != pin:
            raise ValueError("original stream bytes no longer match the receipt")
        return path
    if report["mode"] == "ordinary":
        row = report["invocations"][0]
        if not isinstance(row.get("stdout"), dict) or not isinstance(row.get("stderr"), dict):
            raise ValueError("ordinary receipt lacks original stdout/stderr")
        original(row["stdout"], "ordinary.stdout.original")
        original(row["stderr"], "ordinary.stderr.original")
        return
    discovery = report["acceptance_discovery"]
    path = original(discovery["stdout"], "acceptance-discovery.jsonl")
    original(discovery["stderr"], "acceptance-discovery.stderr")
    if parse_discovery(path) != report["acceptance_inventory"]:
        raise ValueError("reported inventory differs from actual toolchain discovery")
    row = report["invocations"][0]
    if row["parents"]:
        stem = "acceptance-" + str(row["shard_index"])
        path = original(row["stdout"], stem + ".jsonl")
        original(row["stderr"], stem + ".stderr")
        if parent_results(path, row["parents"]) != row["parent_results"]:
            raise ValueError("reported coverage differs from original Go events")


def aggregate_reports(reports, *, source, run_id, run_attempt):
    expected = {(platform, role) for platform in HOSTED_PLATFORMS
                for role in ("ordinary", *range(ACCEPTANCE_SHARDS))}
    observed = {}
    for report in reports:
        key = validate_report(report, source, run_id, run_attempt)
        if key in observed:
            raise ValueError("duplicate hosted suite report")
        observed[key] = report
    if set(observed) != expected:
        raise ValueError("missing or unexpected hosted suite report")
    coverage = {}
    for platform in HOSTED_PLATFORMS:
        baseline = observed[platform, 0]
        names = baseline["acceptance_inventory"]
        selected = []
        for index in range(ACCEPTANCE_SHARDS):
            report = observed[platform, index]
            if report["acceptance_inventory"] != names or report["all_packages"] != baseline["all_packages"]:
                raise ValueError("hosted shard inventories disagree")
            selected.extend(report["invocations"][0]["parents"])
        if (observed[platform, "ordinary"]["all_packages"] != baseline["all_packages"]
                or Counter(selected) != Counter(names)):
            raise ValueError("hosted suite lost or duplicated package/parent coverage")
        coverage[platform] = {"packages": len(baseline["all_packages"]),
                              "acceptance_parents": len(names), "acceptance_shards": ACCEPTANCE_SHARDS,
                              "inventory_sha256": inventory_digest(names),
                              "ordinary_packages_executed_once": True,
                              "acceptance_parents_executed_once": True}
    return {"schema_version": 2, "source_sha": source, "run_id": run_id,
            "run_attempt": run_attempt, "success": True, "platforms": coverage,
            "scope": "Original ordinary suites plus complete disjoint acceptance selections on both hosted platforms. Existing skips remain skips; no formal requirement or native acceptance is inferred."}


def main(argv=None):
    parser = argparse.ArgumentParser()
    parser.add_argument("--report", type=Path, required=True)
    parser.add_argument("--mode", choices=("all", "ordinary", "acceptance"), default="all")
    parser.add_argument("--shard-index", type=int)
    parser.add_argument("--verify-reports", type=Path)
    args = parser.parse_args(argv)
    repo = Path(__file__).resolve().parents[2]
    output = args.report.parent
    output.mkdir(parents=True, exist_ok=True)
    if args.report.exists():
        raise ValueError("suite report already exists")
    def capture(command):
        return subprocess.run(command, cwd=repo, check=True, capture_output=True, text=True).stdout
    source = capture(["git", "rev-parse", "HEAD"]).strip()
    run_id, run_attempt = os.environ.get("GITHUB_RUN_ID"), os.environ.get("GITHUB_RUN_ATTEMPT")
    if args.verify_reports is not None:
        if args.mode != "all" or args.shard_index is not None or not run_id or not run_attempt:
            raise ValueError("hosted aggregate needs its actual run identity and only report inputs")
        paths = sorted(args.verify_reports.glob("*/cherri-full-go-suite.json"))
        if len(paths) != len(HOSTED_PLATFORMS) * (ACCEPTANCE_SHARDS + 1):
            raise ValueError("hosted aggregate requires exactly ten original reports")
        reports = []
        for path in paths:
            if path.is_symlink() or not path.is_file() or path.stat().st_size > MAX_REPORT_BYTES:
                raise ValueError("invalid original suite report file")
            current = json.loads(path.read_bytes())
            validate_report(current, source, run_id, run_attempt)
            validate_original_streams(current, path.parent)
            reports.append(current)
        report = aggregate_reports(reports, source=source, run_id=run_id, run_attempt=run_attempt)
        report["input_reports"] = [file_pin(path) for path in paths]
        report["observed_utc"] = datetime.now(timezone.utc).isoformat()
        args.report.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
        return 0
    before = capture(["git", "status", "--porcelain", "--untracked-files=normal"])
    packages = capture(["go", "list", "./..."]).splitlines()
    names, discovery, results, failures = None, None, [], []
    try:
        package_inventory(packages)
        plan = []
        if args.mode in ("all", "ordinary"):
            plan = execution_plan(packages, mode="ordinary", shard_index=args.shard_index)
        if args.mode != "ordinary":
            try:
                names, discovery = discover_acceptance(repo, output)
            except (ValueError, OSError, subprocess.SubprocessError) as error:
                failures.append(type(error).__name__ + ": " + str(error))
            else:
                if args.mode == "all":
                    plan = execution_plan(packages, names)
                else:
                    plan = execution_plan(packages, names, mode="acceptance", shard_index=args.shard_index)
        if plan:
            results = execute_plan(plan, repo, output=output)
    except (ValueError, OSError, subprocess.SubprocessError) as error:
        failures.append(type(error).__name__ + ": " + str(error))
    after = capture(["git", "status", "--porcelain", "--untracked-files=normal"])
    if before != after:
        failures.append("source status changed during suite execution")
    success = bool(results) and not failures and all(result["successful"] for result in results)
    report = {"schema_version": 2, "observed_utc": datetime.now(timezone.utc).isoformat(),
              "source_sha": source, "source_status_before": before, "source_status_after": after,
              "platform": sys.platform, "run_id": run_id, "run_attempt": run_attempt,
              "mode": args.mode, "shard_index": args.shard_index,
              "cumulative_package_budgets": {"ordinary": cumulative_budget(acceptance=False),
                                             "acceptance": cumulative_budget(acceptance=True)},
              "all_packages": packages, "acceptance_inventory": names,
              "inventory_sha256": inventory_digest(names) if names is not None else None,
              "acceptance_discovery": discovery, "invocations": results,
              "discovery_original_streams": [file_pin(path) for path in
                  (output / "acceptance-discovery.jsonl", output / "acceptance-discovery.stderr")
                  if path.is_file()],
              "success": success, "failures": failures,
              "complete_suite_claimed": args.mode == "all" and success,
              "scope": "Ordinary packages execute once. Actual toolchain-selected Test/Example/Fuzz parents are divided into four disjoint acceptance invocations with unchanged finite budgets and fresh -count=1 producers. A hosted partial report is not a complete-suite pass; the aggregate requires all ten current-source/current-run reports. Existing conditional skips remain skips."}
    args.report.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    return 0 if success else 1


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except (ValueError, subprocess.CalledProcessError) as exc:
        print("GO_SUITE_ERROR: " + str(exc), file=sys.stderr)
        if isinstance(exc, subprocess.CalledProcessError) and exc.stderr:
            print(exc.stderr, file=sys.stderr)
        raise SystemExit(1)
