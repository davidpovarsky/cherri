package service

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"unicode/utf16"
)

func finalEditorQuery(t *testing.T, method, uri string, version int, text string, offset int, name string) EditorRequest {
	t.Helper()
	if offset < 0 || offset > len(text) {
		t.Fatal("invalid fixture offset")
	}
	prefix := text[:offset]
	return EditorRequest{Method: method, URI: uri, Version: version, SHA256: editorSourceHash(text),
		Line: strings.Count(prefix, "\n"), Character: len(utf16.Encode([]rune(prefix[strings.LastIndex(prefix, "\n")+1:]))), NewName: name}
}

func finalEditorRecord(t *testing.T, name string, value any) {
	t.Helper()
	root := os.Getenv("CHERRI_FINAL_EDITOR_CONTEXT_EVIDENCE")
	if root == "" {
		return
	}
	dir := filepath.Join(root, strings.ReplaceAll(t.Name(), "/", "__"))
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, name+".json"), append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestFinalEditorRequestExactSnapshotGuards(t *testing.T) {
	const uri = "file:///final-snapshot.cherri"
	const text = "/* 😀 שָׁלוֹם */ let value=\"first\"\r\nlet result=value\r\n"
	s := NewService(nil)
	s.OpenDocument(uri, 7, text)
	q := finalEditorQuery(t, "definition", uri, 7, text, strings.LastIndex(text, "value")+2, "")
	got, err := s.EditorRequestUTF16(q)
	if err != nil || got.Definition == nil || got.Definition.URI != uri || len(got.Documents) != 1 ||
		got.Documents[0].Text != text || got.Documents[0].Version == nil || *got.Documents[0].Version != 7 {
		t.Fatalf("exact snapshot missing: %+v %v", got, err)
	}
	if !reflect.DeepEqual(got.Definition, s.DefinitionLocation(uri, 2, strings.Index("let result=value", "value")+3)) {
		t.Fatal("versioned route changed original definition behavior")
	}
	finalEditorRecord(t, "accepted", got)
	cases := map[string]EditorRequest{}
	bad := q
	bad.Version--
	cases["stale_version"] = bad
	bad = q
	bad.URI = "file:///another-owner.cherri"
	cases["unopened_uri"] = bad
	bad = q
	bad.SHA256 = strings.Repeat("0", 64)
	cases["wrong_hash"] = bad
	bad = q
	bad.Line = -1
	cases["negative_line"] = bad
	bad = q
	bad.Character = -1
	cases["negative_character"] = bad
	bad = q
	bad.Line = 40
	cases["clamped_line"] = bad
	bad = q
	bad.Character = 400
	cases["clamped_character"] = bad
	bad = q
	bad.Line = 0
	bad.Character = 4
	cases["split_surrogate"] = bad
	for name, request := range cases {
		t.Run(name, func(t *testing.T) {
			r, e := s.EditorRequestUTF16(request)
			finalEditorRecord(t, "refusal", map[string]any{"request": request, "result": r, "error": finalEditorError(e)})
			if e == nil || len(r.Documents) != 0 || len(r.DocumentEdits) != 0 {
				t.Fatalf("unsafe request accepted: %+v %v", r, e)
			}
		})
	}
	got.Documents[0].Text = "mutated response"
	*got.Documents[0].Version = 999
	current, err := s.EditorRequestUTF16(q)
	if err != nil || current.Documents[0].Text != text || *current.Documents[0].Version != 7 {
		t.Fatal("response aliases active service")
	}
	replacement := strings.Replace(text, "first", "other", 1)
	s.OpenDocument(uri, 7, replacement)
	if _, err = s.EditorRequestUTF16(q); err == nil {
		t.Fatal("equal-version replacement accepted earlier hash")
	}
	q = finalEditorQuery(t, "definition", uri, 7, replacement, strings.LastIndex(replacement, "value")+1, "")
	if _, err = s.EditorRequestUTF16(q); err != nil {
		t.Fatal(err)
	}
	other := "file:///other-window.cherri"
	s.OpenDocument(other, 7, "let item=\"separate\"\nlet result=item\n")
	mismatched := q
	mismatched.URI = other
	if _, err = s.EditorRequestUTF16(mismatched); err == nil {
		t.Fatal("another window adopted caller bytes")
	}
	s.CloseDocument(uri)
	if _, err = s.EditorRequestUTF16(q); err == nil {
		t.Fatal("closed source remained queryable")
	}
	otherQuery := finalEditorQuery(t, "definition", other, 7, s.documents[other].File.Content, strings.LastIndex(s.documents[other].File.Content, "item"), "")
	if _, err = s.EditorRequestUTF16(otherQuery); err != nil {
		t.Fatal("closing one window cleared another", err)
	}
}

