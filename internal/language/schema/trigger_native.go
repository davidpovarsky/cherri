package schema

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
)

// NativeTriggerSpec describes an observed WorkflowKit trigger. Authorable
// definitions have a typed codec or explicit local-configuration grammar.
// Authoring availability does not assert on-device event execution.
type NativeTriggerSpec struct {
	Identifier     string
	EventKey       string
	Events         []string
	AppKey         string
	DiscoveredKeys []string
	Authorable     bool
	// Input identity is separate from trigger UUID and requires native evidence.
	InputName             string
	InputContentItemClass string
}

// NativeTriggerSpecs is the common registry for both dialects. Keep the seven
// pre-existing legacy families' wire semantics unchanged (M05).
// Source: iOS 27.2 simulator, 24B8117, WFNewTrigger parameter definitions.
var NativeTriggerSpecs = map[string]NativeTriggerSpec{
	"bluetooth":        {Identifier: "WFBluetoothTrigger", EventKey: "WFBluetoothConnectionType", Events: []string{"connect", "disconnect", "both"}, DiscoveredKeys: []string{"WFSelectedDevices"}, Authorable: true},
	"wifi":             {Identifier: "WFWifiTrigger", EventKey: "WFConnectionType", Events: []string{"joined", "disconnected", "both"}, DiscoveredKeys: []string{"WFNetworks", "WFRunAfterConnectionInterruption"}, Authorable: true},
	"stageManager":     {Identifier: "WFStageManagerTrigger", EventKey: "WFStageManagerType", Events: []string{"on", "off", "both"}, Authorable: true},
	"display":          {Identifier: "WFExternalDisplayTrigger", EventKey: "WFConnectionType", Events: []string{"connect", "disconnect", "both"}, Authorable: true, InputName: "DisplayInput", InputContentItemClass: "WFDisplayContentItem"},
	"charging":         {Identifier: "WFPlugInTrigger", EventKey: "WFConnectionType", Events: []string{"connect", "disconnect", "both"}, Authorable: true},
	"screenshot":       {Identifier: "WFScreenshotTrigger", DiscoveredKeys: []string{"ScreenshotLocations"}, Authorable: true, InputName: "ScreenshotInput", InputContentItemClass: "WFImageContentItem"},
	"battery":          {Identifier: "WFBatteryLevelTrigger", DiscoveredKeys: []string{"WFBatteryLevel", "WFBatteryLevelComparison"}, Authorable: true},
	"app":              {Identifier: "WFAppInFocusTrigger", EventKey: "WFAppState", Events: []string{"opened", "closed", "both"}, AppKey: "WFSelectedApps", Authorable: true, InputName: "AppInput", InputContentItemClass: "WFAppContentItem"},
	"notification":     {Identifier: "WFNotificationTrigger", AppKey: "SelectedApps", DiscoveredKeys: []string{"Conditions", "Title", "Subtitle", "Body"}, Authorable: true, InputName: "NotificationInput", InputContentItemClass: "WFNotificationContentItem"},
	"airplaneMode":     {Identifier: "WFAirplaneModeTrigger", EventKey: "WFAirplaneModeType", Events: []string{"on", "off", "both"}, Authorable: true},
	"lowPowerMode":     {Identifier: "WFLowPowerModeTrigger", EventKey: "WFLowPowerModeType", Events: []string{"on", "off", "both"}, Authorable: true},
	"carPlay":          {Identifier: "WFCarPlayConnectionTrigger", EventKey: "WFCarPlayConnectionType", Events: []string{"connect", "disconnect", "both"}, Authorable: true},
	"keyboard":         {Identifier: "WFKeyboardTrigger", EventKey: "WFConnectionType", Events: []string{"connect", "disconnect", "both"}, Authorable: true},
	"sleep":            {Identifier: "WFSleepTrigger", EventKey: "WFSleepMode", Events: []string{"wind_down", "bedtime", "wake_up"}, Authorable: true},
	"alarm":            {Identifier: "WFAlarmTrigger", EventKey: "WFAlarmState", Events: []string{"firing", "snoozed", "stopped"}, DiscoveredKeys: []string{"WFAlarms"}, Authorable: true},
	"arrive":           {Identifier: "WFArriveLocationTrigger", DiscoveredKeys: []string{"WFArriveLocation", "WFArriveTimeRange", "WFArriveStartTimeComponents", "WFArriveEndTimeComponents"}, Authorable: true},
	"leave":            {Identifier: "WFLeaveLocationTrigger", DiscoveredKeys: []string{"WFLeaveLocation", "WFLeaveTimeRange", "WFLeaveStartTimeComponents", "WFLeaveEndTimeComponents"}, Authorable: true},
	"email":            {Identifier: "WFEmailTrigger", DiscoveredKeys: []string{"WFEmailConditions", "WFEmailSender", "WFEmailSubjectContains", "WFEmailAccount", "WFEmailRecipient"}, Authorable: true, InputName: "EmailInput", InputContentItemClass: "WFEmailContentItem"},
	"message":          {Identifier: "WFMessageTrigger", DiscoveredKeys: []string{"WFMessageConditions", "WFMessageSender", "WFMessageContains"}, Authorable: true, InputName: "MessageInput", InputContentItemClass: "WFMessageContentItem"},
	"nfc":              {Identifier: "WFNFCTrigger", DiscoveredKeys: []string{"WFNFCTag"}, Authorable: true},
	"focus":            {Identifier: "WFUserFocusActivityTrigger", EventKey: "WFFocusEvent", Events: []string{"enable", "disable", "both"}, DiscoveredKeys: []string{"WFFocusMode"}, Authorable: true},
	"soundRecognition": {Identifier: "WFSoundRecognitionTrigger", DiscoveredKeys: []string{"WFSounds"}, Authorable: true},
	"timeOfDay":        {Identifier: "WFTimeOfDayTrigger", EventKey: "WFTimeEvent", Events: []string{"time", "sunrise", "sunset"}, DiscoveredKeys: []string{"WFTimeComponents", "WFTimeOffset", "WFRecurrence"}, Authorable: true},
	"wallet":           {Identifier: "WFWalletTransactionTrigger", DiscoveredKeys: []string{"WFWalletCards", "WFWalletMerchantTypes", "WFWalletMerchants"}, Authorable: true, InputName: "WalletInput", InputContentItemClass: "WFWalletTransactionContentItem"},
	"workout":          {Identifier: "WFWorkoutTrigger", EventKey: "WFWorkoutEvent", Events: []string{"start", "end", "both"}, DiscoveredKeys: []string{"WFWorkoutTypes"}, Authorable: true},
	"file":             {Identifier: "WFFileTrigger", DiscoveredKeys: []string{"__legacy_parameter__"}, Authorable: true, InputName: "FileInput", InputContentItemClass: "WFGenericFileContentItem"},
	"folder":           {Identifier: "WFFolderTrigger", DiscoveredKeys: []string{"__legacy_parameter__"}, Authorable: true},
	"diskMount":        {Identifier: "WFDiskMountTrigger", DiscoveredKeys: []string{"__legacy_parameter__"}, Authorable: true, InputName: "DiskMountInput", InputContentItemClass: "WFDiskContentItem"},
}

