package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestSchemaGenerationProductionEvidence(t *testing.T) {
	all, err := LoadAllContracts("", "", "")
	if err != nil {
		t.Fatal(err)
	}
	selected := &ContractFile{}
	for _, c := range all.Acceptance.Cases {
		if c.ID == "U02" {
			selected.Cases = append(selected.Cases, c)
		}
	}
	selected.CaseCount = len(selected.Cases)
	if selected.CaseCount != 1 {
		t.Fatal("missing immutable U02 contract")
	}
	contracts := &ContractsSet{Acceptance: selected, Repair: &RepairContractFile{}, Gates: &GatesContractFile{}}
	runner := NewRunner()
	runner.runSchemaGenerationRequirement()
	if len(runner.results) != 1 || len(runner.records) != 2 || len(runner.observations) != 0 {
		t.Fatalf("unexpected generation scope: results=%d records=%d observations=%d", len(runner.results), len(runner.records), len(runner.observations))
	}
	c := selected.Cases[0]
	result := runner.results["U02"]
	if !result.Passed || result.Status != "PASSED" || result.Requirement != c.Requirement || result.TestLevel != c.MinimumTestLevel || !reflect.DeepEqual(result.ExecutedLevels, []string{"unit", "generation"}) {
		t.Fatalf("U02 did not execute its contract: %+v", result)
	}
	tests := schemaProductionTests["U02"]
	for _, record := range runner.records {
		if !reflect.DeepEqual(record.Requirements, []string{"U02"}) || record.ImplementationSHA != runner.implSHA || record.Tier != "unit" && record.Tier != "generation" || record.Result != "passed" || record.ExitCode != 0 || record.TestID != "github.com/electrikmilk/cherri:"+tests[0] || !reflect.DeepEqual(record.Command, productionTestCommand(tests)) || !strings.Contains(record.Detail, tests[0]) {
			t.Fatalf("detached generation receipt: %+v", record)
		}
	}
	manifest := &EvidenceManifest{SchemaVersion: "1", ImplementationSHA: runner.implSHA, Records: runner.records}
	report, err := ValidateEvidenceManifest(manifest, contracts, "local")
	if err != nil || report.PassedCases != 1 || report.FailedCases != 0 || report.SkippedCases != 0 || report.ClosureComplete {
		t.Fatalf("bounded U02 report invalid/expanded: %+v %v", report, err)
	}
	for _, mutation := range []string{"wrong_producer", "missing_generation", "wrong_contract"} {
		broken := *manifest
		broken.Records = append([]EvidenceRecord{}, manifest.Records...)
		switch mutation {
		case "wrong_producer":
			broken.Records[0].TestID = "tools/language-acceptance:runUpstream"
		case "missing_generation":
			broken.Records = nil
			for _, record := range manifest.Records {
				if record.Tier != "generation" {
					broken.Records = append(broken.Records, record)
				}
			}
		case "wrong_contract":
			broken.Records[0].Requirements = []string{"U01"}
		}
		if _, err := ValidateEvidenceManifest(&broken, contracts, "local"); err == nil {
			t.Errorf("%s mutation minted evidence", mutation)
		}
	}
	auditPath := filepath.Join(t.TempDir(), "audit.json")
	if err := writeExecutionAudit(runner, all, auditPath); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(auditPath)
	if err != nil {
		t.Fatal(err)
	}
	var audit struct {
		ClosureComplete bool                `json:"closure_complete"`
		Rows            []ExecutionAuditRow `json:"rows"`
	}
	if err := json.Unmarshal(raw, &audit); err != nil {
		t.Fatal(err)
	}
	if audit.ClosureComplete || len(audit.Rows) != 179 {
		t.Fatal("bounded producer altered formal accounting")
	}
	for _, row := range audit.Rows {
		if row.ID == "U02" {
			if row.Status != "PASS" || !row.PositiveAndNegative || !reflect.DeepEqual(row.TestNames, tests) {
				t.Fatalf("lost U02 producer: %+v", row)
			}
		} else if row.Status == "PASS" {
			t.Fatalf("unexecuted requirement inherited U02 success: %+v", row)
		}
	}
	status, statusErr := exec.Command("git", "-C", resolveRepoRoot(), "status", "--porcelain", "--untracked-files=normal").Output()
	receipt, err := json.Marshal(map[string]any{"source_sha": runner.implSHA, "source_tree_clean": statusErr == nil && len(status) == 0, "scope": "Only U02 actual production generation and causal mutation checks; no platform or release closure", "report": report, "records": runner.records})
	if err != nil {
		t.Fatal(err)
	}
	t.Log("P15_SCHEMA_GENERATION_RECEIPT:" + string(receipt))
}

