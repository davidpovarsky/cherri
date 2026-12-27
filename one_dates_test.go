package main

import (
	"reflect"
	"strings"
	"testing"
)

// Pack 3, M3-009..020. Absolute Date operands, including both bounds,
// have separate fields from the relative duration predicates.
func TestPackThreeOneDates(t *testing.T) {
	data, r := oneRun(t, `const a=date("2005-01-01 12:00")
const b=date("2010-01-01 12:00")
const c=date("2000-01-01 12:00")
if a < b {show("before")}
if a > c {show("after")}
if between(a, low:c, high:b) {show("between")}
if isToday(a) {show("wrong")}`)
	doc, err := DecodeNativeShortcutDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	var codes []int
	for _, a := range doc.Actions {
		p := a.Parameters
		if p["WFCondition"] == nil {
			continue
		}
		code := p15Int(p["WFCondition"])
		codes = append(codes, code)
		if (code != 1002) != (p["WFDate"] != nil) || (code == 1003) != (p["WFAnotherDate"] != nil) || p["WFDuration"] != nil {
			t.Error(p)
		}
	}
	if !reflect.DeepEqual(codes, []int{0, 2, 1003, 1002}) || strings.Join(r.Runs[0].Shown, ",") != "Show: before,Show: after,Show: between" {
		t.Fatal(codes, r.Runs[0].Shown)
	}
}

// Confirm the actual One programs, including the key read and the pair of
// ternaries whose original output was no/no on the Mac.
func TestPackThreeOneDateOutputs(t *testing.T) {
	for _, tc := range []struct{ src, output string }{
		{`const a = date("2005-05-10 12:00")
const b = date("2010-10-10 12:00")
const before = a < b ? "yes" : "no"
const after = b > a ? "yes" : "no"
output("{before}/{after}")`, "yes/yes"},
		{`const d = {"k":date("2024-01-05 12:00")}
const x = d["k"]
if x > date("2000-01-01 12:00") {output("yes")}`, "yes"},
	} {
		_, r := oneRun(t, tc.src)
		if r.Runs[0].Output != tc.output {
			t.Errorf("%s: got %q", tc.src, r.Runs[0].Output)
		}
	}
}

func compileDateImport(t *testing.T, path, code string) map[string]any {
	t.Helper()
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
func TestOneImportDateOrdinals(t *testing.T) {
	condition := func(root map[string]any) map[string]any {
		for _, r := range root["WFWorkflowActions"].([]any) {
			p := oneMap(oneMap(r)["WFWorkflowActionParameters"])
			if p["WFCondition"] != nil {
				return p
			}
		}
		t.Fatal("missing comparison")
		return nil
	}
	for _, tc := range []struct {
		op, edit string
		old, new int
	}{{"<", ">", 1001, 2}, {">", "<", 1000, 0}} {
		root := compileDateImport(t, "before.cherri", "const a=date(\"2005-05-10 12:00\")\nconst b=date(\"2010-10-10 12:00\")\nif a "+tc.op+" b { show(\"hit\") }\n")
		condition(root)["WFCondition"] = tc.old
		result := oneImportFixture(t, root, "semantic")
		src := result.FinalSource
		if !strings.Contains(src, " "+tc.op+" ") || strings.Contains(src, "native.action(") {
			t.Fatal(src)
		}
		if got := compileDateImport(t, result.OutputPath, src); !plistValuesStrictlyEqual(root, got) {
			t.Fatal(firstPlistDiffPath(root, got, "workflow"))
		}
		if got := compileDateImport(t, result.OutputPath, strings.Replace(src, "\"hit\"", "\"changed\"", 1)); !plistValuesStrictlyEqual(condition(root), condition(got)) || plistValuesStrictlyEqual(root, got) {
			t.Fatal("unrelated edit changed predicate or was lost")
		}
		if got := compileDateImport(t, result.OutputPath, strings.Replace(src, " "+tc.op+" ", " "+tc.edit+" ", 1)); p15Int(condition(got)["WFCondition"]) != tc.new {
			t.Fatal(condition(got))
		}
	}
}

func TestOneImportDateTable(t *testing.T) {
	tests := func(root map[string]any) []map[string]any {
		for _, r := range root["WFWorkflowActions"].([]any) {
			p := oneMap(oneMap(r)["WFWorkflowActionParameters"])
			if tests := oneComparisonTests(p); len(tests) == 2 {
				return tests
			}
		}
		t.Fatal("missing predicate table")
		return nil
	}
	root := compileDateImport(t, "table.cherri", "const a=date(\"2005-05-10 12:00\")\nconst b=date(\"2010-10-10 12:00\")\nif a < b && b > a { show(\"hit\") }\n")
	tests(root)[0]["WFCondition"] = 1001
	tests(root)[1]["WFCondition"] = 1000
	result := oneImportFixture(t, root, "semantic")
	src := result.FinalSource
	if !strings.Contains(src, " && ") || strings.Contains(src, "native.action(") {
		t.Fatal(src)
	}
	if got := compileDateImport(t, result.OutputPath, src); !plistValuesStrictlyEqual(root, got) {
		t.Fatal(firstPlistDiffPath(root, got, "workflow"))
	}
	got := tests(compileDateImport(t, result.OutputPath, strings.Replace(src, " > ", " < ", 1)))
	if !plistValuesStrictlyEqual(got[0], tests(root)[0]) || p15Int(got[1]["WFCondition"]) != 0 {
		t.Fatal(got)
	}
}
