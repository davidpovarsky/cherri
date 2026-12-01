package main

import (
	"context"
	"strings"
	"testing"
	"time"
)

type completeNativeCleanupTestFixture struct {
	archive                       *completeNativeArchive
	observation, details          map[string]any
	start, finish, stdout, stderr completeNativeOriginal
	lower, upper                  time.Time
	maximumSeconds, streamLimit   int64
}

// All inputs below are synthetic parser originals, not native evidence. Every
// causal mutation is materialized into a fresh ZIP with matching whole-file
// pins before the production parser is called. No child or native helper runs.
func completeNativeCleanupFixture(t *testing.T, exit int64, fault string) completeNativeCleanupTestFixture {
	t.Helper()
	f := completeNativeCleanupTestFixture{maximumSeconds: 15, streamLimit: 2 * 1024 * 1024}
	f.lower = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	f.upper = f.lower.Add(20 * time.Second)
	out := []byte("retained cleanup stdout\n")
	errout := []byte("simctl: NSPOSIXErrorDomain, code=3: No such process\n")
	switch fault {
	case "plain_stderr":
		errout = []byte("ordinary cleanup status\n")
	case "missing_domain":
		errout = []byte("code=3: No such process\n")
	case "wrong_error_code":
		errout = []byte("NSPOSIXErrorDomain, code=4: No such process\n")
	case "missing_no_such":
		errout = []byte("NSPOSIXErrorDomain, code=3: permission failure\n")
	case "markers_stdout":
		out, errout = errout, nil
	}
	empty := map[string]any{"bytes": 0, "sha256": finalProvenanceDigest(nil), "eof": false, "overflow": false}
	start := map[string]any{
		"startedAt": "2026-12-01T00:00:02Z", "stdin": "DEVNULL", "pid": 42,
		"returnCodeObserved": nil, "cleanupGroupSignalSent": false, "cleanupParentReaped": true,
		"groupPresentAfterCleanup": nil, "groupBeforeCleanup": nil, "groupAfterCleanup": nil, "cleanupGroupSignal": nil,
		"stdout": completeNativeTestClone(t, empty), "stderr": completeNativeTestClone(t, empty),
	}
	absent := map[string]any{"state": "ABSENT", "present": false, "errno": nil}
	details := map[string]any{
		"startedAt": "2026-12-01T00:00:02Z", "finishedAt": "2026-12-01T00:00:03Z",
		"stdin": "DEVNULL", "pid": 42, "returnCodeObserved": exit,
		"cleanupGroupSignalSent": false, "cleanupParentReaped": true, "groupPresentAfterCleanup": false,
		"groupBeforeCleanup": nil, "groupAfterCleanup": completeNativeTestClone(t, absent),
		"cleanupGroupSignal": map[string]any{"state": "ABSENT", "signalSent": false, "errno": nil},
		"stdout":             map[string]any{"bytes": len(out), "sha256": finalProvenanceDigest(out), "eof": true, "overflow": false},
		"stderr":             map[string]any{"bytes": len(errout), "sha256": finalProvenanceDigest(errout), "eof": true, "overflow": false},
	}
	observation := map[string]any{"result": "EXIT_NONZERO", "exitCode": exit, "elapsedMs": 1000}
	if exit == 0 {
		observation["result"] = "PASS"
		details["groupBeforeCleanup"] = completeNativeTestClone(t, absent)
	}
	switch fault {
	case "zero_exit":
		observation["exitCode"], details["returnCodeObserved"] = 0, 0
	case "pass_positive":
		observation["result"] = "PASS"
	case "signal_exit":
		observation["exitCode"], details["returnCodeObserved"] = -15, -15
	case "exit_256":
		observation["exitCode"], details["returnCodeObserved"] = 256, 256
	case "timeout":
		observation["result"] = "TIMEOUT"
	case "interrupted":
		observation["result"] = "INTERRUPTED"
	case "failed":
		observation["result"] = "FAIL"
	case "boolean_exit":
		observation["exitCode"] = true
	case "null_exit":
		observation["exitCode"] = nil
	case "fractional_exit":
		observation["exitCode"] = 3.5
	case "return_mismatch":
		details["returnCodeObserved"] = 4
	case "before_absent":
		details["groupBeforeCleanup"] = completeNativeTestClone(t, absent)
	case "before_missing":
		delete(details, "groupBeforeCleanup")
	case "before_null":
		details["groupBeforeCleanup"] = nil
	case "after_present":
		details["groupPresentAfterCleanup"] = true
		details["groupAfterCleanup"] = map[string]any{"state": "PRESENT", "present": true, "errno": nil}
	case "after_unknown":
		details["groupAfterCleanup"] = map[string]any{"state": "PERMISSION_DENIED", "present": nil, "errno": 1}
	case "unreaped":
		details["cleanupParentReaped"] = false
	case "stdin_inherited":
		details["stdin"] = "inherited"
	case "cleanup_signal":
		details["cleanupGroupSignalSent"] = true
		details["cleanupGroupSignal"] = map[string]any{"state": "SENT", "signalSent": true, "errno": nil}
	case "signal_inconsistent":
		details["cleanupGroupSignalSent"] = true
	case "signal_errno":
		details["cleanupGroupSignal"].(map[string]any)["errno"] = 1
	case "elapsed_limit":
		observation["elapsedMs"] = 15001
	case "outside_time":
		details["finishedAt"] = "2026-12-01T00:00:21Z"
	case "duration_limit":
		details["finishedAt"] = "2026-12-01T00:00:19Z"
	case "start_pid":
		start["pid"] = 43
	case "start_group":
		start["groupBeforeCleanup"] = completeNativeTestClone(t, absent)
	case "stdout_eof":
		details["stdout"].(map[string]any)["eof"] = false
	case "stderr_eof":
		details["stderr"].(map[string]any)["eof"] = false
	case "overflow":
		details["stderr"].(map[string]any)["overflow"] = true
	case "stream_digest":
		details["stderr"].(map[string]any)["sha256"] = strings.Repeat("0", 64)
	case "stream_size":
		details["stderr"].(map[string]any)["bytes"] = len(errout) + 1
	case "stream_cap":
		f.streamLimit = 1
	case "start_stream":
		start["stdout"].(map[string]any)["bytes"] = 1
	}
	finish := completeNativeTestClone(t, details)
	if fault == "finish_pid" {
		finish["pid"] = 43
	}
	members := []completeNativeTestMember{}
	add := func(name string, body []byte) completeNativeOriginal {
		members = append(members, completeNativeTestMember{name, body, 0o600})
		return completeNativeOriginal{name, int64(len(body)), finalProvenanceDigest(body)}
	}
	f.start = add("process-started.original.json", completeNativeTestJSON(t, start))
	f.finish = add("process-finished.original.json", completeNativeTestJSON(t, finish))
	f.stdout = add("stdout.original", out)
	f.stderr = add("stderr.original", errout)
	observedPin := add("observation.original.json", completeNativeTestJSON(t, observation))
	detailsPin := add("details.original.json", completeNativeTestJSON(t, details))
	filename, archivePin, inventory := completeNativeTestArchive(t, members)
	var err error
	f.archive, err = completeNativeReadArchive(context.Background(), filename, archivePin, inventory)
	if err != nil {
		t.Fatal("synthetic ZIP must pass physical byte intake before semantic mutation", err)
	}
	f.observation, err = f.archive.object(observedPin)
	if err != nil {
		t.Fatal(err)
	}
	f.details, err = f.archive.object(detailsPin)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestCompleteNativeCleanupProcessPolicies(t *testing.T) {
	controls := []struct {
		name, label      string
		exit             int64
		fault, rejection string
	}{
		{"receiver_pass", "receiver-close", 0, "plain_stderr", ""},
		{"receiver_already_stopped", "receiver-close", 3, "", ""},
		{"shutdown_pass", "owned-device-shutdown", 0, "", ""},
		{"shutdown_positive_exit", "owned-device-shutdown", 1, "plain_stderr", ""},
		{"shutdown_highest_exit", "owned-device-shutdown", 255, "", ""},
		{"unknown_label", "unreviewed-cleanup", 3, "", "CLEANUP_LABEL"},
		{"delete_not_admitted", "owned-device-delete", 3, "", "CLEANUP_LABEL"},
		{"empty_label", "", 3, "", "CLEANUP_LABEL"},
		{"receiver_wrong_exit", "receiver-close", 1, "", "RECEIVER_NOT_STOPPED"},
		{"receiver_missing_domain", "receiver-close", 3, "missing_domain", "RECEIVER_NOT_STOPPED"},
		{"receiver_wrong_error_code", "receiver-close", 3, "wrong_error_code", "RECEIVER_NOT_STOPPED"},
		{"receiver_missing_no_such_process", "receiver-close", 3, "missing_no_such", "RECEIVER_NOT_STOPPED"},
		{"receiver_markers_only_stdout", "receiver-close", 3, "markers_stdout", "RECEIVER_NOT_STOPPED"},
		{"nonzero_result_with_zero_exit", "receiver-close", 3, "zero_exit", "CAPTURE_CLOSURE"},
		{"pass_result_with_positive_exit", "receiver-close", 3, "pass_positive", "CAPTURE_CLOSURE"},
		{"negative_signal_exit", "owned-device-shutdown", 3, "signal_exit", "CAPTURE_CLOSURE"},
		{"exit_outside_wait_status", "owned-device-shutdown", 3, "exit_256", "CAPTURE_CLOSURE"},
		{"timeout_not_cleanup_success", "owned-device-shutdown", 3, "timeout", "CAPTURE_CLOSURE"},
		{"interruption_not_cleanup_success", "owned-device-shutdown", 3, "interrupted", "CAPTURE_CLOSURE"},
		{"failure_not_cleanup_success", "owned-device-shutdown", 3, "failed", "CAPTURE_CLOSURE"},
		{"boolean_exit", "receiver-close", 3, "boolean_exit", "CAPTURE_CLOSURE"},
		{"null_exit", "receiver-close", 3, "null_exit", "CAPTURE_CLOSURE"},
		{"fractional_exit", "receiver-close", 3, "fractional_exit", "CAPTURE_CLOSURE"},
		{"returned_exit_disagrees", "receiver-close", 3, "return_mismatch", "CAPTURE_CLOSURE"},
		{"nonzero_before_not_null", "receiver-close", 3, "before_absent", "CAPTURE_CLOSURE"},
		{"nonzero_before_missing", "receiver-close", 3, "before_missing", "CAPTURE_CLOSURE"},
		{"pass_before_null", "receiver-close", 0, "before_null", "CAPTURE_CLOSURE"},
		{"after_group_present", "receiver-close", 3, "after_present", "CAPTURE_CLOSURE"},
		{"after_group_unknown", "receiver-close", 3, "after_unknown", "CAPTURE_CLOSURE"},
		{"parent_not_reaped", "receiver-close", 3, "unreaped", "CAPTURE_CLOSURE"},
		{"stdin_inherited", "receiver-close", 3, "stdin_inherited", "CAPTURE_CLOSURE"},
		{"nonzero_cleanup_signal", "receiver-close", 3, "cleanup_signal", "CAPTURE_GROUP_SIGNAL"},
		{"cleanup_signal_disagrees", "receiver-close", 3, "signal_inconsistent", "CAPTURE_GROUP_SIGNAL"},
		{"cleanup_signal_errno", "receiver-close", 3, "signal_errno", "CAPTURE_GROUP_SIGNAL"},
		{"elapsed_over_limit", "receiver-close", 3, "elapsed_limit", "CAPTURE_CLOSURE"},
		{"outside_selected_time", "receiver-close", 3, "outside_time", "CAPTURE_TIME"},
		{"duration_over_limit", "receiver-close", 3, "duration_limit", "CAPTURE_TIME"},
		{"wrong_start_pid", "receiver-close", 3, "start_pid", "CAPTURE_JOURNALS"},
		{"changed_finish_journal", "receiver-close", 3, "finish_pid", "CAPTURE_JOURNALS"},
		{"start_group_prepopulated", "receiver-close", 3, "start_group", "CAPTURE_JOURNALS"},
		{"stdout_incomplete", "receiver-close", 3, "stdout_eof", "CAPTURE_STREAM"},
		{"stderr_incomplete", "receiver-close", 3, "stderr_eof", "CAPTURE_STREAM"},
		{"stderr_overflow", "receiver-close", 3, "overflow", "CAPTURE_STREAM"},
		{"wrong_retained_stream_digest", "receiver-close", 3, "stream_digest", "CAPTURE_STREAM"},
		{"wrong_retained_stream_length", "receiver-close", 3, "stream_size", "CAPTURE_STREAM"},
		{"selected_stream_cap", "receiver-close", 3, "stream_cap", "CAPTURE_STREAM"},
		{"nonempty_start_stream", "receiver-close", 3, "start_stream", "CAPTURE_STREAM"},
	}
	for _, control := range controls {
		t.Run(control.name, func(t *testing.T) {
			f := completeNativeCleanupFixture(t, control.exit, control.fault)
			got, err := completeNativeCapturedCleanupProcess(f.archive, f.observation, f.details,
				f.start, f.finish, f.stdout, f.stderr, f.lower, f.upper, f.maximumSeconds, f.streamLimit, control.label)
			if control.rejection != "" {
				if err == nil || !strings.Contains(err.Error(), control.rejection) {
					t.Fatal("causal cleanup guard must reject the complete byte-rebound fixture", control.name, err)
				}
				return
			}
			expectedResult := "EXIT_NONZERO"
			if control.exit == 0 {
				expectedResult = "PASS"
			}
			if err != nil || got == nil || got.Process == nil || got.Process.PID != 42 ||
				got.Result != expectedResult || got.ExitCode != control.exit ||
				got.RequiresClosingDeviceInventory != (control.label == "owned-device-shutdown") {
				t.Fatal("actual cleanup outcome must remain unchanged and device proof outstanding", control.name, got, err)
			}
		})
	}
}

func TestCompleteNativeCleanupPreservesPassOnlyAPI(t *testing.T) {
	for _, test := range []struct {
		name string
		exit int64
	}{{"pass_zero", 0}, {"receiver_exit_three", 3}, {"shutdown_exit_one", 1}} {
		t.Run(test.name, func(t *testing.T) {
			f := completeNativeCleanupFixture(t, test.exit, "")
			got, err := completeNativeCapturedProcess(f.archive, f.observation, f.details,
				f.start, f.finish, f.stdout, f.stderr, f.lower, f.upper, f.maximumSeconds, f.streamLimit)
			if test.exit == 0 {
				if err != nil || got == nil || got.PID != 42 {
					t.Fatal("original PASS-only positive changed", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "CAPTURE_CLOSURE") {
				t.Fatal("original PASS-only API admitted a cleanup exception", err)
			}
		})
	}
}
