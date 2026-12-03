"""One source-bound live BRG26 Go producer; no native acceptance.

A new Linux transport, not a historical signing-owner replay. Initial helper
loading has a separate 15-second admission ceiling. The unchanged 467 owner
then enforces a 1500-second whole, one 1200-second maximum Go child, 8-second
cleanup and 120-second closing reserve. Child availability is not guaranteed.
"""
from __future__ import annotations
from contextlib import contextmanager
import argparse
import datetime
import hashlib
import importlib.util
import json
import os
from pathlib import Path, PurePosixPath
import re
import signal
import stat
import sys
import time

sys.dont_write_bytecode = True
DRIVER_PATH = "tools/ci/native_complete/live_signing_driver.py"
MONITOR_PATH = "tools/ci/native_complete/live_signing_monitor.py"
PLAN_PATH = "tools/ci/native_complete/live_signing_plan.json"
HELPER_PATH = "tools/ci/distinct_functions/owned_source_process.py"
HELPER_SHA = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
MONITOR_SHA = "2f5adc916e59dc10bdb520ecd8552df97096a7ca917457c2ff8ec1c2e2cd350e"
COMMAND_NAME = "001-live-signing"
SELECTOR = "^TestP15NativeCompleteSigningLive$"
PROFILE = {"schema":"cherri-live-signing-producer-profile/1",
    "metadataAdmissionSeconds":15,"wholeSeconds":1500,"commandSeconds":1200,
    "goTimeout":"18m","cleanupSeconds":8,"closingSeconds":120,"goChildren":1,
    "stdoutBytes":64*1024*1024,"stderrBytes":2*1024*1024,
    "availableRAMBytes":2*1024**3,"availableFilesystemBytes":4*1024**3,
    "sourceInventoryBytes":16*1024*1024,"sourceFiles":20000,
    "sourceBytes":512*1024*1024,"controlBytes":16*1024*1024,
    "originalHTTPSeconds":45,"originalIPv4FallbackPreserved":True,
    "originalSigningCases":10,"originalGoEvents":11,"nativeChildren":0}

def require(value, code):
    if not value:
        raise RuntimeError(code)

def utc():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def strict_json(raw):
    def pairs(rows):
        result = {}
        for k,v in rows:
            require(k not in result, "LIVE_DUPLICATE_JSON_KEY")
            result[k] = v
        return result
    return json.loads(raw, object_pairs_hook=pairs,
        parse_constant=lambda _: (_ for _ in ()).throw(ValueError("LIVE_NONFINITE_JSON")))

def relative(name):
    return (type(name) is str and bool(name) and len(name) <= 2048
        and "\x00" not in name and "\\" not in name and ":" not in name
        and not any(ord(x) < 32 for x in name)
        and not name.startswith("/") and not name.endswith("/")
        and PurePosixPath(name).as_posix() == name and all(x not in (".","..","") for x in name.split("/")))

def regular(root, name):
    require(relative(name), "LIVE_SOURCE_RELATIVE_PATH")
    p = root
    for piece in PurePosixPath(name).parts:
        p = p/piece
        require(not p.is_symlink(), "LIVE_SOURCE_SYMLINK")
    require(p.is_file(), "LIVE_SOURCE_REGULAR")
    return p

def read(path, maximum, budget=None):
    before = path.stat()
    require(stat.S_ISREG(before.st_mode) and not path.is_symlink()
            and 0 <= before.st_size <= maximum, "LIVE_FILE_BOUND")
    chunks=[];total=0
    with path.open("rb") as stream:
        while True:
            if budget is not None:
                budget.check()
            part=stream.read(1024*1024)
            if not part:
                break
            total+=len(part);require(total<=maximum,"LIVE_FILE_GROWTH");chunks.append(part)
    after=path.stat()
    require((before.st_dev,before.st_ino,before.st_size,before.st_mtime_ns)==
            (after.st_dev,after.st_ino,after.st_size,after.st_mtime_ns), "LIVE_FILE_CHANGED")
    return b"".join(chunks), before

