/*
 * Copyright (c) Cherri
 */

package shortcutdebug

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode/utf16"

	"howett.net/plist"
)

const nativePrefix = "is.workflow.actions."

type Action struct {
	Index      int
	Identifier string
	Params     map[string]any
}

func (a Action) short() string { return strings.TrimPrefix(a.Identifier, nativePrefix) }

func (a Action) text(key string) string {
	var text, _ = a.Params[key].(string)
	return text
}

func (a Action) mode() int {
	var mode, _ = toFloat(a.Params["WFControlFlowMode"])
	return int(mode)
}

func (a Action) name() string {
	for _, key := range []string{"CustomOutputName", "WFVariableName"} {
		var name = a.text(key)
		if name != "" && !strings.HasPrefix(name, "_cherri") && !strings.HasPrefix(name, "__cherri") {
			return name
		}
	}
	return ""
}

func (a Action) isControl() bool {
	switch a.short() {
	case "conditional", "repeat.count", "repeat.each", "choosefrommenu":
		return true
	}
	return false
}

type node struct {
	action   Action
	branches []branch // control flow only; branches[0] belongs to action itself
	end      Action
}

type branch struct {
	marker Action
	body   []node
}

type program struct {
	name      string
	actions   []Action
	nodes     []node
	questions []map[string]any
	generated map[int]bool
	jsonKeys  map[string]bool // Get Dictionary Value on decoded JSON, for legacy equality
	numbers   *NumberTypes    // found when first needed
}

