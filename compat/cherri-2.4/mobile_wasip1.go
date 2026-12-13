package main

import (
	"io"
	"os"

	"howett.net/plist"
)

// Each mobile compile runs as a fresh command without mounted directories,
// environment, signing, import, package management, or a tool database.
func compileEmbedded() bool {
	source, err := io.ReadAll(os.Stdin)
	handle(err)
	filename = "input.cherri"
	basename = "input"
	workflowName = basename
	contents = string(source)
	initParse()
	generateShortcut()
	handle(plist.NewEncoder(os.Stdout).Encode(shortcut))
	return true
}
