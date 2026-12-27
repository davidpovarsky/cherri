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
		if call, ok := node.Expr.(*CallExpr); ok && facts.Terminates != nil {
			return !facts.Terminates(call)
		}
	case *RepeatStmt:
		if count, ok := facts.Origins[node.Count].(*LiteralExpr); ok && count.Type == TokenNumber {
			if n, err := strconv.ParseFloat(count.Value, 64); err == nil && n >= 1 {
				return facts.MayContinue(node.BodyBlock)
			}
		}
	case *ForStmt:
		if list, ok := facts.Origins[node.Iterable].(*ListExpr); ok && len(list.Elements) > 0 {
			return facts.MayContinue(node.BodyBlock)
		}
	case *IfStmt:
		if condition, ok := facts.Origins[node.Condition].(*LiteralExpr); ok && node.Inline != CoalesceIf {
			switch condition.Type {
			case TokenTrue:
				return facts.MayContinue(node.ThenBlock)
			case TokenFalse:
				return facts.MayContinue(node.ElseBlock)
			}
		}
		return facts.MayContinue(node.ThenBlock) || node.ElseBlock == nil || facts.MayContinue(node.ElseBlock)
	case *MenuStmt:
		if len(node.Cases) == 0 {
			return true
		}
		for _, item := range node.Cases {
			if facts.MayContinue(item.BodyBlock) {
				return true
			}
		}
		return false
	}
	return true
}

// VisitResultArms follows only the final control of each normal branch.
// A nil result represents a missing arm or a block with no result.
func VisitResultArms(control Statement, visit func(Node, *ExprStmt)) {
	switch s := control.(type) {
	case *IfStmt:
		VisitResultArms(s.ThenBlock, visit)
		if s.ElseBlock == nil {
			if condition, ok := s.Condition.(*LiteralExpr); !ok || condition.Type != TokenTrue {
				visit(s, nil)
			}
		} else {
			VisitResultArms(s.ElseBlock, visit)
		}
	case *MenuStmt:
		if len(s.Cases) == 0 {
			visit(s, nil)
		}
		for _, item := range s.Cases {
			VisitResultArms(item.BodyBlock, visit)
		}
	case *BlockStmt:
		if !MayCompleteNormally(s) {
			return
		}
		if len(s.Statements) > 0 {
			last := s.Statements[len(s.Statements)-1]
			switch end := last.(type) {
			case *ExprStmt:
				visit(end, end)
			case *IfStmt, *MenuStmt:
				VisitResultArms(last, visit)
			case *YieldStmt, *ForStmt, *RepeatStmt:
				return
			default:
				visit(last, nil)
			}
		} else {
			visit(s, nil)
		}
	}
}
