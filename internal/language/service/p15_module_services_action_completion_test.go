package service

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

const p15ModuleActionSource = "action importedText(content: Text) -> Text {\n identifier: \"is.workflow.actions.gettext\"\n primary: \"content\"\n bindings: {content: {key: \"WFTextActionText\", codec: \"text\"}}\n}\nfunction echo(value: Text) -> Text { return value }\n"

func TestP15ModuleServicesImportedActionCompletionPreserved(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "lib.cherri"), []byte(p15ModuleActionSource), 0600); err != nil {
		t.Fatal(err)
	}
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(directory, "main.cherri")}).String()
	code, line, column := p15EditorCursor(t, "import \"./lib.cherri\" as kit\nkit.imp|ortedText(\"x\")")
	svc := NewService(nil)
	svc.OpenDocument(uri, 1, code)
	p15E03Healthy(t, svc, uri)
	for _, item := range svc.Complete(uri, line, column) {
		if item.Label == "importedText" || item.Label == "kit.importedText" {
			return
		}
	}
	t.Fatal("existing bound imported action disappeared from namespace completion")
}
