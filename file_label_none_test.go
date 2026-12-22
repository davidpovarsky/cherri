package main

import (
	"maps"
	"slices"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

// Color 0 removes a label. The map, the legacy enum and the V2 registry must
// agree on it: decompiling a name one of them lacks gives source that fails.
func TestFileLabelNoneRoundTrips(t *testing.T) {
	var want = slices.Sorted(maps.Keys(fileLabelsMap))
	if got := slices.Sorted(slices.Values(enumerations["fileLabel"])); !slices.Equal(got, want) {
		t.Fatalf("legacy enum %v, label map %v", got, want)
	}
	var registryEnum, _ = schema.DefaultRegistry().LookupEnum("fileLabel")
	if got := slices.Sorted(slices.Values(registryEnum)); !slices.Equal(got, want) {
		t.Fatalf("V2 registry %v, label map %v", got, want)
	}

	var arguments = actions["labelFile"].decomp(&ShortcutAction{WFWorkflowActionParameters: map[string]any{
		"WFInput": "file", "WFLabelColorNumber": 0,
	}})
	if arguments[1] != `"none"` {
		t.Fatalf("color 0 decompiled to %s", arguments[1])
	}
	var parameters = actions["labelFile"].appendParamsFunc([]actionArgument{{}, {valueType: String, value: "none"}})
	if parameters["WFLabelColorNumber"] != 0 {
		t.Fatalf("none compiled to %v", parameters["WFLabelColorNumber"])
	}
}
