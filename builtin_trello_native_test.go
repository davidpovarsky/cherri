package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/testfixture"
	"howett.net/plist"
)

// These tests compile and import synthetic data. They never execute Trello
// actions, contact Trello, enumerate accounts or mutate boards/lists/cards.
func TestAppleBuiltinTrelloCatalog(t *testing.T) {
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
				Default                       any
				VariableTypes, PossibleStates []string
			}
		}
	}
	raw, err := os.ReadFile("tests/apple-builtin-trello-metadata-20261205.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source.RuntimeExecuted || len(fixture.Source.Files) != 2 {
		t.Fatal("incorrect native observation scope")
	}
	for _, source := range fixture.Source.Files {
		b, err := testfixture.Archived(source.Path)
		if err != nil {
			t.Fatal(err)
		}
		h := sha256.Sum256(b)
		if hex.EncodeToString(h[:]) != source.SHA256 {
			t.Fatalf("native evidence changed: %s", source.Path)
		}
	}
	entries, _ := p15CurrentCatalog(t)
	catalog, err := p15CatalogByName(entries)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, id, class    string
		names, keys, types []string
		required           int
	}{
		{"createTrelloBoard", "is.workflow.actions.trello.add.board", "WFTrelloCreateBoardAction",
			[]string{"name", "description"}, []string{"WFTrelloName", "WFTrelloDescription"}, []string{"text", "text"}, 1},
		{"createTrelloList", "is.workflow.actions.trello.add.list", "WFTrelloCreateListAction",
			[]string{"name", "board", "position"}, []string{"WFTrelloName", "WFTrelloBoard", "WFTrelloPosition"}, []string{"text", "variable", "text"}, 2},
		{"addTrelloCard", "is.workflow.actions.trello.add.card", "WFTrelloAddCardAction",
			[]string{"name", "board", "list", "dueDate", "position", "attachments", "description"},
			[]string{"WFTrelloName", "WFTrelloBoard", "WFTrelloList", "WFTrelloDueDate", "WFTrelloCardPosition", "WFTrelloAttachments", "WFTrelloDescription"},
			[]string{"text", "variable", "variable", "text", "text", "variable", "text"}, 3},
		{"getTrelloItems", "is.workflow.actions.trello.get", "WFTrelloGetItemsAction",
			[]string{"itemType", "board", "list"}, []string{"WFTrelloItemType", "WFTrelloBoard", "WFTrelloList"}, []string{"text", "variable", "variable"}, 0},
		{"getDetailsOfTrelloItem", "is.workflow.actions.properties.trello", "WFContentItemPropertiesAction",
			[]string{"item", "property"}, []string{"WFInput", "WFContentItemPropertyName"}, []string{"variable", "text"}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := catalog[tc.name]
			native, found := fixture.Actions[tc.id]
			typed, typedOK := schema.DefaultRegistry().LookupAction(tc.name)
			if !ok || !found || !typedOK || native.IsMissing || native.ActionClass != tc.class ||
				got.ShortcutIdentifier != tc.id || typed.AppleIdentifier != tc.id ||
				!got.Builtin || got.AppIntent != nil || typed.AppIntent != nil || got.OutputType != "variable" ||
				len(got.Parameters) != len(tc.keys) || len(typed.Parameters) != len(tc.keys) || len(native.Parameters) != len(tc.keys) {
				t.Fatal("catalog, schema and native definitions diverged")
			}
			for i, key := range tc.keys {
				p, sp := got.Parameters[i], typed.Parameters[i]
				var nativeEnum []string
				nativeFound := false
				for _, np := range native.Parameters {
					if np.Key == key {
						nativeFound = true
						nativeEnum = np.PossibleStates
						if !slices.Contains(np.VariableTypes, "ActionOutput") || np.StateClass == "" {
							t.Fatalf("missing native parameter evidence: %s", key)
						}
					}
				}
				if !nativeFound || p.Name != tc.names[i] || p.Key != key || p.Type != tc.types[i] ||
					p.Optional != (i >= tc.required) || p.Default != nil || p.Literal || p.Reference ||
					sp.Label != tc.names[i] || sp.WireKey != key || sp.RawType != tc.types[i] ||
					sp.Optional != p.Optional || sp.DefaultValue != nil || sp.Literal || sp.Reference ||
					!slices.Equal(p.EnumValues, nativeEnum) || !slices.Equal(sp.EnumValues, nativeEnum) {
					t.Fatalf("parameter contract changed: %s %+v", key, p)
				}
				if key == "WFTrelloBoard" || key == "WFTrelloList" || key == "WFTrelloAttachments" || key == "WFInput" {
					if !slices.Equal(sp.AcceptedForms, []string{"attachment(output)", "attachment(variable)"}) {
						t.Fatalf("content parameter advertises non-reference form: %s %+v", key, sp.AcceptedForms)
					}
				}
				if key == "WFTrelloDueDate" && !slices.Equal(sp.AcceptedForms, []string{"literal", "tokenString"}) {
					t.Fatalf("date field carrier metadata changed: %+v", sp.AcceptedForms)
				}
			}
		})
	}
}

