"""Current-source hosted binding of the recovered original raw505 command.

The two reviewed current test bodies, original selection, raw_core, 900-second Go timeout and
1200-second whole/driver limit are retained. The existing hosted source owner
binds a separate controller C and producer S, fresh public prerequisites, and
the original 467 process helper. This producer does not grant report semantics;
the separate intake must inspect every current canonical entry and all six dimensions.
"""
from pathlib import Path
import hashlib
import importlib.util
import json
import os
import stat
import sys
import time

P = Path(__file__).resolve().parent
SHARED_SHA256 = '8424621f5bfe364acd82f1f67a45bf684275514bb1c612c7323313035b7e9ce8'
HELPER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
ORIGINAL_OWNER_SHA256 = "8452dcf07565838816122a027c9800998b3b67ec6b917b5ac66fe8fd38625e81"
HISTORICAL_RAW_PROTOCOL_SHA256 = "ce809d9839a74657d6cbf6fb685a65aef0c86e743642e1eeed31acca03143bb4"
for name, digest in (("hosted_source.py", SHARED_SHA256), ("owned_source_process.py", HELPER_SHA256),
                     ("authorities/fixed_source_owner.original.py", ORIGINAL_OWNER_SHA256)):
    if hashlib.sha256((P/name).read_bytes()).hexdigest() != digest:
        raise SystemExit("RAW505_CONTROLLER_DEPENDENCY_CHANGED")
spec = importlib.util.spec_from_file_location("raw505_hosted_protocol", P/"hosted_source.py")
fixed = importlib.util.module_from_spec(spec)
sys.modules[spec.name] = fixed
spec.loader.exec_module(fixed)
owned, require, sha = fixed.owned, fixed.require, fixed.sha
WORKTREE, HEAD, TREE, BRANCH = fixed.WORKTREE, fixed.SOURCE, fixed.TREE, fixed.SOURCE_BRANCH
OUTPUT = fixed.EVIDENCE/"execution"
RAW_PARENTS = ["TestP10_VerifyAndRecord505CatalogExecution", "TestP10_ParameterContractMatrix_AllCatalogActions"]
RAW_ARTIFACTS = ["p10-505-execution-evidence.json", "p10-505-parameter-contract-evidence.json"]
TEST_PINS = {'p10_catalog_execution_test.go': '338ef7ad36d5f824fc8bc4c00ba8f029c5f05f535d9ba131d9ba0ad96442c0ee', 'p10_structural_roundtrip_test.go': 'b17ede607d84781cf9dc27aaef01a56d8e382d2653cf7fb53794bda9d3719f22'}
COMMAND = [str(fixed.GO), "test", "-count=1", "-json", "-timeout=15m",
           "-parallel=2", "-run", "^("+"|".join(RAW_PARENTS)+")$", "."]


# Bound once from original same-source generation and its three-file adoption.
# Historical filenames and test IDs remain identifiers, never count authorities.
CATALOG_AUTHORITY = {'schema': 'cherri-current-catalog-generation-authority/1', 'generationSource': 'a9e6c118325dfb0c2d8036f343f5f4c24e303682', 'generationTree': '4cf14c273af0379421972f164172d54f0b7fb6e0', 'generatedSource': '16068fa0fb406f565214f87819b51fddab380b86', 'generatedTree': '3168e49be4c787ec745704df629dcdec2fabeb94', 'generationReceiptSHA256': '928f067e178396e64d05e4c16c1c545cb8ab75b34e0593de0decccfcc1e23ef8', 'catalogStdoutSHA256': '815159b9ea83f5d121aa4b99e6300a6a3d6080ad6b6215694954071550285ba9', 'registrySHA256': '425d6bfc0018a1bb200dc9ec5f11b51a81d937fe04a6849c957bc980b1f15b0e', 'identitySHA256': '546ddfe4fe72d54f09eee78f9278dbb98471e453e71e96939553d8aa0eb9d4d4'}
CATALOG_READER_PINS = {'tools/p10r3/generate_catalog_and_pack_ledgers.py': '32fc782cfd90210fa4ea4ebaa23a04dd342cdff22664f7807e68bec555413285', 'tools/p10r3/verify_consumer_compatibility.py': 'a23fc971fb06b804f19d1f78a7b31de9bb8a0f649832221e30f7c92ff850f48f'}
CATALOG_REGISTRY_PATH = "internal/language/schema/generated_registry.go"


