#!/usr/bin/env python3
"""Read fixed Native24 originals and audit seven historical Core case events.

This is an evidence reader, not a release contract or a test runner. It does
not approve reuse, validate a current build, or modify source or evidence.
"""
from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path
import re
import sys

PINS = {
    "phase-receipt.json": {
        "bytes": 256267,
        "sha256": "c22dfed9f6c9bbcba4871bb3c3d03f05c11030387ff0a265fb56491a08eeb154"
    },
    "xcodebuild.process.original.json": {
        "bytes": 4963,
        "sha256": "191b8599e0e9fbc4d94e851bae61615f59471b1d0b2e7702c837baff470f29a3"
    },
    "xcodebuild.stdout.original": {
        "bytes": 56351,
        "sha256": "9b154727ae68dbc4fa1e1904ebff4dd3210b2da6283002488a86bbd8d46d40fb"
    },
    "xcodebuild.stderr.original": {
        "bytes": 24,
        "sha256": "23b50d81c65e172a3a39d38234b74de6d8015d338faa77094f07a2f4b38439d1"
    },
    "physical-closure.json": {
        "bytes": 12801,
        "sha256": "3e2309dd243704af6e8d89a57ccffe9737b39e870a3d08f7252f757e5d9105e7"
    },
    "warm-installed-current4a.json": {
        "bytes": 2904,
        "sha256": "f46833c7f1da16ee1c09a302f81d36f47f9323a74179956d6d2f7368c769b3b4"
    }
}
CORE7_EVENTS = {
    "CherriTests/CherriReleaseCoreIntegrationTests/testLinkedCoreMatchesCanonicalReleaseCatalog": [
        {
            "line": 38,
            "event": "started",
            "originalLine": "Test Case '-[CherriTests.CherriReleaseCoreIntegrationTests testLinkedCoreMatchesCanonicalReleaseCatalog]' started."
        },
        {
            "line": 40,
            "event": "passed",
            "originalLine": "Test Case '-[CherriTests.CherriReleaseCoreIntegrationTests testLinkedCoreMatchesCanonicalReleaseCatalog]' passed (0.123 seconds)."
        }
    ],
    "CherriTests/CherriReleaseCoreIntegrationTests/testLegacyAndV2CompileEditExportAndLosslessImportUseLiveBridge": [
        {
            "line": 32,
            "event": "started",
            "originalLine": "Test Case '-[CherriTests.CherriReleaseCoreIntegrationTests testLegacyAndV2CompileEditExportAndLosslessImportUseLiveBridge]' started."
        },
        {
            "line": 37,
            "event": "passed",
            "originalLine": "Test Case '-[CherriTests.CherriReleaseCoreIntegrationTests testLegacyAndV2CompileEditExportAndLosslessImportUseLiveBridge]' passed (0.127 seconds)."
        }
    ],
    "CherriTests/CherriReleaseCoreIntegrationTests/testRejectedCompileDoesNotPoisonTheNextRealCompile": [
        {
            "line": 43,
            "event": "started",
            "originalLine": "Test Case '-[CherriTests.CherriReleaseCoreIntegrationTests testRejectedCompileDoesNotPoisonTheNextRealCompile]' started."
        },
        {
            "line": 46,
            "event": "passed",
            "originalLine": "Test Case '-[CherriTests.CherriReleaseCoreIntegrationTests testRejectedCompileDoesNotPoisonTheNextRealCompile]' passed (0.132 seconds)."
        }
    ],
    "CherriTests/CherriReleaseCoreIntegrationTests/testNewJournalActionsCompileAndRoundTripThroughLinkedCore": [
        {
            "line": 41,
            "event": "started",
            "originalLine": "Test Case '-[CherriTests.CherriReleaseCoreIntegrationTests testNewJournalActionsCompileAndRoundTripThroughLinkedCore]' started."
        },
        {
            "line": 42,
            "event": "passed",
            "originalLine": "Test Case '-[CherriTests.CherriReleaseCoreIntegrationTests testNewJournalActionsCompileAndRoundTripThroughLinkedCore]' passed (0.199 seconds)."
        }
    ],
    "CherriTests/CherriReleaseCoreIntegrationTests/testBooksNativeCarriersAndLosslessWorkflowUseLiveBridge": [
        {
            "line": 19,
            "event": "started",
            "originalLine": "Test Case '-[CherriTests.CherriReleaseCoreIntegrationTests testBooksNativeCarriersAndLosslessWorkflowUseLiveBridge]' started."
        },
        {
            "line": 28,
            "event": "passed",
            "originalLine": "Test Case '-[CherriTests.CherriReleaseCoreIntegrationTests testBooksNativeCarriersAndLosslessWorkflowUseLiveBridge]' passed (0.712 seconds)."
        }
    ],
    "CherriTests/CherriReleaseCoreIntegrationTests/testBooksInvalidDurationAndRequiredReferencesAreRejectedByLiveBridge": [
        {
            "line": 15,
            "event": "started",
            "originalLine": "Test Case '-[CherriTests.CherriReleaseCoreIntegrationTests testBooksInvalidDurationAndRequiredReferencesAreRejectedByLiveBridge]' started."
        },
        {
            "line": 18,
            "event": "passed",
            "originalLine": "Test Case '-[CherriTests.CherriReleaseCoreIntegrationTests testBooksInvalidDurationAndRequiredReferencesAreRejectedByLiveBridge]' passed (0.467 seconds)."
        }
    ],
    "CherriTests/CherriReleaseCoreIntegrationTests/testCompileTimeMetadataSurvivesLiveCatalogBridge": [
        {
            "line": 29,
            "event": "started",
            "originalLine": "Test Case '-[CherriTests.CherriReleaseCoreIntegrationTests testCompileTimeMetadataSurvivesLiveCatalogBridge]' started."
        },
        {
            "line": 31,
            "event": "passed",
            "originalLine": "Test Case '-[CherriTests.CherriReleaseCoreIntegrationTests testCompileTimeMetadataSurvivesLiveCatalogBridge]' passed (0.023 seconds)."
        }
    ]
}
ORIGINAL_SOURCE = "4a60d29e9590f925059b464f9a2a8d30a919bb41"
ORIGINAL_BFT_SHA256 = "a4e435dba4f9a9f3665197247c4a6ada6407ad99034aba1102e0735a5e645ed1"


