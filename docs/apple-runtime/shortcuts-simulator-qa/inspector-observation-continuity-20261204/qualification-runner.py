"""Retain actual local component executions without altering test outcomes."""

import datetime
import hashlib
import json
from pathlib import Path
import subprocess
import sys


ROOT = Path(__file__).resolve().parents[4]
EVIDENCE = Path(__file__).resolve().parent
BASE = "27e570ac08f987904f7f94fda293d31f29177e78"


def sha(data):
    return hashlib.sha256(data).hexdigest()


def run(label):
    destination = EVIDENCE / label
    destination.mkdir(exist_ok=False)
    if label == "baseline-red01":
        working = ROOT.parent / "inspector-continuity-baseline-67096aab"
        paths = sorted(working.glob("*.py"))
        names = ["test_editor_observation_continuity"]
        relative_root = working
    elif label == "candidate-green01":
        working = ROOT / "tools/shortcuts-simulator-qa"
        original = ROOT / "docs/apple-runtime/shortcuts-simulator-qa/inspector-structural-evidence-20261204/candidate-green01/execution.original.json"
        paths = [ROOT / path for path in json.loads(original.read_text())["inputsBefore"]]
        paths.append(working / "test_editor_observation_continuity.py")
        names = ["test_editor_observation_continuity", "test_editor_structural_evidence", "test_editor_parameter_evidence",
                 "test_editor_capture_consistency", "test_editor_inspector", "test_editor_ax_groups",
                 "test_editor_ocr", "test_public_artifacts"]
        relative_root = ROOT
    else:
        raise ValueError("Unknown qualification case")
    def inputs():
        return {str(path.relative_to(relative_root)): sha(path.read_bytes()) for path in paths}
    command = [sys.executable, "-m", "unittest", "-v", *names]
    record = {"recordType": "actual-local-Python-unittest", "baseCommit": BASE,
              "workingTreeOverlayRecorded": label.startswith("candidate"), "label": label,
              "startedAt": datetime.datetime.now(datetime.timezone.utc).isoformat(),
              "command": command, "cwd": str(working), "inputsBefore": inputs(),
              "runnerSha256": sha(Path(__file__).read_bytes()), "python": sys.version}
    result = subprocess.run(command, cwd=working, capture_output=True, timeout=60)
    (destination / "stdout.original.log").write_bytes(result.stdout)
    (destination / "stderr.original.log").write_bytes(result.stderr)
    record.update(finishedAt=datetime.datetime.now(datetime.timezone.utc).isoformat(),
                  exitCode=result.returncode, inputsAfter=inputs(),
                  stdoutSha256=sha(result.stdout), stderrSha256=sha(result.stderr))
    record["unchanged"] = record["inputsBefore"] == record["inputsAfter"]
    output = (json.dumps(record, ensure_ascii=False, indent=2) + "\n").encode()
    (destination / "execution.original.json").write_bytes(output)
    print(json.dumps({"label": label, "exitCode": result.returncode, "unchanged": record["unchanged"],
                      "inputCount": len(record["inputsBefore"]), "receiptSha256": sha(output),
                      "finishedAt": record["finishedAt"]}))
    print(result.stderr.decode("utf-8")[-1500:])
    return result.returncode


if __name__ == "__main__":
    raise SystemExit(run(sys.argv[1]))
