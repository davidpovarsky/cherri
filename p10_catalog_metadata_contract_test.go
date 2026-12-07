package main

import (
	"fmt"
	"strings"
)

// Metadata is a declared compile-time input capability. Test the actual slot's
// runtime refusal before the ordinary dimension selects a runtime-capable slot.
func verifyCatalogMetadataArguments(entry catalogActionInfo, header string, lastRequired int) []DimensionCheckEvidence {
	var checks []DimensionCheckEvidence
	for index, parameter := range entry.Parameters {
		if !parameter.CompileTimeMetadata {
			continue
		}
		last := lastRequired
		if index > last {
			last = index
		}
		args := make([]string, last+1)
		for i := range args {
			args[i] = legacyNonDefaultArgForParam(entry.Name, entry.Parameters[i])
		}
		metadata := args[index]
		for _, runtimeValue := range []struct{ name, value string }{
			{"dictionary", metadata},
			{"scalar", "\"sample\""},
		} {
			check := newUntestedDimension("Metadata_" + entry.Name + "_" + parameter.Name + "_" + runtimeValue.name)
			check.SubKind = "COMPILE_TIME_METADATA_REJECTED"
			check.EvidenceRef = "p10_catalog_metadata_contract_test.go::verifyCatalogMetadataArguments"
			check.ExpectedBehavior = fmt.Sprintf("literal metadata for %s compiles, but a runtime %s is rejected without output", parameter.Name, runtimeValue.name)
			producer := "@metadataValue = " + runtimeValue.value + "\n"
			controlSource := header + producer + fmt.Sprintf("%s(%s)\n", entry.Name, strings.Join(args, ", "))
			control := compileForMobileMode(controlSource, check.TestName+"_control", "legacy", false)
			runtimeArgs := append([]string(nil), args...)
			runtimeArgs[index] = "@metadataValue"
			runtimeSource := header + producer + fmt.Sprintf("%s(%s)\n", entry.Name, strings.Join(runtimeArgs, ", "))
			check.TestInput = "LITERAL CONTROL:\n" + controlSource + "\nRUNTIME REJECTION:\n" + runtimeSource
			if !control.OK || control.PlistBase64 == "" || control.Error != "" {
				check.Status = ParamCheckStatusFail
				check.FailureReason = "the same producer and literal metadata control failed: " + control.Error
				check.ActualBehavior = check.FailureReason
				checks = append(checks, check)
				continue
			}
			rejected := compileForMobileMode(runtimeSource, check.TestName+"_runtime", "legacy", false)
			if rejected.OK || rejected.PlistBase64 != "" || rejected.SignedBase64 != "" ||
				!strings.Contains(rejected.Error, "requires literal or directly bound immutable predicate metadata") {
				check.Status = ParamCheckStatusFail
				check.FailureReason = "runtime metadata did not reach its declared action-builder refusal: " + rejected.Error
			} else {
				check.Status = ParamCheckStatusPass
			}
			check.ActualBehavior = "literal control compiled; runtime result: " + rejected.Error
			checks = append(checks, check)
		}
	}
	return checks
}
