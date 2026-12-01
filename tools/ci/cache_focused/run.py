"""Focused pagination native-scope oracle qualification on exact published8da source.

One original-owned Go invocation runs the eleven affected parents and all150
source-derived named outcomes. The original Optional nine-graph retention hook
is outside this cohort; native graph assertions and full frozen-snapshot equality
remain inside the unchanged selected Go test bodies. No model or native execution.
"""
from pathlib import Path
import importlib.util
import json
import re
import sys
import traceback

sys.dont_write_bytecode = True
COMMON_SHA = "5858d91668b0e5a4777704df0e8182ea1dc132fe920b79e04b2714f867a30512"
PACKAGE = "github.com/electrikmilk/cherri"
PACKAGES = ["."]


def main():
    import hashlib
    path = Path(__file__).resolve(strict=True).with_name("hosted_source.py")
    if hashlib.sha256(path.read_bytes()).hexdigest() != COMMON_SHA:
        raise RuntimeError("EXACT_HOSTED_SOURCE_OWNER")
    spec = importlib.util.spec_from_file_location("cache_hosted_source", path)
    c = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(c)
    c.require(len(sys.argv) == 1, "FIXED_CACHE_PRODUCER_NO_ARGUMENTS")
    ctx, dependency, owned, contract, authority, inventory = c.context()
    result = {"schema": "cherri-hosted-pagination-native-scope-eleven/1", "status": "FAILED",
              "source": c.SOURCE, "tree": c.TREE, "sourceParents": list(c.PARENTS),
              "controller": ctx["controllerSHA"], "runId": ctx["runId"], "attempt": 1,
              "failures": [], "goTests": [], "models": [], "startedAt": owned.utc(),
              "wholeSeconds": 900, "compilationInclusiveChildSeconds": 600,
              "goTestSeconds": 180, "modelChildSeconds": 180, "cleanupSeconds": 8,
              "finalReserveSeconds": 60, "graphSteps": 20000, "graphRepeatItems": 1000,
              "sourceSelectionStage": "published-repair-component", "sourceWrites": False, "privateCorpusRead": False,
              "nativeExecution": False, "fullProjectAcceptance": False, "formalAcceptanceGranted": False}
    with owned.WholeBudget(900, cleanup_seconds=8, final_reserve=60) as budget:
        p = c.Phase(ctx, owned, budget, "", 512 * 1024**2)
        before = controller_before = handoff = None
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
            c.require(p.env["GOPROXY"] == p.env["GOSUMDB"] == "off", "OFFLINE_MODULE_TEST_ENVIRONMENT")
            owned.original(p.output / "dependency-handoff.original.json", handoff)
            format_directory = p.output.with_name(c.OUTPUT + "-format")
            format_path = format_directory / "result.original.json"
            format_pin = p.stable(format_path, 65536)
            form = json.loads(format_path.read_bytes())
            c.require(form["schema"] == "cherri-hosted-cache-format-observation/1" and
                      form["status"] == "PASS_FORMAT_OBSERVATION_SOURCE_UNCHANGED" and not form["failures"] and
                      form["source"] == c.SOURCE and form["tree"] == c.TREE and
                      form["controller"] == ctx["controllerSHA"] and form["runId"] == ctx["runId"] and
                      form["attempt"] == 1 and form["sourceUnchanged"] is True and
                      form["formattedOutputsApplied"] is False and form["closedGroups"] == 20,
                      "ACTUAL_SAME_RUN_NONMUTATING_FORMAT_OBSERVATION")
            for row in form["processes"]:
                dependency.complete_process(row)
                for stream in ("stdout", "stderr"):
                    observed = p.stable(format_directory / "commands" / (row["name"] + "." + stream + ".original"))
                    c.require(all(observed[k] == row[stream][k] for k in ("bytes", "sha256")),
                              "FORMAT_ACTUAL_ORIGINAL_STREAM")
            result["formatObservation"] = format_pin
            result["rawSourceAlreadyFormatted"] = form["rawSourceAlreadyFormatted"]
            c.require(inventory["schema"] == "cherri-pagination-native-scope-eleven-selection/1" and
                      inventory["status"] == "BOUND" and
                      inventory["source"] == c.SOURCE and inventory["tree"] == c.TREE and
                      inventory["parentCount"] == 11 and inventory["expectedNamedEventCount"] == 150 and
                      inventory["goCommandCount"] == 1, "EXACT_FOCUSED_ELEVEN_PARENT_QUALIFICATION")
            parents = inventory["rootParents"]
            c.require(len(parents) == len(set(parents)) == 11 and
                      set(parents) == set(inventory["parentFiles"]), "ELEVEN_DISTINCT_ORIGINAL_PARENT_DEFINITIONS")
            for parent in parents:
                relative = inventory["parentFiles"][parent]
                c.require(relative in inventory["originalTestSourceFiles"] and relative in before["files"],
                          "ACTUAL_DEFINING_SOURCE_PRESENT")
                observed = before["files"][relative]
                expected_pin = inventory["originalTestSourceFiles"][relative]
                c.require(all(observed[k] == expected_pin[k] for k in ("bytes", "sha256")) and
                          observed["blob"] == expected_pin["gitBlob"], "EXACT_ORIGINAL_TEST_SOURCE")
                text = (p.source / relative).read_text()
                c.require(not any(line.startswith(("//go:build", "// +build")) for line in text.splitlines()) and
                          len(re.findall(r"^func\s+" + re.escape(parent) + r"\(\s*\w+\s+\*testing\.T\s*\)", text, re.M)) == 1,
                          "ORIGINAL_PARENT_ONCE_WITHOUT_CONDITIONAL_BUILD")
            declarations = {PACKAGE: parents}
            expected = inventory["exactExpectedNamedEvents"]
            c.require(set(expected) == {PACKAGE} and len(expected[PACKAGE]) == len(set(expected[PACKAGE])) == 150 and
                      {name.split("/", 1)[0] for name in expected[PACKAGE]} == set(parents),
                      "ALL150_DECLARED_SOURCE_IDENTITIES")
            owned.original(p.output / "declared-selection.original.json", {
                "packages": declarations, "exactExpectedNamedEvents": expected,
                "inventorySHA256": c.INVENTORY_SHA, "modelsExecuted": 0, "diagnosticOnly": True})
            for name in authority["selectedCurrentRows"]:
                if name.endswith(".go"):
                    for line in (p.source / name).read_text().splitlines():
                        if line.startswith("//go:embed "):
                            patterns = line.removeprefix("//go:embed ").split()
                            c.require(patterns and all(not any(ch in item for ch in ('\"', "'", "`")) for item in patterns),
                                      "EXPLICIT_EMBED_PATTERN_GRAMMAR")
                            for pattern in patterns:
                                matched = list((p.source / name).parent.glob(pattern.removeprefix("all:")))
                                c.require(matched and all(item.is_file() or item.is_dir() for item in matched),
                                          "ALL_ORIGINAL_EMBED_INPUTS_PRESENT")
            go = handoff["goExecutable"]
            _, stdout, stderr = p.run("actual-go-environment", [go, "env", "-json", "GOVERSION", "GOOS", "GOARCH",
                "GOROOT", "GOTOOLDIR", "GOTOOLCHAIN", "GOMODCACHE", "GOCACHE", "GOTMPDIR", "GOMOD", "GOFLAGS"], 30)
            c.require(not stderr.read_bytes(), "GO_ENV_STDERR_EMPTY")
            actual_env = json.loads(stdout.read_bytes())
            c.require(actual_env["GOVERSION"] == "go1.24.13" and actual_env["GOOS"] == "linux" and
                      actual_env["GOARCH"] == "arm64" and actual_env["GOMOD"] == str(p.source / "go.mod") and
                      actual_env["GOFLAGS"] == "-p=1 -mod=readonly", "ORIGINAL_TEST_TOOLCHAIN_AND_ENVIRONMENT")
            result["goEnvironment"] = actual_env
            c.require(inventory["externalGraphHookEnabled"] is False and
                      inventory["modelsExecuted"] == 0, "EXACT_FOCUSED_IN_GO_GRAPH_ASSERTIONS")
            test_filter = "^(?:" + "|".join(re.escape(name) for name in parents) + ")$"
            command = [go, "test", "-json", "-count=1", "-p=1", "-timeout=180s", "-run=" + test_filter, "."]
            owned.original(p.output / "intent.original.json", {
                "commands": [command], "models": [], "environment": p.env, "source": c.SOURCE,
                "tree": c.TREE, "profile": {"whole": 900, "goChild": 600, "goTest": 180,
                    "cleanup": 8, "finalReserve": 60}, "sourceWrites": False,
                "diagnosticOnly": True, "externalGraphHookEnabled": False,
                "graphAssertions": inventory["graphAssertions"]})
            row, stdout, stderr = p.run("focused-eleven-pagination-oracles", command, 600, require_zero=False)
            owned.require_success(row)
            c.require(not stderr.read_bytes(), "ORIGINAL_GO_STDERR_EMPTY")
            result["goTests"].append(contract.parse_go(stdout, declarations, expected, budget))
            result["qualificationComplete"] = True
        except BaseException as error:
            result["failures"].append({"stage": "execution", "type": type(error).__name__,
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
                except BaseException as error:
                    result["failures"].append({"stage": "closure", "type": type(error).__name__, "message": str(error)})
                if result.get("qualificationComplete") and result.get("sourceUnchanged") and not result["failures"]:
                    c.require(len(p.processes) == inventory["successfulOwnedGroupCount"] == 20,
                              "EXACT_TWENTY_FOCUSED_PROCESS_GROUPS")
                    result["status"] = "PASS_FOCUSED_PAGINATION_ELEVEN_ORACLES_ONLY"
                return p.terminal(result)


if __name__ == "__main__":
    raise SystemExit(main())
