"""Generate the current registry and reference from one retained compiler catalog.

The original C2 source/process owner supplies bounded source, tool, cache and
process containment. This distinct generation role runs three fixed children.
Its original CLI receipt belongs to producer P; a later two-file publication
creates G. This owner neither adopts G nor claims raw/C1/C2/native acceptance.
"""
from pathlib import Path
import hashlib
import importlib.util
import json
import os
import re
import stat
import sys
import time

P = Path(__file__).resolve().parent
SHARED_SHA256 = "c7a02606429e6f7f898d575e69c8a63dc8ace946ff50473575097fb72720521c"
HELPER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
for name, digest in (("hosted_source.py", SHARED_SHA256), ("owned_source_process.py", HELPER_SHA256)):
    if hashlib.sha256((P/name).read_bytes()).hexdigest() != digest:
        raise SystemExit("CATALOG_GENERATION_OWNER_DEPENDENCY_CHANGED")
spec = importlib.util.spec_from_file_location("current_catalog_generation_hosted_source", P/"hosted_source.py")
fixed = importlib.util.module_from_spec(spec)
sys.modules[spec.name] = fixed
spec.loader.exec_module(fixed)
WORKTREE, HEAD, TREE, BRANCH = fixed.WORKTREE, fixed.SOURCE, fixed.TREE, fixed.SOURCE_BRANCH
OUTPUT = fixed.EVIDENCE/"execution"
GENERATED = ("internal/language/schema/generated_registry.go", "docs/language-v2/actions-reference.md")
RAW_PINS = {}
INPUT_PINS = {
    "tools/language-schema/main.go": "78367ace1ab0bf9ff339068d3cf4a5d8197b950cec1caf0dc13c3dfd1521b2ad",
    "tools/language-docs/main.go": "2ea2bdf736429a9fc3004b8ff69538610016b7ed45f0cbbdfca148faf98a97a1",
    "tools/p10r3/verify_consumer_compatibility.py": "a23fc971fb06b804f19d1f78a7b31de9bb8a0f649832221e30f7c92ff850f48f",
    "tools/p10r3/generate_catalog_and_pack_ledgers.py": "32fc782cfd90210fa4ea4ebaa23a04dd342cdff22664f7807e68bec555413285",
}
CATALOG_FILE = OUTPUT/"actions-json.original.json"
COMMANDS = (
    ("compiler-actions-json", [str(fixed.GO), "run", ".", "--actions-json"]),
    ("generate-current-registry", [str(fixed.GO), "run", "./tools/language-schema", "--catalog-file="+str(CATALOG_FILE)]),
    ("generate-current-reference", [str(fixed.GO), "run", "./tools/language-docs"]),
)

def validate_post_state(before, after):
    """Validate actual observed bytes; never substitute original output bytes."""
    fixed.require(tuple(before[k] for k in ("head", "tree", "branch", "status")) == (HEAD, TREE, BRANCH, ""), "C2_BEFORE_IDENTITY")
    fixed.require(tuple(after[k] for k in ("head", "tree", "branch")) == (HEAD, TREE, BRANCH), "C2_AFTER_IDENTITY")
    changes = after["status"].splitlines()
    fixed.require(len(changes) == len(set(changes)) and all(line in {" M "+p for p in GENERATED} for line in changes), "C2_UNDECLARED_OR_INDEX_CHANGE")
    old, current = before["trackedPhysicalInputs"], after["trackedPhysicalInputs"]
    fixed.require(set(old) == set(current), "C2_TRACKED_INVENTORY_CHANGED")
    fixed.require(set(GENERATED).issubset(old), "C2_MISSING_DECLARED_PRODUCT")
    for name, row in current.items():
        if name in GENERATED:
            fixed.require(row["mode"] == old[name]["mode"] == "100644" and 0 < row["bytes"] <= 8*1024*1024,
                          "C2_PRODUCT_TYPE_OR_BOUND")
        else:
            fixed.require(row == old[name], "C2_NONPRODUCT_SOURCE_CHANGED:"+name)
    for path, digest in RAW_PINS.items():
        fixed.require(old[path]["sha256"] == current[path]["sha256"] == digest, "C2_RAW_C0_CHANGED")
    return sorted(name for name in old if old[name] != current[name])

