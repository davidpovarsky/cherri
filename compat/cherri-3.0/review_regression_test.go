package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"howett.net/plist"
)

type plistMap = map[string]any

func paramsOf(a plistMap) plistMap {
	var p, _ = a["WFWorkflowActionParameters"].(plistMap)
	return p
}

func requireAction(t *testing.T, a plistMap, id string) plistMap {
	t.Helper()
	if a["WFWorkflowActionIdentifier"] != "is.workflow.actions."+id {
		t.Fatalf("expected %s, got %v", id, a)
	}
	return paramsOf(a)
}

func textRef(text any, offset int) plistMap {
	return text.(plistMap)["Value"].(plistMap)["attachmentsByRange"].(plistMap)[fmt.Sprintf("{%d, 1}", offset)].(plistMap)
}

func requireLink(t *testing.T, producer, ref plistMap) {
	t.Helper()
	var uuid, _ = producer["UUID"].(string)
	if uuid == "" || ref["Type"] != "ActionOutput" || ref["OutputUUID"] != uuid {
		t.Fatalf("broken link %v -> %v", producer, ref)
	}
}

func requireVariable(t *testing.T, ref plistMap, name string) {
	t.Helper()
	if ref["Type"] != "Variable" || ref["VariableName"] != name {
		t.Fatalf("expected variable %s, got %v", name, ref)
	}
}

func fieldsOf(t *testing.T, dict plistMap) map[string]plistMap {
	t.Helper()
	var result = map[string]plistMap{}
	for _, raw := range dict["WFItems"].(plistMap)["Value"].(plistMap)["WFDictionaryFieldValueItems"].([]any) {
		var item = raw.(plistMap)
		var key = item["WFKey"].(plistMap)["Value"].(plistMap)["string"].(string)
		if result[key] != nil {
			t.Fatal("duplicate field", key)
		}
		result[key] = item
	}
	return result
}

func requireAccumulator(t *testing.T, actions []plistMap, op, item string) {
	t.Helper()
	for i, a := range actions {
		if a["WFWorkflowActionIdentifier"] != "is.workflow.actions.repeat.each" || paramsOf(a)["WFControlFlowMode"] != uint64(0) {
			continue
		}
		var p = requireAction(t, actions[i+1], op)
		if op == "math" {
			if p["WFMathOperation"] != "+" {
				t.Fatal(p)
			}
			requireVariable(t, p["WFInput"].(plistMap)["Value"].(plistMap), "total")
			requireVariable(t, p["WFMathOperand"].(plistMap)["Value"].(plistMap), item)
		} else {
			requireVariable(t, textRef(p["WFTextActionText"], 0), "total")
			requireVariable(t, textRef(p["WFTextActionText"], 1), item)
		}
		var set = requireAction(t, actions[i+2], "setvariable")
		if set["WFVariableName"] != "total" {
			t.Fatal(set)
		}
		requireLink(t, p, set["WFInput"].(plistMap)["Value"].(plistMap))
		return
	}
	t.Fatal("missing loop", actions)
}

func TestReachingAccumulatorTypes(t *testing.T) {
	for _, test := range []struct{ name, setup, operand, op, tail string }{
		{"text", "@total = 0\n@total = \"1\"", "n", "gettext", ""},
		{"global", "@total = 0\n@total = \"x\"", "RepeatItem", "gettext", ""},
		{"number", "@total = \"1\"\n@total = 0", "n", "math", ""},
		{"branch", "@total = 0\nif ShortcutInput {\n@total = \"1\"\n}", "n", "gettext", ""},
		{"both", "@total = \"1\"\nif ShortcutInput {\n@total = 1\n} else {\n@total = 2\n}", "n", "math", ""},
		{"later trip", "@total = 0", "n", "gettext", "@total = \"1\"\n"},
		{"append", "@total = 0\n@numbers += 5", "n", "math", ""},
		{"mixed", "@total = 0\n@numbers += \"5\"", "n", "gettext", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			var source = "@numbers = [2,3]\n" + test.setup + "\nfor n in @numbers {\n@total += " + test.operand + "\n" + test.tail + "}\nshow(\"{@total}\")\n"
			requireAccumulator(t, compiledActions(t, source), test.op, "Repeat Item")
		})
	}
	for _, setup := range []string{"@numbers = [2,3]\nrepeat _ for 1 {", "repeat _ for 1 {\n@numbers = [2,3]"} {
		requireAccumulator(t, compiledActions(t, "@total = 0\n"+setup+"\nfor n in @numbers {\n@total += n\n}\n}\n"), "math", "Repeat Item 2")
	}
}

