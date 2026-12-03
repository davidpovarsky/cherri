"""One-case diagnostic input admission; no cohort or signing records are made.

All custody/admission inputs below are prospective until their exact originals
exist. The packet compiler and the current observation controller have distinct
identities. An old compiler artifact cannot acquire the controller's provenance.
"""
from __future__ import annotations

import json
import os
from pathlib import Path
import re
import stat
import unicodedata

import native_complete_cohort_bundle as bundle
import native_complete_cohort_observation as observation
import native_complete_cohort_replay as replay
import native_file_diagnostic_protocol as protocol

require, keys, exact, sha = observation.require, observation.keys, observation.exact, bundle.sha
MAX_INPUTS = 64
MAX_INPUT_BYTES = 16 * 1024**2
PIN_KEYS = {"path", "bytes", "sha256"}
MANIFEST_KEYS = {"schema", "source", "caseId", "contentMembers", "packetOriginal",
                 "artifactAdmission", "signingAuthority", "signingSelection"}
PACKET_KEYS = {"schema", "caseId", "compilerSource", "workflowName", "source", "unsigned",
               "oracle", "actionPoints", "compileProducer", "compileCustody",
               "compilerBuildAuthority", "compileStdout", "compileStderr"}


def identity(path):
    s = Path(path).lstat()
    require(stat.S_ISREG(s.st_mode) and s.st_nlink == 1, "DIAGNOSTIC_REGULAR_SINGLE_LINK_INPUT")
    return {k: getattr(s, k) for k in ("st_dev", "st_ino", "st_mode", "st_uid", "st_gid",
                                    "st_size", "st_mtime_ns", "st_ctime_ns", "st_nlink")}


def absolute_original(pin, maximum):
    keys(pin, PIN_KEYS, "DIAGNOSTIC_ABSOLUTE_PIN")
    p = Path(pin["path"])
    require(type(pin["path"]) is str and p.is_absolute() and ".." not in p.parts
            and p.parent.resolve(strict=True) == p.parent, "DIAGNOSTIC_ABSOLUTE_PATH")
    before = identity(p)
    raw = observation.OriginalFiles(p.parent).read(dict(pin, path=p.name), maximum)
    require(identity(p) == before, "DIAGNOSTIC_ABSOLUTE_IDENTITY_CHANGED")
    return raw, before


def current_original(path, maximum):
    """A bounded original read for registry metadata whose current hash is unknown."""
    p = Path(path)
    require(p.is_absolute() and p.parent.resolve(strict=True) == p.parent,
            "CURRENT_DIAGNOSTIC_ORIGINAL_PARENT")
    before = identity(p)
    require(before["st_size"] <= maximum, "CURRENT_DIAGNOSTIC_ORIGINAL_BOUND")
    fd = os.open(p, os.O_RDONLY | os.O_NOFOLLOW)
    try:
        require({k: getattr(os.fstat(fd), k) for k in before} == before,
                "CURRENT_DIAGNOSTIC_ORIGINAL_OPEN_IDENTITY")
        with os.fdopen(os.dup(fd), "rb") as stream:
            raw = stream.read(maximum + 1)
        require(len(raw) == before["st_size"] and len(raw) <= maximum
                and {k: getattr(os.fstat(fd), k) for k in before} == before
                and identity(p) == before, "CURRENT_DIAGNOSTIC_ORIGINAL_CHANGED")
    finally:
        os.close(fd)
    return raw, before


def named_signed_import_filename(name):
    """Keep the requested UI identity verbatim in one portable filename."""
    require(type(name) is str and name and name == name.strip()
            and name not in (".", "..") and not name.endswith(".")
            and not any(c in "/\\:" or unicodedata.category(c) in
                        ("Cc", "Cf", "Cs", "Zl", "Zp") for c in name),
            "NAMED_SIGNED_IMPORT_NAME")
    filename = name + ".shortcut"
    require(len(filename.encode("utf-8")) <= 255,
            "NAMED_SIGNED_IMPORT_FILENAME_BOUND")
    return filename