func finalEditorError(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestFinalEditorRequestConcurrentSourceIsolation(t *testing.T) {
	const uri = "file:///concurrent-context.cherri"
	const a = "let item=\"first\"\nlet copy=item\n"
	const b = "let item=\"other\"\nlet copy=item\n"
	s := NewService(nil)
	s.OpenDocument(uri, 9, a)
	q := finalEditorQuery(t, "hover", uri, 9, a, strings.LastIndex(a, "item")+1, "")
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 30; i++ {
			s.OpenDocument(uri, 9, b)
			s.OpenDocument(uri, 9, a)
		}
	}()
	accepted := 0
	for i := 0; i < 40; i++ {
		r, err := s.EditorRequestUTF16(q)
		if err != nil {
			continue
		}
		accepted++
		if r.Hover == nil || r.SHA256 != editorSourceHash(a) || len(r.Documents) != 1 || r.Documents[0].Text != a ||
			r.Documents[0].SHA256 != editorSourceHash(a) {
			t.Fatalf("mixed concurrent snapshots: %+v", r)
		}
	}
	wg.Wait()
	s.OpenDocument(uri, 9, a)
	r, err := s.EditorRequestUTF16(q)
	if err != nil || r.Documents[0].Text != a {
		t.Fatal(err)
	}
	finalEditorRecord(t, "concurrency", map[string]any{"concurrentAccepted": accepted, "writerUpdates": 60, "readerQueries": 40, "final": r, "raceDetectorClaimed": false})
}

func TestFinalEditorRequestAuthorizedImportsAndInvalidation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "library.cherri")
	const library = "// defining source\nfunction echo(value:Text,count:Number=1)->Text{return value}\nfunction extra(value:Text)->Text{return value}\n"
	if err := os.WriteFile(path, []byte(library), 0600); err != nil {
		t.Fatal(err)
	}
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	dep := (&url.URL{Scheme: "file", Path: path}).String()
	const source = "import \"./library.cherri\" as kit\nlet result=kit.echo(\"שלום\",count:2)\n"
	s := NewService(nil)
	s.OpenDocument(uri, 5, source)
	q := finalEditorQuery(t, "definition", uri, 5, source, strings.Index(source, "echo")+1, "")
	r, err := s.EditorRequestUTF16(q)
	if err != nil || r.Definition == nil || r.Definition.URI != dep || len(r.Documents) != 2 {
		t.Fatalf("authorized destination lost: %+v %v", r, err)
	}
	if r.Definition.Span.Start.Line != 2 {
		t.Fatal("wrong defining line")
	}
	overlay := "// shifted 👩‍💻\n" + library
	s.OpenDocument(dep, 12, overlay)
	r, err = s.EditorRequestUTF16(q)
	if err != nil || r.Definition == nil || r.Definition.Span.Start.Line != 3 {
		t.Fatalf("stale overlay: %+v %v", r, err)
	}
	found := false
	for _, doc := range r.Documents {
		if doc.URI == dep {
			found = true
			if doc.Text != overlay || doc.Version == nil || *doc.Version != 12 {
				t.Fatal("overlay snapshot unbound")
			}
		}
	}
	if !found {
		t.Fatal("missing dependency snapshot")
	}
	finalEditorRecord(t, "authorized-overlay", r)
	capQuery := q
	capQuery.Method = "renameCapability"
	cap, err := s.EditorRequestUTF16(capQuery)
	if err != nil || cap.Symbol == nil || cap.Symbol.Kind != "function" || cap.Symbol.RenameMethod != "" || cap.Symbol.Declaration.URI != dep {
		t.Fatalf("foreign rename capability: %+v %v", cap, err)
	}
	foreign := q
	foreign.Method = "rename"
	foreign.NewName = "changed"
	if r, err = s.EditorRequestUTF16(foreign); err == nil || len(r.DocumentEdits) != 0 {
		t.Fatal("silently renamed another document")
	}
	s.CloseDocument(dep)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if r, err = s.EditorRequestUTF16(q); err == nil || len(r.Documents) != 0 {
		t.Fatal("deleted dependency reused cached authority")
	}
	if err := os.WriteFile(path, []byte(library), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = s.EditorRequestUTF16(q); err != nil {
		t.Fatal("restored authorized dependency rejected", err)
	}

	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "outside.cherri")
	if err := os.WriteFile(outsideFile, []byte(library), 0600); err != nil {
		t.Fatal(err)
	}
	outsideURI := (&url.URL{Scheme: "file", Path: outsideFile}).String()
	s.OpenDocument(outsideURI, 20, library)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideFile, path); err != nil {
		t.Fatal(err)
	}
	if r, err = s.EditorRequestUTF16(q); err == nil || len(r.Documents) != 0 {
		t.Fatal("outside overlay or symlink widened the root")
	}
	finalEditorRecord(t, "scope-refusal", map[string]any{"error": finalEditorError(err), "outsideOverlayVersion": 20})
}

