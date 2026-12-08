package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/schema"
)

func TestAppleNotesFilterMetadataCapability(t *testing.T) {
	catalog, registry := p15CurrentCatalog(t)
	var metadataCount int
	for _, action := range catalog {
		for _, parameter := range action.Parameters {
			if !parameter.CompileTimeMetadata {
				continue
			}
			metadataCount++
			if action.Name != "filterNotesNative" || parameter.Name != "filter" ||
				parameter.Key != "WFContentItemFilter" || parameter.Type != string(Variable) ||
				parameter.Literal || parameter.Reference || parameter.Infinite || !parameter.Optional {
				t.Fatalf("compile-time metadata declaration escaped its original input boundary: %+v %+v", action, parameter)
			}
		}
	}
	if metadataCount != 1 {
		t.Fatalf("expected the one original Notes metadata input, got %d", metadataCount)
	}
	typed, found := registry.LookupAction("filterNotesNative")
	if !found || !typed.Parameters[0].CompileTimeMetadata || !slices.Equal(typed.Parameters[0].AcceptedForms, []string{schema.AcceptedFormMetadata}) ||
		typed.Parameters[0].Codec != backend.CodecToken || typed.Parameters[0].Literal || typed.Parameters[0].Reference ||
		typed.Parameters[0].EvidenceStatus != schema.EvidenceInferred {
		t.Fatal("typed metadata capability invented an attachment, pure literal, codec or native-evidence claim")
	}
	for _, composed := range []bool{false, true} {
		if !backend.ParameterRequiresReference(backend.CodecToken, "WFContentItemFilter", typed.Parameters[0].AcceptedForms, composed) {
			t.Fatal("metadata changed the original token-codec scalar path")
		}
	}
	encoded, err := json.Marshal(catalog)
	if err != nil || strings.Count(string(encoded), "\"compileTimeMetadata\":true") != 1 {
		t.Fatalf("catalog wire capability missing or duplicated: %v", err)
	}
}

func TestAppleNotesFilterMetadataCatalogContract(t *testing.T) {
	catalog, registry := p15CurrentCatalog(t)
	byName, err := p15CatalogByName(catalog)
	if err != nil {
		t.Fatal(err)
	}
	entry := byName["filterNotesNative"]
	contract := verifyCatalogActionParameterContract(entry, registry, buildActionIncludeCategoryMap())
	if !contract.ContractPassed || len(contract.MetadataArguments) != 2 {
		t.Fatalf("metadata boundary and original dimensions did not pass: %+v", contract)
	}
	for _, rejection := range contract.MetadataArguments {
		if rejection.Status != ParamCheckStatusPass || rejection.SubKind != "COMPILE_TIME_METADATA_REJECTED" ||
			!strings.Contains(rejection.TestInput, "LITERAL CONTROL:") || !strings.Contains(rejection.TestInput, "@metadataValue") {
			t.Fatalf("metadata refusal lacks its executed control: %+v", rejection)
		}
	}
	dynamic := contract.DynamicReference
	if dynamic.Status != ParamCheckStatusPass || dynamic.SubKind != "DYNAMIC_VARIABLE_ACCEPTED" ||
		!strings.Contains(dynamic.ExpectedBehavior, "sortOrder") || !strings.Contains(dynamic.TestInput, "@dynVar") {
		t.Fatalf("the genuine runtime slot did not retain a dynamic token: %+v", dynamic)
	}
	t.Run("missing_declaration_reproduces_original_failure", func(t *testing.T) {
		broken := entry
		broken.Parameters = append([]catalogParameter(nil), entry.Parameters...)
		broken.Parameters[0].CompileTimeMetadata = false
		result := verifyCatalogActionParameterContract(broken, registry, buildActionIncludeCategoryMap())
		if result.ContractPassed || result.DynamicReference.Status != ParamCheckStatusFail ||
			!strings.Contains(result.DynamicReference.FailureReason, "rejected for parameter filter") {
			t.Fatalf("the original missing-capability failure was hidden: %+v", result)
		}
	})
	for _, status := range []string{ParamCheckStatusFail, ParamCheckStatusNotTested, ParamCheckStatusNotApplicable, ParamCheckStatusBlockedMissingEvidence} {
		t.Run("metadata_gate_"+status, func(t *testing.T) {
			broken := contract
			broken.MetadataArguments = append([]DimensionCheckEvidence(nil), contract.MetadataArguments...)
			broken.MetadataArguments[0].Status = status
			evaluateContractPassed(&broken)
			if broken.ContractPassed || !strings.Contains(broken.FailureReason, "metadataArguments") {
				t.Fatalf("metadata %s was allowed to satisfy the original gate", status)
			}
		})
	}
}
