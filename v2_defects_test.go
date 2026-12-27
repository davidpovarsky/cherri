package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/shortcutdebug"
	"howett.net/plist"
)

func TestV2DefectDiagnostics(t *testing.T) {
	for _, tc := range []struct{ id, src, fragment string }{
		{"B02", "action 'gettext' echoProbe() { \"WrongKey\": \"bad\" }", "fixed field"},
		{"B02", "action 'gettext' echoProbe() { typo: \"x\" }", "field"},
		{"B02", "action 'gettext' echoProbe() { \"WFTextActionText\":\"a\", \"WFTextActionText\":\"b\" }", "duplicate"},
		{"B02", "action echoProbe(x: Text) {identifier: \"is.workflow.actions.gettext\" bindings: {x: {key: \"WFTextActionText\"}} \"WFTextActionText\": \"bad\"}", "wire key"},
		{"B03", "shortcut \"Test\" { quickActions: [\"typo\"] }", "finder"},
		{"B04", "shortcut \"Test\" { noInput: \"askfor typo\" }", "askfor"},
		{"B08", "show(f\"{RepeatIndex}\")", "RepeatIndex"},
		{"B08", "repeat 1 { show(f\"{RepeatIndex2}\") }", "RepeatIndex2"},
		{"B08", "repeat 1 { repeat 1 { show(f\"{RepeatItem}\") } }", "RepeatItem"},
		{"B08", "repeat 1 { for x in [1] { show(f\"{RepeatItem}\") } }", "RepeatItem"},
		{"B19", "function greet(a: Text) -> Text { text(a) }", "return"},
		{"B19", "function greet(a: Bool) -> Text { if a { return \"yes\" } }", "return"},
		{"B22", "let n=0\nlet a=[1,2]\nreturn getListItem(a,index:n)", "whole positions starting at 1"},
		{"B22", "return getListItem([1],index:-1)", "whole positions starting at 1"},
		{"B22", "return getListItem([1],index:1.5)", "whole positions starting at 1"},
		{"B22", "let a = [1,2]\nreturn getListItem(a, index: 0)", "whole positions starting at 1"},
		{"B22", "return getListItem([1], 0)", "whole positions starting at 1"},
		{"B22", "let a = [1,2]\nreturn getListItem(a, index: 3)", "this list has 2 items"},
		{"B22", "return getListItem([1], index: 2)", "this list has 1 items"},
		{"B26", "let x = if true { \"a\" } else { \"b\" }\nreturn x", "yield"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			switch {
			case tc.id == "B19":
				reviewWarning(t, tc.src, "E_RETURN_TYPE", tc.fragment)
				return
			case tc.id == "B26":
				reviewWarning(t, tc.src, "E_YIELD_CONTEXT", tc.fragment)
				return
			case tc.id == "B22" && (strings.Contains(tc.src, "index:n") || strings.Contains(tc.src, "index: 3")):
				reviewWarning(t, tc.src, "E_ARGUMENT_TYPE", tc.fragment)
				return
			}
			data, err := CompileSourceToPlist("probe.cherri", tc.src+"\n")
			if len(data) != 0 || err == nil || !strings.Contains(err.Error(), tc.fragment) {
				t.Errorf("%s produced %d bytes, err=%v", tc.src, len(data), err)
			}
		})
	}
}

