#!/usr/bin/env python3
"""A single bounded original-graph replay, with a source-pinned Python overlay."""
from pathlib import Path, PurePosixPath
import collections, hashlib, json, os, platform, stat, sys, time, zipfile
import owned_source_process as h
CONTROL=Path(__file__).resolve().parent
SOURCE=CONTROL.parents[2]
B=Path(os.environ['RUNNER_TEMP'])/'cherri-cache-presence-model-only-7d16b28'
R=B/'inputs'
M=json.loads((CONTROL/'manifest.original.json').read_bytes())
P=json.loads((CONTROL/'profile.original.json').read_bytes())

def sha(raw):return hashlib.sha256(raw).hexdigest()
def require(ok,label):
 if not ok:raise AssertionError(label)
def free(path):
 row=os.statvfs(path);return row.f_bavail*row.f_frsize
def capacity(initial=False):
 mem=dict(line.split(':',1) for line in Path('/proc/meminfo').read_text().splitlines())
 row={'disk':free(os.environ['RUNNER_TEMP']),'shm':free('/dev/shm'),'memory':int(mem['MemAvailable'].split()[0])*1024,'at':h.utc()}
 for name,value in P['admission' if initial else 'live'].items():require(row[name]>=value,name.upper()+'_HOSTED_RESOURCE_FLOOR')
 return row
def read(path,expected=None,cap=64*1024**2):
 fd=os.open(path,os.O_RDONLY|os.O_NOFOLLOW)
 try:
  before=os.fstat(fd)
  require(stat.S_ISREG(before.st_mode) and before.st_uid==os.getuid() and before.st_nlink==1 and before.st_size<=cap,'BOUNDED_OWNED_REGULAR_FILE')
  chunks=[];size=0
  while True:
   block=os.read(fd,1024**2)
   if not block:break
   size+=len(block);require(size<=cap,'FILE_READ_CAP');chunks.append(block)
  after=os.fstat(fd)
  require((before.st_dev,before.st_ino,before.st_size,before.st_mtime_ns,before.st_ctime_ns)==(after.st_dev,after.st_ino,after.st_size,after.st_mtime_ns,after.st_ctime_ns),'STABLE_HELD_READ')
  raw=b''.join(chunks)
  if expected:require(len(raw)==expected['bytes'] and sha(raw)==expected['sha256'],'EXACT_ORIGINAL_INPUT_PIN')
  return raw
 finally:os.close(fd)

require(platform.system()=='Linux' and platform.machine()=='aarch64' and os.getuid()!=0,'UNPRIVILEGED_HOSTED_ARM64')
require(os.environ['GITHUB_REPOSITORY']=='davidpovarsky/cherri' and os.environ['GITHUB_EVENT_NAME']=='create' and os.environ['GITHUB_REF_NAME']==M['branch'],'ONE_BOUND_CREATE_EVENT')
require(sha(read(CONTROL/'owned_source_process.py'))==M['helperSHA256'],'UNCHANGED_467_PROCESS_HELPER')
require(sha(read(CONTROL/'prior-intake.original.json'))==M['priorIntakeSHA256'],'AUTHENTIC_PRIOR_FAILURE_CUSTODY')
prior=json.loads(read(CONTROL/'prior-intake.original.json'))
result={'schema':'cherri-exact-retained-hosted-presence-replay/1','status':'FAIL','startedAt':h.utc(),'source':M['source'],'sourceTree':M['tree'],
        'controller':os.environ['GITHUB_SHA'],'runId':os.environ['GITHUB_RUN_ID'],'attempt':os.environ['GITHUB_RUN_ATTEMPT'],
        'originalRun':M['originalRun'],'originalArtifactSHA256':M['originalArtifactSHA256'],'candidateSHA256':M['candidateSHA256'],
        'profile':P,'processes':[],'modelExecuted':False,'error':None,'closingError':None,'sourceBefore':None,'sourceAfter':None}
active={'pid':None,'peakRSS':0}
stream_cap=65536

def journal(stage,row):
 if stage=='started':active['pid']=row['pid']
