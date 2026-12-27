package service

import (
	"reflect"
	"sort"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// DocumentSymbolKind uses the original LSP SymbolKind set (1...18), which is
// supported even when a client does not declare an extended kind value set.
type DocumentSymbolKind int

const (
	DocumentSymbolFile      DocumentSymbolKind = 1
	DocumentSymbolModule    DocumentSymbolKind = 2
	DocumentSymbolNamespace DocumentSymbolKind = 3
	DocumentSymbolType      DocumentSymbolKind = 5
	DocumentSymbolEnum      DocumentSymbolKind = 10
	DocumentSymbolFunction  DocumentSymbolKind = 12
	DocumentSymbolVariable  DocumentSymbolKind = 13
	DocumentSymbolConstant  DocumentSymbolKind = 14
)

// DocumentSymbol is a locally authored declaration, with an exact original
// name-token span. It carries navigation information, never edit authority.
type DocumentSymbol struct {
	Name string
	Kind DocumentSymbolKind
	Span source.Span
}

// DocumentSymbols captures one open document without resolving imports. Parsing
// its original text again avoids declarations synthesized by analyzer expansion,
// while using the same parser, lexer and lexical declaration collector.
func (s *Service) DocumentSymbols(uri string) ([]DocumentSymbol, bool) {
	s.mu.RLock()
	doc := s.documents[uri]
	if doc == nil || doc.File == nil || doc.URI != uri || doc.File.URI != uri ||
		doc.File.ID != source.DocumentID(uri) || doc.File.Version != doc.Version {
		s.mu.RUnlock()
		return nil, false
	}
	if doc.one != nil {
		s.mu.RUnlock()
		return doc.one.facts().symbols(), true
	}
	file := source.NewFile(doc.File.ID, uri, doc.Version, doc.File.Content)
	s.mu.RUnlock()

	parser := syntax.NewParser(file)
	program := parser.ParseProgram()
	if program == nil || len(parser.Errors()) != 0 {
		return nil, true
	}

	var tokens []syntax.Token
	byStart := make(map[int]int)
	lexer := syntax.NewLexer(file)
	for {
		token := lexer.NextToken()
		if token.Type == syntax.TokenEOF {
			break
		}
		byStart[token.Span.Start.ByteOffset] = len(tokens)
		tokens = append(tokens, token)
	}

	var symbols []DocumentSymbol
	seen := make(map[source.Span]bool)
	add := func(name string, kind DocumentSymbolKind, span source.Span) {
		index, found := byStart[span.Start.ByteOffset]
		if !found || span.Document != file.ID || strings.TrimSpace(name) == "" ||
			tokens[index].Span != span || tokens[index].Text != name ||
			tokens[index].Type == syntax.TokenNull || seen[span] {
			return
		}
		seen[span] = true
		symbols = append(symbols, DocumentSymbol{Name: name, Kind: kind, Span: span})
	}
	nameAfterKeyword := func(name string, kind DocumentSymbolKind, region source.Span) {
		index, found := byStart[region.Start.ByteOffset]
		if found && index+1 < len(tokens) && tokens[index+1].Span.End.ByteOffset <= region.End.ByteOffset {
			add(name, kind, tokens[index+1].Span)
		}
	}
	actionName := func(declaration *syntax.ActionDecl) {
		index, found := byStart[declaration.Span.Start.ByteOffset]
		if !found {
			return
		}
		// The parser permits an optional mac modifier and native identifier
		// before the name. The authored name immediately precedes its "(".
		for index++; index < len(tokens) && tokens[index].Span.Start.ByteOffset < declaration.Span.End.ByteOffset; index++ {
			if tokens[index].Type == syntax.TokenLParen {
				add(declaration.Name, DocumentSymbolFunction, tokens[index-1].Span)
				return
			}
		}
	}

	// Only actual declaration nodes add symbols. The walk sees the original AST,
	// including authored copy bodies, before any copy/paste or macro expansion.
	// Reference expressions, literal text, metadata and registry names add none.
	var copies []*syntax.CopyBlockStmt
	visited := make(map[uintptr]bool)
	var walk func(reflect.Value)
	walk = func(value reflect.Value) {
		if !value.IsValid() {
			return
		}
		if value.Kind() == reflect.Interface || value.Kind() == reflect.Pointer {
			if value.IsNil() {
				return
			}
			if value.Kind() == reflect.Pointer {
				if visited[value.Pointer()] {
					return
				}
				visited[value.Pointer()] = true
			}
		}
		if value.CanInterface() {
			switch node := value.Interface().(type) {
			case source.Span:
				return
			case *syntax.FunctionDecl:
				nameAfterKeyword(node.Name, DocumentSymbolFunction, node.Span)
			case *syntax.SetupDecl:
				nameAfterKeyword(node.Name, DocumentSymbolVariable, node.Span)
			case *syntax.BindingStmt:
				kind := DocumentSymbolConstant
				if node.Mutable {
					kind = DocumentSymbolVariable
				}
				nameAfterKeyword(node.Name, kind, node.Span)
			case *syntax.TypeDecl:
				// LSP has no TypeAlias kind. Class is a general display category;
				// it does not turn a Cherri alias into a class or new nominal type.
				nameAfterKeyword(node.Name, DocumentSymbolType, node.Span)
			case *syntax.EnumDecl:
				nameAfterKeyword(node.Name, DocumentSymbolEnum, node.Span)
			case syntax.EnumMember:
				add(node.Name, DocumentSymbolConstant, node.Span)
			case syntax.ParameterDecl:
				add(node.Name, DocumentSymbolVariable, node.Span)
			case *syntax.ActionDecl:
				actionName(node)
			case *syntax.ImportDecl:
				if span, explicit, err := moduleAliasImportSpan(file, node); err == nil && explicit {
					add(node.Alias, DocumentSymbolModule, span)
				}
			case *syntax.CopyBlockStmt:
				nameAfterKeyword(node.Name, DocumentSymbolNamespace, node.Span)
				copies = append(copies, node)
			case *syntax.ShortcutDecl:
				nameAfterKeyword(node.Name, DocumentSymbolFile, node.Span)
			}
		}
		switch value.Kind() {
		case reflect.Interface, reflect.Pointer:
			walk(value.Elem())
		case reflect.Struct:
			for index := 0; index < value.NumField(); index++ {
				walk(value.Field(index))
			}
		case reflect.Slice, reflect.Array:
			for index := 0; index < value.Len(); index++ {
				walk(value.Index(index))
			}
		}
	}
	walk(reflect.ValueOf(program))

	// Reuse the original collector for authored loop and block parameters. AST
	// declarations already classified above win by their exact token identity;
	// reference occurrences returned by the collector are never enumerated.
	addScopes := func(parsed *syntax.Program) {
		declarations, _ := collectScopesAndRefs(file, parsed)
		for _, declaration := range declarations {
			kind := DocumentSymbolVariable
			if declaration.isFunc {
				kind = DocumentSymbolFunction
			}
			add(declaration.name, kind, declaration.declSpan)
		}
	}
	addScopes(program)
	for _, copied := range copies {
		if copied.Body != nil {
			addScopes(&syntax.Program{Span: copied.Span, Statements: copied.Body.Statements})
		}
	}
	sort.Slice(symbols, func(i, j int) bool {
		return symbols[i].Span.Start.ByteOffset < symbols[j].Span.Start.ByteOffset
	})
	return symbols, true
}
