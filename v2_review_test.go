package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/shortcutdebug"
)

func reviewValue(t *testing.T, src, want, kind string) {
	t.Helper()
	report := debugV2Source(t, src+"\n", BuildProfileDebug)
	run := report.Runs[0]
	if !run.OK || run.Output != want || run.OutputType != kind {
		t.Fatalf("got %q (%s), want %q (%s), findings %v", run.Output, run.OutputType, want, kind, report.Findings)
	}
}

func reviewError(t *testing.T, src, code, fragment string) {
	t.Helper()
	data, err := CompileSourceToPlist("review.cherri", src+"\n")
	if len(data) != 0 || err == nil || !strings.Contains(err.Error(), "["+code+"]") || !strings.Contains(err.Error(), fragment) {
		t.Fatalf("expected %s at %s, got %d bytes and %v", code, fragment, len(data), err)
	}
}

func TestV2ReviewFunctionExit(t *testing.T) {
	t.Run("shadowedOutput", func(t *testing.T) {
		reviewWarning(t, `function output(x: Text)->Text {return x}
function f()->Text {output("no")}
return f()`, "E_RETURN_TYPE", "finish without a value")
	})

	for _, test := range []struct{ body, want string }{
		{`repeat 1 { return "ok" }`, "ok"},
		{`for x in ["ok"] { return x }`, "ok"},
		{`if true { return "ok" }`, "ok"},
		{`if false { text("unused") } else { return "ok" }`, "ok"},
		{`let countValue=2-1; repeat countValue { return "ok" }`, "ok"},
		{`repeat 0 { return "bad" }`, ""},
		{`for x in [] { return "bad" }`, ""},
		{`if false { return "bad" }`, ""},
		{`repeat n { return "bad" }`, ""},
	} {
		t.Run(test.body, func(t *testing.T) {
			src := "function f(n: Number) -> Text { " + test.body + " }\nreturn f(1)"
			if test.want == "" {
				reviewWarning(t, src, "E_RETURN_TYPE", "finish without a value")
			} else {
				reviewValue(t, src, test.want, "text")
			}
		})
	}
	for _, b := range []bool{false, true} {
		t.Run(fmt.Sprint(b), func(t *testing.T) {
			reviewValue(t, fmt.Sprintf(`function f(b: Bool) -> Text { if b { return "ok" }
output("no") }
return f(%t)`, b), map[bool]string{true: "ok", false: "no"}[b], "text")
		})
	}
}

func TestV2ReviewLoopReferences(t *testing.T) {
	t.Run("lexical", func(t *testing.T) {
		reviewValue(t, `let RepeatItem2=2
repeat 1 { for x in ["a"] { return RepeatItem2+1 } }`, "3", "number")
		reviewValue(t, `let RepeatItem2="outside"
repeat 1 { for x in [42] { return RepeatItem2+"" } }`, "outside", "text")
	})
	t.Run("invalid", func(t *testing.T) {
		reviewError(t, `let RepeatItem2="outside"
repeat 1 { for x in [42] { return RepeatItem2+1 } }`, "E_ARGUMENT_TYPE", "got Text")
	})
	t.Run("depth", func(t *testing.T) {
		reviewValue(t, `for x in ["x","outer"] { if RepeatIndex == 2 { for y in ["inner"] { return f"{RepeatIndex}/{RepeatIndex2}/{RepeatItem}/{RepeatItem2}" } } }`, "2/1/outer/inner", "text")
	})
	t.Run("diagnostics", func(t *testing.T) {
		for _, name := range []string{"RepeatItemized", "RepeatItem1", "RepeatIndex02"} {
			reviewError(t, "return "+name, "E_UNKNOWN_NAME", "unknown identifier")
		}
	})
	selector := `let items=paginateSelect("https://example.invalid/items") { item in
 for y in ["inner"] { %s }
 yield "x"
}
return count(items)`
	for _, name := range []string{"RepeatIndex", "RepeatItem"} {
		t.Run(name, func(t *testing.T) {
			acts := compileDebugFixture(t, fmt.Sprintf(selector, "show("+name+"3)"), false)
			for _, a := range acts {
				if strings.HasSuffix(a.WFWorkflowActionIdentifier, ".showresult") {
					b, _ := json.Marshal(a.WFWorkflowActionParameters)
					if !strings.Contains(string(b), `"VariableName":"Repeat `+name[6:]+` 3"`) {
						t.Fatalf("wrong loop %s", b)
					}
					return
				}
			}
			t.Fatal("no Show Result")
		})
		t.Run(name+"Hidden", func(t *testing.T) {
			reviewError(t, fmt.Sprintf(selector, "show("+name+"2)"), "E_UNKNOWN_NAME", "unavailable")
		})
	}
	for _, kw := range []string{"break", "continue"} {
		reviewError(t, fmt.Sprintf(selector, kw), "E_SYNTAX", "unsupported keyword")
		reviewError(t, "repeat 1 { "+kw+" }", "E_SYNTAX", "unsupported keyword")
	}
}

