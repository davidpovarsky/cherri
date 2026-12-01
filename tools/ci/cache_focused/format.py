"""Nonmutating gofmt observation: original26 plus exact additional repair Go files."""
from pathlib import Path
import importlib.util
import json
import sys
import traceback

sys.dont_write_bytecode = True
COMMON_SHA = 'c282b2161b533f48aa996d0cde11c6847c6567aa76d50c5fd015e5356c9e6395'


def main():
    import hashlib
    path = Path(__file__).resolve(strict=True).with_name("hosted_source.py")
    if hashlib.sha256(path.read_bytes()).hexdigest() != COMMON_SHA:
        raise RuntimeError("EXACT_HOSTED_SOURCE_OWNER")
    spec = importlib.util.spec_from_file_location("cache_format_hosted_source", path)
    c = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(c)
    c.require(len(sys.argv) == 1, "FIXED_FORMAT_OBSERVATION_NO_ARGUMENTS")
    ctx, dependency, owned, contract, authority, inventory = c.context()
    result = {"schema": "cherri-hosted-cache-format-observation/1", "status": "FAILED",
              "source": c.SOURCE, "tree": c.TREE, "sourceParents": list(c.PARENTS),
              "controller": ctx["controllerSHA"], "runId": ctx["runId"], "attempt": 1,
              "failures": [], "startedAt": owned.utc(), "wholeSeconds": 240,
              "cleanupSeconds": 8, "finalReserveSeconds": 60, "childSeconds": 25,
              "sourceWrites": False, "sourceSnapshotScope": "original thirty current candidates plus exact additional repair paths",
              "formattedOutputsApplied": False, "GoBuilds": 0, "GoTests": 0,
              "nativeExecution": False, "fullProjectAcceptance": False}
    with owned.WholeBudget(240, cleanup_seconds=8, final_reserve=60) as budget:
        p = c.Phase(ctx, owned, budget, "-format", 2 * 1024**2 - 65536)
        before = controller_before = None
        try:
            p.retain_authorities()
            original_candidates = sorted(authority["candidateFiles"])
            repair_candidates = sorted(authority["repairFiles"])
            candidates = sorted(original_candidates + repair_candidates)
            go_files = [name for name in candidates if name.endswith(".go")]
            c.require(len(original_candidates) == 30 and
                      sum(name.endswith(".go") for name in original_candidates) == 26 and
                      original_candidates == authority["preservedOriginalCachePaths"] and
                      len(candidates) == len(set(candidates)) == authority["formatSourceFileCount"] and
                      len(go_files) == authority["formatGoFileCount"], "EXACT_ADDITIVE_FORMAT_INPUT_SELECTION")
            before = p.snapshot(p.source, c.SOURCE, c.TREE, selected=candidates)
            controller_before = p.snapshot(p.controller, ctx["controllerSHA"], selected=ctx["controllerFiles"])
            c.require(tuple(p.git(p.source, "source-parents", "show", "-s", "--format=%P", "HEAD").decode().split()) ==
                      c.PARENTS, "EXACT_ORDERED_SOURCE_PARENTS")
            c.require(p.git(p.controller, "controller-parent", "show", "-s", "--format=%P", "HEAD").decode().split() ==
                      [c.SOURCE], "EXACT_ADDITIVE_CONTROLLER_PARENT")
            for name, expected in {**authority["candidateFiles"], **authority["repairFiles"]}.items():
                c.require(all(before["files"][name][key] == expected[key] for key in ("bytes", "sha256", "blob")),
                          "EXACT_CURRENT_REVIEWED_FORMAT_INPUT:" + name)
            owned.original(p.output / "source-before.original.json", before)
            owned.original(p.output / "controller-before.original.json", controller_before)
            go = Path(__import__("shutil").which("go") or "").resolve(strict=True)
            c.require(p.stable(go)["sha256"] == dependency.GO_SHA, "ORIGINAL_PUBLIC_GO_BINARY")
            formatter = go.with_name("gofmt").resolve(strict=True)
            formatter_before = p.stable(formatter)
            c.require(formatter_before["sha256"] == c.GOFMT_SHA, "ORIGINAL_GO12413_GOFMT_BINARY")
            commands = [[str(formatter), option, *go_files] for option in ("-l", "-d")]
            owned.original(p.output / "intent.original.json", {
                "argv": commands, "source": c.SOURCE, "tree": c.TREE, "files": go_files,
                "sourceWrites": False, "originalFormatterProfile": "240/25/8/60; two observed commands instead of one -w",
                "outputMaximumBytes": 2 * 1024**2, "resultReserveBytes": 65536})
            _, listed, errors = p.run("gofmt-list-exact-reviewed-union", commands[0], 25)
            c.require(not errors.read_bytes(), "ORIGINAL_GOFMT_LIST_STDERR_EMPTY")
            listed_names = listed.read_text().splitlines()
            c.require(len(listed_names) == len(set(listed_names)) and set(listed_names) <= set(go_files),
                      "GOFMT_LIST_IS_EXACT_INPUT_SUBSET")
            _, diff, errors = p.run("gofmt-diff-exact-reviewed-union", commands[1], 25)
            c.require(not errors.read_bytes(), "ORIGINAL_GOFMT_DIFF_STDERR_EMPTY")
            patch = diff.read_bytes()
            c.require(bool(patch) == bool(listed_names), "LIST_AND_DIFF_NONEMPTY_AGREE")
            result["formatPatch"] = owned.original(p.output / "formatting.original.patch", patch)
            result["formattingRequiredFiles"] = listed_names
            result["rawSourceAlreadyFormatted"] = not listed_names
            c.require(p.stable(formatter) == formatter_before, "FORMAT_TOOL_UNCHANGED")
            result["formatCommandsComplete"] = True
        except BaseException as error:
            result["failures"].append({"stage": "format-observation", "type": type(error).__name__,
                                       "message": str(error), "traceback": traceback.format_exc()})
        finally:
            with budget.finalizing():
                try:
                    after = p.snapshot(p.source, c.SOURCE, c.TREE, selected=candidates, finalizing=True)
                    controller_after = p.snapshot(p.controller, ctx["controllerSHA"],
                                                  selected=ctx["controllerFiles"], finalizing=True)
                    owned.original(p.output / "source-after.original.json", after)
                    owned.original(p.output / "controller-after.original.json", controller_after)
                    c.require(before == after and controller_before == controller_after,
                              "FORMAT_SOURCE_AND_CONTROLLER_UNCHANGED")
                    result["sourceUnchanged"] = True
                except BaseException as error:
                    result["failures"].append({"stage": "closure", "type": type(error).__name__, "message": str(error)})
                if result.get("formatCommandsComplete") and result.get("sourceUnchanged") and not result["failures"]:
                    c.require(len(p.processes) == 20, "EXACT_TWENTY_FORMAT_OBSERVATION_GROUPS")
                    result["status"] = "PASS_FORMAT_OBSERVATION_SOURCE_UNCHANGED"
                return p.terminal(result)


if __name__ == "__main__":
    raise SystemExit(main())
