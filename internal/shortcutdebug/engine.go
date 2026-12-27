/*
 * Copyright (c) Cherri
 */

package shortcutdebug

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	maxSteps    = 50000
	maxLoop     = 2000
	maxDepth    = 60
	maxTextSize = 4 << 20
	maxRunTime  = 4 * time.Second
)

// Step is what one authored action did in one run.
type Step struct {
	Authored  string   `json:"authored,omitempty"`
	SampleKey string   `json:"sampleKey,omitempty"`
	Action    int      `json:"action"`
	Line      int      `json:"line,omitempty"`
	Do        string   `json:"do"`
	Name      string   `json:"name,omitempty"`
	In        string   `json:"in,omitempty"`
	Out       string   `json:"out,omitempty"`
	Type      string   `json:"type,omitempty"`
	Source    string   `json:"source,omitempty"` // empty means simulated
	Note      string   `json:"note,omitempty"`
	Times     int      `json:"times,omitempty"`
	Further   []string `json:"laterOutputs,omitempty"`
}

const (
	sourceSimulated = ""
	sourceSample    = "sample"
	sourceDevice    = "device"
	sourceForced    = "forced"
)

type frame struct {
	listResults, listVars map[string]bool
	lastList, fieldList   bool
	vars                  map[string][]Value
	outputs               map[string][]Value
	input                 []Value
	loops                 []loopState
	last                  []Value
	depth                 int
}

type loopState struct {
	textItems bool
	index     int
	item      []Value
}

type signal int

const (
	signalNone signal = iota
	signalStop
	signalAbort
)

type decision struct {
	action  int
	options []string
	chosen  int
	known   bool // the values settled it, so another option is only a forced check
}

type engine struct {
	outputList bool
	comparison *conversionTrace

	program      *program
	catalog      Catalog
	scenario     Scenario
	now          time.Time
	zone         *time.Location
	forced       map[int]int
	decisions    map[int]*decision
	executed     map[int]bool
	steps        []*Step
	stepByID     map[int]*Step
	effects      []Effect
	visits       []Effect
	hiddenVisits int
	effectIDs    map[int]bool
	shown        []string
	stored       map[string][]Value
	clipboard    []Value
	output       []Value
	answers      int
	mockUses     map[int]int
	usedMocks    map[int]bool
	count        int
	started      time.Time
	findings     []Finding
	reported     map[string]bool
	current      Action
	note         string
	source       string
	random       uint32
	named        map[string][]Value

	cancelled    bool
	missingInput bool
	failed       error
	stopped      error // Apple stops at the condition that was just compared
	truncated    bool
	lastOnly     bool // no action returned an output; the last result stands in

	// What Apple's engine is given and compared with, for every action.
	trace         map[int][][]Value
	mockedActions map[int]bool
	failedActions map[int]string
	menuChoices   map[int]map[int]bool
	devices       map[int]bool // compiler-written actions that need a device
}

// Effect is something the Shortcut would do outside itself.
type Effect struct {
	Authored  string `json:"authored,omitempty"`
	SampleKey string `json:"sampleKey,omitempty"`
	Action    int    `json:"action"`
	Line      int    `json:"line,omitempty"`
	Do        string `json:"do"`
	Details   string `json:"details,omitempty"`
}

var errStop = errors.New("stop")

// runError stops the Shortcut the way a Shortcuts error dialog would.
type runError struct{ code, message string }

func (e runError) Error() string { return e.message }

func failure(code, format string, arguments ...any) error {
	return runError{code, fmt.Sprintf(format, arguments...)}
}

func newEngine(p *program, catalog Catalog, scenario Scenario, forced map[int]int) (*engine, error) {
	var e = &engine{program: p, catalog: catalog, scenario: scenario, forced: forced,
		decisions: map[int]*decision{}, executed: map[int]bool{}, stepByID: map[int]*Step{}, effectIDs: map[int]bool{},
		stored: map[string][]Value{}, mockUses: map[int]int{}, usedMocks: map[int]bool{}, reported: map[string]bool{}, named: map[string][]Value{}, devices: map[int]bool{},
		trace: map[int][][]Value{}, mockedActions: map[int]bool{}, failedActions: map[int]string{}, menuChoices: map[int]map[int]bool{},
		zone: time.UTC, started: time.Now(), random: 1}
	if scenario.TimeZone != "" {
		var zone, err = time.LoadLocation(scenario.TimeZone)
		if err != nil {
			return nil, fmt.Errorf("unknown timeZone %q", scenario.TimeZone)
		}
		e.zone = zone
	}
	e.now = time.Now().In(e.zone).Truncate(time.Second)
	if scenario.Now != "" {
		var now, ok = dateOf(Text(scenario.Now), e.zone)
		if !ok {
			return nil, fmt.Errorf("now must be an ISO 8601 date")
		}
		e.now = now.In(e.zone)
	}
	var err error
	if e.clipboard, err = sampleValue(scenario.Clipboard, e.zone); err != nil {
		return nil, fmt.Errorf("clipboard: %w", err)
	}
	if len(scenario.Clipboard) == 0 {
		e.clipboard = []Value{Unknown{Preview: "clipboard"}}
	}
	for key, raw := range scenario.Stored {
		if e.stored[key], err = sampleValue(raw, e.zone); err != nil {
			return nil, fmt.Errorf("stored %q: %w", key, err)
		}
	}
	return e, nil
}

