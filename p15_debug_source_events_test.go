package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/migrate"
)

type p15SourceEventGraph struct {
	raw, dictionary, event int
	shape, producer        string
}

// This oracle observes actual serialized compiler graphs. It independently
// requires one exact raw append, before/after counts, a count of the SAME input,
// one scalar-only event record and restoration of the original append result.
func p15CheckSourceEventGraph(actions []ShortcutAction) ([]p15SourceEventGraph, error) {
	byID := map[string]int{}
	for i, action := range actions {
		if id, _ := action.WFWorkflowActionParameters["UUID"].(string); id != "" {
			if _, duplicate := byID[id]; duplicate {
				return nil, fmt.Errorf("duplicate output UUID")
			}
			byID[id] = i
		}
	}
	var result []p15SourceEventGraph
	var sidecarCount int
	for i, action := range actions {
		p := action.WFWorkflowActionParameters
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.appendvariable" {
			continue
		}
		if p["WFVariableName"] == debugSourceEventVariableName {
			sidecarCount++
			continue
		}
		if p["WFVariableName"] != debugLogVariableName {
			continue
		}
		producer := labelTestTokenUUID(p["WFInput"])
		producerIndex, exists := byID[producer]
		if producer == "" || !exists || producerIndex >= i || i < 1 || i+5 >= len(actions) {
			return nil, fmt.Errorf("raw append producer/order")
		}
		before, after, count := actions[i-1], actions[i+1], actions[i+2]
		for _, a := range []ShortcutAction{before, after, count} {
			if a.WFWorkflowActionIdentifier != "is.workflow.actions.count" || a.WFWorkflowActionParameters["WFCountType"] != "Items" {
				return nil, fmt.Errorf("event count must count Items")
			}
		}
		if !debugLabelIsVariable(before.WFWorkflowActionParameters["Input"], debugLogVariableName) ||
			!debugLabelIsVariable(after.WFWorkflowActionParameters["Input"], debugLogVariableName) ||
			!reflect.DeepEqual(count.WFWorkflowActionParameters["Input"], p["WFInput"]) {
			return nil, fmt.Errorf("event count source identity")
		}
		dictionary, appendEvent, restore := actions[i+3], actions[i+4], actions[i+5]
		if dictionary.WFWorkflowActionIdentifier != "is.workflow.actions.dictionary" ||
			appendEvent.WFWorkflowActionIdentifier != "is.workflow.actions.appendvariable" ||
			appendEvent.WFWorkflowActionParameters["WFVariableName"] != debugSourceEventVariableName ||
			labelTestTokenUUID(appendEvent.WFWorkflowActionParameters["WFInput"]) != dictionary.WFWorkflowActionParameters["UUID"] ||
			restore.WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" ||
			labelTestTokenUUID(restore.WFWorkflowActionParameters["WFVariable"]) != p["UUID"] {
			return nil, fmt.Errorf("event association or original append result")
		}
		fields := labelTestFields(dictionary.WFWorkflowActionParameters["WFItems"])
		if len(fields) != 6 || fields["before"] == nil || fields["after"] == nil || fields["count"] == nil ||
			fields["sourceType"] == nil || fields["label"] == nil || fields["hasLabel"] == nil {
			return nil, fmt.Errorf("event scalar schema")
		}
		for key, action := range map[string]ShortcutAction{"before": before, "after": after, "count": count} {
			if fields[key]["WFItemType"] != float64(itemTypeNumber) ||
				labelTestTokenUUID(fields[key]["WFValue"]) != action.WFWorkflowActionParameters["UUID"] {
				return nil, fmt.Errorf("event %s field provenance", key)
			}
		}
		for _, key := range []string{"sourceType", "label"} {
			value := debugParamMap(debugParamMap(fields[key]["WFValue"])["Value"])
			if fields[key]["WFItemType"] != float64(itemTypeText) || value["attachmentsByRange"] != nil {
				return nil, fmt.Errorf("event %s must be a source literal", key)
			}
		}
		shape, okay := debugParamMap(debugParamMap(fields["sourceType"]["WFValue"])["Value"])["string"].(string)
		if !okay || shape == "" || labelTestHasRef(dictionary.WFWorkflowActionParameters, producer) {
			return nil, fmt.Errorf("event boxed payload or missing source contract")
		}
		result = append(result, p15SourceEventGraph{raw: i, dictionary: i + 3, event: i + 4, shape: shape, producer: producer})
	}
	if sidecarCount != len(result) {
		return nil, fmt.Errorf("event cardinality differs from source append count")
	}
	return result, nil
}

func p15SourceEventActions(t *testing.T, source string, legacy bool) ([]ShortcutAction, []p15SourceEventGraph) {
	t.Helper()
	actions := compileDebugFixture(t, source, legacy)
	events, err := p15CheckSourceEventGraph(actions)
	if err != nil {
		t.Fatal(err)
	}
	return actions, events
}

func TestP15DebugSourceEventsBoolAndNumberBothFrontends(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprint(legacy), func(t *testing.T) {
			decl := "let"
			if legacy {
				decl = "const"
			}
			source := "debugClearLogs()\n" + decl + " flag = true\ndebugLog()\n" +
				decl + " numeric = number(1)\ndebugLog()\ngetVariable(flag)\ndebugLogPrevious()\n" +
				decl + " exported = debugExport(\"json\",false,true,false)\ngetVariable(flag)\ngetVariable(exported)\n"
			actions, events := p15SourceEventActions(t, source, legacy)
			var shapes []string
			for _, event := range events {
				shapes = append(shapes, event.shape)
			}
			if !reflect.DeepEqual(shapes, []string{"Bool", "Number", "Bool"}) {
				t.Fatalf("source distinctions lost: %v", shapes)
			}
			for _, marker := range []string{"analyzed-source-to-raw-append", "SOURCE_EVENT_COVERAGE_VERIFIED", "SOURCE_EVENT_RANGE_INVALID", "SOURCE_LAYOUT_UNSUPPORTED"} {
				if !p15ExportMetadataStringContains(actions, marker) {
					t.Fatalf("missing executable consumer contract %s", marker)
				}
			}
			if !legacy {
				checkDebugMainVoidBoundary(t, actions)
			}
		})
	}
}

type p15ScopedNumericListGraph struct {
	numbers           []int
	snapshot, forward int
}