func trelloTestAttachment(kind string) map[string]any {
	return map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": kind}}
}

func trelloTestText(kind string) map[string]any {
	return map[string]any{"WFSerializationType": "WFTextTokenString", "Value": map[string]any{"string": "\uFFFC", "attachmentsByRange": map[string]any{"{0, 1}": map[string]any{"Type": kind}}}}
}

func appleTrelloCompileCases() []appleBuiltinCompileCase {
	input := trelloTestAttachment("ExtensionInput")
	return []appleBuiltinCompileCase{
		{name: "board_minimal", callable: "createTrelloBoard", identifier: "is.workflow.actions.trello.add.board", legacy: `createTrelloBoard("Synthetic board")`, v2: `createTrelloBoard("Synthetic board")`, explicit: map[string]any{"WFTrelloName": "Synthetic board"}},
		{name: "board_unicode_description", callable: "createTrelloBoard", identifier: "is.workflow.actions.trello.add.board", legacy: `createTrelloBoard("לוח", "תיאור 📝")`, v2: `createTrelloBoard("לוח", description: "תיאור 📝")`, explicit: map[string]any{"WFTrelloName": "לוח", "WFTrelloDescription": "תיאור 📝"}},
		{name: "board_empty_description", callable: "createTrelloBoard", identifier: "is.workflow.actions.trello.add.board", legacy: `createTrelloBoard("Synthetic board", "")`, v2: `createTrelloBoard("Synthetic board", description: "")`, explicit: map[string]any{"WFTrelloName": "Synthetic board", "WFTrelloDescription": ""}},
		{name: "board_dynamic_name", callable: "createTrelloBoard", identifier: "is.workflow.actions.trello.add.board", legacy: "createTrelloBoard(ShortcutInput)", v2: "createTrelloBoard(ShortcutInput)", inputKey: "WFTrelloName", inputKind: "text"},
		{name: "board_dynamic_description", callable: "createTrelloBoard", identifier: "is.workflow.actions.trello.add.board", legacy: `createTrelloBoard("Synthetic board", ShortcutInput)`, v2: `createTrelloBoard("Synthetic board", description: ShortcutInput)`, explicit: map[string]any{"WFTrelloName": "Synthetic board"}, inputKey: "WFTrelloDescription", inputKind: "text"},
		{name: "list_minimal", callable: "createTrelloList", identifier: "is.workflow.actions.trello.add.list", legacy: `createTrelloList("Synthetic list", ShortcutInput)`, v2: `createTrelloList("Synthetic list", board: ShortcutInput)`, explicit: map[string]any{"WFTrelloName": "Synthetic list"}, inputKey: "WFTrelloBoard", inputKind: "attachment"},
		{name: "list_explicit_top", callable: "createTrelloList", identifier: "is.workflow.actions.trello.add.list", legacy: `createTrelloList("Synthetic list", ShortcutInput, "Top")`, v2: `createTrelloList("Synthetic list", board: ShortcutInput, position: "Top")`, explicit: map[string]any{"WFTrelloName": "Synthetic list", "WFTrelloPosition": "Top"}, inputKey: "WFTrelloBoard", inputKind: "attachment"},
		{name: "list_bottom", callable: "createTrelloList", identifier: "is.workflow.actions.trello.add.list", legacy: `createTrelloList("Synthetic list", ShortcutInput, "Bottom")`, v2: `createTrelloList("Synthetic list", board: ShortcutInput, position: "Bottom")`, explicit: map[string]any{"WFTrelloName": "Synthetic list", "WFTrelloPosition": "Bottom"}, inputKey: "WFTrelloBoard", inputKind: "attachment"},
		{name: "list_dynamic_position", callable: "createTrelloList", identifier: "is.workflow.actions.trello.add.list", legacy: `createTrelloList("Synthetic list", ShortcutInput, ShortcutInput)`, v2: `createTrelloList("Synthetic list", board: ShortcutInput, position: ShortcutInput)`, explicit: map[string]any{"WFTrelloName": "Synthetic list", "WFTrelloBoard": input}, inputKey: "WFTrelloPosition", inputKind: "attachment"},
		{name: "card_minimal", callable: "addTrelloCard", identifier: "is.workflow.actions.trello.add.card", legacy: `addTrelloCard("Synthetic card", ShortcutInput, ShortcutInput)`, v2: `addTrelloCard("Synthetic card", board: ShortcutInput, list: ShortcutInput)`, explicit: map[string]any{"WFTrelloName": "Synthetic card", "WFTrelloBoard": input, "WFTrelloList": input}},
		{name: "card_full", callable: "addTrelloCard", identifier: "is.workflow.actions.trello.add.card", legacy: `addTrelloCard("Synthetic card", ShortcutInput, ShortcutInput, "2026-12-07 09:30", "Bottom", ShortcutInput, "Synthetic description")`, v2: `addTrelloCard("Synthetic card", board: ShortcutInput, list: ShortcutInput, dueDate: "2026-12-07 09:30", position: "Bottom", attachments: ShortcutInput, description: "Synthetic description")`, explicit: map[string]any{"WFTrelloName": "Synthetic card", "WFTrelloBoard": input, "WFTrelloList": input, "WFTrelloDueDate": "2026-12-07 09:30", "WFTrelloCardPosition": "Bottom", "WFTrelloAttachments": input, "WFTrelloDescription": "Synthetic description"}},
		{name: "card_dynamic_due_date", callable: "addTrelloCard", identifier: "is.workflow.actions.trello.add.card", legacy: `addTrelloCard("Synthetic card", ShortcutInput, ShortcutInput, CurrentDate)`, v2: `addTrelloCard("Synthetic card", board: ShortcutInput, list: ShortcutInput, dueDate: CurrentDate)`, explicit: map[string]any{"WFTrelloName": "Synthetic card", "WFTrelloBoard": input, "WFTrelloList": input, "WFTrelloDueDate": trelloTestText("CurrentDate")}},
		{name: "card_dynamic_position", callable: "addTrelloCard", identifier: "is.workflow.actions.trello.add.card", legacy: `addTrelloCard("Synthetic card", ShortcutInput, ShortcutInput, nil, ShortcutInput)`, v2: `addTrelloCard("Synthetic card", board: ShortcutInput, list: ShortcutInput, position: ShortcutInput)`, explicit: map[string]any{"WFTrelloName": "Synthetic card", "WFTrelloBoard": input, "WFTrelloList": input}, inputKey: "WFTrelloCardPosition", inputKind: "attachment"},
		{name: "card_omission_gap", callable: "addTrelloCard", identifier: "is.workflow.actions.trello.add.card", legacy: `addTrelloCard("Synthetic card", ShortcutInput, ShortcutInput, nil, nil, nil, "")`, v2: `addTrelloCard("Synthetic card", board: ShortcutInput, list: ShortcutInput, description: "")`, explicit: map[string]any{"WFTrelloName": "Synthetic card", "WFTrelloBoard": input, "WFTrelloList": input, "WFTrelloDescription": ""}},
		{name: "items_default_absent", callable: "getTrelloItems", identifier: "is.workflow.actions.trello.get", legacy: "getTrelloItems()", v2: "getTrelloItems()"},
		{name: "items_explicit_boards", callable: "getTrelloItems", identifier: "is.workflow.actions.trello.get", legacy: `getTrelloItems("Boards")`, v2: `getTrelloItems("Boards")`, explicit: map[string]any{"WFTrelloItemType": "Boards"}},
		{name: "items_lists", callable: "getTrelloItems", identifier: "is.workflow.actions.trello.get", legacy: `getTrelloItems("Lists", ShortcutInput)`, v2: `getTrelloItems("Lists", board: ShortcutInput)`, explicit: map[string]any{"WFTrelloItemType": "Lists"}, inputKey: "WFTrelloBoard", inputKind: "attachment"},
		{name: "items_cards", callable: "getTrelloItems", identifier: "is.workflow.actions.trello.get", legacy: `getTrelloItems("Cards", ShortcutInput, ShortcutInput)`, v2: `getTrelloItems("Cards", board: ShortcutInput, list: ShortcutInput)`, explicit: map[string]any{"WFTrelloItemType": "Cards", "WFTrelloBoard": input, "WFTrelloList": input}},
		{name: "items_inactive_references", callable: "getTrelloItems", identifier: "is.workflow.actions.trello.get", legacy: `getTrelloItems("Boards", ShortcutInput, ShortcutInput)`, v2: `getTrelloItems("Boards", board: ShortcutInput, list: ShortcutInput)`, explicit: map[string]any{"WFTrelloItemType": "Boards", "WFTrelloBoard": input, "WFTrelloList": input}},
		{name: "items_dynamic_type", callable: "getTrelloItems", identifier: "is.workflow.actions.trello.get", legacy: "getTrelloItems(ShortcutInput)", v2: "getTrelloItems(ShortcutInput)", inputKey: "WFTrelloItemType", inputKind: "attachment"},
		{name: "items_optional_first_gap", callable: "getTrelloItems", identifier: "is.workflow.actions.trello.get", legacy: "getTrelloItems(nil, ShortcutInput)", v2: "getTrelloItems(board: ShortcutInput)", inputKey: "WFTrelloBoard", inputKind: "attachment"},
		{name: "details_dynamic_property", callable: "getDetailsOfTrelloItem", identifier: "is.workflow.actions.properties.trello", legacy: "getDetailsOfTrelloItem(ShortcutInput, ShortcutInput)", v2: "getDetailsOfTrelloItem(ShortcutInput, property: ShortcutInput)", explicit: map[string]any{"WFInput": input}, inputKey: "WFContentItemPropertyName", inputKind: "attachment"},
	}
}

