"""Proposed hosted transport of the original F04 identity contract.

This source-bound candidate requires independent review before publication.
It retains the original 27 parents, all 330 original identities, all 16 retained
descendants, the original 240/180/20 budgets, and current-source physical joins.
The dedicated hosted-job transport uses the byte-identical qualified helper467.
"""
# Activation requires the separately reviewed source-bound publication owner.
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
SOURCE = '3d2be73f531ff6816b2f12a751885d0a113b1c64'
TREE = '1ac68bf81e2aa492d8b1ef26366e6dcc94a0ca66'
PARENTS = ('e30bc3d8d088fec3b84dd743d91ed7c9ee05bd0c',)
SOURCE_PROOF_BRANCH = 'proof/cherri-p10r15-current-authority-source-20261130'
BRANCH = 'probe/cherri-p10r15-f04-original330-3d2be73-20261130'
OUTPUT_NAME = 'cherri-f04-original330-3d2be73'
SOURCE_FILE_COUNT = 8397
BUILD_SOURCE_COUNT = 1133
PROFILE_SHA = '45278ad707188c38651905a19cb740976bc74bbcaa044f83da78e4a63ad6b549'
SELECTED_SOURCE_MANIFEST_SHA = '40f1232836a6655fce917fe3beb2e50a83ab9481968e7e70afb66cd9fbeb8d39'
BUILD_PINS_SHA = '987dd1ca134208af6cc9337aff6bd617faf4cd105d59db0ac98d4890c3e0cd78'
HELPER_SHA = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
DEPENDENCY_SHA = "0f1106f30a9b210eab9b1397883472827917c3000a21526a4bfab5eb82cbf5b7"
CURRENT_INVENTORY_SHA = "30ae8907120d6c85c7d7d28de32f35a0226194c407f6726deeccca7f712e7a5d"
ORIGINAL_INVENTORY_SHA = "e13092e2a74d0a41d050d3191e7d1439156c2e27b11785e45b053529c3e2674c"
ORIGINAL_OWNER_SHA = "5ad9898d80b298c61482c60164eb1f98e4d49e8c340c8f032095c3263b01b658"
ORIGINAL_CONFIG_SHA = "292ed6147b955bf82c77845f752d012f261efdb41e5615cfb27e6aa1f310582b"
PREFIX = "tools/ci/f04_original/"
CONTROLLER_FILES = [
    ".github/workflows/p10r15-f04-original.yml", PREFIX+"run.py",
    PREFIX+"owned_source_process.py", PREFIX+"execution-profile.proposed.json",
    PREFIX+"current-346-identities.derived.json", PREFIX+"original-330-inventory.original.json",
    PREFIX+"qualified-originals/owner.original.py", PREFIX+"qualified-originals/config.original.json",
    PREFIX+"selected-source-inputs/manifest.derived.json",
    PREFIX+"selected-source-inputs/build-source-pins.derived.json",
    PREFIX+"module_prerequisite.py", PREFIX+"dependency-binding.original.json",
]
MODULE = "github.com/electrikmilk/cherri"
PACKAGES = [MODULE, MODULE+"/internal/language/lower", MODULE+"/internal/language/schema"]
PACKAGE_ARGS = [".", "./internal/language/lower", "./internal/language/schema"]
MAX_TOTAL_SECONDS = 240
POSTPROCESS_RESERVE_SECONDS = 20
GO_SECONDS = 180
ORIGINAL_ADMISSION = {"root":939524096,"workspace":1073741824,"shm":402653184,"memory":3221225472}
ORIGINAL_LIVE_FLOOR = {"root":805306368,"workspace":805306368,"shm":201326592,"memory":2147483648}

