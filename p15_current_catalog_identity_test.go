package main

import (
	"maps"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

type p15NativeCatalogIdentity struct {
	identifier string
	construct  bool
}

// This authority is the complete standard definition map, including rawAction,
// plus the actual compiler constructs. Compiler macros remain excluded by their
// exact names. It is independent of generated registry/report cardinalities.
func p15CurrentNativeCatalogIdentities(t *testing.T) map[string]p15NativeCatalogIdentity {
	t.Helper()
	definitions := EnsureCanonicalStandardActions()
	if len(definitions) == 0 {
		t.Fatal("canonical standard definitions are empty")
	}
	want := make(map[string]p15NativeCatalogIdentity)
	for name, definition := range definitions {
		if isDebugStdlibMacro(name) {
			continue
		}
		if name == "" || definition == nil {
			t.Fatalf("invalid canonical native definition %q", name)
		}
		want[name] = p15NativeCatalogIdentity{catalogShortcutIdentifier(name, definition), false}
	}
	for _, entry := range compilerConstructCatalogEntries() {
		if _, duplicate := want[entry.Name]; duplicate || entry.Name == "" || !entry.CompilerConstruct {
			t.Fatalf("invalid or duplicate canonical construct %q", entry.Name)
		}
		want[entry.Name] = p15NativeCatalogIdentity{entry.ShortcutIdentifier, true}
	}
	return want
}

func p15RequireCurrentNativeCatalog(t *testing.T, entries []catalogActionInfo) {
	t.Helper()
	want := p15CurrentNativeCatalogIdentities(t)
	got := make(map[string]p15NativeCatalogIdentity, len(entries))
	for _, entry := range entries {
		if _, duplicate := got[entry.Name]; duplicate || entry.Name == "" {
			t.Fatalf("duplicate or empty current native catalog name %q", entry.Name)
		}
		got[entry.Name] = p15NativeCatalogIdentity{entry.ShortcutIdentifier, entry.CompilerConstruct}
	}
	if !maps.Equal(got, want) {
		t.Fatalf("current native catalog identities differ from canonical definitions: got %d, want %d", len(got), len(want))
	}
}

func p15RequireCurrentNativeSchema(t *testing.T, registry *schema.Registry) {
	t.Helper()
	var entries []catalogActionInfo
	for _, action := range registry.AllActions() {
		if action == nil || action.ID != action.CallableName {
			t.Fatal("current native schema has an invalid canonical identity")
		}
		entries = append(entries, catalogActionInfo{Name: action.CallableName,
			ShortcutIdentifier: action.AppleIdentifier, CompilerConstruct: action.CompilerConstruct})
	}
	p15RequireCurrentNativeCatalog(t, entries)
}
