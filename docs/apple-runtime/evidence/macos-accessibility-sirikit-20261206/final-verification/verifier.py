from pathlib import Path
import json,hashlib,subprocess,datetime,plistlib,re,os,shutil
root=Path('/Users/m1/builds/cherri-next-macos-accessibility-4343abda');src=root/'source';e=root/'evidence'/'final-verification';e.mkdir();shutil.copyfile(__file__,e/'verifier.py')
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def exact(a,b):
 if type(a) is not type(b):return False
 if isinstance(a,dict):return a.keys()==b.keys() and all(exact(a[k],b[k]) for k in a)
 if isinstance(a,list):return len(a)==len(b) and all(exact(x,y) for x,y in zip(a,b))
 return a==b
native=root/'evidence/native-final-producer-03';nr=json.loads((native/'receipt.json').read_text());assert len(nr['commands'])==5 and all(x['exit']==0 for x in nr['commands']) and nr['native_completed']
for name,pin in nr['files'].items():assert sha(native/name)==pin['sha256'] and (native/name).stat().st_size==pin['bytes']
ids={x['identifier'] for x in json.loads((root/'evidence/callable-map.json').read_text())};expected=[];producer_refs=[]
for name in ['family','relationship','dynamic','ask']:
 raw=plistlib.loads((native/(name+'_unsigned.shortcut')).read_bytes());actions=raw['WFWorkflowActions'];producers={a.get('WFWorkflowActionParameters',{}).get('UUID'):i for i,a in enumerate(actions) if a.get('WFWorkflowActionParameters',{}).get('UUID')}
 for i,a in enumerate(actions):
  if a['WFWorkflowActionIdentifier'] not in ids:continue
  p=a['WFWorkflowActionParameters'];assert set(p)<=set(['UUID','operation','state','ShowWhenRun']) and isinstance(p.get('UUID'),str) and p['UUID'];params={k:v for k,v in p.items() if k!='UUID'}
  expected.append({'name':'compiled_'+name+'_'+str(i),'id':a['WFWorkflowActionIdentifier'],'params':params})
  for key,value in params.items():
   if isinstance(value,dict) and value.get('Value',{}).get('Type')=='ActionOutput':
    uid=value['Value']['OutputUUID'];assert uid in producers and producers[uid]<i;producer_refs.append({'workflow':name,'consumer_index':i,'key':key,'producer_index':producers[uid]})
actual_cases=json.loads((native/'cases.json').read_text());assert exact(actual_cases,expected)
observed=json.loads((native/'native-output.json').read_text());assert len(observed)==len(expected)==31
states=0;native_ids=set();carrier_types=set()
for want,got in zip(expected,observed):
 assert got['name']==want['name'] and got['identifier']==want['id'] and got.get('isMissing') is False and got['class']=='WFHandleCustomIntentAction' and not got.get('error')
 assert exact(got['submitted'],want['params']) and exact(got['serialized'],want['params']) and set(got['validity'])==set(want['params']) and all(v is True for v in got['validity'].values())
 native_ids.add(want['id']);states+=len(want['params'])
 for k,v in want['params'].items():
  if isinstance(v,dict):carrier_types.add(v['Value']['Type'])
assert states==92 and native_ids==ids
logs=[root/'evidence/candidate-01/stdout.jsonl']+sorted((root/'evidence/candidate-02-delta').glob('*.stdout.jsonl'))
phases=[];passed=set();failed=set();ran=set()
for log in logs:
 events=[json.loads(s) for s in log.read_text().splitlines() if s.startswith('{')];run={x['Test'] for x in events if x.get('Test') and x.get('Action')=='run'};p={x['Test'] for x in events if x.get('Test') and x.get('Action')=='pass'};f={x['Test'] for x in events if x.get('Test') and x.get('Action')=='fail'};sk={x['Test'] for x in events if x.get('Test') and x.get('Action')=='skip'};assert not sk and run==p|f and not(p&f)
 phases.append({'path':str(log),'sha256':sha(log),'run':len(run),'pass':len(p),'fail':len(f),'skip':len(sk)});passed|=p;ran|=run;failed|=f
