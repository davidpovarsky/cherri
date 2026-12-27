#!/usr/bin/env python3
"""Build offline search from the compiler commit being built."""
import argparse
import hashlib
import io
import json
import os
import tarfile
import tempfile
from pathlib import Path
import re
import subprocess

REPO = "https://github.com/davidpovarsky/cherri.git"
INDEX, GUIDE, ACTIONS, MIGRATION, TRIGGERS = SOURCES = (
    "docs/language-v2/index.md", "docs/language-v2/language-guide.md",
    "docs/language-v2/actions-reference.md", "docs/language-v2/migration.md",
    "docs/language-v2/triggers-reference.md")
INPUTS = (INDEX, GUIDE, MIGRATION, "go.mod", "go.sum", "tools/language-docs",
          "internal/language", "third_party/go-plist", "ios/scripts/build_documentation_index.py")


def require(ok, message):
    if not ok:
        raise ValueError(message)


def git(root, *args):
    return subprocess.check_output(["git", "--no-replace-objects", "-C", str(root), *args],
                                   stderr=subprocess.PIPE, timeout=120)


def unique_object(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, "Duplicate JSON key: " + key)
        result[key] = value
    return result


def validate_metadata(manifest):
    require(manifest.get("docsRepo") == manifest.get("compilerRepo") == REPO,
            "Unexpected compiler repository")
    for key, size in (("docsCommit", 40), ("compilerCommit", 40),
                      ("schemaFingerprint", 64), ("macroFingerprint", 64)):
        require(isinstance(manifest.get(key), str) and
                re.fullmatch("[0-9a-f]{%d}" % size, manifest[key]),
                "Missing or non-immutable " + key)
    require(manifest.get("languageVersion") == "2.0", "Unsupported language version")
    require(manifest["docsCommit"] == manifest["compilerCommit"], "Documentation revision mismatch")
    return manifest


def check_checkout(root, commit):
    inputs = ("docs/language-v2", "actions", ":(top,glob)*.go", *INPUTS[3:])
    common = Path(git(root, "rev-parse", "--git-common-dir").decode().strip())
    require(not (root / common / "objects/info/alternates").exists(), "Borrowed compiler object store")
    origin = git(root, "remote", "get-url", "origin").decode().removesuffix("\n").removesuffix("/").removesuffix(".git")
    require(origin in (REPO[:-4], "git@github.com:davidpovarsky/cherri",
                       "ssh://git@github.com/davidpovarsky/cherri"), "Compiler origin mismatch")
    require(git(root, "rev-parse", "HEAD").decode().strip() == commit, "Compiler revision mismatch")
    require(not git(root, "status", "--porcelain", "--untracked-files=all", "--", *inputs),
            "Documentation inputs are dirty")
    flags = git(root, "ls-files", "-v", "-z", "--", *inputs).split(b"\0")
    require(all(not entry or entry.startswith(b"H ") for entry in flags), "Hidden or partial inputs")


def compiler_sources(root, commit, *, check_local):
    # Use the same immutable inputs for native builds and later evidence replay.
    # Generated Markdown in the checkout never supplies the app's catalog.
    require(re.fullmatch("[a-f0-9]{40}", commit), "Expected an immutable compiler revision")
    if check_local:
        check_checkout(root, commit)
    archive = git(root, "archive", "--format=tar", commit, "--", *INPUTS)
    with tempfile.TemporaryDirectory() as folder, tarfile.open(fileobj=io.BytesIO(archive)) as tree:
        stage = Path(folder)
        for entry in tree:
            if entry.isdir():
                continue
            path = Path(entry.name)
            require(entry.isfile() and not path.is_absolute() and ".." not in path.parts,
                    "Linked or invalid compiler source")
            raw = tree.extractfile(entry).read()
            if check_local:
                local = root / path
                require(local.resolve() == local and local.read_bytes() == raw,
                        "Compiler input differs from Git: " + entry.name)
            (stage / path).parent.mkdir(parents=True, exist_ok=True)
            (stage / path).write_bytes(raw)
        sources = {name: (stage / name).read_bytes() for name in (INDEX, GUIDE, MIGRATION)}
        env = dict(os.environ, GOWORK="off", CGO_ENABLED="0", GOFLAGS="", GOOS="", GOARCH="")
        raw = subprocess.check_output(["go", "run", "-p", "3", "-trimpath", "-mod=readonly", "./tools/language-docs",
                                       "--app-json"], cwd=stage, env=env, timeout=180)
        data = json.loads(raw, object_pairs_hook=unique_object)
    sources[ACTIONS] = data.pop("actions").encode()
    sources[TRIGGERS] = data.pop("triggers").encode()
    trigger = data.pop("triggerFingerprint")
    require(re.findall(r"^\*\*Trigger Fingerprint:\*\* ([0-9a-f]{64})$", sources[TRIGGERS].decode(),
                       re.MULTILINE) == [trigger], "Trigger fingerprint mismatch")
    metadata = dict(data, compilerCommit=commit, docsCommit=commit, compilerRepo=REPO, docsRepo=REPO)
    if check_local:
        check_checkout(root, commit)
    return sources, validate_metadata(metadata)


