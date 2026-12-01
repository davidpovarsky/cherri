"""Separate dedicated53 packet preparation and immutable original assembly.

This does not execute native work or authenticate provider self-reports. The
unchanged dedicated53 packet parser and semantic replay remain separate.
"""
from __future__ import annotations
import argparse
import json
import os
from pathlib import Path
import re
import shutil
import signal
import sys
import time

import native_complete_cohort_bundle as common
import native_complete_cohort_replay as common_replay
import dedicated53_packets as packets
import dedicated53_observation as observer
import dedicated53_replay as replay
from native_complete_cohort_observation import OriginalFiles, exact, keys
from native_go_fixture_stream import _json, sha

require = common.require
relative, owned_root, pin, create = common.relative, common.owned_root, common.pin, common.create
encoded, inventory, file_pin = common.encoded, common.inventory, common.file_pin
archive_bundle = common.archive_bundle
MAX_BYTES, MAX_ORIGINAL_BYTES = common.MAX_BYTES, common.MAX_ORIGINAL_BYTES
PIN_KEYS, SOURCE_KEYS, SIGNING_POLICY_KEYS = common.PIN_KEYS, common.SOURCE_KEYS, common.SIGNING_POLICY_KEYS
PREPARED_SCHEMA = "cherri-dedicated53-prepared-inputs/1"
OWNER_SCHEMA = "cherri-dedicated53-case-owner/1"
OWNER_STATUS = "OBSERVATION_VERIFIED"
PREPARED_KEYS = frozenset(("schema", "source", "packetToken", "contentMembers",
    "packetGoExport", "packetProducerBinding", "signingPolicy", "independentIntakes"))
OWNER_EXPORT_KEYS = frozenset(("schema", "case", "context", "dispatch", "registry", "raw",
    "workflowOriginals", "ownerOriginals", "libraryRows", "retainedFiles"))
ASSEMBLY_PROFILE = dict(common.ASSEMBLY_PROFILE, schema="cherri-dedicated53-assembly-profile/1")

class PreparedInputs:
    """Consume all 53 original packets with their source-bound producer originals."""
    def __init__(self, root, manifest_pin, source):
        self.root = owned_root(root)
        keys(source, SOURCE_KEYS, "D53_PREPARED_SOURCE")
        replay._source_identity(source)
        raw = OriginalFiles(self.root).read(manifest_pin, 4*1024**2)
        value = _json(raw)
        keys(value, PREPARED_KEYS, "D53_PREPARED_KEYS")
        require(value["schema"] == PREPARED_SCHEMA and exact(value["source"], source),
                "D53_PREPARED_SOURCE_BINDING")
        self.manifest, self.manifest_pin, self.source = value, dict(manifest_pin), dict(source)
        self.files = replay.BundleFiles(self.root, value["contentMembers"])
        require(manifest_pin["path"] not in value["contentMembers"], "D53_PREPARED_NO_SELF_PIN")
        keys(value["independentIntakes"], {"packet"}, "D53_INDEPENDENT_INTAKE_SELECTION")
        # Retain the external original; a self-reported PASS is not authority.
        self.files.json(value["independentIntakes"]["packet"], 16*1024**2)
        producer = value["packetProducerBinding"]
        require(producer.get("commandSeconds") == 180, "D53_ORIGINAL_PACKET_PRODUCER_BOUND")
        stream = replay._producer(self.files, value["packetGoExport"], producer, source, packets.COMMAND)
        checked = packets.parse_packets(stream, expected_sha256=sha(stream), packet_token=value["packetToken"])
        self.cases = {row["packet"]["fixtureId"]: row for row in checked}
        require(set(self.cases) == set(packets.CASE_BY_KEY) and len(self.cases) == 53,
                "D53_COMPLETE_ORIGINAL_CASE_INVENTORY")
        policy = value["signingPolicy"]
        keys(policy, SIGNING_POLICY_KEYS, "D53_EXACT_SIGNING_POLICY")
        keys(policy["signer"], PIN_KEYS, "D53_EXACT_SIGNER_BINARY_PIN")
        require(policy["method"] == "owned-dedicated53-role-shortcuts-sign/1" and
                type(policy["childSeconds"]) is int and policy["childSeconds"] == 120 and
                policy["signer"]["path"] == "/usr/bin/shortcuts" and
                type(policy["signer"]["bytes"]) is int and 0 < policy["signer"]["bytes"] <= 64*1024**2 and
                type(policy["signer"]["sha256"]) is str and re.fullmatch("[0-9a-f]{64}", policy["signer"]["sha256"]),
                "D53_UNCHANGED_SIGNER_PATH_AND_120S_BOUND")
        self.files.finish()

    def unchanged(self):
        raw = OriginalFiles(self.root).read(self.manifest_pin, 4*1024**2)
        require(exact(_json(raw), self.manifest), "D53_PREPARATION_MANIFEST_CHANGED")
        replay.BundleFiles(self.root, self.manifest["contentMembers"]).finish()

    def case(self, key):
        require(key in self.cases, "UNKNOWN_DEDICATED53_CASE")
        return self.cases[key]


