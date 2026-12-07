package service

import (
	"fmt"
	"reflect"
	"sort"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/modules"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

type typeRenameSnapshot struct {
	*DocumentState
	annotations  map[syntax.TypeAnnotation]bool
	resolved     map[syntax.TypeAnnotation]types.Type
	expressions  map[syntax.Expression]bool
	declarations []syntax.Declaration
}

type typeRenameOccurrence struct {
	declaration syntax.Declaration
	span        source.Span
}

// Capture original parser identities before analysis can expand copy/paste.
// This walks existing AST fields; no token or expression grammar is duplicated.
func typeRenameOriginalNodes(program *syntax.Program) (*typeRenameSnapshot, error) {
	var snapshot = &typeRenameSnapshot{
		annotations:  make(map[syntax.TypeAnnotation]bool),
		expressions:  make(map[syntax.Expression]bool),
		declarations: append([]syntax.Declaration(nil), program.Declarations...),
	}
	var visited = make(map[uintptr]bool)
	var walk func(reflect.Value, int) error
	walk = func(value reflect.Value, depth int) error {
		if !value.IsValid() || (value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface) && value.IsNil() {
			return nil
		}
		if depth > 256 {
			return fmt.Errorf("type rename AST exceeds the supported depth")
		}
		if value.CanInterface() {
			switch node := value.Interface().(type) {
			case source.Span:
				return nil
			case syntax.TypeAnnotation:
				snapshot.annotations[node] = true
			case syntax.Expression:
				snapshot.expressions[node] = true
			}
		}
		switch value.Kind() {
		case reflect.Interface:
			if !value.IsNil() {
				return walk(value.Elem(), depth+1)
			}
		case reflect.Pointer:
			if !value.IsNil() && !visited[value.Pointer()] {
				visited[value.Pointer()] = true
				return walk(value.Elem(), depth+1)
			}
		case reflect.Struct:
			for index := 0; index < value.NumField(); index++ {
				if err := walk(value.Field(index), depth+1); err != nil {
					return err
				}
			}
		case reflect.Slice, reflect.Array:
			for index := 0; index < value.Len(); index++ {
				if err := walk(value.Index(index), depth+1); err != nil {
					return err
				}
			}
		case reflect.Map:
			var iterator = value.MapRange()
			for iterator.Next() {
				if err := walk(iterator.Value(), depth+1); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(reflect.ValueOf(program), 0); err != nil {
		return nil, err
	}
	return snapshot, nil
}

// The caller holds the service lock. Use the original parser, analyzer and
// authorized dependency resolver, without replacing the open document.
func (s *Service) typeRenameSnapshotLocked(uri string, version int, text string) (*typeRenameSnapshot, error) {
	var file = source.NewFile(source.DocumentID(uri), uri, version, text)
	var parser = syntax.NewParser(file)
	var program = parser.ParseProgram()
	if len(parser.Errors()) != 0 {
		return nil, fmt.Errorf("type rename requires a complete parsed document")
	}
	var snapshot, err = typeRenameOriginalNodes(program)
	if err != nil {
		return nil, err
	}
	var analyzer = analysis.NewAnalyzer(s.registry)
	analyzer.EnableEditorContexts()
	snapshot.DocumentState = &DocumentState{URI: uri, Version: version, File: file, Program: program, Analyzer: analyzer}
	if modules.HasImports(program) {
		var graph, issue = s.resolveDocumentModulesLocked(uri, text, program)
		if issue != nil {
			return nil, fmt.Errorf("type rename cannot resolve dependencies: %s", issue.Message)
		}
		snapshot.ModuleGraph = graph
		analyzer.SetModuleGraph(graph)
	}
	analyzer.Analyze(program)
	snapshot.resolved = analyzer.TypeAnnotations()
	for _, diagnostic := range analyzer.Diagnostics() {
		if diagnostic.Severity == analysis.SeverityError {
			return nil, fmt.Errorf("type rename requires valid analysis: %s", diagnostic.Message)
		}
	}
	return snapshot, nil
}

func typeRenameName(declaration syntax.Declaration) string {
	switch declaration := declaration.(type) {
	case *syntax.TypeDecl:
		return declaration.Name
	case *syntax.EnumDecl:
		return declaration.Name
	}
	return ""
}

func typeRenameAnnotationDeclaration(snapshot *typeRenameSnapshot, annotation *syntax.NamedTypeAnnotation) syntax.Declaration {
	if target := typeAliasInProgram(snapshot.DocumentState, snapshot.resolved, annotation.Namespace, annotation.Name); target != nil {
		return target.declaration
	}
	if annotation.Namespace == "" {
		if _, primitive := types.ParseNamedType(annotation.Name); primitive {
			return nil
		}
	}
	var name = annotation.Name
	if annotation.Namespace != "" {
		name = annotation.Namespace + "." + name
	}
	var domain, found = snapshot.Analyzer.EnumDomainForName(name)
	if found && domain.Declaration != nil {
		return domain.Declaration
	}
	return nil
}

func typeRenameEnumName(expression syntax.Expression) (string, bool) {
	switch expression := expression.(type) {
	case *syntax.EnumMemberExpr:
		return expression.TypeName, expression.TypeName != ""
	case *syntax.MemberExpr:
		if target, ok := expression.Target.(*syntax.IdentExpr); ok {
			return target.Name, true
		}
		if alias, name, ok := qualifiedModuleName(expression.Target); ok {
			return alias + "." + name, true
		}
	}
	return "", false
}

func typeRenameOccurrences(snapshot *typeRenameSnapshot) ([]typeRenameOccurrence, error) {
	var occurrences []typeRenameOccurrence
	var local = make(map[syntax.Declaration]bool)
	var names = make(map[string]syntax.Declaration)
	for _, declaration := range snapshot.declarations {
		var name = typeRenameName(declaration)
		if name == "" {
			continue
		}
		if names[name] != nil {
			return nil, fmt.Errorf("ambiguous type declaration %q", name)
		}
		names[name], local[declaration] = declaration, true
		var span, found = enumEditorNameSpan(snapshot.File, declaration.NodeSpan(), name)
		if !found {
			return nil, fmt.Errorf("type declaration has no original name token")
		}
		occurrences = append(occurrences, typeRenameOccurrence{declaration, span})
	}
	var annotations = snapshot.resolved
	for annotation := range snapshot.annotations {
		var value, analyzed = annotations[annotation]
		if !analyzed || !completeAliasType(value) {
			return nil, fmt.Errorf("type rename requires every authored type annotation to be resolved")
		}
		var named, ok = annotation.(*syntax.NamedTypeAnnotation)
		if !ok {
			continue
		}
		var declaration = typeRenameAnnotationDeclaration(snapshot, named)
		if !local[declaration] {
			continue
		}
		var span, found = enumEditorSuffixSpan(snapshot.File, named.Span, named.Name)
		if !found {
			return nil, fmt.Errorf("type use has no original name token")
		}
		occurrences = append(occurrences, typeRenameOccurrence{declaration, span})
	}
	for expression := range snapshot.expressions {
		var name, qualified = typeRenameEnumName(expression)
		if !qualified {
			continue
		}
		var domain, found = snapshot.Analyzer.EnumDomainForName(name)
		if !found || !local[domain.Declaration] {
			continue
		}
		if _, analyzed := snapshot.Analyzer.ExprTypes()[expression]; !analyzed {
			return nil, fmt.Errorf("type rename cannot resolve an authored enum expression")
		}
		if _, proven := snapshot.Analyzer.EnumValues()[expression]; !proven {
			continue // A lexical value can shadow an enum qualifier.
		}
		var span source.Span
		switch expression := expression.(type) {
		case *syntax.MemberExpr:
			var target, ok = expression.Target.(*syntax.IdentExpr)
			if !ok {
				continue
			}
			span = target.Span
		case *syntax.EnumMemberExpr:
			var ok bool
			span, ok = enumEditorNameSpan(snapshot.File, expression.Span, name)
			if !ok {
				return nil, fmt.Errorf("enum qualifier has no original token")
			}
		}
		occurrences = append(occurrences, typeRenameOccurrence{domain.Declaration, span})
	}
	return occurrences, nil
}

func typeRenameOffset(offset int, edits []TextEdit) int {
	var delta int
	for _, edit := range edits {
		if offset >= edit.Span.End.ByteOffset {
			delta += len(edit.NewText) - (edit.Span.End.ByteOffset - edit.Span.Start.ByteOffset)
		}
	}
	return offset + delta
}

func typeRenameSpanKey(snapshot *typeRenameSnapshot, span source.Span, edits []TextEdit) string {
	var start, end = span.Start.ByteOffset, span.End.ByteOffset
	if span.Document == snapshot.File.ID {
		start, end = typeRenameOffset(start, edits), typeRenameOffset(end, edits)
	}
	return fmt.Sprintf("%s:%d:%d", span.Document, start, end)
}

func typeRenameDomainKey(snapshot *typeRenameSnapshot, name string, edits []TextEdit) (string, error) {
	if name == "" {
		return "", nil
	}
	var domain, found = snapshot.Analyzer.EnumDomainForName(name)
	if !found {
		return "", fmt.Errorf("unresolved enum domain during rename")
	}
	if domain.Declaration != nil {
		return "enum:" + typeRenameSpanKey(snapshot, domain.Declaration.Span, edits), nil
	}
	return "native:" + domain.NativeName, nil
}

type typeRenameMeaning struct {
	value   types.Type
	binding string
	context string
	wire    string
	hasWire bool
}

func typeRenameSameMeaning(left, right typeRenameMeaning) bool {
	var sameType = left.value == nil && right.value == nil ||
		left.value != nil && right.value != nil && left.value.Equals(right.value)
	return sameType && left.binding == right.binding && left.context == right.context &&
		left.wire == right.wire && left.hasWire == right.hasWire
}

func typeRenameMeanings(snapshot *typeRenameSnapshot, edits []TextEdit) (map[string]typeRenameMeaning, error) {
	var result = make(map[string]typeRenameMeaning)
	var add = func(key string, meaning typeRenameMeaning) error {
		if prior, exists := result[key]; exists && !typeRenameSameMeaning(prior, meaning) {
			return fmt.Errorf("ambiguous source identity during type rename")
		}
		result[key] = meaning
		return nil
	}
	var annotations = snapshot.resolved
	for annotation := range snapshot.annotations {
		var value, found = annotations[annotation]
		if !found || !completeAliasType(value) {
			return nil, fmt.Errorf("unresolved authored type annotation")
		}
		var meaning = typeRenameMeaning{value: value}
		if named, ok := annotation.(*syntax.NamedTypeAnnotation); ok {
			if declaration := typeRenameAnnotationDeclaration(snapshot, named); declaration != nil {
				meaning.binding = fmt.Sprintf("%T:", declaration) + typeRenameSpanKey(snapshot, declaration.NodeSpan(), edits)
			}
		}
		if err := add(fmt.Sprintf("annotation:%T:", annotation)+typeRenameSpanKey(snapshot, annotation.NodeSpan(), edits), meaning); err != nil {
			return nil, err
		}
	}
	for expression := range snapshot.expressions {
		var value, hasType = snapshot.Analyzer.ExprTypes()[expression]
		var wire, hasWire = snapshot.Analyzer.EnumValues()[expression]
		var context = snapshot.Analyzer.EnumContexts()[expression]
		if !hasType && !hasWire && context == "" {
			continue
		}
		var meaning = typeRenameMeaning{value: value, wire: wire, hasWire: hasWire}
		var err error
		meaning.context, err = typeRenameDomainKey(snapshot, context, edits)
		if err != nil {
			return nil, err
		}
		if hasWire {
			var name, explicit = typeRenameEnumName(expression)
			if !explicit {
				name = context
			}
			meaning.binding, err = typeRenameDomainKey(snapshot, name, edits)
			if err != nil {
				return nil, err
			}
		}
		if err := add("expression:"+typeRenameSpanKey(snapshot, expression.NodeSpan(), edits), meaning); err != nil {
			return nil, err
		}
	}
	var declarations, references = collectScopesAndRefs(snapshot.File, snapshot.Program)
	for _, reference := range references {
		var edited bool
		for _, edit := range edits {
			if edit.Span == reference.span {
				edited = true
				break
			}
		}
		if edited {
			continue
		}
		var meaning = typeRenameMeaning{binding: "name:" + reference.name}
		if declaration := resolveIdentifierReference(declarations, reference); declaration != nil {
			meaning.context = typeRenameSpanKey(snapshot, declaration.declSpan, edits)
		}
		if err := add("reference:"+typeRenameSpanKey(snapshot, reference.span, edits), meaning); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func typeRenameDependenciesEqual(before, after *modules.Graph) bool {
	if before == nil || after == nil {
		return before == nil && after == nil
	}
	if before.Root == nil || after.Root == nil || len(before.Modules) != len(after.Modules) ||
		before.Root.Key != after.Root.Key || before.Root.Path != after.Root.Path {
		return false
	}
	var candidates = make(map[string]*modules.Module)
	for _, module := range after.Modules {
		candidates[module.Key] = module
	}
	for _, module := range before.Modules {
		var other = candidates[module.Key]
		if other == nil || len(module.Imports) != len(other.Imports) {
			return false
		}
		if module != before.Root && !sameEditorModuleMetadata(module, other) {
			return false
		}
		var imports = make(map[string]string)
		for declaration, dependency := range other.Imports {
			imports[declaration.Alias+"\x00"+declaration.Path] = dependency.Key
		}
		for declaration, dependency := range module.Imports {
			if imports[declaration.Alias+"\x00"+declaration.Path] != dependency.Key {
				return false
			}
		}
	}
	return true
}

func (s *Service) typeRenameNewName(snapshot *typeRenameSnapshot, selected syntax.Declaration, newName string) error {
	if !isValidNewIdent(newName) {
		return fmt.Errorf("invalid type identifier %q", newName)
	}
	if _, builtin := types.ParseNamedType(newName); builtin || newName == "List" || newName == "Map" || newName == "Optional" {
		return fmt.Errorf("type name %q is reserved", newName)
	}
	if _, action := s.registry.LookupAction(newName); action {
		return fmt.Errorf("type name %q collides with an action", newName)
	}
	if domain, exists := snapshot.Analyzer.EnumDomainForName(newName); exists && domain.Declaration != selected {
		return fmt.Errorf("type name %q already denotes an enum domain", newName)
	}
	for _, declaration := range snapshot.declarations {
		if declaration != selected && typeRenameName(declaration) == newName {
			return fmt.Errorf("type name %q already exists", newName)
		}
		if action, ok := declaration.(*syntax.ActionDecl); ok && action.Name == newName {
			return fmt.Errorf("type name %q collides with a declared action", newName)
		}
		if imported, ok := declaration.(*syntax.ImportDecl); ok && imported.Alias == newName {
			return fmt.Errorf("type name %q collides with an import namespace", newName)
		}
	}
	var declarations, _ = collectScopesAndRefs(snapshot.File, snapshot.Program)
	for _, declaration := range declarations {
		if declaration.name == newName {
			return fmt.Errorf("type name %q collides with a value declaration", newName)
		}
	}
	return nil
}

// RenameTypeSymbol proposes an atomic, document-local alias or enum name change.
// Positions use the existing service's 1-based line/rune-column contract. The
// caller must supply its captured version; no open document or imported file is
// changed, and the older Rename API retains its original value-symbol scope.
func (s *Service) RenameTypeSymbol(uri string, version, line, column int, newName string) (string, []TextEdit, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.renameTypeSymbolLocked(uri, version, line, column, newName, nil)
}

// The optional capture returns the exact original analysis used by a locked editor request.
func (s *Service) renameTypeSymbolLocked(uri string, version, line, column int, newName string, capture **DocumentState) (string, []TextEdit, error) {
	var current = s.documents[uri]
	if current == nil || current.File == nil || current.Program == nil {
		return "", nil, fmt.Errorf("document not found: %s", uri)
	}
	if current.Version != version || current.File.Version != version || current.File.URI != uri || current.File.ID != source.DocumentID(uri) || current.URI != uri {
		return "", nil, fmt.Errorf("type rename document version is stale")
	}
	if !validDocumentPosition(current, line, column) {
		return "", nil, fmt.Errorf("type rename position is outside the document")
	}
	var before, err = s.typeRenameSnapshotLocked(uri, version, current.File.Content)
	if err != nil {
		return "", nil, err
	}
	if capture != nil {
		*capture = before.DocumentState
	}
	var occurrences []typeRenameOccurrence
	occurrences, err = typeRenameOccurrences(before)
	if err != nil {
		return "", nil, err
	}
	var offset = byteOffsetAtLineCol(before.File, line, column)
	var selected syntax.Declaration
	for _, occurrence := range occurrences {
		if enumEditorContains(occurrence.span, offset) {
			if selected != nil && selected != occurrence.declaration {
				return "", nil, fmt.Errorf("ambiguous type rename target")
			}
			selected = occurrence.declaration
		}
	}
	if selected == nil {
		return "", nil, fmt.Errorf("no current-document type or enum name at this position")
	}
	if err := s.typeRenameNewName(before, selected, newName); err != nil {
		return "", nil, err
	}
	var oldName = typeRenameName(selected)
	if newName == oldName {
		return current.File.Content, nil, nil
	}
	var seen = make(map[source.Span]bool)
	var edits []TextEdit
	for _, occurrence := range occurrences {
		if occurrence.declaration != selected || seen[occurrence.span] {
			continue
		}
		var span = occurrence.span
		if span.Document != before.File.ID || span.Start.ByteOffset < 0 || span.End.ByteOffset > len(before.File.Content) ||
			span.End.ByteOffset <= span.Start.ByteOffset || before.File.Content[span.Start.ByteOffset:span.End.ByteOffset] != oldName {
			return "", nil, fmt.Errorf("type rename occurrence does not match original source")
		}
		seen[span] = true
		edits = append(edits, TextEdit{Span: span, NewText: newName})
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].Span.Start.ByteOffset < edits[j].Span.Start.ByteOffset })
	var updated = before.File.Content
	for index := len(edits) - 1; index >= 0; index-- {
		var edit = edits[index]
		if index > 0 && edits[index-1].Span.End.ByteOffset > edit.Span.Start.ByteOffset {
			return "", nil, fmt.Errorf("overlapping type rename occurrences")
		}
		updated = updated[:edit.Span.Start.ByteOffset] + newName + updated[edit.Span.End.ByteOffset:]
	}
	var after *typeRenameSnapshot
	after, err = s.typeRenameSnapshotLocked(uri, version, updated)
	if err != nil {
		return "", nil, err
	}
	if !typeRenameDependenciesEqual(before.ModuleGraph, after.ModuleGraph) {
		return "", nil, fmt.Errorf("dependencies changed while validating type rename")
	}
	var oldMeanings map[string]typeRenameMeaning
	oldMeanings, err = typeRenameMeanings(before, edits)
	if err != nil {
		return "", nil, err
	}
	// References at the new qualifier tokens must be excluded symmetrically,
	// even when capitalization changes the original parser's enum node form.
	var newEdits []TextEdit
	for _, edit := range edits {
		var start = typeRenameOffset(edit.Span.Start.ByteOffset, edits)
		newEdits = append(newEdits, TextEdit{Span: after.File.SpanForOffsets(start, start+len(newName)), NewText: newName})
	}
	var newMeanings map[string]typeRenameMeaning
	newMeanings, err = typeRenameMeanings(after, newEdits)
	if err != nil {
		return "", nil, err
	}
	if len(oldMeanings) != len(newMeanings) {
		return "", nil, fmt.Errorf("type rename changed semantic coverage")
	}
	for key, original := range oldMeanings {
		var proposed, exists = newMeanings[key]
		if !exists || !typeRenameSameMeaning(original, proposed) {
			return "", nil, fmt.Errorf("type rename changed a semantic binding at %s", key)
		}
	}
	return updated, edits, nil
}
