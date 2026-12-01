package main

import (
	"context"
	"fmt"
	"path"
	"strings"
	"testing"
	"time"
)

type completeNativeLifecycleTestOptions struct {
	Kind         string
	Requirement  string
	InitialState string
	Created      bool
	Clipboard    bool
	LiveSigning  bool
}

type completeNativeLifecycleTestCommand struct {
	Label   string
	Argv    []string
	Seconds int64
	Stdout  []byte
	Stderr  []byte
	Begin   time.Time
	End     time.Time
}

type completeNativeLifecycleTestFixture struct {
	Archive *completeNativeArchive
	Owner   *completeNativeCaseObservation
	Build   *completeNativeBuildObservation
}

// This is an independent transcription of the pinned Python owner argv,
// not a call to the Go command-spec implementation being tested.
const completeNativeLifecyclePBCopy = "import os,sys\nwith open(sys.argv[2], 'rb') as original:\n os.dup2(original.fileno(), 0)\n os.execv('/usr/bin/xcrun', ['/usr/bin/xcrun','simctl','pbcopy',sys.argv[1]])\n"
const completeNativeLifecycleMethod = "CherriSimulatorQAUITests/CherriDifferentialBatchUITests/testDifferentialImportsAndRuntimeConsent"
const completeNativeLifecycleLabel = "CherriSimulatorQAUITests.CherriDifferentialBatchUITests testDifferentialImportsAndRuntimeConsent"

func completeNativeLifecycleTime(t *testing.T, value any) time.Time {
	t.Helper()
	text, okay := value.(string)
	if !okay {
		t.Fatalf("synthetic fixture timestamp is not a string: %T", value)
	}
	parsed, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}
func completeNativeLifecycleStamp(value time.Time) string {
	return value.UTC().Format(time.RFC3339Nano)
}

func completeNativeLifecyclePut(d *completeNativeCaseTestDraft, name string, raw []byte) {
	d.Originals[name] = append([]byte(nil), raw...)
}

func completeNativeLifecycleExportedPin(name string, raw []byte) map[string]any {
	return map[string]any{"path": "shared/" + finalProvenanceDigest(raw) + "/" + path.Base(name),
		"bytes": len(raw), "sha256": finalProvenanceDigest(raw)}
}

func completeNativeLifecycleProcess(t *testing.T, d *completeNativeCaseTestDraft, command completeNativeLifecycleTestCommand, index int) {
	t.Helper()
	folder := "runtime/processes/" + command.Label + "/"
	completeNativeLifecyclePut(d, folder+"stdout.original", command.Stdout)
	completeNativeLifecyclePut(d, folder+"stderr.original", command.Stderr)
	empty := map[string]any{"bytes": 0, "sha256": finalProvenanceDigest(nil), "eof": false, "overflow": false}
	start := map[string]any{"startedAt": completeNativeLifecycleStamp(command.Begin), "stdin": "DEVNULL", "pid": 30000 + index,
		"returnCodeObserved": nil, "cleanupGroupSignalSent": false, "cleanupParentReaped": true,
		"groupPresentAfterCleanup": nil, "groupBeforeCleanup": nil, "groupAfterCleanup": nil, "cleanupGroupSignal": nil,
		"stdout": completeNativeTestClone(t, empty), "stderr": completeNativeTestClone(t, empty)}
	absent := map[string]any{"state": "ABSENT", "present": false, "errno": nil}
	details := map[string]any{"startedAt": start["startedAt"], "finishedAt": completeNativeLifecycleStamp(command.End),
		"stdin": "DEVNULL", "pid": start["pid"], "returnCodeObserved": 0, "cleanupGroupSignalSent": false, "cleanupParentReaped": true,
		"groupPresentAfterCleanup": false, "groupBeforeCleanup": completeNativeTestClone(t, absent),
		"groupAfterCleanup":  completeNativeTestClone(t, absent),
		"cleanupGroupSignal": map[string]any{"state": "ABSENT", "signalSent": false, "errno": nil},
		"stdout":             map[string]any{"bytes": len(command.Stdout), "sha256": finalProvenanceDigest(command.Stdout), "eof": true, "overflow": false},
		"stderr":             map[string]any{"bytes": len(command.Stderr), "sha256": finalProvenanceDigest(command.Stderr), "eof": true, "overflow": false}}
	record := map[string]any{"argv": command.Argv,
		"observation": map[string]any{"result": "PASS", "exitCode": 0, "elapsedMs": command.End.Sub(command.Begin).Milliseconds()},
		"details":     details, "firstInterruption": nil, "declaredChildSeconds": command.Seconds,
		"executionDeadlineMonotonic": 10000 + float64(index), "cleanupDeadlineMonotonic": 10008 + float64(index)}
	d.SetObject(t, folder+"process.original.json", record)
	d.SetObject(t, folder+"process-started.original.json", start)
	d.SetObject(t, folder+"process-finished.original.json", details)
}

func completeNativeLifecycleRecord(t *testing.T, d *completeNativeCaseTestDraft, label string) map[string]any {
	t.Helper()
	return d.Object(t, "runtime/processes/"+label+"/process.original.json")
}
func completeNativeLifecycleSetRecord(t *testing.T, d *completeNativeCaseTestDraft, label string, record map[string]any) {
	t.Helper()
	folder := "runtime/processes/" + label + "/"
	d.SetObject(t, folder+"process.original.json", record)
	d.SetObject(t, folder+"process-finished.original.json", finalProvenanceObject(record, "details"))
}
func completeNativeLifecycleStream(t *testing.T, d *completeNativeCaseTestDraft, label, which string, raw []byte) {
	t.Helper()
	folder := "runtime/processes/" + label + "/"
	completeNativeLifecyclePut(d, folder+which+".original", raw)
	record := completeNativeLifecycleRecord(t, d, label)
	detail := finalProvenanceObject(finalProvenanceObject(record, "details"), which)
	detail["bytes"], detail["sha256"] = len(raw), finalProvenanceDigest(raw)
	completeNativeLifecycleSetRecord(t, d, label, record)
}
func completeNativeLifecycleNonzero(t *testing.T, d *completeNativeCaseTestDraft, label string, exit int, stderr []byte) {
	t.Helper()
	completeNativeLifecycleStream(t, d, label, "stderr", stderr)
	record := completeNativeLifecycleRecord(t, d, label)
	observation, details := finalProvenanceObject(record, "observation"), finalProvenanceObject(record, "details")
	observation["result"], observation["exitCode"] = "EXIT_NONZERO", exit
	details["returnCodeObserved"], details["groupBeforeCleanup"] = exit, nil
	completeNativeLifecycleSetRecord(t, d, label, record)
}

