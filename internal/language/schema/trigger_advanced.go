package schema

import (
	"encoding/json"
	"fmt"
	"time"
)

func triggerScreenshotLocations(v any) (any, error) {
	values := triggerValues(v)
	// The original screenshot syntax defaults an empty list to photos.
	// triggerValues keeps nil and non-list values distinct from an empty list.
	if len(values) == 0 {
		return []string{"photos"}, nil
	}
	out := []string{}
	for _, value := range values {
		v, e := triggerEnum(triggerFieldChoices["ScreenshotLocations"]...)(value)
		if e != nil {
			return nil, e
		}
		// Preserve the authored order and repeated locations accepted by both
		// original frontends; this is not a set-valued picker field.
		out = append(out, v.(string))
	}
	return out, nil
}

type triggerConditionSubject struct {
	property, key string
	operator      int64
	encode        triggerFieldCodec
}

var triggerConditionSubjects = map[string]map[string]triggerConditionSubject{
	"notification": {
		"title": {"Title", "Title", 0, triggerText}, "subtitle": {"Subtitle", "Subtitle", 0, triggerText}, "body": {"Body", "Body", 0, triggerText},
	},
	"email": {
		"sender": {"Sender", "Email", 0, triggerContactHandles(true)}, "subject": {"Subject", "Text", 1, triggerText},
		"account":   {"Account", "Account", 0, triggerPicker(triggerRecord(triggerRecordField{"accountIdentifier", triggerText, false}, triggerRecordField{"cachedDescription", triggerText, false}))},
		"recipient": {"Recipient", "Email", 0, triggerContactHandles(true)},
	},
	"message": {
		"sender": {"Sender", "Sender", 0, triggerContactHandles(false)}, "message": {"Message", "Text", 1, triggerText},
	},
}

// The source grammar describes logical conditions, not native plist keys.
// Every subject/operator/value-key tuple is from the iOS 27.2 registry and
// the advanced-witness native round trips.
func triggerTypedConditions(family string) triggerFieldCodec {
	return func(v any) (any, error) {
		m, ok := v.(map[string]any)
		if !ok || len(m) != 2 {
			return nil, fmt.Errorf("expected conditions record with match and rows")
		}
		match, e := triggerEnum("all", "any")(m["match"])
		if e != nil {
			return nil, e
		}
		rows, ok := m["rows"].([]any)
		if !ok || len(rows) == 0 {
			return nil, fmt.Errorf("conditions require at least one row")
		}
		prefix := int64(0)
		if match == "all" {
			prefix = 1
		}
		result := make([]any, 0, len(rows))
		seen := map[string]bool{}
		for i, value := range rows {
			r, ok := value.(map[string]any)
			if !ok || len(r) != 2 {
				return nil, fmt.Errorf("condition row requires field and value")
			}
			name, ok := r["field"].(string)
			if !ok {
				return nil, fmt.Errorf("condition field must be a name")
			}
			sub, ok := triggerConditionSubjects[family][name]
			if !ok {
				return nil, fmt.Errorf("unsupported %s condition field %q", family, name)
			}
			if seen[name] {
				return nil, fmt.Errorf("duplicate condition field %s", name)
			}
			seen[name] = true
			encoded, e := sub.encode(r["value"])
			if e != nil {
				return nil, fmt.Errorf("condition %s: %w", name, e)
			}
			removable := family == "notification" || i != 0
			if !removable && name != "sender" && !(family == "email" && name == "subject") && !(family == "message" && name == "message") {
				return nil, fmt.Errorf("first %s condition must be sender or content filter", family)
			}
			result = append(result, map[string]any{"Property": sub.property, "Operator": sub.operator, "Removable": removable, "Values": map[string]any{sub.key: encoded}})
		}
		return map[string]any{"WFSerializationType": "WFContentPredicateTableTemplate", "Value": map[string]any{"WFActionParameterFilterPrefix": prefix, "WFContentPredicateBoundedDate": false, "WFActionParameterFilterTemplates": result}}, nil
	}
}

