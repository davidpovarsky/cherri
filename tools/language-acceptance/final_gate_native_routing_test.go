package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// Pure synthetic routing fixtures. None is a provider/native observation and
// none calls the suite, a Python bridge, a compiler, signing or an engine.
var finalNativeRoutingTestCounts = []struct {
	id, kind string
	count    int
}{
	{"BRG08", "case", 1}, {"BRG10", "case", 1}, {"BRG11", "case", 1}, {"BRG12", "case", 1}, {"BRG13", "case", 1},
	{"BRG14", "case", 8}, {"BRG15", "case", 1}, {"BRG16", "case", 15}, {"BRG26", "case", 10}, {"F02", "case", 1},
	{"RP12", "case", 50}, {"RP14", "case", 1}, {"RP15", "case", 1}, {"RP17", "case", 1}, {"RP18", "case", 1},
	{"RP19", "case", 1}, {"RP21", "case", 18}, {"RP22", "case", 1}, {"RP24", "case", 1}, {"RP25", "case", 13}, {"RP26", "case", 21},
	{"T01", "dedicated53", 23}, {"FN04", "dedicated53", 3}, {"M02", "dedicated53", 27},
}

func finalNativeRoutingTestPin(name string) completeNativeOriginal {
	return completeNativeOriginal{Path: name, Bytes: int64(len(name)), SHA256: ciIdentityDigest([]byte(name))}
}

func finalNativeRoutingTestObservation() *finalGateObservation {
	source := finalProvenanceSource{Repository: "davidpovarsky/cherri", SHA: strings.Repeat("a", 40), Tree: strings.Repeat("b", 40)}
	suite := &completeNativeSuiteObservation{
		Schema: completeNativeSuiteSchema, Source: source, RuntimeVerified: true, CasesVerified: 202,
		CohortReceipts: map[string]completeNativeOriginal{"case": finalNativeRoutingTestPin("/synthetic/case.json"), "dedicated53": finalNativeRoutingTestPin("/synthetic/dedicated53.json")},
	}
	for _, kind := range []string{"case", "dedicated53"} {
		cohort := &completeNativeCohortObservation{
			Schema: completeNativeCohortSchema, Kind: kind, Source: map[string]any{"commitSha": source.SHA, "treeSha": source.Tree},
			Cases: map[string]completeNativeCaseReceipt{}, Originals: map[string]completeNativeOriginal{"buildResult": finalNativeRoutingTestPin("build.json")},
			NativeIdentity: map[string]any{"synthetic": true}, ReplayResult: map[string]any{"synthetic": true, "formalAcceptanceGranted": false},
			CustodyReceipt: finalNativeRoutingTestPin("/synthetic/" + kind + "-custody.json"), MaterialsOriginal: finalNativeRoutingTestPin("/synthetic/" + kind + "-materials.json"),
			ReplayOriginal: finalNativeRoutingTestPin("/synthetic/" + kind + "-replay.json"),
		}
		for _, row := range finalNativeRoutingTestCounts {
			if row.kind != kind {
				continue
			}
			cohort.Requirements = append(cohort.Requirements, row.id)
			suite.RequirementsVerified = append(suite.RequirementsVerified, row.id)
			for i := 0; i < row.count; i++ {
				key := fmt.Sprintf("%s/case-%03d", row.id, i)
				cohort.Cases[key] = completeNativeCaseReceipt{
					Key: key, Requirement: row.id, CaseID: key, VariantID: "synthetic-variant", Dialect: "synthetic", BuildProfile: "synthetic",
					Observation: finalNativeRoutingTestPin(key + "-observation.json"), Packet: finalNativeRoutingTestPin(key + "-packet.json"), SourceReceipt: finalNativeRoutingTestPin("source.json"),
					Context: map[string]any{"runNonce": key}, Dispatch: map[string]any{"selected": key},
					Raw:            map[string]completeNativeOriginal{"engine": finalNativeRoutingTestPin(key + "-engine.json")},
					OwnerOriginals: map[string]any{"syntheticOwner": key}, WorkflowOriginals: map[string]any{"syntheticWorkflow": key},
					Registry: map[string]any{"syntheticRegistry": key}, LibraryBindings: map[string]any{"syntheticLibrary": key},
					Semantics: map[string]any{"synthetic": true, "requirement": row.id, "caseId": key, "observed": false},
				}
				cohort.CaseCount++
			}
		}
		if kind == "case" {
			suite.Complete149 = cohort
		} else {
			suite.Dedicated53 = cohort
		}
	}
	var ids []string
	for _, row := range finalNativeRoutingTestCounts {
		ids = append(ids, row.id)
	}
	ids = append(ids, "CI02", "RP48")
	sort.Strings(ids)
	return &finalGateObservation{
		Schema: finalGateSchema, ImplementationSHA: source.SHA, ExpectedSHA256: strings.Repeat("c", 64), ManifestSHA256: strings.Repeat("d", 64),
		Statuses: map[string]string{"RP49": "PASSED", "BRG31": "PASSED"}, Failures: map[string]string{},
		Identity: &ciIdentityObservation{Status: "PASSED"}, Publication: &publicationSecurityObservation{Status: "PASSED"}, Closure: &finalGateClosure{},
		Native: &finalGateNativeObservation{FullRuntimeContractVerified: true, RelatedRequirementsGranted: ids, Complete: suite},
	}
}

