package service

import (
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/modules"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/workspace"
)

// Namespace completion owns the whole qualified member list. A contextual
// result replaces only the enum contribution, retaining the original parameter,
// variable and action suggestions from Complete.
type moduleEnumCompletionResult struct {
	items     []CompletionItem
	namespace bool
	context   bool
}

func sameEditorEnumDomain(left, right analysis.EnumDomainSnapshot) bool {
	if left.Declaration != nil || right.Declaration != nil {
		return left.Declaration != nil && left.Declaration == right.Declaration
	}
	return left.NativeName != "" && left.NativeName == right.NativeName
}

func importedEnumDomain(doc *DocumentState, alias, name string, offset int) (analysis.EnumDomainSnapshot, bool) {
	module, _ := importedModule(doc, alias, offset)
	if module == nil || module.Program == nil || doc.Analyzer == nil {
		return analysis.EnumDomainSnapshot{}, false
	}
	domain, found := doc.Analyzer.EnumDomainForName(alias + "." + name)
	if !found || domain.Declaration == nil {
		return analysis.EnumDomainSnapshot{}, false
	}
	count := 0
	for _, declaration := range module.Program.Declarations {
		if declaration, ok := declaration.(*syntax.EnumDecl); ok && declaration.Name == name {
			if declaration != domain.Declaration {
				return analysis.EnumDomainSnapshot{}, false
			}
			count++
		}
	}
	return domain, count == 1
}

func moduleEnumValuePrefix(tokens []syntax.Token) bool {
	if enumValuePrefix(tokens) {
		return true
	}
	return (len(tokens) == 4 || len(tokens) == 5) &&
		tokens[0].Type == syntax.TokenIdent && tokens[1].Type == syntax.TokenDot &&
		tokens[2].Type == syntax.TokenIdent && tokens[3].Type == syntax.TokenDot &&
		(len(tokens) == 4 || tokens[4].Type == syntax.TokenIdent)
}

// Resolve the active parameter with the original named/default argument parser.
// A qualified call cannot borrow an unqualified function or enum from the caller.
func (s *Service) moduleEnumExpectedDomain(doc *DocumentState, tokens []syntax.Token, context enumCallContext, offset int) (analysis.EnumDomainSnapshot, bool, bool) {
	var function *syntax.FunctionDecl
	actionName := context.name
	qualified := false
	if context.name != "" && len(context.arguments) != 0 {
		for index, token := range tokens {
			if token.Span != context.calleeSpan || token.Type != syntax.TokenIdent {
				continue
			}
			if index > 0 && tokens[index-1].Type == syntax.TokenDot {
				qualified = true
				if index < 2 || tokens[index-2].Type != syntax.TokenIdent ||
					index > 2 && tokens[index-3].Type == syntax.TokenDot {
					return analysis.EnumDomainSnapshot{}, false, true
				}
				alias := tokens[index-2]
				module, _ := importedModule(doc, alias.Text, alias.Span.Start.ByteOffset)
				if module == nil {
					return analysis.EnumDomainSnapshot{}, false, true
				}
				if target := importedFunction(doc, alias.Text, token.Text, alias.Span.Start.ByteOffset); target != nil {
					function = target.function
				} else if module.Program != nil {
					for _, declaration := range module.Program.Declarations {
						if fn, ok := declaration.(*syntax.FunctionDecl); ok && fn.Name == token.Text {
							return analysis.EnumDomainSnapshot{}, false, true
						}
					}
				}
				actionName = alias.Text + "." + token.Text
			} else {
				declarations, _ := collectScopesAndRefs(doc.File, doc.Program)
				if declaration := resolveDeclForRef(declarations, token.Text, token.Span.Start.ByteOffset); declaration != nil {
					function = authoredFunctionForDeclaration(doc, declaration)
					if function == nil {
						return analysis.EnumDomainSnapshot{}, false, false
					}
				}
			}
			break
		}
		var parameters []enumCompletionParameter
		primary := -1
		if function != nil {
			for _, parameter := range function.Parameters {
				parameters = append(parameters, enumCompletionParameter{name: parameter.Name, label: strings.TrimPrefix(parameter.Name, "_")})
			}
			if len(parameters) != 0 {
				primary = 0
			}
			index, value := activeCallParameter(parameters, primary, context)
			if index >= 0 && moduleEnumValuePrefix(value) {
				domain, found := doc.Analyzer.FunctionParameterEnumDomain(function, index)
				return domain, found, qualified
			}
			return analysis.EnumDomainSnapshot{}, false, qualified
		}
		if action, found := s.documentRegistry(doc).LookupAction(actionName); found {
			for index, parameter := range action.Parameters {
				parameters = append(parameters, enumCompletionParameter{name: parameter.ID, label: parameter.Label, domain: parameter.EnumName})
				if candidate, ok := action.PrimaryParameter(); ok && candidate == &action.Parameters[index] {
					primary = index
				}
			}
			index, value := activeCallParameter(parameters, primary, context)
			if index >= 0 && moduleEnumValuePrefix(value) {
				domain, found := doc.Analyzer.EnumDomainForName(parameters[index].domain)
				if found {
					return domain, true, qualified
				}
			}
		}
		if qualified {
			return analysis.EnumDomainSnapshot{}, false, true
		}
	}
	// Root analysis also retains imported expression contexts. Only an actual
	// current-document leaf can supply the cursor's binding/return context.
	var result analysis.EnumDomainSnapshot
	found := false
	width := len(doc.File.Content) + 1
	for expression, name := range doc.Analyzer.EnumContexts() {
		switch expression.(type) {
		case *syntax.EnumMemberExpr, *syntax.MemberExpr, *syntax.IdentExpr:
			span := expression.NodeSpan()
			if span.Document != doc.File.ID || offset < span.Start.ByteOffset ||
				span.End.ByteOffset-span.Start.ByteOffset >= width {
				continue
			}
			if offset > span.End.ByteOffset {
				// Parser recovery retains "alias.Enum" before an unfinished
				// final dot. Extend only through that actual adjacent token;
				// never borrow a context across another expression or line.
				if len(tokens) == 0 {
					continue
				}
				last := tokens[len(tokens)-1]
				if last.Type != syntax.TokenDot || last.Span.Start.ByteOffset < span.End.ByteOffset ||
					last.Span.End.ByteOffset > offset ||
					strings.Trim(doc.File.Content[span.End.ByteOffset:last.Span.Start.ByteOffset], " \t") != "" ||
					strings.Trim(doc.File.Content[last.Span.End.ByteOffset:offset], " \t") != "" {
					continue
				}
			}
			if domain, ok := doc.Analyzer.EnumDomainForName(name); ok {
				result, found, width = domain, true, span.End.ByteOffset-span.Start.ByteOffset
			}
		}
	}
	return result, found, false
}

