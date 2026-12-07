#!/usr/bin/env python3
"""Verify all four original corpus acceptance shards without claiming the full suite."""
from collections import Counter
from datetime import datetime, timezone
import argparse
import json
import os
from pathlib import Path
import subprocess
import sys
import run_full_go_suite as suite


def aggregate(reports, *, source, run_id, run_attempt):
    expected = {("linux", index) for index in range(suite.ACCEPTANCE_SHARDS)}
    observed = {}
    for report in reports:
        key = suite.validate_report(report, source, run_id, run_attempt)
        if key not in expected or key in observed:
            raise ValueError("missing, duplicate, or non-Linux corpus acceptance shard")
        if report["source_status_before"] or report["source_status_after"]:
            raise ValueError("corpus acceptance source is not clean")
        observed[key] = report
    if set(observed) != expected:
        raise ValueError("corpus requires all four exact acceptance shards")
    baseline = observed["linux", 0]
    names, selected, passed, skipped = baseline["acceptance_inventory"], [], 0, 0
    for index in range(suite.ACCEPTANCE_SHARDS):
        report = observed["linux", index]
        if (report["acceptance_inventory"] != names or
                report["all_packages"] != baseline["all_packages"]):
            raise ValueError("corpus acceptance inventories disagree")
        row = report["invocations"][0]
        selected.extend(row["parents"])
        for counts in row["parent_results"]["parents"].values():
            passed += counts["pass"]
            skipped += counts["skip"]
    if Counter(selected) != Counter(names):
        raise ValueError("corpus lost or duplicated an acceptance parent")
    return {"schema": "cherri-corpus-acceptance-coverage/1",
            "source_sha": source, "run_id": run_id, "run_attempt": run_attempt,
            "success": True, "acceptance_shards": suite.ACCEPTANCE_SHARDS,
            "acceptance_parents": len(names), "passed_parents": passed,
            "skipped_parents": skipped, "inventory_sha256": suite.inventory_digest(names),
            "complete_suite_claimed": False, "native_acceptance_claimed": False,
            "scope": "Complete disjoint Linux acceptance selection for the corpus workflow. Existing skips remain skips. Ordinary corpus checks remain a separate required job; this is not both-platform full-suite, formal requirement, native or release acceptance."}


def duplicate_free(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError("duplicate original report field")
        result[key] = value
    return result


def verify_directory(root, *, source, run_id, run_attempt):
    if root.is_symlink() or not root.is_dir():
        raise ValueError("invalid corpus original-report root")
    paths = sorted(root.glob("*/cherri-full-go-suite.json"))
    if len(paths) != suite.ACCEPTANCE_SHARDS:
        raise ValueError("corpus requires exactly four original reports")
    reports = []
    for path in paths:
        if (path.parent.is_symlink() or path.is_symlink() or not path.is_file()
                or path.stat().st_size > suite.MAX_REPORT_BYTES):
            raise ValueError("invalid original corpus report")
        report = json.loads(path.read_bytes(), object_pairs_hook=duplicate_free)
        suite.validate_report(report, source, run_id, run_attempt)
        suite.validate_original_streams(report, path.parent)
        reports.append(report)
    result = aggregate(reports, source=source, run_id=run_id, run_attempt=run_attempt)
    result["input_reports"] = [suite.file_pin(path) for path in paths]
    return result


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--originals", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args(argv)
    source = subprocess.check_output(
        ["git", "rev-parse", "HEAD"], cwd=Path(__file__).resolve().parents[2], text=True).strip()
    run_id, attempt = os.environ.get("GITHUB_RUN_ID"), os.environ.get("GITHUB_RUN_ATTEMPT")
    if not run_id or not attempt or source != os.environ.get("GITHUB_SHA"):
        raise ValueError("corpus aggregate requires the actual checkout and provider identity")
    result = verify_directory(args.originals, source=source, run_id=run_id, run_attempt=attempt)
    result["observed_utc"] = datetime.now(timezone.utc).isoformat()
    args.report.parent.mkdir(parents=True, exist_ok=True)
    with args.report.open("x", encoding="utf-8") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except (ValueError, OSError, KeyError, subprocess.CalledProcessError) as error:
        print("CORPUS_ACCEPTANCE_ERROR: " + str(error), file=sys.stderr)
        raise SystemExit(1)
