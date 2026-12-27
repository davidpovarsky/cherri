package main

import (
	"howett.net/plist"
	"strings"
	"testing"
)

func TestOneNativeComparison(t *testing.T) {
	for _, code := range []string{
		`if ShortcutInput > 2 { show("{ShortcutInput}") }`,
		`if 2 < ShortcutInput { show("{ShortcutInput}") }`,
		`const x: AnyContent = text("abc")
if x == "abc" {show("{x}")}`,
		`const x: AnyContent = text("abc")
if "abc" == x {show("{x}")}`,
		`const x = getDictionary(require(ShortcutInput))
if x["message"] == "hello" {show("{x["message"]}")}`,
	} {
		b, _, issues := compileOne(oneImportTree("sample.cherri", code), BuildProfileRelease)
		if len(issues) > 0 {
			t.Errorf("%s: %v", code, issues)
			continue
		}
		doc, err := DecodeNativeShortcutDocument(b)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(code, "{ShortcutInput}") && (len(doc.Actions) != 4 || doc.Actions[0].Parameters["WFNumberValue"] == nil) {
			t.Errorf("unexpected conversion %#v", doc.Actions)
		}
	}
	for _, bad := range []string{`if [1] == 1 { stop() }`, `if true < false { stop() }`, `if 7 == "7" {stop()}`} {
		if _, _, issues := compileOne(oneImportTree("sample.cherri", bad), BuildProfileRelease); len(issues) == 0 {
			t.Error(bad)
		}
	}
}

func TestOneImportEmpty(t *testing.T) {
	result := oneImportFixture(t, map[string]any{"WFWorkflowActions": []any{}, "Title": "empty"}, "semantic")
	if strings.Contains(result.FinalSource, "nothing(") {
		t.Fatal(result.FinalSource)
	}
}

func TestOneEquivalenceBoundary(t *testing.T) {
	nothing := func() map[string]any {
		return map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"}
	}
	for _, tc := range []struct {
		desc   string
		count  int
		change func(map[string]any, map[string]any)
	}{
		{"duplicate", 1, func(root, last map[string]any) {}},
		{"reader metadata", 0, func(root, last map[string]any) { last["WFWorkflowActionParameters"] = map[string]any{"UUID": "a"} }},
		{"unknown field", 0, func(root, last map[string]any) { last["future"] = true }},
		{"question", 0, func(root, last map[string]any) {
			root["WFWorkflowImportQuestions"] = []any{map[string]any{"ActionIndex": 1}}
		}},
		{"observable output", 0, func(root, last map[string]any) {
			root["WFWorkflowActions"] = []any{map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext"}, last}
		}},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			last := nothing()
			root := map[string]any{"WFWorkflowActions": []any{nothing(), last}}
			tc.change(root, last)
			data, _ := plist.Marshal(root, plist.BinaryFormat)
			doc, err := DecodeNativeShortcutDocument(data)
			if err != nil {
				t.Fatal(err)
			}
			out, diff := oneReadableDocument(doc)
			if len(diff) != tc.count || len(out.Actions) != 2-tc.count || len(doc.Actions) != 2 {
				t.Fatal(diff)
			}
		})
	}
}

func TestOneReadableStructures(t *testing.T) {
	for _, tc := range []struct {
		source, want string
		legacy       bool
	}{
		{"function afterName() {\n show(\"Done\")\n}\nafterName()\n", "function afterName()", true},
		{"let n = 2\nif n == 2 || n == 4 { show(n) }\n", " || ", false},
		{"let n = 2\nif n > 0 && n < 3 { show(n) }\n", " && ", false},
		{"let n = 2\nlet choice = if n == 2 { yield \"yes\" } else { yield \"no\" }\nshow(choice)\n", " ? ", false},
		{"let values = repeat 3 as i { yield f\"x{i}\" }\nshow(values)\n", " = repeat ", false},
		{"let values = for item in [\"a\", \"b\"] { yield item }\nshow(values)\n", " = for ", false},
		{"let result = menu(\"choose\") { case \"a\" { yield \"1\" } case \"b\" { yield \"2\" } }\nshow(result)\n", " = menu", false},
	} {
		t.Run(tc.want, func(t *testing.T) {
			root, err := compileHybridSource(tc.source, tc.legacy)
			if err != nil {
				t.Fatal(err)
			}
			code := oneImportFixture(t, root, "").FinalSource
			if !strings.Contains(code, tc.want) || strings.Contains(code, "native.action(") || strings.Contains(code, "_cherri_") {
				t.Fatal(code)
			}
		})
	}
}

