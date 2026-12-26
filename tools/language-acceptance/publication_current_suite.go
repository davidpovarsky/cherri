package main

// The current suite keeps two ordinary streams and eight disjoint acceptance
// receipts in separate artifacts. It cannot satisfy the legacy single-report
// sanitizer route. This explicit route reuses the canonical Python validator
// and binds its complete original inputs to the same GitHub run and jobs.

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const publicationCurrentSuiteSchema = "cherri-ci04-current-suite/1"

// 52410e5b adds editor_identity_mapping.py and editor_native_structure.py
// to the Inspector source snapshot. The Go suite steps and verifier are unchanged.
const publicationCurrentSuiteWorkflowSHA = "d10003740e0d47361e0ae9c9740e41c22c1de1e474eaea7da0039414ef971572"
const publicationCurrentSuiteRunnerSHA = "db5e06d3c8e7064bb9741db171ab600c48b8d2f90bb7970ea9f23df49676fb56"
const publicationCurrentSuiteVerifierSHA = "ee1a233b41cee5d5fd5971c931191b98c1ac1354cbaa321eccb49ace23377269"
const publicationOrdinaryStep = "Ordinary Go package suite"
const publicationShardStep = "Execute the exact fresh acceptance shard"
const publicationAggregateStep = "Require both ordinary suites and all eight exact current-run shards"

type publicationCurrentReportObservation struct {
	Report   ciMemberReference     `json:"report"`
	Checkout ciCheckoutObservation `json:"checkout"`
	Step     int64                 `json:"step"`
	StepName string                `json:"stepName"`
}

type publicationCurrentSuiteObservation struct {
	Schema    string                                         `json:"schema"`
	Reports   map[string]publicationCurrentReportObservation `json:"reports"`
	Aggregate publicationCurrentReportObservation            `json:"aggregate"`
}

type publicationCurrentSuiteOutput struct{ bytes.Buffer }

func (output *publicationCurrentSuiteOutput) Write(data []byte) (int, error) {
	if output.Len()+len(data) > 64*1024 {
		return 0, fmt.Errorf("CI04_SUITE_VERIFIER_OUTPUT_BOUND")
	}
	return output.Buffer.Write(data)
}

func publicationValidateSelectedSanitizer(ctx context.Context, in *finalProvenanceInputs, expected publicationSecurityExpected, archives map[string]map[string][]byte) error {
	if expected.Sanitizer.CurrentSuite == nil {
		return publicationValidateSanitizer(in, expected, archives)
	}
	return publicationValidateCurrentSuite(ctx, in, expected, archives)
}

func publicationCurrentSuiteStep(in *finalProvenanceInputs, witness publicationCurrentReportObservation, jobName, stepName, source, runID string) (map[string]any, []byte, error) {
	if witness.Checkout.Run != runID || witness.Checkout.JobName != jobName || witness.StepName != stepName || witness.Step <= 0 {
		return nil, nil, fmt.Errorf("CI04_CURRENT_SUITE_JOB_SELECTION")
	}
	job, checkout, err := ciIdentityJob(in, witness.Checkout)
	if err != nil {
		return nil, nil, err
	}
	raw, err := ciIdentityReadOriginal(in, witness.Checkout.LogFile, 64*1024*1024)
	if err != nil {
		return nil, nil, err
	}
	if _, err = ciIdentityCheckoutSHA(raw, finalProvenanceString(checkout, "started_at"), finalProvenanceString(checkout, "completed_at"), source); err != nil {
		return nil, nil, err
	}
	var selected map[string]any
	for _, value := range finalProvenanceArray(job, "steps") {
		step, ok := value.(map[string]any)
		if !ok {
			return nil, nil, fmt.Errorf("CI04_CURRENT_SUITE_STEP_SCHEMA")
		}
		number, ok := finalProvenanceNumber(step, "number")
		if !ok {
			return nil, nil, fmt.Errorf("CI04_CURRENT_SUITE_STEP_NUMBER")
		}
		if number == witness.Step {
			if selected != nil {
				return nil, nil, fmt.Errorf("CI04_CURRENT_SUITE_STEP_DUPLICATE")
			}
			selected = step
		}
	}
	if selected == nil {
		return nil, nil, finalProvenancePending("CI04_CURRENT_SUITE_STEP_UNAVAILABLE")
	}
	if finalProvenanceString(selected, "name") != stepName {
		return nil, nil, fmt.Errorf("CI04_CURRENT_SUITE_STEP_NAME")
	}
	if finalProvenanceString(selected, "status") != "completed" {
		return nil, nil, finalProvenancePending("CI04_CURRENT_SUITE_STEP_NOT_COMPLETED")
	}
	if finalProvenanceString(selected, "conclusion") != "success" {
		return nil, nil, fmt.Errorf("CI04_CURRENT_SUITE_STEP_DID_NOT_SUCCEED")
	}
	if _, _, err = ciIdentityTimeRange(finalProvenanceString(selected, "started_at"), finalProvenanceString(selected, "completed_at")); err != nil {
		return nil, nil, err
	}
	return selected, raw, nil
}