// All fixture changes happen before the shared case helper binds retained
// originals, export, owner result, outer stdout and authenticated provider data.
// This helper creates no native process and does not grant semantic acceptance.
func completeNativeLifecyclePopulate(t *testing.T, d *completeNativeCaseTestDraft, options completeNativeLifecycleTestOptions) []completeNativeLifecycleTestCommand {
	t.Helper()
	nonce := finalProvenanceString(d.Plan, "runNonce")
	device := finalProvenanceString(d.Result, "actualDeviceUdid")
	repo, root := finalProvenanceString(d.Plan, "repo"), finalProvenanceString(d.Plan, "root")
	runtime := path.Join(root, "runtime")
	if options.InitialState == "" {
		options.InitialState = "Shutdown"
	}
	if options.Requirement != "" {
		d.Case["requirement"] = options.Requirement
		d.Case["key"] = "synthetic-lifecycle/" + options.Requirement
		d.Plan["caseKey"] = d.Case["key"]
		d.Export["case"] = completeNativeTestClone(t, d.Case)
	}
	requirement := finalProvenanceString(d.Case, "requirement")
	prefix, fixturePrefix := "Cherri-Complete-", "complete-"
	leaseSchema, cleanupSchema := "cherri-native-complete-device-lease/1", "cherri-native-complete-device-cleanup/1"
	if options.Kind == "dedicated53" {
		prefix, fixturePrefix = "Cherri-Dedicated53-", "dedicated53-"
		leaseSchema, cleanupSchema = "cherri-dedicated53-device-lease/1", "cherri-dedicated53-device-cleanup/1"
	}
	runtimeID, deviceType := "com.apple.CoreSimulator.SimRuntime.iOS-27-0", "com.apple.CoreSimulator.SimDeviceType.iPhone-16"
	name := "Cherri-Existing-Lifecycle-Fixture"
	if options.Created {
		name = prefix + nonce
	}
	record := map[string]any{"schema": "cherri-owned-simulator-selection/1",
		"sourceCommit": d.Plan["controllerCommitSha"], "runId": d.Plan["runId"], "udid": device,
		"deviceName": name, "deviceTypeIdentifier": deviceType, "runtimeId": runtimeID, "runtimeName": "iOS 27.0", "runtimeVersion": "27.0"}
	if options.Created {
		d.Plan["devicePolicy"] = map[string]any{"mode": "create-only-case-owned", "runtimeId": runtimeID, "deviceTypeIdentifier": deviceType}
	} else {
		d.Plan["devicePolicy"] = map[string]any{"mode": "existing-owned", "record": completeNativeTestClone(t, record)}
	}
	selection := map[string]any{"udid": device, "deviceName": name, "runtimeId": runtimeID, "runtimeName": "iOS 27.0",
		"runtimeVersion": "27.0", "isIPad": false, "selectionMode": "EXACT_OWNED_EXISTING_DEVICE"}
	d.SetObject(t, "runtime/device-lease.original.json", map[string]any{"schema": leaseSchema, "record": record, "selection": selection,
		"createdByThisCase": options.Created, "initialState": options.InitialState, "caseNonce": nonce})
	own := map[string]any{"udid": device, "name": name, "deviceTypeIdentifier": deviceType, "isAvailable": true,
		"state": options.InitialState, "dataPath": "/Users/m1/Library/Developer/CoreSimulator/Devices/" + device + "/data"}
	peer := map[string]any{"udid": "BBBBBBBB-BBBB-BBBB-BBBB-BBBBBBBBBBBB", "name": "Unrelated protected peer",
		"deviceTypeIdentifier": deviceType, "isAvailable": true, "state": "Booted",
		"dataPath": "/Users/m1/Library/Developer/CoreSimulator/Devices/BBBBBBBB-BBBB-BBBB-BBBB-BBBBBBBBBBBB/data"}
	beforeRows := []any{peer}
	if !options.Created {
		beforeRows = append(beforeRows, own)
	}
	currentRows := []any{peer, own}
	finalRows := []any{peer}
	if !options.Created {
		finalRows = append(finalRows, completeNativeTestClone(t, own))
	}
	inventory := func(rows []any) []byte {
		return completeNativeTestJSON(t, map[string]any{"devices": map[string]any{runtimeID: rows}})
	}
	runtimes := completeNativeTestJSON(t, map[string]any{"runtimes": []any{map[string]any{
		"identifier": runtimeID, "name": "iOS 27.0", "version": "27.0", "isAvailable": true}}})
	types := completeNativeTestJSON(t, map[string]any{"devicetypes": []any{map[string]any{"identifier": deviceType, "name": "iPhone 16"}}})
	installed := "/Users/m1/Library/Developer/CoreSimulator/Devices/" + device + "/data/Containers/Bundle/Application/fixture/CherriSimulatorQAReceiver.app"
	data := "/Users/m1/Library/Developer/CoreSimulator/Devices/" + device + "/data/Containers/Data/Application/fixture"
	binding := d.Object(t, "runtime/build-binding.original.json")
	python := finalProvenanceString(finalProvenanceObject(d.Build.Invocation.Provider.Plan, "pythonExecutable"), "path")
	commands := []completeNativeLifecycleTestCommand{}
	add := func(label string, seconds int64, stdout []byte, argv ...string) {
		commands = append(commands, completeNativeLifecycleTestCommand{Label: label, Seconds: seconds, Stdout: stdout, Argv: argv})
	}
	add("memory-admission", 5, []byte("Mach Virtual Memory Statistics: (page size of 4096 bytes)\nPages free: 524288.\nPages inactive: 0.\nPages speculative: 0.\n"), "/usr/bin/vm_stat")
	inputRoot := path.Join(runtime, "case-"+nonce+"-inputs")
	if !options.LiveSigning {
		roles := []string{""}
		if options.Kind == "dedicated53" {
			roles = []string{"target"}
			if requirement == "M02" {
				roles = append(roles, "caller")
			}
		}
		for _, role := range roles {
			label, folder := "sign-original-packet", inputRoot
			if role != "" {
				label, folder = "sign-original-"+role, path.Join(inputRoot, role)
			}
			add(label, 120, nil, "/usr/bin/shortcuts", "sign", "--mode", "anyone", "--input", path.Join(folder, "unsigned.original.shortcut"),
				"--output", path.Join(folder, "signed.original.shortcut"))
		}
	}
	add("inventory-runtimes", 15, runtimes, "/usr/bin/xcrun", "simctl", "list", "runtimes", "--json")
	add("inventory-devicetypes", 15, types, "/usr/bin/xcrun", "simctl", "list", "devicetypes", "--json")
	add("inventory-devices", 15, inventory(beforeRows), "/usr/bin/xcrun", "simctl", "list", "devices", "--json")
	if options.Created {
		add("create-case-device", 30, []byte(device+"\n"), "/usr/bin/xcrun", "simctl", "create", name, deviceType, runtimeID)
		add("inventory-created-device", 15, inventory(currentRows), "/usr/bin/xcrun", "simctl", "list", "devices", "--json")
		absence := inventory(beforeRows)
		d.SetObject(t, "runtime/device-create-intent.original.json", map[string]any{
			"argv": []string{"/usr/bin/xcrun", "simctl", "create", name, deviceType, runtimeID}, "name": name, "caseNonce": nonce,
			"absenceInventory": map[string]any{"path": "processes/inventory-devices/stdout.original", "bytes": len(absence), "sha256": finalProvenanceDigest(absence)}})
		d.SetObject(t, "runtime/device-created.original.json", record)
	}
	add("session-pre-import", 310, nil, python, "-B", path.Join(repo, "tools/shortcuts-simulator-qa/simulator_phase_boundary.py"),
		"--repo", repo, "--root", path.Join(runtime, "session-pre-import"), "--udid", device, "--source-sha", finalProvenanceString(d.Plan, "controllerCommitSha"),
		"--run-id", finalProvenanceString(d.Plan, "runId"), "--attempt", "1", "--fixture-id", fixturePrefix+nonce, "--phase", "pre-import")
	add("receiver-install", 90, nil, "/usr/bin/xcrun", "simctl", "install", device, finalProvenanceString(binding, "receiverApp"))
	add("receiver-app-container", 25, []byte(installed+"\n"), "/usr/bin/xcrun", "simctl", "get_app_container", device, "org.cherrilang.qa.Receiver", "app")
	add("receiver-fresh-launch", 60, nil, "/usr/bin/xcrun", "simctl", "launch", "--terminate-running-process", device, "org.cherrilang.qa.Receiver")
	add("receiver-data-container", 25, []byte(data+"\n"), "/usr/bin/xcrun", "simctl", "get_app_container", device, "org.cherrilang.qa.Receiver", "data")
	reset := []byte("CHERRI-COHORT-RESET-" + nonce + "-synthetic\n")
	resetName := "runtime/case-" + nonce + "-reset-request.original.txt"
	completeNativeLifecyclePut(d, resetName, reset)
	add("clipboard-reset", 25, nil, python, "-I", "-B", "-c", completeNativeLifecyclePBCopy, device, path.Join(root, resetName))
	add("clipboard-reset-readback", 25, reset, "/usr/bin/xcrun", "simctl", "pbpaste", device)
	requestName := "runtime/case-" + nonce + "-engine-request.original.json"
	request := completeNativeTestJSON(t, map[string]any{"schema": "synthetic-parser-only-engine-request/1", "runNonce": nonce})
	completeNativeLifecyclePut(d, requestName, request)
	add("actual-stored-engine-launch", 30, nil, "/usr/bin/env",
		"SIMCTL_CHILD_CHERRI_NATIVE_ENGINE_REQUEST="+path.Join(root, requestName),
		"SIMCTL_CHILD_CHERRI_NATIVE_ENGINE_REQUEST_SHA256="+finalProvenanceDigest(request),
		"/usr/bin/xcrun", "simctl", "launch", "--terminate-running-process", device, "org.cherrilang.qa.Receiver")
	raw := finalProvenanceObject(d.Export, "raw")
	if raw == nil {
		raw = map[string]any{}
		d.Export["raw"] = raw
	}
	delete(raw, "clipboard")
	if options.Clipboard {
		clip := []byte("synthetic authored clipboard\n")
		clipName := "runtime/case-" + nonce + "-actual-clipboard.original.txt"
		completeNativeLifecyclePut(d, clipName, clip)
		raw["clipboard"] = completeNativeLifecycleExportedPin(clipName, clip)
		add("actual-clipboard", 25, clip, "/usr/bin/xcrun", "simctl", "pbpaste", device)
	}
	add("receiver-close", 15, nil, "/usr/bin/xcrun", "simctl", "terminate", device, "org.cherrilang.qa.Receiver")
	if options.Created || options.InitialState == "Shutdown" {
		add("owned-device-shutdown", 15, nil, "/usr/bin/xcrun", "simctl", "shutdown", device)
	}
	if options.Created {
		add("owned-device-delete", 30, nil, "/usr/bin/xcrun", "simctl", "delete", device)
	}
	closingRaw := inventory(finalRows)
	add("owned-device-closing-inventory", 15, closingRaw, "/usr/bin/xcrun", "simctl", "list", "devices", "--json")
	status := "EXISTING_DEVICE_INITIAL_STATE_RESTORED"
	if options.Created {
		status = "OWNED_CREATED_DEVICE_ABSENT"
	}
	d.SetObject(t, "runtime/device-cleanup.original.json", map[string]any{"schema": cleanupSchema, "udid": device,
		"createdByThisCase": options.Created, "initialState": options.InitialState, "status": status, "errors": []any{},
		"inventory": map[string]any{"path": "processes/owned-device-closing-inventory/stdout.original", "bytes": len(closingRaw), "sha256": finalProvenanceDigest(closingRaw)}})
	before := d.Object(t, "runtime/source-before/result.original.json")
	after := d.Object(t, "runtime/source-after/result.original.json")
	start := completeNativeLifecycleTime(t, d.Result["startedUTC"])
	beforeStart := completeNativeLifecycleTime(t, before["startedUTC"])
	low := completeNativeLifecycleTime(t, before["completedUTC"])
	high := completeNativeLifecycleTime(t, after["startedUTC"])
	if !beforeStart.After(start) || high.Sub(low) < time.Second {
		t.Fatal("shared source fixture must leave genuine sequential lifecycle room")
	}
	memoryRoom := beforeStart.Sub(start)
	commands[0].Begin = start.Add(memoryRoom / 3)
	commands[0].End = start.Add(2 * memoryRoom / 3)
	if commands[0].End.Sub(commands[0].Begin) > time.Second {
		commands[0].End = commands[0].Begin.Add(time.Second)
	}
	step := high.Sub(low) / time.Duration(len(commands)+2)
	duration := step / 8
	if duration > 10*time.Millisecond {
		duration = 10 * time.Millisecond
	}
	var xctStart, xctEnd time.Time
	for i := 1; i < len(commands); i++ {
		commands[i].Begin = low.Add(time.Duration(i) * step)
		commands[i].End = commands[i].Begin.Add(duration)
		if commands[i].Label == "session-pre-import" {
			xctStart = commands[i].End.Add(step / 4)
		}
		if commands[i].Label == "receiver-close" {
			xctEnd = commands[i].Begin.Add(-step / 4)
		}
	}
	if !xctEnd.After(xctStart) {
		t.Fatal("synthetic lifecycle must bracket one original XCTest")
	}
	for i, command := range commands {
		completeNativeLifecycleProcess(t, d, command, i)
	}
	xctPath := path.Join(runtime, "NativeComplete.xcresult")
	xctStarted := map[string]any{"argv": []string{"/usr/bin/xcodebuild", "test-without-building", "-xctestrun", finalProvenanceString(binding, "xctestrun"),
		"-destination", "platform=iOS Simulator,id=" + device, "-parallel-testing-enabled", "NO", "-only-testing:" + completeNativeLifecycleMethod, "-resultBundlePath", xctPath},
		"pid": 39000, "pgid": 39000, "startedUTC": completeNativeLifecycleStamp(xctStart), "startupTimeoutSeconds": 120, "wholeOwnerSeconds": 1200, "privateResultBundle": xctPath}
	absent := map[string]any{"state": "ABSENT", "present": false, "errno": nil}
	xctFinished := map[string]any{"pid": 39000, "exitCode": 0, "parentReaped": true, "completedUTC": completeNativeLifecycleStamp(xctEnd),
		"finishSignals": []any{}, "groupBeforeCleanup": completeNativeTestClone(t, absent), "groupAfterCleanup": completeNativeTestClone(t, absent),
		"ownedGroupCleanup": map[string]any{"state": "NOT_NEEDED", "signalSent": false, "errno": nil}, "pendingError": nil}
	d.SetObject(t, "runtime/xctest-process.started.original.json", xctStarted)
	d.SetObject(t, "runtime/xctest-process.finished.original.json", xctFinished)
	d.SetObject(t, "runtime/ready.json", map[string]any{"ready": true})
	log := "Test Case '-[" + completeNativeLifecycleLabel + "]' started.\n" +
		"Test Case '-[" + completeNativeLifecycleLabel + "]' passed (1.0 seconds).\nExecuted 1 test, with 0 failures (0 unexpected)\n"
	completeNativeLifecyclePut(d, "runtime/xctest.log", []byte(log))
	d.SetObject(t, "private-xcresult-inventory.original.json", map[string]any{
		"schema": "cherri-private-xcresult-retention-inventory/1", "path": xctPath,
		"members": map[string]any{"Data/opaque.original": map[string]any{"bytes": len("inventory-only-body"), "sha256": finalProvenanceDigest([]byte("inventory-only-body"))}},
		"bytes":   len("inventory-only-body"), "bodyIncludedInSemanticBundle": false, "independentBodyIntakeExecuted": false})
	installedImage := completeNativeTestClone(t, d.Build.Image)
	installedImage["bundlePath"] = installed
	installedImage["infoPlistSHA256"] = finalProvenanceDigest([]byte("installed metadata may differ\n"))
	d.SetObject(t, "runtime/receiver-image-identity.original.json", map[string]any{
		"schemaVersion": 1, "outcome": "MATCH", "scope": "CFBundleExecutable and every bundle-root *.dylib; exact file set and bytes",
		"builtApp": binding["receiverApp"], "installedApp": installed, "built": completeNativeTestClone(t, d.Build.Image), "installed": installedImage,
		"missingImages": []any{}, "extraImages": []any{}, "changedImages": []any{}, "executableNameMatches": true})
	d.Result["xctestExit"] = 0
	return commands
}

