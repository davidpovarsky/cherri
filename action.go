/*
 * Copyright (c) Cherri
 */

package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/electrikmilk/args-parser"
	"github.com/electrikmilk/cherri/internal/language/assets"
	"github.com/electrikmilk/cherri/internal/language/schema"
)

//go:generate go run ./tools/language-stdlib

//go:embed stdfunc.cherri
var stdFuncs embed.FS

//go:embed actions
var stdActions embed.FS

// actionReference holds the state for a single action being parsed or generated.
type actionReference struct {
	definition          actionDefinition
	identifier          string
	arguments           []actionArgument
	embeddedAsset       *assets.Snapshot
	sourceDocument      string
	previewSourceOrigin *legacyPreviewCallOrigin
}

var currentAction actionReference
var savedAction actionReference

// parameterDefinition is used to define an actions parameters and to check against collected argument values.
type parameterDefinition struct {
	name         string
	validType    tokenType
	key          string
	defaultValue any
	enum         string
	qty          bool
	ref          bool
	optional     bool
	infinite     bool
	literal      bool
	// compileTimeMetadata describes an outer metadata container consumed by the
	// existing action builder, not a generic runtime attachment or pure literal.
	compileTimeMetadata bool
}

// actionArgument is a varValue value used to define collected argument values by the parser.
type actionArgument struct {
	valueType tokenType
	value     any
}

// action is a varValue value that represents a collected action and arguments.
type action struct {
	// ident is the identifier of the action collected (e.g. identifier(...)).
	ident string
	// def is a reference to the definition of the action collected.
	def *actionDefinition
	// args are each of the arguments collected between the actions' parenthesis.
	args []actionArgument
	// block carries an already parsed inline body for compiler constructs.
	block         *legacyScopedBlock
	selected      *legacySelectedOperation
	selectedValue *legacySelectedValue
	// Exact authorized bytes captured while the source origin is still known.
	embeddedAsset       *assets.Snapshot
	previewSourceOrigin *legacyPreviewCallOrigin
}

// checkFunc is a function that can be passed a collected actions arguments as a slice of actionArgument and the current action's definition.
type checkFunc func(args []actionArgument, definition *actionDefinition)

// paramsFunc is a function that can be passed a collected actions arguments as a slice of actionArgument that must return action params as a result.
type paramsFunc func(args []actionArgument) map[string]any

// appIntent describes the AppIntentDescriptor an action emits alongside its
// parameters. The outer WFWorkflowActionIdentifier is independent of this
// descriptor: classic-identifier hybrids carry both, and descriptor fields
// must never be derived from the outer identifier.
type appIntent struct {
	// omitName preserves the observed absence of an optional descriptor Name.
	omitName                bool
	name                    string
	bundleIdentifier        string
	appIntentIdentifier     string
	teamIdentifier          string
	requiresAppInstallation *bool
	// legacyAppleTeamIdentifier marks curated Apple actions whose confirmed
	// descriptors carry Apple's placeholder TeamIdentifier. Third-party
	// definitions must set teamIdentifier explicitly; it is never fabricated
	// for them.
	legacyAppleTeamIdentifier bool
}

// appleLegacyTeamIdentifier is the placeholder TeamIdentifier observed in
// Apple's own App Intent descriptors; it applies only to curated Apple
// actions and is never used as a default for third-party intents.
const appleLegacyTeamIdentifier = "0000000000"

// appleAppIntent builds the descriptor for a curated Apple action.
func appleAppIntent(name string, bundleIdentifier string, appIntentIdentifier string) appIntent {
	return appIntent{
		name:                      name,
		bundleIdentifier:          bundleIdentifier,
		appIntentIdentifier:       appIntentIdentifier,
		legacyAppleTeamIdentifier: true,
	}
}

// requiresAppInstallation gives appIntent's tri-state installation flag an
// explicit value: nil (unspecified) omits ActionRequiresAppInstallation.
func requiresAppInstallation(required bool) *bool {
	return &required
}

// emittedTeamIdentifier resolves the TeamIdentifier an action actually
// emits: an explicitly configured value wins, legacy Apple actions emit the
// historical placeholder, and anything else emits nothing rather than
// inventing a team identifier.
func emittedTeamIdentifier(intent appIntent) (string, bool) {
	if intent.teamIdentifier != "" {
		return intent.teamIdentifier, true
	}
	if intent.legacyAppleTeamIdentifier {
		return appleLegacyTeamIdentifier, true
	}
	return "", false
}

// actionDefinition defines an action, what it expects and has functions for checking the arguments and creating the parameters.
type actionDefinition struct {
	doc                selfDoc
	identifier         string
	appIdentifier      string
	overrideIdentifier string
	parameters         []parameterDefinition
	check              checkFunc
	makeParams         paramsFunc     // makeParams overrides automatic handling of arguments for custom logic based on the arguments collected.
	appendParams       map[string]any // appendParams allows for adding additional parameters not based on the provided arguments without affecting automatic handling.
	appendParamsFunc   paramsFunc     // appendParamsFunc allows for adding additional parameters based on the provided arguments without disabling automatic handling.
	emittedKeys        []string       // emittedKeys declares plist keys written dynamically by makeParams/appendParamsFunc beyond declared parameter keys, published through the machine-readable action catalog.
	decomp             func(action *ShortcutAction) (arguments []string)
	appIntent          appIntent
	outputType         tokenType
	defaultAction      bool // Default action for this identifier during decompilation.
	macOnly            bool
	nonMacOnly         bool
	minVersion         float64
	minVersionString   string
	maxVersion         float64
	maxVersionString   string
	platformVersions   map[string]schema.PlatformVersionBounds
	builtin            bool   // builtin is based on if the action was in the actions map when it was first initialized.
	official           bool   // Only the official compiler declares it (official_actions.go).
	includeCategory    string // Standard action include category ('actions/<cat>') that declared this definition; "" for builtin/Go-defined actions and basic actions that never require an include.
}