// Independently follow the real emitted snapshot/forwarding UUIDs to the
// private array's reset and each native Number producer. A List<Number> label
// alone is insufficient: the exact ordered numeric values must be retained.
func p15CheckScopedNumericListGraph(actions []ShortcutAction, event p15SourceEventGraph, want []int) (p15ScopedNumericListGraph, error) {
	result := p15ScopedNumericListGraph{snapshot: -1, forward: -1}
	byID := map[string]int{}
	for i, action := range actions {
		if id, _ := action.WFWorkflowActionParameters["UUID"].(string); id != "" {
			if _, exists := byID[id]; exists {
				return result, fmt.Errorf("duplicate numeric graph UUID")
			}
			byID[id] = i
		}
	}
	forward, okay := byID[event.producer]
	if !okay || forward >= event.raw || actions[forward].WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" {
		return result, fmt.Errorf("numeric result has no immutable forward")
	}
	forwardInput := debugParamMap(actions[forward].WFWorkflowActionParameters["WFVariable"])
	forwardValue := debugParamMap(forwardInput["Value"])
	if forwardInput["WFSerializationType"] != "WFTextTokenAttachment" || forwardValue["Type"] != "ActionOutput" || forwardValue["Aggrandizements"] != nil {
		return result, fmt.Errorf("numeric forwarding reference changed")
	}
	id, _ := forwardValue["OutputUUID"].(string)
	snapshot, okay := byID[id]
	if !okay || snapshot >= forward || actions[snapshot].WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" {
		return result, fmt.Errorf("numeric result lost its original snapshot")
	}
	snapshotInput := debugParamMap(actions[snapshot].WFWorkflowActionParameters["WFVariable"])
	snapshotValue := debugParamMap(snapshotInput["Value"])
	name, _ := snapshotValue["VariableName"].(string)
	if snapshotInput["WFSerializationType"] != "WFTextTokenAttachment" || len(snapshotInput) != 2 ||
		len(snapshotValue) != 2 || snapshotValue["Type"] != "Variable" ||
		!strings.HasPrefix(name, "__cherri_block_") || !strings.HasSuffix(name, "_result") {
		return result, fmt.Errorf("numeric snapshot is not the exact private array")
	}
	reset := -1
	for i := 0; i < snapshot; i++ {
		action := actions[i]
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.setvariable" && action.WFWorkflowActionParameters["WFVariableName"] == name {
			if reset != -1 {
				return result, fmt.Errorf("numeric array was reset more than once")
			}
			reset = i
		}
	}
	if reset < 1 || actions[reset-1].WFWorkflowActionIdentifier != "is.workflow.actions.nothing" ||
		actions[reset].WFWorkflowActionParameters["WFInput"] != nil {
		return result, fmt.Errorf("numeric array has no original empty reset")
	}
	seen := map[string]bool{}
	var values []string
	for i := reset + 1; i < snapshot; i++ {
		action := actions[i]
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.appendvariable" || action.WFWorkflowActionParameters["WFVariableName"] != name {
			continue
		}
		input := debugParamMap(action.WFWorkflowActionParameters["WFInput"])
		value := debugParamMap(input["Value"])
		id, _ := value["OutputUUID"].(string)
		producer, okay := byID[id]
		if input["WFSerializationType"] != "WFTextTokenAttachment" || value["Type"] != "ActionOutput" ||
			value["Aggrandizements"] != nil || !okay || seen[id] || producer <= reset || producer >= i ||
			actions[producer].WFWorkflowActionIdentifier != "is.workflow.actions.number" {
			return result, fmt.Errorf("numeric element lost its unique Number producer")
		}
		seen[id] = true
		values = append(values, fmt.Sprint(actions[producer].WFWorkflowActionParameters["WFNumberActionNumber"]))
		result.numbers = append(result.numbers, producer)
	}
	expected := make([]string, len(want))
	for i, value := range want {
		expected[i] = fmt.Sprint(value)
	}
	if len(values) != len(expected) {
		return result, fmt.Errorf("numeric item count changed: %d != %d", len(values), len(expected))
	}
	for i := range expected {
		if values[i] != expected[i] {
			return result, fmt.Errorf("numeric value %d changed: %q != %q", i, values[i], expected[i])
		}
	}
	result.snapshot, result.forward = snapshot, forward
	return result, nil
}

// A measured value deliberately logs its elapsed Number before the caller's
// explicit log. Validate both real events and the exact single timer source;
// never discard an event to satisfy the caller-value cardinality assertion.
func p15CheckMeasuredSourceEvents(actions []ShortcutAction, shape string) (p15SourceEventGraph, error) {
	var zero p15SourceEventGraph
	events, err := p15CheckSourceEventGraph(actions)
	if err != nil {
		return zero, err
	}
	if len(events) != 2 || events[0].shape != "Number" || events[1].shape != shape ||
		events[0].producer == events[1].producer || events[0].event >= events[1].raw {
		return zero, fmt.Errorf("measure must retain one duration and one value event: %+v", events)
	}
	timer := -1
	for i, action := range actions {
		if action.WFWorkflowActionParameters["UUID"] == events[0].producer {
			timer = i
		}
	}
	if timer < 0 || timer >= events[0].raw ||
		actions[timer].WFWorkflowActionIdentifier != "is.workflow.actions.gettimebetweendates" {
		return zero, fmt.Errorf("duration event lost its original elapsed producer")
	}
	p := actions[timer].WFWorkflowActionParameters
	if len(p) != 4 || p["WFTimeUntilUnit"] != "Seconds" {
		return zero, fmt.Errorf("duration changed its original seconds contract")
	}
	dateReference := func(raw any) map[string]any {
		token := debugParamMap(raw)
		value := debugParamMap(token["Value"])
		attachments := debugParamMap(value["attachmentsByRange"])
		if len(token) != 2 || token["WFSerializationType"] != "WFTextTokenString" ||
			len(value) != 2 || value["string"] != "\uFFFC" || len(attachments) != 1 {
			return nil
		}
		return debugParamMap(attachments["{0, 1}"])
	}
	from, clock := dateReference(p["WFTimeUntilFromDate"]), dateReference(p["WFInput"])
	timerName, okay := from["VariableName"].(string)
	if !okay || len(from) != 2 || from["Type"] != "Variable" ||
		!strings.HasPrefix(timerName, debugTimerVariablePrefix) ||
		len(clock) != 1 || clock["Type"] != "CurrentDate" {
		return zero, fmt.Errorf("duration lost the original timer/current-date pair")
	}
	starts := 0
	for _, action := range actions[:timer] {
		q := action.WFWorkflowActionParameters
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.setvariable" ||
			q["WFVariableName"] != timerName {
			continue
		}
		starts++
		input := debugParamMap(q["WFInput"])
		value := debugParamMap(input["Value"])
		if len(q) != 2 || len(input) != 2 || input["WFSerializationType"] != "WFTextTokenAttachment" ||
			len(value) != 1 || value["Type"] != "CurrentDate" {
			return zero, fmt.Errorf("timer start gained an unrelated input or side effect")
		}
	}
	if starts != 1 {
		return zero, fmt.Errorf("duration source evaluated %d times", starts)
	}
	return events[1], nil
}

