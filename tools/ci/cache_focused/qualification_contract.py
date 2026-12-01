"""Seven exact source-only cache qualification functions; no executable owner."""
from pathlib import Path
import collections, hashlib, json, re, stat

ADMISSION = {"root": 1073741824, "development": 1073741824,
             "shm": 402653184, "memoryAvailable": 3221225472}
LIVE = {"root": 805306368, "development": 805306368,
        "shm": 201326592, "memoryAvailable": 2147483648}
ENVIRONMENT = {"GOMAXPROCS": "1", "GOFLAGS": "-p=1 -mod=readonly", "GOMEMLIMIT": "1GiB"}
PROFILE = {"schema": "cherri-new-cache-focused-qualification-profile/1",
           "wholeSeconds": 900, "compilationInclusiveChildSeconds": 600,
           "goTestSeconds": 180, "modelChildSeconds": 180,
           "cleanupSeconds": 8, "finalReserveSeconds": 60,
           "admission": ADMISSION, "liveFloors": LIVE,
           "resourceEnvironment": ENVIRONMENT,
           "sourceAllocationMaximumBytes": 32 * 1024**2,
           "retainedEvidenceMaximumBytes": 512 * 1024**2,
           "singleGraphMaximumBytes": 64 * 1024**2,
           "singleGoStreamMaximumBytes": 64 * 1024**2,
           "evidenceCeilingIsNotAFreeSpaceGuarantee": True,
           "graphStepsUnchanged": 20000, "graphRepeatItemsUnchanged": 1000,
           "nativeExecution": False, "fullProjectAcceptance": False}

def require(value, code):
    if not value:
        raise RuntimeError(code)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def safe_relative(value):
    return (type(value) is str and value and not value.startswith("/") and
            all(part not in ("", ".", "..", ".git") for part in value.split("/")) and
            re.fullmatch(r"[A-Za-z0-9_./@+-]+", value) is not None)

def stable(path, budget, cap=64 * 1024**2):
    path = Path(path)
    before = path.lstat()
    require(path.resolve(strict=True) == path and stat.S_ISREG(before.st_mode) and
            before.st_size <= cap, "REGULAR_BOUNDED_EXACT_PATH:" + str(path))
    digest, git_blob = hashlib.sha256(), hashlib.sha1(("blob %d\0" % before.st_size).encode())
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024**2), b""):
            budget.check()
            digest.update(chunk)
            git_blob.update(chunk)
    after = path.lstat()
    require(all(getattr(before, key) == getattr(after, key) for key in
                ("st_dev", "st_ino", "st_mode", "st_uid", "st_gid", "st_size", "st_mtime_ns", "st_ctime_ns")),
            "INPUT_CHANGED_DURING_READ:" + str(path))
    return {"bytes": before.st_size, "sha256": digest.hexdigest(), "gitBlob": git_blob.hexdigest(),
            "mode": "100755" if before.st_mode & 0o111 else "100644"}

