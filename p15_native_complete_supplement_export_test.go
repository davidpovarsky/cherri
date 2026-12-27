package main

// Export the five remaining original runtime scenario families without editing
// their programs, synthesizing provider actions, or granting native acceptance.
// The existing whole-graph oracles remain the authority for the unsigned bytes.
import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"reflect"
	"strings"
	"testing"

	"howett.net/plist"
)

const p15NativeCompleteSupplementHistoricalSchema = "cherri-native-complete-supplement-fixture/1"
const p15NativeCompleteSupplementSchema = "cherri-native-complete-supplement-fixture/2"
const p15NativeCompleteSupplementTriggerInputAuthorityProfile = "cherri-native-supplement-trigger-input/1"
const p15NativeCompleteSupplementSourceSymbolsAuthorityProfile = "cherri-native-supplement-source-symbols/1"
const p15NativeCompleteSupplementVisualSourceMapsAuthorityProfile = "cherri-native-supplement-visual-source-maps/1"
const p15NativeCompleteSupplementNavigationDebugAuthorityProfile = "cherri-native-supplement-navigation-debug/1"
const p15NativeCompleteSupplementAnalysisWarningsAuthorityProfile = "cherri-native-supplement-analysis-warnings/1"
const p15NativeCompleteSupplementTypedFieldsAuthorityProfile = "cherri-native-supplement-typed-fields/1"
const p15NativeCompleteSupplementAuthorityProfile = "cherri-native-supplement-typed-comparisons/1"
const p15NativeCompleteSupplementInputPath = "tests/language-v2/rp26-partial-marker-inputs.json"
const p15NativeCompleteSupplementInputSHA = "daaf59cfe0961598548c8d6f7756cd9adb1f118b0161e029ab337b6c8dbd8433"

// Historical export records retain this literal map and their original schema.
// Current records carry an explicit successor profile, never revised old bytes.
var p15NativeCompleteSupplementHistoricalAuthorities = map[string]string{
	"build_profile.go":                                     "c2fcfa5f7a46eda8a16ce3fe7ea8aa6ced74191b38bdb8019aa9623d53aa60ae",
	"language_emit_adapter.go":                             "3d5b6845843e352322cc3849d751ba3292943c597b436ce25e5dbcd905e2e4b9",
	"p15_binding_defaults_acceptance_test.go":              "284b630f0745d668e24d3a1fe43789116430ffd84ca547ed25e2518d03655c7b",
	"p15_brg15_joined_transport_test.go":                   "9057c6665be907cbedc3de764a3dac1da949c094cce01ddef1489c356510f0f8",
	"p15_call_order_test.go":                               "4dfe0da5d869269c435933f622423a47b74d02c6ff5667f7b40a8211b0d17c06",
	"p15_combined_capture_order_test.go":                   "fe02afec08c09da39d637893829670754840d7d612a8ed02167e89652c362ec6",
	"p15_combined_value_blocks_test.go":                    "a9b66e07efb04d9335eefd52c0b41893fc48bec9c2896bad7a037c5d50f2978b",
	"p15_function_transport_strict_oracle_test.go":         "0ed0e1043897ffc818e1db5d83e77f292cf3fc0cb8c191c75d9fe12ced646e1c",
	"p15_rp26_caller_input_void_test.go":                   "982b9e94e4870fd40b08f378ba3b4a8e48f195259b449d0efe6a391069d9e363",
	"p15_short_circuit_test.go":                            "0ce9802e470d8a1b0e7f116294bfadaf21e2d311374225e2ecc78437e027bbe5",
	"p15_typed_capture_acceptance_test.go":                 "74f1f2bfa24ff273c1a29ad343cdbb8e5e173f7fcb37f76af3b7a28c26322474",
	"tests/language-v2/rp26-partial-marker-inputs.json":    p15NativeCompleteSupplementInputSHA,
	"tests/language-v2/v2-brg14-value-block-return.cherri": "e4f14667ab4b2e03d9133c592d55fbd507b130d21b2c660484a944b12cb48ff0",
	"tests/language-v2/v2-brg15-joined-transport.cherri":   "47d8c52e5e9707ad9421cca1bd8c7b646ee5ebe32d535acd6dd001217985f697",
	"tests/language-v2/v2-rp26-caller-input-void.cherri":   "05468279cb487a100815d5eb0d4068b381a5958c6a19d90c6f8c1a46db41c10e",
	"tests/runtime_poc/CherriBindingCapturePOC.cherri":     "4c649f8d53ed164b73a0324b7941999e5c9e849d28670655fafc13c87cee5558",
}

// Preserve the TriggerOutput-era authority separately from current records.
// Its original source pins never identify the later source-symbols revision.
var p15NativeCompleteSupplementTriggerInputAuthorities = func() map[string]string {
	var current = make(map[string]string, len(p15NativeCompleteSupplementHistoricalAuthorities))
	for path, digest := range p15NativeCompleteSupplementHistoricalAuthorities {
		current[path] = digest
	}
	current["language_emit_adapter.go"] = "4b94b127c5c6544325fa71fa90dc1d154642fdc49882fc41ee9363687bcc5ab7"
	return current
}()

