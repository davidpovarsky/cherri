//go:build (ios || cherri24) && !cherri30

package main

import _ "embed"

const embeddedOfficialMode = "upstream-2.4"
const embeddedOfficialName = "Cherri 2.4"

//go:embed .build/ios-cherri-core/compiler24.wasm
var embeddedOfficialCompiler []byte
