"""Independent current raw505 original intake; no Go or generator invocation.

The recovered ede00 semantic block is retained in full. Its historical source,
host, 595/597 counts and original receipt literals are replaced by actual current
source/controller/prerequisite/process/artifact joins. This is an explicitly new
hosted metadata intake with a 240/8/20 owner borrowed from the recovered canonical
adoption route; it never claims that ede00 had this transport or deadline.
"""
from pathlib import Path
import collections
import datetime
import hashlib
import importlib.util
import json
import os
import re
import stat
import sys
import time

P = Path(__file__).resolve().parent
RUN_SHA256 = '9c7e5a734a1d8ca820d7b2d90eee92bb5966fb380bf31bc8f74b254ca07c65a4'
ORIGINAL_INTAKE_SHA256 = "ede00b320a5b60038f36ca69c8a6f62a9b91f17eada07d27f3d324ea11c5664d"
if (hashlib.sha256((P/"run.py").read_bytes()).hexdigest() != RUN_SHA256 or
    hashlib.sha256((P/"authorities/raw505_intake.original.py").read_bytes()).hexdigest() != ORIGINAL_INTAKE_SHA256):
    raise SystemExit("RAW505_INTAKE_AUTHORITY_CHANGED")
spec = importlib.util.spec_from_file_location("raw505_intake_protocol", P/"run.py")
protocol = importlib.util.module_from_spec(spec)
sys.modules[spec.name] = protocol
spec.loader.exec_module(protocol)
fixed = protocol.fixed