def validate_case_export(value, wanted, identity, source):
    keys(value, OWNER_EXPORT_KEYS, "D53_CASE_EXPORT_FIELDS")
    packet = wanted["packet"]
    expected_case = {"key": packet["fixtureId"], "requirement": packet["requirement"],
                     "caseId": packet["caseId"], "variantId": "canonical"}
    require(value["schema"] == "cherri-dedicated53-case-export/1" and exact(value["case"], expected_case),
            "D53_CASE_EXPORT_ORIGINAL_CASE")
    observer.validate_registry(value["context"], value["registry"], wanted)
    context = value["context"]
    require(context["compilerCommitSha"] == source["commitSha"] and
            context["compilerTreeSha"] == source["treeSha"] and
            context["sourceReceiptSHA256"] == source["sourceReceiptSHA256"] and
            context["controllerCommitSha"] == identity["controllerCommitSha"] and
            context["runId"] == identity["runId"] and
            context["packetSHA256"] == sha(wanted["originalJSON"]), "D53_CASE_SOURCE_NATIVE_IDENTITY")
    roles = set(wanted["workflows"])
    keys(value["workflowOriginals"], roles, "D53_EXACT_ROLE_ORIGINALS")
    keys(value["libraryRows"], roles, "D53_EXACT_ROLE_LIBRARY_ROWS")
    keys(value["ownerOriginals"], replay.OWNER_KEYS, "D53_EXACT_OWNER_ORIGINALS")
    for field in replay.ROLE_OWNER_KEYS:
        keys(value["ownerOriginals"][field], roles, "D53_EXACT_ROLE_OWNER_RECEIPTS")
    require(type(value["retainedFiles"]) is dict and value["retainedFiles"],
            "D53_CASE_EXPORT_RETAINED_FILES")
    return value


def assemble(prepared, case_roots, destination, native_identity, outer_custody):
    """Create one exact bundle; no command, native run, or semantic acceptance."""
    keys(native_identity, common_replay.NATIVE_IDENTITY_KEYS, "BUNDLE_NATIVE_IDENTITY")
    require(type(case_roots) is dict and set(case_roots) == set(prepared.cases),
            "ASSEMBLY_EXACT_53_CASES")
    keys(outer_custody, {"cases", "build"}, "ASSEMBLY_OUTER_CUSTODY")
    require(type(outer_custody["cases"]) is dict and
            set(outer_custody["cases"]) == set(prepared.cases), "EXACT_53_OUTER_SELECTIONS")
    out = Path(destination)
    owned_root(out.parent)
    source_roots = [prepared.root] + [owned_root(p) for p in case_roots.values()] + [
        owned_root(outer_custody["build"]["root"])] + [
        owned_root(p["root"]) for p in outer_custody["cases"].values()]
    require(out.is_absolute() and ".." not in out.parts and all(
        out != p and out not in p.parents and p not in out.parents for p in source_roots),
        "ASSEMBLY_SEPARATE_SOURCE_DESTINATION")
    out.mkdir(mode=0o700, exist_ok=False)
    files, case_pins, bindings, nonces, imported, names = {}, {}, {}, set(), set(), set()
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
        export = validate_case_export(_json(raw), prepared.cases[key], native_identity, prepared.source)
        context = export["context"]
        require(context["runNonce"] not in nonces, "D53_ASSEMBLY_REPLAYED_NONCE")
        nonces.add(context["runNonce"])
        for entry in export["registry"].values():
            require(entry["workflowUUID"].lower() not in imported and entry["name"] not in names,
                    "D53_ASSEMBLY_REPLAYED_IMPORTED_IDENTITY")
            imported.add(entry["workflowUUID"].lower()); names.add(entry["name"])
        custody_bindings["cases"][key] = custody(outer_custody["cases"][key],
            "custody/case-" + context["runNonce"], "dedicated53", context)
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
        observation = {k: export[k] for k in ("case", "context", "dispatch", "registry", "raw", "workflowOriginals", "ownerOriginals")}
        observation["schema"] = replay.OBSERVATION_SCHEMA
        path = "case-" + context["runNonce"] + ".original.json"
        observed_pin = add(path, encoded(observation))
        case_pins[key] = observed_pin
        bindings[key] = {k: export[k] for k in ("context", "dispatch", "registry", "raw", "workflowOriginals", "ownerOriginals", "libraryRows")}
        bindings[key]["observation"] = observed_pin
    prepared.unchanged()
    manifest = {"schema": replay.BUNDLE_SCHEMA, "source": prepared.source,
        "executionProtocol": observer.PROTOCOL,
        "acquisition": {"kind": "mac-owned-native-custody/1", "nativeIdentity": native_identity},
        "contentMembers": dict(files), "packetGoExport": prepared.manifest["packetGoExport"], "cases": case_pins}
    manifest_pin = add("bundle-manifest.original.json", encoded(manifest))
    require(inventory(out) == files, "ASSEMBLY_COMPLETE_PHYSICAL_CLOSURE")
    # Binding candidates are explicitly untrusted until Go authenticates the
    # original acquisition/owners. They are outside the immutable native bundle.
    return {"schema": "cherri-dedicated53-assembly/1", "status": "ASSEMBLED_PENDING_INDEPENDENT_INTAKE",
        "source": prepared.source, "bundleManifest": manifest_pin, "members": files,
        "caseBindingCandidates": bindings, "nativeIdentity": native_identity,
        "outerCustodySelectionCandidates": custody_bindings,
        "outerProviderAuthenticationExecuted": False,
        "canonicalCaseCount": 53, "executionVariantCount": 53,
        "requirements": ["T01", "FN04", "M02"],
        "semanticReplayExecuted": False, "formalAcceptanceGranted": False}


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
    print(json.dumps({"status": result["status"], "executionVariantCount": 53,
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
