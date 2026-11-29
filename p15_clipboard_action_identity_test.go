package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/types"
	"github.com/electrikmilk/cherri/internal/shortcutcompare"
	"github.com/google/uuid"
	"howett.net/plist"
)

func p15ClipboardRoot(t *testing.T, source string, legacy bool, profile BuildProfile) map[string]any {
	t.Helper()
	if legacy {
		source = "#include 'actions/sharing'\n" + source
	}
	return p15ClipboardSourceRoot(t, source, legacy, profile)
}

// Imported programs already carry their own required includes. Compile their
// exact source instead of adding the ordinary clipboard fixture prelude.
func p15ClipboardSourceRoot(t *testing.T, source string, legacy bool, profile BuildProfile) map[string]any {
	t.Helper()
	var root map[string]any
	var err error
	if legacy {
		root, err = compileLegacySourceToRawMapInMemoryWithProfile(source, profile)
	} else {
		var raw []byte
		raw, err = CompileSourceToPlistWithOptions("P15ClipboardIdentity.cherri", source, CompileOptions{BuildProfile: profile})
		if err == nil {
			root, err = decodeShortcutRawMap(raw)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func p15ClipboardRows(t *testing.T, root map[string]any) []map[string]any {
	t.Helper()
	raw, okay := root["WFWorkflowActions"].([]any)
	if !okay {
		t.Fatal("compiled actions missing")
	}
	rows := make([]map[string]any, len(raw))
	for index, action := range raw {
		rows[index], okay = action.(map[string]any)
		if !okay {
			t.Fatalf("action %d is not a native dictionary", index)
		}
	}
	return rows
}

// This supplements the complete existing graph comparison, which deliberately
// alpha-renames UUID metadata. Here a missing, invalid or colliding identity is
// itself the defect; it cannot disappear through that normalization.
func p15ClipboardIdentityError(actions []map[string]any, want int) error {
	identities := map[uuid.UUID]int{}
	found := 0
	for index, action := range actions {
		params := p15C01Params(action)
		raw, present := params["UUID"]
		if action["WFWorkflowActionIdentifier"] == generatedClipboardIdentifier {
			found++
			id, okay := raw.(string)
			parsed, err := uuid.Parse(id)
			if !present || !okay || len(id) != 36 || err != nil || parsed == uuid.Nil || parsed.Variant() != uuid.RFC4122 {
				return fmt.Errorf("clipboard %d lacks a proper native UUID", index)
			}
		}
		if id, okay := raw.(string); okay {
			parsed, err := uuid.Parse(id)
			if err == nil {
				if previous, duplicate := identities[parsed]; duplicate {
					return fmt.Errorf("actions %d and %d share a native identity", previous, index)
				}
				identities[parsed] = index
			}
		}
	}
	if found != want {
		return fmt.Errorf("clipboard action count %d, want %d", found, want)
	}
	return nil
}

func p15ClipboardDeclaration(legacy bool, identifier, name string) string {
	if legacy {
		return "action '" + identifier + "' " + name + "(variable value: 'WFInput')\n"
	}
	return "action " + name + "(value:AnyContent)->AnyContent {\nidentifier: \"" + identifier +
		"\"\nprimary: \"value\"\nbindings: {value: {key: \"WFInput\", codec: \"token\"}}\n}\n"
}

func TestP15ClipboardGeneratedIdentityGraphs(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			for _, custom := range []bool{false, true} {
				for _, scenario := range []string{"statements", "bound", "effect"} {
					t.Run(fmt.Sprintf("legacy=%t/%s/custom=%t/%s", legacy, profile, custom, scenario), func(t *testing.T) {
						call, prefix := "setClipboard", ""
						if custom {
							call = "p15IdentityClipboard"
							prefix = p15ClipboardDeclaration(legacy, generatedClipboardIdentifier, call)
						}
						declaration := "let"
						if legacy {
							declaration = "const"
						}
						var source string
						switch scenario {
						case "statements":
							source = call + "(ShortcutInput)\n" + call + "(ShortcutInput)\ntext(\"tail\")\n"
						case "bound":
							source = declaration + " copied = " + call + "(ShortcutInput)\ngetVariable(copied)\n"
						case "effect":
							source = call + "(run(\"P15_IDENTITY_ONCE\"))\n"
						}
						actions := p15ClipboardRows(t, p15ClipboardRoot(t, prefix+source, legacy, profile))
						wantActions := 2
						if scenario == "statements" {
							wantActions = 3
						}
						if !legacy {
							wantActions++
						}
						if len(actions) != wantActions {
							t.Fatalf("authored effect/action count changed: %d, want %d", len(actions), wantActions)
						}
						g := &p15FunctionGraph{actual: actions, groups: map[string]bool{}}
						input := p15FunctionAttachment(map[string]any{"Type": "ExtensionInput"})
						count := 1
						switch scenario {
						case "statements":
							count = 2
							g.value("setclipboard", map[string]any{"WFInput": input})
							g.value("setclipboard", map[string]any{"WFInput": input})
							g.emit("gettext", map[string]any{"WFTextActionText": "tail"})
							if _, added := p15C01Params(actions[2])["UUID"]; added {
								t.Fatal("identity policy spread to an unobserved statement action")
							}
						case "bound":
							id := g.value("setclipboard", map[string]any{"WFInput": input})
							g.emit("getvariable", map[string]any{"WFVariable": p15FunctionEdge(id)})
							if p15C01Params(actions[0])["CustomOutputName"] != "copied" {
								t.Fatal("existing named binding changed")
							}
						case "effect":
							if len(actions) == 0 {
								t.Fatal("argument effect was lost")
							}
							workflow := debugParamMap(p15C01Params(actions[0])["WFWorkflow"])
							workflowID, okay := workflow["workflowIdentifier"].(string)
							if !okay || workflowID == "" {
								t.Fatal("Run Shortcut identity missing")
							}
							result := g.value("runworkflow", map[string]any{
								"WFWorkflowName": "P15_IDENTITY_ONCE",
								"WFWorkflow": map[string]any{
									"workflowIdentifier": workflowID, "isSelf": false, "workflowName": "P15_IDENTITY_ONCE",
								},
							})
							g.value("setclipboard", map[string]any{"WFInput": p15FunctionEdge(result)})
						}
						if !legacy {
							g.emit("nothing", nil)
						}
						if err := g.compare(); err != nil {
							t.Fatal(err)
						}
						if err := p15ClipboardIdentityError(actions, count); err != nil {
							t.Fatal(err)
						}
					})
				}
			}
			t.Run(fmt.Sprintf("legacy=%t/%s/other_custom", legacy, profile), func(t *testing.T) {
				identifier := "com.example.p15.identity-control"
				source := p15ClipboardDeclaration(legacy, identifier, "p15Other") + "p15Other(ShortcutInput)\n"
				actions := p15ClipboardRows(t, p15ClipboardRoot(t, source, legacy, profile))
				want := []any{map[string]any{
					"WFWorkflowActionIdentifier": identifier,
					"WFWorkflowActionParameters": map[string]any{"WFInput": p15FunctionAttachment(map[string]any{"Type": "ExtensionInput"})},
				}}
				if !legacy {
					want = append(want, map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"})
				}
				if !plistValuesStrictlyEqual(p15NormalizedNativeActions(t, want), p15ClipboardRootActions(actions)) {
					t.Fatal("unrelated source-declared action changed")
				}
			})
		}
	}
	action, okay := schema.DefaultRegistry().LookupAction("setClipboard")
	if !okay || action.OutputTypeName != "Unknown" || !reflect.DeepEqual(action.OutputType, types.Unknown) {
		t.Fatal("native identity was turned into an unproven language return type")
	}
}

func p15ClipboardRootActions(actions []map[string]any) []any {
	result := make([]any, len(actions))
	for index, action := range actions {
		result[index] = action
	}
	return result
}

func TestP15ClipboardGeneratedIdentityDebugReuse(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(fmt.Sprintf("legacy=%t/%s", legacy, profile), func(t *testing.T) {
				actions := p15ClipboardRows(t, p15ClipboardRoot(t, "setClipboard(ShortcutInput)\ndebugLog()\n", legacy, profile))
				g := &p15FunctionGraph{actual: actions, groups: map[string]bool{}}
				id := g.value("setclipboard", map[string]any{"WFInput": p15FunctionAttachment(map[string]any{"Type": "ExtensionInput"})})
				if profile == BuildProfileDebug {
					g.emit("appendvariable", map[string]any{"WFVariableName": debugLogVariableName, "WFInput": p15FunctionEdge(id)})
				}
				if !legacy {
					g.emit("nothing", nil)
				}
				if err := g.compare(); err != nil {
					t.Fatal(err)
				}
				if err := p15ClipboardIdentityError(actions, 1); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestP15ClipboardGeneratedIdentityNodeIDs(t *testing.T) {
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		t.Run(string(profile), func(t *testing.T) {
			previous := backendEmitHook
			defer func() { backendEmitHook = previous }()
			var calls []backend.ResolvedCall
			backendEmitHook = func(call backend.ResolvedCall) error {
				if call.AppleIdentifier == generatedClipboardIdentifier {
					calls = append(calls, call)
				}
				return nil
			}
			actions := p15ClipboardRows(t, p15ClipboardRoot(t, "setClipboard(ShortcutInput)\nlet copied=setClipboard(ShortcutInput)\ngetVariable(copied)", false, profile))
			if len(calls) != 2 || len(actions) != 4 {
				t.Fatal("ordinary compiler calls or main boundary changed")
			}
			if calls[0].OutputUUID != "" || calls[0].OutputName != "" ||
				calls[1].OutputUUID != calls[1].NodeID || calls[1].OutputName != "copied" {
				t.Fatal("statement metadata changed the language result binding")
			}
			for index, call := range calls {
				if p15C01Params(actions[index])["UUID"] != call.NodeID {
					t.Fatal("canonical emission did not retain the exact frontend UUID")
				}
			}
			if err := p15ClipboardIdentityError(actions, 2); err != nil {
				t.Fatal(err)
			}
		})
	}
	const explicit = "a12bC345-678d-4e90-A123-456789abcDEF"
	for _, tc := range []struct {
		name, nodeID string
		collision    bool
		bound        bool
	}{
		{"proper_native_node", explicit, false, false},
		{"missing_node_uses_shared_allocator", "", false, false},
		{"arbitrary_ir_label", "node-17", false, false},
		{"nil_uuid", uuid.Nil.String(), false, false},
		{"wrong_variant", "a12bc345-678d-4e90-0123-456789abcdef", false, false},
		{"noncanonical_uuid_spelling", "urn:uuid:" + explicit, false, false},
		{"prior_identity_collision", strings.ToLower(explicit), true, false},
		{"existing_binding", "node-unused-because-bound", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := NewCanonicalBackendSession()
			defer session.Close()
			params := map[string]any{"WFInput": p15FunctionAttachment(map[string]any{"Type": "ExtensionInput"})}
			if tc.bound {
				params["UUID"] = explicit
			}
			before := deepClonePlistMap(params)
			if tc.collision {
				if err := session.EmitExactRawAction("is.workflow.actions.gettext", map[string]any{"UUID": explicit, "WFTextActionText": "prior"}, true); err != nil {
					t.Fatal(err)
				}
			}
			oldCount := len(session.shortcut.WFWorkflowActions)
			err := session.EmitSourceDeclaredAction(generatedClipboardIdentifier, params, tc.nodeID, "", "", "")
			accept := tc.name == "proper_native_node" || tc.name == "missing_node_uses_shared_allocator" || tc.bound
			if accept {
				if err != nil || len(session.shortcut.WFWorkflowActions) != oldCount+1 {
					t.Fatalf("valid generated action rejected or duplicated: %v", err)
				}
				got := session.shortcut.WFWorkflowActions[oldCount].WFWorkflowActionParameters
				id, _ := got["UUID"].(string)
				if tc.nodeID == explicit || tc.bound {
					if id != explicit {
						t.Fatal("explicit UUID spelling changed")
					}
				} else if parsed, parseErr := uuid.Parse(id); parseErr != nil || parsed.Version() != 4 {
					t.Fatal("missing node did not use the existing random UUID allocator")
				}
				actualInput := deepClonePlistMap(got)
				delete(actualInput, "UUID")
				want := deepClonePlistMap(before)
				delete(want, "UUID")
				if !plistValuesStrictlyEqual(canonicalizePlistValue(want), canonicalizePlistValue(actualInput)) {
					t.Fatal("identity completion changed native input")
				}
			} else if err == nil || !strings.Contains(err.Error(), "E_GENERATED_ACTION_IDENTITY") || len(session.shortcut.WFWorkflowActions) != oldCount {
				t.Fatalf("invalid/colliding node emitted an action: %v", err)
			}
			if !reflect.DeepEqual(params, before) {
				t.Fatal("source-declaration emission mutated its caller's parameter map")
			}
		})
	}
}

func TestP15ClipboardGeneratedIdentityDerivedReplay(t *testing.T) {
	t.Cleanup(resetCompilerStateFully)
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			declaration := "let"
			prefix := ""
			if legacy {
				declaration, prefix = "const", "#include 'actions/sharing'\n"
			}
			source := prefix + p15ClipboardDeclaration(legacy, generatedClipboardIdentifier, "p15IdentityClipboard") +
				declaration + " first=text(\"IDENTITY_REPLAY\")\nsetClipboard(first)\np15IdentityClipboard(first)\ngetVariable(first)\n"
			first := compileDerivedUUID(t, source, "ClipboardIdentityReplay", true, legacy)
			second := compileDerivedUUID(t, source, "ClipboardIdentityReplay", true, legacy)
			spacedSource := strings.Replace(source, " first=text(", " first = text(", 1)
			spaced := compileDerivedUUID(t, spacedSource, "ClipboardIdentityReplay", true, legacy)
			if result := shortcutcompare.CompareDocumentsStrict(first, spaced); !result.Equal {
				t.Fatalf("assignment spacing changed the native graph: %+v", result.Differences)
			}
			if !reflect.DeepEqual(first, second) {
				t.Fatal("derived identities are not exactly repeatable")
			}
			ids, _ := derivedUUIDGraph(t, first)
			for id := range ids {
				parsed, err := uuid.Parse(id)
				if err != nil || parsed.Version() != 5 {
					t.Fatal("generated identity bypassed the existing derived allocator")
				}
			}
			if err := p15ClipboardIdentityError(p15ClipboardRows(t, first), 2); err != nil {
				t.Fatal(err)
			}
			random := compileDerivedUUID(t, source, "ClipboardIdentityReplay", false, legacy)
			randomIDs, _ := derivedUUIDGraph(t, random)
			for id := range randomIDs {
				parsed, err := uuid.Parse(id)
				if err != nil || parsed.Version() != 4 {
					t.Fatal("random compilation inherited derived UUID mode")
				}
			}
			if result := shortcutcompare.CompareDocumentsStrict(first, random); !result.Equal {
				t.Fatalf("identity mode changed the graph: %+v", result.Differences)
			}
			other := compileDerivedUUID(t, source, "ClipboardOtherWorkflow", true, legacy)
			otherIDs, _ := derivedUUIDGraph(t, other)
			for id := range ids {
				if _, duplicate := otherIDs[id]; duplicate {
					t.Fatal("different workflows shared a generated identity")
				}
			}
		})
	}
}

