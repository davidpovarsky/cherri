package service

import (
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestFinalEnumMemberRenameCurrentCapability(t *testing.T) {
	const uri = "file:///final-enum-member-capability.cherri"
	const text = "enum Delivery{Pending=\"wire-pending\",Ready=\"wire-ready\"}\nlet first:Delivery=.Ready\nlet second=Delivery.Ready\n"
	s := NewService(nil)
	s.OpenDocument(uri, 6, text)
	query := finalEditorQuery(t, "renameCapability", uri, 6, text, strings.LastIndex(text, "Ready")+1, "")
	result, err := s.EditorRequestUTF16(query)
	if err != nil || result.Symbol == nil || result.Symbol.Kind != "enumMember" || result.Symbol.Name != "Ready" || result.Symbol.Declaration == nil {
		t.Fatalf("baseline did not authenticate the original enum member: %+v %v", result, err)
	}
	finalEditorRecord(t, "original-capability", map[string]any{"request": query, "response": result, "targetAuthenticated": true, "expectedRenameMethod": "renameEnumMember"})
	if result.Symbol.RenameMethod != "renameEnumMember" {
		t.Errorf("authenticated enum member has no safe rename operation: got %q, want renameEnumMember", result.Symbol.RenameMethod)
	}
}

func finalEnumMemberPositive(t *testing.T, marked, newName, expected string, count int) {
	t.Helper()
	source, line, column := nextTypeRenameCursor(t, marked)
	const uri = "file:///final-enum-member-positive.cherri"
	s := NewService(nil)
	s.OpenDocument(uri, 12, source)
	nextTypeRenameHealthy(t, s, uri)
	original := s.documents[uri]
	updated, edits, err := s.RenameEnumMember(uri, 12, line, column, newName)
	finalEditorRecord(t, "proposal", map[string]any{"source": source, "line": line, "column": column,
		"newName": newName, "expected": expected, "updated": updated, "edits": edits, "error": finalEditorError(err)})
	if err != nil || updated != expected || len(edits) != count {
		t.Fatalf("original enum member rename: error=%v\nactual=%q\nwant=%q\nedits=%+v", err, updated, expected, edits)
	}
	reconstructed := source
	for i := len(edits) - 1; i >= 0; i-- {
		edit := edits[i]
		if err := p15EditorSpanError(source, uri, edit.Span); err != nil {
			t.Fatal(err)
		}
		if i > 0 && edits[i-1].Span.End.ByteOffset > edit.Span.Start.ByteOffset {
			t.Fatal("overlapping edits")
		}
		reconstructed = reconstructed[:edit.Span.Start.ByteOffset] + edit.NewText + reconstructed[edit.Span.End.ByteOffset:]
	}
	if reconstructed != expected || s.documents[uri] != original || original.File.Content != source || original.Version != 12 {
		t.Fatal("rename did not preserve the source snapshot and exact proposal")
	}
	before, after := nextTypeRenameWorkflow(t, source), nextTypeRenameWorkflow(t, updated)
	finalEditorRecord(t, "complete-native-workflows", map[string]any{"before": before, "after": after})
	if !reflect.DeepEqual(before, after) {
		t.Fatal("complete original NativeWorkflow changed after member rename")
	}
}

func TestFinalEnumMemberRenamePreservesNativeSemantics(t *testing.T) {
	for _, tc := range []struct {
		name, marked, newName, expected string
		count                           int
	}{
		{"explicit_declaration", "enum Mode{Re§ady=\"wire-ready\",Done=\"done\"}\nlet a:Mode=.Ready\nlet b=Mode.Ready\ntext(a)\n", "Available",
			"enum Mode{Available=\"wire-ready\",Done=\"done\"}\nlet a:Mode=.Available\nlet b=Mode.Available\ntext(a)\n", 3},
		{"implicit_value", "enum Mode{Ready,Done}\nlet a:Mode=.Ready\nlet b=Mode.Re§ady\ntext(b)\n", "Available",
			"enum Mode{Available=\"Ready\",Done}\nlet a:Mode=.Available\nlet b=Mode.Available\ntext(b)\n", 3},
		{"explicit_trivia_and_literal", "enum Mode{Re§ady /*keep*/ = \"Ready\",Done=\"done\"}\nlet a=Mode.Ready\ntext(\"Ready Mode.Ready\")\n// Ready\n", "Available",
			"enum Mode{Available /*keep*/ = \"Ready\",Done=\"done\"}\nlet a=Mode.Available\ntext(\"Ready Mode.Ready\")\n// Ready\n", 2},
		{"implicit_trivia", "enum Mode{Re§ady /*keep*/,Done}\nlet a:Mode=.Ready\n", "Available",
			"enum Mode{Available=\"Ready\" /*keep*/,Done}\nlet a:Mode=.Available\n", 2},
		{"function_default_argument_alias", "enum Mode{Ready=\"wire\",Done=\"done\"}\ntype Choice=Mode\nfunction pick(value:Mode=.Re§ady)->Text{return value}\nlet first:Choice=pick(.Ready)\nlet second:Choice=Mode.Ready\ntext(first)\n", "Available",
			"enum Mode{Available=\"wire\",Done=\"done\"}\ntype Choice=Mode\nfunction pick(value:Mode=.Available)->Text{return value}\nlet first:Choice=pick(.Available)\nlet second:Choice=Mode.Available\ntext(first)\n", 4},
		{"typed_list", "enum Mode{Ready=\"wire\",Done=\"done\"}\nlet batch:List<Mode>=[Mode.Re§ady,Mode.Ready]\n", "Available",
			"enum Mode{Available=\"wire\",Done=\"done\"}\nlet batch:List<Mode>=[Mode.Available,Mode.Available]\n", 3},
		{"other_domain_and_value", "enum Mode{Re§ady=\"same\",Done=\"done\"}\nenum Other{Ready=\"same\"}\nlet Ready=\"literal\"\nlet first:Mode=.Ready\nlet second:Other=.Ready\nlet third=Other.Ready\ntext(Ready)\n", "Available",
			"enum Mode{Available=\"same\",Done=\"done\"}\nenum Other{Ready=\"same\"}\nlet Ready=\"literal\"\nlet first:Mode=.Available\nlet second:Other=.Ready\nlet third=Other.Ready\ntext(Ready)\n", 2},
		{"hebrew_crlf", "// 😀 שלום\r\nenum מצב{מו§כן,סיום=\"done\"}\r\nlet first:מצב=.מוכן\r\nlet second=מצב.מוכן\r\ntext(first)\r\n", "זמין",
			"// 😀 שלום\r\nenum מצב{זמין=\"מוכן\",סיום=\"done\"}\r\nlet first:מצב=.זמין\r\nlet second=מצב.זמין\r\ntext(first)\r\n", 3},
		{"no_op", "enum Mode{Re§ady}\nlet a=Mode.Ready\n", "Ready",
			"enum Mode{Ready}\nlet a=Mode.Ready\n", 0},
	} {
		t.Run(tc.name, func(t *testing.T) { finalEnumMemberPositive(t, tc.marked, tc.newName, tc.expected, tc.count) })
	}
}

func TestFinalEnumMemberRenameRefusalsAreAtomic(t *testing.T) {
	const text = "enum Mode{Ready=\"wire\",Done=\"done\"}\nlet Ready=\"literal Ready\"\nlet a=Mode.Ready\n// Ready\n"
	for _, tc := range []struct {
		name, newName, needle string
		inside                int
	}{
		{"collision", "Done", "Mode.Ready", 6},
		{"empty", "", "Mode.Ready", 6},
		{"keyword", "let", "Mode.Ready", 6},
		{"contextual_keyword", "copy", "Mode.Ready", 6},
		{"space", "Not Ready", "Mode.Ready", 6},
		{"leading_digit", "9Ready", "Mode.Ready", 6},
		{"enum_name", "Available", "enum Mode", 6},
		{"value_binding", "Available", "let Ready", 6},
		{"literal", "Available", "literal Ready", 9},
		{"comment", "Available", "// Ready", 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const uri = "file:///final-member-negative.cherri"
			s := NewService(nil)
			s.OpenDocument(uri, 5, text)
			nextTypeRenameHealthy(t, s, uri)
			original := s.documents[uri]
			q := finalEditorQuery(t, "renameEnumMember", uri, 5, text, strings.Index(text, tc.needle)+tc.inside, tc.newName)
			result, err := s.EditorRequestUTF16(q)
			finalEditorRecord(t, "refusal", map[string]any{"request": q, "result": result, "error": finalEditorError(err)})
			if err == nil || len(result.DocumentEdits) != 0 || len(result.Documents) != 0 || s.documents[uri] != original || original.File.Content != text {
				t.Fatal("refused member rename produced an edit or mutated a document", result, err)
			}
		})
	}
	for _, text := range []string{"enum Mode{Ready,Ready}\nlet a=Mode.Ready\n", "enum Mode{Ready}\nlet a=Mode.Missing\n"} {
		t.Run("invalid_analysis_"+editorSourceHash(text)[:8], func(t *testing.T) {
			const uri = "file:///final-member-invalid.cherri"
			s := NewService(nil)
			s.OpenDocument(uri, 1, text)
			q := finalEditorQuery(t, "renameEnumMember", uri, 1, text, strings.Index(text, "Ready")+1, "Available")
			result, err := s.EditorRequestUTF16(q)
			finalEditorRecord(t, "refusal", map[string]any{"request": q, "result": result, "error": finalEditorError(err)})
			if err == nil || len(result.DocumentEdits) != 0 {
				t.Fatal("invalid analysis accepted", result, err)
			}
		})
	}
}

