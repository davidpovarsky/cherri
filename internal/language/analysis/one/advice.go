package one

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

func example(p schema.ParameterSchema) string {
	if p.TypeName == "Quantity" {
		unit := "min"
		if len(p.EnumValues) > 0 {
			unit = p.EnumValues[0]
		}
		return "qty(1, " + strconv.Quote(unit) + ")"
	}
	if p.Label == "list" || p.Variadic {
		return `["item"]`
	}
	if len(p.EnumValues) > 0 {
		return strconv.Quote(p.EnumValues[0])
	}
	switch p.TypeName {
	case "Number", "number":
		return "1"
	case "Bool", "bool":
		return "true"
	case "Date":
		return "currentDate()"
	case "Image":
		return "selectPhotos()"
	case "File":
		return "selectFile()"
	}
	if strings.HasPrefix(p.TypeName, "List<") {
		return `["item"]`
	}
	if strings.HasPrefix(p.TypeName, "Map<") {
		return `{"key": "value"}`
	}
	return strconv.Quote(p.Label)
}

// A guessed property getter can often be expressed by a catalog detail
// action. Only use an exact enum member in the matching domain.
func (p *Program) detail(name string) (*schema.OneAction, string) {
	for _, v := range p.Catalog.Actions {
		domain, ok := strings.CutSuffix(v.Name, "Detail")
		if !ok || !strings.HasPrefix(name, domain) {
			continue
		}
		k, ok := v.LabelAliases["detail"]
		if !ok {
			continue
		}
		for _, item := range v.Action.Parameters[k].EnumValues {
			if strings.EqualFold("get"+member(item), name) || strings.EqualFold(domain+member(item), name) {
				return v, "." + member(item)
			}
		}
	}
	return nil, ""
}

// SourceText returns the original spelling in the node’s own module.
func (p *Program) SourceText(n s.Node) string {
	span := n.NodeSpan()
	for _, m := range p.Modules {
		if m.Tree.File.ID == span.Document {
			return m.Tree.File.Content[span.Start.ByteOffset:span.End.ByteOffset]
		}
	}
	return ""
}

func (p *Program) localSuggestion(x *s.Call, r *Call) string {
	labels := intrinsic(r.Name)
	if r.Decl != nil {
		for _, param := range r.Decl.Params {
			labels = append(labels, param.Name.Text)
		}
	} else if labels == nil || strings.HasPrefix(r.Name, "native.") {
		return ""
	}
	args := make([]string, len(labels))
	for i, k := range r.Slots {
		args[k] = p.SourceText(x.Args[i].Value)
	}
	var values []string
	for i, label := range labels {
		value := args[i]
		if value == "" {
			param := schema.ParameterSchema{Label: label}
			if r.Decl != nil {
				if r.Decl.Params[i].Default != nil {
					continue
				}
				param.TypeName = p.SourceText(r.Decl.Params[i].Type)
			}
			value = example(param)
			switch r.Name {
			case "qty":
				value = []string{"1", `"min"`}[i]
			case "color":
				value = "1"
			case "number":
				value = `"1"`
			case "isToday":
				value = "currentDate()"
			case "between":
				value = []string{"1", "0", "2"}[i]
			}
		}
		if i != 0 && r.Name != "color" && r.Name != "qty" {
			value = label + ": " + value
		}
		values = append(values, value)
	}
	return r.Name + "(" + strings.Join(values, ", ") + ")"
}

