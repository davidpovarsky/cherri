package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/testfixture"
)

func p15SelectionSource(kind, key string, legacy bool, cap int) string {
	var declaration = "let"
	if legacy {
		declaration = "const"
	}
	var args = fmt.Sprintf("%q, \"items\", \"next\", %d, 6, nil, \"url\", nil, ", "https://example.invalid/pages/one.json", cap)
	if key == "" {
		args += "nil"
	} else {
		args += fmt.Sprintf("%q", key)
	}
	args += fmt.Sprintf(", %q", kind)
	return declaration + " selected = paginate(" + args + ")\ngetVariable(selected)\n"
}

func p15SelectionRef(value any, kind string) (string, error) {
	var outer = debugParamMap(value)
	var ref = debugParamMap(outer["Value"])
	if outer["WFSerializationType"] != "WFTextTokenAttachment" || ref["Type"] != kind {
		return "", fmt.Errorf("not an exact %s attachment", kind)
	}
	var key = "OutputUUID"
	if kind == "Variable" {
		key = "VariableName"
	}
	var identity, ok = ref[key].(string)
	if !ok || identity == "" {
		return "", fmt.Errorf("missing concrete %s", key)
	}
	for field := range ref {
		if field != "Type" && field != key && !(kind == "ActionOutput" && field == "OutputName") {
			return "", fmt.Errorf("unexpected reference transformation %s", field)
		}
	}
	return identity, nil
}

