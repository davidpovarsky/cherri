package syntax

import "github.com/electrikmilk/cherri/internal/language/source"

// VisitNestedVisualSourceCalls visits direct authored call statements and
// binding values, including control bodies. It never follows call arguments,
// callback blocks, function declarations, copy bodies or imported documents.
// Callers retain the original node identity and enforce their document boundary.
func VisitNestedVisualSourceCalls(program *Program, visit func(*CallExpr)) {
	if visit != nil {
		VisitNestedVisualSourceStatements(program, func(call *CallExpr, _ source.Span) { visit(call) })
	}
}

// VisitNestedVisualSourceStatements reports the original containing statement
// alongside the same calls. This is source metadata only; traversal is unchanged.
func VisitNestedVisualSourceStatements(program *Program, visit func(*CallExpr, source.Span)) {
	visitNestedVisualSourceRegions(program, visit, nil)
}

// VisitNestedVisualSourceControls shares the original direct-statement walk.
// Function/copy/callback bodies and control expressions inside call arguments
// remain excluded, including control nodes manufactured after this capture.
func VisitNestedVisualSourceControls(program *Program, visit func(Expression, Statement)) {
	visitNestedVisualSourceRegions(program, nil, visit)
}

func visitNestedVisualSourceRegions(program *Program, visitCall func(*CallExpr, source.Span), visitControl func(Expression, Statement)) {
	if program == nil || (visitCall == nil && visitControl == nil) {
		return
	}
	var statement func(Statement)
	var expression func(Expression, Statement)
	var control func(Expression, Statement)
	var block = func(body *BlockStmt) {
		if body != nil {
			for _, child := range body.Statements {
				statement(child)
			}
		}
	}
	control = func(value Expression, owner Statement) {
		switch value := value.(type) {
		case *IfStmt:
			if value != nil {
				if visitControl != nil {
					visitControl(value, owner)
				}
				block(value.ThenBlock)
				statement(value.ElseBlock)
			}
		case *ForStmt:
			if value != nil {
				if visitControl != nil {
					visitControl(value, owner)
				}
				block(value.BodyBlock)
			}
		case *RepeatStmt:
			if value != nil {
				if visitControl != nil {
					visitControl(value, owner)
				}
				block(value.BodyBlock)
			}
		case *MenuStmt:
			if value != nil {
				if visitControl != nil {
					visitControl(value, owner)
				}
				for _, menuCase := range value.Cases {
					block(menuCase.BodyBlock)
				}
			}
		}
	}
	expression = func(value Expression, owner Statement) {
		switch value := value.(type) {
		case *CallExpr:
			if value != nil && value.Block == nil && visitCall != nil {
				visitCall(value, owner.NodeSpan())
			}
		case *IfStmt, *ForStmt, *RepeatStmt, *MenuStmt:
			control(value, owner)
		}
	}
	statement = func(value Statement) {
		switch value := value.(type) {
		case *ExprStmt:
			if value != nil {
				expression(value.Expr, value)
			}
		case *BindingStmt:
			if value != nil {
				expression(value.Value, value)
			}
		case *BlockStmt:
			block(value)
		case *IfStmt:
			if value != nil {
				control(value, value)
			}
		case *ForStmt:
			if value != nil {
				control(value, value)
			}
		case *RepeatStmt:
			if value != nil {
				control(value, value)
			}
		case *MenuStmt:
			if value != nil {
				control(value, value)
			}
		}
	}
	for _, child := range program.Statements {
		statement(child)
	}
}
