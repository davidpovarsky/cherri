#!/usr/bin/env python3
"""Prepare the real synthetic document for the isolated native-source UI test.

Requires an already booted, dedicated Cherri simulator with the tested app
installed. Does not edit app preferences, bypass DocumentGroup, or reset a
simulator. Run after installing the exact candidate and before the UI test.
"""
import argparse
import json
from pathlib import Path
import subprocess

FIXTURE = 'let settings = {"age": 25, "values": ["first", "second"]}\nshow(settings["age"])\n'
EDITED_FIXTURE = FIXTURE.replace('"first"', '"changed"')
FILENAME = "NativeComplexFixture.cherri"
BUNDLE = "org.cherrilang.Cherri"


def simctl(*arguments):
    return subprocess.check_output(["xcrun", "simctl", *arguments], text=True, timeout=30).strip()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("device", help="UDID of a dedicated Cherri complex-source acceptance simulator")
    parser.add_argument("--reset-own-fixture", action="store_true",
                        help="Reset only the exact known fixture produced by the preceding test")
    args = parser.parse_args()
    inventory = json.loads(simctl("list", "devices", "booted", "-j"))
    matches = [d for devices in inventory["devices"].values() for d in devices
               if d["udid"] == args.device and d["state"] == "Booted"]
    if len(matches) != 1 or not matches[0]["name"].startswith("Cherri complex source acceptance"):
        raise SystemExit("Use a booted, explicitly dedicated Cherri complex source acceptance simulator.")
    # Finish the preceding document session before inspecting or replacing
    # the known synthetic fixture, so autosave cannot race the reset.
    subprocess.run(["xcrun", "simctl", "terminate", args.device, BUNDLE],
                   capture_output=True, timeout=15)
    root = Path(simctl("get_app_container", args.device, BUNDLE, "data"))
    path = root / "Documents" / FILENAME
    path.parent.mkdir(exist_ok=True)
    data = FIXTURE.encode("utf-8")
    if path.exists():
        current = path.read_bytes()
        if current != data:
            if not args.reset_own_fixture or current != EDITED_FIXTURE.encode("utf-8"):
                raise SystemExit("Refusing to overwrite a non-matching document.")
            path.write_bytes(data)
    else:
        # Exclusive creation cannot overwrite another document.
        with path.open("xb") as file:
            file.write(data)
    simctl("openurl", args.device, path.as_uri())
    print(json.dumps({"device": args.device, "bundle": BUNDLE, "fixture": FILENAME,
                      "bytes": len(data), "handoff": "simctl openurl", "source": "synthetic"}))


if __name__ == "__main__":
    main()
