package main

import (
	"encoding/hex"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/shortcutcompare"
)

// The Legacy hybrid helper deliberately emits an exact, sparse header. Give
// this fixture's V2 compilation the same context before serialization rather
// than discarding different workflow metadata after comparing public outputs.
func p15CurrentDateRawSession() *CanonicalBackendSession {
	session := NewCanonicalBackendSession()
	session.rawWorkflow = map[string]any{}
	session.hasRawWorkflow = true
	session.rawWorkflowExact = true
	return session
}

// This fixture-local view keeps every action, value, reference edge, type and
// field-presence distinction. Only two demonstrated generated display labels
// are made independent of fresh identities: a reference named by its own
// producer UUID, and the Legacy inline Text binding with a UUID-derived name.
// The general comparator and its fail-closed numeric-list witness are unchanged.
func p15CurrentDateFixtureView(document map[string]any) (map[string]any, error) {
	if len(document) != 1 {
		return nil, fmt.Errorf("expected the matched exact sparse workflow context")
	}
	view := deepClonePlistMap(document)
	actions, okay := view["WFWorkflowActions"].([]any)
	if !okay || len(actions) == 0 {
		return nil, fmt.Errorf("missing complete action array")
	}
	producers := map[string]map[string]any{}
	inlineLabels := map[string]string{}
	for _, raw := range actions {
		action, okay := raw.(map[string]any)
		if !okay {
			return nil, fmt.Errorf("non-dictionary action")
		}
		parameters, _ := action["WFWorkflowActionParameters"].(map[string]any)
		rawID, declared := parameters["UUID"]
		if !declared {
			continue
		}
		id, okay := rawID.(string)
		if !okay || id == "" || producers[id] != nil {
			return nil, fmt.Errorf("missing or duplicate producer identity")
		}
		producers[id] = parameters
		label, _ := parameters["CustomOutputName"].(string)
		const prefix = "__cherri_inline_"
		if action["WFWorkflowActionIdentifier"] == "is.workflow.actions.gettext" && strings.HasPrefix(label, prefix) {
			suffix := strings.TrimPrefix(label, prefix)
			if _, err := hex.DecodeString(suffix); err != nil || len(suffix) != 32 {
				return nil, fmt.Errorf("malformed generated inline Text identity")
			}
			if _, okay := parameters["WFTextActionText"].(string); !okay {
				return nil, fmt.Errorf("inline Text label has no literal Text producer")
			}
			inlineLabels[id] = label
		}
	}
	var visit func(any) error
	visit = func(value any) error {
		switch node := value.(type) {
		case map[string]any:
			if node["Type"] == "ActionOutput" {
				id, okay := node["OutputUUID"].(string)
				if !okay || producers[id] == nil {
					return fmt.Errorf("undeclared action output")
				}
				if raw, present := node["OutputName"]; present {
					label, okay := raw.(string)
					if !okay {
						return fmt.Errorf("non-text output label")
					}
					if label == id {
						node["OutputName"] = "P15_GENERATED_PRODUCER_LABEL"
					} else if generated, found := inlineLabels[id]; found {
						if label != generated {
							return fmt.Errorf("inline reference label disagrees with its producer")
						}
						node["OutputName"] = "Text"
					}
				}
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
	if err := visit(view); err != nil {
		return nil, err
	}
	for id, parameters := range producers {
		if _, generated := inlineLabels[id]; generated {
			parameters["CustomOutputName"] = "Text"
		} else if parameters["CustomOutputName"] == id {
			parameters["CustomOutputName"] = "P15_GENERATED_PRODUCER_LABEL"
		}
	}
	return view, nil
}

func p15CurrentDateFixtureParityError(left, right map[string]any) error {
	a, err := p15CurrentDateFixtureView(left)
	if err != nil {
		return err
	}
	b, err := p15CurrentDateFixtureView(right)
	if err != nil {
		return err
	}
	// The direct check retains every action even when the general normalizer
	// could fold it. Its original normalized comparison is still required too.
	if result := shortcutcompare.CompareDocuments(a, b); !result.Equal {
		return fmt.Errorf("complete action graph differs: %+v", result.Differences)
	}
	if result := shortcutcompare.CompareDocumentsNormalized(a, b); !result.Equal {
		return fmt.Errorf("original normalized comparator differs: %+v", result.Differences)
	}
	return nil
}

func TestP15DebugSourceCurrentDateParityOracle(t *testing.T) {
	fixture := func(dateID, textID, inline string) map[string]any {
		return map[string]any{"WFWorkflowActions": []any{
			map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.getvariable", "WFWorkflowActionParameters": map[string]any{
				"UUID": dateID, "WFVariable": map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": map[string]any{"Type": "CurrentDate"}}}},
			map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext", "WFWorkflowActionParameters": map[string]any{
				"UUID": textID, "CustomOutputName": inline, "WFTextActionText": "customerSecret"}},
			map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.gettext", "WFWorkflowActionParameters": map[string]any{
				"WFTextActionText": map[string]any{"WFSerializationType": "WFTextTokenString", "Value": map[string]any{
					"string": "\ufffc \ufffc", "attachmentsByRange": map[string]any{
						"{0, 1}": map[string]any{"Type": "ActionOutput", "OutputUUID": dateID, "OutputName": dateID},
						"{2, 1}": map[string]any{"Type": "ActionOutput", "OutputUUID": textID, "OutputName": inline}}}}}},
		}}
	}
	left := fixture("DATE-A", "TEXT-A", "__cherri_inline_0123456789abcdef0123456789abcdef")
	right := fixture("DATE-B", "TEXT-B", "Text")
	parameters := func(document map[string]any, index int) map[string]any {
		return document["WFWorkflowActions"].([]any)[index].(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
	}
	attachment := func(document map[string]any, key string) map[string]any {
		return parameters(document, 2)["WFTextActionText"].(map[string]any)["Value"].(map[string]any)["attachmentsByRange"].(map[string]any)[key].(map[string]any)
	}
	t.Run("generated_identifiers_and_inline_labels", func(t *testing.T) {
		beforeLeft, beforeRight := deepClonePlistMap(left), deepClonePlistMap(right)
		if err := p15CurrentDateFixtureParityError(left, right); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(left, beforeLeft) || !reflect.DeepEqual(right, beforeRight) {
			t.Fatal("parity observation changed original documents")
		}
	})
	for _, test := range []struct {
		name   string
		change func(map[string]any)
	}{
		{"date_token", func(d map[string]any) {
			parameters(d, 0)["WFVariable"].(map[string]any)["Value"].(map[string]any)["Type"] = "Clipboard"
		}},
		{"retargeted_reference", func(d map[string]any) {
			r := attachment(d, "{0, 1}")
			r["OutputUUID"], r["OutputName"] = "TEXT-B", "TEXT-B"
		}},
		{"undeclared_reference", func(d map[string]any) {
			r := attachment(d, "{0, 1}")
			r["OutputUUID"], r["OutputName"] = "FOREIGN", "FOREIGN"
		}},
		{"duplicate_producer", func(d map[string]any) { parameters(d, 1)["UUID"] = "DATE-B" }},
		{"reference_label", func(d map[string]any) { attachment(d, "{2, 1}")["OutputName"] = "wrong" }},
		{"literal_payload", func(d map[string]any) { parameters(d, 1)["WFTextActionText"] = "changed" }},
		{"uuid_looking_payload", func(d map[string]any) { parameters(d, 1)["WFTextActionText"] = "TEXT-B" }},
		{"explicit_empty_label", func(d map[string]any) { attachment(d, "{0, 1}")["OutputName"] = "" }},
		{"absent_label", func(d map[string]any) { delete(attachment(d, "{0, 1}"), "OutputName") }},
		{"aggrandizement", func(d map[string]any) {
			attachment(d, "{0, 1}")["Aggrandizements"] = []any{map[string]any{"Type": "WFPropertyVariableAggrandizement", "PropertyName": "Name"}}
		}},
		{"extra_parameter", func(d map[string]any) { parameters(d, 0)["extra"] = false }},
		{"extra_header", func(d map[string]any) { d["WFWorkflowHasOutputFallback"] = false }},
		{"action_order", func(d map[string]any) { a := d["WFWorkflowActions"].([]any); a[0], a[1] = a[1], a[0] }},
	} {
		t.Run(test.name, func(t *testing.T) {
			changed := deepClonePlistMap(right)
			test.change(changed)
			if err := p15CurrentDateFixtureParityError(left, changed); err == nil {
				t.Fatal("parity oracle accepted causal corruption", test.name)
			}
		})
	}
}
