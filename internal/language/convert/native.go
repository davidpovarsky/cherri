package convert

import (
	"encoding/base64"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"howett.net/plist"
)

// NativeRow contains wire values and the verified variant hint. No generated
// source in another dialect participates in this projection.
type NativeRow struct {
	Identifier, Variant, UUID, Name, Group string
	Params                                 map[string]any
}
type NativeDraft struct {
	Draft
	Exact   map[int]string
	Inlined map[int]bool
}
type projection struct {
	writer
	loops       syntax.LoopScope
	expanded    bool
	loopNames   map[string]string
	views       map[string][]*schema.OneAction
	names, vars map[string]string
	used        map[string]bool
	uses        map[string]int
}

func (p *projection) name(hint string) string {
	var b strings.Builder
	for _, r := range hint {
		if unicode.IsLetter(r) || r == '_' || b.Len() > 0 && unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	base := b.String()
	if base == "" || base == "_" {
		base = "value"
	}
	n := base
	for i := 2; p.used[n]; i++ {
		n = base + strconv.Itoa(i)
	}
	p.used[n] = true
	return n
}
func object(v any) map[string]any { m, _ := v.(map[string]any); return m }
func str(v any) string            { s, _ := v.(string); return s }
func walkRefs(v any, f func(string)) {
	switch x := v.(type) {
	case map[string]any:
		if id := str(x["OutputUUID"]); id != "" {
			f(id)
		}
		for _, v := range x {
			walkRefs(v, f)
		}
	case []any:
		for _, v := range x {
			walkRefs(v, f)
		}
	}
}
func (p *projection) attachment(m map[string]any) string {
	if m["Aggrandizements"] != nil {
		return ""
	}
	switch m["Type"] {
	case "ActionOutput":
		return p.names[str(m["OutputUUID"])]
	case "Variable":
		if n := p.loopNames[str(m["VariableName"])]; n != "" {
			return n
		}
		return p.vars[str(m["VariableName"])]
	case "ExtensionInput":
		return "ShortcutInput"
	case "Clipboard":
		return "Clipboard"
	case "CurrentDate":
		return "CurrentDate"
	}
	return ""
}
func (p *projection) value(v any) string {
	switch x := v.(type) {
	case string:
		return quote(x)
	case bool, int, int64, uint64:
		return fmt.Sprint(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case map[string]any:
		if y := x["Variable"]; y != nil {
			return p.value(y)
		}
		m := object(x["Value"])
		switch x["WFSerializationType"] {
		case "WFDictionaryFieldValue":
			var pairs []string
			items, ok := m["WFDictionaryFieldValueItems"].([]any)
			if !ok {
				return ""
			}
			for _, item := range items {
				entry := object(item)
				k, v := p.value(entry["WFKey"]), p.value(entry["WFValue"])
				if k == "" || v == "" {
					return ""
				}
				pairs = append(pairs, k+": "+v)
			}
			return "{" + strings.Join(pairs, ", ") + "}"
		case "WFTextTokenAttachment":
			return p.attachment(m)
		case "WFTextTokenString":
			a := object(m["attachmentsByRange"])
			var b strings.Builder
			b.WriteByte('"')
			pos := 0
			for _, r := range str(m["string"]) {
				if r == '\uFFFC' {
					name := p.attachment(object(a[fmt.Sprintf("{%d, 1}", pos)]))
					if name == "" {
						return ""
					}
					b.WriteString("{" + name + "}")
				} else {
					b.WriteString(escape.Replace(string(r)))
				}
				pos += utf16.RuneLen(r)
			}
			return b.String() + "\""
		}
	}
	return ""
}

func (p *projection) ordinary(r NativeRow) string {
	m := r.Params
	val := func(k string) string { return p.value(m[k]) }
	switch r.Identifier {
	case "is.workflow.actions.dictionary":
		if p.uses[r.UUID] > 0 {
			return val("WFItems")
		}
		return ""
	case "is.workflow.actions.list":
		items, _ := m["WFItems"].([]any)
		var elements []string
		for _, item := range items {
			v := p.value(object(item)["WFValue"])
			if v == "" {
				return ""
			}
			elements = append(elements, v)
		}
		if len(elements) > 0 && p.uses[r.UUID] > 0 {
			return "[" + strings.Join(elements, ", ") + "]"
		}
		return ""
	case "is.workflow.actions.getvariable", "is.workflow.actions.appendvariable":
		return ""
	case "is.workflow.actions.output":
		if len(m) > 1 {
			return ""
		}
		if v := val("WFOutput"); v != "" {
			return "output(" + v + ")"
		}
	case "is.workflow.actions.exit":
		if len(m) > 0 {
			return ""
		}
		return "stop()"
	case "is.workflow.actions.number":
		switch m["WFNumberActionNumber"].(type) {
		case int, int64, uint64, float64, string:
		default:
			return ""
		}
		return "number(" + quote(fmt.Sprint(m["WFNumberActionNumber"])) + ")"
	case "is.workflow.actions.math":
		op := str(m["WFMathOperation"])
		if op == "…" && m["WFScientificMathOperation"] == "Modulus" {
			op = "%"
		}
		if op == "×" {
			op = "*"
		} else if op == "÷" {
			op = "/"
		}
		a, b := val("WFInput"), val("WFMathOperand")
		if op == "%" {
			b = val("WFScientificMathOperand")
		}
		if strings.HasPrefix(a, "\"") || strings.HasPrefix(b, "\"") {
			return ""
		}
		if a != "" && b != "" && len(op) == 1 && strings.Contains("+-*/%", op) {
			expr := a + " " + op + " " + b
			if p.uses[r.UUID] == 0 {
				return "const " + p.name("result") + " = " + expr
			}
			return expr
		}
	case "is.workflow.actions.setvariable":
		name, v := str(m["WFVariableName"]), val("WFInput")
		if strings.HasPrefix(name, "__cherri_") {
			return ""
		}
		if name != "" && v != "" && p.uses[r.UUID] == 0 {
			if n := p.vars[name]; n != "" {
				return n + " = " + v
			}
			n := p.name(name)
			p.vars[name] = n
			return "var " + n + " = " + v
		}
		return ""
	}
	best, score := "", -1
	for _, view := range p.views[r.Identifier] {
		if strings.HasPrefix(view.Name, "debug") || view.Action.CompilerConstruct || r.Identifier == "is.workflow.actions.gettext" && view.Name != "text" {
			continue
		}
		a := view.Action
		var values []string
		ok := true
		rank := 0
		for k, v := range a.StaticParameters {
			if fmt.Sprint(m[k]) != fmt.Sprint(v) {
				ok = false
			}
		}
		for i, slot := range a.Parameters {
			v, has := m[slot.WireKey]
			if !has {
				if view.Required[i] {
					ok = false
				}
				continue
			}
			value := p.value(v)
			if value == "" {
				ok = false
				break
			}
			if i != view.Primary {
				value = view.Labels[i] + ": " + value
			}
			if i == view.Primary {
				values = append([]string{value}, values...)
			} else {
				values = append(values, value)
			}
			rank++
		}
		if r.Variant != "" && (r.Variant == a.ID || r.Variant == a.CallableName) {
			rank += 100
		}
		if ok && rank > score {
			score = rank
			best = renderCall(view.Name, view, a.Parameters, values, false)
		}
	}
	return best
}

func (p *projection) control(r NativeRow) string {
	m := r.Params
	menu := r.Identifier == "is.workflow.actions.choosefrommenu"
	switch fmt.Sprint(m["WFControlFlowMode"]) {
	case "2":
		return "}"
	case "1":
		if menu {
			return "item " + quote(str(m["WFMenuItemTitle"])) + ":"
		}
		return "} else {"
	case "0":
		v := p.value(m["WFInput"])
		switch r.Identifier {
		case "is.workflow.actions.conditional":
			if v == "" {
				return ""
			}
			code := fmt.Sprint(m["WFCondition"])
			op := map[string]string{"0": "<", "1": "<=", "2": ">", "3": ">=", "4": "==", "5": "!="}[code]
			for _, key := range []string{"WFNumberValue", "WFConditionalActionString", "WFDate"} {
				if rhs := p.value(m[key]); op != "" && rhs != "" {
					return "if " + v + " " + op + " " + rhs + " {"
				}
			}
		case "is.workflow.actions.repeat.count":
			if n := p.value(m["WFRepeatCount"]); n != "" {
				return "repeat " + p.loopNames["$index"] + " for " + n + " {"
			}
		case "is.workflow.actions.repeat.each":
			if v != "" {
				return "for " + p.loopNames["$item"] + " in " + v + " {"
			}
		case "is.workflow.actions.choosefrommenu":
			if prompt := p.value(m["WFMenuPrompt"]); prompt != "" {
				return "menu " + prompt + " {"
			}
		}
	}
	return ""
}

func (p *projection) wire(v any, key string) (string, error) {
	if key == "OutputUUID" {
		n := p.names[str(v)]
		if n == "" {
			return "", fmt.Errorf("missing OutputUUID producer")
		}
		return "native.ref(" + n + ")", nil
	}
	switch x := v.(type) {
	case map[string]any:
		if !p.expanded && key != "" && len(x) == 2 && x["WFSerializationType"] == "WFTextTokenAttachment" {
			m := object(x["Value"])
			if m["Type"] == "ActionOutput" && (len(m) == 2 || len(m) == 3 && m["OutputName"] != nil) {
				if n := p.names[str(m["OutputUUID"])]; n != "" {
					return "native.ref(" + n + ")", nil
				}
			}
		}
		var pairs []string
		for _, k := range slices.Sorted(maps.Keys(x)) {
			value, err := p.wire(x[k], k)
			if err != nil {
				return "", err
			}
			pairs = append(pairs, quote(k)+": "+value)
		}
		return "{" + strings.Join(pairs, ", ") + "}", nil
	case []any:
		var a []string
		for _, v := range x {
			item, err := p.wire(v, "")
			if err != nil {
				return "", err
			}
			a = append(a, item)
		}
		return "[" + strings.Join(a, ", ") + "]", nil
	case string:
		if !strings.ContainsRune(x, 0) {
			return quote(x), nil
		}
	case bool:
		return fmt.Sprint(x), nil
	case int, int64, uint64:
		if i, err := strconv.ParseUint(fmt.Sprint(x), 10, 53); err == nil {
			return fmt.Sprint(i), nil
		}
	}
	b, err := plist.Marshal(v, plist.BinaryFormat)
	if err != nil {
		return "", err
	}
	return "native.plist(" + quote(base64.StdEncoding.EncodeToString(b)) + ")", nil
}

func WriteNative(rows []NativeRow, exact map[int]string, noInline map[int]bool) (NativeDraft, error) {
	p := projection{loopNames: map[string]string{}, views: map[string][]*schema.OneAction{}, names: map[string]string{}, vars: map[string]string{}, used: map[string]bool{}, uses: map[string]int{}}
	p.catalog = schema.DefaultOneCatalog()
	for _, view := range p.catalog.Actions {
		p.views[view.Action.AppleIdentifier] = append(p.views[view.Action.AppleIdentifier], view)
	}
	for _, word := range strings.Fields("const var func if else repeat for in menu item return yield true false none native shortcut import export as setup action type ShortcutInput Clipboard CurrentDate") {
		p.used[word] = true
	}
	for _, r := range rows {
		walkRefs(r.Params, func(id string) { p.uses[id]++ })
	}
	for _, r := range rows {
		if p.uses[r.UUID] == 0 {
			continue
		}
		hint := r.Name
		if hint == "" || strings.HasPrefix(hint, "__cherri_") {
			hint = strings.TrimPrefix(r.Identifier, "is.workflow.actions.")
			best := -1
			for _, view := range p.views[r.Identifier] {
				if view.Action.CompilerConstruct || strings.HasPrefix(view.Name, "debug") {
					continue
				}
				score := 0
				for k, v := range view.Action.StaticParameters {
					if fmt.Sprint(r.Params[k]) != fmt.Sprint(v) {
						score = -1
						break
					}
					score++
				}
				if r.Variant != "" && (r.Variant == view.Action.ID || r.Variant == view.Action.CallableName) {
					score += 100
				}
				if score > best {
					hint = view.Name
					best = score
				}
			}
			if r.Identifier == "is.workflow.actions.gettext" {
				hint = "text"
			}
		}
		p.names[r.UUID] = p.name(hint)
	}
	d := NativeDraft{Exact: maps.Clone(exact), Inlined: map[int]bool{}}
	if d.Exact == nil {
		d.Exact = map[int]string{}
	}
	lines := make([]string, len(rows))
	groups := crossedScopes(rows)
	type scope struct{ vars, binders map[string]string }
	var stack []scope
	for i, r := range rows {
		if r.Group != "" {
			mode := fmt.Sprint(r.Params["WFControlFlowMode"])
			loop := r.Identifier == "is.workflow.actions.repeat.count" || r.Identifier == "is.workflow.actions.repeat.each"
			if mode == "0" {
				stack = append(stack, scope{maps.Clone(p.vars), maps.Clone(p.loopNames)})
				if loop {
					kind := syntax.CountLoop
					if r.Identifier == "is.workflow.actions.repeat.each" {
						kind = syntax.EachLoop
					}
					p.loops = p.loops.Enter(kind)
					idx, _ := p.loops.NativeName(p.loops.Index())
					p.loopNames["$index"] = p.name("index")
					p.loopNames[idx] = p.loopNames["$index"]
					if kind == syntax.EachLoop {
						item, _ := p.loops.NativeName(p.loops.Item())
						p.loopNames["$item"] = p.name("entry")
						p.loopNames[item] = p.loopNames["$item"]
					}
				}
			} else if len(stack) > 0 {
				prev := stack[len(stack)-1]
				p.vars = maps.Clone(prev.vars)
				if mode == "2" {
					if loop && len(p.loops) > 0 {
						p.loops = p.loops[:len(p.loops)-1]
					}
					p.loopNames = prev.binders
					stack = stack[:len(stack)-1]
				}
			}
			if d.Exact[i] == "" {
				lines[i] = p.control(r)
			}
			if lines[i] == "" || p.uses[r.UUID] > 0 {
				groups[r.Group] = "control shape or result"
				if d.Exact[i] != "" {
					groups[r.Group] = "control: " + d.Exact[i]
				}
			}
		} else if d.Exact[i] == "" {
			if i+1 < len(rows) && (r.Identifier == "is.workflow.actions.output" || r.Identifier == "is.workflow.actions.exit") && fmt.Sprint(rows[i+1].Params["WFControlFlowMode"]) == "<nil>" {
				d.Exact[i] = "terminal followed by actions"
				continue
			}
			lines[i] = p.ordinary(r)
			if lines[i] == "" {
				d.Exact[i] = "no matching call or wire codec"
				switch r.Identifier {
				case "is.workflow.actions.getvariable", "is.workflow.actions.appendvariable":
					d.Exact[i] = "explicit variable read or append"
				case "is.workflow.actions.setvariable":
					d.Exact[i] = "uninitialized, implicit or private variable"
				case "is.workflow.actions.math":
					d.Exact[i] = "non-numeric or scientific operands"
				case "is.workflow.actions.output", "is.workflow.actions.exit":
					d.Exact[i] = "response fields or nonstandard output"
				}
				if len(p.views[r.Identifier]) == 0 {
					d.Exact[i] = "no catalog call"
				}
			}
		}
	}
	depth := 0
	menuArm := map[string]bool{}
	for i, r := range rows {
		if reason := groups[r.Group]; reason != "" {
			d.Exact[i] = reason
		}
		line := lines[i]
		if d.Exact[i] != "" {
			if exact[i] == "exact reference envelope" {
				d.Exact[i] = exact[i]
			}
			m := maps.Clone(r.Params)
			if m == nil {
				m = map[string]any{}
			}
			delete(m, "UUID")
			delete(m, "CustomOutputName")
			delete(m, "GroupingIdentifier")
			p.expanded = exact[i] == "exact reference envelope"
			v, e := p.wire(m, "")
			if e != nil {
				return d, Problem{i + 1, e.Error()}
			}
			line = "native.action(" + quote(r.Identifier) + ", parameters: " + v + ")"
		} else if r.Group != "" {
			if menuArm[r.Group] {
				depth--
				menuArm[r.Group] = false
			}
			if line[0] == '}' {
				depth--
			}
			if depth < 0 {
				return d, Problem{i + 1, "unbalanced control group"}
			}
		} else if i > 0 && !noInline[i] && d.Exact[i-1] == "" && rows[i-1].Group == "" {
			prev := rows[i-1]
			name := p.names[prev.UUID]
			// The first argument has no earlier siblings whose effects could move.
			prefix, tail, call := strings.Cut(line, "(")
			if prefix == "show" && tail == `"{`+name+`}")` {
				tail = name + ")"
			}
			if call && p.uses[prev.UUID] == 1 && (tail == name+")" || strings.HasPrefix(tail, name+", ")) && strings.HasSuffix(lines[i-1], ")") && strings.HasPrefix(strings.TrimSpace(lines[i-1]), "const ") {
				_, expr, ok := strings.Cut(lines[i-1], " = ")
				if ok {
					line = prefix + "(" + expr + strings.TrimPrefix(tail, name)
					lines[i-1] = ""
					d.Inlined[i] = true
				}
			}
		}
		// An adjacent binding or assignment can use the producer directly.
		if i > 0 && d.Exact[i] == "" && d.Exact[i-1] == "" && !noInline[i] && r.Identifier == "is.workflow.actions.setvariable" {
			prev := rows[i-1]
			n := p.names[prev.UUID]
			if p.uses[prev.UUID] == 1 && strings.HasSuffix(line, " = "+n) && strings.HasPrefix(strings.TrimSpace(lines[i-1]), "const ") {
				_, expr, _ := strings.Cut(lines[i-1], " = ")
				line = strings.TrimSuffix(line, n) + expr
				lines[i-1] = ""
				d.Inlined[i] = true
			}
		}
		if n := p.names[r.UUID]; n != "" {
			line = "const " + n + " = " + line
		}
		lines[i] = strings.Repeat("    ", depth) + line
		if r.Group != "" && d.Exact[i] == "" && strings.HasPrefix(line, "item ") {
			menuArm[r.Group] = true
			depth++
		}
		if r.Group != "" && d.Exact[i] == "" && strings.HasSuffix(line, "{") {
			depth++
		}
	}
	for i, line := range lines {
		if line != "" {
			p.last = i
			p.put(i+1, line)
		}
	}
	p.Draft.Text = p.out.String()
	d.Draft = p.Draft
	return d, nil
}

// A native block can pass a magic variable outside the branch that created
// it. Such a binding cannot move into the lexical scope of a One block.
func crossedScopes(rows []NativeRow) map[string]string {
	groups := map[string]string{}
	scopes := map[string][]int{}
	var path []int
	for i, r := range rows {
		mode := fmt.Sprint(r.Params["WFControlFlowMode"])
		if r.Group != "" && len(path) > 0 && (mode == "1" || mode == "2") {
			path = path[:len(path)-1]
		}
		walkRefs(r.Params, func(id string) {
			for j, arm := range scopes[id] {
				if j >= len(path) || path[j] != arm {
					groups[rows[arm].Group] = "cross-scope binding"
				}
			}
		})
		if r.UUID != "" {
			scopes[r.UUID] = slices.Clone(path)
		}
		if r.Group != "" && (mode == "0" || mode == "1") {
			path = append(path, i)
		}
	}
	return groups
}
