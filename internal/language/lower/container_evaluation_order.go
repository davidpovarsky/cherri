package lower

import (
	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// Semantic containers are assembled after all their entry expressions have
// emitted actions. An earlier mutable reference must therefore be consumed
// before a later sibling's assignment, just as a written call argument is.
// Keep the existing native representation when later siblings cannot write it.
func (l *Lowerer) semanticSiblingWrites(expressions []syntax.Expression) []map[string]bool {
	later := make([]map[string]bool, len(expressions))
	writes := map[string]bool{}
	for index := len(expressions) - 1; index >= 0; index-- {
		if len(writes) > 0 {
			later[index] = make(map[string]bool, len(writes))
			for name := range writes {
				later[index][name] = true
			}
		}
		for name := range l.writtenVariables(expressions[index]) {
			writes[name] = true
		}
	}
	return later
}

func (l *Lowerer) writtenVariables(expr syntax.Expression) map[string]bool {
	var writes map[string]bool
	for name := range analysis.OuterAssignedNames(expr) {
		if binding, found := l.bindings[name]; found && binding.IsVariable {
			if writes == nil {
				writes = make(map[string]bool)
			}
			writes[binding.VariableName] = true
		}
	}
	return writes
}

// Conditions and ordinary expressions both defer reading a mutable token
// until the consuming action runs. Freeze it before a conflicting RHS.
func (l *Lowerer) lowerLeftOperand(expr *syntax.BinaryExpr) (any, error) {
	value, err := l.lowerExpression(expr.Left)
	if err != nil {
		return nil, err
	}
	return l.captureCallArgumentValue(expr.Left, value, l.writtenVariables(expr.Right))
}