func TestLoopResultBinding(t *testing.T) {
	for _, loop := range []string{"repeat i for 2", "for i in @a"} {
		for _, target := range []string{"const i", "@i"} {
			var ref = strings.TrimPrefix(target, "const ")
			var a = compiledActions(t, "@a = [2,3]\n"+target+" = "+loop+" {\ntext(\"{i}\")\n}\nshow(\"{"+ref+"}\")\n")
			var last = len(a) - 1
			var show = textRef(requireAction(t, a[last], "showresult")["Text"], 0)
			var end = last - 2
			if ref == "@i" {
				requireVariable(t, show, "i")
				var set = requireAction(t, a[end], "setvariable")
				if set["WFVariableName"] != "i" {
					t.Fatal(set)
				}
				show = set["WFInput"].(plistMap)["Value"].(plistMap)
				end--
			}
			var p = paramsOf(a[end])
			if p["WFControlFlowMode"] != uint64(2) || p["GroupingIdentifier"] != paramsOf(a[end-2])["GroupingIdentifier"] {
				t.Fatal(p)
			}
			requireLink(t, p, show)
		}
	}
	var a = compiledActions(t, "repeat i for 1 {\nshow(\"{i}\")\n}\n@i = \"fresh\"\nshow(\"{@i}\")\n")
	requireVariable(t, textRef(paramsOf(a[len(a)-1])["Text"], 0), "i")
	a = compiledActions(t, "const i = \"before\"\nrepeat i for 1 {\nshow(\"{i}\")\n}\nshow(\"{i}\")\n")
	requireLink(t, paramsOf(a[0]), textRef(paramsOf(a[len(a)-1])["Text"], 0))
}

func TestFunctionExits(t *testing.T) {
	var dispatch = requireDispatch(t, compiledActions(t, `function f(): text {
output("expected")
}
const r = f()
show("{r}")
`), "f")
	if requireAction(t, dispatch[0], "output")["WFOutput"] != "expected" {
		t.Fatal(dispatch)
	}
	const alias = "action 'output' finish(text x: 'WFOutput')\naction 'exit' halt()\n"
	const head = "function f(text arg): text {\n"
	const tail = "\n}\nconst r = f(\"hello\")\nshow(\"{r}\")\n"
	for name, body := range map[string]string{
		"dead stop": "const zero = 0\nif zero != 0 {\nstop()\n}\noutput(\"yes\")",
		"braces":    "// } output(nil)\ncomment('}')\noutput(\"yes\")",
		"constant":  "const trips = 1\nrepeat i for trips {\noutput(\"yes\")\n}",
		"grouped":   "repeat i for (1) {\noutput(\"yes\")\n}",
		"raw":       `rawAction("is.workflow.actions.output", {"WFOutput":"yes"})`,
		"multiline": "output(\n \"yes\"\n)", "comment": "comment('x')\noutput(\"yes\")",
		"repeat": "repeat i for 1 {\noutput(\"yes\")\n}", "alias": "finish(\"yes\")",
		"unreachable": "output(\"yes\")\nstop()\noutput(nil)",
		"zero":        "repeat i for 0 {\nstop()\n}\noutput(\"yes\")",
		"menu":        "menu \"pick\" {\nitem \"a\":\nfinish(\"yes\")\nitem \"b\":\noutput(\"yes\")\n}",
	} {
		t.Run(name, func(t *testing.T) {
			var a = requireDispatch(t, compiledActions(t, alias+head+body+tail), "f")
			for _, x := range a {
				if x["WFWorkflowActionIdentifier"] == "is.workflow.actions.output" && paramsOf(x)["WFOutput"] == "yes" {
					return
				}
			}
			t.Fatal("missing affirmative output")
		})
	}
	compiledActions(t, "function unused(): text {\ntext(\"hey\")\n}\nshow(\"unused()\")\n")
	for _, bad := range []string{"if @arg {\nstop()\n}\noutput(\"yes\")", "halt()\noutput(\"yes\")", "repeat i for ShortcutInput {\nfinish(\"yes\")\n}", "// output(fake)\ntext(\"hi\")", "comment('x')\nif @arg {\noutput(@arg)\n}"} {
		warnAt(t, alias+head+bad+tail, "output(value)", "3:1")
	}
}

