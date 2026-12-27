package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
	"github.com/electrikmilk/cherri/internal/shortcutdebug"
)

func TestOneReview(t *testing.T) {
	for _, tc := range []struct{ code, shown string }{
		{`const v=if empty("x") {yield "a"} else if true {yield "b"} else {yield "c"}
show(v)`, "Show: b"},
		{`var x: Text?="hi"
if present(x) {if true {x=none}
if present(x) {show("wrong")}}
show("ok")`, "Show: ok"},
		{`const a: List<Text>? = []
show(present(a) ? "yes":"no")
show(count(require(a)))`, "Show: yes|Show: 0"},
		{`var a: List<Text>? = none
show(present(a) ? "wrong":"missing")
a=[]
show(present(a) ? "empty":"wrong")
show(count(require(a)))
a=["one"]
show(count(require(a)))
a=none
show(present(a) ? "wrong":"cleared")`, "Show: missing|Show: empty|Show: 0|Show: 1|Show: cleared"},
		{`var a: List<Text>? = []
show(present(a) ? "yes":"no")
show(count(require(a)))`, "Show: yes|Show: 0"},
		{`show(count(getFirstItem([[1,2]])))
show(count(getLastItem([[1,2,3]])))`, "Show: 2|Show: 3"},
		{`const x=[] ?? ["a"]
show(count(x))`, "Show: 1"},
		{`show(true ? "a":Ask("skipped"))`, "Show: a"},
	} {
		data, r := oneRun(t, tc.code)
		if got := strings.Join(r.Runs[0].Shown, "|"); got != tc.shown {
			t.Errorf("%s got %q", tc.code, got)
		}
		doc, err := DecodeNativeShortcutDocument(data)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(tc.code, "skipped") && (len(doc.Actions) != 2 || doc.Actions[1].Identifier != "is.workflow.actions.nothing") {
			t.Fatal("kept unreachable branch")
		}
		if strings.Contains(tc.code, "getLastItem") {
			d, _ := DecodeNativeShortcutDocument(data)
			for i, a := range d.Actions {
				if a.Parameters["WFCountType"] == "Items" {
					prev := d.Actions[i-1]
					if prev.Parameters["WFDictionaryKey"] != "items" || !reflect.DeepEqual(a.ReferencedUUIDs, []string{prev.UUID}) {
						t.Fatal(a, prev)
					}
				}
			}
		}
	}
	for _, typ := range []string{"JSON", "Text | Number", "AnyContent"} {
		_, r := oneRun(t, "const x: "+typ+" = text(\"\")\noutput(x ?? \"fallback\")")
		if r.Runs[0].Output != "fallback" {
			t.Fatal(typ, r.Runs[0])
		}
	}
	_, r := oneRun(t, `const a: JSON = {}
output(a ?? {"k":1})`)
	if r.Runs[0].Output != `{"k":1}` {
		t.Fatal(r.Runs[0])
	}
	_, r = oneRun(t, `if [1][1] > 0 {show("yes")}`)
	for _, step := range r.Runs[0].Steps {
		if step.Line != 1 {
			t.Fatal(step)
		}
	}
	for _, body := range []string{`show(["x"][i] ?? "miss")`, `repeat j for i {stop()}`} {
		_, r = oneRun(t, "const i: Number=Ask(\"i\")\n"+body, shortcutdebug.Scenario{Answers: map[string]json.RawMessage{"i": []byte("9007199254740992")}})
		if !strings.Contains(strings.Join(r.Runs[0].Shown, "|"), "exact integer limit") {
			t.Fatal(r.Runs[0])
		}
	}
}

func TestOneReviewReject(t *testing.T) {
	for _, tc := range []struct{ src, hint string }{
		{`output([[1],[2]])`, "Nested lists"},
		{`const rows=[[1],[2]]
const data: AnyContent=rows
output(data)`, "Nested lists"},
		{`const rows=[[1],[2]]
output({"x":rows})`, "Nested lists"},
		{`var x: Text?="yes"
repeat i for 0 { if !present(x) {stop()} }
show(x)`, "optional"},
		{`const rows: JSON=[[1,2]]
output(rows)`, "Nested lists"},
		{`var x: Text?="yes"
menu "Which" {
 item "A": if !present(x) {stop()}
 item "B": show(x)
}`, "optional"},
		{`var x: Text?="yes"
if present(x) && measure("check") do { x=none
yield true } {show(x)}`, "optional"},
		{`const x:JSON=null`, "JSON null"},
		{`show(splitText("solo",separator:",")[9007199254740991+1] ?? "bad")`, "9007199254740991"},
		{`repeat i for (9007199254740991+1){stop()}`, "9007199254740991"},
		{`var x: Text?="yes"
if present(x) { if true { x=none }
show(x) }`, "optional"},
		{`var x: Text?="yes"
if present(x) { measure("clear") do {x=none}
show(x) }`, "optional"},
		{`const a: AnyContent=downloadURL("https://example.invalid")
show(a ?? "bad")`, "opaque"},
	} {
		data, _, issues := compileOne(s.Parse(source.NewFile("m", "m", 1, tc.src)), BuildProfileRelease)
		if len(data) > 0 || len(issues) == 0 || !strings.Contains(strings.ToLower(issues[0].Message+issues[0].Code), strings.ToLower(tc.hint)) {
			t.Errorf("%s %v", tc.src, issues)
		}
	}
}

