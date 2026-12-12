#!/usr/bin/env python3
"""Exact integrated Cherri recovery app preparation/BFT in private source and mutable caches."""
from pathlib import Path
import os,sys,json,hashlib,datetime,time,shutil,stat,re,plistlib,traceback,fcntl,importlib.util
os.umask(0o077)
CONTROL=Path(__file__).resolve().parent
CFG=json.loads((CONTROL/'cold_dependency_prepare_2eac59ff-config-v2.json').read_text())
BASE=Path(CFG['base']);SRC=Path(CFG['sourcePath'])
PHASE=sys.argv[1] if len(sys.argv)==2 else ''
assert PHASE == 'prepare'
assert PHASE!='test' or not CFG.get('noNativeLaunch'),'This Mac1 candidate lane is authorized for build preparation; root owns native execution'
assert not CFG['preparedOnly'] and not CFG['CIHold'],'Source-only proposal has no launch admission'
assert CFG['executionAuthorized'] and CFG['sourceAcceptance'] and CFG['source']!=CFG['previousSource'],'Exact reviewed new source and phase entry required'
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
RECORD={'schema':'cherri-tamar-cold-native/1','phase':PHASE,'status':'PREPARING',
 'source':TARGET,'compilerSource':COMPILER,'coreReceiptSHA256':CFG['coreReceiptSHA256'],
 'owner':CFG['owner'],'run':CFG['run'],'conversation':CFG['conversation'],
 'startedAt':owner.utc(),'controllerPID':os.getpid(),'stages':[],
 'automaticCleanup':False,'noCoreProducer':True,'noSigning':True,
 'configurationSHA256':hashlib.sha256((CONTROL/'cold_dependency_prepare_2eac59ff-config-v2.json').read_bytes()).hexdigest(),
 'selectedTests':METHODS,'plan':PLAN}
LOCK=None;BUDGET=None;LEASE=None;PEER_GROWTH=0;BASELINE=0;PROBE=0;ACTIVE_PID=None;LAST_MONITOR=0
LEGACY_EXECUTION_EXCLUSIONS={}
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
 for top in paths:
  top=Path(top)
  if not top.exists():continue
  stack=[top]
  while stack:
   p=stack.pop();s=p.lstat();key=(s.st_dev,s.st_ino)
   if key in seen:continue
   seen.add(key);total+=s.st_blocks*512
   if stat.S_ISDIR(s.st_mode):
    with os.scandir(p) as rows:stack.extend(Path(x.path) for x in rows)
 return total
def own_paths():
 return [BASE,CONTROL,Path(CFG['evidenceRoot']),Path(PLAN['derived']),Path(PLAN['sources']),Path(PLAN['packages'])]
def write_lease():
 if LEASE is not None:LEASE_PATH.write_text(json.dumps(LEASE,indent=2)+'\n')
def alive(pid):
 if not isinstance(pid,int) or pid<=0:return False
 try:os.kill(pid,0);return True
 except ProcessLookupError:return False
 except PermissionError:return True
