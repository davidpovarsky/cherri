package main

// Adjust the local match only. Never relax the shared declaration.
func matchImportedArguments(name string, params map[string]any, match *actionDefinition) {
	switch name {
	case "runSelf":
		// runSelf() emits the flat flag. The nested descriptor needs nil.
		if workflow, ok := params["WFWorkflow"].(map[string]any); ok && workflow["isSelf"] == true && params["WFInput"] == nil {
			match.decomp = func(*ShortcutAction) []string { return []string{"nil"} }
		}
	case "openBook", "playAudiobook":
		// Older Books shortcuts stored just a target. This spelling now selects specific.
		if _, present := params["mode"]; !present && params["target"] != nil &&
			len(match.parameters) == 2 && match.parameters[0].key == "target" && match.parameters[1].key == "mode" {
			match.parameters = match.parameters[:1]
		}
	}
}

// An attachment-free token is literal text even if its spelling is a
// valid identifier. Reuse ordinary argument quoting for just this shape.
func semanticPlainTextArgument(raw any) any {
	token, _ := raw.(map[string]any)
	if len(token) != 2 || token["WFSerializationType"] != "WFTextTokenString" {
		return raw
	}
	value, _ := token["Value"].(map[string]any)
	if text, ok := value["string"].(string); ok && len(value) == 1 {
		return text
	}
	return raw
}

// An imported native operand proves its attachment shape, not a scalar result
// type. Retain that explicit boundary through the existing native reference
// renderer so ordinary authored scalar checks remain strict.
func (ctx *semanticImportContext) preserveNativeOperandReference(value any, pair semanticExprPair) semanticExprPair {
	attachment, ok := value.(map[string]any)
	if !ok {
		return pair
	}
	if attachment["WFSerializationType"] == "WFTextTokenAttachment" {
		attachment, ok = attachment["Value"].(map[string]any)
		if !ok {
			return pair
		}
	}
	if reference, ok := ctx.renderSymbolicRawRefPair(attachment, false); ok {
		pair = reference
	}
	return pair
}
