package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
	"github.com/electrikmilk/cherri/internal/shortcutdebug"
	"howett.net/plist"
)

func oneRun(t *testing.T, code string, scenarios ...shortcutdebug.Scenario) ([]byte, shortcutdebug.Report) {
	t.Helper()
	tree := s.Parse(source.NewFile("main.cherri", "main.cherri", 1, code))
	data, origins, issues := compileOne(tree, BuildProfileRelease)
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	r, e := shortcutdebug.Debug(shortcutdebug.Options{Plist: data, Catalog: newDebugCatalog(), Lines: origins.lines, Scenarios: scenarios, Release: true})
	if e != nil || !r.OK {
		t.Fatalf("%v %v", e, r.Findings)
	}
	return data, r
}

func TestOnePrograms(t *testing.T) {
	data, err := os.ReadFile("internal/language/syntax/one/testdata/programs.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct{ ID, Stage, Source string }
	if err = json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		if !strings.Contains("ESW", tc.ID[:1]) {
			continue
		}
		t.Run(tc.ID, func(t *testing.T) {
			_, r := oneRun(t, tc.Source)
			for _, run := range r.Runs {
				t.Log(tc.ID, r.Coverage.Actions, run.Shown, run.Output)
			}
		})
	}
}

func TestOneExecution(t *testing.T) {
	for _, tc := range []struct{ code, shown, cancel string }{
		{`const name="רות"
const json='{"from":"{literal}"}'
show("🧭 {name} · {json}")`, `Show: 🧭 רות · {"from":"{literal}"}`, ""},
		{`const x=Ask("a") ?? Ask("b")
show(x)`, "Ask: a|Show: yes", ""},
		{`show(Ask("a") ?? Ask("b"))`, "Ask: a", "a"},
		{`const x=menu "pick" {item "x": yield "bad"}
show(x)`, "Menu: pick [x]", "pick"},
		{`repeat row for 2 {repeat col for 2 {show("{row}-{col}")}}`, "Show: 1-1|Show: 1-2|Show: 2-1|Show: 2-2", ""},
		{`const xs: List<Text> = []
show(count(xs))
show(count(["a"]))`, "Show: 0|Show: 1", ""},
		{`const x: Number? = 0
show(x ?? 7)
const y: Bool? = false
if y ?? true {show("bad")} else {show("good")}`, "Show: 0|Show: good", ""},
		{`function order(a: Text,b: Text,c: Text) -> Text {return "{a}{b}{c}"}
show(order(Ask("a"),c: Ask("c"),b: Ask("b")))`, "Ask: a|Ask: c|Ask: b|Show: yesBC", ""},
		{`const v = measure("once") do {yield Ask("a")}
show(v)`, "Ask: a|Show: yes", ""},
	} {
		t.Run(tc.shown, func(t *testing.T) {
			_, r := oneRun(t, tc.code, shortcutdebug.Scenario{CancelAt: tc.cancel, Answers: map[string]json.RawMessage{"a": []byte(`"yes"`), "b": []byte(`"B"`), "c": []byte(`"C"`)}})
			run := r.Runs[0]
			if run.Cancelled != (tc.cancel != "") || strings.Join(run.Shown, "|") != tc.shown {
				t.Errorf("got %v, want %s (%v)", run.Shown, tc.shown, r.Findings)
			}
		})
	}
}

func TestOneMetadata(t *testing.T) {
	code := `shortcut "Charging" {
 icon: {"glyph": "car", "color": "red"}
 quickActions: ["finder"]
 noInput: stopWith("Missing input")
 trigger charging(event: .connect)
 trigger charging(event: .disconnect)
}
setup city: Text {prompt: "City"
default: "York"}
const name = uppercase("a")
const where = text(city)
show("{name} {where}")`
	data, r := oneRun(t, code)
	again, _ := oneRun(t, code)
	doc, err := DecodeNativeShortcutDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, again) {
		t.Fatal("unstable generated identities")
	}
	if !reflect.DeepEqual(doc.Header["WFWorkflowTypes"], []any{"QuickActions"}) || !reflect.DeepEqual(doc.Header["WFQuickActionSurfaces"], []any{"Finder"}) {
		t.Fatal(doc.Header)
	}
	qs := doc.Header["WFWorkflowImportQuestions"].([]any)
	q := qs[0].(map[string]any)
	if len(qs) != 1 || fmt.Sprint(q["ActionIndex"]) != "1" || q["ParameterKey"] != "WFTextActionText" || q["DefaultValue"] != "York" {
		t.Fatal(qs)
	}
	if !reflect.DeepEqual(r.Runs[0].Shown, []string{"Show: A York"}) {
		t.Fatal(r.Runs[0])
	}
	for _, code := range []string{
		`action say(message: Text = "yes") -> Text {
 "identifier":"is.workflow.actions.gettext",
 "primary":"message",
 "bindings":{"message":{"key":"WFTextActionText","codec":"text"}}
 }
 show(say())`,
		`const x = native.action("is.workflow.actions.gettext", parameters: {"WFTextActionText":"yes"})
show(x)`} {
		_, r = oneRun(t, code)
		if !reflect.DeepEqual(r.Runs[0].Shown, []string{"Show: yes"}) {
			t.Fatal(r.Runs[0])
		}
	}
}