func publicationCurrentSuiteArtifact(in *finalProvenanceInputs, archives map[string]map[string][]byte, ref ciMemberReference, name, member, runID, source string) ([]byte, error) {
	artifact, exists := in.Expected.Artifacts[ref.Artifact]
	if !exists || artifact.Name != name || artifact.Role != "implementation" || artifact.SourceSHA != source ||
		artifact.Historical || artifact.Availability != "github" || artifact.Run != runID || ref.Member != member {
		return nil, fmt.Errorf("CI04_CURRENT_SUITE_ARTIFACT_BINDING")
	}
	if err := ciIdentityArtifactAttempt(in, artifact); err != nil {
		return nil, err
	}
	raw, exists := archives[ref.Artifact][member]
	if !exists {
		return nil, finalProvenancePending("CI04_CURRENT_SUITE_ORIGINAL_UNAVAILABLE")
	}
	if len(raw) == 0 || len(raw) > 4*1024*1024 {
		return nil, fmt.Errorf("CI04_CURRENT_SUITE_REPORT_BOUND")
	}
	return raw, nil
}

func publicationCurrentSuiteObserved(report map[string]any, step map[string]any) error {
	observed, err := finalProvenanceTime(finalProvenanceString(report, "observed_utc"))
	start, end, rangeErr := ciIdentityTimeRange(finalProvenanceString(step, "started_at"), finalProvenanceString(step, "completed_at"))
	if err != nil || rangeErr != nil || observed.Before(start) || !observed.Before(end) {
		return fmt.Errorf("CI04_CURRENT_SUITE_REPORT_STEP_TIME")
	}
	return nil
}

func publicationCurrentSuiteMarker(raw []byte, step, invocation map[string]any) error {
	start, end, err := ciIdentityTimeRange(finalProvenanceString(step, "started_at"), finalProvenanceString(step, "completed_at"))
	if err != nil {
		return err
	}
	plan := map[string]any{}
	for _, key := range []string{"role", "packages", "timeout", "argv", "shard_index", "shard_count", "parents", "inventory_sha256"} {
		if value, present := invocation[key]; present {
			plan[key] = value
		}
	}
	count := 0
	for _, line := range strings.Split(string(raw), "\n") {
		stamp, body, ok := ciIdentityRunnerLine(line)
		if !ok || stamp.Before(start) || !stamp.Before(end) || !strings.HasPrefix(body, "GO_SUITE_EXECUTE ") {
			continue
		}
		observed, err := decodeNativeEncodingObject([]byte(strings.TrimPrefix(body, "GO_SUITE_EXECUTE ")))
		if err != nil || !reflect.DeepEqual(observed, plan) {
			return fmt.Errorf("CI04_CURRENT_SUITE_ORIGINAL_COMMAND")
		}
		count++
	}
	if count != 1 {
		return fmt.Errorf("CI04_CURRENT_SUITE_COMMAND_MISSING_OR_DUPLICATE")
	}
	return nil
}