def validate_named_signed_import(binding):
    """Re-read both distinct files; a copy never replaces signing authority."""
    keys(binding, {"schema", "expectedName", "original", "copy",
                   "signingRepeated", "nativeAcceptanceGranted"},
         "NAMED_SIGNED_IMPORT_BINDING_KEYS")
    require(binding["schema"] == "cherri-named-signed-import-copy/1"
            and binding["signingRepeated"] is False
            and binding["nativeAcceptanceGranted"] is False,
            "NAMED_SIGNED_IMPORT_BINDING_SCOPE")
    filename = named_signed_import_filename(binding["expectedName"])
    rows = [binding[k] for k in ("original", "copy")]
    for row in rows:
        keys(row, {"path", "bytes", "sha256", "identity"},
             "NAMED_SIGNED_IMPORT_FILE_KEYS")
        require(type(row["path"]) is str and Path(row["path"]).is_absolute()
                and ".." not in Path(row["path"]).parts
                and type(row["bytes"]) is int and 0 < row["bytes"] <= MAX_INPUT_BYTES
                and type(row["sha256"]) is str
                and re.fullmatch(r"[0-9a-f]{64}", row["sha256"]) is not None,
                "NAMED_SIGNED_IMPORT_FILE_PIN")
    source, target = (Path(row["path"]) for row in rows)
    require(target == source.parent / "named-import" / filename
            and target.name == filename and target.stem == binding["expectedName"],
            "NAMED_SIGNED_IMPORT_EXACT_PATH")
    raw = []
    for row in rows:
        data, physical = current_original(row["path"], MAX_INPUT_BYTES)
        require(physical == row["identity"] and len(data) == row["bytes"]
                and sha(data) == row["sha256"], "NAMED_SIGNED_IMPORT_CHANGED")
        raw.append(data)
    require(raw[0] == raw[1] and rows[0]["bytes"] == rows[1]["bytes"]
            and rows[0]["sha256"] == rows[1]["sha256"]
            and (rows[0]["identity"]["st_dev"], rows[0]["identity"]["st_ino"]) !=
                (rows[1]["identity"]["st_dev"], rows[1]["identity"]["st_ino"]),
            "NAMED_SIGNED_IMPORT_DISTINCT_IDENTICAL_COPY")
    return target


def materialize_named_signed_import(original_path, expected_name, expected_pin):
    """Create a named import copy while retaining the exact custody original."""
    filename = named_signed_import_filename(expected_name)
    keys(expected_pin, {"bytes", "sha256"}, "NAMED_SIGNED_IMPORT_EXPECTED_PIN_KEYS")
    require(type(expected_pin["bytes"]) is int and 0 < expected_pin["bytes"] <= MAX_INPUT_BYTES
            and type(expected_pin["sha256"]) is str
            and re.fullmatch(r"[0-9a-f]{64}", expected_pin["sha256"]) is not None,
            "NAMED_SIGNED_IMPORT_EXPECTED_PIN")
    source = Path(original_path)
    require(source.is_absolute() and ".." not in source.parts,
            "NAMED_SIGNED_IMPORT_ORIGINAL_PATH")
    raw, source_identity = current_original(source, MAX_INPUT_BYTES)
    require(len(raw) == expected_pin["bytes"] and sha(raw) == expected_pin["sha256"],
            "NAMED_SIGNED_IMPORT_ORIGINAL_PIN")
    directory = source.parent / "named-import"
    directory.mkdir(mode=0o700)
    target = directory / filename
    fd = os.open(target, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, 0o600)
    with os.fdopen(fd, "wb") as stream:
        stream.write(raw)
        stream.flush()
        os.fsync(stream.fileno())
    copied, copy_identity = current_original(target, MAX_INPUT_BYTES)
    require(copied == raw, "NAMED_SIGNED_IMPORT_COPY_BYTES")
    binding = {"schema": "cherri-named-signed-import-copy/1", "expectedName": expected_name,
        "original": dict(expected_pin, path=str(source), identity=source_identity),
        "copy": dict(expected_pin, path=str(target), identity=copy_identity),
        "signingRepeated": False, "nativeAcceptanceGranted": False}
    validate_named_signed_import(binding)
    return binding


