package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"maps"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/edition"
	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
	"github.com/electrikmilk/cherri/internal/shortcutdebug"
	"howett.net/plist"
)

// Keep the original result edge intact. Only the comparison gets a cast.
func expectedIfNumber(ref map[string]any) map[string]any {
	return expectedIfCast(ref, "WFNumberContentItem")
}

func expectedIfText(ref map[string]any) map[string]any {
	return expectedIfCast(ref, "WFStringContentItem")
}

func expectedIfCast(ref map[string]any, class string) map[string]any {
	if ref == nil {
		return nil
	}
	var out = maps.Clone(ref)
	out["Aggrandizements"] = []any{map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": class}}
	return out
}

func TestComparisonInputExactText(t *testing.T) {
	for _, op := range []string{"==", "!="} {
		for _, pair := range [][2]string{{"a", "A"}, {"a", "a"}, {"", ""}, {"", "x"}, {"שלום", "שלום"}, {"a.*", "ab"}} {
			var code = fmt.Sprintf("let a = text(%q)\nlet b = text(%q)\nif a %s b { output(\"yes\") } else { output(\"no\") }\n", pair[0], pair[1], op)
			var data, err = CompileSourceToPlist("exact.cherri", code)
			if err != nil {
				t.Fatal(err)
			}
			var doc, parseErr = DecodeNativeShortcutDocument(data)
			if parseErr != nil {
				t.Fatal(parseErr)
			}
			var guards int
			for i, a := range doc.Actions {
				if a.Identifier != "is.workflow.actions.conditional" || a.Parameters["WFNumberValue"] == nil {
					continue
				}
				var ref = pro01RequireNumberInput(a.Parameters)
				if i == 0 || ref["OutputUUID"] != doc.Actions[i-1].UUID || doc.Actions[i-1].UUID == "" {
					t.Fatalf("wrong input %v", ref)
				}
				switch guards {
				case 0:
					if doc.Actions[i-1].Identifier != "is.workflow.actions.count" || ref["Aggrandizements"] != nil {
						t.Fatalf("typed Count changed: %v", ref)
					}
				case 1:
					if doc.Actions[i-1].Identifier != "is.workflow.actions.conditional" || !reflect.DeepEqual(ref, expectedIfNumber(map[string]any{"Type": "ActionOutput", "OutputUUID": doc.Actions[i-1].UUID})) {
						t.Errorf("untyped If result: %v", ref)
					}
				}
				guards++
			}
			if guards != 2 {
				t.Fatalf("expected two guards, got %d", guards)
			}
			var r, debugErr = shortcutdebug.Debug(shortcutdebug.Options{Plist: data, Catalog: newDebugCatalog()})
			var want = "no"
			if (pair[0] == pair[1]) == (op == "==") {
				want = "yes"
			}
			if debugErr != nil || !r.OK || len(r.Runs) == 0 || r.Runs[0].Output != want {
				t.Errorf("%s: want %s: %v %+v %+v", code, want, debugErr, r.Findings, r.Runs)
			}
		}
	}
}

func TestComparisonInputNative(t *testing.T) {
	var data, err = CompileSourceToPlist("sample.cherri", "let a=text(\"A\")\nlet b=text(\"a\")\nif a != b {show(\"inside\")}\nshow(\"after\")\n")
	if err != nil {
		t.Fatal(err)
	}
	var root, _ = decodeShortcutRawMap(data)
	var actions = root["WFWorkflowActions"].([]any)
	var index int
	for i, item := range actions {
		var params = p15Param(item.(map[string]any))
		if params["WFNumberValue"] != nil {
			index = i
			delete(pro01RequireNumberInput(params), "Aggrandizements")
		}
	}
	if index == 0 {
		t.Fatal("no comparison")
	}
	// A name alone must never make an imported token compiler-owned.
	pro01RequireNumberInput(p15Param(actions[index].(map[string]any)))["OutputName"] = "__cherri_paginate_test"
	data, err = plist.Marshal(root, plist.BinaryFormat)
	if err != nil {
		t.Fatal(err)
	}
	var r, debugErr = shortcutdebug.Debug(shortcutdebug.Options{Plist: data, Catalog: newDebugCatalog()})
	if debugErr != nil || r.OK || len(r.Runs) == 0 || len(r.Runs[0].Shown) > 0 {
		t.Errorf("bad If did not abort: %v %+v", debugErr, r.Findings)
	}
	original := p15Param(actions[index].(map[string]any))
	for _, kind := range []string{"number", "text", "date", "boolean"} {
		t.Run(kind, func(t *testing.T) {
			p := maps.Clone(original)
			actions[index].(map[string]any)["WFWorkflowActionParameters"] = p
			if kind != "number" {
				delete(p, "WFNumberValue")
			}
			if kind == "date" {
				p["WFDate"] = map[string]any{"Value": map[string]any{"Type": "CurrentDate"}, "WFSerializationType": "WFTextTokenAttachment"}
			} else if kind == "text" {
				p["WFConditionalActionString"] = "1"
			}
			native, err := plist.Marshal(root, plist.BinaryFormat)
			if err != nil {
				t.Fatal(err)
			}
			// Only the numeric variant is a proven engine stop for this producer.
			checkNativeComparison(t, native, actions, index, kind == "number")
		})
	}
}

func checkNativeComparison(t *testing.T, data []byte, actions []any, index int, wantWarning bool) {
	t.Helper()
	for _, path := range []string{"v2/semantic", "legacy/semantic", "v2/hybrid", "legacy/hybrid", "v2/lossless", "legacy/lossless", "one/archive", "v2/convert"} {
		t.Run(path, func(t *testing.T) {
			mode, fidelity, _ := strings.Cut(path, "/")
			var got []byte
			var warning = capturedStderr(t, func() error {
				if mode == "one" {
					var tree = s.Parse(source.NewFile("a.cherri", "a.cherri", 1, `native.workflow("`+base64.StdEncoding.EncodeToString(data)+`")`))
					var archive, _, issues = compileOne(tree, BuildProfileRelease)
					if len(issues) != 0 || string(archive) != string(data) {
						return fmt.Errorf("One archive changed: %v", issues)
					}
					got = archive
					return nil
				}
				importMode := fidelity
				if fidelity == "convert" {
					importMode = "lossless"
				}
				var imported = decompileForMobileWithOptions(data, "Sample", mode, importMode)
				if !imported.OK {
					return fmt.Errorf("import: %s", imported.Error)
				}
				if fidelity == "convert" {
					converted := runConversion(conversionFixture(t, imported.Source), []edition.ID{edition.V2}, "", true)
					if !converted.Archive || len(converted.Differences) != 0 {
						return fmt.Errorf("archive conversion: %s", converted.Reason)
					}
					var err error
					got, err = compileOld("converted.cherri", converted.Preview, edition.One)
					return err
				}
				var build = compileForMobileMode(imported.Source, "Sample", mode, false)
				if !build.OK {
					return fmt.Errorf("compile: %s", build.Error)
				}
				var err error
				got, err = base64.StdEncoding.DecodeString(build.PlistBase64)
				return err
			})
			var after, decodeErr = decodeShortcutRawMap(got)
			if decodeErr != nil || !reflect.DeepEqual(actions, after["WFWorkflowActions"]) {
				t.Fatalf("imported native actions changed: %v", decodeErr)
			}
			// Compare the complete If bytes, independent of the outer plist format.
			want, beforeErr := plist.Marshal(actions[index], plist.BinaryFormat)
			actual, afterErr := plist.Marshal(after["WFWorkflowActions"].([]any)[index], plist.BinaryFormat)
			if beforeErr != nil || afterErr != nil || !bytes.Equal(actual, want) {
				t.Fatalf("native If bytes changed: %v %v", beforeErr, afterErr)
			}
			if strings.Contains(warning, "W_NATIVE_CONDITION") != wantWarning || wantWarning && !strings.Contains(warning, fmt.Sprintf("If (action %d)", index+1)) {
				t.Errorf("warning: %q", warning)
			}
		})
	}
}

func TestComparisonInputConverted(t *testing.T) {
	var path = conversionFixture(t, "let xs = [1, 2]\nfor n in xs { if n > 0 { show(n) } }\n")
	var converted = runConversion(path, []edition.ID{edition.V2}, "", false)
	if converted.Preview == "" {
		t.Fatal(converted.Reason)
	}
	var data, _ = oneRun(t, converted.Preview)
	var doc, err = DecodeNativeShortcutDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range doc.Actions {
		if a.Parameters["WFNumberValue"] != nil {
			var ref = pro01RequireNumberInput(a.Parameters)
			if ref["VariableName"] != "Repeat Item" || !reflect.DeepEqual(ref, expectedIfNumber(ref)) {
				t.Errorf("Repeat Item: %v", ref)
			}
			return
		}
	}
	t.Fatal("missing converted comparison")
}

func TestComparisonInputProducers(t *testing.T) {
	for _, tc := range []struct {
		name, mode, program string
		codes               []int
	}{
		{"dictionary", "v2", `let d = {"n":4}
let n = getValue(d, key:"n")
if n == 4 {show("eq")}
if n != 1 {show("ne")}
if n.number > 0 {show("gt")}
if n.number < 8 {show("lt")}
if isBetween(n.number, 1, 8) {show("range")}`, []int{4, 5, 2, 0, 1003}},
		{"bool", "v2", `let d = {"b":true}
let b = getValue(d, key:"b")
if b == true {show("yes")}`, []int{4}},
		{"variable", "v2", `let d = {"n":4}
var n = getValue(d, key:"n")
if n != 0 {show("ne")}`, []int{5}},
		{"list", "v2", `let xs = [1,2]
var x = getListItem(xs, index:1)
if x == 1 {show("yes")}`, []int{4}},
		{"function", "v2", `function same(n: Number) -> Number { return n }
let result = same(4)
if result < 5 {show("yes")}`, []int{0}},
		{"parameter", "v2", `function check(d: Dictionary) -> Number {
let n = getValue(d, key:"n")
if n == 4 {return 1}
return 0
}
show(check({"n":4}))`, []int{4}},
		{"lookup", "legacy", `@d = {"n":4}
@n = getValue(@d, "n")
if @n == 4 {show("yes")}
if @n <> 1 8 {show("range")}
@xs = [1,2]
@x = getListItem(@xs, 1)
if @x == 1 {show("yes")}`, []int{4, 1003, 4}},
		{"record", "one", `const d = {"n":4,"b":true}
const n = d["n"]
if n == 4 {show("yes")}
if n > 2 {show("yes")}
if n != 1 {show("yes")}
if n < 6 {show("yes")}
if between(n, low: 1, high: 8) {show("yes")}
if d["b"] == true {show("yes")}`, []int{4, 2, 5, 0, 1003, 4}},
		{"function", "one", `function same(n: Number) -> Number {return n}
const xs = [1,2]
var x = xs[1]
if same(x) == 1 {show("yes")}`, []int{4}},
		{"list", "one", `const xs = [1,2]
var x = xs[1]
if x == 1 {show("yes")}
for n in xs {if n > 0 {show("yes")}}`, []int{4, 2}},
	} {
		t.Run(tc.mode+"/"+tc.name, func(t *testing.T) {
			var actions []ShortcutAction
			if tc.mode == "one" {
				var data, _ = oneRun(t, tc.program)
				var doc, err = DecodeNativeShortcutDocument(data)
				if err != nil {
					t.Fatal(err)
				}
				for _, a := range doc.Actions {
					actions = append(actions, ShortcutAction{WFWorkflowActionIdentifier: a.Identifier, WFWorkflowActionParameters: a.Parameters})
				}
			} else {
				var err error
				actions, err = compileBuildProfileFixture(t, tc.program+"\n", tc.mode == "legacy", BuildProfileRelease)
				if err != nil {
					t.Fatal(err)
				}
			}
			var got []int
			var detected string
			for _, a := range actions {
				var p = a.WFWorkflowActionParameters
				if a.WFWorkflowActionIdentifier == "is.workflow.actions.detect.number" {
					detected, _ = p["UUID"].(string)
				}
				if p["WFNumberValue"] == nil {
					continue
				}
				var ref = pro01RequireNumberInput(p)
				// A Number function returns through Detect Numbers, which is already typed.
				if tc.name == "function" && detected != "" && ref["OutputUUID"] == detected && ref["Aggrandizements"] == nil {
					got = append(got, p15Int(p["WFCondition"]))
					continue
				}
				if ref == nil || !reflect.DeepEqual(ref, expectedIfNumber(ref)) {
					continue
				}
				var code = p15Int(p["WFCondition"])
				if code == 1003 && p["WFAnotherNumber"] == nil {
					t.Error("missing second bound")
				}
				if ref["Type"] == "Variable" && ref["VariableName"] == "" {
					t.Error("lost variable")
				}
				got = append(got, code)
			}
			if !reflect.DeepEqual(got, tc.codes) {
				t.Errorf("coerced operators %v, want %v", got, tc.codes)
			}
		})
	}
}

func comparisonHasCoercion(p map[string]any, class string) bool {
	return reflect.DeepEqual(pro01RequireNumberInput(p)["Aggrandizements"], []any{
		map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": class},
	})
}

func TestComparisonInputPredicateClasses(t *testing.T) {
	const lookup = "@d = {\"n\":1}\n@v = getValue(@d, \"n\")\n"
	const run = "let value = run(\"Other\", input: true)\n"
	for _, tc := range []struct {
		edition, program string
		code             int
	}{
		{"legacy", lookup + "if isTrue(@v) {show(\"yes\")}", 4},
		{"legacy", lookup + "if @v isToday {show(\"yes\")}", 1002},
		{"v2", run + "if isTrue(value) { show(\"yes\") }", 4},
		{"v2", run + "if isFalse(value) { show(\"yes\") }", 5},
		{"v2", "function same(d: Date) -> Date { return d }\nlet d=same(CurrentDate)\nif d == CurrentDate { show(\"yes\") }", 4},
		{"v2", "function same(d: Date) -> Date { return d }\nlet d=same(CurrentDate)\nif d > CurrentDate { show(\"yes\") }", 2},
		{"one", `const d = {"day":date("2026-12-27T12:00:00Z")}
if d["day"] == date("2026-12-27T12:00:00Z") {show("yes")}`, 4},
	} {
		t.Run(fmt.Sprintf("%s/%d", tc.edition, tc.code), func(t *testing.T) {
			var result map[string]any
			warning := capturedStderr(t, func() error {
				var err error
				if tc.edition == "legacy" {
					result, err = compileLegacySourceToRawMapInMemoryWithProfile(tc.program+"\n", BuildProfileRelease)
					return err
				}
				data, err := compileOld("predicate.cherri", tc.program+"\n", edition.ID(tc.edition))
				if err != nil {
					return err
				}
				result, err = decodeShortcutRawMap(data)
				return err
			})
			for i, raw := range result["WFWorkflowActions"].([]any) {
				p := p15Param(raw.(map[string]any))
				if p15Int(p["WFCondition"]) != tc.code || p["WFConditionalActionString"] != nil {
					continue
				}
				if strings.Contains(warning, "W_CONDITION_INPUT") {
					t.Fatalf("unexpected warning at predicate %d: %q", i+1, warning)
				}
				ref := pro01RequireNumberInput(p)
				// M3-019 and M3-036 stop without a Date or Boolean input.
				dateOperand := strings.Contains(tc.program, "==") || tc.code == 2
				class := "WFBooleanContentItem"
				if dateOperand || tc.code == 1002 {
					class = "WFDateContentItem"
				}
				want := []any{map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": class}}
				if !reflect.DeepEqual(ref["Aggrandizements"], want) || p["WFNumberValue"] != nil || (p["WFDate"] != nil) != dateOperand {
					t.Fatalf("expected one %s on predicate input: %v", class, p)
				}
				return
			}
			t.Fatalf("missing predicate: %s", warning)
		})
	}
}

func TestComparisonInputExplicitPredicates(t *testing.T) {
	const program = `let value = run("Other", input: true)
if isTrue(value.boolean) { show("yes") }
if value.date == CurrentDate { show("yes") }`
	var found []string
	warning := capturedStderr(t, func() error {
		actions, err := compileBuildProfileFixture(t, program, false, BuildProfileRelease)
		for _, a := range actions {
			for _, class := range []string{"WFBooleanContentItem", "WFDateContentItem"} {
				if comparisonHasCoercion(a.WFWorkflowActionParameters, class) {
					found = append(found, class)
				}
			}
		}
		return err
	})
	if strings.Contains(warning, "W_CONDITION_INPUT") || !reflect.DeepEqual(found, []string{"WFBooleanContentItem", "WFDateContentItem"}) {
		t.Fatalf("explicit predicates: %v %s", found, warning)
	}
}

func TestComparisonInputIPadFixture(t *testing.T) {
	const path = "tests/ipad_acceptance/if_result_comparisons.cherri"
	var src, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var report = debugV2Source(t, string(src), BuildProfileRelease)
	if !report.OK || len(report.Runs) == 0 || report.Runs[0].Output != "PASS" {
		t.Fatalf("iPad fixture: %+v, %+v", report.Findings, report.Runs)
	}
}

func TestComparisonInputMacro(t *testing.T) {
	const program = `let names = paginateSelect("https://example.com/items", maxPages: 5) { item in
    yield f"{item["name"]}"
}
show(f"{count(names)} names")
`
	var data []byte
	var warning = capturedStderr(t, func() (err error) {
		data, err = CompileSourceToPlist("pagination.cherri", program)
		return
	})
	if strings.Contains(warning, "W_NATIVE_CONDITION") {
		t.Fatal(warning)
	}
	doc, err := DecodeNativeShortcutDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range doc.Actions {
		if a.Parameters["WFNumberValue"] != nil && comparisonHasCoercion(a.Parameters, "WFNumberContentItem") {
			return
		}
	}
	t.Fatal("missing converted paginator guard")
}

func TestComparisonInputText(t *testing.T) {
	const legacy = `@d = {"key":"abc"}
@v = getValue(@d, "key")
if @v == "abc" {show("eq")}
if @v != "x" {show("ne")}
if @v contains "b" {show("has")}
if @v !contains "x" {show("lacks")}
if @v beginsWith "a" {show("prefix")}
if @v endsWith "c" {show("suffix")}
`
	for _, tc := range []struct {
		mode, source string
		codes        []int
	}{
		{"legacy", legacy, []int{4, 5, 99, 999, 8, 9}},
		{"legacy", `@items = ["abc","def"]
@v = chooseFromList(@items,"Pick")
if @v contains "a" {show("yes")}
`, []int{99}},
		{"v2", `let d = {"key":"abc"}
let v = getValue(d, key:"key")
if v contains "b" {show("has")}
if !(v contains "x") {show("lacks")}
let xs = ["abc","def"]
var item = getListItem(xs, index:1)
if item beginsWith "a" {show("prefix")}
for x in xs {if x endsWith "c" {show("suffix")}}
let result = run("Other", input:true)
if result contains "a" {show("yes")}
`, []int{99, 999, 8, 9, 99}},
		{"one", `const d = {"key":"abc"}
const v = d["key"]
if v == "abc" {show("eq")}
if v != "x" {show("ne")}
if contains(v, text:"b") {show("has")}
if beginsWith(v, text:"a") {show("prefix")}
if endsWith(v, text:"c") {show("suffix")}
`, []int{4, 5, 99, 8, 9}},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			var actions []ShortcutAction
			if tc.mode == "one" {
				data, err := compileOld("text.cherri", tc.source, edition.One)
				if err != nil {
					t.Fatal(err)
				}
				doc, err := DecodeNativeShortcutDocument(data)
				if err != nil {
					t.Fatal(err)
				}
				for _, a := range doc.Actions {
					actions = append(actions, ShortcutAction{WFWorkflowActionIdentifier: a.Identifier, WFWorkflowActionParameters: a.Parameters})
				}
			} else {
				var err error
				actions, err = compileBuildProfileFixture(t, tc.source, tc.mode == "legacy", BuildProfileRelease)
				if err != nil {
					t.Fatal(err)
				}
			}
			var got []int
			for _, a := range actions {
				p := a.WFWorkflowActionParameters
				if p["WFConditionalActionString"] == nil {
					continue
				}
				if !comparisonHasCoercion(p, "WFStringContentItem") {
					t.Errorf("missing Text on %v", p)
				}
				got = append(got, p15Int(p["WFCondition"]))
			}
			if !reflect.DeepEqual(got, tc.codes) {
				t.Fatalf("text operators %v, want %v", got, tc.codes)
			}
		})
	}
}

