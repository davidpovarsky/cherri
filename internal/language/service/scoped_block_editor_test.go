package service

import (
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

const p15ScopedEditorCall = "paginate(\"https://example.invalid/page\", maxPages: 0, maxItems: 0)"

// Marked occurrences are an authored, complete oracle independent of the
// production scope collector, lexer and rename implementation.
func TestP15E03ScopedBlockParameterIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, symbol, marked string
	}{
		{"inferred", "page", p15ScopedEditorCall + " { «page» in show(«page»); wait(0) }\n"},
		{"typed_outer_shadow", "page", "let page=\"outside\"\n" + p15ScopedEditorCall + " { «page»: Map<Text, AnyContent> in\n show(«page»)\n if true { let page=\"inner\"; show(page) }\n show(«page»)\n wait(0)\n}\nshow(page)\n"},
		{"outer_owner_preserved", "page", "let «page»=\"outside\"\n" + p15ScopedEditorCall + " { page: Map<Text, AnyContent> in show(page); wait(0) }\nshow(«page»)\n"},
		{"nested_callback_shadow", "page", p15ScopedEditorCall + " { «page» in\n show(«page»)\n " + p15ScopedEditorCall + " { page in show(page); wait(0) }\n show(«page»)\n wait(0)\n}\n"},
		{"hebrew_alias", "עמוד", "type Page = Map<Text, AnyContent>\nlet עמוד=\"outside\"\n" + p15ScopedEditorCall + " { «עמוד»: Page in\n // עמוד stays here\n show(\"עמוד\")\n show(f\"🙂{«עמוד»}\")\n show(«עמוד»)\n wait(0)\n}\nshow(עמוד)\n"},
		{"captured_read", "outside", "let «outside»=\"captured\"\n" + p15ScopedEditorCall + " { page in show(«outside»); show(page); wait(0) }\nshow(«outside»)\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const uri = "file:///p15-scoped-editor-identity.cherri"
			const replacement = "renamedInput"
			code, expected, offsets := p15E03MarkedSource(tc.marked, tc.symbol, replacement)
			if len(offsets) < 2 || strings.ContainsAny(code, "«»") {
				t.Fatal("incomplete independent occurrence oracle")
			}
			svc := NewService(nil)
			svc.OpenDocument(uri, 1, code)
			p15E03Healthy(t, svc, uri)
			for _, offset := range offsets {
				position := p15EditorExpectedPosition(code, offset)
				definition := svc.Definition(uri, position.Line, position.Column)
				if definition == nil || definition.Start.ByteOffset != offsets[0] || definition.End.ByteOffset != offsets[0]+len(tc.symbol) {
					t.Fatalf("wrong declaration for occurrence at %d: %+v", offset, definition)
				}
				if err := p15EditorSpanError(code, uri, *definition); err != nil {
					t.Fatal(err)
				}
				hover := svc.Hover(uri, position.Line, position.Column)
				if hover == nil || hover.Span.Start.ByteOffset != offset || hover.Span.End.ByteOffset != offset+len(tc.symbol) ||
					!strings.Contains(hover.Contents, "(variable) "+tc.symbol) || strings.Contains(hover.Contents, "**Action:**") {
					t.Fatalf("wrong local hover at %d: %+v", offset, hover)
				}
				if err := p15EditorSpanError(code, uri, hover.Span); err != nil {
					t.Fatal(err)
				}
			}
			position := p15EditorExpectedPosition(code, offsets[len(offsets)-1])
			actual, edits, err := svc.Rename(uri, position.Line, position.Column, replacement)
			if err != nil {
				t.Fatal(err)
			}
			if err := p15E03RenameError(code, uri, tc.symbol, replacement, actual, expected, edits, offsets); err != nil {
				t.Fatal(err)
			}
			svc.ChangeDocument(uri, 2, actual)
			p15E03Healthy(t, svc, uri)
		})
	}
}

func TestP15E03ScopedBlockRenameDoesNotCapture(t *testing.T) {
	for _, tc := range []struct{ name, marked, replacement string }{
		{"same_body_local", p15ScopedEditorCall + " { pa|ge in let local=\"x\"; show(page); show(local); wait(0) }", "local"},
		{"captured_outer_read", "let outside=\"outer\"\n" + p15ScopedEditorCall + " { pa|ge in show(outside); show(page); wait(0) }", "outside"},
		{"nested_local_capture", p15ScopedEditorCall + " { pa|ge in if true { let local=\"inner\"; show(page); show(local) }; wait(0) }", "local"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const uri = "file:///p15-scoped-editor-capture.cherri"
			code, line, column := p15EditorCursor(t, tc.marked)
			svc := NewService(nil)
			svc.OpenDocument(uri, 1, code)
			p15E03Healthy(t, svc, uri)
			before, _ := svc.Analyze(uri)
			if actual, edits, err := svc.Rename(uri, line, column, tc.replacement); err == nil || actual != "" || len(edits) != 0 {
				t.Fatalf("capture accepted: error=%v source=%q edits=%+v", err, actual, edits)
			}
			after, _ := svc.Analyze(uri)
			if !reflect.DeepEqual(before, after) || svc.documents[uri].File.Content != code {
				t.Fatal("rejected rename mutated the document")
			}
		})
	}
}

