package one

import (
	"strings"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

// Parse adds catalog advice only to invalid source. Display titles never
// become tokens, declarations or calls in the language.
func Parse(f *source.File) *s.Program {
	tree := s.Parse(f)
	if len(tree.Diagnostics) == 0 {
		return tree
	}
	pos := tree.Diagnostics[0].Span.Start.ByteOffset
	catalog := schema.DefaultOneCatalog()
	for _, token := range tree.Tokens {
		start := token.Span.Start.ByteOffset
		if start > pos {
			break
		}
		if token.Kind != "ID" || pos-start > 256 {
			continue
		}
		// Also recognize a title derived from the public name (for example
		// Get Contents of URL), even if the source record uses a shorter title.
		tail := f.Content[start:min(len(f.Content), start+256)]
		for end, ch := range tail {
			if strings.ContainsRune("\r\n,{}[]=\";:", ch) {
				break
			}
			if ch != '(' || start+end < pos {
				continue
			}
			title := tail[:end]
			if !strings.Contains(title, " ") || strings.Contains(title, "/*") || strings.Contains(title, "//") {
				continue
			}
			name := schema.OneTitleName(title)
			if v, ok := catalog.Lookup(name); ok && !v.Structured && (title == v.Action.Docs.Title || !strings.ContainsAny(title, "+-*/&()")) {
				tree.Diagnostics[0] = s.Diagnostic{Stage: "parse", Code: "E_ONE_TITLE", Span: f.SpanForOffsets(start, start+end), Message: "Use the action identifier " + name}
				return tree
			}
		}
	}
	return tree
}
