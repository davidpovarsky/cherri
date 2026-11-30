package main

import (
	"reflect"
	"strings"
	"testing"
)

// Compare the complete original native graph with an ordinary spaced source.
// Only lexical separation changes: branch ownership, effects, references and
// the statement after the closing brace must remain identical.
func TestP15LegacyControlDelimiterGraphs(t *testing.T) {
	var ordinaryIf = "if true {\ntext(\"THEN\")\n} else {\ntext(\"ELSE\")\n}\ntext(\"AFTER\")\n"
	for _, tc := range []struct {
		name, source, ordinary string
	}{
		{"compact_else", "if true {\ntext(\"THEN\")\n}else{\ntext(\"ELSE\")\n}text(\"AFTER\")\n", ordinaryIf},
		{"spaced_else", "if true {\ntext(\"THEN\")\n}   else   {\ntext(\"ELSE\")\n}text(\"AFTER\")\n", ordinaryIf},
		{"tabbed_else", "if true {\ntext(\"THEN\")\n}\telse\t{\ntext(\"ELSE\")\n}text(\"AFTER\")\n", ordinaryIf},
		{"multiline_else", "if true {\ntext(\"THEN\")\n}\n\telse\n{\ntext(\"ELSE\")\n}text(\"AFTER\")\n", ordinaryIf},
		{"following_call", "if true {\ntext(\"THEN\")\n}text(\"AFTER\")\n", "if true {\ntext(\"THEN\")\n}\ntext(\"AFTER\")\n"},
		{"following_constant", "if true {\ntext(\"THEN\")\n}const after=text(\"AFTER\")\ngetVariable(after)\n", "if true {\ntext(\"THEN\")\n}\nconst after=text(\"AFTER\")\ngetVariable(after)\n"},
		{"adjacent_closures", "if true {\nif false {\ntext(\"INNER\")\n}}text(\"AFTER\")\n", "if true {\nif false {\ntext(\"INNER\")\n}\n}\ntext(\"AFTER\")\n"},
		{"nested_else", "if true {\nif false {\ntext(\"INNER\")\n}else{\ntext(\"OTHER\")\n}}else{\ntext(\"OUTER\")\n}text(\"AFTER\")\n", "if true {\nif false {\ntext(\"INNER\")\n} else {\ntext(\"OTHER\")\n}\n} else {\ntext(\"OUTER\")\n}\ntext(\"AFTER\")\n"},
		{"menu_following_call", "menu \"Pick\" {\nitem \"A\":\ntext(\"A\")\nitem \"B\":\ntext(\"B\")\n}text(\"AFTER\")\n", "menu \"Pick\" {\nitem \"A\":\ntext(\"A\")\nitem \"B\":\ntext(\"B\")\n}\ntext(\"AFTER\")\n"},
		{"nested_if_to_menu_item", "menu \"Pick\" {\nitem \"A\":\nif true {\ntext(\"A\")\n}item \"B\":\ntext(\"B\")\n}text(\"AFTER\")\n", "menu \"Pick\" {\nitem \"A\":\nif true {\ntext(\"A\")\n}\nitem \"B\":\ntext(\"B\")\n}\ntext(\"AFTER\")\n"},
		{"repeat_following_call", "repeat index for 2 {\ntext(\"BODY\")\n}text(\"AFTER\")\n", "repeat index for 2 {\ntext(\"BODY\")\n}\ntext(\"AFTER\")\n"},
		{"foreach_adjacent_closures", "@items=[\"A\",\"B\"]\nfor item in @items {\nif true {\ntext(\"BODY\")\n}}text(\"AFTER\")\n", "@items=[\"A\",\"B\"]\nfor item in @items {\nif true {\ntext(\"BODY\")\n}\n}\ntext(\"AFTER\")\n"},
		{"closing_at_eof", "if true {\ntext(\"THEN\")\n}", "if true {\ntext(\"THEN\")\n}\n"},
	} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				ordinary, err := compileBuildProfileFixture(t, tc.ordinary, true, profile)
				if err != nil {
					t.Fatalf("original spaced control: %v", err)
				}
				actual, err := compileBuildProfileFixture(t, tc.source, true, profile)
				if err != nil {
					t.Fatal(err)
				}
				want, err := p15LegacyControlCanonical(ordinary, false, 0)
				if err != nil {
					t.Fatal(err)
				}
				got, err := p15LegacyControlCanonical(actual, false, 0)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("closing delimiter changed the complete original graph:\ngot %#v\nwant %#v", got, want)
				}
			})
		}
	}
}

func TestP15LegacyControlDelimiterRejections(t *testing.T) {
	for _, tc := range []struct {
		name, source, diagnostic string
	}{
		{"else_missing_brace", "if true {\ntext(\"A\")\n}else text(\"B\")\n}\n", "Expected '{' after else."},
		{"else_without_if", "}else{\ntext(\"B\")\n}\n", "Else has no starting if statement."},
		{"else_after_menu", "menu \"Pick\" {\nitem \"A\":\ntext(\"A\")\n}else{\ntext(\"B\")\n}\n", "Else has no starting if statement."},
		{"else_after_repeat", "repeat index for 1 {\ntext(\"A\")\n}else{\ntext(\"B\")\n}\n", "Else has no starting if statement."},
		{"unmatched_close", "}\n", "Ending has no starting statement."},
	} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				_, err := compileBuildProfileFixture(t, tc.source, true, profile)
				if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
					t.Fatalf("malformed control crossed the closing boundary: want %q, got %v", tc.diagnostic, err)
				}
			})
		}
	}
}
