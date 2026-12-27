package shortcutcompare

import (
	"fmt"
	"strings"
	"unicode/utf16"
)

// CompareConversion deliberately avoids the wider parity rewrites (function
// envelopes, variable forwarding, output names, client versions and others).
func CompareConversion(old, next map[string]any, generated map[int]bool) *ComparisonResult {
	a, b := conversionDocument(old), conversionDocument(next)
	// Only generated identities on corresponding triggers may differ.
	left, _ := a["WFWorkflowTriggers"].([]any)
	right, _ := b["WFWorkflowTriggers"].([]any)
	if len(left) == len(right) {
		for i := range left {
			x, _ := left[i].(map[string]any)
			y, _ := right[i].(map[string]any)
			u, _ := x["WFTriggerUUID"].(string)
			v, _ := y["WFTriggerUUID"].(string)
			if generated[i] && u != "" && v != "" {
				y["WFTriggerUUID"] = u
			}
		}
	}
	return CompareDocumentsStrict(a, b)
}

func conversionDocument(doc map[string]any) map[string]any {
	d := deepCloneMap(doc)
	actions, _ := d["WFWorkflowActions"].([]any)
	if len(actions) == 0 {
		return d
	}
	origins, ok := bindParityQuestionTargets(d, actions)
	if !ok {
		return deepCloneMap(doc)
	}
	// Only ignore an unparameterized barrier after a display with no output.
	if n := len(actions); n >= 2 && conversionID(actions[n-2]) == "is.workflow.actions.showresult" &&
		conversionID(actions[n-1]) == "is.workflow.actions.nothing" && len(actions[n-1].(map[string]any)) == 1 {
		actions = actions[:n-1]
	}
	refs := map[string]int{}
	var visit func(any)
	visit = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if u, ok := x["OutputUUID"].(string); ok {
				refs[u]++
			}
			for _, y := range x {
				visit(y)
			}
		case []any:
			for _, y := range x {
				visit(y)
			}
		}
	}
	visit(d)
	kept := make([]any, 0, len(actions))
	for i, action := range actions {
		if i+1 < len(actions) && conversionID(action) == "is.workflow.actions.gettext" && conversionID(actions[i+1]) == "is.workflow.actions.showresult" && inlineDisplayText(action, actions[i+1], refs) {
			continue
		}
		kept = append(kept, action)
	}
	if !rebindParityQuestionTargets(d, kept, origins) {
		return deepCloneMap(doc)
	}
	d["WFWorkflowActions"] = kept
	return d
}

func conversionID(v any) string {
	m, _ := v.(map[string]any)
	id, _ := m["WFWorkflowActionIdentifier"].(string)
	return id
}

// A single unmodified hole in Show Result may inline the adjacent literal.
// Apple attachment offsets count UTF-16 units, including both halves of emoji.
func inlineDisplayText(action, next any, refs map[string]int) bool {
	a := action.(map[string]any)
	p, _ := a["WFWorkflowActionParameters"].(map[string]any)
	id, _ := p["UUID"].(string)
	text, ok := p["WFTextActionText"].(string)
	if len(a) != 2 || !ok || id == "" || refs[id] != 1 {
		return false
	}
	for k := range p {
		if k != "UUID" && k != "WFTextActionText" && k != "CustomOutputName" {
			return false
		}
	}
	q, _ := next.(map[string]any)["WFWorkflowActionParameters"].(map[string]any)
	t, _ := q["Text"].(map[string]any)
	v, _ := t["Value"].(map[string]any)
	holes, _ := v["attachmentsByRange"].(map[string]any)
	str, _ := v["string"].(string)
	left, right, found := strings.Cut(str, "\ufffc")
	if !found || strings.Contains(right, "\ufffc") || len(t) != 2 || t["WFSerializationType"] != "WFTextTokenString" || len(v) != 2 || len(holes) != 1 {
		return false
	}
	offset := len(utf16.Encode([]rune(left)))
	h, _ := holes[fmt.Sprintf("{%d, 1}", offset)].(map[string]any)
	if h["Type"] != "ActionOutput" || h["OutputUUID"] != id || len(h) != 3 || h["OutputName"] != p["CustomOutputName"] {
		return false
	}
	q["Text"] = left + text + right
	return true
}

// ValidateConversionDocument complements the compiler's producer and control
// checks with the indexed identities used by import questions and triggers.
func ValidateConversionDocument(doc map[string]any) error {
	actions, ok := doc["WFWorkflowActions"].([]any)
	if !ok {
		return fmt.Errorf("missing workflow actions")
	}
	for i, a := range actions {
		if conversionID(a) == "" {
			return fmt.Errorf("action %d has no identifier", i+1)
		}
	}
	if _, ok := bindParityQuestionTargets(deepCloneMap(doc), deepCloneValue(actions).([]any)); !ok {
		return fmt.Errorf("invalid setup question target")
	}
	if raw, present := doc["WFWorkflowTriggers"]; present {
		ts, ok := raw.([]any)
		if !ok {
			return fmt.Errorf("invalid triggers")
		}
		ids := map[string]bool{}
		for i, t := range ts {
			tr, ok := t.(map[string]any)
			id, _ := tr["WFTriggerUUID"].(string)
			if !ok || id == "" || ids[id] {
				return fmt.Errorf("invalid trigger identity %d", i+1)
			}
			ids[id] = true
		}
	}
	return nil
}