func TestV2DefectWire(t *testing.T) {
	for _, tc := range []struct {
		id, meta, key string
		want          any
	}{
		{"B03", "quickActions: [\"finder\"]", "WFQuickActionSurfaces", []any{"Finder"}},
		{"B03", "quickActions: [\"services\"]\nfrom: [\"quickactions\"]", "WFQuickActionSurfaces", []any{"Services"}},
		{"B03", "quickActions: [\"finder\",\"services\"]", "WFQuickActionSurfaces", []any{"Finder", "Services"}},
		{"B04", "noInput: \"askfor text\"", "WFWorkflowNoInputBehavior", map[string]any{"Name": "WFWorkflowNoInputBehaviorAskForInput", "Parameters": map[string]any{"ItemClass": "WFStringContentItem"}}},
		{"B04", "noInput: \"stopwith Missing input\"", "WFWorkflowNoInputBehavior", map[string]any{"Name": "WFWorkflowNoInputBehaviorShowError", "Parameters": map[string]any{"Error": "Missing input"}}},
		{"B04", "noInput: \"clipboard\"", "WFWorkflowNoInputBehavior", map[string]any{"Name": "WFWorkflowNoInputBehaviorGetClipboard"}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			b, err := CompileSourceToPlist("probe.cherri", "shortcut \"Probe\" {\n"+tc.meta+"\n}\noutput(\"ok\")\n")
			if err != nil {
				t.Fatal(err)
			}
			m, err := decodeShortcutRawMap(b)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(m[tc.key], tc.want) {
				t.Errorf("%s: %#v, want %#v", tc.meta, m[tc.key], tc.want)
			}
		})
	}
	for _, suffix := range []string{"() { \"WFTextActionText\":\"ok\" }\nechoProbe()", "(): Text { \"WFTextActionText\":\"ok\" }\nlet x=echoProbe()\nreturn x"} {
		t.Run("B02", func(t *testing.T) {
			acts := compileDebugFixture(t, "action 'gettext' echoProbe"+suffix+"\n", false)
			if got := acts[0].WFWorkflowActionParameters["WFTextActionText"]; got != "ok" {
				t.Errorf("fixed field: %#v", got)
			}
		})
	}
	for _, expr := range []string{"2+3", "n+3", "n-n", "n > 1", "5"} {
		t.Run("B16_"+expr, func(t *testing.T) {
			acts := compileDebugFixture(t, "let n=2\nlet d={\"k\":"+expr+"}\nreturn d[\"k\"]\n", false)
			for _, a := range acts {
				if strings.HasSuffix(a.WFWorkflowActionIdentifier, ".dictionary") {
					items := a.WFWorkflowActionParameters["WFItems"].(map[string]any)["Value"].(map[string]any)["WFDictionaryFieldValueItems"].([]any)
					if got := items[0].(map[string]any)["WFItemType"]; fmt.Sprint(got) != "3" {
						t.Errorf("numeric field %s has tag %v", expr, got)
					}
					return
				}
			}
			t.Fatal("no dictionary")
		})
	}
}

func TestV2DefectValues(t *testing.T) {
	for _, tc := range []struct{ id, src, want, kind string }{
		{"B06", `let x="aa"
output(f"x{f"{x}"}")`, "xaa", "text"},
		{"B06", `let x="aa"
output(f"Ã°Å¸Ëœâ‚¬x{f"v{x}"}!")`, "Ã°Å¸Ëœâ‚¬xvaa!", "text"},
		{"B08", `repeat 1 { for x in ["a"] { return f"{RepeatIndex}-{RepeatItem2}-{RepeatIndex2}" } }`, "1-a-1", "text"},
		{"B13", `let x = none ?? "x"
return x`, "x", "text"},
		{"B13", `return none ?? (none ?? "x")`, "x", "text"},
		{"B14", "var x=\"a\"\nx += \"b\"\nreturn x", "ab", "text"},
		{"B14", "var x: Text=\"a\"\nx=x+\"b\"\nreturn x", "ab", "text"},
		{"B14", "let b=\"b\"\nreturn \"a\" + b", "ab", "text"},
		{"B14", "var x=\"a\"\nlet y=\"b\"\nx += f\"!{y}\"\nreturn x", "a!b", "text"},
		{"B14", "var a=[\"a\"]\na += \"b\"\nreturn a", "[\"a\",\"b\"]", "list of 2"},
		{"B14", "var x=2\nx += 3\nreturn x", "5", "number"},
		{"B16", "let n=2\nlet d={\"k\":n+3}\nreturn d[\"k\"]", "5", "number"},
		{"B16", "let d={\"k\":2-2}\nreturn d[\"k\"]", "0", "number"},
		{"B19", "function f(x: Bool) -> Text { if x { return \"yes\" }\nreturn \"no\" }\nreturn f(true)", "yes", "text"},
		{"B22", "let a=[\"a\",\"b\"]\nreturn a[0] ?? \"bad\"", "a", "text"},
		{"B22", "let a=[\"a\",\"b\"]\nreturn a[2] ?? \"missing\"", "missing", "text"},
		{"B22", "let a=[\"a\",\"b\"]\nreturn getListItem(a,index: 2)", "b", "text"},
		{"B26", "let x = if true { yield \"yes\" } else { yield \"no\" }\nreturn x", "yes", "text"},
		{"R1", `return {} ?? {"k":1}`, "{\"k\":1}", "dictionary"},
		{"R1", `let a={"k":0}
return a ?? {"k":1}`, "{\"k\":0}", "dictionary"},
		{"R1", `return [] ?? ["x","y"]`, `["x","y"]`, "list of 2"},
		{"R1", `let x=[""] ?? ["bad"]
return count(x)`, "1", "number"},
		{"R1", "let a={}\nreturn a ?? {\"k\":1}", "{\"k\":1}", "dictionary"},
		{"R1", "var a: Map<Text,Number>? = none\nreturn a ?? {\"k\":1}", "{\"k\":1}", "dictionary"},
		{"R1", "let a=[] ?? [\"x\"]\nreturn a[0] ?? \"bad\"", "x", "text"},
		{"R1", "var a: List<Text>? = none\nreturn a ?? [\"x\"]", `["x"]`, "list of 1"},
		{"R1", "let a=[\"\"] ?? [\"bad\"]\nreturn a[0]", "", "text"},
		{"R1", `return false ?? true`, "0", "number"},
		{"R1", `return 0 ?? 9`, "0", "number"},
		{"R1", `return "" ?? "ok"`, "ok", "text"},
		{"R2", "let a=[false,\"z\"]\nreturn a[0]", "0", "number"},
		{"R2", "let a={\"k\":false}\nreturn a[\"k\"]", "No", "boolean"},
		{"R2", `let a=[true,"z"]
return a[0]`, "1", "number"},
		{"R2", `let a={"k":true}
return a["k"]`, "Yes", "boolean"},
		{"R2", `let n=2
let a={"k":n>1}
return a["k"]`, "1", "number"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("panic: %v", r)
				}
			}()
			report := debugV2Source(t, tc.src+"\n", BuildProfileDebug)
			run := report.Runs[0]
			if run.Output != tc.want || run.OutputType != tc.kind || !run.OK {
				t.Errorf("%s: %q (%s), want %q (%s), %v", tc.src, run.Output, run.OutputType, tc.want, tc.kind, report.Findings)
			}
		})
	}
}

