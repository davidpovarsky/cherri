package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"howett.net/plist"
)

// These source fixtures are the exact unsigned outputs of the original ea124
// compiler. They are public synthetic inputs, not an Apple runtime observation.
func nextNestedContainerFixture(t *testing.T, name string, format int) (*NativeShortcutDocument, string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "hybrid-nested-containers", name+".shortcut"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := DecodeNativeShortcutDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	if format == plist.BinaryFormat {
		data, err = plist.Marshal(doc.RawRoot, plist.BinaryFormat)
		if err != nil {
			t.Fatal(err)
		}
	}
	input := filepath.Join(t.TempDir(), name+".shortcut")
	if err = os.WriteFile(input, data, 0600); err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeNativeShortcutDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	return decoded, input
}

func nextNestedRoundTrip(t *testing.T, doc *NativeShortcutDocument, result *ImportResult) map[string]any {
	t.Helper()
	var compiled map[string]any
	var err error
	if result.Mode == "legacy" {
		compiled, err = compileLegacySourceToRawMapInMemory(result.FinalSource)
	} else {
		var data []byte
		data, err = CompileSourceToPlist("nested_roundtrip.cherri", result.FinalSource)
		if err == nil {
			compiled, err = decodeShortcutRawMap(data)
		}
	}
	if err != nil {
		t.Fatalf("actual %s compile: %v\n%s", result.Mode, err, result.FinalSource)
	}
	if !plistValuesStrictlyEqual(doc.RawRoot, compiled) {
		t.Fatalf("full typed workflow mismatch: %s", firstPlistDiffPath(doc.RawRoot, compiled, ""))
	}
	if hasImportProvenanceKey(compiled) {
		t.Fatal("private import metadata escaped")
	}
	return compiled
}

func TestNEXTRecursiveV2ImportIsNaturalAndExact(t *testing.T) {
	for _, name := range []string{"nested_dictionary", "array_dictionaries", "empty_and_recursive"} {
		for _, format := range []struct {
			name  string
			value int
		}{{"xml", plist.XMLFormat}, {"binary", plist.BinaryFormat}} {
			t.Run(name+"/"+format.name, func(t *testing.T) {
				doc, input := nextNestedContainerFixture(t, name, format.value)
				result, err := ExecuteImportPipeline(ImportOptions{InputPath: input, OutputPath: filepath.Join(t.TempDir(), "imported.cherri"), Mode: "v2", Fidelity: "hybrid"})
				if err != nil {
					t.Fatal(err)
				}
				nextNestedRoundTrip(t, doc, result)
				if result.Plan == nil || len(result.Plan.Decisions) == 0 {
					t.Fatal("missing actual import plan")
				}
				decision := result.Plan.Decisions[0]
				if decision.Classification != "NATURAL_VERIFIED" {
					t.Fatalf("recursive Dictionary remains %s (%s); expected editable verified V2 source", decision.Classification, decision.ReasonCode)
				}
				if !strings.HasPrefix(decision.V2Call, "let ") || strings.Contains(decision.V2Call, "native.action") {
					t.Fatalf("not an authored natural Dictionary expression: %s", decision.V2Call)
				}
			})
		}
	}
}
