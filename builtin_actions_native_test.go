package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"howett.net/plist"
)

// The independent oracle is a bounded projection of Apple metadata collected
// from the native provider, not a second product catalog. These tests compile
// and import public synthetic inputs; they never follow a podcast, mutate the
// Music library, open Reminders, or claim device execution.
type appleBuiltinMetadataFixture struct {
	Source struct {
		NativeJSONSHA256 string `json:"nativeJSONSHA256"`
		RuntimeExecuted  bool   `json:"runtimeExecuted"`
	} `json:"source"`
	Actions map[string]struct {
		Parameters []struct {
			Key          string
			Class        string
			DefaultValue any
			Items        []string
		}
	} `json:"actions"`
}

func appleBuiltinMetadata(t *testing.T) appleBuiltinMetadataFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("tests", "apple-builtin-metadata-20261204.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture appleBuiltinMetadataFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source.NativeJSONSHA256 != "26f3c9dfe4d115728f3a05c8d0fe8eead1a5f9ecc34cd577e38bfefcb7c6c8a3" || fixture.Source.RuntimeExecuted {
		t.Fatal("native metadata provenance changed or was relabeled runtime execution")
	}
	return fixture
}

func TestAppleBuiltinMetadataCatalog(t *testing.T) {
	fixture := appleBuiltinMetadata(t)
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, identifier string
		macOnly          bool
	}{
		{"followPodcast", "is.workflow.actions.podcasts.subscribe", false},
		{"importAudioFiles", "is.workflow.actions.importaudiofiles", true},
		{"openRemindersList", "is.workflow.actions.reminders.showlist", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			action, ok := catalog[tc.name]
			if !ok {
				t.Fatalf("missing canonical callable %s", tc.name)
			}
			native, ok := fixture.Actions[tc.identifier]
			if !ok {
				t.Fatal("missing independent Apple metadata")
			}
			if action.ShortcutIdentifier != tc.identifier || action.MacOnly != tc.macOnly {
				t.Fatalf("native identity/platform mismatch: %+v", action)
			}
			if len(action.Parameters) != len(native.Parameters) {
				t.Fatalf("parameter count differs from Apple: %d != %d", len(action.Parameters), len(native.Parameters))
			}
			for i, want := range native.Parameters {
				got := action.Parameters[i]
				if got.Key != want.Key {
					t.Errorf("native field %d: %q != %q", i, got.Key, want.Key)
				}
				if len(want.Items) > 0 && !reflect.DeepEqual(got.EnumValues, want.Items) {
					t.Errorf("native enum %s: %v != %v", want.Key, got.EnumValues, want.Items)
				}
				if want.DefaultValue != nil && (got.Default == nil || *got.Default != fmt.Sprint(want.DefaultValue)) {
					t.Errorf("native default %s: %v != %v", want.Key, got.Default, want.DefaultValue)
				}
			}
		})
	}
}

type appleBuiltinCompileCase struct {
	name, callable, category, identifier, legacy, v2, inputKey, inputKind string
	explicit                                                              map[string]any
	defaults                                                              map[string]any
}

func appleBuiltinCompileCases() []appleBuiltinCompileCase {
	return []appleBuiltinCompileCase{
		{name: "podcast_url", callable: "followPodcast", category: "media",
			identifier: "is.workflow.actions.podcasts.subscribe",
			legacy:     "followPodcast(\"https://example.invalid/feed.xml\")", v2: "followPodcast(\"https://example.invalid/feed.xml\")",
			explicit: map[string]any{"WFInput": "https://example.invalid/feed.xml"}},
		{name: "podcast_dynamic", callable: "followPodcast", category: "media",
			identifier: "is.workflow.actions.podcasts.subscribe",
			legacy:     "followPodcast(ShortcutInput)", v2: "followPodcast(ShortcutInput)",
			inputKey: "WFInput", inputKind: "text"},
		{name: "music_defaults", callable: "importAudioFiles", category: "mac",
			identifier: "is.workflow.actions.importaudiofiles",
			legacy:     "importAudioFiles(ShortcutInput)", v2: "importAudioFiles(ShortcutInput)",
			inputKey: "WFInput", inputKind: "attachment",
			defaults: map[string]any{"WFImportAudioFilesReencode": false, "WFImportAudioFilesEncoder": "Default"}},
		{name: "music_lossless", callable: "importAudioFiles", category: "mac",
			identifier: "is.workflow.actions.importaudiofiles",
			legacy:     "importAudioFiles(ShortcutInput, true, \"Lossless\")",
			v2:         "importAudioFiles(ShortcutInput, reencode: true, encoder: \"Lossless\")",
			inputKey:   "WFInput", inputKind: "attachment",
			explicit: map[string]any{"WFImportAudioFilesReencode": true, "WFImportAudioFilesEncoder": "Lossless"}},
		{name: "reminders_list", callable: "openRemindersList", category: "calendar",
			identifier: "is.workflow.actions.reminders.showlist",
			legacy:     "openRemindersList(ShortcutInput)", v2: "openRemindersList(ShortcutInput)",
			inputKey: "WFList", inputKind: "attachment"},
	}
}