func enumEditorReplacement(file *source.File, tokens []syntax.Token, offset int) source.Span {
	replacement := file.SpanForOffsets(offset, offset)
	if len(tokens) == 0 || tokens[len(tokens)-1].Type != syntax.TokenIdent {
		return replacement
	}
	start := tokens[len(tokens)-1].Span.Start.ByteOffset
	lexer := syntax.NewLexer(file)
	for {
		token := lexer.NextToken()
		if token.Type == syntax.TokenEOF || token.Span.Start.ByteOffset > start {
			return replacement
		}
		if token.Type == syntax.TokenIdent && token.Span.Start.ByteOffset == start {
			return token.Span
		}
	}
}

func enumEditorMembers(domain analysis.EnumDomainSnapshot, dotted bool, replacement source.Span) []CompletionItem {
	var items []CompletionItem
	for _, member := range domain.Members {
		insert := "." + member.Name
		if dotted {
			if !syntax.IsIdentifier(member.Name) {
				continue
			}
			insert = member.Name
		} else if !syntax.IsIdentifier(member.Name) {
			insert = strconv.Quote(member.WireValue)
		}
		items = append(items, CompletionItem{Label: member.Name, Kind: CompletionKindEnum,
			Detail: "enum " + domain.Name, InsertText: insert,
			TextEdit: &TextEdit{Span: replacement, NewText: insert}})
	}
	return items
}

