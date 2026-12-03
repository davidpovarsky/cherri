package main

import (
	"context"
	"fmt"
	"path"
	"reflect"
	"regexp"
	"strings"
	"time"
)

type completeNativeCaseSelection struct {
	Invocation    completeNativeBoundSelection      `json:"invocation"`
	Result        completeNativeOriginal            `json:"result"`
	Export        completeNativeOriginal            `json:"export"`
	Members       map[string]completeNativeOriginal `json:"members"`
	SourceBefore  completeNativeSourceProof         `json:"sourceBefore"`
	SourceAfter   completeNativeSourceProof         `json:"sourceAfter"`
	GitExecutable string                            `json:"gitExecutable"`
}

// An authenticated owner is a required provenance layer, not semantic or
// requirement acceptance. The caller must also bind the exact original Go
// producer, signing/import records, native dispatch and immutable replay.
type completeNativeCaseObservation struct {
	Invocation     *completeNativeOuterObservation
	Result         map[string]any
	Export         map[string]any
	Plan           map[string]any
	Case           map[string]any
	Retained       *completeNativeCaseRetained
	Before         *completeNativeSourceObservation
	After          *completeNativeSourceObservation
	OwnerOriginals map[string]completeNativeOriginal
	OwnerProcesses map[string]any
	Root           string
	Runtime        string
	Kind           string
	Device         string
	Started        time.Time
	Finished       time.Time
}

const completeNativeCaseProfileJSON = `{"schema":"cherri-native-complete-case-profile/1","wholeSeconds":1200,"finalReserveSeconds":430,"originalFN04ClosingReserveSeconds":300,"extraClosingReservePurpose":"132s XCTest closure + 115s owned-device closure + 120s source closure + 43s input/product/receipt allowance","cleanupSeconds":8,"finalReceiptSeconds":20,"engineSeconds":30,"uiSeconds":40,"xctestStartupSeconds":120,"importAckSeconds":90,"preImportSeconds":310,"receiverInstallSeconds":90,"liveFloorBytes":4294967296,"ramAdmissionBytes":2147483648,"caseOriginalBytes":268435456,"parentProfileIsNew":true}`

func completeNativeCaseCritical(kind string) []string {
	names := []string{"native_complete_cohort_owner.py", "native_complete_cohort_bundle.py", "native_complete_harness_build.py",
		"native_complete_cohort_observation.py", "native_complete_cohort_replay.py", "native_complete_cohort_semantics.py",
		"native_complete_cohorts.py", "native_caller_input_owner.py", "native_caller_input_observation.py",
		"shortcut_library_identity.py", "native_file_diagnostic_inputs.py", "native_file_diagnostic_protocol.py",
		"source_binding_observation.py", "project_prerequisite_observation.py",
		"simulator_phase_boundary.py", "simulator_session_recovery.py", "function_envelope_observer.py", "run_differential_batch.py"}
	if kind == "dedicated53" {
		names = append(names, "native_dedicated53_case_owner.py", "native_dedicated53_bundle.py", "dedicated53_packets.py",
			"dedicated53_observation.py", "dedicated53_replay.py", "dedicated53_semantics.py", "native_contract_fixtures.py")
	}
	for i := range names {
		names[i] = "tools/shortcuts-simulator-qa/" + names[i]
	}
	return names
}

