package main

import (
	"bytes"
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// The final context selects actual provider originals and the complete original
// artifact. Neither a native export nor a successful intake summary can choose
// its own run, job, artifact, command or source authority.
type completeNativeGoAcquisitionSelection struct {
	Artifact              string                         `json:"artifact"`
	Checkout              ciCheckoutObservation          `json:"checkout"`
	ProcessStep           int64                          `json:"processStep"`
	ProcessStepName       string                         `json:"processStepName"`
	IntakeOriginalID      string                         `json:"intakeOriginalId"`
	IntakeOriginal        completeNativeOriginal         `json:"intakeOriginal"`
	ArtifactMembers       map[string]finalProvenanceFile `json:"artifactMembers"`
	WorkflowOriginal      completeNativeOriginal         `json:"workflowOriginal"`
	DriverPath            string                         `json:"driverPath"`
	DriverOriginal        completeNativeOriginal         `json:"driverOriginal"`
	ProcessHelperPath     string                         `json:"processHelperPath"`
	ProcessHelperOriginal completeNativeOriginal         `json:"processHelperOriginal"`
}
type completeNativeGoAcquisitionObservation struct {
	Selection         completeNativeGoAcquisitionSelection
	Artifact          *completeNativeArchive
	Acquisition       map[string]any
	StepStarted       time.Time
	StepFinished      time.Time
	ProviderOriginals map[string]finalProvenanceFile
	ControllerSource  *completeNativeSourceAuthority
	CompilerSource    *completeNativeSourceAuthority
}
type completeNativeGoProducerSelection struct {
	Acquisition string                           `json:"acquisition"`
	Command     completeNativeGoCommandSelection `json:"command"`
	// Exact member names in the original GitHub artifact. Command originals use
	// separate paths in the acquired native bundle; their bytes must be identical.
	ArtifactPaths map[string]string `json:"artifactPaths"`
}
type completeNativeGoProducerObservation struct {
	Acquisition *completeNativeGoAcquisitionObservation
	Process     *completeNativeGoProcessObservation
	Binding     map[string]any
	Record      map[string]any
}

func completeNativeExternalOriginal(in *finalProvenanceInputs, id string, limit int64) ([]byte, error) {
	pin, okay := in.Expected.Files[id]
	name, located := in.Manifest.Files[id]
	if id == "" || !okay || !located || pin.Bytes < 0 || pin.Bytes > limit {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_EXTERNAL_FILE")
	}
	return completeNativeReadPinned(name, pin, limit)
}

func completeNativeAuthenticateGoAcquisition(ctx context.Context, in *finalProvenanceInputs,
	bundle *completeNativeArchive, controller, compiler *completeNativeSourceAuthority,
	selection completeNativeGoAcquisitionSelection) (*completeNativeGoAcquisitionObservation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	artifact, found := in.Expected.Artifacts[selection.Artifact]
	run, hasRun := in.Expected.Runs[artifact.Run]
	artifactPin, hasPin := in.Expected.Files[artifact.File]
	artifactPath, hasPath := in.Manifest.Files[artifact.File]
	current, currentExists := in.Expected.Sources["implementation"]
	if controller == nil || compiler == nil || !currentExists ||
		!reflect.DeepEqual(compiler.Source, current) ||
		controller.Source.Repository != compiler.Source.Repository ||
		!found || !hasRun || !hasPin || !hasPath ||
		artifact.Availability != "github" ||
		artifact.Historical != (controller.Source.SHA != compiler.Source.SHA) ||
		run.Historical != artifact.Historical ||
		artifact.SourceSHA != controller.Source.SHA || run.SourceSHA != controller.Source.SHA ||
		run.Repository != controller.Source.Repository || run.Repository != "davidpovarsky/cherri" ||
		artifact.Role != "implementation" || artifact.ID <= 0 || artifact.Name == "" ||
		run.ID <= 0 || run.Attempt <= 0 || run.WorkflowID <= 0 ||
		run.Status != "completed" || run.Conclusion != "success" ||
		run.Event == "" || !strings.HasPrefix(run.WorkflowPath, ".github/workflows/") ||
		!completeNativePath(run.WorkflowPath) ||
		selection.Checkout.Run != artifact.Run || selection.ProcessStep <= selection.Checkout.CheckoutStep ||
		selection.ProcessStepName == "" || selection.DriverPath == "" ||
		!completeNativePath(selection.ProcessHelperPath) ||
		!strings.HasPrefix(selection.ProcessHelperPath, "tools/ci/") ||
		!strings.HasSuffix(selection.ProcessHelperPath, "/owned_source_process.py") {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_FINAL_PROVIDER_SELECTION")
	}
	raw := map[string][]byte{}
	for _, id := range []string{run.Original, artifact.Metadata, selection.Checkout.JobsFile,
		selection.Checkout.LogFile, selection.IntakeOriginalID} {
		if _, present := raw[id]; present {
			continue
		}
		body, err := completeNativeExternalOriginal(in, id, 64*1024*1024)
		if err != nil {
			return nil, err
		}
		raw[id] = body
	}
	runObject, err := decodeNativeEncodingObject(raw[run.Original])
	if err != nil {
		return nil, err
	}
	rid, ridOK := finalProvenanceNumber(runObject, "id")
	attempt, attemptOK := finalProvenanceNumber(runObject, "run_attempt")
	workflow, workflowOK := finalProvenanceNumber(runObject, "workflow_id")
	if !ridOK || rid != run.ID || !attemptOK || attempt != int64(run.Attempt) ||
		!workflowOK || workflow != run.WorkflowID ||
		finalProvenanceString(runObject, "head_sha") != run.SourceSHA ||
		finalProvenanceString(finalProvenanceObject(runObject, "repository"), "full_name") != run.Repository ||
		finalProvenanceString(runObject, "path") != run.WorkflowPath ||
		finalProvenanceString(runObject, "event") != run.Event ||
		finalProvenanceString(runObject, "status") != "completed" ||
		finalProvenanceString(runObject, "conclusion") != "success" ||
		finalProvenanceString(runObject, "html_url") != "https://github.com/"+run.Repository+"/actions/runs/"+strconv.FormatInt(run.ID, 10) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_ORIGINAL_RUN")
	}
	start, end, err := ciIdentityTimeRange(finalProvenanceString(runObject, "run_started_at"),
		finalProvenanceString(runObject, "updated_at"))
	if err != nil {
		return nil, err
	}
	metadata, err := decodeNativeEncodingObject(raw[artifact.Metadata])
	if err != nil {
		return nil, err
	}
	rows := finalProvenanceArray(metadata, "artifacts")
	if _, list := metadata["artifacts"]; !list {
		rows = []any{metadata}
	}
	if len(rows) == 0 || len(rows) > 100 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_ARTIFACT_METADATA_BOUND")
	}
	var selected map[string]any
	for _, value := range rows {
		row, okay := value.(map[string]any)
		if !okay {
			return nil, fmt.Errorf("COMPLETE_NATIVE_GO_ARTIFACT_ROW")
		}
		id, okay := finalProvenanceNumber(row, "id")
		if okay && id == artifact.ID {
			if selected != nil {
				return nil, fmt.Errorf("COMPLETE_NATIVE_GO_DUPLICATE_ARTIFACT")
			}
			selected = row
		}
	}
	n, nOK := finalProvenanceNumber(selected, "size_in_bytes")
	wr := finalProvenanceObject(selected, "workflow_run")
	wrID, wrOK := finalProvenanceNumber(wr, "id")
	created, createdErr := finalProvenanceTime(finalProvenanceString(selected, "created_at"))
	api := "https://api.github.com/repos/" + run.Repository + "/actions/artifacts/" + strconv.FormatInt(artifact.ID, 10)
	if selected == nil || !nOK || n != artifactPin.Bytes || !wrOK || wrID != run.ID ||
		finalProvenanceString(wr, "head_sha") != run.SourceSHA ||
		finalProvenanceString(selected, "name") != artifact.Name ||
		!finalProvenanceBool(selected, "expired", false) ||
		finalProvenanceString(selected, "url") != api ||
		finalProvenanceString(selected, "archive_download_url") != api+"/zip" ||
		artifact.URL != "https://github.com/"+run.Repository+"/actions/runs/"+strconv.FormatInt(run.ID, 10)+"/artifacts/"+strconv.FormatInt(artifact.ID, 10) ||
		finalProvenanceString(selected, "digest") != "sha256:"+artifactPin.SHA256 ||
		createdErr != nil || created.Before(start) || !created.Before(end) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_ORIGINAL_ARTIFACT_ATTEMPT_AND_DIGEST")
	}
	// Existing CI identity parsing authenticates the complete actual jobs list,
	// exact controller checkout, selected run attempt and original timestamped
	// checkout log. The tested compiler can be a separately materialized source;
	// its complete independently authenticated map is joined by GoProcess.
	jobsOriginal, err := decodeNativeEncodingObject(raw[selection.Checkout.JobsFile])
	if err != nil {
		return nil, err
	}
	fresh := *in
	fresh.JSON = map[string]map[string]any{selection.Checkout.JobsFile: jobsOriginal}
	fresh.Bytes = map[string][]byte{selection.Checkout.JobsFile: raw[selection.Checkout.JobsFile]}
	job, checkout, err := ciIdentityJob(&fresh, selection.Checkout)
	if err != nil {
		return nil, err
	}
	if finalProvenanceString(job, "conclusion") != "success" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_JOB_NOT_SUCCESSFUL")
	}
	if _, err := ciIdentityCheckoutSHA(raw[selection.Checkout.LogFile],
		finalProvenanceString(checkout, "started_at"), finalProvenanceString(checkout, "completed_at"),
		controller.Source.SHA); err != nil {
		return nil, err
	}
	var step map[string]any
	numbers := map[int64]bool{}
	for _, value := range finalProvenanceArray(job, "steps") {
		row, okay := value.(map[string]any)
		number, numberOK := finalProvenanceNumber(row, "number")
		if !okay || !numberOK || number <= 0 || numbers[number] {
			return nil, fmt.Errorf("COMPLETE_NATIVE_GO_STEP_INVENTORY")
		}
		numbers[number] = true
		if number == selection.ProcessStep {
			step = row
		}
	}
	if step == nil || finalProvenanceString(step, "name") != selection.ProcessStepName ||
		finalProvenanceString(step, "status") != "completed" || finalProvenanceString(step, "conclusion") != "success" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_ORIGINAL_PROCESS_STEP")
	}
	stepStart, stepEnd, err := ciIdentityTimeRange(finalProvenanceString(step, "started_at"),
		finalProvenanceString(step, "completed_at"))
	if err != nil {
		return nil, err
	}
	if stepStart.Before(start) || stepEnd.After(end) || created.Before(stepEnd) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_PROVIDER_INTERVAL")
	}
	// Require original log content in the actual selected step. A successful job
	// label, unrelated step log, or a detached process JSON is not a substitute.
	logRows := 0
	for _, line := range strings.Split(string(raw[selection.Checkout.LogFile]), "\n") {
		at, text, okay := ciIdentityRunnerLine(line)
		if okay && !at.Before(stepStart) && at.Before(stepEnd) && text != "" {
			logRows++
		}
	}
	if logRows == 0 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_STEP_ORIGINAL_LOG")
	}
	intake, err := bundle.original(selection.IntakeOriginal)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(intake, raw[selection.IntakeOriginalID]) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_INDEPENDENT_INTAKE_BYTES")
	}
	if _, err := decodeNativeEncodingObject(intake); err != nil {
		return nil, err
	}
	for _, item := range []struct {
		path string
		pin  completeNativeOriginal
	}{
		{run.WorkflowPath, selection.WorkflowOriginal},
		{selection.DriverPath, selection.DriverOriginal},
		{selection.ProcessHelperPath, selection.ProcessHelperOriginal},
	} {
		if _, err := completeNativeSourceFile(bundle, controller, item.path, item.pin); err != nil {
			return nil, err
		}
	}
	if selection.ProcessHelperOriginal.Bytes != 13465 ||
		selection.ProcessHelperOriginal.SHA256 != "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85" {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_UNCHANGED_PROCESS_HELPER")
	}
	original, err := completeNativeReadArchive(ctx, artifactPath, artifactPin, selection.ArtifactMembers)
	if err != nil {
		return nil, err
	}
	providerPins := map[string]finalProvenanceFile{}
	for id, body := range raw {
		after, err := completeNativeExternalOriginal(in, id, 64*1024*1024)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(body, after) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_GO_PROVIDER_CHANGED")
		}
		providerPins[id] = in.Expected.Files[id]
	}
	acquisition := map[string]any{"kind": "github-actions-original-producer/1", "repository": run.Repository,
		"controllerCommitSha": run.SourceSHA, "runId": run.ID, "attempt": run.Attempt,
		"workflowPath": run.WorkflowPath, "jobId": selection.Checkout.JobID, "artifactId": artifact.ID,
		"originalIntakeSHA256": selection.IntakeOriginal.SHA256}
	return &completeNativeGoAcquisitionObservation{
		Selection: selection, Artifact: original, Acquisition: acquisition, StepStarted: stepStart,
		StepFinished: stepEnd, ProviderOriginals: providerPins,
		ControllerSource: controller, CompilerSource: compiler,
	}, ctx.Err()
}

