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
	if program == nil || visit == nil {
		return
	}
	var statement func(Statement)
	var expression func(Expression, source.Span)
	var block = func(body *BlockStmt) {
		if body != nil {
			for _, child := range body.Statements {
				statement(child)
			}
		}
	}
	expression = func(value Expression, statementSpan source.Span) {
		switch value := value.(type) {
		case *CallExpr:
			if value != nil && value.Block == nil {
				visit(value, statementSpan)
			}
		case *IfStmt:
			statement(value)
		case *ForStmt:
			statement(value)
		case *RepeatStmt:
			statement(value)
		case *MenuStmt:
			statement(value)
		}
	}
	statement = func(value Statement) {
		switch value := value.(type) {
		case *ExprStmt:
			if value != nil {
				expression(value.Expr, value.Span)
			}
		case *BindingStmt:
			if value != nil {
				expression(value.Value, value.Span)
			}
		case *BlockStmt:
			block(value)
		case *IfStmt:
			if value != nil {
				block(value.ThenBlock)
				statement(value.ElseBlock)
			}
		case *ForStmt:
			if value != nil {
				block(value.BodyBlock)
			}
		case *RepeatStmt:
			if value != nil {
				block(value.BodyBlock)
			}
		case *MenuStmt:
			if value != nil {
				for _, menuCase := range value.Cases {
					block(menuCase.BodyBlock)
				}
			}
		}
	}
	for _, child := range program.Statements {
		statement(child)
	}
}
