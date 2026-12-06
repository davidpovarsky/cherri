import pathlib,subprocess,os,json,hashlib,plistlib,shutil,datetime,copy
r=pathlib.Path('/Users/m1/builds/cherri-next-wordpress-4343abda');s=r/'source';ev=r/'evidence';d=ev/'final-native-empty-delta-08';d.mkdir()
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
names=['actions_builtin_wordpress.go','actions_std.go','action.go','text_parameter_codec.go','internal/language/analysis/analyzer.go','internal/language/analysis/wordpress_reference_args.go','semantic_import_planner.go','internal/language/schema/generated_registry.go','import_provenance.go','language_backend_adapter.go','language_typed_literal_adapter.go','shortcutgen.go','wordpress_native_test.go']
pins={n:sha(s/n) for n in names}
env=os.environ.copy();env.update({'GOCACHE':'/Users/m1/builds/cherri-next-macos-accessibility-4343abda/go-cache','GOMODCACHE':'/Users/m1/caches/go-mod','GOMAXPROCS':'2','GOTOOLCHAIN':'local','PATH':'/Users/m1/toolchains/go1.26.5/bin:'+env['PATH']})
binary=r/'bin/cherri-wordpress-final-08';go='/Users/m1/toolchains/go1.26.5/bin/go';commands=[]
def command(name,argv,timeout=300):
 c={'name':name,'argv':argv,'started':datetime.datetime.now(datetime.timezone.utc).isoformat()}
 with (d/(name+'.stdout')).open('wb') as out,(d/(name+'.stderr')).open('wb') as err:
  try:p=subprocess.run(argv,cwd=s,env=env,stdout=out,stderr=err,timeout=timeout);c['exit']=p.returncode
  except subprocess.TimeoutExpired:c.update({'exit':None,'timed_out':True})
 c['finished']=datetime.datetime.now(datetime.timezone.utc).isoformat();commands.append(c)
 (d/'commands.partial.json').write_text(json.dumps(commands,indent=2)+'\n')
 if c['exit']!=0:raise RuntimeError('command failed '+name+': '+(d/(name+'.stderr')).read_text()[-2000:])
def strict(a,b):
 if type(a)!=type(b):return False
 if isinstance(a,dict):return a.keys()==b.keys() and all(strict(a[k],b[k]) for k in a)
 if isinstance(a,list):return len(a)==len(b) and all(strict(x,y) for x,y in zip(a,b))
 return a==b
result={'started':datetime.datetime.now(datetime.timezone.utc).isoformat(),'source_pins':pins,'runtime_executed':False,'commands':commands,'scope':'Only original failed empty CustomFields native case is replayed; previously accepted five cases remain retained with explicit earlier producer scope.'}
try:
 command('build',[go,'build','-mod=readonly','-p=1','-o',str(binary),'.'])
 result['binary_sha256']=sha(binary)
 command('catalog',[str(binary),'--actions-json'],30)
 if (d/'catalog.stdout').read_bytes()!=(ev/'final-producer-native-05/catalog.stdout').read_bytes():raise RuntimeError('catalog changed unexpectedly')
 command('schema-verify',[go,'run','-mod=readonly','-p=1','./tools/language-schema','--catalog-file='+str(d/'catalog.stdout'),'--verify-generated'])
 original_src=s/'tests/apple-builtin-wordpress-boundaries-v2-20261206.cherri'
 src=d/'boundaries-v2.cherri';shutil.copy2(original_src,src)
 result['fixture_source_sha256']=sha(src)
 command('compile-boundaries',[str(binary),str(src),'--skip-sign'],45)
 out=d/'boundaries-v2_unsigned.shortcut';root=plistlib.loads(out.read_bytes())
 old=plistlib.loads((ev/'final-producer-native-06/boundaries-v2_unsigned.shortcut').read_bytes())
 control=plistlib.loads((ev/'original-empty-dictionary-01/original-empty_unsigned.shortcut').read_bytes())
 expected=next(a['WFWorkflowActionParameters']['WFItems'] for a in control['WFWorkflowActions'] if a['WFWorkflowActionIdentifier']=='is.workflow.actions.dictionary')
 adjusted=copy.deepcopy(old)
 adjusted['WFWorkflowActions'][1]['WFWorkflowActionParameters']['CustomFields']=expected
 if not strict(adjusted,root):raise RuntimeError('whole boundary workflow changed beyond empty CustomFields')
 result['whole_workflow_delta']='Only action index1 CustomFields changed from Value:{} to the original explicit empty WFDictionaryFieldValueItems array; all other actions/headers/scalar types identical.'
 case={'name':'boundaries-v2_1','id':'is.workflow.actions.wordpress.post','params':root['WFWorkflowActions'][1]['WFWorkflowActionParameters']}
 (d/'cases.json').write_text(json.dumps([case],ensure_ascii=False,indent=2)+'\n')
 probe=ev/'final-producer-native-06/probe.js'
 if sha(probe)!='9958204787d66c0f7b786931f0dcf703109d9221c54ff31cb0801acc5fec8c69':raise RuntimeError('probe changed')
 shutil.copy2(probe,d/'probe.js')
 command('native',['/usr/bin/osascript','-l','JavaScript',str(d/'probe.js'),str(d/'cases.json'),str(d/'native-output.json')],60)
 observations=json.loads((d/'native-output.json').read_text())
 if len(observations)!=1:raise RuntimeError('native delta count')
 obs=observations[0]
 if obs.get('error') or obs.get('isMissing') is not False or obs.get('name')!=case['name'] or obs.get('identifier')!=case['id'] or not strict(case['params'],obs.get('submitted')) or not strict(case['params'],obs.get('serialized')) or set(obs.get('validity',{}))!=set(case['params']) or any(v is not True for v in obs.get('validity',{}).values()):raise RuntimeError('native empty dictionary not retained exactly')
 result['native']={'cases':1,'parameter_states':len(case['params']),'preserved_exactly':True,'all_valid':True,'action_executed':False}
 result['status']='PASS'
except Exception as e:result.update({'status':'FAIL','error':str(e)})
finally:
 result['finished']=datetime.datetime.now(datetime.timezone.utc).isoformat();result['changed_source_files']=[n for n,h in pins.items() if not(s/n).exists() or sha(s/n)!=h]
 result['files']={p.name:{'sha256':sha(p),'bytes':p.stat().st_size} for p in d.iterdir() if p.is_file() and p.name!='receipt.json'}
 (d/'receipt.json').write_text(json.dumps(result,ensure_ascii=False,indent=2)+'\n')
 print(json.dumps({k:v for k,v in result.items() if k not in ['files','source_pins','commands']},ensure_ascii=False))
 print('RECEIPT_SHA256 '+sha(d/'receipt.json'));print('COMMANDS '+json.dumps([{'name':c['name'],'exit':c['exit']} for c in commands]))