func TestFinalEnumMemberRenameSnapshotAndImportAuthority(t *testing.T) {
	const text = "// 😀\nenum Mode{Ready}\nlet a=Mode.Ready\n"
	const uri = "file:///final-member-snapshot.cherri"
	for _, scenario := range []string{"stale_version", "same_version_different_bytes", "closed", "split_surrogate", "unopened_uri"} {
		t.Run(scenario, func(t *testing.T) {
			s := NewService(nil)
			s.OpenDocument(uri, 7, text)
			q := finalEditorQuery(t, "renameEnumMember", uri, 7, text, strings.LastIndex(text, "Ready")+1, "Available")
			switch scenario {
			case "stale_version":
				q.Version = 6
			case "same_version_different_bytes":
				s.OpenDocument(uri, 7, strings.Replace(text, "Ready", "Done", -1))
			case "closed":
				s.CloseDocument(uri)
			case "split_surrogate":
				q.Line = 0
				q.Character = 4
			case "unopened_uri":
				q.URI = "file:///another-owner.cherri"
			}
			result, err := s.EditorRequestUTF16(q)
			finalEditorRecord(t, "refusal", map[string]any{"request": q, "result": result, "error": finalEditorError(err)})
			if err == nil || len(result.DocumentEdits) != 0 || len(result.Documents) != 0 {
				t.Fatal("stale/unauthorized proposal", result, err)
			}
		})
	}
	t.Run("imported_declaration_readonly", func(t *testing.T) {
		dir := t.TempDir()
		const library = "enum Mode{Ready=\"wire\"}\n"
		path := filepath.Join(dir, "lib.cherri")
		if err := os.WriteFile(path, []byte(library), 0600); err != nil {
			t.Fatal(err)
		}
		uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
		target := (&url.URL{Scheme: "file", Path: path}).String()
		const entry = "import \"./lib.cherri\" as kit\nlet a=kit.Mode.Ready\n"
		s := NewService(nil)
		s.OpenDocument(target, 8, library)
		s.OpenDocument(uri, 4, entry)
		q := finalEditorQuery(t, "renameCapability", uri, 4, entry, strings.LastIndex(entry, "Ready")+1, "")
		capability, err := s.EditorRequestUTF16(q)
		if err != nil || capability.Symbol == nil || capability.Symbol.Kind != "enumMember" || capability.Symbol.RenameMethod != "" ||
			capability.Symbol.Declaration == nil || capability.Symbol.Declaration.URI != target {
			t.Fatal("import identity lost", capability, err)
		}
		q.Method = "renameEnumMember"
		q.NewName = "Available"
		result, err := s.EditorRequestUTF16(q)
		finalEditorRecord(t, "import-refusal", map[string]any{"entry": entry, "dependency": library, "capability": capability, "result": result, "error": finalEditorError(err)})
		if err == nil || len(result.DocumentEdits) != 0 || s.documents[target].File.Content != library || s.documents[uri].File.Content != entry {
			t.Fatal("foreign declaration edited", result, err)
		}
	})
}

