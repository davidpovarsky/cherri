package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/types"
)

// These are additional integration records. All original selector/cache
// cases and the original model's hit/miss/expiry predicates remain intact.
func TestP15PaginateTypedSelectorIntegratedCache(t *testing.T) {
	for _, ttl := range []int{0, 300} {
		for _, tc := range []struct {
			name, tail string
			legacy     bool
		}{
			{"annotated_numbers", "let saved:List<Number>=rows\nyield saved\n", false},
			{"alias_chain_numbers", "let saved:List<Number>=rows\nlet first=saved\nlet second=first\nyield second\n", false},
			{"branch_alias_numbers", "let saved:List<Number>=rows\nif true {yield saved}else{yield rows}\n", false},
			{"legacy_alias_numbers", "const saved=rows\nconst first=saved\nconst second=first\nyield second\n", true},
			{"legacy_branch_alias_numbers", "const saved=rows\nconst selected=if true {\nyield saved\n}else{\nyield rows\n}\nyield selected\n", true},
		} {
			t.Run(fmt.Sprintf("ttl=%d/%s/legacy=%t", ttl, tc.name, tc.legacy), func(t *testing.T) {
				decl := "let"
				if tc.legacy {
					decl = "const"
				}
				text := decl + " cached=" + p15TypedSelectorCacheCall("typed-selector", ttl, tc.legacy) + " {\ntext(\"P15_CACHE_BODY_ONCE\")\n" + decl + " rows=" + p15TypedSelectorCall("url", "number", 3, 6) + " { item in\nyield item\n}\n" + tc.tail + "}\ngetVariable(count(cached))\n"
				actions, err := p15TypedSelectorCompile(t, text, tc.legacy, BuildProfileDebug)
				if err != nil {
					t.Fatal(err)
				}
				if err := p15TypedSelectorGraphError(actions, []string{"number"}); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestP15PaginateTypedSelectorStableCacheContract(t *testing.T) {
	for _, tc := range []struct {
		name, annotation, value, tag string
		element                      types.Type
	}{
		{"number_annotation", "Number", "item", "list<value-cell<number>>", types.Number},
		{"optional_annotation", "Optional<Bool>", "if item==1 {yield none}else{yield false}", "list<value-cell<optional<bool>>>", types.NewOptional(types.Bool)},
		{"number_alias_chain", "Number", "item", "list<value-cell<number>>", types.Number},
		{"optional_alias_chain", "Optional<Bool>", "if item==1 {yield none}else{yield false}", "list<value-cell<optional<bool>>>", types.NewOptional(types.Bool)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tail := "yield annotated\n"
			if tc.name == "number_alias_chain" || tc.name == "optional_alias_chain" {
				tail = "let first=annotated\nlet second=first\nyield second\n"
			}
			text := "let cached=cache(key:\"typed-selector\",ttl:300) {\nlet rows=" + p15TypedSelectorCall("url", "number", 3, 6) + " { item in\nyield " + tc.value + "\n}\nlet annotated:List<" + tc.annotation + ">=rows\n" + tail + "}\nreturn count(cached)\n"
			program, analyzed := p15F03Analysis(t, text)
			if errors := p15F03Errors(analyzed); len(errors) != 0 {
				t.Fatal(errors)
			}
			result := analyzed.ExprTypes()[p15BindingValue(t, program, "cached")]
			list, okay := result.(types.ListType)
			if !okay || !list.Element.Equals(tc.element) || !list.ExplicitValueCells() {
				t.Fatalf("stable cache contract lost logical type or declaration-owned selector layout: %v", result)
			}
			if got := schema.CacheValueKind(result); got != tc.tag {
				t.Fatalf("stable source contract changed exact archive identity: got %q want %q", got, tc.tag)
			}
		})
	}
	t.Run("ordinary_list_keeps_native_layout", func(t *testing.T) {
		program, analyzed := p15F03Analysis(t, "let cached=cache(key:\"ordinary\",ttl:300) {let value:List<Number>=[0,1]\nyield value}\nreturn count(cached)")
		if errors := p15F03Errors(analyzed); len(errors) != 0 {
			t.Fatal(errors)
		}
		result := analyzed.ExprTypes()[p15BindingValue(t, program, "cached")]
		list, okay := result.(types.ListType)
		if !okay || list.ExplicitValueCells() || schema.CacheValueKind(result) != "list<number>" {
			t.Fatal("ordinary annotation manufactured selector layout or changed its old archive tag", result)
		}
	})
}

// Exercise the stable Optional contract through actual selector/cache graphs,
// including an annotation that widens an always-present Bool. The model checks
// the original three results, independently supplied hits, expiry and old tags.
func TestP15PaginateTypedSelectorOptionalCache(t *testing.T) {
	for _, ttl := range []int{0, 300} {
		for _, tc := range []struct {
			name, value, tail string
			legacy            bool
		}{
			{"annotated_optional", "if item==1 {yield none}else{yield false}", "let saved:List<Optional<Bool>>=rows\nyield saved\n", false},
			{"alias_optional", "if item==1 {yield none}else{yield false}", "let saved:List<Optional<Bool>>=rows\nlet first=saved\nlet second=first\nyield second\n", false},
			{"branch_optional", "if item==1 {yield none}else{yield false}", "let saved:List<Optional<Bool>>=rows\nif true {yield saved}else{yield rows}\n", false},
			{"legacy_alias_optional", "const chosen=if item == 1 {\nyield nil\n}else{\nyield false\n}\nyield chosen\n", "const saved=rows\nconst first=saved\nconst second=first\nyield second\n", true},
			{"legacy_branch_optional", "const chosen=if item == 1 {\nyield nil\n}else{\nyield false\n}\nyield chosen\n", "const saved=rows\nconst selected=if true {\nyield saved\n}else{\nyield rows\n}\nyield selected\n", true},
			{"widen_present_bool", "false", "let saved:List<Optional<Bool>>=rows\nlet first=saved\nyield first\n", false},
		} {
			t.Run(fmt.Sprintf("ttl=%d/%s/legacy=%t", ttl, tc.name, tc.legacy), func(t *testing.T) {
				decl := "let"
				if tc.legacy {
					decl = "const"
				}
				body := "yield " + tc.value + "\n"
				if tc.legacy {
					body = tc.value
				}
				text := decl + " cached=" + p15TypedSelectorCacheCall("typed-selector", ttl, tc.legacy) + " {\ntext(\"P15_CACHE_BODY_ONCE\")\n" + decl + " rows=" + p15TypedSelectorCall("url", "number", 3, 6) + " { item in\n" + body + "}\n" + tc.tail + "}\ngetVariable(count(cached))\n"
				actions, err := p15TypedSelectorCompile(t, text, tc.legacy, BuildProfileDebug)
				if err != nil {
					t.Fatal(err)
				}
				if err := p15TypedSelectorGraphError(actions, []string{"number"}); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// A semantic List annotation cannot choose one branch's native/private layout.
// Both branch orders and an extra alias must retain the ambiguous storage and
// fail the existing cache codec boundary, without dropping either branch.
func TestP15PaginateTypedSelectorMixedCacheLayoutRejected(t *testing.T) {
	for _, order := range []string{"native_first", "selected_first"} {
		for _, alias := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/alias=%t", order, alias), func(t *testing.T) {
				left, right := "[0]", "rows"
				if order == "selected_first" {
					left, right = right, left
				}
				tail := "yield mixed\n"
				if alias {
					tail = "let saved=mixed\nlet next=saved\nyield next\n"
				}
				text := "let cached=cache(key:\"mixed-layout\",ttl:300) {\nlet rows=" + p15TypedSelectorCall("url", "number", 3, 6) + " {item in\nyield item\n}\nlet mixed:List<Number>=if true {yield " + left + "}else{yield " + right + "}\n" + tail + "}\nreturn count(cached)\n"
				_, err := compileBuildProfileFixture(t, text, false, BuildProfileDebug)
				if err == nil || !strings.Contains(err.Error(), "E_CACHE_VALUE_TYPE") {
					t.Fatalf("ambiguous List storage did not fail its existing codec boundary: %v", err)
				}
			})
		}
	}
}
