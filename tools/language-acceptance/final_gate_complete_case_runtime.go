package main

import (
	"bytes"
	"context"
	"fmt"
	"path"
	"reflect"
	"regexp"
	"time"
)

type completeNativeRuntimeObservation struct {
	Context           map[string]any
	Dispatch          map[string]any
	Raw               map[string]completeNativeOriginal
	Registry          map[string]any
	EngineCleanup     completeNativeOriginal
	Started           time.Time
	Finished          time.Time
	FrameCount        int64
	ActionInvocations int64
}

func completeNativeCaseEqualStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i, value := range left {
		if value != right[i] {
			return false
		}
	}
	return true
}

func completeNativeCaseRuntimeContext(archive *completeNativeArchive, observed *completeNativeCaseObservation,
	device *completeNativeCaseDeviceObservation, signing *completeNativeSigningObservation,
	imports *completeNativeImportObservation) (map[string]any, error) {
	inputs := signing.Inputs
	root := signing.Workflows[inputs.RootRole]
	imported := imports.Workflows[inputs.RootRole]
	if root == nil || imported == nil {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_ROOT_WORKFLOW")
	}
	actual := finalProvenanceObject(observed.Export, "context")
	fields := []string{"compilerCommitSha", "compilerTreeSha", "sourceReceiptSHA256", "builtHarnessCommitSha", "controllerCommitSha",
		"runId", "runNonce", "deviceUdid", "deviceRuntimeIdentifier", "phaseId", "fixtureId", "name", "workflowUUID", "unsignedSHA256",
		"signedSHA256", "storedGraphSHA256", "executionProtocol", "platform", "signedImportExercised", "construction", "macOSDiagnostic", "receiverSelfTest"}
	protocol := "ios-imported-workflow-engine/1"
	if observed.Kind == "dedicated53" {
		fields = append(fields, "packetToken", "packetSHA256", "workflowRegistrySHA256", "rootRole")
		protocol = "ios-imported-dedicated53-engine/1"
	}
	record := finalProvenanceObject(imported.Record, "nativeRecord")
	if !completeNativeKeys(actual, fields...) || finalProvenanceString(actual, "compilerCommitSha") != finalProvenanceString(inputs.Source, "commitSha") ||
		finalProvenanceString(actual, "compilerTreeSha") != finalProvenanceString(inputs.Source, "treeSha") ||
		finalProvenanceString(actual, "sourceReceiptSHA256") != inputs.SourceReceipt.SHA256 ||
		finalProvenanceString(actual, "builtHarnessCommitSha") != finalProvenanceString(observed.Plan, "builtHarnessCommitSha") ||
		finalProvenanceString(actual, "controllerCommitSha") != finalProvenanceString(observed.Plan, "controllerCommitSha") ||
		finalProvenanceString(actual, "runId") != finalProvenanceString(observed.Plan, "runId") ||
		finalProvenanceString(actual, "runNonce") != finalProvenanceString(observed.Plan, "runNonce") ||
		finalProvenanceString(actual, "deviceUdid") != observed.Device ||
		finalProvenanceString(actual, "deviceRuntimeIdentifier") != finalProvenanceString(device.Record, "runtimeId") ||
		finalProvenanceString(actual, "phaseId") != imported.Phase ||
		finalProvenanceString(actual, "fixtureId") != finalProvenanceString(observed.Case, "key") ||
		finalProvenanceString(actual, "name") != root.Name ||
		finalProvenanceString(actual, "workflowUUID") != finalProvenanceString(record, "workflowUUID") ||
		finalProvenanceString(actual, "unsignedSHA256") != root.Unsigned.SHA256 ||
		finalProvenanceString(actual, "signedSHA256") != root.Signed.SHA256 ||
		finalProvenanceString(actual, "storedGraphSHA256") != finalProvenanceString(record, "actionsTypedSHA256") ||
		finalProvenanceString(actual, "executionProtocol") != protocol || finalProvenanceString(actual, "platform") != "iOS" ||
		finalProvenanceString(actual, "construction") != "actual-signed-imported-stored-workflow" ||
		!finalProvenanceBool(actual, "signedImportExercised", true) ||
		!finalProvenanceBool(actual, "macOSDiagnostic", false) || !finalProvenanceBool(actual, "receiverSelfTest", false) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_ACTUAL_SOURCE_DEVICE_IMPORT")
	}
	if !regexp.MustCompile("^[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}$").MatchString(
		finalProvenanceString(actual, "workflowUUID")) || !finalProvenanceHex(finalProvenanceString(actual, "storedGraphSHA256"), 64) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_IMPORTED_GRAPH_IDENTITY")
	}
	retained, err := observed.Retained.object("runtime/native-context.original.json")
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(actual, retained) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_CONTEXT_ORIGINAL")
	}
	if observed.Kind == "dedicated53" {
		registry := finalProvenanceObject(observed.Export, "registry")
		original, err := observed.Retained.physical("runtime/workflow-registry.original.json")
		if err != nil {
			return nil, err
		}
		body, err := archive.original(original)
		if err != nil {
			return nil, err
		}
		decoded, err := archive.object(original)
		if err != nil {
			return nil, err
		}
		if !reflect.DeepEqual(registry, decoded) || finalProvenanceString(actual, "workflowRegistrySHA256") != finalProvenanceDigest(body) ||
			finalProvenanceString(actual, "packetToken") != inputs.PacketToken ||
			finalProvenanceString(actual, "packetSHA256") != inputs.Packet.SHA256 ||
			finalProvenanceString(actual, "rootRole") != inputs.RootRole || len(registry) != len(signing.Workflows) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_D53_RUNTIME_REGISTRY_ORIGINAL")
		}
		for role, workflow := range signing.Workflows {
			row := finalProvenanceObject(registry, role)
			imported := imports.Workflows[role]
			if imported == nil {
				return nil, fmt.Errorf("COMPLETE_NATIVE_D53_RUNTIME_IMPORTED_ROLE")
			}
			nativeRow := finalProvenanceObject(imported.Record, "nativeRecord")
			count, okay := finalProvenanceNumber(row, "actionCount")
			if !completeNativeKeys(row, "name", "workflowUUID", "unsignedSHA256", "signedSHA256", "storedGraphSHA256", "actionCount") ||
				finalProvenanceString(row, "name") != workflow.Name ||
				finalProvenanceString(row, "workflowUUID") != finalProvenanceString(nativeRow, "workflowUUID") ||
				finalProvenanceString(row, "unsignedSHA256") != workflow.Unsigned.SHA256 ||
				finalProvenanceString(row, "signedSHA256") != workflow.Signed.SHA256 ||
				finalProvenanceString(row, "storedGraphSHA256") != finalProvenanceString(nativeRow, "actionsTypedSHA256") ||
				!okay || count != inputs.Workflows[role].ActionCount {
				return nil, fmt.Errorf("COMPLETE_NATIVE_D53_RUNTIME_ROLE_GRAPH")
			}
		}
	}
	return actual, nil
}

