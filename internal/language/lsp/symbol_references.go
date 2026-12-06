package lsp

// handleSymbolReferences is a versioned read-only extension. Its explicit
// coverage and immutable document snapshots let native consumers navigate exact
// source locations without claiming a workspace-wide reverse-import search.
func (s *Server) handleSymbolReferences(msg *rpcMessage) {
	var p struct {
		TextDocument *struct {
			URI     *string `json:"uri"`
			Version *int32  `json:"version"`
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
		p.TextDocument.Version == nil || p.Position == nil || p.Position.Line == nil ||
		p.Position.Character == nil || p.Context == nil || p.Context.IncludeDeclaration == nil {
		s.sendError(msg.ID, -32602, "Invalid params")
		return
	}
	var uri, version = *p.TextDocument.URI, int(*p.TextDocument.Version)
	var position, ok = s.position(msg, uri, int(*p.Position.Line), int(*p.Position.Character))
	if !ok {
		return
	}
	if position.LSPLine() != int(*p.Position.Line) || position.LSPCharacterColumn() != int(*p.Position.Character) {
		s.sendError(msg.ID, -32602, "Invalid document or position")
		return
	}
	var result, err = s.svc.FindSymbolReferences(uri, version, position.Line, position.Column, *p.Context.IncludeDeclaration)
	if err != nil {
		s.sendError(msg.ID, -32803, err.Error())
		return
	}
	var locations = make([]map[string]any, len(result.Locations))
	for i, location := range result.Locations {
		locations[i] = map[string]any{"uri": location.URI, "range": wireRange(location.Span),
			"name": location.Name, "declaration": location.Declaration}
	}
	var documents = make([]map[string]any, len(result.Documents))
	for i, document := range result.Documents {
		documents[i] = map[string]any{"uri": document.URI, "version": document.Version,
			"text": document.Text, "sha256": document.SHA256}
	}
	s.sendResponse(msg.ID, map[string]any{
		"textDocument": map[string]any{"uri": result.URI, "version": result.Version},
		"coverage":     result.Coverage, "locations": locations, "documents": documents,
	})
}
