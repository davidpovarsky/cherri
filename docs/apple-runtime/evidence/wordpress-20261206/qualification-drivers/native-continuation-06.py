import pathlib,subprocess,os,json,hashlib,plistlib,shutil,datetime
r=pathlib.Path('/Users/m1/builds/cherri-next-wordpress-4343abda');s=r/'source';ev=r/'evidence'
d=ev/'final-producer-native-06';d.mkdir()
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
prefix=ev/'final-producer-native-05';old=json.loads((prefix/'receipt.json').read_text())
if sha(prefix/'receipt.json')!='2a877bf8a51b5719aa9c8988ae58fd056ddc9d36631cb7afe8e7a022bef762f6':raise RuntimeError('prefix receipt changed')
pins=old['source_pins']
if any(sha(s/n)!=h for n,h in pins.items()):raise RuntimeError('frozen source changed')
binary=r/'bin/cherri-wordpress-final'
if sha(binary)!='9801ca7763c09529fa46ac90932f13772b099710015ea05d0d9f030078dc6c24':raise RuntimeError('binary changed')
commands=[]
def command(name,argv,timeout=60):
 c={'name':name,'argv':argv,'started':datetime.datetime.now(datetime.timezone.utc).isoformat()}
 with (d/(name+'.stdout')).open('wb') as out,(d/(name+'.stderr')).open('wb') as err:
  try:p=subprocess.run(argv,cwd=s,stdout=out,stderr=err,timeout=timeout);c['exit']=p.returncode
  except subprocess.TimeoutExpired:c.update({'exit':None,'timed_out':True})
 c['finished']=datetime.datetime.now(datetime.timezone.utc).isoformat();commands.append(c)
 (d/'commands.partial.json').write_text(json.dumps(commands,indent=2)+'\n')
 if c['exit']!=0:raise RuntimeError('command failed '+name+': '+(d/(name+'.stderr')).read_text()[-2000:])
def strict(a,b):
 if type(a)!=type(b):return False
 if isinstance(a,dict):return a.keys()==b.keys() and all(strict(a[k],b[k]) for k in a)
 if isinstance(a,list):return len(a)==len(b) and all(strict(x,y) for x,y in zip(a,b))
 return a==b
