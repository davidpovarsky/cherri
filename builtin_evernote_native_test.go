package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/testfixture"
	"howett.net/plist"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestAppleBuiltinEvernoteNamedFamily(t *testing.T) {
	for _, tc := range []appleBuiltinCompileCase{
		{name: "create", callable: "createEvernoteNote", identifier: "is.workflow.actions.evernote.new", legacy: `createEvernoteNote(ShortcutInput, "Synthetic note")`, v2: `createEvernoteNote(ShortcutInput, title: "Synthetic note")`, explicit: map[string]any{"WFEvernoteNoteTitle": "Synthetic note"}, inputKey: "WFInput", inputKind: "attachment"},
		{name: "append", callable: "appendToEvernote", identifier: "is.workflow.actions.evernote.append", legacy: `appendToEvernote(ShortcutInput, "Synthetic note", "Prepend")`, v2: `appendToEvernote(ShortcutInput, title: "Synthetic note", mode: "Prepend")`, explicit: map[string]any{"WFEvernoteNotesTitleSearch": "Synthetic note", "WFEvernoteWriteMode": "Prepend"}, inputKey: "WFInput", inputKind: "attachment"},
		{name: "query", callable: "getEvernoteNotes", identifier: "is.workflow.actions.evernote.get", legacy: `getEvernoteNotes("Synthetic", 3)`, v2: `getEvernoteNotes("Synthetic", count: 3)`, explicit: map[string]any{"WFEvernoteNotesTitleSearch": "Synthetic", "WFEvernoteNotesCount": 3}},
		{name: "link", callable: "getEvernoteNoteLink", identifier: "is.workflow.actions.evernote.getlink", legacy: `getEvernoteNoteLink(ShortcutInput, true)`, v2: `getEvernoteNoteLink(ShortcutInput, inAppLink: true)`, explicit: map[string]any{"WFEvernoteShareInAppLink": true}, inputKey: "WFInput", inputKind: "attachment"},
		{name: "delete", callable: "deleteEvernoteNotes", identifier: "is.workflow.actions.evernote.delete", legacy: `deleteEvernoteNotes(ShortcutInput)`, v2: `deleteEvernoteNotes(ShortcutInput)`, inputKey: "WFInput", inputKind: "attachment"},
	} {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				source := tc.v2
				if legacy {
					source = tc.legacy
				}
				root, err := compileHybridSource(source+"\n", legacy)
				if err != nil {
					t.Fatal(err)
				}
				if err = appleBuiltinGraphError(root, tc, legacy); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestAppleBuiltinEvernoteDynamicEnumImport(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			source := "appendToEvernote(ShortcutInput, mode: ShortcutInput)\n"
			if legacy {
				source = "appendToEvernote(ShortcutInput, nil, ShortcutInput)\n"
			}
			root, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			params := root["WFWorkflowActions"].([]any)[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
			want := trelloTestAttachment("ExtensionInput")
			if !plistValuesStrictlyEqual(params["WFEvernoteWriteMode"], want) {
				t.Fatalf("dynamic enum did not use original attachment: %+v", params)
			}
			for _, o := range p15NativeImportRoundTrip(t, "evernote-dynamic-enum", root, plist.XMLFormat, plist.BinaryFormat) {
				if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) == 0 || o.plan.Decisions[0].Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, "appendToEvernote(")) {
					t.Fatalf("dynamic enum lost verified natural import: %+v\n%s", o.plan, o.source)
				}
			}
		})
	}
}
func appleEvernoteCompileCases() []appleBuiltinCompileCase {
	return []appleBuiltinCompileCase{
		{name: "query_zero", callable: "getEvernoteNotes", identifier: "is.workflow.actions.evernote.get", legacy: "getEvernoteNotes(nil, 0)", v2: "getEvernoteNotes(count: 0)", explicit: map[string]any{"WFEvernoteNotesCount": 0}},
		{name: "query_decimal", callable: "getEvernoteNotes", identifier: "is.workflow.actions.evernote.get", legacy: "getEvernoteNotes(nil, 2.5)", v2: "getEvernoteNotes(count: 2.5)", explicit: map[string]any{"WFEvernoteNotesCount": 2.5}},

		{name: "create_minimal", callable: "createEvernoteNote", identifier: "is.workflow.actions.evernote.new", legacy: "createEvernoteNote(ShortcutInput)", v2: "createEvernoteNote(ShortcutInput)", inputKey: "WFInput", inputKind: "attachment"},
		{name: "create_empty_title", callable: "createEvernoteNote", identifier: "is.workflow.actions.evernote.new", legacy: "createEvernoteNote(ShortcutInput, \"\")", v2: "createEvernoteNote(ShortcutInput, title: \"\")", explicit: map[string]any{"WFEvernoteNoteTitle": ""}, inputKey: "WFInput", inputKind: "attachment"},
		{name: "create_dynamic_title", callable: "createEvernoteNote", identifier: "is.workflow.actions.evernote.new", legacy: "createEvernoteNote(ShortcutInput, CurrentDate)", v2: "createEvernoteNote(ShortcutInput, title: CurrentDate)", explicit: map[string]any{"WFInput": trelloTestAttachment("ExtensionInput"), "WFEvernoteNoteTitle": trelloTestText("CurrentDate")}},
		{name: "append_minimal", callable: "appendToEvernote", identifier: "is.workflow.actions.evernote.append", legacy: "appendToEvernote(ShortcutInput)", v2: "appendToEvernote(ShortcutInput)", inputKey: "WFInput", inputKind: "attachment"},
		{name: "append_explicit_default", callable: "appendToEvernote", identifier: "is.workflow.actions.evernote.append", legacy: "appendToEvernote(ShortcutInput, nil, \"Append\")", v2: "appendToEvernote(ShortcutInput, mode: \"Append\")", explicit: map[string]any{"WFEvernoteWriteMode": "Append"}, inputKey: "WFInput", inputKind: "attachment"},
		{name: "append_empty_title_prepend", callable: "appendToEvernote", identifier: "is.workflow.actions.evernote.append", legacy: "appendToEvernote(ShortcutInput, \"\", \"Prepend\")", v2: "appendToEvernote(ShortcutInput, title: \"\", mode: \"Prepend\")", explicit: map[string]any{"WFEvernoteNotesTitleSearch": "", "WFEvernoteWriteMode": "Prepend"}, inputKey: "WFInput", inputKind: "attachment"},
		{name: "append_mode_gap", callable: "appendToEvernote", identifier: "is.workflow.actions.evernote.append", legacy: "appendToEvernote(ShortcutInput, nil, \"Prepend\")", v2: "appendToEvernote(ShortcutInput, mode: \"Prepend\")", explicit: map[string]any{"WFEvernoteWriteMode": "Prepend"}, inputKey: "WFInput", inputKind: "attachment"},
		{name: "append_dynamic_title", callable: "appendToEvernote", identifier: "is.workflow.actions.evernote.append", legacy: "appendToEvernote(ShortcutInput, ShortcutInput)", v2: "appendToEvernote(ShortcutInput, title: ShortcutInput)", explicit: map[string]any{"WFInput": trelloTestAttachment("ExtensionInput")}, inputKey: "WFEvernoteNotesTitleSearch", inputKind: "text"},
		{name: "query_title", callable: "getEvernoteNotes", identifier: "is.workflow.actions.evernote.get", legacy: "getEvernoteNotes(\"חיפוש 📝\")", v2: "getEvernoteNotes(\"חיפוש 📝\")", explicit: map[string]any{"WFEvernoteNotesTitleSearch": "חיפוש 📝"}},
		{name: "query_empty_title", callable: "getEvernoteNotes", identifier: "is.workflow.actions.evernote.get", legacy: "getEvernoteNotes(\"\")", v2: "getEvernoteNotes(\"\")", explicit: map[string]any{"WFEvernoteNotesTitleSearch": ""}},
		{name: "query_count_gap", callable: "getEvernoteNotes", identifier: "is.workflow.actions.evernote.get", legacy: "getEvernoteNotes(nil, 3)", v2: "getEvernoteNotes(count: 3)", explicit: map[string]any{"WFEvernoteNotesCount": 3}},
		{name: "query_explicit_default", callable: "getEvernoteNotes", identifier: "is.workflow.actions.evernote.get", legacy: "getEvernoteNotes(nil, 1)", v2: "getEvernoteNotes(count: 1)", explicit: map[string]any{"WFEvernoteNotesCount": 1}},
		{name: "query_dynamic_title", callable: "getEvernoteNotes", identifier: "is.workflow.actions.evernote.get", legacy: "getEvernoteNotes(ShortcutInput)", v2: "getEvernoteNotes(ShortcutInput)", inputKey: "WFEvernoteNotesTitleSearch", inputKind: "text"},
		{name: "query_dynamic_count", callable: "getEvernoteNotes", identifier: "is.workflow.actions.evernote.get", legacy: "getEvernoteNotes(nil, ShortcutInput)", v2: "getEvernoteNotes(count: ShortcutInput)", inputKey: "WFEvernoteNotesCount", inputKind: "attachment"},
		{name: "link_omitted", callable: "getEvernoteNoteLink", identifier: "is.workflow.actions.evernote.getlink", legacy: "getEvernoteNoteLink(ShortcutInput)", v2: "getEvernoteNoteLink(ShortcutInput)", inputKey: "WFInput", inputKind: "attachment"},
		{name: "link_explicit_false", callable: "getEvernoteNoteLink", identifier: "is.workflow.actions.evernote.getlink", legacy: "getEvernoteNoteLink(ShortcutInput, false)", v2: "getEvernoteNoteLink(ShortcutInput, inAppLink: false)", explicit: map[string]any{"WFEvernoteShareInAppLink": false}, inputKey: "WFInput", inputKind: "attachment"},
		{name: "link_dynamic_bool", callable: "getEvernoteNoteLink", identifier: "is.workflow.actions.evernote.getlink", legacy: "getEvernoteNoteLink(ShortcutInput, ShortcutInput)", v2: "getEvernoteNoteLink(ShortcutInput, inAppLink: ShortcutInput)", explicit: map[string]any{"WFInput": trelloTestAttachment("ExtensionInput")}, inputKey: "WFEvernoteShareInAppLink", inputKind: "attachment"},
		{name: "delete_input", callable: "deleteEvernoteNotes", identifier: "is.workflow.actions.evernote.delete", legacy: "deleteEvernoteNotes(ShortcutInput)", v2: "deleteEvernoteNotes(ShortcutInput)", inputKey: "WFInput", inputKind: "attachment"},
	}
}

