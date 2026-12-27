package main

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/service"
	"howett.net/plist"
)

func TestImportFinishLosslessEncoding(t *testing.T) {
	for _, format := range []int{plist.XMLFormat, plist.BinaryFormat} {
		_, data := semBuildDocFromActions(t, []any{map[string]any{
			"WFWorkflowActionIdentifier": "is.workflow.actions.gettext",
			"WFWorkflowActionParameters": map[string]any{"WFTextActionText": "before edit"},
		}}, format)
		if format == plist.XMLFormat {
			data = append(data, '\n', '\n')
		}
		for _, mode := range []string{"v2", "legacy"} {
			source := decompileForMobileWithOptions(data, "encoding", mode, "lossless")
			if !source.OK {
				t.Fatal(source.Error)
			}
			compile := func(text string) []byte {
				res := compileForMobileMode(text, "encoding", mode, false)
				if !res.OK {
					t.Fatal(res.Error)
				}
				back, err := base64.StdEncoding.DecodeString(res.PlistBase64)
				if err != nil {
					t.Fatal(err)
				}
				return back
			}
			if !bytes.Equal(data, compile(source.Source)) {
				t.Errorf("%s format %d changed original bytes", mode, format)
			}
			edited := strings.Replace(source.Source, "before edit", "after edit", 1)
			doc, err := DecodeNativeShortcutDocument(compile(edited))
			if err != nil || doc.Actions[0].Parameters["WFTextActionText"] != "after edit" {
				t.Fatalf("%s failed to honor edited action: %v", mode, err)
			}
		}
	}
}

func TestImportFinishLegacyTokens(t *testing.T) {
	for _, s := range []string{"const x = 2", "#include 'basic'", "text('raw')", `menu "choose" { }`, "repeat n for 1 { }", "rawAction(\"x\")", "@x = 1"} {
		if !usesLegacyImportSyntax(s) {
			t.Errorf("missed %s", s)
		}
	}
	if usesLegacyImportSyntax(`text("const 'a' @x rawAction()") // #include`) {
		t.Error("inspected literal data")
	}
}

func TestImportFinishPreviewRejectsInputChanges(t *testing.T) {
	original := baseTestHeader()
	original["WFWorkflowActions"] = []any{map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext", "WFWorkflowActionParameters": map[string]any{"WFTextActionText": "text"}}}
	original["WFWorkflowTypes"] = []any{"NCWidget"}
	for _, key := range []string{"WFWorkflowTypes", "WFWorkflowInputContentItemClasses"} {
		edited := deepClonePlistMap(original)
		edited[key] = []any{"FutureSurface"}
		if equivalentTextPreview(deepClonePlistMap(original), edited) {
			t.Errorf("discarded %s", key)
		}
	}
}

func TestImportFinishNaturalActions(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"discarded calculation", "let a = 1\nlet b = a + 5\n"},
		{"unicode output", "let שלום = text(\"x\")\nshow(שלום)\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := CompileSourceToPlist("sample.cherri", tc.src)
			if err != nil {
				t.Fatal(err)
			}
			doc, err := DecodeNativeShortcutDocument(data)
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range []string{"hybrid", "semantic"} {
				result := decompileForMobileWithOptions(data, "sample", "v2", f)
				if !result.OK {
					t.Fatal(result.Error)
				}
				if strings.Contains(result.Source, "native.action(") {
					t.Errorf("%s left a known action raw", f)
				}
				if tc.name == "unicode output" && !strings.Contains(result.Source, "let שלום =") {
					t.Errorf("%s invented a replacement for a valid name", f)
				}
				compiled, err := compileHybridSource(result.Source, false)
				if err != nil || !CompareShortcutDocsFullWorkflowSemantic(doc.RawRoot, compiled).Equal {
					t.Fatalf("changed graph: %v", err)
				}
			}
		})
	}
}

func TestImportFinishRunTarget(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"runSelf(nil)", "runSelf(nil)"},
		{`run("sample")`, `run("sample")`},
	} {
		t.Run(tc.src, func(t *testing.T) {
			compiled := compileForMobileMode(tc.src+"\n", "sample", "legacy", false)
			if !compiled.OK {
				t.Fatal(compiled.Error)
			}
			data, err := base64.StdEncoding.DecodeString(compiled.PlistBase64)
			if err != nil {
				t.Fatal(err)
			}
			res := decompileForMobileWithOptions(data, "sample", "legacy", "semantic")
			if !res.OK || !strings.Contains(res.Source, tc.want) {
				t.Errorf("lost explicit workflow target: %s %s", res.Source, res.Error)
			}
		})
	}
}

