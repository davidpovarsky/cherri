package backend

// ScopedPageCallback describes an inline, compile-time page body. The canonical
// paginator emits its helpers through EmitAction and invokes Body exactly once
// in the validated page region. It is not an escaping/runtime closure.
type ScopedPageCallback struct {
	InputName string
	// RepeatDepth is used only by the selector; old page callbacks retain
	// their established native expansion and need no new call metadata.
	RepeatDepth int
	EmitAction  func(appleIdentifier string, parameters map[string]any) error
	Body        func(page Reference) error
	// Select is a separate per-item contract. It returns one source-owned
	// value cell, including for an absent value or an empty nested List.
	// Body and Select are mutually exclusive; neither is a runtime closure.
	Select func(item Reference) (Reference, error)
}

// ScopedPaginationSession reuses canonical argument binding and native codecs
// for a page callback. Ordinary pagination still uses Session.EmitResolvedCall.
type ScopedPaginationSession interface {
	EmitScopedPaginateCall(call ResolvedCall, callback ScopedPageCallback) (string, error)
}
