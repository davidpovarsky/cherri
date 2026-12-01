package main

import (
	"bytes"
	"fmt"
	"time"
)

// This observation preserves the capture helper's actual result and exit code.
// It grants no case acceptance: the caller must authenticate exact argv, source,
// device identity, initial state and the independent closing inventory.
type completeNativeCleanupProcessObservation struct {
	Process                        *completeNativeProcessObservation
	Result                         string
	ExitCode                       int64
	RequiresClosingDeviceInventory bool
}

// Only these two original cleanup labels have a nonzero-result contract.
// Receiver termination follows termination_is_stopped exactly. Shutdown still
// requires the caller's authenticated closing-inventory proof, including when
// the shutdown command itself exits zero.
func completeNativeCapturedCleanupProcess(archive *completeNativeArchive, observation, details map[string]any,
	startPin, finishPin, stdoutPin, stderrPin completeNativeOriginal,
	lower, upper time.Time, maximumSeconds, streamLimit int64, label string) (*completeNativeCleanupProcessObservation, error) {
	if label != "receiver-close" && label != "owned-device-shutdown" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CLEANUP_LABEL")
	}
	process, err := completeNativeCapturedProcessCore(archive, observation, details,
		startPin, finishPin, stdoutPin, stderrPin, lower, upper, maximumSeconds, streamLimit, true)
	if err != nil {
		return nil, err
	}
	result := finalProvenanceString(observation, "result")
	exit, _ := finalProvenanceNumber(observation, "exitCode")
	if label == "receiver-close" && result != "PASS" &&
		(exit != 3 || !bytes.Contains(process.Stderr, []byte("NSPOSIXErrorDomain, code=3")) ||
			!bytes.Contains(process.Stderr, []byte("No such process"))) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RECEIVER_NOT_STOPPED")
	}
	return &completeNativeCleanupProcessObservation{
		Process: process, Result: result, ExitCode: exit,
		RequiresClosingDeviceInventory: label == "owned-device-shutdown",
	}, nil
}
