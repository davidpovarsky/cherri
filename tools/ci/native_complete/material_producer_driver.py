"""One fixed, source-bound canonical/packet Go producer.

This is a new Linux controller transport, not a recovered historical owner.
All collector argv are unchanged. Original467 owns exactly one Go child;
1500 whole/8 cleanup/120 closing are explicit new transport maxima. Each
role has a fixed child maximum; final packet53 remains exactly180 seconds.
This producer exports originals and grants no native or semantic acceptance.
"""
from __future__ import annotations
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
DRIVER_PATH = "tools/ci/native_complete/material_producer_driver.py"
PLAN_PREFIX = "tools/ci/native_complete/material_plans/"
HELPER_PATH = "tools/ci/distinct_functions/owned_source_process.py"
HELPER_SHA = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
PROFILE = {"schema":"cherri-native-material-producer-profile/1",
    "metadataAdmissionSeconds":15,"wholeSeconds":1500,"cleanupSeconds":8,
    "closingSeconds":120,"goChildren":1,"stdoutBytes":64*1024*1024,
    "stderrBytes":2*1024*1024,"availableRAMBytes":2*1024**3,
    "availableFilesystemBytes":4*1024**3,"sourceInventoryBytes":16*1024*1024,
    "sourceFiles":20000,"sourceBytes":512*1024*1024,"controlBytes":16*1024*1024,
    "packetInputBytes":64*1024*1024,"nativeChildren":0,"signingChildren":0}
