"""New hosted transport for the original root selection and docs28.
All80 parents/1337 identities are required. Five selected trigger helpers use
their unchanged90s Go build. No private corpus, live signing or native credit.
"""
import sys
sys.dont_write_bytecode=True
import collections,contextlib,hashlib,importlib.util,io,json,os,platform,re,shutil,stat,subprocess,tempfile,time
from pathlib import Path
H=Path(__file__).resolve(strict=True).parent
B=json.loads((H/"execution-binding.original.json").read_bytes())
WORKSPACE=Path(os.environ["GITHUB_WORKSPACE"]);TEMPORARY=Path(os.environ["RUNNER_TEMP"])
W,C=WORKSPACE/"source",WORKSPACE/"controller"
O=TEMPORARY/B["outputName"]
RUNTIME=TEMPORARY/(B["outputName"]+"-runtime")
PUBLIC_INPUT=TEMPORARY/(B["outputName"]+"-public3-input")
for name,pin in B["products"].items():pin["path"]=str(RUNTIME/name)
MODULE_PATH=H/"module_prerequisite.py";MODULE_SHA=B["moduleSHA256"]
PREFIX="tools/ci/public_regression80/"
PINS={"fixed_source_owner.py":"8452dcf07565838816122a027c9800998b3b67ec6b917b5ac66fe8fd38625e81","owned_source_process.py":"4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85","observe_go_exclusive.py":"97e699223bc7438e6d4f9de643d9ebc27497e28e9c3a31715f93652c35248ba8"}
WHOLE,FINAL_RESERVE,CLEANUP,ROOT_SECONDS,DOC_SECONDS=1800,200,8,660,180
ROOT_FLOOR,GROWTH_ALLOWANCE,MEMORY_FLOOR,SHM_FLOOR,RUNTIME_FLOOR=805306368,67108864,2147483648,201326592,1073741824
ROOT_ARGV=[B["products"]["cherri.test"]["path"],*B["rootTest"]["command"][1:]]
ROOT_PARENTS=[name for row in B["rootTest"]["parents"]for name in row["parents"]]
DOC_RUNNER=H/"smoke_test_snippets.py"
GUIDE=H/"guide.md"
def need(ok,message):
 if not ok:raise ValueError(message)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def regular(path,maximum=80*1024**2):
 p=Path(path);before=p.lstat()
 need(stat.S_ISREG(before.st_mode)and not p.is_symlink()and before.st_size<=maximum,"BOUNDED_REGULAR_INPUT:"+str(p))
 raw=p.read_bytes();after=p.lstat()
 fields=lambda s:(s.st_dev,s.st_ino,s.st_mode,s.st_uid,s.st_gid,s.st_size,s.st_mtime_ns)
 need(len(raw)==before.st_size and fields(before)==fields(after),"STABLE_COMPLETE_INPUT:"+str(p))
 return raw
def capacity():
 mem={key:int(value.strip().split()[0])*1024 for key,value in(line.split(":",1)for line in Path("/proc/meminfo").read_text().splitlines())}
 return {"root":min(shutil.disk_usage(p).free for p in(W,C,TEMPORARY)),"shm":shutil.disk_usage("/dev/shm").free,"runtime":shutil.disk_usage(TEMPORARY).free,"memoryAvailable":mem["MemAvailable"]}
def load_original_helpers():
 for name,digest in PINS.items():need(sha(regular(H/name))==digest,"UNCHANGED_ORIGINAL_PRIMITIVE:"+name)
 spec=importlib.util.spec_from_file_location("focused_hosted_fixed845",H/"fixed_source_owner.py")
 fixed=importlib.util.module_from_spec(spec);sys.modules[spec.name]=fixed;spec.loader.exec_module(fixed)
 need(sha(regular(MODULE_PATH))==MODULE_SHA,"EXACT_REVIEWED_SHARED_PREREQUISITE")
 spec=importlib.util.spec_from_file_location("focused_hosted_module_prerequisite",MODULE_PATH)
 dep=importlib.util.module_from_spec(spec);sys.modules[spec.name]=dep;spec.loader.exec_module(dep)
 ctx=dep.context()
 need(ctx["source"]==W and ctx["controller"]==C and ctx["producerOutput"]==O and ctx["binding"]["role"]==B["role"]and ctx["binding"]["source"]==B["source"]and ctx["binding"]["tree"]==B["tree"]and ctx["binding"]["parents"]==B["parents"]and ctx["binding"]["sourceFileCount"]==B["files"],"EXACT_DEPENDENCY_CONTEXT")
 return fixed,fixed.owned,dep,ctx
def hosted_environment(ctx,go_executable):
 return {"PATH":str(go_executable.parent)+":/usr/local/bin:/usr/bin:/bin","LANG":"C.UTF-8","LC_ALL":"C.UTF-8","TZ":"UTC","TMPDIR":str(RUNTIME/"test-tmp"),"GOTMPDIR":str(ctx["temporary"]),"GOMAXPROCS":"2","PYTHONDONTWRITEBYTECODE":"1","PYTHONNOUSERSITE":"1","GIT_NO_REPLACE_OBJECTS":"1","GIT_OPTIONAL_LOCKS":"0","GIT_TERMINAL_PROMPT":"0","GOFLAGS":"-p=2 -mod=readonly","GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOTELEMETRY":"off","GOPROXY":"off","GOSUMDB":"off","GOMODCACHE":str(ctx["moduleCache"]),"GOCACHE":str(ctx["buildCache"]),"GOPATH":str(ctx["gopath"])}
