/*
 * Copyright (c) Cherri
 */

package shortcutdebug

import (
	"encoding/json"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"howett.net/plist"
)

func appleTestShortcut(t *testing.T) []byte {
	t.Helper()
	var output = func(id string) map[string]any {
		return map[string]any{"Value": map[string]any{"Type": "ActionOutput", "OutputUUID": id, "OutputName": "x"}, "WFSerializationType": "WFTextTokenAttachment"}
	}
	var action = func(name string, params map[string]any) map[string]any {
		return map[string]any{"WFWorkflowActionIdentifier": nativePrefix + name, "WFWorkflowActionParameters": params}
	}
	var data, err = plist.Marshal(map[string]any{"WFWorkflowActions": []any{
		action("ask", map[string]any{"UUID": "A", "WFAskActionPrompt": "Name?"}),
		action("text.changecase", map[string]any{"UUID": "B", "text": output("A"), "WFCaseType": "UPPERCASE"}),
		action("deletefiles", map[string]any{"UUID": "C", "WFInput": output("B"), "WFDeleteImmediatelyDelete": true}),
		action("output", map[string]any{"WFOutput": outputToken(output("B"))}),
	}}, plist.BinaryFormat)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func debugOnApple(t *testing.T, runner AppleRunner) Report {
	t.Helper()
	var report, err = Debug(Options{Plist: appleTestShortcut(t), Apple: runner, Scenarios: []Scenario{{Answers: map[string]json.RawMessage{"Name?": json.RawMessage(`"dana"`)}}}})
	if err != nil {
		t.Fatal(err)
	}
	return report
}

// A Mac must never receive an action that could change something on it.
func TestAppleRunNeverSendsActionsWithEffects(t *testing.T) {
	var sent string
	var report = debugOnApple(t, func(request []byte) ([]byte, error) {
		var parsed struct {
			Shortcut struct {
				Actions []struct {
					Name string `plist:"WFWorkflowActionIdentifier"`
				} `plist:"WFWorkflowActions"`
			} `plist:"shortcut"`
			Allowed []string `plist:"allowed"`
		}
		if _, err := plist.Unmarshal(request, &parsed); err != nil {
			t.Fatal(err)
		}
		for _, action := range parsed.Shortcut.Actions {
			sent += action.Name + " "
		}
		if strings.Join(parsed.Allowed, ",") != "2,4" {
			t.Errorf("allowed %v", parsed.Allowed)
		}
		return []byte(`{"steps":[{"action":1,"out":["dana"]},{"action":2,"out":["DANA"]},{"action":3,"out":[]},{"action":4,"out":["DANA"]}],"output":["DANA"],"seconds":0.1}`), nil
	})
	if strings.Contains(sent, "delete") || strings.Contains(sent, "ask") {
		t.Errorf("sent %s", sent)
	}
	if run := report.Runs[0].Apple; run == nil || !run.OK || run.Compared != 2 || run.Supplied != 2 {
		t.Errorf("%+v", run)
	}
}

func TestAppleRunReportsWhatDiffers(t *testing.T) {
	var report = debugOnApple(t, func([]byte) ([]byte, error) {
		return []byte(`{"steps":[{"action":2,"out":["Dana"]}],"output":["Dana"]}`), nil
	})
	if run := report.Runs[0].Apple; run.OK || len(run.Differences) != 2 || !strings.Contains(run.Differences[0], `"Dana"`) {
		t.Errorf("%+v", run)
	}
	report = debugOnApple(t, func([]byte) ([]byte, error) {
		return []byte(`{"steps":[{"action":2,"out":[],"error":{"domain":"X","message":"broken"}}],"error":{"domain":"X","message":"broken"}}`), nil
	})
	if run := report.Runs[0].Apple; run.OK || len(run.Differences) != 2 {
		t.Errorf("%+v", run)
	}
	report = debugOnApple(t, func([]byte) ([]byte, error) { return []byte(`{"unavailable":"no engine"}`), nil })
	if run := report.Runs[0]; run.Apple.Skipped == "" || !run.OK {
		t.Errorf("%+v", run.Apple)
	}
}

// What Apple's engine did on macOS 27.3, which the simulated run must repeat.
func TestSimulationFollowsApplesEngine(t *testing.T) {
	for text, want := range map[string]string{"https://x.co/a b?q=ש&r=100%": "https://x.co/a%20b?q=%D7%A9&r=100%25", "https://x.co/%20[1]": "https://x.co/%20%5B1%5D"} {
		if got := encodeURL(text); got != want {
			t.Errorf("%s became %s", text, got)
		}
	}
	if date, _ := dateOf(Text("2026-01-02"), time.UTC); date.Hour() != 12 {
		t.Errorf("a date without a time is %s", date)
	}
	var lines = debug(t, Options{}, act("gettext", map[string]any{"UUID": "A", "WFTextActionText": ""}),
		act("text.split", map[string]any{"text": ref("A"), "WFTextSeparator": "New Lines"}))
	if lines.Runs[0].Output != "" || len(lines.Runs[0].Steps) != 2 || lines.Runs[0].Steps[1].Out != "" {
		t.Errorf("an empty text has lines: %+v", lines.Runs[0].Steps)
	}
	var number = func(id string, value any) map[string]any {
		return map[string]any{"WFWorkflowActionIdentifier": nativePrefix + "number", "WFWorkflowActionParameters": map[string]any{"UUID": id, "WFNumberActionNumber": value}}
	}
	var attached = func(value map[string]any) map[string]any {
		return map[string]any{"Value": value, "WFSerializationType": "WFTextTokenAttachment"}
	}
	var output = func(id string) map[string]any {
		return attached(map[string]any{"Type": "ActionOutput", "OutputUUID": id})
	}
	var action = func(name string, params map[string]any) map[string]any {
		return map[string]any{"WFWorkflowActionIdentifier": nativePrefix + name, "WFWorkflowActionParameters": params}
	}
	for code, actions := range map[string][]any{
		"E_LIST_INDEX": {action("list", map[string]any{"UUID": "A", "WFItems": []any{"a"}}),
			action("getitemfromlist", map[string]any{"WFInput": output("A"), "WFItemSpecifier": "Item At Index", "WFItemIndex": 2})},
		"E_NUMBER_IGNORED": {number("A", 4), action("setvariable", map[string]any{"WFVariableName": "v", "WFInput": output("A")}),
			action("getvariable", map[string]any{"UUID": "B", "WFVariable": attached(map[string]any{"Type": "Variable", "VariableName": "v"})}),
			action("conditional", map[string]any{"GroupingIdentifier": "G", "WFControlFlowMode": 0, "WFCondition": 5, "WFNumberValue": 4.0, "WFInput": map[string]any{"Type": "Variable", "Variable": output("B")}}),
			number("C", 1), action("conditional", map[string]any{"GroupingIdentifier": "G", "WFControlFlowMode": 2})},
		"W_FIELD_DROPPED": {number("A", 4), action("dictionary", map[string]any{"WFItems": map[string]any{"WFSerializationType": "WFDictionaryFieldValue", "Value": map[string]any{"WFDictionaryFieldValueItems": []any{
			map[string]any{"WFItemType": 2, "WFKey": "k", "WFValue": output("A")}}}}})},
	} {
		var data, err = plist.Marshal(map[string]any{"WFWorkflowActions": actions}, plist.BinaryFormat)
		if err != nil {
			t.Fatal(err)
		}
		var report, debugErr = Debug(Options{Plist: data})
		if debugErr != nil {
			t.Fatal(debugErr)
		}
		var found bool
		for _, finding := range report.Findings {
			found = found || finding.Code == code
		}
		if !found {
			t.Errorf("%s is missing: %+v", code, report.Findings)
		}
	}
}

// An empty text exists, and nothing at all is not equal to it.
func TestEmptyTextIsAValue(t *testing.T) {
	for name, row := range map[string]struct {
		left any
		code int
		want string
	}{
		"empty text has a value": {"", 100, "yes"}, "empty text is empty": {"", 4, "yes"}, "empty text is not empty": {"", 5, "no"},
		"nothing has a value": {nil, 100, "no"}, "nothing is empty text": {nil, 4, "no"}, "nothing is not empty text": {nil, 5, "yes"},
	} {
		var params = map[string]any{"UUID": "A", "WFTextActionText": row.left}
		var source = act("gettext", params)
		if row.left == nil {
			source = act("nothing", map[string]any{"UUID": "A"})
		}
		var right any
		if row.code != 100 {
			right = ""
		}
		var report = debug(t, Options{}, source, when("G", ref("A"), row.code, right), act("showresult", map[string]any{"Text": "yes"}),
			control("conditional", "G", 1, nil), act("showresult", map[string]any{"Text": "no"}), control("conditional", "G", 2, nil))
		if got := strings.Join(report.Runs[0].Shown, ","); got != "Show: "+row.want {
			t.Errorf("%s: %q, want %q", name, got, row.want)
		}
		if warned := strings.Contains(codes(report), "W_EMPTY_TEXT_IS_VALUE"); warned != (name == "empty text has a value") {
			t.Errorf("%s: %s", name, codes(report))
		}
	}
}

// The Mac checks every action again, against its own copy of the list.
func TestMacAcceptsExactlyWhatIsSent(t *testing.T) {
	var source, err = os.ReadFile("../../tools/shortcut-apple-run/engine.m")
	if err != nil {
		t.Fatal(err)
	}
	var list = regexp.MustCompile(`(?s)const pure =(.*?);`).FindSubmatch(source)
	if list == nil {
		t.Fatal("the list is missing")
	}
	var accepted = strings.Fields(strings.NewReplacer("@", "", `"`, "").Replace(string(list[1])))
	var sent = []string{"conditional", "repeat.count", "repeat.each"}
	for name := range handlers {
		if !suppliedOnApple[name] {
			sent = append(sent, name)
		}
	}
	sort.Strings(accepted)
	sort.Strings(sent)
	if strings.Join(accepted, " ") != strings.Join(sent, " ") {
		t.Errorf("the Mac accepts\n%v\nand is sent\n%v", accepted, sent)
	}
}
