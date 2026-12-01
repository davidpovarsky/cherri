package main

import (
	"encoding/json"
	"fmt"
	"testing"
)

// Compare native Text inputs against Apple's captured envelope, substituting
// only the actual earlier producer identity into that independent sample.
func p15CheckNativeReplaceTextInputs(t *testing.T, actions []ShortcutAction, sample map[string]any) {
	t.Helper()
	prior := map[string]string{}
	checked := 0
	for index, action := range actions {
		params := action.WFWorkflowActionParameters
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.text.replace" {
			encoded, err := json.Marshal(params["WFInput"])
			if err != nil {
				t.Fatal(err)
			}
			var input any
			if err = json.Unmarshal(encoded, &input); err != nil {
				t.Fatal(err)
			}
			if err = p15CacheCarrierWireError(input, sample, prior); err != nil {
				t.Fatalf("Text input at action %d: %v", index, err)
			}
			checked++
		}
		if id, okay := params["UUID"].(string); okay && id != "" {
			if _, exists := prior[id]; exists {
				t.Fatalf("duplicate producer UUID %q", id)
			}
			prior[id], _ = params["CustomOutputName"].(string)
		}
	}
	if checked == 0 {
		t.Fatal("no native Replace Text input was checked")
	}
}

// Query markers remain Text parameters when their values originate from URL
// Encode or Number-to-Text, for both macros, frontends and build profiles.
func TestP15PaginateMarkerNativeParameterCarriers(t *testing.T) {
	sample := p15CacheCarrierSamples(t)["text.replace.WFInput"]
	for _, macro := range []string{"paginate", "paginateSelect"} {
		for _, tc := range p15PaginateTraversalCases {
			for _, legacy := range []bool{false, true} {
				for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
					t.Run(fmt.Sprintf("%s/%s/legacy=%t/%s", macro, tc.name, legacy, profile), func(t *testing.T) {
						decl := "let"
						if legacy {
							decl = "const"
						}
						args := fmt.Sprintf("%q, \"items\", \"next\", 3, 6, {}, %q", tc.start, tc.mode)
						if tc.queryKey != "" {
							args += fmt.Sprintf(", %q", tc.queryKey)
						}
						source := decl + " rows=" + macro + "(" + args + ")"
						if macro == "paginateSelect" {
							source += " { item in\nyield false\n}\ngetVariable(count(rows))\n"
						} else {
							source += "\ngetVariable(rows)\n"
						}
						actions, err := compileBuildProfileFixture(t, source, legacy, profile)
						if err != nil {
							t.Fatal(err)
						}
						p15CheckNativeReplaceTextInputs(t, actions, sample)
					})
				}
			}
		}
	}
}

func TestP15CacheScalarNativeTextCarriers(t *testing.T) {
	sample := p15CacheCarrierSamples(t)["text.replace.WFInput"]
	for _, tc := range p15CacheScalarCases() {
		if tc.kind != "text" {
			continue
		}
		for _, legacy := range []bool{false, true} {
			for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
				t.Run(fmt.Sprintf("%s/legacy=%t/%s", tc.name, legacy, profile), func(t *testing.T) {
					actions, err := compileBuildProfileFixture(t, p15CacheScalarSource(tc, legacy, 300), legacy, profile)
					if err != nil {
						t.Fatal(err)
					}
					p15CheckNativeReplaceTextInputs(t, actions, sample)
				})
			}
		}
	}
}
