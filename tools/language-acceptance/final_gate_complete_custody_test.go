package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func completeNativeTestJSON(t *testing.T, value any) []byte {
	t.Helper()
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return append(body, '\n')
}

func completeNativeTestClone(t *testing.T, value map[string]any) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(completeNativeTestJSON(t, value), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// These files are deliberately synthetic parser controls. The real published
// capture helper is only read as a source fixture; no helper or child executes,
// no provider request is sent and no native acceptance is granted.
func completeNativeTestCustody(t *testing.T, kind, fault string) (*completeNativeArchive, completeNativeCustodySelection) {
	t.Helper()
	bodies := map[string][]byte{}
	add := func(name string, body []byte) completeNativeOriginal {
		bodies[name] = append([]byte(nil), body...)
		return completeNativeOriginal{name, int64(len(body)), finalProvenanceDigest(body)}
	}
	descriptor := func(pin completeNativeOriginal, name string) map[string]any {
		return map[string]any{"path": name, "bytes": pin.Bytes, "sha256": pin.SHA256}
	}
	selection := completeNativeCustodySelection{
		Kind: kind, HostID: "host_4b47bdb65d00e49d", LinkID: "link_6b05f2866b80819186b74f8c85154eac",
		JobID: "job_222222222222", RunID: "synthetic-parser-control", RunNonce: strings.Repeat("1", 32),
		SourceCommitSHA: strings.Repeat("a", 40), ToolTimeoutSeconds: 1240,
		ResultPath: "/Users/m1/test-only-invocation/result.original.json",
		Inputs:     map[string]completeNativeOriginal{}, InvocationMembers: map[string]completeNativeOriginal{},
	}
	whole, child := int64(1240), int64(1200)
	ownerName := "native_complete_cohort_owner.py"
	if kind == "build" {
		whole, child = 820, 780
		selection.ToolTimeoutSeconds, ownerName = whole, "native_complete_harness_build.py"
	}
	repo, root := "/Users/m1/test-only-source", "/Users/m1/test-only-invocation"
	python := "/opt/homebrew/opt/python@3.12/libexec/bin/python3"
	childPath := "/Users/m1/test-only-plans/child.original.json"
	childPlan := map[string]any{"repo": repo, "root": "/Users/m1/test-only-case",
		"controllerCommitSha": selection.SourceCommitSHA, "runId": selection.RunID, "runNonce": selection.RunNonce}
	if kind == "build" {
		childPlan = map[string]any{"repo": repo, "root": "/Users/m1/test-only-build",
			"source": map[string]any{"commitSha": selection.SourceCommitSHA, "treeSha": strings.Repeat("b", 40)}}
	}
	switch fault {
	case "child_source":
		childPlan["controllerCommitSha"] = strings.Repeat("c", 40)
		if kind == "build" {
			childPlan["source"].(map[string]any)["commitSha"] = strings.Repeat("c", 40)
		}
	case "child_nonce":
		childPlan["runNonce"] = strings.Repeat("2", 32)
	case "child_repo":
		childPlan["repo"] = "/Users/m1/foreign-source"
	}
	helper, err := os.ReadFile(filepath.Join("..", "shortcuts-simulator-qa", "project_prerequisite_observation.py"))
	if err != nil || finalProvenanceDigest(helper) != completeNativeCaptureHelperSHA256 {
		t.Fatal("actual source fixture for unchanged capture helper", err)
	}
	if fault == "capture_helper_changed" {
		helper = append(helper, []byte("\n# synthetic unqualified change\n")...)
	}
	selection.Inputs["helperSource"] = add("inputs/capture.py", helper)
	selection.Inputs["ownerSource"] = add("inputs/owner.py", []byte("# synthetic child source; never executed\n"))
	selection.Inputs["planOriginal"] = add("inputs/child-plan.json", completeNativeTestJSON(t, childPlan))
	selection.Inputs["pythonExecutable"] = add("inputs/python.original", []byte("synthetic binary pin; never executed\n"))
	selection.OuterSource = add("inputs/outer.py", []byte("# synthetic outer source; never executed\n"))
	selection.LauncherSource = add("provider/launcher.py", []byte("# synthetic source for parser control; never invoked\n"))
	plan := map[string]any{
		"schema": "cherri-native-complete-invocation-plan/1", "kind": kind, "root": root,
		"sourceCommitSha": selection.SourceCommitSHA, "repo": repo, "runId": selection.RunID, "runNonce": selection.RunNonce,
		"ownerSource":      descriptor(selection.Inputs["ownerSource"], repo+"/tools/shortcuts-simulator-qa/"+ownerName),
		"helperSource":     descriptor(selection.Inputs["helperSource"], repo+"/tools/shortcuts-simulator-qa/project_prerequisite_observation.py"),
		"planOriginal":     descriptor(selection.Inputs["planOriginal"], childPath),
		"pythonExecutable": descriptor(selection.Inputs["pythonExecutable"], python),
	}
	switch fault {
	case "plan_extra":
		plan["unexpected"] = true
	case "plan_source":
		plan["sourceCommitSha"] = strings.Repeat("c", 40)
	case "plan_nonce":
		plan["runNonce"] = strings.Repeat("2", 32)
	case "plan_namespace":
		plan["root"] = repo + "/invocation"
	case "plan_owner_path":
		plan["ownerSource"].(map[string]any)["path"] = repo + "/foreign-owner.py"
	case "plan_helper_path":
		plan["helperSource"].(map[string]any)["path"] = repo + "/foreign-helper.py"
	case "plan_input_pin":
		plan["ownerSource"].(map[string]any)["sha256"] = strings.Repeat("0", 64)
	case "plan_python_path":
		plan["pythonExecutable"].(map[string]any)["path"] = "/tmp/foreign-python"
	}
	selection.InvocationPlan = add("invocation/invocation-plan.original.json", completeNativeTestJSON(t, plan))
	stdout := []byte("{\"schema\":\"synthetic-child-output-no-native-credit\"}\n")
	if fault == "duplicate_child_stdout" {
		stdout = append(stdout, stdout...)
	}
	stdoutPin := add("invocation/stdout.original", stdout)
	stderrPin := add("invocation/stderr.original", []byte("synthetic fully retained stderr\n"))
	empty := map[string]any{"bytes": 0, "sha256": finalProvenanceDigest(nil), "eof": false, "overflow": false}
	start := map[string]any{
		"startedAt": "2026-12-01T00:00:02Z", "stdin": "DEVNULL", "pid": 42,
		"returnCodeObserved": nil, "cleanupGroupSignalSent": false, "cleanupParentReaped": true,
		"groupPresentAfterCleanup": nil, "groupBeforeCleanup": nil, "groupAfterCleanup": nil, "cleanupGroupSignal": nil,
		"stdout": completeNativeTestClone(t, empty), "stderr": completeNativeTestClone(t, empty),
	}
	absent := map[string]any{"state": "ABSENT", "present": false, "errno": nil}
	process := map[string]any{
		"startedAt": "2026-12-01T00:00:02Z", "finishedAt": "2026-12-01T00:00:03Z",
		"stdin": "DEVNULL", "pid": 42, "returnCodeObserved": 0,
		"cleanupGroupSignalSent": false, "cleanupParentReaped": true, "groupPresentAfterCleanup": false,
		"groupBeforeCleanup": completeNativeTestClone(t, absent), "groupAfterCleanup": completeNativeTestClone(t, absent),
		"cleanupGroupSignal": map[string]any{"state": "ABSENT", "signalSent": false, "errno": nil},
		"stdout":             map[string]any{"bytes": stdoutPin.Bytes, "sha256": stdoutPin.SHA256, "eof": true, "overflow": false},
		"stderr":             map[string]any{"bytes": stderrPin.Bytes, "sha256": stderrPin.SHA256, "eof": true, "overflow": false},
	}
	switch fault {
	case "process_missing":
		delete(process, "returnCodeObserved")
	case "process_unreaped":
		process["cleanupParentReaped"] = false
	case "process_parent_exit":
		process["returnCodeObserved"] = 1
	case "process_group_present":
		process["groupPresentAfterCleanup"] = true
	case "process_group_unknown":
		process["groupAfterCleanup"] = map[string]any{"state": "PERMISSION_DENIED", "present": nil, "errno": 1}
	case "process_signal_error":
		process["cleanupGroupSignal"] = map[string]any{"state": "SIGNAL_FAILED", "signalSent": false, "errno": 1}
	case "process_signal_inconsistent":
		process["cleanupGroupSignalSent"] = true
	case "process_not_devnull":
		process["stdin"] = "inherited"
	case "process_missing_eof":
		process["stdout"].(map[string]any)["eof"] = false
	case "process_overflow":
		process["stderr"].(map[string]any)["overflow"] = true
	case "process_stream_digest":
		process["stdout"].(map[string]any)["sha256"] = strings.Repeat("0", 64)
	case "process_stream_size":
		process["stdout"].(map[string]any)["bytes"] = stdoutPin.Bytes + 1
	case "process_outside_owner":
		process["finishedAt"] = "2026-12-01T00:00:09Z"
	case "process_wrong_pid":
		process["pid"] = 43
	case "process_fake_pgid":
		process["pgid"] = 42
	case "journal_start_changed":
		start["stdin"] = "inherited"
	case "journal_start_stream":
		start["stdout"].(map[string]any)["eof"] = true
	}
	finish := completeNativeTestClone(t, process)
	if fault == "journal_finish_changed" {
		finish["pid"] = 99
	}
	startPin := add("invocation/process-started.original.json", completeNativeTestJSON(t, start))
	finishPin := add("invocation/process-finished.original.json", completeNativeTestJSON(t, finish))
	observation := map[string]any{"result": "PASS", "exitCode": 0, "elapsedMs": 1000}
	switch fault {
	case "process_observation_fail":
		observation["result"] = "TIMEOUT"
	case "process_observation_skip":
		observation["exitCode"] = nil
	case "process_child_limit":
		observation["elapsedMs"] = child*1000 + 1
	}
	profile := map[string]any{"wholeSeconds": whole, "childSeconds": child, "cleanupSeconds": 8,
		"finalReserveSeconds": 20, "streamBytesPerChannel": 2 * 1024 * 1024}
	result := map[string]any{
		"schema": "cherri-native-complete-owned-invocation/1", "kind": kind, "status": "PASS",
		"sourceCommitSha": selection.SourceCommitSHA, "ownerSource": plan["ownerSource"],
		"planOriginal": plan["planOriginal"], "helperSource": plan["helperSource"], "profile": profile,
		"runId": selection.RunID, "runNonce": selection.RunNonce,
		"startedUTC": "2026-12-01T00:00:01Z", "completedUTC": "2026-12-01T00:00:04Z",
		"observation": observation, "process": process, "stdout": descriptor(stdoutPin, "stdout.original"),
		"stderr": descriptor(stderrPin, "stderr.original"), "firstInterruption": nil, "error": nil,
		"argv":           []string{python, "-B", repo + "/tools/shortcuts-simulator-qa/" + ownerName, "--plan", childPath},
		"elapsedSeconds": 4.0,
	}
	switch fault {
	case "outer_status":
		result["status"] = "FAIL"
	case "outer_source":
		result["sourceCommitSha"] = strings.Repeat("c", 40)
	case "outer_nonce":
		result["runNonce"] = strings.Repeat("2", 32)
	case "outer_error":
		result["error"] = "real retained failure"
	case "outer_interruption":
		result["firstInterruption"] = "SIGTERM"
	case "outer_whole_expired":
		result["elapsedSeconds"] = whole
	case "outer_time_outside_job":
		result["completedUTC"] = "2026-12-01T00:00:09Z"
	case "outer_argv":
		result["argv"] = []string{python, "-B", "/Users/m1/foreign.py", "--plan", childPath}
	case "outer_profile_extension":
		profile["childSeconds"] = child + 1
	case "outer_stream_limit_extension":
		profile["streamBytesPerChannel"] = 16 * 1024 * 1024
	case "outer_profile_extra":
		profile["unreviewedExtension"] = true
	case "outer_missing_field":
		delete(result, "error")
	case "outer_stream_local_path":
		result["stdout"].(map[string]any)["path"] = "other.stdout"
	case "outer_stream_pin":
		result["stdout"].(map[string]any)["sha256"] = strings.Repeat("0", 64)
	}
	selection.InvocationResult = add("invocation/result.original.json", completeNativeTestJSON(t, result))
	selection.InvocationMembers = map[string]completeNativeOriginal{
		"invocation-plan.original.json": selection.InvocationPlan,
		"invocation-owner.original.py":  add("invocation/invocation-owner.original.py", bodies[selection.OuterSource.Path]),
		"child-owner.original.py":       add("invocation/child-owner.original.py", bodies[selection.Inputs["ownerSource"].Path]),
		"child-plan.original.json":      add("invocation/child-plan.original.json", bodies[selection.Inputs["planOriginal"].Path]),
		"capture-helper.original.py":    add("invocation/capture-helper.original.py", bodies[selection.Inputs["helperSource"].Path]),
		"process-started.original.json": startPin, "process-finished.original.json": finishPin,
		"stdout.original": stdoutPin, "stderr.original": stderrPin, "result.original.json": selection.InvocationResult,
	}
	if fault == "outer_original_copy_changed" {
		selection.InvocationMembers["child-owner.original.py"] = add("invocation/child-owner.original.py", []byte("# changed original copy\n"))
	}
	output := map[string]any{
		"schema": "cherri-native-complete-invocation-output/1", "status": "PASS", "kind": kind,
		"result": descriptor(selection.InvocationResult, selection.ResultPath), "runId": selection.RunID, "runNonce": selection.RunNonce,
	}
	switch fault {
	case "provider_output_status":
		output["status"] = "FAIL"
	case "provider_output_nonce":
		output["runNonce"] = strings.Repeat("2", 32)
	case "provider_output_extra":
		output["unexpected"] = true
	case "provider_output_result_digest":
		output["result"].(map[string]any)["sha256"] = strings.Repeat("0", 64)
	case "provider_output_result_path":
		output["result"].(map[string]any)["path"] = "/Users/m1/foreign/result.original.json"
	}
	outputRaw := completeNativeTestJSON(t, output)
	if fault == "provider_output_second_object" {
		outputRaw = append(outputRaw, outputRaw...)
	}
	job := map[string]any{
		"id": selection.JobID, "type": "job_result", "tool": "script_run", "source": "script_run@" + selection.HostID,
		"host": selection.HostID, "status": "succeeded", "exit_code": 0, "timeout_s": selection.ToolTimeoutSeconds,
		"output_truncated": false, "error": nil, "started_at": "2026-12-01T00:00:00Z",
		"finished_at": "2026-12-01T00:00:05Z", "output": string(outputRaw),
	}
	switch fault {
	case "provider_host":
		job["host"] = "host_0000000000000000"
	case "provider_job":
		job["id"] = "job_000000000000"
	case "provider_tool":
		job["tool"] = "unselected_tool"
	case "provider_source":
		job["source"] = "foreign-host"
	case "provider_terminal_status":
		job["status"] = "failed"
	case "provider_exit":
		job["exit_code"] = 1
	case "provider_truncated":
		job["output_truncated"] = true
	case "provider_error":
		job["error"] = "retained provider error"
	case "provider_missing_error":
		delete(job, "error")
	case "provider_timeout":
		job["timeout_s"] = selection.ToolTimeoutSeconds + 1
	case "provider_reverse_time":
		job["finished_at"] = "2026-11-30T23:59:59Z"
	case "provider_elapsed_limit":
		job["finished_at"] = "2026-12-01T01:00:00Z"
	}
	terminal := map[string]any{"structuredContent": map[string]any{"ok": true, "job": job}, "isError": false}
	if fault == "provider_api_error" {
		terminal["isError"] = true
	}
	selection.TerminalOriginal = add("provider/terminal.original.json", completeNativeTestJSON(t, terminal))
	request := map[string]any{"link_id": selection.LinkID, "host_id": selection.HostID,
		"interpreter": "python3", "sudo": true, "content": string(bodies[selection.LauncherSource.Path]),
		"timeout": selection.ToolTimeoutSeconds, "cleanup": true, "background": true}
	switch fault {
	case "request_host":
		request["host_id"] = "host_0000000000000000"
	case "request_link":
		request["link_id"] = "link_" + strings.Repeat("0", 32)
	case "request_launcher":
		request["content"] = "# different actual launcher\n"
	case "request_timeout":
		request["timeout"] = selection.ToolTimeoutSeconds + 1
	case "request_extra":
		request["cwd"] = "/tmp"
	case "request_background":
		request["background"] = false
	case "request_interpreter":
		request["interpreter"] = "bash"
	}
	selection.RequestOriginal = add("provider/request.original.json", completeNativeTestJSON(t, request))
	switch fault {
	case "selection_zero_nonce":
		selection.RunNonce = strings.Repeat("0", 32)
	case "selection_host":
		selection.HostID = "host_0000000000000000"
	case "selection_link":
		selection.LinkID = "link_" + strings.Repeat("0", 32)
	case "selection_kind":
		selection.Kind = "unreviewed"
	case "selection_timeout_low":
		selection.ToolTimeoutSeconds = whole - 1
	case "selection_timeout_high":
		selection.ToolTimeoutSeconds = whole + 61
	case "selection_input_missing":
		delete(selection.Inputs, "ownerSource")
	case "invocation_member_missing":
		delete(selection.InvocationMembers, "child-owner.original.py")
	case "invocation_member_alias":
		selection.InvocationMembers["child-owner.original.py"] = selection.InvocationMembers["invocation-owner.original.py"]
	}
	names := make([]string, 0, len(bodies))
	for name := range bodies {
		names = append(names, name)
	}
	sort.Strings(names)
	members := make([]completeNativeTestMember, 0, len(names))
	for _, name := range names {
		members = append(members, completeNativeTestMember{name, bodies[name], 0o600})
	}
	filename, pin, inventory := completeNativeTestArchive(t, members)
	archive, err := completeNativeReadArchive(context.Background(), filename, pin, inventory)
	if err != nil {
		t.Fatal("synthetic byte-rebound archive fixture must pass exact physical intake", fault, err)
	}
	return archive, selection
}

func TestCompleteNativeProviderCustody(t *testing.T) {
	controls := map[string]string{
		"positive_case": "", "positive_build": "",
		"selection_zero_nonce": "PROVIDER_SELECTION", "selection_host": "PROVIDER_SELECTION",
		"selection_link": "PROVIDER_SELECTION", "selection_kind": "INVOCATION_KIND",
		"selection_timeout_low": "PROVIDER_SELECTION", "selection_timeout_high": "PROVIDER_SELECTION",
		"selection_input_missing": "INVOCATION_INPUTS",
		"request_host":            "PROVIDER_REQUEST", "request_link": "PROVIDER_REQUEST", "request_launcher": "PROVIDER_REQUEST",
		"request_timeout": "PROVIDER_REQUEST", "request_extra": "PROVIDER_REQUEST",
		"request_background": "PROVIDER_REQUEST", "request_interpreter": "PROVIDER_REQUEST",
		"provider_host": "PROVIDER_TERMINAL", "provider_job": "PROVIDER_TERMINAL", "provider_tool": "PROVIDER_TERMINAL",
		"provider_source": "PROVIDER_TERMINAL", "provider_terminal_status": "PROVIDER_TERMINAL",
		"provider_exit": "PROVIDER_TERMINAL", "provider_truncated": "PROVIDER_TERMINAL",
		"provider_error": "PROVIDER_JOB_ERROR", "provider_missing_error": "PROVIDER_JOB_ERROR",
		"provider_timeout": "PROVIDER_TERMINAL", "provider_reverse_time": "PROVIDER_TIMING",
		"provider_elapsed_limit": "PROVIDER_TIMING", "provider_api_error": "PROVIDER_ERROR",
		"provider_output_status": "PROVIDER_RESULT_DESCRIPTOR", "provider_output_nonce": "PROVIDER_RESULT_DESCRIPTOR",
		"provider_output_extra": "PROVIDER_RESULT_DESCRIPTOR", "provider_output_second_object": "PROVIDER_RESULT_DESCRIPTOR",
		"provider_output_result_digest": "PROVIDER_RESULT_JOIN", "provider_output_result_path": "PROVIDER_RESULT_JOIN",
		"plan_extra": "INVOCATION_PLAN", "plan_source": "INVOCATION_PLAN", "plan_nonce": "INVOCATION_PLAN",
		"plan_namespace": "INVOCATION_NAMESPACES", "plan_owner_path": "EXACT_OWNER_PATH",
		"plan_helper_path": "EXACT_OWNER_PATH", "plan_input_pin": "INVOCATION_INPUT_PIN",
		"plan_python_path": "INVOCATION_INPUT_PIN", "outer_source": "OUTER_RESULT_BINDING",
	}
	names := make([]string, 0, len(controls))
	for name := range controls {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			kind := "case"
			if name == "positive_build" {
				kind = "build"
			}
			archive, selection := completeNativeTestCustody(t, kind, name)
			got, err := completeNativeProviderOriginals(archive, selection)
			if controls[name] == "" {
				if err != nil || got == nil || got.Selection.Kind != kind {
					t.Fatal("synthetic provider parser control", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), controls[name]) {
				t.Fatal("causal provider guard did not reject byte-rebound original", name, err)
			}
		})
	}
}

