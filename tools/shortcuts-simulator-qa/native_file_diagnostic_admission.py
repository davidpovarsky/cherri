"""Fail-closed prospective admission and existing-device reservation binding.

No device, reservation, registry entry, account or preference is created here.
The creator/renewal originals retain their actual schemas and historical source.
A current reservation and its real successful producer are both mandatory.
"""
from __future__ import annotations
import fcntl
import json
import os
import re
from pathlib import Path
import time

import native_file_diagnostic_inputs as inputs
import native_file_diagnostic_protocol as protocol
import native_complete_cohort_observation as observation

require, keys, exact, sha = observation.require, observation.keys, observation.exact, inputs.sha
STATE = Path('/Users/m1/.local/state/mac-storage')
TASK = '1220546358756808'


def coordination_role_name(name):
    """Return one ASCII basename before constructing any original-copy key."""
    require(type(name) is str and re.fullmatch(r"[A-Za-z][A-Za-z0-9_-]{0,127}", name) is not None,
            'COORDINATION_ORIGINAL_NAME')
    return name


def load_admission(plan, owner_sha, profile):
    raw, identity = inputs.absolute_original(plan['executionAdmission'], 256 * 1024)
    value = inputs.bundle._json(raw)
    keys(value, {'schema', 'authorized', 'scope', 'controllerCommitSha', 'compilerSource',
        'runId', 'runNonce', 'ownerSHA256', 'preparedManifest', 'buildResultSHA256',
        'profile', 'sourceReview', 'coordination', 'deviceOwnership', 'formalAcceptanceGranted'},
        'FILE_DIAGNOSTIC_EXECUTION_ADMISSION_KEYS')
    require(value['schema'] == 'cherri-native-file-diagnostic-execution-admission/1'
        and value['authorized'] is True and value['scope'] == 'ONE_STORED_WORKFLOW_RAW_CLASS_DIAGNOSTIC'
        and value['ownerSHA256'] == owner_sha and value['formalAcceptanceGranted'] is False
        and exact(value['profile'], profile), 'EXACT_FILE_DIAGNOSTIC_ADMISSION')
    for field in ('controllerCommitSha', 'compilerSource', 'runId', 'runNonce',
                  'preparedManifest', 'buildResultSHA256'):
        require(exact(value[field], plan[field]), 'FILE_DIAGNOSTIC_ADMISSION_' + field)
    originals = {'executionAdmission': (plan['executionAdmission'], raw, identity)}
    review, review_identity = inputs.absolute_original(value['sourceReview'], 2 * 1024**2)
    originals['sourceReview'] = (value['sourceReview'], review, review_identity)
    coordination = value['coordination']
    keys(coordination, {'scope', 'exclusiveDeviceScope', 'hostKeyboardOperations',
        'restorationObligationsClosed', 'conflictingUIOwner', 'validUntilUTC', 'originals'},
        'FILE_DIAGNOSTIC_COORDINATION_KEYS')
    require(coordination['scope'] == 'LOCAL_SIMULATOR_XCTEST_ONLY'
        and coordination['exclusiveDeviceScope'] is True and coordination['hostKeyboardOperations'] is False
        and coordination['restorationObligationsClosed'] is True and coordination['conflictingUIOwner'] is False
        and observation.instant(coordination['validUntilUTC']).timestamp() - time.time() >= profile['wholeSeconds'],
        'ACTUAL_FULL_INTERVAL_UI_COORDINATION')
    require(type(coordination['originals']) is dict and 1 <= len(coordination['originals']) <= 32,
        'ACTUAL_UI_COORDINATION_ORIGINALS')
    for name, pin in coordination['originals'].items():
        name = coordination_role_name(name)
        data, state = inputs.absolute_original(pin, 2 * 1024**2)
        originals['coordination/' + name] = (pin, data, state)
    wanted = {'creator', 'creatorCustody', 'leaseProducer', 'leaseCustody', 'reservation', 'registryLease'}
    keys(value['deviceOwnership'], wanted, 'DIAGNOSTIC_ACTUAL_DEVICE_AUTHORITIES')
    device = {}
    for name, pin in value['deviceOwnership'].items():
        data, state = inputs.absolute_original(pin, 2 * 1024**2)
        originals['device/' + name] = (pin, data, state)
        device[name] = inputs.bundle._json(data)
    verify_device_originals(plan, value, device, owner_sha, profile['wholeSeconds'])
    return value, originals, device


