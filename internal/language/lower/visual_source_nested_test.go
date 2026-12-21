package lower

import (
	"testing"

	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

func TestNextNestedPreviewFrozenOriginalPointerMembership(t *testing.T) {
	var file = source.NewFile("main", "main", 1, "if true { wait(2) }\n")
	var parser = syntax.NewParser(file)
	var program = parser.ParseProgram()
	if len(parser.Errors()) != 0 {
		t.Fatal(parser.Errors())
	}
	var calls []*syntax.CallExpr
	syntax.VisitNestedVisualSourceCalls(program, func(call *syntax.CallExpr) { calls = append(calls, call) })
	if len(calls) != 1 {
		t.Fatal("fixture did not contain exactly one direct authored call")
	}
	var call = calls[0]
	var originalSpan = call.Span
	var captured = CaptureNestedVisualSourceOrigins(program)
	var lowered = &Lowerer{}
	lowered.EnableNestedVisualSourceOrigins(captured)
	if lowered.visualSourceOrigin(call) == nil {
		t.Fatal("original pointer lost its captured origin")
	}
	t.Run("same_span_clone_excluded", func(t *testing.T) {
		var copied = *call
		if lowered.visualSourceOrigin(&copied) != nil {
			t.Fatal("equal offsets granted origin to a different pointer")
		}
	})
	t.Run("post_capture_enrollment_excluded", func(t *testing.T) {
		var copied = *call
		program.Statements = append(program.Statements, &syntax.ExprStmt{Expr: &copied})
		var next = &Lowerer{}
		next.EnableNestedVisualSourceOrigins(captured)
		if next.visualSourceOrigin(&copied) != nil {
			t.Fatal("a post-capture expansion acquired an authored origin")
		}
		lowered.visualSourceCalls[&copied] = copied.Span
		var independent = &Lowerer{}
		independent.EnableNestedVisualSourceOrigins(captured)
		if independent.visualSourceOrigin(&copied) != nil {
			t.Fatal("one consumer mutated the frozen capture")
		}
	})
	t.Run("mutated_span_excluded", func(t *testing.T) {
		call.Span.Start.ByteOffset++
		if lowered.visualSourceOrigin(call) != nil {
			t.Fatal("same pointer retained an origin after its span changed")
		}
		call.Span = originalSpan
	})
	t.Run("foreign_document_excluded", func(t *testing.T) {
		call.Span.Document = "module"
		var foreign = CaptureNestedVisualSourceOrigins(program)
		var next = &Lowerer{}
		next.EnableNestedVisualSourceOrigins(foreign)
		if next.visualSourceOrigin(call) != nil {
			t.Fatal("foreign document acquired the original document's origin")
		}
		call.Span = originalSpan
	})
}
