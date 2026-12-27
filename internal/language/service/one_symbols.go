package service

import (
	"fmt"
	"sort"
	"strings"

	a "github.com/electrikmilk/cherri/internal/language/analysis/one"
	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

type oneLocal struct {
	name       s.Token
	typ        a.Type
	start, end int
}
type oneIndex struct {
	tree          *s.Program
	program       *a.Program
	locals        []oneLocal
	symbolsByName []DocumentSymbol
	refs          map[source.Span]s.Token
	defs          map[string]*s.Definition
	files         map[source.DocumentID]*source.File
	aliases       map[string]s.Token
}

func newOneIndex(tree *s.Program, p *a.Program) *oneIndex {
	x := &oneIndex{tree: tree, program: p, refs: map[source.Span]s.Token{}, defs: map[string]*s.Definition{}, files: map[source.DocumentID]*source.File{tree.File.ID: tree.File}, aliases: map[string]s.Token{}}
	for _, m := range p.Modules {
		x.files[m.Tree.File.ID] = m.Tree.File
	}
	for _, n := range tree.Body {
		switch d := n.(type) {
		case *s.Import:
			x.declare(d.Alias, DocumentSymbolModule)
			x.aliases[d.Alias.Text] = d.Alias
			if p.Root != nil {
				if m := p.Root.Imported(d.Alias.Text); m != nil {
					for _, n := range m.Tree.Body {
						if def, ok := n.(*s.Definition); ok && def.Exported {
							x.defs[d.Alias.Text+"."+def.Name.Text] = def
						}
					}
				}
			}
		case *s.Definition:
			x.defs[d.Name.Text] = d
			kind := DocumentSymbolFunction
			if d.Kind.Text == "enum" {
				kind = DocumentSymbolEnum
			}
			if d.Kind.Text == "type" {
				kind = DocumentSymbolType
			}
			x.declare(d.Name, kind)
			for _, m := range d.Members {
				x.declare(m.Name, DocumentSymbolConstant)
			}
			if d.Body != nil {
				for _, param := range d.Params {
					x.local(param.Name, DocumentSymbolVariable, d.Body.Span.Start.ByteOffset, d.Body.Span.End.ByteOffset)
				}
				x.sequence(d.Body.Body, d.Body.Span.End.ByteOffset)
			}
		case *s.Setup:
			x.local(d.Name, DocumentSymbolConstant, d.Span.End.ByteOffset, len(tree.File.Content))
		}
	}
	x.sequence(tree.Body, len(tree.File.Content))
	for n, t := range p.Symbols {
		if t.Span.Document != tree.File.ID {
			continue
		}
		switch v := n.(type) {
		case *s.Assignment:
			x.refs[v.Name.Span] = t
		case *s.Path:
			x.refs[v.Parts[0].Span] = t
		}
	}
	for c, r := range p.Calls {
		if c.Span.Document != tree.File.ID {
			continue
		}
		x.path(c.Path)
		if r.Decl != nil {
			x.refs[c.Path.Parts[len(c.Path.Parts)-1].Span] = r.Decl.Name
			for i, arg := range c.Args {
				if arg.Label.Text != "" {
					x.refs[arg.Label.Span] = r.Decl.Params[r.Slots[i]].Name
				}
			}
		}
		if b := c.Callback; b != nil {
			for _, t := range b.Names {
				x.local(t, DocumentSymbolVariable, b.Body.Span.Start.ByteOffset, b.Body.Span.End.ByteOffset)
			}
			x.sequence(b.Body.Body, b.Body.Span.End.ByteOffset)
		}
	}
	for n, t := range p.Types {
		if n.NodeSpan().Document != tree.File.ID {
			continue
		}
		switch v := n.(type) {
		case *s.Type:
			x.typePaths(v)
		case *s.EnumValue:
			x.enumRef(t.Enum, v.Name)
		case *s.Path:
			if len(v.Parts) > 1 {
				x.path(v)
				x.enumRef(t.Enum, v.Parts[len(v.Parts)-1])
			}
		}
	}
	sort.Slice(x.symbolsByName, func(i, j int) bool {
		return x.symbolsByName[i].Span.Start.ByteOffset < x.symbolsByName[j].Span.Start.ByteOffset
	})
	return x
}

func (x *oneIndex) enumRef(d *s.Definition, t s.Token) {
	if d != nil {
		for _, m := range d.Members {
			if m.Name.Text == t.Text {
				x.refs[t.Span] = m.Name
			}
		}
	}
}
func (x *oneIndex) path(v *s.Path) {
	name := ""
	for i, t := range v.Parts {
		if i != 0 {
			name += "."
		}
		name += t.Text
		if alias, ok := x.aliases[name]; ok {
			x.refs[t.Span] = alias
		}
		if d := x.defs[name]; d != nil {
			x.refs[t.Span] = d.Name
		}
	}
}
func (x *oneIndex) typePaths(v *s.Type) {
	for _, u := range v.Units {
		if u.Name != nil {
			x.path(u.Name)
		}
	}
}
func (x *oneIndex) declare(t s.Token, kind DocumentSymbolKind) {
	if t.Text == "" || t.Text == "_" {
		return
	}
	x.refs[t.Span] = t
	x.symbolsByName = append(x.symbolsByName, DocumentSymbol{Name: t.Text, Span: t.Span, Kind: kind})
}
func (x *oneIndex) local(t s.Token, kind DocumentSymbolKind, start, end int) {
	if t.Text == "_" {
		return
	}
	x.declare(t, kind)
	x.locals = append(x.locals, oneLocal{t, x.program.DeclarationTypes[t], start, end})
}
func (x *oneIndex) sequence(nodes []s.Node, end int) {
	for _, n := range nodes {
		switch v := n.(type) {
		case *s.Binding:
			kind := DocumentSymbolConstant
			if v.Kind.Text == "var" {
				kind = DocumentSymbolVariable
			}
			x.local(v.Name, kind, v.Span.End.ByteOffset, end)
			x.sequence([]s.Node{v.Value}, end)
		case *s.Assignment:
			x.sequence([]s.Node{v.Value}, end)
		case *s.Block:
			x.sequence(v.Body, v.Span.End.ByteOffset)
		case *s.If:
			x.sequence([]s.Node{v.Then, v.Else}, end)
		case *s.Loop:
			for _, t := range v.Names {
				x.local(t, DocumentSymbolVariable, v.Body.Span.Start.ByteOffset, v.Body.Span.End.ByteOffset)
			}
			x.sequence(v.Body.Body, v.Body.Span.End.ByteOffset)
		case *s.Menu:
			for _, arm := range v.Arms {
				x.sequence(arm.Body, arm.Span.End.ByteOffset)
			}
		}
	}
}

func (x *oneIndex) symbols() []DocumentSymbol {
	return append([]DocumentSymbol(nil), x.symbolsByName...)
}
func (x *oneIndex) target(off int) (source.Span, s.Token, bool) {
	for span, t := range x.refs {
		if span.Start.ByteOffset <= off && off < span.End.ByteOffset {
			return span, t, true
		}
	}
	return source.Span{}, s.Token{}, false
}
func (x *oneIndex) definition(off int) *DefinitionResult {
	_, t, ok := x.target(off)
	if !ok {
		return nil
	}
	span := t.Span
	if span.Document != x.tree.File.ID {
		f := x.files[span.Document]
		if f == nil {
			return nil
		}
		span.Document = source.DocumentID(oneURI(f))
	}
	return &DefinitionResult{URI: string(span.Document), Span: span}
}
func (x *oneIndex) lookup(name string) (oneSignature, bool) {
	if d := x.defs[name]; d != nil && (d.Body != nil || d.Descriptor != nil) {
		sig := oneDeclaredSignature(x.files[d.Span.Document], name, d)
		for i := range sig.params {
			p := &sig.params[i]
			if e := x.defs[p.typ]; e != nil {
				for _, m := range e.Members {
					p.members = append(p.members, "."+m.Name.Text)
				}
			}
		}
		return sig, true
	}
	return oneCatalogSignature(x.program.Registry, name)
}

func (x *oneIndex) hover(off int) *HoverResult {
	if span, t, ok := x.target(off); ok {
		if typ := x.program.DeclarationTypes[t]; typ.Name != "" {
			return &HoverResult{Span: span, Contents: t.Text + ": " + typ.String()}
		}
		for name, d := range x.defs {
			if d.Name == t {
				if sig, ok := x.lookup(name); ok {
					return oneSignatureHover(sig, span)
				}
			}
		}
		return &HoverResult{Span: span, Contents: t.Text}
	}
	for i, t := range x.tree.Tokens {
		if t.Span.Start.ByteOffset > off {
			break
		}
		if off >= t.Span.End.ByteOffset {
			continue
		}
		if i+1 < len(x.tree.Tokens) && x.tree.Tokens[i+1].Kind == "(" {
			if sig, ok := x.lookup(t.Text); ok {
				return oneSignatureHover(sig, t.Span)
			}
		}
		if i+1 < len(x.tree.Tokens) && x.tree.Tokens[i+1].Kind == ":" {
			if sig := x.signature(x.tree.Tokens[i+1].Span.End.ByteOffset); sig != nil && sig.ActiveParameter < len(sig.Parameters) {
				return &HoverResult{Span: t.Span, Contents: sig.Parameters[sig.ActiveParameter]}
			}
		}
		for n, typ := range x.program.Types {
			if idx, ok := n.(*s.Index); ok && idx.Span.Document == x.tree.File.ID && idx.Key.NodeSpan().Start.ByteOffset <= off && off < idx.Key.NodeSpan().End.ByteOffset {
				return &HoverResult{Span: idx.Key.NodeSpan(), Contents: typ.String()}
			}
		}
	}
	return nil
}
func oneSignatureHover(sig oneSignature, span source.Span) *HoverResult {
	h := sig.help(0)
	return &HoverResult{Span: span, Contents: h.Label + "\n\n" + h.Documentation}
}

func (d *oneDocument) rename(off int, name string) (string, []TextEdit, error) {
	if err := d.valid(); err != nil {
		return "", nil, err
	}
	x := d.facts()
	_, target, ok := x.target(off)
	if !ok || target.Span.Document != d.tree.File.ID {
		return "", nil, fmt.Errorf("choose a local One declaration")
	}
	scan := s.Scan(source.NewFile("", "", 0, name))
	if len(scan.Diagnostics) > 0 || len(scan.Tokens) != 2 || scan.Tokens[0].Text != name || (scan.Tokens[0].Kind != "ID" && scan.Tokens[0].Kind != "item") || name == "_" {
		return "", nil, fmt.Errorf("invalid One name")
	}
	var edits []TextEdit
	for span, t := range x.refs {
		if t == target {
			edits = append(edits, TextEdit{Span: span, NewText: name})
		}
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].Span.Start.ByteOffset < edits[j].Span.Start.ByteOffset })
	f := d.tree.File
	var b strings.Builder
	start := 0
	for _, edit := range edits {
		b.WriteString(f.Content[start:edit.Span.Start.ByteOffset])
		b.WriteString(name)
		start = edit.Span.End.ByteOffset
	}
	b.WriteString(f.Content[start:])
	updated := b.String()
	// Rebind to catch collisions, reserved names and missed argument labels.
	if p := oneAnalyze(s.Parse(source.NewFile(f.ID, f.URI, f.Version, updated))); len(p.Diagnostics) > 0 {
		return "", nil, fmt.Errorf("rename: %s", p.Diagnostics[0].Message)
	}
	return updated, edits, nil
}
