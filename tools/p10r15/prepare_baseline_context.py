#!/usr/bin/env python3
"""Select original B01 publication files; never publish or grant acceptance.

Supply an independently obtained publication digest, base/source identities and
a digest-pinned JSON object mapping the 21 original command labels to their
absolute receipt paths. All 64 originals must remain beneath --evidence-root.
The selector writes a new expected.json and locators.json outside that root and
the source. The source directory must already exist with no symlink components.
No source files are read and no Git, Go or network command is run.

Example (replace all uppercase values with independently selected originals):
  python3 -I -B tools/p10r15/prepare_baseline_context.py \
    --publication /ABS/result.original.json --publication-sha256 SHA256 \
    --receipt-locators /ABS/receipts.json --receipt-locators-sha256 SHA256 \
    --evidence-root /ABS --source-directory /mnt/development/projects/SOURCE \
    --base-sha BASE --source-sha SOURCE --source-tree TREE \
    --local-ref refs/heads/agent/LOCAL --published-ref refs/heads/agent/REMOTE \
    --output-directory /NEW/ABS/CONTEXT

The output JSON names CHERRI_BASELINE_EXPECTED, its digest and the manifest.
Pass them to the unchanged canonical acceptance runner at the selected source.
PREPARED_NOT_VERIFIED is only a byte selection: authentication, actual source
ownership/ancestry, publication commands and B01 acceptance remain that runner's
responsibility. Synthetic controls and other publication formats are not real
B01 evidence. This POSIX helper deliberately rejects symlinks and path aliases.
An I/O failure can leave an incomplete new output directory. That directory is
unverified; the pair is not an atomic publication and is never overwritten.
"""

import argparse
import hashlib
import json
import os
from pathlib import PurePosixPath
import re
import stat
import sys


LABELS = (
    "01-origin", "02-push-origin", "03-head-before", "04-tree-before",
    "05-branch-before", "06-status-before", "07-local-refs-before",
    "08-remote-refs-before", "09-destination-before", "10-push",
    "11-destination-after", "12-api-ref", "13-api-commit",
    "14-remote-refs-after", "15-local-refs-after", "16-head-after",
    "17-tree-after", "18-branch-after", "19-status-after",
    "20-origin-after", "21-push-origin-after",
)
MAX_BYTES = 64 * 1024 * 1024
MAX_ORIGINAL_BYTES = 4 * 1024 * 1024
REPOSITORY = "davidpovarsky/cherri"
SOURCE_ROOT = PurePosixPath("/mnt/development/projects")


class ContextError(ValueError):
    """A selected input cannot form the requested original context."""


def require(condition, message):
    if not condition:
        raise ContextError(message)


def exact_path(value):
    require(isinstance(value, str) and value.startswith("/") and
            not value.startswith("//") and "\x00" not in value,
            "absolute path with exactly one leading slash required")
    path = PurePosixPath(value)
    require(str(path) == value and ".." not in path.parts and value != "/",
            "path aliases and traversal are forbidden")
    return path


def within(parent, child):
    return child == parent or parent in child.parents


def directory_fd(path):
    """Open every component without following a symlink, including ancestors."""
    fd = os.open("/", os.O_RDONLY | os.O_DIRECTORY)
    try:
        for part in path.parts[1:]:
            next_fd = os.open(part, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW,
                              dir_fd=fd)
            os.close(fd)
            fd = next_fd
        return fd
    except BaseException:
        os.close(fd)
        raise


def read_file(path, root=None):
    if root is not None:
        require(within(root, path) and path != root, "original outside evidence root")
    parent = directory_fd(path.parent)
    try:
        fd = os.open(path.name, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK,
                     dir_fd=parent)
    finally:
        os.close(parent)
    try:
        before = os.fstat(fd)
        require(stat.S_ISREG(before.st_mode) and before.st_size <= MAX_ORIGINAL_BYTES,
                "original must be a bounded regular file")
        chunks, remaining = [], MAX_ORIGINAL_BYTES + 1
        while remaining:
            chunk = os.read(fd, min(remaining, 1024 * 1024))
            if not chunk:
                break
            chunks.append(chunk)
            remaining -= len(chunk)
        data = b"".join(chunks)
        after = os.fstat(fd)
        identity = lambda s: (s.st_dev, s.st_ino, s.st_size, s.st_mtime_ns, s.st_ctime_ns)
        require(len(data) <= MAX_ORIGINAL_BYTES and len(data) == before.st_size and
                identity(before) == identity(after), "original changed while reading")
        return data
    finally:
        os.close(fd)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def pin(data):
    return {"sha256": digest(data), "bytes": len(data)}


