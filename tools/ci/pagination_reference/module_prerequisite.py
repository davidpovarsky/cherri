"""Qualified public module prerequisites shared by the F04 and docs controllers.

This phase runs only the original Go version/environment observation, public
module download and module verification. The separate offline consumer retains
its original test/producer commands, deadlines and acceptance rules.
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
import time
import traceback

sys.dont_write_bytecode = True
HELPER_SHA = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
GO_SHA = "aedb1694ac1516bbd353a7c737f31be252f59f17746133d46f9e77f2f5fe9d22"
GO_BYTES = 13565385
ORIGINAL_PREPARE_SHA = "1edfa9003bd28b83790f92670890934b931129ec17dc6f758da4ee7ccd87a7ec"
BINDING_SCHEMA = "cherri.hosted-public-module-prerequisite-binding/1"
RESULT_SCHEMA = "cherri.hosted-public-module-prerequisite/1"
REFERENCE_SOURCE = 'f5b7d2f0dd5cc43aaa199756215e7ba6a1388f43'
REFERENCE_TREE = 'f5cce7464eb89bf38fc13dbdfcbcec4e248683be'
REFERENCE_PARENTS = ['7d16b28b6f70804058e213adfe05524959a87d65']
ROLE_FILES = {
    "pagination_reference": [".github/workflows/p10r15-pagination-reference.yml",
        "run.py", "hosted_source.py", "owned_source_process.py",
        "source-authorities.original.json", "generation-contract.original.json"],
    "cache_focused": ['.github/workflows/p10r15-cache-focused.yml', 'run.py', 'format.py', 'hosted_source.py', 'qualification_contract.py', 'owned_source_process.py', 'test-inventory.original.json', 'source-authorities.original.json', 'qualification-profile.original.json', 'format-profile.original.json'],
    "native_canonical_flow": [".github/workflows/p10r15-native-canonical-122.yml",
        "run.py", "owned_source_process.py"],
    "native_canonical_loops": [".github/workflows/p10r15-native-canonical-122.yml",
        "run.py", "owned_source_process.py"],
    "native_canonical_numeric": [".github/workflows/p10r15-native-canonical-122.yml",
        "run.py", "owned_source_process.py"],
    "native_canonical_typed": [".github/workflows/p10r15-native-canonical-122.yml",
        "run.py", "owned_source_process.py"],
    "native_canonical_rp12": [".github/workflows/p10r15-native-canonical-122.yml",
        "run.py", "owned_source_process.py"],
    "native_canonical_signing": [".github/workflows/p10r15-native-canonical-122.yml",
        "run.py", "owned_source_process.py"],
    "native_canonical_supplement": [".github/workflows/p10r15-native-canonical-122.yml",
        "run.py", "owned_source_process.py"],
    "native_complete_supplement": [".github/workflows/p10r15-native-supplement.yml",
        "run.py", "owned_source_process.py"],
    "language_docs_package": [".github/workflows/p10r15-language-docs-package.yml",
        "run.py", "owned_source_process.py"],
    "consumer_refresh": [".github/workflows/p10r15-consumer-refresh.yml",
        "run.py", "owned_source_process.py"],
    "f04_original": [".github/workflows/p10r15-f04-original.yml",
        "run.py", "owned_source_process.py", "execution-profile.proposed.json",
        "current-346-identities.derived.json", "original-330-inventory.original.json",
        "qualified-originals/owner.original.py", "qualified-originals/config.original.json",
        "selected-source-inputs/manifest.derived.json",
        "selected-source-inputs/build-source-pins.derived.json"],
}

def require(condition, message):
    if not condition:
        raise RuntimeError(message)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def json_bytes(value):
    return (json.dumps(value, sort_keys=True, indent=2) + "\n").encode()

def strict_json(raw):
    def unique(pairs):
        value = {}
        for key, item in pairs:
            require(key not in value, "DUPLICATE_JSON_KEY")
            value[key] = item
        return value
    return json.loads(raw, object_pairs_hook=unique,
        parse_constant=lambda value: (_ for _ in ()).throw(ValueError("NONFINITE_JSON")))

def closed_binding(value):
    fields = {"schema", "status", "role", "source", "tree", "parents", "sourceFileCount",
              "controllerBranch", "outputName", "goModSHA256", "goSumSHA256"}
    require(type(value) is dict and set(value) == fields and value["schema"] == BINDING_SCHEMA
            and value["status"] == "BOUND", "EXACT_BOUND_DEPENDENCY_SELECTION")
    require(value["role"] in ROLE_FILES and
            all(type(value[k]) is str and re.fullmatch("[0-9a-f]{40}", value[k])
                for k in ("source", "tree")), "EXACT_SOURCE_ROLE")
    require(type(value["parents"]) is list and
            all(type(p) is str and re.fullmatch("[0-9a-f]{40}", p) for p in value["parents"]) and
            ((value["role"] not in ("cache_focused", "pagination_reference") and len(value["parents"]) == 1) or
             (value["role"] == "pagination_reference" and value["source"] == REFERENCE_SOURCE and
              value["tree"] == REFERENCE_TREE and value["parents"] == REFERENCE_PARENTS) or
             (value["role"] == "cache_focused" and value["source"] == '2677faf2da0d11873cd2646331eb52cb5bf8a34c' and
              value["tree"] == '7764d4306b8abe5063cd5c86b8437540c87a1ba5' and value["parents"] == ['dac45f8115329f2f23215142f000b56895e8b9fc', 'f7916bbed637d6ed17793a5bc6e3bf09c22d032e'])),
            "EXACT_SELECTED_SOURCE_PARENT_OR_BOUND_REPAIR_CACHE_ROLE")
    require(type(value["sourceFileCount"]) is int and value["sourceFileCount"] > 0,
            "EXACT_SOURCE_COUNT")
    require(type(value["controllerBranch"]) is str and
            re.fullmatch("probe/cherri-p10r15-[a-z0-9-]+", value["controllerBranch"]) and
            type(value["outputName"]) is str and
            re.fullmatch("cherri-[a-z0-9-]{1,100}", value["outputName"]),
            "CLOSED_CONTROLLER_AND_OUTPUT_NAMES")
    require(all(type(value[k]) is str and re.fullmatch("[0-9a-f]{64}", value[k])
                for k in ("goModSHA256", "goSumSHA256")), "EXACT_MODULE_INPUT_PINS")
    return value

def context():
    module = Path(__file__).resolve(strict=True)
    binding_path = module.with_name("dependency-binding.original.json")
    binding_raw = binding_path.read_bytes()
    binding = closed_binding(strict_json(binding_raw))
    env = dict(os.environ)
    require(platform.system() == "Linux" and platform.machine() in ("aarch64", "arm64")
            and os.getuid() != 0 and env.get("RUNNER_ARCH") == "ARM64",
            "QUALIFIED_UNPRIVILEGED_LINUX_ARM64_HOST")
    require(env.get("GITHUB_ACTIONS") == "true" and
            env.get("GITHUB_REPOSITORY") == "davidpovarsky/cherri" and
            env.get("GITHUB_EVENT_NAME") == "create" and
            env.get("GITHUB_REF") == "refs/heads/" + binding["controllerBranch"] and
            env.get("GITHUB_RUN_ATTEMPT") == "1", "EXACT_FIRST_CREATE_EVENT")
    event_path = Path(env["GITHUB_EVENT_PATH"])
    require(event_path.is_file() and not event_path.is_symlink() and event_path.stat().st_size <= 1024**2,
            "BOUNDED_EVENT_INPUT")
    event = strict_json(event_path.read_bytes())
    require(event.get("ref_type") == "branch" and event.get("ref") == binding["controllerBranch"]
            and event.get("repository", {}).get("full_name") == "davidpovarsky/cherri",
            "EXACT_CREATE_PAYLOAD")
    require(re.fullmatch("[0-9a-f]{40}", env.get("GITHUB_SHA", "")) is not None and
            re.fullmatch("[1-9][0-9]{0,19}", env.get("GITHUB_RUN_ID", "")) is not None,
            "EXACT_RUN_CONTROLLER_IDENTITY")
    prefix = "tools/ci/" + binding["role"] + "/"
    workflow = ROLE_FILES[binding["role"]][0]
    controller_files = [p if p.startswith(".github/") else prefix+p
                        for p in ROLE_FILES[binding["role"]]]
    controller_files += [prefix+"module_prerequisite.py", prefix+"dependency-binding.original.json"]
    require(env.get("GITHUB_WORKFLOW_SHA") == env["GITHUB_SHA"] and
            env.get("GITHUB_WORKFLOW_REF") == "davidpovarsky/cherri/" + workflow + "@refs/heads/" +
            binding["controllerBranch"], "EXACT_EVENT_WORKFLOW")
    workspace = Path(env["GITHUB_WORKSPACE"])
    temporary = Path(env["RUNNER_TEMP"])
    for path in (workspace, temporary):
        require(path.is_absolute() and path.resolve(strict=True) == path and path.is_dir()
                and not path.is_symlink(), "REAL_HOSTED_ROOT")
    controller, source = workspace/"controller", workspace/"source"
    require(module == controller/(prefix+"module_prerequisite.py"), "EXACT_SHARED_MODULE_LOCATION")
    for path in (controller, source):
        require(path.resolve(strict=True) == path and (path/".git").is_dir()
                and not (path/".git").is_symlink()
                and not (path/".git/objects/info/alternates").exists()
                and not (path/".git/info/grafts").exists(), "ORDINARY_SEPARATE_CHECKOUTS")
    base = temporary/(binding["outputName"]+"-dependencies")
    return {"binding":binding, "bindingRaw":binding_raw, "bindingSHA256":sha(binding_raw),
            "environment":env, "source":source, "controller":controller,
            "controllerFiles":controller_files, "controllerSHA":env["GITHUB_SHA"],
            "runId":int(env["GITHUB_RUN_ID"]), "runAttempt":1, "module":module,
            "base":base, "evidence":base/"evidence", "moduleCache":base/"module-cache",
            "buildCache":base/"build-cache", "temporary":base/"tmp", "gopath":base/"gopath",
            "producerOutput":temporary/binding["outputName"]}

def load_owned(ctx):
    path = ctx["module"].with_name("owned_source_process.py")
    require(sha(path.read_bytes()) == HELPER_SHA, "UNCHANGED_OWNED_PROCESS_HELPER")
    spec = importlib.util.spec_from_file_location("public_module_owned_process", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module

def regular_bytes(path, check, owned=True):
    check()
    first = path.lstat()
    require(stat.S_ISREG(first.st_mode) and first.st_nlink == 1 and
            (first.st_uid == os.getuid() if owned else first.st_uid in (0, os.getuid()))
            and first.st_size <= 128*1024**2, "OWNED_REGULAR_BOUNDED_CACHE_FILE")
    data = bytearray()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024**2), b""):
            check()
            data.extend(chunk)
    last = path.lstat()
    fields = ("st_dev","st_ino","st_mode","st_uid","st_gid","st_size","st_mtime_ns","st_ctime_ns")
    require(all(getattr(first,k) == getattr(last,k) for k in fields) and len(data) == first.st_size,
            "CACHE_FILE_CHANGED_DURING_READ")
    return bytes(data), {k:getattr(first,k) for k in fields}

def cache_inventory(root, check, monitor):
    require(root.resolve(strict=True) == root and root.is_dir() and not root.is_symlink(),
            "EXACT_MODULE_CACHE_ROOT")
    rows, pending, total = [], [root], 0
    while pending:
        check()
        directory = pending.pop()
        before = directory.lstat()
        require(stat.S_ISDIR(before.st_mode) and before.st_uid == os.getuid(),
                "OWNED_MODULE_CACHE_DIRECTORY")
        with os.scandir(directory) as entries:
            paths = sorted((Path(e.path) for e in entries), key=lambda p:p.name)
        for path in paths:
            check()
            require(len(rows) < 200000, "BOUNDED_MODULE_CACHE_INVENTORY")
            if len(rows) % 128 == 0:
                monitor()
            relative = path.relative_to(root).as_posix()
            require(all(p not in ("", ".", "..", ".git") for p in Path(relative).parts),
                    "CLOSED_MODULE_CACHE_MEMBER")
            info = path.lstat()
            if stat.S_ISDIR(info.st_mode):
                pending.append(path)
            else:
                require(stat.S_ISREG(info.st_mode), "NO_LINK_OR_SPECIAL_CACHE_MEMBER")
                raw, meta = regular_bytes(path, check)
                total += len(raw)
                rows.append({"path":relative, "kind":"file", "bytes":len(raw),
                             "sha256":sha(raw), "physical":meta})
        after = directory.lstat()
        fields = ("st_dev","st_ino","st_mode","st_uid","st_gid","st_mtime_ns","st_ctime_ns")
        require(all(getattr(before,k) == getattr(after,k) for k in fields),
                "CACHE_DIRECTORY_CHANGED_DURING_READ")
        rows.append({"path":directory.relative_to(root).as_posix(), "kind":"directory",
                     "physical":{k:getattr(after,k) for k in fields}})
    rows.sort(key=lambda row:row["path"])
    require(len({r["path"] for r in rows}) == len(rows), "UNIQUE_CACHE_MEMBERS")
    return {"schema":"cherri.immutable-public-module-cache/1", "root":str(root),
            "files":rows, "fileCount":sum(r["kind"] == "file" for r in rows),
            "totalBytes":total}

def require_exact_cache(root, expected, check, monitor):
    actual = cache_inventory(root, check, monitor)
    require(actual == expected and actual["fileCount"] > 0, "EXACT_IMMUTABLE_MODULE_CACHE")
    return actual

def complete_process(row):
    require(row.get("status") == "PASS" and row.get("exitCode") == 0 and
            row.get("error") is None and not row.get("timedOut") and not row.get("cancelled") and
            not row.get("wholeDeadlineExceeded") and not row.get("streamHashIncomplete"),
            "ORIGINAL_PREREQUISITE_PROCESS_PASSED")
    clean = row["cleanup"]
    require(clean["parentReaped"] and clean["after"]["state"] == "ABSENT" and
            clean["signals"] == [] and clean["errors"] == [] and
            all(row[k]["complete"] for k in ("stdout","stderr")),
            "ORIGINAL_PREREQUISITE_GROUP_AND_STREAMS_CLOSED")

def verify_handoff(source_snapshot, controller_snapshot, budget, monitor):
    """Pure file-only admission; never fetch, compile, execute, or repair a cache."""
    ctx = context()
    binding = ctx["binding"]
    evidence = ctx["evidence"]
    raw = (evidence/"result.original.json").read_bytes()
    result = strict_json(raw)
    require(result["schema"] == RESULT_SCHEMA and result["status"] == "PASS" and
            result["source"] == binding["source"] and result["tree"] == binding["tree"] and
            result["controller"] == ctx["controllerSHA"] and result["runId"] == ctx["runId"] and
            result["attempt"] == 1 and result["bindingSHA256"] == ctx["bindingSHA256"] and
            result["adapterSHA256"] == sha(ctx["module"].read_bytes()) and
            result["helperSHA256"] == HELPER_SHA and result["originalPrerequisiteSHA256"] == ORIGINAL_PREPARE_SHA,
            "EXACT_ACTUAL_PREREQUISITE_HANDOFF")
    require(result["sourceUnchanged"] and result["controllerUnchanged"] and
            result["cacheQualified"] and result["offlineEnvironmentRestored"] and
            result["goBuildOrTestExecuted"] is False and not result["failures"] and
            result["wholeOwnerSeconds"] == 360 and result["cleanupSeconds"] == 8 and
            result["finalReserveSeconds"] == 25, "UNCHANGED_DEPENDENCY_PHASE_SCOPE")
    source_before = strict_json((evidence/"source-before.original.json").read_bytes())
    source_after = strict_json((evidence/"source-after.original.json").read_bytes())
    controller_before = strict_json((evidence/"controller-before.original.json").read_bytes())
    controller_after = strict_json((evidence/"controller-after.original.json").read_bytes())
    require(source_before == source_after == source_snapshot and
            controller_before == controller_after == controller_snapshot,
            "EXACT_CURRENT_SOURCE_CONTROLLER_PREREQUISITE_CLOSURE")
    for name,key in (("go.mod","goModSHA256"),("go.sum","goSumSHA256")):
        require(source_snapshot["files"][name]["sha256"] == binding[key], "EXACT_MODULE_SOURCE_INPUT")
    processes = result["processes"]
    require(len(processes) == 22 and len({p["name"] for p in processes}) == 22,
            "COMPLETE_22_PREREQUISITE_GROUPS")
    for row in processes:
        budget.check()
        complete_process(row)
        command_dir = evidence/"commands"
        require(strict_json((command_dir/(row["name"]+".process.original.json")).read_bytes()) == row,
                "EXACT_ORIGINAL_PROCESS_ROW")
        start = strict_json((command_dir/(row["name"]+".start.original.json")).read_bytes())
        require(all(start[k] == row[k] for k in ("name","argv","pid","pgid","sid")),
                "EXACT_ORIGINAL_PROCESS_START")
        for kind in ("stdout","stderr"):
            value = (command_dir/(row["name"]+"."+kind+".original")).read_bytes()
            require(len(value) == row[kind]["bytes"] and sha(value) == row[kind]["sha256"],
                    "EXACT_ORIGINAL_PREREQUISITE_STREAM")
    expected = {
        "original-module-download":(["mod","download","-json"],120),
        "original-module-verify":(["mod","verify"],60),
    }
    for label,(tail,seconds) in expected.items():
        selected = [p for p in processes if p["name"].endswith("-"+label)]
        require(len(selected) == 1 and selected[0]["argv"] == [result["goExecutable"],*tail] and
                selected[0]["commandSeconds"] == seconds, "ORIGINAL_DEPENDENCY_COMMAND:"+label)
    executable = Path(result["goExecutable"])
    go_raw, _ = regular_bytes(executable, budget.check, owned=False)
    require(len(go_raw) == GO_BYTES and sha(go_raw) == GO_SHA,
            "EXACT_STILL_PINNED_PUBLIC_GO")
    cache_raw = (evidence/"cache-after.original.json").read_bytes()
    require(sha(cache_raw) == result["cacheManifest"]["sha256"] and
            len(cache_raw) == result["cacheManifest"]["bytes"], "EXACT_IMMUTABLE_CACHE_RECEIPT")
    require_exact_cache(ctx["moduleCache"], strict_json(cache_raw), budget.check, monitor)
    return {"receiptSHA256":sha(raw), "cacheManifestSHA256":sha(cache_raw),
            "goExecutable":str(executable), "goSHA256":GO_SHA,
            "environment":{"PATH":str(executable.parent)+":/usr/local/bin:/usr/bin:/bin",
                           "GOMODCACHE":str(ctx["moduleCache"]), "GOCACHE":str(ctx["buildCache"]),
                           "GOPATH":str(ctx["gopath"])},
            "source":binding["source"], "tree":binding["tree"], "controller":ctx["controllerSHA"]}

def verify_cache_unchanged(handoff, budget, monitor):
    ctx = context()
    raw = (ctx["evidence"]/"result.original.json").read_bytes()
    require(sha(raw) == handoff["receiptSHA256"], "PREREQUISITE_RECEIPT_CHANGED")
    original = (ctx["evidence"]/"cache-after.original.json").read_bytes()
    require(sha(original) == handoff["cacheManifestSHA256"], "PREREQUISITE_CACHE_MANIFEST_CHANGED")
    require_exact_cache(ctx["moduleCache"], strict_json(original), budget.check, monitor)
    return {"status":"UNCHANGED", "receiptSHA256":sha(raw), "cacheManifestSHA256":sha(original)}

def main():
    require(len(sys.argv) == 1, "FIXED_PUBLIC_MODULE_PREREQUISITE_NO_ARGUMENTS")
    os.umask(0o077)
    ctx = context()
    binding, environ = ctx["binding"], ctx["environment"]
    SOURCE, TREE, PARENTS = binding["source"], binding["tree"], tuple(binding["parents"])
    controller, source, controller_sha = ctx["controller"], ctx["source"], ctx["controllerSHA"]
    CONTROLLER_FILES = ctx["controllerFiles"]
    owned = load_owned(ctx)
    base, output = ctx["base"], ctx["evidence"]
    require(not base.exists() and not base.is_symlink(), "FRESH_ISOLATED_MODULE_CACHE_PHASE")
    processes, failures = [], []
    minimum = {"disk":1 << 62, "memory":1 << 62, "shm":1 << 62}
    result = {"schema":RESULT_SCHEMA, "status":"FAILED", "source":SOURCE, "tree":TREE,
              "sourceParents":list(PARENTS), "controller":controller_sha, "runId":ctx["runId"],
              "attempt":1, "role":binding["role"], "bindingSHA256":ctx["bindingSHA256"],
              "adapterSHA256":sha(ctx["module"].read_bytes()), "helperSHA256":HELPER_SHA,
              "originalPrerequisiteSHA256":ORIGINAL_PREPARE_SHA,
              "wholeOwnerSeconds":360, "cleanupSeconds":8, "finalReserveSeconds":25,
              "processes":processes, "failures":failures, "goBuildOrTestExecuted":False,
              "sourceUnchanged":False, "controllerUnchanged":False, "cacheQualified":False,
              "offlineEnvironmentRestored":False, "startedAt":owned.utc(),
              "privateCorpusPresent":False, "nativeAcceptance":False, "formal179Acceptance":False}
    with owned.WholeBudget(360, cleanup_seconds=8, final_reserve=25) as budget:
        base.mkdir(mode=0o700)
        output.mkdir(mode=0o700)
        commands = output/"commands"
        commands.mkdir(mode=0o700)
        for name in ("moduleCache","buildCache","temporary","gopath"):
            ctx[name].mkdir(mode=0o700)
        env = {k:environ[k] for k in ("PATH","LANG","LC_ALL","LC_CTYPE","TZ") if k in environ}
        env.update(PYTHONDONTWRITEBYTECODE="1", GOMAXPROCS="2", GOFLAGS="-p=2 -mod=readonly",
                   GOTOOLCHAIN="local", GOENV="off", GOWORK="off", GOTELEMETRY="off",
                   GOPROXY="off", GOSUMDB="off", GIT_NO_REPLACE_OBJECTS="1",
                   GIT_OPTIONAL_LOCKS="0", GIT_TERMINAL_PROMPT="0",
                   TMPDIR=str(ctx["temporary"]), GOTMPDIR=str(ctx["temporary"]),
                   GOCACHE=str(ctx["buildCache"]), GOMODCACHE=str(ctx["moduleCache"]),
                   GOPATH=str(ctx["gopath"]))
        def monitor():
            budget.check()
            memory = {k:int(v.strip().split()[0])*1024 for k,v in
                      (line.split(":",1) for line in Path("/proc/meminfo").read_text().splitlines())}
            observed = {"disk":min(shutil.disk_usage(p).free for p in (source,base)),
                        "memory":memory["MemAvailable"],"shm":shutil.disk_usage("/dev/shm").free}
            for key,value in observed.items():
                minimum[key] = min(minimum[key],value)
            require(observed["disk"] >= 2*1024**3 and observed["memory"] >= 2*1024**3 and
                    observed["shm"] >= 192*1024**2, "PUBLIC_DEPENDENCY_LIVE_FLOOR")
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
        before=controller_before=after=controller_after=cache_after=None
        admitted=False
        try:
            monitor()
            require(len(os.sched_getaffinity(0)) >= 2 and minimum["disk"] >= 8*1024**3 and
                    minimum["memory"] >= 4*1024**3 and minimum["shm"] >= 384*1024**2,
                    "ORIGINAL_PREREQUISITE_FLOORS_PLUS_HOSTED_ADMISSION")
            admitted=True
            owned.original(output/"capacity.original.json",{"observed":dict(minimum),
                "admission":{"disk":8*1024**3,"memory":4*1024**3,"shm":384*1024**2,"workers":2},
                "live":{"disk":2*1024**3,"memory":2*1024**3,"shm":192*1024**2},
                "originalOracleFloors":{"root":939524096,"development":1073741824,
                                       "shm":402653184,"memoryAvailable":3221225472}})
            owned.original(output/"binding.original.json",ctx["bindingRaw"])
            owned.original(output/"github-event.original.json",Path(environ["GITHUB_EVENT_PATH"]).read_bytes())
            before=snapshot(source,SOURCE,TREE)
            require(len(before["files"]) == binding["sourceFileCount"], "EXACT_FULL_SOURCE_COUNT")
            for name,key in (("go.mod","goModSHA256"),("go.sum","goSumSHA256")):
                require(before["files"][name]["sha256"] == binding[key], "PINNED_MODULE_INPUT:"+name)
            controller_before=snapshot(controller,controller_sha,selected=CONTROLLER_FILES)
            require(tuple(git(source,"source-parents","show","-s","--format=%P","HEAD").decode().split()) ==
                    PARENTS, "EXACT_SOURCE_PARENT")
            require(git(controller,"controller-parents","show","-s","--format=%P","HEAD").decode().split() ==
                    [SOURCE], "EXACT_ADDITIVE_CONTROLLER_PARENT")
            owned.original(output/"source-before.original.json",before)
            owned.original(output/"controller-before.original.json",controller_before)
            for name in CONTROLLER_FILES:
                target=output/"controller-originals"/name
                target.parent.mkdir(parents=True,exist_ok=True)
                owned.original(target,(controller/name).read_bytes())
            require(not any(ctx["moduleCache"].iterdir()), "EMPTY_FRESH_MODULE_CACHE")
            executable=Path(shutil.which("go") or "").resolve(strict=True)
            go_raw, tool_stat=regular_bytes(executable,budget.check,owned=False)
            require(len(go_raw)==GO_BYTES and sha(go_raw)==GO_SHA,"EXACT_ALREADY_QUALIFIED_PUBLIC_GO_BINARY")
            result["goExecutable"]=str(executable)
            env["PATH"]=str(executable.parent)+":/usr/local/bin:/usr/bin:/bin"
            version=run("pinned-go-version",[str(executable),"version"],10).decode().strip()
            require(version=="go version go1.24.13 linux/arm64","EXACT_PUBLIC_GO_VERSION")
            go_env=strict_json(run("pinned-go-environment",[str(executable),"env","-json","GOVERSION","GOOS","GOARCH",
                "GOMOD","GOWORK","GOTOOLCHAIN","GOFLAGS","GOCACHE","GOMODCACHE","GOPATH","GOPROXY","GOSUMDB"],10))
            require(go_env["GOVERSION"]=="go1.24.13" and go_env["GOOS"]=="linux" and
                    go_env["GOARCH"]=="arm64" and go_env["GOMOD"]==str(source/"go.mod") and
                    go_env["GOWORK"]=="off" and go_env["GOTOOLCHAIN"]=="local" and
                    go_env["GOFLAGS"]=="-p=2 -mod=readonly" and go_env["GOPROXY"]=="off" and
                    go_env["GOSUMDB"]=="off" and
                    all(go_env[k]==env[k] for k in ("GOCACHE","GOMODCACHE","GOPATH")),
                    "EXACT_ISOLATED_PREREQUISITE_GO_ENVIRONMENT")
            owned.original(output/"toolchain.original.json",{"executable":str(executable),"bytes":len(go_raw),
                "sha256":sha(go_raw),"physical":tool_stat,"version":version,"environment":go_env,
                "authority":"Original C1 pinned Go and actual failed F04 physical toolchain identity"})
            # These are the original C1 public-module commands and bounds.
            # This transport permission ends before any compiler/test producer.
            env.update(GOPROXY="https://proxy.golang.org",GOSUMDB="sum.golang.org")
            try:
                run("original-module-download",[str(executable),"mod","download","-json"],120)
                run("original-module-verify",[str(executable),"mod","verify"],60)
            finally:
                env.update(GOPROXY="off",GOSUMDB="off")
                result["offlineEnvironmentRestored"]=True
            cache_after=cache_inventory(ctx["moduleCache"],budget.check,monitor)
            require(cache_after["fileCount"]>0,"ACTUAL_NONEMPTY_DOWNLOADED_MODULE_CACHE")
            cache_pin=owned.original(output/"cache-after.original.json",cache_after)
            result["cacheManifest"]={"path":"cache-after.original.json","bytes":cache_pin["bytes"],
                                     "sha256":cache_pin["sha256"]}
        except BaseException as error:
            failures.append({"stage":"prerequisite","type":type(error).__name__,"message":str(error)})
            owned.original(output/"failure.original.txt",traceback.format_exc().encode())
        finally:
            env.update(GOPROXY="off",GOSUMDB="off")
            result["offlineEnvironmentRestored"]=True
            with budget.finalizing():
                if admitted:
                    try:
                        after=snapshot(source,SOURCE,TREE,finalizing=True)
                        owned.original(output/"source-after.original.json",after)
                        require(before is not None and before==after,"PREREQUISITE_SOURCE_UNCHANGED")
                        result["sourceUnchanged"]=True
                    except BaseException as error:
                        failures.append({"stage":"source-closing","type":type(error).__name__,"message":str(error)})
                    try:
                        controller_after=snapshot(controller,controller_sha,selected=CONTROLLER_FILES,finalizing=True)
                        owned.original(output/"controller-after.original.json",controller_after)
                        require(controller_before is not None and controller_before==controller_after,
                                "PREREQUISITE_CONTROLLER_UNCHANGED")
                        result["controllerUnchanged"]=True
                    except BaseException as error:
                        failures.append({"stage":"controller-closing","type":type(error).__name__,"message":str(error)})
                    if cache_after is not None:
                        try:
                            require(cache_inventory(ctx["moduleCache"],budget.check,monitor)==cache_after,
                                    "PREREQUISITE_CACHE_UNCHANGED_AFTER_CLOSURE")
                            result["cacheQualified"]=True
                        except BaseException as error:
                            failures.append({"stage":"cache-closing","type":type(error).__name__,"message":str(error)})
                else:
                    result["closingNotRun"]="RESOURCE_ADMISSION_DID_NOT_PASS"
                for row in processes:
                    try:
                        complete_process(row)
                    except BaseException as error:
                        failures.append({"stage":"owned-group","name":row["name"],"message":str(error)})
                if not failures and len(processes)!=22:
                    failures.append({"stage":"owned-group-count","message":"EXACT_PREREQUISITE_22_GROUPS"})
                if budget.cancel_signal is not None or budget.alarm_fired or time.monotonic()>=budget.deadline:
                    failures.append({"stage":"deadline","message":"ORIGINAL_360_SECOND_OWNER_CANCELLED_OR_EXHAUSTED"})
                result.update(status="PASS" if not failures else "FAILED",minimumCapacity=minimum,
                              elapsedSeconds=time.monotonic()-budget.started,finishedAt=owned.utc())
                with budget.defer():
                    receipt=owned.original(output/"result.original.json",result)
            print(json.dumps({"path":str(output/"result.original.json"),"sha256":receipt["sha256"],
                              "status":result["status"],"source":SOURCE,"closedGroups":len(processes),
                              "failures":failures}),flush=True)
    return 0 if result["status"]=="PASS" else 1

def retain():
    """Keep only actual prerequisite evidence in the existing producer artifact."""
    require(sys.argv[1:]==["--retain"],"EXACT_FILE_ONLY_RETAIN_MODE")
    ctx=context()
    owned=load_owned(ctx)
    source=ctx["evidence"]
    require(source.is_dir() and source.resolve(strict=True)==source,"EXISTING_ORIGINAL_PREREQUISITE_EVIDENCE")
    output=ctx["producerOutput"]
    with owned.WholeBudget(60,cleanup_seconds=8,final_reserve=5) as budget:
        if not output.exists():
            output.mkdir(mode=0o700)
        require(output.resolve(strict=True)==output and output.is_dir() and not output.is_symlink(),
                "EXACT_PRODUCER_ARTIFACT_ROOT")
        destination=output/"prerequisite"
        require(not destination.exists() and not destination.is_symlink(),"CREATE_ONLY_PREREQUISITE_RETENTION")
        files=[]
        total=0
        for path in sorted(source.rglob("*")):
            budget.check()
            info=path.lstat()
            if stat.S_ISDIR(info.st_mode):
                continue
            relative=path.relative_to(source)
            require(stat.S_ISREG(info.st_mode) and not path.is_symlink() and
                    ".git" not in relative.parts and len(files)<2048 and
                    info.st_size<=64*1024**2 and total+info.st_size<=256*1024**2,
                    "ORIGINAL_C1_PUBLIC_ARTIFACT_RETENTION_BOUNDS")
            data,_=regular_bytes(path,budget.check)
            total+=len(data)
            files.append((relative,data,stat.S_IMODE(info.st_mode)))
        require(files and any(str(p)=="result.original.json" for p,_,_ in files),
                "ACTUAL_PREREQUISITE_TERMINAL_IS_RETAINED")
        destination.mkdir(mode=0o700)
        rows=[]
        for relative,data,mode in files:
            budget.check()
            target=destination/relative
            target.parent.mkdir(parents=True,exist_ok=True)
            with target.open("xb") as stream:
                stream.write(data)
            os.chmod(target,mode)
            require(target.read_bytes()==data,"EXACT_ORIGINAL_PREREQUISITE_RETENTION_READBACK")
            rows.append({"path":relative.as_posix(),"bytes":len(data),"sha256":sha(data),"mode":mode})
        original=strict_json((destination/"result.original.json").read_bytes())
        pin=owned.original(output/"prerequisite-retention.original.json",
            {"schema":"cherri.hosted-module-prerequisite-retention/1","status":"ORIGINALS_RETAINED",
             "source":ctx["binding"]["source"],"tree":ctx["binding"]["tree"],"controller":ctx["controllerSHA"],
             "originalPhaseStatus":original["status"],"originalResultSHA256":sha((destination/"result.original.json").read_bytes()),
             "files":rows,"totalBytes":total,"cacheBodiesRetained":False,"children":0,
             "compilerTestOrNativeAcceptance":False})
        print(json.dumps({"status":"ORIGINALS_RETAINED","files":len(rows),"bytes":total,
                          "originalPhaseStatus":original["status"],"sha256":pin["sha256"]}),flush=True)
    return 0

if __name__=="__main__":
    raise SystemExit(retain() if sys.argv[1:]==["--retain"] else main())