COMMANDS = {
    "flow": {
        "argv": [
            "test",
            "-json",
            "-count=1",
            "-timeout=3m",
            "-run",
            "^(TestP15RP24CombinedReturnRecursionUnit|TestP15RP24CombinedReturnRecursionNative|TestP15RP18ObservableShortCircuitUnit|TestP15RP18ObservableShortCircuitNative|TestBackendRecovery13TypedShortCircuitUnit|TestBackendRecovery13TypedShortCircuitNative|TestP15NativeFlowContractFixtureExport)$",
            "."
        ],
        "commandSeconds": 600,
        "goTimeout": "3m"
    },
    "loops": {
        "argv": [
            "test",
            "-json",
            "-count=1",
            "-timeout=3m",
            "-run",
            "^(TestP15F02LoopScopeUnit|TestP15F02LoopNativeGraph|TestP15RP22LoopBindingsUnit|TestP15RP22LoopNativeGraph|TestBackendRecovery12LoopIdentityUnit|TestBackendRecovery12LoopNativeGraph|TestP15NativeLoopContractFixtureExport)$",
            "."
        ],
        "commandSeconds": 600,
        "goTimeout": "3m"
    },
    "numeric": {
        "argv": [
            "test",
            "-json",
            "-count=1",
            "-timeout=3m",
            "-run",
            "^(TestP15RP15CompoundOnceUnit|TestP15RP15CompoundOnceNative|TestP15RP17ComparisonsArithmeticUnit|TestP15RP17ComparisonsArithmeticNative|TestP15RP19LiteralUnicodeUnit|TestP15RP19LiteralUnicodeNativeRoundTrip|TestBackendRecovery08InlineCodecUnit|TestBackendRecovery08InlineCodecNativeRoundTrip|TestP15RP21SafeIndexUnit|TestP15RP21SafeIndexNative|TestP15BRG16NumericBoundsUnit|TestP15BRG16NumericBoundsNative|TestP15NativeNumericContractFixtureExport)$",
            "."
        ],
        "commandSeconds": 600,
        "goTimeout": "3m"
    },
    "typed": {
        "argv": [
            "test",
            "-json",
            "-count=1",
            "-timeout=3m",
            "-run",
            "^(TestP15RP25CombinedDefaultTransportUnit|TestP15RP25CombinedDefaultTransportNative|TestP15BRG11CombinedParameterFormsUnit|TestP15BRG11CombinedParameterFormsNative|TestP15NativeTypedDefaultFixtureExport)$",
            "."
        ],
        "commandSeconds": 600,
        "goTimeout": "3m"
    },
    "rp12": {
        "argv": [
            "test",
            "-json",
            "-count=1",
            "-timeout=3m",
            "-run",
            "^(TestP15RP12NamedEffectsUnit|TestP15RP12NamedEffectsNative|TestP15NativeRP12OriginalFixtureExport)$",
            "."
        ],
        "commandSeconds": 600,
        "goTimeout": "3m"
    },
    "signing": {
        "argv": [
            "test",
            "-json",
            "-count=1",
            "-timeout=3m",
            "-run",
            "^(TestBackendRecovery26ExplicitBytesAfterSequentialCompilation|TestBackendRecovery26ExplicitFileAfterSequentialCompilation|TestBackendRecovery26MobileAfterSequentialCompilation|TestP15NativeExplicitSigningFixtureExport)$",
            "."
        ],
        "commandSeconds": 600,
        "goTimeout": "3m"
    },
    "supplement": {
        "argv": [
            "test",
            "-count=1",
            "-json",
            "-timeout=15m",
            "-run",
            "^(TestBackendRecovery10CaptureOrderNative|TestBackendRecovery10CaptureOrderUnit|TestBackendRecovery14ValueBlockReturnNative|TestBackendRecovery14ValueBlockReturnUnit|TestBackendRecovery15JoinedTransportNative|TestBackendRecovery15JoinedTransportUnit|TestBackendRecovery15LoweringFailurePropagation|TestP15NativeCompleteSupplementExportGuards|TestP15NativeCompleteSupplementFixtureExport|TestP15NativeValueBlockClipboardIdentity|TestP15RP14TypedCaptureNative|TestP15RP14TypedCaptureUnit|TestP15RP26CallerInputVoidNative|TestP15RP26PartialMarkerInputBoundaries)$",
            "."
        ],
        "commandSeconds": 1200,
        "goTimeout": "15m"
    },
    "packet149": {
        "argv": [
            "test",
            "-json",
            "-count=1",
            "-timeout=3m",
            "-run",
            "^(TestP15NativeCompleteRuntimePackets|TestP15NativeCompletePacketGraphGuards|TestP15NativeCompletePacketInputGuards|TestP15NativeCompletePacketSelfDescriptorGuards)$",
            "."
        ],
        "commandSeconds": 600,
        "goTimeout": "3m"
    },
    "packet53": {
        "argv": [
            "test",
            "-json",
            "-count=1",
            "-timeout=3m",
            "-run",
            "^TestP15Dedicated53NativePackets$",
            "."
        ],
        "commandSeconds": 180,
        "goTimeout": "3m"
    }
}
PLAN_KEYS = {"schema","producer","compilerSource","attemptNonce",
    "compilerDirectory","sourceInventory","goBinary","outputDirectory",
    "packetToken","packetInput"}
ENV_KEYS = ("CHERRI_NATIVE_COMPLETE_SIGNING","CHERRI_NATIVE_COMPLETE_SIGNING_NONCE",
    "CHERRI_NATIVE_COMPLETE_SIGNING_SOURCE","CHERRI_NATIVE_COMPLETE_PACKET_INPUTS",
    "CHERRI_NATIVE_COMPLETE_PACKET_INPUT_SHA256","CHERRI_NATIVE_COMPLETE_COMPILER_SHA",
    "CHERRI_NATIVE_COMPLETE_COMPILER_TREE","CHERRI_DEDICATED53_PACKET_TOKEN")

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
            require(k not in result, "MATERIAL_DUPLICATE_JSON_KEY")
            result[k] = v
        return result
    return json.loads(raw, object_pairs_hook=pairs,
        parse_constant=lambda _: (_ for _ in ()).throw(ValueError("MATERIAL_NONFINITE_JSON")))

def relative(name):
    return (type(name) is str and bool(name) and len(name) <= 2048
        and "\x00" not in name and "\\" not in name and ":" not in name
        and not any(ord(x) < 32 for x in name)
        and not name.startswith("/") and not name.endswith("/")
        and PurePosixPath(name).as_posix() == name and all(x not in (".","..","") for x in name.split("/")))

