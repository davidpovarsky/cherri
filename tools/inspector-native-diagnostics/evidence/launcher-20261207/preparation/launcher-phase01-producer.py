#!/usr/bin/env python3
"""One original Inspector witness diagnostic; all acceptance flags stay false."""
import datetime as dt
import fcntl
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import plistlib
import re
import shutil
import signal
import socket
import subprocess
import sys
import time

sys.dont_write_bytecode = True
ROOT = Path('/Users/m1/builds/cherri-continuous-inspector-launch-11243ca6')
PREVIOUS = Path('/Users/m1/builds/cherri-final-inspector-af233cf2')
OLD = Path('/Users/m1/builds/cherri-next-inspector-observed-import-4343abda')
DEVICE = '03100A57-3D45-4E53-BE26-2C66BD48E694'
HOST = '109bcd84-6a7a-475f-9c53-0cf427912d04'
OWNER = Path('/Users/m1/builds/cherri-next-inspector-capture-4343abda/runs/inspector-01/phase-device-01/owner-record.json')
DEVICE_PLIST = Path('/Users/m1/Library/Developer/CoreSimulator/Devices') / DEVICE / 'device.plist'
LEASE_ROOT = Path('/Users/m1/.local/state/mac-storage/leases')
LOCK_ROOT = Path('/Users/m1/.local/state/mac-storage/locks')
LEASE = LEASE_ROOT / 'cherri-continuous-inspector-launcher-11243ca6-phase01.json'
OUT = ROOT / 'evidence/launcher-phase01'
WRAPPER = ROOT / 'source/sample_owned_launcher.py'
EXECUTABLE = PREVIOUS / 'evidence/serialization-build01/owned-stored-graph-witness'
ORIGINAL_SOURCE = PREVIOUS / 'source-serialization-observation01/owned_stored_graph_witness.m'
INPUTS = OLD / 'evidence/verification-source-inputs01'
START = time.monotonic()


def now():
    return dt.datetime.now(dt.timezone.utc).isoformat()


