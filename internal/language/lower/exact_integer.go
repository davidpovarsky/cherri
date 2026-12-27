package lower

import (
	"math"
	"strconv"

	"github.com/electrikmilk/cherri/internal/language/ir"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

// Only fold whole, pure chains. A runtime Number can be absent, plural or
// derived from text, so its static type alone never licenses substitution.
func (l *Lowerer) exactIntegerChain(expr *syntax.BinaryExpr) *ir.AttachmentToken {
	if l.hasImportProvenance || len(l.provenanceUUIDs) != 0 {
		return nil
	}
	var value, operations, ok = l.exactInteger(expr, 0)
	if !ok || operations < 2 {
		return nil
	}
	// Keep the outer producer and subsequent deterministic identities stable.
	for i := 1; i < operations; i++ {
		l.GenerateUUID()
	}
	var uuid = l.GenerateUUID()
	l.emitAction(&ir.NativeActionNode{
		NodeID: uuid, AppleIdentifier: "is.workflow.actions.number", OutputUUID: uuid,
		Parameters: map[string]any{"WFNumberActionNumber": value},
	})
	return &ir.AttachmentToken{Type: "ActionOutput", OutputUUID: uuid}
}

func (l *Lowerer) exactInteger(expr syntax.Expression, depth int) (int64, int, bool) {
	// Bound speculation on long chains that ultimately need runtime operands.
	if depth > 32 || l.exprTypes[expr] != types.Number {
		return 0, 0, false
	}
	if _, reused := l.coalesced[expr]; reused {
		return 0, 0, false
	}
	var value int64
	var operations int
	switch node := expr.(type) {
	case *syntax.LiteralExpr:
		var n, err = strconv.ParseInt(node.Value, 10, 32)
		return n, 0, node.Type == syntax.TokenNumber && err == nil
	case *syntax.IdentExpr:
		var binding = l.bindings[node.Name]
		if binding.literalInteger == nil || binding.IsVariable || binding.ExplicitNative || len(binding.Aggrandizements) != 0 {
			return 0, 0, false
		}
		value = *binding.literalInteger
	case *syntax.BinaryExpr:
		switch node.Op {
		case syntax.TokenPlus, syntax.TokenMinus, syntax.TokenStar:
		default:
			return 0, 0, false
		}
		var left, lhs, ok = l.exactInteger(node.Left, depth+1)
		if !ok {
			return 0, 0, false
		}
		var right, rhs, valid = l.exactInteger(node.Right, depth+1)
		if !valid {
			return 0, 0, false
		}
		operations = lhs + rhs + 1
		switch node.Op {
		case syntax.TokenPlus:
			value = left + right
		case syntax.TokenMinus:
			value = left - right
		case syntax.TokenStar:
			// Native Math preserves negative zero when formatted as text.
			if left == 0 && right < 0 || right == 0 && left < 0 {
				return 0, 0, false
			}
			value = left * right
		}
	default:
		return 0, 0, false
	}
	// Each operand fits int32, so even the product fits int64 and every
	// accepted intermediate is exactly representable by native Number.
	return value, operations, value >= math.MinInt32 && value <= math.MaxInt32
}
