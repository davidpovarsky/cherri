package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"howett.net/plist"
)

// semanticNativeClientVersionCompile uses the public compiler's complete natural
// workflow output. The hybrid verifier preserves an imported header's absence,
// so it intentionally omits natural defaults when no raw header was imported.
func semanticNativeClientVersionCompile(src string, legacy bool) (map[string]any, error) {
	mode := "v2"
	if legacy {
		mode = "legacy"
	}
	response := compileForMobileMode(src, "Native Version", mode, false)
	if !response.OK {
		return nil, fmt.Errorf("native client version compile: %s", response.Error)
	}
	if response.Mode != mode {
		return nil, fmt.Errorf("native client version frontend changed: want %q, got %q", mode, response.Mode)
	}
	raw, err := base64.StdEncoding.DecodeString(response.PlistBase64)
	if err != nil {
		return nil, err
	}
	return decodeShortcutRawMap(raw)
}

func semanticNativeClientVersionFixture(t *testing.T, value string) (map[string]any, []byte) {
	t.Helper()
	root, err := semanticNativeClientVersionCompile("#define from watch, search\nnothing()\n", true)
	if err != nil {
		t.Fatal(err)
	}
	root["WFWorkflowClientVersion"] = value
	raw, err := plist.Marshal(root, plist.XMLFormat)
	if err != nil {
		t.Fatal(err)
	}
	return root, raw
}

func TestSemanticNativeClientVersionRoundTrip(t *testing.T) {
	for _, value := range []string{"18.0", "2600.0", "18", "", "12,7\"אב\\native\nline", "<&>", "\u2028\u2029", versions["27"]} {
		for _, mode := range []string{"legacy", "v2"} {
			t.Run(fmt.Sprintf("%s/%q", mode, value), func(t *testing.T) {
				original, raw := semanticNativeClientVersionFixture(t, value)
				response := decompileForMobileWithOptions(raw, "Native Version", mode, "semantic")
				if !response.OK {
					t.Fatal(response.Error)
				}
				for _, opaque := range []string{"#workflowheader", "native.workflow", "native.plist", "rawPlist("} {
					if strings.Contains(response.Source, opaque) {
						t.Fatalf("semantic metadata acquired an opaque carrier %q:\n%s", opaque, response.Source)
					}
				}
				if value != versions["27"] && !strings.Contains(response.Source, "nativeClientVersion") {
					t.Fatalf("nondefault native header was omitted:\n%s", response.Source)
				}
				if value == versions["27"] && strings.Contains(response.Source, "nativeClientVersion") {
					t.Fatalf("unchanged default acquired unnecessary metadata:\n%s", response.Source)
				}
				actual, err := semanticNativeClientVersionCompile(response.Source, mode == "legacy")
				if err != nil {
					t.Fatalf("semantic source failed compilation: %v\n%s", err, response.Source)
				}
				if actual["WFWorkflowClientVersion"] != value {
					t.Fatalf("native string changed: want %q, got %#v", value, actual["WFWorkflowClientVersion"])
				}
				if result := CompareShortcutDocsFullWorkflowSemantic(original, actual); !result.Equal {
					t.Fatalf("whole semantic workflow changed: %+v", result.Differences)
				}
				mutated := clonePlistMapDeep(actual)
				mutated["WFWorkflowClientVersion"] = value + "-changed"
				if CompareShortcutDocsFullWorkflowSemantic(original, mutated).Equal {
					t.Fatal("whole-workflow comparator ignored a changed client version")
				}
			})
		}
	}
}

