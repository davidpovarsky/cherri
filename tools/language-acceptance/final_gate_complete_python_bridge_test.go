package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCompleteNativePinnedLargeOriginals(t *testing.T) {
	for _, item := range []struct {
		name  string
		size  int64
		limit int64
		fault string
		code  string
	}{
		{"empty", 0, 0, "", ""}, {"small", 17, 17, "", ""},
		{"full_original_above_generic_JSON_limit", 5*1024*1024 + 7, 6 * 1024 * 1024, "", ""},
		{"one_byte_over_declared_limit", 17, 16, "", "PINNED_READ_BOUND"},
		{"negative_limit", 17, -1, "", "PINNED_READ_BOUND"},
		{"oversized_limit", 17, completeNativeMemberLimit + 1, "", "PINNED_READ_BOUND"},
		{"relative_path", 17, 17, "relative", "PINNED_READ_BOUND"},
		{"negative_pin", 17, 17, "negative", "PINNED_READ_BOUND"},
		{"wrong_digest", 17, 17, "hash", "ORIGINAL_CHANGED"},
		{"missing_file", 17, 17, "missing", "PINNED_READ_REGULAR"},
		{"directory", 17, 17, "directory", "PINNED_READ_REGULAR"},
		{"changed_size", 17, 17, "size", "PINNED_READ_REGULAR"},
		{"changed_same_size_bytes", 17, 17, "body", "ORIGINAL_CHANGED"},
	} {
		t.Run(item.name, func(t *testing.T) {
			body := bytes.Repeat([]byte("x"), int(item.size))
			p := filepath.Join(t.TempDir(), "original")
			if err := os.WriteFile(p, body, 0600); err != nil {
				t.Fatal(err)
			}
			pin := finalProvenanceFile{Bytes: int64(len(body)), SHA256: finalProvenanceDigest(body)}
			switch item.fault {
			case "relative":
				p = "original"
			case "negative":
				pin.Bytes = -1
			case "hash":
				pin.SHA256 = strings.Repeat("a", 64)
			case "missing":
				p = filepath.Join(t.TempDir(), "absent")
			case "directory":
				p = t.TempDir()
			case "size":
				pin.Bytes--
			case "body":
				if err := os.WriteFile(p, bytes.Repeat([]byte("y"), len(body)), 0600); err != nil {
					t.Fatal(err)
				}
			}
			got, err := completeNativeReadPinned(p, pin, item.limit)
			if item.code != "" {
				if err == nil || !strings.Contains(err.Error(), item.code) {
					t.Fatal("original refusal", err)
				}
			} else if err != nil || !bytes.Equal(got, body) {
				t.Fatal("complete original", err)
			}
		})
	}
}

func TestCompleteNativeBridgeDerivativeBoundary(t *testing.T) {
	for _, kind := range []string{"case", "dedicated53"} {
		for _, command := range []string{"materials", "replay"} {
			for _, fault := range []string{"positive", "schema", "kind", "source_receipt", "native_credit",
				"formal_credit", "missing_flag", "extra_field", "invalid_command", "invalid_kind"} {
				t.Run(kind+"/"+command+"/"+fault, func(t *testing.T) {
					receipt := map[string]any{"path": "source.original.json", "bytes": json.Number("5"), "sha256": strings.Repeat("a", 64)}
					request := map[string]any{"kind": kind, "sourceReceipt": receipt}
					schema := "cherri-native-complete-derived-materials/1"
					output := map[string]any{"schema": schema, "kind": kind, "sourceReceipt": receipt,
						"nativeExecution": false, "formalAcceptance": false, "cases": map[string]any{}}
					if command == "replay" {
						output["schema"] = "cherri-native-complete-intake-bridge-replay/1"
						delete(output, "cases")
						output["libraryBindings"] = map[string]any{}
						output["result"] = map[string]any{}
					}
					selected := command
					switch fault {
					case "schema":
						output["schema"] = "summary-without-originals"
					case "kind":
						output["kind"] = "unrelated"
					case "source_receipt":
						output["sourceReceipt"] = map[string]any{}
					case "native_credit":
						output["nativeExecution"] = true
					case "formal_credit":
						output["formalAcceptance"] = true
					case "missing_flag":
						delete(output, "formalAcceptance")
					case "extra_field":
						output["accepted"] = true
					case "invalid_command":
						selected = "run-native"
					case "invalid_kind":
						request["kind"] = "other"
						output["kind"] = "other"
					}
					err := completeNativeBridgeResult(selected, request, output)
					if fault == "positive" && err != nil {
						t.Fatal("derivative boundary", err)
					}
					if fault != "positive" && err == nil {
						t.Fatal("unearned authority admitted", fault)
					}
				})
			}
		}
	}
}

