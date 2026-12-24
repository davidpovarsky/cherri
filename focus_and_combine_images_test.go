package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type appleActionParameter struct {
	Key          string
	DefaultValue any
	Items        []string
}

func appleActionParameters(t *testing.T, identifier string) map[string]appleActionParameter {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("docs", "apple-runtime", "macos-27", "builtin-actions.json"))
	if err != nil {
		t.Fatal(err)
	}
	var definitions map[string]json.RawMessage
	if err = json.Unmarshal(raw, &definitions); err != nil {
		t.Fatal(err)
	}
	var definition struct {
		Parameters []appleActionParameter
	}
	if err = json.Unmarshal(definitions[identifier], &definition); err != nil {
		t.Fatal(err)
	}
	var parameters = make(map[string]appleActionParameter)
	for _, parameter := range definition.Parameters {
		parameters[parameter.Key] = parameter
	}
	return parameters
}

func compiledActionParameters(t *testing.T, mode, source string) map[string]any {
	t.Helper()
	if mode == "legacy" {
		source = "#include 'actions/images'\n#include 'actions/settings'\n" + source
	}
	var response = compileForMobileModeWithOptions(source, "Focus and Images", mode, false, CompileOptions{BuildProfile: BuildProfileRelease})
	if !response.OK {
		t.Fatalf("%s failed to compile %q: %+v", mode, source, response)
	}
	var raw, decodeErr = base64.StdEncoding.DecodeString(response.PlistBase64)
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	var workflow, workflowErr = decodeShortcutRawMap(raw)
	if workflowErr != nil {
		t.Fatal(workflowErr)
	}
	var action = workflow["WFWorkflowActions"].([]any)[0].(map[string]any)
	return action["WFWorkflowActionParameters"].(map[string]any)
}

// Apple defaults Enabled to false, so a focus action without it turns the focus off.
func TestFocusActionsStateMatchesTheirName(t *testing.T) {
	var apple = appleActionParameters(t, "is.workflow.actions.dnd.set")
	if apple["Enabled"].DefaultValue != false {
		t.Fatalf("Apple's Enabled default changed: %+v", apple["Enabled"])
	}
	for _, mode := range []string{"legacy", "v2"} {
		for _, test := range []struct {
			name, source string
			want         map[string]any
		}{
			{"set default", `setFocusMode()`, map[string]any{"Enabled": true}},
			{"set work", `setFocusMode("Work")`, map[string]any{"Enabled": true, "FocusModes": map[string]any{"DisplayString": "Work", "Identifier": "com.apple.focus.work"}}},
			{"off default", `turnFocusOff()`, map[string]any{"Enabled": false}},
			{"off sleep", `turnFocusOff("Sleep")`, map[string]any{"Enabled": false, "FocusModes": map[string]any{"DisplayString": "Sleep", "Identifier": "com.apple.focus.sleep-mode"}}},
			{"toggle", `toggleFocusMode()`, map[string]any{"Operation": "Toggle"}},
		} {
			t.Run(mode+"/"+test.name, func(t *testing.T) {
				var got = compiledActionParameters(t, mode, test.source)
				if !reflect.DeepEqual(got, test.want) {
					t.Fatalf("got %#v, want %#v", got, test.want)
				}
			})
		}
		t.Run(mode+"/do not disturb until", func(t *testing.T) {
			var source = `DNDOn("Time", "17:00")`
			if mode == "v2" {
				source = `DNDOn(until: "Time", time: "17:00")`
			}
			var got = compiledActionParameters(t, mode, source)
			if got["AssertionType"] != "Time" || got["Time"] != "17:00" || got["Enabled"] == nil {
				t.Fatalf("the end condition was lost: %#v", got)
			}
		})
	}
}

// An omitted mode compiles to no mode at all, so the declared default must be Apple's own.
func TestCombineImagesModesMatchApple(t *testing.T) {
	var apple = appleActionParameters(t, "is.workflow.actions.image.combine")["WFImageCombineMode"]
	for _, mode := range []string{"legacy", "v2"} {
		if got := compiledActionParameters(t, mode, `combineImages(ShortcutInput)`); got["WFImageCombineMode"] != nil {
			t.Fatalf("%s: an omitted mode was written: %#v", mode, got)
		}
		for _, item := range apple.Items {
			var source = `combineImages(ShortcutInput, "` + item + `")`
			if mode == "v2" {
				source = `combineImages(ShortcutInput, mode: "` + item + `")`
			}
			if got := compiledActionParameters(t, mode, source); got["WFImageCombineMode"] != item {
				t.Fatalf("%s: mode %q compiled to %#v", mode, item, got["WFImageCombineMode"])
			}
		}
	}
	for _, action := range buildActionCatalog() {
		if action.Name != "combineImages" {
			continue
		}
		for _, parameter := range action.Parameters {
			if parameter.Name == "mode" && (parameter.Default == nil || *parameter.Default != apple.DefaultValue) {
				t.Fatalf("documented default %v differs from Apple's %v", parameter.Default, apple.DefaultValue)
			}
		}
	}
}