func TestP15DebugSourceEventsFlatListBothFrontends(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		for _, tc := range []struct{ expression, shape string }{
			{"list(\"a\",\"b\")", "List<Text>"},
			{"measure(\"numeric-list\") {\nyield [1,2,3]\n}", "List<Number>"},
		} {
			t.Run(fmt.Sprintf("%t/%s", legacy, tc.shape), func(t *testing.T) {
				decl := "let"
				if legacy {
					decl = "const"
				}
				source := "debugClearLogs()\n" + decl + " retained = " + tc.expression + "\ndebugLog(false,false,false,\"שלום 🍒 {literal}\")\n" +
					decl + " exported = debugExport(\"json\",false,true,false,true)\ngetVariable(retained)\ngetVariable(exported)\n"
				actions, events := p15SourceEventActions(t, source, legacy)
				var event p15SourceEventGraph
				if tc.shape == "List<Number>" {
					var err error
					event, err = p15CheckMeasuredSourceEvents(actions, tc.shape)
					if err != nil {
						t.Fatal(err)
					}
					timer := -1
					for i, action := range actions {
						if action.WFWorkflowActionParameters["UUID"] == events[0].producer {
							timer = i
						}
					}
					mutations := map[string]func([]ShortcutAction){
						"duration units": func(a []ShortcutAction) {
							a[timer].WFWorkflowActionParameters["WFTimeUntilUnit"] = "Minutes"
						},
						"duration producer": func(a []ShortcutAction) {
							a[timer].WFWorkflowActionIdentifier = "is.workflow.actions.number"
						},
						"duration start": func(a []ShortcutAction) {
							a[timer].WFWorkflowActionParameters["WFTimeUntilFromDate"] = debugDateFieldToken(Value{Type: "Variable", VariableName: debugTimerVariablePrefix + "foreign"})
						},
						"duration clock": func(a []ShortcutAction) {
							a[timer].WFWorkflowActionParameters["WFInput"] = debugDateFieldToken(Value{Type: "ActionOutput", OutputUUID: "OTHER"})
						},
						"duration raw input": func(a []ShortcutAction) {
							a[events[0].raw].WFWorkflowActionParameters["WFInput"] = debugOutputRef("OTHER")
						},
						"duration count input": func(a []ShortcutAction) {
							a[events[0].raw+2].WFWorkflowActionParameters["Input"] = a[event.raw].WFWorkflowActionParameters["WFInput"]
						},
					}
					for name, mutate := range mutations {
						t.Run(name, func(t *testing.T) {
							raw, err := json.Marshal(actions)
							if err != nil {
								t.Fatal(err)
							}
							var changed []ShortcutAction
							if err = json.Unmarshal(raw, &changed); err != nil {
								t.Fatal(err)
							}
							mutate(changed)
							if _, err = p15CheckMeasuredSourceEvents(changed, tc.shape); err == nil {
								t.Fatal("corrupted duration/list event composition accepted")
							}
						})
					}
				} else {
					if len(events) != 1 || events[0].shape != tc.shape {
						t.Fatalf("flat source list contract: %+v", events)
					}
					event = events[0]
				}
				if legacy && tc.shape == "List<Number>" {
					graph, err := p15CheckScopedNumericListGraph(actions, event, []int{1, 2, 3})
					if err != nil {
						t.Fatal(err)
					}
					mutations := map[string]func([]ShortcutAction){
						"numeric value": func(a []ShortcutAction) {
							a[graph.numbers[1]].WFWorkflowActionParameters["WFNumberActionNumber"] = 99
						},
						"numeric producer kind": func(a []ShortcutAction) {
							a[graph.numbers[0]].WFWorkflowActionIdentifier = "is.workflow.actions.gettext"
						},
						"private snapshot": func(a []ShortcutAction) {
							a[graph.snapshot].WFWorkflowActionParameters["WFVariable"] = debugLogValueRef("unrelated_array")
						},
						"forwarding UUID": func(a []ShortcutAction) {
							a[graph.forward].WFWorkflowActionParameters["WFVariable"] = debugOutputRef("OTHER")
						},
					}
					for name, mutate := range mutations {
						t.Run(name, func(t *testing.T) {
							raw, err := json.Marshal(actions)
							if err != nil {
								t.Fatal(err)
							}
							var changed []ShortcutAction
							if err = json.Unmarshal(raw, &changed); err != nil {
								t.Fatal(err)
							}
							mutate(changed)
							if _, err = p15CheckScopedNumericListGraph(changed, event, []int{1, 2, 3}); err == nil {
								t.Fatal("corrupted numeric producer graph accepted")
							}
						})
					}
				}
			})
		}
	}
}