func (e *engine) run() error {
	var input, err = sampleValue(e.scenario.Input, e.zone)
	if err != nil {
		return fmt.Errorf("input: %w", err)
	}
	var root = &frame{vars: map[string][]Value{}, outputs: map[string][]Value{}, input: input}
	if e.missingInput {
		root.input = []Value{Unknown{Preview: "Shortcut Input"}}
	}
	var state, _ = e.runNodes(e.program.nodes, root)
	if e.output == nil && state == signalNone {
		// Empty implicit pass-through (e.g. Split Text with no lines)
		// is no output on Apple. An explicit Output retains its producer shape.
		e.output, e.lastOnly, e.outputList = root.last, true, root.lastList && len(root.last) > 0
	}
	return nil
}

func (e *engine) report(code string, severity Severity, format string, arguments ...any) {
	if severity == SeverityWarning && e.program.generated[e.current.Index] {
		return // compiler plumbing checks for empty values on purpose
	}
	var message = fmt.Sprintf(format, arguments...)
	var key = fmt.Sprint(code, e.current.Index, message)
	if e.reported[key] {
		return
	}
	e.reported[key] = true
	e.findings = append(e.findings, Finding{Code: code, Severity: severity, Action: e.current.Index, Message: message})
}

func (e *engine) runNodes(nodes []node, f *frame) (signal, []Value) {
	for _, current := range nodes {
		e.count++
		if e.count > maxSteps || time.Since(e.started) > maxRunTime {
			e.current = current.action
			e.report("E_RUN_LIMIT", SeverityError, "The run did not finish within the debug limits. Check for a loop or a function call that never ends.")
			return signalAbort, nil
		}
		e.current, e.note, e.source = current.action, "", sourceSimulated
		e.executed[current.action.Index] = true
		if len(current.branches) == 0 {
			f.fieldList = false
			var output, err = e.perform(current.action, f)
			e.current = current.action
			if err == nil || errors.Is(err, errStop) {
				e.trace[current.action.Index] = append(e.trace[current.action.Index], output)
			}
			if errors.Is(err, errStop) {
				e.record(current.action, output, f)
				return signalStop, output
			}
			var problem runError
			if errors.As(err, &problem) {
				e.failed, e.failedActions[current.action.Index] = err, problem.message
				if problem.code != "" {
					e.report(problem.code, SeverityError, "%s", problem.message)
				}
				e.record(current.action, nil, f)
				return signalAbort, nil
			}
			e.finish(current.action, output, f)
			continue
		}
		f.lastList = false
		var state, output = e.runBlock(current, f)
		if state != signalNone {
			return state, output
		}
		e.executed[current.end.Index] = true
		f.saveShape(current.end, f.lastList || strings.HasPrefix(current.action.short(), "repeat."))
		if id := current.end.text("UUID"); id != "" {
			f.outputs[id] = output
		}
		f.last = output
	}
	return signalNone, f.last
}

func (e *engine) finish(action Action, output []Value, f *frame) {
	f.actionShape(action, output)
	if id := action.text("UUID"); id != "" {
		f.outputs[id] = output
	}
	f.last = output
	e.record(action, output, f)
}

func (e *engine) record(action Action, output []Value, f *frame) {
	if name := action.name(); name != "" {
		e.named[name] = output
	}
	if e.program.generated[action.Index] {
		return
	}
	switch action.short() {
	case "nothing", "comment":
		return
	}
	text, kind := preview(output), kindOf(output)
	if action.short() == "output" {
		text, kind = describeOutput(output, !bareAttachment(action.Params["WFOutput"]) && f.listInput(action.Params["WFOutput"]))
	}
	if step := e.stepByID[action.Index]; step != nil {
		step.Times = max(step.Times, 1) + 1
		if len(step.Further) < 4 && (text != step.Out || len(step.Further) > 0) {
			step.Further = append(step.Further, text)
		}
		return
	}
	var step = &Step{Action: action.Index, Do: e.describe(action), Name: action.name(), In: e.inputs(action, f),
		Out: text, Type: kind, Source: e.source, Note: e.note}
	e.stepByID[action.Index] = step
	e.steps = append(e.steps, step)
}

func (e *engine) describe(action Action) string {
	if e.catalog != nil {
		if name, _ := e.variant(action); name != "" {
			return name
		}
	}
	return action.short()
}

