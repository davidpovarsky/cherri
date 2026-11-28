package lower

import (
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

func TestScopedTypedPageLowerRejectsChangedAnnotationBeforeEffects(t *testing.T) {
	for _, fault := range []string{"removed", "replacement", "borrowed_resolved"} {
		t.Run(fault, func(t *testing.T) {
			var text = "type Page = Map<Text, AnyContent>\ntype Borrowed = Map<Text, AnyContent>\nvar values=repeat 0 {yield []}\nlet rows=paginate(\"https://example.invalid/one\") { page: Page in\nvalues=repeat 2 {yield [\"x\"]}\nwait(0)\n}\nreturn count(values)"
			var parser = syntax.NewParser(source.NewFile("typed-page-identity.cherri", "typed-page-identity.cherri", 1, text))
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
			var lowerer = NewLowererWithSession(analyzer.Registry(), &pageIdentitySession{&testMockSession{meta: map[string]any{}}})
			lowerer.SetExprTypes(analyzer.ExprTypes())
			lowerer.SetTypeAnnotations(analyzer.TypeAnnotations())
			lowerer.loopResultLocalPlan = schema.PlanLoopResultLocals(program, analyzer.Registry())
			var call = program.Statements[1].(*syntax.BindingStmt).Value.(*syntax.CallExpr)
			if lowerer.loopResultLocalPlan == nil || !lowerer.loopResultLocalPlan.PageCallbackSourceMatches(call) {
				t.Fatal("original typed parameter was not enrolled")
			}
			var parameter = call.Block.Parameters[0]
			switch fault {
			case "removed":
				parameter.TypeExpr = nil
			case "replacement":
				var original = parameter.TypeExpr.(*syntax.NamedTypeAnnotation)
				var copied = *original
				parameter.TypeExpr = &copied
			case "borrowed_resolved":
				var borrowed = program.Declarations[1].(*syntax.TypeDecl).TypeExpr
				if lowerer.typeAnnotations[borrowed] == nil {
					t.Fatal("borrowed annotation has no independent analyzed type")
				}
				parameter.TypeExpr = borrowed
			}
			_, err := lowerer.lowerScopedBlockCall(call)
			if err == nil || !strings.Contains(err.Error(), "E_TARGET_VALUE_SHAPE") || len(lowerer.workflow.Actions) != 0 {
				t.Fatalf("changed annotation emitted effects or escaped source authority: %v, actions=%d", err, len(lowerer.workflow.Actions))
			}
		})
	}
}
