"""Prepare the exact previously acquired Go toolchain for one native-material job.

This is a new controller-only transport. The extractor below is byte-for-byte
the executed raw505 extractor. Its 360/8/25 prerequisite owner and original
120/10/120/60 child maxima are retained. It runs no Go test or native command.
The separate material/live driver retains its own unchanged owner/profile.
"""
from __future__ import annotations
from pathlib import Path, PurePosixPath
import datetime
import hashlib
import json
import os
import platform
import re
import signal
import stat
import sys
import time
from types import SimpleNamespace
import zipfile

sys.dont_write_bytecode = True
DRIVER_PATH = "tools/ci/native_complete/material_producer_driver.py"
DRIVER_SHA256 = "8bf011bd98cdcbe0fd3141053fdccc1f64c7ca652308fd5094495d03507a9a28"
PREPARE_PATH = "tools/ci/native_complete/prepare_material_toolchain.py"
SOURCE_INVENTORY = "tools/ci/native_complete/source-authority.original.json"
HELPER_PATH = "tools/ci/distinct_functions/owned_source_process.py"
HELPER_SHA256 = "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85"
WORKSPACE = Path("/home/runner/work/cherri/cherri")
TOOLCHAIN_URL = "https://proxy.golang.org/golang.org/toolchain/@v/v0.0.1-go1.24.13.linux-arm64.zip"
TOOLCHAIN_PREFIX = "golang.org/toolchain@v0.0.1-go1.24.13.linux-arm64"
TOOLCHAIN_ZIP_SHA256 = "50c7b3e59fa87479d8edf3e9ad81daa477c050fb580f2661cb3b8adaf70af86c"
TOOLCHAIN_ZIP_BYTES = 79300772
TOOLCHAIN_EXPANDED_BYTES = 232670599
TOOLCHAIN_ENTRIES = 10751
GO_SHA256 = "aedb1694ac1516bbd353a7c737f31be252f59f17746133d46f9e77f2f5fe9d22"
GO_BYTES = 13565385
PROFILE = {"schema":"cherri-native-material-toolchain-profile/1",
    "metadataAdmissionSeconds":15,"wholeSeconds":360,"cleanupSeconds":8,
    "closingSeconds":25,"downloadSeconds":120,"versionSeconds":10,
    "moduleDownloadSeconds":120,"moduleVerifySeconds":60,
    "availableRAMBytes":2*1024**3,"availableFilesystemBytes":4*1024**3,
    "stdoutBytes":4*1024*1024,"stderrBytes":2*1024*1024,
    "goBuildOrTestChildren":0,"nativeChildren":0}
fixed = None

def require(condition, code):
    if not condition:
        raise RuntimeError(code)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def utc():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()

def timeout(*_):
    raise TimeoutError("MATERIAL_TOOLCHAIN_METADATA_DEADLINE")

def stable_read(path, maximum, budget=None):
    before=path.lstat()
    require(stat.S_ISREG(before.st_mode) and not path.is_symlink()
        and 0<=before.st_size<=maximum,"TOOLCHAIN_REGULAR_INPUT_BOUND")
    pieces=[];total=0
    with path.open("rb") as stream:
        while True:
            if budget is not None: budget.check()
            part=stream.read(1024*1024)
            if not part: break
            total+=len(part);require(total<=maximum,"TOOLCHAIN_INPUT_GROWTH")
            pieces.append(part)
    after=path.lstat()
    require(tuple(getattr(before,k) for k in ("st_dev","st_ino","st_size","st_mtime_ns","st_ctime_ns"))==
        tuple(getattr(after,k) for k in ("st_dev","st_ino","st_size","st_mtime_ns","st_ctime_ns")),
        "TOOLCHAIN_INPUT_CHANGED")
    return b"".join(pieces)

def tool_pin(path,budget=None):
    raw=stable_read(path,256*1024*1024,budget)
    return {"path":str(path),"bytes":len(raw),"sha256":sha(raw)}

