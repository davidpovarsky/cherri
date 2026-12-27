package convert

import (
	"fmt"
	"strings"

	s "github.com/electrikmilk/cherri/internal/language/syntax"
)

// Read the classic field codec from the compiled source. Only rewrite linked
// producers. Number literals are independently typed dictionary entries.
func classicFields(doc map[string]any) map[string]string {
	result := map[string]string{}
	var visit func(any)
	visit = func(raw any) {
		switch x := raw.(type) {
		case []any:
			for _, v := range x {
				visit(v)
			}
		case map[string]any:
			if kind, ok := x["WFItemType"]; ok {
				key, _ := x["WFKey"].(map[string]any)
				token, _ := key["Value"].(map[string]any)
				name, ok := token["string"].(string)
				val, _ := x["WFValue"].(map[string]any)
				body, _ := val["Value"].(map[string]any)
				if ok && body["attachmentsByRange"] != nil {
					codec := fmt.Sprint(kind)
					if old, seen := result[name]; seen && old != codec {
						codec = "ambiguous"
					}
					result[name] = codec
				}
			}
			for _, v := range x {
				visit(v)
			}
		}
	}
	visit(doc["WFWorkflowActions"])
	return result
}

func (w *writer) fieldValue(key, value s.Expression) string {
	text := w.expr(value)
	k, ok := key.(*s.LiteralExpr)
	if !w.legacy || !ok {
		return text
	}
	switch value.(type) {
	case *s.CallExpr, *s.IdentExpr, *s.BinaryExpr:
	default:
		return text
	}
	switch w.fields[k.Value] {
	case "0":
		return `"{` + text + `}"`
	case "ambiguous":
		w.fail(value, "the same key uses incompatible source field encodings")
	}
	return text
}

// Classic setters also use the third slot as an operation sentinel. The
// four-slot form can assign the literal word Remove, so never rewrite that.
func (w *writer) classicRemoval(id string, params []string, args []s.NamedArg) bool {
	if len(params) != 4 || params[3] != "mode" || params[2] != "newValue" || len(args) != 3 {
		return false
	}
	v, ok := args[2].Value.(*s.LiteralExpr)
	if ok {
		return args[2].Label != "Ask" && strings.EqualFold(v.Value, "Remove")
	}
	// A classic constant can also resolve to the sentinel. Never discard a call.
	if _, ident := args[2].Value.(*s.IdentExpr); ident {
		switch w.setterModes[id] {
		case "Remove":
			return true
		case "mixed":
			w.fail(args[2].Value, "ambiguous classic setter. Specify Set or Remove explicitly")
		}
	}
	return false
}

// Mixed operation traces cannot prove the mode of an individual constant.
func classicModes(doc map[string]any) map[string]string {
	modes := map[string]string{}
	actions, _ := doc["WFWorkflowActions"].([]any)
	for _, raw := range actions {
		a, _ := raw.(map[string]any)
		id, _ := a["WFWorkflowActionIdentifier"].(string)
		p, _ := a["WFWorkflowActionParameters"].(map[string]any)
		if mode, ok := p["Mode"].(string); ok {
			if old := modes[id]; old != "" && old != mode {
				mode = "mixed"
			}
			modes[id] = mode
		}
	}
	return modes
}