def parse_go(path, package_parents, exact_new, budget):
    require(path.stat().st_size <= PROFILE["singleGoStreamMaximumBytes"], "GO_STREAM_BOUND")
    runs, passes, package_passes, failures, event_count = [], [], [], [], 0
    with path.open("rb") as stream:
        for line in stream:
            budget.check()
            require(line.strip(), "NO_EMPTY_GO_JSON_EVENT")
            row = json.loads(line)
            require(type(row) is dict and type(row.get("Action")) is str and
                    row.get("Package") in package_parents, "CLOSED_GO_PACKAGE_EVENT")
            event_count += 1
            action, test = row["Action"], row.get("Test")
            if action in ("fail", "skip", "build-fail"):
                failures.append(row)
            if test:
                require(type(test) is str and test.split("/", 1)[0] in package_parents[row["Package"]],
                        "TEST_OUTSIDE_EXACT_PARENT_SELECTION")
                if action == "run":
                    runs.append((row["Package"], test))
                elif action == "pass":
                    passes.append((row["Package"], test))
            elif action == "pass":
                package_passes.append(row["Package"])
    require(event_count and not failures, "NO_FAILED_OR_SKIPPED_ORIGINAL_GO_EVENT")
    require(len(runs) == len(set(runs)) and len(passes) == len(set(passes)) and
            collections.Counter(runs) == collections.Counter(passes), "ALL_NAMED_RUNS_PASS_EXACTLY_ONCE")
    require(sorted(package_passes) == sorted(package_parents), "ALL_EXPECTED_PACKAGE_TERMINALS")
    require({(p, n) for p, n in runs if "/" not in n} ==
            {(p, n) for p, names in package_parents.items() for n in names}, "COMPLETE_DECLARED_PARENT_COHORT")
    for package, wanted in exact_new.items():
        roots = {name.split("/", 1)[0] for name in wanted}
        actual = {name for p, name in passes if p == package and name.split("/", 1)[0] in roots}
        require(actual == set(wanted), "EXACT_NEW_PARENT_AND_CHILD_IDENTITIES")
    return {"events": event_count, "started": sorted(runs), "passed": sorted(passes),
            "packages": sorted(package_passes), "failed": 0, "skipped": 0,
            "stdout": stable(path, budget)}

def graph_inventory(directory, allowed, budget):
    out = {}
    for path in sorted(directory.iterdir()):
        require(path.suffix == ".json", "ONLY_ORIGINAL_EXPORTED_GRAPH_FILES")
        pin = stable(path, budget, PROFILE["singleGraphMaximumBytes"])
        record = json.loads(path.read_bytes())
        name = record.get("test")
        require(name in allowed and name not in out and type(record.get("source")) is str and
                type(record.get("legacy")) is bool and record.get("profile") in ("debug", "release"),
                "GRAPH_JOINS_ACTUAL_GO_CASE_AND_SOURCE")
        require(path.name == name.replace("/", "_").replace("\\", "_") + ".json", "ORIGINAL_GRAPH_FILENAME")
        out[name] = {"path": path.name, **pin, "error": record.get("error"),
                     "sourceSHA256": sha(record["source"].encode()), "legacy": record["legacy"],
                     "profile": record["profile"]}
    require(out, "ORIGINAL_GRAPH_EXPORTS_PRESENT")
    return out

