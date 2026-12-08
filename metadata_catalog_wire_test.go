package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Exercise the producer and JSON response shape used by CherriActionCatalog.
// The actual C/Swift call remains a separate native integration gate.
func TestCompileTimeMetadataMobileWireParity(t *testing.T) {
	catalog, registry := p15CurrentCatalog(t)
	cliBytes, err := json.Marshal(catalog)
	if err != nil {
		t.Fatal(err)
	}
	mobileBytes, err := json.Marshal(mobileActionCatalogResponse{OK: true, Actions: currentMobileActionCatalog()})
	if err != nil {
		t.Fatal(err)
	}
	if directory := os.Getenv("CHERRI_METADATA_CATALOG_EVIDENCE_DIR"); directory != "" {
		if err := os.MkdirAll(directory, 0700); err != nil {
			t.Fatal(err)
		}
		for name, data := range map[string][]byte{"cli-actions.json": cliBytes, "mobile-response.json": mobileBytes} {
			if err := os.WriteFile(filepath.Join(directory, name), data, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	var cli []map[string]any
	var mobile struct {
		OK      bool             `json:"ok"`
		Actions []map[string]any `json:"actions"`
	}
	if err := json.Unmarshal(cliBytes, &cli); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(mobileBytes, &mobile); err != nil {
		t.Fatal(err)
	}
	if !mobile.OK || len(cli) != len(mobile.Actions) {
		t.Fatal("mobile catalog envelope or count changed")
	}
	byName := make(map[string]map[string]any, len(mobile.Actions))
	for _, entry := range mobile.Actions {
		byName[entry["name"].(string)] = entry
	}
	var metadataCount int
	for _, entry := range cli {
		name := entry["name"].(string)
		if !reflect.DeepEqual(entry, byName[name]) {
			t.Fatalf("%s: complete CLI and C-export payload facts differ", name)
		}
		typed, found := registry.LookupAction(name)
		if !found {
			t.Fatalf("%s: canonical action absent from schema", name)
		}
		for _, parameter := range typed.Parameters {
			if !parameter.CompileTimeMetadata {
				continue
			}
			metadataCount++
			encoded, err := json.Marshal(parameter)
			if err != nil {
				t.Fatal(err)
			}
			var fact map[string]any
			if err := json.Unmarshal(encoded, &fact); err != nil {
				t.Fatal(err)
			}
			if fact["compileTimeMetadata"] != true {
				t.Fatalf("%s.%s: schema JSON lost metadata capability", name, parameter.Label)
			}
		}
	}
	if metadataCount != 1 {
		t.Fatalf("original Notes metadata parameter count = %d, want 1", metadataCount)
	}
}
