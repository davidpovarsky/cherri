package analysis

import (
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

func (a *Analyzer) analyzePaginateSelector(call *syntax.CallExpr, scope *Scope, contract *schema.ActionSchema) types.Type {
	if _, shadowed := scope.Lookup("paginateSelect"); shadowed || schema.PaginateSelectorBody(call, contract) == nil {
		a.error("E_PAGINATE_SELECTOR_CONTRACT", call.Span, "the original compiler selector and one immutable item parameter are required")
		return types.Unknown
	}
	// Reuse original argument order, omission, literal, header and four-mode
	// checks. Its List element describes the validated native input, not T.
	input, okay := a.analyzeCallArguments(call, scope).(types.ListType)
	if !okay {
		return types.Unknown
	}
	derived := schema.PaginateSelectorInputContract(call, contract, input.Element)
	bodyScope, okay := a.scopedParameterScope(call, scope, derived)
	if !okay {
		return types.Unknown
	}
	body := call.Block.Body
	entry := captureBindingFlow(scope)
	invalidateLoopRefinements(body, bodyScope)
	outer := a.loops
	a.loops = outer.Enter(syntax.SelectorLoop)
	result := schema.PaginateSelectorJoinType(a.analyzeScopedValueBodyInScope(body, bodyScope))
	a.loops = outer
	mergeBindingFlow(entry, entry, captureBindingFlow(scope))
	// An item selector has one normal result for each admitted item. A return
	// from its enclosing invocation is not a filtered/missing selected result.
	a.rejectPaginateSelectorReturn(body)
	if !schema.PaginateSelectorValueType(result) {
		a.error("E_PAGINATE_SELECTOR_RESULT", body.Span, "the selector requires a source-proven scalar, Dictionary, List, Optional or JSON result; Void, File and unknown native values are unsupported")
		return types.Unknown
	}
	return types.NewCellList(result)
}

func (a *Analyzer) rejectPaginateSelectorReturn(statement syntax.Statement) {
	switch node := statement.(type) {
	case *syntax.ReturnStmt:
		a.error("E_PAGINATE_SELECTOR_RETURN", node.Span, "use a final yield for each selected item; a selector cannot return from the enclosing invocation")
	case *syntax.BlockStmt:
		if node != nil {
			for _, child := range node.Statements {
				a.rejectPaginateSelectorReturn(child)
			}
		}
	case *syntax.IfStmt:
		a.rejectPaginateSelectorReturn(node.ThenBlock)
		if node.ElseBlock != nil {
			a.rejectPaginateSelectorReturn(node.ElseBlock)
		}
	case *syntax.ForStmt:
		a.rejectPaginateSelectorReturn(node.BodyBlock)
	case *syntax.RepeatStmt:
		a.rejectPaginateSelectorReturn(node.BodyBlock)
	case *syntax.MenuStmt:
		for _, item := range node.Cases {
			a.rejectPaginateSelectorReturn(item.BodyBlock)
		}
	case *syntax.ExprStmt:
		a.rejectPaginateSelectorExpressionReturn(node.Expr)
	case *syntax.BindingStmt:
		a.rejectPaginateSelectorExpressionReturn(node.Value)
	case *syntax.AssignStmt:
		a.rejectPaginateSelectorExpressionReturn(node.Value)
	case *syntax.YieldStmt:
		a.rejectPaginateSelectorExpressionReturn(node.Value)
	}
}

func (a *Analyzer) rejectPaginateSelectorExpressionReturn(expression syntax.Expression) {
	if statement, okay := expression.(syntax.Statement); okay {
		a.rejectPaginateSelectorReturn(statement)
		return
	}
	if call, okay := expression.(*syntax.CallExpr); okay {
		if call.Block != nil {
			a.rejectPaginateSelectorReturn(call.Block.Body)
		}
		a.rejectPaginateSelectorExpressionReturn(call.PrimaryArg)
		for _, argument := range call.NamedArgs {
			a.rejectPaginateSelectorExpressionReturn(argument.Value)
		}
	}
}