func TestAppleBuiltinTrelloCompileAndRoundTrip(t *testing.T) {
	cases := appleTrelloCompileCases()
	for _, property := range []string{"Description", "URL", "Card Due Date", "Card Attachments", "Name"} {
		cases = append(cases, appleBuiltinCompileCase{name: "details_" + strings.ReplaceAll(property, " ", "_"),
			callable: "getDetailsOfTrelloItem", identifier: "is.workflow.actions.properties.trello",
			legacy:   fmt.Sprintf("getDetailsOfTrelloItem(ShortcutInput, %q)", property),
			v2:       fmt.Sprintf("getDetailsOfTrelloItem(ShortcutInput, property: %q)", property),
			explicit: map[string]any{"WFContentItemPropertyName": property}, inputKey: "WFInput", inputKind: "attachment"})
	}
	for _, tc := range cases {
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
				for _, o := range p15NativeImportRoundTrip(t, "trello-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
					if err = appleBuiltinGraphError(o.compiled, tc, legacy); err != nil {
						t.Fatal(err)
					}
					if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) == 0 || o.plan.Decisions[0].Classification != "NATURAL_VERIFIED" || !strings.Contains(o.source, tc.callable+"(")) {
						t.Fatalf("supported Trello action lost named natural import: %+v\n%s", o.plan, o.source)
					}
				}
			})
		}
	}
}

