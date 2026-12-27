/*
 * Copyright (c) Cherri
 */

package main

import (
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"

	"github.com/electrikmilk/args-parser"
	"github.com/electrikmilk/cherri/internal/language/types"

	"github.com/electrikmilk/cherri/internal/language/backend"
)

// BuildWorkflowHeader creates an authoritative default Shortcut struct
// initialized with current client version and standard defaults.
func BuildWorkflowHeader() Shortcut {
	return Shortcut{
		WFWorkflowIcon: ShortcutIcon{
			WFWorkflowIconGlyphNumber: iconGlyph,
			WFWorkflowIconStartColor:  iconColor,
		},
		WFWorkflowClientVersion:              clientVersion,
		WFWorkflowHasShortcutInputVariables:  false,
		WFWorkflowMinimumClientVersion:       900,
		WFWorkflowMinimumClientVersionString: "900",
		WFWorkflowActions:                    make([]ShortcutAction, 0),
	}
}

func generateShortcut() {
	generateShortcutWithProfile(BuildProfileDebug)
}

func generateShortcutWithProfile(profile BuildProfile) {
	var selected, profileErr = normalizeBuildProfile(profile)
	if profileErr != nil {
		exit(profileErr.Error())
		return
	}
	var previousProfile = legacyActiveBuildProfile
	legacyActiveBuildProfile = selected
	defer func() { legacyActiveBuildProfile = previousProfile }()
	if args.Using("debug") {
		fmt.Print("Generating Shortcut data...")
	}

	shortcut = BuildWorkflowHeader()
	shortcut.WFWorkflowHasShortcutInputVariables = hasShortcutInputVariables
	if len(definedQuickActions) > 0 {
		shortcut.WFQuickActionSurfaces = definedQuickActions
	}
	if len(noInput) > 0 {
		shortcut.WFWorkflowNoInputBehavior = noInput
	}
	if len(automationTriggers) > 0 {
		shortcut.WFWorkflowTriggers = automationTriggers
	}

	waitFor(
		func() {
			shortcut.WFWorkflowTypes = generateWorkflowTypes(definedWorkflowTypes)
		},
		func() {
			shortcut.WFWorkflowInputContentItemClasses = generateInputContentItems()
		},
		func() {
			shortcut.WFWorkflowOutputContentItemClasses = generateOutputContentItems()
		},
	)

	generateActions()
	if err := validateReleaseMacroReferences(shortcut.WFWorkflowActions, selected); err != nil {
		exit(err.Error())
	}

	// Must run after generateActions(): question.actionIndex is only populated
	// once each action referencing it has actually been generated.
	shortcut.WFWorkflowImportQuestions = generateImportQuestions()
	if shortcut.WFWorkflowImportQuestions == nil {
		shortcut.WFWorkflowImportQuestions = []WFQuestion{}
	}
	finalizeRequireNumberComparisons(shortcut.WFWorkflowActions, exactActionParamsPresence)
	withEvents, positions, sourceEventErr := finalizeDebugSourceEvents(shortcut.WFWorkflowActions)
	if sourceEventErr != nil {
		exit(sourceEventErr.Error())
	}
	scopeDebugLoopVariables(withEvents)
	shortcut.WFWorkflowActions = withEvents
	exactActionParamsPresence = debugReindexExactActions(exactActionParamsPresence, positions)
	// After the debug events, which check their own actions and need the same conversion.
	convertNumericConditions(shortcut.WFWorkflowActions, func(index int) bool {
		if _, exact := exactActionParamsPresence[index]; exact && importedWorkflowHeader != nil {
			return true
		}
		return nativeCondition(shortcut.WFWorkflowActions, exactActionParamsPresence, index)
	})
	if positions != nil {
		for i := range shortcut.WFWorkflowImportQuestions {
			old := shortcut.WFWorkflowImportQuestions[i].ActionIndex
			position, found := positions[old]
			if !found {
				exit("DEBUG_EXPORT_SOURCE: unresolved import-question index")
			}
			shortcut.WFWorkflowImportQuestions[i].ActionIndex = position
		}
	}

	if args.Using("debug") {
		printShortcutGenDebug()
		fmt.Println(ansi("Done.\n", green))
	}

	resetShortcutGen()
}

func resetShortcutGen() {
	tokens = []token{}
	menus = map[string][]varValue{}
	uuids = map[string]string{}
	variables = map[string]varValue{}
	questions = map[string]*question{}
	automationTriggers = []AutomationTrigger{}
	noInput = map[string]any{}
	definedWorkflowTypes = []string{}
	definedQuickActions = []string{}
	inputs = []string{}
	outputs = []string{}
}

func printShortcutGenDebug() {
	fmt.Println(ansi("### SHORTCUT GEN ###", bold) + "\n")

	fmt.Println(ansi("## UUIDS ##", bold))
	fmt.Println(uuids)

	fmt.Print("\n")
}

func generateActions() {
	if uuids == nil {
		uuids = make(map[string]string)
	}
	defer func() { legacyEmissionIndex = 0 }()
	for i, t := range tokens {
		legacyEmissionIndex = i + 1
		switch t.typeof {
		case Variable, AddTo, SubFrom, MultiplyBy, DivideBy:
			makeVariableAction(&t)
		case Comment:
			makeCommentAction(t.value.(string))
		case Action:
			var tokenAction = t.value.(action)
			if tokenAction.selected != nil {
				emitLegacySelectedOperation(tokenAction.selected, &WFActionReference{})
				// Internal branch yields intentionally feed their original control
				// result. An authored discarded cell consumer has a Void boundary.
				if !strings.HasPrefix(tokenAction.ident, "__selected_") && (tokenAction.selected.Output.Cell || types.PrivateValueTransport(tokenAction.selected.Output.Type)) {
					addStdAction("nothing", map[string]any{})
				}
				continue
			}
			if tokenAction.block != nil {
				emitLegacyScopedBlock(tokenAction.block, &WFActionReference{})
				continue
			}
			if actions[tokenAction.ident] == nil {
				exit(fmt.Sprintf("Undefined action '%s'", tokenAction.ident))
			}
			setCurrentAction(tokenAction.ident, actions[tokenAction.ident])
			currentAction.previewSourceOrigin = tokenAction.previewSourceOrigin
			if nativeLegacyDocument != nil {
				currentAction.embeddedAsset = tokenAction.embeddedAsset
			}
			if tokenAction.ident == "rawAction" && len(tokenAction.args) > 0 {
				currentAction.definition.overrideIdentifier = getArgValue(tokenAction.args[0]).(string)
			}
			makeAction(tokenAction.args, &WFActionReference{})
		case Repeat:
			makeRepeatAction(&t)
		case RepeatWithEach:
			makeRepeatEachAction(&t)
		case Menu:
			makeMenuAction(&t)
		case Item:
			makeMenuItemAction(&t)
		case Conditional:
			makeConditionalAction(&t)
		}
	}
}

func makeCommentAction(comment string) {
	if args.Using("comments") {
		addStdAction("comment", map[string]any{
			"WFCommentActionText": comment,
		})
	}
}

func isArrayVariable(ident string) bool {
	visited := make(map[string]bool)
	curr := ident
	for curr != "" && !visited[curr] {
		visited[curr] = true
		v, found := variables[curr]
		if !found {
			return importedSymbolValueTypes[curr] == Arr || importedSymbolAppendVars[curr]
		}
		if v.valueType == Arr || importedSymbolValueTypes[curr] == Arr || importedSymbolAppendVars[curr] {
			return true
		}
		if v.valueType == Action {
			if act, ok := v.value.(action); ok && (act.ident == "list" || (act.def != nil && act.def.outputType == Arr)) {
				return true
			}
			return false
		}
		if v.valueType == Variable {
			if ref, ok := v.value.(varValue); ok {
				if s, ok := ref.value.(string); ok {
					curr = s
					continue
				}
			}
		}
		return false
	}
	return false
}