def require_catalog_authority_bound():
    fields = {"schema", "generationSource", "generationTree", "generatedSource", "generatedTree",
              "generationReceiptSHA256", "catalogStdoutSHA256", "registrySHA256", "identitySHA256"}
    fixed.require(type(CATALOG_AUTHORITY) is dict and set(CATALOG_AUTHORITY) == fields and
                  CATALOG_AUTHORITY["schema"] == "cherri-current-catalog-generation-authority/1",
                  "CURRENT_CATALOG_AUTHORITY_SCHEMA")
    for name in fields - {"schema"}:
        value = CATALOG_AUTHORITY[name]
        size = 40 if name in {"generationSource", "generationTree", "generatedSource", "generatedTree"} else 64
        fixed.require(type(value) is str and len(value) == size and
                      all(c in "0123456789abcdef" for c in value), "CURRENT_CATALOG_AUTHORITY_UNBOUND:" + name)


def catalog_authority(owner):
    """Read committed identities; use no CLI, caller override, or historical fallback."""
    require_catalog_authority_bound()
    paths = {name: owner.worktree / name for name in CATALOG_READER_PINS}
    registry = owner.worktree / CATALOG_REGISTRY_PATH
    before = {}
    for name, path in {**paths, CATALOG_REGISTRY_PATH: registry}.items():
        fixed.require(path.resolve(strict=True) == path and not path.is_symlink(),
                      "CURRENT_CATALOG_REGULAR_SOURCE:" + name)
        body = owner.read(path)
        expected = CATALOG_AUTHORITY["registrySHA256"] if name == CATALOG_REGISTRY_PATH else CATALOG_READER_PINS[name]
        fixed.require(hashlib.sha256(body).hexdigest() == expected, "CURRENT_CATALOG_SOURCE_PIN:" + name)
        before[name] = body
    module_names = ("generate_catalog_and_pack_ledgers", "_cherri_committed_catalog_compatibility")
    fixed.require(all(name not in sys.modules for name in module_names), "CURRENT_CATALOG_NO_FOREIGN_MODULE_CACHE")
    prior_path, prior_bytecode = list(sys.path), sys.dont_write_bytecode
    loaded = []
    try:
        sys.dont_write_bytecode = True
        for name, relative in zip(module_names, CATALOG_READER_PINS):
            path = paths[relative]
            spec = importlib.util.spec_from_file_location(name, path)
            fixed.require(spec is not None and spec.loader is not None, "CURRENT_CATALOG_EXACT_MODULE_SPEC")
            module = importlib.util.module_from_spec(spec)
            sys.modules[name] = module
            loaded.append(name)
            spec.loader.exec_module(module)
            fixed.require(Path(module.__file__).resolve(strict=True) == path, "CURRENT_CATALOG_MODULE_PATH")
        catalog, compatibility = (sys.modules[name] for name in module_names)
        fixed.require(compatibility.catalog is catalog, "CURRENT_CATALOG_AUTHENTIC_SHARED_HELPERS")
        expected = compatibility.load_generated_catalog_identities(registry)
        identity = json.dumps(expected, sort_keys=True, ensure_ascii=False, separators=(",", ":")).encode("utf-8")
        fixed.require(hashlib.sha256(identity).hexdigest() == CATALOG_AUTHORITY["identitySHA256"],
                      "CURRENT_CATALOG_ACTUAL_GENERATION_CLI_IDENTITY_JOIN")
        for name, path in {**paths, CATALOG_REGISTRY_PATH: registry}.items():
            fixed.require(owner.read(path) == before[name], "CURRENT_CATALOG_AUTHORITY_SOURCE_CHANGED:" + name)
        owner.budget.check()
        return expected, catalog
    finally:
        for name in loaded:
            sys.modules.pop(name, None)
        sys.path[:] = prior_path
        sys.dont_write_bytecode = prior_bytecode


