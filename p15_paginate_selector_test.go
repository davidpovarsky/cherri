package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

type p15TypedSelectorCase struct {
	name, input, setup, body, after string
}

func p15TypedSelectorCases(legacy bool) []p15TypedSelectorCase {
	decl, mutable, increment, read := "let", "var visits=0\nvar observed=0\n", "visits+=1\nobserved+=1\n", "visits"
	if legacy {
		decl, mutable, increment, read = "const", "@visits=0\n@observed=0\n", "@visits+=1\n@observed+=1\n", "@visits"
	}
	empty := decl + " value:List<Number>=[]\n"
	emptyMap := decl + " value:Map<Text,Number>={}\n"
	nested := decl + " value:List<List<Number>>=[[],[0,2],[]]\n"
	mapped := decl + " value:Map<Text,List<Bool>>={\"empty\":[],\"values\":[false,true]}\n"
	lookalike := decl + " value:Map<Text,Text>={\"_cherri_value_cell_v1\":\"1\",\"kind\":\"none\",\"has_value\":\"0\"}\n"
	noneValue, one := "none", decl+" value=[false]\n"
	emptyBody, oneBody, nestedBody := "yield value\n", "yield value\n", "yield value\n"
	branch := "yield if item==1 {yield none}else{yield false}\n"
	reverse := "yield if item==1 {yield false}else{yield none}\n"
	mixed := "yield if item==1 {yield 0}else{yield \"\"}\n"
	menu := "yield menu(\"Pick\"){case \"A\"{yield false}case \"B\"{yield none}}\n"
	if legacy {
		empty, one, nested = "", "", ""
		noneValue = "nil"
		emptyBody, oneBody, nestedBody = "yield []\n", "yield [false]\n", "yield [[],[0,2],[]]\n"
		emptyMap = "const value={}\n"
		mapped = "const value={\"empty\":[],\"values\":[false,true]}\n"
		lookalike = "const value={\"_cherri_value_cell_v1\":\"1\",\"kind\":\"none\",\"has_value\":\"0\"}\n"
		branch = "const chosen=if item == 1 {\nyield nil\n}else{\nyield false\n}\nyield chosen\n"
		reverse = "const chosen=if item == 1 {\nyield false\n}else{\nyield nil\n}\nyield chosen\n"
		mixed = "const chosen=if item == 1 {\nyield 0\n}else{\nyield \"\"\n}\nyield chosen\n"
		menu = "const chosen=menu \"Pick\" {\nitem \"A\":\nyield false\nitem \"B\":\nyield nil\n}\nyield chosen\n"
	}
	return []p15TypedSelectorCase{
		{"dictionary_input", "dictionary", "", "yield item\n", ""},
		{"text_input", "text", "", "yield item\n", ""},
		{"number_input", "number", "", "yield item\n", ""},
		{"bool_input", "bool", "", "yield item\n", ""},
		{"false", "dictionary", "", "yield false\n", ""},
		{"zero", "dictionary", "", "yield 0\n", ""},
		{"empty_text", "dictionary", "", "yield \"\"\n", ""},
		{"none", "dictionary", "", "yield " + noneValue + "\n", ""},
		{"empty_list", "dictionary", empty, emptyBody, ""},
		{"one_list", "dictionary", one, oneBody, ""},
		{"nested_list", "dictionary", nested, nestedBody, ""},
		{"map_list", "dictionary", mapped, "yield value\n", ""},
		{"cell_lookalike", "dictionary", lookalike, "yield value\n", ""},
		{"false_or_none", "number", "", branch, ""},
		{"none_or_false", "number", "", reverse, ""},
		{"number_or_text", "number", "", mixed, ""},
		{"menu_presence", "dictionary", "", menu, ""},
		{"captured_snapshot", "dictionary", mutable, decl + " old=" + read + "\n" + increment + "yield old\n", "getVariable(" + read + ")\n"},
		{"outer_shadow", "number", decl + " item=\"OUTER_SELECTOR_VALUE\"\n", "yield item\n", "getVariable(item)\n"},
		{"empty_map", "dictionary", emptyMap, "yield value\n", ""},
	}
}

