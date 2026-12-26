package schema

import (
	"encoding/json"
	"fmt"
	"math"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// All these field codecs are backed by the native iOS 27.2 parameter-state
// witnesses in docs/apple-runtime/triggers-27. They do not fetch private picker
// entries, enroll device resources, or enable any automation.
type triggerFieldCodec func(any) (any, error)
type triggerField struct {
	alias, wire string
	encode      triggerFieldCodec
}

type triggerRecordField struct {
	key      string
	encode   triggerFieldCodec
	optional bool
}

func triggerText(v any) (any, error) {
	if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
		return s, nil
	}
	return nil, fmt.Errorf("expected nonempty literal text")
}
func triggerOptionalText(v any) (any, error) {
	if s, ok := v.(string); ok {
		return s, nil
	}
	return nil, fmt.Errorf("expected literal text")
}
func triggerBool(v any) (any, error) {
	if b, ok := v.(bool); ok {
		return b, nil
	}
	return nil, fmt.Errorf("expected boolean")
}
func triggerIntRange(min, max int64) triggerFieldCodec {
	return func(v any) (any, error) {
		var n int64
		switch x := v.(type) {
		case int:
			n = int64(x)
		case int64:
			n = x
		case uint64:
			if x > math.MaxInt64 {
				return nil, fmt.Errorf("integer too large")
			}
			n = int64(x)
		case json.Number:
			var err error
			n, err = x.Int64()
			if err != nil {
				return nil, fmt.Errorf("expected integer")
			}
		default:
			return nil, fmt.Errorf("expected integer")
		}
		if n < min || n > max {
			return nil, fmt.Errorf("integer outside [%d,%d]", min, max)
		}
		return n, nil
	}
}
func triggerNumberRange(min, max float64) triggerFieldCodec {
	return func(v any) (any, error) {
		var f float64
		switch x := v.(type) {
		case int:
			f = float64(x)
		case int64:
			f = float64(x)
		case float64:
			f = x
		case json.Number:
			var err error
			f, err = x.Float64()
			if err != nil {
				return nil, fmt.Errorf("expected number")
			}
		default:
			return nil, fmt.Errorf("expected number")
		}
		if math.IsNaN(f) || math.IsInf(f, 0) || f < min || f > max {
			return nil, fmt.Errorf("number outside [%g,%g]", min, max)
		}
		return f, nil
	}
}
func triggerEnum(choices ...string) triggerFieldCodec {
	return func(v any) (any, error) {
		s, ok := v.(string)
		if ok {
			for _, choice := range choices {
				if s == choice {
					return s, nil
				}
			}
		}
		return nil, fmt.Errorf("expected one of %s", strings.Join(choices, ", "))
	}
}
func triggerUUID(v any) (any, error) {
	s, ok := v.(string)
	if !ok {
		return nil, fmt.Errorf("expected UUID")
	}
	u, err := uuid.Parse(s)
	if err != nil || len(s) != 36 || u.String() != strings.ToLower(s) {
		return nil, fmt.Errorf("expected canonical UUID")
	}
	return strings.ToUpper(u.String()), nil
}
func triggerRecord(fields ...triggerRecordField) triggerFieldCodec {
	return func(v any) (any, error) {
		input, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("expected record")
		}
		out := map[string]any{}
		for _, f := range fields {
			raw, present := input[f.key]
			if !present {
				if f.optional {
					continue
				}
				return nil, fmt.Errorf("missing %s", f.key)
			}
			value, err := f.encode(raw)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", f.key, err)
			}
			out[f.key] = value
		}
		if len(out) != len(input) {
			return nil, fmt.Errorf("unexpected record field")
		}
		return out, nil
	}
}
func triggerValues(v any) []any {
	switch a := v.(type) {
	case []any:
		return a
	case []string:
		out := make([]any, len(a))
		for i, item := range a {
			out[i] = item
		}
		return out
	default:
		return []any{v}
	}
}

