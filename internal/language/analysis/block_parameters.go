package analysis

import (
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

func (a *Analyzer) scopedParameterScope(call *syntax.CallExpr, scope *Scope, contract *schema.ActionSchema) (*Scope, bool) {
	var bindings, err = schema.BindScopedBlockParameters(call, contract, a.resolveType)
	if err != nil {
		a.error(err.Code, err.Span, err.Message)
		return nil, false
	}
	var bodyScope = NewScope(scope)
	for _, binding := range bindings {
		var declaration = binding.Declaration
		bodyScope.Define(&Symbol{
			Name: declaration.Name, Type: binding.Type, Span: declaration.Span,
			Mutable: false, Initialized: true, nativeReferenceTarget: binding.NativeReference,
		})
	}
	return bodyScope, true
}
