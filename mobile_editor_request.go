package main

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/protocol"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/service"
)

type mobileEditorDocumentID struct {
	URI     string `json:"uri"`
	Version int    `json:"version"`
	SHA256  string `json:"sha256"`
}

type mobileEditorRequest struct {
	Method       *string `json:"method"`
	TextDocument *struct {
		URI     *string `json:"uri"`
		Version *int32  `json:"version"`
		SHA256  *string `json:"sha256"`
	} `json:"textDocument"`
	Position *struct {
		Line      *int32 `json:"line"`
		Character *int32 `json:"character"`
	} `json:"position"`
	NewName *string `json:"newName,omitempty"`
}

type mobileEditorSymbol struct {
	URI          string                       `json:"uri"`
	Name         string                       `json:"name"`
	DeclaredName string                       `json:"declaredName"`
	Kind         string                       `json:"kind"`
	Range        protocol.Range               `json:"range"`
	Declaration  *protocol.DefinitionResponse `json:"declaration,omitempty"`
	RenameMethod string                       `json:"renameMethod,omitempty"`
	Reason       string                       `json:"reason,omitempty"`
}

type mobileEditorDocumentEdit struct {
	TextDocument mobileEditorDocumentID  `json:"textDocument"`
	Source       string                  `json:"source"`
	SHA256       string                  `json:"sha256"`
	Edits        []protocol.TextEditItem `json:"edits"`
}

type mobileEditorResponse struct {
	OK            bool                            `json:"ok"`
	Error         string                          `json:"error,omitempty"`
	ErrorCode     string                          `json:"errorCode,omitempty"`
	Method        string                          `json:"method,omitempty"`
	TextDocument  *mobileEditorDocumentID         `json:"textDocument,omitempty"`
	Documents     []mobileReferenceSnapshot       `json:"documents"`
	Completion    *protocol.CompleteResponse      `json:"completion,omitempty"`
	Hover         *protocol.HoverResponse         `json:"hover,omitempty"`
	Definition    *protocol.DefinitionResponse    `json:"definition,omitempty"`
	SignatureHelp *protocol.SignatureHelpResponse `json:"signatureHelp,omitempty"`
	Symbol        *mobileEditorSymbol             `json:"symbol,omitempty"`
	DocumentEdits []mobileEditorDocumentEdit      `json:"documentEdits,omitempty"`
}