def regular(root, name):
    require(relative(name), "MATERIAL_SOURCE_RELATIVE_PATH")
    p = root
    for piece in PurePosixPath(name).parts:
        p = p/piece
        require(not p.is_symlink(), "MATERIAL_SOURCE_SYMLINK")
    require(p.is_file(), "MATERIAL_SOURCE_REGULAR")
    return p

def read(path, maximum, budget=None):
    before = path.stat()
    require(stat.S_ISREG(before.st_mode) and not path.is_symlink()
            and 0 <= before.st_size <= maximum, "MATERIAL_FILE_BOUND")
    chunks=[];total=0
    with path.open("rb") as stream:
        while True:
            if budget is not None:
                budget.check()
            part=stream.read(1024*1024)
            if not part:
                break
            total+=len(part);require(total<=maximum,"MATERIAL_FILE_GROWTH");chunks.append(part)
    after=path.stat()
    require((before.st_dev,before.st_ino,before.st_size,before.st_mtime_ns)==
            (after.st_dev,after.st_ino,after.st_size,after.st_mtime_ns), "MATERIAL_FILE_CHANGED")
    return b"".join(chunks), before

def module(name,path,raw):
    spec=importlib.util.spec_from_file_location(name,path)
    value=importlib.util.module_from_spec(spec)
    sys.modules[name]=value
    require(path.read_bytes()==raw,"MATERIAL_MODULE_CHANGED")
    exec(compile(raw, str(path), "exec"), value.__dict__)
    return value

def metadata_timeout(*_):
    raise TimeoutError("MATERIAL_METADATA_ADMISSION_DEADLINE")

def resources(path):
    available=None
    for line in Path("/proc/meminfo").read_text().splitlines():
        if line.startswith("MemAvailable:"):
            available=int(line.split()[1])*1024
    fs=os.statvfs(path);disk=fs.f_bavail*fs.f_frsize
    require(available is not None and available>=PROFILE["availableRAMBytes"]
        and disk>=PROFILE["availableFilesystemBytes"],"MATERIAL_RESOURCE_ADMISSION")
    return {"availableRAMBytes":available,"availableFilesystemBytes":disk}


def validate_plan(plan):
    require(type(plan) is dict and set(plan)==PLAN_KEYS
        and plan["schema"]=="cherri-native-material-producer-plan/1","MATERIAL_PLAN_SCHEMA")
    kind=plan["producer"]
    require(type(kind) is str and kind in COMMANDS,"MATERIAL_FIXED_PRODUCER")
    source=plan["compilerSource"]
    require(type(source) is dict and set(source)=={"commitSha","treeSha"}
        and all(type(v) is str and re.fullmatch(r"[0-9a-f]{40}",v)
                for v in source.values()),"MATERIAL_COMPILER_SOURCE")
    nonce=plan["attemptNonce"]
    require(type(nonce) is str and re.fullmatch(r"[0-9a-f]{32}",nonce)
        and nonce!="0"*32,"MATERIAL_FRESH_ATTEMPT_NONCE")
    require(all(relative(plan[k]) for k in ("compilerDirectory","sourceInventory","outputDirectory")),
        "MATERIAL_PLAN_PATHS")
    go=plan["goBinary"]
    require(type(go) is dict and set(go)=={"path","bytes","sha256"}
        and type(go["path"]) is str and go["path"].startswith("/")
        and Path(go["path"]).name=="go" and type(go["bytes"]) is int
        and 0<go["bytes"]<=256*1024*1024
        and type(go["sha256"]) is str and re.fullmatch(r"[0-9a-f]{64}",go["sha256"]),
        "MATERIAL_GO_TOOL")
    if kind in ("packet149","packet53"):
        token=plan["packetToken"]
        require(type(token) is str and re.fullmatch(r"[0-9a-f]{32}",token)
            and token!="0"*32,"MATERIAL_FRESH_PACKET_TOKEN")
    else:
        require(plan["packetToken"] is None,"MATERIAL_CANONICAL_TOKEN_ABSENT")
    if kind=="packet149":
        item=plan["packetInput"]
        require(type(item) is dict and set(item)=={"path","bytes","sha256"}
            and relative(item["path"]) and type(item["bytes"]) is int
            and 0<item["bytes"]<=PROFILE["packetInputBytes"]
            and type(item["sha256"]) is str and re.fullmatch(r"[0-9a-f]{64}",item["sha256"]),
            "MATERIAL_EXACT_PACKET_INPUT")
    else:
        require(plan["packetInput"] is None,"MATERIAL_PACKET_INPUT_ABSENT")
    return plan

