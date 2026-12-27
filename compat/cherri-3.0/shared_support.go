package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// The actions and triggers of the V2 compiler are available here from the same
// source: shared_actions_generated.go, shared_declarations_generated.go and
// internal/ are written by scripts/sync-shared-compiler in the root module, and
// TestSharedCompilerCatalogIsCurrent fails there when they are behind. This
// file holds what connects them to this compiler. A declaration of this
// compiler always wins over a shared one, so official source keeps its meaning.

// ReferenceDescriptor is how V2 describes a reference. References are resolved from their varValue here.
type ReferenceDescriptor struct {
	ExplicitNative    bool
	Kind              string
	OutputUUID        string
	OutputName        string
	VariableName      string
	TriggerIdentifier string
	Prompt            string
	Aggrandizements   []Aggrandizement
}

type legacySelectedValue struct{}

type sharedEmbeddedAsset struct{ Base64 string }

// nativeLegacyDocument is V2's workspace, which this compiler does not have.
var nativeLegacyDocument *struct{}

func nativeLegacyPrepareEmbeddedAsset(string) error { return nil }

func nextGeneratedUUID(salt string) string { return createUUID(&salt) }

func getVariableValue(identifier string) (*varValue, bool) {
	if value, found := globals[identifier]; found {
		isInputVariable(identifier)
		return &value, true
	}
	if value, found := variables[identifier]; found {
		return &value, true
	}
	return nil, false
}

// The shared updateContact check historically formatted unresolved detail
// references. Keep the ad6e2605 representation independent of parser-only
// state such as loopIndex. Literal details still use their original text.
func contactDetailText(arg actionArgument) string {
	value := getArgValue(arg)
	if v, ok := value.(varValue); ok {
		return fmt.Sprintf("{%v %v %v %v %v %v %v %v %v %v %v}",
			v.variableType, v.valueType, v.value, v.getAs, v.coerce, v.constant,
			v.repeatItem, v.prompt, v.coerceFirst, v.descriptor, v.selected)
	}
	return fmt.Sprint(value)
}

// sharedParamValue is the name the copied actions use for paramValue, which some of them have as a variable.
func sharedParamValue(argument actionArgument, handleAs tokenType) any {
	return paramValue(argument, handleAs)
}

// sharedBuilderEnumerations receives what the shared action builders register.
// sharedEnumerations has the same values under names that cannot collide.
var sharedBuilderEnumerations = map[string][]string{}

func init() {
	registerITorahActions()
	for name, definition := range sharedEnumerations {
		enumerations[sharedEnumerationName(name)] = definition
		sharedBuilderEnumerations[sharedEnumerationName(name)] = definition
	}
	for _, definitions := range []map[string]*actionDefinition{sharedActions, sharedDeclaredActions} {
		for _, definition := range definitions {
			definition.shared = true
			definition.appIntent.shared = definition.appIntent != emptyAppIntent
			for index := range definition.parameters {
				var parameter = &definition.parameters[index]
				parameter.shared = true
				if parameter.enum != "" {
					parameter.enum = sharedEnumerationName(parameter.enum)
				}
			}
		}
	}
	for name, definition := range sharedActions {
		var existing = actions[name]
		if existing == nil {
			actions[name] = definition
		} else if !logicOnly(existing) {
			actions[name] = withSharedParameters(name, existing)
		}
	}
	includeSharedActions("")
}

// sharedEnumerationName cannot be declared in Cherri, so an enumeration of the same name does not collide with it.
func sharedEnumerationName(name string) string { return "shared " + name }

// includeSharedActions adds the shared actions that the include of category declares.
func includeSharedActions(category string) {
	for name, definition := range sharedDeclaredActions {
		if definition.includeCategory == category && actions[name] == nil {
			actions[name] = definition
		}
	}
}

// forgetSharedAction makes room for a declaration of the same name.
func forgetSharedAction(name string) {
	if existing := actions[name]; existing != nil && existing.shared && !existing.parsed {
		delete(actions, name)
	}
}

