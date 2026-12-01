package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestCompleteNativeJSONWireEquality(t *testing.T) {
	pin := completeNativeOriginal{Path: "synthetic/שלום<&>", Bytes: 9007199254740993, SHA256: strings.Repeat("a", 64)}
	wire := map[string]any{"path": pin.Path, "bytes": json.Number("9007199254740993"), "sha256": pin.SHA256}
	type ordered struct {
		Z string `json:"z"`
		A int    `json:"a"`
	}
	cases := []struct {
		name        string
		left, right any
		equal       bool
	}{
		{"typed_original_and_wire", pin, wire, true},
		{"nested_typed_originals_and_wire", map[string]completeNativeOriginal{"nativeTrace": pin}, map[string]any{"nativeTrace": wire}, true},
		{"struct_declaration_order", ordered{"last", 1}, map[string]any{"a": json.Number("1"), "z": "last"}, true},
		{"large_integer_equal", uint64(9007199254740993), json.Number("9007199254740993"), true},
		{"large_integer_differs", uint64(9007199254740993), json.Number("9007199254740992"), false},
		{"large_unsigned_integer", ^uint64(0), json.Number("18446744073709551615"), true},
		{"number_lexeme_preserved", json.Number("1.0"), json.Number("1"), false},
		{"number_and_string", json.Number("1"), "1", false},
		{"null_and_null", nil, json.RawMessage("null"), true},
		{"null_and_object", nil, map[string]any{}, false},
		{"null_and_array", nil, []any{}, false},
		{"array_and_object", []any{}, map[string]any{}, false},
		{"ordered_arrays", []int{1, 2}, []any{json.Number("1"), json.Number("2")}, true},
		{"reordered_arrays", []int{1, 2}, []int{2, 1}, false},
		{"missing_field", pin, map[string]any{"path": pin.Path, "sha256": pin.SHA256}, false},
		{"extra_field", pin, map[string]any{"path": pin.Path, "bytes": json.Number("9007199254740993"), "sha256": pin.SHA256, "trusted": true}, false},
		{"changed_path", pin, completeNativeOriginal{Path: pin.Path + "-changed", Bytes: pin.Bytes, SHA256: pin.SHA256}, false},
		{"changed_bytes", pin, completeNativeOriginal{Path: pin.Path, Bytes: pin.Bytes + 1, SHA256: pin.SHA256}, false},
		{"changed_digest", pin, completeNativeOriginal{Path: pin.Path, Bytes: pin.Bytes, SHA256: strings.Repeat("b", 64)}, false},
		{"duplicate_wire_keys", json.RawMessage("{\"a\":1,\"a\":1}"), map[string]any{"a": 1}, false},
		{"nested_duplicate_wire_keys", json.RawMessage("{\"a\":{\"x\":1,\"x\":1}}"), map[string]any{"a": map[string]any{"x": 1}}, false},
		{"invalid_wire", json.RawMessage("{"), nil, false},
		{"non_json_value", make(chan int), nil, false},
		{"not_a_number", math.NaN(), math.NaN(), false},
	}
	for _, selected := range cases {
		t.Run(selected.name, func(t *testing.T) {
			if got := completeNativeJSONEqual(selected.left, selected.right); got != selected.equal {
				t.Fatalf("JSON equality got %t, want %t", got, selected.equal)
			}
			if got := completeNativeJSONEqual(selected.right, selected.left); got != selected.equal {
				t.Fatalf("reversed JSON equality got %t, want %t", got, selected.equal)
			}
		})
	}
}

func TestCompleteNativeJSONReceiptBounds(t *testing.T) {
	for _, selected := range []struct{ name, raw string }{
		{"empty", ""}, {"duplicate", "{\"x\":1,\"x\":2}"},
		{"nested_duplicate", "{\"x\":[{\"a\":1,\"a\":1}]}"},
		{"trailing_object", "{} {}"}, {"trailing_primitive", "{} true"},
		{"truncated_object", "{\"x\":1"}, {"truncated_array", "[1"},
		{"deeply_nested", strings.Repeat("[", 65) + "0" + strings.Repeat("]", 65)},
	} {
		t.Run(selected.name, func(t *testing.T) {
			if _, err := completeNativeDecodeJSON([]byte(selected.raw)); err == nil {
				t.Fatal("invalid JSON accepted")
			}
		})
	}
	t.Run("explicit_cohort_limit_without_generic_expansion", func(t *testing.T) {
		payload := strings.Repeat("x", 4*1024*1024+1024)
		raw, err := json.Marshal(map[string]any{"value": payload})
		if err != nil {
			t.Fatal(err)
		}
		var receipt struct {
			Value string `json:"value"`
		}
		if err := completeNativeStrictDecode(raw, &receipt); err != nil {
			t.Fatal(err)
		}
		if receipt.Value != payload {
			t.Fatal("large cohort field changed")
		}
		if _, err := decodeNativeEncodingObject(raw); err == nil {
			t.Fatal("generic four-MiB limit was expanded")
		}
		if !completeNativeJSONEqual(receipt, map[string]any{"value": payload}) {
			t.Fatal("large exact cohort values differ")
		}
	})
	t.Run("cohort_limit_rejected", func(t *testing.T) {
		if _, err := completeNativeDecodeJSON(make([]byte, completeNativeSuiteReceiptLimit+1)); err == nil {
			t.Fatal("cohort limit exceeded")
		}
	})
	t.Run("typed_unknown_field_rejected", func(t *testing.T) {
		var receipt struct {
			Value string `json:"value"`
		}
		if err := completeNativeStrictDecode([]byte("{\"value\":\"x\",\"extra\":true}"), &receipt); err == nil {
			t.Fatal("unknown field accepted")
		}
	})
	t.Run("typed_scalar_rejected", func(t *testing.T) {
		var receipt struct {
			Value string `json:"value"`
		}
		if err := completeNativeStrictDecode([]byte("null"), &receipt); err == nil {
			t.Fatal("non-object receipt accepted")
		}
	})
}