LEGACY_QUALIFIED=False
LEGACY_PROOF=Path("/Users/m1/builds/cherri-full-recovery-499714d0/shortcuts-legacy-orphan-review01/root-closure-review.json")
LEGACY_LEASE=Path("/Users/m1/.local/state/mac-storage/leases/2085ac0ed0527a02e0eb4736.json")
def qualify_legacy_resource():
 global LEGACY_QUALIFIED
 require(digest(LEGACY_PROOF)=="c13e1ad13a68652d71d54561ece4413925cbaae8a06ed43350e14de38ef031cd","ROOT_ORIGINAL_LEGACY_CLOSURE")
 proof=json.loads(LEGACY_PROOF.read_text())
 require(proof["status"]=="CLOSED_PHYSICAL_ATTEMPT_RESOURCES_ONLY" and proof["productAcceptanceGranted"] is False,"RESOURCE_ONLY_LEGACY_CLOSURE")
 require(digest(LEGACY_LEASE)=="a2dca441e93a301dc03b2151da58c1fc33997f6f6df47eddbbe10aa9adebb7e0","UNCHANGED_LEGACY_RECORD")
 scope=proof["physicalClosure"]["scopedTokens"]
 ps=text("legacy-resource-process-recheck",["/bin/ps","-axo","pid=,args="],15)
 files=text("legacy-resource-files-recheck",["/usr/sbin/lsof","-nP","-Fpcn"],25)
 require(not any(any(t in line for t in scope) for line in ps.splitlines()),"LEGACY_PATH_PROCESS_RETURNED")
 require(not any(any(t in line for t in scope) for line in files.splitlines()),"LEGACY_PATH_HANDLE_RETURNED")
 require(not any(alive(p) for p in (81265,81267,81343)),"LEGACY_PID_RETURNED")
 with Path(proof["physicalClosure"]["workspaceLock"]).open("a") as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
  fcntl.flock(lock,fcntl.LOCK_UN)
 LEGACY_QUALIFIED=True
 RECORD["legacyResourceQualification"]={"rootProofSHA256":digest(LEGACY_PROOF),"leaseSHA256":digest(LEGACY_LEASE),"excludedBytes":2147483648,"at":owner.utc(),"productCredit":False,"registryModified":False}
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
def stage():
 require(SRC.is_dir() and not (SRC/'.git').exists(),'FRESH_OWNED_SOURCE_REQUIRED')
 bundle=CONTROL/'source.bundle'
 require(bundle.stat().st_size==CFG['sourceBundleBytes'] and digest(bundle)==CFG['sourceBundleSHA256'],'INCREMENTAL_GIT_BUNDLE_PIN')
 # Bootstrap prerequisites through Git transport into ordinary owned storage.
 # The only pre-existing file is the exact resolved lock used for cache planning.
 run('git-init',['/usr/bin/git','init',str(SRC)],30)
 run('fetch-prerequisite',['/usr/bin/git','-C',str(SRC),'fetch','--no-tags',CFG['coreSourcePath'],COMPILER],120,monitored=True)
 run('verify-bundle',['/usr/bin/git','-C',str(SRC),'bundle','verify',str(bundle)],30)
 run('fetch-candidate',['/usr/bin/git','-C',str(SRC),'fetch',str(bundle),CFG['bundleRef']],90,monitored=True)
 run('checkout',['/usr/bin/git','-C',str(SRC),'checkout','--detach',TARGET],90,monitored=True)
 source_check('staged-before-core')
 core=json.loads((CONTROL/'core-receipt.original.json').read_text())
 require(core['status']=='PASS' and core['source']==COMPILER,'QUALIFIED_CORE_PRODUCER')
 for name,row in core['outputs'].items():
  origin=Path(CFG['coreSourcePath'])/name;dest=SRC/name
  require(digest(origin)==row['sha256'],'CORE_SOURCE_PIN:'+name)
  require(not dest.exists(),'FRESH_CORE_DESTINATION')
  dest.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(origin,dest)
 for name,rel,key in [('documentation-index.json','ios/CherriApp/Resources/Documentation/documentation-index.json','documentationIndexSHA256'),('documentation-receipt.json','ios/.build/documentation-receipt.json','documentationReceiptSHA256')]:
  require(digest(CONTROL/name)==CFG[key],'ORIGINAL_DOCUMENTATION_INPUT')
  dest=SRC/rel;require(not dest.exists(),'FRESH_DOCUMENTATION_DESTINATION')
  dest.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(CONTROL/name,dest)
 core_docs_check()
 run('verify-docs',[PY,str(SRC/'ios/scripts/build_documentation_index.py'),'--verify-output','--manifest',str(SRC/'skills/cherri-shortcuts/compatibility-manifest.json'),'--receipt',str(SRC/'ios/.build/documentation-receipt.json'),'--output',str(SRC/'ios/CherriApp/Resources/Documentation/documentation-index.json')],90)
 run('verify-provider',[PY,str(SRC/'ios/scripts/build_actions_provider_catalog.py'),'--verify-output','--output',str(SRC/'ios/CherriApp/Resources/Actions/actions-provider-catalog.json')],90)
 run('xcodegen',['/opt/homebrew/bin/xcodegen','generate'],90,cwd=SRC/'ios')
 lock=SRC/'ios/Cherri.xcodeproj/project.xcworkspace/xcshareddata/swiftpm/Package.resolved'
 require(digest(lock)==CFG['packageLockSHA256'],'QUALIFIED_PACKAGE_LOCK')
 actual=json.loads(text('managed-plan',['/Users/m1/.local/bin/mac-storage','plan','--workspace',str(SRC),'--project',PLAN['project'],'--profile',PLAN['profile'],'--dependency-file',str(lock)]))
 require(actual==CFG['managedPlan'],'EXACT_MANAGED_PLAN')
 require(all(not Path(PLAN[x]).exists() for x in ('derived','sources')),'FRESH_MUTABLE_CACHES')
 save('managed-plan.original.json',actual)
 source_check('staged');core_docs_check()
 RECORD.update(status='PASS',ordinarySource=True,noAlternates=True,CoreProducerStarted=False,reusedVerifiedCore=True)