// Apple's picker states collapse a singleton into the serialized item itself.
func triggerPicker(codec triggerFieldCodec) triggerFieldCodec {
	return func(v any) (any, error) {
		values := triggerValues(v)
		if len(values) == 0 {
			return nil, fmt.Errorf("empty selection; omit the field or explicitly choose all")
		}
		out := make([]any, 0, len(values))
		seen := map[string]bool{}
		for _, item := range values {
			x, err := codec(item)
			if err != nil {
				return nil, err
			}
			key, err := json.Marshal(x)
			if err != nil {
				return nil, err
			}
			if seen[string(key)] {
				return nil, fmt.Errorf("duplicate picker selection")
			}
			seen[string(key)] = true
			out = append(out, x)
		}
		if len(out) == 1 {
			return out[0], nil
		}
		return out, nil
	}
}
func triggerNumberPicker(key string) triggerFieldCodec {
	return triggerPicker(func(v any) (any, error) {
		n, err := triggerIntRange(1, math.MaxInt32)(v)
		if err != nil {
			return nil, err
		}
		return map[string]any{key: n}, nil
	})
}
func triggerINObject(v any) (any, error) {
	r, err := triggerRecord(triggerRecordField{"identifier", triggerText, false}, triggerRecordField{"name", triggerText, false})(v)
	if err != nil {
		return nil, err
	}
	m := r.(map[string]any)
	return map[string]any{"Identifier": m["identifier"], "DisplayString": m["name"]}, nil
}

var phoneHandlePattern = regexp.MustCompile(`^\+?[0-9]{3,20}$`)

func triggerContactHandles(email bool) triggerFieldCodec {
	return func(v any) (any, error) {
		values := triggerValues(v)
		if len(values) == 0 {
			return nil, fmt.Errorf("empty contact filter")
		}
		entries := make([]any, 0, len(values))
		seen := map[string]bool{}
		for _, item := range values {
			raw, err := triggerText(item)
			if err != nil {
				return nil, err
			}
			s := raw.(string)
			var kind int64
			var key string
			if email || strings.Contains(s, "@") {
				a, err := mail.ParseAddress(s)
				if err != nil || a.Address != s || a.Name != "" {
					return nil, fmt.Errorf("expected literal email address")
				}
				kind, key = 2, "link.contentkit.emailaddress"
			} else {
				if !phoneHandlePattern.MatchString(s) {
					return nil, fmt.Errorf("expected phone number or email address")
				}
				kind, key = 1, "link.contentkit.phonenumber"
			}
			if seen[s] {
				return nil, fmt.Errorf("duplicate contact filter")
			}
			seen[s] = true
			entries = append(entries, map[string]any{"EntryType": kind, "SerializedEntry": map[string]any{key: s}})
		}
		return map[string]any{"WFSerializationType": "WFContactFieldValue", "Value": map[string]any{"WFContactFieldValues": entries}}, nil
	}
}
func triggerClock(v any) (any, error) {
	s, ok := v.(string)
	if !ok {
		return nil, fmt.Errorf("expected HH:MM")
	}
	t, err := time.Parse("15:04", s)
	if err != nil || len(s) != 5 {
		return nil, fmt.Errorf("expected 24-hour HH:MM")
	}
	return map[string]any{"hour": int64(t.Hour()), "minute": int64(t.Minute())}, nil
}

// These native CLLocation scalars are present in the Apple location-contact
// witness. Keep their old defaults for concise authored locations, but preserve
// selected-location metadata instead of forcing an exact import into fallback.
var triggerLocationNumbers = []struct {
	key          string
	defaultValue float64
}{
	{"altitude", 0},
	{"horizontalAccuracy", 0},
	{"verticalAccuracy", -1},
	{"course", -1},
	{"speed", -1},
}

func triggerLocationTimestamp(v any) (any, error) {
	var value, ok = v.(string)
	if !ok {
		return nil, fmt.Errorf("expected RFC3339 timestamp")
	}
	var timestamp, err = time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return nil, fmt.Errorf("expected RFC3339 timestamp: %w", err)
	}
	return timestamp.UTC(), nil
}

