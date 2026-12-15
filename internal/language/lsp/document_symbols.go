package lsp

func (s *Server) handleDocumentSymbols(msg *rpcMessage) {
	var params struct {
		TextDocument *struct {
			URI *string `json:"uri"`
		} `json:"textDocument"`
	}
	if !s.decodeParams(msg, &params) {
		return
	}
	if params.TextDocument == nil || params.TextDocument.URI == nil || *params.TextDocument.URI == "" {
		s.sendError(msg.ID, -32602, "Invalid document")
		return
	}
	uri := *params.TextDocument.URI
	symbols, found := s.svc.DocumentSymbols(uri)
	if !found {
		s.sendError(msg.ID, -32602, "Document is not open")
		return
	}
	// A flat SymbolInformation result is supported without hierarchy negotiation.
	// Its exact name-token locations cannot be interpreted as edit permissions.
	result := make([]map[string]any, 0, len(symbols))
	for _, symbol := range symbols {
		result = append(result, map[string]any{
			"name": symbol.Name, "kind": symbol.Kind,
			"location": map[string]any{"uri": uri, "range": wireRange(symbol.Span)},
		})
	}
	s.sendResponse(msg.ID, result)
}
