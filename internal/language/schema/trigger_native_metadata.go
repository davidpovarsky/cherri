package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// These descriptor fields are present in the native serialized app selections,
// including the enriched exports in triggers-27/advanced-witness.json. Both
// directions use the same field table; source callers may still use bundle IDs.
var nativeTriggerAppFields = []triggerField{
	{"bundleIdentifier", "BundleIdentifier", triggerAppBundleIdentifier},
	{"name", "Name", triggerOptionalText},
	{"teamIdentifier", "TeamIdentifier", triggerOptionalText},
}

func triggerAppBundleIdentifier(value any) (any, error) {
	var identifier, ok = value.(string)
	if !ok || !triggerBundleID.MatchString(identifier) {
		return nil, fmt.Errorf("expected app bundle identifier")
	}
	return identifier, nil
}

func buildNativeTriggerApps(raw any) (any, error) {
	var values = triggerValues(raw)
	if len(values) == 0 {
		return nil, fmt.Errorf("requires at least one app")
	}
	var result = make([]any, 0, len(values))
	var seen = map[string]bool{}
	for _, value := range values {
		var source map[string]any
		if identifier, ok := value.(string); ok {
			source = map[string]any{"bundleIdentifier": identifier}
		} else {
			source, _ = value.(map[string]any)
		}
		if source == nil {
			return nil, fmt.Errorf("expected app bundle identifier or descriptor")
		}
		var descriptor = map[string]any{}
		for _, field := range nativeTriggerAppFields {
			var item, present = source[field.alias]
			if !present && field.alias != "bundleIdentifier" {
				continue
			}
			var encoded, err = field.encode(item)
			if err != nil {
				return nil, fmt.Errorf("app %s: %w", field.alias, err)
			}
			descriptor[field.wire] = encoded
		}
		if len(descriptor) != len(source) {
			return nil, fmt.Errorf("unsupported app descriptor field")
		}
		var identifier = descriptor["BundleIdentifier"].(string)
		if seen[identifier] {
			return nil, fmt.Errorf("duplicate app bundle identifier")
		}
		seen[identifier] = true
		result = append(result, descriptor)
	}
	if len(result) == 1 {
		return result[0], nil
	}
	return result, nil
}

func decodeNativeTriggerApps(raw any) (any, error) {
	var result = make([]any, 0)
	for _, value := range triggerValues(raw) {
		var descriptor, ok = value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("unsupported app descriptor")
		}
		var source = map[string]any{}
		for _, field := range nativeTriggerAppFields {
			if item, present := descriptor[field.wire]; present {
				source[field.alias] = item
			}
		}
		if len(source) != len(descriptor) {
			return nil, fmt.Errorf("unsupported app descriptor field")
		}
		if len(source) == 1 && source["bundleIdentifier"] != nil {
			result = append(result, source["bundleIdentifier"])
		} else {
			result = append(result, source)
		}
	}
	if len(result) == 1 {
		return result[0], nil
	}
	return result, nil
}

var nativeTriggerLocalePreferenceFields = []triggerField{
	{"languages", "langs", triggerCalendarLanguages},
	{"locale", "locale", triggerOptionalText},
}

func triggerCalendarLanguages(raw any) (any, error) {
	var values, ok = raw.([]any)
	if !ok {
		return nil, fmt.Errorf("expected locale language list")
	}
	var result = make([]any, 0, len(values))
	for _, value := range values {
		var language, err = triggerText(value)
		if err != nil {
			return nil, err
		}
		result = append(result, language)
	}
	return result, nil
}

func triggerCalendarPreferences(raw any) (any, error) {
	var source, ok = raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected locale preferences")
	}
	var result = map[string]any{}
	for _, field := range nativeTriggerLocalePreferenceFields {
		if value, present := source[field.alias]; present {
			var encoded, err = field.encode(value)
			if err != nil {
				return nil, fmt.Errorf("locale %s: %w", field.alias, err)
			}
			result[field.wire] = encoded
		}
	}
	if len(result) != len(source) {
		return nil, fmt.Errorf("unsupported locale preference")
	}
	return result, nil
}

func encodeNativeTriggerCalendar(current, localeCurrent bool, identifier, locale, weekday, minimumDays, timezone, preferences any) ([]byte, error) {
	var currentValue, localeCurrentValue int64
	if current {
		currentValue = 1
	}
	if localeCurrent {
		localeCurrentValue = 1
	}
	var localeValue = map[string]any{"current": localeCurrentValue, "identifier": locale}
	if preferences != nil {
		localeValue["preferences"] = preferences
	}
	var encoded, err = json.Marshal(map[string]any{
		"current": currentValue, "identifier": identifier, "locale": localeValue,
		"firstWeekday": weekday, "minimumDaysInFirstWeek": minimumDays,
		"timeZone": map[string]any{"identifier": timezone},
	})
	if err != nil {
		return nil, err
	}
	// The witnessed Foundation calendar encoder uses sorted JSON keys and
	// escaped slashes. This preserves its native data bytes without embedding
	// an opaque source payload or accepting arbitrary native fields.
	return bytes.ReplaceAll(encoded, []byte("/"), []byte(`\/`)), nil
}
