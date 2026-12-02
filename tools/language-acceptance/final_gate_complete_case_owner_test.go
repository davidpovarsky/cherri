package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// These are synthetic parser controls, never native observations. Only the three
// unchanged repository helper files are read as real source bytes. No provider,
// Python, Git, build, signer, simulator, test runner or engine is invoked here.
//
// A draft contains ORIGINAL bytes before they are sealed. A lifecycle control
// may supply one mutation callback, replacing originals here. The one seal then
// rebuilds the retained mapping, export, owner stdout, outer result and provider
// response. A callback must not mutate the already authenticated Build object.
type completeNativeCaseTestDraft struct {
	Kind, Root, Runtime, Repository, Device string
	Plan, Profile, Result, Export, Case     map[string]any
	Originals                               map[string][]byte
	OwnerOriginalPaths                      map[string]any
	Before, After                           completeNativeSourceProof
	Build                                   *completeNativeBuildObservation
	Authority                               *completeNativeSourceAuthority
}

func (d *completeNativeCaseTestDraft) Object(t *testing.T, name string) map[string]any {
	t.Helper()
	raw, present := d.Originals[name]
	if !present {
		t.Fatal("missing synthetic case original", name)
	}
	value, err := decodeNativeEncodingObject(raw)
	if err != nil {
		t.Fatal("synthetic case original must be strict JSON", name, err)
	}
	return value
}

func (d *completeNativeCaseTestDraft) SetObject(t *testing.T, name string, value map[string]any) {
	t.Helper()
	d.Originals[name] = completeNativeTestJSON(t, value)
}

// The output spelling is the case owner's actual retained-wire convention.
// Tests below assert concrete output identities independently of this writer.
func completeNativeCaseTestOutput(name string, raw []byte, nonce string) string {
	relative := strings.TrimPrefix(name, "runtime/")
	if relative != name && (strings.HasPrefix(relative, "native-engine-"+nonce+"/") ||
		strings.HasPrefix(relative, "runtime-original-"+nonce+"-original-runtime-ui/") ||
		strings.HasPrefix(relative, "shared/")) {
		return relative
	}
	return "shared/" + finalProvenanceDigest(raw) + "/" + path.Base(name)
}

func (d *completeNativeCaseTestDraft) Descriptor(t *testing.T, name string) map[string]any {
	t.Helper()
	raw, present := d.Originals[name]
	if !present {
		t.Fatal("descriptor for missing synthetic case original", name)
	}
	return map[string]any{"path": completeNativeCaseTestOutput(name, raw, d.Plan["runNonce"].(string)),
		"bytes": len(raw), "sha256": finalProvenanceDigest(raw)}
}

type completeNativeCaseTestFixture struct {
	archive      *completeNativeArchive
	authority    *completeNativeSourceAuthority
	selection    completeNativeCaseSelection
	build        *completeNativeBuildObservation
	expectedCase map[string]any
	// Retained for additional, separately owned lifecycle controls. These are
	// source fixture bodies, not mutable decoded acceptance observations.
	bodies map[string][]byte
}

func completeNativeCaseTestArchive(t *testing.T, bodies map[string][]byte) *completeNativeArchive {
	t.Helper()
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
		t.Fatal("complete original-shaped synthetic case archive", err)
	}
	return archive
}

func completeNativeCaseTestPhysicalProof(t *testing.T, draft *completeNativeCaseTestDraft,
	bodies map[string][]byte, proof completeNativeSourceProof, prefix string) completeNativeSourceProof {
	t.Helper()
	copyPin := func(pin completeNativeOriginal, name string) completeNativeOriginal {
		raw, present := bodies[pin.Path]
		if !present || int64(len(raw)) != pin.Bytes || finalProvenanceDigest(raw) != pin.SHA256 {
			t.Fatal("source fixture pin mismatch", pin.Path)
		}
		draft.Originals[name] = append([]byte(nil), raw...)
		return completeNativeOriginal{name, pin.Bytes, pin.SHA256}
	}
	out := completeNativeSourceProof{Snapshot: copyPin(proof.Snapshot, prefix+"/snapshot.original.json"),
		Report: copyPin(proof.Report, prefix+"/result.original.json"), Commands: map[string]completeNativeSourceCommandOriginals{}}
	for label, row := range proof.Commands {
		folder := prefix + "/" + label + "/"
		out.Commands[label] = completeNativeSourceCommandOriginals{
			Record:   copyPin(row.Record, folder+"process.original.json"),
			Started:  copyPin(row.Started, folder+"process-started.original.json"),
			Finished: copyPin(row.Finished, folder+"process-finished.original.json"),
			Stdout:   copyPin(row.Stdout, folder+"stdout.original"),
			Stderr:   copyPin(row.Stderr, folder+"stderr.original")}
	}
	return out
}

func completeNativeCaseTestSelectedProof(t *testing.T, proof completeNativeSourceProof,
	physical map[string]completeNativeOriginal) completeNativeSourceProof {
	t.Helper()
	selectPin := func(pin completeNativeOriginal) completeNativeOriginal {
		got, present := physical[pin.Path]
		if !present {
			t.Fatal("source original absent from retained seal", pin.Path)
		}
		return got
	}
	out := completeNativeSourceProof{Snapshot: selectPin(proof.Snapshot), Report: selectPin(proof.Report),
		Commands: map[string]completeNativeSourceCommandOriginals{}}
	for label, row := range proof.Commands {
		out.Commands[label] = completeNativeSourceCommandOriginals{
			Record: selectPin(row.Record), Started: selectPin(row.Started), Finished: selectPin(row.Finished),
			Stdout: selectPin(row.Stdout), Stderr: selectPin(row.Stderr)}
	}
	return out
}