func TestP15E01ScopedBlockTypedCompletion(t *testing.T) {
	const declarations = "function needPage(value: Map<Text, AnyContent>) -> Map<Text, AnyContent> { return value }\n" +
		"function needText(value: Text) -> Text { return value }\n" +
		"let outside=\"outer\"\nlet numberValue=7\n"
	for _, tc := range []struct {
		name, marked string
		want         []string
		insert       bool
	}{
		{"typed_page", declarations + p15ScopedEditorCall + " { page: Map<Text, AnyContent> in needPage(|); wait(0) }", []string{"page"}, true},
		{"inferred_page", declarations + p15ScopedEditorCall + " { page in needPage(|); wait(0) }", []string{"page"}, true},
		{"page_does_not_become_text", declarations + p15ScopedEditorCall + " { page in needText(|); wait(0) }", []string{"outside"}, true},
		{"nested_text_shadow", declarations + p15ScopedEditorCall + " { page in if true { let page=\"inner\"; needText(|) }; wait(0) }", []string{"outside", "page"}, true},
		{"nested_text_not_page", declarations + p15ScopedEditorCall + " { page in if true { let page=\"inner\"; needPage(|) }; wait(0) }", []string{}, false},
		{"body_start", "let outside=\"outer\"\n" + p15ScopedEditorCall + " { page in | wait(0) }", []string{"outside", "page"}, false},
		{"before_in", "let outside=\"outer\"\n" + p15ScopedEditorCall + " { page: Map<Text, AnyContent> |in wait(0) }", []string{"outside"}, false},
		{"after_body", "let outside=\"outer\"\n" + p15ScopedEditorCall + " { page in wait(0) }\n|", []string{"outside"}, false},
		{"hebrew_alias", "type Page=Map<Text, AnyContent>\n" + declarations + p15ScopedEditorCall + " { עמוד: Page in needPage(|); wait(0) }", []string{"עמוד"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const uri = "file:///p15-scoped-editor-completion.cherri"
			code, line, column := p15EditorCursor(t, tc.marked)
			svc := NewService(nil)
			svc.OpenDocument(uri, 1, code)
			if err := p15E01VariableSetError(svc.Complete(uri, line, column), tc.want); err != nil {
				t.Fatal(err)
			}
			if tc.insert {
				for _, name := range tc.want {
					svc.ChangeDocument(uri, 2, strings.Replace(tc.marked, "|", name, 1))
					p15E03Healthy(t, svc, uri)
				}
			} else if tc.name != "nested_text_not_page" {
				p15E03Healthy(t, svc, uri)
			}
		})
	}
}

func TestP15E03ScopedBlockHeaderBoundary(t *testing.T) {
	t.Run("annotation_is_not_value_reference", func(t *testing.T) {
		const uri = "file:///p15-scoped-editor-annotation.cherri"
		code, line, column := p15EditorCursor(t, "let Map=\"outside\"\n"+p15ScopedEditorCall+" { page: Ma|p<Text, AnyContent> in show(page); wait(0) }")
		svc := NewService(nil)
		svc.OpenDocument(uri, 1, code)
		p15E03Healthy(t, svc, uri)
		if svc.Definition(uri, line, column) != nil || svc.Hover(uri, line, column) != nil {
			t.Fatal("type annotation borrowed a value declaration")
		}
		if actual, edits, err := svc.Rename(uri, line, column, "changed"); err == nil || actual != "" || len(edits) != 0 {
			t.Fatal("type annotation was renamed as a value")
		}
	})
	t.Run("missing_header_in_cannot_borrow_loop_in", func(t *testing.T) {
		const uri = "file:///p15-scoped-editor-partial.cherri"
		code := "let page=\"outer\"\n" + p15ScopedEditorCall + " { page: Map<Text, AnyContent>\n for item in [1] { show(page) }\n wait(0)\n}"
		file := source.NewFile(uri, uri, 1, code)
		parser := syntax.NewParser(file)
		program := parser.ParseProgram()
		if len(parser.Errors()) == 0 {
			t.Fatal("missing authored header delimiter was accepted")
		}
		declarations, references := collectScopesAndRefs(file, program)
		pageDeclarations := 0
		for _, declaration := range declarations {
			if declaration.name == "page" {
				pageDeclarations++
				if declaration.parameter {
					t.Fatal("partial header borrowed the for-loop delimiter")
				}
			}
		}
		if pageDeclarations != 1 {
			t.Fatalf("outer declaration lost or invented: %d", pageDeclarations)
		}
		offset := strings.Index(code, "show(page)") + len("show(")
		found := false
		for _, reference := range references {
			if reference.span.Start.ByteOffset != offset {
				continue
			}
			found = true
			owner := resolveIdentifierReference(declarations, reference)
			if owner == nil || owner.declSpan.Start.ByteOffset != len("let ") {
				t.Fatalf("partial source has an invented parameter owner: %+v", owner)
			}
		}
		if !found {
			t.Fatal("actual parsed body reference was not retained")
		}
	})
}