def require(condition, message):
    if not condition:
        raise RuntimeError(message)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def validate_go(raw, current, historical):
    require(raw and raw.endswith(b"\n"), "COMPLETE_NEWLINE_TERMINATED_ORIGINAL_GO_STREAM")
    lines = raw.decode("utf-8").splitlines()
    require(all(lines), "NO_EMPTY_GO_JSON_LINES")
    events = [json.loads(line) for line in lines]
    require(all(type(e) is dict for e in events), "ORIGINAL_GO_EVENTS_ARE_OBJECTS")
    require(not any(e.get("Action") in ("fail", "skip") for e in events), "FAILED_OR_SKIPPED_GO_EVENT")
    require(all(e.get("Package") in PACKAGES for e in events), "ONLY_EXACT_THREE_PACKAGES")
    expected = sorted((pkg, name) for pkg, names in current["allCurrent346"].items() for name in names)
    original = sorted((pkg, name) for pkg, names in historical["original_f04_330"].items() for name in names)
    require(len(expected) == len(set(expected)) == 346 and len(original) == len(set(original)) == 330,
            "EXACT_DISTINCT_346_AND_ORIGINAL_330")
    require(set(original) < set(expected) and len(set(expected)-set(original)) == 16,
            "ORIGINAL_330_RETAINED_PLUS_EXACT_16_DESCENDANTS")
    parents = sorted((pkg, name) for pkg, names in current["parents"].items() for name in names)
    require(len(parents) == len(set(parents)) == 27 and
            parents == [pair for pair in expected if "/" not in pair[1]], "ALL_EXACT_27_PARENTS")
    runs = [(e["Package"],e["Test"]) for e in events if e.get("Action")=="run" and e.get("Test")]
    passes = [(e["Package"],e["Test"]) for e in events if e.get("Action")=="pass" and e.get("Test")]
    require(sorted(runs) == expected and len(runs) == len(set(runs)), "EVERY_346_IDENTITY_STARTED_ONCE")
    require(sorted(passes) == expected and len(passes) == len(set(passes)), "EVERY_346_IDENTITY_PASSED_ONCE")
    terminals = [(e["Package"],e.get("Test","")) for e in events if e.get("Action") in ("pass","fail","skip")]
    require(len(terminals) == len(set(terminals)), "NO_DUPLICATE_TEST_OR_PACKAGE_TERMINAL")
    packages = [e["Package"] for e in events if e.get("Action")=="pass" and not e.get("Test")]
    require(sorted(packages) == sorted(PACKAGES), "ALL_THREE_PACKAGES_PASSED_ONCE")
    run_indices = {(e["Package"],e["Test"]):i for i,e in enumerate(events) if e.get("Action")=="run" and e.get("Test")}
    terminal_indices = {(e["Package"],e["Test"]):i for i,e in enumerate(events) if e.get("Action")=="pass" and e.get("Test")}
    require(all(run_indices[k] < terminal_indices[k] for k in expected), "EACH_TERMINAL_FOLLOWS_ACTUAL_START")
    return {"packages":packages,"parents":parents,"namedRuns":runs,"namedPasses":passes,
            "original330":original,"retained16":sorted(set(expected)-set(original)),
            "failed":0,"skipped":0,"events":len(events),"originalStreamSHA256":sha(raw)}