func TestOneCollectionEdges(t *testing.T) {
	for _, tc := range []struct{ code, want string }{
		{`const a=splitText("solo",separator:",")
show(a[2] ?? "missing")`, "missing"},
		{`const a=splitText("a,,b",separator:",")
const x=a[2]
show(present(x) ? "present" : "missing")`, "present"},
		{`show([[7]][1][1])`, "7"},
		{`const xs=repeat i for 2 {yield [i,i]}
show(count(xs))`, "2"},
		{`const a=repeat i for 1 { yield i }
show(count(a))`, "1"},
		{`const a=repeat i for 0 { yield i }
show(count(a))`, "0"},
		{`const a: List<Text> = []
show(count(a ?? ["x"]))`, "1"},
		{`show(count([""] ?? ["x","y"]))`, "1"},
		{`const a: Number? = none
if present(a) && a>0 {show("bad")}
show("ok")`, "ok"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			_, r := oneRun(t, tc.code)
			if !reflect.DeepEqual(r.Runs[0].Shown, []string{"Show: " + tc.want}) {
				t.Errorf("%v want %s", r.Runs[0].Shown, tc.want)
			}
		})
	}
}

func TestOneEarlyReturn(t *testing.T) {
	_, r := oneRun(t, `function first(n: Number) -> Number {
 repeat row for 2 {
  repeat col for 3 {
   if col == n {return row + col}
   show("{row}-{col}")
  }
  show("after inner")
 }
 return 0
}
show(first(2))
show("caller")`)
	if !reflect.DeepEqual(r.Runs[0].Shown, []string{"Show: 1-1", "Show: 3", "Show: caller"}) {
		t.Fatal(r.Runs[0])
	}
}

func TestOneWiring(t *testing.T) {
	data, report := oneRun(t, `const a=Ask("a")
const b=Ask("b")
show("🧭 {b} {a}")
show(["oak","pine"][2])`)
	doc, err := DecodeNativeShortcutDocument(data)
	if report.Runs[0].OutputType != "" {
		t.Fatal("implicit workflow output")
	}
	if err != nil || len(doc.Actions) != 7 {
		t.Fatalf("expected Ask, Ask, Show, List, Get, Show, Nothing: %v", err)
	}
	actions := doc.Actions
	attachment := func(i int, at string) string {
		t.Helper()
		text := actions[i].Parameters["Text"].(map[string]any)
		if text["WFSerializationType"] != "WFTextTokenString" {
			t.Fatal(text)
		}
		refs := text["Value"].(map[string]any)["attachmentsByRange"].(map[string]any)
		return refs[at].(map[string]any)["OutputUUID"].(string)
	}
	if attachment(2, "{3, 1}") != actions[1].UUID || attachment(2, "{5, 1}") != actions[0].UUID {
		t.Fatal(actions[2])
	}
	get := actions[4].Parameters
	input := get["WFInput"].(map[string]any)["Value"].(map[string]any)
	if fmt.Sprint(get["WFItemIndex"]) != "2" || get["WFItemSpecifier"] != "Item At Index" || input["OutputUUID"] != actions[3].UUID || attachment(5, "{0, 1}") != actions[4].UUID {
		t.Fatal(get)
	}
}

func TestOneCallbackSnapshot(t *testing.T) {
	for _, code := range []string{
		`var total=3
total+=measure("change") do {total=100
 yield 2}
show(total)`,
		`var total=3
show(total + measure("change") do {total=100
 yield 2})`,
	} {
		_, r := oneRun(t, code)
		if !reflect.DeepEqual(r.Runs[0].Shown, []string{"Show: 5"}) {
			t.Fatal(r.Runs[0])
		}
	}
}