func TestAppleBuiltinTrelloWorkflowReferences(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			source := `let board = createTrelloBoard("Synthetic board")
let list = createTrelloList("Synthetic list", board: board)
let card = addTrelloCard("Synthetic card", board: board, list: list, dueDate: CurrentDate, position: "Bottom")
let cards = getTrelloItems("Cards", board: board, list: list)
let name = getDetailsOfTrelloItem(card, property: "Name")
getVariable(name)
`
			if legacy {
				source = `const board = createTrelloBoard("Synthetic board")
const list = createTrelloList("Synthetic list", board)
const card = addTrelloCard("Synthetic card", board, list, CurrentDate, "Bottom")
const cards = getTrelloItems("Cards", board, list)
const name = getDetailsOfTrelloItem(card, "Name")
getVariable(name)
`
			}
			root, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			requireTrelloWorkflow(t, root, legacy)
			for _, o := range p15NativeImportRoundTrip(t, "trello-workflow", root, plist.XMLFormat, plist.BinaryFormat) {
				requireTrelloWorkflow(t, o.compiled, legacy)
				if o.fidelity == "hybrid" {
					for i := 0; i < 5; i++ {
						if o.plan == nil || o.plan.Decisions[i].Classification != "NATURAL_VERIFIED" {
							t.Fatalf("workflow step %d lost natural import: %+v", i, o.plan)
						}
					}
				}
			}
		})
	}
}

