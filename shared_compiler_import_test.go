package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"howett.net/plist"
)

// These official tests change when their Legacy import is compiled, and why it is right.
var importedDifferently = map[string]string{
	"calendar":         "an output that nothing uses has a UUID, which moves the numbers of the next ones",
	"date-comparisons": "a constant called CurrentDate is written with the type of the date of the same name",
	"definitions":      "the shortcut that runs itself has the name it was imported with",
	"documents":        "ours adds the App Intent descriptor to Append to Note",
	"dropbox":          "ours writes the default write mode",
	"enum":             "ours writes the app that makes the FaceTime call",
	"functions":        "0.0 is read as 0",
	"import-questions": "ours keeps the text the question replaces",
	"include":          "the shortcut that runs itself has the name it was imported with",
	"menus":            "a menu item that is a variable is written as an attachment",
	"nil":              "a repeat count of nothing is left out",
	"numbers":          "5 + x is one Calculate action instead of Calculate Expression",
	"prompt":           "ours writes the default input type",
	"raw-action":       "ours writes the default cancel button",
	"types":            "0.0 is read as 0",
}

// The readable V2 import of these official tests does not compile. V2 is
// stricter, and their exact import does.
var notReadableV2 = map[string]string{
	"control-flow-output": "a variable that only blocks assign is read after them",
	"numbers":             "a dictionary value is added to without saying that it is a number",
}

// TestReadableImportOfOfficialShortcuts imports every shortcut of the official
// compiler's tests as readable source, and compiles that source again.
// KEEP=directory writes what it compared.
func TestReadableImportOfOfficialShortcuts(t *testing.T) {
	var paths, err = filepath.Glob(filepath.Join(sharedCompilerModule, "tests", "*.cherri"))
	if err != nil || len(paths) == 0 {
		t.Fatal(err, "no official tests")
	}
	var official = buildOfficialCompiler(t)
	var temporary = t.TempDir()
	var compiled = make([][]byte, len(paths))
	sharedParityEach(len(paths), func(index int) {
		var source, err = os.ReadFile(paths[index])
		if err == nil {
			compiled[index], err = compileOfficialIn(sharedCompilerModule, official, filepath.Join(temporary, filepath.Base(paths[index])), string(source))
		}
		if err != nil {
			t.Logf("not compiled: %v", err)
		}
	})

	for _, mode := range []string{"legacy", "v2"} {
		var imported, recompiled, identical int
		for index, path := range paths {
			if compiled[index] == nil {
				continue // It is part of another test, or one that has to fail.
			}
			imported++
			var name = strings.TrimSuffix(filepath.Base(path), ".cherri")
			resetCompilerStateFully()
			var source = decompileForMobileWithOptions(compiled[index], name, mode, "semantic")
			if !source.OK {
				t.Errorf("%s: %s import fails: %s", name, mode, source.Error)
				continue
			}
			if directory := os.Getenv("KEEP"); directory != "" {
				os.WriteFile(filepath.Join(directory, name+"."+mode), []byte(source.Source), 0o600)
			}
			resetCompilerStateFully()
			var response = compileForMobileMode(source.Source, name, mode, false)
			if !response.OK {
				if reason := notReadableV2[name]; mode == "v2" && reason != "" {
					t.Logf("%s: %s: %s", name, reason, response.Error)
					continue
				}
				t.Errorf("%s: its %s source does not compile: %s", name, mode, response.Error)
				continue
			}
			recompiled++
			var data, _ = base64.StdEncoding.DecodeString(response.PlistBase64)
			if directory := os.Getenv("KEEP"); directory != "" {
				os.WriteFile(filepath.Join(directory, name+"."+mode+".plist"), data, 0o600)
				os.WriteFile(filepath.Join(directory, name+".plist"), compiled[index], 0o600)
			}
			var got, want = importedMeaning(sharedParityActions(t, data)), importedMeaning(sharedParityActions(t, compiled[index]))
			if reflect.DeepEqual(got, want) {
				identical++
			} else {
				var difference = sharedParityDifference("", got, want)
				// V2 writes a variable that is assigned once as a constant, which has other actions.
				if mode == "legacy" && importedDifferently[name] == "" {
					t.Errorf("%s: its import changes %s", name, difference)
				}
				t.Logf("%s: %s changes %s", name, mode, difference)
			}
		}
		t.Logf("%s: %d imported, %d compile again, %d identical", mode, imported, recompiled, identical)
	}
}

