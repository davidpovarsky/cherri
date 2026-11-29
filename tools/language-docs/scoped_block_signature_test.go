package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

func TestP15D01ScopedBlockTypedHeaders(t *testing.T) {
	for _, tc := range []struct {
		name      string
		inputs    []schema.ScopedBlockInput
		optional  bool
		want      string
		wantTypes []string
	}{
		{
			name: "required_zero",
			want: "example() { <#body#> }",
		},
		{
			name:     "optional_zero",
			optional: true,
			want:     "example() [{ <#body#> }]",
		},
		{
			name: "required_ordered",
			inputs: []schema.ScopedBlockInput{
				{Type: types.Text, TypeName: "Text"},
				{Type: types.NewList(types.Number), TypeName: "List<Number>"},
			},
			want:      "example() { input1: Text, input2: List<Number> in <#body#> }",
			wantTypes: []string{"Text", "List<Number>"},
		},
		{
			name: "optional_nested",
			inputs: []schema.ScopedBlockInput{
				{Type: types.NewMap(types.Text, types.NewList(types.Number)), TypeName: "Map<Text, List<Number>>"},
			},
			optional:  true,
			want:      "example() [{ input1: Map<Text, List<Number>> in <#body#> }]",
			wantTypes: []string{"Map<Text, List<Number>>"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			action := &schema.ActionSchema{
				CallableName: "example", ScopedBlock: true, ScopedBlockOptional: tc.optional,
				BlockSignature: &schema.ScopedBlockSignature{Inputs: tc.inputs},
			}
			before, err := json.Marshal(action)
			if err != nil {
				t.Fatal(err)
			}
			got := buildSignature(action)
			if got != tc.want {
				t.Fatalf("scoped signature = %q, want %q", got, tc.want)
			}
			after, err := json.Marshal(action)
			if err != nil || string(after) != string(before) {
				t.Fatal("rendering changed the shared schema")
			}

			// Remove only the reference's optional-body notation and fill its
			// body placeholder. The actual header must parse as ordinary Cherri.
			start, end := strings.Index(got, "{"), strings.LastIndex(got, "}")
			if start < 0 || end < start {
				t.Fatal("scoped signature lost its body")
			}
			code := "example() " + strings.ReplaceAll(got[start:end+1], "<#body#>", "wait(0)") + "\n"
			file := source.NewFile("docs-block.cherri", "docs-block.cherri", 1, code)
			parser := syntax.NewParser(file)
			program := parser.ParseProgram()
			if program == nil || len(parser.Errors()) != 0 || len(program.Statements) != 1 {
				t.Fatalf("generated header is not valid Cherri: %v\n%s", parser.Errors(), code)
			}
			statement, okay := program.Statements[0].(*syntax.ExprStmt)
			if !okay {
				t.Fatal("generated scoped example is not an expression statement")
			}
			call, okay := statement.Expr.(*syntax.CallExpr)
			if !okay || call.Block == nil || len(call.Block.Parameters) != len(tc.wantTypes) {
				t.Fatal("generated header changed the supplied parameter inventory")
			}
			names := []string{"input1", "input2"}
			for index, wantType := range tc.wantTypes {
				parameter := call.Block.Parameters[index]
				if parameter.Name != names[index] || parameter.TypeExpr == nil ||
					parameter.Optional || parameter.DefaultExpr != nil {
					t.Fatal("generated required parameter name, annotation or presence changed")
				}
				span := parameter.TypeExpr.NodeSpan()
				if gotType := code[span.Start.ByteOffset:span.End.ByteOffset]; gotType != wantType {
					t.Fatalf("parameter %d type = %q, want %q", index, gotType, wantType)
				}
			}
		})
	}
}

func TestP15D01ScopedBlockReferenceUsesCanonicalMetadata(t *testing.T) {
	registry := schema.DefaultRegistry()
	before := registry.CompilerMacroFingerprint()
	reference := renderReference(registry)
	paginate := p15DocsSection(t, reference, "paginate")
	want := ") [{ input1: Map<Text, AnyContent> in <#body#> }] -> List<Map<Text, AnyContent>>"
	if !strings.Contains(paginate, want) {
		t.Fatalf("canonical page input or optional body is absent: %s", paginate)
	}
	for _, name := range []string{"measure", "cache"} {
		section := p15DocsSection(t, reference, name)
		if !strings.Contains(section, ") { <#body#> } -> AnyContent") ||
			strings.Contains(section, "input1:") || strings.Contains(section, "[{") {
			t.Fatalf("required zero-input %s signature changed", name)
		}
	}
	if !strings.Contains(reference, "Square brackets around a scoped body mark an optional body") ||
		!strings.Contains(reference, "Block input names such as "+quoteCode("input1")+" are examples") {
		t.Fatal("reference does not distinguish notation from authored source")
	}
	if registry.CompilerMacroFingerprint() != before || reference != renderReference(registry) {
		t.Fatal("documentation changed shared metadata or generation is unstable")
	}
}

func TestP15D01ScopedBlockMetadataDoesNotChangeOrdinarySignatures(t *testing.T) {
	action := &schema.ActionSchema{
		CallableName: "plain", PrimaryParameterID: "value", OutputTypeName: "Text",
		Parameters: []schema.ParameterSchema{
			{ID: "other", Label: "other", TypeName: "Number"},
			{ID: "value", Label: "value", TypeName: "Bool", Optional: true, DefaultValue: schema.StringDefault("false")},
		},
		ScopedBlockOptional: true,
		BlockSignature: &schema.ScopedBlockSignature{
			Inputs: []schema.ScopedBlockInput{{Type: types.Text, TypeName: "Text"}},
		},
	}
	if got := buildSignature(action); got != "plain(value?: Bool = false, other: Number) -> Text" {
		t.Fatalf("non-block signature changed: %s", got)
	}
	action.ScopedBlock = true
	action.ScopedBlockOptional = false
	action.BlockSignature = nil
	if got := buildSignature(action); got != "plain(value?: Bool = false, other: Number) { <#body#> } -> Text" {
		t.Fatalf("existing zero-input body syntax changed: %s", got)
	}
}
