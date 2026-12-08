package lower

import (
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"testing"
)

func TestNativeRecoveryStatementOriginsFreezeContainingStatement(t *testing.T) {
	for _, mutation := range []string{"unchanged", "call_clone", "statement_span", "call_duplicate", "equal_span_copy", "removed", "imported"} {
		t.Run(mutation, func(t *testing.T) {
			parser := syntax.NewParser(source.NewFile("main", "main", 1, "let message = text(\"שלום\")\n"))
			program := parser.ParseProgram()
			if len(parser.Errors()) != 0 {
				t.Fatal(parser.Errors())
			}
			statement := program.Statements[0].(*syntax.BindingStmt)
			call := statement.Value.(*syntax.CallExpr)
			original := statement.Span
			capture := CaptureFunctionVisualSourceOrigins(program)
			switch mutation {
			case "call_clone":
				copied := *call
				statement.Value = &copied
			case "statement_span":
				statement.Span.Start.ByteOffset++
			case "call_duplicate":
				program.Statements = append(program.Statements, statement)
			case "equal_span_copy":
				copiedCall := *call
				copiedStatement := *statement
				copiedStatement.Value = &copiedCall
				program.Statements = append(program.Statements, &copiedStatement)
			case "removed":
				program.Statements = nil
			case "imported":
				statement.Span.Document = "foreign"
			}
			lowerer := &Lowerer{}
			lowerer.EnableFunctionVisualSourceOrigins(program, capture)
			origin := lowerer.visualSourceOrigin(call)
			if mutation == "unchanged" {
				if origin == nil || origin.StatementSpan == nil || *origin.StatementSpan != original {
					t.Fatal("authored binding lost its exact original containing statement")
				}
			} else if origin != nil && origin.StatementSpan != nil {
				t.Fatal("altered/copy/generated statement acquired structural source ownership")
			}
		})
	}
}

func TestNativeRecoveryStatementOriginVersionAndFunctionIsolation(t *testing.T) {
	program, _, functionCall := nextFunctionOriginFixture(t)
	capture := CaptureFunctionVisualSourceOrigins(program)
	lowerer := &Lowerer{}
	lowerer.EnableFunctionVisualSourceOrigins(program, capture)
	functionOrigin := lowerer.visualSourceOrigin(functionCall)
	if functionOrigin == nil || functionOrigin.StatementSpan != nil {
		t.Fatal("function body must retain parameter-only provenance")
	}
	var rootCall *syntax.CallExpr
	syntax.VisitNestedVisualSourceCalls(program, func(call *syntax.CallExpr) { rootCall = call })
	if origin := lowerer.visualSourceOrigin(rootCall); origin == nil || origin.StatementSpan == nil {
		t.Fatal("ordinary v3 statement lost structural provenance")
	}
	lowerer.EnableNestedVisualSourceOrigins(capture.nested)
	if origin := lowerer.visualSourceOrigin(rootCall); origin == nil || origin.StatementSpan != nil {
		t.Fatal("version-two consumer inherited version-three statement metadata")
	}
	lowerer.EnableVisualSourceOrigins(program)
	if origin := lowerer.visualSourceOrigin(rootCall); origin == nil || origin.StatementSpan != nil {
		t.Fatal("version-one consumer inherited version-three statement metadata")
	}
}