// inputs shows an action's parameters as they resolved in this run.
func (e *engine) inputs(action Action, f *frame) string {
	if call := e.functionCall(action, f); call != "" {
		return call
	}
	if action.short() == "conditional" {
		return truncate(e.conditionText(action, f), 400)
	}
	var parts []string
	for _, key := range sortedKeys(action.Params) {
		switch key {
		case "UUID", "CustomOutputName", "GroupingIdentifier", "WFControlFlowMode", "WFConditionalLegacyComparisonBehavior", "WFSerializationType":
			continue
		}
		if strings.HasPrefix(key, "Show-") {
			continue
		}
		var before = len(e.findings)
		var text = truncate(preview(e.peek(action.Params[key], f)), 120)
		e.findings = e.findings[:before]
		if text != "" {
			parts = append(parts, strings.TrimPrefix(key, "WF")+"="+text)
		}
	}
	return truncate(strings.Join(parts, "; "), 400)
}

// functionCall shows a call to one of the author's own functions as it was
// written, not as the envelope the compiler sends.
func (e *engine) functionCall(action Action, f *frame) string {
	if action.short() != "runworkflow" {
		return ""
	}
	var before = len(e.findings)
	var envelope, ok = dictOf(single(e.peek(action.Params["WFInput"], f)))
	e.findings = e.findings[:before]
	if !ok {
		return ""
	}
	var function, named = envelope.lookup("function")
	if _, marked := envelope.lookup("cherri_functions"); !named || !marked {
		return ""
	}
	var arguments []string
	var source = envelope
	if raw, nested := envelope.lookup("arguments"); nested {
		if list, isList := raw.(List); isList {
			for _, item := range list {
				arguments = append(arguments, truncate(textOf(item), 120))
			}
		} else if dict, isDict := dictOf(raw); isDict {
			source = dict
		}
	}
	for index := 0; len(arguments) == index; index++ {
		var value, exists = source.lookup("arg_" + strconv.Itoa(index))
		if !exists {
			break
		}
		arguments = append(arguments, truncate(textOf(value), 120))
	}
	return truncate(textOf(function)+"("+strings.Join(arguments, ", ")+")", 400)
}

func (e *engine) effect(action Action, f *frame) {
	if e.comparison != nil {
		e.recordEffect(action, f)
	}
	// Keep the compact summary, plus a bounded chronological prefix for loops.
	const maxVisits = 64
	var event Effect
	if len(e.visits) < maxVisits || !e.effectIDs[action.Index] {
		event = Effect{Action: action.Index, Do: e.describe(action), Details: e.inputs(action, f)}
	}
	if len(e.visits) < maxVisits {
		e.visits = append(e.visits, event)
	} else {
		e.hiddenVisits++
	}
	if e.effectIDs[action.Index] {
		return
	}
	e.effectIDs[action.Index] = true
	e.effects = append(e.effects, event)
}

// decide records a choice that only a person or a device could make. The first
// option is taken unless this run explores another one.
func (e *engine) decide(action Action, options []string) int {
	if t := e.comparison; t != nil {
		return t.choose(action.Identifier, len(options), 0)
	}
	var chosen = e.forced[action.Index]
	if chosen >= len(options) {
		chosen = 0
	}
	if e.decisions[action.Index] == nil {
		e.decisions[action.Index] = &decision{action: action.Index, options: options, chosen: chosen}
	}
	return chosen
}

// branch settles a condition and records how it came out.
func (e *engine) branch(marker Action, f *frame) bool {
	var met, known = e.condition(marker, f)
	if e.stopped != nil {
		// An invalid If ran but produced no Boolean and selected no branch.
		e.record(marker, nil, f)
		return false
	}
	var options = []string{"true", "false"}
	if e.program.generated[marker.Index] {
		return met
	}
	if !known {
		met = e.decide(marker, options) == 0
		e.source, e.note = sourceDevice, "This depends on a device value, so each answer gets its own run."
	} else if e.comparison != nil {
		chosen := 1
		if met {
			chosen = 0
		}
		met = e.comparison.choose(marker.Identifier, len(options), chosen) == 0
	} else if choice, forced := e.forced[marker.Index]; forced {
		met = choice == 0
		e.source, e.note = sourceForced, "The values said otherwise; this run checks the other branch."
	}
	if e.decisions[marker.Index] == nil && known {
		var chosen = 1
		if met {
			chosen = 0
		}
		e.decisions[marker.Index] = &decision{action: marker.Index, options: options, chosen: chosen, known: true}
	}
	e.record(marker, []Value{Text(strconv.FormatBool(met))}, f)
	return met
}