// The reviewed source-symbols change adds a request-owned optional output sink.
// The original scenario programs, graph oracles and event authorities are exact.
// Fresh exports identify these actual compiler files under a distinct profile.
var p15NativeCompleteSupplementSourceSymbolsAuthorities = func() map[string]string {
	var current = make(map[string]string, len(p15NativeCompleteSupplementTriggerInputAuthorities))
	for path, digest := range p15NativeCompleteSupplementTriggerInputAuthorities {
		current[path] = digest
	}
	current["build_profile.go"] = "5c7b65dd3ef50a3be1e3f375eb1858d02d1b12a09f223ef574b97654ee08bf7e"
	current["language_emit_adapter.go"] = "f42cdf1c287bd646575c5852c170f0c5aebe57885e70c9fcfa8246ffa8b48d30"
	return current
}()

// The reviewed nested/function preview maps are opt-in request outputs. Keep the
// source-symbols profile intact; fresh exports bind the actual later compiler
// files without changing the original programs, graph oracles or event sets.
var p15NativeCompleteSupplementVisualSourceMapsAuthorities = func() map[string]string {
	var current = make(map[string]string, len(p15NativeCompleteSupplementSourceSymbolsAuthorities))
	for path, digest := range p15NativeCompleteSupplementSourceSymbolsAuthorities {
		current[path] = digest
	}
	current["build_profile.go"] = "a4d1dc041679d9982b60bc05e27ee2f9bb75a6bee2fcfe3dc7b44db666cdda1c"
	current["language_emit_adapter.go"] = "07e0e167efc2ddebc050b27d5ea328d111301651632eab5da1fbb6271481358d"
	return current
}()

// 7ed6f70f and 001d4283 add opt-in navigation and debugger outputs. The
// scenario inputs and graph checks are unchanged, but these source bytes differ.
var p15NativeCompleteSupplementNavigationDebugAuthorities = func() map[string]string {
	var current = maps.Clone(p15NativeCompleteSupplementVisualSourceMapsAuthorities)
	current["build_profile.go"] = "63b692e481464e5957087ccc38ca02e436c7d1aee8895547a407743eaec298be"
	current["language_emit_adapter.go"] = "433a739e41d252879cb88eb567e280956a0e3b592dedf476a9565b9c634647fc"
	return current
}()

// 489b9074 and 0670ec7b share analysis and report CLI warnings. Keep
// navigation-era records separate from exports made with these sources.
var p15NativeCompleteSupplementAnalysisWarningsAuthorities = func() map[string]string {
	var current = maps.Clone(p15NativeCompleteSupplementNavigationDebugAuthorities)
	current["build_profile.go"] = "0148383e4ef2c330e3f0ca862b421e0bf8f661c172a91f76cc7fb528590e5f4d"
	current["language_emit_adapter.go"] = "27b2e6b69c5e120520edf7a7bb371d973a48f0746d17810d6550a2cff6f6a83e"
	return current
}()

// Keep the old literal-false oracle distinct from the Number-backed List.
var p15NativeCompleteSupplementTypedFieldsAuthorities = func() map[string]string {
	current := maps.Clone(p15NativeCompleteSupplementAnalysisWarningsAuthorities)
	current["p15_typed_capture_acceptance_test.go"] = "631a531908031bdb6d4fa954a2f8199241e8e5cb0c10892c373420fc32b2fef6"
	return current
}()

// Typed dispatcher guards change both graph oracles. The emitter now
// reports the installed filename. Bind all three changes to fresh exports.
var p15NativeCompleteSupplementAuthorities = func() map[string]string {
	current := maps.Clone(p15NativeCompleteSupplementTypedFieldsAuthorities)
	current["language_emit_adapter.go"] = "ad55fcc92d9c4640e546b9d528188cf702e54171b9ba6ed9169efc8052a56e33"
	current["p15_combined_value_blocks_test.go"] = "f961a6f6d46a3595bad951a8637574dc7014c1e3f73b2e2b62ca44e3b6033ba9"
	current["p15_function_transport_strict_oracle_test.go"] = "b52e15d1a82f5a3fe62b9a41743dff874d3a2261edc37e1367e69e88b2a613d7"
	return current
}()

type p15NativeCompleteSupplementCase struct {
	requirement, name, source, filename string
	authority, sourceHelper, oracle     string
	productionTests                     []string
	providers                           []string
	observationMode                     string
	semantics                           map[string]any
	effects                             []string
	verify                              func([]map[string]any) (map[string]int, error)
	faultPoint                          string
	fault                               func(map[string]any)
	inputMatrix                         []byte
}