func TestOneReadableForwardVariable(t *testing.T) {
	action := func(id string, p map[string]any) any {
		return map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions." + id, "WFWorkflowActionParameters": p}
	}
	r := map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "Variable", "VariableName": "Items"}}
	input := map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "ExtensionInput"}}
	root := map[string]any{"WFWorkflowActions": []any{
		action("getvariable", map[string]any{"WFVariable": r}),
		action("conditional", map[string]any{"GroupingIdentifier": "g", "WFControlFlowMode": 0, "WFCondition": 100, "WFInput": map[string]any{"Type": "Variable", "Variable": input}}),
		action("setvariable", map[string]any{"WFVariableName": "Items", "WFInput": input}),
		action("appendvariable", map[string]any{"WFVariableName": "Items", "WFInput": input}),
		action("conditional", map[string]any{"GroupingIdentifier": "g", "WFControlFlowMode": 2}),
	}}
	code := oneImportFixture(t, root, "").FinalSource
	for _, part := range []string{"var Items: AnyContent? = none", "getVariable(Items)", "if present(ShortcutInput)", "Items = ShortcutInput", "append(ShortcutInput, to: Items)"} {
		if !strings.Contains(code, part) {
			t.Fatalf("missing %q\n%s", part, code)
		}
	}
}

func TestOneReadableExactSwitch(t *testing.T) {
	n := map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"}
	data, _ := plist.Marshal(map[string]any{"WFWorkflowActions": []any{n, n}}, plist.BinaryFormat)
	doc, err := DecodeNativeShortcutDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, strict := range []bool{false, true} {
		result, err := importOne(doc, t.TempDir()+"/test.cherri", "semantic", strict)
		if err != nil {
			t.Fatal(err)
		}
		if (len(result.Differences) == 0) != strict || strings.Count(result.FinalSource, "nothing()")+len(result.Differences) != 2 {
			t.Fatal(strict, result.FinalSource, result.Differences)
		}
	}
}

func TestOneReadableCrossArmMagicVariable(t *testing.T) {
	action := func(id string, p map[string]any) any {
		return map[string]any{"WFWorkflowActionIdentifier": id, "WFWorkflowActionParameters": p}
	}
	input := map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "ExtensionInput"}}
	output := map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "ActionOutput", "OutputName": "answer", "OutputUUID": "a"}}
	root := map[string]any{"WFWorkflowActions": []any{
		action("is.workflow.actions.conditional", map[string]any{"GroupingIdentifier": "g", "WFControlFlowMode": 0, "WFCondition": 100, "WFInput": map[string]any{"Type": "Variable", "Variable": input}}),
		action("org.example.unregistered", map[string]any{"CustomOutputName": "answer", "UUID": "a"}),
		action("is.workflow.actions.conditional", map[string]any{"GroupingIdentifier": "g", "WFControlFlowMode": 2}),
		action("is.workflow.actions.getvariable", map[string]any{"WFVariable": output}),
	}}
	code := oneImportFixture(t, root, "").FinalSource
	if strings.Count(code, "native.action(") != 1 || !strings.Contains(code, "if present(") || !strings.Contains(code, "getVariable(answer)") {
		t.Fatal(code)
	}
	if _, _, issues := compileOne(oneImportTree("plain.cherri", strings.SplitN(code, "\n", 2)[1]), BuildProfileRelease); len(issues) == 0 {
		t.Fatal("ordinary One leaked a binding from a branch")
	}
}

