package main

// Dedicated native T01/FN04/M02 packets preserve all original source factories,
// original complete graph oracles, and original target actions. Fresh names and
// the separate M02 caller are transport artifacts, never runtime acceptance.
import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/lower"
	"github.com/electrikmilk/cherri/internal/language/migrate"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"howett.net/plist"
)

const p15Dedicated53Schema = "cherri-dedicated53-native-packet/1"

func p15Dedicated53Name(requirement, caseID, token string, caller bool) string {
	prefix := "CherriD53_" + requirement + "_"
	if caller {
		prefix = "CherriD53Caller_"
	}
	return prefix + p15NativeContractSHA([]byte(caseID))[:16] + "_" + token
}

func p15Dedicated53CallerUUID(caseID, token string) string {
	value := sha256.Sum256([]byte("dedicated53-caller:" + caseID + ":" + token))
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", value[0:4], value[4:6], value[6:8], value[8:10], value[10:16])
}

func p15Dedicated53Document(t *testing.T, name string, document map[string]any) map[string]any {
	t.Helper()
	raw, err := plist.Marshal(document, plist.XMLFormat)
	if err != nil {
		t.Fatal(err)
	}
	decoded, actions := p15NativeContractActions(t, raw)
	if !reflect.DeepEqual(decoded, document) {
		t.Fatal("dedicated packet serialization changed the complete document")
	}
	return map[string]any{
		"name": name, "filename": name + ".shortcut",
		"unsignedBase64": base64.StdEncoding.EncodeToString(raw),
		"unsignedSha256": p15NativeContractSHA(raw), "unsignedBytes": len(raw),
		"actionCount": len(actions),
	}
}

func p15Dedicated53Emit(t *testing.T, requirement, caseID, originalTest, oracle, filename, source, mode string, raw []byte, actions []map[string]any, slots []p15NativeContractSlot, effects []string) {
	t.Helper()
	token, enrolled := os.LookupEnv("CHERRI_DEDICATED53_PACKET_TOKEN")
	if !enrolled {
		// Ordinary Go suites exercise the original graph oracles without a
		// native enrollment. As in TestP15NativeCallerInputPackets, all-zero
		// names are unit-only; the native packet parser rejects them.
		token = strings.Repeat("0", 32)
	} else if !regexp.MustCompile("^[0-9a-f]{32}$").MatchString(token) || token == strings.Repeat("0", 32) {
		t.Fatal("dedicated53 native enrollment requires its independently bound nonzero token")
	}
	if slots == nil {
		slots = []p15NativeContractSlot{}
	}
	if effects == nil {
		effects = []string{}
	}
	canonical := p15NativeContractFixture{
		Schema: p15NativeContractExportSchema, Requirement: requirement, CaseID: caseID,
		OriginalTest: originalTest, OriginalGraphOracle: oracle, CompileFilename: filename,
		SourceBase64: base64.StdEncoding.EncodeToString([]byte(source)),
		SourceSHA256: p15NativeContractSHA([]byte(source)), SourceBytes: len([]byte(source)),
		UnsignedBase64: base64.StdEncoding.EncodeToString(raw),
		UnsignedSHA256: p15NativeContractSHA(raw), UnsignedBytes: len(raw),
		ActionCount: len(actions), ObservationMode: mode, Slots: slots, RequiredEffects: effects,
		NativeExecuted: false, FormalAccepted: false,
	}
	original, _ := p15NativeContractActions(t, raw)
	target, targetActions := p15NativeContractActions(t, raw)
	name := p15Dedicated53Name(requirement, caseID, token, false)
	originalName, namePresent := target["WFWorkflowName"]
	if namePresent {
		if _, ok := originalName.(string); !ok {
			t.Fatal("original workflow name is not text")
		}
	}
	target["WFWorkflowName"] = name
	indices := []int{}
	for index, action := range targetActions {
		if action["WFWorkflowActionIdentifier"] != "is.workflow.actions.runworkflow" {
			continue
		}
		params, ok := action["WFWorkflowActionParameters"].(map[string]any)
		if !ok {
			t.Fatal("original self-call parameters missing")
		}
		selector, ok := params["WFWorkflow"].(map[string]any)
		if !ok || len(selector) != 2 || selector["isSelf"] != true {
			t.Fatal("dedicated original unexpectedly calls a different workflow")
		}
		old, ok := selector["workflowName"].(string)
		if !ok || old == "" || params["WFWorkflowName"] != old {
			t.Fatal("original self-call name authorities disagree")
		}
		selector["workflowName"] = name
		params["WFWorkflowName"] = name
		indices = append(indices, index)
	}
	targetPacket := p15Dedicated53Document(t, name, target)

	// Prove the complete inverse, including every unknown top-level field and
	// every original action parameter. UUIDs and action ordering never change.
	restoredRaw, err := base64.StdEncoding.DecodeString(targetPacket["unsignedBase64"].(string))
	if err != nil {
		t.Fatal(err)
	}
	restored, restoredActions := p15NativeContractActions(t, restoredRaw)
	if namePresent {
		restored["WFWorkflowName"] = originalName
	} else {
		delete(restored, "WFWorkflowName")
	}
	for _, index := range indices {
		oldParams := actions[index]["WFWorkflowActionParameters"].(map[string]any)
		params := restoredActions[index]["WFWorkflowActionParameters"].(map[string]any)
		params["WFWorkflowName"] = oldParams["WFWorkflowName"]
		params["WFWorkflow"].(map[string]any)["workflowName"] = oldParams["WFWorkflow"].(map[string]any)["workflowName"]
	}
	if !reflect.DeepEqual(restored, original) {
		t.Fatal("fresh-name transport changed an original native value or action")
	}

	var caller any
	if requirement == "M02" {
		callerName := p15Dedicated53Name(requirement, caseID, token, true)
		caller = p15Dedicated53Document(t, callerName, map[string]any{
			"WFWorkflowName": callerName,
			"WFWorkflowActions": []any{map[string]any{
				"WFWorkflowActionIdentifier": "is.workflow.actions.runworkflow",
				"WFWorkflowActionParameters": map[string]any{
					"WFWorkflowName": name,
					"WFWorkflow":     map[string]any{"isSelf": false, "workflowName": name},
					"UUID":           p15Dedicated53CallerUUID(caseID, token),
				},
			}},
		})
	}
	packet := map[string]any{
		"schema": p15Dedicated53Schema, "requirement": requirement, "caseId": caseID,
		"packetToken": token, "fixtureId": requirement + "/" + caseID,
		"canonicalFixture": canonical, "target": targetPacket, "caller": caller,
		"transport": map[string]any{
			"kind":                "EXACT_NAME_AND_SELF_REFERENCE_ONLY",
			"originalNamePresent": namePresent, "originalName": originalName,
			"selfCallIndices": indices,
		},
		"nativeExecuted": false, "formalAcceptanceGranted": false,
	}
	encoded, err := json.Marshal(packet)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("P15_DEDICATED53_PACKET sha256=%s bytes=%d base64=%s",
		p15NativeContractSHA(encoded), len(encoded), base64.StdEncoding.EncodeToString(encoded))
}

