#!/usr/bin/env python3
"""Search and use the shared, opt-in Actions catalog from docs and installed Skills."""
from __future__ import annotations

import argparse
import importlib.util
import json
from pathlib import Path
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


def shared_catalog(adapter, provider_path=None, enabled=False, platform="macos", include_observed_parameters=False):
    rows = adapter.load_authoring_source()
    state = None
    if enabled or provider_path is not None:
        state = adapter.provider_state(provider_path, enabled, platform)
    return rows, state, adapter.catalog(rows, state, include_observed_parameters)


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
               "parameterizedCallableCount")}
    # An installation's private bundle path is unnecessary for a consumer result.
    result["target"] = None if state is None else {
        key: state[key] for key in ("platform", "osVersion", "observedAt", "evidenceKind")}
    result["providerEnabled"] = state is not None
    result["nativeRuntimeVerified"] = False
    return result


def selected_snippet(adapter, rows, state, catalog, name, mode):
    if state is None:
        raise adapter.GateError("E_PROVIDER_DISABLED", "A snippet requires explicit activation and a current target-device inventory")
    selected = [row for row in catalog["actions"]
                if name in (row.get("cherriName"), row.get("shortcutActionIdentifier"))]
    if len(selected) != 1:
        raise adapter.GateError("E_ACTION_SELECTION", "Select one exact Cherri name or Shortcut action identifier")
    item = selected[0]
    if item["canInsert"] is not True or not item.get("insertionSnippet"):
        raise adapter.GateError("E_ACTION_INELIGIBLE", "The shared catalog has not enabled insertion for this action on this target")
    original = [row for row in rows if row["shortcutActionIdentifier"] == item["shortcutActionIdentifier"]]
    if len(original) != 1:
        raise adapter.GateError("E_ACTION_SELECTION", "The selected action lacks a unique authoring definition")
    declarations = adapter.library(original, state, mode)
    return {"schema": "cherri.actions-app-consumer-snippet/v1", "mode": mode,
            "catalog": provenance(catalog, state), "action": item,
            "insertionSnippet": item["insertionSnippet"], "declarations": declarations,
            "standaloneSource": declarations + "\n" + item["insertionSnippet"] + "\n",
            "signed": False, "imported": False, "executed": False,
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
    build = sub.add_parser("compile", help="Compile named Actions calls through the existing unsigned adapter")
    build.add_argument("source", type=Path)
    build.add_argument("--output", type=Path, required=True)
    build.add_argument("--compiler", type=Path, required=True)
    build.add_argument("--mode", choices=("legacy", "v2"), default="v2")
    build.add_argument("--enable-observed-parameters", action="store_true",
                       help="Enable the four source-proven parameter profiles, with compiler-output validation")
    search.add_argument("--enable-observed-parameters", action="store_true")
    for command in (search, snippet, build):
        command.add_argument("--enable-actions-app", action="store_true")
        command.add_argument("--provider-state", type=Path)
        command.add_argument("--platform", choices=("macos", "ios", "visionos"), default="macos")
    docs = sub.add_parser("reference", help="Render a metadata-only Markdown reference from the same catalog")
    docs.add_argument("--query", default="")
    args = parser.parse_args(argv)
    try:
        adapter = load_adapter()
        rows, state, catalog = shared_catalog(adapter, getattr(args, "provider_state", None),
                                             getattr(args, "enable_actions_app", False),
                                             getattr(args, "platform", "macos"),
                                             getattr(args, "enable_observed_parameters", False))
        if args.command == "reference":
            print(reference(catalog, args.query), end="")
            return 0
        if args.command == "search":
            matches = search_catalog(catalog, args.query, args.eligible_only)
            result = {"schema": "cherri.actions-app-consumer-search/v1",
                      "catalog": provenance(catalog, state), "query": args.query,
                      "count": len(matches), "actions": matches}
        elif args.command == "snippet":
            result = selected_snippet(adapter, rows, state, catalog, args.name, args.mode)
        else:
            # Reuse the original compiler/descriptor verification and unsigned
            # output path; the consumer never synthesizes Shortcut plist.
            if state is None:
                raise adapter.GateError("E_PROVIDER_DISABLED", "Enable Actions and supply a current target-device inventory")
            options = {"include_observed_parameters": True} if args.enable_observed_parameters else {}
            result = adapter.compile_source(args.compiler, args.source, args.output, args.mode, rows, state, **options)
        print(json.dumps(result, ensure_ascii=False, indent=2))
        return 0
    except (OSError, ValueError, subprocess.SubprocessError) as exc:
        print(json.dumps({"ok": False, "code": getattr(exc, "code", "E_ACTIONS_CONSUMER"),
                          "error": str(exc)}), file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