def advance():
 require(git('advance-old-head','rev-parse','HEAD').strip()==CFG['previousSource'],'EXACT_PREVIOUS_CLEAN_SOURCE')
 require(git('advance-old-status','status','--porcelain=v1','--untracked-files=no')=='','PREVIOUS_SOURCE_DIRTY')
 require((SRC/'.git').is_dir() and not (SRC/'.git/objects/info/alternates').exists(),'ORDINARY_NO_ALTERNATES_SOURCE')
 require(all(not Path(p).exists() and not Path(p).is_symlink() for p in CFG['absentHistoricalCacheRoots']),'CONFIRMED_COLD_CACHE_ABSENCE_REQUIRED')
 require(all(not Path(PLAN[k]).exists() and not Path(PLAN[k]).is_symlink() for k in ('derived','sources','packages')),'FRESH_PRIVATE_COLD_OUTPUTS_REQUIRED')
 require(all(Path(PLAN[k]).is_relative_to(Path(CFG['executionNamespace'])) for k in ('derived','sources','packages')),'OWNED_COLD_CACHE_NAMESPACE')
 previous=Path(CFG['previousBuildReceiptPath'])
 require(digest(previous)==CFG['previousQualifiedBFTReceiptSHA256'],'EXACT_HISTORICAL_BFT14_RECEIPT')
 prior=json.loads(previous.read_text())
 require(prior['status']=='PASS' and prior['source']==CFG['previousSource'],'HISTORICAL_BFT14_SOURCE_PASS')
 manifest=Path(CFG['previousBuildProductsManifestPath'])
 require(digest(manifest)==CFG['previousBuildProductsManifestSHA256'],'EXACT_HISTORICAL_BFT14_MANIFEST')
 products=json.loads(manifest.read_text())
 require(len(products)==109 and all(name.startswith('Build/Products/') for name in products),'EXACT_HISTORICAL_BFT14_PRODUCT_RECORD')
 save('historical-custody-reference.json',{'source':CFG['previousSource'],'receiptPath':str(previous),'receiptSHA256':digest(previous),'manifestPath':str(manifest),'manifestSHA256':digest(manifest),'originalProductsReused':False,'historicalCacheRootsAbsent':CFG['absentHistoricalCacheRoots'],'noDeletion':True})
 doc_origin=CONTROL/'documentation-receipt.json';doc_dest=SRC/'ios/.build/documentation-receipt.json'
 require(doc_origin.stat().st_size==251 and digest(doc_origin)==CFG['documentationReceiptSHA256'],'EXACT_ORIGINAL_DOCUMENTATION_RECEIPT_INPUT')
 require(doc_dest.resolve().is_relative_to(SRC),'OWNED_DOCUMENTATION_DESTINATION')
 require(not doc_dest.exists(),'CREATE_ONLY_DOCUMENTATION_RECEIPT_DESTINATION')
 doc_dest.parent.mkdir(parents=True,exist_ok=True)
 with doc_dest.open('xb') as out:out.write(doc_origin.read_bytes())
 require(digest(doc_dest)==CFG['documentationReceiptSHA256'],'EXACT_RESTORED_DOCUMENTATION_RECEIPT')
 save('original-documentation-restore.json',{'sourcePath':str(doc_origin),'destinationPath':str(doc_dest),'bytes':251,'sha256':digest(doc_dest),'originalBytesOnly':True,'regenerated':False})
 core_docs_check()
 bundle=CONTROL/CFG['sourceBundleName']
 require(bundle.stat().st_size==CFG['sourceBundleBytes'] and digest(bundle)==CFG['sourceBundleSHA256'],'EXACT_REVIEWED_SOURCE_BUNDLE')
 run('advance-bundle-verify',['/usr/bin/git','-C',str(SRC),'bundle','verify',str(bundle)],30)
 require(git('advance-bundle-heads','bundle','list-heads',str(bundle)).splitlines()==[TARGET+' '+CFG['bundleRef']],'EXACT_BUNDLE_HEAD')
 run('advance-fetch',['/usr/bin/git','-C',str(SRC),'fetch','--no-tags',str(bundle),CFG['bundleRef']],60,monitored=True)
 run('advance-ancestry',['/usr/bin/git','-C',str(SRC),'merge-base','--is-ancestor',CFG['previousSource'],TARGET],30)
 require(git('advance-commits','rev-list','--reverse',CFG['previousSource']+'..'+TARGET).splitlines()==CFG['sourceAdvanceCommits'],'EXACT_REVIEWED_INTEGRATION_COMMITS')
 require(git('advance-changed','diff','--name-only',CFG['previousSource'],TARGET).splitlines()==CFG['sourceAdvanceAllowedChanges'],'ONLY_REVIEWED_SOURCE_FILES')
 require(CFG['sourceAdvanceAllowedChanges']==['ios/CherriApp/Editor/CherriSourceEditorSession.swift','ios/CherriUITests/NativeSelectionCatalogUITests.swift','ios/CherriUITests/NativeSourceParameterUITests.swift','ios/CherriUITests/NativeWorkspaceLayoutUITests.swift','ios/DependencyPatches/CodeEditorView/README.md','ios/DependencyPatches/CodeEditorView/generated-closers.json'],'EXACT_ROOT_REVIEWED_SIX_SOURCE_PATHS')
 project=SRC/'ios/Cherri.xcodeproj/project.pbxproj';project_before=digest(project)
 require(project_before==CFG['existingProjectSHA256'],'EXISTING_ORIGINAL_GENERATED_PROJECT')
 run('advance-checkout',['/usr/bin/git','-C',str(SRC),'checkout','--detach',TARGET],60,monitored=True)
 source_check('advanced');core_docs_check()
 require(digest(project)==project_before,'NO_PROJECT_REGENERATION')
 require(digest(SRC/'ios/Cherri.xcodeproj/project.xcworkspace/xcshareddata/swiftpm/Package.resolved')==CFG['packageLockSHA256'],'UNCHANGED_DEPENDENCY_LOCK')
 RECORD.update(status='PASS',dependencyCarryForward=False,originalProductsReused=False,coldDependencyPreparationRequired=True,originalDependenciesUnchanged=False,CoreProducerStarted=False,sourceCompilerInputsMatchCore08=True,generatedProjectSHA256=digest(project),historicalCustodyReferenceSHA256=digest(EV/'historical-custody-reference.json'),documentationRestoreReceiptSHA256=digest(EV/'original-documentation-restore.json'))


