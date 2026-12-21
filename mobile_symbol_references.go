package main

import (
	"encoding/json"

	"github.com/electrikmilk/cherri/internal/language/protocol"
)

type mobileReferenceDocumentID struct {
	URI     string `json:"uri"`
	Version int    `json:"version"`
}
type mobileReferenceSnapshot struct {
	URI     string `json:"uri"`
	Version *int   `json:"version"`
	Text    string `json:"text"`
	SHA256  string `json:"sha256"`
}
type mobileReferenceLocation struct {
	URI         string         `json:"uri"`
	Range       protocol.Range `json:"range"`
	Name        string         `json:"name"`
	Declaration bool           `json:"declaration"`
}
type mobileReferencesResponse struct {
	OK           bool                       `json:"ok"`
	Error        string                     `json:"error,omitempty"`
	TextDocument *mobileReferenceDocumentID `json:"textDocument,omitempty"`
	Coverage     string                     `json:"coverage,omitempty"`
	Documents    []mobileReferenceSnapshot  `json:"documents"`
	Locations    []mobileReferenceLocation  `json:"locations"`
}

// findReferencesForMobile is the actual response producer for CherriFindReferences.
// CherriAnalyzeVersioned establishes the entry and any authorized source overlays
// in the original shared service. This read-only request cannot open a path or
// update a document. Coordinates match LSP: zero-based line and UTF-16 character.
func findReferencesForMobile(requestJSON string) mobileReferencesResponse {
	var request struct {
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
	if err := json.Unmarshal([]byte(requestJSON), &request); err != nil {
		return mobileReferencesResponse{Error: "invalid references request JSON"}
	}
	if request.TextDocument == nil || request.TextDocument.URI == nil || *request.TextDocument.URI == "" ||
		request.TextDocument.Version == nil || request.Position == nil || request.Position.Line == nil ||
		request.Position.Character == nil || request.Context == nil || request.Context.IncludeDeclaration == nil {
		return mobileReferencesResponse{Error: "references require uri, version, position and includeDeclaration"}
	}
	var result, err = sharedMobileService().FindSymbolReferencesUTF16(*request.TextDocument.URI,
		int(*request.TextDocument.Version), int(*request.Position.Line), int(*request.Position.Character),
		*request.Context.IncludeDeclaration)
	if err != nil {
		return mobileReferencesResponse{Error: err.Error()}
	}
	var response = mobileReferencesResponse{OK: true,
		TextDocument: &mobileReferenceDocumentID{result.URI, result.Version},
		Coverage:     result.Coverage, Documents: make([]mobileReferenceSnapshot, 0, len(result.Documents)),
		Locations: make([]mobileReferenceLocation, 0, len(result.Locations))}
	for _, document := range result.Documents {
		response.Documents = append(response.Documents, mobileReferenceSnapshot{document.URI, document.Version, document.Text, document.SHA256})
	}
	for _, location := range result.Locations {
		response.Locations = append(response.Locations, mobileReferenceLocation{
			URI: location.URI, Name: location.Name, Declaration: location.Declaration,
			Range: protocol.Range{
				Start: protocol.Position{Line: location.Span.Start.LSPLine(), Character: location.Span.Start.LSPCharacterColumn()},
				End:   protocol.Position{Line: location.Span.End.LSPLine(), Character: location.Span.End.LSPCharacterColumn()},
			},
		})
	}
	return response
}

// closeEditorDocumentForMobile releases exactly one previously opened URI.
// The caller owns per-window document lifetime; closing another document must
// not discard unrelated windows or grant a replacement source any authority.
func closeEditorDocumentForMobile(uri string) {
	if uri == "" {
		return
	}
	sharedMobileService().CloseDocument(uri)
}