def semantic_reports(owner):
    """Retain original per-entry/dimension predicates with independent current identities."""
    expected, catalog = protocol.catalog_authority(owner)
    total = len(expected)
    canonical_constructs = sum(row["compilerConstruct"] for row in expected.values())
    RUN = fixed.EVIDENCE/"execution"
    PRODUCERS, NAMES = protocol.RAW_PARENTS, protocol.RAW_ARTIFACTS
    checks = {}
    events=[];parse_errors=0
    for line in (RUN/"stdout.jsonl").read_bytes().splitlines():
     if not line.strip():continue
     try:
      row=json.loads(line)
      if type(row) is not dict:raise ValueError()
      events.append(row)
     except (ValueError,UnicodeError):parse_errors+=1
    starts=collections.Counter((x.get("Package"),x["Test"]) for x in events if x.get("Action")=="run" and x.get("Test"))
    ends=collections.Counter((x.get("Package"),x["Test"]) for x in events if x.get("Action") in ("pass","fail","skip") and x.get("Test"))
    case_ends=[x for x in events if x.get("Action") in ("pass","fail","skip") and x.get("Test")]
    packages=[x for x in events if x.get("Action") in ("pass","fail","skip") and not x.get("Test")]
    checks["strictEvents"]=not parse_errors and len(starts)==2 and {x[1] for x in starts}==set(PRODUCERS) and set(starts)==set(ends) and all(v==1 for v in starts.values()) and all(v==1 for v in ends.values()) and len(case_ends)==2 and all(x["Action"]=="pass" for x in case_ends) and len(packages)==1 and packages[0]["Action"]=="pass"
    a=json.loads((RUN/"artifacts"/NAMES[0]).read_bytes());b=json.loads((RUN/"artifacts"/NAMES[1]).read_bytes())
    catalog.validate_execution_catalog(a, expected)
    catalog.require_catalog_identities(b["entries"], expected, "raw parameter contracts", name_key="actionName")
    for field, count in (("totalCatalog", total), ("constructCount", canonical_constructs), ("callableCount", total-canonical_constructs), ("passedCount", total), ("failedCount", 0)):
     catalog.require_catalog_count(b, field, count, "raw parameter contracts")
    ae=a["entries"];be=b["entries"]
    an=[x["name"] for x in ae];bn=[x["actionName"] for x in be]
    checks["twoRawFiles"]=set(p.name for p in (RUN/"artifacts").iterdir())==set(NAMES) and all(stat.S_ISREG((RUN/"artifacts"/n).lstat().st_mode) for n in NAMES)
    checks["twoCanonicalCatalogs"]=len(ae)==len(be)==a["totalCatalogEntries"]==b["totalCatalog"]==total and len(set(an))==len(set(bn))==total and set(an)==set(bn)==set(expected)
    checks["constructIdentities"]=all(type(x["compilerConstruct"]) is bool for x in ae+be) and {x["name"]:x["compilerConstruct"] for x in ae}=={x["actionName"]:x["compilerConstruct"] for x in be}
    constructs=sum(x["compilerConstruct"] for x in ae)
    checks["constructCounts"]=constructs==a["constructCount"]==b["constructCount"]==canonical_constructs and a["callableCount"]==b["callableCount"]==total-constructs
    mapping={"legacyPassCount":"legacySupported","v2PassCount":"v2Supported","plistIdentifierPassCount":"plistIdentifierVerified","parameterContractPassCount":"parameterContractVerified","decompilePassCount":"decompileSupported","roundTripPassCount":"roundTripVerified","structuralRoundTripCount":"structuralRoundTripPass"}
    counts={k:sum(x[v] is True for x in ae) for k,v in mapping.items()}
    checks["localExecutionCounts"]=all(all(type(x[v]) is bool for x in ae) and counts[k]==a[k]==total for k,v in mapping.items())
    native=dict(collections.Counter(x["nativeSpecimenParityStatus"] for x in ae));runtime=dict(collections.Counter(x["appleRuntimeExecutedStatus"] for x in ae))
    checks["nativeRuntimeScope"]=native=={"NEEDS_EVIDENCE":total} and runtime=={"BLOCKED_DEVICE":total} and a["nativeSpecimenParityCount"]==a["appleRuntimeExecutedCount"]==0
    checks["allParameterContracts"]=b["schemaVersion"]=="2.0.0" and b["allContractsPassed"] is True and b["passedCount"]==sum(x["contractPassed"] is True for x in be)==total and b["failedCount"]==sum(x["contractPassed"] is False for x in be)==0 and all(type(x["contractPassed"]) is bool for x in be)
    dimensions=["requiredParams","missingRequiredRejected","optionalParams","enumValidation","dynamicReference","platformGate"]
    flags=["requiredParamsVerified","missingRequiredRejectedBool","optionalParamsVerified","enumValidationVerified","dynamicReferenceVerified","platformGateVerified"]
    reconstructed=[]
    for name,flag in zip(dimensions,flags):
     statuses=collections.Counter(x[name]["status"] for x in be)
     subkinds=collections.Counter(x[name]["subKind"] for x in be if x[name].get("subKind"))
     summary={"dimension":name,"totalCatalog":total,"constructsExcluded":constructs,
              "eligible":sum(statuses.get(k,0) for k in ("PASS","FAIL","NOT_TESTED","BLOCKED_MISSING_EVIDENCE")),
              "tested":statuses.get("PASS",0)+statuses.get("FAIL",0),"pass":statuses.get("PASS",0),"fail":statuses.get("FAIL",0),
              "notApplicable":statuses.get("NOT_APPLICABLE",0),"notTested":statuses.get("NOT_TESTED",0),
              "blocked":statuses.get("BLOCKED_MISSING_EVIDENCE",0),"subKindBreakdown":dict(subkinds)}
     reconstructed.append(summary)
     checks["dimension_"+name]=set(statuses)<= {"PASS","NOT_APPLICABLE"} and sum(statuses.values())==total and all(type(x[flag]) is bool and x[flag]==(x[name]["status"]=="PASS") for x in be) and all(not x["compilerConstruct"] or (x[name]["status"]=="NOT_APPLICABLE" and x[name]["subKind"]=="COMPILER_CONSTRUCT") for x in be)
    checks["sixDimensionsReconstructed"]=reconstructed==a["parameterDimensionSummaries"]==b["dimensionSummaries"] and len(reconstructed)==6
    fixed.require(all(checks.values()), "RAW505_ORIGINAL_ENTRY_OR_DIMENSION_PREDICATE")
    return {"checks": checks, "eventCount": len(events), "parentCount": len(starts),
            "parents": [{"test": x["Test"], "action": x["Action"], "elapsed": x.get("Elapsed")}
                        for x in case_ends], "localCounts": counts, "constructCount": constructs,
            "catalogAuthority": dict(protocol.CATALOG_AUTHORITY), "catalogEntries": total,
            "callableCount": total-constructs, "parameterPassed": b["passedCount"],
            "parameterFailed": b["failedCount"], "parameterDimensions": reconstructed,
            "nativeStatusCounts": native, "runtimeStatusCounts": runtime,
            "nativeRuntimeAcceptanceGranted": False}