func completeNativeCaseTestFixtureNew(t *testing.T, kind, fault string, target int,
	mutations ...func(*completeNativeCaseTestDraft)) completeNativeCaseTestFixture {
	t.Helper()
	if kind != "case" && kind != "dedicated53" {
		t.Fatal("synthetic fixture kind", kind)
	}
	if len(mutations) > 1 {
		t.Fatal("at most one pre-seal case mutation callback")
	}
	fullProject := strings.HasPrefix(fault, "full_project/")
	fault = strings.TrimPrefix(fault, "full_project/")
	previous, _, bound := completeNativeTestBoundInvocation(t, kind, "")
	bodies := map[string][]byte{}
	for name, row := range previous.Members {
		raw, err := previous.original(completeNativeOriginal{name, row.Bytes, row.SHA256})
		if err != nil {
			t.Fatal(err)
		}
		bodies[name] = append([]byte(nil), raw...)
	}
	put := func(name string, raw []byte) completeNativeOriginal {
		return completeNativeBuildTestPut(bodies, name, raw)
	}
	object := func(pin completeNativeOriginal) map[string]any { return completeNativeBuildTestObject(t, bodies, pin) }
	custody := bound.Custody
	outerPlan, outerResult := object(custody.InvocationPlan), object(custody.InvocationResult)
	// The prior build and this case have distinct provider jobs and create-only
	// invocation roots even though their source authority is the same.
	custody.JobID, custody.RunID, custody.RunNonce = "job_444444444444", "synthetic-case-control", strings.Repeat("2", 32)
	custody.ResultPath = "/Users/m1/test-only-case-invocation/result.original.json"
	bound.InvocationPlanPath = "/Users/m1/test-only-case-plans/invocation.original.json"
	outerPlan["root"], outerPlan["runId"], outerPlan["runNonce"] = "/Users/m1/test-only-case-invocation", custody.RunID, custody.RunNonce
	outerResult["runId"], outerResult["runNonce"] = custody.RunID, custody.RunNonce
	finalProvenanceObject(outerPlan, "planOriginal")["path"] = "/Users/m1/test-only-case-plans/child.original.json"
	outerResult["argv"].([]any)[4] = "/Users/m1/test-only-case-plans/child.original.json"
	repo := finalProvenanceString(outerPlan, "repo")
	root, runtime := "/Users/m1/test-only-case", "/Users/m1/test-only-case/runtime"
	content := map[string][]byte{}
	for _, name := range completeNativeCaseCritical(kind) {
		// The build fixture supplies its own real selected (inert) owner body.
		if strings.HasSuffix(name, "/native_complete_harness_build.py") {
			continue
		}
		content[name] = []byte("# synthetic complete case source pin; never imported: " + name + "\n")
	}
	ownerName := "native_complete_cohort_owner.py"
	if kind == "dedicated53" {
		ownerName = "native_dedicated53_case_owner.py"
	}
	for name, pin := range map[string]completeNativeOriginal{
		"native_complete_sentinel_launcher.py": bound.LauncherTemplate,
		"native_complete_case_job.py":          custody.OuterSource,
		ownerName:                              custody.Inputs["ownerSource"],
	} {
		content["tools/shortcuts-simulator-qa/"+name] = append([]byte(nil), bodies[pin.Path]...)
	}
	helperHashes := map[string]string{
		"project_prerequisite_observation.py": completeNativeCaptureHelperSHA256,
		"source_binding_observation.py":       "3c70e78347abeea9d84ff2c32b0f9c1b593bef0774f09d1fba9f9519d998f318",
		"function_envelope_observer.py":       "2b401b53120233742eb3a333d5a3ae7c48089d6d08eb17e2f9e6748080336c00",
	}
	for name, expected := range helperHashes {
		raw, err := os.ReadFile(filepath.Join("..", "shortcuts-simulator-qa", name))
		if err != nil || len(raw) == 0 || len(raw) > 2*1024*1024 || finalProvenanceDigest(raw) != expected {
			t.Fatal("actual unchanged source helper fixture", name, err)
		}
		content["tools/shortcuts-simulator-qa/"+name] = raw
	}
	if !bytes.Equal(content["tools/shortcuts-simulator-qa/project_prerequisite_observation.py"],
		bodies[custody.Inputs["helperSource"].Path]) {
		t.Fatal("case capture source differs from bound invocation")
	}

	// Merge all case critical bytes BEFORE the build's single full Merkle
	// authority is constructed. Both independently decoded phases share it.
	buildFault := "positive"
	if fullProject {
		for name, raw := range completeNativeInventoryTestAdditionalSource(target) {
			content[name] = raw
		}
		buildFault = "full_project/positive"
	}
	buildFixture := completeNativeBuildTestFixtureNew(t, buildFault, 0, content)
	build, err := buildFixture.observe(context.Background())
	if err != nil {
		t.Fatal("coherent prior synthetic build prerequisite", err)
	}
	authority := buildFixture.authority
	profileText := completeNativeCaseProfileJSON
	ownerSchema, exportSchema, planSchema, processSchema := "cherri-native-complete-case-owner/1",
		"cherri-native-complete-case-export/1", "cherri-native-complete-case-plan/1", "cherri-native-complete-owned-processes/1"
	if kind == "dedicated53" {
		profileText = strings.Replace(profileText, "cherri-native-complete-case-profile/1", "cherri-dedicated53-case-profile/1", 1)
		ownerSchema, exportSchema, planSchema, processSchema = "cherri-dedicated53-case-owner/1",
			"cherri-dedicated53-case-export/1", "cherri-dedicated53-case-plan/1", "cherri-dedicated53-owned-processes/1"
	}
	profile, err := decodeNativeEncodingObject([]byte(profileText))
	if err != nil {
		t.Fatal(err)
	}
	device := "12345678-1234-4321-ABCD-123456789ABC"
	expectedCase := map[string]any{"key": "synthetic-owner-case", "requirement": "SYNTHETIC",
		"caseId": "owner-parser-fixture", "variantId": "canonical"}
	if kind == "case" {
		expectedCase["dialect"], expectedCase["buildProfile"] = "v2", "debug"
	}
	plan := map[string]any{
		"schema": planSchema, "repo": repo, "root": root, "controllerCommitSha": authority.Source.SHA,
		"compilerSource": map[string]any{"commitSha": authority.Source.SHA, "treeSha": authority.Source.Tree,
			"sourceReceiptSHA256": strings.Repeat("1", 64)},
		"builtHarnessCommitSha": authority.Source.SHA, "buildRoot": build.Root, "buildResultSHA256": build.ResultPin.SHA256,
		"preparedRoot": "/Users/m1/test-only-prepared", "preparedManifest": map[string]any{
			"path": "/Users/m1/test-only-prepared/prepared.original.json", "bytes": 3, "sha256": finalProvenanceDigest([]byte("{}\n"))},
		"runId": custody.RunID, "runNonce": custody.RunNonce, "caseKey": expectedCase["key"],
		"devicePolicy": map[string]any{"mode": "create-only-case-owned",
			"runtimeId":            "com.apple.CoreSimulator.SimRuntime.iOS-27-0",
			"deviceTypeIdentifier": "com.apple.CoreSimulator.SimDeviceType.iPhone-16"},
		"estimatedIncrementalBytes": 1024 * 1024,
		"pythonExecutableSHA256":    finalProvenanceString(finalProvenanceObject(outerPlan, "pythonExecutable"), "sha256"),
		"nativeProbeConfig":         nil,
	}
	result := map[string]any{
		"schema": ownerSchema, "status": "OBSERVATION_VERIFIED", "plan": plan, "profile": profile,
		"runtimeObservationAuthenticated": true, "sourceUnchanged": true, "productsUnchanged": true,
		"preparedInputsUnchanged": true, "toolsUnchanged": true, "formalAcceptanceGranted": false,
		"compilerRebuilt": false, "harnessRebuilt": false, "semanticReplayExecuted": false,
		"privateXCResultBodyIndependentlyIntaken": false, "actualRuntimeDispatches": 1,
		"error": nil, "firstInterruption": nil, "finalizationErrors": []any{},
		"executionLocation": "EXISTING_LOCAL_MAC", "privateXCTestResult": runtime + "/NativeComplete.xcresult",
		"startedUTC": completeNativeBuildTestStamp(103), "finishedUTC": completeNativeBuildTestStamp(200), "elapsedSeconds": 97.0,
		"minimumFreeBytes": int64(4) * 1024 * 1024 * 1024, "originalLiveFloorBytes": int64(4) * 1024 * 1024 * 1024,
		"capacityAdmission": map[string]any{"freeBytes": int64(6) * 1024 * 1024 * 1024, "estimatedIncrementalBytes": 1024 * 1024,
			"originalLiveFloorBytes": int64(4) * 1024 * 1024 * 1024, "availableMemoryEstimateBytes": int64(2) * 1024 * 1024 * 1024},
		"actualDeviceUdid": device,
	}
	exported := map[string]any{"schema": exportSchema, "case": completeNativeTestClone(t, expectedCase),
		"context": map[string]any{}, "dispatch": map[string]any{}, "raw": map[string]any{},
		"ownerOriginals": map[string]any{}, "libraryRows": []any{}, "retainedFiles": map[string]any{}}
	if kind == "dedicated53" {
		exported["registry"], exported["workflowOriginals"] = map[string]any{}, map[string]any{}
	}
	draft := &completeNativeCaseTestDraft{Kind: kind, Root: root, Runtime: runtime, Repository: repo, Device: device,
		Plan: plan, Profile: profile, Result: result, Export: exported, Case: completeNativeTestClone(t, expectedCase), Originals: map[string][]byte{},
		OwnerOriginalPaths: map[string]any{}, Build: build, Authority: authority}
	sourceBodies := map[string][]byte{}
	before := completeNativeBuildTestSource(t, sourceBodies, authority, repo, completeNativeCaseCritical(kind), "case-before", 110)
	after := completeNativeBuildTestSource(t, sourceBodies, authority, repo, completeNativeCaseCritical(kind), "case-after", 180)
	draft.Before = completeNativeCaseTestPhysicalProof(t, draft, sourceBodies, before, "runtime/source-before")
	draft.After = completeNativeCaseTestPhysicalProof(t, draft, sourceBodies, after, "runtime/source-after")
	draft.Originals["owner.original.py"] = append([]byte(nil), bodies[custody.Inputs["ownerSource"].Path]...)
	draft.SetObject(t, "runtime/products-before.original.json", build.Products)
	draft.SetObject(t, "runtime/products-after.original.json", build.Products)
	tools := map[string]any{"pythonExecutable": outerPlan["pythonExecutable"], "qualifiedSourceHelpers": map[string]any{}}
	for name, sha := range helperHashes {
		row := finalProvenanceObject(authority.Files, "tools/shortcuts-simulator-qa/"+name)
		tools["qualifiedSourceHelpers"].(map[string]any)["tools/shortcuts-simulator-qa/"+name] =
			map[string]any{"bytes": row["bytes"], "sha256": sha}
	}
	draft.SetObject(t, "runtime/tools-before.original.json", tools)
	draft.SetObject(t, "runtime/tools-after.original.json", tools)
	argv, okay := completeNativeStringArray(outerResult["argv"])
	if !okay {
		t.Fatal("source-bound outer argv fixture")
	}
	process := finalProvenanceObject(outerResult, "process")
	draft.SetObject(t, "owner-command.original.json", map[string]any{
		"argv": argv[2:], "pid": process["pid"], "startedUTC": completeNativeBuildTestStamp(103.1),
		"ownerSHA256": custody.Inputs["ownerSource"].SHA256, "wholeSeconds": 1200})
	buildBinding := map[string]any{
		"schema":                "cherri-native-complete-built-harness-binding/1",
		"buildResult":           completeNativeBuildTestDescriptor(build.ResultPin, build.Root+"/result.original.json"),
		"builtHarnessCommitSha": authority.Source.SHA, "builtHarnessTree": authority.Source.Tree,
		"currentControllerCommitSha": authority.Source.SHA, "projectInputCount": build.Result["projectInputCount"], "projectInputs": build.Plan["projectInputs"],
		"receiverApp": build.Result["receiverApp"], "xctestrun": build.Result["xctestrun"],
		"productInventory": build.Result["productInventory"], "buildOriginalsDirectory": build.Root,
		"executionLocation": "EXISTING_LOCAL_MAC", "nativeInvocation": false, "formalAcceptanceGranted": false,
	}
	draft.SetObject(t, "runtime/build-binding.original.json", buildBinding)
	// The later lifecycle/producer layers must supply and validate their full
	// records. Empty shapes here intentionally receive NO lifecycle acceptance.
	draft.SetObject(t, "all-processes.original.json", map[string]any{"schema": processSchema, "captured": []any{},
		"sourceBefore": draft.Object(t, draft.Before.Report.Path), "sourceAfter": draft.Object(t, draft.After.Report.Path),
		"xctestStarted": nil, "xctestFinished": nil, "importDispatch": nil})
	for _, name := range []string{"runtime/device-lease.original.json", "runtime/device-cleanup.original.json"} {
		draft.SetObject(t, name, map[string]any{})
	}
	for key, name := range map[string]string{
		"sourceBefore": "runtime/source-before/snapshot.original.json", "sourceAfter": "runtime/source-after/snapshot.original.json",
		"productsBefore": "runtime/products-before.original.json", "productsAfter": "runtime/products-after.original.json",
		"ownerResult": "result.original.json", "ownerCommand": "owner-command.original.json",
		"ownerProcesses": "all-processes.original.json", "deviceLease": "runtime/device-lease.original.json",
		"deviceCleanup": "runtime/device-cleanup.original.json",
	} {
		draft.OwnerOriginalPaths[key] = name
	}
	for key, name := range map[string]string{"signingReceipt": "signing-receipt.original.json",
		"importReceipt": "import-new-record.original.json", "libraryClosing": "library-closing.original.json"} {
		if kind == "case" {
			physical := "runtime/" + name
			draft.SetObject(t, physical, map[string]any{})
			draft.OwnerOriginalPaths[key] = physical
		} else {
			roles := map[string]any{}
			for _, role := range []string{"target", "caller"} {
				physical := "runtime/" + role + "/" + name
				draft.SetObject(t, physical, map[string]any{})
				roles[role] = physical
			}
			draft.OwnerOriginalPaths[key] = roles
		}
	}
	if len(mutations) == 1 {
		mutations[0](draft)
	}
	expectedCase = completeNativeTestClone(t, draft.Case)
	completeNativeCaseTestFault(t, draft, fault, target)

	// No draft or previously decoded object is trusted as accepted evidence:
	// serialize, retain and independently re-read the complete archive below.
	draft.Result["plan"], draft.Result["profile"] = draft.Plan, draft.Profile
	draft.SetObject(t, "plan.original.json", draft.Plan)
	draft.SetObject(t, "profile.original.json", draft.Profile)
	draft.SetObject(t, "result.original.json", draft.Result)
	if fault == "recorded_plan_changed" {
		changed := completeNativeTestClone(t, draft.Plan)
		changed["schema"] = "changed-original"
		draft.SetObject(t, "plan.original.json", changed)
	}
	if fault == "recorded_profile_changed" {
		changed := completeNativeTestClone(t, draft.Profile)
		changed["wholeSeconds"] = 1201
		draft.SetObject(t, "profile.original.json", changed)
	}
	names := make([]string, 0, len(draft.Originals))
	for name := range draft.Originals {
		names = append(names, name)
	}
	sort.Strings(names)
	retainedRows := map[string]any{}
	members, physical := map[string]completeNativeOriginal{}, map[string]completeNativeOriginal{}
	for _, name := range names {
		raw := draft.Originals[name]
		output := completeNativeCaseTestOutput(name, raw, custody.RunNonce)
		pin, present := members[output]
		if !present {
			pin = put("case/"+output, raw)
			members[output] = pin
			retainedRows[output] = map[string]any{"input": map[string]any{
				"path": name, "bytes": len(raw), "sha256": finalProvenanceDigest(raw)}, "output": output}
		} else if !bytes.Equal(bodies[pin.Path], raw) {
			t.Fatal("synthetic retained hash collision")
		}
		physical[name] = pin
	}
	var exportedPath func(any) any
	exportedPath = func(value any) any {
		switch value := value.(type) {
		case string:
			return draft.Descriptor(t, value)
		case map[string]any:
			out := map[string]any{}
			for k, v := range value {
				out[k] = exportedPath(v)
			}
			return out
		default:
			t.Fatal("synthetic owner original path shape")
			return nil
		}
	}
	ownerOriginals := map[string]any{}
	for key, value := range draft.OwnerOriginalPaths {
		ownerOriginals[key] = exportedPath(value)
	}
	draft.Export["ownerOriginals"], draft.Export["retainedFiles"] = ownerOriginals, retainedRows
	resultPin := physical["result.original.json"]
	if fault == "owner_original_missing" {
		delete(ownerOriginals, "deviceLease")
	}
	if fault == "export_owner_result_wrong" {
		ownerOriginals["ownerResult"].(map[string]any)["sha256"] = strings.Repeat("d", 64)
	}
	if fault == "retained_member_missing" {
		for output := range members {
			delete(members, output)
			break
		}
	}
	exportPin := put("case/case-export.original.json", completeNativeTestJSON(t, draft.Export))
	childOutput := map[string]any{"status": "OBSERVATION_VERIFIED", "caseKey": draft.Plan["caseKey"],
		"actualRuntimeDispatches": 1, "runtimeObservationAuthenticated": true,
		"semanticReplayExecuted": false, "formalAcceptanceGranted": false,
		"ownerResult": completeNativeBuildTestDescriptor(resultPin, root+"/result.original.json"),
		"caseExport":  completeNativeBuildTestDescriptor(exportPin, root+"/case-export.original.json")}
	if kind == "dedicated53" {
		childOutput["schema"] = "cherri-dedicated53-case-output/1"
	}
	switch fault {
	case "stdout_result_digest":
		childOutput["ownerResult"].(map[string]any)["sha256"] = strings.Repeat("d", 64)
	case "stdout_export_digest":
		childOutput["caseExport"].(map[string]any)["sha256"] = strings.Repeat("d", 64)
	case "stdout_path":
		childOutput["ownerResult"].(map[string]any)["path"] = "/Users/m1/foreign/result.original.json"
	case "stdout_dispatch_count":
		childOutput["actualRuntimeDispatches"] = 2
	case "stdout_semantics":
		childOutput["semanticReplayExecuted"] = true
	case "stdout_formal":
		childOutput["formalAcceptanceGranted"] = true
	case "stdout_extra":
		childOutput["unselected"] = true
	case "stdout_case":
		childOutput["caseKey"] = "another-case"
	}
	planRaw := completeNativeTestJSON(t, draft.Plan)
	oldChildPath := finalProvenanceString(finalProvenanceObject(outerPlan, "planOriginal"), "path")
	custody.Inputs["planOriginal"] = put(custody.Inputs["planOriginal"].Path, planRaw)
	outerPlan["planOriginal"] = completeNativeBuildTestDescriptor(custody.Inputs["planOriginal"], oldChildPath)
	custody.InvocationMembers["child-plan.original.json"] = put(custody.InvocationMembers["child-plan.original.json"].Path, planRaw)
	custody.InvocationPlan = put(custody.InvocationPlan.Path, completeNativeTestJSON(t, outerPlan))
	custody.InvocationMembers["invocation-plan.original.json"] = custody.InvocationPlan
	outerResult["planOriginal"] = outerPlan["planOriginal"]
	stdoutPin := put(custody.InvocationMembers["stdout.original"].Path, completeNativeTestJSON(t, childOutput))
	custody.InvocationMembers["stdout.original"] = stdoutPin
	outerResult["stdout"] = completeNativeBuildTestDescriptor(stdoutPin, "stdout.original")
	outerResult["startedUTC"], outerResult["completedUTC"], outerResult["elapsedSeconds"] =
		completeNativeBuildTestStamp(101), completeNativeBuildTestStamp(202), 101.0
	outerResult["observation"].(map[string]any)["elapsedMs"] = 99000
	process["startedAt"], process["finishedAt"] = completeNativeBuildTestStamp(102), completeNativeBuildTestStamp(201)
	process["stdout"] = map[string]any{"bytes": stdoutPin.Bytes, "sha256": stdoutPin.SHA256, "eof": true, "overflow": false}
	start := object(custody.InvocationMembers["process-started.original.json"])
	start["startedAt"] = process["startedAt"]
	custody.InvocationMembers["process-started.original.json"] = put(custody.InvocationMembers["process-started.original.json"].Path, completeNativeTestJSON(t, start))
	custody.InvocationMembers["process-finished.original.json"] = put(custody.InvocationMembers["process-finished.original.json"].Path, completeNativeTestJSON(t, process))
	custody.InvocationResult = put(custody.InvocationResult.Path, completeNativeTestJSON(t, outerResult))
	custody.InvocationMembers["result.original.json"] = custody.InvocationResult
	terminal := object(custody.TerminalOriginal)
	job := finalProvenanceObject(finalProvenanceObject(terminal, "structuredContent"), "job")
	envelope, err := decodeNativeEncodingObject([]byte(finalProvenanceString(job, "output")))
	if err != nil {
		t.Fatal(err)
	}
	envelope["result"] = completeNativeBuildTestDescriptor(custody.InvocationResult, custody.ResultPath)
	envelope["runId"], envelope["runNonce"], job["id"] = custody.RunID, custody.RunNonce, custody.JobID
	job["output"], job["started_at"], job["finished_at"] = string(completeNativeTestJSON(t, envelope)),
		completeNativeBuildTestStamp(100), completeNativeBuildTestStamp(203)
	if fault == "provider_result_digest" {
		envelope["result"].(map[string]any)["sha256"] = strings.Repeat("d", 64)
		job["output"] = string(completeNativeTestJSON(t, envelope))
	}
	if fault == "provider_job_changed" {
		job["id"] = "job_333333333333"
	}
	custody.TerminalOriginal = put(custody.TerminalOriginal.Path, completeNativeTestJSON(t, terminal))
	launchBinding := map[string]any{"schema": "cherri-native-complete-sentinel-launch-selection/1",
		"kind": kind, "hostId": custody.HostID, "linkId": custody.LinkID, "providerTimeoutSeconds": custody.ToolTimeoutSeconds,
		"sourceCommitSha": custody.SourceCommitSHA, "runId": custody.RunID, "runNonce": custody.RunNonce,
		"invocationPlanFile": completeNativeBuildTestDescriptor(custody.InvocationPlan, bound.InvocationPlanPath),
		"outerSource":        completeNativeBuildTestDescriptor(custody.OuterSource, repo+"/tools/shortcuts-simulator-qa/native_complete_case_job.py"),
		"pythonExecutable": completeNativeBuildTestDescriptor(custody.Inputs["pythonExecutable"],
			finalProvenanceString(finalProvenanceObject(outerPlan, "pythonExecutable"), "path"))}
	canonical, err := json.Marshal(launchBinding)
	if err != nil {
		t.Fatal(err)
	}
	literal, err := json.Marshal(string(canonical))
	if err != nil {
		t.Fatal(err)
	}
	launched := bytes.Replace(bodies[bound.LauncherTemplate.Path], []byte("\nSELECTION_JSON = None\n"),
		[]byte("\nSELECTION_JSON = "+string(literal)+"\n"), 1)
	custody.LauncherSource = put(custody.LauncherSource.Path, launched)
	request := object(custody.RequestOriginal)
	request["content"] = string(launched)
	custody.RequestOriginal = put(custody.RequestOriginal.Path, completeNativeTestJSON(t, request))
	bound.Custody = custody
	selected := completeNativeCaseSelection{Invocation: bound, Result: resultPin, Export: exportPin, Members: members,
		SourceBefore: completeNativeCaseTestSelectedProof(t, draft.Before, physical),
		SourceAfter:  completeNativeCaseTestSelectedProof(t, draft.After, physical), GitExecutable: "/usr/bin/git"}
	if fault == "source_before_missing_command" || fault == "source_after_missing_command" {
		proof := &selected.SourceBefore
		if fault == "source_after_missing_command" {
			proof = &selected.SourceAfter
		}
		labels := []string{"identity", "clean", "replacements", "index-flags", "tree", "identity-after", "clean-after", "replacements-after", "index-flags-after"}
		if target < 0 || target >= len(labels) {
			t.Fatal("source-command target")
		}
		delete(proof.Commands, labels[target])
	}
	if fault == "wrong_git_executable" {
		selected.GitExecutable = "/Users/m1/foreign/git"
	}
	if fault == "selection_kind" {
		selected.Invocation.Custody.Kind = "build"
	}
	archive := completeNativeCaseTestArchive(t, bodies)
	return completeNativeCaseTestFixture{archive, authority, selected, build, expectedCase, bodies}
}

