#!/usr/bin/env python3
"""Observe original App Intent descriptors and parameter serialization on macOS.

This does not run an action, modify Shortcuts, or prove device acceptance.
Outer identifiers must be supplied from an independently observed registry or
Apple workflow. They are deliberately not generated from the metadata file.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import pathlib
import plistlib
import subprocess
import sys
import tempfile

JXA = r"""
ObjC.import('Foundation');
['WorkflowKit', 'ActionKit'].forEach(function(name) {
    if (!$.NSBundle.bundleWithPath('/System/Library/PrivateFrameworks/' + name + '.framework').load)
        throw new Error('Could not load native framework: ' + name);
});
function run(argv) {
    const payload = JSON.parse(ObjC.unwrap($.NSString.stringWithContentsOfFileEncodingError(
        $(argv[0]), $.NSUTF8StringEncoding, null)));
    const provider = $.NSClassFromString('WFLinkActionProvider').sharedProvider;
    const decoder = $.NSClassFromString('LNMetadataProvider');
    const results = [];
    for (const item of payload.actions) {
        const request = $.NSClassFromString('WFActionRequest').alloc
            .initWithActionIdentifierSerializedParameters($(item.outerIdentifier), $({}));
        const descriptor = provider
            .appDescriptorForActionRequestFullyQualifiedIdentifierForceLocalActionsOnly(request, null, true);
        if (descriptor.isNil()) throw new Error('Native descriptor unavailable: ' + item.outerIdentifier);
        const serialized = ObjC.deepUnwrap(descriptor.serializedRepresentation);
        if (serialized.BundleIdentifier !== payload.bundleIdentifier ||
            serialized.AppIntentIdentifier !== item.raw.identifier)
            throw new Error('Native descriptor does not match source metadata: ' + item.outerIdentifier);
        const metadata = decoder.decodedActionMetadataFromJSONError($(JSON.stringify(item.raw)), null);
        if (metadata.isNil()) throw new Error('Native metadata decode failed: ' + item.outerIdentifier);
        const observations = [];
        const parameters = metadata.parameters;
        for (let i = 0; i < Number(parameters.count); i++) {
            const parameter = parameters.objectAtIndex(i);
            const sample = item.parameters[i];
            const helper = parameter.valueType.wf_parameterDefinitionWithParameterMetadata(parameter);
            if (helper.isNil()) throw new Error('Native parameter helper unavailable: ' + sample.key);
            const states = [];
            for (const input of sample.samples) {
                const linkValue = helper.linkValueWithValue($(input));
                const state = helper.parameterStateFromLinkValue(linkValue);
                if (state.isNil()) throw new Error('Native parameter state unavailable: ' + sample.key);
                states.push({input: input, serialized: ObjC.deepUnwrap(state.serializedRepresentation),
                             stateClass: ObjC.unwrap(state.className)});
            }
            observations.push({key: sample.key, helperClass: ObjC.unwrap(helper.className), states: states});
        }
        results.push({outerIdentifier: item.outerIdentifier, descriptor: serialized,
                      descriptorClass: ObjC.unwrap(descriptor.className), parameters: observations});
    }
    return JSON.stringify(results);
}
"""


def digest(path: pathlib.Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def source_parameter(parameter: dict, enums: dict) -> dict:
    value_type = parameter.get("valueType", {})
    record = {
        "key": parameter["name"],
        "optional": bool(parameter.get("isOptional", False)),
        "valueType": value_type,
    }
    specifics = parameter.get("typeSpecificMetadata", [])
    if isinstance(specifics, list):
        for key, value in zip(specifics[::2], specifics[1::2]):
            if key == "LNValueTypeSpecificMetadataKeyDefaultValue":
                record["declaredDefault"] = value
    if "linkEnumeration" in value_type:
        identifier = value_type["linkEnumeration"]["wrapper"]["identifier"]
        enumeration = enums.get(identifier)
        if enumeration is None:
            raise ValueError(f"Missing original enum metadata: {identifier}")
        record["enumIdentifier"] = identifier
        record["enumCases"] = [case["identifier"] for case in enumeration["cases"]]
        record["samples"] = record["enumCases"]
    elif value_type.get("primitive", {}).get("wrapper", {}).get("typeIdentifier") == 0:
        record["samples"] = ["Cherri coverage"]
    else:
        raise ValueError(f"Parameter {parameter['name']} requires a separately verified native encoder")
    return record


def read_source(app: pathlib.Path, outer_identifiers: list[str]) -> tuple[dict, dict]:
    info_path = app / "Contents/Info.plist"
    metadata_path = app / "Contents/Resources/Metadata.appintents/extract.actionsdata"
    info = plistlib.loads(info_path.read_bytes())
    metadata = json.loads(metadata_path.read_bytes())
    bundle = info["CFBundleIdentifier"]
    enums = {entry["identifier"]: entry for entry in metadata.get("enums", [])}
    records, requests = [], []
    if len(set(outer_identifiers)) != len(outer_identifiers):
        raise ValueError("Duplicate outer identifiers")
    for outer in outer_identifiers:
        prefix = bundle + "."
        if not outer.startswith(prefix):
            raise ValueError(f"Outer identifier is not in the observed app namespace: {outer}")
        identifier = outer[len(prefix):]
        action = metadata.get("actions", {}).get(identifier)
        if action is None or action.get("identifier") != identifier:
            raise ValueError(f"Outer identifier has no exact original metadata match: {outer}")
        visibility = action.get("visibilityMetadata", {})
        if not visibility.get("isDiscoverable", action.get("isDiscoverable", False)):
            raise ValueError(f"Non-discoverable action excluded: {outer}")
        if visibility.get("assistantOnly") or action.get("requiredCapabilities"):
            raise ValueError(f"Assistant-only or capability-gated action excluded: {outer}")
        if any(part in identifier.lower() for part in ("widget", "configuration", "test")):
            raise ValueError(f"Configuration/widget/test action excluded: {outer}")
        macos = action.get("availabilityAnnotations", {}).get("LNPlatformNameMACOS", {})
        if macos.get("obsoletedVersion") == "*":
            raise ValueError(f"Unsupported macOS action excluded: {outer}")
        parameters = [source_parameter(p, enums) for p in action.get("parameters", [])]
        records.append({
            "outerIdentifier": outer,
            "appIntentIdentifier": identifier,
            "discoverable": True,
            "visibilityMetadata": visibility,
            "requiredCapabilities": action.get("requiredCapabilities", []),
            "availability": action.get("availabilityAnnotations", {}),
            "parameters": [{k: v for k, v in p.items() if k != "samples"} for p in parameters],
        })
        requests.append({"outerIdentifier": outer, "raw": action, "parameters": parameters})
    source = {
        "app": app.name,
        "bundleIdentifier": bundle,
        "appVersion": info.get("CFBundleShortVersionString"),
        "metadataPath": str(metadata_path),
        "metadataSHA256": digest(metadata_path),
        "infoPlistSHA256": digest(info_path),
        "actions": records,
    }
    return source, {"bundleIdentifier": bundle, "actions": requests}


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--app-bundle", required=True, type=pathlib.Path)
    parser.add_argument("--action-id", required=True, action="append",
                        help="Exact outer identifier from an independently observed Apple source")
    parser.add_argument("--output", required=True, type=pathlib.Path)
    args = parser.parse_args()
    if sys.platform != "darwin":
        parser.error("The native observation requires macOS; it is not emulated on other platforms")
    try:
        source, payload = read_source(args.app_bundle, args.action_id)
        with tempfile.TemporaryDirectory(prefix="cherri-app-intent-metadata-") as temporary:
            payload_path = pathlib.Path(temporary) / "input.json"
            payload_path.write_text(json.dumps(payload), encoding="utf-8")
            process = subprocess.run(
                ["/usr/bin/osascript", "-l", "JavaScript", "-e", JXA, str(payload_path)],
                capture_output=True, text=True, timeout=60, check=False,
            )
        if process.returncode:
            raise RuntimeError(f"Native observation failed ({process.returncode}): {process.stderr.strip()}")
        result = {
            "schemaVersion": 1,
            "observationKind": "native-descriptor-and-parameter-state-serialization",
            "actionExecution": "NOT_RUN",
            "fullWorkflowSerialization": "NOT_OBSERVED",
            "os": subprocess.check_output(["sw_vers"], text=True).strip(),
            "probeSHA256": digest(pathlib.Path(__file__)),
            "source": source,
            "native": json.loads(process.stdout),
        }
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(json.dumps(result, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        # Read back the durable artifact before reporting its checksum.
        reread = json.loads(args.output.read_text(encoding="utf-8"))
        if len(reread["native"]) != len(args.action_id):
            raise RuntimeError("Native observation count differs from requested count")
        print(json.dumps({"output": str(args.output), "sha256": digest(args.output),
                          "actions": len(reread["native"]), "actionExecution": "NOT_RUN"}))
        return 0
    except (OSError, ValueError, RuntimeError, subprocess.SubprocessError) as error:
        print(str(error), file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