var enumerations = map[string][]string{
	// Native App Intent case identifiers; observed sources are in testdata/apple-app-intents-native.
	"appleBookTheme":                        {"lightMode", "darkMode", "theme1", "theme2", "theme3", "theme4", "theme5", "theme6"},
	"appleAppIntentChangeOperation":         {"disable", "enable", "toggle"},
	"appleBooksCollection":                  {"libraryAll", "wantToRead", "finished", "books", "audiobooks", "pdfs", "mySamples", "downloaded"},
	"appleBookPageDirection":                {"next", "previous"},
	"openWeatherAirQualityPosition":         {"details", "top"},
	"openWeatherConditionSpecificCondition": {"conditions", "humidity", "precipitation", "pressure", "uvi", "visibility", "wind"},
	"openWeatherConditionTemperatureKind":   {"actual", "apparent"},
	"openPrintCenterTarget":                 {"launch"},
	"appleFinderLibrary":                    {"Library"},
	"messageSortProperty":                   {"Random", "body", "date", "isRead", "subject"},
	"conversationSortProperty":              {"Random", "dateLastActive", "displayName"},
	"alarmSortProperty":                     {"Random", "hours", "label"},
	"bookTargetMode":                        {"mostRecent", "specific"},
	"remindersListKind":                     {"groceries", "standard"},
	"appleBooksView":                        {"home", "library", "bookStore", "audiobookStore", "search", "manga"},
	"appleNotesEmphasisColor":               {"body", "purple", "pink", "orange", "mint", "blue"},
	"appleNotesFolderView":                  {"galleryView", "listView"},
	"appleNotesSetting":                     {"autoConvertToTag", "autoSortCheckedItems", "localAccount", "mentionNotifications", "resumeLastQuickNote"},
	"appleNotesView":                        {"attachmentBrowser", "folderList"},
	"appleNotesParagraphStyle":              {"title", "heading", "subheading", "body", "fixedWidth", "caption", "listBullet", "listDash", "listNumbered", "listTodo"},
	"appleNotesTopLevelFolder":              {"callNotes", "mathNotes", "quickNotes", "sharedWithYou"},
	"appleCalculatorView":                   {"app"},
	"appleVoiceMemoPlaybackSetting":         {"enhanceRecording", "skipSilence", "studioVoice"},
	"measurementUnitType":                   {"Acceleration", "Angle", "Area", "Concentration Mass", "Dispersion", "Duration", "Electric Charge", "Electric Current", "Electric Potential Difference", "Electric Resistance", "V Electric Resistance", "Energy", "Frequency", "Fuel Efficiency", "Illuminance", "Information Storage", "Length", "Mass", "Power", "Pressure", "Speed", "Temperature", "Volume"},
	"inputType":                             {"Text", "Number", "URL", "Date", "Time", "Date and Time"},
	"appSplitRatio":                         {"half", "thirdByTwo", "½ + ½", "⅔ + ⅓"},
	"sortOrder":                             {"asc", "desc"},
	"windowSorting":                         {"Title", "App Name", "Width", "Height", "X Position", "Y Position", "Window Index", "Name", "Random"},
	"fileLabel":                             {"none", "red", "orange", "yellow", "green", "blue", "purple", "gray"},
	"filesSortBy":                           {"File Size", "File Extension", "Creation Date", "File Path", "Last Modified Date", "Name", "Random"},
	"fileOrderings":                         {"Smallest First", "Biggest First", "Latest First", "Oldest First", "A to Z", "Z to A"},
	"Acceleration":                          {"m/s²", "g-force"},
	"Angle":                                 {"degrees", "arcminutes", "arcseconds", "radians", "grad", "revolutions"},
	"Area":                                  {"Mm²", "square kilometers", "square meters", "square centimeters", "mm²", "um²", "nm²", "square inches", "square feet", "square yards", "square miles", "acres", "a", "hectares"},
	"Concentration Mass":                    {"g/L", "mg/dL", "µg/m³"},
	"Dispersion":                            {"ppm"},
	"Duration":                              {"milliseconds", "microseconds", "nanoseconds", "ps", "seconds", "minutes", "hours"},
	"Electric Charge":                       {"C", "MAh", "kAh", "Ah", "mAh", "µAh"},
	"Electric Current":                      {"MA", "kA", "amp", "mA", "µA"},
	"Electric Potential Difference":         {"MV", "kV", "volt", "mV", "µV"},
	"Electric Resistance":                   {"MΩ", "kΩ", "ohm", "mΩ", "µΩ"},
	"Energy":                                {"kJ", "joule", "kcal", "cal", "kWh"},
	"Frequency":                             {"tHz", "GHz", "MHz", "kHz", "Hz", "mHz", "µHz", "nHz", "fps"},
	"Fuel Efficiency":                       {"L/100km", "mpg"},
	"Illuminance":                           {"lux"},
	"Information Storage":                   {"B", "KB", "MB", "GB", "TB", "PB", "EB", "ZB", "YB"},
	"Length":                                {"Mm", "km", "hm", "dam", "m", "dm", "cm", "mm", "µm", "nm", "pm", "in", "ft", "yd", "mi", "smi", "ly", "nmi", "fathom", "furlong", "au", "parsec"},
	"Mass":                                  {"kg", "gram", "dg", "cg", "mg", "µg", "ng", "pg", "oz", "lb", "stone", "t", "ton", "carat", "oz t", "slug"},
	"Power":                                 {"TW", "GW", "MW", "kW", "watt", "mW", "µW", "nW", "pw", "fw", "hp"},
	"Pressure":                              {"N/m²", "GPa", "MPa", "kPa", "hPa", "\" Hg", "bar", "mbar", "mm Hg", "psi"},
	"Speed":                                 {"m/s", "km/hr", "mi/hr", "kn"},
	"Temperature":                           {"K", "ºC", "ºF"},
	"Volume":                                {"ML", "kL", "liter", "dL", "cL", "mL", "km³", "m³", "dm³", "cm³", "mm³", "in³", "ft³", "yd³", "mi³", "acre ft", "bushel", "tsp", "tbsp", "fl oz", "pt", "qt", "Imp gal", "mcup"},
	"fileOrderBy":                           {"Smallest First", "Biggest First", "Latest First", "Oldest First", "A to Z", "Z to A"},
	"imagePlaygroundStyle":                  {"animation", "illustration", "sketch", "chatgpt", "chatgpt_oil_painting", "chatgpt_watercolor", "chatgpt_vector", "chatgpt_anime", "chatgpt_print"},
	"saveToPlaygroundBehavior":              {"always", "askWhenRun", "never"},
	"focusModes":                            {"Do Not Disturb", "Personal", "Work", "Sleep", "Driving"},
	"focusUntil":                            {"Turned Off", "Time", "I Leave", "Event Ends"},
}

// forkEnumExtensions augments upstream-declared enums with confirmed Apple
// Shortcuts runtime choices without mutating upstream actions/*.cherri files.
var forkEnumExtensions = map[string][]string{
	"timeBetweenDatesUnit": {"Total Time"},
	"contactDetail": {
		"Phone Numbers",
		"Phone Number",
		"Email Addresses",
		"Email Address",
		"Street Addresses",
		"URLs",
		"Notes",
		"Relationship to Me",
		"Contact Photo",
		"File Size",
	},
}

func extendForkEnumeration(identifier string) {
	extras, ok := forkEnumExtensions[identifier]
	if !ok {
		return
	}
	existing := enumerations[identifier]
	for _, item := range extras {
		if !slices.Contains(existing, item) {
			existing = append(existing, item)
		}
	}
	enumerations[identifier] = existing
}

var actionIndex int

// setCurrentAction sets the current action identifier and definition for use between functions.
func setCurrentAction(identifier string, definition *actionDefinition) {
	currentAction.previewSourceOrigin = nil
	currentAction.identifier = identifier
	currentAction.definition = *definition
	if nativeLegacyDocument != nil {
		currentAction.sourceDocument = nativeLegacyOriginAt(lineIdx)
		currentAction.embeddedAsset = nil
	}
}

func saveCurrentAction() {
	savedAction = currentAction
}

func restoreCurrentAction() {
	currentAction = savedAction
}

// undefinable checks if the current action cannot be defined using only Cherri because of the way it is defined.
func undefinable() bool {
	if currentAction.definition.appendParamsFunc != nil {
		var addedParams = currentAction.definition.appendParamsFunc([]actionArgument{})
		if len(addedParams) == 0 {
			return true
		}
	}

	return currentAction.definition.builtin || currentAction.definition.makeParams != nil || currentAction.definition.check != nil || currentAction.definition.decomp != nil || currentAction.definition.appIntent != emptyAppIntent
}

// ActionEmissionContext encapsulates the canonical action identifier, definition, arguments,
// and reference context for shared action emission without mutating unrelated global state.
type ActionEmissionContext struct {
	Identifier string
	Definition actionDefinition
	Arguments  []actionArgument
	Reference  *WFActionReference
}

// EvaluateActionEmission evaluates an ActionEmissionContext using the canonical action parameter
// builder while restoring any transient currentAction state on return.
func EvaluateActionEmission(ctx ActionEmissionContext) (string, map[string]any) {
	saveCurrentAction()
	defer restoreCurrentAction()
	currentAction.identifier = ctx.Identifier
	currentAction.definition = ctx.Definition
	ident := getFullActionIdentifier()
	params := getActionParameters(ctx.Arguments)
	return ident, attachReferenceToParams(params, ctx.Reference)
}