func makeVariableAction(t *token) {
	start := len(shortcut.WFWorkflowActions)
	if requireNumberLegacyTokenExplicit(t.value) {
		defer func() {
			for index := start; index < len(shortcut.WFWorkflowActions); index++ {
				shortcut.WFWorkflowActions[index].requireNumberOpaque = true
			}
		}()
	}

	var setVariableParams = map[string]any{
		"WFVariableName": resolveLegacyVariableName(t.ident),
	}

	makeVariableInput(t, setVariableParams)

	if t.typeof != Variable {
		if !isArrayVariable(t.ident) {
			addStdAction("setvariable", setVariableParams)
			return
		}

		addStdAction("appendvariable", setVariableParams)
		return
	}

	if v, found := variables[t.ident]; found {
		if v.constant {
			return
		}
	}

	if _, hasInput := setVariableParams["WFInput"]; !hasInput {
		addStdAction("nothing", map[string]any{})
	}
	addStdAction("setvariable", setVariableParams)

	if t.valueType == Arr {
		makeArrayVariable(t)
	}
}

func makeVariableInput(t *token, params map[string]any) {
	var outputName = makeOutputName(t)
	var varUUID string
	if uuids[outputName] == "" {
		varUUID = createUUID(&outputName)
		uuids[outputName] = varUUID
	} else {
		varUUID = uuids[outputName]
	}

	makeVariableValueAction(t, &outputName, &varUUID)
	if t.valueType != Arr && t.value != nil {
		if t.valueType == Variable && (t.typeof == Variable || isArrayVariable(t.ident)) {
			params["WFInput"] = variableValue(t.value.(varValue))
		} else {
			params["WFInput"] = inputValue(outputName, varUUID)
		}

		params["WFSerializationType"] = "WFTextTokenAttachment"
	}
}

func makeVariableValueAction(token *token, customOutputName *string, varUUID *string) {
	var reference = WFActionReference{
		CustomOutputName: *customOutputName,
		UUID:             *varUUID,
	}

	if (token.typeof == AddTo || token.typeof == SubFrom || token.typeof == MultiplyBy || token.typeof == DivideBy) &&
		token.valueType != Arr &&
		!isArrayVariable(token.ident) {
		variableValueModifier(token, &reference)
		return
	}

	// A constant reference owns an immutable snapshot at this declaration.
	// Allocating its UUID without emitting a producer leaves every alias
	// consumer dangling and discards the reference's coercion/property chain.
	if token.typeof == Variable && token.valueType == Variable && variables[token.ident].constant {
		variable := token.value.(varValue)
		if makeLegacyClipboardSnapshot(variable, &reference) {
			return
		}
		var value any = legacyInlineSnapshotAction(actionArgument{valueType: Variable, value: token.value})
		makeVariableValue(&reference, Action, &value)
		return
	}

	makeVariableValue(&reference, token.valueType, &token.value)
}

// Get Variable does not read a native Clipboard attachment. Capture Clipboard
// once through its established parameterless action, then apply any original
// transformations to that immutable producer before binding the alias.
func makeLegacyClipboardSnapshot(variable varValue, reference *WFActionReference) bool {
	identifier, _ := variable.value.(string)
	if variable.descriptor != nil || identifier != "Clipboard" {
		return false
	}
	encoded, okay := variableValue(variable).(WFTextTokenAttachment)
	if !okay || encoded.Value.Type != "Clipboard" {
		parserError("Clipboard binding did not encode as its native attachment.")
		return true
	}
	if len(encoded.Value.Aggrandizements) == 0 {
		addStdAction("getclipboard", attachReferenceToParams(map[string]any{}, reference))
		return true
	}

	salt := "clipboard-snapshot:" + reference.CustomOutputName
	capturedUUID := createUUID(&salt)
	addStdAction("getclipboard", map[string]any{"UUID": capturedUUID})
	encoded.Value.Type = "ActionOutput"
	encoded.Value.OutputUUID = capturedUUID
	addStdAction("getvariable", attachReferenceToParams(map[string]any{
		"WFVariable": encoded,
	}, reference))
	return true
}

func makeVariableValue(reference *WFActionReference, valueType tokenType, value *any) {
	switch valueType {
	case Integer, Float:
		makeIntValue(reference, value)
	case Bool:
		makeBoolValue(reference, value)
	case String:
		makeStringValue(reference, value)
	case RawString:
		makeRawStringValue(reference, value)
	case Expression:
		makeExpressionValue(reference, value)
	case Action:
		var valuePtr = *value
		var action = valuePtr.(action)
		if action.selected != nil {
			emitLegacySelectedOperation(action.selected, reference)
			return
		}
		if action.block != nil {
			emitLegacyScopedBlock(action.block, reference)
			return
		}
		definition := action.def
		if definition == nil {
			definition = actions[action.ident]
		}
		setCurrentAction(action.ident, definition)
		currentAction.previewSourceOrigin = action.previewSourceOrigin
		if nativeLegacyDocument != nil {
			currentAction.embeddedAsset = action.embeddedAsset
		}
		if action.ident == "rawAction" && len(action.args) > 0 {
			if rawIdent, ok := getArgValue(action.args[0]).(string); ok {
				currentAction.definition.overrideIdentifier = rawIdent
			}
		}
		makeAction(action.args, reference)
	case Dict:
		addStdAction("dictionary", attachReferenceToParams(map[string]any{
			"WFItems": makeExplicitDictionaryValue(value),
		}, reference))
	}
	if valueType != Action && valueType != Variable && valueType != Arr && len(shortcut.WFWorkflowActions) > 0 {
		debugMarkSourceProducer(&shortcut.WFWorkflowActions[len(shortcut.WFWorkflowActions)-1], debugLegacySourceType(valueType))
	}
}

func makeIntValue(reference *WFActionReference, value *any) {
	addStdAction("number", attachReferenceToParams(map[string]any{
		"WFNumberActionNumber": *value,
	}, reference))
}

func makeStringValue(reference *WFActionReference, value *any) {
	addStdAction("gettext", attachReferenceToParams(map[string]any{
		"WFTextActionText": attachmentValues(fmt.Sprintf("%s", *value)),
	}, reference))
}

func makeRawStringValue(reference *WFActionReference, value *any) {
	addStdAction("gettext", attachReferenceToParams(map[string]any{
		"WFTextActionText": fmt.Sprintf("%s", *value),
	}, reference))
}

func makeExplicitDictionaryValue(value *any) WFDictionaryFieldValue {
	items := makeDictionary(*value)
	if len(items) > 0 {
		return WFDictionaryFieldValue{
			Value: WFDictionaryFieldValueWrapper{
				WFDictionaryFieldValueItems: items,
			},
			WFSerializationType: "WFDictionaryFieldValue",
		}
	}
	return WFDictionaryFieldValue{
		Value: WFExplicitDictionaryFieldValueWrapper{
			WFDictionaryFieldValueItems: []WFDictionaryFieldValueItem{},
		},
		WFSerializationType: "WFDictionaryFieldValue",
	}
}

func makeBoolValue(reference *WFActionReference, value *any) {
	var boolValue = "0"
	if *value == true {
		boolValue = "1"
	}

	addStdAction("number", attachReferenceToParams(map[string]any{
		"WFNumberActionNumber": boolValue,
	}, reference))
}

func makeExpressionValue(reference *WFActionReference, value *any) {
	var expression = fmt.Sprintf("%s", *value)
	var expressionParts = strings.Split(expression, " ")
	// Parentheses would be split between the two operands.
	if len(expressionParts) == 3 && !strings.ContainsAny(expression, "()") && containsTokens(&expression, Plus, Minus, Multiply, Divide) {
		makeMathValue(reference, expressionParts)
		return
	}

	addStdAction("calculateexpression", attachReferenceToParams(map[string]any{
		"Input": attachmentValues(expression),
	}, reference))
}

func makeMathValue(reference *WFActionReference, expressionParts []string) {
	// makeExpressionValue already identified the three space-delimited parts.
	// Splitting again at the operator would also split a numeric exponent sign
	// or a negative operand (for example, 7 + 1e+06 or -7 - -2).
	var operandOne = strings.Trim(expressionParts[0], " ")
	var operandTwo = strings.Trim(expressionParts[2], " ")
	var operation = expressionParts[1]

	switch operation {
	case "*":
		operation = "×"
	case "/":
		operation = "÷"
	}

	addStdAction("math", attachReferenceToParams(map[string]any{
		"WFMathOperation": operation,
		"WFInput":         attachmentValues(operandOne),
		"WFMathOperand":   attachmentValues(operandTwo),
	}, reference))

	return
}