def plan_path(kind):
    require(type(kind) is str and kind in COMMANDS,"MATERIAL_FIXED_PRODUCER")
    return PLAN_PREFIX+kind+".json"

def actual_argv(plan):
    validate_plan(plan)
    return [plan["goBinary"]["path"],*COMMANDS[plan["producer"]]["argv"]]

def packet_input(raw,plan):
    """Only input/source pin admission. Original Go and Python parsers remain mandatory."""
    validate_plan(plan)
    require(plan["producer"]=="packet149" and type(raw) is bytes,
        "MATERIAL_PACKET_INPUT_KIND")
    pin=plan["packetInput"]
    require(len(raw)==pin["bytes"] and sha(raw)==pin["sha256"],
        "MATERIAL_PACKET_INPUT_DIGEST")
    value=strict_json(raw)
    require(type(value) is dict
        and value.get("schema")=="cherri-native-complete-packet-inputs/1"
        and value.get("compilerCommitSha")==plan["compilerSource"]["commitSha"]
        and value.get("compilerTreeSha")==plan["compilerSource"]["treeSha"]
        and value.get("packetToken")==plan["packetToken"]
        and type(value.get("cases")) is list and len(value["cases"])==122
        and value.get("nativeExecuted") is False
        and value.get("formalAcceptanceGranted") is False,
        "MATERIAL_PACKET_INPUT_SOURCE_TOKEN")
    return value

def child_environment(plan,output,packet_path=None):
    validate_plan(plan)
    env=dict(os.environ)
    for name in ENV_KEYS:
        env.pop(name,None)
    env.update(GOTOOLCHAIN="local",GOENV="off",GOWORK="off",GOFLAGS="-p=1",GOMAXPROCS="2",
        TMPDIR=str(output/"tmp"),PYTHONDONTWRITEBYTECODE="1")
    if plan["producer"]=="packet149":
        require(packet_path is not None and Path(packet_path).is_absolute(),
            "MATERIAL_ACTUAL_PACKET_INPUT_PATH")
        env.update(CHERRI_NATIVE_COMPLETE_PACKET_INPUTS=str(packet_path),
            CHERRI_NATIVE_COMPLETE_PACKET_INPUT_SHA256=plan["packetInput"]["sha256"],
            CHERRI_NATIVE_COMPLETE_COMPILER_SHA=plan["compilerSource"]["commitSha"],
            CHERRI_NATIVE_COMPLETE_COMPILER_TREE=plan["compilerSource"]["treeSha"])
    elif plan["producer"]=="packet53":
        env["CHERRI_DEDICATED53_PACKET_TOKEN"]=plan["packetToken"]
    return env

