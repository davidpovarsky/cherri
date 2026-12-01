package main

import (
	"fmt"
	"path"
	"reflect"
	"time"
)

const completeNativeCaptureHelperSHA256 = "65148ffb9d2df8fd83c2887d1e56060d96ff2e7a978b9718753b74ab6ffdc24e"

type completeNativeOuterObservation struct {
	Provider    *completeNativeProviderObservation
	Process     *completeNativeProcessObservation
	ChildPlan   map[string]any
	ChildOutput map[string]any
	Argv        []string
	Started     time.Time
	Finished    time.Time
}

var completeNativeInvocationNames = []string{
	"invocation-plan.original.json", "invocation-owner.original.py",
	"child-owner.original.py", "child-plan.original.json", "capture-helper.original.py",
	"process-started.original.json", "process-finished.original.json",
	"stdout.original", "stderr.original", "result.original.json",
}

func completeNativeStringArray(value any) ([]string, bool) {
	list, okay := value.([]any)
	if !okay {
		return nil, false
	}
	out := make([]string, 0, len(list))
	for _, value := range list {
		s, okay := value.(string)
		if !okay {
			return nil, false
		}
		out = append(out, s)
	}
	return out, true
}

func completeNativeMappedOriginal(archive *completeNativeArchive, members map[string]completeNativeOriginal,
	local completeNativeOriginal) (completeNativeOriginal, error) {
	selected, okay := members[local.Path]
	if !okay || !completeNativePath(local.Path) ||
		selected.Bytes != local.Bytes || selected.SHA256 != local.SHA256 {
		return completeNativeOriginal{}, fmt.Errorf("COMPLETE_NATIVE_LOCAL_ORIGINAL_MAPPING")
	}
	if _, err := archive.original(selected); err != nil {
		return completeNativeOriginal{}, err
	}
	return selected, nil
}

