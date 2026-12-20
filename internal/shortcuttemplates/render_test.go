package shortcuttemplates

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func testResolver(id string) (Action, error) {
	switch id {
	case "lookup":
		return Action{Name: "lookup", Output: "text", Params: []Param{{Name: "query", Type: "text"}}}, nil
	case "pick":
		return Action{Name: "pick", Output: "text", Intent: "iTorahShowMixedMenuIntent", Params: []Param{{Name: "json", Type: "text"}}}, nil
	case "notify":
		return Action{Name: "notify"}, nil
	}
	return Action{}, fmt.Errorf("unknown action")
}

func TestServerSharesDefinitionsAndDispatch(t *testing.T) {
	var p = Plan{Kind: "smcp-server", Title: "Synthetic", Options: []Option{
		{Name: "get_data", Description: "Search", Actions: []Step{{ID: "lookup", Args: []any{map[string]any{"argument": "term"}}}, {ID: "lookup", Args: []any{map[string]any{"previous": true}}}}},
		{Name: "notify", Actions: []Step{{ID: "notify"}}},
	}}
	var src, err = Render(p, testResolver)
	if err != nil {
		t.Fatal(err)
	}
	var payload string
	var line = strings.Split(src, "\n")[2]
	if err := json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimPrefix(line, "output("), ")")), &payload); err != nil {
		t.Fatal(err)
	}
	var defs []struct {
		Name        string
		InputSchema struct {
			Properties map[string]map[string]string
			Required   []string
		}
	}
	if err := json.Unmarshal([]byte(payload), &defs); err != nil {
		t.Fatal(err)
	}
	if len(defs) != 2 || defs[0].InputSchema.Properties["term"]["type"] != "string" || strings.Join(defs[0].InputSchema.Required, ",") != "term" {
		t.Fatal(payload)
	}
	for i, def := range defs {
		if def.Name != p.Options[i].Name || strings.Count(src, "if toolName.text == "+quote(def.Name)) != 1 {
			t.Fatal(src)
		}
	}
	for _, s := range []string{"if !ShortcutInput {", "getValue(request, key: \"args\")", "lookup(query: step2)", "output(step3)", "output(\"OK\")", "Unknown SMCP tool"} {
		if !strings.Contains(src, s) {
			t.Fatal(src)
		}
	}
}

func TestMenuBranchesAndEscaping(t *testing.T) {
	var label = "בחירה\"}\nnotify()\n{"
	var p = Plan{Kind: "native-menu", Title: "בחר", Options: []Option{{Label: label, Options: []Option{{Label: "inner", Actions: []Step{{ID: "notify"}}}}}}}
	var src, err = Render(p, testResolver)
	if err != nil || strings.Count(src, "menu(") != 2 || strings.Count(src, "\nnotify()\n") != 1 {
		t.Fatal(err, src)
	}
	p.Kind = "mixed-menu"
	p.Picker = "pick"
	p.Options = append(p.Options, Option{Label: label, Type: "vcard", Actions: []Step{{ID: "notify"}}})
	src, err = Render(p, testResolver)
	if err != nil || strings.Count(src, "pick(json:") != 2 || !strings.Contains(src, "if step3.text == \"row2\"") || !strings.Contains(src, "getValue(step2, key: \"id\")") {
		t.Fatal(err, src)
	}
}

func TestTemplateErrorsDoNotLeakPartialSource(t *testing.T) {
	var op = Option{Name: "one", Actions: []Step{{ID: "notify"}}}
	for _, p := range []Plan{
		{Kind: "smcp-server", Title: "S", Options: []Option{op, op}},
		{Kind: "smcp-server", Title: "S", Options: []Option{{Name: "bad name", Actions: op.Actions}}},
		{Kind: "native-menu", Title: "T", Options: []Option{{Label: "L", Actions: []Step{{ID: "missing"}}}}},
		{Kind: "native-menu", Title: "T", Options: []Option{{Label: "L", Actions: []Step{{ID: "lookup", Args: []any{map[string]any{"previous": true}}}}}}},
		{Kind: "mixed-menu", Title: "T", Picker: "notify", Options: []Option{{Label: "L", Actions: op.Actions}}},
	} {
		if src, err := Render(p, testResolver); err == nil || src != "" {
			t.Fatal(p, src)
		}
	}
}

func TestNativeBindings(t *testing.T) {
	entity := Param{Type: "variable", SwiftType: "Task"}
	producer := Action{Output: "variable", SwiftType: "Task"}
	if v, e := renderValue(map[string]any{"shortcutInput": true}, entity, "", Action{}, nil); e != nil || v != "ShortcutInput" {
		t.Fatalf("%s: %v", v, e)
	}
	if v, e := renderValue(map[string]any{"previous": true}, entity, "step1", producer, &arguments{}); e != nil || v != "step1" {
		t.Fatalf("%s: %v", v, e)
	}
	for _, value := range []any{"text", false, json.Number("0"), map[string]any{"argument": "task"}, map[string]any{"shortcutInput": true}} {
		if _, e := renderValue(value, entity, "", Action{}, &arguments{}); e == nil {
			t.Fatalf("accepted %v as task", value)
		}
	}
	if _, e := renderValue(map[string]any{"previous": true}, entity, "step1", Action{Output: "variable", SwiftType: "[Task]"}, nil); e == nil {
		t.Fatal("accepted list as task")
	}
	for _, tc := range []struct {
		v         any
		typ, want string
	}{{false, "bool", "false"}, {json.Number("0"), "number", "0"}, {"", "text", `""`}} {
		if v, e := renderValue(tc.v, Param{Type: tc.typ}, "", Action{}, nil); e != nil || v != tc.want {
			t.Fatalf("%s: %v", v, e)
		}
	}
}
