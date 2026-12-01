package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"sort"
	"strings"
	"testing"
	"time"
)

// These provider/source/artifact fixtures are entirely synthetic. The sole real
// controller payload below is the byte-exact inert 467 source, never imported
// or executed. No network, Git, Go subprocess, signing or native action occurs.
// C is the actually checked-out controller; S is the separately authenticated
// compiler materialization. A synthetic checkout of S is never invented.
type completeNativeGoAcquisitionTestFixture struct {
	inputs               *finalProvenanceInputs
	external             string
	bundle               *completeNativeArchive
	bodies               map[string][]byte
	controller, compiler *completeNativeSourceAuthority
	selection            completeNativeGoAcquisitionSelection
	producer             completeNativeGoProducerSelection
	artifactPath         string
	artifactPin          finalProvenanceFile
	artifactBodies       map[string][]byte
}

func completeNativeGoAcquisitionTestNew(t *testing.T, mode string) *completeNativeGoAcquisitionTestFixture {
	t.Helper()
	const workflowPath = ".github/workflows/synthetic-native-originals.yml"
	const driverPath = "tools/ci/cache_focused/run.py"
	const helperPath = "tools/ci/cache_focused/owned_source_process.py"
	helper := []byte(completeNativeGoAcquisitionTestHelper467)
	if len(helper) != 13465 || finalProvenanceDigest(helper) != "4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85" {
		t.Fatal("inert complete original467 source changed")
	}
	if mode == "helper_changed" {
		helper = append(append([]byte{}, helper...), '\n')
	}
	workflow := []byte("name: Synthetic acquisition control only\non: create\njobs:\n  fixture:\n    steps:\n      - uses: actions/checkout@v6\n      - run: python3 tools/ci/cache_focused/run.py\n")
	driver := []byte("# Synthetic source-bound driver; never executed by these controls.\n")
	compilerBodies := map[string][]byte{
		"go.mod":                  []byte("module example.invalid/synthetic-acquisition\n\ngo 1.24\n"),
		"main.go":                 []byte("package main\n// source fixture only\n"),
		"tools/selected-model.py": []byte("# source fixture only\n"),
	}
	compiler := completeNativeBuildTestAuthority(t, strings.Repeat("a", 40), compilerBodies)
	controllerBodies := map[string][]byte{}
	for name, body := range compilerBodies {
		controllerBodies[name] = append([]byte{}, body...)
	}
	controllerBodies[workflowPath], controllerBodies[driverPath], controllerBodies[helperPath] = workflow, driver, helper
	controller := completeNativeBuildTestAuthority(t, strings.Repeat("c", 40), controllerBodies)
	if mode == "same_source" {
		compiler = controller
	}

	// Independently construct the real hosted snapshot representation, whose
	// blob/mode fields differ from the external authority's gitBlob/Git mode.
	hostedFiles := map[string]any{}
	for name, value := range compiler.Files {
		row := value.(map[string]any)
		if row["mode"] != "100644" {
			t.Fatal("this fixture selects regular nonexecutable source")
		}
		hostedFiles[name] = map[string]any{"bytes": row["bytes"], "sha256": row["sha256"], "blob": row["gitBlob"], "mode": 420}
	}
	snapshot := completeNativeTestJSON(t, map[string]any{"source": compiler.Source.SHA, "tree": compiler.Source.Tree, "files": hostedFiles})
	lower := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	stamp := func(seconds int) string {
		return lower.Add(time.Duration(seconds) * time.Second).Format(time.RFC3339Nano)
	}
	argv := []string{"/opt/hostedtoolcache/go/1.24.13/arm64/bin/go", "test", "-json", "-count=1", "-timeout=3m", "-run", "^TestSyntheticAcquisitionOnly$", "."}
	command := completeNativeGoCommandSelection{
		Argv: argv, CommandSeconds: 600, WholeSeconds: 900,
		Name: "012-synthetic-go-originals", SourceSnapshotSchema: "hosted-source-tree-files",
		Originals: map[string]completeNativeOriginal{},
	}
	absent := func() map[string]any {
		return map[string]any{"state": "ABSENT", "kernelGroupExists": false, "live": false, "members": []any{}}
	}
	stdout, stderr := []byte("{\"Action\":\"pass\",\"Test\":\"synthetic_acquisition_only\"}\n"), []byte{}
	start := map[string]any{
		"argv": argv, "cancelled": false, "commandSeconds": 600, "effectiveCommandSeconds": 600.000002, "error": nil, "exitCode": nil,
		"name": command.Name, "ownershipVerified": true, "pgid": 7601, "pid": 7601, "sid": 7601, "startedAt": stamp(20),
		"status": "FAILED", "timedOut": false, "wholeOwnerSeconds": 900,
	}
	process := map[string]any{
		"argv": argv, "cancelSignal": nil, "cancelled": false, "commandSeconds": 600, "effectiveCommandSeconds": 600.000002,
		"elapsedSeconds": 1.5, "error": nil, "exitCode": 0, "finishedAt": stamp(22), "groupAtParentExit": absent(),
		"name": command.Name, "ownerElapsedSeconds": 31.5, "pgid": 7601, "pid": 7601, "sid": 7601, "startedAt": stamp(20),
		"status": "PASS", "timedOut": false, "wholeDeadlineExceeded": false, "wholeOwnerSeconds": 900,
		"cleanup": map[string]any{"after": absent(), "before": absent(), "errors": []any{}, "signals": []any{},
			"groupSignalAuthorized": true, "noLiveGroupMembers": true, "parentReaped": true},
		"stdout": map[string]any{"bytes": len(stdout), "complete": true, "sha256": finalProvenanceDigest(stdout)},
		"stderr": map[string]any{"bytes": 0, "complete": true, "sha256": finalProvenanceDigest(stderr)},
	}
	channels := map[string][]byte{"command": completeNativeTestJSON(t, start), "process": completeNativeTestJSON(t, process),
		"stdout": stdout, "stderr": stderr, "sourceBefore": snapshot, "sourceAfter": append([]byte{}, snapshot...)}
	bodies, artifactBodies := map[string][]byte{}, map[string][]byte{}
	artifactPaths := map[string]string{}
	for _, name := range []string{"command", "process", "stdout", "stderr", "sourceBefore", "sourceAfter"} {
		body := channels[name]
		command.Originals[name] = completeNativeBuildTestPut(bodies, "acquired/"+name+".original", body)
		artifactPaths[name] = "actual-run/" + name + ".original"
		artifactBodies[artifactPaths[name]] = append([]byte{}, body...)
	}
	// An independently selected seventh artifact member proves full membership
	// is checked, rather than merely checking the six later producer channels.
	artifactBodies["actual-run/inventory-note.original"] = []byte("synthetic complete archive member\n")
	members := []completeNativeTestMember{}
	names := []string{}
	for name := range artifactBodies {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		members = append(members, completeNativeTestMember{name, artifactBodies[name], 0600})
	}
	artifactPath, artifactPin, artifactMembers := completeNativeTestArchive(t, members)
	intakeBody := completeNativeTestJSON(t, map[string]any{"schema": "synthetic-independent-custody-only/1", "acceptedOriginals": true, "formalAcceptanceGranted": false})
	intakePin := completeNativeBuildTestPut(bodies, "original-intake/result.original.json", intakeBody)
	workflowPin := completeNativeBuildTestPut(bodies, "controller-originals/workflow.yml", workflow)
	driverPin := completeNativeBuildTestPut(bodies, "controller-originals/run.py", driver)
	helperPin := completeNativeBuildTestPut(bodies, "controller-originals/owned_source_process.py", helper)
	sourceReceipt := completeNativeTestJSON(t, map[string]any{"schema": "cherri-complete-native-source-authority/1",
		"repository": compiler.Source.Repository, "commit": compiler.Source.SHA, "tree": compiler.Source.Tree, "files": compiler.Files})
	completeNativeBuildTestPut(bodies, "source-authority.original.json", sourceReceipt)

	in, external := ciTestInputs(t)
	in.Expected.Sources["implementation"] = compiler.Source
	in.Expected.Runs["producer"] = finalProvenanceRun{
		Original: "run", Repository: "davidpovarsky/cherri", ID: 71001, Attempt: 1, WorkflowID: 71002,
		WorkflowPath: workflowPath, Event: "create", SourceSHA: controller.Source.SHA, Status: "completed", Conclusion: "success",
		Historical: controller.Source.SHA != compiler.Source.SHA,
	}
	in.Expected.Artifacts["native-originals"] = finalProvenanceArtifact{
		File: "artifact", Role: "implementation", SourceSHA: controller.Source.SHA, Historical: controller.Source.SHA != compiler.Source.SHA,
		Availability: "github", Run: "producer", Metadata: "artifact-metadata", ID: 71004, Name: "synthetic-native-originals",
		URL: "https://github.com/davidpovarsky/cherri/actions/runs/71001/artifacts/71004",
	}
	in.Expected.Files["artifact"], in.Manifest.Files["artifact"] = artifactPin, artifactPath
	run := map[string]any{
		"id": 71001, "run_attempt": 1, "workflow_id": 71002, "head_sha": controller.Source.SHA,
		"repository": map[string]any{"full_name": "davidpovarsky/cherri"}, "path": workflowPath,
		"event": "create", "status": "completed", "conclusion": "success",
		"html_url": "https://github.com/davidpovarsky/cherri/actions/runs/71001", "run_started_at": stamp(0), "updated_at": stamp(100),
	}
	metadata := map[string]any{
		"id": 71004, "size_in_bytes": artifactPin.Bytes, "name": "synthetic-native-originals", "expired": false,
		"workflow_run":         map[string]any{"id": 71001, "head_sha": controller.Source.SHA},
		"url":                  "https://api.github.com/repos/davidpovarsky/cherri/actions/artifacts/71004",
		"archive_download_url": "https://api.github.com/repos/davidpovarsky/cherri/actions/artifacts/71004/zip",
		"digest":               "sha256:" + artifactPin.SHA256, "created_at": stamp(80),
	}
	checkout := map[string]any{"number": 1, "name": "Check out exact controller", "status": "completed", "conclusion": "success", "started_at": stamp(1), "completed_at": stamp(5)}
	step := map[string]any{"number": 2, "name": "Compile and run selected originals", "status": "completed", "conclusion": "success", "started_at": stamp(10), "completed_at": stamp(60)}
	job := map[string]any{"id": 71003, "run_id": 71001, "run_attempt": 1, "head_sha": controller.Source.SHA, "name": "native-originals",
		"status": "completed", "conclusion": "success", "steps": []any{checkout, step}}
	jobs := map[string]any{"total_count": 1, "jobs": []any{job}}
	log := []byte(stamp(2) + " [command]/usr/bin/git log -1 --format=%H\n" + stamp(3) + " " + controller.Source.SHA + "\n" +
		stamp(20) + " original source-bound producer started\n" + stamp(50) + " original source-bound producer finished\n")
	ciTestObject(t, in, external, "run", run)
	ciTestObject(t, in, external, "artifact-metadata", metadata)
	ciTestObject(t, in, external, "jobs", jobs)
	ciTestPut(t, in, external, "log", log)
	ciTestPut(t, in, external, "intake", intakeBody)
	selected := completeNativeGoAcquisitionSelection{
		Artifact: "native-originals",
		Checkout: ciCheckoutObservation{Run: "producer", JobsFile: "jobs", JobID: 71003, JobName: "native-originals",
			LogFile: "log", CheckoutStep: 1, CheckoutName: "Check out exact controller"},
		ProcessStep: 2, ProcessStepName: "Compile and run selected originals", IntakeOriginalID: "intake", IntakeOriginal: intakePin,
		ArtifactMembers: artifactMembers, WorkflowOriginal: workflowPin, DriverPath: driverPath, DriverOriginal: driverPin,
		ProcessHelperPath: helperPath, ProcessHelperOriginal: helperPin,
	}
	return &completeNativeGoAcquisitionTestFixture{
		inputs: in, external: external, bundle: completeNativeCaseTestArchive(t, bodies), bodies: bodies, controller: controller, compiler: compiler,
		selection: selected, producer: completeNativeGoProducerSelection{Acquisition: "synthetic-go-acquisition", Command: command, ArtifactPaths: artifactPaths},
		artifactPath: artifactPath, artifactPin: artifactPin, artifactBodies: artifactBodies,
	}
}

