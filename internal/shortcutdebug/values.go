/*
 * Copyright (c) Cherri
 */

package shortcutdebug

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// A Shortcuts output is a collection of content items, so every reference
// resolves to []Value. An empty slice is Shortcuts' "no value".
type Value interface{ kind() string }

type (
	Text   string
	Number float64
	Bool   bool
	Link   string
	List   []Value
)

type Date struct{ time.Time }

type Dict struct {
	keys          []string
	values        map[string]Value
	scalarPayload bool
}

type Quantity struct {
	Magnitude float64
	Unit      string
}

type File struct {
	Name string
	Data []byte
}

// Unknown stands for a value only a real device can produce. It is carried
// through the run instead of being replaced by a guess, so a report can never
// present an invented value as an observed one.
type Unknown struct {
	Type    string
	Preview string
}

func (Text) kind() string     { return "text" }
func (Number) kind() string   { return "number" }
func (Bool) kind() string     { return "boolean" }
func (Link) kind() string     { return "url" }
func (List) kind() string     { return "list" }
func (Date) kind() string     { return "date" }
func (*Dict) kind() string    { return "dictionary" }
func (Quantity) kind() string { return "measurement" }
func (File) kind() string     { return "file" }
func (u Unknown) kind() string {
	if u.Type == "" {
		return "unknown"
	}
	return u.Type
}

func newDict() *Dict { return &Dict{values: map[string]Value{}} }

func (d *Dict) set(key string, value Value) {
	if _, exists := d.values[key]; !exists {
		d.keys = append(d.keys, key)
	}
	d.values[key] = value
}

func (d *Dict) clone() *Dict {
	var out = newDict()
	for _, key := range d.keys {
		out.set(key, d.values[key])
	}
	return out
}

// lookup follows Shortcuts key paths: an exact key wins, then dots descend
// into dictionaries and (starting at 1) lists.
func (d *Dict) lookup(path string) (Value, bool) {
	if value, ok := d.values[path]; ok {
		return value, true
	}
	var head, rest, nested = strings.Cut(path, ".")
	if !nested {
		return nil, false
	}
	var current, ok = d.values[head]
	if !ok {
		return nil, false
	}
	return descend(current, rest)
}

func descend(value Value, path string) (Value, bool) {
	switch typed := value.(type) {
	case *Dict:
		return typed.lookup(path)
	case List:
		var head, rest, nested = strings.Cut(path, ".")
		var index, err = strconv.Atoi(head)
		if err != nil || index < 1 || index > len(typed) {
			return nil, false
		}
		if nested {
			return descend(typed[index-1], rest)
		}
		return typed[index-1], true
	case Unknown:
		return Unknown{Preview: typed.Preview + "." + path}, true
	}
	return nil, false
}

func hasUnknown(items []Value) bool {
	for _, item := range items {
		switch typed := item.(type) {
		case Unknown:
			return true
		case List:
			if hasUnknown(typed) {
				return true
			}
		case *Dict:
			for _, value := range typed.values {
				if hasUnknown([]Value{value}) {
					return true
				}
			}
		}
	}
	return false
}

func formatNumber(n float64) string {
	if n == 0 {
		return "0"
	}
	if n == math.Trunc(n) && !math.IsInf(n, 0) {
		return strconv.FormatFloat(n, 'f', 0, 64)
	}
	// Fifteen digits hide binary noise such as 0.1+0.2, as Shortcuts does.
	var rounded, _ = strconv.ParseFloat(strconv.FormatFloat(n, 'g', 15, 64), 64)
	return strconv.FormatFloat(rounded, 'f', -1, 64)
}

// plain drops the capture groups a Match Text result carries.
func plain(value Value) Value {
	if match, ok := value.(matchValue); ok {
		return match.Text
	}
	return value
}

func textOf(value Value) string {
	switch typed := plain(value).(type) {
	case nil:
		return ""
	case Text:
		return string(typed)
	case wideInteger:
		return strconv.FormatInt(int64(typed), 10)
	case Number:
		return formatNumber(float64(typed))
	case Bool:
		if typed {
			return "Yes"
		}
		return "No"
	case Link:
		return string(typed)
	case Date:
		return typed.Format("2 Jan 2006 at 15:04")
	case Quantity:
		return formatNumber(typed.Magnitude) + " " + typed.Unit
	case File:
		if utf8.Valid(typed.Data) {
			return string(typed.Data)
		}
		return typed.Name
	case List:
		return joinText(typed, "\n")
	case *Dict:
		return jsonText(typed)
	case Unknown:
		if strings.Contains(typed.Preview, "‹") {
			return typed.Preview // a text that already marks its device parts
		}
		return "‹" + typed.Preview + "›"
	}
	return fmt.Sprint(value)
}

