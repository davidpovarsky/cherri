package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/shortcutcompare"
)

func TestP15LegacyAssignmentOperatorSpacing(t *testing.T) {
	t.Cleanup(resetCompilerStateFully)
	layouts := []struct{ name, before, after string }{
		{"compact", "", ""},
		{"left_space", " ", ""},
		{"right_space", "", " "},
		{"spaced", " ", " "},
		{"tabs", "\t", "\t"},
		{"multiple", " \t ", " \t "},
		{"newline_rhs", " ", "\n"},
	}
	cases := []struct{ name, setup, left, operator, right, tail string }{
		{"constant_action", "", "const value", "=", "text(\"P15_ASSIGN_VALUE\")", "getVariable(value)\n"},
		{"constant_text", "", "const value", "=", "\"P15_ASSIGN_VALUE\"", "getVariable(value)\n"},
		{"constant_integer", "", "const value", "=", "12", "getVariable(value)\n"},
		{"constant_negative", "", "const value", "=", "-12", "getVariable(value)\n"},
		{"constant_float", "", "const value", "=", "2.5", "getVariable(value)\n"},
		{"constant_false", "", "const value", "=", "false", "getVariable(value)\n"},
		{"constant_alias", "const original = text(\"P15_ALIAS\")\n", "const value", "=", "original", "getVariable(value)\n"},
		{"coerced_alias", "const original = text(\"12\")\n", "const value", "=", "original.number", "getVariable(value)\n"},
		{"mutable_empty_text", "", "@value", "=", "\"\"", "getVariable(@value)\n"},
		{"mutable_list", "", "@value", "=", "[1,2]", "getVariable(@value)\n"},
		{"mutable_dictionary", "", "@value", "=", "{\"key\":false}", "getVariable(@value)\n"},
		{"mutable_reference", "@original = 12\n", "@value", "=", "@original", "getVariable(@value)\n"},
		{"typed_reassignment", "@value: number\n", "@value", "=", "12", "getVariable(@value)\n"},
		{"constant_control", "@flag = 1\n", "const value", "=", "if @flag == 1 {\ntext(\"yes\")\n} else {\ntext(\"no\")\n}", "getVariable(value)\n"},
		{"add", "@value = 10\n", "@value", "+=", "2", "getVariable(@value)\n"},
		{"subtract", "@value = 10\n", "@value", "-=", "2", "getVariable(@value)\n"},
		{"multiply", "@value = 10\n", "@value", "*=", "2", "getVariable(@value)\n"},
		{"divide", "@value = 10\n", "@value", "/=", "2", "getVariable(@value)\n"},
	}
	for _, tc := range cases {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				canonicalSource := tc.setup + tc.left + " " + tc.operator + " " + tc.right + "\n" + tc.tail
				canonical, err := compileLegacySourceToRawMapInMemoryWithProfile(canonicalSource, profile)
				if err != nil {
					t.Fatalf("ordinary spaced control failed: %v", err)
				}
				for _, layout := range layouts {
					t.Run(layout.name, func(t *testing.T) {
						source := tc.setup + tc.left + layout.before + tc.operator + layout.after + tc.right + "\n" + tc.tail
						actual, err := compileLegacySourceToRawMapInMemoryWithProfile(source, profile)
						if err != nil {
							t.Fatal(err)
						}
						if result := shortcutcompare.CompareDocumentsStrict(canonical, actual); !result.Equal {
							t.Fatalf("assignment layout changed complete native dataflow: %+v", result.Differences)
						}
						actions := actual["WFWorkflowActions"].([]any)
						if tc.name == "constant_action" {
							if len(actions) != 2 {
								t.Fatal("assignment evaluated its action more than once or lost the consumer")
							}
							producer := actions[0].(map[string]any)
							consumer := actions[1].(map[string]any)
							params := p15C01Params(producer)
							reference := debugParamMap(debugParamMap(p15C01Params(consumer)["WFVariable"])["Value"])
							if producer["WFWorkflowActionIdentifier"] != "is.workflow.actions.gettext" ||
								params["WFTextActionText"] != "P15_ASSIGN_VALUE" ||
								consumer["WFWorkflowActionIdentifier"] != "is.workflow.actions.getvariable" ||
								reference["Type"] != "ActionOutput" || reference["OutputUUID"] != params["UUID"] {
								t.Fatal("assignment changed the exact action payload or original consumer edge")
							}
						}
						if tc.operator != "=" {
							mathIndex := -1
							for index, raw := range actions {
								action := raw.(map[string]any)
								if action["WFWorkflowActionIdentifier"] == "is.workflow.actions.math" {
									if mathIndex != -1 {
										t.Fatal("compound assignment repeated its arithmetic")
									}
									mathIndex = index
								}
							}
							if mathIndex < 0 || mathIndex+1 >= len(actions) {
								t.Fatal("compound assignment lost its Math producer or store")
							}
							math := p15C01Params(actions[mathIndex].(map[string]any))
							operation := map[string]string{"+=": "+", "-=": "-", "*=": "×", "/=": "÷"}[tc.operator]
							if math["WFMathOperation"] != operation {
								t.Fatal("compound assignment became a different operation")
							}
							legacyCompoundReference(t, math["WFInput"], "value")
							store := actions[mathIndex+1].(map[string]any)
							params := p15C01Params(store)
							reference := debugParamMap(debugParamMap(params["WFInput"])["Value"])
							if store["WFWorkflowActionIdentifier"] != "is.workflow.actions.setvariable" ||
								params["WFVariableName"] != "value" || reference["Type"] != "ActionOutput" ||
								reference["OutputUUID"] != math["UUID"] {
								t.Fatal("compound assignment bypassed its single computed output")
							}
						}
					})
				}
			})
		}
	}
	// Function dispatch placeholders use the existing derived allocator so the
	// full native dictionaries can be compared without discarding literal data.
	t.Run("function", func(t *testing.T) {
		source := "function echo(text value): text {\noutput(\"{@value}\")\n}\nconst result = echo(text(\"FUNCTION_INPUT\"))\ngetVariable(result)\n"
		canonical := compileDerivedUUID(t, source, "P15AssignmentContext", true, true)
		for _, layout := range layouts {
			t.Run(layout.name, func(t *testing.T) {
				variant := strings.ReplaceAll(source, " = ", layout.before+"="+layout.after)
				actual := compileDerivedUUID(t, variant, "P15AssignmentContext", true, true)
				if !reflect.DeepEqual(canonical, actual) {
					t.Fatalf("assignment layout changed the exact function graph: %s", firstPlistDiffPath(canonical, actual, "workflow"))
				}
			})
		}
	})
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		t.Run("scoped_body/"+string(profile), func(t *testing.T) {
			source := "const measured = measure(\"spacing\") {\nconst payload = {\"flag\":false}\nyield payload\n}\ngetVariable(measured)\n"
			canonical := p15LegacyMeasureActions(t, source, profile)
			want, err := p15MeasureVoidCanonicalGraph(canonical)
			if err != nil {
				t.Fatal(err)
			}
			for _, layout := range layouts {
				t.Run(layout.name, func(t *testing.T) {
					variant := strings.ReplaceAll(source, " = ", layout.before+"="+layout.after)
					actual := p15LegacyMeasureActions(t, variant, profile)
					got, err := p15MeasureVoidCanonicalGraph(actual)
					if err != nil || !reflect.DeepEqual(want, got) {
						t.Fatalf("assignment layout changed the complete scoped graph: %v", err)
					}
				})
			}
		})
	}
}

