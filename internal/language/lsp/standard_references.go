package lsp

// handleStandardReferences adapts the existing authorized-import-closure index
// to the standard read-only LSP request. It does not search reverse importers,
// unrelated workspace files or expand the versioned extension's authority.
func (s *Server) handleStandardReferences(msg *rpcMessage) {
	var p struct {
		TextDocument *struct {
			URI *string `json:"uri"`
		} `json:"textDocument"`
		Position *struct {
			Line      *int32 `json:"line"`
			Character *int32 `json:"character"`
		} `json:"position"`
		Context *struct {
			IncludeDeclaration *bool `json:"includeDeclaration"`
		} `json:"context"`
	}
	if !s.decodeParams(msg, &p) {
		return
	}
	if p.TextDocument == nil || p.TextDocument.URI == nil || *p.TextDocument.URI == "" ||
		p.Position == nil || p.Position.Line == nil || p.Position.Character == nil ||
		p.Context == nil || p.Context.IncludeDeclaration == nil {
		s.sendError(msg.ID, -32602, "Invalid params")
		return
	}
	uri, line, character := *p.TextDocument.URI, int(*p.Position.Line), int(*p.Position.Character)
	position, ok := s.position(msg, uri, line, character)
	if !ok {
		return
	}
	if position.LSPLine() != line || position.LSPCharacterColumn() > character {
		s.sendError(msg.ID, -32602, "Invalid document or position")
		return
	}
	// Standard LSP positions beyond the logical line end clamp down. A split
	// surrogate would move up and is rejected above. The strict versioned
	// extension and source-edit operations keep their existing validation.
	character = position.LSPCharacterColumn()
	// Server.Run processes notifications and requests in wire order. The shared
	// service validates this current version and gathers its immutable sources
	// under the same lock, retaining the existing authorized closure.
	result, err := s.svc.FindSymbolReferencesUTF16(uri, s.svc.DocumentVersion(uri),
		line, character, *p.Context.IncludeDeclaration)
	if err != nil {
		// No proven authored symbol or incomplete analysis grants no locations.
		// Existing diagnostics are published independently.
		s.sendResponse(msg.ID, nil)
		return
	}
	locations := make([]map[string]any, 0, len(result.Locations))
	for _, location := range result.Locations {
		locations = append(locations, map[string]any{
			"uri": location.URI, "range": wireRange(location.Span),
		})
	}
	s.sendResponse(msg.ID, locations)
}
