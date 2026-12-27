package analysis

import (
	"strings"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// A compiler-declared literal requirement is authoritative even when the native
// accepted-form evidence is inferred. An explicit tokenString capability may
// additionally accept an authored template, but never a bare runtime reference.
// Otherwise enforce only confirmed slots whose complete accepted-form set
// excludes both references and token strings.
func requiresLiteralArgument(param *schema.ParameterSchema) bool {
	if param.Literal {
		return true
	}
	if param.EvidenceStatus != schema.EvidenceConfirmed {
		return false
	}
	literal := false
	for _, form := range param.AcceptedForms {
		switch form {
		case "literal":
			literal = true
		case "tokenString", "attachment(output)", "attachment(variable)":
			return false
		default:
			return false
		}
	}
	return literal
}

// A literal string-template parameter can retain runtime interpolation only
// when the canonical serializer explicitly declares tokenString support. Keep
// this separate from literal purity: a bare binding, action, or concatenation
// remains ineligible, and confirmed literal-only enum fields remain closed.
func acceptsLiteralTokenString(param *schema.ParameterSchema, expr syntax.Expression) bool {
	if !param.Literal {
		return false
	}
	if _, ok := expr.(*syntax.FStringExpr); !ok {
		return false
	}
	for _, form := range param.AcceptedForms {
		if form == "tokenString" {
			return true
		}
	}
	return false
}

// Eligible expressions are deliberately limited to values that the existing
// lowerer already materializes without an action: scalar literals, pure text
// concatenation/interpolation, pure Boolean operations, enums, and recursively
// literal containers. A let binding remains a runtime snapshot; this function
// never looks through a symbol, action, index, member, or control expression.
func eligibleLiteralArgument(expr syntax.Expression) bool {
	switch e := expr.(type) {
	case *syntax.LiteralExpr, *syntax.EnumMemberExpr:
		return true
	case *syntax.ListExpr:
		for _, item := range e.Elements {
			if !eligibleLiteralArgument(item) {
				return false
			}
		}
		return true
	case *syntax.MapExpr:
		for _, entry := range e.Entries {
			if !eligibleLiteralArgument(entry.Key) || !eligibleLiteralArgument(entry.Value) {
				return false
			}
		}
		return true
	}
	if _, ok := literalTextValue(expr); ok {
		return true
	}
	_, ok := literalBoolValue(expr)
	return ok
}

// Keep enum checking on the folded value as well as direct string literals.
// This evaluator has no symbols or effects and mirrors only already-supported
// pure text folding, not the compiler's general expression execution.
func literalTextValue(expr syntax.Expression) (string, bool) {
	switch e := expr.(type) {
	case *syntax.LiteralExpr:
		if e.Type == syntax.TokenString || e.Type == syntax.TokenRawString {
			return e.Value, true
		}
	case *syntax.BinaryExpr:
		if e.Op != syntax.TokenPlus {
			return "", false
		}
		left, lok := literalTextValue(e.Left)
		right, rok := literalTextValue(e.Right)
		if lok && rok {
			return left + right, true
		}
	case *syntax.FStringExpr:
		var text strings.Builder
		for _, part := range e.Parts {
			if !part.IsExpr {
				text.WriteString(part.Text)
				continue
			}
			value, ok := literalTextValue(part.Expr)
			if !ok {
				return "", false
			}
			text.WriteString(value)
		}
		return text.String(), true
	}
	return "", false
}

func literalBoolValue(expr syntax.Expression) (bool, bool) {
	return knownBool(expr, nil)
}

// Only reachability can follow immutable names. Literal-only action
// parameters still require a value the emitter can encode without a read.
func knownBool(expr syntax.Expression, scope *Scope) (bool, bool) {
	switch e := expr.(type) {
	case *syntax.IdentExpr:
		if scope != nil {
			return literalBoolValue(immutableLiteral(e, scope))
		}
	case *syntax.LiteralExpr:
		if e.Type == syntax.TokenTrue {
			return true, true
		}
		if e.Type == syntax.TokenFalse {
			return false, true
		}
	case *syntax.UnaryExpr:
		if e.Op == syntax.TokenBang {
			value, ok := knownBool(e.Operand, scope)
			return !value, ok
		}
	case *syntax.BinaryExpr:
		if scope != nil && e.Op != syntax.TokenAnd && e.Op != syntax.TokenOr {
			left, lok := constantPosition(e.Left, scope)
			right, rok := constantPosition(e.Right, scope)
			if lok && rok {
				switch e.Op {
				case syntax.TokenEqual:
					return left == right, true
				case syntax.TokenNotEqual:
					return left != right, true
				case syntax.TokenLess:
					return left < right, true
				case syntax.TokenLessEqual:
					return left <= right, true
				case syntax.TokenGreater:
					return left > right, true
				case syntax.TokenGreaterEqual:
					return left >= right, true
				}
			}
		}
		if e.Op != syntax.TokenAnd && e.Op != syntax.TokenOr && e.Op != syntax.TokenEqual && e.Op != syntax.TokenNotEqual {
			return false, false
		}
		left, lok := knownBool(e.Left, scope)
		if lok && (e.Op == syntax.TokenOr && left || e.Op == syntax.TokenAnd && !left) {
			return left, true
		}
		right, rok := knownBool(e.Right, scope)
		if !lok || !rok {
			return false, false
		}
		switch e.Op {
		case syntax.TokenAnd:
			return left && right, true
		case syntax.TokenOr:
			return left || right, true
		case syntax.TokenEqual:
			return left == right, true
		case syntax.TokenNotEqual:
			return left != right, true
		}
	}
	return false, false
}