func TestP15DebugSourceEventsEmptyOneThousandLists(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		for _, count := range []int{0, 1, 1000} {
			name := fmt.Sprint(count)
			if legacy {
				name = "legacy/" + name
			}
			t.Run(name, func(t *testing.T) {
				items := make([]string, count)
				numbers := make([]int, count)
				for i := range items {
					items[i] = fmt.Sprint(i + 1)
					numbers[i] = i + 1
				}
				source := "debugClearLogs()\nlet retained = [" + strings.Join(items, ",") + "]\ngetVariable(retained)\ndebugLog()\ndebugExport()\n"
				if legacy {
					source = "debugClearLogs()\nconst retained = measure(\"numeric-cardinality\") {\nyield [" +
						strings.Join(items, ",") + "]\n}\ngetVariable(retained)\ndebugLog()\ndebugExport()\n"
				}
				actions, events := p15SourceEventActions(t, source, legacy)
				want := "List<Number>"
				if count == 0 {
					want = "List<Unknown>"
				}
				var event p15SourceEventGraph
				if legacy {
					var err error
					event, err = p15CheckMeasuredSourceEvents(actions, want)
					if err != nil {
						t.Fatal(err)
					}
				} else {
					if len(events) != 1 {
						t.Fatalf("one unmeasured source event became %d native events", len(events))
					}
					event = events[0]
				}
				if event.shape != want {
					t.Fatalf("got %s want %s", event.shape, want)
				}
				// An empty source value still executes the same unconditional
				// dictionary/append sequence. No per-source-element expansion.
				if event.event-event.raw != 4 {
					t.Fatal("event emission depends on item count")
				}
				if !p15ExportMetadataStringContains(actions, "REDACTED") {
					t.Fatal("default payload policy lost")
				}
				if legacy {
					// getVariable(retained) is one additional exact immutable
					// forwarding action after measure's own two snapshots.
					prior := event
					for _, action := range actions {
						if action.WFWorkflowActionParameters["UUID"] == prior.producer {
							prior.producer = labelTestTokenUUID(action.WFWorkflowActionParameters["WFVariable"])
							break
						}
					}
					if _, err := p15CheckScopedNumericListGraph(actions, prior, numbers); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
}

func TestP15DebugSourceEventsNoConsumerKeepsOriginalLog(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		decl := "let"
		if legacy {
			decl = "const"
		}
		actions := compileDebugFixture(t, decl+" flag = true\ndebugLog()\n", legacy)
		want := 2
		if !legacy {
			want++
		}
		if len(actions) != want {
			t.Fatalf("no-export actions changed: %d want %d", len(actions), want)
		}
		if actions[0].WFWorkflowActionIdentifier != "is.workflow.actions.number" ||
			actions[1].WFWorkflowActionIdentifier != "is.workflow.actions.appendvariable" ||
			labelTestTokenUUID(actions[1].WFWorkflowActionParameters["WFInput"]) != actions[0].WFWorkflowActionParameters["UUID"] {
			t.Fatal("plain raw log identity changed")
		}
		if p15ExportMetadataStringContains(actions, debugSourceEventVariableName) {
			t.Fatal("unconsumed event storage emitted")
		}
		release, err := compileBuildProfileFixture(t, decl+" flag = true\ndebugLog()\ndebugExport()\n", legacy, BuildProfileRelease)
		if err != nil {
			t.Fatal(err)
		}
		if p15ExportMetadataStringContains(release, "__cherri_debug") {
			t.Fatal("source event diagnostics survived Release")
		}
	}
}

func TestP15DebugSourceEventsLoopClearAndEarlyExport(t *testing.T) {
	source := "debugClearLogs()\nrepeat 2 {\ndebugExport()\nlet flag = true\ndebugLog()\ndebugClearLogs()\n}\n"
	actions, events := p15SourceEventActions(t, source, false)
	if len(events) != 1 {
		t.Fatalf("loop's source event count: %d", len(events))
	}
	rawClears, eventClears := 0, 0
	for i, action := range actions {
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.setvariable" {
			continue
		}
		name := action.WFWorkflowActionParameters["WFVariableName"]
		if name == debugLogVariableName {
			rawClears++
		}
		if name == debugSourceEventVariableName {
			eventClears++
			if i == 0 || actions[i-1].WFWorkflowActionIdentifier != "is.workflow.actions.nothing" ||
				!debugLabelClearParameters(actions[i-1], false) || !debugLabelClearParameters(action, true) {
				t.Fatal("nonempty source-event clear")
			}
		}
	}
	if rawClears != 2 || eventClears != rawClears {
		t.Fatalf("clear pairing %d/%d", rawClears, eventClears)
	}
	if !p15ExportMetadataStringContains(actions, "sourceEvents") {
		t.Fatal("earlier source export was not enrolled for later loop iterations")
	}
}

func TestP15DebugSourceEventsConsumerReusesCompletedRows(t *testing.T) {
	actions, _ := p15SourceEventActions(t, "let flag = true\ndebugLog()\ndebugExport(\"json\",true,true,false,true)\n", false)
	var starts, selected int
	for i, action := range actions {
		p := action.WFWorkflowActionParameters
		if action.WFWorkflowActionIdentifier != "is.workflow.actions.repeat.each" || fmt.Sprint(p["WFControlFlowMode"]) != "0" ||
			!debugLabelIsVariable(p["WFInput"], debugSourceEventVariableName) {
			continue
		}
		starts++
		group := p["GroupingIdentifier"]
		for j := i + 1; j < len(actions); j++ {
			a := actions[j]
			q := a.WFWorkflowActionParameters
			if q["GroupingIdentifier"] == group && fmt.Sprint(q["WFControlFlowMode"]) == "2" {
				break
			}
			if a.WFWorkflowActionIdentifier == "is.workflow.actions.getitemfromlist" {
				selected++
				rowID := labelTestTokenUUID(q["WFInput"])
				prior := false
				for k := 0; k < i; k++ {
					if actions[k].WFWorkflowActionParameters["UUID"] == rowID {
						prior = true
					}
				}
				if rowID == "" || !prior {
					t.Fatal("event payload rows were re-evaluated inside the source-event loop")
				}
			}
		}
	}
	if starts != 1 || selected != 1 {
		t.Fatalf("source-event consumer boundaries %d/%d", starts, selected)
	}
}

func TestP15DebugSourceEventsGraphOracleRejectsCorruption(t *testing.T) {
	original, events := p15SourceEventActions(t, "let flag = true\ndebugLog()\ndebugExport()\n", false)
	if len(events) != 1 {
		t.Fatal("mutation fixture missing one real source event")
	}
	event := events[0]
	mutations := map[string]func([]ShortcutAction){
		"raw source":         func(a []ShortcutAction) { a[event.raw].WFWorkflowActionParameters["WFInput"] = debugOutputRef("OTHER") },
		"count wrong source": func(a []ShortcutAction) { a[event.raw+2].WFWorkflowActionParameters["Input"] = debugOutputRef("OTHER") },
		"count text":         func(a []ShortcutAction) { a[event.raw-1].WFWorkflowActionParameters["WFCountType"] = "Characters" },
		"restore source instead of append": func(a []ShortcutAction) {
			a[event.raw+5].WFWorkflowActionParameters["WFVariable"] = a[event.raw].WFWorkflowActionParameters["WFInput"]
		},
		"event raw payload": func(a []ShortcutAction) {
			a[event.event].WFWorkflowActionParameters["WFInput"] = a[event.raw].WFWorkflowActionParameters["WFInput"]
		},
		"duplicate producer": func(a []ShortcutAction) {
			a[event.raw+1].WFWorkflowActionParameters["UUID"] = a[event.raw-1].WFWorkflowActionParameters["UUID"]
		},
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			data, err := json.Marshal(original)
			if err != nil {
				t.Fatal(err)
			}
			var actions []ShortcutAction
			if err = json.Unmarshal(data, &actions); err != nil {
				t.Fatal(err)
			}
			mutate(actions)
			if _, err = p15CheckSourceEventGraph(actions); err == nil {
				t.Fatal("corrupted actual compile graph was accepted")
			}
		})
	}
}

