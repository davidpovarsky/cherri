package main

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// These are synthetic JSON boundary inputs, not Apple-authored shortcuts or
// runtime acceptance evidence. No action identities or descriptors are invented.
func TestJSONShortcutRejectsUnrepresentableNumbers(t *testing.T) {
	cases := []struct {
		name, literal, reason string
	}{
		{"unsigned-overflow", "18446744073709551616", "integer"},
		{"signed-underflow", "-9223372036854775809", "integer"},
		{"huge-integer", "9999999999999999999999999999999999999999", "integer"},
		{"real-overflow", "1e309", "real"},
		{"negative-real-overflow", "-1e309", "real"},
		{"real-underflow", "1e-400", "underflow"},
		{"negative-real-underflow", "-1e-400", "underflow"},
		{"decimal-underflow", "0.00000000000000000001e-400", "underflow"},
	}
	decoders := []struct {
		name   string
		decode func([]byte) (bool, error)
	}{
		{"document", func(raw []byte) (bool, error) {
			doc, err := DecodeNativeShortcutDocument(raw)
			return doc != nil, err
		}},
		{"raw-plist", func(raw []byte) (bool, error) {
			doc, err := decodeShortcutRawMap(raw)
			return doc != nil, err
		}},
	}
	for _, tc := range cases {
		for _, decoder := range decoders {
			t.Run(tc.name+"/"+decoder.name, func(t *testing.T) {
				raw := []byte(`{"WFWorkflowActions":[],"NumericBoundary":{"values":[0,` + tc.literal + `]}}`)
				partial, err := decoder.decode(raw)
				if err != nil && partial {
					t.Fatal("invalid JSON returned a partial decoded document")
				}
				if err == nil {
					t.Fatal("unrepresentable number was silently accepted")
				}
				for _, fragment := range []string{"invalid JSON shortcut", tc.reason, "NumericBoundary", "values", "index 1"} {
					if !strings.Contains(err.Error(), fragment) {
						t.Fatalf("error lacks %q: %v", fragment, err)
					}
				}
			})
		}
	}
}

func TestJSONShortcutPreservesSupportedNumericTypes(t *testing.T) {
	raw := []byte(`{"WFWorkflowActions":[],"NumericBoundary":[-9223372036854775808,9223372036854775807,18446744073709551615,9007199254740993,-9007199254740993,0,0.0,-0.0,1e3,1.5,5e-324,1.7976931348623157e308,0e-400,-0.0e400]}`)
	want := []any{
		int64(math.MinInt64), int64(math.MaxInt64), uint64(math.MaxUint64),
		int64(9007199254740993), int64(-9007199254740993), int64(0),
		float64(0), math.Copysign(0, -1), float64(1000), float64(1.5),
		math.SmallestNonzeroFloat64, math.MaxFloat64, float64(0), math.Copysign(0, -1),
	}
	doc, err := DecodeNativeShortcutDocument(raw)
	if err != nil {
		t.Fatal(err)
	}
	dict, err := decodeShortcutRawMap(raw)
	if err != nil {
		t.Fatal(err)
	}
	for name, root := range map[string]map[string]any{"document": doc.RawRoot, "raw-plist": dict} {
		t.Run(name, func(t *testing.T) {
			got, ok := root["NumericBoundary"].([]any)
			if !ok || len(got) != len(want) {
				t.Fatalf("numeric array changed: %T", root["NumericBoundary"])
			}
			for i, expected := range want {
				if fmt.Sprintf("%T", got[i]) != fmt.Sprintf("%T", expected) {
					t.Fatalf("index %d type changed: got %T, want %T", i, got[i], expected)
				}
				if real, ok := expected.(float64); ok {
					if math.Float64bits(got[i].(float64)) != math.Float64bits(real) {
						t.Fatalf("index %d real bits changed", i)
					}
				} else if got[i] != expected {
					t.Fatalf("index %d integer changed: got %v, want %v", i, got[i], expected)
				}
			}
		})
	}
}

func TestJSONShortcutNumericBoundariesLosslessBothDialects(t *testing.T) {
	// JSON keeps integer and real wire kinds distinct. The existing original
	// import renderers and compiler must preserve both without float coercion.
	raw := []byte(`{"WFWorkflowActions":[],"NumericBoundary":{"signed":-9223372036854775808,"unsigned":18446744073709551615,"precise":9007199254740993,"real":1.5,"small":5e-324,"zero":-0.0,"nested":[false,"18446744073709551616",{},[]]}}`)
	doc, err := DecodeNativeShortcutDocument(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			var source string
			var err error
			if legacy {
				source, err = RenderLosslessLegacySourceFromDocument(doc)
			} else {
				source, err = RenderLosslessV2SourceFromDocument(doc)
			}
			if err != nil {
				t.Fatal(err)
			}
			compiled, err := compileHybridSource(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			want := doc.RawRoot["NumericBoundary"]
			got := compiled["NumericBoundary"]
			if !plistValuesStrictlyEqual(want, got) {
				t.Fatalf("numeric header changed at %s", firstPlistDiffPath(want, got, "NumericBoundary"))
			}
			wantZero := want.(map[string]any)["zero"].(float64)
			gotZero := got.(map[string]any)["zero"].(float64)
			if math.Float64bits(wantZero) != math.Float64bits(gotZero) {
				t.Fatal("negative real zero changed")
			}
		})
	}
}
