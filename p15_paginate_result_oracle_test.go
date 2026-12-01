package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

type p15PaginateNativeItemScope struct {
	name, group string
	opening     int
}

// Derive native scope from the complete emitted graph, independently of the
// compiler's counters. Both Count and Each contribute an ordinal; only Each
// owns an Item. Preserve the concrete group so a same-numbered earlier loop
// cannot supply the paginator's selected value.
func p15PaginateItemScopeAt(actions []ShortcutAction, at int) (p15PaginateNativeItemScope, error) {
	type group struct {
		id, kind string
		opening  int
	}
	var stack []group
	seen := map[string]bool{}
	var result p15PaginateNativeItemScope
	if at < 0 || at >= len(actions) {
		return result, fmt.Errorf("native item action is outside the graph")
	}
	for index, action := range actions {
		p := action.WFWorkflowActionParameters
		kind := action.WFWorkflowActionIdentifier
		rawGroup, hasGroup := p["GroupingIdentifier"]
		rawMode, hasMode := p["WFControlFlowMode"]
		isLoop := kind == "is.workflow.actions.repeat.count" || kind == "is.workflow.actions.repeat.each"
		if hasGroup != hasMode || (isLoop && !hasGroup) {
			return result, fmt.Errorf("native item control has incomplete identity")
		}
		if hasGroup {
			id, okay := rawGroup.(string)
			if !okay || id == "" {
				return result, fmt.Errorf("native item control has no concrete group")
			}
			switch fmt.Sprint(rawMode) {
			case "0":
				if seen[id] {
					return result, fmt.Errorf("native item control group is duplicated")
				}
				seen[id] = true
				stack = append(stack, group{id, kind, index})
			case "1":
				if isLoop || len(stack) == 0 || stack[len(stack)-1].id != id || stack[len(stack)-1].kind != kind {
					return result, fmt.Errorf("native item control alternative is unmatched")
				}
			case "2":
				if len(stack) == 0 || stack[len(stack)-1].id != id || stack[len(stack)-1].kind != kind {
					return result, fmt.Errorf("native item control end is unmatched")
				}
				stack = stack[:len(stack)-1]
			default:
				return result, fmt.Errorf("native item control mode is unknown")
			}
		}
		if index == at {
			depth := 0
			var owner group
			for _, parent := range stack {
				if parent.kind == "is.workflow.actions.repeat.count" || parent.kind == "is.workflow.actions.repeat.each" {
					depth++
					owner = parent
				}
			}
			if depth == 0 || owner.kind != "is.workflow.actions.repeat.each" {
				return result, fmt.Errorf("native item is not owned by the active Each loop")
			}
			result = p15PaginateNativeItemScope{"Repeat Item", owner.id, owner.opening}
			if depth > 1 {
				result.name += fmt.Sprintf(" %d", depth)
			}
		}
	}
	if len(stack) != 0 {
		return result, fmt.Errorf("native item control graph is unclosed")
	}
	return result, nil
}

