package service

import (
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/types"
)

func TestP15ModuleServicesCacheRechecksSameSizeAndMtime(t *testing.T) {
	svc, uri, target, _, line, col := p15ModuleFixture(t, "kit", "kit.ec|ho(\"x\")")
	if got := svc.Hover(uri, line, col); got == nil || !strings.Contains(got.Contents, "value: Text") {
		t.Fatal("initial source not visible", got)
	}
	parsed, _ := url.Parse(target)
	before, err := os.Stat(parsed.Path)
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(p15ModuleText, "function echo(value: Text, count: Number = 1) -> Text", "function echo(value: Date, count: Number = 1) -> Date", 1)
	if changed == p15ModuleText || len(changed) != len(p15ModuleText) {
		t.Fatal("same-size control is invalid")
	}
	p15ModuleWrite(t, target, changed)
	if err := os.Chtimes(parsed.Path, before.ModTime(), before.ModTime()); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(parsed.Path)
	if err != nil {
		t.Fatal(err)
	}
	if before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		t.Fatal("test did not preserve actual file metadata")
	}
	for i := 0; i < 2; i++ {
		got := svc.Hover(uri, line, col)
		if got == nil || !strings.Contains(got.Contents, "value: Date") || !strings.Contains(got.Contents, "-> Date") {
			t.Fatal("same metadata reused stale imported analysis", got)
		}
	}
}

func TestP15ModuleServicesCacheTracksRegistryMutation(t *testing.T) {
	code, line, col := p15EditorCursor(t, "import \"web\" as net\nnet.addToReadingList(|)")
	svc := NewService(nil)
	const uri = "file:///module-cache-registry.cherri"
	svc.OpenDocument(uri, 1, code)
	initial := svc.SignatureHelp(uri, line, col)
	if initial == nil {
		t.Fatal("initial bound action absent")
	}
	original, found := svc.registry.LookupAction("addToReadingList")
	if !found {
		t.Fatal("actual canonical registry action missing")
	}
	before := svc.registry.Fingerprint()
	replacement := *original
	replacement.OutputType = types.Number
	replacement.OutputTypeName = "Number"
	svc.registry.RegisterCustomAction(&replacement)
	if svc.registry.Fingerprint() == before {
		t.Fatal("real registry mutation did not change its fingerprint")
	}
	got := svc.SignatureHelp(uri, line, col)
	if got == nil || !strings.HasSuffix(got.Label, " -> Number") || got.Label == initial.Label {
		t.Fatalf("registry revision reused stale analysis: old=%+v new=%+v", initial, got)
	}
}

func TestP15ModuleServicesCacheTracksDefiningTypeAliases(t *testing.T) {
	svc, uri, target, _, line, col := p15ModuleFixture(t, "kit", "let numberValue=7\nlet textValue=\"seven\"\nkit.echo(|)")
	for index, kind := range []string{"Number", "Text", "Number"} {
		source := "type Amount = " + kind + "\nfunction echo(value: Amount) -> Amount { return value }\n"
		svc.OpenDocument(target, index+10, source)
		var selected []string
		for _, item := range svc.Complete(uri, line, col) {
			if item.Kind == CompletionKindVariable && (item.Label == "numberValue" || item.Label == "textValue") {
				selected = append(selected, item.Label)
			}
		}
		want := []string{"numberValue"}
		if kind == "Text" {
			want = []string{"textValue"}
		}
		if !reflect.DeepEqual(selected, want) {
			t.Fatalf("imported type owner stale after overlay%d/%s: got=%v want=%v", index, kind, selected, want)
		}
	}
}

func TestP15ModuleServicesCacheReauthorizesTransitiveGraph(t *testing.T) {
	svc, uri, target, _, line, col := p15ModuleFixture(t, "kit", "kit.ec|ho(\"x\")")
	parsed, _ := url.Parse(target)
	inner := filepath.Join(filepath.Dir(parsed.Path), "inner.cherri")
	valid := "function identity(value: Text) -> Text { return value }\n"
	if err := os.WriteFile(inner, []byte(valid), 0600); err != nil {
		t.Fatal(err)
	}
	p15ModuleWrite(t, target, "import \"./inner.cherri\" as base\nfunction echo(value: Text) -> Text { return base.identity(value) }\n")
	p15E03Healthy(t, svc, uri)
	if svc.Hover(uri, line, col) == nil {
		t.Fatal("initial transitive module function unavailable")
	}
	if err := os.WriteFile(inner, []byte("let runtime=1\n"+valid), 0600); err != nil {
		t.Fatal(err)
	}
	if svc.Hover(uri, line, col) != nil || svc.DefinitionLocation(uri, line, col) != nil {
		t.Fatal("failed transitive graph revived a previously cached namespace")
	}
	if err := os.WriteFile(inner, []byte(valid), 0600); err != nil {
		t.Fatal(err)
	}
	if svc.Hover(uri, line, col) == nil {
		t.Fatal("restored authorized graph remained poisoned")
	}
}

func TestP15ModuleServicesImportedActionsExactMemberEdit(t *testing.T) {
	svc, uri, target, code, line, col := p15ModuleFixture(t, "kit", "kit.imp|ortedText(\"x\")")
	p15ModuleWrite(t, target, p15ModuleActionSource)
	p15E03Healthy(t, svc, uri)
	items := svc.Complete(uri, line, col)
	if len(items) != 2 || items[0].Label != "echo" || items[1].Label != "importedText" {
		t.Fatalf("bound callable namespace is incomplete or leaked: %+v", items)
	}
	start := strings.LastIndex(code, "importedText")
	for _, item := range items {
		if item.TextEdit == nil || item.TextEdit.Span.Start.ByteOffset != start || item.TextEdit.Span.End.ByteOffset != start+len("importedText") || item.TextEdit.NewText != item.Label {
			t.Fatalf("member completion changed the alias/arguments: %+v", item.TextEdit)
		}
	}
	if items[1].Detail != "action kit.importedText(...) -> Text" {
		t.Fatal("imported action lost its bound schema metadata", items[1])
	}
	last := strings.Split(code, "\n")[line-1]
	signature := svc.SignatureHelp(uri, line, len([]rune(last)))
	if signature == nil || signature.Label != "kit.importedText(content: Text) -> Text" {
		t.Fatalf("imported action signature lost actual qualified registry: %+v", signature)
	}
}
