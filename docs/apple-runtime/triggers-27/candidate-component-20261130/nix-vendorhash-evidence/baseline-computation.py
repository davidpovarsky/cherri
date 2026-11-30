from pathlib import Path
import subprocess,os,hashlib,json,time,base64,struct,stat
root=Path('/var/cache/cherri-staged-release-20261130/source')
task=Path('/mnt/development/projects/caches/cherri-nix-vendorhash-20261130')
evidence=Path('/var/cache/cherri-staged-release-20261130/nix-vendorhash-evidence')
go='/mnt/development/tooling/cherri-go/mod/golang.org/toolchain@v0.0.1-go1.24.13.linux-arm64/bin/go'
before={p:hashlib.sha256((root/p).read_bytes()).hexdigest() for p in ['go.mod','go.sum']}
command=['runuser','-u','ubuntu','--','env','GOTOOLCHAIN=local','GOWORK=off','GOPROXY=off','GOSUMDB=off','GOFLAGS=','GOMAXPROCS=2','GOCACHE=/mnt/development/tooling/cherri-go/runtime-persistent-20261123/build-cache-restored-20261125','GOMODCACHE=/mnt/development/tooling/cherri-go/mod','GOTMPDIR=/mnt/development/projects/caches/cherri-staged-go-tmp-20261130',go,'mod','vendor','-modfile='+str(task/'baseline.mod'),'-o',str(task/'vendor')]
start=time.time()
with (evidence/'baseline-vendor.log').open('w') as log:
 p=subprocess.run(command,cwd=root,stdout=log,stderr=subprocess.STDOUT,timeout=240)
after={p:hashlib.sha256((root/p).read_bytes()).hexdigest() for p in ['go.mod','go.sum']}
receipt={'command':command,'returncode':p.returncode,'duration_seconds':round(time.time()-start,3),'root_before':before,'root_after':after,'unchanged':before==after,'root_vendor_exists':(root/'vendor').exists()}
if p.returncode or before!=after or (root/'vendor').exists():
 (evidence/'baseline-result.json').write_text(json.dumps(receipt,indent=2)+'\n')
 print(json.dumps(receipt),flush=True)
 raise RuntimeError('Baseline vendor command failed or source mutation observed')
digest=hashlib.sha256();manifest=[];nar_bytes=0
def raw(data):
 global nar_bytes
 digest.update(data);nar_bytes+=len(data)
def string(value):
 data=value if isinstance(value,bytes) else value.encode()
 raw(struct.pack('<Q',len(data)));raw(data);raw(b'\0'*((-len(data))%8))
def visit(path,relative):
 mode=path.lstat().st_mode
 string('(');string('type')
 if stat.S_ISDIR(mode):
  string('directory')
  for entry in sorted(path.iterdir(),key=lambda p:os.fsencode(p.name)):
   string('entry');string('(');string('name');string(os.fsencode(entry.name));string('node')
   visit(entry,relative+'/'+entry.name if relative else entry.name);string(')')
 elif stat.S_ISREG(mode):
  string('regular')
  executable=bool(mode&stat.S_IXUSR)
  if executable:string('executable');string('')
  string('contents')
  size=path.stat().st_size;raw(struct.pack('<Q',size));filehash=hashlib.sha256();total=0
  with path.open('rb') as f:
   while True:
    data=f.read(1024*1024)
    if not data:break
    filehash.update(data);raw(data);total+=len(data)
  if total!=size:raise RuntimeError('File changed during hashing: '+str(path))
  raw(b'\0'*((-size)%8))
  manifest.append({'path':relative,'bytes':size,'executable':executable,'sha256':filehash.hexdigest()})
 elif stat.S_ISLNK(mode):
  target=os.readlink(path);string('symlink');string('target');string(os.fsencode(target))
  manifest.append({'path':relative,'symlink':target})
 else:raise RuntimeError('Unsupported file type: '+str(path))
 string(')')
string('nix-archive-1');visit(task/'vendor','')
receipt.update({'nar_sha256':digest.hexdigest(),'vendorHash':'sha256-'+base64.b64encode(digest.digest()).decode(),'nar_bytes':nar_bytes,'files':len(manifest),'file_bytes':sum(f.get('bytes',0) for f in manifest)})
receipt['baseline_hash_matches']=receipt['vendorHash']=='sha256-5hACp6B2eO82pv470E/dIMbKAO1Z/PI978pSzOB7Wtk='
(evidence/'baseline-manifest.json').write_text(json.dumps(manifest,indent=2)+'\n')
(evidence/'baseline-result.json').write_text(json.dumps(receipt,indent=2)+'\n')
print(json.dumps(receipt),flush=True)
