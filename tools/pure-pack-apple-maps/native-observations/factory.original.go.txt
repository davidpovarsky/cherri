package main

import "slices"

// These three declarations follow the installed Maps metadata and the retained
// native parameter observations. Place/current-location/session values are
// supplied by references; the compiler does not create or query native entities.
type appleMapsNavigationParameter struct {
	definition parameterDefinition
	profile    string
}

type appleMapsNavigationDefinition struct {
	title, description string
	hasOutput          bool
	parameters         []appleMapsNavigationParameter
}

func appleMapsParameter(name, key, profile string, optional bool) appleMapsNavigationParameter {
	kind := Variable
	switch profile {
	case "array":
		kind = Arr
	case "text", "transport":
		kind = String
	}
	p := parameterDefinition{name: name, key: key, validType: kind, optional: optional}
	if profile == "transport" {
		p.enum = "appleMapsTransportationType"
	}
	return appleMapsNavigationParameter{definition: p, profile: profile}
}

var appleMapsNavigationDefinitions = map[string]appleMapsNavigationDefinition{
	"MapsShowPlacesInAppIntent": {
		title:       "Show Places in Maps",
		description: "Authors the Maps Show Places intent. places uses native PlaceEntity/CurrentLocationEntity references; attributes uses native PlaceAttributeEnum array references. Explicit empty arrays and original language text are preserved.",
		parameters: []appleMapsNavigationParameter{
			appleMapsParameter("places", "places", "array", false),
			appleMapsParameter("attributes", "attributes", "array", false),
			appleMapsParameter("languageId", "languageId", "text", false),
		},
	},
	"StartNavigationIntent": {
		title:       "Start Maps Navigation",
		description: "Authors the Maps Start Navigation intent with native origin/destination references and an observed transportation choice or reference. Optional preferences retains Apple's declared empty-array default by omission.",
		hasOutput:   true,
		parameters: []appleMapsNavigationParameter{
			appleMapsParameter("origin", "origin", "entity", false),
			appleMapsParameter("destinations", "destinations", "array", false),
			appleMapsParameter("transportationType", "transportationType", "transport", false),
			appleMapsParameter("preferences", "preferences", "array", true),
		},
	},
	"UpdateNavigationIntent": {
		title:       "Update Maps Navigation",
		description: "Authors the Maps Update Navigation intent with a native NavigationSessionEntity reference and native waypoint references. Its native result is another NavigationSessionEntity.",
		hasOutput:   true,
		parameters: []appleMapsNavigationParameter{
			appleMapsParameter("navigation", "navigation", "entity", false),
			appleMapsParameter("waypoints", "waypoints", "array", false),
		},
	},
}

func newAppleMapsNavigationAction(intent string) *actionDefinition {
	spec, found := appleMapsNavigationDefinitions[intent]
	if !found {
		panic("unknown curated Maps intent: " + intent)
	}
	if intent == "StartNavigationIntent" {
		enumerations["appleMapsTransportationType"] = []string{"driving", "walking", "transit", "cycling", "any"}
	}
	parameters := make([]parameterDefinition, len(spec.parameters))
	for i, p := range spec.parameters {
		parameters[i] = p.definition
	}
	var output tokenType
	if spec.hasOutput {
		output = Variable
	}
	return &actionDefinition{
		doc: selfDoc{
			title:       spec.title,
			description: spec.description + " Array arguments currently accept qualified native references or explicit empty arrays. Omitted optional values stay absent. Requires Maps and suitable native inputs at runtime; compilation does not launch Maps, query locations or navigate. Parameter-state qualification does not prove provider execution or implicit entity conversion. OpenWhenRun remains available through exact native import.",
			category:    "location", subcategory: "Maps",
		},
		appIdentifier:    "com.apple.Maps",
		identifier:       intent,
		appIntent:        appleAppIntent("Maps", "com.apple.Maps", intent),
		parameters:       parameters,
		outputType:       output,
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
		check:            checkAppleMapsNavigationArguments,
		makeParams:       makeAppleMapsNavigationParameters,
	}
}

