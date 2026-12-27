package main

import (
	"strings"
	"testing"

	"howett.net/plist"
)

func TestReadableV2ImportPreservesGraph(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want         []string
	}{
		{"repeat native index", "repeat _ for 3 { show(RepeatIndex) }", []string{"repeat 3 {", "RepeatIndex"}},
		{"nested index", "repeat 2 as i { repeat 3 as j { show(f\"{i}:{j}\") } }", []string{"repeat 2", "repeat 3", "RepeatIndex"}},
		{"arithmetic", "var total = 1\ntotal += 2\nshow(total)", []string{" + "}},
		{"whole containers", "let parts = [\"a\",\"b\"]\nlet info = {\"parts\": parts}\nlet top = {\"info\":info}\nshow(top)", []string{"parts", "info", "show("}},
		{"value branch", "let n = 2\nlet result = if n == 2 { yield \"yes\" } else { yield \"no\" }\nshow(result)", []string{"if ", "else {"}},
		{"menu", "menu(\"pick\") { case \"a\" { show(\"one\") } case \"b\" { show(\"two\") } }", []string{"menu(", "case "}},
		{"loop result", "let values = repeat 3 as i { yield f\"x{i}\" }\nshow(values)", []string{"repeat 3", "show("}},
		{"unknown action", "let a = native.action(identifier: \"org.example.opaque\", parameters: {\"key\": \"x\"})\nshow(f\"result {a}\")", []string{"native.action(", "show("}},
		{"interpolation", "let itemName = text(\"x\")\nshow(f\"🍒{itemName} {{repeat _ for 9}}\")", []string{"itemName", "🍒"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := CompileSourceToPlist("original.cherri", tc.source+"\n")
			if err != nil {
				t.Fatal(err)
			}
			doc, err := DecodeNativeShortcutDocument(data)
			if err != nil {
				t.Fatal(err)
			}
			for _, fidelity := range []string{"semantic", "hybrid"} {
				t.Run(fidelity, func(t *testing.T) {
					result := decompileForMobileWithOptions(data, "original", "v2", fidelity)
					if !result.OK {
						t.Fatal(result.Error)
					}
					src := result.Source
					for _, want := range tc.want {
						if !strings.Contains(src, want) {
							t.Errorf("missing %q", want)
						}
					}
					for _, bad := range []string{"repeat _ for 3 {", "repeat _ for 2 {", "rawAction(", "rawPlist(", "native.action(\"is.workflow.actions.math\"", "native.action(\"is.workflow.actions.nothing\""} {
						if strings.Contains(src, bad) {
							t.Errorf("unexpected %q", bad)
						}
					}
					back, err := compileHybridSource(src, false)
					if err != nil {
						t.Fatal(err)
					}
					if fidelity == "hybrid" && !plistValuesStrictlyEqual(doc.RawRoot, back) {
						t.Fatal("hybrid changed the native tree")
					}
					if !CompareShortcutDocsFullWorkflowSemantic(doc.RawRoot, back).Equal {
						t.Fatal("workflow changed")
					}
				})
			}
		})
	}
}

func TestLosslessImportRetainsMacroShapedCondition(t *testing.T) {
	const group = "1EBA43D2-86D0-4D85-AC7C-A80E79BE1234"
	condition := map[string]any{
		"GroupingIdentifier": group, "WFControlFlowMode": 0,
		"WFCondition": 2, "WFNumberValue": 4,
		"WFInput": map[string]any{"Type": "Variable", "Variable": map[string]any{
			"WFSerializationType": "WFTextTokenAttachment",
			"Value":               map[string]any{"Type": "Variable", "VariableName": "__cherri_cache_saved"},
		}},
	}
	doc, _ := semBuildDocFromActions(t, []any{
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.conditional", "WFWorkflowActionParameters": condition},
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.conditional", "WFWorkflowActionParameters": map[string]any{"GroupingIdentifier": group, "WFControlFlowMode": 2}},
	}, plist.XMLFormat)
	for _, legacy := range []bool{false, true} {
		render := RenderLosslessV2SourceFromDocument
		if legacy {
			render = RenderLosslessLegacySourceFromDocument
		}
		source, err := render(doc)
		if err != nil {
			t.Fatal(err)
		}
		back, err := compileHybridSource(source, legacy)
		if err != nil {
			t.Fatal(err)
		}
		if !plistValuesStrictlyEqual(doc.RawRoot, back) {
			t.Errorf("legacy=%v: imported comparison changed at %s", legacy, firstPlistDiffPath(doc.RawRoot, back, "workflow"))
		}
	}
}