def pin_same_bytes(left, right):
    return (type(left) is dict and type(right) is dict and
            type(left.get("bytes")) is int and left.get("bytes") == right.get("bytes") and
            left.get("sha256") == right.get("sha256"))


def validate_compilation(producer, admission, packet, source, unsigned, stdout, stderr):
    """Join the real registered diagnostic compiler receipt, never a callback.

    The shape is that of the retained original registered105 compile operation.
    A different producer schema needs its own source review, not a field rename.
    The independent custody and compiler build authority remain separately pinned.
    """
    require(type(producer) is dict and producer.get("schema_version") == 1,
            "DIAGNOSTIC_ACTUAL_COMPILE_SCHEMA")
    require(producer.get("exit_code") == 0 and type(producer.get("exit_code")) is int
            and producer.get("timed_out") is False and producer.get("parent_reaped") is True
            and producer.get("group_absent") is True and producer.get("source_stable") is True,
            "DIAGNOSTIC_ACTUAL_COMPILE_CLOSURE")
    require(type(producer.get("pid")) is int and producer["pid"] > 1
            and type(producer.get("fresh_compiles")) is int and producer["fresh_compiles"] == 1
            and all(type(producer.get(k)) is int and producer[k] == 0 for k in
                    ("new_builds", "tests", "native_executions", "source_edits"))
            and producer.get("historical_artifact_restored") is False
            and producer.get("old_11_action_input_substituted") is False,
            "DIAGNOSTIC_ACTUAL_SINGLE_REGISTERED_COMPILE")
    before, after = producer.get("source_before"), producer.get("source_after")
    require(type(before) is dict and exact(before, after)
            and before.get("sha") == packet["compilerSource"]["commitSha"]
            and before.get("tree") == packet["compilerSource"]["treeSha"]
            and before.get("status") == "", "DIAGNOSTIC_COMPILE_SOURCE_BEFORE_AFTER")
    require(pin_same_bytes(before.get("source"), packet["source"])
            and sha(source) == protocol.SOURCE_SHA256
            and exact(before.get("cli"), admission["compilerBinary"]),
            "DIAGNOSTIC_ACTUAL_COMPILER_AND_SOURCE")
    actual_unsigned = producer.get("unsigned")
    require(pin_same_bytes(actual_unsigned, packet["unsigned"])
            and len(unsigned) == actual_unsigned["bytes"] and sha(unsigned) == actual_unsigned["sha256"]
            and producer.get("native_action_count") == 105, "DIAGNOSTIC_ACTUAL_COMPILED_PRODUCT")
    argv = producer.get("argv")
    require(type(argv) is list and len(argv) == 6 and argv[0] == admission["compilerBinary"]["path"]
            and argv[1] == "compile" and Path(argv[2]).name == Path(protocol.SOURCE_PATH).name
            and argv[3:5] == ["--skip-sign", "-o"] and argv[5] == actual_unsigned["path"],
            "DIAGNOSTIC_ORIGINAL_COMPILE_ARGV")
    originals = producer.get("files")
    require(type(originals) is list and 1 <= len(originals) <= MAX_INPUTS, "DIAGNOSTIC_COMPILE_ORIGINALS")
    source_inputs = [v for v in originals if type(v) is dict and v.get("path") == argv[2]]
    require(len(source_inputs) == 1 and pin_same_bytes(source_inputs[0], packet["source"]),
            "DIAGNOSTIC_COMPILE_ARGV_SOURCE_BYTES")
    for suffix, data in (("stdout.original.txt", stdout), ("stderr.original.txt", stderr)):
        found = [v for v in originals if type(v) is dict and Path(v.get("path", "")).name == suffix]
        require(len(found) == 1 and found[0].get("bytes") == len(data)
                and found[0].get("sha256") == sha(data), "DIAGNOSTIC_COMPLETE_COMPILE_STREAM")
    # There is no success promotion of a missing/current-source compile. Only
    # this exact compiler source/product pair can pass the diagnostic admission.
    return {"compilerSource": packet["compilerSource"], "compilerBinary": admission["compilerBinary"],
            "unsigned": packet["unsigned"], "compilePerformedByThisReader": False,
            "sourceRelabelled": False, "nativeExecuted": False}


