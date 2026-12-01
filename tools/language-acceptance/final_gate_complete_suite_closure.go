package main

import (
	"context"
	"fmt"
)

// A closing check retains the exact authenticated original sets for one cohort.
// It is private to this invocation and never serialized as evidence.
type completeNativeCohortClosingCheck func(context.Context) error

func completeNativeCloseSuiteOriginals(ctx context.Context, checks []completeNativeCohortClosingCheck) error {
	if len(checks) != 2 {
		return fmt.Errorf("COMPLETE_NATIVE_SUITE_CLOSING_COHORT_INVENTORY")
	}
	for _, check := range checks {
		if err := ctx.Err(); err != nil {
			return err
		}
		if check == nil {
			return fmt.Errorf("COMPLETE_NATIVE_SUITE_MISSING_CLOSING_CHECK")
		}
		if err := check(ctx); err != nil {
			return err
		}
	}
	return ctx.Err()
}

// Invocation outputs live outside the bridge's pinned source/bundle trees.
// Re-read their original bytes at both cohort and whole-suite closure. Empty
// stdout/stderr remain legal original files; metadata must be nonempty.
func completeNativeRecheckCohortDerived(ctx context.Context, cohort *completeNativeCohortObservation) error {
	if cohort == nil || len(cohort.BridgeInvocations) != 2 {
		return fmt.Errorf("COMPLETE_NATIVE_SUITE_DERIVED_ORIGINAL_INVENTORY")
	}
	check := func(pin completeNativeOriginal, limit int64, allowEmpty bool) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !allowEmpty && pin.Bytes <= 0 {
			return fmt.Errorf("COMPLETE_NATIVE_SUITE_EMPTY_DERIVED_ORIGINAL")
		}
		_, err := completeNativeReadPinned(pin.Path, finalProvenanceFile{Bytes: pin.Bytes, SHA256: pin.SHA256}, limit)
		return err
	}
	for _, item := range []struct {
		pin   completeNativeOriginal
		limit int64
	}{
		{cohort.CustodyReceipt, completeNativeSuiteReceiptLimit},
		{cohort.MaterialsOriginal, completeNativeBridgeJSONLimit},
		{cohort.ReplayOriginal, completeNativeBridgeJSONLimit},
	} {
		if err := check(item.pin, item.limit, false); err != nil {
			return err
		}
	}
	keys := []string{"request", "inputsBefore", "started", "stdout", "stderr", "inputsAfter", "output", "process"}
	for _, command := range []string{"materials", "replay"} {
		originals, present := cohort.BridgeInvocations[command]
		if !present || len(originals) != len(keys) {
			return fmt.Errorf("COMPLETE_NATIVE_SUITE_BRIDGE_ORIGINAL_INVENTORY")
		}
		output := cohort.MaterialsOriginal
		if command == "replay" {
			output = cohort.ReplayOriginal
		}
		if originals["output"] != output {
			return fmt.Errorf("COMPLETE_NATIVE_SUITE_BRIDGE_OUTPUT_REBOUND")
		}
		for _, key := range keys {
			pin, present := originals[key]
			if !present {
				return fmt.Errorf("COMPLETE_NATIVE_SUITE_MISSING_BRIDGE_ORIGINAL")
			}
			stream := key == "stdout" || key == "stderr"
			limit := int64(completeNativeBridgeJSONLimit)
			if stream {
				limit = int64(completeNativeBridgeStreamLimit)
			}
			if err := check(pin, limit, stream); err != nil {
				return err
			}
		}
	}
	return ctx.Err()
}
