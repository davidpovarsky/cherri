#!/usr/bin/env python3
"""Emit exact original-Pure #ref descriptors and observed Maps transport options.

Only retained immutable native observations are read. No workflow is rewritten,
and no native metadata, provider, location or entity operation is performed.
"""
from __future__ import annotations
import base64
import hashlib
import json
from pathlib import Path
import sys

METADATA_SHA256 = "d10bea6b40ca797fe12bee8414b73c4ff0273bccdff06e4d054422d8130543bc"
INTENTS = {"MapsShowPlacesInAppIntent", "StartNavigationIntent", "UpdateNavigationIntent"}
OPTIONS = ("driving", "walking", "transit", "cycling", "any")


def observed_lines():
    path = Path(__file__).resolve().parent / "native-observations/metadata.original.json"
    if path.is_symlink() or not path.is_file():
        raise ValueError("Native metadata must be an ordinary retained file")
    raw = path.read_bytes()
    if hashlib.sha256(raw).hexdigest() != METADATA_SHA256:
        raise ValueError("Observed native Maps metadata changed")
    native = json.loads(raw)["native"]
    if len(native) != 3:
        raise ValueError("Expected the three observed Maps descriptors")
    lines, seen = [], set()
    def encode(name, value):
        data = json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=False).encode()
        lines.append("#ref " + name + " " + base64.b64encode(data).decode("ascii"))
    transport = None
    for action in native:
        descriptor = action["descriptor"]
        intent = descriptor["AppIntentIdentifier"]
        if intent not in INTENTS or intent in seen or action["outerIdentifier"] != "com.apple.Maps." + intent:
            raise ValueError("Native Maps identity changed")
        expected = {"AppIntentIdentifier": intent, "BundleIdentifier": "com.apple.Maps",
                    "Name": "Maps", "TeamIdentifier": "0000000000"}
        if descriptor != expected or any(type(v) is not str for v in descriptor.values()):
            raise ValueError("Native descriptor strings changed")
        seen.add(intent)
        encode("pureMapsDescriptor" + intent, descriptor)
        if intent == "StartNavigationIntent":
            fields = [p for p in action["parameters"] if p["key"] == "transportationType"]
            if len(fields) != 1:
                raise ValueError("Native transportation parameter changed")
            transport = fields[0]["states"]
    if seen != INTENTS or transport is None or len(transport) != 5:
        raise ValueError("Native Maps profile changed")
    for observed, option in zip(transport, OPTIONS):
        expected = {"identifier": option, "value": option}
        if observed["input"] != option or observed["serialized"] != expected:
            raise ValueError("Observed transportation envelope changed")
        encode("pureMapsTransportation" + option[0].upper() + option[1:], observed["serialized"])
    return lines


def main():
    try:
        print("\n".join(observed_lines()))
    except (OSError, ValueError, KeyError, TypeError) as error:
        print(str(error), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
