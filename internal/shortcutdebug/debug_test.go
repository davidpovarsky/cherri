/*
 * Copyright (c) Cherri
 */

package shortcutdebug

import (
	"encoding/json"
	"strings"
	"testing"

	"howett.net/plist"
)

type testCatalog map[string]bool

func (c testCatalog) Known(identifier string) bool { return !c[identifier] }
func (c testCatalog) Name(string) string           { return "" }
func (c testCatalog) OutputType(string) string     { return "" }

func act(short string, params map[string]any) map[string]any {
	return map[string]any{"WFWorkflowActionIdentifier": nativePrefix + short, "WFWorkflowActionParameters": params}
}

func ref(uuid string) map[string]any {
	return map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "ActionOutput", "OutputUUID": uuid}}
}

// M1 025 and M2 002: Stop and Output needs a text parameter, even for
// a single typed reference. Keep the underlying attachment for input fields.
func outputToken(ref map[string]any) map[string]any {
	return map[string]any{"WFSerializationType": "WFTextTokenString", "Value": map[string]any{"string": "\uFFFC", "attachmentsByRange": map[string]any{"{0, 1}": ref["Value"]}}}
}

func variable(name string) map[string]any {
	return map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "Variable", "VariableName": name}}
}

func input() map[string]any {
	return map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "ExtensionInput"}}
}

func control(short, group string, mode int, extra map[string]any) map[string]any {
	var params = map[string]any{"GroupingIdentifier": group, "WFControlFlowMode": mode}
	for key, value := range extra {
		params[key] = value
	}
	return act(short, params)
}

func when(group string, left map[string]any, code int, right any) map[string]any {
	return control("conditional", group, 0, map[string]any{"WFCondition": code, "WFConditionalActionString": right,
		"WFInput": map[string]any{"Type": "Variable", "Variable": left}})
}

func debug(t *testing.T, options Options, actions ...map[string]any) Report {
	t.Helper()
	var list = make([]any, len(actions))
	for index, action := range actions {
		list[index] = action
	}
	var data, err = plist.Marshal(map[string]any{"WFWorkflowActions": list}, plist.XMLFormat)
	if err != nil {
		t.Fatal(err)
	}
	options.Plist = data
	if options.Catalog == nil {
		options.Catalog = testCatalog{}
	}
	var report, debugErr = Debug(options)
	if debugErr != nil {
		t.Fatal(debugErr)
	}
	return report
}

func codes(report Report) string {
	var found []string
	for _, finding := range report.Findings {
		found = append(found, finding.Code)
	}
	return strings.Join(found, " ")
}

func TestStructureFaults(t *testing.T) {
	var text = act("gettext", map[string]any{"UUID": "A", "WFTextActionText": "x"})
	for name, test := range map[string]struct {
		actions []map[string]any
		want    string
	}{
		"missing producer":  {[]map[string]any{act("showresult", map[string]any{"Text": ref("GONE")})}, "E_MISSING_REFERENCE"},
		"used too early":    {[]map[string]any{act("showresult", map[string]any{"Text": ref("A")}), text}, "E_REFERENCE_ORDER"},
		"duplicate id":      {[]map[string]any{text, text}, "E_DUPLICATE_ID"},
		"unset variable":    {[]map[string]any{act("showresult", map[string]any{"Text": variable("nobody")})}, "E_UNSET_VARIABLE"},
		"loop item outside": {[]map[string]any{act("showresult", map[string]any{"Text": variable("Repeat Item")})}, "E_OUTSIDE_LOOP"},
		"unclosed block":    {[]map[string]any{control("repeat.count", "G", 0, map[string]any{"WFRepeatCount": 2}), text}, "E_CONTROL_FLOW"},
		"wrong block end":   {[]map[string]any{control("repeat.count", "G", 0, nil), control("conditional", "G", 2, nil)}, "E_CONTROL_FLOW"},
		"broken text range": {[]map[string]any{act("showresult", map[string]any{"Text": map[string]any{"WFSerializationType": "WFTextTokenString",
			"Value": map[string]any{"string": "ab", "attachmentsByRange": map[string]any{"{1, 1}": map[string]any{"Type": "CurrentDate"}}}}})}, "E_TEXT_VARIABLE"},
	} {
		t.Run(name, func(t *testing.T) {
			var report = debug(t, Options{}, test.actions...)
			if report.OK || !strings.Contains(codes(report), test.want) {
				t.Fatalf("want %s, got %q ok=%v", test.want, codes(report), report.OK)
			}
		})
	}
}

