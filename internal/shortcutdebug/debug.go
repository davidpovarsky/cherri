/*
 * Copyright (c) Cherri
 */

// Package shortcutdebug checks a compiled Shortcut without a device: first its
// structure, then a simulated run that records every action's output. It reads
// the finished plist, so it serves every compiler in this repository.
package shortcutdebug

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Catalog is the compiler's action database.
type Catalog interface {
	Known(identifier string) bool
	Name(identifier string) string
	OutputType(identifier string) string
}

// Scenario describes one run: what the Shortcut receives and what is expected.
type Scenario struct {
	CancelAt  string                     `json:"cancelAt,omitempty"` // Exact Ask or Menu prompt.
	Name      string                     `json:"name,omitempty"`
	Input     json.RawMessage            `json:"input,omitempty"`
	Clipboard json.RawMessage            `json:"clipboard,omitempty"`
	Now       string                     `json:"now,omitempty"`
	TimeZone  string                     `json:"timeZone,omitempty"`
	Answers   map[string]json.RawMessage `json:"answers,omitempty"`
	Choices   map[string]string          `json:"choices,omitempty"`
	Stored    map[string]json.RawMessage `json:"stored,omitempty"`
	Mocks     []Mock                     `json:"samples,omitempty"`
	Expect    *Expectation               `json:"expect,omitempty"`

	lines map[int]int
}

// Mock supplies the output of an action the server cannot perform.
type Mock struct {
	Action  string            `json:"action"`
	Output  json.RawMessage   `json:"output,omitempty"`
	Outputs []json.RawMessage `json:"outputs,omitempty"`
	Fail    string            `json:"fail,omitempty"`
}

func (m Mock) matches(action Action, name string, line int) bool {
	// Native short identifiers also appear as camelCase in older scenarios
	// (downloadURL for downloadurl). Keep variant names exact.
	return m.Action == name || m.Action == action.Identifier || strings.EqualFold(m.Action, action.short()) ||
		m.Action == strconv.Itoa(action.Index+1) || line > 0 && m.Action == "line:"+strconv.Itoa(line) ||
		action.name() != "" && m.Action == action.name()
}

type Expectation struct {
	Output         json.RawMessage            `json:"output,omitempty"`
	OutputContains string                     `json:"outputContains,omitempty"`
	Shown          []string                   `json:"shown,omitempty"`
	Values         map[string]json.RawMessage `json:"values,omitempty"`
	Fails          bool                       `json:"fails,omitempty"`
}

type Options struct {
	Authored  map[int]string // zero-based source action spellings
	Plist     []byte
	Lines     map[int]int  // zero-based action index to source line
	Macros    map[int]bool // actions a debug macro wrote; hidden from the steps
	Catalog   Catalog
	Scenarios []Scenario
	Apple     AppleRunner // runs each scenario in Apple's engine too
	Release   bool        // also require that no debugging action is left
}

type Report struct {
	OK        bool      `json:"ok"`
	Status    string    `json:"status"`
	Summary   string    `json:"summary"`
	Findings  []Finding `json:"findings"`
	Runs      []Run     `json:"runs"`
	Coverage  Coverage  `json:"coverage"`
	NeedsReal []Place   `json:"needsRealDevice,omitempty"`
	Limits    string    `json:"limits"`
}

type Run struct {
	EffectVisits []Effect  `json:"effectVisits,omitempty"`
	HiddenVisits int       `json:"effectVisitsNotShown,omitempty"`
	Cancelled    bool      `json:"cancelled,omitempty"`
	Name         string    `json:"name"`
	Automatic    bool      `json:"automatic,omitempty"`
	OK           bool      `json:"ok"`
	Output       string    `json:"output,omitempty"`
	OutputType   string    `json:"outputType,omitempty"`
	Shown        []string  `json:"shown,omitempty"`
	Effects      []Effect  `json:"effects,omitempty"`
	Failures     []string  `json:"failedExpectations,omitempty"`
	Apple        *AppleRun `json:"appleEngine,omitempty"`
	Steps        []*Step   `json:"steps,omitempty"`
	Hidden       int       `json:"stepsNotShown,omitempty"`
}

