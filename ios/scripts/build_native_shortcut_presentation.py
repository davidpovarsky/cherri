#!/usr/bin/env python3
"""Prepare pinned build dependencies, then regenerate and verify native resources.

``prepare`` is the only network-capable phase. Xcode's ``verify`` phase requires
its completed private dependency directory and never installs or fetches inputs.
All exporters and their shared inputs are pinned. The 112 icon and presentation outputs and
one variable metadata output share a single exact comparison; verification
never overwrites the working tree.
"""
import argparse
import base64
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import shutil
import stat
import sys
import tempfile
import time
import zipfile

HELPER_SHA = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
PROFILE = {"prepareSeconds": 360, "verifySeconds": 120,
           "commandSeconds": 90, "generationSeconds": 45,
           "cleanupSeconds": 8, "finalReserveSeconds": 20,
           "streamBytes": 4 * 1024 * 1024, "fileBytes": 32 * 1024 * 1024,
           "cacheBytes": 512 * 1024 * 1024, "runBytes": 256 * 1024 * 1024,
           "treeEntries": 16384, "minimumFreeBytes": 1024 * 1024 * 1024}


def identity(path):
    s = path.lstat()
    return (s.st_dev, s.st_ino, s.st_mode, s.st_uid, s.st_gid,
            s.st_nlink, s.st_size, s.st_mtime_ns, s.st_ctime_ns)


def read_regular(path, limit=PROFILE["fileBytes"]):
    before = identity(path)
    if not stat.S_ISREG(before[2]) or before[6] > limit or path.is_symlink():
        raise ValueError("REGULAR_BOUNDED_INPUT_REQUIRED:" + str(path))
    with path.open("rb") as stream:
        data = stream.read(limit + 1)
    if len(data) > limit or identity(path) != before:
        raise ValueError("INPUT_CHANGED_OR_EXCEEDED_BOUND:" + str(path))
    return data, before


def digest(data):
    return hashlib.sha256(data).hexdigest()


def json_bytes(value):
    return (json.dumps(value, sort_keys=True, indent=2) + "\n").encode()


def write_original(path, value):
    data = value if isinstance(value, bytes) else json_bytes(value)
    with path.open("xb") as stream:
        stream.write(data)
    return {"path": str(path), "bytes": len(data), "sha256": digest(data)}


def checked_file(path, expected):
    data, before = read_regular(path)
    if len(data) != expected["bytes"] or digest(data) != expected["sha256"]:
        raise ValueError("PINNED_FILE_MISMATCH:" + str(path))
    return data, before


def tree_files(root, omit_git=False):
    rows = {}
    for directory, dirs, files in os.walk(root, followlinks=False):
        dirs[:] = sorted(d for d in dirs if not (omit_git and d == ".git"))
        for name in dirs:
            if Path(directory, name).is_symlink():
                raise ValueError("SYMLINK_DIRECTORY")
        for name in sorted(files):
            if omit_git and name == ".git":
                continue
            p = Path(directory, name)
            data, before = read_regular(p)
            relative = p.relative_to(root).as_posix()
            rows[relative] = {"bytes": len(data), "sha256": digest(data),
                              "gitBlob": hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest(),
                              "mode": "100755" if before[2] & 0o111 else "100644",
                              "identity": before}
            if len(rows) > 4096:
                raise ValueError("FILE_COUNT_BOUND")
    return rows


def require_shared_source(root, lock):
    actual = tree_files(root, omit_git=True)
    expected = lock["sharedPresentation"]["files"]
    if set(actual) != set(expected):
        raise ValueError("SHARED_SOURCE_MEMBERSHIP_CHANGED")
    for path, value in expected.items():
        if any(actual[path][key] != value[key] for key in ("bytes", "gitBlob", "mode")):
            raise ValueError("SHARED_SOURCE_CHANGED:" + path)
    return actual


