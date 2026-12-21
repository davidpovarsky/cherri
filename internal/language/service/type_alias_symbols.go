package service

import (
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/modules"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
	"github.com/electrikmilk/cherri/internal/language/workspace"
)

// Existing service ordinals remain stable. This is a type suggestion, never a
// value/variable candidate. The LSP adapter maps it to its own Class wire kind.
const CompletionKindType CompletionItemKind = CompletionKindSnippet + 1

type typeAliasTarget struct {
	declaration *syntax.TypeDecl
	module      *modules.Module
	file        *source.File
	name        string
	resolved    types.Type
	span        source.Span
}

// Only original analyzed annotation nodes from this document can establish a
// type position. A colon in a named call or Dictionary is not such a position.
func typeAliasAnnotationAt(doc *DocumentState, annotations map[syntax.TypeAnnotation]types.Type, offset int) *syntax.NamedTypeAnnotation {
	if doc == nil || doc.Analyzer == nil || doc.File == nil {
		return nil
	}
	var found *syntax.NamedTypeAnnotation
	for annotation := range annotations {
		named, ok := annotation.(*syntax.NamedTypeAnnotation)
		if !ok || named.Span.Document != doc.File.ID ||
			offset < named.Span.Start.ByteOffset || offset > named.Span.End.ByteOffset {
			continue
		}
		if !moduleTypePosition(doc, named.Span.Start.ByteOffset) &&
			!(named.Span.Start.ByteOffset == named.Span.End.ByteOffset &&
				named.Span.End.ByteOffset == len(doc.File.Content) &&
				typeAliasOriginalAnnotation(doc, named)) {
			continue
		}
		if found == nil || named.Span.End.ByteOffset-named.Span.Start.ByteOffset <
			found.Span.End.ByteOffset-found.Span.Start.ByteOffset {
			found = named
		}
	}
	return found
}

// Type aliases have the original compiler's static type namespace. A value
// parameter called "kit" does not change the meaning of a kit.Label annotation.
// The graph has already passed the original resolver, including import-alias
// uniqueness and access checks. Imports are direct, never namespace re-exports.
func typeAliasImportedModule(doc *DocumentState, alias string) *modules.Module {
	if doc == nil || doc.ModuleGraph == nil || doc.ModuleGraph.Root == nil {
		return nil
	}
	var found *modules.Module
	for declaration, module := range doc.ModuleGraph.Root.Imports {
		if declaration.Alias != alias {
			continue
		}
		if found != nil {
			return nil
		}
		found = module
	}
	if found == nil || found.Program == nil || found.File == nil ||
		found.Builtin != "" || strings.HasPrefix(found.Key, "builtin:") ||
		strings.HasPrefix(found.Key, "builtin-action:") {
		return nil
	}
	return found
}

func completeAliasType(value types.Type) bool {
	if value == nil || value.Kind() == types.KindUnknown {
		return false
	}
	switch value := value.(type) {
	case types.OptionalType:
		return completeAliasType(value.Inner)
	case types.ListType:
		return completeAliasType(value.Element)
	case types.MapType:
		return completeAliasType(value.Key) && completeAliasType(value.Value)
	case types.RecordType:
		for _, field := range value.Fields {
			if !completeAliasType(field.Type) {
				return false
			}
		}
	case types.UnionType:
		for _, member := range value.Members {
			if !completeAliasType(member) {
				return false
			}
		}
	}
	return true
}