def model_result(name, path, graph_rows, source_rows, budget):
    pin = stable(path, budget, 32 * 1024**2)
    result = json.loads(path.read_bytes())
    require(result.get("status") == "PASS" and not result.get("failures"), "ACTUAL_MODEL_RESULT_PASS:" + name)
    carrier = {name: source_rows["docs/apple-runtime/macos-27/" + name]["sha256"]
               for name in ("parameter-encodings.json", "encoding-table.json")}
    if name == "verify_cache_complex_graphs.py":
        expected = {test for test in graph_rows if test.startswith((
            "TestP15CacheComplexPersistentGraphs/", "TestP15CacheComplexZeroTTLGraphs/",
            "TestP15CacheComplexGlobalNamespace", "TestP15CacheComplexCapturedWrites/"))}
        require(expected and len(result["modes"]) == 3 and result["graphs"] == len(expected) and
                result["model_runs"] == 3 * len(expected), "COMPLETE_ORIGINAL_COMPLEX_MODEL_COHORT")
        counts = collections.Counter(row["test"] for row in result["checks"])
        require(counts == collections.Counter({test: 3 for test in expected}), "EVERY_COMPLEX_GRAPH_ALL_THREE_MODES")
        for row in result["checks"]:
            require(row["graph_sha256"] == graph_rows[row["test"]]["sha256"], "COMPLEX_MODEL_ORIGINAL_GRAPH_PIN")
        require(result["native_carrier_metadata_sha256"] == carrier, "ORIGINAL_MODEL_CARRIER_AUTHORITY")
    elif name == "verify_cache_complex_faults.py":
        require(len(result["mutations"]) == 20 and all(row["status"] == "REJECTED" for row in result["mutations"]),
                "ALL_TWENTY_ORIGINAL_CAUSAL_MUTATIONS_REJECTED")
        require(len({row["fault"] for row in result["mutations"]}) == 20 and result["controls"], "DISTINCT_CAUSAL_CONTROLS")
        for row in result["controls"]:
            test = "TestP15CacheComplexPersistentGraphs/" + row["case"] + "/debug"
            require(row["graph_sha256"] == graph_rows[test]["sha256"], "CAUSAL_CONTROL_ORIGINAL_GRAPH")
    else:
        require(name == "verify_cache_presence_graphs.py" and result["graphs"] == 52 and
                result["modelRuns"] == 156 and result["nativeRuntimeExecuted"] is False,
                "EXACT_NEW_PRESENCE_MODEL_SCOPE")
        counts = collections.Counter(row["test"] for row in result["checks"])
        require(len(counts) == 52 and set(counts.values()) == {3}, "EVERY_PRESENCE_GRAPH_ALL_THREE_MODES")
        for row in result["checks"]:
            require(row["graphSHA256"] == graph_rows[row["test"]]["sha256"], "PRESENCE_MODEL_ORIGINAL_GRAPH_PIN")
        wanted = {"payload_present_flag_lost", "required_cell_field_lost", "eager_hit_body"} | {
            "snapshot_late_" + label + "_ttl=" + str(ttl) for label in ("payload", "presence") for ttl in (0, 300)}
        require({row["name"] for row in result["causalFaults"]} == wanted and
                len(result["causalFaults"]) == 7 and all(row["rejected"] is True for row in result["causalFaults"]),
                "ALL_SEVEN_NEW_CAUSAL_MUTATIONS_REJECTED")
        require(result["nativeCarrierMetadataSHA256"] == carrier, "NEW_MODEL_CARRIER_AUTHORITY")
    return {"script": name, "result": pin, "status": "PASS", "nativeExecution": False}


def selector_graph_inventory(directory, allowed, inventory, budget):
    """Additional original products; preserve the old cache inventory contract."""
    rows = {}
    for path in sorted(directory.iterdir()):
        require(path.suffix == ".json", "ONLY_ORIGINAL_EXPORTED_SELECTOR_GRAPH_FILES")
        pin = stable(path, budget, 8 * 1024**2)
        raw = path.read_bytes()
        require(len(raw) == pin["bytes"] and sha(raw) == pin["sha256"],
                "SELECTOR_GRAPH_BYTES_UNCHANGED_AFTER_STABLE_READ")
        record = json.loads(raw)
        require(type(record) is dict, "SELECTOR_GRAPH_RECORD_OBJECT")
        name = record.get("test")
        require(name in allowed and name not in rows and type(record.get("source")) is str and
                type(record.get("legacy")) is bool and record.get("profile") in ("debug", "release"),
                "GRAPH_JOINS_ACTUAL_GO_CASE_AND_SOURCE")
        # p15TypedSelectorCompile deliberately uses a distinct filename codec.
        require(path.name == name.replace("/", "__").replace("=", "-") + ".json",
                "ORIGINAL_SELECTOR_GRAPH_FILENAME")
        rows[name] = {"path": path.name, **pin, "error": record.get("error"),
                      "sourceSHA256": sha(record["source"].encode()), "legacy": record["legacy"],
                      "profile": record["profile"]}
    require(rows, "ORIGINAL_SELECTOR_GRAPH_EXPORTS_PRESENT")
    limits = inventory["paginationRecordingCaps"]
    require(limits == {"singleGraphBytes": 8 * 1024**2, "totalGraphBytes": 64 * 1024**2},
            "EXACT_SELECTOR_RECORDING_LIMITS")
    require(all(row["bytes"] <= limits["singleGraphBytes"] for row in rows.values()) and
            sum(row["bytes"] for row in rows.values()) <= limits["totalGraphBytes"],
            "ALL_SELECTOR_EXPORTS_WITHIN_ORIGINAL_NEW_MODEL_CAPS")
    wanted = inventory["paginationGraphRecords"]
    require(len(wanted) == len(set(wanted)) == 151 and set(wanted) <= set(rows),
            "COMPLETE_AUTHORED151_SELECTOR_GRAPH_SELECTION")
    return rows