func requireTrelloWorkflow(t *testing.T, root map[string]any, legacy bool) {
	t.Helper()
	rows, ok := root["WFWorkflowActions"].([]any)
	want := []string{"trello.add.board", "trello.add.list", "trello.add.card", "trello.get", "properties.trello", "getvariable"}
	if !legacy {
		want = append(want, "nothing")
	}
	if !ok || len(rows) != len(want) {
		t.Fatalf("workflow action count %d != %d", len(rows), len(want))
	}
	params := make([]map[string]any, len(rows))
	for i, row := range rows {
		a := row.(map[string]any)
		if a["WFWorkflowActionIdentifier"] != "is.workflow.actions."+want[i] {
			t.Fatalf("wrong workflow action %d: %+v", i, a)
		}
		params[i], _ = a["WFWorkflowActionParameters"].(map[string]any)
	}
	for _, edge := range []struct {
		consumer, producer int
		key                string
	}{{1, 0, "WFTrelloBoard"}, {2, 0, "WFTrelloBoard"}, {2, 1, "WFTrelloList"}, {3, 0, "WFTrelloBoard"}, {3, 1, "WFTrelloList"}, {4, 2, "WFInput"}, {5, 4, "WFVariable"}} {
		m, ok := params[edge.consumer][edge.key].(map[string]any)
		v, _ := m["Value"].(map[string]any)
		id, _ := params[edge.producer]["UUID"].(string)
		if !ok || id == "" || m["WFSerializationType"] != "WFTextTokenAttachment" || v["Type"] != "ActionOutput" || v["OutputUUID"] != id {
			t.Fatalf("workflow reference edge %d.%s -> %d changed: %+v", edge.consumer, edge.key, edge.producer, m)
		}
	}
	if !plistValuesStrictlyEqual(params[2]["WFTrelloDueDate"], trelloTestText("CurrentDate")) {
		t.Fatal("date variable lost the original date token string")
	}
	if _, present := params[1]["WFTrelloPosition"]; present {
		t.Fatal("omitted list position was injected")
	}
	if params[2]["WFTrelloCardPosition"] != "Bottom" || params[3]["WFTrelloItemType"] != "Cards" || params[4]["WFContentItemPropertyName"] != "Name" {
		t.Fatal("workflow literal fields changed")
	}
}

