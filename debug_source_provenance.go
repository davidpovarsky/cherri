package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"reflect"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/backend"
)

// These fields live only on compiler-owned actions. The native plist contains
// neither this metadata nor a guessed mapping from Apple content classes.
type debugSourceProducer struct {
	identifier string
	outputUUID string
	parameters string
	sourceType backend.DebugSourceType
}

func debugSourceParameters(action ShortcutAction) string {
	params := make(map[string]any, len(action.WFWorkflowActionParameters))
	for key, value := range action.WFWorkflowActionParameters {
		// Assigning the logger's first UUID or renaming an output does not
		// alter its value. Every value-bearing native field is still bound.
		if key != "UUID" && key != "CustomOutputName" {
			params[key] = value
		}
	}
	data, err := json.Marshal(params)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func debugMarkSourceProducer(action *ShortcutAction, sourceType backend.DebugSourceType) {
	if action == nil || action.rawNativeEnvelope != nil || !sourceType.Valid() {
		return
	}
	fingerprint := debugSourceParameters(*action)
	if fingerprint == "" {
		return
	}
	id, _ := action.WFWorkflowActionParameters["UUID"].(string)
	if old := action.debugSource; old != nil && debugBroadSourceType(sourceType) &&
		old.identifier == action.WFWorkflowActionIdentifier && old.parameters == fingerprint &&
		(old.outputUUID == "" || old.outputUUID == id) && old.sourceType.ExactCardinality() >= -1 &&
		(sourceType.Kind == "Unknown" || old.sourceType.Kind == "List") {
		// A broad binding annotation does not erase the stronger checked
		// contract of the same canonical Get Variable producer.
		sourceType = old.sourceType
	}
	if old := action.debugSource; old != nil && old.sourceType != sourceType &&
		old.sourceType.ExactCardinality() >= -1 && sourceType.ExactCardinality() >= -1 {
		// Conflicting analyzed claims never silently become the later type.
		sourceType = backend.DebugSourceType{Kind: "Unknown"}
	}
	action.debugSource = &debugSourceProducer{
		identifier: action.WFWorkflowActionIdentifier, outputUUID: id,
		parameters: fingerprint, sourceType: sourceType,
	}
}

func debugCheckedProducerType(action ShortcutAction) backend.DebugSourceType {
	unknown := backend.DebugSourceType{Kind: "Unknown"}
	p := action.debugSource
	id, _ := action.WFWorkflowActionParameters["UUID"].(string)
	if p == nil || action.rawNativeEnvelope != nil || p.identifier != action.WFWorkflowActionIdentifier ||
		p.parameters == "" || p.parameters != debugSourceParameters(action) ||
		(p.outputUUID != "" && p.outputUUID != id) || !p.sourceType.Valid() {
		return unknown
	}
	return p.sourceType
}

func debugSourceTypeForOutput(actions []ShortcutAction, outputUUID string) backend.DebugSourceType {
	unknown := backend.DebugSourceType{Kind: "Unknown"}
	if outputUUID == "" {
		return unknown
	}
	found := -1
	for i, action := range actions {
		if id, _ := action.WFWorkflowActionParameters["UUID"].(string); id == outputUUID {
			if found >= 0 {
				return unknown
			}
			found = i
		}
	}
	if found >= 0 {
		sourceType := debugCheckedProducerType(actions[found])
		if proof := actions[found].debugSource; proof != nil && proof.outputUUID == "" &&
			sourceType.Kind != "Unknown" && proof.parameters == debugSourceParameters(actions[found]) {
			bound := *proof
			bound.outputUUID = outputUUID
			actions[found].debugSource = &bound
		}
		return sourceType
	}
	return unknown
}

func (s *CanonicalBackendSession) RecordDebugSourceType(outputUUID string, sourceType backend.DebugSourceType) {
	if outputUUID == "" || !s.DiagnosticsEnabled() {
		return
	}
	if index, isOnly := s.actionWithOutput(outputUUID); isOnly {
		debugMarkSourceProducer(&s.shortcut.WFWorkflowActions[index], sourceType)
		return
	}
	found := -1
	for i, action := range s.shortcut.WFWorkflowActions {
		if id, _ := action.WFWorkflowActionParameters["UUID"].(string); id == outputUUID {
			if found >= 0 {
				return
			}
			found = i
		}
	}
	if found >= 0 {
		debugMarkSourceProducer(&s.shortcut.WFWorkflowActions[found], sourceType)
	}
}

func debugLegacySourceType(valueType tokenType) backend.DebugSourceType {
	switch valueType {
	case Bool:
		return backend.DebugSourceType{Kind: "Bool"}
	case Integer, Float, Expression:
		return backend.DebugSourceType{Kind: "Number"}
	case String, RawString:
		return backend.DebugSourceType{Kind: "Text"}
	case Date:
		return backend.DebugSourceType{Kind: "Date"}
	case Dict:
		return backend.DebugSourceType{Kind: "Dictionary"}
	case Arr:
		// An unparameterized native list declaration does not prove its
		// element layout. It may be admitted only as an actual empty event.
		return backend.DebugSourceType{Kind: "List", Element: "Unknown"}
	}
	return backend.DebugSourceType{Kind: "Unknown"}
}

func debugMarkLegacyAction(action *ShortcutAction, name string, outputType tokenType, arguments []actionArgument, prior []ShortcutAction) {
	sourceType := debugLegacySourceType(outputType)
	if name == "list" {
		elements := make([]backend.DebugSourceType, 0, len(arguments))
		for _, argument := range arguments {
			elements = append(elements, debugLegacySourceType(argument.valueType))
		}
		sourceType = backend.DebugFlatListSourceType(elements)
	}
	if name == "getVariable" {
		// Forward an exact immutable producer or the typed CurrentDate
		// builtin. A mutable variable's final parser environment cannot
		// establish its type at this program point or loop iteration.
		sourceType = debugGetVariableSourceType(action.WFWorkflowActionParameters["WFVariable"], prior)
	}
	debugMarkSourceProducer(action, sourceType)
}

func debugSourceShape(sourceType backend.DebugSourceType) string {
	if !sourceType.Valid() {
		return "Unknown"
	}
	if sourceType.Kind == "List" {
		return "List<" + sourceType.Element + ">"
	}
	return sourceType.Kind
}

func debugSourceExportVariable(name string) bool {
	return name == debugSourceEventVariableName || strings.HasPrefix(name, debugSourceEventVariableName+".")
}

// Source provenance must not use debugLogOutputRef's permissive compatibility
// map reader: that reader deliberately projects away native aggrandizements.
func debugExactSourceOutput(raw any) (Value, bool) {
	switch ref := raw.(type) {
	case WFTextTokenAttachment:
		var expected = Value{
			Type: "ActionOutput", OutputUUID: ref.Value.OutputUUID, OutputName: ref.Value.OutputName,
			Aggrandizements: ref.Value.Aggrandizements,
		}
		// A source proof belongs to the complete immutable reference, not a
		// projection that silently drops payload or mutable-variable fields.
		return ref.Value, ref.WFSerializationType == "WFTextTokenAttachment" &&
			ref.Value.OutputUUID != "" && len(ref.Value.Aggrandizements) == 0 &&
			reflect.DeepEqual(ref.Value, expected)
	case *WFTextTokenAttachment:
		if ref != nil {
			return debugExactSourceOutput(*ref)
		}
	case map[string]any:
		if len(ref) != 2 || ref["WFSerializationType"] != "WFTextTokenAttachment" {
			break
		}
		value, ok := ref["Value"].(map[string]any)
		if !ok || value["Type"] != "ActionOutput" {
			break
		}
		for key, field := range value {
			if key != "Type" && key != "OutputUUID" && key != "OutputName" {
				return Value{}, false
			}
			if _, text := field.(string); !text {
				return Value{}, false
			}
		}
		id, _ := value["OutputUUID"].(string)
		name, _ := value["OutputName"].(string)
		return Value{Type: "ActionOutput", OutputUUID: id, OutputName: name}, id != ""
	}
	return Value{}, false
}

// CurrentDate already has a Date source contract in the builtin registry.
// Require its complete untransformed reference; a native property, coercion,
// mutable variable or lookalike payload must not inherit that contract.
func debugExactCurrentDateSource(raw any) bool {
	var expected = WFTextTokenAttachment{
		WFSerializationType: "WFTextTokenAttachment",
		Value:               Value{Type: "CurrentDate"},
	}
	switch ref := raw.(type) {
	case WFTextTokenAttachment:
		return reflect.DeepEqual(ref, expected)
	case *WFTextTokenAttachment:
		return ref != nil && reflect.DeepEqual(*ref, expected)
	case map[string]any:
		return reflect.DeepEqual(ref, debugCurrentDateRef())
	}
	return false
}

func debugGetVariableSourceType(raw any, prior []ShortcutAction) backend.DebugSourceType {
	if debugExactCurrentDateSource(raw) {
		return debugLegacySourceType(globals["CurrentDate"].valueType)
	}
	if ref, okay := debugExactSourceOutput(raw); okay {
		return debugSourceTypeForOutput(prior, ref.OutputUUID)
	}
	return backend.DebugSourceType{Kind: "Unknown"}
}

func debugBroadSourceType(sourceType backend.DebugSourceType) bool {
	return sourceType.Kind == "Unknown" || (sourceType.Kind == "List" && sourceType.Element == "Unknown")
}

func debugMarkCanonicalProducer(action *ShortcutAction, canonicalName string, sourceType backend.DebugSourceType, prior []ShortcutAction) {
	if canonicalName == "getVariable" && debugBroadSourceType(sourceType) {
		var original = debugGetVariableSourceType(action.WFWorkflowActionParameters["WFVariable"], prior)
		if original.ExactCardinality() >= -1 && (sourceType.Kind == "Unknown" || original.Kind == "List") {
			sourceType = original
		}
	}
	debugMarkSourceProducer(action, sourceType)
}

// debugLegacyScopedSnapshotType carries the result of the existing measure
// snapshot. An exact immutable ActionOutput forwards its original proof. The
// only mutable reference admitted here is the compiler's private result array,
// immediately after a direct, parsed literal result created that array. No
// parser environment, native item class, or arbitrary mutable value is read.
func debugLegacyScopedSnapshotType(block *legacyScopedBlock, value WFTextTokenAttachment, prior []ShortcutAction) backend.DebugSourceType {
	unknown := backend.DebugSourceType{Kind: "Unknown"}
	if debugExactCurrentDateSource(value) {
		return debugLegacySourceType(globals["CurrentDate"].valueType)
	}
	if ref, okay := debugExactSourceOutput(value); okay {
		exact := WFTextTokenAttachment{WFSerializationType: "WFTextTokenAttachment",
			Value: Value{Type: "ActionOutput", OutputUUID: ref.OutputUUID, OutputName: ref.OutputName}}
		if !reflect.DeepEqual(value, exact) {
			return unknown
		}
		return debugSourceTypeForOutput(prior, ref.OutputUUID)
	}
	if block == nil || block.paginate || block.cache != nil ||
		!strings.HasPrefix(block.prefix, "__cherri_block_") ||
		block.resultType != Arr || block.result.valueType != Arr ||
		!reflect.DeepEqual(value, debugLogValueRef(block.prefix+"_result")) {
		return unknown
	}
	// collectArray has already validated this authored JSON and returns
	// []interface{} with float64 numbers. These are source literal values,
	// not decoded native parameters; unsupported layouts stay unqualified.
	items, okay := block.result.value.([]interface{})
	if !okay {
		return unknown
	}
	elements := make([]backend.DebugSourceType, 0, len(items))
	for _, item := range items {
		switch item := item.(type) {
		case float64:
			if math.IsNaN(item) || math.IsInf(item, 0) {
				return backend.DebugSourceType{Kind: "UnsupportedList"}
			}
			elements = append(elements, backend.DebugSourceType{Kind: "Number"})
		case string:
			elements = append(elements, backend.DebugSourceType{Kind: "Text"})
		default:
			// The existing Legacy array carrier does not admit Bool, null,
			// nested arrays, or records as this qualified flat-list value.
			return backend.DebugSourceType{Kind: "UnsupportedList"}
		}
	}
	return backend.DebugFlatListSourceType(elements)
}
