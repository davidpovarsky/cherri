"""Dedicated53 source-bound packet export through the qualified hosted467 route.

One original-owned Go invocation runs the new packet parent and all57 source-
derived named outcomes, preserving all53 original T01/FN04/M02 source factories
and full graph oracles. The exact source-owned reader validates each complete
packet and retains original JSON and unsigned bytes. No native execution.
"""
from pathlib import Path
import importlib.util
import json
import re
import sys
import traceback

sys.dont_write_bytecode = True
COMMON_SHA = "f675ba5dad03a3bae734f91a14e43f9fb0522809926a99f4f232de9449ae3156"
PACKAGE = "github.com/electrikmilk/cherri"
PACKAGES = ["."]
PACKET_TOKEN = "11bcc308d1b0888b2ee0f58480b82b37"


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
    result = {"schema": "cherri-hosted-dedicated53-go-packet-export/1", "status": "FAILED",
              "source": c.SOURCE, "tree": c.TREE, "sourceParents": list(c.PARENTS),
              "controller": ctx["controllerSHA"], "runId": ctx["runId"], "attempt": 1,
              "failures": [], "goTests": [], "models": [], "startedAt": owned.utc(),
              "wholeSeconds": 900, "compilationInclusiveChildSeconds": 600,
              "goTestSeconds": 180, "modelChildSeconds": 180, "cleanupSeconds": 8,
              "finalReserveSeconds": 60, "graphSteps": 20000, "graphRepeatItems": 1000,
              "sourceSelectionStage": "published-dedicated53-packet-component", "sourceWrites": False, "privateCorpusRead": False,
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
            c.require(inventory["schema"] == "cherri-dedicated53-go-packet-selection/1" and
                      inventory["status"] == "BOUND" and
                      inventory["source"] == c.SOURCE and inventory["tree"] == c.TREE and
                      inventory["parentCount"] == 1 and inventory["expectedNamedEventCount"] == 57 and
                      inventory["goCommandCount"] == 1, "EXACT_DEDICATED53_PACKET_EXPORT_SELECTION")
            parents = inventory["rootParents"]
            c.require(len(parents) == len(set(parents)) == 1 and parents == ["TestP15Dedicated53NativePackets"] and
                      set(parents) == set(inventory["parentFiles"]), "EXACT_SOURCE_OWNED_PACKET_PARENT_DEFINITION")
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
            c.require(set(expected) == {PACKAGE} and len(expected[PACKAGE]) == len(set(expected[PACKAGE])) == 57 and
                      {name.split("/", 1)[0] for name in expected[PACKAGE]} == set(parents),
                      "ALL57_DECLARED_SOURCE_IDENTITIES")
            owned.original(p.output / "declared-selection.original.json", {
                "packages": declarations, "exactExpectedNamedEvents": expected,
                "inventorySHA256": c.INVENTORY_SHA, "modelsExecuted": 0, "packetExportOnly": True})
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
                      inventory["modelsExecuted"] == 0, "EXACT_ORIGINAL53_IN_GO_GRAPH_ASSERTIONS")
            c.require(type(PACKET_TOKEN) is str and re.fullmatch(r"[0-9a-f]{32}", PACKET_TOKEN) is not None and
                      PACKET_TOKEN != "0" * 32 and inventory["packetToken"] == PACKET_TOKEN,
                      "EXACT_INDEPENDENT_FRESH_PACKET_TOKEN")
            p.env["CHERRI_DEDICATED53_PACKET_TOKEN"] = PACKET_TOKEN
            test_filter = "^" + re.escape(parents[0]) + "$"
            command = [go, "test", "-json", "-count=1", "-timeout=3m", "-run", test_filter, "."]
            owned.original(p.output / "intent.original.json", {
                "commands": [command], "models": [], "environment": p.env, "source": c.SOURCE,
                "tree": c.TREE, "profile": {"whole": 900, "goChild": 600, "goTest": 180,
                    "cleanup": 8, "finalReserve": 60}, "sourceWrites": False,
                "packetExportOnly": True, "externalGraphHookEnabled": False,
                "graphAssertions": inventory["graphAssertions"]})
            row, stdout, stderr = p.run("dedicated53-native-packets", command, 600, require_zero=False)
            owned.require_success(row)
            c.require(not stderr.read_bytes(), "ORIGINAL_GO_STDERR_EMPTY")
            result["goTests"].append(contract.parse_go(stdout, declarations, expected, budget))
            raw_pin = p.stable(stdout, 64 * 1024**2)
            reader_root = p.source / "tools/shortcuts-simulator-qa"
            reader_names = ("native_go_fixture_stream", "native_contract_fixtures",
                            "native_complete_cohort_observation", "dedicated53_packets")
            c.require(set(inventory["packetReaderSourcePins"]) == set(reader_names),
                      "COMPLETE_PACKET_READER_IMPORT_AUTHORITY")
            for module_name in reader_names:
                module_path = reader_root / (module_name + ".py")
                observed = p.stable(module_path)
                expected_pin = inventory["packetReaderSourcePins"][module_name]
                c.require(all(observed[key] == expected_pin[key] for key in ("bytes", "sha256", "blob")),
                          "EXACT_SOURCE_OWNED_PACKET_READER")
            old_path = list(sys.path)
            sys.path.insert(0, str(reader_root))
            try:
                reader = importlib.import_module("dedicated53_packets")
                for module_name in reader_names:
                    loaded = sys.modules[module_name]
                    c.require(Path(loaded.__file__).resolve(strict=True) == reader_root / (module_name + ".py"),
                              "ACTUAL_PACKET_IMPORT_FROM_BOUND_SOURCE")
                checked = reader.parse_packets(stdout.read_bytes(), expected_sha256=raw_pin["sha256"],
                                               packet_token=PACKET_TOKEN)
            finally:
                sys.path[:] = old_path
            c.require(len(checked) == 53 and
                      [item["packet"]["fixtureId"] for item in checked] == inventory["original53CaseIds"],
                      "EXACT_ORIGINAL53_PACKET_ORDER")
            packet_root = p.output / "packet-originals"
            packet_root.mkdir(mode=0o700)
            records, role_count = [], 0
            for index, item in enumerate(checked):
                budget.check()
                folder = packet_root / ("%03d" % index)
                folder.mkdir(mode=0o700)
                originals = {}
                values = {"packet.original.json": item["originalJSON"],
                          "canonical.shortcut.original": item["canonicalUnsigned"],
                          "canonical-source.original": item["canonicalSource"]}
                values.update({role + ".shortcut.original": value["raw"]
                               for role, value in item["workflows"].items()})
                for filename, raw in values.items():
                    owned.original(folder / filename, raw)
                    observed = p.stable(folder / filename, 64 * 1024**2)
                    c.require(observed["bytes"] == len(raw) and observed["sha256"] == c.sha(raw),
                              "PACKET_ORIGINAL_FULL_READBACK")
                    originals[filename] = {"member": str((folder / filename).relative_to(p.output)), **observed}
                role_count += len(item["workflows"])
                records.append({"fixtureId": item["packet"]["fixtureId"],
                                "requirement": item["packet"]["requirement"],
                                "rootRole": item["rootRole"], "goTest": item["goTest"],
                                "goStreamSHA256": item["goStreamSHA256"], "originals": originals,
                                "nativeExecuted": False, "formalAcceptance": False})
                p.monitor()
            c.require(len(records) == 53 and role_count == 80 and
                      {key: sum(record["requirement"] == key for record in records)
                       for key in ("T01", "FN04", "M02")} == {"T01": 23, "FN04": 3, "M02": 27},
                      "EXACT53_CONTRACTS_AND80_PHYSICAL_UNSIGNED_WORKFLOWS")
            packet_index = {"schema": "cherri-dedicated53-hosted-packet-originals/1",
                            "source": c.SOURCE, "tree": c.TREE, "controller": ctx["controllerSHA"],
                            "runId": ctx["runId"], "attempt": 1, "packetToken": PACKET_TOKEN,
                            "originalGoStream": {"member": str(stdout.relative_to(p.output)), **raw_pin},
                            "originalGoParent": parents[0], "requiredNamedGoEvents": 57,
                            "records": records, "packetCount": 53, "unsignedWorkflowCount": role_count,
                            "nativeExecuted": False, "formalAcceptance": False}
            result["packetIndex"] = owned.original(p.output / "packet-index.original.json", packet_index)
            result["packetToken"] = PACKET_TOKEN
            result["packetCount"], result["unsignedWorkflowCount"] = 53, 80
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
                              "EXACT_TWENTY_PACKET_EXPORT_PROCESS_GROUPS")
                    result["status"] = "PASS_DEDICATED53_GO_PACKET_EXPORT_ONLY"
                return p.terminal(result)


if __name__ == "__main__":
    raise SystemExit(main())