func (f completeNativeCaseTestFixture) observe(ctx context.Context) (*completeNativeCaseObservation, error) {
	return completeNativeAuthenticateCaseOwner(ctx, f.archive, f.authority, f.build, f.selection, f.expectedCase)
}

func completeNativeCaseTestFault(t *testing.T, d *completeNativeCaseTestDraft, fault string, target int) {
	t.Helper()
	change := func(name string, fn func(map[string]any)) {
		obj := d.Object(t, name)
		fn(obj)
		d.SetObject(t, name, obj)
	}
	switch fault {
	case "plan_extra":
		d.Plan["unselected"] = true
	case "plan_schema":
		d.Plan["schema"] = "unselected/1"
	case "plan_source_commit":
		d.Plan["compilerSource"].(map[string]any)["commitSha"] = strings.Repeat("d", 40)
	case "plan_source_tree":
		d.Plan["compilerSource"].(map[string]any)["treeSha"] = strings.Repeat("d", 40)
	case "plan_source_receipt_syntax":
		d.Plan["compilerSource"].(map[string]any)["sourceReceiptSHA256"] = "not-a-pin"
	case "deferred_well_formed_receipt":
		// This layer deliberately checks syntax only. The later actual producer
		// binding must reject a different well-formed receipt; it is not a
		// fabricated current-source plan rejection.
		d.Plan["compilerSource"].(map[string]any)["sourceReceiptSHA256"] = strings.Repeat("2", 64)
	case "plan_controller":
		d.Plan["controllerCommitSha"] = strings.Repeat("d", 40)
	case "plan_build_commit":
		d.Plan["builtHarnessCommitSha"] = strings.Repeat("d", 40)
	case "plan_build_result":
		d.Plan["buildResultSHA256"] = strings.Repeat("d", 64)
	case "plan_build_root":
		d.Plan["buildRoot"] = "/Users/m1/foreign-build"
	case "plan_python":
		d.Plan["pythonExecutableSHA256"] = strings.Repeat("d", 64)
	case "plan_namespace":
		d.Plan["preparedRoot"] = d.Repository + "/prepared"
	case "plan_non_mac_root":
		d.Plan["preparedRoot"] = "/tmp/foreign"
	case "plan_case":
		d.Plan["caseKey"] = "foreign-case"
	case "plan_increment_zero":
		d.Plan["estimatedIncrementalBytes"] = 0
	case "plan_increment_overflow":
		d.Plan["estimatedIncrementalBytes"] = int64(1024)*1024*1024 + 1
	case "plan_policy_unknown":
		d.Plan["devicePolicy"] = map[string]any{"mode": "foreign"}
	case "plan_policy_runtime":
		d.Plan["devicePolicy"].(map[string]any)["runtimeId"] = "com.apple.CoreSimulator.SimRuntime.iOS-26-4"
	case "plan_policy_device":
		d.Plan["devicePolicy"].(map[string]any)["deviceTypeIdentifier"] = "com.apple.CoreSimulator.SimDeviceType.iPhone-15"
	case "plan_policy_existing":
		d.Plan["devicePolicy"] = map[string]any{"mode": "existing-owned", "record": map[string]any{"sourceCommit": d.Authority.Source.SHA, "runId": d.Plan["runId"]}}
	case "plan_policy_existing_source":
		d.Plan["devicePolicy"] = map[string]any{"mode": "existing-owned", "record": map[string]any{"sourceCommit": strings.Repeat("d", 40), "runId": d.Plan["runId"]}}
	case "plan_policy_existing_run":
		d.Plan["devicePolicy"] = map[string]any{"mode": "existing-owned", "record": map[string]any{"sourceCommit": d.Authority.Source.SHA, "runId": "foreign"}}
	case "result_schema":
		d.Result["schema"] = "foreign/1"
	case "result_status":
		d.Result["status"] = "FAIL"
	case "export_schema":
		d.Export["schema"] = "foreign/1"
	case "export_case":
		d.Export["case"].(map[string]any)["variantId"] = "foreign"
	case "export_extra":
		d.Export["assumedNativeAcceptance"] = true
	case "profile_whole":
		d.Profile["wholeSeconds"] = 1201
	case "profile_cleanup":
		d.Profile["cleanupSeconds"] = 1
	case "profile_reserve":
		d.Profile["finalReserveSeconds"] = 429
	case "profile_extra":
		d.Profile["waiver"] = true
	case "closure_source":
		d.Result["sourceUnchanged"] = false
	case "closure_products":
		d.Result["productsUnchanged"] = false
	case "closure_prepared":
		d.Result["preparedInputsUnchanged"] = false
	case "closure_tools":
		d.Result["toolsUnchanged"] = false
	case "closure_runtime":
		d.Result["runtimeObservationAuthenticated"] = false
	case "claimed_semantics":
		d.Result["semanticReplayExecuted"] = true
	case "claimed_formal":
		d.Result["formalAcceptanceGranted"] = true
	case "claimed_compiler":
		d.Result["compilerRebuilt"] = true
	case "claimed_harness":
		d.Result["harnessRebuilt"] = true
	case "claimed_xcresult":
		d.Result["privateXCResultBodyIndependentlyIntaken"] = true
	case "result_error":
		d.Result["error"] = "retained failure"
	case "result_interruption":
		d.Result["firstInterruption"] = "SIGTERM"
	case "result_finalization":
		d.Result["finalizationErrors"] = []any{"retained finalization error"}
	case "result_missing_error":
		delete(d.Result, "error")
	case "result_dispatches":
		d.Result["actualRuntimeDispatches"] = 2
	case "result_location":
		d.Result["executionLocation"] = "OTHER_HOST"
	case "result_xcresult":
		d.Result["privateXCTestResult"] = "/Users/m1/foreign.xcresult"
	case "result_whole":
		d.Result["elapsedSeconds"] = 1200
	case "result_before_child":
		d.Result["startedUTC"] = completeNativeBuildTestStamp(101)
	case "result_after_child":
		d.Result["finishedUTC"] = completeNativeBuildTestStamp(202)
	case "result_reverse_time":
		d.Result["finishedUTC"] = completeNativeBuildTestStamp(102)
	case "capacity_live":
		d.Result["minimumFreeBytes"] = int64(4)*1024*1024*1024 - 1
	case "capacity_floor":
		d.Result["originalLiveFloorBytes"] = int64(3) * 1024 * 1024 * 1024
	case "capacity_ram":
		d.Result["capacityAdmission"].(map[string]any)["availableMemoryEstimateBytes"] = int64(2)*1024*1024*1024 - 1
	case "capacity_admission":
		d.Result["capacityAdmission"].(map[string]any)["freeBytes"] = int64(4) * 1024 * 1024 * 1024
	case "capacity_increment":
		d.Result["capacityAdmission"].(map[string]any)["estimatedIncrementalBytes"] = 1
	case "capacity_recorded_floor":
		d.Result["capacityAdmission"].(map[string]any)["originalLiveFloorBytes"] = 1
	case "device_lowercase":
		d.Result["actualDeviceUdid"] = strings.ToLower(d.Device)
	case "device_malformed":
		d.Result["actualDeviceUdid"] = "foreign"
	case "owner_copy_changed":
		d.Originals["owner.original.py"] = []byte("# different selected owner\n")
	case "command_pid":
		change("owner-command.original.json", func(v map[string]any) { v["pid"] = 999 })
	case "command_argv":
		change("owner-command.original.json", func(v map[string]any) { v["argv"] = []string{"foreign.py", "--plan", "foreign.json"} })
	case "command_owner":
		change("owner-command.original.json", func(v map[string]any) { v["ownerSHA256"] = strings.Repeat("d", 64) })
	case "command_whole":
		change("owner-command.original.json", func(v map[string]any) { v["wholeSeconds"] = 1201 })
	case "command_time":
		change("owner-command.original.json", func(v map[string]any) { v["startedUTC"] = completeNativeBuildTestStamp(102) })
	case "tools_after_changed":
		change("runtime/tools-after.original.json", func(v map[string]any) { v["unselected"] = true })
	case "tools_python", "tools_helper_pin", "tools_helper_missing":
		v := d.Object(t, "runtime/tools-before.original.json")
		if fault == "tools_python" {
			v["pythonExecutable"].(map[string]any)["sha256"] = strings.Repeat("d", 64)
		}
		helpers := v["qualifiedSourceHelpers"].(map[string]any)
		name := "tools/shortcuts-simulator-qa/function_envelope_observer.py"
		if fault == "tools_helper_pin" {
			helpers[name].(map[string]any)["sha256"] = strings.Repeat("d", 64)
		}
		if fault == "tools_helper_missing" {
			delete(helpers, name)
		}
		d.SetObject(t, "runtime/tools-before.original.json", v)
		d.SetObject(t, "runtime/tools-after.original.json", v)
	case "build_binding_source":
		change("runtime/build-binding.original.json", func(v map[string]any) { v["builtHarnessTree"] = strings.Repeat("d", 40) })
	case "build_binding_project":
		change("runtime/build-binding.original.json", func(v map[string]any) { v["projectInputs"] = map[string]any{} })
	case "build_binding_count":
		change("runtime/build-binding.original.json", func(v map[string]any) { v["projectInputCount"] = 28 })
	case "build_binding_result":
		change("runtime/build-binding.original.json", func(v map[string]any) { v["buildResult"].(map[string]any)["sha256"] = strings.Repeat("d", 64) })
	case "build_binding_receiver":
		change("runtime/build-binding.original.json", func(v map[string]any) { v["receiverApp"] = "/Users/m1/foreign.app" })
	case "build_binding_native":
		change("runtime/build-binding.original.json", func(v map[string]any) { v["nativeInvocation"] = true })
	case "products_after_changed":
		change("runtime/products-after.original.json", func(v map[string]any) { v["bytes"] = 1 })
	case "products_both_changed":
		v := d.Object(t, "runtime/products-before.original.json")
		v["bytes"] = 1
		d.SetObject(t, "runtime/products-before.original.json", v)
		d.SetObject(t, "runtime/products-after.original.json", v)
	case "processes_schema":
		change("all-processes.original.json", func(v map[string]any) { v["schema"] = "foreign/1" })
	case "processes_source":
		change("all-processes.original.json", func(v map[string]any) { v["sourceBefore"] = map[string]any{} })
	case "source_before_changed", "source_after_changed", "both_source_changed":
		phases := []struct {
			proof completeNativeSourceProof
			field string
		}{{d.Before, "sourceBefore"}, {d.After, "sourceAfter"}}
		for _, phase := range phases {
			if fault == "source_before_changed" && phase.field != "sourceBefore" || fault == "source_after_changed" && phase.field != "sourceAfter" {
				continue
			}
			proof, field := phase.proof, phase.field
			snapshot := d.Object(t, proof.Snapshot.Path)
			files := snapshot["files"].(map[string]any)
			paths := make([]string, 0, len(files))
			for name := range files {
				paths = append(paths, name)
			}
			sort.Strings(paths)
			files[paths[0]].(map[string]any)["sha256"] = strings.Repeat("d", 64)
			d.SetObject(t, proof.Snapshot.Path, snapshot)
			report := d.Object(t, proof.Report.Path)
			report["snapshotSHA256"] = finalProvenanceDigest(d.Originals[proof.Snapshot.Path])
			d.SetObject(t, proof.Report.Path, report)
			processes := d.Object(t, "all-processes.original.json")
			processes[field] = report
			d.SetObject(t, "all-processes.original.json", processes)
		}
	}
}