// makeAction builds an action based on its actionDefinition and adds it to the shortcut.
func makeAction(arguments []actionArgument, reference *WFActionReference) {
	if isDebugStdlibMacro(currentAction.identifier) {
		params := getActionParameters(arguments)
		var outputUUID, outputName string
		if reference != nil {
			outputUUID = reference.UUID
			outputName = reference.CustomOutputName
		}
		macroName := currentAction.identifier
		expanded, err := resolveCompilerMacroCall(macroName, params, shortcut.WFWorkflowActions, outputUUID, outputName, legacyActiveBuildProfile)
		if err != nil {
			exit(err.Error())
		}
		if legacyActiveBuildProfile != BuildProfileRelease && debugMacroRequestsDates(macroName, params) {
			withDates, inserted, backfillErr := backfillDebugLogDates(shortcut.WFWorkflowActions)
			if backfillErr != nil {
				exit(backfillErr.Error())
			}
			shortcut.WFWorkflowActions = withDates
			actionIndex += inserted
		}
		if legacyActiveBuildProfile != BuildProfileRelease && debugExportRequestsLabelStorage(macroName, params) {
			withLabels, inserted, backfillErr := backfillDebugLogLabels(shortcut.WFWorkflowActions)
			if backfillErr != nil {
				exit(backfillErr.Error())
			}
			shortcut.WFWorkflowActions = withLabels
			actionIndex += inserted
		}
		if legacyActiveBuildProfile != BuildProfileRelease && debugMacroRequestsLabels(macroName, params) {
			withLabels, inserted, backfillErr := backfillDebugLabelContext(shortcut.WFWorkflowActions)
			if backfillErr != nil {
				exit(backfillErr.Error())
			}
			shortcut.WFWorkflowActions = withLabels
			actionIndex += inserted
		}
		recordDebugExpandedActions(macroName, len(shortcut.WFWorkflowActions), expanded)
		shortcut.WFWorkflowActions = append(shortcut.WFWorkflowActions, expanded...)
		actionIndex += len(expanded)
		return
	}
	isRawAction := currentAction.identifier == "rawAction"
	var rawEnvelope map[string]any
	hasEnvelope := false
	if isRawAction {
		var envelopeErr error
		rawEnvelope, hasEnvelope, envelopeErr = rawLegacyActionEnvelope(arguments)
		if envelopeErr != nil {
			exit(envelopeErr.Error())
		}
		if hasEnvelope && reference != nil && (reference.UUID != "" || reference.CustomOutputName != "") {
			exit("NATIVE_ACTION_ENVELOPE_BINDING: exact Legacy envelopes require an explicit rawRef consumer")
		}
	}
	hasExplicitRawPlist := false
	if isRawAction && len(arguments) > 0 {
		if rawIdent, ok := getArgValue(arguments[0]).(string); ok {
			currentAction.definition.overrideIdentifier = rawIdent
		}
		if len(arguments) >= 2 {
			if _, ok := arguments[1].value.(rawPlistDict); ok {
				hasExplicitRawPlist = true
			}
		}
	}
	actionIndex++
	// Determine identifier
	var ident = getFullActionIdentifier()
	// Observe the ordinary writer only. Callback/translated/raw/macro output
	// does not gain an inverse edit from a source span.
	origin := currentAction.previewSourceOrigin
	capturePreview := legacyPreviewSource != nil && origin != nil && !isRawAction &&
		currentAction.definition.check == nil && currentAction.definition.appendParamsFunc == nil &&
		currentAction.definition.makeParams == nil
	var writes []previewParameterWrite
	var observe func(int, string)
	if capturePreview {
		observe = func(position int, key string) {
			writes = append(writes, previewParameterWrite{position: position, key: key})
		}
	}
	var params = getActionParametersWithOrigins(arguments, observe)
	if isRawAction {
		if exactActionParamsPresence == nil {
			exactActionParamsPresence = make(map[int]bool)
		}
		if hasEnvelope {
			_, hasExplicitRawPlist = rawEnvelope["WFWorkflowActionParameters"]
		}
		exactActionParamsPresence[len(shortcut.WFWorkflowActions)] = hasExplicitRawPlist
	}
	// Additionally add the output name and UUID of this action if provided
	params = attachReferenceToParams(params, reference)
	if !isRawAction {
		if err := ensureGeneratedClipboardIdentity(ident, params, "", shortcut.WFWorkflowActions); err != nil {
			exit(err.Error())
		}
	}
	addAction(ident, params)
	if capturePreview {
		legacyPreviewRememberCall(origin, params, ident, writes)
	}
	if !isRawAction {
		last := len(shortcut.WFWorkflowActions) - 1
		debugMarkLegacyAction(&shortcut.WFWorkflowActions[last], currentAction.identifier, currentAction.definition.outputType, arguments, shortcut.WFWorkflowActions[:last])
	}
	if hasEnvelope {
		shortcut.WFWorkflowActions[len(shortcut.WFWorkflowActions)-1].rawNativeEnvelope = rawEnvelope
	}
}

// getFullActionIdentifier determines the full identifier of currentAction.definition.
func getFullActionIdentifier() (ident string) {
	if currentAction.definition.overrideIdentifier != "" {
		return currentAction.definition.overrideIdentifier
	}

	ident = "is.workflow.actions"
	if currentAction.definition.appIdentifier != "" {
		ident = currentAction.definition.appIdentifier
	}
	if currentAction.definition.identifier != "" {
		ident = fmt.Sprintf("%s.%s", ident, currentAction.definition.identifier)
	} else {
		ident = fmt.Sprintf("%s.%s", ident, strings.ToLower(currentAction.identifier))
	}
	return
}

// getActionIdentifier determines the identifier of currentAction.definition.
func getActionIdentifier() (ident string) {
	if currentAction.definition.appIdentifier != "" {
		ident = fmt.Sprintf("%s.", currentAction.definition.appIdentifier)
	}
	if currentAction.definition.identifier != "" {
		ident = fmt.Sprintf("%s%s", ident, currentAction.definition.identifier)
	} else {
		ident = fmt.Sprintf("%s%s", ident, strings.ToLower(currentAction.identifier))
	}
	return
}

var emptyAppIntent = appIntent{}

// getActionParameters creates the actions' parameters by injecting the values of the arguments into the defined parameters.
func getActionParameters(arguments []actionArgument) map[string]any {
	return getActionParametersWithOrigins(arguments, nil)
}

// The optional observer records only writes made by the ordinary argument
// serializer. It does not change values, native keys or custom-builder output.
func getActionParametersWithOrigins(arguments []actionArgument, observe func(int, string)) map[string]any {
	resolveQuestionArgs(arguments)

	var params = make(map[string]any)
	if currentAction.definition.appendParamsFunc != nil {
		maps.Copy(params, currentAction.definition.appendParamsFunc(arguments))
	}
	if len(currentAction.definition.appendParams) != 0 {
		maps.Copy(params, currentAction.definition.appendParams)
	}
	if currentAction.definition.appIntent != emptyAppIntent {
		maps.Copy(params, appIntentDescriptor(currentAction.definition.appIntent))
	}
	if currentAction.definition.makeParams != nil {
		maps.Copy(params, currentAction.definition.makeParams(arguments))
		return params
	}
	if currentAction.definition.parameters != nil {
		if len(arguments) == 0 {
			return params
		}
		makeActionParamsWithOrigins(arguments, params, observe)
	}

	return params
}

// Builder-owned values are consumed by their original appendParamsFunc. Share
// this existing boundary with Legacy argument preparation so a mode/data field
// is not changed before its builder distinguishes those meanings.
func canonicalParameterUsesAutomaticEncoding(identifier string, parameter parameterDefinition) bool {
	return parameter.key != "" &&
		!((identifier == "editEvent" || identifier == "editReminder") && parameter.name == "newValue")
}

func makeActionParams(arguments []actionArgument, params map[string]any) {
	makeActionParamsWithOrigins(arguments, params, nil)
}

func makeActionParamsWithOrigins(arguments []actionArgument, params map[string]any, observe func(int, string)) {
	if expanded := messageSearchArguments(currentAction.identifier, arguments); len(expanded) != len(arguments) {
		arguments = expanded
		observe = nil // neither generated parameter represents a direct edit to the query
	}
	var argumentsSize = len(arguments)
	if currentAction.identifier == "makeGIF" {
		params["WFMakeGIFActionLoopEnabled"] = !appleSupplied(arguments, 2)
		params["WFMakeGIFActionAutoSize"] = !appleSupplied(arguments, 3) && !appleSupplied(arguments, 4)
	}
	for i, param := range currentAction.definition.parameters {
		if argumentsSize <= i {
			return
		}
		if arguments[i].valueType == Nil {
			continue
		}
		if !canonicalParameterUsesAutomaticEncoding(currentAction.identifier, param) {
			continue
		}
		if currentAction.identifier == "encodeVideo" && param.key == "WFMediaCustomSpeed" {
			writeVideoSpeed(arguments, params)
			continue
		}
		if value, handled := appleLiteralValue(getFullActionIdentifier(), param.key, arguments[i]); handled {
			params[param.key] = value
			continue
		}
		// A translated enum is not a direct source-to-wire preview edit origin.
		if value, handled := canonicalArchiveFormatValue(getFullActionIdentifier(), param, arguments[i]); handled {
			params[param.key] = value
			continue
		}
		if observe != nil {
			observe(i, param.key)
		}

		if arguments[i].valueType == Reference {
			params[param.key] = references[arguments[i].value.(string)]
			continue
		}

		if value, handled := canonicalDateFieldValue(getFullActionIdentifier(), param.key, arguments[i]); handled {
			params[param.key] = value
			continue
		}

		if value, handled := canonicalWordPressCustomFieldsValue(param, arguments[i]); handled {
			params[param.key] = value
			continue
		}

		if param.key == "WFContentItemFilter" {
			val := arguments[i].value
			if vv, ok := val.(varValue); ok {
				if vMap, isMap := vv.value.(map[string]any); isMap {
					val = vMap
				} else if strIdent, isStr := vv.value.(string); isStr {
					if realVar, found := variables[strIdent]; found {
						val = realVar.value
					}
				}
			}
			filt, comp := buildContentItemFilter(val)
			if appleEntityFinder(currentAction.identifier) {
				comp = appleFinderCompound(val)
			}
			params["WFContentItemFilter"] = filt
			if comp != "" {
				params["WFCompoundType"] = comp
			}
			continue
		}

		if param.key == "WFContentItemLimitNumber" {
			if arguments[i].value != nil && arguments[i].valueType != Nil {
				params["WFContentItemLimitEnabled"] = true
			}
		}

		if param.validType == Variable {
			if vv, ok := arguments[i].value.(varValue); ok {
				params[param.key] = variableValue(vv)
			} else {
				params[param.key] = argumentValue(arguments, i)
			}
		} else {
			params[param.key] = argumentValue(arguments, i)
		}
	}
	if currentAction.identifier == "calculate" {
		if op, found := params["WFScientificMathOperand"]; found {
			params["WFMathOperand"] = op
		}
	}
}

