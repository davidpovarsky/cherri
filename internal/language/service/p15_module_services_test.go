package service

import (
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const p15ModuleText = "// 🙂 שלום — defining source\nfunction echo(value: Text, count: Number = 1) -> Text { return value }\nfunction extra(value: Text) -> Text { return value }\n"

func p15ModuleFixture(t *testing.T, alias, marked string) (*Service, string, string, string, int, int) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "module café.cherri")
	if err := os.WriteFile(path, []byte(p15ModuleText), 0600); err != nil {
		t.Fatal(err)
	}
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	target := (&url.URL{Scheme: "file", Path: path}).String()
	code, line, column := p15EditorCursor(t, "import \"./module café.cherri\" as "+alias+"\n"+marked)
	svc := NewService(nil)
	svc.OpenDocument(uri, 1, code)
	return svc, uri, target, code, line, column
}

func TestP15ModuleServicesAuthoredHover(t *testing.T) {
	for _, alias := range []string{"kit", "Kit"} {
		t.Run(alias, func(t *testing.T) {
			svc, uri, _, code, line, column := p15ModuleFixture(t, alias, alias+".ec|ho(\"x\", count: 2)\n")
			p15E03Healthy(t, svc, uri)
			got := svc.Hover(uri, line, column)
			want := "function " + alias + ".echo(value: Text, count: Number) -> Text"
			start := strings.Index(code, alias+".echo") + len(alias) + 1
			if got == nil || !strings.Contains(got.Contents, want) || got.Span.Start.ByteOffset != start || got.Span.End.ByteOffset != start+4 {
				t.Fatalf("qualified authored function hover missing or wrong source ownership: got=%+v want=%q memberOffset=%d", got, want, start)
			}
			if err := p15EditorSpanError(code, uri, got.Span); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestP15ModuleServicesAuthoredSignature(t *testing.T) {
	for _, tc := range []struct {
		name, call string
		active     int
		complete   bool
	}{
		{"named", "kit.echo(count: 2|, value: \"x\")\n", 1, true},
		{"default", "kit.echo(\"x|\")\n", 0, true},
		{"incomplete", "kit.echo(count: |", 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc, uri, _, _, line, column := p15ModuleFixture(t, "kit", tc.call)
			if tc.complete {
				p15E03Healthy(t, svc, uri)
			}
			got := svc.SignatureHelp(uri, line, column)
			if got == nil || got.Label != "function kit.echo(value: Text, count: Number) -> Text" ||
				!reflect.DeepEqual(got.Parameters, []string{"value: Text", "count: Number"}) || got.ActiveParameter != tc.active {
				t.Fatalf("qualified signature must use defining-file annotations and named/default parameter ownership: %+v", got)
			}
		})
	}
}

func TestP15ModuleServicesAuthoredCompletion(t *testing.T) {
	for _, suffix := range []string{"kit.|", "kit.ec|"} {
		t.Run(suffix, func(t *testing.T) {
			svc, uri, _, code, line, column := p15ModuleFixture(t, "kit", suffix)
			items := svc.Complete(uri, line, column)
			if len(items) != 2 {
				t.Fatalf("expected exactly two direct module functions, got %d unrelated/missing entries", len(items))
			}
			var labels []string
			for _, item := range items {
				labels = append(labels, item.Label)
				if item.Kind != CompletionKindFunction || item.TextEdit == nil ||
					item.TextEdit.Span.Start.ByteOffset != strings.LastIndex(code, "kit.")+4 ||
					item.TextEdit.Span.End.ByteOffset != len(code) || item.TextEdit.NewText != item.Label {
					t.Errorf("module completion does not preserve authored alias or exact edit: %+v", item)
				}
			}
			if !reflect.DeepEqual(labels, []string{"echo", "extra"}) {
				t.Fatalf("direct imported callable members absent or unrelated namespace leaked: %v", labels)
			}
		})
	}
}
