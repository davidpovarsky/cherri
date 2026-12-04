package main

import (
	"fmt"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

func TestP15SchemaCanonicalLabels(t *testing.T) {
	want := p15CurrentNativeCatalogIdentities(t)
	catalog := p15SchemaJSON(t, p15SchemaRun(t, ".", "go", "run", ".", "--actions-json"))
	actions, ok := catalog["actions"].([]any)
	if !ok || len(actions) != len(want) {
		t.Fatalf("unexpected live action catalog: %T with %d rows; current definitions require %d", catalog["actions"], len(actions), len(want))
	}
	var identities []catalogActionInfo
	for _, raw := range actions {
		entry, ok := raw.(map[string]any)
		if !ok {
			t.Fatal("live action catalog contains a non-object row")
		}
		name, ok := entry["name"].(string)
		if !ok || name == "" {
			t.Fatal("live action catalog contains an invalid name")
		}
		var identifier string
		if raw, present := entry["shortcutIdentifier"]; present {
			identifier, ok = raw.(string)
			if !ok {
				t.Fatalf("live catalog identifier has an invalid type for %s", name)
			}
		}
		var construct bool
		if raw, present := entry["compilerConstruct"]; present {
			construct, ok = raw.(bool)
			if !ok {
				t.Fatalf("live catalog construct kind has an invalid type for %s", name)
			}
		}
		identities = append(identities, catalogActionInfo{Name: name, ShortcutIdentifier: identifier, CompilerConstruct: construct})
	}
	p15RequireCurrentNativeCatalog(t, identities)
	for _, raw := range actions {
		action := raw.(map[string]any)
		seen := map[string]bool{}
		params, _ := action["parameters"].([]any)
		for _, p := range params {
			label := p.(map[string]any)["name"].(string)
			if label == "" || seen[label] {
				t.Errorf("canonical action %s has empty/duplicate label %q", action["name"], label)
			}
			seen[label] = true
		}
	}
}

func TestP15SchemaCorrectedLabelNativeBindings(t *testing.T) {
	for _, tc := range []struct {
		name, source, identifier string
		labels                   map[string]string
		text                     map[string]string
	}{
		{
			"streetAddress",
			"streetAddress(addressLine1: \"Line one\", addressLine2: \"Line two\", city: \"City\", state: \"State\", country: \"Country\", zipCode: 12345)",
			"is.workflow.actions.address",
			map[string]string{"addressLine1": "WFAddressLine1", "addressLine2": "WFAddressLine2"},
			map[string]string{"WFAddressLine1": "Line one", "WFAddressLine2": "Line two", "WFCity": "City", "WFState": "State", "WFCountry": "Country"},
		},
		{
			"getDeviceUsage",
			"getDeviceUsage(usageType: \"all\", during: \"today\", startTime: \"09:00\", endTime: \"17:00\")",
			"com.apple.intelligenceplatform.IntelligencePlatform.IntelligencePlatformDataActionsAppIntentsExtension.CalculateAppUsageIntent",
			map[string]string{"startTime": "startTime", "endTime": "endTime"},
			map[string]string{"startTime": "09:00", "endTime": "17:00"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			action, found := schema.DefaultRegistry().LookupAction(tc.name)
			if !found {
				t.Fatal("canonical action missing")
			}
			for label, wire := range tc.labels {
				param, found := action.ParameterByLabel(label)
				if !found || param.WireKey != wire {
					t.Fatalf("label %s did not resolve to %s", label, wire)
				}
			}
			actions := compileDebugFixture(t, tc.source, false)
			if err := p15M02MainVoidDebugError(actions); err != nil {
				t.Fatal(err)
			}
			if len(actions) != 2 || actions[0].WFWorkflowActionIdentifier != tc.identifier {
				t.Fatalf("wrong native action identity/cardinality: %+v", actions)
			}
			for wire, want := range tc.text {
				value := actions[0].WFWorkflowActionParameters[wire]
				if err := p15CheckLiteralText(value, want); err != nil {
					t.Fatalf("%s: %v", wire, err)
				}
				if p15CheckLiteralText(value, want+"corrupt") == nil {
					t.Fatal("native label oracle accepted a wrong value")
				}
			}
			if tc.name == "streetAddress" && fmt.Sprint(actions[0].WFWorkflowActionParameters["WFPostalCode"]) != "12345" {
				t.Fatal("postal code changed")
			}
		})
	}
}