type p15NativeCompleteSupplementInputTable struct {
	Format int                `json:"format"`
	Scope  string             `json:"scope"`
	Cases  []p15RP26InputCase `json:"cases"`
}

func p15NativeCompleteSupplementSHA(raw []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

func p15NativeCompleteSupplementInputs(raw []byte) (p15NativeCompleteSupplementInputTable, error) {
	var table p15NativeCompleteSupplementInputTable
	if p15NativeCompleteSupplementSHA(raw) != p15NativeCompleteSupplementInputSHA {
		return table, fmt.Errorf("original RP26 input matrix bytes changed")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&table); err != nil {
		return table, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return table, fmt.Errorf("trailing RP26 input matrix data: %v", err)
	}
	names := []string{"empty_dictionary", "marker_only", "magic_only", "wrong_magic", "wrong_marker", "present_empty_magic", "valid_private_markers"}
	if table.Format != 1 || table.Scope == "" || len(table.Cases) != len(names) {
		return table, fmt.Errorf("original RP26 input matrix inventory changed")
	}
	for index, name := range names {
		if table.Cases[index].Name != name || table.Cases[index].Input == nil ||
			table.Cases[index].Dispatch != (name == "valid_private_markers") {
			return table, fmt.Errorf("original RP26 input row changed: %s", name)
		}
	}
	return table, nil
}

// This selector records only identities already accepted by the original
// oracle. It does not infer values or add an alternative graph interpretation.
func p15NativeCompleteSupplementUniquePoint(actions []map[string]any, match func(map[string]any) bool) (int, error) {
	index := -1
	for i, action := range actions {
		if match(action) {
			if index >= 0 {
				return -1, fmt.Errorf("original action point is not unique")
			}
			index = i
		}
	}
	if index < 0 {
		return -1, fmt.Errorf("original action point is absent")
	}
	return index, nil
}

func p15NativeCompleteSupplementRP14(actions []map[string]any) (map[string]int, error) {
	if err := p15RP14CaptureError(actions); err != nil {
		return nil, err
	}
	points := map[string]int{"void_boundary": len(actions) - 1}
	consumer, err := p15NativeCompleteSupplementUniquePoint(actions, func(a map[string]any) bool {
		return a["WFWorkflowActionIdentifier"] == "com.example.p15.typed-capture"
	})
	if err != nil {
		return nil, err
	}
	points["consumer"] = consumer
	for _, field := range p15RP14Fields {
		capture, err := p15NativeCompleteSupplementUniquePoint(actions, func(a map[string]any) bool {
			kind := a["WFWorkflowActionIdentifier"]
			return (kind == "is.workflow.actions.getvariable" || field == "clipboard" && kind == "is.workflow.actions.getclipboard") && p15C01Params(a)["CustomOutputName"] == p15RP14Saved[field]
		})
		if err != nil {
			return nil, err
		}
		points["capture_"+field] = capture
	}
	return points, nil
}

func p15NativeCompleteSupplementBRG10(actions []map[string]any) (map[string]int, error) {
	if err := p15CombinedCaptureOrderError(actions); err != nil {
		return nil, err
	}
	points := map[string]int{}
	selectors := map[string]func(map[string]any) bool{
		"named_call": func(a map[string]any) bool { return a["WFWorkflowActionIdentifier"] == "com.example.c01.order" },
		"effect_B":   func(a map[string]any) bool { return p15C01Params(a)["WFTextActionText"] == "P15_C01_B" },
		"effect_A":   func(a map[string]any) bool { return p15C01Params(a)["WFTextActionText"] == "P15_C01_A" },
		"clipboard_capture": func(a map[string]any) bool {
			return a["WFWorkflowActionIdentifier"] == "is.workflow.actions.getclipboard"
		},
		"variable_capture": func(a map[string]any) bool {
			refs := p15BindingDescriptors(p15C01Params(a)["WFVariable"], "Variable")
			return a["WFWorkflowActionIdentifier"] == "is.workflow.actions.getvariable" && len(refs) == 1 && refs[0]["VariableName"] == "numCaptureSrc"
		},
		"observation": func(a map[string]any) bool {
			text, _, ok := p15BindingTokenText(p15C01Params(a)["WFTextActionText"])
			return ok && strings.HasPrefix(text, "CHERRI_BINDING_CAPTURE_OK\n")
		},
	}
	for name, match := range selectors {
		index, err := p15NativeCompleteSupplementUniquePoint(actions, match)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		points[name] = index
	}
	return points, nil
}

func p15NativeCompleteSupplementCases(t *testing.T) []p15NativeCompleteSupplementCase {
	t.Helper()
	for path, digest := range p15NativeCompleteSupplementAuthorities {
		raw, err := os.ReadFile(path)
		if err != nil || p15NativeCompleteSupplementSHA(raw) != digest {
			t.Fatal("original complete scenario authority changed", path, err)
		}
	}
	originalBinding := p15BindingFixture(t, "CherriBindingCapturePOC")
	if strings.Count(originalBinding, "let result =") != 1 {
		t.Fatal("original joined capture source anchor changed")
	}
	joined := p15C01Custom + strings.Replace(originalBinding, "let result =",
		"c01Native(b:text(\"P15_C01_B\"),a:text(\"P15_C01_A\"))\nlet result =", 1)
	cases := []p15NativeCompleteSupplementCase{
		{
			requirement: "RP14", name: "full-original-scenario", source: p15RP14Source,
			filename: "p15-short-circuit.cherri", authority: "p15_typed_capture_acceptance_test.go",
			sourceHelper: "p15RP14Source", oracle: "p15RP14CaptureError",
			productionTests: []string{"TestP15RP14TypedCaptureUnit", "TestP15RP14TypedCaptureNative"},
			providers:       []string{"com.example.p15.typed-capture"}, observationMode: "original-typed-capture-provider-and-void-result",
			semantics: map[string]any{
				"resultType": "Void",
				"capturedValues": map[string]any{
					"number":    map[string]any{"type": "Number", "value": 0},
					"bool":      map[string]any{"type": "Bool", "value": false},
					"text":      map[string]any{"type": "Text", "value": ""},
					"list":      map[string]any{"type": "List<AnyContent>", "value": []any{0, false, ""}},
					"map":       map[string]any{"type": "Map<Text, AnyContent>", "value": map[string]any{"number": 0, "bool": false, "text": "", "list": []any{}, "map": map[string]any{}}},
					"clipboard": map[string]any{"type": "AnyContent", "value": "rp14_clip_before"},
				},
				"standaloneBoolCarrier": "The original graph uses Number 0/1; the original unit contract proves semantic Bool. Raw Apple classes remain unobserved.",
				"finalClipboard":        "rp14_clip_after",
			},
			effects: []string{"capture each of the six original values once between its two writes", "consume each saved producer after the later write without rereading or coercing it", "execute the unchanged original typed-capture provider and retain the final Void boundary"},
			verify:  p15NativeCompleteSupplementRP14, faultPoint: "consumer",
			fault: func(a map[string]any) {
				p15C01Params(a)["bool"] = map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "Variable", "VariableName": "boolValue"}}
			},
		},
		{
			requirement: "BRG10", name: "joined_capture_order", source: joined,
			filename: "p15-short-circuit.cherri", authority: "p15_combined_capture_order_test.go",
			sourceHelper: "p15CombinedCaptureOrderGraph", oracle: "p15CombinedCaptureOrderError",
			productionTests: []string{"TestBackendRecovery10CaptureOrderUnit", "TestBackendRecovery10CaptureOrderNative"},
			providers:       []string{"com.example.c01.order"}, observationMode: "original-named-provider-order-and-clipboard",
			semantics: map[string]any{
				"resultType": "Void", "namedArgumentOrder": []string{"P15_C01_B", "P15_C01_A"},
				"namedBindings":  map[string]any{"A": "P15_C01_A", "B": "P15_C01_B"},
				"capturedNumber": 1, "capturedClipboard": "clip_initial",
				"expectedClipboard": "CHERRI_BINDING_CAPTURE_OK\nNUM_CAPTURED=1\nNUM_AGAIN=1\nCLIP_CAPTURED=clip_initial\nCLIP_AGAIN=clip_initial",
			},
			effects: []string{"write Number 1, capture once, then write Number 2", "write clip_initial, capture Clipboard once, alias the capture, then write clip_overwritten", "evaluate B then A exactly once before the unchanged named provider call", "consume both original captures twice and write the original terminal clipboard result"},
			verify:  p15NativeCompleteSupplementBRG10, faultPoint: "named_call",
			fault: func(a map[string]any) { p15C01Params(a)["A"] = p15C01Params(a)["B"] },
		},
	}
	valueCases := p15VBCases(t, "BRG14")
	wantValueCases := []string{"joined_values", "main_early_return", "main_bare_return", "both_branches_return", "zero_iteration_return", "child_early_return", "child_bare_return"}
	if len(valueCases) != len(wantValueCases) {
		t.Fatal("original BRG14 case inventory changed")
	}
	for index, original := range valueCases {
		if original.name != wantValueCases[index] {
			t.Fatal("original BRG14 case order changed")
		}
		spec := original
		item := p15NativeCompleteSupplementCase{
			requirement: "BRG14", name: spec.name, source: spec.source,
			filename: "p15-value-block-combined.cherri", authority: "p15_combined_value_blocks_test.go",
			sourceHelper: "p15VBCases", oracle: "p15VBGraph",
			productionTests: []string{"TestBackendRecovery14ValueBlockReturnUnit", "TestBackendRecovery14ValueBlockReturnNative"},
			providers:       []string{}, observationMode: "original-value-blocks-and-frame-exits",
			verify: func(actions []map[string]any) (map[string]int, error) {
				cursor, err := p15VBGraph(actions, spec)
				if err != nil {
					return nil, err
				}
				return cursor.marks, nil
			},
		}
		switch spec.name {
		case "joined_values":
			item.semantics = map[string]any{
				"resultType": "Void", "branch": map[string]any{"type": "Number", "value": 0},
				"requiredMenuSelections": []string{"A", "B"},
				"menuValues":             map[string]any{"A": false, "B": true},
				"zeroIterationResult":    []any{}, "threeIterationResult": []any{"", "", ""}, "forResult": []any{"A", "B"},
				"clipboardExpression": "{branch}|{choice}|{empty}|{values}|{each}", "incidentalTail": "BRG14_UNUSED",
			}
			item.effects = []string{"observe each of the two actual menu selections separately", "preserve the zero, three and two iteration value boundaries", "write the original interpolated clipboard value", "execute the incidental tail without returning it from the original Void program"}
			item.faultPoint = "clipboard"
			item.fault = func(a map[string]any) { p15C01Params(a)["WFInput"] = p15ContainerText("LOST") }
		case "main_early_return":
			item.semantics = map[string]any{"resultType": "Void", "guardValue": false, "continuedText": "MAIN_CONTINUED", "unselectedReturn": "EARLY"}
			item.effects = []string{"the false main guard must continue through the original tail", "the incidental final Text must not escape the Void boundary"}
			item.faultPoint = "continued"
			item.fault = func(a map[string]any) { p15C01Params(a)["WFTextActionText"] = "LOST" }
		case "main_bare_return":
			item.semantics = map[string]any{"resultType": "Void", "incidentalText": "MAIN_NOISE", "bareReturn": true}
			item.effects = []string{"clear the incidental Text before the original bare return", "exit the main frame with no returned value"}
			item.faultPoint = "clear_return"
			item.fault = func(a map[string]any) { a["WFWorkflowActionIdentifier"] = "is.workflow.actions.gettext" }
		case "both_branches_return":
			item.semantics = map[string]any{"resultType": "Text", "value": "THEN", "guardValue": true, "unselectedReturn": "ELSE"}
			item.effects = []string{"the selected original then branch returns THEN", "the alternate branch must not replace the returned value"}
			item.faultPoint = "early_output"
			item.fault = func(a map[string]any) { p15C01Params(a)["WFOutput"] = p15ContainerText("LOST") }
		case "zero_iteration_return":
			item.semantics = map[string]any{"resultType": "Void", "iterations": 0, "unreachedReturn": "UNREACHED"}
			item.effects = []string{"execute no loop body or nested return", "reach the original final Void boundary"}
			item.faultPoint = "loop_start"
			item.fault = func(a map[string]any) { p15C01Params(a)["WFRepeatCount"] = uint64(1) }
		case "child_early_return":
			item.semantics = map[string]any{"resultType": "Void", "childResultType": "Text", "childValue": "CHILD_EARLY", "unselectedChildReturn": "CHILD_NORMAL", "continuedText": "PARENT_CONTINUED"}
			item.effects = []string{"early return exits only the child frame", "the parent continues and ends at its original Void boundary"}
			item.faultPoint = "early_output"
			item.fault = func(a map[string]any) { p15C01Params(a)["WFOutput"] = p15ContainerText("LOST") }
		case "child_bare_return":
			item.semantics = map[string]any{"resultType": "Void", "childResultType": "Void", "childIncidentalText": "CHILD_NOISE", "continuedText": "PARENT_CONTINUED"}
			item.effects = []string{"clear child incidental Text before its bare return", "return only from the child and continue the parent", "retain the parent final Void boundary"}
			item.faultPoint = "continued"
			item.fault = func(a map[string]any) { p15C01Params(a)["WFTextActionText"] = "LOST" }
		}
		cases = append(cases, item)
	}
	inputs, err := os.ReadFile(p15NativeCompleteSupplementInputPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p15NativeCompleteSupplementInputs(inputs); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"value", "bare", "fallthrough"} {
		mode := mode
		resultType := "Void"
		if mode == "value" {
			resultType = "Map<Text, AnyContent>"
		}
		cases = append(cases, p15NativeCompleteSupplementCase{
			requirement: "RP26", name: mode, source: p15RP26Source(t, mode),
			filename: "p15-function-transport.cherri", authority: "p15_rp26_caller_input_void_test.go",
			sourceHelper: "p15RP26Source", oracle: "p15RP26Graph",
			productionTests: []string{"TestP15RP26CallerInputVoidNative", "TestP15RP26PartialMarkerInputBoundaries"},
			providers:       []string{}, observationMode: "original-caller-input-and-terminal-mode", inputMatrix: inputs,
			semantics: map[string]any{
				"mainTerminalMode": mode, "normalEntryResultType": resultType,
				"lookalikeUserValue":    p15RP26Lookalike(),
				"valueModeResultFields": []string{"before", "returned", "between", "after"},
				"callerInputRule":       "system.input and ShortcutInput preserve the exact original caller input before, inside and after nested calls",
				"childBareResultType":   "Void", "childFallthroughResultType": "Void",
				"privateMarkerDispatchCase": "valid_private_markers",
				"privateMarkerScope":        "The seven original inputs fix dispatch selection only; malformed complete-envelope fields and raw Apple classes are not prevalidated.",
			},
			effects: []string{"preserve every exact row of the original seven-input matrix", "dispatch only when both original private marker predicates match", "transport the lookalike user dictionary as ordinary user data", "restore the same caller input across both nested functions and both Void child calls", "clear child incidental values and preserve the selected original main terminal mode"},
			verify: func(actions []map[string]any) (map[string]int, error) {
				cursor, err := p15RP26Graph(actions, mode)
				if err != nil {
					return nil, err
				}
				return cursor.points, nil
			},
			faultPoint: "before",
			fault:      func(a map[string]any) { p15C01Params(a)["WFTextActionText"] = "LOST_CALLER_INPUT" },
		})
	}
	cases = append(cases, p15NativeCompleteSupplementCase{
		requirement: "BRG15", name: "full-original-scenario", source: p15BRG15Source(t),
		filename: "p15-function-transport.cherri", authority: "p15_brg15_joined_transport_test.go",
		sourceHelper: "p15BRG15Source", oracle: "p15BRG15Graph",
		productionTests: []string{"TestBackendRecovery15JoinedTransportUnit", "TestBackendRecovery15JoinedTransportNative", "TestBackendRecovery15LoweringFailurePropagation"},
		providers:       []string{}, observationMode: "original-recursion-default-presence-and-caller-input",
		semantics: map[string]any{
			"resultType": "Map<Text, AnyContent>", "recursiveDepth": 2,
			"parameterModes":       []string{"omitted", "empty", "supplied"},
			"omittedValue":         map[string]any{"kind": "DEFAULT", "rows": []any{false, 0, "", []any{}, map[string]any{}}},
			"emptyValue":           map[string]any{},
			"suppliedValue":        map[string]any{"cherri_functions": "1", "function": "recurse", "arguments": []any{}, "rows": []any{false, 0, "", []any{}, map[string]any{}}, "WFSerializationType": "WFTextTokenAttachment", "Value": false},
			"callerInputRule":      "all route results preserve the original caller and ShortcutInput; before and after observe the same original input",
			"originalResultFields": []string{"omitted", "empty", "supplied", "before", "after"},
		},
		effects: []string{"execute the original depth-two recursion and preserve its Map value across every frame", "select the fallback only for the omitted parameter", "preserve supplied empty Map independently from omission", "retain false, Number zero, empty Text, empty List, empty Map and descriptor-looking user keys", "return to the same caller with before/after input preserved"},
		verify: func(actions []map[string]any) (map[string]int, error) {
			cursor, err := p15BRG15Graph(actions)
			if err != nil {
				return nil, err
			}
			return cursor.points, nil
		},
		faultPoint: "supplied_flag",
		fault:      func(a map[string]any) { p15C01Params(a)["WFDictionaryKey"] = "arg_0" },
	})
	want := []string{
		"RP14/full-original-scenario", "BRG10/joined_capture_order",
		"BRG14/joined_values", "BRG14/main_early_return", "BRG14/main_bare_return", "BRG14/both_branches_return",
		"BRG14/zero_iteration_return", "BRG14/child_early_return", "BRG14/child_bare_return",
		"RP26/value", "RP26/bare", "RP26/fallthrough", "BRG15/full-original-scenario",
	}
	if len(cases) != len(want) {
		t.Fatal("complete original supplement inventory changed")
	}
	for i, item := range cases {
		if item.requirement+"/"+item.name != want[i] || item.source == "" || item.verify == nil || item.fault == nil ||
			item.semantics == nil || len(item.effects) == 0 || len(item.productionTests) == 0 {
			t.Fatal("incomplete or reordered original supplement case", i)
		}
	}
	return cases
}

