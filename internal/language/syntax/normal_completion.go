package syntax

// MayCompleteNormally reports conservative structured control flow. Return
// exits the current invocation; yield does not. Loops may execute zero times,
// and an action is not assumed to abort merely because it can fail at runtime.
func MayCompleteNormally(statement Statement) bool {
	switch node := statement.(type) {
	case *ReturnStmt:
		return false
	case *BlockStmt:
		if node == nil {
			return true
		}
		for _, child := range node.Statements {
			if !MayCompleteNormally(child) {
				return false
			}
		}
	case *IfStmt:
		return MayCompleteNormally(node.ThenBlock) || node.ElseBlock == nil || MayCompleteNormally(node.ElseBlock)
	case *MenuStmt:
		if len(node.Cases) == 0 {
			return true
		}
		for _, item := range node.Cases {
			if MayCompleteNormally(item.BodyBlock) {
				return true
			}
		}
		return false
	}
	return true
}