func triggerLocation(v any) (any, error) {
	var fields = []triggerRecordField{
		{"name", triggerText, false},
		{"latitude", triggerNumberRange(-90, 90), false},
		{"longitude", triggerNumberRange(-180, 180), false},
		{"timestamp", triggerLocationTimestamp, true},
	}
	for _, field := range triggerLocationNumbers {
		fields = append(fields, triggerRecordField{field.key, triggerNumberRange(-math.MaxFloat64, math.MaxFloat64), true})
	}
	var r, err = triggerRecord(fields...)(v)
	if err != nil {
		return nil, err
	}
	var m = r.(map[string]any)
	var location = map[string]any{
		"latitude": m["latitude"], "longitude": m["longitude"],
		"timestamp": time.Unix(0, 0).UTC(),
	}
	for _, field := range triggerLocationNumbers {
		location[field.key] = field.defaultValue
		if value, present := m[field.key]; present {
			location[field.key] = value
		}
	}
	if value, present := m["timestamp"]; present {
		location["timestamp"] = value
	}
	return map[string]any{"locationName": m["name"], "placemark": map[string]any{"location": location}}, nil
}

var triggerFieldChoices = map[string][]string{
	"ScreenshotLocations":      {"photos", "files", "clipboard"},
	"WFBatteryLevelComparison": {"equals", "rises_above", "falls_below"},
	"WFTimeOffset":             {"4_hours_before", "3_hours_before", "2_hours_before", "1_hour_before", "45_mins_before", "30_mins_before", "15_mins_before", "at_time", "15_mins_after", "30_mins_after", "45_mins_after", "1_hour_after", "2_hours_after", "3_hours_after", "4_hours_after"},
}

var extendedTriggerFields = map[string][]triggerField{
	"wifi":       {{"networks", "WFNetworks", triggerPicker(triggerText)}, {"runAfterInterruption", "WFRunAfterConnectionInterruption", triggerBool}},
	"bluetooth":  {{"devices", "WFSelectedDevices", triggerPicker(triggerUUID)}},
	"screenshot": {{"locations", "ScreenshotLocations", triggerScreenshotLocations}},
	"battery":    {{"level", "WFBatteryLevel", triggerNumberRange(0, 100)}, {"comparison", "WFBatteryLevelComparison", triggerEnum(triggerFieldChoices["WFBatteryLevelComparison"]...)}},
	"alarm": {{"alarms", "WFAlarms", triggerPicker(triggerRecord(
		triggerRecordField{"alarmID", triggerUUID, false}, triggerRecordField{"cachedDescription", triggerText, false}, triggerRecordField{"isSleepAlarm", triggerBool, false},
	))}},
	"workout": {{"types", "WFWorkoutTypes", triggerNumberPicker("activityType")}},
	"wallet": {
		{"cards", "WFWalletCards", triggerPicker(triggerRecord(triggerRecordField{"passUniqueID", triggerText, false}, triggerRecordField{"cachedDescription", triggerText, false}))},
		{"merchantTypes", "WFWalletMerchantTypes", triggerNumberPicker("merchantType")},
		{"merchants", "WFWalletMerchants", triggerPicker(triggerRecord(triggerRecordField{"displayName", triggerText, false}, triggerRecordField{"uniqueIdentifier", triggerText, false}, triggerRecordField{"logoURL", triggerOptionalText, false}, triggerRecordField{"merchantType", triggerIntRange(1, math.MaxInt32), false}))},
	},
	"email": {
		{"senders", "WFEmailSender", triggerContactHandles(true)}, {"recipients", "WFEmailRecipient", triggerContactHandles(true)},
		{"subject", "WFEmailSubjectContains", triggerText},
		{"accounts", "WFEmailAccount", triggerPicker(triggerRecord(triggerRecordField{"accountIdentifier", triggerText, false}, triggerRecordField{"cachedDescription", triggerText, false}))}, {"conditions", "WFEmailConditions", triggerTypedConditions("email")},
	},
	"message":          {{"senders", "WFMessageSender", triggerContactHandles(false)}, {"contains", "WFMessageContains", triggerText}, {"conditions", "WFMessageConditions", triggerTypedConditions("message")}},
	"notification":     {{"title", "Title", triggerText}, {"subtitle", "Subtitle", triggerText}, {"body", "Body", triggerText}, {"conditions", "Conditions", triggerTypedConditions("notification")}},
	"nfc":              {{"tag", "WFNFCTag", triggerINObject}},
	"focus":            {{"mode", "WFFocusMode", triggerINObject}},
	"soundrecognition": {{"sounds", "WFSounds", triggerPicker(triggerText)}},
	"timeofday": {
		{"time", "WFTimeComponents", triggerClock},
		{"offset", "WFTimeOffset", triggerEnum(triggerFieldChoices["WFTimeOffset"]...)},
		{"recurrence", "WFRecurrence", triggerRecurrence},
	},
	"arrive": {{"location", "WFArriveLocation", triggerLocation}, {"start", "WFArriveStartTimeComponents", triggerClock}, {"end", "WFArriveEndTimeComponents", triggerClock}},
	"leave":  {{"location", "WFLeaveLocation", triggerLocation}, {"start", "WFLeaveStartTimeComponents", triggerClock}, {"end", "WFLeaveEndTimeComponents", triggerClock}},
}

