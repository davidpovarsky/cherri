package main

import (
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

// Keep the original result edge intact. Only its numeric consumer gets a cast.
func expectedIfNumber(ref map[string]any) map[string]any {
	if ref == nil {
		return nil
	}
	var out = maps.Clone(ref)
	out["Aggrandizements"] = []any{map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFNumberContentItem"}}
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
	for _, path := range []string{"v2/semantic", "legacy/semantic", "v2/hybrid", "legacy/hybrid", "v2/lossless", "legacy/lossless", "one/archive"} {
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
				var imported = decompileForMobileWithOptions(data, "Sample", mode, fidelity)
				if !imported.OK {
					return fmt.Errorf("import: %s", imported.Error)
				}
				var build = compileForMobileMode(imported.Source, "Sample", mode, false)
				if !build.OK {
					return fmt.Errorf("compile: %s", build.Error)
				}
				got, err = base64.StdEncoding.DecodeString(build.PlistBase64)
				return err
			})
			var after, decodeErr = decodeShortcutRawMap(got)
			if decodeErr != nil || !reflect.DeepEqual(actions, after["WFWorkflowActions"]) {
				t.Errorf("imported native actions changed: %v", decodeErr)
			}
			if !strings.Contains(warning, "W_NATIVE_CONDITION") || !strings.Contains(warning, fmt.Sprintf("If (action %d)", index+1)) {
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

func TestComparisonInputBooleanPredicate(t *testing.T) {
	const setup = "let value = run(\"Other\", input: true)\n"
	for _, helper := range []string{"isTrue", "isFalse"} {
		var program = setup + "if " + helper + "(value) { show(\"yes\") }\n"
		if data, err := CompileSourceToPlist("predicate.cherri", program); len(data) > 0 || err == nil || !strings.Contains(err.Error(), ".boolean") {
			t.Fatalf("need a Boolean conversion diagnostic for %s, got %v", helper, err)
		}
		var actions = p15CompiledActions(t, strings.Replace(program, "(value)", "(value.boolean)", 1))
		var p = p15Param(actions[2])
		if p["WFNumberValue"] != nil || !comparisonHasCoercion(p, "WFBooleanContentItem") {
			t.Fatalf("expected a unary Boolean predicate, got %v", p)
		}
	}
}

func TestComparisonInputOneDate(t *testing.T) {
	const program = `const d = {"day":date("2026-12-27T12:00:00Z")}
if d["day"] == date("2026-12-27T12:00:00Z") {show("yes")}`
	tree := s.Parse(source.NewFile("dates.cherri", "dates.cherri", 1, program))
	data, _, issues := compileOne(tree, BuildProfileRelease)
	if len(data) != 0 || len(issues) != 1 || !strings.Contains(issues[0].Message, "date(") {
		t.Fatalf("expected Date conversion hint, got %v", issues)
	}
}

func TestComparisonInputDate(t *testing.T) {
	const program = "function same(d: Date) -> Date { return d }\nlet d=same(CurrentDate)\nif d == CurrentDate { show(\"yes\") }\n"
	var data, err = CompileSourceToPlist("dates.cherri", program)
	if len(data) > 0 || err == nil || !strings.Contains(err.Error(), "date(") {
		t.Fatalf("need a date conversion diagnostic, got %v", err)
	}
	for _, a := range p15CompiledActions(t, strings.Replace(program, "if d ==", "if d.date ==", 1)) {
		var p = p15Param(a)
		if p["WFDate"] != nil && comparisonHasCoercion(p, "WFDateContentItem") {
			return
		}
	}
	t.Fatal("missing explicitly converted Date comparison")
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
