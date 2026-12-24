package main

import (
	"fmt"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

// Shared triggers take a JSON object, as in V2's legacy syntax:
//
//	#trigger timeOfDay {"event": "sunrise", "offset": -15}
//
// A trigger this compiler also has keeps its own syntax and additionally takes
// the object, which reaches the parameters its own syntax does not have.

const sharedTriggerOutput = "TriggerOutput"

func init() {
	for family, identifier := range schema.TriggerFamilies {
		if triggerIdentifiers[family] == "" {
			triggerIdentifiers[family] = identifier
			sharedTriggerFamilies[family] = true
		}
	}
	for _, input := range schema.NativeTriggerInputs() {
		globals[input.Name] = varValue{variableType: sharedTriggerOutput, valueType: Variable, value: input.Name}
	}
}

// sharedTriggerFamilies are the triggers only the shared definitions have.
var sharedTriggerFamilies = map[string]bool{}

func sharedTriggerInputIdentifier(name string) string {
	var input, _ = schema.LookupNativeTriggerInput(name)
	return input.Identifier
}

func usesSharedTrigger(identifier string) bool {
	return sharedTriggerFamilies[identifier] || strings.HasPrefix(strings.TrimSpace(lookAheadUntil('\n')), "{")
}

func collectSharedTrigger(name string) {
	var family = name
	for candidate, identifier := range schema.TriggerFamilies {
		// The two compilers name some triggers differently, such as charger and charging.
		if identifier == triggerIdentifiers[name] {
			family = candidate
		}
	}

	var object string
	family, object = schema.OfficialTriggerShorthand(family, strings.TrimSpace(collectUntil('\n')))
	if !strings.HasPrefix(object, "{") {
		object = fmt.Sprintf("{\"event\": %q}", strings.TrimSpace(object))
	}
	var arguments, err = schema.DecodeNativeTriggerArguments(family, object)
	if err != nil {
		parserError(err.Error())
	}
	var triggerUUID, uuidErr = schema.NativeTriggerUUID(arguments)
	if uuidErr != nil {
		parserError(uuidErr.Error())
	}
	var parameters, parametersErr = schema.BuildNativeTriggerParameters(family, arguments)
	if parametersErr != nil {
		parserError(parametersErr.Error())
	}
	if triggerUUID == "" {
		triggerUUID = createUUID(&name)
	}

	var identities = []string{triggerUUID}
	for _, trigger := range automationTriggers {
		identities = append(identities, trigger.WFTriggerUUID)
	}
	if identityErr := schema.ValidateNativeTriggerIdentities(identities); identityErr != nil {
		parserError(fmt.Sprintf("Trigger '%s': %s", name, identityErr))
	}

	automationTriggers = append(automationTriggers, AutomationTrigger{
		WFTriggerIdentifier:           triggerIdentifiers[name],
		WFTriggerSerializedParameters: parameters,
		WFTriggerUUID:                 triggerUUID,
		WFTriggerMinimumClientVersion: schema.NativeTriggerMinimumClientVersion(parameters),
	})
}
