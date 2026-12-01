"""Prepare and assemble authentic complete-cohort originals without native execution.

The unchanged seven original parsers, packet graph checks, live-signing parser
and semantic replay remain authoritative. This module never grants a native
acceptance tier. Independent Go intake authenticates producer and owner custody.
"""
from __future__ import annotations
import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import stat
import signal
import shutil
import sys
import time
from typing import Any

import native_complete_cohorts as cohorts
import native_complete_cohort_replay as replay
import native_complete_signing_fixtures as signing
from native_complete_cohort_observation import OriginalFiles, exact, keys
from native_go_fixture_stream import _decoded, _json, sha

PREPARED_SCHEMA = "cherri-native-complete-prepared-inputs/2"
OWNER_SCHEMA = "cherri-native-complete-case-owner/1"
OWNER_STATUS = "OBSERVATION_VERIFIED"
MAX_BYTES = replay.MAX_BUNDLE_BYTES
MAX_ORIGINAL_BYTES = 64 * 1024**2
ASSEMBLY_PROFILE = {"schema": "cherri-native-complete-assembly-profile/1",
    "wholeSeconds": 180, "finalReserveSeconds": 30,
    "availableRAMBytes": 2*1024**3, "liveOSReserveBytes": 512*1024**2,
    "maximumOutputAllocationBytes": 2*MAX_BYTES, "children": 0,
    "executionLocation": "EXISTING_GCP_ORIGINAL_CUSTODY", "nativeInvocation": False}
PIN_KEYS = frozenset(("path", "bytes", "sha256"))
PREPARED_KEYS = frozenset(("schema", "source", "packetToken", "contentMembers",
    "canonicalGoExports", "packetGoExport", "producerBindings", "liveSigningGoExport",
    "liveSigningBinding", "signingPolicy", "runtimeInputs", "independentIntakes"))
SIGNING_POLICY_KEYS = frozenset(("method", "signer", "childSeconds"))
CASE_KEYS = ("key", "requirement", "caseId", "variantId", "dialect", "buildProfile")
OWNER_EXPORT_KEYS = frozenset(("schema", "case", "context", "dispatch", "raw",
    "ownerOriginals", "libraryRows", "retainedFiles"))
SOURCE_KEYS = frozenset(("commitSha", "treeSha", "sourceReceiptSHA256"))

require = cohorts.require


def relative(value):
    require(type(value) is str and 0 < len(value.encode()) <= 2048
            and "\\" not in value and "\x00" not in value
            and not value.startswith("/") and str(PurePosixPath(value)) == value
            and all(part not in ("", ".", "..") for part in value.split("/")),
            "COMPLETE_RELATIVE_PATH")
    return value


def owned_root(value):
    p = Path(value)
    require(p.is_absolute() and ".." not in p.parts and p.is_dir()
            and not p.is_symlink() and p.resolve() == p, "COMPLETE_OWNED_ROOT")
    return p


def pin(raw, path):
    relative(path)
    return {"path": path, "bytes": len(raw), "sha256": sha(raw)}


def create(root, name, raw):
    root, name = owned_root(root), relative(name)
    p = root / name
    current = root
    for part in PurePosixPath(name).parts[:-1]:
        current /= part
        if current.exists():
            require(current.is_dir() and not current.is_symlink(), "OUTPUT_DIRECTORY")
        else:
            current.mkdir(mode=0o700)
    require(type(raw) is bytes and len(raw) <= MAX_ORIGINAL_BYTES, "OUTPUT_BYTE_BOUND")
    with p.open("xb") as f:
        os.chmod(p, 0o600)
        f.write(raw); f.flush(); os.fsync(f.fileno())
    require(p.read_bytes() == raw, "OUTPUT_READBACK")
    return pin(raw, name)


def encoded(value):
    return json.dumps(value, ensure_ascii=False, allow_nan=False,
                      sort_keys=True, separators=(",", ":")).encode() + b"\n"


