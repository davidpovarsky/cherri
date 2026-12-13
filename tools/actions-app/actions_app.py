#!/usr/bin/env python3
"""Opt-in Actions metadata and authoring through the existing Cherri compiler."""

from __future__ import annotations

import argparse
import datetime as dt
import hashlib
import json
import math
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
DISCOVERY_SHA256 = "b7ae529497094cf7f7636802918a090118da7348a7a7c14c16358bf2e2d62c04"
NATIVE_DESCRIPTORS = Path(__file__).parent / "source/4.0.1/actions-app-native-descriptors.json"
NATIVE_DESCRIPTORS_SHA256 = "2331be1f7a81e47d19d7b8290dc913b9d7d6ecd9ad32c980e4eb085b08462de4"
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
            or result.get("parameterCount") != 570 or result.get("enumCount") != 65
            or sum(len(row["parameters"]) for row in rows) != 570
            or len({(row["metadataContainerBundleIdentifier"], row["intentIdentifier"]) for row in rows}) != 227):
        raise GateError("E_DISCOVERY_INVENTORY", "The pinned container discovery inventory is inconsistent")
    enumeration_index(result)
    return result


def enumeration_index(discovery: dict) -> dict[tuple[str, str], dict]:
    """Keep native enum identities scoped to the metadata container."""
    containers = discovery.get("containers")
    if not isinstance(containers, list):
        raise GateError("E_ENUM_METADATA", "Enumeration containers are missing")
    result = {}
    for container in containers:
        if not isinstance(container, dict):
            raise GateError("E_ENUM_METADATA", "Invalid enumeration container")
        bundle, enums = container.get("bundleIdentifier"), container.get("enums")
        source_hash = container.get("metadataSha256")
        if (not isinstance(bundle, str) or not bundle
                or not isinstance(source_hash, str) or re.fullmatch(r"[0-9a-f]{64}", source_hash) is None
                or not isinstance(enums, list) or type(container.get("enumCount")) is not int
                or container["enumCount"] != len(enums)):
            raise GateError("E_ENUM_METADATA", "The enumeration container differs from its source")
        for enumeration in enums:
            if (not isinstance(enumeration, dict)
                    or not isinstance(enumeration.get("identifier"), str)
                    or not enumeration["identifier"]):
                raise GateError("E_ENUM_METADATA", "Invalid native enumeration identity")
            key, cases = (bundle, enumeration["identifier"]), enumeration.get("cases")
            if (key in result or not isinstance(cases, list) or not cases
                    or any(not isinstance(case, dict) or not isinstance(case.get("identifier"), str)
                           or not case["identifier"] for case in cases)
                    or len({case["identifier"] for case in cases}) != len(cases)):
                raise GateError("E_ENUM_METADATA", "Native enumeration identities/cases are ambiguous")
            result[key] = {"metadataContainerBundleIdentifier": bundle,
                           "metadataSourceSha256": source_hash,
                           "discoverySha256": DISCOVERY_SHA256,
                           "evidenceKind": "appintents-metadata-only",
                           "nativeRuntimeVerified": False, "definition": enumeration}
    if type(discovery.get("enumCount")) is not int or discovery["enumCount"] != len(result):
        raise GateError("E_ENUM_METADATA", "The native enumeration inventory is inconsistent")
    return result


def parameter_enumeration(discovery: dict, native: dict, parameter: dict) -> dict | None:
    value_type = parameter.get("valueType", {})
    if not isinstance(value_type, dict) or "linkEnumeration" not in value_type:
        return None
    link = value_type["linkEnumeration"]
    wrapper = link.get("wrapper") if isinstance(link, dict) else None
    if (set(value_type) != {"linkEnumeration"}
            or not isinstance(link, dict) or set(link) != {"wrapper"}
            or not isinstance(wrapper, dict) or set(wrapper) != {"identifier"}
            or not isinstance(wrapper["identifier"], str)):
        raise GateError("E_ENUM_METADATA", "The parameter enumeration reference is malformed")
    result = enumeration_index(discovery).get(
        (native["metadataContainerBundleIdentifier"], wrapper["identifier"]))
    if result is None:
        raise GateError("E_ENUM_METADATA", "The parameter enumeration is missing from its own container")
    return result