def main():
    require(len(sys.argv)==1 and platform.system()=="Linux" and platform.machine() in ("aarch64","arm64"),
            "FIXED_NATIVE_LINUX_ARM64_ROUTE")
    environ = dict(os.environ)
    event = json.loads(Path(environ["GITHUB_EVENT_PATH"]).read_bytes())
    require(environ["GITHUB_REPOSITORY"]=="davidpovarsky/cherri" and
            environ["GITHUB_EVENT_NAME"]=="create" and event.get("ref_type")=="branch" and
            event.get("ref")==BRANCH and environ["GITHUB_REF"]=="refs/heads/"+BRANCH and
            environ["GITHUB_RUN_ATTEMPT"]=="1", "FIRST_EXACT_CREATE_EVENT")
    controller_sha = environ["GITHUB_SHA"]
    require(re.fullmatch("[0-9a-f]{40}",controller_sha) is not None, "CONTROLLER_SHA")
    workspace = Path(environ["GITHUB_WORKSPACE"]).resolve(strict=True)
    controller, source = workspace/"controller", workspace/"source"
    for directory in (controller,source):
        require(directory.resolve(strict=True)==directory and (directory/".git").is_dir() and
                not (directory/".git/objects/info/alternates").exists() and
                not (directory/".git/info/grafts").exists(), "ORDINARY_SEPARATE_SOURCE")
    profile_bytes = (controller/(PREFIX+"execution-profile.proposed.json")).read_bytes()
    require(sha(profile_bytes)==PROFILE_SHA, "EXACT_REVIEWED_EXECUTION_PROFILE")
    profile = json.loads(profile_bytes)
    require(profile.get("execution_authorized") is True and re.fullmatch("[0-9a-f]{40}",SOURCE) is not None,
            "OFFLINE_PROPOSAL_NOT_RELEASED_OR_EXPORTED")
    require(profile["source"]==SOURCE and profile["tree"]==TREE and profile["parents"]==list(PARENTS) and
            profile["sourceProofBranch"]==SOURCE_PROOF_BRANCH and profile["controllerBranch"]==BRANCH and
            profile["originalAdmission"]==ORIGINAL_ADMISSION and profile["originalLiveFloor"]==ORIGINAL_LIVE_FLOOR and
            profile["wholeSeconds"]==MAX_TOTAL_SECONDS and profile["goSeconds"]==GO_SECONDS and
            profile["postProcessReserveSeconds"]==POSTPROCESS_RESERVE_SECONDS,
            "EXACT_SOURCE_AND_ORIGINAL_F04_RESOURCE_PROFILE")
    helper = controller/(PREFIX+"owned_source_process.py")
    require(sha(helper.read_bytes())==HELPER_SHA, "UNCHANGED_QUALIFIED_PROCESS_OWNER")
    spec = importlib.util.spec_from_file_location("f04_hosted_owned_process",helper)
    owned = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(owned)
    dependency_path = controller/(PREFIX+"module_prerequisite.py")
    require(sha(dependency_path.read_bytes())==DEPENDENCY_SHA, "EXACT_SHARED_PREREQUISITE_ADAPTER")
    dependency_spec = importlib.util.spec_from_file_location("f04_module_prerequisite",dependency_path)
    dependency = importlib.util.module_from_spec(dependency_spec)
    dependency_spec.loader.exec_module(dependency)
    dependency_handoff = None
    output = Path(environ["RUNNER_TEMP"]).resolve(strict=True)/OUTPUT_NAME
    output.mkdir(mode=0o700)
    commands = output/"commands"
    commands.mkdir(mode=0o700)
    temporary = output.parent/(OUTPUT_NAME+"-tmp")
    temporary.mkdir(mode=0o700)
    env = {key:environ[key] for key in ("PATH","HOME","LANG","LC_ALL","LC_CTYPE","TZ","GOCACHE","GOMODCACHE") if key in environ}
    env.update(PYTHONDONTWRITEBYTECODE="1",GOMAXPROCS="2",GOFLAGS="-p=2 -mod=readonly",
               GOTOOLCHAIN="local",GOPROXY="off",GOSUMDB="off",GOENV="off",GOWORK="off",GOTELEMETRY="off",
               GIT_NO_REPLACE_OBJECTS="1",GIT_OPTIONAL_LOCKS="0",GIT_TERMINAL_PROMPT="0",
               TMPDIR=str(temporary),GOTMPDIR=str(temporary))
    processes = []
    minimum = {key:1<<62 for key in ORIGINAL_ADMISSION}
    result = {"schema":"cherri.f04-original.hosted-controller.v1","status":"FAILED",
              "source":SOURCE,"tree":TREE,"sourceParents":list(PARENTS),"controller":controller_sha,
              "runId":int(environ["GITHUB_RUN_ID"]),"attempt":1,"event":"create","branch":BRANCH,
              "runner":"ubuntu-24.04-arm","maxTotalSeconds":MAX_TOTAL_SECONDS,"goSeconds":GO_SECONDS,
              "postProcessReserveSeconds":POSTPROCESS_RESERVE_SECONDS,"processes":processes,
              "testsStarted":False,"nativeAppleExecuted":False,"privateCorpusPresent":False,
              "releasePromoted":False,"startedAt":owned.utc()}
    go_row = None
    owned.original(output/"execution-profile.original.json",profile_bytes)
    owned.original(output/"github-event.original.json",Path(environ["GITHUB_EVENT_PATH"]).read_bytes())
    with owned.WholeBudget(MAX_TOTAL_SECONDS-(time.monotonic()-STARTED),cleanup_seconds=8,final_reserve=POSTPROCESS_RESERVE_SECONDS) as budget:
        final_phase = False
        def check():
            budget.check(reserve=0 if final_phase else POSTPROCESS_RESERVE_SECONDS)
        def monitor():
            mem = {k:int(v.strip().split()[0])*1024 for k,v in
                   (line.split(":",1) for line in Path("/proc/meminfo").read_text().splitlines())}
            observed = {"root":shutil.disk_usage("/").free,"workspace":shutil.disk_usage(workspace).free,
                        "shm":shutil.disk_usage("/dev/shm").free,"memory":mem["MemAvailable"]}
            for key in minimum:
                minimum[key] = min(minimum[key],observed[key])
            require(all(observed[k]>=v for k,v in ORIGINAL_LIVE_FLOOR.items()), "ORIGINAL_F04_LIVE_CAPACITY")
            require(observed["workspace"]>=3000000000, "ADDITIONAL_EXISTING_HOSTED_DISK_FLOOR")
            return observed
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
        before = controller_before = None
        try:
            observed = monitor()
            require(all(observed[k]>=v for k,v in ORIGINAL_ADMISSION.items()), "ORIGINAL_F04_ADMISSION")
            require(len(os.sched_getaffinity(0))>=2 and observed["workspace"]>=8*1024**3 and
                    observed["memory"]>=4*1024**3, "ADDITIONAL_EXISTING_HOSTED_ADMISSION")
            before = snapshot(source,SOURCE,TREE)
            require(len(before["files"])==SOURCE_FILE_COUNT, "EXPECTED_SOURCE_FILE_COUNT")
            controller_before = snapshot(controller,controller_sha,selected=CONTROLLER_FILES)
            require(tuple(git(source,"source-parents","show","-s","--format=%P","HEAD").decode().split())==PARENTS,
                    "SOURCE_PARENTS")
            owned.original(output/"source-before.original.json",before)
            owned.original(output/"controller-before.original.json",controller_before)
            remote = git(source,"published-source-before","ls-remote","--heads","https://github.com/davidpovarsky/cherri.git","refs/heads/"+SOURCE_PROOF_BRANCH)
            require(remote.decode().split()==[SOURCE,"refs/heads/"+SOURCE_PROOF_BRANCH], "EXACT_PUBLISHED_SOURCE_REF")
            for path in CONTROLLER_FILES:
                target = output/"controller-originals"/path
                target.parent.mkdir(parents=True,exist_ok=True)
                owned.original(target,(controller/path).read_bytes())
            current_raw = (controller/(PREFIX+"current-346-identities.derived.json")).read_bytes()
            historical_raw = (controller/(PREFIX+"original-330-inventory.original.json")).read_bytes()
            original_owner = (controller/(PREFIX+"qualified-originals/owner.original.py")).read_bytes()
            original_config = (controller/(PREFIX+"qualified-originals/config.original.json")).read_bytes()
            require(sha(current_raw)==CURRENT_INVENTORY_SHA and sha(historical_raw)==ORIGINAL_INVENTORY_SHA and
                    sha(original_owner)==ORIGINAL_OWNER_SHA and sha(original_config)==ORIGINAL_CONFIG_SHA,
                    "EXACT_ORIGINAL_OWNER_CONFIG_AND_330_346_IDENTITY_EVIDENCE")
            current,historical = json.loads(current_raw),json.loads(historical_raw)
            original_contract = json.loads(original_config)
            require(original_contract["outerSeconds"]==240 and original_contract["goSeconds"]==180 and
                    original_contract["packages"]==PACKAGE_ARGS, "UNCHANGED_ORIGINAL_F04_COMMAND_BUDGET_AND_PACKAGES")
            require(current["original330"]==historical["original_f04_330"], "EXACT_ORIGINAL_330_IDENTITY_PROJECTION")
            parent_names = sorted({name for names in current["parents"].values() for name in names})
            require(len(parent_names)==27 and all(n.startswith("Test") and n.isidentifier() for n in parent_names),
                    "EXACT_27_VALID_PARENT_SELECTOR")
            selector = "^(?:"+"|".join(parent_names)+")$"
            command = ["go","test","-count=1","-json","-timeout=180s","-run",selector,*PACKAGE_ARGS]
            require(profile["command"]==command and set(parent_names).issubset(set(original_contract["parents"])),
                    "ORIGINAL_27_PARENT_COMMAND_FORM_NO_TRIMMING_DESCENDANTS")
            result["command"] = command
            selected_raw = (controller/(PREFIX+"selected-source-inputs/manifest.derived.json")).read_bytes()
            build_raw = (controller/(PREFIX+"selected-source-inputs/build-source-pins.derived.json")).read_bytes()
            require(sha(selected_raw)==SELECTED_SOURCE_MANIFEST_SHA and sha(build_raw)==BUILD_PINS_SHA,
                    "EXACT_SELECTED_SOURCE_INPUT_BYTES")
            selected,build_pins = json.loads(selected_raw),json.loads(build_raw)
            require(selected["source"]==SOURCE and selected["tree"]==TREE and selected["parents"]==list(PARENTS) and
                    selected["source_file_count"]==SOURCE_FILE_COUNT and selected["build_source_count"]==BUILD_SOURCE_COUNT and
                    selected["build_source_pins_sha256"]==BUILD_PINS_SHA and
                    selected["current_identity_inventory_sha256"]==CURRENT_INVENTORY_SHA and
                    selected["original_identity_inventory_sha256"]==ORIGINAL_INVENTORY_SHA,
                    "EXACT_SELECTED_SOURCE_IDENTITY")
            require(len(build_pins)==BUILD_SOURCE_COUNT and
                    set(build_pins)=={p for p in before["files"] if p.endswith(".go") or p in ("go.mod","go.sum")},
                    "COMPLETE_SELECTED_GO_BUILD_INPUT_SET")
            require(all(before["files"][p]["sha256"]==digest for p,digest in build_pins.items()), "ALL_CURRENT_GO_BUILD_PINS")
            require(selected["files"]==current["definingTestFiles"] and len(selected["files"])==9,
                    "ALL_NINE_UNCHANGED_F04_DEFINING_TEST_FILES")
            require(all(before["files"][p]["sha256"]==v["sha256"] and before["files"][p]["bytes"]==v["bytes"]
                        for p,v in selected["files"].items()), "PHYSICAL_CURRENT_F04_INPUTS_MATCH_ORIGINAL_IDENTITY_PROVENANCE")
            dependency_handoff = dependency.verify_handoff(before,controller_before,budget,monitor)
            env.update(dependency_handoff["environment"])
            require(env["GOPROXY"]=="off" and env["GOSUMDB"]=="off", "ORIGINAL_OFFLINE_F04_RETAINED")
            owned.original(output/"dependency-handoff.original.json",dependency_handoff)
            version = run("go-version",["go","version"]).decode().strip()
            require(version=="go version go1.24.13 linux/arm64", "PINNED_ORIGINAL_GO_VERSION")
            go_env = json.loads(run("go-environment",["go","env","-json","GOOS","GOARCH","CGO_ENABLED","GOVERSION","GOFLAGS","GOTOOLCHAIN","GOPROXY","GOSUMDB","GOMOD","GOCACHE","GOMODCACHE","GOPATH"]))
            require(go_env["GOOS"]=="linux" and go_env["GOARCH"]=="arm64" and
                    go_env["GOFLAGS"]=="-p=2 -mod=readonly" and go_env["GOTOOLCHAIN"]=="local" and
                    go_env["GOPROXY"]=="off" and go_env["GOSUMDB"]=="off", "ORIGINAL_F04_GO_ENVIRONMENT")
            require(all(go_env[k]==env[k] for k in ("GOCACHE","GOMODCACHE","GOPATH")),
                    "ORIGINAL_F04_USES_VERIFIED_ISOLATED_CACHE")
            env.update({k:go_env[k] for k in ("GOCACHE","GOMODCACHE","GOPATH")})
            executable = Path(shutil.which("go",path=env["PATH"])).resolve(strict=True)
            owned.original(output/"toolchain.original.json",{"version":version,"executable":str(executable),
                           "executable_binding":stable(executable),"environment":go_env,
                           "explicitGOMEMLIMIT":None,"explicitCGOOverride":None})
            owned.original(output/"environment.original.json",env)
            require(environ.get("RUNNER_ENVIRONMENT")=="github-hosted" and environ.get("RUNNER_OS")=="Linux" and
                    environ.get("RUNNER_ARCH")=="ARM64" and environ.get("GITHUB_JOB")=="actual-f04-focused-producer",
                    "EXACT_DEDICATED_HOSTED_JOB_IDENTITY")
            owned.original(output/"hosted-job-admission.original.json",{
                "schema":"cherri.f04-original.hosted-job-admission.v1",
                "basis":"DOCUMENTED_DEDICATED_GITHUB_HOSTED_SINGLE_JOB_CONTRACT",
                "runner_label":"ubuntu-24.04-arm","workflow_sha256":sha((controller/CONTROLLER_FILES[0]).read_bytes()),
                "controller_commit":controller_sha,"source_commit":SOURCE,"source_tree":TREE,
                "context":{key:environ.get(key) for key in ("GITHUB_REPOSITORY","GITHUB_RUN_ID","GITHUB_RUN_ATTEMPT","GITHUB_JOB","GITHUB_WORKFLOW_REF","GITHUB_WORKFLOW_SHA","GITHUB_REF","GITHUB_SHA","RUNNER_NAME","RUNNER_ENVIRONMENT","RUNNER_OS","RUNNER_ARCH")},
                "source_checkout_and_setup_go_precede_sole_producer":True,
                "provider_run_and_job_identity_require_independent_intake":True,
                "oracle_shared_host_observer_executed":False,"darwin_executed":False})
            observed = monitor()
            require(all(observed[k]>=v for k,v in ORIGINAL_ADMISSION.items()) and
                    observed["workspace"]>=8*1024**3 and observed["memory"]>=4*1024**3, "FRESH_ORIGINAL_AND_HOSTED_ADMISSION")
            result["goDispatchRequested"] = True
            try:
                stdout = run("focused-f04-go",command,GO_SECONDS)
            finally:
                candidates = [row for row in processes if row["argv"]==command]
                if candidates:
                    go_row = candidates[-1]
                    result["testsStarted"] = type(go_row.get("pid")) is int and go_row["pid"]>0
            require(go_row is not None, "ORIGINAL_GO_PROCESS_RECEIPT")
            stderr = (commands/(go_row["name"]+".stderr.original")).read_bytes()
            require(sha(stdout)==go_row["stdout"]["sha256"] and len(stdout)==go_row["stdout"]["bytes"] and
                    sha(stderr)==go_row["stderr"]["sha256"] and len(stderr)==go_row["stderr"]["bytes"],
                    "EXACT_COMPLETE_ORIGINAL_GO_STREAMS")
            owned.original(output/"go.stdout.original.jsonl",stdout)
            owned.original(output/"go.stderr.original.txt",stderr)
            result["goTests"] = validate_go(stdout,current,historical)
            result["status"] = "PASS_F04_CURRENT_SOURCE_27_PARENTS_346_IDENTITIES_ONLY"
            check()
        except BaseException as error:
            result["status"] = "FAILED"
            result["error"] = {"type":type(error).__name__,"message":str(error),"traceback":traceback.format_exc()}
        finally:
            result["mainPhaseElapsedSeconds"] = time.monotonic()-STARTED
            try:
                final_phase = True
                with budget.finalizing():
                    after = snapshot(source,SOURCE,TREE,finalizing=True)
                    owned.original(output/"source-after.original.json",after)
                    controller_after = snapshot(controller,controller_sha,selected=CONTROLLER_FILES,finalizing=True)
                    owned.original(output/"controller-after.original.json",controller_after)
                    require(before==after and controller_before==controller_after, "SOURCE_OR_CONTROLLER_CHANGED")
                    require(sha(helper.read_bytes())==HELPER_SHA, "HELPER_CHANGED")
                    result["sourceUnchanged"] = True
            except BaseException as error:
                result["closingError"] = {"type":type(error).__name__,"message":str(error)}
                result["status"] = "FAILED"
            if dependency_handoff is not None:
                try:
                    with budget.finalizing():
                        result["dependencyCacheAfter"] = dependency.verify_cache_unchanged(dependency_handoff,budget,monitor)
                except BaseException as error:
                    result["dependencyCacheClosingError"] = {"type":type(error).__name__,"message":str(error)}
                    result["status"] = "FAILED"
            else:
                result["dependencyCacheAfter"] = {"status":"NOT_ADMITTED"}
            elapsed = time.monotonic()-STARTED
            accepted = (result["status"]=="PASS_F04_CURRENT_SOURCE_27_PARENTS_346_IDENTITIES_ONLY" and
                        result.get("sourceUnchanged") is True and not result.get("closingError") and
                        result["mainPhaseElapsedSeconds"]<=MAX_TOTAL_SECONDS-POSTPROCESS_RESERVE_SECONDS and
                        elapsed<=MAX_TOTAL_SECONDS and budget.cancel_signal is None and not budget.alarm_fired and
                        go_row is not None and go_row["status"]=="PASS" and go_row["exitCode"]==0 and
                        go_row["cleanup"]["after"]["state"]=="ABSENT" and go_row["cleanup"]["signals"]==[])
            if not accepted:
                result["status"] = "FAILED"
            result.update(controllerAccepted=accepted,minimumCapacity=minimum,finishedAt=owned.utc(),
                          elapsedSeconds=elapsed,exitCode=0 if accepted else 1)
            receipt = owned.original(output/"result.original.json",result)
            if time.monotonic()-STARTED>MAX_TOTAL_SECONDS:
                owned.original(output/"controller-postprocess-failure.original.json",
                               {"status":"FAILED_TOTAL_DEADLINE","elapsed_seconds":time.monotonic()-STARTED,
                                "max_total_seconds":MAX_TOTAL_SECONDS})
                return 1
            print(json.dumps({"path":str(output/"result.original.json"),"sha256":receipt["sha256"],
                              "status":result["status"],"source":SOURCE,"controllerAccepted":accepted}))
    return 0 if result["controllerAccepted"] else 1

if __name__ == "__main__":
    raise SystemExit(main())
