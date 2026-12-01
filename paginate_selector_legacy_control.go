package main

import (
	"strings"

	"github.com/electrikmilk/cherri/internal/language/types"
)

// A branch yield is encoded at the original branch position, before If/Menu
// can collapse false/empty/None output. The ordinary parser still owns every
// condition, item, group UUID and closure; this is not a second source parser.
func legacySelectedBranchYield(block *legacyScopedBlock, step *legacyScopedStep, start, depth int) {
	group, found := controlFlowGroups[depth]
	if !found || (group.groupType != Conditional && group.groupType != Menu) {
		parserError("E_PAGINATE_SELECTOR_YIELD: an inner selector yield must end an original If or Menu branch")
	}
	skipInlineWhitespace()
	var argument actionArgument
	collectValue(&argument.valueType, &argument.value, '\n')
	result := legacySelectedResultType(argument, step.vars)
	if !legacySelectedResultAllowed(result) {
		parserError("E_PAGINATE_SELECTOR_RESULT: a branch result requires an authenticated value and recursive layout")
	}
	output := &legacySelectedValue{Type: result, Cell: true, Owner: block}
	kind, outputType := "encode", Dict
	if !block.selector {
		// A cache branch may forward only an already-authenticated sequence.
		// Native arrays, marker-looking Dictionaries and individual cells do
		// not acquire the selector's layout from their apparent contents.
		info := legacySelectedInfo(argument, step.vars)
		var list types.ListType
		var sequence bool
		if info != nil {
			list, sequence = info.Type.(types.ListType)
		}
		if block.cache == nil || info == nil || info.Cell || info.Owner == nil || !sequence || !list.ExplicitValueCells() {
			parserError("E_BLOCK_EARLY_YIELD: Legacy yield must be the final value of this scoped body")
		}
		output = &legacySelectedValue{Type: list, Owner: block}
		kind, outputType = "sequence", Arr
	}
	call := action{ident: "__selected_branch_yield", def: &actionDefinition{outputType: outputType},
		selected: &legacySelectedOperation{Kind: kind, Source: argument, Output: output}}
	tokens = append(tokens, token{typeof: Action, valueType: Action, value: call})
	for char != -1 {
		if char == ' ' || char == '\t' || char == '\n' {
			advance()
			continue
		}
		if commentAhead() {
			collectComment()
			continue
		}
		break
	}
	if char != '}' && !(group.groupType == Menu && strings.TrimSpace(lookAheadUntil(' ')) == "item") {
		parserError("E_BLOCK_EARLY_YIELD: no statement may follow a selector branch yield")
	}
	step.tokens = append([]token(nil), tokens[start:]...)
	block.steps = append(block.steps, *step)
}

