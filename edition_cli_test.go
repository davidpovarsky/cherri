package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/edition"
)

func TestEditionCLI(t *testing.T) {
	var dir = t.TempDir()
	var path = filepath.Join(dir, "f.cherri")
	for _, a := range [][]string{{path}, {"compile", path, "--legacy"}, {"debug", path}, {"check", path, "--json"}, {"--format=" + path}, {"--compiler=upstream-3.0", path}, {"--mode=v2", path}} {
		r, err := selectEdition(a)
		if err != nil || r.id != "" {
			t.Fatal(a, r, err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, edition.Manifest), []byte(`{"*":"one"}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, a := range [][]string{{path}, {"compile", path}, {"build", path}, {"--edition", "one", "debug", path}, {"--format=" + path}, {"check", "--edition=one", path}, {"--check=" + path}, {"format", path, "--check"}} {
		r, err := selectEdition(a)
		if err != nil || r.id != edition.One || r.path != path {
			t.Fatal(a, r, err)
		}
	}
	for _, a := range [][]string{{path, "--legacy"}, {"compile", path, "--mode=v2"}, {"--edition=legacy", path}, {path, "--edition=one", "--edition=v2"}, {"--compiler=upstream-3.0", path}, {"--compiler=v2", path}, {"--compiler=upstream-2.4", path}} {
		if _, err := selectEdition(a); err == nil || !strings.Contains(err.Error(), "edition") {
			t.Fatal(a, err)
		}
	}
}