def parameter_enum_values(parameter: dict) -> list[str]:
    """Resolve accepted literals without relabeling metadata as wire observations."""
    metadata = parameter.get("metadataEnum")
    return ([case["identifier"] for case in metadata["definition"]["cases"]]
            if metadata is not None else parameter["values"])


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
            or result.get("nativeRuntimeVerified") is not False or len(rows) != 16
            or len({row["shortcutActionIdentifier"] for row in rows}) != 16):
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
                         "providerVersionAtCreation": native["providerVersionAtCreation"],
                         **({"publicSource": observation["publicSource"]}
                            if "publicSource" in observation else {})}})
    return rows


def _parameter_profiles(observations: list[dict]) -> dict[str, dict]:
    """Join bounded native observations to metadata, without inferring defaults."""
    discovery = load_discovery()
    metadata = {row["intentIdentifier"]: row for row in discovery["actions"]}
    result = {}
    for observation in observations:
        profile = observation.get("parameterWireProfile")
        if profile is None:
            continue
        native = metadata[observation["appIntentDescriptor"]["AppIntentIdentifier"]]
        names = [p["name"] for p in profile["parameters"]]
        if (set(names) != set(observation["observedParameterKeys"])
                or len(names) != len(set(names))
                or not set(names) <= {p["name"] for p in native["parameters"]}
                or profile.get("allObservedParametersRequired") is not True
                or profile.get("referenceProducerPrecedesConsumer") is not True
                or profile.get("nativeRuntimeVerified") is not False):
            raise GateError("E_PARAMETER_EVIDENCE", "The native parameter profile does not match its source")
        parameters = []
        for original_parameter in profile["parameters"]:
            parameter = dict(original_parameter)
            if parameter["wireType"] not in {"single-output-text-token", "output-attachment",
                                             "positive-decimal-text", "observed-enum",
                                             "literal-text", "literal-boolean", "observed-integer",
                                             "system-input-attachment", "current-date-text-token",
                                             "observed-real", "repeat-item-text-token",
                                             "formatted-current-date-text-token"}:
                raise GateError("E_PARAMETER_EVIDENCE", "The observed parameter shape is not supported")
            if parameter["wireType"] == "formatted-current-date-text-token":
                reference = parameter.get("nativeReference")
                if (type(reference) is not dict or set(reference) != {"Type", "Aggrandizements"}
                        or reference["Type"] != "CurrentDate"
                        or type(reference["Aggrandizements"]) is not list
                        or len(reference["Aggrandizements"]) != 1):
                    raise GateError("E_PARAMETER_EVIDENCE", "The formatted date profile lacks its exact native system reference")
                date_format = reference["Aggrandizements"][0]
                if (type(date_format) is not dict
                        or set(date_format) != {"Type", "WFDateFormatStyle", "WFISO8601IncludeTime"}
                        or date_format["Type"] != "WFDateFormatVariableAggrandizement"
                        or date_format["WFDateFormatStyle"] != "RFC 2822"
                        or date_format["WFISO8601IncludeTime"] is not False):
                    raise GateError("E_PARAMETER_EVIDENCE", "The formatted date profile lacks its observed format and Boolean false")
            if parameter["wireType"] == "observed-real":
                values = parameter.get("values")
                if (type(values) is not list or not values
                        or any(type(v) is not float or not math.isfinite(v) for v in values)
                        or len({v.hex() for v in values}) != len(values)):
                    raise GateError("E_PARAMETER_EVIDENCE", "The observed real profile lacks exact real evidence")
            if parameter["wireType"] == "repeat-item-text-token":
                if (parameter.get("sourceGlobal") != "RepeatItem3"
                        or parameter.get("nativeVariableName") != "Repeat Item 3"
                        or profile.get("requiredRepeatContext") != [
                            "is.workflow.actions.repeat.count", "is.workflow.actions.repeat.count",
                            "is.workflow.actions.repeat.each"]):
                    raise GateError("E_PARAMETER_EVIDENCE", "The repeat-item profile lacks its observed loop context")
            if parameter["wireType"] == "observed-integer":
                values = parameter.get("values")
                if (type(values) is not list or not values
                        or any(type(v) is not int for v in values)
                        or len(set(values)) != len(values)):
                    raise GateError("E_PARAMETER_EVIDENCE", "The observed integer profile lacks exact integer evidence")
            if parameter["wireType"] == "observed-enum":
                values = parameter.get("values")
                if (not isinstance(values, list) or not values
                        or any(type(v) is not str or not re.fullmatch(r"[A-Za-z][A-Za-z0-9_ -]*", v) for v in values)
                        or len(set(values)) != len(values)):
                    raise GateError("E_PARAMETER_EVIDENCE", "The observed enumeration lacks literal evidence")
                parameter["observedValues"] = list(values)
                # Only this existing profile has both an observed string wire
                # value and the recovered native enumeration contract. Other
                # discovery metadata does not grant authoring or defaults.
                if native["intentIdentifier"] == "SortListIntent" and parameter["name"] == "sortType":
                    original_metadata = next(p for p in native["parameters"] if p["name"] == parameter["name"])
                    enumeration = parameter_enumeration(discovery, native, original_metadata)
                    if enumeration is None:
                        raise GateError("E_PARAMETER_EVIDENCE", "The observed sort parameter lacks native enum metadata")
                    parameter["metadataEnum"] = enumeration
                    accepted = parameter_enum_values(parameter)
                    if (not set(values) <= set(accepted)
                            or any(re.fullmatch(r"[A-Za-z][A-Za-z0-9_ -]*", v) is None for v in accepted)):
                        raise GateError("E_PARAMETER_EVIDENCE", "Native enum metadata contradicts the observed string wire values")
            parameters.append(parameter)
        if ("requiredRepeatContext" in profile
                and not any(p["wireType"] == "repeat-item-text-token" for p in parameters)):
            raise GateError("E_PARAMETER_EVIDENCE", "A repeat context requires an observed repeat-item parameter")
        result[observation["shortcutActionIdentifier"]] = {
            **profile, "parameters": parameters, "sourceSha256": NATIVE_DESCRIPTORS_SHA256,
            "sourceInputSha256": observation["sourceInputSha256"],
            "sourceActionIndex": observation["sourceActionIndex"],
            "unobservedParameters": [p["name"] for p in native["parameters"] if p["name"] not in names]}
    return result