func p15SelectionTextRef(value any) (string, error) {
	var outer = debugParamMap(value)
	var payload = debugParamMap(outer["Value"])
	var refs = debugParamMap(payload["attachmentsByRange"])
	if outer["WFSerializationType"] != "WFTextTokenString" || payload["string"] != "\ufffc" || len(refs) != 1 || len(payload) != 2 {
		return "", fmt.Errorf("type comparison is not the exact witness reference")
	}
	var ref = debugParamMap(refs["{0, 1}"])
	return p15SelectionRef(map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": ref}, "ActionOutput")
}

func p15SelectionGuard(actions []ShortcutAction, at int, input string, code int, diagnostic string) (map[string]any, error) {
	if at < 0 || at+3 >= len(actions) {
		return nil, fmt.Errorf("guard is incomplete")
	}
	var p = actions[at].WFWorkflowActionParameters
	var wrapped = debugParamMap(p["WFInput"])
	var identity, e = p15SelectionRef(wrapped["Variable"], "ActionOutput")
	var group, okay = p["GroupingIdentifier"].(string)
	if actions[at].WFWorkflowActionIdentifier != "is.workflow.actions.conditional" ||
		fmt.Sprint(p["WFControlFlowMode"]) != "0" || fmt.Sprint(p["WFCondition"]) != fmt.Sprint(code) ||
		!okay || group == "" || wrapped["Type"] != "Variable" || len(wrapped) != 2 || e != nil || identity != input {
		return nil, fmt.Errorf("guard is detached or its predicate changed")
	}
	var alert = actions[at+1]
	if alert.WFWorkflowActionIdentifier != "is.workflow.actions.alert" ||
		alert.WFWorkflowActionParameters["WFAlertActionMessage"] != diagnostic ||
		alert.WFWorkflowActionParameters["WFAlertActionCancelButtonShown"] != false {
		return nil, fmt.Errorf("guard lost its fixed noncancellable diagnostic")
	}
	if actions[at+2].WFWorkflowActionIdentifier != "is.workflow.actions.exit" || len(actions[at+2].WFWorkflowActionParameters) != 0 {
		return nil, fmt.Errorf("guard no longer stops execution")
	}
	var end = actions[at+3]
	if end.WFWorkflowActionIdentifier != "is.workflow.actions.conditional" ||
		end.WFWorkflowActionParameters["GroupingIdentifier"] != group || fmt.Sprint(end.WFWorkflowActionParameters["WFControlFlowMode"]) != "2" {
		return nil, fmt.Errorf("guard lost its exact control boundary")
	}
	return p, nil
}

func p15SelectionWitness(actions []ShortcutAction, uuid, kind string) error {
	var producer = func(identity string) *ShortcutAction {
		var found *ShortcutAction
		for index := range actions {
			if actions[index].WFWorkflowActionParameters["UUID"] == identity {
				if found != nil {
					return nil
				}
				found = &actions[index]
			}
		}
		return found
	}
	var witness = producer(uuid)
	if witness == nil || witness.WFWorkflowActionIdentifier != "is.workflow.actions.getitemtype" {
		return fmt.Errorf("expected runtime kind witness missing")
	}
	var sourceID, e = p15SelectionRef(witness.WFWorkflowActionParameters["WFInput"], "ActionOutput")
	if e != nil {
		return e
	}
	var source = producer(sourceID)
	if source == nil {
		return fmt.Errorf("witness has no source")
	}
	switch kind {
	case "text":
		if source.WFWorkflowActionIdentifier != "is.workflow.actions.gettext" || source.WFWorkflowActionParameters["WFTextActionText"] != "https://example.invalid/pages/one.json" {
			return fmt.Errorf("Text witness is not an authored native Text")
		}
	case "number":
		if source.WFWorkflowActionIdentifier != "is.workflow.actions.number" || source.WFWorkflowActionParameters["WFNumberActionNumber"] != "1" {
			return fmt.Errorf("Number witness is not an authored native Number")
		}
	case "bool":
		if source.WFWorkflowActionIdentifier != "is.workflow.actions.getvalueforkey" || source.WFWorkflowActionParameters["WFDictionaryKey"] != "cherri_paginate_type_witness" || source.WFWorkflowActionParameters["WFGetDictionaryValueType"] != "Value" {
			return fmt.Errorf("Bool witness lost its exact authored Boolean field")
		}
		var parentID, e = p15SelectionRef(source.WFWorkflowActionParameters["WFInput"], "ActionOutput")
		if e != nil {
			return e
		}
		source = producer(parentID)
		fallthrough
	case "dictionary":
		if source == nil || source.WFWorkflowActionIdentifier != "is.workflow.actions.dictionary" {
			return fmt.Errorf("Dictionary/Bool witness has no authored Dictionary")
		}
		var outer = debugParamMap(source.WFWorkflowActionParameters["WFItems"])
		var payload = debugParamMap(outer["Value"])
		var raw, e = json.Marshal(payload["WFDictionaryFieldValueItems"])
		if e != nil {
			return e
		}
		var fields []map[string]any
		if e := json.Unmarshal(raw, &fields); e != nil || len(fields) != 1 {
			return fmt.Errorf("witness field structure changed")
		}
		if fmt.Sprint(fields[0]["WFItemType"]) != "4" || debugParamMap(fields[0]["WFValue"])["Value"] != true {
			return fmt.Errorf("Boolean witness became a Number or Text")
		}
	default:
		return fmt.Errorf("unreviewed item kind %s", kind)
	}
	return nil
}

func p15SelectionGraphError(actions []ShortcutAction, key, kind string) error {
	var resultName string
	var resultAppend = -1
	for index, action := range actions {
		var p = action.WFWorkflowActionParameters
		var name, _ = p["WFVariableName"].(string)
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.setvariable" && strings.HasSuffix(name, "_results") {
			if resultName != "" {
				return fmt.Errorf("multiple result declarations")
			}
			resultName = name
		}
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.appendvariable" && name == resultName && resultName != "" {
			if resultAppend != -1 {
				return fmt.Errorf("multiple result appends")
			}
			resultAppend = index
		}
	}
	if resultName == "" || resultAppend < 0 {
		return fmt.Errorf("missing result aggregate")
	}
	var selected, err = p15SelectionRef(actions[resultAppend].WFWorkflowActionParameters["WFInput"], "ActionOutput")
	if err != nil {
		return err
	}
	var selectedIndex = -1
	for index, action := range actions[:resultAppend] {
		if action.WFWorkflowActionParameters["UUID"] == selected {
			if selectedIndex != -1 {
				return fmt.Errorf("duplicate selected UUID")
			}
			selectedIndex = index
		}
	}
	if selectedIndex < 0 {
		return fmt.Errorf("append has no selected producer")
	}
	var resultScope, scopeErr = p15PaginateItemScopeAt(actions, resultAppend)
	if scopeErr != nil {
		return scopeErr
	}
	var source = actions[selectedIndex]
	if key == "" {
		var variable, e = p15SelectionRef(source.WFWorkflowActionParameters["WFVariable"], "Variable")
		var itemScope, itemErr = p15PaginateItemScopeAt(actions, selectedIndex)
		if e != nil || itemErr != nil || itemScope != resultScope || source.WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" || variable != itemScope.name {
			return fmt.Errorf("original item was replaced or coerced")
		}
	} else {
		if source.WFWorkflowActionIdentifier != "is.workflow.actions.getvalueforkey" ||
			source.WFWorkflowActionParameters["WFDictionaryKey"] != key ||
			source.WFWorkflowActionParameters["WFGetDictionaryValueType"] != "Value" {
			return fmt.Errorf("selector lost exact key/value operation")
		}
		var input, e = p15SelectionRef(source.WFWorkflowActionParameters["WFInput"], "ActionOutput")
		if e != nil {
			return e
		}
		var found = false
		var owners = 0
		for priorIndex, prior := range actions[:selectedIndex] {
			if prior.WFWorkflowActionParameters["UUID"] != input {
				continue
			}
			owners++
			var variable, e = p15SelectionRef(prior.WFWorkflowActionParameters["WFVariable"], "Variable")
			var itemScope, itemErr = p15PaginateItemScopeAt(actions, priorIndex)
			found = e == nil && itemErr == nil && itemScope == resultScope && variable == itemScope.name && prior.WFWorkflowActionIdentifier == "is.workflow.actions.getvariable"
		}
		if !found || owners != 1 {
			return fmt.Errorf("selector is detached from original Dictionary item")
		}
		var guarded = false
		for _, prior := range actions[:selectedIndex] {
			if prior.WFWorkflowActionIdentifier == "is.workflow.actions.alert" &&
				prior.WFWorkflowActionParameters["WFAlertActionMessage"] == "PAGINATE_ITEM_KEY_REQUIRED" {
				guarded = true
			}
		}
		if !guarded {
			return fmt.Errorf("missing selector key guard")
		}
	}

	var diagnostic = "PAGINATE_ITEM_" + strings.ToUpper(kind) + "_REQUIRED"
	// The actual selected native value must flow through both independent
	// singleton and category guards, each with a terminating failure branch.
	if resultAppend-selectedIndex != 11 {
		return fmt.Errorf("selected boundary inserted or lost an operation")
	}
	var counted = actions[selectedIndex+1]
	var countID, e = p15SelectionRef(counted.WFWorkflowActionParameters["Input"], "ActionOutput")
	if e != nil || countID != selected || counted.WFWorkflowActionIdentifier != "is.workflow.actions.count" || counted.WFWorkflowActionParameters["WFCountType"] != "Items" {
		return fmt.Errorf("selected cardinality guard lost original input")
	}
	var countUUID, _ = counted.WFWorkflowActionParameters["UUID"].(string)
	var countGuard, e2 = p15SelectionGuard(actions, selectedIndex+2, countUUID, 5, diagnostic)
	if e2 != nil || fmt.Sprint(countGuard["WFNumberValue"]) != "1" {
		return fmt.Errorf("selected singleton guard changed: %v", e2)
	}
	var typed = actions[selectedIndex+6]
	var typedID, e3 = p15SelectionRef(typed.WFWorkflowActionParameters["WFInput"], "ActionOutput")
	if e3 != nil || typedID != selected || typed.WFWorkflowActionIdentifier != "is.workflow.actions.getitemtype" {
		return fmt.Errorf("selected category guard lost original input")
	}
	var typeUUID, _ = typed.WFWorkflowActionParameters["UUID"].(string)
	var typeGuard, e4 = p15SelectionGuard(actions, selectedIndex+7, typeUUID, 5, diagnostic)
	if e4 != nil {
		return e4
	}
	var witness, e5 = p15SelectionTextRef(typeGuard["WFConditionalActionString"])
	if e5 != nil {
		return e5
	}
	return p15SelectionWitness(actions[:selectedIndex], witness, kind)
}

