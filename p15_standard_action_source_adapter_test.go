package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These independent source pins bind the permitted upstream bytes to the full
// reviewed effective declarations. They are test evidence, not a production
// hash gate that could hide an unrelated upstream mutation from its validator.
var standardActionSourceBaselines = []struct {
	path, originalSHA256, effectiveSHA256 string
}{
	{"actions/a11y.cherri", "0bcf29095f6d0715ae9df16b39ec5e471fa1b6bfe5e6973de6b20c278b355df2", "06a29fcd04afa023058ffce79f8e4e2fafb71ff416ab79f9b2fd3065a426e347"},
	{"actions/basic.cherri", "8d56aa01e688e3abbc390931778ac6471596f1dcd35628034a597369366f382a", "38432cef90380e3a768479123f050bc3780904746a5300c03efeecd2e7496f52"},
	{"actions/calendar.cherri", "3b81cc3488a00f44b1a9d48c7266fa6c2db7dc1e1b1c48fdcbf546aaa04bee24", "2e74e743fec13e1c29865507a79dd96296f07d6a1fa94277b6596f560106fd6e"},
	{"actions/contacts.cherri", "fae6c98274c721d0f1ccc23294eb202773b86a9d39f13e8bd07b34ca641b67da", "000f8bef3eb62572f19ceffc5b09142571d1410f379130e288e9bd5207d04607"},
	{"actions/device.cherri", "bb332dfd9acdf50a4f78224368bd452186fb16a067ffb3fabd6cdbdf37c206e2", "30d9356c693e10a8d2cdfefe4cfd05ea93a6511af3f29f40fe73f83421d1fb8d"},
	{"actions/documents.cherri", "b7d86a9a420fdb9d159a45d73164097c0c13c637fe0ffe5d0febacd3d1a5c70c", "f22d596ad50277f2a2508640539e0606b7b9500151657f0252a357963f6c060b"},
	{"actions/images.cherri", "74ff5f2fedb7c66d291070b3f29ec4e2c10498c494dd82915582317ea62518ec", "c1df073f8eee53de290a09d0de0a046eed24477bbeada3c1d6f6dcd1bc8f3980"},
	{"actions/location.cherri", "69a7f25919bf218537a7c726afc952284ae6aafbdc4c69106b47e2f5668ce174", "7fd49be8633d8dd2e2d754a92a4b077396b5b8376d1503251abd9231416e14f6"},
	{"actions/mac.cherri", "477f82ecf0fc547fb925f8fad520decf7ea221241b3e0f3c488e2d4bd9b72eaf", "513a8c06c5dde3986667b4f31df75bbb20f6c3404760e68e3b46f10689349865"},
	{"actions/math.cherri", "848fee5edfed787466065b20cbf3005e5ff129c78740b914f878d255390b34e2", "5309ba33cabb5391736555932a1fabb333553e82b4b9d6e4494a6787d5e72c8d"},
	{"actions/media.cherri", "bbfd770c299f2c92c14d357b790ee0f88e0729a5a76a3d1bb642e60b1293d8e6", "df0aa05963f9c2e6d1bc29b2ced8a4101adc107adee4a338bab8acccdf0c44b6"},
	{"actions/music.cherri", "079161a59dbe287bd95410a74a2afc9c253e7fa4717b30a82fbe735ff94666a1", "6691ada0c96bfe5df6dfea88d6d15a5913acd2091b7a2ce115b72e70947520c5"},
	{"actions/network.cherri", "7202e62939624edbc6277742278aa2cbd25cc81ac53de5a3486ede20d977ee7b", "518b45dec03a3ba09c40aeec08e22acecbe966888e349b4f807a8149b1616580"},
	{"actions/photos.cherri", "35dde208e9e786899ee61826d9076517e50158f567a8a3107ed7fca8083e7b1e", "c5b5d57e985450abcd429ed46098a988c0b9ec50da2a1970ab2f84338b870ed4"},
	{"actions/settings.cherri", "7594d04c324b53c5cb419811b61057f66a7c3f4a30c0505951694919b2e01fd4", "60724eeabc63275618838c1c76eea51457a1a53bc0f8ebe330132f6d33a51dc0"},
	{"actions/sharing.cherri", "37d759894f084a05244af3591d72071965f3e0efef5ab359775493aa13cb012d", "2ebbf96177d8f91e1462fe34bbe8a374cd5643d79a80dc639c6e72e584919ea1"},
	{"actions/shortcuts.cherri", "6e35e4573a233d9b80970a69540b9846cde9b45b6a5e7bcf0adbfad7d93f74dc", "6e2369fae08ce9d7ba9fbe75a9ef2df373f847dec93b875dda2d51b7f77d3e2a"},
	{"actions/text.cherri", "470e7f9544aae83395966dd09ab5bf1d843bd34ff0449b472349389299fe4c6a", "6ff4ae0c5515ce4de113e844e2ceaea048331e8f6b1a9ca97b45c8c9a279a9b9"},
	{"actions/translation.cherri", "0815387c6896e47a4560057122895d3798bc36966f042f0f22fd5578ae9af4ec", "fa61eff449001bbd7626d70b79447490c861eb20cba3eb535e93324d92e60f74"},
}