def restore():
 prior=Path(CFG['evidenceRoot'])/'cold-source-restore01/phase-receipt.json'
 require(digest(prior)=='f5eadeb23c458d232c2a3e1586823953edf077f7c8167ea0182dc7f2a3875436','ORIGINAL_FAILED_RESTORE_RETAINED')
 previous=json.loads(prior.read_text())
 require(previous['error']['message']=='SEVEN_ORIGINAL_CORE_FILES' and previous['allStartedChildrenReaped'] and previous['allOwnedProcessGroupsAbsent'],'CLOSED_PRIOR_RESTORE')
 source_check('continuation-before-core')
 import tarfile
 archive=BASE/'transport/core08-67a6cf7a.tar'
 require(archive.stat().st_size==156970496 and digest(archive)=='2ff9f50059cc5d0f3aa0c676993550aa17823431feb741e29f421bd564fccaa8','ORIGINAL_CORE_TRANSPORT_ARCHIVE')
 core=json.loads((CONTROL/'core-receipt.original.json').read_text())
 restored=[]
 with tarfile.open(archive) as t:
  require(hashlib.sha256(t.extractfile('evidence/core08-67a6cf7a/phase-receipt.json').read()).hexdigest()==CFG['coreReceiptSHA256'],'ARCHIVED_PRODUCER_RECEIPT')
  for name,row in core['outputs'].items():
   dest=SRC/name
   if dest.exists():require(digest(dest)==row['sha256'],'EXISTING_CORE_PIN')
   else:
    require(name.endswith('/libCherriCore.a'),'ONLY_TWO_MISSING_ORIGINAL_STATIC_LIBRARIES')
    member=t.getmember('source/'+name);require(member.isfile(),'REGULAR_CORE_MEMBER')
    data=t.extractfile(member).read();require(hashlib.sha256(data).hexdigest()==row['sha256'],'ORIGINAL_CORE_PAYLOAD_PIN')
    with dest.open('xb') as f:f.write(data)
    require(digest(dest)==row['sha256'],'RESTORED_CORE_PIN')
    restored.append({'path':name,'bytes':len(data),'sha256':row['sha256']})
 require(len(restored)==2,'EXACT_MISSING_TWO_CORE_LIBRARIES_RESTORED')
 RECORD['restoredCoreFiles']=restored
 source_check('restored');core_docs_check()
 run('xcodegen11',['/opt/homebrew/bin/xcodegen','generate'],90,cwd=SRC/'ios',monitored=True)
 lock=SRC/'ios/Cherri.xcodeproj/project.xcworkspace/xcshareddata/swiftpm/Package.resolved'
 require(digest(lock)==CFG['packageLockSHA256'],'UNCHANGED_DEPENDENCY_LOCK')
 actual=json.loads(text('managed-plan',['/Users/m1/.local/bin/mac-storage','plan','--workspace',str(SRC),'--project',PLAN['project'],'--profile',PLAN['profile'],'--dependency-file',str(lock)]))
 require(actual==CFG['managedPlan'],'EXACT_MANAGED_PLAN')
 require(all(not Path(PLAN[x]).exists() for x in ('derived','sources','packages')),'CONFIRMED_COLD_BUILD_CACHES')
 save('managed-plan.original.json',actual)
 RECORD.update(status='PASS',restoredOriginalDocumentation=True,CoreProducerStarted=False,sourceCompilerInputsMatchCore08=True,generatedProjectSHA256=digest(SRC/'ios/Cherri.xcodeproj/project.pbxproj'))

