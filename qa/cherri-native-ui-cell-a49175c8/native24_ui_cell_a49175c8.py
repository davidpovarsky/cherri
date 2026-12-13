#!/usr/bin/env python3
"""Exact integrated Cherri recovery app preparation/BFT in private source and mutable caches."""
from pathlib import Path
import os,sys,json,hashlib,datetime,time,shutil,stat,re,plistlib,traceback,fcntl,importlib.util,errno
sys.dont_write_bytecode=True
os.umask(0o077)
CONTROL=Path(__file__).resolve().parent
CFG=json.loads((CONTROL/'native-ui-cell-a49175c8-config.json').read_text())
BASE=Path(CFG['base']);SRC=Path(CFG['sourcePath'])
PHASE=sys.argv[1] if len(sys.argv)==2 else ''
assert PHASE == 'test'
assert PHASE!='test' or not CFG.get('noNativeLaunch'),'This Mac1 candidate lane is authorized for build preparation; root owns native execution'
assert not CFG['preparedOnly'] and not CFG['CIHold'],'Source-only proposal has no launch admission'
EV=Path(CFG['evidenceRoot'])/CFG['phaseEvidence'][PHASE]
EV.mkdir(mode=0o700,parents=True,exist_ok=False)
spec=importlib.util.spec_from_file_location('owned_source_process_mac',CONTROL/'owned_source_process_mac_v3_earlyexit.py')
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
 'configurationSHA256':hashlib.sha256((CONTROL/'native-ui-cell-a49175c8-config.json').read_bytes()).hexdigest(),
 'selectedTests':METHODS,'plan':PLAN}
CELL=None;cell_adapter=None
PHYSICAL_METRIC=None
TOPOLOGY_METRIC=None
COMMAND_DEADLINE_STACK=[]
LOCK=None;BUDGET=None;LEASE=None;PEER_GROWTH=0;BASELINE=0;PROBE=0;ACTIVE_PID=None;LAST_MONITOR=0
LEASE_PATH=Path('/Users/m1/.local/state/mac-storage/leases')/('cherri-recovery-a6320985-'+CFG['phaseEvidence'][PHASE]+'-'+str(os.getpid())+'.json')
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
def allocated_runtime(paths,pfx,observation_deadline,cap,client_rss,physical_bytes):
 # Runtime only: baseline and cleanup retain allocated() without retries.
 data_root=Path('/Users/m1/Library/Developer/CoreSimulator/Devices')/DEVICE/'data'
 def data_identity():
  value=data_root.lstat()
  require(stat.S_ISDIR(value.st_mode) and not stat.S_ISLNK(value.st_mode),'OWNED_ALLOCATION_DATA_ROOT_NOT_DIRECTORY')
  return (value.st_dev,value.st_ino,stat.S_IFMT(value.st_mode))
 captured_identity=data_identity()
 require(1<=CFG['allocationObservationMaxScans']<=10,'BOUNDED_ALLOCATION_OBSERVATIONS')
 require(client_rss<=CFG['clientRSSBackstopBytes'],'OWN_CLIENT_RSS_BACKSTOP')
 require(physical_bytes<=int(CFG['phaseForecasts'][PHASE]['RAMGiB']*GIB),'OWN_PHYSICAL_FOOTPRINT_RAM_CAP')
 for scan in range(CFG['allocationObservationMaxScans']):
  observation_remaining(observation_deadline,CFG['globalProcessObservationSeconds'])
  require(data_identity()==captured_identity,'OWNED_ALLOCATION_DATA_ROOT_REPLACED')
  total=0;seen=set();failed_path=None;operation=None
  try:
   # Each attempt scans every owned root with a fresh unique-inode set.
   for top in paths:
    top=Path(top);stack=[top]
    while stack:
     observation_remaining(observation_deadline,CFG['globalProcessObservationSeconds'])
     p=stack.pop();failed_path=p;operation='lstat';value=p.lstat()
     key=(value.st_dev,value.st_ino)
     if key in seen:continue
     seen.add(key);total+=value.st_blocks*512
     if stat.S_ISDIR(value.st_mode):
      operation='scandir'
      with os.scandir(p) as rows:stack.extend(Path(x.path) for x in rows)
   require(data_identity()==captured_identity,'OWNED_ALLOCATION_DATA_ROOT_REPLACED')
   observation_remaining(observation_deadline,CFG['globalProcessObservationSeconds'])
  except OSError as error:
   root_after=None;root_error=None
   try:root_after=data_identity()
   except (OSError,AssertionError) as root_failure:root_error={'type':type(root_failure).__name__,'message':str(root_failure)}
   filename=Path(error.filename) if error.filename is not None else None
   eligible=(error.errno==errno.ENOENT and failed_path is not None and failed_path!=data_root and failed_path.is_relative_to(data_root)
    and (filename is None or (filename!=data_root and filename.is_relative_to(data_root))) and root_after==captured_identity)
   partial_growth=max(0,total-BASELINE)
   proof={'at':owner.utc(),'status':'INCOMPLETE_OWNED_ALLOCATION_SCAN','scan':scan+1,'maximumCompleteScans':CFG['allocationObservationMaxScans'],
    'dataRoot':str(data_root),'capturedDataRootIdentity':captured_identity,'dataRootIdentityAfter':root_after,'dataRootError':root_error,
    'failedPath':str(failed_path),'operation':operation,'errno':error.errno,'error':str(error),'errorFilename':error.filename,
    'measurementComplete':False,'fullAllocatedBytes':None,'fullAllocationStatus':'UNKNOWN','unknownAllocationNotAssignedZero':True,
    'partialAllocatedLowerBoundBytes':total,'uniqueInodeCount':len(seen),'partialNewGrowthLowerBoundBytes':partial_growth,'phaseCapBytes':cap,
    'measuredClientRSSBytes':client_rss,'clientCapBytes':CFG['clientRSSBackstopBytes'],'measuredPhysicalFootprintBytes':physical_bytes,
    'physicalCapBytes':int(CFG['phaseForecasts'][PHASE]['RAMGiB']*GIB),'aggregateRSSPolicy':CFG['aggregateRSSPolicy'],'aggregateRSSHardCapEnforced':False,
    'sharedObservationDeadlineMonotonic':observation_deadline,'remainingSeconds':max(0,observation_deadline-time.monotonic()),
    'retryEligible':eligible,'retryAvailable':eligible and scan+1<CFG['allocationObservationMaxScans'],'nativeTestCredit':False}
   save(pfx+'-allocation-incomplete-%02d.json'%(scan+1),proof)
   RECORD.setdefault('incompleteAllocationObservations',[]).append(proof)
   require(client_rss<=CFG['clientRSSBackstopBytes'],'OWN_CLIENT_RSS_BACKSTOP')
   require(physical_bytes<=proof['physicalCapBytes'],'OWN_PHYSICAL_FOOTPRINT_RAM_CAP')
   require(partial_growth<=cap,'OWN_PHASE_DISK_CAP')
   require(root_after==captured_identity,'OWNED_ALLOCATION_DATA_ROOT_MISSING_OR_REPLACED')
   if not eligible or scan+1==CFG['allocationObservationMaxScans']:raise
   observation_remaining(observation_deadline,CFG['globalProcessObservationSeconds'])
   continue
  growth=max(0,total-BASELINE)
  save(pfx+'-allocation-complete.json',{'at':owner.utc(),'status':'COMPLETE_OWNED_ALLOCATION_SCAN','scan':scan+1,
   'dataRoot':str(data_root),'capturedDataRootIdentity':captured_identity,'measurementComplete':True,
   'allOwnedPathsAllocatedBytes':total,'ownPhaseGrowthBytes':growth,'phaseCapBytes':cap,'uniqueInodeCount':len(seen),
   'sharedObservationDeadlineMonotonic':observation_deadline,'nativeTestCredit':False})
  require(growth<=cap,'OWN_PHASE_DISK_CAP')
  return total
 require(False,'OWNED_ALLOCATION_OBSERVATION_DID_NOT_COMPLETE')

def own_paths():
 return [BASE,Path(CFG['evidenceRoot']),SRC,Path(PLAN['derived']),Path(PLAN['sources']),Path('/Users/m1/Library/Developer/CoreSimulator/Devices')/DEVICE]