func TestV2DefectDebug(t *testing.T) {
	for _, tc := range []struct{ id, src, code string }{
		{"B25", "return 9007199254740993", "W_NUMBER_PRECISION"},
		{"partial", "let x=\"12kg\"\nreturn number(x)", "W_PARTIAL_NUMBER"},
		{"whole", "let x=\"007\"\nreturn number(x)", ""},
	} {
		t.Run(tc.id, func(t *testing.T) {
			report := debugV2Source(t, tc.src+"\n", BuildProfileDebug)
			if tc.code == "" {
				if len(report.Findings) != 0 || report.Runs[0].Output != "7" {
					t.Errorf("%+v", report)
				}
				return
			}
			for _, f := range report.Findings {
				if f.Code == tc.code {
					return
				}
			}
			t.Errorf("%q without %s: %v", report.Runs[0].Output, tc.code, report.Findings)
		})
	}
	for _, legacy := range []bool{false, true} {
		for _, macro := range []string{"debugShowLogs", "debugFinish", "debugExport", "debugExportTrace"} {
			for _, logged := range []bool{false, true} {
				t.Run(fmt.Sprintf("B20/%s/legacy=%v/logged=%v", macro, legacy, logged), func(t *testing.T) {
					src := "text(\"a\")\n"
					if logged {
						if macro == "debugExportTrace" {
							src += "debugTraceEvent(\"after\")\n"
						} else {
							src += "debugLog()\n"
						}
					}
					src += macro + "()\noutput(\"ok\")\n"
					acts := compileDebugFixture(t, src, legacy)
					data, err := plist.Marshal(map[string]any{"WFWorkflowActions": acts}, plist.XMLFormat)
					if err != nil {
						t.Fatal(err)
					}
					report, err := shortcutdebug.Debug(shortcutdebug.Options{Plist: data, Catalog: newDebugCatalog()})
					if err != nil {
						t.Fatal(err)
					}
					for _, f := range report.Findings {
						if f.Code == "E_UNSET_VARIABLE" {
							t.Errorf("%+v", f)
						}
					}
					if len(report.Runs) == 0 || report.Runs[0].Output != "ok" {
						t.Errorf("missing output: %v", report.Findings)
					}
				})
			}
		}
	}
}

func TestV2DefectReferences(t *testing.T) {
	t.Run("B06", func(t *testing.T) {
		acts := compileDebugFixture(t, `let x = "aa"
output(f"😀x{f"v{x}"}!")
`, false)
		token := debugParamMap(debugParamMap(acts[1].WFWorkflowActionParameters["WFOutput"])["Value"])
		refs := debugParamMap(token["attachmentsByRange"])
		if token["string"] != "😀xv\uFFFC!" || len(refs) != 1 || debugParamMap(refs["{4, 1}"])["OutputUUID"] != acts[0].WFWorkflowActionParameters["UUID"] {
			t.Fatalf("wrong nested UTF-16 reference: %#v", token)
		}
	})
	t.Run("R1", func(t *testing.T) {
		acts := compileDebugFixture(t, `let d={"k": text("once")} ?? {"other":"fallback"}
return d
`, false)
		if calls := strings.Count(strings.Join(actionSuffixes(acts), ","), "gettext"); calls != 1 {
			t.Fatalf("left side emitted %d times", calls)
		}
	})
	t.Run("B14", func(t *testing.T) {
		src := `let a="a"
let b="b"
output(f"v{a+b}!")
`
		if out := debugV2Source(t, src, BuildProfileDebug).Runs[0].Output; out != "vab!" {
			t.Fatalf("joined expression lost in interpolation: %q", out)
		}
	})
}