// addStdAction is an alias of addAction that simply prepends the shortcuts bundle identifier to ident.
func addStdAction(ident string, params map[string]any) {
	addAction(fmt.Sprintf("is.workflow.actions.%s", ident), params)
}

// addAction adds an action to the shortcut.
func addAction(identifier string, params map[string]any) {
	shortcut.WFWorkflowActions = append(shortcut.WFWorkflowActions,
		ShortcutAction{
			WFWorkflowActionIdentifier: identifier,
			WFWorkflowActionParameters: params,
		},
	)
}

// checkAction checks the parsed arguments provided for an action and if it can be used based on definitions set.
// If an action has a check function defined, this will be called and provided the parsed arguments.
func checkAction() {
	checkAppleCall(currentAction.identifier, currentAction.arguments)
	if len(currentAction.definition.parameters) > 0 {
		checkRequiredArgs()
	}
	if currentAction.definition.check != nil {
		currentAction.definition.check(currentAction.arguments, &currentAction.definition)
	}

	checkActionVersion()
	checkMacActionUsage()
}

func checkActionVersion() {
	targetVer := iosVersionString
	if targetVer == "" {
		targetVer = fmt.Sprintf("%g", iosVersion)
	}

	minVer := currentAction.definition.minVersionString
	if minVer == "" && currentAction.definition.minVersion != 0 {
		minVer = fmt.Sprintf("%g", currentAction.definition.minVersion)
	}
	if minVer != "" && schema.CompareVersions(minVer, targetVer) > 0 {
		parserError(
			fmt.Sprintf("Action '%s()' is not available in set minimum version '%s'", currentAction.identifier, targetVer),
		)
	}

	maxVer := currentAction.definition.maxVersionString
	if maxVer == "" && currentAction.definition.maxVersion != 0 {
		maxVer = fmt.Sprintf("%g", currentAction.definition.maxVersion)
	}
	if maxVer != "" {
		if schema.CompareVersions(maxVer, targetVer) < 0 {
			parserError(
				fmt.Sprintf("Action '%s()' is not available in set minimum version '%s'", currentAction.identifier, targetVer),
			)
		} else {
			parserWarning(fmt.Sprintf("Action '%s()' has been deprecated as it was removed or significantly modified.", currentAction.identifier))
		}
	}
}

func checkMacActionUsage() {
	if isMac, found := definitions["mac"]; found {
		if !isMac.(bool) && currentAction.definition.macOnly {
			parserError(
				fmt.Sprintf("macOS action '%s()' in non-macOS Shortcut.", currentAction.identifier),
			)
		} else if isMac.(bool) && currentAction.definition.nonMacOnly {
			parserError(
				fmt.Sprintf("Non-macOS action '%s()' in macOS-only Shortcut.", currentAction.identifier),
			)
		}
	}
}

func checkInfiniteArgs(startIdx int) {
	for i, arg := range currentAction.arguments {
		if i < startIdx {
			continue
		}
		if arg.valueType == Nil && !currentAction.definition.parameters[startIdx].optional {
			checkNilInput(currentAction.identifier, "Missing required repeated argument")
		}
		parameter := &currentAction.definition.parameters[startIdx]
		// Canonical V2 references already carry the complete producer identity.
		// Repeated text inputs use the same descriptor-capable token serializer
		// as ordinary text parameters; do not reinterpret a display name as a
		// Legacy source variable. Literal and enum boundaries remain checked.
		if parameter.validType == String && !parameter.literal && parameter.enum == "" && arg.valueType == Variable {
			if reference, ok := arg.value.(varValue); ok && reference.descriptor != nil {
				continue
			}
		}
		checkArg(parameter, &arg)
	}
}

// checkRequiredArgs checks if all required arguments for an action have a value.
func checkRequiredArgs() {
	for i, param := range currentAction.definition.parameters {
		if param.infinite {
			checkInfiniteArgs(i)
			continue
		}
		if implicitBookMode(currentAction.identifier, currentAction.arguments) && param.key == "mode" {
			continue
		}
		if !param.optional && param.defaultValue == nil && (len(currentAction.arguments) <= i || currentAction.arguments[i].valueType == Nil) {
			var argIndex = i + 1
			var suffix string
			switch argIndex {
			case 1:
				suffix = "st"
			case 2:
				suffix = "nd"
			case 3:
				suffix = "rd"
			default:
				suffix = "th"
			}
			missing := fmt.Sprintf("Missing required %d%s argument '%s'.", argIndex, suffix, param.name)
			if i >= len(currentAction.arguments) {
				parserError(missing + "\n" + generateActionDefinition(param, true))
			}
			checkNilInput(currentAction.identifier, missing)
		}
	}
}

func getEnum(identifier string) []string {
	if enumerations[identifier] == nil {
		return []string{}
	}

	return enumerations[identifier]
}

// checkEnum checks an argument value against a string slice.
func checkEnum(param *parameterDefinition, argument *actionArgument) {
	var value = getArgValue(*argument)
	if value == nil || reflect.TypeOf(value).Kind() != reflect.String || argument.valueType == Question {
		return
	}
	if enumerations[param.enum] == nil {
		parserError(fmt.Sprintf("Undefined enum '%s'", param.enum))
	}
	if argument.valueType == Variable {
		return
	}
	if !slices.Contains(enumerations[param.enum], value.(string)) {
		parserError(
			fmt.Sprintf(
				"Invalid value '%s' for argument '%s'.\n\n%s",
				value,
				param.name,
				generateActionDefinition(*param, true),
			),
		)
	}
}

