package main

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"howett.net/plist"
)

func TestNEXTRecursiveImportKeepsDialectProofsSeparate(t *testing.T) {
	var doc, _ = nextNestedContainerFixture(t, "nested_dictionary", plist.XMLFormat)
	var baseline, err = PlanHybridImport(doc)
	if err != nil {
		t.Fatal(err)
	}
	var baselineJSON, marshalErr = json.Marshal(baseline)
	if marshalErr != nil {
		t.Fatal(marshalErr)
	}
	if strings.Contains(string(baselineJSON), "verificationMode") {
		t.Fatal("default plan changed serialized contract")
	}
	if baseline.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK" {
		t.Fatal("default dual plan unexpectedly promoted incompatible nested carriers")
	}

	var scoped, scopedErr = PlanHybridImportForMode(doc, "v2")
	if scopedErr != nil {
		t.Fatal(scopedErr)
	}
	if scoped.VerificationMode != "v2" || scoped.Decisions[0].Classification != "NATURAL_VERIFIED" {
		t.Fatalf("missing scoped V2 proof: %#v", scoped.Decisions[0])
	}
	for i, decision := range baseline.Decisions {
		if decision.Classification == "NATURAL_VERIFIED" && !reflect.DeepEqual(decision, scoped.Decisions[i]) {
			t.Fatalf("previously verified action %d changed", i)
		}
	}
	var before = cloneHybridPlan(scoped)
	if _, err = RenderHybridLegacySource(doc, scoped); err == nil {
		t.Fatal("V2-specific plan rendered as Legacy")
	}
	if !reflect.DeepEqual(before, scoped) {
		t.Fatal("rejected rendering mutated the plan")
	}
	var serialized, serializeErr = json.Marshal(scoped)
	if serializeErr != nil || !strings.Contains(string(serialized), `"verificationMode":"v2"`) {
		t.Fatal("missing explicit serialized verification boundary")
	}

	var legacy, legacyErr = PlanHybridImportForMode(doc, "legacy")
	if legacyErr != nil {
		t.Fatal(legacyErr)
	}
	if !reflect.DeepEqual(baseline, legacy) {
		t.Fatal("requested Legacy changed original dual plan")
	}
	var after, afterErr = PlanHybridImport(doc)
	if afterErr != nil {
		t.Fatal(afterErr)
	}
	if !reflect.DeepEqual(baseline, after) {
		t.Fatal("V2-specific synthesis polluted the original dual-plan cache")
	}
	for _, mode := range []string{"", "auto", "future", "v3"} {
		if _, modeErr := PlanHybridImportForMode(doc, mode); modeErr == nil {
			t.Fatalf("invalid mode %q accepted", mode)
		}
	}
	var unknown = cloneHybridPlan(scoped)
	unknown.VerificationMode = "future"
	if _, err = RenderHybridV2Source(doc, unknown); err == nil {
		t.Fatal("unknown verification mode accepted")
	}
	if _, err = PlanHybridImportForMode(nil, "v2"); err == nil {
		t.Fatal("nil document accepted")
	}

	for _, transition := range scoped.Lifecycle.Transitions {
		if transition.FinalState == "VERIFIED" && transition.FinalStage != "FINAL_V2_VERIFY" {
			t.Fatalf("scoped plan overclaimed dual verification: %#v", transition)
		}
	}
}

