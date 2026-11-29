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
	for _, construct := range []string{"measure(\"normal\")", "cache(\"normal\", 60)"} {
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
		"continuing_branch_without_value":  "if flag { wait(0) } else { yield 2 }",
		"continuing_else_if_without_value": "if flag { yield 2 } else if flag { return 7 } else { wait(0) }",
		"early_yield_is_not_return":        "yield 2\nwait(0)",
		"early_yield_before_return":        "yield 2\nreturn 7\nwait(0)",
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