func TestEveryBranchRuns(t *testing.T) {
	var report = debug(t, Options{},
		act("gettext", map[string]any{"UUID": "A", "WFTextActionText": "x"}),
		when("G", ref("A"), 4, "x"),
		act("showresult", map[string]any{"Text": "yes"}),
		control("conditional", "G", 1, nil),
		act("showresult", map[string]any{"Text": "no"}),
		control("conditional", "G", 2, nil))
	if !report.OK || report.Status != "passed" || report.Coverage.Ran != report.Coverage.Actions {
		t.Fatalf("%s %+v", report.Status, report.Coverage)
	}
	if got := strings.Join(report.Runs[0].Shown, "|"); got != "Show: yes" {
		t.Fatalf("the ordinary run took the wrong branch: %s", got)
	}
	if len(report.Runs) != 2 || report.Runs[1].Shown[0] != "Show: no" {
		t.Fatalf("the other branch never ran: %+v", report.Runs)
	}
}

// Shortcuts numbers nested loops, so the inner item is "Repeat Item 2" and
// "Repeat Item" still means the outer one.
func TestNestedLoopItems(t *testing.T) {
	var list = func(id string, items ...any) map[string]any {
		return act("list", map[string]any{"UUID": id, "WFItems": items})
	}
	var report = debug(t, Options{}, list("O", "a", "b"), list("I", "1", "2"),
		control("repeat.each", "G1", 0, map[string]any{"WFInput": ref("O")}),
		control("repeat.each", "G2", 0, map[string]any{"WFInput": ref("I")}),
		act("gettext", map[string]any{"WFTextActionText": map[string]any{"WFSerializationType": "WFTextTokenString",
			"Value": map[string]any{"string": "\uFFFC\uFFFC", "attachmentsByRange": map[string]any{
				"{0, 1}": map[string]any{"Type": "Variable", "VariableName": "Repeat Item"},
				"{1, 1}": map[string]any{"Type": "Variable", "VariableName": "Repeat Item 2"}}}}}),
		control("repeat.each", "G2", 2, map[string]any{"UUID": "R2"}),
		control("repeat.each", "G1", 2, map[string]any{"UUID": "R1"}),
		act("output", map[string]any{"WFOutput": outputToken(ref("R1"))}))
	if got := report.Runs[0].Output; got != `["a1","a2","b1","b2"]` {
		t.Fatalf("got %s: %s", got, codes(report))
	}
}

// A variable's position counts UTF-16 units, as Apple stores it.
func TestTextPositionsAfterEmoji(t *testing.T) {
	var report = debug(t, Options{},
		act("gettext", map[string]any{"UUID": "A", "WFTextActionText": "עולם"}),
		act("output", map[string]any{"WFOutput": map[string]any{"WFSerializationType": "WFTextTokenString",
			"Value": map[string]any{"string": "🍒 \uFFFC!", "attachmentsByRange": map[string]any{"{3, 1}": ref("A")["Value"]}}}}))
	if !report.OK || report.Runs[0].Output != "🍒 עולם!" {
		t.Fatalf("got %q: %s", report.Runs[0].Output, codes(report))
	}
}

