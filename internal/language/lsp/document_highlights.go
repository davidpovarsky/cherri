package lsp

// handleDocumentHighlights exposes the existing semantic reference index through
// the standard single-document navigation request. It grants no edit authority
// and does not extend the authorized import closure or search other importers.
func (s *Server) handleDocumentHighlights(msg *rpcMessage) {
	var p struct {
		TextDocument *struct {
			URI *string `json:"uri"`
		} `json:"textDocument"`
		Position *struct {
			Line      *int32 `json:"line"`
			Character *int32 `json:"character"`
		} `json:"position"`
	}
	if !s.decodeParams(msg, &p) {
		return
	}
	if p.TextDocument == nil || p.TextDocument.URI == nil || *p.TextDocument.URI == "" ||
		p.Position == nil || p.Position.Line == nil || p.Position.Character == nil {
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
	// LSP character offsets beyond a line normalize to its logical end. An
	// upward conversion above rejects a split surrogate instead of moving it.
	character = position.LSPCharacterColumn()
	// Keep UTF-16 validation and reference collection in the same source lock.
	// The server processes document notifications and requests in wire order.
	result, err := s.svc.FindSymbolReferencesUTF16(uri, s.svc.DocumentVersion(uri), line, character, true)
	if err != nil {
		// Incomplete analysis and positions without a proven authored symbol
		// have no highlight. Existing diagnostics are published independently.
		s.sendResponse(msg.ID, nil)
		return
	}
	highlights := make([]map[string]any, 0, len(result.Locations))
	for _, location := range result.Locations {
		if location.URI == uri {
			// The shared index does not distinguish reads from writes. Omit
			// kind to retain the protocol's generic Text default.
			highlights = append(highlights, map[string]any{"range": wireRange(location.Span)})
		}
	}
	s.sendResponse(msg.ID, highlights)
}