func TestFinalEditorRequestOriginalCapabilitiesAndRename(t *testing.T) {
	const source = "type Label=Text\nenum Mode { Ready=\"ready\", Done=\"done\" }\nfunction echo(value:Label)->Label{return value}\nlet original:Label=\"original\"\nlet state:Mode=.Ready\nlet result=echo(original)\n// original Label Ready\n"
	cases := []struct {
		name, needle, method, newName, kind string
		last                                bool
	}{
		{"local", "original", "rename", "changed", "variable", false},
		{"function", "echo", "rename", "renamed", "function", false},
		{"parameter", "value", "rename", "input", "parameter", false},
		{"type", "Label", "renameTypeSymbol", "Caption", "type", false},
		{"enum", "Mode", "renameTypeSymbol", "State", "enum", false},
		{"enum_member", "Ready", "renameEnumMember", "Available", "enumMember", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			uri := "file:///kind-" + tc.name + ".cherri"
			s := NewService(nil)
			s.OpenDocument(uri, 3, source)
			offset := strings.Index(source, tc.needle)
			q := finalEditorQuery(t, "renameCapability", uri, 3, source, offset+1, "")
			cap, err := s.EditorRequestUTF16(q)
			if err != nil || cap.Symbol == nil || cap.Symbol.Kind != tc.kind || cap.Symbol.RenameMethod != tc.method {
				t.Fatalf("wrong original capability: %+v %v", cap, err)
			}
			finalEditorRecord(t, "capability", cap)
			if tc.method == "" {
				return
			}
			q.Method, q.NewName = tc.method, tc.newName
			result, err := s.EditorRequestUTF16(q)
			if err != nil || len(result.DocumentEdits) != 1 {
				t.Fatalf("versioned original rename rejected: %+v %v", result, err)
			}
			edit := result.DocumentEdits[0]
			if edit.URI != uri || edit.Version != 3 || edit.SourceSHA256 != editorSourceHash(source) || edit.SHA256 != editorSourceHash(edit.Source) || len(edit.Edits) < 2 {
				t.Fatal("unbound document edit")
			}
			if !strings.Contains(edit.Source, "// original Label Ready\n") || !strings.Contains(edit.Source, "\"original\"") {
				t.Fatal("rename changed comment/literal")
			}
			if s.documents[uri].File.Content != source || s.documents[uri].Version != 3 {
				t.Fatal("proposal mutated active document")
			}
			var expected string
			var expectedEdits []TextEdit
			switch tc.method {
			case "rename":
				expected, expectedEdits, err = s.Rename(uri, finalEditorOffsetLine(source, offset), finalEditorOffsetColumn(source, offset)+1, tc.newName)
			case "renameTypeSymbol":
				expected, expectedEdits, err = s.RenameTypeSymbol(uri, 3, finalEditorOffsetLine(source, offset), finalEditorOffsetColumn(source, offset)+1, tc.newName)
			case "renameEnumMember":
				expected, expectedEdits, err = s.RenameEnumMember(uri, 3, finalEditorOffsetLine(source, offset), finalEditorOffsetColumn(source, offset)+1, tc.newName)
			}
			if err != nil || expected != edit.Source || !reflect.DeepEqual(expectedEdits, edit.Edits) {
				t.Fatalf("existing operation changed: %v", err)
			}
			finalEditorRecord(t, "edit", result)
		})
	}
}

func finalEditorOffsetLine(text string, offset int) int {
	return strings.Count(text[:offset], "\n") + 1
}
func finalEditorOffsetColumn(text string, offset int) int {
	return len([]rune(text[strings.LastIndex(text[:offset], "\n")+1:offset])) + 1
}