def inventory(root):
    root = owned_root(root)
    result, total = {}, 0
    for p in sorted(root.rglob("*")):
        require(not p.is_symlink(), "BUNDLE_SYMLINK")
        if p.is_dir():
            continue
        st = p.lstat()
        require(stat.S_ISREG(st.st_mode), "BUNDLE_SPECIAL_FILE")
        name = relative(p.relative_to(root).as_posix())
        require(st.st_size <= MAX_ORIGINAL_BYTES and len(result) < 20000, "BUNDLE_MEMBER_BOUND")
        raw = p.read_bytes()
        require(len(raw) == st.st_size, "BUNDLE_FILE_CHANGED")
        total += len(raw)
        require(total <= MAX_BYTES, "BUNDLE_TOTAL_BOUND")
        result[name] = {"bytes": len(raw), "sha256": sha(raw)}
    return result


class PreparedInputs:
    """Recheck actual source-bound producer bytes; do not invent their authority."""
    def __init__(self, root, manifest_pin, source):
        self.root = owned_root(root)
        keys(source, SOURCE_KEYS, "PREPARED_SOURCE")
        replay._source_identity(source)
        raw = OriginalFiles(self.root).read(manifest_pin, 4 * 1024 * 1024)
        value = _json(raw)
        keys(value, PREPARED_KEYS, "PREPARED_KEYS")
        require(value["schema"] == PREPARED_SCHEMA and exact(value["source"], source),
                "PREPARED_SOURCE_BINDING")
        self.manifest, self.manifest_pin, self.source = value, dict(manifest_pin), dict(source)
        self.files = replay.BundleFiles(self.root, value["contentMembers"])
        require(manifest_pin["path"] not in value["contentMembers"],
                "PREPARED_NO_SELF_PIN")
        require(type(value["independentIntakes"]) is dict and set(value["independentIntakes"]) ==
                {"canonical", "packet", "liveSigning"}, "PREPARATION_INTAKES")
        # These exact external intake bytes are retained for the independent Go
        # verifier. Merely reading them does not authenticate the native phase.
        for item in value["independentIntakes"].values():
            self.files.json(item, 16 * 1024 * 1024)
        groups = {g for g, _, _ in cohorts.GROUPS}
        require(type(value["canonicalGoExports"]) is dict and
                set(value["canonicalGoExports"]) == groups, "PREPARATION_SEVEN_GROUPS")
        keys(value["producerBindings"], {"canonical", "packet"}, "PREPARATION_PRODUCERS")
        require(set(value["producerBindings"]["canonical"]) == groups,
                "PREPARATION_SEVEN_BINDINGS")
        streams = {}
        for group, _, _ in cohorts.GROUPS:
            module, _ = cohorts.protocol(group)
            record = value["canonicalGoExports"][group]
            original = replay._producer(self.files, record,
                value["producerBindings"]["canonical"][group], source, module.EXPORT_COMMAND)
            streams[group] = (original, record["originals"]["stdout"]["sha256"])
        self.exports = cohorts.collect_exports(streams)
        self.variants = {row["key"]: row for row in cohorts.execution_variants(self.exports)}
        self.export_by_key = {row.key: row for row in self.exports}
        packet_raw = replay._producer(self.files, value["packetGoExport"],
            value["producerBindings"]["packet"], source, cohorts.PACKET_COMMAND)
        self.packets = cohorts.collect_packets(packet_raw, sha(packet_raw), self.exports,
            compiler_commit=source["commitSha"], compiler_tree=source["treeSha"],
            packet_token=value["packetToken"])
        self.packet_originals = replay._marker_originals(packet_raw,
            cohorts.PACKET_MARKER_TEXT, cohorts.PACKET_MARKER)
        live = value["liveSigningBinding"]
        keys(live, {"producer", "attemptNonce", "testProcessId", "testProcessOriginals"},
             "PREPARATION_LIVE_SIGNING_BINDING")
        require(type(live["testProcessId"]) is int and live["testProcessId"] > 1
                and type(live["testProcessOriginals"]) is list and live["testProcessOriginals"],
                "PREPARATION_ACTUAL_SIGNING_TEST_PROCESS")
        for item in live["testProcessOriginals"]:
            self.files.read(item)
        replay._live_command(live)
        live_raw = replay._producer(self.files, value["liveSigningGoExport"],
                                   live["producer"], source, None)
        self.live = signing.collect_live_signing(live_raw, sha(live_raw), root=self.root,
            compiler_commit=source["commitSha"], attempt_nonce=live["attemptNonce"],
            test_process_pid=live["testProcessId"])
        self.live_originals = replay._marker_originals(live_raw, signing.MARKER_TEXT, signing.MARKER)
        nonsigning = {key for key, row in self.variants.items() if row["group"] != "signing"}
        require(len(nonsigning) == 139, "EXACT_139_PER_CASE_SIGNING_VARIANTS")
        policy = value["signingPolicy"]
        keys(policy, SIGNING_POLICY_KEYS, "EXACT_SIGNING_POLICY")
        keys(policy["signer"], PIN_KEYS, "EXACT_SIGNER_BINARY_PIN")
        require(policy["method"] == "owned-case-shortcuts-sign/1" and
                type(policy["childSeconds"]) is int and policy["childSeconds"] == 120 and
                policy["signer"]["path"] == "/usr/bin/shortcuts" and
                type(policy["signer"]["bytes"]) is int and 0 < policy["signer"]["bytes"] <= 64*1024**2 and
                type(policy["signer"]["sha256"]) is str and re.fullmatch("[0-9a-f]{64}", policy["signer"]["sha256"]),
                "UNCHANGED_SIGNER_PATH_AND_ORIGINAL_120S_BOUND")
        require(type(value["runtimeInputs"]) is dict and
                set(value["runtimeInputs"]) == {key for key, row in self.variants.items()
                    if row["inputContract"]["mode"] in
                    ("recorded-nonempty-caller-dictionary", "recorded-original-image-input")},
                "EXACT_RECORDED_RUNTIME_INPUTS")
        self.files.finish()

    def unchanged(self):
        raw = OriginalFiles(self.root).read(self.manifest_pin, 4 * 1024 * 1024)
        require(exact(_json(raw), self.manifest), "PREPARATION_MANIFEST_CHANGED")
        # BundleFiles.finish authenticates unconsumed members; use a fresh
        # reader here so already-read files are also rehashed at closure.
        replay.BundleFiles(self.root, self.manifest["contentMembers"]).finish()

    def case(self, key):
        require(key in self.variants, "UNKNOWN_COMPLETE_VARIANT")
        variant = self.variants[key]
        export = self.export_by_key[variant["requirement"] + "/" + variant["caseId"]]
        if export.group == "signing":
            live_key = export.case_id + "/" + variant["variantId"]
            item = self.live[live_key]
            unsigned = (signing.blob(item["currentUnsigned"], 8 * 1024 * 1024)
                if set(item["currentUnsigned"]) == {"bytes", "sha256", "base64"} else
                _decoded(item["currentUnsigned"]["base64"], item["currentUnsigned"]["bytes"],
                         item["currentUnsigned"]["sha256"], 8 * 1024 * 1024))
            signed = signing.blob(item["signedArtifact"], 16 * 1024 * 1024)
            original = self.live_originals[signing.PARENT + "/" + live_key]
            name = item["currentName"]
            signature = {"kind": "original-live-signing-entry",
                         "producer": self.manifest["liveSigningGoExport"],
                         "entryKey": live_key, "recordSHA256": sha(original)}
        else:
            item = self.packets[key]
            unsigned = _decoded(item["unsignedBase64"], item["unsignedBytes"],
                                item["unsignedSHA256"], 8 * 1024 * 1024)
            original = self.packet_originals[cohorts.PACKET_PARENT + "/" + key]
            name = item["workflowName"]
            # This is a declared future operation, not a signature or native
            # receipt. The case owner invokes the original 120s signer once.
            signature = {"kind": "owned-case-shortcuts-sign/1", "unsignedSHA256": sha(unsigned),
                         "policy": self.manifest["signingPolicy"]}
            signed = None
        if signed is not None:
            require(len(signed) >= 16 and signed[:4] == b"AEA1" and any(signed[4:]),
                    "REAL_LIVE_SIGNED_CONTAINER")
        mode = variant["inputContract"]["mode"]
        seed = None
        if mode == "original-dictionary":
            spec = variant["inputContract"]
            seed = _decoded(spec["dictionaryJSONBase64"],
                len(cohorts.canonical(spec["dictionary"])), spec["dictionaryJSONSHA256"],
                16 * 1024 * 1024)
            require(exact(_json(seed), spec["dictionary"]), "ORIGINAL_INPUT_MATRIX_BYTES")
        elif mode in ("recorded-nonempty-caller-dictionary", "recorded-original-image-input"):
            seed = self.files.read(self.manifest["runtimeInputs"][key], 16 * 1024 * 1024)
            if mode == "recorded-nonempty-caller-dictionary":
                require(type(_json(seed)) is dict and bool(_json(seed)), "REAL_NONEMPTY_CALLER_INPUT")
            else:
                require(seed.startswith(b"\x89PNG\r\n\x1a\n"), "ACTUAL_PNG_INPUT")
        else:
            require(mode == "no-injected-input", "UNKNOWN_NATIVE_INPUT")
        return {"variant": variant, "export": export, "packet": item,
                "packetOriginal": original, "unsigned": unsigned, "signed": signed,
                "name": name, "signature": signature, "input": seed}