func TestImportFinishBoundedEdit(t *testing.T) {
	_, data := semBuildDocFromActions(t, []any{map[string]any{
		"WFWorkflowActionIdentifier": "is.workflow.actions.alert", "WFWorkflowActionParameters": map[string]any{"WFAlertActionTitle": "before", "Unknown": "keep"},
	}}, plist.XMLFormat)
	r := decompileForMobileWithOptions(data, "bounded", "v2", "semantic")
	if !r.OK {
		t.Fatal(r.Error)
	}
	svc := service.NewService(schema.DefaultRegistry())
	for _, label := range []string{"Unknown", "alert"} {
		if _, err := svc.ApplyVisualSourceEdit(r.Source, 0, label, `"bad"`); err == nil {
			t.Errorf("allowed unmapped %s", label)
		}
	}
	updated, err := svc.ApplyVisualSourceEdit(r.Source, 0, "title", `"after"`)
	if err != nil {
		t.Fatal(err)
	}
	if updated != strings.Replace(r.Source, `"before"`, `"after"`, 1) {
		t.Fatal("edited something other than the bounded field")
	}
}

func TestImportFinishNumericToken(t *testing.T) {
	data, err := CompileSourceToPlist("condition.cherri", "let left = 2\nlet right = 4\nif left < right { show(left) }\n")
	if err != nil {
		t.Fatal(err)
	}
	root, err := decodeShortcutRawMap(data)
	if err != nil {
		t.Fatal(err)
	}
	rows := root["WFWorkflowActions"].([]any)
	p := rows[2].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
	prod := rows[1].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
	p["WFNumberValue"] = map[string]any{"WFSerializationType": "WFTextTokenString", "Value": map[string]any{
		"string": "\ufffc", "attachmentsByRange": map[string]any{"{0, 1}": map[string]any{"Type": "ActionOutput", "OutputName": "right", "OutputUUID": prod["UUID"]}},
	}}
	doc, err := DecodeNativeShortcutDocument(buildNativePlistBytes(t, root, plist.XMLFormat))
	if err != nil {
		t.Fatal(err)
	}
	plan, err := PlanHybridImportForMode(doc, "v2")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Decisions[2].Classification != "NATURAL_VERIFIED" {
		t.Fatalf("raw condition: %s %s", plan.Decisions[2].ReasonCode, plan.Decisions[2].DemotionStage)
	}
	src, err := RenderHybridV2Source(doc, plan)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(src, " < right") {
		t.Fatal("missing symbolic right operand")
	}
	edited, err := compileHybridSource(strings.Replace(src, " < right", " < 9", 1), false)
	if err != nil {
		t.Fatal(err)
	}
	if value := edited["WFWorkflowActions"].([]any)[2].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)["WFNumberValue"]; value != float64(9) && value != uint64(9) {
		t.Fatal("restored an edited operand")
	}
}

func TestImportFinishReservedHeader(t *testing.T) {
	var initial = baseTestHeader()
	initial[importProvenanceKey] = map[string]any{"opaque": true}
	initial["WFWorkflowActions"] = []any{map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext", "WFWorkflowActionParameters": map[string]any{"WFTextActionText": "test"}}}
	data := buildNativePlistBytes(t, initial, plist.XMLFormat)
	dir := t.TempDir()
	path := filepath.Join(dir, "in.shortcut")
	out := filepath.Join(dir, "out.cherri")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"semantic", "hybrid", "lossless"} {
		if err := os.WriteFile(out, []byte("keep"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := ExecuteImportPipeline(ImportOptions{InputPath: path, OutputPath: out, Mode: "v2", Fidelity: f}); err == nil {
			t.Errorf("%s silently stripped a private header key", f)
		}
		if got, err := os.ReadFile(out); err != nil || string(got) != "keep" {
			t.Errorf("%s overwrote existing output", f)
		}
	}
}

func TestImportFinishAmbiguousPresenceAfterDelete(t *testing.T) {
	for _, id := range []string{"is.workflow.actions.exit", "is.workflow.actions.nothing"} {
		doc, _ := semBuildDocFromActions(t, []any{
			map[string]any{"WFWorkflowActionIdentifier": id, "WFWorkflowActionParameters": map[string]any{}},
			map[string]any{"WFWorkflowActionIdentifier": id},
		}, plist.XMLFormat)
		plan, err := PlanHybridImportForMode(doc, "v2")
		if err != nil {
			t.Fatal(err)
		}
		source, err := RenderHybridV2Source(doc, plan)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(source), "\n")
		if len(lines) != 3 || plan.Decisions[0].Classification != "NATURAL_VERIFIED" {
			t.Fatalf("expected a header and two calls for %s", id)
		}
		after, err := compileHybridSource(lines[0]+"\n"+lines[2]+"\n", false)
		if err != nil {
			t.Fatal(err)
		}
		if !plistValuesStrictlyEqual(after["WFWorkflowActions"], []any{doc.Actions[1].RawAction}) {
			t.Errorf("%s acquired a parameter dictionary after its twin was deleted", id)
		}
	}
}

func TestImportFinishDuplicateDisplayNames(t *testing.T) {
	data, err := CompileSourceToPlist("sample.cherri", "let first = text(\"a\")\nlet second = text(\"b\")\nshow(f\"🧪{second}{first}\")\n")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := DecodeNativeShortcutDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	xml, err := plist.Marshal(doc.RawRoot, plist.XMLFormat)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"first", "second"} {
		xml = bytes.ReplaceAll(xml, []byte("<string>"+name+"</string>"), []byte("<string>same name</string>"))
	}
	doc, err = DecodeNativeShortcutDocument(xml)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Actions[0].CustomOutputName != "same name" || doc.Actions[1].CustomOutputName != "same name" {
		t.Fatal("invalid duplicate fixture")
	}
	result := decompileForMobileWithOptions(xml, "sample", "v2", "semantic")
	if !result.OK {
		t.Fatal(result.Error)
	}
	back, err := compileHybridSource(result.Source, false)
	if err != nil || !plistValuesStrictlyEqual(doc.RawRoot, back) {
		t.Fatalf("duplicate labels or producer references changed: %v", err)
	}
}