func TestOneArchive(t *testing.T) {
	encoded := func(v any) string {
		data, err := plist.Marshal(v, plist.BinaryFormat)
		if err != nil {
			t.Fatal(err)
		}
		return base64.StdEncoding.EncodeToString(data)
	}
	action := map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.nothing", "WFWorkflowActionParameters": map[string]any{"UUID": "00000000-0000-4000-8000-000000000001"}}
	for _, actions := range [][]any{{action}, {action, action}} {
		raw := encoded(map[string]any{"WFWorkflowActions": actions})
		tree := s.Parse(source.NewFile("main.cherri", "main.cherri", 1, `native.workflow("`+raw+`")`))
		data, _, issues := compileOne(tree, BuildProfileRelease)
		if len(actions) == 1 && (len(issues) > 0 || base64.StdEncoding.EncodeToString(data) != raw) {
			t.Fatalf("archive did not round trip: %v", issues)
		}
		if len(actions) > 1 && len(issues) == 0 {
			t.Fatal("accepted duplicate UUID")
		}
	}
	_, r := oneRun(t, `const a=native.action("is.workflow.actions.gettext", parameters: {"WFTextActionText":native.plist("`+encoded("hello")+`")})
const b=native.action("is.workflow.actions.gettext", parameters: {"WFTextActionText":native.ref(a)})
show(b)`)
	if !reflect.DeepEqual(r.Runs[0].Shown, []string{"Show: hello"}) {
		t.Fatal(r.Runs[0])
	}
}

func TestOneOptionalWrites(t *testing.T) {
	_, r := oneRun(t, `var n: Number? = none
show(n ?? 7)
n = 0
show(n ?? 7)
n = none
show(n ?? 7)
var value: Text? = ""
if present(value) {show("present")}
value = none
if present(value) {show("bad")}
show(value ?? "missing")`)
	if !reflect.DeepEqual(r.Runs[0].Shown, []string{"Show: 7", "Show: 0", "Show: 7", "Show: present", "Show: missing"}) {
		t.Fatal(r.Runs[0])
	}
}

func TestOneRejectBeforeEmission(t *testing.T) {
	for _, src := range []string{
		`shortcut "X" {outputs: ["text"]}
output(1)`,
		`shortcut "X" {inputs: []}
show(present(ShortcutInput))`,
		`setup user: Text {prompt: "Name"}
if false {show(text(user))}`,
		`native.action("is.workflow.actions.gettext", parameters: {"unknown":1})`,
		`native.workflow("AAAA")`,
		`show(number(Ask("price")))`,
	} {
		data, _, issues := compileOne(s.Parse(source.NewFile("main.cherri", "main.cherri", 1, src)), BuildProfileRelease)
		if len(data) > 0 || len(issues) == 0 || issues[0].Stage == "syntax" {
			t.Errorf("expected semantic rejection of %s: %v", src, issues)
		}
	}
}

func TestOneSchedules(t *testing.T) {
	for _, tc := range []struct {
		name, code, want string
		mocks            []shortcutdebug.Mock
	}{
		{"bypass", `const x=cache("zero", ttl: 0) do {yield 7}
show(x)`, "Show: 7", nil},
		{"hit", `repeat i for 2 {
 const x=cache("recent", ttl: 300) do {show("miss")
 yield "hit"}
 show(x)
}`, "Show: miss|Show: hit|Show: hit", nil},
		{"no pages", `const pages=paginate("https://example.invalid/items", maxPages: 0) do page in {
 show("bad")
}
show(count(pages))`, "Show: 0", nil},
		{"page", `const pages=paginate("https://example.invalid/items", maxPages: 1) do page in {
 show(require(page["name"]))
}
show(count(pages))`, "Show: page|Show: 1", []shortcutdebug.Mock{{Action: "downloadurl", Output: json.RawMessage(`{"items":[{"id":"sample"}],"name":"page"}`)}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, r := oneRun(t, tc.code, shortcutdebug.Scenario{Name: "fixed", Now: "2026-12-26T12:00:00Z", TimeZone: "UTC", Mocks: tc.mocks})
			if got := strings.Join(r.Runs[0].Shown, "|"); got != tc.want {
				t.Fatalf("got %s, expected %s, %v", got, tc.want, r.Findings)
			}
		})
	}
}