func TestReadableV2ImportRejectsUnavailableCandidateWithoutExiting(t *testing.T) {
	previous := embeddedCompilerMode
	if _, err := compileHybridSource("askLLM(\"sample\")\n", false); err == nil {
		t.Fatal("iOS 26-only candidate unexpectedly compiled for the default target")
	}
	if embeddedCompilerMode != previous {
		t.Fatal("candidate error leaked embedded mode")
	}
	doc, data := semBuildDocFromActions(t, []any{
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.askllm", "WFWorkflowActionParameters": map[string]any{"WFLLMPrompt": "sample"}},
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext", "WFWorkflowActionParameters": map[string]any{"WFTextActionText": "after"}},
	}, plist.XMLFormat)
	for _, mode := range []string{"semantic", "hybrid"} {
		res := decompileForMobileWithOptions(data, "unavailable", "v2", mode)
		if !res.OK || !strings.Contains(res.Source, "text(\"after\")") {
			t.Fatalf("%s lost the following editable action: %s", mode, res.Error)
		}
		back, err := compileHybridSource(res.Source, false)
		if err != nil || !plistValuesStrictlyEqual(doc.RawRoot, back) {
			t.Fatalf("%s did not preserve the unavailable action: %v", mode, err)
		}
	}
}

func TestImportedConditionConversionGuardExpiresOnEdit(t *testing.T) {
	const id = "is.workflow.actions.conditional"
	params := map[string]any{"WFCondition": 2, "WFControlFlowMode": 0, "WFNumberValue": 4}
	header := headerWithImportProvenance(nil, []NativeActionRecord{{Identifier: id, HadParametersKey: true, Parameters: params}})
	actions := []ShortcutAction{{WFWorkflowActionIdentifier: id, WFWorkflowActionParameters: params}}
	matches := importedConditionMatches(header, actions)
	if matches == nil || !matches(0) {
		t.Fatal("unchanged imported predicate lost its numeric comparison mode")
	}
	params["WFNumberValue"] = 5
	if matches(0) {
		t.Fatal("edited predicate bypassed numeric conversion")
	}
}

func TestImportedConditionKeepsIntegerCarrierOnlyOnFullMatch(t *testing.T) {
	const id = "is.workflow.actions.conditional"
	for _, compound := range []bool{false, true} {
		makeParams := func(n any) map[string]any {
			row := map[string]any{"WFCondition": 1003, "WFNumberValue": n, "WFAnotherNumber": n}
			if !compound {
				return row
			}
			return map[string]any{"WFConditions": map[string]any{"Value": map[string]any{"WFActionParameterFilterTemplates": []any{row}}}}
		}
		original := makeParams(int64(4))
		header := headerWithImportProvenance(nil, []NativeActionRecord{{Identifier: id, HadParametersKey: true, Parameters: original}})
		actions := []ShortcutAction{{WFWorkflowActionIdentifier: id, WFWorkflowActionParameters: makeParams(4.0)}}
		check := importedConditionMatches(header, actions)
		if check == nil || !check(0) || !plistValuesStrictlyEqual(original, actions[0].WFWorkflowActionParameters) {
			t.Fatalf("lost integer carrier (compound=%t)", compound)
		}
		for _, edit := range []float64{4.5, 5.0} {
			actions[0].WFWorkflowActionParameters = makeParams(edit)
			if check(0) || !plistValuesStrictlyEqual(makeParams(edit), actions[0].WFWorkflowActionParameters) {
				t.Fatalf("changed edited operand %g", edit)
			}
		}
	}
}