func completeNativeLifecycleSync(t *testing.T, d *completeNativeCaseTestDraft, commands []completeNativeLifecycleTestCommand) {
	t.Helper()
	owner := d.Object(t, "all-processes.original.json")
	rows, captured := []any{}, []any{}
	for _, command := range commands {
		physical := "runtime/processes/" + command.Label + "/process.original.json"
		raw := d.Originals[physical]
		if len(raw) == 0 {
			t.Fatalf("synthetic case command missing before sealing: %s", command.Label)
		}
		rows = append(rows, map[string]any{"label": command.Label, "receipt": map[string]any{"bytes": len(raw), "sha256": finalProvenanceDigest(raw)}})
		captured = append(captured, d.Object(t, physical))
	}
	d.Result["processes"] = rows
	owner["captured"] = captured
	owner["xctestStarted"] = d.Object(t, "runtime/xctest-process.started.original.json")
	owner["xctestFinished"] = d.Object(t, "runtime/xctest-process.finished.original.json")
	d.SetObject(t, "all-processes.original.json", owner)
}

func completeNativeLifecycleInventory(t *testing.T, d *completeNativeCaseTestDraft, label string, value map[string]any) {
	t.Helper()
	raw := completeNativeTestJSON(t, value)
	completeNativeLifecycleStream(t, d, label, "stdout", raw)
	if label == "inventory-devices" {
		if _, created := d.Originals["runtime/device-create-intent.original.json"]; created {
			intent := d.Object(t, "runtime/device-create-intent.original.json")
			intent["absenceInventory"] = map[string]any{"path": "processes/inventory-devices/stdout.original", "bytes": len(raw), "sha256": finalProvenanceDigest(raw)}
			d.SetObject(t, "runtime/device-create-intent.original.json", intent)
		}
	}
	if label == "owned-device-closing-inventory" {
		cleanup := d.Object(t, "runtime/device-cleanup.original.json")
		cleanup["inventory"] = map[string]any{"path": "processes/owned-device-closing-inventory/stdout.original", "bytes": len(raw), "sha256": finalProvenanceDigest(raw)}
		d.SetObject(t, "runtime/device-cleanup.original.json", cleanup)
	}
}
func completeNativeLifecycleInventoryObject(t *testing.T, d *completeNativeCaseTestDraft, label string) map[string]any {
	t.Helper()
	raw := d.Originals["runtime/processes/"+label+"/stdout.original"]
	value, err := decodeNativeEncodingObject(raw)
	if err != nil {
		t.Fatal(err)
	}
	return value
}
func completeNativeLifecycleShift(t *testing.T, d *completeNativeCaseTestDraft, label string, begin, end time.Time) {
	t.Helper()
	record := completeNativeLifecycleRecord(t, d, label)
	details := finalProvenanceObject(record, "details")
	details["startedAt"], details["finishedAt"] = completeNativeLifecycleStamp(begin), completeNativeLifecycleStamp(end)
	finalProvenanceObject(record, "observation")["elapsedMs"] = end.Sub(begin).Milliseconds()
	completeNativeLifecycleSetRecord(t, d, label, record)
	name := "runtime/processes/" + label + "/process-started.original.json"
	start := d.Object(t, name)
	start["startedAt"] = details["startedAt"]
	d.SetObject(t, name, start)
}
func completeNativeLifecycleCommandIndex(t *testing.T, commands []completeNativeLifecycleTestCommand, label string) int {
	t.Helper()
	for i, row := range commands {
		if row.Label == label {
			return i
		}
	}
	t.Fatalf("control selected no original command: %s", label)
	return -1
}

