package main

import (
	"fmt"
	"path"
	"reflect"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const completeNativeCaseXCTestMethod = "CherriSimulatorQAUITests/CherriDifferentialBatchUITests/testDifferentialImportsAndRuntimeConsent"
const completeNativeCaseXCTestLabel = "CherriSimulatorQAUITests.CherriDifferentialBatchUITests testDifferentialImportsAndRuntimeConsent"

type completeNativeXCTestObservation struct {
	PID              int64
	Started          time.Time
	Finished         time.Time
	LogOriginal      completeNativeOriginal
	PrivateInventory completeNativeOriginal
}

// The private xcresult inventory is retained and authenticated as an owner's
// observation. Its individual body files are not represented as independent
// intake here. The complete actual text test log is independently read.
func completeNativeCaseXCTest(archive *completeNativeArchive, observed *completeNativeCaseObservation,
	build *completeNativeBuildObservation) (*completeNativeXCTestObservation, error) {
	if observed == nil || observed.Retained == nil || observed.Before == nil || observed.After == nil || build == nil {
		return nil, fmt.Errorf("COMPLETE_NATIVE_XCTEST_REQUIRED_OWNER_BUILD")
	}
	r := observed.Retained
	startPin, err := r.physical("runtime/xctest-process.started.original.json")
	if err != nil {
		return nil, err
	}
	finishPin, err := r.physical("runtime/xctest-process.finished.original.json")
	if err != nil {
		return nil, err
	}
	start, err := archive.object(startPin)
	if err != nil {
		return nil, err
	}
	finish, err := archive.object(finishPin)
	if err != nil {
		return nil, err
	}
	pid, pidOkay := finalProvenanceNumber(start, "pid")
	pgid, pgidOkay := finalProvenanceNumber(start, "pgid")
	readyLimit, readyNumber := finalProvenanceNumber(start, "startupTimeoutSeconds")
	whole, wholeNumber := finalProvenanceNumber(start, "wholeOwnerSeconds")
	privatePath := path.Join(observed.Runtime, "NativeComplete.xcresult")
	expectedArgv := []string{"/usr/bin/xcodebuild", "test-without-building", "-xctestrun",
		finalProvenanceString(build.Result, "xctestrun"), "-destination", "platform=iOS Simulator,id=" + observed.Device,
		"-parallel-testing-enabled", "NO", "-only-testing:" + completeNativeCaseXCTestMethod, "-resultBundlePath", privatePath}
	argv, argvOkay := completeNativeStringArray(start["argv"])
	if !completeNativeKeys(start, "argv", "pid", "pgid", "startedUTC", "startupTimeoutSeconds", "wholeOwnerSeconds", "privateResultBundle") ||
		!pidOkay || !pgidOkay || pid <= 1 || pid > 1<<31-1 || pid != pgid || pid == observed.Invocation.Process.PID ||
		!readyNumber || readyLimit != 120 || !wholeNumber || whole != 1200 || !argvOkay || !reflect.DeepEqual(argv, expectedArgv) ||
		finalProvenanceString(start, "privateResultBundle") != privatePath ||
		!reflect.DeepEqual(observed.OwnerProcesses["xctestStarted"], start) ||
		!reflect.DeepEqual(observed.OwnerProcesses["xctestFinished"], finish) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_XCTEST_ORIGINAL_START")
	}
	endPID, endNumber := finalProvenanceNumber(finish, "pid")
	exit, exitOkay := finalProvenanceNumber(finish, "exitCode")
	summaryExit, summaryNumber := finalProvenanceNumber(observed.Result, "xctestExit")
	if !completeNativeKeys(finish, "pid", "exitCode", "parentReaped", "completedUTC", "finishSignals",
		"groupBeforeCleanup", "ownedGroupCleanup", "groupAfterCleanup", "pendingError") ||
		!endNumber || endPID != pid || !exitOkay || exit != 0 || !summaryNumber || summaryExit != 0 ||
		!finalProvenanceBool(finish, "parentReaped", true) || !completeNativeNull(finish, "pendingError") ||
		!completeNativeAbsent(finish["groupBeforeCleanup"]) || !completeNativeAbsent(finish["groupAfterCleanup"]) ||
		!completeNativeExactJSON(finalProvenanceObject(finish, "ownedGroupCleanup"),
			`{"state":"NOT_NEEDED","signalSent":false,"errno":null}`) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_XCTEST_REAP_AND_GROUP_CLOSURE")
	}
	signals, signalArray := finish["finishSignals"].([]any)
	if !signalArray || len(signals) > 3 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_XCTEST_FINISH_SIGNALS")
	}
	previousSignal := -1
	for _, value := range signals {
		row, okay := value.(map[string]any)
		signal, number := finalProvenanceNumber(row, "signal")
		order := -1
		for i, n := range []int64{2, 15, 9} {
			if signal == n {
				order = i
			}
		}
		sent, sentOkay := row["sent"].(bool)
		if !okay || !number || !sentOkay || order <= previousSignal ||
			(sent && !completeNativeKeys(row, "signal", "sent")) ||
			(!sent && (!completeNativeKeys(row, "signal", "sent", "absent") || !finalProvenanceBool(row, "absent", true))) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_XCTEST_ORIGINAL_SIGNAL_SEQUENCE")
		}
		previousSignal = order
	}
	started, e1 := finalProvenanceTime(finalProvenanceString(start, "startedUTC"))
	finished, e2 := finalProvenanceTime(finalProvenanceString(finish, "completedUTC"))
	if e1 != nil || e2 != nil || !finished.After(started) ||
		started.Before(observed.Before.Finished) || finished.After(observed.After.Started) ||
		finished.Sub(started) > 1200*time.Second {
		return nil, fmt.Errorf("COMPLETE_NATIVE_XCTEST_OWNER_SOURCE_INTERVAL")
	}
	ready, err := r.object("runtime/ready.json")
	if err != nil {
		return nil, err
	}
	if !completeNativeExactJSON(ready, `{"ready":true}`) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_XCTEST_ORIGINAL_READY")
	}
	logPin, err := r.physical("runtime/xctest.log")
	if err != nil {
		return nil, err
	}
	raw, err := archive.original(logPin)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 || len(raw) > 16*1024*1024 || !utf8.Valid(raw) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_XCTEST_FULL_LOG")
	}
	text := string(raw)
	begin := "Test Case '-[" + completeNativeCaseXCTestLabel + "]' started."
	terminal := regexp.MustCompile("^Test Case '-\\[" + regexp.QuoteMeta(completeNativeCaseXCTestLabel) + "\\]' passed \\([0-9]+(?:\\.[0-9]+)? seconds\\)\\.$")
	cases := []string{}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "Test Case ") {
			cases = append(cases, line)
		}
	}
	if len(cases) != 2 || strings.Count(text, begin) != 1 || cases[0] != begin || !terminal.MatchString(cases[1]) ||
		!strings.Contains(text, "Executed 1 test, with 0 failures (0 unexpected)") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_XCTEST_EXACT_ONE_METHOD_PASS")
	}
	inventoryPin, err := r.physical("private-xcresult-inventory.original.json")
	if err != nil {
		return nil, err
	}
	inventory, err := archive.object(inventoryPin)
	if err != nil {
		return nil, err
	}
	if !completeNativeKeys(inventory, "schema", "path", "members", "bytes", "bodyIncludedInSemanticBundle", "independentBodyIntakeExecuted") ||
		finalProvenanceString(inventory, "schema") != "cherri-private-xcresult-retention-inventory/1" ||
		finalProvenanceString(inventory, "path") != privatePath ||
		!finalProvenanceBool(inventory, "bodyIncludedInSemanticBundle", false) ||
		!finalProvenanceBool(inventory, "independentBodyIntakeExecuted", false) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_XCTEST_TRUTHFUL_PRIVATE_INVENTORY")
	}
	members := finalProvenanceObject(inventory, "members")
	total, totalOkay := finalProvenanceNumber(inventory, "bytes")
	if len(members) == 0 || len(members) > 10000 || !totalOkay || total <= 0 || total > 256*1024*1024 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_XCTEST_PRIVATE_INVENTORY_BOUNDS")
	}
	var counted int64
	for name, value := range members {
		row, okay := value.(map[string]any)
		n, number := finalProvenanceNumber(row, "bytes")
		if !okay || !completeNativePath(name) || !completeNativeKeys(row, "bytes", "sha256") ||
			!number || n < 0 || n > 64*1024*1024 || !finalProvenanceHex(finalProvenanceString(row, "sha256"), 64) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_XCTEST_PRIVATE_INVENTORY_ROW")
		}
		counted += n
	}
	if counted != total {
		return nil, fmt.Errorf("COMPLETE_NATIVE_XCTEST_PRIVATE_TOTAL")
	}
	return &completeNativeXCTestObservation{pid, started, finished, logPin, inventoryPin}, nil
}