// This reads the actual redirected -v stdout; it does not construct timestamped
// runner lines or substitute synthetic Go events for the original byte stream.
func publicationCurrentSanitizerStdout(raw []byte) error {
	if len(raw) == 0 || len(raw) > 64*1024*1024 || !utf8.Valid(raw) {
		return fmt.Errorf("CI04_CURRENT_SANITIZER_STDOUT")
	}
	const target = "github.com/electrikmilk/cherri/tools/shortcut-corpus"
	var block []string
	packages := 0
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSuffix(line, "\r")
		summary := publicationGoSummary.FindStringSubmatch(line)
		if summary == nil {
			block = append(block, line)
			continue
		}
		if summary[2] == target {
			packages++
			if summary[1] != "ok" || strings.Contains(summary[3], "cached") {
				return fmt.Errorf("CI04_CURRENT_SANITIZER_PACKAGE")
			}
			run, passed := map[string]int{}, map[string]int{}
			for _, body := range block {
				if strings.HasPrefix(body, "=== RUN   ") {
					run[strings.TrimPrefix(body, "=== RUN   ")]++
				}
				if match := publicationGoPass.FindStringSubmatch(body); match != nil {
					passed[match[1]]++
				}
				if match := publicationGoRejected.FindStringSubmatch(strings.TrimSpace(body)); match != nil {
					for _, name := range publicationSanitizerTests {
						if match[1] == name {
							return fmt.Errorf("CI04_CURRENT_SANITIZER_FAILURE_OR_SKIP")
						}
					}
				}
			}
			for _, name := range publicationSanitizerTests {
				if run[name] != 1 || passed[name] != 1 {
					return fmt.Errorf("CI04_CURRENT_SANITIZER_CONTROL_MISSING_OR_DUPLICATE")
				}
			}
		}
		block = nil
	}
	if packages != 1 {
		return fmt.Errorf("CI04_CURRENT_SANITIZER_PACKAGE_MISSING_OR_DUPLICATE")
	}
	return nil
}

