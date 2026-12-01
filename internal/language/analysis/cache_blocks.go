package analysis

import (
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

func (a *Analyzer) analyzeCacheBlock(call *syntax.CallExpr, scope *Scope, contract *schema.ActionSchema) types.Type {
	if _, shadowed := scope.Lookup("cache"); shadowed {
		a.error("E_CACHE_CONTRACT", call.Span, "a lexical declaration cannot acquire the compiler cache lifecycle")
		return types.Unknown
	}
	a.resolvedActions[call] = contract
	a.setEditorAction(call, contract)
	a.checkTargetVersion(contract, "cache", call.Span)
	if _, err := schema.CacheCallOptions(call); err != nil {
		a.error("E_CACHE_OPTION", call.Span, err.Error())
	}
	if call.Block == nil || call.Block.Body == nil {
		a.error("E_BLOCK_REQUIRED", call.Span, "cache requires a scoped value body")
		return types.Unknown
	}
	result := a.analyzeScopedValueBody(call.Block.Body, scope)
	var bodyResult = syntax.BlockResultExpression(call.Block.Body)
	if !isVoidValue(result) {
		if stored := a.cacheSourceType(bodyResult); stored != nil {
			result = stored
			a.exprTypes[bodyResult] = stored
		}
	}
	if !isVoidValue(result) && schema.CacheValueKind(result) == "" {
		// Sibling literals can prove the element type of an authored empty
		// container. Keep ordinary/opaque source typing and mutable contracts
		// untouched; the canonical lowerer receives this exact refined shape.
		if literal := cacheLiteralSourceType(bodyResult); schema.CacheValueKind(literal) != "" {
			result = literal
			a.exprTypes[bodyResult] = literal
		}
	}
	if schema.CacheValueKind(result) == "" {
		a.error("E_CACHE_VALUE_TYPE", call.Span, "cache requires a source-proven scalar, JsonNull, Optional<T>, or recursive Map<Text,T>/List<T> with Text/Number/Bool/JsonNull leaves; untyped None, File, Date collection leaves, unions and unknown native layouts require a separately qualified codec")
	}
	if types.MayBeAbsent(result) {
		a.requireCompilerPresence(bodyResult, "cache Optional body")
		// The persistent cell preserves the body's independent flag. A type
		// annotation alone cannot grant presence to an opaque native result.
		a.exprPresence[call] = a.exprPresence[bodyResult]
	}
	return result
}