def main():
    fixed.require(len(sys.argv) == 1, "RAW505_INTAKE_FIXED_ROUTE")
    with fixed.owned.WholeBudget(240, cleanup_seconds=8, final_reserve=20) as budget:
        output = fixed.EVIDENCE/"intake"
        output.mkdir(mode=0o700)
        owner = fixed.SourceOwner({"worktree": str(fixed.WORKTREE)}, output, budget)
        seen, checks, failures = {}, [], []
        source_before = source_after = controller_before = controller_after = None
        semantics = observed = None
        artifacts, processes = {}, {}
        def need(ok, name):
            budget.check()
            checks.append({"check": name, "passed": bool(ok)})
            fixed.require(ok, name)
        def identity(info):
            return (info.st_dev, info.st_ino, info.st_mode, info.st_uid, info.st_gid,
                    info.st_nlink, info.st_size, info.st_mtime_ns, info.st_ctime_ns)
        def read(path, maximum=64*1024*1024):
            budget.check()
            path = Path(path)
            need(path.is_absolute() and path.resolve(strict=True) == path and
                 path.is_relative_to(fixed.EVIDENCE) and not path.is_relative_to(output),
                 "ORIGINAL_INPUT_NAMESPACE")
            before = path.lstat()
            need(stat.S_ISREG(before.st_mode) and not path.is_symlink() and
                 0 <= before.st_size <= maximum, "BOUNDED_ORIGINAL_REGULAR_FILE")
            data = owner.read(path)
            after = path.lstat()
            need(identity(before) == identity(after) and len(data) == before.st_size,
                 "STABLE_ORIGINAL_INPUT")
            pin = {"path": str(path), "bytes": len(data), "sha256": fixed.sha(data),
                   "identity": identity(after)}
            if str(path) in seen:
                need(seen[str(path)] == pin, "ORIGINAL_INPUT_CHANGED")
            else:
                need(len(seen) < 2048 and sum(x["bytes"] for x in seen.values())+len(data) <= 256*1024*1024,
                     "ORIGINAL_INPUT_TOTAL_BOUND")
                seen[str(path)] = pin
            return data
        def parsed(path):
            return json.loads(read(path))
        def group_originals(directory, whole):
            paths = sorted((directory/"commands").iterdir())
            rows, names = [], set()
            for path in paths:
                need(path.is_file() and not path.is_symlink(), "COMMAND_MEMBER_KIND")
            for path in sorted((directory/"commands").glob("*.process.original.json")):
                row = parsed(path)
                name = row["name"]
                need(re.fullmatch(r"[0-9]{3}-[a-z0-9-]+", name) is not None and
                     name not in names and path.name == name+".process.original.json", "ORIGINAL_PROCESS_NAME")
                names.add(name)
                need(row["status"] == "PASS" and row["exitCode"] == 0 and row["error"] is None and
                     row["timedOut"] is False and row["cancelled"] is False and
                     row["cancelSignal"] is None and row["wholeDeadlineExceeded"] is False,
                     "ORIGINAL_PROCESS_SUCCESS:"+name)
                need(type(row["pid"]) is int and row["pid"] > 0 and
                     row["pid"] == row["pgid"] == row["sid"], "ORIGINAL_PRIVATE_SESSION:"+name)
                cleanup = row["cleanup"]
                need(cleanup["parentReaped"] is True and cleanup["noLiveGroupMembers"] is True and
                     cleanup["errors"] == [] and cleanup["signals"] == [] and
                     cleanup["after"]["state"] in ("ABSENT", "ZOMBIE_ONLY") and
                     cleanup["after"]["live"] is False, "ORIGINAL_PROCESS_CLOSURE:"+name)
                start = parsed(directory/"commands"/(name+".start.original.json"))
                need(start["ownershipVerified"] is True and start["status"] == "FAILED" and
                     start["exitCode"] is None and all(start[k] == row[k] for k in
                        ("name", "argv", "startedAt", "pid", "pgid", "sid", "commandSeconds",
                         "wholeOwnerSeconds", "effectiveCommandSeconds")), "ORIGINAL_START_JOIN:"+name)
                for key in ("startedAt", "finishedAt"):
                    need(type(row[key]) is str and re.fullmatch(
                        r"[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\.[0-9]{6})?\+00:00",
                        row[key]) is not None, "ORIGINAL_UTC_TIME:"+key+":"+name)
                started_at = datetime.datetime.fromisoformat(row["startedAt"])
                finished_at = datetime.datetime.fromisoformat(row["finishedAt"])
                need(started_at <= finished_at, "ORIGINAL_UTC_ORDER:"+name)
                for key in ("commandSeconds", "effectiveCommandSeconds", "elapsedSeconds", "ownerElapsedSeconds"):
                    need(type(row[key]) in (int, float), "ORIGINAL_NUMERIC_TIME:"+key)
                need(row["wholeOwnerSeconds"] == whole and 0 < row["commandSeconds"] <= whole and
                     0 < row["effectiveCommandSeconds"] <= row["commandSeconds"]+row["elapsedSeconds"] and
                     row["effectiveCommandSeconds"] <= whole and
                     0 <= row["elapsedSeconds"] <= row["ownerElapsedSeconds"] < whole,
                     "SOURCE_ORDERED_TIME_BOUNDS:"+name)
                for channel in ("stdout", "stderr"):
                    data = read(directory/"commands"/(name+"."+channel+".original"))
                    need(row[channel] == {"bytes": len(data), "sha256": fixed.sha(data), "complete": True},
                         "COMPLETE_ORIGINAL_STREAM:"+name+":"+channel)
                rows.append(row)
            expected = {name+suffix for name in names for suffix in
                        (".process.original.json", ".start.original.json", ".stdout.original", ".stderr.original")}
            need({p.name for p in paths} == expected and bool(rows), "CLOSED_PROCESS_ORIGINAL_BIJECTION")
            return rows
        fixed.owned.original(output/"intake.original.py", owner.read(Path(__file__)))
        fixed.owned.original(output/"hosted-runtime.original.json", fixed.runtime_identity())
        try:
            E = fixed.EVIDENCE/"execution"
            result_raw = read(E/"result.original.json")
            observed = json.loads(result_raw)
            need(observed["status"] == "PASS" and observed["failures"] == [] and
                 (observed["source"], observed["tree"], observed["branch"]) ==
                 (fixed.SOURCE, fixed.TREE, fixed.SOURCE_BRANCH) and
                 observed["controllerSource"] == fixed.CONTEXT["controllerSha"], "CURRENT_SOURCE_CONTROLLER_RESULT")
            need(observed["sourceUnchanged"] is True and observed["inputsUnchanged"] is True and
                 observed["controllerUnchanged"] is True and observed["independentIntakeRequired"] is True and
                 observed["nativeAcceptance"] is False and observed["formal179Acceptance"] is False and
                 observed["historicalOwnerReconstructed"] is False, "RAW505_RESULT_SCOPE")
            need((observed["goSeconds"], observed["driverSeconds"], observed["wholeOwnerSeconds"]) ==
                 (900, 1200, 1200) and 0 < observed["elapsedSeconds"] < 1200, "ORIGINAL_RAW505_NUMERIC_PROFILE")
            for name, digest in (("run.py", RUN_SHA256), ("hosted_source.py", protocol.SHARED_SHA256),
                                 ("owned_source_process.py", protocol.HELPER_SHA256)):
                need(fixed.sha(read(E/name)) == fixed.sha(owner.read(P/name)) == digest,
                     "ACTUAL_EXECUTED_SOURCE:"+name)
            need(observed["ownerSHA256"] == RUN_SHA256 and
                 observed["sharedControllerSHA256"] == protocol.SHARED_SHA256 and
                 observed["helperSHA256"] == protocol.HELPER_SHA256 and
                 observed["originalRecoveredOwnerSHA256"] == protocol.ORIGINAL_OWNER_SHA256,
                 "OWNER_RESULT_SOURCE_PINS")
            before, after = [parsed(E/name) for name in ("source-before.original.json", "source-after.original.json")]
            source_before = owner.snapshot()
            need(before == after == source_before and
                 tuple(before[k] for k in ("head", "tree", "branch", "status")) ==
                 (fixed.SOURCE, fixed.TREE, fixed.SOURCE_BRANCH, ""), "CURRENT_FULL_SOURCE_BIJECTION")
            for path, digest in protocol.TEST_PINS.items():
                need(before["trackedPhysicalInputs"][path]["sha256"] == digest,
                     "UNCHANGED_ORIGINAL_TEST:"+path)
            dependencies = [parsed(E/name) for name in
                            ("input-witness-before.original.json", "input-witness-after.original.json")]
            need(dependencies[0] == dependencies[1] ==
                 json.loads(json.dumps(owner.dependencies(), allow_nan=False)), "CURRENT_FULL_DEPENDENCY_FINGERPRINT")
            controllers = [parsed(E/name) for name in ("controller-before.original.json", "controller-after.original.json")]
            controller_before = fixed.controller_snapshot(owner)
            need(controllers[0] == controllers[1] == controller_before and
                 controller_before["head"] == fixed.CONTEXT["controllerSha"], "CURRENT_CLOSED_CONTROLLER")
            selection = parsed(E/"selection.original.json")
            need((selection["source"], selection["tree"], selection["controllerSource"]) ==
                 (fixed.SOURCE, fixed.TREE, fixed.CONTEXT["controllerSha"]) and
                 selection["argv"] == protocol.COMMAND and selection["testPins"] == protocol.TEST_PINS and
                 (selection["goSeconds"], selection["driverSeconds"], selection["wholeOwnerSeconds"],
                  selection["cleanupSeconds"], selection["finalReserveSeconds"]) ==
                 (900, 1200, 1200, 8, 20), "CLOSED_RAW505_SELECTION")
            intent = parsed(E/"intent.original.json")
            need(intent["argv"] == protocol.COMMAND and intent["source"] == fixed.SOURCE and
                 intent["fixedRole"] == "raw505" and (intent["goSeconds"], intent["driverSeconds"],
                 intent["wholeOwnerSeconds"]) == (900, 1200, 1200), "ONE_ORIGINAL_RAW505_ARGV")
            expected_env = {k: v for k, v in owner.env.items()
                            if k not in ("PATH", "LANG", "LC_ALL", "LC_CTYPE", "TZ")}
            expected_env["CHERRI_CATALOG_EVIDENCE_DIR"] = str(E/"artifacts")
            need(intent["environmentSelection"] == expected_env, "EXACT_ORIGINAL_SELECTED_ENVIRONMENT")
            goenv = parsed(E/"go-env.original.json")
            need((goenv["GOVERSION"], goenv["GOOS"], goenv["GOARCH"]) ==
                 ("go1.24.13", "linux", "arm64") and
                 all(goenv[k] == expected_env[k] for k in ("GOTOOLCHAIN", "GOMODCACHE", "GOCACHE", "GOTMPDIR")) and
                 fixed.sha(owner.read(fixed.GO)) == fixed.GO_SHA256, "ACTUAL_PINNED_TOOLCHAIN_AND_CACHE_PATHS")
            preflight = parsed(E/"preflight.original.json")
            need(preflight["admitted"] is True and preflight["admission"] == fixed.ADMISSION_FLOORS and
                 preflight["liveFloor"] == fixed.LIVE_FLOORS and
                 all(preflight["free"][k] >= v for k, v in fixed.ADMISSION_FLOORS.items()) and
                 all(observed["minimumFree"][k] >= v for k, v in fixed.LIVE_FLOORS.items()),
                 "UNCHANGED_ADMISSION_LIVE_FLOORS")
            processes["execution"] = group_originals(E, 1200)
            go_rows = [r for r in processes["execution"] if r["argv"][:2] == [str(fixed.GO), "test"]]
            need(len(go_rows) == 1 and go_rows[0] == observed["process"] and
                 go_rows[0]["argv"] == protocol.COMMAND and go_rows[0]["commandSeconds"] == 1200 and
                 go_rows[0]["cleanup"]["after"]["state"] == "ABSENT", "ONE_ACTUAL_ORIGINAL_GO_INVOCATION")
            for channel, filename in (("stdout", "stdout.jsonl"), ("stderr", "stderr.bin")):
                need(read(E/filename) == read(E/"commands"/(go_rows[0]["name"]+"."+channel+".original")),
                     "RETAINED_GO_STREAM_ALIAS:"+channel)
            observer_rows = [r for r in processes["execution"] if r["name"].endswith("-concurrent-owner")]
            need(len(observer_rows) == 1 and
                 fixed.sha(read(E/"admission-observer.original.py")) == fixed.OBSERVER_SHA256,
                 "ORIGINAL_EXCLUSIVE_OBSERVER")
            decision = parsed(E/"commands"/(observer_rows[0]["name"]+".stdout.original"))
            need(decision["admitted"] is True and decision["errors"] == decision["blockedPids"] == [] and
                 decision["observerUid"] == 0 and decision["policy"] == "new-conservative-all-live-go-20261126",
                 "ORIGINAL_EXCLUSIVE_GO_ADMISSION")
            prep_dir = fixed.EVIDENCE/"prerequisite"
            prep_raw = read(E/"prerequisite-result.original.json")
            prep = json.loads(prep_raw)
            need(prep_raw == read(prep_dir/"result.original.json") and prep["status"] == "PASS" and
                 prep["failures"] == [] and prep["source"] == fixed.SOURCE and prep["tree"] == fixed.TREE and
                 prep["controllerSha"] == fixed.CONTEXT["controllerSha"] and prep["sourceUnchanged"] is True and
                 prep["controllerUnchanged"] is True and prep["wholeOwnerSeconds"] == 360 and
                 0 < prep["elapsedSeconds"] < 360, "ACTUAL_PUBLIC_PREREQUISITE")
            processes["prerequisite"] = group_originals(prep_dir, 360)
            source_git = ["git", "--no-replace-objects", "-C", str(fixed.WORKTREE)]
            source_snapshot_commands = [
                ("git", source_git+list(args), 25) for args in (
                    ("replace", "-l"), ("rev-parse", "HEAD"), ("rev-parse", "HEAD^{tree}"),
                    ("branch", "--show-current"), ("status", "--porcelain=v1", "--untracked-files=all"),
                    ("ls-tree", "-rz", "--full-tree", "HEAD"))]
            controller_git = ["git", "--no-replace-objects", "-C", str(fixed.CONTEXT["controller"])]
            controller_snapshot_commands = [
                ("controller-git", controller_git+list(args), 25) for args in (
                    ("rev-parse", "HEAD"), ("status", "--porcelain=v1", "--untracked-files=all"),
                    ("replace", "-l"), ("merge-base", "--is-ancestor", fixed.SOURCE, fixed.CONTEXT["controllerSha"]),
                    ("diff", "--name-status", fixed.SOURCE, fixed.CONTEXT["controllerSha"]),
                    ("ls-tree", "-rz", "--full-tree", "HEAD", "--", *fixed.CONTROLLER_FILES),
                    ("rev-parse", "HEAD^{tree}"))]
            upstream = "bcc0095754e2cc0baaeb4d93dae172b8153b4716"
            pack = "141b9cc96cf1df3f9d1593548dc49ae8a46a256a"
            declared_commands = [
                ("fixed-public-history", ["git", "--no-replace-objects", "-c", "credential.helper=",
                    "fetch", "--no-tags", "origin", upstream, pack], 60),
                ("public-toolchain-download", ["curl", "--fail", "--location", "--silent",
                    "--show-error", "--max-time", "120", "--max-filesize", str(fixed.TOOLCHAIN_ZIP_BYTES),
                    "--output", str(fixed.BASE/"downloads/toolchain.original.zip"),
                    "https://proxy.golang.org/golang.org/toolchain/@v/v0.0.1-go1.24.13.linux-arm64.zip"], 120),
                ("pinned-go-version", [str(fixed.GO), "version"], 10),
                ("original-module-download", [str(fixed.GO), "mod", "download", "-json"], 120),
                ("original-module-verify", [str(fixed.GO), "mod", "verify"], 60)]
            prerequisite_commands = controller_snapshot_commands+source_snapshot_commands+[
                ("git", source_git+["remote", "get-url", "origin"], 25),
                ("concurrent-owner", ["sudo", "-n", "/usr/bin/python3", "-I", "-B", str(fixed.OBSERVER)], 25),
                ("git", source_git+["switch", "--no-track", "-c", fixed.SOURCE_BRANCH, fixed.SOURCE], 25),
                declared_commands[0],
                ("git", source_git+["rev-parse", upstream+"^{commit}"], 25),
                ("git", source_git+["rev-parse", pack+"^{commit}"], 25),
                *declared_commands[1:]]+source_snapshot_commands+controller_snapshot_commands
            need(len(prerequisite_commands) == len(processes["prerequisite"]) == 36 and
                 [(row["name"], row["argv"], row["commandSeconds"]) for row in processes["prerequisite"]] ==
                 [(f"{index:03d}-"+label, argv, seconds)
                  for index, (label, argv, seconds) in enumerate(prerequisite_commands, 1)],
                 "CLOSED_SOURCE_DERIVED_PREREQUISITE_COMMANDS")
            declared_labels = {label for label, _, _ in declared_commands}
            declared_rows = [row for row in processes["prerequisite"]
                             if row["name"].split("-", 1)[1] in declared_labels]
            need(len(declared_rows) == 5 and prep["processes"] == declared_rows,
                 "EXACT_FIVE_DECLARED_PREREQUISITE_GROUPS")
            prerequisite_go = [row for row in processes["prerequisite"] if row["argv"][0] == str(fixed.GO)]
            need(prerequisite_go == declared_rows[2:] and
                 prep["recordedSuccessfulGoCommands"] == [argv for _, argv, _ in declared_commands[2:]] and
                 prep["canonicalProducerExecuted"] is False and prep["goBuildOrTestExecuted"] is False,
                 "ONLY_THREE_ORIGINAL_PREREQUISITE_GO_COMMANDS")
            tool = parsed(prep_dir/"toolchain.original.json")
            need(tool["archiveSHA256"] == fixed.TOOLCHAIN_ZIP_SHA256 and
                 tool["archiveBytes"] == fixed.TOOLCHAIN_ZIP_BYTES and tool["goSHA256"] == fixed.GO_SHA256 and
                 tool["memberCount"] == len(tool["files"]) == fixed.TOOLCHAIN_ENTRIES and
                 tool["expandedBytes"] == fixed.TOOLCHAIN_EXPANDED_BYTES, "ORIGINAL_TOOLCHAIN_ARCHIVE_JOIN")
            recorded = parsed(E/"artifacts.original.json")
            need(recorded == observed["artifacts"] and set(recorded) == set(protocol.RAW_ARTIFACTS),
                 "EXACT_TWO_ORIGINAL_ARTIFACT_PINS")
            for name in protocol.RAW_ARTIFACTS:
                data = read(E/"artifacts"/name, 8*1024*1024)
                pin = {"path": str(E/"artifacts"/name), "bytes": len(data), "sha256": fixed.sha(data)}
                need(recorded[name] == pin, "EXACT_ORIGINAL_REPORT:"+name)
                artifacts[name] = pin
            semantics = semantic_reports(owner)
            rechecked_core = protocol.raw_core(read(E/"stdout.jsonl"), E/"artifacts", budget)
            need(observed["strictCore"] == rechecked_core and rechecked_core["eventsVerified"] is True and
                 rechecked_core["artifactSemanticsPendingIndependentIntake"] is True, "ORIGINAL_RAW_CORE_JOIN")
            fixed.owned.original(output/"source-before.original.json", source_before)
            fixed.owned.original(output/"controller-before.original.json", controller_before)
            fixed.owned.original(output/"semantic-report.derived.json", semantics)
        except BaseException as error:
            failures.append({"stage": "intake", "type": type(error).__name__, "message": str(error)})
        finally:
            with budget.finalizing():
                try:
                    if source_before is not None:
                        source_after = owner.snapshot(finalizing=True)
                        need(source_after == source_before, "SOURCE_CLOSING_RECHECK")
                        fixed.owned.original(output/"source-after.original.json", source_after)
                    if controller_before is not None:
                        controller_after = fixed.controller_snapshot(owner)
                        need(controller_before == controller_after, "CONTROLLER_CLOSING_RECHECK")
                        fixed.owned.original(output/"controller-after.original.json", controller_after)
                    for path in tuple(seen):
                        read(path)
                except BaseException as error:
                    failures.append({"stage": "closing", "type": type(error).__name__, "message": str(error)})
                if budget.cancel_signal is not None or time.monotonic() >= budget.deadline:
                    failures.append({"stage": "owner", "type": "CANCELLED_OR_DEADLINE", "signal": budget.cancel_signal})
                passed = (not failures and semantics is not None and source_before is not None and
                          source_before == source_after and controller_before is not None and
                          controller_before == controller_after)
                result = {"schema": "cherri-raw505-current-original-intake/1", "status": "PASS" if passed else "FAIL",
                    "source": fixed.SOURCE, "tree": fixed.TREE, "controllerSource": fixed.CONTEXT["controllerSha"],
                    "actualOwnerResultSHA256": seen.get(str(fixed.EVIDENCE/"execution/result.original.json"), {}).get("sha256"),
                    "originalSemanticSourceSHA256": ORIGINAL_INTAKE_SHA256,
                    "intakeSourceSHA256": fixed.sha(owner.read(Path(__file__))),
                    "wholeOwnerSeconds": 240, "cleanupSeconds": 8, "finalReserveSeconds": 20,
                    "elapsedSeconds": time.monotonic()-budget.started, "checkCount": len(checks), "checks": checks,
                    "failures": failures, "semantics": semantics, "artifacts": artifacts,
                    "originalGroups": {k: len(v) for k, v in processes.items()},
                    "sourceUnchanged": source_before is not None and source_before == source_after,
                    "controllerUnchanged": controller_before is not None and controller_before == controller_after,
                    "originalInputs": list(seen.values()), "goExecutedByIntake": False,
                    "historicalProviderEnvelopesReconstructed": False, "historicalOwnerReconstructed": False,
                    "nativeAcceptance": False, "formal179Acceptance": False}
                with budget.defer():
                    pin = fixed.owned.original(output/"result.original.json", result)
    print(json.dumps({"result": str(output/"result.original.json"), "sha256": pin["sha256"],
                      "status": result["status"]}), flush=True)
    return 0 if passed else 1


if __name__ == "__main__":
    raise SystemExit(main())