// Follow the actual authored consumer and its prior native aggregate producer.
// Keep the main empty result in the graph and require a concrete owned UUID;
// two absent fields can never establish a producer-consumer relationship.
func p15PaginateResultError(actions []ShortcutAction, legacy bool) error {
	consumer := len(actions) - 1
	if !legacy {
		if err := p15M02MainVoidDebugError(actions); err != nil {
			return err
		}
		consumer--
	}
	if consumer < 1 || actions[consumer].WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" ||
		actions[consumer-1].WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" {
		return fmt.Errorf("pagination result producer/consumer order changed")
	}
	// Bind the result read to the actual empty List initializer and the
	// native item append in this fixture. An arbitrary existing variable
	// (including the separate seen-URL list) is not its result aggregate.
	attachment := func(raw any, kind string) (map[string]any, error) {
		outer, okay := raw.(map[string]any)
		if !okay || len(outer) != 2 || outer["WFSerializationType"] != "WFTextTokenAttachment" {
			return nil, fmt.Errorf("pagination aggregate lost native attachment")
		}
		value, okay := outer["Value"].(map[string]any)
		if !okay || value["Type"] != kind {
			return nil, fmt.Errorf("pagination aggregate attachment kind changed")
		}
		key := "OutputUUID"
		if kind == "Variable" {
			key = "VariableName"
		}
		id, okay := value[key].(string)
		if !okay || id == "" {
			return nil, fmt.Errorf("pagination aggregate attachment has no concrete identity")
		}
		for field := range value {
			if field != "Type" && field != key && !(kind == "ActionOutput" && field == "OutputName") {
				return nil, fmt.Errorf("pagination aggregate attachment gained a transformation")
			}
		}
		return value, nil
	}
	// Follow the actual final aggregate read to its unique declaration. Authored
	// input producers (for example a runtime authorization header) may precede
	// pagination; they remain in the full graph and all ownership checks below.
	read, err := attachment(actions[consumer-1].WFWorkflowActionParameters["WFVariable"], "Variable")
	if err != nil {
		return fmt.Errorf("pagination result lost its exact aggregate: %w", err)
	}
	name := read["VariableName"].(string)
	storeIndex := -1
	for index, action := range actions[:consumer-1] {
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.setvariable" ||
			action.WFWorkflowActionParameters["WFVariableName"] != name {
			continue
		}
		if storeIndex != -1 {
			return fmt.Errorf("pagination aggregate has multiple declarations")
		}
		storeIndex = index
	}
	if storeIndex < 1 || actions[storeIndex-1].WFWorkflowActionIdentifier != "is.workflow.actions.list" {
		return fmt.Errorf("pagination aggregate initialization order changed")
	}
	initializer := actions[storeIndex-1].WFWorkflowActionParameters
	items := reflect.ValueOf(initializer["WFItems"])
	if !items.IsValid() || items.Kind() != reflect.Slice || items.IsNil() || items.Len() != 0 {
		return fmt.Errorf("pagination aggregate must start as an actual empty List")
	}
	emptyID, okay := initializer["UUID"].(string)
	if !okay || emptyID == "" {
		return fmt.Errorf("pagination aggregate initializer lost identity")
	}
	initial, err := attachment(actions[storeIndex].WFWorkflowActionParameters["WFInput"], "ActionOutput")
	if err != nil || initial["OutputUUID"] != emptyID {
		return fmt.Errorf("pagination aggregate does not store its original empty List")
	}
	stores, appends, emptyOwners := 0, 0, 0
	for index, action := range actions[:consumer-1] {
		params := action.WFWorkflowActionParameters
		if params["UUID"] == emptyID {
			emptyOwners++
		}
		if params["WFVariableName"] != name {
			continue
		}
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.setvariable" {
			stores++
		}
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.appendvariable" {
			continue
		}
		appends++
		appendScope, err := p15PaginateItemScopeAt(actions, index)
		if err != nil {
			return err
		}
		item, err := attachment(params["WFInput"], "ActionOutput")
		if err != nil {
			return err
		}
		itemOwners := 0
		for priorIndex, prior := range actions[:index] {
			if prior.WFWorkflowActionParameters["UUID"] != item["OutputUUID"] {
				continue
			}
			itemOwners++
			input, err := attachment(prior.WFWorkflowActionParameters["WFVariable"], "Variable")
			itemScope, scopeErr := p15PaginateItemScopeAt(actions, priorIndex)
			if prior.WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" || err != nil || scopeErr != nil ||
				itemScope != appendScope || input["VariableName"] != itemScope.name {
				return fmt.Errorf("pagination aggregate append lost the original native item")
			}
		}
		if itemOwners != 1 {
			return fmt.Errorf("pagination aggregate append has %d prior item owners", itemOwners)
		}
	}
	if stores != 1 || appends != 1 || emptyOwners != 1 {
		return fmt.Errorf("pagination aggregate ownership changed: stores=%d appends=%d initializerOwners=%d", stores, appends, emptyOwners)
	}
	uuid, okay := actions[consumer-1].WFWorkflowActionParameters["UUID"].(string)
	if !okay || uuid == "" {
		return fmt.Errorf("pagination aggregate producer has no concrete UUID")
	}
	owners := 0
	for _, action := range actions {
		if action.WFWorkflowActionParameters["UUID"] == uuid {
			owners++
		}
	}
	if owners != 1 {
		return fmt.Errorf("pagination aggregate UUID has %d owners", owners)
	}
	input, okay := actions[consumer].WFWorkflowActionParameters["WFVariable"].(map[string]any)
	if !okay || len(input) != 2 || input["WFSerializationType"] != "WFTextTokenAttachment" {
		return fmt.Errorf("pagination consumer lost its exact native attachment")
	}
	value, okay := input["Value"].(map[string]any)
	if !okay || value["Type"] != "ActionOutput" || value["OutputUUID"] != uuid {
		return fmt.Errorf("pagination consumer is detached from its actual aggregate")
	}
	for key := range value {
		if key != "Type" && key != "OutputUUID" && key != "OutputName" {
			return fmt.Errorf("pagination result gained an unmodeled transformation")
		}
	}
	return nil
}