func toFloat(raw any) (float64, bool) {
	switch typed := raw.(type) {
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case uint64:
		return float64(typed), true
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case bool:
		if typed {
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

func loadProgram(data []byte) (*program, error) {
	if len(data) >= 4 && string(data[:4]) == "AEA1" {
		return nil, fmt.Errorf("this Shortcut is signed and cannot be read; debug the unsigned build")
	}
	var root map[string]any
	if _, err := plist.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("not a readable Shortcut: %w", err)
	}
	var rawActions, ok = root["WFWorkflowActions"].([]any)
	if !ok {
		return nil, fmt.Errorf("not a Shortcut: WFWorkflowActions is missing")
	}
	var out = &program{}
	out.name, _ = root["WFWorkflowName"].(string)
	for index, raw := range rawActions {
		var dict, isDict = raw.(map[string]any)
		if !isDict {
			return nil, fmt.Errorf("action %d is not a dictionary", index+1)
		}
		var action = Action{Index: index}
		action.Identifier, _ = dict["WFWorkflowActionIdentifier"].(string)
		action.Params, _ = dict["WFWorkflowActionParameters"].(map[string]any)
		if action.Params == nil {
			action.Params = map[string]any{}
		}
		out.actions = append(out.actions, action)
	}
	if questions, exists := root["WFWorkflowImportQuestions"].([]any); exists {
		for _, raw := range questions {
			if question, isDict := raw.(map[string]any); isDict {
				out.questions = append(out.questions, question)
			}
		}
	}
	out.applySetupAnswers()
	out.generated = generatedActions(out.actions)
	return out, nil
}

// applySetupAnswers fills in what the person importing the Shortcut would accept
// by default. The original compiler leaves those fields empty in the action.
func (p *program) applySetupAnswers() {
	for _, question := range p.questions {
		var index, ok = toFloat(question["ActionIndex"])
		var key, _ = question["ParameterKey"].(string)
		var answer, exists = question["DefaultValue"]
		if ok && exists && key != "" && int(index) >= 0 && int(index) < len(p.actions) {
			p.actions[int(index)].Params[key] = answer
		}
	}
}

// callerInputName is where our compiler keeps the Shortcut's own input.
const callerInputName = "_cherri_caller_input"

var dispatchKey = regexp.MustCompile(`^((has_)?arg_\d+|arguments|function)$`)

// generatedActions marks function dispatch and other plumbing the compilers
// add. It still runs, but an author has nothing to learn from its outputs.
func generatedActions(actions []Action) map[int]bool {
	var generated = map[int]bool{}
	var groups = map[string]bool{}
	var producers = map[string]bool{}
	for _, action := range actions {
		if action.short() == "runworkflow" {
			continue // the call itself is authored; its result matters
		}
		var encoded, _ = json.Marshal(action.Params)
		// Reading the Shortcut's input is the author's doing, whatever holds it.
		var text = strings.ReplaceAll(string(encoded), `"VariableName":"`+callerInputName+`"`, "")
		var hit = dispatchKey.MatchString(action.text("WFDictionaryKey")) || strings.Contains(text, "_cherri_") || strings.Contains(text, "cherri_functions")
		if !hit && action.short() != "showresult" {
			walkReferences(action.Params, func(ref map[string]any) {
				var id, _ = ref["OutputUUID"].(string)
				hit = hit || (producers[id] && action.isControl())
			})
		}
		var group = action.text("GroupingIdentifier")
		if group != "" && action.mode() != 0 {
			hit = groups[group]
		}
		if !hit {
			continue
		}
		generated[action.Index] = true
		if group != "" {
			groups[group] = true
		}
		if id := action.text("UUID"); id != "" {
			producers[id] = true
		}
	}
	markDispatchHelpers(actions, generated)
	return generated
}

// markDispatchHelpers adds what the first pass cannot recognize by itself: an
// unnamed text or dictionary that only dispatch actions read, and the stop that
// ends the dispatch block.
func markDispatchHelpers(actions []Action, generated map[int]bool) {
	var readers = map[string][]int{}
	for _, action := range actions {
		walkReferences(action.Params, func(ref map[string]any) {
			var id, _ = ref["OutputUUID"].(string)
			readers[id] = append(readers[id], action.Index)
		})
	}
	markDispatchBlocks(actions, generated)
	var open []bool // for each open block, whether it is a dispatch block
	for _, action := range actions {
		if action.isControl() {
			switch action.mode() {
			case 0:
				open = append(open, generated[action.Index])
			case 2:
				if len(open) > 0 {
					open = open[:len(open)-1]
				}
			}
			continue
		}
		switch action.short() {
		case "exit", "output":
			if action.short() == "output" && action.Params["WFOutput"] != nil {
				continue
			}
			generated[action.Index] = len(open) > 0 && open[len(open)-1]
		case "gettext", "detect.dictionary":
			var used = readers[action.text("UUID")]
			var onlyDispatch = len(used) > 0 && action.name() == ""
			for _, index := range used {
				// A debug log is generated too, but what it records is the author's.
				onlyDispatch = onlyDispatch && generated[index] && actions[index].short() != "appendvariable"
			}
			generated[action.Index] = generated[action.Index] || onlyDispatch
		}
	}
}

// markDispatchBlocks marks a condition that holds nothing but dispatch actions,
// such as the check whether any input arrived at all.
func markDispatchBlocks(actions []Action, generated map[int]bool) {
	type block struct {
		markers  []int
		authored bool
	}
	var open []*block
	for _, action := range actions {
		var last = len(open) - 1
		if action.short() != "conditional" || action.mode() == 0 {
			if action.short() == "conditional" {
				open = append(open, &block{markers: []int{action.Index}})
			} else if last >= 0 && !generated[action.Index] && !passive(action) {
				open[last].authored = true
			}
			continue
		}
		if last < 0 {
			continue
		}
		open[last].markers = append(open[last].markers, action.Index)
		if action.mode() != 2 {
			continue
		}
		var closed = open[last]
		open = open[:last]
		var holdsDispatch bool
		for index := closed.markers[0] + 1; index < action.Index; index++ {
			holdsDispatch = holdsDispatch || generated[index]
		}
		if holdsDispatch && !closed.authored {
			for _, index := range closed.markers {
				generated[index] = true
			}
		} else if last > 0 && !generated[action.Index] {
			open[last-1].authored = true
		}
	}
}

// passive actions change nothing, so they do not make a block the author's own.
// The original compiler ends every dispatch branch with an empty output.
func passive(action Action) bool {
	switch action.short() {
	case "nothing", "gettext", "detect.dictionary":
		return true
	case "output":
		return action.Params["WFOutput"] == nil
	}
	return false
}

// buildTree reports broken nesting as findings; a damaged tree is not run.
func (p *program) buildTree(report func(Finding)) bool {
	var position int
	var valid = true
	var fail = func(action Action, message string) {
		valid = false
		report(Finding{Code: "E_CONTROL_FLOW", Severity: SeverityError, Action: action.Index, Message: message})
	}
	var parse func(owner *Action) []node
	parse = func(owner *Action) []node {
		var nodes []node
		for position < len(p.actions) {
			var action = p.actions[position]
			if !action.isControl() {
				nodes = append(nodes, node{action: action})
				position++
				continue
			}
			if action.mode() != 0 {
				if owner == nil {
					fail(action, "This block marker has no matching start.")
					position++
					continue
				}
				if owner.Identifier != action.Identifier || owner.text("GroupingIdentifier") != action.text("GroupingIdentifier") {
					fail(action, "This block marker closes a different block than the one that is open.")
				}
				return nodes
			}
			var current = node{action: action, branches: []branch{{marker: action}}}
			position++
			for {
				var body = parse(&action)
				current.branches[len(current.branches)-1].body = body
				if position >= len(p.actions) {
					fail(action, "This block is never closed.")
					break
				}
				var marker = p.actions[position]
				position++
				if marker.mode() == 2 {
					current.end = marker
					break
				}
				current.branches = append(current.branches, branch{marker: marker})
			}
			nodes = append(nodes, current)
		}
		return nodes
	}
	p.nodes = parse(nil)
	return valid
}

// walkReferences visits every variable attachment inside a parameter value.
func walkReferences(raw any, visit func(map[string]any)) {
	switch typed := raw.(type) {
	case map[string]any:
		if name, ok := typed["Type"].(string); ok {
			switch name {
			case "ActionOutput", "ExtensionInput", "CurrentDate", "Clipboard", "Ask", "DeviceDetails", "Input":
				visit(typed)
			case "Variable":
				if _, named := typed["VariableName"]; named {
					visit(typed)
				}
			}
		}
		for _, key := range sortedKeys(typed) {
			walkReferences(typed[key], visit)
		}
	case []any:
		for _, item := range typed {
			walkReferences(item, visit)
		}
	}
}

func sortedKeys(m map[string]any) []string {
	var keys = make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

type tokenPart struct {
	text string
	ref  map[string]any
}

// tokenParts splits a text token at its attachments. Ranges count UTF-16 code
// units, so slicing bytes or runes would misplace variables after an emoji.
func tokenParts(value map[string]any) ([]tokenPart, error) {
	var text, _ = value["string"].(string)
	var attachments, _ = value["attachmentsByRange"].(map[string]any)
	if len(attachments) == 0 {
		if strings.ContainsRune(text, '\uFFFC') {
			return []tokenPart{{text: text}}, fmt.Errorf("the text has a variable placeholder with no variable attached")
		}
		return []tokenPart{{text: text}}, nil
	}
	type span struct {
		start, length int
		ref           map[string]any
	}
	var spans []span
	for key, raw := range attachments {
		var current span
		if _, err := fmt.Sscanf(key, "{%d, %d}", &current.start, &current.length); err != nil {
			return nil, fmt.Errorf("the variable range %q cannot be read", key)
		}
		current.ref, _ = raw.(map[string]any)
		spans = append(spans, current)
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	var units = utf16.Encode([]rune(text))
	var parts []tokenPart
	var cursor int
	for _, current := range spans {
		if current.start < cursor || current.length != 1 || current.start >= len(units) || units[current.start] != 0xFFFC {
			return nil, fmt.Errorf("a variable is attached at position %d, where the text has no placeholder", current.start)
		}
		if current.start > cursor {
			parts = append(parts, tokenPart{text: string(utf16.Decode(units[cursor:current.start]))})
		}
		parts = append(parts, tokenPart{ref: current.ref})
		cursor = current.start + 1
	}
	if cursor < len(units) {
		parts = append(parts, tokenPart{text: string(utf16.Decode(units[cursor:]))})
	}
	return parts, nil
}

func walkTokenStrings(raw any, visit func(map[string]any)) {
	switch typed := raw.(type) {
	case map[string]any:
		if typed["WFSerializationType"] == "WFTextTokenString" {
			if value, ok := typed["Value"].(map[string]any); ok {
				visit(value)
			}
		}
		for _, key := range sortedKeys(typed) {
			walkTokenStrings(typed[key], visit)
		}
	case []any:
		for _, item := range typed {
			walkTokenStrings(item, visit)
		}
	}
}

func isWhole(n float64) bool { return n == math.Trunc(n) }

// isRead reports whether any action uses the output with this identifier.
func (p *program) isRead(id string) bool {
	var found bool
	for _, action := range p.actions {
		walkReferences(action.Params, func(ref map[string]any) { found = found || ref["OutputUUID"] == id })
	}
	return found
}
