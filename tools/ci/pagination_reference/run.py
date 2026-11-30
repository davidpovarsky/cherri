"""Build once, generate, and check a reference from one exact published source.

This is a NEW generator-only orchestration over the qualified hosted source,
module, and process primitives. It does not execute a Go test, graph model,
native operation, formatter, source adoption, or publication.
"""
from pathlib import Path
import hashlib
import importlib.util
import json
import re
import sys
import traceback

sys.dont_write_bytecode = True
COMMON_SHA = "94cda069c27ebe7bb2b518280af84d6e176f5f9fad9f74a74d2825d0794c1ed0"


def generated_metadata(raw, require):
    text = raw.decode("utf-8")
    require(text.startswith("# Cherri Language v2.0 — Action Reference\n\n"),
            "CANONICAL_ACTION_REFERENCE_HEADER")
    values = {}
    patterns = {
        "schemaFingerprint": r"^\*\*Schema Fingerprint:\*\* `([0-9a-f]{64})`  $",
        "compilerMacroFingerprint": r"^\*\*Compiler Macro Fingerprint:\*\* `([0-9a-f]{64})`$",
        "nativeActions": r"^\*\*Total Actions:\*\* ([0-9]+)  $",
        "compilerMacros": r"^\*\*Compiler Macros:\*\* ([0-9]+)$",
    }
    for key, pattern in patterns.items():
        matches = re.findall(pattern, text, re.M)
        require(len(matches) == 1, "ONE_ACTUAL_GENERATED_METADATA_FIELD:" + key)
        values[key] = int(matches[0]) if key in ("nativeActions", "compilerMacros") else matches[0]
    require(values["nativeActions"] == 505 and values["compilerMacros"] == 17,
            "UNCHANGED_NATIVE_505_AND_ADDITIVE_SEVENTEENTH_MACRO")
    require(text.count("### `paginateSelect`\n") == 1, "ACTUAL_SELECTOR_REFERENCE_SECTION")
    return values


