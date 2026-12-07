#!/usr/bin/env python3
"""Emit exact original-Pure #ref declarations for the twelve observed Mail descriptors.

Only the immutable native contract is read. This does not discover accounts,
rewrite a workflow, construct a native action, or execute Mail.
"""
from __future__ import annotations
import base64
import hashlib
import json
from pathlib import Path
import sys

CONTRACT_SHA256 = "bf65a7d2a1137a24629673b703067133183cb70b26e4002e11bb1eae698d4dfa"


def descriptor_lines():
    path = Path(__file__).resolve().parent / "native-contract.json"
    if path.is_symlink() or not path.is_file():
        raise ValueError("Native contract must be an ordinary retained file")
    raw = path.read_bytes()
    if hashlib.sha256(raw).hexdigest() != CONTRACT_SHA256:
        raise ValueError("The observed native Mail contract changed")
    actions = json.loads(raw)["actions"]
    if len(actions) != 12:
        raise ValueError("Expected the twelve observed Mail intent descriptors")
    lines = []
    seen = set()
    for action in actions:
        intent, descriptor = action["intent"], action["descriptor"]
        if intent in seen or action["identifier"] != "com.apple.mail." + intent:
            raise ValueError("Native action identity changed")
        seen.add(intent)
        expected = {"TeamIdentifier": "0000000000", "BundleIdentifier": "com.apple.mail",
                    "Name": "Mail", "AppIntentIdentifier": intent}
        if descriptor != expected or any(type(v) is not str for v in descriptor.values()):
            raise ValueError("Native descriptor strings changed")
        encoded = base64.b64encode(json.dumps(descriptor, sort_keys=True, separators=(",", ":"),
                                             ensure_ascii=False).encode()).decode("ascii")
        lines.append("#ref pureMailDescriptor" + intent + " " + encoded)
    return lines


def main():
    try:
        print("\n".join(descriptor_lines()))
    except (OSError, ValueError, KeyError, TypeError) as error:
        print(str(error), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