def write_lease():
 if LEASE is not None:LEASE_PATH.write_text(json.dumps(LEASE,indent=2)+'\n')
def alive(pid):
 if not isinstance(pid,int) or pid<=0:return False
 try:os.kill(pid,0);return True
 except ProcessLookupError:return False
 except PermissionError:return True
LEGACY_EXECUTION_EXCLUSIONS={}
def qualify_closed_legacy_executions():
 global LEGACY_EXECUTION_EXCLUSIONS
 ref=CFG['legacyExecutionRequalification'];path=Path(ref['path'])
 require(digest(path)==ref['sha256']=='9b5e5ce51c87c1135c2137a4dde1384e5321404f40650e0728fed213839b63a8','ROOT_CURRENT_LEGACY_EXECUTION_PROOF')
 proof=json.loads(path.read_text())
 require(proof['readOnly'] and proof['psExit']==0 and proof['lsofExit']==0 and proof['registryMutated'] is False,'ROOT_READONLY_COMPLETE_PHYSICAL_PROOF')
 rows={x['path']:x for x in proof['leases']}
 requested=CFG['legacyExecutionExclusions']
 require(len(requested)==len(set(requested)) and all(x in rows for x in requested),'EXACT_DECLARED_LEGACY_EXCLUSIONS')
 processes=text('legacy-execution-process-recheck',['/bin/ps','-ww','-axo','pid=,args='],15)
 handles=text('legacy-execution-openfile-recheck',['/usr/sbin/lsof','-nP','-Fpcn'],25)
 verified={}
 for name in requested:
  row=rows[name];lease=Path(name);data=row['data'];scope=data['workspace']
  require(row['leaseUnchanged'] and row['executionPhysicallyAbsent'] and not row['processMatches'] and not row['openPathMatches'],'ROOT_LEGACY_EXECUTION_NOT_CLOSED')
  require(digest(lease)==row['sha256'],'EXACT_UNCHANGED_LEGACY_EXECUTION_LEASE')
  if data['project']=='Cherri P10R15':
   require(data.get('finished_at') and data.get('outcome')=='FAIL' and data.get('ownedDeviceClosed') is True,'ROOT_RELEASE_ONLY_CLOSED_CHERRI_EXECUTION')
  else:
   ref2=CFG['legacyClosedForeignExecution'];supplement=Path(ref2['path'])
   require(digest(supplement)==ref2['sha256']=='f6dbdc515364e4f9d3858e37c20aea39f8c4586f0e041caf8577443546fe993d','EXACT_ROOT_OLD_EXECUTION_ONLY_SUPPLEMENT')
   closed=json.loads(supplement.read_text())
   require(data['project']=='Maktabah / Otzaria' and name==ref2['leasePath']==closed['leasePath'] and row['sha256']==ref2['leaseSHA256']==closed['leaseSHA256']=='e4e0c4792bf921423175a0a07c204c41eca039bd6c7f47a43342ccce9c690cb9','EXACT_SINGLE_OLD_OTZ_EXECUTION_LEASE')
   require(closed['status']=='ACCEPTED_EXACT_OLD_EXECUTION_CLOSED' and closed['priorPhysicalProofSHA256']==digest(path) and closed['workspace']==scope and closed['oldPIDs']==[x['pid'] for x in row['pids']],'ROOT_EXACT_OLD_EXECUTION_IDENTITY')
   require(closed['onlyCompletedExecutionForecastExcluded'] is True and closed['foreignRegistryMutated'] is False and closed['foreignFutureCommitmentReleased'] is False and closed['foreignStoragePinsReleased'] is False and closed['futureFreshPeerCommitmentsMustBeCharged'] is True,'NO_FOREIGN_STORAGE_OR_FUTURE_ALLOCATION_RELEASE')
   observations=[]
   for attempt in range(2):
    observations.append({'at':owner.utc(),'pidsAbsent':not any(alive(x['pid']) for x in row['pids']),'candidateGroupsNotHistoricallyClaimed':[{'candidateGroup':x['pid'],**owner.group_observation(x['pid'])} for x in row['pids']]})
    if attempt==0:time.sleep(1)
   require(all(x['pidsAbsent'] and all(y['state']=='ABSENT' for y in x['candidateGroupsNotHistoricallyClaimed']) for x in observations),'OLD_OTZ_KNOWN_EXECUTION_STILL_PRESENT')
   RECORD['oldOtzExecutionOnlyRequalification']={'supplementSHA256':digest(supplement),'leaseSHA256':row['sha256'],'observations':observations,'originalLeaseUnmodified':True,'storedBytesRemainInActualFreeDisk':True,'newPeerCommitmentsStillCharged':True}
  require(not any(alive(x['pid']) for x in row['pids']),'LEGACY_EXECUTION_PID_REAPPEARED')
  require(not any(scope in line for line in processes.splitlines()),'LEGACY_EXECUTION_SOURCE_PROCESS_RETURNED')
  require(not any(scope in line for line in handles.splitlines()),'LEGACY_EXECUTION_SOURCE_HANDLE_RETURNED')
  verified[name]={'sha256':row['sha256'],'pids':[x['pid'] for x in row['pids']],'excludedBytes':int(data['estimate_incremental_bytes'])}
 LEGACY_EXECUTION_EXCLUSIONS=verified
 RECORD['legacyExecutionRequalification']={'rootProofSHA256':digest(path),'excludedClosedExecutions':verified,'registryModified':False,'foreignFutureAllocationReleased':False,'at':owner.utc()}

def leases():
 rows=[]
 for p in LEASE_PATH.parent.glob('*.json'):
  if p==LEASE_PATH:continue
  exclusion=LEGACY_EXECUTION_EXCLUSIONS.get(str(p))
  if exclusion and digest(p)==exclusion['sha256'] and not any(alive(pid) for pid in exclusion['pids']):continue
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
def run(name,args,seconds=30,cwd=None,check=True,monitored=False,environment=None):
 global ACTIVE_PID
 previous_active=ACTIVE_PID
 # Capture a conservative absolute bound before the helper starts this command.
 # The helper keeps its original commandSeconds and whole-budget enforcement.
 command_deadline=BUDGET.child_deadline(seconds)
 if COMMAND_DEADLINE_STACK:command_deadline=min(command_deadline,min(COMMAND_DEADLINE_STACK))
 COMMAND_DEADLINE_STACK.append(command_deadline)
 try:
  row=owner.run_owned(args,cwd=str(cwd or BASE),env=ENV if environment is None else environment,output=EV,name=name,budget=BUDGET,
   seconds=seconds,monitor=monitor if monitored else None,journal=journal)
 finally:
  COMMAND_DEADLINE_STACK.pop()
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
class OwnedScopeReobservationRequired(AssertionError):
 pass

def observation_remaining(deadline,command_limit):
 remaining=deadline-time.monotonic()
 require(remaining>0,'ORIGINAL_RESOURCE_OBSERVATION_DEADLINE')
 return min(float(command_limit),remaining)

def enforce_measured_partial_caps(pfx,physical_bytes,resident,client_values,original_client_rss):
 combined=dict(client_values)
 for pid,value in resident.items():combined[pid]=max(combined.get(pid,0),value)
 client_lower=max(original_client_rss,sum(combined[pid] for pid in client_values))
 aggregate_lower=sum(combined.values())
 proof={'at':owner.utc(),'measurementComplete':False,'unknownPIDsNotAssignedZero':True,
  'measuredPhysicalLowerBoundBytes':physical_bytes,'measuredResidentLowerBoundBytesByPID':resident,
  'originalClientRSSBytesByPID':client_values,'measuredClientLowerBoundBytes':client_lower,
  'measuredAggregateLowerBoundBytes':aggregate_lower,
  'aggregateRSSPolicy':CFG['aggregateRSSPolicy'],'aggregateRSSHardCapEnforced':False,
  'physicalCapBytes':int(CFG['phaseForecasts'][PHASE]['RAMGiB']*GIB),
  'clientCapBytes':CFG['clientRSSBackstopBytes'],'aggregateCapBytes':CFG['aggregateRSSBackstopBytes']}
 save(pfx+'-partial-cap-check.json',proof)
 require(physical_bytes<=proof['physicalCapBytes'],'OWN_PHYSICAL_FOOTPRINT_RAM_CAP')
 require(client_lower<=proof['clientCapBytes'],'OWN_CLIENT_RSS_BACKSTOP')
 return proof

