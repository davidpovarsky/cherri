package main

import (
	"fmt"
	"reflect"
	"testing"

	"howett.net/plist"
)

// Compile the authored programs through the existing real compiler helper.
// Legacy standard actions require their original public includes.
func p15ContentActions(src string, legacy bool) ([]ShortcutAction, error) {
	if legacy {
		src = "#include 'actions/sharing'\n#include 'actions/text'\n#include 'actions/contacts'\n" + src
	}
	return p15C03Actions(src, legacy)
}

func p15ContentPrefix(legacy bool) string {
	if legacy {
		return "const first = text(\"ONE\")\nconst second = text(\"TWO\")\n"
	}
	return "let first=text(\"ONE\")\nlet second=text(\"TWO\")\n"
}

func p15ContentTemplate(legacy bool) string {
	if legacy {
		return "\"שלום😀{first}|{second}\""
	}
	return "f\"שלום😀{first}|{second}\""
}

// Check every action, both original producer identities, UTF-16 ranges and the
// exact new Text-to-consumer edge. An inline WFInput is never an alternative.
func p15ContentGraphError(actions []ShortcutAction, legacy bool, identifier, key string) error {
	var want = 4
	if !legacy {
		want++
	}
	if len(actions) != want {
		return fmt.Errorf("expected %d complete actions, got %d", want, len(actions))
	}
	for index, literal := range []string{"ONE", "TWO"} {
		if actions[index].WFWorkflowActionIdentifier != "is.workflow.actions.gettext" ||
			actions[index].WFWorkflowActionParameters["WFTextActionText"] != literal {
			return fmt.Errorf("authored producer %d changed", index)
		}
	}
	var carrier = actions[2]
	if carrier.WFWorkflowActionIdentifier != "is.workflow.actions.gettext" {
		return fmt.Errorf("content input has no Text producer")
	}
	var token = debugParamMap(carrier.WFWorkflowActionParameters["WFTextActionText"])
	var body = debugParamMap(token["Value"])
	var ranges = debugParamMap(body["attachmentsByRange"])
	if token["WFSerializationType"] != "WFTextTokenString" ||
		body["string"] != "שלום😀\uFFFC|\uFFFC" || len(ranges) != 2 {
		return fmt.Errorf("literal, placeholders or attachment cardinality changed")
	}
	for index, position := range []string{"{6, 1}", "{8, 1}"} {
		var reference = debugParamMap(ranges[position])
		if reference["Type"] != "ActionOutput" ||
			reference["OutputUUID"] != actions[index].WFWorkflowActionParameters["UUID"] {
			return fmt.Errorf("UTF-16 range %s lost original producer", position)
		}
	}
	var consumer = actions[3]
	var input = debugParamMap(consumer.WFWorkflowActionParameters[key])
	var reference = debugParamMap(input["Value"])
	var uuid = carrier.WFWorkflowActionParameters["UUID"]
	if consumer.WFWorkflowActionIdentifier != identifier ||
		input["WFSerializationType"] != "WFTextTokenAttachment" ||
		uuid == nil || reference["Type"] != "ActionOutput" ||
		reference["OutputUUID"] != uuid ||
		reference["OutputName"] != carrier.WFWorkflowActionParameters["CustomOutputName"] {
		return fmt.Errorf("content input lost the exact materialized output")
	}
	if !legacy {
		if err := debugMainVoidBoundaryError(actions); err != nil {
			return err
		}
	}
	return p15LegacyInlineReferenceOracle(actions)
}

