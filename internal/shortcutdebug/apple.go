/*
 * Copyright (c) Cherri
 */

package shortcutdebug

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"howett.net/plist"
)

// AppleRunner sends a request to a Mac, which runs the Shortcut in Apple's own
// engine, and returns its answer. See tools/shortcut-apple-run.
type AppleRunner func(request []byte) ([]byte, error)

// AppleRun is what Apple's engine did with the same values as the simulated run.
type AppleRun struct {
	OK          bool     `json:"ok"`
	Skipped     string   `json:"skipped,omitempty"`
	Seconds     float64  `json:"seconds,omitempty"`
	Compared    int      `json:"stepsCompared,omitempty"`
	Supplied    int      `json:"stepsSupplied,omitempty"`
	Output      string   `json:"output,omitempty"`
	Differences []string `json:"differences,omitempty"`
}

// Simulated actions that must not run on the Mac: they need a screen, touch the
// machine itself, or give another answer every time. Actions without a handler
// never run there either. All of them receive the simulated run's values.
var suppliedOnApple = map[string]bool{"ask": true, "choosefromlist": true, "getclipboard": true, "setclipboard": true, "showresult": true,
	"alert": true, "notification": true, "speaktext": true, "previewdocument": true, "delay": true, "number.random": true,
	"getstoredcontent": true, "setstoredcontent": true, "deletestoredcontent": true}

func runsOnApple(action Action) bool {
	var short = action.short()
	if !strings.HasPrefix(action.Identifier, nativePrefix) || action.isControl() {
		return action.isControl()
	}
	switch short {
	case "runworkflow":
		var target, _ = action.Params["WFWorkflow"].(map[string]any)
		var self, _ = target["isSelf"].(bool)
		return self
	case "getitemfromlist":
		return action.Params["WFItemSpecifier"] != "Random Item"
	case "date":
		return action.Params["WFDateActionMode"] == "Specified Date"
	}
	return handlers[short] != nil && !suppliedOnApple[short]
}

type appleSupply struct {
	Values []any  `plist:"values"`
	Fail   string `plist:"fail,omitempty"`
}

type appleRequest struct {
	Shortcut map[string]any         `plist:"shortcut"`
	Stubs    map[string]appleSupply `plist:"stubs"`
	Allowed  []string               `plist:"allowed"`
	Input    []any                  `plist:"input,omitempty"`
	TimeZone string                 `plist:"timeZone"`
	removed  map[int]bool
}

type appleAnswer struct {
	Steps []struct {
		Action int    `json:"action"`
		Out    []any  `json:"out"`
		Error  *fault `json:"error"`
	} `json:"steps"`
	Output      []any   `json:"output"`
	Error       *fault  `json:"error"`
	Seconds     float64 `json:"seconds"`
	TimedOut    bool    `json:"timedOut"`
	Unavailable string  `json:"unavailable"`
}