def parameter_variant_profiles() -> dict[str, dict[str, dict]]:
    """Read alternatives for existing action identities from the same source."""
    native = load_native_descriptors()
    originals = {row["shortcutActionIdentifier"]: row for row in native["observations"]}
    observations = native.get("parameterVariants", [])
    if type(observations) is not list:
        raise GateError("E_PARAMETER_VARIANT", "Native parameter variants must be an observation list")
    result = {}
    for observation in observations:
        if type(observation) is not dict:
            raise GateError("E_PARAMETER_VARIANT", "A native parameter variant must be an observation")
        identifier, variant = observation.get("shortcutActionIdentifier"), observation.get("variantIdentifier")
        original = originals.get(identifier) if type(identifier) is str else None
        if (original is None or "parameterWireProfile" not in original
                or type(variant) is not str or re.fullmatch(r"[a-z][a-z0-9]*(?:-[a-z0-9]+)*", variant) is None
                or variant in result.get(identifier, {})
                or json.dumps(observation.get("appIntentDescriptor"), sort_keys=True) !=
                   json.dumps(original["appIntentDescriptor"], sort_keys=True)):
            raise GateError("E_PARAMETER_VARIANT", "The variant lacks a unique existing native action identity")
        profiles = _parameter_profiles([observation])
        if identifier not in profiles:
            raise GateError("E_PARAMETER_VARIANT", "The native variant has no parameter profile")
        result.setdefault(identifier, {})[variant] = {**profiles[identifier], "variantIdentifier": variant}
    return result


def parameter_profiles(parameter_variants: dict[str, str] | None = None) -> dict[str, dict]:
    """Keep original profiles unless the caller explicitly selects an alternative."""
    profiles = _parameter_profiles(load_native_descriptors()["observations"])
    if parameter_variants is None:
        return profiles
    if (type(parameter_variants) is not dict
            or any(type(k) is not str or type(v) is not str for k, v in parameter_variants.items())):
        raise GateError("E_PARAMETER_VARIANT", "Select parameter variants by exact native action identifier")
    variants = parameter_variant_profiles() if parameter_variants else {}
    for identifier, variant in parameter_variants.items():
        if identifier not in profiles or variant not in variants.get(identifier, {}):
            raise GateError("E_PARAMETER_VARIANT", "The requested native parameter variant is unavailable")
        profiles[identifier] = variants[identifier][variant]
    return profiles