func TestP15PaginateSelectionTypedGraphs(t *testing.T) {
	for _, kind := range []string{"dictionary", "text", "number", "bool"} {
		for _, key := range []string{"", "payload"} {
			for _, legacy := range []bool{false, true} {
				for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
					t.Run(fmt.Sprintf("%s/key=%s/legacy=%t/%s", kind, key, legacy, profile), func(t *testing.T) {
						var source = p15SelectionSource(kind, key, legacy, 3)
						var actions, err = compileBuildProfileFixture(t, source, legacy, profile)
						if err != nil {
							t.Fatal(err)
						}
						if err := p15SelectionGraphError(actions, key, kind); err != nil {
							t.Fatal(err)
						}
						if dir := os.Getenv("P15_SELECTION_PRODUCTS"); dir != "" {
							var raw, e = json.MarshalIndent(map[string]any{"test": t.Name(), "source": source, "legacy": legacy, "profile": profile, "actions": actions}, "", "  ")
							if e != nil {
								t.Fatal(e)
							}
							var name = strings.NewReplacer("/", "__", "=", "-").Replace(t.Name()) + ".json"
							if e := os.WriteFile(filepath.Join(dir, name), append(raw, '\n'), 0644); e != nil {
								t.Fatal(e)
							}
						}
					})
				}
			}
		}
	}
}