func TestV2ReviewCoalescing(t *testing.T) {
	t.Run("forwardedBool", func(t *testing.T) {
		reviewValue(t, `function f(x: Bool?) -> Bool? { return x }
let y=f(false) ?? none
if y!=none {return y}
return "absent"`, "0", "number")
	})

	for _, container := range []string{"[%s]", `{"key":%s}`} {
		for _, rhs := range []string{"none", "fallback"} {
			t.Run(container+rhs, func(t *testing.T) {
				left := fmt.Sprintf(container, `if true { n += 1; yield n } else { yield 0 }`)
				ty := "List<Number>"
				if container[0] == '{' {
					ty = "Map<Text, Number>"
				}
				reviewValue(t, "var n=0\nlet fallback: "+ty+"? = none\nlet a="+left+" ?? "+rhs+"\nif a != none { return n }\nreturn -1", "1", "number")
			})
		}
	}
	for _, tc := range []struct{ src, want, kind string }{
		{`let a: List<Text> = none ?? [""]
return (a ?? ["bad"])[0]`, "", "text"},
		{`let a=(none ?? [""]) ?? ["bad"]
return a[0]`, "", "text"},
		{`return (none ?? {}) ?? {"ok":1}`, `{"ok":1}`, "dictionary"},
		{`let missing=none
let d=missing ?? {}
return d ?? {"ok":1}`, `{"ok":1}`, "dictionary"},
		{`return (none ?? "") ?? "ok"`, "ok", "text"},
		{`let a=0 ?? none
if a != none { return a }`, "0", "number"},
		{`let a=false ?? none
if a != none { return a }`, "0", "number"},
		{`var n=0
let a="yes" ?? (if true { n+=1; yield "b" } else { yield "c" })
return n`, "0", "number"},
		{`var n=0
let a="" ?? (if true { n+=1; yield "b" } else { yield "c" })
return n`, "1", "number"},
	} {
		t.Run(tc.src, func(t *testing.T) { reviewValue(t, tc.src, tc.want, tc.kind) })
	}
}