func publicationStageCurrentSuite(directory string, members map[string][]byte, total *int64) error {
	if len(members) == 0 || len(members) > 256 {
		return fmt.Errorf("CI04_CURRENT_SUITE_MEMBER_COUNT")
	}
	if err := os.Mkdir(directory, 0700); err != nil {
		return err
	}
	for name, data := range members {
		if name == "." || name == "" || path.Clean(name) != name || path.IsAbs(name) ||
			strings.HasPrefix(name, "../") || strings.ContainsAny(name, "\\\x00") || strings.HasSuffix(name, "/") {
			return fmt.Errorf("CI04_CURRENT_SUITE_MEMBER_PATH")
		}
		*total += int64(len(data))
		if *total > ciIdentityArchiveLimit {
			return fmt.Errorf("CI04_CURRENT_SUITE_EXPANDED_BOUND")
		}
		destination := filepath.Join(directory, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
			return err
		}
		file, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		_, writeErr := file.Write(data)
		closeErr := file.Close()
		if writeErr != nil {
			return writeErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func publicationRevalidateCurrentSuite(ctx context.Context, directory, aggregate, source string, run finalProvenanceRun, reports map[string]string) error {
	root, err := filepath.Abs(resolveRepoRoot())
	if err != nil {
		return err
	}
	for name, digest := range map[string]string{
		"tools/p10r15/run_full_go_suite.py":        publicationCurrentSuiteRunnerSHA,
		"tools/p10r15/verify_publication_suite.py": publicationCurrentSuiteVerifierSHA,
	} {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil || ciIdentityDigest(raw) != digest {
			return fmt.Errorf("CI04_CURRENT_SUITE_VALIDATOR_SOURCE")
		}
	}
	child, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	command := exec.CommandContext(child, "python3", "-I", "-B", filepath.Join(root, "tools/p10r15/verify_publication_suite.py"),
		"--originals", directory, "--aggregate", aggregate, "--source", source,
		"--run-id", strconv.FormatInt(run.ID, 10), "--run-attempt", strconv.Itoa(run.Attempt))
	command.Dir = root
	command.WaitDelay = 2 * time.Second
	var stdout, stderr publicationCurrentSuiteOutput
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("CI04_CURRENT_SUITE_CANONICAL_REVALIDATION: %w", err)
	}
	var result struct {
		Schema           string            `json:"schema"`
		Source           string            `json:"source_sha"`
		Run              string            `json:"run_id"`
		Attempt          string            `json:"run_attempt"`
		Reports          int               `json:"report_count"`
		Ordinary         int               `json:"ordinary_reports"`
		Acceptance       int               `json:"acceptance_reports"`
		AggregateMatches bool              `json:"aggregate_matches"`
		StreamsVerified  bool              `json:"original_streams_verified"`
		AggregateSHA256  string            `json:"aggregate_sha256"`
		ReportSHA256     map[string]string `json:"report_sha256"`
		TestExecution    bool              `json:"test_execution_invoked"`
		FormalAcceptance bool              `json:"formal_acceptance_granted"`
	}
	rawAggregate, err := os.ReadFile(aggregate)
	if err != nil {
		return err
	}
	if err = decodeEditorJSON(stdout.Bytes(), &result); err != nil || stderr.Len() != 0 ||
		result.Schema != "cherri-ci04-current-suite-revalidation/1" || result.Source != source ||
		result.Run != strconv.FormatInt(run.ID, 10) || result.Attempt != strconv.Itoa(run.Attempt) ||
		result.Reports != 10 || result.Ordinary != 2 || result.Acceptance != 8 || !result.AggregateMatches ||
		!result.StreamsVerified || result.TestExecution || result.FormalAcceptance ||
		result.AggregateSHA256 != ciIdentityDigest(rawAggregate) || !reflect.DeepEqual(result.ReportSHA256, reports) {
		return fmt.Errorf("CI04_CURRENT_SUITE_CANONICAL_RESULT")
	}
	return nil
}

func publicationValidateCurrentSuite(ctx context.Context, in *finalProvenanceInputs, expected publicationSecurityExpected, archives map[string]map[string][]byte) error {
	witness := expected.Sanitizer
	selected := witness.CurrentSuite
	if selected == nil || selected.Schema != publicationCurrentSuiteSchema || len(selected.Reports) != 10 {
		return fmt.Errorf("CI04_CURRENT_SUITE_EXACT_INVENTORY")
	}
	source := in.Expected.Sources["implementation"]
	runID := witness.Checkout.Run
	run, exists := in.Expected.Runs[runID]
	if !exists || run.Historical || run.Repository != source.Repository || run.SourceSHA != source.SHA ||
		run.ID <= 0 || run.Attempt <= 0 || run.WorkflowPath != ".github/workflows/build-test.yml" || run.Status != "completed" {
		return fmt.Errorf("CI04_CURRENT_SUITE_CURRENT_WORKFLOW")
	}
	workflow, _, err := finalProvenanceGit(ctx, in.Manifest.SourceDirectories["implementation"], "show", source.SHA+":.github/workflows/build-test.yml")
	if err != nil || ciIdentityDigest(workflow) != publicationCurrentSuiteWorkflowSHA {
		return fmt.Errorf("CI04_CURRENT_SUITE_WORKFLOW_PROTOCOL")
	}
	linux, exists := selected.Reports[ciIdentityBuildSuiteArtifacts[0]]
	if !exists || !reflect.DeepEqual(linux.Checkout, witness.Checkout) || linux.Report != witness.SuiteReport ||
		linux.Step != witness.SuiteStep || linux.StepName != witness.SuiteStepName {
		return fmt.Errorf("CI04_CURRENT_SUITE_SANITIZER_JOIN")
	}
	temporary, err := os.MkdirTemp("", "cherri-ci04-suite-")
	if err != nil {
		return err
	}
	// Only these disposable, digest-bound copies are removed. All selected
	// original archive files and caller evidence remain untouched.
	defer os.RemoveAll(temporary)
	temporary, err = filepath.EvalSymlinks(temporary)
	if err != nil {
		return err
	}
	for _, root := range in.Manifest.SourceDirectories {
		if finalProvenanceWithin(root, temporary) {
			return fmt.Errorf("CI04_CURRENT_SUITE_TEMP_INSIDE_SOURCE")
		}
	}
	reportRoot := filepath.Join(temporary, "reports")
	if err = os.Mkdir(reportRoot, 0700); err != nil {
		return err
	}
	artifacts, jobs, pins := map[string]bool{}, map[int64]bool{}, map[string]string{}
	var total int64
	for i, name := range ciIdentityBuildSuiteArtifacts[:10] {
		item, exists := selected.Reports[name]
		if !exists || artifacts[item.Report.Artifact] || jobs[item.Checkout.JobID] {
			return fmt.Errorf("CI04_CURRENT_SUITE_DUPLICATE_OR_MISSING_MEMBER")
		}
		artifacts[item.Report.Artifact], jobs[item.Checkout.JobID] = true, true
		platform, mode, job, step := "linux", "ordinary", "build-test-linux", publicationOrdinaryStep
		shard := -1
		if i == 1 {
			platform, job = "darwin", "build-test-macos"
		}
		if i >= 2 {
			runner := "ubuntu-latest"
			shard = (i - 2) % 4
			if i >= 6 {
				platform, runner = "darwin", "macos-15-intel"
			}
			mode, step, job = "acceptance", publicationShardStep, "Acceptance ("+runner+", shard "+strconv.Itoa(shard)+")"
		}
		raw, err := publicationCurrentSuiteArtifact(in, archives, item.Report, name, "cherri-full-go-suite.json", runID, source.SHA)
		if err != nil {
			return err
		}
		report, err := decodeNativeEncodingObject(raw)
		if err != nil || finalProvenanceString(report, "platform") != platform || finalProvenanceString(report, "mode") != mode {
			return fmt.Errorf("CI04_CURRENT_SUITE_REPORT_ROLE")
		}
		if shard >= 0 {
			index, valid := finalProvenanceNumber(report, "shard_index")
			if !valid || index != int64(shard) {
				return fmt.Errorf("CI04_CURRENT_SUITE_SHARD_ROLE")
			}
		}
		selectedStep, log, err := publicationCurrentSuiteStep(in, item, job, step, source.SHA, runID)
		if err != nil {
			return err
		}
		if err = publicationCurrentSuiteObserved(report, selectedStep); err != nil {
			return err
		}
		invocations := finalProvenanceArray(report, "invocations")
		if len(invocations) != 1 {
			return fmt.Errorf("CI04_CURRENT_SUITE_INVOCATION_COUNT")
		}
		invocation, ok := invocations[0].(map[string]any)
		if !ok {
			return fmt.Errorf("CI04_CURRENT_SUITE_INVOCATION_SCHEMA")
		}
		if err = publicationCurrentSuiteMarker(log, selectedStep, invocation); err != nil {
			return err
		}
		if i == 0 {
			if err = publicationCurrentSanitizerStdout(archives[item.Report.Artifact]["ordinary.stdout.original"]); err != nil {
				return err
			}
		}
		pins[name] = ciIdentityDigest(raw)
		if err = publicationStageCurrentSuite(filepath.Join(reportRoot, name), archives[item.Report.Artifact], &total); err != nil {
			return err
		}
	}
	aggregate := selected.Aggregate
	if artifacts[aggregate.Report.Artifact] || jobs[aggregate.Checkout.JobID] {
		return fmt.Errorf("CI04_CURRENT_SUITE_AGGREGATE_REUSED")
	}
	raw, err := publicationCurrentSuiteArtifact(in, archives, aggregate.Report, "cherri-go-suite-complete-coverage", "cherri-full-go-suite-aggregate.json", runID, source.SHA)
	if err != nil {
		return err
	}
	report, err := decodeNativeEncodingObject(raw)
	if err != nil {
		return err
	}
	step, _, err := publicationCurrentSuiteStep(in, aggregate, "Complete Go suite coverage", publicationAggregateStep, source.SHA, runID)
	if err != nil {
		return err
	}
	if err = publicationCurrentSuiteObserved(report, step); err != nil {
		return err
	}
	aggregatePath := filepath.Join(temporary, "cherri-full-go-suite-aggregate.json")
	if err = os.WriteFile(aggregatePath, raw, 0600); err != nil {
		return err
	}
	return publicationRevalidateCurrentSuite(ctx, reportRoot, aggregatePath, source.SHA, run, pins)
}