def parse_parameter_variants(values: list[str] | None) -> dict[str, str]:
    if values is not None and type(values) is not list:
        raise GateError("E_PARAMETER_VARIANT", "Parameter variant selections must be a list")
    result = {}
    for value in values or []:
        if type(value) is not str or value.count("=") != 1:
            raise GateError("E_PARAMETER_VARIANT", "Use an exact native action identifier and variant separated by =")
        identifier, variant = value.split("=", 1)
        if not identifier or not variant or identifier in result:
            raise GateError("E_PARAMETER_VARIANT", "Each exact action identifier may select one nonempty variant")
        result[identifier] = variant
    return result


def enabled_parameter_profiles(include_observed_parameters: bool,
                               parameter_variants: dict[str, str] | None = None) -> dict[str, dict]:
    if parameter_variants and not include_observed_parameters:
        raise GateError("E_PARAMETER_VARIANT_DISABLED", "A native variant also requires observed-parameter opt-in")
    profiles = parameter_profiles(parameter_variants)
    return profiles if include_observed_parameters else {}


def parse_parameter_variant_occurrences(values: list[str] | None) -> dict[str, dict[int, str]]:
    """Parse explicit one-based slots without changing an action's default profile."""
    if values is not None and type(values) is not list:
        raise GateError("E_PARAMETER_OCCURRENCE", "Occurrence selections must be a list")
    result = {}
    for value in values or []:
        if type(value) is not str or value.count("=") != 1 or value.count("@") != 1:
            raise GateError("E_PARAMETER_OCCURRENCE", "Use NATIVE_ID@N=VARIANT for an exact action occurrence")
        target, variant = value.split("=", 1)
        identifier, ordinal = target.split("@", 1)
        if not identifier or not variant or re.fullmatch(r"[1-9][0-9]*", ordinal) is None:
            raise GateError("E_PARAMETER_OCCURRENCE", "The occurrence must be a canonical positive one-based integer")
        try:
            occurrence = int(ordinal)
        except ValueError as exc:
            raise GateError("E_PARAMETER_OCCURRENCE", "The occurrence integer is outside the supported parser range") from exc
        slots = result.setdefault(identifier, {})
        if occurrence in slots:
            raise GateError("E_PARAMETER_OCCURRENCE", "Each exact action occurrence may select one variant")
        slots[occurrence] = variant
    return result


def parameter_occurrence_profiles(rows: list[dict], state: dict, include_observed_parameters: bool,
                                  parameter_variants: dict[str, str] | None = None,
                                  parameter_variant_occurrences: dict[str, dict[int, str]] | None = None
                                  ) -> dict[str, dict[int, dict]]:
    """Use existing profiles only when both original declaration libraries are identical."""
    if parameter_variant_occurrences is None:
        return {}
    if (type(parameter_variant_occurrences) is not dict
            or any(type(identifier) is not str or not identifier or type(slots) is not dict or not slots
                   or any(type(number) is not int or number < 1 or type(variant) is not str or not variant
                          for number, variant in slots.items())
                   for identifier, slots in parameter_variant_occurrences.items())):
        raise GateError("E_PARAMETER_OCCURRENCE", "Select variants by exact native identity and positive integer occurrence")
    if not parameter_variant_occurrences:
        return {}
    if not include_observed_parameters:
        raise GateError("E_PARAMETER_VARIANT_DISABLED", "Occurrence variants also require observed-parameter opt-in")
    defaults = enabled_parameter_profiles(include_observed_parameters, parameter_variants)
    variants = parameter_variant_profiles()
    result = {}
    declarations = {}
    for identifier, slots in parameter_variant_occurrences.items():
        if identifier in (parameter_variants or {}):
            raise GateError("E_PARAMETER_OCCURRENCE_CONFLICT", "An exact action ID cannot use both global and occurrence variants")
        eligible = [row for row in rows if row["shortcutActionIdentifier"] == identifier
                    and available(row, state["platform"], state["osVersion"])]
        if identifier not in defaults or len(eligible) != 1:
            raise GateError("E_PARAMETER_VARIANT", "The occurrence requires one available observed action")
        choices = variants.get(identifier, {})
        if any(variant not in choices for variant in slots.values()):
            raise GateError("E_PARAMETER_VARIANT", "The requested native occurrence variant is unavailable")
        if not declarations:
            declarations = {mode: library(rows, state, mode, include_observed_parameters, parameter_variants)
                            for mode in ("legacy", "v2")}
        for variant in sorted(set(slots.values())):
            selected = {**(parameter_variants or {}), identifier: variant}
            if any(library(rows, state, mode, include_observed_parameters, selected) != declarations[mode]
                   for mode in ("legacy", "v2")):
                raise GateError("E_PARAMETER_OCCURRENCE_SIGNATURE",
                                "Occurrence variants require byte-identical original declarations in both dialects")
        result[identifier] = {number: choices[variant] for number, variant in slots.items()}
    return result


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