type Coverage struct {
	Actions int     `json:"actions"`
	Ran     int     `json:"ran"`
	NotRun  []Place `json:"notRun,omitempty"`
	More    int     `json:"notRunMore,omitempty"`
}

type Place struct {
	Action int    `json:"action"`
	Line   int    `json:"line,omitempty"`
	Do     string `json:"do"`
}

const (
	maxAutomaticRuns = 24
	maxShownSteps    = 250
	maxPlaces        = 40
	limitsNote       = "This is a simulated run on the server, not on an Apple device. Steps with no source were calculated here. " +
		"Steps marked sample used a value from the scenario or a default. Steps marked device return a placeholder shown as ‹…› and still need a real run, " +
		"as do permissions, other apps, network access and wording that follows the device's language or region."
)

// Debug never returns an error for a faulty Shortcut; faults are findings. An
// error means the input or a scenario could not be read.
func Debug(options Options) (Report, error) {
	var report = Report{Findings: []Finding{}, Runs: []Run{}, Limits: limitsNote}
	var p, err = loadProgram(options.Plist)
	if err != nil {
		return report, err
	}
	for index := range options.Macros {
		p.generated[index] = true
	}
	var seen = map[string]bool{}
	var add = func(finding Finding) {
		var key = fmt.Sprint(finding.Code, finding.Action, finding.Message)
		if seen[key] {
			return
		}
		seen[key] = true
		if finding.Action >= 0 && finding.Action < len(p.actions) {
			finding.Line = options.Lines[finding.Action]
			finding.Name = p.actions[finding.Action].name()
		}
		finding.Action++
		report.Findings = append(report.Findings, finding)
	}
	var runnable = p.buildTree(add)
	if runnable {
		checkStructure(p, options.Catalog, func(finding Finding) {
			if finding.Code == "W_BRANCH_OUTPUT" && p.generated[finding.Action] {
				return
			}
			add(finding)
		})
	}
	if options.Release {
		checkClean(p, add)
	}
	if runnable {
		if err = simulate(p, options, &report, add); err != nil {
			return report, err
		}
	}
	conclude(&report)
	return report, nil
}

type queued struct {
	scenario  Scenario
	forced    map[int]int
	automatic bool
	decided   int
	unlikely  bool // forces a branch that the known values do not take
}