def prepare():
 staged_path=Path(CFG['evidenceRoot'])/CFG['phaseEvidence']['advance']/'phase-receipt.json'
 require(digest(staged_path)==CFG['completedSourceAdvanceReceiptSHA256'],'EXACT_CLOSED_SOURCE_ADVANCE_RECEIPT')
 staged=json.loads(staged_path.read_text())
 require(staged['status']=='PASS' and staged['source']==TARGET and staged['coldDependencyPreparationRequired'] is True,'CLOSED_SOURCE_STAGE')
 RECORD['sourceAdvanceReceiptSHA256']=digest(staged_path)
 source_check('prepare-before');core_docs_check()
 lock=SRC/'ios/Cherri.xcodeproj/project.xcworkspace/xcshareddata/swiftpm/Package.resolved'
 require(digest(lock)==CFG['packageLockSHA256'],'PINNED_RESOLVED_INPUT')
 require(not Path(PLAN['sources']).exists(),'FRESH_ISOLATED_MUTABLE_SPM_SOURCES')
 require(Path(CFG['nativePresentationSource']).is_dir(),'EXACT_SHARED_PRESENTATION_SOURCE_REQUIRED')
 run('native-presentation-prepare',[PY,'-I','-B',str(SRC/'ios/scripts/build_native_shortcut_presentation.py'),'prepare','--shared-source',CFG['nativePresentationSource']],210,monitored=True)
 run('package-resolution',['/usr/bin/xcodebuild','-project',str(SRC/'ios/Cherri.xcodeproj'),'-scheme','Cherri','-resolvePackageDependencies','-clonedSourcePackagesDirPath',PLAN['sources'],'-packageCachePath',PLAN['packages'],'-disableAutomaticPackageResolution','-skipPackageUpdates','-onlyUsePackageVersionsFromResolvedFile'],480,monitored=True)
 require(digest(lock)==CFG['packageLockSHA256'],'RESOLVED_DEPENDENCY_PINS_CHANGED')
 run('editor-adapter',[PY,str(SRC/'ios/scripts/prepare_editor_dependency.py'),'--checkouts',str(Path(PLAN['sources'])/'checkouts'),'--receipt',str(EV/'editor-dependency-receipt.json')],60)
 run('shortcuts-adapter',[PY,str(SRC/'ios/scripts/prepare_shortcuts_dependency.py'),'--checkouts',str(Path(PLAN['sources'])/'checkouts'),'--receipt',str(EV/'shortcuts-dependency-receipt.json')],60)
 core_docs_check();source_check('prepare-after')
 RECORD.update(status='PASS',packageLockSHA256=digest(lock),nativePresentationLockSHA256=CFG['nativePresentationLockSHA256'],isolatedMutableSources=True,compatibleDownloadCacheReused=False)

