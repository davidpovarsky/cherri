/*
 * Copyright (c) Cherri
 */

package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
)

// Keep the action and its native enumerations in the canonical builtin map
// before compiler baselines are captured. The source is Apple's bundled
// WFOnScreenContextAction and native parameter states on macOS 27.0 (26A428).
func newOnScreenContextAction() *actionDefinition {
	enumerations["onScreenContextType"] = []string{
		"Calendar Events", "Contacts", "Email Addresses", "Files", "Images",
		"Mail", "Messages", "Notes", "Phone Numbers", "Postal Addresses",
		"Reminders", "Text", "URLs", "Voice Memos", "Web Pages",
	}
	enumerations["onScreenContextScope"] = []string{"All Visible", "Focused App Only"}
	return &actionDefinition{
		doc: selfDoc{
			title:       "Get What's On Screen",
			description: "Finds visible on-screen content of the selected type. Scope is a macOS option. Arguments must be literal values; limit is an integer from 1 through 100. Requires on-screen content access.",
			category:    "device",
		},
		identifier: "getonscreencontext",
		parameters: []parameterDefinition{
			{name: "contentType", key: "WFOnScreenContextResultType", validType: String, enum: "onScreenContextType", optional: true, literal: true, defaultValue: "Images"},
			{name: "scope", key: "WFOnScreenContextScope", validType: String, enum: "onScreenContextScope", optional: true, literal: true, defaultValue: "All Visible"},
			{name: "limitEnabled", key: "WFOnScreenContextLimitEnabled", validType: Bool, optional: true, literal: true, defaultValue: false},
			{name: "limit", key: "WFOnScreenContextLimit", validType: Integer, optional: true, literal: true, defaultValue: 5},
		},
		outputType: Arr,
		check:      checkOnScreenContextArguments,
	}
}

// Apple's four parameters advertise no variable types. In particular, the
// legacy parser's generic Ask exception is not appropriate for this action.
// Constrain only this action; other actions retain their established behavior.
func checkOnScreenContextArguments(args []actionArgument, definition *actionDefinition) {
	for i, arg := range args {
		if i >= len(definition.parameters) || arg.valueType == Nil || arg.value == nil {
			continue
		}
		if arg.valueType == Variable && arg.value == Ask {
			parserError(fmt.Sprintf("getOnScreenContext argument '%s' requires a literal value; variables and Ask are not supported.", definition.parameters[i].name))
		}
	}
	if len(args) < 4 || args[3].valueType == Nil || args[3].value == nil {
		return
	}
	limit, err := strconv.ParseFloat(fmt.Sprint(args[3].value), 64)
	// These are the declared native stepper bounds, not a claim that Apple's
	// tolerant parameter-state deserializer rejects out-of-range archives.
	if err != nil || math.IsNaN(limit) || math.IsInf(limit, 0) || math.Trunc(limit) != limit || limit < 1 || limit > 100 {
		parserError("getOnScreenContext limit must be an integer from 1 through 100.")
	}
}

// The native radius units differ from the generic Length enumeration. Keep
// the optional location and radius unset so Apple supplies current location
// and the user's locale-dependent radius. The sort picker permits Ask, but
// not a variable; its literal flag uses the canonical parameter definition.
func newFindPlacesAction() *actionDefinition {
	enumerations["placeSearchOrder"] = []string{"Relevance", "Distance"}
	enumerations["placeSearchRadiusUnit"] = []string{
		"Mm", "km", "hm", "dam", "m", "dm", "cm", "mm", "µm", "nm", "pm",
		"in", "ft", "yd", "mi", "smi", "ly", "NM", "ftm", "fur", "ua", "pc",
	}
	return &actionDefinition{
		doc: selfDoc{
			title:       "Find Places",
			description: "Finds nearby places using Maps. Omitting location uses the current location; omitting radius preserves the native locale-dependent default. Radius applies when sorting by distance.",
			category:    "location",
			subcategory: "Maps",
		},
		identifier: "searchlocalbusinesses",
		parameters: []parameterDefinition{
			{name: "query", key: "WFSearchQuery", validType: String},
			{name: "location", key: "WFInput", validType: Variable, optional: true},
			{name: "radius", key: "WFSearchRadius", validType: Quantity, enum: "placeSearchRadiusUnit", qty: true, optional: true},
			{name: "sortBy", key: "WFSearchSortOrder", validType: String, enum: "placeSearchOrder", literal: true, optional: true, defaultValue: "Relevance"},
		},
		outputType: Arr,
		check:      checkFindPlacesArguments,
	}
}

// The shared quantity codec serializes a unit without action-specific domain
// validation. Apply this native length domain only to Find Places, leaving the
// magnitude (including a dynamic native reference) and every other codec alone.
func checkFindPlacesArguments(args []actionArgument, definition *actionDefinition) {
	if len(args) < 3 || args[2].valueType != Quantity {
		return
	}
	quantity, ok := args[2].value.([]actionArgument)
	if !ok || len(quantity) != 2 {
		parserError("findPlaces radius requires a quantity magnitude and native length unit.")
		return
	}
	unit, ok := quantity[1].value.(string)
	if !ok || !slices.Contains(enumerations[definition.parameters[2].enum], unit) {
		parserError("findPlaces radius unit must be a supported native length unit.")
	}
}