func (f *completeNativeGoAcquisitionTestFixture) object(t *testing.T, id string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(f.inputs.Manifest.Files[id])
	if err != nil {
		t.Fatal(err)
	}
	value, err := decodeNativeEncodingObject(raw)
	if err != nil {
		t.Fatal(err)
	}
	return value
}
func (f *completeNativeGoAcquisitionTestFixture) change(t *testing.T, id string, mutate func(map[string]any)) {
	t.Helper()
	value := f.object(t, id)
	mutate(value)
	ciTestObject(t, f.inputs, f.external, id, value)
}
func (f *completeNativeGoAcquisitionTestFixture) job(t *testing.T, mutate func(map[string]any)) {
	t.Helper()
	f.change(t, "jobs", func(v map[string]any) { mutate(v["jobs"].([]any)[0].(map[string]any)) })
}
func (f *completeNativeGoAcquisitionTestFixture) step(t *testing.T, index int, mutate func(map[string]any)) {
	t.Helper()
	f.job(t, func(v map[string]any) { mutate(v["steps"].([]any)[index].(map[string]any)) })
}
func (f *completeNativeGoAcquisitionTestFixture) acquire(ctx context.Context) (*completeNativeGoAcquisitionObservation, error) {
	return completeNativeAuthenticateGoAcquisition(ctx, f.inputs, f.bundle, f.controller, f.compiler, f.selection)
}
func (f *completeNativeGoAcquisitionTestFixture) resealBundle(t *testing.T) {
	t.Helper()
	f.bundle = completeNativeCaseTestArchive(t, f.bodies)
}
func completeNativeGoAcquisitionTestReject(t *testing.T, f *completeNativeGoAcquisitionTestFixture, code string) {
	t.Helper()
	got, err := f.acquire(context.Background())
	if err == nil || got != nil || code != "" && !strings.Contains(err.Error(), code) {
		t.Fatalf("changed independent authority accepted or wrong causal boundary: got=%v err=%v want=%s", got, err, code)
	}
}

