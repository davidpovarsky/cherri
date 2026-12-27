package service

import (
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/electrikmilk/cherri/internal/language/schema"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

type oneCallSite struct {
	sig     oneSignature
	active  int
	used    map[string]bool
	labeled bool
}

func (x *oneIndex) before(off int) []s.Token {
	ts := x.tree.Tokens
	i := sort.Search(len(ts), func(i int) bool { return ts[i].Span.Start.ByteOffset >= off })
	return ts[:i]
}

// Work on original tokens, including ones discarded during parser recovery.
// A comma inside a collection, nested call or interpolation starts no slot.
func (x *oneIndex) callSite(off int) *oneCallSite {
	ts := x.before(off)
	depth := 0
	var commas []int
	for i := len(ts) - 1; i >= 1; i-- {
		switch ts[i].Kind {
		case ")", "]", "}", "END", "CLOSE":
			depth++
		case "OPEN", "HOLE", "{", "[":
			if depth > 0 {
				depth--
			}
		case ",":
			if depth == 0 {
				commas = append(commas, i)
			}
		case "(":
			if depth > 0 {
				depth--
				continue
			}
			name := ts[i-1].Text
			if i >= 3 && ts[i-2].Kind == "." {
				name = ts[i-3].Text + "." + name
			}
			sig, ok := x.lookup(name)
			if i >= 2 && ts[i-2].Kind == "trigger" {
				sig, ok = oneTriggerSignature(name)
			}
			if !ok {
				continue
			}
			site := &oneCallSite{sig: sig, used: map[string]bool{}}
			for j := len(commas); j >= 0; j-- {
				start := i + 1
				if j < len(commas) {
					start = commas[j] + 1
				}
				labeled := start+1 < len(ts) && ts[start+1].Kind == ":"
				if j == 0 {
					site.labeled = labeled
				}
				// An operation label selects the magnitude form. The same wire
				// slots take text and a quantity in the long form.
				if labeled && slices.Contains(sig.operations, ts[start].Text) {
					quantity := start+2 < len(ts) && ts[start+2].Text == "qty"
					for k := range sig.params {
						p := &sig.params[k]
						switch p.label {
						case "operation":
							p.label, p.typ, p.members = ts[start].Text, "Number | Quantity", nil
						case "unit":
							p.typ, p.members = "CalendarUnit", sig.units
							if quantity {
								site.used[p.label] = true
							}
						}
					}
					if j != 0 {
						site.used["operation"] = true
					}
				}
				for k, p := range sig.params {
					if labeled && (p.label == ts[start].Text || p.label == sig.aliases[ts[start].Text]) || !labeled && !site.used[p.label] {
						if j == 0 {
							site.active = k
						} else {
							site.used[p.label] = true
						}
						break
					}
				}
			}
			return site
		}
	}
	return nil
}

func (x *oneIndex) signature(off int) *SignatureHelpResult {
	if c := x.callSite(off); c != nil {
		return c.sig.help(c.active)
	}
	return nil
}

func oneIdentRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r) || r == '_'
}
func onePrefix(text string, off int) (int, int) {
	start, end := off, off
	for start > 0 {
		r, n := utf8.DecodeLastRuneInString(text[:start])
		if !oneIdentRune(r) {
			break
		}
		start -= n
	}
	for end < len(text) {
		r, n := utf8.DecodeRuneInString(text[end:])
		if !oneIdentRune(r) {
			break
		}
		end += n
	}
	return start, end
}

// Only constant names are suggested for a bracket read. Quoting as raw
// One text keeps braces and backslashes literal, even for unfinished keys.
func (x *oneIndex) fields(off int) ([]CompletionItem, bool) {
	f := x.tree.File
	ts := x.before(off)
	for i := len(ts) - 1; i >= 1 && i >= len(ts)-3; i-- {
		if ts[i].Kind != "[" {
			continue
		}
		start := ts[i].Span.End.ByteOffset
		raw := strings.TrimLeft(f.Content[start:off], " \t")
		start = off - len(raw)
		if raw != "" && raw[0] != '"' && raw[0] != '\'' {
			return nil, false
		}
		end := off
		if raw != "" {
			if j := strings.IndexByte(f.Content[off:], raw[0]); j >= 0 && !strings.ContainsAny(f.Content[off:off+j], "\r\n]") {
				end += j + 1
			}
		}
		span := f.SpanForOffsets(start, end)
		for _, v := range x.locals {
			if v.name.Text != ts[i-1].Text || v.start > off || v.end < off || v.typ.Fields == nil {
				continue
			}
			var items []CompletionItem
			for key, typ := range v.typ.Fields {
				if !strings.HasPrefix(key, strings.TrimLeft(raw, "'\"")) {
					continue
				}
				if v.typ.Keys[key] {
					typ = typ.Maybe()
				}
				insert := "'" + strings.ReplaceAll(key, "'", "''") + "'"
				if end == len(f.Content) || f.Content[end] != ']' {
					insert += "]"
				}
				items = append(items, CompletionItem{Label: key, Kind: CompletionKindParameter, Detail: typ.String(), InsertText: insert, TextEdit: &TextEdit{Span: span, NewText: insert}})
			}
			sort.Slice(items, func(i, j int) bool { return items[i].Label < items[j].Label })
			return items, true
		}
	}
	return nil, false
}

