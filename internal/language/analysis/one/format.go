package one

import (
	"sort"

	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

// Format canonicalizes only resolved catalog tokens. Keep expressions in
// place, including old primary arguments that may prompt or mutate state.
func Format(tree *s.Program) (string, error) {
	p := Bind(tree)
	if len(p.Diagnostics) != 0 {
		return s.Format(tree)
	}
	type edit struct {
		start, end  int
		replacement string
	}
	var edits []edit
	replace := func(n s.Node, text string) {
		span := n.NodeSpan()
		if span.Document != tree.File.ID {
			return
		}
		edits = append(edits, edit{span.Start.ByteOffset, span.End.ByteOffset, text})
	}
	for x, r := range p.Calls {
		if x.Span.Document != tree.File.ID || r.View == nil {
			continue
		}
		v := r.View
		if Name(x.Path) != v.Name {
			replace(x.Path, v.Name)
		}
		for i, arg := range x.Args {
			if arg.Label.Text == "" && r.Slots[i] != v.Primary {
				start := arg.Value.NodeSpan().Start.ByteOffset
				edits = append(edits, edit{start, start, v.Labels[r.Slots[i]] + ": "})
			}
			if arg.Label.Text == "" || r.DateOp == arg.Label.Text {
				continue
			}
			label := v.Labels[r.Slots[i]]
			if arg.Label.Text != label {
				replace(arg.Label, label)
			}
		}
	}
	if len(edits) == 0 {
		return s.Format(tree)
	}
	sort.Slice(edits, func(i, j int) bool {
		if edits[i].start == edits[j].start {
			return edits[i].end > edits[j].end
		}
		return edits[i].start > edits[j].start
	})
	text := tree.File.Content
	for _, e := range edits {
		text = text[:e.start] + e.replacement + text[e.end:]
	}
	updated := s.Parse(source.NewFile(tree.File.ID, tree.File.URI, tree.File.Version, text))
	if len(Bind(updated).Diagnostics) > 0 {
		return s.Format(tree)
	}
	return s.Format(updated)
}
