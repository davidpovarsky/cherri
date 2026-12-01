"""NEW Linux transport of the original exact cache cohort and graph contracts.

The source will be an exact published repair component.  Nonmutating
formatting observations remain retained separately.  No historical Oracle materialization, formatter
receipt, source acceptance, private corpus, or native execution is asserted.
"""
from pathlib import Path
import importlib.util
import json
import re
import sys
import traceback

sys.dont_write_bytecode = True
COMMON_SHA = 'c282b2161b533f48aa996d0cde11c6847c6567aa76d50c5fd015e5356c9e6395'
PACKAGE = "github.com/electrikmilk/cherri"
PACKAGES = ["./internal/language/backend", "./internal/language/schema",
            "./internal/language/analysis", "./internal/language/lower", "./internal/language/types"]
MODELS = ["verify_cache_complex_graphs.py", "verify_cache_complex_faults.py", "verify_cache_presence_graphs.py",
          "verify_paginate_selector_graphs.py"]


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
    result = {"schema": "cherri-hosted-pagination155-focused-go-models/1", "status": "FAILED",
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
        before = controller_before = graph_before = selector_before = handoff = None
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
            c.require(inventory["status"] == "BOUND" and inventory["source"] == c.SOURCE and
                      inventory["tree"] == c.TREE and inventory["newParentCount"] == 13 and
                      inventory["newNamedEventCount"] == 133 and inventory["languagePackages"] == PACKAGES and
                      inventory["expectedNewModelGraphs"] == 52 and inventory["expectedNewModelModes"] == 3,
                      "EXACT_ORIGINAL_CACHE_SELECTION_AND_CURRENT_BINDING")
            preserved = inventory["preservedOriginalRootParents"]
            added = inventory["repairAddedRootParents"]
            parents = inventory["rootParents"]
            prior95 = inventory["preservedActual95RootParents"]
            pagination_added = inventory["paginationAddedRootParents"]
            prior141 = inventory["preservedActual141RootParents"]
            legacy_added = inventory["legacyAddedRootParents"]
            prior145 = inventory["preservedActual145RootParents"]
            delimiter_added = inventory["delimiterAddedRootParents"]
            numeric_added = inventory["numericAddedRootParents"]
            prior150 = inventory["preservedActual150RootParents"]
            carrier_added = inventory["carrierAddedRootParents"]
            prior152 = inventory["preservedActual152RootParents"]
            loop_context_added = inventory["loopContextAddedRootParents"]
            c.require(len(preserved) == len(set(preserved)) == 80 and
                      len(added) == len(set(added)) and not set(preserved).intersection(added) and
                      set(inventory["knownRequiredAddedRootParents"]) <= set(added) and
                      set(inventory["pendingDocsOracleParents"]) <= set(added) and
                      prior95 == sorted(preserved + added) and len(prior95) == 95 and
                      len(pagination_added) == len(set(pagination_added)) == 46 and
                      not set(prior95).intersection(pagination_added) and
                      prior141 == sorted(prior95 + pagination_added) and len(prior141) == 141 and
                      len(legacy_added) == len(set(legacy_added)) == 4 and
                      legacy_added == sorted(inventory["legacyNewRootParents"] + inventory["legacyBoundaryRootParents"]) and
                      not set(prior141).intersection(legacy_added) and
                      prior145 == sorted(prior141 + legacy_added) and len(prior145) == 145 and
                      len(delimiter_added) == len(set(delimiter_added)) == 2 and
                      len(numeric_added) == len(set(numeric_added)) == 3 and
                      not set(delimiter_added).intersection(numeric_added) and
                      not set(prior145).intersection(delimiter_added + numeric_added) and
                      prior150 == sorted(prior145 + delimiter_added + numeric_added) and len(prior150) == 150 and
                      len(carrier_added) == len(set(carrier_added)) == 2 and
                      carrier_added == ["TestP15CacheScalarNativeTextCarriers",
                                        "TestP15PaginateMarkerNativeParameterCarriers"] and
                      not set(prior150).intersection(carrier_added) and
                      prior152 == sorted(prior150 + carrier_added) and len(prior152) == 152 and
                      len(loop_context_added) == len(set(loop_context_added)) == 3 and
                      loop_context_added == ["TestP15AuthoredMixedRepeatAliases",
                                             "TestP15CacheRepeatContextGraphs",
                                             "TestP15PaginateRepeatContextGraphs"] and
                      not set(prior152).intersection(loop_context_added) and
                      parents == sorted(prior152 + loop_context_added) and len(parents) == 155,
                      "EXACT_PRESERVED152_AND_ADDITIVE3_ROOT_PARENT_UNION")
            selector = "^(" + "|".join(parents) + ")$"
            c.require(selector == inventory["rootSelector"] and len(set(parents)) == inventory["rootParentCount"],
                      "ALL_ORIGINAL_EIGHTY_AND_REVIEWED_REPAIR_ROOT_PARENTS")
            declarations = {PACKAGE: parents}
            root_names = []
            for test in p.source.glob("*_test.go"):
                root_names.extend(re.findall(r"^func\s+(Test[A-Za-z0-9_]+)\(\s*\w+\s+\*testing\.T\s*\)",
                                             test.read_text(), re.M))
            c.require(all(root_names.count(name) == 1 for name in parents), "ALL_SELECTED_ROOT_DECLARATIONS_EXIST_ONCE")
            for package in PACKAGES:
                names = []
                for test in sorted((p.source / package[2:]).glob("*_test.go")):
                    text = test.read_text()
                    c.require(not any(line.startswith(("//go:build", "// +build")) for line in text.splitlines()),
                              "REVIEW_REQUIRED_FOR_CONDITIONAL_TEST_DECLARATIONS")
                    c.require(re.search(r"^func\s+(?:Example|Fuzz)\w*\(", text, re.M) is None,
                              "REVIEW_REQUIRED_FOR_EXAMPLE_OR_FUZZ_COHORT")
                    names.extend(re.findall(r"^func\s+(Test[A-Za-z0-9_]+)\(\s*\w+\s+\*testing\.T\s*\)", text, re.M))
                c.require(names and len(names) == len(set(names)), "COMPLETE_DISTINCT_PACKAGE_TEST_DECLARATIONS")
                declarations[PACKAGE + package[1:]] = sorted(names)
                if package == "./internal/language/types":
                    c.require(sorted(names) == inventory["additionalFullTypesPackageParents"],
                              "COMPLETE_EXISTING_AND_NEW_TYPES_PACKAGE_PARENTS")
            extra_order = inventory["additionalPackageOrder"]
            extra_selection = inventory["additionalPackageSelections"]
            c.require(extra_order == ["./tools/language-docs", "./tools/legacy-parity", "./tools/language-acceptance"] and
                      set(extra_order) == set(extra_selection), "EXACT_ADDITIONAL_PACKAGE_COMMAND_ORDER")
            for package in extra_order:
                selected = extra_selection[package]
                names = []
                for test in sorted((p.source / package[2:]).glob("*_test.go")):
                    text = test.read_text()
                    found = re.findall(r"^func\s+(Test[A-Za-z0-9_]+)\(\s*\w+\s+\*testing\.T\s*\)", text, re.M)
                    if set(found).intersection(selected):
                        c.require(not any(line.startswith(("//go:build", "// +build")) for line in text.splitlines()),
                                  "REVIEW_REQUIRED_FOR_SELECTED_CONDITIONAL_REPAIR_TEST")
                    names.extend(found)
                c.require(selected and len(selected) == len(set(selected)) and
                          all(names.count(name) == 1 for name in selected), "EXACT_ADDITIONAL_PACKAGE_DECLARATIONS")
                declarations[PACKAGE + package[1:]] = selected
            original_new = {}
            for package, selected in declarations.items():
                original_new[package] = [name for name in inventory["newExpectedNamedEvents"]
                                         if name.split("/", 1)[0] in selected]
            c.require(sum(map(len, original_new.values())) == 133, "ALL_THIRTEEN_ORIGINAL_NEW_PARENTS_AND_133_EVENTS")
            repair_events = inventory["repairExpectedNamedEvents"]
            c.require(len(repair_events) == len(set(repair_events)) == inventory["repairNewNamedEventCount"] and
                      set(inventory["knownRepairExpectedNamedEvents"]) <= set(repair_events) and
                      set(inventory["pendingDocsOracleExpectedNamedEvents"]) <= set(repair_events) and
                      all(name.split("/", 1)[0] in added for name in repair_events),
                      "EXACT_ADDITIONAL_REPAIR_NAMED_CONTROLS")
            new = {key: list(value) for key, value in original_new.items()}
            c.require(not set(new[PACKAGE]).intersection(repair_events), "NO_DUPLICATED_NEW_CASE_IDENTITIES")
            new[PACKAGE].extend(repair_events)
            package_repairs = inventory["repairExpectedPackageNamedEvents"]
            c.require(set(package_repairs) == {PACKAGE + "/internal/language/lower"} and
                      set(inventory["rp20ExpectedRootEvents"]) <= set(repair_events) and
                      len(inventory["rp20ExpectedRootEvents"]) == 17,
                      "EXACT_ADDITIVE_RP20_ROOT_AND_PACKAGE_SCOPE")
            for package, events in package_repairs.items():
                c.require(len(events) == len(set(events)) == inventory["repairNewPackageNamedEventCount"] == 11 and
                          all(name.split("/", 1)[0] in declarations[package] for name in events) and
                          not set(events).intersection(new[package]), "EXACT_ELEVEN_RP20_LOWER_NAMED_CONTROLS")
                new[package].extend(events)
            feature_events = inventory["paginationExpectedNamedEvents"]
            c.require(set(feature_events) == {PACKAGE, PACKAGE + "/internal/language/schema", PACKAGE + "/internal/language/types"} and
                      sum(map(len, feature_events.values())) == inventory["paginationNewNamedEventCount"] == 278 and
                      len({(key, event.split("/", 1)[0]) for key, events in feature_events.items() for event in events}) == 18,
                      "EXACT18_PAGINATION_PARENTS_AND278_EVENTS")
            for package, events in feature_events.items():
                c.require(len(events) == len(set(events)) and not set(events).intersection(new[package]) and
                          all(event.split("/", 1)[0] in declarations[package] for event in events),
                          "ALL_ADDITIVE_PAGINATION_NAMED_CASES")
                new[package].extend(events)
            legacy_new = inventory["legacyNewExpectedNamedEvents"]
            legacy_boundary = inventory["legacyBoundaryExpectedNamedEvents"]
            c.require(len(inventory["legacyNewRootParents"]) == 2 and
                      len(legacy_new) == len(set(legacy_new)) == inventory["legacyNewNamedEventCount"] == 22 and
                      {event.split("/", 1)[0] for event in legacy_new} == set(inventory["legacyNewRootParents"]) and
                      len(inventory["legacyBoundaryRootParents"]) == 2 and
                      len(legacy_boundary) == len(set(legacy_boundary)) == inventory["legacyBoundaryNamedEventCount"] == 27 and
                      {event.split("/", 1)[0] for event in legacy_boundary} == set(inventory["legacyBoundaryRootParents"]),
                      "EXACT22_NEW_AND27_PRESERVED_LEGACY_BOUNDARY_IDENTITIES")
            c.require(not set(legacy_new).intersection(legacy_boundary) and
                      not set(legacy_new + legacy_boundary).intersection(new[PACKAGE]) and
                      all(event.split("/", 1)[0] in parents for event in legacy_new + legacy_boundary),
                      "ALL49_ADDITIVE_ROOT_IDENTITIES_WITHOUT_OLD_COHORT_REPLACEMENT")
            new[PACKAGE].extend(legacy_new + legacy_boundary)
            optional_events = inventory["optionalLayoutExpectedNamedEvents"]
            types_package = PACKAGE + "/internal/language/types"
            c.require(set(optional_events) == {types_package} and
                      inventory["optionalLayoutNewParentCount"] == 1 and
                      len(optional_events[types_package]) == len(set(optional_events[types_package])) ==
                      inventory["optionalLayoutNewNamedEventCount"] == 15 and
                      {event.split("/", 1)[0] for event in optional_events[types_package]} ==
                      {"TestValueCellLayoutPreservesLogicalOptionalUnknown"} and
                      all(event.split("/", 1)[0] in declarations[types_package] for event in optional_events[types_package]) and
                      not set(optional_events[types_package]).intersection(new[types_package]),
                      "EXACT15_OPTIONAL_LAYOUT_PACKAGE_IDENTITIES")
            new[types_package].extend(optional_events[types_package])
            delimiter_events = inventory["delimiterExpectedNamedEvents"]
            numeric_events = inventory["numericExpectedNamedEvents"]
            c.require(len(delimiter_events) == len(set(delimiter_events)) == 38 and
                      {event.split("/", 1)[0] for event in delimiter_events} == set(delimiter_added) and
                      len(numeric_events) == len(set(numeric_events)) == 35 and
                      {event.split("/", 1)[0] for event in numeric_events} == set(numeric_added) and
                      not set(delimiter_events).intersection(numeric_events) and
                      not set(delimiter_events + numeric_events).intersection(new[PACKAGE]) and
                      all(event.split("/", 1)[0] in parents for event in delimiter_events + numeric_events),
                      "EXACT38_DELIMITER_AND35_NUMERIC_ADDITIVE_IDENTITIES")
            new[PACKAGE].extend(delimiter_events + numeric_events)
            carrier_events = inventory["carrierExpectedNamedEvents"]
            c.require(len(carrier_events) == len(set(carrier_events)) == 58 and
                      inventory["carrierNewParentCount"] == 2 and inventory["carrierNewNamedEventCount"] == 58 and
                      {event.split("/", 1)[0] for event in carrier_events} == set(carrier_added) and
                      not set(carrier_events).intersection(new[PACKAGE]) and
                      all(event.split("/", 1)[0] in parents for event in carrier_events),
                      "EXACT58_ADDITIVE_NATIVE_TEXT_CARRIER_IDENTITIES")
            new[PACKAGE].extend(carrier_events)
            loop_context_events = inventory["loopContextExpectedNamedEvents"]
            loop_context_counts = {parent: sum(event.split("/", 1)[0] == parent for event in loop_context_events)
                                   for parent in loop_context_added}
            c.require(len(loop_context_events) == len(set(loop_context_events)) == 179 and
                      inventory["loopContextNewParentCount"] == 3 and
                      inventory["loopContextNewNamedEventCount"] == 179 and
                      loop_context_counts == inventory["loopContextNamedEventCounts"] ==
                      {"TestP15AuthoredMixedRepeatAliases": 41,
                       "TestP15CacheRepeatContextGraphs": 57,
                       "TestP15PaginateRepeatContextGraphs": 81} and
                      {event.split("/", 1)[0] for event in loop_context_events} == set(loop_context_added) and
                      not set(loop_context_events).intersection(new[PACKAGE]) and
                      all(event.split("/", 1)[0] in parents for event in loop_context_events),
                      "EXACT179_ADDITIVE_CACHE_PAGINATOR_AND_AUTHORED_LOOP_IDENTITIES")
            new[PACKAGE].extend(loop_context_events)
            oracle_events = inventory["paginationOracleExpectedNamedEvents"]
            oracle_parents = inventory["paginationOracleParents"]
            c.require(len(oracle_parents) == len(set(oracle_parents)) == 11 and
                      set(oracle_parents) <= set(parents) and
                      len(oracle_events) == len(set(oracle_events)) == 150 and
                      {event.split("/", 1)[0] for event in oracle_events} == set(oracle_parents) and
                      not set(oracle_events).intersection(new[PACKAGE]) and
                      inventory["paginationOracleNewFaultCount"] == 8,
                      "EXACT150_PAGINATION_ORACLE_IDENTITIES_WITH_EIGHT_ADDITIVE_SCOPE_FAULTS")
            new[PACKAGE].extend(oracle_events)
            docs_package = PACKAGE + "/tools/language-docs"
            c.require(not new[docs_package] and len(inventory["paginationDirectDocsExpectedNamedEvents"]) == 6 and
                      all(event.split("/", 1)[0] in declarations[docs_package]
                          for event in inventory["paginationDirectDocsExpectedNamedEvents"]),
                      "EXACT_OLD_FIVE_DIRECT_DOCS_EVENTS_PLUS_SELECTOR_CASE")
            new[docs_package].extend(inventory["paginationDirectDocsExpectedNamedEvents"])
            owned.original(p.output / "declared-selection.original.json", {
                "packages": declarations, "newEvents": new, "rootOriginalParents": inventory["oldRootParents"],
                "rootSelector": selector, "preservedOriginalEighty": preserved, "repairAddedRootParents": added,
                "preservedActual95": prior95, "paginationAddedRootParents": pagination_added,
                "preservedActual141": prior141, "legacyAddedRootParents": legacy_added,
                "legacyNewEvents": legacy_new, "legacyBoundaryEvents": legacy_boundary,
                "optionalLayoutEvents": optional_events,
                "preservedActual145": prior145, "delimiterAddedRootParents": delimiter_added,
                "numericAddedRootParents": numeric_added, "delimiterEvents": delimiter_events,
                "numericEvents": numeric_events, "preservedActual150": prior150,
                "carrierAddedRootParents": carrier_added, "carrierEvents": carrier_events,
                "preservedActual152": prior152, "loopContextAddedRootParents": loop_context_added,
                "loopContextEvents": loop_context_events, "loopContextNamedEventCounts": loop_context_counts,
                "paginationOracleParents": oracle_parents, "paginationOracleEvents": oracle_events,
                "inventorySHA256": c.INVENTORY_SHA})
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
            graphs = p.output / "graphs"
            graphs.mkdir(mode=0o700)
            p.env["P15_CACHE_TTL_OUT"] = str(graphs)
            selector_graphs = p.output / "selector-graphs"
            selector_graphs.mkdir(mode=0o700)
            p.env["P15_PAGINATE_SELECTOR_OUT"] = str(selector_graphs)
            commands = [[go, "test", "-json", "-count=1", "-p=1", "-timeout=180s", *PACKAGES],
                        [go, "test", "-json", "-count=1", "-p=1", "-timeout=180s", "-run", selector, "."]]
            command_names = ["original-packages", "cache-and-shared-presence"]
            command_selections = [{key: declarations[key] for key in declarations
                                   if key in {PACKAGE + item[1:] for item in PACKAGES}}, {PACKAGE: parents}]
            for package in extra_order:
                extra_selector = "^(" + "|".join(extra_selection[package]) + ")$"
                commands.append([go, "test", "-json", "-count=1", "-p=1", "-timeout=180s",
                                 "-run", extra_selector, package])
                command_names.append("repair-" + package.rsplit("/", 1)[1])
                key = PACKAGE + package[1:]
                command_selections.append({key: declarations[key]})
            c.require(len(commands) == inventory["goCommandCount"] == 5, "EXACT_FIVE_GO_COMMANDS_SAME_WHOLE_BUDGET")
            models = [["/usr/bin/python3", "-B", str(p.source / "tools/p10r15" / name),
                       str(selector_graphs if name == "verify_paginate_selector_graphs.py" else graphs)] for name in MODELS]
            owned.original(p.output / "intent.original.json", {
                "commands": commands, "models": models, "environment": p.env, "source": c.SOURCE,
                "tree": c.TREE, "profile": {"whole": 900, "goChild": 600, "goTest": 180,
                    "modelChild": 180, "cleanup": 8, "finalReserve": 60},
                "modelBounds": {"steps": 20000, "repeatItems": 1000}, "sourceWrites": False})
            allowed = set()
            for command_name, command, packages in zip(command_names, commands, command_selections):
                row, stdout, stderr = p.run(command_name, command, 600, require_zero=False)
                owned.require_success(row)
                c.require(not stderr.read_bytes(), "ORIGINAL_GO_STDERR_EMPTY")
                summary = contract.parse_go(stdout, packages, {key: new[key] for key in packages}, budget)
                result["goTests"].append(summary)
                allowed.update(name for package, name in summary["passed"] if package == PACKAGE)
            graph_before = contract.graph_inventory(graphs, allowed, budget)
            owned.original(p.output / "graph-manifest-before.original.json", graph_before)
            selector_before = contract.selector_graph_inventory(selector_graphs, allowed, inventory, budget)
            owned.original(p.output / "selector-graph-manifest-before.original.json", selector_before)
            for name, command in zip(MODELS, models):
                row, stdout, stderr = p.run(name.removesuffix(".py").replace("_", "-"), command,
                                            180, require_zero=False)
                owned.require_success(row)
                c.require(not stderr.read_bytes(), "MODEL_STDERR_EMPTY")
                selected_graphs = selector_before if name == "verify_paginate_selector_graphs.py" else graph_before
                result["models"].append(contract.current_model_result(name, stdout, selected_graphs,
                                                                      before["files"], inventory, budget))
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
                    if graph_before is not None:
                        graph_after = contract.graph_inventory(p.output / "graphs", set(graph_before), budget)
                        owned.original(p.output / "graph-manifest-after.original.json", graph_after)
                        c.require(graph_after == graph_before, "ALL_ORIGINAL_GRAPH_BYTES_UNCHANGED_BY_MODELS")
                    if selector_before is not None:
                        selector_after = contract.selector_graph_inventory(p.output / "selector-graphs",
                                                                           set(selector_before), inventory, budget)
                        owned.original(p.output / "selector-graph-manifest-after.original.json", selector_after)
                        c.require(selector_after == selector_before, "ALL_SELECTOR_GRAPH_BYTES_UNCHANGED_BY_MODELS")
                    if handoff is not None:
                        result["dependencyCacheAfter"] = dependency.verify_cache_unchanged(handoff, budget, p.monitor)
                except BaseException as error:
                    result["failures"].append({"stage": "closure", "type": type(error).__name__, "message": str(error)})
                if result.get("qualificationComplete") and result.get("sourceUnchanged") and not result["failures"]:
                    c.require(len(p.processes) == inventory["successfulOwnedGroupCount"] == 28,
                              "EXACT_TWENTYEIGHT_QUALIFICATION_GROUPS")
                    result["status"] = "PASS_FOCUSED_PAGINATION155_GO_AND_EMITTED_GRAPH_MODELS_ONLY"
                return p.terminal(result)


if __name__ == "__main__":
    raise SystemExit(main())
