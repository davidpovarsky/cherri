package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"unicode/utf8"
)

// Walk decoded keys before unmarshalling can collapse distinct spellings of
// the same key. Keep the original decoder for number kinds and syntax errors.
func checkLegacyLiteralKeys(raw string, end int) {
	if !strings.Contains(raw, "{") {
		return
	}
	var decoder = json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var visit func() error
	visit = func() error {
		var tok, err = decoder.Token()
		if err != nil {
			return err
		}
		var delim, ok = tok.(json.Delim)
		if !ok {
			return nil
		}
		var seen = map[string]bool{}
		for decoder.More() {
			if delim == '{' {
				var start = decoder.InputOffset()
				var k, err = decoder.Token()
				if err != nil {
					return err
				}
				var key, ok = k.(string)
				if !ok {
					return fmt.Errorf("expected key")
				}
				if seen[key] {
					var offset = start + int64(strings.IndexByte(raw[start:], '"'))
					var pos = end - utf8.RuneCountInString(raw[offset:])
					lineIdx, lineCharIdx = 0, 0
					for _, r := range chars[:pos] {
						if r == '\n' {
							lineIdx++
							lineCharIdx = 0
						} else {
							lineCharIdx++
						}
					}
					parserError(fmt.Sprintf("Duplicate dictionary key %q. Rename or remove the second key.", key))
				}
				seen[key] = true
			}
			if err := visit(); err != nil {
				return err
			}
		}
		_, err = decoder.Token()
		return err
	}
	_ = visit()
}

// The variable table retains initial values after reassignment. Only use a
// literal from the current straight-line region, before any possible mutation.
func legacyKnownArgument(arg actionArgument) actionArgument {
	ref, ok := argAsVarValue(arg)
	if !ok || ref.getAs != "" || ref.coerce != "" || ref.descriptor != nil {
		return arg
	}
	name, _ := ref.value.(string)
	if def := variables[name]; def.constant {
		return actionArgument{valueType: def.valueType, value: def.value}
	}
	for i := len(tokens) - 1; i >= 0; i-- {
		var t = tokens[i]
		switch t.typeof {
		case Conditional, Repeat, RepeatWithEach, Menu, Item:
			return arg
		case Variable, AddTo, SubFrom, MultiplyBy, DivideBy:
			if t.ident == name {
				if t.typeof == Variable {
					return actionArgument{valueType: t.valueType, value: t.value}
				}
				return arg
			}
		}
		if call, ok := t.value.(action); ok {
			id, params := legacyNativeCall(call)
			if id == "is.workflow.actions.setvariable" || id == "is.workflow.actions.appendvariable" {
				if target, ok := params["WFVariableName"].(string); !ok || target == name {
					return arg
				}
			}
		}
	}
	return arg
}

func checkLegacyListIndex(list, index actionArgument) {
	direct := index.valueType != Variable
	index = legacyKnownArgument(index)
	if index.valueType != Integer && index.valueType != Float {
		return
	}
	var n, ok = legacySelectedNumber(index.value)
	if !ok {
		return
	}
	if n < 1 {
		legacyFlowDiagnostic(direct, "getListItem positions start at 1. Use 1 for the first item.")
	}
	var size int
	switch v := legacyKnownArgument(list).value.(type) {
	case []any:
		size = len(v)
	case action:
		if v.ident != "list" {
			return
		}
		size = len(v.args)
	default:
		return
	}
	if n > float64(size) {
		legacyFlowDiagnostic(direct && list.valueType != Variable, fmt.Sprintf("getListItem position %g exceeds the list length %d. Check the count first and use a position between 1 and the count.", n, size))
	}
}

func checkLegacyDeclaredRead(name string) {
	checkLegacyRead(name, true)
}

func checkLegacyRead(name string, direct bool) {
	if !legacyDeclarations[name] || importedSymbolIsVariable[name] {
		return
	}
	if !legacyPathsCovered(tokens, name) {
		legacyFlowDiagnostic(direct, fmt.Sprintf("Variable @%s has no guaranteed value. Assign @%s = ... before reading it.", name, name))
	}
}

// With a name, every path reaching a read must have written it. Without
// one, every path out of a typed function must have produced a value.
func legacyPathsCovered(body []token, name string) bool {
	type branch struct{ entry, all, exhaustive, started bool }
	var stack []branch
	var covered bool
	for _, t := range body {
		switch {
		case t.valueType == EndClosure && len(stack) > 0:
			var b = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			covered = b.entry || b.exhaustive && b.all && covered
		case (t.typeof == Conditional && t.valueType == Else || t.typeof == Item) && len(stack) > 0:
			var b = &stack[len(stack)-1]
			if b.started {
				b.all = b.all && covered
			}
			b.started = true
			b.exhaustive = t.typeof == Item || t.value == nil
			covered = b.entry
		case t.typeof == Conditional || t.typeof == Menu || t.typeof == Repeat || t.typeof == RepeatWithEach:
			var times, _ = t.value.(int)
			stack = append(stack, branch{entry: covered, all: true, started: t.typeof != Menu, exhaustive: t.typeof == Repeat && times > 0})
		case covered:
			continue
		case name != "" && t.ident == name && (t.typeof == Variable || t.typeof == AddTo):
			covered = true
		case t.typeof == Action:
			var call, ok = t.value.(action)
			if !ok {
				continue
			}
			id, params := legacyNativeCall(call)
			switch id {
			case "is.workflow.actions.output":
				if name == "" && params["WFOutput"] == nil {
					return false
				}
				covered = true
			case "is.workflow.actions.exit":
				if name == "" {
					return false
				}
				covered = true
			case "is.workflow.actions.setvariable", "is.workflow.actions.appendvariable":
				covered = name != "" && params["WFVariableName"] == name
			}
		}
	}
	return covered
}

