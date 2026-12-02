#!/usr/bin/env python3
"""Opt-in Actions metadata and authoring through the existing Cherri compiler."""

from __future__ import annotations

import argparse
import datetime as dt
import hashlib
import json
import os
from pathlib import Path
import plistlib
import re
import subprocess
import sys
import tempfile


SOURCE = Path(__file__).parent / "source/4.0.1/actions-app-intents.json"
SOURCE_SHA256 = "d4390ac5bb39b3f025f0ad55ddad052678ae9585c586168c2a2cfd07e2c1c062"
DISCOVERY = Path(__file__).parent / "source/4.0.1/actions-app-discovery.json"
DISCOVERY_SHA256 = "c97a98e809d03c26333f4fd48aa0a89ce7882825184a154a76452019a377e3eb"
NATIVE_DESCRIPTORS = Path(__file__).parent / "source/4.0.1/actions-app-native-descriptors.json"
NATIVE_DESCRIPTORS_SHA256 = "03108b4bd29e548948afc7537a800713cd775b367acc4d4e5b61cccd3ce8f166"
VERSION = "4.0.1"
BUNDLE = "com.sindresorhus.Actions"
TEAM = "YG56YK5RN5"
PLATFORMS = {"macos": "LNPlatformNameMACOS", "ios": "LNPlatformNameIOS", "visionos": "LNPlatformNameVISIONOS"}


class GateError(ValueError):
    def __init__(self, code: str, message: str):
        self.code = code
        super().__init__(message)


