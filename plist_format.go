package main

import (
	"encoding"
	"fmt"
	"reflect"
	"strings"
	"time"

	"howett.net/plist"
)

// preferredPlistFormat selects a format without silently changing native
// strings or Dates. XML has whole-second Date precision. Binary Dates are
// accepted only when the installed codec preserves the original instant.
func preferredPlistFormat(value any) (int, error) {
	var requirements plistFormatRequirements
	if err := requirements.inspect(reflect.ValueOf(value)); err != nil {
		return 0, err
	}
	if !requirements.binary {
		return plist.XMLFormat, nil
	}
	if err := requirements.validateBinaryDates(); err != nil {
		return 0, err
	}
	return plist.BinaryFormat, nil
}

func marshalPlistPreserving(value any, indent string) ([]byte, error) {
	var format, err = preferredPlistFormat(value)
	if err != nil {
		return nil, err
	}
	return plist.MarshalIndent(value, format, indent)
}

// A fallback selected for an XML decoding problem still has to validate every
// Date, including whole-second dates near the codec's representable boundary.
func marshalBinaryPlistPreserving(value any) ([]byte, error) {
	var requirements plistFormatRequirements
	if err := requirements.inspect(reflect.ValueOf(value)); err != nil {
		return nil, err
	}
	if err := requirements.validateBinaryDates(); err != nil {
		return nil, err
	}
	return plist.Marshal(value, plist.BinaryFormat)
}

type plistFormatRequirements struct {
	binary bool
	dates  []time.Time
}

func (requirements *plistFormatRequirements) inspect(value reflect.Value) error {
	if !value.IsValid() {
		return nil
	}
	if (value.Kind() == reflect.Interface || value.Kind() == reflect.Pointer) && value.IsNil() {
		return nil
	}
	// Match the plist encoder's custom representation, including pointer
	// receivers. Private native envelopes are serialized by these methods;
	// unrelated compiler-only private provenance is intentionally excluded.
	if marshaler, ok := plistCustomMarshaler(value); ok {
		var representation, err = marshaler.MarshalPlist()
		if err != nil {
			return err
		}
		return requirements.inspect(reflect.ValueOf(representation))
	}
	if value.CanInterface() {
		if date, ok := value.Interface().(time.Time); ok {
			requirements.dates = append(requirements.dates, date)
			requirements.binary = requirements.binary || date.Nanosecond() != 0
			return nil
		}
	}
	if value.Kind() == reflect.Interface || value.Kind() == reflect.Pointer {
		// time.Time's text-marshaling method must not turn a native Date into
		// a string during format selection.
		var inner = value.Elem()
		if inner.IsValid() && inner.CanInterface() {
			if _, ok := inner.Interface().(time.Time); ok {
				return requirements.inspect(inner)
			}
		}
	}
	if marshaler, ok := plistCustomTextMarshaler(value); ok {
		var text, err = marshaler.MarshalText()
		if err != nil {
			return err
		}
		requirements.binary = requirements.binary || plistValueHasXMLUnsafeStringChar(string(text))
		return nil
	}
	switch value.Kind() {
	case reflect.Interface, reflect.Pointer:
		return requirements.inspect(value.Elem())
	case reflect.String:
		requirements.binary = requirements.binary || plistValueHasXMLUnsafeStringChar(value.String())
	case reflect.Map:
		var entries = value.MapRange()
		for entries.Next() {
			if err := requirements.inspect(entries.Key()); err != nil {
				return err
			}
			if err := requirements.inspect(entries.Value()); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		if value.Type().Elem().Kind() == reflect.Uint8 {
			return nil
		}
		for i := 0; i < value.Len(); i++ {
			if err := requirements.inspect(value.Index(i)); err != nil {
				return err
			}
		}
	case reflect.Struct:
		for i := 0; i < value.NumField(); i++ {
			var field = value.Type().Field(i)
			var tag = strings.Split(field.Tag.Get("plist"), ",")
			if field.PkgPath != "" || tag[0] == "-" {
				continue
			}
			var child = value.Field(i)
			var omitted bool
			for _, option := range tag[1:] {
				if option == "omitempty" && plistEmptyValue(child) {
					omitted = true
				}
			}
			if !omitted {
				if err := requirements.inspect(child); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func plistCustomMarshaler(value reflect.Value) (plist.Marshaler, bool) {
	if value.CanInterface() {
		if marshaler, ok := value.Interface().(plist.Marshaler); ok {
			return marshaler, true
		}
	}
	if value.CanAddr() && value.Addr().CanInterface() {
		if marshaler, ok := value.Addr().Interface().(plist.Marshaler); ok {
			return marshaler, true
		}
	}
	return nil, false
}

func plistCustomTextMarshaler(value reflect.Value) (encoding.TextMarshaler, bool) {
	if value.CanInterface() {
		if marshaler, ok := value.Interface().(encoding.TextMarshaler); ok {
			return marshaler, true
		}
	}
	if value.CanAddr() && value.Addr().CanInterface() {
		if marshaler, ok := value.Addr().Interface().(encoding.TextMarshaler); ok {
			return marshaler, true
		}
	}
	return nil, false
}

func plistEmptyValue(value reflect.Value) bool {
	switch value.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return value.Len() == 0
	case reflect.Bool:
		return !value.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return value.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return value.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return value.Float() == 0
	case reflect.Interface, reflect.Pointer:
		return value.IsNil()
	}
	return false
}

func (requirements *plistFormatRequirements) validateBinaryDates() error {
	for _, date := range requirements.dates {
		var encoded, err = plist.Marshal(date, plist.BinaryFormat)
		if err != nil {
			return fmt.Errorf("native Date encoding: %w", err)
		}
		var decoded time.Time
		if _, err = plist.Unmarshal(encoded, &decoded); err != nil {
			return fmt.Errorf("native Date decoding: %w", err)
		}
		if !date.Equal(decoded) {
			return fmt.Errorf("PLIST_DATE_PRECISION: native Date %s cannot be represented exactly by the binary plist codec", date.Format(time.RFC3339Nano))
		}
	}
	return nil
}