func finalNativeRoutingTestFirst(cohort *completeNativeCohortObservation) (string, completeNativeCaseReceipt) {
	var keys []string
	for key := range cohort.Cases {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys[0], cohort.Cases[keys[0]]
}

func TestFinalNativeRoutingInventoryAndLocalContinuity(t *testing.T) {
	contracts, err := LoadAllContracts("", "", "")
	if err != nil {
		t.Fatal(err)
	}
	mapping, err := BuildFinalNativeRequirementsEvidenceMap(contracts)
	if err != nil {
		t.Fatal(err)
	}
	if mapping.TotalRequirements != 179 {
		t.Fatal(mapping.TotalRequirements)
	}
	var baseline []struct {
		ID             string   `json:"id"`
		Local          []string `json:"local"`
		ExistingNative *string  `json:"existingNative"`
		Family         string   `json:"family"`
		Required       []string `json:"required"`
	}
	if err := json.Unmarshal([]byte(`[
  {
    "id": "BRG08",
    "local": [
      "github.com/electrikmilk/cherri:TestBackendRecovery08InlineCodecUnit",
      "github.com/electrikmilk/cherri:TestBackendRecovery08InlineCodecNativeRoundTrip"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-roundtrip",
      "ios-runtime"
    ]
  },
  {
    "id": "BRG10",
    "local": [
      "github.com/electrikmilk/cherri:TestBackendRecovery10CaptureOrderUnit",
      "github.com/electrikmilk/cherri:TestBackendRecovery10CaptureOrderNative"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "BRG11",
    "local": [
      "github.com/electrikmilk/cherri:TestP15BRG11CombinedParameterFormsUnit",
      "github.com/electrikmilk/cherri:TestP15BRG11CombinedParameterFormsNative"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "BRG12",
    "local": [
      "github.com/electrikmilk/cherri:TestBackendRecovery12LoopIdentityUnit",
      "github.com/electrikmilk/cherri:TestBackendRecovery12LoopNativeGraph"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "BRG13",
    "local": [
      "github.com/electrikmilk/cherri:TestBackendRecovery13TypedShortCircuitUnit",
      "github.com/electrikmilk/cherri:TestBackendRecovery13TypedShortCircuitNative"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "BRG14",
    "local": [
      "github.com/electrikmilk/cherri:TestBackendRecovery14ValueBlockReturnUnit",
      "github.com/electrikmilk/cherri:TestBackendRecovery14ValueBlockReturnNative"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "BRG15",
    "local": [
      "github.com/electrikmilk/cherri:TestBackendRecovery15JoinedTransportUnit",
      "github.com/electrikmilk/cherri:TestBackendRecovery15JoinedTransportNative",
      "github.com/electrikmilk/cherri:TestBackendRecovery15LoweringFailurePropagation"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "BRG16",
    "local": [
      "github.com/electrikmilk/cherri:TestP15BRG16NumericBoundsUnit",
      "github.com/electrikmilk/cherri:TestP15BRG16NumericBoundsNative"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "BRG26",
    "local": [
      "github.com/electrikmilk/cherri:TestBackendRecovery26ExplicitBytesAfterSequentialCompilation",
      "github.com/electrikmilk/cherri:TestBackendRecovery26ExplicitFileAfterSequentialCompilation",
      "github.com/electrikmilk/cherri:TestBackendRecovery26MobileAfterSequentialCompilation"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "integration",
      "ios-runtime"
    ]
  },
  {
    "id": "BRG31",
    "local": [
      "tools/language-acceptance:BRG31ActualNativeFinalGateClosure"
    ],
    "existingNative": "tools/language-acceptance:BRG31ActualNativeFinalGateClosure",
    "family": "aggregate",
    "required": [
      "ci",
      "ios-runtime",
      "repository",
      "security"
    ]
  },
  {
    "id": "CI02",
    "local": [
      "tools/language-acceptance:runVerification"
    ],
    "existingNative": "ios27-runtime-poc:smoke",
    "family": "aggregate",
    "required": [
      "ios-runtime"
    ]
  },
  {
    "id": "F01",
    "local": [
      "tools/language-acceptance:runControl",
      "github.com/electrikmilk/cherri:TestP15F01StatementAndExpressionGuardRHS",
      "github.com/electrikmilk/cherri:TestP15F01StaticSkipsMissingTarget",
      "github.com/electrikmilk/cherri:TestP15F01BooleanStatementUsesValueNotPresence",
      "github.com/electrikmilk/cherri:TestP15F01GuardOracleRejectsMutations",
      "github.com/electrikmilk/cherri:TestP15F01RuntimeFixtureCompiles",
      "github.com/electrikmilk/cherri:TestP15F01HybridEditedPredicateGuardsRHS"
    ],
    "existingNative": "ios27-runtime-poc:coverage-f01",
    "family": "existing_poc",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "F02",
    "local": [
      "github.com/electrikmilk/cherri:TestP15F02LoopScopeUnit",
      "github.com/electrikmilk/cherri:TestP15F02LoopNativeGraph"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "FN01",
    "local": [
      "github.com/electrikmilk/cherri:TestP15FN01FunctionTyping",
      "github.com/electrikmilk/cherri:TestP15FN01ReturnAndContinuationNative"
    ],
    "existingNative": "ios27-runtime-poc:functions",
    "family": "existing_poc",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "FN02",
    "local": [
      "github.com/electrikmilk/cherri:TestP15FN02DefaultTyping",
      "github.com/electrikmilk/cherri:TestP15FN02PresenceDefaultsNative",
      "github.com/electrikmilk/cherri:TestP15T01FunctionPresenceEnvelope",
      "github.com/electrikmilk/cherri:TestP15T01DefaultsGuardedByPresence"
    ],
    "existingNative": "ios27-runtime-poc:functions",
    "family": "existing_poc",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "FN03",
    "local": [
      "github.com/electrikmilk/cherri:TestP15FN03CaptureAndRecursionTyping",
      "github.com/electrikmilk/cherri:TestP15FN03TerminatingRecursionNative"
    ],
    "existingNative": "ios27-runtime-poc:functions",
    "family": "existing_poc",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "FN04",
    "local": [
      "github.com/electrikmilk/cherri:TestP15FN04CallerInputCompleteNativeGraphs",
      "github.com/electrikmilk/cherri:TestP15FN04CallerInputWithoutFunctions",
      "github.com/electrikmilk/cherri:TestP15FN04CallerInputCorruptions"
    ],
    "existingNative": null,
    "family": "dedicated53",
    "required": [
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "L02",
    "local": [
      "github.com/electrikmilk/cherri:TestP15L02IndexBoundaryWire",
      "github.com/electrikmilk/cherri:TestP15L04IndexOracleRejectsCorruption",
      "github.com/electrikmilk/cherri:TestP15L02L04IndexNativeRoundTrip"
    ],
    "existingNative": "ios27-runtime-poc:indexing",
    "family": "existing_poc",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "L04",
    "local": [
      "github.com/electrikmilk/cherri:TestP15L04DynamicFractionalIndexGuard",
      "github.com/electrikmilk/cherri:TestP15L04IndexOracleRejectsCorruption",
      "github.com/electrikmilk/cherri:TestP15L02L04IndexNativeRoundTrip"
    ],
    "existingNative": "ios27-runtime-poc:indexing",
    "family": "existing_poc",
    "required": [
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "M02",
    "local": [
      "github.com/electrikmilk/cherri:TestP15M02MainVoidFallthrough",
      "github.com/electrikmilk/cherri:TestP15M02ExplicitMainReturnBaseline",
      "github.com/electrikmilk/cherri:TestP15M02CompleteMainGraphs",
      "github.com/electrikmilk/cherri:TestP15M02CompleteGraphCausalControls",
      "github.com/electrikmilk/cherri:TestP15M02ExactNativeWorkflowBoundary",
      "github.com/electrikmilk/cherri:TestP15M02MigratedEntryOutput",
      "github.com/electrikmilk/cherri:TestP15M02ValidatedModeRoutes",
      "github.com/electrikmilk/cherri:TestP15M02InvalidModeFailsBeforeEmission",
      "github.com/electrikmilk/cherri:TestP15M02MigrationUsesEntryContext",
      "github.com/electrikmilk/cherri:TestP15M02MigrationIsIdempotent",
      "github.com/electrikmilk/cherri:TestP15M02MigrationRejectsInvalidExistingMode"
    ],
    "existingNative": null,
    "family": "dedicated53",
    "required": [
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "N01",
    "local": [
      "github.com/electrikmilk/cherri:TestP15N01NumericConstraints",
      "github.com/electrikmilk/cherri:TestP15N01FractionalNativeDataflow"
    ],
    "existingNative": "ios27-runtime-poc:numbers",
    "family": "existing_poc",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "RP12",
    "local": [
      "github.com/electrikmilk/cherri:TestP15RP12NamedEffectsUnit",
      "github.com/electrikmilk/cherri:TestP15RP12NamedEffectsNative"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "RP14",
    "local": [
      "github.com/electrikmilk/cherri:TestP15RP14TypedCaptureUnit",
      "github.com/electrikmilk/cherri:TestP15RP14TypedCaptureNative"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "RP15",
    "local": [
      "github.com/electrikmilk/cherri:TestP15RP15CompoundOnceUnit",
      "github.com/electrikmilk/cherri:TestP15RP15CompoundOnceNative"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "RP17",
    "local": [
      "github.com/electrikmilk/cherri:TestP15RP17ComparisonsArithmeticUnit",
      "github.com/electrikmilk/cherri:TestP15RP17ComparisonsArithmeticNative"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "RP18",
    "local": [
      "github.com/electrikmilk/cherri:TestP15RP18ObservableShortCircuitUnit",
      "github.com/electrikmilk/cherri:TestP15RP18ObservableShortCircuitNative"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "RP19",
    "local": [
      "github.com/electrikmilk/cherri:TestP15RP19LiteralUnicodeUnit",
      "github.com/electrikmilk/cherri:TestP15RP19LiteralUnicodeNativeRoundTrip"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-roundtrip",
      "ios-runtime"
    ]
  },
  {
    "id": "RP21",
    "local": [
      "github.com/electrikmilk/cherri:TestP15RP21SafeIndexUnit",
      "github.com/electrikmilk/cherri:TestP15RP21SafeIndexNative"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "RP22",
    "local": [
      "github.com/electrikmilk/cherri:TestP15RP22LoopBindingsUnit",
      "github.com/electrikmilk/cherri:TestP15RP22LoopNativeGraph"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "RP24",
    "local": [
      "github.com/electrikmilk/cherri:TestP15RP24CombinedReturnRecursionUnit",
      "github.com/electrikmilk/cherri:TestP15RP24CombinedReturnRecursionNative"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "RP25",
    "local": [
      "github.com/electrikmilk/cherri:TestP15RP25CombinedDefaultTransportUnit",
      "github.com/electrikmilk/cherri:TestP15RP25CombinedDefaultTransportNative"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "RP26",
    "local": [
      "github.com/electrikmilk/cherri:TestP15RP26CallerInputVoidNative",
      "github.com/electrikmilk/cherri:TestP15RP26PartialMarkerInputBoundaries"
    ],
    "existingNative": null,
    "family": "complete149",
    "required": [
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "RP48",
    "local": [
      "tools/language-acceptance:runRepair",
      "tests/language-v2/repair:RP48"
    ],
    "existingNative": "ios27-runtime-poc:smoke",
    "family": "aggregate",
    "required": [
      "ios-runtime"
    ]
  },
  {
    "id": "S01",
    "local": [
      "github.com/electrikmilk/cherri:TestP15S01ExactUTF16TokensAndLiteralBytes",
      "github.com/electrikmilk/cherri:TestP15S01UnicodeOracleRejectsCorruption",
      "github.com/electrikmilk/cherri:TestP15S01UnicodeNativeRoundTrip"
    ],
    "existingNative": "ios27-runtime-poc:coverage-s01",
    "family": "existing_poc",
    "required": [
      "unit",
      "native-roundtrip",
      "ios-runtime"
    ]
  },
  {
    "id": "T01",
    "local": [
      "github.com/electrikmilk/cherri:TestP15T01TypedDefaultBoundaryGraphs",
      "github.com/electrikmilk/cherri:TestP15T01TypedDefaultBoundaryCorruptions",
      "github.com/electrikmilk/cherri:TestP15T01WrongTypedDefaultsRejected",
      "github.com/electrikmilk/cherri:TestP15T01OptionalMapDefaultGraphs",
      "github.com/electrikmilk/cherri:TestP15T01OptionalMapDefaultCorruptions",
      "github.com/electrikmilk/cherri:TestP15T01MapDefaultEffectOrderAndScope"
    ],
    "existingNative": null,
    "family": "dedicated53",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "V01",
    "local": [
      "github.com/electrikmilk/cherri:TestP15V01DeclarationSnapshotProduction",
      "github.com/electrikmilk/cherri:TestP15BindingCaptureTerminalCausality",
      "github.com/electrikmilk/cherri:TestP15BindingDefaultsPublicRoutes"
    ],
    "existingNative": "ios27-runtime-poc:variables",
    "family": "existing_poc",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  },
  {
    "id": "V03",
    "local": [
      "github.com/electrikmilk/cherri:TestP15V03ClipboardCapturedOnceProduction",
      "github.com/electrikmilk/cherri:TestP15BindingCaptureTerminalCausality",
      "github.com/electrikmilk/cherri:TestP15BindingDefaultsPublicRoutes"
    ],
    "existingNative": "ios27-runtime-poc:variables",
    "family": "existing_poc",
    "required": [
      "unit",
      "native-structure",
      "ios-runtime"
    ]
  }
]`), &baseline); err != nil {
		t.Fatal(err)
	}
	if len(baseline) != 37 {
		t.Fatal(len(baseline))
	}
	for _, row := range baseline {
		t.Run(row.ID, func(t *testing.T) {
			actual := mapping.Mappings[row.ID]
			// The audit's 100 names describe actual local producer authorities;
			// they are not claimed to have all been advertised by the old map.
			// The unchanged derivation functions supply that separate map baseline.
			var prior []string
			for _, item := range contracts.Acceptance.Cases {
				if item.ID == row.ID {
					prior = deriveAcceptanceTestIDs(item.ID, item.Group)
				}
			}
			for _, item := range contracts.Repair.Cases {
				if item.ID == row.ID {
					prior = deriveRepairTestIDs(item.ID, item.Title)
				}
			}
			for _, item := range contracts.Gates.Gates {
				if item.ID == row.ID {
					prior = deriveGateTestIDs(item.ID, item.ProposedTestPrefix)
				}
			}
			if len(row.Local) == 0 || len(prior) == 0 {
				t.Fatal("missing source-owned local authority")
			}
			for _, old := range prior {
				found := false
				for _, id := range actual.TestIDs {
					if id == old {
						found = true
					}
				}
				if !found {
					t.Fatalf("original mapped local ID lost: %s", old)
				}
			}
			if !finalNativeSameSet(actual.RequiredTiers, row.Required) {
				t.Fatal("original required tiers changed")
			}
			if row.Family == "existing_poc" {
				if row.ExistingNative == nil {
					t.Fatal("missing original PoC test ID")
				}
				found := false
				for _, id := range actual.TestIDs {
					if id == *row.ExistingNative {
						found = true
					}
				}
				if !found {
					t.Fatal("original PoC route replaced")
				}
			}
			if want := finalNativeRequirementTestID(row.ID); want != "" {
				found := false
				for _, id := range actual.TestIDs {
					if id == want {
						found = true
					}
				}
				if !found {
					t.Fatal("new native ID not appended")
				}
				if actual.RequiredAssertions["local_tiers_granted"] != "false" {
					t.Fatal("native map grants local tiers")
				}
			}
			if row.ID != "BRG31" && finalGateTestID(row.ID) != "" {
				t.Fatal("dedicated final gate absorbed a local requirement")
			}
		})
	}
	if finalGateTestID("RP49") == "" || finalGateTestID("BRG31") == "" || len(finalNativeRequirementIDs(true)) != 26 {
		t.Fatal("final gate partition")
	}
	for _, id := range []string{"F01", "S01", "L02", "L04", "N01", "FN01", "FN02", "FN03", "V01", "V03"} {
		if finalNativeRequirementTestID(id) != "" {
			t.Fatalf("old PoC route absorbed: %s", id)
		}
	}
}

func TestFinalNativeRoutingExactCaseProjection(t *testing.T) {
	contracts, mapErr := LoadAllContracts("", "", "")
	if mapErr != nil {
		t.Fatal(mapErr)
	}
	mapping, mapErr := BuildFinalNativeRequirementsEvidenceMap(contracts)
	if mapErr != nil {
		t.Fatal(mapErr)
	}
	observed := finalNativeRoutingTestObservation()
	artifact := EvidenceArtifact{Path: "/synthetic/final-required-gates.original.json", SHA256: strings.Repeat("e", 64)}
	records, err := finalNativeRecords(observed, artifact)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 26 {
		t.Fatal(len(records))
	}
	for _, row := range append(append([]struct {
		id, kind string
		count    int
	}{}, finalNativeRoutingTestCounts...), struct {
		id, kind string
		count    int
	}{"CI02", "aggregate", 202}, struct {
		id, kind string
		count    int
	}{"RP48", "aggregate", 202}) {
		t.Run(row.id, func(t *testing.T) {
			var got *EvidenceRecord
			for i := range records {
				if records[i].Requirements[0] == row.id {
					got = &records[i]
				}
			}
			if got == nil || got.Assertions["native_case_count"] != fmt.Sprint(row.count) || got.Assertions["native_cohort"] != row.kind ||
				got.Artifacts[0].RunID != "" || got.Tier != "ios-runtime" || got.Assertions["formal_acceptance_granted"] != "false" {
				t.Fatal("wrong exact native projection")
			}
			if got.FixtureSHA256 != got.Assertions["native_case_bindings_sha256"] || len(got.FixtureSHA256) != 64 {
				t.Fatal("unbound case projection")
			}
			for key, want := range mapping.Mappings[row.id].RequiredAssertions {
				if actual, present := got.Assertions[key]; !present || actual != want {
					t.Fatalf("native record lacks final mapping assertion %s=%q", key, want)
				}
			}
		})
	}
}

func TestFinalNativeRoutingRejectsIncompleteOrCounterfeitScope(t *testing.T) {
	faults := map[string]func(*finalGateObservation){
		"rp49_not_closed":         func(x *finalGateObservation) { x.Statuses["RP49"] = "NOT_RUN" },
		"brg31_not_closed":        func(x *finalGateObservation) { x.Statuses["BRG31"] = "NOT_RUN" },
		"ci_identity_missing":     func(x *finalGateObservation) { x.Identity = nil },
		"publication_missing":     func(x *finalGateObservation) { x.Publication = nil },
		"global_acceptance_claim": func(x *finalGateObservation) { x.GlobalClosureComplete = true },
		"native_summary_only":     func(x *finalGateObservation) { x.Native.Complete = nil },
		"false_runtime":           func(x *finalGateObservation) { x.Native.Complete.RuntimeVerified = false },
		"formal_acceptance_claim": func(x *finalGateObservation) { x.Native.Complete.FormalAcceptanceGranted = true },
		"stale_source":            func(x *finalGateObservation) { x.Native.Complete.Source.SHA = strings.Repeat("f", 40) },
		"invalid_tree":            func(x *finalGateObservation) { x.Native.Complete.Source.Tree = "not-a-tree" },
		"missing_case": func(x *finalGateObservation) {
			key, _ := finalNativeRoutingTestFirst(x.Native.Complete.Complete149)
			delete(x.Native.Complete.Complete149.Cases, key)
		},
		"wrong_total":        func(x *finalGateObservation) { x.Native.Complete.CasesVerified = 201 },
		"dedicated_missing":  func(x *finalGateObservation) { x.Native.Complete.Dedicated53 = nil },
		"wrong_kind":         func(x *finalGateObservation) { x.Native.Complete.Complete149.Kind = "dedicated53" },
		"wrong_schema":       func(x *finalGateObservation) { x.Native.Complete.Schema = "other" },
		"receipt_missing":    func(x *finalGateObservation) { delete(x.Native.Complete.CohortReceipts, "case") },
		"replay_pin_invalid": func(x *finalGateObservation) { x.Native.Complete.Complete149.ReplayOriginal.SHA256 = "bad" },
		"requirements_duplicated": func(x *finalGateObservation) {
			x.Native.Complete.RequirementsVerified[0] = x.Native.Complete.RequirementsVerified[1]
		},
		"source_metadata_empty": func(x *finalGateObservation) { x.Native.Complete.Complete149.Source = nil },
		"native_identity_empty": func(x *finalGateObservation) { x.Native.Complete.Complete149.NativeIdentity = nil },
		"semantics_missing": func(x *finalGateObservation) {
			c := x.Native.Complete.Complete149
			k, v := finalNativeRoutingTestFirst(c)
			v.Semantics = nil
			c.Cases[k] = v
		},
		"detached_case_key": func(x *finalGateObservation) {
			c := x.Native.Complete.Complete149
			k, v := finalNativeRoutingTestFirst(c)
			v.Key = "other"
			c.Cases[k] = v
		},
		"case_id_empty": func(x *finalGateObservation) {
			c := x.Native.Complete.Complete149
			k, v := finalNativeRoutingTestFirst(c)
			v.CaseID = ""
			c.Cases[k] = v
		},
		"duplicate_case_tuple": func(x *finalGateObservation) {
			c := x.Native.Complete.Complete149
			a, b := "BRG14/case-000", "BRG14/case-001"
			row := c.Cases[b]
			row.CaseID = c.Cases[a].CaseID
			row.VariantID = c.Cases[a].VariantID
			c.Cases[b] = row
		},
		"packet_hash_invalid": func(x *finalGateObservation) {
			c := x.Native.Complete.Complete149
			k, v := finalNativeRoutingTestFirst(c)
			v.Packet.SHA256 = "bad"
			c.Cases[k] = v
		},
		"related_requirement_substitution": func(x *finalGateObservation) {
			c := x.Native.Complete.Complete149
			k, v := finalNativeRoutingTestFirst(c)
			v.Requirement = "BRG10"
			c.Cases[k] = v
		},
		"unrelated_grant": func(x *finalGateObservation) {
			x.Native.RelatedRequirementsGranted = append(x.Native.RelatedRequirementsGranted, "BRG32")
		},
	}
	for name, mutate := range faults {
		t.Run(name, func(t *testing.T) {
			x := finalNativeRoutingTestObservation()
			mutate(x)
			if finalNativeReady(x) == nil {
				t.Fatal("incomplete or counterfeit routing scope admitted")
			}
		})
	}
	t.Run("cross_cohort_key_collision", func(t *testing.T) {
		x := finalNativeRoutingTestObservation()
		target, _ := finalNativeRoutingTestFirst(x.Native.Complete.Complete149)
		c := x.Native.Complete.Dedicated53
		old, row := finalNativeRoutingTestFirst(c)
		delete(c.Cases, old)
		row.Key = target
		c.Cases[target] = row
		if _, _, err := finalNativeRequirementAssertions(x, "CI02"); err == nil {
			t.Fatal("case key collision hid a dedicated case")
		}
	})
	t.Run("nil_complete_preserves_old_gate", func(t *testing.T) {
		out := finalGateNativeObservation{}
		if err := finalNativeJoin(context.Background(), nil, &finalGateNativeExpected{}, &out, ""); err != nil || out.FullRuntimeContractVerified || out.Complete != nil {
			t.Fatal("nil complete context changed old pending scope")
		}
	})
	t.Run("cancelled_parent_before_output", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		err := finalNativeJoin(ctx, nil, &finalGateNativeExpected{Complete: &completeNativeSuiteExpected{}}, &finalGateNativeObservation{}, t.TempDir())
		if err != context.Canceled {
			t.Fatal(err)
		}
	})
}