func TestP15E01ScopedBlockSignatureHelp(t *testing.T) {
	const uri = "file:///p15-scoped-editor-signature.cherri"
	code, line, column := p15EditorCursor(t, "paginate(\"https://example.invalid/pa|ge\", maxPages: 0, maxItems: 0) { page in wait(0) }")
	svc := NewService(nil)
	svc.OpenDocument(uri, 1, code)
	p15E03Healthy(t, svc, uri)
	wantParameters := []string{"startURL: Text", "itemsKey?: Text", "nextKey?: Text", "maxPages?: Number", "maxItems?: Number", "headers?: Map<Text, AnyContent>", "mode?: Text", "queryKey?: Text", "itemKey?: Text", "itemType?: Text"}
	want := "paginate(" + strings.Join(wantParameters, ", ") + ") [{ input1: Map<Text, AnyContent> in <#body#> }] -> List<Map<Text, AnyContent>>"
	actual := svc.SignatureHelp(uri, line, column)
	if actual == nil || actual.Label != want || actual.ActiveParameter != 0 || !reflect.DeepEqual(actual.Parameters, wantParameters) {
		t.Fatalf("canonical block and ordinary parameters differ: %+v want %q", actual, want)
	}
	found := false
	for _, item := range svc.Complete(uri, line, column) {
		if item.Label == "paginate" && item.Kind == CompletionKindFunction {
			found = true
			if item.Detail != "action paginate(...) [{ input1: Map<Text, AnyContent> in <#body#> }] -> List<Map<Text, AnyContent>>" ||
				item.InsertText != "paginate(\"https://example.invalid/pages/one.json\")" {
				t.Fatalf("typed display changed the optional-body insertion: %+v", item)
			}
		}
	}
	if !found {
		t.Fatal("canonical paginate completion missing")
	}

	t.Run("authored_function_owns_its_signature", func(t *testing.T) {
		code, line, column := p15EditorCursor(t, "function paginate(value: Text) -> Text { return value }\npaginate(\"x|y\")")
		svc := NewService(nil)
		svc.OpenDocument(uri, 1, code)
		p15E03Healthy(t, svc, uri)
		got := svc.SignatureHelp(uri, line, column)
		if got == nil || got.Label != "function paginate(value: Text) -> Text" || !reflect.DeepEqual(got.Parameters, []string{"value: Text"}) {
			t.Fatalf("native metadata donated to authored function: %+v", got)
		}
		for _, item := range svc.Complete(uri, line, column) {
			if item.Label == "paginate" && item.Kind == CompletionKindFunction && (item.Detail != "function paginate(...)" || item.InsertText != "") {
				t.Fatalf("canonical block replaced authored function completion: %+v", item)
			}
		}
	})
	t.Run("ordinary_action_unchanged", func(t *testing.T) {
		code, line, column := p15EditorCursor(t, "round(2|)")
		svc := NewService(nil)
		svc.OpenDocument(uri, 1, code)
		p15E03Healthy(t, svc, uri)
		got := svc.SignatureHelp(uri, line, column)
		if got == nil || strings.Contains(got.Label, "<#body#>") || !strings.HasPrefix(got.Label, "round(") || !strings.HasSuffix(got.Label, ") -> Number") {
			t.Fatalf("ordinary action acquired a block: %+v", got)
		}
	})
}

func TestP15E01ScopedBlockDisplayUsesMetadata(t *testing.T) {
	for _, tc := range []struct {
		name   string
		action *schema.ActionSchema
		want   string
	}{
		{"nil", nil, ""},
		{"ordinary_metadata_is_not_a_block", &schema.ActionSchema{BlockSignature: &schema.ScopedBlockSignature{Inputs: []schema.ScopedBlockInput{{TypeName: "Text"}}}}, ""},
		{"required_zero", &schema.ActionSchema{ScopedBlock: true, BlockSignature: &schema.ScopedBlockSignature{}}, " { <#body#> }"},
		{"optional_zero", &schema.ActionSchema{ScopedBlock: true, ScopedBlockOptional: true, BlockSignature: &schema.ScopedBlockSignature{}}, " [{ <#body#> }]"},
		{"ordered_types", &schema.ActionSchema{ScopedBlock: true, BlockSignature: &schema.ScopedBlockSignature{Inputs: []schema.ScopedBlockInput{{TypeName: "Text"}, {TypeName: "List<Number>"}}}}, " { input1: Text, input2: List<Number> in <#body#> }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := scopedBlockDisplaySuffix(tc.action); got != tc.want {
				t.Fatalf("metadata display %q, want %q", got, tc.want)
			}
		})
	}
	for _, name := range []string{"measure", "cache"} {
		action, found := schema.DefaultRegistry().LookupAction(name)
		if !found || scopedBlockDisplaySuffix(action) != " { <#body#> }" {
			t.Fatalf("existing zero-input %s contract changed: %+v", name, action)
		}
	}
}
