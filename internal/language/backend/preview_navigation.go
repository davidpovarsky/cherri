package backend

import "github.com/electrikmilk/cherri/internal/language/source"

// FunctionNavigationOrigin is navigation-only provenance. It never grants an
// argument inverse or structural edit permission and never enters the plist.
type FunctionNavigationOrigin struct {
	CallSpan        source.Span
	FunctionName    string
	DeclarationSpan source.Span
}

// FunctionNavigationSession observes one explicit dispatcher/body boundary.
// Ordinary backends need not implement it. No inferred missing edit origin can
// begin a generated prefix.
type FunctionNavigationSession interface {
	BeginFunctionNavigationPrefix()
	BeginFunctionNavigationBody(FunctionNavigationOrigin)
	EndFunctionNavigationBody()
}