func p15TypedSelectorCall(mode, input string, pages, items int) string {
	url := "https://example.invalid/pages/one.json"
	if mode == "page" {
		url += "?page=1"
	}
	if mode == "offset" {
		url += "?offset=0"
	}
	return fmt.Sprintf("paginateSelect(%q,\"items\",\"next\",%d,%d,{},%q,nil,nil,%q)", url, pages, items, mode, input)
}

// Cache's V2 options are named; Legacy retains its positional spelling.
func p15TypedSelectorCacheCall(key string, ttl int, legacy bool) string {
	if legacy {
		return fmt.Sprintf("cache(%q,%d)", key, ttl)
	}
	return fmt.Sprintf("cache(key:%q,ttl:%d)", key, ttl)
}

func p15TypedSelectorSource(tc p15TypedSelectorCase, legacy bool, mode string, pages, items int) string {
	decl := "let"
	if legacy {
		decl = "const"
	}
	return tc.setup + decl + " rows=" + p15TypedSelectorCall(mode, tc.input, pages, items) + " { item in\n" + tc.body + "}\n" + tc.after + decl + " selectedCount=count(rows)\ngetVariable(selectedCount)\n"
}

// Every successful exported record is an original compiler product. The
// model's expectations are separately authored; no expected result is copied
// from the compiler AST or production codec into this record.
func p15TypedSelectorCompile(t *testing.T, text string, legacy bool, profile BuildProfile) ([]ShortcutAction, error) {
	t.Helper()
	actions, err := compileBuildProfileFixture(t, text, legacy, profile)
	if dir := os.Getenv("P15_PAGINATE_SELECTOR_OUT"); dir != "" {
		record := map[string]any{"test": t.Name(), "source": text, "legacy": legacy, "profile": profile, "actions": actions}
		if err != nil {
			record["error"] = err.Error()
		}
		b, e := json.MarshalIndent(record, "", "  ")
		if e != nil {
			t.Fatal(e)
		}
		name := strings.NewReplacer("/", "__", "=", "-").Replace(t.Name()) + ".json"
		f, e := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			t.Fatal(e)
		}
		_, e = f.Write(append(b, '\n'))
		closed := f.Close()
		if e != nil {
			t.Fatal(e)
		}
		if closed != nil {
			t.Fatal(closed)
		}
	}
	return actions, err
}

func p15TypedSelectorEntryIndices(actions []ShortcutAction) []int {
	var entries []int
	for i, a := range actions {
		name, _ := a.WFWorkflowActionParameters["CustomOutputName"].(string)
		if a.WFWorkflowActionIdentifier == "is.workflow.actions.getvariable" && strings.HasSuffix(name, "_selector_input") {
			entries = append(entries, i)
		}
	}
	return entries
}