def display_prose(text, commit):
    def pinned_link(match):
        path = "docs/language-v2/" + match.group(1)
        require(path in SOURCES, "Unsupported relative documentation route")
        return "](" + REPO[:-4] + "/blob/" + commit + "/" + path + ")"
    return re.sub(r"\]\(([a-z-]+\.md)\)", pinned_link, text).strip()


def sections_for(path, raw, commit):
    lines = raw.decode("utf-8").splitlines()
    require(lines and lines[0].startswith("# "), "Missing documentation title")
    title = lines[0][2:].strip()
    require(title, "Documentation title missing")
    migration = path == MIGRATION
    output, blocks, pending = [], [], []
    heading, section_line = title, 1
    fence, language, code = None, "", []

    def flush_prose():
        if pending:
            text = display_prose("\n".join(pending), commit)
            if text and text != "---":
                blocks.append({"kind": "prose", "language": "", "text": text})
            pending.clear()

    def flush_section():
        flush_prose()
        if blocks and not re.search(r"Table of (contents|Modules)", heading, re.I):
            output.append({"id": path + ":" + str(section_line), "sourcePath": path,
                           "sourceLine": section_line, "documentTitle": title,
                           "title": heading.strip("`"), "migrationOnly": migration,
                           "blocks": list(blocks)})
        blocks.clear()

    for number, line in enumerate(lines, 1):
        if fence:
            if re.fullmatch(r"\s*" + re.escape(fence[0]) + "{" + str(len(fence)) + r",}\s*", line):
                blocks.append({"kind": "code", "language": language, "text": "\n".join(code)})
                fence, language, code = None, "", []
            else:
                code.append(line)
            continue
        match = re.match(r"^\s*(`{3,}|~{3,})(.*)$", line)
        if match:
            flush_prose()
            fence = match.group(1)
            info = match.group(2).strip().split()
            language = info[0].lower() if info else ""
            require(re.fullmatch(r"[a-z0-9_+-]*", language) is not None,
                    "Unsupported code-fence language token")
            require(language != "cherri-legacy" or migration, "Legacy example outside migration guide")
            continue
        match = re.match(r"^#{1,6}\s+(.+?)\s*#*\s*$", line)
        if match:
            flush_section()
            heading, section_line = match.group(1), number
        else:
            pending.append(line)
    require(fence is None, "Unterminated code fence in " + path)
    flush_section()
    require(output, "Empty documentation source: " + path)
    return output


