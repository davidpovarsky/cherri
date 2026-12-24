package protocol

import (
	"encoding/json"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

func TestCapabilitiesExposeSharedTriggerCatalog(t *testing.T) {
	var registry = schema.DefaultRegistry()
	var caps = BuildCapabilities(registry)
	if caps.ActionCount != len(registry.AllActions()) || caps.SchemaFingerprint != registry.Fingerprint() {
		t.Fatal("trigger metadata changed native action identity")
	}
	if len(caps.Triggers) != len(schema.NativeTriggerSpecs) || caps.TriggerFingerprint != schema.NativeTriggerFingerprint() {
		t.Fatal("shared trigger inventory or identity missing")
	}
	var inputCount int
	for _, trigger := range caps.Triggers {
		if trigger.InputName != "" {
			inputCount++
		}
		if trigger.Family == "timeOfDay" {
			var found bool
			for _, parameter := range trigger.Parameters {
				if parameter.Name == "time" {
					found = parameter.NativeKeys["ios"] == "WFTimeComponents" && parameter.NativeKeys["macos"] == "WFTime"
				}
			}
			if !found {
				t.Fatal("consumer did not receive native platform date distinction")
			}
		}
	}
	if inputCount != 9 {
		t.Fatalf("input-bearing families: %d", inputCount)
	}
	var data, err = json.Marshal(caps)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	if wire["triggerFingerprint"] != caps.TriggerFingerprint || len(wire["triggers"].([]any)) != len(schema.NativeTriggerSpecs) {
		t.Fatal("trigger discovery absent on protocol wire")
	}
}

func TestTriggerCatalogFollowsSharedRegistryWithoutMutation(t *testing.T) {
	var before = schema.NativeTriggerFingerprint()
	var original = schema.NativeTriggerSpecs["charging"]
	defer func() { schema.NativeTriggerSpecs["charging"] = original }()
	var modified = original
	modified.Events = append(append([]string(nil), original.Events...), "synthetic")
	schema.NativeTriggerSpecs["charging"] = modified
	var changed = BuildCapabilities(nil)
	if changed.TriggerFingerprint == before {
		t.Fatal("shared registry change did not reach consumer identity")
	}
	var found bool
	for _, entry := range changed.Triggers {
		if entry.Family == "charging" {
			for _, parameter := range entry.Parameters {
				if parameter.Name == "event" {
					found = parameter.Choices[len(parameter.Choices)-1] == "synthetic"
					parameter.Choices[0] = "consumer mutation"
				}
			}
		}
	}
	if !found || schema.NativeTriggerSpecs["charging"].Events[0] != original.Events[0] {
		t.Fatal("catalog propagation missing or consumer mutated compiler registry")
	}
}
