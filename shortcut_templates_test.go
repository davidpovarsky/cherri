package main

import (
	"bytes"
	"encoding/json"
	"howett.net/plist"
	"slices"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/shortcuttemplates"
)

func TestShortcutTemplateCatalog(t *testing.T) {
	resetCompilerStateFully()
	t.Cleanup(resetCompilerStateFully)
	var output bytes.Buffer
	if err := writeShortcutTemplate("list", &output); err != nil {
		t.Fatal(err)
	}
	var rows []shortcuttemplates.Action
	if err := json.Unmarshal(output.Bytes(), &rows); err != nil || len(rows) == 0 {
		t.Fatalf("empty or invalid discovery: %v", err)
	}
	index := map[string]catalogActionInfo{}
	for _, def := range buildActionCatalog() {
		index[def.Name] = def
	}
	for _, a := range rows {
		def, ok := index[a.Name]
		if !ok || def.AppIntent == nil || def.AppIntent.BundleIdentifier != a.Bundle || def.AppIntent.AppIntentIdentifier != a.Intent || def.ShortcutIdentifier != a.Identifier || def.OutputType != a.Output || len(def.Parameters) != len(a.Params) || def.Category != "itorah" || a.Source == "" {
			t.Errorf("%s: compiler metadata differs from discovery: %+v", a.ID, def)
			continue
		}
		for i, p := range a.Params {
			got := def.Parameters[i]
			if got.Name != p.Name || got.Key != p.Key || got.Type != p.Type || got.Optional != p.Optional {
				t.Errorf("%s: parameter %d: %+v differs from %+v", a.ID, i, got, p)
			}
		}
	}
}

func TestShortcutTemplateRejectsBadInput(t *testing.T) {
	for _, input := range []string{
		"{", "{} {}", `{"kind":"native-menu","typo":1}`,
		`{"kind":"native-menu","title":"Pick","options":[{"label":"Unknown","actions":[{"id":"unknown.intent"}]}]}`,
	} {
		var output bytes.Buffer
		if err := renderShortcutTemplate(strings.NewReader(input), &output); err == nil || output.Len() != 0 {
			t.Errorf("accepted invalid plan %q or wrote partial output", input)
		}
	}
}

func TestShortcutTemplateWorkflow(t *testing.T) {
	for _, name := range []string{"server", "menu", "mixed"} {
		t.Run(name, func(t *testing.T) {
			resetCompilerStateFully()
			t.Cleanup(resetCompilerStateFully)
			if actions["lorvexListLorvexTags"] == nil {
				t.Fatal("reset dropped action")
			}
			var source bytes.Buffer
			if err := writeShortcutTemplate("testdata/shortcut-templates/"+name+".json", &source); err != nil {
				t.Fatal(err)
			}
			data, err := CompileSourceToPlist(name+".cherri", source.String())
			if err != nil {
				t.Fatal(err)
			}
			var wf Shortcut
			if _, err := plist.Unmarshal(data, &wf); err != nil {
				t.Fatal(err)
			}
			want := []string{"lorvex.SearchLorvexTasksIntent", "lorvex.ListLorvexTagsIntent"}
			if name == "mixed" {
				want = append([]string{"kit.iTorahShowMixedMenuIntent"}, want...)
			}
			if name == "server" && (!wf.WFWorkflowHasShortcutInputVariables || wf.WFWorkflowNoInputBehavior["Name"] != "WFWorkflowNoInputBehaviorContinue" || !strings.HasPrefix(source.String(), `shortcut "Lorvex Server"`)) {
				t.Fatal("missing shortcut input")
			}
			var selected []string
			catalog := shortcuttemplates.Catalog()
			for _, node := range wf.WFWorkflowActions {
				for _, binding := range catalog {
					if node.WFWorkflowActionIdentifier != binding.Identifier {
						continue
					}
					selected = append(selected, binding.ID)
					descriptor, ok := node.WFWorkflowActionParameters["AppIntentDescriptor"].(map[string]any)
					if !ok || descriptor["BundleIdentifier"] != binding.Bundle || descriptor["AppIntentIdentifier"] != binding.Intent {
						t.Errorf("incorrect descriptor for %s: %v", binding.ID, descriptor)
					}
				}
			}
			if !slices.Equal(selected, want) {
				t.Errorf("emitted %v; want %v", selected, want)
			}
		})
	}
}

func TestShortcutTemplateSettingsDescriptor(t *testing.T) {
	resetCompilerStateFully()
	t.Cleanup(resetCompilerStateFully)
	row, err := shortcuttemplates.Resolve("settings.GetPendingSMCPRequestIntent")
	if err != nil {
		t.Fatal(err)
	}
	data, err := CompileSourceToPlist("settings.cherri", row.Name+"()\n")
	if err != nil {
		t.Fatal(err)
	}
	var wf Shortcut
	if _, err := plist.Unmarshal(data, &wf); err != nil {
		t.Fatal(err)
	}
	for _, a := range wf.WFWorkflowActions {
		if a.WFWorkflowActionIdentifier == row.Identifier {
			d, _ := a.WFWorkflowActionParameters["AppIntentDescriptor"].(map[string]any)
			if d["BundleIdentifier"] != "com.itorah.settings" || d["TeamIdentifier"] != "NA6HPWARQ2" || d["Name"] != "iTorah Account" || d["ActionRequiresAppInstallation"] != true || d["AppIntentIdentifier"] != row.Intent {
				t.Errorf("bad Settings descriptor: %v", d)
			}
			return
		}
	}
	t.Fatal("no Settings action")
}
