package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"howett.net/plist"
)

func TestSemanticTextTokenLiteralArgument(t *testing.T) {
	def := actionDefinition{parameters: []parameterDefinition{{key: "WFOutput", validType: String}}}
	for _, text := range []string{"FAIL", "", "a\n\"quoted\"\\", "123"} {
		token := map[string]any{"WFSerializationType": "WFTextTokenString", "Value": map[string]any{"string": text}}
		action := ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.output", WFWorkflowActionParameters: map[string]any{"WFOutput": token}}
		var got strings.Builder
		decompActionArguments(&got, &def, &action)
		if got.String() != formatCherriDoubleQuotedString(text) {
			t.Fatalf("literal %q became %q", text, got.String())
		}
	}
}

// Future keys are synthetic preservation boundaries, not claimed Apple-native
// fields. A readable import must not discard them merely because known fields
// in the same carrier can be rendered.
func TestSemanticTextTokenUnknownFieldsPreserveCarrier(t *testing.T) {
	for _, tc := range []struct {
		name, level string
		payload     any
		multiple    bool
		natural     bool
	}{
		{"supported_control", "", nil, false, true},
		{"supported_multiple", "", nil, true, true},
		{"token_metadata", "token", semanticTokenFieldPayload(), false, false},
		{"value_metadata", "value", semanticTokenFieldPayload(), false, false},
		{"attachment_metadata", "attachment", semanticTokenFieldPayload(), false, false},
		{"token_false", "token", false, false, false},
		{"value_zero", "value", uint64(0), false, false},
		{"attachment_empty_list", "attachment", []any{}, false, false},
		{"mixed_known_and_extended", "attachment", semanticTokenFieldPayload(), true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key := "{2, 1}"
			text := "🍒\ufffc שלום"
			attachments := map[string]any{
				key: map[string]any{"Type": "ExtensionInput"},
			}
			if tc.multiple {
				text, key = "\ufffc🍒\ufffc", "{3, 1}"
				attachments = map[string]any{
					"{0, 1}": map[string]any{"Type": "ExtensionInput"},
					key:      map[string]any{"Type": "ExtensionInput"},
				}
			}
			value := map[string]any{"string": text, "attachmentsByRange": attachments}
			token := map[string]any{"WFSerializationType": "WFTextTokenString", "Value": value}
			switch tc.level {
			case "token":
				token["SyntheticFutureTokenMetadata"] = tc.payload
			case "value":
				value["SyntheticFutureValueMetadata"] = tc.payload
			case "attachment":
				attachments[key].(map[string]any)["SyntheticFutureReferenceMetadata"] = tc.payload
			}
			root := baseTestHeader()
			root["WFWorkflowActions"] = []any{map[string]any{
				"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
				"WFWorkflowActionParameters": map[string]any{
					"UUID": "11111111-1111-4111-8111-000000000001", "WFTextActionText": token,
				},
			}}
			raw, err := plist.Marshal(root, plist.XMLFormat)
			if err != nil {
				t.Fatal(err)
			}
			// Compare the typed decoded input, not a repaired or normalized
			// model manufactured from the imported output.
			original, err := DecodeNativeShortcutDocument(raw)
			if err != nil {
				t.Fatal(err)
			}
			want := original.RawRoot["WFWorkflowActions"].([]any)[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)["WFTextActionText"]
			dir := t.TempDir()
			input := filepath.Join(dir, "synthetic-fields.shortcut")
			if err := os.WriteFile(input, raw, 0600); err != nil {
				t.Fatal(err)
			}
			for _, fidelity := range []string{"semantic", "lossless"} {
				t.Run(fidelity, func(t *testing.T) {
					for _, mode := range []string{"v2", "legacy"} {
						t.Run(mode, func(t *testing.T) {
							result, err := ExecuteImportPipeline(ImportOptions{
								InputPath: input, OutputPath: filepath.Join(dir, fidelity+"-"+mode+".cherri"),
								Mode: mode, Fidelity: fidelity,
							})
							if err != nil {
								t.Fatal(err)
							}
							written, err := os.ReadFile(result.OutputPath)
							if err != nil || string(written) != result.FinalSource {
								t.Fatalf("public import file/result mismatch: %v", err)
							}
							rebuilt, err := semanticKeywordTestCompile(result.FinalSource, mode)
							if err != nil {
								t.Fatalf("public compile: %v\n%s", err, result.FinalSource)
							}
							actions, ok := rebuilt["WFWorkflowActions"].([]any)
							if !ok || len(actions) != 1 {
								t.Fatalf("original action count changed: %#v", rebuilt["WFWorkflowActions"])
							}
							action := actions[0].(map[string]any)
							if action["WFWorkflowActionIdentifier"] != "is.workflow.actions.gettext" {
								t.Fatalf("original action identity changed: %#v", action)
							}
							got := action["WFWorkflowActionParameters"].(map[string]any)["WFTextActionText"]
							if !plistValuesStrictlyEqual(want, got) {
								t.Errorf("unknown field or companion carrier changed at %s\nwant: %#v\ngot: %#v\n%s",
									firstPlistDiffPath(want, got, "WFTextActionText"), want, got, result.FinalSource)
							}
							rawCall := strings.Contains(result.FinalSource, "rawAction(") ||
								strings.Contains(result.FinalSource, "native.action(")
							wantNatural := tc.natural && fidelity == "semantic"
							if rawCall == wantNatural {
								t.Errorf("raw fallback=%t, want natural=%t\n%s", rawCall, wantNatural, result.FinalSource)
							}
							if wantNatural && !strings.Contains(result.FinalSource, "text(") {
								t.Errorf("known carrier lost its natural Text action:\n%s", result.FinalSource)
							}
						})
					}
				})
			}
		})
	}
}

func semanticTokenFieldPayload() map[string]any {
	return map[string]any{
		"false": false, "zero": uint64(0), "empty_list": []any{},
		"empty_map": map[string]any{}, "unicode": "שלום 🍒\r\n",
	}
}
