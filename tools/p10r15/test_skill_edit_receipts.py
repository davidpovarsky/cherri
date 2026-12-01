#!/usr/bin/env python3
"""Synthetic receipt-boundary controls through the actual public Skill wrappers.

The stand-in compiler supplies bytes and records calls; these tests do not claim
compiler, native Shortcut, signing-service, or installed-package acceptance.
"""
import base64
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest


REPO = Path(__file__).resolve().parents[2]
SKILL = REPO / "skills/cherri-shortcuts"
CASES = (
    ("success", b'{"ok":true,"details":{"ok":false}}', 0, True),
    ("pretty_success", b'{\n  "ok":\n    true\n}', 0, True),
    ("escaped_key_success", b'{"o\\u006b":true}', 0, True),
    ("false_with_nested_success", b'{"ok":false,"details":{"ok":true}}', 0, False),
    ("missing_with_nested_success", b'{"details":{"ok":true}}', 0, False),
    ("string_with_nested_success", b'{"ok":"true","details":{"ok":true}}', 0, False),
    ("object_with_nested_success", b'{"ok":{"ok":true}}', 0, False),
    ("false", b'{"ok":false}', 0, False),
    ("duplicate_key", b'{"ok":false,"o\\u006b":true}', 0, False),
    ("trailing_nul", b'{"ok":true}\x00', 0, False),
    ("embedded_nul", b'{"ok":true,"details":"a\x00b"}', 0, False),
    ("malformed_tail", b'{"ok":true,"details":[true,]}', 0, False),
    ("failed_process_with_success", b'{"ok":true}', 7, False),
)


STAND_IN = r'''#!/usr/bin/env python3
import base64, json, os, pathlib, sys
args = sys.argv[1:]
with open(os.environ["RECEIPT_CALLS"], "a") as log:
    log.write(json.dumps(args) + "\n")
if args[0] == "--capabilities-json":
    capabilities = json.loads(pathlib.Path(os.environ["RECEIPT_MANIFEST"]).read_text())
    capabilities.setdefault("protocolVersion", "1.0")
    print(json.dumps(capabilities))
elif args[0] in ("compile", "import", "sign"):
    output = next(value.split("=", 1)[1] for value in args if value.startswith("--output="))
    payload = {"compile": b"SYNTHETIC_UNSIGNED", "import": b'let value = text("synthetic")\n',
               "sign": b"AEA1SYNTHETIC_SIGNED"}[args[0]]
    pathlib.Path(output).write_bytes(payload)
elif args[0] == "verify-edit":
    # prepare-edit first uses build.sh's self-comparison. Exercise its final
    # original/candidate gate independently after that healthy inner build.
    if os.environ["RECEIPT_ROUTE"] == "prepare" and args[1] == args[2]:
        print('{"ok":true}')
    else:
        sys.stdout.buffer.write(base64.b64decode(os.environ["RECEIPT_BYTES"]))
        sys.exit(int(os.environ["RECEIPT_EXIT"]))
else:
    raise SystemExit("unexpected synthetic compiler command: " + args[0])
'''


class SkillEditReceiptTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory(prefix="cherri-edit-receipt-")
        self.addCleanup(self.temporary.cleanup)
        self.root = Path(self.temporary.name)
        self.compiler = self.root / "compiler"
        self.compiler.write_text(STAND_IN)
        self.compiler.chmod(0o700)

    def run_case(self, route, name, receipt, status, accepted):
        work = self.root / name
        work.mkdir()
        source = work / "input.cherri"
        original = work / "original.plist"
        output = work / "delivery.shortcut"
        policy = work / "policy.json"
        calls = work / "calls.jsonl"
        source.write_bytes(b'let value = text("source preserved")\n')
        original.write_bytes(b"SYNTHETIC_ORIGINAL")
        output.write_bytes(b"PREVIOUS_DELIVERY")
        policy.write_text("{}")
        before_source, before_original = source.read_bytes(), original.read_bytes()
        env = {key: value for key, value in os.environ.items()
               if not key.startswith(("CHERRI_", "RECEIPT_"))}
        env.update(SKILL_DIR=str(SKILL), CHERRI_HOME=str(work / "home"),
                   CHERRI_BIN=str(self.compiler), TMPDIR=str(work),
                   RECEIPT_CALLS=str(calls),
                   RECEIPT_MANIFEST=str(SKILL / "compatibility-manifest.json"),
                   RECEIPT_ROUTE=route, RECEIPT_BYTES=base64.b64encode(receipt).decode(),
                   RECEIPT_EXIT=str(status))
        if route == "prepare":
            workspace = work / "prepared"
            argv = ["sh", str(SKILL / "scripts/prepare-edit.sh"), str(original), str(workspace)]
        else:
            argv = ["sh", str(SKILL / "scripts/build.sh"), str(source), str(output)]
            if route == "signed":
                argv += ["--signed", "--original=" + str(original), "--allowed-delta=" + str(policy)]
            else:
                argv += ["--unsigned"]
        result = subprocess.run(argv, env=env, capture_output=True, timeout=15)
        events = [json.loads(line) for line in calls.read_text().splitlines()]
        signed = any(event[0] == "sign" for event in events)
        detail = (f"route={route}, case={name}, exit={result.returncode}, "
                  f"stdout={result.stdout!r}, stderr={result.stderr!r}, events={events!r}")
        self.assertEqual(source.read_bytes(), before_source, detail)
        self.assertEqual(original.read_bytes(), before_original, detail)
        if route == "prepare":
            self.assertEqual((workspace / "original/shortcut.plist").read_bytes(), before_original, detail)
            self.assertFalse(signed, detail)
        if accepted:
            self.assertEqual(result.returncode, 0, detail)
            if route != "prepare":
                expected = b"AEA1SYNTHETIC_SIGNED" if route == "signed" else b"SYNTHETIC_UNSIGNED"
                self.assertEqual(output.read_bytes(), expected, detail)
                self.assertEqual(signed, route == "signed", detail)
        else:
            self.assertNotEqual(result.returncode, 0, detail)
            self.assertIn(b"[CHERRI_EDIT_GATE_FAILED]", result.stderr, detail)
            self.assertFalse(signed, detail)
            if route != "prepare":
                self.assertEqual(output.read_bytes(), b"PREVIOUS_DELIVERY", detail)
            else:
                self.assertEqual(result.returncode, 5, detail)

    def test_unsigned_build_receipts(self):
        for case in CASES:
            with self.subTest(case=case[0]):
                self.run_case("unsigned", *case)

    def test_signed_build_receipts(self):
        for case in CASES:
            with self.subTest(case=case[0]):
                self.run_case("signed", *case)

    def test_prepare_edit_receipts(self):
        for case in CASES:
            with self.subTest(case=case[0]):
                self.run_case("prepare", *case)


if __name__ == "__main__":
    unittest.main()