func TestOneReadableOpaqueRegion(t *testing.T) {
	action := func(id string, p map[string]any) any {
		return map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions." + id, "WFWorkflowActionParameters": p}
	}
	root := map[string]any{"WFWorkflowActions": []any{
		action("conditional", map[string]any{"GroupingIdentifier": "g", "WFControlFlowMode": 0, "WFCondition": 12345, "FuturePredicate": "unrecognized"}),
		action("gettext", map[string]any{"WFTextActionText": "inside"}),
		action("conditional", map[string]any{"GroupingIdentifier": "g", "WFControlFlowMode": 2}),
		action("gettext", map[string]any{"WFTextActionText": "outside"}),
	}}
	code := oneImportFixture(t, root, "").FinalSource
	if strings.Count(code, "native.action(") != 3 || !strings.Contains(code, `text("outside")`) {
		t.Fatal(code)
	}
}

func TestOneReadableKeysAndExpressions(t *testing.T) {
	root, err := compileHybridSource("let dict = {\"key\":\"v\"}\nshow(dict[\"key\"])\n", false)
	if err != nil {
		t.Fatal(err)
	}
	code := oneImportFixture(t, root, "").FinalSource
	if !strings.Contains(code, `dict["key"]`) || strings.Contains(code, "native.action(") {
		t.Fatal(code)
	}
	code = oneImportFixture(t, map[string]any{"WFWorkflowActions": []any{
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.calculateexpression", "WFWorkflowActionParameters": map[string]any{"Input": "10 % 3"}},
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.math", "WFWorkflowActionParameters": map[string]any{"WFInput": "5", "WFMathOperand": "4", "WFMathOperation": "+"}},
	}}, "").FinalSource
	if !strings.Contains(code, `calculateExpression("10 % 3")`) || !strings.Contains(code, "5 + 4") || strings.Contains(code, "const ") {
		t.Fatal(code)
	}
}

func TestOneReadableDynamicMenu(t *testing.T) {
	action := func(id string, p map[string]any) any {
		return map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions." + id, "WFWorkflowActionParameters": p}
	}
	title := map[string]any{"string": "Pick \ufffc", "attachmentsByRange": map[string]any{"{5, 1}": map[string]any{"Type": "Variable", "VariableName": "label"}}}
	item := map[string]any{"WFItemType": 0, "WFValue": map[string]any{"WFSerializationType": "WFTextTokenString", "Value": title}}
	root := map[string]any{"WFWorkflowActions": []any{
		action("choosefrommenu", map[string]any{"GroupingIdentifier": "g", "WFControlFlowMode": 0, "WFMenuPrompt": "Choice", "WFMenuItems": []any{item, "Other"}}),
		action("choosefrommenu", map[string]any{"GroupingIdentifier": "g", "WFControlFlowMode": 1, "WFMenuItemTitle": "Pick label", "WFMenuItemAttributedTitle": title}),
		action("gettext", map[string]any{"WFTextActionText": "A"}),
		action("choosefrommenu", map[string]any{"GroupingIdentifier": "g", "WFControlFlowMode": 1, "WFMenuItemTitle": "Other"}),
		action("gettext", map[string]any{"WFTextActionText": "B"}),
		action("choosefrommenu", map[string]any{"GroupingIdentifier": "g", "WFControlFlowMode": 2}),
	}}
	code := oneImportFixture(t, root, "").FinalSource
	if strings.Contains(code, "native.action(") || !strings.Contains(code, `item "Pick {label}":`) {
		t.Fatal(code)
	}
	title["attachmentsByRange"].(map[string]any)["{5, 1}"] = map[string]any{"Type": "DeviceDetails", "Aggrandizements": []any{map[string]any{"Type": "WFPropertyVariableAggrandizement", "PropertyName": "OS"}}}
	for _, display := range []string{"Pick Device Details (OS)", "Pick {Device['OS']}"} {
		root["WFWorkflowActions"].([]any)[1].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)["WFMenuItemTitle"] = display
		code := oneImportFixture(t, root, "").FinalSource
		if strings.Contains(code, "native.action(") || !strings.Contains(code, `item "Pick {Device["OS"]}":`) {
			t.Fatal(code)
		}
	}
}

