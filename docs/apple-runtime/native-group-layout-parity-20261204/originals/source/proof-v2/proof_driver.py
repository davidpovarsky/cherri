#!/usr/bin/env python3
"""Execute exact original/candidate Foundation models against the same XCTest file."""
import datetime
import hashlib
import json
import os
from pathlib import Path
import plistlib
import re
import subprocess
import sys
import time


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def write_json(path, value):
    with path.open("x", encoding="utf-8") as stream:
        stream.write(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n")


def main():
    workspace = Path(__file__).resolve().parent
    evidence = Path(sys.argv[1]).resolve()
    evidence.mkdir(parents=True, exist_ok=False)
    manifest_path = workspace / "input-manifest.json"
    manifest = json.loads(manifest_path.read_text())
    receipt = {"schema": "cherri-native-layout-parity-foundation-proof/1",
               "startedAt": datetime.datetime.now(datetime.timezone.utc).isoformat(),
               "workspace": str(workspace), "evidence": str(evidence),
               "inputManifestSHA256": digest(manifest_path),
               "sourceBase": manifest["sourceBase"], "commands": [], "phases": [],
               "iOSAppBuild": False, "UIAcceptance": False, "compilerExecution": False}

    def verify_inputs():
        observed = {}
        for item in manifest["files"]:
            path = workspace / item["path"]
            if path.is_symlink() or not path.is_file():
                raise ValueError("INVALID_INPUT:" + item["path"])
            current = {"bytes": path.stat().st_size, "sha256": digest(path)}
            if current != {"bytes": item["bytes"], "sha256": item["sha256"]}:
                raise ValueError("INPUT_CHANGED:" + item["path"])
            observed[item["path"]] = current
        return observed

    def run(name, argv, timeout=90):
        started = time.monotonic()
        result = subprocess.run(argv, cwd=workspace, capture_output=True, timeout=timeout)
        stdout = evidence / (name + ".stdout.original.log")
        stderr = evidence / (name + ".stderr.original.log")
        with stdout.open("xb") as stream:
            stream.write(result.stdout)
        with stderr.open("xb") as stream:
            stream.write(result.stderr)
        entry = {"name": name, "argv": argv, "exitCode": result.returncode,
                 "elapsedSeconds": round(time.monotonic() - started, 6),
                 "stdout": {"path": str(stdout), "bytes": len(result.stdout), "sha256": digest(stdout)},
                 "stderr": {"path": str(stderr), "bytes": len(result.stderr), "sha256": digest(stderr)}}
        receipt["commands"].append(entry)
        return result, entry

    receipt["inputsBefore"] = verify_inputs()
    swift_result, _ = run("swift-path", ["/usr/bin/xcrun", "--find", "swiftc"])
    sdk_result, _ = run("sdk-path", ["/usr/bin/xcrun", "--sdk", "macosx", "--show-sdk-path"])
    platform_result, _ = run("platform-path", ["/usr/bin/xcrun", "--sdk", "macosx", "--show-sdk-platform-path"])
    if any(result.returncode for result in [swift_result, sdk_result, platform_result]):
        raise RuntimeError("TOOLCHAIN_UNAVAILABLE")
    swift = swift_result.stdout.decode().strip()
    sdk = sdk_result.stdout.decode().strip()
    frameworks = str(Path(platform_result.stdout.decode().strip()) / "Developer/Library/Frameworks")
    swift_support = str(Path(platform_result.stdout.decode().strip()) / "Developer/usr/lib")
    run("swift-version", [swift, "--version"])
    cache = workspace / ".build/module-cache"
    cache.mkdir(parents=True, exist_ok=False)
    methods = manifest["testMethods"]

    for phase in ["original", "candidate"]:
        verify_inputs()
        bundle = evidence / phase / "NativeLayoutParityProof.app"
        executable = bundle / "Contents/MacOS/NativeLayoutParityProof"
        resource = bundle / "Contents/Resources/ShortcutPresentation/presentation.json"
        executable.parent.mkdir(parents=True)
        resource.parent.mkdir(parents=True)
        resource.write_bytes((workspace / "inputs/presentation.json").read_bytes())
        (bundle / "Contents/Info.plist").write_bytes(plistlib.dumps({
            "CFBundleExecutable": executable.name,
            "CFBundleIdentifier": "cherri.tests.native-layout-parity",
            "CFBundleName": "NativeLayoutParityProof",
            "CFBundlePackageType": "APPL",
        }))
        args = [swift, "-parse-as-library", "-swift-version", "5", "-Onone", "-D", "NATIVE_LAYOUT_PARITY_STANDALONE",
                "-module-name", "CherriNativeLayoutParityProof", "-sdk", sdk,
                "-module-cache-path", str(cache), "-F", frameworks, "-I", swift_support, "-L", swift_support,
                "-framework", "XCTest", "-lXCTestSwiftSupport",
                "-Xlinker", "-rpath", "-Xlinker", frameworks,
                "-Xlinker", "-rpath", "-Xlinker", swift_support,
                str(workspace / ("inputs/" + phase + "/NativeShortcutPresentation.swift")),
                str(workspace / "inputs/NativeShortcutLayoutParityTests.swift"),
                str(workspace / "inputs/main.swift"), "-o", str(executable)]
        compiled, compile_command = run(phase + "-compile", args)
        entry = {"name": phase, "compile": compile_command,
                 "resourceSHA256": digest(resource), "testMethods": methods,
                 "sourceSHA256": digest(workspace / ("inputs/" + phase + "/NativeShortcutPresentation.swift")),
                 "testSourceSHA256": digest(workspace / "inputs/NativeShortcutLayoutParityTests.swift")}
        receipt["phases"].append(entry)
        if compiled.returncode:
            entry["status"] = "COMPILE_FAIL"
            receipt["status"] = "INCOMPLETE"
            break
        tested, test_command = run(phase + "-test", [str(executable)], timeout=45)
        entry["test"] = test_command
        entry["executableSHA256"] = digest(executable)
        output = (tested.stdout + tested.stderr).decode("utf-8", "replace")
        outcomes = []
        for method in methods:
            matched = [line for line in output.splitlines()
                       if "Test Case" in line and re.search(r"\b" + re.escape(method) + r"\b", line)
                       and re.search(r"\b(passed|failed|skipped)\b", line)]
            if len(matched) != 1:
                raise ValueError("AMBIGUOUS_TEST_RESULT:" + method)
            status = re.search(r"\b(passed|failed|skipped)\b", matched[0]).group(1)
            outcomes.append({"identity": "NativeShortcutLayoutParityTests/" + method,
                             "status": status, "originalLine": matched[0]})
        entry["outcomes"] = outcomes
        entry["status"] = "PASS" if tested.returncode == 0 and all(x["status"] == "passed" for x in outcomes) else "FAIL"
        verify_inputs()

    receipt["inputsAfter"] = verify_inputs()
    receipt["sourceBytesPreserved"] = receipt["inputsBefore"] == receipt["inputsAfter"]
    if len(receipt["phases"]) == 2 and all("outcomes" in phase for phase in receipt["phases"]):
        original, candidate = receipt["phases"]
        original_results = {item["identity"].split("/")[1]: item["status"] for item in original["outcomes"]}
        causal = (original["status"] == "FAIL"
                  and original_results["testOpaqueAndNonGroupFieldsDoNotIndentFollowingActions"] == "failed"
                  and original_results["testNestedIfMenuAndBothRepeatsPreserveEveryMarkerAndReference"] == "passed")
        receipt["originalDefectObserved"] = causal
        receipt["status"] = "PASS_BOUNDED_FOUNDATION_COMPARISON" if causal and candidate["status"] == "PASS" else "FAIL"
    receipt["finishedAt"] = datetime.datetime.now(datetime.timezone.utc).isoformat()
    write_json(evidence / "result.original.json", receipt)
    print(json.dumps({"status": receipt["status"], "path": str(evidence / "result.original.json"),
                      "sha256": digest(evidence / "result.original.json"),
                      "phases": [{"name": p["name"], "status": p["status"], "outcomes": p.get("outcomes", [])}
                                 for p in receipt["phases"]]}, ensure_ascii=False))
    return 0 if receipt["status"] == "PASS_BOUNDED_FOUNDATION_COMPARISON" else 1


if __name__ == "__main__":
    sys.exit(main())