func TestP15PaginateSelectionDownstreamTypes(t *testing.T) {
	for _, row := range []struct{ kind, sourceType, wrong string }{
		{"dictionary", "Map<Text, AnyContent>", "Text"},
		{"text", "Text", "Number"},
		{"number", "Number", "Text"},
		{"bool", "Bool", "Text"},
	} {
		t.Run(row.kind, func(t *testing.T) {
			var call = fmt.Sprintf("paginate(\"https://example.invalid/p\", itemKey:\"payload\", itemType:%q)", row.kind)
			var source = fmt.Sprintf("let rows: List<%s> = %s\nfor row in rows { let checked: %s = row\ngetVariable(checked)\n}\n", row.sourceType, call, row.sourceType)
			if _, err := compileBuildProfileFixture(t, source, false, BuildProfileRelease); err != nil {
				t.Fatal(err)
			}
			var incorrect = fmt.Sprintf("let rows: List<%s> = %s\n", row.wrong, call)
			if _, err := compileBuildProfileFixture(t, incorrect, false, BuildProfileRelease); err == nil {
				t.Fatal("incompatible concrete downstream result type accepted")
			}
		})
	}
}

// Preserve both immutable pre-implementation snapshots. The native Count/Each
// observations require exactly these three immediate captures to name Item 2.
// Derive a byte-pinned successor expectation, never normalize the actual graph.
func p15PaginateNativeLoopSnapshot(before []byte, legacy bool) ([]byte, error) {
	beforeBytes, afterBytes := 63708, 63714
	beforeSHA := "0d5f4d54a18af447f852a646e9a9f689878ba6790d2ba33a09248a0b0b7a75a6"
	afterSHA := "a1302c18e86f73580110594afb0aca570c32d74a150a679712ec94a240c05672"
	if legacy {
		beforeBytes, afterBytes = 63557, 63563
		beforeSHA = "c41eba060d8e2f6d37739ee21ff5388568015fa5ebb43b582c6ae6c4c543de9a"
		afterSHA = "c1f2a2246861d2317082e214a71ab1731b0401cd315664e9842baf30ff74d55f"
	}
	if len(before) != beforeBytes || fmt.Sprintf("%x", sha256.Sum256(before)) != beforeSHA {
		return nil, fmt.Errorf("historical pagination snapshot bytes changed")
	}
	var rows []map[string]any
	if err := json.Unmarshal(before, &rows); err != nil {
		return nil, err
	}
	var actions []ShortcutAction
	if err := json.Unmarshal(before, &actions); err != nil {
		return nil, err
	}
	for _, change := range []struct {
		action, opening int
		group           string
	}{{23, 22, "group-22"}, {47, 46, "group-46"}, {75, 71, "group-71"}} {
		scope, err := p15PaginateItemScopeAt(actions, change.action)
		if err != nil || scope != (p15PaginateNativeItemScope{"Repeat Item 2", change.group, change.opening}) {
			return nil, fmt.Errorf("historical native Count/Each capture changed at %d: %v", change.action, err)
		}
		params := debugParamMap(rows[change.action]["WFWorkflowActionParameters"])
		token := debugParamMap(params["WFVariable"])
		value := debugParamMap(token["Value"])
		if rows[change.action]["WFWorkflowActionIdentifier"] != "is.workflow.actions.getvariable" ||
			len(token) != 2 || token["WFSerializationType"] != "WFTextTokenAttachment" ||
			len(value) != 2 || value["Type"] != "Variable" || value["VariableName"] != "Repeat Item" {
			return nil, fmt.Errorf("historical immediate Item reference changed at %d", change.action)
		}
		value["VariableName"] = "Repeat Item 2"
	}
	raw, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		return nil, err
	}
	after := append(raw, '\n')
	if len(after) != afterBytes || fmt.Sprintf("%x", sha256.Sum256(after)) != afterSHA {
		return nil, fmt.Errorf("pagination snapshot delta changed more than its three native Item ordinals")
	}
	// These five Get Variable outputs need the numeric conversion from f612af7b.
	// 252d8d95 later extended it to macro references marked as exact native inputs.
	for _, at := range []int{18, 29, 57, 96, 98} {
		params := debugParamMap(rows[at]["WFWorkflowActionParameters"])
		input := debugParamMap(params["WFInput"])
		token := debugParamMap(input["Variable"])
		value := debugParamMap(token["Value"])
		if rows[at]["WFWorkflowActionIdentifier"] != "is.workflow.actions.conditional" ||
			params["WFNumberValue"] != float64(1) || value["OutputUUID"] != fmt.Sprintf("producer-%d", at-1) ||
			value["Aggrandizements"] != nil {
			return nil, fmt.Errorf("historical numeric guard changed at %d", at)
		}
		value["Aggrandizements"] = []map[string]any{{
			"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFNumberContentItem",
		}}
	}
	raw, err = json.MarshalIndent(rows, "", "  ")
	if err != nil {
		return nil, err
	}
	after = append(raw, '\n')
	want := "3887f755f87084f05f6feb4a70703538d9be8154d2d11553eba88faa92b216f9"
	if legacy {
		want = "44e65909229df9e1f18f7b577a70ac45d41642211ee76c0b4e1806c3c80dec02"
	}
	if fmt.Sprintf("%x", sha256.Sum256(after)) != want {
		return nil, fmt.Errorf("pagination numeric comparison delta changed")
	}
	// nextURL compares the untyped Get Dictionary Value result as text.
	// Apply the typed If rule (6873bf7c) only to the frozen URL guards.
	if rows[99]["WFWorkflowActionIdentifier"] != "is.workflow.actions.getvalueforkey" {
		return nil, fmt.Errorf("historical next URL producer changed")
	}
	for _, guard := range []struct {
		at, condition int
		text          string
	}{
		{114, 99, " "}, {118, 99, "\t"}, {122, 99, "\n"}, {126, 99, "\r"},
		{130, 99, "\\"}, {134, 99, "#"}, {138, 8, "https://example.invalid/"},
		{141, 99, ":"}, {145, 99, "/"}, {149, 99, "?"}, {153, 99, "%"},
		{157, 4, "."}, {161, 4, ".."},
	} {
		row := rows[guard.at]
		params := debugParamMap(row["WFWorkflowActionParameters"])
		input := debugParamMap(params["WFInput"])
		token := debugParamMap(input["Variable"])
		value := debugParamMap(token["Value"])
		if row["WFWorkflowActionIdentifier"] != "is.workflow.actions.conditional" ||
			params["WFCondition"] != float64(guard.condition) || params["WFConditionalActionString"] != guard.text ||
			value["OutputUUID"] != "producer-99" || value["Aggrandizements"] != nil {
			return nil, fmt.Errorf("historical URL guard changed at %d", guard.at)
		}
		value["Aggrandizements"] = []map[string]any{{
			"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFStringContentItem",
		}}
	}
	raw, err = json.MarshalIndent(rows, "", "  ")
	if err != nil {
		return nil, err
	}
	after = append(raw, '\n')
	want = "0517991ade211fb1a60ab5c41e4ee72dfc9515e61becf6eca478331d878a950d"
	if legacy {
		want = "619934e9034de2bbfaa24b1f404686752594d1ece36c5052deef697516339272"
	}
	if fmt.Sprintf("%x", sha256.Sum256(after)) != want {
		return nil, fmt.Errorf("pagination text comparison delta changed")
	}
	return after, nil
}

