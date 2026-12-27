#!/usr/bin/env python3
"""Run the seven existing local requirements and retain their original evidence."""
from pathlib import Path
import collections
import hashlib
import importlib.util
import json
import os
import shutil
import subprocess

# Run from the checkout whose Git identity and pinned inputs are verified below.
ROOT = Path.cwd().resolve()
PARENTS = (
    "TestCLILocalRequirementOriginalEvidence",
    "TestNumberDiagnosticOriginalEvidence",
    "TestNativeImportEditOriginalEvidence",
    "TestSchemaPropagationProductionEvidence",
)
TIERS = {"CL01": ["integration"], "CL02": ["integration", "security"],
         "CL03": ["integration"], "N02": ["unit"], "R06": ["integration"],
         "R07": ["integration"], "U03": ["integration"]}
HELPER_SHA = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
CONTRACTS = {
    "acceptance-contract.json": "9fdfa8910b09824dc61395d8ddf4aa8fe8914619af0fdde59c63b67ab10b895e",
    "backend-recovery-gates.json": "e7fbb3ad177c5142935f71a46ca7e89b84822061bfc0919eec59708811ab7e7c",
    "repair-regression-plan.json": "eba070df0e1ff229a94e52d977a09c2a0c125a31b1a69caf32787d41600074f5",
}


if not __debug__:
    raise RuntimeError("Evidence checks require Python assertions")


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def git(*args):
    return subprocess.check_output(["git", "--no-replace-objects", "-C", str(ROOT), *args], timeout=15).decode().strip()


def source_identity():
    assert not git("status", "--porcelain=v1", "--untracked-files=all"), "DIRTY_SOURCE"
    return {"sha": git("rev-parse", "HEAD"), "tree": git("rev-parse", "HEAD^{tree}")}


helper_path = ROOT / "tools/ci/distinct_functions/owned_source_process.py"
assert sha(helper_path.read_bytes()) == HELPER_SHA, "CHANGED_PROCESS_OWNER"
spec = importlib.util.spec_from_file_location("owned", helper_path)
owned = importlib.util.module_from_spec(spec)
spec.loader.exec_module(owned)
OUT = Path(os.environ["CHERRI_LOCAL_SEVEN_EVIDENCE"]).resolve()
assert not OUT.exists()
OUT.mkdir(parents=True, mode=0o700)
named = OUT / "named-production"
named.mkdir(mode=0o700)
env = dict(os.environ)
env.update(CHERRI_NAMED_PRODUCTION_EVIDENCE_DIR=str(named), GOMAXPROCS="3",
           GOMEMLIMIT="2GiB", GOFLAGS="-mod=readonly -p=3", GOWORK="off",
           GOTOOLCHAIN="go1.27.0", PYTHONDONTWRITEBYTECODE="1")
env.pop("CHERRI_FULL_SUITE_SUBPROCESS_PARALLEL", None)
command = [shutil.which("go"), "test", "-count=1", "-timeout=25m", "-json", "-v",
           "-run=^(" + "|".join(PARENTS) + ")$", "./tools/language-acceptance"]
assert command[0]
result = {"schema": "cherri-seven-retained-hosted/1", "status": "FAIL",
          "scope": "Seven local original requirements only",
          "full179Accepted": False, "nativeUIAccepted": False,
          "startedAt": owned.utc(), "parents": list(PARENTS), "command": command,
          "runId": os.environ.get("GITHUB_RUN_ID"),
          "runAttempt": os.environ.get("GITHUB_RUN_ATTEMPT"),
          "originalChildBudgetsUnchanged": True}
def monitor():
    assert sum(p.stat().st_size for p in OUT.rglob("*") if p.is_file()) <= 32 * 1024**2, "EVIDENCE_CAP"
