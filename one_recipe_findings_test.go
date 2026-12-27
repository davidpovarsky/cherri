package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/edition"
	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
	"github.com/electrikmilk/cherri/internal/shortcutdebug"
)

func TestOneRecipeFindings(t *testing.T) {
	check := func(src string) []s.Diagnostic {
		_, _, ds := compileOne(s.Parse(source.NewFile("m", "m", 1, src)), BuildProfileRelease)
		return ds
	}
	for _, tc := range []struct{ bad, start, tail string }{
		{`setup location: Text = Ask("Studio", default: "Loft")`, "setup location: Text {", "\noutput(studio)"},
		{`shortcut "Clip" { accepts [Text] }`, "shortcut \"Clip\" {", ""},
	} {
		ds := check(tc.bad)
		if len(ds) == 0 || strings.Contains(ds[0].Message, "==") {
			t.Fatal(ds)
		}
		_, rest, ok := strings.Cut(ds[0].Message, tc.start)
		if issues := check(tc.start + rest + tc.tail); !ok || len(issues) > 0 {
			t.Error(ds, issues)
		}
	}
	ds := check(`const object = getDictionary(Ask("JSON"))
show(object["name"] ?? "Guest")`)
	if len(ds) == 0 || ds[0].Span.Start.Line != 2 || !strings.Contains(ds[0].Message, `object["name"]`) || !strings.Contains(ds[0].Message, "shape") || !strings.Contains(ds[0].Message, "absence and emptiness") {
		t.Fatal(ds)
	}
}

func TestOneReviewSuggestions(t *testing.T) {
	count := 0
	for _, ed := range []edition.ID{edition.One, edition.V2, edition.Legacy} {
		for _, amount := range []int{1, 19} {
			for _, bad := range []string{`changeCase(Ask("Tree"), case: .uppercase)`, `uppercase("hi", unused: Ask("Keep"))`, `lowercase("hi", Ask("Keep"))`, `adjustDate(currentDate(), add: %d, unit: .hours)`, `adjustDate(currentDate(), subtract: %d, unit: .badScale)`} {
				src := strings.ReplaceAll(bad, "%d", fmt.Sprint(amount)) + "\n"
				path := conversionFixture(t, src)
				// Classic conversion launches the current executable. Invoke the
				// CLI explicitly so a test binary cannot launch itself.
				var r conversion
				cmd := exec.Command(roundTripBinary(t), "convert", path, "--from="+string(ed), "--json")
				raw, err := cmd.Output()
				if err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 || json.Unmarshal(raw, &r) != nil {
					t.Fatalf("%s %s %v %s", ed, src, err, raw)
				}
				if r.Note != "" || r.Preview != "" || r.Reason == "" || strings.Contains(r.Reason, "compiler failure:") || strings.Contains(r.Reason, "Try titleCase(") || strings.Contains(r.Reason, "unit: .days)") || strings.Contains(r.Reason, `Try uppercase("hi")`) {
					t.Errorf("%s %s %+v", ed, src, r)
				}
				count++
			}
		}
	}
	t.Logf("audited %d failed conversions", count)
}