def decode(data):
    def unique(pairs):
        result = {}
        for key, value in pairs:
            require(key not in result, "duplicate JSON key")
            result[key] = value
        return result
    def invalid_constant(_):
        raise ContextError("nonfinite JSON number")
    return json.loads(data, object_pairs_hook=unique, parse_constant=invalid_constant)


def encoded(value):
    return (json.dumps(value, ensure_ascii=False, indent=2, sort_keys=True, allow_nan=False) + "\n").encode()


def hex_value(value, length):
    return isinstance(value, str) and re.fullmatch("[0-9a-f]{%d}" % length, value) is not None


def branch(value):
    return (isinstance(value, str) and value.startswith("refs/heads/agent/") and
            re.fullmatch(r"[A-Za-z0-9/_+.-]+", value) is not None and
            not any(part in ("", ".", "..") or part.startswith(".") or
                    part.endswith((".", ".lock")) for part in value.split("/")) and
            ".." not in value)


def prepare(args):
    require(os.name == "posix" and hasattr(os, "O_NOFOLLOW"), "POSIX no-follow I/O required")
    require(all(hex_value(getattr(args, key), length) for key, length in (
        ("base_sha", 40), ("source_sha", 40), ("source_tree", 40),
        ("publication_sha256", 64), ("receipt_locators_sha256", 64))), "invalid digest")
    require(args.base_sha != args.source_sha, "base must differ from selected source")
    require(branch(args.local_ref) and branch(args.published_ref), "agent branch refs required")
    evidence = exact_path(args.evidence_root)
    source = exact_path(args.source_directory)
    output = exact_path(args.output_directory)
    publication_path = exact_path(args.publication)
    locator_path = exact_path(args.receipt_locators)
    require(within(SOURCE_ROOT, source) and source != SOURCE_ROOT,
            "original Oracle source route required")
    source_fd = directory_fd(source)
    os.close(source_fd)
    require(not within(source, evidence) and not within(evidence, source),
            "evidence and source must be separate")
    require(not within(source, output) and not within(evidence, output),
            "output must be outside source and original evidence")
    publication_bytes = read_file(publication_path, evidence)
    require(digest(publication_bytes) == args.publication_sha256, "publication digest mismatch")
    locator_bytes = read_file(locator_path)
    require(digest(locator_bytes) == args.receipt_locators_sha256, "receipt locator digest mismatch")
    publication, receipts = decode(publication_bytes), decode(locator_bytes)
    require(isinstance(publication, dict) and isinstance(receipts, dict), "JSON objects required")
    require(publication.get("schema") == "cherri-oracle-atomic-create-only-publication/1" and
            publication.get("status") == "PUBLISHED_REMOTE_VERIFIED", "wrong publication evidence class")
    selected = {"sourceCommit": args.source_sha, "sourceTree": args.source_tree,
                "sourceDirectory": str(source), "localRef": args.local_ref, "ref": args.published_ref}
    require(all(publication.get(k) == v for k, v in selected.items()),
            "publication differs from independently selected identity")
    steps = publication.get("processes")
    require(isinstance(steps, list) and len(steps) == len(LABELS) and set(receipts) == set(LABELS),
            "exact original command inventory required")
    files = {"publication": pin(publication_bytes)}
    paths = {"publication": str(publication_path)}
    stream_ids, receipt_ids = {}, {}
    total = len(publication_bytes)
    seen_paths = {publication_path}

    def add_original(identifier, path_value, expected_bytes=None, expected_object=None):
        nonlocal total
        path = exact_path(path_value)
        require(path not in seen_paths, "original path reused")
        data = read_file(path, evidence)
        observed_pin = pin(data)
        if expected_bytes is not None:
            require(observed_pin == expected_bytes, "original stream digest or size mismatch")
        if expected_object is not None:
            require(encoded(decode(data)) == encoded(expected_object), "original process receipt mismatch")
        total += len(data)
        require(total <= MAX_BYTES, "original inventory exceeds 64 MiB")
        seen_paths.add(path)
        files[identifier], paths[identifier] = observed_pin, str(path)

    for label, step in zip(LABELS, steps):
        require(isinstance(step, dict) and step.get("label") == label,
                "original process order mismatch")
        stream_ids[label] = {}
        for stream in ("stdout", "stderr"):
            original = step.get(stream)
            require(isinstance(original, dict) and set(original) == {"path", "bytes", "sha256"} and
                    type(original["bytes"]) is int and original["bytes"] >= 0 and
                    hex_value(original["sha256"], 64), "invalid original stream locator")
            identifier = label + "." + stream
            add_original(identifier, original["path"],
                         expected_bytes={"bytes": original["bytes"], "sha256": original["sha256"]})
            stream_ids[label][stream] = identifier
        identifier = label + ".receipt"
        add_original(identifier, receipts[label], expected_object=step)
        receipt_ids[label] = identifier
    require(len(files) == 64, "exact 64-original inventory required")
    # Recheck originals and independently selected locators before creating output.
    for identifier, path in paths.items():
        require(pin(read_file(exact_path(path), evidence)) == files[identifier],
                "original changed before context creation")
    require(read_file(locator_path) == locator_bytes, "receipt locators changed during selection")
    manifest = {"schema": "cherri-baseline-locators/1", "sourceDirectory": str(source), "files": paths}
    manifest_bytes = encoded(manifest)
    expected = {
        "schema": "cherri-baseline-expected/1", "manifestSha256": digest(manifest_bytes),
        "baseSha": args.base_sha,
        "source": {"repository": REPOSITORY, "sha": args.source_sha, "tree": args.source_tree,
                   "local_ref": args.local_ref, "published_ref": args.published_ref},
        "publication": {"format": "oracle-atomic-create-only/1", "result": "publication",
                        "publisher_local_ref": args.local_ref, "streams": stream_ids, "receipts": receipt_ids},
        "files": files,
    }
    expected_bytes = encoded(expected)
    parent = directory_fd(output.parent)
    try:
        os.mkdir(output.name, 0o700, dir_fd=parent)
        out_fd = os.open(output.name, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW, dir_fd=parent)
        try:
            for name, data in (("locators.json", manifest_bytes), ("expected.json", expected_bytes)):
                fd = os.open(name, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW,
                             0o600, dir_fd=out_fd)
                with os.fdopen(fd, "wb") as handle:
                    handle.write(data)
                    handle.flush()
                    os.fsync(handle.fileno())
            os.fsync(out_fd)
        finally:
            os.close(out_fd)
    finally:
        os.close(parent)
    return {"status": "PREPARED_NOT_VERIFIED", "originalFiles": len(files), "originalBytes": total,
            "publicationSHA256": args.publication_sha256,
            "receiptLocatorsSHA256": args.receipt_locators_sha256,
            "sourceSHA": args.source_sha, "baseSHA": args.base_sha, "acceptanceGranted": False,
            "environment": {"CHERRI_BASELINE_EXPECTED": str(output / "expected.json"),
                            "CHERRI_BASELINE_EXPECTED_SHA256": digest(expected_bytes),
                            "CHERRI_BASELINE_MANIFEST": str(output / "locators.json")}}


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    for name in ("publication", "publication-sha256", "receipt-locators", "receipt-locators-sha256",
                 "evidence-root", "source-directory", "base-sha", "source-sha", "source-tree",
                 "local-ref", "published-ref", "output-directory"):
        parser.add_argument("--" + name, required=True)
    try:
        result = prepare(parser.parse_args(argv))
    except (ContextError, OSError, ValueError, TypeError) as error:
        print(json.dumps({"status": "REJECTED", "acceptanceGranted": False,
                          "error": str(error)}), file=sys.stderr)
        return 1
    print(json.dumps(result, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())