func joinText(items []Value, glue string) string {
	var parts = make([]string, 0, len(items))
	for _, item := range items {
		parts = append(parts, textOf(item))
	}
	return strings.Join(parts, glue)
}

func jsonText(value Value) string {
	var builder strings.Builder
	writeJSON(&builder, value)
	return builder.String()
}

func writeJSON(builder *strings.Builder, value Value) {
	switch typed := value.(type) {
	case nil:
		builder.WriteString("null")
	case wideInteger:
		builder.WriteString(textOf(typed))
	case Number:
		builder.WriteString(formatNumber(float64(typed)))
	case Bool:
		builder.WriteString(strconv.FormatBool(bool(typed)))
	case List:
		builder.WriteByte('[')
		for index, item := range typed {
			if index > 0 {
				builder.WriteByte(',')
			}
			writeJSON(builder, item)
		}
		builder.WriteByte(']')
	case *Dict:
		builder.WriteByte('{')
		for index, key := range typed.keys {
			if index > 0 {
				builder.WriteByte(',')
			}
			writeQuoted(builder, key)
			builder.WriteByte(':')
			writeJSON(builder, typed.values[key])
		}
		builder.WriteByte('}')
	default:
		writeQuoted(builder, textOf(value))
	}
}

func writeQuoted(builder *strings.Builder, text string) {
	var buffer bytes.Buffer
	var encoder = json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(text)
	builder.WriteString(strings.TrimSuffix(buffer.String(), "\n"))
}

var numberPattern = regexp.MustCompile(`[-+]?(?:\d{1,3}(?:,\d{3})+|\d+)(?:\.\d+)?(?:[eE][-+]?\d+)?|[-+]?\.\d+`)

func parseNumber(text string) (float64, bool) {
	var match = numberPattern.FindString(text)
	if match == "" {
		return 0, false
	}
	var number, err = strconv.ParseFloat(strings.ReplaceAll(match, ",", ""), 64)
	return number, err == nil
}

func numberOf(value Value) (float64, bool) {
	switch typed := plain(value).(type) {
	case wideInteger:
		return float64(typed), true
	case Number:
		return float64(typed), true
	case Bool:
		if typed {
			return 1, true
		}
		return 0, true
	case Quantity:
		return typed.Magnitude, true
	case Text:
		return parseNumber(string(typed))
	case File:
		return parseNumber(textOf(typed))
	}
	return 0, false
}

var dateLayouts = []string{
	time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04:05",
	"2006-01-02 15:04", "2006-01-02", "2 Jan 2006 at 15:04", "January 2, 2006 15:04", "January 2, 2006 3:04 PM",
	"January 2, 2006", "Jan 2, 2006", "2 January 2006", "2 Jan 2006", time.RFC1123, time.RFC1123Z,
}

// dateOf returns ok=false when only Apple's data detector could decide.
func dateOf(value Value, zone *time.Location) (time.Time, bool) {
	switch typed := plain(value).(type) {
	case Date:
		return typed.Time, true
	case Text:
		for _, layout := range dateLayouts {
			if parsed, err := time.ParseInLocation(layout, strings.TrimSpace(string(typed)), zone); err == nil {
				if layout == "2006-01-02 15:04" || layout == "2006-01-02 15:04:05" || layout == "2006-01-02T15:04" || layout == "2006-01-02T15:04:05" {
					// A nonexistent wall time advances through the DST gap (M2 030).
					wall, _ := time.Parse(layout, strings.TrimSpace(string(typed)))
					_, offset := parsed.Zone()
					delta := wall.Sub(parsed.Add(time.Duration(offset) * time.Second))
					if delta > 0 {
						parsed = parsed.Add(delta)
					}
				}
				if !strings.Contains(layout, "15") && !strings.Contains(layout, "3:04") {
					parsed = parsed.Add(12 * time.Hour) // Apple reads a date without a time as noon
				}
				return parsed, true
			}
		}
	}
	return time.Time{}, false
}

