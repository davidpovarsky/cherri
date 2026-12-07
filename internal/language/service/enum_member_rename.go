package service

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// RenameEnumMember proposes a document-local source rename. It preserves the
// original native wire value, including when that value was implicit in the old
// member name. Like the existing explicit refactorings, positions are 1-based
// line/rune columns and the captured document version is required.
func (s *Service) RenameEnumMember(uri string, version, line, column int, newName string) (string, []TextEdit, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.renameEnumMemberLocked(uri, version, line, column, newName, nil)
}

// EnumMember.Span is the original name token, not its optional wire literal.
// The existing lexer distinguishes an explicit assignment without re-parsing
// enum grammar or replacing an authored literal or intervening trivia.
func enumMemberHasExplicitWire(file *source.File, member syntax.EnumMember) (bool, error) {
	lexer := syntax.NewLexer(file)
	for {
		token := lexer.NextToken()
		if token.Type == syntax.TokenEOF || token.Type == syntax.TokenError || token.Span.Start.ByteOffset > member.Span.Start.ByteOffset {
			return false, fmt.Errorf("enum member has no original declaration token")
		}
		if token.Span == member.Span {
			if token.Type != syntax.TokenIdent || token.Text != member.Name {
				return false, fmt.Errorf("enum member declaration is not an editable identifier")
			}
			return lexer.NextToken().Type == syntax.TokenAssign, nil
		}
	}
}

func (s *Service) renameEnumMemberLocked(uri string, version, line, column int, newName string, capture **DocumentState) (string, []TextEdit, error) {
	current := s.documents[uri]
	if current == nil || current.File == nil || current.Program == nil ||
		current.URI != uri || current.File.URI != uri || current.File.ID != source.DocumentID(uri) {
		return "", nil, fmt.Errorf("enum member rename requires the current open document")
	}
	if version < 0 || current.Version != version || current.File.Version != version {
		return "", nil, fmt.Errorf("enum member rename document version is stale")
	}
	if !validDocumentPosition(current, line, column) {
		return "", nil, fmt.Errorf("enum member rename position is outside the document")
	}
	if !isValidNewIdent(newName) || syntax.KeywordTokenType(newName) != syntax.TokenIdent {
		return "", nil, fmt.Errorf("invalid enum member identifier %q", newName)
	}
	before, err := s.referenceSnapshotLocked(uri, version, current.File.Content)
	if err != nil {
		return "", nil, err
	}
	if err = before.build(); err != nil {
		return "", nil, err
	}
	if capture != nil {
		*capture = before.sources[0].DocumentState
	}
	offset := byteOffsetAtLineCol(current.File, line, column)
	var selected *referenceSymbol
	for _, occurrence := range before.occurrences {
		if occurrence.location.URI == uri && enumEditorContains(occurrence.location.Span, offset) {
			if selected != nil && selected != occurrence.symbol {
				return "", nil, fmt.Errorf("ambiguous enum member rename target")
			}
			selected = occurrence.symbol
		}
	}
	if selected == nil || selected.owner.URI != uri {
		return "", nil, fmt.Errorf("no current-document enum member at this position")
	}
	var declaration *syntax.EnumDecl
	var member syntax.EnumMember
	for candidate, members := range before.members {
		if members[selected.name] != selected {
			continue
		}
		if declaration != nil {
			return "", nil, fmt.Errorf("ambiguous enum member declaration")
		}
		declaration = candidate
		for _, candidateMember := range candidate.Members {
			if candidateMember.Name == selected.name {
				member = candidateMember
			}
		}
	}
	if declaration == nil || member.Span != selected.span {
		return "", nil, fmt.Errorf("rename target is not an authored enum member")
	}
	if newName == selected.name {
		return current.File.Content, nil, nil
	}
	if before.members[declaration][newName] != nil {
		return "", nil, fmt.Errorf("enum member %q already exists in this domain", newName)
	}
	explicit, err := enumMemberHasExplicitWire(current.File, member)
	if err != nil {
		return "", nil, err
	}
	declarationText := newName
	if !explicit {
		// The old implicit wire value is retained as an explicit original-language
		// string. Reanalysis below verifies the exact value and all usages.
		declarationText += "=" + strconv.Quote(member.WireValue)
	}
	var edits []TextEdit
	for _, occurrence := range before.occurrences {
		if occurrence.symbol != selected {
			continue
		}
		if occurrence.location.URI != uri {
			return "", nil, fmt.Errorf("enum member rename would edit another document")
		}
		text := newName
		if occurrence.location.Declaration {
			text = declarationText
		}
		edits = append(edits, TextEdit{Span: occurrence.location.Span, NewText: text})
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].Span.Start.ByteOffset < edits[j].Span.Start.ByteOffset })
	updated := current.File.Content
	for i := len(edits) - 1; i >= 0; i-- {
		edit := edits[i]
		if edit.Span.Document != current.File.ID || edit.Span.Start.ByteOffset < 0 ||
			edit.Span.End.ByteOffset > len(updated) || edit.Span.End.ByteOffset <= edit.Span.Start.ByteOffset ||
			current.File.Content[edit.Span.Start.ByteOffset:edit.Span.End.ByteOffset] != selected.name ||
			i > 0 && edits[i-1].Span.End.ByteOffset > edit.Span.Start.ByteOffset {
			return "", nil, fmt.Errorf("enum member occurrence differs from the original source")
		}
		updated = updated[:edit.Span.Start.ByteOffset] + edit.NewText + updated[edit.Span.End.ByteOffset:]
	}
	after, err := s.referenceSnapshotLocked(uri, version, updated)
	if err != nil {
		return "", nil, err
	}
	if err = after.build(); err != nil {
		return "", nil, err
	}
	oldRoot, newRoot := before.sources[0].typeRenameSnapshot, after.sources[0].typeRenameSnapshot
	if !typeRenameDependenciesEqual(oldRoot.ModuleGraph, newRoot.ModuleGraph) {
		return "", nil, fmt.Errorf("dependencies changed while validating enum member rename")
	}
	if err = enumMemberRenameIdentities(before, after, selected, declaration, newName, edits); err != nil {
		return "", nil, err
	}
	oldMeanings, err := typeRenameMeanings(oldRoot, edits)
	if err != nil {
		return "", nil, err
	}
	// Zero-delta spans in the proposed source exclude the same edited name
	// references. The declaration's additional literal is not an expression.
	var proposedEdits []TextEdit
	for _, edit := range edits {
		start := typeRenameOffset(edit.Span.Start.ByteOffset, edits)
		proposedEdits = append(proposedEdits, TextEdit{
			Span: newRoot.File.SpanForOffsets(start, start+len(edit.NewText)), NewText: edit.NewText,
		})
	}
	newMeanings, err := typeRenameMeanings(newRoot, proposedEdits)
	if err != nil {
		return "", nil, err
	}
	if len(oldMeanings) != len(newMeanings) {
		return "", nil, fmt.Errorf("enum member rename changed semantic coverage")
	}
	for key, original := range oldMeanings {
		proposed, exists := newMeanings[key]
		if !exists || !typeRenameSameMeaning(original, proposed) {
			return "", nil, fmt.Errorf("enum member rename changed a semantic binding at %s", key)
		}
	}
	return updated, edits, nil
}