func TestAppleBuiltinEvernoteCatalog(t *testing.T) {
	var fixture struct {
		Source struct {
			RuntimeExecuted bool
			Files           map[string]struct{ Path, SHA256 string }
		}
		Actions map[string]struct {
			ActionClass string
			IsMissing   bool
			Parameters  []struct {
				Key, Class, StateClass        string
				VariableTypes, PossibleStates []string
			}
			UninstantiatedDefinitions []struct{ Key, Class string }
		}
	}
	raw, err := os.ReadFile("tests/apple-builtin-evernote-metadata-20261205.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source.RuntimeExecuted || len(fixture.Source.Files) != 2 {
		t.Fatal("native evidence scope changed")
	}
	for _, pin := range fixture.Source.Files {
		b, err := testfixture.Archived(pin.Path)
		if err != nil {
			t.Fatal(err)
		}
		h := sha256.Sum256(b)
		if hex.EncodeToString(h[:]) != pin.SHA256 {
			t.Fatalf("native evidence changed: %s", pin.Path)
		}
	}
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	uninstantiated := 0
	for _, tc := range []struct {
		name, id, class    string
		names, keys, types []string
		required           int
	}{
		{"createEvernoteNote", "is.workflow.actions.evernote.new", "WFEvernoteCreateAction", []string{"content", "title"}, []string{"WFInput", "WFEvernoteNoteTitle"}, []string{"variable", "text"}, 1},
		{"appendToEvernote", "is.workflow.actions.evernote.append", "WFEvernoteAppendAction", []string{"content", "title", "mode"}, []string{"WFInput", "WFEvernoteNotesTitleSearch", "WFEvernoteWriteMode"}, []string{"variable", "text", "text"}, 1},
		{"getEvernoteNotes", "is.workflow.actions.evernote.get", "WFEvernoteGetNotesAction", []string{"title", "count"}, []string{"WFEvernoteNotesTitleSearch", "WFEvernoteNotesCount"}, []string{"text", "number"}, 0},
		{"getEvernoteNoteLink", "is.workflow.actions.evernote.getlink", "WFEvernoteGetLinkAction", []string{"notes", "inAppLink"}, []string{"WFInput", "WFEvernoteShareInAppLink"}, []string{"variable", "bool"}, 1},
		{"deleteEvernoteNotes", "is.workflow.actions.evernote.delete", "WFEvernoteDeleteAction", []string{"notes"}, []string{"WFInput"}, []string{"variable"}, 1},
	} {
		uninstantiated += len(fixture.Actions[tc.id].UninstantiatedDefinitions)
		t.Run(tc.name, func(t *testing.T) {
			got, ok := catalog[tc.name]
			native, found := fixture.Actions[tc.id]
			typed, typedOK := schema.DefaultRegistry().LookupAction(tc.name)
			if !ok || !found || !typedOK || native.IsMissing || native.ActionClass != tc.class || got.ShortcutIdentifier != tc.id || typed.AppleIdentifier != tc.id ||
				!got.Builtin || got.AppIntent != nil || typed.AppIntent != nil || got.Category != "documents" || got.Subcategory != "Evernote" ||
				len(got.Parameters) != len(tc.keys) || len(typed.Parameters) != len(tc.keys) || len(native.Parameters) != len(tc.keys) {
				t.Fatal("catalog/schema/native contract diverged")
			}
			if tc.name == "deleteEvernoteNotes" {
				if got.OutputType != "" {
					t.Fatalf("delete advertises output %q", got.OutputType)
				}
			} else if got.OutputType != "variable" {
				t.Fatal("native content output lost")
			}
			for i, key := range tc.keys {
				p, sp := got.Parameters[i], typed.Parameters[i]
				found := false
				var enumeration []string
				for _, np := range native.Parameters {
					if np.Key == key {
						found = true
						enumeration = np.PossibleStates
						if np.StateClass == "" || !slices.Contains(np.VariableTypes, "ActionOutput") {
							t.Fatal("missing native state evidence")
						}
					}
				}
				if !found || p.Name != tc.names[i] || p.Key != key || p.Type != tc.types[i] || p.Optional != (i >= tc.required) || p.Default != nil || p.Literal || p.Reference ||
					sp.Label != tc.names[i] || sp.WireKey != key || sp.RawType != tc.types[i] || sp.Optional != p.Optional || sp.DefaultValue != nil || sp.Literal || sp.Reference ||
					!slices.Equal(p.EnumValues, enumeration) || !slices.Equal(sp.EnumValues, enumeration) {
					t.Fatalf("parameter %s diverged: %+v", key, p)
				}
			}
			for _, opaque := range native.UninstantiatedDefinitions {
				for _, p := range got.Parameters {
					if p.Key == opaque.Key {
						t.Fatalf("unobserved picker exposed: %s", opaque.Key)
					}
				}
			}
		})
	}
	if uninstantiated != 5 {
		t.Fatalf("uninstantiated notebook/tag boundary changed: %d", uninstantiated)
	}
}

