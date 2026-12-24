package schema

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// NativeTriggerSpec describes an observed WorkflowKit trigger. Authorable
// definitions have a typed codec or explicit local-configuration grammar.
// Authoring availability does not assert on-device event execution.
type NativeTriggerSpec struct {
	Identifier string
	EventKey   string
	Events     []string
	// EventValues are the stored values of events that are not stored by name.
	EventValues                   map[string]string
	AppKey                        string
	DiscoveredKeys                []string
	Authorable                    bool
	RequiresOnDeviceConfiguration bool
	AllowsUnfilteredSelection     bool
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
	"wallet":           {Identifier: "WFWalletTransactionTrigger", DiscoveredKeys: []string{"WFWalletCards", "WFWalletMerchantTypes", "WFWalletMerchants"}, Authorable: true, AllowsUnfilteredSelection: true, InputName: "WalletInput", InputContentItemClass: "WFWalletTransactionContentItem"},
	"workout":          {Identifier: "WFWorkoutTrigger", EventKey: "WFWorkoutEvent", Events: []string{"start", "end", "both"}, DiscoveredKeys: []string{"WFWorkoutTypes"}, Authorable: true},
	"file":             {Identifier: "WFFileTrigger", DiscoveredKeys: []string{"__legacy_parameter__"}, Authorable: true, RequiresOnDeviceConfiguration: true, InputName: "FileInput", InputContentItemClass: "WFGenericFileContentItem"},
	"folder":           {Identifier: "WFFolderTrigger", DiscoveredKeys: []string{"__legacy_parameter__"}, Authorable: true, RequiresOnDeviceConfiguration: true},
	// The posture of a folding iPhone. No runtime of ours has the trigger; the values are those of upstream Cherri.
	"duo":       {Identifier: "WFMultiTaskingArrangementTrigger", EventKey: "WFArrangementMode", Events: []string{"open", "closed", "both"}, EventValues: map[string]string{"open": "ModeA", "closed": "ModeB", "both": "Any"}, Authorable: true},
	"diskMount": {Identifier: "WFDiskMountTrigger", DiscoveredKeys: []string{"__legacy_parameter__"}, Authorable: true, RequiresOnDeviceConfiguration: true, InputName: "DiskMountInput", InputContentItemClass: "WFDiskContentItem"},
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

// officialTriggerNames are the triggers that upstream Cherri names differently.
var officialTriggerNames = map[string]string{"charger": "charging", "carplay": "carPlay"}

// OfficialTriggerShorthand reads the trigger syntax of upstream Cherri that is
// not already Legacy syntax here, so its source also compiles with this
// compiler. It returns the family and its arguments as a JSON object, or
// arguments unchanged when they are something else.
func OfficialTriggerShorthand(name, arguments string) (family string, object string) {
	family = name
	if known, renamed := officialTriggerNames[name]; renamed {
		family = known
	}
	var value = strings.TrimSpace(arguments)
	if family == "battery" && value != "" {
		var comparison = map[byte]string{'>': "rises_above", '<': "falls_below"}[value[0]]
		var level, err = strconv.ParseFloat(strings.TrimSpace(value[1:]), 64)
		if comparison != "" && err == nil {
			// Upstream stores a comparison with the same offset as a plain level.
			return family, fmt.Sprintf(`{"level":%v,"comparison":%q}`, level-0.01, comparison)
		}
		return family, arguments
	}
	if family == "duo" && value == "either" {
		value = "both"
	}
	var spec, _ = lookupNativeTriggerSpec(family)
	if !IsLegacyShorthandTriggerFamily(family) && slices.Contains(spec.Events, value) {
		return family, fmt.Sprintf(`{"event":%q}`, value)
	}
	return family, arguments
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
		if value, named := spec.EventValues[event]; named {
			event = value
		}
		params[spec.EventKey] = event
	}
	if spec.AppKey != "" {
		var apps, err = buildNativeTriggerApps(args["apps"])
		if err != nil {
			return nil, fmt.Errorf("trigger %q apps: %w", family, err)
		}
		params[spec.AppKey] = apps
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