// realVariableValue recurses to get the real value of a variable given its name.
func realVariableValue(identifier string, lastValueType tokenType) (variableValue varValue) {
	if _, global := globals[identifier]; global {
		variableValue = globals[identifier]
		return
	}
	var front = strings.Split(identifier, "[")[0]
	if _, found := variables[front]; !found {
		parserError(fmt.Sprintf("Variable or Global '%s' does not exist", identifier))
	}
	var argValueType = variables[front].valueType
	var value = variables[front].value
	if strings.Contains(identifier, "[") {
		keyStart := strings.Index(identifier, "[")
		keyEnd := strings.LastIndex(identifier, "]")
		if keyStart != -1 && keyEnd > keyStart {
			key := identifier[keyStart+1 : keyEnd]
			key = strings.Trim(key, "'\"")
			if dictMap, ok := value.(map[string]any); ok {
				if val, foundKey := dictMap[key]; foundKey {
					switch v := val.(type) {
					case string:
						return varValue{
							variableType: "Variable",
							valueType:    String,
							value:        v,
							constant:     variables[front].constant,
						}
					case float64:
						return varValue{
							variableType: "Variable",
							valueType:    Float,
							value:        v,
							constant:     variables[front].constant,
						}
					case bool:
						return varValue{
							variableType: "Variable",
							valueType:    Bool,
							value:        v,
							constant:     variables[front].constant,
						}
					case map[string]any:
						return varValue{
							variableType: "Variable",
							valueType:    Dict,
							value:        v,
							constant:     variables[front].constant,
						}
					case []any:
						return varValue{
							variableType: "Variable",
							valueType:    Arr,
							value:        v,
							constant:     variables[front].constant,
						}
					}
				}
			}
			return varValue{
				variableType: "Variable",
				valueType:    Variable,
				value:        identifier,
				constant:     false,
			}
		}
	}
	if argValueType == Variable {
		if lastValueType == Variable {
			return variables[front]
		}
		if value != nil {
			if vv, ok := value.(varValue); ok && vv.getAs != "" {
				resolved := realVariableValue(vv.value.(string), argValueType)
				if dictMap, isMap := resolved.value.(map[string]any); isMap {
					if val, foundKey := dictMap[vv.getAs]; foundKey {
						switch v := val.(type) {
						case string:
							return varValue{
								variableType: "Variable",
								valueType:    String,
								value:        v,
								constant:     resolved.constant,
							}
						case float64:
							return varValue{
								variableType: "Variable",
								valueType:    Float,
								value:        v,
								constant:     resolved.constant,
							}
						case bool:
							return varValue{
								variableType: "Variable",
								valueType:    Bool,
								value:        v,
								constant:     resolved.constant,
							}
						case map[string]any:
							return varValue{
								variableType: "Variable",
								valueType:    Dict,
								value:        v,
								constant:     resolved.constant,
							}
						case []any:
							return varValue{
								variableType: "Variable",
								valueType:    Arr,
								value:        v,
								constant:     resolved.constant,
							}
						}
					}
				}
				return varValue{
					variableType: "Variable",
					valueType:    Variable,
					value:        vv.value.(string) + "['" + vv.getAs + "']",
					constant:     false,
				}
			}
			variableValue = realVariableValue(value.(varValue).value.(string), argValueType)
		}
	} else {
		variableValue = variables[front]
	}
	return
}

func checkTypeTransform(valueType tokenType) tokenType {
	if valueType == Expression {
		valueType = Integer
	}

	return valueType
}

func isNumericOrTextImageParamKey(key string) bool {
	switch key {
	case "WFImageResizeWidth",
		"WFImageResizeHeight",
		"WFImageResizePercentage",
		"WFImageResizeLength",
		"WFImageCropWidth",
		"WFImageCropHeight",
		"WFImageCropX",
		"WFImageCropY",
		"WFImageWidth",
		"WFImageHeight",
		"WFImageX",
		"WFImageY",
		"WFRotation",
		"WFOverlayImageOpacity",
		"WFMaskCornerRadius":
		return true
	default:
		return false
	}
}

// isAttachmentCapableTextParam describes imported native attachment shapes.
// It is not the default authored Text encoder; variableTypes alone cannot
// determine whether a parameter uses an attachment or token-string envelope.
func isAttachmentCapableTextParam(actionIdent string, paramKey string) bool {
	if isTrelloEnumParameter(actionIdent, paramKey) || isEvernoteEnumParameter(actionIdent, paramKey) || isWordPressStringStateParameter(actionIdent, paramKey) || isReadingPublishingStringStateParameter(actionIdent, paramKey) || isContentDeliveryStringStateParameter(actionIdent, paramKey) || isAppleMailWorkflowEnumParameter(actionIdent, paramKey) || isAppleMapsTransportationParameter(actionIdent, paramKey) || isAppleSafariViewParameter(actionIdent, paramKey) {
		return true
	}
	if isImgurEnumParameter(actionIdent, paramKey) {
		return true
	}
	if isNumericOrTextImageParamKey(paramKey) {
		return true
	}
	ident := strings.TrimPrefix(actionIdent, "is.workflow.actions.")
	switch ident {
	case "text.split", "text.changecase", "correctspelling":
		return paramKey == "text"
	case "openurl", "detect.link":
		return paramKey == "WFInput"
	case "geturlcomponent":
		return paramKey == "WFURL"
	case "url.expand":
		return paramKey == "URL"
	}
	return false
}

// typeCheck is used to check the types of arguments given for actions.
func typeCheck(param *parameterDefinition, argument *actionArgument) {
	var argValueType = checkTypeTransform(argument.valueType)
	var argVal = argument.value
	switch {
	case argValueType == Action:
		validActionOutput(param, argVal)
		return
	case argValueType == Variable:
		var identifier = argVal.(varValue).value.(string)
		if strings.Contains(identifier, "[") || argVal.(varValue).getAs != "" {
			return
		}
		var getVar = realVariableValue(identifier, String)
		argValueType = checkTypeTransform(getVar.valueType)
		argVal = getVar.value
		if argValueType == Action {
			validActionOutput(param, argVal)
			return
		}
		if argValueType != param.validType && param.validType != Variable && getVar.variableType != Ask {
			if argValueType == Date && param.validType == String {
				return
			}
			if (argValueType == String && param.validType == RawString) || (argValueType == RawString && param.validType == String) {
				return
			}
			if (argValueType == Float && param.validType == Integer) || (argValueType == Integer && param.validType == Float) {
				return
			}
			if (argValueType == Integer || argValueType == Float || argValueType == Bool || argValueType == Expression) && param.validType == String {
				return
			}
			if (argValueType == String && param.validType == Dict) || (argValueType == Dict && param.validType == String) {
				return
			}
			if (argValueType == Arr && param.validType == String) || (argValueType == String && param.validType == Arr) {
				return
			}
			if !getVar.constant || argValueType == Nil || argValueType == "" || getVar.value == nil {
				return
			}
			parserError(fmt.Sprintf("Invalid variable value %v (%s) for argument '%s' (%s).\n%s",
				argVal,
				argValueType,
				param.name,
				param.validType,
				generateActionDefinition(*param, false),
			))
		}
	case argValueType == Question:
	case argValueType == Nil:
	case argValueType == Reference:
	case param.validType == Variable:
	case (param.validType == String && argument.valueType == RawString) || (param.validType == RawString && argument.valueType == String):
	case param.key == "WFContentItemFilter" && (argument.valueType == Dict || argument.valueType == Arr):
	case param.name == "defaultValue":
	case param.name == "multiline" && argument.valueType == Bool:
	case param.validType == String && (argValueType == Integer || argValueType == Float) && isNumericOrTextImageParamKey(param.key):
	case argValueType != param.validType:
		if (argValueType == Float && param.validType == Integer) || (argValueType == Integer && param.validType == Float) {
			return
		}
		if argValueType == String {
			argVal = "\"" + argVal.(string) + "\""
		}
		parserError(fmt.Sprintf("Invalid value %v (%s) for argument '%s' (%s).\n%s",
			argVal,
			argValueType,
			param.name,
			param.validType,
			generateActionDefinition(*param, false),
		))
	}
}

// validActionOutput checks the output of an action in the case that the output has been assigned to a variable.
func validActionOutput(param *parameterDefinition, value any) {
	var actionIdent = value.(action).ident
	if action, found := actions[actionIdent]; found {
		var actionOutputType = action.outputType
		if actionOutputType == "" {
			return
		}
		if actionOutputType != param.validType && param.validType != Variable && actionOutputType != Variable {
			if param.validType == String || actionOutputType == Date {
				return
			}
			if (actionOutputType == Dict && param.validType == Arr) || (actionOutputType == Arr && param.validType == Dict) {
				return
			}
			if (actionOutputType == String && param.validType == Dict) || (actionOutputType == Dict && param.validType == String) {
				return
			}
			parserError(fmt.Sprintf("Invalid variable value of action '%v' (%s) for argument '%s' (%s).\n%s",
				actionIdent+"()",
				actionOutputType,
				param.name,
				param.validType,
				generateActionDefinition(*param, false),
			))
		}
	}
}

// getArgValue recurses to find the actual value of an argument
// in the case that the argument is a variable.
func getArgValue(argument actionArgument) any {
	if argument.valueType != Variable {
		return argument.value
	}
	if argument.value == nil {
		return nil
	}

	var identifier = argument.value.(varValue).value.(string)
	if _, found := variables[identifier]; !found {
		return argument.value
	}
	if variables[identifier].valueType == Variable {
		return getArgValue(actionArgument{
			valueType: variables[identifier].valueType,
			value:     variables[identifier].value,
		})
	}
	return variables[identifier].value
}

