package convert

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func cleanName(name string) string {
	if _, tail, found := strings.Cut(name, "_cherri_"); found {
		words := strings.Split(tail, "_")
		name = ""
		for _, word := range words {
			if word == "" || len(word) > 24 || word == "cache" || word == "block" || word == "debug" {
				continue
			}
			if len(word) >= 12 && strings.Trim(word, "0123456789abcdefABCDEF") == "" {
				continue
			}
			if name == "" {
				name = word
			} else {
				name += "_" + word
			}
		}
		if name == "" {
			name = "value"
		}
	}
	if strings.HasPrefix(name, "RepeatItem") || strings.HasPrefix(name, "RepeatIndex") {
		name = "iteration"
	}
	return name
}

func walkVariables(v any, visit func(string)) {
	switch x := v.(type) {
	case map[string]any:
		if x["Type"] == "Variable" {
			if n := str(x["VariableName"]); n != "" {
				visit(n)
			}
		}
		for _, child := range x {
			walkVariables(child, visit)
		}
	case []any:
		for _, child := range x {
			walkVariables(child, visit)
		}
	}
}

// A Shortcut variable lives across branches and iterations. Hoist only the
// declarations that cannot begin at a dominating top-level assignment.
func (p *projection) forwardVariables(rows []NativeRow, exact map[int]string) []string {
	seen, hoist := map[string]bool{}, map[string]bool{}
	depth := 0
	for i, r := range rows {
		if exact[i] == "" {
			walkVariables(r.Params, func(name string) {
				if !seen[name] && !strings.HasPrefix(name, "Repeat Item") && !strings.HasPrefix(name, "Repeat Index") {
					hoist[name] = true
				}
			})
		}
		if name := str(r.Params["WFVariableName"]); name != "" && !seen[name] {
			if depth > 0 || exact[i] != "" || r.Identifier != "is.workflow.actions.setvariable" || r.Params["WFInput"] == nil {
				hoist[name] = true
			}
			seen[name] = true
		}
		if r.Group != "" {
			switch fmt.Sprint(r.Params["WFControlFlowMode"]) {
			case "0":
				depth++
			case "2":
				depth--
			}
		}
	}
	var out []string
	for _, name := range slices.Sorted(maps.Keys(hoist)) {
		n := p.name(name)
		p.vars[name] = n
		out = append(out, "var "+n+": AnyContent? = none")
	}
	return out
}

func (p *projection) test(m map[string]any) string {
	if table := object(object(m["WFConditions"])["Value"]); table != nil {
		var parts []string
		items, _ := table["WFActionParameterFilterTemplates"].([]any)
		if len(items) == 2 && fmt.Sprint(table["WFActionParameterFilterPrefix"]) == "1" {
			first, second := object(items[0]), object(items[1])
			v := p.value(first["WFInput"])
			rhs := object(object(object(second["WFInput"])["Variable"])["Value"])
			ag, _ := rhs["Aggrandizements"].([]any)
			if v != "" && fmt.Sprint(first["WFCondition"]) == "100" && fmt.Sprint(second["WFCondition"]) == "5" && second["WFConditionalActionString"] == "" && len(ag) == 1 && object(ag[0])["CoercionItemClass"] == "WFStringContentItem" {
				return "present(" + v + ") && " + v + ` != ""`
			}
		}
		for _, item := range items {
			part := p.test(object(item))
			if part == "" {
				return ""
			}
			parts = append(parts, part)
		}
		op := " && "
		if fmt.Sprint(table["WFActionParameterFilterPrefix"]) == "0" {
			op = " || "
		}
		return strings.Join(parts, op)
	}
	input := object(object(object(m["WFInput"])["Variable"])["Value"])
	v := p.value(m["WFInput"])
	// Numeric Shortcuts comparisons may already carry the standard coercion.
	if ag, ok := input["Aggrandizements"].([]any); ok && len(ag) == 1 && (object(ag[0])["CoercionItemClass"] == "WFNumberContentItem" && m["WFNumberValue"] != nil || object(ag[0])["CoercionItemClass"] == "WFStringContentItem" && m["WFConditionalActionString"] != nil) {
		plain := maps.Clone(input)
		delete(plain, "Aggrandizements")
		v = p.attachment(plain)
	}
	if v == "" {
		return ""
	}
	code := fmt.Sprint(m["WFCondition"])
	switch code {
	case "100":
		return "present(" + v + ")"
	case "101":
		return "!present(" + v + ")"
	case "1002":
		return "isToday(" + v + ")"
	}
	op := map[string]string{"0": "<", "1": "<=", "2": ">", "3": ">=", "4": "==", "5": "!=", "1000": ">", "1001": "<"}[code]
	for _, key := range []string{"WFNumberValue", "WFConditionalActionString", "WFDate"} {
		rhs := p.value(m[key])
		if empty, ok := m[key].(map[string]any); ok && len(empty) == 0 && key == "WFConditionalActionString" && (code == "4" || code == "5") {
			rhs = "none"
		}
		if rhs == "" {
			continue
		}
		if op != "" {
			return v + " " + op + " " + rhs
		}
		if code == "999" {
			return "!contains(" + v + ", text: " + rhs + ")"
		}
		if fn := map[string]string{"99": "contains", "8": "beginsWith", "9": "endsWith"}[code]; fn != "" {
			return fn + "(" + v + ", text: " + rhs + ")"
		}
		if code == "1003" {
			for _, k := range []string{"WFAnotherNumber", "WFAnotherDate"} {
				if hi := p.value(m[k]); hi != "" {
					return "between(" + v + ", low: " + rhs + ", high: " + hi + ")"
				}
			}
		}
	}
	return ""
}