func TestReadableV2ImportPreservesUncoercedLookupPredicate(t *testing.T) {
	data, err := CompileSourceToPlist("lookup.cherri", `let payload = {"k": "x"}
let value = getValue(dictionary: payload, key: "k")
if value == "x" { show("yes") }
`)
	if err != nil {
		t.Fatal(err)
	}
	root, err := decodeShortcutRawMap(data)
	if err != nil {
		t.Fatal(err)
	}
	// Older workflows pass the lookup result directly to the predicate.
	actions := root["WFWorkflowActions"].([]any)
	params := actions[2].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
	input := params["WFInput"].(map[string]any)["Variable"].(map[string]any)["Value"].(map[string]any)
	delete(input, "Aggrandizements")
	doc, err := DecodeNativeShortcutDocument(buildNativePlistBytes(t, root, plist.XMLFormat))
	if err != nil {
		t.Fatal(err)
	}
	plan, err := PlanHybridImportForMode(doc, "v2")
	if err != nil {
		t.Fatal(err)
	}
	if d := plan.Decisions[2]; d.Classification != "NATURAL_VERIFIED" || !strings.HasPrefix(d.V2Call, "if ") {
		t.Fatalf("unnecessary raw condition: %s %s", d.ReasonCode, d.DemotionReason)
	}
	if _, err := RenderHybridV2Source(doc, plan); err != nil {
		t.Fatal(err)
	}
}

func TestReadableVariableWrapperAndMissingNothingParameters(t *testing.T) {
	const uuid = "1EBA43D2-86D0-4D85-AC7C-A80E79BE1234"
	doc, _ := semBuildDocFromActions(t, []any{
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext", "WFWorkflowActionParameters": map[string]any{
			"WFTextActionText": "sample", "CustomOutputName": "first", "UUID": uuid,
		}},
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.setvariable", "WFWorkflowActionParameters": map[string]any{
			"WFVariableName": "saved", "WFSerializationType": "WFTextTokenAttachment", "WFInput": map[string]any{
				"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "ActionOutput", "OutputUUID": uuid, "OutputName": "first"},
			},
		}},
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"},
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.exit"},
	}, plist.XMLFormat)
	plan, err := PlanHybridImportForMode(doc, "v2")
	if err != nil {
		t.Fatal(err)
	}
	src, err := RenderHybridV2Source(doc, plan)
	if err != nil {
		t.Fatal(err)
	}
	for _, index := range []int{1, 2, 3} {
		if plan.Decisions[index].Classification != "NATURAL_VERIFIED" {
			t.Errorf("unnecessary native row %d (%s, %s)", index, plan.Decisions[index].ReasonCode, plan.Decisions[index].DemotionReason)
		}
	}
	back, err := compileHybridSource(src, false)
	if err != nil {
		t.Fatal(err)
	}
	if !plistValuesStrictlyEqual(doc.RawRoot, back) {
		t.Fatal("variable or missing parameters changed")
	}
	edited := deepClonePlistMap(back)
	rows := edited["WFWorkflowActions"].([]any)
	params := rows[1].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
	delete(params, "WFSerializationType")
	params["WFVariableName"] = "replacement"
	last := rows[2].(map[string]any)
	last["WFWorkflowActionParameters"] = map[string]any{"FutureField": true}
	applyImportProvenanceToCompiledActions(buildImportProvenance(doc.Actions), rows)
	if _, restored := params["WFSerializationType"]; restored || last["WFWorkflowActionParameters"] == nil {
		t.Fatal("stale import metadata was applied to an edited action")
	}
}
