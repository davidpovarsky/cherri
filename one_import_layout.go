package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"github.com/electrikmilk/cherri/internal/language/backend"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
	"howett.net/plist"
)

const oneImportMarker = "// cherri-import-v1 "

type oneLayout struct {
	Dispatch   *backend.OneDispatch `plist:",omitempty"`
	edited     bool
	verifying  bool
	Version    int
	SourceHash string
	Header     map[string]any
	Rows       []oneLayoutRow
	Variables  map[string]string `plist:",omitempty"`
}
type oneLayoutRow struct {
	PredicateHashes    []string          `plist:",omitempty"`
	CallFields         *oneCallFields    `plist:",omitempty"`
	PlainList          bool              `plist:",omitempty"`
	MathInputToken     bool              `plist:",omitempty"`
	MathOperandToken   bool              `plist:",omitempty"`
	OmittedArrayValues []int             `plist:",omitempty"`
	PlainOutput        bool              `plist:",omitempty"`
	InputText          bool              `plist:",omitempty"`
	DateAttachment     bool              `plist:",omitempty"`
	DateSlot           bool              `plist:",omitempty"`
	DateOrdinal        bool              `plist:",omitempty"`
	NoValueLabel       bool              `plist:",omitempty"`
	NoPDFMode          bool              `plist:",omitempty"`
	PlainTitles        []int             `plist:",omitempty"`
	BracedTitle        bool              `plist:",omitempty"`
	AttributedTitle    bool              `plist:",omitempty"`
	NilComparison      bool              `plist:",omitempty"`
	TextCoercion       bool              `plist:",omitempty"`
	NumericInput       string            `plist:",omitempty"`
	NumericToken       bool              `plist:",omitempty"`
	IntegerHigh        bool              `plist:",omitempty"`
	NoWorkflowID       bool              `plist:",omitempty"`
	SimpleMenu         bool              `plist:",omitempty"`
	PlainArm           bool              `plist:",omitempty"`
	RepeatReal         bool              `plist:",omitempty"`
	NoShowText         bool              `plist:",omitempty"`
	NoEncodeInput      bool              `plist:",omitempty"`
	Response           bool              `plist:",omitempty"`
	TableNoDate        bool              `plist:",omitempty"`
	SinglePredicate    bool              `plist:",omitempty"`
	TableNumberText    []int             `plist:",omitempty"`
	TableIntegers      []int             `plist:",omitempty"`
	MathText           bool              `plist:",omitempty"`
	Self               map[string]string `plist:",omitempty"`
	ExplicitLabels     bool              `plist:",omitempty"`
	AttachmentMarker   bool              `plist:",omitempty"`
	IntegerComparison  bool              `plist:",omitempty"`
	RealOperand        bool
	RealNumber         bool `plist:",omitempty"`
	Names              map[string]string
	Exact              bool
	Reason             string
	ComparisonAbsent   bool
	NumberText         bool
	Identifier         string
	Variable           string
	Meta, Envelope     map[string]any
	Absent             bool
}