func TestFinalNativeRoutingBindsEveryOriginalCaseField(t *testing.T) {
	mutations := map[string]func(*completeNativeCaseReceipt){
		"observation":          func(c *completeNativeCaseReceipt) { c.Observation = finalNativeRoutingTestPin("different-observation") },
		"packet":               func(c *completeNativeCaseReceipt) { c.Packet = finalNativeRoutingTestPin("different-packet") },
		"source_receipt":       func(c *completeNativeCaseReceipt) { c.SourceReceipt = finalNativeRoutingTestPin("different-source") },
		"case_identity":        func(c *completeNativeCaseReceipt) { c.CaseID += "changed" },
		"variant":              func(c *completeNativeCaseReceipt) { c.VariantID += "changed" },
		"dialect":              func(c *completeNativeCaseReceipt) { c.Dialect += "changed" },
		"profile":              func(c *completeNativeCaseReceipt) { c.BuildProfile += "changed" },
		"context":              func(c *completeNativeCaseReceipt) { c.Context["runNonce"] = "different" },
		"dispatch":             func(c *completeNativeCaseReceipt) { c.Dispatch["selected"] = "different" },
		"raw":                  func(c *completeNativeCaseReceipt) { c.Raw["engine"] = finalNativeRoutingTestPin("different-engine") },
		"owner":                func(c *completeNativeCaseReceipt) { c.OwnerOriginals["syntheticOwner"] = "different" },
		"workflow":             func(c *completeNativeCaseReceipt) { c.WorkflowOriginals["syntheticWorkflow"] = "different" },
		"registry":             func(c *completeNativeCaseReceipt) { c.Registry["syntheticRegistry"] = "different" },
		"library":              func(c *completeNativeCaseReceipt) { c.LibraryBindings["syntheticLibrary"] = "different" },
		"false_semantic_value": func(c *completeNativeCaseReceipt) { c.Semantics["observed"] = true },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			x := finalNativeRoutingTestObservation()
			c := x.Native.Complete.Complete149
			key, row := finalNativeRoutingTestFirst(c)
			before, digest, err := finalNativeRequirementAssertions(x, row.Requirement)
			if err != nil {
				t.Fatal(err)
			}
			mutate(&row)
			c.Cases[key] = row
			after, changed, err := finalNativeRequirementAssertions(x, row.Requirement)
			if err != nil {
				t.Fatal(err)
			}
			if changed == digest || before["native_case_count"] != after["native_case_count"] {
				t.Fatal("same count/ID concealed changed original case")
			}
		})
	}
}

