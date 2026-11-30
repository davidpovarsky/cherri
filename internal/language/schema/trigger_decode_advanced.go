package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"time"
)

func decodeTriggerConditions(family string, raw any) (any, error) {
	var wrapper, ok = raw.(map[string]any)
	var body, bodyOK = wrapper["Value"].(map[string]any)
	var rows, rowsOK = body["WFActionParameterFilterTemplates"].([]any)
	if !ok || !bodyOK || !rowsOK || wrapper["WFSerializationType"] != "WFContentPredicateTableTemplate" {
		return nil, fmt.Errorf("unsupported condition table")
	}
	var prefix, err = triggerIntRange(0, 1)(body["WFActionParameterFilterPrefix"])
	if err != nil {
		return nil, fmt.Errorf("unsupported condition match")
	}
	var match = "any"
	if prefix == int64(1) {
		match = "all"
	}
	var decodedRows = make([]any, 0, len(rows))
	for _, rawRow := range rows {
		var row, rowOK = rawRow.(map[string]any)
		var values, valuesOK = row["Values"].(map[string]any)
		if !rowOK || !valuesOK {
			return nil, fmt.Errorf("unsupported condition row")
		}
		var name string
		var value any
		for candidate, subject := range triggerConditionSubjects[family] {
			if subject.property != row["Property"] || !nativeTriggerPlistEqual(subject.operator, row["Operator"]) {
				continue
			}
			var nativeValue, present = values[subject.key]
			if !present {
				continue
			}
			value = nativeValue
			if encoded, encodeErr := subject.encode(nativeValue); encodeErr != nil || !nativeTriggerPlistEqual(encoded, nativeValue) {
				var decodeErr error
				value, decodeErr = decodeTriggerContactHandles(nativeValue)
				if decodeErr != nil {
					return nil, fmt.Errorf("unsupported condition value")
				}
			}
			name = candidate
			break
		}
		if name == "" {
			return nil, fmt.Errorf("unsupported condition subject or operator")
		}
		decodedRows = append(decodedRows, map[string]any{"field": name, "value": value})
	}
	return map[string]any{"match": match, "rows": decodedRows}, nil
}

func decodeTriggerRecurrence(raw any) (any, error) {
	var native, ok = raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unsupported recurrence")
	}
	var result = make(map[string]any, len(native))
	for key, value := range native {
		result[key] = value
	}
	if rawDays, present := native["weekdays"]; present {
		var days, daysOK = rawDays.([]any)
		if !daysOK {
			return nil, fmt.Errorf("unsupported recurrence weekdays")
		}
		var decoded = make([]any, 0, len(days))
		for _, rawDay := range days {
			var day, dayOK = rawDay.(map[string]any)
			if !dayOK {
				return nil, fmt.Errorf("unsupported recurrence weekday")
			}
			if every, present := day["every"]; present {
				decoded = append(decoded, every)
			} else {
				decoded = append(decoded, map[string]any{"day": day["weekDay"], "ordinal": day["nth"]})
			}
		}
		result["weekdays"] = decoded
	}
	if rawMonths, present := native["months"]; present {
		var months, monthsOK = rawMonths.([]any)
		if !monthsOK {
			return nil, fmt.Errorf("unsupported recurrence months")
		}
		var decoded = make([]any, 0, len(months))
		for _, rawMonth := range months {
			var month, monthOK = rawMonth.(map[string]any)
			if !monthOK {
				return nil, fmt.Errorf("unsupported recurrence month")
			}
			decoded = append(decoded, map[string]any{"index": month["index"], "leap": month["isLeapMonth"]})
		}
		result["months"] = decoded
	}
	if rawEnd, present := native["end"]; present {
		var end, endOK = rawEnd.(map[string]any)
		if !endOK || len(end) != 1 {
			return nil, fmt.Errorf("unsupported recurrence end")
		}
		if count, present := end["occurrences"]; present {
			result["end"] = map[string]any{"count": count}
		} else {
			var seconds, dateOK = end["date"].(float64)
			if !dateOK || math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds < -62135596800 || seconds > 253402300799 {
				return nil, fmt.Errorf("unsupported recurrence end date")
			}
			var whole, fraction = math.Modf(seconds)
			var date = time.Unix(int64(whole)+978307200, int64(math.Round(fraction*1e9))).UTC()
			result["end"] = map[string]any{"date": date.Format(time.RFC3339Nano)}
		}
	}
	if rawCalendar, present := native["calendar"]; present {
		var calendar, err = decodeTriggerCalendar(rawCalendar)
		if err != nil {
			return nil, err
		}
		result["calendar"] = calendar
	}
	return result, nil
}

func decodeTriggerCalendar(raw any) (any, error) {
	var data, ok = raw.([]byte)
	if !ok {
		return nil, fmt.Errorf("unsupported recurrence calendar")
	}
	var decoder = json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var decoded, err = decodeTriggerJSONValue(decoder, 0)
	if err != nil {
		return nil, fmt.Errorf("invalid recurrence calendar")
	}
	if _, err = decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("invalid recurrence calendar trailer")
	}
	var calendar, calendarOK = decoded.(map[string]any)
	var timezone, timezoneOK = calendar["timeZone"].(map[string]any)
	var locale, localeOK = calendar["locale"].(map[string]any)
	if !calendarOK || !timezoneOK || !localeOK {
		return nil, fmt.Errorf("unsupported recurrence calendar fields")
	}
	var result = map[string]any{
		"timezone": timezone["identifier"], "identifier": calendar["identifier"],
		"firstWeekday":           calendar["firstWeekday"],
		"minimumDaysInFirstWeek": calendar["minimumDaysInFirstWeek"],
	}
	// The forward codec emits an empty locale identifier when it is omitted.
	if locale["identifier"] != "" {
		result["locale"] = locale["identifier"]
	}
	for key, rawCurrent := range map[string]any{"current": calendar["current"], "localeCurrent": locale["current"]} {
		var current, currentErr = triggerIntRange(0, 1)(rawCurrent)
		if currentErr != nil {
			return nil, fmt.Errorf("unsupported current calendar or locale selector")
		}
		if current == int64(1) {
			result[key] = true
		}
	}
	if rawPreferences, present := locale["preferences"]; present {
		var preferences, preferencesOK = rawPreferences.(map[string]any)
		if !preferencesOK {
			return nil, fmt.Errorf("unsupported locale preferences")
		}
		var sourcePreferences = map[string]any{}
		for _, field := range nativeTriggerLocalePreferenceFields {
			if value, exists := preferences[field.wire]; exists {
				sourcePreferences[field.alias] = value
			}
		}
		if len(sourcePreferences) != len(preferences) {
			return nil, fmt.Errorf("unsupported locale preference field")
		}
		result["localePreferences"] = sourcePreferences
	}
	return result, nil
}
