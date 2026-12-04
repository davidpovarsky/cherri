package main

import (
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/service"
)

// Exercise the original C-export response producer, rather than inferring
// completion availability solely from the generated registry's contents.
func TestP10_MobileCompletionUsesCanonicalActions(t *testing.T) {
	resetCompilerStateFully()
	schema.ResetDefaultRegistry()
	resetParser()
	markBuiltins()
	defineRawAction()
	loadStandardActions()

	catalog := buildActionCatalog()
	// The mobile API uses one-based line and UTF-16 column coordinates.
	response := completeForMobile("", 1, 1)
	registry := schema.DefaultRegistry()
	if response.SchemaFingerprint != registry.Fingerprint() {
		t.Fatalf("completion schema fingerprint = %q, want %q", response.SchemaFingerprint, registry.Fingerprint())
	}

	named := 0
	for _, action := range catalog {
		if action.CompilerConstruct {
			continue
		}
		named++
		found := 0
		for _, item := range response.Items {
			if item.Label != action.Name || item.Kind != int(service.CompletionKindFunction) {
				continue
			}
			found++
			if item.Documentation != action.Description {
				t.Errorf("%s completion documentation differs from the canonical catalog", action.Name)
			}
			if item.InsertText != action.InsertionSnippet {
				t.Errorf("%s completion insertion = %q, want %q", action.Name, item.InsertText, action.InsertionSnippet)
			}
		}
		if found != 1 {
			t.Errorf("%s has %d function completions, want exactly one", action.Name, found)
		}
	}
	if named == 0 {
		t.Fatal("canonical named action inventory is empty")
	}
}