func TestV2ReviewVolatileValues(t *testing.T) {
	for _, src := range []string{"return CurrentDate ?? CurrentDate", "let a=if true { yield CurrentDate } else {yield CurrentDate}\nreturn a"} {
		t.Run(src, func(t *testing.T) {
			run := debugV2Source(t, src+"\n", BuildProfileDebug).Runs[0]
			if !run.OK || run.OutputType != "date" || run.Output == "" {
				t.Fatalf("lost date: %+v", run)
			}
		})
	}

	for _, name := range []string{"CurrentDate", "Ask", "ShortcutInput", "Clipboard"} {
		t.Run(name, func(t *testing.T) {
			src := "return " + name + " ?? \"fallback\"\n"
			acts := compileDebugFixture(t, src, false)
			if len(acts) < 4 || !strings.HasSuffix(acts[0].WFWorkflowActionIdentifier, ".getvariable") {
				t.Fatal("input is not captured before the predicate")
			}
			id, _ := acts[0].WFWorkflowActionParameters["UUID"].(string)
			check := func(input any) {
				t.Helper()
				token := input.(map[string]any)["Value"].(map[string]any)
				if id == "" || token["Type"] != "ActionOutput" || token["OutputUUID"] != id {
					t.Fatalf("want captured %s output %s, got %v", name, id, token)
				}
			}
			var inputs []any
			if name == "CurrentDate" {
				inputs = []any{acts[1].WFWorkflowActionParameters}
			} else {
				conditions := acts[1].WFWorkflowActionParameters["WFConditions"].(map[string]any)["Value"].(map[string]any)
				inputs = conditions["WFActionParameterFilterTemplates"].([]any)
				if len(inputs) != 2 {
					t.Fatalf("want presence and text predicates, got %v", inputs)
				}
			}
			for _, clause := range inputs {
				check(clause.(map[string]any)["WFInput"].(map[string]any)["Variable"])
			}
			check(acts[2].WFWorkflowActionParameters["WFVariable"])
			all, _ := json.Marshal(acts)
			typ := name
			if typ == "ShortcutInput" {
				typ = "ExtensionInput"
			}
			if strings.Count(string(all), `"Type":"`+typ+`"`) != 1 {
				t.Fatalf("global read count: %s", all)
			}
			run := debugV2Source(t, src, BuildProfileDebug).Runs[0]
			if run.Output == "" || run.Output == "fallback" || name == "CurrentDate" && run.OutputType != "date" {
				t.Fatalf("%+v", run)
			}
		})
	}
}

func TestV2ReviewBranchResults(t *testing.T) {
	t.Run("menu", func(t *testing.T) {
		reviewValue(t, `let x=menu("a") { case "ok" { text("wrong"); "a"+"b" } }
return x`, "ab", "text")
	})

	for _, tc := range []struct{ expr, want, kind string }{
		{`"right"+"!"`, "right!", "text"}, {"-1", "-1", "number"}, {"!false", "1", "number"}, {`text("ok")`, "ok", "text"},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			reviewValue(t, `let a=if true { text("wrong"); `+tc.expr+` } else { text("other") }
return a`, tc.want, tc.kind)
		})
	}
	for _, src := range []string{`let a=if true {} else { text("other") }`, `let a=if false { text("other") }`, `let a=if true { wait(1) } else { text("other") }`} {
		t.Run(src, func(t *testing.T) { reviewWarning(t, src, "E_YIELD_CONTEXT", "yield") })
	}
}

func TestV2ReviewTextOrder(t *testing.T) {
	for _, stmt := range []string{`return s + `, `return f"{s}" + `, `s += `} {
		t.Run(stmt, func(t *testing.T) {
			reviewValue(t, "var s=\"a\"\n"+stmt+`(if true { s="b"; yield "c" } else { yield "d" })
return s`, "ac", "text")
		})
	}
}

func TestV2ReviewPrecision(t *testing.T) {
	for _, src := range []string{"let n=9007199254740991\nreturn n+2", `let d={"k":9007199254740993}
return d["k"]`} {
		t.Run(src, func(t *testing.T) {
			r := debugV2Source(t, src+"\n", BuildProfileDebug)
			for _, finding := range r.Findings {
				if finding.Code == "W_NUMBER_PRECISION" {
					return
				}
			}
			t.Fatalf("unmarked output %s", r.Runs[0].Output)
		})
	}
}

func TestV2ReviewIndex(t *testing.T) {
	for _, index := range []string{"-i", "-z", "1-1", "i+2", "i/2", "bad"} {
		t.Run(index, func(t *testing.T) {
			prefix := "return getListItem([1,2],index:"
			src := "let i=1\nlet z=0\nlet bad=1-1\n" + prefix + index + ")"
			start := len(prefix) + 1
			reviewWarning(t, src, "E_ARGUMENT_TYPE", fmt.Sprintf(":4:%d-4:%d", start, start+len(index)))
		})
	}
	reviewValue(t, `let i=1
let p=i+1
if true { let i=42; return getListItem([1,2],index:p) }`, "2", "number")
	reviewValue(t, `var i=0
i=1
return getListItem([1],index:i)`, "1", "number")
}