func TestP15Dedicated53NativePackets(t *testing.T) {
	// An unenrolled original case must never silently inherit the Void oracle.
	for _, unknown := range []string{"", "__unregistered__", "return_zero_extra"} {
		if _, err := p15NativeContractMainResult(unknown); err == nil {
			t.Fatalf("unenrolled main case %q was accepted", unknown)
		}
	}
	t.Run("T01", func(t *testing.T) {
		for _, tc := range p15TypedDefaultCases() {
			t.Run("typed/"+tc.name, func(t *testing.T) {
				source := p15TypedDefaultSource(tc)
				p15FunctionTypedProgram(t, source, map[string]string{
					"echo(" + tc.supplied + ")": "AnyContent", "echo()": "AnyContent", "echo(value:" + tc.supplied + ")": "AnyContent",
				})
				raw, _, actions := p15NativeContractCompile(t, "p15-short-circuit.cherri", source)
				if _, err := p15TypedDefaultGraph(actions, tc); err != nil {
					t.Fatal(err)
				}
				supplied := p15NativeContractLiteral(t, tc.supplied)
				fallback := p15NativeContractLiteral(t, tc.fallback)
				slots := []p15NativeContractSlot{
					{"supplied", tc.annotation, true, supplied},
					{"omitted", tc.annotation, true, fallback},
					{"named", tc.annotation, true, supplied},
				}
				p15Dedicated53Emit(t, "T01", "typed/"+tc.name,
					"TestP15T01TypedDefaultBoundaryGraphs/"+tc.name, "p15TypedDefaultGraph",
					"p15-short-circuit.cherri", source, "caller-slots-before-original-void", raw, actions, slots, nil)
			})
		}
		for _, tc := range p15OptionalMapDefaultCases() {
			for _, mode := range []string{"omitted", "none", "empty"} {
				t.Run("optional/"+tc.name+"/"+mode, func(t *testing.T) {
					source := p15OptionalMapDefaultSource(tc, mode)
					p15FunctionTypedProgram(t, source, map[string]string{})
					raw, _, actions := p15NativeContractCompile(t, "p15-short-circuit.cherri", source)
					if _, err := p15OptionalMapDefaultGraph(actions, tc, mode); err != nil {
						t.Fatal(err)
					}
					value := p15NativeContractLiteral(t, tc.source)
					if mode == "empty" {
						value = map[string]any{}
					} else if mode == "none" {
						value = nil
					}
					p15Dedicated53Emit(t, "T01", "optional/"+tc.name+"/"+mode,
						"TestP15T01OptionalMapDefaultGraphs/"+tc.name+"/"+mode, "p15OptionalMapDefaultGraph",
						"p15-short-circuit.cherri", source, "optional-caller-slot-before-original-void", raw, actions,
						[]p15NativeContractSlot{{"result", "Map<Text,AnyContent>?", mode != "none", value}}, nil)
				})
			}
		}
		for _, optional := range []bool{false, true} {
			t.Run(fmt.Sprintf("effects/optional_%t", optional), func(t *testing.T) {
				source := p15MapDefaultEffectSource(optional)
				p15FunctionTypedProgram(t, source, map[string]string{})
				raw, _, actions := p15NativeContractCompile(t, "p15-short-circuit.cherri", source)
				if _, err := p15MapDefaultEffectGraph(actions, optional); err != nil {
					t.Fatal(err)
				}
				annotation := "Map<Text,AnyContent>"
				if optional {
					annotation += "?"
				}
				p15Dedicated53Emit(t, "T01", fmt.Sprintf("effects/optional_%t", optional),
					fmt.Sprintf("TestP15T01MapDefaultEffectOrderAndScope/optional_%t", optional), "p15MapDefaultEffectGraph",
					"p15-short-circuit.cherri", source, "caller-slots-and-ordered-default-effects", raw, actions,
					[]p15NativeContractSlot{
						{"supplied", annotation, true, map[string]any{}},
						{"omitted", annotation, true, map[string]any{"seed": "SEED", "first": "FIRST", "second": "SECOND"}},
					}, []string{"omitted:FIRST", "omitted:SECOND"})
			})
		}
	})
	t.Run("FN04", func(t *testing.T) {
		for _, nested := range []bool{false, true} {
			t.Run(fmt.Sprintf("nested_%t", nested), func(t *testing.T) {
				source := p15CallerInputSource(nested)
				callee := "inspect"
				if nested {
					callee = "outer"
				}
				p15FunctionTypedProgram(t, source, map[string]string{callee + `("VALUE")`: "Text"})
				raw, _, actions := p15NativeContractCompile(t, "p15-short-circuit.cherri", source)
				if _, err := p15CallerInputGraph(actions, nested); err != nil {
					t.Fatal(err)
				}
				p15Dedicated53Emit(t, "FN04", fmt.Sprintf("nested_%t", nested),
					fmt.Sprintf("TestP15FN04CallerInputCompleteNativeGraphs/nested_%t", nested), "p15CallerInputGraph",
					"p15-short-circuit.cherri", source, "fresh-caller-input-and-original-clipboard", raw, actions,
					[]p15NativeContractSlot{{"callerInput", "Text", true, nil}}, nil)
			})
		}
		t.Run("without_functions", func(t *testing.T) {
			source := "getVariable(system.input)\ngetVariable(ShortcutInput)"
			raw, _, actions := p15NativeContractCompile(t, "p15-short-circuit.cherri", source)
			want := map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.getvariable", "WFWorkflowActionParameters": map[string]any{
				"WFVariable": p15FunctionAttachment(map[string]any{"Type": "ExtensionInput"}),
			}}
			if len(actions) != 3 {
				t.Fatal("ordinary caller input action inventory changed")
			}
			if err := p15M02MainVoidBoundaryError(actions); err != nil {
				t.Fatal(err)
			}
			for _, action := range actions[:2] {
				if !reflect.DeepEqual(p15FunctionComparable(action, false), want) {
					t.Fatal("ordinary caller input lost original ExtensionInput")
				}
			}
			p15Dedicated53Emit(t, "FN04", "without_functions",
				"TestP15FN04CallerInputWithoutFunctions", "original-two-ExtensionInput-reads-and-main-Void",
				"p15-short-circuit.cherri", source, "two-original-input-reads-before-void", raw, actions,
				[]p15NativeContractSlot{{"system.input", "Text", true, nil}, {"ShortcutInput", "Text", true, nil}}, nil)
		})
	})
	t.Run("M02", func(t *testing.T) {
		for _, tc := range p15M02GraphCases() {
			t.Run("main/"+tc.name, func(t *testing.T) {
				raw, root, actions := p15NativeContractCompile(t, "p15-none-clear.cherri", tc.source)
				if err := p15M02GraphError(actions, tc); err != nil {
					t.Fatal(err)
				}
				if _, present := root["outputMode"]; present {
					t.Fatal("entry-mode compiler metadata escaped to native workflow")
				}
				slot, err := p15NativeContractMainResult(tc.name)
				if err != nil {
					t.Fatal(err)
				}
				p15Dedicated53Emit(t, "M02", "main/"+tc.name,
					"TestP15M02CompleteMainGraphs/"+tc.name, "p15M02GraphError",
					"p15-none-clear.cherri", tc.source, "unaltered-target-and-separate-caller", raw, actions,
					[]p15NativeContractSlot{slot}, nil)
			})
		}
		for _, inputActions := range [][]any{
			{},
			{map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext", "WFWorkflowActionParameters": map[string]any{
				"WFTextActionText": "M02_NATIVE_RESULT", "UUID": "11111111-1111-4111-8111-111111111111",
			}}},
		} {
			t.Run(fmt.Sprintf("exact_native/actions_%d", len(inputActions)), func(t *testing.T) {
				original := map[string]any{"WFWorkflowName": "M02_NATIVE", "WFWorkflowActions": inputActions,
					"M02UnknownField": map[string]any{"empty": "", "false": false, "zero": 0}}
				data, err := plist.Marshal(original, plist.XMLFormat)
				if err != nil {
					t.Fatal(err)
				}
				source := "native.workflow(native.plist(" + formatCherriDoubleQuotedString(string(data)) + "), exact: true)\n"
				raw, got, actions := p15NativeContractCompile(t, "p15-none-clear.cherri", source)
				var want map[string]any
				if _, err := plist.Unmarshal(data, &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatal("complete exact native workflow changed")
				}
				slot := p15NativeContractSlot{"result", "Void", false, nil}
				if len(inputActions) == 1 {
					slot = p15NativeContractSlot{"result", "Text", true, "M02_NATIVE_RESULT"}
				}
				p15Dedicated53Emit(t, "M02", fmt.Sprintf("exact_native/actions_%d", len(inputActions)),
					fmt.Sprintf("TestP15M02ExactNativeWorkflowBoundary/actions_%d", len(inputActions)), "whole-original-native-document-equality",
					"p15-none-clear.cherri", source, "unaltered-target-and-separate-caller", raw, actions,
					[]p15NativeContractSlot{slot}, nil)
			})
		}
		for _, legacy := range []string{"", "text(\"M02_MIGRATED\")", "#define name M02_MIGRATED_NAME\ntext(\"M02_MIGRATED\")"} {
			t.Run(fmt.Sprintf("migration/source_%d", len(legacy)), func(t *testing.T) {
				source, diagnostics, err := migrate.MigrateSourceWithDiagnostics(legacy)
				if err != nil || len(diagnostics) != 0 || strings.Count(source, "outputMode: \"legacy\"") != 1 {
					t.Fatal("original entry migration did not preserve explicit legacy mode", err, diagnostics)
				}
				raw, root, actions := p15NativeContractCompile(t, "p15-none-clear.cherri", source)
				g := &p15FunctionGraph{actual: actions, groups: map[string]bool{}}
				slot := p15NativeContractSlot{"result", "Void", false, nil}
				if legacy != "" {
					g.emit("gettext", map[string]any{"WFTextActionText": "M02_MIGRATED"})
					slot = p15NativeContractSlot{"result", "Text", true, "M02_MIGRATED"}
				}
				if err := g.compare(); err != nil {
					t.Fatal(err)
				}
				if _, exists := root["outputMode"]; exists {
					t.Fatal("migration metadata escaped to native workflow")
				}
				if strings.Contains(legacy, "#define name") {
					program := p15M02Parse(t, source)
					header, ok := program.Declarations[0].(*syntax.ShortcutDecl)
					if !ok || header.Name != "M02_MIGRATED_NAME" {
						t.Fatal("migration changed the existing declared name")
					}
					workflow, lowerErr := lower.NewLowerer(schema.DefaultRegistry()).LowerProgram(program)
					if lowerErr != nil || workflow.Name != "M02_MIGRATED_NAME" {
						t.Fatal("checked lowering lost the existing workflow name", lowerErr)
					}
				}
				// Ensure the whole document is serializable without hidden Go values.
				if _, err := json.Marshal(root); err != nil {
					t.Fatal(err)
				}
				p15Dedicated53Emit(t, "M02", fmt.Sprintf("migration/source_%d", len(legacy)),
					fmt.Sprintf("TestP15M02MigratedEntryOutput/source_%d", len(legacy)), "original-migration-and-complete-output-graph",
					"p15-none-clear.cherri", source, "unaltered-target-and-separate-caller", raw, actions,
					[]p15NativeContractSlot{slot}, nil)
			})
		}
	})
}