def compare_outputs(generated, checked_in, expected):
    actual = tree_files(generated)
    if set(actual) != set(expected):
        raise ValueError("GENERATED_OUTPUT_MEMBERSHIP_CHANGED")
    snapshots = []
    for name, pin in expected.items():
        produced, produced_identity = checked_file(generated / name, pin)
        current, current_identity = checked_file(checked_in / name, pin)
        if produced != current:
            raise ValueError("GENERATED_OUTPUT_DIFFERS:" + name)
        snapshots.extend([(generated / name, produced_identity),
                          (checked_in / name, current_identity)])
    return snapshots


def verify_wheel_install(cache, lock):
    package = lock["fontTools"]
    wheel = cache / "wheels" / package["filename"]
    data, wheel_identity = read_regular(wheel)
    if digest(data) != package["sha256"]:
        raise ValueError("FONTTOOLS_WHEEL_HASH")
    site = cache / "site-packages"
    snapshots = [(wheel, wheel_identity)]
    with zipfile.ZipFile(wheel) as archive:
        for item in archive.infolist():
            name = item.filename
            if item.is_dir():
                continue
            if name.startswith("/") or ".." in Path(name).parts or item.file_size > PROFILE["fileBytes"]:
                raise ValueError("WHEEL_MEMBER_PATH_OR_SIZE")
            if name.endswith(".dist-info/RECORD"):
                continue  # pip records its own installation paths here.
            parts = Path(name).parts
            if parts and parts[0].endswith(".data"):
                # pip --target spreads wheel .data/data payloads beneath the
                # private target. Validate their real installed bytes there;
                # do not require the uninstalled archive layout to remain.
                if len(parts) < 3 or parts[1] != "data":
                    raise ValueError("FONTTOOLS_WHEEL_DATA_SCHEME")
                installed_path = site.joinpath(*parts[2:])
            else:
                installed_path = site / name
            installed, before = read_regular(installed_path)
            if installed != archive.read(item):
                raise ValueError("FONTTOOLS_INSTALLED_FILE_CHANGED:" + name)
            snapshots.append((installed_path, before))
        expected_modules = {i.filename for i in archive.infolist()
                            if i.filename.startswith("fontTools/") and not i.is_dir()}
    actual_modules = {p.relative_to(site).as_posix() for p in (site / "fontTools").rglob("*") if p.is_file()}
    if actual_modules != expected_modules:
        raise ValueError("FONTTOOLS_MODULE_MEMBERSHIP_CHANGED")
    return snapshots


def require_unchanged(snapshots):
    for path, before in snapshots:
        if identity(path) != before:
            raise ValueError("SOURCE_OR_DEPENDENCY_CHANGED:" + str(path))


def storage_bounds(cache, output, *, cache_is_mutating=False):
    totals = {}
    for root, limit in ((cache, PROFILE["cacheBytes"]), (output, PROFILE["runBytes"])):
        count, size = 0, 0
        if root.exists():
            if root.is_symlink() or not root.is_dir():
                raise ValueError("PRIVATE_STORAGE_ROOT")
            for directory, dirs, files in os.walk(root, followlinks=False):
                for name in dirs + files:
                    path = Path(directory, name)
                    try:
                        entry = path.lstat()
                    except FileNotFoundError:
                        # Package managers remove temporary extraction entries
                        # while the owned child is active. Only this live cache
                        # observation tolerates an entry that has disappeared.
                        # Output logs and all pre/post-command scans stay strict.
                        if cache_is_mutating and root == cache:
                            continue
                        raise
                    count += 1
                    if count > PROFILE["treeEntries"]:
                        raise ValueError("STORAGE_ENTRY_BOUND")
                    if stat.S_ISLNK(entry.st_mode):
                        if not path.resolve(strict=True).is_relative_to(root.resolve()):
                            raise ValueError("DEPENDENCY_SYMLINK_ESCAPE")
                    elif stat.S_ISREG(entry.st_mode):
                        size += entry.st_size
                        if entry.st_size > PROFILE["fileBytes"] or size > limit:
                            raise ValueError("STORAGE_BYTE_BOUND")
                    elif not stat.S_ISDIR(entry.st_mode):
                        raise ValueError("PRIVATE_STORAGE_ENTRY_TYPE")
        totals[str(root)] = {"entries": count, "bytes": size, "maximumBytes": limit}
    free = shutil.disk_usage(output.parent).free
    if free < PROFILE["minimumFreeBytes"]:
        raise ValueError("PRIVATE_STORAGE_FREE_SPACE")
    return {"trees": totals, "freeBytes": free,
            "minimumFreeBytes": PROFILE["minimumFreeBytes"]}