def module(name,path,raw):
    spec=importlib.util.spec_from_file_location(name,path)
    value=importlib.util.module_from_spec(spec)
    sys.modules[name]=value
    require(path.read_bytes()==raw,"LIVE_MODULE_CHANGED")
    exec(compile(raw, str(path), "exec"), value.__dict__)
    return value

def metadata_timeout(*_):
    raise TimeoutError("LIVE_METADATA_ADMISSION_DEADLINE")

def resources(path):
    available=None
    for line in Path("/proc/meminfo").read_text().splitlines():
        if line.startswith("MemAvailable:"):
            available=int(line.split()[1])*1024
    fs=os.statvfs(path);disk=fs.f_bavail*fs.f_frsize
    require(available is not None and available>=PROFILE["availableRAMBytes"]
        and disk>=PROFILE["availableFilesystemBytes"],"LIVE_RESOURCE_ADMISSION")
    return {"availableRAMBytes":available,"availableFilesystemBytes":disk}

def physical_paths(repo, expected_files, budget):
    """Close the whole physical source path set; only root ordinary .git is metadata."""
    expected_files=set(expected_files)
    require(expected_files and all(relative(name) for name in expected_files),
        "LIVE_SOURCE_RELATIVE_PATH")
    expected_directories=set()
    for name in expected_files:
        for parent in PurePosixPath(name).parents:
            if str(parent)!=".":
                expected_directories.add(str(parent))
    require(not expected_files.intersection(expected_directories),"LIVE_SOURCE_PATH_COLLISION")
    require(repo.is_dir() and not repo.is_symlink(),"LIVE_PHYSICAL_SOURCE_ROOT")
    seen_files=set();seen_directories=set();pending=[repo];unexpected_file=False
    while pending:
        budget.check()
        here=pending.pop()
        before=here.stat()
        require(stat.S_ISDIR(before.st_mode) and not here.is_symlink(),
            "LIVE_PHYSICAL_SOURCE_DIRECTORY")
        with os.scandir(here) as entries:
            for entry in entries:
                budget.check()
                path=here/entry.name
                info=entry.stat(follow_symlinks=False)
                name=path.relative_to(repo).as_posix()
                if here==repo and entry.name==".git":
                    require(stat.S_ISDIR(info.st_mode) and not stat.S_ISLNK(info.st_mode),
                        "LIVE_ORDINARY_ROOT_GIT_METADATA")
                    continue
                require(not stat.S_ISLNK(info.st_mode),"LIVE_SOURCE_SYMLINK")
                if stat.S_ISDIR(info.st_mode):
                    require(name in expected_directories,"LIVE_SOURCE_DIRECTORY_SET")
                    seen_directories.add(name);pending.append(path)
                elif stat.S_ISREG(info.st_mode):
                    if name in expected_files:
                        seen_files.add(name)
                    else:
                        unexpected_file=True
                else:
                    raise RuntimeError("LIVE_NONREGULAR_SOURCE_ENTRY")
        after=here.stat()
        require((before.st_dev,before.st_ino,before.st_mtime_ns)==
                (after.st_dev,after.st_ino,after.st_mtime_ns),
            "LIVE_SOURCE_DIRECTORY_CHANGED")
    require(not unexpected_file and seen_files==expected_files,"LIVE_SOURCE_FILE_SET")
    require(seen_directories==expected_directories,"LIVE_SOURCE_DIRECTORY_SET")

def child_environment(nonce,source,output):
    env=dict(os.environ)
    env.update(CHERRI_NATIVE_COMPLETE_SIGNING="1",CHERRI_NATIVE_COMPLETE_SIGNING_NONCE=nonce,
        CHERRI_NATIVE_COMPLETE_SIGNING_SOURCE=source["commitSha"],
        GOTOOLCHAIN="local",GOENV="off",GOWORK="off",GOFLAGS="-p=1",GOMAXPROCS="2",
        TMPDIR=str(output/"tmp"),PYTHONDONTWRITEBYTECODE="1")
    return env

