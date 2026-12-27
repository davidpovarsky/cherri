package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func rejectSource(t *testing.T, source, want string) {
	t.Helper()
	var file = filepath.Join(t.TempDir(), "reject.cherri")
	if err := os.WriteFile(file, []byte(source+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var msg = compileInSubprocess(t, file)
	if !strings.Contains(msg, "Error: ") || !strings.Contains(msg, want) || !regexp.MustCompile(`\([1-9]\d*:[1-9]\d*\)`).MatchString(msg) || strings.Contains(msg, "panic:") {
		t.Errorf("%s: expected located %q, got %s", source, want, msg)
	}
	if _, err := os.Stat(strings.TrimSuffix(file, ".cherri") + unsignedEnd); !os.IsNotExist(err) {
		t.Error("unexpected shortcut")
	}
}

func TestDeclarationKeepsNextLine(t *testing.T) {
	for _, suffix := range []string{"", "  ", "\n"} {
		var got = compiledActions(t, `action 'gettext' echoProbe(text a: 'WFTextActionText'): text`+suffix+`
echoProbe("ok")
output("second")
`)
		if len(got) != 2 || !strings.Contains(fmt.Sprint(got[0]), "ok") || !strings.Contains(fmt.Sprint(got[1]), "second") {
			t.Error(got)
		}
	}
	for _, src := range []string{
		`app Demo 'org.example.demo' {
'OpenIntent'
}
action #Demo.OpenIntent openDemo()
openDemo()`,
		`enum ProbeUnit { 'min', 'sec' }
action 'timer.start' unitProbe(#ProbeUnit duration: 'WFDuration')
unitProbe(qty(5, "min"))`,
		`// Declaration
action default 'gettext' echoProbe(text a: 'WFTextActionText')
output("kept")`,
	} {
		if got := compiledActions(t, src+"\n"); len(got) != 1 {
			t.Error(src, got)
		}
	}
}

func TestLoopGlobalDepth(t *testing.T) {
	var nested = compiledActions(t, "repeat i for 1 {\nrepeat j for 1 {\nshow(\"{i}-{j}\")\n}\n}\n")
	for i := 1; i < len(nested); i++ {
		if nested[i]["WFWorkflowActionIdentifier"] == "is.workflow.actions.nothing" && nested[i-1]["WFWorkflowActionIdentifier"] == "is.workflow.actions.nothing" {
			t.Fatal("duplicate Nothing between nested loops")
		}
	}
	for _, s := range []string{`show("{RepeatIndex}")`, `show(RepeatItem)`, "repeat i for 2 {\nshow(RepeatItem)\n}", "repeat i for 2 {\nshow(\"{RepeatIndex2}\")\n}", "for x in list(\"x\") {\nshow(x)\n}\nshow(RepeatItem)"} {
		rejectSource(t, s, "Repeat")
	}
	var a = compiledActions(t, `for name in list("a","b") {
 repeat name for 2 {
 show("{RepeatIndex}-{name}-{RepeatItem}")
 }
 show(name)
}
`)
	if !strings.Contains(fmt.Sprint(a), "Repeat Index 2") || !strings.Contains(fmt.Sprint(a[len(a)-4]), "Repeat Item") {
		t.Error(a)
	}
}

func TestColorArity(t *testing.T) {
	rejectSource(t, "startTimer(qty())", "qty(")
	compiledActions(t, "startTimer(qty(5, \"min\"))\n")
	var prefix = "makeQRCode(\"x\", \"High\", "
	for _, s := range []string{"color()", "color(0.5)", "color(0.5,0.0,0.0,1.0)"} {
		var got = compiledActions(t, prefix+s+", color())\n")
		if len(got) != 1 || strings.Count(fmt.Sprint(got), "alphaComponent:1") != 2 {
			t.Error(got)
		}
	}
	rejectSource(t, prefix+"color(nil), color())", "color(")
}

func TestMalformedRangeDiagnostic(t *testing.T) {
	rejectSource(t, "for i in 1...3 {\nshow(\"Tick\")\n}", "(1:11)")
	compiledActions(t, "const x = 1.5 + 2.5\noutput(\"{x}\")\n")
}

func TestFunctionLoopArgument(t *testing.T) {
	for _, arg := range []string{"name", "person", `"{name}"`, `"{person}"`} {
		var name = "name"
		if strings.Contains(arg, "person") {
			name = "person"
		}
		var a = compiledActions(t, fmt.Sprintf(`function shout(text name): text {
 const upper = uppercase(@name)
 output("{upper}")
}
const names = splitText("Ada,Bo,Cy", ",")
for %s in names {
 const result = shout(%s)
 show("{result}")
}
`, name, arg))
		if !strings.Contains(fmt.Sprint(a), "VariableName:Repeat Item") || !strings.Contains(fmt.Sprint(a), "WFVariableName:name") {
			t.Error(a)
		}
	}
}

func TestNumericLoopAccumulator(t *testing.T) {
	for _, pair := range [][4]string{
		{"0", "math", "[2,3,5]", "n"},
		{"0", "math", "[2,3,5]", "RepeatItem"},
		{"\"\"", "gettext", "[2,3,5]", "n"},
		{"0", "gettext", "[\"a\",\"b\"]", "n"},
		{"0", "gettext", "[2,3,5]", "n.text"},
	} {
		var a = compiledActions(t, "@numbers = "+pair[2]+"\n@total = "+pair[0]+"\nfor n in @numbers {\n@total += "+pair[3]+"\n}\nshow(\"{@total}\")\n")
		var inside bool
		var found bool
		for _, x := range a {
			var id = fmt.Sprint(x["WFWorkflowActionIdentifier"])
			if strings.HasSuffix(id, ".repeat.each") {
				inside = !inside
			}
			if inside && strings.HasSuffix(id, "."+pair[1]) {
				found = true
			}
		}
		if !found {
			t.Error(pair, a)
		}
	}
	compiledActions(t, "@x = 8\n@x += 2\noutput(\"{@x}\")\n")
}

func TestComputedMapNumber(t *testing.T) {
	var a = compiledActions(t, `const n = 2 + 3
@d = {"a": 2 + 3,"b": 5,"c": 2 - 2,"d": n,"e": "{n}"}
output("{@d['a']}")
`)
	var s = fmt.Sprint(a)
	if strings.Count(s, "WFItemType:3") != 4 || strings.Count(s, "WFItemType:0") != 1 {
		t.Error(s)
	}
}

func TestUnterminatedText(t *testing.T) {
	var dir = t.TempDir()
	var main = filepath.Join(dir, "main.cherri")
	var helper = filepath.Join(dir, "helper.cherri")
	if err := os.WriteFile(main, []byte("#include 'helper.cherri'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helper, []byte("show(\"oops)\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if msg := compileInSubprocess(t, main); !strings.Contains(msg, "(1:6)\nFile: "+filepath.ToSlash(helper)+"\n") {
		t.Errorf("missing included opening quote: %s", msg)
	}

	rejectSource(t, `show("Ready)`, "(1:6)")
	rejectSource(t, `show("x={Clipboard")`, "(1:9)")
	rejectSource(t, `show('Ready)`, "(1:6)")
	compiledActions(t, `show("say \"{Clipboard}\"")
show('literal {')
show(text("ok"))
`)
}

func TestRequiredReturnAllPaths(t *testing.T) {
	var head = "function greet(text a = \"guest\"): text {\n"
	var tail = "\n}\nconst x = greet()\noutput(\"{x}\")\n"
	for _, body := range []string{`text("ignored")`, "if @a {\noutput(@a)\n}", `output(nil)`, `text("output(fake)")`, "repeat i for 0 {\noutput(@a)\n}"} {
		rejectSource(t, head+body+tail, "output(value)")
	}
	for _, body := range []string{`output(@a)`, "if @a {\noutput(@a)\n}\noutput(\"no\")", "if @a {\noutput(@a)\n} else {\noutput(\"no\")\n}"} {
		compiledActions(t, head+body+tail)
	}
	compiledActions(t, "function logIt() {\nshow(\"ok\")\n}\nlogIt()\n")
}

func TestProvablyInvalidOperands(t *testing.T) {
	// Keep the entire upstream nil fixture as a negative case with standard
	// actions loaded, alongside the executable zero-count variant.
	var fixture, err = os.ReadFile("tests/nil.cherri")
	if err != nil {
		t.Fatal(err)
	}
	rejectSource(t, strings.Replace(string(fixture), "repeat n for 0", "repeat n for nil", 1), "A repeat count cannot be nil")
	for _, s := range []string{"const x = 1 / 0", "const x = 2 / 0.0", "@x = 2\n@x /= 0", "const x = 2 / (0)"} {
		rejectSource(t, s, "zero")
	}
	rejectSource(t, "repeat _ for nil {\noutput(\"ok\")\n}", "count")
	compiledActions(t, "const denominator = 0\nif denominator == 0 {\nshow(\"Cannot divide\")\n} else {\nconst x = 24 / denominator\noutput(\"{x}\")\n}\n")
}

func TestNativeIndexRange(t *testing.T) {
	rejectSource(t, "const pos = 0\nconst x = getListItem(list(\"a\"), pos)", "index")
	rejectSource(t, "const x = getListItem(list(\"a\"), 2)", "index")
	compiledActions(t, "const x = getListItem(list(\"a\"), 1)\n")
	var source = "@a = [\"a\",\"b\"]\n"
	for _, n := range []string{"0", "3", "-1"} {
		rejectSource(t, source+"const x = getListItem(@a, "+n+")", "index")
	}
	compiledActions(t, source+"const a2 = getListItem(@a, 2)\n@a += \"c\"\nconst a3 = getListItem(@a, 3)\n")
}

func TestConstructorWordBoundary(t *testing.T) {
	for _, name := range []string{"colors", "qtyTotal", "color"} {
		compiledActions(t, fmt.Sprintf("const %s = list(\"red\",\"green\",\"blue\")\nconst total = count(%s)\nshow(\"{total}\")\n", name, name))
	}
}

func TestDuplicateLiteralKeys(t *testing.T) {
	for _, s := range []string{`@x = {"k":1,"k":2}`, `@x = {"k":1,"\k":2}`, `@x = {"d":{"k":"a","k":"b"}}`} {
		rejectSource(t, s, "Duplicate")
	}
	compiledActions(t, `@x = {"k":1,"d":{"k":2},"K":3}
`)
}