func TestOneTrace(t *testing.T) {
	trace := func(code, scenario string) shortcutdebug.Report {
		t.Helper()
		data, o, ds := compileOne(s.Parse(source.NewFile("m", "m", 1, code)), BuildProfileRelease)
		if len(ds) > 0 {
			t.Fatal(ds)
		}
		var sc shortcutdebug.Scenario
		if err := json.Unmarshal([]byte(scenario), &sc); err != nil {
			t.Fatal(err)
		}
		r, err := shortcutdebug.Debug(shortcutdebug.Options{Plist: data, Authored: o.authored, Lines: o.lines, Catalog: newDebugCatalog(), Scenarios: []shortcutdebug.Scenario{sc}, Release: true})
		if err != nil || !r.OK {
			t.Fatal(r.Findings, err)
		}
		return r
	}
	for _, tc := range []struct{ code, scenario, source, key string }{
		{`output(Ask("Pass"))`, `{"answers":{"Pass":"hello"}}`, "Ask", "prompt"},
		{`show(lowercase("Tree"))`, "{}", "lowercase", "changeCase"},
		{`getContentsOfURL("https://example.invalid")`, `{"samples":[{"action":"downloadURL","output":"a"}]}`, "getContentsOfURL", "downloadURL"},
		{`saveFile("Draft")`, "{}", "saveFile", "saveFilePrompt"},
		{`saveFile("Draft",to:"x.txt")`, "{}", "saveFile", "saveFile"},
	} {
		run := trace(tc.code, tc.scenario).Runs[0]
		if !slices.ContainsFunc(run.Steps, func(s *shortcutdebug.Step) bool {
			return s.Authored == tc.source && s.SampleKey == tc.key && s.Do == tc.key && s.Line == 1
		}) {
			for _, step := range run.Steps {
				t.Errorf("%s %+v", tc.code, step)
			}
		}
		if tc.source == "saveFile" && (len(run.Effects) != 1 || run.Effects[0].SampleKey != tc.key || run.Effects[0].Authored != "saveFile") {
			t.Error(run.Effects)
		}
	}
	run := trace(`for product in ["Rice","Tea"] {addReminder("Buy {product}")}`, "{}").Runs[0]
	if len(run.Effects) != 1 || len(run.EffectVisits) != 2 || !strings.Contains(run.EffectVisits[0].Details, "Buy Rice") || !strings.Contains(run.EffectVisits[1].Details, "Buy Tea") || run.EffectVisits[0].Action != run.EffectVisits[1].Action {
		t.Fatal(run)
	}
	many := trace(`repeat i for 70 {copyToClipboard("No. {i}")}`, "{}").Runs[0]
	if len(many.Effects) != 1 || len(many.EffectVisits) != 64 || many.HiddenVisits != 6 {
		t.Fatal(len(many.Effects), len(many.EffectVisits), many.HiddenVisits)
	}
	for _, tc := range []struct {
		tail string
		warn bool
	}{
		{`if present(error) {show(getText(error))}`, false},
		{`if present(ShortcutInput) {show("yes")}`, true},
		{`show("end")`, true},
	} {
		r := trace("const reply = getDictionary(Ask(\"Object\"))\nconst error = reply[\"error\"]\n"+tc.tail, `{"input":"x","answers":{"Object":"{}"}}`)
		warns := slices.ContainsFunc(r.Findings, func(f shortcutdebug.Finding) bool { return f.Code == "W_MISSING_KEY" })
		note := slices.ContainsFunc(r.Runs[0].Steps, func(step *shortcutdebug.Step) bool { return strings.Contains(step.Note, `Key "error"`) })
		if warns != tc.warn || note == tc.warn {
			t.Errorf("%s warnings %v note %t", tc.tail, r.Findings, note)
		}
	}
}

func TestOneSearchCLI(t *testing.T) {
	for _, tc := range []struct {
		args  []string
		first string
		count int
	}{
		{[]string{"docs", "matchText", "--edition=one"}, "matchText(Text, pattern: Text", 1},
		{[]string{"docs", "--edition=one", "--search", "make", "text", "uppercase"}, "uppercase(Text)", 10},
		{[]string{"docs", "--search=battery", "--edition=one"}, "getBatteryLevel(", 10},
		{[]string{"docs", "--edition=one", "--search", "סוללה"}, "getBatteryLevel(", 10},
	} {
		raw, err := exec.Command(roundTripBinary(t), tc.args...).CombinedOutput()
		text := string(raw)
		if err != nil || !strings.HasPrefix(text, tc.first) || strings.Count(text, " -> ") != tc.count {
			t.Fatalf("%v %v %.600s", tc.args, err, text)
		}
	}
}