func completeNativeCaseTestExpect(t *testing.T, kind, fault string, target int, code string) {
	t.Helper()
	f := completeNativeCaseTestFixtureNew(t, kind, fault, target)
	ctx := context.Background()
	if fault == "cancelled" {
		var cancel context.CancelFunc
		ctx, cancel = context.WithCancel(ctx)
		cancel()
	}
	got, err := f.observe(ctx)
	if code == "" {
		if err != nil || got == nil || got.Kind != kind || len(got.Before.Processes) != 9 || len(got.After.Processes) != 9 ||
			got.Root != "/Users/m1/test-only-case" || got.Device != "12345678-1234-4321-ABCD-123456789ABC" {
			t.Fatalf("coherent synthetic owner/source/build rejected: %s/%s: %v", kind, fault, err)
		}
		if got.Before.Snapshot["commit"] != f.authority.Source.SHA || got.After.Snapshot["tree"] != f.authority.Source.Tree ||
			got.Plan["buildResultSHA256"] != f.build.ResultPin.SHA256 {
			t.Fatal("returned source/build identity lost")
		}
		if got.Result["formalAcceptanceGranted"] != false || got.Result["semanticReplayExecuted"] != false {
			t.Fatal("owner provenance inflated to semantics")
		}
	} else if err == nil || !strings.Contains(err.Error(), code) {
		t.Fatalf("fault %s/%s[%d]: wanted %s, got %v", kind, fault, target, code, err)
	}
}

