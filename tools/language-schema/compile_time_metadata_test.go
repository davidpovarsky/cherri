package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/schema"
)

func TestCompileTimeMetadataPreservesCompilerConstraint(t *testing.T) {
	parameter := LegacyParameter{Name: "filter", Key: "WFContentItemFilter", Type: "variable", Optional: true, CompileTimeMetadata: true}
	action := LegacyAction{Name: "filterNotesNative", ShortcutIdentifier: "is.workflow.actions.filter.notes", Parameters: []LegacyParameter{parameter}}
	for _, encodings := range []*AppleEncodingsData{nil, {
		ActionParameters: map[string][]AppleParameterEncoding{
			action.ShortcutIdentifier: {{Key: parameter.Key, Class: "WFVariablePickerParameter", SingleStateClass: "WFVariableParameterState"}},
		},
	}} {
		forms, evidence := determineAcceptedFormsAndEvidence(&action, parameter, effectiveParameterCodec(parameter), encodings)
		if !slices.Equal(forms, []string{schema.AcceptedFormMetadata}) || evidence != "EvidenceInferred" ||
			effectiveParameterCodec(parameter) != backend.CodecToken {
			t.Fatalf("native attachment inference overrode the compiler metadata boundary: %v %s", forms, evidence)
		}
	}
	generated := generateGoCode(&LegacyCatalog{Actions: []LegacyAction{action}})
	if strings.Count(generated, "CompileTimeMetadata: true,") != 1 ||
		!strings.Contains(generated, `AcceptedForms: []string{"metadata"}`) {
		t.Fatal("generated source dropped the declared metadata fact or its existing input constraint")
	}
	ordinary := action
	ordinary.Parameters = append([]LegacyParameter(nil), action.Parameters...)
	ordinary.Parameters[0].CompileTimeMetadata = false
	if strings.Contains(generateGoCode(&LegacyCatalog{Actions: []LegacyAction{ordinary}}), "CompileTimeMetadata:") {
		t.Fatal("generator invented a metadata declaration on an ordinary runtime input")
	}
	if err := validateCatalogFacts(&LegacyCatalog{Actions: []LegacyAction{action}}); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []struct {
		name  string
		apply func(*LegacyParameter)
	}{
		{"literal", func(p *LegacyParameter) { p.Literal = true }},
		{"reference", func(p *LegacyParameter) { p.Reference = true }},
		{"variadic", func(p *LegacyParameter) { p.Infinite = true }},
		{"scalar", func(p *LegacyParameter) { p.Type = "text" }},
		{"enum", func(p *LegacyParameter) { p.Enum = "syntheticValidationOnly" }},
	} {
		t.Run(mutate.name, func(t *testing.T) {
			changed := action
			changed.Parameters = append([]LegacyParameter(nil), action.Parameters...)
			mutate.apply(&changed.Parameters[0])
			if err := validateCatalogFacts(&LegacyCatalog{Actions: []LegacyAction{changed}}); err == nil ||
				!strings.Contains(err.Error(), "incompatible compile-time metadata declaration") {
				t.Fatalf("contradictory metadata declaration accepted: %v", err)
			}
		})
	}
}