func TestFinalEditorRequestModuleAliasEditAndIncompleteCompletion(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		name := "implicit"
		if explicit {
			name = "explicit"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			library := "function echo(value:Text)->Text{return value}\n"
			if err := os.WriteFile(filepath.Join(dir, "lib.cherri"), []byte(library), 0600); err != nil {
				t.Fatal(err)
			}
			uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
			prefix := "import \"./lib.cherri\""
			alias := "lib"
			if explicit {
				prefix += " as kit"
				alias = "kit"
			}
			source := prefix + "\nlet result=" + alias + ".echo(\"x\")\n"
			s := NewService(nil)
			s.OpenDocument(uri, 8, source)
			q := finalEditorQuery(t, "renameCapability", uri, 8, source, strings.LastIndex(source, alias+".echo")+1, "")
			cap, err := s.EditorRequestUTF16(q)
			if err != nil || cap.Symbol == nil || cap.Symbol.RenameMethod != "renameModuleAlias" {
				t.Fatalf("alias capability: %+v %v", cap, err)
			}
			q.Method, q.NewName = "renameModuleAlias", "tools"
			edit, err := s.EditorRequestUTF16(q)
			want := "import \"./lib.cherri\" as tools\nlet result=tools.echo(\"x\")\n"
			if err != nil || len(edit.DocumentEdits) != 1 || edit.DocumentEdits[0].Source != want {
				t.Fatalf("exact alias edit: %+v %v", edit, err)
			}
			if s.documents[uri].File.Content != source {
				t.Fatal("alias proposal mutated source")
			}
			finalEditorRecord(t, "alias-proposal", edit)
			incomplete := prefix + "\n" + alias + ".ec"
			s.OpenDocument(uri, 9, incomplete)
			query := finalEditorQuery(t, "completion", uri, 9, incomplete, len(incomplete), "")
			got, err := s.EditorRequestUTF16(query)
			if err != nil || len(got.Completion) != 1 || got.Completion[0].Label != "echo" || got.Completion[0].TextEdit == nil {
				t.Fatalf("recovered original completion lost: %+v %v", got, err)
			}
			finalEditorRecord(t, "incomplete-completion", got)
		})
	}
}

func TestFinalEditorRequestImportedTypeAndEnumDestinations(t *testing.T) {
	dir := t.TempDir()
	const library = "type Title=Text\nenum Status{Ready=\"wire\",Done=\"done\"}\n"
	path := filepath.Join(dir, "types.cherri")
	if err := os.WriteFile(path, []byte(library), 0600); err != nil {
		t.Fatal(err)
	}
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	target := (&url.URL{Scheme: "file", Path: path}).String()
	const text = "import \"./types.cherri\" as kit\nlet title:kit.Title=\"x\"\nlet state:kit.Status=kit.Status.Ready\n"
	s := NewService(nil)
	s.OpenDocument(uri, 11, text)
	for _, tc := range []struct{ name, needle, kind string }{
		{"type", "Title", "type"}, {"enum", "Status", "enum"}, {"enum_member", "Ready", "enumMember"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			offset := strings.Index(text, tc.needle) + 1
			query := finalEditorQuery(t, "definition", uri, 11, text, offset, "")
			definition, err := s.EditorRequestUTF16(query)
			if err != nil || definition.Definition == nil || definition.Definition.URI != target {
				t.Fatalf("imported destination missing: %+v %v", definition, err)
			}
			span := definition.Definition.Span
			if library[span.Start.ByteOffset:span.End.ByteOffset] != tc.needle {
				t.Fatal("definition did not select original declaration spelling")
			}
			query.Method = "renameCapability"
			capability, err := s.EditorRequestUTF16(query)
			if err != nil || capability.Symbol == nil || capability.Symbol.Kind != tc.kind || capability.Symbol.Name != tc.needle ||
				capability.Symbol.RenameMethod != "" || capability.Symbol.Declaration == nil || capability.Symbol.Declaration.URI != target {
				t.Fatalf("imported symbol authority changed: %+v %v", capability, err)
			}
			query.Method, query.NewName = "renameTypeSymbol", "Changed"
			refusal, err := s.EditorRequestUTF16(query)
			if err == nil || len(refusal.DocumentEdits) != 0 || s.documents[uri].File.Content != text {
				t.Fatal("foreign type/enum member rename was silently applied")
			}
			finalEditorRecord(t, "bound-original", map[string]any{"definition": definition, "capability": capability, "renameRefusal": finalEditorError(err)})
		})
	}
}

