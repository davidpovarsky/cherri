package main

import (
	"fmt"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/backend"
)

const debugSourceEventVariableName = "__cherri_debug_log_events"

type debugSourceEvent struct {
	parameters string
	sourceType backend.DebugSourceType
	label      string
	labeled    bool
}

type debugSourceExport struct {
	options                debugExportOptions
	resultUUID, resultName string
	length                 int
}

type debugSourceExportMarker struct {
	export     *debugSourceExport
	offset     int
	parameters string
	identifier string
}

func debugMarkLogEvent(actions []ShortcutAction, sourceType backend.DebugSourceType, label string, labeled bool) {
	for i := range actions {
		action := &actions[i]
		if action.WFWorkflowActionIdentifier == "is.workflow.actions.appendvariable" &&
			action.WFWorkflowActionParameters["WFVariableName"] == debugLogVariableName {
			action.debugEvent = &debugSourceEvent{parameters: debugSourceParameters(*action), sourceType: sourceType, label: label, labeled: labeled}
		}
	}
}

func debugMarkExport(actions []ShortcutAction, params map[string]any) error {
	options, err := parseDebugExportOptions(params)
	if err != nil {
		return err
	}
	if len(actions) == 0 {
		return fmt.Errorf("DEBUG_EXPORT_SOURCE: empty export expansion")
	}
	last := actions[len(actions)-1]
	id, _ := last.WFWorkflowActionParameters["UUID"].(string)
	name, _ := last.WFWorkflowActionParameters["CustomOutputName"].(string)
	if id == "" || last.WFWorkflowActionIdentifier != "is.workflow.actions.setitemname" {
		return fmt.Errorf("DEBUG_EXPORT_SOURCE: missing original export result")
	}
	context := &debugSourceExport{options: options, resultUUID: id, resultName: name, length: len(actions)}
	for i := range actions {
		actions[i].debugExport = &debugSourceExportMarker{export: context, offset: i,
			parameters: debugSourceParameters(actions[i]), identifier: actions[i].WFWorkflowActionIdentifier}
	}
	return nil
}

// The event record contains only counts and a normalized source contract. Its
// payload is the existing raw buffer; no source expression is executed twice.
func debugSourceEventActions(action ShortcutAction) ([]ShortcutAction, int) {
	b := &debugExportExpansion{}
	before := b.count(debugLogValueRef(debugLogVariableName))
	raw := action
	raw.WFWorkflowActionParameters = make(map[string]any, len(action.WFWorkflowActionParameters)+1)
	for k, v := range action.WFWorkflowActionParameters {
		raw.WFWorkflowActionParameters[k] = v
	}
	uuid, _ := raw.WFWorkflowActionParameters["UUID"].(string)
	if uuid == "" {
		uuid = strings.ToUpper(nextGeneratedUUID("debug-source-event"))
		raw.WFWorkflowActionParameters["UUID"] = uuid
	}
	rawIndex := len(b.actions)
	b.actions = append(b.actions, raw)
	after := b.count(debugLogValueRef(debugLogVariableName))
	count := b.count(action.WFWorkflowActionParameters["WFInput"])
	hasLabel := 0.0
	if action.debugEvent.labeled {
		hasLabel = 1.0
	}
	var fields any = []WFDictionaryFieldValueItem{
		buildDictionaryItem("before", itemTypeNumber, debugDateFieldToken(before.Value)),
		buildDictionaryItem("after", itemTypeNumber, debugDateFieldToken(after.Value)),
		buildDictionaryItem("count", itemTypeNumber, debugDateFieldToken(count.Value)),
		buildDictionaryItem("sourceType", itemTypeText, debugLabelLiteral(debugSourceShape(action.debugEvent.sourceType))),
		buildDictionaryItem("hasLabel", itemTypeNumber, hasLabel),
		buildDictionaryItem("label", itemTypeText, debugLabelLiteral(action.debugEvent.label)),
	}
	metadata := b.produce("dictionary", map[string]any{"WFItems": makeExplicitDictionaryValue(&fields)})
	b.add("appendvariable", map[string]any{"WFVariableName": debugSourceEventVariableName, "WFInput": metadata})
	// Preserve the exact original append's implicit result, not an assumption
	// that Add to Variable returns its input or the complete shared buffer.
	b.produce("getvariable", map[string]any{"WFVariable": debugOutputRef(uuid)})
	return b.actions, rawIndex
}

func debugSourceClearActions() []ShortcutAction {
	return []ShortcutAction{
		{WFWorkflowActionIdentifier: "is.workflow.actions.nothing", WFWorkflowActionParameters: map[string]any{}},
		{WFWorkflowActionIdentifier: "is.workflow.actions.setvariable", WFWorkflowActionParameters: map[string]any{"WFVariableName": debugSourceEventVariableName}},
		{WFWorkflowActionIdentifier: "is.workflow.actions.nothing", WFWorkflowActionParameters: map[string]any{}},
	}
}

