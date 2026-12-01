package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These checks inspect actual Legacy compiler output. The original official
// R1 pair is the retained RED; the scoped cache already has a final native
// Get Variable, so a binding must name that producer without adding another.
func TestPRO01LegacyCacheOutputBinding(t *testing.T) {
	original, err := os.ReadFile("tests/cache-presence-shapes.cherri")
	if err != nil {
		t.Fatal(err)
	}
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		for _, tc := range []struct {
			name, source                   string
			persistent, mutable, discarded bool
			wantActions                    int
		}{
			{"original_fixture", string(original), true, false, false, 1616},
			{"literal_ttl0_consumers", "#define version 27\nconst cached = cache(\"binding-literal\", 0, false) {\nyield {\"empty\":[],\"values\":[0,-2.5,7]}\n}\ngetVariable(cached)\ngetVariable(cached)\n", false, false, false, 4},
			{"producer_ttl0_consumers", "#define version 27\nconst original = text(\"ORIGINAL_NATIVE_OBJECT\")\nconst cached = cache(\"binding-producer\", 0, false) {\nyield original\n}\ngetVariable(cached)\ngetVariable(cached)\n", false, false, false, 4},
			{"mutable_persistent", "#define version 27\n@cached = cache(\"binding-mutable\", 300, false) {\nyield 0\n}\ngetVariable(@cached)\n", true, true, false, 0},
			{"discarded_persistent", "#define version 27\ncache(\"binding-discarded\", 300, false) {\nyield 0\n}\n", true, false, true, 0},
		} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				actions, compileErr := p15CacheCompileRecord(t, tc.source, true, profile)
				if compileErr != nil {
					t.Fatal(compileErr)
				}
				if tc.wantActions != 0 && len(actions) != tc.wantActions {
					t.Fatalf("binding added or lost native actions: got %d want %d", len(actions), tc.wantActions)
				}
				index := -1
				if tc.discarded {
					index = len(actions) - 1
				} else if tc.mutable {
					for _, action := range actions {
						if action.WFWorkflowActionIdentifier != "is.workflow.actions.setvariable" ||
							action.WFWorkflowActionParameters["WFVariableName"] != "cached" {
							continue
						}
						input, inputErr := pro01CacheBindingAttachment(action.WFWorkflowActionParameters["WFInput"])
						if inputErr != nil {
							t.Fatal(inputErr)
						}
						for i, producer := range actions {
							if producer.WFWorkflowActionParameters["UUID"] == input["OutputUUID"] {
								index = i
							}
						}
					}
				} else {
					for i, action := range actions {
						if action.WFWorkflowActionParameters["CustomOutputName"] == "cached" {
							if index >= 0 {
								t.Fatal("more than one producer owns the authored binding")
							}
							index = i
						}
					}
				}
				if bindingErr := pro01CacheBindingGraphError(actions, index, tc.persistent); bindingErr != nil {
					t.Fatal(bindingErr)
				}
				if tc.name == "producer_ttl0_consumers" {
					p := actions[0].WFWorkflowActionParameters
					if actions[0].WFWorkflowActionIdentifier != "is.workflow.actions.gettext" ||
						p["CustomOutputName"] != "original" || p["WFTextActionText"] != "ORIGINAL_NATIVE_OBJECT" {
						t.Fatal("cache binding changed the original native producer", actions[0])
					}
				}
				if tc.name == "literal_ttl0_consumers" && profile == BuildProfileDebug {
					for _, mutation := range []string{"producer_uuid", "consumer_name", "extra_forwarder"} {
						t.Run(mutation, func(t *testing.T) {
							data, _ := json.Marshal(actions)
							var changed []ShortcutAction
							if err := json.Unmarshal(data, &changed); err != nil {
								t.Fatal(err)
							}
							checked := index
							switch mutation {
							case "producer_uuid":
								changed[index].WFWorkflowActionParameters["UUID"] = "lost-caller-identity"
							case "consumer_name":
								ref, _ := pro01CacheBindingAttachment(changed[index+1].WFWorkflowActionParameters["WFVariable"])
								ref["OutputName"] = "wrong-caller-name"
							case "extra_forwarder":
								// Recreate the original redundant alias shape while retaining
								// the valid producer and its actual UUID/name edge.
								p := changed[index].WFWorkflowActionParameters
								alias := ShortcutAction{
									WFWorkflowActionIdentifier: "is.workflow.actions.getvariable",
									WFWorkflowActionParameters: map[string]any{
										"UUID": "extra-forwarder", "CustomOutputName": "extra",
										"WFVariable": map[string]any{
											"WFSerializationType": "WFTextTokenAttachment",
											"Value":               map[string]any{"Type": "ActionOutput", "OutputUUID": p["UUID"], "OutputName": p["CustomOutputName"]},
										},
									},
								}
								changed = append(changed[:index+1], append([]ShortcutAction{alias}, changed[index+1:]...)...)
								checked++
							}
							if pro01CacheBindingGraphError(changed, checked, false) == nil {
								t.Fatalf("binding oracle accepted %s corruption", mutation)
							}
						})
					}
				}
			})
		}
	}
}

func pro01CacheBindingAttachment(value any) (map[string]any, error) {
	envelope, ok := value.(map[string]any)
	if !ok || envelope["WFSerializationType"] != "WFTextTokenAttachment" {
		return nil, fmt.Errorf("binding has no original native attachment: %v", value)
	}
	ref, ok := envelope["Value"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("binding attachment has no value")
	}
	return ref, nil
}

