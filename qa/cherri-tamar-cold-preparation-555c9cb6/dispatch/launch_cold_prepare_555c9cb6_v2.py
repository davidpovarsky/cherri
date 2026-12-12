from pathlib import Path
import subprocess, shlex, concurrent.futures, json, datetime, hashlib, sys, re, math

HERE = Path(__file__).resolve().parent
phase = sys.argv[1]
assert phase=='prepare'
controller_name = 'cold_dependency_prepare_2eac59ff_v2.py'
config_name = 'cold_dependency_prepare_2eac59ff-config-v2.json'
controller_sha = '6012e2f1b6932697a8577526a7e3d3f498a44320a180a06ae8e7f42205713f8a'
config_sha = '9005d2de72271ad5cd38367d2ee2b3966f145699bb54d0343b29c9a8779d9191'
def digest(p): return hashlib.sha256(Path(p).read_bytes()).hexdigest()
assert digest(HERE/controller_name) == controller_sha
assert digest(HERE/config_name) == config_sha
cfg = json.loads((HERE/config_name).read_text())
assert cfg['executionAuthorized'] and not cfg['preparedOnly'] and not cfg['CIHold'], 'Held preparation has no phase entry'
assert cfg['allowedPhase']==phase and cfg['sourceAcceptance'], 'Exact reviewed source and phase required'
boundary = json.loads((HERE/'COLD-CURRENT-PEERS.json').read_text())
now = datetime.datetime.now(datetime.timezone.utc)
assert 0 <= (now-datetime.datetime.fromisoformat(boundary['at'])).total_seconds() < 300
ssh = ['sudo','-n','-u','ubuntu','-H','ssh','-o','BatchMode=yes','-o','ConnectTimeout=5']
snapshot = '''import os,json,shutil,subprocess,datetime,sys
target=sys.argv[1]=='target'
def run(args):
 p=subprocess.run(args,text=True,capture_output=True,timeout=8)
 return {'rc':p.returncode,'stdout':p.stdout,'stderr':p.stderr}
j={'observedAt':datetime.datetime.now(datetime.timezone.utc).isoformat(),'hostname':os.uname().nodename,'diskFreeBytes':shutil.disk_usage('/Users/m1/builds').free,'memoryPressure':run(['/usr/bin/memory_pressure']),'pressureLevel':run(['/usr/sbin/sysctl','-n','kern.memorystatus_vm_pressure_level']),'cpuLoad':list(os.getloadavg())}
if target:
 p=run(['/bin/ps','-ww','-axo','pid=,ppid=,pgid=,args=']);assert p['rc']==0
 j['producerLines']=[x for x in p['stdout'].splitlines() if any(t in x for t in ['xcodebuild ','swift-frontend ','candidate_controller','cold_dependency_prepare_2eac59ff_v2.py','native2_mac2_diagnostic','cold_source_advance_2eac59ff','cold_dependency_prepare_2eac59ff','cold_app_bft_2eac59ff','owned_ipad_create_ready_555c9cb6','native2_session_acceptance_555c9cb6']) and 'python3 -c ' not in x]
else:j['producerLines']=[]
print(json.dumps(j))
'''
def fetch(host):
 command = 'python3 -c '+shlex.quote(snapshot)+' '+('target' if host=='scaleway-mac-2' else 'paired-read-only')
 p=subprocess.run(ssh+[host,command],capture_output=True,text=True,timeout=20)
 assert p.returncode==0,p.stderr
 j=json.loads(p.stdout);j['alias']=host;return j