func TestAppleBuiltinEvernoteCompileAndRoundTrip(t *testing.T) {
	for _, tc := range appleEvernoteCompileCases() {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				source := tc.v2
				if legacy {
					source = tc.legacy
				}
				root, err := compileHybridSource(source+"\n", legacy)
				if err != nil {
					t.Fatal(err)
				}
				if err = appleBuiltinGraphError(root, tc, legacy); err != nil {
					t.Fatal(err)
				}
				for _, o := range p15NativeImportRoundTrip(t, "evernote-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
					if err = appleBuiltinGraphError(o.compiled, tc, legacy); err != nil {
						t.Fatal(err)
					}
					if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) == 0 || o.plan.Decisions[0].Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, tc.callable+"(")) {
						t.Fatalf("supported parameter lost named import: %+v\n%s", o.plan, o.source)
					}
				}
			})
		}
	}
}

func TestAppleBuiltinEvernoteWorkflowReferences(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			source := "let note = createEvernoteNote(ShortcutInput, title: \"Synthetic note\")\nlet appended = appendToEvernote(ShortcutInput, title: \"Synthetic note\", mode: \"Prepend\")\nlet found = getEvernoteNotes(\"Synthetic\", count: 3)\nlet link = getEvernoteNoteLink(note, inAppLink: true)\ngetEvernoteNoteLink(appended)\ndeleteEvernoteNotes(found)\ngetVariable(link)\n"
			if legacy {
				source = "const note = createEvernoteNote(ShortcutInput, \"Synthetic note\")\nconst appended = appendToEvernote(ShortcutInput, \"Synthetic note\", \"Prepend\")\nconst found = getEvernoteNotes(\"Synthetic\", 3)\nconst link = getEvernoteNoteLink(note, true)\ngetEvernoteNoteLink(appended)\ndeleteEvernoteNotes(found)\ngetVariable(link)\n"
			}
			root, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			requireEvernoteWorkflow(t, root, legacy)
			for _, o := range p15NativeImportRoundTrip(t, "evernote-workflow", root, plist.XMLFormat, plist.BinaryFormat) {
				requireEvernoteWorkflow(t, o.compiled, legacy)
				if o.fidelity == "hybrid" {
					for i := 0; i < 6; i++ {
						if o.plan == nil || o.plan.Decisions[i].Classification != "NATURAL_VERIFIED" {
							t.Fatalf("native workflow step %d lost named import", i)
						}
					}
				}
			}
		})
	}
}

