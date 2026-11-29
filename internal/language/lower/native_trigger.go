package lower

import (
	"fmt"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// Trigger configuration is compile-time metadata, never an emitted action.
func nativeTriggerLiteral(value any) (any, error) {
	switch x := value.(type) {
	case string:
		return x, nil
	case *syntax.LiteralExpr:
		if x.Type == syntax.TokenString || x.Type == syntax.TokenRawString {
			return x.Value, nil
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
	}
	return nil, fmt.Errorf("trigger arguments must be literal strings or lists of strings")
}

func nativeTriggerParameters(trig *syntax.TriggerDecl) (map[string]any, error) {
	args := map[string]any{}
	for key, value := range trig.Parameters {
		v, err := nativeTriggerLiteral(value)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		args[key] = v
	}
	return schema.BuildNativeTriggerParameters(trig.Family, args)
}