func TestP15PaginateSelectionExactNativeGuard(t *testing.T) {
	// The default snapshot does not mark the condition as exact native input.
	for _, prefix := range []string{"__cherri_paginate_test", "authored"} {
		var b = paginateExpansion{prefix: prefix}
		var group = b.begin(b.get("hasItems"), 5, 1, backend.OperandNumber)
		b.end(group)
		var exact = map[int]bool{1: true}
		if err := finalizeComparisons(b.actions, exact, nil); err != nil {
			t.Fatalf("%s comparison finalization: %v", prefix, err)
		}
		var input = b.actions[1].WFWorkflowActionParameters["WFInput"].(map[string]any)
		var conversions = input["Variable"].(WFTextTokenAttachment).Value.Aggrandizements
		if prefix == "authored" {
			if len(conversions) != 0 {
				t.Error("authored exact native condition was rewritten")
			}
		} else if len(conversions) != 1 || conversions[0].CoercionItemClass != "WFNumberContentItem" {
			t.Error("exact native pagination guard lost numeric conversion")
		}
	}
}

func TestP15PaginateSelectionDefaultSnapshot(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		var declaration = "let"
		if legacy {
			declaration = "const"
		}
		var source = declaration + " selected = paginate(\"https://example.invalid/pages/one.json\", \"items\", \"next\", 3, 6)\ngetVariable(selected)\n"
		var actions, err = compileBuildProfileFixture(t, source, legacy, BuildProfileRelease)
		if err != nil {
			t.Fatal(err)
		}
		var identity, e = p15PaginateDefaultGraphIdentity(actions)
		if e != nil {
			t.Fatal(e)
		}
		var raw, e2 = json.MarshalIndent(identity, "", "  ")
		if e2 != nil {
			t.Fatal(e2)
		}
		var before []byte
		var frozen bool
		if dir := os.Getenv("P15_SELECTION_BASELINE"); dir != "" {
			var path = filepath.Join(dir, fmt.Sprintf("default-legacy-%t.json", legacy))
			if os.Getenv("P15_SELECTION_CAPTURE") == "1" {
				if e := os.WriteFile(path, append(raw, '\n'), 0644); e != nil {
					t.Fatal(e)
				}
				continue
			}
			before, e = os.ReadFile(path)
		} else {
			frozen = true
			// Apply the reviewed loop and typed comparison changes to the frozen graph.
			// Capture writes still require an explicit external override.
			var name = "default-v2-before.original.json.gz"
			if legacy {
				name = "default-legacy-before.original.json.gz"
			}
			var snapshot, err = testfixture.Archived("docs/language-v2/evidence/p15-paginate-selection-20261127/" + name)
			if err != nil {
				t.Fatal(err)
			}
			var reader, zipErr = gzip.NewReader(bytes.NewReader(snapshot))
			if zipErr != nil {
				t.Fatal(zipErr)
			}
			defer reader.Close()
			before, e = io.ReadAll(reader)
		}
		if e != nil {
			t.Fatal(e)
		}
		if frozen {
			before, e = p15PaginateNativeLoopSnapshot(before, legacy)
			if e != nil {
				t.Fatal(e)
			}
		}
		if !reflect.DeepEqual(append(raw, '\n'), before) {
			t.Fatal("default native graph differs from the frozen source and reviewed loop and typed comparison changes")
		}
	}
}

