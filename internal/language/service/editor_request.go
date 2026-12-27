package service

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/workspace"
)

// EditorRequest identifies an already-open source snapshot. It grants no root,
// overlay, document, filesystem or mutation authority.
type EditorRequest struct {
	Method    string
	URI       string
	Version   int
	SHA256    string
	Line      int
	Character int
	NewName   string
}

// EditorSymbol is derived from the original authenticated reference identities.
// RenameMethod is empty for imported declarations and unsupported symbol kinds.
type EditorSymbol struct {
	URI          string
	Name         string
	DeclaredName string
	Kind         string
	Span         source.Span
	Declaration  *DefinitionResult
	RenameMethod string
	Reason       string
}

type EditorDocumentEdit struct {
	URI          string
	Version      int
	SourceSHA256 string
	Source       string
	SHA256       string
	Edits        []TextEdit
}

// EditorResult owns copies of original source snapshots. An edit is a proposal;
// the host must recheck the URI, version and source hash before applying it.
type EditorResult struct {
	Method            string
	URI               string
	Version           int
	SHA256            string
	SchemaFingerprint string
	Documents         []ReferenceDocument
	Completion        []CompletionItem
	Hover             *HoverResult
	Definition        *DefinitionResult
	SignatureHelp     *SignatureHelpResult
	Symbol            *EditorSymbol
	DocumentEdits     []EditorDocumentEdit
}

func editorSourceHash(text string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(text)))
}

// EditorRequestUTF16 performs the existing operation under one source lock.
// Existing public APIs keep their original document/rune semantics. This API
// requires exact zero-based UTF-16 coordinates and never opens or edits a file.
func (s *Service) EditorRequestUTF16(request EditorRequest) (EditorResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var result EditorResult
	current := s.documents[request.URI]
	if request.URI == "" || current == nil || current.File == nil || current.Program == nil && current.one == nil ||
		current.URI != request.URI || current.File.URI != request.URI ||
		current.File.ID != source.DocumentID(request.URI) {
		return result, fmt.Errorf("editor request requires the exact current open document URI")
	}
	if request.Version < 0 || current.Version != request.Version || current.File.Version != request.Version {
		return result, fmt.Errorf("editor request document version is stale")
	}
	if request.SHA256 != editorSourceHash(current.File.Content) {
		return result, fmt.Errorf("editor request source hash is stale")
	}
	if !utf8.ValidString(current.File.Content) || request.Line < 0 || request.Character < 0 {
		return result, fmt.Errorf("invalid UTF-16 editor position")
	}
	position := current.File.PositionFromLSP(request.Line, request.Character)
	if position.LSPLine() != request.Line || position.LSPCharacterColumn() != request.Character {
		return result, fmt.Errorf("invalid UTF-16 editor position")
	}
	result = EditorResult{
		Method: request.Method, URI: request.URI, Version: request.Version, SHA256: request.SHA256,
		SchemaFingerprint: s.registry.Fingerprint(), Documents: []ReferenceDocument{},
		Completion: []CompletionItem{}, DocumentEdits: []EditorDocumentEdit{},
	}

	var doc *DocumentState
	var updated string
	var edits []TextEdit
	var err error
	if current.one != nil {
		switch request.Method {
		case "completion", "hover", "definition", "signatureHelp", "rename":
		default:
			return result, fmt.Errorf("unsupported One editor method %q", request.Method)
		}
	}
	switch request.Method {
	case "renameEnumMember":
		updated, edits, err = s.renameEnumMemberLocked(request.URI, request.Version,
			position.Line, position.Column, request.NewName, &doc)
	case "renameTypeSymbol":
		updated, edits, err = s.renameTypeSymbolLocked(request.URI, request.Version,
			position.Line, position.Column, request.NewName, &doc)
	case "renameModuleAlias":
		updated, edits, err = s.renameModuleAliasLocked(request.URI, request.Version,
			position.Line, position.Column, request.NewName, &doc)
	case "renameCapability":
		var index *referenceIndex
		index, err = s.referenceSnapshotLocked(request.URI, request.Version, current.File.Content)
		if err == nil {
			err = index.build()
		}
		if err == nil {
			doc = index.sources[0].DocumentState
			result.Symbol, err = editorRenameCapability(index, request.URI, position.ByteOffset)
		}
	case "completion", "hover", "definition", "signatureHelp", "rename":
		doc = s.editorDocumentLocked(request.URI)
		if doc == nil || doc.File == nil {
			return EditorResult{}, fmt.Errorf("editor document is unavailable")
		}
		for _, diagnostic := range doc.ModuleDiagnostics {
			if diagnostic.Severity == analysis.SeverityError {
				return EditorResult{}, fmt.Errorf("editor request cannot resolve dependencies: %s", diagnostic.Message)
			}
		}
		switch request.Method {
		case "completion":
			result.Completion = s.completeDocument(doc, position.Line, position.Column)
		case "hover":
			result.Hover = s.hoverDocument(doc, position.Line, position.Column)
		case "definition":
			result.Definition = s.definitionLocationDocument(doc, request.URI, position.Line, position.Column)
		case "signatureHelp":
			result.SignatureHelp = s.signatureHelpDocument(doc, position.Line, position.Column)
		case "rename":
			updated, edits, err = renameDocument(doc, request.URI, position.Line, position.Column, request.NewName)
		}
	default:
		return EditorResult{}, fmt.Errorf("unsupported editor method %q", request.Method)
	}
	if err != nil {
		return EditorResult{}, err
	}
	if doc == nil || doc.File == nil || doc.File.Content != current.File.Content ||
		doc.URI != request.URI || doc.Version != request.Version {
		return EditorResult{}, fmt.Errorf("editor operation did not retain the requested source snapshot")
	}
	result.Documents, err = s.editorDocumentsLocked(doc)
	if err != nil {
		return EditorResult{}, err
	}

	validated := map[source.Span]bool{}
	for _, item := range result.Completion {
		if item.TextEdit != nil && !validated[item.TextEdit.Span] {
			validated[item.TextEdit.Span] = true
			if err := editorValidateSpan(result.Documents, request.URI, item.TextEdit.Span); err != nil {
				return EditorResult{}, err
			}
		}
	}
	if result.Hover != nil {
		if err := editorValidateSpan(result.Documents, request.URI, result.Hover.Span); err != nil {
			return EditorResult{}, err
		}
	}
	if result.Definition != nil {
		if err := editorValidateSpan(result.Documents, result.Definition.URI, result.Definition.Span); err != nil {
			return EditorResult{}, err
		}
	}
	if result.Symbol != nil {
		if err := editorValidateSpan(result.Documents, result.Symbol.URI, result.Symbol.Span); err != nil {
			return EditorResult{}, err
		}
		if declaration := result.Symbol.Declaration; declaration != nil {
			if err := editorValidateSpan(result.Documents, declaration.URI, declaration.Span); err != nil {
				return EditorResult{}, err
			}
		}
	}
	if request.Method == "rename" || request.Method == "renameTypeSymbol" || request.Method == "renameModuleAlias" || request.Method == "renameEnumMember" {
		if err := editorValidateEdits(result.Documents, request.URI, current.File.Content, updated, edits); err != nil {
			return EditorResult{}, err
		}
		result.DocumentEdits = []EditorDocumentEdit{{
			URI: request.URI, Version: request.Version, SourceSHA256: request.SHA256,
			Source: updated, SHA256: editorSourceHash(updated), Edits: append([]TextEdit{}, edits...),
		}}
	}
	return result, nil
}