func (p *Program) suggestion(x *s.Call, r *Call, bad s.Diagnostic) string {
	v := r.View
	if v == nil {
		return p.localSuggestion(x, r)
	}
	args := map[int]string{}
	for i, arg := range x.Args {
		slot := -1
		if i < len(r.Slots) {
			slot = r.Slots[i]
		} else if arg.Label.Text != "" {
			if k, ok := v.LabelAliases[arg.Label.Text]; ok {
				slot = k
			}
		} else if i == 0 {
			slot = v.Primary
		}
		if slot < 0 || args[slot] != "" {
			return ""
		}
		span := arg.Value.NodeSpan()
		args[slot] = p.SourceText(arg.Value)
		if bad.Span.Document != span.Document || bad.Span.Start.ByteOffset < span.Start.ByteOffset || bad.Span.End.ByteOffset > span.End.ByteOffset {
			continue
		}
		start, end := bad.Span.Start.ByteOffset-span.Start.ByteOffset, bad.Span.End.ByteOffset-span.Start.ByteOffset
		text := args[slot]
		if end > len(text) {
			continue
		}
		replacement := ""
		switch bad.Code {
		case "E_ONE_DATE":
			if _, literal := Text(arg.Value); !literal {
				return ""
			}
			replacement = `"2026-01-01 12:00"`
		case "E_ONE_POSITION", "E_ONE_ZERO":
			// Extra positional arguments need labels, not new values.
			if _, err := strconv.ParseFloat(text[start:end], 64); err != nil {
				return ""
			}
			if i < len(r.Slots) {
				replacement = "1"
			}
		case "E_ONE_NUMBER":
			if _, err := strconv.ParseFloat(text[start:end], 64); err != nil {
				return ""
			}
			replacement = strconv.Quote(text[start:end])
		case "E_ONE_KEY":
			if idx, ok := arg.Value.(*s.Index); ok && !strings.Contains(text[start:end], "(") {
				var keys []string
				for key := range p.Types[idx.Base].Fields {
					keys = append(keys, key)
				}
				sort.Strings(keys)
				if len(keys) > 0 {
					replacement = strconv.Quote(keys[0])
				}
			}
		}
		if replacement != "" {
			args[slot] = text[:start] + replacement + text[end:]
		}
	}
	if bad.Code == "E_ONE_CALL" {
		if detail, member := p.detail(Name(x.Path)); detail == v {
			args[v.LabelAliases["detail"]] = member
		}
	}
	if r.Magnitude >= 0 && r.DateOp != "" {
		k := v.LabelAliases["unit"]
		if args[k] == "" {
			args[k] = ".days"
		}
	}
	var values []string
	for j := -1; j < len(v.Labels); j++ {
		k := j
		if j < 0 {
			k = v.Primary
		} else if j == v.Primary {
			continue
		}
		if k < 0 {
			continue
		}
		val := args[k]
		if val == "" && !v.Required[k] {
			continue
		}
		if val == "" {
			val = v.Examples[v.Action.Parameters[k].Label]
			if val == "" {
				val = example(v.Action.Parameters[k])
			}
		}
		if k != v.Primary {
			label := v.Labels[k]
			if label == "operation" && r.DateOp != "" {
				label = r.DateOp
			}
			val = label + ": " + val
		}
		values = append(values, val)
	}
	result := v.Name + "(" + strings.Join(values, ", ") + ")"
	if v.Action.ScopedBlock && !v.Action.ScopedBlockOptional {
		result += ` do { yield "value" }`
	}
	return result
}

// A single insertion, deletion, substitution or adjacent transposition.
// Comparing runes avoids treating a Hebrew letter as several edits.
func NearSpelling(left, right string) bool {
	a, b := []rune(left), []rune(right)
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 || len(a) == 0 {
		return false
	}
	for len(a) > 0 && a[0] == b[0] {
		a, b = a[1:], b[1:]
	}
	if len(a) < len(b) {
		return string(a) == string(b[1:])
	}
	if len(a) == 0 {
		return false
	}
	return string(a[1:]) == string(b[1:]) || len(a) > 1 && a[0] == b[1] && a[1] == b[0] && string(a[2:]) == string(b[2:])
}

