#!/usr/bin/env python3
"""Run the opt-in native workspace acceptance on one owned, booted simulator.

Use an isolated prepared workspace and its existing mac-storage profile:
  python3.12 ios/scripts/run_native_workspace_acceptance.py \
    --device OWNED_UDID --lane ipad-he-light --profile PREPARED_PROFILE \
    --output /absolute/new/evidence-directory

The existing compiler framework, dependency patch, native metadata and docs
must already be prepared. Their original build gates remain in force. This
adapter does not build a compiler, alter the ordinary scheme, reset a device,
or skip cases. The existing fixture helper refuses unrelated document bytes.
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

import native_ui_cell


def scheme_runfiles(products: Path, scheme: str) -> list[Path]:
    try:
        return sorted(path for path in products.iterdir()
                      if path.name.startswith(scheme + "_") and path.name.endswith(".xctestrun"))
    except FileNotFoundError:
        return []


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--device", required=True)
    parser.add_argument("--lane", required=True, help="Exact lane declared in the selected manifest")
    parser.add_argument("--manifest", type=Path, default=Path("NativeWorkspaceAcceptance/manifest.json"),
                        help="Acceptance manifest inside ios; default preserves the workspace cases")
    parser.add_argument("--profile", required=True, help="Existing prepared mac-storage build profile")
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--jobs", type=int, default=1)
    args = parser.parse_args()
    if sys.version_info < (3, 11) or args.jobs < 1 or not args.output.is_absolute():
        parser.error("Python 3.11+, positive jobs, and an absolute output path are required")

    ios = Path(__file__).resolve().parents[1]
    root = ios.parent
    manifest_path = (ios / args.manifest).resolve()
    try:
        manifest_path.relative_to(ios)
        manifest = json.loads(manifest_path.read_text())
        lane = manifest["lanes"][args.lane]
        tests = lane["tests"]
        if (not isinstance(tests, list) or not tests
                or not all(isinstance(test, str) and len(test.split("/")) == 3
                           and test.split("/")[-1].startswith("test") and "*" not in test for test in tests)
                or len(set(tests)) != len(tests)):
            raise ValueError("A lane must name distinct, explicit test methods")
        test_source = (ios / manifest.get("testSourceDirectory", "NativeWorkspaceAcceptance")).resolve()
        test_source.relative_to(ios)
        if not test_source.is_dir():
            raise ValueError("The declared test source directory must exist inside ios")
    except (OSError, ValueError, KeyError, TypeError) as error:
        parser.error("Invalid acceptance manifest or lane: " + str(error))
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=False)
    environment = dict(os.environ)
    environment.setdefault("CHERRI_NATIVE_PRESENTATION_PYTHON", sys.executable)
    receipt = {
        "schema": manifest["schema"], "status": "RUNNING", "lane": args.lane,
        "device": args.device, "tests": lane["tests"], "commands": [],
        "manifest": str(manifest_path.relative_to(root)),
        "testSourceDirectory": str(test_source.relative_to(root)),
        "startedUTC": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
    }

    def run(name: str, command: list[str], *, cwd: Path = root, timeout: int = 600,
            check: bool = True, env: dict[str, str] | None = None) -> str:
        log = output / (name + ".log")
        began = time.monotonic()
        with log.open("x") as stream:
            with subprocess.Popen(command, cwd=cwd, env=environment if env is None else env, stdout=stream,
                                  stderr=subprocess.STDOUT, start_new_session=True) as process:
                try:
                    code = process.wait(timeout=timeout)
                except subprocess.TimeoutExpired:
                    # Retire only this command's owned process group, including
                    # its managed xcodebuild child; unrelated jobs are untouched.
                    os.killpg(process.pid, signal.SIGTERM)
                    try:
                        process.wait(timeout=20)
                    except subprocess.TimeoutExpired:
                        os.killpg(process.pid, signal.SIGKILL)
                        process.wait(timeout=10)
                    raise
        receipt["commands"].append({"name": name, "argv": command, "exitCode": code,
                                    "elapsedSeconds": round(time.monotonic() - began, 3)})
        print(f"{name}: exit {code}", flush=True)
        if code and check:
            raise RuntimeError(f"{name} failed; preserved original log: {log}")
        return log.read_text()

    def app_binaries(app: Path) -> dict[str, str]:
        info = plistlib.loads((app / "Info.plist").read_bytes())
        executable = app / info["CFBundleExecutable"]
        # A Debug executable can be a small launcher. Include its implementation
        # dylib so a stale installed app cannot masquerade as this candidate.
        return {path.name: hashlib.sha256(path.read_bytes()).hexdigest()
                for path in [executable, *sorted(app.glob("*.debug.dylib"))]}

    def test_cases(nodes: list[dict]) -> list[dict]:
        return [case for node in nodes for case in
                ([node] if node.get("nodeType") == "Test Case"
                 else test_cases(node.get("children", [])))]

    try:
        inventory = json.loads(run("devices", ["xcrun", "simctl", "list", "devices", "booted", "-j"], timeout=30))
        matches = [device for group in inventory["devices"].values() for device in group
                   if device["udid"] == args.device and device["state"] == "Booted"]
        if (len(matches) != 1 or not matches[0]["name"].startswith(manifest["deviceNamePrefix"])
                or lane["family"] not in matches[0].get("deviceTypeIdentifier", "")):
            raise ValueError("Use the explicitly dedicated, booted simulator for this device family")
        native_ui_cell.validate_lane(lane, args.device, matches[0], manifest["scheme"], test_source)
        receipt["simulator"] = matches[0]
        receipt["sourceCommit"] = run("source-commit", ["git", "rev-parse", "HEAD"], timeout=15).strip()
        receipt["sourceStatus"] = run("source-status", ["git", "status", "--short"], timeout=15)
        inputs = sorted(set((ios / "CherriApp").rglob("*.swift"))
                        | set((ios / "CherriApp/Resources").rglob("*.strings"))
                        | set(test_source.rglob("*")) | set(ios.glob("project*.yml"))
                        | {manifest_path, ios / "project.yml", ios / manifest["projectSpec"], Path(__file__).resolve(),
                           Path(native_ui_cell.__file__), ios / "CherriTests/CherriWorkspaceLayoutTests.swift"})
        source_hashes = {str(path.relative_to(root)): hashlib.sha256(path.read_bytes()).hexdigest()
                         for path in inputs if path.is_file()}
        receipt["sourceInputsSHA256"] = source_hashes
        receipt["frameworkArchivesSHA256"] = {
            str(path.relative_to(root)): hashlib.sha256(path.read_bytes()).hexdigest()
            for path in sorted((ios / "Vendor/CherriCore.xcframework").rglob("*.a"))
        }
        run("toolchain", ["xcodebuild", "-version"], timeout=30)

        storage = str(Path.home() / ".local/bin/mac-storage")
        owner = ["--workspace", str(root), "--project", "Cherri", "--profile", args.profile]
        plan = json.loads(run("storage-plan", [storage, "plan", *owner], timeout=30))
        receipt["storagePlan"] = plan
        run("editor-dependency", [sys.executable, str(ios / "scripts/prepare_editor_dependency.py"),
            "--check-only", "--checkouts", str(Path(plan["sources"]) / "checkouts")], timeout=30)
        run("generate-opt-in-project", ["xcodegen", "generate", "--spec", manifest["projectSpec"]], cwd=ios, timeout=30)
        managed = [storage, "build", *owner, "--need-gib", "2", "--margin-gib", "8", "--", "xcodebuild"]
        project = ["-project", str(ios / manifest["project"]), "-scheme", manifest["scheme"],
                   "-configuration", "Debug"]
        common = ["-destination", "platform=iOS Simulator,id=" + args.device,
                  "-parallel-testing-enabled", "NO", "-jobs", str(args.jobs), "CODE_SIGNING_ALLOWED=NO"]
        products = Path(plan["derived"]) / "Build/Products"
        # The profile reuses Products, and xctestrun paths are relative to that directory.
        receipt["removedRunfiles"] = []
        for path in scheme_runfiles(products, manifest["scheme"]):
            if path.is_symlink() or not path.is_file():
                raise ValueError("Expected a regular previous test runfile")
            path.unlink()
            receipt["removedRunfiles"].append(str(path))
        run("build-for-testing", [*managed, "build-for-testing", *project, *common])
        runfiles = scheme_runfiles(products, manifest["scheme"])
        if len(runfiles) != 1:
            raise ValueError("Expected one build-for-testing runfile for this scheme")
        runfile = runfiles[0]
        native_ui_cell.bind_runfile(runfile, receipt)
        candidate = products / "Debug-iphonesimulator/Cherri.app"
        receipt["buildAppBinariesSHA256"] = app_binaries(candidate)
        run("install-candidate", ["xcrun", "simctl", "install", args.device, str(candidate)], timeout=60)
        run("language", ["xcrun", "simctl", "spawn", args.device, "defaults", "write", "NSGlobalDomain",
                         "AppleLanguages", "-array", lane["language"],
                         *(["en"] if lane["language"] != "en" else [])], timeout=30)
        run("locale", ["xcrun", "simctl", "spawn", args.device, "defaults", "write", "NSGlobalDomain",
                       "AppleLocale", lane["language"] + "_" + lane["region"]], timeout=30)
        run("prepare-original-fixture", [sys.executable, str(ios / manifest["fixtureScript"]), args.device], timeout=90)
        container = run("fixture-container", ["xcrun", "simctl", "get_app_container", args.device,
                        "org.cherrilang.Cherri", "data"], timeout=30).strip()
        fixture = Path(container) / "Documents" / manifest["fixtureFilename"]
        original_source = fixture.read_bytes()
        receipt["fixtureSHA256"] = hashlib.sha256(original_source).hexdigest()
        result_bundle = output / "acceptance.xcresult"
        with native_ui_cell.test_environment(run, args.device, lane, environment, runfile, receipt) as test_env:
            run("selected-product-tests", [*managed, "test-without-building", "-xctestrun", str(runfile), *common,
                "-testLanguage", lane["language"], "-testRegion", lane["region"],
                "-resultBundlePath", str(result_bundle), *["-only-testing:" + test for test in lane["tests"]]],
                check=False, env=test_env)
        installed_app = Path(run("installed-app", ["xcrun", "simctl", "get_app_container", args.device,
                            "org.cherrilang.Cherri", "app"], timeout=30).strip())
        receipt["installedAppPath"] = str(installed_app)
        receipt["installedAppBinariesSHA256"] = app_binaries(installed_app)
        if receipt["installedAppBinariesSHA256"] != receipt["buildAppBinariesSHA256"]:
            raise ValueError("Installed executable and debug implementation must match the build product")
        if fixture.read_bytes() != original_source:
            raise ValueError("The source document changed during read-only product acceptance")
        receipt["sourceBytesPreserved"] = True
        summary_text = run("result-summary", ["xcrun", "xcresulttool", "get", "test-results", "summary",
                           "--path", str(result_bundle)], timeout=30)
        summary = json.loads(summary_text)
        (output / "summary.original.json").write_text(summary_text)
        tests_text = run("result-tests", ["xcrun", "xcresulttool", "get", "test-results", "tests",
                         "--path", str(result_bundle)], timeout=30)
        (output / "tests.original.json").write_text(tests_text)
        cases = test_cases(json.loads(tests_text)["testNodes"])
        observed_ids = ["/".join(urlsplit(case["nodeIdentifierURL"]).path.split("/")[-3:])
                        for case in cases]
        receipt["observedTestIDs"] = observed_ids
        if len(observed_ids) != len(lane["tests"]) or set(observed_ids) != set(lane["tests"]):
            raise ValueError("Observed xcresult test IDs must exactly match the selected lane")
        if (summary.get("failedTests") != 0 or summary.get("skippedTests") != 0
                or summary.get("passedTests") != len(lane["tests"])
                or summary.get("totalTestCount") != len(lane["tests"])
                or any(case.get("result") != "Passed" for case in cases)
                or next(command["exitCode"] for command in receipt["commands"]
                        if command["name"] == "selected-product-tests") != 0):
            raise ValueError("Every explicitly selected acceptance case must run and pass; no skipped cases")
        if any(hashlib.sha256((root / name).read_bytes()).hexdigest() != digest
               for name, digest in source_hashes.items()):
            raise ValueError("An acceptance source input changed during this run")
        receipt["status"] = "PASS"
        return 0
    except (OSError, ValueError, RuntimeError, subprocess.SubprocessError) as error:
        receipt["status"] = "FAIL"
        receipt["failure"] = str(error)
        print(str(error), file=sys.stderr)
        return 1
    finally:
        receipt["finishedUTC"] = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
        (output / "receipt.original.json").write_text(json.dumps(receipt, indent=2) + "\n")


if __name__ == "__main__":
    raise SystemExit(main())
