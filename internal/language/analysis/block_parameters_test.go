package analysis

import (
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

func TestScopedTypedPageAnnotationAndAlias(t *testing.T) {
	for _, annotation := range []string{"Map<Text, AnyContent>", "Page"} {
		var code = "type Page = Map<Text, AnyContent>\nlet page = 7\npaginate(\"https://example.invalid/page\") { page: " + annotation + " in\nlet captured = page\nwait(0)\n}\nlet preserved: Number = page"
		var parser = syntax.NewParser(source.NewFile("typed.cherri", "typed.cherri", 1, code))
		var program = parser.ParseProgram()
		if len(parser.Errors()) != 0 {
			t.Fatal(parser.Errors())
		}
		var analyzer = NewAnalyzer(schema.DefaultRegistry())
		analyzer.Analyze(program)
		for _, diagnostic := range analyzer.Diagnostics() {
			if diagnostic.Severity == SeverityError {
				t.Fatal(diagnostic)
			}
		}
		var call = program.Statements[1].(*syntax.ExprStmt).Expr.(*syntax.CallExpr)
		var declaration = call.Block.Parameters[0]
		var expected = types.NewMap(types.Text, types.AnyContent)
		if !expected.Equals(analyzer.TypeAnnotations()[declaration.TypeExpr]) {
			t.Fatal("the exact authored annotation lost its module-resolved type")
		}
		var read = call.Block.Body.Statements[0].(*syntax.BindingStmt).Value
		if !expected.Equals(analyzer.ExprTypes()[read]) {
			t.Fatal("page native Dictionary was narrowed or stringified")
		}
	}
}

func TestScopedTypedParameterRejectsInventedInputs(t *testing.T) {
	for _, annotation := range []string{"Text", "AnyContent", "Map<Text, Number>", "Map<Number, AnyContent>", "List<AnyContent>", "Optional<Map<Text, AnyContent>>", "MissingType"} {
		t.Run(annotation, func(t *testing.T) {
			var diagnostics = parseAndAnalyze("paginate(\"https://example.invalid/page\") { page: " + annotation + " in\nwait(0)\n}")
			if !hasErrorCode(diagnostics, "E_BLOCK_PARAMETER_TYPE") {
				t.Fatalf("unproved input annotation accepted: %v", diagnostics)
			}
		})
	}
	for _, sample := range []struct{ code, expected string }{
		{"measure(\"one\") { input: Text in wait(0) }", "E_BLOCK_PARAMETERS"},
		{"paginate(\"https://example.invalid/page\") { page?: Map<Text, AnyContent> in wait(0) }", "E_PAGINATE_PARAMETER"},
		{"paginate(\"https://example.invalid/page\") { page: Map<Text, AnyContent> = {} in wait(0) }", "E_PAGINATE_PARAMETER"},
		{"paginate(\"https://example.invalid/page\") { page: Map<Text, AnyContent>, extra: Text in wait(0) }", "E_PAGINATE_PARAMETER"},
	} {
		var diagnostics = parseAndAnalyze(sample.code)
		if !hasErrorCode(diagnostics, sample.expected) {
			t.Fatalf("%s: expected %s, got %v", sample.code, sample.expected, diagnostics)
		}
	}
}