assert ran==passed and len(passed)==768 and not(failed-passed)
strict=sorted(x for x in passed if re.search(r'/[12]/(hybrid|lossless)/(legacy|v2)$',x));assert len(strict)==160
identity={'schema':'incremental-qualified-test-identities/1','phases':phases,'unique_accepted_identities':len(passed),'strict_import_cells':len(strict),'top_level_methods':len(set(x.split('/')[0] for x in passed)),'unresolved_failures':sorted(failed-passed),'accepted_names':sorted(passed),'notes':'730 initial passes retained unchanged;29 failed identities resolved by test-only native-source/output-policy corrections;9 new omission identities passed. This is incremental coverage, not a single clean full run.'};(e/'accepted-test-identities.json').write_text(json.dumps(identity,indent=2,sort_keys=True)+'\n')
binary=root/'bin/cherri-producer-02';assert sha(binary)==nr['binary_sha256'];env=os.environ.copy();env.update({'GOMAXPROCS':'2','GOCACHE':str(root/'go-cache'),'GOMODCACHE':'/Users/m1/caches/go-mod'});commands=[]
for name,cmd in [('catalog',[str(binary),'--actions-json']),('schema',['/Users/m1/toolchains/go1.26.5/bin/go','run','-p','1','./tools/language-schema','--catalog-file='+str(e/'catalog.stdout'),'--verify-generated']),('diff',['git','diff','--check'])]:
 p=subprocess.run(cmd,cwd=src,env=env,capture_output=True,timeout=20);(e/(name+'.stdout')).write_bytes(p.stdout);(e/(name+'.stderr')).write_bytes(p.stderr);commands.append({'name':name,'command':cmd,'exit':p.returncode});assert p.returncode==0
catalog=json.loads((e/'catalog.stdout').read_text())['actions'];previous=json.loads(Path('/Users/m1/builds/cherri-next-evernote-4343abda/evidence/final-catalog.stdout').read_text())['actions'];old={x['name']:x for x in previous};current={x['name']:x for x in catalog};added=[x for x in catalog if x['name'] not in old];assert len(catalog)==587 and len(added)==26 and all(exact(current.get(k),v) for k,v in old.items())
assert not subprocess.check_output(['git','ls-files','--deleted'],cwd=src,text=True)
rec={'schema':'macos-accessibility-final-component-qualification/1','verified_utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'native_receipt_sha256':sha(native/'receipt.json'),'native_output_sha256':sha(native/'native-output.json'),'native_cases':31,'native_parameters':92,'native_identity_count':len(native_ids),'exact_typed_comparison':True,'native_carrier_types':sorted(carrier_types),'actual_compiled_producer_refs':producer_refs,'catalog_count':587,'prior561_unchanged':True,'new_apple_sirikit_identities':26,'new_modern_app_intent_descriptors':0,'new_third_party_actions':0,'accepted_test_identities_sha256':sha(e/'accepted-test-identities.json'),'unique_accepted_test_identities':768,'strict_import_cells':160,'test_phases':phases,'commands':commands,'binary_sha256':sha(binary),'product_pins':nr['product_pins'],'product_unchanged':all(sha(src/p)==h for p,h in nr['product_pins'].items()),'final_test_sha256':sha(src/'macos_accessibility_sirikit_test.go'),'bounds':['No action execution or accessibility setting changes.','Native parameter-state validation on macOS27.0/26A428; no iOS availability proof, UI behavior or release acceptance.','BackgroundSounds original state relationship omits ParentName; authoring conservatively requires explicit turn for state.','Native omitted operation and unknown/unqualified forms retain exact fallback; no defaults inserted.'],'files':{p.name:{'sha256':sha(p),'bytes':p.stat().st_size} for p in e.iterdir() if p.is_file()}}
(e/'qualification.json').write_text(json.dumps(rec,indent=2,sort_keys=True)+'\n');print(json.dumps({k:v for k,v in rec.items() if k not in ['files','test_phases']}));print(json.dumps({'qualification_sha256':sha(e/'qualification.json'),'qualification_bytes':(e/'qualification.json').stat().st_size,'accepted_identity_sha256':sha(e/'accepted-test-identities.json')}))