func requireEvernoteWorkflow(t *testing.T, root map[string]any, legacy bool) {
	t.Helper()
	rows, ok := root["WFWorkflowActions"].([]any)
	want := []string{"evernote.new", "evernote.append", "evernote.get", "evernote.getlink", "evernote.getlink", "evernote.delete", "getvariable"}
	if !legacy {
		want = append(want, "nothing")
	}
	if !ok || len(rows) != len(want) {
		t.Fatalf("unexpected action count: %d", len(rows))
	}
	params := make([]map[string]any, len(rows))
	for i, row := range rows {
		a := row.(map[string]any)
		if a["WFWorkflowActionIdentifier"] != "is.workflow.actions."+want[i] {
			t.Fatalf("action %d changed: %+v", i, a)
		}
		params[i], _ = a["WFWorkflowActionParameters"].(map[string]any)
	}
	for _, e := range []struct {
		consumer, producer int
		key                string
	}{{3, 0, "WFInput"}, {4, 1, "WFInput"}, {5, 2, "WFInput"}, {6, 3, "WFVariable"}} {
		p, _ := params[e.consumer][e.key].(map[string]any)
		v, _ := p["Value"].(map[string]any)
		id, _ := params[e.producer]["UUID"].(string)
		if id == "" || p["WFSerializationType"] != "WFTextTokenAttachment" || v["Type"] != "ActionOutput" || v["OutputUUID"] != id {
			t.Fatalf("reference %d.%s -> %d changed: %+v", e.consumer, e.key, e.producer, p)
		}
	}
	if _, present := params[4]["WFEvernoteShareInAppLink"]; present {
		t.Fatal("omitted link default was injected")
	}
	if params[1]["WFEvernoteWriteMode"] != "Prepend" || params[3]["WFEvernoteShareInAppLink"] != true {
		t.Fatal("workflow parameter changed")
	}
}

