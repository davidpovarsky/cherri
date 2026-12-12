#!/usr/bin/env python3
"""Exact integrated Cherri recovery app preparation/BFT in private source and mutable caches."""
from pathlib import Path
import os,sys,json,hashlib,datetime,time,shutil,stat,re,plistlib,traceback,fcntl,importlib.util
os.umask(0o077)
CONTROL=Path(__file__).resolve().parent
CFG=json.loads((CONTROL/'owned-ipad-create-ready-555c9cb6-config.json').read_text())
BASE=Path(CFG['base']);SRC=Path(CFG['sourcePath'])
PHASE=sys.argv[1] if len(sys.argv)==2 else ''
assert PHASE == 'create'
assert PHASE!='test' or not CFG.get('noNativeLaunch'),'This Mac1 candidate lane is authorized for build preparation; root owns native execution'
assert not CFG['preparedOnly'] and not CFG['CIHold'],'Source-only proposal has no launch admission'
assert CFG['executionAuthorized'] and CFG['sourceAcceptance'] and not CFG['simulator'],'One reviewed fresh owned device only'
EV=Path(CFG['evidenceRoot'])/CFG['phaseEvidence'][PHASE]
EV.mkdir(mode=0o700,parents=True,exist_ok=False)
spec=importlib.util.spec_from_file_location('owned_source_process_mac',CONTROL/'owned_source_process_mac_v2.py')
owner=importlib.util.module_from_spec(spec);spec.loader.exec_module(owner)
ENV=os.environ.copy()
ENV.update({'PATH':'/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin',
 'DEVELOPER_DIR':'/Applications/Xcode.app/Contents/Developer',
 'CHERRI_NATIVE_PRESENTATION_PYTHON':'/opt/homebrew/opt/python@3.12/libexec/bin/python3'})
PY=ENV['CHERRI_NATIVE_PRESENTATION_PYTHON'];GIB=1024**3
TARGET=CFG['source'];COMPILER=CFG['compilerSource'];PLAN=CFG['effectivePlan']
DEVICE=CFG['simulator'];METHODS=CFG['selectedTests']
RECORD={'schema':'cherri-recovery-integrated-native-route/1','phase':PHASE,'status':'PREPARING',
 'source':TARGET,'compilerSource':COMPILER,'coreReceiptSHA256':CFG['coreReceiptSHA256'],
 'owner':CFG['owner'],'run':CFG['run'],'conversation':CFG['conversation'],
 'startedAt':owner.utc(),'controllerPID':os.getpid(),'stages':[],
 'automaticCleanup':False,'noCoreProducer':True,'noSigning':True,
 'configurationSHA256':hashlib.sha256((CONTROL/'owned-ipad-create-ready-555c9cb6-config.json').read_bytes()).hexdigest(),
 'selectedTests':METHODS,'plan':PLAN}
LOCK=None;BUDGET=None;LEASE=None;PEER_GROWTH=0;BASELINE=0;PROBE=0;ACTIVE_PID=None;LAST_MONITOR=0
LEASE_PATH=Path('/Users/m1/.local/state/mac-storage/leases')/('cherri-tamar-555c9cb6-'+CFG['phaseEvidence'][PHASE]+'-'+str(os.getpid())+'.json')
def require(value,message):
 if not value:raise AssertionError(message)
def digest(path):
 h=hashlib.sha256()
 with Path(path).open('rb') as f:
  for data in iter(lambda:f.read(1024*1024),b''):h.update(data)
 return h.hexdigest()
def save(name,value):
 return owner.original(EV/name,value)
