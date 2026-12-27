package schema

import (
	"fmt"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// QuickActionSurfaces resolves explicit selections independently of the
// default exposure from "from: quickactions", regardless of field order.
func QuickActionSurfaces(expr syntax.Expression) ([]string, error) {
	values := []syntax.Expression{expr}
	if list, ok := expr.(*syntax.ListExpr); ok {
		values = list.Elements
	}
	var result []string
	seen := map[string]bool{}
	for _, value := range values {
		var name string
		switch x := value.(type) {
		case *syntax.LiteralExpr:
			name = x.Value
		case *syntax.IdentExpr:
			name = x.Name
		}
		switch strings.ToLower(name) {
		case "finder":
			name = "Finder"
		case "services":
			name = "Services"
		default:
			return nil, fmt.Errorf("unknown Quick Action surface %q; use finder or services", name)
		}
		if !seen[name] {
			result = append(result, name)
			seen[name] = true
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("choose finder or services, or omit quickActions")
	}
	return result, nil
}

// NoInputBehavior preserves opaque native names and the adapter's short aliases.
func NoInputBehavior(name string) (any, error) {
	verb, arg, _ := strings.Cut(strings.TrimSpace(name), " ")
	arg = strings.TrimSpace(arg)
	switch strings.ToLower(verb) {
	case "askfor":
		if class, ok := LookupContentItemClass(arg); ok {
			return map[string]any{"Name": "WFWorkflowNoInputBehaviorAskForInput", "Parameters": map[string]any{"ItemClass": class}}, nil
		}
	case "stopwith":
		if arg != "" {
			return map[string]any{"Name": "WFWorkflowNoInputBehaviorShowError", "Parameters": map[string]any{"Error": arg}}, nil
		}
	default:
		if verb != "" && arg == "" {
			return name, nil
		}
	}
	return nil, fmt.Errorf("invalid noInput behavior; use askfor text, stopwith followed by a message, or clipboard")
}
