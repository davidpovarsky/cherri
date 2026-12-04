package main

import (
	"fmt"
	"strings"
	"testing"

	"howett.net/plist"
)

// A dialect-specific compile failure can demote a shared natural candidate
// after the other dialect has already compiled it. The retained candidate and
// the exact fallback must both be verified against the current shared plan.
func TestSemanticHybridDialectRepairInvalidatesCompiledPlan(t *testing.T) {
	for _, format := range []int{plist.XMLFormat, plist.BinaryFormat} {
		for _, brokenLegacy := range []bool{false, true} {
			t.Run(fmt.Sprintf("format=%d/brokenLegacy=%t", format, brokenLegacy), func(t *testing.T) {
				const original = "hybrid-cache-original"
				doc, _ := semBuildDocFromActions(t, []any{
					map[string]any{
						"WFWorkflowActionIdentifier": "is.workflow.actions.comment",
						"WFWorkflowActionParameters": map[string]any{
							"WFCommentActionText": original,
							"UUID":                "C165042D-8CDD-4DCB-B592-B8D10B645F08",
						},
					},
					map[string]any{
						"WFWorkflowActionIdentifier": "is.workflow.actions.comment",
						"WFWorkflowActionParameters": map[string]any{
							"WFCommentActionText": "hybrid-cache-retained",
							"UUID":                "69DA02EC-A1C3-4EF5-8F58-B419088080E2",
						},
					},
				}, format)
				plan, err := PlanHybridImport(doc)
				if err != nil {
					t.Fatal(err)
				}
				if len(plan.Decisions) != 2 || plan.NaturalVerifiedCount != 2 {
					t.Fatalf("baseline must contain two verified natural actions: %+v", plan)
				}
				ctx, err := buildSemanticImportContext(doc, DefaultReverseActionRegistry(), false)
				if err != nil {
					t.Fatal(err)
				}

				decision := &plan.Decisions[0]
				validCall := &decision.LegacyCall
				brokenCall := &decision.V2Call
				if brokenLegacy {
					validCall, brokenCall = brokenCall, validCall
				}
				if strings.Count(*validCall, original) != 1 {
					t.Fatalf("baseline natural call must contain the original text once: %q", *validCall)
				}
				*validCall = strings.Replace(*validCall, original, "hybrid-cache-stale", 1)
				*brokenCall = "cherriMissingHybridCacheRegressionAction()"
				decision.Classification = "NATURAL_CANDIDATE"
				decision.CandidateStatus = "CANDIDATE"
				ctx.captureCandidateSnapshot(plan)
				ctx.postAtomicActionCnt = countActiveNaturalCandidates(plan)

				if err := ctx.verifyAndStabilizePlan(plan); err != nil {
					t.Fatalf("repair must discard the other dialect's stale compiled map: %v", err)
				}
				if plan.Decisions[0].Classification != "EXACT_NATIVE_FALLBACK" ||
					plan.Decisions[0].CandidateStatus != "DEMOTED" ||
					plan.Decisions[1].Classification != "NATURAL_VERIFIED" ||
					plan.NaturalVerifiedCount != 1 || plan.ExactNativeCount != 1 {
					t.Fatalf("repair must demote only the broken candidate: %+v", plan)
				}
				for _, legacy := range []bool{true, false} {
					var rendered string
					if legacy {
						rendered, err = formatHybridLegacySource(doc, plan)
					} else {
						rendered, err = formatHybridV2Source(doc, plan)
					}
					if err != nil {
						t.Fatal(err)
					}
					compiled, err := compileHybridSource(rendered, legacy)
					if err != nil {
						t.Fatalf("repaired legacy=%t source failed: %v", legacy, err)
					}
					if !plistValuesStrictlyEqual(doc.RawRoot, compiled) {
						t.Fatalf("repaired legacy=%t workflow differs at %s", legacy, firstPlistDiffPath(doc.RawRoot, compiled, ""))
					}
					if hasImportProvenanceKey(compiled) {
						t.Fatalf("repaired legacy=%t workflow leaked import provenance", legacy)
					}
				}
			})
		}
	}
}

// Cache invalidation must not turn a real raw-wire mismatch into acceptance.
func TestSemanticHybridRawParityStillFailsClosed(t *testing.T) {
	for _, format := range []int{plist.XMLFormat, plist.BinaryFormat} {
		t.Run(fmt.Sprintf("format=%d", format), func(t *testing.T) {
			doc, _ := semBuildDocFromActions(t, []any{
				map[string]any{
					"WFWorkflowActionIdentifier": "is.workflow.actions.comment",
					"WFWorkflowActionParameters": map[string]any{
						"WFCommentActionText": "hybrid-raw-original",
						"UUID":                "FBF0E702-057E-4CE7-AE20-266D1FBDECA1",
					},
				},
			}, format)
			plan, err := PlanHybridImport(doc)
			if err != nil {
				t.Fatal(err)
			}
			ctx, err := buildSemanticImportContext(doc, DefaultReverseActionRegistry(), false)
			if err != nil {
				t.Fatal(err)
			}
			ctx.demoteSingleIndexToFallback(plan, 0, "UNREPRESENTABLE_PARAM")
			record := doc.Actions[0]
			record.Parameters = deepClonePlistMap(record.Parameters)
			record.Parameters["WFCommentActionText"] = "hybrid-raw-corrupted"
			plan.Decisions[0].LegacyCall, err = formatRawLegacyActionCall(record)
			if err != nil {
				t.Fatal(err)
			}
			plan.Decisions[0].V2Call, err = formatRawV2ActionCall(record)
			if err != nil {
				t.Fatal(err)
			}
			if err := ctx.verifyAndStabilizePlan(plan); err == nil ||
				!strings.Contains(err.Error(), "zero natural actions remaining") {
				t.Fatalf("a genuine raw mismatch must still fail closed: %v", err)
			}
		})
	}
}