def topology_owned_pg_transition_proof(topology,rows,arguments,state):
 require(topology.get('complete') is False and topology.get('errors') and state==3,'INCOMPLETE_TOPOLOGY_NOT_PROVEN_BOOTED_OWNED_PG_TRANSITION')
 require(all(row.get('sampled') is True and row.get('stableIdentity') is True and tuple(row['identityBefore'])==TOPOLOGY_METRIC.identity_key(row)==tuple(row['identityAfter']) for row in rows.values()),'TOPOLOGY_RETRY_UNSTABLE_ANCESTRY_ROW')
 marker='/Library/Developer/CoreSimulator/Devices/'+DEVICE+'/'
 matched=[]
 for pid,record in arguments.items():
  require(pid in rows and rows[pid]['uid']==501 and Path(rows[pid]['executable']).name=='launchd_sim','TOPOLOGY_RETRY_UNEXPECTED_LAUNCHD')
  require(all(value.get('sampled') is True and TOPOLOGY_METRIC.identity_key(value)==TOPOLOGY_METRIC.identity_key(rows[pid]) for value in (record['identityBefore'],record['identityAfter'])),'TOPOLOGY_RETRY_LAUNCHD_IDENTITY_CHANGED')
  if marker in record['arguments']:matched.append(pid)
 require(len(matched)==1,'TOPOLOGY_RETRY_EXACT_ONE_OWNED_LAUNCHD_REQUIRED')
 root=matched[0];proofs=[];error_pids=set()
 for error in topology['errors']:
  require(error.get('API')=='INITIAL_IDENTITY_CHANGED' and error.get('sampled') is False and error.get('gone') is False and error.get('errno')==errno.EAGAIN,'TOPOLOGY_RETRY_UNKNOWN_OR_UNREADABLE_ERROR')
  a=error.get('identityInitial');b=error.get('identityCurrent');pid=error.get('pid')
  require(type(a) is list and type(b) is list and len(a)==len(b)==6 and all(type(value) is int for value in a+b),'TOPOLOGY_RETRY_EXACT_INTEGER_IDENTITY_TUPLES')
  require(type(pid) is int and pid>0 and pid not in rows and pid not in error_pids and a[0]==b[0]==pid,'TOPOLOGY_RETRY_PID_OR_DUPLICATE_ERROR')
  require(a[1]==b[1] and a[1]>0 and a[3]==b[3]==501 and a[4:]==b[4:] and a[4]>0 and 0<=a[5]<1000000 and a[2]>0 and b[2]>0 and a[2]!=b[2],'TOPOLOGY_RETRY_NOT_SAME_BORN_PARENT_UID_PG_ONLY')
  error_pids.add(pid);cursor=b[1];seen={pid};chain=[]
  while True:
   require(cursor not in seen and cursor in rows and rows[cursor]['uid']==501,'TOPOLOGY_RETRY_MISSING_CYCLIC_OR_FOREIGN_ANCESTRY')
   seen.add(cursor);ancestor=rows[cursor];chain.append({'pid':cursor,'identity':list(TOPOLOGY_METRIC.identity_key(ancestor))})
   if cursor==root:break
   require(Path(ancestor['executable']).name!='launchd_sim','TOPOLOGY_RETRY_FOREIGN_SIMULATOR_ROOT')
   cursor=ancestor['ppid']
  proofs.append({'error':error,'stableCurrentAncestorChain':chain,'exactOwnedLaunchdPID':root})
 return {'at':owner.utc(),'status':'PROVED_SAME_SNAPSHOT_OWNED_INITIAL_PG_TRANSITION_REQUIRES_NEW_FULL_SWEEP','originalTopologyComplete':False,'originalErrorsRetained':True,'scopeAccepted':False,'sameSnapshotOwnedLaunchdPID':root,'ownedLaunchdIdentity':arguments[root],'transitions':proofs,'fullOwnedPhysicalFootprintBytes':None,'fullOwnedResidentBytes':None,'fullOwnedMemoryStatus':'UNKNOWN_NO_PHYSICAL_OR_SIMULATOR_METRICS_YET','nativeTestCredit':False}

def simulator_attributed_rss(pfx, client_pids, observation_deadline):
 require(TOPOLOGY_METRIC is not None,'QUALIFIED_DIRECT_TOPOLOGY_NOT_LOADED')
 code="import importlib.util,json,sys,subprocess;from pathlib import Path\ns=importlib.util.spec_from_file_location('cherri_topology_snapshot',sys.argv[1]);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);m.configure_collector(sys.argv[2],sys.argv[3])\ntry:\n result=m.snapshot(owner_uid=501)\nexcept subprocess.TimeoutExpired as error:\n m.LAST_COLLECTOR_STDOUT=error.output or b''\n m.LAST_COLLECTOR_STDERR=error.stderr or b''\n raise\nfinally:\n Path(sys.argv[4]).open('xb').write(m.LAST_COLLECTOR_STDOUT)\n Path(sys.argv[5]).open('xb').write(m.LAST_COLLECTOR_STDERR)\nprint(json.dumps(result,ensure_ascii=True))"
 raw=text(pfx+'-process-topology',['/usr/bin/python3','-c',code,str(CONTROL/'darwin_kinfo_topology.py'),str(CONTROL/'darwin_kinfo_topology08'),CFG['topologyBinarySHA256'],str(EV/(pfx+'-kinfo.stdout.original')),str(EV/(pfx+'-kinfo.stderr.original'))],observation_remaining(observation_deadline,CFG['globalProcessObservationSeconds']))
 topology=json.loads(raw)
 require(topology.get('ownerUID')==501 and topology.get('collectorSHA256')==CFG['topologyBinarySHA256'],'EXACT_DIRECT_PROCESS_TOPOLOGY_COLLECTOR')
 rows={row['pid']:row for row in topology['rows']}
 require(len(rows)==len(topology['rows']) and os.getpid() in rows,'UNIQUE_TOPOLOGY_WITH_CONTROLLER')
 launchd=sorted(pid for pid,row in rows.items() if row['uid']==501 and Path(row['executable']).name=='launchd_sim')
 arguments={int(pid):record for pid,record in topology['launchdArgumentRecords'].items()}
 require(len(arguments)==len(topology['launchdArgumentRecords']) and set(arguments)==set(launchd),'COMPLETE_UNIQUE_LAUNCHD_ARGUMENT_CANDIDATES')
 save(pfx+'-launchd-identity-brackets.json',arguments)
 device_plist=Path('/Users/m1/Library/Developer/CoreSimulator/Devices')/DEVICE/'device.plist'
 state=plistlib.loads(device_plist.read_bytes())['state'] if device_plist.exists() else None
 if topology.get('complete') is not True or topology.get('errors'):
  proof=topology_owned_pg_transition_proof(topology,rows,arguments,state)
  save(pfx+'-topology-owned-pg-transition.json',proof)
  raise OwnedScopeReobservationRequired('PROVED_OWNED_INITIAL_PG_TRANSITION_REQUIRES_FRESH_FULL_SCOPE')
 require(topology.get('complete') is True and not topology.get('errors'),'COMPLETE_DIRECT_PROCESS_TOPOLOGY')
 selected=TOPOLOGY_METRIC.select_simulator_rows(topology,DEVICE,arguments,booted=state==3)
 all_owned=set(client_pids)|{row['pid'] for row in selected['rows']}
 require(all(pid in rows and rows[pid]['uid']==501 and rows[pid].get('sampled') is True and rows[pid].get('stableIdentity') is True for pid in all_owned),'FULL_OWNED_UNION_PRESENT_STABLE_UID501')
 selected.update(deviceState=state,scopeIdentities={pid:rows[pid] for pid in sorted(all_owned)},
  topologyEvidence=pfx+'-process-topology.stdout.original',topologyHelperSHA256=CFG['topologyHelperSHA256'],
  sharedRenderServicesExcluded=[{'pid':pid,'uid':row['uid'],'executable':row['executable'],'memoryQueried':False} for pid,row in rows.items() if Path(row['executable']).name in ('SimRenderServer','SimMetalHost') and pid not in all_owned],
  noPIDSignaledBySampler=True)
 return selected