func TestP15ClipboardGeneratedIdentityNativeExact(t *testing.T) {
	const explicit = "a12bC345-678d-4e90-A123-456789abcDEF"
	for _, variant := range []string{"absent_parameters", "empty_parameters", "input_without_uuid", "input_with_uuid", "input_empty_uuid"} {
		envelope := map[string]any{"WFWorkflowActionIdentifier": generatedClipboardIdentifier}
		if variant != "absent_parameters" {
			params := map[string]any{}
			if strings.HasPrefix(variant, "input_") {
				params["WFInput"] = p15FunctionAttachment(map[string]any{"Type": "ExtensionInput"})
			}
			if variant == "input_with_uuid" {
				params["UUID"] = explicit
			} else if variant == "input_empty_uuid" {
				params["UUID"] = ""
			}
			envelope["WFWorkflowActionParameters"] = params
		}
		for _, legacy := range []bool{true, false} {
			for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
				t.Run(fmt.Sprintf("%s/legacy=%t/%s", variant, legacy, profile), func(t *testing.T) {
					var rawSource string
					params, present := envelope["WFWorkflowActionParameters"]
					if legacy {
						rawSource = "rawAction(\"" + generatedClipboardIdentifier + "\""
					} else {
						rawSource = "native.action(\"" + generatedClipboardIdentifier + "\""
					}
					if present {
						nativeParams, ok := params.(map[string]any)
						if !ok {
							t.Fatalf("fixture parameters have type %T, want map[string]any", params)
						}
						literal, err := encodePlistValueToLiteral(nativeParams)
						if err != nil {
							t.Fatal(err)
						}
						if legacy {
							rawSource += ", rawPlist(" + formatCherriDoubleQuotedString(literal) + ")"
						} else {
							rawSource += ", parameters: native.plist(" + formatCherriDoubleQuotedString(literal) + ")"
						}
					}
					rawSource += ")\n"
					envelopeLiteral, err := encodePlistValueToLiteral(envelope)
					if err != nil {
						t.Fatal(err)
					}
					quotedEnvelope := formatCherriDoubleQuotedString(envelopeLiteral)
					exactEnvelopeSource := "native.action(\"" + generatedClipboardIdentifier + "\", envelope: native.plist(" + quotedEnvelope + "))\n"
					if legacy {
						exactEnvelopeSource = "rawAction(\"" + generatedClipboardIdentifier + "\", nil, rawPlist(" + quotedEnvelope + "))\n"
					}
					for _, fixture := range []struct{ name, source string }{
						{"raw_parameters", rawSource},
						{"decoded_record", p15EnvelopeCall(t, envelope, legacy) + "\n"},
						{"exact_envelope", exactEnvelopeSource},
					} {
						actual := p15ClipboardRoot(t, fixture.source, legacy, profile)
						want := []any{envelope}
						if !legacy {
							want = append(want, map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"})
						}
						want = p15NormalizedNativeActions(t, want)
						if !plistValuesStrictlyEqual(want, actual["WFWorkflowActions"]) {
							t.Fatalf("%s action changed: %s", fixture.name, firstPlistDiffPath(want, actual["WFWorkflowActions"], "actions"))
						}
					}
					root := baseTestHeader()
					root["WFWorkflowActions"] = []any{envelope}
					document, err := DecodeNativeShortcutDocument(buildNativePlistBytes(t, root, plist.XMLFormat))
					if err != nil {
						t.Fatal(err)
					}
					var source string
					if legacy {
						source, err = RenderLosslessLegacySourceFromDocument(document)
					} else {
						source, err = RenderLosslessV2SourceFromDocument(document)
					}
					if err != nil {
						t.Fatal(err)
					}
					var captured []any
					previous := PreOverlayCaptureHook
					func() {
						defer func() { PreOverlayCaptureHook = previous }()
						PreOverlayCaptureHook = func(_ string, actions []any) { captured = deepClonePlistSlice(actions) }
						actual := p15ClipboardSourceRoot(t, source, legacy, profile)
						if err := p15NativePreservationError(document.RawRoot, actual); err != nil {
							t.Fatal(err)
						}
					}()
					if !plistValuesStrictlyEqual(document.RawRoot["WFWorkflowActions"], captured) {
						t.Fatal("exact imported action changed before metadata restoration")
					}
					plan, err := PlanHybridImport(document)
					if err != nil {
						t.Fatal(err)
					}
					if legacy {
						source, err = RenderHybridLegacySource(document, plan)
					} else {
						source, err = RenderHybridV2Source(document, plan)
					}
					if err != nil {
						t.Fatal(err)
					}
					actual := p15ClipboardSourceRoot(t, source, legacy, profile)
					if err := p15NativePreservationError(document.RawRoot, actual); err != nil {
						t.Fatal(err)
					}
					changed := deepClonePlistMap(document.RawRoot)
					row := changed["WFWorkflowActions"].([]any)[0].(map[string]any)
					changedParams, _ := row["WFWorkflowActionParameters"].(map[string]any)
					if changedParams == nil {
						changedParams = map[string]any{}
						row["WFWorkflowActionParameters"] = changedParams
					}
					changedParams["UUID"] = "af4cadce-0b9d-412b-9de8-e8a6d738746e"
					if p15NativePreservationError(document.RawRoot, changed) == nil {
						t.Fatal("strict native preservation accepted a new or changed UUID")
					}
					presenceChanged := deepClonePlistMap(document.RawRoot)
					presenceRow := presenceChanged["WFWorkflowActions"].([]any)[0].(map[string]any)
					if present {
						delete(presenceRow, "WFWorkflowActionParameters")
					} else {
						presenceRow["WFWorkflowActionParameters"] = map[string]any{}
					}
					if p15NativePreservationError(document.RawRoot, presenceChanged) == nil {
						t.Fatal("strict native preservation accepted changed parameter presence")
					}
				})
			}
		}
	}
}

