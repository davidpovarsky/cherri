from pathlib import Path
import datetime,hashlib,json,os,platform,subprocess,time
root=Path(__file__).resolve().parent
src=root/'src'
go='/Users/m1/toolchains/go1.26.5/bin/go'
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def git(*args):return subprocess.check_output(['git',*args],cwd=src,text=True).strip()
def state():
 files=git('ls-files','-z').split('\0')
 return {'commit':git('rev-parse','HEAD'),'tree':git('rev-parse','HEAD^{tree}'),'origin':git('remote','get-url','origin'),'status':git('status','--porcelain'),'files':{p:sha(src/p) for p in sorted(files) if p}}
before=state()
assert before['commit']=='bcc0095754e2cc0baaeb4d93dae172b8153b4716' and not before['status']
assert (src/'.git').is_dir() and not (src/'.git/objects/info/alternates').exists()
(root/'bin').mkdir()
env=dict(os.environ,GOCACHE=str(root/'go-cache'),GOMODCACHE='/Users/m1/caches/go-mod',GOTOOLCHAIN='local',CGO_ENABLED='0',GOMAXPROCS='2')
command=[go,'build','-mod=readonly','-p=2','-o',str(root/'bin/cherri'),'.']
receipt={'schema':'cherri-original-pure-build/1','startedUTC':datetime.datetime.now(datetime.timezone.utc).isoformat(),'sourceBefore':before,'command':command,'goVersion':subprocess.check_output([go,'version'],text=True).strip(),'goBinarySHA256':sha(Path(go)),'platform':platform.platform(),'machine':platform.machine(),'isolatedCache':env['GOCACHE'],'moduleCache':env['GOMODCACHE'],'CGO_ENABLED':'0','GOTOOLCHAIN':'local','historicalProducerAcceptanceInherited':False}
try:
 with (root/'build.stdout').open('wb') as out,(root/'build.stderr').open('wb') as err:
  p=subprocess.run(command,cwd=src,env=env,stdout=out,stderr=err,timeout=240)
 receipt['exitCode']=p.returncode
except subprocess.TimeoutExpired:
 receipt['exitCode']=None;receipt['timedOut']=True
receipt['sourceAfter']=state()
receipt['sourceUnchanged']=before==receipt['sourceAfter']
receipt['stdoutSHA256']=sha(root/'build.stdout');receipt['stderrSHA256']=sha(root/'build.stderr')
binary=root/'bin/cherri'
if binary.exists():receipt['binary']={'path':str(binary),'sha256':sha(binary),'bytes':binary.stat().st_size,'file':subprocess.check_output(['/usr/bin/file',str(binary)],text=True).strip()}
receipt['finishedUTC']=datetime.datetime.now(datetime.timezone.utc).isoformat()
receipt['status']='PASS_FRESH_ORIGINAL_PURE_BUILD' if receipt.get('exitCode')==0 and receipt['sourceUnchanged'] else 'FAIL'
(root/'build-receipt.json').write_text(json.dumps(receipt,indent=2,sort_keys=True)+'\n')
