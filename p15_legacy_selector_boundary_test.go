package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestP15LegacySelectorArrayLiteralBoundary(t *testing.T) {
	for _, tc := range []struct {
		name, setup, value, diagnostic string
	}{
		{"nested_empty", "", `[[],[0,2],[]]`, ""},
		{"nested_objects_quoted_brackets", "", `[{"brackets":[["]","["],[]]},[]]`, ""},
		{"escaped_quote_backslash", "", `[["quote\" ]"],["backslash\\","]"]]`, ""},
		{"missing_outer_close", "", `[[]`, "JSON array error"},
		{"missing_inner_close", "", `[[0]`, "JSON array error"},
		{"mismatched_object", "", `[{"x":[1]]`, "JSON array error"},
		{"trailing_comma", "", `[0,]`, "JSON array error"},
		{"unterminated_string", "", `["unterminated]`, "JSON array error"},
		{"mismatched_array_close", "", `[0}`, "JSON array error"},
		{"constant_array_stays_rejected", "const value=[0]\n", "value", "Type array values cannot be constants"},
		{"mutable_array_stays_unproved", "@value=[0]\n", "@value", "E_PAGINATE_SELECTOR_RESULT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := p15TypedSelectorCase{name: tc.name, input: "dictionary", setup: tc.setup,
				body: "yield " + tc.value + "\n", after: "text(\"ARRAY_LITERAL_SUFFIX\")\n"}
			actions, err := compileBuildProfileFixture(t, p15TypedSelectorSource(fixture, true, "url", 3, 6), true, BuildProfileDebug)
			if tc.diagnostic != "" {
				if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
					t.Fatalf("invalid literal or unsupported source acquired selector authority: want %q, got %v", tc.diagnostic, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := p15TypedSelectorGraphError(actions, []string{"dictionary"}); err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(actions)
			if err != nil || !strings.Contains(string(encoded), "ARRAY_LITERAL_SUFFIX") {
				t.Fatal("array scanning consumed the following authored statement", err)
			}
		})
	}
}

func TestP15LegacySelectedSequenceBranchBoundary(t *testing.T) {
	rows := "const rows=" + p15TypedSelectorCall("url", "number", 3, 6) + " { item in\nyield item\n}\n"
	other := "const other=" + p15TypedSelectorCall("url", "number", 3, 6) + " { item in\nyield false\n}\n"
	for _, tc := range []struct {
		name, extra, control, diagnostic string
	}{
		{"if_same_sequence", "", "if true {\nyield rows\n}else{\nyield rows\n}\n", ""},
		{"menu_same_sequence", "", "menu \"Pick\" {\nitem \"A\":\nyield rows\nitem \"B\":\nyield rows\n}\n", ""},
		{"missing_else", "", "if true {\nyield rows\n}\n", "E_PAGINATE_SELECTOR_BRANCHES"},
		{"native_list_branch", "", "if true {\nyield rows\n}else{\nyield [0]\n}\n", "E_BLOCK_EARLY_YIELD"},
		{"marker_lookalike_branch", "", "if true {\nyield rows\n}else{\nyield {\"_cherri_value_cell_v1\":\"1\",\"kind\":\"list\",\"has_value\":\"1\"}\n}\n", "E_BLOCK_EARLY_YIELD"},
		{"effect_after_yield", "", "if true {\nyield rows\ntext(\"AFTER_YIELD\")\n}else{\nyield rows\n}\n", "E_BLOCK_EARLY_YIELD"},
		{"branch_without_yield", "", "if true {\ntext(\"NO_YIELD\")\n}else{\nyield rows\n}\n", "E_PAGINATE_SELECTOR_BRANCHES"},
		{"repeat_yield", "", "repeat index for 1 {\nyield rows\n}\n", "E_PAGINATE_SELECTOR_YIELD"},
		{"different_element_type", other, "if true {\nyield rows\n}else{\nyield other\n}\n", "E_CACHE_VALUE_TYPE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text := "const cached=cache(\"typed-selector-boundary\",300) {\n" + rows + tc.extra + "const chosen=" + tc.control + "yield chosen\n}\ngetVariable(count(cached))\n"
			actions, err := compileBuildProfileFixture(t, text, true, BuildProfileDebug)
			if tc.diagnostic != "" {
				if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
					t.Fatalf("an unproved branch join acquired a cache codec: want %q, got %v", tc.diagnostic, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := p15TypedSelectorGraphError(actions, []string{"number"}); err != nil {
				t.Fatal(err)
			}
		})
	}
}