def run_command(helper, argv, *, cwd, output, cache, name, budget, seconds=None):
    temporary = cache / "tool-temp"
    temporary.mkdir(exist_ok=True)
    npm_cache = cache / "npm-cache"
    npm_cache.mkdir(exist_ok=True)
    env = dict(os.environ)
    env.update(PYTHONDONTWRITEBYTECODE="1", PYTHONNOUSERSITE="1",
               GIT_TERMINAL_PROMPT="0", GIT_CONFIG_NOSYSTEM="1", GIT_CONFIG_GLOBAL=os.devnull,
               PIP_DISABLE_PIP_VERSION_CHECK="1", TMPDIR=str(temporary),
               TEMP=str(temporary), TMP=str(temporary), npm_config_cache=str(npm_cache),
               npm_config_userconfig=os.devnull)
    env.pop("PYTHONPATH", None)
    env.pop("PYTHONHOME", None)
    env.pop("NODE_OPTIONS", None)
    def monitor(cache_is_mutating=False):
        storage_bounds(cache, output, cache_is_mutating=cache_is_mutating)
        for suffix in ("stdout.original", "stderr.original"):
            path = output / (name + "." + suffix)
            if path.exists() and path.stat().st_size > PROFILE["streamBytes"]:
                raise ValueError("CHILD_STREAM_BOUND")
    monitor()
    row = helper.run_owned([str(a) for a in argv], cwd=cwd, env=env, output=output,
                           name=name, budget=budget, seconds=seconds or PROFILE["commandSeconds"],
                           monitor=lambda: monitor(cache_is_mutating=True))
    helper.require_success(row)
    monitor()
    for key in ("stdout", "stderr"):
        if not row[key]["complete"] or row[key]["bytes"] > PROFILE["streamBytes"]:
            raise ValueError("CHILD_STREAM_INCOMPLETE")
    return row


def dependency_paths(cache, ready):
    source = Path(ready["sharedSource"])
    site = cache / "site-packages"
    if not site.is_dir() or not source.is_dir():
        raise ValueError("PREPARED_DEPENDENCY_MISSING")
    for path in cache.rglob("*"):
        if path.is_symlink() and not path.resolve(strict=True).is_relative_to(cache.resolve()):
            raise ValueError("DEPENDENCY_SYMLINK_ESCAPE")
    return source, site


def validate_ready(cache, lock, lock_hash):
    ready = json.loads(read_regular(cache / "ready.original.json")[0])
    if (ready["schema"] != "cherri-native-presentation-dependencies/1"
            or ready["lockSHA256"] != lock_hash
            or ready["pythonVersion"] != list(sys.version_info[:3])):
        raise ValueError("PREPARED_DEPENDENCY_IDENTITY")
    source, site = dependency_paths(cache, ready)
    source_rows = require_shared_source(source, lock)
    snapshots = [(source / name, tuple(row["identity"])) for name, row in source_rows.items()]
    snapshots += verify_wheel_install(cache, lock)
    font = cache / lock["framework7Icons"]["filename"]
    font_bytes, before = read_regular(font)
    if base64.b64encode(hashlib.sha512(font_bytes).digest()).decode() != lock["framework7Icons"]["sha512Base64"]:
        raise ValueError("FRAMEWORK7_PACKAGE_INTEGRITY")
    snapshots.append((font, before))
    return ready, source, site, font, snapshots


