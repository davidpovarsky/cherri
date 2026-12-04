#!/usr/bin/env python3
"""Run the already-built palette insertion case with local-document integrity.

Requires a successful same-source iPad receipt from the original common native
acceptance runner. Reuses its managed test-without-building command and app;
never builds, signs, resets a simulator, or writes a document from Python.
The UI case alone creates and edits one new document. Both original app storage
and the observed Files local-provider storage are snapshotted before and after.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
from pathlib import Path
import plistlib
import signal
import subprocess
import sys
import time
from urllib.parse import urlsplit

sys.dont_write_bytecode = True
from test_artifact_closure import RUNNER_SHA, built_snapshot, installed_runner, source_inputs


CASE = "CherriActionPaletteAcceptanceTests/NativeActionPaletteSearchUITests/testNewDocumentPaletteTapAndReturnReplaceOnlyOwnPrefixes"
FIXTURE_SHA = "48047a3aa9b1b2b871127890c6f76db6845eb77f281a0dc7dc1a3a1bc9a5b95d"
EXPECTED = b"nothing()"


def digest(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def regular_bytes(path: Path) -> bytes:
    before = path.lstat()
    if path.is_symlink() or not path.is_file() or before.st_size > 10 * 1024 * 1024:
        raise ValueError("Bounded regular document required")
    data = path.read_bytes()
    after = path.lstat()
    stable = ("st_dev", "st_ino", "st_mode", "st_nlink", "st_size", "st_mtime_ns", "st_ctime_ns")
    if any(getattr(after, field) != getattr(before, field) for field in stable):
        raise ValueError("Document changed during snapshot")
    return data


def documents(roots: dict[str, Path]) -> dict[str, dict]:
    rows = {}
    for label, root in roots.items():
        if not root.is_dir() or root.is_symlink():
            raise ValueError("Verified document root must be a local directory")
        for path in sorted(root.rglob("*.cherri")):
            path.resolve(strict=True).relative_to(root.resolve(strict=True))
            data = regular_bytes(path)
            key = label + "/" + str(path.relative_to(root))
            rows[key] = {"bytes": len(data), "sha256": digest(data)}
            if len(rows) > 500:
                raise ValueError("Synthetic document inventory exceeded its bound")
    return rows


def private_names_removed(rows: dict[str, dict]) -> list[dict]:
    return [{"location": name.split("/", 1)[0], "pathSHA256": digest(name.encode()), **value}
            for name, value in sorted(rows.items())]


def app_binaries(app: Path) -> dict[str, str]:
    info = plistlib.loads((app / "Info.plist").read_bytes())
    return {path.name: digest(path.read_bytes())
            for path in [app / info["CFBundleExecutable"], *sorted(app.glob("*.debug.dylib"))]}


def cases(nodes: list[dict]) -> list[dict]:
    return [case for node in nodes for case in
            ([node] if node.get("nodeType") == "Test Case" else cases(node.get("children", [])))]


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--read-only-receipt", type=Path, required=True)
    parser.add_argument("--test-artifact-closure", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if not args.output.is_absolute():
        parser.error("Output must be a new absolute evidence directory")
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=False)
    root = Path(__file__).resolve().parents[2]
    receipt = {"schema": "cherri-native-action-palette-insertion/v1", "status": "RUNNING",
               "startedUTC": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "commands": []}
    environment = dict(os.environ)
    environment.setdefault("CHERRI_NATIVE_PRESENTATION_PYTHON", "/opt/homebrew/bin/python3.12")

    def run(name: str, command: list[str], *, timeout: int = 30, check: bool = True) -> str:
        log = output / (name + ".log")
        with log.open("x") as stream:
            with subprocess.Popen(command, cwd=root, env=environment, stdout=stream,
                                  stderr=subprocess.STDOUT, start_new_session=True) as process:
                try:
                    code = process.wait(timeout=timeout)
                except subprocess.TimeoutExpired:
                    os.killpg(process.pid, signal.SIGTERM)
                    try:
                        process.wait(timeout=20)
                    except subprocess.TimeoutExpired:
                        os.killpg(process.pid, signal.SIGKILL)
                        process.wait(timeout=10)
                    raise
        receipt["commands"].append({"name": name, "argv": command, "exitCode": code})
        if code and check:
            raise ValueError(name + " failed; original output retained")
        return log.read_text()

    try:
        accepted_bytes = args.read_only_receipt.read_bytes()
        accepted = json.loads(accepted_bytes)
        (output / "read-only-receipt.original.json").write_bytes(accepted_bytes)
        receipt["readOnlyReceiptSHA256"] = digest(accepted_bytes)
        closure_bytes = args.test_artifact_closure.read_bytes()
        closure = json.loads(closure_bytes)
        (output / "test-artifact-closure.original.json").write_bytes(closure_bytes)
        receipt["testArtifactClosureSHA256"] = digest(closure_bytes)
        if (closure.get("status") != "PASS" or closure.get("readOnlyReceiptSHA256") != digest(accepted_bytes)
                or closure.get("commonRunnerSHA256") != RUNNER_SHA
                or not closure.get("selectedTestLogAbsentBeforeSnapshot")
                or not closure.get("selectedTestLogAbsentAfterSnapshot")
                or closure.get("builtAfterBuildMarker") != closure.get("builtAfterTests")
                or closure.get("installedRunnerFilesSHA256") != closure.get("builtAfterTests", {}).get("runnerFilesSHA256")):
            raise ValueError("A separate passing same-receipt XCTest product closure is required")
        if (accepted.get("status") != "PASS" or accepted.get("lane") != "ipad-en-light"
                or not accepted.get("sourceBytesPreserved")
                or accepted.get("fixtureSHA256") != FIXTURE_SHA
                or accepted.get("buildAppBinariesSHA256") != accepted.get("installedAppBinariesSHA256")):
            raise ValueError("A passing original iPad read-only receipt with exact fixture/app is required")
        device = accepted["device"]
        receipt["device"] = device
        source_hashes = accepted["sourceInputsSHA256"]
        required = {"ios/NativeActionPaletteAcceptance/" + name for name in
                    ("NativeActionPaletteSearchUITests.swift", "manifest.json", "insertion-contract.json",
                     "run_insertion_acceptance.py", "test_artifact_closure.py")}
        required |= {"ios/project-action-palette-acceptance.yml", "ios/scripts/run_native_workspace_acceptance.py"}
        if not required.issubset(source_hashes) or source_inputs(root) != source_hashes:
            raise ValueError("Full current app/test source membership and hashes must match the accepted build")
        for name, expected in source_hashes.items():
            path = (root / name).resolve(strict=True)
            path.relative_to(root)
            if digest(path.read_bytes()) != expected:
                raise ValueError("Source differs from the accepted build: " + name)
        receipt["sourceInputsSHA256"] = source_hashes
        if run("source-commit", ["git", "rev-parse", "HEAD"]).strip() != accepted["sourceCommit"]:
            raise ValueError("Source commit differs from the accepted build")
        receipt["sourceCommit"] = accepted["sourceCommit"]
        baseline_products = closure["builtAfterTests"]
        derived = Path(accepted["storagePlan"]["derived"])
        if (built_snapshot(root, derived) != baseline_products
                or installed_runner(device, baseline_products["runnerBundleIdentifier"]) != baseline_products["runnerFilesSHA256"]):
            raise ValueError("Built and installed XCTest products changed before insertion")
        receipt["testArtifactsBeforeMatch"] = True
        app = Path(run("installed-app-before", ["xcrun", "simctl", "get_app_container", device,
                       "org.cherrilang.Cherri", "app"]).strip())
        receipt["appBinariesBeforeSHA256"] = app_binaries(app)
        if receipt["appBinariesBeforeSHA256"] != accepted["buildAppBinariesSHA256"]:
            raise ValueError("Installed app changed since read-only qualification")
        data = Path(run("app-data-container", ["xcrun", "simctl", "get_app_container", device,
                        "org.cherrilang.Cherri", "data"]).strip())
        groups = run("files-groups", ["xcrun", "simctl", "get_app_container", device,
                     "com.apple.DocumentsApp", "groups"])
        local = [line.split("\t", 1)[1] for line in groups.splitlines()
                 if line.startswith("group.com.apple.FileProvider.LocalStorage\t")]
        if len(local) != 1:
            raise ValueError("Exactly one observed Files local-provider group is required")
        group = Path(local[0]).resolve(strict=True)
        group.relative_to(Path.home() / "Library/Developer/CoreSimulator/Devices" / device /
                          "data/Containers/Shared/AppGroup")
        roots = {"appDocuments": data / "Documents", "filesLocalStorage": group / "File Provider Storage"}
        receipt["documentRoots"] = {name: str(path) for name, path in roots.items()}
        receipt["documentSnapshotScope"] = "Every regular *.cherri file below the two verified local document roots; unrelated file types are not inventoried."
        before = documents(roots)
        if before.get("appDocuments/NativeComplexFixture.cherri") != {"bytes": 80, "sha256": FIXTURE_SHA}:
            raise ValueError("Original shared fixture differs before insertion")
        (output / "documents.before.json").write_text(json.dumps(private_names_removed(before), indent=2) + "\n")

        original = next(item["argv"] for item in accepted["commands"] if item["name"] == "selected-product-tests")
        if ("test-without-building" not in original or "build-for-testing" in original
                or original[original.index("-project") + 1] != str(root / "ios/Cherri.xcodeproj")
                or original[original.index("-scheme") + 1] != "CherriActionPaletteAcceptance"
                or original[original.index("-destination") + 1] != "platform=iOS Simulator,id=" + device):
            raise ValueError("Only the original scoped no-build command may be reused")
        command = [arg for arg in original if not arg.startswith("-only-testing:")]
        result = output / "insertion.xcresult"
        command[command.index("-resultBundlePath") + 1] = str(result)
        command.append("-only-testing:" + CASE)
        run("selected-insertion-test", command, timeout=600, check=False)

        deadline = time.monotonic() + 10
        while True:
            after = documents(roots)
            preserved = all(after.get(name) == value for name, value in before.items())
            new = {name: value for name, value in after.items() if name not in before}
            saved = len(new) == 1 and next(iter(new.values())) == {"bytes": len(EXPECTED), "sha256": digest(EXPECTED)}
            if (preserved and saved) or time.monotonic() >= deadline:
                break
            time.sleep(0.25)
        (output / "documents.after.json").write_text(json.dumps(private_names_removed(after), indent=2) + "\n")
        receipt.update({"preexistingDocumentCount": len(before), "preexistingDocumentsUnchanged": preserved,
                        "newDocumentCount": len(new), "newDocuments": private_names_removed(new),
                        "expectedFinalUTF8SHA256": digest(EXPECTED), "expectedFinalBytes": len(EXPECTED),
                        "exactNewLocalDocumentSaved": saved,
                        "fixtureUnchanged": after.get("appDocuments/NativeComplexFixture.cherri") == before["appDocuments/NativeComplexFixture.cherri"]})
        summary = json.loads(run("summary", ["xcrun", "xcresulttool", "get", "test-results", "summary", "--path", str(result)]))
        observed = cases(json.loads(run("tests", ["xcrun", "xcresulttool", "get", "test-results", "tests", "--path", str(result)]))["testNodes"])
        ids = ["/".join(urlsplit(case["nodeIdentifierURL"]).path.split("/")[-3:]) for case in observed]
        receipt["observedTestIDs"] = ids
        receipt["appBinariesAfterSHA256"] = app_binaries(Path(run("installed-app-after", ["xcrun", "simctl", "get_app_container", device, "org.cherrilang.Cherri", "app"]).strip()))
        receipt["testArtifactsAfterMatch"] = (built_snapshot(root, derived) == baseline_products
            and installed_runner(device, baseline_products["runnerBundleIdentifier"]) == baseline_products["runnerFilesSHA256"])
        code = next(item["exitCode"] for item in receipt["commands"] if item["name"] == "selected-insertion-test")
        if (code != 0 or ids != [CASE] or summary.get("passedTests") != 1 or summary.get("totalTestCount") != 1
                or summary.get("failedTests") != 0 or summary.get("skippedTests") != 0
                or any(case.get("result") != "Passed" for case in observed) or not preserved or not saved
                or receipt["appBinariesAfterSHA256"] != receipt["appBinariesBeforeSHA256"]
                or not receipt["testArtifactsAfterMatch"] or source_inputs(root) != source_hashes):
            raise ValueError("Exact UI, source, app and both document-store integrity gates must all pass")
        receipt["status"] = "PASS"
        return 0
    except (OSError, ValueError, KeyError, IndexError, StopIteration, subprocess.SubprocessError) as error:
        receipt["status"] = "FAIL"
        receipt["failure"] = str(error)
        return 1
    finally:
        receipt["finishedUTC"] = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
        (output / "receipt.original.json").write_text(json.dumps(receipt, indent=2) + "\n")
        print(json.dumps({key: value for key, value in receipt.items() if key not in ("commands", "sourceInputsSHA256")}))


if __name__ == "__main__":
    raise SystemExit(main())
