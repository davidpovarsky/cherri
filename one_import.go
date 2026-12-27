package main

import (
	"encoding/base64"
	"fmt"
	"strings"

	a "github.com/electrikmilk/cherri/internal/language/analysis/one"
	"github.com/electrikmilk/cherri/internal/language/convert"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/shortcutcompare"
	"howett.net/plist"
)

func importOne(doc *NativeShortcutDocument, path, fidelity string) (*ImportResult, error) {
	result := &ImportResult{Document: doc, OutputPath: path, Mode: "one", Fidelity: fidelity}
	refuse := func(i int, reason string) (*ImportResult, error) {
		id := "workflow"
		if i >= 0 && i < len(doc.Actions) {
			id = doc.Actions[i].Identifier
		}
		return nil, fmt.Errorf("One import action %d (%s): %s. Use import --mode=v2 --fidelity=lossless", i+1, id, reason)
	}
	if doc.ControlFlowViolation != nil {
		return refuse(doc.ControlFlowViolation.ActionIndex, doc.ControlFlowViolation.Message)
	}
	if !doc.HasActionsKey || !doc.ControlFlowValid {
		return refuse(0, "invalid workflow control graph")
	}
	rows := make([]convert.NativeRow, len(doc.Actions))
	for i, r := range doc.Actions {
		if r.UUID != "" && doc.ProducerUUIDIndex[r.UUID] != i {
			return refuse(i, "duplicate producer UUID")
		}
		for _, ref := range r.ReferencedUUIDs {
			if j, ok := doc.ProducerUUIDIndex[ref]; !ok || j >= i {
				return refuse(i, "reference has no preceding producer")
			}
		}
		rows[i] = convert.NativeRow{Identifier: r.Identifier, Params: r.Parameters, UUID: r.UUID, Name: r.CustomOutputName, Group: r.GroupingIdentifier}
	}
	if len(rows) == 0 && fidelity != "lossless" {
		return refuse(0, "empty workflow has no executable One statement")
	}
	var layout *oneLayout
	var archive string
	if fidelity == "lossless" {
		b, err := plist.Marshal(doc.RawRoot, plist.BinaryFormat)
		if err != nil {
			return nil, err
		}
		archive = "native.workflow(\"" + base64.StdEncoding.EncodeToString(b) + "\")\n"
	} else {
		plan, err := PlanHybridImportForMode(doc, "v2")
		if err != nil {
			return refuse(0, err.Error())
		}
		result.Plan = &HybridImportPlan{VerificationMode: "one", SourceHash: doc.SourceHash, SourceFormat: doc.SourceFormat, ControlFlowValid: true, TotalActions: len(rows), ReasonCounts: map[string]int{}}
		for i, d := range plan.Decisions {
			rows[i].Variant = d.ChosenDefinitionID
		}
		layout = layoutFor(doc)
	}
	exact := map[int]string{}
	noInline := map[int]bool{}
	for {
		d := convert.NativeDraft{Draft: convert.Draft{Text: archive}}
		var sidecar []byte
		var sidePath string
		if layout != nil {
			var err error
			d, err = convert.WriteNative(rows, exact, noInline)
			if e, ok := err.(convert.Problem); ok {
				return refuse(e.Line-1, e.Reason)
			}
			if err != nil {
				return nil, err
			}
			for i := range rows {
				layout.Rows[i].Exact = d.Exact[i] != ""
				layout.Rows[i].Reason = d.Exact[i]
				layout.Rows[i].ExplicitLabels = exact[i] == "exact reference envelope"
			}
			layout.SourceHash = oneDigest([]byte(d.Text))
			sidecar, err = plist.Marshal(layout, plist.BinaryFormat)
			if err != nil {
				return nil, err
			}
			digest := oneDigest(sidecar)
			sidePath = layoutPath(path, digest)
			d.Text = oneImportMarker + digest + "\n" + d.Text
		}
		verified := layout
		if sidePath != "" {
			_, body, _ := strings.Cut(d.Text, "\n")
			var err error
			verified, err = decodeLayout(sidecar, body)
			if err != nil {
				return refuse(0, err.Error())
			}
		}
		tree := a.Parse(source.NewFile(source.DocumentID(path), path, 1, d.Text))
		data, _, issues := compileOneLayout(tree, BuildProfileRelease, verified)
		failed := -1
		reason := ""
		if len(issues) > 0 {
			reason = issues[0].Message
			failed = d.Original(issues[0].Span.Start.Line-1) - 1
			var index int
			if _, err := fmt.Sscanf(reason, "action %d", &index); err == nil {
				failed = index - 1
			}
		} else {
			actual, err := DecodeNativeShortcutDocument(data)
			if err != nil {
				return refuse(0, err.Error())
			}
			if plistValuesStrictlyEqual(actual.RawRoot, doc.RawRoot) {
				if !shortcutcompare.CompareDocumentsStrict(readableActionGraph(doc.RawRoot), readableActionGraph(actual.RawRoot)).Equal {
					return refuse(0, "strict graph comparison failed")
				}
				if sidePath != "" {
					if path == sidePath {
						return nil, fmt.Errorf("source and sidecar paths conflict")
					}
					if err = atomicWriteFile(sidePath, sidecar, 0600); err != nil {
						return nil, err
					}
				}
				if err = atomicWriteFile(path, []byte(d.Text), 0644); err != nil {
					return nil, err
				}
				if plan := result.Plan; plan != nil {
					for i, row := range rows {
						choice := HybridActionDecision{ActionIndex: i, AppleIdentifier: row.Identifier, Classification: "NATURAL_VERIFIED", ReasonCode: "ONE_TREE_VERIFIED", RegionGroupID: row.Group}
						if cause := d.Exact[i]; cause != "" {
							choice.Classification = "EXACT_NATIVE_FALLBACK"
							choice.ReasonCode = cause
							plan.ExactNativeCount++
						} else {
							plan.NaturalVerifiedCount++
						}
						plan.Decisions = append(plan.Decisions, choice)
						plan.ReasonCounts[choice.ReasonCode]++
					}
				}
				result.FinalSource = d.Text
				return result, nil
			}
			reason = "typed wire tree changed"
			retry := false
			for i, r := range actual.Actions {
				if i >= len(rows) {
					break
				}
				if !plistValuesStrictlyEqual(r.RawAction, doc.Actions[i].RawAction) {
					failed = i
					if d.Inlined[i] {
						noInline[i] = true
						retry = true
					} else if d.Exact[i] == "" {
						exact[i] = reason
						retry = true
					} else if exact[i] != "exact reference envelope" {
						exact[i] = "exact reference envelope"
						retry = true
					}
				}
			}
			if layout != nil && retry {
				continue
			}
		}
		if layout == nil || failed < 0 || failed >= len(rows) {
			return refuse(max(0, failed), reason)
		}
		if len(issues) > 0 && issues[0].Code == "E_ONE_UNREACHABLE" && failed > 0 {
			for i := failed - 1; i >= 0; i-- {
				if d.Exact[i] == "" && (rows[i].Identifier == "is.workflow.actions.exit" || rows[i].Identifier == "is.workflow.actions.output") {
					failed = i
					break
				}
			}
		}
		if d.Inlined[failed] {
			noInline[failed] = true
			continue
		}
		if d.Exact[failed] != "" {
			// A raw consumer may depend on a binding hidden by an
			// inferred scope. Retry the scope before touching adjacent calls.
			changed := false
			for i, r := range rows {
				if r.Group != "" && d.Exact[i] == "" {
					exact[i] = "scope conflict"
					changed = true
				}
			}
			if !changed {
				if len(issues) == 0 {
					return refuse(failed, reason)
				}
				return refuse(failed, issues[0].Code+" "+reason)
			}
		} else {
			exact[failed] = issues[0].Code
			if len(rows) > 40 && issues[0].Code != "E_ONE_UNREACHABLE" && issues[0].Code != "E_ONE_NUMBER" {
				for i, r := range rows {
					if sameImportShape(r, rows[failed]) {
						exact[i] = issues[0].Code
					}
				}
			}
		}
	}
}

// Batch repeated failures in generated workflows only for matching wire
// shapes. Text literals, interpolations and attachment inputs differ.
func sameImportShape(a, b convert.NativeRow) bool {
	if a.Identifier != b.Identifier || len(a.Params) != len(b.Params) {
		return false
	}
	for key, v := range a.Params {
		w, ok := b.Params[key]
		if !ok {
			return false
		}
		if key == "WFControlFlowMode" || key == "WFCondition" {
			if fmt.Sprint(v) != fmt.Sprint(w) {
				return false
			}
		}
		if fmt.Sprintf("%T", v) != fmt.Sprintf("%T", w) {
			return false
		}
		if m, ok := v.(map[string]any); ok {
			n := w.(map[string]any)
			if fmt.Sprint(m["WFSerializationType"]) != fmt.Sprint(n["WFSerializationType"]) {
				return false
			}
		}
	}
	return true
}
