package main

import (
	"strings"
	"testing"

	"howett.net/plist"
)

// Change only the native producer's display name and its typed references.
// Literal strings and unrelated output UUIDs are intentionally left untouched.
func nextNestedOutputName(value any, uuid, name string, present bool) {
	switch value := value.(type) {
	case map[string]any:
		if value["Type"] == "ActionOutput" && value["OutputUUID"] == uuid {
			if present {
				value["OutputName"] = name
			} else {
				delete(value, "OutputName")
			}
		}
		for _, child := range value {
			nextNestedOutputName(child, uuid, name, present)
		}
	case []any:
		for _, child := range value {
			nextNestedOutputName(child, uuid, name, present)
		}
	}
}

func TestNEXTRecursiveImportKeepsBoundOutputNamesDuringEdit(t *testing.T) {
	var cases = []struct {
		name             string
		outputName       string
		customPresent    bool
		referencePresent bool
		natural          bool
	}{
		{"authored_name", "report_2026", true, true, true},
		{"opaque_unicode_name", "דוח café \"2026\"", true, true, true},
		{"no_output_names", "", false, false, true},
		{"empty_custom_name", "", true, true, false},
		{"absent_custom_with_named_reference", "payload", false, true, false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var original, _ = nextNestedContainerFixture(t, "nested_dictionary", plist.XMLFormat)
			var root = deepClonePlistMap(original.RawRoot)
			var parameters = root["WFWorkflowActions"].([]any)[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
			var uuid = parameters["UUID"].(string)
			if test.customPresent {
				parameters["CustomOutputName"] = test.outputName
			} else {
				delete(parameters, "CustomOutputName")
			}
			nextNestedOutputName(root, uuid, test.outputName, test.referencePresent)
			var bytes, err = plist.Marshal(root, plist.BinaryFormat)
			if err != nil {
				t.Fatal(err)
			}
			var doc, decodeErr = DecodeNativeShortcutDocument(bytes)
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			var plan, planErr = PlanHybridImportForMode(doc, "v2")
			if planErr != nil {
				t.Fatal(planErr)
			}
			if !test.natural {
				if plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK" {
					t.Fatal("an output-name shape that cannot survive a literal edit was promoted")
				}
				var source, renderErr = RenderHybridV2Source(doc, plan)
				if renderErr != nil {
					t.Fatal(renderErr)
				}
				nextNestedRoundTrip(t, doc, &ImportResult{Mode: "v2", FinalSource: source})
				return
			}
			if plan.Decisions[0].Classification != "NATURAL_VERIFIED" {
				t.Fatalf("representable named Dictionary did not promote: %#v", plan.Decisions[0])
			}
			var source, renderErr = RenderHybridV2Source(doc, plan)
			if renderErr != nil {
				t.Fatal(renderErr)
			}
			if strings.Count(source, `"n": 7`) != 1 {
				t.Fatal("missing unique editable scalar")
			}
			var edited = strings.Replace(source, `"n": 7`, `"n": 8`, 1)
			var compiled, compileErr = CompileSourceToPlist("named_nested_edit.cherri", edited)
			if compileErr != nil {
				t.Fatal(compileErr)
			}
			var actual, actualErr = decodeShortcutRawMap(compiled)
			if actualErr != nil {
				t.Fatal(actualErr)
			}
			var expected = deepClonePlistMap(doc.RawRoot)
			var rows = nextNestedDictionaryValue(t, expected)["Value"].(map[string]any)["WFDictionaryFieldValueItems"].([]any)
			rows[1].(map[string]any)["WFValue"].(map[string]any)["Value"].(map[string]any)["string"] = "8"
			if !plistValuesStrictlyEqual(expected, actual) {
				t.Fatalf("bound name or UUID drifted while editing scalar: %s", firstPlistDiffPath(expected, actual, ""))
			}
		})
	}
}

func TestNEXTRecursiveAuthoredNameWithoutImportIsUnchanged(t *testing.T) {
	var bytes, err = CompileSourceToPlist("authored_dictionary.cherri", "let authored = {\"outer\":{\"n\":7}}\nshow(authored)\n")
	if err != nil {
		t.Fatal(err)
	}
	var doc, decodeErr = DecodeNativeShortcutDocument(bytes)
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	var producer = doc.Actions[0]
	if producer.Identifier != "is.workflow.actions.dictionary" || producer.CustomOutputName != "authored" || producer.UUID == "" {
		t.Fatalf("ordinary authored binding changed: %#v", producer)
	}
	var raw, rawErr = decodeShortcutRawMap(bytes)
	if rawErr != nil {
		t.Fatal(rawErr)
	}
	var references = 0
	var walk func(any)
	walk = func(value any) {
		switch value := value.(type) {
		case map[string]any:
			if value["Type"] == "ActionOutput" && value["OutputUUID"] == producer.UUID {
				references++
				if value["OutputName"] != "authored" {
					t.Fatal("ordinary authored reference name changed")
				}
			}
			for _, child := range value {
				walk(child)
			}
		case []any:
			for _, child := range value {
				walk(child)
			}
		}
	}
	walk(raw)
	if references == 0 {
		t.Fatal("fixture did not exercise the authored output reference")
	}
}

func TestNEXTRecursiveNativeListKeepsAnonymousDictionaryName(t *testing.T) {
	var data, err = CompileSourceToPlist("list_dictionary.cherri", "let namedList = [{\"outer\":{\"n\":7}}]\nshow(namedList)\n")
	if err != nil {
		t.Fatal(err)
	}
	var doc, decodeErr = DecodeNativeShortcutDocument(data)
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	var dictionaries, lists int
	for _, action := range doc.Actions {
		switch action.Identifier {
		case "is.workflow.actions.dictionary":
			dictionaries++
			if action.CustomOutputName != "Dictionary" {
				t.Fatalf("anonymous List element inherited outer binding name: %q", action.CustomOutputName)
			}
		case "is.workflow.actions.list":
			lists++
			if action.CustomOutputName != "namedList" {
				t.Fatalf("native List lost authored binding: %q", action.CustomOutputName)
			}
		}
	}
	if dictionaries != 1 || lists != 1 {
		t.Fatalf("expected one Dictionary producer and one native List, got %d and %d", dictionaries, lists)
	}
}