func TestCompleteNativeGoAcquisitionControllerAndCompiler(t *testing.T) {
	for _, mode := range []string{"distinct_source", "same_source"} {
		t.Run(mode, func(t *testing.T) {
			f := completeNativeGoAcquisitionTestNew(t, mode)
			got, err := f.acquire(context.Background())
			if err != nil {
				t.Fatal("coherent independent provider/source fixture", err)
			}
			if got.ControllerSource != f.controller || got.CompilerSource != f.compiler || got.Acquisition["controllerCommitSha"] != f.controller.Source.SHA ||
				len(got.ProviderOriginals) != 5 || len(got.Artifact.Members) != 7 || got.Selection.Checkout != f.selection.Checkout {
				t.Fatal("provider C and tested S identity or complete originals lost")
			}
			producer, err := completeNativeAuthenticateGoProducer(context.Background(), f.bundle, f.compiler, got, f.producer)
			if err != nil || producer.Process.Before["source"] != f.compiler.Source.SHA ||
				producer.Process.Record["pid"] == nil {
				t.Fatal("genuine-shaped materialized S was not joined", err)
			}
			if mode == "distinct_source" && (f.compiler.Source.SHA == f.controller.Source.SHA || producer.Process.Before["source"] == got.Acquisition["controllerCommitSha"]) {
				t.Fatal("controller incorrectly relabelled as tested source")
			}
		})
	}
	cases := []string{"nil_controller", "nil_compiler", "expected_implementation_changed", "foreign_controller_repo", "artifact_role", "artifact_local",
		"artifact_source_is_compiler", "run_source_is_compiler", "historical_false_for_distinct", "run_historical_disagrees",
		"historical_true_for_same", "wrong_run_selection", "process_before_checkout", "zero_process_step", "empty_driver_path",
		"unsafe_helper_path", "absent_controller_helper", "helper_changed"}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			mode := "distinct_source"
			if name == "historical_true_for_same" {
				mode = "same_source"
			}
			if name == "helper_changed" {
				mode = name
			}
			f := completeNativeGoAcquisitionTestNew(t, mode)
			code := "FINAL_PROVIDER_SELECTION"
			artifact := f.inputs.Expected.Artifacts["native-originals"]
			run := f.inputs.Expected.Runs["producer"]
			switch name {
			case "nil_controller":
				f.controller = nil
			case "nil_compiler":
				f.compiler = nil
			case "expected_implementation_changed":
				s := f.inputs.Expected.Sources["implementation"]
				s.SHA = strings.Repeat("b", 40)
				f.inputs.Expected.Sources["implementation"] = s
			case "foreign_controller_repo":
				copy := *f.controller
				copy.Source.Repository = "unrelated/repository"
				f.controller = &copy
			case "artifact_role":
				artifact.Role = "docs"
			case "artifact_local":
				artifact.Availability = "local"
			case "artifact_source_is_compiler":
				artifact.SourceSHA = f.compiler.Source.SHA
			case "run_source_is_compiler":
				run.SourceSHA = f.compiler.Source.SHA
			case "historical_false_for_distinct":
				artifact.Historical = false
				run.Historical = false
			case "run_historical_disagrees":
				run.Historical = false
			case "historical_true_for_same":
				artifact.Historical = true
				run.Historical = true
			case "wrong_run_selection":
				f.selection.Checkout.Run = "unselected-run"
			case "process_before_checkout":
				f.selection.ProcessStep = 1
			case "zero_process_step":
				f.selection.ProcessStep = 0
			case "empty_driver_path":
				f.selection.DriverPath = ""
			case "unsafe_helper_path":
				f.selection.ProcessHelperPath = "../owned_source_process.py"
				code = ""
			case "absent_controller_helper":
				f.selection.ProcessHelperPath = "tools/ci/distinct_functions/owned_source_process.py"
				code = ""
			case "helper_changed":
				code = "UNCHANGED_PROCESS_HELPER"
			}
			f.inputs.Expected.Artifacts["native-originals"], f.inputs.Expected.Runs["producer"] = artifact, run
			completeNativeGoAcquisitionTestReject(t, f, code)
		})
	}
}