def monitor():
 capacity()
 pending=[active['pid']] if active['pid'] else []
 seen=set();rss=0
 while pending:
  pid=pending.pop()
  if pid in seen:continue
  seen.add(pid);require(len(seen)<=16,'OWNED_PROCESS_COUNT')
  try:
   for line in (Path('/proc')/str(pid)/'status').read_text().splitlines():
    if line.startswith('VmRSS:'):rss+=int(line.split()[1])*1024
   pending.extend(map(int,(Path('/proc')/str(pid)/'task'/str(pid)/'children').read_text().split()))
  except (FileNotFoundError,ProcessLookupError):pass
 active['peakRSS']=max(active['peakRSS'],rss);require(rss<=P['ownedRSSMaximum'],'OWNED_RSS_CAP')
 for name,cap in [(active.get('name','')+'.stdout.original',stream_cap),(active.get('name','')+'.stderr.original',P['stderrMaximum'])]:
  path=B/'commands'/name
  if path.exists():require(path.stat().st_size<=cap,'OWNED_STREAM_CAP')

def command(name,argv,seconds,cap,secret=False):
 global stream_cap
 stream_cap=cap;active.update(pid=None,name=name)
 env={'PATH':os.environ['PATH'],'LANG':'C.UTF-8','LC_ALL':'C.UTF-8','PYTHONDONTWRITEBYTECODE':'1','PYTHONNOUSERSITE':'1',
      'GOMAXPROCS':'1','GOFLAGS':'-p=1 -mod=readonly','GOMEMLIMIT':'1GiB'}
 if secret:
  env['GH_TOKEN']=os.environ['GH_TOKEN']
  env['HOME']=os.environ['HOME']
  env['GH_PROMPT_DISABLED']='1'
  env['GH_NO_UPDATE_NOTIFIER']='1'
 row=h.run_owned(argv,cwd=SOURCE,env=env,output=B/'commands',name=name,budget=budget,seconds=seconds,monitor=monitor,journal=journal,post_reserve=60)
 result['processes'].append(row)
 require(row['status']=='PASS' and row['exitCode']==0 and row['cleanup']['parentReaped'] and row['cleanup']['after']['state']=='ABSENT','ORIGINAL_PROCESS_PASS_AND_CLOSED:'+name)
 return read(B/'commands'/(name+'.stdout.original'),cap=cap)

def witness():
 rows=[]
 for name,expected in M['files'].items():
  raw=read(R/name,expected)
  rows.append({'path':name,'bytes':len(raw),'sha256':sha(raw)})
 for name,expected in M['files'].items():
  if name.startswith('source/'):
   raw=read(SOURCE/name[len('source/'):],expected)
   rows.append({'path':'controller-readset/'+name[len('source/'):],'bytes':len(raw),'sha256':sha(raw)})
 return rows