func TestP15ContentInputInterpolation(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		for _, kind := range []string{"clipboard", "detect_text", "custom_token", "custom_key"} {
			t.Run(fmt.Sprintf("legacy=%t/%s", legacy, kind), func(t *testing.T) {
				var value = p15ContentTemplate(legacy)
				var declaration, call, identifier string
				var key = "WFInput"
				switch kind {
				case "clipboard":
					call, identifier = "setClipboard("+value+")", "is.workflow.actions.setclipboard"
				case "detect_text":
					call, identifier = "getText("+value+")", "is.workflow.actions.detect.text"
				default:
					identifier = "com.example.p15.content"
					if kind == "custom_key" {
						key = "Content"
					}
					if legacy {
						declaration = "action 'com.example.p15.content' p15Content(variable value: '" + key + "')\n"
					} else {
						declaration = "action p15Content(value:AnyContent)->Void {\nidentifier: \"com.example.p15.content\"\nprimary: \"value\"\nbindings: {value: {key: \"" + key + "\", codec: \"token\"}}\n}\n"
					}
					call = "p15Content(" + value + ")"
				}
				var actions, err = p15ContentActions(declaration+p15ContentPrefix(legacy)+call, legacy)
				if err != nil {
					t.Fatal(err)
				}
				if err := p15ContentGraphError(actions, legacy, identifier, key); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
	for _, tc := range []struct{ name, declaration, call, identifier string }{
		{"clipboard_named", "", "setClipboard(value: " + p15ContentTemplate(false) + ")", "is.workflow.actions.setclipboard"},
		{"detect_named", "", "getText(input: " + p15ContentTemplate(false) + ")", "is.workflow.actions.detect.text"},
		{"custom_named", p15TokenDeclaration, "p15Token(value: " + p15ContentTemplate(false) + ")", "is.workflow.actions.detect.text"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var actions, err = p15ContentActions(tc.declaration+p15ContentPrefix(false)+tc.call, false)
			if err != nil {
				t.Fatal(err)
			}
			if err := p15ContentGraphError(actions, false, tc.identifier, "WFInput"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestP15ContentInputScalarsAndReferences(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		for _, value := range []string{"\"literal\"", "\"\"", "0", "2.5", "false", "true"} {
			t.Run(fmt.Sprintf("legacy=%t/%s", legacy, value), func(t *testing.T) {
				var actions, err = p15ContentActions("setClipboard("+value+")", legacy)
				if err != nil {
					t.Fatal(err)
				}
				var want = 2
				if !legacy {
					want++
				}
				if len(actions) != want {
					t.Fatalf("scalar needs one producer and one consumer: %d", len(actions))
				}
				var producer = "is.workflow.actions.number"
				if value[0] == '"' {
					producer = "is.workflow.actions.gettext"
				}
				var reference = p15OutputReference(actions[1].WFWorkflowActionParameters["WFInput"])
				if actions[0].WFWorkflowActionIdentifier != producer ||
					reference["Type"] != "ActionOutput" ||
					reference["OutputUUID"] != actions[0].WFWorkflowActionParameters["UUID"] {
					t.Fatal("scalar type or exact producer edge changed")
				}
				var payload = actions[0].WFWorkflowActionParameters["WFNumberActionNumber"]
				switch value {
				case "\"literal\"", "\"\"":
					payload = actions[0].WFWorkflowActionParameters["WFTextActionText"]
					if text, okay := payload.(string); !okay || text != value[1:len(value)-1] {
						t.Fatalf("literal text bytes changed: %#v", payload)
					}
				case "false", "true":
					var expected = float64(0)
					if value == "true" {
						expected = 1
					}
					if legacy {
						if payload != fmt.Sprint(expected) {
							t.Fatalf("Legacy Boolean Number payload changed: %#v", payload)
						}
					} else if payload != expected {
						t.Fatalf("Boolean Number payload changed: %#v", payload)
					}
				case "0":
					if payload == nil || fmt.Sprint(payload) != "0" {
						t.Fatalf("zero Number payload changed: %#v", payload)
					}
					switch reflect.TypeOf(payload).Kind() {
					case reflect.Int64, reflect.Uint64, reflect.Float64:
					default:
						t.Fatalf("zero changed its native scalar kind: %T", payload)
					}
				case "2.5":
					if payload != float64(2.5) {
						t.Fatalf("fraction Number payload changed: %#v", payload)
					}
				}
			})
		}
		t.Run(fmt.Sprintf("legacy=%t/reference", legacy), func(t *testing.T) {
			var actions, err = p15ContentActions(p15ContentPrefix(legacy)+"setClipboard(first)", legacy)
			if err != nil {
				t.Fatal(err)
			}
			var want = 3
			if !legacy {
				want++
			}
			if len(actions) != want ||
				p15OutputReference(actions[2].WFWorkflowActionParameters["WFInput"])["OutputUUID"] != actions[0].WFWorkflowActionParameters["UUID"] {
				t.Fatal("existing reference was changed or materialized again")
			}
		})
	}
}

func TestP15ContentInputTextContracts(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		for _, callable := range []string{"text", "getPhoneNumbers"} {
			t.Run(fmt.Sprintf("legacy=%t/%s", legacy, callable), func(t *testing.T) {
				var actions, err = p15ContentActions(p15ContentPrefix(legacy)+callable+"("+p15ContentTemplate(legacy)+")", legacy)
				if err != nil {
					t.Fatal(err)
				}
				var want, key = 3, "WFInput"
				if !legacy {
					want++
				}
				if callable == "text" {
					key = "WFTextActionText"
				}
				if len(actions) != want ||
					debugParamMap(actions[2].WFWorkflowActionParameters[key])["WFSerializationType"] != "WFTextTokenString" {
					t.Fatal("text-accepting contract changed")
				}
			})
		}
	}
	for _, codec := range []string{"text", "textToken"} {
		t.Run("custom/"+codec, func(t *testing.T) {
			var declaration = "action p15Text(value:Text)->Void {\nidentifier: \"com.example.p15.text\"\nbindings: {value: {key: \"WFInput\", codec: \"" + codec + "\"}}\n}\n"
			var actions, err = p15ContentActions(declaration+p15ContentPrefix(false)+"p15Text("+p15ContentTemplate(false)+")", false)
			if err != nil {
				t.Fatal(err)
			}
			if len(actions) != 4 ||
				debugParamMap(actions[2].WFWorkflowActionParameters["WFInput"])["WFSerializationType"] != "WFTextTokenString" {
				t.Fatal("explicit text codec gained a materializer")
			}
		})
	}
}

func TestP15ContentInputLiteralBytesAndProperties(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			var literal = "\"JSON {unbound} שלום😀\""
			if legacy {
				literal = "'JSON {unbound} שלום😀'"
			}
			var actions, err = p15ContentActions("setClipboard("+literal+")", legacy)
			if err != nil {
				t.Fatal(err)
			}
			if actions[0].WFWorkflowActionIdentifier != "is.workflow.actions.gettext" ||
				actions[0].WFWorkflowActionParameters["WFTextActionText"] != "JSON {unbound} שלום😀" {
				t.Fatal("literal braces or UTF-8 bytes were reparsed")
			}
			var value = "f\"😀{first.text}\""
			if legacy {
				value = "\"😀{first.text}\""
			}
			actions, err = p15ContentActions(p15ContentPrefix(legacy)+"setClipboard("+value+")", legacy)
			if err != nil {
				t.Fatal(err)
			}
			var body = debugParamMap(debugParamMap(actions[2].WFWorkflowActionParameters["WFTextActionText"])["Value"])
			var reference = debugParamMap(debugParamMap(body["attachmentsByRange"])["{2, 1}"])
			var aggrandizements = p15C03Array(reference["Aggrandizements"])
			if body["string"] != "😀\uFFFC" ||
				reference["OutputUUID"] != actions[0].WFWorkflowActionParameters["UUID"] ||
				len(aggrandizements) != 1 ||
				debugParamMap(aggrandizements[0])["Type"] != "WFCoercionVariableAggrandizement" ||
				debugParamMap(aggrandizements[0])["CoercionItemClass"] != "WFStringContentItem" {
				t.Fatalf("property/coercion or UTF-16 identity was lost: %#v", reference)
			}
		})
	}
}

func TestP15ContentInputNativeImportAndRelease(t *testing.T) {
	var raw = map[string]any{"WFWorkflowActions": []any{
		map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.setclipboard", "WFWorkflowActionParameters": map[string]any{
			"WFInput": map[string]any{"WFSerializationType": "WFTextTokenString", "Value": map[string]any{
				"string": "opaque \uFFFC", "attachmentsByRange": map[string]any{"{7, 1}": map[string]any{"Type": "ExtensionInput"}},
			}},
		}},
	}}
	p15NativeImportRoundTrip(t, "content-input-explicit-native", raw, plist.XMLFormat, plist.BinaryFormat)
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprintf("legacy=%t/release", legacy), func(t *testing.T) {
			var trace = "debugTrace(f\"removed {ShortcutInput}\")"
			if legacy {
				trace = "debugTrace(\"removed {ShortcutInput}\")"
			}
			var got, err = compileBuildProfileFixture(t, "text(\"KEPT\")\n"+trace, legacy, BuildProfileRelease)
			if err != nil {
				t.Fatal(err)
			}
			var want, wantErr = compileBuildProfileFixture(t, "text(\"KEPT\")", legacy, BuildProfileRelease)
			if wantErr != nil {
				t.Fatal(wantErr)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatal("elided diagnostics emitted a content-input helper")
			}
		})
	}
}