func simulate(p *program, options Options, report *Report, add func(Finding)) error {
	var executed = map[int]bool{}
	var devices, sampled = map[int]string{}, map[int]bool{}
	var tried = map[string]bool{}
	var queue, later []queued
	for index, scenario := range options.Scenarios {
		if scenario.Name == "" {
			scenario.Name = fmt.Sprintf("scenario %d", index+1)
		}
		queue = append(queue, queued{scenario: scenario})
	}
	if len(queue) == 0 {
		queue = []queued{{scenario: Scenario{Name: "default"}, automatic: true}}
	}
	var automatic int
	var usesInput = readsInput(p)
	for len(queue)+len(later) > 0 {
		if len(queue) == 0 {
			// Every ordinary path is done, so check branches no values reached.
			var next = later[0]
			later = later[1:]
			if next.unvisited(p, executed) {
				if automatic >= maxAutomaticRuns {
					break
				}
				automatic++
				queue = append(queue, next)
			}
			continue
		}
		var item = queue[0]
		queue = queue[1:]
		item.scenario.lines = options.Lines
		var e, err = newEngine(p, options.Catalog, item.scenario, item.forced)
		if err != nil {
			return fmt.Errorf("%s: %w", item.scenario.Name, err)
		}
		if usesInput && len(item.scenario.Input) == 0 {
			e.missingInput = true
		}
		if err = e.run(); err != nil {
			return fmt.Errorf("%s: %w", item.scenario.Name, err)
		}
		var isNew = map[int]bool{}
		for index := range e.executed {
			isNew[index] = !executed[index]
			executed[index] = true
		}
		var failed bool
		for _, finding := range e.findings {
			if finding.Code == "W_MISSING_KEY" && testedRead(p, e, finding.Action) {
				step := e.stepByID[finding.Action]
				step.Note = strings.TrimSpace(step.Note + " Missing key tested by the next action. " + finding.Message)
				continue
			}
			finding.Scenario = item.scenario.Name
			if item.unlikely {
				// The forced branch ran with values that would not lead to it, so
				// only a clear fault in an action the author named is worth telling.
				if finding.Severity == SeverityWarning || p.generated[finding.Action] || p.actions[finding.Action].name() == "" {
					continue
				}
				finding.Severity = SeverityWarning
				finding.Message += " (Seen only when this run forced a branch that its values do not take.)"
			}
			if finding.Severity == SeverityError {
				failed = true
				if item.scenario.Expect != nil && item.scenario.Expect.Fails && !strings.HasPrefix(finding.Code, "E_SCENARIO") {
					continue
				}
			}
			add(finding)
		}
		var run = Run{Cancelled: e.cancelled, Name: item.scenario.Name, Automatic: item.automatic, Output: preview(e.output), Shown: e.shown, Effects: e.effects}
		if len(run.Shown) > 60 {
			run.Shown = append(run.Shown[:60:60], fmt.Sprintf("… and %d more", len(e.shown)-60))
		}
		if len(e.output) > 0 || e.outputList {
			run.Output, run.OutputType = describeOutput(e.output, e.outputList)
		}
		run.EffectVisits, run.HiddenVisits = e.visits, e.hiddenVisits
		for _, events := range [][]Effect{run.Effects, run.EffectVisits} {
			for i := range events {
				effect := &events[i]
				effect.Line = options.Lines[effect.Action]
				if effect.Authored = options.Authored[effect.Action]; effect.Authored != "" {
					effect.SampleKey = effect.Do
				}
				effect.Action++
			}
		}
		run.Failures = e.expectations(failed)
		if item.scenario.CancelAt != "" && !e.cancelled && !item.automatic {
			run.Failures = append(run.Failures, "The requested cancellation prompt was not reached.")
		}
		if item.automatic == false {
			for index, mock := range item.scenario.Mocks {
				if !e.usedMocks[index] {
					run.Failures = append(run.Failures, fmt.Sprintf("The sample for %q was never used. Check the action's name, or whether the run reached it.", mock.Action))
				}
			}
		}
		run.OK = len(run.Failures) == 0 && (!failed || item.scenario.Expect != nil && item.scenario.Expect.Fails)
		if options.Apple != nil && len(item.forced) == 0 && !e.cancelled {
			run.Apple = e.runOnApple(options.Apple, options.Plist, func(finding Finding) {
				finding.Scenario = item.scenario.Name
				failed = failed || finding.Severity == SeverityError
				add(finding)
			})
			run.OK = run.OK && !failed || item.scenario.Expect != nil && item.scenario.Expect.Fails && len(run.Failures) == 0
		}
		for index := range e.devices {
			devices[index] = ""
		}
		for _, step := range e.steps {
			switch step.Source {
			case sourceDevice:
				devices[step.Action] = step.Do
			case sourceSample:
				sampled[step.Action] = true
			}
			// Branch runs repeat most of the Shortcut; only the new part is news.
			if len(item.forced) > 0 && !isNew[step.Action] {
				continue
			}
			if len(run.Steps) == maxShownSteps {
				run.Hidden++
				continue
			}
			step.Line = options.Lines[step.Action]
			if step.Authored = options.Authored[step.Action]; step.Authored != "" {
				step.SampleKey = step.Do
			}
			step.Action++
			run.Steps = append(run.Steps, step)
		}
		if len(item.forced) == 0 || len(run.Steps) > 0 || !run.OK {
			report.Runs = append(report.Runs, run)
		}
		var decisions []*decision
		for _, made := range e.decisions {
			decisions = append(decisions, made)
		}
		sort.Slice(decisions, func(i, j int) bool { return decisions[i].action < decisions[j].action })
		for _, made := range decisions {
			tried[fmt.Sprint(made.action, "/", made.chosen)] = true
		}
		for _, made := range decisions {
			for option := range made.options {
				var key = fmt.Sprint(made.action, "/", option)
				if tried[key] || !made.known && automatic >= maxAutomaticRuns {
					continue
				}
				tried[key] = true
				var forced = map[int]int{made.action: option}
				for action, chosen := range item.forced {
					if action != made.action {
						forced[action] = chosen
					}
				}
				var next = item.scenario
				next.Expect = nil
				next.Name = fmt.Sprintf("action %d%s = %s", made.action+1, lineSuffix(options.Lines[made.action]), made.options[option])
				var branch = queued{scenario: next, forced: forced, automatic: true, unlikely: made.known || item.unlikely, decided: made.action}
				if made.known {
					later = append(later, branch)
					continue
				}
				automatic++
				queue = append(queue, branch)
			}
		}
	}
	for _, action := range p.actions {
		if _, onDevice := devices[action.Index]; p.generated[action.Index] && !onDevice || action.short() == "nothing" || action.isControl() && action.mode() != 0 {
			continue
		}
		report.Coverage.Actions++
		var place = Place{Action: action.Index + 1, Line: options.Lines[action.Index], Do: describeAction(options.Catalog, action)}
		if executed[action.Index] {
			report.Coverage.Ran++
			if _, onDevice := devices[action.Index]; onDevice && !action.isControl() && !sampled[action.Index] && len(report.NeedsReal) < maxPlaces {
				report.NeedsReal = append(report.NeedsReal, place)
			}
		} else if len(report.Coverage.NotRun) < maxPlaces {
			report.Coverage.NotRun = append(report.Coverage.NotRun, place)
		} else {
			report.Coverage.More++
		}
	}
	return nil
}

