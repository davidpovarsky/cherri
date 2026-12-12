#!/usr/bin/env python3
"""Synthetic controls for the bounded original-evidence reader; no Native tests."""
import hashlib
import json
from pathlib import Path
import unittest

from audit_original_core7 import CORE7_EVENTS, EvidenceError, case_events, check_bytes


def synthetic_lines():
    return [
        event["originalLine"]
        for events in CORE7_EVENTS.values()
        for event in events
    ]


class OriginalEvidenceControls(unittest.TestCase):
    def assert_rejected(self, lines):
        with self.assertRaises(EvidenceError):
            case_events("\n".join(lines))

    def test_seven_complete_synthetic_pairs(self):
        self.assertEqual(len(case_events("\n".join(synthetic_lines()))), 7)

    def test_missing_start_is_rejected(self):
        self.assert_rejected(synthetic_lines()[1:])

    def test_pass_before_start_is_rejected(self):
        lines = synthetic_lines()
        lines[0], lines[1] = lines[1], lines[0]
        self.assert_rejected(lines)

    def test_duplicate_start_is_rejected(self):
        lines = synthetic_lines()
        lines.insert(1, lines[0])
        self.assert_rejected(lines)

    def test_duplicate_pass_is_rejected(self):
        lines = synthetic_lines()
        lines.insert(2, lines[1])
        self.assert_rejected(lines)

    def test_failed_terminal_is_rejected(self):
        lines = synthetic_lines()
        lines[1] = lines[1].replace(" passed ", " failed ")
        self.assert_rejected(lines)

    def test_skipped_terminal_is_rejected(self):
        lines = synthetic_lines()
        lines[1] = lines[1].replace(" passed ", " skipped ")
        self.assert_rejected(lines)

    def test_comment_quoting_pass_is_not_an_event(self):
        lines = synthetic_lines()
        lines[1] = "comment: " + lines[1]
        self.assert_rejected(lines)

    def test_ui_case_cannot_replace_a_core_case(self):
        lines = synthetic_lines()
        lines[0] = lines[0].replace("CherriReleaseCoreIntegrationTests", "NativeWorkspaceLayoutUITests")
        lines[1] = lines[1].replace("CherriReleaseCoreIntegrationTests", "NativeWorkspaceLayoutUITests")
        self.assert_rejected(lines)

    def test_malformed_matching_event_is_rejected(self):
        lines = synthetic_lines()
        lines[1] = lines[1].replace(" passed ", " succeeded ")
        self.assert_rejected(lines)

    def test_complete_synthetic_bytes_match(self):
        raw = b"synthetic evidence\n"
        expected = {"bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest()}
        self.assertEqual(check_bytes(raw, expected), expected["sha256"])

    def test_same_size_byte_change_is_rejected(self):
        raw = b"synthetic evidence\n"
        expected = {"bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest()}
        with self.assertRaises(EvidenceError):
            check_bytes(b"S" + raw[1:], expected)

    def test_truncated_evidence_is_rejected(self):
        raw = b"synthetic evidence\n"
        expected = {"bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest()}
        with self.assertRaises(EvidenceError):
            check_bytes(raw[:-1], expected)


if __name__ == "__main__":
    suite = unittest.defaultTestLoader.loadTestsFromTestCase(OriginalEvidenceControls)
    names = [test.id().rsplit(".", 1)[1] for test in suite]
    result = unittest.TextTestRunner(verbosity=2).run(suite)
    report = {
        "schema": "cherri-original-core7-synthetic-controls/1",
        "status": "PASS" if result.wasSuccessful() else "FAIL",
        "kind": "synthetic parser and integrity controls",
        "tests": names,
        "testsRun": result.testsRun,
        "failures": len(result.failures),
        "errors": len(result.errors),
        "skipped": len(result.skipped),
        "auditScriptSHA256": hashlib.sha256(
            (Path(__file__).parent / "audit_original_core7.py").read_bytes()
        ).hexdigest(),
        "controlsScriptSHA256": hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        "nativeTestsExecuted": 0,
        "nativeAcceptanceCredit": False,
        "reuseApproved": False,
        "finalBFT": None,
    }
    print(json.dumps(report, indent=2, sort_keys=True))
    raise SystemExit(0 if result.wasSuccessful() else 1)
