package main

import (
	"encoding/json"
	"fmt"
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
		if a, ok := t.value.(action); ok && a.ident == "rawAction" {
			return arg
		}
	}
	return arg
}

func checkLegacyListIndex(list, index actionArgument) {
	index = legacyKnownArgument(index)
	if index.valueType != Integer && index.valueType != Float {
		return
	}
	var n, ok = legacySelectedNumber(index.value)
	if !ok {
		return
	}
	if n < 1 {
		parserError("getListItem positions start at 1. Use 1 for the first item.")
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
		parserError(fmt.Sprintf("getListItem position %g exceeds the list length %d. Check the count first and use a position between 1 and the count.", n, size))
	}
}

func checkLegacyDeclaredRead(name string) {
	if !legacyDeclarations[name] || importedSymbolIsVariable[name] {
		return
	}
	if !legacyPathsCovered(tokens, name) {
		parserError(fmt.Sprintf("Variable @%s has no guaranteed value. Assign @%s = ... before reading it.", name, name))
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
			switch call.ident {
			case "output", "outputOrClipboard", "mustOutput":
				if name == "" && (len(call.args) == 0 || call.args[0].valueType == Nil) {
					return false
				}
				covered = true
			case "stop":
				if name == "" {
					return false
				}
				covered = true
			case "rawAction":
				if name != "" && len(call.args) >= 2 {
					var id, _ = call.args[0].value.(string)
					if id == "is.workflow.actions.setvariable" || id == "is.workflow.actions.appendvariable" {
						var params, _ = call.args[1].value.(map[string]any)
						if raw, ok := call.args[1].value.(rawPlistDict); ok {
							params = raw.Data
						}
						covered = params["WFVariableName"] == name
					}
				}
			}
		}
	}
	return covered
}
