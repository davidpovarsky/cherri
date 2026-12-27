package main

import (
	"fmt"
	"maps"

	"github.com/electrikmilk/cherri/internal/shortcutdebug"
)

// Each clause owns its comparison type, even when several share one If.
func oneComparisonTests(p map[string]any) []map[string]any {
	var tests []map[string]any
	if p["WFCondition"] != nil {
		tests = append(tests, p)
	}
	_, rows := onePredicateTable(p)
	for _, row := range rows {
		if test := oneMap(row); test != nil {
			tests = append(tests, test)
		}
	}
	return tests
}

func (layout *oneLayout) finishComparisons(rows []any) error {
	actions := make([]ShortcutAction, len(rows))
	for i, row := range rows {
		m := oneMap(row)
		actions[i].WFWorkflowActionIdentifier = strVal(m["WFWorkflowActionIdentifier"])
		actions[i].WFWorkflowActionParameters = oneMap(m["WFWorkflowActionParameters"])
	}
	types := shortcutdebug.FindNumberTypes(typedActions(actions), readNumberReference)
	var check nativeCheck
	for i, a := range actions {
		if a.WFWorkflowActionIdentifier != "is.workflow.actions.conditional" {
			continue
		}
		row := layout.Rows[i]
		for j, test := range oneComparisonTests(a.WFWorkflowActionParameters) {
			// Older sidecars lack per-test hashes. Preserve those imports
			// verbatim on an unchanged build, including opaque escapes.
			native := !layout.edited || row.Exact && len(row.PredicateHashes) == 0
			if j < len(row.PredicateHashes) {
				want := row.PredicateHashes[j]
				if want == deterministicSemanticActionHash(row.Identifier, test) || !row.Exact && restoreDateOrdinal(row.Identifier, test, want) {
					native = true
				} else if !row.Exact {
					// A typed table and its untyped counterpart can have the
					// same source. Restore only a proven original conversion.
					if converted, ok := convertComparisonCondition(types, test, func(string) {}); ok {
						candidate := converted.(map[string]any)
						if want == deterministicSemanticActionHash(row.Identifier, candidate) {
							maps.Copy(test, candidate)
							native = true
						}
					}
				}
			}
			if layout.verifying && native {
				continue
			}
			if native && check == nil {
				check = nativeChecks(actions)
			}
			if !native && test["WFDate"] != nil && test["WFDuration"] == nil {
				// The old absolute-Date encoding is provenance, never the
				// spelling of a newly edited before/after predicate.
				switch fmt.Sprint(test["WFCondition"]) {
				case "1000":
					test["WFCondition"] = 2
				case "1001":
					test["WFCondition"] = 0
				}
			}
			if err := finishComparison(types, check, test, i, native); err != nil {
				return err
			}
		}
	}
	return nil
}

// A predicate table has no single date code. Restore each old absolute
// comparison only when the entire original clause, including its inputs, matches.
func restoreDateOrdinal(id string, test map[string]any, want string) bool {
	if test["WFDate"] == nil || test["WFDuration"] != nil {
		return false
	}
	old := test["WFCondition"]
	switch fmt.Sprint(old) {
	case "0":
		test["WFCondition"] = 1001
	case "2":
		test["WFCondition"] = 1000
	default:
		return false
	}
	if deterministicSemanticActionHash(id, test) == want {
		return true
	}
	test["WFCondition"] = old
	return false
}
