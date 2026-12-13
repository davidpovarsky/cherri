package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"
)

const publicationSecurityCommandSchema = "cherri-ci04-context-result/1"
const publicationSecurityCommandScope = "Only the original CI04 publication/privacy producer with independently pinned same-source RP43 originals; no RP43 replay, other requirement, full-179, native, Apple-signature or final-release credit"

type publicationSecurityCommandResult struct {
	Schema                  string                  `json:"schema"`
	RequirementID           string                  `json:"requirementId"`
	ImplementationSHA       string                  `json:"implementationSha"`
	SourceDirectory         string                  `json:"sourceDirectory"`
	SourceBefore            finalProvenanceSnapshot `json:"sourceBefore"`
	SourceAfter             finalProvenanceSnapshot `json:"sourceAfter"`
	StartedUTC              string                  `json:"startedUtc"`
	FinishedUTC             string                  `json:"finishedUtc"`
	ElapsedSeconds          float64                 `json:"elapsedSeconds"`
	Status                  string                  `json:"status"`
	Passed                  bool                    `json:"passed"`
	ExecutedLevels          []string                `json:"executedLevels,omitempty"`
	Detail                  string                  `json:"detail"`
	Scope                   string                  `json:"scope"`
	RP43Original            EvidenceArtifact        `json:"rp43Original"`
	RP43InputValidated      bool                    `json:"rp43InputValidated"`
	RP43ProducerExecuted    bool                    `json:"rp43ProducerExecuted"`
	Full179Executed         bool                    `json:"full179Executed"`
	ClosureComplete         bool                    `json:"closureComplete"`
	FormalAcceptanceGranted bool                    `json:"formalAcceptanceGranted"`
	EvidenceRecordCount     int                     `json:"evidenceRecordCount"`
	Artifacts               []EvidenceArtifact      `json:"artifacts"`
}

// Handle this operation before the repository command's --out-dir guard. Mixed
// or misspelled explicit operations must not reach the aggregate producer.
func publicationSecurityCommand(args []string) (bool, int) {
	var handled bool
	for _, arg := range args {
		handled = handled || strings.HasPrefix(arg, "--verify-publication") || strings.HasPrefix(arg, "--rp43-evidence")
	}
	if !handled {
		return false, 0
	}
	if len(args) != 7 || args[0] != "--verify-publication-security" ||
		args[1] != "--rp43-evidence" || !filepath.IsAbs(args[2]) || filepath.Clean(args[2]) != args[2] ||
		args[3] != "--rp43-evidence-sha256" || !finalProvenanceHex(args[4], 64) ||
		args[5] != "--out-dir" || !filepath.IsAbs(args[6]) || filepath.Clean(args[6]) != args[6] {
		fmt.Fprintln(os.Stderr, "Use only --verify-publication-security --rp43-evidence <absolute original record-array JSON> --rp43-evidence-sha256 <independent SHA256> --out-dir <new absolute directory>.")
		return true, 1
	}
	var root, err = filepath.Abs(resolveRepoRoot())
	if err == nil {
		root, err = filepath.EvalSymlinks(root)
	}
	var directory = args[6]
	var parent, parentErr = filepath.EvalSymlinks(filepath.Dir(directory))
	if err != nil || parentErr != nil || parent != filepath.Dir(directory) ||
		finalProvenanceWithin(root, directory) || finalProvenanceWithin(directory, args[2]) {
		fmt.Fprintln(os.Stderr, "CI04 output needs an existing physical parent outside the executing source and selected originals.")
		return true, 1
	}
	if err = publicationSecurityCommandOutputGuard(root, directory); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return true, 1
	}
	if err = os.Mkdir(directory, 0700); err != nil {
		fmt.Fprintln(os.Stderr, "CI04 output directory must be new.")
		return true, 1
	}
	var result, records = executePublicationSecurityCommand(root, directory, args[2], args[4])
	if err = finalProvenanceWriteNew(filepath.Join(directory, "publication-security-context-evidence.json"), records); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return true, 1
	}
	result.Artifacts, err = repositoryContextArtifacts(directory)
	if err != nil {
		result.Status, result.Passed, result.Detail = "FAILED", false, "CI04 context artifacts could not be retained"
	}
	if writeErr := finalProvenanceWriteNew(filepath.Join(directory, "publication-security-context-result.json"), result); writeErr != nil {
		fmt.Fprintln(os.Stderr, writeErr)
		return true, 1
	}
	fmt.Printf("CI04 %s; %s\n", result.Status, publicationSecurityCommandScope)
	if err == nil && result.Passed && result.Status == "PASSED" {
		return true, 0
	}
	if err == nil && result.Status == "NOT_RUN" {
		return true, 2
	}
	return true, 1
}