func TestP15DebugSourceProvenanceRejectsDriftAndNativeGuesses(t *testing.T) {
	makeProducer := func() ShortcutAction {
		a := ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.number", WFWorkflowActionParameters: map[string]any{"UUID": "ONE", "WFNumberActionNumber": "1"}}
		debugMarkSourceProducer(&a, backend.DebugSourceType{Kind: "Bool"})
		return a
	}
	a := makeProducer()
	if debugSourceTypeForOutput([]ShortcutAction{a}, "ONE").Kind != "Bool" {
		t.Fatal("analyzed source Bool lost")
	}
	a.WFWorkflowActionParameters["WFNumberActionNumber"] = "2"
	if debugSourceTypeForOutput([]ShortcutAction{a}, "ONE").Kind != "Unknown" {
		t.Fatal("changed native producer retained stale source proof")
	}
	a = makeProducer()
	if debugSourceTypeForOutput([]ShortcutAction{a, a}, "ONE").Kind != "Unknown" {
		t.Fatal("duplicate UUID was treated as a unique source")
	}
	untyped := ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.number", WFWorkflowActionParameters: map[string]any{"UUID": "UNTYPED", "WFNumberActionNumber": "1"}}
	if debugSourceTypeForOutput([]ShortcutAction{untyped}, "UNTYPED").Kind != "Unknown" {
		t.Fatal("native numeric value was guessed to be source Bool")
	}
	ref := map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{
		"Type": "ActionOutput", "OutputUUID": "ONE", "Aggrandizements": []any{map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFStringContentItem"}},
	}}
	if _, okay := debugExactSourceOutput(ref); okay {
		t.Fatal("native conversion inherited the original source type")
	}

	// Exact references carry the producer's proof through both source
	// backends. Extra native fields must not become proof by projection.
	var checkForwarding = func(t *testing.T, raw any, want string) {
		t.Helper()
		var prior = []ShortcutAction{makeProducer()}
		var exact, accepted = debugExactSourceOutput(raw)
		if accepted != (want == "Bool") || (accepted && exact.OutputUUID != "ONE") {
			t.Fatalf("exact reference accepted=%t, value=%+v, want %s", accepted, exact, want)
		}
		if got := debugGetVariableSourceType(raw, prior); got.Kind != want {
			t.Fatalf("direct forwarding = %+v, want %s", got, want)
		}
		for _, route := range []string{"legacy", "canonical"} {
			var forward = ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.getvariable",
				WFWorkflowActionParameters: map[string]any{"UUID": "FORWARD", "WFVariable": raw}}
			if route == "legacy" {
				debugMarkLegacyAction(&forward, "getVariable", Variable, nil, prior)
			} else {
				debugMarkCanonicalProducer(&forward, "getVariable", backend.DebugSourceType{Kind: "Unknown"}, prior)
			}
			if got := debugCheckedProducerType(forward); got.Kind != want {
				t.Fatalf("%s forwarding = %+v, want %s", route, got, want)
			}
		}
	}
	for _, name := range []string{"", "Original Bool"} {
		for i, empty := range [][]Aggrandizement{nil, {}} {
			t.Run(fmt.Sprintf("exact_forward/%q/empty_%d", name, i), func(t *testing.T) {
				var valid = debugOutputRef("ONE")
				valid.Value.OutputName = name
				valid.Value.Aggrandizements = empty
				checkForwarding(t, valid, "Bool")
				checkForwarding(t, &valid, "Bool")
				var exact, okay = debugExactSourceOutput(valid)
				if !okay || exact.OutputName != name {
					t.Fatal("exact reference lost its output name")
				}
			})
		}
	}
	for name, mutate := range map[string]func(*WFTextTokenAttachment){
		"trigger":       func(ref *WFTextTokenAttachment) { ref.Value.TriggerIdentifier = "foreign" },
		"variable name": func(ref *WFTextTokenAttachment) { ref.Value.VariableName = "foreign" },
		"payload":       func(ref *WFTextTokenAttachment) { ref.Value.Value = "foreign" },
		"variable":      func(ref *WFTextTokenAttachment) { ref.Value.Variable = "foreign" },
		"dictionary": func(ref *WFTextTokenAttachment) {
			ref.Value.WFDictionaryFieldValueItems = []WFDictionaryFieldValueItem{{WFKey: "foreign", WFValue: "payload"}}
		},
		"attachments": func(ref *WFTextTokenAttachment) {
			ref.Value.AttachmentsByRange = map[string]Value{"{0,1}": {Type: "Variable", VariableName: "foreign"}}
		},
		"string":         func(ref *WFTextTokenAttachment) { ref.Value.String = "foreign" },
		"prompt":         func(ref *WFTextTokenAttachment) { ref.Value.Prompt = "foreign" },
		"serializer":     func(ref *WFTextTokenAttachment) { ref.WFSerializationType = "Other" },
		"type":           func(ref *WFTextTokenAttachment) { ref.Value.Type = "Variable" },
		"missing output": func(ref *WFTextTokenAttachment) { ref.Value.OutputUUID = "" },
		"property": func(ref *WFTextTokenAttachment) {
			ref.Value.Aggrandizements = []Aggrandizement{{Type: "WFPropertyVariableAggrandizement", PropertyName: "Count"}}
		},
		"coercion": func(ref *WFTextTokenAttachment) {
			ref.Value.Aggrandizements = []Aggrandizement{{Type: "WFCoercionVariableAggrandizement", CoercionItemClass: "WFStringContentItem"}}
		},
	} {
		t.Run("exact_forward_guard/"+name, func(t *testing.T) {
			var changed = debugOutputRef("ONE")
			mutate(&changed)
			checkForwarding(t, changed, "Unknown")
			checkForwarding(t, &changed, "Unknown")
		})
	}
	checkForwarding(t, (*WFTextTokenAttachment)(nil), "Unknown")
	for _, tc := range []struct {
		name    string
		present bool
		value   any
		want    string
	}{
		{"omitted", false, nil, "Bool"},
		{"empty", true, "", "Bool"},
		{"named", true, "Original Bool", "Bool"},
		{"null", true, nil, "Unknown"},
		{"number", true, 1, "Unknown"},
		{"bool", true, true, "Unknown"},
		{"object", true, map[string]any{"VariableName": "foreign"}, "Unknown"},
	} {
		t.Run("exact_map_name/"+tc.name, func(t *testing.T) {
			var value = map[string]any{"Type": "ActionOutput", "OutputUUID": "ONE"}
			if tc.present {
				value["OutputName"] = tc.value
			}
			var raw = map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": value}
			checkForwarding(t, raw, tc.want)
			if tc.want == "Bool" {
				var exact, okay = debugExactSourceOutput(raw)
				var name, _ = tc.value.(string)
				if !okay || exact.OutputName != name {
					t.Fatal("exact map reference lost its output name")
				}
			}
			value["VariableName"] = "foreign"
			checkForwarding(t, raw, "Unknown")
		})
	}

	// The text-only List action keeps its original contract. These are the
	// invalid numeric expressions retained from the first actual failing run.
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprintf("text_list_rejects_numbers/%t", legacy), func(t *testing.T) {
			decl := "let"
			if legacy {
				decl = "const"
			}
			_, err := compileBuildProfileFixture(t, decl+" values = list(1,2,3)\n", legacy, BuildProfileDebug)
			if err == nil || !strings.Contains(strings.ToLower(fmt.Sprint(err)), "listitem") ||
				!strings.Contains(strings.ToLower(fmt.Sprint(err)), "text") {
				t.Fatalf("text-only list action contract changed: %v", err)
			}
		})
	}
	makeBlock := func(values []interface{}) *legacyScopedBlock {
		return &legacyScopedBlock{prefix: "__cherri_block_source_proof", resultType: Arr,
			result: actionArgument{valueType: Arr, value: values}}
	}
	for _, tc := range []struct {
		name   string
		values []interface{}
		want   backend.DebugSourceType
	}{
		{"numeric", []interface{}{float64(1), float64(2)}, backend.DebugSourceType{Kind: "List", Element: "Number"}},
		{"text", []interface{}{"a", "b"}, backend.DebugSourceType{Kind: "List", Element: "Text"}},
		{"empty", []interface{}{}, backend.DebugSourceType{Kind: "List", Element: "Unknown"}},
		{"mixed", []interface{}{float64(1), "2"}, backend.DebugSourceType{Kind: "UnsupportedList"}},
		{"null", []interface{}{nil}, backend.DebugSourceType{Kind: "UnsupportedList"}},
		{"nested", []interface{}{[]interface{}{float64(1)}}, backend.DebugSourceType{Kind: "UnsupportedList"}},
		{"dictionary", []interface{}{map[string]interface{}{"x": float64(1)}}, backend.DebugSourceType{Kind: "UnsupportedList"}},
		{"bool carrier unqualified", []interface{}{true}, backend.DebugSourceType{Kind: "UnsupportedList"}},
		{"nonfinite", []interface{}{math.Inf(1)}, backend.DebugSourceType{Kind: "UnsupportedList"}},
	} {
		t.Run("scoped_literal/"+tc.name, func(t *testing.T) {
			block := makeBlock(tc.values)
			if got := debugLegacyScopedSnapshotType(block, debugLogValueRef(block.prefix+"_result"), nil); got != tc.want {
				t.Fatalf("parsed literal proof: %+v != %+v", got, tc.want)
			}
		})
	}
	for name, mutate := range map[string]func(*legacyScopedBlock, *WFTextTokenAttachment){
		"unrelated mutable": func(_ *legacyScopedBlock, ref *WFTextTokenAttachment) { ref.Value.VariableName = "user_array" },
		"property retarget": func(_ *legacyScopedBlock, ref *WFTextTokenAttachment) {
			ref.Value.Aggrandizements = []Aggrandizement{{Type: "WFPropertyVariableAggrandizement", PropertyName: "Count"}}
		},
		"coercion": func(_ *legacyScopedBlock, ref *WFTextTokenAttachment) {
			ref.Value.Aggrandizements = []Aggrandizement{{Type: "WFCoercionVariableAggrandizement", CoercionItemClass: "WFStringContentItem"}}
		},
		"hidden payload":   func(_ *legacyScopedBlock, ref *WFTextTokenAttachment) { ref.Value.Value = "foreign" },
		"wrong serializer": func(_ *legacyScopedBlock, ref *WFTextTokenAttachment) { ref.WFSerializationType = "Other" },
		"wrong prefix":     func(block *legacyScopedBlock, _ *WFTextTokenAttachment) { block.prefix = "user_array" },
		"nonliteral result": func(block *legacyScopedBlock, _ *WFTextTokenAttachment) {
			block.result = actionArgument{valueType: Variable, value: varValue{value: "user_array"}}
		},
		"wrong result kind": func(block *legacyScopedBlock, _ *WFTextTokenAttachment) { block.resultType = String },
		"callback result":   func(block *legacyScopedBlock, _ *WFTextTokenAttachment) { block.paginate = true },
	} {
		t.Run("scoped_capture_guard/"+name, func(t *testing.T) {
			block := makeBlock([]interface{}{float64(1)})
			ref := debugLogValueRef(block.prefix + "_result")
			mutate(block, &ref)
			if got := debugLegacyScopedSnapshotType(block, ref, nil); got.Kind != "Unknown" {
				t.Fatalf("unproven mutable capture admitted: %+v", got)
			}
		})
	}
	block := makeBlock([]interface{}{float64(1), float64(2), float64(3)})
	capture := debugLogValueRef(block.prefix + "_result")
	snapshot := ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.getvariable",
		WFWorkflowActionParameters: map[string]any{"UUID": "SCOPED_SNAPSHOT", "WFVariable": capture}}
	debugMarkSourceProducer(&snapshot, debugLegacyScopedSnapshotType(block, capture, nil))
	block.result.value = []interface{}{"later source environment"}
	forward := debugOutputRef("SCOPED_SNAPSHOT")
	wantList := backend.DebugSourceType{Kind: "List", Element: "Number"}
	if got := debugLegacyScopedSnapshotType(block, forward, []ShortcutAction{snapshot}); got != wantList {
		t.Fatalf("immutable snapshot retargeted to later source state: %+v", got)
	}
	for name, mutate := range map[string]func(*WFTextTokenAttachment){
		"property": func(ref *WFTextTokenAttachment) {
			ref.Value.Aggrandizements = []Aggrandizement{{Type: "WFPropertyVariableAggrandizement", PropertyName: "Count"}}
		},
		"hidden payload":    func(ref *WFTextTokenAttachment) { ref.Value.Value = "foreign" },
		"variable retarget": func(ref *WFTextTokenAttachment) { ref.Value.VariableName = "foreign" },
	} {
		t.Run("scoped_forward_guard/"+name, func(t *testing.T) {
			changed := forward
			mutate(&changed)
			if got := debugLegacyScopedSnapshotType(block, changed, []ShortcutAction{snapshot}); got.Kind != "Unknown" {
				t.Fatalf("retargeted immutable forwarding admitted: %+v", got)
			}
		})
	}
	if got := debugLegacyScopedSnapshotType(block, forward, []ShortcutAction{snapshot, snapshot}); got.Kind != "Unknown" {
		t.Fatalf("duplicate immutable producer admitted: %+v", got)
	}
	snapshot.WFWorkflowActionParameters["WFVariable"] = debugLogValueRef("other_array")
	if got := debugLegacyScopedSnapshotType(block, forward, []ShortcutAction{snapshot}); got.Kind != "Unknown" {
		t.Fatalf("changed producer kept its old provenance: %+v", got)
	}
}