// Edit only the disputed spelling. Rebuilding from parameter order could
// silently move or lose nested calls, comments, and callbacks.
func (p *Program) edit(x *s.Call, r *Call, d s.Diagnostic) (source.Span, string) {
	v := r.View
	if v == nil {
		return source.Span{}, ""
	}
	switch d.Code {
	case "E_ONE_CALL":
		if detail, _ := p.detail(Name(x.Path)); detail == nil {
			return x.Path.Span, v.Name
		}
	case "E_ONE_MISSING":
		if v.Name == "output" && len(x.Args) == 0 && x.Callback == nil {
			return x.Span, `output("output")`
		}
	case "E_ONE_LABEL", "E_ONE_POSITION":
		if len(r.Slots) >= len(x.Args) || len(v.Operations) > 0 {
			return source.Span{}, ""
		}
		arg := x.Args[len(r.Slots)]
		var choices []string
		for k, label := range v.Labels {
			if k == v.Primary || slices.Contains(r.Slots, k) {
				continue
			}
			if d.Code == "E_ONE_POSITION" || NearSpelling(arg.Label.Text, label) {
				choices = append(choices, label)
			}
		}
		if len(choices) == 1 {
			span := arg.Value.NodeSpan()
			span.End = span.Start
			if d.Code == "E_ONE_LABEL" {
				span.Start = arg.Label.Span.Start
				if strings.TrimSpace(p.SourceText(arg)[len(arg.Label.Text):span.End.ByteOffset-span.Start.ByteOffset]) != ":" {
					return arg.Label.Span, choices[0]
				}
			}
			return span, choices[0] + ": "
		}
	case "E_ONE_UNIT":
		for _, arg := range x.Args {
			if enum, ok := arg.Value.(*s.EnumValue); ok && enum.Span == d.Span {
				if unit := v.UnitAliases[strings.TrimSuffix(enum.Name.Text, "s")]; unit != "" {
					return d.Span, "." + unit
				}
			}
		}
	}
	return source.Span{}, ""
}

func (p *Program) explain(x *s.Call, r *Call) {
	cause := recover()
	if cause == nil {
		return
	}
	d, ok := cause.(s.Diagnostic)
	if !ok || p.validating || p.explained {
		panic(cause)
	}
	// The receiving slot knows which units are meaningful. Let its
	// handler annotate a rejected quantity literal.
	if r.Name == "qty" && d.Code == "E_ONE_UNIT" {
		panic(d)
	}
	p.explained = true
	name := Name(x.Path)
	if d.Code == "E_ONE_CALL" {
		query := name
		for _, arg := range x.Args {
			if member, ok := arg.Value.(*s.EnumValue); ok {
				query += " " + member.Name.Text
			}
		}
		hits := p.Catalog.Search(query, 3)
		for _, h := range hits {
			d.Message += "\n  " + h.Signature()
		}
		if detail, _ := p.detail(name); detail != nil {
			r.View = detail
		} else {
			var choice *schema.OneAction
			for _, v := range p.Catalog.Actions {
				if v.Structured {
					continue
				}
				if NearSpelling(name, v.Name) || slices.ContainsFunc(v.Aliases, func(alias string) bool { return NearSpelling(name, alias) }) {
					if choice != nil {
						choice = nil
						break
					}
					choice = v
				}
			}
			if choice == nil {
				d.Message += "\nNo verified equivalent was found. Check the One catalog."
				panic(d)
			}
			r.View = choice
		}
	}
	if d.Code == "E_ONE_PRINT" {
		r.View, _ = p.Catalog.Lookup("show")
	}
	if span, text := p.edit(x, r, d); text != "" {
		src := p.SourceText(x)
		hint := src[:span.Start.ByteOffset-x.Span.Start.ByteOffset] + text + src[span.End.ByteOffset-x.Span.Start.ByteOffset:]
		if p.validRepair(x, hint) {
			p.Repair.Span, p.Repair.Text = span, text
			d.Message += "\nTry " + hint
			panic(d)
		}
	}
	if v := r.View; v != nil && (d.Code == "E_ONE_LABEL" || d.Code == "E_ONE_POSITION" || d.Code == "E_ONE_DUPLICATE") {
		d.Message += "\n" + v.Signature()
		for _, other := range p.Catalog.Actions {
			if other != v && v.Action.AppleIdentifier != "" && other.Action.AppleIdentifier == v.Action.AppleIdentifier && !other.Structured {
				d.Message += "\n" + other.Signature()
			}
		}
	}
	// Examples with invented operands are teaching material only.
	switch d.Code {
	case "E_ONE_CALL", "E_ONE_MISSING", "E_ONE_PRINT", "E_ONE_DATE", "E_ONE_ZERO", "E_ONE_KEY", "E_ONE_NUMBER":
	case "E_ONE_POSITION":
		if len(x.Args) != len(r.Slots) {
			panic(d)
		}
	case "E_ONE_UNIT":
		d.Message += p.quantityChoices(x, r, d.Span)
		panic(d)
	default:
		panic(d)
	}
	if x.Callback == nil && (r.View != nil || len(r.Slots) == len(x.Args)) {
		hint := p.suggestion(x, r, d)
		if hint != "" && hint != p.SourceText(x) && p.keepsCalls(x, hint) && p.validRepair(x, hint) {
			d.Message += "\nSyntax example only. Choose your own values.\nTry " + hint
		}
	}
	panic(d)
}

