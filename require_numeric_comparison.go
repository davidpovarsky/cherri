package main

import (
	"reflect"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/ir"
)

const requireNumberStaticKey = "__CherriRequireNumberSource"
const requireNumberOpaqueInputKey = "__CherriRequireNumberOpaque"

// This is compiler-only proof of a require result, not a native content-class
// guess. Bind the whole guard/snapshot expansion so a changed or removed guard
// cannot turn opaque input into a Number merely by retaining the final alias.
type requireNumberProof struct {
	actions    []requireNumberActionProof
	sources    []requireNumberActionProof
	sourceUUID string
}

type requireNumberActionProof struct {
	index         int
	checkedNumber bool
	requireResult bool
	identifier    string
	parameters    string
	outputUUID    string
}

func requireNumberIncompatibleSource(name string) bool {
	name = strings.TrimSuffix(name, "?")
	switch name {
	case "Bool", "Boolean", "Text", "String", "Dict", "Dictionary", "Record",
		"Arr", "List", "File", "Image", "URL", "Date", "Contact", "CalendarEvent":
		return true
	}
	return strings.HasPrefix(name, "List<") || strings.HasPrefix(name, "Map<")
}

func markRequireNumberResult(actions []ShortcutAction, params map[string]any, prior []ShortcutAction) {
	if len(actions) == 0 {
		return
	}
	raw := params["WFInput"]
	if opaque, _ := params[requireNumberOpaqueInputKey].(bool); opaque || requireNumberCapturedOpaque(raw, prior) {
		actions[len(actions)-1].requireNumberOpaque = true
		return
	}
	literal := false
	switch raw.(type) {
	case int, int64, uint64, float64, float32:
		literal = true
	case nil, bool, string, WFTextTokenString, WFDictionaryFieldValue, []any, WFArrayValue:
		return
	}
	staticSource, _ := params[requireNumberStaticKey].(string)
	if requireNumberIncompatibleSource(staticSource) || requireNumberIncompatibleSource(requireNumberCapturedSource(raw, prior)) {
		return
	}

	sourceUUID := ""
	if ref, exact := debugExactSourceOutput(raw); exact {
		sourceType := debugSourceTypeForOutput(prior, ref.OutputUUID)
		if requireNumberIncompatibleSource(sourceType.Kind) {
			return
		}
		if sourceType.Kind == "Number" {
			sourceUUID = ref.OutputUUID
		}
	}
	kind, _ := params["WFRequireType"].(string)
	numberGuard := strings.EqualFold(strings.TrimSpace(kind), "number")
	staticNumber := staticSource == "Number"
	if !literal && !numberGuard && !staticNumber && sourceUUID == "" {
		return
	}
	// A complete successful runtime Number guard proves the returned kind.
	// Unguarded Any/Unknown, or a late mutable parser environment, does not.
	if numberGuard {
		sourceUUID = ""
	}
	last := len(actions) - 1
	if actions[last].WFWorkflowActionIdentifier != "is.workflow.actions.getvariable" {
		return
	}
	proof := &requireNumberProof{sourceUUID: sourceUUID}
	if !literal && !numberGuard {
		var okay bool
		proof.sources, okay = requireNumberStaticSources(raw, prior, staticNumber)
		if !okay {
			return
		}
	}
	for _, action := range actions {
		fingerprint := debugSourceParameters(action)
		if action.rawNativeEnvelope != nil || fingerprint == "" {
			return
		}
		id, _ := action.WFWorkflowActionParameters["UUID"].(string)
		proof.actions = append(proof.actions, requireNumberActionProof{
			identifier: action.WFWorkflowActionIdentifier,
			parameters: fingerprint,
			outputUUID: id,
		})
	}
	actions[last].requireNumber = proof
}