func standardActionSourceDigest(raw []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

func TestP15U01EmbeddedStandardActionSourceBaseline(t *testing.T) {
	if len(standardActionSourcePatches) != len(standardActionSourceBaselines) {
		t.Fatal("embedded adapter contains an unreviewed path")
	}
	selected := make(map[string]bool)
	for _, baseline := range standardActionSourceBaselines {
		t.Run(filepath.Base(baseline.path), func(t *testing.T) {
			selected[baseline.path] = true
			if len(standardActionSourcePatches[baseline.path]) == 0 {
				t.Fatal("reviewed embedded path has no operations")
			}
			original, err := stdActions.ReadFile(baseline.path)
			if err != nil {
				t.Fatal(err)
			}
			disk, err := os.ReadFile(baseline.path)
			if err != nil || !bytes.Equal(original, disk) || standardActionSourceDigest(original) != baseline.originalSHA256 {
				t.Fatal("actual embedded and tracked upstream declarations lost their permitted original bytes")
			}
			effective, err := readStandardActionSource(baseline.path)
			if err != nil || standardActionSourceDigest(effective) != baseline.effectiveSHA256 {
				t.Fatalf("ordinary embedded ingress differs from the complete reviewed effective declaration: %v", err)
			}
			if bytes.Equal(original, effective) {
				t.Fatal("reviewed effective change did not reach the actual ingress")
			}
			effective[0] ^= 1
			again, err := readStandardActionSource(baseline.path)
			if err != nil || standardActionSourceDigest(again) != baseline.effectiveSHA256 {
				t.Fatal("a caller mutated cached or embedded declaration storage")
			}
			preserved, err := os.ReadFile(baseline.path)
			if err != nil || !bytes.Equal(preserved, original) {
				t.Fatal("in-memory adaptation changed an upstream file")
			}
		})
	}
	entries, err := stdActions.ReadDir("actions")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := "actions/" + entry.Name()
		if selected[path] {
			continue
		}
		original, err := stdActions.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		effective, err := readStandardActionSource(path)
		if err != nil || !bytes.Equal(effective, original) {
			t.Fatalf("unselected standard source changed: %s: %v", path, err)
		}
	}
}

func TestP15U01EmbeddedStandardActionAnchorControls(t *testing.T) {
	for _, baseline := range standardActionSourceBaselines {
		original, err := stdActions.ReadFile(baseline.path)
		if err != nil {
			t.Fatal(err)
		}
		for index, patch := range standardActionSourcePatches[baseline.path] {
			if patch.before == "" || bytes.Count(original, []byte(patch.before)) != 1 {
				t.Fatal("causal control lacks one genuine independent original anchor")
			}
			for _, mutation := range []struct {
				name string
				raw  []byte
			}{
				{"missing_anchor", bytes.Replace(original, []byte(patch.before), []byte("unreviewed source target\n"), 1)},
				{"duplicate_anchor", append(append([]byte(nil), original...), []byte(patch.before)...)},
			} {
				t.Run(fmt.Sprintf("%s/%d/%s", filepath.Base(baseline.path), index+1, mutation.name), func(t *testing.T) {
					before := append([]byte(nil), mutation.raw...)
					output, err := adaptStandardActionSource(baseline.path, mutation.raw)
					if err == nil || output != nil || !strings.Contains(err.Error(), "requires one exact anchor") ||
						!bytes.Equal(before, mutation.raw) {
						t.Fatal("missing or ambiguous target produced partial output, changed input, or bypassed the exact-anchor guard")
					}
				})
			}
		}
	}
	if output, err := readStandardActionSource("actions/missing-upstream-category.cherri"); err == nil || output != nil {
		t.Fatal("missing embedded source was manufactured")
	}
}

func TestP15U01EmbeddedStandardActionMutationPropagation(t *testing.T) {
	const path = "actions/calendar.cherri"
	original, err := stdActions.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const old = "action adjustDate(text date: 'WFDate',"
	const changed = "action adjustDate(text rehearsalDate: 'WFDate',"
	if bytes.Count(original, []byte(old)) != 1 {
		t.Fatal("original schema facet negative lost its real declaration")
	}
	mutated := bytes.Replace(original, []byte(old), []byte(changed), 1)
	before := append([]byte(nil), mutated...)
	effective, err := readStandardActionSource(path)
	if err != nil {
		t.Fatal(err)
	}
	observed, err := adaptStandardActionSource(path, mutated)
	expected := bytes.Replace(effective, []byte(old), []byte(changed), 1)
	if err != nil || !bytes.Equal(observed, expected) || !bytes.Equal(mutated, before) {
		t.Fatal("adapter intercepted or altered the existing live facet-validation negative")
	}
	// The original schema-production and optional-propagation controls perform
	// the real generator invocation and require its original stale-facet error.
	// This control isolates this new ingress's responsibility without replacing
	// that validator or introducing another generator process.
	for _, external := range []string{"calendar.cherri", "./actions/calendar.cherri", "../actions/calendar.cherri", "/actions/calendar.cherri", "packages/example/actions/calendar.cherri"} {
		t.Run(external, func(t *testing.T) {
			observed, err := adaptStandardActionSource(external, mutated)
			if err != nil || !bytes.Equal(observed, mutated) {
				t.Fatal("basename or path-suffix inference adapted an unauthorised source path")
			}
		})
	}
}