func sharedDefinition(name string) *actionDefinition {
	if definition := sharedActions[name]; definition != nil {
		return definition
	}
	return sharedDeclaredActions[name]
}

// withSharedParameters returns definition with the parameters only the shared
// action of the same name has. The shared one replaces it when every call valid
// for definition means the same there. Otherwise its other parameters are
// added at the end, unless Go logic decides what an argument means.
func withSharedParameters(name string, definition *actionDefinition) *actionDefinition {
	var shared = sharedDefinition(name)
	if shared == nil || !strings.EqualFold(sharedIdentifier(name, shared), sharedIdentifier(name, definition)) {
		return definition
	}

	var corrected = sharedCorrections[name] != ""
	if !corrected && len(shared.parameters) == len(definition.parameters) && !sharedAddsValues(shared, definition) {
		return definition
	}

	if corrected || sharedAccepts(shared, definition) {
		var merged = *shared
		merged.parameters = slices.Clone(shared.parameters)
		for index, parameter := range definition.parameters {
			merged.parameters[index].name = parameter.name
			merged.parameters[index].shared = corrected
			merged.parameters[index].officialType = parameter.validType
			merged.parameters[index].enum = mergedEnumeration(name, parameter, merged.parameters[index])
		}
		merged.doc = definition.doc
		merged.parsed = true
		merged.defaultAction = definition.defaultAction
		if merged.decomp == nil {
			merged.decomp = definition.decomp
		}
		return &merged
	}

	if !slices.Contains(sharedAppended, name) && (hasLogic(shared) || hasLogic(definition)) || !sharedKeepsFixed(name, shared, definition) {
		return definition
	}
	var merged = *definition
	merged.parameters = slices.Clone(definition.parameters)
	for _, parameter := range shared.parameters {
		var declared = slices.IndexFunc(merged.parameters, func(existing parameterDefinition) bool { return existing.key == parameter.key })
		if declared != -1 {
			merged.parameters[declared].enum = mergedEnumeration(name, merged.parameters[declared], parameter)
			merged.parameters[declared].optional = merged.parameters[declared].optional || parameter.optional
			continue
		}
		parameter.optional = true
		merged.parameters = append(merged.parameters, parameter)
	}
	merged.shared, merged.parsed = true, true
	return &merged
}

// sharedCorrections are the official actions that write something Shortcuts does not read, or cannot take something it
// does. The shared action is used for them, with the arguments in the official order.
var sharedCorrections = map[string]string{
	"newContact":         "keep the prompt absent when a photo follows",
	"runSelf":            "allow an omitted workflow input",
	"getListItem":        "keep the native default when the position is nil",
	"output":             "allow an explicit empty exit outside typed returns",
	"searchShortcuts":    "offer an optional destination folder",
	"findMessage":        "support a text query and explicit library filters",
	"findConversation":   "support a text query and explicit library filters",
	"getAlarms":          "constrain the library and sort selectors",
	"convertMeasurement": "omits Electric Resistance",
	"deletePhotos":       "writes photos instead of entities",
	"encodeVideo":        "swaps preset and numeric custom speed",
	"extractImageText":   "uses the earlier Vision image key",
	"formatNumber":       "reports a number instead of formatted text",
	"generateImage":      "writes saveToPlayground instead of saveToLibrary",
	"getName":            "omits the native text output and defaults the title switch off",
	"getNumbers":         "returns a collection",
	"getTextFromImage":   "uses the earlier Vision image key",
	"makeGIF":            "declares a different frame delay",
	"makeQRCode":         "declares out-of-range background components",
	"measurement":        "omits Electric Resistance",
	"removeBackground":   "uses the earlier Vision image and crop keys",
	"splitApps":          "omits native split ratio choices",
	"takeVideo":          "declares the front camera as the default",
	"DNDOff":             "leaves out the focus mode",
	"DNDOn":              "leaves out the focus mode",
	"base64Encode":       "writes the mode under a key that does not exist",
	"calculate":          "writes the second operand under the key of the basic operations",
	"call":               "leaves out the app",
	"combineImages":      "takes the spacing as text only",
	"editEvent":          "cannot remove a detail",
	"facetimeCall":       "leaves out the app",
	"flashlightOn":       "leaves out the state",
	"makeArchive":        "writes the format with a leading dot",
	"makeVCard":          "writes the value a variable had while compiling",
	"run":                "requires the input, which Shortcuts does not",
	"setFocusMode":       "writes a switch as a number",
	"statistic":          "writes the input under a key that does not exist",
	"turnFocusOff":       "leaves out that the focus is off",
	"toggleDND":          "leaves out the focus mode",
}

