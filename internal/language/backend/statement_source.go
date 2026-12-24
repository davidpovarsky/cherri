package backend

import "github.com/electrikmilk/cherri/internal/language/source"

// StatementSourceSession learns which statement the following actions belong to.
// It serves diagnostics only and never changes what is emitted.
type StatementSourceSession interface {
	SetStatementSource(source.Span)
}
