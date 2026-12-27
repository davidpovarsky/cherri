package main

import "strings"

// A self-call transports the same argument in the array and in named slots.
// Remember only the field codecs. Every value and reference comes from One.
type oneCallFields struct {
	Rotation   int
	ArrayBoxes []int `plist:",omitempty"`
	States     map[string]string
	Arguments  []string
}

func callFields(p map[string]any) []any {
	items, _ := oneMap(oneMap(p["WFItems"])["Value"])["WFDictionaryFieldValueItems"].([]any)
	return items
}
func callKey(item any) string {
	return strVal(oneMap(oneMap(oneMap(item)["WFKey"])["Value"])["string"])
}
func callFieldState(item any) string {
	v := oneMap(oneMap(item)["WFValue"])
	switch state := strVal(v["WFSerializationType"]); state {
	case arrayFieldState, dictionaryFieldState:
		return state
	case "WFDictionaryFieldValue":
		if oneMap(v["Value"])["WFSerializationType"] == state {
			return state
		}
	}
	return ""
}
func oneCallEncoding(p map[string]any) *oneCallFields {
	items := callFields(p)
	f := &oneCallFields{States: map[string]string{}}
	// Cherri 2.4 writes the three fields in any cyclic order.
	if len(items) == 3 {
		for i := range items {
			if callKey(items[i]) == "cherri_functions" && callKey(items[(i+1)%3]) == "function" && callKey(items[(i+2)%3]) == "arguments" {
				f.Rotation = (4 - i) % 3
			}
		}
	}
	for _, item := range items {
		k := callKey(item)
		if strings.HasPrefix(k, "arg_") {
			if state := callFieldState(item); state != "" {
				f.States[k] = state
			}
		}
		if k == "arguments" {
			args, _ := oneMap(oneMap(item)["WFValue"])["Value"].([]any)
			for i, arg := range args {
				if field := arrayBox(arg); field != nil && callFieldState(field) == arrayFieldState {
					f.ArrayBoxes = append(f.ArrayBoxes, i)
				}
				f.Arguments = append(f.Arguments, callFieldState(arg))
			}
		}
	}
	return f
}

// Legacy list parameters are wrapped as a one-key dictionary.
func arrayBox(item any) any {
	v := oneMap(oneMap(item)["WFValue"])
	if v["WFSerializationType"] != "WFDictionaryFieldValue" {
		return nil
	}
	if inner := oneMap(v["Value"]); inner["WFSerializationType"] == "WFDictionaryFieldValue" {
		v = inner
	}
	items, _ := oneMap(v["Value"])["WFDictionaryFieldValueItems"].([]any)
	if len(items) == 1 && callKey(items[0]) == "array" {
		return items[0]
	}
	return nil
}

func restoreCallField(item any, state string) {
	field := oneMap(item)
	v := oneMap(field["WFValue"])
	switch state {
	case dictionaryFieldState, arrayFieldState:
		if v["WFSerializationType"] != "WFTextTokenAttachment" {
			return
		}
		field["WFItemType"] = int(itemTypeDict)
		if state == arrayFieldState {
			field["WFItemType"] = int(itemTypeArray)
		}
	case "WFDictionaryFieldValue":
		if v["WFSerializationType"] != state || oneMap(v["Value"])["WFSerializationType"] != nil {
			return
		}
	default:
		return
	}
	field["WFValue"] = map[string]any{"WFSerializationType": state, "Value": v}
}
func (f *oneCallFields) restore(p map[string]any) {
	items := callFields(p)
	for _, item := range items {
		k := callKey(item)
		if k == "arguments" {
			args, _ := oneMap(oneMap(item)["WFValue"])["Value"].([]any)
			for _, i := range f.ArrayBoxes {
				if i >= 0 && i < len(args) {
					restoreCallField(arrayBox(args[i]), arrayFieldState)
				}
			}
			for i, arg := range args {
				if i < len(f.Arguments) {
					restoreCallField(arg, f.Arguments[i])
				}
			}
		} else {
			restoreCallField(item, f.States[k])
		}
	}
	if len(items) == 3 && callKey(items[0]) == "arguments" && callKey(items[1]) == "cherri_functions" && callKey(items[2]) == "function" {
		switch f.Rotation {
		case 1:
			items[0], items[1], items[2] = items[1], items[2], items[0]
		case 2:
			items[0], items[1], items[2] = items[2], items[0], items[1]
		}
	}
}
