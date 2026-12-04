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
        # A generated package puts all original component folders together.
        default = HERE / "components" if (HERE / "components").is_dir() else HERE.parent
        roots = [Path(root).absolute() for root in (roots or [default])]
        self.components, self.profiles, self.identifiers = {}, {}, set()
        names = set()
        pending = []
        for entry in self.lock["components"]:
            name = entry["id"]
            ensure(name not in names, "E_COMPONENT_DUPLICATE")
            names.add(name)
            candidates = [root for root in roots if (root / entry["manifest"]["path"]).exists()]
            ensure(len(candidates) == 1, "E_COMPONENT_ROOT: " + name)
            root = candidates[0]
            records = {key: read_pinned(root, entry[key]) for key in ["manifest", "module", "verifier"]}
            manifest = json.loads(records["manifest"][1])
            ensure(manifest["module"]["sha256"] == entry["module"]["sha256"],
                   "E_MANIFEST_MODULE_DIGEST: " + name)
            # Other guards import this original common file through a sibling
            # path. Check that transitive dependency at every selected root too.
            read_pinned(root, self.lock["sharedPrimitive"])
            pending.append((entry, root, records, manifest))
        ensure(bool(pending), "E_COMPONENTS_EMPTY")
        for entry, root, records, manifest in pending:
            guard = load_guard(*records["verifier"], entry["id"].replace("-", "_"))
            self.components[entry["id"]] = {"entry": entry, "root": root,
                                            "records": records, "manifest": manifest,
                                            "guard": guard}
        common = next((c for c in self.components.values()
                       if c["entry"]["verifier"] == self.lock["sharedPrimitive"]), None)
        ensure(common is not None, "E_SHARED_COMPONENT")
        self.shared = common["guard"]
        self.wire_errors = tuple(set(c["guard"].WireError for c in self.components.values()))
        allowed_kinds = {"text", "boolean", "quantity", "attachment", "event-status", "priority"}
        for component in self.components.values():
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
                ensure(profile["callable"] not in {p["callable"] for p in self.profiles.values()},
                       "E_CALLABLE_DUPLICATE")
                self.profiles[key] = {**profile, "component": entry["id"],
                                      "valueKind": entry["valueKind"]}
                self.identifiers.add(profile["identifier"])

    def check_value(self, profile, value, index, actions, producers):
        guard = self.components[profile["component"]]["guard"]
        kind = profile["valueKind"]
        try:
            if kind == "text":
                self.shared.title_value(value, index, producers)
            elif kind == "boolean":
                guard.boolean_value(value, index, producers)
            elif kind == "quantity":
                return guard.quantity_value(value, index, producers)
            elif kind == "attachment":
                self.shared.input_attachment(value, index, producers)
            elif kind == "event-status":
                return guard.status_attachment(value, index, actions, producers)
            elif kind == "priority":
                self.shared.require(type(value) is str and value in guard.PRIORITIES,
                                    "E_PRIORITY_VALUE", index)
        except self.wire_errors as error:
            # Each frozen verifier imports its own WireError class. Expose one
            # public exception type without losing the original index or code.
            raise self.shared.WireError(str(error)) from error

    def catalogue(self):
        return [{"callable": profile["callable"], "identifier": key[0], "property": key[1],
                 "valueKey": profile["valueKey"], "fixedParameters": profile["fixedParameters"],
                 "component": profile["component"], "valueKind": profile["valueKind"]}
                for key, profile in sorted(self.profiles.items())]