func TestV2ReviewDeclaration(t *testing.T) {
	for _, decl := range []string{
		`action 'gettext' sibling(x: Text: "WrongKey")
action 'gettext' probe(): Text { "WrongKey":"bad" }`,
		`action 'number' probe(): Number { "WFNumberActionNumber":"bad" }`,
		`action 'selectphoto' probe() { "WFSelectMultiplePhotos":"bad" }`,
	} {
		t.Run(decl, func(t *testing.T) { reviewError(t, decl+"\nprobe()", "E_SCHEMA_MISMATCH", "fixed field") })
	}
	t.Run("fixedKeySpan", func(t *testing.T) {
		reviewError(t, `action 'gettext' probe() { "WrongKey":"bad" }`, "E_SCHEMA_MISMATCH", ":1:28-1:38")
	})
	t.Run("typed", func(t *testing.T) {
		reviewError(t, `action 'gettext' probe() { "WFTextActionText":12 }`, "E_SYNTAX", "use a text literal")
	})
	for _, v := range []string{"false", "12"} {
		t.Run(v, func(t *testing.T) {
			reviewError(t, `shortcut "Test" { noInput: `+v+" }", "E_ARGUMENT_TYPE", "text behavior name")
		})
	}
	t.Run("format", func(t *testing.T) {
		src := `action 'gettext' probe(x?: Text): Text { "WFTextActionText":"hi" }
return probe()
`
		format := func(s string) string {
			parser := syntax.NewParser(source.NewFile("probe", "probe", 1, s))
			result := syntax.Format(parser.ParseProgram())
			if len(parser.Errors()) != 0 {
				t.Fatal(parser.Errors())
			}
			return result
		}
		formatted := format(src)
		if format(formatted) != formatted {
			t.Fatal("unstable format")
		}
		plistFor := func(s string) any {
			b, err := CompileSourceToPlistWithOptions("probe.cherri", s, CompileOptions{DeriveUUIDs: true})
			if err != nil {
				t.Fatal(err)
			}
			m, err := decodeShortcutRawMap(b)
			if err != nil {
				t.Fatal(err)
			}
			return m
		}
		if !reflect.DeepEqual(plistFor(src), plistFor(formatted)) {
			t.Fatal("changed plist")
		}
		reviewValue(t, formatted, "hi", "text")
	})
}

func TestV2ReviewDebugReadOrder(t *testing.T) {
	for _, tc := range []struct {
		src   string
		shown []string
	}{
		{"debugShowLogs()\ntext(\"a\")\ndebugLog()\ndebugShowLogs()", []string{"Quick Look: ", "Quick Look: a"}},
		{`if false { text("a"); debugLog() }
debugShowLogs()`, []string{"Quick Look: "}},
		{`repeat 2 { debugShowLogs(); text("a"); debugLog() }`, []string{"Quick Look: ", "Quick Look: a"}},
	} {
		t.Run(tc.src, func(t *testing.T) {
			b, err := CompileSourceToPlist("probe.cherri", tc.src+"\n")
			if err != nil {
				t.Fatal(err)
			}
			report, err := shortcutdebug.Debug(shortcutdebug.Options{Plist: b, Catalog: newDebugCatalog()})
			if err != nil {
				t.Fatal(err)
			}
			if got := report.Runs[0].Shown; !reflect.DeepEqual(got, tc.shown) {
				t.Fatalf("shown %q", got)
			}
			acts := compileDebugFixture(t, tc.src+"\n", false)
			reads, writes := 0, 0
			for _, a := range acts {
				p := a.WFWorkflowActionParameters
				if strings.HasSuffix(a.WFWorkflowActionIdentifier, ".previewdocument") {
					ref := debugParamMap(debugParamMap(p["WFInput"])["Value"])
					if ref["VariableName"] != "__cherri_debug_log" {
						t.Fatalf("lost read %v", p)
					}
					reads++
				}
				if p["WFVariableName"] == "__cherri_debug_log" {
					if !strings.HasSuffix(a.WFWorkflowActionIdentifier, ".appendvariable") {
						t.Fatalf("unexpected reset %v", p)
					}
					writes++
				}
			}
			if reads != strings.Count(tc.src, "debugShowLogs") || writes != 1 {
				t.Fatalf("reads %d writes %d", reads, writes)
			}
		})
	}
}

