// Package shortcutmerge links decoded, unsigned Shortcut documents without
// narrowing actions or headers to a compiler-specific set of fields.
package shortcutmerge

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
	"howett.net/plist"
)

type dict = map[string]any

const (
	actions    = "WFWorkflowActions"
	params     = "WFWorkflowActionParameters"
	identifier = "WFWorkflowActionIdentifier"
	questions  = "WFWorkflowImportQuestions"
	group      = "GroupingIdentifier"
	inputs     = "WFWorkflowInputContentItemClasses"
	outputs    = "WFWorkflowOutputContentItemClasses"
	prefix     = "is.workflow.actions."
	run        = prefix + "runworkflow"
	menu       = prefix + "choosefrommenu"
	condition  = prefix + "conditional"
	text       = prefix + "gettext"
)

// Input uses the compiler's raw native document. Name is the installed name,
// independent of the file path. Title defaults to Name in menu mode.
type Input struct {
	Name, Title string
	Root        map[string]any
	Bytes       int
}

type Request struct {
	Mode, Name       string
	Inputs           []Input
	AllowSharedInput []string
	Insert           Insertion
}

type module struct {
	Input
	body                                         []any
	detail                                       *Detail
	calls                                        map[int]*module
	slots                                        map[int][]dict
	producers                                    map[string]int
	marker, inputID                              string
	shared                                       bool
	readsInput, reachable, active, needsEnvelope bool
}

type plan struct {
	Request
	modules []*module
	report  Report
	point   *insertPoint
}

// Merge does all validation and serialization in memory, including for checks.
// A refusal returns no artifact and a report suitable for both CLI formats.
func Merge(req Request) (data []byte, report Report, err error) {
	var p = plan{Request: req, report: Report{Mode: req.Mode, Name: redact(req.Name)}}
	defer func() {
		if err != nil {
			p.report.Error = err.Error()
			data = nil
		}
		report = p.report
	}()
	if err = p.prepare(); err != nil {
		return
	}
	var root dict
	if root, err = p.header(); err != nil {
		return
	}
	var b = p.emit(root)
	// Re-read the actual bytes. A lossy plist conversion must not produce a file.
	data, err = plist.Marshal(root, plist.BinaryFormat)
	if err != nil {
		err = errors.New("cannot encode unsigned plist")
		return
	}
	var decoded dict
	if _, err = plist.Unmarshal(data, &decoded); err != nil || !equivalent(root, decoded) {
		err = errors.New("plist round trip changed a value or type")
		return
	}
	if err = p.audit(b, decoded); err != nil {
		return
	}
	p.report.Actions = len(root[actions].([]any))
	p.report.Bytes = len(data)
	return
}

func key(s string) string { return cases.Fold().String(norm.NFC.String(strings.TrimSpace(s))) }
func str(v any) string    { var s, _ = v.(string); return s }
func obj(v any) dict      { var m, _ = v.(dict); return m }
func list(v any) []any    { var a, _ = v.([]any); return a }

