package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"
)

const repositoryContextSchema = "cherri-repository-context-result/1"
const repositoryContextScope = "Only the selected B01 or BRG01 repository producer; no full-179 execution, other requirement, native, CI, or final acceptance credit"

type repositoryContextResult struct {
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
	Full179Executed         bool                    `json:"full179Executed"`
	ClosureComplete         bool                    `json:"closureComplete"`
	FormalAcceptanceGranted bool                    `json:"formalAcceptanceGranted"`
	EvidenceRecordCount     int                     `json:"evidenceRecordCount"`
	Artifacts               []EvidenceArtifact      `json:"artifacts"`
}

// A fresh directory reserves all companion outputs together. A misspelled or
// mixed explicit operation must never fall through to the full acceptance run.
func repositoryContextCommand(args []string) (bool, int) {
	var handled bool
	for _, arg := range args {
		handled = handled || strings.HasPrefix(arg, "--verify-repository") || strings.HasPrefix(arg, "--out-dir")
	}
	if !handled {
		return false, 0
	}
	if len(args) != 4 || args[0] != "--verify-repository-context" ||
		(args[1] != "B01" && args[1] != "BRG01") || args[2] != "--out-dir" ||
		!filepath.IsAbs(args[3]) || filepath.Clean(args[3]) != args[3] {
		fmt.Fprintln(os.Stderr, "Use only --verify-repository-context <B01|BRG01> --out-dir <new absolute directory>.")
		return true, 1
	}
	var root, err = filepath.Abs(resolveRepoRoot())
	if err != nil {
		fmt.Fprintln(os.Stderr, "Repository context source is unavailable.")
		return true, 1
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Repository context source is unavailable.")
		return true, 1
	}
	var directory = args[3]
	var parent, parentErr = filepath.EvalSymlinks(filepath.Dir(directory))
	if parentErr != nil || parent != filepath.Dir(directory) || finalProvenanceWithin(root, directory) {
		fmt.Fprintln(os.Stderr, "Repository context output needs an existing physical parent outside the source checkout.")
		return true, 1
	}
	if err = repositoryContextOutputGuard(args[1], root, directory); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return true, 1
	}
	if err = os.Mkdir(directory, 0700); err != nil {
		fmt.Fprintln(os.Stderr, "Repository context output directory must be new.")
		return true, 1
	}
	var result, records = executeRepositoryContext(args[1], root, directory)
	var evidencePath = filepath.Join(directory, "repository-context-evidence.json")
	if err = finalProvenanceWriteNew(evidencePath, records); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return true, 1
	}
	result.Artifacts, err = repositoryContextArtifacts(directory)
	if err != nil {
		result.Status, result.Passed, result.Detail = "FAILED", false, "Repository context artifacts could not be retained"
	}
	if writeErr := finalProvenanceWriteNew(filepath.Join(directory, "repository-context-result.json"), result); writeErr != nil {
		fmt.Fprintln(os.Stderr, writeErr)
		return true, 1
	}
	fmt.Printf("%s %s; %s\n", result.RequirementID, result.Status, repositoryContextScope)
	if err == nil && result.Passed && result.Status == "PASSED" {
		return true, 0
	}
	if err == nil && result.Status == "NOT_RUN" {
		return true, 2
	}
	return true, 1
}

func repositoryContextSource(root string) (finalProvenanceSource, finalProvenanceSnapshot, error) {
	var ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var source = finalProvenanceSource{Repository: "davidpovarsky/cherri"}
	for _, query := range []struct {
		args []string
		into *string
	}{
		{[]string{"rev-parse", "HEAD"}, &source.SHA},
		{[]string{"rev-parse", "HEAD^{tree}"}, &source.Tree},
		{[]string{"symbolic-ref", "-q", "HEAD"}, &source.LocalRef},
	} {
		var data, _, err = finalProvenanceGit(ctx, root, query.args...)
		if err != nil {
			return source, finalProvenanceSnapshot{}, err
		}
		*query.into = strings.TrimSpace(string(data))
	}
	if !finalProvenanceHex(source.SHA, 40) || !finalProvenanceHex(source.Tree, 40) {
		return source, finalProvenanceSnapshot{}, fmt.Errorf("repository context source identity is invalid")
	}
	var snapshot, err = finalProvenanceSnapshotSource(ctx, root, source)
	return source, snapshot, err
}

// B01 must observe this executing checkout, even when another clone has the
// same commit. Read only independently pinned locators before creating outputs.
func repositoryContextBaselineRoot(root string) error {
	var config, configured, err = baselineEnvironment()
	if !configured {
		return nil
	}
	if err != nil {
		return err
	}
	var expected baselineExpected
	var manifest baselineManifest
	if err = finalProvenanceReadContext(config.ExpectedPath, config.ExpectedSHA256, &expected); err != nil {
		return err
	}
	if err = finalProvenanceReadContext(config.ManifestPath, expected.ManifestSHA256, &manifest); err != nil {
		return err
	}
	var selected, resolveErr = filepath.EvalSymlinks(manifest.SourceDirectory)
	if resolveErr != nil || selected != root {
		return fmt.Errorf("B01 selected source differs from the executing checkout")
	}
	return nil
}

