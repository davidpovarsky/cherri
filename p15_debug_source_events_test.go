package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/backend"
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

func TestP15DebugSourceEventsFlatListBothFrontends(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		for _, tc := range []struct{ expression, shape string }{
			{"list(\"a\",\"b\")", "List<Text>"},
			{"list(1,2,3)", "List<Number>"},
		} {
			t.Run(fmt.Sprintf("%t/%s", legacy, tc.shape), func(t *testing.T) {
				decl := "let"
				if legacy {
					decl = "const"
				}
				source := "debugClearLogs()\n" + decl + " retained = " + tc.expression + "\ndebugLog(false,false,false,\"שלום 🍒 {literal}\")\n" +
					decl + " exported = debugExport(\"json\",false,true,false,true)\ngetVariable(retained)\ngetVariable(exported)\n"
				_, events := p15SourceEventActions(t, source, legacy)
				if len(events) != 1 || events[0].shape != tc.shape {
					t.Fatalf("flat source list contract: %+v", events)
				}
			})
		}
	}
}

func TestP15DebugSourceEventsEmptyOneThousandLists(t *testing.T) {
	for _, count := range []int{0, 1, 1000} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			items := make([]string, count)
			for i := range items {
				items[i] = fmt.Sprint(i + 1)
			}
			source := "debugClearLogs()\nlet retained = [" + strings.Join(items, ",") + "]\ngetVariable(retained)\ndebugLog()\ndebugExport()\n"
			actions, events := p15SourceEventActions(t, source, false)
			if len(events) != 1 {
				t.Fatalf("one source event became %d native events", len(events))
			}
			want := "List<Number>"
			if count == 0 {
				want = "List<Unknown>"
			}
			if events[0].shape != want {
				t.Fatalf("got %s want %s", events[0].shape, want)
			}
			// An empty source value still executes the same unconditional
			// dictionary/append sequence. No per-source-element expansion.
			if events[0].event-events[0].raw != 4 {
				t.Fatal("event emission depends on item count")
			}
			if !p15ExportMetadataStringContains(actions, "REDACTED") {
				t.Fatal("default payload policy lost")
			}
		})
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
