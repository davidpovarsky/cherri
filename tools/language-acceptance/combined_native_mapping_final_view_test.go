package main

import (
	"reflect"
	"testing"
)

// This independent literal oracle checks the final view of all ten joined
// scenarios. It does not execute a producer or grant any evidence tier.
func TestCombinedScenarioFinalViewLiteralOracle(t *testing.T) {
	contracts, err := LoadAllContracts("", "", "")
	if err != nil {
		t.Fatal(err)
	}
	final, err := BuildFinalNativeRequirementsEvidenceMap(contracts)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		id       string
		localIDs []string
	}{
		{"RP15", []string{
			"github.com/electrikmilk/cherri:TestP15RP15CompoundOnceUnit",
			"github.com/electrikmilk/cherri:TestP15RP15CompoundOnceNative",
		}},
		{"RP17", []string{
			"github.com/electrikmilk/cherri:TestP15RP17ComparisonsArithmeticUnit",
			"github.com/electrikmilk/cherri:TestP15RP17ComparisonsArithmeticNative",
		}},
		{"RP18", []string{
			"github.com/electrikmilk/cherri:TestP15RP18ObservableShortCircuitUnit",
			"github.com/electrikmilk/cherri:TestP15RP18ObservableShortCircuitNative",
		}},
		{"RP19", []string{
			"github.com/electrikmilk/cherri:TestP15RP19LiteralUnicodeUnit",
			"github.com/electrikmilk/cherri:TestP15RP19LiteralUnicodeNativeRoundTrip",
		}},
		{"RP21", []string{
			"github.com/electrikmilk/cherri:TestP15RP21SafeIndexUnit",
			"github.com/electrikmilk/cherri:TestP15RP21SafeIndexNative",
		}},
		{"RP23", []string{
			"github.com/electrikmilk/cherri:TestP15RP23ValueBlockLoopUnit",
			"github.com/electrikmilk/cherri:TestP15RP23ValueBlockLoopNative",
		}},
		{"BRG08", []string{
			"github.com/electrikmilk/cherri:TestBackendRecovery08InlineCodecUnit",
			"github.com/electrikmilk/cherri:TestBackendRecovery08InlineCodecNativeRoundTrip",
		}},
		{"BRG13", []string{
			"github.com/electrikmilk/cherri:TestBackendRecovery13TypedShortCircuitUnit",
			"github.com/electrikmilk/cherri:TestBackendRecovery13TypedShortCircuitNative",
		}},
		{"BRG14", []string{
			"github.com/electrikmilk/cherri:TestBackendRecovery14ValueBlockReturnUnit",
			"github.com/electrikmilk/cherri:TestBackendRecovery14ValueBlockReturnNative",
		}},
		{"BRG16", []string{
			"github.com/electrikmilk/cherri:TestP15BRG16NumericBoundsUnit",
			"github.com/electrikmilk/cherri:TestP15BRG16NumericBoundsNative",
		}},
	}
	if len(cases) != 10 {
		t.Fatal("the complete ten-scenario literal oracle changed")
	}
	seen := map[string]bool{}
	for _, test := range cases {
		if seen[test.id] {
			t.Fatal("duplicate joined scenario in the literal oracle", test.id)
		}
		seen[test.id] = true
		t.Run(test.id, func(t *testing.T) {
			wantIDs, wantAssertions := combinedScenarioMappingExpectations(t, test.id, test.localIDs)
			row, ok := final.Mappings[test.id]
			if !ok {
				t.Fatal("final view omitted a joined scenario", test.id)
			}
			if !reflect.DeepEqual(row.TestIDs, wantIDs) {
				t.Fatalf("final producers for %s: got %v, want literal %v", test.id, row.TestIDs, wantIDs)
			}
			if test.id == "RP23" {
				if len(wantAssertions) != 0 || len(row.RequiredAssertions) != 0 {
					t.Fatal("RP23 acquired an undeclared final runtime assertion", row.RequiredAssertions)
				}
				return
			}
			if len(wantAssertions) != 7 || !reflect.DeepEqual(row.RequiredAssertions, wantAssertions) {
				t.Fatalf("final assertions for %s: got %v, want complete seven-field literal %v",
					test.id, row.RequiredAssertions, wantAssertions)
			}
		})
	}
}