with concurrent.futures.ThreadPoolExecutor(2) as pool: hosts=list(pool.map(fetch,['scaleway-mac','scaleway-mac-2']))
mac=hosts[1]
assert mac['hostname']==cfg['macHost']
assert mac['memoryPressure']['rc']==0 and mac['pressureLevel']['rc']==0
percent=int(re.search(r'free percentage:\s*(\d+)%',mac['memoryPressure']['stdout']).group(1))
own=cfg['phaseForecasts'][phase]
required_ram=(own['RAMGiB']+boundary['peerRAMGiB']+2.5)*1024**3
required_percent=max(25,math.ceil(required_ram/(16*1024**3)*100))
required_disk=int((own['incrementalDiskGiB']+boundary['peerDiskGiB']+2)*1024**3)
admission={'at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'phase':phase,'pairedHosts':hosts,'memoryFreePercent':percent,'requiredMemoryPercent':required_percent,'requiredFreeDiskBytes':required_disk,'peerBoundary':boundary,'legacyOtz6GiBExecutionOnlyClosureFreshlyRequired':True,'noFixedCPUOrJobCountGate':True}
stamp=datetime.datetime.now(datetime.timezone.utc).strftime('%Y%m%dT%H%M%S%fZ')
with (HERE/('CHERRI-TAMAR-COLD-'+phase+'-ADMISSION-'+stamp+'.json')).open('x') as f: json.dump(admission,f,indent=2)
assert int(mac['pressureLevel']['stdout'].strip())==1,('PRESSURE',mac['pressureLevel'])
assert percent>=required_percent,('MEMORY_FIT',percent,required_percent)
assert mac['diskFreeBytes']>required_disk,('DISK_FIT',mac['diskFreeBytes'],required_disk)
for line in mac['producerLines']:
 assert not any(token in line for token in [cfg['base'],cfg['effectivePlan']['derived'],cfg['effectivePlan']['sources']]),('PROTECTED_SOURCE_OR_CACHE_CONFLICT',line)
peer={'source':cfg['source'],'status':'ADMITTED_FOR_RECHECK','rootSourceGrant':'User and Tamar authorize only this sealed phase of exact2eac cold app-only QA preparation. Root coldV2 source/controller review0acd; original607/Core/355 and qualified05a0 helper preserved; actual diagnostic14 remains2FAIL with physicalclosureefd2. Current measured headroom plus real path conflicts, no producer-count gate or native/readiness replay.','manualMemoryAndCPUReviewSafe':True,'observedAt':datetime.datetime.now(datetime.timezone.utc).isoformat(),'pairedHosts':hosts,'peerRemainingGrowthBytes':int(boundary['peerDiskGiB']*1024**3),'peerRemainingRAMBytes':int(boundary['peerRAMGiB']*1024**3),'phase':phase,'requiredMemoryPercent':required_percent,'forecastBasis':boundary,'resourceMetric':'BFT original own-controller-and-child-group aggregate RSS, no simulator producer','noCPUOrJobCountCeiling':True}
remote = '''from pathlib import Path
import json,sys,hashlib,plistlib,subprocess,fcntl,os
j=json.load(sys.stdin);c=j['config'];phase=j['phase'];b=Path(c['base']);control=Path(c['controlPath'])
def sha(p):return hashlib.sha256(Path(p).read_bytes()).hexdigest()
assert sha(control/j['controllerName'])==j['controllerSHA256']
assert sha(control/j['configName'])==j['configSHA256']
assert sha(control/'owned_source_process_mac_v3_earlyexit.py')==c['macOwnedProcessHelperSHA256']
assert sha(control/c['sourceBundleName'])==c['sourceBundleSHA256']
assert sha(Path('/Users/m1/builds/cherri-native-release-a6320985/qa/native/native2-mac2-session-diagnostic14/physical-closure.json'))=='efd2b047cf4deb34945257a83ce79d50196c5bae47ba7df6326fe8c2b230ac6f'
for pid in [58960,60153]:
 try:os.kill(pid,0)
 except ProcessLookupError:pass
 else:raise RuntimeError('PRIOR_NATIVE_PROCESS_NOT_ABSENT:'+str(pid))
expected=c['previousSource'] if phase=='advance' else c['source']
r=subprocess.run(['/usr/bin/git','-C',str(b/'source'),'rev-parse','HEAD'],capture_output=True,text=True,timeout=5);assert r.returncode==0 and r.stdout.strip()==expected
r=subprocess.run(['/usr/bin/git','-C',str(b/'source'),'status','--porcelain=v1','--untracked-files=no'],capture_output=True,text=True,timeout=5);assert r.returncode==0 and not r.stdout
lock=Path('/Users/m1/.local/state/mac-storage/locks')/c['managedPlan']['workspace_lock_key']
with lock.open('r+b') as f:fcntl.flock(f,fcntl.LOCK_EX|fcntl.LOCK_NB);fcntl.flock(f,fcntl.LOCK_UN)
key=c['phaseEvidence'][phase];assert not (Path(c['evidenceRoot'])/key).exists()
pf=control/('peer-cold-2eac59ff-'+phase+'.json')
with pf.open('x') as f:json.dump(j['peer'],f,indent=2)
label='org.cherri.tamar.555c9cb6.'+key
launch=Path(c['evidenceRoot'])/('launch-'+key);launch.mkdir(parents=True,exist_ok=False)
plist=Path('/Users/m1/Library/LaunchAgents')/(label+'.plist')
argv=['/usr/bin/python3',str(control/j['controllerName']),phase]
value={'EnvironmentVariables':{'DEVELOPER_DIR':'/Applications/Xcode.app/Contents/Developer','PATH':'/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin','PYTHONUNBUFFERED':'1'},'KeepAlive':False,'Label':label,'LimitLoadToSessionType':'Aqua','ProcessType':'Interactive','ProgramArguments':argv,'RunAtLoad':True,'StandardErrorPath':str(launch/'stderr.log'),'StandardOutPath':str(launch/'stdout.log'),'WorkingDirectory':str(b)}
with plist.open('xb') as f:plistlib.dump(value,f)
assert plistlib.loads(plist.read_bytes())['ProgramArguments']==argv
(launch/'dispatch.json').write_text(json.dumps({'label':label,'plist':str(plist),'plistSHA256':sha(plist),'ProgramArguments':argv,'controllerSHA256':sha(control/j['controllerName']),'configurationSHA256':sha(control/j['configName']),'peer':j['peer']},indent=2))
r=subprocess.run(['/bin/launchctl','bootstrap','gui/501',str(plist)],capture_output=True,text=True,timeout=10)
print(json.dumps({'returncode':r.returncode,'stdout':r.stdout,'stderr':r.stderr,'label':label,'launch':str(launch)}))
'''
packet={'phase':phase,'config':cfg,'peer':peer,'controllerName':controller_name,'configName':config_name,'controllerSHA256':controller_sha,'configSHA256':config_sha}
p=subprocess.run(ssh+['scaleway-mac-2','python3 -c '+shlex.quote(remote)],input=json.dumps(packet),capture_output=True,text=True,timeout=25)
with (HERE/('CHERRI-TAMAR-COLD-'+phase+'-DISPATCH-'+stamp+'.stdout.original')).open('x') as f:f.write(p.stdout)
with (HERE/('CHERRI-TAMAR-COLD-'+phase+'-DISPATCH-'+stamp+'.stderr.original')).open('x') as f:f.write(p.stderr)
assert p.returncode==0,p.stderr
print(json.dumps({'phase':phase,'memoryFreePercent':percent,'requiredMemoryPercent':required_percent,'freeDiskBytes':mac['diskFreeBytes'],'requiredFreeDiskBytes':required_disk,'dispatch':json.loads(p.stdout)}))
