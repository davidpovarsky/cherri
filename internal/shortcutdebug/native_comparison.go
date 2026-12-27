package shortcutdebug

import "fmt"

// NativeComparisonStops checks a saved action without running the workflow.
// Generated code has a separate, more conservative conversion policy.
func NativeComparisonStops(actions []TypedAction, read func(any) (NumberReference, bool)) func(int, any, map[string]any) string {
	p := program{numbers: findNumberTypes(actions, read, true), lookupKeys: map[string]bool{}}
	// Resolve Repeat Item by lexical depth, not by its name in another loop.
	var loops []bool
	textItems := map[int]map[string]bool{}
	for i, action := range actions {
		switch action.Name {
		case "getvalueforkey":
			if id, _ := action.Params["UUID"].(string); id != "" {
				p.lookupKeys[id] = true
			}
		case "repeat.each", "repeat.count":
			switch fmt.Sprint(action.Params["WFControlFlowMode"]) {
			case "0":
				loops = append(loops, action.Name == "repeat.each" && p.numbers.typeOf(action.Params["WFInput"]) == typeText)
			case "2":
				if len(loops) > 0 {
					loops = loops[:len(loops)-1]
				}
			}
		case "conditional":
			for j, text := range loops {
				if !text {
					continue
				}
				name := "Repeat Item"
				if j > 0 {
					name += fmt.Sprintf(" %d", j+1)
				}
				if textItems[i] == nil {
					textItems[i] = map[string]bool{}
				}
				textItems[i][name] = true
			}
		}
	}
	return func(index int, input any, fields map[string]any) string {
		raw, ok := toFloat(fields["WFCondition"])
		if !ok {
			return ""
		}
		code := int(raw)
		r, _ := read(input)
		textLoop := r.Variable && r.Last == "" && textItems[index][r.Name]
		issue := p.nativeIssue(fields, input, code, textLoop)
		if !issue.Warning && issue.Message != "" {
			return issue.Message
		}
		if fields["WFNumberValue"] != nil && fields["WFConditionalActionString"] == nil && code != 4 && code != 5 && fields["WFConditionalLegacyComparisonBehavior"] != true && p.numbers.ComparesText(input) {
			return "Convert the ordered comparison input to Number first."
		}
		return ""
	}
}