func TestFinalNativeRoutingPreservesLocalFailuresAndTiers(t *testing.T) {
	for _, name := range []string{"failed_result", "earlier_failed_record", "missing_local_tier", "complete_local_tiers", "absent_local_result", "aggregate_runtime_only"} {
		t.Run(name, func(t *testing.T) {
			id, level, status := "BRG08", "unit+native-roundtrip+ios-runtime", "PENDING_EXTERNAL"
			levels := []string{"unit", "native-roundtrip"}
			if name == "aggregate_runtime_only" {
				id, level, status, levels = "CI02", "ios-runtime", "NOT_RUN", nil
			}
			r := &Runner{results: map[string]CaseResult{id: {ID: id, TestLevel: level, Status: status, ExecutedLevels: levels}}}
			if name == "failed_result" {
				v := r.results[id]
				v.Status = "FAILED"
				r.results[id] = v
			}
			if name == "earlier_failed_record" {
				r.records = []EvidenceRecord{{EvidenceID: "original-failure", Requirements: []string{id}, Tier: "unit", ExitCode: 1, Result: "failed"}}
			}
			if name == "missing_local_tier" {
				v := r.results[id]
				v.ExecutedLevels = []string{"unit"}
				r.results[id] = v
			}
			if name == "absent_local_result" {
				delete(r.results, id)
			}
			record := EvidenceRecord{EvidenceID: "synthetic-native", Requirements: []string{id}, Tier: "ios-runtime", Result: "passed", TestID: finalNativeRequirementTestID(id)}
			finalNativeAppendRuntime(r, []EvidenceRecord{record})
			got, exists := r.results[id]
			switch name {
			case "failed_result", "earlier_failed_record":
				if got.Passed || got.Status != "FAILED" {
					t.Fatal("local failure erased")
				}
			case "missing_local_tier":
				if got.Passed || got.Status == "PASSED" {
					t.Fatal("native execution granted missing roundtrip")
				}
			case "absent_local_result":
				if exists {
					t.Fatal("native runtime invented local producer")
				}
			default:
				if !got.Passed || got.Status != "PASSED" {
					t.Fatal("genuine required-tier join absent")
				}
			}
			if name == "earlier_failed_record" && (len(r.records) != 2 || r.records[0].EvidenceID != "original-failure") {
				t.Fatal("original failure dropped")
			}
		})
	}
}

