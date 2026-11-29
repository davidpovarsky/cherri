"""Execute the complete language-docs package from the exact selected compiler source.

This scoped route reuses the qualified focused Go JSON command budget and the
unchanged process owner, source snapshots, toolchain, and resource thresholds.
It produces no public binaries and grants no whole-suite or native acceptance.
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
SOURCE = "0e55a8542e061947faf8c3b701a5199e04ba366c"
TREE = "edaa83c9360e7b7abdc3d2cf4c43b4eb9f25b0fb"
PARENTS = ("5cc07405d2288c2a9648ff8ba0a4bcfed931b218",)
BRANCH = "probe/cherri-p10r15-language-docs-package-0e55a85-20261129"
HELPER_SHA = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
DOCS_PACKAGE = "github.com/electrikmilk/cherri/tools/language-docs"
DEPENDENCY_SHA = "72141911759dc2ac4682f26c8fee3669e719aeb2c5606660c7e6daa7d3dd93e2"
REQUIRED_PARENTS = [
    "TestGeneratedReferenceIncludesSeparateMacroContracts",
    "TestP15D01AllGeneratedSignaturesAndCategories",
    "TestP15D01CheckGateProducesAndRejectsFaults",
    "TestP15D01PrimaryParameterContract",
    "TestP15D01ScopedBlockMetadataDoesNotChangeOrdinarySignatures",
    "TestP15D01ScopedBlockReferenceUsesCanonicalMetadata",
    "TestP15D01ScopedBlockTypedHeaders",
    "TestP15D01ScopedMacroDialectAndBodyContract"
]
REQUIRED_IDENTITIES = [
    "TestGeneratedReferenceIncludesSeparateMacroContracts",
    "TestP15D01AllGeneratedSignaturesAndCategories",
    "TestP15D01CheckGateProducesAndRejectsFaults",
    "TestP15D01CheckGateProducesAndRejectsFaults/block_header",
    "TestP15D01CheckGateProducesAndRejectsFaults/block_input_type",
    "TestP15D01CheckGateProducesAndRejectsFaults/block_optionality",
    "TestP15D01CheckGateProducesAndRejectsFaults/callable_identity",
    "TestP15D01CheckGateProducesAndRejectsFaults/extra_section",
    "TestP15D01CheckGateProducesAndRejectsFaults/macro_identity",
    "TestP15D01CheckGateProducesAndRejectsFaults/missing_category",
    "TestP15D01CheckGateProducesAndRejectsFaults/optional_primary",
    "TestP15D01CheckGateProducesAndRejectsFaults/return_type",
    "TestP15D01CheckGateProducesAndRejectsFaults/scoped_dialect",
    "TestP15D01CheckGateProducesAndRejectsFaults/scoped_void_result",
    "TestP15D01CheckGateProducesAndRejectsFaults/typed_default",
    "TestP15D01CheckGateProducesAndRejectsFaults/wire_key",
    "TestP15D01PrimaryParameterContract",
    "TestP15D01ScopedBlockMetadataDoesNotChangeOrdinarySignatures",
    "TestP15D01ScopedBlockReferenceUsesCanonicalMetadata",
    "TestP15D01ScopedBlockTypedHeaders",
    "TestP15D01ScopedBlockTypedHeaders/optional_nested",
    "TestP15D01ScopedBlockTypedHeaders/optional_zero",
    "TestP15D01ScopedBlockTypedHeaders/required_ordered",
    "TestP15D01ScopedBlockTypedHeaders/required_zero",
    "TestP15D01ScopedMacroDialectAndBodyContract",
    "TestP15D01ScopedMacroDialectAndBodyContract/cache",
    "TestP15D01ScopedMacroDialectAndBodyContract/measure",
    "TestP15D01ScopedMacroDialectAndBodyContract/paginate"
]
PREFIX = "tools/ci/language_docs_package/"
CONTROLLER_FILES = [".github/workflows/p10r15-language-docs-package.yml", PREFIX+"run.py", PREFIX+"owned_source_process.py",
                    PREFIX+"module_prerequisite.py", PREFIX+"dependency-binding.original.json"]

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
    helper = controller/(PREFIX+"owned_source_process.py")
    require(sha(helper.read_bytes()) == HELPER_SHA, "UNCHANGED_QUALIFIED_PROCESS_OWNER")
    spec = importlib.util.spec_from_file_location("distinct_function_owned_process", helper)
    owned = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(owned)
    dependency_path = controller/(PREFIX+"module_prerequisite.py")
    require(sha(dependency_path.read_bytes()) == DEPENDENCY_SHA, "EXACT_SHARED_PREREQUISITE_ROLE")
    dependency_spec = importlib.util.spec_from_file_location("language_docs_module_prerequisite", dependency_path)
    dependency = importlib.util.module_from_spec(dependency_spec)
    dependency_spec.loader.exec_module(dependency)
    dependency_handoff = None
    output = Path(environ["RUNNER_TEMP"]).resolve(strict=True)/"cherri-language-docs-package-0e55a85"
    output.mkdir(mode=0o700)
    commands = output/"commands"
    commands.mkdir(mode=0o700)
    temporary = output.parent/"cherri-language-docs-package-0e55a85-tmp"
    temporary.mkdir(mode=0o700)
    env = {key: environ[key] for key in ("PATH", "HOME", "LANG", "LC_ALL", "LC_CTYPE", "TZ", "GOCACHE", "GOMODCACHE") if key in environ}
    env.update(PYTHONDONTWRITEBYTECODE="1", GOMAXPROCS="2", GOFLAGS="-p=2 -mod=readonly",
               GOTOOLCHAIN="local", GOENV="off", GOWORK="off", GOTELEMETRY="off",
               GIT_NO_REPLACE_OBJECTS="1", GIT_OPTIONAL_LOCKS="0", GIT_TERMINAL_PROMPT="0",
               TMPDIR=str(temporary), GOTMPDIR=str(temporary), CGO_ENABLED="1", GOMEMLIMIT="1GiB", GOPROXY="off", GOSUMDB="off")
    processes = []
    minimum = {"disk": shutil.disk_usage(output).free, "memory": 1 << 62}
    result = {"schema":"cherri-complete-language-docs-package/1", "status":"FAILED",
              "source":SOURCE, "tree":TREE, "sourceParents":list(PARENTS), "controller":controller_sha,
              "runId":int(environ["GITHUB_RUN_ID"]), "attempt":1, "event":"create", "branch":BRANCH,
              "host":{"system":platform.system(), "machine":platform.machine(), "release":platform.release(),
                      "python":platform.python_version(), "libc":os.confstr("CS_GNU_LIBC_VERSION"), "availableProcessors":len(os.sched_getaffinity(0))}, "runner":"ubuntu-24.04-arm",
              "wholeOwnerSeconds":1200, "processes":processes, "goTests":[],
              "componentProducerMethodsExecuted":False, "goTestExecutionStatus":"NOT_RUN_LANGUAGE_DOCS_PACKAGE",
              "languageDocsPackageOnly":True, "publicProductsBuilt":False,
              "full179Executed":False, "nativeAppleExecuted":False, "providerInvoked":False,
              "privateCorpusPresent":False, "releasePromoted":False, "startedAt":owned.utc()}
    owned.original(output/"github-event.original.json", Path(environ["GITHUB_EVENT_PATH"]).read_bytes())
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
        before=controller_before=None
        try:
            monitor()
            require(result["host"]["availableProcessors"] >= 2 and minimum["disk"] >= 8*1024**3 and
                    minimum["memory"] >= 4*1024**3, "TWO_WORKER_PUBLIC_BUILD_ADMISSION")
            before=snapshot(source,SOURCE,TREE)
            require(len(before["files"])==8214,"EXPECTED_SOURCE_FILE_COUNT")
            controller_before=snapshot(controller,controller_sha,selected=CONTROLLER_FILES)
            require(tuple(git(source,"source-parents","show","-s","--format=%P","HEAD").decode().split())==PARENTS,"SOURCE_PARENTS")
            owned.original(output/"source-before.original.json",before)
            owned.original(output/"controller-before.original.json",controller_before)
            for path in CONTROLLER_FILES:
                target=output/"controller-originals"/path
                target.parent.mkdir(parents=True,exist_ok=True)
                owned.original(target,(controller/path).read_bytes())
            dependency_handoff = dependency.verify_handoff(before, controller_before, budget, monitor)
            env.update(dependency_handoff["environment"])
            require(env["GOPROXY"]=="off" and env["GOSUMDB"]=="off", "OFFLINE_VERIFIED_MODULE_CACHE")
            owned.original(output/"dependency-handoff.original.json", dependency_handoff)
            version=run("go-version",["go","version"]).decode().strip()
            require(version=="go version go1.24.13 linux/arm64","PINNED_GO_TOOLCHAIN")
            result["goVersion"]=version
            result["goEnvironment"]=json.loads(run("go-environment",["go","env","-json","GOOS","GOARCH","CGO_ENABLED","GOVERSION","GOFLAGS","GOTOOLCHAIN","GOMOD","GOCACHE","GOMODCACHE","GOPATH","GOPROXY","GOSUMDB"]))
            go_env=result["goEnvironment"]
            require(all(go_env[k]==env[k] for k in ("GOCACHE","GOMODCACHE","GOPATH")) and
                    go_env["GOPROXY"]=="off" and go_env["GOSUMDB"]=="off", "EXACT_ISOLATED_OFFLINE_CACHE_ENVIRONMENT")
            actual=run("complete-language-docs-package",["go","test","-count=1","-json","-timeout=15m",
                "./tools/language-docs"],930)
            summary=validate_go(actual,[DOCS_PACKAGE],[(DOCS_PACKAGE,name) for name in REQUIRED_IDENTITIES])
            events=[json.loads(line) for line in actual.decode("utf-8").splitlines() if line.strip()]
            passed=sorted(e["Test"] for e in events if e.get("Action")=="pass" and e.get("Test"))
            started=sorted(e["Test"] for e in events if e.get("Action")=="run" and e.get("Test"))
            require(started==passed==REQUIRED_IDENTITIES and sorted(name for name in passed if "/" not in name)==REQUIRED_PARENTS,
                    "COMPLETE_LANGUAGE_DOCS_RUN_PASS_ALL_EIGHT_PARENTS_TWENTY_EIGHT_IDENTITIES")
            summary["requiredNamedParents"]=REQUIRED_PARENTS
            summary["actualNamedEvents"]=passed
            result["goTests"].append(summary)
            result["goTestExecutionStatus"]="PASS_COMPLETE_LANGUAGE_DOCS_PACKAGE"
            result["status"]="PASS_COMPLETE_LANGUAGE_DOCS_PACKAGE_ONLY"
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
                    result["sourceUnchanged"]=True
            except BaseException as error:
                result["closingError"]={"type":type(error).__name__,"message":str(error)}
                result["status"]="FAILED"
            if dependency_handoff is not None:
                try:
                    with budget.finalizing():
                        result["dependencyCacheAfter"] = dependency.verify_cache_unchanged(dependency_handoff, budget, monitor)
                except BaseException as error:
                    result["dependencyCacheClosingError"] = {"type":type(error).__name__,"message":str(error)}
                    result["status"] = "FAILED"
            else:
                result["dependencyCacheAfter"] = {"status":"NOT_ADMITTED"}
            result["minimumCapacity"]=minimum
            result["finishedAt"]=owned.utc()
            receipt=owned.original(output/"result.original.json",result)
            print(json.dumps({"path":str(output/"result.original.json"),"sha256":receipt["sha256"],
                              "status":result["status"],"source":SOURCE,
                              "goTests":result["goTests"],"error":result.get("error"),
                              "closingError":result.get("closingError")}))
    return 0 if result["status"]=="PASS_COMPLETE_LANGUAGE_DOCS_PACKAGE_ONLY" else 1


if __name__ == "__main__":
    raise SystemExit(main())
