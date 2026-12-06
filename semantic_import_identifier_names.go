package main

import "github.com/electrikmilk/cherri/internal/language/syntax"

// The original decompiler emits Legacy first. Only semantic imports destined
// for V2 need to reserve V2-only keywords when allocating action-output names.
// The import guard restores this context even when decompilation fails.
var semanticDecompileV2OutputIdentifiers bool

func semanticDecompileOutputIdentifier(name string) string {
	if semanticDecompileV2OutputIdentifiers && syntax.KeywordTokenType(name) != syntax.TokenIdent {
		return name + "_val"
	}
	return name
}