def source_pins():
 paths=git('tracked-app-inputs','ls-files','-z','ios/CherriApp','ios/CherriBridge','ios/CherriTests',
  'ios/CherriUITests','ios/TestSupport','ios/TestFixtures','ios/scripts','ios/project.yml',
  'ios/DependencyPatches','skills/cherri-shortcuts/compatibility-manifest.json',
  'tools/ci/distinct_functions/owned_source_process.py').split('\0')
 paths=[p for p in paths if p]
 paths+=['ios/CherriApp/Resources/Documentation/documentation-index.json','ios/.build/documentation-receipt.json',
  'ios/Cherri.xcodeproj/project.pbxproj','ios/Cherri.xcodeproj/project.xcworkspace/xcshareddata/swiftpm/Package.resolved']
 paths+=list(core_docs_check())
 return {name:digest(SRC/name) for name in sorted(set(paths))}
def build():
 prep_path=Path(CFG['evidenceRoot'])/CFG['phaseEvidence']['prepare']/'phase-receipt.json'
 prep=json.loads(prep_path.read_text())
 require(prep['status']=='PASS' and prep['source']==TARGET,'CLOSED_CURRENT_EXACT_COLD_DEPENDENCY_PREPARATION')
 require(prep['packageLockSHA256']==CFG['packageLockSHA256'] and prep['nativePresentationLockSHA256']==CFG['nativePresentationLockSHA256'],'ORIGINAL_DEPENDENCY_PINS_RESTORED')
 RECORD['coldDependencyPreparationReceiptSHA256']=digest(prep_path)
 source_check('build-before')
 for name,script in [('editor','prepare_editor_dependency.py'),('shortcuts','prepare_shortcuts_dependency.py')]:
  run(name+'-adapter-check-before',[PY,str(SRC/'ios/scripts'/script),'--checkouts',str(Path(PLAN['sources'])/'checkouts'),'--check-only','--receipt',str(EV/(name+'-dependency-check-before.json'))],60)
 pins=source_pins()
 save('source-pins.before.json',pins);RECORD['sourcePinsSHA256']=digest(EV/'source-pins.before.json')
 require(digest(SRC/'ios/Cherri.xcodeproj/project.xcworkspace/xcshareddata/swiftpm/Package.resolved')==CFG['packageLockSHA256'],'DEPENDENCY_LOCK_PIN')
 command=['/usr/bin/xcodebuild','-project',str(SRC/'ios/Cherri.xcodeproj'),'-scheme','Cherri','-configuration','Debug',
  '-destination',CFG['buildDestination'],'ARCHS='+CFG['buildArchitecture'],'-jobs','2','-disableAutomaticPackageResolution','-skipPackageUpdates',
  'CODE_SIGNING_ALLOWED=NO','COMPILER_INDEX_STORE_ENABLE=NO']
 command+=['-only-testing:'+x for x in METHODS]+['build-for-testing','-derivedDataPath',PLAN['derived'],
  '-clonedSourcePackagesDirPath',PLAN['sources'],'-packageCachePath',PLAN['packages']]
 row,_=run('build',command,1800,cwd=SRC,check=False,monitored=True)
 RECORD['actualBuildPID']=row['pid'];RECORD['actualBuildStartedAt']=row['startedAt'];RECORD['buildExit']=row['exitCode']
 changed=[name for name,pin in pins.items() if not (SRC/name).is_file() or digest(SRC/name)!=pin]
 derived=Path(PLAN['derived'])
 products={str(p.relative_to(derived)):digest(p) for p in sorted((derived/'Build/Products').rglob('*')) if p.is_file()}
 save('products.json',products)
 RECORD.update(changedInputs=changed,productsSHA256=digest(EV/'products.json'),productFiles=len(products))
 require(row['status']=='PASS' and not changed,'ORIGINAL_BFT_OR_INPUT_PIN_FAILED')
 runs=list((derived/'Build/Products').glob('Cherri_iphonesimulator27.0-arm64.xctestrun'))
 require(len(runs)==1,'ONE_ORIGINAL_XCTESTRUN')
 source_check('build-after');core_docs_check()
 for name,script in [('editor','prepare_editor_dependency.py'),('shortcuts','prepare_shortcuts_dependency.py')]:
  run(name+'-adapter-check-after',[PY,str(SRC/'ios/scripts'/script),'--checkouts',str(Path(PLAN['sources'])/'checkouts'),'--check-only','--receipt',str(EV/(name+'-dependency-check-after.json'))],60)
 RECORD.update(status='PASS',xctestrun=str(runs[0]),xctestrunSHA256=digest(runs[0]))