func TestCompleteNativeGoAcquisitionRunAndArtifactOriginals(t *testing.T) {
	cases := []string{"run_id", "run_attempt", "run_workflow", "run_source", "run_repository", "run_workflow_path", "run_event", "run_status", "run_conclusion", "run_html_url",
		"artifact_id", "artifact_name", "artifact_run", "artifact_head", "artifact_size", "artifact_digest", "artifact_expired", "artifact_url", "artifact_download",
		"artifact_created_before_run", "artifact_created_before_process_end", "artifact_created_after_run", "artifact_duplicate", "artifact_missing",
		"artifact_nonobject_row", "artifact_over100", "external_intake_different", "external_input_pin_changed", "external_input_missing"}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			f := completeNativeGoAcquisitionTestNew(t, "distinct_source")
			code := ""
			switch name {
			case "run_id", "run_attempt", "run_workflow", "run_source", "run_repository", "run_workflow_path", "run_event", "run_status", "run_conclusion", "run_html_url":
				f.change(t, "run", func(v map[string]any) {
					switch name {
					case "run_id":
						v["id"] = 71099
					case "run_attempt":
						v["run_attempt"] = 2
					case "run_workflow":
						v["workflow_id"] = 71099
					case "run_source":
						v["head_sha"] = f.compiler.Source.SHA
					case "run_repository":
						v["repository"] = map[string]any{"full_name": "foreign/repo"}
					case "run_workflow_path":
						v["path"] = ".github/workflows/unrelated.yml"
					case "run_event":
						v["event"] = "workflow_dispatch"
					case "run_status":
						v["status"] = "in_progress"
					case "run_conclusion":
						v["conclusion"] = "failure"
					case "run_html_url":
						v["html_url"] = "https://github.com/foreign/repo/actions/runs/71001"
					}
				})
				code = "ORIGINAL_RUN"
			case "artifact_duplicate", "artifact_missing", "artifact_nonobject_row", "artifact_over100":
				row := f.object(t, "artifact-metadata")
				rows := []any{row}
				switch name {
				case "artifact_duplicate":
					rows = append(rows, row)
				case "artifact_missing":
					rows = []any{}
				case "artifact_nonobject_row":
					rows = []any{"not-a-row"}
				case "artifact_over100":
					rows = make([]any, 101)
					for i := range rows {
						rows[i] = row
					}
				}
				ciTestObject(t, f.inputs, f.external, "artifact-metadata", map[string]any{"artifacts": rows})
			case "external_intake_different":
				ciTestObject(t, f.inputs, f.external, "intake", map[string]any{"different": true})
				code = "INDEPENDENT_INTAKE_BYTES"
			case "external_input_pin_changed":
				p := f.inputs.Expected.Files["run"]
				p.SHA256 = strings.Repeat("d", 64)
				f.inputs.Expected.Files["run"] = p
			case "external_input_missing":
				delete(f.inputs.Manifest.Files, "intake")
				code = "EXTERNAL_FILE"
			default:
				f.change(t, "artifact-metadata", func(v map[string]any) {
					switch name {
					case "artifact_id":
						v["id"] = 71099
					case "artifact_name":
						v["name"] = "unrelated"
					case "artifact_run":
						v["workflow_run"].(map[string]any)["id"] = 71099
					case "artifact_head":
						v["workflow_run"].(map[string]any)["head_sha"] = f.compiler.Source.SHA
					case "artifact_size":
						v["size_in_bytes"] = f.artifactPin.Bytes + 1
					case "artifact_digest":
						v["digest"] = "sha256:" + strings.Repeat("d", 64)
					case "artifact_expired":
						v["expired"] = true
					case "artifact_url":
						v["url"] = "https://api.github.com/repos/foreign/repo/actions/artifacts/71004"
					case "artifact_download":
						v["archive_download_url"] = "https://example.invalid/archive.zip"
					case "artifact_created_before_run":
						v["created_at"] = "2026-11-30T23:59:59Z"
					case "artifact_created_before_process_end":
						v["created_at"] = "2026-12-01T00:00:30Z"
					case "artifact_created_after_run":
						v["created_at"] = "2026-12-01T00:02:00Z"
					}
				})
			}
			completeNativeGoAcquisitionTestReject(t, f, code)
		})
	}
	t.Run("complete_list_metadata_positive", func(t *testing.T) {
		f := completeNativeGoAcquisitionTestNew(t, "distinct_source")
		row := f.object(t, "artifact-metadata")
		ciTestObject(t, f.inputs, f.external, "artifact-metadata", map[string]any{"total_count": 1, "artifacts": []any{row}})
		if _, err := f.acquire(context.Background()); err != nil {
			t.Fatal("original list metadata", err)
		}
	})
}

