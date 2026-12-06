# -*- coding: utf-8 -*-
import pathlib,subprocess,os,json,hashlib,plistlib,shutil,datetime,collections
r=pathlib.Path('/Users/m1/builds/cherri-next-wordpress-4343abda');s=r/'source';ev=r/'evidence';d=ev/'final-producer-native-05';d.mkdir()
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
files=json.loads("{\"full-v2\":\"shortcut \\\"Synthetic WordPress qualification\\\" {\\ntarget: \\\"macos\\\"\\nminVersion: \\\"27.0\\\"\\n}\\npostToWordPress(ShortcutInput, title: \\\"כותרת 🧪\\\", account: \\\"synthetic-account\\\", blog: \\\"synthetic-blog\\\", postType: \\\"opaque-post-type\\\", format: \\\"opaque-format\\\", status: \\\"opaque-status\\\", categories: \\\"synthetic-category\\\", tags: \\\"synthetic-tag\\\", advanced: true, allowComments: false, slug: \\\"synthetic-slug\\\", excerpt: \\\"תיאור\\\", date: \\\"2026-12-06 10:30\\\", template: \\\"opaque-template\\\", featuredImage: ShortcutInput, showCustomFields: true, customFields: {\\\"alpha\\\":\\\"text\\\",\\\"empty\\\":\\\"\\\"})\\n\",\"full-legacy\":\"postToWordPress(ShortcutInput, \\\"כותרת 🧪\\\", \\\"synthetic-account\\\", \\\"synthetic-blog\\\", \\\"opaque-post-type\\\", \\\"opaque-format\\\", \\\"opaque-status\\\", \\\"synthetic-category\\\", \\\"synthetic-tag\\\", true, false, \\\"synthetic-slug\\\", \\\"תיאור\\\", \\\"2026-12-06 10:30\\\", \\\"opaque-template\\\", ShortcutInput, true, {\\\"alpha\\\":\\\"text\\\",\\\"empty\\\":\\\"\\\"})\\n\",\"dynamic-v2\":\"shortcut \\\"Synthetic WordPress qualification\\\" {\\ntarget: \\\"macos\\\"\\nminVersion: \\\"27.0\\\"\\n}\\npostToWordPress(ShortcutInput, title: ShortcutInput, postType: ShortcutInput, format: ShortcutInput, status: ShortcutInput, categories: ShortcutInput, tags: ShortcutInput, allowComments: ShortcutInput, slug: Clipboard, excerpt: CurrentDate, date: CurrentDate, template: ShortcutInput, featuredImage: Clipboard)\\n\",\"workflow-v2\":\"shortcut \\\"Synthetic WordPress qualification\\\" {\\ntarget: \\\"macos\\\"\\nminVersion: \\\"27.0\\\"\\n}\\nlet content = text(\\\"Synthetic post content\\\")\\nlet option = text(\\\"opaque-picker-value\\\")\\nlet image = getVariable(ShortcutInput)\\nlet post = postToWordPress(content, title: \\\"Synthetic title\\\", postType: option, format: option, status: option, categories: option, tags: option, template: option, featuredImage: image)\\ngetVariable(post)\\n\",\"boundaries-v2\":\"shortcut \\\"Synthetic WordPress qualification\\\" {\\ntarget: \\\"macos\\\"\\nminVersion: \\\"27.0\\\"\\n}\\npostToWordPress(ShortcutInput)\\npostToWordPress(ShortcutInput, advanced: false, allowComments: false, slug: \\\"\\\", showCustomFields: false, customFields: {})\\npostToWordPress(ShortcutInput, customFields: {\\\"alpha\\\":\\\"text\\\",\\\"empty\\\":\\\"\\\"})\\n\"}")
for name,source in files.items():
 (s/('tests/apple-builtin-wordpress-'+name+'-20261206.cherri')).write_text(source)