func requireNumberResultProved(actions []ShortcutAction, index int, counts map[string]int, exact map[int]bool, outputs map[string]bool) bool {
	proof := actions[index].requireNumber
	if proof == nil || len(proof.actions) == 0 || len(proof.actions) > index+1 {
		return false
	}
	start := index + 1 - len(proof.actions)
	for offset, original := range proof.actions {
		current := actions[start+offset]
		if _, opaque := exact[start+offset]; opaque {
			return false
		}
		id, _ := current.WFWorkflowActionParameters["UUID"].(string)
		if current.rawNativeEnvelope != nil || current.requireNumberOpaque || current.WFWorkflowActionIdentifier != original.identifier ||
			debugSourceParameters(current) != original.parameters ||
			(original.outputUUID != "" && id != original.outputUUID) ||
			(id != "" && counts[strings.ToUpper(id)] != 1) {
			return false
		}
	}
	for _, original := range proof.sources {
		if original.index < 0 || original.index >= start {
			return false
		}
		current := actions[original.index]
		if _, opaque := exact[original.index]; opaque {
			return false
		}
		id, _ := current.WFWorkflowActionParameters["UUID"].(string)
		if current.rawNativeEnvelope != nil || current.requireNumberOpaque ||
			current.WFWorkflowActionIdentifier != original.identifier ||
			debugSourceParameters(current) != original.parameters || id != original.outputUUID ||
			(id != "" && counts[strings.ToUpper(id)] != 1) ||
			(original.checkedNumber && debugCheckedProducerType(current).Kind != "Number") ||
			(original.requireResult && current.requireNumber == nil) ||
			(current.requireNumber != nil && !outputs[id]) {
			return false
		}
	}
	return proof.sourceUUID == "" || (counts[strings.ToUpper(proof.sourceUUID)] == 1 &&
		debugSourceTypeForOutput(actions[:start], proof.sourceUUID).Kind == "Number")
}

type requireNumberReference struct {
	kind string
	name string
}

// Admit only complete, untransformed native references. In particular, a
// property, an explicit coercion, or an arbitrary token-shaped object cannot
// inherit the producer's proof.
func requireNumberReferenceValue(raw any) (requireNumberReference, bool) {
	switch ref := raw.(type) {
	case WFTextTokenAttachment:
		if ref.WFSerializationType != "WFTextTokenAttachment" {
			return requireNumberReference{}, false
		}
		body := ref.Value
		switch body.Type {
		case "ActionOutput":
			expected := Value{Type: body.Type, OutputUUID: body.OutputUUID, OutputName: body.OutputName}
			return requireNumberReference{body.Type, body.OutputUUID}, body.OutputUUID != "" && reflect.DeepEqual(body, expected)
		case "Variable":
			expected := Value{Type: body.Type, VariableName: body.VariableName}
			return requireNumberReference{body.Type, body.VariableName}, body.VariableName != "" && reflect.DeepEqual(body, expected)
		}
	case *WFTextTokenAttachment:
		if ref != nil {
			return requireNumberReferenceValue(*ref)
		}
	case map[string]any:
		if len(ref) != 2 || ref["WFSerializationType"] != "WFTextTokenAttachment" {
			break
		}
		body, okay := ref["Value"].(map[string]any)
		if !okay {
			break
		}
		kind, _ := body["Type"].(string)
		key := "OutputUUID"
		if kind == "Variable" {
			key = "VariableName"
		} else if kind != "ActionOutput" {
			break
		}
		name, okay := body[key].(string)
		if !okay || name == "" {
			break
		}
		for field, value := range body {
			if field != "Type" && field != key && !(kind == "ActionOutput" && field == "OutputName") {
				return requireNumberReference{}, false
			}
			if _, text := value.(string); !text {
				return requireNumberReference{}, false
			}
		}
		return requireNumberReference{kind, name}, true
	}
	return requireNumberReference{}, false
}

func requireNumberReferenceProved(raw any, outputs, variables map[string]bool) bool {
	ref, okay := requireNumberReferenceValue(raw)
	if !okay {
		return false
	}
	if ref.kind == "ActionOutput" {
		return outputs[ref.name]
	}
	return variables[ref.name]
}