func (e *engine) runBlock(current node, f *frame) (signal, []Value) {
	var action = current.action
	switch action.short() {
	case "conditional":
		for index, item := range current.branches {
			var isElse = item.marker.Params["WFCondition"] == nil && item.marker.Params["WFConditions"] == nil
			if index > 0 && isElse {
				return e.runBranch(item, f)
			}
			e.current, e.stopped = item.marker, nil
			var met = e.branch(item.marker, f)
			if problem, stops := e.stopped.(runError); stops {
				e.failed, e.failedActions[item.marker.Index] = problem, problem.message
				e.report(problem.code, SeverityError, "%s", problem.message)
				return signalAbort, nil
			}
			if met {
				return e.runBranch(item, f)
			}
		}
		return signalNone, nil
	case "choosefrommenu":
		return e.runMenu(current, f)
	case "repeat.count":
		var items = e.eval(action.Params["WFRepeatCount"], f)
		if action.Params["WFRepeatCount"] == nil {
			items = []Value{Number(1)}
		}
		if hasUnknown(items) {
			return e.runLoop(current, []Value{Unknown{Preview: "repeat"}}, f)
		}
		var count, ok = numberOf(single(items))
		if !ok {
			e.report("E_REPEAT_COUNT", SeverityError, "The number of repeats is not a number: %q.", preview(items))
			return signalAbort, nil
		}
		if count > maxLoop {
			e.report("W_LOOP_SHORTENED", SeverityWarning, "This loop runs %s times. The debug run stops after %d.", formatNumber(count), maxLoop)
			count, e.truncated = maxLoop, true
		}
		return e.runLoop(current, make([]Value, max(0, int(count))), f)
	default:
		var items = e.input(action, "WFInput", f)
		if len(items) == 0 {
			e.report("W_EMPTY_LOOP", SeverityWarning, "This loop received an empty list, so nothing inside it ran.")
		}
		if len(items) > maxLoop {
			e.report("W_LOOP_SHORTENED", SeverityWarning, "This loop has %d items. The debug run stops after %d.", len(items), maxLoop)
			items, e.truncated = items[:maxLoop], true
		}
		return e.runLoop(current, items, f)
	}
}

func (e *engine) runBranch(item branch, f *frame) (signal, []Value) {
	e.executed[item.marker.Index] = true
	f.last = nil
	return e.runNodes(item.body, f)
}

func (e *engine) runLoop(current node, items []Value, f *frame) (signal, []Value) {
	var results []Value
	textItems := current.action.short() == "repeat.each" && e.program.types().typeOf(current.action.Params["WFInput"]) == typeText
	for index, item := range items {
		f.loops = append(f.loops, loopState{index: index + 1, item: collection(item), textItems: textItems})
		f.last = nil
		var state, output = e.runNodes(current.branches[0].body, f)
		f.loops = f.loops[:len(f.loops)-1]
		if state != signalNone {
			return state, output
		}
		results = append(results, output...)
	}
	return signalNone, results
}

func (e *engine) runMenu(current node, f *frame) (signal, []Value) {
	var titles []string
	for _, item := range current.branches[1:] {
		titles = append(titles, textOf(single(e.evalText(item.marker.Params["WFMenuItemTitle"], f))))
	}
	if len(titles) == 0 {
		e.report("E_EMPTY_MENU", SeverityError, "This menu has no choices.")
		return signalAbort, nil
	}
	if listed, ok := current.action.Params["WFMenuItems"].([]any); ok && len(listed) != len(titles) {
		e.report("E_MENU_CASES", SeverityError, "The menu lists %d choices but has %d cases.", len(listed), len(titles))
	}
	var prompt = preview(e.evalText(current.action.Params["WFMenuPrompt"], f))
	e.shown = append(e.shown, "Menu: "+prompt+" ["+strings.Join(titles, " | ")+"]")
	if e.cancel(prompt) {
		return signalStop, nil
	}
	var chosen = -1
	for key, choice := range e.scenario.Choices {
		if key != prompt && key != strconv.Itoa(current.action.Index+1) {
			continue
		}
		for index, title := range titles {
			if title == choice {
				chosen = index
			}
		}
		if chosen < 0 {
			e.report("E_SCENARIO_CHOICE", SeverityError, "The scenario chooses %q, which this menu does not offer.", choice)
			return signalAbort, nil
		}
	}
	if chosen < 0 {
		chosen = e.decide(current.action, titles)
	} else if t := e.comparison; t != nil {
		chosen = t.choose(current.action.Identifier, len(titles), chosen)
	}
	if e.menuChoices[current.action.Index] == nil {
		e.menuChoices[current.action.Index] = map[int]bool{}
	}
	e.menuChoices[current.action.Index][chosen] = true
	return e.runBranch(current.branches[chosen+1], f)
}

func (f *frame) textLoopItem(raw any) bool {
	ref, ok := readNumberReference(raw)
	if !ok || !ref.Variable || ref.Last != "" {
		return false
	}
	base, state := f.loopVariable(ref.Name)
	return base == "Repeat Item" && state.textItems
}