// Reuse the original UUID/control oracle and original selected-item guards.
// The sole new seam is one result cell appended after the authenticated item
// entry in the same original page/item/limit region.
func p15TypedSelectorGraphError(actions []ShortcutAction, kinds []string) error {
	g, err := p15PageGraphFor(actions)
	if err != nil {
		return err
	}
	entries := p15TypedSelectorEntryIndices(actions)
	if len(entries) != len(kinds) {
		return fmt.Errorf("selector entries %d, want %d", len(entries), len(kinds))
	}
	for n, entry := range entries {
		selected, err := p15PageOutput(actions[entry].WFWorkflowActionParameters["WFVariable"])
		if err != nil {
			return err
		}
		at, found := g.owners[selected]
		if !found || entry-at != 11 {
			return fmt.Errorf("selector entry moved before/away from the original two item guards")
		}
		original := actions[at]
		if original.WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" {
			return fmt.Errorf("unexpected unkeyed native item producer")
		}
		alias, err := p15SelectionRef(original.WFWorkflowActionParameters["WFVariable"], "Variable")
		if err != nil || !(alias == "Repeat Item" || strings.HasPrefix(alias, "Repeat Item ")) {
			return fmt.Errorf("item does not reference its actual native repeat")
		}
		diagnostic := "PAGINATE_ITEM_" + strings.ToUpper(kinds[n]) + "_REQUIRED"
		count := actions[at+1]
		countInput, err := p15SelectionRef(count.WFWorkflowActionParameters["Input"], "ActionOutput")
		if err != nil || countInput != selected || count.WFWorkflowActionIdentifier != "is.workflow.actions.count" || count.WFWorkflowActionParameters["WFCountType"] != "Items" {
			return fmt.Errorf("item count source changed")
		}
		countID, _ := count.WFWorkflowActionParameters["UUID"].(string)
		guard, err := p15SelectionGuard(actions, at+2, countID, 5, diagnostic)
		if err != nil || fmt.Sprint(guard["WFNumberValue"]) != "1" {
			return fmt.Errorf("item singleton guard changed: %v", err)
		}
		kind := actions[at+6]
		kindInput, err := p15SelectionRef(kind.WFWorkflowActionParameters["WFInput"], "ActionOutput")
		if err != nil || kindInput != selected || kind.WFWorkflowActionIdentifier != "is.workflow.actions.getitemtype" {
			return fmt.Errorf("item category source changed")
		}
		kindID, _ := kind.WFWorkflowActionParameters["UUID"].(string)
		guard, err = p15SelectionGuard(actions, at+7, kindID, 5, diagnostic)
		if err != nil {
			return err
		}
		witness, err := p15SelectionTextRef(guard["WFConditionalActionString"])
		if err != nil {
			return err
		}
		if err = p15SelectionWitness(actions, witness, kinds[n]); err != nil {
			return err
		}
		if !reflect.DeepEqual(g.regions[entry], g.regions[at]) {
			return fmt.Errorf("selector escaped the validated item's original region")
		}
		appends := 0
		for i := entry + 1; i < len(actions); i++ {
			a := actions[i]
			p := a.WFWorkflowActionParameters
			name, _ := p["WFVariableName"].(string)
			if a.WFWorkflowActionIdentifier != "is.workflow.actions.appendvariable" || !strings.HasSuffix(name, "_results") || !reflect.DeepEqual(g.regions[i], g.regions[entry]) {
				continue
			}
			id, e := p15PageOutput(p["WFInput"])
			owner, okay := g.owners[id]
			if e != nil || !okay || owner <= entry || owner >= i || id == selected {
				return fmt.Errorf("result append does not own a completed selector cell")
			}
			appends++
		}
		if appends != 1 {
			return fmt.Errorf("selector has %d result appends in its original item region", appends)
		}
	}
	return nil
}

func TestP15PaginateTypedSelectorValues(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		for _, tc := range p15TypedSelectorCases(legacy) {
			for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
				t.Run(fmt.Sprintf("%s/legacy=%t/%s", tc.name, legacy, profile), func(t *testing.T) {
					actions, err := p15TypedSelectorCompile(t, p15TypedSelectorSource(tc, legacy, "url", 3, 6), legacy, profile)
					if err != nil {
						t.Fatal("valid typed selector rejected", err)
					}
					if err = p15TypedSelectorGraphError(actions, []string{tc.input}); err != nil {
						t.Fatal(err)
					}
				})
			}
		}
	}
}

func TestP15PaginateTypedSelectorModesAndCaps(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		for _, mode := range []string{"url", "cursor", "page", "offset"} {
			for _, cap := range []struct {
				name         string
				pages, items int
			}{{"bounded", 3, 6}, {"zero_pages", 0, 6}, {"zero_items", 3, 0}, {"one_item", 3, 1}} {
				t.Run(fmt.Sprintf("%s/%s/legacy=%t", mode, cap.name, legacy), func(t *testing.T) {
					tc := p15TypedSelectorCase{input: "dictionary", body: "yield false\n"}
					actions, err := p15TypedSelectorCompile(t, p15TypedSelectorSource(tc, legacy, mode, cap.pages, cap.items), legacy, BuildProfileDebug)
					if err != nil {
						t.Fatal(err)
					}
					if cap.pages == 0 || cap.items == 0 {
						if len(p15TypedSelectorEntryIndices(actions)) != 0 {
							t.Fatal("zero cap emitted a selector body")
						}
						for _, a := range actions {
							if a.WFWorkflowActionIdentifier == "is.workflow.actions.downloadurl" {
								t.Fatal("zero cap emitted a request")
							}
						}
					} else if err = p15TypedSelectorGraphError(actions, []string{"dictionary"}); err != nil {
						t.Fatal(err)
					}
				})
			}
		}
	}
}