func TestAppleBuiltinEvernoteContentLiterals(t *testing.T) {
	for _, name := range []string{"createEvernoteNote", "appendToEvernote"} {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", name, legacy), func(t *testing.T) {
				root, err := compileHybridSource(name+"(\"Synthetic content\")\n", legacy)
				if err != nil {
					t.Fatal(err)
				}
				check := func(value map[string]any) {
					var producer, consumer map[string]any
					for _, row := range value["WFWorkflowActions"].([]any) {
						a := row.(map[string]any)
						id := a["WFWorkflowActionIdentifier"]
						p, _ := a["WFWorkflowActionParameters"].(map[string]any)
						if id == "is.workflow.actions.gettext" {
							producer = p
						}
						if id == "is.workflow.actions.evernote.new" || id == "is.workflow.actions.evernote.append" {
							consumer = p
						}
					}
					if producer == nil || consumer == nil || producer["WFTextActionText"] != "Synthetic content" {
						t.Fatal("content literal was not lowered through the original text producer")
					}
					p, _ := consumer["WFInput"].(map[string]any)
					v, _ := p["Value"].(map[string]any)
					if producer["UUID"] == nil || p["WFSerializationType"] != "WFTextTokenAttachment" || v["Type"] != "ActionOutput" || v["OutputUUID"] != producer["UUID"] {
						t.Fatal("literal content lost its producer reference")
					}
				}
				check(root)
				for _, o := range p15NativeImportRoundTrip(t, "evernote-literal-"+name, root, plist.XMLFormat, plist.BinaryFormat) {
					check(o.compiled)
				}
			})
		}
	}
}