def tool_join(environment,dep):
 joined=[]
 for name,p in(("python",Path(sys.executable)),("git",Path(shutil.which("git",path=environment["PATH"])or"")),("go",Path(shutil.which("go",path=environment["PATH"])or""))):
  r=p.resolve(strict=True);s=r.stat();raw=regular(r)
  need(s.st_uid in(0,os.getuid())and stat.S_IMODE(s.st_mode)&0o111 and s.st_nlink>=1,"REAL_EXECUTION_TOOL:"+name)
  if name=="go":need(len(raw)==dep.GO_BYTES and sha(raw)==dep.GO_SHA,"ORIGINAL_PINNED_GO_BYTES")
  joined.append({"name":name,"path":str(p),"resolved":str(r),"bytes":len(raw),"sha256":sha(raw),"device":s.st_dev,"inode":s.st_ino,"mode":s.st_mode,"uid":s.st_uid,"gid":s.st_gid,"mtimeNS":str(s.st_mtime_ns)})
 return joined
def public_member(pin,expected_member):
 need(type(pin)is dict and pin.get("member")==expected_member and pin.get("archiveSHA256")==B["public3"]["archiveSHA256"]and type(pin.get("bytes"))is int and 0<=pin["bytes"]<=80*1024**2 and type(pin.get("sha256"))is str and re.fullmatch("[0-9a-f]{64}",pin["sha256"]),"EXACT_QUALIFIED_PUBLIC_MEMBER_PIN")
 path=PUBLIC_INPUT/expected_member
 need(path.resolve(strict=True)==path and PUBLIC_INPUT in path.parents,"CLOSED_PUBLIC_ARTIFACT_MEMBER_PATH")
 raw=regular(path)
 need(len(raw)==pin["bytes"]and sha(raw)==pin["sha256"],"QUALIFIED_PUBLIC_MEMBER_BYTES:"+expected_member)
 return raw
def product_custody():
 c=B["custody"]
 rr=regular(H/"product-custody-result.original.json");hr=regular(H/"product-custody-handoff.original.json")
 need(sha(rr)==c["resultSHA256"]and sha(hr)==c["handoffSHA256"],"ACTUAL_INDEPENDENT_PUBLIC3_CUSTODY_BYTES")
 result=json.loads(rr);handoff=json.loads(hr)
 need(result["schema"]==c["resultSchema"]and result["status"]==c["resultStatus"]and result["source"]==B["source"]and result["tree"]==B["tree"],"ACTUAL_PUBLIC3_CUSTODY_SUCCESS")
 need(handoff["schema"]==c["handoffSchema"]=="cherri-current-public-products-consumer-handoff/1"and handoff["status"]=="PASS_SOURCE_BOUND_ARCHIVED_PRODUCTS_AND_EMBEDDED_BUILDINFO"and handoff["executablesRestored"]is False and handoff["consumerRestorationStillRequired"]is True and handoff["source"]==B["source"]and handoff["tree"]==B["tree"]and handoff["runId"]==B["public3"]["runId"]and handoff["artifactId"]==B["public3"]["artifactId"]and handoff["archiveSHA256"]==B["public3"]["archiveSHA256"]and handoff["archiveBytes"]==B["public3"]["archiveBytes"],"ACTUAL_PUBLIC3_RUN_ARTIFACT_HANDOFF")
 before=json.loads(public_member(handoff["originals"][c["sourceBeforeKey"]],"source-before.original.json"))
 after=json.loads(public_member(handoff["originals"][c["sourceAfterKey"]],"source-after.original.json"))
 need(before==after and before["source"]==B["source"]and before["tree"]==B["tree"]and len(before["files"])==B["files"],"QUALIFIED_PUBLIC3_COMPLETE_PHYSICAL_SOURCE")
 need(set(handoff["products"])==set(B["products"])=={"cherri.test","cherri","cherri-migrate"},"EXACT_ORIGINAL_THREE_PRODUCTS")
 for name,pin in B["products"].items():
  old=handoff["products"][name]
  need(old["sha256"]==pin["sha256"]and old["bytes"]==pin["bytes"]and old["completeEmbeddedBodyEqualsOriginalHostedBuildInfo"]is True,"EXACT_INDEPENDENT_EMBEDDED_PRODUCT_JOIN:"+name)
  settings=old["buildSettings"]
  need(settings["vcs.revision"]==B["source"]and settings["vcs.modified"]=="false"and settings["GOOS"]=="linux"and settings["GOARCH"]=="arm64","EXACT_EMBEDDED_TARGET:"+name)
  need(old["original"]["sha256"]==pin["sha256"]and old["original"]["bytes"]==pin["bytes"],"HANDOFF_PRODUCT_MEMBER_IDENTITY")
 return result,handoff,before,{"resultSHA256":sha(rr),"handoffSHA256":sha(hr)}
def restore_products(handoff,budget):
 need(not RUNTIME.exists()and not RUNTIME.is_symlink()and RUNTIME.parent==TEMPORARY,"CREATE_ONLY_OWNED_RUNTIME")
 RUNTIME.mkdir(mode=0o700);(RUNTIME/"test-tmp").mkdir(mode=0o700);rows={}
 for name,pin in B["products"].items():
  budget.check();raw=public_member(handoff["products"][name]["original"],"products/"+name)
  need(len(raw)==pin["bytes"]and sha(raw)==pin["sha256"],"EXACT_PRODUCT_RESTORATION_INPUT")
  path=RUNTIME/name
  with path.open("xb")as stream:stream.write(raw);stream.flush();os.fsync(stream.fileno())
  path.chmod(0o755)
  need(regular(path)==raw and path.lstat().st_uid==os.getuid()and stat.S_IMODE(path.lstat().st_mode)==0o755,"FULL_PRODUCT_RESTORATION_READBACK")
  rows[name]={"path":str(path),"bytes":len(raw),"sha256":sha(raw),"mode":0o755}
 return rows