func (f *frame) loopVariable(name string) (string, loopState) {
	var base = strings.TrimRight(name, " 0123456789")
	if base == "Repeat Item" || base == "Repeat Index" {
		// "Repeat Item 2" is the item of the second-level loop.
		var level = 1
		if suffix := strings.TrimSpace(strings.TrimPrefix(name, base)); suffix != "" {
			level, _ = strconv.Atoi(suffix)
		}
		if level < 1 || level > len(f.loops) {
			return base, loopState{}
		}
		return base, f.loops[level-1]
	}
	return "", loopState{}
}

func (e *engine) lookupVariable(name string, f *frame) []Value {
	if base, state := f.loopVariable(name); base != "" {
		if state.index == 0 {
			return nil
		}
		if base == "Repeat Index" {
			return []Value{Number(state.index)}
		}
		return state.item
	}
	return f.vars[name]
}

func (e *engine) reference(ref map[string]any, f *frame) []Value {
	var items []Value
	switch ref["Type"] {
	case "ActionOutput":
		var id, _ = ref["OutputUUID"].(string)
		items = f.outputs[id]
	case "Variable":
		var name, _ = ref["VariableName"].(string)
		items = e.lookupVariable(name, f)
	case "ExtensionInput":
		items = f.input
	case "CurrentDate":
		items = []Value{Date{e.now}}
	case "Clipboard":
		items = e.clipboard
	case "Ask":
		var prompt, _ = ref["Prompt"].(string)
		items = e.ask(prompt, "Text", nil)
	case "DeviceDetails":
		items = []Value{Unknown{Type: "text", Preview: "device detail"}}
	}
	if extras, ok := ref["Aggrandizements"].([]any); ok {
		for _, raw := range extras {
			if extra, isDict := raw.(map[string]any); isDict {
				items = e.aggrandize(items, extra)
			}
		}
	}
	return items
}

func (e *engine) aggrandize(items []Value, extra map[string]any) []Value {
	var out []Value
	switch extra["Type"] {
	case "WFDictionaryValueVariableAggrandizement":
		var key, _ = extra["DictionaryKey"].(string)
		values, err := e.dictionaryValue(items, key)
		if problem, ok := err.(runError); ok {
			e.report(problem.code, SeverityError, "%s", problem.message)
		}
		return values
	case "WFCoercionVariableAggrandizement":
		var class, _ = extra["CoercionItemClass"].(string)
		return e.coerce(items, class)
	case "WFDateFormatVariableAggrandizement":
		for _, item := range items {
			out = append(out, e.formatDate(item, extra))
		}
		return out
	case "WFPropertyVariableAggrandizement":
		var property, _ = extra["PropertyName"].(string)
		for _, item := range items {
			switch typed := item.(type) {
			case File:
				switch property {
				case "Name":
					out = append(out, Text(typed.Name))
					continue
				case "File Size", "FileSize":
					out = append(out, Number(len(typed.Data)))
					continue
				}
			case Text:
				if property == "Name" {
					out = append(out, typed)
					continue
				}
			}
			out = append(out, Unknown{Preview: property})
		}
		return out
	}
	return items
}

func (e *engine) dictionaryValue(items []Value, key string) ([]Value, error) {
	var out []Value
	for _, item := range items {
		if unknown, ok := item.(Unknown); ok {
			out = append(out, Unknown{Preview: unknown.Preview + "." + key})
			continue
		}
		var dict, ok = dictOf(item)
		if !ok {
			return nil, failure("E_NOT_DICTIONARY", "Reads key %q from a %s, which has no keys: %s", key, item.kind(), truncate(textOf(item), 80))
		}
		var value, found = dict.lookup(key)
		if !found {
			if head, _, nested := strings.Cut(key, "."); nested {
				if _, exists := dict.values[head]; !exists {
					return nil, failure("E_KEY_PATH", "No value for the first component %q of key path %q.", head, key)
				}
			}
			// Optional keys are ordinary, so a missing one is a warning only.
			e.report("W_MISSING_KEY", SeverityWarning, "Key %q is not in the dictionary. Its keys: %s.", key, truncate(strings.Join(dict.keys, ", "), 160))
			continue
		}
		out = append(out, collection(value)...)
	}
	return out, nil
}

