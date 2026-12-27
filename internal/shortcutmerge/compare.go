package shortcutmerge

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/electrikmilk/cherri/internal/shortcutcompare"
	"github.com/google/uuid"
	"howett.net/plist"
)

// Change uses one-based positions. An absent position means no counterpart.
type Change struct {
	Action string `json:"action"`
	A      int    `json:"a,omitempty"`
	B      int    `json:"b,omitempty"`
}
type Comparison struct {
	OnlyA   []Change `json:"onlyA"`
	OnlyB   []Change `json:"onlyB"`
	Changed []Change `json:"changed"`
	Moved   []Change `json:"moved"`
}

func (c Comparison) String() string {
	var b strings.Builder
	for _, section := range []struct {
		name  string
		items []Change
	}{{"Only in A", c.OnlyA}, {"Only in B", c.OnlyB}, {"Changed", c.Changed}, {"Moved", c.Moved}} {
		fmt.Fprintf(&b, "%s (%d)\n", section.name, len(section.items))
		for _, item := range section.items {
			if item.A > 0 {
				fmt.Fprintf(&b, "  A%d", item.A)
			}
			if item.B > 0 {
				fmt.Fprintf(&b, "  B%d", item.B)
			}
			fmt.Fprintf(&b, "  %q\n", item.Action)
		}
	}
	return b.String()
}

type candidate struct {
	action      dict
	kind, shape string
	match       int
}

func candidates(root dict) ([]candidate, error) {
	var raw, ok = root[actions].([]any)
	if !ok {
		return nil, errors.New("compare requires two workflow action arrays")
	}
	var out = make([]candidate, len(raw))
	var seen = map[string]bool{}
	for i, v := range raw {
		var a = maps.Clone(obj(v))
		if str(a[identifier]) == "" {
			return nil, fmt.Errorf("missing action identifier at %d", i+1)
		}
		var f = maps.Clone(obj(a[params]))
		if f == nil {
			if a[params] != nil {
				return nil, fmt.Errorf("invalid action parameters at %d", i+1)
			}
			f = dict{}
		}
		a[params] = f
		if id := str(f["UUID"]); id != "" {
			if seen[id] {
				return nil, fmt.Errorf("ambiguous duplicate UUID at action %d", i+1)
			}
			seen[id] = true
		}
		// An installed workflow name remains semantic. The compiler gives its
		// modern reference a fresh placeholder identifier on each build.
		if a[identifier] == run {
			if _, err := target(f); err == nil && obj(f["WFWorkflow"]) != nil {
				var w = maps.Clone(obj(f["WFWorkflow"]))
				delete(w, "workflowIdentifier")
				f["WFWorkflow"] = w
			}
		}
		if err := walk(a, func(dict) error { return nil }); err != nil {
			return nil, fmt.Errorf("invalid action %d: %w", i+1, err)
		}
		var shape = obj(rewrite(a, nil, ""))
		delete(obj(shape[params]), "UUID")
		var data, err = plist.Marshal(shape, plist.BinaryFormat)
		if err != nil {
			return nil, fmt.Errorf("cannot compare action %d", i+1)
		}
		out[i] = candidate{action: a, kind: fmt.Sprintf("%s/%d", a[identifier], integer(f["WFControlFlowMode"])), shape: string(data), match: -1}
	}
	return out, nil
}

// Compare aligns equal action shapes first, then changed instances of the
// same action kind. The existing strict comparator sees the complete aligned
// graph, so an ID rename is harmless but a change of producer is visible.
func Compare(left, right dict) (Comparison, error) {
	var c = Comparison{[]Change{}, []Change{}, []Change{}, []Change{}}
	var a, err = candidates(left)
	if err != nil {
		return c, err
	}
	var b, errB = candidates(right)
	if errB != nil {
		return c, errB
	}
	for _, selectKey := range []func(candidate) string{func(x candidate) string { return x.shape }, func(x candidate) string { return x.kind }} {
		var queues = map[string][]int{}
		for j, y := range b {
			if y.match < 0 {
				k := selectKey(y)
				queues[k] = append(queues[k], j)
			}
		}
		for i, x := range a {
			if x.match >= 0 {
				continue
			}
			var k = selectKey(x)
			if q := queues[k]; len(q) > 0 {
				a[i].match = q[0]
				b[q[0]].match = i
				queues[k] = q[1:]
			}
		}
	}
	var aa, bb []any
	var pairs []Change
	for i, x := range a {
		var item = Change{Action: redact(str(x.action[identifier])), A: i + 1, B: x.match + 1}
		if x.match < 0 {
			c.OnlyA = append(c.OnlyA, item)
			continue
		}
		var y = b[x.match]
		// The absence of an unused producer ID is also immaterial. Give
		// both matched rows a producer so only actual consumers can differ.
		for _, record := range []candidate{x, y} {
			var fields = obj(record.action[params])
			if _, exists := fields["UUID"]; !exists {
				fields["UUID"] = uuid.NewString()
			}
		}
		pairs = append(pairs, item)
		aa = append(aa, x.action)
		bb = append(bb, y.action)
	}
	for j, y := range b {
		if y.match < 0 {
			c.OnlyB = append(c.OnlyB, Change{Action: redact(str(y.action[identifier])), B: j + 1})
		}
	}
	// Preserve removed producers in the comparison scope without pairing
	// them with new producers. Otherwise equal raw IDs can hide rewired edges.
	for _, x := range a {
		if x.match < 0 {
			aa = append(aa, x.action)
			bb = append(bb, dict{})
		}
	}
	for _, x := range b {
		if x.match < 0 {
			bb = append(bb, x.action)
			aa = append(aa, dict{})
		}
	}
	var differences = shortcutcompare.CompareDocumentsStrict(dict{actions: aa}, dict{actions: bb})
	var changed = make([]bool, len(pairs))
	for _, diff := range differences.Differences {
		var i int
		if _, err := fmt.Sscanf(diff.Path, actions+"[%d]", &i); err != nil {
			return c, errors.New("cannot locate graph difference")
		}
		if i < len(pairs) {
			changed[i] = true
		}
	}
	var moved = displaced(pairs)
	for i, pair := range pairs {
		if changed[i] {
			c.Changed = append(c.Changed, pair)
		}
		if moved[i] {
			c.Moved = append(c.Moved, pair)
		}
	}
	return c, nil
}

// Keep a longest increasing subsequence of destinations. Inserting or
// deleting one action must not report every following action as moved.
func displaced(pairs []Change) []bool {
	var ends, positions []int
	var prev = make([]int, len(pairs))
	var moved = make([]bool, len(pairs))
	for i, p := range pairs {
		var k, _ = slices.BinarySearch(ends, p.B)
		prev[i] = -1
		if k > 0 {
			prev[i] = positions[k-1]
		}
		if k == len(ends) {
			ends = append(ends, p.B)
			positions = append(positions, i)
		} else {
			ends[k] = p.B
			positions[k] = i
		}
		moved[i] = true
	}
	if len(positions) > 0 {
		for i := positions[len(positions)-1]; i >= 0; i = prev[i] {
			moved[i] = false
		}
	}
	return moved
}