func TestSemanticNativeClientVersionMetadataEdits(t *testing.T) {
	for _, mode := range []string{"legacy", "v2"} {
		t.Run(mode, func(t *testing.T) {
			original, raw := semanticNativeClientVersionFixture(t, "18.0")
			response := decompileForMobileWithOptions(raw, "Native Version", mode, "semantic")
			if !response.OK {
				t.Fatal(response.Error)
			}
			edited := strings.Replace(response.Source, "search", "notifications", 1)
			if edited == response.Source {
				t.Fatalf("missing editable natural workflow surface:\n%s", response.Source)
			}
			actual, err := semanticNativeClientVersionCompile(edited, mode == "legacy")
			if err != nil {
				t.Fatal(err)
			}
			expected := clonePlistMapDeep(original)
			surfaces, ok := expected["WFWorkflowTypes"].([]any)
			if !ok {
				t.Fatalf("unexpected fixture workflow surface type %T", expected["WFWorkflowTypes"])
			}
			changed := false
			for i, surface := range surfaces {
				if surface == workflowTypes["search"] {
					surfaces[i] = workflowTypes["notifications"]
					changed = true
				}
			}
			if !changed {
				t.Fatal("fixture lost the original search surface")
			}
			if actual["WFWorkflowClientVersion"] != "18.0" {
				t.Fatal("natural surface edit changed the independent native client string")
			}
			if result := CompareShortcutDocsFullWorkflowSemantic(expected, actual); !result.Equal {
				t.Fatalf("native metadata overrode an authored surface edit or changed another field: %+v", result.Differences)
			}
		})
	}
}

func TestNativeClientVersionMigrationAndPrecedence(t *testing.T) {
	for _, tc := range []struct {
		name, header, want string
	}{
		{"native_after_target", "#define version 18\n#define nativeClientVersion \"18.0\"\n", "18.0"},
		{"target_after_native", "#define nativeClientVersion \"18.0\"\n#define version 18\n", versions["18"]},
		{"native_after_native", "#define nativeClientVersion \"18.0\"\n#define nativeClientVersion \"2600.0\"\n", "2600.0"},
		{"empty", "#define nativeClientVersion \"\"\n", ""},
		{"markup", "#define nativeClientVersion \"<&>\"\n", "<&>"},
		{"line_separators", "#define nativeClientVersion \"\\u2028\\u2029\"\n", "\u2028\u2029"},
		{"escaped", "#define nativeClientVersion \"12,7\\\"אב\\\\native\\nline\"\n", "12,7\"אב\\native\nline"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			legacy := tc.header + "#define from watch, search\nnothing()\n"
			want, err := semanticNativeClientVersionCompile(legacy, true)
			if err != nil {
				t.Fatal(err)
			}
			if want["WFWorkflowClientVersion"] != tc.want {
				t.Fatalf("Legacy metadata order/value changed: want %q, got %#v", tc.want, want["WFWorkflowClientVersion"])
			}
			v2, err := MigrateSemanticLegacySourceToV2Strict(legacy)
			if err != nil {
				t.Fatal(err)
			}
			actual, err := semanticNativeClientVersionCompile(v2, false)
			if err != nil {
				t.Fatalf("migrated source failed: %v\n%s", err, v2)
			}
			if actual["WFWorkflowClientVersion"] != tc.want {
				t.Fatalf("migration changed string/precedence: want %q, got %#v", tc.want, actual["WFWorkflowClientVersion"])
			}
			if result := CompareShortcutDocsFullWorkflowSemantic(want, actual); !result.Equal {
				t.Fatalf("migration changed another workflow field: %+v", result.Differences)
			}
		})
	}
	// These source-literal controls exercise the actual migrator and V2 parser
	// without assuming that XML plist transport permits every control rune.
	for name, value := range map[string]string{"backspace": "\b", "formfeed": "\f", "literal_backslashes": "\\b\\f"} {
		t.Run("literal_escape/"+name, func(t *testing.T) {
			literal, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			migrated, err := MigrateSemanticLegacySourceToV2Strict("#define nativeClientVersion " + string(literal) + "\nnothing()\n")
			if err != nil {
				t.Fatal(err)
			}
			file := source.NewFile(source.DocumentID("native-version-escape.cherri"), "native-version-escape.cherri", 1, migrated)
			parser := syntax.NewParser(file)
			program := parser.ParseProgram()
			if len(parser.Errors()) != 0 {
				t.Fatal(parser.Errors())
			}
			found := 0
			for _, declaration := range program.Declarations {
				header, ok := declaration.(*syntax.ShortcutDecl)
				if !ok || header.Metadata == nil {
					continue
				}
				for _, field := range header.Metadata.Fields {
					if field.Name != "nativeClientVersion" {
						continue
					}
					found++
					decoded, ok := field.Value.(*syntax.LiteralExpr)
					if !ok || decoded.Type != syntax.TokenString || decoded.Value != value {
						t.Fatalf("migration changed native string escape: want %q, got %#v\n%s", value, field.Value, migrated)
					}
				}
			}
			if found != 1 {
				t.Fatalf("native metadata occurrence changed: %d\n%s", found, migrated)
			}
		})
	}
}

