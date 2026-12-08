package backend

import "github.com/electrikmilk/cherri/internal/language/source"

// VisualSourceOrigin is optional compiler-only provenance. ArgumentSpans follows
// ResolvedCall.Arguments in its actual binding order. It is never an Apple field.
type VisualSourceOrigin struct {
	CallSpan      source.Span
	ArgumentSpans []source.Span
	// StatementSpan is present only for an unchanged, unique v3 authored statement.
	// It grants structural source provenance, not a scalar inverse transform.
	StatementSpan *source.Span
}
