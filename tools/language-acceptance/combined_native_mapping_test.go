package main

import "testing"

// These literal expectations describe the reviewed joined scenarios, not the
// production mapper. Dedicated runtime routing does not grant local tiers or
// native execution; the existing unproved-runtime and rejection checks remain.
func combinedScenarioMappingExpectations(t *testing.T, id string, localIDs []string) ([]string, map[string]string) {
	t.Helper()
	nativeIDs := map[string]string{
		"RP15":  "native-complete149:RP15",
		"RP17":  "native-complete149:RP17",
		"RP18":  "native-complete149:RP18",
		"RP19":  "native-complete149:RP19",
		"RP21":  "native-complete149:RP21",
		"RP23":  "",
		"BRG08": "native-complete149:BRG08",
		"BRG13": "native-complete149:BRG13",
		"BRG14": "native-complete149:BRG14",
		"BRG16": "native-complete149:BRG16",
	}
	nativeID, known := nativeIDs[id]
	if !known || len(localIDs) != 2 {
		t.Fatalf("unknown joined scenario or changed two-producer local contract: %s %v", id, localIDs)
	}
	expectedIDs := append([]string(nil), localIDs...)
	expectedAssertions := map[string]string{}
	if nativeID != "" {
		expectedIDs = append(expectedIDs, nativeID)
		expectedAssertions = map[string]string{
			"native_routing_schema":                               "cherri-final-native-requirements/1",
			"native_requirement":                                  id,
			"native_cohort":                                       "case",
			"source_bound_originals_revalidated":                  "true",
			"complete_202_and_original_pocs_encoding_ci_verified": "true",
			"local_tiers_granted":                                 "false",
			"formal_acceptance_granted":                           "false",
		}
	}
	return expectedIDs, expectedAssertions
}
