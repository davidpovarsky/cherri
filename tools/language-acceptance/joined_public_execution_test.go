package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// These are intake/metadata controls only. They do not execute a compiler,
// fabricate production evidence, or grant any native requirement credit.
func joinedPublicContractForTest(t *testing.T, id string) RecoveryGate {
	t.Helper()
	all, err := LoadAllContracts("", "", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range all.Gates.Gates {
		if g.ID == id {
			return g
		}
	}
	t.Fatal("immutable gate absent", id)
	return RecoveryGate{}
}
func TestJoinedPublicInventoryMatchesImmutableContracts(t *testing.T) {
	counts := map[string]map[string]int{"BRG25": {"routes": 58}, "BRG27": {"lsp": 18, "mobile": 18}}
	for id, spec := range joinedPublicScenarios {
		t.Run(id, func(t *testing.T) {
			if !spec.matches(joinedPublicContractForTest(t, id)) {
				t.Fatal("joined producer changed its original requirement")
			}
			if len(spec.testIDs()) != len(spec.tests()) {
				t.Fatal("producer identity inventory differs")
			}
			for _, step := range spec.Steps {
				if len(step.Events) != counts[id][step.Name] || !sort.StringsAreSorted(step.Events) {
					t.Fatal("exact named child inventory changed", id, step.Name)
				}
				seen := map[string]bool{}
				for _, event := range step.Events {
					if seen[event] {
						t.Fatal("duplicate required event")
					}
					seen[event] = true
					owned := false
					for _, parent := range step.Tests {
						if !strings.HasPrefix(parent, spec.Prefix) {
							t.Fatal("foreign test family")
						}
						owned = owned || event == parent || strings.HasPrefix(event, parent+"/")
					}
					if !owned {
						t.Fatal("foreign required child", event)
					}
				}
				for _, parent := range step.Tests {
					if !seen[parent] {
						t.Fatal("missing parent")
					}
				}
			}
			for _, tier := range spec.LocalTiers {
				step, found := spec.tierStep(tier)
				if !found || len(step.Tests) == 0 {
					t.Fatal("local tier has no exact command")
				}
				if tier == "ios-build" || tier == "ios-ui" {
					t.Fatal("Go producer claimed native tier")
				}
			}
			paths := joinedPublicSourcePaths(id)
			if len(paths) == 0 || !sort.StringsAreSorted(paths) {
				t.Fatal("unsorted or empty immutable source inventory")
			}
			for i := 1; i < len(paths); i++ {
				if paths[i] == paths[i-1] {
					t.Fatal("duplicate source path")
				}
			}
		})
	}
}
func TestJoinedPublicGateCannotCloseFromLocalTiers(t *testing.T) {
	for id, spec := range joinedPublicScenarios {
		t.Run(id, func(t *testing.T) {
			runner := &Runner{results: map[string]CaseResult{}}
			runner.Record(id, "recovery_gate", spec.Title, strings.Join(spec.RequiredTiers, "+"), spec.LocalTiers, true, "PASSED", "metadata-only control")
			got := runner.results[id]
			if got.Passed || got.Status != "PENDING_EXTERNAL" || !reflect.DeepEqual(got.ExecutedLevels, spec.LocalTiers) {
				t.Fatalf("local metadata closed joined native requirement: %+v", got)
			}
			for _, record := range runner.records {
				if record.Tier == "ios-build" || record.Tier == "ios-ui" {
					t.Fatal("native record was manufactured")
				}
			}
		})
	}
}
func TestJoinedPublicRequirementRejectsChangedContract(t *testing.T) {
	for id := range joinedPublicScenarios {
		for _, fault := range []string{"title", "scenario", "expected", "tiers", "prefix", "mandatory"} {
			t.Run(id+"/"+fault, func(t *testing.T) {
				gate := joinedPublicContractForTest(t, id)
				switch fault {
				case "title":
					gate.Title += " changed"
				case "scenario":
					gate.Scenario += " changed"
				case "expected":
					gate.ExpectedObservation += " changed"
				case "tiers":
					gate.MinimumEvidenceTiers = []string{"integration"}
				case "prefix":
					gate.ProposedTestPrefix = "TestUnrelated"
				case "mandatory":
					gate.Mandatory = false
				}
				runner := &Runner{results: map[string]CaseResult{}}
				if !runner.runJoinedPublicRequirement(gate) || runner.results[id].Status != "FAILED" || len(runner.records) != 0 {
					t.Fatal("changed contract reached production or gained a record")
				}
			})
		}
	}
}
func TestJoinedPublicRecordRejectsDetachedScope(t *testing.T) {
	for id, spec := range joinedPublicScenarios {
		for _, tier := range spec.LocalTiers {
			step, _ := spec.tierStep(tier)
			original := EvidenceRecord{Requirements: []string{id}, Tier: tier, TestID: step.PackageID + ":" + step.Tests[0],
				Command: editorContractCommand(step), ImplementationSHA: strings.Repeat("a", 40), ExitCode: 0, Result: "passed",
				Assertions: map[string]string{"joined_public_contract": spec.binding(), "scope": spec.Scope}}
			if err := validateJoinedPublicRecord(id, original, nil); err == nil || !strings.Contains(err.Error(), "complete state process artifact set") {
				t.Fatalf("plausible metadata must still require real originals: %v", err)
			}
			for _, fault := range []string{"result", "exit", "requirement", "producer", "command", "scope", "inventory", "tier", "native_relabel"} {
				t.Run(id+"/"+tier+"/"+fault, func(t *testing.T) {
					var changed EvidenceRecord
					raw, _ := json.Marshal(original)
					if err := json.Unmarshal(raw, &changed); err != nil {
						t.Fatal(err)
					}
					switch fault {
					case "result":
						changed.Result = "failed"
					case "exit":
						changed.ExitCode = 1
					case "requirement":
						changed.Requirements = append(changed.Requirements, "E01")
					case "producer":
						changed.TestID += "/unselected"
					case "command":
						changed.Command = append(changed.Command, "-short")
					case "scope":
						changed.Assertions["scope"] = "partial probe"
					case "inventory":
						delete(changed.Assertions, "joined_public_contract")
					case "tier":
						changed.Tier = "repository"
					case "native_relabel":
						changed.Tier = "ios-ui"
					}
					if err := validateJoinedPublicRecord(id, changed, nil); err == nil {
						t.Fatal("detached metadata accepted")
					}
				})
			}
		}
	}
}

func TestJoinedPublicStdoutLimitRequiresExactProducer(t *testing.T) {
	step := joinedPublicScenarios["BRG25"].Steps[0]
	command := editorContractCommand(step)
	prefix := joinedPublicPrefix("BRG25", "routes")
	if joinedPublicStdoutLimit("BRG25", prefix, command) != joinedPublicBRG25StdoutLimit {
		t.Fatal("complete original BRG25 stdout lost its bounded capacity")
	}
	for _, fault := range []string{"requirement", "role", "command", "partial_command"} {
		t.Run(fault, func(t *testing.T) {
			id, role := "BRG25", prefix
			args := append([]string{}, command...)
			switch fault {
			case "requirement":
				id = "BRG27"
			case "role":
				role += "-stderr"
			case "command":
				args = append(args, "-short")
			case "partial_command":
				args = args[:len(args)-1]
			}
			if joinedPublicStdoutLimit(id, role, args) != loopProcessOutputLimit {
				t.Fatal("unselected producer inherited BRG25 stdout capacity")
			}
		})
	}
	want := map[string]int64{prefix + "-go.jsonl": joinedPublicBRG25StdoutLimit}
	if !reflect.DeepEqual(joinedPublicArtifactLimits("BRG25"), want) ||
		len(joinedPublicArtifactLimits("BRG27")) != 0 || len(joinedPublicArtifactLimits("unknown")) != 0 {
		t.Fatal("BRG25 exception escaped its single exact stdout artifact")
	}
}

// These are byte-retention and corruption controls, not production receipts.
func TestJoinedPublicArtifactSizeAndIntegrityBoundaries(t *testing.T) {
	prefix := joinedPublicPrefix("BRG25", "routes")
	for _, tc := range []struct {
		name, suffix string
		size         int
		scoped       bool
		accept       bool
	}{
		{"ordinary_exact", "-go.jsonl", loopProcessOutputLimit, false, true},
		{"ordinary_over", "-go.jsonl", loopProcessOutputLimit + 1, false, false},
		{"BRG25_full_stdout", "-go.jsonl", loopProcessOutputLimit + 1, true, true},
		{"BRG25_exact", "-go.jsonl", joinedPublicBRG25StdoutLimit, true, true},
		{"BRG25_over", "-go.jsonl", joinedPublicBRG25StdoutLimit + 1, true, false},
		{"receipt_stays_bounded", "-process.json", loopProcessOutputLimit + 1, true, false},
		{"stderr_stays_bounded", "-stderr.log", loopProcessOutputLimit + 1, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			directory := t.TempDir()
			names := editorContractArtifacts(prefix)
			var artifacts []EvidenceArtifact
			payloads := map[string][]byte{}
			for _, name := range names {
				raw := []byte("{}\n")
				if name == prefix+tc.suffix {
					raw = bytes.Repeat([]byte{'x'}, tc.size)
				}
				path := filepath.Join(directory, name)
				if err := os.WriteFile(path, raw, 0600); err != nil {
					t.Fatal(err)
				}
				payloads[name] = raw
				artifacts = append(artifacts, EvidenceArtifact{Path: path, SHA256: editorSHA(raw)})
			}
			var actual map[string][]byte
			var err error
			if tc.scoped {
				actual, err = stateReadArtifactsWithLimits(artifacts, names, joinedPublicArtifactLimits("BRG25"))
			} else {
				actual, err = stateReadArtifacts(artifacts, names)
			}
			if (err == nil) != tc.accept {
				t.Fatalf("unexpected bounded intake result: %v", err)
			}
			if tc.accept && !reflect.DeepEqual(actual, payloads) {
				t.Fatal("retained complete original bytes changed")
			}
			if !tc.accept {
				return
			}
			for _, fault := range []string{"digest", "missing", "duplicate", "foreign"} {
				t.Run(fault, func(t *testing.T) {
					changed := append([]EvidenceArtifact{}, artifacts...)
					switch fault {
					case "digest":
						changed[1].SHA256 = strings.Repeat("0", 64)
					case "missing":
						changed = changed[:len(changed)-1]
					case "duplicate":
						changed[1] = changed[0]
					case "foreign":
						changed[1].Path = filepath.Join(directory, "foreign.jsonl")
					}
					if _, err := stateReadArtifactsWithLimits(changed, names, joinedPublicArtifactLimits("BRG25")); err == nil {
						t.Fatal("scoped capacity accepted detached original bytes")
					}
				})
			}
		})
	}
}