def terminal_expired(budget):
    """Inspect the original helper's latch even while it defers exceptions."""
    return (budget.cancel_signal is not None or budget.alarm_fired
        or time.monotonic() >= budget.deadline)

def terminal_guard(state, retained):
    """Demote only this invocation's promoted original after a late failure."""
    budget=state.get("budget")
    if budget is None:
        state["retained"]=False
        return False
    if not retained or terminal_expired(budget):
        state["retained"]=False
        state["result"]["status"]="FAILED"
        if state.get("promoted"):
            output=state["output"]
            accepted=output/"result.original.json"
            late=output/"result.terminal-unaccepted.original.json"
            raw,info=read(accepted,PROFILE["controlBytes"])
            require((info.st_dev,info.st_ino)==state["originalIdentity"]
                and info.st_nlink==1 and len(raw)==state["accepted"]["bytes"]
                and sha(raw)==state["accepted"]["sha256"],"LIVE_TERMINAL_ORIGINAL_CHANGED")
            require(not late.exists() and not late.is_symlink(),"LIVE_TERMINAL_DEMOTION_NAMESPACE")
            # Only the ownership-changing rename and its state bookkeeping
            # defer signals. Reads, opens, fsyncs and stdout remain interruptible.
            with budget.defer():
                accepted.rename(late)
                state["unaccepted"]=dict(state["accepted"],path=late.name)
                state["promoted"]=False
            fd=os.open(output,os.O_RDONLY|os.O_DIRECTORY)
            try:
                os.fsync(fd)
            finally:
                os.close(fd)
        return False
    require(state.get("promoted") is True,"LIVE_TERMINAL_PROMOTION_REQUIRED")
    state["retained"]=True
    return True

def retain_terminal(state, save):
    """Fsync the provisional original, then check the live latch around promotion."""
    budget=state["budget"];result=state["result"];output=state["output"]
    accepted=output/"result.original.json"
    provisional=output/"result.provisional-unaccepted.original.json"
    late=output/"result.terminal-unaccepted.original.json"
    require(all(not p.exists() and not p.is_symlink() for p in (accepted,provisional,late)),
        "LIVE_TERMINAL_NAMESPACE")
    result["finishedUTC"]=utc()
    result["ownerElapsedSeconds"]=time.monotonic()-budget.started
    if terminal_expired(budget):
        result["status"]="FAILED"
    state["provisional"]=save(provisional.name,result)
    info=provisional.lstat()
    require(stat.S_ISREG(info.st_mode) and info.st_nlink==1,"LIVE_TERMINAL_PROVISIONAL_IDENTITY")
    state["originalIdentity"]=(info.st_dev,info.st_ino)
    save("terminal-retention.original.json",{
        "schema":"cherri-live-signing-terminal-retention-observation/1",
        "result":state["provisional"],"phase":"after-provisional-result-retention",
        "observedUTC":utc(),"ownerElapsedSeconds":time.monotonic()-budget.started,
        "cancelSignal":budget.cancel_signal,"alarmFired":budget.alarm_fired,
        "acceptedResultClaim":False})
    if terminal_expired(budget):
        return terminal_guard(state,False)
    require(not accepted.exists() and not accepted.is_symlink(),"LIVE_TERMINAL_NAMESPACE")
    with budget.defer():
        provisional.rename(accepted)
        state["promoted"]=True
        state["accepted"]=dict(state["provisional"],path=accepted.name)
    if not terminal_guard(state,True):
        return False
    fd=os.open(output,os.O_RDONLY|os.O_DIRECTORY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)
    return terminal_guard(state,True)

@contextmanager
def terminal_closure(state):
    """Enclose WholeBudget.__exit__; its cleanup cannot hide a final cancellation."""
    try:
        yield
    except BaseException:
        terminal_guard(state,False)
        raise
    else:
        terminal_guard(state,state["retained"])