def verify_device_originals(plan, admission, device, owner_sha, seconds):
    record = plan['devicePolicy']['record']
    refs = admission['deviceOwnership']
    creator, custody = device['creator'], device['creatorCustody']
    require(creator.get('schema') == 'cherri-app-owned-device-reservation-result/1'
        and creator.get('status') == 'PASS_CREATED_ONE_OWNED_SHUTDOWN_DEVICE'
        and creator.get('createdUUID') == record['udid']
        and creator.get('error') is None and creator.get('closingErrors') == []
        and creator.get('firstInterruption') is None
        and all(creator.get(k) is True for k in ('allOwnedGroupsAbsent', 'locksReleased', 'sourceAndInputsUnchanged')),
        'ACTUAL_ORIGINAL_DEVICE_CREATOR_CLOSED')
    require(custody.get('schema') == 'cherri-owned-device-creator-original-custody/1'
        and custody.get('status') == 'PASS' and custody.get('creatorStatus') == creator['status']
        and exact(custody.get('creator'), refs['creator']) and custody.get('error') is None
        and custody.get('closingErrors') == [] and custody.get('firstInterruption') is None
        and all(custody.get(k) is True for k in ('allOwnedGroupsAbsent', 'locksReleased', 'sourceAndInputsUnchanged')),
        'GENUINE_DEVICE_CREATOR_CUSTODY')
    producer, closed = device['leaseProducer'], device['leaseCustody']
    require(producer.get('status') in ('PASS_CREATED_ONE_OWNED_SHUTDOWN_DEVICE',
        'PASS_RENEWED_EXISTING_OWNED_SHUTDOWN_DEVICE') and producer.get('error') is None
        and producer.get('closingErrors') == [] and producer.get('firstInterruption') is None
        and all(producer.get(k) is True for k in ('allOwnedGroupsAbsent', 'locksReleased', 'sourceAndInputsUnchanged')),
        'ACTUAL_CURRENT_LEASE_PRODUCER_CLOSED')
    is_renewal = producer['status'] == 'PASS_RENEWED_EXISTING_OWNED_SHUTDOWN_DEVICE'
    expected_schema = ('cherri-same-owned-device-renewal-original-custody/1' if is_renewal
                       else 'cherri-owned-device-creator-original-custody/1')
    require(closed.get('schema') == expected_schema and closed.get('status') == 'PASS'
        and exact(closed.get('renewal' if is_renewal else 'creator'), refs['leaseProducer'])
        and closed.get('error') is None and closed.get('closingErrors') == []
        and closed.get('firstInterruption') is None
        and all(closed.get(k) is True for k in ('allOwnedGroupsAbsent', 'locksReleased', 'sourceAndInputsUnchanged')),
        'ACTUAL_CURRENT_LEASE_CUSTODY')
    for value in (producer, closed):
        require(value.get('source') == plan['controllerCommitSha']
            and value.get('device', {}).get('uuid') == record['udid']
            and value['device'].get('runtime') == record['runtimeId']
            and value['device'].get('workspace') == plan['repo']
            and exact(value.get('reservation'), refs['reservation'])
            and exact(value.get('registryLease'), refs['registryLease']), 'CURRENT_DEVICE_SOURCE_AND_RESERVATION')
    r = device['reservation']
    require(exact(r, device['registryLease']) and r.get('schema') == 'cherri-app109-owned-device-reservation/1'
        and r.get('state') == 'RESERVED' and r.get('uuid') == record['udid']
        and r.get('runtime') == record['runtimeId'] and r.get('deviceName') == record['deviceName']
        and r.get('deviceType') == record['deviceTypeIdentifier'] and r.get('workspace') == plan['repo']
        and r.get('source') == plan['controllerCommitSha'] and r.get('ownerSHA256') == owner_sha
        and r.get('task') == TASK and r.get('exclusiveDeviceScope') is True
        and r.get('foreignDeviceDataUnchanged') is True
        and r.get('registryLeasePath') == refs['registryLease']['path'], 'EXACT_CURRENT_OWNED_RESERVATION')
    require(observation.instant(r['deadlineUTC']).timestamp() - time.time() >= seconds,
        'UNCHANGED_FULL_CASE_LEASE_MARGIN')
    lock = STATE / 'locks' / ('cherri-app109-device-' + record['udid'] + '.lock')
    require(producer['device'].get('lockPath') == closed['device'].get('lockPath') == str(lock)
        and Path(refs['registryLease']['path']).parent == STATE / 'leases', 'EXISTING_DEVICE_LOCK_CONTRACT')
    return lock