func standardActionSourceNativeActions(t *testing.T, source string, profile BuildProfile, document *mobileDocumentContext) []map[string]any {
	t.Helper()
	response := compileForMobileDocumentWithOptions(source, "Standard Action Source", "legacy", false, CompileOptions{BuildProfile: profile}, document)
	if !response.OK || response.Mode != "legacy" || response.PlistBase64 == "" || response.SignedBase64 != "" {
		t.Fatalf("actual ordinary Legacy compilation failed: %+v", response)
	}
	raw, err := base64.StdEncoding.DecodeString(response.PlistBase64)
	if err != nil {
		t.Fatal(err)
	}
	workflow, err := decodeShortcutRawMap(raw)
	if err != nil {
		t.Fatal(err)
	}
	values, ok := workflow["WFWorkflowActions"].([]any)
	if !ok {
		t.Fatal("actual compiler omitted the native action sequence")
	}
	result := make([]map[string]any, len(values))
	for i, value := range values {
		row, ok := value.(map[string]any)
		if !ok {
			t.Fatal("native action is not a dictionary")
		}
		result[i] = row
	}
	return result
}

func TestP15U01EmbeddedStandardActionUserIncludeIsolation(t *testing.T) {
	root, document := nativeDocumentFixture(t)
	original, err := stdActions.ReadFile("actions/calendar.cherri")
	if err != nil {
		t.Fatal(err)
	}
	userPath := filepath.Join(root, "calendar.cherri")
	if err := os.WriteFile(userPath, original, 0600); err != nil {
		t.Fatal(err)
	}
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		for _, route := range []struct {
			name, include, identifier string
		}{
			{"embedded_before", "actions/calendar", "is.workflow.actions.reminders.showlist"},
			{"authored", "calendar.cherri", "is.workflow.actions.showlist"},
			{"embedded_after", "actions/calendar", "is.workflow.actions.reminders.showlist"},
		} {
			t.Run(string(profile)+"/"+route.name, func(t *testing.T) {
				source := "#include '" + route.include + "'\nopenRemindersList(ShortcutInput)\n"
				actual := standardActionSourceNativeActions(t, source, profile, document)
				if len(actual) != 1 || actual[0]["WFWorkflowActionIdentifier"] != route.identifier {
					t.Fatalf("ordinary include route changed its actual native identity: %+v", actual)
				}
				parameters, ok := actual[0]["WFWorkflowActionParameters"].(map[string]any)
				if !ok || parameters["WFList"] == nil {
					t.Fatal("ordinary parameter writer lost the original dynamic list input")
				}
				preserved, err := os.ReadFile(userPath)
				if err != nil || !bytes.Equal(preserved, original) {
					t.Fatal("compilation rewrote the authored include")
				}
			})
		}
	}
}

func TestP15U01EmbeddedStandardActionAppIntentPrecedence(t *testing.T) {
	const source = "#include 'actions/media'\n#include 'actions/shortcuts'\nsearchVoiceMemos(\"source adapter\")\nmakeShortcut(\"source adapter\", false)\n"
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		t.Run(string(profile), func(t *testing.T) {
			actual := standardActionSourceNativeActions(t, source, profile, nil)
			if len(actual) != 2 {
				t.Fatalf("explicit standard includes changed the complete native sequence: %+v", actual)
			}
			seenUUIDs := make(map[string]bool)
			for index, expected := range []struct {
				identifier, bundle, intent, inputKey string
			}{
				{"com.apple.VoiceMemos.SearchRecordings", "com.apple.VoiceMemos", "SearchRecordings", "searchPhrase"},
				{"com.apple.shortcuts.CreateWorkflowAction", "com.apple.shortcuts", "CreateWorkflowAction", "name"},
			} {
				parameters, ok := actual[index]["WFWorkflowActionParameters"].(map[string]any)
				if !ok || actual[index]["WFWorkflowActionIdentifier"] != expected.identifier || parameters[expected.inputKey] != "source adapter" {
					t.Fatalf("restored declaration shadowed the actual Go App Intent definition: %+v", actual[index])
				}
				descriptor, ok := parameters["AppIntentDescriptor"].(map[string]any)
				if !ok || descriptor["BundleIdentifier"] != expected.bundle || descriptor["AppIntentIdentifier"] != expected.intent {
					t.Fatal("actual native App Intent descriptor was lost")
				}
				uuid, ok := parameters["UUID"].(string)
				if !ok || uuid == "" || seenUUIDs[uuid] {
					t.Fatal("actual Go instance serializer was bypassed")
				}
				seenUUIDs[uuid] = true
				if index == 1 && parameters["OpenWhenRun"] != false {
					t.Fatal("explicit false changed while preserving the upstream declaration")
				}
			}
		})
	}
}