func TestAppleBuiltinTrelloRejectsInvalidArguments(t *testing.T) {
	for _, tc := range []struct{ name, bad, control string }{
		{"board_missing", "createTrelloBoard()", `createTrelloBoard("Board")`},
		{"board_nil", "createTrelloBoard(nil)", `createTrelloBoard("Board")`},
		{"list_board_literal", `createTrelloList("List", "Board")`, `createTrelloList("List", ShortcutInput)`},
		{"list_board_dictionary", `createTrelloList("List", {"id":"synthetic"})`, `createTrelloList("List", ShortcutInput)`},
		{"list_board_nil", `createTrelloList("List", nil)`, `createTrelloList("List", ShortcutInput)`},
		{"list_board_clipboard", `createTrelloList("List", Clipboard)`, `createTrelloList("List", ShortcutInput)`},
		{"list_position_unknown", `createTrelloList("List", ShortcutInput, "top")`, `createTrelloList("List", ShortcutInput, "Top")`},
		{"list_position_current_date", `createTrelloList("List", ShortcutInput, CurrentDate)`, `createTrelloList("List", ShortcutInput, "Top")`},
		{"card_list_literal", `addTrelloCard("Card", ShortcutInput, "List")`, `addTrelloCard("Card", ShortcutInput, ShortcutInput)`},
		{"card_list_nil", `addTrelloCard("Card", ShortcutInput, nil)`, `addTrelloCard("Card", ShortcutInput, ShortcutInput)`},
		{"card_attachments_literal", `addTrelloCard("Card", ShortcutInput, ShortcutInput, nil, nil, "file")`, `addTrelloCard("Card", ShortcutInput, ShortcutInput, nil, nil, ShortcutInput)`},
		{"card_attachments_ask", `addTrelloCard("Card", ShortcutInput, ShortcutInput, nil, nil, Ask)`, `addTrelloCard("Card", ShortcutInput, ShortcutInput, nil, nil, ShortcutInput)`},
		{"card_position_unknown", `addTrelloCard("Card", ShortcutInput, ShortcutInput, nil, "Middle")`, `addTrelloCard("Card", ShortcutInput, ShortcutInput, nil, "Bottom")`},
		{"items_unknown", `getTrelloItems("Board")`, `getTrelloItems("Boards")`},
		{"items_list_literal", `getTrelloItems("Cards", ShortcutInput, "List")`, `getTrelloItems("Cards", ShortcutInput, ShortcutInput)`},
		{"details_input_literal", `getDetailsOfTrelloItem("Card", "Name")`, `getDetailsOfTrelloItem(ShortcutInput, "Name")`},
		{"details_input_ask", `getDetailsOfTrelloItem(Ask, "Name")`, `getDetailsOfTrelloItem(ShortcutInput, "Name")`},
		{"details_property_missing", "getDetailsOfTrelloItem(ShortcutInput)", `getDetailsOfTrelloItem(ShortcutInput, "Name")`},
		{"details_property_nil", "getDetailsOfTrelloItem(ShortcutInput, nil)", `getDetailsOfTrelloItem(ShortcutInput, "Name")`},
		{"details_property_unknown", `getDetailsOfTrelloItem(ShortcutInput, "DueDate")`, `getDetailsOfTrelloItem(ShortcutInput, "Card Due Date")`},
	} {
		for _, legacy := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/legacy_%t", tc.name, legacy), func(t *testing.T) {
				mode := string(MobileCompileModeV2)
				if legacy {
					mode = string(MobileCompileModeLegacy)
				}
				control := compileForMobileMode(tc.control+"\n", "Trello control", mode, false)
				if !control.OK || control.PlistBase64 == "" {
					t.Fatalf("positive control failed: %s", control.Error)
				}
				bad := compileForMobileMode(tc.bad+"\n", "Trello rejection", mode, false)
				if bad.OK || bad.Mode != mode || bad.Error == "" || bad.PlistBase64 != "" || bad.SignedBase64 != "" {
					t.Fatalf("invalid argument escaped compile boundary: %+v", bad)
				}
			})
		}
	}
}

