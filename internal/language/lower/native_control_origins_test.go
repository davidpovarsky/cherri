package lower

import (
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"testing"
)

func TestNativeRecoveryControlOriginsFreezeIdentityAndOwner(t *testing.T) {
	for _, mutation := range []string{"unchanged", "clone", "duplicate", "same_span_clone", "removed", "foreign", "node_span", "header_span", "owner_replaced", "moved_into_function"} {
		t.Run(mutation, func(t *testing.T) {
			parser := syntax.NewParser(source.NewFile("main", "main", 1, "function helper() -> Void {}\nif true {\n}\n"))
			program := parser.ParseProgram()
			if len(parser.Errors()) != 0 {
				t.Fatal(parser.Errors())
			}
			var original *syntax.IfStmt
			syntax.VisitNestedVisualSourceControls(program, func(node syntax.Expression, _ syntax.Statement) { original = node.(*syntax.IfStmt) })
			if original == nil {
				t.Fatal("missing actual parsed control")
			}
			capture := CaptureFunctionVisualSourceOrigins(program)
			switch mutation {
			case "clone":
				copied := *original
				program.Statements[0] = &copied
			case "duplicate":
				program.Statements = append(program.Statements, original)
			case "same_span_clone":
				copied := *original
				program.Statements = append(program.Statements, &copied)
			case "removed":
				program.Statements = nil
			case "foreign":
				original.Span.Document = "foreign"
			case "node_span":
				original.Span.End.ByteOffset--
			case "header_span":
				original.ThenBlock.Span.Start.ByteOffset++
			case "owner_replaced":
				program.Statements[0] = &syntax.ExprStmt{Span: original.Span, Expr: original}
			case "moved_into_function":
				program.Statements = nil
				program.Declarations[0].(*syntax.FunctionDecl).Body.Statements = append(program.Declarations[0].(*syntax.FunctionDecl).Body.Statements, original)
			}
			lowerer := &Lowerer{}
			lowerer.EnableFunctionVisualSourceOrigins(program, capture)
			lowerer.rememberVisualControlGroup(original, "original-emitter-group")
			_, present := lowerer.visualSourceControlGroups["original-emitter-group"]
			if present != (mutation == "unchanged") {
				t.Fatalf("control structural ownership after %s: %v", mutation, present)
			}
		})
	}
}

func TestNativeRecoveryControlOriginVersionAndConsumerIsolation(t *testing.T) {
	parser := syntax.NewParser(source.NewFile("main", "main", 1, "if true {\n}\n"))
	program := parser.ParseProgram()
	var node syntax.Expression
	syntax.VisitNestedVisualSourceControls(program, func(value syntax.Expression, _ syntax.Statement) { node = value })
	capture := CaptureFunctionVisualSourceOrigins(program)
	first := &Lowerer{}
	first.EnableFunctionVisualSourceOrigins(program, capture)
	delete(first.visualSourceControls, node)
	second := &Lowerer{}
	second.EnableFunctionVisualSourceOrigins(program, capture)
	second.rememberVisualControlGroup(node, "second")
	if len(second.visualSourceControlGroups) != 1 {
		t.Fatal("consumer mutated frozen original control capture")
	}
	second.EnableNestedVisualSourceOrigins(capture.nested)
	second.rememberVisualControlGroup(node, "version-two")
	if len(second.visualSourceControlGroups) != 0 {
		t.Fatal("version-two acquired new control origin")
	}
	second.EnableVisualSourceOrigins(program)
	second.rememberVisualControlGroup(node, "version-one")
	if len(second.visualSourceControlGroups) != 0 {
		t.Fatal("version-one acquired new control origin")
	}
}