// checkArg checks to ensure the collected argument for the current action is valid.
func checkArg(param *parameterDefinition, argument *actionArgument) {
	// Reject scalar literals before Legacy can lift them into references.
	if currentAction.identifier == "setBackgroundSoundsTimer" && (param.key == "duration" || param.key == "endInterval") {
		checkTimerReference(*argument)
	}
	checkTrelloReferenceArgument(*param, *argument)
	checkEvernoteReferenceArgument(*param, *argument)
	checkWordPressReferenceArgument(*param, *argument)
	checkReadingPublishingReferenceArgument(*param, *argument)
	checkContentDeliveryReferenceArgument(*param, *argument)
	checkAppleMailWorkflowReferenceArgument(*param, *argument)
	checkAppleMapsNavigationReferenceArgument(*param, *argument)
	checkAppleSafariWorkflowReferenceArgument(*param, *argument)
	checkApplePreviewWorkflowReferenceArgument(*param, *argument)
	checkAppleFreeformWorkflowReferenceArgument(*param, *argument)
	checkAppleShortcutsWorkflowReferenceArgument(*param, *argument)
	checkAppleNotesWorkflowReferenceArgument(*param, *argument)
	checkAppleVoiceMemosWorkflowReferenceArgument(*param, *argument)
	checkAppleJournalWorkflowReferenceArgument(*param, *argument)
	checkAppleBooksWorkflowReferenceArgument(*param, *argument)
	if argument.valueType == Variable && argument.value == Ask {
		return
	}

	if argument.valueType == Reference && !param.ref {
		parserError(fmt.Sprintf("Reference '%s' not allowed for argument '%s'.\n%s", argument.value, param.name, generateActionDefinition(*param, false)))
	}

	if param.enum != "" {
		checkEnum(param, argument)
	}

	typeCheck(param, argument)

	if param.literal {
		checkLiteralValue(param, argument)
	}

	var realValue = getArgValue(*argument)
	var stringDefaultValue = fmt.Sprintf("%s", param.defaultValue)
	if param.defaultValue != nil && stringDefaultValue == realValue {
		parserWarning(
			fmt.Sprintf(
				"Value for action argument '%s' is the same as the default value.\n%s",
				param.name,
				generateActionDefinition(*param, false),
			),
		)
	}
}

// resolveQuestionArgs points an import question to its action's final index and sets its
// argument value. Must run at generation time: parse-time action counts don't account for
// function header injection or control flow actions.
func resolveQuestionArgs(arguments []actionArgument) {
	for i := range arguments {
		if arguments[i].valueType != Question || i >= len(currentAction.definition.parameters) {
			continue
		}
		var identifier = arguments[i].value.(string)
		if question, found := questions[identifier]; found {
			question.parameter = currentAction.definition.parameters[i].key
			question.actionIndex = len(shortcut.WFWorkflowActions)
			// The selector is fixed to Library. Only a Text producer has an
			// editable parameter for the query nested inside the predicate.
			if len(arguments) == 1 && messageSearchProperty(currentAction.identifier) != "" {
				question.parameter = "WFTextActionText"
				var salt = "question:" + identifier
				var id = createUUID(&salt)
				addStdAction("gettext", map[string]any{"UUID": id, "WFTextActionText": question.defaultValue})
				actionIndex++
				arguments[i] = actionArgument{valueType: String, value: WFTextTokenString{
					WFSerializationType: "WFTextTokenString",
					Value: WFTextTokenStringValue{String: ObjectReplaceCharStr, AttachmentsByRange: map[string]Value{
						"{0, 1}": {Type: "ActionOutput", OutputUUID: id, OutputName: "Text"},
					}},
				}}
				continue
			}
			if question.defaultValue != "" {
				arguments[i].value = question.defaultValue
			} else {
				arguments[i].value = ""
			}
		}
	}
}

func checkLiteralValue(param *parameterDefinition, argument *actionArgument) {
	if contentDeliveryAcceptsRawAppLiteral(param, argument) {
		return
	}
	if argument.valueType != param.validType {
		var inlineVarSolution string
		if param.validType == String {
			inlineVarSolution = " or an inline variable reference"
		}
		parserError(fmt.Sprintf(
			"Shortcuts does not allow variable values for this argument, use a literal for the argument value%s.\n\n%s",
			inlineVarSolution,
			generateActionDefinition(*param, false),
		))
	}
}

func generateActionDefinition(focus parameterDefinition, showEnums bool) string {
	var definition strings.Builder
	definition.WriteRune('\n')
	definition.WriteString(generateActionDoc())
	definition.WriteString(generateActionCode(focus, showEnums))
	definition.WriteString(generateActionPlatform())
	definition.WriteString(generateActionVersion())

	return definition.String()
}

func generateActionVersion() (versionStr string) {
	var note string
	switch {
	case currentAction.definition.maxVersion != 0:
		note = fmt.Sprintf("Deprecated as of version %s.", formatVersionNumber(currentAction.definition.maxVersion))
	case currentAction.definition.minVersion != 0:
		note = fmt.Sprintf("Requires version %s or later.", formatVersionNumber(currentAction.definition.minVersion))
	default:
		return
	}

	return ansi(fmt.Sprintf("\n\n**%s**", note), yellow)
}

func formatVersionNumber(version float64) string {
	return strconv.FormatFloat(version, 'f', -1, 64)
}

func generateActionPlatform() (platformStr string) {
	var platform string
	if currentAction.definition.nonMacOnly {
		platform = "iOS/iPadOS"
	} else if currentAction.definition.macOnly {
		platform = "macOS"
	}
	if platform != "" {
		if args.Using("no-ansi") {
			platformStr = fmt.Sprintf("\n\n**Only supported on %s.**", platform)
		} else {
			platformStr = ansi(fmt.Sprintf("\n\nOnly supported on %s.", platform), yellow)
		}
	}
	return
}

func generateActionCode(focus parameterDefinition, showEnums bool) string {
	var actionCode strings.Builder
	if args.Using("no-ansi") {
		actionCode.WriteString("```\n")
	}

	if showEnums {
		actionCode.WriteString(generateActionParamEnums(focus))
	}

	if args.Using("debug") {
		actionCode.WriteString(generateActionDebugDefinition())
	}

	actionCode.WriteString(fmt.Sprintf("%s(", ansi(currentAction.identifier, blue, bold)))

	actionCode.WriteString(strings.Join(generateActionArguments(focus), ", "))
	actionCode.WriteRune(')')

	if currentAction.definition.outputType != "" {
		actionCode.WriteString(fmt.Sprintf(": %s", ansi(string(currentAction.definition.outputType), magenta)))
	}

	if args.Using("debug") && (currentAction.definition.appendParamsFunc != nil || currentAction.definition.appendParams != nil) {
		actionCode.WriteString(generateActionAdditionalParams())
	}

	if args.Using("no-ansi") {
		actionCode.WriteString("\n```")
	}

	return actionCode.String()
}

func generateActionArguments(focus parameterDefinition) (arguments []string) {
	for _, param := range currentAction.definition.parameters {
		if param.name == focus.name || focus.name == "" {
			arguments = append(arguments, generateActionParamDefinition(param))
		} else {
			arguments = append(arguments, ansi("...", dim))
		}
	}
	return
}

func generateActionAdditionalParams() string {
	var additionalParams = make(map[string]any)
	if len(currentAction.definition.appendParams) != 0 {
		maps.Copy(additionalParams, currentAction.definition.appendParams)
	}
	if currentAction.definition.appendParamsFunc != nil {
		var appendedParams = currentAction.definition.appendParamsFunc([]actionArgument{})
		if len(appendedParams) != 0 {
			maps.Copy(additionalParams, appendedParams)
		}
	}

	var jsonBytes, jsonErr = json.MarshalIndent(additionalParams, strings.Repeat("\t", tabLevel), "\t")
	handle(jsonErr)
	return ansi(fmt.Sprintf(" %s", string(jsonBytes)), green)
}

