package main

import "testing"

// The original runtime descriptors, including exact field absence, decide
// between current Notes intents and their older shared-identifier callables.
func TestAppleNotesDescriptorDispatch(t *testing.T) {
	cases := []struct{ name, call, identifier string }{
		{"appendTextToNote", "appendTextToNote(\"append\", ShortcutInput, \"\", nil, false, true)", "is.workflow.actions.appendnote"},
		{"openNotesNote", "openNotesNote(ShortcutInput)", "is.workflow.actions.shownote"},
		{"makeNote", "makeNote(nil, nil, nil, false, false)", "com.apple.mobilenotes.SharingExtension"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, err := compileHybridSource(tc.call+"\n", true)
			if err != nil {
				t.Fatal(err)
			}
			_, params := appleMapsTestAction(t, root, tc.identifier)
			action := ShortcutAction{WFWorkflowActionIdentifier: tc.identifier, WFWorkflowActionParameters: params}
			if name, _ := matchAction(&action); name != tc.name {
				t.Fatalf("native descriptor selected %q, want %q", name, tc.name)
			}
			for _, key := range []string{"Name", "BundleIdentifier", "AppIntentIdentifier", "TeamIdentifier", "FutureField"} {
				t.Run("reject_"+key, func(t *testing.T) {
					changed := clonePlistMapDeep(params)
					changed["AppIntentDescriptor"].(map[string]any)[key] = "unrecognized original descriptor value"
					invalid := ShortcutAction{WFWorkflowActionIdentifier: tc.identifier, WFWorkflowActionParameters: changed}
					if name, _ := matchAction(&invalid); name != "" {
						t.Fatalf("unknown descriptor was rewritten as %q", name)
					}
				})
			}
			descriptorFree := clonePlistMapDeep(params)
			delete(descriptorFree, "AppIntentDescriptor")
			if _, _, handled := matchAppleNotesWorkflowAlias(&ShortcutAction{WFWorkflowActionIdentifier: tc.identifier, WFWorkflowActionParameters: descriptorFree}); handled {
				t.Fatal("descriptor-free Legacy route was intercepted")
			}
		})
	}
}