def catalog(rows: list[dict], state: dict | None = None, include_observed_parameters: bool = False,
            parameter_variants: dict[str, str] | None = None) -> dict:
    discovery = load_discovery()
    metadata_rows = {row["intentIdentifier"]: row for row in discovery["actions"]}
    expected_rows = {row["shortcutActionIdentifier"]: row for row in load_authoring_source()}
    original_ids = [row["appIntentDescriptor"]["AppIntentIdentifier"] for row in rows]
    if parameter_variants and not include_observed_parameters:
        raise GateError("E_PARAMETER_VARIANT_DISABLED", "A native variant also requires observed-parameter opt-in")
    profiles = parameter_profiles(parameter_variants)
    variants = parameter_variant_profiles()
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
                        "nativeRuntimeStatus": "NOT_EXECUTED",
                        "observedParameterProfile": profiles.get(row["shortcutActionIdentifier"]),
                        "observedParameterVariants": variants.get(row["shortcutActionIdentifier"], {}),
                        "selectedParameterVariant": (parameter_variants or {}).get(row["shortcutActionIdentifier"]),
                        "canCompileWithParameters": bool(include_observed_parameters and state is not None
                            and row["shortcutActionIdentifier"] in profiles
                            and available(row, state["platform"], state["osVersion"]))})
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
                        "nativeRuntimeStatus": "NOT_EXECUTED", "observedParameterProfile": None,
                        "observedParameterVariants": {}, "selectedParameterVariant": None,
                        "canCompileWithParameters": False})
    return {"schema": "cherri.actions-app-catalog/v2", "sourceSha256": SOURCE_SHA256,
            "discoverySha256": DISCOVERY_SHA256, "metadataContainers": discovery["containers"],
            "nativeDescriptorsSha256": NATIVE_DESCRIPTORS_SHA256,
            "providerVersion": VERSION, "count": len(actions),
            "parameterCount": sum(len(row["parameters"]) for row in actions), "enumCount": discovery["enumCount"],
            "descriptorSourceCount": len(rows), "discoveryOnlyCount": len(actions) - len(rows),
            "callableCount": sum(a["canInsert"] for a in actions),
            "observedParameterProfileCount": len(profiles),
            "observedParameterVariantCount": sum(len(v) for v in variants.values()),
            "parameterizedCallableCount": sum(a["canCompileWithParameters"] for a in actions),
            "actions": actions}


def library(rows: list[dict], state: dict, mode: str = "legacy", include_observed_parameters: bool = False,
            parameter_variants: dict[str, str] | None = None) -> str:
    if mode not in {"legacy", "v2"}:
        raise GateError("E_MODE", "The compiler mode must be legacy or v2")
    definitions = []
    profiles = enabled_parameter_profiles(include_observed_parameters, parameter_variants)
    for row in rows:
        profile = profiles.get(row["shortcutActionIdentifier"])
        if (row["parameters"] and profile is None) or not available(row, state["platform"], state["osVersion"]):
            continue
        parameters = []
        for parameter in (profile or {}).get("parameters", []):
            kind = parameter["wireType"]
            value_type = ("variable" if kind in {"output-attachment", "system-input-attachment"} else
                          "bool" if kind == "literal-boolean" else
                          "number" if kind == "observed-integer" else
                          "float" if kind == "observed-real" else "text")
            if kind == "observed-enum":
                value_type = callable_name(row) + parameter["name"][0].upper() + parameter["name"][1:] + "Observed"
                definitions.append("enum " + value_type + " { " + ", ".join("'" + v + "'" for v in parameter_enum_values(parameter)) + " }")
            parameters.append(value_type + " " + parameter["name"] + ": '" + parameter["name"] + "'")
        declaration = "action '" + row["shortcutActionIdentifier"] + "' " + callable_name(row)
        if mode == "legacy":
            # Use the existing static-parameter path. The compiler owns encoding.
            declaration += "(" + ", ".join(parameters) + "): variable " + json.dumps({"AppIntentDescriptor": row["appIntentDescriptor"]})
        else:
            # V2 has no static action-body field. Its existing dictionary-default
            # binding preserves this descriptor without a separate native codec.
            parameters.append("dictionary ?__actionsAppDescriptor: 'AppIntentDescriptor' = " + json.dumps(row["appIntentDescriptor"]))
            declaration += "(" + ", ".join(parameters) + "): variable"
        definitions.append(declaration)
    return "// Generated from the pinned Actions 4.0.1 extraction.\n" + "\n\n".join(definitions) + "\n"


