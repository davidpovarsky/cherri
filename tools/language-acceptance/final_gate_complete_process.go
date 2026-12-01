package main

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"time"
)

type completeNativeProcessObservation struct {
	PID      int64
	Started  time.Time
	Finished time.Time
	Stdout   []byte
	Stderr   []byte
}

func completeNativeReal(value any) (float64, bool) {
	number, okay := value.(json.Number)
	if !okay {
		return 0, false
	}
	n, err := number.Float64()
	return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
}

func completeNativeNull(object map[string]any, names ...string) bool {
	for _, name := range names {
		value, present := object[name]
		if !present || value != nil {
			return false
		}
	}
	return true
}

func completeNativeAbsent(value any) bool {
	row, okay := value.(map[string]any)
	return okay && completeNativeKeys(row, "state", "present", "errno") &&
		finalProvenanceString(row, "state") == "ABSENT" &&
		finalProvenanceBool(row, "present", false) && completeNativeNull(row, "errno")
}

// The unchanged qualified Darwin helper has no separate recorded SID/PGID
// fields. Its start_new_session and same actual PID killpg queries are the
// authority. Do not manufacture process identity fields that it did not emit.
func completeNativeCapturedProcess(archive *completeNativeArchive, observation, process map[string]any,
	startOriginal, finishOriginal, stdoutOriginal, stderrOriginal completeNativeOriginal,
	lower, upper time.Time, maximumSeconds, streamLimit int64) (*completeNativeProcessObservation, error) {
	return completeNativeCapturedProcessCore(archive, observation, process,
		startOriginal, finishOriginal, stdoutOriginal, stderrOriginal,
		lower, upper, maximumSeconds, streamLimit, false)
}

// Positive exits are admitted only through the two explicit cleanup policies.
// The default API above retains every original PASS-only condition.
func completeNativeCapturedProcessCore(archive *completeNativeArchive, observation, process map[string]any,
	startOriginal, finishOriginal, stdoutOriginal, stderrOriginal completeNativeOriginal,
	lower, upper time.Time, maximumSeconds, streamLimit int64, allowPositiveExit bool) (*completeNativeProcessObservation, error) {
	exit, exitOkay := finalProvenanceNumber(observation, "exitCode")
	elapsed, elapsedOkay := finalProvenanceNumber(observation, "elapsedMs")
	pid, pidOkay := finalProvenanceNumber(process, "pid")
	returned, returnedOkay := finalProvenanceNumber(process, "returnCodeObserved")
	positiveExit := allowPositiveExit && finalProvenanceString(observation, "result") == "EXIT_NONZERO" &&
		exitOkay && exit > 0 && exit <= 255
	groupBeforeClosed := completeNativeAbsent(process["groupBeforeCleanup"])
	if positiveExit {
		// Actual capture() samples this field only on its PASS path.
		groupBeforeClosed = completeNativeNull(process, "groupBeforeCleanup")
	}
	if !completeNativeKeys(observation, "result", "exitCode", "elapsedMs") ||
		(!positiveExit && (finalProvenanceString(observation, "result") != "PASS" || !exitOkay || exit != 0)) ||
		!elapsedOkay || elapsed < 0 || elapsed > maximumSeconds*1000 ||
		!completeNativeKeys(process, "startedAt", "stdin", "pid", "returnCodeObserved",
			"cleanupGroupSignalSent", "cleanupParentReaped", "groupPresentAfterCleanup",
			"groupBeforeCleanup", "groupAfterCleanup", "cleanupGroupSignal", "stdout", "stderr", "finishedAt") ||
		!pidOkay || pid <= 1 || pid > 1<<31-1 || !returnedOkay || returned != exit ||
		finalProvenanceString(process, "stdin") != "DEVNULL" ||
		!finalProvenanceBool(process, "cleanupParentReaped", true) ||
		!finalProvenanceBool(process, "groupPresentAfterCleanup", false) ||
		!groupBeforeClosed ||
		!completeNativeAbsent(process["groupAfterCleanup"]) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CAPTURE_CLOSURE")
	}
	signal := finalProvenanceObject(process, "cleanupGroupSignal")
	state := finalProvenanceString(signal, "state")
	if !completeNativeKeys(signal, "state", "signalSent", "errno") || !completeNativeNull(signal, "errno") ||
		(state != "SENT" && state != "ABSENT") ||
		!finalProvenanceBool(signal, "signalSent", state == "SENT") ||
		!finalProvenanceBool(process, "cleanupGroupSignalSent", state == "SENT") ||
		(positiveExit && state != "ABSENT") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CAPTURE_GROUP_SIGNAL")
	}
	started, err1 := finalProvenanceTime(finalProvenanceString(process, "startedAt"))
	finished, err2 := finalProvenanceTime(finalProvenanceString(process, "finishedAt"))
	if err1 != nil || err2 != nil || finished.Before(started) ||
		started.Before(lower) || finished.After(upper) ||
		finished.Sub(started).Seconds() > float64(maximumSeconds)+1 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CAPTURE_TIME")
	}
	start, err := archive.object(startOriginal)
	if err != nil {
		return nil, err
	}
	finish, err := archive.object(finishOriginal)
	if err != nil {
		return nil, err
	}
	startPID, number := finalProvenanceNumber(start, "pid")
	if !completeNativeKeys(start, "startedAt", "stdin", "pid", "returnCodeObserved",
		"cleanupGroupSignalSent", "cleanupParentReaped", "groupPresentAfterCleanup",
		"groupBeforeCleanup", "groupAfterCleanup", "cleanupGroupSignal", "stdout", "stderr") ||
		!number || startPID != pid || finalProvenanceString(start, "startedAt") != finalProvenanceString(process, "startedAt") ||
		finalProvenanceString(start, "stdin") != "DEVNULL" ||
		!completeNativeNull(start, "returnCodeObserved", "groupPresentAfterCleanup", "groupBeforeCleanup",
			"groupAfterCleanup", "cleanupGroupSignal") ||
		!finalProvenanceBool(start, "cleanupParentReaped", true) ||
		!finalProvenanceBool(start, "cleanupGroupSignalSent", false) || !reflect.DeepEqual(finish, process) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CAPTURE_JOURNALS")
	}
	out := &completeNativeProcessObservation{PID: pid, Started: started, Finished: finished}
	for _, item := range []struct {
		key string
		pin completeNativeOriginal
	}{{"stdout", stdoutOriginal}, {"stderr", stderrOriginal}} {
		body, err := archive.original(item.pin)
		if err != nil {
			return nil, err
		}
		n, valid := finalProvenanceNumber(finalProvenanceObject(process, item.key), "bytes")
		before := finalProvenanceObject(start, item.key)
		beforeBytes, beforeNumber := finalProvenanceNumber(before, "bytes")
		after := finalProvenanceObject(process, item.key)
		if !completeNativeKeys(after, "bytes", "overflow", "eof", "sha256") ||
			!valid || n != int64(len(body)) || n > streamLimit ||
			finalProvenanceString(after, "sha256") != finalProvenanceDigest(body) ||
			!finalProvenanceBool(after, "eof", true) || !finalProvenanceBool(after, "overflow", false) ||
			!completeNativeKeys(before, "bytes", "overflow", "eof", "sha256") ||
			!beforeNumber || beforeBytes != 0 || finalProvenanceString(before, "sha256") != finalProvenanceDigest(nil) ||
			!finalProvenanceBool(before, "eof", false) || !finalProvenanceBool(before, "overflow", false) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CAPTURE_STREAM")
		}
		if item.key == "stdout" {
			out.Stdout = body
		} else {
			out.Stderr = body
		}
	}
	return out, nil
}
