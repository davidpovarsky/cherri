package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
	"howett.net/plist"
)

const oneImportMarker = "// cherri-import-v1 "

type oneLayout struct {
	edited     bool
	Version    int
	SourceHash string
	Header     map[string]any
	Rows       []oneLayoutRow
}
type oneLayoutRow struct {
	ExplicitLabels   bool `plist:",omitempty"`
	RealOperand      bool
	RealNumber       bool `plist:",omitempty"`
	Names            map[string]string
	Exact            bool
	Reason           string
	ComparisonAbsent bool
	NumberText       bool
	Identifier       string
	Variable         string
	Meta, Envelope   map[string]any
	Absent           bool
}

func layoutFor(doc *NativeShortcutDocument) *oneLayout {
	layout := &oneLayout{Version: 1, Header: doc.Header}
	for _, a := range doc.Actions {
		r := oneLayoutRow{Identifier: a.Identifier, Absent: !a.HadParametersKey, Meta: map[string]any{}, Envelope: map[string]any{}}
		for _, k := range []string{"UUID", "CustomOutputName", "GroupingIdentifier"} {
			if v, ok := a.Parameters[k]; ok {
				r.Meta[k] = v
			}
		}
		for k, v := range a.RawAction {
			if k != "WFWorkflowActionIdentifier" && k != "WFWorkflowActionParameters" {
				r.Envelope[k] = v
			}
		}
		if a.Identifier == "is.workflow.actions.setvariable" {
			r.Variable = strVal(a.Parameters["WFVariableName"])
		}
		_, r.RealOperand = a.Parameters["WFMathOperand"].(float64)
		_, r.RealNumber = a.Parameters["WFNumberActionNumber"].(float64)
		_, r.NumberText = a.Parameters["WFNumberActionNumber"].(string)
		r.ComparisonAbsent = a.Identifier == "is.workflow.actions.conditional" && a.Parameters["WFConditionalLegacyComparisonBehavior"] == nil
		r.Names = map[string]string{}
		walkOutputNames(a.Parameters, func(m map[string]any) {
			if name, ok := m["OutputName"].(string); ok {
				r.Names[strVal(m["OutputUUID"])] = name
			}
		})
		layout.Rows = append(layout.Rows, r)
	}
	return layout
}
func layoutPath(path, digest string) string {
	return filepath.Join(filepath.Dir(path), "cherri-import-"+digest+".plist")
}
func oneDigest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func readLayout(tree *s.Program) (*oneLayout, error) {
	if !strings.HasPrefix(tree.File.Content, oneImportMarker) {
		return nil, nil
	}
	digest, body, _ := strings.Cut(strings.TrimPrefix(tree.File.Content, oneImportMarker), "\n")
	digest = strings.TrimSpace(digest)
	if len(digest) != 64 || strings.Trim(digest, "0123456789abcdef") != "" {
		return nil, fmt.Errorf("invalid One import sidecar digest")
	}
	data, err := os.ReadFile(layoutPath(tree.File.URI, digest))
	if err != nil || oneDigest(data) != digest {
		return nil, fmt.Errorf("missing or changed One import sidecar cherri-import-%s.plist", digest)
	}
	return decodeLayout(data, body)
}
func decodeLayout(data []byte, body string) (*oneLayout, error) {
	var layout oneLayout
	if _, err := plist.Unmarshal(data, &layout); err != nil || layout.Version != 1 || len(layout.SourceHash) != 64 {
		return nil, fmt.Errorf("invalid One import sidecar")
	}
	layout.edited = layout.SourceHash != oneDigest([]byte(body))
	return &layout, nil
}

func (s *CanonicalBackendSession) EmitOneWire(id string, params map[string]any) error {
	s.rawWorkflowExact = true
	return s.EmitExactRawAction(id, sanitizeRawParamValue(params).(map[string]any), true)
}