def context():
    require(sys.argv==[sys.argv[0]],"TOOLCHAIN_FIXED_ARGUMENTS")
    root=Path(__file__).resolve().parents[3]
    require(root==WORKSPACE/"controller" and Path(__file__).resolve()==root/PREPARE_PATH
        and os.environ.get("GITHUB_WORKSPACE")==str(WORKSPACE),
        "TOOLCHAIN_ACTUAL_RUNNER_PATH")
    require(sys.platform=="linux" and platform.machine() in ("aarch64","arm64")
        and os.getuid()!=0 and os.environ.get("RUNNER_ARCH")=="ARM64",
        "TOOLCHAIN_ORIGINAL_LINUX_ARM64")
    require(os.environ.get("GITHUB_ACTIONS")=="true"
        and os.environ.get("GITHUB_REPOSITORY")=="davidpovarsky/cherri"
        and os.environ.get("GITHUB_EVENT_NAME")=="create"
        and os.environ.get("GITHUB_RUN_ATTEMPT")=="1"
        and re.fullmatch("[0-9a-f]{40}",os.environ.get("GITHUB_SHA","")) is not None
        and re.fullmatch("[1-9][0-9]*",os.environ.get("GITHUB_RUN_ID","")) is not None,
        "TOOLCHAIN_ACTUAL_PROVIDER_CONTEXT")
    require(root.resolve()==root and root.is_dir() and not root.is_symlink(),
        "TOOLCHAIN_CONTROLLER_ROOT")
    return root

class Owner:
    def __init__(self,root,output,budget,driver,owned):
        self.root,self.out,self.budget,self.driver,self.owned=root,output,budget,driver,owned
        self.repo=root/"compiler-source";self.commands=output/"commands"
        self.commands.mkdir(mode=0o700)
        self.rows=[];self.last_resource=0.0
        self.minimum=driver.resources(root)
        self.current=None
        keep=("PATH","LANG","LC_ALL","LC_CTYPE","TZ")
        self.env={k:os.environ[k] for k in keep if k in os.environ}
        self.env.update(PATH="/usr/local/bin:/usr/bin:/bin",GOTOOLCHAIN="local",
            GOENV="off",GOWORK="off",GOFLAGS="-p=1 -mod=readonly",GOMAXPROCS="2",
            GOCACHE=str(fixed.BASE/"build-cache"),GOMODCACHE=str(fixed.BASE/"module-cache"),
            GOTMPDIR=str(fixed.BASE/"tmp"),TMPDIR=str(fixed.BASE/"tmp"),
            PYTHONDONTWRITEBYTECODE="1",GOPROXY="off",GOSUMDB="off")
    def read(self,path):
        return stable_read(Path(path),512*1024*1024,self.budget)
    def monitor(self):
        self.budget.check()
        if self.current:
            for channel,limit in (("stdout",PROFILE["stdoutBytes"]),("stderr",PROFILE["stderrBytes"])):
                p=self.commands/(self.current+"."+channel+".original")
                if p.exists():
                    require(p.stat().st_size<=limit,"TOOLCHAIN_COMMAND_STREAM_BOUND")
        now=time.monotonic()
        if now-self.last_resource>=5:
            current=self.driver.resources(self.root)
            for k in self.minimum:
                self.minimum[k]=min(self.minimum[k],current[k])
            self.last_resource=now
    def command(self,label,argv,seconds):
        self.current=f"{len(self.rows)+1:03d}-{label}"
        row=self.owned.run_owned([str(v) for v in argv],cwd=str(self.repo),env=self.env,
            output=self.commands,name=self.current,budget=self.budget,seconds=seconds,monitor=self.monitor)
        self.rows.append(row)
        self.monitor();self.owned.require_success(row)
        return self.commands/(self.current+".stdout.original")

