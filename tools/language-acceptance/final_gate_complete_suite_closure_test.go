package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These are temporary file-integrity controls. Their JSON bodies are synthetic
// and are never submitted to a native parser or credited as native execution.
func completeNativeClosingFixture(t *testing.T) *completeNativeCohortObservation {
	t.Helper()
	directory := t.TempDir()
	put := func(name, value string) completeNativeOriginal {
		t.Helper()
		pin, err := completeNativeBridgePut(filepath.Join(directory, name), []byte(value))
		if err != nil {
			t.Fatal(err)
		}
		return pin
	}
	out := &completeNativeCohortObservation{
		CustodyReceipt:    put("custody.json", "{\"synthetic\":true,\"role\":\"custody\"}"),
		MaterialsOriginal: put("materials.json", "{\"synthetic\":true,\"role\":\"materials\"}"),
		ReplayOriginal:    put("replay.json", "{\"synthetic\":true,\"role\":\"replay\"}"),
		BridgeInvocations: map[string]map[string]completeNativeOriginal{},
	}
	for _, command := range []string{"materials", "replay"} {
		row := map[string]completeNativeOriginal{}
		for _, key := range []string{"request", "inputsBefore", "started", "stdout", "stderr", "inputsAfter", "process"} {
			body := "{\"synthetic\":true,\"role\":\"" + command + "/" + key + "\"}"
			if key == "stderr" {
				body = ""
			}
			row[key] = put(command+"-"+key+".json", body)
		}
		row["output"] = out.MaterialsOriginal
		if command == "replay" {
			row["output"] = out.ReplayOriginal
		}
		out.BridgeInvocations[command] = row
	}
	return out
}

func TestCompleteNativeSuiteClosingOriginalFiles(t *testing.T) {
	t.Run("both_cohorts_retain_empty_stderr", func(t *testing.T) {
		left, right := completeNativeClosingFixture(t), completeNativeClosingFixture(t)
		checks := []completeNativeCohortClosingCheck{
			func(ctx context.Context) error { return completeNativeRecheckCohortDerived(ctx, left) },
			func(ctx context.Context) error { return completeNativeRecheckCohortDerived(ctx, right) },
		}
		if err := completeNativeCloseSuiteOriginals(context.Background(), checks); err != nil {
			t.Fatal(err)
		}
	})
	type target struct{ cohort, command, key string }
	targets := []target{{"first", "", "custody"}, {"first", "", "materials"}, {"first", "", "replay"},
		{"second", "", "custody"}, {"second", "", "materials"}, {"second", "", "replay"}}
	for _, command := range []string{"materials", "replay"} {
		for _, key := range []string{"request", "inputsBefore", "started", "stdout", "stderr", "inputsAfter", "process"} {
			targets = append(targets, target{"first", command, key})
		}
	}
	for _, selected := range targets {
		t.Run("changed_after_early_closure/"+selected.cohort+"/"+selected.command+"/"+selected.key, func(t *testing.T) {
			left, right := completeNativeClosingFixture(t), completeNativeClosingFixture(t)
			for _, row := range []*completeNativeCohortObservation{left, right} {
				if err := completeNativeRecheckCohortDerived(context.Background(), row); err != nil {
					t.Fatal(err)
				}
			}
			row := left
			if selected.cohort == "second" {
				row = right
			}
			pin := row.CustodyReceipt
			if selected.command != "" {
				pin = row.BridgeInvocations[selected.command][selected.key]
			} else if selected.key == "materials" {
				pin = row.MaterialsOriginal
			} else if selected.key == "replay" {
				pin = row.ReplayOriginal
			}
			body, err := os.ReadFile(pin.Path)
			if err != nil {
				t.Fatal(err)
			}
			if len(body) == 0 {
				body = []byte("unexpected output")
			} else {
				body[0] ^= 1
			}
			if err := os.WriteFile(pin.Path, body, 0600); err != nil {
				t.Fatal(err)
			}
			err = completeNativeCloseSuiteOriginals(context.Background(), []completeNativeCohortClosingCheck{
				func(ctx context.Context) error { return completeNativeRecheckCohortDerived(ctx, left) },
				func(ctx context.Context) error { return completeNativeRecheckCohortDerived(ctx, right) },
			})
			if err == nil || !strings.Contains(err.Error(), "COMPLETE_NATIVE_PINNED_READ_") {
				t.Fatalf("late original mutation not rejected: %v", err)
			}
		})
	}
}

func TestCompleteNativeSuiteClosingBoundsAndInventory(t *testing.T) {
	for _, name := range []string{"missing_invocation", "extra_invocation", "missing_channel", "extra_channel",
		"rebound_output", "empty_metadata", "stream_cap", "bridge_json_cap", "custody_cap", "symlink", "cancelled"} {
		t.Run(name, func(t *testing.T) {
			row := completeNativeClosingFixture(t)
			ctx := context.Background()
			switch name {
			case "missing_invocation":
				delete(row.BridgeInvocations, "materials")
			case "extra_invocation":
				row.BridgeInvocations["other"] = row.BridgeInvocations["materials"]
			case "missing_channel":
				delete(row.BridgeInvocations["materials"], "request")
			case "extra_channel":
				row.BridgeInvocations["materials"]["other"] = row.CustodyReceipt
			case "rebound_output":
				row.BridgeInvocations["materials"]["output"] = row.ReplayOriginal
			case "empty_metadata":
				row.CustodyReceipt = row.BridgeInvocations["materials"]["stderr"]
			case "stream_cap":
				pin := row.BridgeInvocations["materials"]["stdout"]
				pin.Bytes = int64(completeNativeBridgeStreamLimit) + 1
				row.BridgeInvocations["materials"]["stdout"] = pin
			case "bridge_json_cap":
				row.MaterialsOriginal.Bytes = int64(completeNativeBridgeJSONLimit) + 1
			case "custody_cap":
				row.CustodyReceipt.Bytes = completeNativeSuiteReceiptLimit + 1
			case "symlink":
				name := row.CustodyReceipt.Path
				if err := os.Rename(name, name+".original"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(name+".original", name); err != nil {
					t.Fatal(err)
				}
			case "cancelled":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			if err := completeNativeRecheckCohortDerived(ctx, row); err == nil {
				t.Fatal("invalid closing originals accepted")
			}
		})
	}
	for _, name := range []string{"missing_both", "missing_second", "nil_second", "third_cohort"} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			check := completeNativeCohortClosingCheck(func(ctx context.Context) error { calls++; return ctx.Err() })
			var checks []completeNativeCohortClosingCheck
			switch name {
			case "missing_second":
				checks = []completeNativeCohortClosingCheck{check}
			case "nil_second":
				checks = []completeNativeCohortClosingCheck{check, nil}
			case "third_cohort":
				checks = []completeNativeCohortClosingCheck{check, check, check}
			}
			if err := completeNativeCloseSuiteOriginals(context.Background(), checks); err == nil {
				t.Fatal("incomplete or extraneous closure set accepted")
			}
			if name != "nil_second" && calls != 0 {
				t.Fatal("invalid cohort inventory was invoked")
			}
		})
	}
}