func requireNumberCoerceReference(raw any) any {
	aggrandizement := Aggrandizement{
		Type: "WFCoercionVariableAggrandizement", CoercionItemClass: "WFNumberContentItem",
	}
	switch ref := raw.(type) {
	case WFTextTokenAttachment:
		ref.Value.Aggrandizements = []Aggrandizement{aggrandizement}
		return ref
	case *WFTextTokenAttachment:
		copy := requireNumberCoerceReference(*ref).(WFTextTokenAttachment)
		return &copy
	case map[string]any:
		copy := make(map[string]any, len(ref))
		for key, value := range ref {
			copy[key] = value
		}
		body := make(map[string]any, len(ref["Value"].(map[string]any))+1)
		for key, value := range ref["Value"].(map[string]any) {
			body[key] = value
		}
		body["Aggrandizements"] = []any{map[string]any{
			"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFNumberContentItem",
		}}
		copy["Value"] = body
		return copy
	}
	return raw
}

func requireNumberCoerceInput(raw any, outputs, variables map[string]bool) (any, bool) {
	switch input := raw.(type) {
	case WFInputVariable:
		if input.Type == "Variable" && requireNumberReferenceProved(input.Variable, outputs, variables) {
			input.Variable = requireNumberCoerceReference(input.Variable).(WFTextTokenAttachment)
			return input, true
		}
	case map[string]any:
		if len(input) == 2 && input["Type"] == "Variable" &&
			requireNumberReferenceProved(input["Variable"], outputs, variables) {
			return map[string]any{"Type": input["Type"], "Variable": requireNumberCoerceReference(input["Variable"])}, true
		}
	}
	return raw, false
}

// Visit only canonical conditional carriers, never arbitrary comparison data.
func requireNumberCoerceCondition(raw any, outputs, variables map[string]bool) (any, bool) {
	switch value := raw.(type) {
	case map[string]any:
		var copy map[string]any
		replace := func(key string, replacement any) {
			if copy == nil {
				copy = make(map[string]any, len(value))
				for k, v := range value {
					copy[k] = v
				}
			}
			copy[key] = replacement
		}
		if _, condition := requireNumberInteger(value["WFCondition"]); condition &&
			value["WFNumberValue"] != nil && value["WFConditionalActionString"] == nil &&
			value["WFDate"] == nil && value["WFAnotherDate"] == nil &&
			value["WFDuration"] == nil && value["WFEnumeration"] == nil {
			if input, changed := requireNumberCoerceInput(value["WFInput"], outputs, variables); changed {
				replace("WFInput", input)
			}
		}
		for _, key := range []string{"WFConditions", "Value", "WFActionParameterFilterTemplates"} {
			if child, found := value[key]; found {
				if changed, okay := requireNumberCoerceCondition(child, outputs, variables); okay {
					replace(key, changed)
				}
			}
		}
		if copy != nil {
			return copy, true
		}
	case []any:
		var copy []any
		for index, child := range value {
			if changed, okay := requireNumberCoerceCondition(child, outputs, variables); okay {
				if copy == nil {
					copy = append([]any(nil), value...)
				}
				copy[index] = changed
			}
		}
		if copy != nil {
			return copy, true
		}
	case WFContentPredicateTableTemplate:
		if changed, okay := requireNumberCoerceCondition(value.Value, outputs, variables); okay {
			value.Value = changed.(WFConditionValue)
			return value, true
		}
	case WFConditionValue:
		var copy []WFConditionParam
		for index, item := range value.WFActionParameterFilterTemplates {
			if changed, okay := requireNumberCoerceCondition(item, outputs, variables); okay {
				if copy == nil {
					copy = append([]WFConditionParam(nil), value.WFActionParameterFilterTemplates...)
				}
				copy[index] = changed.(WFConditionParam)
			}
		}
		if copy != nil {
			value.WFActionParameterFilterTemplates = copy
			return value, true
		}
	case WFConditionParam:
		if value.WFNumberValue != nil && value.WFConditionalActionString == nil &&
			value.WFDate == nil && value.WFAnotherDate == nil && value.WFDuration == nil && value.WFEnumeration == nil {
			if changed, okay := requireNumberCoerceInput(value.WFInput, outputs, variables); okay {
				value.WFInput = changed.(WFInputVariable)
				return value, true
			}
		}
	}
	return raw, false
}