class EvidenceError(ValueError):
    pass


def require(condition, message):
    if not condition:
        raise EvidenceError(message)


def check_bytes(data, expected):
    require(len(data) == expected["bytes"], "original byte count differs")
    digest = hashlib.sha256(data).hexdigest()
    require(digest == expected["sha256"], "original SHA256 differs")
    return digest


def case_events(text):
    """Require one real start and one later PASS for each fixed selector."""
    found = {selector: [] for selector in CORE7_EVENTS}
    prefixes = {
        selector: "Test Case '-[CherriTests.CherriReleaseCoreIntegrationTests "
        + selector.rsplit("/", 1)[1] + "]' "
        for selector in CORE7_EVENTS
    }
    for number, line in enumerate(text.splitlines(), 1):
        for selector, prefix in prefixes.items():
            if not line.startswith(prefix):
                continue
            tail = line[len(prefix):]
            if tail == "started.":
                event = "started"
            else:
                match = re.fullmatch(
                    r"(passed|failed|skipped) \([0-9]+(?:\.[0-9]+)? seconds\)\.",
                    tail,
                )
                require(match is not None, "malformed terminal event: " + selector)
                event = match.group(1)
            found[selector].append({
                "line": number, "event": event, "originalLine": line,
            })
    for selector, events in found.items():
        require(
            [event["event"] for event in events] == ["started", "passed"],
            "missing, repeated, reversed or non-PASS events: " + selector,
        )
    return found


def audit(originals_dir):
    raw = {}
    verified = {}
    for name, pin in PINS.items():
        path = originals_dir / name
        require(path.is_file(), "missing original: " + name)
        require(path.stat().st_size == pin["bytes"], "original byte count differs: " + name)
        data = path.read_bytes()
        digest = check_bytes(data, pin)
        raw[name] = data
        verified[name] = {"bytes": len(data), "sha256": digest}

    observed = case_events(raw["xcodebuild.stdout.original"].decode("utf-8"))
    require(observed == CORE7_EVENTS, "fixed original event lines differ")
    phase = json.loads(raw["phase-receipt.json"])
    process = json.loads(raw["xcodebuild.process.original.json"])
    closure = json.loads(raw["physical-closure.json"])
    installed = json.loads(raw["warm-installed-current4a.json"])

    # These are observations from the pinned failed run, never current gates.
    return {
        "schema": "cherri-original-core7-evidence-audit/1",
        "status": "VERIFIED_PINNED_ORIGINAL_EVENTS",
        "auditScriptSHA256": hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        "scope": "original six file pins and seven started-then-passed events only",
        "originalsDirectory": str(originals_dir),
        "originalFiles": verified,
        "historicalSource": ORIGINAL_SOURCE,
        "historicalBFTReceiptSHA256": ORIGINAL_BFT_SHA256,
        "originalPhaseStatus": phase.get("status"),
        "originalProcessStatus": process.get("status"),
        "originalProcessExit": process.get("exitCode"),
        "originalWholeRunCaseCounts": closure.get("caseStatuses"),
        "originalPhysicalClosureStatus": closure.get("status"),
        "originalInstalledSource": installed.get("source"),
        "cases": [
            {"selector": selector, "status": "HISTORICAL_PASS", "events": observed[selector]}
            for selector in CORE7_EVENTS
        ],
        "currentSource": None,
        "finalBFT": None,
        "reuseApproved": False,
        "releaseAccepted": False,
        "nativeTestsExecuted": 0,
        "nativeAcceptanceCredit": False,
        "productionContractModified": False,
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--originals-dir", type=Path, required=True)
    args = parser.parse_args()
    try:
        result = audit(args.originals_dir)
    except (EvidenceError, OSError, UnicodeError, json.JSONDecodeError) as error:
        result = {
            "schema": "cherri-original-core7-evidence-audit/1",
            "status": "REJECTED",
            "error": str(error),
            "finalBFT": None,
            "reuseApproved": False,
            "releaseAccepted": False,
            "nativeAcceptanceCredit": False,
        }
        print(json.dumps(result, indent=2, sort_keys=True))
        return 2
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())