func TestP15PaginateSelectionZeroCaps(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		for _, kind := range []string{"dictionary", "text", "number", "bool"} {
			t.Run(fmt.Sprintf("%s/legacy=%t", kind, legacy), func(t *testing.T) {
				var actions, err = compileBuildProfileFixture(t, p15SelectionSource(kind, "payload", legacy, 0), legacy, BuildProfileDebug)
				if err != nil {
					t.Fatal(err)
				}
				var want = []string{"list", "setvariable", "getvariable", "getvariable"}
				if !legacy {
					want = append(want, "nothing")
				}
				if got := actionSuffixes(actions); !reflect.DeepEqual(got, want) {
					t.Fatalf("zero cap performed work: %v", got)
				}
			})
		}
	}
}

func TestP15PaginateSelectionInvalidOptions(t *testing.T) {
	for _, options := range []string{
		"itemType:\"list\"", "itemType:\"optional\"", "itemType:\"null\"", "itemType:\"any\"",
		"itemType:\"\"", "itemType:\"Text\"", "itemKey:\"\"", "itemKey:\"a.b\"",
		"itemKey:\"bad/key\"", "itemType:kind", "itemKey:kind",
	} {
		t.Run(options, func(t *testing.T) {
			var source = "let kind=text(\"text\")\npaginate(\"https://example.invalid/p\", " + options + ")\n"
			if _, err := compileBuildProfileFixture(t, source, false, BuildProfileRelease); err == nil {
				t.Fatal("unsupported/dynamic selector accepted")
			}
		})
	}
}

