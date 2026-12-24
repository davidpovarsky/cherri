package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

// The actions that only the official compiler declares, written from
// compat/cherri-3.0 by scripts/sync-shared-compiler. With the copies that go
// the other way, a source can use every action of either compiler in both.
//
//go:embed official_actions.json
var officialActionsData []byte

type officialActionCatalog struct {
	Actions map[string]struct {
		Title, Description, Category, Subcategory string
		Identifier, IntentName, Bundle, Intent    string
		Output                                    string
		MinVersion                                float64
		MacOnly, NonMacOnly, Logic                bool
		Fixed                                     map[string]any
		Parameters                                []struct {
			Name, Type, Key, Enum       string
			Default                     any
			Optional, Infinite, Literal bool
		}
	}
	Enumerations map[string][]string
}

// officialActionLogic is the Go code of the official actions that have any.
var officialActionLogic = map[string]actionDefinition{
	"addWorldClock": {
		check: checkWorldClockCity,
		appendParamsFunc: func(args []actionArgument) map[string]any {
			if len(args) == 0 {
				return nil
			}
			return map[string]any{"city": worldClockCityValue(args[0])}
		},
		decomp: func(action *ShortcutAction) []string {
			return decompWorldClockArguments(decompWorldClockCity(action.WFWorkflowActionParameters["city"]), action)
		},
		emittedKeys: []string{"city"},
	},
	"findAlbums": {
		appendParamsFunc: func(args []actionArgument) map[string]any {
			var params = officialLimitEnabled(args, 1)
			if len(args) > 0 && args[0].valueType != Nil {
				params["WFContentItemSortProperty"] = "creationDate"
			}
			return params
		},
		emittedKeys: []string{"WFContentItemLimitEnabled", "WFContentItemSortProperty"},
	},
	"findVPNs": {
		appendParamsFunc: func(args []actionArgument) map[string]any { return officialLimitEnabled(args, 2) },
		emittedKeys:      []string{"WFContentItemLimitEnabled"},
	},
	"getCityTime": {
		check: checkWorldClockCity,
		appendParamsFunc: func(args []actionArgument) map[string]any {
			if len(args) == 0 {
				return nil
			}
			return map[string]any{"city": worldClockCityValue(args[0])}
		},
		decomp: func(action *ShortcutAction) []string {
			return []string{decompWorldClockCity(action.WFWorkflowActionParameters["city"])}
		},
		emittedKeys: []string{"city"},
	},
	"removeWorldClock": {
		check: checkWorldClockCities,
		appendParamsFunc: func(args []actionArgument) map[string]any {
			if len(args) == 0 {
				return nil
			}
			return map[string]any{"entities": worldClockCitiesValue(args[0])}
		},
		decomp: func(action *ShortcutAction) []string {
			return decompWorldClockArguments(decompWorldClockCities(action.WFWorkflowActionParameters["entities"]), action)
		},
		emittedKeys: []string{"entities"},
	},
}

func officialLimitEnabled(args []actionArgument, limitIndex int) map[string]any {
	var params = map[string]any{}
	if len(args) > limitIndex && args[limitIndex].valueType != Nil {
		params["WFContentItemLimitEnabled"] = true
	}
	return params
}

func decompWorldClockArguments(cities string, action *ShortcutAction) []string {
	if showWhenRun, found := action.WFWorkflowActionParameters["OpenWhenRun"]; found {
		return []string{cities, decompValue(showWhenRun)}
	}
	return []string{cities}
}

// registerOfficialActions adds the official actions, before the builtins are
// recorded.
func registerOfficialActions() {
	buildWorldClockCities()

	var catalog officialActionCatalog
	var decoder = json.NewDecoder(bytes.NewReader(officialActionsData))
	decoder.UseNumber()
	if err := decoder.Decode(&catalog); err != nil {
		panic("read official actions: " + err.Error())
	}
	for name, values := range catalog.Enumerations {
		enumerations[officialEnumerationName(name)] = values
	}

	for name, official := range catalog.Actions {
		if actions[name] != nil {
			panic("duplicate official action: " + name)
		}
		var definition = officialActionLogic[name]
		if official.Logic && definition.appendParamsFunc == nil && definition.check == nil {
			panic(fmt.Sprintf("official action %s has Go logic that officialActionLogic does not have", name))
		}
		definition.doc = selfDoc{title: official.Title, description: official.Description, category: official.Category, subcategory: official.Subcategory}
		definition.overrideIdentifier = official.Identifier
		definition.outputType = tokenType(official.Output)
		definition.minVersion = official.MinVersion
		definition.macOnly, definition.nonMacOnly = official.MacOnly, official.NonMacOnly
		definition.builtin = true
		definition.official = true
		if official.Fixed != nil {
			definition.appendParams = officialValue(official.Fixed).(map[string]any)
		}
		if official.Intent != "" {
			definition.appIntent = appleAppIntent(official.IntentName, official.Bundle, official.Intent)
		}
		for _, parameter := range official.Parameters {
			var enum = parameter.Enum
			if enum != "" {
				enum = officialEnumerationName(enum)
			}
			definition.parameters = append(definition.parameters, parameterDefinition{
				name: parameter.Name, key: parameter.Key, validType: tokenType(parameter.Type), enum: enum, defaultValue: officialValue(parameter.Default),
				optional: parameter.Optional, infinite: parameter.Infinite, literal: parameter.Literal,
			})
		}
		actions[name] = &definition
	}
}

// officialValue keeps whole numbers whole, because Shortcuts stores the two kinds differently.
func officialValue(value any) any {
	switch value := value.(type) {
	case json.Number:
		if whole, err := value.Int64(); err == nil {
			return int(whole)
		}
		var number, _ = value.Float64()
		return number
	case map[string]any:
		for key := range value {
			value[key] = officialValue(value[key])
		}
	case []any:
		for index := range value {
			value[index] = officialValue(value[index])
		}
	}
	return value
}

// officialEnumerationName keeps them apart from the action files, which declare some of the same names later.
func officialEnumerationName(name string) string { return "official" + capitalize(name) }

// onlyOfficialName reports whether definition is only the official name for
// what an action of ours also stores. It can be called, but an imported
// shortcut keeps our name for it.
func (definition *actionDefinition) onlyOfficialName(among map[string]*actionDefinition) bool {
	if !definition.official {
		return false
	}
	for name, other := range among {
		if other != nil && !other.official && strings.EqualFold(definitionIdentifier(name, other), definition.overrideIdentifier) {
			return true
		}
	}
	return false
}

func definitionIdentifier(name string, definition *actionDefinition) string {
	var saved = currentAction
	defer func() { currentAction = saved }()
	currentAction = actionReference{identifier: name, definition: *definition}
	return getFullActionIdentifier()
}
