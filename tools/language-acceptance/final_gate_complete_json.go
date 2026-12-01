package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// Complete cohort receipts have their own pinned sixty-four-MiB limit. The
// generic final-gate decoder keeps its existing four-MiB limit unchanged.
// This token walk preserves exact JSON number text and rejects duplicate keys.
func completeNativeDecodeJSON(raw []byte) (any, error) {
	if len(raw) == 0 || int64(len(raw)) > completeNativeSuiteReceiptLimit {
		return nil, fmt.Errorf("COMPLETE_NATIVE_EMPTY_OR_OVERSIZED_JSON")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var read func(int) (any, error)
	read = func(depth int) (any, error) {
		if depth > 64 {
			return nil, fmt.Errorf("COMPLETE_NATIVE_JSON_NESTING")
		}
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		delim, container := token.(json.Delim)
		if !container {
			return token, nil
		}
		switch delim {
		case '{':
			object := map[string]any{}
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return nil, err
				}
				key, okay := keyToken.(string)
				if !okay {
					return nil, fmt.Errorf("COMPLETE_NATIVE_JSON_KEY")
				}
				if _, duplicate := object[key]; duplicate {
					return nil, fmt.Errorf("COMPLETE_NATIVE_JSON_DUPLICATE_KEY")
				}
				value, err := read(depth + 1)
				if err != nil {
					return nil, err
				}
				object[key] = value
			}
			end, err := decoder.Token()
			if err != nil || end != json.Delim('}') {
				return nil, fmt.Errorf("COMPLETE_NATIVE_JSON_INCOMPLETE_OBJECT")
			}
			return object, nil
		case '[':
			array := []any{}
			for decoder.More() {
				value, err := read(depth + 1)
				if err != nil {
					return nil, err
				}
				array = append(array, value)
			}
			end, err := decoder.Token()
			if err != nil || end != json.Delim(']') {
				return nil, fmt.Errorf("COMPLETE_NATIVE_JSON_INCOMPLETE_ARRAY")
			}
			return array, nil
		default:
			return nil, fmt.Errorf("COMPLETE_NATIVE_JSON_DELIMITER")
		}
	}
	value, err := read(0)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("COMPLETE_NATIVE_JSON_TRAILING_VALUE")
	}
	return value, nil
}

// Struct field declaration order and map key order are different in Go.
// Normalize both to their exact JSON values before comparing; do not change
// the serializer used to hash original launcher/source/proof documents.
func completeNativeComparableJSON(value any) ([]byte, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	parsed, err := completeNativeDecodeJSON(raw)
	if err != nil {
		return nil, err
	}
	return completeNativeCanonicalASCIIJSON(parsed)
}
