package shortcutcompare

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const compiledCacheFixtureRoot = "testdata/compiled-cache-scopes"

func compiledCacheRead(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(compiledCacheFixtureRoot, name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func compiledCacheLoad(t *testing.T, name string) map[string]any {
	t.Helper()
	document, err := LoadShortcutDocument(filepath.Join(compiledCacheFixtureRoot, name))
	if err != nil {
		t.Fatal(err)
	}
	return document
}

func compiledCacheActions(t *testing.T, d map[string]any) []any {
	t.Helper()
	actions, okay := d["WFWorkflowActions"].([]any)
	if !okay {
		t.Fatal("original fixture has no native action sequence")
	}
	return actions
}

func compiledCacheParams(t *testing.T, d map[string]any, index int) map[string]any {
	t.Helper()
	params, okay := compiledCacheActions(t, d)[index].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
	if !okay {
		t.Fatalf("action %d has no parameter dictionary", index)
	}
	return params
}

// Legacy's captured API result has only actions. Both sides deliberately use
// that projection; V2's full original metadata remains in the unmodified file.
func compiledCacheOriginalProjections(t *testing.T) (map[string]any, map[string]any, string, string) {
	t.Helper()
	a, b := compiledCacheLoad(t, "legacy.json"), compiledCacheLoad(t, "v2.json")
	return map[string]any{"WFWorkflowActions": compiledCacheActions(t, a)},
		map[string]any{"WFWorkflowActions": compiledCacheActions(t, b)},
		string(compiledCacheRead(t, "legacy.cherri")), string(compiledCacheRead(t, "v2.cherri"))
}

// SOURCE_BOUND_SERIALIZATION_MODEL, not a new native compiler result.
// shortcutAction's existing plist:",omitempty" tag omits its empty top-level
// parameter map. Apply ONLY the three observed omissions to a fresh decoded
// Legacy copy, preserving all actions, other fields, native values and edges.
// The untouched API-vs-plist projections have their own expected-FAIL test.
func compiledCacheSerializationModel(t *testing.T) (map[string]any, map[string]any, string, string) {
	t.Helper()
	a, b, sourceA, sourceB := compiledCacheOriginalProjections(t)
	shortcutSource, err := os.ReadFile(filepath.Join("..", "..", "shortcut.go"))
	if err != nil {
		t.Fatal(err)
	}
	hasTag := false
	for _, line := range strings.Split(string(shortcutSource), "\n") {
		if strings.Contains(line, "WFWorkflowActionParameters") &&
			strings.Contains(line, "map[string]any") && strings.Contains(line, "plist:\",omitempty\"") {
			hasTag = true
		}
	}
	if !hasTag {
		t.Fatal("serialization model lost its existing source-bound omitempty premise")
	}
	actionsA, actionsB := compiledCacheActions(t, a), compiledCacheActions(t, b)
	if len(actionsA) != 217 || len(actionsB) != 217 {
		t.Fatalf("scalar capture changed: %d/%d actions", len(actionsA), len(actionsB))
	}
	for _, item := range []struct {
		index  int
		opcode string
	}{{78, "is.workflow.actions.nothing"}, {200, "is.workflow.actions.exit"}, {205, "is.workflow.actions.exit"}} {
		left, right := actionsA[item.index].(map[string]any), actionsB[item.index].(map[string]any)
		if left["WFWorkflowActionIdentifier"] != item.opcode || right["WFWorkflowActionIdentifier"] != item.opcode ||
			len(left) != 2 || len(right) != 1 || len(compiledCacheParams(t, a, item.index)) != 0 {
			t.Fatalf("observed empty-parameter omission premise changed at %d", item.index)
		}
		if _, present := right["WFWorkflowActionParameters"]; present {
			t.Fatalf("V2 original unexpectedly declares parameters at %d", item.index)
		}
		delete(left, "WFWorkflowActionParameters")
	}
	return a, b, sourceA, sourceB
}

func compiledCachePrefix(t *testing.T, d map[string]any) string {
	t.Helper()
	name, okay := compiledCacheParams(t, d, 0)["WFVariableName"].(string)
	if !okay || !strings.HasPrefix(name, "__cherri_") || !strings.HasSuffix(name, "_input") {
		t.Fatal("captured cache input binding changed")
	}
	return strings.TrimSuffix(name, "_input")
}

func compiledCacheFind(t *testing.T, d any, match func(map[string]any) bool) map[string]any {
	t.Helper()
	var found map[string]any
	compiledLabelVisit(d, func(node map[string]any) {
		if found == nil && match(node) {
			found = node
		}
	})
	if found == nil {
		t.Fatal("required causal witness is absent from original capture")
	}
	return found
}

func compiledCacheRequireModel(t *testing.T, a, b map[string]any, sourceA, sourceB string) {
	t.Helper()
	if CompareDocumentsStrict(a, b).Equal || CompareDocumentsNormalized(a, b).Equal ||
		compareCompiledGeneratedLabelsNormalized(a, b, sourceA, sourceB).Equal {
		t.Fatal("fixture no longer exercises the additional private-scope proof")
	}
	if result := CompareCompiledDocumentsNormalized(a, b, sourceA, sourceB); !result.Equal {
		t.Fatalf("source-bound serialization model differs: %+v", result.Differences)
	}
}

func TestCompiledCacheScopesOriginalArtifactHashes(t *testing.T) {
	for name, want := range map[string]string{
		"legacy.json":   "216a8629bac0de0619bde625adfbdf0af6459c23f3738005167b6985c29d8910",
		"v2.json":       "df3768de9ebf2c6f3bbb9f25e5c997ede2a57d48383394ff7f85305c41623a40",
		"legacy.cherri": "1c0e6d3a1e5fe64a9a7d41286dc5a162d128eb1d84bad778004c4172e704236e",
		"v2.cherri":     "b096783e0dc591d8a732c9088018743bea4e9124e1464b6bd3efb4a46a3a07d2",
		"r1-original/cache-presence-shapes_legacy.shortcut": "e2d5df3525aaaf7471c0f3af9f993411950a9050d84a38c117cd9ad5ca697dc1",
		"r1-original/cache-presence-shapes_v2.shortcut":     "34e25efbb0676bdba0cba31b06c38a8e559f4076e084128fdacaacec16c901e1",
		"r1-original/cache-presence-shapes.cherri":          "d3940a974c17c81c1dd49fbc458acb78d57b02b3a1e5d44f6d7b44a5f17d407c",
		"r1-original/cache-presence-shapes_v2.cherri":       "c245be1c95270c1c459911844f3b7451f4bddd567e34860a7d521353d8da2783",
	} {
		t.Run(name, func(t *testing.T) {
			if got := fmt.Sprintf("%x", sha256.Sum256(compiledCacheRead(t, name))); got != want {
				t.Fatalf("original bytes changed: got %s, want %s", got, want)
			}
		})
	}
}

func TestCompiledCacheScopesOriginalAPIProjectionRemainsUnequal(t *testing.T) {
	a, b, sourceA, sourceB := compiledCacheOriginalProjections(t)
	beforeA, beforeB := deepCloneMap(a), deepCloneMap(b)
	for _, index := range []int{78, 200, 205} {
		if len(compiledCacheParams(t, a, index)) != 0 {
			t.Fatalf("Legacy API's original empty dictionary changed at %d", index)
		}
		if _, present := compiledCacheActions(t, b)[index].(map[string]any)["WFWorkflowActionParameters"]; present {
			t.Fatalf("V2's original omission changed at %d", index)
		}
	}
	if CompareCompiledDocumentsNormalized(a, b, sourceA, sourceB).Equal {
		t.Fatal("raw API/plist field-presence differences were silently waived")
	}
	if !reflect.DeepEqual(beforeA, a) || !reflect.DeepEqual(beforeB, b) {
		t.Fatal("comparison mutated original documents")
	}
}

func TestCompiledCacheScopesSerializationModel(t *testing.T) {
	a, b, sourceA, sourceB := compiledCacheSerializationModel(t)
	beforeA, beforeB := deepCloneMap(a), deepCloneMap(b)
	compiledCacheRequireModel(t, a, b, sourceA, sourceB)
	compiledCacheRequireModel(t, b, a, sourceB, sourceA)
	for _, index := range []int{78, 200, 205} {
		for _, d := range []map[string]any{a, b} {
			if _, present := compiledCacheActions(t, d)[index].(map[string]any)["WFWorkflowActionParameters"]; present {
				t.Fatalf("comparison inserted an absent parameter dictionary at %d", index)
			}
		}
	}
	if !reflect.DeepEqual(beforeA, a) || !reflect.DeepEqual(beforeB, b) {
		t.Fatal("comparison changed the model inputs")
	}
}

func TestCompiledCacheScopesKeepOriginalR1ExtraAction(t *testing.T) {
	a := compiledCacheLoad(t, "r1-original/cache-presence-shapes_legacy.shortcut")
	b := compiledCacheLoad(t, "r1-original/cache-presence-shapes_v2.shortcut")
	sourceA := string(compiledCacheRead(t, "r1-original/cache-presence-shapes.cherri"))
	sourceB := string(compiledCacheRead(t, "r1-original/cache-presence-shapes_v2.cherri"))
	if len(compiledCacheActions(t, a)) != 1617 || len(compiledCacheActions(t, b)) != 1616 {
		t.Fatal("original R1 action counts changed")
	}
	if len(compiledCacheActions(t, NormalizeDocumentForParity(a))) != 1615 ||
		len(compiledCacheActions(t, NormalizeDocumentForParity(b))) != 1614 {
		t.Fatal("original normalized R1 action-count mismatch changed")
	}
	beforeA, beforeB := deepCloneMap(a), deepCloneMap(b)
	if CompareCompiledDocumentsNormalized(a, b, sourceA, sourceB).Equal {
		t.Fatal("private-name proof hid the original extra Legacy forwarding action")
	}
	if !reflect.DeepEqual(beforeA, a) || !reflect.DeepEqual(beforeB, b) {
		t.Fatal("comparison edited the original failed release artifacts")
	}
}

func TestCompiledCacheScopesRequireCompleteSource(t *testing.T) {
	a, b, sourceA, sourceB := compiledCacheSerializationModel(t)
	compiledCacheRequireModel(t, a, b, sourceA, sourceB)
	for name, change := range map[string]func(string) string{
		"missing":                     func(string) string { return "" },
		"truncated_block":             func(s string) string { return strings.TrimSuffix(strings.TrimSpace(s), "}") },
		"unbalanced_open":             func(s string) string { return s + "\n(" },
		"mismatched_delimiters":       func(s string) string { return s + "\n([)]" },
		"unterminated_string":         func(s string) string { return s + "\ntext(\"unterminated" },
		"unknown_directive":           func(s string) string { return "#define icon glyph\n" + s },
		"duplicate_name":              func(s string) string { return "#define name First\n#define name Second\n" + s },
		"duplicate_version":           func(s string) string { return "#define version 27\n#define version 28\n" + s },
		"late_directive":              func(s string) string { return s + "\n#define version 27" },
		"executable_name_header":      func(s string) string { return "#define name value()\n" + s },
		"nonliteral_version":          func(s string) string { return "#define version target\n" + s },
		"include":                     func(s string) string { return "#include \"other\"\n" + s },
		"import":                      func(s string) string { return s + "\nimport \"other\"" },
		"custom_action":               func(s string) string { return s + "\naction custom() {}" },
		"function":                    func(s string) string { return s + "\nfunction helper() { return 0 }" },
		"copy":                        func(s string) string { return s + "\ncopy fragment {}" },
		"paste":                       func(s string) string { return s + "\npaste fragment" },
		"native_action":               func(s string) string { return s + "\nnative.action(\"is.workflow.actions.number\", {})" },
		"native_ref":                  func(s string) string { return s + "\nnative.ref(\"some-output\")" },
		"raw_action":                  func(s string) string { return s + "\nrawAction(\"is.workflow.actions.number\", {})" },
		"raw_ref":                     func(s string) string { return s + "\nrawRef(\"some-output\")" },
		"raw_plist":                   func(s string) string { return s + "\nrawPlist(\"<dict/>\")" },
		"variable_api":                func(s string) string { return s + "\ngetVariable(@cached)" },
		"authored_private_identifier": func(s string) string { return s + "\nlet __cherri_cache_authored = 0" },
		"decoded_escaped_private_string": func(s string) string {
			return s + "\ntext(\"\\u005f_cherri_cache_0123456789abcdef0123456789abcdef_result\")"
		},
		"member_cache_is_not_macro": func(string) string { return "object.cache(\"key\", ttl:300) { yield 0 }" },
		"cache_call_count_mismatch": func(s string) string { return s + "\ncache(\"second\", ttl:300) { yield 0 }" },
	} {
		t.Run(name, func(t *testing.T) {
			if CompareCompiledDocumentsNormalized(a, b, change(sourceA), sourceB).Equal {
				t.Fatal("accepted incomplete or unqualified first source")
			}
			if CompareCompiledDocumentsNormalized(a, b, sourceA, change(sourceB)).Equal {
				t.Fatal("accepted incomplete or unqualified second source")
			}
		})
	}
}

func TestCompiledCacheScopesLiteralMetadataQualification(t *testing.T) {
	for name, text := range map[string]string{
		"original_legacy":         string(compiledCacheRead(t, "legacy.cherri")),
		"original_v2":             string(compiledCacheRead(t, "v2.cherri")),
		"unicode_literal_headers": "// leading comment\n#define name מטמון_Test-1.0\n#define version 27.1\ncache(\"key\", 300, false) { yield 0 }\n",
		"no_headers":              "cache(\"key\", ttl:300, global:false) { yield 0 }\n",
	} {
		t.Run(name, func(t *testing.T) {
			info, okay := compiledCacheSource(text)
			if !okay || info.calls != 1 {
				t.Fatalf("literal cache source was not qualified: okay=%v calls=%d", okay, info.calls)
			}
		})
	}
}

func TestCompiledCacheScopesRejectCausalGraphChanges(t *testing.T) {
	a, b, sourceA, sourceB := compiledCacheSerializationModel(t)
	compiledCacheRequireModel(t, a, b, sourceA, sourceB)
	literalKeyValue := func(t *testing.T, d map[string]any) map[string]any {
		t.Helper()
		items := compiledCacheParams(t, d, 7)["WFItems"].(map[string]any)["Value"].(map[string]any)["WFDictionaryFieldValueItems"].([]any)
		key := items[0].(map[string]any)["WFKey"].(map[string]any)
		value := key["Value"].(map[string]any)
		if key["WFSerializationType"] != "WFTextTokenString" || value["string"] != "witness" {
			t.Fatal("captured literal dictionary-key premise changed")
		}
		if _, present := value["attachmentsByRange"]; present {
			t.Fatal("captured literal dictionary key unexpectedly has range attachments")
		}
		return value
	}
	mutations := map[string]func(*testing.T, map[string]any, map[string]any){
		"literal_key_one_sided_empty_ranges": func(t *testing.T, a, b map[string]any) {
			literalKeyValue(t, b)["attachmentsByRange"] = map[string]any{}
		},
		"literal_key_both_null_ranges": func(t *testing.T, a, b map[string]any) {
			for _, d := range []map[string]any{a, b} {
				literalKeyValue(t, d)["attachmentsByRange"] = nil
			}
		},
		"literal_key_both_nonmap_ranges": func(t *testing.T, a, b map[string]any) {
			for _, d := range []map[string]any{a, b} {
				literalKeyValue(t, d)["attachmentsByRange"] = []any{}
			}
		},
		"literal_key_changed_string": func(t *testing.T, a, b map[string]any) {
			literalKeyValue(t, b)["string"] = "changed witness"
		},
		"empty_vs_absent_parameters": func(t *testing.T, a, b map[string]any) {
			compiledCacheActions(t, b)[78].(map[string]any)["WFWorkflowActionParameters"] = map[string]any{}
		},
		"null_vs_absent_parameters": func(t *testing.T, a, b map[string]any) {
			compiledCacheActions(t, b)[78].(map[string]any)["WFWorkflowActionParameters"] = nil
		},
		"both_null_parameters": func(t *testing.T, a, b map[string]any) {
			for _, d := range []map[string]any{a, b} {
				compiledCacheActions(t, d)[78].(map[string]any)["WFWorkflowActionParameters"] = nil
			}
		},
		"missing_native_field": func(t *testing.T, a, b map[string]any) {
			delete(compiledCacheParams(t, b, 9), "WFDateActionDate")
		},
		"extra_native_field": func(t *testing.T, a, b map[string]any) {
			compiledCacheParams(t, b, 9)["UnknownParameter"] = false
		},
		"extra_workflow_field": func(t *testing.T, a, b map[string]any) {
			b["UnknownWorkflowField"] = false
		},
		"same_value_number_native_type": func(t *testing.T, a, b map[string]any) {
			compiledCacheParams(t, b, 1)["WFNumberActionNumber"] = float64(0)
		},
		"number_to_bool": func(t *testing.T, a, b map[string]any) {
			compiledCacheParams(t, b, 1)["WFNumberActionNumber"] = false
		},
		"number_value": func(t *testing.T, a, b map[string]any) {
			compiledCacheParams(t, b, 1)["WFNumberActionNumber"] = "2"
		},
		"body_number_to_text": func(t *testing.T, a, b map[string]any) {
			compiledCacheParams(t, b, 194)["WFNumberActionNumber"] = "0"
		},
		"bool_to_text": func(t *testing.T, a, b map[string]any) {
			compiledCacheParams(t, b, 12)["WFStoredContentGlobalValue"] = "false"
		},
		"ordinary_text": func(t *testing.T, a, b map[string]any) {
			compiledCacheParams(t, b, 4)["WFTextActionText"] = "altered witness"
		},
		"wrong_existing_preceding_producer": func(t *testing.T, a, b map[string]any) {
			token := compiledCacheParams(t, b, 3)["WFInput"].(map[string]any)["Value"].(map[string]any)
			one := compiledCacheParams(t, b, 2)
			token["OutputUUID"], token["OutputName"] = one["UUID"], one["CustomOutputName"]
		},
		"missing_reference_label": func(t *testing.T, a, b map[string]any) {
			token := compiledCacheParams(t, b, 3)["WFInput"].(map[string]any)["Value"].(map[string]any)
			delete(token, "OutputName")
		},
		"duplicate_producer_uuid": func(t *testing.T, a, b map[string]any) {
			compiledCacheParams(t, b, 2)["UUID"] = compiledCacheParams(t, b, 1)["UUID"]
		},
		"variable_write_suffix": func(t *testing.T, a, b map[string]any) {
			compiledCacheParams(t, b, 3)["WFVariableName"] = compiledCachePrefix(t, b) + "_result"
		},
		"variable_read_suffix": func(t *testing.T, a, b map[string]any) {
			prefix := compiledCachePrefix(t, b)
			token := compiledCacheFind(t, b, func(n map[string]any) bool {
				return n["Type"] == "Variable" && n["VariableName"] == prefix+"_hit"
			})
			token["VariableName"] = prefix + "_input"
		},
		"one_scope_to_two_prefixes": func(t *testing.T, a, b map[string]any) {
			compiledCacheParams(t, b, 3)["WFVariableName"] = "__cherri_cache_0123456789abcdef0123456789abcdef_hit"
		},
		"two_scope_prefixes_to_one": func(t *testing.T, a, b map[string]any) {
			compiledCacheParams(t, a, 3)["WFVariableName"] = "__cherri_block_0123456789abcdef0123456789abcdef_hit"
		},
		"input_anchor_has_explicit_null": func(t *testing.T, a, b map[string]any) {
			for _, d := range []map[string]any{a, b} {
				compiledCacheParams(t, d, 0)["WFInput"] = nil
			}
		},
		"unknown_native_carrier": func(t *testing.T, a, b map[string]any) {
			for _, d := range []map[string]any{a, b} {
				count := 0
				prefix := compiledCachePrefix(t, d)
				compiledLabelVisit(d, func(n map[string]any) {
					v, okay := n["Value"].(map[string]any)
					if okay && n["WFSerializationType"] == "WFTextTokenAttachment" &&
						v["Type"] == "Variable" && v["VariableName"] == prefix+"_hit" {
						n["WFSerializationType"] = "UnrecognizedNativeEnvelope"
						count++
					}
				})
				if count == 0 {
					t.Fatal("captured hit-variable native envelope is absent")
				}
			}
		},
		"ordinary_literal_resembling_private_name": func(t *testing.T, a, b map[string]any) {
			for _, d := range []map[string]any{a, b} {
				compiledCacheParams(t, d, 4)["WFTextActionText"] = compiledCachePrefix(t, d) + "_result"
			}
		},
		"ordinary_map_key_resembling_private_name": func(t *testing.T, a, b map[string]any) {
			for _, d := range []map[string]any{a, b} {
				compiledCacheParams(t, d, 4)["OrdinaryPayload"] = map[string]any{compiledCachePrefix(t, d) + "_result": "literal"}
			}
		},
		"unknown_plain_variable_carrier": func(t *testing.T, a, b map[string]any) {
			for _, d := range []map[string]any{a, b} {
				compiledCacheParams(t, d, 4)["OrdinaryPayload"] = map[string]any{
					"Type": "Variable", "VariableName": compiledCachePrefix(t, d) + "_result",
				}
			}
		},
		"authored_custom_output_name": func(t *testing.T, a, b map[string]any) {
			p := compiledCacheParams(t, b, 194)
			id := p["UUID"]
			p["CustomOutputName"] = "User-authored output"
			compiledLabelVisit(b, func(n map[string]any) {
				if n["Type"] == "ActionOutput" && n["OutputUUID"] == id {
					n["OutputName"] = "User-authored output"
				}
			})
		},
		"private_default_label_without_reference_witness": func(t *testing.T, a, b map[string]any) {
			for _, d := range []map[string]any{a, b} {
				id := compiledCacheParams(t, d, 194)["UUID"]
				count := 0
				compiledLabelVisit(d, func(n map[string]any) {
					if n["Type"] == "ActionOutput" && n["OutputUUID"] == id {
						delete(n, "OutputName")
						count++
					}
				})
				if count == 0 {
					t.Fatal("body-result reference witness is absent")
				}
			}
		},
		"changed_action_identifier": func(t *testing.T, a, b map[string]any) {
			compiledCacheActions(t, b)[1].(map[string]any)["WFWorkflowActionIdentifier"] = "is.workflow.actions.gettext"
		},
		"removed_action": func(t *testing.T, a, b map[string]any) {
			actions := compiledCacheActions(t, b)
			b["WFWorkflowActions"] = actions[:len(actions)-1]
		},
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			left, right := deepCloneMap(a), deepCloneMap(b)
			mutate(t, left, right)
			beforeA, beforeB := deepCloneMap(left), deepCloneMap(right)
			if CompareCompiledDocumentsNormalized(left, right, sourceA, sourceB).Equal {
				t.Fatal("private-scope proof accepted a changed native graph or unsupported carrier")
			}
			if !reflect.DeepEqual(beforeA, left) || !reflect.DeepEqual(beforeB, right) {
				t.Fatal("declined comparison mutated inputs")
			}
		})
	}
}

func TestCompiledCacheScopesAuthoredDefaultLabelIsNotPrivate(t *testing.T) {
	a, b, sourceA, sourceB := compiledCacheSerializationModel(t)
	compiledCacheRequireModel(t, a, b, sourceA, sourceB)
	if compiledCacheParams(t, b, 194)["CustomOutputName"] != "Number" {
		t.Fatal("actual captured body no longer exercises private/default Number labels")
	}
	if CompareCompiledDocumentsNormalized(a, b, sourceA, sourceB+"\nlet Number = 0\n").Equal {
		t.Fatal("an authored Number identifier was mistaken for an unowned default label")
	}
	if CompareCompiledDocumentsNormalized(b, a, sourceB+"\nlet Number = 0\n", sourceA).Equal {
		t.Fatal("reverse comparison accepted an authored default-looking output label")
	}
}
