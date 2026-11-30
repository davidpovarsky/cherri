package analysis

import (
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

// A persisted value outlives the flow fact that an Optional is currently
// present. Retain its declared contract and inferred aliases separately;
// ordinary expression typing keeps the existing path-local narrowing.
func (a *Analyzer) recordCacheSourceType(expr syntax.Expression, value types.Type, scope *Scope) {
	if a.exprCacheTypes == nil {
		a.exprCacheTypes = make(map[syntax.Expression]types.Type)
	}
	if name, okay := expr.(*syntax.IdentExpr); okay && scope != nil {
		if symbol, found := scope.Lookup(name.Name); found {
			value = symbol.Type
			if symbol.cacheType != nil {
				value = symbol.cacheType
			}
			// Retain the stable logical contract and its independently
			// authenticated selector layout across annotations/aliases.
			value = types.WithValueCellLayout(value, symbol.taggedTransport)
		}
	}
	a.exprCacheTypes[expr] = value
}

func (a *Analyzer) cacheSourceType(expr syntax.Expression) types.Type {
	if expr == nil {
		return nil
	}
	if statement, okay := expr.(syntax.Statement); okay && !statementMayContinue(statement) {
		return nil
	}
	if control, value := a.scopedControlValueContract(expr); control && !value {
		return a.exprTypes[expr]
	}
	switch control := expr.(type) {
	case *syntax.IfStmt:
		var alternate types.Type
		switch branch := control.ElseBlock.(type) {
		case *syntax.BlockStmt:
			alternate = a.cacheBranchSourceType(branch)
		case *syntax.IfStmt:
			alternate = a.cacheSourceType(branch)
		}
		return types.NewUnion(a.cacheBranchSourceType(control.ThenBlock), alternate)
	case *syntax.MenuStmt:
		var results []types.Type
		for _, branch := range control.Cases {
			results = append(results, a.cacheBranchSourceType(branch.BodyBlock))
		}
		return types.NewUnion(results...)
	case *syntax.ForStmt:
		return types.NewList(a.cacheBranchSourceType(control.BodyBlock))
	case *syntax.RepeatStmt:
		return types.NewList(a.cacheBranchSourceType(control.BodyBlock))
	}
	if stored := a.exprCacheTypes[expr]; stored != nil {
		return stored
	}
	return a.exprTypes[expr]
}

func (a *Analyzer) cacheBranchSourceType(body *syntax.BlockStmt) types.Type {
	if body == nil || !statementMayContinue(body) {
		return nil
	}
	return a.cacheSourceType(syntax.BlockResultExpression(body))
}
