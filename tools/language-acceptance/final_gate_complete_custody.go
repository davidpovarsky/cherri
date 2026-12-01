package main

import (
	"bytes"
	"fmt"
	"path"
	"reflect"
	"regexp"
	"strings"
	"time"
)

// This selection is supplied through the independently pinned native context,
// never copied from a case export or its claimed observation. The authenticated
// provider response identifies which real invocation produced the originals.
type completeNativeCustodySelection struct {
	Kind               string                            `json:"kind"`
	HostID             string                            `json:"hostId"`
	LinkID             string                            `json:"linkId"`
	JobID              string                            `json:"jobId"`
	ToolTimeoutSeconds int64                             `json:"toolTimeoutSeconds"`
	RunID              string                            `json:"runId"`
	RunNonce           string                            `json:"runNonce"`
	SourceCommitSHA    string                            `json:"sourceCommitSha"`
	ResultPath         string                            `json:"resultPath"`
	RequestOriginal    completeNativeOriginal            `json:"requestOriginal"`
	TerminalOriginal   completeNativeOriginal            `json:"terminalOriginal"`
	LauncherSource     completeNativeOriginal            `json:"launcherSource"`
	InvocationPlan     completeNativeOriginal            `json:"invocationPlan"`
	InvocationResult   completeNativeOriginal            `json:"invocationResult"`
	Inputs             map[string]completeNativeOriginal `json:"inputs"`
	OuterSource        completeNativeOriginal            `json:"outerSource"`
	InvocationMembers  map[string]completeNativeOriginal `json:"invocationMembers"`
}

type completeNativeProviderObservation struct {
	Selection   completeNativeCustodySelection
	Plan        map[string]any
	Result      map[string]any
	JobStarted  time.Time
	JobFinished time.Time
}

func completeNativeKeys(object map[string]any, names ...string) bool {
	if len(object) != len(names) {
		return false
	}
	for _, name := range names {
		if _, present := object[name]; !present {
			return false
		}
	}
	return true
}

func completeNativeAbsolute(name string) bool {
	if !strings.HasPrefix(name, "/Users/m1/") || len(name) > 4096 {
		return false
	}
	return completeNativePath(strings.TrimPrefix(name, "/"))
}

func completeNativeOriginalObject(value any) (completeNativeOriginal, error) {
	object, okay := value.(map[string]any)
	n, number := finalProvenanceNumber(object, "bytes")
	name, hash := finalProvenanceString(object, "path"), finalProvenanceString(object, "sha256")
	if !okay || !completeNativeKeys(object, "path", "bytes", "sha256") || !number ||
		n < 0 || n > completeNativeMemberLimit || name == "" || !finalProvenanceHex(hash, 64) {
		return completeNativeOriginal{}, fmt.Errorf("COMPLETE_NATIVE_DESCRIPTOR")
	}
	return completeNativeOriginal{name, n, hash}, nil
}

