package analysis

import "github.com/electrikmilk/cherri/internal/language/syntax"

// Explicit yields establish a value contract for every normal path. The
// all-implicit native-last-action path remains deliberately untyped.
func (a *Analyzer) requireIfYieldResults(control *syntax.IfStmt) {
	then, other := a.completion.ReachableArms(control)
	// Explicit yield has a structural contract across written producers.
	// An unreachable empty block contributes no producer to that contract.
	if then || len(control.ThenBlock.Statements) > 0 {
		a.requireNormalYieldResult(control.ThenBlock)
	}
	switch alternate := control.ElseBlock.(type) {
	case *syntax.BlockStmt:
		if other || len(alternate.Statements) > 0 {
			a.requireNormalYieldResult(alternate)
		}
	case *syntax.IfStmt:
		a.requireIfYieldResults(alternate)
	default:
		a.error(CodeYieldContext, control.Span, "value-producing 'if' expression requires 'else'")
	}
}

func (a *Analyzer) requireMenuYieldResults(control *syntax.MenuStmt) {
	if len(control.Cases) == 0 {
		a.error(CodeYieldContext, control.Span, "value-producing 'menu' requires a value-producing case")
		return
	}
	for _, item := range control.Cases {
		a.requireNormalYieldResult(item.BodyBlock)
	}
}

func (a *Analyzer) requireNormalYieldResult(body *syntax.BlockStmt) {
	if body == nil || !statementMayContinue(body) {
		return
	}
	if len(body.Statements) != 0 {
		if _, explicit := body.Statements[len(body.Statements)-1].(*syntax.YieldStmt); explicit {
			return
		}
	}
	switch result := syntax.BlockResultExpression(body).(type) {
	case *syntax.IfStmt:
		a.requireIfYieldResults(result)
	case *syntax.MenuStmt:
		a.requireMenuYieldResults(result)
	case *syntax.ForStmt, *syntax.RepeatStmt:
		// A nested value loop has its existing Repeat Results boundary.
		// Its element/cardinality contract is checked independently.
		return
	default:
		a.error(CodeYieldContext, body.Span, "each normal value branch must end in yield or a value-producing control expression")
	}
}

// The implicit native-last-action form must keep working. A bare literal or
// name emits no action, so its branch would silently return the wrong value.
func (a *Analyzer) checkImplicitResults(control syntax.Statement) {
	a.completion.VisitResultArms(control, func(site syntax.Node, tail syntax.Statement, inLoop bool) {
		switch s := tail.(type) {
		case *syntax.AssignStmt:
			return
		case *syntax.BindingStmt:
			if s.Value != nil && !isVoidValue(a.exprTypes[s.Value]) {
				return
			}
		}
		result, _ := tail.(*syntax.ExprStmt)
		if result == nil {
			a.flowDiagnostic(false, CodeYieldContext, site.NodeSpan(), "each normal branch requires a result; use yield or a value-producing action")
			return
		}
		switch value := result.Expr.(type) {
		case *syntax.LiteralExpr, *syntax.IdentExpr, *syntax.FStringExpr, *syntax.ListExpr, *syntax.MapExpr:
			if inLoop {
				return
			}
			a.flowDiagnostic(false, CodeYieldContext, value.NodeSpan(), "a bare value does not produce a branch result; write yield before the value")
		case *syntax.CallExpr:
			if action := a.resolvedActions[value]; isVoidValue(a.exprTypes[value]) && (action == nil || action.AppleIdentifier != "is.workflow.actions.output" && action.AppleIdentifier != "is.workflow.actions.exit") {
				a.flowDiagnostic(false, CodeYieldContext, value.NodeSpan(), "a Void action has no branch result; use yield with a value")
			}
		}
	})
}
