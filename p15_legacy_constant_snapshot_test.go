package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/shortcutcompare"
)

type p15AssignmentSnapshotBinding struct {
	name, kind, target string
	aggrandizements    []any
}

type p15AssignmentSnapshotCase struct {
	name, source, control string
	actions               int
	bindings              []p15AssignmentSnapshotBinding
}

func p15AssignmentSnapshotCases() []p15AssignmentSnapshotCase {
	number := []any{map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFNumberContentItem"}}
	text := []any{map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFStringContentItem"}}
	property := []any{map[string]any{"Type": "WFDictionaryValueVariableAggrandizement", "DictionaryKey": "value"}}
	coerceProperty := []any{
		map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFDictionaryContentItem"},
		map[string]any{"Type": "WFDictionaryValueVariableAggrandizement", "DictionaryKey": "value"},
	}
	return []p15AssignmentSnapshotCase{
		{
			"constant", "const original = text(\"P15_SNAPSHOT\")\nconst snapshot = original\ngetVariable(snapshot)\n",
			"const original = text(\"P15_SNAPSHOT\")\nconst snapshot = getVariable(original)\ngetVariable(snapshot)\n", 3,
			[]p15AssignmentSnapshotBinding{{"snapshot", "ActionOutput", "original", nil}},
		},
		{
			"transitive_coercion", "const original = text(\"12\")\nconst first = original\nconst second = first.number\nconst third = second.text\ngetVariable(third)\n",
			"const original = text(\"12\")\nconst first = getVariable(original)\nconst second = getVariable(first.number)\nconst third = getVariable(second.text)\ngetVariable(third)\n", 5,
			[]p15AssignmentSnapshotBinding{{"first", "ActionOutput", "original", nil}, {"second", "ActionOutput", "first", number}, {"third", "ActionOutput", "second", text}},
		},
		{
			"property_then_coercion", "const original = {\"value\":\"12\"}\nconst first = original['value']\nconst second = first.number\ngetVariable(second)\n",
			"const original = {\"value\":\"12\"}\nconst first = getVariable(original['value'])\nconst second = getVariable(first.number)\ngetVariable(second)\n", 4,
			[]p15AssignmentSnapshotBinding{{"first", "ActionOutput", "original", property}, {"second", "ActionOutput", "first", number}},
		},
		{
			"coercion_then_property", "const original = {\"value\":\"12\"}\nconst snapshot = original.dictionary['value']\ngetVariable(snapshot)\n",
			"const original = {\"value\":\"12\"}\nconst snapshot = getVariable(original.dictionary['value'])\ngetVariable(snapshot)\n", 3,
			[]p15AssignmentSnapshotBinding{{"snapshot", "ActionOutput", "original", coerceProperty}},
		},
		{
			"mutable_before_later_write", "@subject = \"BEFORE\"\nconst snapshot = @subject\n@subject = \"AFTER\"\ngetVariable(snapshot)\n",
			"@subject = \"BEFORE\"\nconst snapshot = getVariable(@subject)\n@subject = \"AFTER\"\ngetVariable(snapshot)\n", 6,
			[]p15AssignmentSnapshotBinding{{"snapshot", "Variable", "subject", nil}},
		},
		{
			"immutable_list_reference", "const original = list(\"A\", \"B\")\nconst snapshot = original\ngetVariable(snapshot)\n",
			"const original = list(\"A\", \"B\")\nconst snapshot = getVariable(original)\ngetVariable(snapshot)\n", 3,
			[]p15AssignmentSnapshotBinding{{"snapshot", "ActionOutput", "original", nil}},
		},
		{
			"mutable_list_before_append", "const original = list(\"A\", \"B\")\n@items = original\nconst snapshot = @items\n@items += \"C\"\ngetVariable(snapshot)\n",
			"const original = list(\"A\", \"B\")\n@items = original\nconst snapshot = getVariable(@items)\n@items += \"C\"\ngetVariable(snapshot)\n", 6,
			[]p15AssignmentSnapshotBinding{{"snapshot", "Variable", "items", nil}},
		},
		{
			"global_at_declaration", "const snapshot = CurrentDate\ntext(\"LATER_EFFECT\")\ngetVariable(snapshot)\n",
			"const snapshot = getVariable(CurrentDate)\ntext(\"LATER_EFFECT\")\ngetVariable(snapshot)\n", 3,
			[]p15AssignmentSnapshotBinding{{"snapshot", "CurrentDate", "", nil}},
		},
	}
}

// Verify every native producer edge before any alpha-renaming. This deliberately
// rejects the former dangling alias UUID even when comparing a document to itself.
func p15AssignmentReferenceGraphError(root map[string]any) error {
	actions, ok := root["WFWorkflowActions"].([]any)
	if !ok {
		return fmt.Errorf("assignment graph has no action array")
	}
	producers := map[string]int{}
	for index, raw := range actions {
		action, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("assignment action %d is not a dictionary", index)
		}
		parameters, _ := action["WFWorkflowActionParameters"].(map[string]any)
		if value, present := parameters["UUID"]; present {
			id, ok := value.(string)
			if !ok || id == "" {
				return fmt.Errorf("assignment producer %d has no identity", index)
			}
			if _, duplicate := producers[id]; duplicate {
				return fmt.Errorf("assignment graph has a duplicate producer")
			}
			producers[id] = index
		}
	}
	var visit func(any, int) error
	visit = func(value any, at int) error {
		switch node := value.(type) {
		case map[string]any:
			idValue, hasID := node["OutputUUID"]
			if node["Type"] == "ActionOutput" || hasID {
				id, ok := idValue.(string)
				producer, found := producers[id]
				if node["Type"] != "ActionOutput" || !ok || !found || producer >= at {
					return fmt.Errorf("assignment action %d has a missing, forward or mistyped producer reference", at)
				}
			}
			for _, child := range node {
				if err := visit(child, at); err != nil {
					return err
				}
			}
		case []any:
			for _, child := range node {
				if err := visit(child, at); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for index, raw := range actions {
		if err := visit(raw, index); err != nil {
			return err
		}
	}
	return nil
}

func p15AssignmentNamedAction(root map[string]any, name string) (map[string]any, int, error) {
	var found map[string]any
	position := -1
	for index, raw := range root["WFWorkflowActions"].([]any) {
		action := raw.(map[string]any)
		parameters, _ := action["WFWorkflowActionParameters"].(map[string]any)
		if parameters["CustomOutputName"] == name {
			if found != nil {
				return nil, -1, fmt.Errorf("duplicate assignment binding %q", name)
			}
			found, position = action, index
		}
	}
	if found == nil {
		return nil, -1, fmt.Errorf("missing assignment binding %q", name)
	}
	return found, position, nil
}

func p15AssignmentSnapshotGraphError(actual, control map[string]any, tc p15AssignmentSnapshotCase) error {
	for _, root := range []map[string]any{actual, control} {
		if err := p15AssignmentReferenceGraphError(root); err != nil {
			return err
		}
		if len(root["WFWorkflowActions"].([]any)) != tc.actions {
			return fmt.Errorf("snapshot lost or repeated an action")
		}
	}
	if comparison := shortcutcompare.CompareDocumentsStrict(control, actual); !comparison.Equal {
		return fmt.Errorf("snapshot changed complete native dataflow: %+v", comparison.Differences)
	}
	for _, binding := range tc.bindings {
		action, at, err := p15AssignmentNamedAction(actual, binding.name)
		if err != nil {
			return err
		}
		parameters := p15C01Params(action)
		value := map[string]any{"Type": binding.kind}
		switch binding.kind {
		case "ActionOutput":
			producer, producerAt, err := p15AssignmentNamedAction(actual, binding.target)
			if err != nil || producerAt >= at {
				return fmt.Errorf("snapshot has no earlier source producer: %v", err)
			}
			value["OutputUUID"] = p15C01Params(producer)["UUID"]
			value["OutputName"] = binding.target
		case "Variable":
			value["VariableName"] = binding.target
		case "CurrentDate":
		default:
			return fmt.Errorf("unmodeled snapshot input kind")
		}
		if binding.aggrandizements != nil {
			value["Aggrandizements"] = binding.aggrandizements
		}
		expected := map[string]any{
			"WFWorkflowActionIdentifier": "is.workflow.actions.getvariable",
			"WFWorkflowActionParameters": map[string]any{
				"CustomOutputName": binding.name,
				"UUID":             parameters["UUID"],
				"WFVariable":       map[string]any{"Value": value, "WFSerializationType": "WFTextTokenAttachment"},
			},
		}
		if !plistValuesStrictlyEqual(expected, action) {
			return fmt.Errorf("snapshot %q lost its exact source, type, property or coercion order", binding.name)
		}
	}
	return nil
}

type p15AssignmentClipboardCase struct {
	name, suffix    string
	aggrandizements []any
}

func p15AssignmentClipboardCases() []p15AssignmentClipboardCase {
	return []p15AssignmentClipboardCase{
		{"plain", "", nil},
		{"number", ".number", []any{
			map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFNumberContentItem"},
		}},
		{"property_then_coercion", "['Name'].text", []any{
			map[string]any{"Type": "WFPropertyVariableAggrandizement", "PropertyName": "Name"},
			map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFStringContentItem"},
		}},
		{"coercion_then_property", ".dictionary['value']", []any{
			map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFDictionaryContentItem"},
			map[string]any{"Type": "WFDictionaryValueVariableAggrandizement", "DictionaryKey": "value"},
		}},
	}
}

func p15AssignmentClipboardSource(tc p15AssignmentClipboardCase) string {
	return "#include 'actions/sharing'\nconst snapshot = Clipboard" + tc.suffix +
		"\nconst after = text(\"AFTER\")\nsetClipboard(after)\ngetVariable(snapshot)\n"
}

// Model the whole native sequence, including the later write. A Clipboard
// capture is a parameterless Get Clipboard producer, never Get Variable with
// a Clipboard attachment. Transformations consume that exact captured UUID.
func p15AssignmentClipboardGraphError(root map[string]any, tc p15AssignmentClipboardCase) error {
	if err := p15AssignmentReferenceGraphError(root); err != nil {
		return err
	}
	actions := root["WFWorkflowActions"].([]any)
	withTransform := len(tc.aggrandizements) != 0
	offset := 0
	if withTransform {
		offset = 1
	}
	if len(actions) != 4+offset {
		return fmt.Errorf("clipboard capture lost or repeated a read, transform, write or consumer")
	}
	parameters := func(at int) map[string]any { return p15C01Params(actions[at].(map[string]any)) }
	identity := func(at int) (string, error) {
		id, okay := parameters(at)["UUID"].(string)
		if !okay || id == "" {
			return "", fmt.Errorf("clipboard sequence action %d lacks its producer identity", at)
		}
		return id, nil
	}
	readID, err := identity(0)
	if err != nil {
		return err
	}
	snapshotID, err := identity(offset)
	if err != nil {
		return err
	}
	textID, err := identity(1 + offset)
	if err != nil {
		return err
	}
	writeID, err := identity(2 + offset)
	if err != nil {
		return err
	}
	row := func(identifier string, parameters map[string]any) any {
		return map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions." + identifier, "WFWorkflowActionParameters": parameters}
	}
	attachment := func(value map[string]any) any {
		return map[string]any{"Value": value, "WFSerializationType": "WFTextTokenAttachment"}
	}
	readParameters := map[string]any{"UUID": readID}
	if !withTransform {
		readParameters["CustomOutputName"] = "snapshot"
	}
	expected := []any{row("getclipboard", readParameters)}
	if withTransform {
		expected = append(expected, row("getvariable", map[string]any{
			"UUID": snapshotID, "CustomOutputName": "snapshot",
			"WFVariable": attachment(map[string]any{
				"Type": "ActionOutput", "OutputUUID": readID, "Aggrandizements": tc.aggrandizements,
			}),
		}))
	}
	expected = append(expected,
		row("gettext", map[string]any{"UUID": textID, "CustomOutputName": "after", "WFTextActionText": "AFTER"}),
		row("setclipboard", map[string]any{"UUID": writeID, "WFInput": attachment(map[string]any{
			"Type": "ActionOutput", "OutputUUID": textID, "OutputName": "after",
		})}),
		row("getvariable", map[string]any{"WFVariable": attachment(map[string]any{
			"Type": "ActionOutput", "OutputUUID": snapshotID, "OutputName": "snapshot",
		})}),
	)
	if !reflect.DeepEqual(expected, actions) {
		return fmt.Errorf("clipboard capture changed the exact carrier, transformations, once-only ordering or captured consumer")
	}
	return nil
}

func p15AssignmentClipboardSnapshots(t *testing.T) {
	t.Helper()
	for _, tc := range p15AssignmentClipboardCases() {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run("clipboard/"+tc.name+"/"+string(profile), func(t *testing.T) {
				source := p15AssignmentClipboardSource(tc)
				actual, err := compileLegacySourceToRawMapInMemoryWithProfile(source, profile)
				if err != nil {
					t.Fatal(err)
				}
				if err := p15AssignmentClipboardGraphError(actual, tc); err != nil {
					t.Fatal(err)
				}
				if tc.suffix == "" {
					control, err := compileLegacySourceToRawMapInMemoryWithProfile(
						strings.Replace(source, "const snapshot = Clipboard\n", "const snapshot = getClipboard()\n", 1), profile)
					if err != nil {
						t.Fatal(err)
					}
					if err := p15AssignmentClipboardGraphError(control, tc); err != nil {
						t.Fatal(err)
					}
					if compared := shortcutcompare.CompareDocumentsStrict(control, actual); !compared.Equal {
						t.Fatalf("bare Clipboard binding differs from the native getClipboard control: %+v", compared.Differences)
					}
				}
				if _, err := compileLegacySourceToRawMapInMemoryWithProfile("text(\"UNRELATED_CLIPBOARD_COMPILE\")\n", profile); err != nil {
					t.Fatal(err)
				}
				replayed, err := compileLegacySourceToRawMapInMemoryWithProfile(source, profile)
				if err != nil {
					t.Fatal(err)
				}
				if err := p15AssignmentClipboardGraphError(replayed, tc); err != nil {
					t.Fatal(err)
				}
				if compared := shortcutcompare.CompareDocumentsStrict(actual, replayed); !compared.Equal {
					t.Fatalf("clipboard snapshot leaked state across compilation: %+v", compared.Differences)
				}
			})
		}
	}
}

func p15AssignmentClipboardOracleFaults(t *testing.T) {
	t.Helper()
	tc := p15AssignmentClipboardCases()[3]
	faults := []string{"native_getvariable_clipboard", "duplicate_read", "read_after_write", "missing_read_uuid",
		"missing_aggrandizements", "reversed_aggrandizements", "wrong_property", "wrong_coercion",
		"retargeted_transform", "retargeted_consumer", "changed_later_payload"}
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		actual, err := compileLegacySourceToRawMapInMemoryWithProfile(p15AssignmentClipboardSource(tc), profile)
		if err != nil {
			t.Fatal(err)
		}
		if err := p15AssignmentClipboardGraphError(actual, tc); err != nil {
			t.Fatal(err)
		}
		for _, fault := range faults {
			t.Run("clipboard/"+string(profile)+"/"+fault, func(t *testing.T) {
				changed := deepClonePlistMap(actual)
				actions := changed["WFWorkflowActions"].([]any)
				first := p15C01Params(actions[0].(map[string]any))
				transform := debugParamMap(debugParamMap(p15C01Params(actions[1].(map[string]any))["WFVariable"])["Value"])
				switch fault {
				case "native_getvariable_clipboard":
					actions[0].(map[string]any)["WFWorkflowActionIdentifier"] = "is.workflow.actions.getvariable"
					first["WFVariable"] = map[string]any{"Value": map[string]any{"Type": "Clipboard"}, "WFSerializationType": "WFTextTokenAttachment"}
				case "duplicate_read":
					extra := deepClonePlistMap(actions[0].(map[string]any))
					p15C01Params(extra)["UUID"] = "7479c230-1f36-41ed-bf6b-03a9d4195ce5"
					changed["WFWorkflowActions"] = append(actions, extra)
				case "read_after_write":
					actions[0], actions[3] = actions[3], actions[0]
				case "missing_read_uuid":
					delete(first, "UUID")
				case "missing_aggrandizements":
					delete(transform, "Aggrandizements")
				case "reversed_aggrandizements":
					aggrandizements := transform["Aggrandizements"].([]any)
					aggrandizements[0], aggrandizements[1] = aggrandizements[1], aggrandizements[0]
				case "wrong_property":
					transform["Aggrandizements"].([]any)[1].(map[string]any)["DictionaryKey"] = "OTHER"
				case "wrong_coercion":
					transform["Aggrandizements"].([]any)[0].(map[string]any)["CoercionItemClass"] = "WFStringContentItem"
				case "retargeted_transform":
					transform["OutputUUID"] = p15C01Params(actions[2].(map[string]any))["UUID"]
				case "retargeted_consumer":
					consumer := debugParamMap(debugParamMap(p15C01Params(actions[4].(map[string]any))["WFVariable"])["Value"])
					consumer["OutputUUID"], consumer["OutputName"] = p15C01Params(actions[2].(map[string]any))["UUID"], "after"
				case "changed_later_payload":
					p15C01Params(actions[2].(map[string]any))["WFTextActionText"] = "CHANGED_AFTER"
				}
				if reflect.DeepEqual(actual, changed) {
					t.Fatal("clipboard fault did not change the actual graph")
				}
				if err := p15AssignmentClipboardGraphError(changed, tc); err == nil {
					t.Fatal("clipboard snapshot oracle accepted the causal corruption")
				}
			})
		}
	}
}

func TestP15LegacyConstantReferenceSnapshots(t *testing.T) {
	t.Cleanup(resetCompilerStateFully)
	p15AssignmentClipboardSnapshots(t)
	for _, tc := range p15AssignmentSnapshotCases() {
		for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
			t.Run(tc.name+"/"+string(profile), func(t *testing.T) {
				control, err := compileLegacySourceToRawMapInMemoryWithProfile(tc.control, profile)
				if err != nil {
					t.Fatal(err)
				}
				actual, err := compileLegacySourceToRawMapInMemoryWithProfile(tc.source, profile)
				if err != nil {
					t.Fatal(err)
				}
				if err := p15AssignmentSnapshotGraphError(actual, control, tc); err != nil {
					t.Fatal(err)
				}
				// An unrelated compile between exact source replays must not supply
				// identities or mutable values to a later compilation.
				if _, err := compileLegacySourceToRawMapInMemoryWithProfile("const unrelated = text(\"UNRELATED\")\ngetVariable(unrelated)\n", profile); err != nil {
					t.Fatal(err)
				}
				replayed, err := compileLegacySourceToRawMapInMemoryWithProfile(tc.source, profile)
				if err != nil {
					t.Fatal(err)
				}
				if err := p15AssignmentSnapshotGraphError(replayed, actual, tc); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestP15LegacyConstantReferenceSnapshotOracleFaults(t *testing.T) {
	t.Cleanup(resetCompilerStateFully)
	p15AssignmentClipboardOracleFaults(t)
	tc := p15AssignmentSnapshotCases()[2]
	faults := []string{"missing_producer", "duplicate_producer", "missing_consumer", "repeated_evaluation", "changed_payload", "missing_property", "missing_coercion", "wrong_property", "wrong_coercion", "retargeted_consumer", "forward_edge", "reference_type"}
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		actual, err := compileLegacySourceToRawMapInMemoryWithProfile(tc.source, profile)
		if err != nil {
			t.Fatal(err)
		}
		control, err := compileLegacySourceToRawMapInMemoryWithProfile(tc.control, profile)
		if err != nil {
			t.Fatal(err)
		}
		if err := p15AssignmentSnapshotGraphError(actual, control, tc); err != nil {
			t.Fatal(err)
		}
		for _, fault := range faults {
			t.Run(string(profile)+"/"+fault, func(t *testing.T) {
				changed := deepClonePlistMap(actual)
				actions := changed["WFWorkflowActions"].([]any)
				first := p15C01Params(actions[1].(map[string]any))
				second := p15C01Params(actions[2].(map[string]any))
				firstRef := debugParamMap(debugParamMap(first["WFVariable"])["Value"])
				secondRef := debugParamMap(debugParamMap(second["WFVariable"])["Value"])
				switch fault {
				case "missing_producer":
					delete(first, "UUID")
				case "duplicate_producer":
					second["UUID"] = first["UUID"]
				case "missing_consumer":
					changed["WFWorkflowActions"] = actions[:3]
				case "repeated_evaluation":
					extra := deepClonePlistMap(actions[0].(map[string]any))
					p15C01Params(extra)["UUID"] = "P15_DUPLICATE_EVALUATION"
					changed["WFWorkflowActions"] = append(actions, extra)
				case "changed_payload":
					p15C01Params(actions[0].(map[string]any))["WFItems"] = map[string]any{}
				case "missing_property":
					delete(firstRef, "Aggrandizements")
				case "missing_coercion":
					delete(secondRef, "Aggrandizements")
				case "wrong_property":
					firstRef["Aggrandizements"].([]any)[0].(map[string]any)["DictionaryKey"] = "OTHER"
				case "wrong_coercion":
					secondRef["Aggrandizements"].([]any)[0].(map[string]any)["CoercionItemClass"] = "WFStringContentItem"
				case "retargeted_consumer":
					ref := debugParamMap(debugParamMap(p15C01Params(actions[3].(map[string]any))["WFVariable"])["Value"])
					ref["OutputUUID"], ref["OutputName"] = p15C01Params(actions[0].(map[string]any))["UUID"], "original"
				case "forward_edge":
					firstRef["OutputUUID"], firstRef["OutputName"] = second["UUID"], "second"
				case "reference_type":
					secondRef["Type"] = "Variable"
				}
				if err := p15AssignmentSnapshotGraphError(changed, control, tc); err == nil {
					t.Fatal("snapshot oracle accepted the causal corruption")
				}
			})
		}
	}
}

// This fixture has one compiler-materialized inline Text argument. Its private
// name and UUID include the source position; only that declared producer and
// its single exact ActionOutput edge may be renamed. Literal strings, every
// other identity/name, all native values and every other edge remain exact.
func p15AssignmentFunctionGraph(root map[string]any) (map[string]any, error) {
	if err := p15AssignmentReferenceGraphError(root); err != nil {
		return nil, err
	}
	normalized := deepClonePlistMap(root)
	actions := normalized["WFWorkflowActions"].([]any)
	var producer map[string]any
	var id, name string
	for _, raw := range actions {
		action := raw.(map[string]any)
		parameters, _ := action["WFWorkflowActionParameters"].(map[string]any)
		candidate, _ := parameters["CustomOutputName"].(string)
		if !strings.HasPrefix(candidate, "__cherri_inline_") {
			continue
		}
		suffix := strings.TrimPrefix(candidate, "__cherri_inline_")
		if producer != nil || len(suffix) != 32 || strings.Trim(suffix, "0123456789abcdef") != "" ||
			action["WFWorkflowActionIdentifier"] != "is.workflow.actions.gettext" || parameters["WFTextActionText"] != "FUNCTION_INPUT" {
			return nil, fmt.Errorf("fixture has an unproven private inline producer")
		}
		producer, name = parameters, candidate
		id, _ = parameters["UUID"].(string)
	}
	if producer == nil || id == "" {
		return nil, fmt.Errorf("fixture lost its single inline argument producer")
	}
	references := 0
	var visit func(any) error
	visit = func(value any) error {
		switch node := value.(type) {
		case map[string]any:
			if node["Type"] == "ActionOutput" && node["OutputUUID"] == id {
				if node["OutputName"] != name {
					return fmt.Errorf("private reference name does not denote its bound producer")
				}
				node["OutputName"] = "__P15_BOUND_INLINE_ARGUMENT"
				node["OutputUUID"] = "__P15_BOUND_INLINE_ARGUMENT_UUID"
				references++
			}
			for _, child := range node {
				if err := visit(child); err != nil {
					return err
				}
			}
		case []any:
			for _, child := range node {
				if err := visit(child); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := visit(normalized); err != nil {
		return nil, err
	}
	if references != 1 {
		return nil, fmt.Errorf("fixture lost or duplicated its exact inline argument edge")
	}
	producer["CustomOutputName"] = "__P15_BOUND_INLINE_ARGUMENT"
	producer["UUID"] = "__P15_BOUND_INLINE_ARGUMENT_UUID"
	return normalized, nil
}

func p15AssignmentFunctionGraphError(control, actual map[string]any) error {
	want, err := p15AssignmentFunctionGraph(control)
	if err != nil {
		return err
	}
	got, err := p15AssignmentFunctionGraph(actual)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(want, got) {
		return fmt.Errorf("function layout changed native data outside its one proven inline identity")
	}
	return nil
}

func TestP15LegacyAssignmentFunctionGraphOracleFaults(t *testing.T) {
	t.Cleanup(resetCompilerStateFully)
	const literal = "__cherri_inline_0123456789abcdef0123456789abcdef"
	source := "function echo(text value): text {\noutput(\"{@value}\")\n}\nconst result = echo(text(\"FUNCTION_INPUT\"))\ngetVariable(result)\ntext(\"" + literal + "\")\n"
	original := compileDerivedUUID(t, source, "P15AssignmentOracle", true, true)
	if err := p15AssignmentFunctionGraphError(original, original); err != nil {
		t.Fatal(err)
	}
	normalized, err := p15AssignmentFunctionGraph(original)
	if err != nil {
		t.Fatal(err)
	}
	actions := normalized["WFWorkflowActions"].([]any)
	if p15C01Params(actions[len(actions)-1].(map[string]any))["WFTextActionText"] != literal {
		t.Fatal("normalizer changed private-looking user text")
	}
	for _, fault := range []string{"producer_uuid", "duplicate_uuid", "dangling_edge", "retargeted_edge", "producer_name", "reference_name", "reference_type", "property", "payload", "literal", "unrelated_alpha_rename"} {
		t.Run(fault, func(t *testing.T) {
			changed := deepClonePlistMap(original)
			actions := changed["WFWorkflowActions"].([]any)
			var producer map[string]any
			for _, raw := range actions {
				parameters := p15C01Params(raw.(map[string]any))
				if parameters["WFTextActionText"] == "FUNCTION_INPUT" {
					producer = parameters
				}
			}
			if producer == nil {
				t.Fatal("missing actual inline producer")
			}
			var reference map[string]any
			var walk func(any)
			walk = func(value any) {
				switch node := value.(type) {
				case map[string]any:
					if node["Type"] == "ActionOutput" && node["OutputUUID"] == producer["UUID"] {
						if reference != nil {
							t.Fatal("mutation fixture has duplicate inline edges")
						}
						reference = node
					}
					for _, child := range node {
						walk(child)
					}
				case []any:
					for _, child := range node {
						walk(child)
					}
				}
			}
			walk(changed)
			if reference == nil {
				t.Fatal("missing actual inline reference")
			}
			switch fault {
			case "producer_uuid":
				delete(producer, "UUID")
			case "duplicate_uuid":
				p15C01Params(actions[1].(map[string]any))["UUID"] = producer["UUID"]
			case "dangling_edge":
				reference["OutputUUID"] = "P15_MISSING"
			case "retargeted_edge":
				reference["OutputUUID"] = p15C01Params(actions[1].(map[string]any))["UUID"]
				reference["OutputName"] = p15C01Params(actions[1].(map[string]any))["CustomOutputName"]
			case "producer_name":
				producer["CustomOutputName"] = "__cherri_inline_11111111111111111111111111111111"
			case "reference_name":
				reference["OutputName"] = "__cherri_inline_22222222222222222222222222222222"
			case "reference_type":
				reference["Type"] = "Variable"
			case "property":
				reference["Aggrandizements"] = []any{map[string]any{"Type": "WFPropertyVariableAggrandizement", "PropertyName": "OTHER"}}
			case "payload":
				producer["WFTextActionText"] = "CHANGED_FUNCTION_INPUT"
			case "literal":
				p15C01Params(actions[len(actions)-1].(map[string]any))["WFTextActionText"] = "__cherri_inline_33333333333333333333333333333333"
			case "unrelated_alpha_rename":
				// A coherent rename of another real producer is valid dataflow,
				// but is outside this fixture's single inline-identity exception.
				renamed := false
				for _, raw := range actions {
					parameters := p15C01Params(raw.(map[string]any))
					oldID, okay := parameters["UUID"].(string)
					if !okay || oldID == "" || oldID == producer["UUID"] {
						continue
					}
					var edges []map[string]any
					var find func(any)
					find = func(value any) {
						switch node := value.(type) {
						case map[string]any:
							if node["Type"] == "ActionOutput" && node["OutputUUID"] == oldID {
								edges = append(edges, node)
							}
							for _, child := range node {
								find(child)
							}
						case []any:
							for _, child := range node {
								find(child)
							}
						}
					}
					find(changed)
					if len(edges) == 0 {
						continue
					}
					const replacement = "a173c481-34cf-4fe0-8440-4f85b8cfed27"
					parameters["UUID"] = replacement
					for _, edge := range edges {
						edge["OutputUUID"] = replacement
					}
					renamed = true
					break
				}
				if !renamed {
					t.Fatal("fixture has no unrelated referenced producer")
				}
				if err := p15AssignmentReferenceGraphError(changed); err != nil {
					t.Fatalf("consistent unrelated rename broke dataflow: %v", err)
				}
			}
			if reflect.DeepEqual(original, changed) {
				t.Fatal("fault did not change the actual graph")
			}
			if err := p15AssignmentFunctionGraphError(original, changed); err == nil {
				t.Fatal("function graph oracle accepted the causal corruption")
			}
		})
	}
}