func TestP15DebugSourceEventsPrivateGuardsRemainClosed(t *testing.T) {
	for name, source := range map[string]string{
		"null":          "let value = null\ndebugLog()\ndebugExport()\nreturn 1",
		"null previous": "let value = null\ndebugLogPrevious()\ndebugExport()\nreturn 1",
		"nested list":   "let value = [[1]]\ngetVariable(value)\ndebugLog()\ndebugExport()\nreturn 1",
	} {
		t.Run(name, func(t *testing.T) {
			raw, err := CompileSourceToPlist("p15-source-events-private.cherri", source)
			if err == nil || len(raw) != 0 || !strings.Contains(fmt.Sprint(err), "E_TARGET_VALUE_SHAPE") {
				t.Fatalf("private observer weakened: %d %v", len(raw), err)
			}
		})
	}
}

func TestP15DebugSourceEventsReservedWriteFailsOnlyEnrolledExport(t *testing.T) {
	raw := "native.action(\"is.workflow.actions.setvariable\",{\"WFVariableName\":\"__cherri_debug_log_events\",\"WFInput\":\"foreign\"})\n"
	if _, err := CompileSourceToPlist("source-events-raw-control.cherri", raw+"return 1"); err != nil {
		t.Fatal(err)
	}
	_, err := CompileSourceToPlist("source-events-raw-enrolled.cherri", raw+"let flag = true\ndebugLog()\ndebugExport()\nreturn 1")
	if err == nil || !strings.Contains(fmt.Sprint(err), "DEBUG_EXPORT_SOURCE") {
		t.Fatalf("forged source-event state was accepted: %v", err)
	}
}