func completeNativeLifecycleMutate(t *testing.T, d *completeNativeCaseTestDraft, commands []completeNativeLifecycleTestCommand,
	options completeNativeLifecycleTestOptions, fault, target string) {
	t.Helper()
	const startName = "runtime/xctest-process.started.original.json"
	const finishName = "runtime/xctest-process.finished.original.json"
	const inventoryName = "private-xcresult-inventory.original.json"
	xstart, finish := d.Object(t, startName), d.Object(t, finishName)
	lease := d.Object(t, "runtime/device-lease.original.json")
	cleanup := d.Object(t, "runtime/device-cleanup.original.json")
	record := finalProvenanceObject(lease, "record")
	device := finalProvenanceString(d.Result, "actualDeviceUdid")
	runtimeID := finalProvenanceString(record, "runtimeId")
	saveLease := func() { d.SetObject(t, "runtime/device-lease.original.json", lease) }
	saveCleanup := func() { d.SetObject(t, "runtime/device-cleanup.original.json", cleanup) }
	mutateOwn := func(label string, change func(map[string]any)) {
		value := completeNativeLifecycleInventoryObject(t, d, label)
		groups := finalProvenanceObject(value, "devices")
		rows := groups[runtimeID].([]any)
		matched := false
		for _, value := range rows {
			row := value.(map[string]any)
			if finalProvenanceString(row, "udid") == device {
				change(row)
				matched = true
			}
		}
		if !matched {
			t.Fatal("control has no owned device row", label)
		}
		completeNativeLifecycleInventory(t, d, label, value)
	}
	currentLabel := "inventory-devices"
	if options.Created {
		currentLabel = "inventory-created-device"
	}
	switch fault {
	case "", "positive":
	case "xctest_start_pid":
		xstart["pid"] = 1
	case "xctest_pgid":
		xstart["pgid"] = 39001
	case "xctest_outer_pid":
		owner := d.Object(t, "owner-command.original.json")
		xstart["pid"], xstart["pgid"] = owner["pid"], owner["pid"]
	case "xctest_startup_bound":
		xstart["startupTimeoutSeconds"] = 121
	case "xctest_whole_bound":
		xstart["wholeOwnerSeconds"] = 1201
	case "xctest_private_path":
		xstart["privateResultBundle"] = "/Users/m1/unselected.xcresult"
	case "xctest_other_method":
		argv := xstart["argv"].([]any)
		argv[8] = "-only-testing:Unselected/testOther"
	case "xctest_parallel":
		argv := xstart["argv"].([]any)
		argv[7] = "YES"
	case "xctest_extra_start":
		xstart["syntheticExtra"] = true
	case "xctest_wrong_finish_pid":
		finish["pid"] = 39001
	case "xctest_nonzero":
		finish["exitCode"] = 1
		d.Result["xctestExit"] = 1
	case "xctest_summary_disagrees":
		d.Result["xctestExit"] = 1
	case "xctest_unreaped":
		finish["parentReaped"] = false
	case "xctest_pending_error":
		finish["pendingError"] = "TimeoutError: unchanged failure"
	case "xctest_before_present":
		finish["groupBeforeCleanup"] = map[string]any{"state": "PRESENT", "present": true, "errno": nil}
	case "xctest_after_unknown":
		finish["groupAfterCleanup"] = map[string]any{"state": "PERMISSION_DENIED", "present": nil, "errno": 1}
	case "xctest_forced_group_cleanup":
		finish["ownedGroupCleanup"] = map[string]any{"state": "SENT", "signalSent": true, "errno": nil}
	case "xctest_valid_signal_history":
		finish["finishSignals"] = []any{map[string]any{"signal": 2, "sent": true}, map[string]any{"signal": 15, "sent": false, "absent": true},
			map[string]any{"signal": 9, "sent": false, "absent": true}}
	case "xctest_signal_order":
		finish["finishSignals"] = []any{map[string]any{"signal": 9, "sent": true}, map[string]any{"signal": 2, "sent": true}}
	case "xctest_signal_duplicate":
		finish["finishSignals"] = []any{map[string]any{"signal": 2, "sent": true}, map[string]any{"signal": 2, "sent": true}}
	case "xctest_signal_unknown":
		finish["finishSignals"] = []any{map[string]any{"signal": 12, "sent": true}}
	case "xctest_signal_absence_missing":
		finish["finishSignals"] = []any{map[string]any{"signal": 2, "sent": false}}
	case "xctest_signal_extra":
		finish["finishSignals"] = []any{map[string]any{"signal": 2, "sent": true, "absent": true}}
	case "xctest_start_before_source":
		before := d.Object(t, "runtime/source-before/result.original.json")
		xstart["startedUTC"] = completeNativeLifecycleStamp(completeNativeLifecycleTime(t, before["completedUTC"]).Add(-time.Millisecond))
	case "xctest_finish_after_source":
		after := d.Object(t, "runtime/source-after/result.original.json")
		finish["completedUTC"] = completeNativeLifecycleStamp(completeNativeLifecycleTime(t, after["startedUTC"]).Add(time.Millisecond))
	case "xctest_nonpositive_interval":
		finish["completedUTC"] = xstart["startedUTC"]
	case "ready_false":
		d.SetObject(t, "runtime/ready.json", map[string]any{"ready": false})
	case "ready_extra":
		d.SetObject(t, "runtime/ready.json", map[string]any{"ready": true, "claimed": true})
	case "log_wrong_method":
		raw := d.Originals["runtime/xctest.log"]
		completeNativeLifecyclePut(d, "runtime/xctest.log", []byte(strings.ReplaceAll(string(raw), completeNativeLifecycleLabel, "Unselected testOther")))
	case "log_failed":
		raw := d.Originals["runtime/xctest.log"]
		completeNativeLifecyclePut(d, "runtime/xctest.log", []byte(strings.ReplaceAll(string(raw), "passed (", "failed (")))
	case "log_second_method":
		raw := append([]byte(nil), d.Originals["runtime/xctest.log"]...)
		raw = append(raw, []byte("Test Case '-[Other testExtra]' started.\nTest Case '-[Other testExtra]' passed (1.0 seconds).\n")...)
		completeNativeLifecyclePut(d, "runtime/xctest.log", raw)
	case "log_terminal_missing":
		raw := string(d.Originals["runtime/xctest.log"])
		completeNativeLifecyclePut(d, "runtime/xctest.log", []byte(strings.ReplaceAll(raw, "Executed 1 test, with 0 failures (0 unexpected)", "")))
	case "log_utf8":
		completeNativeLifecyclePut(d, "runtime/xctest.log", []byte{0xff})
	case "log_empty":
		completeNativeLifecyclePut(d, "runtime/xctest.log", nil)
	case "log_exact_cap":
		raw := d.Originals["runtime/xctest.log"]
		completeNativeLifecyclePut(d, "runtime/xctest.log", append(append([]byte(nil), raw...), []byte(strings.Repeat("x", 16*1024*1024-len(raw)))...))
	case "log_over_cap":
		completeNativeLifecyclePut(d, "runtime/xctest.log", []byte(strings.Repeat("x", 16*1024*1024+1)))
	case "private_body_claim", "private_intake_claim", "private_path", "private_empty", "private_total", "private_total_cap", "private_member_cap", "private_negative",
		"private_member_escape", "private_member_extra", "private_hash", "private_row_type", "private_count", "private_at_total_cap":
		inventory := d.Object(t, inventoryName)
		members := finalProvenanceObject(inventory, "members")
		row := finalProvenanceObject(members, "Data/opaque.original")
		switch fault {
		case "private_body_claim":
			inventory["bodyIncludedInSemanticBundle"] = true
		case "private_intake_claim":
			inventory["independentBodyIntakeExecuted"] = true
		case "private_path":
			inventory["path"] = "/Users/m1/unselected.xcresult"
		case "private_empty":
			inventory["members"] = map[string]any{}
			inventory["bytes"] = 0
		case "private_total":
			inventory["bytes"] = 1
		case "private_total_cap":
			inventory["bytes"] = 256*1024*1024 + 1
		case "private_member_cap":
			row["bytes"] = 64*1024*1024 + 1
			inventory["bytes"] = 64*1024*1024 + 1
		case "private_negative":
			row["bytes"] = -1
		case "private_member_escape":
			members["../unselected"] = row
			delete(members, "Data/opaque.original")
		case "private_member_extra":
			row["custody"] = true
		case "private_hash":
			row["sha256"] = "not-a-digest"
		case "private_row_type":
			members["Data/opaque.original"] = "not-an-object"
		case "private_count":
			many := map[string]any{}
			for i := 0; i < 10001; i++ {
				many[fmt.Sprintf("Data/%05d", i)] = map[string]any{"bytes": 0, "sha256": finalProvenanceDigest(nil)}
			}
			inventory["members"] = many
		case "private_at_total_cap":
			many := map[string]any{}
			for i := 0; i < 4; i++ {
				many[fmt.Sprintf("Data/%d", i)] = map[string]any{"bytes": 64 * 1024 * 1024, "sha256": finalProvenanceDigest([]byte("synthetic inventory only"))}
			}
			inventory["members"] = many
			inventory["bytes"] = 256 * 1024 * 1024
		}
		d.SetObject(t, inventoryName, inventory)
	case "command_argv", "command_seconds", "command_cleanup_window", "command_interruption", "command_xctest_pid", "command_outer_pid", "command_nonzero":
		index := completeNativeLifecycleCommandIndex(t, commands, target)
		captured := completeNativeLifecycleRecord(t, d, target)
		details := finalProvenanceObject(captured, "details")
		switch fault {
		case "command_argv":
			argv := captured["argv"].([]any)
			argv[len(argv)-1] = fmt.Sprint(argv[len(argv)-1]) + "-changed"
		case "command_seconds":
			captured["declaredChildSeconds"] = commands[index].Seconds + 1
		case "command_cleanup_window":
			captured["cleanupDeadlineMonotonic"] = 10007 + float64(index)
		case "command_interruption":
			captured["firstInterruption"] = "SIGTERM"
		case "command_xctest_pid":
			details["pid"] = 39000
		case "command_outer_pid":
			owner := d.Object(t, "owner-command.original.json")
			details["pid"] = owner["pid"]
		case "command_nonzero":
			finalProvenanceObject(captured, "observation")["result"] = "EXIT_NONZERO"
			finalProvenanceObject(captured, "observation")["exitCode"] = 1
			details["returnCodeObserved"], details["groupBeforeCleanup"] = 1, nil
		}
		completeNativeLifecycleSetRecord(t, d, target, captured)
		if fault == "command_xctest_pid" || fault == "command_outer_pid" {
			name := "runtime/processes/" + target + "/process-started.original.json"
			first := d.Object(t, name)
			first["pid"] = details["pid"]
			d.SetObject(t, name, first)
		}
	case "receiver_already_stopped":
		completeNativeLifecycleNonzero(t, d, "receiver-close", 3, []byte("NSPOSIXErrorDomain, code=3: No such process\n"))
	case "receiver_wrong_nonzero":
		completeNativeLifecycleNonzero(t, d, "receiver-close", 1, []byte("NSPOSIXErrorDomain, code=3: No such process\n"))
	case "receiver_false_stopped":
		completeNativeLifecycleNonzero(t, d, "receiver-close", 3, []byte("permission denied\n"))
	case "shutdown_positive":
		completeNativeLifecycleNonzero(t, d, "owned-device-shutdown", 1, []byte("retained original shutdown nonzero\n"))
	case "delete_positive":
		completeNativeLifecycleNonzero(t, d, "owned-device-delete", 1, []byte("delete failed\n"))
	case "memory_after_source", "sign_before_source", "preimport_after_xctest", "install_before_xctest",
		"engine_after_xctest", "clipboard_after_xctest", "close_before_xctest", "inventory_after_source":
		before := d.Object(t, "runtime/source-before/result.original.json")
		after := d.Object(t, "runtime/source-after/result.original.json")
		b0 := completeNativeLifecycleTime(t, before["startedUTC"])
		b1 := completeNativeLifecycleTime(t, before["completedUTC"])
		a0 := completeNativeLifecycleTime(t, after["startedUTC"])
		x0 := completeNativeLifecycleTime(t, xstart["startedUTC"])
		x1 := completeNativeLifecycleTime(t, finish["completedUTC"])
		label := ""
		var begin, end time.Time
		switch fault {
		case "memory_after_source":
			label = "memory-admission"
			begin = b0.Add(time.Millisecond)
			end = begin.Add(time.Millisecond)
		case "sign_before_source":
			label = commands[1].Label
			end = b1.Add(-time.Millisecond)
			begin = end.Add(-time.Millisecond)
		case "preimport_after_xctest":
			label = "session-pre-import"
			begin = x0.Add(-time.Millisecond)
			end = x0.Add(time.Millisecond)
		case "install_before_xctest":
			label = "receiver-install"
			begin = x0.Add(-time.Millisecond)
			end = x0
		case "engine_after_xctest":
			label = "actual-stored-engine-launch"
			begin = x1.Add(-time.Millisecond)
			end = x1.Add(time.Millisecond)
		case "clipboard_after_xctest":
			label = "actual-clipboard"
			begin = x1.Add(time.Millisecond)
			end = begin.Add(time.Millisecond)
		case "close_before_xctest":
			label = "receiver-close"
			end = x1.Add(-time.Millisecond)
			begin = end.Add(-time.Millisecond)
		case "inventory_after_source":
			label = "owned-device-closing-inventory"
			begin = a0.Add(time.Millisecond)
			end = begin.Add(time.Millisecond)
		}
		completeNativeLifecycleShift(t, d, label, begin, end)
	case "lease_schema":
		lease["schema"] = "unselected"
		saveLease()
	case "lease_nonce":
		lease["caseNonce"] = strings.Repeat("0", 32)
		saveLease()
	case "lease_created_flag":
		lease["createdByThisCase"] = !options.Created
		saveLease()
	case "lease_transient_state":
		lease["initialState"] = "Booting"
		saveLease()
	case "record_source":
		record["sourceCommit"] = strings.Repeat("b", 40)
		saveLease()
	case "record_run":
		record["runId"] = "other-run"
		saveLease()
	case "record_device":
		record["udid"] = "BBBBBBBB-BBBB-BBBB-BBBB-BBBBBBBBBBBB"
		saveLease()
	case "record_extra":
		record["extra"] = "unexpected"
		saveLease()
	case "record_long":
		record["deviceName"] = strings.Repeat("x", 257)
		saveLease()
	case "record_nonstring":
		record["deviceName"] = true
		saveLease()
	case "selection_ipad":
		finalProvenanceObject(lease, "selection")["isIPad"] = true
		saveLease()
	case "selection_mode":
		finalProvenanceObject(lease, "selection")["selectionMode"] = "DISCOVERED"
		saveLease()
	case "runtime_unavailable", "runtime_duplicate", "runtime_missing", "runtime_version", "type_ipad", "type_duplicate":
		label, key := "inventory-runtimes", "runtimes"
		if strings.HasPrefix(fault, "type_") {
			label, key = "inventory-devicetypes", "devicetypes"
		}
		value := completeNativeLifecycleInventoryObject(t, d, label)
		rows := value[key].([]any)
		row := rows[0].(map[string]any)
		switch fault {
		case "runtime_unavailable":
			row["isAvailable"] = false
		case "runtime_duplicate", "type_duplicate":
			value[key] = append(rows, completeNativeTestClone(t, row))
		case "runtime_missing":
			value[key] = []any{}
		case "runtime_version":
			row["version"] = "26.0"
			record["runtimeVersion"] = "26.0"
			saveLease()
			if !options.Created {
				finalProvenanceObject(finalProvenanceObject(d.Plan, "devicePolicy"), "record")["runtimeVersion"] = "26.0"
			}
		case "type_ipad":
			row["name"] = "iPad"
		}
		completeNativeLifecycleInventory(t, d, label, value)
	case "initial_unavailable":
		mutateOwn(currentLabel, func(row map[string]any) { row["isAvailable"] = false })
	case "initial_name":
		mutateOwn(currentLabel, func(row map[string]any) { row["name"] = "other" })
	case "initial_type":
		mutateOwn(currentLabel, func(row map[string]any) { row["deviceTypeIdentifier"] = "other" })
	case "initial_state":
		mutateOwn(currentLabel, func(row map[string]any) { row["state"] = "Booting" })
	case "initial_data_path":
		mutateOwn(currentLabel, func(row map[string]any) { row["dataPath"] = "relative/data" })
	case "initial_duplicate", "initial_absent":
		value := completeNativeLifecycleInventoryObject(t, d, currentLabel)
		groups := finalProvenanceObject(value, "devices")
		rows := groups[runtimeID].([]any)
		if fault == "initial_duplicate" {
			groups[runtimeID] = append(rows, completeNativeTestClone(t, rows[len(rows)-1].(map[string]any)))
		} else {
			groups[runtimeID] = rows[:1]
		}
		completeNativeLifecycleInventory(t, d, currentLabel, value)
	case "existing_record_mismatch":
		finalProvenanceObject(finalProvenanceObject(d.Plan, "devicePolicy"), "record")["deviceName"] = "Other selected record"
	case "created_old_uuid", "created_name_collision":
		value := completeNativeLifecycleInventoryObject(t, d, "inventory-devices")
		rows := finalProvenanceObject(value, "devices")[runtimeID].([]any)
		row := completeNativeTestClone(t, rows[0].(map[string]any))
		if fault == "created_old_uuid" {
			row["udid"] = device
		} else {
			row["name"] = record["deviceName"]
		}
		finalProvenanceObject(value, "devices")[runtimeID] = append(rows, row)
		completeNativeLifecycleInventory(t, d, "inventory-devices", value)
	case "created_wrong_stdout":
		completeNativeLifecycleStream(t, d, "create-case-device", "stdout", []byte("BBBBBBBB-BBBB-BBBB-BBBB-BBBBBBBBBBBB\n"))
	case "created_intent_argv", "created_absence_path", "created_absence_hash":
		name := "runtime/device-create-intent.original.json"
		intent := d.Object(t, name)
		switch fault {
		case "created_intent_argv":
			intent["argv"] = []any{"/usr/bin/false"}
		case "created_absence_path":
			finalProvenanceObject(intent, "absenceInventory")["path"] = "processes/other/stdout.original"
		case "created_absence_hash":
			finalProvenanceObject(intent, "absenceInventory")["sha256"] = strings.Repeat("0", 64)
		}
		d.SetObject(t, name, intent)
	case "created_record":
		name := "runtime/device-created.original.json"
		value := d.Object(t, name)
		value["deviceName"] = "other"
		d.SetObject(t, name, value)
	case "cleanup_errors":
		cleanup["errors"] = []any{"actual cleanup failure"}
		saveCleanup()
	case "cleanup_device":
		cleanup["udid"] = "BBBBBBBB-BBBB-BBBB-BBBB-BBBBBBBBBBBB"
		saveCleanup()
	case "cleanup_state":
		cleanup["initialState"] = "Booting"
		saveCleanup()
	case "cleanup_status":
		cleanup["status"] = "CLAIMED"
		saveCleanup()
	case "cleanup_inventory_path":
		finalProvenanceObject(cleanup, "inventory")["path"] = "processes/unselected/stdout.original"
		saveCleanup()
	case "cleanup_inventory_hash":
		finalProvenanceObject(cleanup, "inventory")["sha256"] = strings.Repeat("0", 64)
		saveCleanup()
	case "closing_wrong_state":
		mutateOwn("owned-device-closing-inventory", func(row map[string]any) { row["state"] = "Booted" })
	case "closing_wrong_name":
		mutateOwn("owned-device-closing-inventory", func(row map[string]any) { row["name"] = "other" })
	case "closing_owned_missing":
		value := completeNativeLifecycleInventoryObject(t, d, "owned-device-closing-inventory")
		finalProvenanceObject(value, "devices")[runtimeID] = []any{}
		completeNativeLifecycleInventory(t, d, "owned-device-closing-inventory", value)
	case "created_still_present":
		value := completeNativeLifecycleInventoryObject(t, d, "inventory-created-device")
		completeNativeLifecycleInventory(t, d, "owned-device-closing-inventory", value)
	case "image_app_path", "image_data_path", "image_container_utf8":
		if fault == "image_app_path" {
			completeNativeLifecycleStream(t, d, "receiver-app-container", "stdout", []byte("/Users/m1/Wrong.app\n"))
		}
		if fault == "image_data_path" {
			completeNativeLifecycleStream(t, d, "receiver-data-container", "stdout", []byte("relative/data\n"))
		}
		if fault == "image_container_utf8" {
			completeNativeLifecycleStream(t, d, "receiver-app-container", "stdout", []byte{0xff})
		}
	case "image_outcome", "image_scope", "image_build", "image_installed_path", "image_executable_flag", "image_missing", "image_extra",
		"image_changed", "image_identifier", "image_executable", "image_info_digest", "image_dylib_bytes":
		name := "runtime/receiver-image-identity.original.json"
		image := d.Object(t, name)
		installed := finalProvenanceObject(image, "installed")
		switch fault {
		case "image_outcome":
			image["outcome"] = "MISMATCH"
		case "image_scope":
			image["scope"] = "one file only"
		case "image_build":
			finalProvenanceObject(image, "built")["executable"] = "wrong"
		case "image_installed_path":
			image["installedApp"] = "/Users/m1/other.app"
		case "image_executable_flag":
			image["executableNameMatches"] = false
		case "image_missing":
			image["missingImages"] = []any{"libMissing.dylib"}
		case "image_extra":
			image["extraImages"] = []any{"libExtra.dylib"}
		case "image_changed":
			image["changedImages"] = []any{"CherriSimulatorQAReceiver"}
		case "image_identifier":
			installed["bundleIdentifier"] = "org.other"
		case "image_executable":
			installed["executable"] = "other"
		case "image_info_digest":
			installed["infoPlistSHA256"] = "invalid"
		case "image_dylib_bytes":
			images := finalProvenanceObject(installed, "images")
			for name, value := range images {
				if strings.HasSuffix(name, ".dylib") {
					value.(map[string]any)["sha256"] = strings.Repeat("0", 64)
				}
			}
		}
		d.SetObject(t, name, image)
	// These intentionally inconsistent raw copies are applied after the normal
	// source-owned summaries are rebound below, still before provider sealing.
	case "missing_command_stderr":
		completeNativeLifecycleStream(t, d, target, "stderr", []byte("unique selected command warning\n"))
	case "missing_xctest_start", "missing_ready", "missing_private_inventory", "summary_process_missing", "captured_process_missing",
		"summary_process_label", "summary_process_digest", "captured_record_changed", "missing_command_start", "deduplicated_empty_stderr", "finish_journal_changed":
	default:
		t.Fatal("unimplemented causal lifecycle mutation", fault)
	}
	d.SetObject(t, startName, xstart)
	d.SetObject(t, finishName, finish)
	d.Result["plan"] = d.Plan
	completeNativeLifecycleSync(t, d, commands)
	switch fault {
	case "missing_xctest_start":
		delete(d.Originals, startName)
	case "missing_ready":
		delete(d.Originals, "runtime/ready.json")
	case "missing_private_inventory":
		delete(d.Originals, inventoryName)
	case "summary_process_missing":
		rows := d.Result["processes"].([]any)
		d.Result["processes"] = rows[:len(rows)-1]
	case "summary_process_label":
		rows := d.Result["processes"].([]any)
		rows[0].(map[string]any)["label"] = "unselected"
	case "summary_process_digest":
		rows := d.Result["processes"].([]any)
		finalProvenanceObject(rows[0].(map[string]any), "receipt")["sha256"] = strings.Repeat("0", 64)
	case "captured_process_missing", "captured_record_changed":
		owner := d.Object(t, "all-processes.original.json")
		rows := owner["captured"].([]any)
		if fault == "captured_process_missing" {
			owner["captured"] = rows[:len(rows)-1]
		} else {
			rows[0].(map[string]any)["firstInterruption"] = "SIGTERM"
		}
		d.SetObject(t, "all-processes.original.json", owner)
	case "missing_command_start":
		delete(d.Originals, "runtime/processes/"+target+"/process-started.original.json")
	case "missing_command_stderr", "deduplicated_empty_stderr":
		delete(d.Originals, "runtime/processes/"+target+"/stderr.original")
	case "finish_journal_changed":
		name := "runtime/processes/" + target + "/process-finished.original.json"
		value := d.Object(t, name)
		value["pid"] = 777
		d.SetObject(t, name, value)
	}
}

