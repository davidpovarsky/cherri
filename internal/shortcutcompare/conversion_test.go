package shortcutcompare

import "testing"

func TestConversionGraph(t *testing.T) {
	action := func(id string, params map[string]any) map[string]any {
		return map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions." + id, "WFWorkflowActionParameters": params}
	}
	graph := func(first, second string) map[string]any {
		return map[string]any{
			"WFWorkflowActions": []any{
				action("number", map[string]any{"UUID": first, "WFNumberActionNumber": uint64(1)}),
				action("number", map[string]any{"UUID": second, "WFNumberActionNumber": uint64(2)}),
				action("showresult", map[string]any{"OutputUUID": first, "Prompt": "ask"}),
			},
			"WFWorkflowImportQuestions": []any{map[string]any{"ActionIndex": uint64(2), "ParameterKey": "Prompt", "Text": "setup"}},
			"WFWorkflowClientVersion":   "27",
			"WFWorkflowTriggers":        []any{map[string]any{"WFTriggerUUID": "A", "level": 20}},
		}
	}
	a, b := graph("A", "B"), graph("C", "D")
	if !CompareConversion(a, b, nil).Equal {
		t.Fatal("UUID renaming")
	}
	for name, edit := range map[string]func(map[string]any){
		"producer": func(d map[string]any) {
			d["WFWorkflowActions"].([]any)[2].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)["OutputUUID"] = "D"
		},
		"prompt": func(d map[string]any) {
			d["WFWorkflowActions"].([]any)[2].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)["Prompt"] = "other"
		},
		"order": func(d map[string]any) { xs := d["WFWorkflowActions"].([]any); xs[0], xs[1] = xs[1], xs[0] },
		"kind": func(d map[string]any) {
			d["WFWorkflowActions"].([]any)[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)["WFNumberActionNumber"] = float64(1)
		},
		"question":            func(d map[string]any) { d["WFWorkflowImportQuestions"].([]any)[0].(map[string]any)["ActionIndex"] = 1 },
		"header":              func(d map[string]any) { d["WFWorkflowClientVersion"] = "other" },
		"trigger":             func(d map[string]any) { d["WFWorkflowTriggers"].([]any)[0].(map[string]any)["level"] = 19.99 },
		"explicit trigger ID": func(d map[string]any) { d["WFWorkflowTriggers"].([]any)[0].(map[string]any)["WFTriggerUUID"] = "B" },
	} {
		next := deepCloneMap(b)
		edit(next)
		if CompareConversion(a, next, nil).Equal {
			t.Errorf("%s changed silently", name)
		}
	}
}

func TestConversionDisplayNormalization(t *testing.T) {
	text := map[string]any{
		"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
		"WFWorkflowActionParameters": map[string]any{"UUID": "t", "CustomOutputName": "who", "WFTextActionText": "Ada"},
	}
	token := map[string]any{"Type": "ActionOutput", "OutputUUID": "t", "OutputName": "who"}
	holes := map[string]any{"{2, 1}": token}
	show := func(value any) any {
		return map[string]any{
			"WFWorkflowActionIdentifier": "is.workflow.actions.showresult",
			"WFWorkflowActionParameters": map[string]any{"Text": value},
		}
	}
	graph := func(index int, actions ...any) map[string]any {
		return map[string]any{"WFWorkflowActions": actions,
			"WFWorkflowImportQuestions": []any{map[string]any{"ActionIndex": index, "ParameterKey": "Text", "Text": "Name?"}}}
	}
	before := graph(1, text, show(map[string]any{"WFSerializationType": "WFTextTokenString", "Value": map[string]any{
		"string": "🧭\ufffc!", "attachmentsByRange": holes,
	}}))
	after := graph(0, show("🧭Ada!"), map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"})
	if !CompareConversion(before, after, nil).Equal {
		t.Fatal("single-use literal and relocated question")
	}
	token["Aggrandizements"] = []any{}
	if CompareConversion(before, after, nil).Equal {
		t.Fatal("discarded attachment metadata")
	}
	delete(token, "Aggrandizements")
	delete(holes, "{2, 1}")
	holes["{1, 1}"] = token
	if CompareConversion(before, after, nil).Equal {
		t.Fatal("accepted non-UTF16 offset")
	}
	delete(holes, "{1, 1}")
	holes["{2, 1}"] = token
	q := before["WFWorkflowImportQuestions"].([]any)[0].(map[string]any)
	q["ActionIndex"] = 0
	if CompareConversion(before, after, nil).Equal {
		t.Fatal("removed setup target")
	}
	q["ActionIndex"] = 2
	if ValidateConversionDocument(before) == nil {
		t.Fatal("accepted dangling question")
	}
}
