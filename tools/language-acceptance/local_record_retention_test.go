package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type retainedLocalEvidence struct {
	Source     string                `json:"source"`
	ParentTest string                `json:"parent_test"`
	Report     *AcceptanceReport     `json:"report"`
	Results    map[string]CaseResult `json:"results"`
	Records    []EvidenceRecord      `json:"records"`
}

// Keep the records produced by the existing runner and strict local intake.
// This serializer does not create records, change their source, or grant tiers.
func retainOriginalLocalEvidence(t *testing.T, runner *Runner, report *AcceptanceReport) {
	t.Helper()
	proof := retainedLocalEvidence{
		Source: runner.implSHA, ParentTest: t.Name(), Report: report,
		Results: runner.results, Records: runner.records,
	}
	raw, err := json.Marshal(proof)
	if err != nil {
		t.Fatal(err)
	}
	if directory := os.Getenv(namedProductionEvidenceDirectory); directory != "" {
		if _, err := writeRetainedLocalEvidence(directory, raw); err != nil {
			t.Fatal(err)
		}
	}
	t.Log("P15_RETAINED_LOCAL_EVIDENCE_JSON:" + string(raw))
}

// The workflow already retains the named-production directory. Each invocation
// uses a new private directory and never replaces another producer's evidence.
func writeRetainedLocalEvidence(directory string, raw []byte) (string, error) {
	owned, err := os.MkdirTemp(directory, "original-local-records-")
	if err != nil {
		return "", err
	}
	path := filepath.Join(owned, "original-local-evidence.json")
	if err := os.WriteFile(path, append(append([]byte(nil), raw...), '\n'), 0600); err != nil {
		return "", err
	}
	return path, nil
}

func runRetainedOriginalLocalRequirements(t *testing.T, ids []string, execute func(*Runner)) {
	t.Helper()
	all, err := LoadAllContracts("", "", "")
	if err != nil {
		t.Fatal(err)
	}
	wanted := make(map[string]bool, len(ids))
	for _, id := range ids {
		if wanted[id] {
			t.Fatal("duplicate original requirement", id)
		}
		wanted[id] = true
	}
	selected := &ContractFile{}
	for _, c := range all.Acceptance.Cases {
		if wanted[c.ID] {
			selected.Cases = append(selected.Cases, c)
		}
	}
	selected.CaseCount = len(selected.Cases)
	if selected.CaseCount != len(ids) {
		t.Fatal("missing immutable local requirement")
	}

	runner := NewRunner()
	execute(runner)
	manifest := &EvidenceManifest{SchemaVersion: "1", ImplementationSHA: runner.implSHA, Records: runner.records}
	contracts := &ContractsSet{Acceptance: selected, Repair: &RepairContractFile{}, Gates: &GatesContractFile{}}
	report, validationErr := ValidateEvidenceManifest(manifest, contracts, "local")
	// Preserve the actual report and records even when the original producer or
	// validator reports a failure. Retention never substitutes for the checks.
	retainOriginalLocalEvidence(t, runner, report)
	if validationErr != nil || report == nil || report.PassedCases != len(ids) ||
		report.FailedCases != 0 || report.SkippedCases != 0 || report.ClosureComplete {
		t.Fatalf("original bounded local requirements failed: %+v %v", report, validationErr)
	}
	if len(runner.results) != len(ids) {
		t.Fatal("unrelated requirement was executed")
	}
	var expectedRecords int
	for _, c := range selected.Cases {
		result := runner.results[c.ID]
		if !result.Passed || result.Requirement != c.Requirement || result.TestLevel != c.MinimumTestLevel {
			t.Fatalf("original contract mismatch for %s: %+v", c.ID, result)
		}
		expectedRecords += len(parseRequiredTiers(c.MinimumTestLevel))
	}
	if len(runner.records) != expectedRecords {
		t.Fatal("missing or duplicate original local records")
	}
	for _, record := range runner.records {
		if len(record.Requirements) != 1 || !wanted[record.Requirements[0]] || record.ImplementationSHA != runner.implSHA {
			t.Fatalf("unrelated or detached original record: %+v", record)
		}
	}
}

func TestCLILocalRequirementOriginalEvidence(t *testing.T) {
	runRetainedOriginalLocalRequirements(t, []string{"CL01", "CL02", "CL03"}, func(r *Runner) {
		r.runCLI()
	})
}

func TestNumberDiagnosticOriginalEvidence(t *testing.T) {
	runRetainedOriginalLocalRequirements(t, []string{"N02"}, func(r *Runner) {
		r.runNumberDiagnosticRequirement()
	})
}

func TestNativeImportEditOriginalEvidence(t *testing.T) {
	runRetainedOriginalLocalRequirements(t, []string{"R06", "R07"}, func(r *Runner) {
		r.runNativeImportEditRequirements()
	})
}

func TestRetainedLocalEvidencePreservesBytesAndCallerFiles(t *testing.T) {
	parent := t.TempDir()
	marker := filepath.Join(parent, "caller-data.json")
	before := []byte("Unrelated caller-owned original.\n")
	if err := os.WriteFile(marker, before, 0600); err != nil {
		t.Fatal(err)
	}
	// These failed fixture bytes exercise storage only and are never logged as
	// current-source acceptance records.
	raw := []byte(`{"source":"storage-control-only","records":[{"result":"failed"}],"report":null}`)
	first, err := writeRetainedLocalEvidence(parent, raw)
	if err != nil {
		t.Fatal(err)
	}
	second, err := writeRetainedLocalEvidence(parent, raw)
	if err != nil {
		t.Fatal(err)
	}
	if first == second || filepath.Dir(first) == filepath.Dir(second) {
		t.Fatal("another producer's evidence directory was reused")
	}
	for _, path := range []string{first, second} {
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, append(append([]byte(nil), raw...), '\n')) {
			t.Fatalf("original evidence bytes changed: %v", err)
		}
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatalf("evidence file mode changed: %v", err)
		}
		info, err = os.Stat(filepath.Dir(path))
		if err != nil || info.Mode().Perm() != 0700 {
			t.Fatalf("evidence directory mode changed: %v", err)
		}
	}
	after, err := os.ReadFile(marker)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("caller-owned data was changed")
	}
	if _, err := writeRetainedLocalEvidence(marker, raw); err == nil {
		t.Fatal("a file was accepted as an evidence directory")
	}
	after, err = os.ReadFile(marker)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("a failed retention attempt changed caller data")
	}
}