def snapshot_after(owner, before):
    """Strict physical snapshot permitting only exact C2 tracked output paths."""
    w = owner.worktree
    fixed.require(w.resolve(strict=True) == w and (w/".git").is_dir() and not (w/".git").is_symlink(), "ORDINARY_SOURCE_REQUIRED")
    fixed.require(not (w/".git/objects/info/alternates").exists() and not (w/".git/info/grafts").exists(), "NO_ALTERNATES_OR_GRAFTS")
    fixed.require(not owner.git("replace", "-l", finalizing=True), "NO_REPLACE_REFS")
    metadata = {}
    for key, args in (("head", ("rev-parse", "HEAD")), ("tree", ("rev-parse", "HEAD^{tree}")),
                      ("branch", ("branch", "--show-current")), ("status", ("status", "--porcelain=v1", "--untracked-files=all"))):
        raw = owner.git(*args, finalizing=True).decode()
        metadata[key] = raw if key == "status" else raw.strip()
    fixed.require(not owner.git("diff", "--cached", "--name-only", finalizing=True), "C2_INDEX_CHANGED")
    tracked = {}
    listing = owner.git("ls-tree", "-rz", "--full-tree", "HEAD", finalizing=True)
    for index, line in enumerate(listing.split(b"\0")):
        if not line:
            continue
        owner.budget.check()
        if index % 128 == 0:
            owner.monitor()
        left, name = line.split(b"\t", 1)
        mode, kind, blob = left.decode().split()
        name = name.decode()
        fixed.require(name not in tracked and kind == "blob" and mode in ("100644", "100755", "120000"), "C2_TRACKED_FILE_KIND")
        fixed.require(name in before["trackedPhysicalInputs"] and
                      (mode, blob) == tuple(before["trackedPhysicalInputs"][name][k] for k in ("mode", "blob")), "C2_GIT_TREE_CHANGED")
        path = w/name
        info = path.lstat()
        if mode == "120000":
            fixed.require(stat.S_ISLNK(info.st_mode), "TRACKED_LINK_KIND")
            raw = os.fsencode(os.readlink(path))
        else:
            fixed.require(stat.S_ISREG(info.st_mode) and bool(info.st_mode & 0o111) == (mode == "100755"), "TRACKED_FILE_MODE")
            raw = owner.read(path)
        observed_blob = hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw).hexdigest()
        if name not in GENERATED:
            fixed.require(observed_blob == blob, "C2_PHYSICAL_SOURCE_MISMATCH:"+name)
        tracked[name] = {"mode": mode, "blob": observed_blob, "bytes": len(raw), "sha256": fixed.sha(raw)}
    metadata["trackedPhysicalInputs"] = tracked
    validate_post_state(before, metadata)
    return metadata

def retain_partial_products(owner):
    directory = owner.out/"observed-products"
    directory.mkdir(mode=0o700)
    inventory = {}
    for path in GENERATED:
        p = owner.worktree/path
        if not p.exists() and not p.is_symlink():
            inventory[path] = {"state": "ABSENT"}
            continue
        info = p.lstat()
        if not stat.S_ISREG(info.st_mode) or info.st_size > 8*1024*1024:
            inventory[path] = {"state": "UNRETAINED_INVALID_TYPE_OR_SIZE", "mode": info.st_mode, "bytes": info.st_size}
            continue
        inventory[path] = {"state": "RETAINED", **fixed.owned.original(directory/p.name, owner.read(p))}
    fixed.owned.original(directory/"inventory.original.json", inventory)


def strict_json(raw):
    def pairs(items):
        result = {}
        for key, value in items:
            fixed.require(key not in result, "GENERATION_DUPLICATE_JSON_FIELD")
            result[key] = value
        return result
    def constant(value):
        raise ValueError("GENERATION_NONFINITE_JSON_CONSTANT:"+value)
    value = json.loads(raw.decode("utf-8"), object_pairs_hook=pairs, parse_constant=constant)
    json.dumps(value, allow_nan=False)
    return value


def load_catalog_readers(owner):
    specs = (("generate_catalog_and_pack_ledgers", "tools/p10r3/generate_catalog_and_pack_ledgers.py"),
             ("_cherri_generation_registry_reader", "tools/p10r3/verify_consumer_compatibility.py"))
    fixed.require(all(name not in sys.modules for name, _ in specs), "GENERATION_NO_FOREIGN_MODULE_CACHE")
    before = {}
    for _, relative in specs:
        path = owner.worktree/relative
        fixed.require(path.resolve(strict=True) == path and not path.is_symlink(), "GENERATION_EXACT_READER_PATH")
        body = owner.read(path)
        fixed.require(fixed.sha(body) == INPUT_PINS[relative], "GENERATION_READER_SOURCE_PIN")
        before[relative] = body
    old_path, old_bytecode = list(sys.path), sys.dont_write_bytecode
    loaded = []
    try:
        sys.dont_write_bytecode = True
        for name, relative in specs:
            path = owner.worktree/relative
            spec = importlib.util.spec_from_file_location(name, path)
            fixed.require(spec is not None and spec.loader is not None, "GENERATION_EXACT_READER_SPEC")
            module = importlib.util.module_from_spec(spec)
            sys.modules[name] = module
            loaded.append(name)
            spec.loader.exec_module(module)
            fixed.require(Path(module.__file__).resolve(strict=True) == path, "GENERATION_READER_MODULE_PATH")
        catalog, compatibility = (sys.modules[name] for name, _ in specs)
        fixed.require(compatibility.catalog is catalog, "GENERATION_SHARED_IDENTITY_HELPERS")
        fixed.require(all(owner.read(owner.worktree/relative) == body for relative, body in before.items()),
                      "GENERATION_READER_SOURCE_UNCHANGED")
        owner.budget.check()
        return catalog, compatibility
    finally:
        for name in loaded:
            sys.modules.pop(name, None)
        sys.path[:] = old_path
        sys.dont_write_bytecode = old_bytecode


