"""NEW hosted continuation intake of an exact original failed run; no Go or model replay."""
from pathlib import Path, PurePosixPath
import collections, datetime, hashlib, json, os, re, stat, sys, time, traceback, zipfile

Q=Path(__file__).resolve().parent
OUTPUT='cherri-pagination150-model-continuation-10fb71d-20261130'
BASE=Path(os.environ['RUNNER_TEMP']).resolve(strict=True)/OUTPUT
assert len(sys.argv)==5 and os.getuid()!=0 and os.environ.get('GITHUB_ACTIONS')=='true'
ARCHIVE=Path(sys.argv[1]);O=Path(sys.argv[2]);CURRENT=Path(sys.argv[3]);DECLARED=Path(sys.argv[4])
assert ARCHIVE==BASE/'original-acquisition/artifact.original.zip' and O==BASE/'original-intake'
assert CURRENT==BASE/'source-before.original.json' and DECLARED==BASE/'declared-selection.original.json'
assert BASE.resolve(strict=True)==BASE and all(p.resolve(strict=True)==p and p.is_file() for p in(ARCHIVE,CURRENT,DECLARED))
assert not O.exists() and not O.is_symlink()
O.mkdir(mode=0o700)
S='10fb71d70414509aceeeaf12c0e26f26992c5b8e'
T='a5aeff6a54591643e0495fb5af7fcafa9a444896'
C='45c6947781bdbf9fc49acdda5cfe73f75ad05b15'
CT='ee823e6d8a0f44852ea685104fcd864d6f950a36'
PARENTS=['cb123984ed91f99a8e26e7e3d25adb77c40cc0f4']
M='cherri-pagination150-10fb71d-20261130'
F=M+'-format'
checks=0
started=time.monotonic()
inputs=[]

def check(value,label):
 global checks
 checks+=1
 if not value:raise RuntimeError(label)

def digest(b):return hashlib.sha256(b).hexdigest()

def local(p):
 b=p.read_bytes();inputs.append({'path':str(p),'bytes':len(b),'sha256':digest(b)})
 return b

def save(name,value):
 b=value if isinstance(value,bytes) else (json.dumps(value,sort_keys=True,indent=2)+'\n').encode()
 (O/name).open('xb').write(b)
 return {'path':str(O/name),'bytes':len(b),'sha256':digest(b)}

def merkle(files):
 tree={}
 for name,row in files.items():
  here=tree;parts=name.split('/')
  for part in parts[:-1]:here=here.setdefault(part,{})
  check(parts[-1] not in here,'TREE_UNIQUE_PATH')
  mode=row['mode'];mode=('100755' if mode&0o111 else '100644') if isinstance(mode,int) else mode
  here[parts[-1]]=(mode,row['blob'])
 def close(node):
  out=[]
  for name,value in node.items():
   if isinstance(value,dict):mode,blob='40000',close(value);sort=name.encode()+b'/'
   else:mode,blob=value;sort=name.encode()
   out.append((sort,mode.encode()+b' '+name.encode()+b'\0'+bytes.fromhex(blob)))
  raw=b''.join(x[1] for x in sorted(out));return hashlib.sha1(('tree %d\0'%len(raw)).encode()+raw).hexdigest()
 return close(tree)

R={'schema':'cherri-pagination150-original-go-reuse-intake/1','status':'FAILED_INTAKE',
   'startedUTC':datetime.datetime.now(datetime.timezone.utc).isoformat(),
   'source':S,'tree':T,'controller':C,'controllerTree':CT,'runId':46521077309,'attempt':1,
   'testReplay':False,'candidateImports':False,'oracleMutation':False,'qualificationAcceptance':False}