func p15NativeCompleteSupplementRecord(spec p15NativeCompleteSupplementCase, raw []byte) (map[string]any, error) {
	if (spec.requirement == "RP26") != (len(spec.inputMatrix) != 0) || spec.source == "" || p15NativeCompleteSupplementAuthorities[spec.authority] == "" {
		return nil, fmt.Errorf("original scenario authority or input matrix is missing")
	}
	profile, err := normalizeBuildProfile("")
	if err != nil || profile != BuildProfileDebug {
		return nil, fmt.Errorf("original default build profile changed: %v", err)
	}
	var workflow map[string]any
	if _, err := plist.Unmarshal(raw, &workflow); err != nil {
		return nil, err
	}
	rows, ok := workflow["WFWorkflowActions"].([]any)
	if !ok || len(rows) == 0 {
		return nil, fmt.Errorf("original complete workflow action array is absent")
	}
	actions := make([]map[string]any, len(rows))
	for i, row := range rows {
		action, ok := row.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("invalid original action envelope at %d", i)
		}
		actions[i] = action
	}
	pointIndices, err := spec.verify(actions)
	if err != nil {
		return nil, fmt.Errorf("%s/%s original graph: %w", spec.requirement, spec.name, err)
	}
	points := map[string]any{}
	for name, index := range pointIndices {
		if name == "" || index < 0 || index >= len(actions) {
			return nil, fmt.Errorf("invalid original graph action point %q", name)
		}
		action := actions[index]
		identifier, ok := action["WFWorkflowActionIdentifier"].(string)
		if !ok || identifier == "" {
			return nil, fmt.Errorf("invalid original point identifier %q", name)
		}
		parametersValue, parametersPresent := action["WFWorkflowActionParameters"]
		parameters, valid := parametersValue.(map[string]any)
		if parametersPresent && !valid {
			return nil, fmt.Errorf("invalid original point parameters %q", name)
		}
		uuidValue, uuidPresent := parameters["UUID"]
		uuid := ""
		if uuidPresent {
			uuid, valid = uuidValue.(string)
			if !valid || uuid == "" {
				return nil, fmt.Errorf("invalid original point UUID %q", name)
			}
		}
		points[name] = map[string]any{"index": index, "identifier": identifier, "parametersPresent": parametersPresent, "uuidPresent": uuidPresent, "uuid": uuid}
	}
	name := ""
	nameValue, namePresent := workflow["WFWorkflowName"]
	if namePresent {
		var valid bool
		name, valid = nameValue.(string)
		if !valid {
			return nil, fmt.Errorf("original workflow name is not text")
		}
	}
	source := []byte(spec.source)
	fixture := map[string]any{
		"schema": p15NativeCompleteSupplementSchema, "requirement": spec.requirement, "caseId": spec.name,
		"dialect": "v2", "buildProfile": string(profile),
		"originalProductionTests": spec.productionTests, "originalSourceHelper": spec.sourceHelper, "originalGraphOracle": spec.oracle,
		"sourceAuthorityProfile": p15NativeCompleteSupplementAuthorityProfile,
		"sourceAuthorityPath":    spec.authority, "sourceAuthoritySha256": p15NativeCompleteSupplementAuthorities[spec.authority],
		"sourceAuthorities": p15NativeCompleteSupplementAuthorities, "compileFilename": spec.filename,
		"sourceBase64": base64.StdEncoding.EncodeToString(source), "sourceSha256": p15NativeCompleteSupplementSHA(source), "sourceBytes": len(source),
		"unsignedBase64": base64.StdEncoding.EncodeToString(raw), "unsignedSha256": p15NativeCompleteSupplementSHA(raw), "unsignedBytes": len(raw),
		"actionCount": len(actions), "actionPoints": points, "workflowName": name, "workflowNamePresent": namePresent,
		"requiredOriginalProviders": spec.providers, "observationMode": spec.observationMode,
		"expectedLanguageSemantics": spec.semantics, "requiredEffects": spec.effects,
		"nativeExecuted": false, "rawNativeTypesObserved": false, "rawNativeValuesObserved": false, "formalAcceptanceGranted": false,
	}
	if len(spec.inputMatrix) != 0 {
		table, err := p15NativeCompleteSupplementInputs(spec.inputMatrix)
		if err != nil {
			return nil, err
		}
		fixture["inputMatrixPath"] = p15NativeCompleteSupplementInputPath
		fixture["inputMatrixSha256"] = p15NativeCompleteSupplementInputSHA
		fixture["inputMatrixBytes"] = len(spec.inputMatrix)
		fixture["inputMatrixBase64"] = base64.StdEncoding.EncodeToString(spec.inputMatrix)
		fixture["inputMatrixScope"] = table.Scope
		fixture["inputCases"] = table.Cases
	}
	return fixture, nil
}

