package one

// Imported exposes the resolver's authorized module identity to editor clients.
func (m *Module) Imported(alias string) *Module { return m.imports[alias] }

// EnumMember returns the spelling accepted by the argument checker.
func EnumMember(wire string) string { return member(wire) }

// IntrinsicLabels exposes the positional order used by the binder.
func IntrinsicLabels(name string) []string { return intrinsic(name) }