func requireNumberInteger(raw any) (int, bool) {
	switch value := raw.(type) {
	case int:
		return value, true
	case int64:
		return int(value), int64(int(value)) == value
	case uint64:
		return int(value), value <= uint64(^uint(0)>>1)
	case float64:
		return int(value), float64(int(value)) == value
	}
	return 0, false
}

func requireNumberControlAction(identifier string) bool {
	switch identifier {
	case "is.workflow.actions.conditional", "is.workflow.actions.choosefrommenu",
		"is.workflow.actions.repeat.count", "is.workflow.actions.repeat.each":
		return true
	}
	return false
}

func requireNumberWrittenVariable(action ShortcutAction) string {
	switch action.WFWorkflowActionIdentifier {
	case "is.workflow.actions.setvariable", "is.workflow.actions.appendvariable":
		name, _ := action.WFWorkflowActionParameters["WFVariableName"].(string)
		return name
	}
	return ""
}

// The body may run again before a later linear write is seen. Invalidate every
// variable it can write before processing its first iteration.
func requireNumberInvalidateLoop(actions []ShortcutAction, start int, variables map[string]bool) {
	group, _ := actions[start].WFWorkflowActionParameters["GroupingIdentifier"].(string)
	for index := start + 1; index < len(actions); index++ {
		action := actions[index]
		if name := requireNumberWrittenVariable(action); name != "" {
			variables[name] = false
		}
		mode, okay := requireNumberInteger(action.WFWorkflowActionParameters["WFControlFlowMode"])
		if group != "" && action.WFWorkflowActionIdentifier == actions[start].WFWorkflowActionIdentifier &&
			action.WFWorkflowActionParameters["GroupingIdentifier"] == group && okay && mode == 2 {
			return
		}
	}
	for name := range variables {
		variables[name] = false
	}
}

// Both frontends call this before debug-event insertion/reindexing. It changes
// only a proved require result's numeric comparison carrier. Number actions,
// guard actions, output bindings, names, UUIDs and action positions stay intact.
func finalizeRequireNumberComparisons(actions []ShortcutAction, exact map[int]bool) {
	counts := map[string]int{}
	for _, action := range actions {
		if id, _ := action.WFWorkflowActionParameters["UUID"].(string); id != "" {
			counts[strings.ToUpper(id)]++
		}
	}
	outputs := map[string]bool{}
	variables := map[string]bool{}
	type frame struct {
		id      string
		outputs []string
	}
	var groups []frame
	invalidateOutputs := func(group *frame) {
		for _, id := range group.outputs {
			outputs[id] = false
		}
		group.outputs = nil
	}
	for index := range actions {
		action := &actions[index]
		params := action.WFWorkflowActionParameters
		identifier := action.WFWorkflowActionIdentifier
		_, opaque := exact[index]
		opaque = opaque || action.rawNativeEnvelope != nil || action.requireNumberOpaque
		mode, hasMode := requireNumberInteger(params["WFControlFlowMode"])
		control := requireNumberControlAction(identifier)
		if control && hasMode && mode == 0 &&
			(identifier == "is.workflow.actions.repeat.count" || identifier == "is.workflow.actions.repeat.each") {
			requireNumberInvalidateLoop(actions, index, variables)
		}
		if !opaque && identifier == "is.workflow.actions.conditional" && hasMode && mode == 0 {
			if changed, okay := requireNumberCoerceCondition(params, outputs, variables); okay {
				action.WFWorkflowActionParameters = changed.(map[string]any)
				params = action.WFWorkflowActionParameters
			}
		}
		if id, _ := params["UUID"].(string); id != "" {
			proved := false
			if !opaque && counts[strings.ToUpper(id)] == 1 {
				proved = requireNumberResultProved(actions, index, counts, exact, outputs)
				if !proved && action.requireNumber == nil && identifier == "is.workflow.actions.getvariable" {
					proved = requireNumberReferenceProved(params["WFVariable"], outputs, variables)
				}
			}
			outputs[id] = proved
			if len(groups) > 0 {
				group := &groups[len(groups)-1]
				group.outputs = append(group.outputs, id)
			}
		}
		if name := requireNumberWrittenVariable(*action); name != "" {
			variables[name] = !opaque && len(groups) == 0 && identifier == "is.workflow.actions.setvariable" &&
				requireNumberReferenceProved(params["WFInput"], outputs, variables)
		}
		if control && hasMode {
			group, _ := params["GroupingIdentifier"].(string)
			switch mode {
			case 0:
				groups = append(groups, frame{id: group})
			case 1:
				if len(groups) > 0 && groups[len(groups)-1].id == group {
					invalidateOutputs(&groups[len(groups)-1])
				}
			case 2:
				if len(groups) > 0 && groups[len(groups)-1].id == group {
					invalidateOutputs(&groups[len(groups)-1])
					groups = groups[:len(groups)-1]
				} else {
					// Malformed/opaque control flow cannot establish a mutable proof.
					for name := range variables {
						variables[name] = false
					}
				}
			}
		}
	}
}

