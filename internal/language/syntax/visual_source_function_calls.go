package syntax

// VisitFunctionVisualSourceCalls visits the actual current Program declarations,
// never a resolved module, copied block, callback or expression's arguments.
// The declaration and call pointers are deliberately preserved for the compiler's
// pre-analysis ownership snapshot. Return calls are direct authored body values.
func VisitFunctionVisualSourceCalls(program *Program, visit func(*FunctionDecl, *CallExpr)) {
	if program == nil || visit == nil {
		return
	}
	for _, declaration := range program.Declarations {
		var function, ok = declaration.(*FunctionDecl)
		if !ok || function == nil || function.Body == nil {
			continue
		}
		var statement func(Statement)
		var expression func(Expression)
		var block = func(body *BlockStmt) {
			if body != nil {
				for _, child := range body.Statements {
					statement(child)
				}
			}
		}
		expression = func(value Expression) {
			switch value := value.(type) {
			case *CallExpr:
				if value != nil && value.Block == nil {
					visit(function, value)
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
					expression(value.Expr)
				}
			case *BindingStmt:
				if value != nil {
					expression(value.Value)
				}
			case *ReturnStmt:
				if value != nil {
					expression(value.Value)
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
		block(function.Body)
	}
}