def extract_toolchain(owner, archive):
    raw = owner.read(archive)
    fixed.require(len(raw) == fixed.TOOLCHAIN_ZIP_BYTES and fixed.sha(raw) == fixed.TOOLCHAIN_ZIP_SHA256,
                  "EXACT_TOOLCHAIN_ARCHIVE")
    destination = fixed.BASE/"toolchain"
    destination.mkdir(mode=0o700)
    rows, names, total = [], set(), 0
    prefix = PurePosixPath(fixed.TOOLCHAIN_PREFIX).parts
    with zipfile.ZipFile(archive) as source:
        entries = source.infolist()
        fixed.require(len(entries) == fixed.TOOLCHAIN_ENTRIES, "TOOLCHAIN_MEMBER_COUNT")
        for index, item in enumerate(entries):
            owner.budget.check()
            if index % 128 == 0:
                owner.monitor()
            relative = PurePosixPath(item.filename)
            mode = item.external_attr >> 16
            fixed.require(not relative.is_absolute() and relative.parts[:len(prefix)] == prefix and
                          len(relative.parts) > len(prefix) and
                          all(part not in ("", ".", "..") for part in relative.parts) and
                          item.filename not in names and not item.is_dir() and
                          stat.S_ISREG(mode) and mode & 0o7777 in (0o644, 0o755), "REGULAR_TOOLCHAIN_MEMBER")
            names.add(item.filename)
            total += item.file_size
            fixed.require(0 <= item.file_size <= 64*1024*1024 and total <= fixed.TOOLCHAIN_EXPANDED_BYTES,
                          "TOOLCHAIN_EXPANSION_BOUND")
            data = source.read(item)
            fixed.require(len(data) == item.file_size, "TOOLCHAIN_MEMBER_SIZE")
            target = destination/relative
            target.parent.mkdir(parents=True, exist_ok=True, mode=0o700)
            with target.open("xb") as stream:
                stream.write(data)
            os.chmod(target, mode & 0o777)
            fixed.require(fixed.sha(owner.read(target)) == fixed.sha(data), "TOOLCHAIN_READBACK")
            rows.append({"path": item.filename, "bytes": len(data), "sha256": fixed.sha(data),
                         "mode": mode & 0o777})
    fixed.require(total == fixed.TOOLCHAIN_EXPANDED_BYTES and fixed.sha(owner.read(fixed.GO)) == fixed.GO_SHA256,
                  "EXACT_EXPANDED_TOOLCHAIN")
    fixed.owned.original(owner.out/"toolchain.original.json", {"url": TOOLCHAIN_URL,
        "archiveSHA256": fixed.sha(raw), "archiveBytes": len(raw), "memberCount": len(rows),
        "expandedBytes": total, "goSHA256": fixed.GO_SHA256, "files": rows})