// unvisited reports whether the block this branch belongs to still has an
// action that no run reached.
// Reporting only. Require an executed, direct test of this exact output.
// Unrelated guards and transformed references still warrant the warning.
func testedRead(p *program, e *engine, i int) bool {
	if i < 0 || i+1 >= len(p.actions) || e.stepByID[i] == nil || !e.executed[i+1] {
		return false
	}
	guard := p.actions[i+1]
	code, _ := toFloat(guard.Params["WFCondition"])
	if guard.short() != "conditional" || guard.mode() != 0 || (code != 100 && code != 101) {
		return false
	}
	input, _ := guard.Params["WFInput"].(map[string]any)
	if input["Type"] == "Variable" {
		input, _ = input["Variable"].(map[string]any)
	}
	ref, _ := loneAttachment(input)["Value"].(map[string]any)
	id := p.actions[i].text("UUID")
	return id != "" && ref["Type"] == "ActionOutput" && ref["OutputUUID"] == id && ref["Aggrandizements"] == nil
}

func (q queued) unvisited(p *program, executed map[int]bool) bool {
	var group = p.actions[q.decided].text("GroupingIdentifier")
	for _, action := range p.actions[q.decided+1:] {
		if action.isControl() && action.text("GroupingIdentifier") == group {
			if action.mode() == 2 {
				return false
			}
			continue
		}
		if !executed[action.Index] && !p.generated[action.Index] && action.short() != "nothing" {
			return true
		}
	}
	return false
}

func lineSuffix(line int) string {
	if line == 0 {
		return ""
	}
	return fmt.Sprintf(" (line %d)", line)
}

func describeAction(catalog Catalog, action Action) string {
	return (&engine{catalog: catalog}).describe(action)
}

func readsInput(p *program) bool {
	var found bool
	for _, action := range p.actions {
		if p.generated[action.Index] {
			continue
		}
		walkReferences(action.Params, func(ref map[string]any) {
			found = found || ref["Type"] == "ExtensionInput" || ref["VariableName"] == callerInputName
		})
	}
	return found
}