def allocated(paths):
 total=0;seen=set()
 transient=Path('/Users/m1/Library/Developer/CoreSimulator/Devices')/CFG['simulator']/'data/tmp'
 for top in paths:
  top=Path(top)
  if not top.exists():continue
  stack=[top]
  while stack:
   p=stack.pop()
   try:s=p.lstat()
   except FileNotFoundError as error:
    # Only a vanished descendant in this owned simulator's temporary tree
    # has no remaining path allocation. Protected inputs and all other I/O
    # failures still abort; the global free-disk guard remains independent.
    if error.errno!=2 or p==top or not p.is_relative_to(transient):raise
    continue
   key=(s.st_dev,s.st_ino)
   if key in seen:continue
   seen.add(key);total+=s.st_blocks*512
   if stat.S_ISDIR(s.st_mode):
    try:
     with os.scandir(p) as rows:stack.extend(Path(x.path) for x in rows)
    except FileNotFoundError as error:
     if error.errno!=2 or p==top or not p.is_relative_to(transient):raise
 return total
def own_paths():
 return [BASE,CONTROL,Path(CFG['evidenceRoot']),SRC,Path(PLAN['derived']),Path(PLAN['sources'])]+([Path('/Users/m1/Library/Developer/CoreSimulator/Devices')/DEVICE] if DEVICE else [])
def write_lease():
 if LEASE is not None:LEASE_PATH.write_text(json.dumps(LEASE,indent=2)+'\n')
def alive(pid):
 if not isinstance(pid,int) or pid<=0:return False
 try:os.kill(pid,0);return True
 except ProcessLookupError:return False
 except PermissionError:return True
def leases():
 rows=[]
 for p in LEASE_PATH.parent.glob('*.json'):
  if p==LEASE_PATH:continue
  try:j=json.loads(p.read_text())
  except (OSError,ValueError):continue
  # An exited PID alone does not release the peer's declared reservation.
  if j.get('state') in ('running','preparing','reserved','active'):
   rows.append({'path':str(p),**{k:j.get(k) for k in
    ('project','profile','workspace','pid','child_pid','estimate_incremental_bytes','estimate_ram_bytes')}})
 return rows
def journal(event,row):
 global ACTIVE_PID
 if event=='started':
  ACTIVE_PID=row['pid']
  if LEASE is not None:LEASE['child_pid']=row['pid'];write_lease()
  if not row['name'].startswith('resource-'):print(json.dumps({'phase':PHASE,'command':row['name'],'pid':row['pid'],'startedAt':row['startedAt']}),flush=True)
def run(name,args,seconds=30,cwd=None,check=True,monitored=False):
 global ACTIVE_PID
 previous_active=ACTIVE_PID
 row=owner.run_owned(args,cwd=str(cwd or BASE),env=ENV,output=EV,name=name,budget=BUDGET,
  seconds=seconds,monitor=monitor if monitored else None,journal=journal)
 RECORD['stages'].append(row)
 ACTIVE_PID=previous_active
 if LEASE is not None:
  if previous_active is None:LEASE.pop('child_pid',None)
  else:LEASE['child_pid']=previous_active
  write_lease()
 if check:owner.require_success(row)
 return row,(EV/(name+'.stdout.original')).read_bytes()
def text(name,args,seconds=30,cwd=None):
 return run(name,args,seconds,cwd)[1].decode()
def git(name,*args):
 return text(name,['/usr/bin/git','-C',str(SRC),*args],90)
def selected(tree):
 lines=[]
 for line in tree.splitlines():
  name=line.split('\t',1)[1]
  if (name.endswith('.go') and not name.endswith('_test.go')) or name in ('go.mod','go.sum','stdfunc.cherri') or (name.startswith('actions/') and name.endswith('.cherri')):lines.append(line)
 return ('\n'.join(lines)+'\n').encode()