with h.WholeBudget(900,cleanup_seconds=8,final_reserve=60) as budget:
 try:
  result['admission']=capacity(True);require(not B.exists(),'FRESH_REPLAY_OUTPUT')
  B.mkdir(mode=0o700);(B/'commands').mkdir(mode=0o700);R.mkdir(mode=0o700)
  head=command('001-controller-head',['git','rev-parse','HEAD'],10,65536).decode().strip()
  require(head==os.environ['GITHUB_SHA'],'ACTUAL_CONTROLLER_HEAD')
  parents=command('002-controller-parents',['git','rev-list','--parents','-n','1','HEAD'],10,65536).decode().split()
  require(parents==[head,M['source']],'EXACT_SOURCE_PARENT_NO_COMPILER_REBINDING')
  metadata=json.loads(command('003-original-artifact-metadata',['gh','api','--method','GET','repos/davidpovarsky/cherri/actions/artifacts/'+str(M['originalArtifact'])],30,1024**2,True))
  require(metadata['id']==M['originalArtifact'] and metadata['name']==M['priorArtifactName'] and metadata['size_in_bytes']==M['originalArtifactBytes'] and metadata['digest']=='sha256:'+M['originalArtifactSHA256'] and metadata['expired'] is False,'ACTUAL_PROVIDER_ARTIFACT_IDENTITY')
  require(metadata['workflow_run']['id']==M['originalRun'] and metadata['workflow_run']['head_sha']==M['priorController'],'ACTUAL_ORIGINAL_RUN_CONTROLLER')
  raw=command('004-original-artifact',['gh','api','--method','GET','repos/davidpovarsky/cherri/actions/artifacts/'+str(M['originalArtifact'])+'/zip'],90,P['archiveMaximum'],True)
  require(len(raw)==M['originalArtifactBytes'] and sha(raw)==M['originalArtifactSHA256'],'COMPLETE_ORIGINAL_ZIP_BYTES')
  with zipfile.ZipFile(B/'commands/004-original-artifact.stdout.original') as archive:
   members=archive.infolist();require(len(members)==M['originalArchiveMembers'] and len({m.filename for m in members})==len(members) and sum(m.file_size for m in members)==M['originalArchiveLogicalBytes'],'ORIGINAL_ARCHIVE_INVENTORY')
   for test,row in M['tests'].items():
    budget.check(60);capacity();raw=archive.read(row['originalMember'])
    require(len(raw)==row['bytes'] and sha(raw)==row['sha256'] and json.loads(raw)['test']==test,'EXACT_RETAINED_GRAPH')
    path=R/row['path'];path.parent.mkdir(parents=True,exist_ok=True)
    with path.open('xb') as f:f.write(raw);f.flush();os.fsync(f.fileno())
   for name,expected in M['files'].items():
    if not name.startswith('source/'):continue
    raw=read(SOURCE/name[len('source/'):],expected)
    path=R/name;path.parent.mkdir(parents=True,exist_ok=True)
    with path.open('xb') as f:f.write(raw);f.flush();os.fsync(f.fileno())
  result['sourceBefore']=h.original(B/'source-before.original.json',witness())
  result['modelExecuted']=True
  raw=command('005-presence-model',['/usr/bin/python3','-B',str(R/'source/tools/p10r15/verify_cache_presence_graphs.py'),str(R/'graphs')],180,P['modelStdoutMaximum'])
  require(read(B/'commands/005-presence-model.stderr.original')==b'','NO_MODEL_STDERR')
  model=json.loads(raw)
  require(model['status']=='PASS' and model['graphs']==52 and model['modelRuns']==156 and model['failures']==[] and model['nativeRuntimeExecuted'] is False,'ALL_ORIGINAL_52_GRAPHS_THREE_MODES')
  seen=collections.Counter(row['test'] for row in model['checks'])
  require(set(seen)==set(M['tests']) and set(seen.values())=={3},'EXACT_GRAPH_CASE_NAMES')
  for row in model['checks']:require(row['graphSHA256']==M['tests'][row['test']]['sha256'],'MODEL_GRAPH_PIN')
  require(len(model['causalFaults'])==7 and all(row['rejected'] is True for row in model['causalFaults']),'OLD_SEVEN_FAULTS')
  faults=model['legacyCausalFaults']
  require(len(faults)==46 and all(row['rejected'] is True and row['originalPositivePassed'] is True and row['nativeCarriersAndReferencesPreserved'] is True for row in faults),'ALL_ADDITIVE_46_FAULTS')
  result['model']={'graphs':52,'modelRuns':156,'oldFaults':7,'newFaults':46,'stdoutBytes':len(raw),'stdoutSHA256':sha(raw)}
  result['status']='PASS_EXACT_RETAINED_GRAPHS_MODEL_ONLY'
 except BaseException as error:
  result['error']={'type':type(error).__name__,'message':str(error)}
 finally:
  with budget.finalizing():
   try:
    budget.check()
    if result['sourceBefore']:
     result['sourceAfter']=h.original(B/'source-after.original.json',witness())
     require(result['sourceAfter']==result['sourceBefore'],'EXACT_64_READSET_ROWS_UNCHANGED')
    result['capacityAfter']=capacity()
    archive=B/'commands/004-original-artifact.stdout.original'
    if archive.exists():
     raw=read(archive,cap=P['archiveMaximum'])
     result['originalArtifactAfter']={'bytes':len(raw),'sha256':sha(raw)}
     require(len(raw)==M['originalArtifactBytes'] and sha(raw)==M['originalArtifactSHA256'],'ORIGINAL_ARTIFACT_UNCHANGED')
   except BaseException as error:
    result['closingError']={'type':type(error).__name__,'message':str(error)};result['status']='FAIL'
   result['completedAt']=h.utc();result['peakOwnedRSS']=active['peakRSS']
   if B.exists():
    result['receipt']=str(B/'result.original.json');receipt=h.original(B/'result.original.json',result)
    print(json.dumps({'status':result['status'],'error':result['error'],'closingError':result['closingError'],'result':result['receipt'],**receipt,'model':result.get('model')},sort_keys=True))
   else:print(json.dumps(result,sort_keys=True))
raise SystemExit(0 if result['status']=='PASS_EXACT_RETAINED_GRAPHS_MODEL_ONLY' else 1)