def prepare(helper, repo, cache, lock, lock_hash, output, budget, shared_source):
    if (cache / "ready.original.json").exists():
        validate_ready(cache, lock, lock_hash)
        return {"reused": True, "cache": str(cache)}
    cache.mkdir(parents=True, exist_ok=False)
    wheels = cache / "wheels"
    wheels.mkdir()
    requirement = repo / "ios/scripts/native-presentation-requirements.txt"
    run_command(helper, [sys.executable, "-I", "-B", "-m", "pip", "download", "--isolated",
                         "--disable-pip-version-check", "--no-cache-dir", "--no-deps",
                         "--only-binary=:all:", "--platform", "any", "--require-hashes",
                         "--retries", "0", "--timeout", "20", "--index-url", "https://pypi.org/simple",
                         "--dest", wheels, "-r", requirement],
                cwd=repo, output=output, cache=cache, name="fonttools-wheel", budget=budget)
    if {p.name for p in wheels.iterdir()} != {lock["fontTools"]["filename"]}:
        raise ValueError("EXACT_PURE_PYTHON_WHEEL_REQUIRED")
    wheel_bytes, _ = read_regular(wheels / lock["fontTools"]["filename"])
    if digest(wheel_bytes) != lock["fontTools"]["sha256"]:
        raise ValueError("FONTTOOLS_WHEEL_HASH")
    run_command(helper, [sys.executable, "-I", "-B", "-m", "pip", "install", "--isolated",
                         "--disable-pip-version-check", "--no-index", "--no-deps", "--no-compile",
                         "--target", cache / "site-packages", "--require-hashes",
                         "--find-links", wheels, "-r", requirement],
                cwd=repo, output=output, cache=cache, name="fonttools-install", budget=budget)
    if shared_source is None:
        source = cache / "shared-source"
        run_command(helper, ["git", "init", source], cwd=repo, output=output, cache=cache,
                    name="shared-init", budget=budget)
        run_command(helper, ["git", "-C", source, "-c", "core.hooksPath=/dev/null", "fetch", "--depth=1",
                             lock["sharedPresentation"]["repository"], lock["sharedPresentation"]["commit"]],
                    cwd=repo, output=output, cache=cache, name="shared-fetch", budget=budget)
        run_command(helper, ["git", "-C", source, "-c", "core.hooksPath=/dev/null", "-c", "core.autocrlf=false",
                             "checkout", "--detach", lock["sharedPresentation"]["commit"]],
                    cwd=repo, output=output, cache=cache, name="shared-checkout", budget=budget)
    else:
        source = Path(shared_source).resolve(strict=True)
    require_shared_source(source, lock)
    run_command(helper, ["npm", "pack", lock["framework7Icons"]["url"], "--ignore-scripts", "--json",
                         "--pack-destination", cache], cwd=repo, output=output, cache=cache, name="font-package", budget=budget)
    ready = {"schema": "cherri-native-presentation-dependencies/1", "lockSHA256": lock_hash,
             "pythonVersion": list(sys.version_info[:3]), "sharedSource": str(source),
             "sharedCommit": lock["sharedPresentation"]["commit"], "newFontToolsEnvironment": True,
             "fontToolsVersion": lock["fontTools"]["version"], "originalToolVersionRecovered": False}
    write_original(cache / "ready.original.json", ready)
    try:
        validate_ready(cache, lock, lock_hash)
        budget.check()
    except BaseException:
        (cache / "ready.original.json").rename(cache / "preparation-refused.original.json")
        raise
    return {"reused": False, "cache": str(cache), "ready": ready}


