package lower

import (
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

func TestScopedNormalCompletionTypeCannotBeForgedBeforeEffects(t *testing.T) {
	for _, terminated := range []bool{true, false} {
		t.Run(map[bool]string{true: "value_after_return", false: "void_after_value"}[terminated], func(t *testing.T) {
			var body = "5"
			var expected types.Type = types.Number
			var forged types.Type = types.Void
			if terminated {
				body = "return 7\ntext(\"unreachable\")"
				expected, forged = types.Void, types.Number
			}
			var text = "function scopedFlowOwner() -> Number {\nmeasure(\"normal\") {\n" + body + "\n}\nreturn 9\n}\nlet actual = scopedFlowOwner()"
			var parser = syntax.NewParser(source.NewFile("normal-flow.cherri", "normal-flow.cherri", 1, text))
			var program = parser.ParseProgram()
			if len(parser.Errors()) != 0 {
				t.Fatal(parser.Errors())
			}
			var analyzer = analysis.NewAnalyzer(schema.DefaultRegistry())
			analyzer.Analyze(program)
			for _, diagnostic := range analyzer.Diagnostics() {
				if diagnostic.Severity == analysis.SeverityError {
					t.Fatal(diagnostic)
				}
			}
			var function = program.Declarations[0].(*syntax.FunctionDecl)
			var call = function.Body.Statements[0].(*syntax.ExprStmt).Expr.(*syntax.CallExpr)
			if actual := analyzer.ExprTypes()[call]; actual == nil || !expected.Equals(actual) {
				t.Fatalf("normal completion was not analyzed: %v", actual)
			}
			var lowerer = NewLowererWithSession(analyzer.Registry(), &testMockSession{meta: map[string]any{}})
			lowerer.SetExprTypes(analyzer.ExprTypes())
			lowerer.SetTypeAnnotations(analyzer.TypeAnnotations())
			lowerer.inExprStmt = true
			lowerer.exprTypes[call] = forged
			_, err := lowerer.lowerScopedBlockCall(call)
			if err == nil || !strings.Contains(err.Error(), "E_BLOCK_RESULT_TYPE") || len(lowerer.workflow.Actions) != 0 {
				t.Fatalf("forged completion emitted effects: %v, actions=%d", err, len(lowerer.workflow.Actions))
			}
		})
	}
}