func TestFinalEnumMemberRenameVersionedEditorProposal(t *testing.T) {
	const uri = "file:///final-member-editor.cherri"
	const text = "// 😀 שלום\r\nenum Mode{Ready,Done=\"done\"}\r\nlet a:Mode=.Ready\r\n"
	const expected = "// 😀 שלום\r\nenum Mode{Available=\"Ready\",Done=\"done\"}\r\nlet a:Mode=.Available\r\n"
	s := NewService(nil)
	s.OpenDocument(uri, 21, text)
	q := finalEditorQuery(t, "renameEnumMember", uri, 21, text, strings.LastIndex(text, "Ready")+1, "Available")
	r, err := s.EditorRequestUTF16(q)
	finalEditorRecord(t, "versioned-proposal", map[string]any{"request": q, "result": r, "error": finalEditorError(err)})
	if err != nil || len(r.DocumentEdits) != 1 || len(r.Documents) != 1 {
		t.Fatal("versioned proposal absent", r, err)
	}
	edit := r.DocumentEdits[0]
	if edit.URI != uri || edit.Version != 21 || edit.SourceSHA256 != editorSourceHash(text) || edit.SHA256 != editorSourceHash(expected) ||
		edit.Source != expected || len(edit.Edits) != 2 || edit.Edits[0].NewText != "Available=\"Ready\"" || edit.Edits[1].NewText != "Available" {
		t.Fatal("source identity or original heterogeneous edits lost", edit)
	}
	if r.Documents[0].Text != text || s.documents[uri].File.Content != text {
		t.Fatal("proposal mutated open source")
	}
}