def sha(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def write(path, value):
    Path(path).write_text(json.dumps(value, sort_keys=True, indent=2, default=str) + '\n')


def require(value, reason):
    if not value:
        raise ValueError(reason)


def tiny(argv):
    p = subprocess.run(argv, capture_output=True, text=True, timeout=8)
    require(p.returncode == 0, 'OBSERVATION_FAILED:' + str(argv))
    return p.stdout


def device():
    require(DEVICE_PLIST.resolve(strict=True) == DEVICE_PLIST, 'DEVICE_SYMLINK')
    value = plistlib.loads(DEVICE_PLIST.read_bytes())
    require(value['UDID'] == DEVICE and value['name'] == 'Cherri Inspector 4343abda isolated iPad'
            and value['runtime'] == 'com.apple.CoreSimulator.SimRuntime.iOS-27-0'
            and value['deviceType'] == 'com.apple.CoreSimulator.SimDeviceType.iPad-mini-A17-Pro'
            and value['isDeleted'] is False, 'OWN_DEVICE_IDENTITY')
    return value


def observe(boot):
    memory = tiny(['/usr/bin/memory_pressure', '-Q'])
    match = re.search(r'System-wide memory free percentage:\s*(\d+)%', memory)
    require(match is not None, 'ORIGINAL_MEMORY_METRIC')
    total = int(tiny(['/usr/sbin/sysctl', '-n', 'hw.memsize']))
    process_text = tiny(['/bin/ps', '-axo', 'uid=,pid=,ppid=,comm='])
    user_count = sum(1 for line in process_text.splitlines() if line.split()[0] == str(os.getuid()))
    selected = [line for line in process_text.splitlines() if any(name in line for name in
        ['xcodebuild', 'swift-frontend', 'clang', 'owned-stored-graph-witness', 'xctest'])]
    terminal = {'finished', 'failed', 'completed', 'done', 'closed', 'released', 'stopped', 'cancelled', 'canceled'}
    leases = []
    foreign_disk = foreign_memory = 0
    for path in LEASE_ROOT.glob('*.json'):
        if path == LEASE:
            continue
        value = json.loads(path.read_text())
        state, status = str(value.get('state', '')).lower(), str(value.get('status', '')).lower()
        if state in terminal or status in terminal:
            continue
        pid = value.get('child_pid') or value.get('pid')
        alive = None
        if isinstance(pid, int):
            try:
                os.kill(pid, 0)
                alive = True
            except ProcessLookupError:
                alive = False
            except PermissionError:
                alive = 'unknown'
        # A scope conflict is distinct from available memory or a reused PID.
        if DEVICE in json.dumps(value):
            raise ValueError('UNRESOLVED_OWN_DEVICE_LEASE:' + path.name)
        workspace = str(value.get('workspace', ''))
        if workspace and any(workspace.startswith(str(p)) or str(p).startswith(workspace + '/') for p in protected_workspaces):
            raise ValueError('UNRESOLVED_OWN_WORKSPACE_LEASE:' + path.name)
        if alive is True or alive == 'unknown':
            foreign_disk += max([value.get(k, 0) for k in ['diskBudgetBytes', 'disk_budget_bytes', 'estimate_incremental_bytes'] if type(value.get(k, 0)) is int], default=0)
            foreign_memory += max([value.get(k, 0) for k in ['memoryBudgetBytes', 'memory_budget_bytes', 'peakMemoryBytes'] if type(value.get(k, 0)) is int], default=0)
        leases.append({'file': path.name, 'sha256': sha(path), 'state': state, 'status': status, 'pid': pid, 'alive': alive})
    budget = {'diskFloor': 6 * 1024**3, 'foreignDisk': max(4 * 1024**3, foreign_disk),
              'ownDisk': int(1.5 * 1024**3) if boot else 64 * 1024**2,
              'foreignMemory': max(2 * 1024**3, foreign_memory),
              'ownMemory': int(2.5 * 1024**3) if boot else 512 * 1024**2,
              'memoryMargin': 1024**3}
    observation = {'at': now(), 'diskFree': shutil.disk_usage(ROOT).free, 'memoryPressureOriginal': memory,
                   'availableMemory': total * int(match.group(1)) // 100,
                   'memoryMetric': 'original phase03 memory_pressure percentage times hw.memsize',
                   'userProcesses': user_count, 'maxUserProcesses': int(tiny(['/usr/sbin/sysctl', '-n', 'kern.maxprocperuid'])),
                   'selectedProcesses': selected, 'leases': leases, 'budget': budget,
                   'witnessProcesses': diagnostic.original.exact_processes(EXECUTABLE)}
    observation['admitted'] = (observation['diskFree'] >= budget['diskFloor'] + budget['foreignDisk'] + budget['ownDisk']
        and observation['availableMemory'] >= budget['foreignMemory'] + budget['ownMemory'] + budget['memoryMargin']
        and not observation['witnessProcesses']['matchingPIDs'])
    return observation


def process(name, argv, cap):
    folder = OUT / name
    folder.mkdir()
    start, clock = now(), time.monotonic()
    with (folder / 'stdout.original.log').open('xb') as stdout, (folder / 'stderr.original.log').open('xb') as stderr:
        child = subprocess.Popen(argv, stdout=stdout, stderr=stderr, start_new_session=True)
        lease['child_pid'] = child.pid
        write(LEASE, lease)
        expired = False
        try:
            child.wait(timeout=cap)
        except subprocess.TimeoutExpired:
            expired = True
            os.killpg(child.pid, signal.SIGTERM)
            try:
                child.wait(timeout=2)
            except subprocess.TimeoutExpired:
                os.killpg(child.pid, signal.SIGKILL)
                child.wait(timeout=1)
    record = {'argv': argv, 'pid': child.pid, 'startedUTC': start, 'completedUTC': now(),
              'exitCode': child.returncode, 'timedOut': expired, 'capSeconds': cap,
              'elapsedSeconds': time.monotonic() - clock, 'parentReaped': child.poll() is not None,
              'stdoutSHA256': sha(folder / 'stdout.original.log'), 'stderrSHA256': sha(folder / 'stderr.original.log')}
    write(folder / 'process.original.json', record)
    lease.pop('child_pid', None)
    write(LEASE, lease)
    return record


require(sys.platform == 'darwin' and socket.gethostname() == HOST, 'HOST_IDENTITY')
require(sha(WRAPPER) == '6519949f819e6a7ac83ecfbb8e4cb9015bafe8e3e2c673554c921ffd0e2460f9', 'FROZEN_DIAGNOSTIC')
require(sha(OWNER) == '02830645f67583e97644c5004b94120f30aeb22772e8c56a3b93be0befde184d', 'ORIGINAL_OWNER')
require(sha(PREVIOUS / 'evidence/serialization-build01/receipt.original.json') == 'b1680d1109c9319e9097f0ab09ee802686a4b60afc4e19f28e21e64052eb87c9', 'ORIGINAL_BUILD_RECEIPT')
require(sha(OLD / 'source/tools/inspector-owned-capture/owned_stored_graph_witness.m') == 'ce49032981ae426a81082c5b0271613e08d9a998ab5ce139944a04348f35e360', 'PARENT_SOURCE_PRESERVED')
require(sha(OLD / 'evidence/native-witness-build01/owned-stored-graph-witness') == '82a5e7d46ac22add246892ef7e486389cf50c5024a7a2e9bde0f072635c708cc', 'PARENT_BINARY_PRESERVED')
require(not OUT.exists() and not LEASE.exists(), 'CREATE_ONLY_PHASE')
OUT.mkdir(parents=True)
(OUT / 'producer.original.py').write_bytes(Path(__file__).read_bytes())
spec = importlib.util.spec_from_file_location('original_diagnostic', WRAPPER)
diagnostic = importlib.util.module_from_spec(spec)
spec.loader.exec_module(diagnostic)
pins = {EXECUTABLE: diagnostic.EXECUTABLE_SHA256, ORIGINAL_SOURCE: diagnostic.WITNESS_SOURCE_SHA256,
        **{INPUTS / name: digest for name, digest in diagnostic.original.PINS.items()}}
require(all(sha(path) == expected for path, expected in pins.items()), 'ORIGINAL_BYTE_PINS')
write(OUT / 'inputs-before.original.json', {str(p): diagnostic.original.pin(p) for p in pins})
protected_workspaces = [ROOT, PREVIOUS, OLD, Path('/Users/m1/builds/cherri-next-inspector-capture-4343abda'),
                        Path('/Users/m1/builds/cherri-next-inspector-continuation-4343abda')]
locks = []
for workspace in protected_workspaces:
    path = LOCK_ROOT / (hashlib.sha256(str(workspace.resolve()).encode()).hexdigest()[:24] + '.workspace.lock')
    require(not path.is_symlink(), 'LOCK_SYMLINK')
    handle = path.open('a+')
    fcntl.flock(handle, fcntl.LOCK_EX | fcntl.LOCK_NB)
    locks.append(handle)
state = {'schema': 'cherri-final-original-stack-phase/1', 'startedUTC': now(), 'status': 'INCOMPLETE',
         'wrapperSourceCommit': 'b7d98af0e933abf7ad96bc93c9a2e9baea2bc2c8',
         'nativeWitnessSourceCommit': '1926182e72fe36d372c25270918300c750a34dcb',
         'diagnosticSuccessorExecutableSHA256': '46fbf5bc3cc5166221704a720b2fa236b204af4f1ca998930d122e6f14f9da6c',
         'wrapperAdaptation': {'originalHelperSHA256': 'd1614833f08a66af04ee0388136f12f988d5b97820debdb442480f164def7447', 'separateReviewedAdapterSHA256': '6519949f819e6a7ac83ecfbb8e4cb9015bafe8e3e2c673554c921ffd0e2460f9', 'originalHelperChanged': False},
         'rootReviewSHA256': '0a1ed12292bc970b1e9a0ef0e01b01dd2256ba76b2a1bed7182e8bb2de4141ca',
         'preparationOriginalProducerSHA256': 'e9a989ec2965bda5ae1e1c7b20c8c6167f470d0f3393bc43818a9de619c45664',
         'processCountAdmission': 'Removed by explicit Mac AGENTS owner directive20261202; observed counts remain diagnostic only',
         'nativeInvocationCount': 0, 'workflowExecuted': False, 'observedAppleAX': False,
         'originalImportAccepted': False, 'formalAcceptanceGranted': False, 'verifierInvoked': False}
lease = {'state': 'running', 'status': 'running', 'pid': os.getpid(),
         'owner': 'agent-9221ee8da3aa4f39bc7365bd8fc1d490', 'conversation': 'conv-11243ca6bb2d485eacb9f4d7ca21e6a5',
         'workspace': str(ROOT), 'deviceUDID': DEVICE, 'task': '1221197106347577',
         'phase': 'one-original-witness-with-one-launcher-stack-sample', 'startedUTC': state['startedUTC'],
         'diskBudgetBytes': int(1.5 * 1024**3), 'memoryBudgetBytes': int(2.5 * 1024**3),
         'producerSHA256': sha(Path(__file__)), 'diagnosticSHA256': sha(WRAPPER)}
booted_here = False
try:
    require(device()['state'] == 1, 'OWN_DEVICE_MUST_START_SHUTDOWN')
    before = observe(True)
    write(OUT / 'resources-before-boot.original.json', before)
    require(before['admitted'], 'NOT_DISPATCHED_BOOT_CAPACITY')
    write(LEASE, lease)
    booted_here = True
    boot = process('boot', ['/usr/bin/xcrun', 'simctl', 'boot', DEVICE], 30)
    require(boot['exitCode'] == 0 and not boot['timedOut'], 'OWN_BOOT_FAILED')
    ready = process('bootstatus', ['/usr/bin/xcrun', 'simctl', 'bootstatus', DEVICE, '-b'], 90)
    require(ready['exitCode'] == 0 and not ready['timedOut'] and device()['state'] == 3, 'OWN_BOOTSTATUS_FAILED')
    before = observe(False)
    write(OUT / 'resources-before-diagnostic.original.json', before)
    require(before['admitted'], 'NOT_DISPATCHED_DIAGNOSTIC_CAPACITY')
    admission = {'schema': 'cherri-inspector-stack-diagnostic-admission/1',
                 'scope': 'one-original-witness-with-one-launcher-stack-sample', 'host': HOST, 'deviceUdid': DEVICE,
                 'deviceLeaseOwned': True, 'capacityAccepted': True, 'observedUTC': before['at'],
                 'executable': str(EXECUTABLE), 'originalWitnessSource': str(ORIGINAL_SOURCE),
                 'inputs': str(INPUTS), 'output': str(OUT / 'diagnostic'),
                 'deviceLock': str(LOCK_ROOT / 'cherri-final-inspector-af233cf2-diagnostic.lock'),
                 'devicePlist': str(DEVICE_PLIST)}
    write(OUT / 'admission.original.json', admission)
    state['diagnosticControllerDispatched'] = True
    state['nativeInvocationCount'] = None  # Unknown until the original child receipt exists.
    native = process('diagnostic-process', [sys.executable, '-B', str(WRAPPER), '--admission', str(OUT / 'admission.original.json'), '--out', str(OUT / 'diagnostic')], 25)
    receipt = OUT / 'diagnostic/receipt.original.json'
    if receipt.exists():
        result = json.loads(receipt.read_text())
        state.update(nativeInvocationCount=1, diagnosticReceiptSHA256=sha(receipt),
                     nativeExitCode=result['exitCode'], nativeTimedOut=result['timedOut'], sample=result['sample'])
    require(native['exitCode'] == 0 and not native['timedOut'] and receipt.exists(), 'DIAGNOSTIC_CONTROLLER_FAILED')
    state['status'] = 'DIAGNOSTIC_RECORDED_NO_ACCEPTANCE'
except BaseException as error:
    state.update(status='FAILED', errorType=type(error).__name__, error=str(error))
finally:
    if booted_here:
        try:
            require(sha(OWNER) == '02830645f67583e97644c5004b94120f30aeb22772e8c56a3b93be0befde184d', 'SHUTDOWN_OWNER_CHANGED')
            if device()['state'] != 1:
                state['shutdown'] = process('shutdown', ['/usr/bin/xcrun', 'simctl', 'shutdown', DEVICE], 25)
            require(device()['state'] == 1, 'OWN_DEVICE_NOT_SHUTDOWN')
            state['deviceShutdown'] = True
        except BaseException as error:
            state['shutdownError'] = str(error)
    state['inputsUnchanged'] = all(sha(path) == expected for path, expected in pins.items())
    state['completedUTC'] = now()
    state['elapsedSeconds'] = time.monotonic() - START
    write(OUT / 'receipt.original.json', state)
    if LEASE.exists():
        lease.update(state='finished' if state['status'] == 'DIAGNOSTIC_RECORDED_NO_ACCEPTANCE' and not state.get('shutdownError') else 'failed',
                     status='finished' if state['status'] == 'DIAGNOSTIC_RECORDED_NO_ACCEPTANCE' and not state.get('shutdownError') else 'failed',
                     completedUTC=state['completedUTC'], receipt=str(OUT / 'receipt.original.json'))
        lease.pop('child_pid', None)
        write(LEASE, lease)
    print(json.dumps({'receiptSHA256': sha(OUT / 'receipt.original.json'), **state}), flush=True)