func completeNativeCasePlan(plan map[string]any, authority *completeNativeSourceAuthority,
	build *completeNativeBuildObservation, invocation *completeNativeOuterObservation, kind string) error {
	if authority == nil || build == nil || build.Before == nil || invocation == nil ||
		(kind != "case" && kind != "dedicated53") ||
		!completeNativeKeys(plan, "schema", "repo", "root", "controllerCommitSha", "compilerSource",
			"builtHarnessCommitSha", "buildRoot", "buildResultSHA256", "preparedRoot", "preparedManifest",
			"runId", "runNonce", "caseKey", "devicePolicy", "estimatedIncrementalBytes", "pythonExecutableSHA256", "nativeProbeConfig") {
		return fmt.Errorf("COMPLETE_NATIVE_CASE_PLAN_FIELDS")
	}
	schema := "cherri-native-complete-case-plan/1"
	if kind == "dedicated53" {
		schema = "cherri-dedicated53-case-plan/1"
	}
	source := finalProvenanceObject(plan, "compilerSource")
	buildSource := finalProvenanceObject(build.Plan, "source")
	if finalProvenanceString(plan, "schema") != schema ||
		!completeNativeKeys(source, "commitSha", "treeSha", "sourceReceiptSHA256") ||
		finalProvenanceString(source, "commitSha") != authority.Source.SHA ||
		finalProvenanceString(source, "treeSha") != authority.Source.Tree ||
		!finalProvenanceHex(finalProvenanceString(source, "sourceReceiptSHA256"), 64) ||
		!completeNativeKeys(buildSource, "commitSha", "treeSha") ||
		finalProvenanceString(buildSource, "commitSha") != finalProvenanceString(source, "commitSha") ||
		finalProvenanceString(buildSource, "treeSha") != finalProvenanceString(source, "treeSha") ||
		finalProvenanceString(plan, "controllerCommitSha") != authority.Source.SHA ||
		finalProvenanceString(plan, "builtHarnessCommitSha") != authority.Source.SHA ||
		finalProvenanceString(build.Before.Snapshot, "commit") != authority.Source.SHA ||
		finalProvenanceString(build.Before.Snapshot, "tree") != authority.Source.Tree ||
		finalProvenanceString(plan, "buildRoot") != build.Root ||
		finalProvenanceString(plan, "buildResultSHA256") != build.ResultPin.SHA256 ||
		finalProvenanceString(plan, "repo") != finalProvenanceString(build.Plan, "repo") ||
		finalProvenanceString(plan, "pythonExecutableSHA256") != finalProvenanceString(
			finalProvenanceObject(invocation.Provider.Plan, "pythonExecutable"), "sha256") {
		return fmt.Errorf("COMPLETE_NATIVE_CASE_ONE_FINAL_SOURCE_AND_BUILD")
	}
	roots := []string{}
	for _, key := range []string{"repo", "root", "buildRoot", "preparedRoot"} {
		name := finalProvenanceString(plan, key)
		if !completeNativeAbsolute(name) || !strings.HasPrefix(name, "/Users/m1/") || len(name) > 4096 ||
			strings.ContainsAny(name, "\r\n") {
			return fmt.Errorf("COMPLETE_NATIVE_CASE_OWNED_ROOT")
		}
		for _, other := range roots {
			if name == other || strings.HasPrefix(name, other+"/") || strings.HasPrefix(other, name+"/") {
				return fmt.Errorf("COMPLETE_NATIVE_CASE_SEPARATE_NAMESPACES")
			}
		}
		roots = append(roots, name)
	}
	run, nonce, key := finalProvenanceString(plan, "runId"), finalProvenanceString(plan, "runNonce"), finalProvenanceString(plan, "caseKey")
	increment, numeric := finalProvenanceNumber(plan, "estimatedIncrementalBytes")
	if !regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$").MatchString(run) || !finalProvenanceHex(nonce, 32) ||
		nonce == strings.Repeat("0", 32) || len(key) == 0 || len(key) > 512 || !numeric || increment <= 0 || increment > 1024*1024*1024 ||
		!build.Finished.Before(invocation.Process.Started) {
		return fmt.Errorf("COMPLETE_NATIVE_CASE_PLAN_RUN_AND_ORDER")
	}
	policy := finalProvenanceObject(plan, "devicePolicy")
	switch finalProvenanceString(policy, "mode") {
	case "existing-owned":
		if !completeNativeKeys(policy, "mode", "record") {
			return fmt.Errorf("COMPLETE_NATIVE_CASE_EXISTING_DEVICE_POLICY")
		}
		record := finalProvenanceObject(policy, "record")
		if finalProvenanceString(record, "sourceCommit") != authority.Source.SHA || finalProvenanceString(record, "runId") != run {
			return fmt.Errorf("COMPLETE_NATIVE_CASE_DEVICE_SOURCE_RUN")
		}
	case "create-only-case-owned":
		if !completeNativeKeys(policy, "mode", "runtimeId", "deviceTypeIdentifier") ||
			!regexp.MustCompile(`^com\.apple\.CoreSimulator\.SimRuntime\.iOS-27(?:-[0-9]+)+$`).MatchString(finalProvenanceString(policy, "runtimeId")) ||
			finalProvenanceString(policy, "deviceTypeIdentifier") != "com.apple.CoreSimulator.SimDeviceType.iPhone-16" {
			return fmt.Errorf("COMPLETE_NATIVE_CASE_NEW_DEVICE_POLICY")
		}
	default:
		return fmt.Errorf("COMPLETE_NATIVE_CASE_DEVICE_POLICY")
	}
	return nil
}