func TestP15NativeCompleteSupplementFixtureExport(t *testing.T) {
	for _, spec := range p15NativeCompleteSupplementCases(t) {
		t.Run(spec.requirement+"/"+spec.name, func(t *testing.T) {
			raw, err := CompileSourceToPlist(spec.filename, spec.source)
			if err != nil {
				t.Fatal(err)
			}
			fixture, err := p15NativeCompleteSupplementRecord(spec, raw)
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(fixture)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("P15_NATIVE_COMPLETE_SUPPLEMENT_FIXTURE sha256=%s bytes=%d base64=%s",
				p15NativeCompleteSupplementSHA(encoded), len(encoded), base64.StdEncoding.EncodeToString(encoded))
		})
	}
}

// These controls exercise actual production compilations and the exact exported
// graph boundary. They never supply successful Apple observations or replay the
// original producers under new acceptance labels.
func TestP15NativeCompleteSupplementExportGuards(t *testing.T) {
	for _, spec := range p15NativeCompleteSupplementCases(t) {
		t.Run(spec.requirement+"/"+spec.name, func(t *testing.T) {
			raw, err := CompileSourceToPlist(spec.filename, spec.source)
			if err != nil {
				t.Fatal(err)
			}
			fixture, err := p15NativeCompleteSupplementRecord(spec, raw)
			if err != nil {
				t.Fatal(err)
			}
			source, err := base64.StdEncoding.DecodeString(fixture["sourceBase64"].(string))
			if err != nil || string(source) != spec.source || p15NativeCompleteSupplementSHA(source) != fixture["sourceSha256"] {
				t.Fatal("export source bytes differ", err)
			}
			unsigned, err := base64.StdEncoding.DecodeString(fixture["unsignedBase64"].(string))
			if err != nil || !bytes.Equal(unsigned, raw) || p15NativeCompleteSupplementSHA(unsigned) != fixture["unsignedSha256"] {
				t.Fatal("export unsigned bytes differ", err)
			}
			if fixture["schema"] != p15NativeCompleteSupplementSchema ||
				fixture["sourceAuthorityProfile"] != p15NativeCompleteSupplementAuthorityProfile ||
				!reflect.DeepEqual(fixture["sourceAuthorities"], p15NativeCompleteSupplementAuthorities) {
				t.Fatal("current export lost its exact source authority profile")
			}
			for _, key := range []string{"nativeExecuted", "rawNativeTypesObserved", "rawNativeValuesObserved", "formalAcceptanceGranted"} {
				if value, present := fixture[key]; !present || value != false {
					t.Fatal("structural exporter claimed native authority", key)
				}
			}
			if !reflect.DeepEqual(fixture["requiredOriginalProviders"], spec.providers) ||
				!reflect.DeepEqual(fixture["expectedLanguageSemantics"], spec.semantics) || !reflect.DeepEqual(fixture["requiredEffects"], spec.effects) {
				t.Fatal("original provider or observation contract changed")
			}
			if len(spec.inputMatrix) != 0 {
				inputRaw, err := base64.StdEncoding.DecodeString(fixture["inputMatrixBase64"].(string))
				if err != nil || !bytes.Equal(inputRaw, spec.inputMatrix) {
					t.Fatal("RP26 original input matrix was substituted", err)
				}
				table, err := p15NativeCompleteSupplementInputs(inputRaw)
				if err != nil || !reflect.DeepEqual(fixture["inputCases"], table.Cases) {
					t.Fatal("RP26 input rows differ", err)
				}
			}
			var broken map[string]any
			if _, err = plist.Unmarshal(raw, &broken); err != nil {
				t.Fatal(err)
			}
			point, ok := fixture["actionPoints"].(map[string]any)[spec.faultPoint].(map[string]any)
			if !ok {
				t.Fatal("causal graph control has no original action point", spec.faultPoint)
			}
			index := point["index"].(int)
			row := broken["WFWorkflowActions"].([]any)[index].(map[string]any)
			before, err := json.Marshal(row)
			if err != nil {
				t.Fatal(err)
			}
			spec.fault(row)
			after, err := json.Marshal(row)
			if err != nil || bytes.Equal(before, after) {
				t.Fatal("causal corruption missed its original target", err)
			}
			bad, err := plist.Marshal(broken, plist.XMLFormat)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := p15NativeCompleteSupplementRecord(spec, bad); err == nil {
				t.Fatal("export accepted corrupted original graph", spec.faultPoint)
			}
			again, err := p15NativeCompleteSupplementRecord(spec, raw)
			if err != nil || !reflect.DeepEqual(again, fixture) {
				t.Fatal("causal control changed the original export", err)
			}
		})
	}
	t.Run("original_input_matrix_bytes", func(t *testing.T) {
		raw, err := os.ReadFile(p15NativeCompleteSupplementInputPath)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p15NativeCompleteSupplementInputs(raw); err != nil {
			t.Fatal(err)
		}
		for name, bad := range map[string][]byte{
			"renamed_row":        []byte(strings.Replace(string(raw), "\"name\": \"marker_only\"", "\"name\": \"removed\"", 1)),
			"changed_dispatch":   []byte(strings.Replace(string(raw), "\"dispatch\": false", "\"dispatch\": true", 1)),
			"changed_value_type": []byte(strings.Replace(string(raw), "\"_cherri_caller_input\": \"USER\"", "\"_cherri_caller_input\": false", 1)),
		} {
			t.Run(name, func(t *testing.T) {
				if bytes.Equal(raw, bad) {
					t.Fatal("input corruption missed original bytes")
				}
				if _, err := p15NativeCompleteSupplementInputs(bad); err == nil {
					t.Fatal("accepted substituted original input matrix")
				}
			})
		}
	})
}