func TestFinalNativeRoutingUnboundEvidenceRemainsRejected(t *testing.T) {
	t.Setenv("CHERRI_FINAL_GATES_EXPECTED", "")
	t.Setenv("CHERRI_FINAL_GATES_EXPECTED_SHA256", "")
	t.Setenv("CHERRI_FINAL_GATES_MANIFEST", "")
	x := finalNativeRoutingTestObservation()
	records, err := finalNativeRecords(x, EvidenceArtifact{Path: filepath.Join(t.TempDir(), "final-required-gates.original.json"), SHA256: strings.Repeat("e", 64)})
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range records {
		t.Run(record.Requirements[0], func(t *testing.T) {
			if validateFinalNativeRecord(record.Requirements[0], record, &finalGateRecordReplay{}) == nil {
				t.Fatal("native labels/counts accepted without independent originals")
			}
		})
	}
}

func TestFinalNativeRoutingExplicitEvidenceInput(t *testing.T) {
	t.Setenv("CHERRI_FINAL_GATES_EXPECTED", filepath.Join(t.TempDir(), "expected.json"))
	t.Setenv("CHERRI_FINAL_GATES_EXPECTED_SHA256", strings.Repeat("c", 64))
	t.Setenv("CHERRI_FINAL_GATES_MANIFEST", filepath.Join(t.TempDir(), "locators.json"))
	for _, fault := range []string{"positive_ingress_only", "missing_pin", "relative_path", "wrong_digest", "stale_source", "duplicate_record", "formal_claim", "unrelated_record"} {
		t.Run(fault, func(t *testing.T) {
			x := finalNativeRoutingTestObservation()
			records, err := finalNativeRecords(x, EvidenceArtifact{Path: "/synthetic/final-required-gates.original.json", SHA256: strings.Repeat("e", 64)})
			if err != nil {
				t.Fatal(err)
			}
			envelope := finalNativeEvidenceEnvelope{Schema: finalNativeEvidenceSchema, ImplementationSHA: x.ImplementationSHA, ExpectedContextSHA256: x.ExpectedSHA256, Records: records}
			switch fault {
			case "stale_source":
				envelope.ImplementationSHA = strings.Repeat("f", 40)
			case "duplicate_record":
				envelope.Records[0] = envelope.Records[1]
			case "formal_claim":
				envelope.FormalAcceptanceGranted = true
			case "unrelated_record":
				envelope.Records[0].Requirements = []string{"BRG32"}
			}
			raw, err := json.Marshal(envelope)
			if err != nil {
				t.Fatal(err)
			}
			name := filepath.Join(t.TempDir(), "native-evidence.json")
			if err = os.WriteFile(name, raw, 0600); err != nil {
				t.Fatal(err)
			}
			hash := ciIdentityDigest(raw)
			if fault == "missing_pin" {
				hash = ""
			}
			if fault == "relative_path" {
				name = "native-evidence.json"
			}
			if fault == "wrong_digest" {
				hash = strings.Repeat("f", 64)
			}
			t.Setenv("CHERRI_FINAL_NATIVE_EVIDENCE", name)
			t.Setenv("CHERRI_FINAL_NATIVE_EVIDENCE_SHA256", hash)
			path, pin, present, err := finalNativeEvidenceEnvironment()
			if err == nil {
				_, err = finalNativeReadEvidence(path, pin, x.ImplementationSHA)
			}
			if !present {
				t.Fatal("explicit input ignored")
			}
			if fault == "positive_ingress_only" {
				if err != nil {
					t.Fatal(err)
				}
				if validateFinalNativeRecord(records[0].Requirements[0], records[0], &finalGateRecordReplay{}) == nil {
					t.Fatal("ingress alone gained native acceptance")
				}
			} else if err == nil {
				t.Fatal("bad explicit evidence ingress accepted")
			}
		})
	}
}

