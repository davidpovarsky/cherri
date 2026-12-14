package main

// These are the fields consumed by the existing text-token decompiler. Extra
// native fields must remain opaque; recognizing the other fields does not make
// discarding an extension safe.
func textTokenStringHasUnknownFields(token map[string]any) bool {
	for key := range token {
		if key != "WFSerializationType" && key != "Value" {
			return true
		}
	}
	value, ok := token["Value"].(map[string]any)
	if !ok {
		return false
	}
	for key := range value {
		if key != "string" && key != "attachmentsByRange" {
			return true
		}
	}
	attachments, _ := value["attachmentsByRange"].(map[string]any)
	for _, raw := range attachments {
		attachment, _ := raw.(map[string]any)
		for key := range attachment {
			switch key {
			case "Type", "TriggerIdentifier", "VariableName", "OutputUUID", "OutputName", "Aggrandizements":
			default:
				return true
			}
		}
	}
	return false
}

// Call after the original semantic reference maps have been prepared. A raw
// carrier cannot keep its old OutputUUID safely if semantic emission regenerates
// the producer. Unknown fields may also contain opaque identities we must not
// attempt to recognize or rebind, so preserve their complete original workflow.
func semanticTextWorkflowNeedsPreservation(doc *NativeShortcutDocument) bool {
	previousActionIndex := actionIndex
	defer func() { actionIndex = previousActionIndex }()

	if semanticTextValueNeedsPreservation(doc.Header) {
		return true
	}
	for _, action := range doc.Actions {
		// The existing orphan/known-reference guards are relative to the
		// consuming action, just as they are during decompileActions.
		actionIndex = action.Index
		if semanticTextValueNeedsPreservation(action.RawAction) {
			return true
		}
	}
	return false
}

func semanticTextValueNeedsPreservation(raw any) bool {
	switch value := raw.(type) {
	case map[string]any:
		if value["WFSerializationType"] == "WFTextTokenString" {
			if textTokenStringHasUnknownFields(value) {
				return true
			}
			if hasUnrepresentableTextToken(value) && nativeValueContainsActionOutput(value) {
				return true
			}
		}
		for _, child := range value {
			if semanticTextValueNeedsPreservation(child) {
				return true
			}
		}
	case []any:
		for _, child := range value {
			if semanticTextValueNeedsPreservation(child) {
				return true
			}
		}
	}
	return false
}

func nativeValueContainsActionOutput(raw any) bool {
	switch value := raw.(type) {
	case map[string]any:
		if value["Type"] == "ActionOutput" {
			return true
		}
		for _, child := range value {
			if nativeValueContainsActionOutput(child) {
				return true
			}
		}
	case []any:
		for _, child := range value {
			if nativeValueContainsActionOutput(child) {
				return true
			}
		}
	}
	return false
}