func TestFinalEnumMemberRenameAuthorizedImportClosure(t *testing.T) {
	dir := t.TempDir()
	const library = "enum Mode{Ready=\"foreign-wire\"}\n"
	path := filepath.Join(dir, "lib.cherri")
	if err := os.WriteFile(path, []byte(library), 0600); err != nil {
		t.Fatal(err)
	}
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	target := (&url.URL{Scheme: "file", Path: path}).String()
	const text = "import \"./lib.cherri\" as kit\nenum Mode{Ready=\"local-wire\"}\nlet first=Mode.Ready\nlet other=kit.Mode.Ready\n"
	const expected = "import \"./lib.cherri\" as kit\nenum Mode{Available=\"local-wire\"}\nlet first=Mode.Available\nlet other=kit.Mode.Ready\n"
	s := NewService(nil)
	s.OpenDocument(target, 8, library)
	s.OpenDocument(uri, 4, text)
	query := finalEditorQuery(t, "renameEnumMember", uri, 4, text, strings.Index(text, "Mode.Ready")+6, "Available")
	result, err := s.EditorRequestUTF16(query)
	finalEditorRecord(t, "authorized-closure", map[string]any{"request": query, "entry": text, "dependency": library, "expected": expected, "result": result, "error": finalEditorError(err)})
	if err != nil || len(result.DocumentEdits) != 1 || result.DocumentEdits[0].Source != expected || len(result.DocumentEdits[0].Edits) != 2 || len(result.Documents) != 2 {
		t.Fatal("original authorized closure not preserved", result, err)
	}
	for _, doc := range result.Documents {
		if doc.URI == target {
			if doc.Text != library || doc.Version == nil || *doc.Version != 8 {
				t.Fatal("foreign snapshot identity changed", doc)
			}
		} else if doc.URI != uri || doc.Text != text {
			t.Fatal("unrelated document in proposal", doc)
		}
	}
	if s.documents[target].File.Content != library || s.documents[uri].File.Content != text {
		t.Fatal("proposal mutated a source")
	}
}
