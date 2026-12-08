package lower

import (
	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

type capturedVisualControl struct {
	owner    syntax.Statement
	nodeSpan source.Span
	origin   backend.VisualControlSourceOrigin
}

func visualControlSourceOrigin(node syntax.Expression, owner syntax.Statement) (capturedVisualControl, bool) {
	statement := owner.NodeSpan()
	span := node.NodeSpan()
	header := span
	identifier := ""
	switch node := node.(type) {
	case *syntax.IfStmt:
		if node.ThenBlock == nil {
			return capturedVisualControl{}, false
		}
		header.End = node.ThenBlock.Span.Start
		identifier = "is.workflow.actions.conditional"
	case *syntax.RepeatStmt:
		if node.BodyBlock == nil {
			return capturedVisualControl{}, false
		}
		header.End = node.BodyBlock.Span.Start
		identifier = "is.workflow.actions.repeat.count"
	case *syntax.ForStmt:
		if node.BodyBlock == nil {
			return capturedVisualControl{}, false
		}
		header.End = node.BodyBlock.Span.Start
		identifier = "is.workflow.actions.repeat.each"
	case *syntax.MenuStmt:
		if len(node.Cases) == 0 {
			return capturedVisualControl{}, false
		}
		header.End = node.Cases[0].Span.Start
		identifier = "is.workflow.actions.choosefrommenu"
	default:
		return capturedVisualControl{}, false
	}
	if !functionVisualSpanContains(statement, span) || !functionVisualSpanContains(span, header) {
		return capturedVisualControl{}, false
	}
	return capturedVisualControl{owner: owner, nodeSpan: span, origin: backend.VisualControlSourceOrigin{Identifier: identifier, HeaderSpan: header, StatementSpan: statement}}, true
}

func captureVisualControlOrigins(program *syntax.Program) map[syntax.Expression]capturedVisualControl {
	result := make(map[syntax.Expression]capturedVisualControl)
	if program == nil {
		return result
	}
	counts := make(map[syntax.Expression]int)
	spans := make(map[source.Span]int)
	syntax.VisitNestedVisualSourceControls(program, func(node syntax.Expression, statement syntax.Statement) {
		counts[node]++
		spans[node.NodeSpan()]++
		if node.NodeSpan().Document != program.Span.Document {
			return
		}
		if origin, ok := visualControlSourceOrigin(node, statement); ok {
			result[node] = origin
		}
	})
	for node := range result {
		if counts[node] != 1 || spans[node.NodeSpan()] != 1 {
			delete(result, node)
		}
	}
	return result
}

func (l *Lowerer) enableVisualControlOrigins(program *syntax.Program, captured *NestedVisualSourceOrigins) {
	l.visualSourceControls = make(map[syntax.Expression]capturedVisualControl)
	l.visualSourceControlGroups = make(map[string]backend.VisualControlSourceOrigin)
	if program == nil || captured == nil {
		return
	}
	current := captureVisualControlOrigins(program)
	for node, origin := range captured.controls {
		if actual, exists := current[node]; exists && actual == origin && node.NodeSpan() == origin.nodeSpan {
			l.visualSourceControls[node] = origin
		}
	}
}

func (l *Lowerer) rememberVisualControlGroup(node syntax.Expression, groupID string) {
	if origin, exists := l.visualSourceControls[node]; exists && groupID != "" && node.NodeSpan() == origin.nodeSpan {
		l.visualSourceControlGroups[groupID] = origin.origin
	}
}