func makeDictionaryValue(value *any) WFDictionaryFieldValue {
	return WFDictionaryFieldValue{
		Value: WFDictionaryFieldValueWrapper{
			WFDictionaryFieldValueItems: makeDictionary(*value),
		},
		WFSerializationType: "WFDictionaryFieldValue",
	}
}

func variableValueModifier(token *token, reference *WFActionReference) {
	var valueType = token.valueType
	if valueType == Variable {
		valueType = legacyCompoundReferenceType(token.value.(varValue))
	}
	switch valueType {
	case Integer, Float:
		var operation string
		switch token.typeof {
		case AddTo:
			operation = "+"
		case SubFrom:
			operation = "-"
		case MultiplyBy:
			operation = "×"
		case DivideBy:
			operation = "÷"
		}
		addStdAction("math", attachReferenceToParams(map[string]any{
			"WFMathOperand": paramValue(actionArgument{
				valueType: token.valueType,
				value:     token.value,
			}, token.valueType),
			"WFInput": paramValue(actionArgument{
				valueType: Variable,
				value:     varValue{value: token.ident},
			}, token.valueType),
			"WFMathOperation": operation,
		}, reference))
	case String, RawString:
		var varInput string
		if token.valueType == Variable {
			varInput = fmt.Sprintf("{%s}", makeVariableReferenceString(token.value.(varValue)))
		} else {
			varInput = token.value.(string)
			wrapVariableReference(&varInput)
		}

		addStdAction("gettext", attachReferenceToParams(map[string]any{
			"WFTextActionText": paramValue(actionArgument{
				valueType: String,
				value:     fmt.Sprintf("{%s}%s", token.ident, varInput),
			}, token.valueType),
		}, reference))
	}
}

func attachReferenceToParams(params map[string]any, reference *WFActionReference) map[string]any {
	if reference.CustomOutputName != "" {
		params["CustomOutputName"] = reference.CustomOutputName
	}
	if reference.UUID != "" {
		params["UUID"] = reference.UUID
	}
	return params
}

func inputValue(name string, varUUID string) WFTextTokenAttachment {
	var value = Value{}

	if varUUID != "" {
		value.OutputUUID = varUUID
	}

	if variable, found := variables[name]; found {
		if !variable.repeatItem && (variable.constant && variable.valueType != Variable) {
			value.OutputName = resolveLegacyOutputName(name)
			value.Type = "ActionOutput"
		} else {
			value.VariableName = resolveLegacyVariableName(name)
			value.Type = "Variable"
		}
	} else if global, found := globals[name]; found {
		isInputVariable(name)
		value.Type = global.variableType
		if value.Type == "TriggerOutput" {
			value = EncodeReferenceValue(ReferenceDescriptor{Kind: value.Type, TriggerIdentifier: nativeTriggerInputIdentifier(name)})
		}
	} else {
		value.OutputName = resolveLegacyOutputName(name)
		value.Type = "ActionOutput"
	}

	return WFTextTokenAttachment{
		Value:               value,
		WFSerializationType: "WFTextTokenAttachment",
	}
}

// globalDisplayName translates a Cherri global identifier to the spaced
// Shortcuts display name stored in its varValue (e.g. RepeatIndex → "Repeat Index").
// The globals check is required because mutable user variables also store
// variableType "Variable" — the two maps are the only discriminator.
// Returns identifier unchanged for non-globals or globals without a "Variable" type.
func globalDisplayName(identifier string, v varValue) string {
	if _, isGlobal := globals[identifier]; isGlobal && v.variableType == "Variable" {
		if name, ok := v.value.(string); ok {
			return name
		}
	}
	return identifier
}

func variableValue(variable varValue) any {
	return variableValueWithSerialization(variable, "WFTextTokenAttachment")
}

func resolveDescriptorVar(v varValue) ReferenceDescriptor {
	desc := *v.descriptor
	if desc.Kind != "" {
		return desc
	}
	identifier, _ := v.value.(string)
	if global, found := globals[identifier]; found {
		isInputVariable(identifier)
		switch global.variableType {
		case "TriggerOutput":
			desc.Kind = global.variableType
			desc.TriggerIdentifier = nativeTriggerInputIdentifier(identifier)
			return desc
		case "ExtensionInput", "CurrentDate", "Clipboard", "DeviceDetails":
			desc.Kind = global.variableType
			return desc
		case "Ask":
			desc.Kind = "Ask"
			if desc.Prompt == "" && global.prompt != "" {
				desc.Prompt = global.prompt
			}
			return desc
		default:
			desc.Kind = "Variable"
			desc.VariableName = globalDisplayName(identifier, global)
			return desc
		}
	}
	if !importedSymbolIsVariable[identifier] {
		if u, hasU := uuids[identifier]; hasU && u != "" {
			desc.Kind = "ActionOutput"
			desc.OutputUUID = u
			if !desc.ExplicitOutputName && desc.OutputName == "" {
				desc.OutputName = resolveLegacyOutputName(identifier)
			}
			return desc
		}
		if ref, found := variables[identifier]; found && ref.constant {
			desc.Kind = "ActionOutput"
			desc.OutputUUID = uuids[identifier]
			if !desc.ExplicitOutputName && desc.OutputName == "" {
				desc.OutputName = resolveLegacyOutputName(identifier)
			}
			return desc
		}
	}
	desc.Kind = "Variable"
	if desc.VariableName == "" {
		desc.VariableName = resolveLegacyVariableName(identifier)
	}
	return desc
}

func variableValueWithSerialization(variable varValue, serializationType string) any {
	if variable.descriptor != nil {
		return EncodeReferenceAttachment(resolveDescriptorVar(variable), serializationType)
	}

	var identifier, _ = variable.value.(string)
	var variableReference varValue
	var aggrandizements []Aggrandizement
	if global, found := globals[identifier]; found {
		isInputVariable(identifier)
		variable.variableType = global.variableType
		identifier = globalDisplayName(identifier, global)
	} else if v, found := variables[identifier]; found {
		if v.descriptor != nil && variable.getAs == "" && variable.coerce == "" {
			return EncodeReferenceAttachment(resolveDescriptorVar(v), serializationType)
		}
		variableReference = v
		variable.constant = v.constant
		variable.repeatItem = v.repeatItem
	}
	appendCoerce := func() {
		if variable.coerce != "" {
			if contentItem, found := contentItems[variable.coerce]; found {
				aggrandizements = append(aggrandizements, Aggrandizement{
					Type:              "WFCoercionVariableAggrandizement",
					CoercionItemClass: contentItem,
				})
			}
		}
	}
	appendGetAs := func() {
		if variable.getAs == "" {
			return
		}
		isDictProp := false
		if !variable.coerceFirst || variable.coerce == "dictionary" {
			var refValueType = variable.valueType
			var targetVar = variable
			if importedSymbolValueTypes[identifier] == Dict || importedSymbolDictAggr[identifier] || (variable.coerceFirst && variable.coerce == "dictionary") {
				refValueType = Dict
			} else if variable.valueType == Variable && variableReference.valueType != "" {
				refValueType = variableReference.valueType
				targetVar = variableReference
			}
			isDictProp = isDictAggrandizement(refValueType, &targetVar)
		}
		if isDictProp {
			aggrandizements = append(aggrandizements, Aggrandizement{
				Type:          "WFDictionaryValueVariableAggrandizement",
				DictionaryKey: variable.getAs,
			})
		} else {
			aggrandizements = append(aggrandizements, Aggrandizement{
				Type:         "WFPropertyVariableAggrandizement",
				PropertyName: variable.getAs,
			})
		}
	}
	if variable.coerceFirst {
		appendCoerce()
		appendGetAs()
	} else {
		appendGetAs()
		appendCoerce()
	}
	var varType = "Variable"
	if variable.variableType != "" {
		varType = variable.variableType
	}

	var desc ReferenceDescriptor
	desc.Aggrandizements = aggrandizements
	if variable.constant {
		desc.Kind = "ActionOutput"
		desc.OutputName = resolveLegacyOutputName(identifier)
		desc.OutputUUID = uuids[identifier]
	} else {
		desc.Kind = varType
		if varType == "TriggerOutput" {
			desc.TriggerIdentifier = nativeTriggerInputIdentifier(identifier)
		}
		if _, isGlobal := globals[identifier]; isGlobal {
			desc.VariableName = identifier
		} else {
			desc.VariableName = resolveLegacyVariableName(identifier)
		}
		if varType == Ask && variable.prompt != "" {
			desc.Prompt = variable.prompt
		}
	}

	return EncodeReferenceAttachment(desc, serializationType)
}

