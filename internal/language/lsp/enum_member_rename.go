package lsp

// handleEnumMemberRename is an explicit opt-in extension. The standard Rename
// method and initialize capabilities keep their original behavior. The client
// must apply these edits only to the returned URI and captured document version.
func (s *Server) handleEnumMemberRename(msg *rpcMessage) {
	var p struct {
		TextDocument *struct {
			URI     *string `json:"uri"`
			Version *int32  `json:"version"`
		} `json:"textDocument"`
		Position *struct {
			Line      *int32 `json:"line"`
			Character *int32 `json:"character"`
		} `json:"position"`
		NewName *string `json:"newName"`
	}
	// Pointer fields distinguish missing/null values from the valid zero-based
	// position and version zero. LSP integer fields are signed 32-bit integers.
	if !s.decodeParams(msg, &p) {
		return
	}
	if p.TextDocument == nil || p.TextDocument.URI == nil || *p.TextDocument.URI == "" ||
		p.TextDocument.Version == nil || p.Position == nil || p.Position.Line == nil ||
		p.Position.Character == nil || p.NewName == nil {
		s.sendError(msg.ID, -32602, "Invalid params")
		return
	}
	uri, version := *p.TextDocument.URI, int(*p.TextDocument.Version)
	position, ok := s.position(msg, uri, int(*p.Position.Line), int(*p.Position.Character))
	if !ok {
		return
	}
	// The original adapter clamps out-of-range positions and advances over a
	// split surrogate. Refactoring must authenticate the exact requested boundary.
	if position.LSPLine() != int(*p.Position.Line) || position.LSPCharacterColumn() != int(*p.Position.Character) {
		s.sendError(msg.ID, -32602, "Invalid document or position")
		return
	}
	// Run dispatches sequentially through its private Service. The existing API
	// additionally checks the captured version while holding the document lock.
	_, edits, err := s.svc.RenameEnumMember(uri, version, position.Line, position.Column, *p.NewName)
	if err != nil {
		// RequestFailed is appropriate for a valid but refused rename. Ordinary
		// stale requests are not the protocol's ContentModified error.
		s.sendError(msg.ID, -32803, err.Error())
		return
	}
	wireEdits := make([]map[string]any, len(edits))
	for i, edit := range edits {
		wireEdits[i] = map[string]any{"range": wireRange(edit.Span), "newText": edit.NewText}
	}
	// TextDocumentEdit carries a non-null version; no unversioned fallback and
	// no workspace/applyEdit request or document mutation is performed here.
	s.sendResponse(msg.ID, map[string]any{
		"textDocument": map[string]any{"uri": uri, "version": version},
		"edits":        wireEdits,
	})
}
