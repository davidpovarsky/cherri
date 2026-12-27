package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/shortcutdebug"
	"howett.net/plist"
)

// The same Shortcut Input as the macOS subject-input control. Editing an
// arm does not opt the original comparison into the compiler's conversion.
func TestOneImportComparisonJoin(t *testing.T) {
	for _, tc := range []struct{ field, original, edited, class string }{
		{"WFConditionalActionString", `"ab"`, `"xy"`, "WFStringContentItem"},
		{"WFNumberValue", "42", "43", "WFNumberContentItem"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			build := func(path, code string) map[string]any {
				data, _, issues := compileOne(oneImportTree(path, code), BuildProfileRelease)
				if len(issues) != 0 {
					t.Fatal(issues)
				}
				root, err := decodeShortcutRawMap(data)
				if err != nil {
					t.Fatal(err)
				}
				return root
			}
			params := func(root map[string]any) map[string]any {
				first := root["WFWorkflowActions"].([]any)[0].(map[string]any)
				return first["WFWorkflowActionParameters"].(map[string]any)
			}
			dir := t.TempDir()
			path := filepath.Join(dir, "input.shortcut")
			code := "if ShortcutInput == " + tc.original + " { show(\"hit\") }\n"
			original := build(filepath.Join(dir, "new.cherri"), code)
			if !comparisonHasCoercion(params(original), tc.class) {
				t.Errorf("new code has no %s: %v", tc.class, params(original))
			}
			delete(comparisonValue(params(original)), "Aggrandizements")
			delete(params(original), "WFConditionalLegacyComparisonBehavior")
			if err := os.WriteFile(path, buildNativePlistBytes(t, original, plist.BinaryFormat), 0600); err != nil {
				t.Fatal(err)
			}
			var result *ImportResult
			warning := capturedStderr(t, func() (err error) {
				result, err = ExecuteImportPipeline(ImportOptions{InputPath: path, Mode: "one", Exact: true})
				return
			})
			if strings.Count(warning, "W_NATIVE_CONDITION]: If (action 1)") != 1 {
				t.Errorf("expected exactly one native warning, got %q", warning)
			}
			src := result.FinalSource
			if !strings.Contains(src, "if ShortcutInput == "+tc.original) || strings.Contains(src, "native.action(") {
				t.Fatal(src)
			}
			back := build(result.OutputPath, src)
			if !plistValuesStrictlyEqual(original, back) {
				t.Fatalf("exact build changed %s", firstPlistDiffPath(original, back, "workflow"))
			}
			other := build(result.OutputPath, strings.Replace(src, `"hit"`, `"miss"`, 1))
			if !plistValuesStrictlyEqual(params(other), params(original)) || plistValuesStrictlyEqual(other, original) {
				t.Fatal("unrelated edit changed If or was lost")
			}
			edited := build(result.OutputPath, strings.Replace(src, "== "+tc.original, "== "+tc.edited, 1))
			if !comparisonHasCoercion(params(edited), tc.class) || plistValuesStrictlyEqual(params(edited)[tc.field], params(original)[tc.field]) {
				t.Fatalf("wrong predicate after edit %v", params(edited))
			}
		})
	}
}

func TestOneImportComparisonTableEdit(t *testing.T) {
	build := func(path, code string) map[string]any {
		data, _, issues := compileOne(oneImportTree(path, code), BuildProfileRelease)
		if len(issues) > 0 {
			t.Fatal(issues)
		}
		root, err := decodeShortcutRawMap(data)
		if err != nil {
			t.Fatal(err)
		}
		return root
	}
	tests := func(root map[string]any) []map[string]any {
		rows := root["WFWorkflowActions"].([]any)
		tests := oneComparisonTests(oneMap(oneMap(rows[0])["WFWorkflowActionParameters"]))
		if len(tests) != 2 {
			t.Fatalf("not a flat predicate table: %v", rows)
		}
		return tests
	}
	root := build("table.cherri", `if ShortcutInput == "first" || ShortcutInput == "second" { show("ok") }`)
	for _, test := range tests(root) {
		delete(comparisonValue(test), "Aggrandizements")
	}
	result := oneImportFixture(t, root, "semantic")
	if !strings.Contains(result.FinalSource, `== "second"`) {
		t.Fatal(result.FinalSource)
	}
	edited := build(result.OutputPath, strings.Replace(result.FinalSource, `"second"`, `"third"`, 1))
	if !plistValuesStrictlyEqual(tests(root)[0], tests(edited)[0]) || !comparisonHasCoercion(tests(edited)[1], "WFStringContentItem") {
		t.Fatal(tests(edited))
	}
}