// editorRequestForMobile is the exact CherriEditorRequest response producer.
// It has no source/root/overlay parameter: the existing versioned analyze and
// close lifecycle owns documents. A query cannot silently replace their bytes.
func editorRequestForMobile(requestJSON string) mobileEditorResponse {
	reject := func(code, message string) mobileEditorResponse {
		return mobileEditorResponse{ErrorCode: code, Error: message, Documents: []mobileReferenceSnapshot{}}
	}
	var request mobileEditorRequest
	decoder := json.NewDecoder(strings.NewReader(requestJSON))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return reject("INVALID_EDITOR_REQUEST", "invalid editor request JSON")
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return reject("INVALID_EDITOR_REQUEST", "editor request must contain one JSON object")
	}
	if request.Method == nil || request.TextDocument == nil || request.TextDocument.URI == nil ||
		*request.TextDocument.URI == "" || request.TextDocument.Version == nil || request.TextDocument.SHA256 == nil ||
		request.Position == nil || request.Position.Line == nil || request.Position.Character == nil {
		return reject("INVALID_EDITOR_REQUEST", "editor request requires method, uri, version, sha256 and position")
	}
	rename := *request.Method == "rename" || *request.Method == "renameTypeSymbol" || *request.Method == "renameModuleAlias" || *request.Method == "renameEnumMember"
	if rename != (request.NewName != nil) {
		return reject("INVALID_EDITOR_REQUEST", "newName is required only for explicit rename operations")
	}
	query := service.EditorRequest{
		Method: *request.Method, URI: *request.TextDocument.URI, Version: int(*request.TextDocument.Version),
		SHA256: *request.TextDocument.SHA256, Line: int(*request.Position.Line), Character: int(*request.Position.Character),
	}
	if request.NewName != nil {
		query.NewName = *request.NewName
	}
	result, err := sharedMobileService().EditorRequestUTF16(query)
	if err != nil {
		return reject("EDITOR_REQUEST_REJECTED", err.Error())
	}
	response := mobileEditorResponse{
		OK: true, Method: result.Method,
		TextDocument: &mobileEditorDocumentID{URI: result.URI, Version: result.Version, SHA256: result.SHA256},
		Documents:    make([]mobileReferenceSnapshot, 0, len(result.Documents)),
	}
	for _, document := range result.Documents {
		response.Documents = append(response.Documents, mobileReferenceSnapshot{
			URI: document.URI, Version: document.Version, Text: document.Text, SHA256: document.SHA256,
		})
	}
	switch result.Method {
	case "completion":
		items := make([]protocol.CompletionItem, 0, len(result.Completion))
		for _, item := range result.Completion {
			wire := protocol.CompletionItem{Label: item.Label, Kind: int(item.Kind), Detail: item.Detail,
				Documentation: item.Documentation, InsertText: item.InsertText}
			if item.TextEdit != nil {
				edit := protocol.ToTextEditItem(item.TextEdit.Span, item.TextEdit.NewText)
				wire.TextEdit = &edit
			}
			items = append(items, wire)
		}
		response.Completion = &protocol.CompleteResponse{URI: result.URI, Version: result.Version,
			LanguageVersion: schema.LanguageVersion, SchemaFingerprint: result.SchemaFingerprint, Items: items}
	case "hover":
		response.Hover = &protocol.HoverResponse{OK: result.Hover != nil}
		if result.Hover != nil {
			rng := protocol.ToTextEditItem(result.Hover.Span, "").Range
			response.Hover.Contents, response.Hover.Range = result.Hover.Contents, &rng
		}
	case "definition":
		response.Definition = &protocol.DefinitionResponse{OK: result.Definition != nil}
		if result.Definition != nil {
			rng := protocol.ToTextEditItem(result.Definition.Span, "").Range
			response.Definition.URI, response.Definition.Range = result.Definition.URI, &rng
		}
	case "signatureHelp":
		response.SignatureHelp = &protocol.SignatureHelpResponse{OK: result.SignatureHelp != nil}
		if result.SignatureHelp != nil {
			response.SignatureHelp.Label = result.SignatureHelp.Label
			response.SignatureHelp.Documentation = result.SignatureHelp.Documentation
			response.SignatureHelp.Parameters = append([]string{}, result.SignatureHelp.Parameters...)
			response.SignatureHelp.ActiveParameter = result.SignatureHelp.ActiveParameter
		}
	}
	if result.Symbol != nil {
		symbol := result.Symbol
		response.Symbol = &mobileEditorSymbol{URI: symbol.URI, Name: symbol.Name, DeclaredName: symbol.DeclaredName,
			Kind: symbol.Kind, Range: protocol.ToTextEditItem(symbol.Span, "").Range, RenameMethod: symbol.RenameMethod, Reason: symbol.Reason}
		if symbol.Declaration != nil {
			rng := protocol.ToTextEditItem(symbol.Declaration.Span, "").Range
			response.Symbol.Declaration = &protocol.DefinitionResponse{OK: true, URI: symbol.Declaration.URI, Range: &rng}
		}
	}
	for _, change := range result.DocumentEdits {
		edits := make([]protocol.TextEditItem, 0, len(change.Edits))
		for _, edit := range change.Edits {
			edits = append(edits, protocol.ToTextEditItem(edit.Span, edit.NewText))
		}
		response.DocumentEdits = append(response.DocumentEdits, mobileEditorDocumentEdit{
			TextDocument: mobileEditorDocumentID{URI: change.URI, Version: change.Version, SHA256: change.SourceSHA256},
			Source:       change.Source, SHA256: change.SHA256, Edits: edits,
		})
	}
	return response
}