func TestV2ReviewRequiredNativeExit(t *testing.T) {
	for _, src := range []string{
		`function f()->Number {output("invalid")}
return f()+1`,
		`action 'output' finish()
function f()->Text {finish()}
return f()`,
		`function f()->Text {stop();return "unused"}
return f()`,
		`function f(b: Bool)->Text {if b {stop()} else {return "ok"}}
return f(true)`,
	} {
		t.Run(src, func(t *testing.T) { reviewWarning(t, src, "E_RETURN_TYPE", "requires") })
	}
	reviewValue(t, `function f()->Text {if false {stop()};output("yes")}
return f()`, "yes", "text")
}
func TestV2ReviewReachableResults(t *testing.T) {
	t.Run("directProducer", func(t *testing.T) {
		for _, act := range compileDebugFixture(t, `let x=if true {let item=text("ok")} else {text("other")}
return x
`, false) {
			if strings.HasSuffix(act.WFWorkflowActionIdentifier, ".getvariable") {
				t.Fatal("direct final producer was read again")
			}
		}
	})
	for _, tc := range []struct{ src, want string }{
		{`let x=if true {text("yes")} else {}
return x`, "yes"},
		{`let x=if false {} else {text("yes")}
return x`, "yes"},
		{`let yes=true
let x=if yes {text("ok")}
return x`, "ok"},
		{`function f()->Text {if 1 == 1 {return "T"}}
return f()`, "T"},
		{`function f()->Text {let n=2; if n+1>1 {return "T"}}
return f()`, "T"},
		{`function f()->Text {if !false {return "ok"}}
return f()`, "ok"},
		{`function f()->Text {let off=false;let on = !off;if on {return "ok"}}
return f()`, "ok"},
		{`let x=if true {let item=text("ok")} else {text("other")}
return x`, "ok"},
		{`var n="left"
let x=if true {n="right"} else {text("other")}
return x`, "right"},
	} {
		t.Run(tc.src, func(t *testing.T) { reviewValue(t, tc.src, tc.want, "text") })
	}
	reviewWarning(t, `let x=if false {text("yes")} else {}
return x`, "E_YIELD_CONTEXT", "yield")
	reviewWarning(t, `function f(b: Bool)->Text {if !b {return "ok"}}
return f(true)`, "E_RETURN_TYPE", "finish without a value")
}
func TestV2ReviewComputedLoops(t *testing.T) {
	// Repeat Results preserve the collection even for a single iteration.
	for _, tc := range []struct{ src, want, kind string }{
		{`let z=repeat 1 {text("X");-3}
return z`, "[-3]", "list of 1"},
		{`let z=if true {repeat 1 {text("stale");"A"+"B"}} else {text("x")}
return z`, `["AB"]`, "list of 1"},
		{`let z=for v in [2] {text("X");2+3}
return z`, "[5]", "list of 1"},
	} {
		t.Run(tc.src, func(t *testing.T) { reviewValue(t, tc.src, tc.want, tc.kind) })
	}
}
func TestV2ReviewOptionalPayloads(t *testing.T) {
	reviewValue(t, `let a=[7]
let z=if true {yield a} else {yield none}
if z!=none {return z}`, "[7]", "list of 1")
	for _, tc := range []struct{ src, want string }{
		{`let z=none ?? (7 ?? none)`, "7"},
		{`function f()->Number? {return 7 ?? none}
let z=f()`, "7"},
		{`function f()->Bool? {return false ?? none}
let z=f()`, "0"},
		{`function f(x: Number?)->Number? {return x}
let z=f(7)`, "7"},
	} {
		t.Run(tc.src, func(t *testing.T) { reviewValue(t, tc.src+"\nif z!=none {return z}", tc.want, "number") })
	}
	r := debugV2Source(t, "let v=CurrentDate ?? none\nif v!=none {return v}\nreturn \"missing\"\n", BuildProfileDebug).Runs[0]
	if !r.OK || r.OutputType != "date" || r.Output == "" {
		t.Fatalf("date became %q (%s)", r.Output, r.OutputType)
	}
}
func TestV2ReviewSiblingOrder(t *testing.T) {
	reviewValue(t, `var s="A"
return f"{s}{if true {s="X";yield "B"} else {yield "C"}}"`, "AB", "text")
	for _, op := range []string{"return n + ", "n += "} {
		t.Run(op, func(t *testing.T) {
			reviewValue(t, "var n=7\n"+op+"(if true {n=8;yield 1} else {yield 0})\nreturn n", "8", "number")
		})
	}
}
func TestV2ReviewNumericField(t *testing.T) {
	const src = `action 'number' seven(): Number { "WFNumberActionNumber":"%s" }
return seven()`
	for _, s := range []string{"7", "-1.25"} {
		reviewValue(t, fmt.Sprintf(src, s), s, "number")
	}
	for _, s := range []string{"bad", "NaN", "Inf", "7x"} {
		reviewError(t, fmt.Sprintf(src, s), "E_SCHEMA_MISMATCH", "WFNumberActionNumber")
	}
}

