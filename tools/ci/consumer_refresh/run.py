"""Run the original compiler/docs consumer refresh on one exact selected source.

This hosted adapter keeps the original 360-second producer budget and its
150/10/30/120/30-second build, metadata, capabilities and docs commands.
Generated reference and manifest outputs are proposals; no docs pin, source,
installed consumer or release is adopted by this execution.
"""
from pathlib import Path
import ast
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
SOURCE = "5cc07405d2288c2a9648ff8ba0a4bcfed931b218"
TREE = "18b79e4f146479e848fe88c527fde9b1b9e9ca8d"
PARENTS = ("a0ffd2b439eb38417bff6bede8de71f56627295f",)
BRANCH = "probe/cherri-p10r15-consumer-refresh-5cc0740-20261129"
HELPER_SHA = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
DEPENDENCY_SHA = "0f1106f30a9b210eab9b1397883472827917c3000a21526a4bfab5eb82cbf5b7"
PREFIX = "tools/ci/consumer_refresh/"
CONTROLLER_FILES = [".github/workflows/p10r15-consumer-refresh.yml", PREFIX+"run.py", PREFIX+"owned_source_process.py",
                    PREFIX+"module_prerequisite.py", PREFIX+"dependency-binding.original.json"]
VALIDATOR_PATH = "tools/p10r15/refresh_macro_consumer_contract.py"
VALIDATOR_SHA = "74cafb8189958b797dd62057991f16417162e2d4008695a0d058fa6a13135a0f"
C0_RAW_PINS = {
    "docs/apple-runtime/p10/p10-505-execution-evidence.json": "ba24723f8a6f39212a959aaf6930a69e798a07f662d012d72df6643f541aa342",
    "docs/apple-runtime/p10/p10-505-parameter-contract-evidence.json": "1227a09eaa4de8ff8ce2daa8f9bf24d34ef48295cb48a3029ae1e0ec1707a6d1",
}
MACROS = ("cache", "debugAssert", "debugClearLogs", "debugExport",
          "debugExportTrace", "debugFinish", "debugLog", "debugLogPrevious",
          "debugShowLogs", "debugStartTimer", "debugStopTimer", "debugTrace",
          "debugTraceEvent", "measure", "paginate", "require")

def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def strict_json(raw):
    def unique(pairs):
        out = {}
        for key, value in pairs:
            if key in out:
                raise ValueError("duplicate JSON key: " + key)
            out[key] = value
        return out
    return json.loads(raw, object_pairs_hook=unique,
                      parse_constant=lambda value: (_ for _ in ()).throw(
                          ValueError("nonfinite JSON token: " + value)))