func (e *engine) expectations(failed bool) []string {
	var expect = e.scenario.Expect
	if expect == nil {
		return nil
	}
	var failures []string
	var miss = func(format string, arguments ...any) { failures = append(failures, fmt.Sprintf(format, arguments...)) }
	if expect.Fails && !failed {
		miss("The Shortcut was expected to stop with an error, but it finished.")
	}
	if len(expect.Output) > 0 {
		if message := e.differs(expect.Output, e.output); message != "" {
			miss("Output: %s", message)
		}
	}
	if expect.OutputContains != "" && !strings.Contains(joinText(e.output, "\n"), expect.OutputContains) {
		miss("Output: expected it to contain %q, got %q.", expect.OutputContains, preview(e.output))
	}
	for _, wanted := range expect.Shown {
		if !strings.Contains(strings.Join(e.shown, "\n"), wanted) {
			miss("Shown: %q never appeared.", wanted)
		}
	}
	var names = make([]string, 0, len(expect.Values))
	for name := range expect.Values {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		var actual, exists = e.named[name]
		if !exists {
			miss("Value %q was never produced.", name)
		} else if message := e.differs(expect.Values[name], actual); message != "" {
			miss("Value %q: %s", name, message)
		}
	}
	return failures
}

// differs compares by content, so 42 matches both the number and its text. A
// device value never matches: the expectation was not really checked.
func (e *engine) differs(raw json.RawMessage, actual []Value) string {
	var wanted, err = sampleValue(raw, e.zone)
	if err != nil {
		return fmt.Sprintf("the expected value cannot be read: %v", err)
	}
	if hasUnknown(actual) {
		return fmt.Sprintf("expected %q, but it depends on a device value: %s. Add a sample for that action.", preview(wanted), preview(actual))
	}
	if len(wanted) == len(actual) {
		var same = true
		for index := range wanted {
			same = same && textOf(wanted[index]) == textOf(actual[index])
		}
		if same {
			return ""
		}
	}
	return fmt.Sprintf("expected %q, got %q.", preview(wanted), preview(actual))
}

func conclude(report *Report) {
	var errors, warnings, failures int
	for _, finding := range report.Findings {
		if finding.Severity == SeverityError {
			errors++
		} else {
			warnings++
		}
	}
	for _, run := range report.Runs {
		failures += len(run.Failures)
	}
	sort.SliceStable(report.Findings, func(i, j int) bool {
		return report.Findings[i].Severity == SeverityError && report.Findings[j].Severity != SeverityError
	})
	report.OK = errors == 0 && failures == 0
	var coverage = report.Coverage
	switch {
	case !report.OK:
		report.Status = "failed"
	case coverage.Ran < coverage.Actions || len(report.NeedsReal) > 0:
		report.Status = "passed_with_gaps"
	default:
		report.Status = "passed"
	}
	report.Summary = fmt.Sprintf("%d errors, %d warnings, %d failed expectations. %d of %d actions ran in %d simulated runs. %d actions still need a real device.",
		errors, warnings, failures, coverage.Ran, coverage.Actions, len(report.Runs), len(report.NeedsReal))
}

var sourcePlace = regexp.MustCompile(` at ([^\s:]*:)?(\d+):\d+-\d+:\d+`)

// CompileFailure reports a source that never became a Shortcut, in the same
// shape as every other result: one finding for each compiler message.
func CompileFailure(message string) Report {
	var report = Report{Status: "compile_failed", Summary: "The source did not compile, so nothing was run.", Limits: limitsNote, Runs: []Run{}}
	for _, text := range strings.Split(strings.TrimSpace(message), "\n") {
		var finding = Finding{Code: "E_COMPILE", Severity: SeverityError, Message: strings.TrimSpace(text)}
		if place := sourcePlace.FindStringSubmatch(text); place != nil {
			finding.Line, _ = strconv.Atoi(place[2])
		}
		if finding.Message != "" {
			report.Findings = append(report.Findings, finding)
		}
	}
	return report
}
