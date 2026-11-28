package syntax

import (
	"strings"
	"testing"
)

func TestScopedTypedParameterGrammarAndFormatting(t *testing.T) {
	for _, header := range []string{
		"page", "page: Map<Text, AnyContent>", "עמוד: Map<Text, AnyContent>",
		"type: Map<Text, AnyContent>", "var: Map<Text, AnyContent>",
		"first: Text, second: List<Number>",
		"first?: Optional<List<Number>> = none, second: Map<Text, AnyContent>",
	} {
		t.Run(header, func(t *testing.T) {
			var program = parseScopedFixture(t, "paginate(\"https://example.invalid/page\") { "+header+" in\nwait(0)\n}")
			var call = program.Statements[0].(*ExprStmt).Expr.(*CallExpr)
			if len(call.Block.Parameters) == 0 || call.Block.Parameters[0].Span.Start.Line != 1 {
				t.Fatal("authored parameter or source span lost")
			}
			var formatted = Format(program)
			var again = parseScopedFixture(t, formatted)
			if Format(again) != formatted {
				t.Fatal("typed header did not retain stable formatting")
			}
			var next = again.Statements[0].(*ExprStmt).Expr.(*CallExpr).Block.Parameters
			if len(next) != len(call.Block.Parameters) {
				t.Fatal("parameter inventory changed")
			}
			for i, original := range call.Block.Parameters {
				if next[i].Name != original.Name || next[i].Optional != original.Optional ||
					formatTypeAnnotation(next[i].TypeExpr) != formatTypeAnnotation(original.TypeExpr) ||
					(next[i].DefaultExpr == nil) != (original.DefaultExpr == nil) {
					t.Fatal("parameter type, optionality, default or name changed")
				}
			}
			if strings.Contains(header, "= none") && !strings.Contains(formatted, "= none") {
				t.Fatal("default expression lost")
			}
		})
	}
}

func TestScopedHeaderDoesNotConsumeBodyAssignment(t *testing.T) {
	var program = parseScopedFixture(t, "var value = 1\nmeasure(\"update\") { value = 2\nwait(0)\n}")
	var block = program.Statements[1].(*ExprStmt).Expr.(*CallExpr).Block
	if len(block.Parameters) != 0 || len(block.Body.Statements) != 2 {
		t.Fatal("body assignment was reinterpreted as a parameter default")
	}
	if _, okay := block.Body.Statements[0].(*AssignStmt); !okay {
		t.Fatal("assignment identity lost")
	}
}

func TestFunctionParameterGrammarRemainsShared(t *testing.T) {
	var program = parseScopedFixture(t, "function keep(value?: List<Number> = [1, 2]) -> List<Number> { return value }")
	var declaration = program.Declarations[0].(*FunctionDecl)
	var parameter = declaration.Parameters[0]
	if parameter.Name != "value" || !parameter.Optional || parameter.TypeExpr == nil || parameter.DefaultExpr == nil {
		t.Fatal("existing named-function parameter contract changed")
	}
	var formatted = Format(program)
	if Format(parseScopedFixture(t, formatted)) != formatted {
		t.Fatal("named-function grammar no longer roundtrips")
	}
}