def reserve_device(owner, admission, originals, device):
    """Hold the actual existing device lock through the original case closure."""
    plan = owner.plan
    seconds = max(0, owner.hard_deadline - time.monotonic())
    path = verify_device_originals(plan, admission, device, owner.diagnostic_owner_sha, seconds)
    require(path.parent.resolve(strict=True) == path.parent and path.exists() and not path.is_symlink(),
            'EXISTING_OWNED_DEVICE_LOCK')
    before = inputs.identity(path)
    fd = os.open(path, os.O_RDWR | os.O_NOFOLLOW)
    handle = None
    try:
        require({k: getattr(os.fstat(fd), k) for k in before} == before, 'DEVICE_LOCK_FD_PATH_IDENTITY')
        fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
        require(inputs.identity(path) == before, 'DEVICE_LOCK_IDENTITY_CHANGED')
        handle = os.fdopen(fd, 'r+'); fd = None
        owner.locks.append(handle)
        registry = STATE / 'leases'
        require(registry.is_dir() and not registry.is_symlink(), 'EXISTING_DEVICE_LEASE_REGISTRY')
        paths = sorted(registry.glob('*.json'))
        require(len(paths) <= 1000, 'BOUNDED_DEVICE_LEASE_REGISTRY')
        rows = []; own_found = 0
        r = device['reservation']; udid = plan['devicePolicy']['record']['udid']
        for p in paths:
            data, before_row = inputs.current_original(p, 262144)
            v = inputs.bundle._json(data)
            require(type(v) is dict, 'LEASE_REGISTRY_OBJECT')
            active = v.get('state') in ('running', 'reserved', 'RESERVED', 'ACTIVE')
            scoped = udid in json.dumps(v) or v.get('workspace') in (plan['repo'], str(Path(plan['repo'])/'ios'))
            own = str(p) == r['registryLeasePath'] and v.get('reservationId') == r['reservationId'] and v.get('ownerSHA256') == r['ownerSHA256']
            require(not (active and scoped and not own), 'ACTUAL_OVERLAPPING_DEVICE_OR_WORKSPACE_LEASE')
            if own:
                require(data == originals['device/registryLease'][1], 'CURRENT_REGISTERED_RESERVATION_CHANGED')
                own_found += 1
            if scoped:
                rows.append({'path':str(p),'bytes':len(data),'sha256':sha(data),'active':active,'own':own})
        require(own_found == 1, 'EXACT_CURRENT_RESERVATION_REGISTERED')
        owner.summary['deviceReservationAdmission'] = {'reservation':admission['deviceOwnership']['reservation'],
            'registry':rows,'deviceLock':str(path),'deviceLockIdentity':before,
            'foreignLeaseMutation':False,'globalSimulatorCountUsed':False}
        return handle
    finally:
        if fd is not None:
            os.close(fd)


def originals_unchanged(originals):
    for pin, raw, before in originals.values():
        data, after = inputs.absolute_original(pin, 2 * 1024**2)
        require(data == raw and after == before, 'DIAGNOSTIC_ADMISSION_ORIGINAL_CHANGED')


PROTECTED_SOURCE_PINS = {'tools/shortcuts-simulator-qa/XcodeProject/ReceiverApp/NativeEngineValues.h': {'bytes': 565, 'sha256': 'b1baa834d596a5e71bf69933bb7291f229147bf4b692b1f44cbc0a6e9a385121'}, 'tools/shortcuts-simulator-qa/XcodeProject/ReceiverApp/NativeEngineValues.m': {'bytes': 14684, 'sha256': '73a8b1ba8958a023acbb1d9e2e265a9e105f93d4b019d4b84ea7750a443ee8fb'}, 'tools/shortcuts-simulator-qa/XcodeProject/ReceiverApp/NativeStoredWorkflowEngine.m': {'bytes': 96068, 'sha256': '587de6af711a997118baa2a679b708afd2719a95fb7bc0305224e9b9671d8156'}, 'tools/shortcuts-simulator-qa/native_complete_case_job.py': {'bytes': 11014, 'sha256': '99dd8f160c3afb28704cdb2e977db76a35b2a0f0c7ce54ba05c3e847f0c1cce5'}, 'tools/shortcuts-simulator-qa/native_complete_cohort_observation.py': {'bytes': 39204, 'sha256': 'bce4aa679fc9dedd0741df43598941dee04e1f604230487049d330139d563f5d'}, 'tools/shortcuts-simulator-qa/native_complete_cohort_owner.py': {'bytes': 75024, 'sha256': '80abc17f71efb415236f2e2db8f6b23880f0ae368fc9662f7da7321a8c6e6b36'}, 'tools/shortcuts-simulator-qa/native_complete_cohort_semantics.py': {'bytes': 56673, 'sha256': '646e9de20d09a58ea03f3f25e424d93e0e987e0213a3ffde6d03bb49f61e0a73'}, 'tools/shortcuts-simulator-qa/native_complete_harness_build.py': {'bytes': 22815, 'sha256': 'd3afb30b085d2ff47824aafe7b406b836face1ef22ec69ec3d04adce811ecc78'}}


def protected_sources_unchanged(repo):
    reader = observation.OriginalFiles(Path(repo))
    for name, pin in PROTECTED_SOURCE_PINS.items():
        reader.read(dict(pin, path=name), 2 * 1024**2)
    return PROTECTED_SOURCE_PINS