func (p *plan) prepare() error {
	if (p.Mode != "menu" && p.Mode != "embed" && p.Mode != "insert") || key(p.Name) == "" || len(p.Inputs) == 0 {
		return errors.New("need menu, embed or insert, a merged name and at least one input")
	}
	var names = map[string]*module{}
	var titles = map[string]bool{}
	for i, in := range p.Inputs {
		if in.Title == "" {
			in.Title = in.Name
		}
		var m = &module{Input: in, body: list(in.Root[actions]), detail: inspect(in), calls: map[int]*module{}, slots: map[int][]dict{}, producers: map[string]int{}}
		p.modules = append(p.modules, m)
		p.report.Inputs = append(p.report.Inputs, m.detail)
		if key(in.Name) == "" || names[key(in.Name)] != nil {
			return fmt.Errorf("input %d has an empty or duplicate shortcut name", i+1)
		}
		if p.Mode == "menu" && (titles[key(in.Title)] || key(in.Title) == "") {
			return fmt.Errorf("input %d has an empty or duplicate menu title", i+1)
		}
		titles[key(in.Title)] = true
		names[key(in.Name)] = m
	}
	for i, m := range p.modules {
		if err := m.validate(); err != nil {
			return fmt.Errorf("input %d: %w", i+1, err)
		}
		p.warnComparisons(i, m)
		switch {
		case p.Mode == "menu":
			m.choose("SPLICE", "one exclusive menu branch with fresh variables")
		case i == 0:
			m.choose("MAIN", "preserve entry point and launch settings")
		default:
			m.strategy()
		}
		for j, a := range m.body {
			if obj(a)[identifier] != run {
				continue
			}
			var name, err = target(obj(obj(a)[params]))
			if err != nil {
				return fmt.Errorf("input %d action %d: %w", i+1, j+1, err)
			}
			var child = names[key(name)]
			if child == nil {
				if key(name) == key(p.Name) {
					return fmt.Errorf("input %d action %d would call the merged shortcut recursively", i+1, j+1)
				}
				m.detail.External = append(m.detail.External, redact(name))
				continue
			}
			if name != child.Name {
				return fmt.Errorf("input %d action %d has an ambiguous case or Unicode name match", i+1, j+1)
			}
			if p.Mode != "embed" {
				return fmt.Errorf("input %d action %d calls another entry or itself; embed dependencies first", i+1, j+1)
			}
			m.calls[j] = child
			child.detail.Calls++
			if value := obj(obj(a)[params])["WFInput"]; value != nil {
				if _, literal := value.(string); !literal {
					// Strategy selection also depends on the call sites.
					child.needsEnvelope = true
				}
			}
		}
	}
	for i, m := range p.modules {
		if p.Mode == "insert" && i > 0 {
			m.detail.Calls = 1
		}
		if m.needsEnvelope && m.detail.Method == "SPLICE" {
			m.choose("SELF-CALL", "preserve evaluation of a caller-supplied Text result")
		}
		if i == 0 || p.Mode != "embed" {
			if err := m.visit(); err != nil {
				return err
			}
		}
	}
	for i, m := range p.modules {
		if !m.reachable {
			return fmt.Errorf("input %d is not reachable from main; check the supplied name", i+1)
		}
		for j, a := range m.body {
			if child := m.calls[j]; child != nil {
				if err := m.checkCall(j, obj(a), child); err != nil {
					return fmt.Errorf("input %d action %d: %w", i+1, j+1, err)
				}
			}
		}
	}
	if err := p.locate(); err != nil {
		return err
	}
	for _, name := range p.AllowSharedInput {
		var m = names[key(name)]
		if m == nil || name != m.Name || m.detail.Method == "MAIN" || m.shared {
			return errors.New("--allow-shared-input must name an exact, distinct module (not the main shortcut)")
		}
		m.shared = true
	}
	return nil
}

func (m *module) choose(s, why string) { m.detail.Method = s; m.detail.Reason = why }
func (m *module) visit() error {
	if m.active {
		return fmt.Errorf("recursive call cycle involving %q", m.detail.Name)
	}
	if m.reachable {
		return nil
	}
	m.active = true
	for j := range m.body {
		if child := m.calls[j]; child != nil {
			if err := child.visit(); err != nil {
				return err
			}
		}
	}
	m.active = false
	m.reachable = true
	return nil
}

func (m *module) strategy() {
	// A literal leaf cannot read a caller's variables, repeat stack or input.
	// A setup slot must have exactly one physical destination even at many calls.
	var reason = "state, control flow, effects or implicit results require a separate invocation"
	if len(m.slots) > 0 {
		reason = "keep one copy of each import question"
	}
	if m.readsInput {
		reason = "bind the child's Shortcut Input independently"
	}
	if len(m.body) == 1 && len(m.slots) == 0 && obj(m.body[0])[identifier] == text {
		var a = obj(m.body[0])
		var fields = obj(a[params])
		_, literal := fields["WFTextActionText"].(string)
		if literal && len(a) == 2 && only(fields, "WFTextActionText", "UUID") {
			m.choose("SPLICE", "single literal Text result without state, inputs or setup slots")
			return
		}
	}
	m.choose("SELF-CALL", reason)
}