func TestV2ReviewReachableTails(t *testing.T) {
	for _, tc := range []struct{ src, want, kind string }{
		{`let x=text("right")
let y=if true {text("bad");let z=x} else {text("unused")}
return y`, "right", "text"},
		{`let z=if true {repeat 1 {text("X");"right"}} else {text("other")}
return z`, `["right"]`, "list of 1"},
		{`function f()->Text {if !false && true {return "yes"}}
return f()`, "yes", "text"},
		{`let b=true
let x=if b {yield "right"} else {}
return x`, "right", "text"},
		{`var n=7
if n == (if true {n=8;yield 7} else {yield 0}) {return "yes"}
return "bad"`, "yes", "text"},
		{`let n=7
let z=if true {yield n} else {yield none}
if z!=none {return z}`, "7", "number"},
	} {
		t.Run(tc.src, func(t *testing.T) { reviewValue(t, tc.src, tc.want, tc.kind) })
	}
	for _, body := range []string{`text("X");wait(1)`, `text("X");if false {text("y")}`} {
		t.Run(body, func(t *testing.T) {
			reviewWarning(t, "let a=repeat 1 {"+body+"}\nreturn a", "E_YIELD_CONTEXT", "yield")
		})
	}
}

func TestV2ReviewOptionalDefaultIdentity(t *testing.T) {
	reviewValue(t, `function choose(value: Bool? = true)->Bool? {return value}
let omitted=choose()
let supplied=choose(false)
return f"{omitted}:{supplied}"`, "Yes:0", "text")
}

func TestV2ReviewOptionalResultReference(t *testing.T) {
	for _, tc := range []struct{ typ, value string }{{"Number", "7"}, {"Bool", "false"}, {"Date", "CurrentDate"}} {
		t.Run(tc.typ, func(t *testing.T) {
			src := fmt.Sprintf("function f()->%s? {return %s ?? none}\nlet z=f()\nif z!=none {return z}\n", tc.typ, tc.value)
			for _, act := range compileDebugFixture(t, src, false) {
				if !strings.HasSuffix(act.WFWorkflowActionIdentifier, ".dictionary") || act.WFWorkflowActionParameters["CustomOutputName"] != "OptionalValue" {
					continue
				}
				fields, err := p15ContainerFields(act.WFWorkflowActionParameters["WFItems"])
				if err != nil {
					t.Fatal(err)
				}
				if fields["_cherri_optional_result_v1"] == nil || fields["value"] == nil {
					continue
				}
				row := fields["value"]
				state := row["WFValue"].(map[string]any)
				if row["WFItemType"] != uint64(2) || state["WFSerializationType"] != "WFArraySubstitutableParameterState" {
					t.Fatalf("payload conversion: %v", row)
				}
				ref := state["Value"].(map[string]any)["Value"].(map[string]any)
				if id, _ := ref["OutputUUID"].(string); ref["Type"] != "ActionOutput" || id == "" {
					t.Fatalf("missing payload producer: %v", ref)
				}
				return
			}
			t.Fatal("missing present result")
		})
	}
}