func completeNativeCaseTools(archive *completeNativeArchive, retained *completeNativeCaseRetained,
	authority *completeNativeSourceAuthority, outer *completeNativeOuterObservation) error {
	before, err := retained.physical("runtime/tools-before.original.json")
	if err != nil {
		return err
	}
	after, err := retained.bound("runtime/tools-after.original.json", before)
	if err != nil {
		return err
	}
	if err := completeNativeSameOriginal(archive, before, after); err != nil {
		return err
	}
	tools, err := archive.object(before)
	if err != nil {
		return err
	}
	if !completeNativeKeys(tools, "pythonExecutable", "qualifiedSourceHelpers") ||
		!reflect.DeepEqual(tools["pythonExecutable"], outer.Provider.Plan["pythonExecutable"]) {
		return fmt.Errorf("COMPLETE_NATIVE_CASE_PYTHON_TOOLS")
	}
	helpers := finalProvenanceObject(tools, "qualifiedSourceHelpers")
	expected := map[string]string{
		"tools/shortcuts-simulator-qa/project_prerequisite_observation.py": completeNativeCaptureHelperSHA256,
		"tools/shortcuts-simulator-qa/source_binding_observation.py":       "3c70e78347abeea9d84ff2c32b0f9c1b593bef0774f09d1fba9f9519d998f318",
		"tools/shortcuts-simulator-qa/function_envelope_observer.py":       "2b401b53120233742eb3a333d5a3ae7c48089d6d08eb17e2f9e6748080336c00",
	}
	if len(helpers) != len(expected) {
		return fmt.Errorf("COMPLETE_NATIVE_CASE_ALL_QUALIFIED_HELPERS")
	}
	for name, sha := range expected {
		row := finalProvenanceObject(helpers, name)
		source := finalProvenanceObject(authority.Files, name)
		n, okay := finalProvenanceNumber(row, "bytes")
		size, number := finalProvenanceNumber(source, "bytes")
		if !completeNativeKeys(row, "bytes", "sha256") || !okay || !number || n != size || n <= 0 ||
			finalProvenanceString(row, "sha256") != sha || finalProvenanceString(source, "sha256") != sha {
			return fmt.Errorf("COMPLETE_NATIVE_CASE_QUALIFIED_HELPER_SOURCE")
		}
	}
	return nil
}