func (s *Service) moduleEnumCompletions(doc *DocumentState, line, column int) moduleEnumCompletionResult {
	if !validDocumentPosition(doc, line, column) || doc.Analyzer == nil {
		return moduleEnumCompletionResult{}
	}
	offset := byteOffsetAtLineCol(doc.File, line, column)
	tokens, context := enumCompletionTokens(doc.File, offset)
	if len(tokens) == 0 {
		return moduleEnumCompletionResult{}
	}
	last := tokens[len(tokens)-1]
	if last.Span.End.ByteOffset > offset || strings.Trim(doc.File.Content[last.Span.End.ByteOffset:offset], " \t") != "" {
		return moduleEnumCompletionResult{}
	}
	expected, hasExpected, qualifiedCall := s.moduleEnumExpectedDomain(doc, tokens, context, offset)
	replacement := enumEditorReplacement(doc.File, tokens, offset)
	dot := len(tokens) - 1
	if tokens[dot].Type == syntax.TokenIdent {
		dot--
	}
	dotted := dot >= 0 && tokens[dot].Type == syntax.TokenDot
	if dotted && dot >= 1 && tokens[dot-1].Type == syntax.TokenIdent {
		if dot >= 3 && tokens[dot-2].Type == syntax.TokenDot && tokens[dot-3].Type == syntax.TokenIdent {
			if dot >= 4 && tokens[dot-4].Type == syntax.TokenDot {
				return moduleEnumCompletionResult{namespace: true}
			}
			alias, name := tokens[dot-3], tokens[dot-1]
			domain, found := importedEnumDomain(doc, alias.Text, name.Text, alias.Span.Start.ByteOffset)
			if !found || hasExpected && !sameEditorEnumDomain(domain, expected) {
				return moduleEnumCompletionResult{namespace: true}
			}
			return moduleEnumCompletionResult{items: enumEditorMembers(domain, true, replacement), namespace: true}
		}
		if dot >= 2 && tokens[dot-2].Type == syntax.TokenDot {
			return moduleEnumCompletionResult{}
		}
		alias := tokens[dot-1]
		module, imported := importedModule(doc, alias.Text, alias.Span.Start.ByteOffset)
		if !imported {
			return moduleEnumCompletionResult{}
		}
		if module == nil {
			return moduleEnumCompletionResult{namespace: true}
		}
		if module.Builtin != "" || module.Program == nil || module.File == nil {
			return moduleEnumCompletionResult{}
		}
		typePosition := moduleTypePosition(doc, alias.Span.Start.ByteOffset)
		var items []CompletionItem
		if !typePosition {
			items, _ = s.moduleCompletions(doc, line, column)
		}
		for _, declaration := range module.Program.Declarations {
			declaration, ok := declaration.(*syntax.EnumDecl)
			if !ok {
				continue
			}
			domain, found := importedEnumDomain(doc, alias.Text, declaration.Name, alias.Span.Start.ByteOffset)
			if !found || hasExpected && !sameEditorEnumDomain(domain, expected) {
				continue
			}
			items = append(items, CompletionItem{Label: declaration.Name, Kind: CompletionKindEnum,
				Detail: "enum " + alias.Text + "." + declaration.Name, InsertText: declaration.Name,
				TextEdit: &TextEdit{Span: replacement, NewText: declaration.Name}})
		}
		sort.SliceStable(items, func(i, j int) bool { return items[i].Label < items[j].Label })
		return moduleEnumCompletionResult{items: items, namespace: true}
	}
	if hasExpected && (expected.Imported || qualifiedCall) {
		return moduleEnumCompletionResult{items: enumEditorMembers(expected, dotted, replacement), context: true}
	}
	return moduleEnumCompletionResult{context: qualifiedCall}
}

type moduleEnumTarget struct {
	domain analysis.EnumDomainSnapshot
	module *modules.Module
	member *syntax.EnumMember
	span   source.Span
}

func enumDeclaringModule(doc *DocumentState, declaration *syntax.EnumDecl) *modules.Module {
	if doc.ModuleGraph == nil || declaration == nil {
		return nil
	}
	for _, module := range doc.ModuleGraph.Modules {
		if module.Program == nil || module.File == nil {
			continue
		}
		for _, candidate := range module.Program.Declarations {
			if candidate == declaration {
				return module
			}
		}
	}
	return nil
}

func enumEditorNameSpan(file *source.File, region source.Span, name string) (source.Span, bool) {
	lexer := syntax.NewLexer(file)
	for {
		token := lexer.NextToken()
		if token.Type == syntax.TokenEOF || token.Span.Start.ByteOffset >= region.End.ByteOffset {
			return source.Span{}, false
		}
		if token.Span.Start.ByteOffset >= region.Start.ByteOffset && token.Type == syntax.TokenIdent && token.Text == name {
			return token.Span, true
		}
	}
}

func enumEditorSuffixSpan(file *source.File, region source.Span, name string) (source.Span, bool) {
	end := region.End.ByteOffset
	start := end - len(name)
	if region.Document != file.ID || start < region.Start.ByteOffset || start < 0 ||
		end > len(file.Content) || file.Content[start:end] != name {
		return source.Span{}, false
	}
	return file.SpanForOffsets(start, end), true
}

func enumEditorContains(span source.Span, offset int) bool {
	return offset >= span.Start.ByteOffset && offset <= span.End.ByteOffset
}