type fault struct {
	Domain  string `json:"domain"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// unavailable tells a limit of the Mac's session from a fault in the Shortcut.
func (f *fault) unavailable() bool {
	return f.Domain == "WFUserInterfaceErrorDomain" || f.Domain == "NSCocoaErrorDomain" && f.Code == 4099
}

func (e *engine) runOnApple(runner AppleRunner, data []byte, add func(Finding)) *AppleRun {
	for _, made := range e.decisions {
		if !made.known && e.program.actions[made.action].short() != "choosefrommenu" {
			return &AppleRun{Skipped: fmt.Sprintf("Action %d depends on a value only a device can give. Add a sample for it to check this run in Apple's engine.", made.action+1)}
		}
	}
	var request, err = e.appleRequest(data)
	if err != nil {
		return &AppleRun{Skipped: err.Error()}
	}
	var encoded bytes.Buffer
	if err = plist.NewBinaryEncoder(&encoded).Encode(request); err != nil {
		return &AppleRun{Skipped: "The run could not be sent: " + err.Error()}
	}
	var raw, runErr = runner(encoded.Bytes())
	var answer appleAnswer
	if runErr != nil {
		return &AppleRun{Skipped: "The Mac did not answer: " + truncate(runErr.Error(), 300)}
	}
	if err = json.Unmarshal(raw, &answer); err != nil || answer.Unavailable != "" {
		return &AppleRun{Skipped: "The Mac could not run it: " + truncate(answer.Unavailable+" "+string(raw), 300)}
	}
	return e.compareApple(request, answer, add)
}

func (e *engine) appleRequest(data []byte) (appleRequest, error) {
	var request = appleRequest{Shortcut: map[string]any{}, Stubs: map[string]appleSupply{}, TimeZone: e.zone.String()}
	if _, err := plist.Unmarshal(data, &request.Shortcut); err != nil {
		return request, err
	}
	var removed, err = e.fixMenus(request.Shortcut)
	if err != nil {
		return request, err
	}
	request.removed = removed
	var actions, _ = request.Shortcut["WFWorkflowActions"].([]any)
	for _, action := range e.program.actions {
		var key = strconv.Itoa(action.Index + 1)
		if removed[action.Index] || runsOnApple(action) && !e.mockedActions[action.Index] {
			request.Allowed = append(request.Allowed, key)
			continue
		}
		var supply = appleSupply{Values: []any{}, Fail: e.failedActions[action.Index]}
		for _, output := range e.trace[action.Index] {
			var items = []any{}
			for _, item := range output {
				items = append(items, appleValue(item))
			}
			supply.Values = append(supply.Values, items)
		}
		request.Stubs[key] = supply
		// The Mac never even sees the real action, so nothing in it can happen
		// there. An empty action holds its place and its output.
		var parameters = map[string]any{}
		for _, name := range []string{"UUID", "CustomOutputName"} {
			if value, ok := action.Params[name]; ok {
				parameters[name] = value
			}
		}
		actions[action.Index] = map[string]any{"WFWorkflowActionIdentifier": nativePrefix + placeholder(e.trace[action.Index]), "WFWorkflowActionParameters": parameters}
	}
	var input, inputErr = sampleValue(e.scenario.Input, e.zone)
	if inputErr != nil {
		return request, inputErr
	}
	for _, item := range input {
		request.Input = append(request.Input, appleValue(item))
	}
	return request, nil
}

// placeholder picks an action with the same kind of output. Apple settles from it
// which comparisons a condition on that output allows.
func placeholder(outputs [][]Value) string {
	for _, output := range outputs {
		if len(output) > 0 {
			switch plain(output[0]).(type) {
			case Number, Bool:
				return "number"
			case *Dict:
				return "dictionary"
			case Date:
				return "date"
			case Link:
				return "url"
			}
			break
		}
	}
	return "gettext"
}

// fixMenus keeps only the choice this run made. A menu needs a screen, and
// blanking the rest keeps every action's number.
func (e *engine) fixMenus(shortcut map[string]any) (map[int]bool, error) {
	var removed = map[int]bool{}
	var actions, _ = shortcut["WFWorkflowActions"].([]any)
	type menu struct{ start, branch int }
	var open []menu
	for _, action := range e.program.actions {
		var blank bool
		if action.isControl() && action.short() == "choosefrommenu" {
			blank = true
			switch action.mode() {
			case 0:
				open = append(open, menu{action.Index, -1})
			case 1:
				open[len(open)-1].branch++
			case 2:
				if id := action.text("UUID"); id != "" && e.program.isRead(id) {
					return nil, fmt.Errorf("a menu whose result is used cannot run without a screen")
				}
				open = open[:len(open)-1]
			}
		}
		for _, current := range open {
			var made = e.menuChoices[current.start]
			if len(made) > 1 {
				return nil, fmt.Errorf("a menu that is answered differently each time cannot run without a screen")
			}
			blank = blank || !made[current.branch]
		}
		if blank {
			removed[action.Index] = true
			actions[action.Index] = map[string]any{"WFWorkflowActionIdentifier": nativePrefix + "nothing", "WFWorkflowActionParameters": map[string]any{}}
		}
	}
	return removed, nil
}

func (e *engine) compareApple(request appleRequest, answer appleAnswer, add func(Finding)) *AppleRun {
	var run = &AppleRun{Seconds: answer.Seconds, Output: truncate(appleText(answer.Output), 400)}
	var uses, reported = map[int]int{}, map[int]bool{}
	var guessed bool // a placeholder stood in for a device value
	for _, outputs := range e.trace {
		for _, output := range outputs {
			guessed = guessed || hasUnknown(output)
		}
	}
	var tell = func(code string, severity Severity, index int, format string, arguments ...any) {
		if reported[index] {
			return
		}
		reported[index] = true
		var message = fmt.Sprintf(format, arguments...)
		run.Differences = append(run.Differences, fmt.Sprintf("Action %d: %s", index+1, message))
		add(Finding{Code: code, Severity: severity, Action: index, Message: message})
	}
	for _, step := range answer.Steps {
		var index = step.Action - 1
		if index < 0 || index >= len(e.program.actions) || e.program.actions[index].isControl() {
			continue
		}
		if _, supplied := request.Stubs[strconv.Itoa(step.Action)]; supplied {
			run.Supplied++
			continue
		}
		if request.removed[index] || e.program.actions[index].short() == "comment" {
			continue // Apple reports no output of its own for a comment
		}
		var use = uses[index]
		uses[index]++
		if step.Error != nil && step.Error.unavailable() {
			run.Skipped = fmt.Sprintf("Stopped at action %d, which needs a screen or a system service the Mac does not offer here. The steps before it were compared.", step.Action)
			break
		}
		if step.Error != nil {
			var severity = SeverityError
			var hint string
			if guessed {
				severity, hint = SeverityWarning, " Give samples for the device values to be sure."
			}
			if e.failed == nil {
				tell("E_APPLE_FAILED", severity, index, "Apple's engine stopped here: %s%s", step.Error.Message, hint)
			}
			continue
		}
		var expected = e.trace[index]
		if use >= len(expected) {
			if _, planned := e.trace[index]; e.failed == nil && (!planned || !e.truncated) {
				tell("W_APPLE_DIFFERS", SeverityWarning, index, "Apple's engine ran this more often than the simulated run.")
			}
			continue
		}
		run.Compared++
		if !e.sameOnApple(expected[use], step.Out) {
			tell("W_APPLE_DIFFERS", SeverityWarning, index, "Apple's engine returned %q, and the simulated run %q. Trust Apple's.", truncate(appleText(step.Out), 200), truncate(joinText(expected[use], "\n"), 200))
		}
	}
	if run.Skipped != "" {
		run.OK = len(run.Differences) == 0
		return run
	}
	if answer.TimedOut {
		run.Differences = append(run.Differences, "Apple's engine did not finish in time.")
	} else if answer.Error != nil && e.failed == nil && len(run.Differences) == 0 {
		run.Differences = append(run.Differences, "Apple's engine stopped: "+answer.Error.Message)
	} else if answer.Error == nil && e.failed != nil {
		run.Differences = append(run.Differences, "Apple's engine finished, although the simulated run stopped with an error.")
	} else if e.failed == nil && !e.lastOnly && !e.sameOnApple(e.output, answer.Output) {
		run.Differences = append(run.Differences, fmt.Sprintf("Apple's final output is %q, and the simulated run's %q. Trust Apple's.", truncate(appleText(answer.Output), 200), truncate(joinText(e.output, "\n"), 200)))
	}
	run.OK = len(run.Differences) == 0
	return run
}

// appleValue is the property-list form of a sample.
func appleValue(value Value) any {
	switch typed := plain(value).(type) {
	case wideInteger:
		return int64(typed)
	case Number:
		if number := float64(typed); number == math.Trunc(number) && math.Abs(number) < 1e15 {
			return int64(number)
		}
		return float64(typed)
	case Bool:
		return bool(typed)
	case Date:
		return typed.Time.UTC()
	case Link:
		return map[string]any{"$url": string(typed)}
	case File:
		return map[string]any{"$file": typed.Name, "data": typed.Data}
	case List:
		var items = []any{}
		for _, item := range typed {
			items = append(items, appleValue(item))
		}
		return items
	case *Dict:
		var out = map[string]any{}
		for _, key := range typed.keys {
			out[key] = appleValue(typed.values[key])
		}
		return out
	}
	return textOf(value)
}

// sameOnApple ignores differences in type that Shortcuts itself does not show,
// such as 6 and its text.
func (e *engine) sameOnApple(expected []Value, actual []any) bool {
	if hasUnknown(expected) || strings.Contains(joinText(expected, ""), "‹") {
		return true
	}
	if len(expected) == 1 {
		if list, ok := expected[0].(List); ok && len(actual) != 1 {
			expected = list
		}
	}
	if len(expected) != len(actual) {
		return joinText(expected, "\n") == "" && appleText(actual) == ""
	}
	for index := range expected {
		if !e.sameValue(expected[index], actual[index]) {
			return false
		}
	}
	return true
}

func (e *engine) sameValue(expected Value, actual any) bool {
	if actual == "<deep>" {
		return true // the Mac reports only the first levels of a dictionary
	}
	switch typed := plain(expected).(type) {
	case File:
		return true // the Mac reports a file by name only
	case Quantity:
		return true
	case Date:
		var got, err = time.Parse(time.RFC3339, fmt.Sprint(actual))
		return err != nil || got.Unix() == typed.Unix() || typed.Sub(e.now).Abs() < time.Hour && time.Since(got).Abs() < time.Hour
	case Number:
		var got, isNumber = actual.(float64)
		if isNumber {
			return math.Abs(got-float64(typed)) <= 1e-9*math.Max(1, math.Abs(got))
		}
	case Bool:
		switch got := actual.(type) {
		case bool:
			return got == bool(typed)
		case float64:
			return got != 0 == bool(typed)
		}
	case List:
		var got, isList = actual.([]any)
		if !isList || len(got) != len(typed) {
			return false
		}
		for index := range typed {
			if !e.sameValue(typed[index], got[index]) {
				return false
			}
		}
		return true
	case *Dict:
		var got, isDict = actual.(map[string]any)
		if !isDict || len(got) != len(typed.keys) {
			return false
		}
		for key, value := range got {
			var wanted, exists = typed.values[key]
			if !exists || !e.sameValue(wanted, value) {
				return false
			}
		}
		return true
	}
	// Both sides write dates inside text in their own style.
	var wanted, got = datePattern.ReplaceAllString(textOf(expected), "date"), datePattern.ReplaceAllString(appleText([]any{actual}), "date")
	return wanted == got || sortedJSON(wanted) == sortedJSON(got)
}

var datePattern = regexp.MustCompile(`\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ|\d{1,2} [A-Z][a-z]{2} \d{4} at \d\d:\d\d|[A-Z][a-z]{2} \d{1,2}, \d{4} at \d{1,2}:\d\d[\s\x{202f}][AP]M`)

// sortedJSON gives every dictionary in a text the same key order, which
// Shortcuts does not promise.
func sortedJSON(text string) string {
	var sorted strings.Builder
	for {
		var start = strings.IndexAny(text, "{[")
		if start < 0 {
			sorted.WriteString(text)
			return sorted.String()
		}
		sorted.WriteString(text[:start])
		var decoder = json.NewDecoder(strings.NewReader(text[start:]))
		var value any
		var length = 1
		if decoder.Decode(&value) == nil {
			length = int(decoder.InputOffset())
			var encoded, _ = json.Marshal(value)
			sorted.Write(encoded)
		} else {
			sorted.WriteByte(text[start])
		}
		text = text[start+length:]
	}
}

func appleText(items []any) string {
	var parts []string
	for _, item := range items {
		switch typed := item.(type) {
		case nil:
			parts = append(parts, "")
		case string:
			parts = append(parts, typed)
		case float64:
			parts = append(parts, formatNumber(typed))
		case bool:
			parts = append(parts, textOf(Bool(typed)))
		case []any:
			parts = append(parts, appleText(typed))
		default:
			var encoded, _ = json.Marshal(typed)
			parts = append(parts, string(encoded))
		}
	}
	return strings.Join(parts, "\n")
}
