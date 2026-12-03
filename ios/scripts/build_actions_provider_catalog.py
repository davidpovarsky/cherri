#!/usr/bin/env python3
"""Project shared Actions metadata into a disabled-by-default editor resource.

Declaration templates use the existing library producer. The availability
witness used to render a template is metadata, never an installation inventory
or permission to insert a call on a device.
"""
from __future__ import annotations

import argparse
import base64
import hashlib
import importlib.util
import json
from pathlib import Path
import tempfile
import os


ROOT = Path(__file__).resolve().parents[2]
RESOURCE = Path("ios/CherriApp/Resources/Actions/actions-provider-catalog.json")
INPUTS = (
    "tools/actions-app/actions_app.py",
    "tools/actions-app/source/4.0.1/actions-app-intents.json",
    "tools/actions-app/source/4.0.1/actions-app-discovery.json",
    "tools/actions-app/source/4.0.1/actions-app-native-descriptors.json",
)


def load_adapter(root: Path):
    spec = importlib.util.spec_from_file_location("cherri_editor_actions_source", root / INPUTS[0])
    if spec is None or spec.loader is None:
        raise ValueError("Shared Actions producer is unavailable")
    adapter = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(adapter)
    return adapter


def template_target(adapter, row: dict) -> dict | None:
    """Find a source-declared availability point, with no provider assertion."""
    for platform, key in adapter.PLATFORMS.items():
        rules = {**row.get("availability", {}).get("LNPlatformNameWildcard", {}),
                 **row.get("availability", {}).get(key, {})}
        introduced = rules.get("introducedVersion")
        if introduced is None:
            continue
        version = "0" if introduced == "*" else introduced
        if adapter.available(row, platform, version):
            return {"platform": platform, "osVersion": version}
    return None


def payload(root: Path = ROOT) -> dict:
    adapter = load_adapter(root)
    rows = adapter.load_authoring_source()
    shared = adapter.catalog(rows)
    originals = {row["shortcutActionIdentifier"]: row for row in rows}
    actions = []
    for row in shared["actions"]:
        identifier = row.get("shortcutActionIdentifier")
        name = row.get("cherriName")
        descriptor = row.get("appIntentDescriptor")
        intent = descriptor["AppIntentIdentifier"] if descriptor else row["intentIdentifier"]
        declarations = {}
        if row["authoringStatus"] == "DESCRIPTOR_ONLY_CALL":
            original = originals[identifier]
            target = template_target(adapter, original)
            if target is not None:
                declarations = {mode: adapter.library([original], target, mode)
                                for mode in ("legacy", "v2")}
        actions.append({
            "id": identifier or row["metadataContainerBundleIdentifier"] + ":" + intent,
            "intentIdentifier": intent,
            "shortcutActionIdentifier": identifier,
            "cherriName": name,
            "title": row["title"],
            "description": row.get("description", ""),
            "availability": row.get("availability", {}),
            "parameterCount": len(row["parameters"]),
            "authoringStatus": row["authoringStatus"],
            "canInsert": False,
            "declarations": declarations,
        })
    if len({row["id"] for row in actions}) != len(actions):
        raise ValueError("Duplicate shared action identity")
    return {
        "schema": "cherri.actions-app-editor-payload/v1",
        "bundleIdentifier": adapter.BUNDLE,
        "teamIdentifier": adapter.TEAM,
        "providerVersion": adapter.VERSION,
        "sourceInputs": {path: hashlib.sha256((root / path).read_bytes()).hexdigest()
                         for path in INPUTS},
        "catalogSchema": shared["schema"],
        "count": shared["count"],
        "parameterCount": shared["parameterCount"],
        "descriptorSourceCount": shared["descriptorSourceCount"],
        "discoveryOnlyCount": shared["discoveryOnlyCount"],
        "providerActivationIncluded": False,
        "nativeRuntimeVerified": False,
        "actions": actions,
    }


def render(root: Path = ROOT) -> bytes:
    # Exact payload bytes are retained so Swift can validate their digest without
    # relying on cross-language JSON whitespace/escaping or number serialization.
    body = json.dumps(payload(root), ensure_ascii=False, sort_keys=True,
                      separators=(",", ":")).encode("utf-8")
    envelope = {"schema": "cherri.actions-app-editor/v1",
                "payloadSHA256": hashlib.sha256(body).hexdigest(),
                "payloadBase64": base64.b64encode(body).decode("ascii")}
    return (json.dumps(envelope, sort_keys=True, indent=2) + "\n").encode("utf-8")


def verify(data: bytes, root: Path = ROOT) -> None:
    if data != render(root):
        raise ValueError("Actions editor resource differs from the current shared producer and data")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, default=ROOT / RESOURCE)
    parser.add_argument("--verify-output", action="store_true")
    args = parser.parse_args()
    expected = render()
    if args.verify_output:
        if args.output.read_bytes() != expected:
            raise SystemExit("Actions editor resource is stale; regenerate it from the shared producer")
    else:
        args.output.parent.mkdir(parents=True, exist_ok=True)
        fd, name = tempfile.mkstemp(prefix=".actions-catalog-", dir=args.output.parent)
        try:
            with os.fdopen(fd, "wb") as output:
                output.write(expected)
            os.replace(name, args.output)
        finally:
            Path(name).unlink(missing_ok=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
