package schema

import (
	"fmt"
	"math"
	"reflect"
	"strings"

	"howett.net/plist"
)

// DecodeNativeTrigger reverses the shared authoring codecs. A successful decode
// is an exact, editable parameter representation, not an opaque preservation
// path. Unknown keys and native variants that the forward codec cannot express
// must remain in the caller's separate lossless import path.
func DecodeNativeTrigger(identifier string, params map[string]any) (string, map[string]any, error) {
	var family string
	var spec NativeTriggerSpec
	for name, candidate := range NativeTriggerSpecs {
		if candidate.Identifier == identifier && candidate.Authorable {
			family, spec = name, candidate
			break
		}
	}
	if family == "" || params == nil {
		return "", nil, fmt.Errorf("trigger has no verified natural parameter codec")
	}
	var args = map[string]any{}
	if spec.EventKey != "" {
		if event, present := params[spec.EventKey]; present {
			args["event"] = event
		}
	}
	if spec.AppKey != "" {
		var apps, err = decodeNativeTriggerApps(params[spec.AppKey])
		if err != nil {
			return "", nil, fmt.Errorf("trigger %s apps: %w", family, err)
		}
		args["apps"] = apps
	}
	for _, field := range extendedTriggerFields[strings.ToLower(family)] {
		var raw, present = params[field.wire]
		if !present {
			continue
		}
		var value, err = decodeNativeTriggerField(strings.ToLower(family), field, raw)
		if err != nil {
			return "", nil, fmt.Errorf("trigger %s parameter %s: %w", family, field.alias, err)
		}
		args[field.alias] = value
	}
	if strings.EqualFold(family, "battery") && params["WFBatteryLevelComparison"] == nil {
		var raw, ok = params["WFBatteryLevel"].(float64)
		if !ok || math.IsNaN(raw) || math.IsInf(raw, 0) {
			return "", nil, fmt.Errorf("battery level is not a native real")
		}
		if raw == 0.5 {
			delete(args, "level")
		} else {
			// Preserve the original shorthand's decimal compensation through the
			// actual forward codec; the equality gate rejects rounding drift.
			args["level"] = raw + 0.01
		}
	}
	switch strings.ToLower(family) {
	case "wallet":
		if len(params) == 0 {
			args["all"] = true
		}
	case "file", "folder", "diskmount":
		args["configureOnDevice"] = true
	}
	var encoded, err = BuildNativeTriggerParameters(family, args)
	if err != nil || !nativeTriggerPlistEqual(encoded, params) {
		return "", nil, fmt.Errorf("trigger %s contains parameters not exactly representable by its natural codec", family)
	}
	return family, args, nil
}

func decodeNativeTriggerField(family string, field triggerField, raw any) (any, error) {
	// Most fields already have the same source and native shape. Reuse their
	// forward validators before considering the few transformed native types.
	if encoded, err := field.encode(raw); err == nil && nativeTriggerPlistEqual(encoded, raw) {
		return raw, nil
	}
	switch field.alias {
	case "senders", "recipients":
		return decodeTriggerContactHandles(raw)
	case "time", "start", "end":
		return decodeTriggerClock(raw)
	case "location":
		return decodeTriggerLocation(raw)
	case "tag", "mode":
		var m, ok = raw.(map[string]any)
		if ok {
			return map[string]any{"identifier": m["Identifier"], "name": m["DisplayString"]}, nil
		}
	case "types":
		return decodeTriggerPickerField(raw, "activityType")
	case "merchantTypes":
		return decodeTriggerPickerField(raw, "merchantType")
	case "conditions":
		return decodeTriggerConditions(family, raw)
	case "recurrence":
		return decodeTriggerRecurrence(raw)
	case "level":
		// Legacy battery wire values include a -0.01 offset. DecodeNativeTrigger
		// removes it only when no comparison selector is present.
		if _, ok := raw.(float64); ok {
			return raw, nil
		}
	}
	return nil, fmt.Errorf("native value has no exact source representation")
}

func decodeTriggerPickerField(raw any, key string) (any, error) {
	var values = triggerValues(raw)
	var out = make([]any, 0, len(values))
	for _, value := range values {
		var m, ok = value.(map[string]any)
		if !ok || len(m) != 1 || m[key] == nil {
			return nil, fmt.Errorf("unsupported picker descriptor")
		}
		out = append(out, m[key])
	}
	if len(out) == 1 {
		return out[0], nil
	}
	return out, nil
}

func decodeTriggerContactHandles(raw any) (any, error) {
	var wrapper, ok = raw.(map[string]any)
	if !ok || wrapper["WFSerializationType"] != "WFContactFieldValue" {
		return nil, fmt.Errorf("unsupported contact filter")
	}
	var body, bodyOK = wrapper["Value"].(map[string]any)
	var entries, entriesOK = body["WFContactFieldValues"].([]any)
	if !bodyOK || !entriesOK {
		return nil, fmt.Errorf("unsupported contact entries")
	}
	var out = make([]any, 0, len(entries))
	for _, entry := range entries {
		var m, entryOK = entry.(map[string]any)
		var serialized, serializedOK = m["SerializedEntry"].(map[string]any)
		if !entryOK || !serializedOK || len(serialized) != 1 {
			return nil, fmt.Errorf("unsupported contact entry")
		}
		var value any
		if email, present := serialized["link.contentkit.emailaddress"]; present {
			value = email
		} else {
			value = serialized["link.contentkit.phonenumber"]
		}
		if _, isText := value.(string); !isText {
			return nil, fmt.Errorf("unsupported contact handle")
		}
		out = append(out, value)
	}
	return out, nil
}

func decodeTriggerClock(raw any) (any, error) {
	var m, ok = raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unsupported clock components")
	}
	var hour, hourErr = triggerIntRange(0, 23)(m["hour"])
	var minute, minuteErr = triggerIntRange(0, 59)(m["minute"])
	if hourErr != nil || minuteErr != nil {
		return nil, fmt.Errorf("invalid clock components")
	}
	return fmt.Sprintf("%02d:%02d", hour, minute), nil
}

func decodeTriggerLocation(raw any) (any, error) {
	var outer, ok = raw.(map[string]any)
	var placemark, placemarkOK = outer["placemark"].(map[string]any)
	var location, locationOK = placemark["location"].(map[string]any)
	if !ok || !placemarkOK || !locationOK {
		return nil, fmt.Errorf("unsupported coordinate location")
	}
	return map[string]any{"name": outer["locationName"], "latitude": location["latitude"], "longitude": location["longitude"]}, nil
}

// Compare through the production plist codec so integer Go widths and slice
// carriers normalize as they do during compilation. Plist real, integer, bool,
// date and data types remain distinct; no JSON or workflow normalization occurs.
func nativeTriggerPlistEqual(a, b any) bool {
	var normalized [2]any
	for i, value := range []any{a, b} {
		var encoded, err = plist.Marshal(value, plist.BinaryFormat)
		if err != nil {
			return false
		}
		if _, err = plist.Unmarshal(encoded, &normalized[i]); err != nil {
			return false
		}
	}
	return reflect.DeepEqual(normalized[0], normalized[1])
}