func TestFinalNativeRoutingSeparateNativeAndCIArtifacts(t *testing.T) {
	t.Setenv("CHERRI_FINAL_GATES_EXPECTED", "")
	t.Setenv("CHERRI_FINAL_GATES_EXPECTED_SHA256", "")
	t.Setenv("CHERRI_FINAL_GATES_MANIFEST", "")
	for _, native := range []bool{true, false} {
		t.Run(fmt.Sprint(native), func(t *testing.T) {
			body := []byte("{}\n")
			name := filepath.Join(t.TempDir(), "final-required-gates.original.json")
			if err := os.WriteFile(name, body, 0600); err != nil {
				t.Fatal(err)
			}
			id := "CI02"
			testID := finalNativeRequirementTestID(id)
			if !native {
				testID = "ios27-runtime-poc:smoke"
			}
			record := EvidenceRecord{EvidenceID: "synthetic-unbound", Requirements: []string{id}, Tier: "ios-runtime", ImplementationSHA: strings.Repeat("a", 40),
				TestID: testID, Result: "passed", Assertions: map[string]string{"synthetic": "true"}, Artifacts: []EvidenceArtifact{{Path: name, SHA256: ciIdentityDigest(body)}}}
			contracts := &ContractsSet{Acceptance: &ContractFile{Cases: []CaseSpec{{ID: id, MinimumTestLevel: "iOS", Group: "verification"}}}, Repair: &RepairContractFile{}, Gates: &GatesContractFile{}}
			report, err := ValidateEvidenceManifest(&EvidenceManifest{ImplementationSHA: record.ImplementationSHA, Records: []EvidenceRecord{record}}, contracts, "local")
			if err == nil || report.ClosureComplete || report.Results[0].Status != "FAILED" {
				t.Fatal("unbound native/CI artifact accepted")
			}
			text := strings.Join(report.ValidationErrors, "\n")
			if native {
				if strings.Contains(text, "unbound CI artifact") || !strings.Contains(text, "FINAL_NATIVE_RECORD_NOT_DEDICATED") {
					t.Fatal(text)
				}
			} else if !strings.Contains(text, "unbound CI artifact") {
				t.Fatal("old CI artifact requirement removed")
			}
		})
	}
}

