package analysis

import (
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

func scopedNormalFlowProgram(t *testing.T, text string) (*syntax.Program, *Analyzer) {
	t.Helper()
	var parser = syntax.NewParser(source.NewFile("normal-flow.cherri", "normal-flow.cherri", 1, text))
	var program = parser.ParseProgram()
	if len(parser.Errors()) != 0 {
		t.Fatal(parser.Errors())
	}
	var analyzer = NewAnalyzer(schema.DefaultRegistry())
	analyzer.Analyze(program)
	return program, analyzer
}

func TestScopedReturningBranchesKeepNormalResult(t *testing.T) {
	var cases = []struct {
		name, body, use string
		result          types.Type
	}{
		{"then_return", "if flag { return 7 } else { yield 2 }", "selected", types.Number},
		{"else_return", "if flag { yield 2 } else { return 7 }", "selected", types.Number},
		{"terminating_else_if", "if flag { yield 2 } else if flag { return 7 } else { return 8 }", "selected", types.Number},
		{"nested_return", "if flag { if flag { return 7 } else { yield 2 } } else { yield 3 }", "selected", types.Number},
		{"menu_return", "menu(\"Choice\") { case \"Exit\" { return 7 } case \"Value\" { yield 2 } }", "selected", types.Number},
		{"normal_list", "if flag { return 7 } else { yield [2, 3] }", "count(selected)", types.NewList(types.Number)},
		{"normal_dictionary", "if flag { return 7 } else { yield {\"value\": 2} }", "count(selected)", types.NewMap(types.Text, types.Number)},
	}
	for _, construct := range []string{"measure(\"normal\")", "cache(\"normal\", ttl: 60)"} {
		for _, tc := range cases {
			t.Run(construct+"/"+tc.name, func(t *testing.T) {
				var text = "function chooseScopedReturn(flag: Bool) -> Number {\nlet selected = " + construct + " {\n" + tc.body + "\n}\nreturn " + tc.use + "\n}\nlet actual = chooseScopedReturn(true)"
				var program, analyzer = scopedNormalFlowProgram(t, text)
				for _, diagnostic := range analyzer.Diagnostics() {
					if diagnostic.Severity == SeverityError {
						t.Fatal(diagnostic)
					}
				}
				var function = program.Declarations[0].(*syntax.FunctionDecl)
				var call = function.Body.Statements[0].(*syntax.BindingStmt).Value.(*syntax.CallExpr)
				var actual = analyzer.ExprTypes()[call]
				if actual == nil || !tc.result.Equals(actual) {
					t.Fatalf("nonlocal return polluted the normal result: got %v, want %v", actual, tc.result)
				}
			})
		}
	}
}

func TestScopedTerminatedBodiesHaveNoNormalResult(t *testing.T) {
	for name, body := range map[string]string{
		"direct_return":              "return 7",
		"return_then_value":          "return 7\ntext(\"unreachable\")",
		"all_return_control":         "if flag { return 7 } else { return 8 }",
		"all_return_then_value":      "if flag { return 7 } else { return 8 }\n5",
		"all_return_menu_then_value": "menu(\"Choice\") { case \"A\" { return 7 } case \"B\" { return 8 } }\n5",
	} {
		t.Run(name, func(t *testing.T) {
			var text = "function chooseScopedReturn(flag: Bool) -> Number {\nmeasure(\"normal\") {\n" + body + "\n}\nreturn 9\n}\nlet actual = chooseScopedReturn(true)"
			var program, analyzer = scopedNormalFlowProgram(t, text)
			for _, diagnostic := range analyzer.Diagnostics() {
				if diagnostic.Severity == SeverityError {
					t.Fatal(diagnostic)
				}
			}
			var function = program.Declarations[0].(*syntax.FunctionDecl)
			var call = function.Body.Statements[0].(*syntax.ExprStmt).Expr.(*syntax.CallExpr)
			var actual = analyzer.ExprTypes()[call]
			if actual == nil || actual.Kind() != types.KindVoid {
				t.Fatalf("a terminated body acquired a normal value: %v", actual)
			}
		})
	}
}

func TestScopedNormalFlowRetainsValueAndYieldErrors(t *testing.T) {
	for name, body := range map[string]string{
		"continuing_branch_without_value":                 "if flag { wait(0) } else { yield 2 }",
		"continuing_else_if_without_value":                "if flag { yield 2 } else if flag { return 7 } else { wait(0) }",
		"early_yield_is_not_return":                       "yield 2\nwait(0)",
		"early_yield_before_return":                       "yield 2\nreturn 7\nwait(0)",
		"returning_branch_with_early_yield":               "if flag { yield 2\nreturn 7 } else { yield 3 }",
		"terminated_control_with_early_yield":             "if flag { yield 2\nreturn 7 } else { return 8 }",
		"returning_else_if_with_early_yield":              "if flag { yield 2 } else if flag { yield 3\nreturn 7 } else { return 8 }",
		"terminated_menu_with_early_yield":                "menu(\"Choice\") { case \"A\" { yield 2\nreturn 7 } case \"B\" { return 8 } }",
		"parenthesized_returning_branch_with_early_yield": "(if flag { yield 2\nreturn 7 } else { yield 3 })",
	} {
		t.Run(name, func(t *testing.T) {
			var text = "function chooseScopedReturn(flag: Bool) -> Number {\nmeasure(\"normal\") {\n" + body + "\n}\nreturn 9\n}\nlet actual = chooseScopedReturn(true)"
			_, analyzer := scopedNormalFlowProgram(t, text)
			var rejected = hasErrorCode(analyzer.Diagnostics(), "E_BLOCK_EARLY_YIELD") ||
				hasErrorCode(analyzer.Diagnostics(), "E_BLOCK_CONTROL_RESULT") ||
				hasErrorCode(analyzer.Diagnostics(), CodeYieldContext)
			if !rejected {
				t.Fatalf("normal-result or non-exiting-yield requirement was lost: %v", analyzer.Diagnostics())
			}
		})
	}
}

// Repeat Results keeps its own body contract; normal-return filtering only
// applies to the if/menu branches inside a loop, not to the loop boundary.
func TestScopedLoopResultPolicySurvivesNormalFlow(t *testing.T) {
	for _, tc := range []struct {
		name, body, errorCode string
		result                types.Type
	}{
		{name: "zero_repeat", body: "repeat 0 { return 7 }", result: types.Void},
		{name: "loop_yield_before_return", body: "repeat 1 { yield 2\nreturn 7 }", errorCode: "E_BLOCK_CONTROL_RESULT"},
		{name: "nested_return_result", body: "repeat 2 { if flag { return 7 } else { yield 2 } }", result: types.NewList(types.Number)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text := "function scopedLoopOwner(flag: Bool) -> Number {\nmeasure(\"normal\") {\n" + tc.body + "\n}\nreturn 9\n}\nlet actual = scopedLoopOwner(true)"
			program, analyzer := scopedNormalFlowProgram(t, text)
			if tc.errorCode != "" {
				if !hasErrorCode(analyzer.Diagnostics(), tc.errorCode) {
					t.Fatalf("loop result requirement was lost: %v", analyzer.Diagnostics())
				}
				return
			}
			for _, diagnostic := range analyzer.Diagnostics() {
				if diagnostic.Severity == SeverityError {
					t.Fatal(diagnostic)
				}
			}
			function := program.Declarations[0].(*syntax.FunctionDecl)
			call := function.Body.Statements[0].(*syntax.ExprStmt).Expr.(*syntax.CallExpr)
			if actual := analyzer.ExprTypes()[call]; actual == nil || !tc.result.Equals(actual) {
				t.Fatalf("Repeat Results boundary changed: got %v, want %v", actual, tc.result)
			}
		})
	}
}