func TestOneReadableLegacyDateAndSetter(t *testing.T) {
	action := func(id string, p map[string]any) any {
		return map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions." + id, "WFWorkflowActionParameters": p}
	}
	varRef := func(s string) any {
		return map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "Variable", "VariableName": s}}
	}
	root := map[string]any{"WFWorkflowActions": []any{
		action("date", map[string]any{"WFDateActionMode": "Specified Date", "WFDateActionDate": "January 1, 2020"}),
		action("conditional", map[string]any{"GroupingIdentifier": "g", "WFControlFlowMode": 0, "WFCondition": 0, "WFInput": map[string]any{"Type": "Variable", "Variable": varRef("past")}, "WFDate": varRef("future")}),
		action("setters.reminders", map[string]any{"Mode": "Set", "WFContentItemPropertyName": "Due Date", "WFInput": varRef("reminder"), "WFReminderContentItemDueDate": "2026-12-04T18:45:00+02:00"}),
		action("conditional", map[string]any{"GroupingIdentifier": "g", "WFControlFlowMode": 2}),
	}}
	code := oneImportFixture(t, root, "").FinalSource
	if strings.Contains(code, "native.action(") || !strings.Contains(code, "if past < future") {
		t.Fatal(code)
	}
}

func TestOneReadableSelfCall(t *testing.T) {
	root, err := compileHybridSource("function double(value: Number) -> Number {\n return value * 2\n}\nlet n = double(4)\nshow(n)\n", false)
	if err != nil {
		t.Fatal(err)
	}
	code := oneImportFixture(t, root, "").FinalSource
	if !strings.Contains(code, "function double(") || strings.Count(code, "double(") != 2 || strings.Contains(code, "_cherri_") {
		t.Fatal(code)
	}
}

func TestOneReadablePredicateTextReference(t *testing.T) {
	code := "// cherri-import-v1 " + strings.Repeat("0", 64) + "\nvar left = text(\"a\")\nvar right = text(\"b\")\nif left == \"{right}\" && left != \"c\" { nothing() }\n"
	tree := oneImportTree("table.cherri", code)
	data, _, issues := compileOneLayout(tree, BuildProfileRelease, nil)
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	doc, err := DecodeNativeShortcutDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	tables, markers := 0, 0
	for _, r := range doc.Actions {
		if r.Identifier == "is.workflow.actions.conditional" {
			markers++
		}
		if r.Parameters["WFConditions"] != nil {
			tables++
		}
	}
	if tables != 1 || markers != 2 {
		t.Fatalf("tables %d markers %d", tables, markers)
	}
}

func TestOneReadableDuration(t *testing.T) {
	quantity := map[string]any{"Value": map[string]any{"Unit": "min", "Magnitude": "15"}, "WFSerializationType": "WFQuantityFieldValue"}
	event := map[string]any{"Value": map[string]any{"Type": "Variable", "VariableName": "event"}, "WFSerializationType": "WFTextTokenAttachment"}
	params := map[string]any{"Mode": "Set", "ValueLabel": true, "WFContentItemPropertyName": "Duration", "WFInput": event, "WFCalendarEventContentItemDuration": quantity}
	action := map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.setters.calendarevents", "WFWorkflowActionParameters": params}
	root := map[string]any{"WFWorkflowActions": []any{action}}
	code := oneImportFixture(t, root, "").FinalSource
	if !strings.Contains(code, `qty(15, "min")`) || !strings.Contains(code, "editEvent(") {
		t.Fatal(code)
	}
}

