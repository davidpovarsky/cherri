package shortcutmerge

import (
	"fmt"
	"maps"
	"regexp"
	"slices"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/google/uuid"
)

func action(id string, f dict) dict { return dict{identifier: id, params: f} }
func attachment(ref dict) dict {
	return dict{"WFSerializationType": "WFTextTokenAttachment", "Value": ref}
}
func output(id string) dict { return attachment(dict{"Type": "ActionOutput", "OutputUUID": id}) }
func shortcutInput() dict {
	return attachment(dict{"Type": "ExtensionInput", "OutputName": "ShortcutInput"})
}

type builder struct {
	name        string
	generated   map[int]dict
	body, setup []any
	renames     map[*module]map[string]string
	indices     map[*module]map[int]int
}

func (b *builder) add(kind string, fields dict) {
	var a = action(kind, fields)
	b.generated[len(b.body)] = a
	b.body = append(b.body, a)
}
func (b *builder) start(code int, value any) string {
	var g = uuid.NewString()
	var input = dict{"Type": "Variable", "Variable": shortcutInput()}
	b.add(condition, backend.BuildIfStart(g, input, code, value, true))
	return g
}
func (b *builder) end(g string) string {
	var id = uuid.NewString()
	b.add(condition, backend.BuildIfEnd(g, id))
	return id
}

func (p *plan) emit(root dict) *builder {
	var b = builder{name: p.Name, generated: map[int]dict{}, setup: []any{}, renames: map[*module]map[string]string{}, indices: map[*module]map[int]int{}}
	// The main document has priority, even though dispatch bodies precede
	// it. Leave opaque actions' identities alone whenever possible.
	var used = map[string]bool{}
	for _, m := range p.modules {
		var ids = map[string]string{}
		b.renames[m] = ids
		for _, raw := range m.body {
			var f = obj(obj(raw)[params])
			for _, k := range []string{"UUID", group} {
				var id = str(f[k])
				if id == "" || ids[id] != "" {
					continue
				}
				var replacement = id
				if used[key(id)] {
					replacement = uuid.NewString()
				}
				ids[id] = replacement
				used[key(replacement)] = true
			}
		}
	}
	if p.Mode == "menu" {
		var titles []string
		for _, m := range p.modules {
			titles = append(titles, m.Title)
		}
		var g = uuid.NewString()
		var start = backend.BuildMenuStart(g, p.Name, titles)
		// Flatten the backend's typed menu entries to the native document shape.
		var items []any
		for _, item := range start["WFMenuItems"].([]backend.WFMenuItem) {
			items = append(items, dict{"WFItemType": item.WFItemType, "WFValue": item.WFValue})
		}
		start["WFMenuItems"] = items
		b.add(menu, start)
		for _, m := range p.modules {
			b.add(menu, backend.BuildMenuCase(g, m.Title))
			if !m.shared {
				var guard = b.start(100, nil)
				b.add(prefix+"exit", dict{})
				b.end(guard)
			}
			b.add(prefix+"nothing", dict{})
			b.copyBody(m, "", nil)
		}
		b.add(menu, backend.BuildMenuEnd(g, uuid.NewString()))
	} else {
		var dispatch []*module
		for _, m := range p.modules {
			if m.detail.Method == "SELF-CALL" {
				m.marker = "cherri-merge-" + uuid.NewString() + "-"
				dispatch = append(dispatch, m)
			}
		}
		if len(dispatch) > 0 {
			var g = b.start(100, nil)
			for _, m := range dispatch {
				b.branch(m)
			}
			b.end(g)
			// Do not let dispatcher results become implicit input to the main body.
			b.add(prefix+"nothing", dict{})
		}
		b.copyBody(p.modules[0], "", p)
	}
	// Preserve the author's question order, even when indices are unsorted.
	for _, m := range p.modules {
		for _, raw := range list(m.Root[questions]) {
			var q = obj(rewrite(raw, b.renames[m], m.inputID))
			q["ActionIndex"] = b.indices[m][integer(q["ActionIndex"])]
			b.setup = append(b.setup, q)
		}
	}
	root[actions] = b.body
	if len(b.setup) > 0 || slices.ContainsFunc(p.modules, func(m *module) bool { return m.Root[questions] != nil }) {
		root[questions] = b.setup
	}
	return &b
}