func TestSchemaPropagationProductionEvidence(t *testing.T) {
	all, err := LoadAllContracts("", "", "")
	if err != nil {
		t.Fatal(err)
	}
	selected := &ContractFile{}
	for _, c := range all.Acceptance.Cases {
		if c.ID == "U03" {
			selected.Cases = append(selected.Cases, c)
		}
	}
	selected.CaseCount = len(selected.Cases)
	if selected.CaseCount != 1 {
		t.Fatal("missing immutable U03 contract")
	}
	runner := NewRunner()
	runner.runSchemaPropagationRequirement()
	manifest := &EvidenceManifest{SchemaVersion: "1", ImplementationSHA: runner.implSHA, Records: runner.records}
	contracts := &ContractsSet{Acceptance: selected, Repair: &RepairContractFile{}, Gates: &GatesContractFile{}}
	report, err := ValidateEvidenceManifest(manifest, contracts, "local")
	// Keep failed producer records and validation reports before any assertion
	// can terminate the test. Retention does not change their acceptance status.
	retainOriginalLocalEvidence(t, runner, report)
	result := runner.results["U03"]
	c := selected.Cases[0]
	if !result.Passed || result.Requirement != c.Requirement || result.TestLevel != c.MinimumTestLevel || len(runner.records) != 1 {
		t.Fatalf("invalid propagation evidence: %+v", result)
	}
	record := runner.records[0]
	if record.TestID != "github.com/electrikmilk/cherri:TestUpstreamPropagationRehearsal" || record.ImplementationSHA != runner.implSHA || record.Tier != "integration" || !reflect.DeepEqual(record.Command, productionTestCommand(schemaProductionTests["U03"])) {
		t.Fatalf("detached propagation receipt: %+v", record)
	}
	if err != nil || report == nil || report.PassedCases != 1 || report.ClosureComplete {
		t.Fatalf("invalid bounded U03 report: %+v %v", report, err)
	}
	t.Logf("P15_SCHEMA_PROPAGATION_RECEIPT: source=%s; actual generation/analyzer/service/facet rejection and restore; integration=PASS; release=false", runner.implSHA)
}

func TestSchemaPropagationRetainsFailedProducerEvidence(t *testing.T) {
	var executable, err = os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var directory = t.TempDir()
	var ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var command = exec.CommandContext(ctx, executable, "-test.run=^TestSchemaPropagationProductionEvidence$", "-test.v")
	// Removing PATH makes the real producer command fail to start. The child
	// must preserve that failure, never a simulated successful producer record.
	command.Env = append(os.Environ(), "PATH=", namedProductionEvidenceDirectory+"="+directory)
	var output, processErr = command.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("failed-producer control timed out: %v", ctx.Err())
	}
	if processErr == nil || !strings.Contains(string(output), "invalid propagation evidence") {
		t.Fatalf("producer launch failure did not fail the original assertion: %v\n%s", processErr, output)
	}
	if !strings.Contains(string(output), "P15_RETAINED_LOCAL_EVIDENCE_JSON:") {
		t.Fatalf("failed producer lost its retained log entry:\n%s", output)
	}
	var paths, globErr = filepath.Glob(filepath.Join(directory, "original-local-records-*", "original-local-evidence.json"))
	if globErr != nil || len(paths) != 1 {
		t.Fatalf("failed producer did not retain exactly one evidence file: %v %v", paths, globErr)
	}
	var raw, readErr = os.ReadFile(paths[0])
	if readErr != nil {
		t.Fatal(readErr)
	}
	var retained retainedLocalEvidence
	if err := json.Unmarshal(raw, &retained); err != nil {
		t.Fatal(err)
	}
	var result = retained.Results["U03"]
	if retained.ParentTest != "TestSchemaPropagationProductionEvidence" || result.Passed || result.Status != "FAILED" || len(retained.Records) != 1 {
		t.Fatalf("failed U03 result was lost or promoted: %+v", retained)
	}
	var record = retained.Records[0]
	if record.Result != "failed" || record.ExitCode == 0 || !reflect.DeepEqual(record.Requirements, []string{"U03"}) {
		t.Fatalf("failed U03 record was lost or promoted: %+v", record)
	}
	if retained.Report == nil || retained.Report.PassedCases != 0 || retained.Report.FailedCases != 1 || retained.Report.ClosureComplete {
		t.Fatalf("failed U03 validation report was lost or promoted: %+v", retained.Report)
	}
}
