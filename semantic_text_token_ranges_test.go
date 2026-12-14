package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"howett.net/plist"
)

// These carriers are synthetic serialization inputs. Unsupported ranges are
// preserved, not repaired or presented as Apple runtime acceptance evidence.
func TestSemanticTextTokenRangesPreserveCarrier(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		ranges     []string
		natural    bool
	}{
		{"valid_emoji_hebrew", "🍒\ufffc שלום", []string{"{2, 1}"}, true},
		{"valid_zwj_crlf", "👩‍💻\r\n\ufffc אב", []string{"{7, 1}"}, true},
		{"valid_multiple", "\ufffc🍒\ufffc", []string{"{0, 1}", "{3, 1}"}, true},
		{"split_surrogate", "🍒\ufffc שלום", []string{"{1, 1}"}, false},
		{"past_end", "🍒\ufffc שלום", []string{"{99, 1}"}, false},
		{"exact_end", "🍒\ufffc שלום", []string{"{8, 1}"}, false},
		{"negative_start", "🍒\ufffc שלום", []string{"{-1, 1}"}, false},
		{"negative_length", "🍒\ufffc שלום", []string{"{2, -1}"}, false},
		{"mixed_valid_invalid", "\ufffc🍒\ufffc", []string{"{0, 1}", "{2, 1}"}, false},
		{"not_placeholder", "A\ufffc שלום", []string{"{0, 1}"}, false},
		{"empty_length", "🍒\ufffc שלום", []string{"{2, 0}"}, false},
		{"long_length", "🍒\ufffc שלום", []string{"{2, 2}"}, false},
		{"noncanonical_start", "🍒\ufffc שלום", []string{"{02, 1}"}, false},
		{"duplicate_position", "🍒\ufffc שלום", []string{"{2, 1}", "{02, 1}"}, false},
		{"overflow_start", "🍒\ufffc שלום", []string{"{9223372036854775808, 1}"}, false},
		{"missing_comma", "🍒\ufffc שלום", []string{"{2}"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			attachments := make(map[string]any, len(tc.ranges))
			for _, key := range tc.ranges {
				attachments[key] = map[string]any{"Type": "ExtensionInput"}
			}
			token := map[string]any{
				"WFSerializationType": "WFTextTokenString",
				"Value": map[string]any{
					"string": tc.text, "attachmentsByRange": attachments,
				},
			}
			root := map[string]any{
				"WFWorkflowActions": []any{map[string]any{
					"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
					"WFWorkflowActionParameters": map[string]any{
						"UUID": "11111111-1111-4111-8111-000000000001", "WFTextActionText": token,
					},
				}},
				"WFWorkflowName":                     "SyntheticUnicode",
				"WFWorkflowClientVersion":            "4033.0.4.3",
				"WFWorkflowMinimumClientVersion":     uint64(900),
				"WFWorkflowIcon":                     map[string]any{"WFWorkflowIconStartColor": uint64(4282601983), "WFWorkflowIconGlyphNumber": uint64(61440)},
				"WFWorkflowTypes":                    []any{"ActionExtension"},
				"WFWorkflowInputContentItemClasses":  []any{"WFStringContentItem"},
				"WFWorkflowOutputContentItemClasses": []any{},
			}
			raw, err := plist.Marshal(root, plist.XMLFormat)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			input := filepath.Join(dir, "synthetic.shortcut")
			if err := os.WriteFile(input, raw, 0600); err != nil {
				t.Fatal(err)
			}
			for _, fidelity := range []string{"semantic", "lossless"} {
				t.Run(fidelity, func(t *testing.T) {
					// V2 first also checks that decompiler state is restored
					// before the following Legacy import in the same process.
					for _, mode := range []string{"v2", "legacy"} {
						t.Run(mode, func(t *testing.T) {
							result, err := ExecuteImportPipeline(ImportOptions{
								InputPath: input, OutputPath: filepath.Join(dir, fidelity+"-"+mode+".cherri"),
								Mode: mode, Fidelity: fidelity,
							})
							if err != nil {
								// The original embedded error renderer has no
								// trailing newline; keep test2json framing intact.
								fmt.Fprintln(os.Stdout)
								t.Fatal(err)
							}
							diskSource, err := os.ReadFile(result.OutputPath)
							if err != nil || string(diskSource) != result.FinalSource {
								t.Fatalf("public import file/result mismatch: %v", err)
							}
							compiled := compileForMobileMode(result.FinalSource, "SyntheticUnicode", mode, false)
							if !compiled.OK {
								t.Fatalf("public compile failed: %s\n%s", compiled.Error, result.FinalSource)
							}
							data, err := base64.StdEncoding.DecodeString(compiled.PlistBase64)
							if err != nil {
								t.Fatal(err)
							}
							var rebuilt map[string]any
							if _, err := plist.Unmarshal(data, &rebuilt); err != nil {
								t.Fatal(err)
							}
							actions, ok := rebuilt["WFWorkflowActions"].([]any)
							if !ok || len(actions) != 1 {
								t.Fatalf("expected one original action, got %#v", rebuilt["WFWorkflowActions"])
							}
							action := actions[0].(map[string]any)
							if action["WFWorkflowActionIdentifier"] != "is.workflow.actions.gettext" {
								t.Fatalf("action identity changed: %#v", action)
							}
							got := action["WFWorkflowActionParameters"].(map[string]any)["WFTextActionText"]
							if !plistValuesStrictlyEqual(token, got) {
								t.Errorf("typed text carrier changed at %s\nwant: %#v\ngot: %#v\nsource:\n%s",
									firstPlistDiffPath(token, got, "WFTextActionText"), token, got, result.FinalSource)
							}
							rawCall := strings.Contains(result.FinalSource, "rawAction(") ||
								strings.Contains(result.FinalSource, "native.action(")
							wantNatural := fidelity == "semantic" && tc.natural
							if rawCall == wantNatural {
								t.Errorf("raw fallback=%t, want natural=%t\n%s", rawCall, wantNatural, result.FinalSource)
							}
							if wantNatural && !strings.Contains(result.FinalSource, "text(") {
								t.Errorf("valid range lost natural Text action:\n%s", result.FinalSource)
							}
						})
					}
				})
			}
		})
	}
}
