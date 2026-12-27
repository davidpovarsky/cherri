package shortcutmerge

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// Each detail owns its source coordinates. Indices are one-based in reports,
// including target indices in the output array of the same kind.
type Origin struct {
	Kind    string `json:"kind"`
	Index   int    `json:"index,omitempty"`
	Key     string `json:"key,omitempty"`
	Status  string `json:"status"`
	Targets []int  `json:"targets,omitempty"`
	Reason  string `json:"reason,omitempty"`
}

type coverage struct {
	actions, questions, triggers, keys int
}

func (c coverage) String() string {
	return fmt.Sprintf("Complete: source actions %d, questions %d, triggers %d, top-level keys %d.", c.actions, c.questions, c.triggers, c.keys)
}

func (m *module) record(kind string, i int, targets []int, reason string) {
	var status = "kept"
	if reason != "" {
		status = "rewritten"
	}
	m.detail.Origins = append(m.detail.Origins, Origin{Kind: kind, Index: i + 1, Status: status, Targets: targets, Reason: reason})
}

// Reconcile against the decoded bytes. A missing map entry must never
// silently resolve to the first output position via Go's zero value.
func (p *plan) audit(b *builder, root dict) error {
	p.report.Completeness = ""
	var body = list(root[actions])
	var qs = list(root[questions])
	var ts = list(root["WFWorkflowTriggers"])
	var totals coverage
	var expected coverage
	var claimed = make([]bool, len(body))
	var splices = map[*module][]int{}
	for i, a := range b.generated {
		if a[identifier] == condition && unsafeComparison(obj(a[params]), func(any) bool { return false }) {
			return errors.New("unsafe generated numeric comparison on Shortcut Input")
		}
		if i < 0 || i >= len(body) || !equivalent(a, body[i]) {
			return errors.New("incomplete merge: generated action missing or changed")
		}
		claimed[i] = true
	}
	if len(p.modules) != len(p.Inputs) {
		return errors.New("incomplete merge: missing source document")
	}
	for _, in := range p.Inputs {
		expected.actions += len(list(in.Root[actions]))
		expected.questions += len(list(in.Root[questions]))
		expected.triggers += len(list(in.Root["WFWorkflowTriggers"]))
		expected.keys += len(in.Root)
	}
	for _, m := range p.modules {
		for i, child := range m.calls {
			if child.detail.Method == "SPLICE" {
				if pos, ok := b.indices[m][i]; ok {
					splices[child] = append(splices[child], pos+1)
				}
			}
		}
	}
	for n, m := range p.modules {
		var ids = b.renames[m]
		m.detail.Origins = nil
		for i := range m.body {
			if p.Mode == "embed" && m.detail.Method == "SPLICE" {
				var sites = splices[m]
				if len(sites) == 0 || len(sites) != m.detail.Calls || i != 0 {
					return fmt.Errorf("incomplete merge: input %d missing splice sites", n+1)
				}
				slices.Sort(sites)
				m.record("action", i, sites, "literal copied to each call site using the caller's identity")
			} else {
				var pos, ok = b.indices[m][i]
				if !ok || pos < 0 || pos >= len(body) || claimed[pos] {
					return fmt.Errorf("incomplete merge: input %d action %d has no unique destination", n+1, i+1)
				}
				claimed[pos] = true
				var origin, err = p.verifyAction(b, m, i, pos, body)
				if err != nil {
					return fmt.Errorf("incomplete merge: input %d action %d: %w", n+1, i+1, err)
				}
				m.detail.Origins = append(m.detail.Origins, origin)
			}
			totals.actions++
		}
		for i, raw := range list(m.Root[questions]) {
			var wanted = obj(rewrite(raw, ids, m.inputID))
			var dest, ok = b.indices[m][integer(wanted["ActionIndex"])]
			wanted["ActionIndex"] = dest
			if !ok || totals.questions >= len(qs) || !equivalent(wanted, qs[totals.questions]) {
				return fmt.Errorf("incomplete merge: input %d question %d lost its target or value", n+1, i+1)
			}
			var why string
			if !equivalent(raw, wanted) {
				why = fmt.Sprintf("relocated to output action %d with local references", dest+1)
			}
			totals.questions++
			m.record("question", i, []int{totals.questions}, why)
		}
		for i, raw := range list(m.Root["WFWorkflowTriggers"]) {
			if n != 0 || i >= len(ts) || !equivalent(raw, ts[i]) {
				return fmt.Errorf("incomplete merge: input %d trigger %d lost or changed", n+1, i+1)
			}
			totals.triggers++
			m.record("trigger", i, []int{i + 1}, "")
		}
		for i, k := range slices.Sorted(maps.Keys(m.Root)) {
			var origin, err = p.headerOrigin(n, k, root)
			if err != nil {
				return fmt.Errorf("incomplete merge: input %d: %w", n+1, err)
			}
			// A key may look like a secret. Its sorted position stays unique even after redaction.
			origin.Index = i + 1
			m.detail.Origins = append(m.detail.Origins, origin)
			totals.keys++
		}
	}
	if expected != totals || totals.questions != len(qs) || totals.triggers != len(ts) || slices.Contains(claimed, false) {
		return errors.New("incomplete merge: unmatched source or destination")
	}
	p.report.Completeness = totals.String()
	return nil
}