def proven_owned_premetric_extinction(pid,expected,observed,owned_pids):
 if type(pid) is not int or pid<=0 or pid not in owned_pids:return False
 if not (expected.get('sampled') is True and expected.get('stableIdentity') is True and expected.get('uid')==501 and expected.get('pid')==pid):return False
 fields=('pid','ppid','pgid','uid','startSec','startUsec')
 if not all(type(expected.get(k)) is int and expected[k]>=0 for k in fields):return False
 expected_key=[expected[k] for k in fields]
 if expected.get('identityBefore')!=expected_key or expected.get('identityAfter')!=expected_key:return False
 return (observed.get('sampled') is False and observed.get('API')=='PROC_PIDTBSDINFO' and type(observed.get('pid')) is int and observed['pid']==pid and type(observed.get('errno')) is int and observed['errno']==errno.ESRCH and type(observed.get('returnedBytes')) is int and observed['returnedBytes']==0 and observed.get('exists') is False)

def physical_footprint_scope(pfx,owned_pids,expected_identities,client_values,original_client_rss,observation_deadline):
 require(PHYSICAL_METRIC is not None and TOPOLOGY_METRIC is not None,'QUALIFIED_OWNED_METRICS_NOT_LOADED')
 records=[];total=0;resident={}
 for pid in sorted(set(owned_pids)):
  try:observation_remaining(observation_deadline,CFG['globalProcessObservationSeconds'])
  except AssertionError:
   save(pfx+'-physical-footprint-partial.json',{'status':'ORIGINAL_OBSERVATION_DEADLINE','rows':records});raise
  expected=expected_identities[pid];before=TOPOLOGY_METRIC.read_identity(pid)
  record={'pid':pid,'expectedIdentity':expected,'identityBefore':before};records.append(record)
  if not (before.get('sampled') is True and before.get('uid')==501 and TOPOLOGY_METRIC.identity_key(before)==TOPOLOGY_METRIC.identity_key(expected)):
   save(pfx+'-physical-footprint-partial.json',{'status':'BSD_IDENTITY_CHANGED_BEFORE_METRICS','rows':records})
   if proven_owned_premetric_extinction(pid,expected,before,owned_pids):
    enforce_measured_partial_caps(pfx,total,resident,client_values,original_client_rss)
    observation_remaining(observation_deadline,CFG['globalProcessObservationSeconds'])
    raise OwnedScopeReobservationRequired('PROVEN_OWNED_PREMETRIC_EXTINCTION_REQUIRES_FRESH_FULL_SCOPE:'+str(pid))
   same_born_parent=before.get('sampled') is True and before.get('uid')==expected.get('uid')==501 and all(before.get(k)==expected.get(k) for k in ('pid','ppid','startSec','startUsec'))
   if same_born_parent and type(before.get('pgid')) is int and before['pgid']!=expected['pgid']:
    enforce_measured_partial_caps(pfx,total,resident,client_values,original_client_rss)
    observation_remaining(observation_deadline,CFG['globalProcessObservationSeconds'])
    raise OwnedScopeReobservationRequired('SAME_BORN_OWNED_PG_TRANSITION_REQUIRES_FRESH_FULL_SCOPE:'+str(pid))
   require(False,'OWNED_BSD_IDENTITY_CHANGED_BEFORE_METRICS:'+str(pid))
  a=PHYSICAL_METRIC.metric(pid);b=PHYSICAL_METRIC.metric(pid);after=TOPOLOGY_METRIC.read_identity(pid)
  record.update(first=a,second=b,identityAfter=after)
  try:observation_remaining(observation_deadline,CFG['globalProcessObservationSeconds'])
  except AssertionError:
   save(pfx+'-physical-footprint-partial.json',{'status':'ORIGINAL_OBSERVATION_DEADLINE','rows':records});raise
  if not (a.get('sampled') is True and b.get('sampled') is True):
   save(pfx+'-physical-footprint-partial.json',{'status':'UNSAMPLED_PID_FAILURE','rows':records})
   require(False,'OWNED_PHYSICAL_FOOTPRINT_PID_UNSAMPLED:'+str(pid))
  if not (after.get('sampled') is True and after.get('uid')==501 and TOPOLOGY_METRIC.identity_key(after)==TOPOLOGY_METRIC.identity_key(expected)):
   save(pfx+'-physical-footprint-partial.json',{'status':'BSD_IDENTITY_CHANGED_AFTER_METRICS','rows':records})
   require(False,'OWNED_BSD_IDENTITY_CHANGED_AFTER_METRICS:'+str(pid))
  if not (a['pid']==b['pid']==pid and a['startAbstime']==b['startAbstime'] and a['executableUUID']==b['executableUUID'] and a['exitAbstime']==b['exitAbstime']==0):
   save(pfx+'-physical-footprint-partial.json',{'status':'PID_IDENTITY_CHANGED','rows':records})
   require(False,'OWNED_PHYSICAL_FOOTPRINT_IDENTITY_CHANGED:'+str(pid))
  require(all(type(value[k]) is int and value[k]>=0 for value in (a,b) for k in ('physicalFootprintBytes','residentBytes')),'NONNEGATIVE_QUALIFIED_MEMORY_BYTES')
  charged=max(a['physicalFootprintBytes'],b['physicalFootprintBytes'])
  resident[pid]=max(a['residentBytes'],b['residentBytes'])
  record.update(chargedPhysicalFootprintBytes=charged,chargedResidentBytes=resident[pid]);total+=charged
 save(pfx+'-physical-footprint.json',{'metric':'proc_pid_rusage V0 ri_phys_footprint and ri_resident_size','PIDScope':'unique original owned client process group plus exact owned simulator UUID/PPID tree','bytes':total,'residentBytesByPID':resident,'rows':records,'twoStableReadsPerPID':True,'BSDIdentityBrackets':True,'failedReadsNeverZeroed':True})
 return {'physicalFootprintBytes':total,'residentBytesByPID':resident}