func TestP15PaginateTypedSelectorConsumers(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		decl, setup, write, observed := "let", "var observed=0\n", "observed+=1\n", "observed"
		unequalNone, equalNone := "!=none", "==none"
		if legacy {
			decl, setup, write, observed = "const", "@observed=0\n", "@observed+=1\n", "@observed"
			unequalNone, equalNone = " != nil", " == nil"
		}
		for _, name := range []string{"index_presence", "range", "foreach_presence", "alias", "annotation"} {
			if legacy && name == "annotation" {
				continue
			} // Legacy has no generic declaration annotation.
			t.Run(fmt.Sprintf("%s/legacy=%t", name, legacy), func(t *testing.T) {
				tc := p15TypedSelectorCases(legacy)[13]
				body := setup + decl + " rows=" + p15TypedSelectorCall("url", "number", 3, 6) + " {item in\n" + tc.body + "}\n"
				switch name {
				case "index_presence":
					body += decl + " first=getListItem(rows,1)\n" + decl + " missing=getListItem(rows,2)\nif first" + unequalNone + " {\n" + write + "}\nif missing" + equalNone + " {\n" + write + "}\ngetVariable(" + observed + ")\n"
				case "range":
					body += decl + " middle=getListItems(rows,2,3)\ngetVariable(count(middle))\n"
				case "foreach_presence":
					body += "for selected in rows {\nif selected" + unequalNone + " {\n" + write + "}\n}\ngetVariable(" + observed + ")\n"
				case "alias":
					body += decl + " alias=rows\n" + decl + " selected=getListItem(alias,1)\ngetVariable(selected)\n"
				case "annotation":
					body += "let annotated:List<Optional<Bool>>=rows\nlet selected=annotated[0]\nif selected!=none {\n" + write + "}\ngetVariable(" + observed + ")\n"
				}
				actions, err := p15TypedSelectorCompile(t, body, legacy, BuildProfileDebug)
				if err != nil {
					t.Fatal(err)
				}
				if err = p15TypedSelectorGraphError(actions, []string{"number"}); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestP15PaginateTypedSelectorNestedLoops(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		decl, setup, loop, write, read := "let", "var observed=0\n", "repeat 2 {\n", "observed+=1\n", "observed"
		if legacy {
			decl, setup, loop, write, read = "const", "@observed=0\n", "repeat index for 2 {\n", "@observed+=1\n", "@observed"
		}
		for _, nested := range []bool{false, true} {
			t.Run(fmt.Sprintf("nested=%t/legacy=%t", nested, legacy), func(t *testing.T) {
				inner := loop + write + "}\nyield item\n"
				kinds := []string{"number"}
				if nested {
					call := strings.Replace(p15TypedSelectorCall("url", "number", 2, 4), "/pages/one.json", "/nested/one.json", 1)
					inner = decl + " inner=" + call + " { item in\n" + loop + write + "}\nyield item\n}\nyield inner\n"
					kinds = append(kinds, "number")
				}
				text := setup + decl + " rows=" + p15TypedSelectorCall("url", "number", 3, 6) + " { item in\n" + inner + "}\ngetVariable(" + read + ")\ngetVariable(count(rows))\n"
				actions, err := p15TypedSelectorCompile(t, text, legacy, BuildProfileDebug)
				if err != nil {
					t.Fatal(err)
				}
				if err = p15TypedSelectorGraphError(actions, kinds); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestP15PaginateTypedSelectorCache(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		for _, ttl := range []int{0, 300} {
			t.Run(fmt.Sprintf("ttl=%d/legacy=%t", ttl, legacy), func(t *testing.T) {
				decl := "let"
				if legacy {
					decl = "const"
				}
				text := decl + " cached=" + p15TypedSelectorCacheCall("typed-selector", ttl, legacy) + " {\ntext(\"P15_CACHE_BODY_ONCE\")\n" + decl + " rows=" + p15TypedSelectorCall("url", "number", 3, 6) + " { item in\nyield item\n}\nyield rows\n}\ngetVariable(count(cached))\n"
				actions, err := p15TypedSelectorCompile(t, text, legacy, BuildProfileDebug)
				if err != nil {
					t.Fatal(err)
				}
				if err = p15TypedSelectorGraphError(actions, []string{"number"}); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestP15PaginateTypedSelectorOriginalGuardOracle(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			tc := p15TypedSelectorCases(legacy)[4]
			actions, err := compileBuildProfileFixture(t, p15TypedSelectorSource(tc, legacy, "url", 3, 6), legacy, BuildProfileDebug)
			if err != nil {
				t.Fatal(err)
			}
			if err = p15TypedSelectorGraphError(actions, []string{"dictionary"}); err != nil {
				t.Fatal(err)
			}
			entry := p15TypedSelectorEntryIndices(actions)[0]
			for _, fault := range []string{"count_predicate", "count_source", "category_source", "diagnostic", "raw_item_append"} {
				t.Run(fault, func(t *testing.T) {
					bad := append([]ShortcutAction(nil), actions...)
					for i := range bad {
						bad[i].WFWorkflowActionParameters = deepClonePlistMap(bad[i].WFWorkflowActionParameters)
					}
					switch fault {
					case "count_predicate":
						bad[entry-9].WFWorkflowActionParameters["WFCondition"] = 4
					case "count_source":
						bad[entry-10].WFWorkflowActionParameters["Input"] = bad[entry-5].WFWorkflowActionParameters["WFInput"] // valid UUID, wrong declared count source below
						bad[entry-10].WFWorkflowActionParameters["WFCountType"] = "Characters"
					case "category_source":
						bad[entry-5].WFWorkflowActionParameters["WFInput"] = map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "ActionOutput", "OutputUUID": bad[entry-10].WFWorkflowActionParameters["UUID"]}}
					case "diagnostic":
						bad[entry-8].WFWorkflowActionParameters["WFAlertActionMessage"] = "UNRELATED"
					case "raw_item_append":
						found := false
						for i := entry + 1; i < len(bad); i++ {
							p := bad[i].WFWorkflowActionParameters
							name, _ := p["WFVariableName"].(string)
							if bad[i].WFWorkflowActionIdentifier == "is.workflow.actions.appendvariable" && strings.HasSuffix(name, "_results") {
								p["WFInput"] = bad[entry].WFWorkflowActionParameters["WFVariable"]
								found = true
								break
							}
						}
						if !found {
							t.Fatal("causal append target absent")
						}
					}
					if p15TypedSelectorGraphError(bad, []string{"dictionary"}) == nil {
						t.Fatal("oracle accepted " + fault)
					}
				})
			}
		})
	}
}

func TestP15PaginateTypedSelectorRejections(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		decl, write, interpolation := "let", "item={}\n", "text(f\"{rows}\")\n"
		if legacy {
			decl, write, interpolation = "const", "@item={}\n", "text(\"{rows}\")\n"
		}
		for _, tc := range []struct{ name, header, body, tail string }{
			{"missing_parameter", "", "yield false\n", ""},
			{"void", "item in", "wait(0)\n", ""},
			{"return", "item in", "return false\n", ""},
			{"parameter_write", "item in", write + "yield item\n", ""},
			{"early_yield", "item in", "yield false\nwait(0)\n", ""},
			{"parameter_escape", "item in", "yield false\n", "getVariable(item)\n"},
			{"native_escape", "item in", "yield false\n", "getVariable(rows)\n"},
			{"text_interpolation", "item in", "yield false\n", interpolation},
			{"non_items_count", "item in", "yield false\n", "count(rows,\"Characters\")\n"},
			{"untyped_native_result", "item in", "yield getVariable(Clipboard)\n", ""},
		} {
			t.Run(fmt.Sprintf("%s/legacy=%t", tc.name, legacy), func(t *testing.T) {
				text := decl + " rows=" + p15TypedSelectorCall("url", "dictionary", 3, 6) + " {" + tc.header + "\n" + tc.body + "}\n" + tc.tail + "getVariable(count(rows))\n"
				_, err := compileBuildProfileFixture(t, text, legacy, BuildProfileDebug)
				if err == nil {
					t.Fatal("accepted unsupported/escaping selector: " + tc.name)
				}
				want := ""
				switch tc.name {
				case "native_escape", "text_interpolation":
					want = "E_TARGET_VALUE_SHAPE"
					if legacy {
						want = "E_PAGINATE_SELECTOR_ESCAPE"
					}
				case "non_items_count":
					want = "E_TARGET_VALUE_SHAPE"
					if legacy {
						want = "E_PAGINATE_SELECTOR_COUNT"
					}
				case "early_yield":
					want = "E_BLOCK_EARLY_YIELD"
				case "untyped_native_result":
					want = "E_PAGINATE_SELECTOR_RESULT"
				}
				if want != "" && !strings.Contains(err.Error(), want) {
					t.Fatalf("%s failed outside its intended boundary: %v", tc.name, err)
				}
			})
		}
		t.Run(fmt.Sprintf("body_required/legacy=%t", legacy), func(t *testing.T) {
			_, err := compileBuildProfileFixture(t, decl+" rows="+p15TypedSelectorCall("url", "dictionary", 0, 0)+"\n", legacy, BuildProfileDebug)
			if err == nil {
				t.Fatal("zero cap bypassed required selector")
			}
		})
	}
}

func TestP15PaginateTypedSelectorTypeAndPresence(t *testing.T) {
	for _, named := range []bool{false, true} {
		t.Run(fmt.Sprintf("named=%t", named), func(t *testing.T) {
			call := p15TypedSelectorCall("url", "number", 3, 6)
			if named {
				call = "paginateSelect(\"https://example.invalid/pages/one.json\",itemType:\"number\")"
			}
			text := "let rows=" + call + " { item in\nyield if item==1 {yield none}else{yield false}\n}\nlet first=getListItem(rows,1)\nlet ranged=getListItems(rows,1,2)\n"
			parser := syntax.NewParser(source.NewFile("selector-type.cherri", "selector-type.cherri", 1, text))
			program := parser.ParseProgram()
			if len(parser.Errors()) != 0 {
				t.Fatal(parser.Errors())
			}
			a := analysis.NewAnalyzer(schema.DefaultRegistry())
			a.Analyze(program)
			for _, d := range a.Diagnostics() {
				if d.Severity == analysis.SeverityError {
					t.Fatal(d)
				}
			}
			selected := program.Statements[0].(*syntax.BindingStmt).Value.(*syntax.CallExpr)
			list, okay := a.ExprTypes()[selected].(types.ListType)
			want := types.NewList(types.NewOptional(types.Bool))
			if !okay || !list.Equals(want) || !list.ExplicitValueCells() {
				t.Fatalf("logical List<T>/presence/layout mismatch: %v", list)
			}
			first := program.Statements[1].(*syntax.BindingStmt).Value
			if got := a.ExprTypes()[first]; got == nil || !got.Equals(types.NewOptional(types.Bool)) {
				t.Fatalf("native item consumer lost logical presence: %v", got)
			}
			ranged := program.Statements[2].(*syntax.BindingStmt).Value
			if got, okay := a.ExprTypes()[ranged].(types.ListType); !okay || !got.Equals(list) || !got.ExplicitValueCells() {
				t.Fatalf("range lost original layout: %v", got)
			}
		})
	}
}