def source_check(suffix):
 require(git('head-'+suffix,'rev-parse','HEAD').strip()==TARGET,'SOURCE_HEAD')
 require(git('status-'+suffix,'status','--porcelain=v1','--untracked-files=no')=='','TRACKED_SOURCE_DIRTY')
 require((SRC/'.git').is_dir() and not (SRC/'.git/objects/info/alternates').exists(),'ORDINARY_NO_ALTERNATES_SOURCE')
 tree=git('tree-'+suffix,'ls-tree','-r','HEAD')
 require(hashlib.sha256(tree.encode()).hexdigest()==CFG['sourceTreeSHA256'],'EXACT_INTEGRATED_FULL_SOURCE_TREE')
 data=selected(tree)
 require(data==(CONTROL/'compiler-inputs.git-tree.original.txt').read_bytes(),'ALL_607_QUALIFIED_CORE_INPUTS')
 require(len(data.splitlines())==CFG['compilerInputCount'] and hashlib.sha256(data).hexdigest()==CFG['compilerInputManifestSHA256'],'EXACT_COMPILER_INPUT_PIN')
 require(digest(CONTROL/'compiler-production-inputs.json')==CFG['compilerFileManifestSHA256'],'QUALIFIED_607_FILE_MANIFEST')
 pins=json.loads((CONTROL/'compiler-production-inputs.json').read_text())
 require(len(pins)==607 and set(pins)=={line.split('\t',1)[1] for line in data.decode().splitlines()},'EXACT_607_COMPILER_FILE_SET')
 require(all(digest(SRC/name)==sha for name,sha in pins.items()),'ALL_COMPILER_FILES_EQUAL_CORE08_PRODUCER')
 for name,pin in CFG['sourceFiles'].items():require(digest(SRC/name)==pin,'SOURCE_FILE:'+name)
 require(digest(SRC/'skills/cherri-shortcuts/compatibility-manifest.json')==CFG['compatibilityManifestSHA256'],'MANIFEST_PIN')
 return data
def core_docs_check():
 require(digest(CONTROL/'core-receipt.original.json')==CFG['coreReceiptSHA256'],'ORIGINAL_CORE_RECEIPT')
 core=json.loads((CONTROL/'core-receipt.original.json').read_text())
 require(core['status']=='PASS' and core['source']==COMPILER,'ORIGINAL_CORE_PRODUCER_SOURCE')
 pins={name:row['sha256'] for name,row in core['outputs'].items()}
 actual=[str(p.relative_to(SRC)) for p in (SRC/'ios/Vendor/CherriCore.xcframework').rglob('*') if p.is_file()]
 require(len(pins)==7 and sorted(actual)==sorted(pins),'SEVEN_ORIGINAL_CORE_FILES')
 require(all(digest(SRC/name)==pin for name,pin in pins.items()),'ORIGINAL_CORE_BYTE_IDENTITY')
 for rel,key in [('ios/CherriApp/Resources/Documentation/documentation-index.json','documentationIndexSHA256'),('ios/.build/documentation-receipt.json','documentationReceiptSHA256')]:
  require(digest(SRC/rel)==CFG[key],'ORIGINAL_DOCUMENTATION_PIN:'+rel)
 return pins