func generateActionDoc() string {
	var actionDoc strings.Builder
	var docTitle = currentAction.definition.doc.title
	if docTitle == "" {
		if args.Using("no-ansi") {
			docTitle = fmt.Sprintf("`%s()`", currentAction.identifier)
		} else {
			docTitle = fmt.Sprintf("%s()", currentAction.identifier)
		}
	}
	if args.Using("no-ansi") {
		actionDoc.WriteString("### ")
	}
	actionDoc.WriteString(fmt.Sprintf("%s\n", ansi(docTitle, bold, underline)))
	actionDoc.WriteRune('\n')

	if currentAction.definition.doc.warning != "" {
		if args.Using("no-ansi") {
			actionDoc.WriteString(fmt.Sprintf("{: .warning }\n%s\n\n", currentAction.definition.doc.warning))
		} else {
			actionDoc.WriteString(ansi(fmt.Sprintf("Warning: %s", currentAction.definition.doc.warning), yellow, bold, underline))
			actionDoc.WriteRune('\n')
			actionDoc.WriteRune('\n')
		}
	}

	if currentAction.definition.doc.description != "" {
		actionDoc.WriteString(fmt.Sprintf("%s\n\n", ansi(currentAction.definition.doc.description, italic)))
	}

	return actionDoc.String()
}

var usedEnums []string

func generateActionParamEnums(focus parameterDefinition) string {
	var definition strings.Builder
	usedEnums = []string{}
	for _, param := range currentAction.definition.parameters {
		if param.enum == "" || (focus.name != "" && focus.name != param.name) || slices.Contains(usedEnums, param.enum) {
			continue
		}
		definition.WriteString(ansi("enum ", orange))
		definition.WriteString(param.enum)
		definition.WriteString(ansi(" {\n", dim))
		var enumerations = getEnum(param.enum)
		var enumSize = len(enumerations)
		for i, enum := range enumerations {
			definition.WriteString(ansi(fmt.Sprintf("    '%s'", enum), orange))
			if i < enumSize+1 {
				definition.WriteString(",\n")
			}
		}
		definition.WriteString(ansi("}\n\n", dim))
		usedEnums = append(usedEnums, param.enum)
	}

	return definition.String()
}

func generateActionParamDefinition(param parameterDefinition) string {
	var definition strings.Builder
	var argType string
	if param.enum == "" {
		argType = fmt.Sprintf("%s", param.validType)
	} else {
		argType = fmt.Sprintf("%s", param.enum)
		if args.Using("debug") && param.qty {
			argType = fmt.Sprintf("#%s", argType)
		}
	}
	if param.ref {
		argType = fmt.Sprintf("&%s", argType)
	}
	if param.literal {
		argType += "!"
	}
	definition.WriteString(ansi(argType+" ", magenta))

	if param.infinite {
		definition.WriteString("...")
	}
	if param.optional || param.defaultValue != nil {
		definition.WriteRune('?')
	}
	definition.WriteString(param.name)

	if args.Using("debug") && (param.key != "" && param.key != param.name) {
		definition.WriteString(ansi(fmt.Sprintf(": '%s'", param.key), orange))
	}

	if param.defaultValue != nil {
		definition.WriteString(ansi(" = ", dim))
		var defaultValue string
		if param.validType == Quantity {
			var qtyArgs = param.defaultValue.([]actionArgument)
			defaultValue = fmt.Sprintf("qty(%d, \"%s\")", qtyArgs[0].value, qtyArgs[1].value)
		} else if reflect.TypeOf(param.defaultValue).Kind() == reflect.String {
			defaultValue = fmt.Sprintf("\"%v\"", strings.Replace(param.defaultValue.(string), "\n", "\\n", 1))
		} else {
			defaultValue = fmt.Sprintf("%v", param.defaultValue)
		}
		definition.WriteString(ansi(defaultValue, green))
	}

	return definition.String()
}

func generateActionDebugDefinition() string {
	var definition strings.Builder
	var definitionType string
	if currentAction.definition.builtin {
		definitionType = "#builtin"
	}

	definition.WriteString(ansi(fmt.Sprintf("%s action ", definitionType), orange))

	if currentAction.definition.defaultAction {
		definition.WriteString(ansi("default ", yellow))
	}
	if currentAction.definition.macOnly {
		definition.WriteString(ansi("mac ", orange))
	} else if currentAction.definition.nonMacOnly {
		definition.WriteString(ansi("!mac ", orange))
	}
	if currentAction.definition.minVersion != 0 {
		definition.WriteString(ansi(fmt.Sprintf("v%1.f> ", currentAction.definition.minVersion), cyan))
	}
	if currentAction.definition.maxVersion != 0 {
		definition.WriteString(ansi(fmt.Sprintf("v%1.f<", currentAction.definition.maxVersion), red, underline))
		definition.WriteRune(' ')
	}

	if currentAction.identifier != "" || currentAction.definition.appIdentifier != "" {
		setCurrentAction(currentAction.identifier, &currentAction.definition)
		definition.WriteString(ansi(fmt.Sprintf("'%s' ", getActionIdentifier()), red))
	}

	return definition.String()
}

func appIntentDescriptor(intent appIntent) map[string]any {
	var descriptor = map[string]any{
		"BundleIdentifier":    intent.bundleIdentifier,
		"AppIntentIdentifier": intent.appIntentIdentifier,
	}
	if !intent.omitName {
		descriptor["Name"] = intent.name
	}
	if teamIdentifier, emitted := emittedTeamIdentifier(intent); emitted {
		descriptor["TeamIdentifier"] = teamIdentifier
	}
	if intent.requiresAppInstallation != nil {
		descriptor["ActionRequiresAppInstallation"] = *intent.requiresAppInstallation
	}
	return map[string]any{
		"AppIntentDescriptor": descriptor,
	}
}

// handleActionDefinitions parses defined actions in the current file and collects them into the actions map.
func handleActionDefinitions() {
	parseActionDefinitions()

	resetParse()
}

func parseActionDefinitions() {
	for char != -1 {
		switch {
		case char == '"':
			collectString()
			advanceUntil('\n')
		case commentAhead():
			collectComment()
		case startOfLineTokenAhead(Enumeration):
			collectEnumeration()
		case startOfLineTokenAhead(Action):
			advance()
			collectDefinedAction()
		}
		advance()
	}
	tokens = []token{}
}

type actionPrefixModifiers struct {
	macOnly            bool
	nonMacOnly         bool
	minVersion         float64
	maxVersion         float64
	shortIdentifier    string
	overrideIdentifier string
}

func collectActionPrefixModifiers() (m actionPrefixModifiers) {
	if tokenAhead(Mac) {
		m.macOnly = true
		advance()
	} else if tokenAhead(NonMac) {
		m.nonMacOnly = true
		advance()
	}

	m.minVersion, m.maxVersion = collectVersionLimitsDefinition()

	if char == '\'' {
		advance()
		var workflowIdentifier = collectRawString()
		var parts = strings.Split(workflowIdentifier, ".")
		if len(parts) < 3 || (len(parts) == 3 && workflowIdentifier == strings.ToLower(workflowIdentifier)) {
			m.shortIdentifier = workflowIdentifier
		} else {
			m.overrideIdentifier = workflowIdentifier
		}
		advance()
	}

	return
}

func collectDefinedAction() {
	var lineRef = newLineReference()
	var doc = checkDocComment()

	if tokenAhead(ToggleSet) {
		advance()
		collectToggleSetAction(doc)
		lineRef.replaceLines()
		return
	}

	var defaultAction bool
	if tokenAhead(Default) {
		defaultAction = true
		advance()
	}

	var m = collectActionPrefixModifiers()

	var identifier, arguments, outputType = collectActionDefinition('\n')
	if m.shortIdentifier == "" {
		m.shortIdentifier = strings.ToLower(identifier)
	}

	// The declaration owns its line, not the first token of the next one.
	// Advancing through a newline would make replaceLines erase the next call.
	skipInlineWhitespace()

	var setParams = collectAdditionalParams()

	lineRef.replaceLines()

	var emittedKeys []string
	switch identifier {
	case "calculate":
		emittedKeys = []string{"WFMathOperand"}
	case "makeGIF":
		// Both switches depend on the presence of later arguments.
		delete(setParams, "WFMakeGIFActionLoopEnabled")
		delete(setParams, "WFMakeGIFActionAutoSize")
		emittedKeys = []string{"WFMakeGIFActionLoopEnabled", "WFMakeGIFActionAutoSize"}
	case "findMessage", "findConversation", "getAlarms":
		emittedKeys = []string{"WFCompoundType", "WFContentItemLimitEnabled"}
	}

	actions[identifier] = &actionDefinition{
		identifier:         m.shortIdentifier,
		overrideIdentifier: m.overrideIdentifier,
		parameters:         arguments,
		outputType:         outputType,
		appendParams:       setParams,
		emittedKeys:        emittedKeys,
		defaultAction:      defaultAction,
		macOnly:            m.macOnly,
		nonMacOnly:         m.nonMacOnly,
		minVersion:         m.minVersion,
		maxVersion:         m.maxVersion,
		doc:                doc,
		includeCategory:    currentCategory,
		appIntent:          standardActionAppIntents[m.overrideIdentifier],
	}
}

