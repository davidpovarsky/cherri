package main

import "github.com/electrikmilk/cherri/internal/shortcutdebug"

type nativeCheck func(int, map[string]any) string

func nativeChecks(actions []ShortcutAction) nativeCheck {
	stop := shortcutdebug.NativeComparisonStops(typedActions(actions), readNumberReference)
	return func(i int, params map[string]any) string {
		if _, typed := params["WFConditions"].(WFContentPredicateTableTemplate); typed {
			params, _ = canonicalizePlistValue(params).(map[string]any)
		}
		for _, test := range oneComparisonTests(params) {
			var ref any
			switch input := test["WFInput"].(type) {
			case WFInputVariable:
				ref = input.Variable
			case map[string]any:
				ref = input["Variable"]
			}
			if problem := stop(i, ref, test); problem != "" {
				return problem
			}
		}
		return ""
	}
}