owned=['actions_builtin_wordpress.go','actions_std.go','action.go','text_parameter_codec.go','internal/language/analysis/analyzer.go','internal/language/analysis/wordpress_reference_args.go','semantic_import_planner.go','internal/language/schema/generated_registry.go','import_provenance.go','language_backend_adapter.go','language_typed_literal_adapter.go','shortcutgen.go','wordpress_native_test.go']
pins={n:sha(s/n) for n in owned}
env=os.environ.copy();env.update({'GOCACHE':'/Users/m1/builds/cherri-next-macos-accessibility-4343abda/go-cache','GOMODCACHE':'/Users/m1/caches/go-mod','GOMAXPROCS':'2','GOTOOLCHAIN':'local','PATH':'/Users/m1/toolchains/go1.26.5/bin:'+env['PATH']})
go='/Users/m1/toolchains/go1.26.5/bin/go';binary=r/'bin/cherri-wordpress-final'
commands=[];started=datetime.datetime.now(datetime.timezone.utc).isoformat()
def command(name,argv,timeout=300):
 c={'name':name,'argv':argv,'started':datetime.datetime.now(datetime.timezone.utc).isoformat()}
 with (d/(name+'.stdout')).open('wb') as out,(d/(name+'.stderr')).open('wb') as err:
  try:
   p=subprocess.run(argv,cwd=s,env=env,stdout=out,stderr=err,timeout=timeout);c['exit']=p.returncode
  except subprocess.TimeoutExpired:c.update({'exit':None,'timed_out':True})
 c['finished']=datetime.datetime.now(datetime.timezone.utc).isoformat();commands.append(c)
 (d/'commands.partial.json').write_text(json.dumps(commands,indent=2)+'\n')
 if c['exit']!=0:raise RuntimeError('Command failed: '+name+' '+(d/(name+'.stderr')).read_text()[-2000:])
def strict(a,b):
 if type(a)!=type(b):return False
 if isinstance(a,dict):return a.keys()==b.keys() and all(strict(a[k],b[k]) for k in a)
 if isinstance(a,list):return len(a)==len(b) and all(strict(x,y) for x,y in zip(a,b))
 return a==b
