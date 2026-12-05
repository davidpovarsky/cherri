import pathlib,subprocess,json,hashlib,datetime,plistlib,shutil
root=pathlib.Path('/Users/m1/builds/cherri-next-evernote-4343abda');src=root/'source';ev=root/'evidence/native-state-02';ev.mkdir(exist_ok=False)
shutil.copyfile(__file__,ev/'producer.py')
binary=root/'bin/cherri-native-01';pin='5302b4171c6c15fa913952eb39501ec4a7f1c58ec9d58ea0f25e2bf1bbb4c349';assert hashlib.sha256(binary.read_bytes()).hexdigest()==pin
probe=src/'tests/apple-builtin-sharing-native-probe-20261205.js';assert hashlib.sha256(probe.read_bytes()).hexdigest()=='9958204787d66c0f7b786931f0dcf703109d9221c54ff31cb0801acc5fec8c69'
shutil.copyfile(probe,ev/'probe.js')
sources={
'workflow':'let note = createEvernoteNote(ShortcutInput, title: "Synthetic כותרת")\nlet appended = appendToEvernote(ShortcutInput, title: "Synthetic note", mode: "Prepend")\nlet found = getEvernoteNotes("Synthetic", count: 3)\ngetEvernoteNoteLink(note, inAppLink: true)\ndeleteEvernoteNotes(found)\n',
'dynamic':'appendToEvernote(ShortcutInput, mode: ShortcutInput)\ngetEvernoteNotes(count: ShortcutInput)\ngetEvernoteNoteLink(ShortcutInput, inAppLink: ShortcutInput)\n',
'numbers':'getEvernoteNotes(count: 0)\ngetEvernoteNotes(count: 2.5)\n'
}
rec={'start':datetime.datetime.now(datetime.timezone.utc).isoformat(),'operation':'Compile synthetic V2 data then inspect native parameter states only; no account enumeration or action execution','runtime_executed':False,'binary_sha256':pin,'prior_attempt':'native-state-01 retained E_LEGACY_SYNTAX before native probe; corrected fixture syntax only','commands':[]}
def command(name,argv,timeout):
 a={'name':name,'argv':argv,'started_utc':datetime.datetime.now(datetime.timezone.utc).isoformat()}
 try:
  r=subprocess.run(argv,cwd=src,capture_output=True,timeout=timeout);a['exit']=r.returncode
  (ev/(name+'.stdout')).write_bytes(r.stdout);(ev/(name+'.stderr')).write_bytes(r.stderr)
 except subprocess.TimeoutExpired as e:
  a['exit']=None;a['timeout']=True;(ev/(name+'.stdout')).write_bytes(e.stdout or b'');(ev/(name+'.stderr')).write_bytes(e.stderr or b'')
 a['finished_utc']=datetime.datetime.now(datetime.timezone.utc).isoformat();rec['commands'].append(a);return a.get('exit')==0
cases=[]
meta=json.loads((src/'tests/apple-builtin-evernote-metadata-20261205.json').read_text())
for name,s in sources.items():
 p=ev/(name+'.cherri');p.write_text(s)
 if not command('compile-'+name,[str(binary),str(p),'--output',str(ev/(name+'.shortcut')),'--skip-sign'],30):break
 value=plistlib.loads((ev/(name+'_unsigned.shortcut')).read_bytes())
 for i,row in enumerate(value['WFWorkflowActions']):
  identifier=row['WFWorkflowActionIdentifier']
  if identifier not in meta['actions']:continue
  allowed={p['key'] for p in meta['actions'][identifier]['parameters']}
  params={k:v for k,v in row.get('WFWorkflowActionParameters',{}).items() if k in allowed}
  cases.append({'name':'compiled_'+name+'_'+str(i),'id':identifier,'params':params})
if len(rec['commands'])==3 and all(x['exit']==0 for x in rec['commands']):
 ref={'WFSerializationType':'WFTextTokenAttachment','Value':{'Type':'Variable','VariableName':'Synthetic external value'}}
 cases.extend([
  {'name':'symbolic_mode','id':'is.workflow.actions.evernote.append','params':{'WFEvernoteWriteMode':ref}},
  {'name':'symbolic_count','id':'is.workflow.actions.evernote.get','params':{'WFEvernoteNotesCount':ref}},
  {'name':'symbolic_bool','id':'is.workflow.actions.evernote.getlink','params':{'WFEvernoteShareInAppLink':ref}}
 ])
 (ev/'cases.json').write_text(json.dumps(cases,indent=2,ensure_ascii=False)+'\n')
 command('native-state',['/usr/bin/osascript','-l','JavaScript',str(ev/'probe.js'),str(ev/'cases.json'),str(ev/'native-output.json')],30)
rec['end']=datetime.datetime.now(datetime.timezone.utc).isoformat()
rec['files']={p.name:{'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'bytes':p.stat().st_size} for p in ev.iterdir() if p.is_file()}
if (ev/'native-output.json').exists():
 data=json.loads((ev/'native-output.json').read_text());rec['case_count']=len(data);rec['parameter_observations']=sum(len(x['submitted']) for x in data)
 rec['state_failures']=[{'name':x['name'],'error':x.get('error'),'isMissing':x.get('isMissing'),'validity':x.get('validity'),'submitted':x.get('submitted'),'serialized':x.get('serialized')} for x in data if x.get('error') or x.get('isMissing') or len(x.get('validity',{}))!=len(x['submitted']) or not all(x.get('validity',{}).values()) or x.get('submitted')!=x.get('serialized')]
(ev/'receipt.json').write_text(json.dumps(rec,indent=2)+'\n');print(json.dumps(rec))