func TestNativeClientVersionRejectsNonliteral(t *testing.T) {
	for _, value := range []string{"", "18.0", "null", "true", "{}", "\"18.0\" \"extra\"", "\"unterminated"} {
		t.Run("legacy/"+value, func(t *testing.T) {
			source := "#define nativeClientVersion " + value + "\nnothing()\n"
			if root, err := semanticNativeClientVersionCompile(source, true); err == nil || root != nil {
				t.Fatalf("invalid metadata reached native output: value=%q root=%v err=%v", value, root, err)
			}
			if migrated, err := MigrateSemanticLegacySourceToV2Strict(source); err == nil || migrated != "" {
				t.Fatalf("invalid metadata migrated silently: value=%q source=%q err=%v", value, migrated, err)
			}
		})
	}
	for _, value := range []string{"18.0", "none", "true", "{}", "versionVariable", "text(\"18.0\")"} {
		t.Run("v2/"+value, func(t *testing.T) {
			source := "shortcut \"Invalid Native Version\" { nativeClientVersion: " + value + " }\nnothing()\n"
			if raw, err := CompileSourceToPlist("native-client-version-invalid.cherri", source); err == nil || len(raw) != 0 {
				t.Fatalf("nonliteral metadata reached native output: value=%q bytes=%d err=%v", value, len(raw), err)
			}
		})
	}
}

func TestNativeClientVersionDoesNotChangeTargetBounds(t *testing.T) {
	for _, mode := range []string{"legacy", "v2"} {
		for _, tc := range []struct {
			target, native string
			allowed        bool
		}{
			{"12", "9999.0", false},
			{"16.2", "0", true},
			{"16.2", "18", true},
		} {
			t.Run(mode+"/"+tc.target+"/"+tc.native, func(t *testing.T) {
				nativeLiteral, err := json.Marshal(tc.native)
				if err != nil {
					t.Fatal(err)
				}
				source := fmt.Sprintf("#define version %s\n#define nativeClientVersion %s\n#include 'actions/device'\nisCharging()\n", tc.target, nativeLiteral)
				if mode == "v2" {
					source = fmt.Sprintf("shortcut \"Native Version Target\" { minVersion: %q\nnativeClientVersion: %s }\nisCharging()\n", tc.target, nativeLiteral)
				}
				root, err := semanticNativeClientVersionCompile(source, mode == "legacy")
				if !tc.allowed {
					if err == nil || root != nil {
						t.Fatalf("native client string bypassed the OS target: root=%v err=%v", root, err)
					}
					wantDiagnostic := "not available"
					if mode == "v2" {
						wantDiagnostic = analysis.CodeUnsupportedTarget
					}
					if !strings.Contains(err.Error(), wantDiagnostic) {
						t.Fatalf("unrelated failure satisfied the target bound: want %q, got %v", wantDiagnostic, err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if root["WFWorkflowClientVersion"] != tc.native {
					t.Fatalf("native string was interpreted as an OS version: %#v", root["WFWorkflowClientVersion"])
				}
			})
		}
	}
}