func init() {
	for family, spec := range NativeTriggerSpecs {
		if spec.Authorable {
			TriggerFamilies[family] = spec.Identifier
		}
	}
}

func lookupNativeTriggerSpec(family string) (NativeTriggerSpec, bool) {
	for key, spec := range NativeTriggerSpecs {
		if strings.EqualFold(key, family) {
			return spec, true
		}
	}
	return NativeTriggerSpec{}, false
}

func IsNativeTriggerFamily(family string) bool {
	_, ok := lookupNativeTriggerSpec(family)
	return ok
}

// The original seven directives retain their pre-existing shorthand syntax.
func IsLegacyShorthandTriggerFamily(family string) bool {
	switch strings.ToLower(family) {
	case "bluetooth", "wifi", "stagemanager", "display", "charging", "screenshot", "battery":
		return true
	}
	return false
}

func SupportedTriggerFamilies() string {
	keys := make([]string, 0, len(TriggerFamilies))
	for key := range TriggerFamilies {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return strings.Join(keys, ", ")
}

var triggerBundleID = regexp.MustCompile(`^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`)

// BuildNativeTriggerParameters encodes only proven authored fields. An app
// picker is a single BundleIdentifier dictionary, or an array of those
// dictionaries for multiple apps, as emitted by Apple's parameter state.
func BuildNativeTriggerParameters(family string, args map[string]any) (map[string]any, error) {
	spec, ok := lookupNativeTriggerSpec(family)
	if !ok || !spec.Authorable {
		return nil, fmt.Errorf("unsupported trigger family %q (native codec not verified)", family)
	}
	if _, err := NativeTriggerUUID(args); err != nil {
		return nil, err
	}
	platform, err := nativeTriggerPlatform(args)
	if err != nil {
		return nil, err
	}
	extra := map[string]any{}
	for key, value := range args {
		if key == "uuid" || key == "platform" {
			continue
		}
		if (key == "event" && spec.EventKey != "") || (key == "apps" && spec.AppKey != "") {
			continue
		}
		extra[key] = value
	}
	params := map[string]any{}
	if spec.EventKey != "" {
		event := spec.Events[0]
		if value, present := args["event"]; present {
			var valid bool
			event, valid = value.(string)
			if !valid {
				return nil, fmt.Errorf("trigger %q event must be a string", family)
			}
		}
		// Empty events in the original seven families historically selected the
		// default. Preserve that contract at the shared frontend boundary.
		if event == "" && IsLegacyShorthandTriggerFamily(family) {
			event = spec.Events[0]
		}
		found := false
		for _, item := range spec.Events {
			if item == event {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("invalid %s event %q; expected %s", family, event, strings.Join(spec.Events, ", "))
		}
		params[spec.EventKey] = event
	}
	if spec.AppKey != "" {
		var values []any
		switch v := args["apps"].(type) {
		case string:
			values = []any{v}
		case []any:
			values = v
		case []string:
			for _, app := range v {
				values = append(values, app)
			}
		default:
			return nil, fmt.Errorf("trigger %q requires apps: bundle identifier or list of identifiers", family)
		}
		if len(values) == 0 {
			return nil, fmt.Errorf("trigger %q requires at least one app", family)
		}
		var descriptors []any
		seen := map[string]bool{}
		for _, v := range values {
			id, ok := v.(string)
			if !ok || !triggerBundleID.MatchString(id) || seen[id] {
				return nil, fmt.Errorf("trigger %q invalid or duplicate app bundle identifier %v", family, v)
			}
			seen[id] = true
			descriptors = append(descriptors, map[string]any{"BundleIdentifier": id})
		}
		if len(descriptors) == 1 {
			params[spec.AppKey] = descriptors[0]
		} else {
			params[spec.AppKey] = descriptors
		}
	}
	if err := encodeExtendedTriggerFields(family, platform, extra, params); err != nil {
		return nil, err
	}
	return params, nil
}

// NativeTriggerUUID validates an optional authored identity without changing
// its spelling. Imported trigger identity is metadata, not a parameter value.
func NativeTriggerUUID(args map[string]any) (string, error) {
	var value, present = args["uuid"]
	if !present {
		return "", nil
	}
	if _, err := triggerUUID(value); err != nil {
		return "", fmt.Errorf("trigger uuid: %w", err)
	}
	return value.(string), nil
}

// DecodeNativeTriggerArguments is the shared Legacy/migration grammar. JSON
// is deliberately limited to literal configuration (no runtime evaluation).
func DecodeNativeTriggerArguments(family, input string) (map[string]any, error) {
	d := json.NewDecoder(strings.NewReader(input))
	d.UseNumber()
	open, err := d.Token()
	if err != nil || open != json.Delim('{') {
		return nil, fmt.Errorf("trigger %q expects a JSON object", family)
	}
	args := map[string]any{}
	for d.More() {
		token, err := d.Token()
		if err != nil {
			return nil, err
		}
		key, ok := token.(string)
		if !ok {
			return nil, fmt.Errorf("invalid trigger argument key")
		}
		if _, exists := args[key]; exists {
			return nil, fmt.Errorf("duplicate trigger argument %q", key)
		}
		value, err := decodeTriggerJSONValue(d, 0)
		if err != nil {
			return nil, err
		}
		args[key] = value
	}
	close, err := d.Token()
	if err != nil || close != json.Delim('}') {
		return nil, fmt.Errorf("unterminated trigger arguments")
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing trigger arguments")
	}
	if _, err := BuildNativeTriggerParameters(family, args); err != nil {
		return nil, err
	}
	return args, nil
}
