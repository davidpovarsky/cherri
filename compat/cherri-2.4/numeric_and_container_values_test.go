package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"howett.net/plist"
)

func compiledActions(t *testing.T, source string) []map[string]any {
	t.Helper()
	var file = filepath.Join(t.TempDir(), "values.cherri")
	if err := os.WriteFile(file, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	var output = compileInSubprocess(t, file)
	var data, err = os.ReadFile(strings.TrimSuffix(file, ".cherri") + "_unsigned.shortcut")
	if err != nil {
		t.Fatal(err, output)
	}
	var workflow struct{ WFWorkflowActions []map[string]any }
	if _, err = plist.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	return workflow.WFWorkflowActions
}

// Apple compares numbers only when it knows that the value is a number.
func TestNumericConditionsConvertUnknownValues(t *testing.T) {
	for source, converts := range map[string]bool{
		"@n = 4\n@m = @n\nif @m > 3 {\n    show(\"yes\")\n}\n":                 false,
		"@t = \"4\"\nconst n = number(@t)\nif n > 3 {\n    show(\"yes\")\n}\n": false,
		"@n: number\n@t = \"4\"\n@n = @t\nif @n > 3 {\n    show(\"yes\")\n}\n": true,
	} {
		var found bool
		for _, action := range compiledActions(t, source) {
			if text := fmt.Sprint(action); strings.HasSuffix(action["WFWorkflowActionIdentifier"].(string), ".conditional") {
				found = found || strings.Contains(text, "WFNumberContentItem")
			}
		}
		if found != converts {
			t.Errorf("%s: converts to a number: %t", source, found)
		}
	}
}

// Apple turns a dictionary in a text field into text. Quotes still ask for that.
func TestVariablesFillWholeDictionaryFields(t *testing.T) {
	var actions = compiledActions(t, `@inner = {"a": 1}
@items: array
@items += "x"
@outer = {"d": @inner, "l": @items, "in": {"list": [@inner]}, "t": "{@inner}"}
show("{@outer}")
`)
	var text string
	for _, action := range actions {
		if strings.HasSuffix(action["WFWorkflowActionIdentifier"].(string), ".dictionary") {
			text = fmt.Sprint(action)
		}
	}
	if strings.Count(text, "WFDictionarySubstitutableParameterState") != 2 || strings.Count(text, "WFArraySubstitutableParameterState") != 1 ||
		strings.Count(text, "attachmentsByRange") != 1 {
		t.Error(text)
	}
}

// Shortcuts stops when a function asks for an argument that was not sent.
func TestOmittedArgumentsAreNotRead(t *testing.T) {
	var actions = compiledActions(t, `function greet(text name, text salutation = "Hello") {
    output("{@salutation} {@name}")
}
const g = greet("Dana")
show("{g}")
`)
	var guarded bool
	for _, action := range actions {
		var params, _ = action["WFWorkflowActionParameters"].(map[string]any)
		switch text := fmt.Sprint(params); {
		case strings.HasSuffix(action["WFWorkflowActionIdentifier"].(string), ".conditional"):
			guarded = guarded || strings.Contains(text, "greet_arg_count")
		case strings.Contains(text, "greet_arg_2") && params["WFItemIndex"] != nil && !guarded:
			t.Error("the second argument is read without checking that it was sent")
		}
	}
	if !guarded {
		t.Error("the number of arguments is not checked")
	}
}
