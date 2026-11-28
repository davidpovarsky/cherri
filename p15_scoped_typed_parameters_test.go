package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestP15ScopedTypedPageNativeGraphs(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			for _, index := range []int{0, 4, 5, 6} {
				var tc = p15PageCallbackCases(legacy)[index]
				t.Run(fmt.Sprintf("legacy=%t/profile=%s/%s", legacy, profile, tc.name), func(t *testing.T) {
					var code = p15PageCallbackSource(tc, legacy, 3, 6)
					var annotation = "Map<Text, AnyContent>"
					if legacy {
						annotation = "dictionary"
					}
					code = strings.ReplaceAll(code, "{ page in", "{ page: "+annotation+" in")
					var actions, err = p15PageCallbackCompile(t, code, legacy, profile)
					if err != nil {
						t.Fatal(err)
					}
					if err = p15PageCallbackGraphError(actions, tc, legacy, profile); err != nil {
						t.Fatal(err)
					}
				})
			}
		}
	}
}

func TestP15ScopedTypedPageRejectsWrongNativeType(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		for _, annotation := range []string{"text", "number", "array"} {
			t.Run(fmt.Sprintf("legacy=%t/%s", legacy, annotation), func(t *testing.T) {
				var code = p15PageCallbackSource(p15PageCallbackCases(legacy)[0], legacy, 3, 6)
				code = strings.ReplaceAll(code, "{ page in", "{ page: "+annotation+" in")
				_, err := p15PageCallbackCompile(t, code, legacy, BuildProfileRelease)
				if err == nil || !strings.Contains(err.Error(), "E_BLOCK_PARAMETER_TYPE") {
					t.Fatalf("wrong native page annotation accepted or misclassified: %v", err)
				}
			})
		}
	}
}

func TestP15ScopedLegacyTypeAnnotationRequiresTokenBoundary(t *testing.T) {
	var tc = p15PageCallbackCases(true)[0]
	var original = p15PageCallbackSource(tc, true, 3, 6)
	for _, header := range []string{"{ page:dictionary in", "{ page: dictionary\tin"} {
		t.Run(header, func(t *testing.T) {
			var code = strings.ReplaceAll(original, "{ page in", header)
			var actions, err = p15PageCallbackCompile(t, code, true, BuildProfileRelease)
			if err != nil {
				t.Fatal(err)
			}
			if err = p15PageCallbackGraphError(actions, tc, true, BuildProfileRelease); err != nil {
				t.Fatal(err)
			}
		})
	}
	// There is deliberately no separate 'in': the old prefix-only type
	// collector consumed 'dictionary' and mistook the identifier suffix for it.
	var invalid = strings.ReplaceAll(original, "{ page in", "{ page: dictionaryin")
	_, err := p15PageCallbackCompile(t, invalid, true, BuildProfileRelease)
	if err == nil || !strings.Contains(err.Error(), "E_BLOCK_PARAMETER_TYPE") {
		t.Fatalf("the type-name suffix supplied the block delimiter: %v", err)
	}
}
