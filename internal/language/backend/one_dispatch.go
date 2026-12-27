package backend

// OneDispatch identifies a compiler-generated self-call convention. The body
// and call arguments remain in editable One source.
type OneDispatch struct {
	// Packed functions perform indexed reads in the body (defaults and
	// interleaved conversions). Keep that order and the supplied slot count.
	Packed          map[string]int  `plist:",omitempty"`
	Terminal        map[string]bool `plist:",omitempty"`
	ExplicitLookups bool            `plist:",omitempty"`
	Compact         bool
	Modern          bool
	TrailingNothing bool `plist:",omitempty"`
	Selectors       map[string]string
	Caller          string
}
