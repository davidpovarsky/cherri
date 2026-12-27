package service

import (
	"fmt"
	"strings"
	"testing"

	a "github.com/electrikmilk/cherri/internal/language/analysis/one"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

func TestOneAdvice(t *testing.T) {
	count := 0
	verify := func(code, want string, parts ...string) {
		t.Helper()
		count++
		p := a.Check(s.Parse(source.NewFile("m", "m", 1, code)))
		if len(p.Diagnostics) == 0 {
			t.Errorf("expected diagnostic for %s", code)
			return
		}
		message := p.Diagnostics[0].Message
		for _, part := range parts {
			if !strings.Contains(message, part) {
				t.Errorf("%s missing %q in %s", code, part, message)
			}
		}
		svc := oneService(t, code)
		issues, _ := svc.Analyze(oneURIForTest)
		if len(issues) == 0 || issues[0].Message != message {
			t.Errorf("%s editor %v check %s", code, issues, message)
		}
		fixes := svc.QuickFixes(oneURIForTest)
		if want == "" {
			if len(fixes) > 0 || strings.Contains(message, "\nTry ") && !strings.Contains(message, "Syntax example only") {
				t.Errorf("unsafe repair %s %s %+v", code, message, fixes)
			}
			return
		}
		if len(fixes) != 1 {
			t.Errorf("expected one fix for %s got %v (%s)", code, fixes, message)
			return
		}
		e := fixes[0].Edit
		if got := code[:e.Span.Start.ByteOffset] + e.NewText + code[e.Span.End.ByteOffset:]; got != want {
			t.Errorf("got %s want %s", got, want)
		}
	}
	for _, op := range []string{"add", "subtract"} {
		for _, n := range []string{"1", "37", `Ask("How many?")`} {
			for long, unit := range map[string]string{"hours": "hr", "minutes": "min", "seconds": "sec", "years": "yr"} {
				src := fmt.Sprintf("show(adjustDate(currentDate(), %s: %s, unit: .%s))", op, n, long)
				verify(src, strings.Replace(src, "."+long, "."+unit, 1), "unit: ."+unit)
			}
			verify(fmt.Sprintf("adjustDate(currentDate(), %s: %s, unit: .fortnight)", op, n), "", "Choose a unit")
		}
	}
	for _, arg := range []string{`"tree"`, `Ask("Tree")`, `trimWhitespace(Ask("Tree"))`} {
		for _, op := range []string{"uppercase", "lowercase", "titleCase", "alternatingCase"} {
			verify("show(changeCase("+arg+", case: ."+op+"))", "", op+"(Text)")
		}
		for _, pattern := range []string{"uppercase(%s, unused: Ask(\"Lost\"))", "lowercase(%s, Ask(\"Lost\"))", "matchText(%s, pattern: Ask(\"One\"), pattern: Ask(\"Two\"))", "date(%s, unknown: Ask(\"Lost\"))"} {
			verify(fmt.Sprintf(pattern, arg), "")
		}
		verify("matchText("+arg+", patern:Ask(\"Find\"))", "matchText("+arg+", pattern: Ask(\"Find\"))")
	}
	verify(`setup location: Text = Ask("Studio", default: "Loft")`, "", "setup location: Text {", "prompt:", "default:", "text(location)")
	for _, field := range []string{"accepts [Text]", `accepts: ["text"]`} {
		verify(`shortcut "Clip" { `+field+" }\nshow(1)", "", "ShortcutInput", `from: ["sharesheet"]`, `inputs: ["text"]`, "quickActions")
	}
	for _, src := range []string{`date(Ask("Start"))`, `show(date(Ask("When")))`, `startTimer(qty(1,"hours"))`, `startTimer(qty(1,"kg"))`, `startTimer(qty(2,"days"))`, `show(1/0)`, `sendMessage(Ask("Body"))`, `adjustDate(currentDate(), add: 3)`, `show(["a"][0])`, `date("2026-02-29 12:00")`, `show(uppercase(getDictionary('{}')))`, `unknownWork(Ask("A"), Ask("B"))`} {
		verify(src, "")
	}
	verify(`shortcut "AM" {trigger time(hour: 6, minute: 7)}
show(1)`, "", `time: "06:07"`)
	t.Logf("audited %d generated check/editor errors", count)
}

func TestOneSearchAdvice(t *testing.T) {
	for _, name := range []string{"getDictionaryFromInput", "addNewReminder", "makeTextUppercase", "unknownWork"} {
		p := a.Check(s.Parse(source.NewFile("m", "m", 1, name+`("Milk")`)))
		if len(p.Diagnostics) == 0 {
			t.Fatal(name)
		}
		msg := p.Diagnostics[0].Message
		if strings.Count(msg, " -> ") != 3 {
			t.Errorf("%s %s", name, msg)
		}
		for _, v := range schema.DefaultOneCatalog().Search(name, 3) {
			docs, err := OneActionDocs(v.Name)
			if err != nil || !strings.Contains(msg, v.Signature()) || !strings.HasPrefix(docs, v.Signature()+"\n") && docs != v.Signature() {
				t.Errorf("%s %v %s %s", name, err, msg, docs)
			}
		}
	}
}

// Every action gets an unrecognized label with a nested effect. Even an
// otherwise valid zero-argument call must not become a proposed replacement.
func TestOneAdviceAcrossCatalog(t *testing.T) {
	svc := NewService(nil)
	svc.ConfigureOne(true, nil)
	count := 0
	for _, v := range schema.DefaultOneCatalog().Actions {
		if v.Structured || v.Name == "rawAction" {
			continue
		}
		code := v.Name + `(unrecognizedArgument: Ask("Keep me"))`
		count++
		svc.OpenDocument(oneURIForTest, count, code)
		issues, _ := svc.Analyze(oneURIForTest)
		if len(issues) == 0 || strings.Contains(issues[0].Message, "\nTry ") || issues[0].Code == "E_ONE_INTERNAL" || len(svc.QuickFixes(oneURIForTest)) > 0 {
			t.Errorf("%s %+v", code, issues)
		}
	}
	t.Logf("checked %d unknown labels", count)
}

func TestOneSearchSignatures(t *testing.T) {
	for _, v := range schema.DefaultOneCatalog().Actions {
		if v.Structured || v.Action.CallableName == "rawAction" {
			continue
		}
		text, err := OneActionDocs(v.Name)
		line, _, _ := strings.Cut(text, "\n")
		if err != nil || v.Signature() != line {
			t.Errorf("%s: %s differs from %s (%v)", v.Name, v.Signature(), line, err)
		}
	}
}
