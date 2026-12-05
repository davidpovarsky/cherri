package service

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A bounded query-cost observation, not an end-to-end compiler benchmark or a
// latency acceptance threshold. Every request still authorizes current module
// contents through the production resolver; no filesystem/cache mocks are used.
func BenchmarkP15ModuleServicesQueries(b *testing.B) {
	dir := b.TempDir()
	var module strings.Builder
	for i := 0; i < 50; i++ {
		fmt.Fprintf(&module, "function f%02d(value: Text, count: Number = 1) -> Text { return value }\n", i)
	}
	if err := os.WriteFile(filepath.Join(dir, "lib.cherri"), []byte(module.String()), 0600); err != nil {
		b.Fatal(err)
	}
	uri := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "main.cherri")}).String()
	const line = "kit.f25(\"value\", count: 2)"
	code := "import \"./lib.cherri\" as kit\n" + line
	for _, name := range []string{"hover", "completion", "signature", "definition"} {
		b.Run(name, func(b *testing.B) {
			svc := NewService(nil)
			svc.OpenDocument(uri, 1, code)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				switch name {
				case "hover":
					if svc.Hover(uri, 2, 6) == nil {
						b.Fatal("missing hover")
					}
				case "completion":
					if len(svc.Complete(uri, 2, 6)) != 50 {
						b.Fatal("missing namespace")
					}
				case "signature":
					if svc.SignatureHelp(uri, 2, len(line)) == nil {
						b.Fatal("missing signature")
					}
				case "definition":
					if svc.DefinitionLocation(uri, 2, 6) == nil {
						b.Fatal("missing definition")
					}
				}
			}
		})
	}
}