func triggerIntegerList(min, max int64, nonzero bool) triggerFieldCodec {
	return func(v any) (any, error) {
		values, ok := v.([]any)
		if !ok {
			return nil, fmt.Errorf("expected integer list")
		}
		out := make([]any, 0, len(values))
		seen := map[int64]bool{}
		for _, value := range values {
			x, e := triggerIntRange(min, max)(value)
			if e != nil {
				return nil, e
			}
			n := x.(int64)
			if nonzero && n == 0 {
				return nil, fmt.Errorf("zero not permitted")
			}
			if seen[n] {
				return nil, fmt.Errorf("duplicate recurrence item")
			}
			seen[n] = true
			out = append(out, n)
		}
		return out, nil
	}
}
func triggerWeekdays(v any) (any, error) {
	values, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("weekdays must be a list")
	}
	days := triggerEnum("sun", "mon", "tue", "wed", "thu", "fri", "sat")
	out := make([]any, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		var item map[string]any
		if s, ok := value.(string); ok {
			d, e := days(s)
			if e != nil {
				return nil, e
			}
			item = map[string]any{"every": d}
		} else {
			r, e := triggerRecord(triggerRecordField{"day", days, false}, triggerRecordField{"ordinal", triggerIntRange(-53, 53), false})(value)
			if e != nil {
				return nil, e
			}
			m := r.(map[string]any)
			if m["ordinal"] == int64(0) {
				return nil, fmt.Errorf("weekday ordinal must be nonzero")
			}
			item = map[string]any{"nth": m["ordinal"], "weekDay": m["day"]}
		}
		b, _ := json.Marshal(item)
		if seen[string(b)] {
			return nil, fmt.Errorf("duplicate weekday")
		}
		seen[string(b)] = true
		out = append(out, item)
	}
	return out, nil
}
func triggerMonths(v any) (any, error) {
	values, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("months must be a list")
	}
	out := make([]any, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		var item map[string]any
		if _, ok := value.(map[string]any); ok {
			r, e := triggerRecord(triggerRecordField{"index", triggerIntRange(1, 13), false}, triggerRecordField{"leap", triggerBool, false})(value)
			if e != nil {
				return nil, e
			}
			m := r.(map[string]any)
			item = map[string]any{"index": m["index"], "isLeapMonth": m["leap"]}
		} else {
			n, e := triggerIntRange(1, 13)(value)
			if e != nil {
				return nil, e
			}
			item = map[string]any{"index": n, "isLeapMonth": false}
		}
		b, _ := json.Marshal(item)
		if seen[string(b)] {
			return nil, fmt.Errorf("duplicate month")
		}
		seen[string(b)] = true
		out = append(out, item)
	}
	return out, nil
}
func triggerRecurrenceEnd(v any) (any, error) {
	r, ok := v.(map[string]any)
	if !ok || len(r) != 1 {
		return nil, fmt.Errorf("recurrence end requires count or date")
	}
	if x, ok := r["count"]; ok {
		n, e := triggerIntRange(1, 1000000)(x)
		if e != nil {
			return nil, e
		}
		return map[string]any{"occurrences": n}, nil
	}
	if x, ok := r["date"]; ok {
		s, ok := x.(string)
		if !ok {
			return nil, fmt.Errorf("end date must be RFC3339")
		}
		d, e := time.Parse(time.RFC3339, s)
		if e != nil {
			return nil, fmt.Errorf("end date must be RFC3339")
		}
		return map[string]any{"date": float64(d.Unix()-978307200) + float64(d.Nanosecond())/1e9}, nil
	}
	return nil, fmt.Errorf("recurrence end requires count or date")
}
func triggerRecurrenceCalendar(v any) (any, error) {
	r, e := triggerRecord(triggerRecordField{"timezone", triggerText, false}, triggerRecordField{"identifier", triggerEnum("gregorian", "buddhist", "chinese", "coptic", "ethiopic", "ethiopicAmeteAlem", "hebrew", "iso8601", "indian", "islamic", "islamicCivil", "japanese", "persian", "republicOfChina", "islamicTabular", "islamicUmmAlQura"), true}, triggerRecordField{"locale", triggerText, true}, triggerRecordField{"firstWeekday", triggerIntRange(1, 7), true}, triggerRecordField{"minimumDaysInFirstWeek", triggerIntRange(1, 7), true}, triggerRecordField{"current", triggerBool, true}, triggerRecordField{"localeCurrent", triggerBool, true}, triggerRecordField{"localePreferences", triggerCalendarPreferences, true})(v)
	if e != nil {
		return nil, e
	}
	m := r.(map[string]any)
	if _, e := time.LoadLocation(m["timezone"].(string)); e != nil {
		return nil, fmt.Errorf("unknown IANA time zone")
	}
	id := any("gregorian")
	if x, ok := m["identifier"]; ok {
		id = x
	}
	locale := any("")
	if x, ok := m["locale"]; ok {
		locale = x
	}
	weekday := any(int64(1))
	if x, ok := m["firstWeekday"]; ok {
		weekday = x
	}
	minDays := any(int64(1))
	if x, ok := m["minimumDaysInFirstWeek"]; ok {
		minDays = x
	}
	var current, _ = m["current"].(bool)
	var localeCurrent, _ = m["localeCurrent"].(bool)
	return encodeNativeTriggerCalendar(current, localeCurrent, id, locale, weekday, minDays, m["timezone"], m["localePreferences"])
}

// The LNRecurrenceRuleBridge emits the typed native wire form; users author
// ordinary fields, not opaque JSON or plist. Preserve old minimal recurrence.
func triggerRecurrence(v any) (any, error) {
	r, e := triggerRecord(
		triggerRecordField{"frequency", triggerIntRange(1, 6), false}, triggerRecordField{"interval", triggerIntRange(1, 366), false},
		triggerRecordField{"weekdays", triggerWeekdays, true}, triggerRecordField{"months", triggerMonths, true},
		triggerRecordField{"daysOfTheMonth", triggerIntegerList(-31, 31, true), true}, triggerRecordField{"daysOfTheYear", triggerIntegerList(-366, 366, true), true},
		triggerRecordField{"weeks", triggerIntegerList(-53, 53, true), true}, triggerRecordField{"hours", triggerIntegerList(0, 23, false), true},
		triggerRecordField{"minutes", triggerIntegerList(0, 59, false), true}, triggerRecordField{"seconds", triggerIntegerList(0, 59, false), true},
		triggerRecordField{"setPositions", triggerIntegerList(-366, 366, true), true}, triggerRecordField{"end", triggerRecurrenceEnd, true},
		triggerRecordField{"matchingPolicy", triggerEnum("nextTime", "nextTimePreservingSmallerComponents", "previousTimePreservingSmallerComponents", "strict"), true},
		triggerRecordField{"repeatedTimePolicy", triggerEnum("first", "last"), true}, triggerRecordField{"calendar", triggerRecurrenceCalendar, true},
	)(v)
	if e != nil {
		return nil, e
	}
	return r, nil
}