def verify_parameter_profile(parameters: dict, profile: dict, producers: dict, action_index: int,
                             repeat_context: list[str] | None = None) -> None:
    """Validate compiler output only; native parameter emission stays in Cherri."""
    observed = {p["name"] for p in profile["parameters"]}
    if set(parameters) - {"AppIntentDescriptor", "UUID", "CustomOutputName"} != observed:
        raise GateError("E_PARAMETER_WIRE", "The compiled action contains missing or unobserved parameters")
    for parameter in profile["parameters"]:
        value = parameters[parameter["name"]]
        kind = parameter["wireType"]
        if kind == "positive-decimal-text":
            valid = type(value) is str and re.fullmatch(r"0*[1-9][0-9]*", value) is not None
        elif kind == "observed-enum":
            valid = type(value) is str and value in parameter_enum_values(parameter)
        elif kind == "literal-text":
            valid = type(value) is str
        elif kind == "literal-boolean":
            # A native Boolean is not an integer or a textual true/false value.
            valid = type(value) is bool
        elif kind == "observed-integer":
            # The native integer is distinct from Boolean metadata and defaults.
            valid = type(value) is int and value in parameter["values"]
        elif kind == "observed-real":
            valid = (type(value) is float and math.isfinite(value)
                     and value.hex() in {v.hex() for v in parameter["values"]})
        elif kind in {"system-input-attachment", "current-date-text-token", "repeat-item-text-token",
                      "formatted-current-date-text-token"}:
            serialization = ("WFTextTokenAttachment" if kind == "system-input-attachment"
                             else "WFTextTokenString")
            valid = (type(value) is dict and set(value) == {"Value", "WFSerializationType"}
                     and value["WFSerializationType"] == serialization and type(value["Value"]) is dict)
            reference = value["Value"] if valid else {}
            if valid and kind != "system-input-attachment":
                valid = (set(reference) == {"string", "attachmentsByRange"} and reference["string"] == "\ufffc"
                         and type(reference["attachmentsByRange"]) is dict
                         and set(reference["attachmentsByRange"]) == {"{0, 1}"})
                reference = reference["attachmentsByRange"]["{0, 1}"] if valid else {}
            if kind == "repeat-item-text-token":
                valid = (valid and type(reference) is dict and set(reference) == {"Type", "VariableName"}
                         and reference["Type"] == "Variable"
                         and reference["VariableName"] == parameter["nativeVariableName"]
                         and repeat_context == profile["requiredRepeatContext"])
            elif kind == "formatted-current-date-text-token":
                expected = parameter["nativeReference"]
                valid = (valid and type(reference) is dict and set(reference) == set(expected)
                         and reference["Type"] == expected["Type"])
                if valid:
                    transforms = reference["Aggrandizements"]
                    expected_format = expected["Aggrandizements"][0]
                    valid = (type(transforms) is list and len(transforms) == 1
                             and type(transforms[0]) is dict and set(transforms[0]) == set(expected_format))
                    if valid:
                        valid = all(type(transforms[0][key]) is type(value) and transforms[0][key] == value
                                    for key, value in expected_format.items())
            else:
                expected = "CurrentDate" if kind == "current-date-text-token" else "ExtensionInput"
                valid = (valid and type(reference) is dict and set(reference) == {"Type"}
                         and reference["Type"] == expected)
        else:
            serialization = "WFTextTokenString" if kind == "single-output-text-token" else "WFTextTokenAttachment"
            valid = (type(value) is dict and set(value) == {"Value", "WFSerializationType"}
                     and value["WFSerializationType"] == serialization and type(value["Value"]) is dict)
            reference = value["Value"] if valid else {}
            if valid and kind == "single-output-text-token":
                valid = (set(reference) == {"string", "attachmentsByRange"} and reference["string"] == "\ufffc"
                         and type(reference["attachmentsByRange"]) is dict
                         and set(reference["attachmentsByRange"]) == {"{0, 1}"})
                reference = reference["attachmentsByRange"]["{0, 1}"] if valid else {}
            valid = (valid and type(reference) is dict and set(reference) == {"Type", "OutputUUID", "OutputName"}
                     and reference["Type"] == "ActionOutput" and type(reference["OutputName"]) is str
                     and bool(reference["OutputName"]) and type(reference["OutputUUID"]) is str
                     and re.fullmatch(r"[0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}", reference["OutputUUID"]) is not None)
            candidates = producers.get(reference["OutputUUID"].casefold(), []) if valid else []
            valid = valid and len(candidates) == 1 and candidates[0][0] < action_index
            if valid:
                # A display label alone does not prove a producer's output name.
                # These bounded profiles require an explicitly named producer.
                valid = candidates[0][1].get("CustomOutputName") == reference["OutputName"]
        if not valid:
            raise GateError("E_PARAMETER_WIRE", "The compiled parameter is outside the supported profile: " + parameter["name"])