// Finalization happens after source lowering, so metadata never becomes the
// Previous observed by a later source log. It enrolls only an actual export
// together with a source Bool/List or an explicitly unproven layout. Programs
// without that consumer keep their original native actions and UUID stream.
func finalizeDebugSourceEvents(prior []ShortcutAction) ([]ShortcutAction, map[int]int, error) {
	hasExport, needsEvents := false, false
	for _, action := range prior {
		hasExport = hasExport || action.debugExport != nil
		needsEvents = needsEvents || (action.debugEvent != nil && action.debugEvent.sourceType.NeedsEvents())
	}
	if !hasExport || !needsEvents {
		return prior, nil, nil
	}
	for i, action := range prior {
		name, _ := action.WFWorkflowActionParameters["WFVariableName"].(string)
		if debugSourceExportVariable(name) {
			return nil, nil, fmt.Errorf("DEBUG_EXPORT_SOURCE: authored write to reserved source-event buffer")
		}
		if name != debugLogVariableName {
			continue
		}
		switch action.WFWorkflowActionIdentifier {
		case "is.workflow.actions.appendvariable":
			if action.debugEvent == nil || !debugOwnedInlineAction(prior, i) ||
				action.debugEvent.parameters == "" || action.debugEvent.parameters != debugSourceParameters(action) {
				return nil, nil, fmt.Errorf("DEBUG_EXPORT_SOURCE: raw log append lacks an exact source event")
			}
		case "is.workflow.actions.setvariable":
			if !action.debugClear || !debugOwnedInlineAction(prior, i) || i == 0 ||
				prior[i-1].WFWorkflowActionIdentifier != "is.workflow.actions.nothing" ||
				!debugOwnedInlineAction(prior, i-1) || !debugLabelClearParameters(prior[i-1], false) || !debugLabelClearParameters(action, true) {
				return nil, nil, fmt.Errorf("DEBUG_EXPORT_SOURCE: raw log replacement lacks an owned empty clear")
			}
			if _, explicit := action.WFWorkflowActionParameters["WFInput"]; explicit {
				return nil, nil, fmt.Errorf("DEBUG_EXPORT_SOURCE: raw log clear unexpectedly has an input")
			}
		default:
			return nil, nil, fmt.Errorf("DEBUG_EXPORT_SOURCE: unsupported raw-buffer mutation")
		}
	}
	result := make([]ShortcutAction, 0, len(prior))
	positions := make(map[int]int, len(prior))
	newInline, newCollector := map[int]bool{}, map[int]bool{}
	newInlineUUIDs, newCollectorUUIDs := map[string]bool{}, map[string]bool{}
	appendActions := func(actions []ShortcutAction, inline, collector bool) {
		for _, action := range actions {
			index := len(result)
			result = append(result, action)
			uuid, _ := action.WFWorkflowActionParameters["UUID"].(string)
			if inline {
				newInline[index] = true
				if uuid != "" {
					newInlineUUIDs[uuid] = true
				}
			}
			if collector {
				newCollector[index] = true
				if uuid != "" {
					newCollectorUUIDs[uuid] = true
				}
			}
		}
	}
	for i := 0; i < len(prior); i++ {
		action := prior[i]
		positions[i] = len(result)
		if marker := action.debugExport; marker != nil {
			context := marker.export
			if context == nil || marker.offset != 0 || context.length <= 0 || i+context.length > len(prior) {
				return nil, nil, fmt.Errorf("DEBUG_EXPORT_SOURCE: invalid export expansion boundary")
			}
			for n := 0; n < context.length; n++ {
				part := prior[i+n]
				proof := part.debugExport
				if proof == nil || proof.export != context || proof.offset != n ||
					proof.identifier != part.WFWorkflowActionIdentifier ||
					proof.parameters == "" || proof.parameters != debugSourceParameters(part) ||
					!debugOwnedInlineAction(prior, i+n) {
					return nil, nil, fmt.Errorf("DEBUG_EXPORT_SOURCE: modified or noncontiguous export expansion")
				}
			}
			last := prior[i+context.length-1]
			resultUUID, _ := last.WFWorkflowActionParameters["UUID"].(string)
			resultName, _ := last.WFWorkflowActionParameters["CustomOutputName"].(string)
			if resultUUID != context.resultUUID {
				return nil, nil, fmt.Errorf("DEBUG_EXPORT_SOURCE: original export result UUID changed")
			}
			options := context.options
			options.sourceEvents = true
			expanded := buildDebugExportMetadataActions(options, resultUUID, resultName)
			start := len(result)
			appendActions(expanded, true, false)
			for n := 0; n < context.length; n++ {
				positions[i+n] = start
			}
			positions[i+context.length-1] = len(result) - 1
			i += context.length - 1
			continue
		}
		if action.debugEvent != nil {
			expanded, rawOffset := debugSourceEventActions(action)
			positions[i] = len(result) + rawOffset
			appendActions(expanded, true, false)
			continue
		}
		appendActions([]ShortcutAction{action}, currentDebugInstrumentation.inlineIndices[i], currentDebugInstrumentation.collectorIdxs[i])
		if action.debugClear {
			appendActions(debugSourceClearActions(), true, false)
		}
	}
	currentDebugInstrumentation.inlineIndices = newInline
	currentDebugInstrumentation.collectorIdxs = newCollector
	currentDebugInstrumentation.inlineUUIDs = newInlineUUIDs
	currentDebugInstrumentation.collectorUUIDs = newCollectorUUIDs
	return result, positions, nil
}

func debugReindexExactActions(prior map[int]bool, positions map[int]int) map[int]bool {
	if positions == nil {
		return prior
	}
	result := make(map[int]bool, len(prior))
	for index, present := range prior {
		result[positions[index]] = present
	}
	return result
}