type inlineVariable struct {
	identifier  string
	col         int
	getAs       string
	coerce      string
	coerceFirst bool
}

type attachmentVariable struct {
	identifier  string
	getAs       string
	coerce      string
	coerceFirst bool
}

var varPositions map[string]Value
var inlineVariables []inlineVariable
var varIndex []attachmentVariable

func attachmentValues(str string) any {
	if !strings.ContainsAny(str, "{}") {
		return str
	}

	varPositions = make(map[string]Value)
	inlineVariables = []inlineVariable{}
	varIndex = []attachmentVariable{}

	var noVarString = collectInlineVariables(&str)
	if len(varIndex) == 0 {
		return str
	}
	makeAttachmentValues()

	return WFTextTokenString{
		Value: WFTextTokenStringValue{
			AttachmentsByRange: varPositions,
			String:             noVarString,
		},
		WFSerializationType: "WFTextTokenString",
	}
}

func appendInlineAggrandizements(aggrs []Aggrandizement, inlineVar inlineVariable, vt tokenType, variable *varValue, strictCoerce bool) []Aggrandizement {
	appendCoerce := func() {
		if inlineVar.coerce == "" {
			return
		}
		if contentItem, found := contentItems[inlineVar.coerce]; found {
			aggrs = append(aggrs, Aggrandizement{
				Type:              "WFCoercionVariableAggrandizement",
				CoercionItemClass: contentItem,
			})
		} else if strictCoerce {
			var list = makeKeyList("Available content item types:", contentItems, inlineVar.coerce)
			parserError(fmt.Sprintf("Invalid content item for type coerce '%s'\n\n%s\n", inlineVar.coerce, list))
		}
	}
	appendGetAs := func() {
		if inlineVar.getAs == "" {
			return
		}
		if inlineVar.coerceFirst && inlineVar.coerce != "dictionary" {
			aggrs = append(aggrs, Aggrandizement{
				Type:         "WFPropertyVariableAggrandizement",
				PropertyName: inlineVar.getAs,
			})
			return
		}
		effVT := vt
		if inlineVar.coerceFirst && inlineVar.coerce == "dictionary" {
			effVT = Dict
		}
		aggrs = append(aggrs, makeAggrandizement(&effVT, variable, inlineVar.getAs))
	}
	if inlineVar.coerceFirst {
		appendCoerce()
		appendGetAs()
	} else {
		appendGetAs()
		appendCoerce()
	}
	return aggrs
}

func makeAttachmentValues() {
	for _, inlineVar := range inlineVariables {
		legacySelectedInterpolationBoundary(inlineVar.identifier)
		var varValue, found = getVariableValue(inlineVar.identifier)
		if !found {
			if !importedSymbolIsVariable[inlineVar.identifier] {
				if u, ok := uuids[inlineVar.identifier]; ok {
					desc := ReferenceDescriptor{
						Kind:       "ActionOutput",
						OutputName: resolveLegacyOutputName(inlineVar.identifier),
						OutputUUID: u,
					}
					vt := importedSymbolValueTypes[inlineVar.identifier]
					if importedSymbolDictAggr[inlineVar.identifier] {
						vt = Dict
					}
					desc.Aggrandizements = appendInlineAggrandizements(desc.Aggrandizements, inlineVar, vt, nil, false)
					varPositions[fmt.Sprintf("{%d, 1}", inlineVar.col)] = EncodeReferenceValue(desc)
					continue
				}
			}
			desc := ReferenceDescriptor{
				Kind:         "Variable",
				VariableName: resolveLegacyVariableName(inlineVar.identifier),
			}
			vt := importedSymbolValueTypes[inlineVar.identifier]
			if importedSymbolDictAggr[inlineVar.identifier] {
				vt = Dict
			}
			desc.Aggrandizements = appendInlineAggrandizements(desc.Aggrandizements, inlineVar, vt, nil, false)
			varPositions[fmt.Sprintf("{%d, 1}", inlineVar.col)] = EncodeReferenceValue(desc)
			continue
		}

		if varValue.descriptor != nil {
			resolved := resolveDescriptorVar(*varValue)
			varPositions[fmt.Sprintf("{%d, 1}", inlineVar.col)] = EncodeReferenceValue(resolved)
			continue
		}

		var aggrandizements []Aggrandizement
		var varType = "Variable"
		if varValue.variableType != "" {
			varType = varValue.variableType
		}
		var desc ReferenceDescriptor
		if !varValue.constant {
			desc.Kind = varType
			if varType == "TriggerOutput" {
				desc.TriggerIdentifier = nativeTriggerInputIdentifier(inlineVar.identifier)
			}
			varName := globalDisplayName(inlineVar.identifier, *varValue)
			if _, isGlobal := globals[inlineVar.identifier]; !isGlobal {
				varName = resolveLegacyVariableName(varName)
			}
			desc.VariableName = varName
		} else {
			desc.Kind = "ActionOutput"
			desc.OutputName = resolveLegacyOutputName(inlineVar.identifier)
			desc.OutputUUID = uuids[inlineVar.identifier]
		}

		vt := varValue.valueType
		if importedSymbolValueTypes[inlineVar.identifier] == Dict || importedSymbolDictAggr[inlineVar.identifier] {
			vt = Dict
		}
		aggrandizements = appendInlineAggrandizements(aggrandizements, inlineVar, vt, varValue, true)
		desc.Aggrandizements = aggrandizements

		attachmentValue := EncodeReferenceValue(desc)

		var positionsKey = fmt.Sprintf("{%d, 1}", inlineVar.col)
		varPositions[positionsKey] = attachmentValue
	}
}

func isDictAggrandizement(valueType tokenType, variable *varValue) bool {
	switch valueType {
	case Dict:
		return true
	case Variable:
		// A copy of a dictionary has its keys too.
		if variable != nil {
			if copied, isCopy := variable.value.(varValue); isCopy {
				return legacyCompoundReferenceType(copied) == Dict
			}
		}
	case Action:
		if variable != nil {
			if a, ok := variable.value.(action); ok && a.def != nil && a.def.outputType == Dict {
				return true
			}
		}
	}
	return false
}

func makeAggrandizement(valueType *tokenType, variable *varValue, getAs string) (aggrandizement Aggrandizement) {
	if valueType != nil && isDictAggrandizement(*valueType, variable) {
		aggrandizement.Type = "WFDictionaryValueVariableAggrandizement"
		aggrandizement.DictionaryKey = getAs
	} else {
		aggrandizement.Type = "WFPropertyVariableAggrandizement"
		aggrandizement.PropertyName = getAs
	}

	return aggrandizement
}

const utf16BMPThreshold = 0x10000

// mapInlineVariables finds occurrences of ObjectReplaceChar and adds them to inlineVariables to map the inline variables in noVarString.
// Accounts for UTF-16 characters with code units which require the inline variable position to be doubled (e.g. emoji, bold text).
func mapInlineVariables(noVarString *string) {
	var variableIdx int
	var charPos = 0

	for _, r := range *noVarString {
		if r == ObjectReplaceChar {
			if variableIdx < len(varIndex) {
				inlineVariables = append(inlineVariables, inlineVariable{
					identifier:  varIndex[variableIdx].identifier,
					col:         charPos,
					getAs:       varIndex[variableIdx].getAs,
					coerce:      varIndex[variableIdx].coerce,
					coerceFirst: varIndex[variableIdx].coerceFirst,
				})
				variableIdx++
			}
		}

		if r >= utf16BMPThreshold {
			charPos += 2
		} else {
			charPos += 1
		}
	}
}

