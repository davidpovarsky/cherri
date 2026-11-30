"""Independent local original-byte intake; no candidate imports or test replay."""
from pathlib import Path, PurePosixPath
import collections, datetime, hashlib, json, re, stat, time, traceback, zipfile

Q=Path(__file__).resolve().parent
ROOT=Path('/workspace/scratch/01e52f52d8f4')
O=Q/'independent-intake-01'
O.mkdir(exist_ok=False)
S='22c34cdb91b8a547acaa15fc2b68bc82e60e64cb'
T='92346d53feb1b902bcd4252f976d1c1b1e71a399'
C='e401d48cd6a5645a7f14ac85210c5af4ab10b900'
CT='76489c724db317abe387eeb54d70e19320be50ac'
PARENTS=['fdccf0910ca440274e6a8e643d73c1bc6e035700','e493c3112888576a496cee6b12a3b33d4667d235']
M='cherri-pagination145-22c34cd-20261130'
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

R={'schema':'cherri-pagination145-original-failure-intake/1','status':'FAILED_INTAKE',
   'startedUTC':datetime.datetime.now(datetime.timezone.utc).isoformat(),
   'source':S,'tree':T,'controller':C,'controllerTree':CT,'runId':46503179557,'attempt':1,
   'testReplay':False,'candidateImports':False,'oracleMutation':False,'qualificationAcceptance':False}
