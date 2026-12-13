#!/usr/bin/env python3
"""Search and use the shared, opt-in Actions catalog from docs and installed Skills."""
from __future__ import annotations

import argparse
import importlib.util
import json
import math
from pathlib import Path
import re
import subprocess
import sys


def load_adapter():
    # The same directory is retained in the source tree and the Skill package.
    # Do not search the working directory or PYTHONPATH for a provider adapter.
    path = Path(__file__).resolve().with_name("actions_app.py")
    spec = importlib.util.spec_from_file_location("cherri_actions_app_provider", path)
    if spec is None or spec.loader is None:
        raise ValueError("Actions provider adapter is unavailable")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def shared_catalog(adapter, provider_path=None, enabled=False, platform="macos", include_observed_parameters=False,
                   parameter_variants=None):
    rows = adapter.load_authoring_source()
    state = None
    if enabled or provider_path is not None:
        state = adapter.provider_state(provider_path, enabled, platform)
    return rows, state, adapter.catalog(rows, state, include_observed_parameters, parameter_variants)


def search_catalog(catalog, query="", eligible_only=False):
    needle = query.strip().casefold()

    def labels(row):
        descriptor = row.get("appIntentDescriptor") or {}
        return [row.get("cherriName") or "", row.get("title") or "",
                row.get("shortcutActionIdentifier") or "",
                row.get("intentIdentifier") or descriptor.get("AppIntentIdentifier", "")]

    matches = [row for row in catalog["actions"]
               if (not eligible_only or row["canInsert"] is True)
               and (not needle or needle in "\n".join(labels(row) + [row.get("description") or ""]).casefold())]
    # Keep source order within each group, including descriptor-disabled entries.
    return ([row for row in matches if needle and needle in [s.casefold() for s in labels(row)]]
            + [row for row in matches if not needle or needle not in [s.casefold() for s in labels(row)]])


def provenance(catalog, state):
    result = {key: catalog[key] for key in
              ("schema", "sourceSha256", "discoverySha256", "nativeDescriptorsSha256",
               "providerVersion", "count", "parameterCount", "descriptorSourceCount",
               "discoveryOnlyCount", "callableCount", "observedParameterProfileCount",
               "parameterizedCallableCount", "enumCount", "observedParameterVariantCount")}
    # An installation's private bundle path is unnecessary for a consumer result.
    result["target"] = None if state is None else {
        key: state[key] for key in ("platform", "osVersion", "observedAt", "evidenceKind")}
    result["providerEnabled"] = state is not None
    result["nativeRuntimeVerified"] = False
    return result


def selected_action(adapter, catalog, name, allow_intent_identifier=False):
    if not isinstance(name, str) or not name:
        raise adapter.GateError("E_ACTION_SELECTION", "Select one exact Cherri name or Shortcut action identifier")
    selected = []
    for row in catalog["actions"]:
        names = [row.get("cherriName"), row.get("shortcutActionIdentifier")]
        if allow_intent_identifier:
            names.append(row.get("intentIdentifier") or
                         (row.get("appIntentDescriptor") or {}).get("AppIntentIdentifier"))
        if name in names:
            selected.append(row)
    if len(selected) != 1:
        raise adapter.GateError("E_ACTION_SELECTION", "Select one exact Cherri name or Shortcut action identifier")
    return selected[0]


def parse_arguments(adapter, value):
    def unique_object(pairs):
        result = {}
        for key, item in pairs:
            if key in result:
                raise adapter.GateError("E_ACTION_ARGUMENTS", "Duplicate argument key: " + key)
            result[key] = item
        return result
    try:
        arguments = json.loads(value, object_pairs_hook=unique_object)
    except json.JSONDecodeError as exc:
        raise adapter.GateError("E_ACTION_ARGUMENTS", "Arguments must be a valid JSON object") from exc
    if type(arguments) is not dict:
        raise adapter.GateError("E_ACTION_ARGUMENTS", "Arguments must be a JSON object")
    return arguments


