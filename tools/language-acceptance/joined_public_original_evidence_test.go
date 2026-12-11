package main

import (
	"os"
	"reflect"
	"testing"
)

// These entrypoints execute the existing complete local producers. Each gate
// retains its original native requirements and remains pending those tiers.
func TestBRG25JoinedPublicOriginalEvidence(t *testing.T) {
	joinedPublicOriginalEvidence(t, "BRG25")
}

func TestBRG27JoinedPublicOriginalEvidence(t *testing.T) {
	joinedPublicOriginalEvidence(t, "BRG27")
}

func joinedPublicOriginalEvidence(t *testing.T, id string) {
	t.Helper()
	all, err := LoadAllContracts("", "", "")
	if err != nil {
		t.Fatal(err)
	}
	selected := &ContractsSet{
		Acceptance: &ContractFile{},
		Repair:     &RepairContractFile{},
		Gates:      &GatesContractFile{},
	}
	for _, gate := range all.Gates.Gates {
		if gate.ID == id {
			selected.Gates.Gates = append(selected.Gates.Gates, gate)
		}
	}
	selected.Gates.GateCount = len(selected.Gates.Gates)
	if selected.Gates.GateCount != 1 {
		t.Fatal("missing immutable joined gate", id)
	}
	spec, found := joinedPublicScenarios[id]
	if !found || !spec.matches(selected.Gates.Gates[0]) {
		t.Fatal("joined producer differs from immutable gate", id)
	}

	runner := NewRunner()
	runner.artifactDir = os.Getenv("CHERRI_JOINED_PUBLIC_EVIDENCE_OUTPUT")
	if runner.artifactDir == "" {
		runner.artifactDir = t.TempDir()
	}
	runner.runRecoveryGates(selected.Gates)
	manifest := &EvidenceManifest{
		SchemaVersion: "1", ImplementationSHA: runner.implSHA, Records: runner.records,
	}
	report, validationErr := ValidateEvidenceManifest(manifest, selected, "local")
	// Keep actual failure records and original reports too. The existing
	// serializer does not create or promote records or rewrite their source.
	retainOriginalLocalEvidence(t, runner, report)
	if validationErr != nil || report == nil || report.TotalCases != 1 ||
		report.PassedCases != 0 || report.FailedCases != 0 ||
		report.SkippedCases != 1 || report.ClosureComplete {
		t.Fatalf("joined local evidence rejected or expanded: %+v %v", report, validationErr)
	}
	result, exists := runner.results[id]
	if !exists || len(runner.results) != 1 || result.Passed ||
		result.Status != "PENDING_EXTERNAL" ||
		!reflect.DeepEqual(result.ExecutedLevels, spec.LocalTiers) {
		t.Fatalf("unproved native scope escaped %s: %+v", id, runner.results)
	}
	if len(runner.records) != len(spec.LocalTiers) || len(runner.observations) != 0 {
		t.Fatal("missing or unrelated joined records", id)
	}
	for _, record := range runner.records {
		if !reflect.DeepEqual(record.Requirements, []string{id}) ||
			record.ImplementationSHA != runner.implSHA ||
			record.Result != "passed" || record.ExitCode != 0 {
			t.Fatalf("detached or failed original joined record: %+v", record)
		}
	}
	t.Logf("%s complete original local process bundle retained on %s; native tiers remain pending; full179=false", id, runner.implSHA)
}