func TestCompleteNativeCaseOwnerProviderAndOriginals(t *testing.T) {
	controls := []struct{ name, code string }{
		{"positive", ""}, {"provider_job_changed", "PROVIDER_TERMINAL"}, {"provider_result_digest", "PROVIDER_RESULT_JOIN"},
		{"stdout_result_digest", "CASE_STDOUT_ORIGINAL_JOIN"}, {"stdout_export_digest", "CASE_STDOUT_ORIGINAL_JOIN"},
		{"stdout_path", "CASE_STDOUT_ORIGINAL_JOIN"}, {"stdout_dispatch_count", "CASE_ACTUAL_OWNER_STDOUT"},
		{"stdout_semantics", "CASE_ACTUAL_OWNER_STDOUT"}, {"stdout_formal", "CASE_ACTUAL_OWNER_STDOUT"},
		{"stdout_extra", "CASE_ACTUAL_OWNER_STDOUT"}, {"stdout_case", "CASE_ACTUAL_OWNER_STDOUT"},
		{"result_schema", "CASE_SOURCE_OWNED_RESULT_AND_EXPORT"}, {"result_status", "CASE_SOURCE_OWNED_RESULT_AND_EXPORT"},
		{"export_schema", "CASE_SOURCE_OWNED_RESULT_AND_EXPORT"}, {"export_case", "CASE_SOURCE_OWNED_RESULT_AND_EXPORT"},
		{"export_extra", "CASE_SOURCE_OWNED_RESULT_AND_EXPORT"}, {"owner_original_missing", "CASE_TWELVE_OWNER_ORIGINALS"},
		{"export_owner_result_wrong", "CASE_EXPORTED_ORIGINAL"}, {"retained_member_missing", "CASE_RETAINED_SET"},
		{"recorded_plan_changed", "CASE_RECORDED_PLAN_PROFILE"}, {"recorded_profile_changed", "CASE_RECORDED_PLAN_PROFILE"},
		{"owner_copy_changed", "ORIGINAL_BYTES_DIFFER"}, {"selection_kind", "CASE_INVOCATION_KIND"},
		{"cancelled", "context canceled"},
	}
	for _, kind := range []string{"case", "dedicated53"} {
		for _, c := range controls {
			t.Run(kind+"/"+c.name, func(t *testing.T) { completeNativeCaseTestExpect(t, kind, c.name, 0, c.code) })
		}
	}
}