func TestFinalNativeRoutingAuditPreservesLocalOutcome(t *testing.T) {
	record := EvidenceRecord{Requirements: []string{"BRG08"}, Tier: "ios-runtime", TestID: finalNativeRequirementTestID("BRG08"), Result: "passed", Assertions: map[string]string{"native_cohort": "case", "native_case_count": "1", "native_case_bindings_sha256": strings.Repeat("a", 64), "native_replay_receipts_sha256": strings.Repeat("b", 64)}, Artifacts: []EvidenceArtifact{{Path: "original.json", SHA256: strings.Repeat("c", 64)}}}
	row := ExecutionAuditRow{ID: "BRG08", Status: "FAIL", PositiveAndNegative: false, Scope: "original-local-scope", Blocker: "original-local-failure", TestNames: []string{"original-local-test"}, ProductionPath: []string{"original.go"}}
	before := row
	applyFinalNativeRuntimeAudit(&row, &Runner{records: []EvidenceRecord{record}})
	if row.Status != before.Status || row.PositiveAndNegative != before.PositiveAndNegative || row.Scope != before.Scope || row.Blocker != before.Blocker ||
		row.NativeRuntime == nil || row.NativeRuntime.LocalTiersGranted || row.NativeRuntime.FormalAcceptanceGranted ||
		!reflect.DeepEqual(row.TestNames[:1], before.TestNames) || !reflect.DeepEqual(row.ProductionPath[:1], before.ProductionPath) {
		t.Fatal("native audit overwrote local evidence")
	}
}

