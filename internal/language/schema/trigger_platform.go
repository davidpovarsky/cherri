package schema

import (
	"fmt"
	"strings"
	"time"
)

// These are the only date-field differences observed between the iOS 27.2
// and macOS 27.0 trigger parameter definitions. Native restoration and plist
// witnesses: docs/apple-runtime/triggers-27/platform-date-witness.jsonl.
// Platform is authored explicitly; the compiler host never selects the wire.
var nativeTriggerMacDateFields = map[string]map[string]string{
	"timeofday": {"time": "WFTime"},
	"arrive":    {"start": "WFArriveStartTime", "end": "WFArriveEndTime"},
	"leave":     {"start": "WFLeaveStartTime", "end": "WFLeaveEndTime"},
}

func nativeTriggerPlatform(args map[string]any) (string, error) {
	var raw, present = args["platform"]
	if !present {
		return "ios", nil
	}
	var platform, valid = raw.(string)
	if !valid || (platform != "ios" && platform != "macos") {
		return "", fmt.Errorf("trigger platform must be ios or macos")
	}
	return platform, nil
}

func nativeTriggerFields(family, platform string) []triggerField {
	var key = strings.ToLower(family)
	var fields = extendedTriggerFields[key]
	if platform != "macos" || len(nativeTriggerMacDateFields[key]) == 0 {
		return fields
	}
	var result = append([]triggerField(nil), fields...)
	for i := range result {
		if wire, present := nativeTriggerMacDateFields[key][result[i].alias]; present {
			result[i].wire = wire
			result[i].encode = triggerMacClock
		}
	}
	return result
}

func nativeTriggerFieldKey(family, platform, alias string) string {
	for _, field := range nativeTriggerFields(family, platform) {
		if field.alias == alias {
			return field.wire
		}
	}
	return ""
}

// Infer only a witnessed wire distinction. Mixed date and date-component
// fields are not a natural configuration and must retain their separate
// compatibility representation.
func nativeTriggerPlatformForParameters(family string, params map[string]any) (string, error) {
	var key = strings.ToLower(family)
	var ios, macos bool
	for _, field := range extendedTriggerFields[key] {
		var wire, different = nativeTriggerMacDateFields[key][field.alias]
		if !different {
			continue
		}
		if _, present := params[field.wire]; present {
			ios = true
		}
		if _, present := params[wire]; present {
			macos = true
		}
	}
	if ios && macos {
		return "", fmt.Errorf("trigger %s mixes iOS date components and macOS dates", family)
	}
	if macos {
		return "macos", nil
	}
	return "ios", nil
}

// Apple's WFDateSubstitutableState serializes a real plist Date, not a
// dictionary wrapper. HH:MM uses an explicit UTC reference day. A complete
// RFC3339 date supports natural import without discarding a native date,
// seconds, or fractional seconds.
func triggerMacClock(value any) (any, error) {
	var text, valid = value.(string)
	if !valid {
		return nil, fmt.Errorf("expected HH:MM or RFC3339 date for macOS")
	}
	if len(text) == 5 {
		var parsed, err = time.Parse("15:04", text)
		if err != nil {
			return nil, fmt.Errorf("expected 24-hour HH:MM")
		}
		return time.Date(2001, time.January, 1, parsed.Hour(), parsed.Minute(), 0, 0, time.UTC), nil
	}
	var parsed, err = time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return nil, fmt.Errorf("expected HH:MM or RFC3339 date for macOS")
	}
	return parsed.UTC(), nil
}

func decodeMacTriggerClock(value any) (any, error) {
	var date, valid = value.(time.Time)
	if !valid {
		return nil, fmt.Errorf("macOS clock parameter is not a plist Date")
	}
	date = date.UTC()
	if date.Year() == 2001 && date.Month() == time.January && date.Day() == 1 &&
		date.Second() == 0 && date.Nanosecond() == 0 {
		return date.Format("15:04"), nil
	}
	return date.Format(time.RFC3339Nano), nil
}
