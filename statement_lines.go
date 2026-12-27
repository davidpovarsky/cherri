/*
 * Copyright (c) Cherri
 */

package main

import (
	"reflect"

	"github.com/electrikmilk/cherri/internal/language/source"
)

// statementLines remembers which statement wrote each action. Actions are keyed
// by their parameter map, because debug macros insert actions between existing
// ones and an index recorded during lowering would go stale.
type statementLines struct {
	document source.DocumentID
	current  source.Span
	lines    map[uintptr]int
	authored map[uintptr]string
	seen     int
}

// SetStatementSource implements backend.StatementSourceSession.
func (s *CanonicalBackendSession) SetStatementSource(span source.Span) {
	if s.statementLines == nil {
		return
	}
	s.statementLines.record(s.shortcut.WFWorkflowActions)
	s.statementLines.current = span
}

func (l *statementLines) record(actions []ShortcutAction) {
	for index := len(actions) - 1; index >= 0 && len(actions) > l.seen; index-- {
		var key = reflect.ValueOf(actions[index].WFWorkflowActionParameters).Pointer()
		if _, known := l.lines[key]; known && key != 0 {
			break
		}
		if key == 0 {
			continue // no parameters, so no identity: see finish
		}
		l.lines[key] = l.line()
	}
	l.seen = len(actions)
}

// line is zero for generated code and for statements of an imported module,
// whose line numbers would point into the wrong file.
func (l *statementLines) line() int {
	if l.current.IsZero() || l.document != "" && l.current.Document != l.document {
		return 0
	}
	return l.current.Start.Line
}

// RecordOneAction attaches the spelling to the emitted action, never to
// the preceding argument producer or to the serialized workflow.
func (s *CanonicalBackendSession) RecordOneAction(name, identifier string) {
	l := s.statementLines
	actions := s.shortcut.WFWorkflowActions
	if l == nil || len(actions) <= l.seen {
		return
	}
	a := actions[len(actions)-1]
	if a.WFWorkflowActionIdentifier != identifier {
		return
	}
	key := reflect.ValueOf(a.WFWorkflowActionParameters).Pointer()
	if key == 0 {
		return
	}
	if l.authored == nil {
		l.authored = map[uintptr]string{}
	}
	l.authored[key] = name
}

// actionOrigins tells a debugger where each final action came from.
type actionOrigins struct {
	lines    map[int]int
	authored map[int]string
	macros   map[int]bool // written by debugLog and its relatives
}

func (l *statementLines) finish(actions []ShortcutAction) actionOrigins {
	l.record(actions)
	var result = actionOrigins{lines: map[int]int{}, macros: map[int]bool{}}
	for index, action := range actions {
		var key = reflect.ValueOf(action.WFWorkflowActionParameters).Pointer()
		if name := l.authored[key]; name != "" {
			if result.authored == nil {
				result.authored = map[int]string{}
			}
			result.authored[index] = name
		}
		if line := l.lines[key]; key != 0 && line > 0 {
			result.lines[index] = line
		}
		if currentDebugInstrumentation.inlineIndices[index] || currentDebugInstrumentation.collectorIdxs[index] {
			result.macros[index] = true
		}
	}
	return result
}
