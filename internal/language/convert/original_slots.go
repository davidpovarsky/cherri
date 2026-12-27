// Code generated from 3.0 parameter wire keys and the shared registry. DO NOT EDIT.
package convert

// Only permutations and arity changes need entries. The index is the source slot.
// A negative slot cannot be represented in the target dialect.
var originalSlots = map[string][]int{
	"createAlarm":    {0, 1, 2, 3, -1},
	"filterContacts": {0, 2, 3, 4, 1},
	"filterFiles":    {0, 2, 3, 4, 1},
	"getDropboxFile": {2, 4, 0, 1, 3},
	"getTravelTime":  {2, 0, 1, 4, 3},
	"getWindows":     {2, 3, 4, 0, 1},
	"stopStopwatch":  {-1},
}

// Original fixed parameters that became selectable in the target.
var originalDefaults = map[string][]struct {
	slot  int
	value string
}{
	"getDropboxFile": {{0, "false"}},
}
