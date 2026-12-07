#!/usr/bin/env python3
"""Load pinned component manifests and reuse their existing wire primitives.

The lock file records source identities, not a second action catalogue. Dispatch
keys, parameter names, fixed values and callable names come from the component
manifests. The small adapter table describes their existing manifest formats.
"""
from __future__ import annotations

import hashlib
import importlib.util
import json
from pathlib import Path
import sys

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parent


class RegistryError(ValueError):
    """A frozen component or its manifest no longer matches the selected release."""


def ensure(condition, message):
    if not condition:
        raise RegistryError(message)


def read_pinned(root, record):
    relative = Path(record["path"])
    ensure(not relative.is_absolute() and ".." not in relative.parts,
           "E_COMPONENT_PATH")
    path = root / relative
    ensure(not any(p.is_symlink() for p in [path, *path.parents]),
           "E_COMPONENT_SYMLINK")
    data = path.read_bytes()
    ensure(len(data) == record["bytes"]
           and hashlib.sha256(data).hexdigest() == record["sha256"],
           "E_COMPONENT_DIGEST: " + str(relative))
    return path, data


def load_guard(path, data, name):
    spec = importlib.util.spec_from_file_location("pure_pack_" + name, path)
    module = importlib.util.module_from_spec(spec)
    # Execute the bytes which were checked, rather than reopening the entry file.
    exec(compile(data, str(path), "exec"), module.__dict__)
    return module


def manifest_profiles(manifest, shape):
    """Adapt only the frozen, already published manifest representations."""
    if shape in {"profiles", "title", "notes"}:
        key = {"title": "titleKey", "notes": "notesKey"}.get(shape, "valueKey")
        return [{"callable": p["callable"], "identifier": p["identifier"],
                 "valueKey": p[key], "fixedParameters": p["fixedParameters"]}
                for p in manifest["profiles"]]
    module = manifest["module"]
    if shape == "parameters":
        values = [p["key"] for p in module["parameters"] if p["key"] != "WFInput"]
        ensure(len(values) == 1, "E_MANIFEST_PARAMETERS")
        return [{"callable": module["alias"], "identifier": module["actionIdentifier"],
                 "valueKey": values[0], "fixedParameters": module["fixedParameters"]}]
    if shape == "fixed-module":
        return [{"callable": module["alias"], "identifier": module["actionIdentifier"],
                 "valueKey": module["parameterKey"],
                 "fixedParameters": {"WFContentItemPropertyName": module["fixedProperty"],
                                     "Mode": module["fixedMode"],
                                     "ValueLabel": module["fixedValueLabel"]}}]
    if shape == "fixed-root":
        return [{"callable": manifest["alias"], "identifier": manifest["identifier"],
                 "valueKey": manifest["parameterKey"],
                 "fixedParameters": manifest["fixedParameters"]}]
    raise RegistryError("E_MANIFEST_ADAPTER")


