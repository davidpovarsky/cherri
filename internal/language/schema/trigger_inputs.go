package schema

import "sort"

// NativeTriggerInput describes an evidence-backed event input. Its identifier
// is the native trigger family, not an individual automation's UUID.
type NativeTriggerInput struct {
	Name             string
	Family           string
	Identifier       string
	ContentItemClass string
}

// NativeTriggerInputs derives the language/editor input surface from the shared
// trigger registry. A family without a witnessed content input is not exposed.
// Native evidence: docs/apple-runtime/triggers-27/input-witness.jsonl, including
// the nineteen families with no native content item class. Constructor support
// alone is insufficient evidence of a usable event input.
func NativeTriggerInputs() []NativeTriggerInput {
	var inputs []NativeTriggerInput
	for family, spec := range NativeTriggerSpecs {
		if spec.InputName != "" && spec.InputContentItemClass != "" {
			inputs = append(inputs, NativeTriggerInput{
				Name: spec.InputName, Family: family, Identifier: spec.Identifier,
				ContentItemClass: spec.InputContentItemClass,
			})
		}
	}
	sort.Slice(inputs, func(i, j int) bool { return inputs[i].Name < inputs[j].Name })
	return inputs
}

func LookupNativeTriggerInput(name string) (NativeTriggerInput, bool) {
	for _, input := range NativeTriggerInputs() {
		if input.Name == name {
			return input, true
		}
	}
	return NativeTriggerInput{}, false
}

func NativeTriggerInputName(identifier string) (string, bool) {
	for _, input := range NativeTriggerInputs() {
		if input.Identifier == identifier {
			return input.Name, true
		}
	}
	return "", false
}