func layoutFor(doc *NativeShortcutDocument) *oneLayout {
	layout := &oneLayout{Version: 1, Header: doc.Header}
	for index, a := range doc.Actions {
		r := oneLayoutRow{Identifier: a.Identifier, Absent: !a.HadParametersKey, Meta: map[string]any{}, Envelope: map[string]any{}}
		if a.Identifier == "is.workflow.actions.dictionary" && index+1 < len(doc.Actions) && doc.Actions[index+1].Identifier == "is.workflow.actions.runworkflow" && oneMap(doc.Actions[index+1].Parameters["WFWorkflow"])["isSelf"] == true {
			r.CallFields = oneCallEncoding(a.Parameters)
		}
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
		if a.Identifier == "is.workflow.actions.output" && a.Parameters["WFNoOutputSurfaceBehavior"] == "Respond" && a.Parameters["WFResponse"] != nil && plistValuesStrictlyEqual(a.Parameters["WFResponse"], a.Parameters["WFOutput"]) {
			r.Response = true
		}
		_, r.MathText = a.Parameters["WFMathOperand"].(string)
		if table, items := onePredicateTable(a.Parameters); table != nil {
			r.SinglePredicate = len(items) == 1 && fmt.Sprint(table["WFActionParameterFilterPrefix"]) == "-1"
			r.TableNoDate = table["WFContentPredicateBoundedDate"] == nil
			for i, item := range items {
				entry, _ := item.(map[string]any)
				switch entry["WFNumberValue"].(type) {
				case int, int64, uint64:
					r.TableIntegers = append(r.TableIntegers, i)
				case string:
					r.TableNumberText = append(r.TableNumberText, i)
				}
			}
		}
		r.NoShowText = (a.Identifier == "is.workflow.actions.text.combine" || a.Identifier == "is.workflow.actions.text.split") && a.Parameters["Show-text"] == nil
		r.NoEncodeInput = a.Identifier == "is.workflow.actions.base64encode" && a.Parameters["input"] == nil
		items, _ := oneMap(oneMap(a.Parameters["WFItems"])["Value"])["WFDictionaryFieldValueItems"].([]any)
		for j, item := range items {
			v := oneMap(oneMap(item)["WFValue"])
			if v["WFSerializationType"] == "WFArrayParameterState" && v["Value"] == nil {
				r.OmittedArrayValues = append(r.OmittedArrayValues, j)
			}
		}
		r.comparisonLayout(a.Parameters)
		if items, ok := a.Parameters["WFItems"].([]any); a.Identifier == "is.workflow.actions.list" && ok && len(items) > 0 {
			_, r.PlainList = items[0].(string)
		}
		r.AttachmentMarker = a.Parameters["WFSerializationType"] == "WFTextTokenAttachment"
		switch a.Parameters["WFNumberValue"].(type) {
		case int64, uint64, int:
			r.IntegerComparison = true
		}
		if a.Identifier == "is.workflow.actions.setvariable" || a.Identifier == "is.workflow.actions.appendvariable" {
			r.Variable = strVal(a.Parameters["WFVariableName"])
		}
		_, r.RealOperand = a.Parameters["WFMathOperand"].(float64)
		_, r.RealNumber = a.Parameters["WFNumberActionNumber"].(float64)
		_, r.NumberText = a.Parameters["WFNumberActionNumber"].(string)
		r.ComparisonAbsent = a.Identifier == "is.workflow.actions.conditional" && a.Parameters["WFConditionalLegacyComparisonBehavior"] == nil
		if target, ok := a.Parameters["WFWorkflow"].(map[string]any); ok && target["isSelf"] == true && a.Identifier == "is.workflow.actions.runworkflow" {
			r.Self = map[string]string{}
			r.NoWorkflowID = target["workflowIdentifier"] == nil
			for _, key := range []string{"workflowName", "workflowIdentifier"} {
				if v, ok := target[key].(string); ok {
					r.Self[key] = v
				}
			}
			if v, ok := a.Parameters["WFWorkflowName"].(string); ok {
				r.Self["WFWorkflowName"] = v
			}
		}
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
	for real, local := range layout.Variables {
		variables[local] = real
	}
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
		if !r.Exact {
			if layout.Dispatch != nil && r.CallFields != nil {
				r.CallFields.restore(p)
			}
			r.restoreSlots(p)
		}
		if !r.Exact && r.Self != nil {
			if target, ok := p["WFWorkflow"].(map[string]any); ok && target["isSelf"] == true {
				if r.NoWorkflowID {
					delete(target, "workflowIdentifier")
				}
				for k, v := range r.Self {
					if k == "WFWorkflowName" {
						p[k] = v
					} else if k == "workflowName" || k == "workflowIdentifier" {
						target[k] = v
					}
				}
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
		if !r.Exact && r.AttachmentMarker && p["WFSerializationType"] == nil {
			p["WFSerializationType"] = "WFTextTokenAttachment"
		}
		if !r.Exact && r.NoShowText && p["Show-text"] == true {
			delete(p, "Show-text")
		}
		if !r.Exact && r.NoEncodeInput && p["input"] == "Encode" {
			delete(p, "input")
		}
		if !r.Exact && r.Response && p["WFOutput"] != nil {
			p["WFNoOutputSurfaceBehavior"] = "Respond"
			p["WFResponse"] = p["WFOutput"]
		}
		if !r.Exact && r.MathText {
			switch p["WFMathOperand"].(type) {
			case float64, uint64, int64:
				p["WFMathOperand"] = fmt.Sprint(p["WFMathOperand"])
			}
		}
		// A one-condition table has the same source spelling as a direct
		// test. Preserve its envelope and each numeric slot's scalar kind.
		if !r.Exact && r.SinglePredicate && p["WFCondition"] != nil && p["WFConditions"] == nil {
			test := map[string]any{}
			for _, k := range []string{"WFInput", "WFCondition", "WFNumberValue", "WFConditionalActionString", "WFAnotherNumber", "WFDate", "WFAnotherDate"} {
				if v, ok := p[k]; ok {
					test[k] = v
					delete(p, k)
				}
			}
			p["WFConditions"] = map[string]any{"WFSerializationType": "WFContentPredicateTableTemplate", "Value": map[string]any{"WFActionParameterFilterPrefix": -1, "WFActionParameterFilterTemplates": []any{test}, "WFContentPredicateBoundedDate": false}}
		}
		if !r.Exact && (r.TableNoDate || len(r.TableIntegers) > 0 || len(r.TableNumberText) > 0) {
			table, items := onePredicateTable(p)
			if r.TableNoDate {
				delete(table, "WFContentPredicateBoundedDate")
			}
			for _, j := range r.TableNumberText {
				if j >= 0 && j < len(items) {
					test := oneMap(items[j])
					if v, ok := test["WFConditionalActionString"].(string); ok && test["WFNumberValue"] == nil {
						test["WFNumberValue"] = v
						delete(test, "WFConditionalActionString")
					}
				}
			}
			for _, j := range r.TableIntegers {
				if j >= 0 && j < len(items) {
					entry, _ := items[j].(map[string]any)
					restoreInteger(entry)
				}
			}
		}
		if !r.Exact && r.IntegerComparison {
			if n, ok := p["WFNumberValue"].(float64); ok && float64(int64(n)) == n {
				p["WFNumberValue"] = int64(n)
			}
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
		if !r.Exact && r.AttributedTitle {
			p := oneMap(oneMap(item)["WFWorkflowActionParameters"])
			if title, ok := importMenuTitle(oneMap(p["WFMenuItemAttributedTitle"]), r.BracedTitle); ok {
				p["WFMenuItemTitle"] = title
			}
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
	// Wait until references use original producer IDs and names. An edit to
	// the body must not change the comparison that selected it.
	if err := layout.finishComparisons(actions); err != nil {
		return nil, err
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

func onePredicateTable(p map[string]any) (map[string]any, []any) {
	field, _ := p["WFConditions"].(map[string]any)
	table, _ := field["Value"].(map[string]any)
	rows, _ := table["WFActionParameterFilterTemplates"].([]any)
	return table, rows
}
func restoreInteger(m map[string]any) {
	if n, ok := m["WFNumberValue"].(float64); ok && float64(int64(n)) == n {
		m["WFNumberValue"] = int64(n)
	}
}

func oneMap(v any) map[string]any { m, _ := v.(map[string]any); return m }
func comparisonValue(p map[string]any) map[string]any {
	return oneMap(oneMap(oneMap(p["WFInput"])["Variable"])["Value"])
}
func (r *oneLayoutRow) comparisonLayout(p map[string]any) {
	switch r.Identifier {
	case "is.workflow.actions.output":
		_, r.PlainOutput = p["WFOutput"].(string)
	case "is.workflow.actions.math":
		_, r.InputText = p["WFInput"].(string)
		r.MathInputToken = oneMap(p["WFInput"])["WFSerializationType"] == "WFTextTokenString"
		r.MathOperandToken = oneMap(p["WFMathOperand"])["WFSerializationType"] == "WFTextTokenString"
	case "is.workflow.actions.setters.reminders", "is.workflow.actions.setters.calendarevents":
		r.NoValueLabel = p["ValueLabel"] == nil
	case "is.workflow.actions.gettextfrompdf":
		r.NoPDFMode = p["WFGetTextFromPDFTextType"] == nil
	case "is.workflow.actions.conditional":
		for _, test := range oneComparisonTests(p) {
			r.PredicateHashes = append(r.PredicateHashes, deterministicSemanticActionHash(r.Identifier, test))
		}
		r.DateSlot = p["WFDate"] != nil
		r.DateAttachment = oneMap(p["WFDate"])["WFSerializationType"] == "WFTextTokenAttachment"
		r.DateOrdinal = fmt.Sprint(p["WFCondition"]) == "1000" || fmt.Sprint(p["WFCondition"]) == "1001"
		if v, ok := p["WFConditionalActionString"].(map[string]any); ok && len(v) == 0 {
			r.NilComparison = true
		}
		if ag, ok := comparisonValue(p)["Aggrandizements"].([]any); ok && len(ag) == 1 && oneMap(ag[0])["CoercionItemClass"] == "WFStringContentItem" {
			r.TextCoercion = true
		}
		if p["WFNumberValue"] != nil {
			r.NumericToken = oneMap(p["WFNumberValue"])["WFSerializationType"] == "WFTextTokenString"
			if value := comparisonValue(p); value != nil {
				if value["Aggrandizements"] == nil {
					r.NumericInput = "plain"
				} else if a, ok := value["Aggrandizements"].([]any); ok && len(a) == 1 && oneMap(a[0])["CoercionItemClass"] == "WFNumberContentItem" {
					r.NumericInput = "number"
				}
			}
			switch p["WFAnotherNumber"].(type) {
			case int, int64, uint64:
				r.IntegerHigh = true
			}
		}
	case "is.workflow.actions.choosefrommenu":
		if items, ok := p["WFMenuItems"].([]any); ok && len(items) > 0 {
			for i, item := range items {
				if _, ok := item.(string); ok {
					r.PlainTitles = append(r.PlainTitles, i)
				}
			}
			if len(r.PlainTitles) == len(items) {
				r.SimpleMenu = true
				r.PlainTitles = nil
			}
		}
		r.PlainArm = p["WFMenuItemAttributedTitle"] == nil
		r.AttributedTitle = oneMap(p["WFMenuItemAttributedTitle"])["string"] != nil
		r.BracedTitle = r.AttributedTitle && strings.Contains(strVal(p["WFMenuItemTitle"]), "{")
	case "is.workflow.actions.repeat.count":
		_, r.RepeatReal = p["WFRepeatCount"].(float64)
	}
}

func (r oneLayoutRow) restoreSlots(p map[string]any) {
	if len(r.OmittedArrayValues) > 0 {
		items, _ := oneMap(oneMap(p["WFItems"])["Value"])["WFDictionaryFieldValueItems"].([]any)
		for _, i := range r.OmittedArrayValues {
			if i >= 0 && i < len(items) {
				v := oneMap(oneMap(items[i])["WFValue"])
				if a, ok := v["Value"].([]any); ok && len(a) == 0 {
					delete(v, "Value")
				}
			}
		}
	}
	if r.NoValueLabel && p["ValueLabel"] == true {
		delete(p, "ValueLabel")
	}
	if r.NoPDFMode && p["WFGetTextFromPDFTextType"] == "Text" {
		delete(p, "WFGetTextFromPDFTextType")
	}
	if r.DateSlot {
		for _, pair := range [][2]string{{"WFNumberValue", "WFDate"}, {"WFConditionalActionString", "WFDate"}, {"WFAnotherNumber", "WFAnotherDate"}} {
			if p[pair[1]] == nil && p[pair[0]] != nil {
				p[pair[1]] = p[pair[0]]
				delete(p, pair[0])
			}
		}
		if r.DateAttachment {
			v := oneMap(p["WFDate"])
			text := oneMap(v["Value"])
			refs := oneMap(text["attachmentsByRange"])
			if v["WFSerializationType"] == "WFTextTokenString" && text["string"] == "\ufffc" && len(refs) == 1 && refs["{0, 1}"] != nil {
				p["WFDate"] = map[string]any{"WFSerializationType": "WFTextTokenAttachment", "Value": refs["{0, 1}"]}
			}
		}
		// Legacy uses 0/2 for before/after. Both codecs carry a WFDate.
		switch fmt.Sprint(p["WFCondition"]) {
		case "0":
			if r.DateOrdinal {
				p["WFCondition"] = 1001
			}
		case "2":
			if r.DateOrdinal {
				p["WFCondition"] = 1000
			}
		case "1000":
			if !r.DateOrdinal {
				p["WFCondition"] = 2
			}
		case "1001":
			if !r.DateOrdinal {
				p["WFCondition"] = 0
			}
		}
	}
	if r.AttributedTitle {
		if v := oneMap(p["WFMenuItemAttributedTitle"]); v["WFSerializationType"] == "WFTextTokenString" {
			p["WFMenuItemAttributedTitle"] = v["Value"]
		}
	}
	if len(r.PlainTitles) > 0 {
		items, _ := p["WFMenuItems"].([]any)
		for _, i := range r.PlainTitles {
			if i >= 0 && i < len(items) {
				if v, ok := oneMap(items[i])["WFValue"].(string); ok {
					items[i] = v
				}
			}
		}
	}
	if r.NilComparison {
		v := oneMap(p["WFConditionalActionString"])
		if v["WFSerializationType"] == "WFDictionaryFieldValue" && len(oneMap(v["Value"])) == 0 {
			p["WFConditionalActionString"] = map[string]any{}
		}
	}
	if r.PlainList {
		items, _ := p["WFItems"].([]any)
		for i, item := range items {
			switch v := oneMap(item)["WFValue"].(type) {
			case string:
				items[i] = v
			case map[string]any:
				if text := oneMap(v["Value"]); len(text) == 1 && text["string"] != nil {
					items[i] = text["string"]
				}
			}
		}
	}
	if r.PlainOutput {
		v := oneMap(p["WFOutput"])
		m := oneMap(v["Value"])
		if v["WFSerializationType"] == "WFTextTokenString" && len(m) == 1 && m["string"] != nil {
			p["WFOutput"] = m["string"]
		}
	}
	for _, key := range []string{"WFInput", "WFMathOperand"} {
		if key == "WFInput" && !r.MathInputToken || key == "WFMathOperand" && !r.MathOperandToken {
			continue
		}
		m := oneMap(p[key])
		if m["WFSerializationType"] == "WFTextTokenAttachment" {
			p[key] = map[string]any{"WFSerializationType": "WFTextTokenString", "Value": map[string]any{"string": "\ufffc", "attachmentsByRange": map[string]any{"{0, 1}": m["Value"]}}}
		}
	}
	if r.InputText {
		switch p["WFInput"].(type) {
		case int64, uint64, float64:
			p["WFInput"] = fmt.Sprint(p["WFInput"])
		}
	}
	if value := comparisonValue(p); r.TextCoercion && value != nil && value["Aggrandizements"] == nil && p["WFConditionalActionString"] != nil {
		value["Aggrandizements"] = []any{map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFStringContentItem"}}
	}
	if r.NumericToken && p["WFNumberValue"] == nil && oneMap(p["WFConditionalActionString"])["WFSerializationType"] == "WFTextTokenString" {
		p["WFNumberValue"] = p["WFConditionalActionString"]
		delete(p, "WFConditionalActionString")
	}
	if value := comparisonValue(p); value != nil && p["WFNumberValue"] != nil {
		ag, _ := value["Aggrandizements"].([]any)
		if r.NumericInput == "plain" && len(ag) == 1 && oneMap(ag[0])["CoercionItemClass"] == "WFNumberContentItem" {
			delete(value, "Aggrandizements")
		}
		if r.NumericInput == "number" && len(ag) == 0 {
			value["Aggrandizements"] = []any{map[string]any{"Type": "WFCoercionVariableAggrandizement", "CoercionItemClass": "WFNumberContentItem"}}
		}
	}
	if r.IntegerHigh {
		if n, ok := p["WFAnotherNumber"].(float64); ok && float64(int64(n)) == n {
			p["WFAnotherNumber"] = int64(n)
		}
	}
	if r.SimpleMenu {
		items, _ := p["WFMenuItems"].([]any)
		for i, item := range items {
			if v, ok := oneMap(item)["WFValue"].(string); ok {
				items[i] = v
			}
		}
	}
	if r.PlainArm {
		delete(p, "WFMenuItemAttributedTitle")
	}
	if r.RepeatReal {
		restoreReal(p, "WFRepeatCount")
	}
}

// Menu display titles accompany the token text. Reconstruct both historical
// spellings from the live attachments, so edits never replay a stale title.
func importMenuTitle(attributed map[string]any, braced bool) (string, bool) {
	text, ok := attributed["string"].(string)
	if !ok {
		return "", false
	}
	refs := oneMap(attributed["attachmentsByRange"])
	var out strings.Builder
	pos := 0
	for _, r := range text {
		key := fmt.Sprintf("{%d, 1}", pos)
		pos += utf16.RuneLen(r)
		if r != '\ufffc' {
			out.WriteRune(r)
			continue
		}
		ref := oneMap(refs[key])
		label := strVal(ref["Type"])
		switch label {
		case "Variable":
			label = strVal(ref["VariableName"])
			if braced {
				label = "@" + label
			}
		case "DeviceDetails":
			label = "Device Details"
			if braced {
				label = "Device"
			}
			if chain, ok := ref["Aggrandizements"].([]any); ok && len(chain) == 1 {
				property := strVal(oneMap(chain[0])["PropertyName"])
				if braced {
					label += "['" + property + "']"
				} else {
					label += " (" + property + ")"
				}
			}
		case "Clipboard", "CurrentDate":
		default:
			return "", false
		}
		if braced {
			label = "{" + label + "}"
		}
		out.WriteString(label)
	}
	return out.String(), true
}
