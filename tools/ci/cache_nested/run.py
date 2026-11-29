"""Exact nested-cache Go producer for one coordinated create event.

The clean source export C and reviewed execution profile are fixed. Actual
publication and branch activation remain separate coordinated actions.
No accepted compiler/model result is claimed by these controller bytes.
The owned process helper is the byte-identical qualified hosted helper467.
"""
from pathlib import Path
import hashlib
import importlib.util
import json
import os
import platform
import re
import shutil
import stat
import sys
import traceback
import time

STARTED = time.monotonic()

sys.dont_write_bytecode = True
SOURCE = "be7b2417036a402813a9bb54be4d14d5aa634015"
TREE = "4e3bdd18df27e2e4dd37cad031731878b4cd7e73"
PARENTS = ("1c3a29f89a3c7eaa514bfba60d1391d526ca176a",)
BRANCH = "probe/cherri-p10r15-cache-nested-4e3bdd18-20261129"
HELPER_SHA = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
PREFIX = "tools/ci/cache_nested/"
PROFILE_SHA = "6d511c5a9d84f0d6d9aa08204d23e613917400dbc33722b59b5042ce01365cf4"
INVENTORY_SHA = "cc89bc43f2bab9e62ecf3a131fe20b6b3289a93bd653908453f6cba3da26b242"
HISTORICAL_SHA = "af4d3888ebcc8731444d7113960d905f8e83cf88736ad28173fa81524b678f53"
BUILD_PINS_SHA = "f9e61dec021071a7361e93a0a83a90a92dc1bd888ce8855d471fb1287ce6eded"
CONTROLLER_FILES = [".github/workflows/p10r15-cache-nested.yml", PREFIX+"run.py", PREFIX+"owned_source_process.py", PREFIX+"execution-profile.proposed.json", PREFIX+"expected-records.proposed.json", PREFIX+"historical-freeze-04/manifest.original.json", PREFIX+"historical-freeze-04/build-source-pins.original.json"]
MODULE = "github.com/electrikmilk/cherri"
SELECTOR = '^(TestP15CacheNestedList.*|TestCacheNestedListAdmission|TestCacheStructuralAdmission|TestCacheStructuralNamespace|TestScopedCacheNestedListShapeBoundary|TestScopedCacheStructuralShapeBoundary|TestP15CacheComplexUnqualifiedShapes|TestP15CacheRejectsUnqualifiedPersistence)$'
COMMAND = ["go","test","-json","-p=2","-count=1","-timeout=4m","-run",SELECTOR,".","./internal/language/backend","./internal/language/schema"]
PACKAGES = [MODULE, MODULE+"/internal/language/backend", MODULE+"/internal/language/schema"]
MAX_TOTAL_SECONDS = 300
OWNER_SECONDS = 285

def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def validate_go(raw, packages, required):
    events = [json.loads(line) for line in raw.decode("utf-8").splitlines()]
    require(events and all(type(e) is dict for e in events), "ORIGINAL_GO_EVENTS")
    require(not any(e.get("Action") in ("fail", "skip") for e in events), "FAILED_OR_SKIPPED_GO_EVENT")
    passed_packages = [e["Package"] for e in events if e.get("Action") == "pass" and not e.get("Test")]
    require(sorted(passed_packages) == sorted(packages), "EXACT_COMPLETE_PACKAGE_TERMINALS")
    passed = [(e["Package"], e["Test"]) for e in events if e.get("Action") == "pass" and e.get("Test")]
    require(len(passed) == len(set(passed)), "DUPLICATE_NAMED_TERMINAL")
    for package, name in required:
        require(passed.count((package, name)) == 1, "MISSING_REQUIRED_PARENT:"+name)
    return {"packages": passed_packages, "namedPasses": len(passed), "requiredParents": required,
            "failed": 0, "skipped": 0, "originalStreamSHA256": sha(raw), "events": events}


