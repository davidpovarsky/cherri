"""Materialize exact source-bound producer originals for complete-cohort cases.

This is a new file-only preparation adapter. It does not compile, sign, import,
run a workflow, or authenticate provider self-reports. The unchanged original
parsers authenticate source/graph/process joins; Go independently authenticates
the external acquisition selection.
"""
from __future__ import annotations
import argparse
import json
import os
from pathlib import Path
import shutil
import signal
import sys
import time
import native_complete_cohort_bundle as bundle

require = bundle.require
PROFILE = {"schema": "cherri-native-complete-preparation-profile/1",
    "wholeSeconds": 120, "finalReceiptSeconds": 20,
    "originalBytes": 512*1024**2, "individualOriginalBytes": 64*1024**2,
    "controlReserveBytes": 8*1024**2, "liveOSReserveBytes": 512*1024**2,
    "availableRAMBytes": 2*1024**3, "children": 0, "nativeInvocation": False}
PLAN_KEYS = {"schema", "sourceRoot", "contentMembers", "manifest", "outputRoot"}


def available_memory():
    if sys.platform.startswith("linux"):
        fields = {}
        for line in Path("/proc/meminfo").read_text().splitlines():
            key, value = line.split(":", 1)
            fields[key] = int(value.split()[0])*1024
        return fields["MemAvailable"]
    raise ValueError("PREPARATION_EXISTING_LINUX_ROUTE_REQUIRED")


def prepare(plan, started):
    bundle.keys(plan, PLAN_KEYS, "PREPARATION_PLAN")
    require(plan["schema"] == "cherri-native-complete-preparation-plan/1", "PREPARATION_PLAN_VERSION")
    before_root = bundle.owned_root(plan["sourceRoot"])
    out = Path(plan["outputRoot"]); bundle.owned_root(out.parent)
    require(out.is_absolute() and ".." not in out.parts and not out.exists() and
            out != before_root and before_root not in out.parents and out not in before_root.parents,
            "SEPARATE_CREATE_ONLY_PREPARED_ROOT")
    manifest = plan["manifest"]
    bundle.keys(manifest, bundle.PREPARED_KEYS, "PREPARATION_MANIFEST_FIELDS")
    require(manifest["schema"] == bundle.PREPARED_SCHEMA and
            bundle.exact(manifest["contentMembers"], plan["contentMembers"]),
            "EXACT_PREPARATION_MEMBER_SELECTION")
    members = bundle.inventory(before_root)
    require(bundle.exact(members, plan["contentMembers"]), "COMPLETE_PREPARATION_INPUT_INVENTORY")
    manifest_raw = bundle.encoded(manifest)
    total = sum(item["bytes"] for item in members.values()) + len(manifest_raw)
    require(total <= PROFILE["originalBytes"], "PREPARATION_TOTAL_BOUND")
    free = shutil.disk_usage(out.parent).free
    require(free >= total + PROFILE["controlReserveBytes"] + PROFILE["liveOSReserveBytes"],
            "PREPARATION_EXACT_BYTES_PLUS_RESERVE")
    memory = available_memory()
    require(memory >= PROFILE["availableRAMBytes"], "PREPARATION_RAM_ADMISSION")
    out.mkdir(mode=0o700)
    result = {"schema": "cherri-native-complete-preparation/1", "status": "FAIL",
        "profile": PROFILE, "source": manifest["source"], "freeBefore": free,
        "availableRAMBytes": memory, "error": None, "children": 0,
        "nativeInvocation": False, "providerAuthenticationExecuted": False}
    # Controls are outside contentMembers and are never passed off as producer bytes.
    controls = out / "preparation-controls"; controls.mkdir(mode=0o700)
    try:
        bundle.create(controls, "plan.original.json", bundle.encoded(plan))
        bundle.create(controls, "owner.original.py", Path(__file__).read_bytes())
        bundle.create(controls, "profile.original.json", bundle.encoded(PROFILE))
        inputs = out / "inputs"; inputs.mkdir(mode=0o700)
        originals = bundle.replay.BundleFiles(before_root, members)
        for name, pin in members.items():
            require(time.monotonic() < started + PROFILE["wholeSeconds"] - PROFILE["finalReceiptSeconds"],
                    "PREPARATION_ACTIVE_DEADLINE")
            require(shutil.disk_usage(out).free >= PROFILE["liveOSReserveBytes"],
                    "PREPARATION_LIVE_RESERVE")
            raw = originals.read(dict(pin, path=name), PROFILE["individualOriginalBytes"])
            bundle.create(inputs, name, raw)
        manifest_pin = bundle.create(inputs, "prepared-manifest.original.json", manifest_raw)
        checked = bundle.PreparedInputs(inputs, manifest_pin, manifest["source"])
        require(len(checked.exports) == 122 and len(checked.variants) == 149,
                "ORIGINAL_122_149_PREPARATION")
        checked.unchanged()
        require(bundle.inventory(before_root) == members, "PREPARATION_INPUTS_CHANGED")
        expected = dict(members)
        expected["prepared-manifest.original.json"] = {"bytes": len(manifest_raw), "sha256": bundle.sha(manifest_raw)}
        require(bundle.inventory(inputs) == expected, "COMPLETE_PREPARED_OUTPUT_INVENTORY")
        result.update(status="PREPARED_EXACT_ORIGINALS", preparedRoot=str(inputs),
            preparedManifest=manifest_pin, outputInventory=expected,
            canonicalCaseCount=122, executionVariantCount=149,
            ordinarySignaturesProduced=0, ordinarySigningPolicy=manifest["signingPolicy"],
            liveSigningEntriesRetained=len(checked.live))
    except BaseException as error:
        result["error"] = {"type": type(error).__name__, "message": str(error)[:1200]}
    finally:
        result["elapsedSeconds"] = time.monotonic() - started
        result["freeAfter"] = shutil.disk_usage(out).free
        if result["elapsedSeconds"] >= PROFILE["wholeSeconds"]:
            result["status"] = "FAIL"
        pin = bundle.create(controls, "result.original.json", bundle.encoded(result))
        print(json.dumps({"status": result["status"], "result":
            dict(pin, path=str(controls / "result.original.json")), "nativeInvocation": False}))
    return 0 if result["status"] == "PREPARED_EXACT_ORIGINALS" else 1


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__); parser.add_argument("--plan", required=True)
    args = parser.parse_args(argv)
    require(signal.getitimer(signal.ITIMER_REAL) == (0., 0.), "NO_FOREIGN_PREPARATION_TIMER")
    old = signal.getsignal(signal.SIGALRM); started = time.monotonic()
    def timeout(sig, frame): raise TimeoutError("PREPARATION_WHOLE_DEADLINE")
    signal.signal(signal.SIGALRM, timeout); signal.setitimer(signal.ITIMER_REAL, PROFILE["wholeSeconds"])
    try:
        with Path(args.plan).open("rb") as stream: raw = stream.read(4*1024**2+1)
        require(len(raw) <= 4*1024**2, "PREPARATION_PLAN_SIZE")
        return prepare(bundle._json(raw), started)
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0); signal.signal(signal.SIGALRM, old)


if __name__ == "__main__":
    raise SystemExit(main())
