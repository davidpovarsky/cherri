#!/usr/bin/env python3
"""Assemble a new owned harness; preserve every original QA source byte."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
sys.dont_write_bytecode = True

from capture_contract import pin, require, original_json
from capture_owned import no_symlink

ROOT = Path(__file__).resolve().parents[2]
BASE = "90975676450ff71d22d52163d4c49850571208ed"
ORIGINAL_QA_BASE = "6506154c32dbca375016dfd22bee1fe3c1dd3c3d"
QA_PREFIX = "tools/shortcuts-simulator-qa/"
PROJECT_PREFIX = QA_PREFIX + "XcodeProject/"
ORIGINAL_FILE = PROJECT_PREFIX + "UITests/CherriSimulatorQAUITests.swift"
ORIGINAL_SHA = "41b8e50d57ffee16bd7d60f5dc19d67f770ff5080f03c41cdd78fa289b25b274"
COLLECTOR_SHA = "1cff4a9280cdc9540afe4cd0b29c95d607668cb6b5e038fd44e87502702ed729"
COLLECTOR_TOKEN = "        // OWNED_CAPTURE_REUSES_ORIGINAL_STEP4"
COMMIT_TOKEN = "__OWNED_CAPTURE_SOURCE_COMMIT__"
BOUNDARY = "\n\n// BEGIN SEPARATE OWNED CAPTURE EXTENSION — ORIGINAL PREFIX ENDS ABOVE\n"
OWN_FILES = (
    "owned_editor_capture_extension.swift",
    "assemble_owned_editor_capture.py",
    "capture_bound_editor.py",
    "test_bound_editor_contract.py",
    "BOUND_EDITOR_CAPTURE.md",
)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def git(root, *args):
    return subprocess.check_output(["git", *args], cwd=root)


def original_collector(original):
    require(type(original) is bytes and sha(original) == ORIGINAL_SHA, "ORIGINAL_QA_SOURCE_CHANGED")
    text = original.decode("utf-8")
    method = text.index("func test02_ShortcutsImportLibraryAndActionEditorCoverage")
    begin = text.index("// Step 4: Locate scrollable canvas", method)
    end = text.index("        writeEditorArtifacts()\n\n        // Step 5:", begin)
    body = text[begin:end + len("        writeEditorArtifacts()\n")].encode("utf-8")
    require(sha(body) == COLLECTOR_SHA, "ORIGINAL_COLLECTOR_INTERVAL_CHANGED")
    return body


def assembled_unit(original, extension, source_commit):
    require(type(extension) is bytes and 0 < len(extension) < 128 * 1024,
            "OWNED_EXTENSION_BOUNDS")
    require(type(source_commit) is str and re.fullmatch(r"[0-9a-f]{40}", source_commit),
            "OWNED_CAPTURE_COMMIT")
    body = original_collector(original)
    text = extension.decode("utf-8")
    require(text.count(COLLECTOR_TOKEN) == 1 and text.count(COMMIT_TOKEN) == 1,
            "OWNED_ASSEMBLY_PLACEHOLDERS")
    require(text.count("func test90_OwnedBoundRecordEditorCapture() throws") == 1,
            "OWNED_CAPTURE_ENTRYPOINT")
    expanded = text.replace(COLLECTOR_TOKEN, body.decode("utf-8")).replace(COMMIT_TOKEN, source_commit)
    result = original + BOUNDARY.encode("utf-8") + expanded.encode("utf-8")
    require(result[:len(original)] == original, "ORIGINAL_PREFIX_CHANGED")
    require(body in result[len(original):] and COLLECTOR_TOKEN.encode() not in result,
            "OWNED_COLLECTOR_NOT_INSERTED")
    return result, {
        "originalPrefixBytes": len(original), "originalPrefixSHA256": sha(original),
        "originalCollectorBytes": len(body), "originalCollectorSHA256": sha(body),
        "extensionTemplateSHA256": sha(extension), "expandedExtensionSHA256": sha(expanded.encode()),
        "generatedUnitSHA256": sha(result), "captureSourceCommit": source_commit,
        "originalTest02Changed": False, "newHarnessIdentityRequired": True,
    }


def source_contract(root):
    root = no_symlink(root)
    head = git(root, "rev-parse", "HEAD").decode().strip()
    require(re.fullmatch(r"[0-9a-f]{40}", head) is not None and head != BASE,
            "OWNED_SOURCE_MUST_BE_COMMITTED")
    require(git(root, "status", "--porcelain=v1") == b"", "OWNED_SOURCE_NOT_CLEAN")
    git(root, "merge-base", "--is-ancestor", BASE, head)
    changed = git(root, "diff", "--name-only", BASE, head, "--").decode().splitlines()
    expected_changes = {"tools/inspector-owned-capture/" + name for name in OWN_FILES}
    require(len(changed) == len(expected_changes) and set(changed) == expected_changes,
            "OWNED_CHANGED_SOURCE_SCOPE")
    paths = git(root, "ls-tree", "-r", "--name-only", ORIGINAL_QA_BASE, "--",
                QA_PREFIX.rstrip("/")).decode().splitlines()
    require(len(paths) == 409, "ORIGINAL_QA_INVENTORY_CHANGED")
    protected = {}
    for name in paths:
        path = no_symlink(root / name)
        actual = path.read_bytes()
        original = git(root, "show", ORIGINAL_QA_BASE + ":" + name)
        require(actual == original, "ORIGINAL_QA_FILE_CHANGED:" + name)
        protected[name] = {"bytes": len(actual), "sha256": sha(actual)}
    inherited = {}
    inherited_paths = git(root, "ls-tree", "-r", "--name-only", BASE, "--",
                          "tools/inspector-owned-capture").decode().splitlines()
    require(len(inherited_paths) == 13, "INHERITED_OWNED_INVENTORY_CHANGED")
    for name in inherited_paths:
        path = no_symlink(root / name)
        require(path.read_bytes() == git(root, "show", BASE + ":" + name),
                "INHERITED_OWNED_SOURCE_CHANGED:" + name)
        inherited[name] = pin(path)
    owned = {}
    for name in OWN_FILES:
        relative = "tools/inspector-owned-capture/" + name
        path = no_symlink(root / relative)
        require(path.read_bytes() == git(root, "show", head + ":" + relative),
                "OWNED_SOURCE_NOT_COMMITTED:" + name)
        owned[relative] = pin(path)
    return {"sourceCommit": head, "originalQABase": ORIGINAL_QA_BASE,
            "originalQA": protected, "inheritedOwned": inherited, "owned": owned}


def prepare_project(root, out):
    root, out = no_symlink(root), no_symlink(out)
    require(out.is_absolute() and not out.exists()
            and out.is_relative_to(root.parent / "evidence"), "GENERATED_PROJECT_SCOPE")
    contract = source_contract(root)
    original = (root / ORIGINAL_FILE).read_bytes()
    extension = (root / "tools/inspector-owned-capture/owned_editor_capture_extension.swift").read_bytes()
    unit, composition = assembled_unit(original, extension, contract["sourceCommit"])
    out.mkdir(parents=True)
    project = out / "XcodeProject"
    generated = {}
    for name, expected in contract["originalQA"].items():
        if not name.startswith(PROJECT_PREFIX):
            continue
        relative = Path(name.removeprefix(PROJECT_PREFIX))
        target = project / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        data = unit if name == ORIGINAL_FILE else (root / name).read_bytes()
        target.write_bytes(data)
        os.chmod(target, (root / name).stat().st_mode & 0o777)
        generated[str(relative)] = pin(target)
        if name != ORIGINAL_FILE:
            require(sha(data) == expected["sha256"], "GENERATED_ORIGINAL_CHANGED:" + name)
    require((project / "UITests/CherriSimulatorQAUITests.swift").read_bytes().startswith(original),
            "GENERATED_ORIGINAL_PREFIX_CHANGED")
    manifest = {
        "schema": "cherri-owned-editor-harness-assembly/1",
        "source": contract, "composition": composition,
        "generatedFiles": generated, "project": str(project),
        "newTest": "CherriSimulatorQAUITests/CherriSimulatorQAUITests/test90_OwnedBoundRecordEditorCapture",
        "originalQAFileCount": 409, "originalRepositoryFilesChanged": False,
        "nativeBuildExecuted": False, "uiExecuted": False,
    }
    original_json(out / "assembly.original.json", manifest)
    return manifest


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source-root", default=str(ROOT))
    parser.add_argument("--out", required=True)
    args = parser.parse_args()
    result = prepare_project(Path(args.source_root), Path(args.out))
    print(json.dumps({"assembly": str(Path(args.out) / "assembly.original.json"),
        "sourceCommit": result["source"]["sourceCommit"],
        "generatedUnitSHA256": result["composition"]["generatedUnitSHA256"],
        "nativeBuildExecuted": False}))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