// Read the type already resolved by the defining analyzer. Do not parse an
// alias's spelling, resolve it again in the caller, or mutate analyzer caches.
func typeAliasInProgram(doc *DocumentState, annotations map[syntax.TypeAnnotation]types.Type, namespace, name string) *typeAliasTarget {
	if doc == nil || doc.Program == nil || doc.File == nil || doc.Analyzer == nil {
		return nil
	}
	program, file := doc.Program, doc.File
	var module *modules.Module
	label := name
	if namespace != "" {
		module = typeAliasImportedModule(doc, namespace)
		if module == nil {
			return nil
		}
		program, file, label = module.Program, module.File, namespace+"."+name
	}
	var declaration *syntax.TypeDecl
	for _, candidate := range program.Declarations {
		alias, ok := candidate.(*syntax.TypeDecl)
		if !ok || alias.Name != name {
			continue
		}
		if declaration != nil {
			return nil
		}
		declaration = alias
	}
	if declaration == nil {
		return nil
	}
	value, found := annotations[declaration.TypeExpr]
	if !found || !completeAliasType(value) {
		return nil
	}
	return &typeAliasTarget{declaration: declaration, module: module,
		file: file, name: label, resolved: value}
}

func typeAliasAt(doc *DocumentState, line, column int) *typeAliasTarget {
	if !validDocumentPosition(doc, line, column) || doc.Analyzer == nil {
		return nil
	}
	offset := byteOffsetAtLineCol(doc.File, line, column)
	annotations := doc.Analyzer.TypeAnnotations()
	if annotation := typeAliasAnnotationAt(doc, annotations, offset); annotation != nil {
		span, found := enumEditorSuffixSpan(doc.File, annotation.Span, annotation.Name)
		if !found || !enumEditorContains(span, offset) || !syntax.IsIdentifier(annotation.Name) {
			return nil
		}
		target := typeAliasInProgram(doc, annotations, annotation.Namespace, annotation.Name)
		if target == nil {
			return nil
		}
		value := annotations[annotation]
		if value == nil || !value.Equals(target.resolved) {
			return nil
		}
		target.span = span
		return target
	}
	// A declaration's own name is outside its RHS annotation. It still owns
	// an exact original source token and the already resolved declaration.
	for _, declaration := range doc.Program.Declarations {
		alias, ok := declaration.(*syntax.TypeDecl)
		if !ok {
			continue
		}
		span, found := enumEditorNameSpan(doc.File, alias.Span, alias.Name)
		if !found || !enumEditorContains(span, offset) {
			continue
		}
		target := typeAliasInProgram(doc, annotations, "", alias.Name)
		if target != nil && target.declaration == alias {
			target.span = span
			return target
		}
	}
	return nil
}

func typeAliasHover(doc *DocumentState, line, column int) *HoverResult {
	target := typeAliasAt(doc, line, column)
	if target == nil {
		return nil
	}
	label := fmt.Sprintf("type %s = %s", target.name, target.resolved.Name())
	return &HoverResult{Contents: fmt.Sprintf("\x60\x60\x60cherri\n%s\n\x60\x60\x60", label), Span: target.span}
}