func p15ClipboardFN04Error(actions []map[string]any, kind string) error {
	if err := p15ClipboardIdentityError(actions, 1); err != nil {
		return err
	}
	if kind == "without_functions" {
		return p15NativeCallerPlainGraph(actions)
	}
	_, err := p15CallerInputGraphForWorkflow(actions, kind == "nested_true", "P15ClipboardIdentity")
	return err
}

func TestP15ClipboardGeneratedIdentityFN04Graphs(t *testing.T) {
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		for _, kind := range []string{"without_functions", "nested_false", "nested_true"} {
			t.Run(string(profile)+"/"+kind, func(t *testing.T) {
				source := p15NativeCallerPlainSource()
				if kind != "without_functions" {
					source = p15CallerInputSource(kind == "nested_true")
				}
				actions := p15ClipboardRows(t, p15ClipboardRoot(t, source, false, profile))
				if err := p15ClipboardFN04Error(actions, kind); err != nil {
					t.Fatal(err)
				}
				consumer := -1
				for index, action := range actions {
					if action["WFWorkflowActionIdentifier"] == generatedClipboardIdentifier {
						consumer = index
					}
				}
				if consumer < 1 {
					t.Fatal("original clipboard/Text boundary missing")
				}
				for _, fault := range []string{"missing_identity", "wrong_identity_type", "ir_label", "nil_uuid", "duplicate_identity", "duplicate_identity_case", "changed_input", "bypass_text", "retarget_input", "extra_action", "lost_action"} {
					t.Run(fault, func(t *testing.T) {
						bad := p15C01Clone(t, actions)
						params := p15C01Params(bad[consumer])
						producerID := p15C01Params(bad[consumer-1])["UUID"].(string)
						switch fault {
						case "missing_identity":
							delete(params, "UUID")
						case "wrong_identity_type":
							params["UUID"] = int64(0)
						case "ir_label":
							params["UUID"] = "source-node-clipboard"
						case "nil_uuid":
							params["UUID"] = uuid.Nil.String()
						case "duplicate_identity":
							params["UUID"] = producerID
						case "duplicate_identity_case":
							params["UUID"] = strings.ToUpper(producerID)
						case "changed_input":
							params["WFInput"] = p15FunctionText("CHANGED_ORIGINAL_VALUE")
						case "bypass_text":
							params["WFInput"] = p15C01Params(bad[consumer-1])["WFTextActionText"]
						case "retarget_input":
							params["WFInput"] = p15FunctionEdge(params["UUID"].(string))
						case "extra_action":
							bad = append(bad, map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"})
						case "lost_action":
							bad = append(bad[:consumer-1], bad[consumer:]...)
						}
						if p15ClipboardFN04Error(bad, kind) == nil {
							t.Fatal("identity/semantic corruption accepted: " + fault)
						}
					})
				}
			})
		}
	}
}