func TestOneReadableSinglePredicate(t *testing.T) {
	v := map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "Variable", "VariableName": "limit"}}
	entry := map[string]any{"WFInput": map[string]any{"Type": "Variable", "Variable": v}, "WFCondition": 3, "WFNumberValue": "1"}
	table := map[string]any{"WFSerializationType": "WFContentPredicateTableTemplate", "Value": map[string]any{"WFActionParameterFilterPrefix": -1, "WFActionParameterFilterTemplates": []any{entry}, "WFContentPredicateBoundedDate": false}}
	row := func(mode int) any {
		p := map[string]any{"GroupingIdentifier": "a", "WFControlFlowMode": mode}
		if mode == 0 {
			p["WFConditions"] = table
		}
		return map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.conditional", "WFWorkflowActionParameters": p}
	}
	code := oneImportFixture(t, map[string]any{"WFWorkflowActions": []any{row(0), row(2)}}, "").FinalSource
	if strings.Contains(code, "native.action(") || !strings.Contains(code, "if limit >=") {
		t.Fatal(code)
	}
}

func TestOneReadableContainerSelfCall(t *testing.T) {
	root, err := compileHybridSource("function inspect(value: Map<Text,AnyContent>) -> Map<Text,AnyContent> {\n return value\n}\nlet bag = {\"a\": 1}\nlet got = inspect(bag)\nshow(got)\n", false)
	if err != nil {
		t.Fatal(err)
	}
	code := oneImportFixture(t, root, "").FinalSource
	if !strings.Contains(code, "function inspect(") || strings.Contains(code, "_cherri_") {
		t.Fatal(code)
	}
}

func TestOneReadablePresenceTable(t *testing.T) {
	code := "// cherri-import-v1 " + strings.Repeat("0", 64) + "\nvar note = text(\"ok\")\nif present(note) || !present(ShortcutInput) { nothing() }\n"
	data, _, issues := compileOneLayout(oneImportTree("presence.cherri", code), BuildProfileRelease, nil)
	if len(issues) != 0 {
		t.Fatal(issues)
	}
	doc, err := DecodeNativeShortcutDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	table, _ := doc.Actions[2].Parameters["WFConditions"].(map[string]any)
	value, _ := table["Value"].(map[string]any)
	items, _ := value["WFActionParameterFilterTemplates"].([]any)
	if len(items) != 2 {
		t.Fatalf("presence table has %d entries", len(items))
	}
}

func TestOneReadableDispatchEnvelope(t *testing.T) {
	root, err := compileHybridSource("function echo(value: Text) -> Text {\n return value\n}\nlet label = echo(\"alpha\")\nshow(label)\n", false)
	if err != nil {
		t.Fatal(err)
	}
	code := oneImportFixture(t, root, "").FinalSource
	if !strings.Contains(code, "function echo(") || strings.Contains(code, "_cherri_") {
		t.Fatal(code)
	}
}

func TestOneReadableLegacyCallOrder(t *testing.T) {
	root, err := compileHybridSource("function afterName() {\n show(\"Done\")\n}\nafterName()\n", true)
	if err != nil {
		t.Fatal(err)
	}
	changed := false
	for _, item := range root["WFWorkflowActions"].([]any) {
		params, _ := item.(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
		dict, _ := params["WFItems"].(map[string]any)
		v, _ := dict["Value"].(map[string]any)
		fields, _ := v["WFDictionaryFieldValueItems"].([]any)
		if len(fields) != 3 {
			continue
		}
		fields[0], fields[1], fields[2] = fields[2], fields[0], fields[1]
		changed = true
	}
	if !changed {
		t.Fatal("missing call dictionary")
	}
	code := oneImportFixture(t, root, "").FinalSource
	if strings.Count(code, "afterName()") != 2 || strings.Contains(code, "native.action(") {
		t.Fatal(code)
	}
}