func typeAliasDefinition(doc *DocumentState, line, column int) (*DefinitionResult, bool) {
	target := typeAliasAt(doc, line, column)
	if target == nil {
		return nil, false
	}
	destination := doc.URI
	if module := target.module; module != nil {
		if module.Migrated || module.Builtin != "" || strings.HasPrefix(module.Key, "builtin:") ||
			strings.HasPrefix(module.Key, "builtin-action:") || !filepath.IsLocal(module.Path) {
			return nil, true
		}
		entry, local := workspace.FilePath(doc.URI)
		if !local {
			return nil, true
		}
		path := filepath.Join(filepath.Dir(entry), filepath.FromSlash(module.Path))
		destination = (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String()
	}
	span, found := enumEditorNameSpan(target.file, target.declaration.Span, target.declaration.Name)
	if !found {
		return nil, true
	}
	span.Document = source.DocumentID(destination)
	return &DefinitionResult{URI: destination, Span: span}, true
}

// Completion recovery is limited to a real original annotation. In particular,
// a missing type creates an Unknown annotation at the next token; only its
// starting boundary is editable, never the following value after '=' or ':'.
func typeAliasCompletionContext(doc *DocumentState, annotations map[syntax.TypeAnnotation]types.Type, line, column int) (*syntax.NamedTypeAnnotation, []syntax.Token, int, bool) {
	if !validDocumentPosition(doc, line, column) || doc.Analyzer == nil {
		return nil, nil, 0, false
	}
	offset := byteOffsetAtLineCol(doc.File, line, column)
	annotation := typeAliasAnnotationAt(doc, annotations, offset)
	if annotation == nil {
		return nil, nil, offset, false
	}
	tokens, _ := enumCompletionTokens(doc.File, offset)
	if len(tokens) == 0 {
		return nil, nil, offset, false
	}
	last := tokens[len(tokens)-1]
	if last.Span.End.ByteOffset > offset ||
		strings.Trim(doc.File.Content[last.Span.End.ByteOffset:offset], " \t") != "" {
		return nil, nil, offset, false
	}
	if annotation.Namespace != "" {
		dot := len(tokens) - 1
		if tokens[dot].Type == syntax.TokenIdent {
			dot--
		}
		if dot < 1 || tokens[dot].Type != syntax.TokenDot || tokens[dot-1].Type != syntax.TokenIdent ||
			tokens[dot-1].Text != annotation.Namespace ||
			tokens[dot-1].Span.Start.ByteOffset != annotation.Span.Start.ByteOffset ||
			dot >= 2 && tokens[dot-2].Type == syntax.TokenDot {
			return nil, nil, offset, false
		}
		return annotation, tokens, offset, true
	}
	if last.Type == syntax.TokenIdent &&
		last.Span.Start.ByteOffset == annotation.Span.Start.ByteOffset {
		return annotation, tokens, offset, true
	}
	if offset == annotation.Span.Start.ByteOffset && annotation.Name == "Unknown" {
		switch last.Type {
		case syntax.TokenColon, syntax.TokenAssign, syntax.TokenLess, syntax.TokenComma, syntax.TokenPipe, syntax.TokenArrow:
			return annotation, tokens, offset, true
		}
	}
	return nil, nil, offset, false
}

func (s *Service) typeAliasCompletions(doc *DocumentState, line, column int) ([]CompletionItem, bool) {
	if doc == nil || doc.Analyzer == nil {
		return nil, false
	}
	annotations := doc.Analyzer.TypeAnnotations()
	annotation, tokens, offset, context := typeAliasCompletionContext(doc, annotations, line, column)
	if !context {
		return nil, false
	}
	program := doc.Program
	if annotation.Namespace != "" {
		module := typeAliasImportedModule(doc, annotation.Namespace)
		if module == nil {
			return nil, true
		}
		program = module.Program
	}
	replacement := enumEditorReplacement(doc.File, tokens, offset)
	var items []CompletionItem
	for _, declaration := range program.Declarations {
		alias, ok := declaration.(*syntax.TypeDecl)
		if !ok {
			continue
		}
		target := typeAliasInProgram(doc, annotations, annotation.Namespace, alias.Name)
		if target == nil {
			continue
		}
		items = append(items, CompletionItem{Label: alias.Name, Kind: CompletionKindType,
			Detail:     fmt.Sprintf("type %s = %s", target.name, target.resolved.Name()),
			InsertText: alias.Name, TextEdit: &TextEdit{Span: replacement, NewText: alias.Name}})
	}
	// Retain the existing qualified enum contribution. It already excludes
	// callable/value suggestions at the same original type annotation.
	if annotation.Namespace != "" {
		enums := s.moduleEnumCompletions(doc, line, column)
		if enums.namespace {
			items = append(items, enums.items...)
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Label < items[j].Label })
	return items, true
}

// A recovered missing type at EOF has a zero-width span. Admit that boundary
// only when the same original parser node belongs to an authored type slot.
// Named arguments and value expressions cannot establish this identity.
func typeAliasOriginalAnnotation(doc *DocumentState, target syntax.TypeAnnotation) bool {
	if doc.Program == nil {
		return false
	}
	var annotation func(syntax.TypeAnnotation) bool
	annotation = func(value syntax.TypeAnnotation) bool {
		if value == nil {
			return false
		}
		if value == target {
			return true
		}
		switch value := value.(type) {
		case *syntax.OptionalTypeAnnotation:
			return annotation(value.Inner)
		case *syntax.GenericTypeAnnotation:
			for _, child := range value.TypeArgs {
				if annotation(child) {
					return true
				}
			}
		case *syntax.UnionTypeAnnotation:
			for _, child := range value.Members {
				if annotation(child) {
					return true
				}
			}
		case *syntax.RecordTypeAnnotation:
			for _, field := range value.Fields {
				if annotation(field.TypeExpr) {
					return true
				}
			}
		}
		return false
	}
	var statement func(syntax.Statement) bool
	var expression func(syntax.Expression) bool
	expression = func(value syntax.Expression) bool {
		if value == nil {
			return false
		}
		switch value := value.(type) {
		case *syntax.IfStmt:
			return statement(value)
		case *syntax.ForStmt:
			return statement(value)
		case *syntax.RepeatStmt:
			return statement(value)
		case *syntax.MenuStmt:
			return statement(value)
		case *syntax.CallExpr:
			if expression(value.PrimaryArg) {
				return true
			}
			for _, arg := range value.NamedArgs {
				if expression(arg.Value) {
					return true
				}
			}
			return value.Block != nil && statement(value.Block.Body)
		case *syntax.ListExpr:
			for _, item := range value.Elements {
				if expression(item) {
					return true
				}
			}
		case *syntax.MapExpr:
			for _, item := range value.Entries {
				if expression(item.Key) || expression(item.Value) {
					return true
				}
			}
		case *syntax.RecordExpr:
			for _, item := range value.Fields {
				if expression(item.Value) {
					return true
				}
			}
		case *syntax.UnaryExpr:
			return expression(value.Operand)
		case *syntax.BinaryExpr:
			return expression(value.Left) || expression(value.Right)
		case *syntax.FStringExpr:
			for _, part := range value.Parts {
				if part.IsExpr && expression(part.Expr) {
					return true
				}
			}
		}
		return false
	}
	statement = func(value syntax.Statement) bool {
		if value == nil {
			return false
		}
		switch value := value.(type) {
		case *syntax.BindingStmt:
			return annotation(value.TypeExpr) || expression(value.Value)
		case *syntax.AssignStmt:
			return expression(value.Value)
		case *syntax.ExprStmt:
			return expression(value.Expr)
		case *syntax.ReturnStmt:
			return expression(value.Value)
		case *syntax.YieldStmt:
			return expression(value.Value)
		case *syntax.BlockStmt:
			if value == nil {
				return false
			}
			for _, child := range value.Statements {
				if statement(child) {
					return true
				}
			}
		case *syntax.IfStmt:
			return expression(value.Condition) || statement(value.ThenBlock) || statement(value.ElseBlock)
		case *syntax.ForStmt:
			return expression(value.Iterable) || statement(value.BodyBlock)
		case *syntax.RepeatStmt:
			return expression(value.Count) || statement(value.BodyBlock)
		case *syntax.MenuStmt:
			if expression(value.Prompt) {
				return true
			}
			for _, item := range value.Cases {
				if statement(item.BodyBlock) {
					return true
				}
			}
		}
		return false
	}
	for _, declaration := range doc.Program.Declarations {
		switch declaration := declaration.(type) {
		case *syntax.TypeDecl:
			if annotation(declaration.TypeExpr) {
				return true
			}
		case *syntax.FunctionDecl:
			if annotation(declaration.ReturnType) {
				return true
			}
			for _, parameter := range declaration.Parameters {
				if annotation(parameter.TypeExpr) || expression(parameter.DefaultExpr) {
					return true
				}
			}
			if statement(declaration.Body) {
				return true
			}
		case *syntax.ActionDecl:
			if annotation(declaration.ReturnType) {
				return true
			}
			for _, parameter := range declaration.Parameters {
				if annotation(parameter.TypeExpr) || expression(parameter.DefaultExpr) {
					return true
				}
			}
		}
	}
	for _, child := range doc.Program.Statements {
		if statement(child) {
			return true
		}
	}
	return false
}