def validate_case_export(value, wanted, identity, source):
    keys(value, OWNER_EXPORT_KEYS, "CASE_EXPORT_FIELDS")
    require(value["schema"] == "cherri-native-complete-case-export/1"
            and exact(value["case"], {k: wanted[k] for k in CASE_KEYS}), "CASE_EXPORT_VARIANT")
    replay._case_context(value["context"], value["context"], source,
        {"nativeIdentity": identity}, "ios-imported-workflow-engine/1", wanted)
    require(type(value["retainedFiles"]) is dict and value["retainedFiles"],
            "CASE_EXPORT_RETAINED_FILES")
    return value


def assemble(prepared, case_roots, destination, native_identity, outer_custody):
    """Create one exact bundle; no command, native run, or semantic acceptance."""
    keys(native_identity, replay.NATIVE_IDENTITY_KEYS, "BUNDLE_NATIVE_IDENTITY")
    require(type(case_roots) is dict and set(case_roots) == set(prepared.variants),
            "ASSEMBLY_EXACT_149_CASES")
    keys(outer_custody, {"cases", "build"}, "ASSEMBLY_OUTER_CUSTODY")
    require(type(outer_custody["cases"]) is dict and
            set(outer_custody["cases"]) == set(prepared.variants), "EXACT_149_OUTER_SELECTIONS")
    out = Path(destination)
    owned_root(out.parent)
    source_roots = [prepared.root] + [owned_root(p) for p in case_roots.values()] + [
        owned_root(outer_custody["build"]["root"])] + [
        owned_root(p["root"]) for p in outer_custody["cases"].values()]
    require(out.is_absolute() and ".." not in out.parts and all(
        out != p and out not in p.parents and p not in out.parents for p in source_roots),
        "ASSEMBLY_SEPARATE_SOURCE_DESTINATION")
    out.mkdir(mode=0o700, exist_ok=False)
    files, case_pins, bindings, nonces, imported = {}, {}, {}, set(), set()
    def add(name, raw):
        relative(name)
        if name in files:
            require(exact(files[name], {"bytes": len(raw), "sha256": sha(raw)}) and
                    (out / name).read_bytes() == raw, "ASSEMBLY_COLLISION")
            return pin(raw, name)
        require(sum(v["bytes"] for v in files.values()) + len(raw) <= MAX_BYTES
                and len(files) < 20000, "ASSEMBLY_BOUNDS")
        result = create(out, name, raw); files[name] = {"bytes": len(raw), "sha256": sha(raw)}
        return result
    for name, info in prepared.manifest["contentMembers"].items():
        add(name, prepared.files.read(dict(info, path=name), MAX_ORIGINAL_BYTES))
    def custody(selected, prefix, expected_kind, expected_context=None):
        # These are independently selected original bytes. Their presence and
        # self-reported status alone do not establish provider authenticity.
        keys(selected, {"root", "contentMembers", "requestOriginal", "terminalOriginal",
                        "invocationResult", "invocationPlan", "launcherSource"}, "OUTER_CUSTODY_SELECTION")
        source_root = owned_root(selected["root"])
        require(inventory(source_root) == selected["contentMembers"],
                "OUTER_CUSTODY_COMPLETE_SELECTED_INVENTORY")
        originals = replay.BundleFiles(source_root, selected["contentMembers"])
        binding = {}
        for field in ("requestOriginal", "terminalOriginal", "invocationResult", "invocationPlan", "launcherSource"):
            raw = originals.read(selected[field], 16*1024**2)
            if field != "launcherSource":
                _json(raw)  # Full original JSON, never a fabricated job/status projection.
            binding[field] = dict(selected[field], path=prefix + "/" + selected[field]["path"])
        invocation = originals.json(selected["invocationResult"], 16*1024**2)
        invocation_plan = originals.json(selected["invocationPlan"], 4*1024**2)
        require(invocation.get("schema") == "cherri-native-complete-owned-invocation/1" and
                invocation.get("kind") == expected_kind and
                invocation_plan.get("schema") == "cherri-native-complete-invocation-plan/1" and
                invocation_plan.get("kind") == expected_kind, "OUTER_CUSTODY_KIND")
        if expected_context is not None:
            require(invocation.get("sourceCommitSha") == invocation_plan.get("sourceCommitSha") ==
                        expected_context["controllerCommitSha"] and
                    invocation.get("runId") == invocation_plan.get("runId") == expected_context["runId"] and
                    invocation.get("runNonce") == invocation_plan.get("runNonce") == expected_context["runNonce"],
                    "OUTER_CUSTODY_CASE_SELECTION_JOIN")
        for name, info in selected["contentMembers"].items():
            add(prefix + "/" + name, originals.read(dict(info, path=name), MAX_ORIGINAL_BYTES))
        originals.finish()
        require(inventory(source_root) == selected["contentMembers"], "OUTER_CUSTODY_CHANGED_DURING_COPY")
        binding["memberPrefix"] = prefix
        return binding
    custody_bindings = {"build": custody(outer_custody["build"], "custody/build", "build"), "cases": {}}
    for key in sorted(case_roots):
        root = owned_root(case_roots[key])
        raw = OriginalFiles(root).read({"path": "case-export.original.json",
            **file_pin(root / "case-export.original.json")}, 4 * 1024 * 1024)
        export = validate_case_export(_json(raw), prepared.variants[key], native_identity, prepared.source)
        context = export["context"]
        require(context["runNonce"] not in nonces and context["workflowUUID"].lower() not in imported,
                "ASSEMBLY_REPLAYED_CASE")
        nonces.add(context["runNonce"]); imported.add(context["workflowUUID"].lower())
        custody_bindings["cases"][key] = custody(outer_custody["cases"][key],
            "custody/case-" + context["runNonce"], "case", context)
        custody_bindings["cases"][key]["caseExport"] = add(
            "custody/case-" + context["runNonce"] + "/case-export.original.json", raw)
        case_files = OriginalFiles(root)
        for name, descriptor in export["retainedFiles"].items():
            keys(descriptor, {"input", "output"}, "RETAINED_FILE_MAPPING")
            require(descriptor["output"] == name, "RETAINED_FILE_OUTPUT")
            add(name, case_files.read(descriptor["input"], MAX_ORIGINAL_BYTES))
        owner_pin = export["ownerOriginals"]["ownerResult"]
        keys(owner_pin, PIN_KEYS, "EXACT_CLOSED_OWNER_PIN")
        require(owner_pin["path"] in files and exact(files[owner_pin["path"]],
            {"bytes": owner_pin["bytes"], "sha256": owner_pin["sha256"]}), "CLOSED_OWNER_RETAINED_PIN")
        owner = _json(OriginalFiles(out).read(owner_pin, 16 * 1024 * 1024))
        require(owner.get("schema") == OWNER_SCHEMA and owner.get("status") == OWNER_STATUS
                and owner.get("error") is None and owner.get("finalizationErrors") == []
                and owner.get("actualRuntimeDispatches") == 1
                and owner.get("formalAcceptanceGranted") is False, "CASE_OWNER_CLOSED")
        observation = {k: export[k] for k in ("case", "context", "dispatch", "raw", "ownerOriginals")}
        observation["schema"] = "cherri-native-complete-case-observation/1"
        path = "case-" + context["runNonce"] + ".original.json"
        observed_pin = add(path, encoded(observation))
        case_pins[key] = observed_pin
        bindings[key] = {k: export[k] for k in ("context", "dispatch", "raw", "ownerOriginals", "libraryRows")}
        bindings[key]["observation"] = observed_pin
    prepared.unchanged()
    manifest = {"schema": replay.BUNDLE_SCHEMA, "source": prepared.source,
        "executionProtocol": "ios-imported-workflow-engine/1",
        "acquisition": {"kind": "mac-owned-native-custody/1", "nativeIdentity": native_identity},
        "contentMembers": dict(files), "canonicalGoExports": prepared.manifest["canonicalGoExports"],
        "packetGoExport": prepared.manifest["packetGoExport"],
        "liveSigningGoExport": prepared.manifest["liveSigningGoExport"], "cases": case_pins}
    manifest_pin = add("bundle-manifest.original.json", encoded(manifest))
    require(inventory(out) == files, "ASSEMBLY_COMPLETE_PHYSICAL_CLOSURE")
    # Binding candidates are explicitly untrusted until Go authenticates the
    # original acquisition/owners. They are outside the immutable native bundle.
    return {"schema": "cherri-native-complete-assembly/1", "status": "ASSEMBLED_PENDING_INDEPENDENT_INTAKE",
        "source": prepared.source, "bundleManifest": manifest_pin, "members": files,
        "caseBindingCandidates": bindings, "nativeIdentity": native_identity,
        "outerCustodySelectionCandidates": custody_bindings,
        "outerProviderAuthenticationExecuted": False,
        "canonicalCaseCount": 122, "executionVariantCount": 149,
        "semanticReplayExecuted": False, "formalAcceptanceGranted": False}