func (p *plan) header() (dict, error) {
	var root = maps.Clone(p.modules[0].Root)
	root["WFWorkflowName"] = p.Name
	var self bool
	if p.modules[0].readsInput || p.Insert.If != "" {
		root["WFWorkflowHasShortcutInputVariables"] = true
	}
	for i, m := range p.modules {
		if (i > 0 || p.Mode == "menu") && !empty(m.Root["WFWorkflowTriggers"]) {
			return nil, fmt.Errorf("input %d: triggers cannot be moved into a branch", i+1)
		}
		if i == 0 {
			continue
		}
		if p.Mode != "menu" && !continuing(m.Root["WFWorkflowNoInputBehavior"]) {
			return nil, fmt.Errorf("input %d: child no-input behavior is not Continue", i+1)
		}
		if p.Mode == "menu" && (!sameDefault(root[inputs], m.Root[inputs]) || !sameDefault(root["WFWorkflowNoInputBehavior"], m.Root["WFWorkflowNoInputBehavior"])) {
			return nil, fmt.Errorf("input %d: menu requires matching accepted types and no-input behavior", i+1)
		}
		if !sameDefault(root[outputs], m.Root[outputs]) || !sameDefault(root["WFWorkflowHasOutputFallback"], m.Root["WFWorkflowHasOutputFallback"]) {
			return nil, fmt.Errorf("input %d: incompatible output classes or fallback", i+1)
		}
		for _, k := range slices.Sorted(maps.Keys(m.Root)) {
			var v = m.Root[k]
			switch k {
			case actions, questions, inputs, outputs, "WFWorkflowHasOutputFallback", "WFWorkflowNoInputBehavior", "WFWorkflowTriggers", "WFWorkflowName", "WFWorkflowIcon", "WFQuickActionSurfaces", "WFWorkflowTypes", "WFWorkflowHasShortcutInputVariables":
				// Only the entry point owns launch surfaces and icon.
			case "WFWorkflowClientVersion", "WFWorkflowMinimumClientVersion", "WFWorkflowMinimumClientVersionString":
				if root[k] == nil {
					root[k] = v
					continue
				}
				var newer, err = newerVersion(v, root[k])
				if err != nil {
					return nil, fmt.Errorf("input %d: %w", i+1, err)
				}
				if newer {
					root[k] = v
				}
			default:
				if old, exists := root[k]; exists && !equivalent(old, v) {
					return nil, fmt.Errorf("input %d: conflicting opaque header field", i+1)
				}
				root[k] = v
			}
		}
		if m.detail.Method == "SELF-CALL" {
			self = true
		}
		if p.Mode == "menu" && (m.readsInput || m.Root["WFWorkflowHasShortcutInputVariables"] == true) {
			root["WFWorkflowHasShortcutInputVariables"] = true
		}
	}
	if p.Mode == "menu" {
		for _, m := range p.modules {
			if !m.shared {
				root["WFWorkflowHasShortcutInputVariables"] = true
				break
			}
		}
	}
	if self {
		if !acceptsText(root) {
			return nil, errors.New("main input classes exclude text required for self-call envelopes")
		}
		root["WFWorkflowHasShortcutInputVariables"] = true
		p.report.Warnings = append(p.report.Warnings, "SELF-CALL adds dispatch time and call depth. Keep the installed shortcut name. Only scalar text or absent input can pass, never files or images.")
	}
	// A forged absent-input envelope also runs the body. No flag inside
	// the envelope can prove it came from a self-call.
	for i, m := range p.modules {
		if m.detail.Method == "SELF-CALL" && !m.shared {
			return nil, fmt.Errorf("input %d %q: SELF-CALL refused. Forged shared input can bypass the menu or guard even without arguments. Review the module before using --allow-shared-input NAME", i+1, m.detail.Name)
		}
		if m.shared {
			p.report.Warnings = append(p.report.Warnings, fmt.Sprintf("Warning: input %d %q explicitly allows shared input. Forged SELF-CALL envelopes can bypass the main shortcut, menu or guard. Check permissions inside the module.", i+1, m.detail.Name))
		}
	}
	return root, nil
}

func empty(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case []any:
		return len(x) == 0
	case dict:
		return len(x) == 0
	case bool:
		return !x
	}
	return false
}
func sameDefault(a, b any) bool { return empty(a) && empty(b) || equivalent(a, b) }
func continuing(v any) bool {
	return empty(v) || obj(v)["Name"] == "WFWorkflowNoInputBehaviorContinue" && empty(obj(v)["Parameters"])
}
func acceptsText(root dict) bool {
	return empty(root[inputs]) || slices.Contains(list(root[inputs]), any("WFStringContentItem"))
}
func newerVersion(a, b any) (bool, error) {
	var left, right = strings.Split(fmt.Sprint(a), "."), strings.Split(fmt.Sprint(b), ".")
	var result int
	for i := 0; i < max(len(left), len(right)); i++ {
		var parts [2]uint64
		for j, x := range [][]string{left, right} {
			if i < len(x) {
				var n, err = strconv.ParseUint(x[i], 10, 64)
				if err != nil {
					return false, errors.New("unrecognized client version")
				}
				parts[j] = n
			}
		}
		if result == 0 && parts[0] != parts[1] {
			if parts[0] > parts[1] {
				result = 1
			} else {
				result = -1
			}
		}
	}
	return result > 0, nil
}

// The plist decoder returns unsigned integers for positive values.
func equivalent(a, b any) bool {
	switch v := a.(type) {
	case dict:
		var w, ok = b.(dict)
		return ok && maps.EqualFunc(v, w, equivalent)
	case []any:
		var w, ok = b.([]any)
		return ok && slices.EqualFunc(v, w, equivalent)
	case int, int32, int64, uint, uint32, uint64:
		switch b.(type) {
		case int, int32, int64, uint, uint32, uint64:
			return fmt.Sprint(a) == fmt.Sprint(b)
		}
	}
	return reflect.DeepEqual(a, b)
}