func (e *engine) coerce(items []Value, class string) []Value {
	var out []Value
	for _, item := range items {
		if unknown, ok := item.(Unknown); ok {
			out = append(out, Unknown{Type: classKind(class), Preview: unknown.Preview})
			continue
		}
		switch class {
		case "WFStringContentItem", "WFRichTextContentItem":
			out = append(out, Text(textOf(item)))
		case "WFNumberContentItem":
			if number, ok := numberOf(item); ok {
				out = append(out, Number(number))
			} else {
				e.report("W_NOT_NUMBER", SeverityWarning, "%q is not a number, so the result is empty.", truncate(textOf(item), 80))
			}
		case "WFDictionaryContentItem":
			if dict, ok := dictOf(item); ok {
				out = append(out, dict)
			} else {
				e.report("W_NOT_JSON", SeverityWarning, "This %s is not a dictionary, so the result is empty: %s", item.kind(), truncate(textOf(item), 80))
			}
		case "WFBooleanContentItem":
			if number, ok := numberOf(item); ok {
				out = append(out, Bool(number != 0))
			} else {
				out = append(out, Bool(textOf(item) != ""))
			}
		case "WFURLContentItem":
			out = append(out, Link(textOf(item)))
		case "WFDateContentItem":
			if date, ok := dateOf(item, e.zone); ok {
				out = append(out, Date{date})
			} else {
				out = append(out, Unknown{Type: "date", Preview: textOf(item)})
			}
		default:
			out = append(out, Unknown{Type: classKind(class), Preview: textOf(item)})
		}
	}
	return out
}

func classKind(class string) string {
	switch class {
	case "WFStringContentItem", "WFRichTextContentItem":
		return "text"
	case "WFNumberContentItem":
		return "number"
	case "WFDictionaryContentItem":
		return "dictionary"
	case "WFBooleanContentItem":
		return "boolean"
	case "WFURLContentItem":
		return "url"
	case "WFDateContentItem":
		return "date"
	}
	return strings.ToLower(strings.TrimSuffix(strings.TrimPrefix(class, "WF"), "ContentItem"))
}

// eval resolves a serialized parameter and keeps its native type. A text token
// holding nothing but one variable passes that variable through unchanged.
func (e *engine) eval(raw any, f *frame) []Value {
	switch typed := raw.(type) {
	case nil:
		return nil
	case string:
		return []Value{Text(typed)}
	case bool:
		return []Value{Bool(typed)}
	case time.Time:
		return []Value{Date{typed.In(e.zone)}}
	case []byte:
		return []Value{File{Name: "data", Data: typed}}
	case []any:
		var out []Value
		for _, item := range typed {
			out = append(out, e.listItem(item, f)...)
		}
		return out
	case map[string]any:
		return e.evalMap(typed, f)
	}
	if number, ok := toFloat(raw); ok {
		return []Value{Number(number)}
	}
	return nil
}

func (e *engine) evalMap(raw map[string]any, f *frame) []Value {
	var value = raw["Value"]
	switch raw["WFSerializationType"] {
	case "WFTextTokenString":
		var token, _ = value.(map[string]any)
		var parts, err = tokenParts(token)
		if err != nil {
			return []Value{Text(fmt.Sprint(token["string"]))}
		}
		if len(parts) == 1 && parts[0].ref != nil {
			return e.reference(parts[0].ref, f)
		}
		return e.interpolate(parts, f)
	case "WFTextTokenAttachment":
		if ref, ok := value.(map[string]any); ok {
			return e.reference(ref, f)
		}
		return nil
	case "WFDictionaryFieldValue":
		return []Value{e.dictionaryField(value, f)}
	case "WFArrayParameterState":
		var list, _ = value.([]any)
		return e.eval(list, f)
	case "WFQuantityFieldValue":
		var quantity, _ = value.(map[string]any)
		var unit = textOf(single(e.evalText(quantity["Unit"], f)))
		var magnitude = e.eval(quantity["Magnitude"], f)
		if hasUnknown(magnitude) {
			return []Value{Unknown{Type: "measurement", Preview: preview(magnitude) + " " + unit}}
		}
		var number, _ = numberOf(single(magnitude))
		return []Value{Quantity{number, unit}}
	}
	if raw["Type"] == "Variable" && raw["Variable"] != nil {
		return e.eval(raw["Variable"], f)
	}
	if _, isRef := raw["Type"].(string); isRef && raw["WFSerializationType"] == nil {
		return e.reference(raw, f)
	}
	if value != nil {
		return e.eval(value, f)
	}
	var dict = newDict()
	for _, key := range sortedKeys(raw) {
		dict.set(key, single(e.eval(raw[key], f)))
	}
	return []Value{dict}
}

func (e *engine) interpolate(parts []tokenPart, f *frame) []Value {
	var builder strings.Builder
	var unknown bool
	for _, part := range parts {
		if part.ref == nil {
			builder.WriteString(part.text)
			continue
		}
		var items = e.reference(part.ref, f)
		if len(items) == 0 {
			e.report("W_EMPTY_VALUE", SeverityWarning, "%s is empty here, so the text has a gap: %s", e.referenceName(part.ref), e.gapPreview(parts))
		}
		unknown = unknown || hasUnknown(items)
		for i, item := range items {
			if i > 0 {
				builder.WriteByte('\n')
			}
			builder.WriteString(e.tokenText(item))
		}
		if builder.Len() > maxTextSize {
			e.report("E_RUN_LIMIT", SeverityError, "The text grew past the debug limit of %d bytes.", maxTextSize)
			break
		}
	}
	if unknown {
		// The preview already carries ‹…› around each device value.
		return []Value{Unknown{Type: "text", Preview: builder.String()}}
	}
	return []Value{Text(builder.String())}
}