var collectInlineVarRegex = regexp.MustCompile(`\{@?(` + legacyInlineIdentifier + `)` + legacyInlineSuffix)

// collectInlineVariables collects inline variables from `str` and adds them to a slice of attachmentVariable.
// It then replaces all instances of inline variables in `str` with ObjectReplaceChar.
func collectInlineVariables(str *string) (noVarString string) {
	noVarString = collectInlineVarRegex.ReplaceAllStringFunc(*str, func(hole string) string {
		var match = collectInlineVarRegex.FindStringSubmatch(hole)
		if legacyLiteralBraces(match[1]) || legacyEmissionIndex > 0 && legacyEmissionIndex <= legacyLiteralUntil[match[1]] {
			return hole
		}
		var attachmentVar attachmentVariable
		attachmentVar.identifier = match[1]
		if len(match) > 2 && len(match[2]) > 0 {
			attachmentVar.getAs = match[2]
		}
		if len(match) > 3 && len(match[3]) > 0 {
			if match[2] == "" {
				if dotBracketIdx := strings.Index(match[3], "['"); dotBracketIdx > 0 && strings.HasSuffix(match[3], "']") {
					attachmentVar.coerce = match[3][:dotBracketIdx]
					attachmentVar.getAs = match[3][dotBracketIdx+2 : len(match[3])-2]
					attachmentVar.coerceFirst = true
				} else {
					attachmentVar.coerce = match[3]
				}
			} else {
				attachmentVar.coerce = match[3]
			}
		}
		varIndex = append(varIndex, attachmentVar)
		return ObjectReplaceCharStr
	})
	mapInlineVariables(&noVarString)
	return
}

func argumentValue(args []actionArgument, idx int) any {
	var actionParameter parameterDefinition
	if len(currentAction.definition.parameters) <= idx {
		// First parameter is likely infinite
		actionParameter = currentAction.definition.parameters[0]
	} else {
		actionParameter = currentAction.definition.parameters[idx]
	}
	var arg actionArgument
	if len(args) <= idx {
		if actionParameter.optional || actionParameter.defaultValue != nil {
			return map[string]any{}
		}
	} else {
		arg = args[idx]
	}

	handleAs := actionParameter.validType
	// Authored Text references are contents of WFTextTokenString. Numeric
	// NumberString fields and explicitly preserved native attachment arguments
	// retain their own carrier; imported workflow metadata cannot change this.
	if arg.valueType == Variable && argumentUsesAttachmentCarrier(arg, actionParameter, idx) {
		handleAs = Variable
	}
	return paramValue(containerArgument(actionParameter.key, arg), handleAs)
}

func paramValue(arg actionArgument, handleAs tokenType) any {
	if arg.valueType == Nil || arg.value == nil {
		return map[string]any{}
	}
	switch arg.valueType {
	case Variable:
		varVal := arg.value.(varValue)
		if varVal.descriptor == nil && varVal.getAs == "" && varVal.coerce == "" {
			if ref, found := getVariableValue(fmt.Sprint(varVal.value)); found && ref != nil && ref.descriptor != nil {
				varVal = *ref
			}
		}
		if varVal.descriptor != nil {
			resolved := resolveDescriptorVar(varVal)
			if handleAs == String {
				attVal := EncodeReferenceValue(resolved)
				return WFTextTokenString{
					Value: WFTextTokenStringValue{
						String: "\uFFFC",
						AttachmentsByRange: map[string]Value{
							"{0, 1}": attVal,
						},
					},
					WFSerializationType: "WFTextTokenString",
				}
			}
			return EncodeReferenceAttachment(resolved, "WFTextTokenAttachment")
		}
		if handleAs == String {
			var refStr = makeVariableReferenceString(varVal)
			return attachmentValues(fmt.Sprintf("{%s}", refStr))
		}

		return variableValue(varVal)
	case Dict:
		if dictionary, isMap := arg.value.(map[string]any); isMap {
			if native, isNative := nativeRawValue(dictionary); isNative {
				return normalizeNativeRawValue(native)
			}
		}
		return makeDictionaryValue(&arg.value)
	case Integer:
		fallthrough
	case Bool:
		fallthrough
	case Float:
		return arg.value
	case Color:
		var colorArgs = arg.value.([]actionArgument)
		return WFColorValue{
			WFColorRepresentationType: "WFColorRepresentationTypeCGColor",
			RedComponent:              colorArgs[0].value.(float64),
			GreenComponent:            colorArgs[1].value.(float64),
			BlueComponent:             colorArgs[2].value.(float64),
			AlphaComponent:            colorArgs[3].value,
		}
	case Quantity:
		return makeQuantityFieldValue(arg.value.([]actionArgument))
	case RawString:
		return arg.value.(string)
	default:
		switch v := arg.value.(type) {
		case WFTextTokenString, WFTextTokenAttachment, WFDictionaryFieldValue, WFArrayValue, WFBoolValue:
			return v
		case string:
			return attachmentValues(v)
		default:
			return v
		}
	}
}

// isInputVariable checks if identifier is the ShortcutInput global to set the global boolean in the final plist.
func isInputVariable(identifier string) {
	if hasShortcutInputVariables {
		return
	}
	hasShortcutInputVariables = identifier == ShortcutInput
}

const (
	startStatement uint64 = 0
	statementPart  uint64 = 1
	endStatement   uint64 = 2
)

// makeDictionary creates a Shortcut dictionary value.
func makeDictionary(value interface{}) (dictItems []WFDictionaryFieldValueItem) {
	if value == nil {
		return []WFDictionaryFieldValueItem{}
	}
	if items, ok := value.([]WFDictionaryFieldValueItem); ok {
		return items
	}
	if m, ok := value.(map[string]interface{}); ok {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, key := range keys {
			dictItems = append(dictItems, makeDictionaryItem(key, m[key]))
		}
		return
	}
	if m, ok := value.(map[string]any); ok {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, key := range keys {
			dictItems = append(dictItems, makeDictionaryItem(key, m[key]))
		}
		return
	}
	return []WFDictionaryFieldValueItem{}
}

