#!/usr/bin/env python3
"""Assemble an opt-in package from frozen original modules and component manifests.

This does not regenerate action definitions, install services, sign shortcuts or
change the Pure compiler. Interrupted directory writes keep an incomplete marker and cannot
pass package verification. Successful builds are reproducible byte for byte.
"""
from __future__ import annotations

import argparse
import gzip
import hashlib
import io
import json
from pathlib import Path
import re
import sys
import tarfile

sys.dont_write_bytecode = True
from registry import HERE, Registry, RegistryError, ensure, read_pinned

RUNTIME = ("registry.py", "verify_workflow.py", "assemble_pack.py",
           "components.lock.json", "base-pack.lock.json")


def encoded(value):
    return (json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n").encode()


def identity(data):
    return {"bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()}


def declarations(data):
    # The same declaration boundary/name extraction used by the frozen Pack
    # generator; deliberately not a parser or a replacement compiler.
    source = data.decode("utf-8")
    starts = list(re.finditer(r"(?m)^(action|enum)\b", source))
    result = []
    for index, match in enumerate(starts):
        block = source[match.start():starts[index + 1].start() if index + 1 < len(starts) else len(source)]
        pattern = r"^enum\s+(\w+)" if match[1] == "enum" else r"^action\b.*?\b(\w+)\s*\("
        name = re.search(pattern, block, re.S)
        ensure(name is not None, "E_DECLARATION_NAME")
        result.append((match[1], name[1]))
    return result


def package_files(root):
    ensure(root.is_dir() and not root.is_symlink(), "E_PACKAGE_ROOT")
    result = {}
    for path in sorted(root.rglob("*")):
        ensure(not path.is_symlink(), "E_PACKAGE_SYMLINK")
        if path.is_file():
            result[path.relative_to(root).as_posix()] = path.read_bytes()
        else:
            ensure(path.is_dir(), "E_PACKAGE_SPECIAL_FILE")
    return result


def verify_package_snapshot(snapshot):
    files = dict(snapshot)
    ensure(".incomplete" not in files, "E_PACKAGE_INCOMPLETE")
    manifest_data = files.pop("package.json", None)
    sums = files.pop("checksums.sha256", None)
    ensure(manifest_data is not None and sums is not None, "E_PACKAGE_METADATA")
    manifest = json.loads(manifest_data)
    ensure(manifest.get("schemaVersion") == 1, "E_PACKAGE_VERSION")
    ensure({name: identity(data) for name, data in files.items()} == manifest["files"],
           "E_PACKAGE_CONTENTS")
    covered = {**files, "package.json": manifest_data}
    expected = "".join(hashlib.sha256(covered[name]).hexdigest() + "  " + name + "\n"
                       for name in sorted(covered)).encode()
    ensure(sums == expected, "E_PACKAGE_CHECKSUMS")
    return {"status": "VERIFIED_ASSEMBLED_PACKAGE_BYTES", "fileCount": len(covered) + 1,
            "counts": manifest["counts"], "manifestSHA256": identity(manifest_data)["sha256"],
            "nativeRuntimeCredit": False, "installed": False}


def verify_package(root):
    return verify_package_snapshot(package_files(Path(root)))


def check_archive_destination(root, output):
    root, output = Path(root).resolve(), Path(output).resolve()
    ensure(output != root and root not in output.parents, "E_ARCHIVE_INSIDE_PACKAGE")


def archive_package(root, output):
    check_archive_destination(root, output)
    files = package_files(Path(root))
    # Validate the very bytes that will be archived; no second directory read.
    verify_package_snapshot(files)
    # No host paths, wall-clock timestamps, user names or random UUIDs enter the
    # archive. Its member order, gzip timestamp and tar metadata are fixed.
    with Path(output).open("xb") as raw:
        with gzip.GzipFile(filename="", fileobj=raw, mode="wb", mtime=0) as compressed:
            with tarfile.open(fileobj=compressed, mode="w", format=tarfile.USTAR_FORMAT) as archive:
                for name, data in sorted(files.items()):
                    member = tarfile.TarInfo("cherri-apple-actions-pack/" + name)
                    member.size, member.mode, member.mtime = len(data), 0o644, 0
                    member.uid = member.gid = 0
                    member.uname = member.gname = ""
                    archive.addfile(member, io.BytesIO(data))
    return identity(Path(output).read_bytes())


def assemble(base_pack, destination, roots=None, archive=None):
    base_pack, destination = Path(base_pack).absolute(), Path(destination).absolute()
    ensure(not destination.exists() and not destination.is_symlink(), "E_DESTINATION_EXISTS")
    if archive is not None:
        check_archive_destination(destination, archive)
    lock = json.loads((HERE / "base-pack.lock.json").read_text())
    original = {record["path"]: read_pinned(base_pack, record)[1] for record in lock["files"]}
    manifest = json.loads(original["manifest.json"])
    registry = Registry(roots)
    modules = {name.removeprefix("modules/"): data for name, data in original.items()
               if name.startswith("modules/") and name.endswith(".cherri")}
    ensure(set(modules) == set(manifest["module_sha256"]), "E_BASE_MODULE_INVENTORY")
    ensure(all(identity(data)["sha256"] == manifest["module_sha256"][name]
               for name, data in modules.items()), "E_BASE_MODULE_DIGEST")
    base_count = len(modules)
    declarations_seen = {}
    for name, data in sorted(modules.items()):
        for key in declarations(data):
            ensure(key not in declarations_seen, "E_BASE_DECLARATION_COLLISION: " + key[1])
            declarations_seen[key] = name
    files = {"upstream/manifest.json": original["manifest.json"]}
    for component in registry.components.values():
        entry = component["entry"]
        name = Path(entry["module"]["path"]).name
        ensure(name not in modules, "E_MODULE_FILENAME_COLLISION: " + name)
        data = component["records"]["module"][1]
        for key in declarations(data):
            ensure(key not in declarations_seen, "E_DECLARATION_COLLISION: " + key[1])
            declarations_seen[key] = name
        modules[name] = data
        for kind in ["manifest", "module", "verifier"]:
            relative = "components/" + entry[kind]["path"]
            ensure(relative not in files, "E_COMPONENT_FILENAME_COLLISION")
            files[relative] = component["records"][kind][1]
        for relative, (_, data) in component["records"].get("supporting", {}).items():
            relative = "components/" + relative
            ensure(relative not in files, "E_COMPONENT_FILENAME_COLLISION")
            files[relative] = data
    wrapper = original["bin/cherri-with-actions.sh"].decode("utf-8")
    categories = re.findall(r"^  for category in ([a-z0-9 ]+); do$", wrapper, re.M)
    ensure(len(categories) == 1, "E_ORIGINAL_CATEGORY_LIST")
    defaults = categories[0].split()
    ensure(len(defaults) == len(set(defaults)), "E_ORIGINAL_CATEGORY_DUPLICATE")
    lines = ["// Generated from frozen original modules; the Pure compiler is unchanged."]
    lines += ["#include 'actions/" + name + "'" for name in defaults]
    lines += ["#include 'modules/" + name + "'" for name in sorted(modules)]
    files["apple-actions-pack-index.cherri"] = ("\n".join(lines) + "\n").encode()
    files.update({"modules/" + name: data for name, data in modules.items()})
    files.update({name: (HERE / name).read_bytes() for name in RUNTIME})
    files["README.md"] = ("# Generated opt-in Apple Actions Pack\n\n"
        "This package contains the original Pack modules and separately qualified action components.\n"
        "It does not install or replace the existing compiler or service.\n\n"
        "Place an entry source beside `apple-actions-pack-index.cherri` in a separate working copy of this package,\n"
        "include that index, then compile using the original Pure compiler. Pure resolves nested includes relative\n"
        "to the entry source directory; an entry outside the package cannot simply include its nested index.\n"
        "Keep the assembled package immutable and compile only in the working copy.\n"
        "Do not also include the same original action categories: the index already loads them.\n"
        "Before signing or running the output, run `python3 -B verify_workflow.py path/to/output_unsigned.shortcut`.\n"
        "A failing guard must block promotion of the unsigned output. It never repairs or rewrites the artifact.\n"
        "Use `python3 -B assemble_pack.py verify .` to check the complete package inventory.\n\n"
        "The composed guard covers the declared setter and extension wire profiles with their references.\n"
        "Checked setter and extension indices are reported explicitly; other action semantics, dynamic runtime values,\n"
        "physical devices, signing and native execution remain unverified by this gate.\n"
        "The historical service wrapper assumes 20 modules and is deliberately not an entry point in this package.\n").encode()
    package = {"schemaVersion": 1, "name": manifest["name"],
               "status": "ASSEMBLED_SOURCE_AND_BOUNDED_GUARD_ONLY",
               "base": {"repository": lock["sourceRepository"], "commit": lock["sourceCommit"],
                        "version": manifest["version"], "pureSourceCommit": manifest["pure_source_sha"]},
               "componentLockSHA256": identity(registry.lock_bytes)["sha256"],
               "counts": {"baseModules": base_count, "supplementaryModules": len(registry.components),
                          "modules": len(modules), "setterProfiles": len(registry.profiles),
                          "setterCallables": registry.setter_callable_count,
                          "workflowComponents": len(registry.workflow_components),
                          "workflowActionProfiles": len(registry.workflow_identifiers)},
               "profiles": registry.catalogue(), "workflowProfiles": registry.workflow_catalogue(),
               "nativeRuntimeCredit": False, "installed": False,
               "files": {name: identity(data) for name, data in sorted(files.items())}}
    files["package.json"] = encoded(package)
    files["checksums.sha256"] = "".join(identity(data)["sha256"] + "  " + name + "\n"
                                        for name, data in sorted(files.items())).encode()
    # Create exclusively only after all source/collision checks have succeeded.
    destination.mkdir(mode=0o700)
    incomplete = destination / ".incomplete"
    incomplete.write_text("Assembly has not completed. Do not use this directory.\n")
    for name, data in sorted(files.items()):
        path = destination / name
        path.parent.mkdir(parents=True, exist_ok=True)
        with path.open("xb") as stream:
            stream.write(data)
    incomplete.unlink()
    result = verify_package(destination)
    if archive is not None:
        result["archive"] = archive_package(destination, archive)
    return result


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    build = sub.add_parser("assemble")
    build.add_argument("--base-pack", type=Path, required=True)
    build.add_argument("--output", type=Path, required=True)
    build.add_argument("--components-root", type=Path, action="append")
    build.add_argument("--archive", type=Path)
    check = sub.add_parser("verify")
    check.add_argument("package", type=Path)
    args = parser.parse_args(argv)
    try:
        result = (assemble(args.base_pack, args.output, args.components_root, args.archive)
                  if args.command == "assemble" else verify_package(args.package))
    except (OSError, ValueError, RuntimeError) as error:
        print(json.dumps({"ok": False, "error": str(error), "nativeRuntimeCredit": False}), file=sys.stderr)
        return 1
    print(json.dumps({"ok": True, **result}, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