def repeat_contexts(actions: list[dict]) -> dict[int, list[str]]:
    """Read native loop structure for the opted-in observed repeat-item profile."""
    kinds = {"is.workflow.actions.repeat.count", "is.workflow.actions.repeat.each"}
    stack, seen, contexts = [], set(), {}
    for index, action in enumerate(actions):
        contexts[index] = [entry[0] for entry in stack]
        identifier = action.get("WFWorkflowActionIdentifier")
        if identifier not in kinds:
            continue
        params = action.get("WFWorkflowActionParameters", {})
        mode, group = params.get("WFControlFlowMode"), params.get("GroupingIdentifier")
        if (type(mode) is not int or mode not in {0, 2} or type(group) is not str
                or re.fullmatch(r"[0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}", group) is None):
            raise GateError("E_PARAMETER_CONTEXT", "The observed repeat context requires native loop markers")
        identity = group.casefold()
        if mode == 0:
            if identity in seen:
                raise GateError("E_PARAMETER_CONTEXT", "A native repeat group is reused")
            seen.add(identity)
            stack.append((identifier, identity))
        elif not stack or stack.pop() != (identifier, identity):
            raise GateError("E_PARAMETER_CONTEXT", "The native repeat groups are not correctly nested")
    if stack:
        raise GateError("E_PARAMETER_CONTEXT", "The native repeat groups are not closed")
    return contexts


def verify_descriptors(data: bytes, rows: list[dict], state: dict, include_observed_parameters: bool = False,
                       parameter_variants: dict[str, str] | None = None,
                       parameter_variant_occurrences: dict[str, dict[int, str]] | None = None) -> int:
    profiles = enabled_parameter_profiles(include_observed_parameters, parameter_variants)
    occurrence_profiles = parameter_occurrence_profiles(
        rows, state, include_observed_parameters, parameter_variants, parameter_variant_occurrences)
    expected = {row["shortcutActionIdentifier"]: row["appIntentDescriptor"] for row in rows
                if (not row["parameters"] or row["shortcutActionIdentifier"] in profiles)
                and available(row, state["platform"], state["osVersion"])}
    actions = plistlib.loads(data).get("WFWorkflowActions", [])
    needs_context = (any("requiredRepeatContext" in p for p in profiles.values())
                     or any("requiredRepeatContext" in p for slots in occurrence_profiles.values() for p in slots.values()))
    contexts = repeat_contexts(actions) if needs_context else {}
    producers = {}
    for index, action in enumerate(actions):
        params = action.get("WFWorkflowActionParameters", {})
        if type(params.get("UUID")) is str:
            producers.setdefault(params["UUID"].casefold(), []).append((index, params))
    count, occurrences, consumed = 0, {}, set()
    for index, action in enumerate(actions):
        identifier = action.get("WFWorkflowActionIdentifier", "")
        if not identifier.startswith(BUNDLE + "."):
            continue
        descriptor = action.get("WFWorkflowActionParameters", {}).get("AppIntentDescriptor")
        # JSON comparison preserves Boolean-vs-number identity, unlike Python's
        # dictionary equality. This is validation of compiler output, not emission.
        if identifier not in expected or json.dumps(descriptor, sort_keys=True) != json.dumps(expected[identifier], sort_keys=True):
            raise GateError("E_DESCRIPTOR", "The compiled Actions descriptor is unsupported or differs from the original: " + identifier)
        occurrence = occurrences.get(identifier, 0) + 1
        occurrences[identifier] = occurrence
        profile = occurrence_profiles.get(identifier, {}).get(occurrence)
        if profile is not None:
            consumed.add((identifier, occurrence))
        else:
            profile = profiles.get(identifier)
        if profile is not None:
            verify_parameter_profile(action["WFWorkflowActionParameters"], profile, producers, index,
                                     contexts.get(index))
        count += 1
    unused = {(identifier, number) for identifier, slots in occurrence_profiles.items() for number in slots} - consumed
    if unused:
        targets = ", ".join(identifier + "@" + str(number) for identifier, number in sorted(unused))
        raise GateError("E_PARAMETER_OCCURRENCE_UNUSED", "Configured action occurrences were not emitted: " + targets)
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


