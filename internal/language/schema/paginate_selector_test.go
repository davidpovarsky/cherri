package schema

import (
	"reflect"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

func selectorTestCall(t *testing.T, text string) *syntax.CallExpr {
	t.Helper()
	p := syntax.NewParser(source.NewFile("selector.cherri", "selector.cherri", 1, "let result="+text+"\n"))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatal(p.Errors())
	}
	return program.Statements[0].(*syntax.BindingStmt).Value.(*syntax.CallExpr)
}

func TestPaginateSelectorCanonicalContract(t *testing.T) {
	registry := DefaultRegistry()
	selector, found := registry.LookupAction("paginateSelect")
	if !found {
		t.Fatal("selector not registered")
	}
	page, found := registry.LookupAction("paginate")
	if !found {
		t.Fatal("original page callback lost")
	}
	if !page.ScopedBlockOptional || page.BlockSignature.Result != "void" || selector.ScopedBlockOptional || selector.BlockSignature.Result != "typed-value" {
		t.Fatal("selector overwrote original callback result contract")
	}
	if !reflect.DeepEqual(page.Parameters, selector.Parameters) {
		t.Fatal("selector changed original traversal arguments")
	}
	call := selectorTestCall(t, `paginateSelect("https://example.invalid/pages/one.json") { item in yield item }`)
	if PaginateSelectorBody(call, selector) != call.Block.Body {
		t.Fatal("actual original body not admitted")
	}
	cloned, okay := registry.Clone().LookupAction("paginateSelect")
	if !okay || PaginateSelectorBody(call, cloned) == nil {
		t.Fatal("registry snapshot erased the canonical layout")
	}
	for _, field := range []string{"name", "optional", "invocation", "output", "native"} {
		t.Run(field, func(t *testing.T) {
			changed := cloneActionSchema(selector)
			signature := *changed.BlockSignature
			changed.BlockSignature = &signature
			switch field {
			case "name":
				changed.CallableName = "copied"
			case "optional":
				changed.ScopedBlockOptional = true
			case "invocation":
				changed.BlockSignature.Invocation = "once"
			case "output":
				changed.OutputType = types.NewList(types.Unknown)
			case "native":
				native, found := registry.LookupAction("getListItem")
				if !found || native.CompilerConstruct || native.AppleIdentifier == selector.AppleIdentifier {
					t.Fatal("native override control requires a distinct canonical action")
				}
				changed.AppleIdentifier = native.AppleIdentifier
			}
			if reflect.DeepEqual(changed, selector) {
				t.Fatal("authority corruption must change the original descriptor")
			}
			if PaginateSelectorBody(call, changed) != nil {
				t.Fatal("altered descriptor acquired selector authority")
			}
		})
	}
	parameter := PaginatePageParameter(call)
	plan := &LoopResultLocalPlan{ItemSelectors: map[*syntax.CallExpr]PageCallbackSource{call: {Block: call.Block, Body: call.Block.Body, Parameter: parameter, Name: parameter.Name, Annotation: parameter.TypeExpr}}, ScopedBodies: map[*syntax.CallExpr]*syntax.BlockStmt{call: call.Block.Body}}
	if !plan.ItemSelectorSourceMatches(call) {
		t.Fatal("actual AST identity rejected")
	}
	copyCall := *call
	if plan.ItemSelectorSourceMatches(&copyCall) {
		t.Fatal("copied call acquired source enrollment")
	}
	old := call.Block.Body
	copyBody := *old
	call.Block.Body = &copyBody
	if plan.ItemSelectorSourceMatches(call) {
		t.Fatal("replaced body retained source enrollment")
	}
	call.Block.Body = old
}