func appleBuiltinGraphError(root map[string]any, tc appleBuiltinCompileCase, legacy bool) error {
	rows, ok := root["WFWorkflowActions"].([]any)
	wantCount := 1
	if !legacy {
		wantCount++
	}
	if !ok || len(rows) != wantCount {
		return fmt.Errorf("whole action count: %d != %d", len(rows), wantCount)
	}
	action, ok := rows[0].(map[string]any)
	if !ok || action["WFWorkflowActionIdentifier"] != tc.identifier {
		return fmt.Errorf("wrong native identity: %v", rows[0])
	}
	params, ok := action["WFWorkflowActionParameters"].(map[string]any)
	if !ok {
		// The original V2 emitter omits an empty parameter dictionary.
		// Admit that exact field absence only for an all-optional call.
		if _, present := action["WFWorkflowActionParameters"]; present || len(tc.explicit) != 0 || tc.inputKey != "" {
			return fmt.Errorf("missing native parameter dictionary")
		}
		params = map[string]any{}
	}
	allowed := map[string]bool{"UUID": true, "CustomOutputName": true}
	for key, want := range tc.explicit {
		allowed[key] = true
		if !plistValuesStrictlyEqual(params[key], want) {
			return fmt.Errorf("explicit %s changed: %#v != %#v", key, params[key], want)
		}
	}
	// Omitted optional fields and their exact native defaults have the same
	// authoring semantics. The strict import checks below preserve whichever
	// original field presence the canonical emitter produces.
	for key, want := range tc.defaults {
		allowed[key] = true
		if value, present := params[key]; present && !plistValuesStrictlyEqual(value, want) {
			return fmt.Errorf("native default %s changed: %#v", key, value)
		}
	}
	if tc.inputKey != "" {
		allowed[tc.inputKey] = true
		wrapper, ok := params[tc.inputKey].(map[string]any)
		if !ok {
			return fmt.Errorf("missing dynamic %s", tc.inputKey)
		}
		value, ok := wrapper["Value"].(map[string]any)
		if !ok {
			return fmt.Errorf("missing dynamic input Value")
		}
		if tc.inputKind == "text" {
			if wrapper["WFSerializationType"] != "WFTextTokenString" || value["string"] != "\uFFFC" {
				return fmt.Errorf("text input lost native token-string codec")
			}
			ranges, ok := value["attachmentsByRange"].(map[string]any)
			if !ok || len(ranges) != 1 {
				return fmt.Errorf("text input lost its sole attachment")
			}
			value, ok = ranges["{0, 1}"].(map[string]any)
			if !ok {
				return fmt.Errorf("text input attachment range changed")
			}
		} else if wrapper["WFSerializationType"] != "WFTextTokenAttachment" {
			return fmt.Errorf("content input lost attachment codec")
		}
		if value["Type"] != "ExtensionInput" {
			return fmt.Errorf("dynamic input changed native source: %v", value)
		}
	}
	for key := range params {
		if !allowed[key] {
			return fmt.Errorf("unexpected native parameter %s", key)
		}
	}
	if !legacy {
		last, ok := rows[len(rows)-1].(map[string]any)
		if !ok || last["WFWorkflowActionIdentifier"] != "is.workflow.actions.nothing" {
			return fmt.Errorf("V2 main result boundary changed")
		}
		if p, _ := last["WFWorkflowActionParameters"].(map[string]any); len(p) != 0 {
			return fmt.Errorf("V2 Nothing gained parameters")
		}
	}
	return nil
}

func TestAppleBuiltinCompileAndExactRoundTrip(t *testing.T) {
	for _, tc := range appleBuiltinCompileCases() {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				source := tc.v2 + "\n"
				if legacy {
					source = "#include 'actions/" + tc.category + "'\n" + tc.legacy + "\n"
				}
				root, err := compileHybridSource(source, legacy)
				if err != nil {
					t.Fatal(err)
				}
				if err := appleBuiltinGraphError(root, tc, legacy); err != nil {
					t.Fatal(err)
				}
				// Exercise both real import frontends, both fidelity modes,
				// both plist formats and exact original UUID/field presence.
				for _, observed := range p15NativeImportRoundTrip(t, "builtin-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
					if observed.fidelity == "hybrid" && !strings.Contains(observed.source, tc.callable+"(") {
						t.Fatalf("supported action did not recover its named callable:\n%s", observed.source)
					}
					if err := appleBuiltinGraphError(observed.compiled, tc, legacy); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
}

func TestAppleBuiltinRejectsInvalidArguments(t *testing.T) {
	cases := []struct{ name, category, legacy, v2 string }{
		{"missing_podcast", "media", "followPodcast()", "followPodcast()"},
		{"missing_files", "mac", "importAudioFiles()", "importAudioFiles()"},
		{"missing_list", "calendar", "openRemindersList()", "openRemindersList()"},
		{"unsupported_encoder", "mac", "importAudioFiles(ShortcutInput, true, \"FLAC\")", "importAudioFiles(ShortcutInput, reencode: true, encoder: \"FLAC\")"},
		{"wrong_switch_type", "mac", "importAudioFiles(ShortcutInput, \"enabled\")", "importAudioFiles(ShortcutInput, reencode: \"enabled\")"},
		{"extra_argument", "mac", "importAudioFiles(ShortcutInput, true, \"MP3\", 1)", "importAudioFiles(ShortcutInput, reencode: true, encoder: \"MP3\", extra: 1)"},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				source := tc.v2 + "\n"
				if legacy {
					source = "#include 'actions/" + tc.category + "'\n" + tc.legacy + "\n"
				}
				root, err := compileHybridSource(source, legacy)
				if err == nil || root != nil {
					t.Fatalf("invalid source returned a native workflow: %v", err)
				}
			})
		}
	}
}
