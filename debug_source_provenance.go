package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
		// Only an exact immutable producer reference may carry a source
		// claim here. A mutable variable's final parser environment is not
		// evidence of the type at this program point or loop iteration.
		if ref, ok := debugExactSourceOutput(action.WFWorkflowActionParameters["WFVariable"]); ok &&
			ref.Type == "ActionOutput" && len(ref.Aggrandizements) == 0 {
			sourceType = debugSourceTypeForOutput(prior, ref.OutputUUID)
		} else {
			sourceType = backend.DebugSourceType{Kind: "Unknown"}
		}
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
		return ref.Value, ref.WFSerializationType == "WFTextTokenAttachment" &&
			ref.Value.Type == "ActionOutput" && ref.Value.OutputUUID != "" && len(ref.Value.Aggrandizements) == 0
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
		for key := range value {
			if key != "Type" && key != "OutputUUID" && key != "OutputName" {
				return Value{}, false
			}
		}
		id, _ := value["OutputUUID"].(string)
		name, _ := value["OutputName"].(string)
		return Value{Type: "ActionOutput", OutputUUID: id, OutputName: name}, id != ""
	}
	return Value{}, false
}

func debugBroadSourceType(sourceType backend.DebugSourceType) bool {
	return sourceType.Kind == "Unknown" || (sourceType.Kind == "List" && sourceType.Element == "Unknown")
}

func debugMarkCanonicalProducer(action *ShortcutAction, canonicalName string, sourceType backend.DebugSourceType, prior []ShortcutAction) {
	if canonicalName == "getVariable" && debugBroadSourceType(sourceType) {
		if ref, ok := debugExactSourceOutput(action.WFWorkflowActionParameters["WFVariable"]); ok {
			original := debugSourceTypeForOutput(prior, ref.OutputUUID)
			if original.ExactCardinality() >= -1 && (sourceType.Kind == "Unknown" || original.Kind == "List") {
				sourceType = original
			}
		}
	}
	debugMarkSourceProducer(action, sourceType)
}