def variable_inputs(repo, source, lock):
    # The existing dependency manifest and ready/cache identity stay exact.
    # This additive manifest enrolls one output in the same offline closure.
    path = repo / "ios/scripts/native_variable_presentation_inputs.json"
    body, before = read_regular(path)
    value = json.loads(body)
    if (set(value) != {"schema", "sharedCommit", "sourceFiles", "nativeExporter", "outputs"}
            or value["schema"] != "cherri-native-variable-presentation-build-inputs/1"
            or value["sharedCommit"] != lock["sharedPresentation"]["commit"]
            or set(value["sourceFiles"]) != {"src/value.ts", "src/render.ts"}
            or set(value["outputs"]) != {"ShortcutPresentation/variable-presentation.json"}):
        raise ValueError("VARIABLE_PRESENTATION_INPUT_SCHEMA_OR_SOURCE")
    if set(value["outputs"]) & set(lock["outputs"]):
        raise ValueError("VARIABLE_PRESENTATION_OUTPUT_COLLISION")
    snapshots = [(path, before)]
    for name, pin in value["sourceFiles"].items():
        data, current = checked_file(source / name, pin)
        original = lock["sharedPresentation"]["files"][name]
        blob = hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()
        if len(data) != original["bytes"] or blob != original["gitBlob"]:
            raise ValueError("VARIABLE_INPUT_OUTSIDE_PINNED_SHARED_SOURCE")
        snapshots.append((source / name, current))
    exporter = repo / "ios/scripts/export_native_variable_presentation.py"
    _, current = checked_file(exporter, value["nativeExporter"])
    snapshots.append((exporter, current))
    return exporter, {**lock["outputs"], **value["outputs"]}, snapshots


def verify(helper, repo, cache, lock, lock_hash, output, budget):
    ready, source, site, font, dependency_snapshots = validate_ready(cache, lock, lock_hash)
    resources = repo / "ios/CherriApp/Resources"
    variable_exporter, expected_outputs, variable_snapshots = variable_inputs(repo, source, lock)
    snapshots = list(dependency_snapshots) + variable_snapshots
    exporter = repo / "ios/scripts/export_native_shortcut_presentation.py"
    _, before = checked_file(exporter, lock["nativeExporter"])
    snapshots.append((exporter, before))
    for name, pin in expected_outputs.items():
        _, before = checked_file(resources / name, pin)
        snapshots.append((resources / name, before))
    # The existing Node setup is reused. Both required APIs must really exist.
    run_command(helper, ["node", "--input-type=module", "-e",
                         "import {registerHooks,stripTypeScriptTypes} from 'node:module';"
                         "if(typeof registerHooks!=='function'||typeof stripTypeScriptTypes!=='function')process.exit(1);"
                         "console.log(JSON.stringify({node:process.version,registerHooks:true,stripTypeScriptTypes:true}));"],
                cwd=repo, output=output, cache=cache, name="node-prerequisite", budget=budget)
    presentation = output / "shared-presentation"
    run_command(helper, ["node", source / "scripts/export-presentation.mjs", presentation],
                cwd=source, output=output, cache=cache, name="shared-generation", budget=budget,
                seconds=PROFILE["generationSeconds"])
    for name in ("presentation.json", "presentation-receipt.json"):
        produced, before = checked_file(presentation / name, lock["outputs"]["ShortcutPresentation/" + name])
        snapshots.append((presentation / name, before))
    generated = output / "generated-resources"
    generated.mkdir()
    run_command(helper, [sys.executable, "-I", "-B", "-c",
                         "import runpy,sys;site=sys.argv.pop(1);script=sys.argv.pop(1);"
                         "sys.path.insert(0,site);sys.argv[0]=script;runpy.run_path(script,run_name='__main__')",
                         site, exporter, "--presentation", presentation,
                         "--icon-package", font, "--resources", generated],
                cwd=repo, output=output, cache=cache, name="native-generation", budget=budget,
                seconds=PROFILE["generationSeconds"])
    run_command(helper, [sys.executable, "-I", "-B", variable_exporter,
                         source / "src/value.ts", source / "src/render.ts",
                         generated / "ShortcutPresentation/variable-presentation.json"],
                cwd=repo, output=output, cache=cache, name="variable-generation", budget=budget,
                seconds=PROFILE["generationSeconds"])
    snapshots += compare_outputs(generated, resources, expected_outputs)
    require_unchanged(snapshots)
    budget.check()
    return {"cache": str(cache), "ready": ready, "generatedFiles": len(expected_outputs),
            "baseGeneratedFiles": len(lock["outputs"]), "variableGeneratedFiles": 1,
            "allGeneratedBytesEqualCheckedIn": True, "sourceAndDependencyMetadataUnchanged": True,
            "runtimeJSOrWebViewAdded": False, "newFontToolsEnvironment": True}


