package analysis

import (
	"strings"

	"github.com/electrikmilk/cherri/internal/language/syntax"
)

// Only these original four Voice Memos registrations and wire keys are scoped.
// Other Voice Memos actions retain their existing argument contracts.
func (a *Analyzer) checkAppleVoiceMemosWorkflowReferenceArgument(identifier, key string, expr syntax.Expression) {
	var referenceRequired, allowsEmptyArray bool
	switch identifier {
	case "com.apple.VoiceMemos.DeleteFolder", "com.apple.VoiceMemos.DeleteRecording":
		referenceRequired, allowsEmptyArray = key == "entities", key == "entities"
	case "com.apple.VoiceMemos.OpenFolder", "com.apple.VoiceMemos.SelectRecording":
		referenceRequired = key == "target"
	}
	if !referenceRequired || isReferenceLikeExpr(expr) {
		return
	}
	// The existing required-argument check rejects nil; do not replace it.
	if literal, ok := expr.(*syntax.LiteralExpr); ok && (literal.Type == syntax.TokenNone || literal.Type == syntax.TokenNull) {
		return
	}
	if list, ok := expr.(*syntax.ListExpr); ok && allowsEmptyArray && len(list.Elements) == 0 {
		return
	}
	a.error(CodeArgumentType, expr.NodeSpan(), "Voice Memos folders and recordings require a native reference; only collection fields also accept an empty array")
}

func (a *Analyzer) checkAppleVoiceMemosWorkflowTarget(identifier string, expr syntax.Expression) {
	if !a.hasExplicitTarget {
		return
	}
	switch identifier {
	case "com.apple.VoiceMemos.DeleteFolder", "com.apple.VoiceMemos.OpenFolder", "com.apple.VoiceMemos.SelectRecording":
		for _, target := range a.targets {
			if strings.ToLower(target) == "watchos" {
				a.error(CodeUnsupportedTarget, expr.NodeSpan(), "This Voice Memos intent is not available on watchos")
			}
		}
	}
}