func (e *engine) gapPreview(parts []tokenPart) string {
	var builder strings.Builder
	for _, part := range parts {
		if part.ref != nil {
			builder.WriteString("[" + e.referenceName(part.ref) + "]")
		} else {
			builder.WriteString(part.text)
		}
	}
	return truncate(builder.String(), 120)
}

// referenceName avoids the compiler's own identifiers, which an author has never
// seen, and names the producing action instead.
func (e *engine) referenceName(ref map[string]any) string {
	var variable, _ = ref["VariableName"].(string)
	if ref["Type"] == "ExtensionInput" || variable == callerInputName {
		return "Shortcut Input"
	}
	var id, _ = ref["OutputUUID"].(string)
	var output, _ = ref["OutputName"].(string)
	for _, name := range []string{variable, output} {
		if name != "" && name != id && !strings.HasPrefix(name, "_") {
			return name
		}
	}
	for _, action := range e.program.actions {
		if id != "" && action.text("UUID") == id {
			return fmt.Sprintf("The result of %s (action %d)", e.describe(action), action.Index+1)
		}
	}
	return "A value"
}

func (e *engine) evalText(raw any, f *frame) []Value {
	if raw == nil {
		return nil
	}
	if typed, ok := raw.(map[string]any); ok && typed["WFSerializationType"] == "WFTextTokenString" {
		var token, _ = typed["Value"].(map[string]any)
		if parts, err := tokenParts(token); err == nil {
			return e.interpolate(parts, f)
		}
	}
	var items = e.eval(raw, f)
	if hasUnknown(items) {
		return []Value{Unknown{Type: "text", Preview: bare(joinText(items, "\n"))}}
	}
	if len(items) == 0 {
		return nil
	}
	return []Value{Text(joinText(items, "\n"))}
}

func (e *engine) peek(raw any, f *frame) []Value {
	var reported, clipboard, answers = e.reported, e.clipboard, e.answers
	// Showing a value must not count as asking or reporting a second time.
	e.reported = map[string]bool{}
	var out = e.evalQuiet(raw, f)
	e.reported, e.clipboard, e.answers = reported, clipboard, answers
	return out
}

func (e *engine) evalQuiet(raw any, f *frame) []Value {
	var shown = len(e.shown)
	comparison := e.comparison
	e.comparison = nil
	var out = e.eval(raw, f)
	e.comparison = comparison
	e.shown = e.shown[:shown]
	return out
}

func (e *engine) listItem(raw any, f *frame) []Value {
	var item, ok = raw.(map[string]any)
	if !ok {
		return e.eval(raw, f)
	}
	if _, typed := item["WFItemType"]; !typed {
		return e.eval(raw, f)
	}
	return []Value{e.fieldValue(item, f)}
}

func (e *engine) dictionaryField(raw any, f *frame) *Dict {
	var dict = newDict()
	var payload any
	var outer, _ = raw.(map[string]any)
	var fields, _ = outer["WFDictionaryFieldValueItems"].([]any)
	for _, rawField := range fields {
		var field, ok = rawField.(map[string]any)
		if !ok {
			continue
		}
		var key = textOf(single(e.evalText(field["WFKey"], f)))
		if _, exists := dict.values[key]; exists {
			e.report("W_DUPLICATE_KEY", SeverityWarning, "Key %q appears twice in this dictionary; only one value is kept.", key)
		}
		dict.set(key, e.fieldValue(field, f))
		if key == "value" {
			payload = field["WFValue"]
		}
	}
	dict.scalarPayload = f.optionalScalar(dict, payload)
	return dict
}

// substituted finds the variable that fills a whole dictionary, list or boolean
// field. Apple writes it in a state of its own, and reads it back completely.
func substituted(raw any) (any, bool) {
	var outer, _ = raw.(map[string]any)
	switch outer["WFSerializationType"] {
	case "WFDictionarySubstitutableParameterState", "WFArraySubstitutableParameterState", "WFNumberSubstitutableState":
		var inner, isReference = outer["Value"].(map[string]any)
		return inner, isReference
	}
	return nil, false
}

// dropsVariable reports a variable put straight into a list or dictionary field,
// without that state. The value arrives empty in Apple's engine.
func (e *engine) dropsVariable(raw any, f *frame, kind string) bool {
	var outer, _ = raw.(map[string]any)
	if outer["WFSerializationType"] != "WFTextTokenAttachment" {
		return false
	}
	if held := e.eval(raw, f); len(held) > 0 {
		e.report("W_FIELD_DROPPED", SeverityWarning, "A dictionary field of type %s holds a variable. in a form that Apple's engine does not read, so the field is empty and loses %s. Set the key with setValue instead.", kind, truncate(preview(held), 80))
	}
	return true
}

