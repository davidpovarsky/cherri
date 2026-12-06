from pathlib import Path
import subprocess,json,hashlib,datetime,os,plistlib,shutil
root=Path('/Users/m1/builds/cherri-next-macos-accessibility-4343abda');r=root/'source';e=root/'evidence'/'original-output-controls-02';e.mkdir();shutil.copyfile(__file__,e/'producer.py')
go='/Users/m1/toolchains/go1.26.5/bin/go';env=os.environ.copy();env.update({'GOMAXPROCS':'2','GOCACHE':str(root/'go-cache'),'GOMODCACHE':'/Users/m1/caches/go-mod'})
product=['actions_macos_accessibility_sirikit.go','actions_std.go','internal/language/schema/generated_registry.go'];pins={p:hashlib.sha256((r/p).read_bytes()).hexdigest() for p in product}
old=Path('/Users/m1/builds/cherri-next-evernote-4343abda/bin/cherri-final');assert hashlib.sha256(old.read_bytes()).hexdigest()=='6b64d151f7a6f03456c4297a0883739756c23ef3fd7c9251253ada6b3980479d'
binary=root/'bin/cherri-producer-02';commands=[]
def run(name,cmd,timeout=35):
 start=datetime.datetime.now(datetime.timezone.utc).isoformat();p=subprocess.run(cmd,cwd=r,env=env,capture_output=True,timeout=timeout);(e/(name+'.stdout')).write_bytes(p.stdout);(e/(name+'.stderr')).write_bytes(p.stderr);commands.append({'name':name,'command':cmd,'exit':p.returncode,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat()});return p.returncode==0
try:
 if not run('build',[go,'build','-p','1','-o',str(binary),'.'],110):raise RuntimeError('build failed')
 prefix='shortcut "Synthetic macOS accessibility composition" {\ntarget: "macos"\nminVersion: "27.0"\n}\n'
 sources=[('candidate-v2',binary,prefix+'setMacHeadPointer("turn", state: false, showWhenRun: false)\n',[]),('candidate-legacy',binary,'#define mac true\nsetMacHeadPointer("turn", false, false)\n',['--legacy']),('original-no-output-control',old,prefix+'displaySleep()\n',[])]
 graphs={}
 for name,producer,source,flags in sources:
  p=e/(name+'.cherri');p.write_text(source)
  if not run(name,[str(producer),str(p),'--output',str(e/(name+'.shortcut')),'--skip-sign']+flags):raise RuntimeError(name+' failed')
  data=plistlib.loads((e/(name+'_unsigned.shortcut')).read_bytes());graphs[name]=data['WFWorkflowActions']
 status='completed'
except Exception as x:status=str(x);graphs=locals().get('graphs',{})
record={'status':status,'commands':commands,'product_pins':pins,'product_unchanged':all(hashlib.sha256((r/p).read_bytes()).hexdigest()==h for p,h in pins.items()),'binary_sha256':hashlib.sha256(binary.read_bytes()).hexdigest() if binary.exists() else None,'original_binary_sha256':hashlib.sha256(old.read_bytes()).hexdigest(),'graphs':graphs,'files':{p.name:{'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'bytes':p.stat().st_size} for p in e.iterdir() if p.is_file()}}
(e/'receipt.json').write_text(json.dumps(record,indent=2,sort_keys=True)+'\n');print(json.dumps(record))
