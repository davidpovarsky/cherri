#!/usr/bin/env python3
"""Observe the unchanged common runner and bind its actual XCTest products.

The original receipt remains byte-identical. This separate sidecar records
products after the successful build marker and compares them after execution,
including the installed runner bundle. It never builds or executes tests itself.
"""
from __future__ import annotations

import hashlib
import json
import os
from pathlib import Path
import plistlib
import subprocess
import sys
import time


RUNNER_SHA = "20fd9d01ac7bdee1fb3b4a7c468caefc3a1b16cc11d25d3dc3ffa747e16dd252"


def digest(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def bundle_files(bundle: Path) -> dict[str, str]:
    rows = {}
    size = 0
    for path in sorted(bundle.rglob("*")):
        if not path.is_file():
            continue
        path.resolve(strict=True).relative_to(bundle.resolve(strict=True))
        before = path.stat()
        size += before.st_size
        if before.st_size > 256 * 1024**2 or size > 1024**3 or len(rows) >= 10000:
            raise ValueError("Test bundle exceeds observation bounds")
        data = path.read_bytes()
        after = path.stat()
        if any(getattr(before, field) != getattr(after, field)
               for field in ("st_dev", "st_ino", "st_size", "st_mtime_ns", "st_ctime_ns")):
            raise ValueError("Test product changed while being observed")
        rows[str(path.relative_to(bundle))] = digest(data)
    if not rows:
        raise ValueError("An empty bundle is not an execution artifact")
    return rows


def source_inputs(root: Path) -> dict[str, str]:
    ios = root / "ios"
    manifest = ios / "NativeActionPaletteAcceptance/manifest.json"
    spec = json.loads(manifest.read_text())
    test_source = ios / spec["testSourceDirectory"]
    paths = (set((ios / "CherriApp").rglob("*.swift"))
             | set((ios / "CherriApp/Resources").rglob("*.strings"))
             | set(test_source.rglob("*")) | set(ios.glob("project*.yml"))
             | {manifest, ios / "project.yml", ios / spec["projectSpec"],
                ios / "scripts/run_native_workspace_acceptance.py",
                ios / "CherriTests/CherriWorkspaceLayoutTests.swift"})
    return {str(path.relative_to(root)): digest(path.read_bytes()) for path in sorted(paths) if path.is_file()}


def built_snapshot(root: Path, derived: Path) -> dict:
    products = derived / "Build/Products"
    runner = products / "Debug-iphonesimulator/CherriActionPaletteAcceptanceTests-Runner.app"
    info = plistlib.loads((runner / "Info.plist").read_bytes())
    tests = runner / "PlugIns/CherriActionPaletteAcceptanceTests.xctest"
    configurations = sorted(products.glob("CherriActionPaletteAcceptance*.xctestrun"))
    if len(configurations) != 1:
        raise ValueError("Exactly one generated palette xctestrun is required")
    configuration = plistlib.loads(configurations[0].read_bytes())["CherriActionPaletteAcceptanceTests"]
    if (configuration["ProductModuleName"] != "CherriActionPaletteAcceptanceTests"
            or configuration["TestHostBundleIdentifier"] != info["CFBundleIdentifier"]
            or configuration["TestHostPath"] != "__TESTROOT__/Debug-iphonesimulator/" + runner.name
            or configuration["TestBundlePath"] != "__TESTHOST__/PlugIns/" + tests.name
            or not configuration["IsUITestBundle"] or not configuration["IsXCTRunnerHostedTestBundle"]):
        raise ValueError("Generated execution configuration must bind this actual XCTest bundle and host")
    # This observed Xcode product has a Mach-O test executable but no nested
    # Info.plist. Resolve its name from the real xctestrun module, while keeping
    # the entire runner/test bundle membership and bytes in the snapshot.
    required = [runner / info["CFBundleExecutable"], tests / configuration["ProductModuleName"]]
    if not all(path.is_file() for path in required):
        raise ValueError("Actual XCTest runner and test executable are required")
    configurations += [root / "ios/Cherri.xcodeproj/project.pbxproj",
                       root / "ios/Cherri.xcodeproj/xcshareddata/xcschemes/CherriActionPaletteAcceptance.xcscheme"]
    return {"runnerBundleIdentifier": info["CFBundleIdentifier"], "runnerPath": str(runner),
            "runnerFilesSHA256": bundle_files(runner),
            "configurationFilesSHA256": {str(path): digest(path.read_bytes()) for path in configurations}}


def installed_runner(device: str, bundle_id: str) -> dict[str, str]:
    command = ["xcrun", "simctl", "get_app_container", device, bundle_id, "app"]
    result = subprocess.run(command, capture_output=True, text=True, check=True, timeout=30)
    return bundle_files(Path(result.stdout.strip()))


def main() -> int:
    root = Path(__file__).resolve().parents[2]
    runner = root / "ios/scripts/run_native_workspace_acceptance.py"
    if digest(runner.read_bytes()) != RUNNER_SHA:
        raise ValueError("The original common runner must be byte-identical to f784")
    args = sys.argv[1:]
    output = Path(args[args.index("--output") + 1]).resolve()
    sidecar = Path(str(output) + "-test-artifacts")
    sidecar.mkdir(parents=True, exist_ok=False)
    command = [sys.executable, str(runner), *args]
    record = {"schema": "cherri-native-palette-test-artifact-closure/v1", "status": "RUNNING",
              "commonRunnerSHA256": RUNNER_SHA, "command": command,
              "startedUTC": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())}
    before = None
    try:
        environment = dict(os.environ, PYTHONDONTWRITEBYTECODE="1")
        with (sidecar / "common-runner.original.log").open("x") as log:
            with subprocess.Popen(command, cwd=root, env=environment, stdout=subprocess.PIPE,
                                  stderr=subprocess.STDOUT, text=True, bufsize=1) as process:
                assert process.stdout is not None
                for line in process.stdout:
                    log.write(line)
                    log.flush()
                    print(line, end="", flush=True)
                    if line.strip() == "build-for-testing: exit 0":
                        try:
                            selected_log = output / "selected-product-tests.log"
                            if selected_log.exists():
                                raise ValueError("Selected XCTest command already started before artifact snapshot")
                            record["selectedTestLogAbsentBeforeSnapshot"] = True
                            plan = json.loads((output / "storage-plan.log").read_text())
                            snapshot = built_snapshot(root, Path(plan["derived"]))
                            if selected_log.exists():
                                raise ValueError("Selected XCTest command started during artifact snapshot")
                            record["selectedTestLogAbsentAfterSnapshot"] = True
                            before = snapshot
                            record["builtAfterBuildMarker"] = before
                            record["artifactSnapshotUTC"] = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
                        except (OSError, ValueError, KeyError) as error:
                            # An observation failure must not abandon a running
                            # original acceptance process. Retain its complete
                            # outcome, then fail this separate closure clearly.
                            record["buildArtifactObservationFailure"] = str(error)
                code = process.wait(timeout=30)
        record["commonRunnerExit"] = code
        original = (output / "receipt.original.json").read_bytes()
        accepted = json.loads(original)
        record["readOnlyReceiptSHA256"] = digest(original)
        record["readOnlyStatus"] = accepted["status"]
        after = built_snapshot(root, Path(accepted["storagePlan"]["derived"]))
        record["builtAfterTests"] = after
        installed = installed_runner(accepted["device"], after["runnerBundleIdentifier"])
        record["installedRunnerFilesSHA256"] = installed
        record["sourceInputsMatch"] = source_inputs(root) == accepted["sourceInputsSHA256"]
        if (code or accepted["status"] != "PASS" or before != after
                or installed != after["runnerFilesSHA256"] or not record["sourceInputsMatch"]
                or not record.get("selectedTestLogAbsentBeforeSnapshot")
                or not record.get("selectedTestLogAbsentAfterSnapshot")):
            raise ValueError("Original acceptance, built/installed test artifacts and source closure must all agree")
        record["status"] = "PASS"
        return 0
    except (OSError, ValueError, KeyError, IndexError, subprocess.SubprocessError) as error:
        record["status"] = "FAIL"
        record["failure"] = str(error)
        return 1
    finally:
        record["finishedUTC"] = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
        (sidecar / "closure.original.json").write_text(json.dumps(record, indent=2) + "\n")
        print(json.dumps({key: value for key, value in record.items()
                          if key not in ("builtAfterBuildMarker", "builtAfterTests", "installedRunnerFilesSHA256")}))


if __name__ == "__main__":
    raise SystemExit(main())