// These controls change the actual selected path, including a different Each
// group's real producer at the same ordinal. They cannot pass merely because a
// reference contains the right suffix.
func p15PaginateNativeItemFault(actions []ShortcutAction, fault string) bool {
	find := func(uuid string, before int) int {
		found := -1
		for index, action := range actions[:before] {
			if action.WFWorkflowActionParameters["UUID"] == uuid {
				if found != -1 {
					return -1
				}
				found = index
			}
		}
		return found
	}
	for appendIndex, action := range actions {
		p := action.WFWorkflowActionParameters
		name, _ := p["WFVariableName"].(string)
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.appendvariable" || !strings.HasSuffix(name, "_results") {
			continue
		}
		uuid, err := p15SelectionRef(p["WFInput"], "ActionOutput")
		if err != nil {
			return false
		}
		itemIndex := find(uuid, appendIndex)
		if itemIndex < 0 {
			return false
		}
		holder := debugParamMap(debugParamMap(p["WFInput"])["Value"])
		if actions[itemIndex].WFWorkflowActionIdentifier == "is.workflow.actions.getvalueforkey" {
			input := actions[itemIndex].WFWorkflowActionParameters["WFInput"]
			uuid, err = p15SelectionRef(input, "ActionOutput")
			if err != nil {
				return false
			}
			holder = debugParamMap(debugParamMap(input)["Value"])
			itemIndex = find(uuid, itemIndex)
			if itemIndex < 0 {
				return false
			}
		}
		if actions[itemIndex].WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" {
			return false
		}
		scope, err := p15PaginateItemScopeAt(actions, itemIndex)
		appendScope, appendErr := p15PaginateItemScopeAt(actions, appendIndex)
		if err != nil || appendErr != nil || scope != appendScope {
			return false
		}
		value := debugParamMap(debugParamMap(actions[itemIndex].WFWorkflowActionParameters["WFVariable"])["Value"])
		if value["Type"] != "Variable" || value["VariableName"] != scope.name {
			return false
		}
		switch fault {
		case "native_item_bare":
			if scope.name == "Repeat Item" {
				return false
			}
			value["VariableName"] = "Repeat Item"
			return true
		case "native_item_wrong_depth":
			value["VariableName"] = "Repeat Item 99"
			return true
		case "native_item_foreign_loop":
			for index, prior := range actions[:itemIndex] {
				if prior.WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" {
					continue
				}
				priorScope, scopeErr := p15PaginateItemScopeAt(actions, index)
				variable, refErr := p15SelectionRef(prior.WFWorkflowActionParameters["WFVariable"], "Variable")
				id, okay := prior.WFWorkflowActionParameters["UUID"].(string)
				if scopeErr == nil && refErr == nil && okay && id != "" && priorScope.name == scope.name &&
					priorScope.group != scope.group && variable == priorScope.name {
					holder["OutputUUID"] = id
					if _, present := holder["OutputName"]; present {
						holder["OutputName"] = prior.WFWorkflowActionParameters["CustomOutputName"]
					}
					return true
				}
			}
		case "native_item_owned_by_count":
			changed := 0
			for index := range actions {
				if actions[index].WFWorkflowActionParameters["GroupingIdentifier"] == scope.group {
					actions[index].WFWorkflowActionIdentifier = "is.workflow.actions.repeat.count"
					changed++
				}
			}
			return changed == 2
		}
		return false
	}
	return false
}