def products_join(handoff):
 joined={}
 for name,pin in B["products"].items():
  p=Path(pin["path"]);need(p.resolve(strict=True)==p and p.parent==RUNTIME,"EXACT_RUNTIME_PRODUCT")
  raw=regular(p);s=p.lstat()
  need(len(raw)==pin["bytes"]and sha(raw)==pin["sha256"]and stat.S_IMODE(s.st_mode)==0o755 and s.st_uid==os.getuid()and s.st_gid==os.getgid(),"PHYSICAL_PRODUCT_BYTES:"+name)
  old=handoff["products"][name]
  need(old["sha256"]==pin["sha256"]and old["bytes"]==pin["bytes"]and old["completeEmbeddedBodyEqualsOriginalHostedBuildInfo"]is True,"EXACT_EMBEDDED_PRODUCT_JOIN:"+name)
  need(old["buildSettings"]["vcs.revision"]==B["source"]and old["buildSettings"]["vcs.modified"]=="false"and old["buildSettings"]["GOOS"]=="linux"and old["buildSettings"]["GOARCH"]=="arm64","EXACT_EMBEDDED_TARGET:"+name)
  joined[name]={"path":str(p),"bytes":len(raw),"sha256":sha(raw),"device":s.st_dev,"inode":str(s.st_ino),"mode":s.st_mode,"uid":s.st_uid,"gid":s.st_gid,"mtimeNS":str(s.st_mtime_ns)}
 return joined
def hosted_snapshot(snapshot,selected=None):
 files=snapshot["trackedPhysicalInputs"]
 if selected is not None:
  need(set(selected)<=set(files),"COMPLETE_SELECTED_CONTROLLER_INPUTS")
  files={path:files[path]for path in selected}
 out={}
 for path,row in files.items():
  need(row["mode"]in("100644","100755")and not path.startswith("/")and all(part not in("",".","..",".git")for part in path.split("/")),"REGULAR_CLOSED_HOSTED_SOURCE")
  out[path]={"bytes":row["bytes"],"sha256":row["sha256"],"blob":row["blob"],"mode":int(row["mode"],8)&0o777}
 return {"source":snapshot["head"],"tree":snapshot["tree"],"files":out}
def controller_join(source,controller,ctx):
 need(controller["head"]==ctx["controllerSHA"]and controller["branch"]==""and controller["status"]=="","EXACT_CLEAN_HOSTED_CONTROLLER")
 sf,cf=source["trackedPhysicalInputs"],controller["trackedPhysicalInputs"]
 need(not set(sf)&set(ctx["controllerFiles"])and set(cf)==set(sf)|set(ctx["controllerFiles"])and all(cf[p]==row for p,row in sf.items()),"COMPLETE_SOURCE_PLUS_EXACT_CONTROLLER_ADDITIONS")
 return hosted_snapshot(controller,ctx["controllerFiles"])
def strict_root_inventory(result):
 expected=collections.Counter(B["rootTest"]["events"])
 starts=collections.Counter(row["name"]for row in result["starts"]);ends=collections.Counter(row["name"]for row in result["terminals"])
 exact=bool(len(expected)==1337 and starts==ends==expected)
 result["exact1337OriginalAndAddedIdentities"]=exact
 result["missingExpectedIdentities"]=sorted(set(expected)-set(ends));result["unexpectedIdentities"]=sorted(set(ends)-set(expected))
 result["all80ParentsAnd1337IdentitiesPassed"]=bool(result.pop("all64ParentsAndChildrenPassed")and exact)
 return result

def census():
 rows={}
 for p in Path("/proc").iterdir():
  if not p.name.isdecimal():continue
  try:
   text=(p/"stat").read_text();parts=text[text.rfind(")")+2:].split()
   rows[int(p.name)]={"pid":int(p.name),"state":parts[0],"ppid":int(parts[1]),"pgid":int(parts[2]),"sid":int(parts[3]),"startTicks":int(parts[19])}
  except(FileNotFoundError,ProcessLookupError):continue
 return rows
def retained_size():
 logical=allocated=0
 for parent,dirs,files in os.walk(O,followlinks=False):
  for name in files:
   p=Path(parent)/name;s=p.lstat()
   need(stat.S_ISREG(s.st_mode)or stat.S_ISLNK(s.st_mode),"ONLY_OWNED_OUTPUT_OR_RETAINED_FIXTURE_LINK")
   logical+=s.st_size;allocated+=s.st_blocks*512
 return {"logicalBytes":logical,"allocatedBytes":allocated}
def root_outcomes(raw):
 text=raw.decode("utf-8","strict");starts=[];ends=[]
 for lineno,line in enumerate(text.splitlines(),1):
  m=re.match(r"^=== RUN\s+(\S+)\s*$",line)
  if m:starts.append({"name":m[1],"line":lineno})
  m=re.match(r"^\s*--- (PASS|FAIL|SKIP): (\S+) \(([0-9.]+)s\)\s*$",line)
  if m:ends.append({"name":m[2],"outcome":m[1],"seconds":m[3],"line":lineno})
 sc=collections.Counter(x["name"]for x in starts);ec=collections.Counter(x["name"]for x in ends)
 parents=[x for x in ends if "/"not in x["name"]]
 unknown=[x for x in set(sc)|set(ec)if x.split("/",1)[0]not in ROOT_PARENTS]
 allpass=bool(collections.Counter(x["name"]for x in parents)==collections.Counter(ROOT_PARENTS)and not unknown and sc==ec and all(n==1 for n in sc.values())and all(x["outcome"]=="PASS"for x in ends)and re.search(r"(?m)^PASS\s*$",text)and "panic:"not in text)
 return {"expectedParents":ROOT_PARENTS,"parentCount":len(parents),"startedCaseCount":len(starts),"terminalCaseCount":len(ends),"starts":starts,"terminals":ends,"unknown":unknown,"missingTerminal":sorted(set(sc)-set(ec)),"orphanTerminal":sorted(set(ec)-set(sc)),"duplicateStarts":{k:v for k,v in sc.items()if v!=1},"duplicateTerminals":{k:v for k,v in ec.items()if v!=1},"failedOrSkipped":[x for x in ends if x["outcome"]!="PASS"],"all64ParentsAndChildrenPassed":allpass}
