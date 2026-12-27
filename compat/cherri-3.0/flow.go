package main

import "maps"

func constantNumber(kind tokenType, value any) (float64, bool) {
	if ref, ok := value.(varValue); ok && ref.constant && ref.getAs == "" && ref.coerce == "" {
		var def = variables[ref.value.(string)]
		return literalNumber(def.valueType, def.value)
	}
	return literalNumber(kind, value)
}

// Fold a compound guard only when its known comparisons decide the branch.
func numericCondition(test WFConditions) (bool, bool) {
	if len(test.conditions) == 0 {
		return false, false
	}
	var all = test.WFActionParameterFilterPrefix != conditionFilterPrefixes[Or]
	var known = true
	for _, c := range test.conditions {
		value, ok := numericComparison(c)
		if !ok {
			known = false
		} else if value != all {
			// One false conjunct or one true disjunct decides the result.
			return value, true
		}
	}
	return all, known
}

func numericComparison(c condition) (bool, bool) {
	if len(c.arguments) != 2 {
		return false, false
	}
	var a, b = c.arguments[0], c.arguments[1]
	var x, knownX = constantNumber(a.valueType, a.value)
	var y, knownY = constantNumber(b.valueType, b.value)
	if !knownX || !knownY {
		return false, false
	}
	switch c.condition {
	case conditions[Is]:
		return x == y, true
	case conditions[Not]:
		return x != y, true
	case conditions[GreaterThan]:
		return x > y, true
	case conditions[GreaterOrEqual]:
		return x >= y, true
	case conditions[LessThan]:
		return x < y, true
	case conditions[LessOrEqual]:
		return x <= y, true
	}
	return false, false
}

// Successors are token offsets. len(body) is normal fallthrough. Enter a
// branch after its divider and jump past its siblings when leaving it.
func successors(body []token) [][]int {
	var edges = make([][]int, len(body))
	var stack []int
	var dividers = map[int][]int{}
	for i, t := range body {
		edges[i] = []int{i + 1}
		switch {
		case t.typeof == loopBinding:
			continue
		case t.valueType == EndClosure:
			var start = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			switch t.typeof {
			case Repeat, RepeatWithEach:
				var count, literal = constantNumber(body[start].valueType, body[start].value)
				if t.typeof == RepeatWithEach {
					count, literal = float64(body[start].itemCount), body[start].knownCount
				}
				literal = literal && count == float64(int(count))
				if !literal || count <= 0 {
					edges[start] = []int{i + 1}
				}
				if !literal {
					edges[start] = append(edges[start], start+1)
				}
				if !literal || count > 1 {
					edges[i] = append(edges[i], start+1)
				}
			case Conditional, Menu:
				var exhaustive bool
				var branches = dividers[start]
				if t.typeof == Conditional {
					branches = append([]int{start}, branches...)
				}
				edges[start] = nil
				for _, divider := range branches {
					if divider != start {
						edges[divider] = []int{i + 1}
					}
					if exhaustive {
						continue
					}
					if test, ok := body[divider].value.(WFConditions); ok {
						if taken, known := numericCondition(test); known {
							if !taken {
								continue
							}
							exhaustive = true
						}
					} else if t.typeof == Conditional {
						exhaustive = true
					}
					edges[start] = append(edges[start], divider+1)
				}
				if !exhaustive && (t.typeof == Conditional || len(branches) == 0) {
					edges[start] = append(edges[start], i+1)
				}
			}
		case t.typeof == Item || t.typeof == Conditional && t.valueType == Else:
			if len(stack) == 0 {
				continue
			}
			var start = stack[len(stack)-1]
			dividers[start] = append(dividers[start], i)
		case t.typeof == Conditional || t.typeof == Menu || t.typeof == Repeat || t.typeof == RepeatWithEach:
			stack = append(stack, i)
		case t.valueType == Action:
			if terminal, _ := functionExit(t.value.(action)); terminal {
				edges[i] = nil
			}
		}
	}
	return edges
}

func functionExit(call action) (terminal, output bool) {
	if call.def == nil {
		return
	}
	var identifier = sharedIdentifier(call.ident, call.def)
	var fixed = call.def.appendParams
	if call.ident == "rawAction" && len(call.args) > 0 {
		identifier, _ = call.args[0].value.(string)
		if len(call.args) > 1 {
			fixed, _ = call.args[1].value.(map[string]any)
		}
	}
	switch identifier {
	case "is.workflow.actions.exit":
		return true, false
	case "is.workflow.actions.output":
		if fixed["WFOutput"] != nil {
			return true, true
		}
		for i, p := range call.def.parameters {
			if p.key == "WFOutput" && i < len(call.args) && call.args[i].valueType != Nil {
				return true, true
			}
		}
		return true, false
	}
	return
}