func TestCompleteNativeCaseOwnerSourceAndPlan(t *testing.T) {
	controls := []struct{ name, code string }{
		{"deferred_well_formed_receipt", ""}, {"plan_policy_existing", ""},
		{"plan_extra", "CASE_PLAN_FIELDS"}, {"plan_schema", "CASE_ONE_FINAL_SOURCE_AND_BUILD"},
		{"plan_source_commit", "CASE_ONE_FINAL_SOURCE_AND_BUILD"}, {"plan_source_tree", "CASE_ONE_FINAL_SOURCE_AND_BUILD"},
		{"plan_source_receipt_syntax", "CASE_ONE_FINAL_SOURCE_AND_BUILD"}, {"plan_controller", "CHILD_CASE_IDENTITY"},
		{"plan_build_commit", "CASE_ONE_FINAL_SOURCE_AND_BUILD"}, {"plan_build_result", "CASE_ONE_FINAL_SOURCE_AND_BUILD"},
		{"plan_build_root", "CASE_ONE_FINAL_SOURCE_AND_BUILD"}, {"plan_python", "CASE_ONE_FINAL_SOURCE_AND_BUILD"},
		{"plan_namespace", "CASE_SEPARATE_NAMESPACES"}, {"plan_non_mac_root", "CASE_OWNED_ROOT"},
		{"plan_case", "CASE_SOURCE_OWNED_RESULT_AND_EXPORT"}, {"plan_increment_zero", "CASE_PLAN_RUN_AND_ORDER"},
		{"plan_increment_overflow", "CASE_PLAN_RUN_AND_ORDER"}, {"plan_policy_unknown", "CASE_DEVICE_POLICY"},
		{"plan_policy_runtime", "CASE_NEW_DEVICE_POLICY"}, {"plan_policy_device", "CASE_NEW_DEVICE_POLICY"},
		{"plan_policy_existing_source", "CASE_DEVICE_SOURCE_RUN"}, {"plan_policy_existing_run", "CASE_DEVICE_SOURCE_RUN"},
		{"source_before_changed", "ORIGINAL_BYTES_DIFFER"}, {"source_after_changed", "ORIGINAL_BYTES_DIFFER"},
		{"both_source_changed", "FULL_PHYSICAL_SOURCE"}, {"wrong_git_executable", "SOURCE"},
	}
	for _, kind := range []string{"case", "dedicated53"} {
		for _, c := range controls {
			t.Run(kind+"/"+c.name, func(t *testing.T) { completeNativeCaseTestExpect(t, kind, c.name, 0, c.code) })
		}
	}
	for _, phase := range []string{"source_before_missing_command", "source_after_missing_command"} {
		for _, target := range []int{0, 4, 8} {
			t.Run(fmt.Sprintf("case/%s/%d", phase, target), func(t *testing.T) {
				completeNativeCaseTestExpect(t, "case", phase, target, "SOURCE")
			})
		}
	}
}