try:
 authority_raw=local(Q/'reuse-authority.original.json')
 check(digest(authority_raw)=='a6d0441fb370776115d6154495dc674a994e7c52a27b1d5b65c67c49caa0b37a','EXACT_REVIEWED_REUSE_AUTHORITY')
 binding=json.loads(authority_raw)
 provider_raw=local(Q/'prior-provider.original.json')
 check(digest(provider_raw)==binding['providerOriginalsSHA256'],'AUTHENTIC_RETAINED_PROVIDER_ORIGINALS')
 provider=json.loads(provider_raw)
 run=json.loads(provider['run']['structuredContent']['content'])
 jobs=json.loads(provider['jobs']['structuredContent']['content'])
 arts=json.loads(provider['artifacts']['structuredContent']['content'])['artifacts']
 check(jobs['total_count']==len(jobs['jobs'])==1,'EXACT_ONE_FULL_PROVIDER_JOB')
 check(run['id']==46521077309 and run['run_attempt']==1 and run['head_sha']==C and run['event']=='create'
       and run['status']=='completed' and run['conclusion']=='failure','AUTHENTIC_TERMINAL_RUN')
 job=jobs['jobs'][0]
 check(job['id']==142209699208 and job['run_id']==run['id'] and job['head_sha']==C and job['name']=='cache-focused'
       and job['status']=='completed' and job['conclusion']=='failure','AUTHENTIC_FAILED_JOB')
 check(len(arts)==1,'EXACT_ONE_PROVIDER_ARTIFACT')
 art=arts[0]
 check(art['id']==15428001685 and art['size_in_bytes']==17447867 and not art['expired']
       and art['workflow_run']['id']==run['id'] and art['workflow_run']['head_sha']==C
       and art['digest']=='sha256:eb17f85c5563fef36605b921fd4d51dec00e250d3a836fdccb3f48316cd272ae','AUTHENTIC_ARTIFACT')
 zipraw=local(ARCHIVE)
 check(len(zipraw)==art['size_in_bytes'] and digest(zipraw)==art['digest'][7:],'COMPLETE_COMPRESSED_ORIGINAL')
 del zipraw
 auth=json.loads(local(Q/'source-authorities.original.json'))
 invraw=local(Q/'test-inventory.original.json');inv=json.loads(invraw)
 check(inv['source']==S and inv['tree']==T and inv['status']=='BOUND' and inv['rootParentCount']==150,'EXACT_CASE_AUTHORITY')
 controls_raw=local(Q/'prior-controller.original.json')
 check(digest(controls_raw)==binding['originalControllerBundleSHA256'],'EXACT_AUTHENTIC_PUBLISHED_CONTROLLER_BUNDLE')
 controls={name:text.encode() for name,text in json.loads(controls_raw).items()}
 check(set(controls)==set(binding['originalControllerFiles']) and len(controls)==12,'EXACT_TWELVE_PUBLISHED_CONTROLLER_FILES')
 for name,body in controls.items():
  row=binding['originalControllerFiles'][name]
  check(len(body)==row['bytes'] and digest(body)==row['sha256'] and
        hashlib.sha1(('blob %d\0'%len(body)).encode()+body).hexdigest()==row['blob'],'EXACT_REVIEWED_ORIGINAL_ACTIVATION_BYTES')
 check(controls['tools/ci/cache_focused/source-authorities.original.json']==(Q/'source-authorities.original.json').read_bytes()
       and controls['tools/ci/cache_focused/test-inventory.original.json']==invraw,'UNCHANGED_FULL_SOURCE_AND_CASE_AUTHORITIES')
 publication=provider['publication']
 provider_commit=json.loads(provider['controllerCommit']['structuredContent']['content'])
 check(publication['controller']==C and publication['source']==S and publication['run']['id']==run['id']
       and publication['allPriorRefsUnchanged']is True and publication['actualCreateCalls']==1 and publication['manualDispatchCalls']==0
       and provider_commit['sha']==C and provider_commit['tree']['sha']==CT and [v['sha'] for v in provider_commit['parents']]==[S],
       'ACTUAL_CREATE_ONLY_PROVIDER_PUBLICATION_AND_ORDERED_PARENT')
 current=json.loads(local(CURRENT));current_selection=json.loads(local(DECLARED))
 with zipfile.ZipFile(ARCHIVE) as z:
  infos=z.infolist();check(len(infos)==829 and len({i.filename for i in infos})==829,'COMPLETE_UNIQUE_829_MEMBERS')
  index={};total=0
  for info in infos:
   p=PurePosixPath(info.filename);mode=(info.external_attr>>16)&0xffff
   check(not p.is_absolute() and '\\' not in info.filename and '\0' not in info.filename
         and all(x not in ('','..','.') for x in p.parts),'SAFE_MEMBER_NAME')
   check(not info.is_dir() and not info.flag_bits&1 and not stat.S_ISLNK(mode)
         and info.file_size<=64*1024**2,'REGULAR_BOUNDED_MEMBER')
   h=hashlib.sha256();n=0
   with z.open(info) as stream:
    for chunk in iter(lambda:stream.read(1024*1024),b''):
     n+=len(chunk);total+=len(chunk);check(total<=512*1024**2,'BOUNDED_COMPLETE_ARCHIVE');h.update(chunk)
   check(n==info.file_size,'FULL_CRC_AND_BYTE_CLOSURE')
   index[info.filename]={'bytes':n,'sha256':h.hexdigest(),'compressedBytes':info.compress_size,'crc32':info.CRC}
  check(total>0 and total<=binding['archiveTotalMaximumBytes'],'COMPLETE_MEASURED_EXPANDED_TOTAL_WITH_ORIGINAL512MIB_CAP')
  def raw(n):
   b=z.read(n);check(len(b)==index[n]['bytes'] and digest(b)==index[n]['sha256'],'INDEX_READBACK:'+n);return b
  def obj(n):return json.loads(raw(n))
  source=obj(M+'/source-before.original.json')
  check(raw(M+'/source-before.original.json')==raw(M+'/source-after.original.json'),'FULL_SOURCE_BEFORE_AFTER_EXACT')
  check(len(source['files'])==8450 and source['source']==S and source['tree']==T and merkle(source['files'])==T,'ACTUAL_FULL_SOURCE_MERKLE')
  check(sum(n.endswith('.go') or n in ('go.mod','go.sum') for n in source['files'])==1162,'EXACT_GO_AND_ROOT_MODULE_COUNT')
  check(source==current,'ACTUAL_COMPLETE_ORIGINAL_SOURCE_EQUALS_FRESH_CONTINUATION_SOURCE')
  for name,row in auth['candidateFiles'].items():
   check(all(source['files'][name][k]==row[k] for k in ('bytes','sha256','blob')),'CACHE30_ACTUAL_BYTES:'+name)
  check(len(auth['candidateFiles'])==30 and sum(n.endswith('.go') for n in auth['candidateFiles'])==26,'CACHE30_AND26_GO')
  for name,row in auth['repairFiles'].items():
   check(all(source['files'][name][k]==row[k] for k in ('bytes','sha256','blob')),'CURRENT_REPAIR_ACTUAL_BYTES:'+name)
  check(len(auth['repairFiles'])==58 and not set(auth['repairFiles'])&set(auth['candidateFiles']),'EXACT_FIFTYEIGHT_ADDITIONAL_REPAIR_PATHS')
  for name,row in auth['dependencyFiles'].items():
   check(all(source['files'][name][k]==row[k] for k in ('bytes','sha256','blob')),'DEPENDENCY_ACTUAL_BYTES:'+name)
  check(len(auth['dependencyFiles'])==66 and sum(n.startswith('third_party/go-plist/') for n in source['files'])==64,'LOCAL_PLIST_COMPLETE66_INPUTS')
  for name,row in auth['selectedCurrentRows'].items():
   v=source['files'][name]
   check(v['bytes']==row['bytes'] and v['blob']==row['blob'] and (v['mode']&0o111)==(int(row['mode'],8)&0o111),'SELECTED_CURRENT_MATERIALIZATION:'+name)
  composed=dict(source['files'])
  for name,b in controls.items():composed[name]={'bytes':len(b),'blob':hashlib.sha1(('blob %d\0'%len(b)).encode()+b).hexdigest(),'sha256':digest(b),'mode':0o644}
  check(len(composed)==8462 and merkle(composed)==CT,'COMPLETE_CONTROLLER_MERKLE')
  phase_data={};all_groups=0
  for prefix,expected_count,whole,expected_status in [(M,24,900,'FAILED'),(F,20,240,'PASS_FORMAT_OBSERVATION_SOURCE_UNCHANGED'),(M+'/prerequisite',22,360,'PASS')]:
   r=obj(prefix+'/result.original.json');phase_data[prefix]=r
   check(r['source']==S and r['tree']==T and r['controller']==C and r['runId']==run['id'] and r['attempt']==1,'PHASE_PROVIDER_SOURCE_JOIN')
   check(r['status']==expected_status and r['sourceUnchanged'] is True and not r.get('error') and not r.get('closingError'),'PHASE_ACTUAL_STATUS_SOURCE')
   check(r.get('wholeSeconds',r.get('wholeOwnerSeconds'))==whole and r['cleanupSeconds']==8 and r['elapsedSeconds']<whole,'ORIGINAL_PHASE_BUDGET')
   if prefix!=M:check(r.get('failures')==[],'SUCCESS_PHASE_HAS_NO_FAILURES')
   else:check(len(r['failures'])==1 and r['failures'][0]['message']=='ORIGINAL_GRAPH_FILENAME','EXACT_ORIGINAL_TEST_FAILURE')
   before=obj(prefix+'/controller-before.original.json');after=obj(prefix+'/controller-after.original.json')
   check(before==after and before['source']==C and before['tree']==CT and set(before['files'])==set(controls),'CONTROLLER_BEFORE_AFTER')
   for name,b in controls.items():
    check(raw(prefix+'/controller-originals/'+name)==b,'EXACT_CONTROLLER_ORIGINAL:'+name)
    check(all(before['files'][name][k]==composed[name][k] for k in ('bytes','blob','sha256')),'CONTROLLER_SOURCE_ROW')
   source_before=obj(prefix+'/source-before.original.json');source_after=obj(prefix+'/source-after.original.json')
   check(source_before==source_after,'PHASE_SOURCE_UNCHANGED')
   if prefix==F:check(source_before['files']=={n:source['files'][n] for n in set(auth['candidateFiles'])|set(auth['repairFiles'])},'FORMAT_EXACT_EIGHTYEIGHT_SOURCE_ROWS_EIGHTY_GO')
   else:check(source_before==source,'PREREQUISITE_AND_TEST_COMPLETE_SAME_SOURCE')
   rows=r['processes'];check(len(rows)==expected_count,'EXACT_ACTUAL_PROCESS_COUNT')
   actual_records=[n for n in index if n.startswith(prefix+'/commands/') and n.endswith('.process.original.json')]
   check(len(actual_records)==len(rows),'NO_UNDECLARED_PROCESS')
   for row in rows:
    name=row['name'];p=prefix+'/commands/'+name
    check(obj(p+'.process.original.json')==row,'EXACT_RAW_PROCESS_RECORD')
    start=obj(p+'.start.original.json')
    check(start['ownershipVerified'] is True and all(start[k]==row[k] for k in ('name','argv','pid','pgid','sid','startedAt')),'ACTUAL_START_IDENTITY')
    check(row['pid']==row['pgid']==row['sid'] and row['pid']>1 and row['error'] is None
          and not row['timedOut'] and not row['cancelled'] and not row['wholeDeadlineExceeded'],'ORIGINAL_PROCESS_STATUS')
    close=row['cleanup']
    check(close['parentReaped'] and close['noLiveGroupMembers'] and close['after']=={'state':'ABSENT','kernelGroupExists':False,'live':False,'members':[]}
          and close['errors']==[] and close['signals']==[],'ORIGINAL_PROCESS_CLOSURE')
    expected_exit=0
    check(row['exitCode']==expected_exit and row['wholeOwnerSeconds']==whole,'EXACT_MEASURED_EXIT_AND_WHOLE')
    for stream in ('stdout','stderr'):
     entry=index[p+'.'+stream+'.original'];pin=row[stream]
     check(pin['complete'] and all(pin[k]==entry[k] for k in ('bytes','sha256')),'COMPLETE_ORIGINAL_STREAM')
    all_groups+=1
  main,fmt,pre=phase_data[M],phase_data[F],phase_data[M+'/prerequisite']
  check(all_groups==66 and len(main['models'])==0 and main['formalAcceptanceGranted'] is False and main['fullProjectAcceptance'] is False,'NO_MODELS_EXECUTED_NO_FORMAL_CREDIT')
  check(main['compilationInclusiveChildSeconds']==600 and main['goTestSeconds']==180 and main['modelChildSeconds']==180
        and main['finalReserveSeconds']==60 and main['graphSteps']==20000 and main['graphRepeatItems']==1000,'EXACT_FOCUSED_LIMITS')
  for command,location,expected in [('009-source-parents','source',PARENTS),('010-controller-parent','controller',[S])]:
   observed=obj(M+'/commands/'+command+'.start.original.json')
   check(observed['argv']==['git','--no-replace-objects','-C','/home/runner/work/cherri/cherri/'+location,'show','-s','--format=%P','HEAD'],'EXACT_PARENT_QUERY_ARGV')
   check(raw(M+'/commands/'+command+'.stdout.original').decode().split()==expected,'EXACT_ORDERED_PARENT_STDOUT')
  handoff=obj(M+'/dependency-handoff.original.json');check(handoff['receiptSHA256']==index[M+'/prerequisite/result.original.json']['sha256'],'ACTUAL_MODULE_RECEIPT_JOIN')
  retention=obj(M+'/prerequisite-retention.original.json')
  for row in retention['files']:
   check(all(index[M+'/prerequisite/'+row['path']][k]==row[k] for k in ('bytes','sha256')),'MODULE_RAW_RETENTION_JOIN')
  selection=obj(M+'/declared-selection.original.json');intent=obj(M+'/intent.original.json')
  check(selection==current_selection,'EXACT_ORIGINAL_AND_CURRENT_FULL_DECLARED_SELECTION')
  check(selection['inventorySHA256']==digest(invraw) and selection['rootSelector']==inv['rootSelector'] and
        selection['packages']['github.com/electrikmilk/cherri']==inv['rootParents'] and len(inv['rootParents'])==150 and
        selection['preservedActual145']==inv['preservedActual145RootParents'] and
        len(inv['preservedActual145RootParents'])==145 and
        set(inv['rootParents'])==set(inv['preservedActual145RootParents'])|set(inv['delimiterAddedRootParents'])|set(inv['numericAddedRootParents']) and
        len(inv['delimiterAddedRootParents'])==2 and len(inv['numericAddedRootParents'])==3,
        'EXACT_PRESERVED145_PLUS5_DECLARED_ROOT_COHORT')
  check(len(intent['commands'])==len(main['goTests'])==5 and len(intent['models'])==4 and main['models']==[],
        'ALL_FIVE_ORIGINAL_GO_SUCCESSES_AND_ALL_FOUR_MODELS_NOT_RUN')
  projections={};all_sets={}
  names=['012-original-packages','013-cache-and-shared-presence','014-repair-language-docs','015-repair-legacy-parity','016-repair-language-acceptance']
  for slot,name in enumerate(names):
   command=next(row for row in main['processes'] if row['name']==name)
   check(command['argv']==intent['commands'][slot] and command['argv'][1:]==inv['proposedCommands'][slot][1:],
         'EXACT_ORIGINAL_GO_COMMAND')
   if slot==0:
    packages={p:ns for p,ns in selection['packages'].items() if p.startswith('github.com/electrikmilk/cherri/internal/language/')}
    check(len(packages)==5 and command['argv'][-5:]==inv['languagePackages'],'ALL_FIVE_COMPLETE_LANGUAGE_PACKAGES')
   elif slot==1:
    packages={'github.com/electrikmilk/cherri':inv['rootParents']}
    check(command['argv'][-2:]==[inv['rootSelector'],'.'],'EXACT_ORIGINAL150_ROOT_SELECTOR')
   else:
    package=inv['additionalPackageOrder'][slot-2]
    packages={'github.com/electrikmilk/cherri'+package[1:]:inv['additionalPackageSelections'][package]}
    check(command['argv'][-1]==package,'EXACT_ADDITIONAL_PACKAGE_ORDER')
   stdout_name=M+'/commands/'+name+'.stdout.original'
   check(not raw(M+'/commands/'+name+'.stderr.original'),'ACTUAL_GO_STDERR_EMPTY')
   events=[json.loads(line) for line in raw(stdout_name).splitlines()]
   sets={}
   for action in ('run','pass','fail','skip'):
    values=[(e['Package'],e['Test']) for e in events if e.get('Action')==action and e.get('Test')]
    check(len(values)==len(set(values)),'NO_DUPLICATE_NAMED_EVENT:'+action);sets[action]=set(values)
   check(sets['run'] and sets['run']==sets['pass'] and not sets['fail'] and not sets['skip'],
         'EVERY_ACTUAL_NAMED_RUN_PASSED_ONCE_NO_FAIL_SKIP')
   check({(p,n)for p,n in sets['run']if'/'not in n}=={(p,n)for p,ns in packages.items()for n in ns},
         'EVERY_DECLARED_PARENT_EXECUTED_ONCE')
   check(all(e.get('Package')in packages and e.get('Action')not in('skip','fail','build-fail')and
         (not e.get('Test')or e['Test'].split('/',1)[0]in packages[e['Package']])for e in events),
         'NO_FOREIGN_TEST_PACKAGE_SKIP_OR_BUILD_FAILURE')
   terminals=[e for e in events if not e.get('Test')and e.get('Action')in('pass','fail','skip')]
   check(len(terminals)==len(packages)and {e['Package']for e in terminals}==set(packages)and
         all(e['Action']=='pass'for e in terminals),'EXACT_PACKAGE_SUCCESS_TERMINALS')
   for package,wanted in selection['newEvents'].items():
    if package not in packages:continue
    roots={n.split('/',1)[0]for n in wanted}
    observed={n for p,n in sets['run']if p==package and n.split('/',1)[0]in roots}
    check(observed==set(wanted),'ALL_DECLARED_NEW_AND_REPAIR_IDENTITIES_ACTUALLY_RAN:'+package)
   summary=main['goTests'][slot]
   check(summary['started']==summary['passed']==[list(x)for x in sorted(sets['pass'])]and
         summary['events']==len(events)and summary['failed']==summary['skipped']==0 and
         summary['packages']==sorted(packages)and
         all(summary['stdout'][k]==index[stdout_name][k]for k in('bytes','sha256')),
         'ACTUAL_SUCCESS_SUMMARY_EQUALS_INDEPENDENT_COMPLETE_RAW_STREAM')
   projections[name]={'parents':sum(map(len,packages.values())),'runs':len(sets['run']),'passes':len(sets['pass']),
                      'failures':0,'skips':0,'packageTerminals':terminals,'stdout':index[stdout_name]}
   all_sets[name]={action:[list(x)for x in sorted(values)]for action,values in sets.items()}
  check(M+'/graph-manifest-before.original.json'in index and M+'/graph-manifest-after.original.json'in index and
        raw(M+'/graph-manifest-before.original.json')==raw(M+'/graph-manifest-after.original.json'),
        'CACHE_GRAPH_MANIFEST_CLOSED_BEFORE_SELECTOR_METADATA_FAILURE')
  check(not any(n.startswith(M+'/selector-graph-manifest-')for n in index),'SELECTOR_INTAKE_DID_NOT_COMPLETE')
  graph_names=[n for n in index if n.startswith(M+'/graphs/')or n.startswith(M+'/selector-graphs/')]
  check(graph_names and all(n.endswith('.json')for n in graph_names),'AUTHENTIC_RAW_GO_GRAPH_EXPORTS_RETAINED')
  check(not any(p['name'].startswith('017-verify-')for p in main['processes']),'NO_MODEL_COMMAND_STARTED')
  check(not any('verify-'in p['name']for p in main['processes']),'ALL_ORIGINAL_MODELS_NOT_RUN')
  for path,row in [(M+'/result.original.json',binding['qualifierResultSHA256']),(F+'/result.original.json',binding['formatResultSHA256']),(M+'/prerequisite/result.original.json',binding['moduleResultSHA256'])]:
   check(index[path]['sha256']==row,'AUTHENTIC_PHASE_RESULT_FULL_BYTES')
  graph_paths={}
  for kind in('graphs','selector-graphs'):
   target=O/kind;target.mkdir(mode=0o700);pins={}
   for name in sorted(n for n in graph_names if n.startswith(M+'/'+kind+'/')):
    suffix=name[len(M+'/'+kind+'/'):]
    check(PurePosixPath(suffix).parts==(suffix,)and suffix.endswith('.json'),'ONLY_FLAT_ORIGINAL_GRAPH_MEMBERS')
    body=raw(name);p=target/suffix
    with p.open('xb')as stream:stream.write(body);stream.flush();os.fsync(stream.fileno())
    check(p.read_bytes()==body,'EXTRACTED_MODEL_INPUT_EQUALS_EXACT_ORIGINAL_MEMBER')
    pins[suffix]=index[name]
   check(pins,'NONEMPTY_ORIGINAL_GRAPH_SET')
   graph_paths[kind]={'path':str(target),'members':pins}
  for path,row in auth['paginationFeatureFiles'].items():
   check(all(source['files'][path][key]==row[key] for key in ('bytes','sha256','blob')),
         'ALL41_ACTUAL_POST_FORMAT_PAGINATION_SOURCE_PINS:'+path)
  check(len(auth['paginationFeatureFiles'])==41,'EXACT_COMPLETE41_FEATURE_SOURCE_SET')
  check(source['files']['tools/p10r15/verify_cache_presence_graphs.py']['sha256']==
        '0c0f9efa879522f098c973e72d969e285eb694e7ecad6b07b15bcf36711a63a4',
        'TESTED_LEGACY_MODEL_PRESENT_BUT_NOT_EXECUTED_IN_THIS_RUN')
  check(source['files']['docs/language-v2/actions-reference.md']['sha256']==
        '30b23d747def1648ba246960bfa1d3ba53ad5da330839c821a61432bfdb9a90e',
        'ACTUAL_GENERATED_REFERENCE_SOURCE_PRESENT')
  cache_name=M+'/prerequisite/'+pre['cacheManifest']['path']
  check(index[cache_name]['bytes']==pre['cacheManifest']['bytes'] and
        index[cache_name]['sha256']==pre['cacheManifest']['sha256']==main['dependencyCacheAfter']['cacheManifestSHA256'] and
        main['dependencyCacheAfter']['receiptSHA256']==index[M+'/prerequisite/result.original.json']['sha256'] and
        main['dependencyCacheAfter']['status']=='UNCHANGED', 'GENUINE_FULL_CACHE_MANIFEST_AND_PRODUCER_CLOSURE')
  cache=obj(cache_name)
  check(pre['cacheQualified'] is True and pre['offlineEnvironmentRestored'] is True,
        'ORIGINAL_MODULE_PREREQUISITE_AND_OFFLINE_CONSUMER_ENVIRONMENT')
  check(intent['environment']['GOPROXY']==intent['environment']['GOSUMDB']=='off' and
        intent['environment']['GOMAXPROCS']=='1' and intent['environment']['GOMEMLIMIT']=='1GiB' and
        intent['environment']['GOFLAGS']=='-p=1 -mod=readonly', 'EXACT_ORIGINAL_TEST_RESOURCE_ENVIRONMENT')
  patch=raw(F+'/formatting.original.patch')
  check(patch==raw(F+'/commands/012-gofmt-diff-exact-reviewed-union.stdout.original') and not patch and
        fmt['rawSourceAlreadyFormatted'] is True and main['rawSourceAlreadyFormatted'] is True and
        fmt['formattingRequiredFiles']==[], 'ACTUAL_EIGHTY_GO_FORMAT_OBSERVATION_CLEAN')
  log=provider['jobLog']['structuredContent']['content'].encode()
  for prefix in (M,F,M+'/prerequisite'):
   check(log.count(index[prefix+'/result.original.json']['sha256'].encode())==1,
         'ORIGINAL_JOB_LOG_EXACT_PHASE_TERMINAL_HASH:'+prefix)
  check(job['steps'][6]['name']=='Execute preserved145 plus five Legacy repair parents, five full packages and four graph models' and
        job['steps'][6]['conclusion']=='failure', 'PROVIDER_FAILURE_IS_THE_ACTUAL_QUALIFICATION_STEP')
  all_runs={(package,name) for outcome in all_sets.values() for package,name in outcome['run']}
  new_event_count=sum(len({n for p,n in all_runs if p==pkg and n in names}) for pkg,names in inv['paginationExpectedNamedEvents'].items())
  check(new_event_count==278,'ALL278_NEW_FEATURE_PACKAGE_AND_ROOT_IDENTITIES_EXECUTED')
  root_runs={n for p,n in all_runs if p=='github.com/electrikmilk/cherri'}
  check(set(inv['legacyNewExpectedNamedEvents'])<=root_runs and len(inv['legacyNewExpectedNamedEvents'])==22,'ALL22_NEW_LEGACY_IDENTITIES_EXECUTED')
  check(set(inv['legacyBoundaryExpectedNamedEvents'])<=root_runs and len(inv['legacyBoundaryExpectedNamedEvents'])==27,'ALL27_PRESERVED_LEGACY_BOUNDARY_IDENTITIES_EXECUTED')
  optional_count=sum(len({n for p,n in all_runs if p==pkg and n in names}) for pkg,names in inv['optionalLayoutExpectedNamedEvents'].items())
  check(optional_count==15,'ALL15_OPTIONAL_LANGUAGE_IDENTITIES_EXECUTED')
  check(set(inv['delimiterExpectedNamedEvents'])<=root_runs and len(inv['delimiterExpectedNamedEvents'])==38 and
        set(inv['numericExpectedNamedEvents'])<=root_runs and len(inv['numericExpectedNamedEvents'])==35,
        'ALL73_ADDITIVE_DELIMITER_AND_NUMERIC_NAMES_ACTUALLY_PASSED')
  failure_pin=save('failure-context.original.json',{'failures':main['failures'],'modelsNotRun':4,'allFiveGoPassed':True})
  check(source['files']['internal/language/schema/paginate_selector_test.go']['sha256']==
        'e46f3f36974d0d30a2b3a1f59453c3e0d44e5d53bde8e6ebac8cfc0b0b7a705a','EXACT_TESTED_SCHEMA_FIXTURE_REPAIR')
  R.update(status='PASS_ORIGINAL_FIVE_GO_SUCCESSES_AND_FAILED_MODEL_METADATA_CUSTODY_ONLY',providerConclusion='failure',
      qualificationOutcome='FIVE_GO_COMMANDS_PASS_SELECTOR_FILENAME_METADATA_FAILURE_MODELS_NOT_RUN',
      archive={'path':str(ARCHIVE),'bytes':art['size_in_bytes'],'sha256':art['digest'][7:],'members':len(infos),'logicalBytes':total,'allCRCVerified':True},
      sourceRows=8450,goAndRootModuleRows=1162,controllerRows=12,candidateRows=30,additionalRepairRows=58,
      dependencyRows=66,selectedMaterializationRows=len(auth['selectedCurrentRows']),featureRows=41,
      originalGroups={'producer':24,'format':20,'module':22,'all':all_groups},actualGo=projections,
      reusedGoSummary=main['goTests'],root150='PASS_CURRENT_ORIGINAL_STREAMS',models='ALL_FOUR_NOT_RUN',
      originalModelCommands=intent['models'],originalCacheGraphManifest=obj(M+'/graph-manifest-before.original.json'),
      actualNewFeatureEvents=278,actualNewLegacyEvents=22,actualLegacyBoundaryEvents=27,actualOptionalLanguageEvents=15,
      actualDelimiterEvents=38,actualNumericEvents=35,failureContext=failure_pin,rawGoGraphExports=len(graph_names),graphPaths=graph_paths,
      formatPatch={'bytes':0,'sha256':digest(patch),'applied':False,'alreadyFormatted':True,'GoInputs':80},
      producer=index[M+'/result.original.json'],format=index[F+'/result.original.json'],module=index[M+'/prerequisite/result.original.json'],
      sourceBefore=index[M+'/source-before.original.json'],sourceAfter=index[M+'/source-after.original.json'],
      completeSourceEqualsCurrentContinuation=True,wholeSourceBytesUnchanged=True,formalAcceptance=False,
      currentGoReplayCount=0,currentModelReplayCount=0,
      cacheCustody='Full original manifest and genuine producer closure joined; original cache payloads are not copied or reused by model-only continuation')
  R['memberInventory']=save('member-inventory.original.json',index)
  R['namedOutcomes']=save('named-outcomes.original.json',all_sets)
except BaseException as error:
 R.update(error={'type':type(error).__name__,'message':str(error)},traceback=traceback.format_exc())
finally:
 R.update(checks=checks,elapsedSeconds=time.monotonic()-started,finishedUTC=datetime.datetime.now(datetime.timezone.utc).isoformat())
 R['inputs']=save('input-pins.original.json',inputs)
 result=save('result.original.json',R)
 print(json.dumps(result|{'status':R['status'],'error':R.get('error'),'checks':checks}))

raise SystemExit(0 if R['status']=='PASS_ORIGINAL_FIVE_GO_SUCCESSES_AND_FAILED_MODEL_METADATA_CUSTODY_ONLY' else 1)
