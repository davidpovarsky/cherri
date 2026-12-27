package syntax

import "strconv"

// MayCompleteNormally reports conservative structured control flow. Return
// exits the current invocation; yield does not. Loops may execute zero times,
// and an action is not assumed to abort merely because it can fail at runtime.
func MayCompleteNormally(statement Statement) bool {
	return CompletionFacts{}.MayContinue(statement)
}

// Required returns can use resolved call targets and immutable origins.
// Other consumers still need conservative paths for native value transport.
type CompletionFacts struct {
	Origins    map[Expression]Expression
	Terminates func(*CallExpr) bool
}

func (facts CompletionFacts) MayContinue(statement Statement) bool {
	switch node := statement.(type) {
	case *ReturnStmt:
		facts.expressionContinues(node.Value)
		return false
	case *BlockStmt:
		if node == nil {
			return true
		}
		for _, child := range node.Statements {
			if !facts.MayContinue(child) {
				return false
			}
		}
	case *ExprStmt:
		return facts.expressionContinues(node.Expr)
	case *BindingStmt:
		return facts.expressionContinues(node.Value)
	case *AssignStmt:
		return facts.expressionContinues(node.Value)
	case *YieldStmt:
		return facts.expressionContinues(node.Value)
	case *RepeatStmt:
		if !facts.expressionContinues(node.Count) {
			return false
		}
		count, _ := facts.Origins[node.Count].(*LiteralExpr)
		if count != nil && count.Type == TokenNumber {
			if n, err := strconv.ParseFloat(count.Value, 64); err == nil {
				if n <= 0 {
					return true
				}
				if n >= 1 {
					return facts.MayContinue(node.BodyBlock)
				}
			}
		}
		facts.MayContinue(node.BodyBlock)
	case *ForStmt:
		if !facts.expressionContinues(node.Iterable) {
			return false
		}
		if list, ok := facts.Origins[node.Iterable].(*ListExpr); ok {
			return len(list.Elements) == 0 || facts.MayContinue(node.BodyBlock)
		}
		facts.MayContinue(node.BodyBlock)
	case *IfStmt:
		if !facts.expressionContinues(node.Condition) {
			return false
		}
		then, other := facts.ReachableArms(node)
		// Visit both possible exits even when the first branch falls through.
		left := then && (node.Inline == CoalesceIf || facts.MayContinue(node.ThenBlock))
		right := other && facts.MayContinue(node.ElseBlock)
		return left || right
	case *MenuStmt:
		if !facts.expressionContinues(node.Prompt) {
			return false
		}
		if len(node.Cases) == 0 {
			return true
		}
		continues := false
		for _, item := range node.Cases {
			continues = facts.MayContinue(item.BodyBlock) || continues
		}
		return continues
	}
	return true
}

// Native exits can run while evaluating a binding, argument or other
// operand. Check only reachable operands, in their evaluation order.
func (facts CompletionFacts) expressionContinues(expr Expression) bool {
	if facts.Terminates == nil {
		return true
	}
	next := facts.expressionContinues
	switch e := expr.(type) {
	case Statement:
		return facts.MayContinue(e)
	case *CallExpr:
		if !next(e.PrimaryArg) {
			return false
		}
		for _, arg := range e.NamedArgs {
			if !next(arg.Value) {
				return false
			}
		}
		if e.Block != nil {
			// A callback may never run, but its exits still need checking.
			facts.MayContinue(e.Block.Body)
		}
		return !facts.Terminates(e)
	case *UnaryExpr:
		return next(e.Operand)
	case *BinaryExpr:
		if !next(e.Left) {
			return false
		}
		if e.Op == TokenAnd || e.Op == TokenOr {
			left, _ := facts.Origins[e.Left].(*LiteralExpr)
			if left == nil || left.Type != TokenTrue && left.Type != TokenFalse {
				next(e.Right)
				return true
			}
			if (left.Type == TokenTrue) == (e.Op == TokenOr) {
				return true
			}
		}
		return next(e.Right)
	case *FStringExpr:
		for _, part := range e.Parts {
			if part.IsExpr && !next(part.Expr) {
				return false
			}
		}
	case *MemberExpr:
		return next(e.Target)
	case *IndexExpr:
		return next(e.Target) && next(e.Index)
	case *ListExpr:
		for _, item := range e.Elements {
			if !next(item) {
				return false
			}
		}
	case *MapExpr:
		for _, entry := range e.Entries {
			if !next(entry.Key) || !next(entry.Value) {
				return false
			}
		}
	case *RecordExpr:
		for _, field := range e.Fields {
			if !next(field.Value) {
				return false
			}
		}
	}
	return true
}

// ReachableArms excludes only proven dead branches. Coalescing tests
// presence and emptiness, independent of Boolean truth.
func (facts CompletionFacts) ReachableArms(s *IfStmt) (then, other bool) {
	if condition, ok := facts.Origins[s.Condition].(*LiteralExpr); ok && s.Inline != CoalesceIf {
		return condition.Type != TokenFalse, condition.Type != TokenTrue
	}
	return true, true
}

// VisitResultArms follows the final producer of each normal path through
// branches and value loops. A nil result marks a missing producer.
func (facts CompletionFacts) VisitResultArms(control Statement, visit func(Node, Statement, bool)) {
	facts.visitResultArms(control, false, visit)
}

func (facts CompletionFacts) visitResultArms(control Statement, inLoop bool, visit func(Node, Statement, bool)) {
	walk := func(stmt Statement) { facts.visitResultArms(stmt, inLoop, visit) }
	switch s := control.(type) {
	case *IfStmt:
		then, other := facts.ReachableArms(s)
		if then {
			walk(s.ThenBlock)
		}
		if other {
			if s.ElseBlock == nil {
				visit(s, nil, inLoop)
			} else {
				walk(s.ElseBlock)
			}
		}
	case *RepeatStmt:
		facts.visitResultArms(s.BodyBlock, true, visit)
	case *ForStmt:
		facts.visitResultArms(s.BodyBlock, true, visit)
	case *MenuStmt:
		if len(s.Cases) == 0 {
			visit(s, nil, inLoop)
		}
		for _, item := range s.Cases {
			walk(item.BodyBlock)
		}
	case *BlockStmt:
		if !facts.MayContinue(s) {
			return
		}
		if len(s.Statements) == 0 {
			visit(s, nil, inLoop)
			return
		}
		last := s.Statements[len(s.Statements)-1]
		switch last.(type) {
		case *ExprStmt, *BindingStmt, *AssignStmt:
			visit(last, last, inLoop)
		case *IfStmt, *MenuStmt, *ForStmt, *RepeatStmt:
			walk(last)
		case *YieldStmt:
			return
		default:
			visit(last, nil, inLoop)
		}
	}
}