def resource_sample(label,entry=False):
 global PROBE
 PROBE+=1;pfx='resource-%03d-%s'%(PROBE,label)
 pressure=text(pfx+'-pressure',['/usr/bin/memory_pressure'],10)
 level=int(text(pfx+'-level',['/usr/sbin/sysctl','-n','kern.memorystatus_vm_pressure_level'],10).strip())
 free_percent=int(re.search(r'free percentage:\s*(\d+)%',pressure).group(1))
 ps_args=[str(CONTROL/'darwin-owned-rss'),str(os.getpid())]
 if ACTIVE_PID is not None:ps_args+=[str(ACTIVE_PID)]
 raw=text(pfx+'-libproc-rss',ps_args,10)
 numeric=[tuple(map(int,x.split())) for x in raw.splitlines() if len(x.split())==3 and all(v.isdecimal() for v in x.split())]
 require(len(numeric)==len(raw.splitlines()) and sum(x[0]==os.getpid() for x in numeric)==1,'COMPLETE_OWNED_RSS_ROWS')
 require(all(x[0]==os.getpid() or (ACTIVE_PID is not None and x[1]==ACTIVE_PID) for x in numeric),'NO_UNOWNED_RSS_ROWS')
 rss=sum(x[2]*1024 for x in numeric if x[0]==os.getpid() or (ACTIVE_PID is not None and x[1]==ACTIVE_PID))
 live=leases();require(all(x.get('workspace')!=str(SRC) for x in live),'OTHER_WORKSPACE_OWNER')
 foreign=sum(max(0,int(x.get('estimate_incremental_bytes') or 0)) for x in live)
 cap=int(CFG['phaseForecasts'][PHASE]['incrementalDiskGiB']*GIB)
 required=int(CFG['OSDiskMarginGiB']*GIB)+PEER_GROWTH+foreign+(cap if entry else 0)
 used=allocated(own_paths());growth=used if PHASE=='stage' else max(0,used-BASELINE)
 row={'at':owner.utc(),'freeDiskBytes':shutil.disk_usage(BASE).free,'memoryPressureLevel':level,
  'memoryFreePercent':free_percent,'cpuLoad':os.getloadavg(),'ownPhaseGrowthBytes':growth,'phaseCapBytes':cap,
  'ownControllerAndChildRSSBytes':rss,'RAMCapBytes':int(CFG['phaseForecasts'][PHASE]['RAMGiB']*GIB),
  'peerRemainingGrowthBytes':PEER_GROWTH,'activeManagedLeases':live,'leaseGrowthBytes':foreign,
  'requiredFreeBytes':required,'allOwnedPathsAllocatedBytes':used}
 save(pfx+'.json',row);RECORD.setdefault('resourceSamples',[]).append(row)
 require(growth<=cap,'OWN_PHASE_DISK_CAP')
 require(row['freeDiskBytes']>required,'FREE_DISK_PEER_AND_OS_MARGIN')
 require(level==1 and free_percent>=CFG['minimumMemoryFreePercent'],'MEMORY_PRESSURE_NOT_ADMITTED')
 require(rss<=row['RAMCapBytes'],'OWN_PROCESS_RAM_CAP')
 return row
def monitor():
 global LAST_MONITOR
 if time.monotonic()-LAST_MONITOR<10:return
 LAST_MONITOR=time.monotonic();resource_sample('active')
def create():
 global DEVICE
 source_check('creator');core_docs_check()
 devices=json.loads(text('existing-device-names',['/usr/bin/xcrun','simctl','list','devices','-j'],30))
 require(not any(d['name']==CFG['simulatorName'] for ds in devices['devices'].values() for d in ds),'FRESH_UNIQUE_DEVICE_NAME')
 row,data=run('create',['/usr/bin/xcrun','simctl','create',CFG['simulatorName'],CFG['simulatorDeviceType'],CFG['simulatorRuntime']],120,monitored=True)
 DEVICE=data.decode().strip();require(re.fullmatch(r'[A-F0-9-]{36}',DEVICE),'CREATED_UUID');CFG['simulator']=DEVICE
 device_plist=Path('/Users/m1/Library/Developer/CoreSimulator/Devices')/DEVICE/'device.plist'
 d=plistlib.loads(device_plist.read_bytes());require(d['name']==CFG['simulatorName'] and d['state']==1 and d['runtime']==CFG['simulatorRuntime'],'EXACT_NEW_OWNED_SHUTDOWN_DEVICE')
 receipt=save('simulator-owner.original.json',{'stdout':DEVICE+'\n','owner':CFG['owner'],'conversation':CFG['conversation'],'run':CFG['run'],'source':TARGET,'name':CFG['simulatorName'],'runtime':CFG['simulatorRuntime'],'deviceType':CFG['simulatorDeviceType'],'createdAt':owner.utc(),'createCommand':row,'devicePlistSHA256':digest(device_plist)})
 RECORD.update(simulator=DEVICE,simulatorName=CFG['simulatorName'],simulatorOwnerSHA256=receipt['sha256'],nativeTestsRun=False,readinessOnly=True)
 try:
  RECORD['simulatorBootAttempted']=True
  run('boot',['/usr/bin/xcrun','simctl','boot',DEVICE],120,monitored=True)
  row,data=run('bootstatus',['/usr/bin/xcrun','simctl','bootstatus',DEVICE,'-b'],300,check=False,monitored=True)
  RECORD.update(readinessExit=row['exitCode'],readinessElapsedSeconds=row['elapsedSeconds'])
  run('ready-screenshot',['/usr/bin/xcrun','simctl','io',DEVICE,'screenshot',str(EV/'ready-screen.png')],30,check=False)
  require(row['status']=='PASS','OWNED_FIRST_BOOT_OS_NOT_READY')
  RECORD['OSReadinessVerified']=True
 finally:
  with BUDGET.finalizing():
   row,data=run('shutdown',['/usr/bin/xcrun','simctl','shutdown',DEVICE],45,check=False);RECORD['shutdownExit']=row['exitCode'];RECORD['ownedDeviceShutdown']=plistlib.loads(device_plist.read_bytes())['state']==1
 require(RECORD['ownedDeviceShutdown'] and RECORD['shutdownExit']==0,'OWNED_DEVICE_NOT_CLOSED')
 RECORD.update(status='PASS')