func (b *builder) branch(m *module) {
	var guard = b.start(8, m.marker)
	var input string
	if m.readsInput {
		// The presence byte distinguishes an empty string from absent input.
		var present = b.start(8, m.marker+"1")
		b.add(prefix+"text.replace", dict{"WFInput": shortcutInput(), "WFReplaceTextFind": "^" + regexp.QuoteMeta(m.marker+"1"), "WFReplaceTextRegularExpression": true, "WFReplaceTextCaseSensitive": true, "WFReplaceTextReplace": ""})
		b.add(condition, backend.BuildIfElse(present))
		b.add(prefix+"nothing", dict{})
		input = b.end(present)
	}
	// Use the If result to capture fallthrough even when the last action is
	// opaque or has no UUID. Stop and Output / Stop Shortcut exit this frame.
	var body = b.start(100, nil)
	b.add(prefix+"nothing", dict{})
	b.copyBody(m, input, nil)
	var result = b.end(body)
	b.add(prefix+"output", dict{"WFOutput": output(result)})
	b.end(guard)
}

func (b *builder) copyBody(m *module, input string, p *plan) {
	var ids = b.renames[m]
	b.indices[m] = map[int]int{}
	m.inputID = input
	for i, raw := range m.body {
		if p != nil && p.point != nil && i == p.point.index {
			b.insert(p)
		}
		var a = obj(rewrite(raw, ids, input))
		var f = obj(a[params])
		if id := str(f["UUID"]); id != "" {
			f["UUID"] = ids[id]
		}
		if p != nil && p.point != nil && i == p.point.restore {
			if f == nil {
				f = dict{}
				a[params] = f
			}
			f["UUID"] = p.point.result
		}
		if child := m.calls[i]; child != nil {
			if child.detail.Method == "SPLICE" {
				a[identifier] = text
				f["WFTextActionText"] = obj(obj(child.body[0])[params])["WFTextActionText"]
				delete(f, "WFInput")
				delete(f, "WFWorkflow")
			} else {
				b.selfCall(f, child)
			}
			delete(f, "isSelf")
			delete(f, "WFWorkflowName")
		}
		b.indices[m][i] = len(b.body)
		b.body = append(b.body, a)
	}
	if p != nil && p.point != nil && p.point.index == len(m.body) {
		b.insert(p)
	}
}

func envelope(marker string, input any) any {
	if input == nil {
		return marker + "0"
	}
	if s, ok := input.(string); ok {
		return marker + "1" + s
	}
	var head = marker + "1"
	// head contains only ASCII, so byte and UTF-16 offsets agree.
	return dict{"WFSerializationType": "WFTextTokenString", "Value": dict{"string": head + "\uFFFC", "attachmentsByRange": dict{fmt.Sprintf("{%d, 1}", len(head)): obj(input)["Value"]}}}
}

// Rewrite reference fields, never arbitrary strings equal to a UUID. Keep
// attributes (including aggrandizements) and app-owned descriptors intact.
func rewrite(v any, ids map[string]string, input string) any {
	switch x := v.(type) {
	case []any:
		var out = make([]any, len(x))
		for i, item := range x {
			out[i] = rewrite(item, ids, input)
		}
		return out
	case dict:
		var out = maps.Clone(x)
		for k, item := range x {
			switch k {
			case "AppIntentDescriptor":
				continue
			case "OutputUUID", group:
				out[k] = ids[str(item)]
			default:
				out[k] = rewrite(item, ids, input)
			}
		}
		if input != "" && x["Type"] == "ExtensionInput" {
			out["Type"] = "ActionOutput"
			out["OutputUUID"] = input
			delete(out, "OutputName")
		}
		return out
	}
	return v
}