def resource_sample_once(pfx,entry,observation_deadline):
 pressure=text(pfx+'-pressure',['/usr/bin/memory_pressure'],observation_remaining(observation_deadline,10))
 level=int(text(pfx+'-level',['/usr/sbin/sysctl','-n','kern.memorystatus_vm_pressure_level'],observation_remaining(observation_deadline,10)).strip())
 free_percent=int(re.search(r'free percentage:\s*(\d+)%',pressure).group(1))
 require(level==1 and free_percent>=CFG['minimumMemoryFreePercent'],'MEMORY_PRESSURE_NOT_ADMITTED')
 ps_args=[str(CONTROL/'darwin-owned-rss'),str(os.getpid())]
 if ACTIVE_PID is not None:ps_args+=[str(ACTIVE_PID)]
 raw=text(pfx+'-libproc-rss',ps_args,observation_remaining(observation_deadline,10))
 numeric=[tuple(map(int,x.split())) for x in raw.splitlines() if len(x.split())==3 and all(v.isdecimal() for v in x.split())]
 require(len(numeric)==len(raw.splitlines()) and sum(x[0]==os.getpid() for x in numeric)==1,'COMPLETE_OWNED_RSS_ROWS')
 require(all(x[0]==os.getpid() or (ACTIVE_PID is not None and x[1]==ACTIVE_PID) for x in numeric),'NO_UNOWNED_RSS_ROWS')
 rss=sum(x[2]*1024 for x in numeric if x[0]==os.getpid() or (ACTIVE_PID is not None and x[1]==ACTIVE_PID))
 client_rss=rss;client_pids={x[0] for x in numeric}
 combined={x[0]:x[2]*1024 for x in numeric}
 try:
  attribution=simulator_attributed_rss(pfx,client_pids,observation_deadline)
 except OwnedScopeReobservationRequired:
  lower=max(client_rss,sum(combined.values()))
  proof={'at':owner.utc(),'measurementComplete':False,'aggregateRSSPolicy':CFG['aggregateRSSPolicy'],'aggregateRSSHardCapEnforced':False,'observedMemoryPressureLevel':level,'observedMemoryFreePercent':free_percent,'originalClientRSSBytesByPID':combined,'measuredClientLowerBoundBytes':lower,'measuredAggregateLowerBoundBytes':lower,'fullOwnedPhysicalFootprintBytes':None,'fullOwnedResidentBytes':None,'physicalMeasurementStatus':'UNKNOWN_NOT_SAMPLED','unknownPIDsNotAssignedZero':True,'clientCapBytes':CFG['clientRSSBackstopBytes'],'aggregateCapBytes':CFG['aggregateRSSBackstopBytes'],'physicalCapBytes':int(CFG['phaseForecasts'][PHASE]['RAMGiB']*GIB),'scopeAccepted':False}
  save(pfx+'-topology-transition-client-lower-bounds.json',proof)
  require(level==1 and free_percent>=CFG['minimumMemoryFreePercent'],'MEMORY_PRESSURE_NOT_ADMITTED')
  require(lower<=CFG['clientRSSBackstopBytes'],'OWN_CLIENT_RSS_BACKSTOP')
  observation_remaining(observation_deadline,CFG['globalProcessObservationSeconds'])
  raise
 all_owned=client_pids|{row['pid'] for row in attribution['rows']}
 metrics=physical_footprint_scope(pfx,all_owned,attribution.pop('scopeIdentities'),combined,client_rss,observation_deadline)
 for pid,value in metrics['residentBytesByPID'].items():combined[pid]=max(combined.get(pid,0),value)
 client_rss=max(client_rss,sum(combined[pid] for pid in client_pids))
 for row in attribution['rows']:row['rssBytes']=combined[row['pid']]
 rss=sum(combined.values());attribution['aggregateControllerChildSimulatorRSSBytes']=rss
 attribution['simulatorRSSBytes']=sum(row['rssBytes'] for row in attribution['rows'])
 attribution['RSSMetric']='max existing C client RSS and exact owned proc_pid_rusage V0 residentBytes per unique PID'
 save(pfx+'-simulator-attribution.json',attribution)
 physical_bytes=metrics['physicalFootprintBytes']
 live=leases();require(all(x.get('workspace')!=str(SRC) for x in live),'OTHER_WORKSPACE_OWNER')
 foreign=sum(max(0,int(x.get('estimate_incremental_bytes') or 0)) for x in live)
 cap=int(CFG['phaseForecasts'][PHASE]['incrementalDiskGiB']*GIB)
 required=int(CFG['OSDiskMarginGiB']*GIB)+PEER_GROWTH+foreign+(cap if entry else 0)
 require(client_rss<=CFG['clientRSSBackstopBytes'],'OWN_CLIENT_RSS_BACKSTOP')
 require(physical_bytes<=int(CFG['phaseForecasts'][PHASE]['RAMGiB']*GIB),'OWN_PHYSICAL_FOOTPRINT_RAM_CAP')
 used=allocated_runtime(own_paths(),pfx,observation_deadline,cap,client_rss,physical_bytes);growth=used if PHASE=='stage' else max(0,used-BASELINE)
 row={'at':owner.utc(),'aggregateRSSPolicy':CFG['aggregateRSSPolicy'],'aggregateRSSHardCapEnforced':False,'freeDiskBytes':shutil.disk_usage(BASE).free,'memoryPressureLevel':level,
  'memoryFreePercent':free_percent,'cpuLoad':os.getloadavg(),'ownPhaseGrowthBytes':growth,'phaseCapBytes':cap,
  'ownControllerAndChildRSSBytes':client_rss,'ownControllerChildAndSimulatorRSSBytes':rss,'ownControllerChildSimulatorPhysicalFootprintBytes':physical_bytes,'memoryCapMetric':CFG['memoryBudgetMetric'],'simulatorAttributableRSSBytes':attribution.get('simulatorRSSBytes',0),'RAMCapBytes':int(CFG['phaseForecasts'][PHASE]['RAMGiB']*GIB),
  'peerRemainingGrowthBytes':PEER_GROWTH,'activeManagedLeases':live,'leaseGrowthBytes':foreign,
  'requiredFreeBytes':required,'allOwnedPathsAllocatedBytes':used}
 observation_remaining(observation_deadline,CFG['globalProcessObservationSeconds'])
 save(pfx+'.json',row);RECORD.setdefault('resourceSamples',[]).append(row)
 require(growth<=cap,'OWN_PHASE_DISK_CAP')
 require(row['freeDiskBytes']>required,'FREE_DISK_PEER_AND_OS_MARGIN')
 require(level==1 and free_percent>=CFG['minimumMemoryFreePercent'],'MEMORY_PRESSURE_NOT_ADMITTED')
 require(client_rss<=CFG['clientRSSBackstopBytes'],'OWN_CLIENT_RSS_BACKSTOP')
 require(physical_bytes<=row['RAMCapBytes'],'OWN_PHYSICAL_FOOTPRINT_RAM_CAP')
 return row

def resource_sample(label,entry=False):
 global PROBE
 PROBE+=1;pfx='resource-%03d-%s'%(PROBE,label)
 observation_deadline=BUDGET.child_deadline(CFG['globalProcessObservationSeconds'])
 if COMMAND_DEADLINE_STACK:observation_deadline=min(observation_deadline,min(COMMAND_DEADLINE_STACK))
 for sweep in range(10):
  sweep_prefix=pfx+'-sweep%02d'%(sweep+1)
  try:
   return resource_sample_once(sweep_prefix,entry,observation_deadline)
  except OwnedScopeReobservationRequired as error:
   event={'at':owner.utc(),'status':('INCOMPLETE_PROVEN_OWNED_PREMETRIC_EXTINCTION' if str(error).startswith('PROVEN_OWNED_PREMETRIC_EXTINCTION_REQUIRES_FRESH_FULL_SCOPE:') else 'INCOMPLETE_SAME_BORN_OWNED_PG_TRANSITION'),
    'scopeSweep':sweep+1,'maximumFullScopeRestarts':9,'originalObservationSeconds':CFG['globalProcessObservationSeconds'],
    'sharedObservationDeadlineMonotonic':observation_deadline,'remainingSeconds':max(0,observation_deadline-time.monotonic()),
    'partialEvidencePrefix':sweep_prefix,'allMeasuredLowerBoundCapsEnforcedBeforeRestart':True,'aggregateRSSPolicy':CFG['aggregateRSSPolicy'],'aggregateRSSHardCapEnforced':False,
    'fullCurrentOwnershipRequiredForAnyRetry':True,'restartAvailable':sweep<9,'error':str(error),'nativeTestCredit':False}
   save(pfx+'-scope-transition-%02d.json'%(sweep+1),event)
   RECORD.setdefault('incompleteResourceObservations',[]).append(event)
   if sweep==9:raise
   observation_remaining(observation_deadline,CFG['globalProcessObservationSeconds'])
 require(False,'RESOURCE_OBSERVATION_DID_NOT_COMPLETE')
def monitor():
 global LAST_MONITOR
 if time.monotonic()-LAST_MONITOR<10:return
 LAST_MONITOR=time.monotonic();resource_sample('active')
def verified_original_runfile(original):
 require(digest(original)==CFG['originalRunfileSHA256'],'ORIGINAL_UNMODIFIED_BFT_RUNFILE_PIN')
 require('CHERRI_SOURCE_REPLACEMENT_DIAGNOSTICS' not in ENV,'DIAGNOSTICS_ABSENT_FROM_CONTROLLER_ENVIRONMENT')
 value=plistlib.loads(original.read_bytes());flags=[]
 cell_adapter.reject_plist_overrides(value)
 def visit(item,path):
  if isinstance(item,dict):
   if 'CHERRI_SOURCE_REPLACEMENT_DIAGNOSTICS' in item:flags.append(path)
   for key,child in item.items():visit(child,path+[key])
  elif isinstance(item,list):
   for index,child in enumerate(item):visit(child,path+[index])
 visit(value,[])
 require(not flags,'DIAGNOSTICS_ABSENT_FROM_ALL_ORIGINAL_PLIST_VALUES')
 RECORD.update(actualRuntimeXctestrun=str(original),rawBFTXctestrunSHA256=digest(original),rawBFTXctestrunOriginalUnmodified=True,diagnosticFlagEnabled=False,diagnosticFlagAbsentFromOriginalPlistAndControllerEnvironment=True)
 return original