def digest(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def load_source(path: Path = SOURCE) -> list[dict]:
    data = path.read_bytes()
    if digest(data) != SOURCE_SHA256:
        raise GateError("E_SOURCE_DIGEST", "The Actions extraction differs from its reviewed 4.0.1 source")
    rows = json.loads(data)
    if len(rows) != 99 or sum(len(row["parameters"]) for row in rows) != 301:
        raise GateError("E_SOURCE_INVENTORY", "The pinned extraction inventory is inconsistent")
    return rows


def load_discovery(path: Path = DISCOVERY) -> dict:
    data = path.read_bytes()
    if digest(data) != DISCOVERY_SHA256:
        raise GateError("E_DISCOVERY_DIGEST", "The container discovery differs from its reviewed 4.0.1 source")
    result = json.loads(data)
    rows = result["actions"]
    if (result.get("schema") != "cherri.actions-app-discovery/v1"
            or result.get("providerBundleIdentifier") != BUNDLE
            or result.get("providerVersion") != VERSION
            or result.get("count") != 227 or len(rows) != 227
            or result.get("parameterCount") != 570
            or sum(len(row["parameters"]) for row in rows) != 570
            or len({(row["metadataContainerBundleIdentifier"], row["intentIdentifier"]) for row in rows}) != 227):
        raise GateError("E_DISCOVERY_INVENTORY", "The pinned container discovery inventory is inconsistent")
    return result


def parameter_facts(parameters: list[dict]) -> list[dict]:
    # Numeric valueType identifiers stay opaque metadata, not native encodings.
    return [{"name": p["name"], "title": p.get("title", {}).get("key", ""),
             "optional": p.get("isOptional", False), "valueType": p.get("valueType"),
             "isInput": p.get("isInput", False)} for p in parameters]


def load_native_descriptors(path: Path = NATIVE_DESCRIPTORS) -> dict:
    data = path.read_bytes()
    if digest(data) != NATIVE_DESCRIPTORS_SHA256:
        raise GateError("E_NATIVE_DESCRIPTOR_DIGEST", "The native descriptor observations differ from their reviewed originals")
    result = json.loads(data)
    rows = result["observations"]
    if (result.get("schema") != "cherri.actions-app-native-descriptor-observations/v1"
            or result.get("evidenceKind") != "original-shortcut-binary-plist"
            or result.get("nativeRuntimeVerified") is not False or len(rows) != 9
            or len({row["shortcutActionIdentifier"] for row in rows}) != 9):
        raise GateError("E_NATIVE_DESCRIPTOR_INVENTORY", "The native descriptor observation inventory is inconsistent")
    return result


def load_authoring_source() -> list[dict]:
    rows = load_source()
    existing = {row["shortcutActionIdentifier"]: row for row in rows}
    discovery = load_discovery()
    native = load_native_descriptors()
    for observation in native["observations"]:
        identifier = observation["shortcutActionIdentifier"]
        descriptor = observation["appIntentDescriptor"]
        if identifier in existing:
            # A native sample may omit an optional installation flag present in
            # the older metadata extraction. Do not overwrite that original row.
            original = existing[identifier]["appIntentDescriptor"]
            if any(json.dumps(original.get(key), sort_keys=True) != json.dumps(value, sort_keys=True)
                   for key, value in descriptor.items()):
                raise GateError("E_NATIVE_DESCRIPTOR_CONFLICT", "Native evidence contradicts an original descriptor")
            continue
        candidates = [row for row in discovery["actions"]
                      if row["intentIdentifier"] == descriptor["AppIntentIdentifier"]]
        if len(candidates) != 1:
            raise GateError("E_NATIVE_DESCRIPTOR_METADATA", "Native intent metadata is missing or ambiguous")
        row = candidates[0]
        if (descriptor.get("BundleIdentifier") != BUNDLE or descriptor.get("TeamIdentifier") != TEAM
                or identifier != BUNDLE + "." + row["intentIdentifier"]
                or not row["parameters"] and observation["observedParameterKeys"]):
            raise GateError("E_NATIVE_DESCRIPTOR_METADATA", "Native descriptor and current metadata do not agree")
        rows.append({**row, "bundleIdentifier": BUNDLE,
                     "shortcutActionIdentifier": identifier, "appIntentDescriptor": descriptor,
                     "parameters": parameter_facts(row["parameters"]),
                     "parameterMetadata": row["parameters"],
                     "nativeDescriptorEvidence": {
                         "sourceSha256": NATIVE_DESCRIPTORS_SHA256,
                         "sourceInputSha256": observation["sourceInputSha256"],
                         "sourceActionIndex": observation["sourceActionIndex"],
                         "providerVersionAtCreation": native["providerVersionAtCreation"]}})
    return rows


def version_parts(value: str) -> tuple[int, ...]:
    if not isinstance(value, str) or not re.fullmatch(r"[0-9]+(?:\.[0-9]+){0,3}", value):
        raise GateError("E_OS_VERSION", "A numeric target OS version is required")
    return tuple(int(part) for part in value.split(".")) + (0,) * (4 - len(value.split(".")))


def available(row: dict, platform: str, os_version: str) -> bool:
    if platform not in PLATFORMS:
        raise GateError("E_PLATFORM", "Supported targets are macos, ios and visionos")
    current = version_parts(os_version)
    entries = row.get("availability", {})
    rules = dict(entries.get("LNPlatformNameWildcard", {}))
    rules.update(entries.get(PLATFORMS[platform], {}))
    # No platform declaration is not evidence of availability.
    introduced = rules.get("introducedVersion")
    if introduced is None or (introduced != "*" and current < version_parts(introduced)):
        return False
    obsolete = rules.get("obsoletedVersion")
    return obsolete is None or (obsolete != "*" and current < version_parts(obsolete))


def provider_state(path: Path | None, enabled: bool, platform: str, now: dt.datetime | None = None) -> dict:
    if not enabled:
        raise GateError("E_PROVIDER_DISABLED", "Enable Actions explicitly for this operation")
    if path is None or not path.is_file():
        raise GateError("E_PROVIDER_MISSING", "A current target-device Actions inventory is required")
    state = json.loads(path.read_text())
    if not isinstance(state, dict):
        raise GateError("E_PROVIDER_FORMAT", "The provider inventory must be a JSON object")
    expected = {"schema": "cherri.actions-app-provider/v1", "installed": True,
                "bundleIdentifier": BUNDLE, "version": VERSION, "teamIdentifier": TEAM,
                "platform": platform}
    for key, value in expected.items():
        if type(state.get(key)) is not type(value) or state[key] != value:
            raise GateError("E_PROVIDER_" + key.upper(), "Actions provider mismatch: " + key)
    if not isinstance(state.get("evidenceKind"), str) or state["evidenceKind"] not in {"macos-codesign-info-plist", "physical-device-inventory"}:
        raise GateError("E_PROVIDER_EVIDENCE", "The provider record lacks target-device inventory provenance")
    if platform != "macos" and state["evidenceKind"] == "macos-codesign-info-plist":
        raise GateError("E_PROVIDER_EVIDENCE", "A Mac installation does not establish an iOS installation")
    observed_hash = state.get("infoPlistSha256")
    if not isinstance(observed_hash, str) or not re.fullmatch(r"[0-9a-f]{64}", observed_hash):
        raise GateError("E_PROVIDER_EVIDENCE", "The provider record lacks the observed Info.plist digest")
    version_parts(state.get("osVersion", ""))
    try:
        stamp = state["observedAt"]
        if not isinstance(stamp, str):
            raise ValueError("timestamp must be text")
        observed = dt.datetime.fromisoformat(stamp.replace("Z", "+00:00"))
        if observed.tzinfo is None:
            raise ValueError("timezone missing")
        age = ((now or dt.datetime.now(dt.timezone.utc)) - observed).total_seconds()
    except (KeyError, TypeError, ValueError) as exc:
        raise GateError("E_PROVIDER_TIME", "The inventory timestamp is invalid") from exc
    if not 0 <= age <= 3600:
        raise GateError("E_PROVIDER_STALE", "Refresh the target-device inventory before compiling")
    return state


def callable_name(row: dict) -> str:
    suffix = row["appIntentDescriptor"]["AppIntentIdentifier"]
    if suffix.endswith("Intent"):
        suffix = suffix[:-6]
    if not re.fullmatch(r"[A-Za-z][A-Za-z0-9_]*", suffix):
        raise GateError("E_INTENT_NAME", "The observed intent cannot be expressed as a Cherri identifier")
    # Retain the established external-call namespace in both dialects.
    return "appActions" + suffix


def catalog(rows: list[dict], state: dict | None = None) -> dict:
    discovery = load_discovery()
    metadata_rows = {row["intentIdentifier"]: row for row in discovery["actions"]}
    expected_rows = {row["shortcutActionIdentifier"]: row for row in load_authoring_source()}
    original_ids = [row["appIntentDescriptor"]["AppIntentIdentifier"] for row in rows]
    if (len(original_ids) != len(set(original_ids))
            or {row["shortcutActionIdentifier"] for row in rows} != set(expected_rows)):
        raise GateError("E_DISCOVERY_MAIN_SOURCE", "The authoring source does not match its reviewed evidence")
    actions = []
    for row in rows:
        native = metadata_rows[row["appIntentDescriptor"]["AppIntentIdentifier"]]
        facts = {key: native[key] for key in ("title", "description", "discoverable", "openAppWhenRun", "availability")}
        facts["parameters"] = parameter_facts(native["parameters"])
        facts["appIntentDescriptor"] = expected_rows[row["shortcutActionIdentifier"]]["appIntentDescriptor"]
        # Preserve all original 99 descriptor records; new metadata cannot
        # silently replace the reviewed authoring source.
        if any(json.dumps(row.get(key), sort_keys=True) != json.dumps(value, sort_keys=True) for key, value in facts.items()):
            raise GateError("E_DISCOVERY_MAIN_SOURCE", "Observed main metadata differs from the original descriptor source")
        has_wire_parameters = bool(row["parameters"])
        can_insert = state is not None and not has_wire_parameters and available(row, state["platform"], state["osVersion"])
        actions.append({**row, "cherriName": callable_name(row), "canInsert": can_insert,
                        "insertionSnippet": callable_name(row) + "()" if can_insert else None,
                        "authoringStatus": "NEEDS_PARAMETER_WIRE_EVIDENCE" if has_wire_parameters else "DESCRIPTOR_ONLY_CALL",
                        "nativeRuntimeStatus": "NOT_EXECUTED"})
    for row in discovery["actions"]:
        if row["intentIdentifier"] in original_ids:
            continue
        # A Swift type in an extension does not establish the Shortcut action
        # identifier or whether its descriptor names the app or the extension.
        # Even a parameterless intent requires that original native evidence.
        actions.append({**row, "bundleIdentifier": BUNDLE,
                        "parameters": parameter_facts(row["parameters"]),
                        "parameterMetadata": row["parameters"],
                        "shortcutActionIdentifier": None, "appIntentDescriptor": None,
                        "cherriName": None, "canInsert": False, "insertionSnippet": None,
                        "availableOnTarget": None if state is None else available(row, state["platform"], state["osVersion"]),
                        "authoringStatus": "NEEDS_NATIVE_DESCRIPTOR_EVIDENCE",
                        "nativeRuntimeStatus": "NOT_EXECUTED"})
    return {"schema": "cherri.actions-app-catalog/v2", "sourceSha256": SOURCE_SHA256,
            "discoverySha256": DISCOVERY_SHA256, "metadataContainers": discovery["containers"],
            "nativeDescriptorsSha256": NATIVE_DESCRIPTORS_SHA256,
            "providerVersion": VERSION, "count": len(actions),
            "parameterCount": sum(len(row["parameters"]) for row in actions),
            "descriptorSourceCount": len(rows), "discoveryOnlyCount": len(actions) - len(rows),
            "callableCount": sum(a["canInsert"] for a in actions), "actions": actions}


def library(rows: list[dict], state: dict, mode: str = "legacy") -> str:
    if mode not in {"legacy", "v2"}:
        raise GateError("E_MODE", "The compiler mode must be legacy or v2")
    definitions = []
    for row in rows:
        if row["parameters"] or not available(row, state["platform"], state["osVersion"]):
            continue
        declaration = "action '" + row["shortcutActionIdentifier"] + "' " + callable_name(row)
        if mode == "legacy":
            # Use the existing static-parameter path. The compiler owns encoding.
            declaration += "(): variable " + json.dumps({"AppIntentDescriptor": row["appIntentDescriptor"]})
        else:
            # V2 has no static action-body field. Its existing dictionary-default
            # binding preserves this descriptor without a separate native codec.
            declaration += "(dictionary ?__actionsAppDescriptor: 'AppIntentDescriptor' = "
            declaration += json.dumps(row["appIntentDescriptor"]) + "): variable"
        definitions.append(declaration)
    return "// Generated from the pinned Actions 4.0.1 extraction.\n" + "\n\n".join(definitions) + "\n"


def verify_descriptors(data: bytes, rows: list[dict], state: dict) -> int:
    expected = {row["shortcutActionIdentifier"]: row["appIntentDescriptor"] for row in rows
                if not row["parameters"] and available(row, state["platform"], state["osVersion"])}
    count = 0
    for action in plistlib.loads(data).get("WFWorkflowActions", []):
        identifier = action.get("WFWorkflowActionIdentifier", "")
        if not identifier.startswith(BUNDLE + "."):
            continue
        descriptor = action.get("WFWorkflowActionParameters", {}).get("AppIntentDescriptor")
        # JSON comparison preserves Boolean-vs-number identity, unlike Python's
        # dictionary equality. This is validation of compiler output, not emission.
        if identifier not in expected or json.dumps(descriptor, sort_keys=True) != json.dumps(expected[identifier], sort_keys=True):
            raise GateError("E_DESCRIPTOR", "The compiled Actions descriptor is unsupported or differs from the original: " + identifier)
        count += 1
    return count


def capture_provider(app: Path) -> dict:
    if sys.platform != "darwin":
        raise GateError("E_PROVIDER_PLATFORM", "Capture the installed bundle on its actual Mac")
    data = (app / "Contents/Info.plist").read_bytes()
    info = plistlib.loads(data)
    subprocess.run(["/usr/bin/codesign", "--verify", "--deep", "--strict", str(app)], check=True, capture_output=True)
    signing = subprocess.run(["/usr/bin/codesign", "-dv", "--verbose=4", str(app)], check=True, capture_output=True, text=True)
    team = next((line.split("=", 1)[1] for line in signing.stderr.splitlines() if line.startswith("TeamIdentifier=")), None)
    return {"schema": "cherri.actions-app-provider/v1", "installed": True,
            "bundleIdentifier": info.get("CFBundleIdentifier"), "version": info.get("CFBundleShortVersionString"),
            "teamIdentifier": team, "platform": "macos", "osVersion": subprocess.check_output(["/usr/bin/sw_vers", "-productVersion"], text=True).strip(),
            "observedAt": dt.datetime.now(dt.timezone.utc).isoformat(), "infoPlistSha256": digest(data),
            "appBundle": str(app.resolve()), "evidenceKind": "macos-codesign-info-plist"}


def compile_source(compiler: Path, source: Path, output: Path, mode: str, rows: list[dict], state: dict) -> dict:
    compiler = compiler.resolve(strict=True)
    compiler_sha = digest(compiler.read_bytes())
    source = source.resolve(strict=True)
    output = output.resolve()
    if source == output:
        raise GateError("E_OUTPUT_SOURCE", "The output must not replace its input source")
    if mode not in {"legacy", "v2"}:
        raise GateError("E_MODE", "The compiler mode must be legacy or v2")
    original = source.read_bytes()
    declarations = library(rows, state, mode).encode()
    # Keep the source's directory so relative includes retain their original base.
    fd, prepared = tempfile.mkstemp(prefix=".cherri-actions-app-", suffix=".cherri", dir=source.parent)
    try:
        with os.fdopen(fd, "wb") as file:
            file.write(declarations + b"\n" + original)
        with tempfile.TemporaryDirectory(prefix=".cherri-actions-output-", dir=output.parent) as staging:
            staged = Path(staging) / output.name
            command = [str(compiler), "compile", prepared, "--mode=" + mode,
                       "--output=" + str(staged), "--skip-sign", "--no-ansi"]
            result = subprocess.run(command, cwd=source.parent, capture_output=True, text=True, timeout=300)
            if result.returncode:
                raise GateError("E_COMPILER", result.stdout + result.stderr)
            if not staged.is_file() or staged.stat().st_size == 0:
                raise GateError("E_COMPILER_OUTPUT", "The compiler did not produce a Shortcut")
            if source.read_bytes() != original:
                raise GateError("E_SOURCE_CHANGED", "The source changed during compilation")
            compiled = staged.read_bytes()
            action_count = verify_descriptors(compiled, rows, state)
            product_sha = digest(compiled)
            if digest(compiler.read_bytes()) != compiler_sha:
                raise GateError("E_COMPILER_CHANGED", "The compiler changed during compilation")
            os.replace(staged, output)
        return {"status": "COMPILED_UNSIGNED", "mode": mode, "sourceSha256": digest(original),
                "metadataSha256": SOURCE_SHA256, "librarySha256": digest(declarations),
                "compilerSha256": compiler_sha, "outputSha256": product_sha,
                "providerActionCount": action_count,
                "signed": False, "imported": False, "executed": False, "nativeRuntimeVerified": False}
    finally:
        Path(prepared).unlink(missing_ok=True)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    capture = sub.add_parser("capture-provider", help="Read installed Actions metadata and verify its code signature on Mac")
    capture.add_argument("--app", type=Path, default=Path("/Applications/Actions.app"))
    capture.add_argument("--output", type=Path, required=True)
    view = sub.add_parser("catalog", help="Emit shared metadata; insertion stays disabled without a valid provider")
    build = sub.add_parser("compile", help="Compile opt-in named calls using the existing Cherri CLI; output is unsigned")
    for command in (view, build):
        command.add_argument("--enable-actions-app", action="store_true")
        command.add_argument("--provider-state", type=Path)
        command.add_argument("--platform", choices=PLATFORMS, default="macos")
    build.add_argument("source", type=Path)
    build.add_argument("--output", type=Path, required=True)
    build.add_argument("--compiler", type=Path, required=True)
    build.add_argument("--mode", choices=("legacy", "v2"), default="legacy")
    args = parser.parse_args()
    try:
        if args.command == "capture-provider":
            result = capture_provider(args.app)
            args.output.write_text(json.dumps(result, ensure_ascii=False, indent=2) + "\n")
        else:
            rows = load_authoring_source()
            state = None
            if args.command == "compile" or args.enable_actions_app or args.provider_state:
                state = provider_state(args.provider_state, args.enable_actions_app, args.platform)
            result = catalog(rows, state) if args.command == "catalog" else compile_source(args.compiler, args.source, args.output, args.mode, rows, state)
        print(json.dumps(result, ensure_ascii=False, indent=2))
        return 0
    except (GateError, OSError, ValueError, subprocess.SubprocessError) as exc:
        print(json.dumps({"ok": False, "code": getattr(exc, "code", "E_ACTIONS_APP"), "error": str(exc)}), file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
