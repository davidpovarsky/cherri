package lower

import (
	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/syntax"
	"github.com/electrikmilk/cherri/internal/language/types"
)

func (l *Lowerer) debugCallSourceType(call *syntax.CallExpr, canonicalName string) backend.DebugSourceType {
	var layout types.Type
	if l.exprTypes != nil {
		layout = l.exprTypes[call]
	}
	// A resolved canonical Get Variable preserves its one checked argument.
	// This reads the authored expression before native Bool/List erasure; it
	// does not inspect the emitted Number or an eventual mutable environment.
	if canonicalName == "getVariable" {
		arg := call.PrimaryArg
		if arg == nil && len(call.NamedArgs) == 1 {
			arg = call.NamedArgs[0].Value
		}
		if arg != nil {
			layout = l.transportType(arg)
		}
	}
	if canonicalName == "list" {
		var elements []backend.DebugSourceType
		if call.PrimaryArg != nil {
			elements = append(elements, backend.DebugSourceTypeFor(l.transportType(call.PrimaryArg)))
		}
		for _, arg := range call.NamedArgs {
			elements = append(elements, backend.DebugSourceTypeFor(l.transportType(arg.Value)))
		}
		return backend.DebugFlatListSourceType(elements)
	}
	return backend.DebugSourceTypeFor(layout)
}

func (l *Lowerer) rememberDebugBinding(binding BindingRef) {
	if binding.IsVariable || binding.ExplicitNative || binding.OutputUUID == "" || len(binding.Aggrandizements) != 0 {
		return
	}
	recorder, ok := l.session.(backend.DebugSourceTypeSession)
	if !ok {
		return
	}
	layout := binding.Type
	if binding.TaggedTransport != nil {
		layout = binding.TaggedTransport
	}
	recorder.RecordDebugSourceType(binding.OutputUUID, backend.DebugSourceTypeFor(layout))
}