func nextNestedDictionaryValue(t *testing.T, root map[string]any) map[string]any {
	t.Helper()
	var actions = root["WFWorkflowActions"].([]any)
	var parameters = actions[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
	var items = parameters["WFItems"].(map[string]any)["Value"].(map[string]any)["WFDictionaryFieldValueItems"].([]any)
	return items[0].(map[string]any)["WFValue"].(map[string]any)
}

func TestNEXTRecursiveImportRejectsLossyContainerShapes(t *testing.T) {
	var tests = []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"wrapper_extra", func(v map[string]any) { v["Opaque"] = []byte{0, 127, 255} }},
		{"body_extra", func(v map[string]any) { v["Value"].(map[string]any)["Opaque"] = "preserve" }},
		{"missing_items", func(v map[string]any) { delete(v["Value"].(map[string]any), "WFDictionaryFieldValueItems") }},
		{"items_wrong_type", func(v map[string]any) { v["Value"].(map[string]any)["WFDictionaryFieldValueItems"] = "not an array" }},
		{"double_wrapper", func(v map[string]any) {
			v["Value"] = map[string]any{"WFSerializationType": "WFDictionaryFieldValue", "Value": v["Value"]}
		}},
		{"row_extra", func(v map[string]any) {
			v["Value"].(map[string]any)["WFDictionaryFieldValueItems"].([]any)[0].(map[string]any)["Opaque"] = "preserve"
		}},
		{"unsorted_keys", func(v map[string]any) {
			var rows = v["Value"].(map[string]any)["WFDictionaryFieldValueItems"].([]any)
			rows[0], rows[1] = rows[1], rows[0]
		}},
		{"duplicate_keys", func(v map[string]any) {
			var body = v["Value"].(map[string]any)
			var rows = body["WFDictionaryFieldValueItems"].([]any)
			body["WFDictionaryFieldValueItems"] = append(rows, deepClonePlistMap(rows[0].(map[string]any)))
		}},
		{"unknown_kind", func(v map[string]any) {
			v["Value"].(map[string]any)["WFDictionaryFieldValueItems"].([]any)[0].(map[string]any)["WFItemType"] = int64(99)
		}},
		{"bool_as_text", func(v map[string]any) {
			v["Value"].(map[string]any)["WFDictionaryFieldValueItems"].([]any)[0].(map[string]any)["WFValue"].(map[string]any)["Value"] = "false"
		}},
		{"noncanonical_number_text", func(v map[string]any) {
			v["Value"].(map[string]any)["WFDictionaryFieldValueItems"].([]any)[1].(map[string]any)["WFValue"].(map[string]any)["Value"].(map[string]any)["string"] = "7.0"
		}},
		{"unknown_serialization", func(v map[string]any) { v["WFSerializationType"] = "UnknownPreservedCarrier" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var original, _ = nextNestedContainerFixture(t, "nested_dictionary", plist.XMLFormat)
			var root = deepClonePlistMap(original.RawRoot)
			test.mutate(nextNestedDictionaryValue(t, root))
			var raw, err = plist.Marshal(root, plist.BinaryFormat)
			if err != nil {
				t.Fatal(err)
			}
			var doc, decodeErr = DecodeNativeShortcutDocument(raw)
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			for _, mode := range []string{"legacy", "v2"} {
				t.Run(mode, func(t *testing.T) {
					var plan, planErr = PlanHybridImportForMode(doc, mode)
					if planErr != nil {
						t.Fatal(planErr)
					}
					if plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK" {
						t.Fatalf("unsupported shape promoted: %#v", plan.Decisions[0])
					}
					var source, renderErr = RenderAndVerifyHybrid(doc, plan, mode == "legacy")
					if renderErr != nil {
						t.Fatal(renderErr)
					}
					nextNestedRoundTrip(t, doc, &ImportResult{Mode: mode, FinalSource: source})
				})
			}
		})
	}
}

func TestNEXTRecursiveImportMakesNestedScalarEditable(t *testing.T) {
	var doc, _ = nextNestedContainerFixture(t, "nested_dictionary", plist.XMLFormat)
	var plan, err = PlanHybridImportForMode(doc, "v2")
	if err != nil {
		t.Fatal(err)
	}
	var source, renderErr = RenderHybridV2Source(doc, plan)
	if renderErr != nil {
		t.Fatal(renderErr)
	}
	if strings.Count(source, `"n": 7`) != 1 {
		t.Fatalf("no unique editable number in natural source: %s", source)
	}
	var edited = strings.Replace(source, `"n": 7`, `"n": 8`, 1)
	var bytes, compileErr = CompileSourceToPlist("nested_edit.cherri", edited)
	if compileErr != nil {
		t.Fatal(compileErr)
	}
	var actual, decodeErr = decodeShortcutRawMap(bytes)
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	var expected = deepClonePlistMap(doc.RawRoot)
	var rows = nextNestedDictionaryValue(t, expected)["Value"].(map[string]any)["WFDictionaryFieldValueItems"].([]any)
	rows[1].(map[string]any)["WFValue"].(map[string]any)["Value"].(map[string]any)["string"] = "8"
	if !plistValuesStrictlyEqual(expected, actual) {
		t.Fatalf("nested source edit changed unrelated wire state: %s", firstPlistDiffPath(expected, actual, ""))
	}
}