func TestP15ContentInputGraphRejectsCorruption(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		var original, err = p15ContentActions(p15ContentPrefix(legacy)+"setClipboard("+p15ContentTemplate(legacy)+")", legacy)
		if err != nil {
			t.Fatal(err)
		}
		if err := p15ContentGraphError(original, legacy, "is.workflow.actions.setclipboard", "WFInput"); err != nil {
			t.Fatal(err)
		}
		for _, fault := range []string{"inline_input", "missing_producer", "wrong_edge", "wrong_range", "missing_attachment"} {
			t.Run(fmt.Sprintf("legacy=%t/%s", legacy, fault), func(t *testing.T) {
				var broken = p15C03Clone(t, original)
				switch fault {
				case "inline_input":
					broken[3].WFWorkflowActionParameters["WFInput"] = broken[2].WFWorkflowActionParameters["WFTextActionText"]
				case "missing_producer":
					broken = append(broken[:2], broken[3:]...)
				case "wrong_edge":
					debugParamMap(debugParamMap(broken[3].WFWorkflowActionParameters["WFInput"])["Value"])["OutputUUID"] = broken[0].WFWorkflowActionParameters["UUID"]
				case "wrong_range", "missing_attachment":
					var body = debugParamMap(debugParamMap(broken[2].WFWorkflowActionParameters["WFTextActionText"])["Value"])
					var ranges = debugParamMap(body["attachmentsByRange"])
					if fault == "wrong_range" {
						ranges["{5, 1}"] = ranges["{6, 1}"]
					}
					delete(ranges, "{6, 1}")
				}
				if p15ContentGraphError(broken, legacy, "is.workflow.actions.setclipboard", "WFInput") == nil {
					t.Fatal("native content-input corruption was accepted")
				}
			})
		}
	}
}

