package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// These controls exercise map construction and deliberately unverified records.
// They do not execute a compiler, native producer, replay child, or final gate.
func finalNativeMappingViewBytes(t *testing.T, doc *RequirementsEvidenceMapFile) []byte {
	t.Helper()
	value := *doc
	value.GeneratedAt = ""
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestFinalNativeMappingRecordOrderAndContractIndependence(t *testing.T) {
	contracts, err := LoadAllContracts("", "", "")
	if err != nil {
		t.Fatal(err)
	}
	inventory, err := BuildRequirementsEvidenceMap(contracts)
	if err != nil {
		t.Fatal(err)
	}
	before := finalNativeMappingViewBytes(t, inventory)
	final, err := BuildFinalNativeRequirementsEvidenceMap(contracts)
	if err != nil {
		t.Fatal(err)
	}
	if inventory.TotalRequirements != 179 || final.TotalRequirements != 179 ||
		len(inventory.Records) != 179 || len(final.Records) != 179 || len(final.Mappings) != 179 {
		t.Fatal("final view changed the complete original obligation inventory")
	}
	for i, original := range inventory.Records {
		row := final.Records[i]
		if row.ID != original.ID || row.Type != original.Type || row.Title != original.Title ||
			!reflect.DeepEqual(row.RequiredTiers, original.RequiredTiers) ||
			!reflect.DeepEqual(row, final.Mappings[row.ID]) {
			t.Fatal("final view changed contract order, identity, tiers, or public record equality", original.ID)
		}
		if finalNativeRequirementTestID(row.ID) == "" && !reflect.DeepEqual(row, original) {
			t.Fatal("final native overlay changed an unrelated obligation", row.ID)
		}
	}
	if !reflect.DeepEqual(before, finalNativeMappingViewBytes(t, inventory)) {
		t.Fatal("final construction changed an already-built inventory")
	}
}

func TestFinalNativeMappingConstructionOrderAndMutableIsolation(t *testing.T) {
	for _, order := range []string{"inventory_then_final", "final_then_inventory", "mutated_final_then_inventory"} {
		t.Run(order, func(t *testing.T) {
			contracts, err := LoadAllContracts("", "", "")
			if err != nil {
				t.Fatal(err)
			}
			baseline, err := BuildRequirementsEvidenceMap(contracts)
			if err != nil {
				t.Fatal(err)
			}
			before := finalNativeMappingViewBytes(t, baseline)
			var inventory, final *RequirementsEvidenceMapFile
			if order == "inventory_then_final" {
				inventory, err = BuildRequirementsEvidenceMap(contracts)
				if err == nil {
					final, err = BuildFinalNativeRequirementsEvidenceMap(contracts)
				}
			} else {
				final, err = BuildFinalNativeRequirementsEvidenceMap(contracts)
				if err == nil && order == "mutated_final_then_inventory" {
					row := final.Mappings["RP15"]
					row.RequiredTiers[0] = "synthetic-mutated-tier"
					row.TestIDs[0] = "synthetic-mutated-producer"
					row.RequiredAssertions["synthetic"] = "mutated"
					row.RequiredUIAssertions["synthetic"] = "mutated"
					row.FixtureIdentities[0] = "synthetic-mutated-source"
					row.Assertions[0] = "synthetic-mutated-assertion"
					row.ResultReferences[0] = "synthetic-mutated-reference"
				}
				if err == nil {
					inventory, err = BuildRequirementsEvidenceMap(contracts)
				}
			}
			if err != nil || final == nil || inventory == nil {
				t.Fatal("constructor failed", err)
			}
			if !reflect.DeepEqual(before, finalNativeMappingViewBytes(t, baseline)) ||
				!reflect.DeepEqual(before, finalNativeMappingViewBytes(t, inventory)) {
				t.Fatal("final construction or caller mutation contaminated an independent inventory")
			}
			row := inventory.Mappings["RP15"]
			if !reflect.DeepEqual(row.TestIDs, combinedArithmeticScenarios["RP15"].testIDs()) ||
				len(row.RequiredAssertions) != 0 {
				t.Fatal("local scenario inherited a final runtime producer or assertion")
			}
		})
	}
}

func TestFinalNativeMappingAuthorizationStillRequiresOriginalReplay(t *testing.T) {
	t.Setenv("CHERRI_FINAL_GATES_EXPECTED", "")
	t.Setenv("CHERRI_FINAL_GATES_EXPECTED_SHA256", "")
	t.Setenv("CHERRI_FINAL_GATES_MANIFEST", "")
	_, contracts := combinedArithmeticSelectedContracts(t, "RP15")
	for _, control := range []struct {
		name, testID, tier, cause string
		authorized                bool
	}{
		{"dedicated_label_without_originals", "native-complete149:RP15", "ios-runtime", "FINAL_NATIVE_INDEPENDENT_CONTEXT_UNAVAILABLE", true},
		{"related_requirement_label", "native-complete149:RP17", "ios-runtime", "FINAL_NATIVE_RECORD_NOT_DEDICATED", false},
		{"historical_poc_label", "ios27-runtime-poc:numbers", "ios-runtime", "FINAL_NATIVE_RECORD_NOT_DEDICATED", false},
		{"borrowed_child_label", "native-complete149:RP15/borrowed", "ios-runtime", "FINAL_NATIVE_RECORD_NOT_DEDICATED", true},
		{"native_label_on_local_tier", "native-complete149:RP15", "unit", "detached complete combined combined-arithmetic scenario RP15", true},
	} {
		t.Run(control.name, func(t *testing.T) {
			original := []byte("{}\n")
			path := filepath.Join(t.TempDir(), "final-required-gates.original.json")
			if err := os.WriteFile(path, original, 0600); err != nil {
				t.Fatal(err)
			}
			source := strings.Repeat("a", 40)
			record := EvidenceRecord{
				EvidenceID: "synthetic-unverified-native-RP15", Requirements: []string{"RP15"},
				ImplementationSHA: source, Tier: control.tier, TestID: control.testID,
				Command: []string{"internal", finalNativeRoutingSchema, "RP15"}, Result: "passed",
				Assertions: finalNativeRoutingAssertions("RP15"),
				Artifacts:  []EvidenceArtifact{{Path: path, SHA256: ciIdentityDigest(original)}},
			}
			manifest := &EvidenceManifest{SchemaVersion: "1", ImplementationSHA: source, Records: []EvidenceRecord{record}}
			report, err := ValidateEvidenceManifest(manifest, contracts, "local")
			if err == nil || report == nil || !strings.Contains(err.Error(), control.cause) {
				t.Fatal("unverified native label missed its original rejection boundary", err)
			}
			unauthorized := strings.Contains(err.Error(), "is not authorized for requirement RP15")
			if unauthorized == control.authorized {
				t.Fatal("final-view producer authorization differs from its exact declared boundary", err)
			}
			if report.PassedCases != 0 || report.ClosureComplete || len(report.Results) != 1 ||
				report.Results[0].Passed || report.Results[0].Status != "FAILED" || len(report.Results[0].ExecutedLevels) != 0 {
				t.Fatal("unverified native or borrowed labels gained local/runtime acceptance", report)
			}
		})
	}
}