var oneActions = sync.OnceValue(func() map[string]string {
	reg := schema.DefaultRegistry()
	out := map[string]string{}
	for _, act := range schema.DefaultOneCatalog().Actions {
		if sig, ok := oneCatalogSignature(reg, act.Name); ok {
			out[sig.name] = sig.help(0).Label
		}
	}
	// Constructors and predicates live in the One binder, outside Apple actions.
	for _, name := range strings.Fields("Ask qty color present empty require number isToday contains beginsWith endsWith between") {
		if sig, ok := oneCatalogSignature(reg, name); ok {
			out[name] = sig.help(0).Label
		}
	}
	return out
})

func (x *oneIndex) complete(off int) []CompletionItem {
	f := x.tree.File
	for _, comment := range x.tree.Comments {
		if off >= comment.Span.Start.ByteOffset && (off < comment.Span.End.ByteOffset || off == comment.Span.End.ByteOffset && strings.HasPrefix(comment.Text, "//")) {
			return nil
		}
	}
	if fields, ok := x.fields(off); ok {
		return fields
	}
	start, end := onePrefix(f.Content, off)
	prefix := f.Content[start:off]
	span := f.SpanForOffsets(start, end)
	ts := x.before(start)
	last := len(ts) - 1
	if last >= 0 {
		t := ts[last]
		if t.Kind == "OPEN" || t.Kind == "CHUNK" || t.Kind == "RAW" && off < t.Span.End.ByteOffset {
			return nil
		}
	}
	var items []CompletionItem
	add := func(label, insert, detail string, kind CompletionItemKind) {
		if strings.HasPrefix(strings.TrimPrefix(label, "."), prefix) {
			items = append(items, CompletionItem{Label: label, Kind: kind, Detail: detail, InsertText: insert, TextEdit: &TextEdit{Span: span, NewText: insert}})
		}
	}
	if last >= 0 && ts[last].Kind == "trigger" {
		for _, entry := range schema.NativeTriggerCatalog() {
			add(entry.Family, entry.Family, "trigger", CompletionKindFunction)
		}
		return items
	}
	dot := last >= 0 && ts[last].Kind == "."
	if dot && last > 0 {
		base := ts[last-1].Text
		if last >= 3 && ts[last-1].Kind == "=" && ts[last-3].Kind == ":" {
			base = ts[last-2].Text
		}
		if _, ok := x.aliases[base]; ok {
			for name, d := range x.defs {
				if strings.HasPrefix(name, base+".") {
					if sig, ok := x.lookup(name); ok {
						add(d.Name.Text, d.Name.Text, sig.help(0).Label, CompletionKindFunction)
					} else {
						add(d.Name.Text, d.Name.Text, d.Kind.Text, CompletionKindType)
					}
				}
			}
		}
		if d := x.defs[base]; d != nil {
			for _, m := range d.Members {
				add(m.Name.Text, m.Name.Text, base, CompletionKindEnum)
			}
		}
	}
	if c := x.callSite(start); c != nil && len(c.sig.params) > 0 {
		active := c.sig.params[c.active]
		if !dot && !c.labeled && last >= 0 && (ts[last].Kind == "," || ts[last].Kind == "(") {
			if !c.used["operation"] {
				for _, op := range c.sig.operations {
					add(op, op+": ", "Number or Quantity", CompletionKindParameter)
				}
			}
			for _, p := range c.sig.params {
				if !p.positional && !c.used[p.label] {
					insert := p.label + ": "
					if strings.HasPrefix(strings.TrimSpace(f.Content[end:]), ":") {
						insert = p.label
					}
					add(p.label, insert, p.typ, CompletionKindParameter)
				}
			}
		}
		if active.positional || c.labeled {
			for _, m := range active.members {
				insert := m
				if dot {
					if !strings.HasPrefix(m, ".") {
						continue
					}
					insert = m[1:]
				}
				add(m, insert, active.typ, CompletionKindEnum)
			}
		}
	}
	if !dot {
		for _, v := range x.locals {
			if v.start <= off && off <= v.end {
				add(v.name.Text, v.name.Text, v.typ.String(), CompletionKindVariable)
			}
		}
		for name := range x.aliases {
			add(name, name, "module", CompletionKindVariable)
		}
		for name := range x.defs {
			if !strings.Contains(name, ".") {
				if sig, ok := x.lookup(name); ok {
					add(name, name, sig.help(0).Label, CompletionKindFunction)
				}
			}
		}
		for name, label := range oneActions() {
			if strings.HasPrefix(name, prefix) {
				add(name, name, label, CompletionKindFunction)
				continue
			}
			if v, ok := schema.DefaultOneCatalog().Lookup(name); ok {
				for _, alias := range v.Aliases {
					if strings.HasPrefix(alias, prefix) {
						items = append(items, CompletionItem{Label: name, Kind: CompletionKindFunction, Detail: label, InsertText: name, TextEdit: &TextEdit{Span: span, NewText: name}})
						break
					}
				}
			}
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Kind != items[j].Kind {
			return items[i].Kind > items[j].Kind
		}
		return items[i].Label < items[j].Label
	})
	return items
}
