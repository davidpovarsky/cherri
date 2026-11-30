package schema

import (
	"fmt"
	"strings"
)

// ValidateNativeTriggerIdentities protects authored workflows from duplicate
// native identities without changing the spelling of an imported UUID. Raw
// lossless headers do not pass through the natural authoring path.
func ValidateNativeTriggerIdentities(identities []string) error {
	var seen = make(map[string]bool, len(identities))
	for index, value := range identities {
		var identity, err = NativeTriggerUUID(map[string]any{"uuid": value})
		if err != nil || identity == "" {
			return fmt.Errorf("trigger %d has an invalid UUID", index)
		}
		var key = strings.ToUpper(identity)
		if seen[key] {
			return fmt.Errorf("duplicate trigger UUID at index %d", index)
		}
		seen[key] = true
	}
	return nil
}
