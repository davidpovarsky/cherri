package lower

import (
	"testing"

	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

func nextFunctionOriginFixture(t *testing.T) (*syntax.Program, *syntax.FunctionDecl, *syntax.CallExpr) {
	t.Helper()
	var parser = syntax.NewParser(source.NewFile("main", "main", 1,
		"function first() -> Void { wait(11) }\nfunction second() -> Void { wait(12) }\nwait(9)\n"))
	var program = parser.ParseProgram()
	if len(parser.Errors()) != 0 {
		t.Fatal(parser.Errors())
	}
	var function = program.Declarations[0].(*syntax.FunctionDecl)
	var call = function.Body.Statements[0].(*syntax.ExprStmt).Expr.(*syntax.CallExpr)
	return program, function, call
}

func TestNextFunctionPreviewFrozenIdentity(t *testing.T) {
	var cases = []struct {
		name   string
		mutate func(*syntax.Program, *syntax.FunctionDecl, *syntax.CallExpr)
	}{
		{"declaration_removed", func(p *syntax.Program, _ *syntax.FunctionDecl, _ *syntax.CallExpr) {
			p.Declarations = p.Declarations[1:]
		}},
		{"declaration_cloned", func(p *syntax.Program, f *syntax.FunctionDecl, _ *syntax.CallExpr) {
			var copy = *f
			p.Declarations[0] = &copy
		}},
		{"declaration_duplicated", func(p *syntax.Program, f *syntax.FunctionDecl, _ *syntax.CallExpr) {
			p.Declarations = append(p.Declarations, f)
		}},
		{"name_duplicated", func(p *syntax.Program, f *syntax.FunctionDecl, _ *syntax.CallExpr) {
			p.Declarations[1].(*syntax.FunctionDecl).Name = f.Name
		}},
		{"declaration_renamed", func(_ *syntax.Program, f *syntax.FunctionDecl, _ *syntax.CallExpr) { f.Name = "changed" }},
		{"declaration_span", func(_ *syntax.Program, f *syntax.FunctionDecl, _ *syntax.CallExpr) { f.Span.Start.ByteOffset++ }},
		{"body_replaced", func(_ *syntax.Program, f *syntax.FunctionDecl, _ *syntax.CallExpr) {
			var copy = *f.Body
			f.Body = &copy
		}},
		{"body_removed", func(_ *syntax.Program, f *syntax.FunctionDecl, _ *syntax.CallExpr) { f.Body = nil }},
		{"body_span", func(_ *syntax.Program, f *syntax.FunctionDecl, _ *syntax.CallExpr) { f.Body.Span.Start.ByteOffset++ }},
		{"call_removed", func(_ *syntax.Program, f *syntax.FunctionDecl, _ *syntax.CallExpr) { f.Body.Statements = nil }},
		{"call_cloned", func(_ *syntax.Program, f *syntax.FunctionDecl, c *syntax.CallExpr) {
			var copy = *c
			f.Body.Statements[0].(*syntax.ExprStmt).Expr = &copy
		}},
		{"call_duplicated", func(_ *syntax.Program, f *syntax.FunctionDecl, c *syntax.CallExpr) {
			f.Body.Statements = append(f.Body.Statements, &syntax.ExprStmt{Expr: c})
		}},
		{"equal_span_copy", func(_ *syntax.Program, f *syntax.FunctionDecl, c *syntax.CallExpr) {
			var copy = *c
			f.Body.Statements = append(f.Body.Statements, &syntax.ExprStmt{Expr: &copy})
		}},
		{"call_span", func(_ *syntax.Program, _ *syntax.FunctionDecl, c *syntax.CallExpr) { c.Span.Start.ByteOffset++ }},
		{"call_foreign_document", func(_ *syntax.Program, _ *syntax.FunctionDecl, c *syntax.CallExpr) { c.Span.Document = "imported" }},
		{"call_moved_to_other_owner", func(p *syntax.Program, f *syntax.FunctionDecl, c *syntax.CallExpr) {
			f.Body.Statements = nil
			p.Declarations[1].(*syntax.FunctionDecl).Body.Statements = append(p.Declarations[1].(*syntax.FunctionDecl).Body.Statements, &syntax.ExprStmt{Expr: c})
		}},
		{"call_moved_to_top_level", func(p *syntax.Program, f *syntax.FunctionDecl, c *syntax.CallExpr) {
			f.Body.Statements = nil
			p.Statements = append(p.Statements, &syntax.ExprStmt{Expr: c})
		}},
		{"call_reused_at_top_level", func(p *syntax.Program, _ *syntax.FunctionDecl, c *syntax.CallExpr) {
			p.Statements = append(p.Statements, &syntax.ExprStmt{Expr: c})
		}},
		{"program_document_changed", func(p *syntax.Program, _ *syntax.FunctionDecl, _ *syntax.CallExpr) { p.Span.Document = "imported" }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var program, function, call = nextFunctionOriginFixture(t)
			var captured = CaptureFunctionVisualSourceOrigins(program)
			var originalSpan = call.Span
			test.mutate(program, function, call)
			var lowerer = &Lowerer{}
			var owners = lowerer.EnableFunctionVisualSourceOrigins(program, captured)
			if lowerer.visualSourceOrigin(call) != nil {
				t.Fatal("mutated, moved or duplicate original identity retained an editable origin")
			}
			if _, found := owners.Owner(originalSpan); found {
				t.Fatal("rejected call retained a function owner")
			}
		})
	}
}