func dictOf(value Value) (*Dict, bool) {
	switch typed := plain(value).(type) {
	case *Dict:
		return typed, true
	case Text, File:
		var decoded, err = decodeJSON([]byte(textOf(typed)))
		if err != nil {
			return nil, false
		}
		var dict, ok = decoded.(*Dict)
		return dict, ok
	}
	return nil, false
}

// decodeJSON keeps key order, which encoding/json maps would lose.
func decodeJSON(data []byte) (Value, error) {
	var decoder = json.NewDecoder(strings.NewReader(string(data)))
	decoder.UseNumber()
	var value, err = decodeJSONValue(decoder)
	if err != nil {
		return nil, err
	}
	if decoder.More() {
		return nil, fmt.Errorf("unexpected content after the JSON value")
	}
	return value, nil
}

func decodeJSONValue(decoder *json.Decoder) (Value, error) {
	var token, err = decoder.Token()
	if err != nil {
		return nil, err
	}
	switch typed := token.(type) {
	case json.Delim:
		if typed == '[' {
			var list = List{}
			for decoder.More() {
				var item, itemErr = decodeJSONValue(decoder)
				if itemErr != nil {
					return nil, itemErr
				}
				list = append(list, item)
			}
			_, err = decoder.Token()
			return list, err
		}
		var dict = newDict()
		for decoder.More() {
			var key, keyErr = decoder.Token()
			if keyErr != nil {
				return nil, keyErr
			}
			var item, itemErr = decodeJSONValue(decoder)
			if itemErr != nil {
				return nil, itemErr
			}
			if _, ok := dict.values[key.(string)]; !ok {
				dict.set(key.(string), item)
			}
		}
		_, err = decoder.Token()
		return dict, err
	case json.Number:
		var number, numberErr = typed.Float64()
		return Number(number), numberErr
	case string:
		return Text(typed), nil
	case bool:
		return Bool(typed), nil
	}
	return nil, nil
}

// sampleValue turns scenario JSON into content. {"$type": ..., "value": ...}
// selects the types JSON cannot express.
func sampleValue(raw json.RawMessage, zone *time.Location) ([]Value, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var value, err = decodeJSON(raw)
	if err != nil {
		return nil, err
	}
	if dict, ok := value.(*Dict); ok {
		if typeName, tagged := dict.values["$type"]; tagged {
			var body = dict.values["value"]
			switch textOf(typeName) {
			case "date":
				var date, valid = dateOf(body, zone)
				if !valid {
					return nil, fmt.Errorf("%q is not a date; use ISO 8601", textOf(body))
				}
				return []Value{Date{date}}, nil
			case "url":
				return []Value{Link(textOf(body))}, nil
			case "file":
				var name = "file.txt"
				if given, named := dict.values["name"]; named {
					name = textOf(given)
				}
				return []Value{File{Name: name, Data: []byte(textOf(body))}}, nil
			default:
				return nil, fmt.Errorf("unknown $type %q; use date, url or file", textOf(typeName))
			}
		}
	}
	return collection(value), nil
}

// collection gives the items that an action returns for a value. Apple's engine
// has no list inside a list there: [["x","y"],"z"] becomes three items.
func collection(value Value) []Value {
	switch typed := value.(type) {
	case nil:
		return nil
	case List:
		var items = make([]Value, 0, len(typed))
		for _, item := range typed {
			if _, nested := item.(List); nested {
				items = append(items, collection(item)...)
			} else {
				items = append(items, item)
			}
		}
		return items
	}
	return []Value{value}
}

func single(items []Value) Value {
	switch len(items) {
	case 0:
		return nil
	case 1:
		return items[0]
	}
	return List(items)
}

const previewLimit = 240

func preview(items []Value) string {
	var text string
	switch len(items) {
	case 0:
		return ""
	case 1:
		text = textOf(items[0])
	default:
		text = jsonText(List(items))
	}
	return truncate(text, previewLimit)
}

func truncate(text string, limit int) string {
	var runes = []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + fmt.Sprintf("… (%d characters)", len(runes))
}

func kindOf(items []Value) string {
	switch len(items) {
	case 0:
		return "empty"
	case 1:
		if items[0] == nil {
			return "null"
		}
		return items[0].kind()
	}
	return fmt.Sprintf("list of %d", len(items))
}

// bare removes the device marks from a text that is one device value.
func bare(text string) string {
	if strings.Count(text, "‹") != 1 || !strings.HasPrefix(text, "‹") || !strings.HasSuffix(text, "›") {
		return text
	}
	return strings.TrimSuffix(strings.TrimPrefix(text, "‹"), "›")
}