// Preserve explicit native.ref intent before the native encoder removes its
// compiler-only flag. The entire authored carrier stays outside this pass.
func requireNumberExplicitReference(raw any) bool {
	switch value := raw.(type) {
	case *ir.AttachmentToken:
		return value != nil && value.ExplicitNative
	case *backend.Reference:
		return value != nil && value.ExplicitNative
	case backend.SemanticValue:
		if requireNumberExplicitReference(value.Ref) || requireNumberExplicitReference(value.RawNativeVal) {
			return true
		}
		for _, segment := range value.Segments {
			if requireNumberExplicitReference(segment.Reference) || requireNumberExplicitReference(segment.Value) {
				return true
			}
		}
		for _, item := range value.ListVal {
			if requireNumberExplicitReference(item) {
				return true
			}
		}
		for _, item := range value.DictVal {
			if requireNumberExplicitReference(item.Value) {
				return true
			}
		}
	case []backend.CallArgument:
		for _, argument := range value {
			if requireNumberExplicitReference(argument.Value) {
				return true
			}
		}
	case map[string]any:
		for _, child := range value {
			if requireNumberExplicitReference(child) {
				return true
			}
		}
	case []any:
		for _, child := range value {
			if requireNumberExplicitReference(child) {
				return true
			}
		}
	case []map[string]any:
		for _, child := range value {
			if requireNumberExplicitReference(child) {
				return true
			}
		}
	}
	return false
}

func requireNumberLegacyTokenExplicit(raw any) bool {
	switch value := raw.(type) {
	case varValue:
		if value.descriptor != nil {
			return true
		}
		// Legacy rawRef constants are descriptor aliases without an emitted
		// declaration token. Only that immutable descriptor is consulted; a
		// mutable symbol or its later parser type cannot supply provenance.
		name, _ := value.value.(string)
		alias, found := variables[name]
		return found && alias.constant && alias.descriptor != nil
	case action:
		for _, arg := range value.args {
			if requireNumberLegacyTokenExplicit(arg.value) {
				return true
			}
		}
	}
	return false
}

func requireNumberCapturedSource(raw any, prior []ShortcutAction) string {
	ref, exact := requireNumberReferenceValue(raw)
	if !exact {
		return "Unknown"
	}
	if ref.kind == "ActionOutput" {
		return debugSourceTypeForOutput(prior, ref.name).Kind
	}
	if writer := requireNumberLastWrite(prior, ref.name); writer >= 0 {
		return requireNumberCapturedSource(prior[writer].WFWorkflowActionParameters["WFInput"], prior[:writer])
	}
	return "Unknown"
}