class DiagnosticInputs:
    def __init__(self, root, manifest_pin, source):
        self.root = bundle.owned_root(root)
        replay._source_identity(source)
        self.reader = observation.OriginalFiles(self.root)
        keys(manifest_pin, PIN_KEYS, "DIAGNOSTIC_MANIFEST_PIN")
        bundle.relative(manifest_pin["path"])
        self.manifest_pin = dict(manifest_pin)
        self.manifest_identity = identity(self.root / manifest_pin["path"])
        raw = self.reader.read(manifest_pin, 4 * 1024**2)
        require(identity(self.root / manifest_pin["path"]) == self.manifest_identity,
                "DIAGNOSTIC_MANIFEST_INITIAL_IDENTITY_CHANGED")
        self.manifest_raw = raw
        value = bundle._json(raw)
        keys(value, MANIFEST_KEYS, "FILE_DIAGNOSTIC_MANIFEST_KEYS")
        require(value["schema"] == protocol.MANIFEST_SCHEMA and value["caseId"] == protocol.CASE_ID
                and exact(value["source"], source), "FILE_DIAGNOSTIC_INPUT_SOURCE")
        self.manifest, self.source = value, dict(source)
        members = value["contentMembers"]
        require(type(members) is dict and 1 <= len(members) <= MAX_INPUTS
                and manifest_pin["path"] not in members, "DIAGNOSTIC_INPUT_INVENTORY")
        self.originals, self.identities = {}, {}
        total = 0
        for name, pin in members.items():
            keys(pin, {"bytes", "sha256"}, "DIAGNOSTIC_MEMBER_PIN")
            bundle.relative(name)
            p = self.root / name
            before = identity(p)
            data = self.reader.read(dict(pin, path=name), MAX_INPUT_BYTES)
            require(identity(p) == before, "DIAGNOSTIC_INPUT_IDENTITY_CHANGED")
            total += len(data)
            require(total <= MAX_INPUT_BYTES, "DIAGNOSTIC_TOTAL_INPUT_BOUND")
            self.originals[name], self.identities[name] = data, before
        packet_raw = self.read(value["packetOriginal"])
        packet = bundle._json(packet_raw)
        keys(packet, PACKET_KEYS, "FILE_DIAGNOSTIC_PACKET_KEYS")
        require(packet["schema"] == "cherri-native-file-unsigned-packet/1"
                and packet["caseId"] == protocol.CASE_ID and exact(packet["compilerSource"], source)
                and packet["workflowName"] == "qa-file-archive-zip-diagnostic-v2",
                "DIAGNOSTIC_REGISTERED_CASE_ONLY")
        source_raw, unsigned, oracle = (self.read(packet[k]) for k in ("source", "unsigned", "oracle"))
        require(len(source_raw) == 4684 and sha(source_raw) == protocol.SOURCE_SHA256,
                "DIAGNOSTIC_REGISTERED_SOURCE_BYTES")
        protocol.validate_graph(unsigned, oracle, packet["actionPoints"])
        admission = bundle._json(self.read(value["artifactAdmission"]))
        keys(admission, {"schema", "authorized", "scope", "packetOriginal", "compilerSource",
                        "compilerBinary", "compileProducer", "compileCustody", "compilerBuildAuthority",
                        "sourceReceipt", "sourceReview", "formalAcceptanceGranted"},
             "DIAGNOSTIC_COMPILE_ADMISSION_KEYS")
        require(admission["schema"] == "cherri-native-file-compiled-artifact-admission/1"
                and admission["authorized"] is True
                and admission["scope"] == "EXACT_REGISTERED105_DIAGNOSTIC_ORIGINALS_ONLY"
                and admission["formalAcceptanceGranted"] is False
                and exact(admission["packetOriginal"], value["packetOriginal"])
                and exact(admission["compilerSource"], source), "GENUINE_DIAGNOSTIC_COMPILE_ADMISSION")
        for key in ("compileProducer", "compileCustody", "compilerBuildAuthority"):
            require(exact(admission[key], packet[key]), "DIAGNOSTIC_COMPILE_AUTHORITY_PIN")
            self.read(packet[key])
        source_receipt = self.read(admission["sourceReceipt"])
        require(sha(source_receipt) == source["sourceReceiptSHA256"], "DIAGNOSTIC_SOURCE_RECEIPT_PIN")
        self.read(admission["sourceReview"])
        self.compile_binding = validate_compilation(bundle._json(self.read(packet["compileProducer"])),
            admission, packet, source_raw, unsigned, self.read(packet["compileStdout"]),
            self.read(packet["compileStderr"]))
        self.signing_authority = bundle._json(self.read(value["signingAuthority"]))
        self.packet_raw, self.packet = packet_raw, packet
        self.selected = {"caseId": protocol.CASE_ID, "name": packet["workflowName"],
            "source": source_raw, "unsigned": unsigned, "signed": None, "oracle": oracle,
            "actionPoints": packet["actionPoints"], "packetOriginal": packet_raw,
            "signature": None, "input": None}
        # Every declared original was read with its actual pin and identity;
        # additional/omitted paths cannot quietly change the admitted input set.
        actual_paths = set()
        for p in self.root.rglob("*"):
            require(not p.is_symlink(), "DIAGNOSTIC_INPUT_SYMLINK")
            if p.is_file():
                actual_paths.add(p.relative_to(self.root).as_posix())
        require(actual_paths == set(members) | {manifest_pin["path"]}, "DIAGNOSTIC_EXACT_INPUT_FILES")

    def read(self, pin):
        keys(pin, PIN_KEYS, "DIAGNOSTIC_CONTENT_PIN")
        name = pin["path"]
        require(name in self.originals and exact(self.manifest["contentMembers"][name],
                {"bytes": pin["bytes"], "sha256": pin["sha256"]}), "DIAGNOSTIC_CONTENT_MEMBER_JOIN")
        return self.originals[name]

    def case(self, key):
        require(key == protocol.CASE_ID, "UNKNOWN_FILE_DIAGNOSTIC_CASE")
        return self.selected

    def unchanged(self):
        require(identity(self.root / self.manifest_pin["path"]) == self.manifest_identity,
                "DIAGNOSTIC_MANIFEST_IDENTITY_CHANGED")
        require(observation.OriginalFiles(self.root).read(self.manifest_pin) == self.manifest_raw,
                "DIAGNOSTIC_MANIFEST_CHANGED")
        reader = observation.OriginalFiles(self.root)
        for name, old in self.originals.items():
            pin = dict(self.manifest["contentMembers"][name], path=name)
            require(identity(self.root / name) == self.identities[name]
                    and reader.read(pin, MAX_INPUT_BYTES) == old
                    and identity(self.root / name) == self.identities[name], "DIAGNOSTIC_ORIGINAL_CHANGED")
        actual = {p.relative_to(self.root).as_posix() for p in self.root.rglob("*") if p.is_file()}
        require(actual == set(self.originals) | {self.manifest_pin["path"]}, "DIAGNOSTIC_INPUT_SET_CHANGED")