// Bind the closing marker's result at the opening statement. A yield of
// the last action in an arm needs no additional Get Variable.
func (p *projection) resultBlocks(rows []NativeRow, groups map[string]string, lines []string) map[int]string {
	result := map[int]string{}
	arms := map[string][]int{}
	for i, r := range rows {
		if r.Group != "" {
			arms[r.Group] = append(arms[r.Group], i)
		}
	}
	nested := map[int]bool{}
	for i, r := range slices.Backward(rows) {
		if r.Group == "" || groups[r.Group] != "" || fmt.Sprint(r.Params["WFControlFlowMode"]) != "2" {
			continue
		}
		name := p.names[r.UUID]
		if name == "" && !nested[i] {
			continue
		}
		marks := arms[r.Group]
		if len(marks) < 2 {
			continue
		}
		start := marks[0]
		if r.Identifier == apple+"choosefrommenu" {
			marks = marks[1:]
		}
		for j := 1; j < len(marks); j++ {
			k := marks[j] - 1
			if k == marks[j-1] || p.names[rows[k].UUID] != "" || strings.HasPrefix(lines[k], "var ") || strings.HasPrefix(lines[k], "const ") || strings.Contains(strings.SplitN(lines[k], "(", 2)[0], " = ") {
				groups[r.Group] = "branch closes with assignment, shared result or implicit input"
				break
			}
		}
		if groups[r.Group] != "" {
			continue
		}
		if name != "" {
			result[start] = "const " + name + " = "
		}
		for _, mark := range marks[1:] {
			k := mark - 1
			if rows[k].Group != "" {
				nested[k] = true
			} else {
				result[k] = "yield "
			}
		}
	}
	return result
}

// A five-row conditional with a single value on each side can stay an
// expression. Preserve branch-local evaluation and the original result name.
func (p *projection) ternaries(rows []NativeRow, lines []string, d NativeDraft) {
	for i, r := range rows {
		if i+4 >= len(rows) || r.Identifier != apple+"conditional" || fmt.Sprint(r.Params["WFControlFlowMode"]) != "0" || r.Group == "" || r.Group != rows[i+2].Group || r.Group != rows[i+4].Group || d.Exact[i] != "" || d.Exact[i+1] != "" || d.Exact[i+3] != "" {
			continue
		}
		name := p.names[rows[i+4].UUID]
		if name == "" || strings.TrimSpace(lines[i+2]) != "} else {" {
			continue
		}
		prefix, test, ok := strings.Cut(lines[i], " = if ")
		if !ok || !strings.HasSuffix(test, " {") {
			continue
		}
		yes, a := strings.CutPrefix(strings.TrimSpace(lines[i+1]), "yield ")
		no, b := strings.CutPrefix(strings.TrimSpace(lines[i+3]), "yield ")
		if !a || !b || len(yes)+len(no)+len(test) > 105 {
			continue
		}
		lines[i] = prefix + " = " + strings.TrimSuffix(test, " {") + " ? " + yes + " : " + no
		if v, ok := strings.CutPrefix(yes, "getVariable("); ok {
			v = strings.TrimSuffix(v, ")")
			if test == "present("+v+") && "+v+` != "" {` {
				lines[i] = prefix + " = " + v + " ?? " + no
			}
		}
		clear(lines[i+1 : i+5])
	}
}

func (p *projection) variableUses(rows []NativeRow, exact map[int]string, start, end int) map[string]bool {
	used := map[string]bool{}
	for j := start; j < end; j++ {
		if exact[j] != "" {
			continue
		}
		params := rows[j].Params
		used[p.vars[str(params["WFVariableName"])]] = true
		walkVariables(params, func(n string) { used[p.vars[n]] = true })
	}
	return used
}
