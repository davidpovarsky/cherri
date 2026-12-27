package analysis

import (
	"strings"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

func (a *Analyzer) analyzeScopedBlockCall(call *syntax.CallExpr, scope *Scope) types.Type {
	name, simple := call.Callee.(*syntax.IdentExpr)
	if !simple {
		a.error("E_BLOCK_UNSUPPORTED", call.Span, "scoped blocks require a declared compiler block construct")
		return types.Unknown
	}
	contract, found := a.registry.LookupAction(name.Name)
	if !found || !contract.ScopedBlock || !schema.CanonicalScopedBlockSignature(contract) || a.userFunctions[name.Name] {
		a.error("E_BLOCK_UNSUPPORTED", call.Span, "this call does not accept a scoped block; use for/yield to collect Repeat Results")
		return types.Unknown
	}
	if name.Name == "paginate" {
		return a.analyzePaginateBlock(call, scope, contract)
	}
	if name.Name == "paginateSelect" {
		return a.analyzePaginateSelector(call, scope, contract)
	}
	if _, okay := a.scopedParameterScope(call, scope, contract); !okay {
		return types.Unknown
	}
	if name.Name == "cache" {
		return a.analyzeCacheBlock(call, scope, contract)
	}
	if name.Name != "measure" {
		a.error("E_BLOCK_UNSUPPORTED", call.Span, "no lowering contract exists for this scoped block construct")
		return types.Unknown
	}

	var label syntax.Expression = call.PrimaryArg
	for _, argument := range call.NamedArgs {
		if argument.Label != "label" || label != nil {
			a.error(CodeUnknownArgument, argument.Span, "measure accepts exactly one literal label")
		}
		label = argument.Value
	}
	if label == nil {
		a.error(CodeMissingArgument, call.Span, "measure requires a non-empty literal label")
	} else {
		a.analyzeExpression(label, scope)
		literal, ok := label.(*syntax.LiteralExpr)
		if !ok || (literal.Type != syntax.TokenString && literal.Type != syntax.TokenRawString) || strings.TrimSpace(literal.Value) == "" {
			a.error(CodeLiteralRequired, label.NodeSpan(), "measure requires a non-empty literal label; dynamic labels are not evaluated")
		}
	}

	if call.Block == nil || call.Block.Body == nil {
		a.error("E_BLOCK_REQUIRED", call.Span, "measure requires a scoped body")
		return types.Unknown
	}
	return a.analyzeScopedValueBody(call.Block.Body, scope)
}

func (a *Analyzer) analyzeScopedValueBody(body *syntax.BlockStmt, scope *Scope) types.Type {
	return a.analyzeScopedValueBodyInScope(body, NewScope(scope))
}

func (a *Analyzer) analyzeScopedValueBodyInScope(body *syntax.BlockStmt, blockScope *Scope) types.Type {
	previousValueBlock, previousYields := a.inValueBlk, a.yieldedTypes
	a.inValueBlk, a.yieldedTypes = true, nil
	defer func() { a.inValueBlk, a.yieldedTypes = previousValueBlock, previousYields }()
	a.requireScopedYieldPositions(body)
	result := syntax.BlockResultExpression(body)
	for index, statement := range body.Statements {
		if index == len(body.Statements)-1 && result != nil {
			continue
		}
		a.analyzeStatement(statement, blockScope)
	}
	if result == nil {
		return types.Void
	}
	// A scoped tail may be an effect-only control. Its own contract below
	// distinguishes Void bodies from required value arms.
	previousResult := a.scopedResult
	a.scopedResult = result
	resultType := a.analyzeExpression(result, blockScope)
	a.scopedResult = previousResult
	// Unreachable source is still analyzed, but it cannot supply the body's
	// normal result after a nonlocal return.
	if !statementMayContinue(body) {
		return types.Void
	}
	resultType = a.scopedControlResultType(result, resultType)
	a.exprTypes[result] = resultType
	if resultType == nil {
		a.error("E_BLOCK_VALUE_REQUIRED", result.NodeSpan(), "the scoped result has no analyzed type")
		return types.Void
	}
	if resultType.Kind() == types.KindVoid {
		if _, explicit := body.Statements[len(body.Statements)-1].(*syntax.YieldStmt); explicit {
			a.error("E_BLOCK_VALUE_REQUIRED", result.NodeSpan(), "an explicit yield requires a value; a Void action cannot provide one")
		}
		return types.Void
	}
	return resultType
}

// Preserve scoped yield positioning before pruning nonlocal return paths.
// Match blockAnyYield's Block/If/Menu boundary; loops and nested calls own
// their result semantics and are deliberately not traversed here.
func (a *Analyzer) requireScopedYieldPositions(body *syntax.BlockStmt) {
	var visit func(syntax.Statement)
	visit = func(statement syntax.Statement) {
		switch node := statement.(type) {
		case *syntax.BlockStmt:
			if node == nil {
				return
			}
			for index, child := range node.Statements {
				if _, early := child.(*syntax.YieldStmt); early && index != len(node.Statements)-1 {
					a.error("E_BLOCK_EARLY_YIELD", child.NodeSpan(), "yield does not exit a scoped block; put its result in the final statement")
				}
				visit(child)
			}
		case *syntax.IfStmt:
			visit(node.ThenBlock)
			visit(node.ElseBlock)
		case *syntax.ExprStmt:
			switch control := node.Expr.(type) {
			case *syntax.IfStmt:
				visit(control)
			case *syntax.MenuStmt:
				visit(control)
			}
		case *syntax.MenuStmt:
			for _, item := range node.Cases {
				visit(item.BodyBlock)
			}
		}
	}
	visit(body)
}

// Existing control expressions expose native results. Inside a typed scoped
// block require an unambiguous final yield on each path, and retain all result
// types rather than treating the first branch's type as proof of every branch.
func (a *Analyzer) scopedControlResultType(expr syntax.Expression, fallback types.Type) types.Type {
	if statement, okay := expr.(syntax.Statement); okay && !statementMayContinue(statement) {
		return nil
	}
	if control, value := a.scopedControlValueContract(expr); control && !value {
		return types.Void
	}
	switch control := expr.(type) {
	case *syntax.IfStmt:
		thenType := a.scopedNormalBranchResultType(control.ThenBlock)
		var elseType types.Type
		switch alternate := control.ElseBlock.(type) {
		case *syntax.BlockStmt:
			elseType = a.scopedNormalBranchResultType(alternate)
		case *syntax.IfStmt:
			elseType = a.scopedControlResultType(alternate, types.Unknown)
		default:
			a.error("E_BLOCK_CONTROL_RESULT", control.Span, "a measured if result requires both branches and a final yield on each path")
			elseType = types.Unknown
		}
		return types.NewUnion(thenType, elseType)
	case *syntax.ForStmt:
		return types.NewList(a.scopedBranchResultType(control.BodyBlock))
	case *syntax.RepeatStmt:
		return types.NewList(a.scopedBranchResultType(control.BodyBlock))
	case *syntax.MenuStmt:
		var results []types.Type
		for _, item := range control.Cases {
			results = append(results, a.scopedNormalBranchResultType(item.BodyBlock))
		}
		if len(results) == 0 {
			a.error("E_BLOCK_CONTROL_RESULT", control.Span, "a measured menu result requires value-producing cases")
			return types.Unknown
		}
		return types.NewUnion(results...)
	}
	return fallback
}

// A returning if/menu branch does not contribute a normal value. Loop bodies
// retain their separate Repeat Results contract, including zero iterations.
func (a *Analyzer) scopedNormalBranchResultType(body *syntax.BlockStmt) types.Type {
	if body != nil && !statementMayContinue(body) {
		return nil
	}
	return a.scopedBranchResultType(body)
}

func (a *Analyzer) scopedBranchResultType(body *syntax.BlockStmt) types.Type {
	result := syntax.BlockResultExpression(body)
	if body == nil || result == nil {
		if body != nil {
			a.error("E_BLOCK_CONTROL_RESULT", body.Span, "each measured control branch must end in yield or a value-producing control expression")
		}
		return types.Unknown
	}
	last := body.Statements[len(body.Statements)-1]
	if _, explicit := last.(*syntax.YieldStmt); explicit {
		if inferred, ok := a.exprTypes[result]; ok {
			return inferred
		}
		return types.Unknown
	}
	switch result.(type) {
	case *syntax.IfStmt, *syntax.ForStmt, *syntax.RepeatStmt, *syntax.MenuStmt:
		return a.scopedControlResultType(result, types.Unknown)
	default:
		a.error("E_BLOCK_CONTROL_RESULT", last.NodeSpan(), "use a final yield for a measured control branch result; an implicit last action is not a typed return contract")
		return types.Unknown
	}
}

// A control tail without an authored result contract is a Void scoped body.
// Earlier yields still establish a value contract and retain the existing
// all-normal-path validation; they cannot be silently discarded as Void.
func (a *Analyzer) scopedControlValueContract(expr syntax.Expression) (control, value bool) {
	switch node := expr.(type) {
	case *syntax.IfStmt:
		hasValue := a.scopedNormalBranchValueContract(node.ThenBlock)
		switch alternate := node.ElseBlock.(type) {
		case *syntax.BlockStmt:
			hasValue = hasValue || a.scopedNormalBranchValueContract(alternate)
		case *syntax.IfStmt:
			_, nested := a.scopedControlValueContract(alternate)
			hasValue = hasValue || nested
		}
		return true, hasValue
	case *syntax.ForStmt:
		return true, a.scopedBodyValueContract(node.BodyBlock)
	case *syntax.RepeatStmt:
		return true, a.scopedBodyValueContract(node.BodyBlock)
	case *syntax.MenuStmt:
		for _, item := range node.Cases {
			if a.scopedNormalBranchValueContract(item.BodyBlock) {
				return true, true
			}
		}
		return true, false
	default:
		return false, false
	}
}

func (a *Analyzer) scopedNormalBranchValueContract(body *syntax.BlockStmt) bool {
	if body != nil && !statementMayContinue(body) {
		return false
	}
	return a.scopedBodyValueContract(body)
}

func (a *Analyzer) scopedBodyValueContract(body *syntax.BlockStmt) bool {
	if blockAnyYield(body) {
		return true
	}
	result := syntax.BlockResultExpression(body)
	if result == nil {
		return false
	}
	if control, value := a.scopedControlValueContract(result); control {
		return value
	}
	// Unknown or an implicit value-producing call is not proof of Void.
	// Retain the existing explicit-yield requirement for such control tails.
	return !isVoidValue(a.exprTypes[result])
}