func TestAppleBuiltinEvernoteInvalidArguments(t *testing.T) {
	for _, tc := range []struct{ name, bad, control string }{
		{"create_missing", "createEvernoteNote()", "createEvernoteNote(ShortcutInput)"},
		{"create_nil", "createEvernoteNote(nil)", "createEvernoteNote(ShortcutInput)"},
		{"create_ask", "createEvernoteNote(Ask)", "createEvernoteNote(ShortcutInput)"},
		{"append_nil", "appendToEvernote(nil)", "appendToEvernote(ShortcutInput)"},
		{"append_ask", "appendToEvernote(Ask)", "appendToEvernote(ShortcutInput)"},
		{"mode_unknown", "appendToEvernote(ShortcutInput, nil, \"append\")", "appendToEvernote(ShortcutInput, nil, \"Append\")"},
		{"mode_current_date", "appendToEvernote(ShortcutInput, nil, CurrentDate)", "appendToEvernote(ShortcutInput, nil, ShortcutInput)"},
		{"count_bool", "getEvernoteNotes(nil, true)", "getEvernoteNotes(nil, 3)"},
		{"count_clipboard", "getEvernoteNotes(nil, Clipboard)", "getEvernoteNotes(nil, ShortcutInput)"},
		{"link_missing", "getEvernoteNoteLink()", "getEvernoteNoteLink(ShortcutInput)"},
		{"link_nil", "getEvernoteNoteLink(nil)", "getEvernoteNoteLink(ShortcutInput)"},
		{"link_literal", "getEvernoteNoteLink(\"Synthetic note\")", "getEvernoteNoteLink(ShortcutInput)"},
		{"link_dictionary", "getEvernoteNoteLink({\"id\":\"synthetic\"})", "getEvernoteNoteLink(ShortcutInput)"},
		{"link_ask", "getEvernoteNoteLink(Ask)", "getEvernoteNoteLink(ShortcutInput)"},
		{"link_bool_text", "getEvernoteNoteLink(ShortcutInput, \"true\")", "getEvernoteNoteLink(ShortcutInput, true)"},
		{"link_bool_current_date", "getEvernoteNoteLink(ShortcutInput, CurrentDate)", "getEvernoteNoteLink(ShortcutInput, true)"},
		{"delete_missing", "deleteEvernoteNotes()", "deleteEvernoteNotes(ShortcutInput)"},
		{"delete_nil", "deleteEvernoteNotes(nil)", "deleteEvernoteNotes(ShortcutInput)"},
		{"delete_literal", "deleteEvernoteNotes(\"Synthetic note\")", "deleteEvernoteNotes(ShortcutInput)"},
		{"delete_dictionary", "deleteEvernoteNotes({\"id\":\"synthetic\"})", "deleteEvernoteNotes(ShortcutInput)"},
		{"delete_list", "deleteEvernoteNotes([\"Synthetic note\"])", "deleteEvernoteNotes(ShortcutInput)"},
		{"delete_ask", "deleteEvernoteNotes(Ask)", "deleteEvernoteNotes(ShortcutInput)"},
	} {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				mode := string(MobileCompileModeV2)
				if legacy {
					mode = string(MobileCompileModeLegacy)
				}
				good := compileForMobileMode(tc.control+"\n", "Evernote positive control", mode, false)
				if !good.OK || good.PlistBase64 == "" {
					t.Fatalf("positive control failed: %s", good.Error)
				}
				bad := compileForMobileMode(tc.bad+"\n", "Evernote negative control", mode, false)
				if bad.OK || bad.Error == "" || bad.Mode != mode || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
					t.Fatalf("invalid source escaped boundary: %+v", bad)
				}
			})
		}
	}
}