try:
 with owner.WholeBudget(CFG['phaseWholeSeconds'][PHASE],cleanup_seconds=8,final_reserve=90) as budget:
  BUDGET=budget
  require(os.uname().nodename==CFG['macHost'] and os.getuid()==501,'PINNED_MAC_HOST_UID')
  require(BASE.resolve()==BASE and SRC==BASE/'source' and CONTROL==Path(CFG['controlPath']) and CONTROL.resolve()==CONTROL and CONTROL.is_relative_to(Path(CFG['executionNamespace'])),'EXACT_PRIVATE_NAMESPACE')
  require(digest(CONTROL/'owned-ipad-create-ready-555c9cb6-config.json')=='f05c38e48e91c18053bf367144a9cd55e259b9261b3e30769a656011e9caa54e','EXACT_REVIEWED_CANDIDATE_CONFIGURATION')
  manager=text('bootstrap-managername',['/bin/launchctl','managername'],10).strip()
  manager_uid=text('bootstrap-manageruid',['/bin/launchctl','manageruid'],10).strip()
  RECORD['bootstrapContext']={'managerName':manager,'managerUID':manager_uid,'euid':os.geteuid()}
  require(manager==CFG['requiredBootstrapManager'] and manager_uid=='501' and os.geteuid()==501,'EXISTING_GUI501_BOOTSTRAP_REQUIRED')
  require(digest(CONTROL/'owned_source_process_mac_v2.py')==CFG['macOwnedProcessHelperSHA256'],'QUALIFIED_MAC_PROCESS_HELPER')
  require(digest(CONTROL/'darwin_owned_rss.c')==CFG['samplerSourceSHA256'] and digest(CONTROL/'darwin-owned-rss')==CFG['samplerBinarySHA256'],'QUALIFIED_DARWIN_RSS_SAMPLER')
  peer=json.loads((CONTROL/('peer-creator-555c9cb6-'+PHASE+'.json')).read_text())
  require(peer['source']==TARGET and peer['status']=='ADMITTED_FOR_RECHECK','ROOT_SOURCE_AND_PEER_ADMISSION')
  require(peer.get('rootSourceGrant') and peer.get('manualMemoryAndCPUReviewSafe') is True,'CURRENT_MANUAL_PEER_REVIEW_REQUIRED')
  now=datetime.datetime.now(datetime.timezone.utc)
  require(0<=(now-datetime.datetime.fromisoformat(peer['observedAt'])).total_seconds()<180,'PEER_ADMISSION_STALE')
  hosts=peer['pairedHosts']
  require(len(hosts)==2 and {x['alias'] for x in hosts}=={'scaleway-mac','scaleway-mac-2'},'PAIRED_EXISTING_MACS_REQUIRED')
  for host in hosts:
   require(0<=(now-datetime.datetime.fromisoformat(host['observedAt'])).total_seconds()<180,'PAIRED_OBSERVATION_STALE')
   require(host['diskFreeBytes']>=0 and host.get('memoryPressure') and host.get('cpuLoad'),'INCOMPLETE_PAIRED_OBSERVATION')
  PEER_GROWTH=int(peer['peerRemainingGrowthBytes']);require(PEER_GROWTH>=0,'NEGATIVE_PEER_FORECAST')
  RECORD['peerAdmission']=peer
  lockpath=Path('/Users/m1/.local/state/mac-storage/locks')/CFG['managedPlan']['workspace_lock_key']
  LOCK=lockpath.open('a');fcntl.flock(LOCK,fcntl.LOCK_EX|fcntl.LOCK_NB)
  RECORD['workspaceLock']={'path':str(lockpath),'inode':os.fstat(LOCK.fileno()).st_ino}
  require(all(x.get('workspace')!=str(SRC) for x in leases()),'OTHER_SOURCE_OR_CACHE_OWNER')
  BASELINE=allocated(own_paths())
  resource_sample('entry',entry=True)
  require(not LEASE_PATH.exists(),'PHASE_LEASE_ALREADY_EXISTS')
  LEASE={'project':'Cherri P10R15','profile':'recovery-'+CFG['phaseEvidence'][PHASE],'workspace':str(SRC),
   'owner':CFG['owner'],'pid':os.getpid(),'state':'running','source':TARGET,'started_at':owner.utc(),
   'estimate_incremental_bytes':int(CFG['phaseForecasts'][PHASE]['incrementalDiskGiB']*GIB),
   'estimate_ram_bytes':int(CFG['phaseForecasts'][PHASE]['RAMGiB']*GIB)}
  with LEASE_PATH.open('x') as f:f.write(json.dumps(LEASE,indent=2)+'\n')
  create()
  resource_sample('terminal')
  budget.check()