// Rejoin every original symbol occurrence to the proposed original index. Names
// in another enum, value properties and imported declarations retain their exact
// owner and declaration identity; equal wire strings cannot hide rebinding.
func enumMemberRenameIdentities(before, after *referenceIndex, selected *referenceSymbol, declaration *syntax.EnumDecl, newName string, edits []TextEdit) error {
	uri := selected.owner.URI
	spanKey := func(owner string, span source.Span, name string, renamed bool) string {
		start, end := span.Start.ByteOffset, span.End.ByteOffset
		if owner == uri {
			start, end = typeRenameOffset(start, edits), typeRenameOffset(end, edits)
			if renamed {
				end = start + len(newName)
				name = newName
			}
		}
		return fmt.Sprintf("%s:%d:%d:%s", owner, start, end, name)
	}
	if len(before.sources) != len(after.sources) || len(before.occurrences) != len(after.occurrences) {
		return fmt.Errorf("enum member rename changed original reference coverage")
	}
	for _, oldSource := range before.sources {
		var newSource *referenceSource
		for _, candidate := range after.sources {
			if candidate.URI == oldSource.URI {
				newSource = candidate
			}
		}
		if newSource == nil || oldSource.URI != uri && newSource.File.Content != oldSource.File.Content {
			return fmt.Errorf("enum member rename changed an authorized dependency")
		}
	}
	for _, occurrence := range before.occurrences {
		start, end := occurrence.location.Span.Start.ByteOffset, occurrence.location.Span.End.ByteOffset
		name := occurrence.location.Name
		if occurrence.location.URI == uri {
			start, end = typeRenameOffset(start, edits), typeRenameOffset(end, edits)
			if occurrence.symbol == selected {
				end, name = start+len(newName), newName
			}
		}
		proposed, found := after.positions[referenceLocationKey{occurrence.location.URI, start, end}]
		if !found || proposed.location.Declaration != occurrence.location.Declaration || proposed.location.Name != name {
			return fmt.Errorf("enum member rename changed an original occurrence")
		}
		binding := spanKey(occurrence.symbol.owner.URI, occurrence.symbol.span, occurrence.symbol.name, occurrence.symbol == selected)
		actual := fmt.Sprintf("%s:%d:%d:%s", proposed.symbol.owner.URI, proposed.symbol.span.Start.ByteOffset,
			proposed.symbol.span.End.ByteOffset, proposed.symbol.name)
		if binding != actual {
			return fmt.Errorf("enum member rename changed an original symbol binding")
		}
	}
	// All members retain order, native wire strings and the same enum identity.
	for oldEnum, members := range before.members {
		oldSymbol := before.declarations[oldEnum]
		var newEnum *syntax.EnumDecl
		for candidate := range after.members {
			newSymbol := after.declarations[candidate]
			if spanKey(oldSymbol.owner.URI, oldSymbol.span, oldSymbol.name, false) ==
				fmt.Sprintf("%s:%d:%d:%s", newSymbol.owner.URI, newSymbol.span.Start.ByteOffset, newSymbol.span.End.ByteOffset, newSymbol.name) {
				newEnum = candidate
				break
			}
		}
		if newEnum == nil || len(newEnum.Members) != len(oldEnum.Members) || len(members) != len(after.members[newEnum]) {
			return fmt.Errorf("enum member rename changed an enum declaration")
		}
		for i, oldMember := range oldEnum.Members {
			name := oldMember.Name
			if oldEnum == declaration && members[name] == selected {
				name = newName
			}
			if newEnum.Members[i].Name != name || newEnum.Members[i].WireValue != oldMember.WireValue {
				return fmt.Errorf("enum member rename changed an original native wire value")
			}
		}
	}
	return nil
}