func TestP15LegacyAssignmentOperatorRejectsInvalid(t *testing.T) {
	cases := []struct{ name, source, diagnostic string }{
		{"constant_no_operator", "const value text(\"contains=sign\")\n", "Expected assignment operator"},
		{"mutable_no_operator", "@value text(\"contains=sign\")\n", "Expected assignment operator"},
		{"wrong_operator", "const value != 1\n", "Expected assignment operator"},
		{"split_operator", "@value = 1\n@value + = 2\n", "Expected assignment operator"},
		{"repeated_operator", "@value = 1\n@value ++= 2\n", "Expected assignment operator"},
		{"missing_constant_rhs_eof", "const value=", "Value expected"},
		{"missing_compound_rhs_eof", "@value = 1\n@value+=", "Value expected"},
		{"no_next_line_operator", "const value\n= 1\n", "Constants must be initialized"},
		{"next_declaration_is_not_rhs", "const value=\nconst other = 1\n", ""},
	}
	for _, operator := range []string{"+=", "-=", "*=", "/="} {
		for _, separator := range []string{"", " ", "\t"} {
			cases = append(cases, struct{ name, source, diagnostic string }{
				fmt.Sprintf("constant_%s_%q", operator, separator),
				"const value" + separator + operator + separator + "2\n",
				"Constants cannot be added to",
			})
		}
	}
	for _, tc := range cases {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				actual, err := compileLegacySourceToRawMapInMemoryWithProfile(tc.source, profile)
				if err == nil || actual != nil || (tc.diagnostic != "" && !strings.Contains(err.Error(), tc.diagnostic)) {
					t.Fatalf("invalid assignment must fail before a native workflow: %v", err)
				}
			})
		}
	}
}