func TestCompleteNativeBridgeParentBudget(t *testing.T) {
	for _, item := range []struct {
		name, command string
		deadline      bool
		seconds       int
		code          string
	}{
		{"missing_parent_deadline", "materials", false, 0, "PARENT_BUDGET_ADMISSION"},
		{"insufficient_parent_budget", "replay", true, 179, "PARENT_BUDGET_ADMISSION"},
		{"expired_parent", "materials", true, -1, "PARENT_BUDGET_ADMISSION"},
		{"invalid_command", "native", true, 360, "BRIDGE_COMMAND"},
	} {
		t.Run(item.name, func(t *testing.T) {
			ctx := context.Background()
			cancel := func() {}
			if item.deadline {
				ctx, cancel = context.WithTimeout(ctx, time.Duration(item.seconds)*time.Second)
			}
			defer cancel()
			// Budget refusal must precede any session/file access or process creation.
			var session *completeNativeBridgeSession
			result, err := session.invoke(ctx, item.command, map[string]any{})
			if result != nil || err == nil || !strings.Contains(err.Error(), item.code) {
				t.Fatal("bounded parent", err)
			}
		})
	}
}

func TestCompleteNativeBridgeWireRequest(t *testing.T) {
	pin := completeNativeOriginal{Path: "synthetic/source.original.json", Bytes: 17, SHA256: strings.Repeat("a", 64)}
	t.Run("typed_descriptor_uses_exact_wire_value", func(t *testing.T) {
		request := map[string]any{"sourceReceipt": pin, "members": map[string]finalProvenanceFile{"source": {Bytes: 17, SHA256: pin.SHA256}}}
		wire, raw, err := completeNativeBridgeWireRequest(request)
		if err != nil {
			t.Fatal(err)
		}
		actual, err := completeNativeOriginalObject(wire["sourceReceipt"])
		if err != nil || actual != pin {
			t.Fatalf("typed source receipt did not survive JSON: %+v %v", actual, err)
		}
		expected, err := completeNativeCanonicalASCIIJSON(request)
		if err != nil || !bytes.Equal(raw, expected) {
			t.Fatal("request serializer changed")
		}
		if !completeNativeJSONEqual(wire, request) {
			t.Fatal("request values changed")
		}
	})
	t.Run("invalid_descriptor_still_rejected", func(t *testing.T) {
		bad := pin
		bad.SHA256 = "not-a-hash"
		wire, _, err := completeNativeBridgeWireRequest(map[string]any{"sourceReceipt": bad})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := completeNativeOriginalObject(wire["sourceReceipt"]); err == nil {
			t.Fatal("invalid descriptor admitted")
		}
	})
	t.Run("null_request", func(t *testing.T) {
		if _, _, err := completeNativeBridgeWireRequest(nil); err == nil {
			t.Fatal("null request admitted")
		}
	})
	t.Run("duplicate_nested_key", func(t *testing.T) {
		if _, _, err := completeNativeBridgeWireRequest(map[string]any{"sourceReceipt": json.RawMessage("{\"path\":\"a\",\"path\":\"b\"}")}); err == nil {
			t.Fatal("duplicate descriptor key admitted")
		}
	})
	t.Run("large_number_lexeme", func(t *testing.T) {
		wire, _, err := completeNativeBridgeWireRequest(map[string]any{"value": json.Number("9007199254740993")})
		if err != nil {
			t.Fatal(err)
		}
		if wire["value"] != json.Number("9007199254740993") {
			t.Fatal("number rounded")
		}
	})
	t.Run("explicit_bridge_bound", func(t *testing.T) {
		value := strings.Repeat("x", 4*1024*1024+7)
		wire, raw, err := completeNativeBridgeWireRequest(map[string]any{"value": value})
		if err != nil {
			t.Fatal(err)
		}
		if wire["value"] != value {
			t.Fatal("bounded request changed")
		}
		output, err := completeNativeBridgeDecodeObject(raw)
		if err != nil || output["value"] != value {
			t.Fatal("bounded output changed", err)
		}
		if _, err := decodeNativeEncodingObject(raw); err == nil {
			t.Fatal("generic four-MiB limit changed")
		}
	})
	t.Run("outside_bridge_bound", func(t *testing.T) {
		if _, err := completeNativeBridgeDecodeObject(make([]byte, completeNativeBridgeJSONLimit+1)); err == nil {
			t.Fatal("bridge sixteen-MiB cap exceeded")
		}
	})
	t.Run("trailing_output", func(t *testing.T) {
		if _, err := completeNativeBridgeDecodeObject([]byte("{} {}")); err == nil {
			t.Fatal("trailing output admitted")
		}
	})
	t.Run("non_object_output", func(t *testing.T) {
		if _, err := completeNativeBridgeDecodeObject([]byte("null")); err == nil {
			t.Fatal("non-object output admitted")
		}
	})
}
