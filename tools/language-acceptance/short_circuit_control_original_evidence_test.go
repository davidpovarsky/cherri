package main

import (
	"reflect"
	"testing"
)

// Invoke the existing complete F01 local producer and retain its real output.
// Unit/native structure evidence cannot establish Apple runtime behavior.
func TestF01ShortCircuitOriginalEvidence(t *testing.T) {
	all, err := LoadAllContracts("", "", "")
	if err != nil {
		t.Fatal(err)
	}
	selected := &ContractsSet{
		Acceptance: &ContractFile{},
		Repair:     &RepairContractFile{},
		Gates:      &GatesContractFile{},
	}
	for _, requirement := range all.Acceptance.Cases {
		if requirement.ID == "F01" {
			selected.Acceptance.Cases = append(selected.Acceptance.Cases, requirement)
		}
	}
	selected.Acceptance.CaseCount = len(selected.Acceptance.Cases)
	if selected.Acceptance.CaseCount != 1 {
		t.Fatal("missing immutable F01 contract")
	}
	runner := NewRunner()
	runner.runShortCircuitControlRequirement()
	manifest := &EvidenceManifest{
		SchemaVersion: "1", ImplementationSHA: runner.implSHA, Records: runner.records,
	}
	report, validationErr := ValidateEvidenceManifest(manifest, selected, "local")
	retainOriginalLocalEvidence(t, runner, report)
	if validationErr != nil || report == nil || report.TotalCases != 1 ||
		report.PassedCases != 0 || report.FailedCases != 0 ||
		report.SkippedCases != 1 || report.ClosureComplete {
		t.Fatalf("F01 local evidence rejected or expanded: %+v %v", report, validationErr)
	}
	result, found := runner.results["F01"]
	if !found || len(runner.results) != 1 || result.Passed ||
		result.Status != "PENDING_EXTERNAL" || result.TestLevel != "unit+native-structure+ios-runtime" ||
		!reflect.DeepEqual(result.ExecutedLevels, []string{"unit", "native-structure"}) {
		t.Fatalf("unproved F01 runtime scope escaped: %+v", runner.results)
	}
	if len(runner.records) != 2 || len(runner.observations) != 0 {
		t.Fatal("missing or unrelated F01 records")
	}
	for _, record := range runner.records {
		if !reflect.DeepEqual(record.Requirements, []string{"F01"}) ||
			record.ImplementationSHA != runner.implSHA ||
			record.Result != "passed" || record.ExitCode != 0 {
			t.Fatalf("detached or failed F01 record: %+v", record)
		}
	}
	t.Logf("F01 local results retained on %s. Signed runtime remains pending.", runner.implSHA)
}