func rejectAt(t *testing.T, source, message, position string) {
	t.Helper()
	var msg = rejectSource(t, source, message)
	if !strings.Contains(msg, " ("+position+")\n") {
		t.Fatalf("expected %s, got %s", position, msg)
	}
}

func TestOperandLocations(t *testing.T) {
	for name, test := range map[string][3]string{
		"divide":    {"@a = 5\n@a /= (0)", "Division by zero", "2:7"},
		"nested":    {"@a = 5\n@a /= ((0.0))", "Division by zero", "2:7"},
		"index":     {"@a = [\"a\"]\nconst z = getListItem(@a,\n 0\n)", "List index", "3:2"},
		"grouped":   {`const val = getListItem(list("a"), (0))`, "List index", "1:36"},
		"reachable": {"const idx = 0\nif idx != 0 {\nshow(\"cancel\")\n} else {\nconst v = getListItem(list(\"a\"),idx)\n}", "List index", "5:33"},
		"reversed":  {"const xs = list(\"a\",\"b\")\nconst vs = getListItems(xs, 2, 1)", "range ends", "2:32"},
		"range":     {"const xs = list(\"a\",\"b\")\nconst vs = getListItems(xs, 0, 1)", "List index", "2:29"},
		"end":       {"const xs = list(\"a\",\"b\")\nconst vs = getListItems(xs, 1, 3)", "List index", "2:32"},
		"alias": {`action 'getitemfromlist' readItem(variable list: 'WFInput', number index: 'WFItemIndex'): variable {
"WFItemSpecifier": "Item At Index"
}

const r = readItem(list("x"), 0)`, "List index", "5:31"},
		"overflow":    {"const x = 9223372036854775808", "Integer out of range", "1:11"},
		"body":        {"function g(): text {\nconst x = 3 / 0\noutput(\"{x}\")\n}\nconst v = g()", "Division by zero", "2:15"},
		"nested hole": {"show(\"a {\n{Clipboard}\")", "Unclosed interpolation", "1:9"},
	} {
		t.Run(name, func(t *testing.T) {
			if name == "body" || name == "reachable" || name == "end" {
				warnAt(t, test[0], test[1], test[2])
			} else {
				rejectAt(t, test[0], test[1], test[2])
			}
		})
	}
	compiledActions(t, "@a = 5\n@a /= (0 + 2)\nconst b = 1 / (0 + 2)\n")
	compiledActions(t, "const idx = 0\nif idx == 0 {\nshow(\"cancel\")\n} else {\nconst v = getListItem(list(\"a\"),idx)\nshow(\"{v}\")\n}\n")
}

func TestTargetPrecision(t *testing.T) {
	const decl = "action v27.2< 'gettext' echoProbe(text a: 'WFTextActionText'): text\nechoProbe(\"ok\")\n"
	compiledActions(t, "#define version 27.2\n"+decl)
	compiledActions(t, decl)
	rejectAt(t, strings.Replace(decl, "27.2", "27", 1), "minimum version '27.2'", "2:15")
}

func TestEscapedInterpolation(t *testing.T) {
	var a = compiledActions(t, `@s = "a"
@s += "RepeatItem"
show("a \{Clipboard")
show("🍒\{x\}{@s}")
show('raw {Clipboard}')
`)
	var p = paramsOf(a[2])["WFTextActionText"].(plistMap)["Value"].(plistMap)
	if p["string"] != "\ufffcRepeatItem" || len(p["attachmentsByRange"].(plistMap)) != 1 {
		t.Fatal(p)
	}
	var text = paramsOf(a[4])["Text"].(plistMap)["Value"].(plistMap)
	if text["string"] != "a {Clipboard" {
		t.Fatal(text)
	}
	requireVariable(t, textRef(paramsOf(a[5])["Text"], 5), "s")
	if paramsOf(a[6])["Text"] != "raw {Clipboard}" {
		t.Fatal(a[6])
	}
}