func TestCompleteNativeGoAcquisitionCheckoutJobsAndFreshOriginals(t *testing.T) {
	cases := []string{"job_count", "duplicate_job", "job_source", "job_attempt", "job_failed", "job_unfinished", "job_name", "checkout_failed", "checkout_name",
		"checkout_missing", "checkout_log_head_only", "checkout_log_wrong_source", "checkout_log_duplicate", "checkout_log_outside_step",
		"process_step_missing", "process_step_failed", "process_step_name", "process_step_duplicate", "process_step_before_run", "process_step_after_run",
		"process_step_no_log", "bad_raw_jobs_good_cached", "good_raw_jobs_bad_cached"}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			f := completeNativeGoAcquisitionTestNew(t, "distinct_source")
			goodRaw, err := os.ReadFile(f.inputs.Manifest.Files["jobs"])
			if err != nil {
				t.Fatal(err)
			}
			goodObject := f.object(t, "jobs")
			switch name {
			case "job_count":
				f.change(t, "jobs", func(v map[string]any) { v["total_count"] = 2 })
			case "duplicate_job":
				f.change(t, "jobs", func(v map[string]any) { j := v["jobs"].([]any)[0]; v["jobs"] = []any{j, j}; v["total_count"] = 2 })
			case "job_source":
				f.job(t, func(v map[string]any) { v["head_sha"] = f.compiler.Source.SHA })
			case "job_attempt":
				f.job(t, func(v map[string]any) { v["run_attempt"] = 2 })
			case "job_failed":
				f.job(t, func(v map[string]any) { v["conclusion"] = "failure" })
			case "job_unfinished":
				f.job(t, func(v map[string]any) { v["status"] = "in_progress" })
			case "job_name":
				f.job(t, func(v map[string]any) { v["name"] = "other" })
			case "checkout_failed":
				f.step(t, 0, func(v map[string]any) { v["conclusion"] = "failure" })
			case "checkout_name":
				f.step(t, 0, func(v map[string]any) { v["name"] = "other" })
			case "checkout_missing":
				f.job(t, func(v map[string]any) { v["steps"] = v["steps"].([]any)[1:] })
			case "checkout_log_head_only":
				ciTestPut(t, f.inputs, f.external, "log", []byte("2026-12-01T00:00:03Z head_sha="+f.controller.Source.SHA+"\n2026-12-01T00:00:20Z producer\n"))
			case "checkout_log_wrong_source", "checkout_log_duplicate", "checkout_log_outside_step", "process_step_no_log":
				b, err := os.ReadFile(f.inputs.Manifest.Files["log"])
				if err != nil {
					t.Fatal(err)
				}
				switch name {
				case "checkout_log_wrong_source":
					b = bytes.ReplaceAll(b, []byte(f.controller.Source.SHA), []byte(f.compiler.Source.SHA))
				case "checkout_log_duplicate":
					b = append(append([]byte{}, b...), b...)
				case "checkout_log_outside_step":
					b = bytes.ReplaceAll(b, []byte("00:00:02Z"), []byte("00:00:09Z"))
					b = bytes.ReplaceAll(b, []byte("00:00:03Z"), []byte("00:00:09Z"))
				case "process_step_no_log":
					b = bytes.Join(bytes.Split(b, []byte("\n"))[:2], []byte("\n"))
				}
				ciTestPut(t, f.inputs, f.external, "log", b)
			case "process_step_missing":
				f.job(t, func(v map[string]any) { v["steps"] = v["steps"].([]any)[:1] })
			case "process_step_failed":
				f.step(t, 1, func(v map[string]any) { v["conclusion"] = "failure" })
			case "process_step_name":
				f.step(t, 1, func(v map[string]any) { v["name"] = "other" })
			case "process_step_duplicate":
				f.job(t, func(v map[string]any) { steps := v["steps"].([]any); v["steps"] = append(steps, steps[1]) })
			case "process_step_before_run":
				f.step(t, 1, func(v map[string]any) { v["started_at"] = "2026-11-30T23:59:59Z" })
			case "process_step_after_run":
				f.step(t, 1, func(v map[string]any) { v["completed_at"] = "2026-12-01T00:03:00Z" })
			case "bad_raw_jobs_good_cached":
				f.job(t, func(v map[string]any) { v["head_sha"] = f.compiler.Source.SHA })
				f.inputs.JSON["jobs"], f.inputs.Bytes["jobs"] = goodObject, goodRaw
			case "good_raw_jobs_bad_cached":
				f.inputs.JSON["jobs"] = map[string]any{"total_count": 0, "jobs": []any{}}
				f.inputs.Bytes["jobs"] = []byte("untrusted stale cached bytes")
			}
			if name == "good_raw_jobs_bad_cached" {
				if _, err := f.acquire(context.Background()); err != nil {
					t.Fatal("reader used stale cache instead of exact raw originals", err)
				}
			} else {
				completeNativeGoAcquisitionTestReject(t, f, "")
			}
		})
	}
}

func TestCompleteNativeGoAcquisitionCompleteZIPAndSourceBytes(t *testing.T) {
	cases := []string{"zip_bytes_changed", "zip_crc_under_exact_provider_digest", "zip_missing_member_selection", "zip_extra_member_selection", "zip_member_wrong_digest",
		"workflow_wrong_source_bytes", "driver_wrong_source_bytes", "helper_wrong_source_bytes", "intake_wrong_bundle_pin", "cancelled"}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			f := completeNativeGoAcquisitionTestNew(t, "distinct_source")
			switch name {
			case "zip_bytes_changed":
				b, err := os.ReadFile(f.artifactPath)
				if err != nil {
					t.Fatal(err)
				}
				b[len(b)-1] ^= 1
				if err := os.WriteFile(f.artifactPath, b, 0600); err != nil {
					t.Fatal(err)
				}
			case "zip_crc_under_exact_provider_digest":
				b, err := os.ReadFile(f.artifactPath)
				if err != nil {
					t.Fatal(err)
				}
				if len(b) < 22 || !bytes.Equal(b[len(b)-22:len(b)-18], []byte{'P', 'K', 5, 6}) {
					t.Fatal("known synthetic ZIP writer EOCD")
				}
				central := int(binary.LittleEndian.Uint32(b[len(b)-6 : len(b)-2]))
				if central < 0 || central+46 > len(b) || !bytes.Equal(b[central:central+4], []byte{'P', 'K', 1, 2}) {
					t.Fatal("known synthetic central header")
				}
				b[central+16] ^= 1
				if err := os.WriteFile(f.artifactPath, b, 0600); err != nil {
					t.Fatal(err)
				}
				f.inputs.Expected.Files["artifact"] = finalProvenanceFile{SHA256: finalProvenanceDigest(b), Bytes: int64(len(b))}
				f.change(t, "artifact-metadata", func(v map[string]any) {
					v["digest"] = "sha256:" + finalProvenanceDigest(b)
					v["size_in_bytes"] = len(b)
				})
			case "zip_missing_member_selection":
				delete(f.selection.ArtifactMembers, "actual-run/inventory-note.original")
			case "zip_extra_member_selection":
				f.selection.ArtifactMembers["invented.original"] = finalProvenanceFile{SHA256: strings.Repeat("d", 64), Bytes: 1}
			case "zip_member_wrong_digest":
				p := f.selection.ArtifactMembers["actual-run/inventory-note.original"]
				p.SHA256 = strings.Repeat("d", 64)
				f.selection.ArtifactMembers["actual-run/inventory-note.original"] = p
			case "workflow_wrong_source_bytes", "driver_wrong_source_bytes", "helper_wrong_source_bytes":
				selected := &f.selection.WorkflowOriginal
				if name == "driver_wrong_source_bytes" {
					selected = &f.selection.DriverOriginal
				}
				if name == "helper_wrong_source_bytes" {
					selected = &f.selection.ProcessHelperOriginal
				}
				body := append(append([]byte{}, f.bodies[selected.Path]...), '\n')
				*selected = completeNativeBuildTestPut(f.bodies, selected.Path, body)
				f.resealBundle(t)
			case "intake_wrong_bundle_pin":
				f.selection.IntakeOriginal.SHA256 = strings.Repeat("d", 64)
			case "cancelled":
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				if got, err := f.acquire(ctx); got != nil || err != context.Canceled {
					t.Fatal("cancelled acquisition accepted", got, err)
				}
				return
			}
			completeNativeGoAcquisitionTestReject(t, f, "")
		})
	}
}

