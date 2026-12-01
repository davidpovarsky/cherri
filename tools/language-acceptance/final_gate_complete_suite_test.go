package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These are synthetic shape/reconciliation controls. They neither execute a
// native workflow nor construct acceptable final runtime evidence: the full
// production intake must independently replay provider, owner and native bytes.
func completeNativeSuiteSyntheticCohort(t *testing.T, kind string) *completeNativeCohortObservation {
	t.Helper()
	requirements, count := completeNativeExpectedRequirements(kind)
	hash := func(s string) string { return finalProvenanceDigest([]byte("synthetic-unexecuted:" + s)) }
	pin := func(s string) completeNativeOriginal { return completeNativeOriginal{"synthetic/" + s, 1, hash(s)} }
	source := map[string]any{"commitSha": strings.Repeat("a", 40), "treeSha": strings.Repeat("b", 40), "sourceReceiptSHA256": hash("source")}
	receipt := pin("source")
	cohort := &completeNativeCohortObservation{Schema: completeNativeCohortSchema, Kind: kind, Source: source,
		CaseCount: count, Requirements: append([]string{}, requirements...), Cases: map[string]completeNativeCaseReceipt{},
		Originals:      map[string]completeNativeOriginal{"archive": pin("archive"), "buildResult": pin("build")},
		NativeIdentity: map[string]any{"runId": "synthetic-not-executed"},
		CustodyReceipt: pin("custody-" + kind), MaterialsOriginal: pin("materials-" + kind), ReplayOriginal: pin("replay-" + kind),
		BridgeInvocations: map[string]map[string]completeNativeOriginal{"materials": {"output": pin("materials-output")}, "replay": {"output": pin("replay-output")}}}
	var rows []any
	for i := 0; i < count; i++ {
		requirement := requirements[i%len(requirements)]
		if kind == "dedicated53" {
			requirement = "T01"
			if i >= 23 {
				requirement = "FN04"
			}
			if i >= 26 {
				requirement = "M02"
			}
		}
		caseID := fmt.Sprintf("synthetic_case_%03d", i)
		key := requirement + "/" + caseID + "/canonical"
		raw := map[string]completeNativeOriginal{"nativeTrace": pin("trace-" + key)}
		owner := map[string]any{"syntheticUnexecuted": true}
		semantics := map[string]any{"syntheticControlOnly": true, "nativeExecution": false}
		context := map[string]any{"fixtureId": key, "executionProtocol": completeNativeCohortProtocol(kind), "compilerCommitSha": source["commitSha"],
			"compilerTreeSha": source["treeSha"], "sourceReceiptSHA256": receipt.SHA256}
		row := completeNativeCaseReceipt{Key: key, Requirement: requirement, CaseID: caseID, VariantID: "canonical",
			Observation: pin("observation-" + key), Packet: pin("packet-" + key), SourceReceipt: receipt,
			Context: context, Dispatch: map[string]any{"syntheticUnexecuted": true}, Raw: raw,
			OwnerOriginals: owner, LibraryBindings: map[string]any{}, Semantics: semantics}
		result := map[string]any{"requirement": requirement, "caseId": caseID, "variantId": "canonical",
			"observationSHA256": row.Observation.SHA256, "nativeTraceSHA256": raw["nativeTrace"].SHA256,
			"ownerOriginals": owner, "semantics": semantics}
		if kind == "case" {
			row.Dialect = "legacy"
			row.BuildProfile = "Debug"
			result["dialect"] = row.Dialect
			result["buildProfile"] = row.BuildProfile
			result["originals"] = raw
		} else {
			row.Registry = map[string]any{"syntheticUnexecuted": true}
			row.WorkflowOriginals = map[string]any{"syntheticUnexecuted": true}
			result["key"] = key
			result["raw"] = raw
			result["workflowOriginals"] = row.WorkflowOriginals
			result["workflowRegistry"] = row.Registry
		}
		cohort.Cases[key] = row
		rows = append(rows, result)
	}
	schema, outcome, countKey := "cherri-native-complete-replay/1", "PASS_COMPLETE_21_SEMANTIC_REPLAY", "executionVariantCount"
	if kind == "dedicated53" {
		schema, outcome, countKey = "cherri-dedicated53-native-replay/1", "PASS_DEDICATED53_NATIVE_SEMANTICS", "caseCount"
	}
	cohort.ReplayResult = map[string]any{"schema": schema, "outcome": outcome, "source": source, "executionProtocol": completeNativeCohortProtocol(kind),
		countKey: count, "requirements": append([]string{}, requirements...), "cases": rows,
		"formalAcceptanceGranted": false, "fullSafeRuntimeContractVerified": false}
	if kind == "case" {
		cohort.ReplayResult["canonicalCaseCount"] = 122
	}
	// Use the same strict JSON number representation as actual parsed originals.
	var parsed completeNativeCohortObservation
	if err := completeNativeConvert(cohort, &parsed); err != nil {
		t.Fatal(err)
	}
	return &parsed
}
func completeNativeSuiteSyntheticSource() finalProvenanceSource {
	return finalProvenanceSource{Repository: "davidpovarsky/cherri", SHA: strings.Repeat("a", 40), Tree: strings.Repeat("b", 40)}
}
func TestCompleteNativeSuiteSemanticReceiptJoins(t *testing.T) {
	mutations := []struct {
		name   string
		change func(*completeNativeCohortObservation)
	}{
		{"cohort_schema", func(v *completeNativeCohortObservation) { v.Schema = "wrong" }},
		{"cohort_kind", func(v *completeNativeCohortObservation) { v.Kind = "wrong" }},
		{"cohort_count", func(v *completeNativeCohortObservation) { v.CaseCount-- }},
		{"missing_case", func(v *completeNativeCohortObservation) { delete(v.Cases, completeNativeSortedCaseKeys(v.Cases)[0]) }},
		{"requirement_duplicate", func(v *completeNativeCohortObservation) { v.Requirements[1] = v.Requirements[0] }},
		{"source", func(v *completeNativeCohortObservation) { v.Source["commitSha"] = strings.Repeat("d", 40) }},
		{"replay_protocol", func(v *completeNativeCohortObservation) { v.ReplayResult["executionProtocol"] = "wrong-protocol" }},
		{"case_protocol", func(v *completeNativeCohortObservation) {
			key := completeNativeSortedCaseKeys(v.Cases)[0]
			row := v.Cases[key]
			row.Context["executionProtocol"] = "wrong-protocol"
		}},
		{"replay_schema", func(v *completeNativeCohortObservation) { v.ReplayResult["schema"] = "wrong" }},
		{"replay_outcome", func(v *completeNativeCohortObservation) { v.ReplayResult["outcome"] = "PASS" }},
		{"replay_global_credit", func(v *completeNativeCohortObservation) { v.ReplayResult["formalAcceptanceGranted"] = true }},
		{"replay_full_credit", func(v *completeNativeCohortObservation) { v.ReplayResult["fullSafeRuntimeContractVerified"] = true }},
		{"missing_replay_case", func(v *completeNativeCohortObservation) {
			r := v.ReplayResult["cases"].([]any)
			v.ReplayResult["cases"] = r[1:]
		}},
		{"duplicate_replay_case", func(v *completeNativeCohortObservation) { r := v.ReplayResult["cases"].([]any); r[1] = r[0] }},
		{"replay_case_id", func(v *completeNativeCohortObservation) {
			v.ReplayResult["cases"].([]any)[0].(map[string]any)["caseId"] = "unobserved"
		}},
		{"replay_variant_id", func(v *completeNativeCohortObservation) {
			v.ReplayResult["cases"].([]any)[0].(map[string]any)["variantId"] = "unobserved"
		}},
		{"replay_trace", func(v *completeNativeCohortObservation) {
			v.ReplayResult["cases"].([]any)[0].(map[string]any)["nativeTraceSHA256"] = strings.Repeat("c", 64)
		}},
		{"replay_observation", func(v *completeNativeCohortObservation) {
			v.ReplayResult["cases"].([]any)[0].(map[string]any)["observationSHA256"] = strings.Repeat("c", 64)
		}},
		{"replay_owner", func(v *completeNativeCohortObservation) {
			v.ReplayResult["cases"].([]any)[0].(map[string]any)["ownerOriginals"] = map[string]any{}
		}},
		{"replay_semantics", func(v *completeNativeCohortObservation) {
			v.ReplayResult["cases"].([]any)[0].(map[string]any)["semantics"] = map[string]any{"changed": true}
		}},
		{"case_context", func(v *completeNativeCohortObservation) {
			key := completeNativeSortedCaseKeys(v.Cases)[0]
			row := v.Cases[key]
			row.Context["fixtureId"] = "changed"
		}},
		{"case_receipt_source", func(v *completeNativeCohortObservation) {
			key := completeNativeSortedCaseKeys(v.Cases)[0]
			row := v.Cases[key]
			row.SourceReceipt.SHA256 = strings.Repeat("d", 64)
			v.Cases[key] = row
		}},
		{"bridge_invocation_missing", func(v *completeNativeCohortObservation) { delete(v.BridgeInvocations, "replay") }},
		{"unretained_originals", func(v *completeNativeCohortObservation) { v.Originals = nil }},
	}
	for _, kind := range []string{"case", "dedicated53"} {
		t.Run(kind+"/synthetic_shape_positive", func(t *testing.T) {
			if err := completeNativeCohortShape(completeNativeSuiteSyntheticCohort(t, kind), kind, completeNativeSuiteSyntheticSource()); err != nil {
				t.Fatal(err)
			}
		})
		for _, test := range mutations {
			t.Run(kind+"/"+test.name, func(t *testing.T) {
				value := completeNativeSuiteSyntheticCohort(t, kind)
				test.change(value)
				if err := completeNativeCohortShape(value, kind, completeNativeSuiteSyntheticSource()); err == nil {
					t.Fatal("changed synthetic receipt admitted")
				}
			})
		}
	}
	for _, fault := range []string{"canonical_count", "dialect", "build_profile", "raw_originals"} {
		t.Run("case/"+fault, func(t *testing.T) {
			value := completeNativeSuiteSyntheticCohort(t, "case")
			row := value.ReplayResult["cases"].([]any)[0].(map[string]any)
			switch fault {
			case "canonical_count":
				value.ReplayResult["canonicalCaseCount"] = 121
			case "dialect":
				row["dialect"] = "v2"
			case "build_profile":
				row["buildProfile"] = "Release"
			case "raw_originals":
				row["originals"] = map[string]any{}
			}
			if err := completeNativeCohortShape(value, "case", completeNativeSuiteSyntheticSource()); err == nil {
				t.Fatal("changed149 receipt admitted")
			}
		})
	}
	for _, fault := range []string{"key", "raw", "workflowOriginals", "workflowRegistry", "requirement_distribution"} {
		t.Run("dedicated53/"+fault, func(t *testing.T) {
			value := completeNativeSuiteSyntheticCohort(t, "dedicated53")
			row := value.ReplayResult["cases"].([]any)[0].(map[string]any)
			if fault == "requirement_distribution" {
				key := completeNativeSortedCaseKeys(value.Cases)[0]
				one := value.Cases[key]
				one.Requirement = "M02"
				value.Cases[key] = one
			} else {
				row[fault] = map[string]any{}
			}
			if err := completeNativeCohortShape(value, "dedicated53", completeNativeSuiteSyntheticSource()); err == nil {
				t.Fatal("changed53 receipt admitted")
			}
		})
	}
}
func completeNativeSuiteSyntheticReceipt(t *testing.T, directory string,
	change func(string, *completeNativeCohortObservation)) *completeNativeSuiteObservation {
	t.Helper()
	value := &completeNativeSuiteObservation{Schema: completeNativeSuiteSchema, Source: completeNativeSuiteSyntheticSource(),
		CohortReceipts: map[string]completeNativeOriginal{}, CasesVerified: 202, RuntimeVerified: true,
		RequirementsVerified: append(append([]string{}, completeNative149Requirements...), completeNative53Requirements...)}
	for _, kind := range []string{"case", "dedicated53"} {
		cohort := completeNativeSuiteSyntheticCohort(t, kind)
		if change != nil {
			change(kind, cohort)
		}
		pin, err := completeNativeWriteDerived(directory, kind+".json", cohort)
		if err != nil {
			t.Fatal(err)
		}
		value.CohortReceipts[kind] = pin
	}
	return value
}
func TestCompleteNativeSuitePinnedReceiptComparison(t *testing.T) {
	t.Run("fresh_invocation_paths_only", func(t *testing.T) {
		before := completeNativeSuiteSyntheticReceipt(t, t.TempDir(), nil)
		after := completeNativeSuiteSyntheticReceipt(t, t.TempDir(), func(_ string, c *completeNativeCohortObservation) {
			c.CustodyReceipt.Path = "/new-private/custody"
			c.MaterialsOriginal.Path = "/new-private/materials"
			c.ReplayOriginal.Path = "/new-private/replay"
			c.BridgeInvocations["materials"]["process"] = completeNativeOriginal{"/new-private/process", 12, strings.Repeat("f", 64)}
		})
		if err := completeNativeCompareSuiteObservation(before, after); err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(after)
		if err != nil {
			t.Fatal(err)
		}
		if len(raw) > 4096 || strings.Contains(string(raw), "synthetic_case_") {
			t.Fatal("large cohort embedded in generic gate")
		}
	})
	for _, fault := range []string{"missing_receipt", "extra_receipt", "wrong_hash", "wrong_size", "same_receipt_both_kinds",
		"symlink", "changed_file", "runtime_false", "formal_credit", "wrong_count", "requirements", "source"} {
		t.Run(fault, func(t *testing.T) {
			value := completeNativeSuiteSyntheticReceipt(t, t.TempDir(), nil)
			pin := value.CohortReceipts["case"]
			switch fault {
			case "missing_receipt":
				delete(value.CohortReceipts, "case")
			case "extra_receipt":
				value.CohortReceipts["extra"] = pin
			case "wrong_hash":
				pin.SHA256 = strings.Repeat("e", 64)
				value.CohortReceipts["case"] = pin
			case "wrong_size":
				pin.Bytes++
				value.CohortReceipts["case"] = pin
			case "same_receipt_both_kinds":
				value.CohortReceipts["dedicated53"] = pin
			case "symlink":
				link := filepath.Join(t.TempDir(), "link")
				if err := os.Symlink(pin.Path, link); err != nil {
					t.Fatal(err)
				}
				pin.Path = link
				value.CohortReceipts["case"] = pin
			case "changed_file":
				if err := os.WriteFile(pin.Path, []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			case "runtime_false":
				value.RuntimeVerified = false
			case "formal_credit":
				value.FormalAcceptanceGranted = true
			case "wrong_count":
				value.CasesVerified = 201
			case "requirements":
				value.RequirementsVerified[0] = "V01"
			case "source":
				value.Source.SHA = strings.Repeat("e", 40)
			}
			if err := completeNativeHydrateSuiteObservation(value); err == nil {
				t.Fatal("invalid receipt hydrated")
			}
		})
	}
	for _, fault := range []string{"custody_digest", "materials_digest", "replay_digest", "selected_original", "native_identity", "case_library_selection"} {
		t.Run(fault, func(t *testing.T) {
			before := completeNativeSuiteSyntheticReceipt(t, t.TempDir(), nil)
			after := completeNativeSuiteSyntheticReceipt(t, t.TempDir(), func(_ string, c *completeNativeCohortObservation) {
				switch fault {
				case "custody_digest":
					c.CustodyReceipt.SHA256 = strings.Repeat("f", 64)
				case "materials_digest":
					c.MaterialsOriginal.SHA256 = strings.Repeat("f", 64)
				case "replay_digest":
					c.ReplayOriginal.SHA256 = strings.Repeat("f", 64)
				case "selected_original":
					p := c.Originals["archive"]
					p.Path = "synthetic/other"
					c.Originals["archive"] = p
				case "native_identity":
					c.NativeIdentity["runId"] = "another"
				case "case_library_selection":
					key := completeNativeSortedCaseKeys(c.Cases)[0]
					row := c.Cases[key]
					row.LibraryBindings["changed"] = true
					c.Cases[key] = row
				}
			})
			if err := completeNativeCompareSuiteObservation(before, after); err == nil {
				t.Fatal("changed original/semantic selection normalized away")
			}
		})
	}
}
func TestCompleteNativeSuiteLibraryReplayJoins(t *testing.T) {
	for _, fault := range []string{"positive", "missing_case", "extra_case", "missing_role", "extra_role", "missing_originals", "changed_originals", "missing_rows_digest", "bad_rows_digest", "extra_field"} {
		t.Run(fault, func(t *testing.T) {
			originals := map[string]any{"context": map[string]any{"path": "synthetic/context", "bytes": 1, "sha256": strings.Repeat("a", 64)}}
			selections := map[string]any{"synthetic_case": map[string]any{"": originals}}
			row := map[string]any{"originals": originals, "rowsSHA256": strings.Repeat("b", 64)}
			roles := map[string]any{"": row}
			actual := map[string]any{"synthetic_case": roles}
			switch fault {
			case "missing_case":
				delete(actual, "synthetic_case")
			case "extra_case":
				actual["extra"] = roles
			case "missing_role":
				delete(roles, "")
			case "extra_role":
				roles["caller"] = row
			case "missing_originals":
				delete(row, "originals")
			case "changed_originals":
				row["originals"] = map[string]any{"context": "changed"}
			case "missing_rows_digest":
				delete(row, "rowsSHA256")
			case "bad_rows_digest":
				row["rowsSHA256"] = "not-a-digest"
			case "extra_field":
				row["trusted"] = true
			}
			err := completeNativeSuiteLibraryReplay(actual, selections)
			if fault == "positive" && err != nil {
				t.Fatal(err)
			}
			if fault != "positive" && err == nil {
				t.Fatal("changed library binding admitted")
			}
		})
	}
}