def main():
    global fixed
    signal.signal(signal.SIGALRM,timeout);signal.alarm(PROFILE["metadataAdmissionSeconds"])
    os.umask(0o077)
    root=context()
    source_raw=stable_read(root/PREPARE_PATH,128*1024)
    driver_raw=stable_read(root/DRIVER_PATH,128*1024)
    helper_raw=stable_read(root/HELPER_PATH,64*1024)
    require(sha(driver_raw)==DRIVER_SHA256 and len(helper_raw)==13465
        and sha(helper_raw)==HELPER_SHA256,"TOOLCHAIN_EXECUTED_SOURCE_AUTHORITY")
    driver_globals={"__name__":"material_toolchain_source_driver","__file__":str(root/DRIVER_PATH)}
    exec(compile(driver_raw,str(root/DRIVER_PATH),"exec"),driver_globals)
    driver=SimpleNamespace(**driver_globals)
    owned=driver.module("toolchain_original467",root/HELPER_PATH,helper_raw)
    signal.setitimer(signal.ITIMER_REAL,0)
    result={"schema":"cherri-native-material-toolchain-result/1","status":"FAILED",
        "startedUTC":utc(),"profile":PROFILE,"failures":[],
        "nativeExecuted":False,"goBuildOrTestExecuted":False,
        "runId":os.environ["GITHUB_RUN_ID"],"runAttempt":1,"controllerSha":os.environ["GITHUB_SHA"]}
    output=None;owner=None;before=None;created=False
    with owned.WholeBudget(360,cleanup_seconds=8,final_reserve=25) as budget:
        try:
            evidence=root/"evidence"
            require(evidence.is_dir() and not evidence.is_symlink()
                and evidence.resolve()==evidence,"TOOLCHAIN_EVIDENCE_PARENT")
            output=evidence/"toolchain-prerequisite"
            output.mkdir(mode=0o700);created=True
            base=root/"native-toolchain"
            base.mkdir(mode=0o700)
            fixed=SimpleNamespace(BASE=base,GO=base/"toolchain"/TOOLCHAIN_PREFIX/"bin/go",
                TOOLCHAIN_PREFIX=TOOLCHAIN_PREFIX,TOOLCHAIN_ZIP_BYTES=TOOLCHAIN_ZIP_BYTES,
                TOOLCHAIN_ZIP_SHA256=TOOLCHAIN_ZIP_SHA256,TOOLCHAIN_ENTRIES=TOOLCHAIN_ENTRIES,
                TOOLCHAIN_EXPANDED_BYTES=TOOLCHAIN_EXPANDED_BYTES,GO_SHA256=GO_SHA256,
                require=require,sha=sha,owned=owned)
            owner=Owner(root,output,budget,driver,owned)
            for name in ("downloads","module-cache","build-cache","tmp"):
                (base/name).mkdir(mode=0o700)
            for name,raw in (("prepare.source.py",source_raw),("driver.source.py",driver_raw),
                             ("owned_source_process.source.py",helper_raw)):
                owned.original(output/name,raw)
            inventory_raw=stable_read(root/SOURCE_INVENTORY,16*1024*1024,budget)
            inventory=driver.strict_json(inventory_raw)
            source={"commitSha":inventory["commit"],"treeSha":inventory["tree"]}
            result["compilerSource"]=source
            result["sourceAuthority"]=owned.original(output/"source-authority.original.json",inventory_raw)
            before=driver.snapshot_source(owner.repo,inventory,source,budget)
            result["sourceBefore"]=owned.original(output/"source-before.original.json",before)
            result["toolsBefore"]={"python":tool_pin(Path(sys.executable).resolve(),budget),
                "curl":tool_pin(Path("/usr/bin/curl").resolve(),budget)}
            archive=base/"downloads/toolchain.original.zip"
            owner.command("public-toolchain-download",["/usr/bin/curl","--fail","--location",
                "--silent","--show-error","--max-time","120","--max-filesize",str(TOOLCHAIN_ZIP_BYTES),
                "--output",str(archive),TOOLCHAIN_URL],120)
            extract_toolchain(owner,archive)
            result["goBinary"]=tool_pin(fixed.GO,budget)
            require(result["goBinary"]=={"path":str(fixed.GO),"bytes":GO_BYTES,"sha256":GO_SHA256},
                "TOOLCHAIN_EXACT_GO_TOOL")
            version=owner.command("pinned-go-version",[fixed.GO,"version"],10)
            require(owner.read(version).strip()==b"go version go1.24.13 linux/arm64","TOOLCHAIN_EXACT_VERSION")
            owner.env.update(GOPROXY="https://proxy.golang.org",GOSUMDB="sum.golang.org")
            try:
                owner.command("original-module-download",[fixed.GO,"mod","download","-json"],120)
                owner.command("original-module-verify",[fixed.GO,"mod","verify"],60)
            finally:
                owner.env.update(GOPROXY="off",GOSUMDB="off")
            result["status"]="PASS"
        except BaseException as error:
            result["status"]="FAILED"
            result["failures"].append({"stage":"prerequisite","type":type(error).__name__,"message":str(error)})
        finally:
            with budget.finalizing():
                try:
                    require(created and owner is not None,"TOOLCHAIN_OWNED_OUTPUT_REQUIRED")
                    if before is not None:
                        after=driver.snapshot_source(owner.repo,inventory,source,budget)
                        result["sourceAfter"]=owned.original(output/"source-after.original.json",after)
                        require(after==before,"TOOLCHAIN_SOURCE_CHANGED_AFTER")
                    result["toolsAfter"]={"python":tool_pin(Path(sys.executable).resolve(),budget),
                        "curl":tool_pin(Path("/usr/bin/curl").resolve(),budget)}
                    require(result["toolsAfter"]==result.get("toolsBefore"),"TOOLCHAIN_TOOL_CHANGED_AFTER")
                    for name,raw in ((PREPARE_PATH,source_raw),(DRIVER_PATH,driver_raw),(HELPER_PATH,helper_raw)):
                        require(stable_read(root/name,128*1024,budget)==raw,"TOOLCHAIN_CONTROLLER_SOURCE_CHANGED")
                    require(stable_read(root/SOURCE_INVENTORY,16*1024*1024,budget)==inventory_raw,
                        "TOOLCHAIN_SOURCE_AUTHORITY_CHANGED")
                    if result.get("goBinary"):
                        result["goBinaryAfter"]=tool_pin(fixed.GO,budget)
                        require(result["goBinaryAfter"]==result["goBinary"],"TOOLCHAIN_GO_CHANGED_AFTER")
                    result["finishedUTC"]=utc()
                    result["elapsedSeconds"]=time.monotonic()-budget.started
                    require(result["elapsedSeconds"]<360 and budget.cancel_signal is None,
                        "TOOLCHAIN_WHOLE_OR_INTERRUPTION")
                except BaseException as error:
                    result["status"]="FAILED"
                    result["failures"].append({"stage":"closing","type":type(error).__name__,"message":str(error)})
                result["processes"]=owner.rows if owner is not None else []
                result["minimumResources"]=owner.minimum if owner is not None else None
                if created:
                    pin=owned.original(output/"result.original.json",result)
                    print(json.dumps({"path":str(output/"result.original.json"),
                        "bytes":pin["bytes"],"sha256":pin["sha256"],"status":result["status"]},sort_keys=True),flush=True)
                else:
                    print(json.dumps({"status":"FAILED_BEFORE_OUTPUT","failures":result["failures"]},sort_keys=True),flush=True)
    return 0 if result["status"]=="PASS" else 1

if __name__=="__main__":
    raise SystemExit(main())
