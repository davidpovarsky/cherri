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
	// V3 alone may qualify exact original string literals through the parser.
	AllowLiteralText bool
}

// VisualControlSourceOrigin binds an original control AST node to its actual
// canonical opener append. It is compiler-only metadata, not an Apple field.
type VisualControlSourceOrigin struct {
	Identifier    string
	HeaderSpan    source.Span
	StatementSpan source.Span
}

// VisualControlSourceSession adds provenance without changing the ordinary raw
// emitter contract or enrolling native escapes and generated control helpers.
type VisualControlSourceSession interface {
	EmitVisualSourceControl(appleIdentifier string, params map[string]any, outputUUID, outputName, groupingID string, origin VisualControlSourceOrigin) error
}
