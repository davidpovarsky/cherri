package shortcutdebug

import (
	"fmt"
	"strings"
)

// V2 optionalPayload carries a scalar Number, Bool or Date through an
// array field to avoid text conversion. A real list in the same slot keeps
// its producer shape. Leave the native field and its contents unchanged.
func (f *frame) optionalScalar(dict *Dict, raw any) bool {
	items, ok := dict.values["value"].(List)
	if !ok || len(items) != 1 || len(dict.keys) != 3 || dict.values["has_value"] != Text("1") {
		return false
	}
	switch items[0].(type) {
	case Number, Bool, Date:
	default:
		return false
	}
	for _, marker := range []string{"_cherri_optional_join_v1", "_cherri_optional_argument_v1", "_cherri_optional_result_v1", "_cherri_loop_result_cell_v1"} {
		if dict.values[marker] == Text("1") {
			ref, ok := substituted(raw)
			return ok && !f.listInput(ref)
		}
	}
	return false
}

// A native output token carries a sequence even for a scalar. Keep the
// producer's collection boundary alongside that sequence through forwarding.
func (f *frame) listInput(raw any) bool {
	token, _ := loneAttachment(raw)["Value"].(map[string]any)
	if len(token) == 0 {
		token, _ = raw.(map[string]any)
	}
	if token["Aggrandizements"] != nil {
		return false
	}
	if id, ok := token["OutputUUID"].(string); ok {
		return f.listResults[id]
	}
	if name, ok := token["VariableName"].(string); ok {
		return f.listVars[name]
	}
	return false
}
func (f *frame) saveShape(a Action, list bool) {
	f.lastList = list
	if id := a.text("UUID"); id != "" {
		if f.listResults == nil {
			f.listResults = map[string]bool{}
		}
		f.listResults[id] = list
	}
}
func (f *frame) actionShape(a Action, items []Value) {
	list := len(items) > 1
	switch a.short() {
	case "list", "text.split", "text.match", "appendvariable":
		list = true
	case "comment", "delay":
		list = f.lastList
	case "getvalueforkey":
		list = list || f.fieldList || a.text("WFGetDictionaryValueType") == "All Keys" || a.text("WFGetDictionaryValueType") == "All Values"
	case "getvariable":
		list = f.listInput(a.Params["WFVariable"])
	case "setvariable":
		name := a.text("WFVariableName")
		// One materializes an empty List with Nothing and a private empty slot.
		list = list || f.listInput(a.Params["WFInput"]) || a.Params["WFInput"] == nil && strings.HasPrefix(name, "empty-") && len(name) == 42
	case "file.select", "selectphoto", "selectcontacts":
		for _, key := range []string{"SelectMultiple", "WFSelectMultiplePhotos", "WFSelectMultiple"} {
			if a.Params[key] == true {
				list = true
			}
		}
	}
	if a.short() == "setvariable" || a.short() == "appendvariable" {
		if f.listVars == nil {
			f.listVars = map[string]bool{}
		}
		f.listVars[a.text("WFVariableName")] = list
	}
	f.saveShape(a, list)
}

func describeOutput(items []Value, list bool) (string, string) {
	if list {
		return truncate(jsonText(List(items)), previewLimit), fmt.Sprintf("list of %d", len(items))
	}
	return preview(items), kindOf(items)
}

// The name and placeholder type must come from the same native variant.
func (e *engine) variant(a Action) (string, string) {
	if v, ok := e.catalog.(interface {
		Variant(string, map[string]any) (string, string)
	}); ok {
		return v.Variant(a.Identifier, a.Params)
	}
	if e.catalog != nil {
		return e.catalog.Name(a.Identifier), e.catalog.OutputType(a.Identifier)
	}
	return "", ""
}
