package one

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

func words(name string) []string {
	var tokens strings.Builder
	for _, r := range name {
		if unicode.IsUpper(r) {
			tokens.WriteByte(' ')
		}
		tokens.WriteRune(unicode.ToLower(r))
	}
	return strings.Fields(tokens.String())
}
func distance(x, y string) int {
	a, b := []rune(strings.ToLower(x)), []rune(strings.ToLower(y))
	row := make([]int, len(b)+1)
	for i := range row {
		row[i] = i
	}
	for i, r := range a {
		prev := row[0]
		row[0] = i + 1
		for j, t := range b {
			cost := 0
			if r != t {
				cost = 1
			}
			prev, row[j+1] = row[j+1], min(row[j]+1, row[j+1]+1, prev+cost)
		}
	}
	return row[len(b)]
}

func (p *Program) nearest(name string) []*schema.OneAction {
	type hit struct {
		view  *schema.OneAction
		score int
	}
	if len(name) > 160 {
		return nil
	}
	var hits []hit
	keys := words(name)
	for _, v := range p.Catalog.Actions {
		if v.Structured || v.Action.CallableName == "rawAction" {
			continue
		}
		score := distance(name, v.Name)
		for _, alias := range v.Aliases {
			score = min(score, distance(name, alias))
		}
		// Match purpose and object against the same action documentation
		// that supplies discovery, including actions with unrelated spelling.
		spelling := score
		docs := v.Action.Docs
		titles := strings.ToLower(docs.Title + " " + v.Name + " " + strings.Join(v.Aliases, " "))
		corpus := titles + " " + strings.ToLower(docs.Category+" "+docs.Description)
		object := false
		for i, key := range keys {
			if len(key) > 2 && strings.Contains(corpus, key) {
				score -= 4
				if (i > 0 || len(keys) == 1) && strings.Contains(titles, key) {
					object = true
				}
			}
		}
		if spelling <= max(2, len(name)/3) || object && score <= len(name)/2 {
			hits = append(hits, hit{v, score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score < hits[j].score })
	var out []*schema.OneAction
	for _, h := range hits[:min(3, len(hits))] {
		out = append(out, h.view)
	}
	return out
}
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

func (p *Program) sourceText(n s.Node) string {
	span := n.NodeSpan()
	for _, m := range p.Modules {
		if m.Tree.File.ID == span.Document {
			return m.Tree.File.Content[span.Start.ByteOffset:span.End.ByteOffset]
		}
	}
	return ""
}

func (p *Program) localSuggestion(x *s.Call, r *Call, bad s.Diagnostic) string {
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
		arg := x.Args[i].Value
		if arg.NodeSpan() != bad.Span {
			args[k] = p.sourceText(arg)
		}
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
				param.TypeName = p.sourceText(r.Decl.Params[i].Type)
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
		return p.localSuggestion(x, r, bad)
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
		if slot < 0 {
			best := int(^uint(0) >> 1)
			for j, label := range v.Labels {
				if args[j] != "" {
					continue
				}
				score := distance(label, arg.Label.Text)
				if arg.Label.Text == "" {
					score = j
				}
				if score < best {
					best, slot = score, j
				}
			}
		}
		if slot < 0 || args[slot] != "" {
			continue
		}
		span := arg.Value.NodeSpan()
		args[slot] = p.sourceText(arg.Value)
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
		case "E_ONE_TYPE", "E_ONE_ENUM", "E_ONE_UNIT", "E_ONE_SETUP", "E_ONE_JSON", "E_ONE_REFERENCE":
			args[slot] = example(v.Action.Parameters[slot])
		case "E_ONE_DATE":
			replacement = `"2026-01-01 12:00"`
		case "E_ONE_POSITION", "E_ONE_ZERO":
			// Extra positional arguments need labels, not new values.
			if i < len(r.Slots) {
				replacement = "1"
			}
		case "E_ONE_NUMBER":
			replacement = strconv.Quote(text[start:end])
		case "E_ONE_OPTIONAL":
			replacement = "require(" + text[start:end] + ")"
		case "E_ONE_KEY":
			if idx, ok := arg.Value.(*s.Index); ok {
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
		if args[k] == "" || bad.Code == "E_ONE_UNIT" {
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
func (p *Program) explain(x *s.Call, r *Call) {
	cause := recover()
	if cause == nil {
		return
	}
	d, ok := cause.(s.Diagnostic)
	if !ok || p.validating || strings.Contains(d.Message, "\nTry ") || strings.Contains(d.Message, "No verified equivalent") {
		panic(cause)
	}
	if d.Code == "E_ONE_CALL" || d.Code == "E_ONE_PRINT" {
		matches := p.nearest(Name(x.Path))
		if d.Code == "E_ONE_PRINT" {
			if show, ok := p.Catalog.Lookup("show"); ok {
				matches = []*schema.OneAction{show}
			}
		}
		if detail, _ := p.detail(Name(x.Path)); detail != nil {
			matches = []*schema.OneAction{detail}
		}
		var names []string
		for _, m := range matches {
			names = append(names, m.Name)
		}
		if len(matches) == 0 {
			d.Message += " No verified equivalent was found. Check the One catalog."
		}
		if len(matches) > 0 {
			r.View = matches[0]
			d.Message += fmt.Sprintf(" Related actions include %s.", strings.Join(names, ", "))
		}
	}
	if hint := p.suggestion(x, r, d); hint != "" && hint != p.sourceText(x) && p.validRepair(x, hint) {
		d.Message += "\nTry " + hint
	}
	panic(d)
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