func TestP15PaginateSelectionOracleControls(t *testing.T) {
	var actions, err = compileBuildProfileFixture(t, p15SelectionSource("text", "payload", false, 3), false, BuildProfileRelease)
	if err != nil {
		t.Fatal(err)
	}
	if err := p15SelectionGraphError(actions, "payload", "text"); err != nil {
		t.Fatal(err)
	}
	for _, fault := range []string{"foreign_append", "changed_key", "missing_key_guard", "missing_type_guard", "missing_count_guard", "type_guard_predicate", "count_guard_predicate", "type_guard_exit", "count_guard_exit", "foreign_type_witness", "native_item_bare", "native_item_wrong_depth", "native_item_foreign_loop", "native_item_owned_by_count"} {
		t.Run(fault, func(t *testing.T) {
			var raw, e = json.Marshal(actions)
			if e != nil {
				t.Fatal(e)
			}
			var broken []ShortcutAction
			if e := json.Unmarshal(raw, &broken); e != nil {
				t.Fatal(e)
			}
			var changed = false
			for index := range broken {
				if index == 0 && strings.HasPrefix(fault, "native_item_") {
					changed = p15PaginateNativeItemFault(broken, fault)
					break
				}
				var action = &broken[index]
				var p = action.WFWorkflowActionParameters
				var id = action.WFWorkflowActionIdentifier
				var name, _ = p["WFVariableName"].(string)
				if id == "is.workflow.actions.alert" && p["WFAlertActionMessage"] == "PAGINATE_ITEM_TEXT_REQUIRED" && index > 0 {
					var prior = broken[index-1].WFWorkflowActionParameters
					_, typed := prior["WFConditionalActionString"]
					if (fault == "type_guard_predicate" && typed) || (fault == "count_guard_predicate" && !typed) {
						prior["WFCondition"] = 4
						changed = true
						break
					}
					if (fault == "type_guard_exit" && typed) || (fault == "count_guard_exit" && !typed) {
						broken[index+1].WFWorkflowActionIdentifier = "is.workflow.actions.nothing"
						changed = true
						break
					}
					if fault == "foreign_type_witness" && typed {
						prior["WFConditionalActionString"] = "Text"
						changed = true
						break
					}
				}
				if fault == "foreign_append" && id == "is.workflow.actions.appendvariable" && strings.HasSuffix(name, "_results") {
					p["WFInput"] = p13TokenAttachment("unrelated-selection", "Text")
					changed = true
					break
				}
				if fault == "changed_key" && id == "is.workflow.actions.getvalueforkey" && p["WFDictionaryKey"] == "payload" {
					p["WFDictionaryKey"] = "wrong"
					changed = true
					break
				}
				if fault == "missing_key_guard" && id == "is.workflow.actions.alert" && p["WFAlertActionMessage"] == "PAGINATE_ITEM_KEY_REQUIRED" {
					p["WFAlertActionMessage"] = "UNRELATED"
					changed = true
					break
				}
				if fault == "missing_type_guard" && id == "is.workflow.actions.getitemtype" {
					var selected = false
					var ref, e = p15SelectionRef(p["WFInput"], "ActionOutput")
					if e == nil {
						for _, prior := range broken[:index] {
							selected = selected || prior.WFWorkflowActionParameters["UUID"] == ref && prior.WFWorkflowActionIdentifier == "is.workflow.actions.getvalueforkey" && prior.WFWorkflowActionParameters["WFDictionaryKey"] == "payload"
						}
					}
					if selected {
						p["WFInput"] = p13TokenAttachment("unrelated-selection", "Text")
						changed = true
						break
					}
				}
				if fault == "missing_count_guard" && id == "is.workflow.actions.count" {
					var selected = false
					var ref, e = p15SelectionRef(p["Input"], "ActionOutput")
					if e == nil {
						for _, prior := range broken[:index] {
							selected = selected || prior.WFWorkflowActionParameters["UUID"] == ref && prior.WFWorkflowActionIdentifier == "is.workflow.actions.getvalueforkey" && prior.WFWorkflowActionParameters["WFDictionaryKey"] == "payload"
						}
					}
					if selected {
						p["Input"] = p13TokenAttachment("unrelated-selection", "Text")
						changed = true
						break
					}
				}
			}
			if !changed {
				t.Fatal("fault did not mutate actual selected path")
			}
			if p15SelectionGraphError(broken, "payload", "text") == nil {
				t.Fatal("mutated selector graph accepted")
			}
		})
	}
}