func completeNativeAuthenticateGoProducer(ctx context.Context, bundle *completeNativeArchive,
	source *completeNativeSourceAuthority, acquisition *completeNativeGoAcquisitionObservation,
	selection completeNativeGoProducerSelection) (*completeNativeGoProducerObservation, error) {
	if acquisition == nil || acquisition.Artifact == nil || acquisition.ControllerSource == nil ||
		acquisition.CompilerSource == nil || source == nil ||
		!reflect.DeepEqual(source.Source, acquisition.CompilerSource.Source) ||
		source.Inventory != acquisition.CompilerSource.Inventory ||
		source.TreeOriginal != acquisition.CompilerSource.TreeOriginal ||
		len(selection.ArtifactPaths) != 6 || len(selection.Command.Originals) != 6 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_ACQUIRED_ORIGINALS")
	}
	seen := map[string]bool{}
	for _, key := range []string{"command", "process", "stdout", "stderr", "sourceBefore", "sourceAfter"} {
		name, present := selection.ArtifactPaths[key]
		pin, hasPin := acquisition.Artifact.Members[name]
		selected, hasSelected := selection.Command.Originals[key]
		// Identical before/after snapshots may be separately named originals. Each
		// declared channel still selects one exact member; stdout cannot impersonate
		// either journal or a source snapshot.
		if !present || !hasPin || !hasSelected || seen[name] || !completeNativePath(name) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_GO_ORIGINAL_MEMBER_SET")
		}
		seen[name] = true
		body, err := acquisition.Artifact.original(completeNativeOriginal{name, pin.Bytes, pin.SHA256})
		if err != nil {
			return nil, err
		}
		acquired, err := bundle.original(selected)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(body, acquired) {
			return nil, fmt.Errorf("COMPLETE_NATIVE_GO_ORIGINAL_MEMBER_REBOUND")
		}
	}
	observed, err := completeNativeGoProcess(ctx, bundle, selection.Command, source,
		acquisition.StepStarted, acquisition.StepFinished)
	if err != nil {
		return nil, err
	}
	originals := map[string]any{}
	for key, pin := range selection.Command.Originals {
		originals[key] = map[string]any{"path": pin.Path, "bytes": pin.Bytes, "sha256": pin.SHA256}
	}
	binding := map[string]any{"acquisition": acquisition.Acquisition, "argv": selection.Command.Argv,
		"commandSeconds": selection.Command.CommandSeconds, "processSchema": "owned-source-process-4672474/1",
		"sourceSnapshotSchema": selection.Command.SourceSnapshotSchema, "originals": originals}
	record := map[string]any{"acquisition": acquisition.Acquisition, "originals": originals}
	if err := acquisition.Artifact.recheck(ctx); err != nil {
		return nil, err
	}
	return &completeNativeGoProducerObservation{Acquisition: acquisition, Process: observed, Binding: binding, Record: record}, ctx.Err()
}