func returnsValue(body []token) bool {
	var edges = successors(body)
	var seen = make([]bool, len(body))
	var work = []int{0}
	for len(work) > 0 {
		var i = work[0]
		work = work[1:]
		if i == len(body) {
			return false
		}
		if seen[i] {
			continue
		}
		seen[i] = true
		if len(edges[i]) == 0 {
			if _, output := functionExit(body[i].value.(action)); !output {
				return false
			}
		}
		work = append(work, edges[i]...)
	}
	return true
}

// Track only proven numbers and numeric lists. Intersect at joins, including
// the back edge of a loop. A numeric append preserves element type, not length.
type numericFacts map[string]tokenType

func (facts numericFacts) kind(t token) tokenType {
	switch t.valueType {
	case Arr:
		var items, _ = t.value.([]any)
		for _, item := range items {
			switch item.(type) {
			case int, float64:
			default:
				return ""
			}
		}
		return Arr
	case Variable:
		if ref, ok := t.value.(varValue); ok {
			if ref.coerce == "number" || ref.loopIndex {
				return Integer
			}
			if ref.getAs == "" && ref.coerce == "" {
				return facts[ref.value.(string)]
			}
		}
	default:
		switch effectiveType(varValue{valueType: t.valueType, value: t.value}) {
		case Integer, Float:
			return Integer
		}
	}
	return ""
}

func inferLoopArithmetic() {
	var needed bool
	for _, t := range tokens {
		if t.itemGroup != "" {
			needed = true
			break
		}
	}
	if !needed {
		return
	}
	var edges = successors(tokens)
	// Straight-line instructions can pass the same map forward. Only
	// joins need a saved copy for later incoming paths.
	var incoming = make([]int, len(tokens)+1)
	for _, next := range edges {
		for _, j := range next {
			incoming[j]++
		}
	}
	var inputs = make([]numericFacts, len(tokens)+1)
	inputs[0] = numericFacts{}
	var work = []int{0}
	for len(work) > 0 {
		var i = work[0]
		work = work[1:]
		if i == len(tokens) {
			continue
		}
		var t = tokens[i]
		var out = inputs[i]
		if incoming[i] > 1 {
			out = maps.Clone(out)
		}
		if t.itemGroup != "" {
			var ref = t.value.(varValue)
			ref.valueType = Variable
			if out[t.itemGroup] == Arr && out[t.ident] == Integer {
				ref.valueType = Integer
			}
			tokens[i].value = ref
		}
		out.apply(t)
		for _, j := range edges[i] {
			if incoming[j] == 1 {
				inputs[j] = out
				if len(edges[i]) > 1 {
					inputs[j] = maps.Clone(out)
				}
				work = append(work, j)
				continue
			}
			var changed = inputs[j] == nil
			if changed {
				inputs[j] = maps.Clone(out)
			} else {
				for k, v := range inputs[j] {
					if out[k] != v {
						delete(inputs[j], k)
						changed = true
					}
				}
			}
			if changed {
				work = append(work, j)
			}
		}
	}
}

func (facts numericFacts) apply(t token) {
	switch t.typeof {
	case Variable:
		facts[t.ident] = facts.kind(t)
	case RepeatWithEach:
		// Snapshot the iterable at entry. Writes inside the loop affect
		// later reads of the list, not the current Repeat Item.
		if t.valueType != EndClosure {
			facts[t.ident] = facts.kind(t)
		}
	case AddTo, SubFrom, MultiplyBy, DivideBy:
		if t.itemGroup != "" {
			if facts[t.itemGroup] != Arr {
				delete(facts, t.ident)
			}
		} else if facts.kind(t) != Integer {
			delete(facts, t.ident)
		}
	default:
		return
	}
	if facts[t.ident] == "" {
		delete(facts, t.ident)
	}
}

// Only unconditional, direct operands can justify a refusal. Keep the
// operand's original location without moving the continuing parser.
func flowDiagnostic(direct bool, line, column int, message string) {
	var oldLine, oldColumn = lineIdx, lineCharIdx
	lineIdx, lineCharIdx = line, column
	defer func() { lineIdx, lineCharIdx = oldLine, oldColumn }()
	if direct && groupingIdx == 0 {
		for _, t := range tokens {
			switch t.typeof {
			case Conditional, Repeat, RepeatWithEach, Menu:
				direct = false
			}
			if call, ok := t.value.(action); ok {
				if terminal, _ := functionExit(call); terminal || call.ident == "runSelf" {
					direct = false
				}
			}
			if !direct {
				break
			}
		}
		if direct {
			parserError(message)
		}
	}
	parserWarning(message)
}