func makeDictionaryItem(key string, value any) WFDictionaryFieldValueItem {
	if value == nil {
		value = ""
	}
	var itemType dictDataType
	var wfValue any
	switch v := value.(type) {
	case string:
		itemType = itemTypeText
		if strings.ContainsAny(v, "{}") {
			wfValue = attachmentValues(v)
		} else {
			wfValue = WFTextTokenString{
				WFSerializationType: "WFTextTokenString",
				Value:               WFTextTokenStringValue{String: v},
			}
		}
	case int, int64, int32, float64, float32:
		itemType = itemTypeNumber
		wfValue = WFTextTokenString{
			WFSerializationType: "WFTextTokenString",
			Value:               WFTextTokenStringValue{String: fmt.Sprintf("%v", v)},
		}
	case []interface{}:
		itemType = itemTypeArray
		var items []WFDictionaryFieldValueItem
		for _, item := range v {
			items = append(items, makeDictionaryItem("", item))
		}
		wfValue = makeArrayValue(items)
	case map[string]interface{}:
		if field, marked := markedContainer(v); marked {
			return makeDictionaryItem(key, field)
		}
		if file, isFile := rawFileValue(v); isFile {
			v = makeRawFileValue(normalizeRawActionParamValue(file))
		}
		if v["WFSerializationType"] == "WFTokenAttachmentParameterState" {
			itemType = itemTypeFile
			wfValue = v
			break
		}
		if ser, ok := v["WFSerializationType"].(string); ok && (ser == "WFTextTokenAttachment" || ser == "WFTextTokenString") {
			itemType = itemTypeText
			wfValue = v
			break
		}
		if t, ok := v["Type"].(string); ok && (t == "ActionOutput" || t == "Variable" || t == "ExtensionInput" || t == "Ask" || t == "TriggerOutput") {
			itemType = itemTypeText
			valObj := Value{
				Type: t,
			}
			if u, ok := v["OutputUUID"].(string); ok {
				valObj.OutputUUID = u
			}
			if n, ok := v["OutputName"].(string); ok {
				valObj.OutputName = n
			}
			if id, ok := v["TriggerIdentifier"].(string); ok {
				valObj.TriggerIdentifier = id
			}
			if vn, ok := v["VariableName"].(string); ok {
				valObj.VariableName = vn
			}
			wfValue = WFTextTokenAttachment{
				WFSerializationType: "WFTextTokenAttachment",
				Value:               valObj,
			}
			break
		}
		itemType = itemTypeDict
		wfValue = WFDictionaryFieldValue{
			WFSerializationType: "WFDictionaryFieldValue",
			Value: WFDictionaryFieldValue{
				WFSerializationType: "WFDictionaryFieldValue",
				Value: WFDictionaryFieldValueWrapper{
					WFDictionaryFieldValueItems: makeDictionary(v),
				},
			},
		}
	case bool:
		itemType = itemTypeBool
		wfValue = WFBoolValue{
			WFSerializationType: "WFNumberSubstitutableState",
			Value:               v,
		}
	case WFTextTokenAttachment, WFTextTokenString:
		itemType = itemTypeText
		wfValue = v
	case WFDictionaryFieldValue:
		itemType = itemTypeDict
		if v.WFSerializationType == arrayFieldState {
			itemType = itemTypeArray
		}
		wfValue = v
	case WFArrayValue:
		itemType = itemTypeArray
		wfValue = v
	case WFBoolValue:
		itemType = itemTypeBool
		wfValue = v
	case containerReference:
		itemType = v.itemType
		wfValue = containerField(itemType, makeDictionaryItem("", v.reference).WFValue)
	case varValue:
		itemType = itemTypeText
		if v.descriptor == nil && v.getAs == "" && v.coerce == "" {
			if ref, found := getVariableValue(fmt.Sprint(v.value)); found && ref != nil && ref.descriptor != nil {
				v = *ref
			}
		}
		if v.descriptor != nil {
			wfValue = EncodeReferenceAttachment(resolveDescriptorVar(v), "WFTextTokenAttachment")
		} else {
			wfValue = variableValue(v)
		}
	default:
		itemType = itemTypeText
		wfValue = WFTextTokenString{
			WFSerializationType: "WFTextTokenString",
			Value:               WFTextTokenStringValue{String: fmt.Sprint(v)},
		}
	}
	return buildDictionaryItem(key, itemType, wfValue)
}

func buildDictionaryItem(key string, itemType dictDataType, wfValue any) WFDictionaryFieldValueItem {
	var item = WFDictionaryFieldValueItem{
		WFItemType: int(itemType),
		WFValue:    wfValue,
	}
	if key != "" {
		item.WFKey = buildDictionaryKey(key)
	}
	return item
}

func buildDictionaryKey(key string) any {
	if strings.ContainsAny(key, "{}") {
		return attachmentValues(key)
	}
	return WFTextTokenString{
		WFSerializationType: "WFTextTokenString",
		Value:               WFTextTokenStringValue{String: key},
	}
}

func makeArrayValue(items []WFDictionaryFieldValueItem) WFArrayValue {
	return WFArrayValue{
		WFSerializationType: "WFArrayParameterState",
		Value:               items,
	}
}

func makeOutputName(token *token) string {
	if variable, found := variables[token.ident]; found {
		if variable.constant {
			return token.ident
		}
	}
	if token.typeof == Variable && token.valueType == Variable && token.value != nil {
		var identifier = token.value.(varValue).value.(string)
		if validReference(identifier) {
			return identifier
		}
	}
	var typeOfToken = string(token.valueType)
	if typeOfToken == "action" {
		typeOfToken = token.value.(action).ident
	}

	if token.valueType == "" {
		typeOfToken = token.ident
	}

	var customOutputName = fmt.Sprintf("%s%s", strings.ToTitle(string(typeOfToken[0])), typeOfToken[1:])

	return checkDuplicateOutputName(customOutputName)
}

func makeArrayVariable(t *token) {
	if t.value == nil {
		return
	}
	for _, value := range t.value.([]interface{}) {
		if value == nil {
			continue
		}
		var UUID = createUUID(&t.ident)
		var valueType tokenType
		var itemIdent string
		switch reflect.TypeOf(value).Kind() {
		case reflect.String:
			valueType = String
			itemIdent = "Text"
		case reflect.Float64:
			valueType = Integer
			itemIdent = "Number"
		case reflect.Map:
			valueType = Dict
			itemIdent = "Dictionary"
		default:
			exit(fmt.Sprintf("Invalid array value '%v' (%s)", value, reflect.TypeOf(value)))
		}
		makeVariableValueAction(&token{
			typeof:    valueType,
			ident:     itemIdent,
			valueType: valueType,
			value:     value,
		}, &itemIdent, &UUID)

		addStdAction("appendvariable", map[string]any{
			"WFInput":        inputValue(itemIdent, UUID),
			"WFVariableName": t.ident,
		})
	}
}

func makeConditionalAction(t *token) {
	var conditionalParams map[string]any
	opaqueReference := false
	switch t.valueType {
	case If:
		conditionalParams, opaqueReference = conditionalStartParams(t.ident, t.value.(WFConditions))
	case Else:
		if cond, isElseIf := t.value.(WFConditions); isElseIf {
			// Else if is the else of the same group, with a condition.
			conditionalParams, opaqueReference = conditionalStartParams(t.ident, cond)
			conditionalParams = backend.AsConditionalElse(conditionalParams)
		} else {
			conditionalParams = BuildIfElse(t.ident)
		}
	case EndClosure:
		conditionalParams = BuildIfEnd(t.ident, createUUIDReference(t.value.(string)))
	}

	addStdAction("conditional", conditionalParams)
	shortcut.WFWorkflowActions[len(shortcut.WFWorkflowActions)-1].requireNumberOpaque = opaqueReference
}

func conditionalStartParams(group string, cond WFConditions) (params map[string]any, opaqueReference bool) {
	if len(cond.conditions) == 0 {
		exit("E_CONDITION_INPUT: a conditional requires at least one input")
	}
	if len(cond.conditions) > 1 && iosVersion < 18 {
		exit("E_CONDITION_TARGET: old-target compound conditions must be lowered before native emission")
	}
	for _, item := range cond.conditions {
		reference := legacyConditionalReference(item.arguments)
		opaqueReference = opaqueReference || requireNumberLegacyTokenExplicit(reference)
	}
	spec := ConditionSpec{
		GroupingIdentifier: group,
		IsLegacy:           cond.legacyComparison,
	}
	if len(cond.conditions) == 1 {
		var firstCondition = cond.conditions[0]
		var firstVar = legacyConditionalReference(firstCondition.arguments)
		var conditionCode = firstCondition.condition
		var inputType = conditionalComparisonInputType(&firstVar, firstCondition.arguments, conditionCode)
		spec.Input = map[string]any{
			"Type":     "Variable",
			"Variable": variableValue(firstVar),
		}
		if len(firstCondition.arguments) > 1 && firstCondition.arguments[1].valueType == Quantity {
			switch conditionCode {
			case conditions[GreaterThan]:
				conditionCode = 1000
			case conditions[LessThan]:
				conditionCode = 1001
			}
		}
		spec.ConditionCode = conditionCode
		if len(firstCondition.arguments) > 1 {
			conditionalParameterLegacy(&spec, firstCondition.arguments[1], inputType)
		}
		if len(firstCondition.arguments) > 2 {
			conditionalParameterLegacy(&spec, firstCondition.arguments[2], inputType)
		}
	} else {
		spec.Conditions = makeConditions(&cond)
	}
	return BuildConditionalStart(spec), opaqueReference
}

var filterTemplates []WFConditionParam