// JSON object equality crosses a decoded originals boundary. Compare canonical
// JSON bytes so Go ints and json.Number encode the same actual JSON number.
func completeNativeJSONEqual(a, b any) bool {
	left, e1 := completeNativeCanonicalASCIIJSON(a)
	right, e2 := completeNativeCanonicalASCIIJSON(b)
	return e1 == nil && e2 == nil && bytes.Equal(left, right)
}

func completeNativeGoSourceContext(bundle *completeNativeArchive,
	authority *completeNativeSourceAuthority, receipt completeNativeOriginal) (map[string]any, error) {
	if authority == nil || receipt.Bytes != authority.Inventory.Bytes || receipt.SHA256 != authority.Inventory.SHA256 {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_INDEPENDENT_SOURCE_RECEIPT")
	}
	body, err := bundle.original(receipt)
	if err != nil {
		return nil, err
	}
	value, err := decodeNativeEncodingObject(body)
	if err != nil {
		return nil, err
	}
	if !completeNativeKeys(value, "schema", "repository", "commit", "tree", "files") ||
		finalProvenanceString(value, "schema") != "cherri-complete-native-source-authority/1" ||
		finalProvenanceString(value, "repository") != authority.Source.Repository ||
		finalProvenanceString(value, "commit") != authority.Source.SHA ||
		finalProvenanceString(value, "tree") != authority.Source.Tree ||
		!completeNativeJSONEqual(value["files"], authority.Files) {
		return nil, fmt.Errorf("COMPLETE_NATIVE_GO_SOURCE_RECEIPT_IDENTITY")
	}
	return map[string]any{"commitSha": authority.Source.SHA, "treeSha": authority.Source.Tree,
		"sourceReceiptSHA256": receipt.SHA256}, nil
}