func TestAppleBuiltinEvernoteOpaqueNativeFieldsStayExact(t *testing.T) {
	for _, tc := range []struct {
		name, source, key string
		value             any
	}{
		{"create_notebook", "createEvernoteNote(ShortcutInput)", "WFEvernoteNotebook", map[string]any{"name": "Synthetic notebook", "future": []any{false, int64(0), ""}}},
		{"create_tags", "createEvernoteNote(ShortcutInput)", "WFEvernoteTags", []any{"Synthetic", ""}},
		{"append_notebook", "appendToEvernote(ShortcutInput)", "WFEvernoteNotesNotebookName", "Synthetic notebook"},
		{"query_tags", "getEvernoteNotes(\"Synthetic\")", "WFEvernoteNotesTags", []any{"Synthetic*", ""}},
		{"query_notebook", "getEvernoteNotes(\"Synthetic\")", "WFEvernoteNotesNotebookName", map[string]any{"future": false}},
		{"future_mode", "appendToEvernote(ShortcutInput)", "WFEvernoteWriteMode", "FutureMode"},
		{"historical_enum_text", "appendToEvernote(ShortcutInput)", "WFEvernoteWriteMode", trelloTestText("ExtensionInput")},
		{"saved_note_record", "getEvernoteNoteLink(ShortcutInput)", "WFInput", map[string]any{"guid": "synthetic-local-only", "title": "Synthetic note"}},
		{"unknown_field", "getEvernoteNoteLink(ShortcutInput)", "FutureEvernoteField", map[string]any{"empty": []any{}, "bool": false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := compileHybridSource(tc.source+"\n", true)
			if err != nil {
				t.Fatal(err)
			}
			root["WFWorkflowActions"].([]any)[0].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)[tc.key] = tc.value
			for _, o := range p15NativeImportRoundTrip(t, "evernote-opaque-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
				if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) != 1 || o.plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK") {
					t.Fatal("unobserved native field was reinterpreted")
				}
			}
		})
	}
}