func TestImportComparisonJoinCarriers(t *testing.T) {
	const id = "is.workflow.actions.conditional"
	original := map[string]any{"WFControlFlowMode": 0, "WFCondition": 2, "WFNumberValue": int64(7), "WFInput": map[string]any{"Type": "Variable", "Variable": map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "ExtensionInput"}}}}
	header := headerWithImportProvenance(nil, []NativeActionRecord{{Identifier: id, Parameters: original, HadParametersKey: true}})
	for _, v := range []float64{7, 8} {
		p := deepClonePlistMap(original)
		p["WFNumberValue"] = v
		actions := []ShortcutAction{{WFWorkflowActionIdentifier: id, WFWorkflowActionParameters: p}}
		if err := finalizeComparisons(actions, nil, header); err != nil {
			t.Fatal(err)
		}
		got := actions[0].WFWorkflowActionParameters
		if v == 7 && !plistValuesStrictlyEqual(got, original) || v == 8 && !comparisonHasCoercion(got, "WFNumberContentItem") {
			t.Fatalf("operand %v: %v", v, got)
		}
	}
}

func TestImportComparisonJoinUnaryWarning(t *testing.T) {
	const id = "is.workflow.actions.conditional"
	input := map[string]any{"Type": "Variable", "Variable": map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "ActionOutput", "OutputUUID": "lookup"}}}
	doc, _ := semBuildDocFromActions(t, []any{
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.getvalueforkey", "WFWorkflowActionParameters": map[string]any{"UUID": "lookup", "WFDictionaryKey": "k"}},
		map[string]any{"WFWorkflowActionIdentifier": id, "WFWorkflowActionParameters": map[string]any{"GroupingIdentifier": "guard", "WFControlFlowMode": 0, "WFCondition": 4, "WFInput": input}},
		map[string]any{"WFWorkflowActionIdentifier": id, "WFWorkflowActionParameters": map[string]any{"GroupingIdentifier": "guard", "WFControlFlowMode": 2}},
	}, plist.XMLFormat)
	warning := capturedStderr(t, func() error {
		nativeComparisonProblems(doc, true)
		return nil
	})
	if !strings.Contains(warning, "W_NATIVE_CONDITION]: If (action 2)") || !strings.Contains(warning, "Boolean") {
		t.Errorf("untyped unary test needs an advisory: %q", warning)
	}
}

func TestImportComparisonJoinResultWarnings(t *testing.T) {
	for _, producer := range []string{"conditional", "repeat.count", "base64encode", "getvariable", "getvalueforkey"} {
		t.Run(producer, func(t *testing.T) {
			variable := map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "ActionOutput", "OutputUUID": "value"}}
			p := map[string]any{"WFInput": map[string]any{"Type": "Variable", "Variable": variable}, "WFCondition": 4, "WFConditionalActionString": "ab"}
			actions := []ShortcutAction{
				{WFWorkflowActionIdentifier: "is.workflow.actions.gettext", WFWorkflowActionParameters: map[string]any{"WFTextActionText": "ab"}},
				{WFWorkflowActionIdentifier: "is.workflow.actions." + producer, WFWorkflowActionParameters: map[string]any{"WFControlFlowMode": 2, "UUID": "value"}},
				{WFWorkflowActionIdentifier: "is.workflow.actions.conditional", WFWorkflowActionParameters: p},
			}
			warning := capturedStderr(t, func() error { return finalizeComparisons(actions, map[int]bool{2: true}, nil) })
			if strings.Contains(warning, "W_NATIVE_CONDITION") != (producer == "getvalueforkey") || comparisonValue(p)["Aggrandizements"] != nil {
				t.Errorf("native %s: %s %v", producer, warning, p)
			}
			delete(p, "WFConditionalActionString")
			p["WFNumberValue"] = 1
			if !shortcutdebug.FindNumberTypes(typedActions(actions), readNumberReference).LosesNumber(variable) {
				t.Fatal("exemption leaked into a numeric comparison")
			}
		})
	}
}

func TestImportComparisonJoinV2Edit(t *testing.T) {
	data, err := CompileSourceToPlist("lookup.cherri", `let payload = {"k": "x"}
let value = getValue(dictionary: payload, key: "k")
if value == "original" { show("yes") }
`)
	if err != nil {
		t.Fatal(err)
	}
	root, err := decodeShortcutRawMap(data)
	if err != nil {
		t.Fatal(err)
	}
	condition := func(root map[string]any) map[string]any {
		rows := root["WFWorkflowActions"].([]any)
		return oneMap(oneMap(rows[2])["WFWorkflowActionParameters"])
	}
	delete(comparisonValue(condition(root)), "Aggrandizements")
	doc, err := DecodeNativeShortcutDocument(buildNativePlistBytes(t, root, plist.BinaryFormat))
	if err != nil {
		t.Fatal(err)
	}
	plan, err := PlanHybridImportForMode(doc, "v2")
	if err != nil {
		t.Fatal(err)
	}
	src, err := RenderHybridV2Source(doc, plan)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(plan.Decisions[2].V2Call, "if ") || strings.Count(src, "original") != 1 {
		t.Fatalf("missing editable predicate %s", plan.Decisions[2].V2Call)
	}
	edited, err := compileHybridSource(strings.Replace(src, "original", "edited", 1), false)
	if err != nil {
		t.Fatal(err)
	}
	if !comparisonHasCoercion(condition(edited), "WFStringContentItem") || condition(edited)["WFConditionalActionString"] != "edited" {
		t.Fatalf("edited V2 predicate: %v", condition(edited))
	}
}
