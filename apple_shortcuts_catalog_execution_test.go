package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Use the unchanged original C0 per-entry executor, parameter matrix and
// structural comparators for the new family only. The historical full-catalog
// parents still enumerate every current definition without a filter.
func TestAppleShortcutsCatalogExecution(t *testing.T) {
	catalog, reg := p10CurrentFixtureCatalog(t)
	identToNames := make(map[string][]string)
	for _, entry := range catalog {
		if entry.ShortcutIdentifier != "" {
			identToNames[entry.ShortcutIdentifier] = append(identToNames[entry.ShortcutIdentifier], entry.Name)
		}
	}
	categories := buildActionIncludeCategoryMap()
	out := os.Getenv("CHERRI_SHORTCUTS_CATALOG_EVIDENCE_DIR")
	if out != "" {
		if err := os.MkdirAll(out, 0700); err != nil {
			t.Fatal(err)
		}
	}
	fields := 0
	for _, spec := range appleShortcutsTestSpecs {
		entry, ok := catalog[spec.name]
		if !ok {
			t.Fatal("missing Shortcuts callable", spec.name)
		}
		for _, p := range entry.Parameters {
			profile := appleShortcutsWorkflowParameterProfile(entry.ShortcutIdentifier, p.Key)
			switch profile {
			case "entity", "file", "arrayEntity", "arrayFile":
				value, ok := p10NativeReferenceFixture(entry.Name, p)
				if !ok || value != "ShortcutInput" {
					t.Fatal("missing grounded Shortcuts reference fixture", entry.Name, p.Key)
				}
				native, _ := appleShortcutsTestOriginalAction(t, spec)
				state := appleShortcutsTestStateFor(t, native, p.Key, "ExtensionInput-attachment")
				if !state.NativeValid {
					t.Fatal("original native fixture is not valid", entry.Name, p.Key)
				}
				fields++
			}
		}
		t.Run(entry.Name, func(t *testing.T) {
			observer := func(mode, source string, plist []byte) {
				if out == "" {
					return
				}
				for suffix, body := range map[string][]byte{".cherri": []byte(source), ".shortcut": plist} {
					file, err := os.OpenFile(filepath.Join(out, entry.Name+"-"+mode+suffix), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
					if err != nil {
						t.Fatal(err)
					}
					if _, err := file.Write(body); err != nil {
						file.Close()
						t.Fatal(err)
					}
					if err := file.Close(); err != nil {
						t.Fatal(err)
					}
				}
			}
			// No native specimen/runtime credit is supplied. This invokes the original
			// compiler/decompiler/parameter/round-trip checks, not Apple operations.
			ev := executeSingleCatalogEntry(entry, reg, identToNames, categories, nil, observer)
			if out != "" {
				raw, err := json.MarshalIndent(ev, "", "  ")
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(out, entry.Name+".json"), raw, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if !ev.LegacySupported || !ev.V2Supported || !ev.PlistIdentifierVerified ||
				!ev.ParameterContractVerified || !ev.DecompileSupported ||
				!ev.RoundTripVerified || !ev.StructuralRoundTripPass {
				t.Fatalf("original C0 checks failed: %+v", ev)
			}
			if ev.ParameterContractDetails == nil || !ev.ParameterContractDetails.ContractPassed {
				t.Fatalf("original parameter matrix did not pass: %+v", ev.ParameterContractDetails)
			}
			if ev.NativeSpecimenParityStatus != NativeSpecimenStatusNeedsEvidence ||
				ev.AppleRuntimeExecutedStatus != "BLOCKED_DEVICE" {
				t.Fatalf("unperformed native gate received credit: %+v", ev)
			}
		})
	}
	if fields != 9 {
		t.Fatalf("grounded native reference field count=%d, want9", fields)
	}
}