func TestComparisonInputTextNumberWarning(t *testing.T) {
	for mode, source := range map[string]string{
		"legacy": "@t = \"1\"\nif @t == 1 {show(\"yes\")}\n",
		"v2":     "var t = text(\"1\")\nif t == 1 {show(\"yes\")}\n",
	} {
		t.Run(mode, func(t *testing.T) {
			var actions []ShortcutAction
			warning := capturedStderr(t, func() (err error) {
				actions, err = compileBuildProfileFixture(t, source, mode == "legacy", BuildProfileRelease)
				return
			})
			for i, a := range actions {
				if a.WFWorkflowActionParameters["WFNumberValue"] != nil {
					if !strings.Contains(warning, fmt.Sprintf("W_TEXT_NUMBER]: If (action %d)", i+1)) || !comparisonHasCoercion(a.WFWorkflowActionParameters, "WFNumberContentItem") {
						t.Fatalf("missing warning or conversion: %q %v", warning, a.WFWorkflowActionParameters)
					}
					return
				}
			}
			t.Fatal("missing numeric comparison")
		})
	}
}

// Exercise the compound-condition path shared by the frontends, including
// operators a particular source dialect may express through negation.
func TestComparisonInputTextTable(t *testing.T) {
	for _, name := range []string{"getvalueforkey", "getitemfromlist", "choosefromlist", "runworkflow", "repeat.each", "gettext"} {
		t.Run(name, func(t *testing.T) {
			producer := map[string]any{"UUID": "value"}
			ref := Value{Type: "ActionOutput", OutputUUID: "value"}
			if name == "repeat.each" {
				producer["WFControlFlowMode"] = 0
				ref = Value{Type: "Variable", VariableName: "Repeat Item"}
			}
			input := WFInputVariable{Type: "Variable", Variable: WFTextTokenAttachment{WFSerializationType: "WFTextTokenAttachment", Value: ref}}
			var rows []WFConditionParam
			for _, code := range []int{4, 5, 99, 999, 8, 9, 100, 101} {
				row := WFConditionParam{WFCondition: code, WFInput: input}
				if code != 100 && code != 101 {
					row.WFConditionalActionString = "x"
				}
				rows = append(rows, row)
			}
			params := map[string]any{"WFConditions": WFContentPredicateTableTemplate{Value: WFConditionValue{WFActionParameterFilterTemplates: rows}}}
			actions := []ShortcutAction{
				{WFWorkflowActionIdentifier: "is.workflow.actions." + name, WFWorkflowActionParameters: producer},
				{WFWorkflowActionIdentifier: "is.workflow.actions.conditional", WFWorkflowActionParameters: params},
			}
			if err := finalizeComparisons(actions, nil, nil); err != nil {
				t.Fatal(err)
			}
			for _, row := range params["WFConditions"].(WFContentPredicateTableTemplate).Value.WFActionParameterFilterTemplates {
				var want []Aggrandizement
				if name != "gettext" && row.WFCondition != 100 && row.WFCondition != 101 {
					want = []Aggrandizement{{Type: "WFCoercionVariableAggrandizement", CoercionItemClass: "WFStringContentItem"}}
				}
				if got := row.WFInput.Variable.Value.Aggrandizements; !reflect.DeepEqual(got, want) {
					t.Errorf("condition %d: %v, want %v", row.WFCondition, got, want)
				}
			}
		})
	}
}