def verify_products(owner, catalog, compatibility, expected, cli_pin):
    directory = OUTPUT/"products"
    directory.mkdir(mode=0o700)
    pins, values = {}, {}
    for relative in GENERATED:
        path = owner.worktree/relative
        fixed.require(path.is_file() and not path.is_symlink(), "GENERATION_PRODUCT_REGULAR_FILE")
        body = owner.read(path)
        fixed.require(0 < len(body) <= 8*1024*1024, "GENERATION_PRODUCT_SIZE")
        body.decode("utf-8")
        pins[relative] = fixed.owned.original(directory/path.name, body)
        values[relative] = body
    registry = compatibility.load_generated_catalog_identities(owner.worktree/GENERATED[0])
    fixed.require(registry == expected, "GENERATION_COMPLETE_CLI_REGISTRY_IDENTITIES")
    identity = json.dumps(expected, sort_keys=True, ensure_ascii=False, separators=(",", ":")).encode("utf-8")
    text = values[GENERATED[1]].decode("utf-8")
    fixed.require(text.count("## Compiler macros\n") == 1, "GENERATION_DISTINCT_MACRO_REFERENCE")
    native, macros = text.split("## Compiler macros\n", 1)
    bt = chr(96)
    pieces = re.split(r"(?m)^### "+bt+"([^"+bt+r"\n]+)"+bt+r"\n\n", native)
    observed = {}
    fixed.require(len(pieces) == 1+2*len(expected), "GENERATION_COMPLETE_NATIVE_REFERENCE")
    for name, body in zip(pieces[1::2], pieces[2::2]):
        matches = re.findall(r"(?m)^\*\*Apple Identifier:\*\* "+bt+"([^"+bt+r"\n]*)"+bt+"  $", body)
        fixed.require(name not in observed and len(matches) == 1, "GENERATION_REFERENCE_UNIQUE_IDENTITY")
        observed[name] = matches[0]
    fixed.require(observed == {name: row["shortcutIdentifier"] for name, row in expected.items()},
                  "GENERATION_REFERENCE_FULL_IDENTIFIERS")
    counts = re.findall(r"(?m)^\*\*Total Actions:\*\* ([0-9]+)  $", native)
    fixed.require(len(counts) == 1 and int(counts[0]) == len(expected), "GENERATION_REFERENCE_CURRENT_TOTAL")
    fingerprints = re.findall(r"(?m)^\*\*Schema Fingerprint:\*\* "+bt+"([0-9a-f]{64})"+bt+"  $", native)
    fixed.require(len(fingerprints) == 1, "GENERATION_REFERENCE_SCHEMA_FINGERPRINT")
    macro_names = re.findall(r"(?m)^### "+bt+"([^"+bt+r"\n]+)"+bt+"$", macros)
    macro_counts = re.findall(r"(?m)^\*\*Compiler Macros:\*\* ([0-9]+)$", macros)
    fixed.require(len(macro_counts) == 1 and int(macro_counts[0]) == len(macro_names) == len(set(macro_names)),
                  "GENERATION_SEPARATE_MACRO_COUNT")
    for relative, body in values.items():
        fixed.require(owner.read(owner.worktree/relative) == body, "GENERATION_PRODUCT_CHANGED_DURING_VALIDATION")
    return {"pins": pins, "catalogStdout": cli_pin, "identitySHA256": fixed.sha(identity),
            "catalogEntries": len(expected), "compilerConstructs": sum(row["compilerConstruct"] for row in expected.values()),
            "callableEntries": sum(not row["compilerConstruct"] for row in expected.values()),
            "referenceSchemaFingerprint": fingerprints[0], "separateCompilerMacroNames": macro_names,
            "completeCLIRegistryReferenceIdentityEquality": True,
            "generationSource": HEAD, "generationTree": TREE, "generatedAdoptionSource": None}