func TestNextFunctionPreviewCaptureBoundaryAndIsolation(t *testing.T) {
	t.Run("actual_identity_and_copied_owner", func(t *testing.T) {
		var program, function, call = nextFunctionOriginFixture(t)
		var captured = CaptureFunctionVisualSourceOrigins(program)
		var first = &Lowerer{}
		var owners = first.EnableFunctionVisualSourceOrigins(program, captured)
		var owner, okay = owners.Owner(call.Span)
		if first.visualSourceOrigin(call) == nil || !okay || owner.Name != function.Name || owner.DeclarationSpan != function.Span {
			t.Fatal("actual unchanged declaration/call lost provenance")
		}
		owner.Name = "changed"
		var copied = *call
		first.visualSourceCalls[&copied] = copied.Span
		var second = &Lowerer{}
		var independent = second.EnableFunctionVisualSourceOrigins(program, captured)
		var original, _ = independent.Owner(call.Span)
		if original.Name != function.Name || second.visualSourceOrigin(&copied) != nil || second.visualSourceOrigin(call) == nil {
			t.Fatal("consumer mutated frozen original ownership")
		}
	})
	t.Run("duplicate_at_capture", func(t *testing.T) {
		var program, function, call = nextFunctionOriginFixture(t)
		function.Body.Statements = append(function.Body.Statements, &syntax.ExprStmt{Expr: call})
		var captured = CaptureFunctionVisualSourceOrigins(program)
		function.Body.Statements = function.Body.Statements[:1]
		var lowerer = &Lowerer{}
		lowerer.EnableFunctionVisualSourceOrigins(program, captured)
		if lowerer.visualSourceOrigin(call) != nil {
			t.Fatal("later disambiguation enrolled an originally duplicate call")
		}
	})
	t.Run("same_span_program_clone", func(t *testing.T) {
		var program, _, call = nextFunctionOriginFixture(t)
		var captured = CaptureFunctionVisualSourceOrigins(program)
		var copied = *program
		var lowerer = &Lowerer{}
		lowerer.EnableFunctionVisualSourceOrigins(&copied, captured)
		if lowerer.visualSourceOrigin(call) != nil {
			t.Fatal("different program acquired original ownership")
		}
	})
	t.Run("imported_declaration", func(t *testing.T) {
		var program, function, call = nextFunctionOriginFixture(t)
		function.Span.Document = "imported"
		function.Body.Span.Document = "imported"
		call.Span.Document = "imported"
		var captured = CaptureFunctionVisualSourceOrigins(program)
		var lowerer = &Lowerer{}
		lowerer.EnableFunctionVisualSourceOrigins(program, captured)
		if lowerer.visualSourceOrigin(call) != nil {
			t.Fatal("imported function acquired current-document origin")
		}
	})
	t.Run("post_analysis_insertion", func(t *testing.T) {
		var program, function, call = nextFunctionOriginFixture(t)
		var captured = CaptureFunctionVisualSourceOrigins(program)
		var copied = *call
		copied.Span.Start.ByteOffset++
		function.Body.Statements = append(function.Body.Statements, &syntax.ExprStmt{Expr: &copied})
		var lowerer = &Lowerer{}
		lowerer.EnableFunctionVisualSourceOrigins(program, captured)
		if lowerer.visualSourceOrigin(&copied) != nil || lowerer.visualSourceOrigin(call) == nil {
			t.Fatal("post-capture insertion changed original-only membership")
		}
	})
	t.Run("nil_capture", func(t *testing.T) {
		var program, _, call = nextFunctionOriginFixture(t)
		var lowerer = &Lowerer{}
		lowerer.EnableFunctionVisualSourceOrigins(program, nil)
		if lowerer.visualSourceOrigin(call) != nil {
			t.Fatal("nil capture enrolled call")
		}
		lowerer.EnableFunctionVisualSourceOrigins(nil, CaptureFunctionVisualSourceOrigins(nil))
	})
}