func encodeExtendedTriggerFields(family, platform string, args, params map[string]any) error {
	f := strings.ToLower(family)
	// The OS keeps local bookmark / legacy trigger data in its own database.
	// A shared shortcut may carry an unconfigured trigger header but not a
	// fabricated, transferable security-scoped bookmark.
	spec, _ := lookupNativeTriggerSpec(family)
	if spec.RequiresOnDeviceConfiguration {
		if len(args) != 1 || args["configureOnDevice"] != true {
			return fmt.Errorf("trigger %q requires configureOnDevice: true; select the resource in Shortcuts", family)
		}
		return nil
	}
	if _, has := args["conditions"]; has {
		for _, k := range []string{"title", "subtitle", "body", "subject", "senders", "recipients", "accounts", "contains"} {
			if _, ok := args[k]; ok {
				return fmt.Errorf("conditions cannot be combined with %s", k)
			}
		}
	}
	if spec.AllowsUnfilteredSelection {
		if v, ok := args["all"]; ok {
			if v != true || len(args) != 1 {
				return fmt.Errorf("wallet all: true is exclusive with specific selections")
			}
			return nil
		}
	}
	for _, field := range nativeTriggerFields(family, platform) {
		if value, ok := args[field.alias]; ok {
			encoded, err := field.encode(value)
			if err != nil {
				return fmt.Errorf("trigger %q parameter %q: %w", family, field.alias, err)
			}
			params[field.wire] = encoded
			delete(args, field.alias)
		}
	}
	for key := range args {
		return fmt.Errorf("unsupported parameter %q for trigger %q", key, family)
	}
	switch f {
	case "battery":
		if level, ok := params["WFBatteryLevel"]; ok {
			if params["WFBatteryLevelComparison"] == nil {
				params["WFBatteryLevel"] = level.(float64) - 0.01
			}
		} else {
			if params["WFBatteryLevelComparison"] != nil {
				return fmt.Errorf("battery comparison requires level")
			}
			params["WFBatteryLevel"] = 0.5
		}
	case "screenshot":
		if params["ScreenshotLocations"] == nil {
			params["ScreenshotLocations"] = []string{"photos"}
		}
	case "wifi":
		// Apple has no exportable combined joined/disconnected variant on iOS 27.2.
		// Keep historical bare event compatibility, but reject newly configured invalid combinations.
		if params["WFConnectionType"] == "both" && (params["WFNetworks"] != nil || params["WFRunAfterConnectionInterruption"] != nil) {
			return fmt.Errorf("configured Wi-Fi both is not a native variant; declare joined and disconnected separately")
		}
	case "email", "message", "wallet":
		if len(params) == 0 {
			return fmt.Errorf("trigger %q requires at least one filter (wallet may explicitly use all: true)", family)
		}
	case "nfc":
		if params["WFNFCTag"] == nil {
			return fmt.Errorf("nfc requires tag identifier and name")
		}
	case "focus":
		if params["WFFocusMode"] == nil {
			return fmt.Errorf("focus requires mode identifier and name")
		}
	case "soundrecognition":
		if params["WFSounds"] == nil {
			return fmt.Errorf("soundRecognition requires at least one sound")
		}
	case "timeofday":
		timeKey := nativeTriggerFieldKey(family, platform, "time")
		if params["WFTimeEvent"] == "time" {
			if params[timeKey] == nil || params["WFTimeOffset"] != nil {
				return fmt.Errorf("timeOfDay time requires HH:MM and does not accept solar offset")
			}
		} else if params[timeKey] != nil {
			return fmt.Errorf("solar timeOfDay does not accept a clock time")
		}
		if params["WFRecurrence"] == nil && platform == "ios" {
			params["WFRecurrence"] = map[string]any{"frequency": int64(3), "interval": int64(1)}
		}
	case "arrive", "leave":
		prefix := "WFArrive"
		if f == "leave" {
			prefix = "WFLeave"
		}
		if params[prefix+"Location"] == nil {
			return fmt.Errorf("%s requires a named coordinate location", family)
		}
		start, end := params[nativeTriggerFieldKey(family, platform, "start")] != nil, params[nativeTriggerFieldKey(family, platform, "end")] != nil
		if start != end {
			return fmt.Errorf("%s time range requires both start and end", family)
		}
		params[prefix+"TimeRange"] = start
	}
	return nil
}