func TestP15DebugSourceEventsPrivacyAndFormatControls(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		for _, format := range []string{"json", "text"} {
			for _, includeTypes := range []bool{false, true} {
				for _, redact := range []bool{false, true} {
					t.Run(fmt.Sprintf("%t/%s/types_%t/redact_%t", legacy, format, includeTypes, redact), func(t *testing.T) {
						decl := "let"
						if legacy {
							decl = "const"
						}
						source := decl + " retained = list(\"SOURCE_PRIVATE_SENTINEL\",\"SECOND_PRIVATE_SENTINEL\")\n" +
							"debugLog(false,false,false,\"LABEL_PRIVATE_SENTINEL\")\ntext(\"CHERRI_EXPORT_BEFORE\")\n" +
							"debugExport(" + fmt.Sprintf("%q,false,%t,%t,true", format, includeTypes, redact) + ")\n"
						actions, events := p15SourceEventActions(t, source, legacy)
						if len(events) != 1 || events[0].shape != "List<Text>" {
							t.Fatal("privacy fixture lacks typed flat list")
						}
						export := p15ExportMetadataGraph(t, actions)
						if p15ExportMetadataStringContains(export, "SOURCE_PRIVATE_SENTINEL") ||
							p15ExportMetadataStringContains(export, "LABEL_PRIVATE_SENTINEL") {
							t.Fatal("private source literals copied into exporter")
						}
						if p15ExportMetadataStringContains(export, "ANALYZED_SOURCE") != includeTypes {
							t.Fatal("includeTypes source contract changed")
						}
						labelReads := 0
						for _, action := range export {
							if action.WFWorkflowActionIdentifier == "is.workflow.actions.getvalueforkey" &&
								action.WFWorkflowActionParameters["WFDictionaryKey"] == "label" {
								labelReads++
							}
						}
						if redact && labelReads != 0 {
							t.Fatal("default redaction read source labels")
						}
						if !redact && labelReads == 0 {
							t.Fatal("explicit source labels lost")
						}
					})
				}
			}
		}
	}
}

func TestP15DebugSourceCurrentDateBothFrontends(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprint(legacy), func(t *testing.T) {
			var decl = "let"
			if legacy {
				decl = "const"
			}
			// The Bool enrolls the event consumer; both reads must retain the
			// builtin Date contract through an actual immutable snapshot.
			var source = "debugClearLogs()\n" + decl + " flag = true\ndebugLog()\n" +
				decl + " captured = getVariable(CurrentDate)\ndebugLog()\n" +
				"getVariable(captured)\ndebugLogPrevious()\n" +
				"debugExport(\"json\",true,true,false)\n"
			var actions, events = p15SourceEventActions(t, source, legacy)
			var shapes []string
			for _, event := range events {
				shapes = append(shapes, event.shape)
			}
			if !reflect.DeepEqual(shapes, []string{"Bool", "Date", "Date"}) {
				t.Fatalf("CurrentDate source contract lost: %v", shapes)
			}
			if !p15ExportMetadataStringContains(actions, "SOURCE_EVENT_COVERAGE_VERIFIED") {
				t.Fatal("source event consumer missing")
			}
			// A known scalar Date alone must not enroll an Unknown event.
			actions = compileDebugFixture(t, "getVariable(CurrentDate)\ndebugLog()\ndebugExport()\n", legacy)
			for _, action := range actions {
				if action.WFWorkflowActionParameters["WFVariableName"] == debugSourceEventVariableName {
					t.Fatal("known CurrentDate enrolled an unproven source event")
				}
			}
		})
	}
}