def publish_terminal(state, save):
    retained=retain_terminal(state,save)
    descriptor=(state["accepted"] if retained else {
        "status":"FAILED_TERMINAL_RETENTION","ownedOutput":str(state["output"]),
        "unacceptedResult":state.get("unaccepted",state.get("provisional"))})
    print(json.dumps(descriptor,sort_keys=True),flush=True)
    terminal_guard(state,retained)

def terminal_exit(state):
    retained=terminal_guard(state,state["retained"])
    return 0 if retained and state["result"]["status"]=="PASS" else 1


def main():
    signal.signal(signal.SIGALRM, metadata_timeout)
    signal.alarm(PROFILE["metadataAdmissionSeconds"])
    parser=argparse.ArgumentParser()
    parser.add_argument("--plan",required=True)
    args=parser.parse_args()
    root=Path(__file__).resolve().parents[3]
    require(relative(args.plan) and args.plan==PLAN_PATH,"LIVE_FIXED_PLAN_PATH")
    require(Path(__file__).resolve()==root/DRIVER_PATH,"LIVE_FIXED_DRIVER_PATH")
    driver_raw,_=read(root/DRIVER_PATH,128*1024)
    helper_raw,_=read(regular(root,HELPER_PATH),64*1024)
    require(len(helper_raw)==13465 and sha(helper_raw)==HELPER_SHA,"LIVE_ORIGINAL_467_HELPER")
    helper=module("live_original467",root/HELPER_PATH,helper_raw)
    signal.setitimer(signal.ITIMER_REAL,0)
    result={"schema":"cherri-live-signing-producer-result/1","status":"FAILED",
        "startedUTC":utc(),"profile":PROFILE,"error":None,
        "nativeExecuted":False,"formalAcceptance":False}
    monitor=None;output=None;process=None;before=None;output_owned=False;save_result=None
    terminal={"budget":None,"result":result,"output":None,"promoted":False,"retained":False}
    with terminal_closure(terminal), helper.WholeBudget(PROFILE["wholeSeconds"],cleanup_seconds=8,final_reserve=120) as budget:
        terminal["budget"]=budget
        try:
            plan_raw,_=read(regular(root,PLAN_PATH),PROFILE["controlBytes"],budget)
            plan=strict_json(plan_raw)
            require(type(plan) is dict and set(plan)=={"schema","compilerSource","attemptNonce",
                "compilerDirectory","sourceInventory","goBinary","outputDirectory"} and
                plan["schema"]=="cherri-live-signing-producer-plan/1","LIVE_PLAN_SCHEMA")
            source=plan["compilerSource"]
            require(type(source) is dict and set(source)=={"commitSha","treeSha"} and
                all(type(source[k]) is str and re.fullmatch(r"[0-9a-f]{40}",source[k]) for k in source),
                "LIVE_COMPILER_SOURCE")
            nonce=plan["attemptNonce"]
            require(type(nonce) is str and re.fullmatch(r"[0-9a-f]{32}",nonce)
                and nonce!="0"*32,"LIVE_ATTEMPT_NONCE")
            require(relative(plan["compilerDirectory"]) and relative(plan["outputDirectory"])
                and relative(plan["sourceInventory"]),"LIVE_PLAN_PATHS")
            repo=root/plan["compilerDirectory"];output=root/plan["outputDirectory"]
            require(repo.is_dir() and not repo.is_symlink() and repo.resolve()==repo
                and not output.exists() and repo not in output.parents and output not in repo.parents,
                "LIVE_ISOLATED_SOURCE_AND_OUTPUT")
            result["admission"]=resources(root)
            output.mkdir(mode=0o700,parents=False);output_owned=True
            terminal["output"]=output
            (output/"commands").mkdir()
            (output/"tmp").mkdir()
            def save(name, value):
                require(relative(name),"LIVE_OUTPUT_NAME")
                raw=value if type(value) is bytes else (json.dumps(value,sort_keys=True,indent=2)+"\n").encode()
                require(len(raw)<=PROFILE["controlBytes"],"LIVE_CONTROL_BOUND")
                p=output/name
                with p.open("xb") as stream:
                    stream.write(raw);stream.flush();os.fsync(stream.fileno())
                require(p.read_bytes()==raw,"LIVE_CONTROL_READBACK")
                return {"path":name,"bytes":len(raw),"sha256":sha(raw)}
            save_result=save
            def pin(name):
                p=output/name;raw,_=read(p,PROFILE["stdoutBytes"],budget)
                return {"path":name,"bytes":len(raw),"sha256":sha(raw)}
            result["plan"]=save("plan.original.json",plan_raw)
            monitor_raw,_=read(regular(root,MONITOR_PATH),128*1024,budget)
            require(sha(monitor_raw)==MONITOR_SHA,"LIVE_FIXED_MONITOR")
            observer=module("live_signing_monitor",root/MONITOR_PATH,monitor_raw)
            result["toolsBefore"]={
                DRIVER_PATH:{"bytes":len(driver_raw),"sha256":sha(driver_raw)},
                MONITOR_PATH:{"bytes":len(monitor_raw),"sha256":sha(monitor_raw)},
                HELPER_PATH:{"bytes":len(helper_raw),"sha256":sha(helper_raw)}}
            inventory_raw,_=read(regular(root,plan["sourceInventory"]),PROFILE["sourceInventoryBytes"],budget)
            inventory=strict_json(inventory_raw)
            require(type(inventory) is dict and set(inventory)=={"schema","repository","commit","tree","files"}
                and inventory["schema"]=="cherri-complete-native-source-authority/1"
                and inventory["repository"]=="davidpovarsky/cherri"
                and inventory["commit"]==source["commitSha"] and inventory["tree"]==source["treeSha"]
                and type(inventory["files"]) is dict
                and 0<len(inventory["files"])<=PROFILE["sourceFiles"],"LIVE_SOURCE_INVENTORY")
            def snapshot_source():
                physical_paths(repo,inventory["files"],budget)
                files={};total=0
                for name,wanted in sorted(inventory["files"].items()):
                    budget.check()
                    require(type(wanted) is dict and set(wanted)=={"bytes","sha256","gitBlob","mode"},
                        "LIVE_SOURCE_ROW")
                    maximum=wanted["bytes"]
                    require(type(maximum) is int and 0<=maximum<=PROFILE["sourceBytes"],
                        "LIVE_SOURCE_ROW_BYTES")
                    raw,info=read(regular(repo,name),maximum,budget)
                    total+=len(raw);require(total<=PROFILE["sourceBytes"],"LIVE_SOURCE_TOTAL")
                    git_blob=hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
                    mode=stat.S_IMODE(info.st_mode)
                    require(len(raw)==maximum and sha(raw)==wanted["sha256"]
                        and git_blob==wanted["gitBlob"]
                        and wanted["mode"] in ("100644","100755")
                        and mode&0o111==(0o111 if wanted["mode"]=="100755" else 0),
                        "LIVE_SOURCE_PHYSICAL_BYTES")
                    files[name]={"bytes":len(raw),"sha256":sha(raw),"blob":git_blob,"mode":mode}
                physical_paths(repo,inventory["files"],budget)
                return {"source":source["commitSha"],"tree":source["treeSha"],"files":files}
            go=plan["goBinary"]
            require(type(go) is dict and set(go)=={"path","bytes","sha256"}
                and type(go["path"]) is str and go["path"].startswith("/")
                and Path(go["path"]).name=="go" and type(go["bytes"]) is int
                and 0<go["bytes"]<=256*1024*1024,"LIVE_GO_TOOL")
            go_raw,_=read(Path(go["path"]),go["bytes"],budget)
            require(len(go_raw)==go["bytes"] and sha(go_raw)==go["sha256"],"LIVE_GO_TOOL_PIN")
            result["goBinary"]=dict(go)
            before=snapshot_source()
            result["sourceBefore"]=save("source-before.original.json",before)
            argv=[go["path"],"test","-json","-count=1","-timeout=18m","-run",SELECTOR,"."]
            env=child_environment(nonce,source,output)
            last_resource=[0.0]
            def guard():
                budget.check()
                for channel,limit in (("stdout",PROFILE["stdoutBytes"]),("stderr",PROFILE["stderrBytes"])):
                    p=output/"commands"/(COMMAND_NAME+"."+channel+".original")
                    if p.exists():
                        require(p.stat().st_size<=limit,"LIVE_GO_STREAM_BOUND")
                now=time.monotonic()
                if now-last_resource[0]>=5:
                    resources(output);last_resource[0]=now
            result["preGoAdmission"]=resources(output)
            monitor=observer.LiveSigningMonitor(helper,budget,argv,nonce,source["commitSha"],guard)
            process=helper.run_owned(argv,cwd=str(repo),env=env,output=output/"commands",
                name=COMMAND_NAME,budget=budget,seconds=1200,monitor=monitor,journal=monitor.journal)
            guard()
            result["command"]=pin("commands/"+COMMAND_NAME+".start.original.json")
            result["process"]=pin("commands/"+COMMAND_NAME+".process.original.json")
            result["stdout"]=pin("commands/"+COMMAND_NAME+".stdout.original")
            result["stderr"]=pin("commands/"+COMMAND_NAME+".stderr.original")
            helper.require_success(process)
            ancestry=monitor.finish(process)
            ancestry_raw=(json.dumps(ancestry,sort_keys=True,indent=2)+"\n").encode()
            require(len(ancestry_raw)<=observer.MAX_ORIGINAL,"LIVE_ANCESTRY_OUTPUT_BOUND")
            result["ancestry"]=save("ancestry.original.json",ancestry_raw)
            result["status"]="PASS"
        except BaseException as error:
            result["error"]={"type":type(error).__name__,"message":str(error)}
            result["status"]="FAILED"
        finally:
            with budget.finalizing():
                if monitor is not None:
                    monitor.close()
                try:
                    if before is not None:
                        after=snapshot_source()
                        result["sourceAfter"]=save("source-after.original.json",after)
                        require(after==before,"LIVE_SOURCE_CHANGED_AFTER")
                    require(output_owned and save_result is not None,"LIVE_OUTPUT_NOT_CREATED")
                    current={}
                    for name in (DRIVER_PATH,MONITOR_PATH,HELPER_PATH):
                        raw,_=read(regular(root,name),128*1024,budget)
                        current[name]={"bytes":len(raw),"sha256":sha(raw)}
                    result["toolsAfter"]=current
                    actual_go,_=read(Path(go["path"]),go["bytes"],budget)
                    result["goBinaryAfter"]={"path":go["path"],"bytes":len(actual_go),"sha256":sha(actual_go)}
                    require(result["goBinaryAfter"]==result["goBinary"],"LIVE_GO_TOOL_CHANGED_AFTER")
                    require(current==result.get("toolsBefore"),"LIVE_TOOL_SOURCE_CHANGED_AFTER")
                    require(sha(read(regular(root,PLAN_PATH),PROFILE["controlBytes"],budget)[0])==
                        result["plan"]["sha256"],"LIVE_PLAN_CHANGED_AFTER")
                    result["finishedUTC"]=utc()
                    result["ownerElapsedSeconds"]=time.monotonic()-budget.started
                    require(result["ownerElapsedSeconds"]<1500,"LIVE_OWNER_WHOLE_LIMIT")
                except BaseException as error:
                    result["status"]="FAILED"
                    result["closingError"]={"type":type(error).__name__,"message":str(error)}
                if output_owned and save_result is not None:
                    publish_terminal(terminal,save_result)
                else:
                    print(json.dumps({"status":"FAILED_PARTIAL_OUTPUT" if output_owned else "FAILED_BEFORE_OUTPUT",
                        "ownedOutput":str(output) if output_owned else None,"error":result["error"]},sort_keys=True),flush=True)
    return terminal_exit(terminal)

if __name__ == "__main__":
    raise SystemExit(main())