class Registry:
    def __init__(self, roots=None, lock_path=None):
        self.lock_path = Path(lock_path or HERE / "components.lock.json")
        self.lock_bytes = self.lock_path.read_bytes()
        self.lock = json.loads(self.lock_bytes)
        ensure(self.lock.get("schemaVersion") == 1, "E_LOCK_VERSION")
        default = HERE / "components" if (HERE / "components").exists() else HERE.parent
        roots = [Path(root).absolute() for root in (roots or [default])]
        self.components, self.profiles, self.identifiers = {}, {}, set()
        self.workflow_components, self.workflow_identifiers = {}, set()
        names, pending = set(), []
        for entry in self.lock["components"]:
            name = entry["id"]
            ensure(name not in names, "E_COMPONENT_DUPLICATE")
            names.add(name)
            kind = entry.get("kind", "setter")
            ensure(kind in {"setter", "setter-extension", "workflow"}, "E_COMPONENT_KIND")
            candidates = [root for root in roots if (root / entry["manifest"]["path"]).exists()]
            ensure(len(candidates) == 1, "E_COMPONENT_ROOT: " + name)
            root = candidates[0]
            records = {key: read_pinned(root, entry[key]) for key in ["manifest", "module", "verifier"]}
            records["supporting"] = {record["path"]: read_pinned(root, record)
                                     for record in entry.get("supportingFiles", [])}
            manifest = json.loads(records["manifest"][1])
            if kind != "workflow":
                ensure(manifest["module"]["sha256"] == entry["module"]["sha256"],
                       "E_MANIFEST_MODULE_DIGEST: " + name)
            # Every transitive reference helper is still the original pinned file.
            read_pinned(root, self.lock["sharedPrimitive"])
            pending.append((entry, root, records, manifest, kind))
        ensure(bool(pending), "E_COMPONENTS_EMPTY")
        for entry, root, records, manifest, kind in pending:
            guard = load_guard(*records["verifier"], entry["id"].replace("-", "_"))
            self.components[entry["id"]] = {"entry": entry, "root": root,
                                            "records": records, "manifest": manifest,
                                            "guard": guard, "kind": kind}
        common = next((c for c in self.components.values()
                       if c["entry"]["verifier"] == self.lock["sharedPrimitive"]), None)
        ensure(common is not None, "E_SHARED_COMPONENT")
        self.shared = common["guard"]
        self.wire_errors = tuple(set(c["guard"].WireError for c in self.components.values()))
        allowed_kinds = {"text", "boolean", "quantity", "attachment", "event-status", "priority"}
        callables = set()
        for component in self.components.values():
            if component["kind"] != "setter":
                continue
            entry, manifest = component["entry"], component["manifest"]
            ensure(entry["valueKind"] in allowed_kinds, "E_VALUE_ADAPTER")
            for profile in manifest_profiles(manifest, entry["manifestShape"]):
                fixed = profile["fixedParameters"]
                ensure(set(fixed) in [{"WFContentItemPropertyName", "Mode"},
                                      {"WFContentItemPropertyName", "Mode", "ValueLabel"}],
                       "E_MANIFEST_FIXED_KEYS")
                ensure(all(type(profile[k]) is str and profile[k]
                           for k in ["callable", "identifier", "valueKey"])
                       and type(fixed["WFContentItemPropertyName"]) is str
                       and fixed["Mode"] == "Set", "E_MANIFEST_PROFILE")
                key = (profile["identifier"], fixed["WFContentItemPropertyName"])
                ensure(key not in self.profiles, "E_PROFILE_DUPLICATE")
                ensure(profile["callable"] not in callables, "E_CALLABLE_DUPLICATE")
                callables.add(profile["callable"])
                self.profiles[key] = {**profile, "component": entry["id"],
                                      "valueKind": entry["valueKind"]}
                self.identifiers.add(profile["identifier"])
        # A qualified value extension adds a callable and a validator to one
        # existing wire dispatch. Both original modules remain in the package.
        # The original value contract is attempted first and stays accepted.
        for component in self.components.values():
            if component["kind"] != "setter-extension":
                continue
            entry = component["entry"]
            ensure(entry["valueKind"] == "quantity", "E_VALUE_EXTENSION_KIND")
            for extra in manifest_profiles(component["manifest"], entry["manifestShape"]):
                fixed = extra["fixedParameters"]
                key = (extra["identifier"], fixed["WFContentItemPropertyName"])
                profile = self.profiles.get(key)
                ensure(profile is not None and profile["component"] == entry["extendsComponent"]
                       and profile["valueKind"] == entry["valueKind"]
                       and profile["valueKey"] == extra["valueKey"]
                       and profile["fixedParameters"] == fixed, "E_VALUE_EXTENSION_DISPATCH")
                ensure(extra["callable"] not in callables, "E_CALLABLE_DUPLICATE")
                callables.add(extra["callable"])
                profile.setdefault("callableAliases", [profile["callable"]]).append(extra["callable"])
                profile.setdefault("valueComponents", [profile["component"]]).append(entry["id"])
        self.setter_callable_count = len(callables)
        for component in self.components.values():
            if component["kind"] != "workflow":
                continue
            entry, guard = component["entry"], component["guard"]
            source = entry["identifierSource"]
            ensure(source in {"PROFILES", "IDENTIFIER"}, "E_WORKFLOW_IDENTIFIER_SOURCE")
            values = getattr(guard, source)
            identifiers = set(values) if source == "PROFILES" else {values}
            ensure(bool(identifiers) and all(type(value) is str and value for value in identifiers),
                   "E_WORKFLOW_IDENTIFIERS")
            ensure(not identifiers & (self.identifiers | self.workflow_identifiers),
                   "E_WORKFLOW_IDENTIFIER_COLLISION")
            function = entry["verificationFunction"]
            ensure(function in {"verify", "verify_workflow"}
                   and callable(getattr(guard, function, None)), "E_WORKFLOW_VERIFIER")
            namespace = None
            if entry.get("rejectUnknownNativeNamespace", False):
                namespaces = {value.rpartition(".")[0] + "." for value in identifiers}
                ensure(len(namespaces) == 1, "E_WORKFLOW_NAMESPACE")
                namespace = next(iter(namespaces))
                ensure(namespace.startswith("com.apple."), "E_WORKFLOW_NAMESPACE")
            if entry.get("allowParameterlessUnrelated", False):
                ensure(namespace in {"com.apple.mail.", "com.apple.Maps."}
                       and function == "verify", "E_COMPOSITION_PARAMETERLESS_SCOPE")
            self.workflow_components[entry["id"]] = {**component, "identifiers": identifiers,
                                                      "namespace": namespace}
            self.workflow_identifiers.update(identifiers)

    def check_value(self, profile, value, index, actions, producers):
        guard = self.components[profile["component"]]["guard"]
        kind = profile["valueKind"]
        try:
            if kind == "text":
                self.shared.title_value(value, index, producers)
            elif kind == "boolean":
                guard.boolean_value(value, index, producers)
            elif kind == "quantity":
                last_error = None
                for component in profile.get("valueComponents", [profile["component"]]):
                    try:
                        return self.components[component]["guard"].quantity_value(value, index, producers)
                    except self.wire_errors as error:
                        last_error = error
                raise last_error
            elif kind == "attachment":
                self.shared.input_attachment(value, index, producers)
            elif kind == "event-status":
                return guard.status_attachment(value, index, actions, producers)
            elif kind == "priority":
                self.shared.require(type(value) is str and value in guard.PRIORITIES,
                                    "E_PRIORITY_VALUE", index)
        except self.wire_errors as error:
            raise self.shared.WireError(str(error)) from error

    def check_workflow_components(self, workflow):
        # Invoke the original full-document guard only when its family occurs.
        # No action, parameter, UUID or original index is copied or rewritten.
        actions = workflow["WFWorkflowActions"]
        present = {action["WFWorkflowActionIdentifier"] for action in actions}
        results = {}
        for name, component in self.workflow_components.items():
            identifiers, namespace = component["identifiers"], component["namespace"]
            if not (present & identifiers or namespace and any(value.startswith(namespace) for value in present)):
                continue
            entry = component["entry"]
            options = ({"allow_parameterless_unrelated": True}
                       if entry.get("allowParameterlessUnrelated", False) else {})
            try:
                result = getattr(component["guard"], entry["verificationFunction"])(workflow, **options)
            except self.wire_errors as error:
                raise self.shared.WireError(str(error)) from error
            results[name] = {"checkedActionIndices": [
                index for index, action in enumerate(actions)
                if action["WFWorkflowActionIdentifier"] in identifiers],
                "originalGuardResult": result}
        return results

    def catalogue(self):
        return [{"callable": profile["callable"], "identifier": key[0], "property": key[1],
                 "valueKey": profile["valueKey"], "fixedParameters": profile["fixedParameters"],
                 "component": profile["component"], "valueKind": profile["valueKind"],
                 **({key: profile[key] for key in ("callableAliases", "valueComponents") if key in profile})}
                for key, profile in sorted(self.profiles.items())]

    def workflow_catalogue(self):
        return [{"component": name, "identifiers": sorted(component["identifiers"]),
                 "module": component["entry"]["module"]["path"],
                 "sourceCommit": component["entry"]["sourceCommit"],
                 "verificationFunction": component["entry"]["verificationFunction"],
                 "allowParameterlessUnrelated": component["entry"].get("allowParameterlessUnrelated", False)}
                for name, component in sorted(self.workflow_components.items())]