func (e *engine) fieldValue(field map[string]any, f *frame) Value {
	var kind, _ = toFloat(field["WFItemType"])
	var raw = field["WFValue"]
	switch int(kind) {
	case 1:
		if reference, ok := substituted(raw); ok {
			var items = e.eval(reference, f)
			if hasUnknown(items) {
				return single(items)
			}
			// Anything that is not a dictionary leaves an empty one.
			for _, item := range items {
				if found, isDictionary := dictOf(item); isDictionary {
					return found
				}
			}
			return newDict()
		}
		if outer, ok := raw.(map[string]any); ok {
			if outer["WFSerializationType"] == "WFDictionaryFieldValue" {
				var inner = outer["Value"]
				if nested, isMap := inner.(map[string]any); isMap && nested["WFSerializationType"] == "WFDictionaryFieldValue" {
					inner = nested["Value"]
				}
				return e.dictionaryField(inner, f)
			}
		}
		if e.dropsVariable(raw, f, "dictionary") {
			return newDict()
		}
		return single(e.eval(raw, f))
	case 2:
		if reference, ok := substituted(raw); ok {
			items := append(List(nil), e.eval(reference, f)...)
			for i, item := range items {
				if date, ok := item.(Date); ok {
					e.approximate("Array fields render dates as localized text (macOS 27.3.1, en_US).")
					items[i] = Text(date.Format("Jan 2, 2006 at 3:04\u202fPM"))
				}
			}
			return items
		}
		if e.dropsVariable(raw, f, "list") {
			return List{}
		}
		return List(e.eval(raw, f))
	case 3:
		var items = e.eval(raw, f)
		if hasUnknown(items) {
			return Unknown{Type: "number", Preview: bare(preview(items))}
		}
		if number, ok := numberOf(single(items)); ok {
			e.checkPrecision(number, "The numeric field")
			if !bareAttachment(raw) && loneAttachment(raw) != nil {
				number = e.tokenNumber(number)
			}
			return Number(number)
		}
		e.report("W_NOT_NUMBER", SeverityWarning, "A number field holds %q, which is not a number.", preview(items))
		return nil
	case 4:
		if reference, ok := substituted(raw); ok {
			raw = reference
		}
		var items = e.eval(raw, f)
		if number, ok := numberOf(single(items)); ok {
			return Bool(number != 0)
		}
		return Bool(strings.EqualFold(textOf(single(items)), "true"))
	case 5:
		return single(e.eval(raw, f))
	}
	if outer, ok := raw.(map[string]any); ok && outer["WFSerializationType"] == "WFTextTokenAttachment" {
		// A text field keeps text only: a dictionary becomes its JSON.
		var items = e.eval(raw, f)
		if hasUnknown(items) {
			return single(items)
		}
		return Text(joinText(items, "\n"))
	}
	return single(e.evalText(raw, f))
}

// input reads an action's main value and warns when it resolved to nothing.
func (e *engine) input(action Action, key string, f *frame) []Value {
	var items = e.eval(action.Params[key], f)
	if len(items) == 0 && !e.program.generated[action.Index] {
		if action.Params[key] == nil {
			e.report("W_NO_INPUT", SeverityWarning, "This action has no input (%s is not set).", strings.TrimPrefix(key, "WF"))
		} else {
			e.report("W_EMPTY_INPUT", SeverityWarning, "This action received an empty value.")
		}
	}
	return items
}

func (e *engine) ask(prompt, inputType string, fallback []Value) []Value {
	if t := e.comparison; t != nil {
		t.prompts = append(t.prompts, conversionPrompt{len(e.shown), inputType, fallback})
	}
	e.shown = append(e.shown, "Ask: "+prompt)
	if raw, ok := e.scenario.Answers[prompt]; ok {
		var value, err = sampleValue(raw, e.zone)
		if err != nil {
			e.report("E_SCENARIO_ANSWER", SeverityError, "The answer to %q cannot be read: %v", prompt, err)
		}
		e.source = sourceSample
		return value
	}
	if len(fallback) != 0 && textOf(single(fallback)) != "" {
		e.source, e.note = sourceSample, "No answer was given, so the default answer was used."
		return fallback
	}
	e.source = sourceDevice
	return []Value{Unknown{Type: strings.ToLower(inputType), Preview: "answer to " + strconv.Quote(prompt)}}
}

func (e *engine) cancel(prompt string) bool {
	cancelled := prompt != "" && e.scenario.CancelAt == prompt
	if t := e.comparison; t != nil {
		natural := 0
		if cancelled {
			natural = 1
		}
		cancelled = t.choose("cancel", 2, natural) == 1
	}
	if !cancelled {
		return false
	}
	e.cancelled = true
	e.source, e.note = sourceSample, "The scenario cancelled this prompt."
	return true
}