func TestCompleteNativeGoAcquiredProducerExactChannelsAndSource(t *testing.T) {
	for _, key := range []string{"command", "process", "stdout", "stderr", "sourceBefore", "sourceAfter"} {
		t.Run("rebound_"+key, func(t *testing.T) {
			f := completeNativeGoAcquisitionTestNew(t, "distinct_source")
			original := f.producer.Command.Originals[key]
			f.producer.Command.Originals[key] = completeNativeBuildTestPut(f.bodies, original.Path, append(append([]byte{}, f.bodies[original.Path]...), ' '))
			f.resealBundle(t)
			acquired, err := f.acquire(context.Background())
			if err != nil {
				t.Fatal("unchanged independent acquisition", err)
			}
			if got, err := completeNativeAuthenticateGoProducer(context.Background(), f.bundle, f.compiler, acquired, f.producer); got != nil || err == nil || !strings.Contains(err.Error(), "ORIGINAL_MEMBER_REBOUND") {
				t.Fatal("artifact original channel was rebound", key, got, err)
			}
		})
	}
	for _, name := range []string{"duplicate_artifact_channel", "missing_artifact_channel", "extra_artifact_channel", "wrong_compiler_authority", "changed_compiler_inventory", "changed_compiler_tree_original", "archive_changed_after_acquisition"} {
		t.Run(name, func(t *testing.T) {
			f := completeNativeGoAcquisitionTestNew(t, "distinct_source")
			acquired, err := f.acquire(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			source := f.compiler
			switch name {
			case "duplicate_artifact_channel":
				f.producer.ArtifactPaths["stderr"] = f.producer.ArtifactPaths["stdout"]
			case "missing_artifact_channel":
				delete(f.producer.ArtifactPaths, "sourceAfter")
			case "extra_artifact_channel":
				f.producer.ArtifactPaths["invented"] = "actual-run/inventory-note.original"
			case "wrong_compiler_authority":
				source = f.controller
			case "changed_compiler_inventory":
				copy := *source
				copy.Inventory.SHA256 = strings.Repeat("d", 64)
				source = &copy
			case "changed_compiler_tree_original":
				copy := *source
				copy.TreeOriginal.SHA256 = strings.Repeat("d", 64)
				source = &copy
			case "archive_changed_after_acquisition":
				b, err := os.ReadFile(f.artifactPath)
				if err != nil {
					t.Fatal(err)
				}
				b[len(b)-1] ^= 1
				if err := os.WriteFile(f.artifactPath, b, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if got, err := completeNativeAuthenticateGoProducer(context.Background(), f.bundle, source, acquired, f.producer); got != nil || err == nil {
				t.Fatal("unqualified producer rebinding accepted", name, got, err)
			}
		})
	}
}

func TestCompleteNativeGoAcquisitionIndependentSourceReceipt(t *testing.T) {
	for _, name := range []string{"positive", "wrong_authority", "changed_bytes", "extra_file_row"} {
		t.Run(name, func(t *testing.T) {
			f := completeNativeGoAcquisitionTestNew(t, "distinct_source")
			body := f.bodies["source-authority.original.json"]
			if name == "changed_bytes" {
				body = append(append([]byte{}, body...), ' ')
			}
			if name == "extra_file_row" {
				v, err := decodeNativeEncodingObject(body)
				if err != nil {
					t.Fatal(err)
				}
				v["files"].(map[string]any)["invented.go"] = v["files"].(map[string]any)["main.go"]
				body = completeNativeTestJSON(t, v)
			}
			pin := completeNativeBuildTestPut(f.bodies, "source-authority.original.json", body)
			f.resealBundle(t)
			source := f.compiler
			if name == "wrong_authority" {
				source = f.controller
			}
			got, err := completeNativeGoSourceContext(f.bundle, source, pin)
			if name == "positive" {
				if err != nil || got["commitSha"] != f.compiler.Source.SHA || got["treeSha"] != f.compiler.Source.Tree || got["sourceReceiptSHA256"] != pin.SHA256 {
					t.Fatal("independently authenticated compiler materialization receipt rejected", got, err)
				}
			} else if got != nil || err == nil {
				t.Fatal("unbound source receipt accepted", name, got, err)
			}
		})
	}
}

// Exact public controller source, inert fixture data. Pinned original:
// tools/ci/cache_focused/owned_source_process.py, 13,465 bytes,
// SHA256 4672474ddb270a5857914041ebb279f20431f87e9da173e6cd8bf83b3fb11c85.
const completeNativeGoAcquisitionTestHelper467 = `"""Bounded POSIX process ownership for fixed, source-pinned private controllers.

This module does not select a compiler, test, source, or acceptance criterion.
Its caller must supply a fixed reviewed command route.  Every command receives
the same whole-owner deadline, including preflight and post-source commands.
"""
from contextlib import contextmanager
from pathlib import Path
import datetime
import hashlib
import json
import math
import os
import signal
import subprocess
import threading
import time


class OwnerAbort(Exception):
    pass


def utc():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()


def original(path, value):
    path = Path(path)
    raw = value if isinstance(value, bytes) else (json.dumps(value, sort_keys=True, indent=2) + "\n").encode()
    with path.open("xb") as stream:
        stream.write(raw)
    return {"bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest()}


class WholeBudget:
    """One main-thread wall budget; cancellation is deferred only while owning cleanup.

    In particular, handlers cannot throw between Popen returning and assignment
    of its child handle.  A pending signal is acted on immediately afterward.
    The alarm also interrupts synchronous pre/post work outside that window.
    """
    def __init__(self, seconds, cleanup_seconds=8, final_reserve=20):
        if not all(type(x) in (int, float) and math.isfinite(x) and x > 0
                   for x in (seconds, cleanup_seconds)):
            raise ValueError("FINITE_POSITIVE_BUDGET_REQUIRED")
        if not 0 <= final_reserve < seconds:
            raise ValueError("FINAL_RESERVE")
        self.started = time.monotonic()
        self.deadline = self.started + seconds
        self.seconds = seconds
        self.cleanup_seconds = cleanup_seconds
        self.final_reserve = final_reserve
        self.cancel_signal = None
        self.alarm_fired = False
        self._deferred = 0
        self._finalizing = 0
        self._previous = {}
        self._old_timer = None

    def _handler(self, signum, _frame):
        if signum == signal.SIGALRM:
            self.alarm_fired = True
        elif self.cancel_signal is None:
            self.cancel_signal = signum
        if self._deferred == 0 and (signum == signal.SIGALRM or not self._finalizing):
            raise OwnerAbort("WHOLE_OWNER_DEADLINE" if signum == signal.SIGALRM else "OWNER_CANCELLED")

    def __enter__(self):
        if threading.current_thread() is not threading.main_thread() or os.name != "posix":
            raise ValueError("MAIN_THREAD_POSIX_OWNER_REQUIRED")
        self._old_timer = signal.getitimer(signal.ITIMER_REAL)
        if self._old_timer != (0.0, 0.0):
            raise ValueError("EXISTING_ALARM_NOT_OWNED")
        for sig in (signal.SIGINT, signal.SIGTERM, signal.SIGALRM):
            self._previous[sig] = signal.getsignal(sig)
            signal.signal(sig, self._handler)
        signal.setitimer(signal.ITIMER_REAL, max(0.000001, self.deadline - time.monotonic()))
        return self

    def __exit__(self, _kind, _value, _trace):
        signal.setitimer(signal.ITIMER_REAL, 0)
        for sig, handler in self._previous.items():
            signal.signal(sig, handler)

    @contextmanager
    def defer(self):
        self._deferred += 1
        try:
            yield
        finally:
            self._deferred -= 1

    @contextmanager
    def finalizing(self):
        self._finalizing += 1
        try:
            yield
        finally:
            self._finalizing -= 1

    def check(self, reserve=0):
        if self.alarm_fired or time.monotonic() >= self.deadline - reserve:
            raise OwnerAbort("WHOLE_OWNER_DEADLINE")
        if self.cancel_signal is not None and not self._finalizing:
            raise OwnerAbort("OWNER_CANCELLED")

    def child_deadline(self, seconds, post_reserve=None):
        self.check()
        if type(seconds) not in (int, float) or not math.isfinite(seconds) or seconds <= 0:
            raise ValueError("FINITE_CHILD_LIMIT_REQUIRED")
        reserve = self.final_reserve if post_reserve is None else post_reserve
        stop = min(time.monotonic() + seconds, self.deadline - reserve - self.cleanup_seconds)
        if stop <= time.monotonic():
            raise OwnerAbort("NO_CHILD_BUDGET")
        return stop


def group_observation(pgid):
    """Linux live-process observation; never conceal retained zombie identities."""
    try:
        os.killpg(pgid, 0)
    except ProcessLookupError:
        return {"state": "ABSENT", "kernelGroupExists": False, "live": False, "members": []}
    except PermissionError:
        return {"state": "UNKNOWN", "kernelGroupExists": None, "live": None, "members": []}
    members = []
    try:
        for item in Path("/proc").iterdir():
            if not item.name.isdecimal():
                continue
            try:
                raw = (item / "stat").read_text()
                fields = raw[raw.rfind(")") + 2:].split()
                if int(fields[2]) == pgid:
                    members.append({"pid": int(item.name), "state": fields[0],
                                    "pgid": int(fields[2]), "sid": int(fields[3]),
                                    "startTicks": int(fields[19])})
            except (FileNotFoundError, ProcessLookupError, PermissionError):
                continue
    except (OSError, ValueError, IndexError):
        return {"state": "UNKNOWN", "kernelGroupExists": True, "live": None, "members": members}
    members.sort(key=lambda item: item["pid"])
    if any(item["sid"] != pgid for item in members):
        return {"state": "UNKNOWN", "kernelGroupExists": True, "live": None, "members": members}
    live = [item for item in members if item["state"] not in ("Z", "X")]
    if not members:
        try:
            os.killpg(pgid, 0)
        except ProcessLookupError:
            return {"state": "ABSENT", "kernelGroupExists": False, "live": False, "members": []}
        return {"state": "UNKNOWN", "kernelGroupExists": True, "live": None, "members": []}
    return {"state": "LIVE" if live else "ZOMBIE_ONLY", "kernelGroupExists": True,
            "live": bool(live), "members": members}


def _cleanup(process, pgid, authorized, deadline):
    result = {"groupSignalAuthorized": authorized, "signals": [], "errors": []}
    if not authorized:
        try:
            process.kill()
            result["directChildSignal"] = "SIGKILL"
        except ProcessLookupError:
            pass
    else:
        result["before"] = group_observation(pgid)
        for sig, allowance in ((signal.SIGTERM, 2.0), (signal.SIGKILL, 3.0)):
            observed = group_observation(pgid)
            if observed["live"] is False:
                break
            try:
                os.killpg(pgid, sig)
                result["signals"].append(signal.Signals(sig).name)
            except ProcessLookupError:
                break
            remaining = max(0, deadline - time.monotonic())
            grace = min(allowance, remaining / 3) if sig == signal.SIGTERM else allowance
            stop = min(deadline, time.monotonic() + grace)
            while time.monotonic() < stop:
                process.poll()
                observed = group_observation(pgid)
                if observed["live"] is False:
                    break
                time.sleep(min(.02, max(0, stop - time.monotonic())))
    try:
        process.wait(timeout=max(0, min(2, deadline - time.monotonic())))
    except subprocess.TimeoutExpired:
        result["errors"].append("PARENT_NOT_REAPED")
    result["parentReaped"] = process.returncode is not None
    result["after"] = group_observation(pgid) if authorized else {"state": "UNAUTHORIZED_GROUP", "live": None}
    result["noLiveGroupMembers"] = authorized and result["after"]["live"] is False
    return result


def run_owned(argv, *, cwd, env, output, name, budget, seconds,
              monitor=None, journal=None, post_reserve=None):
    """Execute one caller-selected command, retaining failures before returning.

    File outputs are exclusive, never pipes that can deadlock on descendants.
    Parent exit does not waive group observation.  Unexpected journal/monitor
    exceptions follow the exact same finally cleanup as cancellation/timeouts.
    """
    if not isinstance(budget, WholeBudget):
        raise ValueError("SHARED_WHOLE_BUDGET_REQUIRED")
    if not name or any(char not in "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_." for char in name):
        raise ValueError("PROCESS_NAME")
    output = Path(output)
    tick = time.monotonic()
    stop = budget.child_deadline(seconds, post_reserve)
    process = None
    authorized = False
    row = {"name": name, "argv": [str(x) for x in argv], "startedAt": utc(),
           "pid": None, "pgid": None, "sid": None, "exitCode": None,
           "commandSeconds": seconds, "wholeOwnerSeconds": budget.seconds,
           "effectiveCommandSeconds": max(0, stop - tick), "status": "FAILED",
           "timedOut": False, "cancelled": False, "error": None}
    try:
        with (output / (name + ".stdout.original")).open("xb") as stdout, (output / (name + ".stderr.original")).open("xb") as stderr:
            with budget.defer():
                process = subprocess.Popen(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                                           stdout=stdout, stderr=stderr, start_new_session=True)
                row.update(pid=process.pid, pgid=os.getpgid(process.pid), sid=os.getsid(process.pid))
                authorized = row["pgid"] == process.pid and row["sid"] == process.pid
            if not authorized:
                raise OwnerAbort("PRIVATE_SESSION_NOT_ESTABLISHED")
            original(output / (name + ".start.original.json"), {**row, "ownershipVerified": True})
            if journal is not None:
                journal("started", dict(row))
            while True:
                budget.check()
                if time.monotonic() >= stop:
                    row["timedOut"] = True
                    raise OwnerAbort("COMMAND_OR_WHOLE_BUDGET_LIMIT")
                if monitor is not None:
                    monitor()
                code = process.poll()
                if code is not None:
                    row["exitCode"] = code
                    observed = group_observation(process.pid)
                    row["groupAtParentExit"] = observed
                    if observed["live"] is not False:
                        raise OwnerAbort("GROUP_REMAINED_AFTER_PARENT_EXIT")
                    row["status"] = "PASS" if code == 0 else "EXIT_NONZERO"
                    break
                time.sleep(min(.05, max(0, stop - time.monotonic())))
    except BaseException as error:
        row["error"] = {"type": type(error).__name__, "message": str(error)}
        row["cancelled"] = budget.cancel_signal is not None or isinstance(error, KeyboardInterrupt)
        row["timedOut"] = row["timedOut"] or budget.alarm_fired or time.monotonic() >= budget.deadline
    finally:
        with budget.defer():
            if process is not None:
                row["cleanup"] = _cleanup(process, process.pid, authorized,
                    min(budget.deadline, time.monotonic() + budget.cleanup_seconds))
                row["exitCode"] = process.returncode
            else:
                row["cleanup"] = {"childStarted": False, "parentReaped": True,
                                  "noLiveGroupMembers": True, "signals": []}
            row["cancelSignal"] = budget.cancel_signal
            row["cancelled"] = row["cancelled"] or budget.cancel_signal is not None
            row["finishedAt"] = utc()
            row["elapsedSeconds"] = time.monotonic() - tick
            row["ownerElapsedSeconds"] = time.monotonic() - budget.started
            row["wholeDeadlineExceeded"] = row["ownerElapsedSeconds"] >= budget.seconds
            if (row["cancelled"] or row["wholeDeadlineExceeded"] or
                not row["cleanup"]["parentReaped"] or not row["cleanup"]["noLiveGroupMembers"]):
                row["status"] = "FAILED"
            for key in ("stdout", "stderr"):
                path = output / (name + "." + key + ".original")
                if path.is_file():
                    digest = hashlib.sha256()
                    size = 0
                    with path.open("rb") as stream:
                        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
                            digest.update(chunk)
                            size += len(chunk)
                            if time.monotonic() >= budget.deadline:
                                row["streamHashIncomplete"] = True
                                break
                    row[key] = {"bytes": size, "sha256": digest.hexdigest(),
                                "complete": size == path.stat().st_size}
            row["elapsedSeconds"] = time.monotonic() - tick
            row["ownerElapsedSeconds"] = time.monotonic() - budget.started
            row["wholeDeadlineExceeded"] = row["ownerElapsedSeconds"] >= budget.seconds
            if row["wholeDeadlineExceeded"] or row.get("streamHashIncomplete"):
                row["status"] = "FAILED"
            original(output / (name + ".process.original.json"), row)
    return row


def require_success(row):
    if row["status"] != "PASS":
        raise OwnerAbort("PROCESS_FAILED:" + row["name"])
    return row
`