def physical_paths(repo, expected_files, budget):
    """Close the whole physical source path set; only root ordinary .git is metadata."""
    expected_files=set(expected_files)
    require(expected_files and all(relative(name) for name in expected_files),
        "MATERIAL_SOURCE_RELATIVE_PATH")
    expected_directories=set()
    for name in expected_files:
        for parent in PurePosixPath(name).parents:
            if str(parent)!=".":
                expected_directories.add(str(parent))
    require(not expected_files.intersection(expected_directories),"MATERIAL_SOURCE_PATH_COLLISION")
    require(repo.is_dir() and not repo.is_symlink(),"MATERIAL_PHYSICAL_SOURCE_ROOT")
    seen_files=set();seen_directories=set();pending=[repo];unexpected_file=False
    while pending:
        budget.check()
        here=pending.pop()
        before=here.stat()
        require(stat.S_ISDIR(before.st_mode) and not here.is_symlink(),
            "MATERIAL_PHYSICAL_SOURCE_DIRECTORY")
        with os.scandir(here) as entries:
            for entry in entries:
                budget.check()
                path=here/entry.name
                info=entry.stat(follow_symlinks=False)
                name=path.relative_to(repo).as_posix()
                if here==repo and entry.name==".git":
                    require(stat.S_ISDIR(info.st_mode) and not stat.S_ISLNK(info.st_mode),
                        "MATERIAL_ORDINARY_ROOT_GIT_METADATA")
                    continue
                require(not stat.S_ISLNK(info.st_mode),"MATERIAL_SOURCE_SYMLINK")
                if stat.S_ISDIR(info.st_mode):
                    require(name in expected_directories,"MATERIAL_SOURCE_DIRECTORY_SET")
                    seen_directories.add(name);pending.append(path)
                elif stat.S_ISREG(info.st_mode):
                    if name in expected_files:
                        seen_files.add(name)
                    else:
                        unexpected_file=True
                else:
                    raise RuntimeError("MATERIAL_NONREGULAR_SOURCE_ENTRY")
        after=here.stat()
        require((before.st_dev,before.st_ino,before.st_mtime_ns)==
                (after.st_dev,after.st_ino,after.st_mtime_ns),
            "MATERIAL_SOURCE_DIRECTORY_CHANGED")
    require(not unexpected_file and seen_files==expected_files,"MATERIAL_SOURCE_FILE_SET")
    require(seen_directories==expected_directories,"MATERIAL_SOURCE_DIRECTORY_SET")

def snapshot_source(repo,inventory,source,budget):
    require(type(inventory) is dict
        and set(inventory)=={"schema","repository","commit","tree","files"}
        and inventory["schema"]=="cherri-complete-native-source-authority/1"
        and inventory["repository"]=="davidpovarsky/cherri"
        and inventory["commit"]==source["commitSha"] and inventory["tree"]==source["treeSha"]
        and type(inventory["files"]) is dict
        and 0<len(inventory["files"])<=PROFILE["sourceFiles"],"MATERIAL_SOURCE_INVENTORY")
    physical_paths(repo,inventory["files"],budget)
    files={};total=0
    for name,wanted in sorted(inventory["files"].items()):
        budget.check()
        require(type(wanted) is dict and set(wanted)=={"bytes","sha256","gitBlob","mode"},
            "MATERIAL_SOURCE_ROW")
        maximum=wanted["bytes"]
        require(type(maximum) is int and 0<=maximum<=PROFILE["sourceBytes"],
            "MATERIAL_SOURCE_ROW_BYTES")
        raw,info=read(regular(repo,name),maximum,budget)
        total+=len(raw);require(total<=PROFILE["sourceBytes"],"MATERIAL_SOURCE_TOTAL")
        git_blob=hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
        mode=stat.S_IMODE(info.st_mode)
        require(len(raw)==maximum and sha(raw)==wanted["sha256"]
            and git_blob==wanted["gitBlob"]
            and wanted["mode"] in ("100644","100755")
            and mode&0o111==(0o111 if wanted["mode"]=="100755" else 0),
            "MATERIAL_SOURCE_PHYSICAL_BYTES")
        files[name]={"bytes":len(raw),"sha256":sha(raw),"blob":git_blob,"mode":mode}
    physical_paths(repo,inventory["files"],budget)
    return {"source":source["commitSha"],"tree":source["treeSha"],"files":files}