func TestCompleteNativeCaseOwnerClosureAndCapacity(t *testing.T) {
	controls := []struct{ name, code string }{
		{"profile_whole", "CASE_SOURCE_OWNED_RESULT_AND_EXPORT"}, {"profile_cleanup", "CASE_SOURCE_OWNED_RESULT_AND_EXPORT"},
		{"profile_reserve", "CASE_SOURCE_OWNED_RESULT_AND_EXPORT"}, {"profile_extra", "CASE_SOURCE_OWNED_RESULT_AND_EXPORT"},
		{"closure_source", "CASE_REQUIRED_CLOSURE"}, {"closure_products", "CASE_REQUIRED_CLOSURE"},
		{"closure_prepared", "CASE_REQUIRED_CLOSURE"}, {"closure_tools", "CASE_REQUIRED_CLOSURE"}, {"closure_runtime", "CASE_REQUIRED_CLOSURE"},
		{"claimed_semantics", "CASE_TRUTHFUL_SCOPE"}, {"claimed_formal", "CASE_TRUTHFUL_SCOPE"},
		{"claimed_compiler", "CASE_TRUTHFUL_SCOPE"}, {"claimed_harness", "CASE_TRUTHFUL_SCOPE"}, {"claimed_xcresult", "CASE_TRUTHFUL_SCOPE"},
		{"result_error", "CASE_RESULT_CLOSURE"}, {"result_interruption", "CASE_RESULT_CLOSURE"},
		{"result_finalization", "CASE_RESULT_CLOSURE"}, {"result_missing_error", "CASE_RESULT_CLOSURE"},
		{"result_dispatches", "CASE_RESULT_CLOSURE"}, {"result_location", "CASE_RESULT_CLOSURE"}, {"result_xcresult", "CASE_RESULT_CLOSURE"},
		{"result_whole", "CASE_OWNER_INTERVAL"}, {"result_before_child", "CASE_OWNER_INTERVAL"},
		{"result_after_child", "CASE_OWNER_INTERVAL"}, {"result_reverse_time", "CASE_OWNER_INTERVAL"},
		{"capacity_live", "CASE_ORIGINAL_RESOURCE_FLOORS"}, {"capacity_floor", "CASE_ORIGINAL_RESOURCE_FLOORS"},
		{"capacity_ram", "CASE_ORIGINAL_RESOURCE_FLOORS"}, {"capacity_admission", "CASE_ORIGINAL_RESOURCE_FLOORS"},
		{"capacity_increment", "CASE_ORIGINAL_RESOURCE_FLOORS"}, {"capacity_recorded_floor", "CASE_ORIGINAL_RESOURCE_FLOORS"},
		{"device_lowercase", "CASE_ACTUAL_DEVICE"}, {"device_malformed", "CASE_ACTUAL_DEVICE"},
	}
	for _, kind := range []string{"case", "dedicated53"} {
		for _, c := range controls {
			t.Run(kind+"/"+c.name, func(t *testing.T) { completeNativeCaseTestExpect(t, kind, c.name, 0, c.code) })
		}
	}
}