// sharedAppended are the actions whose Go logic does not look at arguments after the ones they declare.
var sharedAppended = []string{"filterFiles", "getDropboxFile", "getWindows"}

func hasLogic(definition *actionDefinition) bool {
	return definition.makeParams != nil || definition.appendParamsFunc != nil
}

func sharedKeepsFixed(name string, shared *actionDefinition, definition *actionDefinition) bool {
	return slices.Contains(sharedAppended, name) ||
		maps.EqualFunc(shared.appendParams, definition.appendParams, func(a, b any) bool { return a == b })
}

func sharedIdentifier(name string, definition *actionDefinition) string {
	var saved = currentAction
	defer func() { currentAction = saved }()
	currentAction = actionReference{identifier: name, definition: *definition}
	return getFullActionIdentifier()
}

// sharedAccepts reports whether shared takes every argument list that definition takes, for the same parameters.
func sharedAccepts(shared *actionDefinition, definition *actionDefinition) bool {
	if len(shared.parameters) < len(definition.parameters) {
		return false
	}
	for index, parameter := range shared.parameters {
		if index >= len(definition.parameters) {
			if !parameter.optional && parameter.defaultValue == nil {
				return false
			}
			continue
		}
		var existing = definition.parameters[index]
		var omittable = existing.optional || existing.defaultValue != nil
		if existing.key != parameter.key || existing.validType != parameter.validType || existing.infinite != parameter.infinite ||
			omittable && !parameter.optional && parameter.defaultValue == nil {
			return false
		}
	}
	return true
}

// sharedAddsValues reports whether shared has an enumeration value that definition does not have.
func sharedAddsValues(shared *actionDefinition, definition *actionDefinition) bool {
	for index, parameter := range shared.parameters {
		var existing = definition.parameters[index]
		if existing.key == parameter.key && existing.enum != "" && parameter.enum != "" {
			for _, value := range enumerations[parameter.enum] {
				if !slices.Contains(enumerations[existing.enum], value) {
					return true
				}
			}
		}
	}
	return false
}

// mergedEnumeration returns the name of an enumeration with the values of both parameters.
func mergedEnumeration(action string, parameter parameterDefinition, shared parameterDefinition) string {
	if parameter.enum == "" || shared.enum == "" || parameter.enum == shared.enum {
		return shared.enum
	}
	var values = slices.Clone(enumerations[parameter.enum])
	for _, value := range enumerations[shared.enum] {
		if !slices.Contains(values, value) {
			values = append(values, value)
		}
	}
	if len(values) == len(enumerations[parameter.enum]) {
		return parameter.enum
	}
	var name = sharedEnumerationName(action + " " + parameter.name)
	enumerations[name] = values
	return name
}

// onlyShared reports whether this compiler has no declaration of its own for the action.
func (definition *actionDefinition) onlyShared() bool {
	return definition.shared && !definition.parsed
}

