package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"howett.net/plist"
)

func TestNativeRecoveryOriginalControlStatementOrigins(t *testing.T) {
	for _, fixture := range []struct{ name, source, statement, identifier string }{
		{"empty_if_singleton", "if true {\n}", "if true {\n}", "is.workflow.actions.conditional"},
		{"empty_if_document_start", "if true {\n}\nshow(\"later\")", "if true {\n}", "is.workflow.actions.conditional"},
		{"empty_repeat", "repeat 2 {\n}\n", "repeat 2 {\n}", "is.workflow.actions.repeat.count"},
		{"empty_each", "for _ in [\"א\"] {\n}\n", "for _ in [\"א\"] {\n}", "is.workflow.actions.repeat.each"},
		{"empty_menu", "menu(\"בחר\") {\ncase \"א\" {\n}\ncase \"ב\" {\n}\n}\n", "menu(\"בחר\") {\ncase \"א\" {\n}\ncase \"ב\" {\n}\n}", "is.workflow.actions.choosefrommenu"},
		{"nested_empty", "if true {\n  repeat 2 {\n  }\n  show(\"inside\")\n}\n", "repeat 2 {\n  }", "is.workflow.actions.repeat.count"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			current := nextNestedPreviewRequest(t, fixture.source, 3, "v2", nil)
			actions := nextNestedPreviewRequire(t, current, fixture.source, 3)
			found := 0
			for _, entry := range current.PreviewSourceMap.Entries {
				if entry.ActionIdentifier != fixture.identifier || fmt.Sprint(actions[entry.ActionIndex].WFWorkflowActionParameters["WFControlFlowMode"]) != "0" {
					continue
				}
				statement := recoveryStatement(t, entry)
				if statement == nil || statement.Start < 0 || statement.End > len(fixture.source) || statement.Start >= statement.End {
					t.Fatal("authored control has no original statement span")
				}
				if fixture.source[statement.Start:statement.End] != fixture.statement {
					continue
				}
				if entry.Function != nil || len(entry.Parameters) != 0 {
					t.Fatal("control statement acquired scalar/function edit permission")
				}
				request := nextNestedEditRequest(t, fixture.source, current, entry.ActionIndex, "WFControlFlowMode", "2", 3)
				if ok, preserved, message := nextNestedEdit(t, request); ok || preserved != fixture.source || !strings.Contains(message, "read-only") {
					t.Fatal("control provenance granted scalar marker editing")
				}
				found++
			}
			if found != 1 {
				t.Fatalf("original authored control has %d origins, want one", found)
			}
		})
	}
}

func TestNativeRecoveryControlProvenanceNeverMarksGeneratedControls(t *testing.T) {
	source := "copy region { if true { wait(1) } }\npaste region\npaste region\nfunction helper() -> Void { repeat 2 { wait(3) } }\nhelper()\nif false {\n}\n"
	result := nextNestedPreviewRequest(t, source, 3, "v2", nil)
	actions := nextNestedPreviewRequire(t, result, source, 3)
	found := 0
	for _, entry := range result.PreviewSourceMap.Entries {
		if _, control := actions[entry.ActionIndex].WFWorkflowActionParameters["WFControlFlowMode"]; !control {
			continue
		}
		statement := recoveryStatement(t, entry)
		if statement == nil || source[statement.Start:statement.End] != "if false {\n}" || entry.Function != nil || len(entry.Parameters) != 0 {
			t.Fatal("generated/copy/function control acquired authored structural ownership")
		}
		found++
	}
	if found != 1 {
		t.Fatalf("want only original top-level empty control, found %d", found)
	}
}

func TestNativeRecoveryAngleLiteralCanContinueEditingAfterRecompile(t *testing.T) {
	for _, source := range []string{"show(\"<שלום 👩‍💻>\")", "show(r\"<raw שלום>\")", "show(\"<\\\"quoted\\\">\")"} {
		t.Run(source, func(t *testing.T) {
			current := nextNestedPreviewRequest(t, source, 3, "v2", nil)
			nextNestedPreviewRequire(t, current, source, 3)
			var selected *previewSourceEntry
			for i := range current.PreviewSourceMap.Entries {
				e := &current.PreviewSourceMap.Entries[i]
				if e.ActionIdentifier == "is.workflow.actions.showresult" && len(e.Parameters) == 1 {
					selected = e
				}
			}
			if selected == nil {
				t.Fatal("authored angle literal lost scalar authorization after compile")
			}
			ok, changed, message := nextNestedEdit(t, nextNestedEditRequest(t, source, current, selected.ActionIndex, "Text", "\"<first>\"", 3))
			if !ok || changed != "show(\"<first>\")" {
				t.Fatalf("first literal edit: %v %s %q", ok, message, changed)
			}
			rebuilt := nextNestedPreviewRequest(t, changed, 3, "v2", nil)
			nextNestedPreviewRequire(t, rebuilt, changed, 3)
			ok, second, message := nextNestedEdit(t, nextNestedEditRequest(t, changed, rebuilt, selected.ActionIndex, "Text", "\"<second>\"", 3))
			if !ok || second != "show(\"<second>\")" {
				t.Fatalf("second literal edit: %v %s %q", ok, message, second)
			}
		})
	}
}