def main():
    path = Path(__file__).resolve(strict=True).with_name("hosted_source.py")
    if hashlib.sha256(path.read_bytes()).hexdigest() != COMMON_SHA:
        raise RuntimeError("EXACT_REVIEWED_HOSTED_SOURCE_PRIMITIVES")
    spec = importlib.util.spec_from_file_location("pagination_reference_hosted_source", path)
    c = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(c)
    c.require(len(sys.argv) == 1, "FIXED_REFERENCE_PRODUCER_NO_ARGUMENTS")
    ctx, dependency, owned, authority, contract = c.context()
    result = {
        "schema": "cherri-hosted-pagination-reference-generation/1", "status": "FAILED",
        "source": c.SOURCE, "tree": c.TREE, "sourceParents": list(c.PARENTS),
        "controller": ctx["controllerSHA"], "runId": ctx["runId"], "attempt": 1,
        "failures": [], "startedAt": owned.utc(), "wholeSeconds": 900,
        "buildChildSeconds": 600, "generatorChildSeconds": 180,
        "cleanupSeconds": 8, "finalReserveSeconds": 60,
        "sourceWrites": False, "referenceAdopted": False, "formatterExecuted": False,
        "goTestsExecuted": False, "modelsExecuted": False, "nativeExecution": False,
        "fullProjectAcceptance": False, "formalAcceptanceGranted": False,
        "existingReferenceMayBeStale": True,
    }
    with owned.WholeBudget(900, cleanup_seconds=8, final_reserve=60) as budget:
        p = c.Phase(ctx, owned, budget, "", 512 * 1024**2)
        before = controller_before = handoff = go_before = generator_before = reference_before = None
        generator = reference = None
        try:
            p.retain_authorities()
            before, controller_before = p.source_pair()
            p.require_authorities(before, authority)
            c.require(tuple(p.git(p.source, "source-parents", "show", "-s", "--format=%P", "HEAD").decode().split()) ==
                      c.PARENTS, "EXACT_ORDERED_SOURCE_PARENTS")
            c.require(p.git(p.controller, "controller-parent", "show", "-s", "--format=%P", "HEAD").decode().split() ==
                      [c.SOURCE], "EXACT_ADDITIVE_CONTROLLER_PARENT")
            owned.original(p.output / "source-before.original.json", before)
            owned.original(p.output / "controller-before.original.json", controller_before)
            handoff = dependency.verify_handoff(before, controller_before, budget, p.monitor)
            p.env.update(handoff["environment"])
            c.require(p.env["GOPROXY"] == p.env["GOSUMDB"] == "off", "OFFLINE_GENERATOR_BUILD_ENVIRONMENT")
            owned.original(p.output / "dependency-handoff.original.json", handoff)
            c.require(contract["schema"] == "cherri-new-hosted-pagination-reference-contract/1" and
                      contract["profile"] == {"wholeSeconds": 900, "buildChildSeconds": 600,
                        "generatorChildSeconds": 180, "cleanupSeconds": 8, "finalReserveSeconds": 60,
                        "ownedMetadataCommandSeconds": 20, "goEnvironmentSeconds": 30,
                        "outputCapBytes": 512 * 1024**2, "generatedReferenceCapBytes": 8 * 1024**2} and
                      contract["expectedNativeActions"] == 505 and contract["expectedCompilerMacros"] == 17 and
                      contract["successfulOwnedGroupCount"] == 22 and contract["buildCount"] == 1 and
                      contract["generationCount"] == 1 and contract["checkCount"] == 1,
                      "EXACT_NEW_GENERATOR_ONLY_COMMAND_AND_PROFILE_SCOPE")
            go = handoff["goExecutable"]
            go_before = p.stable(Path(go))
            c.require(go_before["bytes"] == dependency.GO_BYTES and go_before["sha256"] == dependency.GO_SHA,
                      "EXACT_PINNED_GO_BEFORE_GENERATOR_BUILD")
            _, stdout, stderr = p.run("actual-go-environment", [go, "env", "-json", "GOVERSION", "GOOS", "GOARCH",
                "GOROOT", "GOTOOLDIR", "GOTOOLCHAIN", "GOMODCACHE", "GOCACHE", "GOTMPDIR", "GOMOD", "GOFLAGS"], 30)
            c.require(not stderr.read_bytes(), "GO_ENV_STDERR_EMPTY")
            actual_env = json.loads(stdout.read_bytes())
            c.require(actual_env["GOVERSION"] == "go1.24.13" and actual_env["GOOS"] == "linux" and
                      actual_env["GOARCH"] == "arm64" and actual_env["GOMOD"] == str(p.source / "go.mod") and
                      actual_env["GOFLAGS"] == "-p=1 -mod=readonly", "ORIGINAL_TOOLCHAIN_AND_OFFLINE_BUILD_ENVIRONMENT")
            result["goEnvironment"] = actual_env
            build_directory, generated_directory = p.output / "build", p.output / "generated"
            build_directory.mkdir(mode=0o700)
            generated_directory.mkdir(mode=0o700)
            generator = build_directory / "language-docs"
            reference = generated_directory / "actions-reference.md"
            c.require(not generator.exists() and not generator.is_symlink() and
                      not reference.exists() and not reference.is_symlink(), "FRESH_GENERATOR_AND_REFERENCE_OUTPUTS")
            commands = [[go, "build", "-o", str(generator), "."],
                        [str(generator), str(reference)],
                        [str(generator), "--check", str(reference)]]
            command_cwd = p.source / "tools/language-docs"
            owned.original(p.output / "intent.original.json", {
                "commands": commands, "cwd": str(command_cwd), "environment": p.env,
                "source": c.SOURCE, "tree": c.TREE, "profile": contract["profile"],
                "argvAuthority": contract["argvAuthority"], "pathBindingsOnly": True,
                "buildCount": 1, "sourceWrites": False, "testsOrModels": False})
            _, stdout, stderr = p.run("build-generator", commands[0], 600, cwd=command_cwd)
            c.require(not stdout.read_bytes() and not stderr.read_bytes(), "GENERATOR_BUILD_ORIGINAL_STREAMS_EMPTY")
            generator_before = p.stable(generator)
            c.require(generator_before["bytes"] > 0 and generator_before["mode"] & 0o111,
                      "ACTUAL_BUILT_EXECUTABLE_GENERATOR")
            _, stdout, stderr = p.run("generate-reference", commands[1], 180, cwd=command_cwd)
            c.require(not stderr.read_bytes() and stdout.read_bytes() ==
                      ("Generated %s successfully (505 actions).\n" % reference).encode(),
                      "ORIGINAL_GENERATOR_SUCCESS_STREAM")
            reference_before = p.stable(reference, 8 * 1024**2)
            raw = reference.read_bytes()
            c.require(len(raw) == reference_before["bytes"] and c.sha(raw) == reference_before["sha256"],
                      "COMPLETE_GENERATED_REFERENCE_BYTES")
            metadata = generated_metadata(raw, c.require)
            owned.original(p.output / "generated-reference-before-check.original.json", {
                "path": str(reference), **reference_before, **metadata})
            _, stdout, stderr = p.run("check-generated-reference", commands[2], 180, cwd=command_cwd)
            c.require(not stderr.read_bytes() and stdout.read_bytes() ==
                      ("Verified complete reference %s (505 native definitions; 17 compiler macros).\n" % reference).encode(),
                      "ORIGINAL_COMPLETE_REFERENCE_CHECK_SUCCESS_STREAM")
            c.require(p.stable(reference, 8 * 1024**2) == reference_before,
                      "ORIGINAL_CHECK_IS_READ_ONLY_FOR_ENTIRE_GENERATED_REFERENCE")
            c.require(p.stable(generator) == generator_before, "SAME_BUILT_GENERATOR_FOR_GENERATE_AND_CHECK")
            result["generatedReference"] = {"path": str(reference), **reference_before, **metadata}
            result["builtGenerator"] = {"path": str(generator), **generator_before}
            result["generationComplete"] = True
        except BaseException as error:
            result["failures"].append({"stage": "generation", "type": type(error).__name__,
                                       "message": str(error), "traceback": traceback.format_exc()})
        finally:
            with budget.finalizing():
                try:
                    after, controller_after = p.source_pair(finalizing=True)
                    owned.original(p.output / "source-after.original.json", after)
                    owned.original(p.output / "controller-after.original.json", controller_after)
                    c.require(before == after and controller_before == controller_after,
                              "EXACT_COMPLETE_SOURCE_AND_CONTROLLER_CLOSURE")
                    result["sourceUnchanged"] = True
                    if handoff is not None:
                        result["dependencyCacheAfter"] = dependency.verify_cache_unchanged(handoff, budget, p.monitor)
                        c.require(go_before == p.stable(Path(handoff["goExecutable"])), "PINNED_GO_BYTES_AND_MODE_UNCHANGED")
                    if generator_before is not None:
                        c.require(p.stable(generator) == generator_before, "BUILT_GENERATOR_CLOSING_BYTES_UNCHANGED")
                    if reference_before is not None:
                        c.require(p.stable(reference, 8 * 1024**2) == reference_before,
                                  "COMPLETE_GENERATED_REFERENCE_CLOSING_BYTES_UNCHANGED")
                    p.monitor()
                except BaseException as error:
                    result["failures"].append({"stage": "closure", "type": type(error).__name__, "message": str(error)})
                if result.get("generationComplete") and result.get("sourceUnchanged") and not result["failures"]:
                    c.require(len(p.processes) == 22, "EXACT_TWENTYTWO_GENERATOR_AND_SOURCE_GROUPS")
                    result["status"] = "PASS_ACTUAL_SOURCE_BOUND_REFERENCE_GENERATED_AND_CHECKED_ONLY"
                return p.terminal(result)


if __name__ == "__main__":
    raise SystemExit(main())