try:
    with owned.WholeBudget(1800, cleanup_seconds=8, final_reserve=30) as budget:
        before = source_identity()
        assert before["sha"] == os.environ["GITHUB_SHA"], "WRONG_SOURCE"
        result["sourceBefore"] = before
        for name, expected in CONTRACTS.items():
            assert sha((ROOT / "tests/language-v2" / name).read_bytes()) == expected, name
        result["goVersion"] = subprocess.check_output([command[0], "version"], text=True, timeout=10).strip()
        result["goSHA256"] = sha(Path(command[0]).read_bytes())
        owned.original(OUT / "identity.original.json", result)
        row = owned.run_owned(command, cwd=ROOT, env=env, output=OUT, name="retention-seven",
                              budget=budget, seconds=1740, monitor=monitor)
        result["process"] = row
        result["sourceAfter"] = source_identity()
        assert result["sourceAfter"] == before, "SOURCE_MUTATED"
        owned.require_success(row)
        raw = (OUT / "retention-seven.stdout.original").read_bytes()
        events = [json.loads(line) for line in raw.splitlines() if line.strip()]
        terminal = [e for e in events if e.get("Test") and e.get("Action") in ("pass", "fail", "skip")]
        assert collections.Counter(e["Test"] for e in terminal) == collections.Counter(PARENTS), "PARENT_INVENTORY"
        assert all(e["Action"] == "pass" for e in terminal), "PARENT_NOT_PASSED"
        reports = sorted(named.rglob("original-local-evidence.json"))
        assert len(reports) == 4, "ORIGINAL_REPORT_INVENTORY"
        records, ids, parents = [], [], []
        for report_path in reports:
            original = json.loads(report_path.read_bytes())
            assert original["source"] == before["sha"] and original["parent_test"] in PARENTS
            parents.append(original["parent_test"])
            report = original["report"]
            assert report["total_cases"] == report["passed_cases"] == len(original["results"])
            assert report["failed_cases"] == report["skipped_cases"] == 0 and report["closure_complete"] is False
            assert not report.get("validation_errors")
            for key, value in original["results"].items():
                assert value["passed"] is True and key in TIERS
            ids.extend(original["results"])
            records.extend(original["records"])
        assert collections.Counter(parents) == collections.Counter(PARENTS), "REPORT_PARENT_INVENTORY"
        assert len(ids) == len(set(ids)) == 7 and set(ids) == set(TIERS), "REQUIREMENT_INVENTORY"
        assert len(records) == len({r["evidence_id"] for r in records}) == 8, "RECORD_INVENTORY"
        for key, tiers in TIERS.items():
            selected = [r for r in records if r["requirements"] == [key]]
            assert sorted(r["tier"] for r in selected) == tiers, key
            for record in selected:
                assert record["implementation_sha"] == before["sha"]
                assert record["result"] == "passed" and record["exit_code"] == 0
        children = sorted(named.rglob("named-production-process.json"))
        assert len(children) == 6, "CHILD_INVENTORY"
        for child_path in children:
            child = json.loads(child_path.read_bytes())
            output = (child_path.parent / child["outputFile"]).read_bytes()
            assert child["processStarted"] and child["exitCode"] == 0
            assert sha(output) == child["outputSHA256"] and len(output) == child["outputBytes"]
            child_events = [json.loads(line) for line in output.splitlines() if line.strip()]
            child_ends = [e for e in child_events if e.get("Test") and e.get("Action") in ("pass", "fail", "skip")]
            assert all(e["Action"] == "pass" for e in child_ends)
            for test in child["requiredTests"]:
                assert sum(e["Test"] == test and e["Action"] == "pass" for e in child_ends) == 1
        assert row["cleanup"]["parentReaped"] and row["cleanup"]["noLiveGroupMembers"]
        assert owned.group_observation(row["pgid"])["state"] == "ABSENT"
        monitor()
        budget.check()
        result.update(status="PASS_SEVEN_ORIGINAL_LOCAL_REQUIREMENTS_ONLY",
                      requirementsPassed=7, retainedRecords=8, originalChildren=6,
                      allOwnedChildrenClosed=True)
except BaseException as error:
    result["error"] = {"type": type(error).__name__, "message": str(error)}
finally:
    result["finishedAt"] = owned.utc()
    result["artifacts"] = {}
    for path in sorted(OUT.rglob("*")):
        if path.is_file():
            data = path.read_bytes()
            result["artifacts"][str(path.relative_to(OUT))] = {"bytes": len(data), "sha256": sha(data)}
    owned.original(OUT / "receipt.json", result)
    print(json.dumps({key: result.get(key) for key in ("status", "requirementsPassed", "error")}))
raise SystemExit(0 if result["status"] == "PASS_SEVEN_ORIGINAL_LOCAL_REQUIREMENTS_ONLY" else 1)
