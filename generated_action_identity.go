package main

import (
	"fmt"
	"maps"

	"github.com/google/uuid"
)

const generatedClipboardIdentifier = "is.workflow.actions.setclipboard"

// ensureGeneratedClipboardIdentity completes only a compiler-owned Copy to
// Clipboard action. Apple has persisted an identity for this input-passthrough
// action even when its result was unused. This is not a return-type inference.
// Exact native actions and imported envelopes must never call this helper.
func ensureGeneratedClipboardIdentity(identifier string, params map[string]any, nodeID string, prior []ShortcutAction) error {
	if identifier != generatedClipboardIdentifier {
		return nil
	}
	if _, present := params["UUID"]; present {
		// An explicit binding already owns the exact spelling and identity.
		return nil
	}
	if params == nil {
		return fmt.Errorf("E_GENERATED_ACTION_IDENTITY: clipboard parameters are absent")
	}
	if nodeID == "" {
		nodeID = nextGeneratedUUID("generated-clipboard-action")
	}
	id, err := uuid.Parse(nodeID)
	if len(nodeID) != 36 || err != nil || id == uuid.Nil || id.Variant() != uuid.RFC4122 {
		return fmt.Errorf("E_GENERATED_ACTION_IDENTITY: clipboard node is not a native UUID")
	}
	for _, action := range prior {
		existing, ok := action.WFWorkflowActionParameters["UUID"].(string)
		if !ok {
			continue
		}
		previous, parseError := uuid.Parse(existing)
		if parseError == nil && previous == id {
			return fmt.Errorf("E_GENERATED_ACTION_IDENTITY: clipboard identity already belongs to a preceding action")
		}
	}
	params["UUID"] = nodeID
	return nil
}

// EmitSourceDeclaredAction is selected explicitly by the source-declaration
// lowerer. It shares the existing raw-value encoder, but raw/native callers do
// not enter this method. In particular, source origin is never guessed from an
// Apple identifier inside EmitRawAction.
func (s *CanonicalBackendSession) EmitSourceDeclaredAction(appleIdentifier string, params map[string]any, nodeID, outputUUID, outputName, groupingID string) error {
	generated := maps.Clone(params)
	if generated == nil {
		generated = make(map[string]any)
	}
	if outputUUID != "" {
		generated["UUID"] = outputUUID
	}
	if err := ensureGeneratedClipboardIdentity(appleIdentifier, generated, nodeID, s.shortcut.WFWorkflowActions); err != nil {
		return err
	}
	_, err := s.emitRaw(appleIdentifier, generated, outputUUID, outputName, groupingID)
	return err
}