// sharedTypeAccepted reports whether V2 takes the argument for a parameter that only it declares. V2 takes a literal
// for a variable, where Shortcuts stores either, and does not tell whole and decimal numbers apart.
func sharedTypeAccepted(param *parameterDefinition, argument *actionArgument) bool {
	var valueType = checkTypeTransform(argument.valueType)
	if valueType == param.officialType && valueType != "" {
		return true
	}
	// The input of a shortcut can be anything, although this compiler describes it as text.
	if reference, isReference := argument.value.(varValue); isReference && reference.value == ShortcutInput {
		return true
	}
	switch param.validType {
	case Variable:
		return valueType != Variable && valueType != Action
	case Float:
		return valueType == Integer
	case Arr, Dict:
		return param.key == "WFContentItemFilter" && (valueType == Arr || valueType == Dict)
	}
	return false
}

// identifyClipboardAction stores an identity with Copy to Clipboard as Shortcuts does, so its output can be used.
func identifyClipboardAction(identifier string, params map[string]any) {
	if identifier == "is.workflow.actions.setclipboard" && params[UUID] == nil {
		params[UUID] = nextGeneratedUUID("generated-clipboard-action")
	}
}

func sharedActionsByIdentifier(identifier string) (names []string) {
	for _, definitions := range []map[string]*actionDefinition{sharedActions, sharedDeclaredActions} {
		for name, definition := range definitions {
			if existing := actions[name]; existing != nil && existing != definition {
				continue
			}
			if slices.Contains(actionIdentifiers(name, definition), identifier) {
				names = append(names, name)
			}
		}
	}
	slices.Sort(names)
	return names
}

func hasSharedAction(identifier string) bool {
	return len(sharedActionsByIdentifier(identifier)) > 0
}

// preferSharedAction returns the shared action to write for an imported action, when it says more of what is stored
// than the declaration of this compiler that matched. With no declaration, a shared action that would leave something
// out is not used either, because a raw action keeps all of it.
func preferSharedAction(action *ShortcutAction, name string, definition actionDefinition) (string, actionDefinition) {
	var lost = -1
	if name != "" {
		lost = unwrittenParameters(&definition, action.WFWorkflowActionParameters)
	}
	if lost == 0 {
		return name, definition
	}
	for _, candidate := range sharedActionsByIdentifier(action.WFWorkflowActionIdentifier) {
		var shared = sharedDefinition(candidate)
		if !matchesIntent(shared.appIntent, action.WFWorkflowActionParameters["AppIntentDescriptor"]) {
			continue
		}
		if _, matches := scoreSplitAction(actionValue{identifier: candidate, definition: shared}, action.WFWorkflowActionParameters); !matches {
			continue
		}
		if unwritten := unwrittenParameters(shared, action.WFWorkflowActionParameters); unwritten == 0 || unwritten < lost {
			name, definition, lost = candidate, *shared, unwritten
			if lost == 0 {
				break
			}
		}
	}
	if definition.onlyShared() && definition.includeCategory != "" {
		includeSharedActions(definition.includeCategory)
		standardActionIncludes[name] = definition.includeCategory
	}
	return name, definition
}

func matchesIntent(intent appIntent, stored any) bool {
	var descriptor, isDescriptor = stored.(map[string]any)
	if !isDescriptor {
		return true
	}
	return descriptor["AppIntentIdentifier"] == intent.appIntentIdentifier && descriptor["BundleIdentifier"] == intent.bundleIdentifier
}

// unwrittenParameters counts the stored parameters that definition has no way to write.
func unwrittenParameters(definition *actionDefinition, parameters map[string]any) (count int) {
	var fixed = fixedParameters(definition)
	for key := range parameters {
		switch key {
		case UUID, "CustomOutputName", "AppIntentDescriptor", "WFSerializationType", "WFContentItemLimitEnabled":
			continue
		}
		var _, isFixed = fixed[key]
		if !isFixed && !slices.Contains(definition.emittedKeys, key) &&
			!slices.ContainsFunc(definition.parameters, func(parameter parameterDefinition) bool { return parameter.key == key }) {
			count++
		}
	}
	return count
}