func TestCompleteNativeCaseOwnerToolsBuildAndProcess(t *testing.T) {
	controls := []struct{ name, code string }{
		{"command_pid", "CASE_ACTUAL_OWNER_COMMAND"}, {"command_argv", "CASE_ACTUAL_OWNER_COMMAND"},
		{"command_owner", "CASE_ACTUAL_OWNER_COMMAND"}, {"command_whole", "CASE_ACTUAL_OWNER_COMMAND"}, {"command_time", "CASE_ACTUAL_OWNER_COMMAND"},
		{"tools_after_changed", "CASE_PHYSICAL_DIGEST"}, {"tools_python", "CASE_PYTHON_TOOLS"},
		{"tools_helper_pin", "CASE_QUALIFIED_HELPER_SOURCE"}, {"tools_helper_missing", "CASE_ALL_QUALIFIED_HELPERS"},
		{"build_binding_source", "CASE_RETAINED_BUILD_BINDING"}, {"build_binding_project", "CASE_RETAINED_BUILD_BINDING"},
		{"build_binding_count", "CASE_BUILD_RESULT_ORIGINAL"}, {"build_binding_result", "CASE_BUILD_RESULT_ORIGINAL"},
		{"build_binding_receiver", "CASE_RETAINED_BUILD_BINDING"}, {"build_binding_native", "CASE_RETAINED_BUILD_BINDING"},
		{"products_after_changed", "ORIGINAL_BYTES_DIFFER"}, {"products_both_changed", "CASE_ACTUAL_BUILT_PRODUCTS"},
		{"processes_schema", "CASE_OWNER_PROCESS_SOURCE_JOIN"}, {"processes_source", "CASE_OWNER_PROCESS_SOURCE_JOIN"},
	}
	for _, kind := range []string{"case", "dedicated53"} {
		for _, c := range controls {
			t.Run(kind+"/"+c.name, func(t *testing.T) { completeNativeCaseTestExpect(t, kind, c.name, 0, c.code) })
		}
	}
}

func TestCompleteNativeCasePresealLifecycleHook(t *testing.T) {
	for _, kind := range []string{"case", "dedicated53"} {
		t.Run(kind, func(t *testing.T) {
			calls := 0
			f := completeNativeCaseTestFixtureNew(t, kind, "positive", 0, func(d *completeNativeCaseTestDraft) {
				calls++
				if d.Build == nil || d.Before.Snapshot.Path != "runtime/source-before/snapshot.original.json" ||
					d.After.Report.Path != "runtime/source-after/result.original.json" {
					t.Fatal("fixture lacks original lifecycle inputs")
				}
				d.Case["key"] = "different-selected-case"
				d.Plan["caseKey"] = d.Case["key"]
				d.Export["case"] = completeNativeTestClone(t, d.Case)
				d.SetObject(t, "runtime/device-lease.original.json", map[string]any{"syntheticLifecycleMarker": "rebound-original"})
				d.Export["context"] = map[string]any{"syntheticTestOnly": true}
			})
			got, err := f.observe(context.Background())
			if calls != 1 || err != nil || got == nil || got.Case["key"] != "different-selected-case" {
				t.Fatal("one coherent pre-seal lifecycle hook", calls, err)
			}
			value, err := got.Retained.object("runtime/device-lease.original.json")
			if err != nil || value["syntheticLifecycleMarker"] != "rebound-original" {
				t.Fatal("replacement original not provider-bound", err)
			}
		})
	}
}