except BaseException as error:
 RECORD.update(status='FAIL',error={'type':type(error).__name__,'message':str(error)})
 save('controller-failure.original.txt',traceback.format_exc().encode())
finally:
 RECORD['finishedAt']=owner.utc()
 RECORD['allStartedChildrenReaped']=all(x.get('cleanup',{}).get('parentReaped') and x.get('cleanup',{}).get('noLiveGroupMembers') for x in RECORD['stages'])
 RECORD['allOwnedProcessGroupsAbsent']=all(owner.group_observation(x['pid'])['live'] is False for x in RECORD['stages'] if x.get('pid'))
 if not RECORD['allStartedChildrenReaped'] or not RECORD['allOwnedProcessGroupsAbsent']:RECORD['status']='FAIL'
 if LEASE is not None:
  LEASE.update(finished_at=RECORD['finishedAt'],outcome=RECORD['status'])
  device_closed=not RECORD.get('simulatorBootAttempted') or RECORD.get('ownedDeviceShutdown') is True
  LEASE['ownedDeviceClosed']=device_closed
  if RECORD['allStartedChildrenReaped'] and RECORD['allOwnedProcessGroupsAbsent'] and device_closed:
   LEASE.update(state='finished',estimate_incremental_bytes=0,estimate_ram_bytes=0)
  write_lease()
 if LOCK is not None:LOCK.close()
 receipt=save('phase-receipt.json',RECORD)
 print(json.dumps({'status':RECORD['status'],'phase':PHASE,'source':TARGET,'receipt':str(EV/'phase-receipt.json'),'sha256':receipt['sha256'],'error':RECORD.get('error')}),flush=True)
require(RECORD['status']=='PASS','ORIGINAL_NATIVE_PHASE_FAILED_RETAINED')
