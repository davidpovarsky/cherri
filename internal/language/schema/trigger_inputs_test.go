package schema

import "testing"

func TestNativeTriggerInputRegistryUsesFamilyIdentity(t *testing.T) {
	var inputs = NativeTriggerInputs()
	if len(inputs) == 0 {
		t.Fatal("missing witnessed trigger inputs")
	}
	for _, input := range inputs {
		var spec = NativeTriggerSpecs[input.Family]
		if input.Identifier != spec.Identifier || input.Name != spec.InputName || input.ContentItemClass != spec.InputContentItemClass {
			t.Fatalf("input duplicated or diverged from canonical family: %#v", input)
		}
		var name, found = NativeTriggerInputName(input.Identifier)
		if !found || name != input.Name {
			t.Fatalf("input reverse identity mismatch: %#v", input)
		}
	}
	if _, found := LookupNativeTriggerInput("notificationInput"); found {
		t.Fatal("language globals must remain case sensitive")
	}
	if _, found := NativeTriggerInputName("00000000-0000-4000-8000-000000000001"); found {
		t.Fatal("automation UUID must never be interpreted as a family input")
	}
}