result={'started':started,'source_pins':pins,'runtime_executed':False,'commands':commands}
try:
 command('build',[go,'build','-mod=readonly','-p=1','-o',str(binary),'.'])
 result['binary_sha256']=sha(binary)
 command('catalog',[str(binary),'--actions-json'],30)
 command('schema-verify',[go,'run','-mod=readonly','-p=1','./tools/language-schema','--catalog-file='+str(d/'catalog.stdout'),'--verify-generated'])
 old=json.loads(pathlib.Path('/Users/m1/builds/cherri-next-macos-accessibility-4343abda/evidence/final-verification/catalog.stdout').read_text())
 new=json.loads((d/'catalog.stdout').read_text())
 oldmap={a['name']:a for a in old['actions']};newmap={a['name']:a for a in new['actions']}
 if len(oldmap)!=587 or len(newmap)!=588 or set(newmap)-set(oldmap)!={'postToWordPress'}:raise RuntimeError('catalog family count drift')
 changed=[name for name in oldmap if json.dumps(oldmap[name],sort_keys=True)!=json.dumps(newmap.get(name),sort_keys=True)]
 if changed:raise RuntimeError('prior catalog entries changed '+str(changed))
 result['catalog']={'entries':588,'prior_entries_exact':587,'new_names':['postToWordPress']}
 artifacts={}
 for name in files:
  src=s/('tests/apple-builtin-wordpress-'+name+'-20261206.cherri')
  argv=[str(binary),str(src),'--output',str(d/(name+'.shortcut')),'--skip-sign']
  if name.endswith('legacy'):argv.append('--legacy')
  command('compile-'+name,argv,45)
  path=d/(name+'_unsigned.shortcut')
  artifacts[name]={'source_path':str(src.relative_to(s)),'source_sha256':sha(src),'output':path.name,'output_sha256':sha(path),'root':plistlib.loads(path.read_bytes())}
 action_id='is.workflow.actions.wordpress.post'
 allowed={p['key'] for p in newmap['postToWordPress']['parameters']}
 cases=[];origins=[]
 for name,a in artifacts.items():
  rows=a['root']['WFWorkflowActions']
  for i,row in enumerate(rows):
   if row['WFWorkflowActionIdentifier']!=action_id:continue
   raw=row.get('WFWorkflowActionParameters',{})
   params={k:v for k,v in raw.items() if k in allowed}
   if name=='full-legacy':
    if not strict(params,cases[0]['params']):raise RuntimeError('Legacy/V2 full field projection differs')
    continue
   case={'name':name+'_'+str(i),'id':action_id,'params':params};cases.append(case)
   origins.append({'case':case['name'],'fixture':name,'action_index':i,'excluded_metadata_keys':sorted(set(raw)-allowed)})
 result['artifacts']={n:{k:v for k,v in a.items() if k!='root'} for n,a in artifacts.items()}
 result['case_origins']=origins
 wf=artifacts['workflow-v2']['root']['WFWorkflowActions']
 edges=[]
 for consumer,producer,key in [(3,0,'WFInput'),(3,1,'Type'),(3,1,'Format'),(3,1,'Status'),(3,1,'Categories'),(3,1,'Tags'),(3,1,'Template'),(3,2,'ThumbnailImage'),(4,3,'WFVariable')]:
  value=wf[consumer]['WFWorkflowActionParameters'][key]
  if value['WFSerializationType']!='WFTextTokenAttachment' or value['Value']['Type']!='ActionOutput' or value['Value']['OutputUUID']!=wf[producer]['WFWorkflowActionParameters']['UUID']:raise RuntimeError('actual producer edge changed')
  edges.append({'consumer':consumer,'producer':producer,'key':key})
 result['actual_producer_edges']=edges
 (d/'cases.json').write_text(json.dumps(cases,ensure_ascii=False,indent=2)+'\n')
 probe=s/'tests/apple-builtin-sharing-native-probe-20261205.js'
 if sha(probe)!='9958204787d66c0f7b786931f0dcf703109d9221c54ff31cb0801acc5fec8c69':raise RuntimeError('original native probe changed')
 shutil.copy2(probe,d/'probe.js')
 command('native',['/usr/bin/osascript','-l','JavaScript',str(d/'probe.js'),str(d/'cases.json'),str(d/'native-output.json')],60)
 observations=json.loads((d/'native-output.json').read_text())
 failures=[]
 if len(observations)!=len(cases):failures.append('case count differs')
 for case,obs in zip(cases,observations):
  if obs.get('name')!=case['name'] or obs.get('identifier')!=case['id'] or obs.get('error') or obs.get('isMissing') is not False:failures.append(case['name']+': action identity')
  if not strict(case['params'],obs.get('submitted')):failures.append(case['name']+': submitted changed')
  if not strict(case['params'],obs.get('serialized')):failures.append(case['name']+': serialization changed')
  if set(obs.get('validity',{}))!=set(case['params']) or any(v is not True for v in obs.get('validity',{}).values()):failures.append(case['name']+': parameter invalid')
 result['native']={'cases':len(cases),'parameter_states':sum(len(x['params']) for x in cases),'failures':failures,'legacy_full_projection_identical':True,'action_executed':False}
 if failures:raise RuntimeError('Native data-only state gate failed: '+str(failures))
 result['status']='PASS'
except Exception as e:
 result.update({'status':'FAIL','error':str(e)})
finally:
 result['finished']=datetime.datetime.now(datetime.timezone.utc).isoformat()
 result['changed_source_files']=[n for n,h in pins.items() if not (s/n).exists() or sha(s/n)!=h]
 result['files']={p.name:{'sha256':sha(p),'bytes':p.stat().st_size} for p in d.iterdir() if p.is_file() and p.name!='receipt.json'}
 (d/'receipt.json').write_text(json.dumps(result,ensure_ascii=False,indent=2)+'\n')
 print(json.dumps({k:v for k,v in result.items() if k not in ['files','source_pins','artifacts','case_origins','commands']},ensure_ascii=False))
 print('RECEIPT_SHA256 '+sha(d/'receipt.json'))
 print('COMMANDS '+json.dumps([{'name':c['name'],'exit':c['exit']} for c in commands]))
