package shortcutmerge

import (
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

const comment = prefix + "comment"

// Insertion describes a boundary in the original main body. If applies to
// the whole ordered batch. An empty If means unconditional execution.
type Insertion struct {
	At, Marker, If string
}

type insertPoint struct {
	index   int
	restore int
	result  string
	code    int
	operand any
}

func (p *plan) locate() error {
	if p.Mode != "insert" {
		if p.Insert != (Insertion{}) {
			return errors.New("placement and condition require insert mode")
		}
		return nil
	}
	if len(p.modules) < 2 {
		return errors.New("insert requires a main shortcut and one or more modules")
	}
	var main = p.modules[0]
	var point = &insertPoint{restore: -1}
	p.point = point
	switch p.Insert.At {
	case "start":
	case "end":
		point.index = len(main.body)
	case "after":
		var matches int
		for i, item := range main.body {
			var a = obj(item)
			if a[identifier] != comment {
				continue
			}
			for _, q := range main.slots[i] {
				if q["ParameterKey"] == "WFCommentActionText" {
					return errors.New("an import question can change the marker comment")
				}
			}
			if obj(a[params])["WFCommentActionText"] == p.Insert.Marker {
				matches++
				point.index = i + 1
			}
		}
		if matches != 1 {
			return fmt.Errorf("expected exactly one matching literal Comment, found %d", matches)
		}
	default:
		return errors.New("insert requires --at start, end or after with comment text")
	}
	if p.Insert.At != "after" && p.Insert.Marker != "" {
		return errors.New("marker text requires --at after")
	}
	switch p.Insert.If {
	case "":
	case "has-input":
		point.code = 100
	case "no-input":
		point.code = 101
	default:
		if v, ok := strings.CutPrefix(p.Insert.If, "input-is="); ok && v != "" {
			point.code, point.operand = 4, v
		} else {
			return errors.New("condition must be has-input, no-input or input-is=TEXT")
		}
	}
	var depth int
	for _, item := range main.body[:point.index] {
		var a = obj(item)
		if depth == 0 && (a[identifier] == prefix+"output" || a[identifier] == prefix+"exit") {
			return errors.New("insertion follows an unconditional Stop or Output")
		}
		switch integer(obj(a[params])["WFControlFlowMode"]) {
		case 0:
			depth++
		case 2:
			depth--
		}
	}
	// Comments pass through the previous result. Recover it after the calls
	// so even a last-position insertion does not change main's output.
	for i := point.index - 1; i >= 0; i-- {
		var a = obj(main.body[i])
		var f = obj(a[params])
		if a[identifier] == comment {
			continue
		}
		if a[identifier] == prefix+"nothing" || f[group] != nil && integer(f["WFControlFlowMode"]) != 2 {
			break
		}
		point.restore = i
		point.result = str(f["UUID"])
		if point.result == "" {
			switch a[identifier] {
			case text, prefix + "number", prefix + "getvariable", prefix + "setvariable", prefix + "list", prefix + "dictionary", run, condition, menu, prefix + "repeat.count", prefix + "repeat.each":
				point.result = uuid.NewString()
			default:
				return errors.New("cannot safely restore the previous action result without a UUID")
			}
		}
		break
	}
	p.report.Warnings = append(p.report.Warnings, fmt.Sprintf("Insert after %d main actions. Modules run in order with no input. Their results are discarded and the main result is restored. A branch or Stop can skip this point.", point.index))
	if point.code != 0 {
		p.report.Warnings = append(p.report.Warnings, "The condition on main Shortcut Input guards the complete insertion.")
	}
	return nil
}

func (b *builder) insert(p *plan) {
	var point = p.point
	var guard string
	if point.code != 0 {
		guard = b.start(point.code, point.operand)
	}
	for _, m := range p.modules[1:] {
		if m.detail.Method == "SPLICE" {
			b.copyBody(m, "", nil)
		} else {
			var fields = dict{}
			b.selfCall(fields, m)
			b.add(run, fields)
		}
	}
	if guard != "" {
		b.end(guard)
	}
	if point.result != "" {
		b.add(prefix+"getvariable", dict{"WFVariable": output(point.result)})
	} else {
		b.add(prefix+"nothing", dict{})
	}
}

func (b *builder) selfCall(f dict, m *module) {
	var id = uuid.NewString()
	b.add(text, dict{"UUID": id, "WFTextActionText": envelope(m.marker, f["WFInput"])})
	f["WFWorkflow"] = dict{"isSelf": true, "workflowName": b.name}
	f["WFInput"] = output(id)
}