func TestDeviceValuesNeverPassAsReal(t *testing.T) {
	var actions = []map[string]any{act("getcurrentlocation", map[string]any{"UUID": "L"}), act("output", map[string]any{"WFOutput": outputToken(ref("L"))})}
	var report = debug(t, Options{}, actions...)
	if report.Status != "passed_with_gaps" || len(report.NeedsReal) != 1 || !strings.HasPrefix(report.Runs[0].Output, "‹") {
		t.Fatalf("%s %+v %q", report.Status, report.NeedsReal, report.Runs[0].Output)
	}
	var expecting = Scenario{Expect: &Expectation{Output: json.RawMessage(`"Home"`)}}
	if report = debug(t, Options{Scenarios: []Scenario{expecting}}, actions...); report.OK {
		t.Fatal("an expectation about a device value passed without a sample")
	}
	expecting.Mocks = []Mock{{Action: "getcurrentlocation", Output: json.RawMessage(`"Home"`)}}
	if report = debug(t, Options{Scenarios: []Scenario{expecting}}, actions...); !report.OK || report.Runs[0].Output != "Home" {
		t.Fatalf("the sample was not used: %+v", report.Runs[0])
	}
}

func TestExpectationsAndUnusedSamples(t *testing.T) {
	var actions = []map[string]any{act("output", map[string]any{"WFOutput": outputToken(input())})}
	var run = func(scenario Scenario) Report { return debug(t, Options{Scenarios: []Scenario{scenario}}, actions...) }
	if report := run(Scenario{Input: json.RawMessage(`"5"`), Expect: &Expectation{Output: json.RawMessage(`5`)}}); !report.OK {
		t.Fatalf("5 and its text should match: %+v", report.Runs)
	}
	if report := run(Scenario{Input: json.RawMessage(`"5"`), Expect: &Expectation{Output: json.RawMessage(`6`)}}); report.OK || report.Status != "failed" {
		t.Fatal("a wrong output passed")
	}
	if report := run(Scenario{Mocks: []Mock{{Action: "downloadurl", Output: json.RawMessage(`1`)}}}); report.OK {
		t.Fatal("a sample that nothing used went unnoticed")
	}
}

func TestEndlessShortcutStops(t *testing.T) {
	var self = map[string]any{"isSelf": true, "workflowIdentifier": "X", "workflowName": "X"}
	if report := debug(t, Options{}, act("runworkflow", map[string]any{"WFWorkflow": self})); !strings.Contains(codes(report), "E_RUN_LIMIT") {
		t.Fatalf("got %q", codes(report))
	}
}

func TestReleaseRejectsDebugLeftovers(t *testing.T) {
	var actions = []map[string]any{
		act("gettext", map[string]any{"UUID": "A", "WFTextActionText": "x"}),
		act("appendvariable", map[string]any{"WFVariableName": "__cherri_debug_log", "WFInput": ref("A")}),
	}
	if report := debug(t, Options{}, actions...); !report.OK {
		t.Fatalf("a debug build may log: %s", codes(report))
	}
	if report := debug(t, Options{Release: true}, actions...); report.OK || !strings.Contains(codes(report), "E_DEBUG_LEFTOVER") {
		t.Fatalf("got %q", codes(report))
	}
}

func TestSetupQuestionDefaultsAreUsed(t *testing.T) {
	var data, err = plist.Marshal(map[string]any{
		"WFWorkflowActions":         []any{act("showresult", map[string]any{"Text": ""})},
		"WFWorkflowImportQuestions": []any{map[string]any{"ActionIndex": 0, "Category": "Parameter", "ParameterKey": "Text", "DefaultValue": "Dana"}},
	}, plist.XMLFormat)
	if err != nil {
		t.Fatal(err)
	}
	var report, debugErr = Debug(Options{Plist: data, Catalog: testCatalog{}})
	if debugErr != nil || len(report.Findings) != 0 || report.Runs[0].Shown[0] != "Show: Dana" {
		t.Fatalf("%v %+v", debugErr, report)
	}
}

func TestUnreadableInput(t *testing.T) {
	for _, data := range []string{"AEA1signed", "", "not a plist", `<plist version="1.0"><dict/></plist>`} {
		if _, err := Debug(Options{Plist: []byte(data)}); err == nil {
			t.Fatalf("%q was accepted", data)
		}
	}
}

func TestCompileFailureListsEachMessage(t *testing.T) {
	var report = CompileFailure("[E_ONE]: bad thing at x.cherri:8:4-8:8\n[E_TWO]: worse thing")
	if report.OK || len(report.Findings) != 2 || report.Findings[0].Line != 8 {
		t.Fatalf("%+v", report)
	}
}