// Capture only original source supplied by the authorized resolver. Built-in or
// migrated synthetic files are never presented as observed original documents.
// Operations with a destination/edit must rejoin one of these snapshots.
func (s *Service) editorDocumentsLocked(doc *DocumentState) ([]ReferenceDocument, error) {
	var documents []ReferenceDocument
	seen := make(map[string]bool)
	add := func(uri, text string) error {
		if seen[uri] {
			return fmt.Errorf("ambiguous editor source URI")
		}
		seen[uri] = true
		snapshot := ReferenceDocument{URI: uri, Text: text, SHA256: editorSourceHash(text)}
		if open := s.documents[uri]; open != nil && open.File != nil && open.File.Content == text {
			version := open.Version
			snapshot.Version = &version
		}
		documents = append(documents, snapshot)
		return nil
	}
	if err := add(doc.URI, doc.File.Content); err != nil {
		return nil, err
	}
	if doc.one != nil {
		p := doc.one.facts().program
		for _, m := range p.Modules {
			if m != p.Root && m.Tree.File.ID != doc.File.ID {
				if err := add(oneURI(m.Tree.File), m.Tree.File.Content); err != nil {
					return nil, err
				}
			}
		}
	}
	if doc.ModuleGraph != nil {
		entry, local := workspace.FilePath(doc.URI)
		for _, module := range doc.ModuleGraph.Modules {
			if module == doc.ModuleGraph.Root || !referenceOriginalModule(module) {
				continue
			}
			if !local {
				return nil, fmt.Errorf("editor dependency has no authorized local import root")
			}
			path := filepath.Join(filepath.Dir(entry), filepath.FromSlash(module.Path))
			uri := (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String()
			if module.SourceHash != editorSourceHash(module.File.Content) {
				return nil, fmt.Errorf("editor dependency source hash is not original")
			}
			if err := add(uri, module.File.Content); err != nil {
				return nil, err
			}
		}
	}
	sort.Slice(documents, func(i, j int) bool { return documents[i].URI < documents[j].URI })
	return documents, nil
}

func editorValidateSpan(documents []ReferenceDocument, uri string, span source.Span) error {
	for _, document := range documents {
		if document.URI != uri {
			continue
		}
		if span.Document != source.DocumentID(uri) || span.Start.ByteOffset < 0 ||
			span.End.ByteOffset < span.Start.ByteOffset || span.End.ByteOffset > len(document.Text) {
			return fmt.Errorf("editor result has an unauthenticated source range")
		}
		file := source.NewFile(source.DocumentID(uri), uri, 0, document.Text)
		if file.PositionFromByteOffset(span.Start.ByteOffset) != span.Start ||
			file.PositionFromByteOffset(span.End.ByteOffset) != span.End {
			return fmt.Errorf("editor result range does not match original UTF-16 source")
		}
		return nil
	}
	return fmt.Errorf("editor result targets a document outside the authorized original snapshots")
}

func editorValidateEdits(documents []ReferenceDocument, uri, original, proposed string, edits []TextEdit) error {
	if !utf8.ValidString(proposed) {
		return fmt.Errorf("editor proposal is not UTF-8")
	}
	previousEnd := 0
	for _, edit := range edits {
		if err := editorValidateSpan(documents, uri, edit.Span); err != nil {
			return err
		}
		if edit.Span.Start.ByteOffset < previousEnd || !utf8.ValidString(edit.NewText) {
			return fmt.Errorf("editor edits overlap or contain invalid text")
		}
		previousEnd = edit.Span.End.ByteOffset
	}
	updated := original
	for index := len(edits) - 1; index >= 0; index-- {
		edit := edits[index]
		updated = updated[:edit.Span.Start.ByteOffset] + edit.NewText + updated[edit.Span.End.ByteOffset:]
	}
	if updated != proposed {
		return fmt.Errorf("editor edits do not reproduce the exact proposed source")
	}
	return nil
}

func editorRenameCapability(index *referenceIndex, uri string, offset int) (*EditorSymbol, error) {
	var selected *referenceSymbol
	var location SymbolReference
	for _, occurrence := range index.occurrences {
		if occurrence.location.URI != uri || !enumEditorContains(occurrence.location.Span, offset) {
			continue
		}
		if selected != nil && selected != occurrence.symbol {
			return nil, fmt.Errorf("ambiguous original symbol at editor position")
		}
		selected, location = occurrence.symbol, occurrence.location
	}
	if selected == nil {
		return nil, nil
	}
	result := &EditorSymbol{URI: uri, Name: location.Name, DeclaredName: selected.name,
		Kind: "symbol", Span: location.Span}
	owner := selected.owner
	for _, local := range owner.scopes {
		if local.declSpan != selected.span || index.locals[owner][local.declSpan] != selected {
			continue
		}
		result.Kind = "variable"
		if local.parameter {
			result.Kind = "parameter"
		}
		if local.isFunc {
			result.Kind = "function"
		}
		result.RenameMethod = "rename"
	}
	for declaration, symbol := range index.declarations {
		if symbol != selected {
			continue
		}
		switch declaration.(type) {
		case *syntax.FunctionDecl:
			result.Kind = "function"
		case *syntax.TypeDecl:
			result.Kind, result.RenameMethod = "type", "renameTypeSymbol"
		case *syntax.EnumDecl:
			result.Kind, result.RenameMethod = "enum", "renameTypeSymbol"
		case *syntax.ActionDecl:
			result.Kind, result.RenameMethod = "action", ""
		}
	}
	for _, symbol := range index.imports[owner] {
		if symbol == selected {
			result.Kind, result.RenameMethod = "moduleAlias", "renameModuleAlias"
		}
	}
	for _, members := range index.members {
		for _, symbol := range members {
			if symbol == selected {
				result.Kind, result.RenameMethod = "enumMember", "renameEnumMember"
			}
		}
	}
	// Imported declarations remain read-only. The caller may navigate to their
	// own original document and then issue a new versioned request there.
	if owner.URI != uri {
		result.RenameMethod = ""
		result.Reason = "declaration belongs to another document"
	} else if result.RenameMethod == "" {
		result.Reason = "original service has no rename operation for this symbol kind"
	}
	span := selected.span
	if span.Start.ByteOffset >= 0 && span.End.ByteOffset <= len(owner.File.Content) &&
		span.Start.ByteOffset < span.End.ByteOffset &&
		owner.File.Content[span.Start.ByteOffset:span.End.ByteOffset] == selected.name {
		span.Document = source.DocumentID(owner.URI)
		result.Declaration = &DefinitionResult{URI: owner.URI, Span: span}
	}
	// Names in a parameter label may intentionally omit the declaration's
	// leading underscore. The occurrence spelling remains exact in Name.
	result.Name = strings.Clone(result.Name)
	return result, nil
}