// Navigation uses actual resolved expression identities or original authored
// type-annotation membership. Lexical text alone never establishes an export.
func moduleEnumAt(doc *DocumentState, line, column int) *moduleEnumTarget {
	if !validDocumentPosition(doc, line, column) || doc.Analyzer == nil {
		return nil
	}
	offset := byteOffsetAtLineCol(doc.File, line, column)
	for expression, wire := range doc.Analyzer.EnumValues() {
		span := expression.NodeSpan()
		if span.Document != doc.File.ID || !enumEditorContains(span, offset) {
			continue
		}
		var domain analysis.EnumDomainSnapshot
		var found bool
		var name string
		switch expression := expression.(type) {
		case *syntax.MemberExpr:
			alias, typeName, qualified := qualifiedModuleName(expression.Target)
			if !qualified {
				continue
			}
			domain, found = importedEnumDomain(doc, alias, typeName, span.Start.ByteOffset)
			if found {
				if typeSpan, ok := enumEditorSuffixSpan(doc.File, expression.Target.NodeSpan(), typeName); ok && enumEditorContains(typeSpan, offset) {
					return &moduleEnumTarget{domain: domain, module: enumDeclaringModule(doc, domain.Declaration), span: typeSpan}
				}
			}
			name = expression.Property
		case *syntax.EnumMemberExpr:
			if expression.TypeName != "" {
				continue
			}
			domain, found = doc.Analyzer.EnumDomainForName(doc.Analyzer.EnumContexts()[expression])
			name = expression.Member
		default:
			continue
		}
		if !found || !domain.Imported {
			continue
		}
		memberSpan, ok := enumEditorSuffixSpan(doc.File, span, name)
		if !ok || !enumEditorContains(memberSpan, offset) {
			continue
		}
		for _, member := range domain.Members {
			if member.Name != name || member.WireValue != wire {
				continue
			}
			target := &moduleEnumTarget{domain: domain, module: enumDeclaringModule(doc, domain.Declaration), span: memberSpan}
			if domain.Declaration != nil {
				for index := range domain.Declaration.Members {
					original := &domain.Declaration.Members[index]
					if original.Name == name && original.WireValue == wire {
						if target.member != nil {
							return nil
						}
						target.member = original
					}
				}
			} else {
				target.member = &syntax.EnumMember{Name: name, WireValue: wire}
			}
			return target
		}
	}
	if !moduleTypePosition(doc, offset) {
		return nil
	}
	lexer := syntax.NewLexer(doc.File)
	var preceding []syntax.Token
	for {
		token := lexer.NextToken()
		if token.Type == syntax.TokenEOF || token.Span.Start.ByteOffset > offset {
			return nil
		}
		if token.Type == syntax.TokenIdent && enumEditorContains(token.Span, offset) &&
			len(preceding) >= 2 && preceding[len(preceding)-1].Type == syntax.TokenDot &&
			preceding[len(preceding)-2].Type == syntax.TokenIdent {
			alias := preceding[len(preceding)-2]
			domain, found := importedEnumDomain(doc, alias.Text, token.Text, alias.Span.Start.ByteOffset)
			if found {
				return &moduleEnumTarget{domain: domain, module: enumDeclaringModule(doc, domain.Declaration), span: token.Span}
			}
			return nil
		}
		preceding = append(preceding, token)
	}
}

func moduleEnumHover(doc *DocumentState, line, column int) *HoverResult {
	target := moduleEnumAt(doc, line, column)
	if target == nil {
		return nil
	}
	label := "enum " + target.domain.Name
	if target.member != nil {
		label += "." + target.member.Name + " = " + strconv.Quote(target.member.WireValue)
	} else {
		var members []string
		for _, member := range target.domain.Members {
			members = append(members, member.Name+" = "+strconv.Quote(member.WireValue))
		}
		label += " { " + strings.Join(members, ", ") + " }"
	}
	return &HoverResult{Contents: fmt.Sprintf("\x60\x60\x60cherri\n%s\n\x60\x60\x60", label), Span: target.span}
}

func moduleEnumDefinition(doc *DocumentState, line, column int) (*DefinitionResult, bool) {
	target := moduleEnumAt(doc, line, column)
	if target == nil {
		return nil, false
	}
	module := target.module
	if module == nil || module.Migrated || module.Builtin != "" || strings.HasPrefix(module.Key, "builtin:") ||
		strings.HasPrefix(module.Key, "builtin-action:") || !filepath.IsLocal(module.Path) {
		return nil, true
	}
	entry, local := workspace.FilePath(doc.URI)
	if !local {
		return nil, true
	}
	region, name := target.domain.Declaration.Span, target.domain.Declaration.Name
	if target.member != nil {
		region, name = target.member.Span, target.member.Name
	}
	span, found := enumEditorNameSpan(module.File, region, name)
	if !found {
		return nil, true
	}
	path := filepath.Join(filepath.Dir(entry), filepath.FromSlash(module.Path))
	destination := (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String()
	span.Document = source.DocumentID(destination)
	return &DefinitionResult{URI: destination, Span: span}, true
}