def build_index_from_sources(sources, manifest):
    """Build canonical content from five compiler-owned pages, without filesystem I/O."""
    require(isinstance(sources, dict) and set(sources) == set(SOURCES),
            "Documentation source scope mismatch")
    require(all(isinstance(sources[path], bytes) for path in SOURCES),
            "Documentation sources must be exact bytes")
    sources = {path: sources[path] for path in SOURCES}
    actions = sources[ACTIONS].decode("utf-8")
    for label, key in (("Schema Fingerprint", "schemaFingerprint"),
                       ("Compiler Macro Fingerprint", "macroFingerprint")):
        observed = re.findall(r"\*\*" + label + r":\*\*\s*`([a-f0-9]{64})`", actions)
        require(observed == [manifest[key]], "Documentation " + label + " mismatch")
    index = {"formatVersion": 1, "languageVersion": manifest["languageVersion"],
             **{key: manifest[key] for key in ("docsCommit", "compilerCommit",
                                               "schemaFingerprint", "macroFingerprint")},
             "sourceFiles": [{"path": path, "sha256": hashlib.sha256(raw).hexdigest()}
                             for path, raw in sources.items()],
             "sections": [section for path, raw in sources.items()
                          for section in sections_for(path, raw, manifest["docsCommit"])]}
    require(len({section["id"] for section in index["sections"]}) == len(index["sections"]),
            "Duplicate documentation section")
    return index


def verify_output(output, receipt_path, manifest):
    raw = Path(output).read_bytes()
    index = json.loads(raw, object_pairs_hook=unique_object)
    receipt = json.loads(Path(receipt_path).read_bytes(), object_pairs_hook=unique_object)
    require(receipt.get("sha256") == hashlib.sha256(raw).hexdigest() and
            receipt.get("bytes") == len(raw), "Generated documentation digest mismatch")
    for key in ("docsCommit", "compilerCommit", "schemaFingerprint", "macroFingerprint", "languageVersion"):
        require(index.get(key) == manifest[key], "Stale generated documentation: " + key)
    require(index.get("formatVersion") == 1 and isinstance(index.get("sections"), list),
            "Invalid generated documentation schema")
    require(receipt.get("docsCommit") == index["docsCommit"] and
            receipt.get("compilerCommit") == index["compilerCommit"] and
            receipt.get("sections") == len(index["sections"]) and
            receipt.get("sourceFiles") == len(SOURCES), "Generation receipt metadata mismatch")
    sources = index.get("sourceFiles", [])
    require(len(sources) == len(SOURCES) and {row["path"] for row in sources} == set(SOURCES),
            "Generated documentation source scope mismatch")
    return {"status": "VERIFIED_BUNDLED_DOCUMENTATION", "docsCommit": index["docsCommit"],
            "compilerCommit": index["compilerCommit"], "sha256": receipt["sha256"]}


def main():
    root = Path(__file__).resolve().parents[2]
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, default=root /
                        "ios/CherriApp/Resources/Documentation/documentation-index.json")
    parser.add_argument("--metadata", type=Path, required=True)
    parser.add_argument("--verify-output", action="store_true")
    parser.add_argument("--receipt", type=Path)
    args = parser.parse_args()
    commit = git(root, "rev-parse", "HEAD").decode().strip()
    sources, manifest = compiler_sources(root, commit, check_local=True)
    index = build_index_from_sources(sources, manifest)
    payload = (json.dumps(index, ensure_ascii=False, indent=2) + "\n").encode("utf-8")
    require(len(payload) <= 2_000_000, "Documentation exceeds native reader limit")
    metadata = (json.dumps(manifest, sort_keys=True, indent=2) + "\n").encode()
    for path in (args.output, args.metadata, args.receipt):
        if path:
            require(not path.is_symlink() and not path.parent.is_symlink(), "Linked documentation artifact")
    if args.verify_output:
        require(args.receipt is not None, "Verification requires a generation receipt")
        result = verify_output(args.output, args.receipt, manifest)
        require(args.metadata.read_bytes() == metadata and args.output.read_bytes() == payload,
                "Stale generated documentation")
        print(json.dumps(result))
        return
    args.metadata.parent.mkdir(parents=True, exist_ok=True)
    args.metadata.write_bytes(metadata)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_bytes(payload)
    print(json.dumps({"docsCommit": index["docsCommit"], "compilerCommit": index["compilerCommit"],
                      "sourceFiles": len(index["sourceFiles"]), "sections": len(index["sections"]),
                      "bytes": len(payload), "sha256": hashlib.sha256(payload).hexdigest()}))


if __name__ == "__main__":
    main()