// Show every duration choice as an illustration. A non-time unit
// carries no evidence about the scale the author intended.
func (p *Program) quantityChoices(x *s.Call, r *Call, span source.Span) string {
	if r.View == nil {
		return ""
	}
	for i, k := range r.Slots {
		param := r.Action.Parameters[k]
		q, ok := x.Args[i].Value.(*s.Call)
		if !ok || Name(q.Path) != "qty" || len(q.Args) != 2 || q.Args[1].Value.NodeSpan() != span || param.TypeName != "Quantity" {
			continue
		}
		choices := " Allowed units: " + strings.Join(param.EnumValues, ", ") + "."
		unit, ok := Text(q.Args[1].Value)
		calendar, _ := p.Registry.LookupEnum("dateUnit")
		dates, _ := p.Catalog.Lookup("adjustDate")
		if !ok || param.EnumName != "timeDuration" || slices.Contains(calendar, unit) || dates != nil && dates.UnitAliases[strings.TrimSuffix(unit, "s")] != "" {
			return choices
		}
		original := p.SourceText(x)
		var examples []string
		for _, choice := range param.EnumValues {
			hint := original[:span.Start.ByteOffset-x.Span.Start.ByteOffset] + strconv.Quote(choice) + original[span.End.ByteOffset-x.Span.Start.ByteOffset:]
			if p.validRepair(x, hint) {
				examples = append(examples, hint)
			}
		}
		if len(examples) == 0 {
			return choices
		}
		last := len(examples) - 1
		return choices + "\nSyntax example only. Choose the intended duration.\n" + strings.Join(examples[:last], "\n") + "\nTry " + examples[last]
	}
	return ""
}

// Examples may add a required argument, but may never delete or move
// the author's nested calls. Compare tokenized callees, including holes.
func (p *Program) keepsCalls(x *s.Call, hint string) bool {
	calls := func(text string) []string {
		ts := s.Scan(source.NewFile("example", "example", 1, text)).Tokens
		var names []string
		for i, t := range ts {
			if i > 0 && t.Kind == "(" && ts[i-1].Kind == "ID" {
				names = append(names, ts[i-1].Text)
			}
		}
		return names
	}
	before, after := calls(p.SourceText(x)), calls(hint)
	if len(before) < 2 {
		return true
	}
	return len(after) > 0 && slices.Equal(before[1:], after[1:])
}

// Check the replacement in its own lexical context, once, without producing
// another suggestion while checking a diagnostic.
func (p *Program) validRepair(x *s.Call, hint string) bool {
	for _, m := range p.Modules {
		f := m.Tree.File
		if x.Span.Document != f.ID {
			continue
		}
		content := f.Content[:x.Span.Start.ByteOffset] + hint + f.Content[x.Span.End.ByteOffset:]
		tree := s.Parse(source.NewFile(f.ID, f.URI, f.Version, content))
		q := checkProgram(tree, true)
		if len(q.Diagnostics) == 0 {
			return true
		}
		issue := q.Diagnostics[0]
		return issue.Span.Document == f.ID && issue.Span.Start.ByteOffset >= x.Span.Start.ByteOffset+len(hint)
	}
	return false
}
