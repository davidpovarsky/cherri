package shortcutcompare

import "maps"

// CompareOneGraph retains every action and every nested parameter. The
// earlier conversion comparator also rewrites display actions and barriers.
func CompareOneGraph(left, right map[string]any) *ComparisonResult {
	a, b := maps.Clone(left), maps.Clone(right)
	normalize := func(x, y map[string]any) {
		delete(x, "WFWorkflowClientVersion")
		for key, v := range x {
			if _, exists := y[key]; exists || key == "WFWorkflowActions" {
				continue
			}
			empty := false
			switch value := v.(type) {
			case string:
				empty = value == ""
			case []any:
				empty = len(value) == 0
			case []byte:
				empty = len(value) == 0
			case map[string]any:
				empty = len(value) == 0
			}
			if empty {
				delete(x, key)
			}
		}
	}
	normalize(a, b)
	normalize(b, a)
	return CompareDocumentsStrict(a, b)
}