func TestP15PaginateSelectionCapabilitiesPrecedeRequests(t *testing.T) {
	for _, kind := range []string{"number", "bool"} {
		for _, legacy := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/legacy=%t", kind, legacy), func(t *testing.T) {
				var actions, err = compileBuildProfileFixture(t, p15SelectionSource(kind, "payload", legacy, 3), legacy, BuildProfileRelease)
				if err != nil {
					t.Fatal(err)
				}
				var boundary = len(actions)
				for index, action := range actions {
					if action.WFWorkflowActionIdentifier == "is.workflow.actions.repeat.count" || action.WFWorkflowActionIdentifier == "is.workflow.actions.downloadurl" {
						boundary = index
						break
					}
				}
				var diagnostic = "PAGINATE_" + strings.ToUpper(kind) + "_TYPE_UNAVAILABLE"
				var seen = 0
				for index, action := range actions {
					if action.WFWorkflowActionIdentifier != "is.workflow.actions.alert" || action.WFWorkflowActionParameters["WFAlertActionMessage"] != diagnostic {
						continue
					}
					if index < 1 || index+2 >= boundary {
						t.Fatal("capability guard occurs after traversal begins")
					}
					var start = actions[index-1].WFWorkflowActionParameters
					var wrapped = debugParamMap(start["WFInput"])
					var input, e = p15SelectionRef(wrapped["Variable"], "ActionOutput")
					if e != nil {
						t.Fatal(e)
					}
					var code = 5
					if _, okay := start["WFConditionalActionString"]; okay {
						code = 4
					}
					if _, e := p15SelectionGuard(actions, index-1, input, code, diagnostic); e != nil {
						t.Fatal(e)
					}
					if code == 4 {
						if err := p15SelectionWitness(actions[:index-1], input, "bool"); err != nil {
							t.Fatal(err)
						}
						var comparison, e = p15SelectionTextRef(start["WFConditionalActionString"])
						if e != nil {
							t.Fatal(e)
						}
						if err := p15SelectionWitness(actions[:index-1], comparison, "number"); err != nil {
							t.Fatal(err)
						}
					} else if fmt.Sprint(start["WFNumberValue"]) != "1" {
						t.Fatal("Boolean witness singleton check changed")
					}
					seen++
				}
				if seen != 2 {
					t.Fatalf("expected singleton and alias capability guards, got %d", seen)
				}
			})
		}
	}
}

func TestP15PaginateSelectionRetainsPageCallback(t *testing.T) {
	for _, kind := range []string{"dictionary", "text", "number", "bool"} {
		for _, legacy := range []bool{false, true} {
			for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
				t.Run(fmt.Sprintf("%s/legacy=%t/%s", kind, legacy, profile), func(t *testing.T) {
					var source = strings.Replace(p15SelectionSource(kind, "payload", legacy, 3), ")\ngetVariable", ") { page in wait(0) }\ngetVariable", 1)
					if !legacy {
						var element = map[string]string{"dictionary": "Map<Text, AnyContent>", "text": "Text", "number": "Number", "bool": "Bool"}[kind]
						source = strings.Replace(source, "let selected =", "let selected: List<"+element+"> =", 1)
					}
					var actions, err = compileBuildProfileFixture(t, source, legacy, profile)
					if err != nil {
						t.Fatal(err)
					}
					if err := p15SelectionGraphError(actions, "payload", kind); err != nil {
						t.Fatal(err)
					}
					var requests, callbacks, lookup = -1, 0, -1
					for index, action := range actions {
						switch action.WFWorkflowActionIdentifier {
						case "is.workflow.actions.downloadurl":
							requests = index
						case "is.workflow.actions.delay":
							callbacks++
							if requests < 0 || lookup < 0 {
								t.Fatal("page callback moved outside validated page/item order")
							}
						case "is.workflow.actions.getvalueforkey":
							if action.WFWorkflowActionParameters["WFDictionaryKey"] == "payload" {
								lookup = index
							}
						}
					}
					if callbacks != 1 || lookup < 0 {
						t.Fatal("typed selection lost its original page callback")
					}
				})
			}
		}
	}
}