func TestPaginateSelectorArgumentAndConsumerBinding(t *testing.T) {
	for _, kind := range []string{"dictionary", "text", "number", "bool"} {
		t.Run(kind, func(t *testing.T) {
			positional := selectorTestCall(t, `paginateSelect("https://example.invalid/pages/one.json","items","next",3,6,{},"url",nil,nil,"`+kind+`") { item in yield item }`)
			named := selectorTestCall(t, `paginateSelect("https://example.invalid/pages/one.json",itemType:"`+kind+`") { item in yield item }`)
			left, err := PaginateSelectorNativeInput(positional)
			if err != nil {
				t.Fatal(err)
			}
			right, err := PaginateSelectorNativeInput(named)
			if err != nil || !left.Equals(right) {
				t.Fatal("positional/named input admission differs", err)
			}
		})
	}
	for _, name := range []string{"getListItem", "getListItems"} {
		t.Run(name, func(t *testing.T) {
			arguments := "values,1"
			want := "item"
			if name == "getListItems" {
				arguments += " ,2"
				want = "range"
			}
			call := selectorTestCall(t, name+"("+arguments+")")
			action, found := DefaultRegistry().LookupAction(name)
			if !found {
				t.Fatal(name)
			}
			kind, bound, okay := PaginateSelectorListConsumer(call, action)
			if !okay || kind != want || bound["WFInput"] != call.PrimaryArg {
				t.Fatal("canonical consumer did not preserve original source expression")
			}
			changed := cloneActionSchema(action)
			changed.StaticParameters["WFItemSpecifier"] = "First Item"
			if _, _, okay := PaginateSelectorListConsumer(call, changed); okay {
				t.Fatal("altered native consumer admitted")
			}
			copyCall := *call
			copyCall.NamedArgs = append(copyCall.NamedArgs, copyCall.NamedArgs[0])
			if _, _, okay := PaginateSelectorListConsumer(&copyCall, action); okay {
				t.Fatal("extra native index argument admitted")
			}
		})
	}
}

func TestPaginateSelectorValueDomainAndCacheABI(t *testing.T) {
	for _, tc := range []struct {
		name     string
		value    types.Type
		accepted bool
	}{
		{"false", types.Bool, true}, {"zero", types.Number, true}, {"text", types.Text, true},
		{"none", types.OptionalType{Inner: types.Unknown}, true}, {"nullable", types.NewOptional(types.Bool), true},
		{"nested_list", types.NewList(types.NewList(types.Number)), true}, {"map_list", types.NewMap(types.Text, types.NewList(types.Bool)), true},
		{"opaque_native_dictionary", types.NewMap(types.Text, types.AnyContent), true},
		{"file", types.File, false}, {"nested_file", types.NewList(types.File), false}, {"optional_file", types.NewOptional(types.File), false},
		{"untyped_native", types.AnyContent, false}, {"unknown", types.Unknown, false}, {"void", types.Void, false},
		{"unqualified_optional_unknown", types.NewOptional(types.Unknown), false},
		{"unqualified_optional_native", types.NewOptional(types.AnyContent), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if PaginateSelectorValueType(tc.value) != tc.accepted {
				t.Fatal("incorrect supported/provenance boundary")
			}
		})
	}
	for _, tc := range []struct {
		name  string
		value types.Type
		tag   string
	}{
		{"old_list", types.NewList(types.Number), "list<number>"},
		{"old_optional", types.NewOptional(types.Bool), "optional<bool>"},
		{"old_nested", types.NewList(types.NewList(types.Number)), "list<cell<list<number>>>"},
		{"selected_number", types.NewCellList(types.Number), "list<value-cell<number>>"},
		{"selected_optional", types.NewCellList(types.NewOptional(types.Bool)), "list<value-cell<optional<bool>>>"},
		{"selected_nested", types.NewCellList(types.NewList(types.Number)), "list<value-cell<list<number>>>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shape := CacheValueShape(tc.value)
			if shape == nil || shape.Identity() != tc.tag {
				t.Fatal("archive ABI/layout identity changed", shape, tc.tag)
			}
			cloned := cloneRegistryType(tc.value)
			if !types.SameValueCellLayout(cloned, tc.value) {
				t.Fatal("registry clone erased recursive layout")
			}
		})
	}
	if CacheValueShape(types.NewCellList(types.File)) != nil || CacheValueShape(types.NewCellList(types.NewMap(types.Text, types.AnyContent))) != nil {
		t.Fatal("native/File provenance was fabricated for persistence")
	}
	for _, bad := range []*backend.CacheValueShape{
		{Kind: "map", ValueCells: true, Element: &backend.CacheValueShape{Kind: "number"}},
		{Kind: "list", ValueCells: true, CellElements: true, Element: &backend.CacheValueShape{Kind: "list", Element: &backend.CacheValueShape{Kind: "number"}}},
		{Kind: "list", ValueCells: true, Inline: true, Element: &backend.CacheValueShape{Kind: "list", Element: &backend.CacheValueShape{Kind: "number"}}},
	} {
		if bad.Identity() != "" {
			t.Fatal("contradictory cell layout acquired an archive identity")
		}
	}
}