def archive_bundle(root, archive_path, expected_members):
    """Write then fully stream-read one exact ZIP; no native acceptance."""
    import hashlib
    import zipfile
    root = owned_root(root); destination = Path(archive_path); owned_root(destination.parent)
    require(destination.is_absolute() and ".." not in destination.parts and
            not destination.exists() and root not in destination.parents,
            "CREATE_ONLY_EXTERNAL_BUNDLE_ZIP")
    require(inventory(root) == expected_members, "PRE_ARCHIVE_COMPLETE_INVENTORY")
    with destination.open("xb") as output:
        with zipfile.ZipFile(output, "w", compression=zipfile.ZIP_STORED, allowZip64=False) as archive:
            for name in sorted(expected_members):
                relative(name)
                archive.write(root / name, arcname=name)
                require(output.tell() <= MAX_BYTES, "ARCHIVE_BYTE_BOUND")
        output.flush(); os.fsync(output.fileno())
    require(destination.stat().st_size <= MAX_BYTES, "CLOSED_ARCHIVE_BYTE_BOUND")
    actual, expanded = {}, 0
    with zipfile.ZipFile(destination) as archive:
        infos = archive.infolist()
        require(len(infos) == len(expected_members) <= 20000, "ARCHIVE_EXACT_MEMBER_COUNT")
        for info in infos:
            name = relative(info.filename)
            require(name not in actual and not info.is_dir() and
                    stat.S_ISREG(info.external_attr >> 16) and
                    info.compress_type == zipfile.ZIP_STORED and
                    not (info.flag_bits & 1) and info.file_size <= MAX_ORIGINAL_BYTES,
                    "ARCHIVE_REGULAR_ORIGINAL")
            digest = hashlib.sha256(); length = 0
            with archive.open(info) as stream:
                while True:
                    chunk = stream.read(1024*1024)
                    if not chunk: break
                    length += len(chunk); expanded += len(chunk)
                    require(length <= MAX_ORIGINAL_BYTES and expanded <= MAX_BYTES, "ARCHIVE_EXPANDED_BOUND")
                    digest.update(chunk)
            actual[name] = {"bytes": length, "sha256": digest.hexdigest()}
    require(actual == expected_members and inventory(root) == expected_members,
            "ARCHIVE_EVERY_MEMBER_CRC_SHA_AND_SOURCE_CLOSURE")
    digest = hashlib.sha256(); length = 0
    with destination.open("rb") as stream:
        while True:
            chunk = stream.read(1024*1024)
            if not chunk: break
            length += len(chunk); require(length <= MAX_BYTES, "ARCHIVE_STREAM_BOUND"); digest.update(chunk)
    return {"path": str(destination), "bytes": length, "sha256": digest.hexdigest(),
            "expandedBytes": expanded, "members": actual, "providerAuthenticationExecuted": False,
            "nativeAcceptanceGranted": False}


