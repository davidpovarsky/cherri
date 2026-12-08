package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// These three registered Books intents use the existing Cherri serializers.
// Native descriptor and carrier evidence is separate from action execution and
// from the five enum literals whose original native validation remains open.
type appleBooksWorkflowParameter struct {
	definition parameterDefinition
	profile    string
}

type appleBooksWorkflowSpec struct {
	title, description string
	parameters         []appleBooksWorkflowParameter
}

func appleBooksWorkflowParam(name, key, profile string, optional bool) appleBooksWorkflowParameter {
	kind := String
	switch profile {
	case "entity":
		kind = Variable
	case "bool":
		kind = Bool
	case "duration":
		kind = Quantity
	}
	p := parameterDefinition{name: name, key: key, validType: kind, optional: optional}
	switch profile {
	case "timerOption":
		p.enum = "appleBooksSleepTimerOption"
	case "sizeChange":
		p.enum = "appleBooksTextSizeChange"
	case "duration":
		p.enum = "appleBooksSleepTimerUnit"
		p.qty = true
		p.literal = true
	}
	return appleBooksWorkflowParameter{definition: p, profile: profile}
}

var appleBooksWorkflowDefinitions = map[string]appleBooksWorkflowSpec{
	"AudiobookSleepTimerIntent": {
		title:       "Set Audiobook Sleep Timer",
		description: "Sets the audiobook sleep timer in Books. A custom duration uses a finite, nonnegative literal quantity in minutes, such as qty(15, \"min\"). Omitting duration leaves the original field unset.",
		parameters: []appleBooksWorkflowParameter{
			appleBooksWorkflowParam("option", "option", "timerOption", false),
			appleBooksWorkflowParam("duration", "duration", "duration", true),
			// ToolKit declares this separate UI field; it is not one of the
			// six App Intent helpers observed in the retained native run.
			appleBooksWorkflowParam("show", "ShowWhenRun", "bool", true),
		},
	},
	"ChangeFontSizeIntent": {
		title:       "Change Text Size",
		description: "Changes text size using a supplied Books settings reference and an optional book reference. The settings target remains required; no default book or settings entity is synthesized.",
		parameters: []appleBooksWorkflowParameter{
			appleBooksWorkflowParam("changeOperation", "changeOperation", "sizeChange", false),
			appleBooksWorkflowParam("target", "target", "entity", false),
			appleBooksWorkflowParam("book", "book", "entity", true),
		},
	},
	"OpenTableOfContentsIntent": {
		title:       "Open Table of Contents",
		description: "Opens the table of contents for a supplied Books book reference.",
		parameters: []appleBooksWorkflowParameter{
			appleBooksWorkflowParam("book", "target", "entity", false),
		},
	},
}

func newAppleBooksWorkflowAction(intent string) *actionDefinition {
	spec, found := appleBooksWorkflowDefinitions[intent]
	if !found {
		panic("unknown curated Books intent: " + intent)
	}
	enumerations["appleBooksSleepTimerOption"] = []string{"timerOff", "timerWhenCurrentChapterEnds", "timerCustom"}
	enumerations["appleBooksTextSizeChange"] = []string{"increase", "decrease"}
	// Only the original default unit's native serialization was observed.
	// A default unit is not an assertion that Apple has no other units.
	enumerations["appleBooksSleepTimerUnit"] = []string{"min"}
	parameters := make([]parameterDefinition, len(spec.parameters))
	for i, p := range spec.parameters {
		parameters[i] = p.definition
	}
	return &actionDefinition{
		builtin:       true,
		doc:           selfDoc{title: spec.title, description: spec.description, category: "documents", subcategory: "Books"},
		appIdentifier: "com.apple.iBooksX", identifier: intent,
		overrideIdentifier: "com.apple.iBooksX." + intent,
		appIntent:          appleAppIntent("Books", "com.apple.iBooksX", intent),
		parameters:         parameters,
		// The original API declarations contain only wildcard availability.
		// The installed app's minimum OS does not supply an API version floor.
		appendParamsFunc: func([]actionArgument) map[string]any { return actionInstanceUUID() },
		emittedKeys:      []string{"UUID"},
		check:            checkAppleBooksWorkflowArguments,
	}
}

