package main

import (
	"context"
	"fmt"
	"path"
	"reflect"
	"time"
)

type completeNativeCaseCommand struct {
	Label   string
	Argv    []string
	Seconds int64
}

type completeNativeCaseCaptured struct {
	Record           map[string]any
	Process          *completeNativeProcessObservation
	RecordOriginal   completeNativeOriginal
	StartedOriginal  completeNativeOriginal
	FinishedOriginal completeNativeOriginal
	StdoutOriginal   completeNativeOriginal
	StderrOriginal   completeNativeOriginal
	Cleanup          *completeNativeCleanupProcessObservation
}

const completeNativePBCopyExec = "import os,sys\nwith open(sys.argv[2], 'rb') as original:\n os.dup2(original.fileno(), 0)\n os.execv('/usr/bin/xcrun', ['/usr/bin/xcrun','simctl','pbcopy',sys.argv[1]])\n"

func completeNativeCaseCommandSpecs(archive *completeNativeArchive, observed *completeNativeCaseObservation,
	build *completeNativeBuildObservation, liveSigning bool) ([]completeNativeCaseCommand, error) {
	plan := observed.Plan
	nonce := finalProvenanceString(plan, "runNonce")
	repo := finalProvenanceString(plan, "repo")
	python := finalProvenanceString(
		finalProvenanceObject(observed.Invocation.Provider.Plan, "pythonExecutable"), "path")
	inputRoot := path.Join(observed.Runtime, "case-"+nonce+"-inputs")
	commands := []completeNativeCaseCommand{{"memory-admission", []string{"/usr/bin/vm_stat"}, 5}}
	add := func(label string, seconds int64, argv ...string) {
		commands = append(commands, completeNativeCaseCommand{label, argv, seconds})
	}
	if liveSigning {
		if observed.Kind != "case" || finalProvenanceString(observed.Case, "requirement") != "BRG26" {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_LIVE_SIGNING_SCOPE")
		}
	} else {
		roles := []string{""}
		if observed.Kind == "dedicated53" {
			roles = []string{"target"}
			if finalProvenanceString(observed.Case, "requirement") == "M02" {
				roles = append(roles, "caller")
			}
		}
		for _, role := range roles {
			label := "sign-original-packet"
			folder := inputRoot
			if role != "" {
				label = "sign-original-" + role
				folder = path.Join(folder, role)
			}
			add(label, 120, "/usr/bin/shortcuts", "sign", "--mode", "anyone", "--input", path.Join(folder, "unsigned.original.shortcut"),
				"--output", path.Join(folder, "signed.original.shortcut"))
		}
	}
	for _, part := range []string{"runtimes", "devicetypes", "devices"} {
		add("inventory-"+part, 15, "/usr/bin/xcrun", "simctl", "list", part, "--json")
	}
	policy := finalProvenanceObject(plan, "devicePolicy")
	created := finalProvenanceString(policy, "mode") == "create-only-case-owned"
	prefix := "Cherri-Complete-"
	fixturePrefix := "complete-"
	if observed.Kind == "dedicated53" {
		prefix = "Cherri-Dedicated53-"
		fixturePrefix = "dedicated53-"
	}
	if created {
		add("create-case-device", 30, "/usr/bin/xcrun", "simctl", "create", prefix+nonce,
			finalProvenanceString(policy, "deviceTypeIdentifier"), finalProvenanceString(policy, "runtimeId"))
		add("inventory-created-device", 15, "/usr/bin/xcrun", "simctl", "list", "devices", "--json")
	}
	add("session-pre-import", 310, python, "-B", path.Join(repo, "tools/shortcuts-simulator-qa/simulator_phase_boundary.py"),
		"--repo", repo, "--root", path.Join(observed.Runtime, "session-pre-import"), "--udid", observed.Device,
		"--source-sha", finalProvenanceString(plan, "controllerCommitSha"), "--run-id", finalProvenanceString(plan, "runId"),
		"--attempt", "1", "--fixture-id", fixturePrefix+nonce, "--phase", "pre-import")
	add("receiver-install", 90, "/usr/bin/xcrun", "simctl", "install", observed.Device, finalProvenanceString(build.Result, "receiverApp"))
	add("receiver-app-container", 25, "/usr/bin/xcrun", "simctl", "get_app_container", observed.Device, "org.cherrilang.qa.Receiver", "app")
	add("receiver-fresh-launch", 60, "/usr/bin/xcrun", "simctl", "launch", "--terminate-running-process", observed.Device, "org.cherrilang.qa.Receiver")
	add("receiver-data-container", 25, "/usr/bin/xcrun", "simctl", "get_app_container", observed.Device, "org.cherrilang.qa.Receiver", "data")
	add("clipboard-reset", 25, python, "-I", "-B", "-c", completeNativePBCopyExec, observed.Device,
		path.Join(observed.Runtime, "case-"+nonce+"-reset-request.original.txt"))
	add("clipboard-reset-readback", 25, "/usr/bin/xcrun", "simctl", "pbpaste", observed.Device)
	requestName := "runtime/case-" + nonce + "-engine-request.original.json"
	request, err := observed.Retained.physical(requestName)
	if err != nil {
		return nil, err
	}
	if _, err := archive.original(request); err != nil {
		return nil, err
	}
	add("actual-stored-engine-launch", 30, "/usr/bin/env",
		"SIMCTL_CHILD_CHERRI_NATIVE_ENGINE_REQUEST="+path.Join(observed.Root, requestName),
		"SIMCTL_CHILD_CHERRI_NATIVE_ENGINE_REQUEST_SHA256="+request.SHA256,
		"/usr/bin/xcrun", "simctl", "launch", "--terminate-running-process", observed.Device, "org.cherrilang.qa.Receiver")
	if _, present := finalProvenanceObject(observed.Export, "raw")["clipboard"]; present {
		add("actual-clipboard", 25, "/usr/bin/xcrun", "simctl", "pbpaste", observed.Device)
	}
	add("receiver-close", 15, "/usr/bin/xcrun", "simctl", "terminate", observed.Device, "org.cherrilang.qa.Receiver")
	lease, err := archive.object(observed.OwnerOriginals["deviceLease"])
	if err != nil {
		return nil, err
	}
	if created || finalProvenanceString(lease, "initialState") == "Shutdown" {
		add("owned-device-shutdown", 15, "/usr/bin/xcrun", "simctl", "shutdown", observed.Device)
	}
	if created {
		add("owned-device-delete", 30, "/usr/bin/xcrun", "simctl", "delete", observed.Device)
	}
	add("owned-device-closing-inventory", 15, "/usr/bin/xcrun", "simctl", "list", "devices", "--json")
	return commands, nil
}