func completeNativeCaseRuntimeRequest(archive *completeNativeArchive, observed *completeNativeCaseObservation,
	contextValue map[string]any, signing *completeNativeSigningObservation, imports *completeNativeImportObservation,
	requestPin completeNativeOriginal, command string) error {
	request, err := archive.object(requestPin)
	if err != nil {
		return err
	}
	inputs := signing.Inputs
	nonce := finalProvenanceString(observed.Plan, "runNonce")
	base := "case-" + nonce + "-inputs"
	keys := []string{"schema", "runNonce", "caseId", "deviceUdid", "compilerSource", "controllerCommitSha", "commandId", "workflowUUID",
		"shortcutName", "runDirectory", "unsignedOriginal", "importReceiptOriginal", "inputSeed", "context"}
	schema := "cherri-ios-stored-workflow-engine-request/1"
	if observed.Kind == "dedicated53" {
		keys = append(keys, "workflowRegistryOriginal", "workflowOriginals")
		schema = "cherri-ios-stored-dedicated53-engine-request/1"
	}
	if !completeNativeKeys(request, keys...) || finalProvenanceString(request, "schema") != schema ||
		finalProvenanceString(request, "runNonce") != nonce ||
		finalProvenanceString(request, "caseId") != finalProvenanceString(observed.Case, "key") ||
		finalProvenanceString(request, "deviceUdid") != observed.Device ||
		finalProvenanceString(request, "compilerSource") != finalProvenanceString(inputs.Source, "commitSha") ||
		finalProvenanceString(request, "controllerCommitSha") != finalProvenanceString(observed.Plan, "controllerCommitSha") ||
		finalProvenanceString(request, "commandId") != command ||
		finalProvenanceString(request, "workflowUUID") != finalProvenanceString(contextValue, "workflowUUID") ||
		finalProvenanceString(request, "shortcutName") != finalProvenanceString(contextValue, "name") ||
		finalProvenanceString(request, "runDirectory") != observed.Runtime || !reflect.DeepEqual(request["context"], contextValue) {
		return fmt.Errorf("COMPLETE_NATIVE_RUNTIME_ACTUAL_REQUEST")
	}
	r := observed.Retained
	bindWorkflow := func(role string, fields map[string]any) error {
		signed := signing.Workflows[role]
		imported := imports.Workflows[role]
		folder := base
		if signed == nil || imported == nil {
			return fmt.Errorf("COMPLETE_NATIVE_RUNTIME_REQUEST_ROLE")
		}
		if role != "" {
			folder = path.Join(base, role)
		}
		if err := completeNativeCaseLocalOriginal(r, folder+"/unsigned.original.shortcut", fields["unsignedOriginal"], signed.Unsigned); err != nil {
			return err
		}
		return completeNativeCaseLocalOriginal(r, imported.Phase+"-new-record.original.json", fields["importReceiptOriginal"], imported.RecordOriginal)
	}
	if err := bindWorkflow(inputs.RootRole, request); err != nil {
		return err
	}
	if observed.Kind == "dedicated53" {
		workflows := finalProvenanceObject(request, "workflowOriginals")
		if len(workflows) != len(signing.Workflows) {
			return fmt.Errorf("COMPLETE_NATIVE_D53_REQUEST_ALL_WORKFLOWS")
		}
		for role := range signing.Workflows {
			fields := finalProvenanceObject(workflows, role)
			if !completeNativeKeys(fields, "unsignedOriginal", "importReceiptOriginal") {
				return fmt.Errorf("COMPLETE_NATIVE_D53_REQUEST_WORKFLOW_FIELDS")
			}
			if err := bindWorkflow(role, fields); err != nil {
				return err
			}
		}
		registry, err := r.physical("runtime/workflow-registry.original.json")
		if err != nil {
			return err
		}
		if err := completeNativeCaseLocalOriginal(r, "workflow-registry.original.json", request["workflowRegistryOriginal"], registry); err != nil {
			return err
		}
	}
	seed := finalProvenanceObject(request, "inputSeed")
	if !completeNativeKeys(seed, "mode", "original") || finalProvenanceString(seed, "mode") != inputs.InputMode {
		return fmt.Errorf("COMPLETE_NATIVE_RUNTIME_INPUT_CONTRACT")
	}
	if inputs.InputMode == "none" {
		if !completeNativeNull(seed, "original") || inputs.Input != nil {
			return fmt.Errorf("COMPLETE_NATIVE_RUNTIME_NO_INPUT")
		}
	} else {
		if inputs.Input == nil {
			return fmt.Errorf("COMPLETE_NATIVE_RUNTIME_ORIGINAL_INPUT_MISSING")
		}
		name := base + "/runtime-input.original"
		if observed.Kind == "dedicated53" {
			name = base + "/runtime-input.original.utf8"
		}
		if err := completeNativeCaseLocalOriginal(r, name, seed["original"], *inputs.Input); err != nil {
			return err
		}
	}
	ui, err := r.object("runtime/runtime-observation-" + command + ".json")
	if err != nil {
		return err
	}
	displays, dOkay := completeNativeStringArray(ui["expectedDisplays"])
	choices, cOkay := completeNativeStringArray(ui["menuChoices"])
	if !completeNativeKeys(ui, "schema", "runNonce", "shortcutName", "deviceUdid", "executionProtocol", "expectedDisplays", "menuChoices", "progressFile") ||
		finalProvenanceString(ui, "schema") != "cherri-native-complete-ui-request/1" ||
		finalProvenanceString(ui, "runNonce") != nonce || finalProvenanceString(ui, "shortcutName") != finalProvenanceString(contextValue, "name") ||
		finalProvenanceString(ui, "deviceUdid") != observed.Device ||
		finalProvenanceString(ui, "executionProtocol") != finalProvenanceString(contextValue, "executionProtocol") ||
		finalProvenanceString(ui, "progressFile") != "native-progress-"+command+".json" ||
		!dOkay || !cOkay || !completeNativeCaseEqualStrings(displays, inputs.ExpectedDisplays) ||
		!completeNativeCaseEqualStrings(choices, inputs.MenuChoices) {
		return fmt.Errorf("COMPLETE_NATIVE_RUNTIME_SOURCE_SELECTED_UI_REQUEST")
	}
	return nil
}

