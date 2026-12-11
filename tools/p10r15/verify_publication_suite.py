#!/usr/bin/env python3
"""Revalidate selected original suite bytes without running Go or a workflow.

The ten reports, discovery/output streams and aggregate are retained originals.
This adapter calls the existing suite validator, never its execution methods.
GitHub run/job/artifact and sanitizer-event bindings are checked by the Go caller.
"""
from __future__ import annotations
import argparse
from datetime import datetime
import hashlib
import importlib.util
import json
from pathlib import Path
import re

CANONICAL_SHA256 = "db5e06d3c8e7064bb9741db171ab600c48b8d2f90bb7970ea9f23df49676fb56"
MAX_EXPANDED_BYTES = 256 * 1024 * 1024
MAX_FILES = 256


def load_suite():
    path = Path(__file__).resolve().with_name("run_full_go_suite.py")
    if hashlib.sha256(path.read_bytes()).hexdigest() != CANONICAL_SHA256:
        raise ValueError("reviewed canonical suite validator changed")
    spec = importlib.util.spec_from_file_location("publication_canonical_suite", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


suite = load_suite()


def unique_object(pairs):
    value = {}
    for key, item in pairs:
        if key in value:
            raise ValueError("duplicate original JSON key")
        value[key] = item
    return value


def physical(path, *, directory=False):
    path = Path(path)
    if not path.is_absolute() or path.resolve(strict=True) != path or path.is_symlink():
        raise ValueError("absolute physical original path required")
    if directory:
        if not path.is_dir():
            raise ValueError("original report directory unavailable")
    elif not path.is_file():
        raise ValueError("original file unavailable")
    return path


def original_json(path):
    path = physical(path)
    before = path.stat()
    if before.st_size > suite.MAX_REPORT_BYTES:
        raise ValueError("original JSON exceeds existing suite report limit")
    raw = path.read_bytes()
    after = path.stat()
    if (before.st_dev, before.st_ino, before.st_size, before.st_mtime_ns) != (
            after.st_dev, after.st_ino, after.st_size, after.st_mtime_ns):
        raise ValueError("original JSON changed during read")
    value = json.loads(raw, object_pairs_hook=unique_object)
    if not isinstance(value, dict):
        raise ValueError("original report must be an object")
    return value


def observed(value):
    if not isinstance(value, str):
        raise ValueError("original observation time absent")
    parsed = datetime.fromisoformat(value.replace("Z", "+00:00"))
    if parsed.tzinfo is None:
        raise ValueError("original observation time needs an offset")


def report_name(platform, role):
    if role == "ordinary":
        return "cherri-full-go-suite-build-test-" + ("linux" if platform == "linux" else "macos")
    runner = "ubuntu-latest" if platform == "linux" else "macos-15-intel"
    return "cherri-full-go-suite-acceptance-" + runner + "-" + str(role)


def inventory(root):
    result, size = {}, 0
    for path in sorted(root.rglob("*")):
        physical(path, directory=path.is_dir())
        if path.is_dir():
            continue
        result[str(path.relative_to(root))] = suite.file_pin(path)
        size += path.stat().st_size
        if len(result) > MAX_FILES or size > MAX_EXPANDED_BYTES:
            raise ValueError("selected original stream inventory exceeds bound")
    return result


def verify(root, aggregate_path, source, run_id, run_attempt):
    root = physical(root, directory=True)
    aggregate_path = physical(aggregate_path)
    if not re.fullmatch(r"[a-f0-9]{40}", source):
        raise ValueError("exact source SHA required")
    if not all(isinstance(v, str) and re.fullmatch(r"[1-9][0-9]*", v) for v in (run_id, run_attempt)):
        raise ValueError("actual positive workflow run and attempt required")
    expected = {report_name(platform, role) for platform in suite.HOSTED_PLATFORMS
                for role in ("ordinary", *range(suite.ACCEPTANCE_SHARDS))}
    if {path.name for path in root.iterdir()} != expected:
        raise ValueError("exactly the ten original artifact directories are required")
    before = inventory(root)
    aggregate_before = suite.file_pin(aggregate_path)
    reports, paths = [], []
    for name in sorted(expected):
        directory = physical(root / name, directory=True)
        path = directory / "cherri-full-go-suite.json"
        report = original_json(path)
        role = suite.validate_report(report, source, run_id, run_attempt)
        if name != report_name(*role):
            raise ValueError("report platform or shard differs from its original artifact")
        if report.get("source_status_before") != "" or report.get("source_status_after") != "":
            raise ValueError("original suite source was not clean")
        if report.get("complete_suite_claimed") is not False:
            raise ValueError("a partial report claims complete coverage")
        observed(report.get("observed_utc"))
        suite.validate_original_streams(report, directory)
        reports.append(report)
        paths.append(path)
    computed = suite.aggregate_reports(reports, source=source, run_id=run_id, run_attempt=run_attempt)
    aggregate = original_json(aggregate_path)
    if set(aggregate) != set(computed) | {"input_reports", "observed_utc"}:
        raise ValueError("aggregate original schema differs from the canonical producer")
    if any(aggregate[key] != value for key, value in computed.items()):
        raise ValueError("aggregate original differs from complete canonical revalidation")
    observed(aggregate["observed_utc"])
    pins = [suite.file_pin(path) for path in paths]
    if aggregate["input_reports"] != pins:
        raise ValueError("aggregate does not bind these exact ten original report bytes")
    if inventory(root) != before or suite.file_pin(aggregate_path) != aggregate_before:
        raise ValueError("selected originals changed during revalidation")
    return {"schema": "cherri-ci04-current-suite-revalidation/1",
            "source_sha": source, "run_id": run_id, "run_attempt": run_attempt,
            "report_count": len(reports), "ordinary_reports": 2, "acceptance_reports": 8,
            "aggregate_matches": True, "original_streams_verified": True,
            "aggregate_sha256": aggregate_before["sha256"],
            "report_sha256": {path.parent.name: pin["sha256"] for path, pin in zip(paths, pins)},
            "test_execution_invoked": False, "formal_acceptance_granted": False}


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--originals", type=Path, required=True)
    parser.add_argument("--aggregate", type=Path, required=True)
    parser.add_argument("--source", required=True)
    parser.add_argument("--run-id", required=True)
    parser.add_argument("--run-attempt", required=True)
    args = parser.parse_args(argv)
    result = verify(args.originals, args.aggregate, args.source, args.run_id, args.run_attempt)
    print(json.dumps(result, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