// Bind a V2 type witness to its actual compiler-owned producer/snapshot chain.
// Missing optional diagnostic metadata is allowed only on an internal producer;
// explicit Unknown metadata and exact/raw/native references stay unproved.
func requireNumberStaticSources(raw any, prior []ShortcutAction, staticNumber bool) ([]requireNumberActionProof, bool) {
	ref, exact := requireNumberReferenceValue(raw)
	if !exact {
		return nil, false
	}
	index := -1
	if ref.kind == "Variable" {
		index = requireNumberLastWrite(prior, ref.name)
	} else {
		for i, action := range prior {
			if action.WFWorkflowActionParameters["UUID"] == ref.name {
				if index >= 0 {
					return nil, false
				}
				index = i
			}
		}
	}
	if index < 0 {
		return nil, false
	}
	action := prior[index]
	if action.rawNativeEnvelope != nil || action.requireNumberOpaque {
		return nil, false
	}
	var sources []requireNumberActionProof
	checkedNumber := false
	if action.requireNumber == nil {
		var input any
		switch action.WFWorkflowActionIdentifier {
		case "is.workflow.actions.setvariable":
			input = action.WFWorkflowActionParameters["WFInput"]
			if input == nil {
				return nil, false
			}
		case "is.workflow.actions.getvariable":
			input = action.WFWorkflowActionParameters["WFVariable"]
			if input == nil {
				return nil, false
			}
		default:
			if action.debugSource != nil {
				if debugCheckedProducerType(action).Kind != "Number" {
					return nil, false
				}
				checkedNumber = true
			} else if !staticNumber || !action.requireNumberSourceOwned {
				return nil, false
			}
		}
		if input != nil {
			var okay bool
			sources, okay = requireNumberStaticSources(input, prior[:index], staticNumber)
			if !okay {
				return nil, false
			}
		}
	}
	fingerprint := debugSourceParameters(action)
	if fingerprint == "" {
		return nil, false
	}
	id, _ := action.WFWorkflowActionParameters["UUID"].(string)
	sources = append(sources, requireNumberActionProof{
		index: index, identifier: action.WFWorkflowActionIdentifier,
		parameters: fingerprint, outputUUID: id, checkedNumber: checkedNumber,
		requireResult: action.requireNumber != nil,
	})
	return sources, true
}

func requireNumberLastWrite(prior []ShortcutAction, name string) int {
	writer, depth := -1, 0
	for index, action := range prior {
		mode, hasMode := requireNumberInteger(action.WFWorkflowActionParameters["WFControlFlowMode"])
		if requireNumberControlAction(action.WFWorkflowActionIdentifier) && hasMode && mode == 0 {
			depth++
		}
		if requireNumberWrittenVariable(action) == name {
			writer = -1
			if depth == 0 && action.WFWorkflowActionIdentifier == "is.workflow.actions.setvariable" &&
				action.rawNativeEnvelope == nil && !action.requireNumberOpaque {
				writer = index
			}
		}
		if requireNumberControlAction(action.WFWorkflowActionIdentifier) && hasMode && mode == 2 && depth > 0 {
			depth--
		}
	}
	return writer
}

func requireNumberCapturedOpaque(raw any, prior []ShortcutAction) bool {
	ref, exact := requireNumberReferenceValue(raw)
	if !exact {
		return false
	}
	if ref.kind == "Variable" {
		opaque, depth := false, 0
		for index, action := range prior {
			mode, hasMode := requireNumberInteger(action.WFWorkflowActionParameters["WFControlFlowMode"])
			if requireNumberControlAction(action.WFWorkflowActionIdentifier) && hasMode && mode == 0 {
				depth++
			}
			if requireNumberWrittenVariable(action) == ref.name {
				written := action.requireNumberOpaque || action.rawNativeEnvelope != nil ||
					requireNumberCapturedOpaque(action.WFWorkflowActionParameters["WFInput"], prior[:index])
				if depth == 0 && action.WFWorkflowActionIdentifier == "is.workflow.actions.setvariable" {
					opaque = written
				} else {
					opaque = opaque || written
				}
			}
			if requireNumberControlAction(action.WFWorkflowActionIdentifier) && hasMode && mode == 2 && depth > 0 {
				depth--
			}
		}
		return opaque
	}
	found := -1
	for index, action := range prior {
		if action.WFWorkflowActionParameters["UUID"] == ref.name {
			if found >= 0 {
				return true
			}
			found = index
		}
	}
	if found < 0 {
		return false
	}
	action := prior[found]
	if action.rawNativeEnvelope != nil || action.requireNumberOpaque {
		return true
	}
	if action.WFWorkflowActionIdentifier == "is.workflow.actions.getvariable" {
		return requireNumberCapturedOpaque(action.WFWorkflowActionParameters["WFVariable"], prior[:found])
	}
	return false
}