def raw_core(raw, artifacts, budget):
    rows, errors = [], 0
    for line in raw.splitlines():
        budget.check()
        if not line.strip():
            continue
        try:
            row = json.loads(line)
            if type(row) is not dict:
                raise ValueError("EVENT_TYPE")
            rows.append(row)
        except (ValueError, UnicodeError):
            errors += 1
    run = [r["Test"] for r in rows if r.get("Test") and r.get("Action") == "run"]
    passed = [r["Test"] for r in rows if r.get("Test") and r.get("Action") == "pass"]
    bad = [r for r in rows if r.get("Action") in ("fail", "skip")]
    packages = [r for r in rows if r.get("Action") == "pass" and not r.get("Test")]
    names = sorted(p.name for p in artifacts.iterdir())
    verified = not errors and sorted(run) == sorted(passed) == sorted(RAW_PARENTS) and not bad and len(packages) == 1 and names == sorted(RAW_ARTIFACTS)
    return {"eventsVerified": verified, "summaryVerified": verified, "run": run, "pass": passed,
            "failedOrSkippedCount": len(bad), "parseErrorCount": errors, "artifactNames": names,
            "artifactSemanticsPendingIndependentIntake": True, "gatedNotRun": False, "goTimedOut": False}



def retain_artifacts(owner):
    directory = OUTPUT/"artifacts"
    result = {}
    if not directory.exists():
        return result
    require(directory.is_dir() and not directory.is_symlink(), "RAW505_ARTIFACT_DIRECTORY")
    names = sorted(p.name for p in directory.iterdir())
    require(set(names).issubset(RAW_ARTIFACTS), "RAW505_UNDECLARED_ARTIFACT")
    for name in names:
        p = directory/name
        info = p.lstat()
        require(stat.S_ISREG(info.st_mode) and not p.is_symlink() and
                0 < info.st_size <= 8*1024*1024, "RAW505_ARTIFACT_TYPE_OR_BOUND")
        raw = owner.read(p)
        after = p.lstat()
        require((info.st_dev, info.st_ino, info.st_mode, info.st_size, info.st_mtime_ns, info.st_ctime_ns) ==
                (after.st_dev, after.st_ino, after.st_mode, after.st_size, after.st_mtime_ns, after.st_ctime_ns) and
                len(raw) == info.st_size, "RAW505_ARTIFACT_CHANGED")
        result[name] = {"path": str(p), "bytes": len(raw), "sha256": sha(raw)}
    return result