def main():
    started = time.monotonic()
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("phase", choices=("prepare", "verify"))
    parser.add_argument("--shared-source", type=Path,
                        help="Reuse an existing exact, read-only shared source tree during preparation.")
    args = parser.parse_args()
    if sys.version_info < (3, 11) or (args.phase == "verify" and args.shared_source is not None):
        raise ValueError("PYTHON_3_11_AND_FIXED_OFFLINE_VERIFY_REQUIRED")
    repo = Path(__file__).resolve().parents[2]
    lock_path = repo / "ios/scripts/native_presentation_inputs.json"
    lock_bytes, lock_identity = read_regular(lock_path)
    lock = json.loads(lock_bytes)
    if lock["schema"] != "cherri-native-presentation-build-inputs/1" or len(lock["outputs"]) != 112:
        raise ValueError("PINNED_BUILD_INPUT_SCHEMA")
    requirement = repo / "ios/scripts/native-presentation-requirements.txt"
    _, requirement_identity = checked_file(requirement, lock["requirements"])
    helper_path = repo / "tools/ci/distinct_functions/owned_source_process.py"
    helper_bytes, helper_identity = read_regular(helper_path)
    if digest(helper_bytes) != HELPER_SHA:
        raise ValueError("OWNED_PROCESS_HELPER_CHANGED")
    spec = importlib.util.spec_from_file_location("cherri_native_presentation_owner", helper_path)
    helper = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(helper)
    lock_hash = digest(lock_bytes)
    root = repo / "ios/.build/native-presentation"
    root.mkdir(parents=True, exist_ok=True)
    cache = root / (lock_hash + "-py%d.%d.%d" % sys.version_info[:3])
    output = Path(tempfile.mkdtemp(prefix=args.phase + "-", dir=root))
    guard = root / (cache.name + ".owner")
    write_original(guard, {"pid": os.getpid(), "phase": args.phase, "output": str(output)})
    guard_identity = identity(guard)
    guard_owned = True
    accepted = output / "result.original.json"
    budget = helper.WholeBudget(PROFILE[args.phase + "Seconds"],
                               cleanup_seconds=PROFILE["cleanupSeconds"],
                               final_reserve=PROFILE["finalReserveSeconds"])
    budget.started = started
    budget.deadline = started + PROFILE[args.phase + "Seconds"]
    try:
        with budget:
            storage_before = storage_bounds(cache, output)
            if args.phase == "prepare":
                result = prepare(helper, repo, cache, lock, lock_hash, output, budget, args.shared_source)
            else:
                result = verify(helper, repo, cache, lock, lock_hash, output, budget)
            require_unchanged([(lock_path, lock_identity), (requirement, requirement_identity),
                               (helper_path, helper_identity)])
            storage_after = storage_bounds(cache, output)
            budget.check()
            if identity(guard) != guard_identity:
                raise ValueError("DEPENDENCY_OWNER_CHANGED")
            with budget.defer():
                guard.unlink()
                guard_owned = False
            budget.check()
            write_original(output / "result.pending.original.json", {
                "schema": "cherri-native-presentation-build-result/1", "status": "PASS",
                "phase": args.phase, "lockSHA256": lock_hash, "result": result,
                "storageBefore": storage_before, "storageAfter": storage_after,
                "elapsedSeconds": time.monotonic() - budget.started,
                "requiresSuccessfulParentExit": True})
            budget.check()
            (output / "result.pending.original.json").rename(accepted)
            budget.check()
        # WholeBudget restores its handlers on exit; check retained cancellation
        # and the real monotonic deadline again before a successful return.
        budget.check()
        return 0
    except BaseException as error:
        if accepted.exists():
            accepted.rename(output / "result.refused.original.json")
        write_original(output / "failure.original.json", {
            "type": type(error).__name__, "message": str(error), "phase": args.phase,
            "cancelSignal": budget.cancel_signal, "deadlineExceeded": time.monotonic() >= budget.deadline})
        raise
    finally:
        if guard_owned and identity(guard) == guard_identity:
            guard.unlink()


if __name__ == "__main__":
    raise SystemExit(main())
