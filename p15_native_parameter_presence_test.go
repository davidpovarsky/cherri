package main

import (
	"fmt"
	"testing"
)

func TestP15NativeActionExactParameterPresence(t *testing.T) {
	const identifier = "com.example.p15.parameter-presence"
	const explicit = "a12bC345-678d-4e90-A123-456789abcDEF"
	opaque := map[string]any{
		"UUID": explicit,
		"Value": map[string]any{
			"false": false, "zero": int64(0), "empty": "",
			"list": []any{}, "dictionary": map[string]any{},
			"large": int64(9007199254740993), "bytes": []byte{0, 1, 254, 255},
		},
	}
	emptyLiteral, err := encodePlistValueToLiteral(map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	opaqueLiteral, err := encodePlistValueToLiteral(opaque)
	if err != nil {
		t.Fatal(err)
	}
	header := baseTestHeader()
	header["P15FutureHeader"] = map[string]any{"retained": []any{false, int64(0), ""}}
	headerLiteral, err := encodePlistValueToLiteral(header)
	if err != nil {
		t.Fatal(err)
	}
	for _, legacy := range []bool{true, false} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			modes := []string{"standalone", "exact_header"}
			if !legacy {
				modes = append(modes, "metadata_header")
			}
			for _, mode := range modes {
				t.Run(fmt.Sprintf("legacy=%t/%s/%s", legacy, profile, mode), func(t *testing.T) {
					prefix := ""
					if mode != "standalone" {
						if legacy {
							prefix = "#workflowheader " + formatCherriDoubleQuotedString(headerLiteral) + "\n"
						} else {
							prefix = "native.workflow(native.plist(" + formatCherriDoubleQuotedString(headerLiteral) +
								"), exact: " + fmt.Sprint(mode == "exact_header") + ")\n"
						}
					}
					rawCall := func(literal string, present bool) string {
						call := "native.action(\"" + identifier + "\""
						if legacy {
							call = "rawAction(\"" + identifier + "\""
						}
						if present {
							if legacy {
								call += ", rawPlist(" + formatCherriDoubleQuotedString(literal) + ")"
							} else {
								call += ", parameters: native.plist(" + formatCherriDoubleQuotedString(literal) + ")"
							}
						}
						return call + ")\n"
					}
					before, after := "text(\"PREFIX\")\n", "text(\"SUFFIX\")\n"
					control := p15ClipboardSourceRoot(t, prefix+before+after, legacy, profile)
					source := prefix + before + rawCall("", false) + rawCall(emptyLiteral, true) +
						rawCall(opaqueLiteral, true) + rawCall(emptyLiteral, true) + after
					actual := p15ClipboardSourceRoot(t, source, legacy, profile)
					want := []any{
						map[string]any{
							"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
							"WFWorkflowActionParameters": map[string]any{"WFTextActionText": "PREFIX"},
						},
						map[string]any{"WFWorkflowActionIdentifier": identifier},
						map[string]any{
							"WFWorkflowActionIdentifier": identifier,
							"WFWorkflowActionParameters": map[string]any{},
						},
						map[string]any{
							"WFWorkflowActionIdentifier": identifier,
							"WFWorkflowActionParameters": opaque,
						},
						map[string]any{
							"WFWorkflowActionIdentifier": identifier,
							"WFWorkflowActionParameters": map[string]any{},
						},
						map[string]any{
							"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
							"WFWorkflowActionParameters": map[string]any{"WFTextActionText": "SUFFIX"},
						},
					}
					if !legacy && mode == "standalone" {
						want = append(want, map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"})
					}
					expected := deepClonePlistMap(control)
					expected["WFWorkflowActions"] = p15NormalizedNativeActions(t, want)
					if !plistValuesStrictlyEqual(expected, actual) {
						t.Fatalf("exact action sequence or ordinary header changed: %s", firstPlistDiffPath(expected, actual, "workflow"))
					}

					// An ordinary source dictionary still uses the normal parameter
					// contract; only native.plist requests exact empty-map presence.
					if !legacy && mode == "standalone" {
						plain := p15ClipboardSourceRoot(t, "native.action(\""+identifier+"\", parameters: {})\n", false, profile)
						absent := p15ClipboardSourceRoot(t, rawCall("", false), false, profile)
						if !plistValuesStrictlyEqual(absent, plain) {
							t.Fatal("exact parameter handling changed the ordinary empty dictionary contract")
						}
					}
				})
			}
		}
	}
}