// Resolve only the independently selected locators before reserving outputs.
// The unchanged producer still validates the complete tuple and its originals.
func publicationSecurityCommandOutputGuard(root, directory string) error {
	var config, configured, err = publicationSecurityEnvironment()
	if err != nil || !configured {
		return err
	}
	var expected publicationSecurityExpected
	var manifest publicationSecurityManifest
	if err = finalProvenanceReadContext(config.ExpectedPath, config.ExpectedSHA256, &expected); err != nil {
		return err
	}
	if err = finalProvenanceReadContext(config.ManifestPath, expected.ManifestSHA256, &manifest); err != nil {
		return err
	}
	if expected.Schema != "cherri-ci04-expected/1" || manifest.Schema != "cherri-ci04-locators/1" || len(manifest.Bindings.SourceDirectories) != 3 {
		return fmt.Errorf("CI04 independently pinned source locators are incomplete")
	}
	for _, role := range []string{"implementation", "compiler", "docs"} {
		var selected = manifest.Bindings.SourceDirectories[role]
		var physical, resolveErr = filepath.EvalSymlinks(selected)
		if !filepath.IsAbs(selected) || resolveErr != nil || physical != filepath.Clean(selected) ||
			finalProvenanceWithin(physical, directory) || (role == "implementation" && physical != root) {
			return fmt.Errorf("CI04 output or executing source conflicts with independently selected source locators")
		}
	}
	for _, original := range append([]string{config.ExpectedPath, config.ManifestPath}, publicationSecurityManifestPaths(manifest)...) {
		if !filepath.IsAbs(original) || finalProvenanceWithin(directory, filepath.Clean(original)) {
			return fmt.Errorf("CI04 output overlaps a selected original")
		}
	}
	return nil
}

func publicationSecurityManifestPaths(manifest publicationSecurityManifest) []string {
	var paths = make([]string, 0, len(manifest.Bindings.Files))
	for _, path := range manifest.Bindings.Files {
		paths = append(paths, path)
	}
	return paths
}

// The caller pins the complete original array, not a newly relabeled record.
// Only its unique security RP43 component can enter the canonical CI04 runner.
func publicationSecurityRP43Original(path, digest, source, output string) (*EvidenceRecord, []byte, error) {
	var info, err = os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil, finalProvenancePending("CI04_RP43_RECORD_ORIGINAL_UNAVAILABLE")
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4*1024*1024 {
		return nil, nil, fmt.Errorf("CI04_RP43_RECORD_ORIGINAL_INVALID")
	}
	var physical, resolveErr = filepath.EvalSymlinks(path)
	if resolveErr != nil || physical != filepath.Clean(path) || finalProvenanceWithin(output, physical) {
		return nil, nil, fmt.Errorf("CI04_RP43_RECORD_ORIGINAL_REDIRECTED")
	}
	var raw, readErr = finalProvenanceRead(path, finalProvenanceFile{SHA256: digest, Bytes: info.Size()}, true)
	if readErr != nil {
		return nil, nil, readErr
	}
	var document struct {
		Records []EvidenceRecord `json:"records"`
	}
	var wrapped = append(append([]byte("{\"records\":"), raw...), '}')
	if err = decodeEditorJSON(wrapped, &document); err != nil || len(document.Records) > 4096 {
		return nil, raw, fmt.Errorf("CI04_RP43_RECORD_ARRAY_INVALID")
	}
	for _, record := range document.Records {
		if !reflect.DeepEqual(record.Requirements, []string{"RP43"}) || record.Tier != "security" {
			continue
		}
		for _, artifact := range record.Artifacts {
			var original, e = filepath.EvalSymlinks(artifact.Path)
			if !filepath.IsAbs(artifact.Path) || e != nil || original != filepath.Clean(artifact.Path) || finalProvenanceWithin(output, original) {
				return nil, raw, fmt.Errorf("CI04_RP43_PROCESS_ORIGINAL_UNAVAILABLE_OR_REDIRECTED")
			}
		}
	}
	var record, validationErr = publicationRP43(document.Records, source)
	return record, raw, validationErr
}

