package service

import (
	"fmt"

	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// VisualSourceFunctionOwner must come from the same compiled source map.
// The API separately rechecks the declaration and direct call in original source.
type VisualSourceFunctionOwner struct {
	Name             string
	DeclarationStart int
	DeclarationEnd   int
}

// ApplyFunctionVisualSourceArgument adds explicit function ownership to version
// three. A nil owner retains eligible top-level/control calls; it never silently
// authorizes a call inside a function. The original argument validator remains
// responsible for exact argument and replacement-expression boundaries.
func (s *Service) ApplyFunctionVisualSourceArgument(src string, callStart, callEnd, argumentStart, argumentEnd int, newExpr string, owner *VisualSourceFunctionOwner) (string, error) {
	if callStart < 0 || callEnd > len(src) || callStart >= callEnd ||
		argumentStart < callStart || argumentEnd > callEnd || argumentStart >= argumentEnd {
		return src, fmt.Errorf("visual edit source range is invalid")
	}
	var file = source.NewFile("visual-edit", "visual-edit", 1, src)
	var parser = syntax.NewParser(file)
	var program = parser.ParseProgram()
	if len(parser.Errors()) != 0 {
		return src, fmt.Errorf("cannot apply visual edit to source with syntax errors")
	}
	var declarationNames = make(map[string]int)
	for _, declaration := range program.Declarations {
		if function, ok := declaration.(*syntax.FunctionDecl); ok && function != nil {
			declarationNames[function.Name]++
		}
	}
	var topLevelMatches, functionMatches, ownedMatches int
	var matches = func(call *syntax.CallExpr) bool {
		return call.Span.Document == program.Span.Document &&
			call.Span.Start.ByteOffset == callStart && call.Span.End.ByteOffset == callEnd
	}
	syntax.VisitNestedVisualSourceCalls(program, func(call *syntax.CallExpr) {
		if matches(call) {
			topLevelMatches++
		}
	})
	syntax.VisitFunctionVisualSourceCalls(program, func(function *syntax.FunctionDecl, call *syntax.CallExpr) {
		if !matches(call) {
			return
		}
		functionMatches++
		if owner != nil && function.Span.Document == program.Span.Document &&
			function.Name == owner.Name && declarationNames[function.Name] == 1 &&
			function.Span.Start.ByteOffset == owner.DeclarationStart &&
			function.Span.End.ByteOffset == owner.DeclarationEnd &&
			function.Body != nil && function.Body.Span.Document == program.Span.Document &&
			function.Body.Span.Start.ByteOffset <= callStart && callEnd <= function.Body.Span.End.ByteOffset {
			ownedMatches++
		}
	})
	var admitted = owner == nil && topLevelMatches == 1 && functionMatches == 0
	if owner != nil {
		admitted = topLevelMatches == 0 && functionMatches == 1 && ownedMatches == 1
	}
	if !admitted {
		return src, fmt.Errorf("visual edit has no unique original function or statement owner; expanded or unmapped actions are read-only")
	}
	var updated, err = s.ApplyVisualSourceArgument(src[callStart:callEnd], 0, callEnd-callStart,
		argumentStart-callStart, argumentEnd-callStart, newExpr)
	if err != nil {
		return src, err
	}
	return src[:callStart] + updated + src[callEnd:], nil
}