// importedMeaning drops the differences Shortcuts does not see: a variable on
// its own or as all of a text, a number or its digits, a plain menu item or list
// item, a value left out or empty, and the UUID of an output nothing uses.
func importedMeaning(value any) any {
	switch value := value.(type) {
	case map[string]any:
		if actions, isWorkflow := value["actions"].([]any); isWorkflow {
			var used, _ = json.Marshal(value)
			for _, action := range actions {
				if parameters, _ := action.(map[string]any)["WFWorkflowActionParameters"].(map[string]any); parameters != nil {
					if id, _ := parameters["UUID"].(string); strings.Count(string(used), `"`+id+`"`) == 1 {
						delete(parameters, "UUID")
					}
				}
			}
		}
		// Shortcuts reads these the same as when they are missing.
		if value["WFContentPredicateBoundedDate"] == false {
			delete(value, "WFContentPredicateBoundedDate")
		}
		delete(value, "PropertyUserInfo")
		if value["WFMenuItemTitle"] == value["WFMenuItemAttributedTitle"] {
			delete(value, "WFMenuItemAttributedTitle")
		}
		for key := range value {
			value[key] = importedMeaning(value[key])
			var list, isList = value[key].([]any)
			if value[key] == nil || value[key] == "" || (isList && len(list) == 0) {
				delete(value, key)
			}
		}
		if text, _ := value["Value"].(map[string]any); text != nil && text["string"] == ObjectReplaceCharStr {
			var attachments, _ = text["attachmentsByRange"].(map[string]any)
			if attachment := attachments["{0, 1}"]; attachment != nil {
				return map[string]any{"Value": attachment, "WFSerializationType": "WFTextTokenAttachment"}
			}
		}
		if len(value) == 2 && value["WFItemType"] == "0" && value["WFValue"] != nil {
			return value["WFValue"]
		}
	case []any:
		for index := range value {
			value[index] = importedMeaning(value[index])
		}
	case int64, float64:
		return fmt.Sprint(value)
	}
	return value
}

// TestLegacyActionsFoundByImports covers what compiled wrongly before imports were compared.
func TestLegacyActionsFoundByImports(t *testing.T) {
	var compile = func(source string) []ShortcutAction {
		t.Helper()
		resetCompilerStateFully()
		var response = compileForMobileMode(source, "Imports", "legacy", false)
		if !response.OK {
			t.Fatal(response.Error)
		}
		var data, _ = base64.StdEncoding.DecodeString(response.PlistBase64)
		var shortcut Shortcut
		if _, err := plist.Unmarshal(data, &shortcut); err != nil {
			t.Fatal(err)
		}
		return shortcut.WFWorkflowActions
	}

	t.Run("an unnamed output does not share the UUID of a constant", func(t *testing.T) {
		var actions = compile("@items = list(\"a\")\nconst List = list(\"b\")\nfor item in List {\n    show(\"{@item}\")\n}\n")
		var seen = make(map[any]bool)
		for _, action := range actions {
			var id = action.WFWorkflowActionParameters["UUID"]
			if id != nil && seen[id] {
				t.Fatalf("two actions have the output %v", id)
			}
			seen[id] = true
		}
	})

	t.Run("parentheses are not split between operands", func(t *testing.T) {
		for _, action := range compile("@base = 1\n@sum = (@base + 1)\nshow(\"{@sum}\")\n") {
			if action.WFWorkflowActionIdentifier == "is.workflow.actions.math" {
				t.Fatalf("written as %v", action.WFWorkflowActionParameters)
			}
		}
	})

	t.Run("an operand keeps its type", func(t *testing.T) {
		var actions = compile("const text = text(\"3\")\n@sum = 1\n@sum = @sum + text.number\nshow(\"{@sum}\")\n")
		if written, _ := json.Marshal(actions); !strings.Contains(string(written), "WFNumberContentItem") {
			t.Fatalf("the operand has no type: %s", written)
		}
	})

	t.Run("a raw action keeps native values", func(t *testing.T) {
		var actions = compile(`rawAction("com.example.action", {"place": {"$native": {"isCurrentLocation": true}}, "days": {"$native": ["monday"]}})` + "\n")
		var parameters = actions[0].WFWorkflowActionParameters
		if !reflect.DeepEqual(parameters["place"], map[string]any{"isCurrentLocation": true}) || !reflect.DeepEqual(parameters["days"], []any{"monday"}) {
			t.Fatalf("written as %v", parameters)
		}
	})

	t.Run("else if", func(t *testing.T) {
		var modes []string
		for _, action := range compile("#define version 27\n@n = 2\nif @n == 1 {\n    show(\"one\")\n} else if @n == 2 {\n    show(\"two\")\n} else {\n    show(\"other\")\n}\n") {
			if action.WFWorkflowActionIdentifier == "is.workflow.actions.conditional" {
				modes = append(modes, fmt.Sprint(action.WFWorkflowActionParameters["WFControlFlowMode"], action.WFWorkflowActionParameters["WFCondition"] != nil))
			}
		}
		if got := strings.Join(modes, ", "); got != "0 true, 1 true, 1 false, 2 false" {
			t.Fatalf("written as %s", got)
		}
	})
}