func TestFinalEditorRequestImportedSourcePreservesDeclarationTokens(t *testing.T) {
	dir := t.TempDir()
	const library = "// defining source 😀\nfunction echo(value:Text,count:Number=1)->Text{return value}\nfunction extra(value:Text)->Text{return value}\n"
	const name = "context-library-af233cf2.cherri"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(library), 0600); err != nil {
		t.Fatal(err)
	}
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	const text = "import \"./context-library-af233cf2.cherri\" as kit\ntype Caption=Text\nlet original:Caption=\"שלום 😀\"\nlet answer=kit.echo(original,count:2)\nlet copy=original\n// original kit Caption\n"
	s := NewService(nil)
	s.OpenDocument(uri, 17, text)
	s.mu.Lock()
	index, err := s.referenceSnapshotLocked(uri, 17, text)
	if err != nil {
		s.mu.Unlock()
		t.Fatal(err)
	}
	var observations []map[string]any
	for _, doc := range index.sources {
		for _, local := range doc.scopes {
			span := local.declSpan
			spelling := "<invalid>"
			if span.Start.ByteOffset >= 0 && span.End.ByteOffset <= len(doc.File.Content) && span.Start.ByteOffset <= span.End.ByteOffset {
				spelling = doc.File.Content[span.Start.ByteOffset:span.End.ByteOffset]
			}
			observations = append(observations, map[string]any{"uri": doc.URI, "name": local.name, "spelling": spelling, "span": span, "fileID": doc.File.ID})
		}
		for _, ref := range doc.refs {
			span := ref.span
			spelling := "<invalid>"
			if span.Start.ByteOffset >= 0 && span.End.ByteOffset <= len(doc.File.Content) && span.Start.ByteOffset <= span.End.ByteOffset {
				spelling = doc.File.Content[span.Start.ByteOffset:span.End.ByteOffset]
			}
			if spelling != ref.name || span.Document != doc.File.ID {
				observations = append(observations, map[string]any{"referenceName": ref.name, "spelling": spelling, "span": span, "fileID": doc.File.ID})
			}
		}
	}
	err = index.build()
	s.mu.Unlock()
	finalEditorRecord(t, "original-token-observations", map[string]any{"observations": observations, "error": finalEditorError(err)})
	if err != nil {
		t.Fatalf("original token mapping rejected: %v; observations=%+v", err, observations)
	}
	q := finalEditorQuery(t, "renameCapability", uri, 17, text, strings.Index(text, "original")+1, "")
	result, err := s.EditorRequestUTF16(q)
	if err != nil || result.Symbol == nil || result.Symbol.Name != "original" || result.Symbol.RenameMethod != "rename" {
		t.Fatalf("original typed-local identity absent: %+v %v", result, err)
	}
}

func TestFinalEditorRequestContextualBindingNames(t *testing.T) {
	for _, binding := range []string{"let", "var"} {
		for _, name := range []string{"copy", "let", "var", "while", "in", "type"} {
			t.Run(binding+"_"+name, func(t *testing.T) {
				uri := "file:///contextual-" + binding + "-" + name + ".cherri"
				text := binding + " " + name + "=\"literal\"\n// " + name + "\n"
				s := NewService(nil)
				s.OpenDocument(uri, 4, text)
				offset := len(binding) + 1
				query := finalEditorQuery(t, "renameCapability", uri, 4, text, offset, "")
				capability, err := s.EditorRequestUTF16(query)
				if err != nil || capability.Symbol == nil || capability.Symbol.Name != name || capability.Symbol.Kind != "variable" ||
					capability.Symbol.RenameMethod != "rename" || capability.Symbol.Span.Start.ByteOffset != offset ||
					capability.Symbol.Span.End.ByteOffset != offset+len(name) {
					t.Fatalf("binding declaration token was not exact: %+v %v", capability, err)
				}
				query.Method, query.NewName = "rename", "renamed"
				edit, err := s.EditorRequestUTF16(query)
				want := binding + " renamed=\"literal\"\n// " + name + "\n"
				if err != nil || len(edit.DocumentEdits) != 1 || edit.DocumentEdits[0].Source != want || len(edit.DocumentEdits[0].Edits) != 1 {
					t.Fatalf("original contextual declaration rename changed grammar/trivia: %+v %v", edit, err)
				}
				finalEditorRecord(t, "original-contextual-binding", map[string]any{"capability": capability, "edit": edit})
			})
		}
	}
}
