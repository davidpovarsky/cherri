package service

import (
	"fmt"

	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// ApplyNestedVisualSourceArgument accepts a version-two same-compile origin.
// It first proves the call belongs to the original document's eligible control
// tree, then reuses the existing argument/expression validator on that exact
// authored call slice. No source is reconstructed from the compiled workflow.
func (s *Service) ApplyNestedVisualSourceArgument(src string, callStart, callEnd, argumentStart, argumentEnd int, newExpr string) (string, error) {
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
	var matchingCalls = 0
	syntax.VisitNestedVisualSourceCalls(program, func(call *syntax.CallExpr) {
		if call.Span.Document == program.Span.Document &&
			call.Span.Start.ByteOffset == callStart && call.Span.End.ByteOffset == callEnd {
			matchingCalls++
		}
	})
	if matchingCalls != 1 {
		return src, fmt.Errorf("visual edit is not one existing direct authored call; expanded or unmapped actions are read-only")
	}
	var updated, err = s.ApplyVisualSourceArgument(src[callStart:callEnd], 0, callEnd-callStart,
		argumentStart-callStart, argumentEnd-callStart, newExpr)
	if err != nil {
		return src, err
	}
	return src[:callStart] + updated + src[callEnd:], nil
}