def native():
 source_check('native-before');core_docs_check()
 be=Path(CFG['buildEvidencePath'])
 buildrec=json.loads((be/'phase-receipt.json').read_text())
 require(buildrec['status']=='PASS' and buildrec['source']==TARGET and not buildrec['changedInputs'],'CLOSED_BFT_REQUIRED')
 require(digest(be/'phase-receipt.json')==CFG['qualifiedBuildReceiptSHA256'],'EXACT_QUALIFIED_BUILD_RECEIPT')
 require(buildrec['selectedTests']==json.loads((CONTROL/'candidate-build11-cold02-a6320985-config.json').read_text())['selectedTests'] and len(set(METHODS))==len(METHODS)==CFG['testCount'] and all(x in buildrec['selectedTests'] for x in METHODS),'EXACT_BUILT_SELECTION_AND_DECLARED_SUBSET')
 require(digest(be/'source-pins.before.json')==buildrec['sourcePinsSHA256'],'BFT_SOURCE_MANIFEST')
 require(digest(be/'products.json')==buildrec['productsSHA256'],'BFT_PRODUCT_MANIFEST')
 sp=json.loads((be/'source-pins.before.json').read_text());pp=json.loads((be/'products.json').read_text())
 derived=Path(PLAN['derived']);original_runfile=Path(buildrec['xctestrun'])
 relative_runfile=original_runfile.relative_to(Path(buildrec['plan']['derived']))
 require(str(relative_runfile)==CFG['xctestrunRelativePath'],'ORIGINAL_RELATIVE_XCTESTRUN_LOCATION')
 runfile=derived/relative_runfile
 readiness_path=BASE/CFG['readinessReceipt'];readiness=json.loads(readiness_path.read_text())
 require(digest(readiness_path)==CFG['readinessReceiptSHA256'],'EXACT_ORIGINAL_OS_READINESS_RECEIPT')
 require(readiness['status']=='PASS' and readiness['source']==CFG['readinessProducerSource'] and readiness['simulator']==DEVICE and readiness['OSReadinessVerified'] and readiness['ownedDeviceShutdown'] and readiness['allStartedChildrenReaped'] and readiness['allOwnedProcessGroupsAbsent'],'CLOSED_OWNED_OS_READINESS_REQUIRED')
 RECORD.update(originalBuildXctestrunPath=str(original_runfile),restoredXctestrunPath=str(runfile),pathTranslationOnly=False,sameHostBFT=True,readinessReceiptSHA256=digest(readiness_path),readinessProducerSource=CFG['readinessProducerSource'],readinessIsOSOnly=True)
 require(all((SRC/n).is_file() and digest(SRC/n)==v for n,v in sp.items()),'BFT_INPUTS_CHANGED')
 require(all((derived/n).is_file() and digest(derived/n)==v for n,v in pp.items()),'BFT_PRODUCTS_CHANGED')
 require(digest(runfile)==buildrec['xctestrunSHA256'],'ORIGINAL_XCTESTRUN')
 raw_runfile=runfile;runfile=verified_original_runfile(raw_runfile)
 test_environment=cell_adapter.xcodebuild_environment(ENV,CELL)
 require(digest(BASE/CFG['simulatorOwnerReceipt'])==CFG['simulatorOwnerSHA256'],'ORIGINAL_DEVICE_OWNER_RECEIPT')
 device_owner=json.loads((BASE/CFG['simulatorOwnerReceipt']).read_text())
 require(device_owner['stdout'].strip()==DEVICE and device_owner['owner']==CFG['simulatorOriginalOwner'],'EXACT_ORIGINAL_OWNED_DEVICE')
 handoff_path=Path(CFG['simulatorCustodyHandoffReceipt']);handoff=json.loads(handoff_path.read_text())
 require(digest(handoff_path)==CFG['simulatorCustodyHandoffSHA256'],'EXACT_CURRENT_SIMULATOR_CUSTODY_HANDOFF')
 require(handoff['simulator']==DEVICE and handoff['previousOwner']==device_owner['owner'] and handoff['newOwner']==CFG['owner'] and handoff['run']==CFG['run'] and handoff['conversation']==CFG['conversation'] and handoff['source']==CFG['simulatorCustodyProducerSource'],'CURRENT_QA_ROLE_OWNS_EXACT_DEVICE')
 require(handoff['previousOwnerReceiptSHA256']==CFG['simulatorOwnerSHA256'] and handoff['OSReadinessReceiptSHA256']==CFG['readinessReceiptSHA256'] and handoff['previousStagesAndGroupsClosed'] and handoff['currentDeviceShutdown'] and not handoff['currentMatchingNativeProcesses'] and handoff['workspaceLockAvailable'],'CLOSED_PREDECESSOR_DEVICE_HANDOFF')
 RECORD['simulatorCustodyHandoffSHA256']=digest(handoff_path)
 RECORD['simulatorCustodyProducerSource']=CFG['simulatorCustodyProducerSource']
 device_plist=Path('/Users/m1/Library/Developer/CoreSimulator/Devices')/DEVICE/'device.plist'
 d=plistlib.loads(device_plist.read_bytes())
 require(d['name']==CFG['simulatorName'] and d['state']==1,'OWNED_SIMULATOR_MUST_BE_SHUTDOWN')
 RECORD['uiCellEvidence']=cell_adapter.empty_evidence(CELL)
 RECORD['uiCellEvidence']['device']=cell_adapter.observe_device(device_plist,CELL,save)
 warm_path=Path(CFG['warmInstalledAppReceipt']);warm=json.loads(warm_path.read_text())
 require(digest(warm_path)==CFG['warmInstalledAppReceiptSHA256'],'ORIGINAL2_WARM_INSTALLED_APP_RECEIPT')
 require(warm['simulator']==DEVICE and warm['source']==CFG['warmInstalledAppProducerSource'] and warm['bundleIdentifier']=='org.cherrilang.Cherri','EXACT_WARM_ORIGINAL2_DEVICE_SOURCE')
 installed=Path(warm['appPath'])
 require(installed.resolve().is_relative_to(device_plist.parent.resolve()) and len(warm['files'])==3,'WARM_APP_WITHIN_EXACT_OWNED_DEVICE')
 require(all(row['same'] and digest(installed/row['relativePath'])==row['installedSHA256']==row['originalBFTProductSHA256'] for row in warm['files']),'WARM_ORIGINAL_BFT_APP_AND_TEST_BINARY_UNCHANGED')
 RECORD['warmInstalledAppReceiptSHA256']=digest(warm_path)
 RECORD['warmInstalledAppProducerSource']=CFG['warmInstalledAppProducerSource']
 processes=text('device-owner-processes',['/bin/ps','-axo','pid=,args='])
 require(not any(DEVICE in x and '/xcodebuild ' in x for x in processes.splitlines()),'OWNED_DEVICE_HAS_ACTIVE_TEST')
 RECORD.update(buildReceiptSHA256=digest(be/'phase-receipt.json'),xctestrun=str(runfile),
  xctestrunOriginalSHA256=digest(raw_runfile),xctestrunModified=False,newDiagnosticCopyUsed=False,rebuild=False,
  perCaseTimeoutSeconds=CFG['testCaseSeconds'],aggregateTimeoutSeconds=CFG['testAggregateSeconds'])
 started=time.time();boot_attempted=False;testrow=None
 try:
  boot_attempted=True;RECORD['simulatorBootAttempted']=True
  run('boot',['/usr/bin/xcrun','simctl','boot',DEVICE],120)
  run('bootstatus',['/usr/bin/xcrun','simctl','bootstatus',DEVICE,'-b'],120)
  cell_adapter.prepare_appearance(run,CELL,RECORD['uiCellEvidence'])
  run('settle-owned-display',['/bin/sleep','30'],40,monitored=True)
  command=['/usr/bin/xcodebuild','-xctestrun',str(runfile),'-destination','platform=iOS Simulator,id='+DEVICE,
   '-destination-timeout','60','-parallel-testing-enabled','NO','-jobs','1','-resultBundlePath',str(EV/'Tests.xcresult'),
   '-collect-test-diagnostics','never','-test-timeouts-enabled','YES','-maximum-test-execution-time-allowance',str(CFG['testCaseSeconds'])]
  command+=['-only-testing:'+x for x in METHODS]+['test-without-building']
  RECORD['testRunnerEnvironmentRequest']={key:test_environment[key] for key in ('TEST_RUNNER_CHERRI_UI_LANGUAGE','TEST_RUNNER_CHERRI_UI_APPEARANCE')}
  testrow,_=run('xcodebuild',command,CFG['testAggregateSeconds'],check=False,monitored=True,environment=test_environment)
  RECORD.update(testPID=testrow['pid'],testsStartedAt=testrow['startedAt'],testExit=testrow['exitCode'])
  cell_adapter.finish_appearance(run,CELL,RECORD['uiCellEvidence'])
 except BaseException as error:
  RECORD['nativeControllerError']={'type':type(error).__name__,'message':str(error)}
 finally:
  if boot_attempted:
   with BUDGET.finalizing():
    if BUDGET.cancel_signal is None and not BUDGET.alarm_fired:
     try:run('final-screenshot',['/usr/bin/xcrun','simctl','io',DEVICE,'screenshot',str(EV/'final-screen.png')],30,check=False)
     except BaseException as error:RECORD['screenshotError']=str(error)
     try:
      row,data=run('data-container',['/usr/bin/xcrun','simctl','get_app_container',DEVICE,'org.cherrilang.Cherri','data'],20,check=False)
      if row['status']=='PASS':
       folder=Path(data.decode().strip())/'Library/Caches/CherriSourceSelectionTrace'
       traces=[x for x in folder.glob('trace-*.jsonl') if x.stat().st_mtime>=started] if folder.exists() else []
       out=EV/'source-selection-trace';out.mkdir(exist_ok=False);RECORD['sourceSelectionTraces']=[]
       for x in traces:
        raw=x.read_bytes();require(len(raw)<=131072,'ORIGINAL_TRACE_CAP')
        owner.original(out/x.name,raw);RECORD['sourceSelectionTraces'].append({'name':x.name,'bytes':len(raw),'sha256':hashlib.sha256(raw).hexdigest()})
     except BaseException as error:RECORD['traceCaptureError']=str(error)
    try:cell_adapter.restore_appearance(run,CELL,RECORD['uiCellEvidence'])
    except BaseException as error:RECORD['cellAppearanceRestoreError']=str(error)
    try:
     row,_=run('shutdown',['/usr/bin/xcrun','simctl','shutdown',DEVICE],45,check=False)
     RECORD['shutdownExit']=row['exitCode']
    except BaseException as error:RECORD['shutdownError']=str(error)
  RECORD['changedSource']=[n for n,v in sp.items() if not (SRC/n).is_file() or digest(SRC/n)!=v]
  RECORD['changedProducts']=[n for n,v in pp.items() if not (derived/n).is_file() or digest(derived/n)!=v]
  RECORD['xctestrunUnchanged']=digest(raw_runfile)==buildrec['xctestrunSHA256']==CFG['originalRunfileSHA256'] and runfile==raw_runfile
  RECORD['ownedDeviceShutdown']=plistlib.loads(device_plist.read_bytes())['state']==1
  RECORD['ownedPathAllocationAfterCleanup']={'observedAt':owner.utc(),'growthGuardTotalBytes':allocated(own_paths()),'independentPerRootAllocatedBytes':{str(p):allocated([p]) for p in own_paths()},'perRootValuesUseIndependentInodeSets':True}
 log=EV/'xcodebuild.stdout.original';err=EV/'xcodebuild.stderr.original'
 content=(log.read_text(errors='replace') if log.exists() else '')+'\n'+(err.read_text(errors='replace') if err.exists() else '')
 RECORD['outcomes']=[x for x in content.splitlines() if re.search(r'Test Case .* (passed|failed) ',x)]
 RECORD['catalogProofLines']=[x for x in content.splitlines() if '[CHERRI_RELEASE_CORE]' in x]
 RECORD['documentationProofLines']=[x for x in content.splitlines() if '[CHERRI_DOCS_RECEIPT]' in x or '[CHECKPOINT:D03_CURRENT_DOCS_SEARCH_VERIFIED]' in x]
 RECORD['errors']=[x for x in content.splitlines() if ': error:' in x or '** TEST ' in x][-30:]
 if (EV/'Tests.xcresult').exists() and BUDGET.cancel_signal is None and not BUDGET.alarm_fired:
  for name,args in [('summary',['/usr/bin/xcrun','xcresulttool','get','test-results','summary','--path',str(EV/'Tests.xcresult'),'--format','json']),('tests',['/usr/bin/xcrun','xcresulttool','get','test-results','tests','--path',str(EV/'Tests.xcresult'),'--format','json']),('attachments',['/usr/bin/xcrun','xcresulttool','export','attachments','--path',str(EV/'Tests.xcresult'),'--output-path',str(EV/'attachments')])]:
   try:run(name,args,60)
   except BaseException as error:RECORD.setdefault('exportErrors',[]).append({'name':name,'error':str(error)})
 RECORD['uiCellEvidence']['originalExports']=cell_adapter.index_exports(EV)
 outcomes=RECORD['outcomes']
 require(testrow is not None and testrow['status']=='PASS' and testrow['exitCode']==0,'ORIGINAL_NATIVE_PROCESS_FAILED')
 require(len(outcomes)==CFG['testCount'] and all(' passed ' in x for x in outcomes),'EXACT_OBSERVED_CASE_CARDINALITY')
 for name in METHODS:require(sum(name.split('/')[-1] in x for x in outcomes)==1,'EXACT_SELECTED_METHOD:'+name)
 require(not RECORD.get('nativeControllerError') and not RECORD['changedSource'] and not RECORD['changedProducts'] and RECORD['xctestrunUnchanged'],'NATIVE_INPUT_OR_CONTROLLER_FAILURE')
 require(RECORD['ownedDeviceShutdown'] and RECORD.get('shutdownExit')==0,'OWNED_DEVICE_NOT_CLOSED')
 require(not RECORD.get('cellAppearanceRestoreError') and (not RECORD['uiCellEvidence']['appearanceMutationAttempted'] or RECORD['uiCellEvidence']['appearanceRestored'] is True),'OWNED_APPEARANCE_NOT_CLOSED')
 RECORD.update(status='PASS',formalD03WorkflowCredit=False,physicalDeviceCredit=False)
 RECORD['uiCellEvidence']['executedSelectors']=list(METHODS)
