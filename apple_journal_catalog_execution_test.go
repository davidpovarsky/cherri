package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Run the unchanged original C0 entry, six parameter dimensions and structural
// executor on the two new entries only. Native helper proof is not runtime credit.
func TestAppleJournalCatalogExecution(t *testing.T) {
	catalog, reg := p10CurrentFixtureCatalog(t)
	identToNames := make(map[string][]string)
	for _, entry := range catalog {
		if entry.ShortcutIdentifier != "" {
			identToNames[entry.ShortcutIdentifier] = append(identToNames[entry.ShortcutIdentifier], entry.Name)
		}
	}
	categories := buildActionIncludeCategoryMap()
	out := os.Getenv("CHERRI_JOURNAL_CATALOG_EVIDENCE_DIR")
	if out != "" {
		if err := os.MkdirAll(out, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, spec := range appleJournalTestSpecs {
		t.Run(spec.name, func(t *testing.T) {
			entry, ok := catalog[spec.name]
			if !ok {
				t.Fatal("missing original public Journal callable")
			}
			native, _ := appleJournalTestOriginal(t, spec)
			for _, parameter := range entry.Parameters {
				switch appleJournalWorkflowParameterProfile(entry.ShortcutIdentifier, parameter.Key) {
				case "entity", "arrayFile", "date":
					value, ok := p10NativeReferenceFixture(entry.Name, parameter)
					if !ok || value != "ShortcutInput" {
						t.Fatal("missing grounded positive native fixture", parameter)
					}
					found := false
					for _, field := range native.Parameters {
						if field.Key != parameter.Key {
							continue
						}
						for _, state := range field.States {
							if (state.Name == "ExtensionInput-text" || state.Name == "ExtensionInput-attachment") && state.Constructed && state.NativeValid {
								found = true
							}
						}
					}
					if !found {
						t.Fatal("positive fixture has no original valid native carrier", parameter)
					}
				}
			}
			observer := func(mode, source string, data []byte) {
				if out == "" {
					return
				}
				for suffix, body := range map[string][]byte{".cherri": []byte(source), ".shortcut": data} {
					file, err := os.OpenFile(filepath.Join(out, entry.Name+"-"+mode+suffix), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
					if err != nil {
						t.Fatal(err)
					}
					if _, err = file.Write(body); err != nil {
						file.Close()
						t.Fatal(err)
					}
					if err = file.Close(); err != nil {
						t.Fatal(err)
					}
				}
			}
			ev := executeSingleCatalogEntry(entry, reg, identToNames, categories, nil, observer)
			if out != "" {
				raw, err := json.MarshalIndent(ev, "", "  ")
				if err != nil {
					t.Fatal(err)
				}
				if err = os.WriteFile(filepath.Join(out, entry.Name+".json"), raw, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if !ev.LegacySupported || !ev.V2Supported || !ev.PlistIdentifierVerified || !ev.ParameterContractVerified ||
				!ev.DecompileSupported || !ev.RoundTripVerified || !ev.StructuralRoundTripPass ||
				ev.ParameterContractDetails == nil || !ev.ParameterContractDetails.ContractPassed {
				t.Fatalf("original C0 entry/parameter/structural checks failed: %+v", ev)
			}
			if ev.NativeSpecimenParityStatus != NativeSpecimenStatusNeedsEvidence || ev.AppleRuntimeExecutedStatus != "BLOCKED_DEVICE" {
				t.Fatalf("unperformed native specimen/runtime gate received credit: %+v", ev)
			}
		})
	}
}
