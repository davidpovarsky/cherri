package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

type AutomationTrigger struct {
	WFTriggerIdentifier           string
	WFTriggerSerializedParameters map[string]any
	WFTriggerUUID                 string
	WFTriggerMinimumClientVersion string `plist:",omitempty"`
}

var automationTriggers []AutomationTrigger

var triggerIdentifiers = schema.TriggerFamilies

var validScreenshotLocations = []string{"photos", "files", "clipboard"}
var validStageManagerTypes = []string{"on", "off", "both"}
var validWifiConnectionTypes = []string{"joined", "disconnected", "both"}
var validConnectionTypes = []string{"connect", "disconnect", "both"}

func checkTriggerIdentifier(identifier string) {
	if triggerIdentifiers[identifier] == "" {
		var list = makeKeyList("Available triggers:", triggerIdentifiers, identifier)
		parserError(fmt.Sprintf("Invalid trigger identifier '%s'\n\n%s", identifier, list))
	}
}

func collectTrigger() {
	if !strings.Contains(lookAheadUntil('\n'), " ") {
		var collectIdentifier = collectUntil('\n')
		checkTriggerIdentifier(collectIdentifier)

		parserError("Expected trigger parameter(s), got only identifier")
	}

	var collectIdentifier = collectUntil(' ')
	if collectIdentifier == "" {
		parserError("Expected trigger identifier")
	}
	var official string
	collectIdentifier, official = schema.OfficialTriggerShorthand(collectIdentifier, strings.TrimPrefix(lookAheadUntil('\n'), " "))
	checkTriggerIdentifier(collectIdentifier)

	advance()

	var triggerParams = make(map[string]any)
	var authoredUUID string
	if !schema.IsLegacyShorthandTriggerFamily(collectIdentifier) || strings.HasPrefix(strings.TrimSpace(official), "{") {
		collectUntil('\n')
		args, err := schema.DecodeNativeTriggerArguments(collectIdentifier, strings.TrimSpace(official))
		if err != nil {
			parserError(err.Error())
			return
		}
		authoredUUID, err = schema.NativeTriggerUUID(args)
		if err != nil {
			parserError(err.Error())
			return
		}
		triggerParams, err = schema.BuildNativeTriggerParameters(collectIdentifier, args)
		if err != nil {
			parserError(err.Error())
			return
		}
	} else {
		switch collectIdentifier {
		case "screenshot":
			var list = valueList{name: "screenshot location", list: &validScreenshotLocations}
			triggerParams["ScreenshotLocations"] = list.parseList('\n')
		case "battery":
			var batteryLevel = collectUntil('\n')
			var batteryLevelFloat, err = strconv.ParseFloat(batteryLevel, 64)
			if err != nil {
				parserError("Invalid battery level: " + batteryLevel)
			}
			// -0.01 is to Compensate for battery level being required to be an actual decimal value.
			triggerParams["WFBatteryLevel"] = batteryLevelFloat - 0.01
		case "stageManager":
			var list = valueList{name: "stage manager type", list: &validStageManagerTypes}
			triggerParams["WFStageManagerType"] = list.parse('\n')
		case "wifi":
			var list = valueList{name: "wifi connection type", list: &validWifiConnectionTypes}
			triggerParams["WFConnectionType"] = list.parse('\n')
		case "bluetooth":
			var list = valueList{name: "bluetooth connection type", list: &validConnectionTypes}
			triggerParams["WFBluetoothConnectionType"] = list.parse('\n')
		case "display":
			var list = valueList{name: "display connection type", list: &validConnectionTypes}
			triggerParams["WFConnectionType"] = list.parse('\n')
		case "charging":
			var list = valueList{name: "charging connection type", list: &validConnectionTypes}
			triggerParams["WFConnectionType"] = list.parse('\n')
		}

	}
	var triggerUUID = authoredUUID
	if triggerUUID == "" {
		triggerUUID = createUUID(&collectIdentifier)
	}

	var identities = make([]string, 0, len(automationTriggers)+1)
	for _, trigger := range automationTriggers {
		identities = append(identities, trigger.WFTriggerUUID)
	}
	identities = append(identities, triggerUUID)
	if err := schema.ValidateNativeTriggerIdentities(identities); err != nil {
		parserError(err.Error())
		return
	}

	automationTriggers = append(automationTriggers, AutomationTrigger{
		WFTriggerIdentifier:           triggerIdentifiers[collectIdentifier],
		WFTriggerSerializedParameters: triggerParams,
		WFTriggerUUID:                 triggerUUID,
		WFTriggerMinimumClientVersion: schema.NativeTriggerMinimumClientVersion(triggerParams),
	})
}

func printAutomationsDebug() {
	fmt.Println(ansi("## AUTOMATIONS ##", bold))
	for _, trigger := range automationTriggers {
		fmt.Printf("Identifier: %s\nParams: %v\nUUID: %s\n---", trigger.WFTriggerIdentifier, trigger.WFTriggerSerializedParameters, trigger.WFTriggerUUID)
	}
	fmt.Print("\n\n")
}
