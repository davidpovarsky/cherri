package shortcutcompare

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func compiledLabelFixture(t *testing.T) (map[string]any, map[string]any, string, string) {
	t.Helper()
	var root = filepath.Join("testdata", "compiled-generated-labels")
	var load = func(name string) map[string]any {
		var document, err = LoadShortcutDocument(filepath.Join(root, name+".shortcut"))
		if err != nil {
			t.Fatal(err)
		}
		return document
	}
	var read = func(name string) string {
		var data, err = os.ReadFile(filepath.Join(root, name+".cherri"))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	return load("legacy"), load("v2"), read("legacy"), read("v2")
}

func compiledLabelParams(d map[string]any, index int) map[string]any {
	return d["WFWorkflowActions"].([]any)[index].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
}

func compiledLabelVisit(value any, visit func(map[string]any)) {
	switch node := value.(type) {
	case map[string]any:
		visit(node)
		for _, child := range node {
			compiledLabelVisit(child, visit)
		}
	case []any:
		for _, child := range node {
			compiledLabelVisit(child, visit)
		}
	}
}

func compiledUUIDLabel(t *testing.T, document map[string]any) map[string]any {
	t.Helper()
	var found map[string]any
	compiledLabelVisit(document, func(node map[string]any) {
		if found == nil && node["Type"] == "ActionOutput" && node["OutputName"] != nil && node["OutputName"] == node["OutputUUID"] {
			found = node
		}
	})
	if found == nil {
		t.Fatal("captured real compiler output has no generated UUID label")
	}
	return found
}

func TestCompiledGeneratedLabelsKeepCompleteHeterogeneousGraph(t *testing.T) {
	var a, b, sourceA, sourceB = compiledLabelFixture(t)
	var beforeA, beforeB = deepCloneMap(a), deepCloneMap(b)
	if CompareDocuments(a, b).Equal {
		t.Fatal("strict original comparison unexpectedly removed generated labels")
	}
	if !reflect.DeepEqual(NormalizeDocumentForParity(a), a) || !reflect.DeepEqual(NormalizeDocumentForParity(b), b) {
		t.Fatal("heterogeneous append sequence no longer retains its fail-closed numeric witness")
	}
	var result = CompareCompiledDocumentsNormalized(a, b, sourceA, sourceB)
	if !result.Equal {
		t.Fatalf("source-qualified generated labels differ: %+v", result.Differences)
	}
	if !reflect.DeepEqual(beforeA, a) || !reflect.DeepEqual(beforeB, b) {
		t.Fatal("comparison changed original compiler artifacts")
	}
}

func TestCompiledGeneratedLabelsRejectCausalChanges(t *testing.T) {
	var mutations = map[string]func(*testing.T, map[string]any){
		"literal_text":           func(t *testing.T, d map[string]any) { compiledLabelParams(d, 8)["WFTextActionText"] = "changed" },
		"number_type":            func(t *testing.T, d map[string]any) { compiledLabelParams(d, 4)["WFNumberActionNumber"] = "12.5" },
		"number_value":           func(t *testing.T, d map[string]any) { compiledLabelParams(d, 4)["WFNumberActionNumber"] = 99.0 },
		"wrong_reference_label":  func(t *testing.T, d map[string]any) { compiledUUIDLabel(t, d)["OutputName"] = "authored output" },
		"absent_reference_label": func(t *testing.T, d map[string]any) { delete(compiledUUIDLabel(t, d), "OutputName") },
		"empty_reference_label":  func(t *testing.T, d map[string]any) { compiledUUIDLabel(t, d)["OutputName"] = "" },
		"foreign_reference": func(t *testing.T, d map[string]any) {
			var n = compiledUUIDLabel(t, d)
			n["OutputUUID"], n["OutputName"] = "FOREIGN", "FOREIGN"
		},
		"retargeted_reference": func(t *testing.T, d map[string]any) {
			var n = compiledUUIDLabel(t, d)
			var id = compiledLabelParams(d, 4)["UUID"]
			n["OutputUUID"], n["OutputName"] = id, id
		},
		"duplicate_producer": func(t *testing.T, d map[string]any) {
			compiledLabelParams(d, 4)["UUID"] = compiledLabelParams(d, 2)["UUID"]
		},
		"inline_reference_disagrees": func(t *testing.T, d map[string]any) {
			var id = compiledLabelParams(d, 8)["UUID"]
			compiledLabelVisit(d, func(n map[string]any) {
				if n["Type"] == "ActionOutput" && n["OutputUUID"] == id {
					n["OutputName"] = "wrong"
				}
			})
		},
		"authored_custom_output": func(t *testing.T, d map[string]any) {
			var p = compiledLabelParams(d, 9)
			var id = p["UUID"]
			p["CustomOutputName"] = "authored renamed output"
			compiledLabelVisit(d, func(n map[string]any) {
				if n["Type"] == "ActionOutput" && n["OutputUUID"] == id {
					n["OutputName"] = "authored renamed output"
				}
			})
		},
		"literal_uuid_looking_text": func(t *testing.T, d map[string]any) {
			compiledLabelParams(d, 8)["WFTextActionText"] = compiledLabelParams(d, 8)["UUID"]
		},
		"extra_parameter":      func(t *testing.T, d map[string]any) { compiledLabelParams(d, 4)["unrecognized"] = false },
		"extra_workflow_field": func(t *testing.T, d map[string]any) { d["UnrecognizedField"] = false },
		"action_order":         func(t *testing.T, d map[string]any) { var a = d["WFWorkflowActions"].([]any); a[2], a[4] = a[4], a[2] },
		"action_removed": func(t *testing.T, d map[string]any) {
			var a = d["WFWorkflowActions"].([]any)
			d["WFWorkflowActions"] = append(a[:4], a[5:]...)
		},
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			var a, b, sourceA, sourceB = compiledLabelFixture(t)
			mutate(t, b)
			if CompareCompiledDocumentsNormalized(a, b, sourceA, sourceB).Equal {
				t.Fatal("accepted changed typed graph or authored label")
			}
		})
	}
}

func TestCompiledGeneratedLabelsRequireOriginalSourceWitness(t *testing.T) {
	var a, b, sourceA, sourceB = compiledLabelFixture(t)
	var inline = compiledLabelParams(a, 8)["CustomOutputName"].(string)
	for name, authored := range map[string]string{
		"missing_source":          "",
		"authored_inline_name":    sourceA + "\n// " + inline,
		"authored_private_prefix": sourceA + "\n// __cherri_inline_",
		"external_include":        sourceA + "\n#include 'other'",
		"raw_native":              sourceA + "\nnative.action(...)",
		"custom_action":           sourceA + "\naction alias(...)",
		"raw_native_escaped_name": sourceA + `
native.action("is.workflow.actions.gettext", {"CustomOutputName":"\u005f_cherri_inline_0123456789abcdef0123456789abcdef"})`,
		"raw_action_escaped_name": sourceA + `
rawAction("is.workflow.actions.gettext", {"CustomOutputName":"\u005f_cherri_inline_0123456789abcdef0123456789abcdef"})`,
		"external_import": sourceA + `
import "other"`,
	} {
		t.Run(name, func(t *testing.T) {
			if CompareCompiledDocumentsNormalized(a, b, authored, sourceB).Equal {
				t.Fatal("accepted unproven generated private label")
			}
			if CompareCompiledDocumentsNormalized(a, b, sourceA, authored).Equal {
				t.Fatal("accepted unproven generated private label from second source")
			}
		})
	}
}
