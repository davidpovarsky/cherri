package lower

import (
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"testing"
)

func TestPreviewNavigationFrozenBoundary(t *testing.T) {
	for _, mutation := range []string{"unchanged", "earlier_statement", "moved_function", "copied_statement", "copied_call", "changed_span", "complex_call", "imported_origin", "duplicate_call"} {
		t.Run(mutation, func(t *testing.T) {
			program, function, call := nextFunctionOriginFixture(t)
			visual := CaptureFunctionVisualSourceOrigins(program)
			captured := CaptureFunctionNavigationOrigins(program, visual)
			if captured == nil {
				t.Fatal("original first direct call was not captured")
			}
			switch mutation {
			case "earlier_statement":
				function.Body.Statements = append([]syntax.Statement{program.Statements[0]}, function.Body.Statements...)
			case "moved_function":
				program.Declarations[0], program.Declarations[1] = program.Declarations[1], program.Declarations[0]
			case "copied_statement":
				copy := *function.Body.Statements[0].(*syntax.ExprStmt)
				function.Body.Statements[0] = &copy
			case "copied_call":
				copy := *call
				function.Body.Statements[0].(*syntax.ExprStmt).Expr = &copy
			case "changed_span":
				call.Span.Start.ByteOffset++
			case "complex_call":
				call.PrimaryArg = program.Statements[0].(*syntax.ExprStmt).Expr
			case "imported_origin":
				function.Span.Document = "imported"
			case "duplicate_call":
				function.Body.Statements = append(function.Body.Statements, &syntax.ExprStmt{Expr: call})
			}
			lowerer := &Lowerer{}
			lowerer.EnableFunctionVisualSourceOrigins(program, visual)
			lowerer.EnableFunctionNavigationOrigins(program, captured)
			if mutation == "unchanged" {
				if lowerer.functionNavigation == nil {
					t.Fatal("unchanged first call lost its boundary")
				}
			} else if lowerer.functionNavigation != nil {
				t.Fatal("changed/ambiguous original boundary retained navigation authority")
			}
		})
	}
}