func completeNativeAuthenticateCaseOwner(ctx context.Context, archive *completeNativeArchive,
	authority *completeNativeSourceAuthority, build *completeNativeBuildObservation,
	selected completeNativeCaseSelection, expectedCase map[string]any) (*completeNativeCaseObservation, error) {
	if authority == nil || build == nil {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_REQUIRED_SOURCE_BUILD")
	}
	kind := selected.Invocation.Custody.Kind
	if kind != "case" && kind != "dedicated53" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_INVOCATION_KIND")
	}
	outer, err := completeNativeBoundInvocation(ctx, archive, authority, selected.Invocation)
	if err != nil {
		return nil, err
	}
	if err := completeNativeCasePlan(outer.ChildPlan, authority, build, outer, kind); err != nil {
		return nil, err
	}
	plan := outer.ChildPlan
	root := finalProvenanceString(plan, "root")
	runtime := path.Join(root, "runtime")
	output := outer.ChildOutput
	keys := []string{"status", "caseKey", "actualRuntimeDispatches", "runtimeObservationAuthenticated",
		"semanticReplayExecuted", "formalAcceptanceGranted", "ownerResult", "caseExport"}
	if kind == "dedicated53" {
		keys = append(keys, "schema")
	}
	count, number := finalProvenanceNumber(output, "actualRuntimeDispatches")
	if !completeNativeKeys(output, keys...) || finalProvenanceString(output, "status") != "OBSERVATION_VERIFIED" ||
		finalProvenanceString(output, "caseKey") != finalProvenanceString(plan, "caseKey") ||
		!number || count != 1 || !finalProvenanceBool(output, "runtimeObservationAuthenticated", true) ||
		!finalProvenanceBool(output, "semanticReplayExecuted", false) || !finalProvenanceBool(output, "formalAcceptanceGranted", false) ||
		(kind == "dedicated53" && finalProvenanceString(output, "schema") != "cherri-dedicated53-case-output/1") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_ACTUAL_OWNER_STDOUT")
	}
	for key, pin := range map[string]completeNativeOriginal{"ownerResult": selected.Result, "caseExport": selected.Export} {
		local, err := completeNativeOriginalObject(output[key])
		if err != nil {
			return nil, err
		}
		name := "result.original.json"
		if key == "caseExport" {
			name = "case-export.original.json"
		}
		if local.Path != path.Join(root, name) || local.Bytes != pin.Bytes || local.SHA256 != pin.SHA256 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_STDOUT_ORIGINAL_JOIN")
		}
	}
	result, err := archive.object(selected.Result)
	if err != nil {
		return nil, err
	}
	exported, err := archive.object(selected.Export)
	if err != nil {
		return nil, err
	}
	schema, exportSchema := "cherri-native-complete-case-owner/1", "cherri-native-complete-case-export/1"
	profileLiteral := completeNativeCaseProfileJSON
	exportKeys := []string{"schema", "case", "context", "dispatch", "raw", "ownerOriginals", "libraryRows", "retainedFiles"}
	caseKeys := []string{"key", "requirement", "caseId", "variantId", "dialect", "buildProfile"}
	if kind == "dedicated53" {
		schema, exportSchema = "cherri-dedicated53-case-owner/1", "cherri-dedicated53-case-export/1"
		profileLiteral = strings.Replace(profileLiteral, "cherri-native-complete-case-profile/1", "cherri-dedicated53-case-profile/1", 1)
		exportKeys = append(exportKeys, "registry", "workflowOriginals")
		caseKeys = []string{"key", "requirement", "caseId", "variantId"}
	}
	if finalProvenanceString(result, "schema") != schema || finalProvenanceString(result, "status") != "OBSERVATION_VERIFIED" ||
		!reflect.DeepEqual(result["plan"], plan) || !completeNativeExactJSON(finalProvenanceObject(result, "profile"), profileLiteral) ||
		!completeNativeKeys(exported, exportKeys...) || finalProvenanceString(exported, "schema") != exportSchema ||
		!completeNativeKeys(expectedCase, caseKeys...) || !reflect.DeepEqual(exported["case"], expectedCase) ||
		finalProvenanceString(expectedCase, "key") != finalProvenanceString(plan, "caseKey") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_SOURCE_OWNED_RESULT_AND_EXPORT")
	}
	for _, name := range []string{"runtimeObservationAuthenticated", "sourceUnchanged", "productsUnchanged", "preparedInputsUnchanged", "toolsUnchanged"} {
		if !finalProvenanceBool(result, name, true) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_REQUIRED_CLOSURE: %s", name)
		}
	}
	for _, name := range []string{"formalAcceptanceGranted", "compilerRebuilt", "harnessRebuilt", "semanticReplayExecuted", "privateXCResultBodyIndependentlyIntaken"} {
		if !finalProvenanceBool(result, name, false) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_TRUTHFUL_SCOPE: %s", name)
		}
	}
	count, number = finalProvenanceNumber(result, "actualRuntimeDispatches")
	errors, hasErrors := result["finalizationErrors"].([]any)
	if !number || count != 1 || !completeNativeNull(result, "error", "firstInterruption") || !hasErrors || len(errors) != 0 ||
		finalProvenanceString(result, "executionLocation") != "EXISTING_LOCAL_MAC" ||
		finalProvenanceString(result, "privateXCTestResult") != path.Join(runtime, "NativeComplete.xcresult") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_RESULT_CLOSURE")
	}
	started, e1 := finalProvenanceTime(finalProvenanceString(result, "startedUTC"))
	finished, e2 := finalProvenanceTime(finalProvenanceString(result, "finishedUTC"))
	elapsed, valid := completeNativeReal(result["elapsedSeconds"])
	if e1 != nil || e2 != nil || !valid || elapsed <= 0 || elapsed >= 1200 || !finished.After(started) ||
		started.Before(outer.Process.Started) || finished.After(outer.Process.Finished) ||
		finished.Sub(started).Seconds() > 1201 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_OWNER_INTERVAL")
	}
	retained, err := completeNativeCaseRetain(ctx, archive, exported, selected.Members, finalProvenanceString(plan, "runNonce"))
	if err != nil {
		return nil, err
	}
	originals := finalProvenanceObject(exported, "ownerOriginals")
	originalKeys := []string{"sourceBefore", "sourceAfter", "productsBefore", "productsAfter", "ownerResult", "ownerCommand", "ownerProcesses",
		"deviceLease", "deviceCleanup", "signingReceipt", "importReceipt", "libraryClosing"}
	if !completeNativeKeys(originals, originalKeys...) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_TWELVE_OWNER_ORIGINALS")
	}
	scalar := map[string]string{"sourceBefore": "runtime/source-before/snapshot.original.json",
		"sourceAfter": "runtime/source-after/snapshot.original.json", "productsBefore": "runtime/products-before.original.json",
		"productsAfter": "runtime/products-after.original.json", "ownerResult": "result.original.json",
		"ownerCommand": "owner-command.original.json", "ownerProcesses": "all-processes.original.json",
		"deviceLease": "runtime/device-lease.original.json", "deviceCleanup": "runtime/device-cleanup.original.json"}
	bound := map[string]completeNativeOriginal{}
	for name, physical := range scalar {
		pin, err := retained.bindExported(physical, originals[name])
		if err != nil {
			return nil, err
		}
		bound[name] = pin
	}
	for _, pair := range [][2]completeNativeOriginal{
		{bound["ownerResult"], selected.Result}, {bound["sourceBefore"], selected.SourceBefore.Snapshot},
		{bound["sourceAfter"], selected.SourceAfter.Snapshot}, {bound["sourceBefore"], bound["sourceAfter"]},
		{bound["productsBefore"], bound["productsAfter"]},
	} {
		if err := completeNativeSameOriginal(archive, pair[0], pair[1]); err != nil {
			return nil, err
		}
	}
	for name, expected := range map[string]map[string]any{"plan.original.json": plan, "profile.original.json": finalProvenanceObject(result, "profile")} {
		actual, err := retained.object(name)
		if err != nil {
			return nil, err
		}
		if !reflect.DeepEqual(actual, expected) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_RECORDED_PLAN_PROFILE")
		}
	}
	ownerCopy, err := retained.physical("owner.original.py")
	if err != nil {
		return nil, err
	}
	if err := completeNativeSameOriginal(archive, ownerCopy, selected.Invocation.Custody.Inputs["ownerSource"]); err != nil {
		return nil, err
	}
	command, err := archive.object(bound["ownerCommand"])
	if err != nil {
		return nil, err
	}
	argv, okay := completeNativeStringArray(command["argv"])
	pid, pidOkay := finalProvenanceNumber(command, "pid")
	whole, wholeOkay := finalProvenanceNumber(command, "wholeSeconds")
	commandTime, timeErr := finalProvenanceTime(finalProvenanceString(command, "startedUTC"))
	if !completeNativeKeys(command, "argv", "pid", "startedUTC", "ownerSHA256", "wholeSeconds") ||
		!okay || !reflect.DeepEqual(argv, outer.Argv[2:]) || !pidOkay || pid != outer.Process.PID ||
		!wholeOkay || whole != 1200 || finalProvenanceString(command, "ownerSHA256") != ownerCopy.SHA256 ||
		timeErr != nil || commandTime.Before(started) || commandTime.After(finished) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_ACTUAL_OWNER_COMMAND")
	}
	if err := completeNativeCaseTools(archive, retained, authority, outer); err != nil {
		return nil, err
	}

	buildBinding, err := retained.object("runtime/build-binding.original.json")
	if err != nil {
		return nil, err
	}
	if !completeNativeKeys(buildBinding, "schema", "buildResult", "builtHarnessCommitSha", "builtHarnessTree",
		"currentControllerCommitSha", "projectInputCount", "projectInputs", "receiverApp", "xctestrun",
		"productInventory", "buildOriginalsDirectory", "executionLocation", "nativeInvocation", "formalAcceptanceGranted") ||
		finalProvenanceString(buildBinding, "schema") != "cherri-native-complete-built-harness-binding/1" ||
		finalProvenanceString(buildBinding, "builtHarnessCommitSha") != authority.Source.SHA ||
		finalProvenanceString(buildBinding, "builtHarnessTree") != authority.Source.Tree ||
		finalProvenanceString(buildBinding, "currentControllerCommitSha") != authority.Source.SHA ||
		!reflect.DeepEqual(buildBinding["projectInputs"], build.Plan["projectInputs"]) ||
		finalProvenanceString(buildBinding, "receiverApp") != finalProvenanceString(build.Result, "receiverApp") ||
		finalProvenanceString(buildBinding, "xctestrun") != finalProvenanceString(build.Result, "xctestrun") ||
		!reflect.DeepEqual(buildBinding["productInventory"], build.Result["productInventory"]) ||
		finalProvenanceString(buildBinding, "buildOriginalsDirectory") != build.Root ||
		finalProvenanceString(buildBinding, "executionLocation") != "EXISTING_LOCAL_MAC" ||
		!finalProvenanceBool(buildBinding, "nativeInvocation", false) ||
		!finalProvenanceBool(buildBinding, "formalAcceptanceGranted", false) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_RETAINED_BUILD_BINDING")
	}
	projectCount, projectNumber := finalProvenanceNumber(buildBinding, "projectInputCount")
	builtCount, builtNumber := finalProvenanceNumber(build.Result, "projectInputCount")
	boundBuild, bindingErr := completeNativeOriginalObject(buildBinding["buildResult"])
	if !projectNumber || projectCount <= 0 || !builtNumber || projectCount != builtCount ||
		projectCount != int64(len(finalProvenanceObject(build.Plan, "projectInputs"))) ||
		bindingErr != nil || boundBuild.Path != path.Join(build.Root, "result.original.json") ||
		boundBuild.Bytes != build.ResultPin.Bytes || boundBuild.SHA256 != build.ResultPin.SHA256 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_BUILD_RESULT_ORIGINAL")
	}
	for _, pin := range []completeNativeOriginal{bound["productsBefore"], bound["productsAfter"]} {
		products, err := archive.object(pin)
		if err != nil {
			return nil, err
		}
		if !reflect.DeepEqual(products, build.Products) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_ACTUAL_BUILT_PRODUCTS")
		}
	}
	if err := completeNativeCaseSourceRetained(retained, "runtime/source-before", selected.SourceBefore); err != nil {
		return nil, err
	}
	if err := completeNativeCaseSourceRetained(retained, "runtime/source-after", selected.SourceAfter); err != nil {
		return nil, err
	}
	critical := completeNativeCaseCritical(kind)
	before, err := completeNativeObserveSource(ctx, archive, selected.SourceBefore, authority, finalProvenanceString(plan, "repo"),
		selected.GitExecutable, critical, commandTime, finished)
	if err != nil {
		return nil, err
	}
	after, err := completeNativeObserveSource(ctx, archive, selected.SourceAfter, authority, finalProvenanceString(plan, "repo"),
		selected.GitExecutable, critical, before.Finished, finished)
	if err != nil {
		return nil, err
	}
	ownerProcesses, err := archive.object(bound["ownerProcesses"])
	if err != nil {
		return nil, err
	}
	processSchema := "cherri-native-complete-owned-processes/1"
	if kind == "dedicated53" {
		processSchema = "cherri-dedicated53-owned-processes/1"
	}
	if !completeNativeKeys(ownerProcesses, "schema", "captured", "sourceBefore", "sourceAfter", "xctestStarted", "xctestFinished", "importDispatch") ||
		finalProvenanceString(ownerProcesses, "schema") != processSchema ||
		!reflect.DeepEqual(ownerProcesses["sourceBefore"], before.Report) || !reflect.DeepEqual(ownerProcesses["sourceAfter"], after.Report) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_OWNER_PROCESS_SOURCE_JOIN")
	}
	minimum, minOkay := finalProvenanceNumber(result, "minimumFreeBytes")
	floor, floorOkay := finalProvenanceNumber(result, "originalLiveFloorBytes")
	capacity := finalProvenanceObject(result, "capacityAdmission")
	free, freeOkay := finalProvenanceNumber(capacity, "freeBytes")
	increment, incOkay := finalProvenanceNumber(capacity, "estimatedIncrementalBytes")
	planned, plannedOkay := finalProvenanceNumber(plan, "estimatedIncrementalBytes")
	originalFloor, origOkay := finalProvenanceNumber(capacity, "originalLiveFloorBytes")
	available, memOkay := finalProvenanceNumber(capacity, "availableMemoryEstimateBytes")
	if !completeNativeKeys(capacity, "freeBytes", "estimatedIncrementalBytes", "originalLiveFloorBytes", "availableMemoryEstimateBytes") ||
		!minOkay || !floorOkay || floor != 4*1024*1024*1024 || minimum < floor ||
		!freeOkay || !incOkay || !plannedOkay || increment != planned || free < floor+increment ||
		!origOkay || originalFloor != floor || !memOkay || available < 2*1024*1024*1024 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_ORIGINAL_RESOURCE_FLOORS")
	}
	device := finalProvenanceString(result, "actualDeviceUdid")
	if !regexp.MustCompile("^[0-9A-F]{8}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{12}$").MatchString(device) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_CASE_ACTUAL_DEVICE")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &completeNativeCaseObservation{outer, result, exported, plan, expectedCase, retained, before, after, bound,
		ownerProcesses, root, runtime, kind, device, started, finished}, nil
}