def literal_text_expression(adapter, value, mode):
    """Use existing source literals; never interpolate or repair native values."""
    if type(value) is not str:
        raise adapter.GateError("E_ACTION_ARGUMENTS", "Supply literal text for this parameter")
    # The original compiler's Plist string path cannot preserve invalid XML
    # characters or isolated UTF-16 surrogates. Refuse, rather than rewrite.
    if any(not (ord(char) in (9, 10, 13) or 0x20 <= ord(char) <= 0xD7FF
                or 0xE000 <= ord(char) <= 0xFFFD or 0x10000 <= ord(char) <= 0x10FFFF)
           for char in value):
        raise adapter.GateError("E_ACTION_ARGUMENTS", "Literal text contains an unrepresentable Plist character")
    if mode == "legacy" and ("{" in value or "}" in value):
        # Legacy double quotes interpolate braces. Raw quotes preserve braces
        # but cannot terminate after a backslash; source line normalization also
        # changes a literal CR. Refuse those combined forms instead of changing
        # their values. Escaped ordinary quotes preserve CR when braces are absent.
        if value.endswith("\\") or "\r" in value:
            raise adapter.GateError("E_ACTION_ARGUMENTS",
                                    "Legacy cannot represent literal braces with CR or a trailing backslash; use V2")
        return "'" + value.replace("'", "\\'") + "'"
    # V2 plain strings never interpolate. The Legacy fallback has no braces.
    # Actual Unicode avoids Legacy's unsupported JSON \u escape interpretation.
    return json.dumps(value, ensure_ascii=False)