func recompiledActions(t *testing.T, src string) []plistMap {
	t.Helper()
	var dir = t.TempDir()
	var bin = filepath.Join(dir, "cherri")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	var file = filepath.Join(dir, "source.cherri")
	if err := os.WriteFile(file, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	var msg = compileInSubprocess(t, file)
	if err := os.Mkdir(filepath.Join(dir, "imported"), 0700); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(bin, "--import="+filepath.Join(dir, "source"+unsignedEnd), "--output="+dir+"/imported/", "--no-ansi").CombinedOutput(); err != nil {
		t.Fatal(msg, err, string(out))
	}
	var names, _ = filepath.Glob(filepath.Join(dir, "imported", "*.cherri"))
	if len(names) != 1 {
		t.Fatal(names)
	}
	var dest = filepath.Join(dir, "round.shortcut")
	if out, err := exec.Command(bin, names[0], "--no-ansi", "--skip-sign", "--unsigned-output="+dest).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	var data, err = os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct{ WFWorkflowActions []plistMap }
	if _, err = plist.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	return workflow.WFWorkflowActions
}

func TestPDFModeRoundTrip(t *testing.T) {
	const src = `@pdf = "pdf"
getPDFText(@pdf, nil, false)
getPDFText(@pdf, true, false)
`
	for _, a := range [][]plistMap{compiledActions(t, src), recompiledActions(t, src)} {
		for i, mode := range []string{"Text", "Rich Text"} {
			var p = requireAction(t, a[i+2], "gettextfrompdf")
			if p["WFGetTextFromPDFTextType"] != mode || p["WFCombinePages"] != false {
				t.Fatal(src, p)
			}
			requireVariable(t, p["WFInput"].(plistMap)["Value"].(plistMap), "pdf")
		}
	}
}

func TestNumericFieldRoundTrip(t *testing.T) {
	const src = `const n = 2 + 3
@a = "5"
@d = {"k":n, "s":"{n}", "x":2 - 2, "m":@a.number}
show("{@d}")
`
	for _, a := range [][]plistMap{compiledActions(t, src), recompiledActions(t, src)} {
		var fields = fieldsOf(t, requireAction(t, a[4], "dictionary"))
		for key, idx := range map[string]int{"k": 0, "s": 0, "x": 3, "m": -1} {
			var f = fields[key]
			var typ = uint64(3)
			if key == "s" {
				typ = 0
			}
			if f["WFItemType"] != typ {
				t.Fatalf("%s: %v", src, f)
			}
			var ref = textRef(f["WFValue"], 0)
			if idx >= 0 {
				requireLink(t, paramsOf(a[idx]), ref)
			} else {
				requireVariable(t, ref, "a")
				if !reflect.DeepEqual(ref["Aggrandizements"], []any{plistMap{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFNumberContentItem"}}) {
					t.Fatal(ref)
				}
			}
		}
		requireLink(t, paramsOf(a[4]), paramsOf(a[5])["WFInput"].(plistMap)["Value"].(plistMap))
		requireVariable(t, textRef(paramsOf(a[6])["Text"], 0), "d")
	}
}

func TestIncludedFunctionLocation(t *testing.T) {
	var dir = t.TempDir()
	var main, helper = filepath.Join(dir, "main.cherri"), filepath.Join(dir, "helper.cherri")
	if err := os.WriteFile(main, []byte("#include 'helper.cherri'\nconst x = f()\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range [][2]string{{"show(\"missing\")", "2:1"}, {"    const x = 3 / 0", "3:19"}} {
		if err := os.WriteFile(helper, []byte("// start\nfunction f(): text {\n"+tc[0]+"\n}\n"), 0600); err != nil {
			t.Fatal(err)
		}
		// Continuing beyond the warning also exposes the existing duplicate
		// constant in the second input. That independent error must remain.
		if msg := compileInSubprocess(t, main); strings.Contains(msg, "Cannot redefine constant 'x'") != (tc[1] == "3:19") || !strings.Contains(msg, "Warning:") || !strings.Contains(msg, " ("+tc[1]+")\nFile: "+filepath.ToSlash(helper)+"\n") {
			t.Fatal(msg)
		}
	}
}