def validate_products(capabilities, manifest, reference):
    if not isinstance(capabilities, dict) or not isinstance(manifest, dict):
        raise ValueError("capabilities and manifest must be objects")
    expected_versions = {"languageVersion": "2.0", "catalogSchemaVersion": "3.0"}
    for key, expected in expected_versions.items():
        if capabilities.get(key) != expected:
            raise ValueError("capability version differs: " + key)
    for key in ("schemaFingerprint", "codecFingerprint", "macroFingerprint"):
        value = capabilities.get(key)
        if not isinstance(value, str) or not re.fullmatch(r"[0-9a-f]{64}", value):
            raise ValueError("invalid capability identity: " + key)
    if type(capabilities.get("actionCount")) is not int or capabilities["actionCount"] != 505:
        raise ValueError("actual native catalog count is not 505")
    macros = capabilities.get("compilerMacros")
    if not isinstance(macros, list) or any(not isinstance(item, dict) for item in macros):
        raise ValueError("compiler macros are not an actual descriptor array")
    names = [item.get("callableName") for item in macros]
    if names != list(MACROS):
        raise ValueError("actual macro inventory differs from the original 16-name selection")
    for key in ("compilerCommit", "docsCommit"):
        if not isinstance(manifest.get(key), str) or not re.fullmatch(r"[0-9a-f]{40}", manifest[key]):
            raise ValueError("manifest source pin is not immutable: " + key)
    for title, key in (("Schema Fingerprint", "schemaFingerprint"),
                       ("Compiler Macro Fingerprint", "macroFingerprint")):
        found = re.findall(r"^\*\*" + re.escape(title) + r":\*\* \x60([0-9a-f]{64})\x60 *$",
                           reference, re.MULTILINE)
        if found != [capabilities[key]]:
            raise ValueError("generated docs identity differs: " + key)
    if re.findall(r"^\*\*Total Actions:\*\* (\d+) *$", reference, re.MULTILINE) != ["505"]:
        raise ValueError("generated docs native count differs")
    if re.findall(r"^\*\*Compiler Macros:\*\* (\d+) *$", reference, re.MULTILINE) != ["16"]:
        raise ValueError("generated docs macro count differs")
    marker = "## Compiler macros\n"
    if reference.count(marker) != 1:
        raise ValueError("generated docs must have one original macro section")
    macro_part = reference.split(marker, 1)[1]
    headings = re.findall(r"^### \x60([^\x60]+)\x60$", macro_part, re.MULTILINE)
    if headings != list(MACROS):
        raise ValueError("generated macro headings differ from actual capabilities")
    # Pins describe the immutable source actually used, never a newer digest
    # coupled to the former compiler commit. The docs pin remains historical.
    proposed = dict(manifest)
    for key in ("languageVersion", "catalogSchemaVersion", "schemaFingerprint",
                "codecFingerprint", "macroFingerprint"):
        proposed[key] = capabilities[key]
    proposed["compilerCommit"] = SOURCE
    return proposed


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
    spec = importlib.util.spec_from_file_location("consumer_refresh_owned_process", helper)
    owned = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(owned)
    dependency_path=controller/(PREFIX+"module_prerequisite.py")
    require(sha(dependency_path.read_bytes())==DEPENDENCY_SHA,"EXACT_SHARED_PREREQUISITE_ADAPTER")
    dependency_spec=importlib.util.spec_from_file_location("consumer_refresh_module_prerequisite",dependency_path)
    dependency=importlib.util.module_from_spec(dependency_spec)
    dependency_spec.loader.exec_module(dependency)
    dependency_handoff=None
    output = Path(environ["RUNNER_TEMP"]).resolve(strict=True)/"cherri-consumer-refresh-5cc0740"
    output.mkdir(mode=0o700)
    commands, products = output/"commands", output/"products"
    commands.mkdir(mode=0o700)
    products.mkdir(mode=0o700)
    temporary = output.parent/"cherri-consumer-refresh-tmp-5cc0740"
    temporary.mkdir(mode=0o700)
    env = {key: environ[key] for key in ("PATH", "HOME", "LANG", "LC_ALL", "LC_CTYPE", "TZ", "GOCACHE", "GOMODCACHE") if key in environ}
    env.update(PYTHONDONTWRITEBYTECODE="1", GOMAXPROCS="2", GOFLAGS="-p=2 -mod=readonly",
               GOTOOLCHAIN="local", GOENV="off", GOWORK="off", GOTELEMETRY="off",
               GIT_NO_REPLACE_OBJECTS="1", GIT_OPTIONAL_LOCKS="0", GIT_TERMINAL_PROMPT="0",
               TMPDIR=str(temporary), GOTMPDIR=str(temporary), CGO_ENABLED="1", GOMEMLIMIT="1GiB",
               GOPROXY="off", GOSUMDB="off")
    processes = []
    storage_paths = {"output": output, "temporary": temporary, "source": source}
    minimum = {"disk": min(shutil.disk_usage(p).free for p in storage_paths.values()),
               "memory": 1 << 62, "shm": shutil.disk_usage("/dev/shm").free}
    result = {"schema":"cherri-original-consumer-refresh-hosted/1", "status":"FAILED",
              "source":SOURCE, "tree":TREE, "sourceParents":list(PARENTS), "controller":controller_sha,
              "runId":int(environ["GITHUB_RUN_ID"]), "attempt":1, "event":"create", "branch":BRANCH,
              "host":{"system":platform.system(), "machine":platform.machine(), "release":platform.release(),
                      "python":platform.python_version(), "libc":os.confstr("CS_GNU_LIBC_VERSION"), "availableProcessors":len(os.sched_getaffinity(0))}, "runner":"ubuntu-24.04-arm",
              "wholeOwnerSeconds":360, "processes":processes, "goTests":[],
              "originalConsumerProducerSHA256":VALIDATOR_SHA,
              "manifestStatus":"PROPOSAL_ONLY_DOCS_PIN_NOT_SYNCHRONIZED",
              "currentConsumerAcceptance":False, "docsPublished":False,
              "componentAcceptanceMethodsExecuted":False, "goTestExecutionStatus":"NOT_RUN_CONSUMER_PRODUCERS_ONLY",
              "full179Executed":False, "nativeAppleExecuted":False, "providerInvoked":False,
              "privateCorpusPresent":False, "releasePromoted":False, "startedAt":owned.utc()}
    owned.original(output/"github-event.original.json", Path(environ["GITHUB_EVENT_PATH"]).read_bytes())
    with owned.WholeBudget(360, cleanup_seconds=8, final_reserve=30) as budget:
        def monitor():
            mem = {k:int(v.strip().split()[0])*1024 for k,v in
                   (line.split(":",1) for line in Path("/proc/meminfo").read_text().splitlines())}
            observed = {"disk":min(shutil.disk_usage(p).free for p in storage_paths.values()),
                        "memory":mem["MemAvailable"], "shm":shutil.disk_usage("/dev/shm").free}
            for key in minimum:
                minimum[key] = min(minimum[key],observed[key])
            require(observed["disk"] >= 2*1024**3 and observed["memory"] >= 2*1024**3 and
                    observed["shm"] >= 192*1024**2, "HOSTED_LIVE_CAPACITY")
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
                    minimum["memory"] >= 4*1024**3 and minimum["shm"] >= 384*1024**2,
                    "ORIGINAL_DOCS_FLOORS_PLUS_STRONGER_HOSTED_ADMISSION")
            before=snapshot(source,SOURCE,TREE)
            require(len(before["files"])==8214,"EXPECTED_SOURCE_FILE_COUNT")
            for path,digest in C0_RAW_PINS.items():
                require(before["files"][path]["sha256"]==digest,"ACTUAL_ADOPTED_C0_RAW_INPUT:"+path)
            controller_before=snapshot(controller,controller_sha,selected=CONTROLLER_FILES)
            require(tuple(git(source,"source-parents","show","-s","--format=%P","HEAD").decode().split())==PARENTS,"SOURCE_PARENTS")
            owned.original(output/"source-before.original.json",before)
            owned.original(output/"controller-before.original.json",controller_before)
            for path in CONTROLLER_FILES:
                target=output/"controller-originals"/path
                target.parent.mkdir(parents=True,exist_ok=True)
                owned.original(target,(controller/path).read_bytes())
            original=(source/VALIDATOR_PATH).read_bytes()
            require(sha(original)==VALIDATOR_SHA,"EXACT_ORIGINAL_CONSUMER_PRODUCER")
            original_nodes={n.name:n for n in ast.parse(original).body if isinstance(n,ast.FunctionDef)}
            own_nodes={n.name:n for n in ast.parse(Path(__file__).read_bytes()).body if isinstance(n,ast.FunctionDef)}
            for name in ("strict_json","validate_products"):
                require(ast.dump(original_nodes[name],include_attributes=False)==
                        ast.dump(own_nodes[name],include_attributes=False),"UNCHANGED_ORIGINAL_VALIDATOR:"+name)
            owned.original(output/"original-consumer-producer.py",original)
            dependency_handoff=dependency.verify_handoff(before,controller_before,budget,monitor)
            env.update(dependency_handoff["environment"])
            require(env["GOPROXY"]=="off" and env["GOSUMDB"]=="off","ORIGINAL_OFFLINE_PRODUCER_RETAINED")
            owned.original(output/"dependency-handoff.original.json",dependency_handoff)
            version=run("go-version",["go","version"],10).decode().strip()
            require(version=="go version go1.24.13 linux/arm64","PINNED_GO_TOOLCHAIN")
            result["goVersion"]=version
            go_env=json.loads(run("go-environment",["go","env","-json","GOVERSION","GOOS","GOARCH","GOMOD","GOWORK",
                                                      "GOTOOLCHAIN","GOCACHE","GOMODCACHE","GOFLAGS","CGO_ENABLED"],10))
            require(go_env["GOVERSION"]=="go1.24.13" and go_env["GOOS"]=="linux" and
                    go_env["GOARCH"]=="arm64" and go_env["GOMOD"]==str(source/"go.mod") and
                    go_env["GOWORK"]=="off" and go_env["GOTOOLCHAIN"]=="local" and
                    go_env["GOFLAGS"]=="-p=2 -mod=readonly" and go_env["CGO_ENABLED"]=="1","EXACT_ORIGINAL_GO_CONTEXT")
            require(all(go_env[k]==env[k] for k in ("GOCACHE","GOMODCACHE")),"ORIGINAL_CONSUMER_USES_VERIFIED_ISOLATED_CACHE")
            result["goEnvironment"]=go_env
            for key in ("GOCACHE","GOMODCACHE"):
                cache=Path(go_env[key])
                require(cache.is_absolute() and source!=cache and source not in cache.parents,"OFF_TREE_GO_CACHE")
                existing=cache
                while not existing.exists():
                    require(existing.parent!=existing,"EXISTING_CACHE_VOLUME")
                    existing=existing.parent
                storage_paths[key]=existing.resolve(strict=True)
            monitor()
            require(minimum["disk"]>=8*1024**3 and minimum["memory"]>=4*1024**3 and
                    minimum["shm"]>=384*1024**2,"ALL_WRITE_VOLUMES_ADMITTED_BEFORE_BUILD")
            result["writeVolumePaths"]={k:str(p) for k,p in storage_paths.items()}
            compiler=products/"cherri"
            run("original-compiler-build",["go","build","-trimpath","-buildvcs=true","-o",str(compiler),"."],150)
            info=run("original-compiler-build-info",["go","version","-m",str(compiler)],10)
            require(b"vcs.revision="+SOURCE.encode() in info and b"vcs.modified=false" in info,
                    "CLEAN_ORIGINAL_BINARY_BUILD_INFO")
            result["products"]={"cherri":stable(compiler)}
            caps_raw=run("original-capabilities",[str(compiler),"--capabilities-json"],30)
            caps=strict_json(caps_raw)
            target=products/"actions-reference.generated.md"
            run("original-docs-generator",["go","run","./tools/language-docs",str(target)],120)
            run("original-docs-check",["go","run","./tools/language-docs","--check",str(target)],30)
            reference=target.read_bytes()
            manifest_path=source/"skills/cherri-shortcuts/compatibility-manifest.json"
            manifest_raw=manifest_path.read_bytes()
            manifest=strict_json(manifest_raw)
            proposed=validate_products(caps,manifest,reference.decode("utf-8"))
            require(proposed["compilerCommit"]==SOURCE,"ACTUAL_SOURCE_PROPOSAL_BINDING")
            reference_before=(source/"docs/language-v2/actions-reference.md").read_bytes()
            owned.original(products/"capabilities.original.json",caps_raw)
            owned.original(products/"compatibility-manifest.proposed.json",proposed)
            owned.original(output/"compatibility-manifest.before.original.json",manifest_raw)
            owned.original(output/"actions-reference.before.original.md",reference_before)
            result["products"].update({name:stable(products/name) for name in
                                      ("capabilities.original.json","actions-reference.generated.md","compatibility-manifest.proposed.json")})
            result.update(status="PASS_ORIGINAL_PRODUCERS_AND_PROPOSAL",
                          originalValidatorBodiesUnchanged=True,
                          currentIdentities={k:caps[k] for k in ("schemaFingerprint","codecFingerprint","macroFingerprint")},
                          nativeActionCount=505,macroNames=list(MACROS),docsCommitRetained=manifest["docsCommit"],
                          changedManifestFields=sorted(k for k in proposed if proposed[k]!=manifest.get(k)),
                          sourceReferenceSHA256=sha(reference_before),generatedReferenceSHA256=sha(reference),
                          sourceReferenceMatchesGenerated=reference_before==reference,
                          sourceManifestSHA256=sha(manifest_raw),
                          compilerBuildPerformed=True,additionalGoTestExecutions=0)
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
                        result["dependencyCacheAfter"]=dependency.verify_cache_unchanged(dependency_handoff,budget,monitor)
                except BaseException as error:
                    result["dependencyCacheClosingError"]={"type":type(error).__name__,"message":str(error)}
                    result["status"]="FAILED"
            else:
                result["dependencyCacheAfter"]={"status":"NOT_ADMITTED"}
            result["minimumCapacity"]=minimum
            result["finishedAt"]=owned.utc()
            receipt=owned.original(output/"result.original.json",result)
            print(json.dumps({"path":str(output/"result.original.json"),"sha256":receipt["sha256"],
                              "status":result["status"],"source":SOURCE,
                              "goTests":result["goTests"],"error":result.get("error"),
                              "closingError":result.get("closingError")}))
    return 0 if result["status"]=="PASS_ORIGINAL_PRODUCERS_AND_PROPOSAL" else 1


if __name__ == "__main__":
    raise SystemExit(main())