func appleBooksWorkflowParameterProfile(identifier, key string) string {
	intent, family := strings.CutPrefix(identifier, "com.apple.iBooksX.")
	if !family {
		return ""
	}
	spec, found := appleBooksWorkflowDefinitions[intent]
	if !found {
		return ""
	}
	for _, parameter := range spec.parameters {
		if parameter.definition.key == key {
			return parameter.profile
		}
	}
	return ""
}

func isAppleBooksWorkflowEnumParameter(identifier, key string) bool {
	switch appleBooksWorkflowParameterProfile(identifier, key) {
	case "timerOption", "sizeChange":
		return true
	}
	return false
}

// Preserve required opaque entities before ordinary Legacy value promotion.
// Quantity purity is enforced before Ask handling and again at the common
// action boundary, including consumers that supply already-lowered arguments.
func checkAppleBooksWorkflowReferenceArgument(parameter parameterDefinition, argument actionArgument) {
	switch appleBooksWorkflowParameterProfile(getFullActionIdentifier(), parameter.key) {
	case "duration":
		checkAppleBooksWorkflowDuration(argument)
	case "entity":
		switch argument.valueType {
		case Variable, Action, Nil:
			return
		default:
			parserError("Books argument '" + parameter.name + "' requires a native book or settings reference.")
		}
	}
}

func checkAppleBooksWorkflowDuration(argument actionArgument) {
	if argument.valueType == Nil || argument.value == nil {
		return
	}
	quantity, ok := argument.value.([]actionArgument)
	if argument.valueType != Quantity || !ok || len(quantity) != 2 {
		parserError("Books duration requires a literal qty(value, \"min\"); whole runtime quantities and Ask are unsupported.")
		return
	}
	magnitude, unit := quantity[0], quantity[1]
	if magnitude.valueType != Integer && magnitude.valueType != Float {
		parserError("Books duration requires a finite, nonnegative numeric literal magnitude.")
		return
	}
	number, err := strconv.ParseFloat(fmt.Sprint(magnitude.value), 64)
	// Apple declares MeasurementSupportsNegativeNumbers=false. Its tolerant
	// state helper accepted our -1 specimen; this is the declaration's input
	// policy, not a claim that the helper rejected that original specimen.
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) || number < 0 {
		parserError("Books duration requires a finite, nonnegative numeric literal magnitude.")
	}
	value, text := unit.value.(string)
	if !text || (unit.valueType != String && unit.valueType != RawString) || value != "min" {
		parserError("Books duration currently supports the independently observed literal minute unit \"min\".")
	}
}

func checkAppleBooksWorkflowArguments(args []actionArgument, definition *actionDefinition) {
	for i, argument := range args {
		if i >= len(definition.parameters) {
			continue
		}
		parameter := definition.parameters[i]
		profile := appleBooksWorkflowParameterProfile(getFullActionIdentifier(), parameter.key)
		if profile == "" {
			continue
		}
		if argument.valueType == Nil || argument.value == nil {
			if !parameter.optional {
				parserError("Books argument '" + parameter.name + "' is required and cannot be nil.")
			}
			continue
		}
		if profile == "duration" {
			checkAppleBooksWorkflowDuration(argument)
			continue
		}
		if kind := trelloArgumentReferenceKind(argument); kind != "" {
			switch kind {
			case "ActionOutput", "ExtensionInput", "Variable":
				continue
			default:
				parserError("Books argument '" + parameter.name + "' does not support native reference kind '" + kind + "'.")
			}
		}
		switch profile {
		case "entity":
			parserError("Books argument '" + parameter.name + "' requires a native book or settings reference; entities are not synthesized.")
		case "timerOption", "sizeChange":
			value, ok := argument.value.(string)
			if !ok || (argument.valueType != String && argument.valueType != RawString) ||
				(argument.valueType == String && checkInlineVarRegex.MatchString(value)) {
				parserError("Books enum arguments require an original literal case or a qualified native reference.")
			}
		case "bool":
			if argument.valueType != Bool {
				parserError("Books show requires a Boolean or a qualified native reference.")
			}
		}
	}
}
