package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"howett.net/plist"
)

// Unknown fields and unrepresentable carriers must not preserve an old output
// UUID while regenerating the producer. Whole-workflow preservation deliberately
// avoids interpreting or rebinding opaque data.
func TestSemanticTextTokenFallbackPreservesProducerGraph(t *testing.T) {
	for _, scenario := range []string{
		"supported_control",
		"unsupported_range",
		"existing_literal_brace_fallback",
		"unknown_token_field",
		"unknown_value_field",
		"unknown_attachment_field",
		"opaque_field_with_untyped_producer_id",
	} {
		t.Run(scenario, func(t *testing.T) {
			const producer = "11111111-1111-4111-8111-000000000001"
			ref := map[string]any{"Type": "ActionOutput", "OutputUUID": producer, "OutputName": "Text"}
			prefix := "value: 🍒 "
			if scenario == "existing_literal_brace_fallback" {
				prefix = "literal {UnknownSyntheticBinding} "
			}
			key := fmt.Sprintf("{%d, 1}", len(utf16.Encode([]rune(prefix))))
			if scenario == "unsupported_range" {
				key = "{99, 1}"
			}
			value := map[string]any{
				"string":             prefix + "\ufffc",
				"attachmentsByRange": map[string]any{key: ref},
			}
			token := map[string]any{"WFSerializationType": "WFTextTokenString", "Value": value}
			switch scenario {
			case "unknown_token_field":
				token["SyntheticFutureTokenMetadata"] = semanticTokenFieldPayload()
			case "unknown_value_field":
				value["SyntheticFutureValueMetadata"] = semanticTokenFieldPayload()
			case "unknown_attachment_field":
				ref["SyntheticFutureReferenceMetadata"] = semanticTokenFieldPayload()
			case "opaque_field_with_untyped_producer_id":
				// The meaning of this unknown field cannot be inferred safely.
				// It must remain untouched together with the original producer.
				token["SyntheticFutureTokenMetadata"] = map[string]any{"opaqueProducer": producer}
				delete(ref, "OutputUUID")
				delete(ref, "OutputName")
				ref["Type"] = "ExtensionInput"
			}
			root := baseTestHeader()
			root["WFWorkflowName"] = "Synthetic producer graph"
			if scenario != "supported_control" {
				root["SyntheticFutureWorkflowMetadata"] = semanticTokenFieldPayload()
			}
			root["WFWorkflowActions"] = []any{
				map[string]any{
					"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
					"WFWorkflowActionParameters": map[string]any{
						"UUID": producer, "WFTextActionText": "producer שלום 🍒",
					},
				},
				map[string]any{
					"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
					"WFWorkflowActionParameters": map[string]any{
						"UUID": "22222222-2222-4222-8222-000000000002", "WFTextActionText": token,
					},
				},
				map[string]any{
					"WFWorkflowActionIdentifier": "is.workflow.actions.showresult",
					"WFWorkflowActionParameters": map[string]any{
						"UUID": "33333333-3333-4333-8333-000000000003",
						"Text": map[string]any{
							"WFSerializationType": "WFTextTokenAttachment",
							"Value":               map[string]any{"Type": "ActionOutput", "OutputUUID": producer, "OutputName": "Text"},
						},
					},
				},
			}
			raw, err := plist.Marshal(root, plist.XMLFormat)
			if err != nil {
				t.Fatal(err)
			}
			original, err := DecodeNativeShortcutDocument(raw)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			input := filepath.Join(dir, "producer-graph.shortcut")
			if err := os.WriteFile(input, raw, 0600); err != nil {
				t.Fatal(err)
			}
			check := func(t *testing.T, source, mode string) {
				t.Helper()
				wholeWorkflow := strings.Contains(source, "#workflowheader") ||
					strings.Contains(source, "native.workflow(")
				wantWhole := scenario != "supported_control"
				if wholeWorkflow != wantWhole {
					t.Errorf("whole-workflow preservation=%t, want %t\n%s", wholeWorkflow, wantWhole, source)
				}
				compiled, err := semanticKeywordTestCompile(source, mode)
				if err != nil {
					t.Fatalf("original public compile failed: %v\n%s", err, source)
				}
				actions, ok := compiled["WFWorkflowActions"].([]any)
				if !ok || len(actions) != 3 {
					t.Fatalf("original producer/consumer sequence changed: %#v", compiled["WFWorkflowActions"])
				}
				wantIDs := []string{"is.workflow.actions.gettext", "is.workflow.actions.gettext", "is.workflow.actions.showresult"}
				producers := map[string]bool{}
				for index, rawAction := range actions {
					action := rawAction.(map[string]any)
					if action["WFWorkflowActionIdentifier"] != wantIDs[index] {
						t.Errorf("action %d identity changed: %#v", index, action)
					}
					if uuid, ok := action["WFWorkflowActionParameters"].(map[string]any)["UUID"].(string); ok {
						producers[uuid] = true
					}
				}
				var references []string
				var walk func(any)
				walk = func(value any) {
					switch v := value.(type) {
					case map[string]any:
						if v["Type"] == "ActionOutput" {
							id, _ := v["OutputUUID"].(string)
							references = append(references, id)
						}
						for _, child := range v {
							walk(child)
						}
					case []any:
						for _, child := range v {
							walk(child)
						}
					}
				}
				walk(actions)
				wantReferences := 2
				if scenario == "opaque_field_with_untyped_producer_id" {
					wantReferences = 1
				}
				if len(references) != wantReferences {
					t.Errorf("reference count=%d, want %d", len(references), wantReferences)
				}
				for _, id := range references {
					if id == "" || !producers[id] {
						t.Errorf("dangling ActionOutput %q; emitted producers=%v", id, producers)
					}
				}
				if wantWhole && !plistValuesStrictlyEqual(original.RawRoot, compiled) {
					t.Errorf("complete original workflow changed at %s",
						firstPlistDiffPath(original.RawRoot, compiled, "workflow"))
				}
			}
			for _, route := range []string{"pipeline", "mobile_options"} {
				t.Run(route, func(t *testing.T) {
					for _, mode := range []string{"v2", "legacy"} {
						t.Run(mode, func(t *testing.T) {
							if route == "pipeline" {
								result, err := ExecuteImportPipeline(ImportOptions{
									InputPath: input, OutputPath: filepath.Join(dir, route+"-"+mode+".cherri"),
									Mode: mode, Fidelity: "semantic",
								})
								if err != nil {
									t.Fatal(err)
								}
								if result.Mode != mode || result.Fidelity != "semantic" {
									t.Fatalf("requested import contract changed: %s/%s", result.Mode, result.Fidelity)
								}
								written, err := os.ReadFile(result.OutputPath)
								if err != nil || string(written) != result.FinalSource {
									t.Fatalf("source file and response differ: %v", err)
								}
								check(t, result.FinalSource, mode)
								return
							}
							response := decompileForMobileWithOptions(raw, "Synthetic producer graph", mode, "semantic")
							if !response.OK {
								t.Fatalf("original mobile producer: %s", response.Error)
							}
							check(t, response.Source, mode)
						})
					}
				})
			}
			t.Run("mobile_default_legacy", func(t *testing.T) {
				response := decompileForMobile(raw, "Synthetic producer graph")
				if !response.OK {
					t.Fatalf("original mobile default: %s", response.Error)
				}
				check(t, response.Source, "legacy")
			})
		})
	}
}
