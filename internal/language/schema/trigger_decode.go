package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strings"
	"time"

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
	var platform, platformErr = nativeTriggerPlatformForParameters(family, params)
	if platformErr != nil {
		return "", nil, platformErr
	}
	var args = map[string]any{}
	if platform == "macos" {
		args["platform"] = platform
	}
	if spec.EventKey != "" {
		if event, present := params[spec.EventKey]; present {
			for name, value := range spec.EventValues {
				if event == value {
					event = name
				}
			}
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
	for _, field := range nativeTriggerFields(family, platform) {
		var raw, present = params[field.wire]
		if !present {
			continue
		}
		var value, err = decodeNativeTriggerField(strings.ToLower(family), platform, field, raw)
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

func decodeNativeTriggerField(family, platform string, field triggerField, raw any) (any, error) {
	// Most fields already have the same source and native shape. Reuse their
	// forward validators before considering the few transformed native types.
	if encoded, err := field.encode(raw); err == nil && nativeTriggerPlistEqual(encoded, raw) {
		return raw, nil
	}
	switch field.alias {
	case "senders", "recipients":
		return decodeTriggerContactHandles(raw)
	case "time", "start", "end":
		if platform == "macos" {
			return decodeMacTriggerClock(raw)
		}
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
	var args = map[string]any{
		"name":      outer["locationName"],
		"latitude":  decodeTriggerLocationNumber(location["latitude"]),
		"longitude": decodeTriggerLocationNumber(location["longitude"]),
	}
	for _, field := range triggerLocationNumbers {
		if value := location[field.key]; !nativeTriggerPlistEqual(value, field.defaultValue) {
			args[field.key] = decodeTriggerLocationNumber(value)
		}
	}
	var timestamp, timestampOK = location["timestamp"].(time.Time)
	if !timestampOK {
		return nil, fmt.Errorf("unsupported location timestamp")
	}
	if !timestamp.Equal(time.Unix(0, 0).UTC()) {
		args["timestamp"] = timestamp.UTC().Format(time.RFC3339Nano)
	}
	return args, nil
}

// A JSON integer token "-0" loses its sign during V2 migration. Retain the
// explicit real spelling through both renderers without relaxing plist types.
func decodeTriggerLocationNumber(raw any) any {
	if value, ok := raw.(float64); ok && value == 0 && math.Signbit(value) {
		return json.Number("-0.0")
	}
	return raw
}

// Normalize Go integer widths and slice carriers, not plist scalar values.
// Binary encoding itself can round a Date, and reflect.DeepEqual equates real
// negative and positive zero; neither is a sufficient natural-import gate.
func nativeTriggerPlistEqual(a, b any) bool {
	if av, anegative, ainteger := nativeTriggerInteger(a); ainteger {
		var bv, bnegative, binteger = nativeTriggerInteger(b)
		return binteger && av == bv && anegative == bnegative
	}
	switch x := a.(type) {
	case nil:
		return b == nil
	case plist.UID:
		var y, ok = b.(plist.UID)
		return ok && x == y
	case bool:
		var y, ok = b.(bool)
		return ok && x == y
	case string:
		var y, ok = b.(string)
		return ok && x == y
	case float32:
		return nativeTriggerPlistEqual(float64(x), b)
	case float64:
		var y float64
		switch value := b.(type) {
		case float32:
			y = float64(value)
		case float64:
			y = value
		default:
			return false
		}
		return x == y && math.Signbit(x) == math.Signbit(y)
	case time.Time:
		var y, ok = b.(time.Time)
		return ok && x.Equal(y)
	case []byte:
		var y, ok = b.([]byte)
		return ok && bytes.Equal(x, y)
	case map[string]any:
		var y, ok = b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for key, value := range x {
			var other, present = y[key]
			if !present || !nativeTriggerPlistEqual(value, other) {
				return false
			}
		}
		return true
	case []any, []string:
		var left, _ = nativeTriggerArray(a)
		var right, ok = nativeTriggerArray(b)
		if !ok || len(left) != len(right) {
			return false
		}
		for index, value := range left {
			if !nativeTriggerPlistEqual(value, right[index]) {
				return false
			}
		}
		return true
	}
	return false
}

func nativeTriggerInteger(value any) (uint64, bool, bool) {
	// A binary plist UID is a tagged reference, not an Integer despite its
	// uint64 Go representation. Never normalize away that native type.
	if _, uid := value.(plist.UID); uid {
		return 0, false, false
	}
	var reflected = reflect.ValueOf(value)
	if !reflected.IsValid() {
		return 0, false, false
	}
	switch reflected.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		var number = reflected.Int()
		return uint64(number), number < 0, true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return reflected.Uint(), false, true
	}
	return 0, false, false
}

func nativeTriggerArray(value any) ([]any, bool) {
	switch array := value.(type) {
	case []any:
		return array, true
	case []string:
		var result = make([]any, len(array))
		for index, item := range array {
			result[index] = item
		}
		return result, true
	}
	return nil, false
}
