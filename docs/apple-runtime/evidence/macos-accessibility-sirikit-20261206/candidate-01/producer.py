from pathlib import Path
import json,subprocess,hashlib,datetime,os,time,shutil,re,tarfile
root=Path('/Users/m1/builds/cherri-next-macos-accessibility-4343abda');r=root/'source';e=root/'evidence'/'candidate-01';e.mkdir();shutil.copyfile(__file__,e/'producer.py')
paths=['actions_macos_accessibility_sirikit.go','actions_std.go','internal/language/schema/generated_registry.go','macos_accessibility_sirikit_test.go','tests/apple-macos-accessibility-metadata-20261205.json','tests/apple-macos-accessibility-source-20261205.json','action.go','text_parameter_codec.go','semantic_import_planner.go','import_provenance.go','internal/language/analysis/analyzer.go','tools/language-schema/main.go','derived_uuid_test.go']
pins={p:hashlib.sha256((r/p).read_bytes()).hexdigest() for p in paths};(e/'input-manifest.json').write_text(json.dumps(pins,indent=2,sort_keys=True)+'\n')
with tarfile.open(e/'source-inputs.tar.gz','w:gz') as archive:
 for p in paths:archive.add(r/p,arcname=p)
assert not subprocess.check_output(['git','ls-files','--deleted'],cwd=r,text=True)
go='/Users/m1/toolchains/go1.26.5/bin/go';env=os.environ.copy();env.update({'GOMAXPROCS':'2','GOCACHE':str(root/'go-cache'),'GOMODCACHE':'/Users/m1/caches/go-mod'})
cmd=[go,'test','-p','1','-count=1','-timeout','5m','-json','-run','^TestMacOSAccessibilitySiriKit','.'];start=datetime.datetime.now(datetime.timezone.utc).isoformat();t=time.monotonic()
with (e/'stdout.jsonl').open('wb') as out,(e/'stderr').open('wb') as err:
 try:p=subprocess.run(cmd,cwd=r,env=env,stdout=out,stderr=err,timeout=350);rc=p.returncode;status='completed'
 except subprocess.TimeoutExpired:rc=None;status='timeout'
events=[]
for line in (e/'stdout.jsonl').read_text().splitlines():
 try:
  x=json.loads(line)
  if x.get('Test'):events.append(x)
 except ValueError:pass
counts={k:sum(x.get('Action')==k for x in events) for k in ['run','pass','fail','skip']};failed=[x['Test'] for x in events if x.get('Action')=='fail'];strict=[x['Test'] for x in events if x.get('Action')=='pass' and re.search(r'/[12]/(hybrid|lossless)/(legacy|v2)$',x['Test'])]
record={'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'duration_seconds':time.monotonic()-t,'command':cmd,'exit':rc,'status':status,'counts':counts,'unique_run_names':len(set(x['Test'] for x in events if x.get('Action')=='run')),'strict_pass_cells':len(strict),'failed_names':failed,'input_pins':pins,'inputs_unchanged':all(hashlib.sha256((r/p).read_bytes()).hexdigest()==v for p,v in pins.items()),'deleted_after':subprocess.check_output(['git','ls-files','--deleted'],cwd=r,text=True),'files':{p.name:{'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'bytes':p.stat().st_size} for p in e.iterdir() if p.is_file()}}
(e/'receipt.json').write_text(json.dumps(record,indent=2,sort_keys=True)+'\n');print(json.dumps(record))
errors=[x.get('Output','').strip() for x in events if 'macos_accessibility_sirikit_test.go:' in x.get('Output','')];print(json.dumps({'errors':errors[:25],'error_count':len(errors),'stderr':(e/'stderr').read_text()[:3000]}))