// An alias can change the spelling of an exit or a write without changing
// its native behavior. Inspect wire keys without running action builders.
func legacyNativeCall(call action) (string, map[string]any) {
	if call.ident == "rawAction" && len(call.args) > 0 {
		var id, _ = call.args[0].value.(string)
		var params map[string]any
		if len(call.args) > 1 {
			params, _ = call.args[1].value.(map[string]any)
			if raw, ok := call.args[1].value.(rawPlistDict); ok {
				params = raw.Data
			}
		}
		return id, params
	}
	if call.def == nil {
		return "", nil
	}
	var prev = currentAction
	currentAction = actionReference{identifier: call.ident, definition: *call.def}
	var id = getFullActionIdentifier()
	currentAction = prev
	var params = map[string]any{}
	for k, v := range call.def.appendParams {
		params[k] = v
	}
	for i, p := range call.def.parameters {
		if i < len(call.args) && call.args[i].valueType != Nil {
			params[p.key] = call.args[i].value
		}
	}
	return id, params
}

func legacyFlowDiagnostic(direct bool, message string) {
	if direct && groupingIdx == 0 && legacyScopedParsing == nil {
		certain := true
		for _, t := range tokens {
			switch t.typeof {
			case Conditional, Repeat, RepeatWithEach, Menu:
				certain = false
			}
			if call, ok := t.value.(action); ok {
				id, params := legacyNativeCall(call)
				if id == "is.workflow.actions.output" || id == "is.workflow.actions.exit" || id == "is.workflow.actions.runworkflow" || (id == "is.workflow.actions.setvariable" || id == "is.workflow.actions.appendvariable") && params["WFVariableName"] == nil {
					certain = false
				}
			}
			if !certain {
				break
			}
		}
		if certain {
			parserError(message)
		}
	}
	parserWarning(message)
}

func legacyBooleanLiteral(ref varValue) bool {
	for ref.coerce == "" && ref.getAs == "" && ref.descriptor == nil {
		name, _ := ref.value.(string)
		def := variables[name]
		if def.valueType == Bool {
			return true
		}
		next, ok := def.value.(varValue)
		if !ok || !def.constant || !next.constant {
			break
		}
		ref = next
	}
	return false
}

// A literal that predates its binding stays literal in that token, even
// though emission runs with the final symbol table.
var legacyLiteralUntil map[string]int
var legacyEmissionIndex int

func rememberLegacyLiteral(name string) {
	if legacyLiteralUntil != nil {
		legacyLiteralUntil[strings.TrimPrefix(name, "@")] = len(tokens) + 1
	}
}

func checkLegacyDictionaryReads(value any) {
	if currentAction.identifier != "rawAction" {
		checkLegacyCollectionReads(value, false)
	}
}

func checkLegacyRawReads(args []actionArgument) {
	for i, arg := range args {
		fields, ok := arg.value.(map[string]any)
		if !ok {
			continue
		}
		// Missing Show Result text can display a blank. Keep all other
		// checks, including native targets and explicit workflow outputs.
		if i == 1 && args[0].value == "is.workflow.actions.showresult" {
			if text, ok := fields["Text"].(string); ok {
				checkLegacyTextReads(text, false)
				fields = maps.Clone(fields)
				delete(fields, "Text")
			}
		}
		checkLegacyCollectionReads(fields, true)
	}
}

func checkLegacyTextReads(text string, direct bool) {
	for _, match := range checkInlineVarRegex.FindAllStringSubmatch(text, -1) {
		if legacyLiteralBraces(match[1]) {
			rememberLegacyLiteral(match[1])
			continue
		}
		checkLegacyRead(strings.TrimPrefix(match[1], "@"), direct)
	}
}

func checkLegacyCollectionReads(value any, raw bool) {
	switch v := value.(type) {
	case string:
		checkLegacyTextReads(v, true)
	case []any:
		for _, item := range v {
			checkLegacyCollectionReads(item, false)
		}
	case map[string]any:
		if raw && (v["WFSerializationType"] != nil || isPlainNativeDictionary(v)) {
			return
		}
		for key, item := range v {
			if raw && (key == "WFWorkflow" || key == "AppIntentDescriptor" || key == "IntentAppDefinition") {
				continue
			}
			if !raw {
				checkLegacyCollectionReads(key, false)
			}
			checkLegacyCollectionReads(item, raw && isLegacyNativePayload(item))
		}
	}
}

func isLegacyNativePayload(item any) bool {
	data, ok := item.(map[string]any)
	return ok && (data["WFSerializationType"] != nil || isPlainNativeDictionary(data))
}

// The entire parenthesized operand must be zero. In particular, (0 + n)
// and 0.25 cannot be diagnosed by matching their initial digit.
func legacyZeroExpression(expr string, whole bool) bool {
	var rest = strings.TrimSpace(expr)
	var depth int
	for strings.HasPrefix(rest, "(") {
		rest = strings.TrimSpace(rest[1:])
		depth++
	}
	var zero = legacyZeroOperand.FindString(rest)
	if zero == "" {
		return false
	}
	rest = strings.TrimSpace(rest[len(zero):])
	for ; depth > 0; depth-- {
		if !strings.HasPrefix(rest, ")") {
			return false
		}
		rest = strings.TrimSpace(rest[1:])
	}
	return rest == "" || !whole && strings.ContainsAny(rest[:1], ")+-*/%")
}