func (p *plan) verifyAction(b *builder, m *module, i, pos int, body []any) (Origin, error) {
	var origin = Origin{Kind: "action", Index: i + 1, Status: "kept", Targets: []int{pos + 1}}
	var want = obj(rewrite(m.body[i], b.renames[m], m.inputID))
	var f = obj(want[params])
	if id := str(f["UUID"]); id != "" {
		f["UUID"] = b.renames[m][id]
	}
	if p.point != nil && m == p.modules[0] && i == p.point.restore {
		if f == nil {
			f = dict{}
			want[params] = f
		}
		f["UUID"] = p.point.result
	}
	if child := m.calls[i]; child != nil {
		origin.Status = "replaced"
		if child.detail.Method == "SPLICE" {
			origin.Reason = "static call replaced by literal Text from " + child.detail.Name
			want[identifier] = text
			f["WFTextActionText"] = obj(obj(child.body[0])[params])["WFTextActionText"]
			delete(f, "WFInput")
			delete(f, "WFWorkflow")
		} else {
			origin.Reason = "static call replaced by isolated self-call to " + child.detail.Name
			var carrier = obj(b.generated[pos-1])
			var fields = obj(carrier[params])
			if carrier[identifier] != text || str(fields["UUID"]) == "" || !equivalent(fields["WFTextActionText"], envelope(child.marker, f["WFInput"])) {
				return origin, errors.New("lost call envelope")
			}
			origin.Targets = []int{pos, pos + 1}
			f["WFWorkflow"] = dict{"isSelf": true, "workflowName": p.Name}
			f["WFInput"] = output(str(fields["UUID"]))
		}
		delete(f, "isSelf")
		delete(f, "WFWorkflowName")
	} else if !equivalent(want, m.body[i]) {
		origin.Status = "rewritten"
		origin.Reason = "remapped local identities, references or Shortcut Input"
		if p.point != nil && m == p.modules[0] && i == p.point.restore {
			origin.Reason = "assigned output identity to restore main result"
		}
	}
	if !equivalent(want, body[pos]) {
		return origin, errors.New("unexpected action or parameter change")
	}
	return origin, nil
}

func (p *plan) headerOrigin(n int, k string, root dict) (Origin, error) {
	var o = Origin{Kind: "key", Key: redact(k), Status: "kept"}
	var v = p.modules[n].Root[k]
	var out, exists = root[k]
	if exists && equivalent(v, out) {
		return o, nil
	}
	o.Status = "rewritten"
	switch k {
	case actions, questions:
		if exists && list(out) != nil {
			o.Reason = "assembled from individually audited entries"
			return o, nil
		}
	case "WFWorkflowName":
		if out == p.Name {
			o.Reason = "installed name of merged shortcut"
			return o, nil
		}
	case "WFWorkflowHasShortcutInputVariables":
		if n > 0 && !exists && v == false {
			o.Status = "replaced"
			o.Reason = "entry point defaults to no input references"
			return o, nil
		}
		if out == true {
			o.Reason = "enabled for dispatch, guard or input references"
			return o, nil
		}
	case "WFWorkflowClientVersion", "WFWorkflowMinimumClientVersion", "WFWorkflowMinimumClientVersionString":
		if higher, err := newerVersion(out, v); err == nil && (higher || fmt.Sprint(out) == fmt.Sprint(v)) {
			o.Reason = "highest client version requirement"
			return o, nil
		}
	case inputs, outputs, "WFWorkflowIcon", "WFWorkflowTypes", "WFWorkflowHasOutputFallback", "WFQuickActionSurfaces", "WFWorkflowNoInputBehavior", "WFWorkflowTriggers":
		if n > 0 && (k != "WFWorkflowTriggers" || empty(v)) {
			o.Status = "replaced"
			o.Reason = "entry point owns launch, input, output and appearance settings"
			return o, nil
		}
	}
	return o, errors.New("top-level field missing or unexpectedly changed")
}