// inputEffectiveType resolves a conditional's left-hand variable to its concrete type,
// which determines which plist key the comparison value is written into.
func inputEffectiveType(v varValue) tokenType {
	if v.descriptor != nil {
		return Variable
	}
	if v.coerce != "" {
		return tokenType(v.coerce)
	}
	identifier, _ := v.value.(string)
	if global, found := globals[identifier]; found {
		return global.valueType
	}
	if variable, found := variables[identifier]; found {
		if variable.valueType == Action {
			if a, ok := variable.value.(action); ok && a.def != nil {
				return a.def.outputType
			}
		}
		return variable.valueType
	}
	return String
}

func isNumericPropertyVarValue(v *varValue) bool {
	if v == nil || v.descriptor != nil {
		return false
	}
	if v.coerce != "" && v.coerce != "image" {
		return false
	}
	if v.getAs != "Height" && v.getAs != "Width" {
		return false
	}
	identifier, _ := v.value.(string)
	baseVar, hasBaseVar := variables[identifier]
	return importedSymbolValueTypes[identifier] != Dict && !importedSymbolDictAggr[identifier] && (!hasBaseVar || !isDictAggrandizement(baseVar.valueType, &baseVar))
}

func argAsVarValue(arg actionArgument) (varValue, bool) {
	switch v := arg.value.(type) {
	case varValue:
		return v, true
	case *varValue:
		if v != nil {
			return *v, true
		}
	}
	return varValue{}, false
}

func canPromoteNumericPropertyRHS(v *varValue, inputType tokenType) bool {
	if v == nil || v.coerce != "" {
		return false
	}
	if inputType == Variable || inputType == Conditional || inputType == "" {
		return true
	}
	if inputType == String {
		identifier, _ := v.value.(string)
		_, inVars := variables[identifier]
		_, inGlobals := globals[identifier]
		return !inVars && !inGlobals
	}
	return false
}

func conditionalComparisonInputType(firstVar *varValue, args []actionArgument, conditionCode int) tokenType {
	inputType := inputEffectiveType(*firstVar)
	if len(args) > 1 {
		secondArg := args[1]
		if isNumericPropertyVarValue(firstVar) && secondArg.valueType != String && secondArg.valueType != RawString {
			return Integer
		}
		if canPromoteNumericPropertyRHS(firstVar, inputType) {
			if v2, ok := argAsVarValue(secondArg); ok && isNumericPropertyVarValue(&v2) {
				return Integer
			}
		}
		if inputType == Variable || inputType == Conditional || inputType == "" {
			switch secondArg.valueType {
			case Integer, Float, Bool:
				inputType = Integer
			case Date:
				inputType = Date
			default:
				switch conditionCode {
				case conditions[LessThan], conditions[LessOrEqual], conditions[GreaterThan], conditions[GreaterOrEqual], conditions[Between]:
					inputType = Integer
				default:
					inputType = String
				}
			}
		}
		if firstVar.descriptor == nil && firstVar.coerce == "" && isPolymorphicVariableRef(*firstVar) {
			switch inputType {
			case Integer, Float:
				firstVar.coerce = "number"
			case Date:
				firstVar.coerce = "date"
			case Bool:
				firstVar.coerce = "boolean"
			default:
				firstVar.coerce = "text"
			}
		}
	}
	return inputType
}

// isPolymorphicVariableRef matches V2 ensureConditionalInputCoercion: only explicit
// dictionary lookups and polymorphic untyped container/web actions trigger automatic coercion.
func isPolymorphicVariableRef(v varValue) bool {
	identifier, ok := v.value.(string)
	if !ok {
		return false
	}
	if variable, found := variables[identifier]; found {
		if v.getAs != "" && isDictAggrandizement(variable.valueType, &variable) {
			return true
		}
		if variable.valueType == Action {
			if a, ok := variable.value.(action); ok && a.def != nil && a.def.outputType == Variable {
				switch a.def.identifier {
				case "getvalueforkey", "getitemfromlist", "base64encode", "downloadurl":
					return true
				}
				if a.def.appIdentifier == "com.Scripting.Lumen.GetStoredValueIntent" {
					return true
				}
			}
		}
	}
	return false
}

func routeConditionalValue(param *WFConditionParam, val any, inputType tokenType) {
	switch inputType {
	case Date:
		if param.WFDate == nil {
			param.WFDate = val
		} else {
			param.WFAnotherDate = val
		}
	case Integer, Float, Bool:
		if param.WFNumberValue == nil {
			param.WFNumberValue = val
		} else {
			param.WFAnotherNumber = val
		}
	default:
		param.WFConditionalActionString = val
	}
}

func routeConditionalValueLegacy(spec *ConditionSpec, val any, inputType tokenType) {
	switch inputType {
	case Date:
		spec.RouteComparisonValue(val, OperandDate)
	case Integer, Float, Bool:
		spec.RouteComparisonValue(val, OperandNumber)
	default:
		spec.RouteComparisonValue(val, OperandString)
	}
}

func makeConditions(wfConditions *WFConditions) WFContentPredicateTableTemplate {
	filterTemplates = []WFConditionParam{}
	for _, condition := range wfConditions.conditions {
		var conditionCode = condition.condition
		if len(condition.arguments) > 1 && condition.arguments[1].valueType == Quantity {
			switch conditionCode {
			case conditions[GreaterThan]:
				conditionCode = 1000
			case conditions[LessThan]:
				conditionCode = 1001
			}
		}

		var firstVar = legacyConditionalReference(condition.arguments)
		var inputType = conditionalComparisonInputType(&firstVar, condition.arguments, conditionCode)
		var conditionParam = WFConditionParam{
			WFCondition: conditionCode,
			WFInput: WFInputVariable{
				Type:     "Variable",
				Variable: variableValue(firstVar).(WFTextTokenAttachment),
			},
		}

		if len(condition.arguments) > 1 {
			conditionalParameter(&conditionParam, condition.arguments[1], inputType)
		}
		if len(condition.arguments) > 2 {
			conditionalParameter(&conditionParam, condition.arguments[2], inputType)
		}

		filterTemplates = append(filterTemplates, conditionParam)
	}

	return WFContentPredicateTableTemplate{
		Value: WFConditionValue{
			WFActionParameterFilterPrefix:    wfConditions.WFActionParameterFilterPrefix,
			WFActionParameterFilterTemplates: filterTemplates,
		},
		WFSerializationType: "WFContentPredicateTableTemplate",
	}
}

func conditionalParameter(param *WFConditionParam, arg actionArgument, inputType tokenType) {
	if ns, ok := arg.value.(legacyNumericString); ok {
		if param.WFNumberValue == nil {
			param.WFNumberValue = string(ns)
		} else {
			param.WFAnotherNumber = string(ns)
		}
		return
	}
	if ev, ok := arg.value.(legacyCondEnum); ok {
		param.WFEnumeration = string(ev)
		return
	}
	switch arg.valueType {
	case Quantity:
		param.WFDuration = makeQuantityFieldValue(arg.value.([]actionArgument))
	case Variable:
		conditionalParameterVariable(param, arg, inputType)
	case Bool:
		var boolNumber = 0
		if arg.value == true {
			boolNumber = 1
		}
		routeConditionalValue(param, paramValue(actionArgument{valueType: Integer, value: boolNumber}, Integer), inputType)
	case Integer, Float:
		routeConditionalValue(param, paramValue(arg, arg.valueType), Integer)
	default:
		routeType := inputType
		if inputType == Bool && arg.valueType == String {
			routeType = String
		}
		routeConditionalValue(param, paramValue(arg, arg.valueType), routeType)
	}
}

func conditionalParameterVariable(param *WFConditionParam, arg actionArgument, inputType tokenType) {
	var condVarValue = arg.value.(varValue)
	switch inputType {
	case Date, Integer, Float, Bool:
		routeConditionalValue(param, variableValue(condVarValue), inputType)
	default:
		routeConditionalValue(param, attachmentValues(fmt.Sprintf("{%s}", makeVariableReferenceString(condVarValue))), inputType)
	}
}