func TestCompleteNativeOuterCustody(t *testing.T) {
	controls := map[string]string{
		"positive_case": "", "positive_build": "",
		"outer_status": "OUTER_RESULT", "outer_nonce": "OUTER_RESULT", "outer_error": "OUTER_RESULT",
		"outer_interruption": "OUTER_RESULT", "outer_missing_field": "OUTER_RESULT",
		"outer_whole_expired": "OUTER_TIME", "outer_time_outside_job": "OUTER_TIME",
		"outer_profile_extension": "OUTER_PROFILE_VALUE", "outer_profile_extra": "OUTER_PROFILE",
		"outer_stream_limit_extension": "OUTER_PROFILE_VALUE",
		"outer_argv":                   "OUTER_ACTUAL_ARGV", "outer_stream_local_path": "OUTER_STREAM_PIN",
		"outer_stream_pin": "LOCAL_ORIGINAL_MAPPING", "outer_original_copy_changed": "ORIGINAL_BYTES_DIFFER",
		"invocation_member_missing": "INVOCATION_MEMBER_SET", "invocation_member_alias": "INVOCATION_MEMBER_IDENTITY",
		"capture_helper_changed": "UNQUALIFIED_CAPTURE_HELPER",
		"process_missing":        "CAPTURE_CLOSURE", "process_unreaped": "CAPTURE_CLOSURE",
		"process_parent_exit": "CAPTURE_CLOSURE", "process_group_present": "CAPTURE_CLOSURE",
		"process_group_unknown": "CAPTURE_CLOSURE", "process_not_devnull": "CAPTURE_CLOSURE",
		"process_fake_pgid": "CAPTURE_CLOSURE", "process_observation_fail": "CAPTURE_CLOSURE",
		"process_observation_skip": "CAPTURE_CLOSURE", "process_child_limit": "CAPTURE_CLOSURE",
		"process_signal_error": "CAPTURE_GROUP_SIGNAL", "process_signal_inconsistent": "CAPTURE_GROUP_SIGNAL",
		"process_outside_owner": "CAPTURE_TIME", "process_wrong_pid": "CAPTURE_JOURNALS",
		"journal_start_changed": "CAPTURE_JOURNALS", "journal_finish_changed": "CAPTURE_JOURNALS",
		"process_missing_eof": "CAPTURE_STREAM", "process_overflow": "CAPTURE_STREAM",
		"process_stream_digest": "CAPTURE_STREAM", "process_stream_size": "CAPTURE_STREAM",
		"journal_start_stream": "CAPTURE_STREAM", "duplicate_child_stdout": "CHILD_STDOUT",
		"child_source": "CHILD_CASE_IDENTITY", "child_nonce": "CHILD_CASE_IDENTITY", "child_repo": "CHILD_REPOSITORY",
	}
	names := make([]string, 0, len(controls))
	for name := range controls {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			kind := "case"
			if name == "positive_build" {
				kind = "build"
			}
			archive, selection := completeNativeTestCustody(t, kind, name)
			got, err := completeNativeOuterInvocation(archive, selection)
			if controls[name] == "" {
				if err != nil || got == nil || got.Process.PID != 42 {
					t.Fatal("synthetic full outer parser control", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), controls[name]) {
				t.Fatal("causal owner guard did not reject byte-rebound original", name, err)
			}
		})
	}
}