func completeNativeProviderOriginals(archive *completeNativeArchive, selection completeNativeCustodySelection) (*completeNativeProviderObservation, error) {
	whole := int64(1240)
	if selection.Kind == "build" {
		whole = 820
	} else if selection.Kind != "case" && selection.Kind != "dedicated53" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_INVOCATION_KIND")
	}
	if selection.HostID != "host_4b47bdb65d00e49d" ||
		selection.LinkID != "link_6b05f2866b80819186b74f8c85154eac" ||
		!regexp.MustCompile(`^job_[0-9a-f]{12}$`).MatchString(selection.JobID) ||
		!regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`).MatchString(selection.RunID) ||
		!finalProvenanceHex(selection.RunNonce, 32) || selection.RunNonce == strings.Repeat("0", 32) ||
		!finalProvenanceHex(selection.SourceCommitSHA, 40) || !completeNativeAbsolute(selection.ResultPath) ||
		selection.ToolTimeoutSeconds < whole || selection.ToolTimeoutSeconds > whole+60 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_PROVIDER_SELECTION")
	}
	request, err := archive.object(selection.RequestOriginal)
	if err != nil {
		return nil, err
	}
	timeout, numeric := finalProvenanceNumber(request, "timeout")
	launcher, launcherErr := archive.original(selection.LauncherSource)
	if !completeNativeKeys(request, "link_id", "host_id", "interpreter", "sudo", "content", "timeout", "cleanup", "background") ||
		finalProvenanceString(request, "link_id") != selection.LinkID ||
		finalProvenanceString(request, "host_id") != selection.HostID ||
		finalProvenanceString(request, "interpreter") != "python3" ||
		!finalProvenanceBool(request, "sudo", true) || !finalProvenanceBool(request, "cleanup", true) ||
		!finalProvenanceBool(request, "background", true) || !numeric || timeout != selection.ToolTimeoutSeconds ||
		launcherErr != nil || len(launcher) == 0 || finalProvenanceString(request, "content") != string(launcher) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_PROVIDER_REQUEST")
	}
	terminal, err := archive.object(selection.TerminalOriginal)
	if err != nil {
		return nil, err
	}
	if value, present := terminal["isError"]; present && value != false {
		return nil, fmt.Errorf("COMPLETE_NATIVE_PROVIDER_ERROR")
	}
	response := finalProvenanceObject(terminal, "structuredContent")
	job := finalProvenanceObject(response, "job")
	exit, exitOkay := finalProvenanceNumber(job, "exit_code")
	jobTimeout, timeoutOkay := finalProvenanceNumber(job, "timeout_s")
	if !finalProvenanceBool(response, "ok", true) ||
		finalProvenanceString(job, "id") != selection.JobID ||
		finalProvenanceString(job, "type") != "job_result" ||
		finalProvenanceString(job, "tool") != "script_run" ||
		finalProvenanceString(job, "source") != "script_run@"+selection.HostID ||
		finalProvenanceString(job, "host") != selection.HostID ||
		finalProvenanceString(job, "status") != "succeeded" || !exitOkay || exit != 0 ||
		!timeoutOkay || jobTimeout != timeout || !finalProvenanceBool(job, "output_truncated", false) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_PROVIDER_TERMINAL")
	}
	if value, present := job["error"]; !present || value != nil {
		return nil, fmt.Errorf("COMPLETE_NATIVE_PROVIDER_JOB_ERROR")
	}
	started, e1 := finalProvenanceTime(finalProvenanceString(job, "started_at"))
	finished, e2 := finalProvenanceTime(finalProvenanceString(job, "finished_at"))
	if e1 != nil || e2 != nil || !finished.After(started) ||
		finished.Sub(started).Seconds() > float64(timeout)+1 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_PROVIDER_TIMING")
	}
	// Parse the actual provider stdout as exactly one strict object; duplicate
	// keys, unrelated output and a second JSON object cannot supply a receipt.
	output, err := decodeNativeEncodingObject([]byte(finalProvenanceString(job, "output")))
	if err != nil || !completeNativeKeys(output, "schema", "status", "kind", "result", "runId", "runNonce") ||
		finalProvenanceString(output, "schema") != "cherri-native-complete-invocation-output/1" ||
		finalProvenanceString(output, "status") != "PASS" ||
		finalProvenanceString(output, "kind") != selection.Kind ||
		finalProvenanceString(output, "runId") != selection.RunID ||
		finalProvenanceString(output, "runNonce") != selection.RunNonce {
		return nil, fmt.Errorf("COMPLETE_NATIVE_PROVIDER_RESULT_DESCRIPTOR")
	}
	resultPin, err := completeNativeOriginalObject(output["result"])
	if err != nil || resultPin.Path != selection.ResultPath ||
		resultPin.Bytes != selection.InvocationResult.Bytes || resultPin.SHA256 != selection.InvocationResult.SHA256 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_PROVIDER_RESULT_JOIN")
	}
	plan, err := archive.object(selection.InvocationPlan)
	if err != nil {
		return nil, err
	}
	if !completeNativeKeys(plan, "schema", "kind", "root", "sourceCommitSha", "repo", "ownerSource",
		"planOriginal", "pythonExecutable", "helperSource", "runId", "runNonce") ||
		finalProvenanceString(plan, "schema") != "cherri-native-complete-invocation-plan/1" ||
		finalProvenanceString(plan, "kind") != selection.Kind ||
		finalProvenanceString(plan, "sourceCommitSha") != selection.SourceCommitSHA ||
		finalProvenanceString(plan, "runId") != selection.RunID ||
		finalProvenanceString(plan, "runNonce") != selection.RunNonce {
		return nil, fmt.Errorf("COMPLETE_NATIVE_INVOCATION_PLAN")
	}
	root, repo := finalProvenanceString(plan, "root"), finalProvenanceString(plan, "repo")
	if !completeNativeAbsolute(root) || !completeNativeAbsolute(repo) ||
		root == repo || strings.HasPrefix(root, repo+"/") || strings.HasPrefix(repo, root+"/") ||
		selection.ResultPath != path.Join(root, "result.original.json") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_INVOCATION_NAMESPACES")
	}
	if len(selection.Inputs) != 4 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_INVOCATION_INPUTS")
	}
	paths := map[string]bool{}
	for _, key := range []string{"ownerSource", "planOriginal", "pythonExecutable", "helperSource"} {
		actual, e := completeNativeOriginalObject(plan[key])
		expected, present := selection.Inputs[key]
		allowedPath := completeNativeAbsolute(actual.Path)
		if key == "pythonExecutable" {
			allowedPath = strings.HasPrefix(actual.Path, "/opt/homebrew/") &&
				completeNativePath(strings.TrimPrefix(actual.Path, "/"))
		}
		if e != nil || !present || !allowedPath || paths[actual.Path] ||
			actual.Bytes != expected.Bytes || actual.SHA256 != expected.SHA256 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_INVOCATION_INPUT_PIN")
		}
		paths[actual.Path] = true
		if _, err := archive.original(expected); err != nil {
			return nil, err
		}
	}
	ownerName := "native_complete_cohort_owner.py"
	if selection.Kind == "build" {
		ownerName = "native_complete_harness_build.py"
	} else if selection.Kind == "dedicated53" {
		ownerName = "native_dedicated53_case_owner.py"
	}
	owner := finalProvenanceObject(plan, "ownerSource")
	helper := finalProvenanceObject(plan, "helperSource")
	if finalProvenanceString(owner, "path") != path.Join(repo, "tools/shortcuts-simulator-qa", ownerName) ||
		finalProvenanceString(helper, "path") != path.Join(repo, "tools/shortcuts-simulator-qa/project_prerequisite_observation.py") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_EXACT_OWNER_PATH")
	}
	result, err := archive.object(selection.InvocationResult)
	if err != nil {
		return nil, err
	}
	if finalProvenanceString(result, "schema") != "cherri-native-complete-owned-invocation/1" ||
		finalProvenanceString(result, "kind") != selection.Kind ||
		finalProvenanceString(result, "sourceCommitSha") != selection.SourceCommitSHA ||
		!reflect.DeepEqual(result["ownerSource"], plan["ownerSource"]) ||
		!reflect.DeepEqual(result["planOriginal"], plan["planOriginal"]) ||
		!reflect.DeepEqual(result["helperSource"], plan["helperSource"]) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_OUTER_RESULT_BINDING")
	}
	// An output descriptor is evidence of this exact real invocation, not proof
	// that its owner/process/native contract succeeded. The next layer must
	// independently verify those complete originals before deriving any binding.
	return &completeNativeProviderObservation{
		Selection: selection, Plan: plan, Result: result, JobStarted: started, JobFinished: finished,
	}, nil
}

func completeNativeSameOriginal(archive *completeNativeArchive, a, b completeNativeOriginal) error {
	left, err := archive.original(a)
	if err != nil {
		return err
	}
	right, err := archive.original(b)
	if err != nil {
		return err
	}
	if !bytes.Equal(left, right) {
		return fmt.Errorf("COMPLETE_NATIVE_ORIGINAL_BYTES_DIFFER")
	}
	return nil
}
