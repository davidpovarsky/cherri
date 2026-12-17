package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestCompatGetShortcutsFolderRoundTrip(t *testing.T) {
	if runFreshCLI(t) {
		return
	}
	defer resetParser()
	loadStandardActions()
	var calls []string
	var folders = []any{nil, "My Shortcuts", "קיצורים שלי", "", map[string]any{"unknownRef": "fixture", "nested": map[string]any{"label": "תיקייה"}}}
	for _, folder := range folders {
		var params = map[string]any{}
		if folder != nil {
			params["Folder"] = folder
		}
		var call = makeActionCallCode(&ShortcutAction{WFWorkflowActionIdentifier: getShortcutsIdentifier, WFWorkflowActionParameters: params})
		if _, opaque := folder.(map[string]any); opaque {
			if !strings.HasPrefix(call, "rawAction(") {
				t.Fatalf("expected opaque fallback: %s", call)
			}
		} else if !strings.HasPrefix(call, "getShortcuts(") || (folder == nil && call != "getShortcuts()") {
			t.Fatalf("expected named import: %s", call)
		}
		calls = append(calls, call)
	}
	filename = "folders.cherri"
	basename = "folders"
	workflowName = basename
	contents = strings.Join(calls, "\n") + "\n"
	initParse()
	generateShortcut()
	if len(shortcut.WFWorkflowActions) != len(folders) {
		t.Fatalf("unexpected actions: %#v", shortcut.WFWorkflowActions)
	}
	for i, action := range shortcut.WFWorkflowActions {
		var got, present = action.WFWorkflowActionParameters["Folder"]
		if action.WFWorkflowActionIdentifier != getShortcutsIdentifier || present != (folders[i] != nil) || !reflect.DeepEqual(got, folders[i]) {
			t.Fatalf("round trip %s: %#v", calls[i], action)
		}
	}
}
