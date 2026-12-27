package convert

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/backend"
)

// SkipDispatch is outside the row index domain. First verify the ordinary
// projection. Recover a dispatcher only after fixing unrelated row codecs.
const SkipDispatch = -1

const apple = "is.workflow.actions."

type dispatchFunction struct {
	start, end int
	name       string
	params     []string
	result     bool
}

func dictionaryFields(v any) map[string]any {
	fields := map[string]any{}
	items, _ := object(object(v)["Value"])["WFDictionaryFieldValueItems"].([]any)
	for _, item := range items {
		row := object(item)
		key := str(object(object(row["WFKey"])["Value"])["string"])
		fields[key] = row["WFValue"]
	}
	return fields
}

// Recognize candidates by the selector lookup, group boundaries and actual
// self-call payloads. Only the full recompile can accept a dispatch convention.
func (p *projection) recoverFunctions(rows []NativeRow, lines []string, draft *NativeDraft, declarations []string) bool {
	if len(rows) < 20 {
		return false
	}
	abi := &backend.OneDispatch{Selectors: map[string]string{}, Packed: map[string]int{}, Terminal: map[string]bool{}}
	abi.ExplicitLookups = rows[6].Params["WFGetDictionaryValueType"] == "Value"
	start := 12
	if rows[6].Params["WFDictionaryKey"] == "_cherri_magic" && rows[5].Params["WFDictionaryKey"] == "cherri_functions" {
		abi.Modern = true
		abi.Caller = p.vars["_cherri_caller_input"]
		start = 20
	} else if rows[6].Params["WFDictionaryKey"] != "cherri_functions" {
		return false
	}
	if len(rows) <= start || rows[start-1].Params["WFDictionaryKey"] != "arguments" {
		return false
	}
	ends := map[string]int{}
	for i, row := range rows {
		if row.Group != "" && fmt.Sprint(row.Params["WFControlFlowMode"]) == "2" {
			ends[row.Group] = i
		}
	}
	functions := map[string]*dispatchFunction{}
	if !abi.Modern && ends[rows[start].Group] > start {
		abi.Compact = rows[ends[rows[start].Group]-1].Identifier != apple+"nothing"
	}
	i := start
	for i < len(rows) && rows[i].Identifier == apple+"conditional" && ends[rows[i].Group] > i {
		token := str(rows[i].Params["WFConditionalActionString"])
		if token == "" || functions[token] != nil {
			return false
		}
		local := token
		if _, tail, ok := strings.Cut(token, "::"); ok {
			local = tail
		}
		if _, ok := p.catalog.Lookup(local); ok {
			local += "Function"
		}
		fn := &dispatchFunction{start: i, end: ends[rows[i].Group], name: p.name(local)}
		abi.Selectors[fn.name] = token
		functions[token] = fn
		i = fn.end + 1
		if !abi.Modern && !abi.Compact {
			i++
		}
	}
	if len(functions) == 0 || i >= len(rows) {
		return false
	}
	main := i + 8
	if abi.Compact {
		main = i + 4
	}
	if abi.Modern {
		main = i + 2
	}
	if main >= len(rows) {
		return false
	}
	out := make([]string, len(lines))
	raw := maps.Clone(draft.Exact)
	for k := range raw {
		if k < main {
			delete(raw, k)
		}
	}
	for _, fn := range functions {
		from, to := fn.start+1, fn.end
		if !abi.Modern && (!abi.Compact || rows[to-1].Identifier == apple+"output" && rows[to-1].Params["WFOutput"] == nil) {
			to--
		}
		// Multiple reads interleaved with the body (or a presence flag
		// for an omitted default) require the original argument container.
		packed := false
		slots := 0
		root := p.names[rows[start-1].UUID]
		if abi.Modern {
			root = p.names[rows[17].UUID]
		}
		for j := from; j < to; j++ {
			var k int
			if abi.Modern {
				// Reading a user dictionary named arg_0 does not declare a
				// parameter. Match the selector guard's dictionary producer.
				if object(object(rows[j].Params["WFInput"])["Value"])["OutputUUID"] != rows[17].UUID {
					continue
				}
				key := strings.TrimPrefix(str(rows[j].Params["WFDictionaryKey"]), "has_")
				if _, err := fmt.Sscanf(key, "arg_%d", &k); err == nil {
					slots = max(slots, k+1)
					if j-from != k || key != rows[j].Params["WFDictionaryKey"] {
						packed = true
					}
				}
			} else if rows[j].Identifier == apple+"getitemfromlist" {
				if _, err := fmt.Sscan(fmt.Sprint(rows[j].Params["WFItemIndex"]), &k); err == nil && k != j-from+1 {
					packed = true
				}
			}
		}
		if abi.Modern && slots > 0 {
			packed = true
		}
		if packed {
			if root == "" {
				return false
			}
			abi.Packed[fn.name] = slots
		}
		for !packed && from < to {
			r := rows[from]
			if abi.Modern {
				if r.Params["WFDictionaryKey"] != fmt.Sprintf("arg_%d", len(fn.params)) {
					break
				}
			} else if r.Identifier != apple+"getitemfromlist" || fmt.Sprint(r.Params["WFItemIndex"]) != fmt.Sprint(len(fn.params)+1) {
				break
			}
			name := p.names[r.UUID]
			if name == "" {
				name = p.name("argument")
			}
			fn.params = append(fn.params, name)
			from++
		}
		if from > to {
			return false
		}
		var params []string
		for _, n := range fn.params {
			params = append(params, n+": AnyContent")
		}
		if packed {
			params = []string{root + ": List<AnyContent>"}
			if abi.Modern {
				params = []string{root + ": Map<Text, AnyContent>"}
			}
		}
		for j := from; j < to; j++ {
			out[j] = strings.TrimSpace(lines[j])
			if out[j] != "" {
				out[j] = strings.TrimPrefix(lines[j], strings.Repeat("    ", 3))
				if abi.Modern {
					out[j] = strings.TrimPrefix(lines[j], "    ")
				}
			}
			if reason := draft.Exact[j]; reason != "" {
				raw[j] = reason
			}
		}
		header := "function " + fn.name + "(" + strings.Join(params, ", ") + ")"
		if to > from && rows[to-1].Identifier == apple+"output" {
			expr := p.value(rows[to-1].Params["WFOutput"])
			if expr == "" {
				return false
			}
			out[to-1] = "    return " + expr
			delete(raw, to-1)
			header += " -> AnyContent"
			fn.result = true
		}
		if !fn.result {
			for j := from; j < to; j++ {
				if rows[j].Identifier == apple+"output" && rows[j].Params["WFOutput"] != nil || rows[j].Identifier == apple+"exit" {
					abi.Terminal[fn.name] = true
					fn.result = true
					header += " -> AnyContent"
					break
				}
			}
		}
		out[fn.start] = header + " {"
		if abi.Modern && abi.Caller != "" && strings.Contains(strings.Join(out[from:to], "\n"), abi.Caller) {
			out[fn.start] += "\n    var " + abi.Caller + ": AnyContent? = none"
		}
		out[fn.end] = "}\n"
	}
	copy(out[main:], lines[main:])
	if abi.Modern {
		end := ends[rows[16].Group]
		if end < main {
			return false
		}
		// A barrier outside the guard runs even when the main arm is skipped.
		if end+1 < len(rows) {
			if end+2 != len(rows) || rows[end+1].Identifier != apple+"nothing" || draft.Exact[end+1] != "" {
				return false
			}
			abi.TrailingNothing = true
			out[end+1] = ""
		}
		out[end] = ""
		delete(raw, end)
	}
	calls := 0
	for j := start; j+1 < len(rows); j++ {
		if rows[j].Identifier != apple+"dictionary" || rows[j+1].Identifier != apple+"runworkflow" || object(rows[j+1].Params["WFWorkflow"])["isSelf"] != true {
			continue
		}
		fields := dictionaryFields(rows[j].Params["WFItems"])
		token := str(object(object(fields["function"])["Value"])["string"])
		fn := functions[token]
		if fn == nil {
			return false
		}
		args, _ := object(fields["arguments"])["Value"].([]any)
		slots, packed := abi.Packed[fn.name]
		if !packed && len(args) != len(fn.params) {
			return false
		}
		var values []string
		for k, item := range args {
			if abi.Modern && packed && k >= slots {
				return false
			}
			arg := object(object(item)["WFValue"])
			p.callPayload = true
			v := p.value(object(item)["WFValue"])
			p.callPayload = false
			if !packed && !abi.Modern && v == "" {
				text := object(arg["Value"])
				ref := object(object(text["attachmentsByRange"])["{0, 1}"])
				if text["string"] == "\ufffc" && ref["Type"] == "Ask" {
					v = "Ask(" + quote(str(ref["Prompt"])) + ")"
				}
			}
			if fmt.Sprint(object(item)["WFItemType"]) == "3" {
				if n, err := strconv.ParseFloat(strings.Trim(v, "\""), 64); err == nil {
					v = strconv.FormatFloat(n, 'f', -1, 64)
				}
			}
			if abi.Modern && packed {
				if fields[fmt.Sprintf("arg_%d", k)] == nil {
					continue
				}
				if v == "" {
					return false
				}
				v = quote(fmt.Sprintf("arg_%d", k)) + ": " + v
			}
			if v == "" {
				return false
			}
			if k > 0 && !packed {
				v = fn.params[k] + ": " + v
			}
			values = append(values, v)
		}
		argList := strings.Join(values, ", ")
		if packed {
			if abi.Modern {
				argList = "{" + argList + "}"
			} else {
				argList = "[" + argList + "]"
			}
		}
		call := fn.name + "(" + argList + ")"
		if name := p.names[rows[j+1].UUID]; name != "" {
			if !fn.result {
				return false
			}
			call = "const " + name + " = " + call
		}
		out[j] = ""
		indent := len(out[j+1]) - len(strings.TrimLeft(out[j+1], " "))
		if strings.HasPrefix(strings.TrimSpace(out[j+1]), "yield ") {
			call = "yield " + call
		}
		out[j+1] = strings.Repeat(" ", indent) + call
		delete(raw, j)
		delete(raw, j+1)
		calls++
	}
	if calls == 0 {
		return false
	}
	// The generated outer guards are gone. Declarations used by the main
	// program must follow the definitions.
	addDeclarations := func(start, end int, indent string) {
		used := p.variableUses(rows, raw, start, end)
		for _, decl := range slices.Backward(declarations) {
			if used[strings.TrimSuffix(strings.Fields(decl)[1], ":")] {
				out[start] = indent + decl + "\n" + out[start]
			}
		}
	}
	for _, f := range functions {
		addDeclarations(f.start+1, f.end, "    ")
	}
	addDeclarations(main, len(out), "")
	if abi.Modern {
		if abi.Caller != "" && strings.Contains(strings.Join(out[main:], "\n"), abi.Caller) {
			out[main] = "var " + abi.Caller + ": AnyContent? = none\n" + out[main]
		}
		for j := main; j < len(out); j++ {
			out[j] = strings.TrimPrefix(out[j], "    ")
		}
	}
	draft.Exact = raw
	draft.Dispatch = abi
	copy(lines, out)
	return true
}
