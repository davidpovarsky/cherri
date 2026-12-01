package analysis

import (
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

// cacheLiteralSourceType recovers sibling evidence only from the complete
// authored literal tree. An empty container supplies no contradictory child,
// but cannot by itself establish the persistent element type. Symbols, calls,
// templates, computed keys and control expressions keep ordinary checked types.
func cacheLiteralSourceType(expr syntax.Expression) types.Type {
	switch value := expr.(type) {
	case *syntax.LiteralExpr:
		switch value.Type {
		case syntax.TokenString, syntax.TokenRawString:
			return types.Text
		case syntax.TokenNumber:
			return types.Number
		case syntax.TokenTrue, syntax.TokenFalse:
			return types.Bool
		case syntax.TokenNull:
			return types.JsonNull
		}
	case *syntax.UnaryExpr:
		if value.Op == syntax.TokenMinus || value.Op == syntax.TokenPlus {
			if operand := cacheLiteralSourceType(value.Operand); operand != nil && types.Number.Equals(operand) {
				return types.Number
			}
		}
	case *syntax.ListExpr:
		var element types.Type = types.Unknown
		for _, item := range value.Elements {
			element = schema.JoinCacheLiteralTypes(element, cacheLiteralSourceType(item))
			if element == nil {
				return nil
			}
		}
		return types.NewList(element)
	case *syntax.MapExpr:
		var element types.Type = types.Unknown
		for _, entry := range value.Entries {
			key, literal := entry.Key.(*syntax.LiteralExpr)
			if !literal || (key.Type != syntax.TokenString && key.Type != syntax.TokenRawString) {
				return nil
			}
			element = schema.JoinCacheLiteralTypes(element, cacheLiteralSourceType(entry.Value))
			if element == nil {
				return nil
			}
		}
		return types.NewMap(types.Text, element)
	}
	return nil
}