func executePublicationSecurityCommand(root, directory, originalPath, originalDigest string) (result publicationSecurityCommandResult, records []EvidenceRecord) {
	var start = time.Now()
	result = publicationSecurityCommandResult{Schema: publicationSecurityCommandSchema, RequirementID: "CI04",
		SourceDirectory: root, StartedUTC: start.UTC().Format(time.RFC3339Nano), Status: "FAILED",
		Scope: publicationSecurityCommandScope, RP43Original: EvidenceArtifact{Path: originalPath, SHA256: originalDigest}, Artifacts: []EvidenceArtifact{}}
	records = []EvidenceRecord{}
	defer func() {
		result.FinishedUTC = time.Now().UTC().Format(time.RFC3339Nano)
		result.ElapsedSeconds = time.Since(start).Seconds()
		result.EvidenceRecordCount = len(records)
	}()
	var source, before, err = repositoryContextSource(root)
	result.ImplementationSHA, result.SourceBefore = source.SHA, before
	if err != nil {
		result.Detail = "CI04 requires the exact clean executing source"
		return result, records
	}
	var rp43, raw, inputErr = publicationSecurityRP43Original(originalPath, originalDigest, source.SHA, directory)
	if raw != nil {
		if err = os.WriteFile(filepath.Join(directory, "rp43-records.original.json"), raw, 0600); err != nil {
			result.Detail = "The selected RP43 record bytes could not be retained"
			return result, records
		}
	}
	if inputErr != nil {
		var pending finalProvenancePending
		if errors.As(inputErr, &pending) {
			result.Status = "NOT_RUN"
		}
		result.Detail = inputErr.Error()
		return result, records
	}
	result.RP43InputValidated = true
	var runner = &Runner{implSHA: source.SHA, artifactDir: directory,
		results: make(map[string]CaseResult), records: []EvidenceRecord{*rp43}}
	// This entry never calls runRepairCases or an RP43 execution method.
	// The original producer retains its 180-second context and all validators.
	runner.runPublicationSecurityRequirement()
	var observed, found = runner.results["CI04"]
	if !found || len(runner.results) != 1 || !runner.publicationSecurityEvaluated {
		result.Detail = "Canonical producer did not return exactly CI04"
		return result, records
	}
	result.Status, result.Passed = observed.Status, observed.Passed
	result.Detail, result.ExecutedLevels = observed.Detail, observed.ExecutedLevels
	var revalidated, _, revalidationErr = publicationSecurityRP43Original(originalPath, originalDigest, source.SHA, directory)
	if revalidationErr != nil || !reflect.DeepEqual(revalidated, rp43) {
		result.Status, result.Passed, result.Detail = "FAILED", false, "Selected RP43 originals changed during CI04 observation"
		return result, records
	}
	var ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	result.SourceAfter, err = finalProvenanceSnapshotSource(ctx, root, source)
	if err != nil || !reflect.DeepEqual(result.SourceBefore, result.SourceAfter) {
		result.Status, result.Passed, result.Detail = "FAILED", false, "Executing source changed during CI04 observation"
		return result, records
	}
	if result.Passed {
		if result.Status != "PASSED" || len(runner.records) != 3 || !reflect.DeepEqual(runner.records[0], *rp43) {
			result.Status, result.Passed, result.Detail = "FAILED", false, "Canonical CI04 evidence escaped its selected scope"
			return result, records
		}
		for i, tier := range []string{"security", "repository"} {
			var record = runner.records[i+1]
			if !reflect.DeepEqual(record.Requirements, []string{"CI04"}) || record.Tier != tier ||
				record.ImplementationSHA != source.SHA || record.TestID != publicationSecurityTestID ||
				record.Assertions["scope"] != publicationSecurityScope || record.Assertions["closure_complete"] != "false" {
				result.Status, result.Passed, result.Detail = "FAILED", false, "Canonical CI04 evidence escaped its selected scope"
				return result, []EvidenceRecord{}
			}
			records = append(records, record)
		}
	}
	return result, records
}
