#!/usr/bin/env python3
"""Read App Intents metadata from an Actions app and every embedded extension.

This is discovery only. It neither constructs a Shortcut action descriptor nor
establishes installation, signing, parameter wire encoding or native execution.
The output is deterministic so retained original bundle metadata can reproduce it.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
from pathlib import Path
import plistlib
import stat
import sys


SCHEMA = "cherri.actions-app-discovery/v1"
BUNDLE = "com.sindresorhus.Actions"
MAX_METADATA_BYTES = 8 * 1024 * 1024
MAX_CONTAINERS = 32
IDENTITY_FIELDS = ("st_dev", "st_ino", "st_mode", "st_size", "st_mtime_ns", "st_ctime_ns")


def identity(value):
    return tuple(getattr(value, key) for key in IDENTITY_FIELDS)


def original_bytes(path: Path, limit: int) -> bytes:
    before = path.lstat()
    if not stat.S_ISREG(before.st_mode) or before.st_size > limit:
        raise ValueError("Expected a bounded regular metadata file: " + str(path))
    with path.open("rb") as stream:
        if identity(os.fstat(stream.fileno())) != identity(before):
            raise ValueError("Metadata identity changed before read: " + str(path))
        data = stream.read(limit + 1)
        if identity(os.fstat(stream.fileno())) != identity(before):
            raise ValueError("Metadata identity changed during read: " + str(path))
    if len(data) != before.st_size or identity(path.lstat()) != identity(before):
        raise ValueError("Metadata changed during read: " + str(path))
    return data


def unique_keys(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError("Duplicate metadata key: " + key)
        result[key] = value
    return result


def extract(app: Path) -> dict:
    app = app.resolve(strict=True)
    if not app.is_dir():
        raise ValueError("The app path is not a directory")
    # Fixed container depths cover native Mac and iOS bundle layouts. A recursive
    # search could silently read nested resources unrelated to an app extension.
    main_contents = app / "Contents" if (app / "Contents/Info.plist").is_file() else app
    containers = [app]
    for parent in (main_contents / "Extensions", main_contents / "PlugIns"):
        if not parent.exists():
            continue
        if parent.is_symlink() or not parent.is_dir():
            raise ValueError("An extension directory must be a real directory")
        for child in sorted(parent.iterdir()):
            if child.suffix != ".appex":
                continue
            if child.is_symlink() or not child.is_dir():
                raise ValueError("An extension must be a real directory")
            containers.append(child)
            if len(containers) > MAX_CONTAINERS:
                raise ValueError("Too many metadata containers")
    records, sources, seen, seen_enums = [], [], set(), set()
    provider_version = None
    for container in containers:
        contents = container / "Contents" if (container / "Contents/Info.plist").is_file() else container
        info_path = contents / "Info.plist"
        info_bytes = original_bytes(info_path, 256 * 1024)
        info = plistlib.loads(info_bytes)
        bundle = info.get("CFBundleIdentifier")
        version = info.get("CFBundleShortVersionString")
        if container == app:
            if bundle != BUNDLE or not isinstance(version, str) or not version:
                raise ValueError("Expected an identified Actions provider bundle")
            provider_version = version
        elif not isinstance(bundle, str) or not bundle.startswith(BUNDLE + ".") or version != provider_version:
            raise ValueError("Extension identity/version does not match the provider")
        metadata_path = contents / "Resources/Metadata.appintents/extract.actionsdata"
        if not metadata_path.exists() and contents == container:
            metadata_path = contents / "Metadata.appintents/extract.actionsdata"
        if not metadata_path.exists():
            continue
        metadata_bytes = original_bytes(metadata_path, MAX_METADATA_BYTES)
        metadata = json.loads(metadata_bytes, object_pairs_hook=unique_keys)
        actions = metadata.get("actions")
        if not isinstance(actions, dict):
            raise ValueError("The container has no App Intents action mapping")
        enums = metadata.get("enums", [])
        if not isinstance(enums, list):
            raise ValueError("The container enumeration metadata must be a list")
        enum_identifiers = set()
        for enumeration in enums:
            if (not isinstance(enumeration, dict)
                    or not isinstance(enumeration.get("identifier"), str)
                    or not enumeration["identifier"]):
                raise ValueError("Invalid enumeration identity")
            identifier = enumeration["identifier"]
            pair = (bundle, identifier)
            if pair in seen_enums:
                raise ValueError("Duplicate container/enumeration identity")
            seen_enums.add(pair)
            enum_identifiers.add(identifier)
            cases = enumeration.get("cases")
            if (not isinstance(cases, list) or not cases
                    or any(not isinstance(case, dict)
                           or not isinstance(case.get("identifier"), str)
                           or not case["identifier"] for case in cases)
                    or len({case["identifier"] for case in cases}) != len(cases)):
                raise ValueError("Invalid or duplicate enumeration cases")
        source = {"bundleIdentifier": bundle, "providerVersion": version,
                  "bundleBuild": info.get("CFBundleVersion"),
                  "supportedPlatforms": info.get("CFBundleSupportedPlatforms", []),
                  "infoPlistPath": info_path.relative_to(app).as_posix(),
                  "infoPlistSha256": hashlib.sha256(info_bytes).hexdigest(),
                  "metadataPath": metadata_path.relative_to(app).as_posix(),
                  "metadataBytes": len(metadata_bytes),
                  "metadataSha256": hashlib.sha256(metadata_bytes).hexdigest(),
                  "count": len(actions), "parameterCount": 0,
                  "enumCount": len(enums), "enums": enums}
        for key, value in sorted(actions.items()):
            if not isinstance(value, dict) or value.get("identifier") != key:
                raise ValueError("The action mapping key differs from its intent identifier")
            pair = (bundle, key)
            if pair in seen:
                raise ValueError("Duplicate container/intent identity")
            seen.add(pair)
            parameters = value.get("parameters")
            if not isinstance(parameters, list) or any(not isinstance(p, dict) or not isinstance(p.get("name"), str) for p in parameters):
                raise ValueError("Invalid parameter metadata")
            for parameter in parameters:
                value_type = parameter.get("valueType", {})
                if isinstance(value_type, dict) and "linkEnumeration" in value_type:
                    link = value_type["linkEnumeration"]
                    wrapper = link.get("wrapper") if isinstance(link, dict) else None
                    if (set(value_type) != {"linkEnumeration"}
                            or not isinstance(link, dict) or set(link) != {"wrapper"}
                            or not isinstance(wrapper, dict) or set(wrapper) != {"identifier"}
                            or not isinstance(wrapper["identifier"], str)
                            or wrapper["identifier"] not in enum_identifiers):
                        raise ValueError("Parameter enumeration is missing from its container")
            source["parameterCount"] += len(parameters)
            records.append({"app": "Actions", "metadataContainerBundleIdentifier": bundle,
                            "intentIdentifier": key,
                            "fullyQualifiedTypeName": value.get("fullyQualifiedTypeName"),
                            "title": value.get("title", {}).get("key", key),
                            "description": value.get("descriptionMetadata", {}).get("descriptionText", {}).get("key", ""),
                            "discoverable": value.get("isDiscoverable", False),
                            "openAppWhenRun": value.get("openAppWhenRun", False),
                            "availability": value.get("availabilityAnnotations", {}),
                            "parameters": parameters,
                            "outputType": value.get("outputType"),
                            "requiredCapabilities": value.get("requiredCapabilities", []),
                            "supportedModes": value.get("supportedModes")})
        sources.append(source)
    if not sources or sources[0]["bundleIdentifier"] != BUNDLE:
        raise ValueError("The main Actions metadata is missing")
    return {"schema": SCHEMA, "providerBundleIdentifier": BUNDLE,
            "providerVersion": provider_version, "evidenceKind": "appintents-metadata-only",
            "nativeRuntimeVerified": False, "containers": sources,
            "enumCount": sum(source["enumCount"] for source in sources),
            "count": len(records), "parameterCount": sum(len(r["parameters"]) for r in records),
            "actions": records}


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--app", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    try:
        result = extract(args.app)
        # An extraction is a new evidence object; never replace a prior capture.
        with args.output.open("x", encoding="utf-8") as stream:
            stream.write(json.dumps(result, ensure_ascii=False, sort_keys=True, indent=2) + "\n")
        print(json.dumps({"count": result["count"], "parameterCount": result["parameterCount"],
                          "containers": len(result["containers"]), "enumCount": result["enumCount"],
                          "nativeRuntimeVerified": False}))
        return 0
    except (OSError, ValueError, plistlib.InvalidFileException) as exc:
        print(json.dumps({"ok": False, "error": str(exc)}), file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