func TestP15ContentInputWrittenOrder(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			var source = "action p15Pair(first:AnyContent,second:AnyContent)->Void {\nidentifier: \"com.example.p15.pair\"\nbindings: {first: {key: \"WFInput\",codec: \"token\"},second: {key: \"Second\",codec: \"token\"}}\n}\n" +
				"var snapshot=\"BEFORE\"\np15Pair(f\"{snapshot}\", if true { snapshot=\"AFTER\"\nyield \"TAIL\" } else { yield \"SKIPPED\" })\n"
			if legacy {
				source = "action 'com.example.p15.pair' p15Pair(variable first: 'WFInput', variable second: 'Second')\n" +
					"@snapshot = \"BEFORE\"\np15Pair(\"{@snapshot}\", measure(\"later\") {\n@snapshot = \"AFTER\"\ntext(\"TAIL\")\n})\n"
			}
			var actions, err = p15ContentActions(source, legacy)
			if err != nil {
				t.Fatal(err)
			}
			var capture, mutation, consumer = -1, -1, -1
			var stores = 0
			for index, action := range actions {
				var params = action.WFWorkflowActionParameters
				if action.WFWorkflowActionIdentifier == "is.workflow.actions.gettext" {
					var body = debugParamMap(debugParamMap(params["WFTextActionText"])["Value"])
					var reference = debugParamMap(debugParamMap(body["attachmentsByRange"])["{0, 1}"])
					if body["string"] == "\uFFFC" && reference["Type"] == "Variable" && reference["VariableName"] == "snapshot" {
						if capture >= 0 {
							t.Fatal("first argument was evaluated twice")
						}
						capture = index
					}
				}
				if action.WFWorkflowActionIdentifier == "is.workflow.actions.setvariable" && params["WFVariableName"] == "snapshot" {
					stores++
					if stores == 2 {
						mutation = index
					}
				}
				if action.WFWorkflowActionIdentifier == "com.example.p15.pair" {
					consumer = index
				}
			}
			if capture < 0 || mutation <= capture || consumer <= mutation || stores != 2 {
				t.Fatalf("input capture/effect order changed: capture=%d mutation=%d consumer=%d stores=%d", capture, mutation, consumer, stores)
			}
			if p15OutputReference(actions[consumer].WFWorkflowActionParameters["WFInput"])["OutputUUID"] != actions[capture].WFWorkflowActionParameters["UUID"] {
				t.Fatal("consumer did not use the pre-mutation text")
			}
			if err := p15LegacyInlineReferenceOracle(actions); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestP15ContentInputCustomMetadataIdentity(t *testing.T) {
	// A source-local variable declaration may target an identifier whose
	// canonical callable accepts literal text. Its own declaration still owns
	// the token contract; an identifier-only metadata lookup would be wrong.
	var source = "action 'detect.phonenumber' p15PhoneContent(variable input: 'WFInput')\n" +
		p15ContentPrefix(true) + "p15PhoneContent(" + p15ContentTemplate(true) + ")"
	var actions, err = p15ContentActions(source, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := p15ContentGraphError(actions, true, "is.workflow.actions.detect.phonenumber", "WFInput"); err != nil {
		t.Fatal(err)
	}
}

// A tokenString-only field accepts composed text, while its plain scalar still
// needs the existing native value producer. These complete graphs also retain
// the original setter modes and the literal/data distinction.
func TestP15ContentInputAcceptedForms(t *testing.T) {
	for _, action := range []string{"editEvent", "editReminder"} {
		for _, tc := range []struct {
			name, source, producer string
			value                  any
			composed               bool
		}{
			{"literal_remove", "\"Remove\"", "gettext", "Remove", false},
			{"literal_empty", "\"\"", "gettext", "", false},
			{"literal_braces", "\"JSON {unbound} שלום😀\"", "gettext", "JSON {unbound} שלום😀", false},
			{"literal_fstring", "f\"Remove\"", "gettext", "Remove", false},
			{"empty_fstring", "f\"\"", "gettext", "", false},
			{"composed", "f\"שלום😀{data}\"", "", nil, true},
		} {
			for _, mode := range []string{"Set", "Remove"} {
				t.Run(action+"/"+tc.name+"/"+mode, func(t *testing.T) {
					source := "let target = \"PUBLIC_SYNTHETIC_TARGET\"\nlet data = \"DATA\"\n" +
						action + "(target, detail: \"URL\", newValue: " + tc.source + ", mode: \"" + mode + "\")\n"
					actions := p15CompiledActions(t, source)
					g := &p15FunctionGraph{actual: actions, groups: map[string]bool{}}
					target := g.value("gettext", map[string]any{"WFTextActionText": "PUBLIC_SYNTHETIC_TARGET"})
					data := g.value("gettext", map[string]any{"WFTextActionText": "DATA"})
					value := tc.value
					if tc.composed {
						value = map[string]any{"WFSerializationType": "WFTextTokenString", "Value": map[string]any{
							"string":             "שלום😀\ufffc",
							"attachmentsByRange": map[string]any{"{6, 1}": map[string]any{"Type": "ActionOutput", "OutputUUID": data}},
						}}
					} else if action == "editEvent" {
						value = p15FunctionEdge(g.value(tc.producer, map[string]any{"WFTextActionText": tc.value}))
					}
					kind, key := "setters.calendarevents", "WFCalendarEventContentItemURL"
					if action == "editReminder" {
						kind, key = "setters.reminders", "WFReminderContentItemURL"
					}
					params := map[string]any{"WFInput": p15FunctionEdge(target), "WFContentItemPropertyName": "URL", "Mode": mode}
					if mode == "Remove" {
						key = "RemoveSpecifiedValue"
					} else {
						params["ValueLabel"] = true
					}
					params[key] = value
					g.emit(kind, params)
					g.emit("nothing", nil)
					if err := g.compare(); err != nil {
						t.Fatal(err)
					}
				})
			}
		}
	}
}

// The existing Legacy raw-key declaration permits an empty wire key. Such an
// argument is outside automatic encoding, but an authored nested action must
// still execute once at its original argument position.
func TestP15ContentInputAutomaticEncodingBoundary(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, argument string
		literals               []string
		run                    bool
	}{
		{"literal", "", "\"UNWIRED\"", nil, false},
		{"raw_literal", "", "'UNWIRED'", nil, false},
		{"number", "", "7", nil, false},
		{"interpolated", p15ContentPrefix(true), p15ContentTemplate(true), []string{"ONE", "TWO"}, false},
		{"nested_effect", "", "run(\"P15_UNWIRED_ONCE\")", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "action 'is.workflow.actions.p15.nowire' p15NoWire(variable unused: '', text kept: 'Keep') {\"Marker\": \"BUILDER_LITERAL\"}\n" +
				tc.prefix + "p15NoWire(" + tc.argument + ", \"WIRED\")\n"
			actions, err := p15ContentActions(source, true)
			if err != nil {
				t.Fatal(err)
			}
			rows := make([]map[string]any, len(actions))
			for i, action := range actions {
				rows[i] = map[string]any{"WFWorkflowActionIdentifier": action.WFWorkflowActionIdentifier}
				if len(action.WFWorkflowActionParameters) != 0 {
					rows[i]["WFWorkflowActionParameters"] = action.WFWorkflowActionParameters
				}
			}
			g := &p15FunctionGraph{actual: rows, groups: map[string]bool{}}
			for _, literal := range tc.literals {
				g.value("gettext", map[string]any{"WFTextActionText": literal})
			}
			if tc.run {
				if len(actions) == 0 {
					t.Fatal("unwired argument lost its authored effect")
				}
				workflow := debugParamMap(actions[0].WFWorkflowActionParameters["WFWorkflow"])
				id, okay := workflow["workflowIdentifier"].(string)
				if !okay || id == "" {
					t.Fatal("authored Run Shortcut lost its native workflow identity")
				}
				g.value("runworkflow", map[string]any{
					"WFWorkflowName": "P15_UNWIRED_ONCE",
					"WFWorkflow": map[string]any{
						"workflowIdentifier": id, "isSelf": false, "workflowName": "P15_UNWIRED_ONCE",
					},
				})
			}
			g.emit("p15.nowire", map[string]any{"Keep": "WIRED", "Marker": "BUILDER_LITERAL"})
			if err := g.compare(); err != nil {
				t.Fatal(err)
			}
			if err := p15LegacyInlineReferenceOracle(actions); err != nil {
				t.Fatal(err)
			}
		})
	}
}
