package service

import (
	"fmt"
	"sort"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/modules"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

type moduleAliasRenameTarget struct {
	declaration *syntax.ImportDecl
	module      *modules.Module
	sourceSpan  source.Span
	explicit    bool
}

type moduleAliasRenameOccurrence struct {
	target *moduleAliasRenameTarget
	span   source.Span
}

type moduleAliasRenameState struct {
	snapshot    *typeRenameSnapshot
	targets     map[string]*moduleAliasRenameTarget
	occurrences []moduleAliasRenameOccurrence
	calls       map[source.Span]string
}

// ImportDecl already owns the grammar and resolved path. These original lexer
// tokens distinguish an authored "as" name from a basename-derived alias without
// treating a matching substring of an import path as an editable declaration.
func moduleAliasImportSpan(file *source.File, declaration *syntax.ImportDecl) (source.Span, bool, error) {
	var tokens []syntax.Token
	lexer := syntax.NewLexer(file)
	for {
		token := lexer.NextToken()
		if token.Type == syntax.TokenEOF || token.Span.Start.ByteOffset >= declaration.Span.End.ByteOffset {
			break
		}
		if token.Span.Start.ByteOffset >= declaration.Span.Start.ByteOffset {
			tokens = append(tokens, token)
		}
	}
	if declaration.Span.Document != file.ID || len(tokens) != 2 && len(tokens) != 4 ||
		tokens[0].Type != syntax.TokenImport || tokens[0].Span.Start != declaration.Span.Start ||
		(tokens[1].Type != syntax.TokenString && tokens[1].Type != syntax.TokenIdent) ||
		tokens[1].Text != declaration.Path {
		return source.Span{}, false, fmt.Errorf("import declaration has no exact original token witness")
	}
	if len(tokens) == 2 {
		if tokens[1].Span.End != declaration.Span.End {
			return source.Span{}, false, fmt.Errorf("implicit import span differs from the original path")
		}
		return tokens[1].Span, false, nil
	}
	if tokens[2].Type != syntax.TokenAs || tokens[3].Type != syntax.TokenIdent ||
		tokens[3].Text != declaration.Alias || tokens[3].Span.End != declaration.Span.End {
		return source.Span{}, false, fmt.Errorf("import alias has no exact original name token")
	}
	return tokens[3].Span, true, nil
}

// The original qualified AST node supplies its namespace. Byte agreement also
// supports expressions inside f-strings, whose inner tokens are not top-level
// lexer tokens. No text search can establish a namespace binding.
func moduleAliasQualifierSpan(file *source.File, region source.Span, alias string) (source.Span, error) {
	start, end := region.Start.ByteOffset, region.Start.ByteOffset+len(alias)
	if region.Document != file.ID || alias == "" || start < 0 || end > region.End.ByteOffset ||
		end > len(file.Content) || file.Content[start:end] != alias {
		return source.Span{}, fmt.Errorf("module qualifier differs from original source")
	}
	return file.SpanForOffsets(start, end), nil
}

func moduleAliasOwnsDeclaration(module *modules.Module, declaration syntax.Declaration) bool {
	if module == nil || module.Program == nil || declaration == nil {
		return false
	}
	for _, candidate := range module.Program.Declarations {
		if candidate == declaration {
			return true
		}
	}
	return false
}

func moduleAliasCallBinding(snapshot *typeRenameSnapshot, call *syntax.CallExpr, alias, name string) (string, *modules.Module, error) {
	module, imported := importedModule(snapshot.DocumentState, alias, call.Callee.NodeSpan().Start.ByteOffset)
	if !imported || module == nil {
		return "", nil, nil // A value binding can shadow an import in expressions.
	}
	if function := importedFunction(snapshot.DocumentState, alias, name, call.Callee.NodeSpan().Start.ByteOffset); function != nil {
		if snapshot.Analyzer.ResolvedAction(call) != nil {
			return "", nil, fmt.Errorf("module call has conflicting function/action bindings")
		}
		return module.Key + ":function:" + typeRenameSpanKey(snapshot, function.function.Span, nil), module, nil
	}
	action := snapshot.Analyzer.ResolvedAction(call)
	if action == nil || action.CallableName != alias+"."+name || action.AppleIdentifier == "" {
		return "", nil, fmt.Errorf("module action call lacks its original analyzed binding")
	}
	var declaration *syntax.ActionDecl
	if module.Program != nil {
		for _, candidate := range module.Program.Declarations {
			if candidate, ok := candidate.(*syntax.ActionDecl); ok && candidate.Name == name {
				if declaration != nil {
					return "", nil, fmt.Errorf("ambiguous module action declaration")
				}
				declaration = candidate
			}
		}
	}
	if declaration != nil {
		if declaration.AppleIdentifier != action.AppleIdentifier {
			return "", nil, fmt.Errorf("module action native identity differs from its declaration")
		}
		return module.Key + ":action:" + typeRenameSpanKey(snapshot, declaration.Span, nil) + ":" + action.ID + ":" + action.AppleIdentifier, module, nil
	}
	// Unchanged builtin imports can coexist with the selected authored import.
	// They never become eligible rename targets, but their stable schema identity
	// participates in the before/after call-binding proof.
	if module.Builtin != "" || strings.HasPrefix(module.Key, "builtin:") || strings.HasPrefix(module.Key, "builtin-action:") {
		return module.Key + ":builtin:" + action.ID + ":" + action.AppleIdentifier, module, nil
	}
	return "", nil, fmt.Errorf("module call has no original exported declaration")
}

func moduleAliasRenameCollect(snapshot *typeRenameSnapshot) (*moduleAliasRenameState, error) {
	graph := snapshot.ModuleGraph
	if graph == nil || graph.Root == nil {
		return nil, fmt.Errorf("no authorized module namespace in this document")
	}
	state := &moduleAliasRenameState{snapshot: snapshot, targets: make(map[string]*moduleAliasRenameTarget), calls: make(map[source.Span]string)}
	for _, declaration := range snapshot.declarations {
		imported, ok := declaration.(*syntax.ImportDecl)
		if !ok {
			continue
		}
		module := graph.Root.Imports[imported]
		if module == nil || state.targets[imported.Alias] != nil {
			return nil, fmt.Errorf("import namespace is unresolved or ambiguous")
		}
		span, explicit, err := moduleAliasImportSpan(snapshot.File, imported)
		if err != nil {
			return nil, err
		}
		target := &moduleAliasRenameTarget{imported, module, span, explicit}
		state.targets[imported.Alias] = target
		if explicit {
			state.occurrences = append(state.occurrences, moduleAliasRenameOccurrence{target, span})
		}
	}
	add := func(alias string, region source.Span) error {
		target := state.targets[alias]
		if target == nil {
			return fmt.Errorf("authored namespace is not a direct import")
		}
		span, err := moduleAliasQualifierSpan(snapshot.File, region, alias)
		if err != nil {
			return err
		}
		state.occurrences = append(state.occurrences, moduleAliasRenameOccurrence{target, span})
		return nil
	}
	for annotation := range snapshot.annotations {
		named, ok := annotation.(*syntax.NamedTypeAnnotation)
		if !ok || named.Namespace == "" {
			continue
		}
		target := state.targets[named.Namespace]
		if target == nil {
			continue
		}
		value, analyzed := snapshot.resolved[annotation]
		declaration := typeRenameAnnotationDeclaration(snapshot, named)
		if !analyzed || !completeAliasType(value) || !moduleAliasOwnsDeclaration(target.module, declaration) {
			return nil, fmt.Errorf("authored qualified type has no complete defining-module binding")
		}
		if err := add(named.Namespace, named.Span); err != nil {
			return nil, err
		}
	}
	for expression := range snapshot.expressions {
		call, ok := expression.(*syntax.CallExpr)
		if !ok || call.Callee == nil {
			continue
		}
		if _, analyzed := snapshot.Analyzer.ExprTypes()[call]; !analyzed {
			continue
		}
		alias, name, qualified := qualifiedModuleName(call.Callee)
		if !qualified || state.targets[alias] == nil {
			continue
		}
		binding, module, err := moduleAliasCallBinding(snapshot, call, alias, name)
		if err != nil {
			return nil, err
		}
		if module == nil {
			continue
		}
		if module != state.targets[alias].module {
			return nil, fmt.Errorf("call namespace does not belong to its direct import")
		}
		state.calls[call.Span] = binding
		if err := add(alias, call.Callee.NodeSpan()); err != nil {
			return nil, err
		}
	}
	for expression := range snapshot.expressions {
		if _, proven := snapshot.Analyzer.EnumValues()[expression]; !proven {
			continue
		}
		name, explicit := typeRenameEnumName(expression)
		if !explicit {
			continue
		}
		alias, _, qualified := strings.Cut(name, ".")
		if !qualified || state.targets[alias] == nil {
			continue
		}
		domain, found := snapshot.Analyzer.EnumDomainForName(name)
		if !found || !moduleAliasOwnsDeclaration(state.targets[alias].module, domain.Declaration) {
			return nil, fmt.Errorf("qualified enum does not belong to its defining module")
		}
		if err := add(alias, expression.NodeSpan()); err != nil {
			return nil, err
		}
	}
	return state, nil
}

// Reject authored namespace-shaped expressions whose semantic origin was not
// proved above. Unanalyzed copy templates cannot silently lose a use; ordinary
// lexical shadows retain their own declaration and source bytes.
func (state *moduleAliasRenameState) completeTarget(target *moduleAliasRenameTarget) error {
	snapshot := state.snapshot
	owned := make(map[source.Span]bool)
	for _, occurrence := range state.occurrences {
		if occurrence.target == target {
			owned[occurrence.span] = true
		}
	}
	declarations, _ := collectScopesAndRefs(snapshot.File, snapshot.Program)
	for expression := range snapshot.expressions {
		var span source.Span
		var candidate bool
		switch expression := expression.(type) {
		case *syntax.IdentExpr:
			span, candidate = expression.Span, expression.Name == target.declaration.Alias
		case *syntax.EnumMemberExpr:
			if expression.TypeName == target.declaration.Alias {
				var err error
				span, err = moduleAliasQualifierSpan(snapshot.File, expression.Span, expression.TypeName)
				if err != nil {
					return err
				}
				candidate = true
			}
		}
		if !candidate || owned[span] || resolveDeclForRef(declarations, target.declaration.Alias, span.Start.ByteOffset) != nil {
			continue
		}
		return fmt.Errorf("authored module namespace use has no unique analyzed source binding")
	}
	return nil
}

// Only the selected root ImportDecl may change its source alias. Every
// dependency, resolved path, import edge, defining source and metadata remains
// identical. Graph keys alone or file mtimes are never sufficient.
func moduleAliasDependenciesEqual(before, after *typeRenameSnapshot, selected *syntax.ImportDecl, newName string, edits []TextEdit) bool {
	if before == nil || after == nil || before.File == nil || after.File == nil {
		return false
	}
	left, right := before.ModuleGraph, after.ModuleGraph
	if left == nil || right == nil || left.Root == nil || right.Root == nil ||
		left.Root.Program != before.Program || right.Root.Program != after.Program ||
		left.Root.Key != right.Root.Key || left.Root.Path != right.Root.Path ||
		left.Root.Builtin != right.Root.Builtin || left.Root.Migrated != right.Root.Migrated ||
		(left.Root.File == nil) != (right.Root.File == nil) || len(left.Modules) != len(right.Modules) {
		return false
	}
	// The original resolver retains the supplied current-document Program at
	// the root; its File is normally nil. A present File must still denote the
	// corresponding captured document, not a different source or version.
	for _, snapshot := range []*typeRenameSnapshot{before, after} {
		if file := snapshot.ModuleGraph.Root.File; file != nil &&
			(file.ID != snapshot.File.ID || file.URI != snapshot.File.URI ||
				file.Version != snapshot.File.Version || file.Content != snapshot.File.Content) {
			return false
		}
	}
	candidates := make(map[string]*modules.Module)
	for _, module := range right.Modules {
		if candidates[module.Key] != nil {
			return false
		}
		candidates[module.Key] = module
	}
	changed := 0
	for _, module := range left.Modules {
		other := candidates[module.Key]
		if other == nil || len(module.Imports) != len(other.Imports) ||
			module == left.Root && other != right.Root ||
			module != left.Root && !sameEditorModuleMetadata(module, other) {
			return false
		}
		imports := make(map[string]*syntax.ImportDecl)
		for declaration := range other.Imports {
			key := declaration.Alias + "\x00" + declaration.Path
			if imports[key] != nil {
				return false
			}
			imports[key] = declaration
		}
		for declaration, dependency := range module.Imports {
			alias := declaration.Alias
			if module == left.Root && declaration == selected {
				alias = newName
				changed++
			}
			matched := imports[alias+"\x00"+declaration.Path]
			if matched == nil || other.Imports[matched] == nil || dependency.Key != other.Imports[matched].Key ||
				!sameEditorModuleMetadata(dependency, other.Imports[matched]) ||
				typeRenameSpanKey(before, declaration.Span, edits) != typeRenameSpanKey(after, matched.Span, nil) {
				return false
			}
		}
	}
	return changed == 1
}

func moduleAliasCallBindingsEqual(before, after *moduleAliasRenameState, edits []TextEdit) bool {
	if len(before.calls) != len(after.calls) {
		return false
	}
	proposed := make(map[string]string)
	for span, binding := range after.calls {
		proposed[typeRenameSpanKey(after.snapshot, span, nil)] = binding
	}
	for span, binding := range before.calls {
		if proposed[typeRenameSpanKey(before.snapshot, span, edits)] != binding {
			return false
		}
	}
	return true
}

// RenameModuleAlias proposes an atomic change of a current-document import
// alias and its semantically bound qualifiers. An implicit alias gains an exact
// " as name" insertion after its original path token. Positions use the existing
// 1-based line/rune-column contract. It returns edits for the captured version;
// no open document, dependency file, old Rename route or consumer is modified.
func (s *Service) RenameModuleAlias(uri string, version, line, column int, newName string) (string, []TextEdit, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.renameModuleAliasLocked(uri, version, line, column, newName, nil)
}

// The optional capture returns the exact original analysis used by a locked editor request.
func (s *Service) renameModuleAliasLocked(uri string, version, line, column int, newName string, capture **DocumentState) (string, []TextEdit, error) {
	current := s.documents[uri]
	if current == nil || current.File == nil || current.Program == nil {
		return "", nil, fmt.Errorf("document not found: %s", uri)
	}
	if current.Version != version || current.File.Version != version || current.File.URI != uri ||
		current.File.ID != source.DocumentID(uri) || current.URI != uri {
		return "", nil, fmt.Errorf("module alias rename document version is stale")
	}
	if !validDocumentPosition(current, line, column) {
		return "", nil, fmt.Errorf("module alias rename position is outside the document")
	}
	before, err := s.typeRenameSnapshotLocked(uri, version, current.File.Content)
	if err != nil {
		return "", nil, err
	}
	if capture != nil {
		*capture = before.DocumentState
	}
	state, err := moduleAliasRenameCollect(before)
	if err != nil {
		return "", nil, err
	}
	offset := byteOffsetAtLineCol(before.File, line, column)
	var selected *moduleAliasRenameTarget
	for _, occurrence := range state.occurrences {
		if enumEditorContains(occurrence.span, offset) {
			if selected != nil && selected != occurrence.target {
				return "", nil, fmt.Errorf("ambiguous module alias target")
			}
			selected = occurrence.target
		}
	}
	if selected == nil {
		return "", nil, fmt.Errorf("no bound current-document module alias at this position")
	}
	if selected.module.File == nil || selected.module.Program == nil ||
		selected.module.Migrated || selected.module.Builtin != "" ||
		strings.HasPrefix(selected.module.Key, "builtin:") || strings.HasPrefix(selected.module.Key, "builtin-action:") {
		return "", nil, fmt.Errorf("module alias rename requires an authored source import")
	}
	if err := state.completeTarget(selected); err != nil {
		return "", nil, err
	}
	lexer := syntax.NewLexer(source.NewFile("module-alias-name", "module-alias-name", 0, newName))
	token := lexer.NextToken()
	if !isValidNewIdent(newName) || token.Type != syntax.TokenIdent || token.Text != newName || lexer.NextToken().Type != syntax.TokenEOF {
		return "", nil, fmt.Errorf("invalid module alias %q", newName)
	}
	oldName := selected.declaration.Alias
	if oldName == newName {
		return current.File.Content, nil, nil
	}
	if err := s.typeRenameNewName(before, nil, newName); err != nil {
		return "", nil, err
	}
	var edits []TextEdit
	seen := make(map[source.Span]bool)
	for _, occurrence := range state.occurrences {
		if occurrence.target != selected || seen[occurrence.span] {
			continue
		}
		span := occurrence.span
		if span.Document != before.File.ID || span.Start.ByteOffset < 0 || span.End.ByteOffset > len(before.File.Content) ||
			span.End.ByteOffset <= span.Start.ByteOffset || before.File.Content[span.Start.ByteOffset:span.End.ByteOffset] != oldName {
			return "", nil, fmt.Errorf("module alias occurrence differs from original source")
		}
		seen[span] = true
		edits = append(edits, TextEdit{Span: span, NewText: newName})
	}
	if !selected.explicit {
		// The original ImportDecl/lexer witness above identifies precisely the
		// path token, including its closing quote. The path itself is never an
		// editable occurrence or a selection target.
		path := selected.sourceSpan
		if path.Document != before.File.ID || path.End != selected.declaration.Span.End ||
			path.End.ByteOffset < 0 || path.End.ByteOffset > len(before.File.Content) {
			return "", nil, fmt.Errorf("implicit alias has no original path-end insertion")
		}
		point := before.File.SpanForOffsets(path.End.ByteOffset, path.End.ByteOffset)
		edits = append(edits, TextEdit{Span: point, NewText: " as " + newName})
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].Span.Start.ByteOffset < edits[j].Span.Start.ByteOffset })
	updated := before.File.Content
	for index := len(edits) - 1; index >= 0; index-- {
		edit := edits[index]
		if index > 0 && edits[index-1].Span.End.ByteOffset > edit.Span.Start.ByteOffset {
			return "", nil, fmt.Errorf("overlapping module alias source edits")
		}
		updated = updated[:edit.Span.Start.ByteOffset] + edit.NewText + updated[edit.Span.End.ByteOffset:]
	}
	after, err := s.typeRenameSnapshotLocked(uri, version, updated)
	if err != nil {
		return "", nil, err
	}
	if !moduleAliasDependenciesEqual(before, after, selected.declaration, newName, edits) {
		return "", nil, fmt.Errorf("module dependencies changed while validating alias rename")
	}
	proposedState, err := moduleAliasRenameCollect(after)
	if err != nil {
		return "", nil, err
	}
	if !moduleAliasCallBindingsEqual(state, proposedState, edits) {
		return "", nil, fmt.Errorf("module alias rename changed an original callable binding")
	}
	oldMeanings, err := typeRenameMeanings(before, edits)
	if err != nil {
		return "", nil, err
	}
	var newEdits []TextEdit
	var delta int
	for _, edit := range edits {
		// A zero-width insertion begins before its own added bytes. The usual
		// post-edit offset mapper correctly moves later AST nodes, but cannot
		// locate the beginning of the inserted text itself.
		start := edit.Span.Start.ByteOffset + delta
		newEdits = append(newEdits, TextEdit{Span: after.File.SpanForOffsets(start, start+len(edit.NewText)), NewText: edit.NewText})
		delta += len(edit.NewText) - (edit.Span.End.ByteOffset - edit.Span.Start.ByteOffset)
	}
	newMeanings, err := typeRenameMeanings(after, newEdits)
	if err != nil {
		return "", nil, err
	}
	if len(oldMeanings) != len(newMeanings) {
		return "", nil, fmt.Errorf("module alias rename changed semantic coverage")
	}
	for key, original := range oldMeanings {
		proposed, exists := newMeanings[key]
		if !exists || !typeRenameSameMeaning(original, proposed) {
			return "", nil, fmt.Errorf("module alias rename changed a semantic binding at %s", key)
		}
	}
	return updated, edits, nil
}