func TestImportFinishStableDeviceTrace(t *testing.T) {
	// Two definitions for one device action expose different result types.
	const id = "is.workflow.actions.filter.notes"
	for i := 0; i < 32; i++ {
		catalog := newDebugCatalog()
		if catalog.Name(id) != "filterNotes" || catalog.OutputType(id) != string(Arr) {
			t.Fatalf("unstable device placeholder for %s: %q (%q)", id, catalog.Name(id), catalog.OutputType(id))
		}
	}
}

func TestImportFinishBareSetIsNotARead(t *testing.T) {
	doc, _ := semBuildDocFromActions(t, []any{
		p15AcceptanceAction("is.workflow.actions.nothing", map[string]any{}),
		p15AcceptanceAction("is.workflow.actions.setvariable", map[string]any{"WFVariableName": "items"}),
	}, plist.XMLFormat)
	plan, err := PlanHybridImportForMode(doc, "v2")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Decisions[1].Classification != "NATURAL_VERIFIED" {
		t.Fatalf("unreadable declaration: %s %s", plan.Decisions[1].ReasonCode, plan.Decisions[1].DemotionStage)
	}
	if _, err := RenderHybridV2Source(doc, plan); err != nil {
		t.Fatal(err)
	}
}

func TestImportFinishOpaqueTransform(t *testing.T) {
	doc, _ := semBuildDocFromActions(t, p15BRG18NativeRoot(false)["WFWorkflowActions"].([]any), plist.XMLFormat)
	plan, err := PlanHybridImportForMode(doc, "v2")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Decisions[4].Classification != "EXACT_NATIVE_FALLBACK" || plan.Decisions[8].Classification != "NATURAL_VERIFIED" {
		t.Fatal("unknown transform must stay attached to its producer, while the plain reference remains editable")
	}
	if _, err := RenderHybridV2Source(doc, plan); err != nil {
		t.Fatal(err)
	}
}

func TestImportClearKeepsConsumersReadable(t *testing.T) {
	const uuid = "8e17500d-5a99-49bc-bcb3-a5d6ef5d9338"
	doc, _ := semBuildDocFromActions(t, []any{
		p15AcceptanceAction("is.workflow.actions.nothing", map[string]any{}),
		p15AcceptanceAction("is.workflow.actions.setvariable", map[string]any{"WFVariableName": "items"}),
		p15AcceptanceAction("is.workflow.actions.gettext", map[string]any{"WFTextActionText": "example", "UUID": uuid, "CustomOutputName": "Synthetic output"}),
		p15AcceptanceAction("is.workflow.actions.appendvariable", map[string]any{"WFVariableName": "items", "WFInput": p15AcceptanceRef(uuid, nil)}),
	}, plist.XMLFormat)
	plan, err := PlanHybridImportForMode(doc, "v2")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Decisions[3].Classification != "NATURAL_VERIFIED" {
		t.Fatalf("lost append after clear: %s %s", plan.Decisions[3].ReasonCode, plan.Decisions[3].DemotionStage)
	}
	if _, err := RenderHybridV2Source(doc, plan); err != nil {
		t.Fatal(err)
	}
}