// Apple emits the date-components trigger minimum separately from workflow
// minimum-version metadata (captured on iOS 27.2 / build 24B8117).
func NativeTriggerMinimumClientVersion(params map[string]any) string {
	for _, key := range []string{"WFTimeComponents", "WFArriveStartTimeComponents", "WFArriveEndTimeComponents", "WFLeaveStartTimeComponents", "WFLeaveEndTimeComponents"} {
		if params[key] != nil {
			return "5114"
		}
	}
	return ""
}

// Reject duplicate nested JSON keys as well as dynamic/nonliteral syntax.
func decodeTriggerJSONValue(d *json.Decoder, depth int) (any, error) {
	if depth > 32 {
		return nil, fmt.Errorf("trigger argument nesting too deep")
	}
	token, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch token {
	case json.Delim('{'):
		out := map[string]any{}
		for d.More() {
			k, err := d.Token()
			if err != nil {
				return nil, err
			}
			key, ok := k.(string)
			if !ok {
				return nil, fmt.Errorf("invalid record key")
			}
			if _, ok := out[key]; ok {
				return nil, fmt.Errorf("duplicate record key %q", key)
			}
			v, err := decodeTriggerJSONValue(d, depth+1)
			if err != nil {
				return nil, err
			}
			out[key] = v
		}
		end, err := d.Token()
		if err != nil || end != json.Delim('}') {
			return nil, fmt.Errorf("unterminated record")
		}
		return out, nil
	case json.Delim('['):
		out := []any{}
		for d.More() {
			v, err := decodeTriggerJSONValue(d, depth+1)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		end, err := d.Token()
		if err != nil || end != json.Delim(']') {
			return nil, fmt.Errorf("unterminated list")
		}
		return out, nil
	default:
		switch v := token.(type) {
		case string, bool:
			return v, nil
		case json.Number:
			if _, err := strconv.ParseFloat(v.String(), 64); err != nil {
				return nil, fmt.Errorf("invalid number")
			}
			return v, nil
		}
		return nil, fmt.Errorf("unsupported literal trigger value")
	}
}