result={'started':datetime.datetime.now(datetime.timezone.utc).isoformat(),'source_pins':pins,'binary_sha256':sha(binary),'runtime_executed':False,'prefix_receipt_sha256':sha(prefix/'receipt.json'),'reuse':'Actual prefix build/catalog/schema/full-v2 compile are reused without replay. This controller reads the observed source-sibling unsigned outputs; first --output lookup failure remains retained.','commands':commands}
try:
 artifacts={}
 for name in ['full-v2','full-legacy','dynamic-v2','workflow-v2','boundaries-v2']:
  src=s/('tests/apple-builtin-wordpress-'+name+'-20261206.cherri')
  original=src.with_name(src.stem+'_unsigned.shortcut')
  if name=='full-v2':
   if sha(original)!='a5d9d2b0acff15380767ba3ab0519ec13293c14aecc540631505d79373e2530a':raise RuntimeError('original full-v2 output changed')
  else:
   argv=[str(binary),str(src),'--skip-sign']
   if name.endswith('legacy'):argv.append('--legacy')
   command('compile-'+name,argv,45)
  out=d/(name+'_unsigned.shortcut');shutil.copy2(original,out)
  if sha(original)!=sha(out):raise RuntimeError('artifact transfer changed')
  artifacts[name]={'source_path':str(src.relative_to(s)),'source_sha256':sha(src),'original_output_path':str(original),'output':out.name,'output_sha256':sha(out),'root':plistlib.loads(out.read_bytes())}
 catalog=json.loads((prefix/'catalog.stdout').read_text())
 action=next(a for a in catalog['actions'] if a['name']=='postToWordPress')
 allowed={p['key'] for p in action['parameters']}
 cases=[];origins=[];action_id='is.workflow.actions.wordpress.post'
 for name,a in artifacts.items():
  for i,row in enumerate(a['root']['WFWorkflowActions']):
   if row['WFWorkflowActionIdentifier']!=action_id:continue
   raw=row.get('WFWorkflowActionParameters',{});params={k:v for k,v in raw.items() if k in allowed}
   if name=='full-legacy':
    if not strict(params,cases[0]['params']):raise RuntimeError('Legacy/V2 full projection differs')
    continue
   cases.append({'name':name+'_'+str(i),'id':action_id,'params':params})
   origins.append({'case':name+'_'+str(i),'fixture':name,'action_index':i,'excluded_metadata_keys':sorted(set(raw)-allowed)})
 result['artifacts']={n:{k:v for k,v in a.items() if k!='root'} for n,a in artifacts.items()};result['case_origins']=origins
 wf=artifacts['workflow-v2']['root']['WFWorkflowActions'];edges=[]
 for consumer,producer,key in [(3,0,'WFInput'),(3,1,'Type'),(3,1,'Format'),(3,1,'Status'),(3,1,'Categories'),(3,1,'Tags'),(3,1,'Template'),(3,2,'ThumbnailImage'),(4,3,'WFVariable')]:
  value=wf[consumer]['WFWorkflowActionParameters'][key]
  if value['WFSerializationType']!='WFTextTokenAttachment' or value['Value']['Type']!='ActionOutput' or value['Value']['OutputUUID']!=wf[producer]['WFWorkflowActionParameters']['UUID']:raise RuntimeError('actual producer edge changed')
  edges.append({'consumer':consumer,'producer':producer,'key':key})
 result['actual_producer_edges']=edges
 (d/'cases.json').write_text(json.dumps(cases,ensure_ascii=False,indent=2)+'\n')
 probe=s/'tests/apple-builtin-sharing-native-probe-20261205.js'
 if sha(probe)!='9958204787d66c0f7b786931f0dcf703109d9221c54ff31cb0801acc5fec8c69':raise RuntimeError('probe changed')
 shutil.copy2(probe,d/'probe.js')
 command('native',['/usr/bin/osascript','-l','JavaScript',str(d/'probe.js'),str(d/'cases.json'),str(d/'native-output.json')],60)
 observations=json.loads((d/'native-output.json').read_text());failures=[]
 if len(observations)!=len(cases):failures.append('case count differs')
 for case,obs in zip(cases,observations):
  if obs.get('name')!=case['name'] or obs.get('identifier')!=case['id'] or obs.get('error') or obs.get('isMissing') is not False:failures.append(case['name']+': identity')
  if not strict(case['params'],obs.get('submitted')):failures.append(case['name']+': submitted differs')
  if not strict(case['params'],obs.get('serialized')):failures.append(case['name']+': serialization differs')
  if set(obs.get('validity',{}))!=set(case['params']) or any(v is not True for v in obs.get('validity',{}).values()):failures.append(case['name']+': invalid state')
 result['native']={'cases':len(cases),'parameter_states':sum(len(c['params']) for c in cases),'failures':failures,'legacy_full_projection_identical':True,'action_executed':False}
 if failures:raise RuntimeError('Native data-only gate failed: '+str(failures))
 result['status']='PASS'
except Exception as e:result.update({'status':'FAIL','error':str(e)})
finally:
 result['finished']=datetime.datetime.now(datetime.timezone.utc).isoformat()
 result['changed_source_files']=[n for n,h in pins.items() if not (s/n).exists() or sha(s/n)!=h]
 result['files']={p.name:{'sha256':sha(p),'bytes':p.stat().st_size} for p in d.iterdir() if p.is_file() and p.name!='receipt.json'}
 (d/'receipt.json').write_text(json.dumps(result,ensure_ascii=False,indent=2)+'\n')
 print(json.dumps({k:v for k,v in result.items() if k not in ['files','source_pins','artifacts','case_origins','commands']},ensure_ascii=False))
 print('RECEIPT_SHA256 '+sha(d/'receipt.json'))
 print('COMMANDS '+json.dumps([{'name':c['name'],'exit':c['exit']} for c in commands]))