def main():
    require_catalog_authority_bound()
    require(len(sys.argv) == 1, "RAW505_FIXED_NO_ARGUMENT_ROUTE")
    with owned.WholeBudget(1200, cleanup_seconds=8, final_reserve=20) as budget:
        require(OUTPUT.parent.resolve(strict=True) == OUTPUT.parent and not OUTPUT.exists(),
                "RAW505_FRESH_OUTPUT")
        require(not OUTPUT.is_relative_to(WORKTREE) and not WORKTREE.is_relative_to(OUTPUT),
                "RAW505_OUTPUT_OUTSIDE_SOURCE")
        OUTPUT.mkdir(mode=0o700)
        owner = fixed.SourceOwner({"worktree": str(WORKTREE)}, OUTPUT, budget)
        before = after = witness_before = witness_after = None
        controller_before = controller_after = process = core = None
        failures, artifacts = [], {}
        config = {"schema": "cherri-raw505-hosted-selection/1", "role": "raw505",
                  "source": HEAD, "tree": TREE, "branch": BRANCH,
                  "publishedSourceBranch": fixed.PUBLISHED_SOURCE_BRANCH,
                  "controllerSource": fixed.CONTEXT["controllerSha"], "worktree": str(WORKTREE),
                  "output": str(OUTPUT), "argv": COMMAND, "testPins": TEST_PINS,
                  "ownerSHA256": sha(Path(__file__).read_bytes()), "helperSHA256": HELPER_SHA256,
                  "sharedControllerSHA256": SHARED_SHA256, "goSeconds": 900,
                  "driverSeconds": 1200, "wholeOwnerSeconds": 1200,
                  "cleanupSeconds": 8, "finalReserveSeconds": 20,
                  "originalOwnerSHA256": ORIGINAL_OWNER_SHA256,
                  "catalogAuthority": dict(CATALOG_AUTHORITY),
                  "nativeAcceptance": False, "formal179Acceptance": False}
        owned.original(OUTPUT/"selection.original.json", config)
        owned.original(OUTPUT/"hosted-runtime.original.json", fixed.runtime_identity())
        for name in ("run.py", "hosted_source.py", "owned_source_process.py"):
            owned.original(OUTPUT/name, owner.read(P/name))
        try:
            controller_before = fixed.controller_snapshot(owner)
            owned.original(OUTPUT/"controller-before.original.json", controller_before)
            prerequisite_raw = owner.read(fixed.EVIDENCE/"prerequisite/result.original.json")
            prerequisite = json.loads(prerequisite_raw)
            require(prerequisite["status"] == "PASS" and prerequisite["failures"] == [] and
                    prerequisite["source"] == HEAD and prerequisite["tree"] == TREE and
                    prerequisite["controllerSha"] == fixed.CONTEXT["controllerSha"] and
                    prerequisite["sourceUnchanged"] is True and prerequisite["controllerUnchanged"] is True,
                    "RAW505_EXACT_PREREQUISITE")
            owned.original(OUTPUT/"prerequisite-result.original.json", prerequisite_raw)
            before = owner.snapshot()
            owned.original(OUTPUT/"source-before.original.json", before)
            require(tuple(before[k] for k in ("head", "tree", "branch", "status")) ==
                    (HEAD, TREE, BRANCH, ""), "RAW505_FROZEN_CLEAN_SOURCE")
            remote = owner.git("-c", "credential.helper=", "ls-remote", "--heads", "origin",
                               "refs/heads/"+fixed.PUBLISHED_SOURCE_BRANCH)
            owned.original(OUTPUT/"remote-ref.original.txt", remote)
            require(remote.decode().strip().split() ==
                    [HEAD, "refs/heads/"+fixed.PUBLISHED_SOURCE_BRANCH], "RAW505_PUBLISHED_SOURCE")
            for path, digest in TEST_PINS.items():
                require(sha(owner.read(WORKTREE/path)) == digest, "RAW505_ORIGINAL_TEST_FILE:"+path)
            require(sha(owner.read(fixed.GO)) == fixed.GO_SHA256 and
                    sha(owner.read(fixed.OBSERVER)) == fixed.OBSERVER_SHA256, "RAW505_TOOLCHAIN_OBSERVER_PINS")
            catalog_authority(owner)
            witness_before = owner.dependencies()
            owned.original(OUTPUT/"input-witness-before.original.json", witness_before)
            directory = OUTPUT/"artifacts"
            directory.mkdir(mode=0o700)
            # The already authenticated unprivileged hosted owner creates its own
            # output; the old Oracle-only runuser/chown identity is not relabelled.
            owner.env["CHERRI_CATALOG_EVIDENCE_DIR"] = str(directory)
            _, observed, errors = owner.observe_concurrent_owner()
            decision = json.loads(owner.read(observed))
            require(not owner.read(errors) and decision["admitted"] is True and
                    decision["blockedPids"] == [], "RAW505_SINGLE_GO_OWNER")
            capacity = fixed.free()
            admitted = all(capacity[k] >= v for k, v in fixed.ADMISSION_FLOORS.items())
            owned.original(OUTPUT/"preflight.original.json", {"free": capacity,
                "admission": fixed.ADMISSION_FLOORS, "liveFloor": fixed.LIVE_FLOORS,
                "admitted": admitted, "wholeOwnerSeconds": 1200, "goSeconds": 900, "driverSeconds": 1200})
            require(admitted, "RAW505_ADMISSION_CAPACITY")
            _, goenv, _ = owner.command("go-env", [fixed.GO, "env", "-json", "GOVERSION", "GOOS", "GOARCH",
                "GOROOT", "GOTOOLDIR", "GOTOOLCHAIN", "GOMODCACHE", "GOCACHE", "GOTMPDIR"], 60)
            env_raw = owner.read(goenv)
            owned.original(OUTPUT/"go-env.original.json", env_raw)
            actual_env = json.loads(env_raw)
            require((actual_env["GOVERSION"], actual_env["GOOS"], actual_env["GOARCH"]) ==
                    ("go1.24.13", "linux", "arm64"), "RAW505_ACTUAL_GO_VERSION")
            owned.original(OUTPUT/"intent.original.json", {"source": HEAD, "argv": COMMAND,
                "environmentSelection": {k: v for k, v in owner.env.items()
                    if k not in ("PATH", "LANG", "LC_ALL", "LC_CTYPE", "TZ")},
                "fixedRole": "raw505", "goSeconds": 900, "driverSeconds": 1200,
                "wholeOwnerSeconds": 1200, "nativeAcceptance": False, "historicalOwnerReconstructed": False})
            process, stdout, stderr = owner.command("go-tests", COMMAND, 1200, require_zero=False)
            owned.original(OUTPUT/"stdout.jsonl", owner.read(stdout))
            owned.original(OUTPUT/"stderr.bin", owner.read(stderr))
            owned.require_success(process)
            core = raw_core(owner.read(OUTPUT/"stdout.jsonl"), directory, budget)
            budget.check()
            require(core["eventsVerified"] and core["summaryVerified"] and not core["gatedNotRun"] and
                    not core["goTimedOut"], "RAW505_ORIGINAL_STRICT_CRITERIA")
        except BaseException as error:
            failures.append({"stage": "execution", "type": type(error).__name__, "message": str(error)})
        finally:
            with budget.finalizing():
                try:
                    artifacts = retain_artifacts(owner)
                    owned.original(OUTPUT/"artifacts.original.json", artifacts)
                    if core is not None:
                        require(set(artifacts) == set(RAW_ARTIFACTS), "RAW505_COMPLETE_ARTIFACTS")
                    if before is not None:
                        after = owner.snapshot(finalizing=True)
                        owned.original(OUTPUT/"source-after.original.json", after)
                        require(after == before, "RAW505_SOURCE_CHANGED")
                    if witness_before is not None:
                        witness_after = owner.dependencies()
                        owned.original(OUTPUT/"input-witness-after.original.json", witness_after)
                        require(witness_before == witness_after, "RAW505_DEPENDENCIES_CHANGED")
                    controller_after = fixed.controller_snapshot(owner)
                    owned.original(OUTPUT/"controller-after.original.json", controller_after)
                    require(controller_before == controller_after, "RAW505_CONTROLLER_CHANGED")
                except BaseException as error:
                    failures.append({"stage": "post-source", "type": type(error).__name__, "message": str(error)})
                if budget.cancel_signal is not None or time.monotonic() >= budget.deadline:
                    failures.append({"stage": "owner", "type": "CANCELLED_OR_DEADLINE",
                                     "signal": budget.cancel_signal})
                passed = (not failures and process is not None and core is not None and
                          before is not None and before == after and witness_before is not None and
                          witness_before == witness_after and controller_before == controller_after)
                result = {"schema": "cherri-raw505-hosted-execution/1",
                    "status": "PASS" if passed else "FAIL" if process is not None else "NOT_RUN",
                    "source": HEAD, "tree": TREE, "branch": BRANCH,
                    "controllerSource": fixed.CONTEXT["controllerSha"], "failures": failures,
                    "process": process, "strictCore": core, "artifacts": artifacts,
                    "sourceUnchanged": before is not None and before == after,
                    "inputsUnchanged": witness_before is not None and witness_before == witness_after,
                    "controllerUnchanged": controller_before is not None and controller_before == controller_after,
                    "minimumFree": owner.minimum, "elapsedSeconds": time.monotonic()-budget.started,
                    "goSeconds": 900, "driverSeconds": 1200, "wholeOwnerSeconds": 1200,
                    "ownerSHA256": config["ownerSHA256"], "helperSHA256": HELPER_SHA256,
                    "sharedControllerSHA256": SHARED_SHA256,
                    "originalRecoveredOwnerSHA256": ORIGINAL_OWNER_SHA256,
                    "historicalRawProtocolLabelSHA256": HISTORICAL_RAW_PROTOCOL_SHA256,
                    "historicalOwnerReconstructed": False, "nativeAcceptance": False,
                    "formal179Acceptance": False, "independentIntakeRequired": True}
                with budget.defer():
                    pin = owned.original(OUTPUT/"result.original.json", result)
    print(json.dumps({"result": str(OUTPUT/"result.original.json"), "sha256": pin["sha256"],
                      "status": result["status"]}), flush=True)
    return 0 if passed else 1


if __name__ == "__main__":
    raise SystemExit(main())