// This authenticates the actual external invocation and its original child
// process. Full source/tree, build, device, import and native semantic checks
// remain mandatory; a successful owner process alone grants no requirement.
func completeNativeOuterInvocation(archive *completeNativeArchive, selection completeNativeCustodySelection) (*completeNativeOuterObservation, error) {
	provider, err := completeNativeProviderOriginals(archive, selection)
	if err != nil {
		return nil, err
	}
	plan, result := provider.Plan, provider.Result
	whole, child := int64(1240), int64(1200)
	if selection.Kind == "build" {
		whole, child = 820, 780
	}
	if !completeNativeKeys(result, "schema", "kind", "status", "sourceCommitSha", "ownerSource",
		"planOriginal", "helperSource", "profile", "runId", "runNonce", "startedUTC", "completedUTC",
		"observation", "process", "stdout", "stderr", "firstInterruption", "error", "argv", "elapsedSeconds") ||
		finalProvenanceString(result, "status") != "PASS" ||
		finalProvenanceString(result, "runId") != selection.RunID ||
		finalProvenanceString(result, "runNonce") != selection.RunNonce ||
		!completeNativeNull(result, "error", "firstInterruption") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_OUTER_RESULT")
	}
	profile := finalProvenanceObject(result, "profile")
	if !completeNativeKeys(profile, "wholeSeconds", "childSeconds", "cleanupSeconds",
		"finalReserveSeconds", "streamBytesPerChannel") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_OUTER_PROFILE")
	}
	for key, expected := range map[string]int64{"wholeSeconds": whole, "childSeconds": child,
		"cleanupSeconds": 8, "finalReserveSeconds": 20, "streamBytesPerChannel": 2 * 1024 * 1024} {
		n, okay := finalProvenanceNumber(profile, key)
		if !okay || n != expected {
			return nil, fmt.Errorf("COMPLETE_NATIVE_OUTER_PROFILE_VALUE")
		}
	}
	elapsed, elapsedOkay := completeNativeReal(result["elapsedSeconds"])
	started, err1 := finalProvenanceTime(finalProvenanceString(result, "startedUTC"))
	finished, err2 := finalProvenanceTime(finalProvenanceString(result, "completedUTC"))
	// The provider timestamp may be rounded to seconds. Compare that actual
	// precision at the outer boundary; keep the exact local process times below.
	if !elapsedOkay || elapsed <= 0 || elapsed >= float64(whole) ||
		err1 != nil || err2 != nil || !finished.After(started) ||
		started.Unix() < provider.JobStarted.Unix() || finished.Unix() > provider.JobFinished.Unix() ||
		finished.Sub(started).Seconds() > float64(whole)+1 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_OUTER_TIME")
	}
	members := selection.InvocationMembers
	if len(members) != len(completeNativeInvocationNames) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_INVOCATION_MEMBER_SET")
	}
	paths := map[string]bool{}
	for _, name := range completeNativeInvocationNames {
		pin, okay := members[name]
		if !okay || paths[pin.Path] {
			return nil, fmt.Errorf("COMPLETE_NATIVE_INVOCATION_MEMBER_IDENTITY")
		}
		paths[pin.Path] = true
		if _, err := archive.original(pin); err != nil {
			return nil, err
		}
	}
	for _, pair := range []struct {
		local    string
		selected completeNativeOriginal
	}{
		{"invocation-plan.original.json", selection.InvocationPlan},
		{"invocation-owner.original.py", selection.OuterSource},
		{"child-owner.original.py", selection.Inputs["ownerSource"]},
		{"child-plan.original.json", selection.Inputs["planOriginal"]},
		{"capture-helper.original.py", selection.Inputs["helperSource"]},
		{"result.original.json", selection.InvocationResult},
	} {
		if err := completeNativeSameOriginal(archive, members[pair.local], pair.selected); err != nil {
			return nil, err
		}
	}
	if selection.Inputs["helperSource"].SHA256 != completeNativeCaptureHelperSHA256 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_UNQUALIFIED_CAPTURE_HELPER")
	}
	python := finalProvenanceString(finalProvenanceObject(plan, "pythonExecutable"), "path")
	owner := finalProvenanceString(finalProvenanceObject(plan, "ownerSource"), "path")
	childPath := finalProvenanceString(finalProvenanceObject(plan, "planOriginal"), "path")
	expectedArgv := []string{python, "-B", owner, "--plan", childPath}
	argv, okay := completeNativeStringArray(result["argv"])
	if !okay || !reflect.DeepEqual(argv, expectedArgv) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_OUTER_ACTUAL_ARGV")
	}
	streamPins := map[string]completeNativeOriginal{}
	for _, key := range []string{"stdout", "stderr"} {
		pin, err := completeNativeOriginalObject(result[key])
		if err != nil || pin.Path != key+".original" {
			return nil, fmt.Errorf("COMPLETE_NATIVE_OUTER_STREAM_PIN")
		}
		bound, err := completeNativeMappedOriginal(archive, members, pin)
		if err != nil {
			return nil, err
		}
		streamPins[key] = bound
	}
	process, err := completeNativeCapturedProcess(archive, finalProvenanceObject(result, "observation"),
		finalProvenanceObject(result, "process"), members["process-started.original.json"],
		members["process-finished.original.json"], streamPins["stdout"], streamPins["stderr"],
		started, finished, child, 2*1024*1024)
	if err != nil {
		return nil, err
	}
	childPlan, err := archive.object(selection.Inputs["planOriginal"])
	if err != nil {
		return nil, err
	}
	if finalProvenanceString(childPlan, "repo") != finalProvenanceString(plan, "repo") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CHILD_REPOSITORY")
	}
	childRoot := finalProvenanceString(childPlan, "root")
	invocationRoot := finalProvenanceString(plan, "root")
	if !completeNativeAbsolute(childRoot) || childRoot == invocationRoot ||
		path.Dir(childRoot) == childRoot {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CHILD_ROOT")
	}
	if selection.Kind == "case" || selection.Kind == "dedicated53" {
		if finalProvenanceString(childPlan, "controllerCommitSha") != selection.SourceCommitSHA ||
			finalProvenanceString(childPlan, "runId") != selection.RunID ||
			finalProvenanceString(childPlan, "runNonce") != selection.RunNonce {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CHILD_CASE_IDENTITY")
		}
	} else if finalProvenanceString(finalProvenanceObject(childPlan, "source"), "commitSha") != selection.SourceCommitSHA {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CHILD_BUILD_IDENTITY")
	}
	output, err := decodeNativeEncodingObject(process.Stdout)
	if err != nil {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CHILD_STDOUT: %w", err)
	}
	return &completeNativeOuterObservation{provider, process, childPlan, output, argv, started, finished}, nil
}
