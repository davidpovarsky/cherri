package lower

import (
	"fmt"
	"strconv"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// Trigger configuration is compile-time metadata, never an emitted action.
func nativeTriggerLiteral(value any) (any, error) {
	switch x := value.(type) {
	case string, float64, []string:
		return x, nil
	case *syntax.LiteralExpr:
		switch x.Type {
		case syntax.TokenString, syntax.TokenRawString:
			return x.Value, nil
		case syntax.TokenTrue:
			return true, nil
		case syntax.TokenFalse:
			return false, nil
		case syntax.TokenNumber:
			if n, err := strconv.ParseInt(x.Value, 10, 64); err == nil {
				return n, nil
			}
			if f, err := strconv.ParseFloat(x.Value, 64); err == nil {
				return f, nil
			}
		}
	case *syntax.EnumMemberExpr:
		if x.TypeName == "" {
			return x.Member, nil
		}
	case *syntax.ListExpr:
		out := make([]any, 0, len(x.Elements))
		for _, item := range x.Elements {
			v, err := nativeTriggerLiteral(item)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case *syntax.UnaryExpr:
		if x.Op == syntax.TokenMinus {
			v, err := nativeTriggerLiteral(x.Operand)
			if err != nil {
				return nil, err
			}
			switch n := v.(type) {
			case int64:
				return -n, nil
			case float64:
				return -n, nil
			}
		}
	case *syntax.RecordExpr:
		out := map[string]any{}
		for _, field := range x.Fields {
			if _, ok := out[field.Name]; ok {
				return nil, fmt.Errorf("duplicate trigger record key %q", field.Name)
			}
			v, err := nativeTriggerLiteral(field.Value)
			if err != nil {
				return nil, err
			}
			out[field.Name] = v
		}
		return out, nil
	case *syntax.MapExpr:
		out := map[string]any{}
		for _, entry := range x.Entries {
			var key string
			switch k := entry.Key.(type) {
			case *syntax.IdentExpr:
				key = k.Name
			case *syntax.LiteralExpr:
				if k.Type == syntax.TokenString || k.Type == syntax.TokenRawString {
					key = k.Value
				}
			}
			if key == "" {
				return nil, fmt.Errorf("trigger record requires literal keys")
			}
			if _, ok := out[key]; ok {
				return nil, fmt.Errorf("duplicate trigger record key %q", key)
			}
			v, err := nativeTriggerLiteral(entry.Value)
			if err != nil {
				return nil, err
			}
			out[key] = v
		}
		return out, nil
	}
	return nil, fmt.Errorf("trigger arguments must be literal strings, numbers, booleans, lists or records")
}

func nativeTriggerParameters(trig *syntax.TriggerDecl) (map[string]any, string, error) {
	args := map[string]any{}
	for key, value := range trig.Parameters {
		v, err := nativeTriggerLiteral(value)
		if err != nil {
			return nil, "", fmt.Errorf("%s: %w", key, err)
		}
		args[key] = v
	}
	var identity, err = schema.NativeTriggerUUID(args)
	if err != nil {
		return nil, "", err
	}
	var parameters, parameterErr = schema.BuildNativeTriggerParameters(trig.Family, args)
	return parameters, identity, parameterErr
}