def native():
 be=BASE/'evidence'/CFG['phaseEvidence']['build']
 buildrec=json.loads((be/'phase-receipt.json').read_text())
 require(buildrec['status']=='PASS' and buildrec['source']==TARGET and not buildrec['changedInputs'],'CLOSED_BFT_REQUIRED')
 require(buildrec['selectedTests']==METHODS and len(METHODS)==CFG['testCount'],'EXACT_SELECTED_CASES')
 require(digest(be/'source-pins.before.json')==buildrec['sourcePinsSHA256'],'BFT_SOURCE_MANIFEST')
 require(digest(be/'products.json')==buildrec['productsSHA256'],'BFT_PRODUCT_MANIFEST')
 sp=json.loads((be/'source-pins.before.json').read_text());pp=json.loads((be/'products.json').read_text())
 derived=Path(PLAN['derived']);runfile=Path(buildrec['xctestrun'])
 require(all((SRC/n).is_file() and digest(SRC/n)==v for n,v in sp.items()),'BFT_INPUTS_CHANGED')
 require(all((derived/n).is_file() and digest(derived/n)==v for n,v in pp.items()),'BFT_PRODUCTS_CHANGED')
 require(digest(runfile)==buildrec['xctestrunSHA256'],'ORIGINAL_XCTESTRUN')
 require(digest(CONTROL/'simulator-owner.original.json')==CFG['simulatorOwnerSHA256'],'ORIGINAL_DEVICE_OWNER_RECEIPT')
 device_owner=json.loads((CONTROL/'simulator-owner.original.json').read_text())
 require(device_owner['stdout'].strip()==DEVICE and device_owner['owner']==CFG['owner'],'EXACT_OWNED_DEVICE')
 device_plist=Path('/Users/m1/Library/Developer/CoreSimulator/Devices')/DEVICE/'device.plist'
 d=plistlib.loads(device_plist.read_bytes())
 require(d['name']==CFG['simulatorName'] and d['state']==1,'OWNED_SIMULATOR_MUST_BE_SHUTDOWN')
 processes=text('device-owner-processes',['/bin/ps','-axo','pid=,args='])
 require(not any(DEVICE in x and '/xcodebuild ' in x for x in processes.splitlines()),'OWNED_DEVICE_HAS_ACTIVE_TEST')
 RECORD.update(buildReceiptSHA256=digest(be/'phase-receipt.json'),xctestrun=str(runfile),
  xctestrunOriginalSHA256=digest(runfile),xctestrunModified=False,rebuild=False,
  perCaseTimeoutSeconds=CFG['testCaseSeconds'],aggregateTimeoutSeconds=CFG['testAggregateSeconds'])
 started=time.time();boot_attempted=False;testrow=None
 try:
  boot_attempted=True;RECORD['simulatorBootAttempted']=True
  run('boot',['/usr/bin/xcrun','simctl','boot',DEVICE],120)
  run('bootstatus',['/usr/bin/xcrun','simctl','bootstatus',DEVICE,'-b'],120)
  command=['/usr/bin/xcodebuild','-xctestrun',str(runfile),'-destination','platform=iOS Simulator,id='+DEVICE,
   '-destination-timeout','60','-parallel-testing-enabled','NO','-jobs','1','-resultBundlePath',str(EV/'Tests.xcresult'),
   '-collect-test-diagnostics','never','-test-timeouts-enabled','YES','-maximum-test-execution-time-allowance',str(CFG['testCaseSeconds'])]
  command+=['-only-testing:'+x for x in METHODS]+['test-without-building']
  testrow,_=run('xcodebuild',command,CFG['testAggregateSeconds'],check=False,monitored=True)
  RECORD.update(testPID=testrow['pid'],testsStartedAt=testrow['startedAt'],testExit=testrow['exitCode'])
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
    try:
     row,_=run('shutdown',['/usr/bin/xcrun','simctl','shutdown',DEVICE],45,check=False)
     RECORD['shutdownExit']=row['exitCode']
    except BaseException as error:RECORD['shutdownError']=str(error)
  RECORD['changedSource']=[n for n,v in sp.items() if not (SRC/n).is_file() or digest(SRC/n)!=v]
  RECORD['changedProducts']=[n for n,v in pp.items() if not (derived/n).is_file() or digest(derived/n)!=v]
  RECORD['xctestrunUnchanged']=digest(runfile)==buildrec['xctestrunSHA256']
  RECORD['ownedDeviceShutdown']=plistlib.loads(device_plist.read_bytes())['state']==1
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
 outcomes=RECORD['outcomes']
 require(testrow is not None and testrow['status']=='PASS' and testrow['exitCode']==0,'ORIGINAL_NATIVE_PROCESS_FAILED')
 require(len(outcomes)==CFG['testCount'] and all(' passed ' in x for x in outcomes),'EXACT_OBSERVED_CASE_CARDINALITY')
 for name in METHODS:require(sum(name.split('/')[-1] in x for x in outcomes)==1,'EXACT_SELECTED_METHOD:'+name)
 require(not RECORD.get('nativeControllerError') and not RECORD['changedSource'] and not RECORD['changedProducts'] and RECORD['xctestrunUnchanged'],'NATIVE_INPUT_OR_CONTROLLER_FAILURE')
 require(RECORD['ownedDeviceShutdown'] and RECORD.get('shutdownExit')==0,'OWNED_DEVICE_NOT_CLOSED')
 RECORD.update(status='PASS',formalD03WorkflowCredit=False,physicalDeviceCredit=False,collectionCaseReplayed=False)