def main():
    signal.signal(signal.SIGALRM, metadata_timeout)
    signal.alarm(PROFILE["metadataAdmissionSeconds"])
    parser=argparse.ArgumentParser()
    parser.add_argument("--plan",required=True)
    args=parser.parse_args()
    root=Path(__file__).resolve().parents[3]
    require(sys.platform=="linux","MATERIAL_LINUX_TRANSPORT")
    require(args.plan in {plan_path(k) for k in COMMANDS},"MATERIAL_FIXED_PLAN_PATH")
    require(Path(__file__).resolve()==root/DRIVER_PATH,"MATERIAL_FIXED_DRIVER_PATH")
    driver_raw,_=read(root/DRIVER_PATH,128*1024)
    helper_raw,_=read(regular(root,HELPER_PATH),64*1024)
    require(len(helper_raw)==13465 and sha(helper_raw)==HELPER_SHA,"MATERIAL_ORIGINAL_467_HELPER")
    helper=module("material_original467",root/HELPER_PATH,helper_raw)
    signal.setitimer(signal.ITIMER_REAL,0)
    result={"schema":"cherri-native-material-producer-result/1","status":"FAILED",
        "startedUTC":utc(),"error":None,"nativeExecuted":False,"formalAcceptance":False}
    output=None;process=None;before=None;output_owned=False;save_result=None
    with helper.WholeBudget(PROFILE["wholeSeconds"],cleanup_seconds=8,final_reserve=120) as budget:
        try:
            plan_raw,_=read(regular(root,args.plan),PROFILE["controlBytes"],budget)
            plan=validate_plan(strict_json(plan_raw));kind=plan["producer"]
            require(args.plan==plan_path(kind),"MATERIAL_PLAN_KIND_JOIN")
            config=COMMANDS[kind]
            result["producer"]=kind
            result["profile"]=dict(PROFILE,commandSeconds=config["commandSeconds"],goTimeout=config["goTimeout"])
            source=plan["compilerSource"]
            repo=root/plan["compilerDirectory"];output=root/plan["outputDirectory"]
            require(repo.is_dir() and not repo.is_symlink() and repo.resolve()==repo
                and not output.exists() and repo not in output.parents and output not in repo.parents,
                "MATERIAL_ISOLATED_SOURCE_AND_OUTPUT")
            result["admission"]=resources(root)
            output.mkdir(mode=0o700,parents=False);output_owned=True
            (output/"commands").mkdir();(output/"tmp").mkdir()
            def save(name,value,maximum=None):
                require(relative(name),"MATERIAL_OUTPUT_NAME")
                raw=value if type(value) is bytes else (json.dumps(value,sort_keys=True,indent=2)+"\n").encode()
                maximum=PROFILE["controlBytes"] if maximum is None else maximum
                require(len(raw)<=maximum,"MATERIAL_CONTROL_BOUND")
                p=output/name
                with p.open("xb") as stream:
                    stream.write(raw);stream.flush();os.fsync(stream.fileno())
                require(p.read_bytes()==raw,"MATERIAL_CONTROL_READBACK")
                return {"path":name,"bytes":len(raw),"sha256":sha(raw)}
            save_result=save
            def pin(name):
                raw,_=read(output/name,PROFILE["stdoutBytes"],budget)
                return {"path":name,"bytes":len(raw),"sha256":sha(raw)}
            result["plan"]=save("plan.original.json",plan_raw)
            result["toolsBefore"]={
                DRIVER_PATH:{"bytes":len(driver_raw),"sha256":sha(driver_raw)},
                HELPER_PATH:{"bytes":len(helper_raw),"sha256":sha(helper_raw)}}
            inventory_raw,_=read(regular(root,plan["sourceInventory"]),PROFILE["sourceInventoryBytes"],budget)
            inventory=strict_json(inventory_raw)
            result["sourceAuthority"]=save("source-authority.original.json",inventory_raw)
            go=plan["goBinary"]
            go_raw,_=read(Path(go["path"]),go["bytes"],budget)
            require(len(go_raw)==go["bytes"] and sha(go_raw)==go["sha256"],"MATERIAL_GO_TOOL_PIN")
            result["goBinary"]=dict(go)
            before=snapshot_source(repo,inventory,source,budget)
            result["sourceBefore"]=save("source-before.original.json",before)
            packet_path=None;packet_raw=None
            if kind=="packet149":
                packet_path=regular(root,plan["packetInput"]["path"])
                packet_raw,_=read(packet_path,PROFILE["packetInputBytes"],budget)
                packet_input(packet_raw,plan)
                result["packetInput"]=save("packet-inputs.original.json",packet_raw,PROFILE["packetInputBytes"])
            argv=actual_argv(plan);env=child_environment(plan,output,packet_path)
            command_name="001-"+kind
            last_resource=[0.0]
            def guard():
                budget.check()
                for channel,limit in (("stdout",PROFILE["stdoutBytes"]),("stderr",PROFILE["stderrBytes"])):
                    p=output/"commands"/(command_name+"."+channel+".original")
                    if p.exists():
                        require(p.stat().st_size<=limit,"MATERIAL_GO_STREAM_BOUND")
                now=time.monotonic()
                if now-last_resource[0]>=5:
                    resources(output);last_resource[0]=now
            result["preGoAdmission"]=resources(output)
            process=helper.run_owned(argv,cwd=str(repo),env=env,output=output/"commands",
                name=command_name,budget=budget,seconds=config["commandSeconds"],monitor=guard)
            guard()
            for key,suffix in (("command","start.original.json"),("process","process.original.json"),
                               ("stdout","stdout.original"),("stderr","stderr.original")):
                result[key]=pin("commands/"+command_name+"."+suffix)
            helper.require_success(process)
            result["status"]="PASS"
        except BaseException as error:
            result["error"]={"type":type(error).__name__,"message":str(error)}
            result["status"]="FAILED"
        finally:
            with budget.finalizing():
                try:
                    if before is not None:
                        after=snapshot_source(repo,inventory,source,budget)
                        result["sourceAfter"]=save("source-after.original.json",after)
                        require(after==before,"MATERIAL_SOURCE_CHANGED_AFTER")
                    require(output_owned and save_result is not None,"MATERIAL_OUTPUT_NOT_CREATED")
                    current={}
                    for name in (DRIVER_PATH,HELPER_PATH):
                        raw,_=read(regular(root,name),128*1024,budget)
                        current[name]={"bytes":len(raw),"sha256":sha(raw)}
                    result["toolsAfter"]=current
                    actual_go,_=read(Path(go["path"]),go["bytes"],budget)
                    result["goBinaryAfter"]={"path":go["path"],"bytes":len(actual_go),"sha256":sha(actual_go)}
                    require(result["goBinaryAfter"]==result["goBinary"],"MATERIAL_GO_TOOL_CHANGED_AFTER")
                    require(current==result.get("toolsBefore"),"MATERIAL_TOOL_SOURCE_CHANGED_AFTER")
                    require(read(regular(root,args.plan),PROFILE["controlBytes"],budget)[0]==plan_raw,
                        "MATERIAL_PLAN_CHANGED_AFTER")
                    require(read(regular(root,plan["sourceInventory"]),PROFILE["sourceInventoryBytes"],budget)[0]
                        ==inventory_raw,"MATERIAL_SOURCE_AUTHORITY_CHANGED_AFTER")
                    if packet_raw is not None:
                        require(read(packet_path,PROFILE["packetInputBytes"],budget)[0]==packet_raw,
                            "MATERIAL_PACKET_INPUT_CHANGED_AFTER")
                    result["finishedUTC"]=utc()
                    result["ownerElapsedSeconds"]=time.monotonic()-budget.started
                    require(result["ownerElapsedSeconds"]<PROFILE["wholeSeconds"],"MATERIAL_OWNER_WHOLE_LIMIT")
                except BaseException as error:
                    result["status"]="FAILED"
                    result["closingError"]={"type":type(error).__name__,"message":str(error)}
                if output_owned and save_result is not None:
                    final=save_result("result.original.json",result)
                    print(json.dumps(final,sort_keys=True),flush=True)
                else:
                    print(json.dumps({"status":"FAILED_PARTIAL_OUTPUT" if output_owned else "FAILED_BEFORE_OUTPUT",
                        "ownedOutput":str(output) if output_owned else None,"error":result["error"]},sort_keys=True),flush=True)
    return 0 if result["status"]=="PASS" else 1

if __name__=="__main__":
    raise SystemExit(main())
