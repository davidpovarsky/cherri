package main

import (
	a "github.com/electrikmilk/cherri/internal/language/analysis/one"
	"testing"
)

func TestOneImportUnknownWarning(t *testing.T) {
	tree := oneImportTree("main.cherri", `native.action("org.example.unknown", parameters: {})`)
	p := a.Check(tree)
	if len(p.Diagnostics) != 0 || len(p.Warnings) != 1 || p.Warnings[0].Code != "W_ONE_UNVERIFIED" {
		t.Fatal(p.Diagnostics, p.Warnings)
	}
}