func TestP15DebugSourceCurrentDateScopedMeasureBothFrontends(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprint(legacy), func(t *testing.T) {
			var decl = "let"
			if legacy {
				decl = "const"
			}
			// A Bool enrolls the original event consumer. The measured Date
			// must survive its snapshot and later forwarding without being
			// inferred from the elapsed Number or a later parser environment.
			var source = "debugClearLogs()\n" + decl + " flag = true\ndebugLog()\n" +
				decl + " captured = measure(\"scoped-current-date\") {\nyield CurrentDate\n}\ndebugLog()\n" +
				"getVariable(captured)\ndebugLogPrevious()\ndebugExport(\"json\",true,true,false)\n"
			var actions, events = p15SourceEventActions(t, source, legacy)
			var shapes []string
			for _, event := range events {
				shapes = append(shapes, event.shape)
			}
			if !reflect.DeepEqual(shapes, []string{"Bool", "Number", "Date", "Date"}) {
				t.Fatalf("scoped CurrentDate source contract lost: %v", shapes)
			}
			if !p15ExportMetadataStringContains(actions, "SOURCE_EVENT_COVERAGE_VERIFIED") {
				t.Fatal("source event consumer missing")
			}
			// With only known scalar results, measure must not enroll an
			// Unknown sidecar merely because its Date required a snapshot.
			actions = compileDebugFixture(t, decl+" captured = measure(\"scoped-date-only\") {\nyield CurrentDate\n}\ndebugLog()\ndebugExport()\n", legacy)
			for _, action := range actions {
				if action.WFWorkflowActionParameters["WFVariableName"] == debugSourceEventVariableName {
					t.Fatal("known scoped CurrentDate enrolled an unproven source event")
				}
			}
		})
	}
}

func TestP15DebugSourceCurrentDateReferenceGuards(t *testing.T) {
	var exact = WFTextTokenAttachment{WFSerializationType: "WFTextTokenAttachment", Value: Value{Type: "CurrentDate"}}
	if got := debugLegacyScopedSnapshotType(nil, exact, nil); got.Kind != "Date" {
		t.Fatalf("exact builtin scoped snapshot lost Date: %+v", got)
	}
	for _, ref := range []any{exact, &exact, debugCurrentDateRef()} {
		for _, legacy := range []bool{false, true} {
			var action = ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.getvariable",
				WFWorkflowActionParameters: map[string]any{"UUID": "DATE", "WFVariable": ref}}
			if legacy {
				debugMarkLegacyAction(&action, "getVariable", Variable, nil, nil)
			} else {
				debugMarkCanonicalProducer(&action, "getVariable", backend.DebugSourceType{Kind: "Unknown"}, nil)
			}
			if got := debugCheckedProducerType(action); got.Kind != "Date" {
				t.Fatalf("exact builtin reference lost Date (legacy=%t): %+v", legacy, got)
			}
			action.WFWorkflowActionParameters["WFVariable"] = debugLogValueRef("changed")
			if got := debugCheckedProducerType(action); got.Kind != "Unknown" {
				t.Fatalf("retargeted producer retained Date proof: %+v", got)
			}
		}
	}
	for name, mutate := range map[string]func(*WFTextTokenAttachment){
		"clipboard":         func(ref *WFTextTokenAttachment) { ref.Value.Type = "Clipboard" },
		"mutable name":      func(ref *WFTextTokenAttachment) { ref.Value = Value{Type: "Variable", VariableName: "CurrentDate"} },
		"serializer":        func(ref *WFTextTokenAttachment) { ref.WFSerializationType = "Other" },
		"output identity":   func(ref *WFTextTokenAttachment) { ref.Value.OutputUUID = "foreign" },
		"variable identity": func(ref *WFTextTokenAttachment) { ref.Value.VariableName = "foreign" },
		"hidden payload":    func(ref *WFTextTokenAttachment) { ref.Value.Value = "foreign" },
		"property": func(ref *WFTextTokenAttachment) {
			ref.Value.Aggrandizements = []Aggrandizement{{Type: "WFPropertyVariableAggrandizement", PropertyName: "Name"}}
		},
		"coercion": func(ref *WFTextTokenAttachment) {
			ref.Value.Aggrandizements = []Aggrandizement{{Type: "WFCoercionVariableAggrandizement", CoercionItemClass: "WFStringContentItem"}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			var changed = exact
			mutate(&changed)
			if got := debugGetVariableSourceType(changed, nil); got.Kind != "Unknown" {
				t.Fatalf("unproven or transformed reference admitted: %+v", got)
			}
			if got := debugLegacyScopedSnapshotType(nil, changed, nil); got.Kind != "Unknown" {
				t.Fatalf("unproven or transformed scoped reference admitted: %+v", got)
			}
		})
	}
	var altered = debugCurrentDateRef()
	altered["extra"] = "foreign"
	if got := debugGetVariableSourceType(altered, nil); got.Kind != "Unknown" {
		t.Fatalf("extra native payload admitted: %+v", got)
	}
	var nilRef *WFTextTokenAttachment
	if got := debugGetVariableSourceType(nilRef, nil); got.Kind != "Unknown" {
		t.Fatalf("nil reference admitted: %+v", got)
	}
	var raw = ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.getvariable",
		WFWorkflowActionParameters: map[string]any{"UUID": "RAW", "WFVariable": exact},
		rawNativeEnvelope:          map[string]any{"opaque": true}}
	debugMarkLegacyAction(&raw, "getVariable", Variable, nil, nil)
	if got := debugCheckedProducerType(raw); got.Kind != "Unknown" {
		t.Fatalf("raw native action acquired source proof: %+v", got)
	}
}

func TestP15DebugSourceCurrentDateRepositoryFixtureParity(t *testing.T) {
	var path, err = filepath.Abs(filepath.Join("tests", "debug-export-payload-diagnostics.cherri"))
	if err != nil {
		t.Fatal(err)
	}
	var source []byte
	source, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var legacy map[string]any
	legacy, err = compileLegacySourceToRawMapInMemory(string(source))
	if err != nil {
		t.Fatal(err)
	}
	var migrated string
	var diagnostics []migrate.MigrationDiagnostic
	migrated, diagnostics, err = migrate.MigrateSourceWithDiagnosticsAtPath(string(source), path)
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("original fixture migration: %v %v", err, diagnostics)
	}
	var data []byte
	data, err = compileSourceToPlistWithSession(path+".v2.cherri", migrated, CompileOptions{}, p15CurrentDateRawSession)
	if err != nil {
		t.Fatal(err)
	}
	var v2 map[string]any
	v2, err = decodeShortcutRawMap(data)
	if err != nil {
		t.Fatal(err)
	}
	if err := p15CurrentDateFixtureParityError(legacy, v2); err != nil {
		t.Fatalf("unchanged public fixture differs after migration: %v", err)
	}
}