func p15PaginateItemScopeControls(t *testing.T) {
	t.Helper()
	control := func(kind, group string, mode int) ShortcutAction {
		return ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions." + kind,
			WFWorkflowActionParameters: map[string]any{"GroupingIdentifier": group, "WFControlFlowMode": mode}}
	}
	get := ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.getvariable"}
	for _, tc := range []struct {
		name, expected, group string
		actions               []ShortcutAction
		at, opening           int
	}{
		{"each", "Repeat Item", "item", []ShortcutAction{control("repeat.each", "item", 0), get, control("repeat.each", "item", 2)}, 1, 0},
		{"count_each", "Repeat Item 2", "item", []ShortcutAction{control("repeat.count", "count", 0), control("repeat.each", "item", 0), get, control("repeat.each", "item", 2), control("repeat.count", "count", 2)}, 2, 1},
		{"each_each", "Repeat Item 2", "inner", []ShortcutAction{control("repeat.each", "outer", 0), control("repeat.each", "inner", 0), get, control("repeat.each", "inner", 2), control("repeat.each", "outer", 2)}, 2, 1},
		{"each_count_each", "Repeat Item 3", "inner", []ShortcutAction{control("repeat.each", "outer", 0), control("repeat.count", "count", 0), control("repeat.each", "inner", 0), get, control("repeat.each", "inner", 2), control("repeat.count", "count", 2), control("repeat.each", "outer", 2)}, 3, 2},
		{"closed_count_restores_depth", "Repeat Item", "item", []ShortcutAction{control("repeat.count", "old", 0), control("repeat.count", "old", 2), control("repeat.each", "item", 0), get, control("repeat.each", "item", 2)}, 3, 2},
		{"count_has_no_item", "", "", []ShortcutAction{control("repeat.count", "count", 0), get, control("repeat.count", "count", 2)}, 1, 0},
		{"no_loop", "", "", []ShortcutAction{get}, 0, 0},
		{"unclosed", "", "", []ShortcutAction{control("repeat.each", "item", 0), get}, 1, 0},
		{"duplicate_group", "", "", []ShortcutAction{control("repeat.count", "same", 0), control("repeat.each", "same", 0), get, control("repeat.each", "same", 2), control("repeat.count", "same", 2)}, 2, 0},
		{"wrong_end_kind", "", "", []ShortcutAction{control("repeat.each", "item", 0), get, control("repeat.count", "item", 2)}, 1, 0},
		{"loop_alternative", "", "", []ShortcutAction{control("repeat.each", "item", 0), control("repeat.each", "item", 1), get, control("repeat.each", "item", 2)}, 2, 0},
		{"crossed_groups", "", "", []ShortcutAction{control("repeat.count", "outer", 0), control("repeat.each", "inner", 0), get, control("repeat.count", "outer", 2), control("repeat.each", "inner", 2)}, 2, 0},
		{"outside_graph", "", "", []ShortcutAction{get}, -1, 0},
	} {
		got, err := p15PaginateItemScopeAt(tc.actions, tc.at)
		if tc.expected == "" {
			if err == nil {
				t.Fatalf("invalid native scope accepted: %s", tc.name)
			}
		} else if err != nil || got != (p15PaginateNativeItemScope{tc.expected, tc.group, tc.opening}) {
			t.Fatalf("native scope %s: got %+v / %v", tc.name, got, err)
		}
	}
}

func TestP15PaginateResultOracleRejectsDetachedGraph(t *testing.T) {
	source := "let rows = paginate(\"https://example.invalid/pages/one.json\", \"rows\", \"following\", 3, 6)\ngetVariable(rows)\n"
	actions, err := compileBuildProfileFixture(t, source, false, BuildProfileDebug)
	if err != nil {
		t.Fatal(err)
	}
	if err := p15M02MainVoidDebugError(actions); err != nil {
		t.Fatal(err)
	}
	if len(actions) < 3 || actions[len(actions)-2].WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" {
		t.Fatal("actual pagination consumer missing")
	}
	if uuid, okay := actions[len(actions)-3].WFWorkflowActionParameters["UUID"].(string); !okay || uuid == "" {
		t.Fatal("actual aggregate result has no concrete producer UUID")
	}
	if err := p15PaginateResultError(actions, false); err != nil {
		t.Fatal("healthy actual graph", err)
	}
	p15PaginateItemScopeControls(t)
	for _, fault := range []string{"detached_consumer", "missing_consumer_input", "missing_producer_uuid", "missing_aggregate_input", "foreign_aggregate_input", "native_item_bare", "native_item_wrong_depth", "native_item_foreign_loop", "native_item_owned_by_count"} {
		t.Run(fault, func(t *testing.T) {
			raw, err := json.Marshal(actions)
			if err != nil {
				t.Fatal(err)
			}
			var broken []ShortcutAction
			if err := json.Unmarshal(raw, &broken); err != nil {
				t.Fatal(err)
			}
			switch fault {
			case "native_item_bare", "native_item_wrong_depth", "native_item_foreign_loop", "native_item_owned_by_count":
				if !p15PaginateNativeItemFault(broken, fault) {
					t.Fatal("native item fault did not change the actual selected path", fault)
				}
			case "detached_consumer":
				broken[len(broken)-2].WFWorkflowActionParameters["WFVariable"] = p13TokenAttachment("unrelated-pagination-output", "List")
			case "missing_consumer_input":
				delete(broken[len(broken)-2].WFWorkflowActionParameters, "WFVariable")
			case "missing_producer_uuid":
				delete(broken[len(broken)-3].WFWorkflowActionParameters, "UUID")
			case "missing_aggregate_input":
				delete(broken[len(broken)-3].WFWorkflowActionParameters, "WFVariable")
			case "foreign_aggregate_input":
				input, okay := broken[len(broken)-3].WFWorkflowActionParameters["WFVariable"].(map[string]any)
				if !okay {
					t.Fatal("actual aggregate read has no native input")
				}
				value, okay := input["Value"].(map[string]any)
				if !okay || value["Type"] != "Variable" {
					t.Fatal("actual aggregate read has no variable attachment")
				}
				value["VariableName"] = "UNRELATED_PAGINATION_AGGREGATE"
			}
			if p15PaginateResultError(broken, false) == nil {
				t.Fatal("detached actual pagination graph accepted", fault)
			}
		})
	}
}