// Validate the complete actual producer graph, then distinguish the lifecycle's
// result read from a second ActionOutput forwarding read. No UUID/name folding.
func pro01CacheBindingGraphError(actions []ShortcutAction, bound int, persistent bool) error {
	if bound < 0 || bound >= len(actions) {
		return fmt.Errorf("caller binding has no actual producer")
	}
	producers := map[string]int{}
	for i, action := range actions {
		if id, ok := action.WFWorkflowActionParameters["UUID"].(string); ok && id != "" {
			if _, exists := producers[id]; exists {
				return fmt.Errorf("duplicate producer UUID %q", id)
			}
			producers[id] = i
		}
	}
	var walk func(any, int) error
	walk = func(value any, consumer int) error {
		switch v := value.(type) {
		case map[string]any:
			if v["Type"] == "ActionOutput" {
				id, _ := v["OutputUUID"].(string)
				producer, found := producers[id]
				if !found || producer >= consumer {
					return fmt.Errorf("dangling or forward output UUID %q at %d", id, consumer)
				}
				name, named := v["OutputName"]
				if named && name != actions[producer].WFWorkflowActionParameters["CustomOutputName"] {
					return fmt.Errorf("output name does not match its exact producer at %d", consumer)
				}
			}
			for _, child := range v {
				if err := walk(child, consumer); err != nil {
					return err
				}
			}
		case []any:
			for _, child := range v {
				if err := walk(child, consumer); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for i, action := range actions {
		if err := walk(action.WFWorkflowActionParameters, i); err != nil {
			return err
		}
	}
	action := actions[bound]
	if action.WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" {
		return fmt.Errorf("cache result changed native action identity")
	}
	if id, _ := action.WFWorkflowActionParameters["UUID"].(string); id == "" {
		return fmt.Errorf("cache result lost its caller UUID")
	}
	ref, err := pro01CacheBindingAttachment(action.WFWorkflowActionParameters["WFVariable"])
	if err != nil {
		return err
	}
	if persistent {
		inputName, _ := actions[0].WFWorkflowActionParameters["WFVariableName"].(string)
		resultName := strings.TrimSuffix(inputName, "_input") + "_result"
		if inputName == "" || ref["Type"] != "Variable" || ref["VariableName"] != resultName {
			return fmt.Errorf("persistent cache binding forwards an action instead of its original result variable")
		}
	} else {
		// In these TTL0 cases the original Dictionary/Text producer is index0.
		// The result snapshot immediately follows it; subsequent actions are
		// authored consumers whose UUID and OutputName edges were checked above.
		if bound != 1 || ref["Type"] != "ActionOutput" ||
			ref["OutputUUID"] != actions[0].WFWorkflowActionParameters["UUID"] {
			return fmt.Errorf("TTL0 cache added a forwarding action or changed its original native object")
		}
	}
	return nil
}

// Retain a complete compiler-returned scalar document pair for the separate
// source-qualified private-name proof. This test claims the binding invariant,
// not Legacy/V2 graph equivalence; the official parity owner evaluates that gate.
func TestPRO01CacheOutputBindingScalarPair(t *testing.T) {
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		t.Run(string(profile), func(t *testing.T) {
			for _, legacy := range []bool{true, false} {
				dialect := "v2"
				source := "shortcut \"Cache scalar output binding\" {\nversion:27\noutputMode:\"legacy\"\n}\nlet cached=cache(\"binding-scalar\",ttl:300,global:false){\nyield 0\n}\n"
				if legacy {
					dialect = "legacy"
					source = "#define name Cache scalar output binding\n#define version 27\nconst cached=cache(\"binding-scalar\",300,false){\nyield 0\n}\n"
				}
				t.Run(dialect, func(t *testing.T) {
					var document map[string]any
					var native []byte
					var err error
					if legacy {
						// The existing API returns the complete decoded original plist.
						document, err = compileLegacySourceToRawMapInMemoryWithProfile(source, profile)
					} else {
						native, err = CompileSourceToPlistWithOptions("cache-binding-pair.cherri", source, CompileOptions{BuildProfile: profile})
						if err == nil {
							document, err = decodeShortcutRawMap(native)
						}
					}
					if err != nil {
						t.Fatal(err)
					}
					data, err := json.MarshalIndent(document, "", "  ")
					if err != nil {
						t.Fatal(err)
					}
					if out := os.Getenv("PRO01_CACHE_BINDING_OUT"); out != "" {
						stem := filepath.Join(out, strings.NewReplacer("/", "_", "\\", "_").Replace(t.Name()))
						for suffix, bytes := range map[string][]byte{".source.cherri": []byte(source), ".compiled.json": append(data, '\n')} {
							if err := os.WriteFile(stem+suffix, bytes, 0600); err != nil {
								t.Fatal(err)
							}
						}
						if len(native) != 0 {
							if err := os.WriteFile(stem+".shortcut", native, 0600); err != nil {
								t.Fatal(err)
							}
						}
					}
					raw, ok := document["WFWorkflowActions"].([]any)
					if !ok {
						t.Fatal("complete compiled document has no actions")
					}
					var actions []ShortcutAction
					for _, item := range raw {
						action := item.(map[string]any)
						params, _ := action["WFWorkflowActionParameters"].(map[string]any)
						actions = append(actions, ShortcutAction{WFWorkflowActionIdentifier: action["WFWorkflowActionIdentifier"].(string), WFWorkflowActionParameters: params})
					}
					if len(actions) == 0 || actions[len(actions)-1].WFWorkflowActionParameters["CustomOutputName"] != "cached" {
						t.Fatal("scalar pair lost the authored terminal binding")
					}
					if err := pro01CacheBindingGraphError(actions, len(actions)-1, true); err != nil {
						t.Fatal(err)
					}
				})
			}
		})
	}
}