func completeNativeCaseRuntime(ctx context.Context, archive *completeNativeArchive, observed *completeNativeCaseObservation,
	device *completeNativeCaseDeviceObservation, test *completeNativeXCTestObservation,
	processes map[string]*completeNativeCaseCaptured, signing *completeNativeSigningObservation,
	imports *completeNativeImportObservation) (*completeNativeRuntimeObservation, error) {
	if observed == nil || observed.Retained == nil || device == nil || test == nil || signing == nil || signing.Inputs == nil || imports == nil {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_REQUIRED_LAYERS")
	}
	inputs := signing.Inputs
	r := observed.Retained
	launch := processes["actual-stored-engine-launch"]
	reset := processes["clipboard-reset"]
	readback := processes["clipboard-reset-readback"]
	if launch == nil || reset == nil || readback == nil || launch.Process == nil || reset.Process == nil || readback.Process == nil {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_ACTUAL_PROCESS_SET")
	}
	contextValue, err := completeNativeCaseRuntimeContext(archive, observed, device, signing, imports)
	if err != nil {
		return nil, err
	}
	nonce := finalProvenanceString(observed.Plan, "runNonce")
	prefix := "case-" + nonce
	command := "runtime-original-" + nonce
	dispatch := finalProvenanceObject(observed.Export, "dispatch")
	ordinal, number := finalProvenanceNumber(dispatch, "ordinal")
	startUp, sOkay := completeNativeReal(dispatch["startedUptime"])
	endUp, eOkay := completeNativeReal(dispatch["finishedUptime"])
	started, sErr := finalProvenanceTime(finalProvenanceString(dispatch, "startedAt"))
	finished, fErr := finalProvenanceTime(finalProvenanceString(dispatch, "finishedAt"))
	if !completeNativeKeys(dispatch, "ordinal", "invocationId", "startedAt", "finishedAt", "startedUptime", "finishedUptime") ||
		!number || ordinal != 1 || finalProvenanceString(dispatch, "invocationId") != command ||
		!sOkay || !eOkay || startUp < 0 || endUp < startUp || sErr != nil || fErr != nil ||
		!completeNativeCaseWithin(started, readback.Process.Finished, launch.Process.Started) ||
		!completeNativeCaseWithin(finished, launch.Process.Finished, test.Finished) || imports.Finished.After(reset.Process.Started) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_ONE_ACTUAL_DISPATCH")
	}
	originalDispatch, err := r.object("runtime/" + prefix + "-dispatch.original.json")
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(dispatch, originalDispatch) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_DISPATCH_ORIGINAL")
	}
	for _, imported := range imports.Workflows {
		before, err := finalProvenanceTime(finalProvenanceString(imported.After, "readCompletedUTC"))
		if err != nil {
			return nil, err
		}
		closing, err := finalProvenanceTime(finalProvenanceString(imported.Closing, "readStartedUTC"))
		if err != nil {
			return nil, err
		}
		if before.After(started) || closing.Before(finished) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_LIBRARY_BRACKETS_DISPATCH")
		}
	}
	requestPin, err := r.physical("runtime/" + prefix + "-engine-request.original.json")
	if err != nil {
		return nil, err
	}
	if err := completeNativeCaseRuntimeRequest(archive, observed, contextValue, signing, imports, requestPin, command); err != nil {
		return nil, err
	}
	claim, err := r.object("runtime/" + prefix + "-runtime-claim.original.json")
	if err != nil {
		return nil, err
	}
	claimSchema := "cherri-native-complete-dispatch-claim/1"
	if observed.Kind == "dedicated53" {
		claimSchema = "cherri-dedicated53-dispatch-claim/1"
	}
	claimOrdinal, cOkay := finalProvenanceNumber(claim, "ordinal")
	if !completeNativeKeys(claim, "schema", "ordinal", "invocationId", "context", "request", "formalAcceptanceGranted") ||
		finalProvenanceString(claim, "schema") != claimSchema || !cOkay || claimOrdinal != 1 ||
		finalProvenanceString(claim, "invocationId") != command || !reflect.DeepEqual(claim["context"], contextValue) ||
		!finalProvenanceBool(claim, "formalAcceptanceGranted", false) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_CLAIM")
	}
	if err := completeNativeCaseLocalOriginal(r, prefix+"-engine-request.original.json", claim["request"], requestPin); err != nil {
		return nil, err
	}
	actualLaunch, err := r.object("runtime/" + prefix + "-actual-launch.original.json")
	if err != nil {
		return nil, err
	}
	count, countOkay := finalProvenanceNumber(actualLaunch, "ordinal")
	if !completeNativeKeys(actualLaunch, "processStarted", "ordinal") || !countOkay || count != 1 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_REAL_CHILD_ORIGINAL")
	}
	if err := completeNativeCaseLocalOriginal(r, "processes/actual-stored-engine-launch/process-started.original.json",
		actualLaunch["processStarted"], launch.StartedOriginal); err != nil {
		return nil, err
	}
	evidence := finalProvenanceObject(observed.Result, "runtimeEvidence")
	evidenceKeys := []string{"context", "dispatch", "nativeTrace", "frameCount", "actionInvocations", "raw", "semanticReplayExecuted", "nativeObserverCleanup"}
	if observed.Kind == "dedicated53" {
		evidenceKeys = append(evidenceKeys, "workflowRegistry", "workflowOriginals")
	}
	frames, framesOkay := finalProvenanceNumber(evidence, "frameCount")
	actions, actionsOkay := finalProvenanceNumber(evidence, "actionInvocations")
	if !completeNativeKeys(evidence, evidenceKeys...) || !reflect.DeepEqual(evidence["context"], contextValue) ||
		!reflect.DeepEqual(evidence["dispatch"], dispatch) || !finalProvenanceBool(evidence, "semanticReplayExecuted", false) ||
		!framesOkay || frames <= 0 || frames > 128 || !actionsOkay || actions < 0 || actions > 16384 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_OWNER_EVIDENCE")
	}
	exportedRaw := finalProvenanceObject(observed.Export, "raw")
	ownerRaw := finalProvenanceObject(evidence, "raw")
	if len(inputs.RequiredRawKeys) == 0 || !completeNativeKeys(exportedRaw, inputs.RequiredRawKeys...) ||
		!completeNativeKeys(ownerRaw, inputs.RequiredRawKeys...) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_SOURCE_REQUIRED_CHANNELS")
	}
	pins := map[string]completeNativeOriginal{}
	for name, value := range exportedRaw {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		pin, err := r.exported(value)
		if err != nil {
			return nil, err
		}
		local, err := completeNativeOriginalObject(ownerRaw[name])
		if err != nil {
			return nil, err
		}
		if err := completeNativeCaseLocalOriginal(r, local.Path, ownerRaw[name], pin); err != nil {
			return nil, err
		}
		if _, err := archive.original(pin); err != nil {
			return nil, err
		}
		pins[name] = pin
	}
	for _, key := range []string{"nativeTrace", "engineStart", "engineTerminal", "resetRequest", "resetObserved"} {
		if _, okay := pins[key]; !okay {
			return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_MANDATORY_CHANNEL")
		}
	}
	if !reflect.DeepEqual(evidence["nativeTrace"], ownerRaw["nativeTrace"]) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_TRACE_OWNER_JOIN")
	}
	resetBytes, err := archive.original(pins["resetRequest"])
	if err != nil {
		return nil, err
	}
	resetRead, err := archive.original(pins["resetObserved"])
	if err != nil {
		return nil, err
	}
	if !regexp.MustCompile("^CHERRI-COHORT-RESET-"+nonce+"-[0-9a-f]{32}$").Match(resetBytes) ||
		!bytes.Equal(resetBytes, resetRead) || !bytes.Equal(resetRead, readback.Process.Stdout) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_ACTUAL_FRESH_RESET")
	}
	if _, err := r.bindExported("runtime/"+prefix+"-reset-request.original.txt", exportedRaw["resetRequest"]); err != nil {
		return nil, err
	}
	if _, err := r.bindExported("runtime/"+prefix+"-reset-observed.original.txt", exportedRaw["resetObserved"]); err != nil {
		return nil, err
	}
	if clipboard, okay := pins["clipboard"]; okay {
		process := processes["actual-clipboard"]
		if process == nil || process.Process == nil {
			return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_CLIPBOARD_PROCESS")
		}
		body, err := archive.original(clipboard)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(body, process.Process.Stdout) || process.Process.Started.Before(finished) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_ACTUAL_CLIPBOARD")
		}
	}
	ui, err := r.object("runtime/ack-" + command + ".json")
	if err != nil {
		return nil, err
	}
	if finalProvenanceString(ui, "id") != command || finalProvenanceString(ui, "operation") != "runtime-observe-original" ||
		finalProvenanceString(ui, "outcome") != "ORIGINAL_RUNTIME_AX_AND_TAPS_RETAINED" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_UI_COMPLETION")
	}
	engine := "runtime/native-engine-" + nonce
	for key, name := range map[string]string{"nativeTrace": "native-values.original.jsonl", "engineStart": "engine-start.original.json", "engineTerminal": "engine-terminal.original.json"} {
		if _, err := r.bindExported(engine+"/"+name, exportedRaw[key]); err != nil {
			return nil, err
		}
	}
	begin, err := archive.object(pins["engineStart"])
	if err != nil {
		return nil, err
	}
	terminal, err := archive.object(pins["engineTerminal"])
	if err != nil {
		return nil, err
	}
	beginKeys := []string{"schema", "context", "dispatchInvocationId", "storedWorkflowUUID", "storedGraphSHA256", "rootFrameId", "input"}
	terminalKeys := []string{"schema", "context", "dispatchInvocationId", "rootFrameId", "outcome", "error", "cancelled", "nativeTraceOriginal", "storedActionsOriginal", "finishedUptime"}
	beginSchema := "cherri-native-stored-engine-start/1"
	terminalSchema := "cherri-native-stored-engine-terminal/1"
	if observed.Kind == "dedicated53" {
		beginKeys = append(beginKeys, "workflowRegistry")
		terminalKeys[8] = "storedActionsOriginals"
		beginSchema = "cherri-dedicated53-stored-engine-start/1"
		terminalSchema = "cherri-dedicated53-stored-engine-terminal/1"
	}
	rootFrame := finalProvenanceString(begin, "rootFrameId")
	endNative, nativeOkay := completeNativeReal(terminal["finishedUptime"])
	if !completeNativeKeys(begin, beginKeys...) || !completeNativeKeys(terminal, terminalKeys...) ||
		finalProvenanceString(begin, "schema") != beginSchema || finalProvenanceString(terminal, "schema") != terminalSchema ||
		!reflect.DeepEqual(begin["context"], contextValue) || !reflect.DeepEqual(terminal["context"], contextValue) ||
		finalProvenanceString(begin, "dispatchInvocationId") != command || finalProvenanceString(terminal, "dispatchInvocationId") != command ||
		finalProvenanceString(begin, "storedWorkflowUUID") != finalProvenanceString(contextValue, "workflowUUID") ||
		finalProvenanceString(begin, "storedGraphSHA256") != finalProvenanceString(contextValue, "storedGraphSHA256") ||
		rootFrame == "" || finalProvenanceString(terminal, "rootFrameId") != rootFrame ||
		finalProvenanceString(terminal, "outcome") != "COMPLETED" || !completeNativeNull(terminal, "error") ||
		!finalProvenanceBool(terminal, "cancelled", false) || !nativeOkay || endNative < startUp || endNative > endUp ||
		!reflect.DeepEqual(terminal["nativeTraceOriginal"], exportedRaw["nativeTrace"]) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_GENUINE_ENGINE_CLOSURE")
	}
	registry := map[string]any(nil)
	if observed.Kind == "dedicated53" {
		registry = finalProvenanceObject(observed.Export, "registry")
		if !reflect.DeepEqual(evidence["workflowRegistry"], registry) || !reflect.DeepEqual(begin["workflowRegistry"], registry) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_D53_RUNTIME_ENGINE_REGISTRY")
		}
		workflows := finalProvenanceObject(observed.Export, "workflowOriginals")
		sourceWorkflows := finalProvenanceObject(evidence, "workflowOriginals")
		stored := finalProvenanceObject(terminal, "storedActionsOriginals")
		if len(workflows) != len(signing.Workflows) || len(sourceWorkflows) != len(workflows) || len(stored) != len(workflows) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_D53_RUNTIME_ALL_WORKFLOW_ORIGINALS")
		}
		for role := range signing.Workflows {
			row := finalProvenanceObject(workflows, role)
			source := finalProvenanceObject(sourceWorkflows, role)
			keys := []string{"unsignedArtifact", "signedArtifact", "storedActionsPlist", "libraryRowBefore", "libraryRowAfter", "libraryBlobBefore", "libraryBlobAfter"}
			if !completeNativeKeys(row, keys...) || !completeNativeKeys(source, keys...) || !reflect.DeepEqual(stored[role], row["storedActionsPlist"]) {
				return nil, fmt.Errorf("COMPLETE_NATIVE_D53_RUNTIME_WORKFLOW_ORIGINAL_SET")
			}
			for key, value := range row {
				pin, err := r.exported(value)
				if err != nil {
					return nil, err
				}
				local, err := completeNativeOriginalObject(source[key])
				if err != nil {
					return nil, err
				}
				if err := completeNativeCaseLocalOriginal(r, local.Path, source[key], pin); err != nil {
					return nil, err
				}
			}
			if _, err := r.bindExported(engine+"/stored-actions-"+role+".original.plist", row["storedActionsPlist"]); err != nil {
				return nil, err
			}
		}
	} else {
		if !reflect.DeepEqual(terminal["storedActionsOriginal"], exportedRaw["storedActionsPlist"]) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_ENGINE_STORED_ACTIONS")
		}
		if _, err := r.bindExported(engine+"/stored-actions.original.plist", exportedRaw["storedActionsPlist"]); err != nil {
			return nil, err
		}
	}
	cleanupPin, err := r.physical(engine + "/engine-cleanup.original.json")
	if err != nil {
		return nil, err
	}
	if err := completeNativeCaseLocalOriginal(r, "native-engine-"+nonce+"/engine-cleanup.original.json",
		evidence["nativeObserverCleanup"], cleanupPin); err != nil {
		return nil, err
	}
	cleanup, err := archive.object(cleanupPin)
	if err != nil {
		return nil, err
	}
	rows, rowsOkay := cleanup["frames"].([]any)
	errors, errorsOkay := cleanup["errors"].([]any)
	if finalProvenanceString(cleanup, "schema") != "cherri-native-stored-engine-cleanup/1" ||
		finalProvenanceString(cleanup, "runNonce") != nonce || !finalProvenanceBool(cleanup, "complete", true) ||
		!errorsOkay || len(errors) != 0 || !rowsOkay || int64(len(rows)) != frames {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_NATIVE_OBSERVER_RESTORATION")
	}
	ids := map[string]bool{}
	for _, value := range rows {
		row, okay := value.(map[string]any)
		id := finalProvenanceString(row, "frameId")
		faults, fOkay := row["errors"].([]any)
		if !okay || id == "" || ids[id] || !fOkay || len(faults) != 0 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_ALL_OBSERVERS_RESTORED")
		}
		ids[id] = true
	}
	if !ids[rootFrame] {
		return nil, fmt.Errorf("COMPLETE_NATIVE_RUNTIME_ROOT_OBSERVER_RESTORED")
	}
	return &completeNativeRuntimeObservation{contextValue, dispatch, pins, registry, cleanupPin, started, finished, frames, actions}, ctx.Err()
}