func TestAppleBuiltinTrelloUnknownNativeShapesStayLossless(t *testing.T) {
	for _, tc := range []struct {
		name, source, key string
		value             any
	}{
		{"future_item_type", `getTrelloItems("Boards")`, "WFTrelloItemType", "FutureNativeType"},
		{"future_property", `getDetailsOfTrelloItem(ShortcutInput, "Name")`, "WFContentItemPropertyName", "FutureNativeProperty"},
		{"saved_board_object", `createTrelloList("List", ShortcutInput)`, "WFTrelloBoard", map[string]any{"id": "synthetic-local-only", "name": "Saved board", "closed": false, "future": []any{int64(0), false, ""}}},
		{"wrong_enum_text_carrier", `createTrelloList("List", ShortcutInput)`, "WFTrelloPosition", trelloTestText("ExtensionInput")},
		{"unknown_card_parameter", `addTrelloCard("Card", ShortcutInput, ShortcutInput)`, "FutureTrelloField", map[string]any{"empty": []any{}, "typed": false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := compileHybridSource(tc.source+"\n", true)
			if err != nil {
				t.Fatal(err)
			}
			action := root["WFWorkflowActions"].([]any)[0].(map[string]any)
			action["WFWorkflowActionParameters"].(map[string]any)[tc.key] = tc.value
			for _, o := range p15NativeImportRoundTrip(t, "trello-unknown-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
				if o.fidelity == "hybrid" && (o.plan == nil || len(o.plan.Decisions) != 1 || o.plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK") {
					t.Fatal("opaque native shape was reinterpreted instead of preserved")
				}
			}
		})
	}
}

func TestAppleBuiltinTrelloRetainedNativeStates(t *testing.T) {
	dir := "docs/apple-runtime/evidence/builtins-trello-20261205/native-state-01/"
	var receipt struct {
		Commands []struct {
			Name string
			Exit *int
		}
		Files map[string]struct {
			Bytes  int64
			SHA256 string
		}
	}
	b, err := testfixture.Archived(dir + "receipt.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, &receipt); err != nil {
		t.Fatal(err)
	}
	if len(receipt.Commands) != 2 || len(receipt.Files) != 10 {
		t.Fatal("incomplete producer command or artifact receipt")
	}
	for _, c := range receipt.Commands {
		if c.Exit == nil || *c.Exit != 0 {
			t.Fatalf("native evidence producer did not finish: %s", c.Name)
		}
	}
	for name, pin := range receipt.Files {
		raw, err := testfixture.Archived(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		h := sha256.Sum256(raw)
		if int64(len(raw)) != pin.Bytes || hex.EncodeToString(h[:]) != pin.SHA256 {
			t.Fatalf("original artifact changed: %s", name)
		}
	}
	var states []struct {
		Name, Identifier, Error string
		IsMissing               bool
		Submitted, Serialized   map[string]any
		Validity                map[string]bool
	}
	b, err = testfixture.Archived(dir + "native-output.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, &states); err != nil {
		t.Fatal(err)
	}
	if len(states) != 7 {
		t.Fatalf("expected five compiled action cases and two symbolic Variable controls, got %d", len(states))
	}
	compiledParameters := 0
	for _, c := range states {
		t.Run(c.Name, func(t *testing.T) {
			if c.IsMissing || c.Error != "" || len(c.Validity) != len(c.Submitted) || !plistValuesStrictlyEqual(c.Submitted, c.Serialized) {
				t.Fatalf("native state rejected or changed compiler output: %+v", c)
			}
			for key, valid := range c.Validity {
				if !valid {
					t.Fatalf("native field invalid: %s", key)
				}
			}
		})
		if strings.HasPrefix(c.Name, "compiled_workflow_") {
			compiledParameters += len(c.Submitted)
		}
	}
	if compiledParameters != 17 {
		t.Fatalf("compiled native parameter coverage %d != 17", compiledParameters)
	}
}