func appleMapsNavigationParameterProfile(identifier, key string) string {
	for intent, spec := range appleMapsNavigationDefinitions {
		if identifier != "com.apple.Maps."+intent {
			continue
		}
		for _, p := range spec.parameters {
			if p.definition.key == key {
				return p.profile
			}
		}
	}
	return ""
}

func isAppleMapsTransportationParameter(identifier, key string) bool {
	return identifier == "com.apple.Maps.StartNavigationIntent" && key == "transportationType"
}

func appleMapsEmptyArray(argument actionArgument) bool {
	if argument.valueType != Arr {
		return false
	}
	items, ok := argument.value.([]any)
	return ok && len(items) == 0
}

// Run before ordinary content promotion. In these exact seven positions a
// promoted literal is not evidence of a native place/session/enum-list value.
func checkAppleMapsNavigationReferenceArgument(parameter parameterDefinition, argument actionArgument) {
	profile := appleMapsNavigationParameterProfile(getFullActionIdentifier(), parameter.key)
	switch profile {
	case "array":
		if appleMapsEmptyArray(argument) {
			return
		}
	case "entity":
	default:
		return
	}
	switch argument.valueType {
	case Variable, Action, Nil:
		return
	default:
		parserError("Maps argument '" + parameter.name + "' requires a native reference; only array fields also accept an explicit empty array.")
	}
}

func checkAppleMapsNavigationArguments(args []actionArgument, definition *actionDefinition) {
	for i, argument := range args {
		if i >= len(definition.parameters) {
			continue
		}
		parameter := definition.parameters[i]
		profile := appleMapsNavigationParameterProfile(getFullActionIdentifier(), parameter.key)
		if profile == "" {
			continue
		}
		if argument.valueType == Nil || argument.value == nil {
			if !parameter.optional {
				parserError("Maps argument '" + parameter.name + "' is required and cannot be nil.")
			}
			continue
		}
		if profile == "array" && appleMapsEmptyArray(argument) {
			continue
		}
		if kind := trelloArgumentReferenceKind(argument); kind != "" {
			switch kind {
			case "ActionOutput", "ExtensionInput", "Variable":
				continue
			default:
				parserError("Maps argument '" + parameter.name + "' does not support the qualified native reference kind '" + kind + "'.")
			}
		}
		switch profile {
		case "array", "entity":
			parserError("Maps argument '" + parameter.name + "' requires a native reference; native entities and nonempty enum arrays are not synthesized.")
		case "text":
			// This existing exact text guard preserves the original Legacy/V2
			// encoders and the same three observed attachment kinds.
			if !appleMailWorkflowTextArgument(argument) {
				parserError("Maps languageId requires original text or a qualified native reference.")
			}
		case "transport":
			value, ok := argument.value.(string)
			if !ok || (argument.valueType != String && argument.valueType != RawString) || (argument.valueType == String && checkInlineVarRegex.MatchString(value)) {
				parserError("Maps transportationType requires an observed literal option or a qualified native reference, not text interpolation.")
			}
		}
	}
}

func makeAppleMapsNavigationParameters(args []actionArgument) map[string]any {
	params := make(map[string]any)
	makeActionParams(args, params)
	if getFullActionIdentifier() == "com.apple.Maps.StartNavigationIntent" && len(args) > 2 {
		argument := args[2]
		if argument.valueType == String || argument.valueType == RawString {
			if value, ok := argument.value.(string); ok {
				// This exact two-key envelope was serialized by Apple's
				// WFLinkDynamicOptionSubstitutableState for each observed ID.
				params["transportationType"] = map[string]any{"identifier": value, "value": value}
			}
		}
	}
	return params
}

// Only this action/key and the observed complete option envelope can become a
// literal source argument. Unknown fields, values and other native actions stay
// on the original strict whole-workflow fallback path.
func appleMapsTransportationSourceValue(identifier, key string, raw any) (string, bool) {
	if !isAppleMapsTransportationParameter(identifier, key) {
		return "", false
	}
	value, ok := raw.(map[string]any)
	if !ok || len(value) != 2 {
		return "", false
	}
	option, ok := value["identifier"].(string)
	if !ok || value["value"] != option || !slices.Contains(getEnum("appleMapsTransportationType"), option) {
		return "", false
	}
	return option, true
}