def file_pin(path):
    p = Path(path)
    require(p.is_file() and not p.is_symlink(), "REGULAR_INPUT_REQUIRED")
    st = p.stat(); require(0 <= st.st_size <= MAX_ORIGINAL_BYTES, "FILE_BOUND")
    data = p.read_bytes(); require(len(data) == st.st_size, "FILE_CHANGED")
    return {"bytes": len(data), "sha256": sha(data)}


def execute_assembly(plan, started):
    keys(plan, {"preparedRoot", "preparedManifest", "source", "caseRoots",
                "destination", "nativeIdentity", "outerCustody", "archivePath", "receipt"}, "ASSEMBLY_PLAN")
    require(sys.platform.startswith("linux"), "EXISTING_GCP_ASSEMBLY_ROUTE")
    fields = {}
    for line in Path("/proc/meminfo").read_text().splitlines():
        name, value = line.split(":", 1); fields[name] = int(value.split()[0])*1024
    require(fields["MemAvailable"] >= ASSEMBLY_PROFILE["availableRAMBytes"], "ASSEMBLY_RAM_ADMISSION")
    parent = owned_root(Path(plan["destination"]).parent)
    free = shutil.disk_usage(parent).free
    require(free >= ASSEMBLY_PROFILE["maximumOutputAllocationBytes"] + ASSEMBLY_PROFILE["liveOSReserveBytes"],
            "ASSEMBLY_FULL_OUTPUT_PLUS_OS_RESERVE")
    prepared = PreparedInputs(plan["preparedRoot"], plan["preparedManifest"], plan["source"])
    require(time.monotonic() < started + ASSEMBLY_PROFILE["wholeSeconds"] -
            ASSEMBLY_PROFILE["finalReserveSeconds"], "ASSEMBLY_ACTIVE_RESERVE")
    result = assemble(prepared, plan["caseRoots"], plan["destination"], plan["nativeIdentity"], plan["outerCustody"])
    result["archive"] = archive_bundle(plan["destination"], plan["archivePath"], result["members"])
    result["profile"] = ASSEMBLY_PROFILE
    result["elapsedSeconds"] = time.monotonic() - started
    require(result["elapsedSeconds"] < ASSEMBLY_PROFILE["wholeSeconds"] and
            shutil.disk_usage(parent).free >= ASSEMBLY_PROFILE["liveOSReserveBytes"],
            "ASSEMBLY_FINAL_TIME_AND_CAPACITY")
    receipt = Path(plan["receipt"]); owned_root(receipt.parent)
    require(receipt.parent != Path(plan["destination"]), "EXTERNAL_ASSEMBLY_RECEIPT")
    with receipt.open("xb") as f:
        f.write(encoded(result)); f.flush(); os.fsync(f.fileno())
    print(json.dumps({"status": result["status"], "executionVariantCount": 149,
                      "formalAcceptanceGranted": False}))
    return 0


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--plan", required=True); args = parser.parse_args(argv)
    require(signal.getitimer(signal.ITIMER_REAL) == (0., 0.), "NO_FOREIGN_ASSEMBLY_TIMER")
    started = time.monotonic(); old = signal.getsignal(signal.SIGALRM)
    def deadline(sig, frame): raise TimeoutError("ASSEMBLY_WHOLE_DEADLINE")
    signal.signal(signal.SIGALRM, deadline)
    signal.setitimer(signal.ITIMER_REAL, ASSEMBLY_PROFILE["wholeSeconds"])
    try:
        with Path(args.plan).open("rb") as stream: raw = stream.read(4*1024**2+1)
        require(len(raw) <= 4*1024**2, "ASSEMBLY_PLAN_BOUND")
        return execute_assembly(_json(raw), started)
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0); signal.signal(signal.SIGALRM, old)


if __name__ == "__main__":
    raise SystemExit(main())