// Restore identities, never executable argument values. Native references are
// resolved against the newly lowered producers before their UUIDs are restored.
func (layout *oneLayout) restore(data []byte) ([]byte, error) {
	root, err := decodeShortcutRawMap(data)
	if err != nil {
		return nil, err
	}
	actions, _ := root["WFWorkflowActions"].([]any)
	if layout.edited && len(actions) > len(layout.Rows) {
		if err := layout.align(actions); err != nil {
			return nil, err
		}
	}
	ids := map[string]string{}
	groups := map[string]string{}
	variables := map[string]string{}
	for i, item := range actions {
		if i >= len(layout.Rows) {
			return nil, fmt.Errorf("action %d has no matching import row", i+1)
		}
		row := item.(map[string]any)
		r := layout.Rows[i]
		if r.Identifier == "" {
			continue
		}
		if row["WFWorkflowActionIdentifier"] != r.Identifier {
			return nil, fmt.Errorf("action %d expected %s, got %v", i+1, r.Identifier, row["WFWorkflowActionIdentifier"])
		}
		p, _ := row["WFWorkflowActionParameters"].(map[string]any)
		if p == nil {
			p = map[string]any{}
		}
		for _, key := range []string{"UUID", "CustomOutputName", "GroupingIdentifier"} {
			v, exists := r.Meta[key]
			if id := strVal(p[key]); id != "" {
				if key == "UUID" {
					ids[id] = strVal(v)
				}
				if key == "GroupingIdentifier" {
					if prev, ok := groups[id]; ok && prev != strVal(v) {
						return nil, fmt.Errorf("action %d control group changed", i+1)
					}
					groups[id] = strVal(v)
				}
			}
			if exists {
				p[key] = v
			} else {
				delete(p, key)
			}
		}
		if !r.Exact && r.Variable != "" {
			key := strVal(p["WFVariableName"])
			if key == "" || variables[key] != "" && variables[key] != r.Variable {
				return nil, fmt.Errorf("action %d ambiguous variable binding", i+1)
			}
			variables[key] = r.Variable
			p["WFVariableName"] = r.Variable
		}
		if !r.Exact && r.RealOperand && r.Identifier == "is.workflow.actions.math" {
			restoreReal(p, "WFMathOperand")
		}
		if !r.Exact && r.RealNumber && r.Identifier == "is.workflow.actions.number" {
			restoreReal(p, "WFNumberActionNumber")
		}
		if !r.Exact && r.NumberText && r.Identifier == "is.workflow.actions.number" {
			p["WFNumberActionNumber"] = fmt.Sprint(p["WFNumberActionNumber"])
		}
		if !r.Exact && r.ComparisonAbsent {
			delete(p, "WFConditionalLegacyComparisonBehavior")
		}
		if r.Absent && len(p) == 0 {
			delete(row, "WFWorkflowActionParameters")
		} else {
			row["WFWorkflowActionParameters"] = p
		}
		for k, v := range r.Envelope {
			if k == "WFWorkflowActionIdentifier" || k == "WFWorkflowActionParameters" {
				return nil, fmt.Errorf("invalid envelope at action %d", i+1)
			}
			row[k] = v
		}
	}
	if len(actions) != len(layout.Rows) {
		return nil, fmt.Errorf("action %d (%s) missing from compiled import", len(actions)+1, layout.Rows[len(actions)].Identifier)
	}
	for i, item := range actions {
		r := layout.Rows[i]
		if !r.Exact && len(variables) > 0 {
			restoreVariableNames(item, variables)
		}
		walkOutputNames(item, func(m map[string]any) {
			id := strVal(m["OutputUUID"])
			if original := ids[id]; original != "" {
				m["OutputUUID"] = original
				// Two links to the same producer can disagree on missing vs empty
				// labels. Expanded envelopes carry each label in source individually.
				if !r.ExplicitLabels && m["Type"] == "ActionOutput" && (!r.Exact || strVal(m["OutputName"]) == "") {
					if name, ok := r.Names[original]; ok {
						m["OutputName"] = name
					} else {
						delete(m, "OutputName")
					}
				}
			}
		})
	}
	result := deepClonePlistMap(layout.Header)
	if result == nil {
		result = map[string]any{}
	}
	result["WFWorkflowActions"] = actions
	return marshalPlistPreserving(result, "\t")
}

// Map insertions only when the earliest and latest ordered matches agree.
// Repeated identifiers can make a positional metadata transfer ambiguous.
func (layout *oneLayout) align(actions []any) error {
	if questions, _ := layout.Header["WFWorkflowImportQuestions"].([]any); len(questions) > 0 {
		return fmt.Errorf("cannot move indexed import questions")
	}
	rows := make([]oneLayoutRow, len(actions))
	j := 0
	for i, item := range actions {
		if j < len(layout.Rows) && item.(map[string]any)["WFWorkflowActionIdentifier"] == layout.Rows[j].Identifier {
			rows[i] = layout.Rows[j]
			j++
		}
	}
	if j < len(layout.Rows) {
		return fmt.Errorf("missing imported action %d (%s)", j+1, layout.Rows[j].Identifier)
	}
	for i := len(actions) - 1; j > 0 && i >= 0; i-- {
		if actions[i].(map[string]any)["WFWorkflowActionIdentifier"] == layout.Rows[j-1].Identifier {
			if rows[i].Identifier == "" {
				return fmt.Errorf("ambiguous insertion near action %d (%s)", i+1, layout.Rows[j-1].Identifier)
			}
			j--
		}
	}
	layout.Rows = rows
	return nil
}

func walkOutputNames(v any, f func(map[string]any)) {
	switch x := v.(type) {
	case []any:
		for _, item := range x {
			walkOutputNames(item, f)
		}
	case map[string]any:
		if _, ok := x["OutputUUID"].(string); ok {
			f(x)
		}
		for _, child := range x {
			walkOutputNames(child, f)
		}
	}
}

func restoreVariableNames(v any, names map[string]string) {
	switch x := v.(type) {
	case map[string]any:
		if x["Type"] == "Variable" {
			if original := names[strVal(x["VariableName"])]; original != "" {
				x["VariableName"] = original
			}
		}
		for _, y := range x {
			restoreVariableNames(y, names)
		}
	case []any:
		for _, y := range x {
			restoreVariableNames(y, names)
		}
	}
}

// One materializes an integral Number as an integer. Preserve the input
// slot's plist type without storing its value or overriding an edit.
func restoreReal(params map[string]any, key string) {
	switch v := params[key].(type) {
	case int64:
		params[key] = float64(v)
	case uint64:
		params[key] = float64(v)
	}
}