def current_model_result(name, path, graph_rows, source_rows, inventory, budget):
    """Preserve all three old validators; authenticate the explicit additions."""
    if name != "verify_paginate_selector_graphs.py":
        original = model_result(name, path, graph_rows, source_rows, budget)
        if name == "verify_cache_presence_graphs.py":
            result = json.loads(path.read_bytes())
            faults = result["legacyCausalFaults"]
            expected = {(row["test"], row["name"]) for row in inventory["legacyPresenceCausalFaults"]}
            require(len(expected) == len(faults) == 46 and
                    {(row["test"], row["name"]) for row in faults} == expected,
                    "ALL46_ADDITIVE_LEGACY_PRESENCE_CAUSAL_IDENTITIES")
            for row in faults:
                require(row["graphSHA256"] == graph_rows[row["test"]]["sha256"] and
                        row["originalPositivePassed"] is True and row["nativeCarriersAndReferencesPreserved"] is True and
                        row["rejected"] is True, "SOURCE_BOUND_POSITIVE_BEFORE_EACH_LEGACY_FAULT")
            require(stable(path, budget, 32 * 1024**2) == original["result"], "MODEL_STREAM_UNCHANGED_DURING_ADDITIONAL_INTAKE")
        return original
    pin = stable(path, budget, 32 * 1024**2)
    result = json.loads(path.read_bytes())
    wanted = inventory["paginationGraphRecords"]
    modes = inventory["paginationModelModes"]
    require(result["status"] == "PASS_MODEL" and result["failures"] == [] and
            result["graphs"] == len(wanted) == 151 and result["modelRuns"] == 604 and
            result["nativeRuntimeExecuted"] is False and result["networkRequests"] == 0,
            "EXACT151_BY4_SELECTOR_MODEL_SCOPE")
    canonical = lambda mode: json.dumps(mode, sort_keys=True, separators=(",", ":"))
    require(len(modes) == len({canonical(mode) for mode in modes}) == 4,
            "FOUR_DISTINCT_DECLARED_SELECTOR_MODEL_CONFIGURATIONS")
    expected = {(test, canonical(mode)) for test in wanted for mode in modes}
    observed = [(row["test"], canonical(row["mode"])) for row in result["checks"]]
    require(len(observed) == len(set(observed)) == 604 and set(observed) == expected,
            "EVERY_ORIGINAL_SELECTOR_GRAPH_EACH_MODEL_CONFIGURATION_ONCE")
    for row in result["checks"]:
        require(row["graphSHA256"] == graph_rows[row["test"]]["sha256"] and row["checks"],
                "SELECTOR_MODEL_COMPLETE_ORIGINAL_GRAPH_AND_OBSERVATIONS")
    faults = result["causalFaults"]
    expected_faults = {(row["name"], row["legacy"]) for row in inventory["paginationCausalFaults"]}
    require(len(faults) == len(expected_faults) == 14 and
            {(row["name"], row["legacy"]) for row in faults} == expected_faults and
            all(row["rejected"] is True for row in faults), "ALL14_ORIGINAL_SELECTOR_CAUSAL_FAULTS_REJECTED")
    carrier = {item: source_rows["docs/apple-runtime/macos-27/" + item]["sha256"]
               for item in ("parameter-encodings.json", "encoding-table.json")}
    require(result["nativeCarrierMetadataSHA256"] == carrier, "EXACT_ORIGINAL_SELECTOR_CARRIER_AUTHORITY")
    return {"script": name, "result": pin, "status": "PASS_MODEL", "graphs": 151, "modelRuns": 604,
            "causalFaults": 14, "nativeExecution": False}