func TestAppleBuiltinEvernoteAbsentAndEmptyParameters(t *testing.T) {
	for _, present := range []bool{false, true} {
		t.Run(fmt.Sprintf("present_%t", present), func(t *testing.T) {
			root, err := compileHybridSource("getEvernoteNotes()\n", true)
			if err != nil {
				t.Fatal(err)
			}
			action := root["WFWorkflowActions"].([]any)[0].(map[string]any)
			if present {
				action["WFWorkflowActionParameters"] = map[string]any{}
			} else {
				delete(action, "WFWorkflowActionParameters")
			}
			for _, o := range p15NativeImportRoundTrip(t, "evernote-presence", root, plist.XMLFormat, plist.BinaryFormat) {
				got := o.compiled["WFWorkflowActions"].([]any)[0].(map[string]any)
				params, exists := got["WFWorkflowActionParameters"]
				if exists != present || (exists && !plistValuesStrictlyEqual(params, map[string]any{})) {
					t.Fatal("whole parameter dictionary presence changed")
				}
				if !present && o.fidelity == "hybrid" && (o.plan == nil || o.plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK") {
					t.Fatal("Trello-only presence witness broadened into Evernote")
				}
			}
		})
	}
}

func TestAppleBuiltinEvernoteRetainedNativeStates(t *testing.T) {
	dir := "docs/apple-runtime/evidence/builtins-evernote-20261205/native-state-02/"
	var receipt struct {
		RuntimeExecuted bool   `json:"runtime_executed"`
		BinarySHA256    string `json:"binary_sha256"`
		Commands        []struct {
			Name string
			Exit *int
		}
		Files map[string]struct {
			SHA256 string
			Bytes  int64
		}
	}
	raw, err := testfixture.Archived(dir + "receipt.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.RuntimeExecuted || receipt.BinarySHA256 != "5302b4171c6c15fa913952eb39501ec4a7f1c58ec9d58ea0f25e2bf1bbb4c349" || len(receipt.Commands) != 4 || len(receipt.Files) != 21 {
		t.Fatal("native producer scope changed")
	}
	for _, c := range receipt.Commands {
		if c.Exit == nil || *c.Exit != 0 {
			t.Fatalf("native producer command failed: %s", c.Name)
		}
	}
	for name, pin := range receipt.Files {
		b, err := testfixture.Archived(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		h := sha256.Sum256(b)
		if int64(len(b)) != pin.Bytes || hex.EncodeToString(h[:]) != pin.SHA256 {
			t.Fatalf("native evidence changed: %s", name)
		}
	}
	var states []struct {
		Name, Identifier, Error string
		IsMissing               bool
		Submitted, Serialized   map[string]any
		Validity                map[string]bool
	}
	raw, err = testfixture.Archived(dir + "native-output.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &states); err != nil {
		t.Fatal(err)
	}
	if len(states) != 13 {
		t.Fatalf("native case count %d != 13", len(states))
	}
	observations, compiledFields := 0, 0
	for _, c := range states {
		observations += len(c.Submitted)
		if strings.HasPrefix(c.Name, "compiled_workflow_") {
			compiledFields += len(c.Submitted)
		}
		t.Run(c.Name, func(t *testing.T) {
			if c.Error != "" || c.IsMissing || len(c.Submitted) != len(c.Validity) || !plistValuesStrictlyEqual(c.Submitted, c.Serialized) {
				t.Fatalf("native state rejected or changed compiler wire: %+v", c)
			}
			for key, valid := range c.Validity {
				if !valid {
					t.Fatalf("native parameter invalid: %s", key)
				}
			}
		})
	}
	if observations != 20 || compiledFields != 10 {
		t.Fatalf("native coverage changed: %d observations, %d main workflow fields", observations, compiledFields)
	}
}
