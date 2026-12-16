package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"howett.net/plist"
)

func TestP15R06ProductionImportFormats(t *testing.T) {
	root := baseTestHeader()
	root["WFWorkflowActions"] = []any{
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.comment", "WFWorkflowActionParameters": map[string]any{"WFCommentActionText": "P15 intake"}},
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext", "WFWorkflowActionParameters": map[string]any{"WFTextActionText": "\u05e9\u05dc\u05d5\u05dd \U0001f30d", "UUID": "ABCD0000-1111-2222-3333-444444444444"}},
	}
	xml := buildNativePlistBytes(t, root, plist.XMLFormat)
	binary := buildNativePlistBytes(t, root, plist.BinaryFormat)
	js, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, format := range []struct {
		name string
		data []byte
	}{
		{"xml.plist", xml}, {"binary.plist", binary}, {"unsigned.shortcut", binary}, {"workflow.json", js},
	} {
		original, err := DecodeNativeShortcutDocument(format.data)
		if err != nil {
			t.Fatal(err)
		}
		input := filepath.Join(dir, format.name)
		if err = os.WriteFile(input, format.data, 0644); err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"legacy", "v2"} {
			t.Run(format.name+"/"+mode, func(t *testing.T) {
				res, err := ExecuteImportPipeline(ImportOptions{InputPath: input, OutputPath: filepath.Join(dir, format.name+"."+mode+".cherri"), Mode: mode, Fidelity: "lossless"})
				if err != nil {
					t.Fatal(err)
				}
				actual, err := compileHybridSource(res.FinalSource, mode == "legacy")
				if err != nil {
					t.Fatal(err)
				}
				if !plistValuesStrictlyEqual(original.RawRoot, actual) {
					t.Fatalf("native tree mismatch: %s", firstPlistDiffPath(original.RawRoot, actual, ""))
				}
			})
		}
	}
}

func TestP15R06ImportRequiresWorkflowActionArray(t *testing.T) {
	var unrelated = map[string]any{"CFBundleIdentifier": "com.example.app"}
	var emptyWorkflow = baseTestHeader()
	emptyWorkflow["WFWorkflowActions"] = []any{}

	for _, fixture := range []struct {
		name      string
		root      map[string]any
		format    int
		wantError string
	}{
		{"unrelated XML plist", unrelated, plist.XMLFormat, "This property list does not contain an Apple Shortcuts workflow."},
		{"unrelated binary plist", unrelated, plist.BinaryFormat, "This property list does not contain an Apple Shortcuts workflow."},
		{"header without action array", baseTestHeader(), plist.XMLFormat, "This property list does not contain an Apple Shortcuts workflow."},
		{"empty Shortcut", emptyWorkflow, plist.XMLFormat, ""},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			var data = buildNativePlistBytes(t, fixture.root, fixture.format)
			var response = decompileForMobilePreservingWorkflow(data, fixture.name)
			if response.OK != (fixture.wantError == "") || response.Error != fixture.wantError {
				t.Fatalf("mobile import result: ok=%v error=%q, want error=%q", response.OK, response.Error, fixture.wantError)
			}
			if fixture.wantError != "" && response.Source != "" {
				t.Fatal("rejected file produced Cherri source")
			}

			var dir = t.TempDir()
			var input = filepath.Join(dir, "input.plist")
			if err := os.WriteFile(input, data, 0644); err != nil {
				t.Fatal(err)
			}
			for _, fidelity := range []string{"lossless", "hybrid", "semantic"} {
				t.Run(fidelity, func(t *testing.T) {
					var output = filepath.Join(dir, fidelity+".cherri")
					var result, err = ExecuteImportPipeline(ImportOptions{
						InputPath: input, OutputPath: output, Mode: "v2", Fidelity: fidelity,
					})
					if fixture.wantError == "" {
						if err != nil || result.FinalSource == "" {
							t.Fatalf("could not import an empty Shortcut: %v", err)
						}
						return
					}
					if err == nil || err.Error() != fixture.wantError || result != nil {
						t.Fatalf("CLI import got error %v, want %q", err, fixture.wantError)
					}
					if _, err = os.Stat(output); !os.IsNotExist(err) {
						t.Fatalf("rejected file must leave no Cherri output: %v", err)
					}
				})
			}
		})
	}
}

func TestP15R06MobileWorkspaceImportBuildsV2(t *testing.T) {
	var wait = map[string]any{
		"WFWorkflowClientVersion":              "3036.0.4",
		"WFWorkflowMinimumClientVersion":       uint64(900),
		"WFWorkflowMinimumClientVersionString": "900",
		"WFWorkflowTypes":                      []any{},
		"WFWorkflowActions": []any{map[string]any{
			"WFWorkflowActionIdentifier": "is.workflow.actions.wait",
			"WFWorkflowActionParameters": map[string]any{"WFDelayTime": uint64(7)},
		}},
	}
	var empty = deepClonePlistMap(wait)
	empty["WFWorkflowActions"] = []any{}
	const mode = string(MobileCompileModeV2)
	for _, fixture := range []struct {
		name string
		root map[string]any
	}{
		{"Wait 7", wait},
		{"Empty Shortcut", empty},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			var raw = buildNativePlistBytes(t, fixture.root, plist.XMLFormat)
			var imported = decompileForMobileWorkspace(raw, fixture.name)
			if !imported.OK || imported.Mode != mode || imported.Source == "" {
				t.Fatalf("workspace import did not produce V2 source: %+v", imported)
			}

			var request, err = json.Marshal(mobileDocumentCompileRequest{
				Source:       imported.Source,
				Name:         fixture.name,
				Mode:         mode,
				BuildProfile: BuildProfileDebug,
				Document:     &mobileDocumentContext{DocumentID: "6717e199-6f91-45c4-8ed7-9a12cb4b1770", Revision: 1},
			})
			if err != nil {
				t.Fatal(err)
			}
			var compiled = compileDocumentForMobile(string(request))
			if !compiled.OK || compiled.Mode != mode || compiled.PlistBase64 == "" {
				t.Fatalf("building imported V2 workspace source failed: %+v", compiled)
			}
			var data, decodeErr = base64.StdEncoding.DecodeString(compiled.PlistBase64)
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			var actual, parseErr = decodeShortcutRawMap(data)
			if parseErr != nil {
				t.Fatal(parseErr)
			}
			if !plistValuesStrictlyEqual(fixture.root, actual) {
				t.Fatalf("workspace Build changed the Shortcut at %s", firstPlistDiffPath(fixture.root, actual, ""))
			}
		})
	}

	var unrelated = buildNativePlistBytes(t, map[string]any{"CFBundleIdentifier": "com.example.app"}, plist.XMLFormat)
	var rejected = decompileForMobileWorkspace(unrelated, "Info")
	if rejected.OK || rejected.Mode != mode || rejected.Source != "" || rejected.Error != "This property list does not contain an Apple Shortcuts workflow." {
		t.Fatalf("workspace import accepted or misclassified an unrelated plist: %+v", rejected)
	}
}