// This proof consumes the existing token groups and each captured lexical
// environment. Every normal branch must end in its own encoded yield; missing
// else/cases and effects after a yield cannot acquire result-cell authority.
func legacySelectedControlResult(block *legacyScopedBlock, closing *legacyScopedStep, target string) *legacySelectedValue {
	type frame struct {
		group    string
		kind     tokenType
		tail     *legacySelectedValue
		branches []*legacySelectedValue
		selected bool
		elseSeen bool
		items    int
	}
	var stack []*frame
	steps := append(append([]legacyScopedStep(nil), block.steps...), *closing)
	for _, step := range steps {
		for _, item := range step.tokens {
			if item.typeof == Comment {
				continue
			}
			control := item.typeof == Conditional || item.typeof == Menu || item.typeof == Repeat || item.typeof == RepeatWithEach
			if control && item.valueType == EndClosure {
				if len(stack) == 0 || stack[len(stack)-1].group != item.ident {
					parserError("E_PAGINATE_SELECTOR_GROUP: the original control identity is incomplete")
				}
				last := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				var selected *legacySelectedValue
				if last.selected {
					valid := last.kind == Conditional && last.elseSeen || last.kind == Menu && last.items > 0
					last.branches = append(last.branches, last.tail)
					var results []types.Type
					for _, branch := range last.branches {
						if branch == nil || branch.Cell != block.selector || branch.Owner != block {
							valid = false
							continue
						}
						results = append(results, branch.Type)
					}
					if !valid {
						parserError("E_PAGINATE_SELECTOR_BRANCHES: each If/Menu path requires one final selector yield")
					}
					result := legacySelectedJoinType(results...)
					if !legacySelectedResultAllowed(result) {
						parserError("E_PAGINATE_SELECTOR_RESULT: unsupported branch result union")
					}
					if !block.selector {
						// A declaration joins one actual sequence layout. Distinct
						// element types or storage alternatives need another codec;
						// semantic assignability alone cannot select either branch.
						list, sequence := result.(types.ListType)
						if block.cache == nil || !sequence || !list.ExplicitValueCells() {
							parserError("E_CACHE_VALUE_TYPE: selected sequence branches require one exact List type and layout")
						}
						for _, branch := range last.branches {
							if !result.Equals(branch.Type) || !types.SameValueCellLayout(result, branch.Type) {
								parserError("E_CACHE_VALUE_TYPE: selected sequence branches require one exact List type and layout")
							}
						}
					}
					selected = &legacySelectedValue{Type: result, Cell: block.selector, Owner: block}
				}
				if item.ident == target {
					return selected
				}
				if len(stack) != 0 {
					parent := stack[len(stack)-1]
					parent.tail = selected
					if name, okay := item.value.(string); okay && name != "" {
						parent.tail = nil
					}
					parent.selected = parent.selected || parent.tail != nil
				}
				continue
			}
			if item.typeof == Item || item.typeof == Conditional && item.valueType == Else {
				if len(stack) == 0 || stack[len(stack)-1].group != item.ident {
					parserError("E_PAGINATE_SELECTOR_GROUP: branch identity mismatch")
				}
				last := stack[len(stack)-1]
				if item.typeof == Item {
					if last.kind != Menu {
						parserError("E_PAGINATE_SELECTOR_GROUP: item outside original Menu")
					}
					if last.items > 0 {
						last.branches = append(last.branches, last.tail)
					}
					last.items++
				} else {
					if last.kind != Conditional || last.elseSeen {
						parserError("E_PAGINATE_SELECTOR_GROUP: duplicate or unmatched else")
					}
					last.branches = append(last.branches, last.tail)
					last.elseSeen = true
				}
				last.tail = nil
				continue
			}
			if control {
				stack = append(stack, &frame{group: item.ident, kind: item.typeof})
				continue
			}
			if len(stack) == 0 {
				continue
			}
			last := stack[len(stack)-1]
			last.tail = nil
			if item.typeof == Action && item.valueType == Action {
				if call, okay := item.value.(action); okay && call.selected != nil && (call.selected.Kind == "encode" || call.selected.Kind == "sequence") {
					last.tail = call.selected.Output
					last.selected = true
				}
			}
		}
	}
	parserError("E_PAGINATE_SELECTOR_GROUP: original control end not found")
	return nil
}

func legacySelectedInterpolationBoundary(name string) {
	argument := actionArgument{valueType: Variable, value: varValue{valueType: Variable, value: name}}
	if info := legacySelectedInfo(argument, variables); info != nil && (info.Cell || types.PrivateValueTransport(info.Type)) {
		parserError("E_PAGINATE_SELECTOR_ESCAPE: selected cells cannot be interpolated; use a typed consumer before native text conversion")
	}
}

func legacySelectedOpenLoopDepth() int {
	depth := 0
	for index := 1; index <= groupingIdx; index++ {
		group := controlFlowGroups[index]
		if !group.pendingLoopHeader && (group.groupType == Repeat || group.groupType == RepeatWithEach) {
			depth++
		}
	}
	return depth
}

// Count and Each share native suffix depth. A newly parsed header is still
// pending, so its producer and enclosing aliases exclude the future loop.
// Page/selector bodies contribute hidden native loops through their scope.
func legacyNativeRepeatOrdinal() int {
	depth := legacySelectedOpenLoopDepth() + 1
	if legacyScopedParsing != nil {
		depth += legacyScopedParsing.nativeLoopExtra
	}
	return depth
}

func legacySelectedRefreshRepeatCounters(state *legacyScopedParseState) {
	if state == nil || state.nativeLoopExtra == 0 {
		return
	}
	// This affects only source inside a shared page or selector macro region.
	// Both original aliases address the same actual open native loop depth.
	next := legacyNativeRepeatOrdinal()
	repeatItemIndex, repeatIndexDepth = next, next
}