func collectToggleSetAction(doc selfDoc) {
	var m = collectActionPrefixModifiers()
	var name = collectIdentifier()
	skipInlineWhitespace()

	var setKey = "state"
	if char == '\'' {
		advance()
		setKey = collectRawString()
	}

	var extraParams []parameterDefinition
	if char == '(' {
		advance()
		if char != ')' {
			skipWhitespace()
			extraParams = collectParameterDefinitions()
		} else {
			advance()
		}
		skipInlineWhitespace()
	}

	var extraBody = collectAdditionalParams()

	var docTitle = doc.title
	if docTitle == "" {
		docTitle = name
	}

	var toggleAppendParams = maps.Clone(extraBody)
	if toggleAppendParams == nil {
		toggleAppendParams = map[string]any{}
	}
	toggleAppendParams["operation"] = "toggle"

	var toggleDoc = doc
	toggleDoc.title = "Toggle " + docTitle
	actions["toggle"+name] = &actionDefinition{
		doc:                toggleDoc,
		identifier:         m.shortIdentifier,
		overrideIdentifier: m.overrideIdentifier,
		parameters:         extraParams,
		appendParams:       toggleAppendParams,
		macOnly:            m.macOnly,
		nonMacOnly:         m.nonMacOnly,
		minVersion:         m.minVersion,
		maxVersion:         m.maxVersion,
		includeCategory:    currentCategory,
	}

	var setAppendParams = maps.Clone(extraBody)
	if setAppendParams == nil {
		setAppendParams = map[string]any{}
	}
	var setParameters = append([]parameterDefinition{{name: "status", validType: Bool, key: setKey}}, extraParams...)
	var setDoc = doc
	setDoc.title = "Set " + docTitle
	actions["set"+name] = &actionDefinition{
		doc:                setDoc,
		identifier:         m.shortIdentifier,
		overrideIdentifier: m.overrideIdentifier,
		parameters:         setParameters,
		appendParams:       setAppendParams,
		defaultAction:      true,
		macOnly:            m.macOnly,
		nonMacOnly:         m.nonMacOnly,
		minVersion:         m.minVersion,
		maxVersion:         m.maxVersion,
		includeCategory:    currentCategory,
	}
}

func collectAdditionalParams() (params map[string]interface{}) {
	if char == '{' {
		advance()
		// Shortcuts stores whole numbers as integers, and reading them as JSON made them decimal.
		var dict = restoreIntegers(collectDictionary()).(map[string]interface{})
		handleRawParams(dict)
		return dict
	}

	return
}

func restoreIntegers(value any) any {
	switch value := value.(type) {
	case float64:
		if value == math.Trunc(value) {
			return int(value)
		}
	case map[string]any:
		for key := range value {
			value[key] = restoreIntegers(value[key])
		}
	case []any:
		for index := range value {
			value[index] = restoreIntegers(value[index])
		}
	}
	return value
}

var docCommentRegex = regexp.MustCompile(`^\[Doc]: ?(?:\[(.*?)])?\s(.*?)?(?:: (.*?))?$`)

func checkDocComment() (doc selfDoc) {
	var lastToken = getLastAddedToken()
	if lastToken.typeof == Comment {
		var comment = lastToken.value.(string)

		var matches = docCommentRegex.FindAllStringSubmatch(comment, -1)
		if len(matches) != 0 {
			var match = matches[0]
			doc = selfDoc{
				title:       strings.TrimSpace(match[2]),
				description: strings.TrimSpace(match[3]),
				category:    currentCategory,
				subcategory: match[1],
			}

			tokens = slices.Delete(tokens, len(tokens)-1, len(tokens))
		}
	}
	return
}

func collectVersionLimitsDefinition() (minVersion float64, maxVersion float64) {
	for char != -1 && char != ' ' {
		if char != 'v' || char == 'v' && !intChar(next(1)) {
			break
		}
		advance()
		var valueType tokenType
		var version any
		collectIntegerValue(&valueType, &version)

		switch char {
		case '>':
			minVersion = version.(float64)
			advance()
		case '<':
			maxVersion = version.(float64)
			advance()
		default:
			minVersion = version.(float64)
		}
		skipWhitespace()
	}

	return minVersion, maxVersion
}

func collectActionDefinition(until rune) (identifier string, arguments []parameterDefinition, outputType tokenType) {
	identifier = collectIdentifier()
	if _, found := functions[identifier]; found {
		parserError(fmt.Sprintf("Duplicate declaration of function '%s()'", identifier))
	}
	if _, found := actions[identifier]; found {
		parserError(fmt.Sprintf("Duplicate declaration of action '%s()'", identifier))
	}

	if next(1) != ')' {
		advance()
		skipWhitespace()
		arguments = collectParameterDefinitions()
	} else {
		advanceTimes(2)
	}

	if tokenAhead(Colon) {
		skipWhitespace()
		var value any
		collectType(&outputType, &value, until)
	}

	return
}

func collectEnumerationType(valueType *tokenType, quantity *bool, until rune) (enumeration string) {
	if isChar('#') {
		*quantity = true
	}

	var ahead = lookAheadUntil(until)
	if enumerations[ahead] != nil {
		enumeration = collectUntil(until)
		*valueType = String
	}

	if *quantity {
		*valueType = Quantity
	}

	return enumeration
}

func collectParameterDefinitions() (arguments []parameterDefinition) {
	for char != ')' && char != -1 {
		var valueType tokenType
		var value any

		var acceptsRef bool
		if isChar('&') {
			acceptsRef = true
		}

		var quantity bool
		var enumeration = collectEnumerationType(&valueType, &quantity, ' ')
		if enumeration == "" {
			collectType(&valueType, &value, ' ')
		}

		var literal bool
		if char == '!' {
			advance()
			literal = true
		}

		value = nil

		skipWhitespace()

		var optional bool
		if char == '?' {
			optional = true
			advance()
		}

		var identifier = collectIdentifier()

		var parameterKey string
		if char == ':' {
			advanceTimes(2)

			if char != '\'' {
				parserError("Expected parameter key raw string (').")
			}
			advance()
			parameterKey = collectRawString()
		} else {
			parameterKey = identifier
		}

		skipWhitespace()

		var defaultValue any
		if char == '=' {
			advance()
			skipWhitespace()

			var defaultValueType tokenType
			collectValue(&defaultValueType, &defaultValue, endOfNextArgument())
			if defaultValueType != valueType {
				parserError(fmt.Sprintf("Invalid default value of type '%s' for '%s' type argument '%s'", defaultValueType, valueType, identifier))
			}
		}
		if char == ',' {
			advance()
		}

		arguments = append(arguments, parameterDefinition{
			name:         identifier,
			key:          parameterKey,
			validType:    valueType,
			optional:     optional,
			defaultValue: defaultValue,
			enum:         enumeration,
			qty:          quantity,
			ref:          acceptsRef,
			literal:      literal,
		})

		skipWhitespace()
	}
	advance()

	return
}

func makeActionValue(identifier string, arguments []actionArgument) action {
	return action{
		ident:         identifier,
		def:           actions[identifier],
		args:          arguments,
		embeddedAsset: nativeLegacyCurrentAssetSnapshot(),
	}
}

func makeQuantityFieldValue(args []actionArgument) WFQuantityFieldValue {
	var magnitude any
	if args[0].valueType == Variable {
		magnitude = variableValueWithSerialization(args[0].value.(varValue), "")
	} else {
		magnitude = fmt.Sprintf("%v", paramValue(args[0], args[0].valueType))
	}

	return WFQuantityFieldValue{
		Value: WFQuantityValue{
			Magnitude: magnitude,
			Unit:      paramValue(args[1], args[1].valueType),
		},
		WFSerializationType: "WFQuantityFieldValue",
	}
}