// Every declared operation is joined to its complete original stdout/stderr and
// process journals. Only two explicit cleanup commands may have a nonzero
// observation; their real outcome is retained. The caller must validate the
// closing device inventory and actual native/sign/import evidence separately.
func completeNativeCaseProcesses(ctx context.Context, archive *completeNativeArchive,
	observed *completeNativeCaseObservation, build *completeNativeBuildObservation,
	test *completeNativeXCTestObservation, liveSigning bool) (map[string]*completeNativeCaseCaptured, error) {
	if observed == nil || observed.Retained == nil || observed.Before == nil || observed.After == nil || build == nil || test == nil {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_PROCESSES_REQUIRED_LAYERS")
	}
	specs, err := completeNativeCaseCommandSpecs(archive, observed, build, liveSigning)
	if err != nil {
		return nil, err
	}
	rows := finalProvenanceArray(observed.Result, "processes")
	originals, originalArray := observed.OwnerProcesses["captured"].([]any)
	if len(rows) != len(specs) || !originalArray || len(originals) != len(specs) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_ALL_DECLARED_PROCESS_GROUPS")
	}
	result := map[string]*completeNativeCaseCaptured{}
	previous := observed.Started
	for i, spec := range specs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		summary, okay := rows[i].(map[string]any)
		pin := finalProvenanceObject(summary, "receipt")
		size, sizeOkay := finalProvenanceNumber(pin, "bytes")
		if !okay || !completeNativeKeys(summary, "label", "receipt") || finalProvenanceString(summary, "label") != spec.Label ||
			!completeNativeKeys(pin, "bytes", "sha256") || !sizeOkay || size <= 0 ||
			!finalProvenanceHex(finalProvenanceString(pin, "sha256"), 64) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_PROCESS_SUMMARY")
		}
		folder := "runtime/processes/" + spec.Label + "/"
		recordPin, err := observed.Retained.bound(folder+"process.original.json",
			completeNativeOriginal{Bytes: size, SHA256: finalProvenanceString(pin, "sha256")})
		if err != nil {
			return nil, err
		}
		record, err := archive.object(recordPin)
		if err != nil {
			return nil, err
		}
		seconds, secondsOkay := finalProvenanceNumber(record, "declaredChildSeconds")
		execution, exOkay := completeNativeReal(record["executionDeadlineMonotonic"])
		cleanup, cleanOkay := completeNativeReal(record["cleanupDeadlineMonotonic"])
		argv, argvOkay := completeNativeStringArray(record["argv"])
		if !completeNativeKeys(record, "argv", "observation", "details", "firstInterruption", "declaredChildSeconds",
			"executionDeadlineMonotonic", "cleanupDeadlineMonotonic") || !completeNativeNull(record, "firstInterruption") ||
			!reflect.DeepEqual(record, originals[i]) || !secondsOkay || seconds != spec.Seconds ||
			!exOkay || !cleanOkay || execution <= 0 || cleanup-execution != 8 ||
			!argvOkay || !reflect.DeepEqual(argv, spec.Argv) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_EXACT_CAPTURED_COMMAND: %s", spec.Label)
		}
		details := finalProvenanceObject(record, "details")
		streams := map[string]completeNativeOriginal{}
		for _, name := range []string{"stdout", "stderr"} {
			detail := finalProvenanceObject(details, name)
			n, number := finalProvenanceNumber(detail, "bytes")
			if !number || n < 0 || n > 2*1024*1024 || !finalProvenanceHex(finalProvenanceString(detail, "sha256"), 64) {
				return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_CAPTURE_STREAM_DESCRIPTOR")
			}
			pin, err := observed.Retained.bound(folder+name+".original", completeNativeOriginal{
				Bytes: n, SHA256: finalProvenanceString(detail, "sha256")})
			if err != nil {
				return nil, err
			}
			streams[name] = pin
		}
		startedPin, err := observed.Retained.physical(folder + "process-started.original.json")
		if err != nil {
			return nil, err
		}
		finishedPin, err := observed.Retained.physical(folder + "process-finished.original.json")
		if err != nil {
			return nil, err
		}
		row := &completeNativeCaseCaptured{Record: record, RecordOriginal: recordPin, StartedOriginal: startedPin,
			FinishedOriginal: finishedPin, StdoutOriginal: streams["stdout"], StderrOriginal: streams["stderr"]}
		if spec.Label == "receiver-close" || spec.Label == "owned-device-shutdown" {
			closure, err := completeNativeCapturedCleanupProcess(archive, finalProvenanceObject(record, "observation"), details,
				startedPin, finishedPin, streams["stdout"], streams["stderr"], previous, observed.Finished, spec.Seconds, 2*1024*1024, spec.Label)
			if err != nil {
				return nil, err
			}
			row.Cleanup = closure
			row.Process = closure.Process
			if closure.RequiresClosingDeviceInventory != (spec.Label == "owned-device-shutdown") {
				return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_EXPLICIT_SHUTDOWN_OBLIGATION")
			}
		} else {
			process, err := completeNativeCapturedProcess(archive, finalProvenanceObject(record, "observation"), details,
				startedPin, finishedPin, streams["stdout"], streams["stderr"], previous, observed.Finished, spec.Seconds, 2*1024*1024)
			if err != nil {
				return nil, err
			}
			row.Process = process
		}
		if row.Process == nil || row.Process.PID == test.PID || row.Process.PID == observed.Invocation.Process.PID {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_INDEPENDENT_CHILD_IDENTITY")
		}
		previous = row.Process.Finished
		result[spec.Label] = row
	}
	// These boundaries are emitted by three actual independent observers:
	// source binding, the synchronous command owner, and the separate XCTest.
	firstAfterSource := specs[1].Label
	closing := result["owned-device-closing-inventory"].Process
	if result["memory-admission"].Process.Finished.After(observed.Before.Started) ||
		result[firstAfterSource].Process.Started.Before(observed.Before.Finished) ||
		result["session-pre-import"].Process.Finished.After(test.Started) ||
		result["receiver-install"].Process.Started.Before(test.Started) ||
		result["actual-stored-engine-launch"].Process.Finished.After(test.Finished) ||
		result["receiver-close"].Process.Started.Before(test.Finished) ||
		closing.Finished.After(observed.After.Started) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_SOURCE_XCTEST_PROCESS_ORDER")
	}
	if clipboard, present := result["actual-clipboard"]; present && clipboard.Process.Finished.After(test.Finished) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_CLIPBOARD_WITHIN_XCTEST")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// Used only for cross-observer ordering, never as a substitute for a captured
// process's journal/stream/exit validation.
func completeNativeCaseWithin(value time.Time, lower, upper time.Time) bool {
	return !value.Before(lower) && !value.After(upper)
}