try:
 run=json.loads(json.loads(local(Q/'run.terminal.tool.original.json'))['structuredContent']['content'])
 jobs=json.loads(json.loads(local(Q/'jobs.terminal.tool.original.json'))['structuredContent']['content'])
 check(jobs['total_count']==len(jobs['jobs'])==1,'EXACT_ONE_FULL_PROVIDER_JOB')
 arts=json.loads(json.loads(local(Q/'artifacts.tool.original.json'))['structuredContent']['content'])['artifacts']
 check(run['id']==46503179557 and run['run_attempt']==1 and run['head_sha']==C and run['event']=='create'
       and run['status']=='completed' and run['conclusion']=='failure','AUTHENTIC_TERMINAL_RUN')
 check(len(jobs['jobs'])==1,'EXACT_ONE_PROVIDER_JOB')
 job=jobs['jobs'][0]
 check(job['id']==142146358285 and job['run_id']==run['id'] and job['head_sha']==C and job['name']=='cache-focused'
       and job['status']=='completed' and job['conclusion']=='failure','AUTHENTIC_FAILED_JOB')
 check(len(arts)==1,'EXACT_ONE_PROVIDER_ARTIFACT')
 art=arts[0]
 check(art['id']==15419942630 and art['size_in_bytes']==17014238 and not art['expired']
       and art['workflow_run']['id']==run['id'] and art['workflow_run']['head_sha']==C
       and art['digest']=='sha256:b562dc536782c50cd9ac546b5138cb15a855d3bd3bae66132d46450552987e3a','AUTHENTIC_ARTIFACT')
 zipraw=local(Q/'artifact.original.zip')
 check(len(zipraw)==art['size_in_bytes'] and digest(zipraw)==art['digest'][7:],'COMPLETE_COMPRESSED_ORIGINAL')
 del zipraw
 auth=json.loads(local(ROOT/'ci_full145_integration-20261130/publication-01/enabled-files/tools/ci/cache_focused/source-authorities.original.json'))
 invraw=local(ROOT/'ci_full145_integration-20261130/publication-01/enabled-files/tools/ci/cache_focused/test-inventory.original.json')
 inv=json.loads(invraw)
 check(inv['source']==S and inv['tree']==T and inv['status']=='BOUND' and inv['rootParentCount']==145,'EXACT_CASE_AUTHORITY')
 activation=json.loads(local(ROOT/'ci_full145_integration-20261130/publication-01/activation.original.json'))
 controls={row['path']:local(Path(row['localPath'])) for row in activation['files']}
 manifest=json.loads(local(ROOT/'ci_full145_integration-20261130/bound-proposal-01/manifest.original.json'))
 for row in manifest['files']:
  check(len(controls[row['path']])==row['enabledShapeOnly']['bytes'] and digest(controls[row['path']])==row['enabledShapeOnly']['sha256'],'EXACT_REVIEWED_ACTIVATION_BYTES')
 check(manifest['source']==S and manifest['tree']==T and manifest['enabledControllerTree']==CT and activation['source']==S and activation['expectedTree']==CT,'EXACT_REVIEWED_SOURCE_CONTROLLER_BINDING')
 publication=json.loads(local(ROOT/'ci_full145_integration-20261130/publication-01/result.original.json'))
 provider_commit=json.loads(json.loads(local(ROOT/'ci_full145_integration-20261130/publication-01/commit.provider.original.json'))['structuredContent']['content'])
 check(publication['controller']==C and publication['source']==S and publication['runId']==run['id'] and publication['allPriorHeadsUnchanged'] is True and provider_commit['sha']==C and provider_commit['tree']['sha']==CT and [v['sha'] for v in provider_commit['parents']]==[S], 'ACTUAL_CREATE_ONLY_PROVIDER_PUBLICATION_AND_ORDERED_PARENT')
 check(len(controls)==12,'EXACT_TWELVE_PUBLISHED_CONTROLLER_FILES')
 with zipfile.ZipFile(Q/'artifact.original.zip') as z:
  infos=z.infolist();check(len(infos)==815 and len({i.filename for i in infos})==815,'COMPLETE_UNIQUE_815_MEMBERS')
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
  check(total==234402616,'ACTUAL_EXPANDED_TOTAL')
  def raw(n):
   b=z.read(n);check(len(b)==index[n]['bytes'] and digest(b)==index[n]['sha256'],'INDEX_READBACK:'+n);return b
  def obj(n):return json.loads(raw(n))
  source=obj(M+'/source-before.original.json')
  check(raw(M+'/source-before.original.json')==raw(M+'/source-after.original.json'),'FULL_SOURCE_BEFORE_AFTER_EXACT')
  check(len(source['files'])==8448 and source['source']==S and source['tree']==T and merkle(source['files'])==T,'ACTUAL_FULL_SOURCE_MERKLE')
  check(sum(n.endswith('.go') or n in ('go.mod','go.sum') for n in source['files'])==1160,'EXACT_GO_AND_ROOT_MODULE_COUNT')
  for name,row in auth['candidateFiles'].items():
   check(all(source['files'][name][k]==row[k] for k in ('bytes','sha256','blob')),'CACHE30_ACTUAL_BYTES:'+name)
  check(len(auth['candidateFiles'])==30 and sum(n.endswith('.go') for n in auth['candidateFiles'])==26,'CACHE30_AND26_GO')
  for name,row in auth['repairFiles'].items():
   check(all(source['files'][name][k]==row[k] for k in ('bytes','sha256','blob')),'CURRENT_REPAIR_ACTUAL_BYTES:'+name)
  check(len(auth['repairFiles'])==52 and not set(auth['repairFiles'])&set(auth['candidateFiles']),'EXACT_FIFTYTWO_ADDITIONAL_REPAIR_PATHS')
  for name,row in auth['dependencyFiles'].items():
   check(all(source['files'][name][k]==row[k] for k in ('bytes','sha256','blob')),'DEPENDENCY_ACTUAL_BYTES:'+name)
  check(len(auth['dependencyFiles'])==66 and sum(n.startswith('third_party/go-plist/') for n in source['files'])==64,'LOCAL_PLIST_COMPLETE66_INPUTS')
  for name,row in auth['selectedCurrentRows'].items():
   v=source['files'][name]
   check(v['bytes']==row['bytes'] and v['blob']==row['blob'] and (v['mode']&0o111)==(int(row['mode'],8)&0o111),'SELECTED_CURRENT_MATERIALIZATION:'+name)
  composed=dict(source['files'])
  for name,b in controls.items():composed[name]={'bytes':len(b),'blob':hashlib.sha1(('blob %d\0'%len(b)).encode()+b).hexdigest(),'sha256':digest(b),'mode':0o644}
  check(len(composed)==8460 and merkle(composed)==CT,'COMPLETE_CONTROLLER_MERKLE')
  phase_data={};all_groups=0
  for prefix,expected_count,whole,expected_status in [(M,21,900,'FAILED'),(F,20,240,'PASS_FORMAT_OBSERVATION_SOURCE_UNCHANGED'),(M+'/prerequisite',22,360,'PASS')]:
   r=obj(prefix+'/result.original.json');phase_data[prefix]=r
   check(r['source']==S and r['tree']==T and r['controller']==C and r['runId']==run['id'] and r['attempt']==1,'PHASE_PROVIDER_SOURCE_JOIN')
   check(r['status']==expected_status and r['sourceUnchanged'] is True and not r.get('error') and not r.get('closingError'),'PHASE_ACTUAL_STATUS_SOURCE')
   check(r.get('wholeSeconds',r.get('wholeOwnerSeconds'))==whole and r['cleanupSeconds']==8 and r['elapsedSeconds']<whole,'ORIGINAL_PHASE_BUDGET')
   if prefix!=M:check(r.get('failures')==[],'SUCCESS_PHASE_HAS_NO_FAILURES')
   else:check(len(r['failures'])==1 and r['failures'][0]['message']=='PROCESS_FAILED:013-cache-and-shared-presence','EXACT_ORIGINAL_TEST_FAILURE')
   before=obj(prefix+'/controller-before.original.json');after=obj(prefix+'/controller-after.original.json')
   check(before==after and before['source']==C and before['tree']==CT and set(before['files'])==set(controls),'CONTROLLER_BEFORE_AFTER')
   for name,b in controls.items():
    check(raw(prefix+'/controller-originals/'+name)==b,'EXACT_CONTROLLER_ORIGINAL:'+name)
    check(all(before['files'][name][k]==composed[name][k] for k in ('bytes','blob','sha256')),'CONTROLLER_SOURCE_ROW')
   source_before=obj(prefix+'/source-before.original.json');source_after=obj(prefix+'/source-after.original.json')
   check(source_before==source_after,'PHASE_SOURCE_UNCHANGED')
   if prefix==F:check(source_before['files']=={n:source['files'][n] for n in set(auth['candidateFiles'])|set(auth['repairFiles'])},'FORMAT_EXACT_EIGHTYTWO_SOURCE_ROWS_SEVENTYFOUR_GO')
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
    expected_exit=1 if prefix==M and name=='013-cache-and-shared-presence' else 0
    check(row['exitCode']==expected_exit and row['wholeOwnerSeconds']==whole,'EXACT_MEASURED_EXIT_AND_WHOLE')
    for stream in ('stdout','stderr'):
     entry=index[p+'.'+stream+'.original'];pin=row[stream]
     check(pin['complete'] and all(pin[k]==entry[k] for k in ('bytes','sha256')),'COMPLETE_ORIGINAL_STREAM')
    all_groups+=1
  main,fmt,pre=phase_data[M],phase_data[F],phase_data[M+'/prerequisite']
  check(all_groups==63 and len(main['models'])==0 and main['formalAcceptanceGranted'] is False and main['fullProjectAcceptance'] is False,'NO_MODELS_EXECUTED_NO_FORMAL_CREDIT')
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
  check(selection['inventorySHA256']==digest(invraw) and selection['rootSelector']==inv['rootSelector'] and
        selection['packages']['github.com/electrikmilk/cherri']==inv['rootParents'] and
        len(inv['rootParents'])==145 and selection['preservedActual95']==inv['preservedActual95RootParents'] and
        selection['paginationAddedRootParents']==inv['paginationAddedRootParents'] and
        set(inv['rootParents'])==set(inv['preservedActual141RootParents'])|set(inv['legacyAddedRootParents']) and
        len(inv['legacyAddedRootParents'])==4,
        'EXACT_PRESERVED141_PLUS4_DECLARED_ROOT_COHORT')
  check(len(intent['commands'])==5 and len(intent['models'])==4 and len(main['goTests'])==1 and main['models']==[],
        'COMPLETE_PACKAGES_PASS_ROOT_COMMAND_FAIL_LATER_COMMANDS_NOT_RUN')
  projections={};all_sets={};root_failure_context={};root_failure_names=[]
  expected_streams=[('012-original-packages',0,961,961,0,169),('013-cache-and-shared-presence',1,1704,1678,26,145)]
  for name,slot,run_count,pass_count,fail_count,parent_count in expected_streams:
   command=next(row for row in main['processes'] if row['name']==name)
   check(command['argv']==intent['commands'][slot] and command['argv'][1:]==inv['proposedCommands'][slot][1:],
         'EXACT_ORIGINAL_GO_COMMAND')
   if slot==0:
    packages={p:ns for p,ns in selection['packages'].items() if p.startswith('github.com/electrikmilk/cherri/internal/language/')}
    check(len(packages)==5 and command['argv'][-5:]==inv['languagePackages'],'ALL_FIVE_COMPLETE_LANGUAGE_PACKAGES')
   else:
    packages={'github.com/electrikmilk/cherri':inv['rootParents']}
    check(command['argv'][-2:]==[inv['rootSelector'],'.'],'EXACT_ORIGINAL145_ROOT_SELECTOR')
   stdout_name=M+'/commands/'+name+'.stdout.original'
   check(not raw(M+'/commands/'+name+'.stderr.original'),'ACTUAL_GO_STDERR_EMPTY')
   events=[json.loads(line) for line in raw(stdout_name).splitlines()]
   sets={}
   for action in ('run','pass','fail','skip'):
    values=[(e['Package'],e['Test']) for e in events if e.get('Action')==action and e.get('Test')]
    check(len(values)==len(set(values)),'NO_DUPLICATE_NAMED_EVENT:'+action);sets[action]=set(values)
   check(len(sets['run'])==run_count and len(sets['pass'])==pass_count and len(sets['fail'])==fail_count and
         not sets['skip'] and sets['run']==sets['pass']|sets['fail'] and not sets['pass']&sets['fail'],
         'COMPLETE_EXACT_ORIGINAL_NAMED_OUTCOMES')
   check({(p,n) for p,n in sets['run'] if '/' not in n}=={(p,n) for p,ns in packages.items() for n in ns} and
         sum(map(len,packages.values()))==parent_count,'EVERY_DECLARED_PARENT_EXECUTED_ONCE')
   check(all(e.get('Package') in packages and e.get('Action') not in ('skip','build-fail') for e in events),
         'NO_FOREIGN_PACKAGE_SKIP_OR_BUILD_FAILURE')
   terminals=[e for e in events if not e.get('Test') and e.get('Action') in ('pass','fail','skip')]
   check(len(terminals)==len(packages) and {e['Package'] for e in terminals}==set(packages) and
         all(e['Action']==('pass' if slot==0 else 'fail') for e in terminals),'EXACT_PACKAGE_TERMINALS')
   for package,wanted in selection['newEvents'].items():
    if package not in packages:continue
    roots={n.split('/',1)[0] for n in wanted}
    observed={n for p,n in sets['run'] if p==package and n.split('/',1)[0] in roots}
    check(observed==set(wanted),'ALL_DECLARED_NEW_AND_REPAIR_IDENTITIES_ACTUALLY_RAN:'+package)
   if slot==0:
    summary=main['goTests'][0]
    check(summary['started']==summary['passed']==[list(x) for x in sorted(sets['pass'])] and
          summary['events']==len(events) and summary['failed']==summary['skipped']==0 and
          all(summary['stdout'][k]==index[stdout_name][k] for k in ('bytes','sha256')),
          'ACTUAL_FIVE_PACKAGE_SUCCESS_SUMMARY_EQUALS_RAW_STREAM')
   else:
    root_failure_names=sorted(n for p,n in sets['fail'])
    root_failure_context={n:[e['Output'] for e in events if e.get('Test')==n and e['Action']=='output'] for n in root_failure_names}
    check(len([n for n in root_failure_names if '/' not in n])==5,'FIVE_ACTUAL_FAILED_ROOT_PARENTS')
   projections[name]={'parents':parent_count,'runs':run_count,'passes':pass_count,'failures':fail_count,
       'skips':0,'packageTerminals':terminals,'stdout':index[stdout_name]}
   all_sets[name]={action:[list(x) for x in sorted(values)] for action,values in sets.items()}
  check(not any('graph-manifest-' in n for n in index),'NO_MODEL_GRAPH_INTAKE_WAS_REACHED')
  graph_names=[n for n in index if '/graphs/' in n or '/selector-graphs/' in n]
  check(graph_names and all(n.endswith('.json') for n in graph_names),'AUTHENTIC_RAW_GO_GRAPH_EXPORTS_RETAINED')
  check(not any(p['name'].startswith(('014-repair-','015-repair-','016-repair-','017-verify-')) for p in main['processes']),
        'NO_LATER_GO_OR_MODEL_COMMAND_STARTED')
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
        fmt['formattingRequiredFiles']==[], 'ACTUAL_SEVENTYFOUR_GO_FORMAT_OBSERVATION_CLEAN')
  log=local(Q/'job-142146358285.log.decoded.original')
  for prefix in (M,F,M+'/prerequisite'):
   check(log.count(index[prefix+'/result.original.json']['sha256'].encode())==1,
         'ORIGINAL_JOB_LOG_EXACT_PHASE_TERMINAL_HASH:'+prefix)
  check(job['steps'][6]['name']=='Execute preserved141 plus four Legacy parents, five full packages and four graph models' and
        job['steps'][6]['conclusion']=='failure', 'PROVIDER_FAILURE_IS_THE_ACTUAL_QUALIFICATION_STEP')
  all_runs={(package,name) for outcome in all_sets.values() for package,name in outcome['run']}
  new_event_count=sum(len({n for p,n in all_runs if p==pkg and n in names}) for pkg,names in inv['paginationExpectedNamedEvents'].items())
  check(new_event_count==278,'ALL278_NEW_FEATURE_PACKAGE_AND_ROOT_IDENTITIES_EXECUTED')
  root_runs={n for p,n in all_runs if p=='github.com/electrikmilk/cherri'}
  check(set(inv['legacyNewExpectedNamedEvents'])<=root_runs and len(inv['legacyNewExpectedNamedEvents'])==22,'ALL22_NEW_LEGACY_IDENTITIES_EXECUTED')
  check(set(inv['legacyBoundaryExpectedNamedEvents'])<=root_runs and len(inv['legacyBoundaryExpectedNamedEvents'])==27,'ALL27_PRESERVED_LEGACY_BOUNDARY_IDENTITIES_EXECUTED')
  optional_count=sum(len({n for p,n in all_runs if p==pkg and n in names}) for pkg,names in inv['optionalLayoutExpectedNamedEvents'].items())
  check(optional_count==15,'ALL15_OPTIONAL_LANGUAGE_IDENTITIES_EXECUTED')
  failure_pin=save('failure-context.original.json',root_failure_context)
  check(source['files']['internal/language/schema/paginate_selector_test.go']['sha256']==
        'e46f3f36974d0d30a2b3a1f59453c3e0d44e5d53bde8e6ebac8cfc0b0b7a705a','EXACT_TESTED_SCHEMA_FIXTURE_REPAIR')
  R.update(status='PASS_ORIGINAL_FAILURE_CUSTODY_ONLY',providerConclusion='failure',
      qualificationOutcome='FAILED_FIVE_LEGACY_ROOT_PARENTS_AFTER_COMPLETE_FIVE_PACKAGE_PASS',
      archive={'bytes':art['size_in_bytes'],'sha256':art['digest'][7:],'members':len(infos),'logicalBytes':total,'allCRCVerified':True},
      sourceRows=8448,goAndRootModuleRows=1160,controllerRows=12,candidateRows=30,additionalRepairRows=52,
      dependencyRows=66,selectedMaterializationRows=len(auth['selectedCurrentRows']),featureRows=41,
      originalGroups={'producer':21,'format':20,'module':22,'all':all_groups},
      actualGo=projections,failedRootNames=root_failure_names,root145='EXECUTED_FAILURE',
      additionalThreeGoCommands='NOT_RUN',models='ALL_FOUR_NOT_RUN',
      actualNewFeatureEvents=278,actualNewLegacyEvents=22,actualLegacyBoundaryEvents=27,actualOptionalLanguageEvents=15,failureContext=failure_pin,rawGoGraphExports=len(graph_names),
      formatPatch={'bytes':0,'sha256':digest(patch),'applied':False,'alreadyFormatted':True,'GoInputs':74},
      producer=index[M+'/result.original.json'],format=index[F+'/result.original.json'],module=index[M+'/prerequisite/result.original.json'],
      sourceBefore=index[M+'/source-before.original.json'],sourceAfter=index[M+'/source-after.original.json'],
      wholeSourceBytesUnchanged=True,formalAcceptance=False,originalFailed141AndTargeted506Preserved=True,
      cacheCustody='Full original manifest and genuine producer closure joined; downloaded cache payloads were not independently re-read by this intake')
  R['memberInventory']=save('member-inventory.original.json',index)
  R['namedOutcomes']=save('named-outcomes.original.json',all_sets)
except BaseException as error:
 R.update(error={'type':type(error).__name__,'message':str(error)},traceback=traceback.format_exc())
finally:
 R.update(checks=checks,elapsedSeconds=time.monotonic()-started,finishedUTC=datetime.datetime.now(datetime.timezone.utc).isoformat())
 R['inputs']=save('input-pins.original.json',inputs)
 result=save('result.original.json',R)
 print(json.dumps(result|{'status':R['status'],'error':R.get('error'),'checks':checks}))
