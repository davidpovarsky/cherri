package analysis

import (
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

func TestLiteralQuantityArgumentBoundaries(t *testing.T) {
	number := func(value string) syntax.Expression {
		return &syntax.LiteralExpr{Type: syntax.TokenNumber, Value: value}
	}
	text := func(value string) syntax.Expression {
		return &syntax.LiteralExpr{Type: syntax.TokenString, Value: value}
	}
	quantity := func() *syntax.CallExpr {
		return &syntax.CallExpr{Callee: &syntax.IdentExpr{Name: "qty"}, PrimaryArg: number("15"), NamedArgs: []syntax.NamedArg{{Value: text("min")}}}
	}
	declaration := &schema.ParameterSchema{ID: "duration", Label: "duration", RawType: "qty", Literal: true, AcceptedForms: []string{"literal"}}
	cases := []struct {
		name     string
		change   func(*syntax.CallExpr, *Scope)
		accepted bool
	}{
		{"direct", func(*syntax.CallExpr, *Scope) {}, true},
		{"namedReordered", func(c *syntax.CallExpr, _ *Scope) {
			c.PrimaryArg = nil
			c.NamedArgs = []syntax.NamedArg{{Label: "unit", Value: text("min")}, {Label: "value", Value: number("15")}}
		}, true},
		{"finiteSigned", func(c *syntax.CallExpr, _ *Scope) {
			c.PrimaryArg = &syntax.UnaryExpr{Op: syntax.TokenMinus, Operand: number("1")}
		}, true},
		{"rawUnit", func(c *syntax.CallExpr, _ *Scope) {
			c.NamedArgs[0].Value = &syntax.LiteralExpr{Type: syntax.TokenRawString, Value: "min"}
		}, true},
		{"shadowed", func(_ *syntax.CallExpr, s *Scope) { s.Define(&Symbol{Name: "qty"}) }, false},
		{"otherFunction", func(c *syntax.CallExpr, _ *Scope) { c.Callee = &syntax.IdentExpr{Name: "quantity"} }, false},
		{"memberCall", func(c *syntax.CallExpr, _ *Scope) { c.Callee = &syntax.MemberExpr{} }, false},
		{"scopedBlock", func(c *syntax.CallExpr, _ *Scope) { c.Block = &syntax.ScopedBlock{} }, false},
		{"dynamicMagnitude", func(c *syntax.CallExpr, _ *Scope) { c.PrimaryArg = &syntax.IdentExpr{Name: "runtimeValue"} }, false},
		{"dynamicUnit", func(c *syntax.CallExpr, _ *Scope) { c.NamedArgs[0].Value = &syntax.IdentExpr{Name: "runtimeUnit"} }, false},
		{"nestedProducer", func(c *syntax.CallExpr, _ *Scope) {
			c.PrimaryArg = &syntax.CallExpr{Callee: &syntax.IdentExpr{Name: "number"}}
		}, false},
		{"nonfinite", func(c *syntax.CallExpr, _ *Scope) { c.PrimaryArg = number("1e999") }, false},
		{"missingUnit", func(c *syntax.CallExpr, _ *Scope) { c.NamedArgs = nil }, false},
		{"duplicateValue", func(c *syntax.CallExpr, _ *Scope) {
			c.NamedArgs = append(c.NamedArgs, syntax.NamedArg{Label: "value", Value: number("2")})
		}, false},
		{"unknownLabel", func(c *syntax.CallExpr, _ *Scope) { c.NamedArgs[0].Label = "unknown" }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			call, scope := quantity(), NewScope(nil)
			tc.change(call, scope)
			if got := acceptsLiteralQuantity(declaration, call, scope); got != tc.accepted {
				t.Fatalf("literal declaration admitted=%t, want %t", got, tc.accepted)
			}
			a := &Analyzer{}
			a.checkAcceptedForms(declaration, call, "originalQuantityConsumer", scope)
			if tc.accepted && len(a.diagnostics) != 0 {
				t.Fatal("pure constructor lost literal eligibility", a.diagnostics)
			}
			if !tc.accepted && (len(a.diagnostics) != 1 || a.diagnostics[0].Code != CodeLiteralRequired) {
				t.Fatal("effectful/bound constructor did not retain literal diagnostic", a.diagnostics)
			}
		})
	}
	t.Run("parentScopeShadow", func(t *testing.T) {
		parent := NewScope(nil)
		parent.Define(&Symbol{Name: "qty"})
		if acceptsLiteralQuantity(declaration, quantity(), NewScope(parent)) {
			t.Fatal("outer lexical binding was ignored")
		}
	})
	t.Run("noScope", func(t *testing.T) {
		if acceptsLiteralQuantity(declaration, quantity(), nil) {
			t.Fatal("unknown lexical scope was accepted")
		}
	})
	t.Run("undeclaredLiteralCapability", func(t *testing.T) {
		copy := *declaration
		copy.Literal = false
		if acceptsLiteralQuantity(&copy, quantity(), NewScope(nil)) {
			t.Fatal("ordinary dynamic quantity acquired literal capability")
		}
	})
	t.Run("ordinaryLiteralParameter", func(t *testing.T) {
		copy := *declaration
		copy.RawType = "variable"
		if acceptsLiteralQuantity(&copy, quantity(), NewScope(nil)) {
			t.Fatal("quantity constructor escaped its declared raw type")
		}
	})
}
