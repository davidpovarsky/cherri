import pathlib,subprocess,os,json,hashlib,datetime,sys,collections
root=pathlib.Path('/Users/m1/builds/cherri-next-wordpress-4343abda')
src=root/'source'
label,pattern=sys.argv[1:3]
out=root/'evidence'/label
out.mkdir(parents=True,exist_ok=False)
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
paths=sorted(p for p in src.rglob('*.go') if '.git' not in p.parts)
paths += [src/'go.mod',src/'go.sum']
paths += sorted(p for p in (src/'tests').glob('apple-builtin-wordpress-*') if p.is_file())
pins={str(p.relative_to(src)):sha(p) for p in paths}
(out/'input-manifest.json').write_text(json.dumps(pins,sort_keys=True,indent=2)+'\n')
env=os.environ.copy()
env.update({'GOCACHE':'/Users/m1/builds/cherri-next-macos-accessibility-4343abda/go-cache','GOMODCACHE':'/Users/m1/caches/go-mod','GOMAXPROCS':'2','GOTOOLCHAIN':'local'})
cmd=['/Users/m1/toolchains/go1.26.5/bin/go','test','-mod=readonly','-p=1','-count=1','-json','-run',pattern,'.']
started=datetime.datetime.now(datetime.timezone.utc).isoformat()
with (out/'stdout.jsonl').open('wb') as stdout,(out/'stderr.txt').open('wb') as stderr:
 r=subprocess.run(cmd,cwd=src,env=env,stdout=stdout,stderr=stderr,timeout=900)
events=[]
for line in (out/'stdout.jsonl').read_text().splitlines():
 try:d=json.loads(line)
 except:continue
 if d.get('Test') and d.get('Action') in ['run','pass','fail','skip']:events.append({'test':d['Test'],'action':d['Action']})
changed=[str(p.relative_to(src)) for p in paths if not p.exists() or sha(p)!=pins[str(p.relative_to(src))]]
receipt={'started':started,'finished':datetime.datetime.now(datetime.timezone.utc).isoformat(),'command':cmd,'cwd':str(src),'environment':{k:env[k] for k in ['GOCACHE','GOMODCACHE','GOMAXPROCS','GOTOOLCHAIN']},'exit_code':r.returncode,'input_count':len(pins),'input_manifest_sha256':sha(out/'input-manifest.json'),'changed_inputs':changed,'counts':dict(collections.Counter(e['action'] for e in events)),'events':events,'files':{p.name:{'sha256':sha(p),'bytes':p.stat().st_size} for p in [out/'stdout.jsonl',out/'stderr.txt']}}
p=out/'receipt.json';p.write_text(json.dumps(receipt,ensure_ascii=False,indent=2)+'\n')
print(json.dumps({k:v for k,v in receipt.items() if k!='events'}))
print('RECEIPT_SHA256 '+sha(p))
if r.returncode:
 failnames=[e['test'] for e in events if e['action']=='fail'];print('FAILED '+json.dumps(failnames))
 lines=(out/'stdout.jsonl').read_text().splitlines()
 outputs=[json.loads(x).get('Output','') for x in lines if x.startswith('{')]
 print('FAILURE_TAIL '+''.join(outputs)[-10000:])

sys.exit(r.returncode)