// conditionalParameterLegacy routes single comparison arguments into typed ConditionSpec
func conditionalParameterLegacy(spec *ConditionSpec, arg actionArgument, inputType tokenType) {
	if ns, ok := arg.value.(legacyNumericString); ok {
		if spec.NumberValue == nil {
			spec.NumberValue = string(ns)
		} else {
			spec.AnotherNumber = string(ns)
		}
		return
	}
	if ev, ok := arg.value.(legacyCondEnum); ok {
		spec.Enumeration = string(ev)
		return
	}
	switch arg.valueType {
	case Quantity:
		spec.DurationValue = makeQuantityFieldValue(arg.value.([]actionArgument))
	case Variable:
		conditionalParameterVariableLegacy(spec, arg, inputType)
	case Bool:
		var boolNumber = 0
		if arg.value == true {
			boolNumber = 1
		}
		routeConditionalValueLegacy(spec, paramValue(actionArgument{valueType: Integer, value: boolNumber}, Integer), inputType)
	case Integer, Float:
		routeConditionalValueLegacy(spec, paramValue(arg, arg.valueType), Integer)
	default:
		routeType := inputType
		if inputType == Bool && arg.valueType == String {
			routeType = String
		}
		routeConditionalValueLegacy(spec, paramValue(arg, arg.valueType), routeType)
	}
}

func conditionalParameterVariableLegacy(spec *ConditionSpec, arg actionArgument, inputType tokenType) {
	var condVarValue = arg.value.(varValue)
	switch inputType {
	case Date, Integer, Float, Bool:
		routeConditionalValueLegacy(spec, variableValue(condVarValue), inputType)
	default:
		routeConditionalValueLegacy(spec, attachmentValues(fmt.Sprintf("{%s}", makeVariableReferenceString(condVarValue))), inputType)
	}
}

// menuItemValueAndTitle normalizes a menu item or case argument into its WFMenuItems WFValue,
// plain WFMenuItemTitle display string, and WFMenuItemAttributedTitle value.
func menuItemValueAndTitle(arg actionArgument) (menuValue any, caseTitle string, attributedTitle any) {
	val := paramValue(arg, String)
	switch v := val.(type) {
	case string:
		return v, v, v
	case WFTextTokenString:
		return v, fmt.Sprint(arg.value), v.Value
	case WFValue:
		if v.WFSerializationType == "WFTextTokenString" {
			return v, fmt.Sprint(arg.value), v.Value
		}
		if v.WFSerializationType == "WFTextTokenAttachment" {
			if att, ok := v.Value.(Value); ok {
				tok := Value{
					String: ObjectReplaceCharStr,
					AttachmentsByRange: map[string]Value{
						"{0, 1}": att,
					},
				}
				return WFValue{
					Value:               tok,
					WFSerializationType: "WFTextTokenString",
				}, fmt.Sprint(arg.value), tok
			}
		}
	}
	s := fmt.Sprint(val)
	return s, s, s
}

func makeMenuAction(t *token) {
	if t.valueType == EndClosure {
		addStdAction("choosefrommenu", BuildMenuEnd(t.ident, createUUIDReference(t.value.(string))))
		return
	}
	var prompt any
	var hasEmptyPrompt bool
	var legacyCancel bool
	if spec, ok := t.value.(legacyMenuStartSpec); ok && t.valueType == Menu {
		if spec.PromptType != Nil {
			prompt = paramValue(actionArgument{
				valueType: spec.PromptType,
				value:     spec.PromptValue,
			}, String)
		}
		hasEmptyPrompt = spec.HasEmptyPrompt
		legacyCancel = spec.LegacyCancel
	} else if t.valueType != Nil {
		prompt = paramValue(actionArgument{
			valueType: t.valueType,
			value:     t.value,
		}, String)
	}
	var menuItemParams = menus[t.ident]
	hasPlain := false
	for _, item := range menuItemParams {
		if miSpec, ok := item.value.(legacyMenuItemSpec); ok && item.valueType == Item && miSpec.Plain {
			hasPlain = true
			break
		}
	}
	itemValues := make([]any, len(menuItemParams))
	for i, item := range menuItemParams {
		var arg actionArgument
		isPlain := false
		if miSpec, ok := item.value.(legacyMenuItemSpec); ok && item.valueType == Item {
			arg = actionArgument{
				valueType: miSpec.ValueType,
				value:     miSpec.Value,
			}
			isPlain = miSpec.Plain
		} else {
			arg = actionArgument{
				valueType: item.valueType,
				value:     item.value,
			}
		}
		menuVal, _, _ := menuItemValueAndTitle(arg)
		if hasPlain && !isPlain {
			itemValues[i] = WFMenuItem{WFItemType: 0, WFValue: menuVal}
		} else {
			itemValues[i] = menuVal
		}
	}
	if hasEmptyPrompt || legacyCancel || hasPlain {
		addStdAction("choosefrommenu", BuildMenuStartFull(MenuStartOptions{
			GroupingID:               t.ident,
			Prompt:                   prompt,
			IncludeEmptyPrompt:       hasEmptyPrompt,
			Items:                    itemValues,
			PreservePlainStringItems: hasPlain,
			LegacyCancelBehavior:     legacyCancel,
		}))
		return
	}
	addStdAction("choosefrommenu", BuildMenuStartItems(t.ident, prompt, itemValues))
}

func makeMenuItemAction(t *token) {
	if miSpec, ok := t.value.(legacyMenuItemSpec); ok && t.valueType == Item {
		_, title, attrTitle := menuItemValueAndTitle(actionArgument{
			valueType: miSpec.ValueType,
			value:     miSpec.Value,
		})
		if miSpec.HasTitle {
			title = miSpec.Title
		}
		addStdAction("choosefrommenu", BuildMenuCaseFull(t.ident, title, attrTitle, !miSpec.Plain))
		return
	}
	_, title, attrTitle := menuItemValueAndTitle(actionArgument{
		valueType: t.valueType,
		value:     t.value,
	})
	addStdAction("choosefrommenu", BuildMenuCaseWithTitle(t.ident, title, attrTitle))
}

func makeRepeatAction(t *token) {
	if t.valueType == EndClosure {
		addStdAction("repeat.count", BuildLoopEnd(t.ident, createUUIDReference(t.value.(string))))
		return
	}
	var count any
	if t.valueType != Nil {
		count = paramValue(actionArgument{
			valueType: t.valueType,
			value:     t.value,
		}, Integer)
	}
	addStdAction("repeat.count", BuildRepeatCountStart(t.ident, count))
}

func makeRepeatEachAction(t *token) {
	if t.valueType == EndClosure {
		addStdAction("repeat.each", BuildLoopEnd(t.ident, createUUIDReference(t.value.(string))))
		return
	}
	iterable := paramValue(actionArgument{
		valueType: t.valueType,
		value:     t.value,
	}, Integer)
	addStdAction("repeat.each", BuildRepeatEachStart(t.ident, iterable))
}

type WFQuestion struct {
	ParameterKey string `plist:",omitempty"`
	Category     string `plist:",omitempty"`
	ActionIndex  int    `plist:"ActionIndex"`
	Text         string `plist:",omitempty"`
	DefaultValue any    `plist:",omitempty"`
}

func generateImportQuestions() (importQuestions []WFQuestion) {
	if len(questions) == 0 {
		return
	}

	for _, q := range questions {
		if !q.used {
			continue
		}
		importQuestions = append(importQuestions, WFQuestion{
			ParameterKey: q.parameter,
			Category:     "Parameter",
			ActionIndex:  q.actionIndex,
			Text:         q.text,
			DefaultValue: q.defaultValue,
		})
	}
	return
}

func generateInputContentItems() (inputContentItems []string) {
	if len(inputs) == 1 && inputs[0] == "__NONE__" {
		return []string{}
	}
	if len(inputs) == 0 {
		for _, input := range contentItems {
			inputContentItems = append(inputContentItems, input)
		}
	} else {
		for _, input := range inputs {
			inputContentItems = append(inputContentItems, input)
		}
	}
	sort.Strings(inputContentItems)
	return
}

func generateOutputContentItems() (outputContentItems []string) {
	if len(outputs) == 0 {
		return
	}
	for _, output := range outputs {
		outputContentItems = append(outputContentItems, output)
	}
	return
}

func generateWorkflowTypes(types []string) []string {
	if len(types) == 0 {
		return []string{"Watch", "WFWorkflowTypeShowInSearch"}
	}
	return types
}