try:
 with owner.WholeBudget(CFG['phaseWholeSeconds'][PHASE],cleanup_seconds=8,final_reserve=110 if PHASE=='test' else 20) as budget:
  BUDGET=budget
  require(os.uname().nodename==CFG['macHost'] and os.getuid()==501,'PINNED_MAC_HOST_UID')
  require(BASE.resolve()==BASE and SRC==BASE/'source' and CONTROL==Path(CFG['controlPath']) and CONTROL.resolve()==CONTROL and CONTROL.is_relative_to(Path(CFG['executionNamespace'])),'EXACT_PRIVATE_NAMESPACE')
  require(digest(CONTROL/'cold_dependency_prepare_2eac59ff-config-v2.json')=='9005d2de72271ad5cd38367d2ee2b3966f145699bb54d0343b29c9a8779d9191','EXACT_REVIEWED_CANDIDATE_CONFIGURATION')
  manager=text('bootstrap-managername',['/bin/launchctl','managername'],10).strip()
  manager_uid=text('bootstrap-manageruid',['/bin/launchctl','manageruid'],10).strip()
  RECORD['bootstrapContext']={'managerName':manager,'managerUID':manager_uid,'euid':os.geteuid()}
  require(manager==CFG['requiredBootstrapManager'] and manager_uid=='501' and os.geteuid()==501,'EXISTING_GUI501_BOOTSTRAP_REQUIRED')
  require(digest(CONTROL/'owned_source_process_mac_v3_earlyexit.py')==CFG['macOwnedProcessHelperSHA256'],'QUALIFIED_MAC_PROCESS_HELPER')
  require(digest(CONTROL/'darwin_owned_rss.c')==CFG['samplerSourceSHA256'] and digest(CONTROL/'darwin-owned-rss')==CFG['samplerBinarySHA256'],'QUALIFIED_DARWIN_RSS_SAMPLER')
  peer=json.loads((CONTROL/('peer-cold-2eac59ff-'+PHASE+'.json')).read_text())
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
  resource_sample('entry',entry=True)
  require(not LEASE_PATH.exists(),'PHASE_LEASE_ALREADY_EXISTS')
  LEASE={'project':'Cherri P10R15','profile':'recovery-'+CFG['phaseEvidence'][PHASE],'workspace':str(SRC),
   'owner':CFG['owner'],'pid':os.getpid(),'state':'running','source':TARGET,'started_at':owner.utc(),
   'estimate_incremental_bytes':int(CFG['phaseForecasts'][PHASE]['incrementalDiskGiB']*GIB),
   'estimate_ram_bytes':int(CFG['phaseForecasts'][PHASE]['RAMGiB']*GIB)}
  with LEASE_PATH.open('x') as f:f.write(json.dumps(LEASE,indent=2)+'\n')
  {'advance':advance,'prepare':prepare,'build':build}[PHASE]()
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
