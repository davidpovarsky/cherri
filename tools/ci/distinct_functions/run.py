"""GCP AMD64 transport of the original three public build commands.
The original 25 process groups and 1200/180/8/35 limits remain.
This is a new host route; it supplies no Oracle B01 or native credit.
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

sys.dont_write_bytecode = True
SOURCE = "10fb71d70414509aceeeaf12c0e26f26992c5b8e"
TREE = "a5aeff6a54591643e0495fb5af7fcafa9a444896"
PARENTS = ("cb123984ed91f99a8e26e7e3d25adb77c40cc0f4",)
BRANCH = "probe/cherri-p10r15-gcp-public-binaries-10fb71d-20261130"
SOURCE_FILES = 8450
GCP_CONTEXT_SHA = "395d133a3fb3db5c964ca7b43cf42b022eb957fa416227188dda0ddc01624c65"
HELPER_SHA = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
PREFIX = "tools/ci/distinct_functions/"
CONTROLLER_FILES = [".github/workflows/p10r15-distinct-functions.yml", PREFIX+"run.py", PREFIX+"owned_source_process.py", PREFIX+"gcp_runtime.py"]

def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def validate_go(raw, packages, required):
    events = [json.loads(line) for line in raw.decode("utf-8").splitlines() if line.strip()]
    require(events and all(type(e) is dict for e in events), "ORIGINAL_GO_EVENTS")
    require(not any(e.get("Action") in ("fail", "skip") for e in events), "FAILED_OR_SKIPPED_GO_EVENT")
    passed_packages = [e["Package"] for e in events if e.get("Action") == "pass" and not e.get("Test")]
    require(sorted(passed_packages) == sorted(packages), "EXACT_COMPLETE_PACKAGE_TERMINALS")
    passed = [(e["Package"], e["Test"]) for e in events if e.get("Action") == "pass" and e.get("Test")]
    require(len(passed) == len(set(passed)), "DUPLICATE_NAMED_TERMINAL")
    for package, name in required:
        require(passed.count((package, name)) == 1, "MISSING_REQUIRED_PARENT:"+name)
    return {"packages": passed_packages, "namedPasses": len(passed), "requiredParents": required,
            "failed": 0, "skipped": 0, "originalStreamSHA256": sha(raw)}


def main():
    require(len(sys.argv) == 4, "EXACT_GCP_RUNTIME_BINDING_ARGUMENTS")
    context_path = Path(__file__).resolve(strict=True).with_name("gcp_runtime.py")
    require(sha(context_path.read_bytes()) == GCP_CONTEXT_SHA, "REVIEWED_GCP_CONTEXT_BYTES")
    spec = importlib.util.spec_from_file_location("public3_gcp_runtime", context_path)
    gcp = importlib.util.module_from_spec(spec); spec.loader.exec_module(gcp)
    ctx = gcp.runtime(sys.argv, "public3")
    binding = ctx["binding"]
    require((binding["source"],binding["tree"],tuple(binding["parents"]),binding["controllerBranch"],binding["sourceFileCount"]) ==
            (SOURCE,TREE,PARENTS,BRANCH,SOURCE_FILES), "EXACT_REVIEWED_SOURCE_BINDING")
    environ = gcp.environment(ctx, ctx["temporaryRoot"]/(binding["outputName"]+"-build-cache"),
                              ctx["temporaryRoot"]/(binding["outputName"]+"-tmp"),
                              ctx["temporaryRoot"]/(binding["outputName"]+"-gopath"))
    controller_sha = ctx["controllerSHA"]
    controller, source = ctx["controller"], ctx["source"]
    for directory in (controller, source):
        require(directory.resolve(strict=True) == directory and (directory/".git").is_dir() and
                not (directory/".git/objects/info/alternates").exists() and
                not (directory/".git/info/grafts").exists(), "ORDINARY_SEPARATE_SOURCE")
    helper = controller/(PREFIX+"owned_source_process.py")
    require(sha(helper.read_bytes()) == HELPER_SHA, "UNCHANGED_QUALIFIED_PROCESS_OWNER")
    spec = importlib.util.spec_from_file_location("distinct_function_owned_process", helper)
    owned = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(owned)
    output = ctx["output"]
    output.mkdir(mode=0o700)
    commands, products = output/"commands", output/"products"
    commands.mkdir(mode=0o700)
    products.mkdir(mode=0o700)
    temporary = Path(environ["TMPDIR"])
    temporary.mkdir(mode=0o700)
    for directory in (Path(environ["GOCACHE"]),Path(environ["GOPATH"])):
        directory.mkdir(mode=0o700)
    env = dict(environ)
    env.update(PYTHONDONTWRITEBYTECODE="1", GOMAXPROCS="2", GOFLAGS="-p=2 -mod=readonly",
               GOTOOLCHAIN="local", GOENV="off", GOWORK="off", GOTELEMETRY="off",
               GIT_NO_REPLACE_OBJECTS="1", GIT_OPTIONAL_LOCKS="0", GIT_TERMINAL_PROMPT="0",
               TMPDIR=str(temporary), GOTMPDIR=str(temporary), CGO_ENABLED="1", GOMEMLIMIT="1GiB")
    processes = []
    minimum = {"disk": shutil.disk_usage(output).free, "memory": 1 << 62}
    result = {"schema":"cherri-gcp-amd64-public-binaries-build-only/1", "status":"FAILED",
              "source":SOURCE, "tree":TREE, "sourceParents":list(PARENTS), "controller":controller_sha,
              "executionId":ctx["executionId"], "attempt":1, "hostId":ctx["hostId"], "branch":BRANCH,
              "runtimeBindingSHA256":ctx["bindingSHA256"], "executionTransport":"GCP_LOCAL_OWNED_PROCESS",
              "originalCommandAuthority":"00572ac5211c8fd88aacce9625f483469372ba5e",
              "oracleB01Acceptance":False,
              "host":{"system":platform.system(), "machine":platform.machine(), "release":platform.release(),
                      "python":platform.python_version(), "libc":os.confstr("CS_GNU_LIBC_VERSION"), "availableProcessors":len(os.sched_getaffinity(0))}, "runner":"development-server-linux-amd64",
              "wholeOwnerSeconds":1200, "processes":processes, "goTests":[],
              "componentProducerMethodsExecuted":False, "goTestExecutionStatus":"NOT_RUN_BUILD_ONLY",
              "full179Executed":False, "nativeAppleExecuted":False, "providerInvoked":False,
              "privateCorpusPresent":False, "releasePromoted":False, "startedAt":owned.utc()}
    owned.original(output/"execution-binding.original.json", ctx["bindingRaw"])
    with owned.WholeBudget(1200, cleanup_seconds=8, final_reserve=35) as budget:
        def monitor():
            mem = {k:int(v.strip().split()[0])*1024 for k,v in
                   (line.split(":",1) for line in Path("/proc/meminfo").read_text().splitlines())}
            observed = {"disk":shutil.disk_usage(output).free,"memory":mem["MemAvailable"]}
            for key in minimum:
                minimum[key] = min(minimum[key],observed[key])
            require(observed["disk"] >= 2*1024**3 and observed["memory"] >= 1024**3, "HOSTED_LIVE_CAPACITY")
        def run(name, argv, seconds=20, finalizing=False, override=None):
            actual_name = "%03d-%s"%(len(processes)+1,name)
            row = owned.run_owned(argv, cwd=source, env={**env, **(override or {})},
                                  output=commands, name=actual_name, budget=budget,
                                  seconds=seconds, monitor=monitor,
                                  post_reserve=2 if finalizing else None)
            processes.append(row)
            owned.require_success(row)
            require(row["cleanup"]["parentReaped"] and row["cleanup"]["after"]["state"] == "ABSENT",
                    "OWNED_GROUP_REAPED_AND_ABSENT")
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
                    budget.check()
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
        before=controller_before=preparations_before=cache_before=None
        try:
            monitor()
            require(result["host"]["availableProcessors"] >= 2 and minimum["disk"] >= 8*1024**3 and
                    minimum["memory"] >= 4*1024**3, "TWO_WORKER_PUBLIC_BUILD_ADMISSION")
            preparations_before=gcp.preparations(ctx,budget.check)
            cache_before=gcp.cache_inventory(ctx["moduleCache"],budget.check,monitor)
            require(cache_before["fileCount"]>0,"GENUINE_VERIFIED_GCP_MODULE_SEED")
            owned.original(output/"gcp-preparations-before.original.json",preparations_before)
            owned.original(output/"module-cache-before.original.json",cache_before)
            before=snapshot(source,SOURCE,TREE)
            require(len(before["files"])==SOURCE_FILES,"EXPECTED_SOURCE_FILE_COUNT")
            controller_before=snapshot(controller,controller_sha,selected=CONTROLLER_FILES)
            require(tuple(git(source,"source-parents","show","-s","--format=%P","HEAD").decode().split())==PARENTS,"SOURCE_PARENTS")
            require(controller_before["tree"]==ctx["controllerTree"],"EXACT_PUBLISHED_GCP_CONTROLLER_TREE")
            result["dependencyClosure"]=gcp.dependency_closure(before)
            owned.original(output/"source-before.original.json",before)
            owned.original(output/"controller-before.original.json",controller_before)
            for path in CONTROLLER_FILES:
                target=output/"controller-originals"/path
                target.parent.mkdir(parents=True,exist_ok=True)
                owned.original(target,(controller/path).read_bytes())
            version=run("go-version",["go","version"]).decode().strip()
            require(version=="go version go1.24.13 linux/amd64","PINNED_GO_TOOLCHAIN")
            result["goVersion"]=version
            result["goEnvironment"]=json.loads(run("go-environment",["go","env","-json","GOOS","GOARCH","CGO_ENABLED","GOVERSION","GOFLAGS","GOTOOLCHAIN","GOMOD","GOCACHE","GOMODCACHE"]))
            observed_env=result["goEnvironment"]
            require(observed_env["GOOS"]=="linux" and observed_env["GOARCH"]=="amd64" and
                    observed_env["CGO_ENABLED"]=="1" and observed_env["GOVERSION"]=="go1.24.13" and
                    observed_env["GOFLAGS"]=="-p=2 -mod=readonly" and observed_env["GOTOOLCHAIN"]=="local" and
                    observed_env["GOMOD"]==str(source/"go.mod") and
                    all(observed_env[k]==env[k] for k in ("GOCACHE","GOMODCACHE")),"EXACT_GCP_BUILD_ENVIRONMENT")
            run("compile-original-test-package",["go","test","-c","-buildvcs=true","-o",str(products/"cherri.test"),"."],180)
            for name,package in (("cherri","."),("cherri-migrate","./cmd/cherri-migrate")):
                run("build-"+name,["go","build","-trimpath","-buildvcs=true","-o",str(products/name),package],180,override={"CGO_ENABLED":"0"})
            result["products"]={}
            for name in ("cherri.test","cherri","cherri-migrate"):
                info=run("build-info-"+name,["go","version","-m",str(products/name)])
                require(b"vcs.revision="+SOURCE.encode() in info and b"vcs.modified=false" in info,
                        "CLEAN_ORIGINAL_BINARY_BUILD_INFO")
                result["products"][name]=stable(products/name)
            result["status"]="PASS_PUBLIC_BINARIES_ONLY"
        except BaseException as error:
            result["error"]={"type":type(error).__name__,"message":str(error),"traceback":traceback.format_exc()}
        finally:
            try:
                with budget.finalizing():
                    after=snapshot(source,SOURCE,TREE,finalizing=True)
                    owned.original(output/"source-after.original.json",after)
                    controller_after=snapshot(controller,controller_sha,selected=CONTROLLER_FILES,finalizing=True)
                    owned.original(output/"controller-after.original.json",controller_after)
                    require(before==after and controller_before==controller_after,"SOURCE_OR_CONTROLLER_CHANGED")
                    require(sha(helper.read_bytes())==HELPER_SHA,"HELPER_CHANGED")
                    require(sha(context_path.read_bytes())==GCP_CONTEXT_SHA,"GCP_CONTEXT_CHANGED")
                    preparations_after=gcp.preparations(ctx,budget.check)
                    cache_after=gcp.require_exact_cache(ctx["moduleCache"],cache_before,budget.check,monitor)
                    require(preparations_after==preparations_before and gcp.runtime(sys.argv,"public3")["bindingRaw"]==ctx["bindingRaw"],"GCP_PREPARATION_OR_BINDING_CHANGED")
                    owned.original(output/"gcp-preparations-after.original.json",preparations_after)
                    owned.original(output/"module-cache-after.original.json",cache_after)
                    result["gcpRuntimeAndModuleSeedUnchanged"]=True
                    result["sourceUnchanged"]=True
            except BaseException as error:
                result["closingError"]={"type":type(error).__name__,"message":str(error)}
                result["status"]="FAILED"
            result["minimumCapacity"]=minimum
            result["finishedAt"]=owned.utc()
            receipt=owned.original(output/"result.original.json",result)
            print(json.dumps({"path":str(output/"result.original.json"),"sha256":receipt["sha256"],
                              "status":result["status"],"source":SOURCE,
                              "goTests":result["goTests"],"error":result.get("error"),
                              "closingError":result.get("closingError")}))
    return 0 if result["status"]=="PASS_PUBLIC_BINARIES_ONLY" else 1


if __name__ == "__main__":
    raise SystemExit(main())
