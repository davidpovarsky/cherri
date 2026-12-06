from pathlib import Path
import json,subprocess,hashlib,datetime,os,re,shutil,tarfile
root=Path('/Users/m1/builds/cherri-next-macos-accessibility-4343abda');r=root/'source';e=root/'evidence'/'candidate-02-delta';e.mkdir();shutil.copyfile(__file__,e/'producer.py')
pins=json.loads((root/'evidence/candidate-01/input-manifest.json').read_text());pins={p:hashlib.sha256((r/p).read_bytes()).hexdigest() for p in pins};assert pins['macos_accessibility_sirikit_test.go']=='3b3cea5c813459318e152e8265765bb4a03c44b3e58eda6370682219a7f7b9fd';(e/'input-manifest.json').write_text(json.dumps(pins,indent=2,sort_keys=True)+'\n')
with tarfile.open(e/'source-inputs.tar.gz','w:gz') as archive:
 for p in pins:archive.add(r/p,arcname=p)
go='/Users/m1/toolchains/go1.26.5/bin/go';env=os.environ.copy();env.update({'GOMAXPROCS':'2','GOCACHE':str(root/'go-cache'),'GOMODCACHE':'/Users/m1/caches/go-mod'})
selectors=[('v2-callable','^TestMacOSAccessibilitySiriKitCallable$/^setMac.*/^legacy_false$'),('background-source','^TestMacOSAccessibilitySiriKitNativeContract$/^setMacBackgroundSounds$'),('native-omission','^TestMacOSAccessibilitySiriKitNativeOmittedOperation$')]
commands=[];all_events=[]
for name,selector in selectors:
 cmd=[go,'test','-p','1','-count=1','-timeout','90s','-json','-run',selector,'.'];start=datetime.datetime.now(datetime.timezone.utc).isoformat()
 with (e/(name+'.stdout.jsonl')).open('wb') as out,(e/(name+'.stderr')).open('wb') as err:
  try:q=subprocess.run(cmd,cwd=r,env=env,stdout=out,stderr=err,timeout=105);rc=q.returncode
  except subprocess.TimeoutExpired:rc=None
 events=[]
 for line in (e/(name+'.stdout.jsonl')).read_text().splitlines():
  try:
   x=json.loads(line)
   if x.get('Test'):events.append(x)
  except ValueError:pass
 all_events+=events;counts={k:sum(x.get('Action')==k for x in events) for k in ['run','pass','fail','skip']}
 commands.append({'name':name,'command':cmd,'exit':rc,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'counts':counts})
 if rc:break
counts={k:sum(x.get('Action')==k for x in all_events) for k in ['run','pass','fail','skip']}
rec={'commands':commands,'counts':counts,'unique_run_names':len(set(x['Test'] for x in all_events if x.get('Action')=='run')),'strict_pass_cells':sum(x.get('Action')=='pass' and bool(re.search(r'/[12]/(hybrid|lossless)/(legacy|v2)$',x['Test'])) for x in all_events),'failed_names':[x['Test'] for x in all_events if x.get('Action')=='fail'],'source_pins':pins,'inputs_unchanged':all(hashlib.sha256((r/p).read_bytes()).hexdigest()==h for p,h in pins.items()),'files':{p.name:{'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'bytes':p.stat().st_size} for p in e.iterdir() if p.is_file()}}
(e/'receipt.json').write_text(json.dumps(rec,indent=2,sort_keys=True)+'\n');print(json.dumps(rec));print(json.dumps({'errors':[x.get('Output','').strip() for x in all_events if 'macos_accessibility_sirikit_test.go:' in x.get('Output','')][:20]}))
