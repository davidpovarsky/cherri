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

func TestShortcutTemplateNumericRange(t *testing.T) {
	resetCompilerStateFully()
	t.Cleanup(resetCompilerStateFully)
	for _, literal := range []string{"1e999", "1e-999", "0e999", "1e-5", "5e-324"} {
		t.Run(literal, func(t *testing.T) {
			plan := `{"kind":"native-menu","title":"T","options":[{"label":"Ask","actions":[{"id":"hanlin.AskHanlinIntent","args":[null,null,null,null,null,null,null,null,null,null,null,null,null,` + literal + `]}]}]}`
			var out bytes.Buffer
			err := renderShortcutTemplate(strings.NewReader(plan), &out)
			if literal == "1e999" || literal == "1e-999" {
				if err == nil || out.Len() != 0 {
					t.Errorf("expected template rejection, got %q", out.String())
				}
				src := "shortcut \"T\" {}\nhanlinAskHanlin(temperature: " + literal + ")\n"
				if _, err := CompileSourceToPlist("range.cherri", src); err == nil {
					t.Error("compiler accepted out-of-range literal")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			data, err := CompileSourceToPlist("range.cherri", out.String())
			if err != nil {
				t.Fatal(err)
			}
			var wf Shortcut
			if _, err := plist.Unmarshal(data, &wf); err != nil {
				t.Fatal(err)
			}
			want, _ := json.Number(literal).Float64()
			for _, a := range wf.WFWorkflowActions {
				if got, ok := a.WFWorkflowActionParameters["temperature"]; ok {
					if got != want {
						t.Fatalf("got %v, want %v", got, want)
					}
					return
				}
			}
			t.Fatal("missing temperature")
		})
	}
}

func TestShortcutTemplateVReaderCount(t *testing.T) {
	resetCompilerStateFully()
	t.Cleanup(resetCompilerStateFully)
	input := `{"kind":"smcp-server","title":"Library","options":[{"name":"count","actions":[{"id":"vreader.CountLibraryBooksIntent"}]}]}`
	var out bytes.Buffer
	if err := renderShortcutTemplate(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	data, err := CompileSourceToPlist("library.cherri", out.String())
	if err != nil {
		t.Fatal(err)
	}
	var wf Shortcut
	if _, err := plist.Unmarshal(data, &wf); err != nil {
		t.Fatal(err)
	}
	for _, a := range wf.WFWorkflowActions {
		if a.WFWorkflowActionIdentifier == "com.vreader.app.CountLibraryBooksIntent" {
			return
		}
	}
	t.Fatal("missing standard VReader count action")
}

func TestShortcutTemplateMeetingCode(t *testing.T) {
	resetCompilerStateFully()
	t.Cleanup(resetCompilerStateFully)
	input := `{"kind":"native-menu","title":"Meeting","options":[{"label":"Check","actions":[{"id":"meetings.CheckMeetingCodeFormatIntent","args":["ExampleCode"]}]}]}`
	var out bytes.Buffer
	if err := renderShortcutTemplate(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	data, err := CompileSourceToPlist("meeting.cherri", out.String())
	if err != nil {
		t.Fatal(err)
	}
	var wf Shortcut
	if _, err := plist.Unmarshal(data, &wf); err != nil {
		t.Fatal(err)
	}
	for _, a := range wf.WFWorkflowActions {
		if a.WFWorkflowActionIdentifier == "com.davidpovarsky.chavrusatext.CheckMeetingCodeFormatIntent" && a.WFWorkflowActionParameters["code"] == "ExampleCode" {
			decompileSelfContainedRoundTrip(t, `meetingsCheckCodeFormat("ExampleCode")`, func(t *testing.T, imported string) {
				if !strings.Contains(imported, "meetingsCheckCodeFormat(") || !strings.Contains(imported, "ExampleCode") {
					t.Fatal(imported)
				}
			})
			return
		}
	}
	t.Fatal("missing meeting code action or code")
}

func TestShortcutTemplateNimQuestion(t *testing.T) {
	resetCompilerStateFully()
	t.Cleanup(resetCompilerStateFully)
	input := `{"kind":"native-menu","title":"Nim","options":[{"label":"Prepare","actions":[{"id":"nim.PrepareNimQuestionIntent","args":["Hello Nim"]}]}]}`
	var out bytes.Buffer
	if err := renderShortcutTemplate(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	data, err := CompileSourceToPlist("nim.cherri", out.String())
	if err != nil {
		t.Fatal(err)
	}
	var wf Shortcut
	if _, err := plist.Unmarshal(data, &wf); err != nil {
		t.Fatal(err)
	}
	for _, a := range wf.WFWorkflowActions {
		if a.WFWorkflowActionIdentifier != "com.itorah.chavrusachat.PrepareNimQuestionIntent" {
			continue
		}
		if a.WFWorkflowActionParameters["question"] != "Hello Nim" {
			t.Fatal("missing Nim question")
		}
		decompileSelfContainedRoundTrip(t, `nimPrepareQuestion("Hello Nim")`, func(t *testing.T, imported string) {
			if !strings.Contains(imported, "nimPrepareQuestion(") || !strings.Contains(imported, "Hello Nim") {
				t.Fatal(imported)
			}
		})
		return
	}
	t.Fatal("missing Hanlin-hosted Nim action")
}
