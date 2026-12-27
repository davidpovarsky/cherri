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

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"howett.net/plist"
)

// NativeRow contains wire values and the verified variant hint. No generated
// source in another dialect participates in this projection.
type NativeRow struct {
	Cities                                 []string
	Identifier, Variant, UUID, Name, Group string
	Params                                 map[string]any
}
type NativeDraft struct {
	Dispatch *backend.OneDispatch
	Draft
	Exact     map[int]string
	Inlined   map[int]bool
	Variables map[string]string
}
type projection struct {
	writer
	loops       syntax.LoopScope
	expanded    bool
	callPayload bool
	loopNames   map[string]string
	views       map[string][]*schema.OneAction
	names, vars map[string]string
	used        map[string]bool
	uses        map[string]int
}

func (p *projection) name(hint string) string {
	hint = cleanName(hint)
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
	if chain, ok := m["Aggrandizements"].([]any); ok {
		plain := maps.Clone(m)
		delete(plain, "Aggrandizements")
		v := p.attachment(plain)
		if v == "" {
			return ""
		}
		for _, step := range chain {
			a := object(step)
			if a["Type"] == "WFPropertyVariableAggrandizement" && v == "Device" && str(a["PropertyName"]) != "" {
				v += "[" + quote(str(a["PropertyName"])) + "]"
				continue
			}
			if a["Type"] != "WFDictionaryValueVariableAggrandizement" || str(a["DictionaryKey"]) == "" {
				return ""
			}
			v += "[" + quote(str(a["DictionaryKey"])) + "]"
		}
		return v
	}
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
	case "DeviceDetails":
		return "Device"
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
		if x["WFColorRepresentationType"] == "WFColorRepresentationTypeCGColor" {
			var parts []string
			for _, k := range []string{"redComponent", "greenComponent", "blueComponent", "alphaComponent"} {
				v := p.value(x[k])
				if v == "" {
					v = "0"
				}
				parts = append(parts, v)
			}
			return "color(" + strings.Join(parts, ", ") + ")"
		}
		if y := x["Variable"]; y != nil {
			return p.value(y)
		}
		m := object(x["Value"])
		switch x["WFSerializationType"] {
		case "WFDictionarySubstitutableParameterState", "WFNumberSubstitutableState", "WFArraySubstitutableParameterState", "WFDictionaryFieldValueSubstitutableState":
			return p.value(x["Value"])
		case "WFArrayParameterState":
			items, _ := x["Value"].([]any)
			var values []string
			for _, item := range items {
				v := p.value(object(item)["WFValue"])
				if p.callPayload && fmt.Sprint(object(item)["WFItemType"]) == "3" && strings.HasPrefix(v, "\"") {
					if n, err := strconv.ParseFloat(strings.Trim(v, "\""), 64); err == nil {
						v = strconv.FormatFloat(n, 'f', -1, 64)
					}
				}
				if v == "" {
					return ""
				}
				values = append(values, v)
			}
			return "[" + strings.Join(values, ", ") + "]"
		case "WFQuantityFieldValue":
			if ref := object(m["Magnitude"]); ref != nil && str(m["Unit"]) != "" {
				if v := p.attachment(ref); v != "" {
					return "qty(" + v + ", " + quote(str(m["Unit"])) + ")"
				}
			}
			magnitude := fmt.Sprint(m["Magnitude"])
			if _, err := strconv.ParseFloat(magnitude, 64); err == nil && str(m["Unit"]) != "" {
				return "qty(" + magnitude + ", " + quote(str(m["Unit"])) + ")"
			}
		case "WFDictionaryFieldValue":
			if m["WFSerializationType"] != nil {
				return p.value(m)
			}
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
				if fmt.Sprint(entry["WFItemType"]) == "3" && strings.HasPrefix(v, "\"") {
					if n, err := strconv.ParseFloat(strings.Trim(v, "\""), 64); err == nil {
						v = strconv.FormatFloat(n, 'f', -1, 64)
					}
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
	case "is.workflow.actions.runworkflow":
		if object(m["WFWorkflow"])["isSelf"] == true {
			return "runSelf(" + val("WFInput") + ")"
		}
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
			if literal, ok := item.(string); ok {
				v = quote(literal)
			}
			if v == "" {
				return ""
			}
			elements = append(elements, v)
		}
		if len(elements) > 0 && p.uses[r.UUID] > 0 {
			return "[" + strings.Join(elements, ", ") + "]"
		}
		return ""
	case "is.workflow.actions.calculateexpression":
		if formula := val("Input"); formula != "" {
			return "calculateExpression(" + formula + ")"
		}
		return ""
	case "is.workflow.actions.getvariable":
		if v := val("WFVariable"); v != "" {
			if p.uses[r.UUID] > 0 && object(object(m["WFVariable"])["Value"])["Type"] == "Variable" && p.vars[str(object(object(m["WFVariable"])["Value"])["VariableName"])] == v {
				return v
			}
			return "getVariable(" + v + ")"
		}
		return ""
	case "is.workflow.actions.appendvariable":
		if v, n := val("WFInput"), p.vars[str(m["WFVariableName"])]; v != "" && n != "" {
			return "append(" + v + ", to: " + n + ")"
		}
		return ""
	case "is.workflow.actions.output":
		if m["WFOutput"] == nil {
			return "output()"
		}
		if v := val("WFOutput"); v != "" {
			return "output(" + v + ")"
		}
		return ""
	case "is.workflow.actions.exit":
		return "stop()"
	case "is.workflow.actions.number":
		switch m["WFNumberActionNumber"].(type) {
		case int, int64, uint64, float64, string:
		case map[string]any:
			if v := val("WFNumberActionNumber"); v != "" {
				return "number(" + v + ")"
			}
			return ""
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
		if strings.HasPrefix(a, "\"{") && strings.HasSuffix(a, "}\"") {
			a = a[2 : len(a)-2]
		}
		if strings.HasPrefix(b, "\"{") && strings.HasSuffix(b, "}\"") {
			b = b[2 : len(b)-2]
		}
		if op == "%" {
			b = val("WFScientificMathOperand")
		}
		if strings.HasPrefix(a, "\"") {
			if n, err := strconv.ParseFloat(strings.Trim(a, "\""), 64); err == nil {
				a = strconv.FormatFloat(n, 'f', -1, 64)
			}
		}
		if strings.HasPrefix(b, "\"") {
			if n, err := strconv.ParseFloat(strings.Trim(b, "\""), 64); err == nil {
				b = strconv.FormatFloat(n, 'f', -1, 64)
			}
		}
		if strings.HasPrefix(a, "\"") || strings.HasPrefix(b, "\"") {
			return ""
		}
		if a != "" && b != "" && len(op) == 1 && strings.Contains("+-*/%", op) {
			expr := a + " " + op + " " + b
			if p.uses[r.UUID] == 0 {
				return "number(" + expr + ")"
			}
			return expr
		}
	case "is.workflow.actions.setvariable":
		name, v := str(m["WFVariableName"]), val("WFInput")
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
			if r.Identifier == apple+"base64encode" && k == "input" && m[k] == nil && m["WFEncodeMode"] == v {
				continue
			}
			if fmt.Sprint(m[k]) != fmt.Sprint(v) {
				ok = false
			}
		}
		for i, slot := range a.Parameters {
			v, has := m[slot.WireKey]
			if slot.WireKey == "" {
				v, has = m[slot.Label]
			}
			if slot.Label == "city" && len(r.Cities) == 1 {
				v, has = r.Cities[0], true
			}
			if slot.Label == "cities" && len(r.Cities) > 0 {
				var cities []string
				for _, name := range r.Cities {
					cities = append(cities, quote(name))
				}
				values = append(values, "["+strings.Join(cities, ", ")+"]")
				rank++
				continue
			}
			switch {
			case (a.ID == "editEvent" || a.ID == "editReminder") && slot.Label == "newValue":
				// The schema's example key is only one of the detail slots.
				// Ask the real setter to verify the selected field on rebuild.
				if m["Mode"] == "Remove" {
					v, has = m["RemoveSpecifiedValue"]
				} else {
					for key, field := range m {
						if strings.HasPrefix(key, "WFCalendarEventContentItem") || strings.HasPrefix(key, "WFReminderContentItem") {
							v, has = field, true
							break
						}
					}
				}
			case a.CallableName == "getWindows" && slot.Label == "orderBy":
				if alias := map[string]string{"A to Z": "asc", "Z to A": "desc", "Biggest First": "asc", "Smallest First": "desc"}[str(v)]; alias != "" {
					v = alias
				}
			case a.CallableName == "getPDFText" && slot.Label == "richText" && m["WFGetTextFromPDFTextType"] == "Rich Text":
				v, has = true, true
			case a.CallableName == "createAlarm" && slot.Label == "repeatWeekdays":
				if days, ok := m["repeats"].([]any); ok && len(days) > 0 {
					var names []string
					for _, day := range days {
						names = append(names, quote(str(object(day)["value"])))
					}
					values = append(values, view.Labels[i]+": ["+strings.Join(names, ", ")+"]")
					rank++
					continue
				}
			case (r.Identifier == apple+"text.split" || r.Identifier == apple+"text.combine") && (slot.Label == "separator" || slot.Label == "glue"):
				switch m["WFTextSeparator"] {
				case "New Lines":
					v, has = "\n", true
				case "Spaces":
					v, has = " ", true
				case "Every Character":
					v, has = "", true
				case "Custom":
					v, has = m["WFTextCustomSeparator"]
				}
			case r.Identifier == apple+"ask" && slot.Label == "defaultValue":
				suffix := map[string]string{"Number": "Number", "Date": "Date", "Time": "Time", "Date and Time": "DateAndTime", "URL": "URL"}[str(m["WFInputType"])]
				v, has = m["WFAskActionDefaultAnswer"+suffix]
			}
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
		if a.ID == "askModel" && m["WFLLMModel"] == nil {
			rank += 200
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
			if title := object(m["WFMenuItemAttributedTitle"]); title["string"] != nil {
				label := p.value(map[string]any{"WFSerializationType": "WFTextTokenString", "Value": title})
				if label == "" {
					return ""
				}
				return "item " + label + ":"
			}
			return "item " + quote(str(m["WFMenuItemTitle"])) + ":"
		}
		if test := p.test(m); test != "" {
			return "} else if " + test + " {"
		}
		return "} else {"
	case "0":
		v := p.value(m["WFInput"])
		switch r.Identifier {
		case "is.workflow.actions.conditional":
			if test := p.test(m); test != "" {
				return "if " + test + " {"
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
	for _, word := range strings.Fields("const var func function enum null do trigger if else repeat for in menu item return yield true false none native shortcut import export as setup action type ShortcutInput Clipboard CurrentDate Device") {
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
		if hint == "" || strings.Contains(hint, "_cherri_") {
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
		if strings.Contains(r.Name, "_cherri_") || r.Name == "" {
			switch r.Identifier {
			case apple + "getvariable":
				if v := str(object(object(r.Params["WFVariable"])["Value"])["VariableName"]); v != "" {
					hint = cleanName(v) + "Snapshot"
				}
			case apple + "getvalueforkey":
				if key := str(r.Params["WFDictionaryKey"]); key != "" && len(key) <= 32 {
					hint = key
				}
			case apple + "conditional":
				hint = "choice"
			case apple + "repeat.count", apple + "repeat.each":
				hint = "results"
			case apple + "choosefrommenu":
				hint = "selection"
			}
		}
		p.names[r.UUID] = p.name(hint)
	}
	d := NativeDraft{Exact: maps.Clone(exact), Inlined: map[int]bool{}}
	if d.Exact == nil {
		d.Exact = map[int]string{}
	}
	lines := make([]string, len(rows))
	declarations := p.forwardVariables(rows, exact)
	d.Variables = p.vars
	groups := map[string]string{}
	type scope struct{ binders map[string]string }
	var stack []scope
	for i, r := range rows {
		if r.Group != "" {
			mode := fmt.Sprint(r.Params["WFControlFlowMode"])
			loop := r.Identifier == "is.workflow.actions.repeat.count" || r.Identifier == "is.workflow.actions.repeat.each"
			if mode == "0" {
				stack = append(stack, scope{maps.Clone(p.loopNames)})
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
				if mode == "0" && loop && lines[i] != "" {
					idx, _ := p.loops.NativeName(p.loops.Index())
					used := false
					for j := i + 1; j < len(rows) && rows[j].Group != r.Group && !used; j++ {
						walkVariables(rows[j].Params, func(s string) {
							if s == idx {
								used = true
							}
						})
					}
					if r.Identifier == apple+"repeat.count" && !used {
						lines[i] = strings.Replace(lines[i], "repeat "+p.loopNames["$index"]+" for ", "repeat _ for ", 1)
					} else if r.Identifier == apple+"repeat.each" && used {
						lines[i] = strings.Replace(lines[i], " in ", ", "+p.loopNames["$index"]+" in ", 1)
					}
				}
			}
			if lines[i] == "" || mode != "2" && p.uses[r.UUID] > 0 {
				groups[r.Group] = "control shape or result"
				if d.Exact[i] != "" {
					groups[r.Group] = "control: " + d.Exact[i]
				}
			}
		} else if d.Exact[i] == "" {
			if r.Identifier == apple+"setvariable" && r.Params["WFInput"] == nil && i > 0 && rows[i-1].Identifier == apple+"nothing" && d.Exact[i-1] == "" && p.names[rows[i-1].UUID] == "" && p.vars[str(r.Params["WFVariableName"])] != "" {
				lines[i] = p.vars[str(r.Params["WFVariableName"])] + " = none"
				lines[i-1] = ""
			} else {
				lines[i] = p.ordinary(r)
				// These are protocol strings (cache keys, carriers and regex
				// matches), not identifiers that can be renamed in source.
				if strings.Contains(lines[i], "_cherri_") {
					d.Exact[i] = "literal compiler protocol key"
				}
			}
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
	results := p.resultBlocks(rows, groups, lines)
	for i, prefix := range results {
		if prefix == "yield " && rows[i].Identifier == apple+"dictionary" && exact[i] == "" {
			if value := p.value(rows[i].Params["WFItems"]); value != "" && !strings.Contains(value, "_cherri_") {
				lines[i] = value
				delete(d.Exact, i)
			}
		}
	}
	// An unspellable marker makes its entire region exact. Never surround
	// ordinary statements with two seemingly independent native calls.
	var opaque string
	for i, r := range rows {
		if opaque == "" && groups[r.Group] != "" {
			opaque = r.Group
		}
		if opaque == "" {
			continue
		}
		delete(results, i)
		if r.Group != opaque && d.Exact[i] == "" {
			d.Exact[i] = "inside unsupported control: " + groups[opaque]
		}
		if r.Group == opaque && fmt.Sprint(r.Params["WFControlFlowMode"]) == "2" {
			opaque = ""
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
			if call && prev.Identifier != apple+"runworkflow" && prev.Identifier != apple+"dictionary" && p.uses[prev.UUID] == 1 && (tail == name+")" || strings.HasPrefix(tail, name+", ")) && strings.HasSuffix(lines[i-1], ")") && strings.HasPrefix(strings.TrimSpace(lines[i-1]), "const ") {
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
			if prev.Identifier != apple+"runworkflow" && p.uses[prev.UUID] == 1 && strings.HasSuffix(line, " = "+n) && strings.HasPrefix(strings.TrimSpace(lines[i-1]), "const ") {
				_, expr, _ := strings.Cut(lines[i-1], " = ")
				line = strings.TrimSuffix(line, n) + expr
				lines[i-1] = ""
				d.Inlined[i] = true
			}
		}
		if r.Identifier == apple+"setvariable" && d.Inlined[i] && rows[i-1].Identifier == apple+"math" {
			if n, expr, ok := strings.Cut(line, " = "); ok && !strings.HasPrefix(n, "var ") {
				if rhs, ok := strings.CutPrefix(expr, n+" "); ok && len(rhs) > 2 && strings.Contains("+-*/%", rhs[:1]) && rhs[1] == ' ' {
					line = n + " " + rhs[:1] + "=" + rhs[1:]
				}
			}
		}
		if prefix := results[i]; prefix != "" && (d.Exact[i] == "" || prefix == "yield ") {
			if line == "nothing()" {
				line = "none"
			}
			line = prefix + line
		} else if n := p.names[r.UUID]; n != "" && (r.Group == "" || d.Exact[i] != "") {
			if line == "{}" {
				n += ": Map<Text, AnyContent>"
			}
			line = "const " + n + " = " + line
		}
		if line != "" {
			lines[i] = strings.Repeat("    ", depth) + line
		}
		if r.Group != "" && d.Exact[i] == "" && strings.HasPrefix(line, "item ") {
			menuArm[r.Group] = true
			depth++
		}
		if r.Group != "" && d.Exact[i] == "" && strings.HasSuffix(line, "{") {
			depth++
		}
	}
	p.ternaries(rows, lines, d)
	if !noInline[SkipDispatch] && p.recoverFunctions(rows, lines, &d, declarations) {
		declarations = nil
	}
	used := p.variableUses(rows, d.Exact, 0, len(rows))
	for _, decl := range declarations {
		name := strings.TrimSuffix(strings.Fields(decl)[1], ":")
		if used[name] {
			p.put(1, decl)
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