try:
 with owner.WholeBudget(CFG['phaseWholeSeconds'][PHASE],cleanup_seconds=8,final_reserve=110 if PHASE=='test' else 20) as budget:
  BUDGET=budget
  require(os.uname().nodename==CFG['macHost'] and os.getuid()==501,'PINNED_MAC_HOST_UID')
  require(BASE.resolve()==BASE and CONTROL==BASE/'controls','EXACT_PRIVATE_NAMESPACE')
  require(digest(CONTROL/'native-ui-cell-a49175c8-config.json')=='REVIEW_REQUIRED_CELL_CONFIGURATION_SHA256','EXACT_REVIEWED_CANDIDATE_CONFIGURATION')
  require(digest(CONTROL/'native_ui_cell_a49175c8.py')=='65f2666dc89b793890c5095cbfc328d6d8e97824cc27ff332f80cddd17d7a3bc','EXACT_REVIEWED_UI_CELL_HELPER')
  cell_spec=importlib.util.spec_from_file_location('cherri_native_ui_cell',CONTROL/'native_ui_cell_a49175c8.py')
  cell_adapter=importlib.util.module_from_spec(cell_spec);cell_spec.loader.exec_module(cell_adapter)
  CELL=cell_adapter.validate_scope(CFG,METHODS,DEVICE)
  manager=text('bootstrap-managername',['/bin/launchctl','managername'],10).strip()
  manager_uid=text('bootstrap-manageruid',['/bin/launchctl','manageruid'],10).strip()
  RECORD['bootstrapContext']={'managerName':manager,'managerUID':manager_uid,'euid':os.geteuid()}
  require(manager==CFG['requiredBootstrapManager'] and manager_uid=='501' and os.geteuid()==501,'EXISTING_GUI501_BOOTSTRAP_REQUIRED')
  require(digest(CONTROL/'owned_source_process_mac_v3_earlyexit.py')==CFG['macOwnedProcessHelperSHA256'],'QUALIFIED_MAC_PROCESS_HELPER')
  require(CFG['memoryBudgetMetric']=='proc_pid_rusage_RUSAGE_INFO_V0_physical_footprint_bytes' and CFG['phaseForecasts'][PHASE]['RAMGiB']==4 and CFG['clientRSSBackstopBytes']==2*GIB and CFG['aggregateRSSBackstopBytes'] is None and CFG['aggregateRSSPolicy']=='report-only','QUALIFIED_FULL_OWNED_PHYSICAL_BUDGET')
  require(digest(CONTROL/'darwin_rusage_v0_metric.py')==CFG['physicalMetricHelperSHA256']=='3df51ea0d1ca9664a0a0cc1fee4a85f7dc660642ae2eadfa025ebf7ff5d0fc49','QUALIFIED_DARWIN_PHYSICAL_METRIC_HELPER')
  metric_spec=importlib.util.spec_from_file_location('cherri_darwin_rusage_v0',CONTROL/'darwin_rusage_v0_metric.py')
  PHYSICAL_METRIC=importlib.util.module_from_spec(metric_spec);metric_spec.loader.exec_module(PHYSICAL_METRIC)
  require(digest(CONTROL/'darwin_kinfo_topology.py')==CFG['topologyHelperSHA256']=='a9d1ed609ca2d6283a6d3c1b79ddeb555c7ac67d0220354a7c172b3d9540d63e','QUALIFIED_KINFO_TOPOLOGY_WRAPPER')
  require(digest(CONTROL/'darwin_kinfo_topology08')==CFG['topologyBinarySHA256']=='22e25534f79ca2990b22d508227f4721bcec6f1ffc7167f8022910211eb28929','QUALIFIED_KINFO_TOPOLOGY_BINARY')
  addition=CFG['topologyIdentityEvidenceAddition']
  require(CFG['topologyBinaryName']=='darwin_kinfo_topology08' and digest(Path(addition['sourcePath']))==addition['sourceSHA256']=='2310c9154f72cfc02ab81b1d6ac0c80f863a93a85b48e4f76e673d5b4ea0d19c','EXACT_ADDITIVE_KINFO_SOURCE')
  compile_path=Path(addition['compileReceipt']);compile_receipt=json.loads(compile_path.read_text())
  require(digest(compile_path)==addition['compileReceiptSHA256']=='73edab8d5bdf101d1d4b2dc246096aba3887741e93990a5e9d6c0009d6a75b40' and compile_receipt['status']=='PASS' and compile_receipt['collectorSHA256']==CFG['topologyBinarySHA256'] and compile_receipt['standaloneQualificationRun'] is False and all(x['cleanup']['noLiveGroupMembers'] and x['cleanup']['parentReaped'] for x in compile_receipt['processes']),'EXACT_CLOSED_TINY_COMPILE_NOT_NEW_QUALIFICATION')
  require(digest(Path(addition['baselineBinaryPath']))==addition['baselineBinarySHA256']=='e34a81b089f4f9d434941ea629435a8b73ae59d5438b9be7aa65bcda92b0bd62','ORIGINAL_QUALIFIED_BINARY_RETAINED')
  require(digest(CONTROL/'darwin_libproc_topology.py')==CFG['topologyLegacyHelperSHA256']=='ec7a1c6179e997beea5d25287f8a8e24ec89134961afa115ee40f91956ed7efb','EXACT_OWNED_IDENTITY_AND_PURE_SELECTION_HELPER')
  require(digest(Path(CFG['topologyQualificationReceipt']))==CFG['topologyQualificationReceiptSHA256']=='40582c9065edf8969f7543f2918dfa3f31d578e8985fbc692a38d00aa2c87e0d','ACTUAL_KINFO_QUALIFICATION_RECEIPT')
  topology_spec=importlib.util.spec_from_file_location('cherri_darwin_topology',CONTROL/'darwin_kinfo_topology.py')
  TOPOLOGY_METRIC=importlib.util.module_from_spec(topology_spec);topology_spec.loader.exec_module(TOPOLOGY_METRIC)
  TOPOLOGY_METRIC.configure_collector(CONTROL/'darwin_kinfo_topology08',CFG['topologyBinarySHA256'])
  transfer_path=Path(CFG['topologyControlTransferReceipt']);transfer=json.loads(transfer_path.read_text())
  require(digest(transfer_path)==CFG['topologyControlTransferSHA256']=='841ad4e8b8cfa8d4255e415a342f1e75b50eeef9b079d7945a51ceadb98ef795' and transfer['status']=='PASS_EXACT_CONTROL_TRANSFER' and transfer['producerHost']=='Mac1' and transfer['destinationHost']=='Mac2' and transfer['source']==CFG['topologyControlProducerSource'] and not transfer['newCompileOrQualificationRun'],'EXACT_MAC2_TOPOLOGY_CONTROL_TRANSFER')
  require(all(digest(Path(row['path']))==row['sha256'] for row in transfer['files']),'TRANSFERRED_CONTROLS_AND_ORIGINAL_RECEIPTS_UNCHANGED')
  sdk_headers=Path('/Applications/Xcode.app/Contents/Developer/Platforms/MacOSX.platform/Developer/SDKs/MacOSX.sdk/usr/include')
  require(all(digest(sdk_headers/name)==pin for name,pin in transfer['identicalInstalledSDKHeaderSHA256'].items()),'IDENTICAL_INSTALLED_SDK_METADATA_ABI_HEADERS')
  require(digest(CONTROL/'darwin_owned_rss.c')==CFG['samplerSourceSHA256'] and digest(CONTROL/'darwin-owned-rss')==CFG['samplerBinarySHA256'],'QUALIFIED_DARWIN_RSS_SAMPLER')
  peer=json.loads((CONTROL/('peer-'+CELL['shardID']+'.json')).read_text())
  require(peer.get('uiCell')==CELL and peer.get('buildReceiptSHA256')==CFG['qualifiedBuildReceiptSHA256'] and peer.get('rawBFTXctestrunSHA256')==CFG['originalRunfileSHA256'],'EXACT_SINGLE_CELL_AND_BFT_PEER_ADMISSION')
  require(peer.get('manualUIAndDeviceReviewSafe') is True and peer.get('uiCoordinationReference'),'CURRENT_COORDINATED_UI_ADMISSION_REQUIRED')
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
  qualify_closed_legacy_executions()
  require(all(x.get('workspace')!=str(SRC) for x in leases()),'OTHER_SOURCE_OR_CACHE_OWNER')
  BASELINE=allocated(own_paths())
  RECORD['ownedPathAllocationBaseline']={'observedAt':owner.utc(),'growthGuardBaselineBytes':BASELINE,'independentPerRootAllocatedBytes':{str(p):allocated([p]) for p in own_paths()},'perRootValuesUseIndependentInodeSets':True}
  resource_sample('entry',entry=True)
  require(not LEASE_PATH.exists(),'PHASE_LEASE_ALREADY_EXISTS')
  LEASE={'project':'Cherri P10R15','profile':'recovery-'+CFG['phaseEvidence'][PHASE],'workspace':str(SRC),
   'owner':CFG['owner'],'pid':os.getpid(),'state':'running','source':TARGET,'started_at':owner.utc(),
   'estimate_incremental_bytes':int(CFG['phaseForecasts'][PHASE]['incrementalDiskGiB']*GIB),
   'estimate_ram_bytes':int(CFG['phaseForecasts'][PHASE]['RAMGiB']*GIB)}
  with LEASE_PATH.open('x') as f:f.write(json.dumps(LEASE,indent=2)+'\n')
  native()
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
