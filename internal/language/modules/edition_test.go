package modules

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/edition"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

func TestModuleEditionBeforeMigration(t *testing.T) {
	var root = t.TempDir()
	var entry = filepath.Join(root, "main.cherri")
	var program = syntax.NewParser(source.NewFile("main", entry, 1, `import "lib.cherri" as lib`)).ParseProgram()
	if err := os.WriteFile(filepath.Join(root, edition.Manifest), []byte(`{"lib.cherri":"one"}`), 0600); err != nil {
		t.Fatal(err)
	}
	var text = `export function title() -> Text { return "x" }`
	if err := os.WriteFile(filepath.Join(root, "lib.cherri"), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	for _, overlay := range []map[string]string{nil, {"lib.cherri": text}} {
		graph, issue := Resolve(program, entry, overlay, nil, func(s string) string { t.Fatal("unexpected migration"); return s })
		if graph != nil || issue == nil || issue.Code != "E_MODULE_EDITION" {
			t.Fatal(graph, issue)
		}
	}
}
