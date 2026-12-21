package shortcuttemplates

import (
	"reflect"
	"slices"
	"testing"
)

func TestCatalogBindings(t *testing.T) {
	counts := map[string]int{}
	ids, names, wires := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, a := range Catalog() {
		id := a.ID
		if ids[id] || names[a.Name] || wires[a.Identifier] || a.Name == "" || a.Identifier != a.Bundle+"."+a.Intent || a.Source == "" {
			t.Fatalf("duplicate or incomplete binding %s", id)
		}
		ids[id], names[a.Name], wires[a.Identifier] = true, true, true
		counts[a.Host]++
		if a.LabOnly != (a.AppName == "ActionsLab") {
			t.Fatal(id)
		}
		for _, p := range a.Params {
			if p.Key == "" || p.SwiftType == "" || !slices.Contains(p.Bindings, "shortcutInput") || !slices.Contains(p.Bindings, "previous") || slices.Contains(p.Bindings, "literal") != (p.Type != "variable") || slices.Contains(p.Bindings, "argument") != (p.Type != "variable") {
				t.Fatalf("incorrect input metadata %s %s", id, p.Key)
			}
		}
	}
	want := map[string]int{
		"Asufa (TestFlight)": 2, "Asufa (standard build)": 2, "GSD Tasks": 4, "Hanlin AI": 13,
		"Hanlin MiniApps": 9, "Lorvex": 84, "Maayanot": 2, "Maktabah": 36, "Navon": 2,
		"Nim": 1, "Niv": 3, "Notebook": 6, "Pinkha": 2, "Tosafim": 2, "VReader": 1, "Zmanim": 2,
		"iTorah Meetings": 1, "iTorah Settings": 6, "iTorahShortcutsKit (ActionsLab only)": 22,
	}
	if !reflect.DeepEqual(counts, want) {
		t.Fatalf("unexpected coverage %v", counts)
	}
	if _, err := Resolve("kit.iTorahRecordSnippetChoiceIntent"); err == nil {
		t.Fatal("hidden action exposed")
	}
}

func TestCatalogCopies(t *testing.T) {
	const id = "settings.SubmitSMCPResultIntent"
	a, err := Resolve(id)
	if err != nil || len(a.Params) != 4 || a.RequiresAppInstallation == nil {
		t.Fatal("missing Settings signature")
	}
	a.Params[0].Bindings[0] = "invalid"
	a.Params[0].Key = "invalid"
	*a.RequiresAppInstallation = false
	b, _ := Resolve(id)
	if b.Params[0].Key != "jobID" || b.Params[0].Bindings[0] != "previous" || !*b.RequiresAppInstallation {
		t.Fatal("catalog was mutated")
	}
}