func TestV2ReviewExitInExpression(t *testing.T) {
	for _, stmt := range []string{
		`let x=stop()`,
		`let x=if b {stop()} else {text("ok")}`,
		`text(if b {stop()} else {text("ok")})`,
		`let x=if b {output("oops")} else {text("ok")}`,
	} {
		t.Run(stmt, func(t *testing.T) {
			reviewWarning(t, "function f(b: Bool)->Number {"+stmt+";return 1}\nreturn f(true)", "E_RETURN_TYPE", "requires Number")
		})
	}
	reviewValue(t, `function f()->Text {let x=if false {stop()} else {text("ok")};return "here"}
return f()`, "here", "text")
}

func reviewWarning(t *testing.T, src, code, fragment string) {
	t.Helper()
	var data, err = CompileSourceToPlist("review.cherri", src+"\n")
	if err != nil || len(data) == 0 {
		t.Fatalf("expected a compiled workflow, got %v", err)
	}
	var parser = syntax.NewParser(source.NewFile("review.cherri", "review.cherri", 1, src+"\n"))
	var analyzer = analysis.AnalyzeProgram(nil, nil, parser.ParseProgram())
	for _, diag := range analyzer.Diagnostics() {
		if diag.Severity == analysis.SeverityWarning && diag.Code == code && diag.Span.Start.Line > 0 && strings.Contains(fmt.Sprint(diag.Message, " ", diag.Span), fragment) {
			return
		}
	}
	t.Fatalf("missing warning %s (%s) in %v", code, fragment, analyzer.Diagnostics())
}

func TestV2ReviewThreeValues(t *testing.T) {
	for _, tc := range []struct{ src, want, kind string }{
		{`var d={"k":"yes"}
let a=if true {let x=d["k"]} else {text("no")}
return a`, "yes", "text"},
		{`var d={"k":"yes"}
let a=repeat 1 {let x=d["k"]}
return a`, `["yes"]`, "list of 1"},
		{`var n=4
return n+(if true {rawAction("is.workflow.actions.setvariable",{"WFVariableName":"n","WFInput":9});yield 1} else {yield 0})`, "5", "number"},
		{`var s="A"
return f"{s}{if true {rawAction('is.workflow.actions.setvariable', {'WFVariableName':'s','WFInput':'X'});yield "B"} else {yield "C"}}"`, "AB", "text"},
		{`var n=4
return n+(if true {native.action(identifier:"is.workflow.actions.setvariable",parameters:{"WFVariableName":"n","WFInput":9});yield 1} else {yield 0})`, "5", "number"},
		{`function f(b: Bool)->Text {if true || b {return "ok"}}
return f(false)`, "ok", "text"},
	} {
		t.Run(tc.src, func(t *testing.T) { reviewValue(t, tc.src, tc.want, tc.kind) })
	}
	for _, expr := range []string{"(1-2)*0", "0*(1-2)"} {
		src := `return f"v={` + expr + `}"`
		reviewValue(t, src, "v=-0", "text")
		var math int
		for _, act := range compileDebugFixture(t, src+"\n", false) {
			if act.WFWorkflowActionIdentifier == "is.workflow.actions.math" {
				math++
			}
		}
		if math != 2 {
			t.Fatalf("signed zero requires both Math actions, got %d", math)
		}
	}
	for _, call := range []string{`rawAction("is.workflow.actions.output",{"WFOutput":"bad"})`, `native.action(identifier:"is.workflow.actions.output",parameters:{"WFOutput":"bad"})`} {
		reviewWarning(t, "function f()->Number {"+call+";return 3}\nreturn f()+1", "E_RETURN_TYPE", "requires Number")
	}
}
