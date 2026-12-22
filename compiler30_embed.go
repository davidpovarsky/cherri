//go:build cherri30

package main

import _ "embed"

const embeddedOfficialMode = "upstream-3.0"
const embeddedOfficialName = "Cherri 3.0"

//go:embed .build/ios-cherri-core/compiler30.wasm
var embeddedOfficialCompiler []byte