func TestNEXTRecursiveImportUsesMobileRequestedMode(t *testing.T) {
	var doc, _ = nextNestedContainerFixture(t, "nested_dictionary", plist.XMLFormat)
	var bytes, err = plist.Marshal(doc.RawRoot, plist.BinaryFormat)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"legacy", "v2"} {
		t.Run(mode, func(t *testing.T) {
			var result = decompileForMobileWithOptions(bytes, "nested_mobile", mode, "hybrid")
			if !result.OK || result.Mode != mode {
				t.Fatalf("mobile import failed: %#v", result)
			}
			nextNestedRoundTrip(t, doc, &ImportResult{Mode: mode, FinalSource: result.Source})
			if mode == "v2" && !strings.Contains(result.Source, `"outer": {`) {
				t.Fatalf("mobile V2 path did not expose nested literal: %s", result.Source)
			}
			if mode == "legacy" && !strings.Contains(result.Source, "rawAction(") {
				t.Fatal("Legacy lost its exact fallback")
			}
		})
	}
}

func TestNEXTRecursiveImportPreservesLosslessEntryPoint(t *testing.T) {
	var doc, input = nextNestedContainerFixture(t, "nested_dictionary", plist.BinaryFormat)
	for _, mode := range []string{"legacy", "v2"} {
		t.Run(mode, func(t *testing.T) {
			var result, err = ExecuteImportPipeline(ImportOptions{InputPath: input, OutputPath: filepath.Join(t.TempDir(), "lossless.cherri"), Mode: mode, Fidelity: "lossless"})
			if err != nil {
				t.Fatal(err)
			}
			nextNestedRoundTrip(t, doc, result)
			if result.Plan != nil {
				t.Fatal("lossless path unexpectedly planned natural candidates")
			}
		})
	}
}

func TestNEXTRecursiveImportPreservesOriginalLegacyCarriers(t *testing.T) {
	for _, name := range []string{"nested_dictionary", "array_dictionaries", "empty_and_recursive"} {
		t.Run(name, func(t *testing.T) {
			var doc, _ = nextNestedContainerFixture(t, name+"_legacy", plist.XMLFormat)
			for _, mode := range []string{"legacy", "v2"} {
				t.Run(mode, func(t *testing.T) {
					var plan, err = PlanHybridImportForMode(doc, mode)
					if err != nil {
						t.Fatal(err)
					}
					if plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK" || plan.VerificationMode != "" {
						t.Fatal("Legacy double wrapper was reinterpreted as a V2 literal")
					}
					var source, renderErr = RenderAndVerifyHybrid(doc, plan, mode == "legacy")
					if renderErr != nil {
						t.Fatal(renderErr)
					}
					nextNestedRoundTrip(t, doc, &ImportResult{Mode: mode, FinalSource: source})
				})
			}
		})
	}
}

func TestNEXTRecursiveImportPreservesReferencesAndControlRegions(t *testing.T) {
	for _, name := range []string{"nested_references", "nested_in_if"} {
		for _, format := range []struct {
			name  string
			value int
		}{{"xml", plist.XMLFormat}, {"binary", plist.BinaryFormat}} {
			t.Run(name+"/"+format.name, func(t *testing.T) {
				var doc, input = nextNestedContainerFixture(t, name, format.value)
				var baseline, baselineErr = PlanHybridImport(doc)
				if baselineErr != nil {
					t.Fatal(baselineErr)
				}
				var result, err = ExecuteImportPipeline(ImportOptions{InputPath: input, OutputPath: filepath.Join(t.TempDir(), "rich.cherri"), Mode: "v2", Fidelity: "hybrid"})
				if err != nil {
					t.Fatal(err)
				}
				nextNestedRoundTrip(t, doc, result)
				var dictionaries = 0
				for i, record := range doc.Actions {
					if record.Identifier == "is.workflow.actions.dictionary" {
						dictionaries++
						if result.Plan.Decisions[i].Classification != "NATURAL_VERIFIED" {
							t.Fatalf("rich nested Dictionary at%d remains exact fallback: %#v", i, result.Plan.Decisions[i])
						}
					}
					if baseline.Decisions[i].Classification == "NATURAL_VERIFIED" && !reflect.DeepEqual(baseline.Decisions[i], result.Plan.Decisions[i]) {
						t.Fatalf("prior verified action/control%d changed", i)
					}
				}
				if dictionaries != 1 {
					t.Fatalf("fixture unexpectedly has%d Dictionary actions", dictionaries)
				}
				if !result.Plan.ControlFlowValid {
					t.Fatal("import broke control-region pairing")
				}
			})
		}
	}
}
