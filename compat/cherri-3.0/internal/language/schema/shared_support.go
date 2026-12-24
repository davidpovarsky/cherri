// Package schema holds the trigger definitions shared with the V2 compiler.
// Every other file is a copy written by scripts/sync-shared-compiler.
package schema

// TriggerFamilies maps the name of each shared trigger to its identifier. The definitions add themselves to it.
var TriggerFamilies = map[string]string{}

// PlatformVersionBounds is what a shared action records about the versions that have it.
type PlatformVersionBounds struct {
	MinVersion string
	MaxVersion string
}
