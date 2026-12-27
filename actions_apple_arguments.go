package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func appleSupplied(args []actionArgument, i int) bool {
	return i < len(args) && args[i].valueType != Nil
}

// A pre-mode Books call with a target is the specific-target form. An
// explicitly empty mode never selects the most recently opened item.
func implicitBookMode(name string, args []actionArgument) bool {
	return (name == "openBook" || name == "playAudiobook") && len(args) == 1 && appleSupplied(args, 0)
}

func bookModeParameters(args []actionArgument) map[string]any {
	params := actionInstanceUUID()
	if len(args) == 1 && appleSupplied(args, 0) {
		params["mode"] = "specific"
	}
	return params
}

func messageSearchProperty(name string) string {
	switch name {
	case "findMessage":
		return "body"
	case "findConversation":
		return "displayName"
	}
	return ""
}

func appleEntityFinder(name string) bool {
	return messageSearchProperty(name) != "" || name == "getAlarms"
}

// A single query is the original spelling. Keep the explicit Library selector
// unfiltered and use the same predicate encoder for both spellings.
func messageSearchArguments(name string, args []actionArgument) []actionArgument {
	property := messageSearchProperty(name)
	if property == "" || len(args) != 1 || !appleSupplied(args, 0) || args[0].value == "Library" {
		return args
	}
	return []actionArgument{
		{valueType: String, value: "Library"},
		{valueType: Dict, value: map[string]any{property: map[string]any{"String": paramValue(args[0], String)}}},
	}
}

// ToolKit's MessageEntity, ConversationEntity and AlarmEntity use Any=0
// and All=1. Other builders have separate compound conventions.
func appleFinderCompound(value any) string {
	filter, _ := value.(map[string]any)
	if native, ok := filter["WFCompoundType"]; ok {
		return fmt.Sprint(native)
	}
	if filter["WFSerializationType"] == "WFContentPredicateTableTemplate" {
		return ""
	}
	if mode, ok := filter["compound"]; ok {
		switch strings.ToLower(fmt.Sprint(mode)) {
		case "any", "or", "0":
			return "0"
		case "all", "and", "1":
			return "1"
		default:
			return ""
		}
	}
	return "1"
}

func validateAppleFinderFilter(value any) (err error) {
	// The existing filter builder signals malformed predicates by panic.
	// Convert those into source errors before either compiler writes a plist.
	defer func() {
		if problem := recover(); problem != nil {
			err = fmt.Errorf("invalid finder filter: %v", problem)
		}
	}()
	dict, _ := value.(map[string]any)
	if mode := appleFinderCompound(value); mode != "0" && mode != "1" && !(mode == "" && dict["WFSerializationType"] == "WFContentPredicateTableTemplate") {
		return fmt.Errorf("finder compound must be Any or All")
	}
	filter, _ := buildContentItemFilter(value)
	data, _ := filter["Value"].(map[string]any)
	predicates, _ := data["WFActionParameterFilterTemplates"].([]any)
	if len(predicates) == 0 {
		return fmt.Errorf("finder requires a nonempty compile-time filter or nil")
	}
	return nil
}

func checkAppleCall(name string, args []actionArgument) {
	switch {
	case name == "openBook" || name == "playAudiobook":
		if appleSupplied(args, 1) {
			mode, literal := args[1].value.(string)
			if !literal || (mode == "specific") != appleSupplied(args, 0) {
				parserError("Books requires a target for specific and no target for mostRecent")
			}
		}
	case name == "encodeVideo":
		checkVideoSpeed(args)
	case appleEntityFinder(name):
		if messageSearchProperty(name) != "" && len(args) > 1 && args[0].value != "Library" {
			parserError("Use Library as the selector when supplying a Messages filter or sort options")
		}
		// The provider declares free text for order, with no closed case set.
		if appleSupplied(args, 3) && strings.TrimSpace(fmt.Sprint(args[3].value)) == "" {
			parserError("Finder sort order cannot be blank")
		}
		if appleSupplied(args, 1) {
			if args[1].valueType != Dict && args[1].valueType != Arr {
				parserError("Use a compile-time dictionary or array for the finder filter")
			}
			if err := validateAppleFinderFilter(args[1].value); err != nil {
				parserError(err.Error())
			}
		}
		if appleSupplied(args, 3) && !appleSupplied(args, 2) {
			parserError("Select a finder sort property before specifying its order")
		}
		if appleSupplied(args, 4) && args[4].valueType != Variable {
			n, err := strconv.ParseInt(fmt.Sprint(args[4].value), 10, 64)
			if err != nil || n <= 0 {
				parserError("Finder limit must be a positive integer")
			}
		}
	case name == "setBackgroundSoundsTimer":
		for _, i := range []int{1, 2} {
			if appleSupplied(args, i) {
				checkTimerReference(args[i])
			}
		}
	}
}

func checkTimerReference(arg actionArgument) {
	if arg.valueType != Variable {
		parserError("Use a duration or date reference for the background sounds timer")
	}
}

func measurementFamily(arg *actionArgument) string {
	family, _ := getArgValue(*arg).(string)
	if family == "V Electric Resistance" {
		family = "Electric Resistance"
		*arg = actionArgument{valueType: String, value: family}
	}
	return family
}

func checkVideoSpeed(args []actionArgument) {
	var speed any
	if appleSupplied(args, 2) {
		speed = args[2].value
	}
	if !appleSupplied(args, 4) {
		if speed == "Custom" {
			parserError("Custom video speed requires a positive number")
		}
		return
	}
	switch args[4].valueType {
	case String, RawString:
		switch args[4].value {
		case "0.5X", "Normal", "1.5X", "2X":
			if speed != nil && speed != args[4].value {
				parserError("Conflicting video speed presets")
			}
			return
		}
		parserError("Expected a video speed preset or a positive number")
	case Integer, Float:
		value, err := strconv.ParseFloat(fmt.Sprint(args[4].value), 64)
		if err != nil || value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
			parserError("Custom video speed must be greater than zero")
		}
	case Variable:
		// Earlier versions accepted a text reference here for the preset.
		if speed == nil {
			return
		}
	default:
		parserError("Expected a video speed preset or a positive number")
	}
	if speed != nil && speed != "Custom" {
		parserError("A numeric video speed requires the Custom preset")
	}
}

func writeVideoSpeed(args []actionArgument, params map[string]any) {
	if args[4].valueType == String || args[4].valueType == RawString || (args[4].valueType == Variable && !appleSupplied(args, 2)) {
		params["WFMediaSpeed"] = paramValue(args[4], String)
		return
	}
	params["WFMediaSpeed"] = "Custom"
	params["WFMediaCustomSpeed"] = argumentValue(args, 4)
}

func appleAlertSource(identifier, key string, value any) (bool, bool) {
	if identifier == "is.workflow.actions.addnewreminder" && key == "WFAlertEnabled" {
		switch value {
		case "Alert", "No Alert":
			return value == "Alert", true
		}
	}
	return false, false
}