func TestNativeRecoveryAnglePolicyKeepsOldVersionsAndNonliteralValuesReadOnly(t *testing.T) {
	for _, version := range []int{1, 2} {
		source := "show(\"<literal>\")"
		result := nextNestedPreviewRequest(t, source, version, "v2", nil)
		nextNestedPreviewRequire(t, result, source, version)
		if len(result.PreviewSourceMap.Entries) != 0 {
			t.Fatalf("version %d angle protection changed", version)
		}
	}
	for _, source := range []string{
		"let message = \"<literal>\"\nshow(message)",
		"show(f\"<literal>\")",
		"native.action(\"is.workflow.actions.showresult\", {\"Text\": \"<literal>\"})",
	} {
		result := nextNestedPreviewRequest(t, source, 3, "v2", nil)
		nextNestedPreviewRequire(t, result, source, 3)
		for _, entry := range result.PreviewSourceMap.Entries {
			if entry.ActionIdentifier == "is.workflow.actions.showresult" && len(entry.Parameters) != 0 {
				encoded, _ := json.Marshal(entry)
				t.Fatalf("nonliteral/native escape acquired angle literal permission: %s %s", source, encoded)
			}
		}
	}
}

func TestNativeRecoveryControlAndLiteralMetadataPreservesNativeBytes(t *testing.T) {
	for _, source := range []string{
		"if true {\n}", "repeat 2 {\n}\n", "for _ in [\"א\"] {\n}\n",
		"menu(\"בחר\") {\ncase \"א\" {\n}\n}\n",
		"if true {\n  repeat 2 {\n  }\n}\n", "show(\"<שלום>\")", "show(r\"<raw>\")",
	} {
		old := nextFunctionPreviewCompile(t, source, 1)
		current := nextFunctionPreviewCompile(t, source, 3)
		if !old.OK || !current.OK {
			t.Fatalf("original source fixture rejected: %s / %s", old.Error, current.Error)
		}
		if old.PlistBase64 != current.PlistBase64 {
			t.Fatal("control/literal provenance changed native graph bytes")
		}
		for _, entry := range old.PreviewSourceMap.Entries {
			if entry.Statement != nil {
				t.Fatal("old source-map contract acquired v3 metadata")
			}
		}
	}
}

func TestNativeRecoveryControlAndLiteralEntriesShareScalarAuthorization(t *testing.T) {
	source := "if true {\n}\nshow(\"a<b>\")"
	original := source
	for _, value := range []string{"a<b>c", "a<b>", "", "<שלום>"} {
		current := nextNestedPreviewRequest(t, source, 3, "v2", nil)
		nextNestedPreviewRequire(t, current, source, 3)
		controlCount, selected := 0, -1
		for _, entry := range current.PreviewSourceMap.Entries {
			if entry.ActionIdentifier == "is.workflow.actions.conditional" {
				controlCount++
				if entry.Statement == nil || entry.Parameters == nil || len(entry.Parameters) != 0 {
					t.Fatal("control entry must retain original statement and JSON [] parameters")
				}
			}
			if entry.ActionIdentifier == "is.workflow.actions.showresult" && len(entry.Parameters) == 1 {
				selected = entry.ActionIndex
			}
		}
		if controlCount != 1 || selected < 0 {
			t.Fatal("mixed map lost the original control or scalar")
		}
		expression := strconv.Quote(value)
		ok, next, message := nextNestedEdit(t, nextNestedEditRequest(t, source, current, selected, "Text", expression, 3))
		expected := "if true {\n}\nshow(" + expression + ")"
		if !ok || next != expected {
			t.Fatalf("mixed map rejected valid literal: %v %s %q", ok, message, next)
		}
		source = next
		if value == "a<b>" && source != original {
			t.Fatal("restored authored bytes differ")
		}
	}
}

func TestNativeRecoveryAngleLiteralRequiresExactActualWireValue(t *testing.T) {
	source := "show(\"<authored>\")"
	current := nextNestedPreviewRequest(t, source, 3, "v2", nil)
	nextNestedPreviewRequire(t, current, source, 3)
	if len(current.PreviewSourceMap.Entries) != 1 || len(current.PreviewSourceMap.Entries[0].Parameters) != 1 {
		t.Fatal("original authored literal missing")
	}
	selected := current.PreviewSourceMap.Entries[0].ActionIndex
	raw, err := base64.StdEncoding.DecodeString(current.PlistBase64)
	if err != nil {
		t.Fatal(err)
	}
	workflow, err := decodeShortcutRawMap(raw)
	if err != nil {
		t.Fatal(err)
	}
	actions := workflow["WFWorkflowActions"].([]any)
	parameters := actions[selected].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
	parameters["Text"] = "<different native value>"
	encoded, err := plist.Marshal(workflow, plist.XMLFormat)
	if err != nil {
		t.Fatal(err)
	}
	current.PlistBase64 = base64.StdEncoding.EncodeToString(encoded)
	current.PreviewSourceMap.PlistSHA256 = previewBytesSHA(encoded)
	current.PreviewSourceMap.IntegritySHA256 = previewMapIntegrity(*current.PreviewSourceMap)
	ok, preserved, message := nextNestedEdit(t, nextNestedEditRequest(t, source, current, selected, "Text", "\"changed\"", 3))
	if ok || preserved != source || !strings.Contains(message, "read-only") {
		t.Fatalf("mismatched original/wire literal accepted: %v %s", ok, message)
	}
}