def main():
 need(B["schema"]=="cherri-hosted-public-regression80-binding/1"and B["status"]=="BOUND","ACTUAL_REVIEWED_EXECUTION_BINDING_REQUIRED")
 need(os.getuid()!=0 and sys.executable=="/usr/bin/python3"and platform.system()=="Linux"and os.uname().machine in("aarch64","arm64")and os.environ.get("RUNNER_ARCH")=="ARM64","OBSERVED_UNPRIVILEGED_HOSTED_ARM64")
 for path in(W,C,TEMPORARY,WORKSPACE,PUBLIC_INPUT):
  need(path.is_absolute()and path.resolve(strict=True)==path and path.is_dir()and not path.is_symlink(),"CANONICAL_HOSTED_PATH")
 need(H==C/PREFIX and O.parent==TEMPORARY and not O.exists()and not O.is_symlink(),"CREATE_ONLY_HOSTED_OUTPUT")
 need(len(ROOT_PARENTS)==len(set(ROOT_PARENTS))==80 and len(B["rootTest"]["events"])==len(set(B["rootTest"]["events"]))==1337,"EXACT80_1337_INVENTORY")
 need(ROOT_ARGV[1:]==["-test.v","-test.count=1","-test.parallel=2","-test.timeout=10m","-test.run","^("+"|".join(ROOT_PARENTS)+")$"],"ORIGINAL_ROOT_COMMAND_WITH_NEW_SELECTION_ONLY")
 need(set(B["rootTest"]["original64Parents"])<=set(ROOT_PARENTS)and len(B["rootTest"]["original64Parents"])==64 and len(B["rootTest"]["original64Events"])==1065 and set(B["rootTest"]["original64Events"])<=set(B["rootTest"]["events"]),"ALL_GENUINE_BASELINE_IDENTITIES_RETAINED")
 need(all(type(p["bytes"])is int and p["bytes"]>0 and type(p["sha256"])is str and re.fullmatch("[0-9a-f]{64}",p["sha256"])for p in B["products"].values()),"ACTUAL_THREE_PRODUCT_PINS_REQUIRED")
 need(all(type(v)is str and v for v in B["custody"].values()),"ACTUAL_INDEPENDENT_CUSTODY_BINDINGS_REQUIRED")
 expected_docs={x["sourceSHA256WithLF"]:x for x in B["docs28"]["examples"]}
 need(len(expected_docs)==28,"EXACT28_UNIQUE_SNIPPETS")
 observed=capacity()
 need(observed["root"]>=8*1024**3 and observed["memoryAvailable"]>=4*1024**3 and observed["shm"]>=384*1024**2 and len(os.sched_getaffinity(0))>=2,"HOSTED_PREREQUISITE_AND_REGRESSION_ADMISSION")
 fixed,owned,dep,ctx=load_original_helpers()
 go_executable=Path(shutil.which("go")or"").resolve(strict=True)
 execution_env=hosted_environment(ctx,go_executable);tools_before=tool_join(execution_env,dep)
 custody_result,custody_handoff,expected_source,custody_pins=product_custody()
 dr=regular(DOC_RUNNER);need(hashlib.sha1(b"blob "+str(len(dr)).encode()+b"\0"+dr).hexdigest()==B["docs28"]["originalRunner"]["gitBlob"],"EXACT_ORIGINAL_DOCS_RUNNER")
 guide=regular(GUIDE);need(sha(guide)==B["docs28"]["guideSHA256"],"EXACT_PROPOSED_GUIDE")
 products_before=None;controller_before=controller_after=None;handoff=None;cache_closure=None;restoration=None
 failures=[];before=after=None;root_row=None;root_result=None;docs_records=[];docs_pass=False;processes=[];known={};groups=set();observations=0;closure=None
 class PrebuiltFocusedOwner(fixed.SourceOwner):
  def __init__(self,budget):
   self.config={"worktree":str(W)};self.out=O;self.worktree=W;self.budget=budget;self.commands=O/"commands";self.commands.mkdir(mode=0o700);self.sequence=0;self.minimum=capacity();self.active_root=None;self.root_started=False;self.transport_failed=False
   self.env=dict(execution_env)
  def monitor(self):
   nonlocal observations
   current=capacity()
   for key in self.minimum:self.minimum[key]=min(self.minimum[key],current[key])
   # Sum the two old disk reserves on the dedicated hosted filesystem.
   need(current["root"]>=max(2*1024**3,ROOT_FLOOR+RUNTIME_FLOOR)and current["memoryAvailable"]>=MEMORY_FLOOR and current["shm"]>=SHM_FLOOR and current["runtime"]>=RUNTIME_FLOOR,"HOSTED_PHASE_LIVE_CAPACITY_WITH_ORIGINAL_RESERVES")
   need(retained_size()["allocatedBytes"]<=GROWTH_ALLOWANCE,"BOUNDED_OWNED_PREBUILT_OUTPUT")
   directories=[ctx[k]for k in("moduleCache","buildCache","temporary","gopath")]
   if RUNTIME.exists():directories.extend([RUNTIME,RUNTIME/"test-tmp"])
   if self.root_started:need(RUNTIME.is_dir()and (RUNTIME/"test-tmp").is_dir(),"OWNED_RUNTIME_PRESENT_DURING_TEST")
   for directory in directories:
    info=directory.lstat()
    need(directory.resolve(strict=True)==directory and stat.S_ISDIR(info.st_mode)and info.st_uid==os.getuid(),"EXACT_OWNED_CACHE_OR_RUNTIME_DIRECTORY")
   if self.active_root is None:return
   table=census();frontier={self.active_root};changed=True
   for(pid,tick),row in known.items():
    if pid in table and table[pid]["startTicks"]==tick:frontier.add(pid)
   while changed:
    changed=False
    for pid,row in table.items():
     if pid not in frontier and row["ppid"]in frontier:frontier.add(pid);changed=True
   for pid in frontier:
    if pid in table:
     row=table[pid];known[(pid,row["startTicks"])]=dict(row)
     if row["pgid"]==row["sid"]and row["pgid"]>1:groups.add(row["pgid"])
   observations+=1
  def command(self,label,argv,seconds=25,finalizing=False,require_zero=True,cwd=None):
   argv=list(map(str,argv));cwd=self.worktree if cwd is None else Path(cwd)
   need(finalizing or not self.transport_failed,"NO_NEW_WORK_AFTER_TRANSPORT_OR_CLOSURE_FAILURE")
   allowed_git=[["git","--no-replace-objects","-C",str(directory),*args]for directory in(W,C)for args in[["replace","-l"],["rev-parse","HEAD"],["rev-parse","HEAD^{tree}"],["branch","--show-current"],["status","--porcelain=v1","--untracked-files=all"],["ls-tree","-rz","--full-tree","HEAD"]]]
   if argv in allowed_git:need(label=="git"and seconds==25 and cwd in(W,C)and argv[3]==str(cwd),"ORIGINAL_SOURCE_AND_CONTROLLER_FENCE_COMMAND")
   elif argv==ROOT_ARGV:
    need(label=="root80"and seconds==ROOT_SECONDS and not self.root_started and cwd==W and not finalizing,"ONE_EXACT_ROOT80_COMMAND");self.root_started=True
   else:
    need(label.startswith("docs-")and seconds==DOC_SECONDS and not finalizing and not require_zero,"ORIGINAL_DOCS_RETURN_CODE_AND_BOUND")
    need(cwd.parent==O/"tmp"and cwd.name.startswith("cherri_doc_snip_")and cwd.resolve()==cwd,"OWNED_DOCS_TEMP_DIRECTORY")
    snippet=cwd/"snippet.cherri"
    checkargv=[B["products"]["cherri"]["path"],"check",str(snippet),"--json","--no-ansi"];compileargv=[B["products"]["cherri"]["path"],str(snippet),"--skip-sign","--no-ansi"]
    need(argv in(checkargv,compileargv),"TWO_ORIGINAL_DOCS_COMMAND_SHAPES")
   if not finalizing:need(self.budget.deadline-time.monotonic()>=seconds+CLEANUP+FINAL_RESERVE,"FULL_ORIGINAL_COMMAND_AND_CLOSURE_BUDGET")
   self.sequence+=1;name=f"{self.sequence:03d}-{label}"
   def journal(event,row):
    if event=="started":self.active_root=row["pid"];groups.add(row["pgid"])
   row=owned.run_owned(argv,cwd=cwd,env=self.env,output=self.commands,name=name,budget=self.budget,seconds=seconds,monitor=self.monitor,journal=journal,post_reserve=2 if finalizing else None)
   lifecycle_ok=bool(row["cleanup"]["parentReaped"]and row["cleanup"]["noLiveGroupMembers"]and row["cleanup"].get("after",{}).get("state")=="ABSENT"and not row["timedOut"]and not row["cancelled"]and not row["wholeDeadlineExceeded"]and row["status"]in("PASS","EXIT_NONZERO"))
   if not lifecycle_ok:self.transport_failed=True
   try:self.monitor()
   finally:self.active_root=None
   need(lifecycle_ok,"ACTUAL_COMMAND_OR_OWNED_CLOSURE_FAILED")
   if require_zero:owned.require_success(row)
   return row,self.commands/(name+".stdout.original"),self.commands/(name+".stderr.original")
  def snapshot_at(self,directory,finalizing=False):
   previous=self.worktree;self.worktree=directory
   try:return fixed.SourceOwner.snapshot(self,finalizing=finalizing)
   finally:self.worktree=previous
 with owned.WholeBudget(WHOLE,cleanup_seconds=CLEANUP,final_reserve=FINAL_RESERVE)as budget:
  O.mkdir(mode=0o700);(O/"tmp").mkdir(mode=0o700)
  for d in("inputs","docs-artifacts"):(O/d).mkdir(mode=0o700)
  owner=PrebuiltFocusedOwner(budget)
  owned.original(O/"owner.original.py",regular(__file__));owned.original(O/"binding.original.json",B)
  owned.original(O/"inputs/smoke_test_snippets.original.py",dr);owned.original(O/"inputs/guide.original.md",guide)
  owned.original(O/"tools-before.original.json",tools_before)
  owned.original(O/"execution-environment.original.json",execution_env)
  owned.original(O/"host.original.json",{"uid":os.getuid(),"gid":os.getgid(),"system":platform.system(),"machine":platform.machine(),"runnerArch":os.environ["RUNNER_ARCH"],"controller":ctx["controllerSHA"],"runId":ctx["runId"],"attempt":1,"source":B["source"],"tree":B["tree"],"public3":B["public3"]})
  owned.original(O/"inputs/product-custody-result.original.json",regular(H/"product-custody-result.original.json"))
  owned.original(O/"inputs/product-custody-handoff.original.json",regular(H/"product-custody-handoff.original.json"))
  for name in PINS:owned.original(O/"inputs"/name,regular(H/name))
  owned.original(O/"inputs/module_prerequisite.original.py",regular(MODULE_PATH))
  owned.original(O/"inputs/dependency-binding.original.json",regular(H/"dependency-binding.original.json"))
  owned.original(O/"capacity-admission.original.json",{"observed":observed,"admission":{"disk":8*1024**3,"memory":4*1024**3,"shm":384*1024**2,"workers":2},"live":{"disk":max(2*1024**3,ROOT_FLOOR+RUNTIME_FLOOR),"memory":MEMORY_FLOOR,"shm":SHM_FLOOR},"originalDiskReservesSummed":ROOT_FLOOR+RUNTIME_FLOOR,"originalArtifactAllowance":GROWTH_ALLOWANCE,"runtimeFloor":RUNTIME_FLOOR,"newTransport":True,"scope":"Exact prebuilt root80 and five original nested Go builds plus original docs28. Cache writes remain isolated under original hosted live floors."})
  admin_before={str(directory)+"/"+n:sha(regular(directory/".git"/n))for directory in(W,C)for n in("config","index")}
  try:
   before=owner.snapshot();owned.original(O/"source-before.original.json",before)
   need(hosted_snapshot(before)==expected_source and before["head"]==B["source"]and before["tree"]==B["tree"]and before["branch"]==""and before["status"]==""and len(before["trackedPhysicalInputs"])==B["files"],"COMPLETE_SELECTED_SOURCE_PHYSICAL_FENCE")
   controller_before=owner.snapshot_at(C);owned.original(O/"controller-before.original.json",controller_before)
   selected_controller=controller_join(before,controller_before,ctx)
   for path in ctx["controllerFiles"]:
    target=O/"controller-originals"/path;target.parent.mkdir(parents=True,exist_ok=True);owned.original(target,regular(C/path))
   handoff=dep.verify_handoff(hosted_snapshot(before),selected_controller,budget,owner.monitor)
   need(handoff["goExecutable"]==str(go_executable)and all(execution_env[k]==v for k,v in handoff["environment"].items()),"EXACT_QUALIFIED_CACHE_ENVIRONMENT")
   owned.original(O/"prerequisite-handoff.original.json",handoff)
   restoration=restore_products(custody_handoff,budget);owned.original(O/"product-restoration.original.json",restoration)
   products_before=products_join(custody_handoff);owned.original(O/"products-before.original.json",products_before)
   for item in B["rootTest"]["parents"]:
    actual=before["trackedPhysicalInputs"][item["path"]]
    need(actual["sha256"]==item["sha256"]and actual["bytes"]==item["bytes"]and actual["blob"]==item["gitBlob"],"ORIGINAL_SELECTED_TEST_SOURCE:"+item["path"])
    declared=re.findall(r"(?m)^func (Test[A-Za-z0-9_]+)[(]",regular(W/item["path"]).decode())
    need(set(item["parents"])<=set(declared),"EXACT_SELECTED_PARENT_DECLARATIONS:"+item["path"])
   for item in B["unchangedHelpers"]:
    actual=before["trackedPhysicalInputs"][item["path"]]
    need(actual["sha256"]==item["sha256"]and actual["bytes"]==item["bytes"],"UNCHANGED_NESTED_ORIGINAL_HELPER:"+item["path"])
   owned.original(O/"intent.original.json",{"rootArgv":ROOT_ARGV,"rootParents":ROOT_PARENTS,"rootEvents":B["rootTest"]["events"],"rootCommandSeconds":ROOT_SECONDS,"rootInternalTimeout":"10m","docsCommandSeconds":180,"wholeSeconds":WHOLE,"finalReserve":FINAL_RESERVE,"cleanupSeconds":CLEANUP,"nestedOriginalGoBuildsOnCompletePass":5,"nestedOriginalGoBuildSeconds":90,"nestedOriginalCLISeconds":20,"directGoCommands":0,"sourceWrites":0,"originalDocsOraclesUnchanged":True,"fullCIOrNativeAcceptance":False})
   try:
    root_row,out,err=owner.command("root80",ROOT_ARGV,seconds=ROOT_SECONDS,require_zero=False)
    root_result=strict_root_inventory(root_outcomes(owner.read(out)));owned.original(O/"root80-outcomes.derived.json",root_result)
    need(root_row["status"]=="PASS"and root_row["exitCode"]==0 and root_result["all80ParentsAnd1337IdentitiesPassed"],"ACTUAL_ROOT80_SEMANTIC_FAILURE")
   except BaseException as e:failures.append({"stage":"root80","type":type(e).__name__,"message":str(e)})
   try:
    owner.monitor()
    spec=importlib.util.spec_from_file_location("cherri_original_docs28_smoke",DOC_RUNNER);docs=importlib.util.module_from_spec(spec);sys.modules[spec.name]=docs;spec.loader.exec_module(docs)
    need(len(list(docs.FENCES.finditer(guide.decode())))==28,"ORIGINAL_EXTRACTOR_28_BLOCKS")
    docs.PINNED_CHERRI_COMMIT=B["source"]
    old_tempdir=tempfile.tempdir;tempfile.tempdir=str(O/"tmp");docs_calls={}
    def command_bridge(args,*,cwd=None,check=True):
     need(check is False and isinstance(args,list),"ORIGINAL_DOCS_CHECK_FALSE")
     work=Path(cwd);need(work.parent==O/"tmp"and work.name.startswith("cherri_doc_snip_")and work.resolve()==work,"EXACT_OWNED_DOCS_WORK")
     need(work.lstat().st_uid==os.getuid()and work.lstat().st_gid==os.getgid(),"OWNED_DOCS_TEMP_DIRECTORY")
     snippet=work/"snippet.cherri";raw=regular(snippet);digest=sha(raw)
     need(digest in expected_docs,"EXACT_PREPARED_DOCS_SNIPPET")
     expected=expected_docs[digest];block=expected["block"];calls=docs_calls.setdefault(block,[])
     mode="check"if len(args)==5 and args[1]=="check"else"compile"
     need((mode=="check"and not calls)or(mode=="compile"and calls==["check"]),"NO_DUPLICATE_OR_REORDERED_DOCS_COMMAND")
     calls.append(mode)
     artifact=O/"docs-artifacts"/f"block-{block:02d}"
     if not artifact.exists():artifact.mkdir(mode=0o700);owned.original(artifact/"snippet.original.cherri",raw)
     else:need(regular(artifact/"snippet.original.cherri")==raw,"UNCHANGED_DOCS_SOURCE_BETWEEN_CHECK_COMPILE")
     row,stdout,stderr=owner.command(f"docs-{block:02d}-{mode}",args,seconds=DOC_SECONDS,require_zero=False,cwd=work)
     owned.original(artifact/(mode+".process.original.json"),row)
     owned.original(artifact/(mode+".stdout.original"),owner.read(stdout));owned.original(artifact/(mode+".stderr.original"),owner.read(stderr))
     plist=work/"snippet_unsigned.shortcut"
     if plist.exists():owned.original(artifact/(mode+".unsigned.original.shortcut"),regular(plist))
     return subprocess.CompletedProcess(args,row["exitCode"],owner.read(stdout).decode("utf-8","replace"),owner.read(stderr).decode("utf-8","replace"))
    docs.command=command_bridge
    try:
     log=io.StringIO()
     with contextlib.redirect_stdout(log),contextlib.redirect_stderr(log):docs_pass=docs.test_file(B["products"]["cherri"]["path"],str(GUIDE),docs_records)
    finally:
     tempfile.tempdir=old_tempdir
     owned.original(O/"docs28-runner.stdout.original",log.getvalue())
     owned.original(O/"docs28-records.original.json",docs_records);owned.original(O/"docs28-commands.original.json",docs_calls)
    need(len(docs_records)==28 and all(x["executed"]for x in docs_records)and sum(x["classification"]=="runnable"for x in docs_records)==26 and sum(x["classification"]=="diagnostic"for x in docs_records)==2,"ORIGINAL_ALL28_CLASSIFICATIONS")
    for record,expected in zip(docs_records,B["docs28"]["examples"]):need(record["block"]==expected["block"]and record["sourceSha256"]==expected["sourceSHA256WithLF"],"ORIGINAL_DOCS_RECORD_SOURCE")
    need(docs_pass and all(x["passed"]for x in docs_records)and all(docs_calls.get(i)==["check","compile"]for i in range(1,29)),"ACTUAL_DOCS28_SEMANTIC_FAILURE")
   except BaseException as e:failures.append({"stage":"docs28","type":type(e).__name__,"message":str(e)})
  except BaseException as e:failures.append({"stage":"admission-or-source","type":type(e).__name__,"message":str(e)})
  finally:
   with budget.finalizing():
    try:
     table=census();retained=[{"recorded":row,"current":table[row["pid"]]}for row in known.values()if row["pid"]in table and table[row["pid"]]["startTicks"]==row["startTicks"]]
     final_groups={str(g):owned.group_observation(g)for g in sorted(groups)}
     closure={"observations":observations,"observedDescendants":list(known.values()),"observedGroups":final_groups,"remainingObservedIdentities":retained,"allObservedGroupsAbsent":all(x["state"]=="ABSENT"for x in final_groups.values()),"additionalSignals":[],"scope":"Ancestry-observed descendants only; no universal host-absence claim."}
     owned.original(O/"descendant-closure.original.json",closure);need(not retained and closure["allObservedGroupsAbsent"],"OBSERVED_DESCENDANT_CLOSURE")
    except BaseException as e:failures.append({"stage":"descendant-closure","type":type(e).__name__,"message":str(e)})
    try:
     after=owner.snapshot(finalizing=True);owned.original(O/"source-after.original.json",after);need(before is not None and after==before,"FULL_PHYSICAL_SOURCE_CLOSURE")
     controller_after=owner.snapshot_at(C,finalizing=True);owned.original(O/"controller-after.original.json",controller_after)
     need(controller_before is not None and controller_after==controller_before,"FULL_PHYSICAL_CONTROLLER_CLOSURE")
     controller_join(after,controller_after,ctx)
     admin_after={str(directory)+"/"+n:sha(regular(directory/".git"/n))for directory in(W,C)for n in("config","index")}
     owned.original(O/"git-admin-closure.original.json",{"before":admin_before,"after":admin_after});need(admin_after==admin_before,"BOTH_INDEX_CONFIG_CLOSURE")
    except BaseException as e:failures.append({"stage":"source-closure","type":type(e).__name__,"message":str(e)})
    try:
     pa=products_join(custody_handoff);ta=tool_join(execution_env,dep);owned.original(O/"products-after.original.json",pa);owned.original(O/"tools-after.original.json",ta)
     need(pa==products_before and ta==tools_before,"PRODUCT_AND_TOOL_CLOSURE")
     need(regular(DOC_RUNNER)==dr and regular(GUIDE)==guide,"DOCS_ORIGINALS_UNCHANGED")
     for name,pin in PINS.items():need(sha(regular(H/name))==pin,"PRIMITIVE_CLOSURE")
     need(sha(regular(MODULE_PATH))==MODULE_SHA,"SHARED_MODULE_CLOSURE")
     _,closed_handoff,closed_source,closed_pins=product_custody()
     need(closed_handoff==custody_handoff and closed_source==expected_source and closed_pins==custody_pins,"FULL_PRODUCT_CUSTODY_CLOSURE")
    except BaseException as e:failures.append({"stage":"products-tools-docs-closure","type":type(e).__name__,"message":str(e)})
    try:
     need(handoff is not None,"DEPENDENCY_HANDOFF_WAS_ADMITTED")
     cache_closure=dep.verify_cache_unchanged(handoff,budget,owner.monitor)
     owned.original(O/"module-cache-closure.original.json",cache_closure)
    except BaseException as e:failures.append({"stage":"module-cache-closure","type":type(e).__name__,"message":str(e)})
    try:
     for p in sorted(owner.commands.glob("*.process.original.json")):
      row=json.loads(regular(p));processes.append(row)
      for stream in("stdout","stderr"):
       raw=regular(owner.commands/(row["name"]+"."+stream+".original"))
       need(row[stream]["complete"]and row[stream]["bytes"]==len(raw)and row[stream]["sha256"]==sha(raw),"ORIGINAL_STREAM_CLOSURE")
      need(row["cleanup"]["parentReaped"]and row["cleanup"].get("after",{}).get("state")=="ABSENT"and not row["timedOut"]and not row["cancelled"]and not row["wholeDeadlineExceeded"],"OWNED_PROCESS_CLOSURE")
     need(len(processes)==owner.sequence,"ALL_PROCESS_RECEIPTS")
    except BaseException as e:failures.append({"stage":"process-stream-closure","type":type(e).__name__,"message":str(e)})
    sizes=retained_size()
    if sizes["allocatedBytes"]>GROWTH_ALLOWANCE:failures.append({"stage":"output-budget","type":"ALLOCATED_ALLOWANCE_EXCEEDED"})
    if budget.cancel_signal is not None or budget.alarm_fired or time.monotonic()>=budget.deadline:failures.append({"stage":"owner","type":"WHOLE_BUDGET_OR_CANCEL"})
    if not failures and len(processes)!=81:failures.append({"stage":"process-count","type":"EXACT24_FENCE_1_ROOT_56_DOCS_GROUPS"})
    success=bool(not failures and root_result and root_result["all80ParentsAnd1337IdentitiesPassed"]and docs_pass and len(docs_records)==28 and before==after and controller_before==controller_after and cache_closure)
    result={"schema":"cherri-hosted-public-regression80-docs28/1","status":"PASS"if success else"FAIL","source":B["source"],"tree":B["tree"],"controller":ctx["controllerSHA"],"runId":ctx["runId"],"attempt":1,
     "root80Passed":bool(root_result and root_result["all80ParentsAnd1337IdentitiesPassed"]),"rootStartedCases":root_result["startedCaseCount"]if root_result else 0,"rootTerminalCases":root_result["terminalCaseCount"]if root_result else 0,
     "docs28Passed":bool(docs_pass and len(docs_records)==28 and all(x["passed"]for x in docs_records)),"docsExecuted":len(docs_records),"rootProcess":root_row,
     "fullTrackedSourceEqual":bool(before is not None and after==before),"fullControllerEqual":bool(controller_before is not None and controller_after==controller_before),
     "processCount":len(processes),"allOriginalProcessStreamsClosed":len(processes)==owner.sequence and all(x["cleanup"]["parentReaped"]and x["cleanup"].get("after",{}).get("state")=="ABSENT"for x in processes),
     "failures":failures,"minimumCapacity":owner.minimum,"retainedSize":sizes,"elapsedSeconds":time.monotonic()-budget.started,"finishedUTC":owned.utc(),"productCustody":custody_pins,"productRestoration":restoration,"dependencyHandoff":handoff,"moduleCacheClosure":cache_closure,
     "sourceWrites":0,"refWrites":0,"directGoCommands":0,"nestedGoBuildScope":{"requiredCallSites":5,"originalChildSeconds":90,"performedCountNotInferredFromProcessSampling":True,"countRequiresCompleteSelectedTestSuccess":bool(root_result and root_result["all80ParentsAnd1337IdentitiesPassed"])},
     "newTransport":True,"originalWholeSeconds":WHOLE,"rootOuterSeconds":ROOT_SECONDS,"rootInternalTimeout":"10m","docsChildSeconds":DOC_SECONDS,"cleanupSeconds":CLEANUP,"finalReserveSeconds":FINAL_RESERVE,"native":0,"liveAIRequests":0,"missingBackendPackage":B["missingPackageProducts"],"fullCI":False,"generatedDocsOrPublishedSiteAccepted":False,"final179Accepted":False}
    with budget.defer():pin=owned.original(O/"result.original.json",result)
 print(json.dumps({"path":str(O/"result.original.json"),"sha256":pin["sha256"],"status":result["status"],"root80Passed":result["root80Passed"],"rootCases":result["rootTerminalCases"],"docs28Passed":result["docs28Passed"],"sourceEqual":result["fullTrackedSourceEqual"],"controllerEqual":result["fullControllerEqual"],"processCount":len(processes),"elapsedSeconds":result["elapsedSeconds"],"failures":failures}),flush=True)
 return 0 if success else 1
if __name__=="__main__":raise SystemExit(main())