def compile_source(compiler: Path, source: Path, output: Path, mode: str, rows: list[dict], state: dict,
                   include_observed_parameters: bool = False,
                   parameter_variants: dict[str, str] | None = None,
                   parameter_variant_occurrences: dict[str, dict[int, str]] | None = None) -> dict:
    compiler = compiler.resolve(strict=True)
    compiler_sha = digest(compiler.read_bytes())
    source = source.resolve(strict=True)
    output = output.resolve()
    if source == output:
        raise GateError("E_OUTPUT_SOURCE", "The output must not replace its input source")
    if mode not in {"legacy", "v2"}:
        raise GateError("E_MODE", "The compiler mode must be legacy or v2")
    original = source.read_bytes()
    declarations = library(rows, state, mode, include_observed_parameters, parameter_variants).encode()
    resolved = parameter_occurrence_profiles(rows, state, include_observed_parameters,
                                             parameter_variants, parameter_variant_occurrences)
    occurrence_selections = {identifier: {number: profile["variantIdentifier"] for number, profile in slots.items()}
                             for identifier, slots in resolved.items()}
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
            action_count = verify_descriptors(compiled, rows, state, include_observed_parameters,
                                              parameter_variants, occurrence_selections)
            product_sha = digest(compiled)
            if digest(compiler.read_bytes()) != compiler_sha:
                raise GateError("E_COMPILER_CHANGED", "The compiler changed during compilation")
            os.replace(staged, output)
        receipt = {"status": "COMPILED_UNSIGNED", "mode": mode, "sourceSha256": digest(original),
                "metadataSha256": SOURCE_SHA256, "discoverySha256": DISCOVERY_SHA256,
                "librarySha256": digest(declarations),
                "compilerSha256": compiler_sha, "outputSha256": product_sha,
                "providerActionCount": action_count,
                "observedParameterProfilesEnabled": include_observed_parameters,
                "selectedParameterVariants": dict(parameter_variants or {}),
                "nativeDescriptorsSha256": NATIVE_DESCRIPTORS_SHA256,
                "signed": False, "imported": False, "executed": False, "nativeRuntimeVerified": False}
        if occurrence_selections:
            receipt["selectedParameterVariantOccurrences"] = [
                {"nativeActionIdentifier": identifier, "occurrence": number, "variantIdentifier": variant}
                for identifier, slots in sorted(occurrence_selections.items()) for number, variant in sorted(slots.items())]
        return receipt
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
        command.add_argument("--enable-observed-parameters", action="store_true",
                             help="Enable only observed parameter profiles; native runtime remains unverified")
        command.add_argument("--parameter-variant", action="append", default=[], metavar="NATIVE_ID=VARIANT",
                             help="Select an observed alternative for one exact native action ID; defaults stay unchanged")
    build.add_argument("--parameter-variant-at", action="append", default=[], metavar="NATIVE_ID@N=VARIANT",
                       help="Compile-only one-based occurrence override; unspecified calls keep their default profile")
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
            variants = parse_parameter_variants(args.parameter_variant)
            result = catalog(rows, state, args.enable_observed_parameters, variants) if args.command == "catalog" else compile_source(
                args.compiler, args.source, args.output, args.mode, rows, state, args.enable_observed_parameters, variants,
                parse_parameter_variant_occurrences(args.parameter_variant_at))
        print(json.dumps(result, ensure_ascii=False, indent=2))
        return 0
    except (GateError, OSError, ValueError, subprocess.SubprocessError) as exc:
        print(json.dumps({"ok": False, "code": getattr(exc, "code", "E_ACTIONS_APP"), "error": str(exc)}), file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
