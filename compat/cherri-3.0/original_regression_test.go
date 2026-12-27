package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func rejectSource(t *testing.T, source, want string) string {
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
	return msg
}

func TestDeclarationKeepsNextLine(t *testing.T) {
	for _, suffix := range []string{"", "  ", "\n"} {
		var got = compiledActions(t, `action 'gettext' echoProbe(text a: 'WFTextActionText'): text`+suffix+`
echoProbe("ok")
output("second")
`)
		if len(got) != 2 || requireAction(t, got[0], "gettext")["WFTextActionText"] != "ok" || requireAction(t, got[1], "output")["WFOutput"] != "second" {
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
	var inner = requireAction(t, a[3], "showresult")["Text"]
	requireVariable(t, textRef(inner, 0), "Repeat Index")
	requireVariable(t, textRef(inner, 2), "Repeat Index 2")
	requireVariable(t, textRef(inner, 4), "Repeat Item")
	requireVariable(t, textRef(requireAction(t, a[len(a)-4], "showresult")["Text"], 0), "Repeat Item")
}

func TestColorArity(t *testing.T) {
	rejectSource(t, "startTimer(qty())", "qty(")
	compiledActions(t, "startTimer(qty(5, \"min\"))\n")
	var prefix = "makeQRCode(\"x\", \"High\", "
	for _, s := range []string{"color()", "color(0.5)", "color(0.5,0.0,0.0,1.0)", "color(0.5,0.25,0.75,1.0)"} {
		var got = compiledActions(t, prefix+s+", color())\n")
		if len(got) != 1 {
			t.Fatal(got)
		}
		var p = requireAction(t, got[0], "generatebarcode")
		var background = plistMap{"alphaComponent": 1.0, "WFColorRepresentationType": "WFColorRepresentationTypeCGColor"}
		var foreground = plistMap{"alphaComponent": 1.0, "WFColorRepresentationType": "WFColorRepresentationTypeCGColor"}
		if s != "color()" {
			foreground["redComponent"] = 0.5
		}
		if strings.Contains(s, "0.25") {
			foreground["greenComponent"] = 0.25
			foreground["blueComponent"] = 0.75
		}
		if !reflect.DeepEqual(p["WFQRBackgroundColor"], background) || !reflect.DeepEqual(p["WFQRForegroundColor"], foreground) {
			t.Errorf("%s: %#v", s, p)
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
		var found bool
		for i, x := range a {
			var p = paramsOf(x)
			switch p["CustomOutputName"] {
			case "upper":
				if paramsOf(a[i-1])["WFVariableName"] != "name" {
					t.Fatal(a[i-1])
				}
				requireVariable(t, textRef(p["text"], 0), "name")
				requireLink(t, p, textRef(paramsOf(a[i+1])["WFOutput"], 0))
			case "_shout_cherri_call_1":
				var args = fieldsOf(t, p)["arguments"]["WFValue"].(plistMap)["Value"].([]any)
				if len(args) != 1 {
					t.Fatal(args)
				}
				requireVariable(t, textRef(args[0].(plistMap)["WFValue"], 0), "Repeat Item")
				var run = requireAction(t, a[i+1], "runworkflow")
				requireLink(t, p, run["WFInput"].(plistMap)["Value"].(plistMap))
				var result = requireAction(t, a[i+2], "gettext")
				requireLink(t, run, textRef(result["WFTextActionText"], 0))
				requireLink(t, result, textRef(requireAction(t, a[i+3], "showresult")["Text"], 0))
				found = true
			}
		}
		if !found {
			t.Fatal("missing function call")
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
		requireAccumulator(t, a, pair[1], "Repeat Item")
	}
	compiledActions(t, "@x = 8\n@x += 2\noutput(\"{@x}\")\n")
}

func TestComputedMapNumber(t *testing.T) {
	var a = compiledActions(t, `const n = 2 + 3
@d = {"a": 2 + 3,"b": 5,"c": 2 - 2,"d": n,"e": "{n}"}
output("{@d['a']}")
`)
	var fields = fieldsOf(t, requireAction(t, a[3], "dictionary"))
	if len(fields) != 5 {
		t.Fatal(fields)
	}
	for key, idx := range map[string]int{"a": 1, "b": -1, "c": 2, "d": 0, "e": 0} {
		var f = fields[key]
		var typ = uint64(3)
		if key == "e" {
			typ = 0
		}
		if f["WFItemType"] != typ {
			t.Fatal(key, f)
		}
		if idx < 0 {
			if f["WFValue"].(plistMap)["Value"].(plistMap)["string"] != "5" {
				t.Fatal(f)
			}
			continue
		}
		var p = requireAction(t, a[idx], "math")
		var op, rhs = "+", "3"
		if key == "c" {
			op, rhs = "-", "2"
		}
		if p["WFInput"] != "2" || p["WFMathOperation"] != op || p["WFMathOperand"] != rhs {
			t.Fatal(key, p)
		}
		requireLink(t, p, textRef(f["WFValue"], 0))
	}
	var consumer = textRef(requireAction(t, a[5], "output")["WFOutput"], 0)
	requireVariable(t, consumer, "d")
	if consumer["Aggrandizements"].([]any)[0].(plistMap)["DictionaryKey"] != "a" {
		t.Fatal(consumer)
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
		warnAt(t, head+body+tail, "output(value)", "1:1")
	}
	for _, body := range []string{`output(@a)`, "if @a {\noutput(@a)\n}\noutput(\"no\")", "if @a {\noutput(@a)\n} else {\noutput(\"no\")\n}"} {
		compiledActions(t, head+body+tail)
	}
	compiledActions(t, "function logIt() {\nshow(\"ok\")\n}\nlogIt()\n")
}

func TestProvablyInvalidOperands(t *testing.T) {
	checkNilFixture(t)
	for _, s := range []string{"const x = 1 / 0", "const x = 2 / 0.0", "@x = 2\n@x /= 0", "const x = 2 / (0)"} {
		rejectSource(t, s, "zero")
	}
	warnAt(t, "repeat _ for nil {\noutput(\"ok\")\n}", "nil repeat count", "1:18")
	compiledActions(t, "const denominator = 0\nif denominator == 0 {\nshow(\"Cannot divide\")\n} else {\nconst x = 24 / denominator\noutput(\"{x}\")\n}\n")
}

func TestNativeIndexRange(t *testing.T) {
	warnAt(t, "const pos = 0\nconst x = getListItem(list(\"a\"), pos)", "index", "2:34")
	rejectSource(t, "const x = getListItem(list(\"a\"), 2)", "index")
	compiledActions(t, "const x = getListItem(list(\"a\"), 1)\n")
	var source = "@a = [\"a\",\"b\"]\n"
	for _, n := range []string{"0", "3", "-1"} {
		src := source + "const x = getListItem(@a, " + n + ")"
		if n == "3" {
			warnAt(t, src, "index", "2:27")
		} else {
			rejectSource(t, src, "index")
		}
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

// Check both warnings at their original positions and retain the zero-trip control.
func checkNilFixture(t *testing.T) {
	t.Helper()
	var fixture, err = os.ReadFile("tests/nil.cherri")
	if err != nil {
		t.Fatal(err)
	}
	warnAt(t, string(fixture), "Missing required 1st argument 'path'", "3:21")
	var source = strings.Replace(string(fixture), "getFile(nil)", `getFile("example")`, 1)
	warnAt(t, source, "nil repeat count", "7:18")
	compiledActions(t, strings.Replace(source, "repeat n for nil", "repeat n for 0", 1))
}

func warnAt(t *testing.T, src, message, location string) {
	t.Helper()
	var file = filepath.Join(t.TempDir(), "warning.cherri")
	if err := os.WriteFile(file, []byte(src+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var text = compileInSubprocess(t, file)
	if !regexp.MustCompile("Warning: [^\n]*"+regexp.QuoteMeta(message)+"[^\n]*"+regexp.QuoteMeta(" ("+location+")")).MatchString(text) || strings.Contains(text, "Error: ") || strings.Contains(text, "panic:") {
		t.Fatalf("expected warning %q at %s, got %s", message, location, text)
	}
	if info, err := os.Stat(strings.TrimSuffix(file, ".cherri") + unsignedEnd); err != nil || info.Size() == 0 {
		t.Fatalf("no workflow: %v", err)
	}
}

func TestNilCompatibilityCompileTimeInputs(t *testing.T) {
	for _, name := range []string{"emailAddress", "phoneNumber"} {
		rejectSource(t, name+"()", "requires at least one value")
		compiledActions(t, name+"(Ask)\n")
	}
	for _, name := range []string{"hideApp", "hideAllApps", "killApp", "killAllApps", "quitApp", "quitAllApps"} {
		rejectSource(t, name+"(nil)", "app identifier")
		compiledActions(t, name+"(Ask)\n")
	}
}

func TestNilCompatibilityContactDetail(t *testing.T) {
	// Parser bookkeeping must not appear in the original unresolved detail.
	arg := actionArgument{valueType: Variable, value: varValue{variableType: "Variable", valueType: Variable, value: Ask}}
	want := "{VariablevariableAskfalsefalsefalse<nil><nil>}"
	if got := strings.ReplaceAll(contactDetailText(arg), " ", ""); got != want {
		t.Fatalf("contact detail %q, want %q", got, want)
	}
}