def parameterized_call(adapter, item, arguments, mode):
    profile = item.get("observedParameterProfile")
    if item.get("canCompileWithParameters") is not True or not profile:
        raise adapter.GateError("E_ACTION_INELIGIBLE", "The shared catalog has not enabled parameter authoring for this action on this target")
    parameters = profile["parameters"]
    if type(arguments) is not dict or set(arguments) != {p["name"] for p in parameters}:
        raise adapter.GateError("E_ACTION_ARGUMENTS", "Supply exactly the required observed parameter names")
    expressions, bindings = [], []
    for parameter in parameters:
        value, kind = arguments[parameter["name"]], parameter["wireType"]
        if kind in {"single-output-text-token", "output-attachment", "formatted-current-date-text-token"}:
            if (type(value) is not dict or set(value) != {"reference"}
                    or type(value["reference"]) is not str
                    or re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*", value["reference"]) is None):
                raise adapter.GateError("E_ACTION_ARGUMENTS", "Supply a named source reference for " + parameter["name"])
            name = value["reference"]
            if name not in bindings:
                bindings.append(name)
            expressions.append((('f' if mode == "v2" else '') + '"{' + name + '}"')
                               if kind in {"single-output-text-token", "formatted-current-date-text-token"} else name)
        elif kind in {"system-input-attachment", "current-date-text-token"}:
            system = "ShortcutInput" if kind == "system-input-attachment" else "CurrentDate"
            if (type(value) is not dict or set(value) != {"system"}
                    or type(value["system"]) is not str or value["system"] != system):
                raise adapter.GateError("E_ACTION_ARGUMENTS", "Supply the observed system reference for " + parameter["name"])
            # These are existing compiler globals, not caller-defined producers.
            expressions.append(system if kind == "system-input-attachment" else
                               (('f' if mode == "v2" else '') + '"{CurrentDate}"'))
        elif kind == "repeat-item-text-token":
            if (type(value) is not dict or set(value) != {"system"}
                    or type(value["system"]) is not str or value["system"] != parameter["sourceGlobal"]):
                raise adapter.GateError("E_ACTION_ARGUMENTS", "Supply the observed repeat-item system reference for " + parameter["name"])
            expressions.append(('f' if mode == "v2" else '') + '"{' + parameter["sourceGlobal"] + '}"')
        elif kind == "observed-real":
            if (type(value) is not float or not math.isfinite(value)
                    or value.hex() not in {v.hex() for v in parameter["values"]}):
                raise adapter.GateError("E_ACTION_ARGUMENTS", "Supply an observed real number for " + parameter["name"])
            expressions.append(json.dumps(value, allow_nan=False))
        elif kind == "observed-integer":
            if type(value) is not int or value not in parameter["values"]:
                raise adapter.GateError("E_ACTION_ARGUMENTS", "Supply an observed integer for " + parameter["name"])
            expressions.append(str(value))
        elif kind == "literal-text":
            expressions.append(literal_text_expression(adapter, value, mode))
        elif kind == "literal-boolean":
            if type(value) is not bool:
                raise adapter.GateError("E_ACTION_ARGUMENTS", "Supply a Boolean for " + parameter["name"])
            expressions.append("true" if value else "false")
        elif kind == "positive-decimal-text":
            if type(value) is not str or re.fullmatch(r"0*[1-9][0-9]*", value) is None:
                raise adapter.GateError("E_ACTION_ARGUMENTS", "Supply positive decimal text for " + parameter["name"])
            expressions.append(json.dumps(value))
        elif kind == "observed-enum":
            if type(value) is not str or value not in adapter.parameter_enum_values(parameter):
                raise adapter.GateError("E_ACTION_ARGUMENTS", "Select a supported enumeration value for " + parameter["name"])
            expressions.append(json.dumps(value))
        else:
            raise adapter.GateError("E_ACTION_ARGUMENTS", "The shared profile has no supported argument expression")
    return item["cherriName"] + "(" + ", ".join(expressions) + ")", bindings


def selected_snippet(adapter, rows, state, catalog, name, mode, arguments=None):
    if state is None:
        raise adapter.GateError("E_PROVIDER_DISABLED", "A snippet requires explicit activation and a current target-device inventory")
    if mode not in {"legacy", "v2"}:
        raise adapter.GateError("E_MODE", "The compiler mode must be legacy or v2")
    item = selected_action(adapter, catalog, name)
    parameterized = arguments is not None and bool(item.get("observedParameterProfile"))
    bindings = []
    if parameterized:
        call, bindings = parameterized_call(adapter, item, arguments, mode)
    else:
        if arguments is not None and (type(arguments) is not dict or arguments):
            raise adapter.GateError("E_ACTION_ARGUMENTS", "This action has no enabled parameter arguments")
        if item["canInsert"] is not True or not item.get("insertionSnippet"):
            raise adapter.GateError("E_ACTION_INELIGIBLE", "The shared catalog has not enabled insertion for this action on this target")
        call = item["insertionSnippet"]
    original = [row for row in rows if row["shortcutActionIdentifier"] == item["shortcutActionIdentifier"]]
    if len(original) != 1:
        raise adapter.GateError("E_ACTION_SELECTION", "The selected action lacks a unique authoring definition")
    variant = item.get("selectedParameterVariant")
    variants = {item["shortcutActionIdentifier"]: variant} if variant is not None else None
    declarations = adapter.library(original, state, mode, parameterized, variants)
    repeat_context = (item.get("observedParameterProfile") or {}).get("requiredRepeatContext", [])
    result = {"schema": "cherri.actions-app-consumer-snippet/v1", "mode": mode,
              "catalog": provenance(catalog, state), "action": item,
              "insertionSnippet": call, "declarations": declarations,
              "standaloneSource": None if bindings or repeat_context else declarations + "\n" + call + "\n",
              "signed": False, "imported": False, "executed": False,
              "nativeRuntimeVerified": False}
    if parameterized:
        # Source references belong to the caller's document. Never fabricate
        # producers/UUIDs or describe a fragment with unbound names as standalone.
        result.update({"schema": "cherri.actions-app-consumer-snippet/v2",
                       "requiredBindings": bindings, "sourceFragment": call + "\n",
                       "observedParameterProfilesEnabled": True,
                       "sourceBindingsVerified": False})
        if repeat_context:
            result.update({"requiredRepeatContext": repeat_context, "sourceControlFlowVerified": False})
    return result


def describe_action(adapter, catalog, name, state=None):
    item = selected_action(adapter, catalog, name, allow_intent_identifier=True)
    identifier = item.get("intentIdentifier") or item["appIntentDescriptor"]["AppIntentIdentifier"]
    discovery = adapter.load_discovery()
    candidates = [row for row in discovery["actions"] if row["intentIdentifier"] == identifier]
    if len(candidates) != 1:
        raise adapter.GateError("E_ACTION_SELECTION", "The selected action lacks unique discovery metadata")
    native = candidates[0]
    if adapter.parameter_facts(native["parameters"]) != item["parameters"]:
        raise adapter.GateError("E_ACTION_METADATA", "The selected parameters differ from shared discovery")
    observed = {p["name"]: p for p in (item.get("observedParameterProfile") or {}).get("parameters", [])}
    details = []
    default_key = "LNValueTypeSpecificMetadataKeyDefaultValue"
    for parameter in native["parameters"]:
        metadata = parameter.get("typeSpecificMetadata", [])
        if type(metadata) is not list or len(metadata) % 2:
            raise adapter.GateError("E_ACTION_METADATA", "Parameter metadata is not a complete key/value sequence")
        entries = {}
        for index in range(0, len(metadata), 2):
            key = metadata[index]
            if type(key) is not str or key in entries:
                raise adapter.GateError("E_ACTION_METADATA", "Parameter metadata contains ambiguous keys")
            entries[key] = metadata[index + 1]
        details.append({"name": parameter["name"],
                        "metadataOptional": parameter.get("isOptional", False),
                        "hasDefaultMetadata": default_key in entries,
                        "defaultValueMetadata": entries.get(default_key),
                        "enumMetadata": adapter.parameter_enumeration(discovery, native, parameter),
                        "acceptedEnumValues": (adapter.parameter_enum_values(observed[parameter["name"]])
                            if observed.get(parameter["name"], {}).get("wireType") == "observed-enum" else None),
                        "observedWireProfile": observed.get(parameter["name"]),
                        "requiredForObservedProfile": parameter["name"] in observed})
    return {"schema": "cherri.actions-app-consumer-action/v1",
            "catalog": provenance(catalog, state), "action": item,
            "metadataContainerBundleIdentifier": native["metadataContainerBundleIdentifier"],
            "parameterMetadata": native["parameters"], "parameterDetails": details,
            "metadataDefaultsAreWireDefaults": False, "metadataEnumValuesAreWireObservations": False,
            "nativeRuntimeVerified": False}


def markdown_cell(value):
    # Metadata descriptions are text, not HTML or Markdown instructions.
    return (str(value).replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")
            .replace("\\", "&#92;").replace("|", "&#124;").replace("`", "&#96;")
            .replace("\r", " ").replace("\n", " "))


def reference(catalog, query=""):
    matches = search_catalog(catalog, query)
    lines = ["# Actions reference", "",
             "This reference comes from the shared Actions catalog. It records metadata; "
             "it does not activate a provider or establish native execution.", "",
             "Use `search` with a current target inventory, then `snippet` or `compile`, "
             "to apply the same provider, platform and authoring gates.", "",
             "- Catalog: `" + catalog["schema"] + "`",
             "- Provider version: `" + catalog["providerVersion"] + "`",
             "- Metadata SHA-256: `" + catalog["sourceSha256"] + "`",
             "- Discovery SHA-256: `" + catalog["discoverySha256"] + "`",
             "- Native descriptor SHA-256: `" + catalog["nativeDescriptorsSha256"] + "`", "",
             "| Action | Cherri name | Authoring evidence | Parameters | Description |",
             "| --- | --- | --- | ---: | --- |"]
    for row in matches:
        lines.append("| " + " | ".join(markdown_cell(value) for value in (
            row.get("title", ""), row.get("cherriName") or "Unavailable",
            row["authoringStatus"], len(row["parameters"]), row.get("description", ""))) + " |")
    return "\n".join(lines) + "\n"


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    search = sub.add_parser("search", help="Search all observed metadata; insertion is disabled by default")
    search.add_argument("--query", default="")
    search.add_argument("--eligible-only", action="store_true")
    snippet = sub.add_parser("snippet", help="Emit an eligible named call and its compiler-owned declarations")
    snippet.add_argument("name")
    snippet.add_argument("--mode", choices=("legacy", "v2"), default="v2")
    snippet.add_argument("--arguments-json", help="Exact observed arguments as JSON; source references use {\"reference\": \"name\"}")
    snippet.add_argument("--enable-observed-parameters", action="store_true")
    describe = sub.add_parser("describe", help="Read complete original parameter metadata for one exact action")
    describe.add_argument("name")
    describe.add_argument("--enable-observed-parameters", action="store_true")
    build = sub.add_parser("compile", help="Compile named Actions calls through the existing unsigned adapter")
    build.add_argument("source", type=Path)
    build.add_argument("--output", type=Path, required=True)
    build.add_argument("--compiler", type=Path, required=True)
    build.add_argument("--mode", choices=("legacy", "v2"), default="v2")
    build.add_argument("--enable-observed-parameters", action="store_true",
                       help="Enable source-proven parameter profiles, with compiler-output validation")
    build.add_argument("--parameter-variant-at", action="append", default=[], metavar="NATIVE_ID@N=VARIANT",
                       help="Compile-only observed variant for a one-based exact native action occurrence")
    search.add_argument("--enable-observed-parameters", action="store_true")
    for command in (search, snippet, build, describe):
        command.add_argument("--enable-actions-app", action="store_true")
        command.add_argument("--provider-state", type=Path)
        command.add_argument("--platform", choices=("macos", "ios", "visionos"), default="macos")
        command.add_argument("--parameter-variant", action="append", default=[], metavar="NATIVE_ID=VARIANT",
                             help="Select an observed alternative for one exact native action ID")
    docs = sub.add_parser("reference", help="Render a metadata-only Markdown reference from the same catalog")
    docs.add_argument("--query", default="")
    args = parser.parse_args(argv)
    try:
        adapter = load_adapter()
        variants = adapter.parse_parameter_variants(getattr(args, "parameter_variant", None))
        rows, state, catalog = shared_catalog(adapter, getattr(args, "provider_state", None),
                                             getattr(args, "enable_actions_app", False),
                                             getattr(args, "platform", "macos"),
                                             getattr(args, "enable_observed_parameters", False), variants)
        if args.command == "reference":
            print(reference(catalog, args.query), end="")
            return 0
        if args.command == "search":
            matches = search_catalog(catalog, args.query, args.eligible_only)
            result = {"schema": "cherri.actions-app-consumer-search/v1",
                      "catalog": provenance(catalog, state), "query": args.query,
                      "count": len(matches), "actions": matches}
        elif args.command == "describe":
            result = describe_action(adapter, catalog, args.name, state)
        elif args.command == "snippet":
            arguments = None if args.arguments_json is None else parse_arguments(adapter, args.arguments_json)
            result = selected_snippet(adapter, rows, state, catalog, args.name, args.mode, arguments)
        else:
            # Reuse the original compiler/descriptor verification and unsigned
            # output path; the consumer never synthesizes Shortcut plist.
            if state is None:
                raise adapter.GateError("E_PROVIDER_DISABLED", "Enable Actions and supply a current target-device inventory")
            options = {"include_observed_parameters": True} if args.enable_observed_parameters else {}
            if variants:
                options["parameter_variants"] = variants
            if args.parameter_variant_at:
                options["parameter_variant_occurrences"] = adapter.parse_parameter_variant_occurrences(args.parameter_variant_at)
            result = adapter.compile_source(args.compiler, args.source, args.output, args.mode, rows, state, **options)
        print(json.dumps(result, ensure_ascii=False, indent=2))
        return 0
    except (OSError, ValueError, subprocess.SubprocessError) as exc:
        print(json.dumps({"ok": False, "code": getattr(exc, "code", "E_ACTIONS_CONSUMER"),
                          "error": str(exc)}), file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