def main():
    fixed.require(len(sys.argv) == 1, "GENERATION_FIXED_NO_ARGUMENT_ROUTE")
    fixed.require(all(type(d) is str and re.fullmatch(r"[0-9a-f]{64}", d) is not None for d in INPUT_PINS.values()),
                  "GENERATION_CURRENT_INPUT_PINS_REQUIRED")
    with fixed.owned.WholeBudget(600, cleanup_seconds=8, final_reserve=20) as budget:
        fixed.require(OUTPUT.parent.resolve(strict=True) == OUTPUT.parent and not OUTPUT.exists(), "GENERATION_FRESH_OUTPUT")
        OUTPUT.mkdir(mode=0o750)
        owner = fixed.SourceOwner({"worktree": str(WORKTREE)}, OUTPUT, budget)
        before = after = controller_before = controller_after = None
        processes, failures, products, cli_pin = [], [], None, None
        plan = {"schema": "cherri-current-catalog-generation-selection/1", "source": HEAD, "tree": TREE, "branch": BRANCH,
                "worktree": str(WORKTREE), "commands": COMMANDS, "childSeconds": [120, 120, 120],
                "wholeOwnerSeconds": 600, "cleanupSeconds": 8, "finalReserveSeconds": 20,
                "declaredGeneratedPaths": list(GENERATED), "inputPins": INPUT_PINS,
                "catalogCLIIsGenerationInputNotAdditionalCountCommand": True, "generatedAdoptionSource": None,
                "rawCanonicalAcceptance": False, "nativeAcceptance": False, "global179Acceptance": False}
        fixed.owned.original(OUTPUT/"selection.original.json", plan)
        fixed.owned.original(OUTPUT/"hosted-runtime.original.json", fixed.runtime_identity())
        for name in ("hosted_source.py", "owned_source_process.py", "run.py"):
            fixed.owned.original(OUTPUT/name, owner.read(P/name))
        try:
            prerequisite_raw = owner.read(fixed.EVIDENCE/"prerequisite/result.original.json")
            prerequisite = strict_json(prerequisite_raw)
            fixed.require(prerequisite["status"] == "PASS" and prerequisite["failures"] == [] and
                          prerequisite["source"] == HEAD and prerequisite["controllerSha"] == fixed.CONTEXT["controllerSha"] and
                          prerequisite["sourceUnchanged"] is True and prerequisite["controllerUnchanged"] is True,
                          "GENERATION_EXACT_PREREQUISITE")
            fixed.owned.original(OUTPUT/"prerequisite-result.original.json", prerequisite_raw)
            controller_before = fixed.controller_snapshot(owner)
            fixed.owned.original(OUTPUT/"controller-before.original.json", controller_before)
            before = owner.snapshot()
            fixed.owned.original(OUTPUT/"source-before.original.json", before)
            fixed.require(tuple(before[k] for k in ("head", "tree", "branch", "status")) == (HEAD, TREE, BRANCH, ""),
                          "GENERATION_CLEAN_EXACT_PUBLISHED_SOURCE")
            remote = owner.git("-c", "credential.helper=", "ls-remote", "--heads", "origin", "refs/heads/"+BRANCH)
            fixed.owned.original(OUTPUT/"remote-ref.original.txt", remote)
            fixed.require(remote.decode().strip().split() == [HEAD, "refs/heads/"+BRANCH], "GENERATION_PUBLISHED_SOURCE")
            for relative, digest in INPUT_PINS.items():
                fixed.require(fixed.sha(owner.read(WORKTREE/relative)) == digest, "GENERATION_INPUT_PIN:"+relative)
            fixed.require(fixed.sha(owner.read(fixed.GO)) == fixed.GO_SHA256, "GENERATION_GO_BINARY_PIN")
            fixed.require("CHERRI_LIVE_CATALOG_CMD" not in owner.env and "CHERRI_APPLE_RUNTIME_DIR" not in owner.env,
                          "GENERATION_NO_CATALOG_OR_NATIVE_OVERRIDE")
            preimages = OUTPUT/"preimages"
            preimages.mkdir(mode=0o700)
            for relative in GENERATED:
                fixed.owned.original(preimages/Path(relative).name, owner.read(WORKTREE/relative))
            _, observer_stdout, observer_stderr = owner.observe_concurrent_owner()
            decision = strict_json(owner.read(observer_stdout))
            fixed.require(not owner.read(observer_stderr) and decision["admitted"] is True and decision["blockedPids"] == [],
                          "GENERATION_EXCLUSIVE_GO_ADMISSION")
            capacity = fixed.free()
            admitted = all(capacity[k] >= v for k, v in fixed.ADMISSION_FLOORS.items())
            fixed.owned.original(OUTPUT/"preflight.original.json", {"free": capacity, "admission": fixed.ADMISSION_FLOORS,
                "liveFloor": fixed.LIVE_FLOORS, "admitted": admitted, "wholeOwnerSeconds": 600, "childSeconds": [120, 120, 120]})
            fixed.require(admitted, "GENERATION_CAPACITY_ADMISSION")
            catalog, compatibility = load_catalog_readers(owner)
            row, stdout, _ = owner.command(COMMANDS[0][0], COMMANDS[0][1], 120, require_zero=False)
            processes.append(row)
            fixed.owned.require_success(row)
            cli_raw = owner.read(stdout)
            cli_pin = fixed.owned.original(CATALOG_FILE, cli_raw)
            cli = strict_json(cli_raw)
            fixed.require(type(cli) is dict and cli.get("ok") is True and type(cli.get("actions")) is list,
                          "GENERATION_ORIGINAL_CLI_SCHEMA")
            expected = catalog.catalog_identity_index(cli["actions"], "original generation CLI", allow_omitted_identity=True)
            catalog.require_catalog_count(cli, "count", len(expected), "original generation CLI")
            for name, command in COMMANDS[1:]:
                row, _, _ = owner.command(name, command, 120, require_zero=False)
                processes.append(row)
                fixed.owned.require_success(row)
                fixed.require(owner.read(CATALOG_FILE) == cli_raw, "GENERATION_ORIGINAL_CLI_BYTES_RETAINED")
            products = verify_products(owner, catalog, compatibility, expected, cli_pin)
        except BaseException as error:
            failures.append({"stage": "execution", "type": type(error).__name__, "message": str(error)})
        finally:
            with budget.finalizing():
                try:
                    retain_partial_products(owner)
                except BaseException as error:
                    failures.append({"stage": "product-retention", "type": type(error).__name__, "message": str(error)})
                try:
                    controller_after = fixed.controller_snapshot(owner)
                    fixed.owned.original(OUTPUT/"controller-after.original.json", controller_after)
                    fixed.require(controller_before == controller_after, "GENERATION_CONTROLLER_SOURCE_CHANGED")
                    if before is not None:
                        after = snapshot_after(owner, before)
                        fixed.owned.original(OUTPUT/"source-after.original.json", after)
                except BaseException as error:
                    failures.append({"stage": "post-source", "type": type(error).__name__, "message": str(error)})
                if budget.cancel_signal is not None or time.monotonic() >= budget.deadline:
                    failures.append({"stage": "owner", "type": "CANCELLED_OR_DEADLINE", "signal": budget.cancel_signal})
                passed = not failures and len(processes) == 3 and products is not None and before is not None and after is not None
                report = {"schema": "cherri-current-catalog-generation-owned-execution/1",
                          "status": "PASS" if passed else "FAIL" if processes else "NOT_RUN",
                          "executionHost": "github-hosted-linux-arm64", "controllerSource": fixed.CONTEXT["controllerSha"],
                          "source": HEAD, "tree": TREE, "branch": BRANCH, "failures": failures,
                          "processes": processes, "products": products, "catalogStdout": cli_pin, "minimumFree": owner.minimum,
                          "controllerUnchanged": controller_before is not None and controller_before == controller_after,
                          "nonProductSourceUnchanged": before is not None and after is not None and not any(f["stage"] == "post-source" for f in failures),
                          "declaredGeneratedPaths": list(GENERATED), "generatedAdoptionSource": None,
                          "wholeOwnerSeconds": 600, "childSeconds": [120, 120, 120], "elapsedSeconds": time.monotonic()-budget.started,
                          "ownerSHA256": fixed.sha(Path(__file__).read_bytes()), "sharedControllerSHA256": SHARED_SHA256,
                          "helperSHA256": HELPER_SHA256, "templateOriginalC2OwnerSHA256": fixed.ORIGINAL_C2_OWNER_SHA256,
                          "rawCanonicalAcceptance": False, "nativeAcceptance": False, "global179Acceptance": False}
                with budget.defer():
                    result_pin = fixed.owned.original(OUTPUT/"result.original.json", report)
    print(json.dumps({"result": str(OUTPUT/"result.original.json"), "sha256": result_pin["sha256"], "status": report["status"]}), flush=True)
    return 0 if passed else 1


if __name__ == "__main__":
    raise SystemExit(main())