func TestFinalNativeRoutingBRG31ProviderBoundary(t *testing.T) {
	t.Setenv("CHERRI_FINAL_GATES_EXPECTED", "")
	t.Setenv("CHERRI_FINAL_GATES_EXPECTED_SHA256", "")
	t.Setenv("CHERRI_FINAL_GATES_MANIFEST", "")
	for _, fault := range []string{"exact_unbound_gate", "borrowed_ci_run", "old_poc_name", "different_requirement", "additional_requirement", "different_tier", "different_command", "wrong_artifact_name", "missing_digest", "extra_artifact"} {
		t.Run(fault, func(t *testing.T) {
			body := []byte("{}\n")
			name := filepath.Join(t.TempDir(), "final-required-gates.original.json")
			if err := os.WriteFile(name, body, 0600); err != nil {
				t.Fatal(err)
			}
			record := EvidenceRecord{
				EvidenceID: "synthetic-brg31-unbound", Requirements: []string{"BRG31"}, Tier: "ios-runtime",
				ImplementationSHA: strings.Repeat("a", 40), TestID: finalGateTestID("BRG31"),
				Command: []string{"internal", finalGateSchema, "BRG31"}, Result: "passed", ExitCode: 0,
				Assertions: map[string]string{"scope": finalGateScope("BRG31"), "global_closure_complete": "false",
					"selected_required_gates_successful": "true", "predeclared_selection": "true", "stale_and_missing_candidates_rejected": "true"},
				Artifacts: []EvidenceArtifact{{Path: name, SHA256: ciIdentityDigest(body)}},
			}
			switch fault {
			case "borrowed_ci_run":
				record.Artifacts[0].RunID = "unrelated-native-poc"
			case "old_poc_name":
				record.TestID = "ios27-runtime-poc:smoke"
			case "different_requirement":
				record.Requirements = []string{"BRG26"}
			case "additional_requirement":
				record.Requirements = append(record.Requirements, "BRG26")
			case "different_tier":
				record.Tier = "ios-ui"
			case "different_command":
				record.Command[2] = "BRG26"
			case "wrong_artifact_name":
				other := filepath.Join(filepath.Dir(name), "other.json")
				if err := os.WriteFile(other, body, 0600); err != nil {
					t.Fatal(err)
				}
				record.Artifacts[0].Path = other
			case "missing_digest":
				record.Artifacts[0].SHA256 = ""
			case "extra_artifact":
				record.Artifacts = append(record.Artifacts, record.Artifacts[0])
			}
			if finalNativeGateRecordCandidate(record) != (fault == "exact_unbound_gate") {
				t.Fatal("BRG31 provider ingress is too broad or rejects the exact shape")
			}
			if err := validateFinalRequiredGateRecordWithReplay("BRG31", record, &finalGateRecordReplay{}); err == nil {
				t.Fatal("native gate shape alone fabricated original acceptance")
			} else if fault == "borrowed_ci_run" && !strings.Contains(err.Error(), "FINAL_GATE_NATIVE_PROVIDER_BINDING") {
				t.Fatal("borrowed CI run was not rejected at the exact provider boundary", err)
			}
			if fault == "exact_unbound_gate" || fault == "old_poc_name" {
				contracts := &ContractsSet{Acceptance: &ContractFile{}, Repair: &RepairContractFile{}, Gates: &GatesContractFile{Gates: []RecoveryGate{{ID: "BRG31", MinimumEvidenceTiers: []string{"ios-runtime"}}}}}
				report, err := ValidateEvidenceManifest(&EvidenceManifest{ImplementationSHA: record.ImplementationSHA, Records: []EvidenceRecord{record}}, contracts, "local")
				if err == nil || report.ClosureComplete {
					t.Fatal("unbound original gate admitted")
				}
				message := strings.Join(report.ValidationErrors, "\n")
				if fault == "exact_unbound_gate" {
					if strings.Contains(message, "unbound CI artifact") || !strings.Contains(message, "FINAL_GATE_INDEPENDENT_CONTEXT_UNAVAILABLE") {
						t.Fatal(message)
					}
				} else if !strings.Contains(message, "unbound CI artifact") {
					t.Fatal("historical PoC CI binding was relaxed", message)
				}
			}
		})
	}
}