func completeNativeLifecycleFixtureNew(t *testing.T, options completeNativeLifecycleTestOptions, fault, target string) completeNativeLifecycleTestFixture {
	t.Helper()
	if options.Kind == "" {
		options.Kind = "case"
	}
	var build *completeNativeBuildObservation
	fixture := completeNativeCaseTestFixtureNew(t, options.Kind, "", 0, func(d *completeNativeCaseTestDraft) {
		build = d.Build
		commands := completeNativeLifecyclePopulate(t, d, options)
		completeNativeLifecycleMutate(t, d, commands, options, fault, target)
	})
	observed, err := fixture.observe(context.Background())
	if err != nil || observed == nil || build == nil {
		t.Fatal("all lifecycle controls must first pass the independently sealed owner/source/build layer", fault, err)
	}
	return completeNativeLifecycleTestFixture{fixture.archive, observed, build}
}

type completeNativeLifecycleControl struct {
	Name      string
	Fault     string
	Target    string
	Stage     string
	Rejection string
	Options   completeNativeLifecycleTestOptions
}

func completeNativeLifecycleControlRun(t *testing.T, control completeNativeLifecycleControl) {
	t.Helper()
	fixture := completeNativeLifecycleFixtureNew(t, control.Options, control.Fault, control.Target)
	check := func(stage string, err error) bool {
		if stage != control.Stage {
			if err != nil {
				t.Fatalf("mutation must reach its selected %s layer, stopped in %s: %v", control.Stage, stage, err)
			}
			return false
		}
		if control.Rejection != "" {
			if err == nil || !strings.Contains(err.Error(), control.Rejection) {
				t.Fatalf("selected %s causal guard %s did not reject: %v", stage, control.Rejection, err)
			}
		} else if err != nil {
			t.Fatalf("original-shaped positive %s layer failed: %v", stage, err)
		}
		return true
	}
	test, err := completeNativeCaseXCTest(fixture.Archive, fixture.Owner, fixture.Build)
	if check("xctest", err) {
		return
	}
	processes, err := completeNativeCaseProcesses(context.Background(), fixture.Archive, fixture.Owner, fixture.Build, test, control.Options.LiveSigning)
	if err == nil && (control.Fault == "receiver_already_stopped" || control.Fault == "shutdown_positive") {
		label := "receiver-close"
		exit := int64(3)
		if control.Fault == "shutdown_positive" {
			label = "owned-device-shutdown"
			exit = 1
		}
		row := processes[label]
		if row == nil || row.Cleanup == nil || row.Cleanup.Result != "EXIT_NONZERO" || row.Cleanup.ExitCode != exit ||
			row.Cleanup.RequiresClosingDeviceInventory != (label == "owned-device-shutdown") {
			t.Fatal("actual nonzero cleanup must stay nonzero and retain the inventory obligation", label)
		}
	}
	if check("processes", err) {
		return
	}
	device, err := completeNativeCaseDevice(fixture.Archive, fixture.Owner, processes)
	if check("device", err) {
		return
	}
	err = completeNativeCaseInstalledImage(fixture.Archive, fixture.Owner, fixture.Build, processes)
	if check("image", err) {
		return
	}
	if control.Stage != "all" || control.Rejection != "" {
		t.Fatal("unknown selected lifecycle stage", control.Stage)
	}
	if test == nil || test.PID != 39000 || device == nil || device.Created != control.Options.Created ||
		len(processes) == 0 || processes["actual-stored-engine-launch"] == nil || processes["receiver-close"] == nil ||
		processes["owned-device-closing-inventory"] == nil {
		t.Fatal("positive provenance chain must preserve selected test, owned device and every final boundary")
	}
	initial := control.Options.InitialState
	if initial == "" {
		initial = "Shutdown"
	}
	if device.InitialState != initial {
		t.Fatal("initial device state was not preserved")
	}
	// This intentionally stops at provenance observations. No immutable
	// semantic replay, signed workflow or formal requirement is accepted here.
}