def main():
    require(len(sys.argv) == 1 and platform.system() == "Linux" and platform.machine() in ("aarch64", "arm64"),
            "FIXED_NATIVE_LINUX_ARM64_ROUTE")
    environ = dict(os.environ)
    event = json.loads(Path(environ["GITHUB_EVENT_PATH"]).read_bytes())
    require(environ["GITHUB_REPOSITORY"] == "davidpovarsky/cherri" and
            environ["GITHUB_EVENT_NAME"] == "create" and event.get("ref_type") == "branch" and
            event.get("ref") == BRANCH and environ["GITHUB_REF"] == "refs/heads/"+BRANCH and
            environ["GITHUB_RUN_ATTEMPT"] == "1", "FIRST_EXACT_CREATE_EVENT")
    controller_sha = environ["GITHUB_SHA"]
    require(re.fullmatch("[0-9a-f]{40}", controller_sha) is not None, "CONTROLLER_SHA")
    workspace = Path(environ["GITHUB_WORKSPACE"]).resolve(strict=True)
    controller, source = workspace/"controller", workspace/"source"
    for directory in (controller, source):
        require(directory.resolve(strict=True) == directory and (directory/".git").is_dir() and
                not (directory/".git/objects/info/alternates").exists() and
                not (directory/".git/info/grafts").exists(), "ORDINARY_SEPARATE_SOURCE")
    profile_bytes = (controller/(PREFIX+"execution-profile.proposed.json")).read_bytes()
    require(sha(profile_bytes) == PROFILE_SHA, "EXACT_REVIEWED_EXECUTION_PROFILE")
    profile = json.loads(profile_bytes)
    require(profile.get("execution_authorized") is True and re.fullmatch("[0-9a-f]{40}", SOURCE) is not None,
            "OFFLINE_PROPOSAL_NOT_RELEASED_OR_EXPORTED")
    require(profile["source_export_commit"] == SOURCE and profile["candidate_tree"] == TREE and
            profile["source_parent"] == PARENTS[0] and profile["command"] == COMMAND,
            "EXACT_SOURCE_COMMAND_PROFILE")
    helper = controller/(PREFIX+"owned_source_process.py")
    require(sha(helper.read_bytes()) == HELPER_SHA, "UNCHANGED_QUALIFIED_PROCESS_OWNER")
    spec = importlib.util.spec_from_file_location("distinct_function_owned_process", helper)
    owned = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(owned)
    output = Path(environ["RUNNER_TEMP"]).resolve(strict=True)/"cherri-cache-nested-4e3bdd18"
    output.mkdir(mode=0o700)
    commands, graphs = output/"commands", output/"graphs"
    commands.mkdir(mode=0o700)
    graphs.mkdir(mode=0o700)
    temporary = output.parent/"cherri-cache-nested-tmp-4e3bdd18"
    temporary.mkdir(mode=0o700)
    env = {key: environ[key] for key in ("PATH", "HOME", "LANG", "LC_ALL", "LC_CTYPE", "TZ", "GOCACHE", "GOMODCACHE") if key in environ}
    env.update(PYTHONDONTWRITEBYTECODE="1", GOMAXPROCS="2", GOFLAGS="",
               GOTOOLCHAIN="local", GOENV="off", GOWORK="off", GOTELEMETRY="off",
               GIT_NO_REPLACE_OBJECTS="1", GIT_OPTIONAL_LOCKS="0", GIT_TERMINAL_PROMPT="0",
               TMPDIR=str(temporary), GOTMPDIR=str(temporary), CGO_ENABLED="0", GOMEMLIMIT="1GiB", P15_CACHE_TTL_OUT=str(graphs))
    processes = []
    minimum = {"disk": shutil.disk_usage(output).free, "memory": 1 << 62}
    result = {"schema":"cherri.cache-nested-lists.hosted-controller.v1", "status":"FAILED",
              "source":SOURCE, "tree":TREE, "sourceParents":list(PARENTS), "controller":controller_sha,
              "runId":int(environ["GITHUB_RUN_ID"]), "attempt":1, "event":"create", "branch":BRANCH,
              "host":{"system":platform.system(), "machine":platform.machine(), "release":platform.release(),
                      "python":platform.python_version(), "libc":os.confstr("CS_GNU_LIBC_VERSION"), "availableProcessors":len(os.sched_getaffinity(0))}, "runner":"ubuntu-24.04-arm",
              "mainOwnerSeconds":OWNER_SECONDS, "maxTotalSeconds":MAX_TOTAL_SECONDS,
              "processes":processes, "testsStarted":False, "graphCount":0,
              "nativeAppleExecuted":False, "privateCorpusPresent":False,
              "modelExecuted":False, "releasePromoted":False, "startedAt":owned.utc()}
    producer = {"schema":"cherri.cache-nested-lists.focused-run.v1", "attempt":"hosted-01",
                "controller_accepted":False, "source_unchanged":False, "tests_started":False,
                "source_head":SOURCE, "candidate_tree":TREE, "source_pins_sha256":BUILD_PINS_SHA,
                "runner_sha256":sha(Path(__file__).read_bytes()), "execution_profile_sha256":PROFILE_SHA,
                "execution_platform":"linux/arm64", "qualified_process_helper_sha256":HELPER_SHA,
                "historical_source_freeze_sha256":HISTORICAL_SHA,
                "command":COMMAND, "owner_seconds":OWNER_SECONDS, "max_total_seconds":MAX_TOTAL_SECONDS,
                "exit_code":1, "child_exit_code":None, "stop_reason":"NOT_COMPLETED", "controller_error":None,
                "named_pass":[], "named_fail":[], "named_skip":[], "json_parse_errors":[],
                "package_terminals":{}, "event_count":0, "graph_files":0,
                "process":{"parent_pid":None,"owned_pgid":None,"parent_reaped":False,"group":"NOT_STARTED","signals":[]},
                "scope":"Actual Linux/arm64 focused Go and emitted record evidence only; no model/native/full-suite acceptance."}
    go_row = None
    owned.original(output/"execution-profile.original.json",profile_bytes)
    owned.original(output/"github-event.original.json", Path(environ["GITHUB_EVENT_PATH"]).read_bytes())
    with owned.WholeBudget(MAX_TOTAL_SECONDS-(time.monotonic()-STARTED), cleanup_seconds=8, final_reserve=15) as budget:
        final_phase = False
        def check():
            budget.check(reserve=0 if final_phase else 15)
        def monitor():
            mem = {k:int(v.strip().split()[0])*1024 for k,v in
                   (line.split(":",1) for line in Path("/proc/meminfo").read_text().splitlines())}
            observed = {"disk":shutil.disk_usage(output).free,"memory":mem["MemAvailable"]}
            for key in minimum:
                minimum[key] = min(minimum[key],observed[key])
            require(observed["disk"] >= 3000000000 and observed["memory"] >= 2*1024**3, "HOSTED_LIVE_CAPACITY")
        def run(name, argv, seconds=20, finalizing=False, override=None):
            check()
            actual_name = "%03d-%s"%(len(processes)+1,name)
            row = owned.run_owned(argv, cwd=source, env={**env, **(override or {})},
                                  output=commands, name=actual_name, budget=budget,
                                  seconds=seconds, monitor=monitor,
                                  post_reserve=2 if finalizing else None)
            processes.append(row)
            owned.require_success(row)
            require(row["cleanup"]["parentReaped"] and row["cleanup"]["after"]["state"] == "ABSENT" and
                    row["cleanup"]["signals"] == [] and not row["cleanup"]["errors"] and
                    row["error"] is None and not row["timedOut"] and not row["cancelled"] and
                    row["stdout"]["complete"] and row["stderr"]["complete"] and not row.get("streamHashIncomplete"),
                    "OWNED_GROUP_REAPED_ABSENT_COMPLETE_WITHOUT_SIGNALS")
            return (commands/(actual_name+".stdout.original")).read_bytes()
        def git(directory,name,*args,finalizing=False):
            return run(name,["git","--no-replace-objects","-C",str(directory),*args],20,finalizing)
        def stable(path):
            before=path.lstat()
            require(stat.S_ISREG(before.st_mode) and before.st_size <= 128*1024**2, "REGULAR_BOUNDED_INPUT")
            digest=hashlib.sha256()
            blob=hashlib.sha1(("blob %d\0"%before.st_size).encode())
            with path.open("rb") as stream:
                for chunk in iter(lambda:stream.read(1024**2),b""):
                    check()
                    digest.update(chunk);blob.update(chunk)
            after=path.lstat()
            require(all(getattr(before,k)==getattr(after,k) for k in
                        ("st_dev","st_ino","st_mode","st_uid","st_gid","st_size","st_mtime_ns","st_ctime_ns")),
                    "FILE_CHANGED_DURING_READ")
            return {"bytes":before.st_size,"sha256":digest.hexdigest(),"blob":blob.hexdigest(),
                    "mode":stat.S_IMODE(before.st_mode)}
        def snapshot(directory,head,tree=None,selected=None,finalizing=False):
            require(not git(directory,"replace","replace","-l",finalizing=finalizing), "NO_REPLACE_REFS")
            actual=git(directory,"identity","rev-parse","HEAD","HEAD^{tree}",finalizing=finalizing).decode().splitlines()
            require(actual[0]==head and (tree is None or actual[1]==tree), "EXACT_SOURCE_IDENTITY")
            require(not git(directory,"status","status","--porcelain=v1","--untracked-files=all",finalizing=finalizing),
                    "CLEAN_SOURCE")
            entries=git(directory,"tree","ls-tree","-rz","--full-tree","HEAD",
                        *(["--",*selected] if selected else []),finalizing=finalizing)
            files={}
            for entry in entries.split(b"\0"):
                if not entry:continue
                metadata,path=entry.split(b"\t",1);mode,kind,blob=metadata.decode().split()
                path=path.decode()
                require(mode in ("100644","100755") and kind=="blob" and
                        not path.startswith("/") and all(part not in ("",".","..",".git") for part in path.split("/"))
                        and path not in files,"CLOSED_TRACKED_PATH")
                observed=stable(directory/path)
                require(observed["blob"]==blob and (observed["mode"]&0o111)==(int(mode,8)&0o111),
                        "PHYSICAL_SOURCE_MATCHES_GIT")
                files[path]=observed
            require(files and (selected is None or set(files)==set(selected)),"COMPLETE_INPUT_INVENTORY")
            return {"source":actual[0],"tree":actual[1],"files":files}
        before=controller_before=None
        try:
            monitor()
            require(result["host"]["availableProcessors"] >= 2 and minimum["disk"] >= 8*1024**3 and
                    minimum["memory"] >= 4*1024**3, "TWO_WORKER_PUBLIC_BUILD_ADMISSION")
            before=snapshot(source,SOURCE,TREE)
            require(len(before["files"])==8171,"EXPECTED_SOURCE_FILE_COUNT")
            controller_before=snapshot(controller,controller_sha,selected=CONTROLLER_FILES)
            require(tuple(git(source,"source-parents","show","-s","--format=%P","HEAD").decode().split())==PARENTS,"SOURCE_PARENTS")
            owned.original(output/"source-before.original.json",before)
            owned.original(output/"controller-before.original.json",controller_before)
            for path in CONTROLLER_FILES:
                target=output/"controller-originals"/path
                target.parent.mkdir(parents=True,exist_ok=True)
                owned.original(target,(controller/path).read_bytes())
            version=run("go-version",["go","version"]).decode().strip()
            require(version=="go version go1.24.13 linux/arm64","PINNED_GO_TOOLCHAIN")
            result["goVersion"]=version
            result["goEnvironment"]=json.loads(run("go-environment",["go","env","-json","GOOS","GOARCH","CGO_ENABLED","GOVERSION","GOFLAGS","GOTOOLCHAIN","GOMOD","GOCACHE","GOMODCACHE","GOPATH"]))
            # Keep cache locations native to this hosted runner, then record their exact values.
            go_env = result["goEnvironment"]
            require(go_env["GOOS"] == "linux" and go_env["GOARCH"] == "arm64" and
                    go_env["CGO_ENABLED"] == "0" and go_env["GOFLAGS"] == "" and go_env["GOTOOLCHAIN"] == "local",
                    "ACTUAL_HOSTED_GO_ENVIRONMENT")
            env.update({k:go_env[k] for k in ("GOCACHE","GOMODCACHE","GOPATH")})
            owned.original(output/"environment.original.json",{k:env[k] for k in ("GOCACHE","GOMODCACHE","GOPATH","GOMAXPROCS","CGO_ENABLED","GOFLAGS","GOTOOLCHAIN","GOMEMLIMIT","TMPDIR","GOTMPDIR","P15_CACHE_TTL_OUT")})
            executable = Path(shutil.which("go",path=env["PATH"])).resolve(strict=True)
            toolchain = {"version":version,"executable":str(executable),"executable_binding":stable(executable),"environment":go_env}
            owned.original(output/"toolchain.original.json",toolchain)
            inventory_bytes=(controller/(PREFIX+"expected-records.proposed.json")).read_bytes()
            require(sha(inventory_bytes)==INVENTORY_SHA,"EXPECTED_RECORD_INVENTORY_BYTES")
            inventory=json.loads(inventory_bytes)
            expected=inventory["records"]
            require(len(expected)==101 and len({v["filename"] for v in expected.values()})==101,"EXACT_101_RECORD_CONTRACT")
            historical_bytes=(controller/(PREFIX+"historical-freeze-04/manifest.original.json")).read_bytes()
            build_bytes=(controller/(PREFIX+"historical-freeze-04/build-source-pins.original.json")).read_bytes()
            require(sha(historical_bytes)==HISTORICAL_SHA and sha(build_bytes)==BUILD_PINS_SHA,"ORIGINAL_HISTORICAL_FREEZE_BYTES")
            historical=json.loads(historical_bytes);build_pins=json.loads(build_bytes)
            require(len(historical["files"])==20 and len(build_pins)==1026,"EXACT_20_AND_1026_INVENTORY")
            require(set(build_pins)=={p for p in before["files"] if p.endswith(".go") or p in ("go.mod","go.sum")},"COMPLETE_TRACKED_GO_INPUT_SET")
            require(all(before["files"][p]["sha256"]==digest for p,digest in build_pins.items()),"ALL_1026_BUILD_PINS")
            require(all(before["files"][p]["sha256"]==v["sha256"] and before["files"][p]["bytes"]==v["bytes"] for p,v in historical["files"].items()),"ALL_20_AUTHORED_PINS")
            # A new truthful freeze of clean export C; af4d is retained intact above.
            freeze_dir=output/"clean-export-freeze"
            freeze_dir.mkdir(mode=0o700)
            export_record={"schema":"cherri.cache-nested-lists.clean-export-observation.v1","source":SOURCE,"tree":TREE,"parents":list(PARENTS),"tracked_files":8171,"historical_manifest_sha256":HISTORICAL_SHA,"source_before_sha256":sha((output/"source-before.original.json").read_bytes()),"authored_count":20,"build_count":1026,"build_pins_sha256":BUILD_PINS_SHA,"clean_checkout_observed":True,"accepted_implementation_commit":False}
            export_binding=owned.original(output/"source-export.original.json",export_record)
            freeze={"schema":"cherri.cache-nested-lists.source-freeze.v1","at":owned.utc(),"base":SOURCE,"base_tree":TREE,"candidate_tree":TREE,"files":historical["files"],"build_source_count":1026,"build_source_pins_sha256":BUILD_PINS_SHA,"go_version":version,"go_version_reused_from_freeze03":False,"previous_freeze_sha256":HISTORICAL_SHA,"historical_parent":PARENTS[0],"source_export_observation_sha256":export_binding["sha256"],"patch_sha256":sha(b""),"patch_scope":"Empty diff from clean export C to its identical physical checkout; historical1c3-to4e3 patch remains in immutable af4d.","tests_run":False,"review_scope":"Observed clean source export before this new focused producer. No compiler/model/native success implied."}
            freeze_binding=owned.original(freeze_dir/"manifest.original.json",freeze)
            owned.original(freeze_dir/"build-source-pins.original.json",build_bytes)
            owned.original(freeze_dir/"source-diff.original.patch",b"")
            producer["freeze_manifest_sha256"]=freeze_binding["sha256"]
            producer["source_export_observation_sha256"]=export_binding["sha256"]
            # This is the documented dedicated hosted-job isolation contract.
            # It is not a replay or substitute implementation of Darwin's shared-host census.
            require(environ.get("RUNNER_ENVIRONMENT")=="github-hosted" and
                    environ.get("RUNNER_OS")=="Linux" and environ.get("RUNNER_ARCH")=="ARM64" and
                    environ.get("GITHUB_JOB")=="actual-cache-focused-producer",
                    "EXACT_DEDICATED_HOSTED_JOB_IDENTITY")
            isolation={"schema":"cherri.cache-nested-lists.hosted-job-admission.v1",
                       "basis":"DOCUMENTED_DEDICATED_GITHUB_HOSTED_SINGLE_JOB_CONTRACT",
                       "runner_label":"ubuntu-24.04-arm", "workflow_sha256":sha((controller/CONTROLLER_FILES[0]).read_bytes()),
                       "controller_commit":controller_sha,"source_commit":SOURCE,"source_tree":TREE,
                       "context":{key:environ.get(key) for key in ("GITHUB_REPOSITORY","GITHUB_RUN_ID","GITHUB_RUN_ATTEMPT","GITHUB_JOB","GITHUB_WORKFLOW_REF","GITHUB_WORKFLOW_SHA","GITHUB_REF","GITHUB_SHA","RUNNER_NAME","RUNNER_ENVIRONMENT","RUNNER_OS","RUNNER_ARCH")},
                       "source_checkout_and_setup_go_precede_sole_producer":True,
                       "provider_run_and_job_identity_require_independent_intake":True,
                       "darwin_census_executed":False,"linux_all_pid_guard_executed":False}
            isolation_binding=owned.original(output/"hosted-job-admission.original.json",isolation)
            producer["hosted_job_admission_sha256"]=isolation_binding["sha256"]
            monitor()
            require(shutil.disk_usage(output).free>=8*1024**3 and minimum["memory"]>=4*1024**3,"FRESH_STRONGER_HOSTED_ADMISSION")
            required=[(MODULE,test.split("/",1)[0]) for test in expected]
            required=sorted(set(required)|{(MODULE+"/internal/language/backend",name) for name in ("TestScopedCacheNestedListShapeBoundary","TestScopedCacheStructuralShapeBoundary")}|{(MODULE+"/internal/language/schema",name) for name in ("TestCacheNestedListAdmission","TestCacheStructuralAdmission","TestCacheStructuralNamespace")})
            result["goDispatchRequested"]=True
            producer["start_utc"]=owned.utc()
            try:
                stdout=run("focused-cache-go",COMMAND,240)
            finally:
                candidates=[row for row in processes if row["argv"]==COMMAND]
                if candidates:
                    go_row=candidates[-1]
                    started=type(go_row.get("pid")) is int and go_row["pid"]>0
                    producer["tests_started"]=started
                    result["testsStarted"]=started
            require(go_row is not None,"ORIGINAL_GO_PROCESS_RECEIPT")
            stderr=(commands/(go_row["name"]+".stderr.original")).read_bytes()
            require(sha(stdout)==go_row["stdout"]["sha256"] and len(stdout)==go_row["stdout"]["bytes"] and sha(stderr)==go_row["stderr"]["sha256"] and len(stderr)==go_row["stderr"]["bytes"],"EXACT_COMPLETE_ORIGINAL_GO_STREAMS")
            owned.original(output/"go.stdout.original.jsonl",stdout)
            owned.original(output/"go.stderr.original.txt",stderr)
            checked=validate_go(stdout,PACKAGES,required)
            events=checked.pop("events")
            terminals={e["Package"]+"::"+e.get("Test",""):e["Action"] for e in events if e.get("Action") in ("pass","fail","skip")}
            passed={k for k,v in terminals.items() if v=="pass" and not k.endswith("::")}
            actual={p.name:p for p in graphs.iterdir()}
            require(set(actual)=={v["filename"] for v in expected.values()},"EXACT_ALL_101_GRAPH_FILES")
            graph_pins={}
            for test,contract in sorted(expected.items()):
                check()
                path=actual[contract["filename"]]
                binding=stable(path);raw=path.read_bytes()
                require(sha(raw)==binding["sha256"],"GRAPH_STABLE_DURING_PARSE")
                record=json.loads(raw)
                require(record.get("test")==test and MODULE+"::"+test in passed,"ACTUAL_NAMED_PASS_TO_GRAPH_JOIN")
                graph_pins[path.name]=binding["sha256"]
            graph_binding=owned.original(output/"graph-pins.original.json",graph_pins)
            producer.update(stdout_sha256=sha(stdout),stderr_sha256=sha(stderr),graph_files=len(graph_pins),graph_pins_sha256=graph_binding["sha256"],event_count=len(events),named_pass=sorted(passed),package_terminals={k:v for k,v in terminals.items() if k.endswith("::")},qualified_go_process_receipt_sha256=sha((commands/(go_row["name"]+".process.original.json")).read_bytes()))
            result["goTests"]=checked;result["graphCount"]=len(graph_pins)
            result["status"]="PASS_FOCUSED_GO_SOURCE_AND_RECORDS_ONLY"
            check()
        except BaseException as error:
            result["status"]="FAILED"
            result["error"]={"type":type(error).__name__,"message":str(error),"traceback":traceback.format_exc()}
            producer["controller_error"]=result["error"]
        finally:
            producer["main_phase_elapsed_seconds"]=time.monotonic()-STARTED
            producer["owner_budget_ok"]=producer["main_phase_elapsed_seconds"]<=OWNER_SECONDS
            try:
                final_phase=True
                with budget.finalizing():
                    after=snapshot(source,SOURCE,TREE,finalizing=True)
                    owned.original(output/"source-after.original.json",after)
                    controller_after=snapshot(controller,controller_sha,selected=CONTROLLER_FILES,finalizing=True)
                    owned.original(output/"controller-after.original.json",controller_after)
                    require(before==after and controller_before==controller_after,"SOURCE_OR_CONTROLLER_CHANGED")
                    require(sha(helper.read_bytes())==HELPER_SHA,"HELPER_CHANGED")
                    result["sourceUnchanged"]=True
            except BaseException as error:
                result["closingError"]={"type":type(error).__name__,"message":str(error)}
                result["status"]="FAILED"
            elapsed=time.monotonic()-STARTED
            result["minimumCapacity"]=minimum
            result["finishedAt"]=owned.utc()
            result["elapsedSeconds"]=elapsed
            producer.update(elapsed_seconds=elapsed,end_utc=result["finishedAt"],total_budget_ok=elapsed<=MAX_TOTAL_SECONDS,source_unchanged=result.get("sourceUnchanged") is True)
            if go_row is not None:
                cleanup=go_row.get("cleanup",{})
                producer["process"]={"parent_pid":go_row.get("pid"),"owned_pgid":go_row.get("pgid"),"parent_reaped":cleanup.get("parentReaped") is True,"group":cleanup.get("after",{}).get("state","UNKNOWN"),"signals":cleanup.get("signals",[])}
                producer["child_exit_code"]=go_row.get("exitCode")
            accepted=(result["status"]=="PASS_FOCUSED_GO_SOURCE_AND_RECORDS_ONLY" and producer["source_unchanged"] and producer["controller_error"] is None and not result.get("closingError") and producer["owner_budget_ok"] and elapsed<=MAX_TOTAL_SECONDS and budget.cancel_signal is None and not budget.alarm_fired and go_row is not None and go_row["status"]=="PASS" and go_row["exitCode"]==0 and producer["process"]["group"]=="ABSENT" and producer["process"]["signals"]==[])
            producer.update(controller_accepted=accepted,exit_code=0 if accepted else 1,stop_reason=None if accepted else "HOSTED_PRODUCER_FAILED_OR_BLOCKED",controller_interrupt_signal=budget.cancel_signal)
            if not accepted:result["status"]="FAILED"
            owned.original(output/"result.original.json",result)
            receipt=owned.original(output/"receipt.original.json",producer)
            # A late deadline never produces accepted intake: retain a separate terminal failure.
            if time.monotonic()-STARTED>MAX_TOTAL_SECONDS:
                owned.original(output/"controller-postprocess-failure.original.json",{"status":"FAILED_TOTAL_DEADLINE","elapsed_seconds":time.monotonic()-STARTED,"max_total_seconds":MAX_TOTAL_SECONDS})
                return 1
            print(json.dumps({"path":str(output/"receipt.original.json"),"sha256":receipt["sha256"],"status":result["status"],"source":SOURCE,"graph_files":producer["graph_files"],"controller_accepted":accepted}))
    return 0 if producer["controller_accepted"] else 1



if __name__ == "__main__":
    raise SystemExit(main())
