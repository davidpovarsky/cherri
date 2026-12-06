from pathlib import Path
import subprocess,json,hashlib,datetime,plistlib,shutil
root=Path('/Users/m1/builds/cherri-next-macos-accessibility-4343abda');src=root/'source';e=root/'evidence'/'native-final-producer-03';e.mkdir();shutil.copyfile(__file__,e/'producer.py')
binary=root/'bin/cherri-producer-02';pin='e20976c7630741723c9ad97342d79cbef72ed536d156bcfd2125f67b2066e541';assert hashlib.sha256(binary.read_bytes()).hexdigest()==pin
old=json.loads((root/'evidence/original-output-controls-02/receipt.json').read_text());pins=old['product_pins'];assert all(hashlib.sha256((src/p).read_bytes()).hexdigest()==h for p,h in pins.items())
probe=root/'evidence/native-state-discovery-02/probe.js';assert hashlib.sha256(probe.read_bytes()).hexdigest()=='3e527dab3b576b78ec1f0701c9c1a1a12d4ed9a69a3d5c4898fd8b81b31f7cc4';shutil.copyfile(probe,e/'probe.js')
rows=json.loads((root/'evidence/callable-map.json').read_text());ids={x['identifier'] for x in rows};prefix='shortcut "Synthetic macOS accessibility native qualification" {\ntarget: "macos"\nminVersion: "27.0"\n}\n'
sources={'family':prefix+''.join(x['name']+'("turn", state: false, showWhenRun: false)\n' for x in rows),'relationship':prefix+'setMacHeadPointer("toggle", showWhenRun: false)\nsetMacHeadPointer("turn", state: true, showWhenRun: true)\n','dynamic':prefix+'let enabled = getVariable(ShortcutInput)\nsetMacHeadPointer("turn", state: ShortcutInput, showWhenRun: ShortcutInput)\nsetMacHeadPointer("turn", state: enabled, showWhenRun: enabled)\n','ask':prefix+'setMacHeadPointer("turn", state: Ask, showWhenRun: Ask)\n'}
record={'start':datetime.datetime.now(datetime.timezone.utc).isoformat(),'binary_sha256':pin,'product_pins':pins,'scope':'Actual final-product V2 compiler outputs inspected through original native parameter states; no action/settings execution, no account calls. Each native phase checkpoints progress.','commands':[]};cases=[]
def command(name,cmd,timeout):
 start=datetime.datetime.now(datetime.timezone.utc).isoformat()
 try:p=subprocess.run(cmd,cwd=src,capture_output=True,timeout=timeout);rc=p.returncode;out=p.stdout;err=p.stderr;status='completed'
 except subprocess.TimeoutExpired as x:rc=None;out=x.stdout or b'';err=x.stderr or b'';status='timeout'
 (e/(name+'.stdout')).write_bytes(out);(e/(name+'.stderr')).write_bytes(err);record['commands'].append({'name':name,'command':cmd,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'exit':rc,'status':status});return rc==0
for name,s in sources.items():
 p=e/(name+'.cherri');p.write_text(s)
 if not command('compile-'+name,[str(binary),str(p),'--output',str(e/(name+'.shortcut')),'--skip-sign'],25):continue
 workflow=plistlib.loads((e/(name+'_unsigned.shortcut')).read_bytes())
 for i,a in enumerate(workflow['WFWorkflowActions']):
  if a['WFWorkflowActionIdentifier'] not in ids:continue
  params={k:v for k,v in a.get('WFWorkflowActionParameters',{}).items() if k in ['operation','state','ShowWhenRun']}
  cases.append({'name':'compiled_'+name+'_'+str(i),'id':a['WFWorkflowActionIdentifier'],'params':params})
(e/'cases.json').write_text(json.dumps(cases,indent=2,sort_keys=True)+'\n')
command('native-state',['/usr/bin/osascript','-l','JavaScript',str(e/'probe.js'),str(e/'cases.json'),str(e/'native-output.json'),str(e/'native-progress.json')],120)
if (e/'native-output.json').exists():
 data=json.loads((e/'native-output.json').read_text());record['native_completed']=True
elif (e/'native-progress.json').exists():
 progress=json.loads((e/'native-progress.json').read_text());data=progress.get('completed',[]);record['native_completed']=False;record['last_native_stage']=progress.get('stage');record['last_native_extra']=progress.get('extra')
else:data=[];record['native_completed']=False
record['submitted_cases']=len(cases);record['retained_cases']=len(data);record['fully_observed_cases']=sum(x.get('isMissing')==False and not x.get('error') and len(x.get('validity',{}))==len(x['submitted']) and all(x.get('validity',{}).values()) and x.get('serialized')==x['submitted'] for x in data);record['retained_states']=sum(len(x.get('validity',{})) for x in data)
record['state_failures']=[x for x in data if x.get('error') or x.get('isMissing')!=False or len(x.get('validity',{}))!=len(x['submitted']) or not all(x.get('validity',{}).values()) or x.get('serialized')!=x['submitted']]
record['end']=datetime.datetime.now(datetime.timezone.utc).isoformat();record['product_unchanged']=all(hashlib.sha256((src/p).read_bytes()).hexdigest()==h for p,h in pins.items());record['files']={p.name:{'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'bytes':p.stat().st_size} for p in e.iterdir() if p.is_file()};(e/'receipt.json').write_text(json.dumps(record,indent=2,sort_keys=True)+'\n');print(json.dumps(record))