func TestOneNaturalCalls(t *testing.T) {
	code := `const body=Ask("Body")
const destination=Ask("Destination")
saveFile(body,to:"note.txt")
sendMessage(body,recipients:destination)
appendToNote(body,note:"Ideas")
show(count(matchText(body,pattern:"[0-9]+")))
createNote(body)
show(count(findNotes("Diary")))
show(adjustDate(currentDate(),add:1,unit:.days))
quickLook(selectFiles(selectMultiple:true))`
	data, _, issues := compileOne(s.Parse(source.NewFile("m", "m", 1, code)), BuildProfileRelease)
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	d, err := DecodeNativeShortcutDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	a := d.Actions
	first, second := a[0].UUID, a[1].UUID
	if first == "" || second == "" || first == second {
		t.Fatal("missing producer")
	}
	input := func(v any) string {
		t.Helper()
		payload := v.(map[string]any)["Value"].(map[string]any)
		if refs, ok := payload["attachmentsByRange"].(map[string]any); ok {
			payload = refs["{0, 1}"].(map[string]any)
		}
		return payload["OutputUUID"].(string)
	}
	checks := 0
	for _, action := range a {
		p := action.Parameters
		switch action.Identifier {
		case "is.workflow.actions.documentpicker.save":
			checks++
			if input(p["WFInput"]) != first || p["WFFileDestinationPath"] != "note.txt" || p["WFAskWhereToSave"] != false {
				t.Fatal(p)
			}
		case "is.workflow.actions.sendmessage":
			checks++
			if input(p["WFSendMessageContent"]) != first || input(p["WFSendMessageActionRecipients"]) != second {
				t.Fatal(p)
			}
		case "is.workflow.actions.appendnote":
			checks++
			if p["WFNote"] != "Ideas" || input(p["WFInput"]) != first {
				t.Fatal(p)
			}
		case "is.workflow.actions.text.match":
			checks++
			if p["WFMatchTextPattern"] != "[0-9]+" || input(p["text"]) != first {
				t.Fatal(p)
			}
		case "com.apple.mobilenotes.SharingExtension":
			checks++
			if p["interpretAsMarkdown"] != false || input(p["contents"]) != first {
				t.Fatal(p)
			}
		case "is.workflow.actions.filter.notes":
			checks++
			templates := p["WFContentItemFilter"].(map[string]any)["Value"].(map[string]any)["WFActionParameterFilterTemplates"].([]any)
			row := templates[0].(map[string]any)
			if row["Property"] != "Name" || row["Values"].(map[string]any)["String"] != "Diary" {
				t.Fatal(p)
			}
		case "is.workflow.actions.adjustdate":
			checks++
			duration := p["WFDuration"].(map[string]any)["Value"].(map[string]any)
			if duration["Unit"] != "days" || duration["Magnitude"] != "1" || p["WFAdjustOperation"] != "Add" {
				t.Fatal(p)
			}
		case "is.workflow.actions.file.select":
			checks++
			if p["SelectMultiple"] != true {
				t.Fatal(p)
			}
		}
	}
	if checks != 8 {
		t.Fatal(checks)
	}
}

// Keep this boundary explicit until an Apple round trip establishes a
// literal Boolean producer. A numeric zero is not Boolean type evidence.
func TestOneBooleanTransport(t *testing.T) {
	data, report := oneRun(t, `shortcut "Check" {outputs:["Bool"]}
output(false)`)
	doc, err := DecodeNativeShortcutDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Actions) != 2 {
		t.Fatal(doc.Actions)
	}
	producer, out := doc.Actions[0], doc.Actions[1]
	if producer.Identifier != "is.workflow.actions.number" || producer.UUID == "" ||
		out.Identifier != "is.workflow.actions.output" || !reflect.DeepEqual(out.ReferencedUUIDs, []string{producer.UUID}) || report.Runs[0].Output != "0" {
		t.Fatal(producer, out, report.Runs[0])
	}
}

func TestOneCallCorrections(t *testing.T) {
	for _, src := range []string{`print("hi")`, `date("2026-02-29 12:00")`, `show(["a"][0])`, `show(1/0)`, `show({"a":1}["b"])`, `sendMessage("hi")`, `startTimer(qty(1,"kg"))`, `matchText("abc", patern:"b")`, `playMusic()`, `adjustDate(currentDate(),add:1)`, `getFileSize(selectFile())`, `quickLok("hello")`, `sendEmail("Report",to:"a@example.invalid",subject:"Daily")`} {
		parse := func(code string) *s.Program { return s.Parse(source.NewFile("m", "m", 1, code)) }
		_, _, issues := compileOne(parse(src), BuildProfileRelease)
		if len(issues) == 0 {
			t.Errorf("missing diagnostic for %s", src)
			continue
		}
		_, hint, ok := strings.Cut(issues[0].Message, "\nTry ")
		if !ok {
			t.Errorf("%s lacked a call: %v", src, issues)
			continue
		}
		if _, _, issues = compileOne(parse(hint), BuildProfileRelease); len(issues) > 0 {
			t.Errorf("%s suggested %s: %v", src, hint, issues)
		}
	}
}
