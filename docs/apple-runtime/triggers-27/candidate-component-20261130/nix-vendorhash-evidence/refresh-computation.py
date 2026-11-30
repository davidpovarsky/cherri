from pathlib import Path
import subprocess,os,hashlib,json,time,base64,struct,stat
root=Path('/var/cache/cherri-staged-release-20261130/source')
task=Path('/mnt/development/projects/caches/cherri-nix-vendorhash-20261130')
evidence=Path('/var/cache/cherri-staged-release-20261130/nix-vendorhash-evidence')
go='/mnt/development/tooling/cherri-go/mod/golang.org/toolchain@v0.0.1-go1.24.13.linux-arm64/bin/go'
before={p:hashlib.sha256((root/p).read_bytes()).hexdigest() for p in ['go.mod','go.sum']}
command=['runuser','-u','ubuntu','--','env','GOTOOLCHAIN=local','GOWORK=off','GOPROXY=off','GOSUMDB=off','GOFLAGS=','GOMAXPROCS=2','GOCACHE=/mnt/development/tooling/cherri-go/runtime-persistent-20261123/build-cache-restored-20261125','GOMODCACHE=/mnt/development/tooling/cherri-go/mod','GOTMPDIR=/mnt/development/projects/caches/cherri-staged-go-tmp-20261130',go,'mod','vendor','-o',str(task/'vendor')]
if not json.loads((evidence/'baseline-result.json').read_text())['baseline_hash_matches']: raise RuntimeError('Required old-hash control did not pass')
source_head=subprocess.run(['runuser','-u','ubuntu','--','git','-C',str(root),'rev-parse','HEAD'],capture_output=True,text=True,check=True).stdout.strip()
start=time.time()
with (evidence/'refresh-vendor.log').open('w') as log:
 p=subprocess.run(command,cwd=root,stdout=log,stderr=subprocess.STDOUT,timeout=240)
after={p:hashlib.sha256((root/p).read_bytes()).hexdigest() for p in ['go.mod','go.sum']}
receipt={'command':command,'returncode':p.returncode,'duration_seconds':round(time.time()-start,3),'root_before':before,'root_after':after,'unchanged':before==after,'root_vendor_exists':(root/'vendor').exists()}
if p.returncode or before!=after or (root/'vendor').exists():
 (evidence/'refresh-result.json').write_text(json.dumps(receipt,indent=2)+'\n')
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
receipt['source_head']=source_head
receipt['previous_verified_current_hash']=json.loads((evidence/'current-result.json').read_text())['vendorHash']
receipt['previous_current_receipt_sha256']=hashlib.sha256((evidence/'current-result.json').read_bytes()).hexdigest()
receipt['validated_baseline_hash']=json.loads((evidence/'baseline-result.json').read_text())['vendorHash']
old={f['path']:f for f in json.loads((evidence/'current-manifest.json').read_text())}
new={f['path']:f for f in manifest}
receipt['vendor_changes']=[{'path':p,'before':old.get(p),'after':new.get(p)} for p in sorted(old.keys()|new.keys()) if old.get(p)!=new.get(p)]
receipt['only_expected_changed_path']=[row['path'] for row in receipt['vendor_changes']]==['howett.net/plist/LOCAL_PATCH.md']
(evidence/'refresh-manifest.json').write_text(json.dumps(manifest,indent=2)+'\n')
(evidence/'refresh-result.json').write_text(json.dumps(receipt,indent=2)+'\n')
print(json.dumps(receipt),flush=True)

import shutil
if task.parent!=Path('/mnt/development/projects/caches') or not (task/'vendor'/'modules.txt').is_file(): raise RuntimeError('Unexpected cleanup target')
shutil.rmtree(task/'vendor')
receipt['own_vendor_output_removed']=not (task/'vendor').exists()
(evidence/'refresh-result.json').write_text(json.dumps(receipt,indent=2)+'\n')
print('Cleaned own reproducible vendor output',flush=True)