// A valid takeover can select a documentation checkout different from the
// executing compiler. Output selection must preserve every selected checkout;
// the unchanged canonical verifier still makes the evidence decision.
func repositoryContextOutputGuard(id, root, directory string) error {
	if id == "B01" {
		return repositoryContextBaselineRoot(root)
	}
	var config, configured, err = takeoverEnvironment()
	if !configured {
		return nil
	}
	if err != nil {
		return err
	}
	var expected map[string]json.RawMessage
	if err = finalProvenanceReadContext(config.ExpectedPath, config.ExpectedSHA256, &expected); err != nil {
		return err
	}
	var files map[string]struct {
		Path   string `json:"path"`
		SHA256 string `json:"sha256"`
		Bytes  int64  `json:"bytes"`
	}
	if err = json.Unmarshal(expected["files"], &files); err != nil {
		return fmt.Errorf("BRG01 selected source locators are unavailable")
	}
	var spec, found = files["spec.original.json"]
	if !found || !filepath.IsAbs(spec.Path) {
		return fmt.Errorf("BRG01 selected source specification is unavailable")
	}
	var data, readErr = finalProvenanceRead(spec.Path, finalProvenanceFile{SHA256: spec.SHA256, Bytes: spec.Bytes}, true)
	if readErr != nil {
		return readErr
	}
	if _, err = decodeNativeEncodingObject(data); err != nil {
		return err
	}
	var selected struct {
		Repositories []struct {
			Root string `json:"root"`
		} `json:"repositories"`
	}
	if err = json.Unmarshal(data, &selected); err != nil || len(selected.Repositories) != 2 {
		return fmt.Errorf("BRG01 selected source roots are unavailable")
	}
	for _, repository := range selected.Repositories {
		var physical, resolveErr = filepath.EvalSymlinks(repository.Root)
		if resolveErr != nil || !filepath.IsAbs(repository.Root) || finalProvenanceWithin(physical, directory) {
			return fmt.Errorf("BRG01 output must be outside every selected source checkout")
		}
	}
	return nil
}

func executeRepositoryContext(id, root, directory string) (result repositoryContextResult, records []EvidenceRecord) {
	var start = time.Now()
	result = repositoryContextResult{Schema: repositoryContextSchema, RequirementID: id,
		SourceDirectory: root, StartedUTC: start.UTC().Format(time.RFC3339Nano), Status: "FAILED",
		Scope: repositoryContextScope, Artifacts: []EvidenceArtifact{}}
	records = []EvidenceRecord{}
	defer func() {
		result.FinishedUTC = time.Now().UTC().Format(time.RFC3339Nano)
		result.ElapsedSeconds = time.Since(start).Seconds()
		result.EvidenceRecordCount = len(records)
	}()
	if id != "B01" && id != "BRG01" {
		result.Detail = "Unknown repository context requirement"
		return result, records
	}
	var source, before, err = repositoryContextSource(root)
	result.ImplementationSHA, result.SourceBefore = source.SHA, before
	if err != nil {
		result.Detail = "Current source checkout could not be verified as clean"
		return result, records
	}
	if id == "B01" {
		if err = repositoryContextBaselineRoot(root); err != nil {
			result.Detail = err.Error()
			return result, records
		}
	}
	var runner = &Runner{implSHA: source.SHA, artifactDir: directory,
		results: make(map[string]CaseResult), records: []EvidenceRecord{}}
	if id == "B01" {
		runner.runOwnedBaselineRequirement()
	} else {
		// This scoped result identifies the requirement by ID; it does not
		// construct a second contract title or a partial 179-row report.
		runner.runTakeoverRequirement(id, "")
	}
	var observed, found = runner.results[id]
	if !found || len(runner.results) != 1 {
		result.Detail = "Canonical producer did not return exactly the selected requirement"
		return result, records
	}
	result.Status, result.Passed = observed.Status, observed.Passed
	result.Detail, result.ExecutedLevels = observed.Detail, observed.ExecutedLevels
	var ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	result.SourceAfter, err = finalProvenanceSnapshotSource(ctx, root, source)
	if err != nil || !reflect.DeepEqual(result.SourceBefore, result.SourceAfter) {
		result.Status, result.Passed, result.Detail = "FAILED", false, "Executing source changed during repository context observation"
		return result, records
	}
	if result.Passed {
		if result.Status != "PASSED" || len(runner.records) != 1 ||
			!reflect.DeepEqual(runner.records[0].Requirements, []string{id}) ||
			runner.records[0].ImplementationSHA != source.SHA || runner.records[0].Assertions["closure_complete"] != "false" {
			result.Status, result.Passed, result.Detail = "FAILED", false, "Canonical evidence escaped the selected repository scope"
			return result, records
		}
		records = runner.records
	}
	return result, records
}

func repositoryContextArtifacts(directory string) ([]EvidenceArtifact, error) {
	var artifacts = []EvidenceArtifact{}
	var err = filepath.WalkDir(directory, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("repository context artifact is not a regular file")
		}
		var data, readErr = os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		artifacts = append(artifacts, EvidenceArtifact{Path: path, SHA256: finalProvenanceDigest(data)})
		return nil
	})
	return artifacts, err
}
